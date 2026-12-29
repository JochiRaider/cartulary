package recovery_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/JochiRaider/cartulary/internal/testutil/recoverytest"
)

func exerciseTransferClosure(t *testing.T, raw recovery.BackupStorage, key recovery.RecoveryEncryptionKey, state *recoverystate.Catalog, captured recovery.CapturedBackup) {
	t.Helper()
	ctx := context.Background()
	// The source is read through a backend that counts the reads of each
	// stored envelope.
	source := &countingStoredBackend{StoredStreamingBackupStorage: raw.(recovery.StoredStreamingBackupStorage), reads: map[string]int{}}
	storage, err := recovery.NewEncryptedBackupStorage(source, key)
	if err != nil {
		t.Fatal(err)
	}
	catalog := recovery.NewBackupCatalog(nil, storage, emptyExtensionBackupCatalog(t), state, currentMigrationPosition(t))
	at := captured.IntegrityManifest.ConsistencyPointAt
	backup := recovery.BackupSet{BackupSetID: captured.BackupSetID, ConsistencyPointAt: at, CreatedAt: captured.IntegrityManifest.CreatedAt, RetainedUntil: captured.IntegrityManifest.RetainedUntil,
		PostgresArtifactKey: captured.PostgresProof.LogicalRef, PostgresArtifactSHA256: captured.PostgresProof.PlaintextSHA256, PostgresArtifactSizeBytes: captured.PostgresProof.PlaintextBytes,
		ObjectStoreArtifactKey: captured.ObjectManifestProof.LogicalRef, ObjectStoreArtifactSHA256: captured.ObjectManifestProof.PlaintextSHA256, ObjectStoreArtifactSizeBytes: captured.ObjectManifestProof.PlaintextBytes,
		IntegrityManifestKey: captured.IntegrityProof.LogicalRef, IntegrityManifestSHA256: captured.IntegrityProof.PlaintextSHA256, IntegrityManifestSizeBytes: captured.IntegrityProof.PlaintextBytes}
	output := filepath.Join(t.TempDir(), "export")
	destination, err := recoveryassembly.NewTransferDirectory(ctx, output, uuid.New(), ownsNoTransferStage)
	if err != nil {
		t.Fatal(err)
	}
	defer destination.Close()
	release := strings.Repeat("a", 64)
	verified, err := catalog.VerifyBackupSet(ctx, backup)
	if err != nil {
		t.Fatal("verify", err)
	}
	staged := &faultingTransferDirectory{TransferDirectory: destination, reads: map[string]int{}}
	if err := catalog.ExportTransfer(ctx, verified, release, at.Add(25*time.Hour), staged); err != nil {
		t.Fatal("export", err)
	}
	if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("published before commit", err)
	}
	if err := destination.Publish(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := recoveryassembly.NewTransferDirectory(ctx, output, uuid.New(), ownsNoTransferStage); !errors.Is(err, recovery.ErrInvalidTransfer) {
		t.Fatal("occupied output admitted", err)
	}
	// A destination whose presence cannot be checked keeps the I/O cause.
	if os.Geteuid() != 0 {
		unsearchable := t.TempDir()
		if err := os.Chmod(unsearchable, 0o600); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(unsearchable, 0o700) })
		if _, err := recoveryassembly.NewTransferDirectory(ctx, filepath.Join(unsearchable, "export"), uuid.New(), ownsNoTransferStage); !errors.Is(err, os.ErrPermission) || errors.Is(err, recovery.ErrInvalidTransfer) {
			t.Fatal("destination check failure lost its cause", err)
		}
	}
	reader, err := recoveryassembly.OpenTransferDirectory(output)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	admitted, err := catalog.ValidateTransfer(ctx, reader, key, release)
	if err != nil || admitted.Selection.BackupSetID != backup.BackupSetID {
		t.Fatal("readback", err)
	}
	if len(admitted.Artifacts) != len(captured.IntegrityManifest.Artifacts)+1+len(state.Document().ObjectFamilies) {
		t.Fatal("incomplete closure")
	}
	// Export read each source envelope twice, once to verify the backup and
	// once to copy it, and nothing else from the source. Its readback read the
	// staged manifest and each staged member once.
	requireReadCounts(t, "export source", source.reads, admitted.Artifacts, 2, "")
	requireReadCounts(t, "export readback", staged.reads, admitted.Artifacts, 1, recovery.TransferManifestName)
	// Validation reads the manifest and each member of a transfer once.
	counting := &faultingTransferDirectory{TransferDirectory: reader, reads: map[string]int{}}
	if _, err := catalog.ValidateTransfer(ctx, counting, key, release); err != nil {
		t.Fatal("counted readback", err)
	}
	requireReadCounts(t, "transfer validation", counting.reads, admitted.Artifacts, 1, recovery.TransferManifestName)
	// A storage failure in the read of the integrity envelope keeps its cause
	// and makes the transfer invalid.
	integrityEnvelope := captured.IntegrityProof.LogicalRef + ".envelope.json"
	injected := errors.New("injected integrity read failure")
	faulting := &faultingTransferDirectory{TransferDirectory: reader, reference: integrityEnvelope, failAt: 1, err: injected}
	if _, err := catalog.ValidateTransfer(ctx, faulting, key, release); !errors.Is(err, injected) || !errors.Is(err, recovery.ErrInvalidTransfer) || faulting.opens != 1 {
		t.Fatal("integrity envelope read failure lost its cause", faulting.opens, err)
	}
	if _, err := catalog.ValidateTransfer(ctx, reader, key, strings.Repeat("b", 64)); !errors.Is(err, recovery.ErrTransferReleaseMismatch) {
		t.Fatal("wrong release admitted", err)
	}
	wrongKey, err := recovery.ParseRecoveryEncryptionKey("YWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXoxMjM0NTY=")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.ValidateTransfer(ctx, reader, wrongKey, release); err == nil {
		t.Fatal("wrong key admitted")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := catalog.ValidateTransfer(cancelled, reader, key, release); err == nil {
		t.Fatal("cancelled read admitted")
	}
	// Capture stages the input's exact encrypted bytes in one unnamed file:
	// temporary work never holds a name that could outlive the process.
	temporaryWork := t.TempDir()
	work, err := recoveryassembly.OpenTemporaryWork(temporaryWork)
	if err != nil {
		t.Fatal(err)
	}
	defer work.Close()
	requireNoStagingEntries := func(when string) {
		t.Helper()
		if entries, err := os.ReadDir(temporaryWork); err != nil || len(entries) != 0 {
			t.Fatalf("temporary work %s holds %v, %v", when, entries, err)
		}
	}
	capturedTransfer, frozen, transferDigest, err := catalog.CaptureTransfer(ctx, struct{ recovery.TransferSource }{reader}, work, key, release)
	if err != nil || frozen.Selection.BackupSetID != backup.BackupSetID || len(transferDigest) != 64 {
		t.Fatal("capture transfer", err)
	}
	defer capturedTransfer.Close()
	requireNoStagingEntries("after capture")
	if _, err := capturedTransfer.WriteArtifact(ctx, "backup_sets/x/extra", []byte("x"), "application/octet-stream"); !errors.Is(err, recovery.ErrCapturedTransferReadOnly) {
		t.Fatal("captured transfer accepted a write", err)
	}
	var objectReference string
	for _, artifact := range admitted.Artifacts {
		if strings.Contains(artifact.Reference, "/objects/") {
			objectReference = artifact.Reference
			break
		}
	}
	if objectReference == "" {
		t.Fatal("object payload missing from transfer closure")
	}
	member := filepath.Join(output, filepath.FromSlash(objectReference))
	original, err := os.ReadFile(member)
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range [][]byte{original[:len(original)-1], append([]byte("x"), original[1:]...)} {
		if err := os.WriteFile(member, body, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := catalog.ValidateTransfer(ctx, reader, key, release); err == nil {
			t.Fatal("changed artifact admitted")
		}
	}
	if _, err := catalog.ValidateTransfer(ctx, capturedTransfer, key, release); err != nil {
		t.Fatal("external input mutation changed captured bytes", err)
	}
	if rejected, _, _, err := catalog.CaptureTransfer(ctx, struct{ recovery.TransferSource }{reader}, work, key, release); err == nil || rejected != nil {
		t.Fatal("changed input captured", err)
	}
	requireNoStagingEntries("after a rejected capture")
	// Execute the existing restore algorithm against captured bytes while the
	// original exported payload is corrupt; no live source capability is supplied.
	capturedEncrypted, err := recovery.NewEncryptedBackupStorage(capturedTransfer, key)
	if err != nil {
		t.Fatal(err)
	}
	capturedStreaming, err := recovery.RequireStreamingBackupStorage(capturedEncrypted)
	if err != nil {
		t.Fatal(err)
	}
	capturedVerified, err := recovery.NewBackupCatalog(nil, capturedStreaming, emptyExtensionBackupCatalog(t), state, currentMigrationPosition(t)).VerifyBackupSet(ctx, backup)
	if err != nil {
		t.Fatal("captured closure verification", err)
	}
	target := &atomicRestoreTargetFake{}
	if err := capturedVerified.Restore(ctx, target, nil); err != nil {
		t.Fatal("captured closure restore", err)
	}
	if len(target.objects) != len(state.Document().ObjectFamilies) {
		t.Fatal("captured restore omitted owner object")
	}
	requireNoStagingEntries("after restore read spools")
	if err := capturedTransfer.Close(); err != nil {
		t.Fatal("close captured transfer", err)
	}
	if _, err := capturedTransfer.ReadArtifact(ctx, recovery.TransferManifestName, recovery.TransferManifestMaximumBytes+65536); err == nil {
		t.Fatal("closed captured transfer still read")
	}

	if err := os.WriteFile(member, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(member); err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.ValidateTransfer(ctx, reader, key, release); err == nil {
		t.Fatal("missing artifact admitted")
	}
	if err := os.WriteFile(member, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(output, "extra"), []byte("extra"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.ValidateTransfer(ctx, reader, key, release); err == nil {
		t.Fatal("extra artifact admitted")
	}
	if err := os.Remove(filepath.Join(output, "extra")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(output, "extra-directory"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.ValidateTransfer(ctx, reader, key, release); err == nil {
		t.Fatal("extra empty directory admitted")
	}
	if err := os.Remove(filepath.Join(output, "extra-directory")); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(output, recovery.TransferManifestName)
	sealed, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range [][]byte{sealed[:len(sealed)-1], []byte(strings.Repeat("x", recovery.TransferManifestMaximumBytes+65537))} {
		if err := os.WriteFile(manifestPath, body, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := catalog.ValidateTransfer(ctx, reader, key, release); err == nil {
			t.Fatal("invalid or oversized manifest admitted")
		}
	}
	if err := os.WriteFile(manifestPath, sealed, 0600); err != nil {
		t.Fatal(err)
	}
	// Authentication and release admission do not consult source retention time.
	if _, err := catalog.ValidateTransfer(ctx, reader, key, release); err != nil {
		t.Fatal(err)
	}
	abandoned := filepath.Join(t.TempDir(), "abandoned")
	stage, err := recoveryassembly.NewTransferDirectory(ctx, abandoned, uuid.New(), ownsNoTransferStage)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stage.WriteArtifact(ctx, "partial", []byte("encrypted"), "application/octet-stream"); err != nil {
		t.Fatal(err)
	}
	if err := stage.Close(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Dir(abandoned))
	if err != nil || len(entries) != 0 {
		t.Fatal("unpublished cleanup", err)
	}
	occupied := filepath.Join(t.TempDir(), "occupied-after-stage")
	race, err := recoveryassembly.NewTransferDirectory(ctx, occupied, uuid.New(), ownsNoTransferStage)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(occupied, 0700); err != nil {
		t.Fatal(err)
	}
	if err := race.Publish(ctx); err == nil {
		t.Fatal("publication overwrote competing destination")
	}
	if err := race.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(occupied); err != nil {
		t.Fatal("cleanup removed competing destination", err)
	}
	exerciseEarlierTransferStages(t)
}

// ownsNoTransferStage is the stage owner of a deployment with no earlier
// exports.
func ownsNoTransferStage(context.Context, uuid.UUID) (bool, error) { return false, nil }

// exerciseEarlierTransferStages checks that a new export stage removes exactly
// the sibling stages its owner proves, and touches nothing else (G-41).
func exerciseEarlierTransferStages(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	parent := t.TempDir()
	current := uuid.MustParse("10000000-0000-4000-8000-000000000001")
	owned := uuid.MustParse("10000000-0000-4000-8000-000000000002")
	unowned := uuid.MustParse("10000000-0000-4000-8000-000000000003")
	ownedFile := uuid.MustParse("10000000-0000-4000-8000-000000000004")
	ownedLink := uuid.MustParse("10000000-0000-4000-8000-000000000005")
	ownedUpper := uuid.MustParse("a0000000-0000-4000-8000-000000000006")
	proven := map[uuid.UUID]bool{owned: true, ownedFile: true, ownedLink: true, ownedUpper: true}
	asked := map[uuid.UUID]bool{}
	owner := func(_ context.Context, id uuid.UUID) (bool, error) {
		if id == current {
			t.Fatal("owner asked about the current operation")
		}
		asked[id] = true
		return proven[id], nil
	}
	write := func(path string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("encrypted"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	stage := func(id string) string { return filepath.Join(parent, "transfer-stage-"+id) }
	write(filepath.Join(stage(owned.String()), "backup_sets", "nested", "part"))
	write(filepath.Join(stage(unowned.String()), "part"))
	write(stage(ownedFile.String()))
	outside := t.TempDir()
	write(filepath.Join(outside, "kept"))
	if err := os.Symlink(outside, stage(ownedLink.String())); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(stage(strings.ToUpper(ownedUpper.String())), "part"))
	write(filepath.Join(parent, "other", "part"))

	destination, err := recoveryassembly.NewTransferDirectory(ctx, filepath.Join(parent, "export"), current, owner)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stage(owned.String())); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("earlier stage of this deployment was kept", err)
	}
	if _, err := os.Stat(stage(current.String())); err != nil {
		t.Fatal("stage is not named by the operation", err)
	}
	if len(asked) != 2 || !asked[owned] || !asked[unowned] {
		t.Fatal("owner was asked about names that are not stage directories", asked)
	}
	if err := destination.Close(); err != nil {
		t.Fatal(err)
	}
	for _, kept := range []string{
		filepath.Join(stage(unowned.String()), "part"),
		stage(ownedFile.String()),
		filepath.Join(outside, "kept"),
		filepath.Join(stage(strings.ToUpper(ownedUpper.String())), "part"),
		filepath.Join(parent, "other", "part"),
	} {
		if _, err := os.Stat(kept); err != nil {
			t.Fatal("removal reached an entry it does not own", kept, err)
		}
	}
	if _, err := os.Lstat(stage(ownedLink.String())); err != nil {
		t.Fatal("removal followed or removed a link", err)
	}

	// An owner that cannot answer fails the export before it stages, and a
	// stage holding anything but files and directories is not removed.
	failing := errors.New("journal unavailable")
	write(filepath.Join(stage(owned.String()), "part"))
	if _, err := recoveryassembly.NewTransferDirectory(ctx, filepath.Join(parent, "export"), current, func(context.Context, uuid.UUID) (bool, error) {
		return false, failing
	}); !errors.Is(err, failing) {
		t.Fatal("owner failure was not returned", err)
	}
	if _, err := os.Stat(stage(current.String())); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("export staged after an owner failure", err)
	}
	if err := os.Symlink(outside, filepath.Join(stage(owned.String()), "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := recoveryassembly.NewTransferDirectory(ctx, filepath.Join(parent, "export"), current, owner); err == nil {
		t.Fatal("a stage holding a link was removed")
	}
	if _, err := os.Stat(filepath.Join(outside, "kept")); err != nil {
		t.Fatal("removal followed a link inside a stage", err)
	}
	for _, invalid := range []struct {
		id    uuid.UUID
		owner recovery.TransferStageOwner
	}{{uuid.Nil, owner}, {current, nil}} {
		if _, err := recoveryassembly.NewTransferDirectory(ctx, filepath.Join(parent, "export"), invalid.id, invalid.owner); !errors.Is(err, recovery.ErrInvalidTransfer) {
			t.Fatal("export staged without an operation ID or owner", err)
		}
	}
}

// requireReadCounts requires that reads holds exactly want reads of each
// transfer member, one read of manifest when it is named, and no other read.
func requireReadCounts(t *testing.T, what string, reads map[string]int, members []recovery.TransferArtifact, want int, manifest string) {
	t.Helper()
	expected := len(members)
	if manifest != "" {
		expected++
		if reads[manifest] != 1 {
			t.Fatalf("%s read %s %d times, want 1", what, manifest, reads[manifest])
		}
	}
	for _, member := range members {
		if reads[member.Reference] != want {
			t.Fatalf("%s read %s %d times, want %d", what, member.Reference, reads[member.Reference], want)
		}
	}
	if len(members) == 0 || len(reads) != expected {
		t.Fatalf("%s read %d stored artifacts, want %d: %v", what, len(reads), expected, reads)
	}
}

// countingStoredBackend counts the reads of each stored artifact of a backup
// storage backend.
type countingStoredBackend struct {
	recovery.StoredStreamingBackupStorage
	reads map[string]int
}

func (backend *countingStoredBackend) OpenStoredArtifact(ctx context.Context, key string) (io.ReadCloser, int64, error) {
	backend.reads[key]++
	return backend.StoredStreamingBackupStorage.OpenStoredArtifact(ctx, key)
}

func (backend *countingStoredBackend) ReadArtifact(ctx context.Context, key string, maxBytes int64) ([]byte, error) {
	backend.reads[key]++
	return backend.StoredStreamingBackupStorage.ReadArtifact(ctx, key, maxBytes)
}

// faultingTransferDirectory counts opens of one stored artifact and fails the
// failAt-th open when failAt is set.
type faultingTransferDirectory struct {
	recovery.TransferDirectory
	reference string
	opens     int
	failAt    int
	err       error
	// reads, when set, counts the reads of every stored artifact.
	reads map[string]int
}

func (directory *faultingTransferDirectory) ReadArtifact(ctx context.Context, reference string, maxBytes int64) ([]byte, error) {
	if directory.reads != nil {
		directory.reads[reference]++
	}
	return directory.TransferDirectory.ReadArtifact(ctx, reference, maxBytes)
}

func (directory *faultingTransferDirectory) OpenStoredArtifact(ctx context.Context, reference string) (io.ReadCloser, int64, error) {
	if directory.reads != nil {
		directory.reads[reference]++
	}
	if reference == directory.reference {
		directory.opens++
		if directory.opens == directory.failAt {
			return nil, 0, directory.err
		}
	}
	return directory.TransferDirectory.OpenStoredArtifact(ctx, reference)
}

// exerciseTransferBeyondRetiredCount exports a backup whose closure holds 4097
// artifact references, one more than REQ-01-678 allowed before 2026-12-09. Only
// the 16 MiB manifest bound applies now, so the export and its validation pass.
func exerciseTransferBeyondRetiredCount(t *testing.T, key recovery.RecoveryEncryptionKey, state *recoverystate.Catalog, integrityArtifacts int) {
	const references = 4097
	ctx := context.Background()
	backend, err := recoveryassembly.NewFilesystemStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = backend.Close() })
	encrypted, err := recovery.NewEncryptedBackupStorage(backend, key)
	if err != nil {
		t.Fatal(err)
	}
	streaming, err := recovery.RequireStreamingBackupStorage(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	body := []byte("bounded transfer object\n")
	digest := sha256.Sum256(body)
	families := state.Document().ObjectFamilies
	at := time.Date(2026, 7, 29, 21, 0, 0, 0, time.UTC)
	capture := func(id uuid.UUID, objects int) recovery.CapturedBackup {
		t.Helper()
		providers := make([]recovery.ObjectInventoryProvider, 0, len(families))
		for index, family := range families {
			count := 1
			if index == 0 {
				count = objects - (len(families) - 1)
			}
			inventory := func(context.Context, recovery.Snapshot) ([]recovery.ObjectMember, error) {
				members := make([]recovery.ObjectMember, count)
				for member := range members {
					logicalID := fmt.Sprintf("object-%05d", member)
					members[member] = recovery.ObjectMember{
						LogicalObjectID: logicalID, StorageKey: "owners/" + family.ObjectFamilyID + "/" + logicalID,
						ContentType: "application/octet-stream", PlaintextBytes: int64(len(body)), PlaintextSHA256: hex.EncodeToString(digest[:]),
						Open: func(context.Context) (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(body)), nil },
					}
				}
				return members, nil
			}
			providers = append(providers, recovery.NewObjectInventoryProvider(family.OwnerID, family.ObjectFamilyID, *family.InventoryAlgorithmID, inventory))
		}
		inventories, err := recovery.NewObjectInventoryCatalog(state, providers...)
		if err != nil {
			t.Fatal(err)
		}
		service, err := recovery.NewCaptureService(&snapshotRepositoryFake{rows: map[string][]json.RawMessage{}, position: currentMigrationPosition(t)}, streaming, state, inventories, emptyExtensionBackupCatalog(t), recoverytest.ProofScratch(t), currentMigrationPosition(t))
		if err != nil {
			t.Fatal(err)
		}
		captured, err := service.Capture(ctx, recovery.CaptureParams{BackupSetID: id, ConsistencyPointAt: at, CreatedAt: at.Add(time.Second), RetainedUntil: at.Add(30 * 24 * time.Hour)})
		if err != nil {
			t.Fatal("capture", err)
		}
		if len(captured.IntegrityManifest.Artifacts) != integrityArtifacts {
			t.Fatalf("integrity artifacts %d; want %d", len(captured.IntegrityManifest.Artifacts), integrityArtifacts)
		}
		return captured
	}
	catalog := recovery.NewBackupCatalog(nil, encrypted, emptyExtensionBackupCatalog(t), state, currentMigrationPosition(t))
	release := strings.Repeat("a", 64)
	export := func(captured recovery.CapturedBackup) (recovery.TransferDirectory, error) {
		t.Helper()
		destination, err := recoveryassembly.NewTransferDirectory(ctx, filepath.Join(t.TempDir(), "export"), uuid.New(), ownsNoTransferStage)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = destination.Close() })
		verified, err := catalog.VerifyBackupSet(ctx, transferBackupSet(captured))
		if err != nil {
			return destination, err
		}
		return destination, catalog.ExportTransfer(ctx, verified, release, at.Add(time.Hour), destination)
	}
	// The closure is the integrity envelope, every integrity artifact and every object.
	destination, err := export(capture(uuid.MustParse("10000000-0000-4000-8000-000000000041"), references-1-integrityArtifacts))
	if err != nil {
		t.Fatal("export beyond the retired reference count", err)
	}
	admitted, err := catalog.ValidateTransfer(ctx, destination, key, release)
	if err != nil || len(admitted.Artifacts) != references {
		t.Fatalf("transfer beyond the retired reference count: %d artifacts, %v", len(admitted.Artifacts), err)
	}
}

func transferBackupSet(captured recovery.CapturedBackup) recovery.BackupSet {
	return recovery.BackupSet{BackupSetID: captured.BackupSetID, ConsistencyPointAt: captured.IntegrityManifest.ConsistencyPointAt, CreatedAt: captured.IntegrityManifest.CreatedAt, RetainedUntil: captured.IntegrityManifest.RetainedUntil,
		PostgresArtifactKey: captured.PostgresProof.LogicalRef, PostgresArtifactSHA256: captured.PostgresProof.PlaintextSHA256, PostgresArtifactSizeBytes: captured.PostgresProof.PlaintextBytes,
		ObjectStoreArtifactKey: captured.ObjectManifestProof.LogicalRef, ObjectStoreArtifactSHA256: captured.ObjectManifestProof.PlaintextSHA256, ObjectStoreArtifactSizeBytes: captured.ObjectManifestProof.PlaintextBytes,
		IntegrityManifestKey: captured.IntegrityProof.LogicalRef, IntegrityManifestSHA256: captured.IntegrityProof.PlaintextSHA256, IntegrityManifestSizeBytes: captured.IntegrityProof.PlaintextBytes}
}
