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
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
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
	// The server computed that digest at receipt, so a replaced staged upload
	// is a storage fault: internal_error, never a verdict (Core 01 REQ-01-486).
	storage.staged = archiveBytes(t, bundle)
	manager.failed = nil
	worker.executeImportJob(context.Background(), jobs.Execution{}, payload)
	if manager.failed == nil || manager.failed.ErrorSummary.Code != "internal_error" || len(manager.failed.ErrorSummary.Details) != 0 {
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
			run := &importRun{incidentBundleWorker: worker}
			run.held.hold("members", func(context.Context) error { return errors.New("late cleanup failure") })
			if err := run.settleOutcome(t.Context(), &teardownScope{}, false, cause); !errors.Is(err, fatal) {
				t.Fatal("fatal cleanup precedence", err)
			}
		}
	})
	// An import's classified outcome stands whatever its cleanup leaves, which
	// reclamation removes (Core 01 REQ-01-486). A release's error reaches
	// neither the outcome nor the reference scope, which takes a cleanup error
	// for a teardown fault of its own and withdraws its verdict; only a fatal
	// cleanup lifetime ends the attempt without an outcome.
	t.Run("an import's classified outcome stands when its cleanup fails", func(t *testing.T) {
		verdict := &verificationError{ReasonCode: "malformed_manifest"}
		mismatch := errors.New("incident import committed result mismatch")
		for _, tc := range []struct {
			name      string
			committed bool
			cause     error
			lifetime  error
			want      error
			code      string
			reason    string
			retryable bool
		}{
			{name: "a verdict keeps its reason", cause: verdict, code: importRejectedCode, reason: "malformed_manifest"},
			{name: "a conflict stays retryable", cause: &crossownertransaction.ConflictError{ReasonCode: "serialization_failure"},
				code: "transaction_conflict", reason: "serialization_failure", retryable: true},
			{name: "a committed import returns nothing", committed: true},
			{name: "a committed import reports only its own result", committed: true, cause: mismatch, want: mismatch},
			{name: "a fatal cleanup lifetime writes no outcome", cause: verdict, lifetime: &crossownertransaction.FatalIntegrityError{},
				want: &crossownertransaction.FatalIntegrityError{}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				manager := &recordingJobOperations{}
				worker := &incidentBundleWorker{
					jobManager: manager, jobFinalizer: recordingJobFinalizer{manager: manager}, results: newRecordingResultSink(manager),
					transactions: timedCoordinatorFake{timeout: time.Minute}, operationTimeout: testAttemptOperationTimeout,
				}
				run := &importRun{incidentBundleWorker: worker}
				var inputReleased, abandoned bool
				run.held.holdForOutcome(stagedInputResource, func(context.Context) error {
					inputReleased = true
					return nil
				})
				run.held.holdForOutcome("members", func(context.Context) error {
					abandoned = true
					return errors.New("staged objects could not be abandoned")
				})
				scope := &teardownScope{lifetime: tc.lifetime}
				err := run.settleOutcome(t.Context(), scope, tc.committed, tc.cause)
				if tc.want == nil && err != nil || tc.want != nil && (err == nil || err.Error() != tc.want.Error()) {
					t.Fatalf("settled with %v, want %v", err, tc.want)
				}
				if !abandoned || inputReleased || len(scope.faults) != 0 {
					t.Fatalf("members released %t, staged input released %t, scope teardown faults %v; want the members released, the input still held and no fault", abandoned, inputReleased, scope.faults)
				}
				if tc.code == "" {
					if manager.failed != nil {
						t.Fatalf("wrote %#v; want no outcome", manager.failed)
					}
					return
				}
				if manager.failed == nil {
					t.Fatalf("wrote no outcome; want %s", tc.code)
				}
				summary := manager.failed.ErrorSummary
				if summary.Code != tc.code || summary.Retryable != tc.retryable || summary.Details["reason_code"] != tc.reason {
					t.Fatalf("outcome %s retryable=%t details %v; want %s retryable=%t reason %s", summary.Code, summary.Retryable, summary.Details, tc.code, tc.retryable, tc.reason)
				}
			})
		}
	})
	// A rejected failure publication may reveal a cancellation request or a
	// changed frozen dependency: the cause is reclassified once, and a second
	// rejection ends the attempt with it. No other rejection is reclassified.
	t.Run("a rejected import failure publication is reclassified once", func(t *testing.T) {
		original := errors.New("ordinary preparation failure")
		for _, tc := range []struct {
			name          string
			rejections    []error
			outcomes      []string
			want          error
			classified    []error
			failures      int
			cancellations int
		}{
			{name: "a cancellation request ends the job canceled", rejections: []error{jobs.ErrCancellationRequested}, outcomes: []string{"failed", "canceled"},
				classified: []error{original, jobs.ErrCancellationRequested}, failures: 1, cancellations: 1},
			{name: "a second rejection ends the attempt", rejections: []error{jobs.ErrCancellationRequested, jobs.ErrCancellationRequested}, outcomes: []string{"failed", "failed"},
				want: jobs.ErrCancellationRequested, classified: []error{original, jobs.ErrCancellationRequested}, failures: 2},
			{name: "another rejection is returned as it is", rejections: []error{errFinalizerStore}, outcomes: []string{"failed"},
				want: errFinalizerStore, classified: []error{original}, failures: 1},
		} {
			t.Run(tc.name, func(t *testing.T) {
				scope := &classifyingAbortScope{outcomes: tc.outcomes}
				finalizer := &rejectingImportFinalizer{rejections: tc.rejections}
				worker := &incidentBundleWorker{jobFinalizer: finalizer, transactions: timedCoordinatorFake{timeout: time.Minute}, operationTimeout: testAttemptOperationTimeout}
				err := worker.finalizeImportFailure(t.Context(), scope, jobs.Execution{}, original)
				if tc.want == nil && err != nil || tc.want != nil && !errors.Is(err, tc.want) {
					t.Fatalf("finalization returned %v, want %v", err, tc.want)
				}
				if !slices.Equal(scope.causes, tc.classified) || finalizer.failures != tc.failures || finalizer.cancellations != tc.cancellations {
					t.Fatalf("classified %v, published %d failures and %d cancellations; want %v, %d and %d", scope.causes, finalizer.failures, finalizer.cancellations, tc.classified, tc.failures, tc.cancellations)
				}
			})
		}
	})
	// A committed import is final: a core result that names another incident,
	// or none, is reported and ends no job.
	t.Run("a committed import's result must name its incident", func(t *testing.T) {
		incident := uuid.New()
		for _, tc := range []struct {
			name   string
			values map[string]any
			valid  bool
		}{
			{"its own incident", map[string]any{ImportTransactionParticipantID: importTransactionResult{IncidentID: incident}}, true},
			{"another incident", map[string]any{ImportTransactionParticipantID: importTransactionResult{IncidentID: uuid.New()}}, false},
			{"no core result", map[string]any{}, false},
		} {
			if err := committedImportResult(crossownertransaction.Result{ParticipantValues: tc.values}, incident); (err == nil) != tc.valid {
				t.Fatalf("%s: %v, want valid=%t", tc.name, err, tc.valid)
			}
		}
	})
	t.Run("input retention", testImportInputRetention)
	t.Run("bounded container export", testBoundedContainerExport)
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
		attempt := runTestExportAttempt(t, errors.Join(causes...))
		if attempt.err != nil {
			t.Fatal("proven-absent finalization failure was not completed", attempt.err)
		}
		manager := attempt.manager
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
		attempt := runTestExportAttempt(t, newPortabilityFailure(errPortabilityBlocked, "a-profile"))
		if attempt.err != nil {
			t.Fatal(attempt.err)
		}
		storage, manager := attempt.storage, attempt.manager
		if len(storage.removed) != 1 || storage.removed[0] != storage.publishedRefs[0] {
			t.Fatalf("published %v, removed %v; want the published archive removed", storage.publishedRefs, storage.removed)
		}
		if manager.failed == nil || manager.failed.ErrorSummary.Code != "incident_bundle_export_rejected" || manager.failed.ErrorSummary.Retryable {
			t.Fatalf("blocked publication completion = %#v", manager.failed)
		}
		details := manager.failed.ErrorSummary.Details
		if len(details) != 2 || details["reason_code"] != "extension_state_not_portable" || details["profile_id"] != "a-profile" {
			t.Fatalf("blocked publication details = %#v", details)
		}
	})

	t.Run("export names one instant at the descriptor's precision", func(t *testing.T) {
		// PostgreSQL keeps exported_at to the microsecond, so the time the
		// manifest is built with, which the descriptor also records, has no
		// finer part.
		clock := time.Date(2026, 12, 15, 10, 0, 0, 123456789, time.FixedZone("x", 3600))
		attempt := runTestExportAttemptAt(t, nil, func() time.Time { return clock })
		if attempt.err != nil {
			t.Fatal(attempt.err)
		}
		want := time.Date(2026, 12, 15, 9, 0, 0, 123456000, time.UTC)
		if !attempt.exportedAt.Equal(want) || attempt.exportedAt.Location() != time.UTC {
			t.Fatalf("export time = %s, want %s", attempt.exportedAt.Format(time.RFC3339Nano), want.Format(time.RFC3339Nano))
		}
	})

	t.Run("export finalization settles the published archive by outcome", func(t *testing.T) {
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
				attempt := runTestExportAttempt(t, tc.err)
				if tc.want == nil && attempt.err != nil || tc.want != nil && !errors.Is(attempt.err, tc.want) {
					t.Fatalf("finalization outcome = %v, want %v", attempt.err, tc.want)
				}
				storage, manager := attempt.storage, attempt.manager
				removed := len(storage.removed) == 1 && storage.removed[0] == storage.publishedRefs[0]
				if storage.published != 1 || removed != tc.removed || len(storage.removed) > 1 || (manager.failed != nil) != tc.removed {
					t.Fatalf("published %v, removed %v, failure %#v; want one archive, removed=%t", storage.publishedRefs, storage.removed, manager.failed, tc.removed)
				}
				if attempt.successes != 1 {
					t.Fatalf("success finalization ran %d times, want once", attempt.successes)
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

	// A cancellation request that commits after the attempt last observed its
	// job makes Jobs refuse the attempt's next write. On every path that
	// writes before the import's final step, the job then ends canceled at
	// once, instead of waiting for its lease to expire and spending an attempt.
	t.Run("a cancellation that races an attempt's write ends the job canceled", func(t *testing.T) {
		valid := exportPayload{JobID: uuid.New(), ActorUserID: uuid.New(), IncidentID: incidentID, RequestJSON: json.RawMessage(`{"optional_sections":[],"reference_pack_mode":"refs_only"}`)}
		malformed := valid
		malformed.RequestJSON = json.RawMessage(`{"optional_sections":`)
		for _, tc := range []struct {
			name        string
			raceAtWrite int
			attempt     func(*incidentBundleWorker) error
		}{
			{name: "claim preparation", raceAtWrite: 1, attempt: func(w *incidentBundleWorker) error {
				return w.executeExportJob(context.Background(), jobs.Execution{}, valid)
			}},
			{name: "export failure", raceAtWrite: 2, attempt: func(w *incidentBundleWorker) error {
				return w.executeExportJob(context.Background(), jobs.Execution{}, malformed)
			}},
			{name: "import failure", raceAtWrite: 1, attempt: func(w *incidentBundleWorker) error {
				return w.executeImportJob(context.Background(), jobs.Execution{}, importPayload{JobID: uuid.New()})
			}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				manager := &recordingJobOperations{cancelAtWrite: tc.raceAtWrite}
				worker := &incidentBundleWorker{
					jobManager: manager, jobFinalizer: recordingJobFinalizer{manager: manager}, results: newRecordingResultSink(manager),
					storage: &recordingBundleStorage{}, operationTimeout: testAttemptOperationTimeout, limits: testLimits(), now: time.Now,
				}
				if err := tc.attempt(worker); err != nil {
					t.Fatalf("attempt returned %v; its outcome belongs to the job", err)
				}
				if manager.canceled == nil || manager.failed != nil || manager.writes != tc.raceAtWrite {
					t.Fatalf("canceled %#v, failed %#v after %d writes; want canceled after the refused write %d", manager.canceled, manager.failed, manager.writes, tc.raceAtWrite)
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
	published     int
	publishedRefs []BundleStorageRef
	removed       []BundleStorageRef
	staged        []byte
	stagedReads   int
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

func (s *recordingBundleStorage) Publish(_ context.Context, bundleID uuid.UUID, _ int64, _ func(io.Writer) error) (PublishedBundle, error) {
	s.published++
	reference, err := ParseBundleStorageRef("incident-bundles/" + bundleID.String() + ".zip")
	if err != nil {
		return PublishedBundle{}, err
	}
	s.publishedRefs = append(s.publishedRefs, reference)
	return PublishedBundle{BundleStorageRef: reference, ArchiveContent: ArchiveContent{ByteSize: 1, SHA256: strings.Repeat("a", 64)}}, nil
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
	outcomeErr  error
	outcome     jobs.Outcome
	outcomeJobs []uuid.UUID
	// requestCancellation makes the first cancellation observation see a
	// cancellation request: it interrupts the observed work, and later
	// execution reads return cancel_requested.
	requestCancellation bool
	cancelRequested     bool
	observations        int
	// cancelAtWrite makes a cancellation request commit just before the
	// attempt's n-th progress or failure write, after the attempt last
	// observed its job; writes counts those writes.
	cancelAtWrite int
	writes        int
}

// errFinalizerStore is a terminal write's own failure, which no
// reclassification can change.
var errFinalizerStore = errors.New("terminal write failed")

// classifyingAbortScope classifies each proven-absent cause it is given with
// the next of its outcomes, and records the causes.
type classifyingAbortScope struct {
	outcomes []string
	causes   []error
}

func (s *classifyingAbortScope) ClassifyAbsent(_ context.Context, cause error) (string, string, map[string]any, error) {
	s.causes = append(s.causes, cause)
	outcome := s.outcomes[len(s.causes)-1]
	return outcome, "internal_error", nil, nil
}

func (*classifyingAbortScope) FinalizationContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithCancel(ctx)
}

func (*classifyingAbortScope) AbortTx(context.Context, pgx.Tx) error { return nil }

// teardownScope is a reference scope whose cleanup takes a cleanup error for
// a teardown fault of its own, as Reference Data's does, and then returns its
// lifetime error. It leaves every cause to the module to classify.
type teardownScope struct {
	lifetime error
	faults   []error
}

func (s *teardownScope) CompleteCleanup(cleanup func(context.Context) error) error {
	if err := cleanup(context.Background()); err != nil {
		s.faults = append(s.faults, err)
		return err
	}
	return s.lifetime
}

func (*teardownScope) CompleteFinalization(finalize func(context.Context) error) error {
	return finalize(context.Background())
}

func (*teardownScope) ClassifyAbsent(context.Context, error) (string, string, map[string]any, error) {
	return "failed", "", nil, nil
}

func (*teardownScope) FinalizationContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithCancel(ctx)
}

func (*teardownScope) AbortTx(context.Context, pgx.Tx) error { return nil }

// rejectingImportFinalizer rejects each failure publication with the next of
// its rejections, and accepts every cancellation.
type rejectingImportFinalizer struct {
	JobSuccessFinalizer
	rejections              []error
	failures, cancellations int
}

func (f *rejectingImportFinalizer) FinalizeIncidentBundleJobFailure(context.Context, JobFailureFinalization) (jobs.Resource, error) {
	f.failures++
	return jobs.Resource{}, f.rejections[f.failures-1]
}

func (f *rejectingImportFinalizer) FinalizeIncidentBundleJobCancellation(context.Context, JobCancellationFinalization) (jobs.Resource, error) {
	f.cancellations++
	return jobs.Resource{}, nil
}

// testExportAttempt is what one export attempt run by runTestExportAttempt
// left: its result, the archives it published and removed, the job outcome it
// wrote, how many success finalizations it requested, and the export time the
// builder was given.
type testExportAttempt struct {
	err        error
	storage    *recordingBundleStorage
	manager    *recordingJobOperations
	successes  int
	exportedAt time.Time
}

// runTestExportAttempt runs one export attempt through executeExportJob, as
// production builds it: the builder seals an archive, the store records the
// attempt's bundle, storage publishes it, and success finalization returns
// finalization. The attempt then settles the archive by that outcome.
func runTestExportAttempt(t *testing.T, finalization error) testExportAttempt {
	t.Helper()
	return runTestExportAttemptAt(t, finalization, time.Now)
}

// runTestExportAttemptAt is runTestExportAttempt with the worker's clock.
func runTestExportAttemptAt(t *testing.T, finalization error, now func() time.Time) testExportAttempt {
	t.Helper()
	builder := &sealedArchiveBuilder{}
	manager := &recordingJobOperations{}
	storage := &recordingBundleStorage{}
	finalizer := &exportSuccessFinalizer{recordingJobFinalizer: recordingJobFinalizer{manager: manager}, result: finalization}
	worker := &incidentBundleWorker{
		exporter: builder, store: newStore(exportIntentDB{}, executionValidator{}, testAttemptOperationTimeout),
		staging: &portabilityAllocatorFake{}, storage: storage,
		jobManager: manager, jobFinalizer: finalizer, results: newRecordingResultSink(manager),
		operationTimeout: testAttemptOperationTimeout, limits: testLimits(), now: now,
	}
	payload := exportPayload{JobID: uuid.New(), ActorUserID: uuid.New(), IncidentID: uuid.New(), RequestJSON: json.RawMessage(`{"optional_sections":[],"reference_pack_mode":"refs_only"}`)}
	err := worker.executeExportJob(context.Background(), jobs.Execution{}, payload)
	if storage.published != 1 {
		t.Fatalf("attempt published %d archives before finalization, want 1", storage.published)
	}
	return testExportAttempt{err: err, storage: storage, manager: manager, successes: finalizer.calls, exportedAt: builder.exportedAt}
}

// sealedArchiveBuilder builds an archive with no members and keeps the export
// time it was given.
type sealedArchiveBuilder struct{ exportedAt time.Time }

func (b *sealedArchiveBuilder) build(_ context.Context, _ *stagedobjects.Scope, _ uuid.UUID, request exportSelection, _ uuid.UUID, exportedAt time.Time) (bundleArchive, error) {
	b.exportedAt = exportedAt
	return bundleArchive{ManifestSHA256: strings.Repeat("e", 64), Manifest: bundleManifest{ReferencePackMode: request.ReferencePackMode, OptionalSections: []string{}, RequiredCapabilities: []string{}}}, nil
}

// exportSuccessFinalizer returns result from success finalization without
// running its mutation, as a finalizer whose transaction committed, failed or
// lost its COMMIT response does.
type exportSuccessFinalizer struct {
	recordingJobFinalizer
	result error
	calls  int
}

func (f *exportSuccessFinalizer) FinalizeIncidentBundleJobSuccess(context.Context, JobSuccessFinalization) (jobs.Resource, error) {
	f.calls++
	return jobs.Resource{}, f.result
}

// exportIntentDB commits every transaction, and each UPDATE it runs
// changes one row: the export payload an attempt records its bundle on.
type exportIntentDB struct{ dbport.DB }

func (exportIntentDB) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return exportIntentTx{}, nil
}

type exportIntentTx struct{ pgx.Tx }

func (exportIntentTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.NewCommandTag("UPDATE 1"), nil
}
func (exportIntentTx) Commit(context.Context) error   { return nil }
func (exportIntentTx) Rollback(context.Context) error { return nil }

// executionValidator admits every execution.
type executionValidator struct{ JobTransactions }

func (executionValidator) ValidateExecutionTx(context.Context, pgx.Tx, jobs.Execution) error {
	return nil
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

func (*recordingBlobPortability) ExportBlobFiles(context.Context, incidentportability.Queryer, uuid.UUID) (func(context.Context, incidentportability.MemberWriter) error, error) {
	return func(context.Context, incidentportability.MemberWriter) error { return nil }, nil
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

func (o *recordingJobOperations) Outcomes(ctx context.Context, jobIDs []uuid.UUID) (map[uuid.UUID]jobs.Outcome, error) {
	o.outcomeJobs = append(o.outcomeJobs, jobIDs...)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if o.outcomeErr != nil {
		return nil, o.outcomeErr
	}
	outcome := o.outcome
	if o.failed != nil || o.canceled != nil {
		outcome = jobs.OutcomeEnded
	}
	outcomes := make(map[uuid.UUID]jobs.Outcome, len(jobIDs))
	for _, jobID := range jobIDs {
		outcomes[jobID] = outcome
	}
	return outcomes, nil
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

// write is the execution check Jobs runs before a progress or failure write:
// a cancellation request refuses the write.
func (o *recordingJobOperations) write() error {
	o.writes++
	if o.writes == o.cancelAtWrite {
		o.cancelRequested = true
	}
	if o.cancelRequested {
		return jobs.ErrCancellationRequested
	}
	return nil
}

func (o *recordingJobOperations) UpdateProgress(context.Context, jobs.Execution, jobs.Progress, *string) (jobs.Resource, error) {
	return jobs.Resource{}, o.write()
}

func (o *recordingJobOperations) CompleteFailed(_ context.Context, _ jobs.Execution, completion jobs.FailureCompletion) (jobs.Resource, error) {
	if err := o.write(); err != nil {
		return jobs.Resource{}, err
	}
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
