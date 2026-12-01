package harnessplan

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessrows"
)

// TestCacheItems covers records per item (G115): a Go row and a Vitest file
// are each keyed apart from the unit that packs them.
func TestCacheItems(t *testing.T) {
	root := t.TempDir()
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
	for relative, content := range map[string]string{
		"go.mod":                   "module example.com/m\n\ngo 1.27\n",
		"a/a.go":                   "package a\n",
		"a/a_test.go":              "package a\n",
		"fixtures/one/input.json":  "{}\n",
		"r/r.go":                   "package r\n",
		"package.json":             `{"name":"m"}`,
		"pnpm-lock.yaml":           "lockfileVersion: '9.0'\n",
		"pnpm-workspace.yaml":      "packages:\n  - apps/web\n",
		"apps/web/package.json":    `{"name":"@m/web"}`,
		"apps/web/vite.config.ts":  "export default {}\n",
		"apps/web/src/one.test.ts": "import { one } from \"./one\";\ntest('one', () => one);\n",
		"apps/web/src/one.ts":      "export const one = 1;\n",
		"apps/web/src/two.test.ts": "import { two } from \"./two\";\ntest('two', () => two);\n",
		"apps/web/src/two.ts":      "export const two = 2;\n",
		"apps/web/src/__snapshots__/one.test.ts.snap": "// snapshot\n",
		"apps/web/e2e/flow.spec.ts":                   "export {};\n",
		"tools/runner/cli.mjs":                        "export {};\n",
	} {
		write(relative, content)
	}
	snapshot := func() []SourceInput {
		t.Helper()
		var inputs []SourceInput
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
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
	goRows := CacheProfile{ProfileID: "go_rows", DependencyStrategy: "unit_aware", RunnerTypes: []string{RunnerGo},
		UnitInputs: &UnitInputs{RunnerPackages: []string{"r"}}}
	vitestRows := CacheProfile{ProfileID: "vitest_rows", DependencyStrategy: "unit_aware", RunnerTypes: []string{RunnerVitest},
		UnitInputs: &UnitInputs{RunnerEntries: []string{"tools/runner/cli.mjs"}}}
	in := &Inputs{
		Cache: CacheRegistry{Profiles: []CacheProfile{goRows, vitestRows}},
		Catalog: Catalog{Rows: []Row{
			{RowID: "module.items.unit.one", OwnerID: "module.items", Runner: RunnerGo, Selector: Selector{Package: "./a", Tests: []string{"TestOne"}}, FixtureInputRoots: []string{"fixtures/one"}},
			{RowID: "module.items.unit.two", OwnerID: "module.items", Runner: RunnerGo, Selector: Selector{Package: "./a", Tests: []string{"TestTwo"}}},
			{RowID: "web.items.unit.one", OwnerID: "web.items", Runner: RunnerVitest, Selector: Selector{File: "apps/web/src/one.test.ts", ProjectID: "node-unit", Titles: []string{"one"}}},
			{RowID: "web.items.unit.two", OwnerID: "web.items", Runner: RunnerVitest, Selector: Selector{File: "apps/web/src/two.test.ts", ProjectID: "node-unit", Titles: []string{"two"}}},
		}},
		rowIndex: map[string]int{"module.items.unit.one": 0, "module.items.unit.two": 1, "web.items.unit.one": 2, "web.items.unit.two": 3},
	}
	goUnit := func(id string, rows ...string) *Unit {
		var tests []string
		unit := &Unit{ID: id, OwnerID: "module.items", CachePolicy: "content_addressed", EvidenceOutputs: []string{"unit-results/" + id + ".json"}}
		for _, row := range rows {
			selectors := in.row(row).Selector.Tests
			tests = append(tests, selectors...)
			unit.RowBindings = append(unit.RowBindings, RowBinding{RowID: row, Runner: RunnerGo, Selectors: selectors})
			unit.EvidenceOutputs = append(unit.EvidenceOutputs, "rows/"+row+".json")
		}
		// The cluster a unit's rows share and its CPU budget name the packing.
		unit.Command = Command{Executable: "go", Args: []string{"test", "-json", "-count=1", "-p=2", "-run", harnessrows.RunPattern(tests), "./a"},
			Environment: map[string]string{clusterKeyEnvironment: "postgres:unit:" + id, "GOMAXPROCS": "2"}}
		return unit
	}
	vitestUnit := &Unit{ID: "vitest:web", OwnerID: "web.items", CachePolicy: "content_addressed", Command: Command{Executable: "node", Args: []string{"tools/runner/cli.mjs"}},
		EvidenceOutputs: []string{"rows/web.items.unit.one.json", "rows/web.items.unit.two.json", "unit-results/vitest-web.json"},
		RowBindings: []RowBinding{
			{RowID: "web.items.unit.one", Runner: RunnerVitest, Selectors: []string{"one"}, ProjectID: "node-unit", File: "apps/web/src/one.test.ts"},
			{RowID: "web.items.unit.two", Runner: RunnerVitest, Selectors: []string{"two"}, ProjectID: "node-unit", File: "apps/web/src/two.test.ts"},
		}}
	plan := func(units ...*Unit) ([]CacheFact, closures, ReadBoundary) {
		t.Helper()
		graph := &Graph{Units: map[string]*Unit{}}
		for _, unit := range units {
			graph.Units[unit.ID] = unit
		}
		facts, found, err := cacheFacts(root, in, graph, snapshot(), CacheContext{ToolchainDigest: "sha256:" + digest("toolchain"), Platform: "linux/amd64", Go: processGoTool(t)}, false)
		if err != nil {
			t.Fatal(err)
		}
		return facts, found, readBoundary(in, graph, facts, found.inputs, found.unkeyed, found.generated, nil)
	}
	item := func(fact CacheFact, id string) CacheItem {
		t.Helper()
		index := slices.IndexFunc(fact.Items, func(item CacheItem) bool { return item.ItemID == id })
		if index < 0 {
			t.Fatalf("%s has no item %s: %+v", fact.UnitID, id, fact.Items)
		}
		return fact.Items[index]
	}
	paths := func(found closures, digest string) []string {
		var result []string
		for _, index := range found.inputs[digest] {
			result = append(result, snapshot()[index].Path)
		}
		return result
	}

	t.Run("a Go row's key does not depend on the rows packed beside it", func(t *testing.T) {
		packed, found, _ := plan(goUnit("go:packed", "module.items.unit.one", "module.items.unit.two"))
		alone, _, _ := plan(goUnit("go:alone", "module.items.unit.two"))
		if len(packed[0].Items) != 2 || item(packed[0], "module.items.unit.two").InputDigest != item(alone[0], "module.items.unit.two").InputDigest {
			t.Fatalf("packed %+v\nalone %+v", packed[0].Items, alone[0].Items)
		}
		if one := item(packed[0], "module.items.unit.one"); one.InputDigest == item(packed[0], "module.items.unit.two").InputDigest || !slices.Equal(one.RowIDs, []string{"module.items.unit.one"}) {
			t.Fatalf("rows of one unit share a key: %+v", packed[0].Items)
		}
		// The rows share a process, so the unit's closure, which keys each
		// row, holds every row's fixture root: a row packed without the row
		// that declares one is keyed on it too.
		if *alone[0].DependencyDigest != *packed[0].DependencyDigest || !slices.Contains(paths(found, *packed[0].DependencyDigest), "fixtures/one/input.json") {
			t.Fatalf("a Go unit's closure depends on its packing: %v", paths(found, *packed[0].DependencyDigest))
		}
	})

	t.Run("a Vitest file is keyed on its own closure, which its runner holds it to", func(t *testing.T) {
		facts, found, boundary := plan(vitestUnit)
		fact := facts[0]
		one, two := item(fact, "apps/web/src/one.test.ts"), item(fact, "apps/web/src/two.test.ts")
		if one.DependencyStrategy != "typescript_files" || one.DependencyDigest == *fact.DependencyDigest {
			t.Fatalf("a file is keyed as its unit: %+v", one)
		}
		got := paths(found, one.DependencyDigest)
		for _, want := range []string{"apps/web/src/one.test.ts", "apps/web/src/one.ts", "apps/web/src/__snapshots__/one.test.ts.snap", "apps/web/package.json", "tools/runner/cli.mjs", "pnpm-lock.yaml"} {
			if !slices.Contains(got, want) {
				t.Fatalf("one.test.ts's closure lacks %s: %v", want, got)
			}
		}
		if slices.Contains(got, "apps/web/src/two.ts") || slices.Contains(got, "apps/web/e2e/flow.spec.ts") {
			t.Fatalf("one.test.ts's closure holds what it does not reach: %v", got)
		}
		reads := boundary.Units[vitestUnit.ID]
		if !slices.Equal(reads.Items[one.ItemID], found.inputs[one.DependencyDigest]) || !slices.Equal(reads.Items[two.ItemID], found.inputs[two.DependencyDigest]) {
			t.Fatalf("the boundary does not hold each file to its closure: %+v", reads.Items)
		}
		// A change one file reaches changes that file's key alone; a change
		// only the end-to-end files reach changes neither (G105).
		write("apps/web/src/two.ts", "export const two = 3;\n")
		changed, _, _ := plan(vitestUnit)
		if item(changed[0], one.ItemID).InputDigest != one.InputDigest || item(changed[0], two.ItemID).InputDigest == two.InputDigest {
			t.Fatal("a change keyed a file that does not reach it, or missed the one that does")
		}
		write("apps/web/e2e/flow.spec.ts", "export const flow = 1;\n")
		e2e, _, _ := plan(vitestUnit)
		if item(e2e[0], one.ItemID).InputDigest != one.InputDigest || item(e2e[0], two.ItemID).InputDigest != item(changed[0], two.ItemID).InputDigest {
			t.Fatal("an end-to-end change re-ran a source test")
		}
	})
}
