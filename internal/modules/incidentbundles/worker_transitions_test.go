package incidentbundles

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

func TestWorkerRejectsRetiredVersionBeforePreparationAndTransaction_Unit(t *testing.T) {
	bundle, err := buildFixtureBundleArchive(t, manifestInput{
		BundleID:          "22222222-2222-4222-8222-222222222224",
		IncidentID:        "11111111-1111-4111-8111-111111111111",
		IncidentKey:       "INC-RETIRED-VERSION-BOUNDARY",
		ExportedAt:        "2026-07-27T00:00:00Z",
		ReferencePackMode: referencePackModeRefsOnly,
	}, minimalRequiredBundleFiles())
	if err != nil {
		t.Fatalf("buildBundleArchive: %v", err)
	}
	retired := replaceManifestFields(t, archiveBytes(t, bundle), func(manifest map[string]any) {
		manifest["bundle_version"] = 2
	})
	stagingRef, err := ParseBundleStagingRef("incident-bundles/imports/retired-version.bundle")
	if err != nil {
		t.Fatalf("parse staging reference: %v", err)
	}
	manager := &recordingJobOperations{}
	storage := &recordingBundleStorage{staged: retired}
	boundaries := &importBoundaryTripwires{}
	worker := &incidentBundleWorker{
		jobManager: manager,
		results:    newRecordingResultSink(manager),
		storage:    storage,
		// The retired input is removed once the Job reads as terminal.
		operationTimeout: testAttemptOperationTimeout,
		staging:          newWorkerArchiveStaging(t),
		limits: Limits{
			Archives:        ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100},
			IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024},
		},
		// Each collaborator panics at its first preparation or mutation method.
		// A retired version must complete without reaching any of them.
		importer:     importer{sourceCatalog: sourcePreparationTripwire{boundaries: boundaries}},
		portability:  extensionPreparationTripwire{boundaries: boundaries},
		transactions: transactionExecutionTripwire{boundaries: boundaries},
	}
	uploadedSHA := hashHex(retired)
	payload := importPayload{
		UploadedSHA256:   uploadedSHA,
		JobID:            uuid.MustParse("44444444-4444-4444-8444-444444444445"),
		ActorUserID:      uuid.MustParse("55555555-5555-4555-8555-555555555555"),
		BundleStagingRef: &stagingRef,
	}
	worker.executeImportJob(context.Background(), jobs.Execution{}, payload)
	if manager.failed == nil || manager.failed.ErrorSummary.Code != "incident_bundle_import_rejected" ||
		manager.failed.ErrorSummary.Retryable ||
		manager.failed.ErrorSummary.Details["reason_code"] != "unsupported_bundle_version" {
		t.Fatalf("retired version completion = %#v", manager.failed)
	}
	if storage.stagedReads != 1 || !slices.Equal(storage.stagedRemovals, []BundleStagingRef{stagingRef}) {
		t.Fatalf("retired version staging lifecycle = reads %d removals %#v", storage.stagedReads, storage.stagedRemovals)
	}
	if boundaries.sourcePreparation || boundaries.extensionPreparation || boundaries.publicationValidation || boundaries.transactionExecution {
		t.Fatalf("retired version reached downstream boundaries: %#v", boundaries)
	}
	// Another internally valid archive must still match the admitted upload.
	storage.staged = archiveBytes(t, bundle)
	manager.failed = nil
	worker.executeImportJob(context.Background(), jobs.Execution{}, payload)
	if manager.failed == nil || manager.failed.ErrorSummary.Code != "incident_bundle_import_rejected" || manager.failed.ErrorSummary.Details["reason_code"] != "checksum_mismatch" {
		t.Fatalf("replacement archive completion = %#v", manager.failed)
	}
	if boundaries.sourcePreparation || boundaries.extensionPreparation || boundaries.publicationValidation || boundaries.transactionExecution {
		t.Fatalf("replacement reached downstream boundaries: %#v", boundaries)
	}

}

type importBoundaryTripwires struct {
	sourcePreparation     bool
	extensionPreparation  bool
	publicationValidation bool
	transactionExecution  bool
}

type sourcePreparationTripwire struct {
	boundaries *importBoundaryTripwires
}

