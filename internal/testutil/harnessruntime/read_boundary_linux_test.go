package harnessruntime

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessconfine"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessplan"
)

// TestMain lets the test binary stand in for the harness binary where the
// runtime starts a confined unit through its confine command.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == harnessconfine.Command {
		os.Exit(harnessconfine.Main(os.Args[2:], os.Stderr))
	}
	os.Exit(m.Run())
}

func TestRuntimeReadBoundary(t *testing.T) {
	launcher, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "checkout")
	for relative, content := range map[string]string{
		"keyed.txt": "keyed", "other.txt": "other", "results/run/output.txt": "output",
		"packages/a/node_modules/module.txt": "module", "packages/b/source.txt": "source",
	} {
		path := filepath.Join(root, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	plan := &harnessplan.Plan{
		SourceInputs: []harnessplan.SourceInput{{Path: "keyed.txt"}, {Path: "other.txt"}, {Path: "packages/b/source.txt"}},
		ReadBoundary: harnessplan.ReadBoundary{Units: map[string]harnessplan.UnitReads{"test:confined": {Sources: []int{0}}, "test:whole": {Sources: []int{0, 1, 2}, Git: true}}, Roots: []string{"build", "packages/*/node_modules"}},
	}
	boundary, err := newReadBoundary(plan, launcher, root, filepath.Join(root, "results"))
	if err != nil || boundary == nil {
		t.Fatalf("boundary = %+v, %v", boundary, err)
	}
	run := func(t *testing.T, id, script string) unitResult {
		t.Helper()
		runner := processRunner{Root: root, Environment: map[string]string{"PATH": "/usr/bin:/bin"}, Boundary: boundary}
		u := engineUnit(id, 1)
		u.TimeoutMS = 10000
		u.Command = command{Executable: "sh", Args: []string{"-c", script, "unit", "argument"}, Environment: map[string]string{"UNIT_VALUE": "value"}}
		return runner.Execute(context.Background(), executionRequest{Unit: u})
	}

	t.Run("no boundary is built for a plan that confines nothing", func(t *testing.T) {
		if none, err := newReadBoundary(&harnessplan.Plan{}, launcher, root, filepath.Join(root, "results")); none != nil || err != nil {
			t.Fatalf("boundary = %+v, %v", none, err)
		}
	})

	t.Run("a confined unit reads its closure, the registered roots and the results root", func(t *testing.T) {
		reads, confined := boundary.reads("test:confined")
		if want := []string{"keyed.txt", "build", "packages/a/node_modules", "results"}; !confined || !slices.Equal(reads, want) {
			t.Fatalf("reads = %v, %v; want %v", reads, confined, want)
		}
		result := run(t, "test:confined", `cat keyed.txt results/run/output.txt packages/a/node_modules/module.txt && printf ' %s %s' "$1" "$UNIT_VALUE"`)
		if result.Status != "passed" || string(result.Stdout) != "keyedoutputmodule argument value" || strings.Contains(string(result.Stderr), "READ-BOUNDARY") {
			t.Fatalf("result = %+v stdout=%q stderr=%q", result, result.Stdout, result.Stderr)
		}
	})

	t.Run("a unit keyed on the whole snapshot reads it and Git's metadata, and nothing else", func(t *testing.T) {
		for relative, content := range map[string]string{".git/HEAD": "ref", "ignored.txt": "ignored"} {
			path := filepath.Join(root, relative)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		result := run(t, "test:whole", `cat keyed.txt other.txt packages/b/source.txt .git/HEAD; cat ignored.txt 2>/dev/null || printf ' refused'`)
		if result.Status != "passed" || string(result.Stdout) != "keyedothersourceref refused" {
			t.Fatalf("result = %+v stdout=%q stderr=%q", result, result.Stdout, result.Stderr)
		}
		if narrow := run(t, "test:confined", `cat .git/HEAD`); narrow.Status != "failed" {
			t.Fatalf("a narrowly keyed unit read Git's metadata: %+v", narrow)
		}
	})

	t.Run("a read outside the closure fails the unit and is named", func(t *testing.T) {
		result := run(t, "test:confined", `cat keyed.txt "$PWD/other.txt" "$PWD/packages/b/source.txt"`)
		if result.Status != "failed" || string(result.Stdout) != "keyed" {
			t.Fatalf("result = %+v stdout=%q stderr=%q", result, result.Stdout, result.Stderr)
		}
		if !strings.Contains(string(result.Stderr), "[READ-BOUNDARY] unit=test:confined refused=other.txt,packages/b/source.txt:") {
			t.Fatalf("stderr = %q", result.Stderr)
		}
	})

	t.Run("a refusal a JavaScript row runner recorded is named", func(t *testing.T) {
		// The runner keeps a failed test's error, stack and all, in its
		// failure details and prints nothing of it.
		runRoot := t.TempDir()
		details := filepath.Join(runRoot, "unit-logs", "row-web.a.unit.one", "vitest-failure-details.json")
		if err := os.MkdirAll(filepath.Dir(details), 0o700); err != nil {
			t.Fatal(err)
		}
		content := `{"failures":[{"message":"EACCES: permission denied, open '/checkout/contracts/a.json'\\n    at readFileSync (node:fs:441:20)\\n    at fixture (/checkout/apps/web/src/a.test.ts:12:3)"}]}`
		if err := os.WriteFile(details, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		u := unit{ID: "vitest:a", Evidence: []string{"rows/web.a.unit.one.json", "rows/web.a.unit.two.json"}}
		boundary := &readBoundary{root: "/checkout"}
		line := string(boundary.refusals(u.ID, []byte("1 failed\n"), rowRefusals(runRoot, u)))
		// Only the refused file is named, not the test file in the stack.
		if !strings.Contains(line, "[READ-BOUNDARY] unit=vitest:a refused=contracts/a.json: ") {
			t.Fatalf("refusal line = %q", line)
		}
		if rowRefusals(runRoot, unit{ID: "operation:x"}) != nil || rowRefusals(t.TempDir(), u) != nil {
			t.Fatal("a unit without rows or without failure details has row refusals")
		}
	})

	t.Run("a finished run's refusals are read back from its unit logs", func(t *testing.T) {
		boundary := &readBoundary{root: "/checkout"}
		runRoot := t.TempDir()
		for name, lines := range map[string][][]byte{
			"named":     {boundary.refusals("go:a:1", []byte("open /checkout/contracts/a.json: permission denied\nopen /checkout/tools/b.json: permission denied\n"))},
			"unnamed":   {boundary.refusals("go:a:2", []byte("open b.json: permission denied\n"))},
			"truncated": {boundary.refusals("go:a:3", []byte("EACCES /checkout/1 /checkout/2 /checkout/3 /checkout/4 /checkout/5 /checkout/6 /checkout/7 /checkout/8 /checkout/9\n"))},
			"passed":    {[]byte("ok\n")},
		} {
			directory := filepath.Join(runRoot, "unit-logs", name)
			if err := os.MkdirAll(directory, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(directory, "stderr.log"), append([]byte("--- FAIL: TestX\n"), bytes.Join(lines, nil)...), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		refused, err := Refusals(runRoot)
		if err != nil || len(refused) != 3 {
			t.Fatalf("refusals = %+v, %v", refused, err)
		}
		if got := refused["go:a:1"]; !slices.Equal(got.Paths, []string{"contracts/a.json", "tools/b.json"}) || got.More {
			t.Fatalf("named refusal = %+v", got)
		}
		if got, ok := refused["go:a:2"]; !ok || len(got.Paths) != 0 || got.More {
			t.Fatalf("a refusal that names no checkout file = %+v", got)
		}
		if got := refused["go:a:3"]; len(got.Paths) != maximumRefusals || !got.More {
			t.Fatalf("a truncated refusal = %+v", got)
		}
	})

	t.Run("a refused read by a path relative to the checkout is named when it is a source", func(t *testing.T) {
		result := run(t, "test:confined", `cat other.txt packages/b/source.txt`)
		if result.Status != "failed" || !strings.Contains(string(result.Stderr), "[READ-BOUNDARY] unit=test:confined refused=other.txt,packages/b/source.txt: ") {
			t.Fatalf("result = %+v stderr=%q", result, result.Stderr)
		}
	})

	t.Run("a refused read by a path relative to another directory is still explained", func(t *testing.T) {
		result := run(t, "test:confined", `cd packages && cat b/source.txt`)
		if result.Status != "failed" || !strings.Contains(string(result.Stderr), "[READ-BOUNDARY] unit=test:confined: ") {
			t.Fatalf("result = %+v stderr=%q", result, result.Stderr)
		}
	})

	t.Run("a confined unit that fails and names no refused file gets the hint", func(t *testing.T) {
		// A refusal the unit swallows: the read fails and the unit prints
		// only its own message, as the Go command does for Git's.
		result := run(t, "test:confined", `cat other.txt 2>/dev/null || { echo "error obtaining VCS status: exit status 128" >&2; exit 3; }`)
		stderr := string(result.Stderr)
		if result.Status != "failed" || result.ExitCode != 3 || strings.Contains(stderr, "[READ-BOUNDARY] ") {
			t.Fatalf("result = %+v stderr=%q", result, result.Stderr)
		}
		if !strings.Contains(stderr, "[READ-BOUNDARY-HINT] unit=test:confined: the unit ran confined and its output names no refused file") {
			t.Fatalf("stderr = %q", stderr)
		}
		// The same script outside the boundary passes: that is the test the
		// hint points at.
		if open := run(t, "test:open", `cat other.txt 2>/dev/null || { echo "error obtaining VCS status: exit status 128" >&2; exit 3; }`); open.Status != "passed" || strings.Contains(string(open.Stderr), "READ-BOUNDARY") {
			t.Fatalf("the unit outside the boundary = %+v stderr=%q", open, open.Stderr)
		}
	})

	t.Run("the hint gives the command that runs the unit's work outside the boundary", func(t *testing.T) {
		for name, test := range map[string]struct {
			unit unit
			want string
		}{
			"an operation": {unit{ID: "operation:harness.release_inventory_artifacts"}, "make test-slice OPERATION=harness.release_inventory_artifacts READ_BOUNDARY=off"},
			"an operation with rows": {unit{ID: "operation:harness.lint_shell", Evidence: []string{"rows/harness.command_surface.behavior.lint_shell.json"}},
				"make test-slice OPERATION=harness.lint_shell READ_BOUNDARY=off"},
			"rows": {unit{ID: "go:a", Evidence: []string{"rows/module.workbook.unit.two.json", "rows/module.workbook.unit.one.json", "unit-artifacts/x.json"}},
				"make test-slice OWNER=module.workbook ROWS=module.workbook.unit.one,module.workbook.unit.two READ_BOUNDARY=off"},
			"rows of two owners": {unit{ID: "go:b", Evidence: []string{"rows/module.workbook.unit.one.json", "rows/app.server.unit.one.json"}},
				"make test-slice OWNER=app.server ROWS=app.server.unit.one READ_BOUNDARY=off"},
			"a unit with neither": {unit{ID: "test:confined"}, ""},
		} {
			if got := diagnosticCommand(test.unit); got != test.want {
				t.Errorf("%s: command = %q, want %q", name, got, test.want)
			}
			line := string(hint(test.unit))
			if !strings.HasPrefix(line, "\n[READ-BOUNDARY-HINT] unit="+test.unit.ID+": ") || !strings.HasSuffix(line, test.want+"\n") || strings.Count(line, "\n") != 2 {
				t.Errorf("%s: hint = %q", name, line)
			}
		}
		many := unit{ID: "go:c"}
		for i := range 2 * maximumDiagnosticRows {
			many.Evidence = append(many.Evidence, fmt.Sprintf("rows/module.workbook.unit.row_%02d.json", i))
		}
		if command := diagnosticCommand(many); strings.Count(command, ",") != maximumDiagnosticRows-1 {
			t.Errorf("a large unit's command names %d rows", strings.Count(command, ",")+1)
		}
	})

	t.Run("a named refusal gets no hint, and a hint is not a refusal", func(t *testing.T) {
		boundary := &readBoundary{root: "/checkout"}
		u := unit{ID: "operation:harness.x"}
		named := string(boundary.explain(u, []byte("open /checkout/contracts/a.json: permission denied\n")))
		if !strings.Contains(named, "[READ-BOUNDARY] unit=operation:harness.x refused=contracts/a.json: ") || strings.Contains(named, "HINT") {
			t.Fatalf("a named refusal = %q", named)
		}
		// A permission error that names no checkout file is still explained,
		// and gets the hint as well.
		unnamed := string(boundary.explain(u, []byte("open b.json: permission denied\n")))
		if !strings.Contains(unnamed, "[READ-BOUNDARY] unit=operation:harness.x: ") || !strings.Contains(unnamed, "[READ-BOUNDARY-HINT] unit=operation:harness.x: ") {
			t.Fatalf("an unnamed refusal = %q", unnamed)
		}
		// Read back from a run's logs, a hint is no evidence that the kernel
		// refused anything.
		runRoot := t.TempDir()
		for name, lines := range map[string]string{"hinted": string(boundary.explain(u, []byte("exit status 128\n"))), "unnamed": unnamed} {
			directory := filepath.Join(runRoot, "unit-logs", name)
			if err := os.MkdirAll(directory, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(directory, "stderr.log"), []byte(lines), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		refused, err := Refusals(runRoot)
		if err != nil || len(refused) != 1 {
			t.Fatalf("refusals = %+v, %v", refused, err)
		}
		// Both logs are the same unit's; only the unnamed refusal counts.
		if got, ok := refused["operation:harness.x"]; !ok || len(got.Paths) != 0 {
			t.Fatalf("refusal = %+v", got)
		}
	})

	t.Run("a unit the boundary does not name runs unconfined", func(t *testing.T) {
		if _, confined := boundary.reads("test:open"); confined {
			t.Fatal("an unnamed unit is confined")
		}
		result := run(t, "test:open", `cat other.txt`)
		if result.Status != "passed" || string(result.Stdout) != "other" {
			t.Fatalf("result = %+v stdout=%q stderr=%q", result, result.Stdout, result.Stderr)
		}
	})
}

// TestRuntimeFileReads covers what a Vitest unit's runner is handed to hold
// each file to its own closure (G115): the closure names the fewest paths,
// a directory standing for every source beneath it, and only the files the
// unit runs and the boundary keys apart are held.
func TestRuntimeFileReads(t *testing.T) {
	root := t.TempDir()
	sources := []string{"apps/web/src/a.test.ts", "apps/web/src/a.ts", "apps/web/src/b.test.ts", "apps/web/src/shared/one.ts", "apps/web/src/shared/two.ts", "package.json", "packages/x/index.ts"}
	inputs := make([]harnessplan.SourceInput, len(sources))
	for i, source := range sources {
		inputs[i] = harnessplan.SourceInput{Path: source}
	}
	plan := &harnessplan.Plan{SourceInputs: inputs, ReadBoundary: harnessplan.ReadBoundary{
		Units: map[string]harnessplan.UnitReads{"vitest:unit": {Sources: []int{0, 1, 2, 3, 4, 5, 6}, Items: map[string][]int{
			"apps/web/src/a.test.ts": {0, 1, 3, 4, 5},
			"apps/web/src/b.test.ts": {2, 3, 4, 5, 6},
		}}},
		Roots: []string{"node_modules", "packages/*/node_modules"},
	}}
	if err := os.MkdirAll(filepath.Join(root, "packages/x/node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	boundary, err := newReadBoundary(plan, "/harness", root, filepath.Join(root, "results"))
	if err != nil {
		t.Fatal(err)
	}
	u := engineUnit("vitest:unit", 1)
	u.Command = command{Executable: "node", Args: []string{"tools/runner-cli.mjs"}, Environment: map[string]string{}}
	u.Rows = []rowBinding{{ID: "web.fixture.unit.a", Runner: "vitest", Selectors: []string{"a"}, ProjectID: "node-unit", File: "apps/web/src/a.test.ts"},
		{ID: "web.fixture.unit.c", Runner: "vitest", Selectors: []string{"c"}, ProjectID: "node-unit", File: "apps/web/src/c.test.ts"}}
	reads := boundary.fileReads(u)
	if reads == nil {
		t.Fatal("a unit with files keyed apart was handed no closures")
	}
	granted := func(file string) []string {
		var paths []string
		for _, position := range reads.Files[file] {
			paths = append(paths, reads.Paths[position])
		}
		return paths
	}
	// The shared directory is held whole; the source directory is not, so
	// its files are named. A file the unit does not run is not held, and a
	// file the boundary does not key apart runs as its unit does.
	if got := granted("apps/web/src/a.test.ts"); !slices.Equal(got, []string{"apps/web/src/a.test.ts", "apps/web/src/a.ts", "apps/web/src/shared", "package.json"}) {
		t.Fatalf("a.test.ts holds %v", got)
	}
	if _, held := reads.Files["apps/web/src/b.test.ts"]; held || len(reads.Files) != 1 {
		t.Fatalf("files held %v", reads.Files)
	}
	if !slices.Equal(reads.Roots, []string{"node_modules", "packages/x/node_modules", "results"}) {
		t.Fatalf("roots %v", reads.Roots)
	}
	// The runner's input carries the closures beside the rows.
	input := u.runnerInput(reads)
	if !bytes.Contains(input, []byte(`"reads":{"roots":["node_modules","packages/x/node_modules","results"],"paths":[`)) ||
		!bytes.Contains(input, []byte(`"files":{"apps/web/src/a.test.ts":[0,1,2,3]}`)) {
		t.Fatalf("runner input %s", input)
	}
	// A unit no item of which is keyed apart is handed none.
	plain := plan.ReadBoundary.Units["vitest:unit"]
	plain.Items = nil
	boundary.units["vitest:unit"] = plain
	if boundary.fileReads(u) != nil || bytes.Contains(u.runnerInput(nil), []byte(`"reads"`)) {
		t.Fatal("a unit without files keyed apart was handed closures")
	}
}
