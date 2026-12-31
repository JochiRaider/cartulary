package recovery_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// A retained backup whose integrity manifest records another migration
// position than the release's is intact and is selected by no command (Core
// 01 REQ-01-648). Selection passes over it, due verification leaves it out,
// and a direct verification says why. The release that is at its position
// still selects it.
func TestCatalogSelectsOnlyBackupsAtTheReleaseMigrationPosition_Integration(t *testing.T) {
	ctx := context.Background()
	database := pgtest.Start(t).PrepareIsolatedDatabaseT(t, "backup_restore-i-62-migration-position")
	pool, err := pgxpool.New(ctx, database.DSN)
	if err != nil {
		t.Fatalf("open postgres fixture: %v", err)
	}
	t.Cleanup(pool.Close)
	capture := newCurrentMetadataCapture(t, pool)
	// The release is one with a version before it and one after it.
	release := recovery.MigrationPosition{LineageID: currentMigrationPosition(t).LineageID, Version: 2}
	earlierRelease := recovery.MigrationPosition{LineageID: release.LineageID, Version: release.Version - 1}
	otherLineage := recovery.MigrationPosition{LineageID: "cartulary.other_lineage.v1", Version: release.Version}
	laterRelease := recovery.MigrationPosition{LineageID: release.LineageID, Version: release.Version + 1}

	asOf := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	publish := func(fixture currentMetadataCaptureFixture, id string, age time.Duration) recovery.BackupSet {
		t.Helper()
		backupSet, err := fixture.CaptureAndPublish(ctx, recovery.CaptureParams{
			BackupSetID:        uuid.MustParse(id),
			ConsistencyPointAt: asOf.Add(-age),
			CreatedAt:          asOf.Add(-age + time.Minute),
			RetainedUntil:      asOf.Add(31 * 24 * time.Hour),
		})
		if err != nil {
			t.Fatalf("capture and publish backup %s: %v", id, err)
		}
		return backupSet
	}
	// The two newest sets are at other positions; only the oldest is the
	// release's own.
	own := publish(capture.At(t, release), "00000000-0000-0000-0000-000000620001", 3*time.Hour)
	earlier := publish(capture.At(t, earlierRelease), "00000000-0000-0000-0000-000000620002", 2*time.Hour)
	foreign := publish(capture.At(t, otherLineage), "00000000-0000-0000-0000-000000620003", time.Hour)

	catalogAt := func(storage recovery.BackupStorage, position recovery.MigrationPosition) *recovery.BackupCatalog {
		return recovery.NewBackupCatalog(capture.Store, storage, testExtensionBackupCatalog(t), currentStateCatalog(t), position)
	}
	catalog := catalogAt(capture.Storage, release)
	for name, selection := range map[string]func(context.Context, time.Time) (*recovery.VerifiedBackup, error){
		"intact retained":   catalog.IntactRetainedBackup,
		"restore candidate": catalog.RestoreCandidateBackup,
	} {
		selected, err := selectedBackupSet(selection(ctx, asOf))
		if err != nil || selected.BackupSetID != own.BackupSetID {
			t.Fatalf("%s selection got %s, %v; want the release's own %s over newer sets at other positions", name, selected.BackupSetID, err, own.BackupSetID)
		}
	}
	for name, backupSet := range map[string]recovery.BackupSet{"earlier version": earlier, "other lineage": foreign} {
		if _, err := catalog.VerifyBackupSet(ctx, backupSet); !errors.Is(err, recovery.ErrBackupMigrationPosition) || errors.Is(err, recovery.ErrInvalidBackup) {
			t.Fatalf("verify backup at %s: got %v want %v alone", name, err, recovery.ErrBackupMigrationPosition)
		}
	}
	if _, err := catalog.VerifyBackupSet(ctx, own); err != nil {
		t.Fatalf("verify the release's own backup: %v", err)
	}

	basis := recovery.RestoreVerificationBasis{
		ApplicationCryptoFormat:           recovery.ApplicationCryptoFormatID,
		MechanismID:                       "test.v1",
		DatabaseBindingSHA256:             recovery.SHA256String("database"),
		ObjectStoreBindingSHA256:          recovery.SHA256String("objects"),
		ReferencePackStorageBindingSHA256: recovery.SHA256String("reference-packs"),
		ExportOutputsBindingSHA256:        recovery.SHA256String("exports"),
		BackupStorageBindingSHA256:        recovery.SHA256String("backups"),
		RecoveryStateCatalogSHA256:        currentStateCatalog(t).DigestSHA256(),
		CodecRegistrySHA256:               recovery.CodecRegistrySHA256(),
	}
	requireDue := func(name string, catalog *recovery.BackupCatalog, want ...uuid.UUID) {
		t.Helper()
		due, err := catalog.ListBackupsDueForRestoreVerification(ctx, asOf, basis)
		if err != nil {
			t.Fatalf("%s: due selection failed: %v", name, err)
		}
		got := make([]uuid.UUID, 0, len(due))
		for _, backupSet := range due {
			got = append(got, backupSet.BackupSetID)
		}
		if len(got) != len(want) {
			t.Fatalf("%s: due selection got %v want %v", name, got, want)
		}
		for index := range want {
			if got[index] != want[index] {
				t.Fatalf("%s: due selection got %v want %v", name, got, want)
			}
		}
	}
	// None of the three has been verified, so each would be due. Only the
	// release's own is this release's to verify.
	requireDue("release", catalog, own.BackupSetID)

	// A set at another position proves the recovery key and the backup root
	// as a readable set does: with the release's own set unreadable, the
	// selection still lists that set as due instead of failing.
	unreadable := catalogAt(tamperedBackupStorage{
		Inner:   capture.Storage,
		Missing: map[string]bool{own.IntegrityManifestKey: true},
	}, release)
	requireDue("release with its own set unreadable", unreadable, own.BackupSetID)
	if _, err := unreadable.IntactRetainedBackup(ctx, asOf); !errors.Is(err, recovery.ErrNoSuccessfulRetainedBackup) {
		t.Fatalf("selection with no intact set at the release's position: got %v want %v", err, recovery.ErrNoSuccessfulRetainedBackup)
	}

	// A release with no retained set at its position has no backup: the
	// selection fails as with an empty catalog, and nothing is due.
	later := catalogAt(capture.Storage, laterRelease)
	if _, err := later.IntactRetainedBackup(ctx, asOf); !errors.Is(err, recovery.ErrNoSuccessfulRetainedBackup) {
		t.Fatalf("selection by a release with no set at its position: got %v want %v", err, recovery.ErrNoSuccessfulRetainedBackup)
	}
	requireDue("release with no set at its position", later)

	// Each set stays stored and belongs to the release at its position.
	matching := catalogAt(capture.Storage, earlierRelease)
	if selected, err := selectedBackupSet(matching.IntactRetainedBackup(ctx, asOf)); err != nil || selected.BackupSetID != earlier.BackupSetID {
		t.Fatalf("matching release selected %s, %v; want %s", selected.BackupSetID, err, earlier.BackupSetID)
	}
	requireDue("matching release", matching, earlier.BackupSetID)
}
