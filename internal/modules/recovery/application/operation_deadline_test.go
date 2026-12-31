package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

func expiredDeadline(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	t.Cleanup(cancel)
	return ctx
}

// TestExpiredDeadlineIsTimeoutWhicheverStepSawIt_Unit checks the one rule each
// recovery command applies before it reports or records a failure. Each
// observed failure comes from the classifier that produces it in an operation.
func TestExpiredDeadlineIsTimeoutWhicheverStepSawIt_Unit(t *testing.T) {
	expired := expiredDeadline(t)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	cause := errors.New("step failed")
	observed := []struct {
		name string
		err  error
	}{
		{"untyped", cause},
		{"capture postgres stage", classifyCaptureFailure(&recovery.CaptureStageError{Stage: recovery.CaptureStagePostgresBackup, Cause: cause})},
		{"capture object stage", classifyCaptureFailure(&recovery.CaptureStageError{Stage: recovery.CaptureStageObjectBackup, Cause: cause})},
		{"capture integrity stage", classifyCaptureFailure(&recovery.CaptureStageError{Stage: recovery.CaptureStageIntegrityProof, Cause: cause})},
		{"capture publication", classifyCaptureFailure(cause)},
		{"restore postgres stage", classifyRestoreFailure(&recovery.RestoreStageError{Stage: recovery.RestoreStepPostgresRestore, Cause: cause}, false)},
		{"restore projection stage", classifyRestoreFailure(&recovery.RestoreStageError{Stage: recovery.RestoreStepProjectionRebuild, Cause: cause}, false)},
		{"verification object stage", classifyRestoreFailure(&recovery.RestoreStageError{Stage: recovery.RestoreStepObjectStoreRestore, Cause: cause}, true)},
		{"verification attestation stage", classifyRestoreFailure(&recovery.RestoreStageError{Stage: recovery.RestoreStepAttestationUpdate, Cause: cause}, true)},
		{"target serving lease", NewFailure(FailureTargetServingTraffic, cause)},
		{"admission checksum", classifyAdmissionFailure(fmt.Errorf("%w: %w", recovery.ErrInvalidBackupArtifact, cause))},
		{"local configuration", classifyConfigOrSecretFailure(cause)},
	}
	for _, test := range observed {
		before, typed := FailureKindOf(test.err)
		for _, operation := range []Operation{OperationBackupCreate, OperationRestoreLatest, OperationRestoreVerifyLatest} {
			label := fmt.Sprintf("%s in %s", test.name, operation)
			got := operationFailure(expired, operation, test.err)
			if kind, ok := FailureKindOf(got); !ok || kind != FailureTimeoutElapsed || !errors.Is(got, cause) {
				t.Fatalf("%s after the deadline: got (%q, %t) %v; want timeout_elapsed keeping the cause", label, kind, ok, got)
			}
			for name, ctx := range map[string]context.Context{"live": context.Background(), "cancelled": cancelled} {
				got := operationFailure(ctx, operation, test.err)
				kind, _ := FailureKindOf(got)
				if typed && kind != before {
					t.Fatalf("%s with a %s context: got %q want the observed %q", label, name, kind, before)
				}
				if !typed && kind != defaultFailureKind(operation) {
					t.Fatalf("%s with a %s context: got %q want the default %q", label, name, kind, defaultFailureKind(operation))
				}
			}
		}
	}

	for _, kind := range []FailureKind{FailureBackupJournalWrite, FailureExportJournalWrite, FailureRestoreJournalWrite, FailureVerificationJournalWrite} {
		if got, _ := FailureKindOf(operationFailure(expired, OperationRestoreLatest, NewFailure(kind, cause))); got != kind {
			t.Fatalf("journal write failure %q after the deadline became %q; missing evidence must be reported", kind, got)
		}
	}
	// A journal read is not an evidence write: one that the deadline ended is
	// the timeout, also through the due attempt's context rule.
	lookup := journalLookupFailure(expired, FailureVerificationJournalWrite, context.DeadlineExceeded)
	if got, _ := FailureKindOf(dueAttemptContextFailure(expired, lookup)); got != FailureTimeoutElapsed {
		t.Fatalf("journal lookup that the deadline ended got %q want timeout_elapsed", got)
	}
	for name, ctx := range map[string]context.Context{"live": context.Background(), "cancelled": cancelled} {
		if got, _ := FailureKindOf(journalLookupFailure(ctx, FailureVerificationJournalWrite, cause)); got != FailureVerificationJournalWrite {
			t.Fatalf("failed journal lookup with a %s context got %q want the journal kind", name, got)
		}
	}
	recorded := recordedFailure(NewFailure(FailureRestoreObject, cause))
	if got, _ := FailureKindOf(operationFailure(expired, OperationRestoreLatest, recorded)); got != FailureRestoreObject {
		t.Fatalf("recorded failure after the deadline became %q; the journal already holds %q", got, FailureRestoreObject)
	}
	if got, _ := FailureKindOf(dueAttemptContextFailure(expired, recorded)); got != FailureRestoreObject {
		t.Fatalf("recorded due attempt failure after the attempt deadline became %q", got)
	}
	if got, _ := FailureKindOf(dueAttemptContextFailure(expired, nil)); got != FailureTimeoutElapsed {
		t.Fatalf("due attempt that ended at its deadline without a failure got %q want timeout_elapsed", got)
	}

	defaults := map[Operation]FailureKind{
		OperationBackupInspectLatest: FailureArtifactMissing,
		OperationBackupCreate:        FailureBackupPublication,
		OperationBackupExportLatest:  FailureTransferCopy,
		OperationRestoreLatest:       FailureRestoreInvariantCheck,
		OperationRestoreBundle:       FailureRestoreInvariantCheck,
		OperationRestoreVerifyLatest: FailureVerificationInvariantCheck,
		OperationRestoreVerifyDue:    FailureVerificationInvariantCheck,
	}
	for operation, want := range defaults {
		if got, _ := FailureKindOf(operationFailure(context.Background(), operation, cause)); got != want {
			t.Fatalf("%s untyped failure got %q want %q", operation, got, want)
		}
	}
}

