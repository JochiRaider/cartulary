package recovery

import (
	"context"

	"github.com/google/uuid"
)

// backupRepository is the private persistence boundary for backup metadata.
// SQLC and concrete database types remain confined to Store.
type backupRepository interface {
	ListRetainedBackupSetMetadata(context.Context) ([]BackupSet, error)
	BackupSetRetained(context.Context, uuid.UUID) (bool, error)
}

// verificationRepository is the private persistence boundary for verification
// attempts and backup attestation state.
type verificationRepository interface {
	RecordRestoreVerificationCompletion(context.Context, CreateRestoreVerificationRunParams) (BackupSet, error)
	// RecordedRestoreVerificationRuns returns, in ascending order, each ID
	// among runIDs that a restore-verification run of the backup set records.
	RecordedRestoreVerificationRuns(ctx context.Context, backupSetID uuid.UUID, runIDs []uuid.UUID) ([]uuid.UUID, error)
}
