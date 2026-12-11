package recovery_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/testutil/recoverytest"
)

// TestCaptureFailuresCarryTheirBackupCreateStage_Unit fails one capture step
// at a time and checks the stage that the operator reason is chosen from. The
// injected cause must stay reachable through the stage error.
func TestCaptureFailuresCarryTheirBackupCreateStage_Unit(t *testing.T) {
	injected := errors.New("injected capture failure")
	for _, test := range []struct {
		name       string
		beginErr   error
		inventory  error
		failRef    string
		notServing bool
		wantStage  recovery.CaptureStage
		wantStaged bool
	}{
		{name: "snapshot transaction", beginErr: injected, wantStage: recovery.CaptureStagePostgresBackup, wantStaged: true},
		{name: "Postgres snapshot unit", failRef: "/postgres/", wantStage: recovery.CaptureStagePostgresBackup, wantStaged: true},
		{name: "Postgres snapshot metadata", failRef: "/postgres_snapshot.json", wantStage: recovery.CaptureStagePostgresBackup, wantStaged: true},
		{name: "object inventory", inventory: injected, wantStage: recovery.CaptureStageObjectBackup, wantStaged: true},
		{name: "object manifest", failRef: "/object_store_manifest.json", wantStage: recovery.CaptureStageObjectBackup, wantStaged: true},
		{name: "object summary", failRef: "/object_store_summary.json", wantStage: recovery.CaptureStageObjectBackup, wantStaged: true},
		{name: "Graph restore source registry", failRef: "/graph_projection_restore_source_registry.json", wantStage: recovery.CaptureStageIntegrityProof, wantStaged: true},
		{name: "Graph restore implementation binding", failRef: "/graph_projection_restore_implementation_binding.json", wantStage: recovery.CaptureStageIntegrityProof, wantStaged: true},
		{name: "integrity manifest", failRef: "/integrity_manifest.json", wantStage: recovery.CaptureStageIntegrityProof, wantStaged: true},
		{name: "source not serving", notServing: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			storage, err := recovery.RequireStreamingBackupStorage(newEncryptedBackupStorage(t, t.TempDir()))
			if err != nil {
				t.Fatal(err)
			}
			state := currentStateCatalog(t)
			var providers []recovery.ObjectInventoryProvider
			for _, family := range state.Document().ObjectFamilies {
				providers = append(providers, recovery.NewObjectInventoryProvider(
					family.OwnerID, family.ObjectFamilyID, *family.InventoryAlgorithmID,
					func(context.Context, recovery.Snapshot) ([]recovery.ObjectMember, error) { return nil, test.inventory },
				))
			}
			inventories, err := recovery.NewObjectInventoryCatalog(state, providers...)
			if err != nil {
				t.Fatal(err)
			}
			control := recovery.TargetControl{SchemaID: recovery.TargetStateSchemaID, State: recovery.TargetInitialized, Revision: 1}
			if test.notServing {
				control.State = recovery.TargetRestoring
			}
			capture, err := recovery.NewCaptureService(
				stagedSnapshotRepository{beginErr: test.beginErr, control: control},
				failingStreamStorage{StreamingBackupStorage: storage, failRef: test.failRef, err: injected},
				state, inventories, testExtensionBackupCatalog(t), recoverytest.ProofScratch(t),
			)
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC().Truncate(time.Microsecond)
			_, err = capture.Capture(context.Background(), recovery.CaptureParams{
				BackupSetID: uuid.New(), ConsistencyPointAt: now, CreatedAt: now,
				RetainedUntil: now.Add(recovery.MinimumRetentionDuration),
			})
			if err == nil {
				t.Fatal("capture succeeded despite the injected failure")
			}
			var stageErr *recovery.CaptureStageError
			staged := errors.As(err, &stageErr)
			if staged != test.wantStaged || (staged && stageErr.Stage != test.wantStage) {
				t.Fatalf("capture failure stage got (%t, %#v) want (%t, %q): %v", staged, stageErr, test.wantStaged, test.wantStage, err)
			}
			if test.wantStaged && !errors.Is(err, injected) {
				t.Fatalf("capture failure lost its cause: %v", err)
			}
			if test.notServing && !errors.Is(err, recovery.ErrTargetIncomplete) {
				t.Fatalf("source that is not serving failed for another reason: %v", err)
			}
		})
	}
}

// stagedSnapshotRepository runs the capture against an empty snapshot, or
// fails as a snapshot transaction does before the capture starts.
type stagedSnapshotRepository struct {
	beginErr error
	control  recovery.TargetControl
}

func (repository stagedSnapshotRepository) WithinCapture(ctx context.Context, run func(recovery.Snapshot, recovery.TargetControl) error, stored func() error) error {
	if repository.beginErr != nil {
		return repository.beginErr
	}
	if err := run(emptyMetadataSnapshot{}, repository.control); err != nil {
		return err
	}
	return stored()
}

// failingStreamStorage fails each artifact write whose logical ref contains
// failRef and passes every other write to the real encrypted storage.
type failingStreamStorage struct {
	recovery.StreamingBackupStorage
	failRef string
	err     error
}

func (storage failingStreamStorage) WriteArtifactStream(ctx context.Context, request recovery.BackupArtifactStreamWriteRequest) (recovery.BackupArtifactStreamProof, error) {
	if storage.failRef != "" && strings.Contains(request.LogicalRef, storage.failRef) {
		return recovery.BackupArtifactStreamProof{}, storage.err
	}
	return storage.StreamingBackupStorage.WriteArtifactStream(ctx, request)
}
