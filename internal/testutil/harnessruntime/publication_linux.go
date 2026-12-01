//go:build linux

package harnessruntime

import (
	"encoding/json"
	"errors"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessplan"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/harnessredact"
	"github.com/JochiRaider/cartulary/internal/testutil/harnesslocal"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessrows"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessschema"
	"github.com/JochiRaider/cartulary/internal/testutil/harnesssession"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnesscleanupresults"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessrowresult"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessrunmanifest"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessrunsummary"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessservicefailurediagnostic"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnesstargetsummary"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessuniteventprefix"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessunitresult"
)

type graphPublication struct {
	mu        sync.Mutex
	plan      *Plan
	root      string
	facts     *canonicalFacts
	events    *harnesslocal.Stream
	Forbidden func() ([]string, error)
	// Pressure is the graph's host pressure ring; a failed unit retains its
	// window beside its logs (TH-HARNESS-REQ-870).
	Pressure *pressureRing
	closed   bool
	// remembered is the last list Forbidden gave Terminal. Finish redacts
	// the logs of units that never reached Terminal with it, since the suite
	// runtime that answers Forbidden has closed by then.
	rememberMu sync.Mutex
	remembered []string
}

func (p *graphPublication) remember(forbidden []string) {
	p.rememberMu.Lock()
	defer p.rememberMu.Unlock()
	p.remembered = slices.Clone(forbidden)
}

func (p *graphPublication) recalled() ([]string, bool) {
	p.rememberMu.Lock()
	defer p.rememberMu.Unlock()
	return slices.Clone(p.remembered), p.remembered != nil
}

func newGraphPublication(plan *Plan, runRoot string) (*graphPublication, error) {
	directory, err := harnesslocal.PrivateDirectory(runRoot)
	if err != nil {
		return nil, err
	}
	defer directory.Close()
	manifest, err := documentBytes(harnessrunmanifest.ID, plan.facts.Manifest)
	if err != nil {
		return nil, err
	}
	if err := harnesslocal.PublishNew(filepath.Join(runRoot, "run-manifest.json"), append(manifest, '\n')); err != nil {
		return nil, err
	}
	if err := writeEvidence(runRoot, planDocument, harnessplan.PlanSchema, plan.source, false); err != nil {
		return nil, err
	}
	stream, err := harnesslocal.NewStream(filepath.Join(runRoot, "unit-events.ndjson"), 64*1024)
	if err != nil {
		return nil, err
	}
	return &graphPublication{plan: plan, root: runRoot, facts: newCanonicalFacts(plan), events: stream}, nil
}
func (p *graphPublication) Event(record map[string]any) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return harnesslocal.ErrUnsafe
	}
	if err := p.facts.consume(record); err != nil {
		return err
	}
	// Terminal facts are published before dependent finalizers become eligible,
	// including units that never reached the worker's Terminal callback.
	if id, ok := record["unit_id"].(string); ok {
		if terminal, ok := p.facts.terminals[id]; ok && terminal.seq == p.facts.seq {
			if err := p.publishRows(p.facts.byID[id], terminal); err != nil {
				return err
			}
			if err := p.publishPrelaunchUnit(p.facts.byID[id], terminal); err != nil {
				return err
			}
		}
	}
	bytes, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return p.events.Write(append(bytes, '\n'))
}

// Admission/acquisition failures and dependency skips do not reach Terminal.
// Their unit projection must accompany the canonical terminal event so that
// dependent finalizers can read it before whole-invocation publication.
func (p *graphPublication) publishPrelaunchUnit(u unit, terminal canonicalTerminal) error {
	if terminal.status == "passed" {
		return nil
	}
	for _, phase := range p.facts.phases {
		if phase.unit == u.ID && phase.phase == "runner" {
			return nil
		}
	}
	_, started := p.facts.starts[u.ID]
	r := unitResult{Status: terminal.status, Failure: terminal.failure, ExitCode: failureExitCode(terminal.failure, "")}
	return p.writeUnit(u, r, started, false)
}

