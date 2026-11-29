#!/usr/bin/env bash
set -euo pipefail

# shellcheck source=tools/workspace_layout.generated.sh
source "$(dirname -- "${BASH_SOURCE[0]}")/../../workspace_layout.generated.sh"

# Profile metadata is retained security evidence. This scanner process never
# generates source, so all files it creates may safely inherit owner-only modes.
umask 077

ROOT_DIR="$(unset CDPATH && cd -- "$(dirname "$0")/../../.." && pwd)"
GO_BIN="${GO:-go}"
GO_CACHE_DIR="${GO_CACHE_DIR:?GO_CACHE_DIR is required}"
GO_MOD_CACHE_DIR="${GO_MOD_CACHE_DIR:?GO_MOD_CACHE_DIR is required}"
GO_TMP_DIR="${GO_TMP_DIR:?GO_TMP_DIR is required}"
GOSEC_BIN="${GOSEC_BIN:-$ROOT_DIR/${CARTULARY_LAYOUT_TOOLBIN}/gosec-v2.30.0}"
# The admitted unit's CPU claim bounds the analyzer's parallelism, so its
# cores stay inside host admission (TH-HARNESS-REQ-353). Outside the harness
# the host's CPUs bound it.
cpu_limit="${CARTULARY_UNIT_CPU_TOKENS:-}"
if [[ -z "$cpu_limit" ]]; then
  cpu_limit="$(getconf _NPROCESSORS_ONLN 2>/dev/null || nproc)"
fi
if [[ ! "$cpu_limit" =~ ^[1-9][0-9]*$ ]]; then
  echo "go-gosec-targeted requires a positive unit CPU limit" >&2
  exit 1
fi
NODE_BIN="${NODE_BIN:-node}"
SUPPORT_PROFILE_SCRIPT="$ROOT_DIR/tools/harness/static-analysis/support-inventory-profiles.mjs"
TEST_SUPPORT_INVENTORY="${TEST_SUPPORT_INVENTORY:-${CARTULARY_TEST_SUPPORT_INVENTORY:-$ROOT_DIR/tools/test_support_inventory.json}}"
GOSEC_RULES="${GOSEC_RULES:-G602,G124,G112,G114}"
GOSEC_FLAGS="${GOSEC_FLAGS:--exclude-generated}"
GOSEC_PATTERNS="${GOSEC_PATTERNS:-./cmd/... ./internal/... ./db/... ./tools/...}"
GOSEC_TARGETED_RUNTIME_RULES="${GOSEC_TARGETED_RUNTIME_RULES:-G122,G301,G302,G303,G304,G305,G306,G307}"
GOSEC_TARGETED_RUNTIME_FLAGS="${GOSEC_TARGETED_RUNTIME_FLAGS:-}"
GOSEC_TARGETED_RUNTIME_PATTERNS="${GOSEC_TARGETED_RUNTIME_PATTERNS:-./cmd/... ./internal/...}"
profile_metadata="${CARTULARY_STEP_ARTIFACT_DIR:+${CARTULARY_STEP_ARTIFACT_DIR}/security-profiles.jsonl}"

if [[ "$GO_BIN" != */* ]] && command -v "$GO_BIN" >/dev/null 2>&1; then
  GO_BIN="$(command -v "$GO_BIN")"
elif [[ "$GO_BIN" != /* ]]; then
  GO_BIN="$ROOT_DIR/$GO_BIN"
fi

if [[ ! -x "$GO_BIN" ]]; then
  echo "go-gosec-targeted requires an executable GO at $GO_BIN" >&2
  exit 1
fi

if [[ "$GOSEC_BIN" != */* ]] && command -v "$GOSEC_BIN" >/dev/null 2>&1; then
  GOSEC_BIN="$(command -v "$GOSEC_BIN")"
elif [[ "$GOSEC_BIN" != /* ]]; then
  GOSEC_BIN="$ROOT_DIR/$GOSEC_BIN"
fi

if [[ ! -x "$GOSEC_BIN" ]]; then
  echo "go-gosec-targeted requires an executable GOSEC_BIN at $GOSEC_BIN" >&2
  echo "run make bootstrap before make go-gosec-targeted or set GOSEC_BIN to a ready gosec binary" >&2
  exit 1
fi

if [[ -z "$GOSEC_TARGETED_RUNTIME_FLAGS" ]]; then
  GOSEC_TARGETED_RUNTIME_FLAGS="$("$NODE_BIN" "$SUPPORT_PROFILE_SCRIPT" gosec-runtime-flags --base "-exclude-generated -quiet" --inventory "$TEST_SUPPORT_INVENTORY" --root "$ROOT_DIR")"
fi

run_profile() {
  local label="$1"
  local rules="$2"
  local flags="$3"
  local patterns_value="$4"

  if [[ -z "$rules" ]]; then
    echo "go-gosec-targeted requires at least one ${label} rule entry" >&2
    exit 1
  fi
  if [[ -z "$patterns_value" ]]; then
    echo "go-gosec-targeted requires at least one ${label} package pattern" >&2
    exit 1
  fi

  # The driver loads each module once; -concurrency bounds the packages it
  # checks at once and GOMAXPROCS its threads.
  local args=("-include=$rules" "-concurrency=$cpu_limit")
  if [[ -n "$flags" ]]; then
    local flag_args=()
    read -r -a flag_args <<<"$flags"
    args+=("${flag_args[@]}")
  fi

  local patterns=()
  read -r -a patterns <<<"$patterns_value"

  if [[ -n "$profile_metadata" ]]; then
    mkdir -p "$(dirname "$profile_metadata")"
    printf '{"tool":"gosec","target":"go-gosec-targeted","profile":"%s","rules":"%s","flags":"%s","patterns":"%s"}\n' \
      "$label" "$rules" "$flags" "$patterns_value" >>"$profile_metadata"
  fi
  printf 'go-gosec-targeted %s profile rules=%s patterns=%s\n' "$label" "$rules" "$patterns_value"
  env GOMAXPROCS="$cpu_limit" \
    GOCACHE="$GO_CACHE_DIR" \
    GOMODCACHE="$GO_MOD_CACHE_DIR" \
    GOTMPDIR="$GO_TMP_DIR" \
    PATH="$(dirname "$GO_BIN"):$PATH" \
    "$GOSEC_BIN" "${args[@]}" "${patterns[@]}"
}

# The scanner must report its seeded fixture finding before the repository is
# scanned, so a scan that reports nothing has proven it can report. The module
# graph comes only from the bootstrapped cache.
env GOWORK=off GOFLAGS="${GOFLAGS:+$GOFLAGS }-mod=readonly" GOPROXY=off GOTELEMETRY=off GOMAXPROCS="$cpu_limit" \
  GOCACHE="$GO_CACHE_DIR" GOMODCACHE="$GO_MOD_CACHE_DIR" GOTMPDIR="$GO_TMP_DIR" \
  "$GO_BIN" -C "$ROOT_DIR/tools/go-analysis" test -count=1 ./gosec

cd "$ROOT_DIR"

run_profile "general" "$GOSEC_RULES" "$GOSEC_FLAGS" "$GOSEC_PATTERNS"
run_profile "runtime" "$GOSEC_TARGETED_RUNTIME_RULES" "$GOSEC_TARGETED_RUNTIME_FLAGS" "$GOSEC_TARGETED_RUNTIME_PATTERNS"
