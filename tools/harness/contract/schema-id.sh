# shellcheck shell=bash
# The current ID of a registered harness schema, by its family (G118).
#
# A schema's version is one fact. Go code names it through its generated
# schemaids package and JavaScript through its validator's schemaID; shell
# code, which can import neither, asks this function. Generation registers one
# version of each family and names each schema file for its ID, so the
# family's one file under tools/schemas states the version.

cartulary_schema_id() {
  local root matches name
  root="$(unset CDPATH && cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../.." && pwd)"
  matches=("$root/tools/schemas/cartulary.$1.v"[0-9]*.schema.json)
  if [[ "${#matches[@]}" -ne 1 || ! -f "${matches[0]}" ]]; then
    echo "cartulary_schema_id: no single registered schema of family $1" >&2
    return 1
  fi
  name="${matches[0]##*/}"
  printf '%s\n' "${name%.schema.json}"
}
