#!/usr/bin/env bash

cartulary_is_generated_go_package() {
  local package="$1"
  case "$package" in
    */internal/gen | */internal/gen/*) return 0 ;;
    *) return 1 ;;
  esac
}

cartulary_filter_authored_go_packages() {
  local package
  while IFS= read -r package; do
    if cartulary_is_generated_go_package "$package"; then
      continue
    fi
    printf '%s\n' "$package"
  done
}

cartulary_is_generated_artifact_path() {
  local path="$1"
  case "$path" in
    internal/gen/* | packages/protocol-ts/src/generated/* | packages/ui-contracts/src/generated/* | packages/view-contracts/src/generated/*) return 0 ;;
    *) return 1 ;;
  esac
}
