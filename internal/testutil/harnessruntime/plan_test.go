package harnessruntime

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessplan"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnesscapabilitysnapshot"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessrunmanifest"
)

// fixtureUnit is a planner unit that runs `true` with no fixture.
func fixtureUnit(id string, needs ...string) *harnessplan.Unit {
	return &harnessplan.Unit{ID: id, OwnerID: "harness.command_surface", Kind: "runner", Command: harnessplan.Command{Executable: "true"},
		Needs: needs, Claims: map[string]int64{"cpu": 1, "process": 1}, SharedLocks: []string{"host_activity"}, FixtureLease: "none",
		PostgresIsolation: "none", CachePolicy: "none", TimeoutMS: 1000, FailurePolicy: harnessplan.FailurePolicy{BlockDescendants: true}, EstimatedWorkMS: 1}
}

// fixturePlan is a test-slice plan over units (one unit:a by default), shaped
// as the planner hands it to the runtime.
func fixturePlan(t *testing.T, units ...*harnessplan.Unit) *harnessplan.Plan {
	t.Helper()
	if len(units) == 0 {
		units = []*harnessplan.Unit{fixtureUnit("unit:a")}
	}
	graph, err := harnessplan.NewGraph(units...)
	if err != nil {
		t.Fatal(err)
	}
	//cartulary:reads tools/harness_instrumentation_policy.json
	policyBytes, err := os.ReadFile(checkout.Path(t, "tools/harness_instrumentation_policy.json"))
	if err != nil {
		t.Fatal(err)
	}
	var policy any
	if err := json.Unmarshal(policyBytes, &policy); err != nil {
		t.Fatal(err)
	}
	policyDigest, err := semanticDigest(policy)
	if err != nil {
		t.Fatal(err)
	}
	d := "sha256:" + strings.Repeat("a", 64)
	snapshot := harnessplan.CapabilitySnapshot{SchemaID: harnesscapabilitysnapshot.ID, CPUTokens: 2, MemoryBytes: 104857600, ProcessSlots: 4, IOTokens: 2,
		PostgresLanes: 1, PostgresGenerations: 1, PostgresHeavyLanes: 1, ObjectStoreLanes: 1, WritableVolume: true, PortLanes: 1, Services: map[string]bool{}, Sources: map[string]string{}}
	snapshot.SnapshotDigest, _ = semanticDigest(snapshot)
	sourceInputs := []harnessplan.SourceInput{{Path: "fixture.go", Kind: "file", Mode: "0644", ByteDigest: d}}
	sourceDigest, _ := semanticDigest(map[string]any{"schema_id": "cartulary.source_snapshot_digest.v2", "entries": sourceInputs})
	const commandID = "cartulary.harness.command.test_slice.v1"
	ids := slices.Sorted(maps.Keys(graph.Units))
	reason := "mode_off"
	cache := make([]harnessplan.CacheFact, len(ids))
	for i, id := range ids {
		cache[i] = harnessplan.CacheFact{UnitID: id, Reason: &reason}
	}
	return &harnessplan.Plan{
		SchemaID: harnessplan.PlanSchema, Graph: graph,
		Manifest: harnessplan.Manifest{SchemaID: harnessrunmanifest.ID, RunID: "fixture", CommandID: commandID, Target: "test-slice",
			DeclaredInputs: map[string]string{}, SourceCommit: strings.Repeat("a", 40), SourceState: "clean", SourceDigest: sourceDigest, ToolchainDigest: d,
			SystemDigest: snapshot.SnapshotDigest, CapabilitySnapshot: snapshot, GoWorkerBudget: 2, GraphDigest: graph.Digest, CacheMode: "off", ReadBoundary: "enforced",
			StartedAt: "2026-10-11T00:00:00Z", Instrumentation: harnessplan.Instrumentation{Mode: "off", PolicyDigest: policyDigest}},
		InputEnvironment: harnessplan.InputEnvironment{Inherit: []string{"HOME", "PATH", "TMPDIR"}, InheritPrefixes: []string{"LC_"},
			Clear: []string{"CARTULARY_MAKE_INPUT_SOURCES"}, Forward: map[string]string{}},
		BrowserLaneLimit:           4,
		HostProfile:                harnessplan.HostProfile{Platform: "linux", Architecture: "amd64", KernelRelease: "fixture", CPUModels: []string{"fixture"}},
		InstrumentationPolicyBytes: string(policyBytes),
		Projections:                map[string]harnessplan.Projection{"test-slice": {CommandID: commandID, UnitIDs: ids}},
		Capacities: map[string]int64{"cpu": 2, "memory_mb": 100, "process": 4, "io": 2, "postgres": 1, "postgres_generation": 1, "postgres_heavy": 1, "object_store": 1,
			"port_lane": 1, "browser_stack": 1, "browser_lane": 1, "service_stack": 1, "volume": 1},
		AgingQuantumMS: 1000, Bindings: map[string]string{"NODE_BIN": "/private/node"},
		Cache: cache, SourceInputs: sourceInputs, CacheInputs: map[string][]int{}, CacheOrigins: map[string]harnessplan.ClosureOrigins{},
	}
}

