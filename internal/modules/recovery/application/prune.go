package application

import (
	"cmp"
	"context"
	"fmt"
	"strings"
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
	if _, err := service.admitOperation(ctx, lock.journal(), parsed); err != nil {
		return Result{}, err
	}
	defer func() {
		reportProgress(progress, "journal_write", 0, nil)
		service.finishJournalAndAudit(ctx, lock.journal(), parsed, &outcome, &operationErr)
		if operationErr == nil {
			reportProgress(progress, "finalize", 1, intPtr(1))
		}
	}()
	// Step 2: the newest intact set, in the order every selection uses. With
	// none intact, nothing is removed.
	reportProgress(progress, "catalog_select", 0, nil)
	catalog := service.lockedCatalog(lock, source.backups)
	intact, err := catalog.IntactRetainedBackup(ctx, parsed.StartedAt)
	if err != nil {
		return Result{}, classifyAdmissionFailure(err)
	}
	newest := intact.BackupSet()
	reportProgress(progress, "artifact_validate", 1, intPtr(1))
	outcome = resultForStoredBackupSet(newest)
	outcome.Status = ResultNoOp
	// A leftover that cannot be listed or removed does not stop steps 4 and
	// 5; the operation completes them and then fails with the sweep's
	// failure. Only a lost lock stops the operation at once.
	swept, sweepErr, err := service.sweepLeftovers(ctx, source, lock, progress)
	if err != nil {
		return outcome, err
	}
	disposed, err := service.disposeExpiredBackupSets(ctx, source, lock, parsed.StartedAt, newest, progress)
	if err != nil {
		if sweepErr != nil {
			err = fmt.Errorf("%w; additionally %v", err, sweepErr)
		}
		return outcome, err
	}
	if sweepErr != nil {
		return outcome, NewFailure(FailurePruneArtifactSweep, sweepErr)
	}
	if swept+disposed > 0 {
		outcome.Status = ResultSucceeded
	}
	return outcome, nil
}

