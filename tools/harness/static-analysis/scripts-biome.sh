#!/usr/bin/env bash
set -euo pipefail

# shellcheck source=tools/workspace_layout.generated.sh
source "$(dirname -- "${BASH_SOURCE[0]}")/../../workspace_layout.generated.sh"

ROOT_DIR="$(unset CDPATH && cd -- "$(dirname "$0")/../../.." && pwd)"
NODE_RUNTIME_DIR="${NODE_RUNTIME_DIR:-${ROOT_DIR}/${CARTULARY_LAYOUT_NODE_RUNTIME}}"
PNPM_BIN="${PNPM:-${NODE_RUNTIME_DIR}/bin/pnpm}"

if [[ ! -x "${PNPM_BIN}" ]]; then
  echo "repo-local pnpm was not found at ${PNPM_BIN}; run make bootstrap PART=frontend" >&2
  exit 1
fi

path_prefix="${NODE_RUNTIME_DIR}/bin:${PATH}"
corepack_home="${NODE_RUNTIME_DIR}/corepack"
biome_root_flags=(
  --config-path "${ROOT_DIR}/biome.json"
  --vcs-root "${ROOT_DIR}"
  --vcs-enabled=true
  --vcs-client-kind=git
  --vcs-use-ignore-file=true
)
# The repository's own JavaScript and TypeScript: the harness and tooling
# modules under tools/. Which files those are is biome.json's to say (its
# includes name the module extensions and leave out generated modules), so
# the wrapper names the tree and asks Git nothing.
scope=(tools)

# Lint only: these modules are not formatted by Biome.
command=(
  "${PNPM_BIN}"
  --dir "${ROOT_DIR}"
  exec
  biome
  check
  "${biome_root_flags[@]}"
  --formatter-enabled=false
  --assist-enabled=false
  --reporter=summary
  --diagnostic-level=warn
  --error-on-warnings
)

if [[ "$#" -gt 0 ]]; then
  command+=("$@")
fi

command+=("${scope[@]}")

env PATH="${path_prefix}" COREPACK_HOME="${corepack_home}" "${command[@]}"
