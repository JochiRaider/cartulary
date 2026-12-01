//go:build linux

package harnessplan

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestCacheImpact(t *testing.T) {
	text := func(value string) *string { return &value }
	selected := Origin{Kind: OriginSelectedPackage, Path: "a"}
	declared := Origin{Kind: OriginReadsDirective, Path: "tools/x.json", File: "a/one.go"}
	plan := &Plan{
		Graph: &Graph{Digest: "sha256:graph", Units: map[string]*Unit{
			"row:heavy":  {ID: "row:heavy", EstimatedWorkMS: 5000, RowBindings: []RowBinding{{RowID: "module.b.unit.two"}, {RowID: "module.a.unit.one"}}},
			"row:light":  {ID: "row:light", EstimatedWorkMS: 2000},
			"row:always": {ID: "row:always", EstimatedWorkMS: 9000},
		}},
		SourceInputs: []SourceInput{{Path: "a/one.go"}, {Path: "a/sub/two.go"}, {Path: "b/three.go"}, {Path: "tools/x.json"}},
		Cache: []CacheFact{
			{UnitID: "row:always", Reason: text("policy_none")},
			{UnitID: "row:heavy", Eligible: true, DependencyDigest: text("sha256:heavy")},
			{UnitID: "row:light", Eligible: true, DependencyDigest: text("sha256:light")},
		},
		CacheInputs: map[string][]int{"sha256:heavy": {0, 1, 3}, "sha256:light": {2, 3}},
		// The heavy unit selects package a and declares the shared file; the
		// light unit imports package b and holds the shared file as its
		// runner's.
		CacheOrigins: map[string]ClosureOrigins{
			"sha256:heavy": {Origins: []Origin{selected, declared}, Runs: [][2]int{{0, 2}, {1, 1}}},
			"sha256:light": {Origins: []Origin{{Kind: OriginImportedPackage, Path: "b"}, {Kind: OriginRunner, Path: "tools"}}, Runs: [][2]int{{0, 1}, {1, 1}}},
		},
	}
	report := plan.Impact("check", []ChangeSet{
		{Label: "one", Paths: []string{"a/one.go"}},
		{Label: "shared", Paths: []string{"tools/x.json"}},
		{Label: "outside", Paths: []string{"notes/guide.md"}},
		{Label: "directory", Paths: []string{"a"}},
		{Label: "spelling", Paths: []string{"./b/three.go", "b/three.go", "../elsewhere", "/absolute"}},
	}, nil)
	if report.SchemaID != ImpactSchema || report.Target != "check" || report.GraphDigest != "sha256:graph" ||
		report.Units != 3 || report.EligibleUnits != 2 || report.EligibleWorkMS != 7000 {
		t.Fatalf("report header = %+v", report)
	}
	type want struct {
		class             string
		paths, outside    int
		units             []string
		work              int64
		firstPaths, roots []string
	}
	for i, expected := range []want{
		{"some", 1, 0, []string{"row:heavy"}, 5000, []string{"a/one.go"}, []string{"a"}},
		{"all", 1, 0, []string{"row:heavy", "row:light"}, 7000, []string{"tools/x.json"}, []string{"tools"}},
		{"none", 1, 1, []string{}, 0, nil, []string{"notes"}},
		{"some", 1, 0, []string{"row:heavy"}, 5000, []string{"a/one.go", "a/sub/two.go"}, []string{"a"}},
		{"some", 1, 0, []string{"row:light"}, 2000, []string{"b/three.go"}, []string{"b"}},
	} {
		got := report.ChangeSets[i]
		ids := []string{}
		for _, unit := range got.Units {
			ids = append(ids, unit.UnitID)
		}
		if got.Reach != expected.class || got.Paths != expected.paths || got.OutsidePaths != expected.outside ||
			got.InvalidatedUnits != len(expected.units) || got.InvalidatedWorkMS != expected.work ||
			!slices.Equal(ids, expected.units) || !slices.Equal(got.Roots, expected.roots) {
			t.Fatalf("change-set %s = %+v", got.Label, got)
		}
		var named []string
		if len(got.Units) != 0 {
			for _, entry := range got.Units[0].Paths {
				named = append(named, entry.Path)
			}
		}
		if len(got.Units) != 0 && !slices.Equal(named, expected.firstPaths) {
			t.Fatalf("change-set %s names %v", got.Label, named)
		}
		if len(got.Units) != 0 && got.Units[0].UnitID == "row:heavy" && (got.Units[0].Rows != 2 || got.Units[0].FirstRow != "module.a.unit.one") {
			t.Fatalf("change-set %s rows = %+v", got.Label, got.Units[0])
		}
	}
	// Each changed path carries why its unit holds it, and a change-set says
	// how much work each origin accounts for: the shared file re-runs the
	// heavy unit through its directive and the light one through its runner.
	if got := report.ChangeSets[0].Units[0].Paths[0].Origin; got != selected {
		t.Fatalf("origin of a selected package's file = %+v", got)
	}
	shared := report.ChangeSets[1]
	if want := []ImpactOrigin{{Origin: declared, Units: 1, EstimatedWorkMS: 5000, ExclusiveUnits: 1, ExclusiveWorkMS: 5000}, {Origin: Origin{Kind: OriginRunner, Path: "tools"}, Units: 1, EstimatedWorkMS: 2000, ExclusiveUnits: 1, ExclusiveWorkMS: 2000}}; !slices.Equal(shared.Origins, want) || shared.OriginsOmitted != 0 {
		t.Fatalf("origins of the shared change = %+v", shared.Origins)
	}
	if outside := report.ChangeSets[2]; len(outside.Origins) != 0 {
		t.Fatalf("a change outside every closure has origins %+v", outside.Origins)
	}
	// Nearest-rank over 0, 2000, 5000, 5000 and 7000.
	if got := report.Summary; got.ChangeSets != 5 || got.ReachNone != 1 || got.ReachSome != 3 || got.ReachAll != 1 || got.MedianInvalidatedWorkMS != 5000 || got.P90InvalidatedWorkMS != 7000 {
		t.Fatalf("summary = %+v", report.Summary)
	}

	t.Run("classes, exclusive cost, candidates and the longest unit", func(t *testing.T) {
		// Two eligible units share tools/x.json: the heavy one through its
		// directive alone, the light one through its runner and an imported
		// package. A product owner owns the heavy unit; the always unit runs
		// every time.
		runner, imported := Origin{Kind: OriginRunner, Path: "tools"}, Origin{Kind: OriginImportedPackage, Path: "tools"}
		analysis := &ImpactAnalysis{
			Contributors: map[string]map[int][]Origin{"sha256:light": {3: {imported}}},
			Product:      map[string]bool{"row:heavy": true},
			Candidates: []CandidateUnit{
				{Kind: CandidateGoRows, UnitID: "row:heavy", OverheadMS: 1000, Items: []CandidateItem{
					{ID: "module.a.unit.one", Closure: "sha256:one", WorkMS: 3000}, {ID: "module.b.unit.two", Closure: "sha256:two", WorkMS: 1000}}},
				{Kind: CandidateOperations, UnitID: "row:always", Items: []CandidateItem{{ID: "always", WorkMS: 9000, Fresh: "no_declared_inputs"}}},
			},
			CandidateInputs: map[string][]int{"sha256:one": {0, 3}, "sha256:two": {1}},
		}
		report := plan.Impact("check", []ChangeSet{
			{Label: "one", Paths: []string{"a/one.go"}},
			{Label: "shared", Paths: []string{"tools/x.json"}},
			{Label: "light", Paths: []string{"b/three.go"}},
			{Label: "outside", Paths: []string{"notes/guide.md"}},
		}, analysis)
		if report.AlwaysRunUnits != 1 || report.AlwaysRunWorkMS != 9000 || report.LongestAlways.UnitID != "row:always" ||
			report.FreshUnits != 1 || report.LongestFresh.UnitID != "row:always" {
			t.Fatalf("always-run figures = %+v", report)
		}
		if want := []CandidateTotal{{Kind: CandidateGoRows, Units: 1, Items: 2, WorkMS: 5000}, {Kind: CandidateVitestFiles}, {Kind: CandidateBrowserCohorts},
			{Kind: CandidateOperations, Units: 1, Items: 1, WorkMS: 9000, FreshItems: 1}}; !slices.Equal(report.Candidates, want) {
			t.Fatalf("candidate totals = %+v", report.Candidates)
		}
		classes := []string{}
		for _, set := range report.ChangeSets {
			classes = append(classes, set.Class)
			if set.Longest.UnitID != "row:always" {
				t.Fatalf("%s: longest = %+v", set.Label, set.Longest)
			}
		}
		// The shared file reaches the product unit only through a directive:
		// reading a file is not owning it, so that change-set is the harness's.
		if !slices.Equal(classes, []string{ClassProduct, ClassHarness, ClassHarness, ClassNone}) {
			t.Fatalf("classes = %v", classes)
		}
		// The directive alone brings the shared file to the heavy unit, so
		// its leaving would spare that unit; the light unit holds the file
		// through two contributors, so neither alone spares it.
		shared := report.ChangeSets[1]
		for _, origin := range shared.Origins {
			switch origin.Origin {
			case declared:
				if origin.ExclusiveUnits != 1 || origin.ExclusiveWorkMS != 5000 {
					t.Fatalf("directive origin = %+v", origin)
				}
			case runner:
				if origin.ExclusiveUnits != 0 || origin.ExclusiveWorkMS != 0 {
					t.Fatalf("runner origin = %+v", origin)
				}
			default:
				t.Fatalf("unexpected origin %+v", origin)
			}
		}
		// Records per row re-run the first row and the unit's overhead where
		// today the whole unit runs; the fresh operation always runs.
		if got := report.ChangeSets[0].Candidates; got[0] != (CandidateImpact{Kind: CandidateGoRows, InvalidatedItems: 1, InvalidatedUnits: 1, InvalidatedWorkMS: 4000, CurrentWorkMS: 5000, CurrentNarrowUnits: 1}) ||
			got[3] != (CandidateImpact{Kind: CandidateOperations, FreshItems: 1, InvalidatedUnits: 1, InvalidatedWorkMS: 9000, CurrentWorkMS: 9000}) {
			t.Fatalf("candidates of a one-row change = %+v", got)
		}
		if got := report.ChangeSets[3].Candidates[0]; got.InvalidatedItems != 0 || got.CurrentWorkMS != 0 {
			t.Fatalf("candidates of an outside change = %+v", got)
		}
		summary := report.Summary
		if summary.None+summary.Harness+summary.Product != summary.ChangeSets || summary.Product != 1 || summary.ProductDistribution.ChangeSets != 1 {
			t.Fatalf("class totals = %+v", summary)
		}
		// The drivers are the product change-set's origins with their work
		// (G125); the harness change-set's directive is not among them.
		if len(summary.Drivers) != len(report.ChangeSets[0].Origins) || summary.DriversOmitted != 0 {
			t.Fatalf("drivers = %+v, product origins %+v", summary.Drivers, report.ChangeSets[0].Origins)
		}
		for _, origin := range report.ChangeSets[0].Origins {
			if !slices.Contains(summary.Drivers, ImpactDriver{Origin: origin.Origin, ChangeSets: 1, WorkMS: origin.EstimatedWorkMS, ExclusiveWorkMS: origin.ExclusiveWorkMS}) {
				t.Fatalf("drivers %+v lack %+v", summary.Drivers, origin)
			}
		}
		if slices.ContainsFunc(summary.Drivers, func(driver ImpactDriver) bool { return driver.Origin == declared }) {
			t.Fatal("a harness change-set's origin counted as a driver")
		}
		if !slices.IsSortedFunc(summary.Drivers, func(a, b ImpactDriver) int {
			return cmp.Or(cmp.Compare(b.ExclusiveWorkMS, a.ExclusiveWorkMS), cmp.Compare(b.WorkMS, a.WorkMS))
		}) {
			t.Fatalf("drivers are not heaviest first: %+v", summary.Drivers)
		}
		// Per row, the one-row change and the shared file each re-run the
		// first row and the overhead, 4000 of 5000; the light change re-runs
		// no heavy unit.
		if got := summary.Candidates[0]; got.Affected != 2 || got.MeanRerunPermille != 800 || got.ReusingAll != 2 || got.ProductReusingAll != 0 {
			t.Fatalf("go row summary = %+v", got)
		}
		// A fresh operation re-runs on every change-set, but it was never
		// reusable, so it leaves the kind reusing all it could.
		if got := summary.Candidates[3]; got.ReusingAll != 4 || got.Affected != 0 {
			t.Fatalf("operation summary = %+v", got)
		}
	})

	t.Run("a change-set is product when it touches source a product owner holds for itself", func(t *testing.T) {
		// The product unit selects package a, declares fixtures/case and holds
		// the module manifest: its owner owns them. Package a carries a
		// directive for the catalog, its runner brings tools/run.mjs, and it
		// imports package support, which only the harness unit selects: it
		// reads or runs them and owns none of them.
		owned := &Plan{
			Graph: &Graph{Units: map[string]*Unit{"row:p": {ID: "row:p", EstimatedWorkMS: 3000}, "row:h": {ID: "row:h", EstimatedWorkMS: 1000}}},
			SourceInputs: []SourceInput{{Path: "a/p.go"}, {Path: "fixtures/case/in.json"}, {Path: "go.mod"}, {Path: "support/s.go"},
				{Path: "tools/run.mjs"}, {Path: "tools/test_families/harness.x.json"}},
			Cache:       []CacheFact{{UnitID: "row:h", Eligible: true, DependencyDigest: text("sha256:h")}, {UnitID: "row:p", Eligible: true, DependencyDigest: text("sha256:p")}},
			CacheInputs: map[string][]int{"sha256:p": {0, 1, 2, 3, 4, 5}, "sha256:h": {3}},
			CacheOrigins: map[string]ClosureOrigins{
				"sha256:p": {Origins: []Origin{
					{Kind: OriginSelectedPackage, Path: "a"}, {Kind: OriginFixtureRoot, Path: "fixtures/case"},
					{Kind: OriginModuleFiles, Path: "."}, {Kind: OriginImportedPackage, Path: "support"},
					{Kind: OriginRunner, Path: "tools/run.mjs"}, {Kind: OriginReadsDirective, Path: "tools/test_families", File: "a/p.go"},
				}, Runs: [][2]int{{0, 1}, {1, 1}, {2, 1}, {3, 1}, {4, 1}, {5, 1}}},
				"sha256:h": {Origins: []Origin{{Kind: OriginSelectedPackage, Path: "support"}}, Runs: [][2]int{{0, 1}}},
			},
		}
		analysis := &ImpactAnalysis{Product: map[string]bool{"row:p": true}, Contributors: map[string]map[int][]Origin{}, CandidateInputs: map[string][]int{}}
		classOf := func(analysis *ImpactAnalysis, paths ...string) string {
			t.Helper()
			return owned.Impact("check", []ChangeSet{{Label: paths[0], Paths: paths}}, analysis).ChangeSets[0].Class
		}
		for path, want := range map[string]string{
			"a/p.go":                             ClassProduct, // the package its rows select
			"fixtures/case/in.json":              ClassProduct, // the fixture root its rows declare
			"go.mod":                             ClassProduct, // the module manifest it builds from
			"support/s.go":                       ClassHarness, // shared test support its rows do not select
			"tools/test_families/harness.x.json": ClassHarness, // read through its own code's directive
			"tools/run.mjs":                      ClassHarness, // its runner
			"notes/guide.md":                     ClassNone,
		} {
			if got := classOf(analysis, path); got != want {
				t.Errorf("%s: class %s, want %s", path, got, want)
			}
		}
		// A file a later contributor brings through an owned origin is owned.
		analysis.Contributors["sha256:p"] = map[int][]Origin{4: {{Kind: OriginSelectedPackage, Path: "tools"}}}
		if got := classOf(analysis, "tools/run.mjs"); got != ClassProduct {
			t.Fatalf("a runner file the unit also selects: class %s", got)
		}
		if got := classOf(analysis, "support/s.go", "tools/run.mjs"); got != ClassProduct {
			t.Fatalf("a change-set with one owned file: class %s", got)
		}
	})

	t.Run("bounded listing", func(t *testing.T) {
		wide := &Plan{Graph: &Graph{Units: map[string]*Unit{}}, SourceInputs: []SourceInput{{Path: "shared"}}, CacheInputs: map[string][]int{}}
		for i := range impactUnitLimit + 3 {
			id := "row:" + string(rune('a'+i))
			wide.Graph.Units[id] = &Unit{ID: id, EstimatedWorkMS: int64(i)}
			wide.Cache = append(wide.Cache, CacheFact{UnitID: id, Eligible: true, DependencyDigest: text(id)})
			wide.CacheInputs[id] = []int{0}
		}
		got := wide.Impact("check", []ChangeSet{{Label: "shared", Paths: []string{"shared"}}}, nil).ChangeSets[0]
		if got.InvalidatedUnits != impactUnitLimit+3 || len(got.Units) != impactUnitLimit || got.Units[0].EstimatedWorkMS != int64(impactUnitLimit+2) {
			t.Fatalf("listing = %+v", got)
		}
	})

	t.Run("change-sets from git", func(t *testing.T) {
		if _, err := exec.LookPath("git"); err != nil {
			t.Fatal("git is required to read change-sets")
		}
		root := t.TempDir()
		run := func(args ...string) {
			t.Helper()
			command := exec.Command("git", append([]string{"-c", "user.name=planner", "-c", "user.email=planner@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
			command.Dir = root
			if output, err := command.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v: %s", args, err, output)
			}
		}
		write := func(relative, content string) {
			t.Helper()
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, relative)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, relative), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		run("init", "-q")
		write("a/one.go", "package a\n")
		write("b/two.go", "package b\n")
		run("add", ".")
		run("commit", "-q", "-m", "first")
		write("a/one.go", "package a\n\n// changed\n")
		run("commit", "-q", "-am", "second")
		run("rm", "-q", "b/two.go")
		write("c/three.go", "package c\n")
		run("add", ".")
		run("commit", "-q", "-m", "third")

		sets, err := RangeChangeSets(root, "HEAD~2..HEAD")
		if err != nil || len(sets) != 2 || !slices.Equal(sets[0].Paths, []string{"a/one.go"}) || !slices.Equal(sets[1].Paths, []string{"b/two.go", "c/three.go"}) || len(sets[0].Label) != 9 {
			t.Fatalf("range change-sets = %+v, %v", sets, err)
		}
		if sets, err = RangeChangeSets(root, "HEAD~2"); err != nil || len(sets) != 1 || !slices.Equal(sets[0].Paths, []string{"a/one.go", "b/two.go"}) {
			t.Fatalf("root commit change-set = %+v, %v", sets, err)
		}
		// A window reads back from HEAD to the last product change-sets: the
		// newest commit reaches only the harness's unit, the one before it the
		// product's.
		windowed := &Plan{
			Graph:        &Graph{Units: map[string]*Unit{"row:a": {ID: "row:a", OwnerID: "module.a", EstimatedWorkMS: 3000}, "row:b": {ID: "row:b", OwnerID: "harness.b", EstimatedWorkMS: 1000}}},
			SourceInputs: []SourceInput{{Path: "a/one.go"}, {Path: "b/two.go"}, {Path: "c/three.go"}},
			Cache:        []CacheFact{{UnitID: "row:a", Eligible: true, DependencyDigest: text("sha256:a")}, {UnitID: "row:b", Eligible: true, DependencyDigest: text("sha256:b")}},
			CacheInputs:  map[string][]int{"sha256:a": {0}, "sha256:b": {1, 2}},
			CacheOrigins: map[string]ClosureOrigins{
				"sha256:a": {Origins: []Origin{{Kind: OriginSelectedPackage, Path: "a"}}, Runs: [][2]int{{0, 1}}},
				"sha256:b": {Origins: []Origin{{Kind: OriginSelectedPackage, Path: "b"}}, Runs: [][2]int{{0, 2}}},
			},
		}
		window, err := windowed.ImpactWindow(root, "check", 1, nil)
		if err != nil || window.Window == nil || *window.Window != (ImpactWindow{ProductChangeSets: 1, Commits: 2}) || len(window.ChangeSets) != 2 ||
			window.ChangeSets[0].Class != ClassProduct || window.ChangeSets[1].Class != ClassHarness || window.Summary.ProductDistribution.MedianInvalidatedWorkMS != 3000 {
			t.Fatalf("window of one product change-set = %+v, %v", window, err)
		}
		if window, err = windowed.ImpactWindow(root, "check", 5, nil); err != nil || *window.Window != (ImpactWindow{ProductChangeSets: 2, Commits: 3, LimitReached: true}) {
			t.Fatalf("window past the history = %+v, %v", window.Window, err)
		}
		if _, err := windowed.ImpactWindow(root, "check", 0, nil); !errors.Is(err, ErrSelection) {
			t.Fatalf("empty window: %v", err)
		}
		for _, revisions := range []string{"--all", "HEAD..HEAD..HEAD", "HEAD HEAD", "", "missing..HEAD"} {
			if _, err := RangeChangeSets(root, revisions); !errors.Is(err, ErrSelection) {
				t.Fatalf("RANGE %q: %v", revisions, err)
			}
		}

		write("a/one.go", "package a\n")
		write("d/new.go", "package d\n")
		if err := os.Remove(filepath.Join(root, "c/three.go")); err != nil {
			t.Fatal(err)
		}
		worktree, err := WorktreeChangeSet(root)
		slices.Sort(worktree.Paths)
		if err != nil || worktree.Label != "worktree" || !slices.Equal(worktree.Paths, []string{"a/one.go", "c/three.go", "d/new.go"}) {
			t.Fatalf("worktree change-set = %+v, %v", worktree, err)
		}

		write("paths.txt", "# changed paths\n\na/one.go\n  c/three.go  \n")
		listed, err := FileChangeSet(root, "paths.txt")
		if err != nil || listed.Label != "paths" || !slices.Equal(listed.Paths, []string{"a/one.go", "c/three.go"}) {
			t.Fatalf("file change-set = %+v, %v", listed, err)
		}
		if _, err := FileChangeSet(root, "absent.txt"); !errors.Is(err, ErrSelection) {
			t.Fatalf("absent INPUT: %v", err)
		}

		// Reading change-sets writes nothing in the checkout: every file
		// beside Git's own directory keeps its bytes, mode and times, and no
		// file appears or goes.
		checkout := func() map[string]string {
			t.Helper()
			state := map[string]string{}
			err := filepath.WalkDir(root, func(name string, entry os.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if entry.IsDir() && entry.Name() == ".git" {
					return filepath.SkipDir
				}
				info, err := entry.Info()
				if err != nil {
					return err
				}
				content := ""
				if info.Mode().IsRegular() {
					data, err := os.ReadFile(name)
					if err != nil {
						return err
					}
					content = string(data)
				}
				state[name] = fmt.Sprintf("%v %d %d %q", info.Mode(), info.Size(), info.ModTime().UnixNano(), content)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			return state
		}
		before := checkout()
		if _, err := WorktreeChangeSet(root); err != nil {
			t.Fatal(err)
		}
		if _, err := RangeChangeSets(root, "HEAD~2..HEAD"); err != nil {
			t.Fatal(err)
		}
		if _, err := windowed.ImpactWindow(root, "check", 5, nil); err != nil {
			t.Fatal(err)
		}
		if _, err := FileChangeSet(root, "paths.txt"); err != nil {
			t.Fatal(err)
		}
		if after := checkout(); !maps.Equal(after, before) {
			t.Fatalf("reading change-sets changed the checkout:\nbefore %v\nafter  %v", before, after)
		}
	})
}