func (p *graphPublication) publishRows(u unit, terminal canonicalTerminal) error {
	_, started := p.facts.starts[u.ID]
	for _, row := range u.Rows {
		relative := "rows/" + row.ID + ".json"
		bytes, err := harnesslocal.ReadFile(filepath.Join(p.root, relative), 1024*1024, false)
		if err == nil {
			value, err := harnessschema.Decode(bytes)
			if err != nil || harnessschema.Validate(harnessrowresult.ID, value) != nil {
				return errCanonical
			}
			result := value.(map[string]any)
			if result["row_id"] != row.ID || result["runner"] != row.Runner {
				return errCanonical
			}
			// Unstarted work cannot have runner evidence except a validated cache
			// hit. Started work may have completed some rows before later failure.
			if !started && !(p.facts.hits[u.ID] && terminal.status == "passed") {
				return errCanonical
			}
			if terminal.status == "passed" && result["terminal_state"] != "passed" && result["terminal_state"] != "skipped_authorized" {
				return errCanonical
			}
			continue
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if terminal.status == "passed" {
			return errCanonical
		}
		state := "infrastructure_failed"
		failure := terminal.failure
		if failure == nil || failure.Class == "product" || failure.Class == "security" {
			// The scheduler has no per-row assertion result to attribute.
			failure = failed("artifact", "artifact_error")
		}
		if terminal.status == "skipped" {
			state, failure = "skipped_dependency", failed("harness", "dependency_failure")
		} else if terminal.status == "cancelled" {
			state, failure = "cancelled", failed("interrupted", "cancelled_or_interrupted")
		}
		// A missing runner record has no observed row-execution duration. Its
		// equal timestamps denote terminal publication, not invented execution.
		stamp := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
		value := map[string]any{"schema_id": harnessrowresult.ID, "row_id": row.ID, "runner": row.Runner,
			"terminal_state": state, "duration_ms": 0, "wall_duration_ms": 0, "exit_code": failureExitCode(failure, ""),
			"failure_class": failure.Class, "failure_reason": failure.Reason, "failure_diagnostic": nil, "started_at": stamp, "finished_at": stamp}
		if len(failure.ServiceRefs) > 0 {
			value["failure_diagnostic"] = map[string]any{"schema_id": harnessservicefailurediagnostic.ID, "service_scope_refs": failure.ServiceRefs}
		}
		if err := writeEvidence(p.root, relative, harnessrowresult.ID, value, false); err != nil {
			return err
		}
	}
	return nil
}
func (p *graphPublication) Prefix() (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return "", harnesslocal.ErrUnsafe
	}
	prefix, err := p.events.Prefix()
	if err != nil {
		return "", err
	}
	data, err := documentBytes(harnessuniteventprefix.ID, map[string]any{
		"schema_id": harnessuniteventprefix.ID, "run_id": p.plan.facts.Manifest["run_id"],
		"file": prefix.File, "device": prefix.Device, "inode": prefix.Inode,
		"byte_length": prefix.ByteLength, "last_seq": p.facts.seq,
	})
	return string(data), err
}
func writeEvidence(root, relative, schema string, value any, replace bool) error {
	if !safeRelative(relative) {
		return harnesslocal.ErrUnsafe
	}
	directory, err := harnesslocal.PrivateDirectory(filepath.Dir(filepath.Join(root, relative)))
	if err != nil {
		return err
	}
	directory.Close()
	bytes, err := documentBytes(schema, value)
	if err != nil {
		return err
	}
	bytes = append(bytes, '\n')
	if replace {
		return harnesslocal.ReplaceFile(filepath.Join(root, relative), bytes)
	}
	return harnesslocal.PublishNew(filepath.Join(root, relative), bytes)
}

var safeUnitName = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

