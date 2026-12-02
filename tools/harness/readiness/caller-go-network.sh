#!/usr/bin/env bash
# How to reach the network is the caller's (G124). The pinned GOENV=off hides
# the caller's Go environment file, so a Go command that may reach the network
# is given the caller's network settings explicitly: they are read from the
# caller's own `go env`, that file included. Nothing else in the file applies.
#
# Sourced by the launcher (command-entry.sh), whose Node producer runs before
# anything has the pinned environment, and by bootstrap's module installation
# (install-go-dependencies.sh), which runs under it.

# The list is the Go network names the environment registry inherits: a
# checksum database the caller turned off or replaced stays so (G150).
caller_go_network_settings=(GOPROXY GOPRIVATE GONOPROXY GONOSUMDB GOSUMDB GOINSECURE GOAUTH)

# caller_go_env <go> <name>... prints the caller's own `go env` values, one
# per line. The pinned GOENV=off is lifted for the question; an environment
# file the caller named stays the caller's.
caller_go_env() {
  local go="$1"
  shift
  if [[ "${GOENV:-}" == off ]]; then
    env -u GOENV GOTELEMETRY=off "$go" env "$@"
  else
    env GOTELEMETRY=off "$go" env "$@"
  fi
}

# caller_go_network <go> prints one NAME=value line per network setting.
caller_go_network() {
  local output values index
  output="$(caller_go_env "$1" "${caller_go_network_settings[@]}")"
  mapfile -t values <<<"$output"
  for index in "${!caller_go_network_settings[@]}"; do
    printf '%s=%s\n' "${caller_go_network_settings[$index]}" "${values[$index]:-}"
  done
}

# caller_go_settings_left_out <go> names, on standard error, the settings of
# the caller's environment file that the pinned environment leaves out.
caller_go_settings_left_out() {
  local file ignored
  file="$(caller_go_env "$1" GOENV)"
  [[ -f "$file" ]] || return 0
  ignored="$(sed -n 's/^\([A-Z0-9_]*\)=.*/\1/p' "$file" | grep -vxE "$(IFS='|'; echo "${caller_go_network_settings[*]}")" | tr '\n' ' ' || true)"
  [[ -z "$ignored" ]] || echo "[GO-ENV] the pinned Go environment leaves out ${ignored% } from ${file}" >&2
}
