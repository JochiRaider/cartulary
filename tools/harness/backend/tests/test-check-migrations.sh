#!/usr/bin/env bash
set -euo pipefail
# The test runs Make and harness tools as a user would, outside the run
# context and presentation inputs of the unit that runs it.
unset CARTULARY_TEST_TARGET VERBOSE CI_VERBOSE

ROOT_DIR="$(unset CDPATH && cd -- "$(dirname "$0")/../../../.." && pwd)"
cleanup_paths=()

# shellcheck source=tools/harness/test-support/harness-scratch.sh
source "${ROOT_DIR}/tools/harness/test-support/harness-scratch.sh"
# shellcheck source=tools/harness/contract/schema-id.sh
source "${ROOT_DIR}/tools/harness/contract/schema-id.sh"

cleanup() {
  local path
  for path in "${cleanup_paths[@]}"; do
    rm -rf "${path}"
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
    fail "${label}: expected [${expected}], got [${actual}]"
  fi
}

assert_contains() {
  local haystack="$1"
  local needle="$2"
  local label="$3"

  if [[ "$haystack" != *"$needle"* ]]; then
    fail "${label}: expected output to contain [${needle}]"
  fi
}

write_migration() {
  local file="$1"
  local statement="$2"

  printf -- '-- +goose Up\n%s\n-- +goose Down\nSELECT 1;\n' "$statement" >"$file"
}

history_entry() {
  local file="$1"
  local name

  name="$(basename "$file")"
  printf '{"version":%d,"filename":"%s","sha256":"%s"}' "$((10#${name%%_*}))" "$name" "$(sha256sum "$file" | awk '{print $1}')"
}

write_history() {
  local repo="$1"
  shift
  local file
  local entries=()

  for file in "$@"; do
    entries+=("$(history_entry "$file")")
  done
  (
    IFS=,
    printf '{"schema_id":"%s","migration_root":"db/migrations","entries":[%s]}\n' \
      "$(cartulary_schema_id migration_history_manifest)" "${entries[*]}"
  ) >"${repo}/tools/migration_history_manifest.json"
}

# Set `repo` to a scratch repository whose two migrations match their record.
new_history_repo() {
  repo="$(cartulary_harness_mktemp_dir check-migration-history.XXXXXX)"
  cleanup_paths+=("$repo")
  mkdir -p "${repo}/db/migrations" "${repo}/tools"
  write_migration "${repo}/db/migrations/00001_bootstrap.sql" "SELECT 1;"
  write_migration "${repo}/db/migrations/00002_owner_repair.sql" "SELECT 2;"
  write_history "$repo" "${repo}"/db/migrations/*.sql
}

expect_history() {
  local want_status="$1"
  local needle="$2"
  local label="$3"
  local output
  local status=0

  output="$(node "${ROOT_DIR}/tools/harness/generated-artifacts/database-contract-drift/migration-history-cli.mjs" --root "$repo" 2>&1)" || status=$?
  assert_equals "$status" "$want_status" "${label} status"
  assert_contains "$output" "$needle" "${label} output"
}

new_history_repo
expect_history 0 "migration history check passed: 2 migrations match their record" "matching record"

# An author copies the entry of a new migration from the refusal.
write_migration "${repo}/db/migrations/00003_added.sql" "SELECT 3;"
expect_history 1 "$(history_entry "${repo}/db/migrations/00003_added.sql")" "migration without an entry"
write_history "$repo" "${repo}"/db/migrations/*.sql
expect_history 0 "3 migrations match" "recorded new migration"
rm "${repo}/db/migrations/00003_added.sql"
expect_history 1 "records 00003_added.sql, which db/migrations does not hold" "entry without a migration"

new_history_repo
mv "${repo}/db/migrations/00002_owner_repair.sql" "${repo}/db/migrations/00002_renamed.sql"
expect_history 1 "records version 2 as 00002_owner_repair.sql, but db/migrations holds 00002_renamed.sql" "renamed migration"

new_history_repo
mv "${repo}/db/migrations/00002_owner_repair.sql" "${repo}/db/migrations/00003_owner_repair.sql"
expect_history 1 "expected 00002, found 00003_owner_repair.sql" "version gap"

for misnamed in 0003_short.sql 00003_doubled__separator.sql 00003_Capital.sql; do
  new_history_repo
  write_migration "${repo}/db/migrations/${misnamed}" "SELECT 3;"
  expect_history 1 "${misnamed} must be named with five digits" "misnamed migration ${misnamed}"
done

# A regeneration must not make an edited migration pass, so the real catalog is
# edited and regenerated in a scratch repository.
new_history_repo
rm "${repo}"/db/migrations/*.sql
mkdir -p "${repo}/contracts/recovery/fixtures"
cp "${ROOT_DIR}"/db/migrations/*.sql "${repo}/db/migrations/"
cp -R "${ROOT_DIR}/db/queries" "${repo}/db/queries"
cp "${ROOT_DIR}/contracts/recovery/fixtures/recovery-state-catalog.v3.json" "${repo}/contracts/recovery/fixtures/"
cp "${ROOT_DIR}/tools/migration_history_manifest.json" "${repo}/tools/"
expect_history 0 "match their record" "accepted catalog"
first_migration="$(find "${repo}/db/migrations" -name '00001_*.sql')"
sed -i '0,/^-- +goose Up$/s//&\n-- edited after acceptance/' "$first_migration"
(cd "$repo" && node "${ROOT_DIR}/tools/database-migrations/generate-catalog-projections.mjs")
[[ -s "${repo}/tools/schema_object_ownership_manifest.json" ]] || fail "the scratch regeneration wrote no ownership manifest"
expect_history 1 "An accepted migration never changes" "edited and regenerated migration"
