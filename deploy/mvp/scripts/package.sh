#!/usr/bin/env bash
set -euo pipefail
shopt -s inherit_errexit
SCRIPT_DIR="$(unset CDPATH && cd -- "$(dirname "$0")" && pwd -P)"
# shellcheck source=deploy/mvp/scripts/package-common.sh
source "$SCRIPT_DIR/package-common.sh"
operation="${1:-}"
case "$operation" in start|stop|backup-create|backup-export|restore-bundle|restore-verify-due) shift;; *) package_fail "supported operations: start, stop, backup-create, backup-export, restore-bundle, restore-verify-due";; esac

# From here every exit writes one cartulary.package_operation_result.v2 line.
# Arguments, configuration, release identity, the lock and preflight are the
# `admitted` gate; each later child runs through package_step.
package_operation_id=
stopped_container=
private_container=
started_container=
starting_public=false
restart_required=false
restart_result=not_required
cleanup_result=succeeded
gate=admitted
package_step_source=none
package_step_out='' package_step_err='' package_step_out_pid='' package_step_err_pid=''
PACKAGE_STEP_DIR=
# The operation's own streams. A signal can end the operation while a step
# runs a shell function, whose redirections still point this shell at the
# step's pipes; cleanup takes these back first, or the step's copies would
# never see the end of their input and the result line would join the step's.
exec {package_stdout}>&1 {package_stderr}>&2
cleanup() {
  local status=$?
  local primary_status=$status reason=null
  trap - EXIT INT TERM
  exec 1>&"$package_stdout" 2>&"$package_stderr"
  package_step_settle
  if [[ "$primary_status" != 0 ]]; then reason="\"$(package_step_reason)\""; fi
  if [[ -n "$PACKAGE_STEP_DIR" ]] && ! rm -rf -- "$PACKAGE_STEP_DIR"; then cleanup_result=failed; status=1; fi
  if [[ -n "$private_container" ]]; then
    if ! docker rm -f "$private_container" >/dev/null 2>&1; then cleanup_result=failed; status=1; fi
  fi
  if [[ "$operation" == start && "$status" != 0 && "$starting_public" == true ]]; then
    if [[ -z "$started_container" ]]; then started_container="$(package_running)" || cleanup_result=failed; fi
    if [[ -n "$started_container" ]] && ! docker stop "$started_container" >/dev/null 2>&1; then cleanup_result=failed; fi
  fi
  # Only an operation that recorded itself as pending owns containers and that
  # record; a rejected contender never touches another operation's state.
  if [[ -n "$package_operation_id" ]]; then
    local active_owned
    if ! active_owned="$(docker ps -q --filter "label=cartulary.package.operation=${package_operation_id}")" || [[ -n "$active_owned" ]]; then
      cleanup_result=failed
      restart_result=blocked
      restart_required=false
      status=1
    fi
  fi
  if [[ "$restart_required" == true && -n "$stopped_container" ]]; then
    restart_result=failed
    if docker start "$stopped_container" >/dev/null 2>&1 && package_ready_public; then restart_result=succeeded; else status=1; fi
  fi
  if [[ -n "$package_operation_id" && "$cleanup_result" == succeeded ]]; then rm -f -- "$pending_file"; fi
  printf '{"schema_id":"cartulary.package_operation_result.v2","operation":"%s","gate":"%s","reason":%s,"operation_exit_code":%d,"exit_code":%d,"restart":"%s","cleanup":"%s"}\n' "$operation" "$gate" "$reason" "$primary_status" "$status" "$restart_result" "$cleanup_result" >&2
  exit "$status"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
PACKAGE_STEP_DIR="$(mktemp -d)"

export_parent=
export_name=
bundle_directory=
restore_arguments=()
restore_operation_id=
stale_acknowledgement=
if [[ "$operation" == backup-export ]]; then
  [[ $# == 1 && "$1" == /* && "$1" != */ && "$1" != *'/../'* && "$1" != *'/./'* ]] || package_fail "backup-export requires an absolute output directory"
  export_parent="$(dirname -- "$1")"
  export_name="$(basename -- "$1")"
  [[ "$export_name" != . && "$export_name" != .. && "$export_name" != *'$'* && "$export_name" != *'`'* ]] || package_fail "invalid output directory"
  package_path "$export_parent" "export parent"
elif [[ "$operation" == restore-bundle ]]; then
  [[ $# -ge 2 ]] || package_fail "restore-bundle requires an absolute bundle directory and exact backup UUID"
  bundle_directory="$1"
  package_path "$bundle_directory" "bundle directory"
  [[ "$2" =~ ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$ ]] || package_fail "exact backup UUID is required"
  restore_arguments=(--confirm-backup-set-id "$2")
  shift 2
  while [[ $# -gt 0 ]]; do
    [[ $# -ge 2 && ( "$1" == --acknowledge-stale-backup || "$1" == --operation-id ) && "$2" =~ ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$ ]] || package_fail "unsupported restore argument"
    case "$1" in
      --operation-id)
        [[ -z "$restore_operation_id" ]] || package_fail "duplicate restore operation ID"
        restore_operation_id="$2";;
      --acknowledge-stale-backup)
        [[ -z "$stale_acknowledgement" ]] || package_fail "duplicate stale acknowledgement"
        stale_acknowledgement="$2"
        restore_arguments+=("$1" "$2");;
    esac
    shift 2
  done
else
  [[ $# == 0 ]] || package_fail "unexpected operation argument"
fi
package_load
for required in flock jq curl timeout; do command -v "$required" >/dev/null || package_fail "required package runtime tool is unavailable"; done

# A Docker deployment, not a working-directory spelling, owns the host lock.
# Different OS principals cannot operate the same registry accidentally.
lock_root=/tmp/cartulary-package-operations
if [[ ! -e "$lock_root" ]]; then mkdir -m 0700 -- "$lock_root" 2>/dev/null || true; fi
[[ -d "$lock_root" && ! -L "$lock_root" && "$(stat -c %u -- "$lock_root")" == "$UID" && "$(stat -c %a -- "$lock_root")" == 700 ]] || package_fail "package operation lock registry is unavailable"
daemon_id="$(docker info --format '{{.ID}}')"
[[ -n "$daemon_id" ]] || package_fail "Docker deployment identity is unavailable"
lock_identity="$(printf '%s\n%s\n' "$daemon_id" "$CARTULARY_MVP_COMPOSE_PROJECT_NAME" | sha256sum | cut -d ' ' -f 1)"
exec {package_lock}>"${lock_root}/${lock_identity}.lock"
flock -n "$package_lock" || package_fail "another package operation is active"
pending_file="${lock_root}/${lock_identity}.pending"
if [[ -e "$pending_file" || -L "$pending_file" ]]; then
  package_file "$pending_file"
  pending_id="$(cat "$pending_file")"
  [[ "$pending_id" =~ ^[0-9a-f-]{36}$ ]] || package_fail "interrupted package evidence is invalid"
  [[ -z "$(docker ps -q --filter "label=cartulary.package.operation=${pending_id}")" ]] || package_fail "interrupted operation still owns a running container; inspect it before retrying"
  rm -- "$pending_file"
fi
package_preflight >/dev/null
package_operation_id="$(cat /proc/sys/kernel/random/uuid)"
printf '%s\n' "$package_operation_id" >"$pending_file"
sync -f "$pending_file"

package_running() {
  local id
  id="$(compose ps --status running -q app)"
  [[ -z "$id" || "$id" =~ ^[0-9a-f]{64}$ ]] || package_fail "ambiguous application container identity"
  printf '%s' "$id"
}
package_stop_app() {
  stopped_container="$(package_running)"
  if [[ -n "$stopped_container" ]]; then docker stop "$stopped_container" >/dev/null; fi
}
package_ready_public() {
  # Arguments are intentionally expanded by the bounded child shell.
  # shellcheck disable=SC2016
  timeout 120 bash -c '
    until curl --cacert "$1/ca.pem" --tlsv1.3 --tls-max 1.3 --max-time 5 --silent --fail "https://localhost:$2/readyz" >/dev/null 2>&1; do sleep 1; done
  ' _ "$CARTULARY_TLS_DIR" "$CARTULARY_HTTP_PORT"
}
package_backup() {
  compose run --rm --no-deps --entrypoint /usr/local/bin/cartulary-operator recovery-operator \
    backup create --source-config-file "$SOURCE_CONFIG_CONTAINER"
}
# Compose run does not publish the service ports. Bootstrap and startup
# recovery finish privately before the stopped-app baseline is captured.
package_private_bootstrap() {
  # shellcheck disable=SC2016
  timeout 120 bash -c '
    until docker exec "$1" /usr/local/bin/cartulary-operator package readiness >/dev/null 2>&1; do
      [[ "$(docker inspect --format "{{.State.Running}}" "$1")" == true ]] || exit 1
      sleep 1
    done
  ' _ "$private_container"
  docker stop "$private_container" >/dev/null
  docker rm "$private_container" >/dev/null
  private_container=
}
# Only a missing retained backup is repaired here; any other inspection
# failure ends the step with Recovery's own result as its last output line.
package_backup_freshness() {
  local inspection status=0
  inspection="$(compose run --rm --no-deps --entrypoint /usr/local/bin/cartulary-operator recovery-operator backup inspect latest)" || status=$?
  printf '%s\n' "$inspection"
  if ((status == 0)); then return 0; fi
  jq -e '.error.code == "backup_set_not_found" and .error.reason_code == "no_successful_retained_backup"' <<<"$inspection" >/dev/null || return "$status"
  package_backup
}

# Package provisioning is private; Recovery owns proof policy and publication.
# shellcheck source=deploy/mvp/scripts/package-verification.sh
source "$SCRIPT_DIR/package-verification.sh"

# Operation level: every child runs through package_step.
case "$operation" in
  stop)
    package_step quiesce none package_stop_app
    package_complete;;
  backup-create)
    package_step quiesce none package_stop_app
    restart_required=true
    package_step --publish capture recovery package_backup
    package_complete;;
  backup-export)
    package_step --publish export recovery compose run --rm --no-deps --volume "${export_parent}:/transfer-output" \
      --entrypoint /usr/local/bin/cartulary-operator recovery-operator \
      backup export latest --source-config-file "$SOURCE_CONFIG_CONTAINER" --output-directory "/transfer-output/${export_name}"
    package_complete;;
  restore-bundle)
    package_step admitted none package_running
    [[ -z "$(package_step_stdout)" ]] || package_fail "restore target application must be stopped"
    package_step dependencies none compose up -d --wait --force-recreate postgres seaweedfs-s3
    # Existing targets must be admitted by Recovery without migration writes.
    package_step target_inspection none compose exec -T --user postgres postgres psql -U postgres -d "$POSTGRES_DB" -Atc "SELECT to_regclass('public.goose_db_version') IS NOT NULL"
    if [[ "$(package_step_stdout)" != t ]]; then
      package_step migration migrate compose run --rm --no-deps migrate up
    fi
    package_step object_initialization objects package_initialize_objects run --rm --no-deps object-store-init
    package_step --publish restore recovery compose run --rm --no-deps --volume "${bundle_directory}:/transfer-input:ro" \
      --entrypoint /usr/local/bin/cartulary-operator recovery-operator \
      restore bundle --bundle-directory /transfer-input --target-config-file "$SOURCE_CONFIG_CONTAINER" \
      --operation-id "${restore_operation_id:-$package_operation_id}" "${restore_arguments[@]}"
    echo 'restore completed with application stopped; run package start to establish fresh protection and readiness' >&2
    package_complete;;
  restore-verify-due)
    package_verify --publish
    package_complete;;
  start)
    package_step quiesce none package_stop_app
    package_step dependencies none compose up -d --wait --force-recreate postgres seaweedfs-s3
    package_step migration migrate compose run --rm --no-deps migrate up
    package_step object_initialization objects package_initialize_objects run --rm --no-deps object-store-init
    package_step private_bootstrap none compose run -d --no-deps --name "${CARTULARY_MVP_COMPOSE_PROJECT_NAME}-bootstrap" --label cartulary.package.bootstrap=true app
    private_container="$(package_step_stdout)"
    [[ "$private_container" =~ ^[0-9a-f]{64}$ ]] || package_fail "private bootstrap container identity is unavailable"
    package_step private_bootstrap none package_private_bootstrap
    package_step backup_freshness recovery package_backup_freshness
    package_verify
    starting_public=true
    package_step serving none compose up -d --no-deps --force-recreate app
    package_step serving none package_running
    started_container="$(package_step_stdout)"
    [[ -n "$started_container" ]] || package_fail "application container did not start"
    package_step public_readiness none package_ready_public
    echo 'package ready; start the guest maintenance timers for this operating session' >&2
    package_complete;;
esac
