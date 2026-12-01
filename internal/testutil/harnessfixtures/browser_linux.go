//go:build linux

package harnessfixtures

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/browserbinding"
	"github.com/JochiRaider/cartulary/internal/testutil/browserpki"
	"github.com/JochiRaider/cartulary/internal/testutil/harnesslocal"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessschema"
	"github.com/JochiRaider/cartulary/internal/testutil/harnesssession"
	"github.com/JochiRaider/cartulary/internal/testutil/runcontext"
)

func (p ProductionOptions) browserOperation(ctx context.Context, operation string, args []string, environment map[string]string) (map[string]any, error) {
	return p.physicalOperation(ctx, "fixture-lifecycle.mjs", operation, args, environment)
}
func (p ProductionOptions) physicalOperation(ctx context.Context, script, operation string, args []string, environment map[string]string) (value map[string]any, resultErr error) {
	defer func() { resultErr = harnesssession.AtCleanupStage("physical_command", resultErr) }()
	node := p.Environment["NODE_BIN"]
	if node == "" {
		return nil, &Failure{Class: "config", Reason: "configuration_error"}
	}
	result, err := p.command()(ctx, node, append([]string{filepath.Join(p.Root, "tools/harness/browser", script), operation}, args...), environment)
	if err != nil {
		if diagnostic := harnesssession.DecodeCleanupDiagnostic(result.Stderr); diagnostic != nil {
			err = errors.Join(err, diagnostic)
		}
		if value, decodeErr := harnessschema.Decode(result.Stdout); decodeErr == nil {
			if failure, ok := value.(map[string]any); ok && len(failure) == 2 {
				class, cok := failure["failure_class"].(string)
				reason, rok := failure["failure_reason"].(string)
				if cok && rok {
					return nil, &Failure{Class: class, Reason: reason, Cause: err}
				}
			}
		}
		if result.Exit == 11 {
			return nil, artifactFailure(err)
		}
		return nil, fixtureFailure(err)
	}
	decoded, err := harnessschema.Decode(result.Stdout)
	if err != nil {
		return nil, artifactFailure(err)
	}
	object, ok := decoded.(map[string]any)
	if !ok {
		return nil, artifactFailure(harnesslocal.ErrUnsafe)
	}
	return object, nil
}

type browserProvider struct {
	trust               browserpki.Owner
	options             ProductionOptions
	services            func(context.Context, Request) (*Suite, error)
	releaseServices     func(context.Context, Request) error
	mu                  sync.Mutex
	allocations, clones map[string]int
}

