package recovery_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// A backup whose generation cannot be read cannot prove its verification basis
// current, so due selection lists it with the healthy backups instead of
// failing the whole selection. Interruption is not unreadability: a cancelled
// read still fails the selection.
func TestDueSelectionListsUnreadableBackupAsDue_Unit(t *testing.T) {
	ctx := context.Background()
	fixture := newCapturedBackupContractFixture(t, ctx, pgtest.Start(t), "backup_restore-u-18-due-unreadable", uuid.MustParse("00000000-0000-0000-0000-000000118001"))
	asOf := fixture.AsOf.Add(time.Hour)
	oldest := fixture.BackupSet
	middle := publishDueSelectionBackup(t, ctx, fixture, uuid.MustParse("00000000-0000-0000-0000-000000118002"), asOf.Add(-40*time.Minute), asOf)
	newest := publishDueSelectionBackup(t, ctx, fixture, uuid.MustParse("00000000-0000-0000-0000-000000118003"), asOf.Add(-20*time.Minute), asOf)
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
	unreadable := tamperedBackupStorage{
		Inner:   fixture.BackupStorage,
		Missing: map[string]bool{middle.IntegrityManifestKey: true},
	}

	catalog := recovery.NewBackupCatalog(fixture.Store, unreadable, testExtensionBackupCatalog(t), currentStateCatalog(t), currentMigrationPosition(t))
	if _, err := catalog.VerifyBackupSet(ctx, middle); err == nil {
		t.Fatal("tampered middle backup generation remained readable")
	}
	due, err := catalog.ListBackupsDueForRestoreVerification(ctx, asOf, basis)
	if err != nil {
		t.Fatalf("due selection failed on an unreadable backup: %v", err)
	}
	want := []uuid.UUID{oldest.BackupSetID, middle.BackupSetID, newest.BackupSetID}
	if len(due) != len(want) {
		t.Fatalf("due selection got %d backups want %d: %#v", len(due), len(want), due)
	}
	for index, backupSet := range due {
		if backupSet.BackupSetID != want[index] {
			t.Fatalf("due backup %d got %s want %s in consistency order", index, backupSet.BackupSetID, want[index])
		}
	}

	// With no readable backup, nothing proves the recovery key or the backup
	// root, so the selection fails instead of listing every backup as due.
	noneReadable := recovery.NewBackupCatalog(fixture.Store, tamperedBackupStorage{
		Inner: fixture.BackupStorage,
		Missing: map[string]bool{
			oldest.IntegrityManifestKey: true,
			middle.IntegrityManifestKey: true,
			newest.IntegrityManifestKey: true,
		},
	}, testExtensionBackupCatalog(t), currentStateCatalog(t), currentMigrationPosition(t))
	if due, err := noneReadable.ListBackupsDueForRestoreVerification(ctx, asOf, basis); err == nil {
		t.Fatalf("due selection listed %d backups although none is readable", len(due))
	}

	cancelled, cancel := context.WithCancel(ctx)
	defer cancel()
	interrupting := recovery.NewBackupCatalog(fixture.Store, cancellingBackupStorage{
		tamperedBackupStorage: unreadable,
		key:                   middle.IntegrityManifestKey,
		cancel:                cancel,
	}, testExtensionBackupCatalog(t), currentStateCatalog(t), currentMigrationPosition(t))
	if due, err := interrupting.ListBackupsDueForRestoreVerification(cancelled, asOf, basis); !errors.Is(err, context.Canceled) {
		t.Fatalf("interrupted due selection got %d backups and error %v want %v", len(due), err, context.Canceled)
	}
}

func publishDueSelectionBackup(t *testing.T, ctx context.Context, fixture capturedBackupContractFixture, backupSetID uuid.UUID, consistencyPointAt time.Time, createdAt time.Time) recovery.BackupSet {
	t.Helper()
	captured, err := fixture.Capture.Capture(ctx, recovery.CaptureParams{
		BackupSetID:        backupSetID,
		ConsistencyPointAt: consistencyPointAt,
		CreatedAt:          createdAt,
		RetainedUntil:      createdAt.Add(31 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("capture due-selection backup %s: %v", backupSetID, err)
	}
	if err := recovery.RecordBackupCandidate(ctx, fixture.sourcePool, backupSetID, uuid.New(), createdAt); err != nil {
		t.Fatalf("register due-selection backup %s: %v", backupSetID, err)
	}
	backupSet, err := fixture.Store.PublishCapturedBackup(ctx, captured)
	if err != nil {
		t.Fatalf("publish due-selection backup %s: %v", backupSetID, err)
	}
	return backupSet
}

// cancellingBackupStorage cancels the selection while it resolves one
// metadata artifact, as an operator interrupt would.
type cancellingBackupStorage struct {
	tamperedBackupStorage
	key    string
	cancel context.CancelFunc
}

func (storage cancellingBackupStorage) ResolveArtifactStream(ctx context.Context, identity recovery.BackupArtifactIdentity, destination io.Writer) (recovery.BackupArtifactStreamProof, error) {
	if identity.LogicalRef == storage.key {
		storage.cancel()
		return recovery.BackupArtifactStreamProof{}, ctx.Err()
	}
	return storage.tamperedBackupStorage.ResolveArtifactStream(ctx, identity, destination)
}
