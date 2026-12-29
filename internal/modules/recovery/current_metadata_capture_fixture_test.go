package recovery_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/recoverytest"
	"github.com/google/uuid"
)

// Store-local tests use the shipped current encoder and real encrypted storage.
// This empty snapshot port does not establish database snapshot isolation; the
// service-backed capture tests exercise that separate boundary.
type currentMetadataCaptureFixture struct {
	Service *recovery.CaptureService
	Store   *recovery.Store
	Storage recovery.StreamingBackupStorage
	db      dbport.DB
}

func newCurrentMetadataCapture(t *testing.T, db dbport.DB) currentMetadataCaptureFixture {
	t.Helper()
	storage, err := recovery.RequireStreamingBackupStorage(newEncryptedBackupStorage(t, t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	fixture := currentMetadataCaptureFixture{Store: recovery.NewStore(db), Storage: storage, db: db}
	return fixture.At(t, currentMigrationPosition(t))
}

// At returns the fixture as a release at position has it: the capture
// service of that release over a source database at that position, writing
// to the same store and storage. A backup it captures records position.
func (fixture currentMetadataCaptureFixture) At(t testing.TB, position recovery.MigrationPosition) currentMetadataCaptureFixture {
	t.Helper()
	state := currentStateCatalog(t)
	var providers []recovery.ObjectInventoryProvider
	for _, family := range state.Document().ObjectFamilies {
		providers = append(providers, recovery.NewObjectInventoryProvider(
			family.OwnerID, family.ObjectFamilyID, *family.InventoryAlgorithmID,
			func(context.Context, recovery.Snapshot) ([]recovery.ObjectMember, error) { return nil, nil },
		))
	}
	inventories, err := recovery.NewObjectInventoryCatalog(state, providers...)
	if err != nil {
		t.Fatal(err)
	}
	service, err := recovery.NewCaptureService(emptyMetadataSnapshotRepository{position: position}, fixture.Storage, state, inventories, testExtensionBackupCatalog(t), recoverytest.ProofScratch(t), position)
	if err != nil {
		t.Fatal(err)
	}
	fixture.Service = service
	return fixture
}

func (fixture currentMetadataCaptureFixture) CaptureAndPublish(ctx context.Context, params recovery.CaptureParams) (recovery.BackupSet, error) {
	captured, err := fixture.Service.Capture(ctx, params)
	if err != nil {
		return recovery.BackupSet{}, err
	}
	// Backup create registers each candidate at admission; a set is published
	// only under a registered backup_set_id.
	if err := recovery.RecordBackupCandidate(ctx, fixture.db, params.BackupSetID, uuid.New(), params.CreatedAt); err != nil {
		return recovery.BackupSet{}, err
	}
	return fixture.Store.PublishCapturedBackup(ctx, captured)
}

// Catalog selects among this fixture's backups the way restore admission does.
func (fixture currentMetadataCaptureFixture) Catalog(t testing.TB) *recovery.BackupCatalog {
	t.Helper()
	return recovery.NewBackupCatalog(fixture.Store, fixture.Storage, testExtensionBackupCatalog(t), currentStateCatalog(t), currentMigrationPosition(t))
}

// selectedBackupSet returns the metadata of the backup a catalog selection
// verified, and the zero BackupSet with the error of a selection that failed.
func selectedBackupSet(verified *recovery.VerifiedBackup, err error) (recovery.BackupSet, error) {
	if err != nil {
		return recovery.BackupSet{}, err
	}
	return verified.BackupSet(), nil
}

// emptyMetadataSnapshotRepository reads an empty database that stands at
// position.
type emptyMetadataSnapshotRepository struct {
	position recovery.MigrationPosition
}

func (repository emptyMetadataSnapshotRepository) WithinCapture(ctx context.Context, run func(recovery.Snapshot, recovery.TargetControl) error, stored func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := run(emptyMetadataSnapshot{position: repository.position}, recovery.TargetControl{SchemaID: recovery.TargetStateSchemaID, State: recovery.TargetInitialized, Revision: 1}); err != nil {
		return err
	}
	return stored()
}

type emptyMetadataSnapshot struct {
	position    recovery.MigrationPosition
	positionErr error
}

func (snapshot emptyMetadataSnapshot) MigrationPosition(context.Context) (recovery.MigrationPosition, error) {
	return snapshot.position, snapshot.positionErr
}

func (emptyMetadataSnapshot) StreamCanonicalTableRows(ctx context.Context, _ string, _ func(json.RawMessage) error) error {
	return ctx.Err()
}

func (emptyMetadataSnapshot) QueryRows(ctx context.Context, _ sqlshape.Fragment, _ ...any) (recovery.SnapshotRows, error) {
	return emptyMetadataRows{}, ctx.Err()
}

type emptyMetadataRows struct{}

func (emptyMetadataRows) Next() bool        { return false }
func (emptyMetadataRows) Scan(...any) error { return errors.New("empty snapshot has no current row") }
func (emptyMetadataRows) Err() error        { return nil }
func (emptyMetadataRows) Close()            {}