// TestTerminalEvidenceDecidesTheDeadlineOnce_Unit checks that the terminal
// record and the reported failure agree. The record decides; a deadline that
// expires after it cannot change the reported kind.
func TestTerminalEvidenceDecidesTheDeadlineOnce_Unit(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	request := operationRequest{
		OperationID: uuid.MustParse("00000000-0000-0000-0000-000000009301"),
		Operation:   OperationRestoreLatest,
		StartedAt:   now.Add(-time.Minute),
	}
	stageFailure := func() error {
		return classifyRestoreFailure(&recovery.RestoreStageError{Stage: recovery.RestoreStepProjectionRebuild, Cause: errors.New("rebuild failed")}, false)
	}
	finish := func(ctx context.Context, journal *recordingDueJournal, operationErr error) error {
		service := Service{
			Now: func() time.Time { return now },
			NewEvidenceRepository: func(dbport.DB) (RecoveryEvidenceRepository, error) {
				return journal, nil
			},
			ProjectFailureEvidence: func(kind FailureKind) (string, string) {
				return "projected", string(kind)
			},
		}
		service.finishJournalAndAudit(ctx, journalRoute{}, request, &Result{}, &operationErr)
		return operationErr
	}
	expired := expiredDeadline(t)

	journal := &recordingDueJournal{}
	reported := finish(expired, journal, stageFailure())
	if len(journal.completions) != 1 || journal.completions[0].ErrorReason == nil || *journal.completions[0].ErrorReason != string(FailureTimeoutElapsed) {
		t.Fatalf("terminal record after the deadline: %#v; want reason timeout_elapsed", journal.completions)
	}
	if kind, _ := FailureKindOf(operationFailure(expired, request.Operation, reported)); kind != FailureTimeoutElapsed {
		t.Fatalf("reported failure %q disagrees with the recorded timeout", kind)
	}

	journal = &recordingDueJournal{}
	reported = finish(context.Background(), journal, stageFailure())
	if len(journal.completions) != 1 || journal.completions[0].ErrorReason == nil || *journal.completions[0].ErrorReason != string(FailureRestoreProjectionRebuild) {
		t.Fatalf("terminal record before the deadline: %#v; want the stage reason", journal.completions)
	}
	if kind, _ := FailureKindOf(operationFailure(expired, request.Operation, reported)); kind != FailureRestoreProjectionRebuild {
		t.Fatalf("a deadline after the terminal record changed the reported failure to %q", kind)
	}

	journal = &recordingDueJournal{completionErr: errors.New("injected terminal evidence failure")}
	reported = finish(expired, journal, stageFailure())
	if kind, _ := FailureKindOf(operationFailure(expired, request.Operation, reported)); kind != FailureRestoreJournalWrite {
		t.Fatalf("failed terminal write after the deadline reported %q want %q", kind, FailureRestoreJournalWrite)
	}
	// Only a written terminal record marks a failure recorded.
	isRecorded := func(err error) bool {
		var failure *failure
		return errors.As(err, &failure) && failure.recorded
	}
	if isRecorded(reported) {
		t.Fatal("failure was marked recorded although its terminal record was not written")
	}
	if written := finish(context.Background(), &recordingDueJournal{}, stageFailure()); !isRecorded(written) {
		t.Fatal("failure with a written terminal record was not marked recorded")
	}
}

