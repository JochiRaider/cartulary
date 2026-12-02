#!/usr/bin/env bash
# Test composition consumes a single Make producer receipt; it never builds images.

# The stage functions append a named span to the unit's execution record, when
# the invocation has one (the shell form of
# tools/harness/runtime/unit-execution-record.mjs). The record is an
# observation: it never changes a command's status.
#
# record_stage <name> <command...> runs the command as one stage.
#
# next_stage <name> suits a linear script, whose steps each run until the next
# begins: it ends the stage in progress and begins <name>. end_stage ends the
# last one; a script calls it from its EXIT trap, so that the stage it stopped
# in is recorded too.
#
# The clock is the shell's own, EPOCHREALTIME in microseconds, and not
# `date +%s%3N`: the reference platform's date (uutils 0.10.0) prints %3N
# without the leading zeros of the nanoseconds, so one reading in ten was up
# to 0.9 s late and a short stage could end before it began.
append_stage() {
  local name="$1" start="$2"
  [[ -n "${CARTULARY_UNIT_EXECUTION_RECORD:-}" ]] || return 0
  (
    umask 077
    printf '{"stage":{"name":"%s","start_unix_ms":%s,"duration_ms":%s}}\n' "$name" "$start" "$((${EPOCHREALTIME/[.,]/} / 1000 - start))" >>"$CARTULARY_UNIT_EXECUTION_RECORD"
  ) 2>/dev/null || true
}
record_stage() {
  local name="$1" start status=0
  shift
  start="$((${EPOCHREALTIME/[.,]/} / 1000))"
  "$@" || status=$?
  append_stage "$name" "$start"
  return "$status"
}
package_stage_name=""
package_stage_start=""
end_stage() {
  if [[ -n "$package_stage_name" ]]; then append_stage "$package_stage_name" "$package_stage_start"; fi
  package_stage_name=""
}
next_stage() {
  end_stage
  package_stage_name="$1"
  package_stage_start="$((${EPOCHREALTIME/[.,]/} / 1000))"
}
consume_package_release() {
  local root="$1" installation="$2" evidence="$3" extracted status=0
  extracted="$(mktemp -d "${CARTULARY_PACKAGE_TEMP_DIR:?native package temporary directory required}/package-extract.XXXXXXXX")"
  if ! record_stage "unpack package" "${NODE_BIN:-node}" "$root/tools/release-evidence/package-release.mjs" unpack "$extracted" >"$evidence/package.json"; then status=1; fi
  if [[ "$status" == 0 ]]; then
    rmdir "$installation" || status=1
    if [[ "$status" == 0 ]] && ! record_stage "install package" "$extracted/release/assets/scripts/install.sh" "$installation" >"$evidence/installation.log"; then status=1; fi
  fi
  rm -rf -- "$extracted"
  [[ "$status" == 0 ]] || return 1
  # These caller bindings select only the installed, verified payload.
  # shellcheck disable=SC2034
  PACKAGE_DIR="$installation/release/assets"
  # shellcheck disable=SC2034
  package_image="$(jq -r '.images[] | select(.role=="application") | .id' "$evidence/package.json")"
  # shellcheck disable=SC2034
  package_postgres_image="$(jq -r '.images[] | select(.role=="postgres") | .id' "$evidence/package.json")"
  export CARTULARY_INSTALLATION_DIR="$installation"
}
