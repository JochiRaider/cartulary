//go:build linux

package harnessplan

import (
	"errors"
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
	})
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
		if got.Class != expected.class || got.Paths != expected.paths || got.OutsidePaths != expected.outside ||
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
	if want := []ImpactOrigin{{Origin: declared, Units: 1, EstimatedWorkMS: 5000}, {Origin: Origin{Kind: OriginRunner, Path: "tools"}, Units: 1, EstimatedWorkMS: 2000}}; !slices.Equal(shared.Origins, want) || shared.OriginsOmitted != 0 {
		t.Fatalf("origins of the shared change = %+v", shared.Origins)
	}
	if outside := report.ChangeSets[2]; len(outside.Origins) != 0 {
		t.Fatalf("a change outside every closure has origins %+v", outside.Origins)
	}
	// Nearest-rank over 0, 2000, 5000, 5000 and 7000.
	if report.Summary != (ImpactSummary{ChangeSets: 5, None: 1, Some: 3, All: 1, MedianInvalidatedWorkMS: 5000, P90InvalidatedWorkMS: 7000}) {
		t.Fatalf("summary = %+v", report.Summary)
	}

	t.Run("bounded listing", func(t *testing.T) {
		wide := &Plan{Graph: &Graph{Units: map[string]*Unit{}}, SourceInputs: []SourceInput{{Path: "shared"}}, CacheInputs: map[string][]int{}}
		for i := range impactUnitLimit + 3 {
			id := "row:" + string(rune('a'+i))
			wide.Graph.Units[id] = &Unit{ID: id, EstimatedWorkMS: int64(i)}
			wide.Cache = append(wide.Cache, CacheFact{UnitID: id, Eligible: true, DependencyDigest: text(id)})
			wide.CacheInputs[id] = []int{0}
		}
		got := wide.Impact("check", []ChangeSet{{Label: "shared", Paths: []string{"shared"}}}).ChangeSets[0]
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
	})
}