// disposeExpiredBackupSets is steps 4 and 5. Step 4 deletes, in one
// transaction, every published set past its retained_until that is older than
// the newest intact set, with its restore-verification runs. Step 5 then
// removes those sets' artifacts. A set is unpublished before its artifacts
// go, so no reader finds a published set with artifacts missing. A failure or
// crash between the two steps leaves unpublished artifacts, and the next
// prune's step 3 removes them: every published set's backup_set_id references
// a candidate register row, which is never deleted, and a restore brings no
// backup set into a database.
func (service Service) disposeExpiredBackupSets(ctx context.Context, source *sourceRuntime, lock *operationLock, asOf time.Time, newest recovery.BackupSet, progress ProgressSink) (int, error) {
	reportProgress(progress, "backup_disposal", 0, nil)
	inventory, err := recovery.RequireBackupArtifactInventory(source.backups)
	if err != nil {
		return 0, NewFailure(FailurePruneBackupDisposal, err)
	}
	disposed, err := lock.store().DisposeExpiredBackupSets(ctx, asOf, newest)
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

// sweepLeftovers is step 3. It removes only stored artifacts under a
// backup_set_id that this database's candidate register holds: the whole tree
// when no published backup set names the ID, and otherwise every entry under
// the set's restore-verification prefix except the artifacts that recorded
// verification state names (Core 01 REQ-01-573 and REQ-01-578). The keep
// list comes only from run rows read on the lock's connection. Any other
// child of the backup set prefix, including another database's sets in a
// shared backup root, is kept.
//
// Every removal is planned before the first one, so progress counts against
// a known total. An entry that cannot be listed or removed is skipped and
// the sweep goes on; the first such failure is returned as sweepErr. err is
// a failure that ends the operation: the lock is gone.
func (service Service) sweepLeftovers(ctx context.Context, source *sourceRuntime, lock *operationLock, progress ProgressSink) (removed int, sweepErr error, err error) {
	reportProgress(progress, "artifact_sweep", 0, nil)
	inventory, err := recovery.RequireBackupArtifactInventory(source.backups)
	if err != nil {
		return 0, err, nil
	}
	leftovers, sweepErr := plannedLeftovers(ctx, inventory, lock.store())
	total := len(leftovers)
	for index, prefix := range leftovers {
		if err := lock.assertHeld(ctx); err != nil {
			return removed, sweepErr, err
		}
		if err := inventory.DeleteArtifactTree(ctx, prefix); err != nil {
			sweepErr = cmp.Or(sweepErr, err)
		} else {
			removed++
		}
		reportProgress(progress, "artifact_sweep", index+1, &total)
	}
	return removed, sweepErr, nil
}

// plannedLeftovers lists what step 3 removes, set by set. A set whose
// entries cannot be listed, or whose runs cannot be read, contributes what
// was planned before the failure, and the next set is still planned.
func plannedLeftovers(ctx context.Context, inventory recovery.BackupArtifactInventory, store *recovery.Store) ([]string, error) {
	ids, err := listedArtifactIDs(ctx, inventory, recovery.BackupSetKeyPrefix)
	if err != nil {
		return nil, err
	}
	candidates, err := store.RegisteredBackupCandidates(ctx, ids)
	if err != nil {
		return nil, err
	}
	var leftovers []string
	var failure error
	for _, candidate := range candidates {
		if !candidate.Published {
			leftovers = append(leftovers, recovery.BackupSetKeyPrefix+"/"+candidate.BackupSetID.String())
			continue
		}
		planned, err := verificationLeftovers(ctx, inventory, store, candidate.BackupSetID)
		leftovers = append(leftovers, planned...)
		failure = cmp.Or(failure, err)
	}
	return leftovers, failure
}

// verificationLeftovers lists every entry under a published set's
// restore-verification prefix that is not the evidence a recorded run names.
func verificationLeftovers(ctx context.Context, inventory recovery.BackupArtifactInventory, store *recovery.Store, backupSetID uuid.UUID) ([]string, error) {
	prefix := recovery.RestoreVerificationsPrefix(backupSetID)
	children, err := inventory.ListArtifactChildren(ctx, prefix)
	if err != nil {
		return nil, err
	}
	runIDs := []uuid.UUID{}
	for _, child := range children {
		if id, ok := canonicalArtifactID(child); ok {
			runIDs = append(runIDs, id)
		}
	}
	runs, err := store.RecordedRestoreVerificationStates(ctx, backupSetID, runIDs)
	if err != nil {
		return nil, err
	}
	evidence := make([]string, 0, len(runs))
	for _, run := range runs {
		path, err := recovery.RestoreVerificationEvidencePath(run.RunID, run.State)
		if err != nil {
			return nil, err
		}
		evidence = append(evidence, path)
	}
	return entriesOutside(ctx, inventory, prefix, children, evidence)
}

// entriesOutside returns each entry under parent, of which children are the
// listed children, that holds none of the keep paths (relative to parent),
// descending only into entries that hold one. A kept path names one
// artifact, and anything stored beside it is returned.
func entriesOutside(ctx context.Context, inventory recovery.BackupArtifactInventory, parent string, children []string, keep []string) ([]string, error) {
	var outside []string
	for _, child := range children {
		var below []string
		kept := false
		for _, path := range keep {
			first, rest, nested := strings.Cut(path, "/")
			switch {
			case first != child:
			case nested:
				below = append(below, rest)
			default:
				kept = true
			}
		}
		entry := parent + "/" + child
		if kept {
			continue
		}
		if len(below) == 0 {
			outside = append(outside, entry)
			continue
		}
		grandchildren, err := inventory.ListArtifactChildren(ctx, entry)
		if err != nil {
			return outside, err
		}
		nested, err := entriesOutside(ctx, inventory, entry, grandchildren, below)
		outside = append(outside, nested...)
		if err != nil {
			return outside, err
		}
	}
	return outside, nil
}

// listedArtifactIDs returns the children of parent that are canonical,
// non-zero UUIDs, in the inventory's ascending order.
func listedArtifactIDs(ctx context.Context, inventory recovery.BackupArtifactInventory, parent string) ([]uuid.UUID, error) {
	children, err := inventory.ListArtifactChildren(ctx, parent)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(children))
	for _, child := range children {
		if id, ok := canonicalArtifactID(child); ok {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// canonicalArtifactID parses a key segment that is a canonical, non-zero
// UUID.
func canonicalArtifactID(segment string) (uuid.UUID, bool) {
	id, err := uuid.Parse(segment)
	if err != nil || id == uuid.Nil || id.String() != segment {
		return uuid.UUID{}, false
	}
	return id, true
}
