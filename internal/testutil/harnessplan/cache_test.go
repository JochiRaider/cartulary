package harnessplan

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/gopackages"
)

func TestCacheFacts(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"go.mod":                            "module example.com/m\n\ngo 1.27\n",
		"a/a.go":                            "package a\n\nimport (\n\t\"fmt\"\n\t\"example.com/m/b\"\n)\n\nvar _ = fmt.Sprint(b.B)\n",
		"a/a_test.go":                       "package a\n\nimport _ \"example.com/m/t\"\n",
		"a/a_never.go":                      "//go:build never\n\npackage a\n\nimport _ \"example.com/m/c\"\n",
		"b/b_never.go":                      "//go:build never\n\npackage b\n\nimport _ \"example.com/m/c\"\n",
		"b/data/unread.txt":                 "unread\n",
		"b/sub/sub.go":                      "package sub\n",
		"a/testdata/input.txt":              "data\n",
		"b/b.go":                            "package b\n\nconst B = 1\n",
		"b/launch.go":                       "package b\n\n// A path in a string declares nothing; the directive does.\n//\n//cartulary:reads tools/launch/entry.mjs configs2/read.json\nconst (\n\tlaunched = \"tools/launch/entry.mjs\"\n\tnamed    = \"tools/other.json\"\n)\n",
		"tools/launch/entry.mjs":            "import { d } from \"./dep.mjs\";\n",
		"tools/launch/dep.mjs":              "export const d = 1;\n",
		"tools/launch/unused.mjs":           "export {};\n",
		"configs2/read.json":                "{}\n",
		"t/t.go":                            "package t\n",
		"c/c.go":                            "package c\n",
		"r/r.go":                            "package r\n\nimport _ \"example.com/m/s\"\n",
		"r/r_test.go":                       "package r\n\nimport _ \"example.com/m/c\"\n",
		"s/s.go":                            "package s\n",
		"configs/app.json":                  "{}\n",
		"tools/harness_helpers.json":        "{}\n",
		"tools/other.json":                  "{}\n",
		"tools/test_families/owner.json":    "{}\n",
		"contracts/probe-owner/case.json":   "{}\n",
		"fixtures/case/input.json":          "{}\n",
		"fixtures/other/input.json":         "{}\n",
		"nested/go.mod":                     "module example.com/m/nested\n",
		"nested/go.sum":                     "\n",
		"nested/p/p.go":                     "package p\n",
		"pnpm-workspace.yaml":               "packages:\n  - apps/web\n  - packages/*\nstoreDir: .pnpm-store\n",
		"apps/web/package.json":             `{"name":"@m/web","dependencies":{"@m/lib":"workspace:*","react":"19"}}`,
		"apps/web/src/a.test.ts":            "test('a', () => {})\n",
		"packages/lib/package.json":         `{"name":"@m/lib","devDependencies":{"@m/base":"workspace:*"}}`,
		"packages/lib/src/lib.test.ts":      "test('lib', () => {})\n",
		"packages/base/package.json":        `{"name":"@m/base"}`,
		"packages/base/src/base.ts":         "export const base = 1\n",
		"packages/other/package.json":       `{"name":"@m/other"}`,
		"packages/other/src/other.ts":       "export const other = 1\n",
		"scripts/stray.test.ts":             "test('stray', () => {})\n",
		"tools/runner/cli.mjs":              "import { a } from \"./lib/a.mjs\";\nexport { b } from \"../runner/b\";\nimport \"node:fs\";\nimport x from \"some-package\";\nconst r = requireFrom(\"./gen/index.cjs\");\nawait import(\"./late.mjs\");\n",
		"tools/runner/lib/a.mjs":            "export const a = 1;\n",
		"tools/runner/b.mjs":                "export const b = 2;\n",
		"tools/runner/gen/index.cjs":        "module.exports = require(\"./one.cjs\");\n",
		"tools/runner/gen/one.cjs":          "module.exports = 1;\n",
		"tools/runner/late.mjs":             "export {};\n",
		"tools/runner/unused.mjs":           "export {};\n",
		"tools/testservices/main.go":        "package main\n",
		"svc/pg/pg.go":                      "package pg\n\nimport _ \"example.com/m/svc/lease\"\n",
		"svc/pg/pg_test.go":                 "package pg\n",
		"svc/s3/s3.go":                      "package s3\n\nimport _ \"example.com/m/svc/lease\"\n",
		"svc/lease/lease.go":                "package lease\n",
		"tools/harness_work_estimates.json": "{}\n",
	}
	write := func(relative, content string) {
		t.Helper()
		path := filepath.Join(root, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := func() []SourceInput {
		t.Helper()
		var inputs []SourceInput
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == ".cache" {
					return filepath.SkipDir // machine state, as Git ignores it
				}
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			relative, _ := filepath.Rel(root, path)
			sum := sha256.Sum256(data)
			inputs = append(inputs, SourceInput{Path: filepath.ToSlash(relative), Kind: "file", Mode: "0644", ByteDigest: "sha256:" + hex.EncodeToString(sum[:])})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		slices.SortFunc(inputs, func(a, b SourceInput) int {
			if a.Path < b.Path {
				return -1
			}
			return 1
		})
		return inputs
	}
	for relative, content := range files {
		write(relative, content)
	}

	unitAware := CacheProfile{ProfileID: "test_rows", DependencyStrategy: "unit_aware",
		InputRoots: []string{"a", "b", "c", "go.mod", "t"}, RunnerTypes: []string{RunnerGo},
		UnitInputs: &UnitInputs{RunnerPackages: []string{"r"}, Services: map[string][]string{"object_store": {"svc/s3"}, "postgres": {"svc/pg"}}}}
	frontend := CacheProfile{ProfileID: "vitest_rows", DependencyStrategy: "unit_aware",
		InputRoots: []string{"apps", "packages", "scripts"}, RunnerTypes: []string{RunnerVitest},
		UnitInputs: &UnitInputs{RunnerEntries: []string{"tools/runner/cli.mjs"}}}
	broad := CacheProfile{ProfileID: "build", DependencyStrategy: "broad", InputRoots: []string{"b", "go.mod"}}
	scan := CacheProfile{ProfileID: "scan", DependencyStrategy: strategySnapshot}
	in := &Inputs{
		GoModules: GoModules{Modules: []GoModule{{Root: "nested", ModulePath: "example.com/m/nested", Version: "v0.1.0"}}},
		Cache:     CacheRegistry{Profiles: []CacheProfile{unitAware, frontend, broad, scan}},
		// An operation names its profile in the work-graph owner (G113).
		Owner: Owner{PolicyUnits: map[string]PolicyUnit{"harness.build": {CacheProfile: "build"}, "harness.scan": {CacheProfile: "scan"}}},
		Catalog: Catalog{
			// Both owners have a manifest in the snapshot. No closure below
			// holds it: a unit's bindings carry what its rows select.
			Owners: []CatalogOwner{{OwnerID: "module.probe_owner", ManifestPath: "tools/test_families/owner.json"},
				{OwnerID: "web.probe", ManifestPath: "tools/test_families/owner.json"}},
			Rows: []Row{{RowID: "module.probe_owner.unit.a", OwnerID: "module.probe_owner", Runner: RunnerGo,
				Selector: Selector{Package: "./a", Tests: []string{"TestA"}}, FixtureInputRoots: []string{"fixtures/case"}},
				{RowID: "module.probe_owner.unit.nested", OwnerID: "module.probe_owner", Runner: RunnerGo,
					Selector: Selector{Package: "./nested/p", Tests: []string{"TestP"}}},
				{RowID: "web.probe.unit.web", OwnerID: "web.probe", Runner: RunnerVitest, Selector: Selector{File: "apps/web/src/a.test.ts", ProjectID: "browser-unit", Titles: []string{"a"}}},
				{RowID: "web.probe.unit.lib", OwnerID: "web.probe", Runner: RunnerVitest, Selector: Selector{File: "packages/lib/src/lib.test.ts", ProjectID: "node-unit", Titles: []string{"lib"}}},
				{RowID: "web.probe.unit.stray", OwnerID: "web.probe", Runner: RunnerVitest, Selector: Selector{File: "scripts/stray.test.ts", ProjectID: "node-unit", Titles: []string{"stray"}}}},
		},
		rowIndex: map[string]int{"module.probe_owner.unit.a": 0, "module.probe_owner.unit.nested": 1, "web.probe.unit.web": 2, "web.probe.unit.lib": 3, "web.probe.unit.stray": 4},
	}
	goUnit := &Unit{ID: "go:a", CachePolicy: "content_addressed", RowBindings: []RowBinding{{RowID: "module.probe_owner.unit.a", Runner: RunnerGo}},
		EvidenceOutputs: []string{"rows/module.probe_owner.unit.a.json", "unit-results/go-a.json"}, SemanticDigest: "sha256:" + digest("go:a")}
	artifact := []ArtifactOutput{{ArtifactType: "file", RelativePath: "build/out", DestinationClass: "repository_artifact", Mode: "0644", ProducerIdentity: "operation:harness.build"}}
	buildUnit := &Unit{ID: "operation:harness.build", CachePolicy: "content_addressed", ArtifactOutputs: artifact, EvidenceOutputs: []string{"unit-results/operation-harness.build.json"}}
	facts := func(units ...*Unit) ([]CacheFact, map[string][]int, error) {
		graph := &Graph{Units: map[string]*Unit{}}
		for _, unit := range units {
			graph.Units[unit.ID] = unit
		}
		return CacheFacts(root, in, graph, snapshot(), CacheContext{ToolchainDigest: "sha256:" + digest("toolchain"), Platform: "linux/amd64", Go: processGoTool(t)}, false)
	}
	paths := func(source []SourceInput, indices []int) []string {
		var result []string
		for _, index := range indices {
			result = append(result, source[index].Path)
		}
		return result
	}

	t.Run("a Go unit's closure is its packages, their local imports and declared inputs", func(t *testing.T) {
		facts, inputs, err := facts(goUnit)
		if err != nil {
			t.Fatal(err)
		}
		fact := facts[0]
		if !fact.Eligible || *fact.DependencyStrategy != strategyGoPackages || *fact.ProfileID != "test_rows" {
			t.Fatalf("fact = %+v", fact)
		}
		got := paths(snapshot(), inputs[*fact.DependencyDigest])
		// A selected package brings everything beneath its directory. An
		// imported one brings the files the Go command compiles for it: not
		// a file its build constraints exclude, a data file it does not
		// embed, or a package beneath it that nothing imports. Imports come
		// from compiled files only, so the excluded files' import of c
		// brings nothing, and the selected package's test brings t. The
		// imported package declares a Node module, which brings its module
		// closure, and a file; a path that only appears in a string, a file
		// no code declares, and the owner's catalog manifest stay out.
		want := []string{"a/a.go", "a/a_never.go", "a/a_test.go", "a/testdata/input.txt", "b/b.go", "b/launch.go", "configs2/read.json",
			"fixtures/case/input.json", "go.mod", "r/r.go", "s/s.go", "t/t.go", "tools/launch/dep.mjs", "tools/launch/entry.mjs"}
		if !slices.Equal(got, want) {
			t.Fatalf("closure = %v\nwant      %v", got, want)
		}
	})

	t.Run("a package in a nested module closes over that module's manifests", func(t *testing.T) {
		nested := &Unit{ID: "go:nested", CachePolicy: "content_addressed", RowBindings: []RowBinding{{RowID: "module.probe_owner.unit.nested", Runner: RunnerGo}},
			EvidenceOutputs: []string{"rows/module.probe_owner.unit.nested.json", "unit-results/go-nested.json"}, SemanticDigest: "sha256:" + digest("go:nested")}
		facts, inputs, err := facts(nested)
		if err != nil || *facts[0].DependencyStrategy != strategyGoPackages {
			t.Fatalf("fact = %+v, %v", facts, err)
		}
		got := paths(snapshot(), inputs[*facts[0].DependencyDigest])
		for _, member := range []string{"nested/go.mod", "nested/go.sum", "nested/p/p.go"} {
			if !slices.Contains(got, member) {
				t.Fatalf("closure %v lacks %s", got, member)
			}
		}
	})

	t.Run("a Vitest unit closes over its workspaces and their declared dependencies", func(t *testing.T) {
		vitest := func(row string) *Unit {
			return &Unit{ID: "vitest:" + row, CachePolicy: "content_addressed", RowBindings: []RowBinding{{RowID: row, Runner: RunnerVitest}},
				EvidenceOutputs: []string{"rows/" + row + ".json"}, SemanticDigest: "sha256:" + digest(row)}
		}
		for row, want := range map[string][]string{
			"web.probe.unit.web": {"apps/web/package.json", "apps/web/src/a.test.ts", "packages/base/package.json", "packages/base/src/base.ts",
				"packages/lib/package.json", "packages/lib/src/lib.test.ts", "pnpm-workspace.yaml", "tools/runner/b.mjs", "tools/runner/cli.mjs", "tools/runner/gen/index.cjs", "tools/runner/gen/one.cjs", "tools/runner/late.mjs", "tools/runner/lib/a.mjs"},
			"web.probe.unit.lib": {"packages/base/package.json", "packages/base/src/base.ts", "packages/lib/package.json", "packages/lib/src/lib.test.ts", "pnpm-workspace.yaml",
				"tools/runner/b.mjs", "tools/runner/cli.mjs", "tools/runner/gen/index.cjs", "tools/runner/gen/one.cjs", "tools/runner/late.mjs", "tools/runner/lib/a.mjs"},
		} {
			facts, inputs, err := facts(vitest(row))
			if err != nil || *facts[0].DependencyStrategy != strategyWorkspaces || *facts[0].ProfileID != "vitest_rows" {
				t.Fatalf("%s fact = %+v, %v", row, facts, err)
			}
			if got := paths(snapshot(), inputs[*facts[0].DependencyDigest]); !slices.Equal(got, want) {
				t.Fatalf("%s closure = %v\nwant %v", row, got, want)
			}
		}
		facts, _, err := facts(vitest("web.probe.unit.stray"))
		if err != nil || *facts[0].DependencyStrategy != strategyBroadFallback {
			t.Fatalf("a file outside every workspace: %+v, %v", facts, err)
		}
	})

	t.Run("a Vitest unit follows imports that leave the workspaces, and reads directives", func(t *testing.T) {
		vitest := func(row string) *Unit {
			return &Unit{ID: "vitest:" + row, CachePolicy: "content_addressed", RowBindings: []RowBinding{{RowID: row, Runner: RunnerVitest}},
				EvidenceOutputs: []string{"rows/" + row + ".json"}, SemanticDigest: "sha256:" + digest(row)}
		}
		created := []string{"packages/lib/src/reach.test.ts", "tools/reach/helper.mjs", "tools/reach/dep.mjs", "tools/reach/unused.mjs", "tools/reach/data/table.json"}
		defer func() {
			for _, name := range created {
				_ = os.Remove(filepath.Join(root, name))
			}
		}()
		// A test imports a harness module by a path that leaves its
		// workspace and declares a registry it reads; the harness module
		// declares its data directory. An import that stays inside the
		// workspace, or reaches another workspace, is not followed.
		reach := "import { helper } from \"../../../tools/reach/helper.mjs\";\nimport local from \"./local\";\nimport other from \"../../other/src/other\";\n" +
			"const table = read(\n  //cartulary:reads tools/other.json\n  \"../../../tools/other.json\",\n);\n"
		write("packages/lib/src/reach.test.ts", reach)
		write("tools/reach/helper.mjs", "import \"./dep.mjs\";\n//cartulary:reads tools/reach/data\nexport const helper = 1;\n")
		write("tools/reach/dep.mjs", "export {};\n")
		write("tools/reach/unused.mjs", "export {};\n")
		write("tools/reach/data/table.json", "{}\n")
		// The workspace that declares lib as a dependency reaches the same.
		for _, row := range []string{"web.probe.unit.lib", "web.probe.unit.web"} {
			got, inputs, err := facts(vitest(row))
			if err != nil || *got[0].DependencyStrategy != strategyWorkspaces {
				t.Fatalf("%s fact = %+v, %v", row, got, err)
			}
			closure := paths(snapshot(), inputs[*got[0].DependencyDigest])
			for _, member := range []string{"tools/reach/helper.mjs", "tools/reach/dep.mjs", "tools/reach/data/table.json", "tools/other.json"} {
				if !slices.Contains(closure, member) {
					t.Errorf("%s closure lacks %s", row, member)
				}
			}
			if slices.Contains(closure, "tools/reach/unused.mjs") || slices.Contains(closure, "packages/other/src/other.ts") {
				t.Errorf("%s closure followed more than the imports that leave the workspaces: %v", row, closure)
			}
		}
		// An import that leaves the workspaces and cannot be resolved leaves
		// the closure unknown.
		write("packages/lib/src/reach.test.ts", "import absent from \"../../../tools/reach/absent.mjs\";\n")
		if got, _, err := facts(vitest("web.probe.unit.lib")); err != nil || *got[0].DependencyStrategy != strategyBroadFallback {
			t.Fatalf("an unresolvable import: %+v, %v", got, err)
		}
		// A directive that names nothing fails planning, in a workspace file
		// and in a module the workspace reaches.
		write("packages/lib/src/reach.test.ts", "//cartulary:reads tools/reach/absent.json\n")
		if _, _, err := facts(vitest("web.probe.unit.lib")); !errors.Is(err, ErrInput) || !strings.Contains(err.Error(), "packages/lib/src/reach.test.ts") {
			t.Fatalf("a directive in a workspace file that names nothing: %v", err)
		}
		write("packages/lib/src/reach.test.ts", reach)
		write("tools/reach/helper.mjs", "//cartulary:reads tools/reach/absent\nexport const helper = 1;\n")
		if _, _, err := facts(vitest("web.probe.unit.lib")); !errors.Is(err, ErrInput) || !strings.Contains(err.Error(), "tools/reach/helper.mjs") {
			t.Fatalf("a directive in a reached module that names nothing: %v", err)
		}
	})

	t.Run("a closure digest is the semantic digest of its document", func(t *testing.T) {
		source := snapshot()
		planner := &cachePlanner{source: source, entries: map[int][]byte{}}
		set := members{first: map[int]originID{0: reached, 2: reached}}
		metadata := map[string]any{"packages": []string{"a"}}
		got := planner.digest(strategyGoPackages, metadata, set)
		want := semanticDigest(map[string]any{"strategy": strategyGoPackages, "metadata": metadata, "entries": []SourceInput{source[0], source[2]}}, "")
		if got.digest != want {
			t.Fatalf("digest %s, want %s", got.digest, want)
		}
	})

	t.Run("only closure changes change the keys", func(t *testing.T) {
		before, _, err := facts(goUnit)
		if err != nil {
			t.Fatal(err)
		}
		write("c/c.go", "package c\n\nconst C = 2\n")
		write("tools/other.json", "{\"changed\":true}\n")
		unrelated, _, err := facts(goUnit)
		if err != nil {
			t.Fatal(err)
		}
		write("b/b.go", "package b\n\nconst B = 2\n")
		changed, _, err := facts(goUnit)
		if err != nil {
			t.Fatal(err)
		}
		if *unrelated[0].InputDigest != *before[0].InputDigest || *changed[0].InputDigest == *before[0].InputDigest {
			t.Fatal("cache keys do not follow the closure")
		}
	})

	t.Run("scheduling fields never change a key", func(t *testing.T) {
		key := func(unit Unit) string {
			t.Helper()
			result, _, err := facts(&unit)
			if err != nil {
				t.Fatal(err)
			}
			return *result[0].InputDigest
		}
		base := *goUnit
		base.RowBindings = []RowBinding{{RowID: "module.probe_owner.unit.a", Runner: RunnerGo, Selectors: []string{"TestA"}}}
		base.Command = Command{Executable: "go", Args: []string{"test", "-json", "-p=1", "-run", "^(?:TestA)$", "./a"}, Environment: map[string]string{"GOMAXPROCS": "1"}}
		scheduled := base
		scheduled.EstimatedWorkMS, scheduled.TimeoutMS = 90000, 600000
		scheduled.Claims = map[string]int64{"cpu": 4, "postgres": 1}
		scheduled.Residents = []Resident{{Key: "cluster"}}
		scheduled.SharedLocks, scheduled.ExclusiveLocks = []string{"host_activity"}, []string{"exclusive"}
		scheduled.SemanticDigest = "sha256:" + digest("another schedule")
		scheduled.Command = Command{Executable: "go", Args: []string{"test", "-json", "-p=4", "-run", "^(?:TestA)$", "./a"}, Environment: map[string]string{"GOMAXPROCS": "4"}}
		if key(scheduled) != key(base) {
			t.Fatal("a scheduling field changed a cache key")
		}
		selected := base
		selected.RowBindings = []RowBinding{{RowID: "module.probe_owner.unit.a", Runner: RunnerGo, Selectors: []string{"TestB"}}}
		selected.Command = Command{Executable: "go", Args: []string{"test", "-json", "-p=1", "-run", "^(?:TestB)$", "./a"}, Environment: map[string]string{"GOMAXPROCS": "1"}}
		if key(selected) == key(base) {
			t.Fatal("another test selection kept its cache key")
		}
	})

	t.Run("incomplete dependency knowledge selects the broad closure", func(t *testing.T) {
		write("b/b.go", "package b\n\nimport _ \"example.com/m/missing\"\n")
		defer write("b/b.go", "package b\n\nconst B = 1\n")
		facts, inputs, err := facts(goUnit)
		if err != nil {
			t.Fatal(err)
		}
		if *facts[0].DependencyStrategy != strategyBroadFallback || !slices.Contains(paths(snapshot(), inputs[*facts[0].DependencyDigest]), "c/c.go") {
			t.Fatalf("fact = %+v", facts[0])
		}
	})

	t.Run("a service-backed unit holds the client packages of the services it uses and its migration template", func(t *testing.T) {
		in.MigrationDigest = "sha256:" + digest("migrations-1")
		services := func(ids ...string) ([]CacheFact, map[string][]int) {
			t.Helper()
			in.Catalog.Rows[0].ServiceDependencies = ids
			facts, inputs, err := facts(goUnit)
			if err != nil || !facts[0].Eligible {
				t.Fatalf("services %v: fact = %+v, %v", ids, facts, err)
			}
			return facts, inputs
		}
		defer func() { in.Catalog.Rows[0].ServiceDependencies = nil }()
		postgres, inputs := services("postgres")
		got := paths(snapshot(), inputs[*postgres[0].DependencyDigest])
		for _, member := range []string{"svc/pg/pg.go", "svc/lease/lease.go"} {
			if !slices.Contains(got, member) {
				t.Errorf("closure %v lacks the service client file %s", got, member)
			}
		}
		// Not the other service's client, the client's tests or the
		// service binary: a client observes the binary through its client
		// packages (G133).
		for _, member := range []string{"svc/s3/s3.go", "svc/pg/pg_test.go", "tools/testservices/main.go"} {
			if slices.Contains(got, member) {
				t.Errorf("a PostgreSQL-only closure holds %s", member)
			}
		}
		both, _ := services("object_store", "postgres")
		// An object-store client change re-keys its clients and leaves a
		// PostgreSQL-only unit's key; a change to the service binary or a
		// shared protocol package is judged the same way.
		write("svc/s3/s3.go", "package s3\n\nimport _ \"example.com/m/svc/lease\"\n\nconst Changed = 1\n")
		if again, _ := services("postgres"); *again[0].InputDigest != *postgres[0].InputDigest {
			t.Error("an object-store change re-keyed a PostgreSQL-only unit")
		}
		if again, _ := services("object_store", "postgres"); *again[0].InputDigest == *both[0].InputDigest {
			t.Error("an object-store change kept an object-store unit's key")
		}
		write("tools/testservices/main.go", "package main\n\nconst Changed = 1\n")
		if again, _ := services("postgres"); *again[0].InputDigest != *postgres[0].InputDigest {
			t.Error("a service binary change re-keyed a client unit")
		}
		write("svc/lease/lease.go", "package lease\n\nconst Changed = 1\n")
		if again, _ := services("postgres"); *again[0].InputDigest == *postgres[0].InputDigest {
			t.Error("a lease protocol change kept a PostgreSQL unit's key")
		}
		write("svc/s3/s3.go", "package s3\n\nimport _ \"example.com/m/svc/lease\"\n")
		write("tools/testservices/main.go", "package main\n")
		write("svc/lease/lease.go", "package lease\n")
		// A service the profile names no client packages for fails planning.
		delete(in.Cache.Profiles[0].UnitInputs.Services, "object_store")
		in.Catalog.Rows[0].ServiceDependencies = []string{"object_store"}
		if _, _, err := facts(goUnit); !errors.Is(err, ErrInput) || !strings.Contains(err.Error(), "object_store") {
			t.Errorf("unregistered service: %v", err)
		}
		in.Cache.Profiles[0].UnitInputs.Services["object_store"] = []string{"svc/s3"}
		in.MigrationDigest = "sha256:" + digest("migrations-2")
		second, _ := services("postgres")
		if *second[0].InputDigest == *postgres[0].InputDigest {
			t.Fatal("a migration change kept a service-backed key")
		}
	})

	t.Run("a migration row's key holds its embedded migrations and the image its test support pins", func(t *testing.T) {
		// G114's validation: a migration row owns its scratch database, so it
		// is reused; a changed migration or a changed image must miss.
		added := map[string]string{
			"a/mig/mig.go":           "package mig\n\nimport \"embed\"\n\n//go:embed *.sql\nvar Files embed.FS\n",
			"a/mig/00001_init.sql":   "-- +goose Up\nSELECT 1;\n",
			"a/pg/pg.go":             "package pg\n\n// Image is the PostgreSQL image the tests start.\nconst Image = \"postgres@sha256:" + strings.Repeat("1", 64) + "\"\n",
			"a/mr/mr.go":             "package mr\n",
			"a/mr/mr_test.go":        "package mr\n\nimport (\n\t_ \"example.com/m/a/mig\"\n\t_ \"example.com/m/a/pg\"\n)\n",
			"configs/unrelated.json": "{}\n",
		}
		for relative, content := range added {
			write(relative, content)
		}
		savedRows, savedIndex := in.Catalog.Rows, in.rowIndex
		row := Row{RowID: "module.probe_owner.integration.migrate", OwnerID: "module.probe_owner", Runner: RunnerGo,
			Selector: Selector{Package: "./a/mr", Tests: []string{"TestMigrate"}}, ServiceDependencies: []string{"postgres"}}
		in.Catalog.Rows = append(slices.Clone(savedRows), row)
		in.rowIndex = map[string]int{row.RowID: len(in.Catalog.Rows) - 1}
		for id, index := range savedIndex {
			in.rowIndex[id] = index
		}
		t.Cleanup(func() {
			in.Catalog.Rows, in.rowIndex = savedRows, savedIndex
			for _, directory := range []string{"a/mig", "a/pg", "a/mr"} {
				if err := os.RemoveAll(filepath.Join(root, directory)); err != nil {
					t.Error(err)
				}
			}
			if err := os.Remove(filepath.Join(root, "configs/unrelated.json")); err != nil {
				t.Error(err)
			}
		})
		migrate := &Unit{ID: "go:migrate", CachePolicy: "content_addressed", RowBindings: []RowBinding{{RowID: row.RowID, Runner: RunnerGo}},
			EvidenceOutputs: []string{"rows/" + row.RowID + ".json", "unit-results/go-migrate.json"}, SemanticDigest: "sha256:" + digest("go:migrate")}
		key := func() string {
			t.Helper()
			computed, _, err := facts(migrate)
			if err != nil || !computed[0].Eligible || *computed[0].DependencyStrategy != strategyGoPackages {
				t.Fatalf("migration row fact = %+v, %v", computed, err)
			}
			return *computed[0].InputDigest
		}
		first := key()
		write("a/mig/00001_init.sql", "-- +goose Up\nSELECT 2;\n")
		migration := key()
		write("a/pg/pg.go", "package pg\n\n// Image is the PostgreSQL image the tests start.\nconst Image = \"postgres@sha256:"+strings.Repeat("2", 64)+"\"\n")
		image := key()
		write("configs/unrelated.json", "{\"changed\":true}\n")
		unrelated := key()
		if migration == first || image == migration || unrelated != image {
			t.Fatalf("migration %t, image %t, unrelated kept %t", migration != first, image != migration, unrelated == image)
		}
	})

	t.Run("a computed runner import outside the declared externals selects the broad closure", func(t *testing.T) {
		row := "web.probe.unit.lib"
		vitestUnit := &Unit{ID: "vitest:" + row, CachePolicy: "content_addressed", RowBindings: []RowBinding{{RowID: row, Runner: RunnerVitest}},
			EvidenceOutputs: []string{"rows/" + row + ".json"}, SemanticDigest: "sha256:" + digest(row)}
		write("tools/runner/lib/a.mjs", "export const a = await import(name);\n")
		defer write("tools/runner/lib/a.mjs", "export const a = 1;\n")
		computed, _, err := facts(vitestUnit, goUnit)
		if err != nil || *computed[1].DependencyStrategy != strategyBroadFallback || *computed[0].DependencyStrategy != strategyGoPackages {
			t.Fatalf("facts = %+v, %v", computed, err)
		}
		frontend.UnitInputs.RunnerExternalImports = []string{"tools/runner/lib/a.mjs"}
		in.Cache.Profiles[1] = frontend
		defer func() { frontend.UnitInputs.RunnerExternalImports = nil; in.Cache.Profiles[1] = frontend }()
		declared, _, err := facts(vitestUnit)
		if err != nil || *declared[0].DependencyStrategy != strategyWorkspaces {
			t.Fatalf("declared external: %+v, %v", declared, err)
		}
	})

	t.Run("a reads directive joins the closure of every unit that compiles the file", func(t *testing.T) {
		created := []string{"b/reads.go", "b/b_test.go", "a/reads_test.go", "configs3/declared.json", "tools/test_families/module.probe.json", "contracts/verification/owners/module.probe.json"}
		defer func() {
			for _, name := range created {
				_ = os.Remove(filepath.Join(root, name))
			}
		}()
		write("configs3/declared.json", "{}\n")
		// A helper package declares a file and a directory. Its own test
		// declares another file, which an importer never compiles. The
		// selected package's test declares a Node module, which brings its
		// module closure. A comment that only resembles a directive is none.
		write("b/reads.go", "package b\n\n//cartulary:reads configs3/declared.json fixtures/other\nconst declared = true\n\n// cartulary:reads tools/other.json\nconst note = \"//cartulary:reads tools/other.json\"\n")
		write("b/b_test.go", "package b\n\n//cartulary:reads tools/other.json\n")
		write("a/reads_test.go", "package a\n\n\t//cartulary:reads tools/runner/cli.mjs\nvar _ = 0\n")
		declared, inputs, err := facts(goUnit)
		if err != nil || *declared[0].DependencyStrategy != strategyGoPackages {
			t.Fatalf("fact = %+v, %v", declared, err)
		}
		got := paths(snapshot(), inputs[*declared[0].DependencyDigest])
		for _, member := range []string{"configs3/declared.json", "fixtures/other/input.json", "tools/runner/cli.mjs", "tools/runner/lib/a.mjs", "tools/runner/gen/one.cjs"} {
			if !slices.Contains(got, member) {
				t.Errorf("closure lacks the declared input %s", member)
			}
		}
		if slices.Contains(got, "tools/other.json") {
			t.Error("a directive in an imported package's test, in a string or after a space joined the closure")
		}
		// A directive that names nothing in the snapshot fails planning and
		// names the file: it is an authoring error, not missing knowledge.
		for _, read := range []string{"configs3/absent.json", "../outside", "/etc/hostname", "configs3/"} {
			write("b/reads.go", "package b\n\n//cartulary:reads "+read+"\n")
			if _, _, err := facts(goUnit); !errors.Is(err, ErrInput) || !strings.Contains(err.Error(), "b/reads.go") || !strings.Contains(err.Error(), read) {
				t.Errorf("directive %q: %v", read, err)
			}
		}
		// Only harness code reads the test catalog (TH-HARNESS-REQ-807): a
		// directive elsewhere that names a catalog file, or a path inside the
		// catalog, fails planning though the file exists.
		write("tools/test_families/module.probe.json", "{}\n")
		write("contracts/verification/owners/module.probe.json", "{}\n")
		for _, read := range []string{"tools/test_families", "tools/test_families/module.probe.json", "contracts/verification/owners/"} {
			write("b/reads.go", "package b\n\n//cartulary:reads "+read+"\n")
			if _, _, err := facts(goUnit); !errors.Is(err, ErrInput) || !strings.Contains(err.Error(), "b/reads.go") || !strings.Contains(err.Error(), "names the test catalog") {
				t.Errorf("catalog directive %q: %v", read, err)
			}
		}
		for file, want := range map[string]bool{
			"internal/modules/a/a_test.go":                true,
			"apps/web/src/a.test.ts":                      true,
			"internal/testutil/harnessplan/plan_test.go":  false,
			"tools/harness/test-catalog/test-catalog.mjs": false,
		} {
			if got := namesCatalog(file, "tools/test_families/module.probe.json"); got != want {
				t.Errorf("namesCatalog(%s) = %t, want %t", file, got, want)
			}
		}
		if namesCatalog("internal/modules/a/a_test.go", "tools/test_families_extra.json") || namesCatalog("internal/modules/a/a_test.go", "contracts/verification/release-qualification.v2.json") {
			t.Error("a path beside the catalog is not the catalog")
		}
	})

	t.Run("every closure member has one origin, and the origins add up to the closure", func(t *testing.T) {
		context := CacheContext{ToolchainDigest: "sha256:" + digest("toolchain"), Platform: "linux/amd64", Go: processGoTool(t)}
		vitestUnit := &Unit{ID: "vitest:web", CachePolicy: "content_addressed", RowBindings: []RowBinding{{RowID: "web.probe.unit.web", Runner: RunnerVitest}},
			EvidenceOutputs: []string{"rows/web.probe.unit.web.json"}, SemanticDigest: "sha256:" + digest("vitest:web")}
		graph := &Graph{Units: map[string]*Unit{goUnit.ID: goUnit, buildUnit.ID: buildUnit, vitestUnit.ID: vitestUnit}}
		source := snapshot()
		computed, found, err := cacheFacts(root, in, graph, source, context, false)
		if err != nil {
			t.Fatal(err)
		}
		origins := map[string]map[string]Origin{}
		for _, fact := range computed {
			closure, recorded := found.inputs[*fact.DependencyDigest], found.origins[*fact.DependencyDigest]
			positions := recorded.Of(len(closure))
			if positions == nil {
				t.Fatalf("%s: the origins do not partition the closure: %+v over %d members", fact.UnitID, recorded.Runs, len(closure))
			}
			total := 0
			for _, run := range recorded.Runs {
				total += run[1]
			}
			if total != len(closure) || slices.ContainsFunc(recorded.Origins, func(origin Origin) bool { return !validOrigin(origin) }) {
				t.Fatalf("%s: origin totals %d over %d members: %+v", fact.UnitID, total, len(closure), recorded.Origins)
			}
			origins[fact.UnitID] = map[string]Origin{}
			for member, index := range closure {
				origins[fact.UnitID][source[index].Path] = recorded.Origins[positions[member]]
			}
		}
		for file, want := range map[string]Origin{
			"a/a.go":                   {Kind: OriginSelectedPackage, Path: "a"},
			"a/testdata/input.txt":     {Kind: OriginSelectedPackage, Path: "a"},
			"b/b.go":                   {Kind: OriginImportedPackage, Path: "b"},
			"go.mod":                   {Kind: OriginModuleFiles, Path: "."},
			"r/r.go":                   {Kind: OriginRunner, Path: "r"},
			"fixtures/case/input.json": {Kind: OriginFixtureRoot, Path: "fixtures/case"},
			// A directive's path, and what a declared module imports.
			"configs2/read.json":     {Kind: OriginReadsDirective, Path: "configs2/read.json", File: "b/launch.go"},
			"tools/launch/entry.mjs": {Kind: OriginReadsDirective, Path: "tools/launch/entry.mjs", File: "b/launch.go"},
			"tools/launch/dep.mjs":   {Kind: OriginReadsDirective, Path: "tools/launch/entry.mjs", File: "b/launch.go"},
		} {
			if got := origins[goUnit.ID][file]; got != want {
				t.Errorf("origin of %s = %+v, want %+v", file, got, want)
			}
		}
		if got := origins[buildUnit.ID]["b/b.go"]; got != (Origin{Kind: OriginRegisteredRoot, Path: "b"}) {
			t.Errorf("origin of a registered root's file = %+v", got)
		}
		for file, want := range map[string]Origin{
			"apps/web/src/a.test.ts": {Kind: OriginWorkspace, Path: "apps/web"},
			"pnpm-workspace.yaml":    {Kind: OriginPackageManager, Path: "pnpm-workspace.yaml"},
			"tools/runner/lib/a.mjs": {Kind: OriginRunner, Path: "tools/runner/cli.mjs"},
		} {
			if got := origins[vitestUnit.ID][file]; got != want {
				t.Errorf("origin of %s = %+v, want %+v", file, got, want)
			}
		}
	})

	t.Run("leaving a directive path out says what it adds", func(t *testing.T) {
		// One path a selected package already holds, and one in code no unit
		// compiles.
		write("a/held_test.go", "package a\n\n//cartulary:reads a/testdata/input.txt\n")
		write("c/c.go", "package c\n\n//cartulary:reads configs/app.json\n")
		defer write("c/c.go", files["c/c.go"])
		defer os.Remove(filepath.Join(root, "a/held_test.go"))
		context := CacheContext{ToolchainDigest: "sha256:" + digest("toolchain"), Platform: "linux/amd64", Go: processGoTool(t)}
		source := snapshot()
		graph := &Graph{Units: map[string]*Unit{goUnit.ID: goUnit, buildUnit.ID: buildUnit}}
		// The same row in a unit whose result is never reused: it runs
		// outside the boundary, and no key holds what it follows.
		uncached := &Unit{ID: "go:uncached", CachePolicy: "none", RowBindings: goUnit.RowBindings, EvidenceOutputs: goUnit.EvidenceOutputs}
		audited := &Graph{Units: map[string]*Unit{goUnit.ID: goUnit, buildUnit.ID: buildUnit, uncached.ID: uncached}}
		plan := &Plan{Graph: audited, SourceInputs: source, planning: &planningState{root: root, in: in, context: context}}
		effects, err := plan.ReadsEffects()
		if err != nil {
			t.Fatal(err)
		}
		got := map[Directive]DirectiveEffect{}
		for _, effect := range effects {
			got[effect.Directive] = effect
		}
		// The module the directive names brings the module it imports, so
		// leaving it out removes both.
		module := got[Directive{File: "b/launch.go", Path: "tools/launch/entry.mjs"}]
		if module.Finding != FindingCandidate || module.Units != 1 || module.Added != 2 || module.Files != 1 || !slices.Equal(module.RowIDs, []string{"module.probe_owner.unit.a"}) || module.Rows != 1 || module.Unconfined != 1 {
			t.Errorf("a declared module = %+v", module)
		}
		if file := got[Directive{File: "b/launch.go", Path: "configs2/read.json"}]; file.Finding != FindingCandidate || file.Units != 1 || file.Added != 1 {
			t.Errorf("a declared file = %+v", file)
		}
		if held := got[Directive{File: "a/held_test.go", Path: "a/testdata/input.txt"}]; held.Finding != FindingRedundant || held.Units != 0 || held.Added != 0 || held.Files != 1 || held.Unconfined != 0 {
			t.Errorf("a path the closure already holds = %+v", held)
		}
		if stray := got[Directive{File: "c/c.go", Path: "configs/app.json"}]; stray.Finding != FindingUnobeyed || stray.Units != 0 {
			t.Errorf("a directive no unit follows = %+v", stray)
		}
		// A plan that leaves the path out is what an audit run confines its
		// units to: the closure without the files the path alone brought.
		suppressed := context
		suppressed.Suppressed = []Directive{{File: "b/launch.go", Path: "tools/launch/entry.mjs"}}
		full, _, err := CacheFacts(root, in, graph, source, context, false)
		if err != nil {
			t.Fatal(err)
		}
		narrowed, inputs, err := CacheFacts(root, in, graph, source, suppressed, false)
		if err != nil {
			t.Fatal(err)
		}
		held := paths(source, inputs[*narrowed[0].DependencyDigest])
		if *narrowed[0].DependencyDigest == *full[0].DependencyDigest || slices.Contains(held, "tools/launch/entry.mjs") || slices.Contains(held, "tools/launch/dep.mjs") || !slices.Contains(held, "configs2/read.json") {
			t.Fatalf("the narrowed closure = %v", held)
		}
		if *narrowed[1].DependencyDigest != *full[1].DependencyDigest {
			t.Fatal("leaving a directive out changed a closure that does not follow it")
		}
		// A plan that was not prepared in this process cannot be audited.
		if _, err := (&Plan{Graph: graph, SourceInputs: source}).ReadsEffects(); !errors.Is(err, ErrPlan) {
			t.Fatalf("a foreign plan: %v", err)
		}
	})

	t.Run("answers of the Go command are kept while the files they came from are unchanged", func(t *testing.T) {
		kept := func(tool gopackages.Tool) ([]CacheFact, map[string][]int) {
			t.Helper()
			result, inputs, err := CacheFacts(root, in, &Graph{Units: map[string]*Unit{goUnit.ID: goUnit}}, snapshot(),
				CacheContext{ToolchainDigest: "sha256:" + digest("toolchain"), Platform: "linux/amd64", Go: tool}, true)
			if err != nil {
				t.Fatal(err)
			}
			return result, inputs
		}
		// The same tool, refused its first command: a plan it serves started
		// none.
		working := processGoTool(t)
		absent := working
		absent.Ready = func() error { return errors.New("no Go command may start") }
		first, _ := kept(working)
		if *first[0].DependencyStrategy != strategyGoPackages {
			t.Fatalf("fact = %+v", first[0])
		}
		// With every answer kept, no Go command is started.
		if again, _ := kept(absent); *again[0].InputDigest != *first[0].InputDigest {
			t.Fatalf("a kept answer changed the key or was not used: %+v", again[0])
		}
		// A data file in a package that embeds nothing changes no answer.
		write("b/data/unread.txt", "changed\n")
		defer write("b/data/unread.txt", files["b/data/unread.txt"])
		if again, _ := kept(absent); *again[0].DependencyStrategy != strategyGoPackages {
			t.Fatal("an unrelated file discarded a kept answer")
		}
		// A changed Go file discards its package's answer: without a Go
		// command the closure is unknown, and with one it follows the file.
		write("b/b.go", "package b\n\nimport _ \"example.com/m/c\"\n\nconst B = 1\n")
		defer write("b/b.go", files["b/b.go"])
		if stale, _ := kept(absent); *stale[0].DependencyStrategy != strategyBroadFallback {
			t.Fatal("a kept answer was used for changed files")
		}
		followed, inputs := kept(working)
		if got := paths(snapshot(), inputs[*followed[0].DependencyDigest]); *followed[0].DependencyStrategy != strategyGoPackages || !slices.Contains(got, "c/c.go") {
			t.Fatalf("the new import was not followed: %v", got)
		}
		if again, _ := kept(absent); *again[0].InputDigest != *followed[0].InputDigest {
			t.Fatal("the followed answer was not kept")
		}
		// A tool with another build environment has its own answers.
		other := absent
		other.Environment = append(slices.Clone(absent.Environment), "GOFLAGS=-tags=another")
		if foreign, _ := kept(other); *foreign[0].DependencyStrategy != strategyBroadFallback {
			t.Fatal("an answer made in another build environment was used")
		}
	})

	t.Run("a computed import that names a module by its repository path resolves to it", func(t *testing.T) {
		row := "web.probe.unit.lib"
		vitestUnit := &Unit{ID: "vitest:" + row, CachePolicy: "content_addressed", RowBindings: []RowBinding{{RowID: row, Runner: RunnerVitest}},
			EvidenceOutputs: []string{"rows/" + row + ".json"}, SemanticDigest: "sha256:" + digest(row)}
		defer write("tools/runner/late.mjs", files["tools/runner/late.mjs"])
		for name, test := range map[string]struct {
			module string
			named  bool
		}{
			"the repository path in a located root": {"const m = await import(\n  pathToFileURL(path.join(root, \"tools/runner/unused.mjs\")).href,\n);\n", true},
			"a path outside the snapshot":           {"const m = await import(pathToFileURL(path.join(root, \"tools/runner/absent.mjs\")).href);\n", false},
			"two literals":                          {"const m = await import(path.join(pick ? \"tools/runner/unused.mjs\" : \"tools/runner/b.mjs\"));\n", false},
			"a literal that is not a module's path": {"const m = await import(resolve(\"some-package/entry\"));\n", false},
			"an argument that never closes":         {"const m = await import(pathToFileURL(\"tools/runner/unused.mjs\"\n", false},
		} {
			write("tools/runner/late.mjs", test.module)
			got, inputs, err := facts(vitestUnit)
			if err != nil {
				t.Fatal(name, err)
			}
			if !test.named {
				if *got[0].DependencyStrategy != strategyBroadFallback {
					t.Fatalf("%s: fact = %+v", name, got[0])
				}
				continue
			}
			if *got[0].DependencyStrategy != strategyWorkspaces || !slices.Contains(paths(snapshot(), inputs[*got[0].DependencyDigest]), "tools/runner/unused.mjs") {
				t.Fatalf("%s: fact = %+v", name, got[0])
			}
		}
	})

	t.Run("a module imported by its compiled name resolves to its TypeScript source", func(t *testing.T) {
		row := "web.probe.unit.lib"
		vitestUnit := &Unit{ID: "vitest:" + row, CachePolicy: "content_addressed", RowBindings: []RowBinding{{RowID: row, Runner: RunnerVitest}},
			EvidenceOutputs: []string{"rows/" + row + ".json"}, SemanticDigest: "sha256:" + digest(row)}
		write("tools/runner/late.mjs", "import { typed } from \"./typed.mjs\";\n")
		defer write("tools/runner/late.mjs", files["tools/runner/late.mjs"])
		unresolved, _, err := facts(vitestUnit)
		if err != nil || *unresolved[0].DependencyStrategy != strategyBroadFallback {
			t.Fatalf("an import with no source: %+v, %v", unresolved, err)
		}
		write("tools/runner/typed.mts", "export const typed: number = 1;\n")
		defer os.Remove(filepath.Join(root, "tools/runner/typed.mts"))
		resolved, inputs, err := facts(vitestUnit)
		if err != nil || *resolved[0].DependencyStrategy != strategyWorkspaces || !slices.Contains(paths(snapshot(), inputs[*resolved[0].DependencyDigest]), "tools/runner/typed.mts") {
			t.Fatalf("TypeScript source: %+v, %v", resolved, err)
		}
	})

	t.Run("a Go runner package change changes Go keys only", func(t *testing.T) {
		row := "web.probe.unit.lib"
		vitestUnit := &Unit{ID: "vitest:" + row, CachePolicy: "content_addressed", RowBindings: []RowBinding{{RowID: row, Runner: RunnerVitest}},
			EvidenceOutputs: []string{"rows/" + row + ".json"}, SemanticDigest: "sha256:" + digest(row)}
		before, _, err := facts(goUnit, vitestUnit)
		if err != nil {
			t.Fatal(err)
		}
		write("s/s.go", "package s\n\nconst S = 1\n")
		defer write("s/s.go", "package s\n")
		after, _, err := facts(goUnit, vitestUnit)
		if err != nil || *after[0].InputDigest == *before[0].InputDigest || *after[1].InputDigest != *before[1].InputDigest {
			t.Fatalf("before %+v after %+v: %v", before, after, err)
		}
	})

	t.Run("file scans are kept by content digest", func(t *testing.T) {
		row := "web.probe.unit.lib"
		vitestUnit := &Unit{ID: "vitest:" + row, CachePolicy: "content_addressed", RowBindings: []RowBinding{{RowID: row, Runner: RunnerVitest}},
			EvidenceOutputs: []string{"rows/" + row + ".json"}, SemanticDigest: "sha256:" + digest(row)}
		memoized := func() ([]CacheFact, map[string][]int) {
			t.Helper()
			result, inputs, err := CacheFacts(root, in, &Graph{Units: map[string]*Unit{vitestUnit.ID: vitestUnit}}, snapshot(),
				CacheContext{ToolchainDigest: "sha256:" + digest("toolchain"), Platform: "linux/amd64", Go: processGoTool(t)}, true)
			if err != nil {
				t.Fatal(err)
			}
			return result, inputs
		}
		plain, _, err := facts(vitestUnit)
		if err != nil {
			t.Fatal(err)
		}
		if first, _ := memoized(); *first[0].InputDigest != *plain[0].InputDigest {
			t.Fatal("a memoized scan changed a key")
		}
		// The memo holds the runner entry's scan; a recorded scan is used for
		// the same bytes.
		source := snapshot()
		index := slices.IndexFunc(source, func(input SourceInput) bool { return input.Path == "tools/runner/cli.mjs" })
		scans := loadSourceScans(root, true)
		if _, ok := scans.Modules[source[index].ByteDigest]; !ok {
			t.Fatal("the runner entry's scan was not kept")
		}
		scans.Modules[source[index].ByteDigest], scans.changed = moduleScan{Specifiers: []string{"./lib/a.mjs"}}, true
		scans.save(root, source)
		reused, inputs := memoized()
		if got := paths(snapshot(), inputs[*reused[0].DependencyDigest]); slices.Contains(got, "tools/runner/b.mjs") {
			t.Fatalf("the recorded scan was not used: %v", got)
		}
		// Other bytes are scanned again, and another scanner discards the memo.
		write("tools/runner/cli.mjs", files["tools/runner/cli.mjs"]+"// changed\n")
		defer write("tools/runner/cli.mjs", files["tools/runner/cli.mjs"])
		rescanned, inputs := memoized()
		if got := paths(snapshot(), inputs[*rescanned[0].DependencyDigest]); !slices.Contains(got, "tools/runner/b.mjs") {
			t.Fatalf("changed bytes reused a scan: %v", got)
		}
		scans = loadSourceScans(root, true)
		scans.Scanner, scans.changed = "another", true
		scans.save(root, snapshot())
		if len(loadSourceScans(root, true).Modules) != 0 {
			t.Fatal("a memo from another scanner was used")
		}
	})

	t.Run("the read boundary is each eligible unit's closure, and a row exception widens or lifts it", func(t *testing.T) {
		boundary := func(units ...*Unit) (ReadBoundary, []CacheFact, map[string][]int) {
			t.Helper()
			graph := &Graph{Units: map[string]*Unit{}}
			for _, unit := range units {
				graph.Units[unit.ID] = unit
			}
			computed, found, err := cacheFacts(root, in, graph, snapshot(), CacheContext{ToolchainDigest: "sha256:" + digest("toolchain"), Platform: "linux/amd64", Go: processGoTool(t)}, false)
			if err != nil {
				t.Fatal(err)
			}
			return readBoundary(in, graph, computed, found.inputs, found.unkeyed, found.generated, []string{"build"}), computed, found.inputs
		}
		// An imported package's test file is readable, because the Go
		// command reads it to load the package, and stays out of the key.
		_, unchanged, _ := boundary(goUnit)
		write("b/b_test.go", "package b\n")
		loaded, added, inputs := boundary(goUnit)
		// So is a file its build constraints exclude.
		if got := paths(snapshot(), loaded.Units[goUnit.ID].Unkeyed); !slices.Equal(got, []string{"b/b_never.go", "b/b_test.go"}) ||
			slices.Contains(paths(snapshot(), inputs[*added[0].DependencyDigest]), "b/b_test.go") || *added[0].InputDigest != *unchanged[0].InputDigest {
			t.Fatalf("unkeyed reads = %v, key kept = %t", got, *added[0].InputDigest == *unchanged[0].InputDigest)
		}
		if err := os.Remove(filepath.Join(root, "b/b_test.go")); err != nil {
			t.Fatal(err)
		}
		confined, narrow, inputs := boundary(goUnit, buildUnit)
		if !slices.Equal(confined.Roots, []string{"build"}) || len(confined.Units) != 2 || confined.Units[goUnit.ID].Git ||
			!slices.Equal(confined.Units[goUnit.ID].Sources, inputs[*narrow[0].DependencyDigest]) ||
			!slices.Equal(paths(snapshot(), confined.Units[buildUnit.ID].Sources), []string{"b/b.go", "b/b_never.go", "b/data/unread.txt", "b/launch.go", "b/sub/sub.go", "go.mod"}) {
			t.Fatalf("boundary = %+v", confined)
		}
		defer func() { in.Catalog.Rows[0].ReuseException = "" }()

		// A reason decides the key and the boundary. A whole-repository row
		// is keyed on the whole snapshot, confined to it, and may read Git's
		// metadata. A process-inspection row is keyed on the whole snapshot
		// and runs outside the boundary. A kernel-sandbox row runs outside
		// it on its narrow key.
		keys := map[string]string{}
		for reason, want := range map[string]struct{ confined, git, snapshot bool }{
			reasonKernelSandbox: {}, reasonProcessInspection: {snapshot: true}, reasonWholeRepository: {confined: true, git: true, snapshot: true},
		} {
			in.Catalog.Rows[0].ReuseException = reason
			got, facts, inputs := boundary(goUnit, buildUnit)
			reads, confined := got.Units[goUnit.ID]
			if confined != want.confined || reads.Git != want.git || got.Units[buildUnit.ID].Git {
				t.Fatalf("%s: boundary = %+v", reason, got.Units)
			}
			if confined && !slices.Equal(reads.Sources, inputs[*facts[0].DependencyDigest]) {
				t.Fatalf("%s: the unit is not confined to its closure", reason)
			}
			wantStrategy, wantFiles := strategyGoPackages, len(inputs[*narrow[0].DependencyDigest])
			if want.snapshot {
				wantStrategy, wantFiles = strategySnapshot, len(snapshot())
			}
			if !facts[0].Eligible || *facts[0].DependencyStrategy != wantStrategy || len(inputs[*facts[0].DependencyDigest]) != wantFiles {
				t.Fatalf("%s: fact = %+v with %d files", reason, facts[0], len(inputs[*facts[0].DependencyDigest]))
			}
			keys[reason] = *facts[0].InputDigest
		}
		if keys[reasonKernelSandbox] != *narrow[0].InputDigest || keys[reasonProcessInspection] == keys[reasonWholeRepository] ||
			keys[reasonProcessInspection] == *narrow[0].InputDigest || keys[reasonWholeRepository] == *narrow[0].InputDigest {
			t.Fatalf("row-exception keys = %v, narrow %s", keys, *narrow[0].InputDigest)
		}
		// Any file of the snapshot changes a whole-snapshot key, also one
		// outside the profile's registered roots.
		in.Catalog.Rows[0].ReuseException = reasonWholeRepository
		write("configs/app.json", "{\"changed\":true}\n")
		defer write("configs/app.json", files["configs/app.json"])
		_, changed, _ := boundary(goUnit, buildUnit)
		if *changed[0].InputDigest == keys[reasonWholeRepository] {
			t.Fatal("a change outside the registered roots kept a whole-snapshot key")
		}

		// The registered roots reached for different reasons are different
		// closure identities, also when one planner resolves both.
		in.Catalog.Rows[0].ReuseException = ""
		unknown := &Unit{ID: "go:unknown", CachePolicy: "content_addressed", RowBindings: []RowBinding{{RowID: "module.probe_owner.unit.absent", Runner: RunnerGo}},
			EvidenceOutputs: []string{"rows/module.probe_owner.unit.absent.json"}, SemanticDigest: "sha256:" + digest("go:unknown")}
		fallback, inputs, err := facts(unknown, buildUnit)
		if err != nil || *fallback[0].DependencyStrategy != strategyBroadFallback || *fallback[1].DependencyStrategy != strategyBroad {
			t.Fatalf("fallback facts: %+v, %v", fallback, err)
		}
		if got := paths(snapshot(), inputs[*fallback[0].DependencyDigest]); !slices.Equal(got, []string{"a/a.go", "a/a_never.go", "a/a_test.go", "a/testdata/input.txt",
			"b/b.go", "b/b_never.go", "b/data/unread.txt", "b/launch.go", "b/sub/sub.go", "c/c.go", "go.mod", "t/t.go"}) {
			t.Fatalf("fallback closure = %v", got)
		}
	})

	t.Run("a snapshot profile keys its operations on the whole snapshot and lets them ask Git", func(t *testing.T) {
		scanUnit := &Unit{ID: "operation:harness.scan", CachePolicy: "content_addressed", EvidenceOutputs: []string{"unit-results/operation-harness.scan.json"}}
		verdict := &Unit{ID: "operation:harness.build", CachePolicy: "content_addressed", EvidenceOutputs: []string{"unit-results/operation-harness.build.json"}}
		graph := &Graph{Units: map[string]*Unit{scanUnit.ID: scanUnit, verdict.ID: verdict}}
		plan := func() ([]CacheFact, ReadBoundary) {
			t.Helper()
			computed, found, err := cacheFacts(root, in, graph, snapshot(), CacheContext{ToolchainDigest: "sha256:" + digest("toolchain"), Platform: "linux/amd64", Go: processGoTool(t)}, false)
			if err != nil {
				t.Fatal(err)
			}
			return computed, readBoundary(in, graph, computed, found.inputs, found.unkeyed, found.generated, nil)
		}
		computed, reads := plan()
		build, scanned := computed[0], computed[1]
		if !scanned.Eligible || *scanned.DependencyStrategy != strategySnapshot || len(reads.Units[scanUnit.ID].Sources) != len(snapshot()) || !reads.Units[scanUnit.ID].Git {
			t.Fatalf("snapshot operation: fact %+v, reads %d files, git %t", scanned, len(reads.Units[scanUnit.ID].Sources), reads.Units[scanUnit.ID].Git)
		}
		if !build.Eligible || *build.DependencyStrategy != strategyBroad || reads.Units[verdict.ID].Git {
			t.Fatalf("broad operation: fact %+v, git %t", build, reads.Units[verdict.ID].Git)
		}
		// A file outside the broad profile's roots changes the snapshot key
		// and not the broad one; a file beneath them changes both.
		write("configs/app.json", "{\"scanned\":true}\n")
		outside, _ := plan()
		write("configs/app.json", files["configs/app.json"])
		write("b/data/unread.txt", "scanned\n")
		beneath, _ := plan()
		write("b/data/unread.txt", files["b/data/unread.txt"])
		if *outside[0].InputDigest != *build.InputDigest || *outside[1].InputDigest == *scanned.InputDigest ||
			*beneath[0].InputDigest == *build.InputDigest || *beneath[1].InputDigest == *scanned.InputDigest {
			t.Fatal("a whole-snapshot or broad key ignored a change it holds, or held one it does not")
		}
	})

	t.Run("a key holds Git's index for a whole-snapshot unit and what a command takes from its environment", func(t *testing.T) {
		scanUnit := &Unit{ID: "operation:harness.scan", CachePolicy: "content_addressed", EvidenceOutputs: []string{"unit-results/operation-harness.scan.json"},
			Command: Command{Executable: "node", Environment: map[string]string{"PLANNED": "unit"}}}
		verdict := &Unit{ID: "operation:harness.build", CachePolicy: "content_addressed", EvidenceOutputs: []string{"unit-results/operation-harness.build.json"}, Command: Command{Executable: "node"}}
		graph := &Graph{Units: map[string]*Unit{scanUnit.ID: scanUnit, verdict.ID: verdict, goUnit.ID: goUnit}}
		saved := in.Owner.Operations
		in.Owner.Operations = map[string]Operation{"harness.scan": {Execution: []byte(`{"command":["$(TOOL_BIN)","$(TOOL_FLAGS)"],"env":{"PLANNED":"$(PLANNED)"}}`)}}
		t.Cleanup(func() { in.Owner.Operations = saved })
		base := map[string]string{"TOOL_BIN": "/pinned/tool", "TOOL_FLAGS": "--strict", "NODE_BIN": "/pinned/node", "PLANNED": "environment", "UNBOUND": "x"}
		type keys struct{ scan, build, goRows string }
		plan := func(index string, change func(map[string]string)) keys {
			t.Helper()
			environment := map[string]string{}
			for name, value := range base {
				environment[name] = value
			}
			if change != nil {
				change(environment)
			}
			computed, _, err := cacheFacts(root, in, graph, snapshot(), CacheContext{ToolchainDigest: "sha256:" + digest("toolchain"), Platform: "linux/amd64", Go: processGoTool(t),
				GitIndex: index, Environment: environment}, false)
			if err != nil {
				t.Fatal(err)
			}
			byUnit := map[string]string{}
			for _, fact := range computed {
				if !fact.Eligible {
					t.Fatalf("%s is not eligible: %+v", fact.UnitID, fact)
				}
				byUnit[fact.UnitID] = *fact.InputDigest
			}
			return keys{scan: byUnit[scanUnit.ID], build: byUnit[verdict.ID], goRows: byUnit[goUnit.ID]}
		}
		first := plan("sha256:"+digest("index"), nil)
		// Git's index: only the whole-snapshot key holds it (G122).
		if staged := plan("sha256:"+digest("staged"), nil); staged.scan == first.scan || staged.build != first.build || staged.goRows != first.goRows {
			t.Fatalf("the index changed %+v from %+v", staged, first)
		}
		// A tool path or flags the operation's command names change its key
		// alone (G123).
		for _, name := range []string{"TOOL_BIN", "TOOL_FLAGS"} {
			if changed := plan("sha256:"+digest("index"), func(e map[string]string) { e[name] = "other" }); changed.scan == first.scan || changed.build != first.build || changed.goRows != first.goRows {
				t.Fatalf("%s changed %+v from %+v", name, changed, first)
			}
		}
		// The Node runtime changes every unit Node runs, and no Go unit.
		if node := plan("sha256:"+digest("index"), func(e map[string]string) { e["NODE_BIN"] = "/other/node" }); node.scan == first.scan || node.build == first.build || node.goRows != first.goRows {
			t.Fatalf("NODE_BIN changed %+v from %+v", node, first)
		}
		// A name no command takes, and a bound name the unit's own planned
		// environment sets, change nothing.
		if same := plan("sha256:"+digest("index"), func(e map[string]string) { e["UNBOUND"], e["PLANNED"] = "y", "other" }); same != first {
			t.Fatalf("an unread value changed %+v from %+v", same, first)
		}
	})

	t.Run("eligibility follows the named profile, and a profile the unit cannot honor fails planning", func(t *testing.T) {
		policyNone := &Unit{ID: "operation:harness.none", CachePolicy: "none"}
		if facts, _, err := facts(policyNone); err != nil || facts[0].Eligible || *facts[0].Reason != "policy_none" || facts[0].InputDigest != nil {
			t.Errorf("policy none: %+v, %v", facts, err)
		}
		// A verdict is a reusable output (G114): an operation that names a
		// profile and declares nothing else replays it. No silent refusal
		// (G113): one that publishes something fresh is an authoring error.
		verdict := &Unit{ID: "operation:harness.build", CachePolicy: "content_addressed", EvidenceOutputs: []string{"unit-results/x.json"}}
		if facts, _, err := facts(verdict); err != nil || !facts[0].Eligible || *facts[0].DependencyStrategy != strategyBroad {
			t.Errorf("verdict-only operation: %+v, %v", facts, err)
		}
		freshOutputs := &Unit{ID: "operation:harness.build", CachePolicy: "content_addressed", ArtifactOutputs: artifact, EvidenceOutputs: []string{"report/summary.json"}}
		if _, _, err := facts(freshOutputs); !errors.Is(err, ErrInput) {
			t.Errorf("a fresh output: %v, want a planning error", err)
		}
		built, inputs, err := facts(buildUnit)
		if err != nil || !built[0].Eligible || *built[0].DependencyStrategy != strategyBroad ||
			!slices.Equal(paths(snapshot(), inputs[*built[0].DependencyDigest]), []string{"b/b.go", "b/b_never.go", "b/data/unread.txt", "b/launch.go", "b/sub/sub.go", "go.mod"}) {
			t.Fatalf("broad operation fact = %+v, %v", built, err)
		}
		if _, _, err := facts(&Unit{ID: "operation:harness.unbound", CachePolicy: "content_addressed", ArtifactOutputs: artifact}); !errors.Is(err, ErrInput) {
			t.Fatalf("a cacheable unit without a profile: %v", err)
		}
	})
}

func TestRowCachePolicy(t *testing.T) {
	for _, tc := range []struct {
		name string
		row  Row
		want string
	}{
		{"a fixture-free Go row", Row{Runner: RunnerGo, EvidenceClass: "unit", FixtureCapability: "none"}, "content_addressed"},
		{"a Vitest row", Row{Runner: RunnerVitest, EvidenceClass: "unit", FixtureCapability: "none"}, "content_addressed"},
		{"a Go row on its own generation", Row{Runner: RunnerGo, EvidenceClass: "integration", FixtureCapability: "postgres_dedicated", ServiceDependencies: []string{"object_store", "postgres"}}, "content_addressed"},
		{"a Go row in a shared-generation transaction", Row{Runner: RunnerGo, EvidenceClass: "integration", FixtureCapability: "postgres_transaction", ServiceDependencies: []string{"postgres"}}, "content_addressed"},
		{"a Go row on its own object-store namespace", Row{Runner: RunnerGo, EvidenceClass: "integration", FixtureCapability: "object_store_namespace", ServiceDependencies: []string{"object_store"}}, "content_addressed"},
		{"a migration row on its own scratch database", Row{Runner: RunnerGo, EvidenceClass: "integration", FixtureCapability: "postgres_migration", ServiceDependencies: []string{"postgres"}}, "content_addressed"},
		{"a process-exclusive row", Row{Runner: RunnerGo, EvidenceClass: "integration", FixtureCapability: "postgres_dedicated", ServiceDependencies: []string{"postgres"}, ProcessIsolation: "exclusive"}, "content_addressed"},
		{"a managed-process row", Row{Runner: RunnerGo, EvidenceClass: "integration", FixtureCapability: "managed_process", ServiceDependencies: []string{"postgres"}}, "none"},
		{"a host-state row", Row{Runner: RunnerGo, EvidenceClass: "unit", FixtureCapability: "none", ReuseException: reasonHostState}, "none"},
		{"a security row", Row{Runner: RunnerGo, EvidenceClass: "security", FixtureCapability: "postgres_dedicated", ServiceDependencies: []string{"postgres"}}, "none"},
		{"a measurement row", Row{Runner: RunnerGo, EvidenceClass: "measurement", FixtureCapability: "none"}, "none"},
		{"a Playwright row on its group's stack", Row{Runner: RunnerPlaywright, EvidenceClass: "browser", FixtureCapability: "browser_stack"}, "content_addressed"},
		{"a Playwright row with a performance fixture", Row{Runner: RunnerPlaywright, EvidenceClass: "browser", FixtureCapability: "browser_stack", FixtureProfileID: "evidence_heavy_v3"}, "none"},
		{"a visual Playwright row", Row{Runner: RunnerPlaywright, EvidenceClass: "visual", FixtureCapability: "browser_stack"}, "none"},
		{"a Playwright row on the host's state", Row{Runner: RunnerPlaywright, EvidenceClass: "browser", FixtureCapability: "browser_stack", ReuseException: reasonHostState}, "none"},
		{"a service-backed Vitest row", Row{Runner: RunnerVitest, EvidenceClass: "integration", FixtureCapability: "postgres_dedicated", ServiceDependencies: []string{"postgres"}}, "none"},
	} {
		if got := rowCachePolicy(tc.row); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
}