// planFixture adopts fixturePlan(units...) as the runtime executes it.
func planFixture(t *testing.T, units ...*harnessplan.Unit) *Plan {
	t.Helper()
	return adoptFixture(t, fixturePlan(t, units...))
}

func adoptFixture(t *testing.T, source *harnessplan.Plan) *Plan {
	t.Helper()
	plan, err := adoptPlan(source)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestRuntimeUnitInputEnvironment(t *testing.T) {
	source := fixturePlan(t)
	source.InputEnvironment = harnessplan.InputEnvironment{
		Inherit:         []string{"CARTULARY_MAKE_INPUT_SOURCES", "HOME", "PATH", "SUITE"},
		InheritPrefixes: []string{"LC_"},
		Clear:           []string{"CARTULARY_MAKE_INPUT_SOURCES", "FUTURE_SELECTOR", "RUNTIME_VALUE", "SUITE"},
		Forward:         map[string]string{"RUNTIME_VALUE": "admitted"},
	}
	plan := adoptFixture(t, source)
	parent := map[string]string{"CARTULARY_MAKE_INPUT_SOURCES": "SUITE=cli", "SUITE": "runtime", "FUTURE_SELECTOR": "selected", "RUNTIME_VALUE": "unvalidated", "PATH": "/owned/path",
		"HOME": "/home/operator", "LC_ALL": "C.UTF-8", "AGENT_TOKEN": "operator secret", "GOFLAGS": "-mod=mod", "CGO_ENABLED": "0"}
	child := plan.unitEnvironment(parent)
	for _, name := range []string{"CARTULARY_MAKE_INPUT_SOURCES", "SUITE", "FUTURE_SELECTOR"} {
		if _, exists := child[name]; exists {
			t.Fatalf("public control %s escaped", name)
		}
	}
	// Default-deny: undeclared names stay with the operator.
	for _, name := range []string{"AGENT_TOKEN", "GOFLAGS", "CGO_ENABLED"} {
		if _, exists := child[name]; exists {
			t.Fatalf("undeclared %s reached the unit", name)
		}
	}
	if child["RUNTIME_VALUE"] != "admitted" || child["PATH"] != "/owned/path" || child["HOME"] != "/home/operator" || child["LC_ALL"] != "C.UTF-8" ||
		parent["SUITE"] != "runtime" || parent["RUNTIME_VALUE"] != "unvalidated" {
		t.Fatal("runtime forwarding, inheritance or parent preservation failed")
	}
	// Units launch from the planner's one derivation, whose values cache keys
	// hold (G123): names the runtime owns never pass, and launch bindings are
	// set over what the graph's environment holds.
	source.InputEnvironment.Inherit = []string{"HARNESS_DIAGNOSTICS", "HOME", "MAKEFLAGS", "PATH"}
	source.Bindings = map[string]string{"CARTULARY_TEST_SERVICES_SESSION_FILE": "/bound/session"}
	graphEnvironment := map[string]string{"HARNESS_DIAGNOSTICS": "full", "MAKEFLAGS": "-j8", "HOME": "/home/operator", "PATH": "/owned/path"}
	launch := adoptFixture(t, source).launchEnvironment(graphEnvironment)
	if _, owned := launch["HARNESS_DIAGNOSTICS"]; owned || launch["MAKEFLAGS"] != "" || launch["HOME"] != "/home/operator" || launch["CARTULARY_TEST_SERVICES_SESSION_FILE"] != "/bound/session" ||
		!maps.Equal(launch, harnessplan.UnitEnvironment(source.InputEnvironment, source.Bindings, graphEnvironment)) {
		t.Fatalf("launch environment = %v", launch)
	}
}
