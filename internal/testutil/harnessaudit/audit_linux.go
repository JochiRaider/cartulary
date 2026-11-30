//go:build linux

// Package harnessaudit is the reads audit (TH-HARNESS-REQ-877): it says what
// each reads directive adds to cache keys and, on request, whether anything
// still reads what a directive names. The read boundary proves a key is not
// too narrow; this is the check that it is not too wide. It plans with a
// directive path left out. A path that changes no closure is redundant. For
// the others it can run the units whose closure changed, inside the narrower
// boundary: a unit the kernel refuses needs the path, and a path every such
// unit passes without is unused. It is an explicit command and never part of
// an aggregate.
package harnessaudit

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/harnesslocal"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessplan"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessruntime"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessschema"
	"github.com/JochiRaider/cartulary/internal/testutil/runcontext"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessreadsaudit"
)

const (
	reportSchema = harnessreadsaudit.ID
	// target is the public command; its run root holds the report.
	target = "reads-audit"
	// The text report stays inside the command's output budget.
	maximumLines = 100
	maximumBytes = 11000
	maximumPlan  = 256 << 20
	// maximumRounds bounds the audit runs of one command.
	maximumRounds = 8
)

// Verdicts of an audit run.
const (
	// VerdictUnused: every unit whose closure the path widened passed
	// without it.
	VerdictUnused = "unused"
	// VerdictNeeded: a unit was refused a file the path names, or was
	// refused while this was the only path left out of its closure.
	VerdictNeeded = "needed"
	// VerdictInconclusive: a unit did not pass and its refusal cannot be
	// laid to the path.
	VerdictInconclusive = "inconclusive"
)

var runIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,90}$`)

// directive is one audited path with its planning effect and, after a run,
// its verdict.
type directive struct {
	harnessplan.DirectiveEffect
	// Verdict is empty until an audit run decides it. Readers are the units
	// refused a file the path names.
	Verdict string `json:"verdict"`
	Readers int    `json:"readers"`
}

// auditRun is one graph run of the audit: the paths it left out, and how
// many of them it decided.
type auditRun struct {
	RunID      string `json:"run_id"`
	Status     string `json:"status"`
	Units      int    `json:"units"`
	Rows       int    `json:"rows"`
	Directives int    `json:"directives"`
	Decided    int    `json:"decided"`
}

type report struct {
	SchemaID      string         `json:"schema_id"`
	RunID         string         `json:"run_id"`
	Units         int            `json:"units"`
	ConfinedUnits int            `json:"confined_units"`
	Directives    []directive    `json:"directives"`
	Counts        map[string]int `json:"counts"`
	AuditRuns     []auditRun     `json:"audit_runs"`
}

// planned is the planning half of the audit: the units of every row the
// audit covers and what each directive path adds to their closures.
type planned struct {
	units, confined int
	effects         []harnessplan.DirectiveEffect
}

// planner plans every row the audit covers; graphRunner runs the selected
// rows with directive paths left out, under the run ID its environment
// names. Production uses the native planner and runtime in process.
type (
	planner     func(environment []string) (planned, error)
	graphRunner func(ctx context.Context, rows []string, suppressed []harnessplan.Directive, environment []string) error
)

// Main runs the reads audit. Inputs arrive as the Make wrapper's
// environment.
func Main(ctx context.Context, root, binary string, environment []string, stdout, stderr io.Writer) int {
	plan := func(environment []string) (planned, error) {
		// The audit covers every row whose units are confined: Go and
		// Vitest rows, whichever aggregate places them.
		inputs, err := harnessplan.Load(root)
		if err != nil {
			return planned{}, err
		}
		var rows []string
		for _, row := range inputs.Catalog.Rows {
			if row.Runner == harnessplan.RunnerGo || row.Runner == harnessplan.RunnerVitest {
				rows = append(rows, row.RowID)
			}
		}
		prepared, err := harnessruntime.PlanInvocation(root, []string{"--selection", "rows", "--target", target, "--rows", strings.Join(rows, ",")}, environment)
		if err != nil {
			return planned{}, err
		}
		effects, err := prepared.ReadsEffects()
		return planned{units: len(prepared.Graph.Units), confined: len(prepared.ReadBoundary.Units), effects: effects}, err
	}
	run := func(ctx context.Context, rows []string, suppressed []harnessplan.Directive, environment []string) error {
		// The run's own failure lines are evidence about directives, read
		// from its root; they are not this command's failure.
		_, _, err := harnessruntime.RunWithOptions(ctx, root, binary, []string{"--selection", "rows", "--target", target, "--rows", strings.Join(rows, ",")},
			environment, io.Discard, harnessruntime.RunOptions{SuppressedReads: suppressed})
		return err
	}
	return audit(ctx, root, environment, stdout, stderr, plan, run)
}

func audit(ctx context.Context, root string, environment []string, stdout, stderr io.Writer, plan planner, run graphRunner) int {
	env := map[string]string{}
	for _, entry := range environment {
		if key, value, ok := strings.Cut(entry, "="); ok {
			env[key] = value
		}
	}
	usage := func(format string, args ...any) int {
		fmt.Fprintf(stderr, format+"\n", args...)
		fmt.Fprintln(stderr, "failure_class=config failure_reason=usage_error")
		return 2
	}
	base := env["CARTULARY_TEST_RUN_ID"]
	if base == "" {
		base = fmt.Sprintf("%s-p%d", time.Now().UTC().Format("20060102T150405000Z"), os.Getpid())
	}
	if !runIDPattern.MatchString(base) {
		return usage("the run ID is not usable")
	}
	// DIRECTIVES names the paths on the command line; INPUT names a file of
	// them, one to a line, for a list too long for a command line.
	selection := env["DIRECTIVES"]
	if file := strings.TrimSpace(env["INPUT"]); file != "" {
		if selection != "" {
			return usage("DIRECTIVES and INPUT are alternatives")
		}
		if !filepath.IsAbs(file) {
			file = filepath.Join(root, file)
		}
		// The file is the caller's own: any regular file of bounded size.
		info, err := os.Stat(file)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
			return usage("INPUT must name a bounded regular file of <file>:<path> lines")
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return usage("INPUT must name a bounded regular file of <file>:<path> lines")
		}
		var entries []string
		for _, line := range strings.Split(string(data), "\n") {
			if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
				entries = append(entries, line)
			}
		}
		if selection = strings.Join(entries, ","); selection == "" {
			return usage("INPUT names no directive path")
		}
	}
	wanted, err := parseDirectives(selection)
	if err != nil {
		return usage("%v", err)
	}
	running := truthy(env["RUN"])
	if len(wanted) != 0 && !running {
		return usage("DIRECTIVES and INPUT name what RUN=1 audits")
	}
	child := planningEnvironment(env)
	prepared, err := plan(runcontext.Entries(child))
	if err != nil {
		for _, line := range harnessruntime.PreparationDiagnosticLines(err) {
			fmt.Fprintln(stderr, line)
		}
		fmt.Fprintf(stderr, "reads audit planning failed: %v\n", err)
		return 2
	}
	result := report{SchemaID: reportSchema, RunID: base, Units: prepared.units, ConfinedUnits: prepared.confined, Directives: []directive{}, AuditRuns: []auditRun{}}
	for _, effect := range prepared.effects {
		result.Directives = append(result.Directives, directive{DirectiveEffect: effect})
	}
	sortDirectives(result.Directives)
	if !running {
		result.count()
		return emit(stdout, stderr, result, truthy(env["JSON"]))
	}

	// Select what the run audits: the named directive paths, or every
	// candidate.
	var selected []int
	for i, entry := range result.Directives {
		named := slices.Contains(wanted, entry.Directive)
		if len(wanted) != 0 && !named {
			continue
		}
		if entry.Finding != harnessplan.FindingCandidate {
			if named {
				return usage("%s: %s is %s; only a candidate can be run", entry.File, entry.Path, entry.Finding)
			}
			continue
		}
		selected = append(selected, i)
	}
	for _, named := range wanted {
		if !slices.ContainsFunc(result.Directives, func(entry directive) bool { return entry.Directive == named }) {
			return usage("%s: no reads directive names %s", named.File, named.Path)
		}
	}
	if len(selected) == 0 {
		return usage("no candidate directive to run")
	}
	results := cmp.Or(env["CARTULARY_TEST_RESULTS_DIR"], ".cartulary/test-results")
	if !filepath.IsAbs(results) {
		results = filepath.Join(root, results)
	}
	auditRoot := filepath.Join(results, base, target)
	for round := 1; round <= maximumRounds; round++ {
		if _, err := os.Lstat(filepath.Join(results, roundID(base, round))); !errors.Is(err, os.ErrNotExist) {
			return usage("the run root %s exists", roundID(base, round))
		}
	}
	for _, directory := range []string{filepath.Join(results, base), auditRoot} {
		handle, err := harnesslocal.PrivateDirectory(directory)
		if err != nil {
			fmt.Fprintln(stderr, "failure_class=artifact failure_reason=artifact_error")
			return 11
		}
		handle.Close()
	}
	// A unit stops at its first refusal, so one run cannot decide every path
	// a unit follows. Each round leaves out the paths still undecided and
	// runs only their units, until a round decides nothing.
	remaining := selected
	for round := 1; len(remaining) != 0 && round <= maximumRounds; round++ {
		var suppressed []harnessplan.Directive
		var rows []string
		for _, i := range remaining {
			suppressed = append(suppressed, result.Directives[i].Directive)
			rows = append(rows, result.Directives[i].RowIDs...)
		}
		slices.Sort(rows)
		rows = slices.Compact(rows)
		runID := roundID(base, round)
		// The unit count comes before anything runs.
		fmt.Fprintf(stdout, "[READS-RUN] run_id=%s directives=%d rows=%d units=%d\n", runID, len(remaining), len(rows), affectedUnits(result.Directives, remaining))
		runEnvironment := maps.Clone(child)
		runcontext.Context{RunID: runID, Target: target}.Apply(runEnvironment)
		runErr := run(ctx, rows, suppressed, runcontext.Entries(runEnvironment))
		if ctx.Err() != nil {
			fmt.Fprintln(stderr, "failure_class=interrupted failure_reason=cancelled_or_interrupted")
			return 130
		}
		outcome, err := readOutcome(filepath.Join(results, runID))
		if err != nil {
			// Without a readable run there is no evidence about any directive.
			fmt.Fprintf(stderr, "the audit run left no readable result: %v\n", errors.Join(err, runErr))
			fmt.Fprintln(stderr, "failure_class=harness failure_reason=tool_diagnostic_failure")
			return 1
		}
		var effects []harnessplan.DirectiveEffect
		for _, i := range remaining {
			effects = append(effects, result.Directives[i].DirectiveEffect)
		}
		var undecided []int
		for position, i := range remaining {
			entry := &result.Directives[i]
			if entry.Verdict, entry.Readers = outcome.verdict(position, effects); entry.Verdict == VerdictInconclusive {
				undecided = append(undecided, i)
			}
		}
		result.AuditRuns = append(result.AuditRuns, auditRun{RunID: runID, Status: outcome.status, Units: len(outcome.units), Rows: len(rows),
			Directives: len(remaining), Decided: len(remaining) - len(undecided)})
		if len(undecided) == len(remaining) {
			break
		}
		remaining = undecided
	}
	result.count()
	data, err := json.Marshal(result)
	if err == nil {
		var document any
		if document, err = harnessschema.Decode(data); err == nil {
			err = harnessschema.Validate(reportSchema, document)
		}
	}
	summary := filepath.Join(auditRoot, "reads-audit-summary.json")
	if err == nil {
		err = harnesslocal.ReplaceFile(summary, append(data, '\n'))
	}
	if err != nil {
		fmt.Fprintln(stderr, "failure_class=artifact failure_reason=artifact_error")
		return 11
	}
	for _, i := range selected {
		entry := result.Directives[i]
		fmt.Fprintf(stdout, "[READS] verdict=%s readers=%d/%d unconfined=%d file=%s path=%s\n", entry.Verdict, entry.Readers, entry.Units, entry.Unconfined, entry.File, entry.Path)
	}
	fmt.Fprintf(stdout, "[READS-SUMMARY] run_id=%s runs=%d unused=%d needed=%d inconclusive=%d summary=%s\n", base, len(result.AuditRuns),
		result.Counts[VerdictUnused], result.Counts[VerdictNeeded], result.Counts[VerdictInconclusive], summary)
	return 0
}

func truthy(value string) bool {
	value = strings.TrimSpace(value)
	return value == "1" || value == "true"
}

// parseDirectives reads DIRECTIVES: comma-separated <file>:<path> pairs.
func parseDirectives(value string) ([]harnessplan.Directive, error) {
	var parsed []harnessplan.Directive
	for _, entry := range strings.Split(value, ",") {
		if entry = strings.TrimSpace(entry); entry == "" {
			continue
		}
		file, named, ok := strings.Cut(entry, ":")
		if !ok || file == "" || named == "" || strings.Contains(named, ":") {
			return nil, fmt.Errorf("a directive path is <file>:<path>, not %q", entry)
		}
		if directive := (harnessplan.Directive{File: file, Path: named}); !slices.Contains(parsed, directive) {
			parsed = append(parsed, directive)
		}
	}
	return parsed, nil
}

// planningEnvironment is the command's environment without its own
// inputs, which select what the audit does and are no graph input.
func planningEnvironment(env map[string]string) map[string]string {
	child := maps.Clone(env)
	for _, name := range []string{"DIRECTIVES", "INPUT", "RUN", "JSON"} {
		delete(child, name)
	}
	var sources []string
	if child["HARNESS_DIAGNOSTICS"] != "" {
		sources = append(sources, "HARNESS_DIAGNOSTICS=cli")
	}
	maps.Copy(child, runcontext.InputSources(sources))
	return child
}

// sortDirectives orders candidates by estimated work, then by what they add,
// before redundant and unobeyed paths, each in file order.
func sortDirectives(directives []directive) {
	rank := map[string]int{harnessplan.FindingCandidate: 0, harnessplan.FindingRedundant: 1, harnessplan.FindingUnobeyed: 2}
	slices.SortStableFunc(directives, func(a, b directive) int {
		return cmp.Or(cmp.Compare(rank[a.Finding], rank[b.Finding]), cmp.Compare(b.EstimatedWorkMS, a.EstimatedWorkMS), cmp.Compare(b.Added, a.Added),
			strings.Compare(a.File, b.File), strings.Compare(a.Path, b.Path))
	})
}

func (r *report) count() {
	r.Counts = map[string]int{harnessplan.FindingCandidate: 0, harnessplan.FindingRedundant: 0, harnessplan.FindingUnobeyed: 0,
		VerdictUnused: 0, VerdictNeeded: 0, VerdictInconclusive: 0}
	for _, entry := range r.Directives {
		r.Counts[entry.Finding]++
		if entry.Verdict != "" {
			r.Counts[entry.Verdict]++
		}
	}
}

// affectedUnits bounds the units a run starts: a unit several selected
// directives widen is counted once per directive, so this is an upper bound.
func affectedUnits(directives []directive, selected []int) int {
	units := 0
	for _, i := range selected {
		units += directives[i].Units
	}
	return units
}

// emit prints the planning report: every directive as JSON, or bounded text
// that counts what it leaves out.
func emit(stdout, stderr io.Writer, result report, asJSON bool) int {
	if asJSON {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fmt.Fprintln(stderr, "failure_class=artifact failure_reason=artifact_error")
			return 11
		}
		fmt.Fprintf(stdout, "%s\n", data)
		return 0
	}
	lines := []string{fmt.Sprintf("[READS-AUDIT] directives=%d candidate=%d redundant=%d unobeyed=%d units=%d confined=%d", len(result.Directives),
		result.Counts[harnessplan.FindingCandidate], result.Counts[harnessplan.FindingRedundant], result.Counts[harnessplan.FindingUnobeyed], result.Units, result.ConfinedUnits)}
	size := len(lines[0]) + 1
	shown := 0
	for _, entry := range result.Directives {
		line := fmt.Sprintf("[READS] finding=%s file=%s path=%s files=%d", entry.Finding, entry.File, entry.Path, entry.Files)
		if entry.Finding == harnessplan.FindingCandidate {
			line += fmt.Sprintf(" units=%d rows=%d work_s=%d added=%d", entry.Units, entry.Rows, entry.EstimatedWorkMS/1000, entry.Added)
		}
		if entry.Unconfined != 0 {
			line += fmt.Sprintf(" unconfined=%d", entry.Unconfined)
		}
		if len(lines) >= maximumLines-1 || size+len(line)+1 > maximumBytes {
			break
		}
		lines = append(lines, line)
		size += len(line) + 1
		shown++
	}
	if omitted := len(result.Directives) - shown; omitted != 0 {
		lines = append(lines, fmt.Sprintf("[READS-OMITTED] directives=%d; JSON=1 lists every one", omitted))
	}
	fmt.Fprintln(stdout, strings.Join(lines, "\n"))
	return 0
}

// outcome is what an audit run's root says about its units.
type outcome struct {
	status string
	// units maps each unit to its rows; passed says which passed; refused
	// holds the checkout paths a unit's refusal names.
	units   map[string][]string
	passed  map[string]bool
	refused map[string]harnessruntime.Refusal
}

// readOutcome reads a finished audit run: its plan for each unit's rows, its
// unit results, and the refusals its unit logs report.
func readOutcome(runRoot string) (outcome, error) {
	result := outcome{status: "fail", units: map[string][]string{}, passed: map[string]bool{}}
	var plan struct {
		Graph struct {
			Units []struct {
				UnitID      string `json:"unit_id"`
				RowBindings []struct {
					RowID string `json:"row_id"`
				} `json:"row_bindings"`
			} `json:"units"`
		} `json:"graph"`
	}
	data, err := harnesslocal.ReadFile(filepath.Join(runRoot, "plan.json"), maximumPlan, false)
	if err != nil || json.Unmarshal(data, &plan) != nil {
		return result, errors.New("its plan is missing")
	}
	for _, unit := range plan.Graph.Units {
		rows := []string{}
		for _, binding := range unit.RowBindings {
			rows = append(rows, binding.RowID)
		}
		result.units[unit.UnitID] = rows
	}
	entries, err := os.ReadDir(filepath.Join(runRoot, "unit-results"))
	if err != nil {
		return result, errors.New("its unit results are missing")
	}
	for _, entry := range entries {
		data, err := harnesslocal.ReadFile(filepath.Join(runRoot, "unit-results", entry.Name()), 1<<20, false)
		var unit struct {
			UnitID string `json:"unit_id"`
			Status string `json:"status"`
		}
		if err == nil && json.Unmarshal(data, &unit) == nil && unit.Status == "passed" {
			result.passed[unit.UnitID] = true
		}
	}
	if result.refused, err = harnessruntime.Refusals(runRoot); err != nil {
		return result, err
	}
	var summary struct {
		Status string `json:"status"`
	}
	if data, err := harnesslocal.ReadFile(filepath.Join(runRoot, "run-summary.json"), 16<<20, false); err == nil && json.Unmarshal(data, &summary) == nil && summary.Status != "" {
		result.status = summary.Status
	}
	return result, nil
}

// verdict decides one of the paths a run left out. The path is unused when
// every unit that runs one of its rows passed. It is needed when such a unit
// was refused a file the path names, or was refused while no other path left
// out widens that unit: the path is then the only thing the unit lacked.
// Anything else decides nothing. It also counts the units so refused.
func (o outcome) verdict(position int, left []harnessplan.DirectiveEffect) (string, int) {
	effect := left[position]
	runs := func(candidate harnessplan.DirectiveEffect, rows []string) bool {
		return slices.ContainsFunc(rows, func(row string) bool { _, found := slices.BinarySearch(candidate.RowIDs, row); return found })
	}
	readers, failed := 0, 0
	for unit, rows := range o.units {
		if !runs(effect, rows) || o.passed[unit] {
			continue
		}
		failed++
		refusal, refused := o.refused[unit]
		named := slices.ContainsFunc(refusal.Paths, func(file string) bool {
			return file == effect.Path || strings.HasPrefix(file, strings.TrimSuffix(effect.Path, "/")+"/")
		})
		alone := !slices.ContainsFunc(left, func(other harnessplan.DirectiveEffect) bool {
			return other.Directive != effect.Directive && runs(other, rows)
		})
		if named || refused && alone {
			readers++
		}
	}
	switch {
	case readers != 0:
		return VerdictNeeded, readers
	case failed == 0:
		return VerdictUnused, 0
	}
	return VerdictInconclusive, 0
}

// roundID is the run root of an audit round: <base>-run, then <base>-run2
// and so on.
func roundID(base string, round int) string {
	if round == 1 {
		return base + "-run"
	}
	return fmt.Sprintf("%s-run%d", base, round)
}
