#!/usr/bin/env bash
set -euo pipefail
# The test runs Make and harness tools as a user would, outside the run
# context and presentation inputs of the unit that runs it.
unset CARTULARY_TEST_TARGET VERBOSE CI_VERBOSE
export CARTULARY_AUTH_MASTER_KEY="MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
export CARTULARY_SECRET_REVISIONS_CONFLICT_TOKEN_DEV_ACTIVE="MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY"
export CARTULARY_DEV_TLS_ROOT_CERTIFICATE=/fixture/ca.pem
export CARTULARY_DEV_TLS_CERTIFICATE=/fixture/frontend.crt
export CARTULARY_DEV_TLS_PRIVATE_KEY=/fixture/frontend.key
export CARTULARY__APPLICATION__TLS_CERTIFICATE_PATH=/fixture/backend.crt
export CARTULARY__APPLICATION__TLS_PRIVATE_KEY_PATH=/fixture/backend.key
export SEAWEEDFS_S3_ACCESS_KEY_ID=fixture-access
export SEAWEEDFS_S3_SECRET_ACCESS_KEY=fixture-secret-for-isolated-test
export CARTULARY_POSTGRES_POSTGRES_PRIMARY_RUNTIME_DSN='postgresql://cartulary_runtime_login@localhost:5432/cartulary?sslmode=verify-full&sslrootcert=%2Ffixture%2Fca.pem&sslcert=%2Ffixture%2Fclient.crt&sslkey=%2Ffixture%2Fclient.key'

ROOT_DIR="$(unset CDPATH && cd -- "$(dirname "$0")/../../../.." && pwd)"
DEV_STACK_SCRIPT="$ROOT_DIR/tools/harness/readiness/dev-stack.sh"
# shellcheck source=tools/harness/readiness/process-lifecycle.sh
source "$ROOT_DIR/tools/harness/readiness/process-lifecycle.sh"
cleanup_paths=()
cleanup_groups=()

cleanup() {
  local path group status=0 primary=$?
  for group in "${cleanup_groups[@]}"; do
    stop_owned_command "$group" || status=$?
  done
  if [[ "$status" -ne 0 ]]; then
    echo "development lifecycle fixture cleanup failed" >&2
    if [[ "$primary" -ne 0 ]]; then exit "$primary"; fi
    exit "$status"
  fi
  for path in "${cleanup_paths[@]}"; do
    rm -rf "$path"
  done
}

trap cleanup EXIT

fail() {
  echo "$*" >&2
  exit 1
}

assert_equals() {
  local actual="$1"
  local expected="$2"
  local label="$3"

  if [[ "$actual" != "$expected" ]]; then
    fail "$label: expected [$expected], got [$actual]"
  fi
}

assert_contains() {
  local haystack="$1"
  local needle="$2"
  local label="$3"

  if [[ "$haystack" != *"$needle"* ]]; then
    fail "$label: expected output to contain [$needle]"
  fi
}

assert_not_contains() {
  local haystack="$1"
  local needle="$2"
  local label="$3"

  if [[ "$haystack" == *"$needle"* ]]; then
    fail "$label: output must not contain [$needle]"
  fi
}

assert_process_stopped() {
  local pid="$1"
  local label="$2"

  if kill -0 "$pid" >/dev/null 2>&1; then
    fail "$label: expected pid $pid to be stopped"
  fi
}

wait_for_path() {
  local path="$1"
  local label="$2"
  local case_dir=""

  for _ in $(seq 1 300); do
    if [[ -e "$path" ]]; then
      return 0
    fi
    sleep 0.1
  done

  case_dir="$(dirname "$path")"
  if [[ -s "$case_dir/stderr" ]]; then
    echo "$label: dev-stack stderr follows" >&2
    sed -n '1,120p' "$case_dir/stderr" >&2
  fi
  fail "$label: expected path $path to appear"
}

count_lines() {
  local path="$1"

  if [[ ! -f "$path" ]]; then
    printf '%s\n' 0
    return
  fi

  wc -l <"$path" | tr -d ' '
}

run_dev_stack_case() {
  local case_dir="$1"
  shift

  CARTULARY_DEV_STACK_ARTIFACT_DIR="$case_dir/runtime" \
  CARTULARY_DEV_STACK_SKIP_SERVICE_PREFLIGHT=1 \
  CARTULARY_DEV_STACK_SKIP_READINESS=1 \
    "$DEV_STACK_SCRIPT" "$@" >"$case_dir/stdout" 2>"$case_dir/stderr"
}

