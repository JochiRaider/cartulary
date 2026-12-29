package recovery

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"

	recoverystate "github.com/JochiRaider/cartulary/internal/platform/recoverystate"
)

// BackupCatalog selects among the retained backups of one release. A backup
// whose integrity manifest records another migration position than the
// release's is intact and is not this release's to restore, so every
// selection passes it over and due verification leaves it out (Core 01
// REQ-01-648). It stays stored until prune disposes of it.
type BackupCatalog struct {
	store            backupRepository
	storage          BackupStorage
	extensionBackups *ExtensionBackupCatalog
	stateCatalog     *recoverystate.Catalog
	release          MigrationPosition
}

const restoreVerificationMaximumAge = 7 * 24 * time.Hour

func NewBackupCatalog(
	store backupRepository,
	storage BackupStorage,
	extensionBackups *ExtensionBackupCatalog,
	stateCatalog *recoverystate.Catalog,
	release MigrationPosition,
) *BackupCatalog {
	return &BackupCatalog{
		store: store, storage: storage, extensionBackups: extensionBackups, stateCatalog: stateCatalog,
		release: release,
	}
}

// RestoreCandidateBackup returns the newest intact retained backup, verified,
// and refuses one older than the operating freshness bound.
func (catalog *BackupCatalog) RestoreCandidateBackup(ctx context.Context, asOf time.Time) (*VerifiedBackup, error) {
	verified, err := catalog.IntactRetainedBackup(ctx, asOf)
	if err != nil {
		return nil, err
	}
	if verified.backupSet.ConsistencyPointAt.Before(normalizeAsOf(asOf).Add(-latestSuccessfulBackupMaxAge)) {
		return nil, ErrLatestSuccessfulBackupStale
	}
	return verified, nil
}

// IntactRetainedBackup separates recoverability from operating freshness. It
// returns the newest retained backup that one verification pass read in full.
func (catalog *BackupCatalog) IntactRetainedBackup(ctx context.Context, asOf time.Time) (*VerifiedBackup, error) {
	if catalog == nil || catalog.store == nil || catalog.storage == nil || catalog.extensionBackups == nil {
		return nil, fmt.Errorf("%w: backup catalog requires store and backup storage", ErrInvalidBackupMetadata)
	}
	asOf = normalizeAsOf(asOf)
	backupSets, err := catalog.store.ListRetainedBackupSetMetadata(ctx)
	if err != nil {
		return nil, err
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
		verified, err := catalog.VerifyBackupSet(ctx, candidate)
		if err != nil {
			// Interruption is not damage: a cancelled or timed-out read ends
			// the selection instead of skipping the candidate.
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			// A candidate that fails verification is passed over. That
			// covers a damaged backup and an intact one at another
			// migration position, which is not this release's to restore.
			if skipped == nil {
				skipped = err
			}
			continue
		}
		return verified, nil
	}
	if skipped != nil {
		// No candidate is this release's to restore. A key or storage error
		// fails every candidate the same way, so the first failure stays in
		// the message.
		return nil, fmt.Errorf("%w: %v", ErrNoSuccessfulRetainedBackup, skipped)
	}
	return nil, ErrNoSuccessfulRetainedBackup
}

// BackupSetRetained reports whether a selected backup set is still published,
// that is, prune has not disposed of it.
func (catalog *BackupCatalog) BackupSetRetained(ctx context.Context, backupSetID uuid.UUID) (bool, error) {
	if catalog == nil || catalog.store == nil {
		return false, fmt.Errorf("%w: backup catalog requires store", ErrInvalidBackupMetadata)
	}
	return catalog.store.BackupSetRetained(ctx, backupSetID)
}

// VerifyBackupSet reads one backup set in full, once, and returns it verified.
func (catalog *BackupCatalog) VerifyBackupSet(ctx context.Context, backupSet BackupSet) (*VerifiedBackup, error) {
	if catalog == nil || catalog.storage == nil || catalog.extensionBackups == nil {
		return nil, fmt.Errorf("%w: backup catalog requires backup storage", ErrInvalidBackupMetadata)
	}
	return verifyBackup(ctx, catalog.storage, catalog.stateCatalog, catalog.extensionBackups, catalog.release, backupSet)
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
		// Only the integrity manifest is read here. The attempt on a due
		// backup verifies the rest and records what it finds.
		identity, err := readBackupGeneration(ctx, catalog.storage, catalog.stateCatalog, catalog.extensionBackups, catalog.release, backupSet)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			// A backup at another migration position is not this release's
			// to verify, so it is not due. Its manifest was read and is
			// authentic, which proves the recovery key and the backup root
			// as a readable backup does.
			if errors.Is(err, ErrBackupMigrationPosition) {
				readable++
				continue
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
