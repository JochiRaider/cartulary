#!/usr/bin/env bash
# Private composition; the caller holds package exclusion. Due verification is
# three steps, each a gate of its own. With --publish, the final Recovery result
# is the operation's own output.
package_verify() {
  local publish=()
  if [[ "${1:-}" == --publish ]]; then publish=(--publish); fi
  package_step verification_target none package_verify_target_root
  package_step verification_target none compose exec -T --user postgres postgres psql -U postgres -d postgres -Atc "SELECT count(*) FROM pg_database WHERE datname = '${RESTORE_VERIFY_POSTGRES_DB}'"
  if [[ "$(package_step_stdout)" == 0 ]]; then
    package_step verification_target none compose exec -T --user postgres postgres createdb -U postgres "$RESTORE_VERIFY_POSTGRES_DB"
    package_step verification_target none compose exec -T --user postgres -e "PGDATABASE=${RESTORE_VERIFY_POSTGRES_DB}" postgres /docker-entrypoint-initdb.d/010-cartulary-provision.sh
  fi
  # The database is kept between verifications, and Recovery restores only
  # into a target at this release's migration position. Migrate it every time,
  # so that one an earlier release created is brought to this release's.
  package_step verification_target migrate compose run --rm --no-deps \
    --volume "${TARGET_CONFIG_HOST}:${TARGET_CONFIG_CONTAINER}:ro" \
    --volume "${TARGET_ROOT_HOST}:${TARGET_ROOT_CONTAINER}:ro" \
    --entrypoint /usr/local/bin/cartulary-migrate \
    restore-verify-migrate up
  package_step verification_object_initialization objects package_initialize_objects run --rm --no-deps \
    --volume "${TARGET_CONFIG_HOST}:${TARGET_CONFIG_CONTAINER}:ro" \
    --volume "${TARGET_ROOT_HOST}:${TARGET_ROOT_CONTAINER}" \
    --entrypoint /usr/local/bin/cartulary-operator \
    restore-verify-operator object-store init -config "$TARGET_CONFIG_CONTAINER"
  package_step "${publish[@]}" verification recovery compose run --rm --no-deps \
    --volume "${SOURCE_CONFIG_HOST}:${SOURCE_CONFIG_CONTAINER}:ro" \
    --volume "${TARGET_CONFIG_HOST}:${TARGET_CONFIG_CONTAINER}:ro" \
    --volume "${TARGET_ROOT_HOST}:${TARGET_ROOT_CONTAINER}" \
    --entrypoint /usr/local/bin/cartulary-operator \
    restore-verify-operator restore-verify due \
    --source-config-file "$SOURCE_CONFIG_CONTAINER" \
    --target-config-file "$TARGET_CONFIG_CONTAINER"
}

package_verify_target_root() {
  if [[ -d "$TARGET_ROOT_HOST" ]]; then return 0; fi
  mkdir -p "$TARGET_ROOT_HOST"
  compose run --rm --no-deps --user 0 \
    --volume "${TARGET_ROOT_HOST}:/target" --entrypoint /bin/sh postgres \
    -c 'chown 65532:65532 /target && chmod 0700 /target'
}