make_command() {
  local recorder="$1"
  local pid_file="$2"
  local term_file="$3"
  local mode="${4:-loop}"
  local exit_after_seconds="${5:-0.1}"
  local exit_status="${6:-0}"
  local wait_path="${7:-}"

  printf 'PID_FILE=%q TERM_FILE=%q MODE=%q EXIT_AFTER_SECONDS=%q EXIT_STATUS=%q WAIT_PATH=%q %q' \
    "$pid_file" \
    "$term_file" \
    "$mode" \
    "$exit_after_seconds" \
    "$exit_status" \
    "$wait_path" \
    "$recorder"
}

mkdir -p "$ROOT_DIR/tmp"
tmp_dir="$(mktemp -d "$ROOT_DIR/tmp/dev-stack-lifecycle-smoke.XXXXXX")"
cleanup_paths+=("$tmp_dir")

signal_recorder="$tmp_dir/signal-recorder.sh"
cat >"$signal_recorder" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail

pid_file="${PID_FILE:?}"
term_file="${TERM_FILE:?}"
mode="${MODE:-loop}"
exit_after_seconds="${EXIT_AFTER_SECONDS:-0.1}"
exit_status="${EXIT_STATUS:-0}"
wait_path="${WAIT_PATH:-}"
env_file="${ENV_FILE:-}"

if [[ -n "$env_file" ]]; then
  env | sort >"$env_file"
fi

record_term() {
  printf 'TERM\n' >>"$term_file"
  exit 0
}

trap record_term TERM
trap record_term INT
# Readiness must follow handler installation: a published PID alone cannot
# prove the signal-observation fixture is ready for the shutdown assertion.
printf '%s\n' "$$" >"$pid_file"

case "$mode" in
  loop)
    while true; do
      sleep 0.1
    done
    ;;
  exit_after)
    sleep "$exit_after_seconds"
    exit "$exit_status"
    ;;
  exit_after_path)
    for _ in $(seq 1 300); do
      if [[ -e "$wait_path" ]]; then
        exit "$exit_status"
      fi
      sleep 0.05
    done
    exit 124
    ;;
  *)
    echo "unsupported mode $mode" >&2
    exit 2
    ;;
esac
EOF
chmod +x "$signal_recorder"

preflight_dir="$tmp_dir/preflight"
mkdir -p "$preflight_dir"
if CARTULARY_DEV_STACK_ARTIFACT_DIR="$preflight_dir/runtime" \
  CARTULARY_DEV_STACK_POSTGRES_PORT=1 \
  CARTULARY_DEV_STACK_OBJECT_STORE_PORT=1 \
  CARTULARY_DEV_STACK_BACKEND_COMMAND="printf backend-started >'$preflight_dir/backend.started'" \
  CARTULARY_DEV_STACK_FRONTEND_COMMAND="printf frontend-started >'$preflight_dir/frontend.started'" \
  "$DEV_STACK_SCRIPT" >"$preflight_dir/stdout" 2>"$preflight_dir/stderr"; then
  preflight_status=0
else
  preflight_status=$?
fi
assert_equals "$preflight_status" "1" "service preflight status"
assert_contains "$(cat "$preflight_dir/stderr")" "run make services-up before make dev" "service preflight guidance"
if [[ -e "$preflight_dir/backend.started" || -e "$preflight_dir/frontend.started" ]]; then
  fail "service preflight must fail before starting child processes"
fi

term_dir="$tmp_dir/term"
mkdir -p "$term_dir"
backend_command="$(make_command "$signal_recorder" "$term_dir/backend.pid" "$term_dir/backend.term")"
frontend_command="$(make_command "$signal_recorder" "$term_dir/frontend.pid" "$term_dir/frontend.term")"
term_stack_group=""
start_owned_command term_stack_group "$term_dir/parent.log" env \
  CARTULARY_DEV_STACK_BACKEND_COMMAND="$backend_command" \
  CARTULARY_DEV_STACK_FRONTEND_COMMAND="$frontend_command" \
  CARTULARY_DEV_STACK_ARTIFACT_DIR="$term_dir/runtime" \
  CARTULARY_DEV_STACK_SKIP_SERVICE_PREFLIGHT=1 \
  CARTULARY_DEV_STACK_SKIP_READINESS=1 \
  "$DEV_STACK_SCRIPT"