func (t sourcePreparationTripwire) Ports() []sourceport.Port {
	t.boundaries.sourcePreparation = true
	panic("retired bundle reached source preparation")
}

type extensionPreparationTripwire struct {
	boundaries *importBoundaryTripwires
}

func (t extensionPreparationTripwire) export(context.Context, ExportSnapshotQuery, uuid.UUID, incidentportability.MemberWriter, incidentportability.ActorReferences) error {
	panic("retired bundle reached the export-only extension boundary")
}

func (t extensionPreparationTripwire) prepareImport(context.Context, PortabilityImportContext, incidentportability.MemberReader) (preparedPortability, error) {
	t.boundaries.extensionPreparation = true
	panic("retired bundle reached extension preparation")
}

func (t extensionPreparationTripwire) validatePublication(context.Context, StatePresenceQuery, uuid.UUID) error {
	t.boundaries.publicationValidation = true
	panic("retired bundle reached publication validation")
}

type transactionExecutionTripwire struct {
	boundaries *importBoundaryTripwires
}

func (t transactionExecutionTripwire) Execute(context.Context, crossownertransaction.Operation) (crossownertransaction.Result, error) {
	t.boundaries.transactionExecution = true
	panic("retired bundle reached transaction execution")
}

func (transactionExecutionTripwire) Timeout() time.Duration { return time.Minute }

