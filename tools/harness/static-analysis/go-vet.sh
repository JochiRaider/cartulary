#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(unset CDPATH && cd -- "$(dirname "$0")/../../.." && pwd)"
NODE_BIN="${NODE_BIN:?NODE_BIN is required}"

# shellcheck source=tools/harness/generated-artifacts/generated-artifacts.sh
# shellcheck disable=SC1091
source "$ROOT_DIR/tools/harness/generated-artifacts/generated-artifacts.sh"

# shellcheck source=tools/harness/static-analysis/go-lint-modules.sh
# shellcheck disable=SC1091
source "$ROOT_DIR/tools/harness/static-analysis/go-lint-modules.sh"

# Each build tag set a registered producer builds Go with is a shipped build
# configuration, and no catalog row compiles tests in one. Read the sets from
# the producer registry before vetting anything: a registry that cannot be
# read fails here instead of skipping a configuration.
if ! tag_set_output="$("$NODE_BIN" "$ROOT_DIR/tools/harness/static-analysis/go-vet-tag-sets.mjs" "$ROOT_DIR")"; then
  echo "go vet cannot read the build tag sets in tools/harness_producers.json" >&2
  exit 1
fi
tag_sets=()
if [[ -n "$tag_set_output" ]]; then
  mapfile -t tag_sets <<<"$tag_set_output"
fi

cartulary_lint_go_modules "$ROOT_DIR" cartulary_filter_authored_go_packages "${GO:-go}" vet

# Vet every package again under each set, so a file that compiles only
# without the set's tags, a test included, fails lint.
for tags in "${tag_sets[@]}"; do
  status=0
  cartulary_lint_go_modules --tags="$tags" "$ROOT_DIR" cartulary_filter_authored_go_packages "${GO:-go}" vet || status=$?
  if ((status != 0)); then
    echo "go vet failed under build tags $tags from tools/harness_producers.json: every package, tests included, must also compile with them" >&2
    exit "$status"
  fi
done