// redactDiagnostic replaces registered secrets, then applies the shared
// manifest-owned harness rules, so retained unit logs pass the scan.
func redactDiagnostic(bytes []byte, forbidden []string) []byte {
	if len(bytes) > 64*1024 {
		bytes = bytes[len(bytes)-64*1024:]
	}
	text := string(bytes)
	for _, secret := range forbidden {
		if len(secret) >= 8 {
			text = strings.ReplaceAll(text, secret, harnessredact.Marker)
		}
	}
	return []byte(harnessredact.String(text))
}
func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
func unitDocument(u unit, r unitResult, evidence []string, executed bool, itemsRun []string) map[string]any {
	var class, reason, code any
	if r.Failure != nil {
		class = r.Failure.Class
		reason = r.Failure.Reason
	}
	if executed && r.Signal == "" {
		code = r.ExitCode
	}
	missing := r.MissingOutputs
	if missing == nil {
		missing = []string{}
	}
	return map[string]any{"schema_id": harnessunitresult.ID, "unit_id": u.ID, "semantic_digest": u.Digest, "status": r.Status, "exit_code": code, "signal": nullableString(r.Signal), "failure_class": class, "failure_reason": reason, "evidence_outputs": evidence, "missing_outputs": missing, "items_run": itemsRun}
}
func (p *graphPublication) Terminal(u unit, r *unitResult) error {
	if p.closed {
		return harnesslocal.ErrUnsafe
	}
	forbidden := []string{}
	if p.Forbidden != nil {
		var err error
		forbidden, err = p.Forbidden()
		if err != nil {
			return err
		}
	}
	p.remember(forbidden)
	if r.GoRows != nil {
		if err := p.publishGoRows(u, r); err != nil {
			return err
		}
	}
	logRoot := filepath.Join(p.root, "unit-logs", safeUnitName.ReplaceAllString(u.ID, "-"))
	directory, err := harnesslocal.PrivateDirectory(logRoot)
	if err != nil {
		return err
	}
	directory.Close()
	for name, bytes := range map[string][]byte{"stdout.log": r.Stdout, "stderr.log": r.Stderr} {
		if err := harnesslocal.ReplaceFile(filepath.Join(logRoot, name), redactDiagnostic(bytes, forbidden)); err != nil {
			return err
		}
	}
	// Raw output tails are no longer needed once bounded redacted logs exist.
	r.Stdout = nil
	r.Stderr = nil
	if r.Status == "failed" && p.Pressure != nil {
		// Diagnostic only: a window that cannot be written leaves the
		// unit's outcome and evidence unchanged.
		_ = p.Pressure.writeWindow(logRoot, u.ID, r.AdmittedAt)
	}
	if r.Status == "passed" {
		for _, relative := range u.Evidence {
			if strings.HasPrefix(relative, "unit-results/") {
				continue
			}
			if !safeRelative(relative) {
				return harnesslocal.ErrUnsafe
			}
			if err := checkRegularEvidence(filepath.Join(p.root, relative)); err != nil {
				r.MissingOutputs = append(r.MissingOutputs, relative)
			}
		}
		if len(r.MissingOutputs) > 0 {
			r.Status = "failed"
			r.Failure = failed("artifact", "artifact_error")
			r.ExitCode = 11
		}
	}
	return p.writeUnit(u, *r, true, true)
}