func TestWorkerResultTransitionsPreservePublicSummaries_Unit(t *testing.T) {
	t.Run("fatal import bypasses ordinary finalization", func(t *testing.T) {
		worker := &incidentBundleWorker{jobFinalizer: forbiddenImportFinalizer{t: t}, operationTimeout: testAttemptOperationTimeout}
		fatal := &crossownertransaction.FatalIntegrityError{}
		for _, cause := range []error{fatal, fmt.Errorf("late owner completion: %w", fatal)} {
			worker.finalizeImportFailure(t.Context(), &reference_data.IncidentReferenceExecution{}, jobs.Execution{}, cause)
			if err := importCleanupError(cause, errors.New("late cleanup failure")); !fatalFailure(err) {
				t.Fatal("fatal cleanup precedence", err)
			}
		}
	})
	testImportInputRetention(t)
	testBoundedContainerExport(t)
	testDeadlineFailureResults(t)
	testFailureClassification(t)
	t.Run("a release that blocks ends at the attempt-operation timeout", testHeldReleaseTimeout)
	bundleID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	incidentID := uuid.MustParse("33333333-3333-3333-3333-333333333333")

	exportTransition := exportSuccessCompletion(bundleID)
	if exportTransition.ResultSummary.Code == "" {
		t.Fatalf("export success transition missing summary: %#v", exportTransition)
	}
	if exportTransition.ResultSummary.Code != resultIncidentBundleExported || len(exportTransition.ResultSummary.ResourceRefs) != 1 {
		t.Fatalf("export result summary mismatch: %#v", exportTransition.ResultSummary)
	}
	exportRef := exportTransition.ResultSummary.ResourceRefs[0]
	if exportRef.Kind != "incident_bundle" || exportRef.ID != bundleID.String() || exportRef.Route != "/api/v1/incident-bundles/"+bundleID.String() {
		t.Fatalf("export resource ref mismatch: %#v", exportRef)
	}

	importTransition := importSuccessCompletion(incidentID)
	if importTransition.ResultSummary.Code == "" {
		t.Fatalf("import success transition missing summary: %#v", importTransition)
	}
	if importTransition.ResultSummary.Code != resultIncidentBundleImported || len(importTransition.ResultSummary.ResourceRefs) != 1 {
		t.Fatalf("import result summary mismatch: %#v", importTransition.ResultSummary)
	}
	importRef := importTransition.ResultSummary.ResourceRefs[0]
	if importRef.Kind != "incident" || importRef.ID != incidentID.String() || importRef.Route != "/api/v1/incidents/"+incidentID.String() {
		t.Fatalf("import resource ref mismatch: %#v", importRef)
	}

	t.Run("internal failures discard dependency values and retain safe diagnostics", func(t *testing.T) {
		// One cause carries a persistence, storage, finalizer and upstream
		// value; the completion discloses none of them.
		sentinels := []string{
			"SELECT secret_value FROM incident_bundle_jobs",
			"s3://private-bucket/object?token=storage-secret",
			"constraint incident_bundle_secret_path /private/finalizer",
			"upstream unauthorized: api_key=credential-secret",
		}
		causes := make([]error, 0, len(sentinels))
		for _, sentinel := range sentinels {
			causes = append(causes, errors.New(sentinel))
		}
		reference, err := ParseBundleStorageRef("incident-bundles/22222222-2222-2222-2222-222222222222.zip")
		if err != nil {
			t.Fatal(err)
		}
		manager := &recordingJobOperations{}
		worker := &incidentBundleWorker{storage: &recordingBundleStorage{}, results: newRecordingResultSink(manager)}
		if err := finalizeTestExport(worker, reference, errors.Join(causes...)); err != nil {
			t.Fatal("proven-absent finalization failure was not completed", err)
		}
		for _, sentinel := range sentinels {
			requireGenericInternalFailure(t, manager.failed, sentinel)
		}

		// An attempt that cannot observe its execution writes no outcome and
		// returns the cause to the Jobs runner, which records the attempt.
		observeErr := errors.New("postgres://operator:password@database/cartulary")
		observeManager := &recordingJobOperations{observeErr: observeErr}
		observer := &incidentBundleWorker{jobManager: observeManager, results: newRecordingResultSink(observeManager)}
		if err := observer.executeJobID(context.Background(), jobs.Execution{}); !errors.Is(err, observeErr) || observeManager.failed != nil {
			t.Fatalf("observation failure = %v, completion %#v", err, observeManager.failed)
		}
	})

	t.Run("blocked publication removes physical object and uses the closed failure", func(t *testing.T) {
		storage := &recordingBundleStorage{}
		manager := &recordingJobOperations{}
		worker := &incidentBundleWorker{
			storage: storage,
			results: newRecordingResultSink(manager),
		}
		reference, err := ParseBundleStorageRef("incident-bundles/22222222-2222-2222-2222-222222222222.zip")
		if err != nil {
			t.Fatal(err)
		}
		if err := finalizeTestExport(worker, reference, newPortabilityFailure(errPortabilityBlocked, "a-profile")); err != nil {
			t.Fatal(err)
		}
		if len(storage.removed) != 1 || storage.removed[0].String() != reference.String() {
			t.Fatalf("published object cleanup = %#v", storage.removed)
		}
		if manager.failed == nil || manager.failed.ErrorSummary.Code != "incident_bundle_export_rejected" || manager.failed.ErrorSummary.Retryable {
			t.Fatalf("blocked publication completion = %#v", manager.failed)
		}
		details := manager.failed.ErrorSummary.Details
		if len(details) != 2 || details["reason_code"] != "extension_state_not_portable" || details["profile_id"] != "a-profile" {
			t.Fatalf("blocked publication details = %#v", details)
		}
	})

	t.Run("export finalization settles the published archive by outcome", func(t *testing.T) {
		reference, err := ParseBundleStorageRef("incident-bundles/22222222-2222-2222-2222-222222222222.zip")
		if err != nil {
			t.Fatal(err)
		}
		indeterminate := fmt.Errorf("commit acknowledgement lost: %w", ErrJobFinalizationIndeterminate)
		for _, tc := range []struct {
			name    string
			err     error
			want    error
			removed bool
		}{
			{name: "committed descriptor references it"},
			{name: "indeterminate commit leaves it to recovery", err: indeterminate, want: ErrJobFinalizationIndeterminate},
			{name: "proven-absent commit removes it", err: errors.New("descriptor write failed"), removed: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				storage := &recordingBundleStorage{}
				manager := &recordingJobOperations{}
				worker := &incidentBundleWorker{storage: storage, results: newRecordingResultSink(manager)}
				err := finalizeTestExport(worker, reference, tc.err)
				if tc.want == nil && err != nil || tc.want != nil && !errors.Is(err, tc.want) {
					t.Fatalf("finalization outcome = %v, want %v", err, tc.want)
				}
				if (len(storage.removed) == 1) != tc.removed || (manager.failed != nil) != tc.removed {
					t.Fatalf("published archive removals %v, failure %#v; want removed=%t", storage.removed, manager.failed, tc.removed)
				}
			})
		}
	})

	// executeExportJob builds the attempt as production does. Before it builds
	// anything, an attempt that may not run, or cannot read its request or
	// hold its staging, ends the job and publishes nothing. Only an attempt
	// that reaches the build observes cancellation.
	t.Run("an export attempt that cannot start ends its job and publishes nothing", func(t *testing.T) {
		valid := exportPayload{JobID: uuid.New(), ActorUserID: uuid.New(), IncidentID: incidentID, RequestJSON: json.RawMessage(`{"optional_sections":[],"reference_pack_mode":"refs_only"}`)}
		malformed := valid
		malformed.RequestJSON = json.RawMessage(`{"optional_sections":`)
		for _, tc := range []struct {
			name            string
			cancelRequested bool
			payload         exportPayload
			canceled        bool
			failed          bool
			observations    int
		}{
			{name: "cancellation requested before the attempt", cancelRequested: true, payload: valid, canceled: true},
			{name: "malformed stored request", payload: malformed, failed: true},
			{name: "staging unavailable", payload: valid, failed: true, observations: 1},
		} {
			t.Run(tc.name, func(t *testing.T) {
				manager := &recordingJobOperations{cancelRequested: tc.cancelRequested}
				storage := &recordingBundleStorage{}
				worker := &incidentBundleWorker{
					jobManager: manager, jobFinalizer: recordingJobFinalizer{manager: manager}, results: newRecordingResultSink(manager),
					storage: storage, operationTimeout: testAttemptOperationTimeout, limits: testLimits(), now: time.Now,
				}
				if err := worker.executeExportJob(context.Background(), jobs.Execution{}, tc.payload); err != nil {
					t.Fatalf("attempt returned %v; its outcome belongs to the job", err)
				}
				if (manager.canceled != nil) != tc.canceled || (manager.failed != nil) != tc.failed || manager.observations != tc.observations {
					t.Fatalf("canceled %#v, failed %#v after %d observations; want canceled=%t failed=%t after %d", manager.canceled, manager.failed, manager.observations, tc.canceled, tc.failed, tc.observations)
				}
				if tc.failed {
					requireGenericInternalFailure(t, manager.failed, "")
				}
				if storage.published != 0 || len(storage.removed) != 0 {
					t.Fatalf("published %d and removed %v archives before building", storage.published, storage.removed)
				}
			})
		}
	})

	// Pre-commit work runs under Jobs cancellation observation: a request
	// interrupts it, and the job ends canceled rather than with the verdict
	// the uninterrupted work would reach.
	t.Run("cancellation requested while staging interrupts the import and ends it canceled", func(t *testing.T) {
		input, err := ParseBundleStagingRef("incident-bundles/imports/canceled.bundle")
		if err != nil {
			t.Fatal(err)
		}
		manager := &recordingJobOperations{requestCancellation: true}
		storage := &recordingBundleStorage{staged: []byte("frozen upload")}
		worker := &incidentBundleWorker{
			jobManager: manager, results: newRecordingResultSink(manager), storage: storage,
			operationTimeout: testAttemptOperationTimeout, limits: testLimits(),
		}
		// Uninterrupted, the digest check would reject this upload.
		mismatched := strings.Repeat("0", 64)
		err = worker.executeImportJob(context.Background(), jobs.Execution{}, importPayload{
			JobID: uuid.New(), ActorUserID: uuid.New(),
			BundleStagingRef: &input, UploadedSHA256: mismatched,
		})
		if err != nil || manager.observations != 1 || manager.canceled == nil || manager.failed != nil {
			t.Fatalf("canceled import = %v after %d observations; canceled %#v, failed %#v", err, manager.observations, manager.canceled, manager.failed)
		}
		if storage.stagedReads != 1 || storage.stagedByteReads != 0 {
			t.Fatalf("interrupted staging opened %d archives and read %d times, want 1 and 0", storage.stagedReads, storage.stagedByteReads)
		}
		if !slices.Equal(storage.stagedRemovals, []BundleStagingRef{input}) {
			t.Fatalf("canceled import removed inputs %v, want %v", storage.stagedRemovals, input)
		}
	})

	t.Run("prepared import cleanup abandons operation-owned objects", func(t *testing.T) {
		allocator := &portabilityAllocatorFake{}
		scope, err := stagedobjects.NewScope("cleanup", "evidence", allocator)
		if err != nil {
			t.Fatal(err)
		}
		id, err := scope.Allocate(context.Background(), "cleanup", []byte("source"))
		if err != nil {
			t.Fatal(err)
		}
		objects, err := scope.PrepareResources([]stagedobjects.Publication{{StagingID: id, ResourceKind: "object_blob", ResourceID: "blob", ByteSize: 6, SHA256: hashHex([]byte("source"))}})
		if err != nil {
			t.Fatal(err)
		}
		prepared := &preparedImport{stagedObjects: objects}
		if err := prepared.cleanup(context.Background()); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(allocator.abandoned, []string{"cleanup:evidence"}) {
			t.Fatalf("abandoned = %#v, want [cleanup:evidence]", allocator.abandoned)
		}
	})

}

