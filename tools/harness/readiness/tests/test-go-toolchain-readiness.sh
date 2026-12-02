#!/usr/bin/env bash
set -euo pipefail
# The test runs Make and harness tools as a user would, outside the run
# context and presentation inputs of the unit that runs it.
unset CARTULARY_TEST_TARGET VERBOSE CI_VERBOSE

ROOT_DIR="$(unset CDPATH && cd -- "$(dirname "$0")/../../../.." && pwd)"
READINESS_SCRIPT="${ROOT_DIR}/tools/harness/readiness/go-toolchain-readiness.sh"
# shellcheck source=tools/harness/test-support/harness-scratch.sh
source "${ROOT_DIR}/tools/harness/test-support/harness-scratch.sh"

scratch="$(cartulary_harness_mktemp_dir "go-toolchain-readiness.XXXXXX")"
trap 'rm -rf "$scratch"' EXIT

fail() {
  echo "$*" >&2
  exit 1
}

assert_contains() {
  local actual="$1"
  local expected="$2"
  local label="$3"
  [[ "$actual" == *"$expected"* ]] || fail "$label: expected output to contain [$expected], got [$actual]"
}

assert_equals() {
  local actual="$1"
  local expected="$2"
  local label="$3"
  [[ "$actual" == "$expected" ]] || fail "$label: expected [$expected], got [$actual]"
}

assert_file_contents() {
  local file="$1"
  local expected="$2"
  local label="$3"
  [[ -f "$file" ]] || fail "$label: missing $file"
  assert_equals "$(cat "$file")" "$expected" "$label"
}

make_fake_go() {
  local dir="$1"
  local local_version="$2"
  local selected_version="$3"
  local selected_status="$4"

  mkdir -p "$dir"
  cat >"$dir/go" <<EOF
#!/usr/bin/env bash
set -euo pipefail
if [[ "\${1:-}" == "env" && "\${2:-}" == "GOOS" && "\${3:-}" == "GOARCH" ]]; then
  printf 'linux\namd64\n'
  exit 0
fi
if [[ "\${1:-}" == "version" ]]; then
  if [[ "\${GOTOOLCHAIN:-}" == "local" ]]; then
    printf 'go version ${local_version} linux/amd64\n'
    exit 0
  fi
  printf 'selected:%s\n' "\${GOTOOLCHAIN:-}" >>"${dir}/selected.log"
  printf 'GOCACHE=%s\nGOMODCACHE=%s\nGOTMPDIR=%s\n' \
    "\${GOCACHE:-}" "\${GOMODCACHE:-}" "\${GOTMPDIR:-}" >>"${dir}/machine-state.log"
  if [[ "${selected_status}" != "0" ]]; then
    printf 'simulated download failure\n' >&2
    exit "${selected_status}"
  fi
  printf 'go version ${selected_version} linux/amd64\n'
  exit 0
fi
printf 'unsupported fake go invocation: %s\n' "\$*" >&2
exit 99
EOF
  chmod +x "$dir/go"
}

run_readiness() {
  local mode="$1"
  local fake_go="$2"
  local cache_root="$3"
  GO="$fake_go" \
  GO_TOOLCHAIN=go1.27.1 \
  GOTOOLCHAIN=go1.99.9 \
  GO_CACHE_DIR="$cache_root/build" \
  GO_MOD_CACHE_DIR="$cache_root/mod" \
  GO_TMP_DIR="$cache_root/tmp" \
    "$READINESS_SCRIPT" "$mode"
}

exact_dir="$scratch/exact"
make_fake_go "$exact_dir/bin" go1.27.1 go1.27.1 0
exact_output="$(run_readiness diagnose "$exact_dir/bin/go" "$exact_dir/cache")"
assert_contains "$exact_output" "effective=go1.27.1 source=local" "exact local toolchain"
[[ ! -e "$exact_dir/cache" ]] || fail "diagnose created cache state for exact local toolchain"

assert_equals "$(CARTULARY_OUTPUT_MODE=machine run_readiness ensure "$exact_dir/bin/go" "$exact_dir/cache")" "" "machine local readiness is silent"
assert_equals "$(CARTULARY_OUTPUT_MODE=machine run_readiness resolve "$exact_dir/bin/go" "$exact_dir/cache")" "$exact_dir/bin/go" "resolver retains executable output"

missing_dir="$scratch/missing"
make_fake_go "$missing_dir/bin" go1.27.0 go1.27.1 0
set +e
missing_output="$(run_readiness diagnose "$missing_dir/bin/go" "$missing_dir/cache" 2>&1)"
missing_status=$?
set -e
assert_equals "$missing_status" "2" "missing cached toolchain status"
assert_contains "$missing_output" "run make bootstrap" "missing cached toolchain diagnostic"
[[ ! -e "$missing_dir/cache" ]] || fail "diagnose created missing cache state"

