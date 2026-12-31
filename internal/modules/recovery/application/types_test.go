package application

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

func TestFailureKindsAreClosedUniqueAndRoundTrip_Unit(t *testing.T) {
	kinds := AllFailureKinds()
	if len(kinds) == 0 {
		t.Fatal("failure kind catalog is empty")
	}

	seen := make(map[FailureKind]struct{}, len(kinds))
	for _, kind := range kinds {
		if !kind.valid() {
			t.Fatalf("catalog contains invalid failure kind %q", kind)
		}
		if _, duplicate := seen[kind]; duplicate {
			t.Fatalf("catalog contains duplicate failure kind %q", kind)
		}
		seen[kind] = struct{}{}

		cause := errors.New("typed recovery failure")
		failure := NewFailure(kind, cause)
		got, ok := FailureKindOf(failure)
		if !ok || got != kind {
			t.Fatalf("failure kind round trip got (%q, %t) want (%q, true)", got, ok, kind)
		}
		if !errors.Is(failure, cause) {
			t.Fatalf("typed failure %q did not preserve its cause", kind)
		}
	}

	kinds[0] = "mutated"
	if AllFailureKinds()[0] == "mutated" {
		t.Fatal("failure kind catalog escaped by reference")
	}
}

func TestEnsureFailurePreservesTypedFailureAndClassifiesDeadline_Unit(t *testing.T) {
	typed := NewFailure(FailureBackupObject, errors.New("object capture failed"))
	if got := ensureFailure(FailureBackupPublication, typed); got != typed {
		t.Fatal("ensureFailure replaced an existing typed failure")
	}

	deadline := ensureFailure(FailureBackupPublication, context.DeadlineExceeded)
	kind, ok := FailureKindOf(deadline)
	if !ok || kind != FailureTimeoutElapsed {
		t.Fatalf("deadline failure got (%q, %t) want (%q, true)", kind, ok, FailureTimeoutElapsed)
	}
	if !errors.Is(deadline, context.DeadlineExceeded) {
		t.Fatal("deadline failure did not preserve context deadline cause")
	}
}

func TestTerminalEvidenceFailureOverridesPriorOperationFailureKind_Unit(t *testing.T) {
	service := Service{
		NewEvidenceRepository: func(dbport.DB) (RecoveryEvidenceRepository, error) {
			return failingCompletionRepository{}, nil
		},
		ProjectFailureEvidence: func(FailureKind) (string, string) {
			return "restore_failed", "invariant_check_failed"
		},
	}
	operationErr := NewFailure(FailureRestoreInvariantCheck, errors.New("restore invariant failed"))
	service.finishJournalAndAudit(
		context.Background(),
		journalRoute{},
		operationRequest{
			OperationID: uuid.MustParse("00000000-0000-0000-0000-000000004286"),
			Operation:   OperationRestoreLatest,
			StartedAt:   time.Date(2026, 7, 29, 5, 0, 0, 0, time.UTC),
		},
		&Result{},
		&operationErr,
	)
	kind, ok := FailureKindOf(operationErr)
	if !ok || kind != FailureRestoreJournalWrite {
		t.Fatalf("terminal evidence failure kind got (%q, %t) want (%q, true)", kind, ok, FailureRestoreJournalWrite)
	}

	t.Run("target completion failure after a successful terminal record", func(t *testing.T) {
		backup := recovery.BackupSet{BackupSetID: uuid.MustParse("00000000-0000-0000-0000-000000004287"), ConsistencyPointAt: time.Date(2026, 7, 29, 4, 0, 0, 0, time.UTC)}
		generation := recovery.RecoveryGenerationIdentity{RecoveryStateCatalogSHA256: strings.Repeat("9", 64), CodecRegistrySHA256: strings.Repeat("8", 64)}
		request := operationRequest{OperationID: uuid.MustParse("00000000-0000-0000-0000-000000004288"), Operation: OperationRestoreLatest, StartedAt: time.Date(2026, 7, 29, 5, 0, 0, 0, time.UTC)}
		identity := recovery.RestoreTargetIdentity{
			TargetGenerationID: uuid.MustParse("00000000-0000-0000-0000-000000004289"), Purpose: RestoreTargetPurpose, Operation: string(request.Operation), OperationID: request.OperationID, BackupSetID: backup.BackupSetID,
			RecoveryStateCatalogSHA256: generation.RecoveryStateCatalogSHA256, CodecRegistrySHA256: generation.CodecRegistrySHA256,
			BindingDigests: recovery.TargetBindingDigests{DatabaseSHA256: strings.Repeat("1", 64), ObjectStoreSHA256: strings.Repeat("2", 64), ReferencePackStorageSHA256: strings.Repeat("3", 64), ExportOutputsSHA256: strings.Repeat("4", 64)},
		}
		repository := &appendingCompletionRepository{}
		service := Service{NewEvidenceRepository: func(dbport.DB) (RecoveryEvidenceRepository, error) { return repository, nil }}
		outcome := resultForAdmittedRestore(resultForStoredBackupSet(backup), identity, backup)
		var operationErr error
		// The fence never committed a payload, so Complete refuses it.
		service.finishAdmittedRestore(context.Background(), journalRoute{}, request, &outcome, &operationErr, &recovery.FencedRestore{}, identity, generation)
		if len(repository.appended) != 1 || repository.appended[0].Result != ResultSucceeded {
			t.Fatalf("terminal records %#v; want one success", repository.appended)
		}
		if _, err := targetCompletionProof(repository.appended[0], identity, generation); err != nil {
			t.Fatalf("the recorded success does not prove completion: %v", err)
		}
		if kind, _ := FailureKindOf(operationErr); kind != FailureRestoreJournalWrite || !errors.Is(operationErr, recovery.ErrTargetIncomplete) {
			t.Fatalf("failed target completion reported %v (kind %q); want %q keeping the cause", operationErr, kind, FailureRestoreJournalWrite)
		}
		if outcome.Recorded != nil {
			t.Fatalf("failed target completion took the times %v of the succeeded record", *outcome.Recorded)
		}
	})
}

type appendingCompletionRepository struct{ appended []RecoveryCompletionRecord }

func (*appendingCompletionRepository) AppendAdmission(context.Context, RecoveryAdmissionRecord, AdmissionRule) (RecoveryOperationEvidence, error) {
	return RecoveryOperationEvidence{}, nil
}

func (repository *appendingCompletionRepository) AppendCompletion(_ context.Context, record RecoveryCompletionRecord) error {
	repository.appended = append(repository.appended, record)
	return nil
}

func (*appendingCompletionRepository) FindEvidence(context.Context, uuid.UUID, Operation, *string) (RecoveryOperationEvidence, error) {
	return RecoveryOperationEvidence{}, errors.New("evidence lookup is outside this fixture")
}

type failingCompletionRepository struct{}

func (failingCompletionRepository) AppendAdmission(context.Context, RecoveryAdmissionRecord, AdmissionRule) (RecoveryOperationEvidence, error) {
	return RecoveryOperationEvidence{}, nil
}

func (failingCompletionRepository) AppendCompletion(context.Context, RecoveryCompletionRecord) error {
	return errors.New("injected terminal evidence failure")
}

func (failingCompletionRepository) FindEvidence(context.Context, uuid.UUID, Operation, *string) (RecoveryOperationEvidence, error) {
	return RecoveryOperationEvidence{}, errors.New("evidence lookup is outside this fixture")
}
