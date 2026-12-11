package recovery

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"sort"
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
				runner:        &RestoreRunner{},
				storage:       storage,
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
	// The run row is the authority for what a run's key prefix holds (Core 01
	// REQ-01-578): an unrecorded run owns its prefix, and a recorded run's
	// artifact is never touched.
	t.Run("an unrecorded run owns its key prefix", func(t *testing.T) {
		completedAt := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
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
		backupSet := BackupSet{BackupSetID: uuid.New(), ConsistencyPointAt: completedAt.Add(-time.Hour), IntegrityManifestSHA256: strings.Repeat("8", 64)}
		attest := func(storage *attestationStorage, repository *attestationRepository, runID uuid.UUID) (RestoreVerificationResult, error) {
			service := &RestoreVerificationService{verifications: repository, runner: &RestoreRunner{}, storage: storage, now: func() time.Time { return completedAt }}
			return service.updateAttestation(context.Background(), verificationOutcome{
				runID: runID, backupSet: backupSet, restoreResult: RestoreResult{BackupSet: backupSet},
				basis: basis, basisSHA256: basisSHA256, startedAt: completedAt.Add(-time.Minute),
			})
		}
		requireAttestationFailure := func(t *testing.T, err error, cause error) {
			t.Helper()
			var stageErr *RestoreStageError
			if !errors.As(err, &stageErr) || stageErr.Stage != RestoreStepAttestationUpdate || !errors.Is(err, cause) {
				t.Fatalf("attestation failure got %v want stage %q with cause %v", err, RestoreStepAttestationUpdate, cause)
			}
		}
		runID := uuid.New()
		// The key names the run and the artifact's result (Core 01
		// REQ-01-578), and a recorded state names exactly the artifact under
		// its own result.
		key := "backup_sets/" + backupSet.BackupSetID.String() + "/restore_verifications/" + runID.String() + "/pass/restore_verification.json"
		if got := RestoreVerificationArtifactKey(backupSet.BackupSetID, runID, "pass"); got != key {
			t.Fatalf("verification artifact key got %q want %q", got, key)
		}
		for state, want := range map[VerificationState]string{VerificationVerified: "pass", VerificationFailed: "fail"} {
			if got, err := RestoreVerificationEvidencePath(runID, state); err != nil || got != runID.String()+"/"+want+"/restore_verification.json" {
				t.Errorf("evidence path of a %s run got %q, %v", state, got, err)
			}
		}
		if got, err := RestoreVerificationEvidencePath(runID, VerificationUnverified); err == nil {
			t.Errorf("an unverified state named evidence %q", got)
		}

		// A recording failure after a pass returns neither a run ID nor an
		// artifact proof, so nothing reports the artifact it leaves stored.
		storage, repository := &attestationStorage{}, &attestationRepository{err: injected}
		result, err := attest(storage, repository, runID)
		requireAttestationFailure(t, err, injected)
		if result.RunID != uuid.Nil || result.ArtifactProof.Key != "" {
			t.Fatalf("an unrecorded verification returned a run or an artifact proof: %#v", result)
		}
		if _, stored := storage.stored[key]; !stored || len(storage.stored) != 1 {
			t.Fatalf("the unrecorded attempt left %v, want its artifact alone", storage.keys())
		}

		// The same run replaces its own leftover and is recorded.
		repository.err = nil
		result, err = attest(storage, repository, runID)
		if err != nil {
			t.Fatalf("a retry under the same run ID was blocked by its leftover: %v", err)
		}
		if result.RunID != runID || result.ArtifactProof.Key != key || len(storage.stored) != 1 || len(repository.rows) != 1 {
			t.Fatalf("retry result %#v stored %v rows %d, want the run recorded with one artifact", result, storage.keys(), len(repository.rows))
		}
		if recorded := repository.recorded[len(repository.recorded)-1]; recorded.RestoreVerificationRunID != runID || recorded.VerificationState != VerificationVerified {
			t.Fatalf("retry recorded %#v, want run %s verified", recorded, runID)
		}
		if !slices.Contains(storage.clears, RestoreVerificationRunPrefix(backupSet.BackupSetID, runID)) {
			t.Fatalf("retry cleared %v, want its own run prefix", storage.clears)
		}
		evidence := storage.stored[key]

		// A recorded run keeps its artifact: a further attempt under the ID
		// fails and touches neither the artifact nor any row.
		writes, clears, records := storage.writes, len(storage.clears), len(repository.recorded)
		result, err = attest(storage, repository, runID)
		requireAttestationFailure(t, err, errRestoreVerificationRunRecorded)
		if result.RunID != uuid.Nil || storage.writes != writes || len(storage.clears) != clears || len(repository.recorded) != records || string(storage.stored[key]) != string(evidence) {
			t.Fatalf("an attempt under a recorded run changed its evidence: writes %d->%d clears %d->%d records %d->%d", writes, storage.writes, clears, len(storage.clears), records, len(repository.recorded))
		}

		// A write that reports an error after it stored the artifact leaves
		// nothing beside the failed record, and returns no artifact proof.
		failedRun := uuid.New()
		storage, repository = &attestationStorage{err: injected, storeThenFail: true}, &attestationRepository{}
		result, err = attest(storage, repository, failedRun)
		requireAttestationFailure(t, err, injected)
		if len(storage.stored) != 0 || result.RunID != failedRun || result.ArtifactProof.Key != "" {
			t.Fatalf("a failed write left %v and returned %#v, want nothing stored, the run ID and no proof", storage.keys(), result)
		}
		if len(repository.recorded) != 1 || repository.recorded[0].VerificationState != VerificationFailed {
			t.Fatalf("a failed write recorded %#v, want one failed record", repository.recorded)
		}

		// A failed verification stores its artifact under the fail result.
		failedRestoreRun := uuid.New()
		storage, repository = &attestationStorage{}, &attestationRepository{}
		failedService := &RestoreVerificationService{verifications: repository, runner: &RestoreRunner{}, storage: storage, now: func() time.Time { return completedAt }}
		if _, err := failedService.updateAttestation(context.Background(), verificationOutcome{
			runID: failedRestoreRun, backupSet: backupSet, restoreResult: RestoreResult{BackupSet: backupSet}, restoreErr: injected,
			basis: basis, basisSHA256: basisSHA256, startedAt: completedAt.Add(-time.Minute),
		}); !errors.Is(err, injected) {
			t.Fatalf("a failed verification returned %v, want its restore failure", err)
		}
		if failKey := RestoreVerificationArtifactKey(backupSet.BackupSetID, failedRestoreRun, "fail"); len(storage.stored) != 1 || storage.stored[failKey] == nil {
			t.Fatalf("a failed verification stored %v, want %s alone", storage.keys(), failKey)
		}

		// When the clear after such a write fails as well, the write failure
		// stays the cause and the clear failure is only in the message.
		clearFailure := errors.New("injected clear failure")
		storage, repository = &attestationStorage{err: injected, storeThenFail: true, clearErrAfterWrite: clearFailure}, &attestationRepository{}
		_, err = attest(storage, repository, uuid.New())
		requireAttestationFailure(t, err, injected)
		if errors.Is(err, clearFailure) || !strings.Contains(err.Error(), clearFailure.Error()) {
			t.Fatalf("clear failure is not message-only: %v", err)
		}

		// Without an answer about the run, nothing is cleared: the exclusive
		// write decides, and whatever is stored stays.
		unknownRun := uuid.New()
		unknownKey := RestoreVerificationArtifactKey(backupSet.BackupSetID, unknownRun, "pass")
		storage, repository = &attestationStorage{stored: map[string][]byte{unknownKey: []byte("kept")}}, &attestationRepository{lookupErr: injected}
		_, err = attest(storage, repository, unknownRun)
		requireAttestationFailure(t, err, fs.ErrExist)
		if len(storage.clears) != 0 || string(storage.stored[unknownKey]) != "kept" {
			t.Fatalf("an attempt without an answer cleared %v and left %q", storage.clears, storage.stored[unknownKey])
		}

		// A run of another backup set under the same ID does not make this
		// set's prefix recorded.
		otherSetRun := uuid.New()
		repository = &attestationRepository{rows: map[uuid.UUID]uuid.UUID{otherSetRun: uuid.New()}}
		storage = &attestationStorage{}
		if _, err := attest(storage, repository, otherSetRun); err != nil {
			t.Fatalf("a run recorded for another backup set blocked this one: %v", err)
		}
	})

	// A stage that an inner step set survives an outer label, so the first
	// step that failed names the failure.
	inner := restoreStageFailure(RestoreStepObjectStoreRestore, injected)
	var stage *RestoreStageError
	if outer := restoreStageFailure(RestoreStepPostgresRestore, fmt.Errorf("atomic restore: %w", inner)); !errors.As(outer, &stage) || stage.Stage != RestoreStepObjectStoreRestore || !errors.Is(outer, injected) {
		t.Fatalf("outer label replaced the inner stage: %v", outer)
	}
}

