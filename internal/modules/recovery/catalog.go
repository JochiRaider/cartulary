package recovery

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"

	recoverystate "github.com/JochiRaider/cartulary/internal/platform/recoverystate"
)

type BackupCatalog struct {
	store            backupRepository
	storage          BackupStorage
	extensionBackups *ExtensionBackupCatalog
	stateCatalog     *recoverystate.Catalog
}

const restoreVerificationMaximumAge = 7 * 24 * time.Hour

func NewBackupCatalog(
	store backupRepository,
	storage BackupStorage,
	extensionBackups *ExtensionBackupCatalog,
	stateCatalog *recoverystate.Catalog,
) *BackupCatalog {
	return &BackupCatalog{
		store: store, storage: storage, extensionBackups: extensionBackups, stateCatalog: stateCatalog,
	}
}

func (catalog *BackupCatalog) RestoreCandidateBackup(ctx context.Context, asOf time.Time) (BackupSet, error) {
	backupSet, err := catalog.IntactRetainedBackup(ctx, asOf)
	if err != nil {
		return BackupSet{}, err
	}
	if backupSet.ConsistencyPointAt.Before(normalizeAsOf(asOf).Add(-latestSuccessfulBackupMaxAge)) {
		return BackupSet{}, ErrLatestSuccessfulBackupStale
	}
	return backupSet, nil
}

// IntactRetainedBackup separates recoverability from operating freshness.
func (catalog *BackupCatalog) IntactRetainedBackup(ctx context.Context, asOf time.Time) (BackupSet, error) {
	if catalog == nil || catalog.store == nil || catalog.storage == nil || catalog.extensionBackups == nil {
		return BackupSet{}, fmt.Errorf("%w: backup catalog requires store and backup storage", ErrInvalidBackupMetadata)
	}
	asOf = normalizeAsOf(asOf)
	backupSets, err := catalog.store.ListRetainedBackupSetMetadata(ctx)
	if err != nil {
		return BackupSet{}, err
	}
	sort.Slice(backupSets, func(i, j int) bool {
		if !backupSets[i].ConsistencyPointAt.Equal(backupSets[j].ConsistencyPointAt) {
			return backupSets[i].ConsistencyPointAt.After(backupSets[j].ConsistencyPointAt)
		}
		if !backupSets[i].CreatedAt.Equal(backupSets[j].CreatedAt) {
			return backupSets[i].CreatedAt.After(backupSets[j].CreatedAt)
		}
		return backupSets[i].BackupSetID.String() > backupSets[j].BackupSetID.String()
	})
	var skipped error
	for _, candidate := range backupSets {
		if candidate.ConsistencyPointAt.After(asOf) {
			continue
		}
		if err := catalog.VerifyBackupSetDurability(ctx, candidate); err != nil {
			// Interruption is not damage: a cancelled or timed-out read ends
			// the selection instead of skipping the candidate.
			if ctxErr := ctx.Err(); ctxErr != nil {
				return BackupSet{}, ctxErr
			}
			if skipped == nil {
				skipped = err
			}
			continue
		}
		return candidate, nil
	}
	if skipped != nil {
		// No candidate is intact. A key or storage error fails every candidate
		// the same way, so the first failure stays in the message.
		return BackupSet{}, fmt.Errorf("%w: %v", ErrNoSuccessfulRetainedBackup, skipped)
	}
	return BackupSet{}, ErrNoSuccessfulRetainedBackup
}

// BackupSetRetained reports whether a selected backup set is still published,
// that is, prune has not disposed of it.
func (catalog *BackupCatalog) BackupSetRetained(ctx context.Context, backupSetID uuid.UUID) (bool, error) {
	if catalog == nil || catalog.store == nil {
		return false, fmt.Errorf("%w: backup catalog requires store", ErrInvalidBackupMetadata)
	}
	return catalog.store.BackupSetRetained(ctx, backupSetID)
}

