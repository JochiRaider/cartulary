#!/usr/bin/env bash
set -euo pipefail

# Explicit setup owns module acquisition; review only validates this state.
if [[ "${CARTULARY_PREPARATION_POLICY:-}" == installed_only ]]; then
  exit 2
fi
# Go runs under the pinned environment its entry gives it (TH-HARNESS
# Section 3.3): no workspace, no environment file, no VCS stamping and the
# pinned toolchain. This script states none of it again.
if [[ "${GOENV:-}" != off || "${GOWORK:-}" != off || "${GOFLAGS:-}" != *-buildvcs=false* || -z "${GOTOOLCHAIN:-}" ]]; then
  echo 'install-go-dependencies.sh needs the pinned Go environment; run make bootstrap PART=go' >&2
  exit 2
fi
# How to reach the network is the caller's (G124): the caller's own network
# settings are passed on explicitly, and the other settings of the caller's
# Go environment file are named and left out.
# shellcheck source=tools/harness/readiness/caller-go-network.sh
source "$(dirname -- "${BASH_SOURCE[0]}")/caller-go-network.sh"
network="$(caller_go_network "${GO:?}")"
while IFS= read -r setting; do
  export "${setting?}"
done <<<"$network"
caller_go_settings_left_out "$GO"
if [[ "${1:-}" == --all ]]; then
  bash "$0" --analysis
  exec bash "$0"
fi
mkdir -p "${GO_CACHE_DIR:?}" "${GO_MOD_CACHE_DIR:?}" "${GO_TMP_DIR:?}"
if [[ "${1:-}" == --analysis ]]; then
  root_dir="$(unset CDPATH && cd -- "$(dirname "$0")/../../.." && pwd)"
  cd "$root_dir/tools/go-analysis"
  env GOTELEMETRY=off \
    GOCACHE="$GO_CACHE_DIR" GOMODCACHE="$GO_MOD_CACHE_DIR" GOTMPDIR="$GO_TMP_DIR" \
    "${GO:?}" mod tidy
elif [[ "$#" -ne 0 ]]; then
  echo 'usage: install-go-dependencies.sh [--analysis|--all]' >&2
  exit 2
else
  # Explicit bootstrap is the dependency-maintenance boundary. Let Go update
  # its managed checksum file and retire dependencies removed from imports.
  module_list="$("${NODE_BIN:?}" --input-type=module -e 'import { independentGoModules, validateIndependentGoModule } from "./tools/harness/test-catalog/go-modules.mjs"; for (const module of independentGoModules(process.cwd())) { validateIndependentGoModule(process.cwd(), module.root); process.stdout.write(module.root + "\n"); }')"
  # Independent producer manifests pin the exact exported format source archive.
  # Snapshot versions carry a source digest; an existing version is never reused
  # for different bytes and no local replace/workspace supplies the dependency.
  module_work="$(mktemp -d "$GO_TMP_DIR/reference-pack-bootstrap.XXXXXXXX")"
  trap 'rm -rf -- "$module_work"' EXIT
  env GOCACHE="$GO_CACHE_DIR" GOMODCACHE="$GO_MOD_CACHE_DIR" GOTMPDIR="$GO_TMP_DIR" \
    "${GO:?}" build -mod=readonly -trimpath -o "$module_work/archive" ./tools/reference-pack-modules
  format_module="github.com/JochiRaider/cartulary/referencepacks/format"
  format_version=""
  format_proxy="file://$(pwd)/.cartulary/reference-packs/modules/proxy"
  while IFS= read -r module_root; do
    [[ -n "$module_root" ]] || continue
    if [[ "$module_root" != referencepacks/format ]]; then
      [[ -n "$format_version" ]] || { echo 'format archive must precede producer dependency preparation' >&2; exit 1; }
      "$GO" -C "$module_root" mod edit "-require=$format_module@$format_version"
    fi
    env GOTELEMETRY=off \
      GOPROXY="$format_proxy,${GOPROXY:-https://proxy.golang.org}" GONOSUMDB="$format_module${GONOSUMDB:+,$GONOSUMDB}" \
      GOCACHE="$GO_CACHE_DIR" GOMODCACHE="$GO_MOD_CACHE_DIR" GOTMPDIR="$GO_TMP_DIR" \
      "${GO:?}" -C "$module_root" mod tidy
    env GOTELEMETRY=off \
      GOPROXY="$format_proxy,${GOPROXY:-https://proxy.golang.org}" GONOSUMDB="$format_module${GONOSUMDB:+,$GONOSUMDB}" \
      GOCACHE="$GO_CACHE_DIR" GOMODCACHE="$GO_MOD_CACHE_DIR" GOTMPDIR="$GO_TMP_DIR" \
      "${GO:?}" -C "$module_root" mod download all
    # Cache the complete module graph, then retain only the checksums required
    # by this module. Downloading all may add unused dependency-test sums. The
    # exported source identity must describe the final maintained manifest.
    env GOTELEMETRY=off \
      GOPROXY="$format_proxy,${GOPROXY:-https://proxy.golang.org}" GONOSUMDB="$format_module${GONOSUMDB:+,$GONOSUMDB}" \
      GOCACHE="$GO_CACHE_DIR" GOMODCACHE="$GO_MOD_CACHE_DIR" GOTMPDIR="$GO_TMP_DIR" \
      "${GO:?}" -C "$module_root" mod tidy
    if [[ "$module_root" == referencepacks/format ]]; then
      format_base="$("${NODE_BIN:?}" --input-type=module -e 'import { independentGoModules } from "./tools/harness/test-catalog/go-modules.mjs"; process.stdout.write(independentGoModules(process.cwd()).find(module => module.kind === "reference_pack_format").version);')"
      "$module_work/archive" -root "$module_root" -module "$format_module" -version "$format_base" -out "$(pwd)/.cartulary/reference-packs/modules" > "$module_work/format.json"
      format_version="$("$NODE_BIN" --input-type=module -e 'import { readFileSync } from "node:fs"; process.stdout.write(JSON.parse(readFileSync(process.argv[1], "utf8")).version);' "$module_work/format.json")"
    fi
  done <<< "$module_list"
  "$GO" mod edit "-require=$format_module@$format_version"
  env GOTELEMETRY=off \
    GOPROXY="$format_proxy,${GOPROXY:-https://proxy.golang.org}" GONOSUMDB="$format_module${GONOSUMDB:+,$GONOSUMDB}" \
    GOCACHE="$GO_CACHE_DIR" GOMODCACHE="$GO_MOD_CACHE_DIR" GOTMPDIR="$GO_TMP_DIR" \
    "${GO:?}" mod tidy

fi
env GOTELEMETRY=off \
  GOCACHE="$GO_CACHE_DIR" GOMODCACHE="$GO_MOD_CACHE_DIR" GOTMPDIR="$GO_TMP_DIR" \
  "${GO:?}" mod download all
