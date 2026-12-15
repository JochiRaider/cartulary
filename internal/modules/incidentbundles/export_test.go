package incidentbundles

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/maintenance"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CompleteFailedImportForTest enters the production failure path with a forbidden
// finalizer. Report a test failure directly: a panic could be absorbed by the
// enclosing lifetime's sticky fatal result and would not prove exclusion.
func CompleteFailedImportForTest(t testing.TB, ctx context.Context, scope *reference_data.IncidentReferenceExecution, execution jobs.Execution, cause error) {
	t.Helper()
	worker := &incidentBundleWorker{jobFinalizer: forbiddenImportFinalizer{t: t}, operationTimeout: testAttemptOperationTimeout}
	worker.finishImportFailure(ctx, scope, execution, cause)
}

// FinalizeImportFailureForTest enters the production import failure path for
// a proven-absent cause, with a coordinator whose effective transaction
// timeout is transactionTimeout.
func FinalizeImportFailureForTest(ctx context.Context, scope *reference_data.IncidentReferenceExecution, execution jobs.Execution, pool *pgxpool.Pool, finalizer JobSuccessFinalizer, cause error, transactionTimeout time.Duration) error {
	worker := &incidentBundleWorker{store: newStore(pool, nil, testAttemptOperationTimeout), jobFinalizer: finalizer, transactions: timedCoordinatorFake{timeout: transactionTimeout}, operationTimeout: testAttemptOperationTimeout, now: time.Now}
	return worker.finishImportFailure(ctx, scope, execution, cause)
}

// ParticipantTimeoutForTest returns the error a participant boundary reports
// when its Table 9-E deadline expires.
func ParticipantTimeoutForTest(profileID, operation string, timeoutSeconds int64) error {
	return &portabilityTimeoutError{ProfileID: profileID, Operation: operation, TimeoutSeconds: timeoutSeconds}
}

type forbiddenImportFinalizer struct {
	JobSuccessFinalizer
	t testing.TB
}

func (f forbiddenImportFinalizer) reject() (jobs.Resource, error) {
	f.t.Helper()
	f.t.Error("fatal import invoked an ordinary finalizer")
	return jobs.Resource{}, errors.New("forbidden ordinary finalization")
}

func (f forbiddenImportFinalizer) FinalizeIncidentBundleJobFailure(context.Context, JobFailureFinalization) (jobs.Resource, error) {
	return f.reject()
}
func (f forbiddenImportFinalizer) FinalizeIncidentBundleJobTimeout(context.Context, JobFailureFinalization) (jobs.Resource, error) {
	return f.reject()
}
func (f forbiddenImportFinalizer) FinalizeIncidentBundleJobCancellation(context.Context, JobCancellationFinalization) (jobs.Resource, error) {
	return f.reject()
}

// ReconciliationForTest runs the module's storage reconciliation over a
// database and storage that a test composes, with operations standing for
// Jobs.
type ReconciliationForTest struct{ reconciler *storageReconciler }

func NewReconciliationForTest(pool *pgxpool.Pool, operations JobOperations, storage BundleStorage) ReconciliationForTest {
	return ReconciliationForTest{&storageReconciler{store: newStore(pool, nil, testAttemptOperationTimeout), storage: storage, jobs: operations, passTimeout: reconciliationTimeout, observer: discardReconciliation{}}}
}

// discardReconciliation is a ReconciliationObserver that reports nothing.
type discardReconciliation struct{}

func (discardReconciliation) BeginReconciliation(ctx context.Context) (context.Context, func(ReconciliationResult)) {
	return ctx, func(ReconciliationResult) {}
}

// Startup runs the startup sweep and returns every failure, whether or not
// it would refuse the start.
func (r ReconciliationForTest) Startup(ctx context.Context) error {
	_, failure := r.reconciler.startupSweep(ctx)
	return failure
}
func (r ReconciliationForTest) Serving(ctx context.Context) error {
	return r.reconciler.servingSweep(ctx)
}

// Maintenance builds the production serving loop with ticks as its cadence.
func (r ReconciliationForTest) Maintenance(t testing.TB, ticks <-chan time.Time, lost func()) maintenance.Group {
	t.Helper()
	group, err := r.reconciler.maintenance(lost, func(interval time.Duration) (<-chan time.Time, func()) {
		if interval != time.Minute {
			t.Error("production reconciliation cadence changed", interval)
		}
		return ticks, func() {}
	})
	if err != nil {
		t.Fatal(err)
	}
	return group
}

// AdmitImportForTest and AdmitExportForTest use production admission and
// payload writes.
func AdmitImportForTest(t testing.TB, pool *pgxpool.Pool, transactions JobTransactions, actor uuid.UUID, clientTxnID string, staged StagedBundle) jobs.Resource {
	t.Helper()
	normalized := []byte(`{"client_txn_id":"` + clientTxnID + `"}`)
	accepted, err := newStore(pool, transactions, testAttemptOperationTimeout).acceptImport(t.Context(), importAcceptedParams{
		ActorUserID: actor, Request: importMetadataRequest{ClientTxnID: clientTxnID, Normalized: normalized},
		UploadedSHA256: staged.SHA256, BundleStagingRef: staged.BundleStagingRef, Now: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return accepted.Job
}

func AdmitExportForTest(t testing.TB, pool *pgxpool.Pool, transactions JobTransactions, actor uuid.UUID, incidentID uuid.UUID, clientTxnID string) jobs.Resource {
	t.Helper()
	normalized := []byte(`{"client_txn_id":"` + clientTxnID + `","incident_id":"` + incidentID.String() + `","optional_sections":[],"reference_pack_mode":"refs_only","required_capabilities":[]}`)
	accepted, err := newStore(pool, transactions, testAttemptOperationTimeout).acceptExport(t.Context(), exportAcceptedParams{
		ActorUserID: actor, Request: exportRequest{exportSelection: exportSelection{IncidentID: incidentID, ReferencePackMode: "refs_only"}, ClientTxnID: clientTxnID, Normalized: normalized}, Now: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return accepted.Job
}

// RecordExportIntentForTest records an export attempt's bundle as the attempt
// does before it publishes.
func RecordExportIntentForTest(ctx context.Context, pool *pgxpool.Pool, transactions JobTransactions, execution jobs.Execution, bundleID uuid.UUID) error {
	return newStore(pool, transactions, testAttemptOperationTimeout).recordExportIntent(ctx, execution, execution.JobID(), bundleID)
}

// DescribeExportForTest commits the descriptor of a published archive as a
// successful export does, without the job's completion.
func DescribeExportForTest(t testing.TB, pool *pgxpool.Pool, jobID, incidentID, bundleID uuid.UUID, published PublishedBundle) {
	t.Helper()
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := newStore(pool, nil, testAttemptOperationTimeout).completeExportDescriptorTx(t.Context(), tx, exportCompleteParams{
		JobID: jobID, IncidentID: incidentID, BundleID: bundleID, ExportedAt: time.Now().UTC(),
		ManifestSHA256: strings.Repeat("0", 64), ReferencePackMode: "refs_only", OptionalSections: []string{}, RequiredCapabilities: []string{},
		BundleSHA256: published.SHA256, BundleByteSize: published.ByteSize, BundleStorageRef: published.BundleStorageRef,
	}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
}

// InternalFailureForTest is the completion of an import or export that ends
// on a server fault.
func InternalFailureForTest() jobs.FailureCompletion { return internalFailureCompletion() }
