package harnessplan

import (
	"cmp"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

// TestAffectedSet checks the affected set of a change (TH-HARNESS-REQ-880,
// AC-212) on the real repository: every unit has a selection closure, the
// units a change reaches are exactly those whose closure holds a changed
// path, units that cannot be followed are always affected, and a test-slice
// of the set runs the aggregate's own units.
func TestAffectedSet(t *testing.T) {
	root := checkout.Root(t)
	node := filepath.Join(t.TempDir(), "node")
	if err := os.WriteFile(node, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	environment := func(cli map[string]string) map[string]string {
		values := map[string]string{"NODE_BIN": node, runIDEnvironment: "affected-test"}
		for _, name := range []string{"GO", "HOME", "PATH", "GOPROXY"} {
			if value, ok := os.LookupEnv(name); ok {
				values[name] = value
			}
		}
		for name, fallback := range map[string]string{"GO_CACHE_DIR": "GOCACHE", "GO_MOD_CACHE_DIR": "GOMODCACHE", "GO_TMP_DIR": "GOTMPDIR"} {
			if value := cmp.Or(os.Getenv(name), os.Getenv(fallback)); value != "" {
				values[name] = value
			}
		}
		var sources []string
		for _, name := range slices.Sorted(maps.Keys(cli)) {
			values[name] = cli[name]
			sources = append(sources, name+"=cli")
		}
		values[makeInputSources] = strings.Join(sources, " ")
		return values
	}
	ci, err := Prepare(root, Request{Kind: "aggregate", Target: "ci", Environment: environment(nil)}, now, 42)
	if err != nil {
		t.Fatal(err)
	}
	affected := func(t *testing.T, paths ...string) (AffectedReport, map[string]AffectedUnit) {
		t.Helper()
		report, err := ci.Affected("ci", ChangeSet{Label: "paths", Paths: paths})
		if err != nil {
			t.Fatal(err)
		}
		if report.SchemaID != AffectedSchema || report.Target != "ci" || report.Units != len(ci.Graph.Units) || report.AffectedUnits != len(report.Affected) {
			t.Fatalf("report header %+v", report)
		}
		units := map[string]AffectedUnit{}
		for _, unit := range report.Affected {
			units[unit.UnitID] = unit
		}
		return report, units
	}
	always := func(report AffectedReport) map[string]string {
		reasons := map[string]string{}
		for _, unit := range report.Affected {
			if unit.Always != nil {
				reasons[unit.UnitID] = *unit.Always
			}
		}
		return reasons
	}

	t.Run("a change nothing reads affects only the units every change affects", func(t *testing.T) {
		// A path in no directory of the snapshot: no unit reads it or a file
		// beside it.
		report, _ := affected(t, "no-such-root/notes.md")
		if report.ChangeSet.OutsidePaths != 1 || report.AlwaysUnits == 0 || report.AlwaysUnits != report.AffectedUnits {
			t.Fatalf("a change nothing reads: %d affected, %d always, %d outside", report.AffectedUnits, report.AlwaysUnits, report.ChangeSet.OutsidePaths)
		}
		reasons := always(report)
		if reasons["operation:harness.public_wrapper_smoke"] != alwaysShellCommand {
			t.Fatalf("a shell operation is always affected: %v", reasons["operation:harness.public_wrapper_smoke"])
		}
		for id, reason := range reasons {
			if strings.HasPrefix(id, "go:") && reason != alwaysHostState {
				t.Fatalf("Go unit %s is always affected for %s", id, reason)
			}
		}
		if !slices.Contains(slices.Collect(maps.Values(reasons)), alwaysHostState) {
			t.Fatal("a host_state row is always affected")
		}
	})

	t.Run("a fresh operation is reached through the modules its command names", func(t *testing.T) {
		// P11-9's miss: a ci-only operation whose test builds a plan.
		_, units := affected(t, "tools/release-evidence/tests/test-seaweedfs-artifacts.mjs")
		unit, ok := units["operation:harness.assurance_seaweedfs_release_evidence"]
		if !ok || unit.Always != nil || unit.Operation == nil || *unit.Operation != "harness.assurance_seaweedfs_release_evidence" ||
			!slices.Equal(unit.Rows, []string{"harness.release.behavior.seaweedfs_evidence_contract"}) ||
			!slices.Equal(unit.Paths, []string{"tools/release-evidence/tests/test-seaweedfs-artifacts.mjs"}) {
			t.Fatalf("the evidence operation is not selected by its test: %+v", unit)
		}
		// What the test imports reaches it too.
		_, units = affected(t, "tools/harness/observability/retained-plan.mjs")
		if _, ok := units["operation:harness.assurance_seaweedfs_release_evidence"]; !ok {
			t.Fatal("a module the test imports does not reach the operation")
		}
	})

	t.Run("a Go change affects the units that compile it and no others", func(t *testing.T) {
		report, units := affected(t, "internal/testutil/harnessplan/affected.go")
		planner, ok := units["go:c9bb751d59e4d379:7edd908569b5"]
		if !ok && !slices.ContainsFunc(report.Affected, func(unit AffectedUnit) bool {
			return slices.Contains(unit.Rows, "harness.command_surface.unit.work_graph_planner")
		}) {
			t.Fatal("the planner's own rows are not affected by the planner")
		}
		_ = planner
		for _, unit := range report.Affected {
			if unit.Always == nil && slices.ContainsFunc(unit.Rows, func(row string) bool { return strings.HasPrefix(row, "module.networkflow.") }) {
				t.Fatalf("an unrelated product unit is affected: %s %v", unit.UnitID, unit.Paths)
			}
		}
	})

	t.Run("a removed file affects the units that hold its directory's files", func(t *testing.T) {
		_, units := affected(t, "tools/release-evidence/tests/removed-fixture.mjs")
		unit, ok := units["operation:harness.assurance_seaweedfs_release_evidence"]
		if !ok || len(unit.Paths) == 0 || !strings.HasPrefix(unit.Paths[0], "tools/release-evidence/tests/") {
			t.Fatalf("a removed sibling does not reach the operation: %+v", unit)
		}
	})

	t.Run("a test-slice of the affected set runs the aggregate's units", func(t *testing.T) {
		changes := filepath.Join(t.TempDir(), "changes.txt")
		if err := os.WriteFile(changes, []byte("# the step's change\ntools/release-evidence/tests/test-seaweedfs-artifacts.mjs\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		slice, err := Prepare(root, Request{Kind: "command", Target: "test-slice", Environment: environment(map[string]string{"AFFECTED": "ci", "CHANGES": changes, cacheModeInput: "off"})}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		unit := slice.Graph.Units["operation:harness.assurance_seaweedfs_release_evidence"]
		reference := ci.Graph.Units["operation:harness.assurance_seaweedfs_release_evidence"]
		if unit == nil || reference == nil || unit.SemanticDigest != reference.SemanticDigest {
			got, _ := json.Marshal(unit)
			want, _ := json.Marshal(reference)
			t.Fatalf("the selection does not run the aggregate's own unit:\n%s\n%s", got, want)
		}
		for _, cli := range []map[string]string{
			{"AFFECTED": "ci", "OWNER": "harness.release"},
			{"CHANGES": changes},
		} {
			cli[cacheModeInput] = "off"
			if _, err := Prepare(root, Request{Kind: "command", Target: "test-slice", Environment: environment(cli)}, now, 42); !errors.Is(err, ErrSelection) {
				t.Fatalf("%v: %v", cli, err)
			}
		}
	})
}
