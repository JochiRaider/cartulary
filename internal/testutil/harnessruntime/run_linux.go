//go:build linux

package harnessruntime

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessadmission"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessplan"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessaccount"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessfixtures"
	"github.com/JochiRaider/cartulary/internal/testutil/harnesslocal"
	"github.com/JochiRaider/cartulary/internal/testutil/harnesssession"
	"github.com/JochiRaider/cartulary/internal/testutil/runcontext"
)

// RunResult keeps the published summary separate from resolved presentation inputs.
// Presentation never changes the graph's execution identity or evidence schema.
type RunResult struct {
	Summary    map[string]any
	JSONOutput bool
	// Unconfined says the run was a diagnostic one outside the read
	// boundary (TH-HARNESS-REQ-876).
	Unconfined        bool
	CleanupDiagnostic *harnesssession.CleanupDiagnostic
}

// Run accepts only ordinary graph selectors. The in-process Go planner owns
// their interpretation; no external executable plan or shell fragment exists.
// A top-level graph reports the dead runs it recovers before admitting work on
// stderr; nested graphs run inside an outer graph that already did so.
//
// The graph argument --fresh makes the rows a --rows selection names execute
// whatever the cache holds, as a stress repetition's rows do; harness tests
// that probe what running a row does (services it starts, evidence it
// writes) select their probe rows this way.
func Run(ctx context.Context, root, binary string, args, environment []string, stderr io.Writer) (*RunResult, int, error) {
	options := RunOptions{}
	selection := make([]string, 0, len(args))
	fresh := false
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--fresh":
			fresh = true
			continue
		case args[i] == "--rows" && i+1 < len(args):
			options.FreshRows = strings.Split(args[i+1], ",")
		}
		selection = append(selection, args[i])
	}
	if !fresh {
		options.FreshRows = nil
	} else if len(options.FreshRows) == 0 {
		return nil, 2, entryFailureAt("runtime_plan", failed("config", "usage_error"))
	}
	return RunWithOptions(ctx, root, binary, selection, environment, stderr, options)
}

// RunOptions are in-process launch choices that no public input carries.
type RunOptions struct {
	// FreshRows always execute: the cache bypasses lookup for every unit that
	// binds one of them, while other units reuse results as their cache mode
	// allows (TH-HARNESS-REQ-871).
	FreshRows []string
	// SuppressedReads are reads directive paths the plan leaves out of every
	// closure and so of every read boundary (the reads audit). Such a run
	// neither reads nor records the cache.
	SuppressedReads []harnessplan.Directive
}

