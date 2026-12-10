package recovery

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestVerificationAttestationFailuresKeepTheirCause_Unit covers the attestation
// update after a verification: the artifact write and the completion record.
// After a pass, either failure carries RestoreStepAttestationUpdate. After an
// earlier failure, that failure stays primary.
func TestVerificationAttestationFailuresKeepTheirCause_Unit(t *testing.T) {
	injected := errors.New("injected attestation failure")
	restoreCause := errors.New("injected restore failure")
	for _, test := range []struct {
		name       string
		restoreErr error
		writeErr   error
		recordErr  error
		wantStage  RestoreStep
		wantCause  error
		wantState  VerificationState
		wantRecord bool
	}{
		{name: "pass", wantState: VerificationVerified, wantRecord: true},
		{name: "artifact write after a pass", writeErr: injected, wantStage: RestoreStepAttestationUpdate, wantCause: injected, wantState: VerificationFailed, wantRecord: true},
		{name: "completion record after a pass", recordErr: injected, wantStage: RestoreStepAttestationUpdate, wantCause: injected, wantState: VerificationVerified, wantRecord: true},
		{name: "completion record finds no backup", recordErr: ErrBackupSetNotFound, wantStage: RestoreStepAttestationUpdate, wantCause: ErrBackupSetNotFound, wantState: VerificationVerified, wantRecord: true},
		{name: "artifact write after a failed restore", restoreErr: restoreStageFailure(RestoreStepPostgresRestore, restoreCause), writeErr: injected, wantStage: RestoreStepPostgresRestore, wantCause: restoreCause, wantState: VerificationFailed, wantRecord: true},
		{name: "failure record after a failed restore", restoreErr: restoreStageFailure(RestoreStepPostgresRestore, restoreCause), recordErr: injected, wantStage: RestoreStepPostgresRestore, wantCause: restoreCause, wantState: VerificationFailed, wantRecord: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			completedAt := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
			storage := &attestationStorage{err: test.writeErr}
			repository := &attestationRepository{err: test.recordErr}
			service := &RestoreVerificationService{
				verifications: repository,
				runner:        &RestoreRunner{storage: storage},
				now:           func() time.Time { return completedAt },
			}
			basis := RestoreVerificationBasis{
				ApplicationCryptoFormat:           ApplicationCryptoFormatID,
				MechanismID:                       BackupMechanismID,
				DatabaseBindingSHA256:             strings.Repeat("1", 64),
				ObjectStoreBindingSHA256:          strings.Repeat("2", 64),
				ReferencePackStorageBindingSHA256: strings.Repeat("3", 64),
				ExportOutputsBindingSHA256:        strings.Repeat("4", 64),
				BackupStorageBindingSHA256:        strings.Repeat("5", 64),
				RecoveryStateCatalogSHA256:        strings.Repeat("6", 64),
				CodecRegistrySHA256:               strings.Repeat("7", 64),
			}
			basisSHA256, err := basis.SHA256()
			if err != nil {
				t.Fatal(err)
			}
			backupSet := BackupSet{
				BackupSetID:             uuid.New(),
				ConsistencyPointAt:      completedAt.Add(-time.Hour),
				IntegrityManifestSHA256: strings.Repeat("8", 64),
			}
			_, err = service.updateAttestation(context.Background(), verificationOutcome{
				runID:         uuid.New(),
				backupSet:     backupSet,
				restoreResult: RestoreResult{BackupSet: backupSet},
				restoreErr:    test.restoreErr,
				basis:         basis,
				basisSHA256:   basisSHA256,
				startedAt:     completedAt.Add(-time.Minute),
			})
			if test.wantCause == nil {
				if err != nil {
					t.Fatalf("passing verification failed its attestation update: %v", err)
				}
			} else {
				var stageErr *RestoreStageError
				if !errors.As(err, &stageErr) || stageErr.Stage != test.wantStage || !errors.Is(err, test.wantCause) {
					t.Fatalf("attestation failure got %v (stage %#v) want stage %q with cause %v", err, stageErr, test.wantStage, test.wantCause)
				}
				// A later attestation failure is reported only in the message.
				if test.restoreErr != nil && (errors.Is(err, injected) || !strings.Contains(err.Error(), injected.Error())) {
					t.Fatalf("secondary attestation failure is not message-only: %v", err)
				}
			}
			if len(repository.recorded) != 1 || repository.recorded[0].VerificationState != test.wantState {
				t.Fatalf("completion records got %#v want one %q record", repository.recorded, test.wantState)
			}
			if storage.writes != 1 {
				t.Fatalf("verification artifact writes got %d want 1", storage.writes)
			}
		})
	}
	// A stage that an inner step set survives an outer label, so the first
	// step that failed names the failure.
	inner := restoreStageFailure(RestoreStepObjectStoreRestore, injected)
	var stage *RestoreStageError
	if outer := restoreStageFailure(RestoreStepPostgresRestore, fmt.Errorf("atomic restore: %w", inner)); !errors.As(outer, &stage) || stage.Stage != RestoreStepObjectStoreRestore || !errors.Is(outer, injected) {
		t.Fatalf("outer label replaced the inner stage: %v", outer)
	}
}

type attestationStorage struct {
	err    error
	writes int
}

func (storage *attestationStorage) WriteArtifact(_ context.Context, key string, body []byte, contentType string) (BackupArtifactProof, error) {
	storage.writes++
	if storage.err != nil {
		return BackupArtifactProof{}, storage.err
	}
	return BackupArtifactProof{Key: key, SHA256: sha256Hex(body), SizeBytes: int64(len(body)), ContentType: contentType}, nil
}

func (storage *attestationStorage) ReadArtifact(context.Context, string, int64) ([]byte, error) {
	return nil, errors.New("attestation storage is write-only")
}

type attestationRepository struct {
	err      error
	recorded []CreateRestoreVerificationRunParams
}

func (repository *attestationRepository) RecordRestoreVerificationCompletion(_ context.Context, params CreateRestoreVerificationRunParams) (BackupSet, error) {
	repository.recorded = append(repository.recorded, params)
	if repository.err != nil {
		return BackupSet{}, repository.err
	}
	return BackupSet{BackupSetID: params.BackupSetID}, nil
}
