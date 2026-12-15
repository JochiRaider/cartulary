package incidentbundles

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

func importBundleRequestID(jobID uuid.UUID) string {
	return "incident_bundle_import:" + jobID.String()
}

// JobRunner is the Jobs-owned handler registration and wake-up capability.
type JobRunner interface {
	RegisterHandler(string, jobs.HandlerFunc) error
	Notify(uuid.UUID)
}

// JobOperations is the Jobs-owned execution lifecycle capability.
type JobOperations interface {
	// Outcomes answers how far each given job has come (jobs.Manager.Outcomes).
	Outcomes(context.Context, []uuid.UUID) (map[uuid.UUID]jobs.Outcome, error)
	ObserveExecution(context.Context, jobs.Execution) (jobs.Resource, error)
	ObserveCancellation(context.Context, jobs.Execution, context.CancelCauseFunc) (stop func())
	UpdateProgress(context.Context, jobs.Execution, jobs.Progress, *string) (jobs.Resource, error)
}

// JobTransactions is the Jobs-owned transaction capability required for
// admission and import execution validation.
type JobTransactions interface {
	CreateQueuedTx(context.Context, pgx.Tx, jobs.EnqueueParams, time.Time) (jobs.Resource, error)
	ValidateExecutionTx(context.Context, pgx.Tx, jobs.Execution) error
	ExtensionFinalizationContextTx(context.Context, pgx.Tx, jobs.Execution) (jobs.ExtensionFinalizationContext, error)
}

// IncidentPublicationLock is the incident-owner serialization capability used
// by the final bundle publication transaction.
type IncidentPublicationLock interface {
	LockIncidentTx(context.Context, pgx.Tx, uuid.UUID) (bool, error)
}

type sourcePortCatalog interface {
	Ports() []sourceport.Port
}

type portabilityCoordinator interface {
	export(context.Context, ExportSnapshotQuery, uuid.UUID, incidentportability.MemberWriter, incidentportability.ActorReferences) error
	prepareImport(context.Context, PortabilityImportContext, incidentportability.MemberReader) (preparedPortability, error)
	validatePublication(context.Context, StatePresenceQuery, uuid.UUID) error
}

// transactionTimeout reports the cross-owner transaction deadline that a
// transaction timeout's failure details name.
type transactionTimeout interface {
	Timeout() time.Duration
}

type transactionCoordinator interface {
	transactionTimeout
	Execute(context.Context, crossownertransaction.Operation) (crossownertransaction.Result, error)
}

// incidentBundleWorker runs bundle jobs. Its exporter and importer are the
// module's single stable assemblies; each job builds only its own operation
// state: scopes, member stores, readers and parameters.
type incidentBundleWorker struct {
	exporter        exportBuilder
	importer        importer
	staging         stagedobjects.Allocator
	store           *store
	jobManager      JobOperations
	jobRunner       JobRunner
	results         incidentBundleJobResultSink
	storage         BundleStorage
	jobFinalizer    JobSuccessFinalizer
	portability     portabilityCoordinator
	publicationLock IncidentPublicationLock
	transactions    transactionCoordinator
	referencePacks  reference_data.IncidentReferences
	limits          Limits
	// operationTimeout is the Jobs attempt-operation timeout. It bounds the
	// detached work that outlives an attempt: failure finalization and input
	// cleanup.
	operationTimeout time.Duration
	now              func() time.Time
	memberReads      MemberReadObserver
}

// workerDependencies are the worker's collaborators. The exporter and importer
// arrive assembled by NewModule.
type workerDependencies struct {
	exporter         exportBuilder
	importer         importer
	store            *store
	jobManager       JobOperations
	jobRunner        JobRunner
	storage          BundleStorage
	staging          stagedobjects.Allocator
	jobFinalizer     JobSuccessFinalizer
	portability      *PortabilityOrchestrator
	publicationLock  IncidentPublicationLock
	referencePacks   reference_data.IncidentReferences
	limits           Limits
	operationTimeout time.Duration
	now              func() time.Time
	memberReads      MemberReadObserver
}

func newIncidentBundleWorker(dependencies workerDependencies) *incidentBundleWorker {
	return &incidentBundleWorker{
		exporter:         dependencies.exporter,
		importer:         dependencies.importer,
		staging:          dependencies.staging,
		store:            dependencies.store,
		jobManager:       dependencies.jobManager,
		jobRunner:        dependencies.jobRunner,
		results:          incidentBundleJobResultSink{manager: dependencies.jobManager, finalizer: dependencies.jobFinalizer},
		storage:          dependencies.storage,
		jobFinalizer:     dependencies.jobFinalizer,
		portability:      dependencies.portability,
		publicationLock:  dependencies.publicationLock,
		referencePacks:   dependencies.referencePacks,
		limits:           dependencies.limits,
		operationTimeout: dependencies.operationTimeout,
		now:              dependencies.now,
		memberReads:      dependencies.memberReads,
	}
}

func (w *incidentBundleWorker) registerJobHandler() error {
	return w.jobRunner.RegisterHandler(bundleWorkerKind, w.executeJobID)
}

func (w *incidentBundleWorker) dispatch(jobIDText string) error {
	jobID, err := uuid.Parse(jobIDText)
	if err != nil {
		return err
	}
	w.jobRunner.Notify(jobID)
	return nil
}