type recordingBundleStorage struct {
	published   int
	removed     []BundleStorageRef
	staged      []byte
	stagedReads int
	// stagedByteReads counts reads of the opened staged archive's bytes.
	stagedByteReads int
	stagedRemovals  []BundleStagingRef
}

// countingArchiveSource counts reads of a staged archive's bytes.
type countingArchiveSource struct {
	testArchiveSource
	reads *int
}

func (s countingArchiveSource) ReadAt(p []byte, offset int64) (int, error) {
	*s.reads++
	return s.testArchiveSource.ReadAt(p, offset)
}

func (*recordingBundleStorage) Stage(context.Context, io.Reader, int64) (StagedBundle, error) {
	return StagedBundle{}, nil
}

func (s *recordingBundleStorage) Publish(context.Context, uuid.UUID, int64, func(io.Writer) error) (PublishedBundle, error) {
	s.published++
	return PublishedBundle{}, nil
}

func (s *recordingBundleStorage) OpenPublished(context.Context, uuid.UUID, BundleStorageRef, ArchiveContent) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(nil)), nil
}

func (s *recordingBundleStorage) OpenStaged(context.Context, BundleStagingRef, int64) (ArchiveSource, int64, error) {
	s.stagedReads++
	return countingArchiveSource{testArchiveSource{bytes.NewReader(s.staged)}, &s.stagedByteReads}, int64(len(s.staged)), nil
}

