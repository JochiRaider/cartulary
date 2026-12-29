package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

func (service Service) backupInspectLatest(ctx context.Context, parsed operationRequest, progress ProgressSink) (Result, error) {
	reportProgress(progress, "preflight", 0, nil)
	source, err := service.openSourceRuntime(ctx, parsed.SourceConfigPath)
	if err != nil {
		return Result{}, err
	}
	defer source.Close()
	reportProgress(progress, "catalog_select", 0, nil)
	verified, err := recovery.NewBackupCatalog(
		unlockedStore(source.pool),
		source.backups,
		service.ExtensionBackups,
		service.RecoveryStateCatalog,
		service.MigrationPosition,
	).RestoreCandidateBackup(ctx, service.now())
	if err != nil {
		return Result{}, classifyAdmissionFailure(err)
	}
	reportProgress(progress, "artifact_validate", 0, nil)
	reportProgress(progress, "finalize", 1, intPtr(1))
	return resultForBackupSet(verified.BackupSet(), "backup_attestation", "cartulary.backup_attestation.v1"), nil
}

func (service Service) backupCreate(ctx context.Context, parsed operationRequest, progress ProgressSink) (outcome Result, err error) {
	reportProgress(progress, "preflight", 0, nil)
	source, err := service.openSourceRuntime(ctx, parsed.SourceConfigPath)
	if err != nil {
		return Result{}, err
	}
	defer source.Close()
	lock, err := service.acquireOperationLock(ctx, source.pool)
	if err != nil {
		return Result{}, err
	}
	defer lock.release()
	// The candidate is allocated, and its ID recorded in the admission record,
	// before any artifact is written under it (Core 01 REQ-01-596 step 2). An
	// operation ID that already holds evidence is refused and writes neither;
	// the run then answers from that evidence.
	backupSetID := uuid.New()
	parsed.BackupSetID = &backupSetID
	prior, err := service.admitOperation(ctx, lock.journal(), parsed)
	if errors.Is(err, ErrOperationIdentityUsed) {
		return service.replayBackupCreate(ctx, lock, prior, progress)
	}
	if err != nil {
		return Result{}, err
	}
	defer func() {
		reportProgress(progress, "journal_write", 0, nil)
		service.finishJournalAndAudit(ctx, lock.journal(), parsed, outcome, &err)
		if err == nil {
			reportProgress(progress, "finalize", 1, intPtr(1))
		}
	}()
	if err := service.validateRecoveryStateCatalog(ctx, source.pool); err != nil {
		return Result{}, NewFailure(FailureBackupPublication, err)
	}
	consistencyPointAt := service.now()
	candidate := resultForCandidate(backupSetID, consistencyPointAt)
	captured, err := service.captureCandidate(ctx, source, backupSetID, consistencyPointAt, progress)
	if err != nil {
		return candidate, err
	}
	reportProgress(progress, "attestation_write", 0, nil)
	backupSet, err := lock.store().PublishCapturedBackup(ctx, captured)
	if err != nil {
		return candidate, NewFailure(FailureBackupAttestationWrite, fmt.Errorf("publish backup attestation: %w", err))
	}
	published := resultForBackupSet(backupSet, "backup_attestation", "cartulary.backup_attestation.v1")
	if _, err := service.lockedCatalog(lock, source.backups).VerifyBackupSet(ctx, backupSet); err != nil {
		return published, NewFailure(FailureBackupArtifactReadback, fmt.Errorf("verify captured backup durability: %w", err))
	}
	return published, nil
}

// captureCandidate opens the source's stores, captures the candidate backup
// set into backup storage, and closes the stores again. Nothing is published.
func (service Service) captureCandidate(ctx context.Context, source *sourceRuntime, backupSetID uuid.UUID, consistencyPointAt time.Time, progress ProgressSink) (recovery.CapturedBackup, error) {
	deployment := source.deployment
	if service.NewCapture == nil || deployment.OpenReferencePacks == nil || deployment.OpenExportOutputs == nil || service.OpenTemporaryWork == nil {
		return recovery.CapturedBackup{}, NewFailure(FailureBackupPublication, errors.New("backup capture assembly is unavailable"))
	}
	objectStore, err := service.setupObjectStore(ctx, deployment)
	if err != nil {
		return recovery.CapturedBackup{}, NewFailure(FailureBackupObject, fmt.Errorf("open object store: %w", err))
	}
	defer func() { _ = objectStore.Close() }()
	referencePacks, err := deployment.OpenReferencePacks()
	if err != nil {
		return recovery.CapturedBackup{}, NewFailure(FailureBackupObject, err)
	}
	defer referencePacks.Close()
	exports, err := deployment.OpenExportOutputs()
	if err != nil {
		return recovery.CapturedBackup{}, NewFailure(FailureBackupObject, err)
	}
	defer exports.Close()
	proofScratch, err := service.OpenTemporaryWork(deployment.TemporaryWorkPath)
	if err != nil {
		return recovery.CapturedBackup{}, NewFailure(FailureBackupPublication, err)
	}
	defer proofScratch.Close()
	capture, err := service.NewCapture(source.pool, objectStore, referencePacks, exports, source.backups, service.RecoveryStateCatalog, proofScratch)
	if err != nil {
		return recovery.CapturedBackup{}, NewFailure(FailureBackupPublication, err)
	}
	captured, err := capture.Capture(ctx, recovery.CaptureParams{
		SourceBindings:     deployment.targetBindings(),
		BackupSetID:        backupSetID,
		ConsistencyPointAt: consistencyPointAt,
		CreatedAt:          consistencyPointAt,
		RetainedUntil:      consistencyPointAt.Add(recovery.MinimumRetentionDuration),
		Phases:             phaseProgress(progress),
	})
	if err != nil {
		return recovery.CapturedBackup{}, classifyCaptureFailure(fmt.Errorf("capture backup: %w", err))
	}
	return captured, nil
}

// replayBackupCreate answers an exact retry from its succeeded terminal record,
// while the recorded backup set is still published, that is, not yet disposed
// of. Any other prior evidence fails closed. A replay writes nothing.
func (service Service) replayBackupCreate(ctx context.Context, lock *operationLock, prior RecoveryOperationEvidence, progress ProgressSink) (Result, error) {
	record := prior.Completion
	if record == nil || record.Result != ResultSucceeded || record.BackupSetID == nil || record.ConsistencyPointAt == nil {
		return Result{}, NewFailure(FailureBackupJournalWrite, ErrOperationIdentityUsed)
	}
	retained, err := lock.store().ListRetainedBackupSetMetadata(ctx)
	if err != nil {
		return Result{}, journalLookupFailure(ctx, FailureBackupJournalWrite, err)
	}
	for _, backupSet := range retained {
		if backupSet.BackupSetID != *record.BackupSetID || !backupSet.ConsistencyPointAt.Equal(*record.ConsistencyPointAt) {
			continue
		}
		reportProgress(progress, "journal_write", 0, nil)
		reportProgress(progress, "finalize", 1, intPtr(1))
		result := resultForBackupSet(backupSet, "backup_attestation", "cartulary.backup_attestation.v1")
		result.StartedAt, result.CompletedAt = &record.StartedAt, &record.CompletedAt
		return result, nil
	}
	return Result{}, NewFailure(FailureBackupJournalWrite, fmt.Errorf("%w: its backup set is no longer published", ErrOperationIdentityUsed))
}