// executeJobID runs one attempt. It returns nil only when the job's terminal
// outcome is durably written, or when the attempt has no outcome to write; any
// other error goes to the Jobs runner, which records the attempt failed.
func (w *incidentBundleWorker) executeJobID(ctx context.Context, execution jobs.Execution) error {
	if _, err := w.jobManager.ObserveExecution(ctx, execution); err != nil {
		return err
	}
	payload, err := w.store.getJobPayload(ctx, execution.JobID())
	if err != nil {
		return w.fail(ctx, execution, "", err)
	}
	return payload.execute(ctx, w, execution)
}

// fail ends the job with the outcome classifyFailure assigns to cause and
// returns the error of that terminal write.
func (w *incidentBundleWorker) fail(ctx context.Context, execution jobs.Execution, kind string, cause error) error {
	return w.results.complete(ctx, execution, classifyFailure(kind, execution.JobID(), cause, w.transactions))
}

// observed runs one phase of pre-commit work on a context that a cancellation
// request or a lost execution ends, so the attempt stops work it can no
// longer commit. Observation grants no commit authority: finalization still
// fences the execution under the Jobs lock and decides a race between
// cancellation and commit. Nothing the phase builds may keep its context.
func (w *incidentBundleWorker) observed(ctx context.Context, execution jobs.Execution, phase func(context.Context) error) error {
	work, interrupt := context.WithCancelCause(ctx)
	defer interrupt(nil)
	stop := w.jobManager.ObserveCancellation(work, execution, interrupt)
	defer stop()
	return phase(work)
}

// prepareClaimedJob reports whether the attempt may run its job. A
// cancellation requested before the attempt began, or before its first
// progress write, ends the job canceled.
func (w *incidentBundleWorker) prepareClaimedJob(ctx context.Context, execution jobs.Execution) (bool, error) {
	job, err := w.jobManager.ObserveExecution(ctx, execution)
	if err != nil {
		return false, err
	}
	started := jobs.Progress{Completed: 0, Total: intPtr(1)}
	switch job.Status {
	case jobs.StatusRunning:
		var claimed bool
		err := w.results.settle(ctx, execution, started, func(ctx context.Context) error {
			_, err := w.jobManager.UpdateProgress(ctx, execution, started, nil)
			claimed = err == nil
			return err
		})
		return claimed, err
	case jobs.StatusCancelRequested:
		return false, w.results.cancel(ctx, execution, started)
	}
	return false, nil
}

// incidentBundleJobResultSink writes a failed job's terminal outcome. Every
// outcome goes through the owner finalizer, which also settles the request's
// idempotency receipt.
type incidentBundleJobResultSink struct {
	manager   JobOperations
	finalizer JobSuccessFinalizer
}

// complete ends the job with failure, unless a cancellation request arrived
// first: then the job ends canceled. It returns the terminal write's error.
func (s incidentBundleJobResultSink) complete(ctx context.Context, execution jobs.Execution, failure jobFailure) error {
	resource, err := s.manager.ObserveExecution(ctx, execution)
	if err != nil {
		return err
	}
	if resource.Status == jobs.StatusCancelRequested {
		return s.cancel(ctx, execution, failure.completion.Progress)
	}
	return s.settle(ctx, execution, failure.completion.Progress, func(ctx context.Context) error {
		request := JobFailureFinalization{Execution: execution, Completion: failure.completion}
		var err error
		if failure.timedOut {
			_, err = s.finalizer.FinalizeIncidentBundleJobTimeout(ctx, request)
		} else {
			_, err = s.finalizer.FinalizeIncidentBundleJobFailure(ctx, request)
		}
		return err
	})
}

// settle runs one write of the attempt's job. Jobs refuses it with
// ErrCancellationRequested when a cancellation request arrived after the
// attempt last observed the job; the job then ends canceled at once, with the
// same progress, instead of waiting for its lease to expire, which would spend
// an attempt and could end the job with its attempts exhausted.
func (s incidentBundleJobResultSink) settle(ctx context.Context, execution jobs.Execution, progress jobs.Progress, write func(context.Context) error) error {
	err := write(ctx)
	if errors.Is(err, jobs.ErrCancellationRequested) {
		return s.cancel(ctx, execution, progress)
	}
	return err
}

func (s incidentBundleJobResultSink) cancel(ctx context.Context, execution jobs.Execution, progress jobs.Progress) error {
	_, err := s.finalizer.FinalizeIncidentBundleJobCancellation(ctx, JobCancellationFinalization{
		Execution:  execution,
		Completion: jobs.CancellationCompletion{Progress: progress},
	})
	return err
}

func exportSuccessCompletion(bundleID uuid.UUID) jobs.SuccessCompletion {
	return jobs.SuccessCompletion{
		Progress: jobs.Progress{Completed: 1, Total: intPtr(1)},
		ResultSummary: jobs.ResultSummary{
			Code:    resultIncidentBundleExported,
			Message: "Incident bundle exported.",
			ResourceRefs: []jobs.ResourceRef{{
				Kind:  "incident_bundle",
				ID:    bundleID.String(),
				Route: "/api/v1/incident-bundles/" + bundleID.String(),
			}},
		},
	}
}

func importSuccessCompletion(incidentID uuid.UUID) jobs.SuccessCompletion {
	return jobs.SuccessCompletion{
		Progress: jobs.Progress{Completed: 1, Total: intPtr(1)},
		ResultSummary: jobs.ResultSummary{
			Code:    resultIncidentBundleImported,
			Message: "Incident bundle imported.",
			ResourceRefs: []jobs.ResourceRef{{
				Kind:  "incident",
				ID:    incidentID.String(),
				Route: "/api/v1/incidents/" + incidentID.String(),
			}},
		},
	}
}