set +e
doctor_output="$({
  GO="$missing_dir/bin/go" \
  GO_TOOLCHAIN=go1.27.1 \
  GO_CACHE_DIR="$missing_dir/cache/build" \
  GO_MOD_CACHE_DIR="$missing_dir/cache/mod" \
  GO_TMP_DIR="$missing_dir/cache/tmp" \
  NODE_BIN="$missing_dir/no-node" \
  PNPM="$missing_dir/no-pnpm" \
  SHELLCHECK_BIN="$missing_dir/no-shellcheck" \
    "$ROOT_DIR/tools/harness/readiness/check-doctor.sh"
} 2>&1)"
doctor_status=$?
set -e
assert_equals "$doctor_status" "2" "doctor aggregate failure status"
assert_contains "$doctor_output" "pinned effective toolchain go1.27.1 is not installed" "doctor Go diagnostic"
assert_contains "$doctor_output" "missing node" "doctor continues after Go diagnostic"
[[ ! -e "$missing_dir/cache" ]] || fail "doctor created cache state"
[[ ! -f "$missing_dir/bin/selected.log" ]] || fail "doctor invoked Go toolchain selection"

cached_dir="$scratch/cached"
make_fake_go "$cached_dir/bin" go1.27.0 go1.27.1 0
module_version="v0.0.1-go1.27.1.linux-amd64"
toolchain_dir="$cached_dir/cache/mod/golang.org/toolchain@$module_version"
ziphash_file="$cached_dir/cache/mod/cache/download/golang.org/toolchain/@v/$module_version.ziphash"
mkdir -p "$toolchain_dir/src" "$toolchain_dir/bin" "$(dirname "$ziphash_file")"
printf 'module std\n' >"$toolchain_dir/src/_go.mod"
cp "$toolchain_dir/src/_go.mod" "$toolchain_dir/src/go.mod"
make_fake_go "$toolchain_dir/bin" go1.27.1 go1.27.1 0
printf 'h1:fixture\n' >"$ziphash_file"
cached_output="$(run_readiness diagnose "$cached_dir/bin/go" "$cached_dir/cache")"
assert_contains "$cached_output" "source=automatic-cache" "valid cached toolchain"

assert_equals "$(CARTULARY_OUTPUT_MODE=machine run_readiness diagnose "$cached_dir/bin/go" "$cached_dir/cache")" "" "machine cached readiness is silent"
assert_equals "$(CARTULARY_PREPARATION_POLICY=installed_only run_readiness ensure "$cached_dir/bin/go" "$cached_dir/cache")" "" "installed-only preparation remains silent"

corrupt_dir="$scratch/corrupt"
make_fake_go "$corrupt_dir/bin" go1.27.0 go1.27.1 0
corrupt_toolchain="$corrupt_dir/cache/mod/golang.org/toolchain@$module_version"
corrupt_ziphash="$corrupt_dir/cache/mod/cache/download/golang.org/toolchain/@v/$module_version.ziphash"
mkdir -p "$corrupt_toolchain/src" "$(dirname "$corrupt_ziphash")"
printf 'h1:fixture\n' >"$corrupt_ziphash"
before_tree="$(find "$corrupt_dir/cache" -printf '%P %y %s\n' | LC_ALL=C sort)"
set +e
corrupt_output="$(run_readiness ensure "$corrupt_dir/bin/go" "$corrupt_dir/cache" 2>&1)"
corrupt_status=$?
set -e
after_tree="$(find "$corrupt_dir/cache" -printf '%P %y %s\n' | LC_ALL=C sort)"
assert_equals "$corrupt_status" "2" "corrupt cache status"
assert_contains "$corrupt_output" "corrupt Go automatic-toolchain cache" "corrupt cache diagnostic"
assert_contains "$corrupt_output" "$corrupt_toolchain" "corrupt cache exact directory"
assert_contains "$corrupt_output" "$corrupt_ziphash" "corrupt cache exact ziphash"
assert_equals "$after_tree" "$before_tree" "corrupt cache remains unchanged"
[[ ! -f "$corrupt_dir/bin/selected.log" ]] || fail "corrupt cache invoked Go selection before failing"

ensure_dir="$scratch/ensure"
make_fake_go "$ensure_dir/bin" go1.27.0 go1.27.1 0
ensure_output="$(run_readiness ensure "$ensure_dir/bin/go" "$ensure_dir/cache")"
assert_equals "$ensure_output" "" "successful preparation leaves stdout empty"
assert_file_contents "$ensure_dir/bin/selected.log" "selected:go1.27.1" "ensure GOTOOLCHAIN pin"
ensure_machine_state="$(cat "$ensure_dir/bin/machine-state.log")"
assert_contains "$ensure_machine_state" "GOCACHE=$ensure_dir/cache/build" "ensure GOCACHE"
assert_contains "$ensure_machine_state" "GOMODCACHE=$ensure_dir/cache/mod" "ensure GOMODCACHE"
assert_contains "$ensure_machine_state" "GOTMPDIR=$ensure_dir/cache/tmp" "ensure GOTMPDIR"