cleanup_groups+=("$term_stack_group")
wait_for_path "$term_dir/backend.pid" "term backend pid"
wait_for_path "$term_dir/frontend.pid" "term frontend pid"
stop_owned_command "$term_stack_group" || fail "term parent settlement"
if owned_command_result "$term_stack_group"; then term_status=0; else term_status=$?; fi
assert_equals "$term_status" "143" "term shutdown status"
assert_equals "$(count_lines "$term_dir/backend.term")" "1" "term backend term count"
assert_equals "$(count_lines "$term_dir/frontend.term")" "1" "term frontend term count"
assert_process_stopped "$(tr -d '\n' <"$term_dir/backend.pid")" "term backend process"
assert_process_stopped "$(tr -d '\n' <"$term_dir/frontend.pid")" "term frontend process"
assert_contains "$(cat "$term_dir/parent.log")" "backend log: $term_dir/runtime/server.log" "term backend log output"
assert_contains "$(cat "$term_dir/parent.log")" "frontend log: $term_dir/runtime/web.log" "term frontend log output"

backend_exit_dir="$tmp_dir/backend-exits"
mkdir -p "$backend_exit_dir"
backend_command="$(make_command "$signal_recorder" "$backend_exit_dir/backend.pid" "$backend_exit_dir/backend.term" exit_after_path 0.2 0 "$backend_exit_dir/frontend.pid")"
frontend_command="$(make_command "$signal_recorder" "$backend_exit_dir/frontend.pid" "$backend_exit_dir/frontend.term")"
if CARTULARY_DEV_STACK_BACKEND_COMMAND="$backend_command" \
  CARTULARY_DEV_STACK_FRONTEND_COMMAND="$frontend_command" \
  run_dev_stack_case "$backend_exit_dir"; then
  backend_exit_status=0
else
  backend_exit_status=$?
fi
assert_equals "$backend_exit_status" "1" "backend-exits status"
assert_equals "$(count_lines "$backend_exit_dir/frontend.term")" "1" "backend-exits frontend term count"
assert_process_stopped "$(tr -d '\n' <"$backend_exit_dir/frontend.pid")" "backend-exits frontend process"

backend_readiness_dir="$tmp_dir/backend-readiness-fails"
mkdir -p "$backend_readiness_dir"
backend_command="$(make_command "$signal_recorder" "$backend_readiness_dir/backend.pid" "$backend_readiness_dir/backend.term" exit_after 0.2 1)"
frontend_command="$(make_command "$signal_recorder" "$backend_readiness_dir/frontend.pid" "$backend_readiness_dir/frontend.term")"
if CARTULARY_DEV_STACK_BACKEND_COMMAND="$backend_command" \
  CARTULARY_DEV_STACK_FRONTEND_COMMAND="$frontend_command" \
  CARTULARY_DEV_STACK_ARTIFACT_DIR="$backend_readiness_dir/runtime" \
  CARTULARY_DEV_STACK_SKIP_SERVICE_PREFLIGHT=1 \
  CARTULARY_DEV_STACK_READY_TIMEOUT_SECONDS=2 \
  "$DEV_STACK_SCRIPT" >"$backend_readiness_dir/stdout" 2>"$backend_readiness_dir/stderr"; then
  backend_readiness_status=0
else
  backend_readiness_status=$?
fi
assert_equals "$backend_readiness_status" "1" "backend-readiness-fails status"
assert_contains "$(cat "$backend_readiness_dir/stderr")" "run make db-migrate" "backend-readiness schema guidance"
assert_contains "$(cat "$backend_readiness_dir/stdout")" "backend log: $backend_readiness_dir/runtime/server.log" "backend-readiness backend log output"
assert_not_contains "$(cat "$backend_readiness_dir/stdout")" "frontend log:" "backend-readiness does not announce frontend"
if [[ -e "$backend_readiness_dir/frontend.pid" ]]; then
  fail "backend readiness failure must fail before starting frontend"
fi

frontend_exit_dir="$tmp_dir/frontend-exits"
mkdir -p "$frontend_exit_dir"
backend_command="$(make_command "$signal_recorder" "$frontend_exit_dir/backend.pid" "$frontend_exit_dir/backend.term")"
frontend_command="$(make_command "$signal_recorder" "$frontend_exit_dir/frontend.pid" "$frontend_exit_dir/frontend.term" exit_after 0.2 0)"
if CARTULARY_DEV_STACK_BACKEND_COMMAND="$backend_command" \
  CARTULARY_DEV_STACK_FRONTEND_COMMAND="$frontend_command" \
  run_dev_stack_case "$frontend_exit_dir"; then
  frontend_exit_status=0
else
  frontend_exit_status=$?
