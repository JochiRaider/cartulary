#!/usr/bin/env bash
set -euo pipefail

# shellcheck source=tools/workspace_layout.generated.sh
source "$(dirname -- "${BASH_SOURCE[0]}")/../workspace_layout.generated.sh"

ROOT_DIR="$(unset CDPATH && cd -- "$(dirname "$0")/../.." && pwd)"
ALLOWED_RUNTIME_DIRS=("server" "migrate" "operator")
PRIVATE_RUNTIME_DIRS=("render-sandbox")
EMBEDDED_WEB_DIR="${CARTULARY_LAYOUT_EMBEDDED_ASSETS}"
EMBEDDED_WEB_ARCHIVE="${EMBEDDED_WEB_DIR}/web-assets.zip"

cd "$ROOT_DIR"

fail() {
  echo "deployable-shape check failed: $*" >&2
  exit 1
}

if [[ ! -f "cmd/server/main.go" ]]; then
  fail "missing required runtime entrypoint cmd/server/main.go"
fi

if [[ ! -f "cmd/migrate/main.go" ]]; then
  fail "missing required operational entrypoint cmd/migrate/main.go"
fi

if [[ ! -f "cmd/operator/main.go" ]]; then
  fail "missing required operational entrypoint cmd/operator/main.go"
fi

mapfile -t MAIN_ENTRYPOINTS < <(find cmd -mindepth 2 -maxdepth 2 -type f -name 'main.go' | LC_ALL=C sort)
if [[ "${#MAIN_ENTRYPOINTS[@]}" -ne $((${#ALLOWED_RUNTIME_DIRS[@]} + ${#PRIVATE_RUNTIME_DIRS[@]})) ]]; then
  echo "deployable-shape check failed: runtime entrypoints differ from the public and private runtime roster" >&2
  printf 'found entrypoints:\n' >&2
  printf '  %s\n' "${MAIN_ENTRYPOINTS[@]}" >&2
  exit 1
fi

for main_file in "${MAIN_ENTRYPOINTS[@]}"; do
  entry_dir="$(basename "$(dirname "$main_file")")"
  case "$entry_dir" in
    "${ALLOWED_RUNTIME_DIRS[0]}"|"${ALLOWED_RUNTIME_DIRS[1]}"|"${ALLOWED_RUNTIME_DIRS[2]}"|"${PRIVATE_RUNTIME_DIRS[0]}")
      ;;
    *)
      fail "unexpected deployable entrypoint $main_file"
      ;;
  esac
done

# Check the complete production dependency closure, including indirect imports
# through generated or support packages that a direct-import guard could miss.
runtime_packages="$(
  GOCACHE="${GO_CACHE_DIR:?GO_CACHE_DIR is required}" \
  GOMODCACHE="${GO_MOD_CACHE_DIR:?GO_MOD_CACHE_DIR is required}" \
  GOTMPDIR="${GO_TMP_DIR:?GO_TMP_DIR is required}" \
    "${GO:-go}" list -deps -f '{{.ImportPath}}' ./cmd/server ./cmd/migrate ./cmd/operator ./cmd/render-sandbox
)"
if grep -Fxq 'github.com/JochiRaider/cartulary/internal/gen/contractreferencepackfixtures' <<<"$runtime_packages"; then
  fail "runtime dependency closure contains Reference Pack test assets"
fi

if [[ ! -f "${CARTULARY_LAYOUT_BINARIES}/server" ]]; then
  fail "backend build artifact './${CARTULARY_LAYOUT_BINARIES}/server' was not produced"
fi

if [[ ! -f "${CARTULARY_LAYOUT_BINARIES}/migrate" ]]; then
  fail "migration build artifact './${CARTULARY_LAYOUT_BINARIES}/migrate' was not produced"
fi

if [[ ! -f "${CARTULARY_LAYOUT_BINARIES}/operator" ]]; then
  fail "operator build artifact './${CARTULARY_LAYOUT_BINARIES}/operator' was not produced"
fi

if [[ ! -f "${EMBEDDED_WEB_ARCHIVE}" ]]; then
  fail "embedded frontend archive '${EMBEDDED_WEB_ARCHIVE}' was not produced"
fi

if ! command -v zipinfo >/dev/null 2>&1; then
  fail "zipinfo is required to inspect embedded frontend archive '${EMBEDDED_WEB_ARCHIVE}'"
fi

if ! command -v unzip >/dev/null 2>&1; then
  fail "unzip is required to inspect embedded frontend archive '${EMBEDDED_WEB_ARCHIVE}'"
fi

embedded_index="$(mktemp)"
embedded_template="$(mktemp)"
cleanup() {
  rm -f "$embedded_index" "$embedded_template"
}
trap cleanup EXIT

zip_listing="$(zipinfo -1 "${EMBEDDED_WEB_ARCHIVE}")"
if ! printf '%s\n' "$zip_listing" | grep -Fxq '_contracts/client-bootstrap-template.json'; then
  fail "embedded frontend archive '${EMBEDDED_WEB_ARCHIVE}' is missing its private bootstrap template"
fi

if ! unzip -p "${EMBEDDED_WEB_ARCHIVE}" _contracts/client-bootstrap-template.json >"$embedded_template"; then
  fail "embedded frontend archive '${EMBEDDED_WEB_ARCHIVE}' contains an unreadable bootstrap template"
fi

if ! "${NODE_BIN:-node}" --input-type=module - "$embedded_template" "$embedded_index" "${EMBEDDED_WEB_ARCHIVE}" "${CARTULARY_LAYOUT_BINARIES}/server" <<'NODE'
import fs from "node:fs";
import { parseStrictJSON } from "./tools/harness/contract/strict-json.mjs";
const [templatePath, htmlPath, archivePath, serverPath] = process.argv.slice(2);
const template = parseStrictJSON(fs.readFileSync(templatePath, "utf8"));
if (template.schema_id !== "cartulary.client_bootstrap_template.v1" ||
    typeof template.html_utf8 !== "string" ||
    Object.keys(template).sort().join(",") !== "html_utf8,schema_id") {
  throw new Error("invalid private browser bootstrap template");
}
if (!fs.readFileSync(serverPath).includes(fs.readFileSync(archivePath))) {
  throw new Error("server does not embed the exact current frontend archive");
}
fs.writeFileSync(htmlPath, template.html_utf8, { mode: 0o600 });
NODE
then
  fail "embedded browser bootstrap or server archive binding is invalid"
fi

if ! grep -Fq '<div id="root"></div>' "$embedded_index"; then
  fail "embedded frontend index.html is missing the application root shell"
fi

first_embedded_asset="$(
  grep -Eo '(src|href)="[^"]+"' "$embedded_index" \
    | sed -n 's#.*="/\{0,1\}\([^"?]*assets/[^"?]*\)".*#\1#p' \
    | LC_ALL=C sort \
    | head -n 1
)"
if [[ -z "${first_embedded_asset}" ]]; then
  fail "embedded frontend index.html does not reference a built asset"
fi
if ! printf '%s\n' "$zip_listing" | grep -Fxq "$first_embedded_asset"; then
  fail "embedded frontend archive '${EMBEDDED_WEB_ARCHIVE}' is missing referenced asset '${first_embedded_asset}'"
fi

echo "deployable-shape verified: cmd/server remains the single runtime application unit, cmd/migrate and cmd/operator remain operational tooling, and the built server binary embeds the frontend archive."
