# Standalone Linux operator workflow. Invoke from the checkout root.
# Compiling the operator must never populate or trim the cache it measures.
SHELL := /bin/bash
include tools/toolchain_pins.generated.mk
GO ?= go
machine_cache := $(if $(filter /%,$(XDG_CACHE_HOME)),$(XDG_CACHE_HOME),$(HOME)/.cache)/cartulary
export GOMODCACHE := $(machine_cache)/go/mod
export GOTOOLCHAIN := $(GO_TOOLCHAIN)
export GOFIPS140
export GOPROXY := off
export GOTELEMETRY := off
export GOENV := off
export GOWORK := off

.PHONY: preview apply check
preview apply check:
	@set -eu; scratch=$$(mktemp -d); trap 'rm -rf -- "$$scratch"' EXIT; \
	export GOCACHE="$$scratch/build" GOTMPDIR="$$scratch"; \
	if [[ '$@' == check ]]; then \
	  "$(GO)" test -mod=readonly ./internal/testutil/cachemaintenance ./internal/testutil/artifactstore -run '^(TestPressure|TestCollect)$$'; \
	else \
	  "$(GO)" build -mod=readonly -o "$$scratch/operator" ./tools/cache-maintenance; \
	  args=(); if [[ '$@' == apply ]]; then args+=(--apply); fi; \
	  "$$scratch/operator" "$${args[@]}"; \
	fi
