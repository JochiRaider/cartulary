package application

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

func (service Service) BackupExportLatest(ctx context.Context, request BackupExportLatestRequest, progress ProgressSink) (Result, error) {
	result, err := service.backupExportLatest(ctx, request, progress)
	return result, operationFailure(ctx, OperationBackupExportLatest, err)
}

func (service Service) backupExportLatest(ctx context.Context, request BackupExportLatestRequest, progress ProgressSink) (outcome Result, operationErr error) {
	reportProgress(progress, "preflight", 0, nil)
	source, err := service.openSourceRuntime(ctx, request.SourceConfigPath)
	if err != nil {
		return Result{}, err
	}
	defer source.Close()
	lock, err := service.acquireOperationLock(ctx, source.pool)
	if err != nil {
		return Result{}, err
	}
	defer lock.release()
	parsed := operationRequest{OperationID: request.OperationID, Operation: OperationBackupExportLatest, StartedAt: service.now(), SourceConfigPath: request.SourceConfigPath, ArtifactKinds: []string{"recovery_transfer"}}
	// An export does not replay: its completion record does not bind the
	// published transfer's bytes.
	if err := service.requireUnusedOperation(ctx, source.pool, parsed); err != nil {
		return Result{}, err
	}
	if err := service.recordRecoveryStart(ctx, source.pool, parsed); err != nil {
		return Result{}, err
	}
	defer func() {
		reportProgress(progress, "journal_write", 0, nil)
		service.finishJournalAndAudit(ctx, source.pool, parsed, outcome, &operationErr)
		if operationErr == nil {
			reportProgress(progress, "finalize", 1, intPtr(1))
		}
	}()
	if service.NewTransferDirectory == nil || service.ReleaseIdentity == nil {
		return Result{}, NewFailure(FailureTransferPublication, errors.New("transfer composition unavailable"))
	}
	release, err := service.ReleaseIdentity()
	if err != nil {
		return Result{}, NewFailure(FailureTransferReleaseMismatch, err)
	}
	reportProgress(progress, "catalog_select", 0, nil)
	catalog := recovery.NewBackupCatalog(recovery.NewStore(source.pool), source.backups, service.ExtensionBackups, service.RecoveryStateCatalog)
	backupSet, err := catalog.IntactRetainedBackup(ctx, service.now())
	if err != nil {
		return Result{}, classifyAdmissionFailure(err)
	}
	outcome = resultForStoredBackupSet(backupSet)
	// The stage is named by this operation's ID. Creating it first removes
	// the stages of this deployment's earlier exports in the same parent: the
	// lock proves none of them is running.
	owner, err := service.exportStageOwner(source.pool, request.OperationID)
	if err != nil {
		return outcome, NewFailure(FailureTransferPublication, err)
	}
	destination, err := service.NewTransferDirectory(ctx, request.OutputDirectory, request.OperationID, owner)
	if err != nil {
		return outcome, NewFailure(FailureTransferPublication, err)
	}
	defer func() {
		if err := destination.Close(); err != nil && operationErr == nil {
			operationErr = NewFailure(FailureTransferPublication, err)
		}
	}()
	reportProgress(progress, "artifact_validate", 0, nil)
	reportProgress(progress, "transfer_copy", 0, nil)
	if err := catalog.ExportTransfer(ctx, backupSet, release, service.now(), destination); err != nil {
		return outcome, NewFailure(FailureTransferCopy, err)
	}
	if err := lock.assertHeld(ctx); err != nil {
		return outcome, err
	}
	if err := destination.Publish(ctx); err != nil {
		return outcome, NewFailure(FailureTransferPublication, err)
	}
	outcome = resultForBackupSet(backupSet, "recovery_transfer", recovery.TransferManifestSchemaID)
	return outcome, nil
}

// exportStageOwner proves ownership of an export stage from the journal: the
// stage's operation ID must be another export with an authenticated admission
// record in this deployment's journal.
func (service Service) exportStageOwner(pool PostgresPool, current uuid.UUID) (recovery.TransferStageOwner, error) {
	repository, err := service.evidenceRepository(pool)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, operationID uuid.UUID) (bool, error) {
		if operationID == current {
			return false, nil
		}
		evidence, err := repository.FindEvidence(ctx, operationID, OperationBackupExportLatest, nil)
		if err != nil {
			return false, err
		}
		return evidence.Admitted, nil
	}, nil
}
