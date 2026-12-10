package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

// BackupPrune runs operator backup prune (Core 01 REQ-01-573) under the
// deployment recovery-operation exclusion.
func (service Service) BackupPrune(ctx context.Context, request BackupPruneRequest, progress ProgressSink) (Result, error) {
	result, err := service.backupPrune(ctx, request, progress)
	return result, operationFailure(ctx, OperationBackupPrune, err)
}

func (service Service) backupPrune(ctx context.Context, request BackupPruneRequest, progress ProgressSink) (outcome Result, operationErr error) {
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
	parsed := operationRequest{OperationID: request.OperationID, Operation: OperationBackupPrune, StartedAt: service.now(), SourceConfigPath: request.SourceConfigPath}
	// Prune does not replay: a run under a new operation ID does the same work.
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
	// Step 2: the newest intact set, in the order every selection uses. With
	// none intact, nothing is removed.
	reportProgress(progress, "catalog_select", 0, nil)
	catalog := recovery.NewBackupCatalog(recovery.NewStore(source.pool), source.backups, service.ExtensionBackups, service.RecoveryStateCatalog)
	newest, err := catalog.IntactRetainedBackup(ctx, parsed.StartedAt)
	if err != nil {
		return Result{}, classifyAdmissionFailure(err)
	}
	reportProgress(progress, "artifact_validate", 1, intPtr(1))
	outcome = resultForStoredBackupSet(newest)
	outcome.Status = ResultNoOp
	swept, err := service.sweepUnpublishedCandidates(ctx, source, lock, progress)
	if err != nil {
		return outcome, err
	}
	disposed, err := service.disposeExpiredBackupSets(ctx, source, lock, parsed.StartedAt, newest, progress)
	if err != nil {
		return outcome, err
	}
	if swept+disposed > 0 {
		outcome.Status = ResultSucceeded
	}
	return outcome, nil
}

// disposeExpiredBackupSets is steps 4 and 5. Step 4 deletes, in one
// transaction, every published set past its retained_until that is older than
// the newest intact set, with its restore-verification runs. Step 5 then
// removes those sets' artifacts. A failure or crash between the two leaves
// unpublished artifacts that the next prune's step 3 removes, because each
// set's candidate stays in the register.
func (service Service) disposeExpiredBackupSets(ctx context.Context, source *sourceRuntime, lock *operationLock, asOf time.Time, newest recovery.BackupSet, progress ProgressSink) (int, error) {
	reportProgress(progress, "backup_disposal", 0, nil)
	inventory, err := recovery.RequireBackupArtifactInventory(source.backups)
	if err != nil {
		return 0, NewFailure(FailurePruneBackupDisposal, err)
	}
	if err := lock.assertHeld(ctx); err != nil {
		return 0, err
	}
	disposed, err := recovery.NewStore(source.pool).DisposeExpiredBackupSets(ctx, asOf, newest)
	if err != nil {
		return 0, NewFailure(FailurePruneBackupDisposal, err)
	}
	total := len(disposed)
	for index, id := range disposed {
		if err := lock.assertHeld(ctx); err != nil {
			return index, err
		}
		if err := inventory.DeleteArtifactTree(ctx, recovery.BackupSetKeyPrefix+"/"+id.String()); err != nil {
			return index, NewFailure(FailurePruneBackupDisposal, err)
		}
		reportProgress(progress, "backup_disposal", index+1, &total)
	}
	return total, nil
}

// sweepUnpublishedCandidates is step 3: it removes the stored artifacts of
// each backup_set_id that this database's candidate register holds and no
// published backup set names. Any other child of the backup set prefix,
// including another database's candidates in a shared backup root, is kept.
func (service Service) sweepUnpublishedCandidates(ctx context.Context, source *sourceRuntime, lock *operationLock, progress ProgressSink) (int, error) {
	reportProgress(progress, "artifact_sweep", 0, nil)
	inventory, err := recovery.RequireBackupArtifactInventory(source.backups)
	if err != nil {
		return 0, NewFailure(FailurePruneArtifactSweep, err)
	}
	children, err := inventory.ListArtifactChildren(ctx, recovery.BackupSetKeyPrefix)
	if err != nil {
		return 0, NewFailure(FailurePruneArtifactSweep, err)
	}
	ids := make([]uuid.UUID, 0, len(children))
	for _, child := range children {
		id, err := uuid.Parse(child)
		if err == nil && id != uuid.Nil && id.String() == child {
			ids = append(ids, id)
		}
	}
	unpublished, err := recovery.NewStore(source.pool).UnpublishedBackupCandidates(ctx, ids)
	if err != nil {
		return 0, NewFailure(FailurePruneArtifactSweep, err)
	}
	total := len(unpublished)
	for index, id := range unpublished {
		if err := lock.assertHeld(ctx); err != nil {
			return index, err
		}
		if err := inventory.DeleteArtifactTree(ctx, recovery.BackupSetKeyPrefix+"/"+id.String()); err != nil {
			return index, NewFailure(FailurePruneArtifactSweep, err)
		}
		reportProgress(progress, "artifact_sweep", index+1, &total)
	}
	return total, nil
}