// RunWithOptions is Run with in-process launch options.
func RunWithOptions(ctx context.Context, root, binary string, args, environment []string, stderr io.Writer, options RunOptions) (report *RunResult, code int, resultErr error) {
	env := map[string]string{}
	for _, entry := range environment {
		if k, v, ok := strings.Cut(entry, "="); ok {
			env[k] = v
		}
	}
	nested := env[nestedContextKey] != ""
	ctx, settleNested, err := joinNested(ctx, env[nestedContextKey])
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, 130, entryFailureAt("nested_lifecycle", err)
		}
		return nil, 2, entryFailureAt("nested_lifecycle", failed("config", "configuration_error"))
	}
	nestedClean := true
	defer func() { settleNested(nestedClean) }()
	delete(env, nestedContextKey)
	// Nested harness probes run from explicit selections only: a graph
	// beneath an aggregate run of the same repository stops before planning.
	repository, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, 2, entryFailureAt("nested_aggregate", failed("config", "configuration_error"))
	}
	if outer, err := enclosingAggregate(procTable{root: "/proc"}, os.Getpid(), filepath.Base(binary), repository); err != nil || outer != "" {
		if outer != "" {
			fmt.Fprintf(stderr, "[NESTED-REFUSED] enclosing_target=%s a graph cannot start inside an aggregate run of the same repository; nested harness probes are explicit-only rows of harness-contract presets\n", outer)
		}
		return nil, 2, entryFailureAt("nested_aggregate", failed("config", "configuration_error"))
	}
	mode := env["HARNESS_DIAGNOSTICS"]
	if mode == "" {
		mode = "off"
	}
	if mode != "off" && mode != "basic" && mode != "raw" {
		return nil, 2, entryFailureAt("diagnostic_mode", failed("config", "configuration_error"))
	}
	accountingParent, accountingErr := harnessaccount.ContainerParent()
	if accountingErr != nil {
		return nil, 2, entryFailureAt("accounting_membership", failed("config", "configuration_error"))
	}
	// An accounted run imposes its own cache mode over the command's inputs.
	imposedCacheMode := ""
	if env["HARNESS_ACCOUNTING"] == "required" || accountingParent != "" {
		if accountingParent == "" {
			return nil, 2, entryFailureAt("accounting_required_scope", failed("config", "configuration_error"))
		}
		if harnessaccount.VerifyRuntimeExecutable() != nil {
			return nil, 2, entryFailureAt("accounting_executable_identity", failed("config", "configuration_error"))
		}
		invocation, err := harnessaccount.InvocationRoot()
		if err != nil {
			return nil, 2, entryFailureAt("accounting_invocation_identity", failed("config", "configuration_error"))
		}
		runcontext.Context{InvocationRoot: invocation}.Apply(env)
		// Independent nested commands may deliberately clear the environment.
		// The fenced kernel membership proves the outer measurement policy;
		// ambient variables cannot opt a descendant out of that policy.
		if mode == "off" {
			mode = "basic"
		}
		env["HARNESS_DIAGNOSTICS"] = mode
		env["CARTULARY_HARNESS_CACHE_MODE"] = "off"
		imposedCacheMode = "off"
		// Every accounted container, including self-owned test fixtures, has an
		// exact owner finalizer. An unscoped auxiliary reaper is not admissible.
		env["TESTCONTAINERS_RYUK_DISABLED"] = "true"
	}
	diagnostics := newGraphObservation(mode != "off")
	if env["CARTULARY_TEST_RUN_ID"] == "" {
		runcontext.Context{RunID: fmt.Sprintf("%s-p%d", time.Now().UTC().Format("20060102T150405000Z"), os.Getpid())}.Apply(env)
	}
	plan, err := prepare(root, args, env, mode, imposedCacheMode, options.SuppressedReads)
	if err != nil {
		var lifecycle *failure
		if errors.As(err, &lifecycle) && lifecycle.Reason == "cleanup_error" {
			nestedClean = false
			return nil, 12, entryFailureAt("runtime_plan", err)
		}
		if errors.Is(err, context.Canceled) {
			return nil, 130, entryFailureAt("runtime_plan", err)
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, 13, entryFailureAt("runtime_plan", err)
		}
		return nil, 2, runtimePlanFailure(err)
	}
	// A stopped or killed run leaves its services and admission capacity
	// charged until its retained runtime is recovered. Settle every dead run of
	// this repository before this graph admits work.
	if !nested {
		harnessfixtures.RecoverDeadRuntimes(ctx, root, env, stderr)
	}
	// This is an externally measured preparation interval in the graph clock.
	// Compiler subphases have a different clock and are never fabricated as
	// exact graph-clock positions or added to canonical execution duration.
	diagnostics.mark("runtime_prepare")
	policy, err := readInstrumentationPolicy(root)
	if err != nil {
		return nil, 11, err
	}
	digest, err := semanticDigest(policy)
	if err != nil || digest != plan.facts.Manifest["instrumentation"].(map[string]any)["policy_digest"] {
		return nil, 11, errPlan
	}
	results := env["CARTULARY_TEST_RESULTS_DIR"]
	if results == "" {
		results = ".cartulary/test-results"
	}
	if !filepath.IsAbs(results) {
		results = filepath.Join(root, results)
	}
	runID := plan.facts.Manifest["run_id"].(string)
	runRoot := filepath.Join(results, runID)
	publication, err := newGraphPublication(plan, runRoot)
	if err != nil {
		return nil, 11, err
	}
	defer publication.Abort()
	diagnostics.mark("manifest_publication")
	runtime, err := harnesssession.NewRuntime(root, runRoot, runID, env["CARTULARY_HARNESS_SCRATCH_ROOT"])
	if err != nil {
		return nil, 11, err
	}
	defer runtime.ReleaseHandles()
	// Registered before the settlement defer below, the removal of this
	// invocation's Go temporary work runs after fixtures and units are closed.
	goTemp := ""
	if machineTemp := plan.unitEnvironment(env)["GO_TMP_DIR"]; machineTemp != "" {
		base := goTempBase(machineTemp)
		if base != machineTemp {
			// Dead invocations may remain under either root.
			reclaimGoTemp(machineTemp)
		}
		if goTemp, err = newGoTemp(base); err != nil {
			cleanupErr := runtime.Close()
			nestedClean = cleanupErr == nil
			return nil, 11, errors.Join(err, cleanupErr)
		}
		defer func() { _ = removeGoTemp(goTemp) }()
	}
	nestedClean = false
	admission := harnessadmission.DefaultRoot()
	// Admission's own transaction creates and validates this root. Collection
	// may start before the first transaction and waits for that existing owner.
	if err = diagnostics.start(binary, runRoot, admission, runtime, plan, policy, env, accountingParent != ""); err != nil {
		cleanupErr := runtime.Close()
		nestedClean = cleanupErr == nil
		return nil, 11, errors.Join(err, cleanupErr)
	}
	publication.Forbidden = runtime.ForbiddenValues
	child := plan.launchEnvironment(env)
	target := plan.facts.Manifest["target"].(string)
	delete(child, "CARTULARY_TEST_SERVICES_MODE")
	delete(child, "CARTULARY_TEST_SERVICES_SESSION_FILE")
	maps.Copy(child, runtime.Environment())
	// Units and fixtures receive this invocation's private Go temporary work
	// directory in place of the shared machine path.
	if goTemp != "" {
		child["GO_TMP_DIR"], child["GOTMPDIR"] = goTemp, goTemp
	}
	// The graph starts with no fixture consumers. A fixture lease supplies its
	// exact retained resource references when it extends this environment.
	maps.Copy(child, runcontext.ResourceDependencies(nil))
	runcontext.Context{ResultsDir: results, RunID: runID, Prepared: true}.Apply(child)
	// A nested graph cannot inherit its parent's event authority. Each launch
	// receives this publisher's complete-record prefix below.
	delete(child, "CARTULARY_HARNESS_UNIT_EVENT_PREFIX")
	delete(child, runcontext.ExecutionObservedName)
	delete(child, runcontext.RawOutputName)
	runcontext.Context{ExecutionObserved: mode != "off", RawOutput: mode == "raw"}.Apply(child)
	fixtureEnv := maps.Clone(child)
	services := map[string]bool{}
	for _, unit := range plan.facts.Graph.Units {
		for _, service := range unit.Services {
			services[service] = true
		}
	}
	// The shared physical owner acquires the union, never a fixed service pair.
	maps.Copy(fixtureEnv, runcontext.Services(slices.Sorted(maps.Keys(services))))
	maps.Copy(fixtureEnv, plan.facts.Bindings)
	declared := plan.facts.Manifest["declared_inputs"].(map[string]any)
	sources := strings.Fields(env["CARTULARY_MAKE_INPUT_SOURCES"])
	// Nested harness tools in a fixture resolve the command as Make passed
	// it, so the fixture's environment restores its selection inputs.
	for _, k := range []string{"AFFECTED", "CHANGES", "OPERATION", "OWNER", "ROWS", "SCOPE", "SUITE"} {
		if v, ok := declared[k].(string); ok {
			fixtureEnv[k] = v
			if k != "SCOPE" {
				next := []string{}
				for _, s := range sources {
					if !strings.HasPrefix(s, k+"=") {
						next = append(next, s)
					}
				}
				sources = append(next, k+"=cli")
			}
		}
	}
	maps.Copy(fixtureEnv, runcontext.InputSources(sources))
	var cleanupMu sync.Mutex
	var fixtureCleanupDiagnostic *harnesssession.CleanupDiagnostic
	cleanup := []cleanupRecord{}
	recordCleanup := func(r cleanupRecord) { cleanupMu.Lock(); defer cleanupMu.Unlock(); cleanup = append(cleanup, r) }
	production := harnessfixtures.NewProduction(harnessfixtures.ProductionOptions{BrowserLaneLimit: plan.facts.BrowserLaneLimit, Root: root, RunRoot: runRoot, Target: target, Runtime: runtime, Environment: fixtureEnv, ContainerProof: diagnostics.collector.containers}, harnessfixtures.Options{Cancelled: func() bool { return ctx.Err() != nil }, Observe: diagnostics.execution.fixture, Cleanup: func(r harnessfixtures.CleanupRecord) {
		v := cleanupRecord{Operation: r.Operation, UnitID: r.UnitID, LeaseID: r.LeaseID, Outcome: "completed", Cause: r.Err}
		if r.Err != nil {
			v.Outcome = "failed"
			v.Failure = cleanupFailureOf(r.Err)
			cleanupMu.Lock()
			if fixtureCleanupDiagnostic == nil {
				fixtureCleanupDiagnostic = harnesssession.DescribeCleanupFailure(harnesssession.AtCleanupStage(r.Operation, r.Err))
			}
			cleanupMu.Unlock()
		}
		recordCleanup(v)
	}})
	fixtures := &nativeFixtures{production: production}
	finalized, scanned := false, false
	var primary *failure
	secrets := []string{}
	var runtimeCloseErr error
	var runtimeUnresolved bool
	closeRuntime := func(unresolved bool) (closeErr error) {
		defer func() { runtimeCloseErr = closeErr }()
		diagnostics.execution.capture()
		var secretErr error
		secrets, secretErr = runtime.ForbiddenValues()
		resources, err := runtime.Resources(4096)
		unresolved = unresolved || err != nil || len(resources) > 0
		runtimeUnresolved = unresolved
		if unresolved {
			return errors.Join(err, secretErr, runtime.PreserveRecovery())
		}
		return errors.Join(secretErr, runtime.Close())
	}
	defer func() {
		secondary := []error{}
		if !finalized {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			e := production.Close(cleanupCtx)
			cancel()
			secondary = append(secondary, e, closeRuntime(fixtures.Unresolved()))
			finalized = true
		}
		if !scanned {
			secondary = append(secondary, diagnostics.scan(secrets))
		}
		diagnostics.wrapper.Complete()
		// closeRuntime captured ownership before closing its descriptors. A
		// post-close Resources query would mistake EBADF for unresolved work.
		nestedClean = runtimeCloseErr == nil && !runtimeUnresolved
		cleanupMu.Lock()
		for _, record := range cleanup {
			nestedClean = nestedClean && record.Outcome == "completed"
		}
		cleanupMu.Unlock()
		if e := errors.Join(secondary...); e != nil {
			resultErr = errors.Join(resultErr, e)
			if primary != nil {
				resultErr = errors.Join(primary, resultErr)
			}
			if code == 0 {
				code = failureExitCode(failureOf(e), "")
			}
		}
		if report != nil {
			cleanupMu.Lock()
			report.CleanupDiagnostic = fixtureCleanupDiagnostic
			cleanupMu.Unlock()
			if report.CleanupDiagnostic == nil {
				report.CleanupDiagnostic = harnesssession.DescribeCleanupFailure(runtimeCloseErr)
			}
		}
	}()
	cache := newNativeCache(plan, root, runRoot)
	defer cache.Close()
	for _, row := range options.FreshRows {
		cache.fresh[row] = true
	}
	commands := map[string]string{}
	for _, unit := range plan.facts.Graph.Units {
		commands[unit.Command.Environment["CARTULARY_TEST_TARGET"]] = plan.facts.Manifest["command_id"].(string)
	}
	for name, projection := range plan.facts.Projections {
		commands[name] = projection.CommandID
	}
	boundary, err := newReadBoundary(plan.source, binary, root, results)
	if err != nil {
		fmt.Fprintf(stderr, "[READ-BOUNDARY] unavailable: %v; cache-eligible units run inside a Landlock read boundary (Linux 5.13 or later, Landlock enabled)\n", err)
		return nil, 4, failed("config", "configuration_error")
	}
	processes := processRunner{Root: root, Environment: child, Commands: commands, Boundary: boundary, RegisterSecret: runtime.RegisterSecret, RetireProducers: runtime.RetireDetailProducers, FailureScope: func(identity map[string]any) (failureScope, error) {
		return createFailureScope(runtime.Directory, identity)
	}, Observe: diagnostics.execution.launch}
	var parent *string
	if v, ok := env["CARTULARY_HOST_ADMISSION_LEASE"]; ok {
		if !regexp.MustCompile(`^[a-f0-9]{32}$`).MatchString(v) {
			return nil, 4, failed("infra", "resource_conflict")
		}
		parent = &v
	}
	diagnostics.canonicalEpoch = monotonicNS()
	diagnostics.mark("runtime_prepare")
	requirements := []harnessfixtures.WorkRequirement{}
	for _, unit := range plan.facts.Graph.Units {
		requirements = append(requirements, workRequirement(unit))
	}
	production.ConfigureAdmission(admission, parent, plan.facts.Capacities)
	if err := production.RegisterConsumers(requirements); err != nil {
		return nil, 4, err
	}

	graphNow := func() time.Duration { return time.Duration(monotonicNS() - diagnostics.canonicalEpoch) }
	pressure := newPressureRing(graphNow)
	pressureCtx, stopPressure := context.WithCancel(ctx)
	defer stopPressure()
	go pressure.run(pressureCtx)
	publication.Pressure = pressure
	// Units that build a sandbox of their own are held to their closures by
	// the inputs that sandbox binds (G120).
	attested := plan.attested()
	ports := enginePorts{ConsumerTerminal: production.ConsumerTerminal, Now: graphNow, Execute: func(ctx context.Context, r executionRequest) unitResult {
		artifact := filepath.Join(runRoot, "unit-artifacts", safeUnitName.ReplaceAllString(r.Unit.ID, "-"))
		d, err := harnesslocal.PrivateDirectory(artifact)
		if err != nil {
			return unitResult{Status: "failed", ExitCode: 11, Failure: failed("artifact", "artifact_error")}
		}
		d.Close()
		r.Environment = maps.Clone(r.Environment)
		if r.Environment == nil {
			r.Environment = map[string]string{}
		}
		// The unit's processes append what they did to its execution record,
		// which is folded when the process ends (execution_record_linux.go).
		if d, err = harnesslocal.PrivateDirectory(filepath.Join(runRoot, unitExecutionDirectory)); err != nil {
			return unitResult{Status: "failed", ExitCode: 11, Failure: failed("artifact", "artifact_error")}
		}
		d.Close()
		runcontext.Context{WorkUnit: r.Unit.ID, ArtifactDir: artifact}.Apply(r.Environment)
		r.Environment[executionRecordName] = unitExecutionFacts(runRoot, r.Unit.ID)
		prefix, err := publication.Prefix()
		if err != nil {
			return unitResult{Status: "failed", ExitCode: 11, Failure: failed("artifact", "artifact_error")}
		}
		r.Environment["CARTULARY_HARNESS_UNIT_EVENT_PREFIX"] = prefix
		launched := time.Now()
		result := processes.Execute(ctx, r)
		foldUnitExecution(runRoot, r.Unit.ID, launched)
		if closure, ok := attested[r.Unit.ID]; ok {
			result = attest(result, artifact, r.Unit.ID, closure)
		}
		return result
	}, Fixtures: fixtures, Cache: cache, Admit: func(ctx context.Context, u unit) (*hostLease, error) {
		if diagnostics.enabled {
			ctx = harnessadmission.WithObservation(ctx, u.ID, func() float64 { return float64(monotonicNS()-diagnostics.canonicalEpoch) / 1e6 }, diagnostics.execution.admission)
		}
		lease, err := nativeAdmission(plan.facts.Capacities, parent, admission, production)(ctx, u)
		// A unit failure carries only its class and reason; name the deficit
		// that no live owner can relieve for the operator.
		var blocked *harnessadmission.Unsatisfiable
		if errors.As(err, &blocked) {
			fmt.Fprintf(stderr, "[ADMISSION-UNSATISFIABLE] unit=%s %v\n", u.ID, blocked)
		}
		return lease, err
	}, Admission: newNativeAdmissionPort(ctx, admission, production, func(ctx context.Context, unitID string) context.Context {
		if diagnostics.enabled {
			return harnessadmission.WithObservation(ctx, unitID, func() float64 { return float64(monotonicNS()-diagnostics.canonicalEpoch) / 1e6 }, diagnostics.execution.admission)
		}
		return ctx
	}), Terminal: publication.Terminal,
		Cleanup: recordCleanup, CleanupServices: production.Close, Finalize: func(_ context.Context, unresolved bool, _ []cleanupRecord) error {
			err := closeRuntime(unresolved)
			finalized = true
			return err
		}, ContractEvidence: func() (map[string]any, *failure) { return collateContractEvidence(runRoot) },
		Pause: diagnostics.pause, Resume: diagnostics.resume, Observe: diagnostics.live.update,
		Event: func(event map[string]any) error {
			if seq, ok := event["seq"].(int64); ok {
				diagnostics.live.transition(seq)
			}
			if event["event"] == "run_completed" {
				diagnostics.mark("canonical_execution_reference")
			}
			return publication.Event(event)
		}}
	// What the run executes on is read now and published with the run's
	// evidence (run_environment_linux.go).
	environmentRecord := startRunEnvironment(ctx, root, results, goTemp)
	result, err := executeGraph(ctx, plan, ports)
	environmentRecord.publish(runRoot)
	primary = result.Failure
	if err != nil {
		if primary != nil {
			return nil, failureExitCode(primary, ""), errors.Join(primary, err)
		}
		return nil, failureExitCode(failureOf(err), ""), err
	}
	cleanupMu.Lock()
	result.Cleanup = append([]cleanupRecord{}, cleanup...)
	cleanupMu.Unlock()
	summary, err := publication.Finish(result)
	if err != nil {
		if primary != nil {
			return nil, failureExitCode(primary, ""), errors.Join(primary, err)
		}
		return nil, 11, err
	}
	report = &RunResult{Summary: summary, JSONOutput: declared["JSON"] == "1", Unconfined: plan.facts.Manifest["read_boundary"] == "off"}
	diagnostics.mark("evidence_publication")
	scanned = true
	err = errors.Join(checkRunRootLayout(runRoot, plan), diagnostics.scan(secrets))
	if result.Status != "passed" {
		code = failureExitCode(result.Failure, "")
		if summary["status"] == "cancelled" {
			code = 130
		}
	}
	if err != nil {
		if code == 0 {
			code = failureExitCode(failureOf(err), "")
		}
		if result.Failure != nil {
			err = errors.Join(result.Failure, err)
		}
		return report, code, err
	}
	return report, code, nil
}