func (s *recordingBundleStorage) RemoveStaged(_ context.Context, reference BundleStagingRef) error {
	s.stagedRemovals = append(s.stagedRemovals, reference)
	return nil
}

func (s *recordingBundleStorage) RemovePublished(_ context.Context, reference BundleStorageRef) error {
	s.removed = append(s.removed, reference)
	return nil
}

func (*recordingBundleStorage) VisitStaged(context.Context, func(StoredStaging) error) error {
	return nil
}

func (*recordingBundleStorage) VisitPublished(context.Context, func(StoredBundle) error) error {
	return nil
}

type recordingJobOperations struct {
	failed      *jobs.FailureCompletion
	canceled    *jobs.CancellationCompletion
	observeErr  error
	getErr      error
	getResource jobs.Resource
	getJobIDs   []uuid.UUID
	// requestCancellation makes the first cancellation observation see a
	// cancellation request: it interrupts the observed work, and later
	// execution reads return cancel_requested.
	requestCancellation bool
	cancelRequested     bool
	observations        int
}

// finalizeTestExport settles an archive an export attempt published, as the
// attempt does after its success finalization returns err, and ends the
// attempt.
func finalizeTestExport(worker *incidentBundleWorker, published BundleStorageRef, err error) error {
	ctx := context.Background()
	run := &exportRun{incidentBundleWorker: worker}
	run.holdPublished(published)
	return run.end(ctx, run.finalized(ctx, err))
}

// recordingJobFinalizer completes failure and timeout finalizations through
// the recording Jobs fake, as the production finalizer completes them through
// Jobs. It runs no mutation.
type recordingJobFinalizer struct {
	jobFinalizerStub
	manager *recordingJobOperations
}

func (f recordingJobFinalizer) FinalizeIncidentBundleJobFailure(ctx context.Context, request JobFailureFinalization) (jobs.Resource, error) {
	return f.manager.CompleteFailed(ctx, request.Execution, request.Completion)
}