func (catalog *BackupCatalog) VerifyBackupSetDurability(ctx context.Context, backupSet BackupSet) error {
	if catalog == nil || catalog.storage == nil || catalog.extensionBackups == nil {
		return fmt.Errorf("%w: backup catalog requires backup storage", ErrInvalidBackupMetadata)
	}
	return verifyBackupSetDurability(ctx, catalog.storage, catalog.stateCatalog, catalog.extensionBackups, backupSet)
}

func (catalog *BackupCatalog) RecoveryGenerationIdentity(
	ctx context.Context,
	backupSet BackupSet,
) (RecoveryGenerationIdentity, error) {
	if catalog == nil || catalog.storage == nil || catalog.stateCatalog == nil {
		return RecoveryGenerationIdentity{}, fmt.Errorf("%w: backup catalog requires backup storage and current recovery-state catalog", ErrInvalidBackupMetadata)
	}
	selection, err := readBackupSetGeneration(ctx, catalog.storage, catalog.stateCatalog, catalog.extensionBackups, backupSet)
	if err != nil {
		return RecoveryGenerationIdentity{}, err
	}
	return selection.generation.identity(), nil
}

func (catalog *BackupCatalog) ListBackupsDueForRestoreVerification(
	ctx context.Context,
	asOf time.Time,
	verificationBasis RestoreVerificationBasis,
) ([]BackupSet, error) {
	if catalog == nil || catalog.store == nil || catalog.storage == nil || catalog.extensionBackups == nil {
		return nil, fmt.Errorf("%w: backup catalog requires store and backup storage", ErrInvalidBackupMetadata)
	}
	if err := verificationBasis.Validate(); err != nil {
		return nil, err
	}
	asOf = normalizeAsOf(asOf)
	backupSets, err := catalog.store.ListRetainedBackupSetMetadata(ctx)
	if err != nil {
		return nil, err
	}
	due := make([]BackupSet, 0, len(backupSets))
	readable := 0
	var unreadable error
	for _, backupSet := range backupSets {
		identity, err := catalog.RecoveryGenerationIdentity(ctx, backupSet)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			// A backup whose generation cannot be read cannot prove its basis
			// current, so it is due. Its attempt records why it failed.
			if unreadable == nil {
				unreadable = err
			}
			due = append(due, backupSet)
			continue
		}
		readable++
		expectedBasis := restoreVerificationBasisForGeneration(verificationBasis, identity)
		expectedBasisSHA256, err := expectedBasis.SHA256()
		if err != nil {
			return nil, err
		}
		if backupDueForRestoreVerification(backupSet, asOf, expectedBasisSHA256) {
			due = append(due, backupSet)
		}
	}
	// A readable backup proves the recovery key and the backup root. Without
	// one, the cause may be the environment and not any one backup, so the
	// selection fails and no attempt records a backup as a failed verification.
	if readable == 0 && unreadable != nil {
		return nil, unreadable
	}
	sort.Slice(due, func(i, j int) bool {
		if !due[i].ConsistencyPointAt.Equal(due[j].ConsistencyPointAt) {
			return due[i].ConsistencyPointAt.Before(due[j].ConsistencyPointAt)
		}
		return due[i].BackupSetID.String() < due[j].BackupSetID.String()
	})
	return due, nil
}

func restoreVerificationBasisForGeneration(
	basis RestoreVerificationBasis,
	identity RecoveryGenerationIdentity,
) RestoreVerificationBasis {
	basis.RecoveryStateCatalogSHA256 = identity.RecoveryStateCatalogSHA256
	basis.CodecRegistrySHA256 = identity.CodecRegistrySHA256
	return basis
}

func backupDueForRestoreVerification(backupSet BackupSet, asOf time.Time, expectedBasisSHA256 string) bool {
	return backupSet.LastVerifiedRestoreAt == nil ||
		!backupSet.LastVerifiedRestoreAt.After(asOf.Add(-restoreVerificationMaximumAge)) ||
		backupSet.LastVerificationBasisSHA256 != expectedBasisSHA256
}