fi
assert_equals "$frontend_exit_status" "1" "frontend-exits status"
assert_equals "$(count_lines "$frontend_exit_dir/backend.term")" "1" "frontend-exits backend term count"
assert_process_stopped "$(tr -d '\n' <"$frontend_exit_dir/backend.pid")" "frontend-exits backend process"

port_conflict_dir="$tmp_dir/port-conflict"
mkdir -p "$port_conflict_dir/bin"
cat >"$port_conflict_dir/bin/ss" <<'EOF'
#!/usr/bin/env bash
printf 'State  Recv-Q Send-Q Local Address:Port Peer Address:Port Process\n'
printf 'LISTEN 0      4096       127.0.0.1:8080      0.0.0.0:*     users:(("fake-owner",pid=123,fd=4))\n'
EOF
chmod +x "$port_conflict_dir/bin/ss"
backend_command="$(make_command "$signal_recorder" "$port_conflict_dir/backend.pid" "$port_conflict_dir/backend.term")"
frontend_command="$(make_command "$signal_recorder" "$port_conflict_dir/frontend.pid" "$port_conflict_dir/frontend.term")"
if PATH="$port_conflict_dir/bin:$PATH" \
  CARTULARY_DEV_STACK_BACKEND_COMMAND="$backend_command" \
  CARTULARY_DEV_STACK_FRONTEND_COMMAND="$frontend_command" \
  run_dev_stack_case "$port_conflict_dir"; then
  port_conflict_status=0
else
  port_conflict_status=$?
fi
assert_equals "$port_conflict_status" "1" "port-conflict status"
assert_contains "$(cat "$port_conflict_dir/stderr")" "backend port 8080 is already in use" "port-conflict message"
assert_contains "$(cat "$port_conflict_dir/stderr")" "fake-owner" "port-conflict owner"
if [[ -e "$port_conflict_dir/backend.pid" || -e "$port_conflict_dir/frontend.pid" ]]; then
  fail "port-conflict must fail before starting child processes"
fi

env_dir="$tmp_dir/env"
mkdir -p "$env_dir"
backend_command="$(printf 'PID_FILE=%q TERM_FILE=%q ENV_FILE=%q MODE=exit_after EXIT_AFTER_SECONDS=0.2 EXIT_STATUS=0 %q' \
  "$env_dir/backend.pid" \
  "$env_dir/backend.term" \
  "$env_dir/backend.env" \
  "$signal_recorder")"
frontend_command="$(make_command "$signal_recorder" "$env_dir/frontend.pid" "$env_dir/frontend.term")"
if CARTULARY_DEV_STACK_BACKEND_COMMAND="$backend_command" \
  CARTULARY_DEV_STACK_FRONTEND_COMMAND="$frontend_command" \
  run_dev_stack_case "$env_dir"; then
  env_status=0
else
  env_status=$?
fi
assert_equals "$env_status" "1" "env status"
backend_env="$(cat "$env_dir/backend.env")"
assert_contains "$backend_env" "CARTULARY_CONFIG_FILE=$ROOT_DIR/configs/dev/config.toml" "env dev config"
assert_contains "$backend_env" "CARTULARY__BOOTSTRAP__FIRST_ADMIN_MANIFEST_PATH=$ROOT_DIR/configs/dev/bootstrap-admin.json" "env bootstrap manifest"
assert_contains "$backend_env" "CARTULARY_POSTGRES_POSTGRES_PRIMARY_RUNTIME_DSN=postgresql://cartulary_runtime_login@localhost:5432/cartulary?sslmode=verify-full&sslrootcert=%2Ffixture%2Fca.pem&sslcert=%2Ffixture%2Fclient.crt&sslkey=%2Ffixture%2Fclient.key" "env managed postgres runtime dsn"
assert_contains "$backend_env" "CARTULARY_S3_OBJECT_PRIMARY_BUCKET=cartulary" "env managed object bucket"
assert_not_contains "$backend_env" "CARTULARY_POSTGRES_DSN=" "env e2e dsn"
assert_not_contains "$backend_env" "CARTULARY_ENABLE_TEST_ROUTES=" "env test routes"
assert_not_contains "$backend_env" "CARTULARY_PLAYWRIGHT_STATE_DIR=" "env playwright state"
assert_not_contains "$backend_env" "CARTULARY_WEB_E2E_RUNTIME_ROOT=" "env e2e runtime root"
assert_not_contains "$backend_env" "CARTULARY__ROOTS__DATABASE_STORAGE__PATH=" "env e2e storage root"

