//go:build linux

package harnessaudit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessplan"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessschema"
)

func effect(file, path, finding string, units int, rows ...string) harnessplan.DirectiveEffect {
	slices.Sort(rows)
	return harnessplan.DirectiveEffect{Directive: harnessplan.Directive{File: file, Path: path}, Files: 1, Finding: finding,
		Units: units, Rows: len(rows), RowIDs: rows, EstimatedWorkMS: int64(units) * 1000, Added: units}
}

// The audit plans, and with RUN=1 runs the rows of the units a directive path
// widens with that path left out: a unit that passes does not read it, a
// unit refused a file under it does, and anything else decides nothing.
func TestReadsAudit(t *testing.T) {
	root := t.TempDir()
	results := filepath.Join(root, "results")
	effects := []harnessplan.DirectiveEffect{
		effect("a/helper.go", "contracts/used.json", harnessplan.FindingCandidate, 2, "row.one", "row.two"),
		func() harnessplan.DirectiveEffect {
			stale := effect("a/helper.go", "contracts/stale", harnessplan.FindingCandidate, 1, "row.three")
			stale.Unconfined = 2
			return stale
		}(),
		effect("b/b_test.go", "contracts/hidden.json", harnessplan.FindingCandidate, 1, "row.four"),
		effect("c/c_test.go", "contracts/held.json", harnessplan.FindingRedundant, 0),
		effect("e2e/support.ts", "contracts/browser.json", harnessplan.FindingUnobeyed, 0),
	}
	plan := func([]string) (planned, error) {
		return planned{units: 9, confined: 7, effects: slices.Clone(effects)}, nil
	}
	// run writes the root a graph run would leave: each unit's rows, its
	// result, and the boundary's line for a unit the kernel refused.
	type unit struct {
		id, status, refusal string
		rows                []string
	}
	// ran records each round: the rows it selected and how many paths it
	// left out.
	type round struct {
		rows       []string
		suppressed int
	}
	var ran []round
	runner := func(units ...unit) graphRunner {
		return func(_ context.Context, rows []string, suppressed []harnessplan.Directive, environment []string) error {
			ran = append(ran, round{rows: rows, suppressed: len(suppressed)})
			runID := ""
			for _, entry := range environment {
				if value, ok := strings.CutPrefix(entry, "CARTULARY_TEST_RUN_ID="); ok {
					runID = value
				}
				for _, input := range []string{"RUN=", "DIRECTIVES=", "INPUT=", "JSON="} {
					if strings.HasPrefix(entry, input) {
						t.Errorf("the run received the audit's own input %s", entry)
					}
				}
			}
			runRoot := filepath.Join(results, runID)
			write := func(name string, value any) {
				t.Helper()
				data, ok := value.([]byte)
				if !ok {
					data, _ = json.Marshal(value)
				}
				if err := os.MkdirAll(filepath.Dir(filepath.Join(runRoot, name)), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(runRoot, name), data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var planned []map[string]any
			status := "pass"
			for i, u := range units {
				bindings := []map[string]string{}
				for _, row := range u.rows {
					bindings = append(bindings, map[string]string{"row_id": row})
				}
				planned = append(planned, map[string]any{"unit_id": u.id, "row_bindings": bindings})
				write(fmt.Sprintf("unit-results/u%d.json", i), map[string]string{"unit_id": u.id, "status": u.status})
				if u.status != "passed" {
					status = "fail"
				}
				if u.refusal != "" {
					write(fmt.Sprintf("unit-logs/u%d/stderr.log", i), []byte("--- FAIL\n\n[READ-BOUNDARY] unit="+u.id+u.refusal+": the unit ran confined to the repository files its cache key holds\n"))
				}
			}
			write("plan.json", map[string]any{"graph": map[string]any{"units": planned}})
			write("run-summary.json", map[string]string{"status": status})
			return nil
		}
	}
	invoke := func(run graphRunner, inputs ...string) (int, string, string) {
		t.Helper()
		ran = nil
		var stdout, stderr bytes.Buffer
		environment := append([]string{"CARTULARY_TEST_RESULTS_DIR=" + results}, inputs...)
		code := audit(context.Background(), root, environment, &stdout, &stderr, plan, run)
		return code, stdout.String(), stderr.String()
	}
	unreachable := func(context.Context, []string, []harnessplan.Directive, []string) error {
		t.Fatal("a dry audit ran a graph")
		return nil
	}

	t.Run("without RUN it plans, reports every finding and runs nothing", func(t *testing.T) {
		code, stdout, stderr := invoke(unreachable, "CARTULARY_TEST_RUN_ID=dry")
		if code != 0 || stderr != "" {
			t.Fatalf("exit %d stderr %q", code, stderr)
		}
		lines := strings.Split(strings.TrimSpace(stdout), "\n")
		if lines[0] != "[READS-AUDIT] directives=5 candidate=3 redundant=1 unobeyed=1 units=9 confined=7" || len(lines) != 6 {
			t.Fatalf("report:\n%s", stdout)
		}
		// Candidates come first, the costliest first, with their unit count.
		if lines[1] != "[READS] finding=candidate file=a/helper.go path=contracts/used.json files=1 units=2 rows=2 work_s=2 added=2" ||
			!strings.HasPrefix(lines[4], "[READS] finding=redundant file=c/c_test.go ") || !strings.HasPrefix(lines[5], "[READS] finding=unobeyed file=e2e/support.ts ") {
			t.Fatalf("report:\n%s", stdout)
		}
		if _, err := os.Stat(results); !os.IsNotExist(err) {
			t.Fatal("a dry audit wrote a result")
		}
		code, stdout, _ = invoke(unreachable, "CARTULARY_TEST_RUN_ID=dry", "JSON=1")
		var document any
		if code != 0 || json.Unmarshal([]byte(stdout), &document) != nil || harnessschema.Validate(reportSchema, document) != nil {
			t.Fatalf("JSON report: exit %d\n%s", code, stdout)
		}
	})

	t.Run("a run decides each candidate from its units", func(t *testing.T) {
		code, stdout, stderr := invoke(runner(
			// One unit of the helper reads the file; the other does not.
			unit{id: "go:a:1", status: "failed", refusal: " refused=contracts/used.json", rows: []string{"row.one"}},
			unit{id: "go:a:2", status: "passed", rows: []string{"row.two"}},
			// Nothing reads the directory.
			unit{id: "go:a:3", status: "passed", rows: []string{"row.three"}},
			// The unit failed and the kernel refused it nothing.
			unit{id: "go:b:4", status: "failed", refusal: "", rows: []string{"row.four"}},
		), "CARTULARY_TEST_RUN_ID=full", "RUN=1")
		if code != 0 || stderr != "" {
			t.Fatalf("exit %d stderr %q\n%s", code, stderr, stdout)
		}
		for _, line := range []string{
			"[READS-RUN] run_id=full-run directives=3 rows=4 units=4\n",
			// The undecided path runs again alone, and stays undecided.
			"[READS-RUN] run_id=full-run2 directives=1 rows=1 units=1\n",
			"[READS] verdict=needed readers=1/2 unconfined=0 file=a/helper.go path=contracts/used.json\n",
			// An unused path that units outside the boundary follow says so.
			"[READS] verdict=unused readers=0/1 unconfined=2 file=a/helper.go path=contracts/stale\n",
			"[READS] verdict=inconclusive readers=0/1 unconfined=0 file=b/b_test.go path=contracts/hidden.json\n",
			"[READS-SUMMARY] run_id=full runs=2 unused=1 needed=1 inconclusive=1 summary=" + filepath.Join(results, "full", "reads-audit", "reads-audit-summary.json") + "\n",
		} {
			if !strings.Contains(stdout, line) {
				t.Errorf("output lacks %q:\n%s", line, stdout)
			}
		}
		if len(ran) != 2 || !slices.Equal(ran[0].rows, []string{"row.four", "row.one", "row.three", "row.two"}) || ran[0].suppressed != 3 ||
			!slices.Equal(ran[1].rows, []string{"row.four"}) || ran[1].suppressed != 1 {
			t.Fatalf("the rounds ran %+v", ran)
		}
		data, err := os.ReadFile(filepath.Join(results, "full", "reads-audit", "reads-audit-summary.json"))
		var document any
		if err != nil || json.Unmarshal(data, &document) != nil || harnessschema.Validate(reportSchema, document) != nil {
			t.Fatalf("summary: %v\n%s", err, data)
		}
	})

	t.Run("a refused unit decides the only path it lacked, in a later round if it lacked two", func(t *testing.T) {
		code, stdout, _ := invoke(runner(
			// A refusal beneath a declared directory names the directory.
			unit{id: "go:a:3", status: "failed", refusal: " refused=contracts/stale/deep/file.json", rows: []string{"row.three"}},
			// This unit follows both paths and its refusal names neither:
			// the first round cannot say which it lacked.
			unit{id: "go:b:4", status: "failed", refusal: " refused=other/one.json (and 3 more)", rows: []string{"row.four", "row.three"}},
		), "CARTULARY_TEST_RUN_ID=named", "RUN=1", "DIRECTIVES=a/helper.go:contracts/stale, b/b_test.go:contracts/hidden.json")
		if code != 0 || !strings.Contains(stdout, "verdict=needed readers=1/1 unconfined=2 file=a/helper.go path=contracts/stale\n") ||
			!strings.Contains(stdout, "verdict=needed readers=1/1 unconfined=0 file=b/b_test.go path=contracts/hidden.json\n") ||
			!strings.Contains(stdout, "[READS-SUMMARY] run_id=named runs=2 unused=0 needed=2 inconclusive=0 ") || strings.Contains(stdout, "contracts/used.json") {
			t.Fatalf("exit %d\n%s", code, stdout)
		}
		if len(ran) != 2 || !slices.Equal(ran[0].rows, []string{"row.four", "row.three"}) || ran[0].suppressed != 2 || ran[1].suppressed != 1 {
			t.Fatalf("the rounds ran %+v", ran)
		}
	})

	t.Run("a file names the paths a command line cannot hold", func(t *testing.T) {
		list := filepath.Join(root, "paths.txt")
		if err := os.WriteFile(list, []byte("# the directory\na/helper.go:contracts/stale\n\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, stdout, stderr := invoke(runner(unit{id: "go:a:3", status: "passed", rows: []string{"row.three"}}), "CARTULARY_TEST_RUN_ID=listed", "RUN=1", "INPUT=paths.txt")
		if code != 0 || !strings.Contains(stdout, "[READS-RUN] run_id=listed-run directives=1 rows=1 units=1\n") || !strings.Contains(stdout, "verdict=unused readers=0/1 unconfined=2 file=a/helper.go path=contracts/stale\n") {
			t.Fatalf("exit %d stderr %q\n%s", code, stderr, stdout)
		}
	})

	t.Run("usage errors start nothing", func(t *testing.T) {
		for name, inputs := range map[string][]string{
			"a file and a list":          {"RUN=1", "DIRECTIVES=a/helper.go:contracts/stale", "INPUT=paths.txt"},
			"a file that is absent":      {"RUN=1", "INPUT=absent.txt"},
			"directives without a run":   {"DIRECTIVES=a/helper.go:contracts/stale"},
			"a malformed directive":      {"RUN=1", "DIRECTIVES=a/helper.go"},
			"a directive nobody carries": {"RUN=1", "DIRECTIVES=a/helper.go:contracts/absent"},
			"a redundant directive":      {"RUN=1", "DIRECTIVES=c/c_test.go:contracts/held.json"},
			"an existing run root":       {"RUN=1", "CARTULARY_TEST_RUN_ID=full"},
			"an unusable run ID":         {"RUN=1", "CARTULARY_TEST_RUN_ID=../escape"},
		} {
			code, _, stderr := invoke(unreachable, inputs...)
			if code != 2 || !strings.Contains(stderr, "failure_class=config failure_reason=usage_error") {
				t.Errorf("%s: exit %d stderr %q", name, code, stderr)
			}
		}
	})

	t.Run("a run that leaves no result is a failure of the audit", func(t *testing.T) {
		code, _, stderr := invoke(func(context.Context, []string, []harnessplan.Directive, []string) error { return nil }, "CARTULARY_TEST_RUN_ID=lost", "RUN=1")
		if code != 1 || !strings.Contains(stderr, "failure_class=harness failure_reason=tool_diagnostic_failure") {
			t.Fatalf("exit %d stderr %q", code, stderr)
		}
	})
}