func (b *browserProvider) Close(context.Context) error { return nil }
func (b *browserProvider) Acquire(ctx context.Context, request Request) (allocation *Allocation, result error) {
	p := b.options
	profiled := request.FixtureProfile != "" || request.SnapshotKey != "" || request.BuilderUnit != ""
	if profiled && (request.FixtureProfile == "" || request.SnapshotKey == "" || request.BuilderUnit == "" || request.RowID == "" || request.PredicateID == "" || request.LeaseID == "") {
		return nil, fixtureFailure(errors.New("incomplete snapshot identity"))
	}
	// Transfer acquired ownership even on startup failure. The broker must
	// retain this allocation until its single cleanup attempt settles it,
	// including a service generation that failed before browser preparation.
	var closeBrowser func(context.Context) error
	partial := &Allocation{Ownership: "owned", ResourceIDs: []string{}, Release: func(ctx context.Context, _ bool) error {
		if closeBrowser != nil {
			if err := closeBrowser(ctx); err != nil {
				return err
			}
		}
		if b.releaseServices != nil {
			return b.releaseServices(ctx, request)
		}
		return nil
	}}
	defer func() {
		if result != nil {
			allocation = partial
		}
	}()
	suite, err := b.services(ctx, request)
	if err != nil {
		return nil, err
	}
	p.Dependencies = slices.Clone(suite.ResourceRefs)
	affinity := safeName.ReplaceAllString(request.Affinity, "-")
	if affinity == "" {
		affinity = "browser"
	}
	profile := request.RuntimeProfile
	if profile == "" {
		profile = "default"
	}
	b.mu.Lock()
	b.allocations[affinity]++
	ordinal := b.allocations[affinity]
	clone := 0
	if profiled {
		key := clusterKey(request)
		b.clones[key]++
		clone = b.clones[key]
	}
	b.mu.Unlock()
	session := fmt.Sprintf("%s-allocation-%03d", affinity, ordinal)
	root, err := p.Runtime.RecoveryPath("browser-stack-leases", session)
	if err != nil {
		return nil, err
	}
	directory, err := harnesslocal.PrivateDirectory(root)
	if err != nil {
		return nil, err
	}
	closeBrowser = func(context.Context) error {
		return errors.Join(harnesssession.RemoveOwnedTree(directory, root), directory.Close())
	}
	environment := serviceEnvironment(p.environment(), suite.Environment)
	browserbinding.Binding{Stage: request.BrowserStage, RuntimeProfile: profile, ServiceRequirement: "test-services", SessionGroup: session, PrivateSessionRoot: root}.Apply(environment)
	environment["CARTULARY_HARNESS_ALLOCATION_REF"] = request.AllocationRef
	runcontext.Context{WorkUnit: request.UnitID}.Apply(environment)
	// The creating cohort runs against the allocation's first server generation;
	// its retained log is labelled with that cohort (TH-HARNESS-REQ-861).
	if request.Preparation != nil && request.Preparation.Label != "" {
		browserbinding.Binding{CohortLabel: request.Preparation.Label}.Apply(environment)
	}
	if profiled {
		browserbinding.Binding{FixtureProfile: request.FixtureProfile, SnapshotKey: request.SnapshotKey, SnapshotBuilderUnit: request.BuilderUnit,
			FixtureRow: request.RowID, FixturePredicate: request.PredicateID, CloneLease: request.LeaseID, CloneOrdinal: fmt.Sprint(clone)}.Apply(environment)
	}
	file := filepath.Join(root, "acquisition", "owner.json")
	resourceRef, err := p.Runtime.ResourceReference("browser_stack", file)
	if err != nil {
		return nil, err
	}
	p.Dependencies = append(slices.Clone(suite.ResourceRefs), resourceRef)
	lease := filepath.Join(root, "stack.lease")
	envFile := filepath.Join(root, "stack.env")
	dependencies := append(slices.Clone(suite.ResourceRefs), p.residency.reference(stackKey(request))...)
	recoveryEnvironment := filepath.Join(root, "stack-environment.json")
	if err := saveRecoveryEnvironment(recoveryEnvironment, environment); err != nil {
		return nil, err
	}
	var once sync.Once
	var closeErr error
	closeBrowser = func(ctx context.Context) error {
		once.Do(func() {
			closeErr = p.closeResource(ctx, "browser_stack", file, func(ctx context.Context) error {
				if err := p.Runtime.AttemptCleanup(ctx, "browser_stack", file, func(step context.Context) error {
					_, err := p.browserOperation(step, "settle", []string{file}, environment)
					return err
				}); err != nil {
					return CleanupFailure(err)
				}
				if err := p.Runtime.RecordResource("browser_stack", file, "released"); err != nil {
					return artifactFailure(err)
				}
				return errors.Join(harnesssession.RemoveOwnedTree(directory, root), p.residency.close(ctx, stackKey(request)))
			})
			// A failed cleanup is terminal for this handle. Disk proof remains
			// journal-owned for explicit recovery; no descriptor needs to leak.
			closeErr = errors.Join(closeErr, directory.Close())
		})
		return closeErr
	}
	if err := p.Runtime.RecordDependentResource("browser_stack", file, "pending", dependencies, suite.LeaseFile, recoveryEnvironment); err != nil {
		return nil, artifactFailure(err)
	}
	prepared, err := p.browserOperation(ctx, "prepare", []string{suite.LeaseFile}, environment)
	if err != nil {
		return nil, err
	}
	launch, ok := prepared["launch_id"].(string)
	if !ok || len(launch) != 36 || prepared["file"] != file || len(prepared) != 2 {
		return nil, artifactFailure(harnesslocal.ErrUnsafe)
	}
	browserbinding.Binding{AcquisitionFile: file}.Apply(environment)
	// Issuance belongs to the native physical owner, before any application
	// child starts. The shell consumes these files but cannot mint identities.
	tlsParent, err := harnesslocal.PrivateDirectory(filepath.Join(root, "runtime-root"))
	if err != nil {
		return nil, err
	}
	defer tlsParent.Close()
	objectRoot, err := harnesslocal.ReadFile(suite.Environment["SSL_CERT_FILE"], 256*1024, false)
	if err != nil {
		return nil, err
	}
	trustScope := profile
	if profiled || p.Target == "ui-review" {
		trustScope += ":dedicated:" + session
	}
	if err := b.trust.Provision(filepath.Join(root, "runtime-root", "tls"), trustScope, objectRoot); err != nil {
		return nil, err
	}
	if _, err := p.browserOperation(ctx, "start", []string{file, launch}, environment); err != nil {
		return nil, err
	}

	values, err := p.browserOperation(ctx, "validate", []string{envFile}, environment)
	if err != nil {
		return nil, err
	}
	attached := map[string]string{}
	for key, value := range suite.Environment {
		if key == "CARTULARY_TEST_SERVICES_CALL_MODE" || key == "CARTULARY_TEST_SERVICES_LIFECYCLE_MODE" || key == "CARTULARY_TEST_SUITE_ID" || key == "SSL_CERT_FILE" || strings.HasPrefix(key, "CARTULARY_PGTEST_") || strings.HasPrefix(key, "CARTULARY_S3TEST_") {
			attached[key] = value
		}
	}
	for key, value := range values {
		text, ok := value.(string)
		if !ok {
			return nil, artifactFailure(harnesslocal.ErrUnsafe)
		}
		attached[key] = text
	}
	browserbinding.Binding{Stage: request.BrowserStage, SessionGroup: session, SessionLeaseFile: lease}.Apply(attached)
	maps.Copy(attached, runcontext.ResourceDependencies([]string{resourceRef}))
	if err := p.Runtime.RegisterEnvironment(attached); err != nil {
		return nil, artifactFailure(err)
	}
	if err := removePrivate(envFile); err != nil {
		return nil, artifactFailure(err)
	}
	if err := p.Runtime.RecordResource("browser_stack", file, "acquired"); err != nil {
		return nil, artifactFailure(err)
	}
	ids := []string{"browser-stack:" + session}
	if profiled {
		ids = append(ids, fmt.Sprintf("fixture-clone:%s:%d", request.SnapshotKey, clone))
	}
	if !profiled {
		partial.Prepare = func(ctx context.Context, consumer Request) error {
			preparation := consumer.Preparation
			timeout, err := strconv.ParseInt(preparation.Timeout, 10, 64)
			if err != nil || timeout <= 0 || timeout > int64((24*time.Hour)/time.Millisecond) {
				return artifactFailure(errors.New("invalid browser preparation timeout"))
			}
			step, done := context.WithTimeout(ctx, time.Duration(timeout)*time.Millisecond)
			defer done()
			current := maps.Clone(environment)
			maps.Copy(current, attached)
			for _, key := range []string{"AFFECTED", "CHANGES", "OPERATION", "OWNER", "ROWS", "SERVICE_BACKED_ONLY"} {
				current[key] = ""
			}
			maps.Copy(current, runcontext.InputSources(nil))
			runcontext.Context{WorkUnit: consumer.UnitID, Target: preparation.Target}.Apply(current)
			browserbinding.Binding{ResetDrainTimeoutMS: preparation.DrainTimeout}.Apply(current)
			_, err = p.browserOperation(step, "reset", []string{preparation.Label}, current)
			if step.Err() != nil {
				return step.Err()
			}
			return err
		}
	}
	// Each consumer attaches through the broker's proof of the stack's live
	// processes, taken here, outside every unit, after any reset and just
	// before the lease is exposed: a confined group cannot inspect processes
	// outside its domain (TH-HARNESS-REQ-876, G116).
	partial.Attach = func(ctx context.Context, consumer Request) (map[string]string, error) {
		current := maps.Clone(environment)
		maps.Copy(current, attached)
		runcontext.Context{WorkUnit: consumer.UnitID}.Apply(current)
		proved, err := p.browserOperation(ctx, "prove", []string{attached["CARTULARY_WEB_E2E_STACK_JSON_FILE"]}, current)
		if err != nil {
			return nil, err
		}
		attestation, ok := proved[processAttestationEnvironment].(string)
		if !ok || len(proved) != 1 || !strings.HasPrefix(attestation, "sha256:") {
			return nil, artifactFailure(harnesslocal.ErrUnsafe)
		}
		return map[string]string{processAttestationEnvironment: attestation}, nil
	}
	partial.ResourceIDs, partial.Environment = ids, attached
	partial.FixtureProfile, partial.SnapshotKey, partial.BuilderUnit, partial.CloneOrdinal = request.FixtureProfile, request.SnapshotKey, request.BuilderUnit, clone
	return partial, nil
}

// processAttestationEnvironment carries the broker's proof of a browser
// stack's live processes to the consumer of one lease.
const processAttestationEnvironment = "CARTULARY_WEB_E2E_PROCESS_ATTESTATION"