custom_env_dir="$tmp_dir/custom-env"
mkdir -p "$custom_env_dir"
backend_command="$(printf 'PID_FILE=%q TERM_FILE=%q ENV_FILE=%q MODE=exit_after EXIT_AFTER_SECONDS=0.2 EXIT_STATUS=0 %q' \
  "$custom_env_dir/backend.pid" \
  "$custom_env_dir/backend.term" \
  "$custom_env_dir/backend.env" \
  "$signal_recorder")"
frontend_command="$(make_command "$signal_recorder" "$custom_env_dir/frontend.pid" "$custom_env_dir/frontend.term")"
if CARTULARY_POSTGRES_POSTGRES_PRIMARY_RUNTIME_DSN='postgresql://cartulary_runtime_login@custom.example:15432/customdb?sslmode=verify-full&sslrootcert=%2Ffixture%2Fca.pem&sslcert=%2Ffixture%2Fclient.crt&sslkey=%2Ffixture%2Fclient.key' \
  CARTULARY_DEV_STACK_BACKEND_COMMAND="$backend_command" \
  CARTULARY_DEV_STACK_FRONTEND_COMMAND="$frontend_command" \
  run_dev_stack_case "$custom_env_dir"; then
  custom_env_status=0
else
  custom_env_status=$?
fi
assert_equals "$custom_env_status" "1" "custom env status"
custom_backend_env="$(cat "$custom_env_dir/backend.env")"
assert_contains "$custom_backend_env" "CARTULARY_POSTGRES_POSTGRES_PRIMARY_RUNTIME_DSN=postgresql://cartulary_runtime_login@custom.example:15432/customdb?sslmode=verify-full&sslrootcert=%2Ffixture%2Fca.pem&sslcert=%2Ffixture%2Fclient.crt&sslkey=%2Ffixture%2Fclient.key" "custom env preserves managed postgres runtime dsn"
assert_not_contains "$custom_backend_env" "CARTULARY_POSTGRES_POSTGRES_PRIMARY_RUNTIME_DSN=postgresql://cartulary_runtime_login@localhost:5432/cartulary?sslmode=verify-full&sslrootcert=%2Ffixture%2Fca.pem&sslcert=%2Ffixture%2Fclient.crt&sslkey=%2Ffixture%2Fclient.key" "custom env does not force default runtime dsn"

# Cleanup failure must be visible without replacing an earlier workload result.
for primary in 0 17; do
  cleanup_case="$tmp_dir/cleanup-$primary"
  mkdir -p "$cleanup_case"
  if bash -c '
    source "$1"
    stop_dev_command() { printf "%s\n" "$3" >>"$2"; return 12; }
    FRONTEND_PORT="$3"; BACKEND_PORT="$3"
    trap on_exit EXIT
    exit "$4"
  ' fixture "$DEV_STACK_SCRIPT" ignored "$cleanup_case/releases" "$primary" >"$cleanup_case/stdout" 2>"$cleanup_case/stderr"; then
    cleanup_status=0
  else
    cleanup_status=$?
  fi
  expected="$primary"
  if [[ "$primary" -eq 0 ]]; then expected=12; fi
  assert_equals "$cleanup_status" "$expected" "cleanup primary precedence"
  assert_equals "$(count_lines "$cleanup_case/releases")" 2 "independent cleanup attempts"
  assert_contains "$(cat "$cleanup_case/stderr")" "dev stack cleanup failed" "cleanup failure diagnostic"
done

# A cancellation delivered after native readiness but before shell publication
# must leave a registered handle for the exit trap, never an untracked child.
if bash -s -- "$ROOT_DIR" <<'FIXTURE'
set -euo pipefail
source "$1/tools/harness/readiness/process-lifecycle.sh"
fixture_parent=$BASHPID
fixture_binary="${CARTULARY_HARNESS_RUNTIME_BIN:-$1/$CARTULARY_LAYOUT_TOOLBIN/cartulary-harness}"
lifecycle_native() {
  "$fixture_binary" owned-command "$@" || return $?
  if [[ "$1" == ready ]]; then kill -TERM "$fixture_parent"; fi
}
fixture_group=""
trap 'stop_owned_command "$fixture_group"' EXIT
lifecycle_install_signal_traps
status=0
start_owned_command fixture_group "" sleep 60 || status=$?
[[ "$status" -eq 143 && -n "$fixture_group" ]]
lifecycle_shutdown_requested
owned_command_running "$fixture_group"
stop_owned_command "$fixture_group"
trap - EXIT
FIXTURE
then
  :
else
  fail "cancellation lost an in-flight native acquisition"
fi