mismatch_dir="$scratch/mismatch"
make_fake_go "$mismatch_dir/bin" go1.27.0 go1.27.0 0
set +e
mismatch_output="$(run_readiness ensure "$mismatch_dir/bin/go" "$mismatch_dir/cache" 2>&1)"
mismatch_status=$?
set -e
assert_equals "$mismatch_status" "2" "effective mismatch status"
assert_contains "$mismatch_output" "effective Go toolchain mismatch" "effective mismatch diagnostic"

download_dir="$scratch/download-failure"
make_fake_go "$download_dir/bin" go1.27.0 go1.27.1 41
set +e
download_output="$(run_readiness ensure "$download_dir/bin/go" "$download_dir/cache" 2>&1)"
download_status=$?
set -e
assert_equals "$download_status" "2" "download failure status"
assert_contains "$download_output" "Go toolchain readiness failed" "download failure diagnostic"

# install-go-dependencies.sh runs Go under the pinned environment its entry
# gives it and passes the caller's network settings, read from the caller's
# own go env with its environment file; other settings in that file are named
# and left out (G124).
deps_dir="$scratch/dependencies"
mkdir -p "$deps_dir/bin" "$deps_dir/cache"
printf 'GOPROXY=https://proxy.example.test\nGOFLAGS=-mod=mod\nGOPRIVATE=example.test/private\nGOSUMDB=off\n' >"$deps_dir/goenv"
cat >"$deps_dir/bin/go" <<'FAKE'
#!/usr/bin/env bash
set -euo pipefail
# A Go command whose `go env` reads the caller's file unless GOENV=off, as Go
# does, and which records the settings every other command was given.
if [[ "$1" == env ]]; then
  shift
  for name in "$@"; do
    if [[ "$name" == GOENV ]]; then
      if [[ "${GOENV:-}" == off ]]; then echo off; else echo "$FAKE_GOENV_FILE"; fi
      continue
    fi
    value="${!name:-}"
    if [[ -z "$value" && "${GOENV:-}" != off ]]; then value="$(sed -n "s/^${name}=//p" "$FAKE_GOENV_FILE")"; fi
    echo "$value"
  done
  exit 0
fi
printf '%s|GOPROXY=%s|GOPRIVATE=%s|GOFLAGS=%s|GOWORK=%s|GOENV=%s|GOSUMDB=%s\n' "$*" "${GOPROXY:-}" "${GOPRIVATE:-}" "${GOFLAGS:-}" "${GOWORK:-}" "${GOENV:-}" "${GOSUMDB:-}" >>"$FAKE_GO_LOG"
FAKE
chmod +x "$deps_dir/bin/go"
run_dependencies() {
  env -i PATH="$PATH" HOME="$deps_dir" GO="$deps_dir/bin/go" GO_CACHE_DIR="$deps_dir/cache/build" GO_MOD_CACHE_DIR="$deps_dir/cache/mod" \
    GO_TMP_DIR="$deps_dir/cache/tmp" FAKE_GOENV_FILE="$deps_dir/goenv" FAKE_GO_LOG="$deps_dir/go.log" "$@" \
    bash "${ROOT_DIR}/tools/harness/readiness/install-go-dependencies.sh" --analysis
}
pinned=(GOENV=off GOWORK=off GOFLAGS=-buildvcs=false GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0)
deps_output="$(run_dependencies "${pinned[@]}" 2>&1)"
assert_contains "$deps_output" "[GO-ENV] the pinned Go environment leaves out GOFLAGS from $deps_dir/goenv" "ignored caller settings"
deps_log="$(cat "$deps_dir/go.log")"
assert_contains "$deps_log" "mod tidy|GOPROXY=https://proxy.example.test|GOPRIVATE=example.test/private|GOFLAGS=-buildvcs=false|GOWORK=off|GOENV=off|GOSUMDB=off" "network settings from the caller's file"
assert_contains "$deps_log" "mod download all|GOPROXY=https://proxy.example.test" "downloads reach the caller's proxy"
set +e
unpinned_output="$(run_dependencies GOFLAGS=-mod=mod 2>&1)"
unpinned_status=$?
set -e
assert_equals "$unpinned_status" "2" "an unpinned installation status"
assert_contains "$unpinned_output" "needs the pinned Go environment" "an unpinned installation diagnostic"

printf 'go toolchain readiness checks passed\n'

"${ROOT_DIR}/.cache/cartulary/node-runtime/bin/node" \
  "${ROOT_DIR}/tools/harness/contract/tests/test-machine-state-config.mjs"