// attestationStorage is exclusive-write backup storage with the artifact
// inventory. A failing write can still store its artifact.
type attestationStorage struct {
	err                error
	storeThenFail      bool
	clearErrAfterWrite error
	writes             int
	stored             map[string][]byte
	clears             []string
}

func (storage *attestationStorage) WriteArtifact(_ context.Context, key string, body []byte, contentType string) (BackupArtifactProof, error) {
	storage.writes++
	if _, exists := storage.stored[key]; exists {
		return BackupArtifactProof{}, fmt.Errorf("write backup artifact: %w", fs.ErrExist)
	}
	if storage.err == nil || storage.storeThenFail {
		if storage.stored == nil {
			storage.stored = map[string][]byte{}
		}
		storage.stored[key] = append([]byte(nil), body...)
	}
	if storage.err != nil {
		return BackupArtifactProof{}, storage.err
	}
	return BackupArtifactProof{Key: key, SHA256: sha256Hex(body), SizeBytes: int64(len(body)), ContentType: contentType}, nil
}

func (storage *attestationStorage) ReadArtifact(context.Context, string, int64) ([]byte, error) {
	return nil, errors.New("attestation storage is write-only")
}

func (storage *attestationStorage) ListArtifactChildren(_ context.Context, parent string) ([]string, error) {
	names := []string{}
	for key := range storage.stored {
		if rest, under := strings.CutPrefix(key, parent+"/"); under {
			name, _, _ := strings.Cut(rest, "/")
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	return names, nil
}

func (storage *attestationStorage) DeleteArtifactTree(_ context.Context, parent string) error {
	if storage.writes > 0 && storage.clearErrAfterWrite != nil {
		return storage.clearErrAfterWrite
	}
	storage.clears = append(storage.clears, parent)
	for key := range storage.stored {
		if strings.HasPrefix(key, parent+"/") {
			delete(storage.stored, key)
		}
	}
	return nil
}

func (storage *attestationStorage) keys() []string {
	keys := make([]string, 0, len(storage.stored))
	for key := range storage.stored {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// attestationRepository keeps every completion it was asked to record and,
// in rows, the runs whose record succeeded, by backup set.
type attestationRepository struct {
	err       error
	lookupErr error
	recorded  []CreateRestoreVerificationRunParams
	rows      map[uuid.UUID]uuid.UUID
}

func (repository *attestationRepository) RecordRestoreVerificationCompletion(_ context.Context, params CreateRestoreVerificationRunParams) (BackupSet, error) {
	repository.recorded = append(repository.recorded, params)
	if repository.err != nil {
		return BackupSet{}, repository.err
	}
	if repository.rows == nil {
		repository.rows = map[uuid.UUID]uuid.UUID{}
	}
	repository.rows[params.RestoreVerificationRunID] = params.BackupSetID
	return BackupSet{BackupSetID: params.BackupSetID}, nil
}

func (repository *attestationRepository) RecordedRestoreVerificationRuns(_ context.Context, backupSetID uuid.UUID, runIDs []uuid.UUID) ([]uuid.UUID, error) {
	if repository.lookupErr != nil {
		return nil, repository.lookupErr
	}
	recorded := []uuid.UUID{}
	for _, id := range runIDs {
		if repository.rows[id] == backupSetID {
			recorded = append(recorded, id)
		}
	}
	return recorded, nil
}
