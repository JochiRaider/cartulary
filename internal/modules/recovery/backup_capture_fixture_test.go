package recovery_test

import (
	"context"
	"github.com/JochiRaider/cartulary/internal/testutil/recoverytest"
	"github.com/JochiRaider/cartulary/internal/testutil/referencetest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/app/incidentportabilityassembly"
	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// Capturing and selecting a backup does not require a restore destination.
// Restore fixtures compose this source with their independently owned target.
type capturedBackupContractFixture struct {
	Capture       *recovery.CaptureService
	Store         *recovery.Store
	BackupStorage recovery.BackupStorage
	BackupSet     recovery.BackupSet
	AsOf          time.Time
	source        *pgtest.TestDatabase
	sourcePool    *pgxpool.Pool
	backupRoot    string
	state         *recoverystate.Catalog
}

func newCapturedBackupContractFixture(t *testing.T, ctx context.Context, postgresHarness *pgtest.Harness, prefix string, backupSetID uuid.UUID) capturedBackupContractFixture {
	t.Helper()

	sourceDB := postgresHarness.PrepareIsolatedDatabaseT(t, prefix+"-source")
	sourcePool, err := pgxpool.New(ctx, sourceDB.DSN)
	if err != nil {
		t.Fatalf("open source postgres fixture: %v", err)
	}
	t.Cleanup(sourcePool.Close)

	sourceObjectStore, err := objectstore.NewFilesystemStore(t.TempDir())
	if err != nil {
		t.Fatalf("create source object store fixture: %v", err)
	}
	t.Cleanup(func() {
		_ = sourceObjectStore.Close()
	})
	sourceTemporary, sourcePublished := t.TempDir(), t.TempDir()
	sourceLive, err := referenceassembly.NewRootStorage(sourceTemporary, sourcePublished)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(sourceLive.Close)
	if err := referencetest.NewRuntime(t, reference_data.RuntimeOptions{Postgres: sourcePool, Storage: sourceLive}).Start(ctx, false, time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	sourcePacks, err := referenceassembly.NewRecoveryStorage(sourceTemporary, sourcePublished, referencetest.DefaultLimits(), referencetest.Lifetime(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(sourcePacks.Close)
	sourceStore := recovery.NewStore(sourcePool)
	backupRoot := t.TempDir()
	backupStorage := newEncryptedBackupStorage(t, backupRoot)
	streaming, err := recovery.RequireStreamingBackupStorage(backupStorage)
	if err != nil {
		t.Fatal(err)
	}
	state := currentStateCatalog(t)
	inventory, err := recoveryassembly.CurrentObjectInventoryCatalog(recoveryassembly.NewObjectSource(sourceObjectStore), sourcePacks, nil)
	if err != nil {
		t.Fatal(err)
	}
	capture, err := recovery.NewCaptureService(recoveryassembly.NewSnapshotRepository(sourcePool), streaming, state, inventory, testExtensionBackupCatalog(t), recoverytest.ProofScratch(t), currentMigrationPosition(t))
	if err != nil {
		t.Fatal(err)
	}
	asOf := time.Date(2026, 7, 1, 14, 0, 0, 0, time.UTC)
	captured, err := capture.Capture(ctx, recovery.CaptureParams{
		BackupSetID:        backupSetID,
		ConsistencyPointAt: asOf.Add(-time.Hour),
		CreatedAt:          asOf,
		RetainedUntil:      asOf.Add(31 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := recovery.RecordBackupCandidate(ctx, sourcePool, captured.BackupSetID, uuid.New(), asOf); err != nil {
		t.Fatalf("register backup candidate: %v", err)
	}
	backupSet, err := sourceStore.PublishCapturedBackup(ctx, captured)
	if err != nil {
		t.Fatalf("capture backup set fixture: %v", err)
	}

	return capturedBackupContractFixture{
		Capture: capture, Store: sourceStore, BackupStorage: backupStorage,
		BackupSet: backupSet, AsOf: asOf, state: state, source: sourceDB, sourcePool: sourcePool, backupRoot: backupRoot,
	}
}

// testExportOutputs opens an empty export-output root for a restore target, as
// the deployment assembly does from its configured export root.
func testExportOutputs(t testing.TB) *incidentportabilityassembly.RecoveryStorage {
	t.Helper()
	exports, err := incidentportabilityassembly.NewRecoveryStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(exports.Close)
	return exports
}

// currentMigrationPosition is the migration position of this release, which
// is the position of every database the Postgres fixtures prepare.
func currentMigrationPosition(t testing.TB) recovery.MigrationPosition {
	t.Helper()
	return recoverytest.MigrationPosition(t)
}

func currentStateCatalog(t testing.TB) *recoverystate.Catalog {
	t.Helper()
	catalog, err := recoveryassembly.CurrentRecoveryStateCatalog()
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}