// TestFailedBundleCompletionRecordsTimeout_Unit checks the failed terminal
// record a restore bundle writes in its own journal: the failure it holds, and
// that it encodes with the restore generation and bindings its target was
// admitted under.
func TestFailedBundleCompletionRecordsTimeout_Unit(t *testing.T) {
	startedAt := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	service := Service{
		Now:                    func() time.Time { return startedAt.Add(time.Minute) },
		ProjectFailureEvidence: func(kind FailureKind) (string, string) { return "projected", string(kind) },
	}
	digest := strings.Repeat("a", 64)
	bindings := recovery.TargetBindingDigests{DatabaseSHA256: digest, ObjectStoreSHA256: digest, ReferencePackStorageSHA256: digest, ExportOutputsSHA256: digest}
	backup := recovery.BackupSet{BackupSetID: uuid.MustParse("00000000-0000-0000-0000-000000009303"), ConsistencyPointAt: startedAt.Add(-time.Hour)}
	settlement := bundleSettlement{
		run: bundleRestore{
			request:  RestoreBundleRequest{OperationID: uuid.MustParse("00000000-0000-0000-0000-000000009302")},
			input:    &bundleInput{backup: backup},
			bindings: bindings,
		},
		startedAt: startedAt,
		identity: recovery.RestoreTargetIdentity{
			TargetGenerationID:         uuid.MustParse("00000000-0000-0000-0000-000000009304"),
			RecoveryStateCatalogSHA256: strings.Repeat("b", 64), CodecRegistrySHA256: strings.Repeat("c", 64), BindingDigests: bindings,
		},
	}
	base := settlement.record(service, resultForStoredBackupSet(backup))
	stage := classifyRestoreFailure(&recovery.RestoreStageError{Stage: recovery.RestoreStepObjectStoreRestore, Cause: errors.New("object restore failed")}, false)
	for _, test := range []struct {
		name string
		ctx  context.Context
		want FailureKind
	}{
		{"after the deadline", expiredDeadline(t), FailureTimeoutElapsed},
		{"before the deadline", context.Background(), FailureRestoreObject},
	} {
		record, reported := service.failedBundleCompletion(test.ctx, stage, base)
		kind, _ := FailureKindOf(reported)
		if record.Result != ResultFailed || record.ErrorReason == nil || *record.ErrorReason != string(test.want) || kind != test.want {
			t.Fatalf("%s: record %#v reported %q; want both %q", test.name, record, kind, test.want)
		}
		body, err := EncodeRecoveryCompletion(record)
		if err != nil {
			t.Fatalf("%s: failed record cannot be written: %v", test.name, err)
		}
		written, err := DecodeRecoveryCompletion(body)
		if err != nil {
			t.Fatalf("%s: failed record cannot be read back: %v", test.name, err)
		}
		want := recovery.RestoreGenerationEvidence{TargetGenerationID: settlement.identity.TargetGenerationID, RecoveryStateCatalogSHA256: settlement.identity.RecoveryStateCatalogSHA256, CodecRegistrySHA256: settlement.identity.CodecRegistrySHA256}
		if written.RestoreGeneration == nil || *written.RestoreGeneration != want || written.TargetBindings == nil || *written.TargetBindings != bindings || written.BackupSetID == nil || *written.BackupSetID != backup.BackupSetID {
			t.Fatalf("%s: failed record holds generation %v, bindings %v and backup %v", test.name, written.RestoreGeneration, written.TargetBindings, written.BackupSetID)
		}
	}
}

// TestDueAttemptKeepsRecordedFailureWhenItsDeadlineEnds_Unit checks the due
// batch with an attempt whose terminal record was written before its deadline
// expired. The batch reports the recorded failure and still stops.
func TestDueAttemptKeepsRecordedFailureWhenItsDeadlineEnds_Unit(t *testing.T) {
	due := []recovery.BackupSet{
		dueBackupSet("00000000-0000-0000-0000-000000009311", time.Now().UTC()),
		dueBackupSet("00000000-0000-0000-0000-000000009312", time.Now().UTC().Add(time.Second)),
	}
	attempts := 0
	_, err := executeDueVerificationBatch(context.Background(), due, 10*time.Millisecond, uuid.New,
		func(ctx context.Context, backupSet recovery.BackupSet, _ uuid.UUID) (Result, error, bool) {
			attempts++
			recorded := recordedFailure(NewFailure(FailureVerificationObject, errors.New("object restore failed")))
			<-ctx.Done()
			return resultForStoredBackupSet(backupSet), recorded, false
		})
	if attempts != 1 {
		t.Fatalf("batch attempted %d backups after an attempt deadline want 1", attempts)
	}
	if kind, _ := FailureKindOf(err); kind != FailureVerificationObject {
		t.Fatalf("batch reported %q want the recorded %q", kind, FailureVerificationObject)
	}
}
