#!/usr/bin/env bash
set -euo pipefail
bash ./tools/harness/readiness/go-toolchain-readiness.sh ensure
qualified_go="$(bash ./tools/harness/readiness/go-toolchain-readiness.sh resolve)"
mkdir -p "${GO_TMP_DIR:?}"
runtime_work="$(mktemp -d "$GO_TMP_DIR/reference-pack-runtime.XXXXXXXX")"
runtime_closure="$runtime_work/packages.json"
trap 'rm -rf -- "$runtime_work"' EXIT
# The unit's pinned Go environment applies (TH-HARNESS Section 3.3); only
# the module source and the caches are set here.
env GOPROXY=off \
  GOCACHE="${GO_CACHE_DIR:?}" GOMODCACHE="${GO_MOD_CACHE_DIR:?}" GOTMPDIR="$GO_TMP_DIR" \
  "${GO:?}" list -mod=readonly -deps -json ./cmd/... > "$runtime_closure"
"${NODE_BIN:?}" tools/reference-pack-modules/runtime-qualify.mjs "$runtime_closure" > "$runtime_work/static.json"
env GOPROXY=off \
  GOCACHE="$GO_CACHE_DIR" GOMODCACHE="$GO_MOD_CACHE_DIR" GOTMPDIR="$GO_TMP_DIR" \
  "$GO" list -mod=readonly -deps -json ./tools/contractgen > "$runtime_work/generator-packages.json"
"$NODE_BIN" tools/reference-pack-modules/application-isolation.mjs "$runtime_closure" "$runtime_work" "$qualified_go" "$GO_MOD_CACHE_DIR" "${REFERENCE_PACK_GENERATION_PROFILE:?}"
# The inputs the application's sandbox bound are this check's reads from the
# checkout (G120): the runtime holds them to the check's closure before it
# records a result.
# The runtime reads it as a private file (owner-only, mode 0600).
if [[ -n "${CARTULARY_STEP_ARTIFACT_DIR:-}" ]]; then
  umask 077
  "$NODE_BIN" --input-type=module -e 'import { readFileSync } from "node:fs"; process.stdout.write(JSON.parse(readFileSync(process.argv[1], "utf8")).inputs.join("\n") + "\n");' \
    "$runtime_work/isolation.json" >"$CARTULARY_STEP_ARTIFACT_DIR/sandbox-inputs.txt"
fi
cat "$runtime_work/static.json"