func (f recordingJobFinalizer) FinalizeIncidentBundleJobTimeout(ctx context.Context, request JobFailureFinalization) (jobs.Resource, error) {
	return f.manager.CompleteFailed(ctx, request.Execution, request.Completion)
}

func (f recordingJobFinalizer) FinalizeIncidentBundleJobCancellation(_ context.Context, request JobCancellationFinalization) (jobs.Resource, error) {
	f.manager.canceled = &request.Completion
	return jobs.Resource{}, nil
}

// newRecordingResultSink is the complete result sink of a worker whose Jobs
// operations and finalizer both record into manager.
func newRecordingResultSink(manager *recordingJobOperations) incidentBundleJobResultSink {
	return incidentBundleJobResultSink{manager: manager, finalizer: recordingJobFinalizer{manager: manager}}
}

type recordingBlobPortability struct{}

var _ BlobPortability = (*recordingBlobPortability)(nil)

func (*recordingBlobPortability) ExportBlobFiles(context.Context, incidentportability.Queryer, uuid.UUID, incidentportability.MemberWriter) error {
	return nil
}

func (*recordingBlobPortability) RewriteAndStageObjectBlobs(ctx context.Context, _ incidentportability.MemberReader, destination incidentportability.MemberWriter, _ uuid.UUID, _ string) (*stagedobjects.PreparedResources, error) {
	_, err := destination.WriteMember(ctx, "data/object_blobs.ndjson", strings.NewReader(""))
	if err != nil {
		return nil, err
	}
	scope, err := stagedobjects.NewScope("test-operation", "evidence", &portabilityAllocatorFake{})
	if err != nil {
		return nil, err
	}
	return scope.PrepareResources(nil)
}

func (o *recordingJobOperations) Get(ctx context.Context, jobID uuid.UUID) (jobs.Resource, error) {
	o.getJobIDs = append(o.getJobIDs, jobID)
	if err := ctx.Err(); err != nil {
		return jobs.Resource{}, err
	}
	if o.getErr != nil {
		return jobs.Resource{}, o.getErr
	}
	if o.failed != nil {
		return jobs.Resource{Status: jobs.StatusFailed}, nil
	}
	if o.canceled != nil {
		return jobs.Resource{Status: jobs.StatusCanceled}, nil
	}
	return o.getResource, nil
}

func (o *recordingJobOperations) ObserveExecution(context.Context, jobs.Execution) (jobs.Resource, error) {
	if o.observeErr != nil {
		return jobs.Resource{}, o.observeErr
	}
	if o.cancelRequested {
		return jobs.Resource{Status: jobs.StatusCancelRequested}, nil
	}
	return jobs.Resource{Status: jobs.StatusRunning}, nil
}

func (o *recordingJobOperations) ObserveCancellation(_ context.Context, _ jobs.Execution, interrupt context.CancelCauseFunc) func() {
	o.observations++
	if o.requestCancellation && !o.cancelRequested {
		o.cancelRequested = true
		interrupt(jobs.ErrCancellationRequested)
	}
	return func() {}
}

func (*recordingJobOperations) UpdateProgress(context.Context, jobs.Execution, jobs.Progress, *string) (jobs.Resource, error) {
	return jobs.Resource{}, nil
}

func (o *recordingJobOperations) CompleteFailed(_ context.Context, _ jobs.Execution, completion jobs.FailureCompletion) (jobs.Resource, error) {
	o.failed = &completion
	return jobs.Resource{}, nil
}

func requireGenericInternalFailure(t testing.TB, completion *jobs.FailureCompletion, forbidden string) {
	t.Helper()
	if completion == nil || completion.ErrorSummary.Code != "internal_error" ||
		completion.ErrorSummary.Message != "internal_error" || completion.ErrorSummary.Retryable ||
		len(completion.ErrorSummary.Details) != 0 {
		t.Fatalf("internal failure completion = %#v", completion)
	}
	encoded, err := json.Marshal(completion)
	if err != nil {
		t.Fatalf("encode internal failure completion: %v", err)
	}
	if forbidden != "" && strings.Contains(string(encoded), forbidden) {
		t.Fatalf("internal failure disclosed %q: %s", forbidden, encoded)
	}
}