// publishGoRows writes a Go unit's row results and, under basic execution
// diagnostics, its test durations. Durations are diagnostic: one that cannot
// be written is reported in the unit's log and changes nothing else.
func (p *graphPublication) publishGoRows(u unit, r *unitResult) error {
	settled := r.GoRows
	stamp := func(at time.Time) string { return at.UTC().Format("2006-01-02T15:04:05.000Z") }
	for _, outcome := range settled.Outcomes {
		var diagnostic any
		if outcome.Diagnostic != nil {
			diagnostic = outcome.Diagnostic
		}
		value := map[string]any{"schema_id": harnessrowresult.ID, "row_id": outcome.RowID, "runner": "go",
			"terminal_state": outcome.TerminalState, "duration_ms": outcome.DurationMS, "exit_code": outcome.ExitCode,
			"failure_class": nullableString(outcome.FailureClass), "failure_reason": nullableString(outcome.FailureReason), "failure_diagnostic": diagnostic,
			"started_at": stamp(settled.Started), "finished_at": stamp(settled.Finished), "wall_duration_ms": max(0, settled.Finished.Sub(settled.Started).Milliseconds())}
		if err := writeEvidence(p.root, "rows/"+outcome.RowID+".json", harnessrowresult.ID, value, true); err != nil {
			return err
		}
	}
	if settled.Durations != nil {
		document := harnessrows.NewDurationsDocument(u.ID, []harnessrows.Durations{*settled.Durations}, harnessredact.String)
		if err := writeEvidence(p.root, "unit-logs/row-"+slices.Min(rowIDs(u))+"/go-test-durations.json", harnessrows.DurationsSchema, document, true); err != nil {
			r.Stderr = append(r.Stderr, "go test durations unavailable (diagnostic_write_failed)\n"...)
		}
	}
	return nil
}
func (p *graphPublication) writeUnit(u unit, r unitResult, executed, replace bool) error {
	evidence := slices.Clone(u.Evidence)
	evidence = append(evidence, serviceReferences(r)...)
	// A runner names its logs for the first row it ran, which is not the
	// unit's first when the cache replayed that row's item (G115).
	for _, id := range rowIDs(u) {
		for _, name := range []string{"runner.json", "vitest-failure-details.json"} {
			relative := "unit-logs/row-" + id + "/" + name
			if info, err := os.Lstat(filepath.Join(p.root, relative)); err == nil && info.Mode().IsRegular() {
				evidence = append(evidence, relative)
			}
		}
	}
	slices.Sort(evidence)
	evidence = slices.Compact(evidence)
	for _, relative := range u.Evidence {
		if strings.HasPrefix(relative, "unit-results/") {
			return writeEvidence(p.root, relative, harnessunitresult.ID, unitDocument(u, r, evidence, executed, p.plan.itemsRun(u.ID, r.Cache, executed)), replace)
		}
	}
	return errCanonical
}

var serviceScopeReference = regexp.MustCompile(`^_shared/test-services/[A-Za-z0-9][A-Za-z0-9._-]*/service-scope\.json$`)

