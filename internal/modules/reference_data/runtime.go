package reference_data

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// RuntimeOptions names every dependency the deployment's Reference Data roles
// share. NewRuntime validates them and the limits once.
type RuntimeOptions struct {
	Postgres  dbport.DB
	Storage   ArtifactStorage
	Lifetime  *VerificationLifetime
	Finalizer ActionFinalizer
	// Observer is optional; nil disables operation telemetry.
	Observer     OperationObserver
	Limits       Limits
	ClockTrusted bool
	// Now is the deployment clock. Consumer reads, integrity invalidation and
	// retention use it.
	Now func() time.Time
	// OperationClock dates operation admission, trust verification and
	// activation, including portable verification. Nil uses Now.
	OperationClock func() time.Time
	// Hooks holds or fails verification attempts for a harness. The
	// deployment runtime sets none.
	Hooks VerificationHooks
}

// VerificationHooks are the points of a lifecycle verification attempt at
// which a harness can hold or fail the attempt. A hook runs on the attempt's
// context. When it returns nil the attempt goes on; when it returns an error
// the attempt fails as it would if the step that follows had failed with that
// error. Portable verification and admission transactions have no hook.
type VerificationHooks struct {
	// BeforePreparation runs once an attempt is durably admitted, before
	// preparation reads the current configuration.
	BeforePreparation func(context.Context) error
	// BeforeIndex runs once extraction has allocated scratch, before the
	// attempt creates the index generation of a member.
	BeforeIndex func(context.Context) error
}

func runVerificationHook(ctx context.Context, hook func(context.Context) error) error {
	if hook == nil {
		return nil
	}
	return hook(ctx)
}

// Runtime is the single composition of Reference Data. It builds each shared
// service once and hands out role-typed views; the server and other owners'
// fixtures both construct it. Only the server runs its Maintenance. The
// operator command and recovery do not run the deployment runtime: they use
// NewImportAdmission, RestoreHistoricalState and SweepObjects, which apply the
// same validation.
type Runtime struct {
	operations *referenceDependencies
	integrity  *integrityService
	finalizer  ActionFinalizer
}

// AdministrationJobs are the Jobs ports the administrative application needs
// beyond the runtime.
type AdministrationJobs struct {
	Admission      referenceJobAdmission
	Operations     referenceJobOperations
	ExecutionGuard referenceJobExecutionGuard
	Finalizer      JobSuccessFinalizer
	RegistryUsage  RegistryUsageReader
}

func NewRuntime(options RuntimeOptions) (*Runtime, error) {
	if options.Postgres == nil || options.Storage == nil || options.Lifetime == nil || options.Finalizer == nil || options.Now == nil {
		return nil, errors.New("reference pack: incomplete runtime dependencies")
	}
	integrity, err := newIntegrityService(options.Postgres, options.Storage, options.Now, integrityOptions{Observer: options.Observer, Finalizer: options.Finalizer, Limits: options.Limits})
	if err != nil {
		return nil, err
	}
	clock := options.OperationClock
	if clock == nil {
		clock = options.Now
	}
	operations := &referenceDependencies{lifetime: options.Lifetime, observer: options.Observer, pool: options.Postgres, storage: options.Storage, clockTrusted: options.ClockTrusted, limits: options.Limits, now: clock, hooks: options.Hooks}
	return &Runtime{operations: operations, integrity: integrity, finalizer: options.Finalizer}, nil
}

// Start runs the startup steps that precede the Jobs runtime, in order:
// Base release reconciliation at the given instant, then validation of
// retained state. Each failure is fatal to startup.
func (r *Runtime) Start(ctx context.Context, profileClaimed bool, at time.Time) error {
	d := r.operations
	if err := reconcileBaseRelease(ctx, d.pool, d.storage, baseReleaseOptions{Observer: d.observer, Finalizer: r.finalizer, ProfileClaimed: profileClaimed, ClockTrusted: d.clockTrusted, Limits: d.limits}, at); err != nil {
		return fmt.Errorf("reconcile Base reference registries: %w", err)
	}
	if err := r.ValidateRetainedState(ctx); err != nil {
		return fmt.Errorf("validate retained Reference Pack state: %w", err)
	}
	return nil
}

// ValidateRetainedState is the read-only half of Start. It authenticates
// retained state as startup does and reconciles nothing, so a check that must
// not repair what it inspects, such as one over a restored target, calls it
// alone.
func (r *Runtime) ValidateRetainedState(ctx context.Context) error {
	d := r.operations
	return validateRequiredState(ctx, d.pool, d.storage, d.limits, d.lifetime)
}

// ReconcileTerminalJobs runs after the Jobs runtime has classified inactive
// extension Jobs.
func (r *Runtime) ReconcileTerminalJobs(ctx context.Context, reader TerminalJobReader) error {
	return reconcileTerminalJobs(ctx, r.operations.pool, reader, r.finalizer)
}

func (r *Runtime) Consumer(codec *pagination.Codec) (Consumer, error) {
	return r.integrity.consumer(codec)
}

func (r *Runtime) RegistryAssignments(codec *pagination.Codec) (RegistryAssignments, error) {
	return r.integrity.registryAssignments(codec)
}

func (r *Runtime) Retention() Retention {
	return r.integrity.retention()
}

func (r *Runtime) IncidentReferences(executions portableExecutionGuard, operations referenceJobOperations) (IncidentReferences, error) {
	return newIncidentReferences(r.operations, executions, operations)
}

// Administration builds the administrative application. The caller registers
// its lifecycle worker before binding routes.
func (r *Runtime) Administration(jobs AdministrationJobs) (*Coordinator, error) {
	if jobs.Admission == nil || jobs.Operations == nil || jobs.ExecutionGuard == nil || jobs.Finalizer == nil || jobs.RegistryUsage == nil {
		return nil, errors.New("reference pack: incomplete coordinator dependencies")
	}
	d := r.operations
	return &Coordinator{verificationService: &verificationService{referenceDependencies: d, operations: jobs.Operations}, imports: &importAdmission{referenceDependencies: d, admission: jobs.Admission}, finalizer: jobs.Finalizer, executionGuard: jobs.ExecutionGuard, registryUsage: jobs.RegistryUsage, invalidate: r.integrity.InvalidateUnavailablePack}, nil
}
