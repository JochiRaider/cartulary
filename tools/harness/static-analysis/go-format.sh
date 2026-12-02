#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "usage: run-go-format.sh --check|--write" >&2
  exit 2
}

if [[ "$#" -ne 1 ]]; then
  usage
fi

mode="$1"
case "$mode" in
  --check | --write) ;;
  *) usage ;;
esac

ROOT_DIR="$(unset CDPATH && cd -- "$(dirname "$0")/../../.." && pwd)"
NODE_BIN="${NODE_BIN:-node}"

cd "$ROOT_DIR"

if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "go format check must run inside a git work tree" >&2
  exit 1
fi

# gofmt comes from the pinned Go toolchain (GOTOOLCHAIN), whose identity the
# cache key holds, never from whichever gofmt PATH finds first (G123).
goroot="$("${GO:-go}" env GOROOT)" || {
  echo "cannot locate the pinned Go toolchain: run make bootstrap PART=go" >&2
  exit 1
}
GOFMT_BIN="$goroot/bin/gofmt"
if [[ ! -x "$GOFMT_BIN" ]]; then
  echo "missing gofmt in the pinned Go toolchain at $goroot" >&2
  exit 1
fi

# The generated-artifact policy decides, by path, which Go files are authored;
# the lister applies it. The list goes through a file so that a lister failure
# stops the check.
go_files=()
discovery_file="$(mktemp "${TMPDIR:-/tmp}/cartulary-go-inputs.XXXXXX")"
trap 'rm -f "$discovery_file"' EXIT
"$NODE_BIN" "$ROOT_DIR/tools/harness/test-catalog/executable-files-cli.mjs" --authored "$ROOT_DIR" '*.go' >"$discovery_file"
mapfile -d '' -t go_files <"$discovery_file"

if [[ "${#go_files[@]}" -eq 0 ]]; then
  exit 0
fi

case "$mode" in
  --check)
    unformatted="$("$GOFMT_BIN" -l -- "${go_files[@]}")"
    if [[ -n "$unformatted" ]]; then
      echo "gofmt required for authored Go files:" >&2
      printf '%s\n' "$unformatted" >&2
      echo "run make format to rewrite authored Go and frontend sources." >&2
      exit 1
    fi
    ;;
  --write)
    "$GOFMT_BIN" -w -- "${go_files[@]}"
    ;;
esac