func serviceReferences(r unitResult) []string {
	refs := []string{}
	if r.Failure != nil {
		refs = append(refs, r.Failure.ServiceRefs...)
	}
	for _, ref := range r.ArtifactRefs {
		if serviceScopeReference.MatchString(ref) {
			refs = append(refs, ref)
		}
	}
	return refs
}
func statusForSelection(selected []string, states map[string]string) string {
	status := "pass"
	for _, id := range selected {
		switch states[id] {
		case "cancelled":
			return "cancelled"
		case "failed":
			status = "fail"
		case "skipped":
			if status == "pass" {
				status = "skipped"
			}
		}
	}
	return status
}
func (p *graphPublication) Finish(result graphResult) (map[string]any, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, harnesslocal.ErrUnsafe
	}
	p.closed = true
	if err := p.facts.validate(); err != nil {
		_ = p.events.Abort()
		return nil, err
	}
	if p.facts.finalMS != result.DurationMS {
		_ = p.events.Abort()
		return nil, errCanonical
	}
	if err := p.events.Close(); err != nil {
		return nil, err
	}
	for _, u := range p.plan.facts.Graph.Units {
		r, ok := result.Units[u.ID]
		if !ok {
			return nil, errCanonical
		}
		_, executed := p.facts.starts[u.ID]
		// A unit that never reached Terminal (not launched, or failed in
		// admission or fixture acquisition) keeps what the runtime said of
		// it: its logs hold that, and nothing else.
		logRoot := filepath.Join(p.root, "unit-logs", safeUnitName.ReplaceAllString(u.ID, "-"))
		if _, err := os.Lstat(filepath.Join(logRoot, "stderr.log")); errors.Is(err, os.ErrNotExist) {
			directory, err := harnesslocal.PrivateDirectory(logRoot)
			if err != nil {
				return nil, err
			}
			directory.Close()
			// With no list to redact with, what the runtime said is left out.
			forbidden, known := p.recalled()
			if !known && p.Forbidden == nil {
				forbidden, known = []string{}, true
			}
			for name, bytes := range map[string][]byte{"stdout.log": r.Stdout, "stderr.log": r.Stderr} {
				if !known {
					bytes = nil
				}
				if err := harnesslocal.PublishNew(filepath.Join(logRoot, name), redactDiagnostic(bytes, forbidden)); err != nil {
					return nil, err
				}
			}
		}
		if err := p.writeUnit(u, r, executed, true); err != nil {
			return nil, err
		}
	}
	cleanup := []map[string]any{}
	for i, r := range result.Cleanup {
		failures := []map[string]any{}
		var class, reason any
		var diagnostic *harnesssession.CleanupDiagnostic
		if r.Failure != nil {
			cause := r.Cause
			if cause == nil {
				cause = r.Failure
			}
			diagnostic = harnesssession.DescribeCleanupFailure(harnesssession.AtCleanupStage(r.Operation, cause))
			class = r.Failure.Class
			reason = r.Failure.Reason
			failures = append(failures, failureFields(r.Failure))
		}
		cleanup = append(cleanup, map[string]any{"sequence": i + 1, "operation": r.Operation, "unit_id": nullableString(r.UnitID), "fixture_lease_id": nullableString(r.LeaseID), "outcome": r.Outcome, "failure_class": class, "failure_reason": reason, "failures": failures, "artifact_refs": []string{}, "diagnostic": diagnostic})
	}
	if err := writeEvidence(p.root, "cleanup-results.json", harnesscleanupresults.ID, map[string]any{"schema_id": harnesscleanupresults.ID, "run_id": p.plan.facts.Manifest["run_id"], "results": cleanup}, true); err != nil {
		return nil, err
	}
	projectionNames := []string{}
	for name := range p.plan.facts.Projections {
		projectionNames = append(projectionNames, name)
	}
	slices.Sort(projectionNames)
	for _, name := range projectionNames {
		projection := p.plan.facts.Projections[name]
		selected := projection.Units
		set := map[string]bool{}
		for _, id := range selected {
			set[id] = true
		}
		children := []string{}
		childUnits := map[string]bool{}
		for _, child := range projectionNames {
			if child == name {
				continue
			}
			contained := true
			for _, id := range p.plan.facts.Projections[child].Units {
				contained = contained && set[id]
			}
			if contained {
				children = append(children, child)
				for _, id := range p.plan.facts.Projections[child].Units {
					childUnits[id] = true
				}
			}
		}
		inclusive, exclusive := []timeInterval{}, []timeInterval{}
		evidence, outputs := []string{}, []string{}
		failures := []*failure{}
		for _, id := range selected {
			inclusive = append(inclusive, p.facts.interval(id))
			if !childUnits[id] {
				exclusive = append(exclusive, p.facts.interval(id))
			}
			u := p.facts.byID[id]
			evidence = append(evidence, u.Evidence...)
			evidence = append(evidence, serviceReferences(result.Units[id])...)
			for _, output := range u.Evidence {
				if !strings.HasPrefix(output, "unit-results/") {
					outputs = append(outputs, output)
				}
			}
			if f := p.facts.terminals[id].failure; f != nil {
				failures = append(failures, f)
			}
		}
		slices.Sort(evidence)
		evidence = slices.Compact(evidence)
		slices.Sort(outputs)
		outputs = slices.Compact(outputs)
		digest, err := semanticDigest(map[string]any{"target": name, "evidence_outputs": outputs})
		if err != nil {
			return nil, err
		}
		_, critical := p.facts.criticalPath(selected)
		duration := intervalUnion(inclusive)
		var class, reason any
		if f := primaryFailure(failures); f != nil {
			class = f.Class
			reason = f.Reason
		}
		summary := map[string]any{"schema_id": harnesstargetsummary.ID, "target": name, "command_id": projection.CommandID, "status": statusForSelection(selected, result.States), "failure_class": class, "failure_reason": reason, "workload_digest": digest, "unit_ids": selected, "inclusive_wall_ms": duration, "exclusive_wall_ms": intervalUnion(exclusive), "actual_dependency_critical_path_ms": critical, "timing_accounting": p.facts.timing(selected, duration, false), "children": children, "evidence_refs": evidence}
		if err := writeEvidence(p.root, "target-summaries/"+name+".json", harnesstargetsummary.ID, summary, false); err != nil {
			return nil, err
		}
	}
	counts := map[string]int{"total": len(p.plan.facts.Graph.Units), "passed": 0, "failed": 0, "skipped": 0, "cancelled": 0}
	ids, refs := []string{}, []string{"run-manifest.json", planDocument, "unit-events.ndjson", "cleanup-results.json"}
	for _, u := range p.plan.facts.Graph.Units {
		ids = append(ids, u.ID)
		counts[result.States[u.ID]]++
		refs = append(refs, serviceReferences(result.Units[u.ID])...)
	}
	for _, name := range projectionNames {
		refs = append(refs, "target-summaries/"+name+".json")
	}
	leaseRoot := filepath.Join(p.root, "_shared/fixture-leases")
	if directory, err := harnesslocal.OpenDirectory(leaseRoot, true); err == nil {
		entries, err := directory.ReadDir(-1)
		directory.Close()
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), ".json") {
				refs = append(refs, "_shared/fixture-leases/"+entry.Name())
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	slices.Sort(refs)
	refs = slices.Compact(refs)
	critical, duration := p.facts.criticalPath(ids)
	timing := p.facts.timing(ids, result.DurationMS, true)
	var total int64
	for _, key := range []string{"setup_ms", "fixture_ms", "execution_ms", "collation_ms", "wrapper_ms", "unattributed_ms"} {
		total += timing[key]
	}
	if total != result.DurationMS {
		return nil, errCanonical
	}
	var class, reason any
	if result.Failure != nil {
		class = result.Failure.Class
		reason = result.Failure.Reason
	}
	status := "pass"
	if result.Status != "passed" {
		status = "fail"
	}
	if counts["cancelled"] > 0 {
		status = "cancelled"
	}
	contract := result.ContractEvidence
	if contract == nil {
		contract, _ = collateContractEvidence(p.root)
	}
	summary := map[string]any{"schema_id": harnessrunsummary.ID, "run_id": p.plan.facts.Manifest["run_id"], "target": p.plan.facts.Manifest["target"], "status": status, "failure_class": class, "failure_reason": reason, "unit_counts": counts, "wall_duration_ms": result.DurationMS, "critical_path": critical, "actual_dependency_critical_path_ms": duration, "timing_accounting": timing, "resource_pressure": p.facts.pressure(), "cache": p.facts.cache, "contract_evidence": contract, "artifact_refs": refs}
	// A service that needed more than one start attempt is counted where
	// the run's status is read (TH-HARNESS-REQ-878); a run with none carries
	// no section.
	if startups := collateServiceStartups(p.root); startups != nil {
		summary["service_startups"] = startups
	}
	if err := writeEvidence(p.root, "run-summary.json", harnessrunsummary.ID, summary, false); err != nil {
		return nil, err
	}
	return summary, nil
}
func (p *graphPublication) Abort() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	p.closed = true
	return p.events.Abort()
}
