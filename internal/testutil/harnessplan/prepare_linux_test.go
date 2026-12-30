//go:build linux

package harnessplan

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/executableinput"
	"github.com/JochiRaider/cartulary/internal/testutil/gopackages"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessschema"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnesscapacityoverride"
)

func TestPlanPreparation(t *testing.T) {
	root := checkout.Root(t)
	node := filepath.Join(t.TempDir(), "node")
	if err := os.WriteFile(node, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)
	const row = "harness.command_surface.unit.work_graph_planner"
	// environment builds a runtime environment whose named inputs come from
	// the Make command line.
	environment := func(cli map[string]string) map[string]string {
		values := map[string]string{"NODE_BIN": node, runIDEnvironment: "prepare-test"}
		// The planner asks the Go command what packages are built from, with
		// the caches this test process itself was built with.
		for _, name := range []string{"GO", "HOME", "PATH"} {
			if value, ok := os.LookupEnv(name); ok {
				values[name] = value
			}
		}
		for name, fallback := range map[string]string{"GO_CACHE_DIR": "GOCACHE", "GO_MOD_CACHE_DIR": "GOMODCACHE", "GO_TMP_DIR": "GOTMPDIR"} {
			if value := cmp.Or(os.Getenv(name), os.Getenv(fallback)); value != "" {
				values[name] = value
			}
		}
		named := map[string]string{cacheModeInput: "off"}
		maps.Copy(named, cli)
		var sources []string
		for _, name := range slices.Sorted(maps.Keys(named)) {
			values[name] = named[name]
			sources = append(sources, name+"=cli")
		}
		values[makeInputSources] = strings.Join(sources, " ")
		return values
	}
	command := func(cli map[string]string) Request {
		return Request{Kind: "command", Target: "test-slice", Environment: environment(cli)}
	}

	t.Run("the planner's Go command is offline and a missing module names its setup", func(t *testing.T) {
		// The caller's module sources and its own Go flags never reach the
		// planner's Go command; the machine's caches do.
		tool := goTool(map[string]string{
			"GO": "/machine/go", "HOME": "/home/caller", "PATH": "/bin", "GOFLAGS": "-mod=mod",
			"GOPROXY": "https://proxy.example.test", "GONOPROXY": "example.test/private", "GOPRIVATE": "example.test/private", "GOSUMDB": "sum.example.test",
			"GO_CACHE_DIR": "/machine/build", "GO_MOD_CACHE_DIR": "/machine/mod", "GO_TMP_DIR": "/machine/tmp",
		}, map[string]string{"GOFLAGS": "-buildvcs=false"})
		want := []string{
			"GOCACHE=/machine/build", "GOMODCACHE=/machine/mod", "GONOPROXY=none", "GOPROXY=off", "GOSUMDB=off", "GOTMPDIR=/machine/tmp",
			"HOME=/home/caller", "PATH=/bin", "GOFLAGS=-buildvcs=false", "GOROOT=",
		}
		if tool.Executable != "/machine/go" || !slices.Equal(tool.Environment, want) {
			t.Fatalf("the planner's Go command is %s with %q, want /machine/go with %q", tool.Executable, tool.Environment, want)
		}
		// Offline, the Go command cannot load a package of a module the cache
		// lacks. The error then leads with the setup that installs modules and
		// stays the load failure it was; any other load failure is unchanged.
		lookup := fmt.Errorf("%w: example.test/module/package: %s", gopackages.ErrLoad, offlineLookup)
		named := missingModule(lookup)
		if !errors.Is(named, gopackages.ErrLoad) || named.Error() != "a Go module is not in the module cache (run make bootstrap PART=go): "+lookup.Error() {
			t.Fatalf("a missing module is reported as %q", named)
		}
		other := fmt.Errorf("%w: example.test/module/package: no Go files", gopackages.ErrLoad)
		if missingModule(other) != other || missingModule(nil) != nil {
			t.Fatal("a load failure that is no refused lookup changed")
		}
	})

	t.Run("the capacity override is resolved once and reaches no unit", func(t *testing.T) {
		override := filepath.Join(t.TempDir(), "override.json")
		if err := os.WriteFile(override, []byte(`{"schema_id":"`+harnesscapacityoverride.ID+`","postgres_lanes":1}`), 0o600); err != nil {
			t.Fatal(err)
		}
		plan, err := Prepare(root, command(map[string]string{"OWNER": "harness.command_surface", "ROWS": row, capacityOverrideInput: override}), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		if plan.Manifest.CapabilitySnapshot.PostgresLanes != 1 || plan.Manifest.DeclaredInputs[capacityOverrideInput] != override {
			t.Fatalf("override not resolved into the manifest: %+v", plan.Manifest.CapabilitySnapshot)
		}
		if _, forwarded := plan.InputEnvironment.Forward[capacityOverrideInput]; forwarded || !slices.Contains(plan.InputEnvironment.Clear, capacityOverrideInput) {
			t.Fatalf("a unit would receive the capacity override: %+v", plan.InputEnvironment)
		}
	})

	t.Run("an owner slice of test-slice prepares a valid plan", func(t *testing.T) {
		plan, err := Prepare(root, command(map[string]string{"OWNER": "harness.command_surface", "ROWS": row}), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(plan)
		if err != nil {
			t.Fatal(err)
		}
		document, err := harnessschema.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if err := harnessschema.Validate(PlanSchema, document); err != nil {
			t.Fatalf("plan does not satisfy %s: %v", PlanSchema, err)
		}
		bound := 0
		for _, unit := range plan.Graph.Units {
			for _, binding := range unit.RowBindings {
				if binding.RowID == row {
					bound++
				}
			}
		}
		if bound != 1 {
			t.Fatalf("row bound %d times", bound)
		}
		m := plan.Manifest
		if m.RunID != "prepare-test" || m.CommandID == "" || m.Target != "test-slice" || m.CacheMode != "off" || m.Instrumentation.Mode != "off" {
			t.Fatalf("manifest identity = %+v", m)
		}
		for name, want := range map[string]string{"OWNER": "harness.command_surface", "ROWS": row, "SCOPE": "all", "JSON": "false", "BROWSER_LANES": "4", cacheModeInput: "off"} {
			if m.DeclaredInputs[name] != want {
				t.Errorf("declared %s = %q, want %q", name, m.DeclaredInputs[name], want)
			}
		}
		clear := plan.InputEnvironment.Clear
		if !slices.Contains(clear, "OWNER") || !slices.Contains(clear, makeInputSources) || plan.InputEnvironment.Forward[cacheModeInput] != "off" {
			t.Fatalf("input environment = %+v", plan.InputEnvironment)
		}
		if _, forwarded := plan.InputEnvironment.Forward["OWNER"]; forwarded {
			t.Fatal("a selection control reached the unit environment")
		}
		// A unit's CPU budget comes from its plan, never from the operator's shell.
		if slices.Contains(plan.InputEnvironment.Inherit, "GOMAXPROCS") {
			t.Fatal("a unit inherits a budget name from its graph's environment")
		}
		if plan.Bindings["NODE_BIN"] != node || plan.Bindings[servicesModeInput] != "owned" || !filepath.IsAbs(plan.Bindings["CARTULARY_SERVER_BIN"]) {
			t.Fatalf("bindings = %v", plan.Bindings)
		}
		if plan.HostProfile.Platform != "linux" || len(plan.HostProfile.CPUModels) == 0 || plan.Manifest.SourceCommit == "" {
			t.Fatalf("host %+v, commit %q", plan.HostProfile, plan.Manifest.SourceCommit)
		}
		policy, err := executableinput.Load(root)
		if err != nil {
			t.Fatal("cannot read the executable input policy")
		}
		for _, input := range plan.SourceInputs {
			if policy.Classify(input.Path) != executableinput.Admitted {
				t.Fatalf("documentation %s is in the source snapshot", input.Path)
			}
		}

		owner, err := Prepare(root, Request{Kind: "owner", Target: "test-slice", Owner: "harness.command_surface", Rows: []string{row}, Environment: environment(nil)}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		if owner.Graph.Digest != plan.Graph.Digest {
			t.Fatal("an owner request and the equivalent command compile different graphs")
		}
	})

	t.Run("a large Vitest owner prepares a plan within its schema", func(t *testing.T) {
		plan, err := Prepare(root, command(map[string]string{"OWNER": "web.application"}), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		// A unit's rows are its bindings, however many: the row runner's
		// command names none, so no argument grows with the unit.
		rows, longest := 0, 0
		for _, unit := range plan.Graph.Units {
			if len(unit.RowBindings) == 0 || unit.RowBindings[0].Runner != RunnerVitest {
				continue
			}
			rows = max(rows, len(unit.RowBindings))
			for _, argument := range unit.Command.Args {
				longest = max(longest, len(argument))
			}
		}
		if rows < 50 || longest > 128 {
			t.Fatalf("the owner's largest Vitest unit holds %d rows and its longest argument is %d bytes; the case needs a large unit whose command names no row", rows, longest)
		}
	})

	t.Run("cache impact analyses the real repository", func(t *testing.T) {
		plan, err := Prepare(root, Request{Kind: "aggregate", Target: "check", Environment: environment(map[string]string{cacheModeInput: "normal"})}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		analysis, err := plan.Analyze()
		if err != nil {
			t.Fatal(err)
		}
		closures := map[string]map[int]bool{}
		for _, fact := range plan.Cache {
			if fact.Eligible && len(plan.CacheInputs[*fact.DependencyDigest]) < len(plan.SourceInputs) {
				closures[fact.UnitID] = map[int]bool{}
				for _, index := range plan.CacheInputs[*fact.DependencyDigest] {
					closures[fact.UnitID][index] = true
				}
			}
		}
		// A narrowly keyed unit's rows and files hold nothing its own
		// closure lacks, and most Vitest files hold far less.
		narrower, files := 0, 0
		for _, candidate := range analysis.Candidates {
			unit := closures[candidate.UnitID]
			if unit == nil || candidate.Kind != CandidateGoRows && candidate.Kind != CandidateVitestFiles {
				continue
			}
			for _, item := range candidate.Items {
				if item.Closure == "" {
					continue
				}
				for _, index := range analysis.CandidateInputs[item.Closure] {
					if !unit[index] {
						t.Fatalf("%s item %s holds %s, which its unit's closure lacks", candidate.UnitID, item.ID, plan.SourceInputs[index].Path)
					}
				}
				if candidate.Kind == CandidateVitestFiles {
					files++
					if 4*len(analysis.CandidateInputs[item.Closure]) < len(unit) {
						narrower++
					}
				}
			}
		}
		if files < 100 || 2*narrower < files {
			t.Fatalf("%d of %d Vitest files have a closure under a quarter of their unit's", narrower, files)
		}
		// An origin's exclusive cost is what leaving it out of every closure
		// would spare, as a planner that leaves the directive out finds: the
		// units none of whose items would then hold the changed file, with
		// the work of the items that hold it now (G115).
		index := plan.impactIndex(analysis)
		p := newCachePlanner(root, plan.planning.in, plan.SourceInputs, plan.planning.context, plan.planning.memoize)
		declared, err := p.directives()
		if err != nil {
			t.Fatal(err)
		}
		checked := 0
		for _, directive := range declared {
			changed, ok := p.index(directive.Path)
			if !ok || p.source[changed].Kind != "file" || checked == 4 {
				continue
			}
			report := plan.Impact("check", []ChangeSet{{Label: "directive", Paths: []string{directive.Path}}}, analysis)
			origin := Origin{Kind: OriginReadsDirective, Path: directive.Path, File: directive.File}
			listed := slices.IndexFunc(report.ChangeSets[0].Origins, func(entry ImpactOrigin) bool { return entry.Origin == origin })
			if listed < 0 || report.ChangeSets[0].InvalidatedUnits < 2 {
				continue
			}
			checked++
			variant := p.without(directive)
			var spared int
			var work int64
			for ordinal, unitID := range index.eligible {
				holding := map[int]bool{}
				for position, digest := range index.itemDigests[ordinal] {
					if slices.Contains(plan.CacheInputs[digest], changed) {
						holding[position] = true
					}
				}
				if len(holding) == 0 {
					continue
				}
				fact, found, err := variant.fact(plan.Graph.Units[unitID])
				if err != nil || !fact.Eligible {
					t.Fatalf("%s without %+v: %v", unitID, directive, err)
				}
				still := false
				for _, item := range fact.Items {
					indices := found.indices
					if item.DependencyDigest != found.digest {
						indices = variant.itemClosures[item.DependencyDigest].indices
					}
					still = still || slices.Contains(indices, changed)
				}
				if !still {
					spared++
					work += index.rerunWork(ordinal, holding)
				}
			}
			if got := report.ChangeSets[0].Origins[listed]; got.ExclusiveUnits != spared || got.ExclusiveWorkMS != work {
				t.Fatalf("directive %+v: exclusive %d units and %d ms, the what-if spares %d and %d", directive, got.ExclusiveUnits, got.ExclusiveWorkMS, spared, work)
			}
		}
		if checked == 0 {
			t.Fatal("no directive was held by two units to compare")
		}
	})

	t.Run("aggregates plan their tier and report on what they contain", func(t *testing.T) {
		inputs, err := Load(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, aggregate := range []string{"test-fast", "check", "ci"} {
			plan, err := Prepare(root, Request{Kind: "aggregate", Target: aggregate, Environment: environment(nil)}, now, 42)
			if err != nil {
				t.Fatalf("%s: %v", aggregate, err)
			}
			rank := slices.Index(inputs.Owner.TierOrder, inputs.Owner.AggregateTiers[aggregate])
			bound := map[string]bool{}
			for _, unit := range plan.Graph.Units {
				for _, binding := range unit.RowBindings {
					bound[binding.RowID] = true
				}
			}
			for _, row := range inputs.Catalog.Rows {
				placement := slices.Index(inputs.Owner.TierOrder, row.AggregatePlacement)
				if placement >= 0 && placement <= rank && !bound[row.RowID] {
					t.Fatalf("%s does not run tier row %s", aggregate, row.RowID)
				}
				if row.AggregatePlacement == "explicit_only" && bound[row.RowID] {
					t.Fatalf("%s runs explicit-only row %s", aggregate, row.RowID)
				}
			}
			for _, root := range inputs.Owner.AggregatePolicyRoots[aggregate] {
				if _, ok := plan.Projections[root]; !ok && inputs.Owner.Operations[root].Kind != "" {
					t.Fatalf("%s lacks a projection for its root %s", aggregate, root)
				}
			}
			for _, suite := range []string{"backend-unit", "frontend-unit"} {
				projection, ok := plan.Projections[suite]
				if !ok || projection.CommandID != plan.Manifest.CommandID {
					t.Fatalf("%s lacks the %s suite projection", aggregate, suite)
				}
			}
			if len(plan.Projections[aggregate].UnitIDs) != len(plan.Graph.Units) {
				t.Fatalf("%s projection does not cover the graph", aggregate)
			}
		}
	})

	// Release qualification is not an aggregate: release-check runs only the
	// release package rows among catalog rows, release-measure runs every
	// measurement row, and no aggregate runs a measurement row.
	t.Run("release commands select only their release work", func(t *testing.T) {
		inputs, err := Load(root)
		if err != nil {
			t.Fatal(err)
		}
		bound := func(plan *Plan) map[string]bool {
			rows := map[string]bool{}
			for _, unit := range plan.Graph.Units {
				for _, binding := range unit.RowBindings {
					rows[binding.RowID] = true
				}
			}
			return rows
		}
		release, err := Prepare(root, Request{Kind: "command", Target: "release-check", Environment: environment(nil)}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		measure, err := Prepare(root, Request{Kind: "command", Target: "release-measure", Environment: environment(map[string]string{"RELEASE_RESULTS_DIR": "/results/release-run"})}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		ci, err := Prepare(root, Request{Kind: "aggregate", Target: "ci", Environment: environment(nil)}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		releaseRows, measureRows, ciRows := bound(release), bound(measure), bound(ci)
		packageRows := 0
		for _, row := range inputs.Catalog.Rows {
			measurement := row.Runner == "playwright" && row.EvidenceClass == "measurement"
			if measurement != measureRows[row.RowID] {
				t.Fatalf("release-measure selection of %s is %t, want %t", row.RowID, measureRows[row.RowID], measurement)
			}
			if measurement && ciRows[row.RowID] {
				t.Fatalf("ci runs measurement row %s", row.RowID)
			}
			if row.OwnerID == "harness.release" && row.AggregatePlacement == "explicit_only" {
				packageRows++
				if !releaseRows[row.RowID] || ciRows[row.RowID] {
					t.Fatalf("release package row %s belongs to release-check only", row.RowID)
				}
			}
		}
		if packageRows == 0 {
			t.Fatal("the catalog has no release package rows")
		}
		for _, unit := range release.Graph.Units {
			if slices.Contains(unit.ExclusiveLocks, "host_activity") {
				t.Fatalf("release-check carries quiet unit %s", unit.ID)
			}
		}
		// Each standup smoke consumes the one package release-check produces,
		// fresh, with its own services.
		for _, id := range []string{"standup_package_smoke", "standup_reference_pack_smoke", "standup_operational_recovery_smoke"} {
			unit, ok := release.Graph.Units["operation:harness."+id]
			if !ok || !slices.Contains(unit.Needs, "operation:harness.package_release") || unit.CachePolicy != "none" ||
				unit.Claims["object_store"] < 2 || unit.Claims["postgres"] < 2 || unit.Claims["volume"] != 1 {
				t.Fatalf("release-check %s = %+v", id, unit)
			}
		}
		capacity := false
		for _, unit := range measure.Graph.Units {
			if unit.ID == "operation:harness.credential_capacity_assessment" && (len(unit.Needs) != 0 || !slices.Contains(unit.ExclusiveLocks, "host_activity")) {
				t.Fatalf("credential capacity must be a lone quiet unit: %+v", unit)
			}
			capacity = capacity || unit.ID == "operation:harness.credential_capacity_assessment"
			if unit.ID == "operation:harness.package_release" {
				t.Fatal("release-measure must consume release-check's package, not produce one")
			}
		}
		if !capacity {
			t.Fatal("release-measure lacks the credential-capacity assessment")
		}
		// Every release obligation is decidable: each row it names runs in
		// ci, release-check or release-measure, the three roots
		// release-evidence-verify reads.
		//cartulary:reads contracts/verification/release-qualification.v2.json
		policy, err := os.ReadFile(filepath.Join(root, "contracts/verification/release-qualification.v2.json"))
		if err != nil {
			t.Fatal(err)
		}
		var qualification struct {
			Obligations []struct {
				ObligationID string   `json:"obligation_id"`
				RowIDs       []string `json:"row_ids"`
			} `json:"obligations"`
		}
		if err := json.Unmarshal(policy, &qualification); err != nil || len(qualification.Obligations) == 0 {
			t.Fatalf("release qualification policy: %v", err)
		}
		for _, obligation := range qualification.Obligations {
			for _, id := range obligation.RowIDs {
				if !ciRows[id] && !releaseRows[id] && !measureRows[id] {
					t.Errorf("release obligation %s names row %s, which no release root runs", obligation.ObligationID, id)
				}
			}
		}
		if _, err := Prepare(root, Request{Kind: "command", Target: "release-measure", Environment: environment(nil)}, now, 42); err == nil {
			t.Fatal("release-measure planned without the release-check root its package comes from")
		}
	})

	t.Run("a shuffle seed is a positive 32-bit integer", func(t *testing.T) {
		for _, seed := range []string{"0", "-1", "random", "1.5", "2147483648"} {
			if _, err := Prepare(root, command(map[string]string{"OWNER": "harness.command_surface", "ROWS": row, "GO_SHUFFLE_SEED": seed}), now, 42); err == nil {
				t.Fatalf("GO_SHUFFLE_SEED=%s was accepted", seed)
			}
		}
		if _, err := Prepare(root, command(map[string]string{"OWNER": "harness.command_surface", "ROWS": row, "GO_SHUFFLE_SEED": "2147483647"}), now, 42); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("host capacity is the capture a plan records", func(t *testing.T) {
		capacity, err := CaptureHostCapacity(root, "")
		if err != nil {
			t.Fatal(err)
		}
		if !maps.Equal(capacity.Capacities, capacity.CapabilitySnapshot.Capacities()) || capacity.HostProfile.Platform != runtime.GOOS || capacity.HostProfile.Architecture != runtime.GOARCH {
			t.Fatalf("capacity %+v", capacity)
		}
		plan, err := Prepare(root, command(map[string]string{"OWNER": "harness.command_surface", "ROWS": row}), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		if plan.Manifest.CapabilitySnapshot.SnapshotDigest != capacity.CapabilitySnapshot.SnapshotDigest || !slices.Equal(plan.HostProfile.CPUModels, capacity.HostProfile.CPUModels) {
			t.Fatal("the plan records a different capture of the same host")
		}
		if _, err := CaptureHostCapacity(root, filepath.Join(t.TempDir(), "absent.json")); err == nil {
			t.Fatal("an unreadable capacity override was accepted")
		}
	})

	t.Run("package qualification produces one package for its consumers and the verifier launches nothing", func(t *testing.T) {
		qualification, err := Prepare(root, Request{Kind: "command", Target: "package-inspect", Environment: environment(map[string]string{"CHECK": "all"})}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"package_release", "package_inspect", "standup_package_smoke", "standup_reference_pack_smoke", "standup_operational_recovery_smoke"} {
			if _, ok := qualification.Graph.Units["operation:harness."+id]; !ok {
				t.Fatalf("package qualification lacks %s", id)
			}
		}
		if _, ok := qualification.Graph.Units["operation:harness.credential_capacity_assessment"]; ok {
			t.Fatal("credential capacity belongs to release-measure, not package qualification")
		}
		verify, err := Prepare(root, Request{Kind: "target", Target: "release-evidence-verify", Environment: environment(map[string]string{"EVIDENCE_ROOTS_FILE": ".cartulary/selected-evidence.json"})}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		unit, ok := verify.Graph.Units["operation:harness.release_evidence_verify"]
		if len(verify.Graph.Units) != 1 || !ok || len(unit.ServiceDependencies) != 0 || len(unit.RowBindings) != 0 {
			t.Fatalf("release-evidence-verify plans %d units", len(verify.Graph.Units))
		}
	})

	t.Run("every graph command plans or names the work it cannot compile yet", func(t *testing.T) {
		inputs, err := Load(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, target := range inputs.TaskSurface.Targets {
			recipe := inputs.TaskSurface.MakeRecipes[target.Name]
			if target.TargetClass != "public" || target.CommandID == "" || target.InputContract != nil &&
				slices.ContainsFunc(target.InputContract.Inputs, func(input InputDefinition) bool { return input.Required }) {
				continue
			}
			kind := ""
			_, aggregate := inputs.Owner.AggregateTiers[target.Name]
			switch {
			case aggregate:
				kind = "aggregate"
			case target.SelectionBinding != nil && recipe.Type == "work_graph":
				kind = "command"
			case recipe.OperationID != "" && inputs.projectable(target, SurfaceTarget{}):
				kind = "target"
			default:
				continue
			}
			variants := []string{""}
			if binding := target.SelectionBinding; binding != nil && binding.Kind != "owner_or_suite" {
				for value := range binding.Variants {
					variants = append(variants, value)
				}
			}
			for _, value := range variants {
				cli := map[string]string{}
				if value != "" {
					cli[target.SelectionBinding.Input] = value
				}
				// Selection and compilation are what vary by command; source
				// capture and cache facts are covered by the cases above.
				resolved, err := inputs.resolve(Request{Kind: kind, Target: target.Name, Environment: environment(cli)})
				if err == nil {
					var graph *Graph
					options := Options{CPUTokens: 19, GoEnvironment: testGoEnvironment}
					if graph, err = Compile(inputs, resolved.selection, options); err == nil && kind != "target" {
						_, err = inputs.projections(graph, resolved.entry, options)
					}
				}
				if err != nil && !(value == "" && target.SelectionBinding != nil) {
					t.Errorf("%s %s %s: %v", kind, target.Name, value, err)
				}
			}
		}
	})

	t.Run("browser suites plan groups, lanes and target finalizers", func(t *testing.T) {
		checkRegistry := func(graph *Graph, target string) {
			t.Helper()
			const check = "operation:harness.visual_registry_check"
			visual := target == "browser-e2e-visual" || target == visualUpdateTarget
			unit, exists := graph.Units[check]
			if exists != visual {
				t.Fatalf("visual registry prerequisite present = %t, want %t", exists, visual)
			}
			if visual && (!unit.FailurePolicy.BlockDescendants || unit.FixtureLease != "none" ||
				len(unit.RowBindings) != 1 || unit.RowBindings[0].RowID != "web.design.static.visual_fixture_registry") {
				t.Fatalf("expected one blocking, service-free visual registry check: %+v", unit)
			}
			// The ordinary visual suite also selects independent webserver-backed
			// support assertions. Only snapshot groups consume the registry.
			found := false
			for id, group := range graph.Units {
				if strings.HasPrefix(id, "browser_group:visual:") {
					found = true
					if !slices.Contains(group.Needs, check) {
						t.Fatalf("missing registry prerequisite for %s: %v", id, group.Needs)
					}
				}
			}
			if found != visual {
				t.Fatalf("visual group present = %t, want %t", found, visual)
			}
			if visual {
				finalizer := graph.Units["browser_target_summary:"+target]
				if finalizer == nil || !slices.Contains(finalizer.Needs, check) {
					t.Fatalf("%s finalizer must be blocked by failed registry validation", target)
				}
			}
		}
		for _, suite := range []string{"functional", "stateful", "visual"} {
			plan, err := Prepare(root, Request{Kind: "command", Target: "browser-e2e", Environment: environment(map[string]string{"SUITE": suite, "BROWSER_LANES": "2"})}, now, 42)
			if err != nil {
				t.Fatalf("%s: %v", suite, err)
			}
			checkRegistry(plan.Graph, "browser-e2e-"+suite)
			groups, finalizers := 0, 0
			for id, unit := range plan.Graph.Units {
				switch {
				case strings.HasPrefix(id, "browser_group:"):
					groups++
					if unit.FixtureLease != "browser_stack" || unit.RendererRequirement == "" || unit.AffinityKey == "" || unit.FailurePolicy.BlockDescendants {
						t.Fatalf("%s group %s = %+v", suite, id, unit)
					}
					// Its rows are its bindings, with their selection, never
					// its command's (TH-HARNESS-REQ-807).
					if len(unit.RowBindings) == 0 || slices.ContainsFunc(unit.RowBindings, func(b RowBinding) bool { return len(b.Selectors) == 0 || b.File == "" || b.ProjectID == "" }) ||
						slices.Contains(unit.Command.Args, "--rows") || !slices.ContainsFunc(unit.Residents, func(r Resident) bool { return strings.HasPrefix(r.Key, "stack:") }) {
						t.Fatalf("%s group %s lacks its rows or stack: %v %v", suite, id, unit.Command.Args, unit.Residents)
					}
					if !slices.Contains(unit.ExclusiveLocks, "host_activity") && unit.Claims[BrowserLaneResource] != 1 {
						t.Fatalf("%s group %s claims %d browser lanes", suite, id, unit.Claims[BrowserLaneResource])
					}
				case strings.HasPrefix(id, "browser_target_summary:"):
					finalizers++
					if _, projected := plan.Projections[strings.TrimPrefix(id, "browser_target_summary:")]; !projected {
						t.Fatalf("%s finalizer %s has no projection", suite, id)
					}
				}
			}
			if groups == 0 || finalizers == 0 || plan.Capacities[BrowserLaneResource] != 2 {
				t.Fatalf("%s: %d groups, %d finalizers, browser lane capacity %d", suite, groups, finalizers, plan.Capacities[BrowserLaneResource])
			}
		}
		update, err := Prepare(root, Request{Kind: "command", Target: "browser-e2e-visual-update", Environment: environment(nil)}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		checkRegistry(update.Graph, visualUpdateTarget)
		if _, ok := update.Graph.Units["browser_target_summary:browser-e2e-visual-update"]; !ok {
			t.Fatal("the snapshot update reports under its own target")
		}
		for id, unit := range update.Graph.Units {
			if strings.HasPrefix(id, "browser_group:") && unit.Command.Environment["CARTULARY_BROWSER_MAINTENANCE_MODE"] != "snapshot_update" {
				t.Fatalf("%s does not run in snapshot update mode", id)
			}
			if named, ok := unit.Command.Environment["CARTULARY_VISUAL_REPLACED_GOLDENS"]; ok {
				t.Fatalf("%s replaces %q, and no golden is named", id, named)
			}
		}
	})

	t.Run("the snapshot update takes the goldens to replace by name", func(t *testing.T) {
		const first, second = "apps/web/e2e/visual-goldens/account-menu-controls-compact-linux.png", "apps/web/e2e/visual-goldens/timeline-grid-saved-strip-linux.png"
		replace := func(lines string) (*Plan, error) {
			names := filepath.Join(t.TempDir(), "goldens.txt")
			if err := os.WriteFile(names, []byte(lines), 0o644); err != nil {
				t.Fatal(err)
			}
			return Prepare(root, Request{Kind: "command", Target: visualUpdateTarget, Environment: environment(map[string]string{"REPLACE": names})}, now, 42)
		}
		plan, err := replace("# drawn before the change\n" + second + "\n\n" + first + "\n" + second + "\n")
		if err != nil {
			t.Fatal(err)
		}
		groups := 0
		for id, unit := range plan.Graph.Units {
			if strings.HasPrefix(id, "browser_group:") {
				groups++
				if named := unit.Command.Environment["CARTULARY_VISUAL_REPLACED_GOLDENS"]; named != first+","+second {
					t.Fatalf("%s replaces %q", id, named)
				}
			}
			if slices.ContainsFunc(unit.Command.Args, func(argument string) bool { return strings.Contains(argument, "goldens.txt") }) {
				t.Fatalf("%s receives the file of names: %v", id, unit.Command.Args)
			}
		}
		if groups == 0 {
			t.Fatal("the update runs no browser group")
		}
		for _, line := range []string{"apps/web/e2e/visual-goldens/absent-linux.png", "account-menu-controls-compact-linux.png", "tools/frontend_visual_golden_manifest.json", "../" + first} {
			if _, err := replace(first + "\n" + line + "\n"); !errors.Is(err, ErrSelection) || !strings.Contains(err.Error(), line) {
				t.Fatalf("%s: %v", line, err)
			}
		}
		if _, err := Prepare(root, Request{Kind: "command", Target: visualUpdateTarget, Environment: environment(map[string]string{"REPLACE": filepath.Join(t.TempDir(), "absent.txt")})}, now, 42); !errors.Is(err, ErrSelection) {
			t.Fatalf("an absent file of names: %v", err)
		}
	})

	t.Run("a public operation command selects its operation", func(t *testing.T) {
		plan, err := Prepare(root, Request{Kind: "target", Target: "go-vulncheck", Environment: environment(nil)}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := plan.Graph.Units["operation:harness.go_vulncheck"]; !ok {
			t.Fatalf("units = %v", slices.Sorted(maps.Keys(plan.Graph.Units)))
		}
	})

	t.Run("normal cache mode keys units by their closures", func(t *testing.T) {
		// The launcher's row is keyed narrowly; the planner's own row plans
		// this repository, so it is registered as a whole-repository row.
		const narrowRow = "harness.command_surface.unit.a_confined_unit_reads_inside_the_checkout_only_w_ab2096bf41"
		normal := command(map[string]string{"OWNER": "harness.command_surface", "ROWS": row + "," + narrowRow, cacheModeInput: "normal"})
		plan, err := Prepare(root, normal, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		facts := map[string]CacheFact{}
		units := map[string]string{}
		for i, unit := range plan.Graph.Sorted() {
			if len(unit.RowBindings) == 1 {
				facts[unit.RowBindings[0].RowID], units[unit.RowBindings[0].RowID] = plan.Cache[i], unit.ID
			}
		}
		fact := facts[narrowRow]
		if !fact.Eligible || *fact.DependencyStrategy != strategyGoPackages {
			t.Fatalf("narrow row fact = %+v", fact)
		}
		var closure []string
		for _, index := range plan.CacheInputs[*fact.DependencyDigest] {
			closure = append(closure, plan.SourceInputs[index].Path)
		}
		for _, member := range []string{"internal/testutil/harnessconfine/confine_linux.go", "internal/testutil/harnessrows/events.go", "go.mod"} {
			if !slices.Contains(closure, member) {
				t.Errorf("closure lacks %s", member)
			}
		}
		// Nothing joins a key because every unit might read it: the row
		// reads no registry, contract, schema or catalog file, so its key
		// holds none. The row's own catalog family stays out too, because
		// the unit's bindings carry what the row selects.
		if blanket := slices.DeleteFunc(slices.Clone(closure), func(path string) bool {
			return !strings.HasPrefix(path, "contracts/") && !strings.HasPrefix(path, "tools/schemas/") && !strings.HasPrefix(path, "tools/harness_") &&
				!strings.HasPrefix(path, "tools/test_") && path != "Makefile"
		}); len(blanket) != 0 || len(closure) > 100 {
			t.Errorf("a %d-file closure holds inputs the row does not read: %v", len(closure), blanket)
		}
		if foreign := slices.DeleteFunc(slices.Clone(closure), func(path string) bool { return !strings.HasPrefix(path, "internal/modules/") }); len(foreign) != 0 {
			t.Errorf("closure includes packages the row does not import: %v", foreign)
		}
		whole := facts[row]
		if !whole.Eligible || *whole.DependencyStrategy != strategySnapshot || len(plan.CacheInputs[*whole.DependencyDigest]) != len(plan.SourceInputs) {
			t.Fatalf("planner row fact = %+v", whole)
		}
		// Each confined unit may read exactly its closure; only the unit
		// keyed on the whole snapshot may read Git's metadata.
		narrowReads, wholeReads := plan.ReadBoundary.Units[units[narrowRow]], plan.ReadBoundary.Units[units[row]]
		if !slices.Equal(narrowReads.Sources, plan.CacheInputs[*fact.DependencyDigest]) || narrowReads.Git || len(wholeReads.Sources) != len(plan.SourceInputs) || !wholeReads.Git {
			t.Fatalf("read boundary: narrow %d files git=%t, whole %d files git=%t", len(narrowReads.Sources), narrowReads.Git, len(wholeReads.Sources), wholeReads.Git)
		}
		if !slices.Contains(plan.ReadBoundary.Roots, ".cartulary/test-results") || !slices.Contains(plan.ReadBoundary.Roots, "packages/*/node_modules") || slices.Contains(plan.ReadBoundary.Roots, ".cache/cartulary/store") {
			t.Fatalf("boundary roots = %v", plan.ReadBoundary.Roots)
		}
		// A row exception runs alone: the rows of its package keep their
		// narrow keys. The source scanner below shares its package with
		// other rows.
		const exceptionRow = "module.indicators.structure.indicator_application_requires_complete_composition_6ecc4edf41"
		cohort, err := Prepare(root, command(map[string]string{"OWNER": "module.indicators", cacheModeInput: "normal"}), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		narrowMates := 0
		for i, unit := range cohort.Graph.Sorted() {
			holds := slices.ContainsFunc(unit.RowBindings, func(binding RowBinding) bool { return binding.RowID == exceptionRow })
			if holds && (len(unit.RowBindings) != 1 || *cohort.Cache[i].DependencyStrategy != strategySnapshot) {
				t.Fatalf("row exception's unit holds %d rows, fact %+v", len(unit.RowBindings), cohort.Cache[i])
			}
			if !holds && cohort.Cache[i].Eligible && *cohort.Cache[i].DependencyStrategy == strategyGoPackages {
				narrowMates++
			}
		}
		if narrowMates == 0 {
			t.Fatal("no row of the row exception's owner kept a narrow key")
		}
		// A reads directive beside the reading code keys what it names: the
		// pack format tests declare the fixtures they open, and every row of
		// the package holds them. No product test reads the test catalog
		// (TH-HARNESS-REQ-807), so its key holds no catalog file.
		declared, err := Prepare(root, command(map[string]string{"OWNER": "module.reference_data", "ROWS": "module.reference_data.unit.canonical_fixture_manifests", cacheModeInput: "normal"}), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		for i, unit := range declared.Graph.Sorted() {
			if len(unit.RowBindings) == 0 {
				continue
			}
			held := map[string]bool{}
			for _, index := range declared.CacheInputs[*declared.Cache[i].DependencyDigest] {
				held[declared.SourceInputs[index].Path] = true
				if namesCatalog("internal/modules", declared.SourceInputs[index].Path) {
					t.Fatalf("a product unit's key holds the catalog file %s", declared.SourceInputs[index].Path)
				}
			}
			if *declared.Cache[i].DependencyStrategy != strategyGoPackages || !held["contracts/reference-pack-fixtures/fixtures/tuf.v1.json"] {
				t.Fatalf("the declared fixture is not in the key: %+v", declared.Cache[i])
			}
		}
		// A Vitest unit is keyed on its workspaces and its runner. The runner
		// takes its rows from the plan, so the unit can read no catalog file
		// and no verification contract, keyed or not, and the contract tree
		// is not in its key: it holds only the contract files its
		// workspaces' own code declares.
		const vitestRow = "harness.browser.boundary_support.ir_fixture_admission"
		frontend, err := Prepare(root, command(map[string]string{"OWNER": "harness.browser", "ROWS": vitestRow, cacheModeInput: "normal"}), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for i, unit := range frontend.Graph.Sorted() {
			if len(unit.RowBindings) != 1 || unit.RowBindings[0].RowID != vitestRow {
				continue
			}
			found = true
			vitest := frontend.Cache[i]
			if !vitest.Eligible || *vitest.DependencyStrategy != strategyWorkspaces {
				t.Fatalf("Vitest row fact = %+v", vitest)
			}
			reads := frontend.ReadBoundary.Units[unit.ID]
			if !slices.Equal(reads.Sources, frontend.CacheInputs[*vitest.DependencyDigest]) || len(reads.Unkeyed) != 0 {
				t.Fatalf("a Vitest unit reads %d keyed and %d unkeyed files; its key holds %d", len(reads.Sources), len(reads.Unkeyed), len(frontend.CacheInputs[*vitest.DependencyDigest]))
			}
			var catalog, contracts, registries []string
			for _, index := range reads.Sources {
				path := frontend.SourceInputs[index].Path
				switch {
				case strings.HasPrefix(path, "contracts/verification/"), strings.HasPrefix(path, "tools/test_families/"), path == "tools/test_catalog_owner.json":
					catalog = append(catalog, path)
				case strings.HasPrefix(path, "contracts/"):
					contracts = append(contracts, path)
				// The graph owner and the execution topology change in one
				// commit of six. Nothing a Vitest unit runs reads them, and a
				// facade that re-exports one of their readers puts them back
				// in every web key (G100).
				case path == "tools/harness_work_graph_owner.json", path == "tools/execution_topology_manifest.json",
					path == "tools/harness/execution/operations.mjs", path == "tools/harness/contract/runtime-binary-registry.mjs":
					registries = append(registries, path)
				}
			}
			// The contract tree holds several hundred files.
			if len(catalog) != 0 || len(contracts) > 100 {
				t.Fatalf("a Vitest unit can read the catalog files %v and %d contract files: %v", catalog, len(contracts), contracts)
			}
			if len(registries) != 0 {
				t.Fatalf("a Vitest unit holds the harness registries or their readers: %v", registries)
			}
		}
		if !found {
			t.Fatalf("no unit holds %s alone", vitestRow)
		}
		// A run that reuses nothing publishes no closure and confines the
		// same units to the same files.
		off := command(map[string]string{"OWNER": "harness.command_surface", "ROWS": row + "," + narrowRow})
		unkeyed, err := Prepare(root, off, now, 42)
		if err != nil || unkeyed.Manifest.CacheMode != "off" || len(unkeyed.CacheInputs) != 0 {
			t.Fatalf("cache-off plan: %v", err)
		}
		if !maps.EqualFunc(unkeyed.ReadBoundary.Units, plan.ReadBoundary.Units, func(a, b UnitReads) bool { return a.Git == b.Git && slices.Equal(a.Sources, b.Sources) }) {
			t.Fatal("the read boundary depends on the cache mode")
		}
		again, err := Prepare(root, normal, now, 42)
		if err != nil || *again.Cache[0].InputDigest != *plan.Cache[0].InputDigest {
			t.Fatal("cache keys are not deterministic")
		}

		vulncheck, err := Prepare(root, Request{Kind: "target", Target: "go-vulncheck", Environment: environment(map[string]string{cacheModeInput: "normal"})}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		// The scan reads a vulnerability database no key identifies, so it
		// names no cache profile and always runs (TH-HARNESS-REQ-807).
		for i, unit := range vulncheck.Graph.Sorted() {
			if fact := vulncheck.Cache[i]; unit.ID == "operation:harness.go_vulncheck" && (fact.Eligible || *fact.Reason != "policy_none") {
				t.Errorf("scan fact = %+v", fact)
			}
		}
	})

	t.Run("no unit of ci falls back to a broad key, and only a declaration keys one on the snapshot", func(t *testing.T) {
		// A fallback is safe and silent: it widens a key instead of failing.
		// This is where one is noticed, whether a closure rule stopped
		// resolving a module or the Go command stopped loading a package.
		plan, err := Prepare(root, Request{Kind: "aggregate", Target: "ci", Environment: environment(map[string]string{cacheModeInput: "normal"})}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		in, err := Load(root)
		if err != nil {
			t.Fatal(err)
		}
		narrow := 0
		for i, unit := range plan.Graph.Sorted() {
			fact := plan.Cache[i]
			if !fact.Eligible {
				continue
			}
			switch *fact.DependencyStrategy {
			case strategyGoPackages, strategyWorkspaces:
				narrow++
			case strategyBroadFallback:
				t.Errorf("unit %s fell back to a broad key", unit.ID)
			case strategySnapshot:
				// A row's reuse exception or the profile an operation names
				// keys a unit on the whole snapshot, nothing else.
				profile := slices.IndexFunc(in.Cache.Profiles, func(c CacheProfile) bool { return c.ProfileID == *fact.ProfileID })
				if !slices.ContainsFunc(unit.RowBindings, func(binding RowBinding) bool { return in.row(binding.RowID).ReuseException != "" }) &&
					in.Cache.Profiles[profile].DependencyStrategy != strategySnapshot {
					t.Errorf("unit %s is keyed on the whole snapshot without a declaration", unit.ID)
				}
			}
		}
		// A kernel-sandbox row runs outside the boundary on its narrow key.
		for i, unit := range plan.Graph.Sorted() {
			if len(unit.RowBindings) == 1 && unit.RowBindings[0].RowID == "module.reporting.integration.renderer_installed_sandbox" {
				if _, confined := plan.ReadBoundary.Units[unit.ID]; confined || *plan.Cache[i].DependencyStrategy != strategyGoPackages {
					t.Errorf("renderer sandbox row: confined=%t, fact %+v", confined, plan.Cache[i])
				}
				held := false
				for _, index := range plan.CacheInputs[*plan.Cache[i].DependencyDigest] {
					held = held || strings.HasPrefix(plan.SourceInputs[index].Path, "packages/report-renderer/src/")
				}
				if !held {
					t.Error("the renderer sandbox row's key lacks the renderer's sources")
				}
			}
		}
		if narrow < 250 {
			t.Fatalf("only %d units of ci have a narrow key", narrow)
		}
		// G132: the whole snapshot keys a closed set. A row or an operation
		// that reads named trees declares them (a reads directive, or a
		// profile that holds them); the snapshot is for work whose input is
		// the checkout itself. The rows are the planner's own, the source
		// guards whose trees are most of the checkout, and three browser rows
		// whose spec compiles a Go tool; the operations are the scans whose
		// input is every file with some property, listed through Git.
		wantRows := []string{
			"harness.command_surface.unit.work_graph_planner",
			"module.indicators.structure.indicator_application_requires_complete_composition_6ecc4edf41",
			"module.projections.architecture.boundaries_and_source_ownership_9b8de61f81",
			"module.recovery.browser.a_harness_owned_browser_fixture_captures_a_retai_d8973973b0",
			"module.recovery.browser.ir_restored_investigation",
			"module.recovery.browser.ir_transferred_investigation",
			"module.recovery.unit.authored_public_route_inventory_exposes_no_api_v_bb82dec1de",
			"module.revisions.support_unit.conflict_capability_consolidation_9d6e4f3a12",
			"platform.audit.unit.contract_and_safe_projection",
			"platform.jobs.unit.architecture_guard",
			"platform.rootedfs.unit.operation_containment",
		}
		var gotRows []string
		for _, row := range in.Catalog.Rows {
			if row.ReuseException == reasonWholeRepository {
				gotRows = append(gotRows, row.RowID)
			}
		}
		slices.Sort(gotRows)
		if !slices.Equal(gotRows, wantRows) {
			t.Errorf("rows keyed on the whole repository:\n got %v\nwant %v", gotRows, wantRows)
		}
		// A row whose test starts a graph in the shared repository is an
		// explicit-only row of one of these presets (TH-HARNESS-REQ-053),
		// which hold no other. The nested graph reads the checkout and
		// inspects processes its unit did not start, so a reusable row that
		// does not declare so fails whenever its preset runs, and no gate
		// runs one.
		nested := 0
		for _, preset := range []string{"runtime_boundary", "artifact_consumers", "execution", "regression", "full"} {
			rows, _, err := in.flatten("harness.contract_"+preset, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range rows {
				row := in.row(id)
				if row.AggregatePlacement != "explicit_only" || rowCachePolicy(row) == "none" {
					continue
				}
				nested++
				if row.ReuseException != reasonProcessInspection {
					t.Errorf("nested probe %s of %s states reuse exception %q, want %s", id, preset, row.ReuseException, reasonProcessInspection)
				}
			}
		}
		if nested == 0 {
			t.Error("no nested probe was checked")
		}
		wantOperations := []string{
			"operation:harness.environment_registry_check",
			"operation:harness.generated_artifact_policy_check",
			"operation:harness.json_shape_check",
			"operation:harness.lint_go_format",
			"operation:harness.lint_shell",
			"operation:harness.otel_conformance",
			"operation:harness.semantic_identity_check",
			"operation:harness.test_catalog_check",
		}
		var gotOperations []string
		for i, unit := range plan.Graph.Sorted() {
			if fact := plan.Cache[i]; fact.Eligible && *fact.DependencyStrategy == strategySnapshot && strings.HasPrefix(unit.ID, "operation:") {
				gotOperations = append(gotOperations, unit.ID)
			}
		}
		slices.Sort(gotOperations)
		if !slices.Equal(gotOperations, wantOperations) {
			t.Errorf("operations keyed on the whole snapshot:\n got %v\nwant %v", gotOperations, wantOperations)
		}
		// G133: a test observes the service it is handed, so a unit that uses
		// a service holds that service's contract and client, and never the
		// package that starts the service or the container runtime. Only the
		// rows of the service packages and the runtime wrapper, the service
		// binary and the two tests that own a cluster hold those; the SQLC
		// guard reads all of test support by declaration.
		serviceSide := []string{"internal/testutil/pgservice/", "internal/testutil/s3service/", "internal/testutil/testcontainersx/"}
		owners := map[string]bool{
			"./internal/testutil/pgservice": true, "./internal/testutil/s3service": true, "./internal/testutil/testcontainersx": true,
			"./tools/testservices": true, "./internal/platform/harnessruntime": true, "./internal/testutil/postgrescleanup": true,
			"./internal/modules/codegenboundary/sqlcguard": true,
		}
		contracts := map[string]string{"postgres": "internal/testutil/pgcontract/contract.go", "object_store": "internal/testutil/s3contract/store.go"}
		clients := 0
		for i, unit := range plan.Graph.Sorted() {
			fact := plan.Cache[i]
			if !fact.Eligible || *fact.DependencyStrategy != strategyGoPackages {
				continue
			}
			services, owner := map[string]bool{}, false
			for _, binding := range unit.RowBindings {
				row := in.row(binding.RowID)
				owner = owner || owners[row.Selector.Package]
				for _, service := range row.ServiceDependencies {
					services[service] = true
				}
			}
			if owner {
				continue
			}
			held := map[string]bool{}
			for _, index := range plan.CacheInputs[*fact.DependencyDigest] {
				held[plan.SourceInputs[index].Path] = true
			}
			for path := range held {
				if slices.ContainsFunc(serviceSide, func(prefix string) bool { return strings.HasPrefix(path, prefix) }) {
					t.Errorf("unit %s holds service-side code %s", unit.ID, path)
					break
				}
			}
			for service := range services {
				clients++
				if contract := contracts[service]; !held[contract] {
					t.Errorf("unit %s uses %s and its key lacks %s", unit.ID, service, contract)
				}
			}
		}
		if clients < 50 {
			t.Fatalf("only %d service uses among the Go units of ci were checked", clients)
		}
		// G116: a browser cohort is reusable, confined, and keyed on its own
		// specs, the stack it attaches to (the server's code, the broker's
		// lifecycle and the scripts it declares) and the renderer profile;
		// not on another cohort's spec, which the web bundle no longer
		// declares as an input.
		cohorts := 0
		for i, unit := range plan.Graph.Sorted() {
			if !strings.HasPrefix(unit.ID, "browser_group:") || *plan.Cache[i].DependencyStrategy != strategyBrowserCohort {
				continue
			}
			cohorts++
			if _, confined := plan.ReadBoundary.Units[unit.ID]; !confined {
				t.Errorf("cohort %s runs outside the read boundary", unit.ID)
			}
			held := map[string]bool{}
			for _, index := range plan.CacheInputs[*plan.Cache[i].DependencyDigest] {
				held[plan.SourceInputs[index].Path] = true
			}
			own := map[string]bool{}
			for _, binding := range unit.RowBindings {
				own[binding.File] = true
			}
			for _, required := range []string{"cmd/server/main.go", "internal/app/server/server.go", browserLifecycleModule, "tools/harness/browser/start-web-e2e.sh", rendererProfilePath, browserBatchPath, "apps/web/e2e/global-setup.ts"} {
				if !held[required] {
					t.Errorf("cohort %s's key lacks %s", unit.ID, required)
				}
			}
			for path := range held {
				if strings.HasPrefix(path, "apps/web/e2e/") && strings.HasSuffix(path, ".spec.ts") && !own[path] {
					t.Errorf("cohort %s's key holds another cohort's spec %s", unit.ID, path)
					break
				}
			}
		}
		if cohorts < 20 {
			t.Fatalf("only %d browser cohorts of ci have a cohort key", cohorts)
		}
	})

	t.Run("a Vitest unit's key holds the validators its modules import, not the registry of all of them", func(t *testing.T) {
		// The registry by schema ID names every generated validator. A module
		// closure that reaches it holds every validator file, and its unit
		// runs again whenever any schema changes (G111). The row runners and
		// the modules a frontend workspace reaches import the validators they
		// use instead; there is no facade to reach it through (G117).
		const validators = "tools/harness/contract/generated/schema-validators/"
		forbidden := []string{
			"tools/harness/contract/generated/foundation-schema-validators.cjs",
			"tools/harness/contract/schema-registry.mjs",
		}
		plan, err := Prepare(root, Request{Kind: "aggregate", Target: "ci", Environment: environment(map[string]string{cacheModeInput: "normal"})}, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		registered := 0
		for _, input := range plan.SourceInputs {
			if strings.HasPrefix(input.Path, validators) {
				registered++
			}
		}
		units := 0
		for i, unit := range plan.Graph.Sorted() {
			fact := plan.Cache[i]
			if !fact.Eligible || *fact.DependencyStrategy != strategyWorkspaces {
				continue
			}
			units++
			held := 0
			for _, index := range plan.CacheInputs[*fact.DependencyDigest] {
				path := plan.SourceInputs[index].Path
				if slices.Contains(forbidden, path) {
					t.Errorf("%s (%s) holds %s, and with it every validator", unit.ID, unit.RowBindings[0].RowID, path)
				}
				if strings.HasPrefix(path, validators) {
					held++
				}
			}
			// What the runner and the reached modules validate is a small
			// part of what is registered.
			if held == 0 || 4*held > registered {
				t.Errorf("%s (%s) holds %d of %d validators", unit.ID, unit.RowBindings[0].RowID, held, registered)
			}
		}
		if units < 10 {
			t.Fatalf("only %d Vitest units of ci have a workspace key", units)
		}
	})

	t.Run("the runtime's imposed modes override the command's inputs", func(t *testing.T) {
		request := command(map[string]string{"OWNER": "harness.command_surface", "ROWS": row, cacheModeInput: "normal"})
		request.CacheMode, request.InstrumentationMode = "off", "basic"
		plan, err := Prepare(root, request, now, 42)
		if err != nil {
			t.Fatal(err)
		}
		if plan.Manifest.CacheMode != "off" || plan.Manifest.Instrumentation.Mode != "basic" || plan.Manifest.DeclaredInputs[cacheModeInput] != "normal" {
			t.Fatalf("manifest modes %s/%s, declared %s", plan.Manifest.CacheMode, plan.Manifest.Instrumentation.Mode, plan.Manifest.DeclaredInputs[cacheModeInput])
		}
	})

	t.Run("a diagnostic run outside the boundary confines nothing and uses no cache", func(t *testing.T) {
		const narrowRow = "harness.command_surface.unit.a_confined_unit_reads_inside_the_checkout_only_w_ab2096bf41"
		exact := map[string]string{"OWNER": "harness.command_surface", "ROWS": narrowRow, cacheModeInput: "normal"}
		confined, err := Prepare(root, command(exact), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		if confined.Manifest.ReadBoundary != "enforced" || len(confined.ReadBoundary.Units) == 0 || confined.Manifest.CacheMode != "normal" {
			t.Fatalf("an ordinary run: boundary %s, %d confined units, cache %s", confined.Manifest.ReadBoundary, len(confined.ReadBoundary.Units), confined.Manifest.CacheMode)
		}
		exact[readBoundaryInput] = "off"
		plan, err := Prepare(root, command(exact), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		// The command asked for the normal cache; the run reads and records
		// none, and its manifest says which kind of run it is.
		if plan.Manifest.ReadBoundary != "off" || len(plan.ReadBoundary.Units) != 0 || plan.Manifest.CacheMode != "off" || len(plan.CacheInputs) != 0 {
			t.Fatalf("a diagnostic run: boundary %s, %d confined units, cache %s, %d closures", plan.Manifest.ReadBoundary, len(plan.ReadBoundary.Units), plan.Manifest.CacheMode, len(plan.CacheInputs))
		}
		for _, fact := range plan.Cache {
			if fact.Eligible {
				t.Fatalf("%s is cache-eligible in a diagnostic run", fact.UnitID)
			}
		}
		if plan.Manifest.DeclaredInputs[readBoundaryInput] != "off" || plan.Graph.Digest != confined.Graph.Digest {
			t.Fatalf("the diagnostic run plans other work: declared %q", plan.Manifest.DeclaredInputs[readBoundaryInput])
		}
		// A plan that states the boundary off and still confines or caches is
		// not a plan.
		plan.Manifest.CacheMode = "normal"
		if err := plan.validate(); !errors.Is(err, ErrPlan) {
			t.Fatalf("validate = %v, want ErrPlan", err)
		}
	})

	t.Run("one reusable operation is an exact selection", func(t *testing.T) {
		const inventory = "harness.release_inventory_artifacts"
		plan, err := Prepare(root, command(map[string]string{"OPERATION": inventory, cacheModeInput: "normal"}), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		if _, confined := plan.ReadBoundary.Units["operation:"+inventory]; !confined {
			t.Fatalf("confined units = %v", slices.Sorted(maps.Keys(plan.ReadBoundary.Units)))
		}
		diagnostic, err := Prepare(root, command(map[string]string{"OPERATION": inventory, readBoundaryInput: "off"}), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		if _, planned := diagnostic.Graph.Units["operation:"+inventory]; !planned || diagnostic.Manifest.ReadBoundary != "off" || len(diagnostic.ReadBoundary.Units) != 0 {
			t.Fatalf("the diagnostic run of an operation: boundary %s, %d confined units", diagnostic.Manifest.ReadBoundary, len(diagnostic.ReadBoundary.Units))
		}
	})

	t.Run("a self-sandboxing operation is keyed on what it declares and held by its sandbox's list", func(t *testing.T) {
		// G120: the reference-pack runtime check builds a bwrap sandbox, which
		// the kernel refuses inside the boundary. It runs unconfined, keyed on
		// its registered roots and the closures of the scripts and packages
		// its profile names, and the runtime holds its sandbox's list to that.
		const check = "operation:harness.reference_pack_runtime_boundary"
		plan, err := Prepare(root, command(map[string]string{"OPERATION": "harness.reference_pack_runtime_boundary", cacheModeInput: "normal"}), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		fact := plan.Cache[slices.IndexFunc(plan.Cache, func(fact CacheFact) bool { return fact.UnitID == check })]
		if !fact.Eligible || *fact.ProfileID != "reference_pack_application" || *fact.DependencyStrategy != strategyBroad {
			t.Fatalf("fact %+v", fact)
		}
		if _, confined := plan.ReadBoundary.Units[check]; confined {
			t.Fatal("a self-sandboxing operation runs inside the boundary")
		}
		reads, attested := plan.ReadBoundary.Attested[check]
		if !attested {
			t.Fatal("the operation is not attested")
		}
		closure := map[string]bool{}
		for _, index := range reads.Sources {
			closure[plan.SourceInputs[index].Path] = true
		}
		// The server embeds the generated web assets, so what they are
		// generated from is in the key, and their directory, which no
		// snapshot holds, is what the sandbox may bind besides.
		for _, path := range []string{"cmd/server/main.go", "internal/app/server/server.go", "tools/contractgen/main.go", "contracts/index.json",
			"tools/reference-pack-modules/application-isolation.mjs", "tools/harness/test-catalog/go-build-context.mjs", "go.sum", "apps/web/package.json"} {
			if !closure[path] {
				t.Errorf("the closure leaves out %s", path)
			}
		}
		for _, path := range []string{"tools/harness/browser/index.mjs", "internal/testutil/harnessplan/plan.go", "tools/harness/test-support/documents.mjs"} {
			if closure[path] {
				t.Errorf("the closure holds %s", path)
			}
		}
		if !slices.ContainsFunc(reads.Generated, func(directory string) bool { return strings.Contains(directory, "webassets") }) {
			t.Fatalf("generated directories %v", reads.Generated)
		}
		// It reads that directory, so it waits for the directory's publisher
		// (REQ-362); planning refuses it otherwise.
		if needs := plan.Graph.Units[check].Needs; !slices.Contains(needs, "operation:harness.embedded_web_assets") {
			t.Fatalf("the check does not wait for the embedded web assets: needs %v", needs)
		}
		// Off, the plan keeps no key, and still holds the operation to its list.
		off, err := Prepare(root, command(map[string]string{"OPERATION": "harness.reference_pack_runtime_boundary"}), now, 42)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(off.ReadBoundary.Attested[check].Sources, reads.Sources) || !slices.Equal(off.ReadBoundary.Attested[check].Generated, reads.Generated) {
			t.Fatal("the attested closure depends on the cache mode")
		}
	})

	t.Run("the boundary is turned off only for an exact selection", func(t *testing.T) {
		off := func(cli map[string]string) map[string]string {
			cli[readBoundaryInput] = "off"
			return cli
		}
		for name, request := range map[string]Request{
			"an owner's whole slice":    command(off(map[string]string{"OWNER": "harness.command_surface"})),
			"a suite":                   command(off(map[string]string{"SUITE": "backend-unit"})),
			"the derived suite":         command(off(map[string]string{"SUITE": "beyond-check"})),
			"an operation and an owner": command(map[string]string{"OPERATION": "harness.lint_go_vet", "OWNER": "harness.command_surface"}),
			"an unreusable operation":   command(map[string]string{"OPERATION": "harness.build_web"}),
			"a state-changing command":  command(map[string]string{"OPERATION": "harness.db_reset"}),
			"an unknown operation":      command(map[string]string{"OPERATION": "harness.no_such_operation"}),
			"a malformed operation":     command(map[string]string{"OPERATION": "lint"}),
		} {
			if _, err := Prepare(root, request, now, 42); !errors.Is(err, ErrSelection) {
				t.Errorf("%s: Prepare = %v, want ErrSelection", name, err)
			}
		}
		// The input is test-slice's alone, and only from the command line.
		// Make refuses it on any other command; a planner that is handed it
		// anyway turns nothing off.
		inherited := command(map[string]string{"OWNER": "harness.command_surface", "ROWS": row})
		inherited.Environment[readBoundaryInput] = "off"
		for name, request := range map[string]Request{
			"an inherited variable": inherited,
			"an aggregate":          {Kind: "aggregate", Target: "check", Environment: environment(off(map[string]string{}))},
			"another command":       {Kind: "command", Target: "lint", Environment: environment(off(map[string]string{"CHECK": "go"}))},
		} {
			plan, err := Prepare(root, request, now, 42)
			if err != nil || plan.Manifest.ReadBoundary != "enforced" || plan.Manifest.DeclaredInputs[readBoundaryInput] == "off" {
				t.Errorf("%s: Prepare = %v, and the boundary is not enforced", name, err)
			}
		}
	})

	t.Run("invalid and unsupported requests are rejected before work", func(t *testing.T) {
		owned := map[string]string{"OWNER": "harness.command_surface", "ROWS": row}
		with := func(request Request, change func(map[string]string)) Request {
			request.Environment = maps.Clone(request.Environment)
			change(request.Environment)
			return request
		}
		for name, test := range map[string]struct {
			request Request
			want    error
		}{
			"unknown command":              {Request{Kind: "command", Target: "no-such-command", Environment: environment(nil)}, ErrSelection},
			"unknown owner":                {command(map[string]string{"OWNER": "harness.no_such_owner"}), ErrSelection},
			"row of another owner":         {command(map[string]string{"OWNER": "harness.test_catalog", "ROWS": row}), ErrSelection},
			"no service-backed rows":       {command(map[string]string{"OWNER": "harness.command_surface", "SCOPE": "services"}), ErrSelection},
			"shuffle seed with shell rows": {command(map[string]string{"OWNER": "harness.command_surface", "ROWS": "harness.command_surface.behavior.cleanup_contract", "GO_SHUFFLE_SEED": "7"}), ErrSelection},
			"attach outside service scope": {command(map[string]string{"OWNER": "harness.command_surface", "ROWS": row, servicesModeInput: "attach"}), ErrSelection},
			"session file in owned mode":   {command(map[string]string{"OWNER": "harness.command_surface", "ROWS": row, servicesSessionFileInput: "/tmp/session.json"}), ErrSelection},
			"reserved service state":       {with(command(owned), func(e map[string]string) { e["CARTULARY_TEST_SERVICES_SUITE_ID"] = "x" }), ErrSelection},
			"invalid run ID":               {with(command(owned), func(e map[string]string) { e[runIDEnvironment] = "../escape" }), ErrSelection},
			"missing Node runtime":         {with(command(owned), func(e map[string]string) { e["NODE_BIN"] = filepath.Join(root, "no-such-node") }), ErrSelection},
			"nested budget without tokens": {with(command(owned), func(e map[string]string) { e[hostAdmissionLease] = "lease" }), ErrSelection},
		} {
			_, err := Prepare(root, test.request, now, 42)
			if !errors.Is(err, test.want) {
				t.Errorf("%s: Prepare = %v, want %v", name, err, test.want)
			}
			t.Logf("%s: %v", name, err)
		}
	})
}
