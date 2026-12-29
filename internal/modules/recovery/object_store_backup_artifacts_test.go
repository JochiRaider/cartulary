package recovery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/testutil/recoverytest"
	"github.com/google/uuid"
)

func TestObjectStoreBackupManifestIsCanonicalAndSummaryRedacted_Unit(t *testing.T) {
	members := []recovery.ObjectMember{
		currentObjectMember("b", "private/objects/b.txt", []byte("second")),
		currentObjectMember("a", "private/objects/a.txt", []byte("first")),
	}
	fixture, captured := captureCurrentObjects(t, members)
	body := readCurrentArtifact(t, fixture.storage, captured.ObjectManifestProof)
	// A document stored in a backup set is extension_registry_canonical_json_v1
	// with its final LF (Core 01 REQ-01-648).
	if _, err := canonicaljson.DecodeExtension(body); err != nil {
		t.Fatalf("current object manifest is not canonical: %v", err)
	}
	var manifest recovery.ObjectStoreBackupManifest
	if err := json.Unmarshal(body, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.SchemaID != recovery.ObjectStoreBackupManifestV2SchemaID || len(manifest.Objects) != 2 ||
		manifest.Objects[0].LogicalObjectID != "a" || manifest.Objects[1].LogicalObjectID != "b" {
		t.Fatalf("current logical object ordering: %#v", manifest.Objects)
	}
	for index, entry := range manifest.Objects {
		expected := members[1-index]
		if entry.StorageKey != expected.StorageKey || entry.PlaintextSHA256 != expected.PlaintextSHA256 || entry.PlaintextBytes != expected.PlaintextBytes {
			t.Fatalf("object proof changed: %#v", entry)
		}
	}
	found := false
	for _, proof := range captured.IntegrityManifest.Artifacts {
		if proof.Kind != "object_store_summary" {
			continue
		}
		found = true
		summaryBody := readCurrentArtifact(t, fixture.storage, currentStreamProof(proof))
		var summary recovery.ObjectStoreBackupSummary
		if err := json.Unmarshal(summaryBody, &summary); err != nil {
			t.Fatal(err)
		}
		if summary.SchemaID != recovery.ObjectStoreBackupSummaryV2SchemaID || summary.ObjectCount != 2 || summary.TotalPlaintextBytes != 11 || summary.ManifestSHA256 != manifest.ManifestSHA256 {
			t.Fatalf("current summary lost aggregate proof: %#v", summary)
		}
		for _, secret := range []string{"private/objects", "first", "second", "storage_key", "logical_object_id"} {
			if bytes.Contains(summaryBody, []byte(secret)) {
				t.Fatalf("summary contains private object detail %q", secret)
			}
		}
	}
	if !found {
		t.Fatal("capture omitted current summary")
	}
}

func TestObjectStoreBackupRestoreRejectsDuplicateJSONMembers_Unit(t *testing.T) {
	fixture, captured := captureCurrentObjects(t, nil)
	body := readCurrentArtifact(t, fixture.storage, captured.IntegrityProof)
	duplicate := append([]byte(`{"schema_id":"cartulary.backup_integrity_manifest.v5",`), body[1:]...)
	proof, err := fixture.storage.WriteArtifactStream(t.Context(), recovery.BackupArtifactStreamWriteRequest{
		LogicalRef: "malformed/integrity", EnvelopeRef: "malformed/integrity.envelope.json",
		ContentType: "application/json", Plaintext: bytes.NewReader(duplicate),
	})
	if err != nil {
		t.Fatal(err)
	}
	target := &atomicRestoreTargetFake{}
	// Backup metadata selects the malformed manifest. Verification refuses it,
	// so the restore that would follow never reaches the target.
	malformed := transferBackupSet(captured)
	malformed.IntegrityManifestKey, malformed.IntegrityManifestSizeBytes, malformed.IntegrityManifestSHA256 = proof.LogicalRef, proof.PlaintextBytes, proof.PlaintextSHA256
	verified, err := fixture.catalog.VerifyBackupSet(t.Context(), malformed)
	if err == nil {
		err = verified.Restore(t.Context(), target, nil)
	}
	if !errors.Is(err, recovery.ErrInvalidBackup) || !strings.Contains(err.Error(), "duplicate object member") {
		t.Fatalf("duplicate current artifact key error = %v", err)
	}
	if target.commits != 0 || target.rollbacks != 0 {
		t.Fatal("invalid artifact reached target mutation")
	}
}

func TestObjectStoreBackupRoundTripsObjectBytes_Unit(t *testing.T) {
	assertCurrentObjectRoundTrip(t, []byte("object-store backup bytes"))
}

func assertCurrentObjectRoundTrip(t *testing.T, payload []byte) {
	t.Helper()
	source, err := objectstore.NewFilesystemStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = source.Close() })
	member := currentObjectMember("proof", "objects/proof.txt", payload)
	if err := source.PutObject(t.Context(), member.StorageKey, bytes.NewReader(payload), int64(len(payload)), member.ContentType); err != nil {
		t.Fatal(err)
	}
	member.Open = func(ctx context.Context) (io.ReadCloser, error) {
		return recoveryassembly.NewObjectSource(source).OpenRecoveryObject(ctx, member.StorageKey)
	}
	fixture, captured := captureCurrentObjects(t, []recovery.ObjectMember{member})
	verified, err := fixture.catalog.VerifyBackupSet(t.Context(), transferBackupSet(captured))
	if err != nil {
		t.Fatal(err)
	}
	target := &atomicRestoreTargetFake{}
	if err := verified.Restore(t.Context(), target, nil); err != nil {
		t.Fatal(err)
	}
	if target.commits != 1 || target.rollbacks != 0 || !bytes.Equal(target.objects[member.StorageKey], payload) {
		t.Fatal("current encrypted capture/restore changed object bytes or atomic outcome")
	}
}

func currentObjectMember(id, key string, body []byte) recovery.ObjectMember {
	return recovery.ObjectMember{LogicalObjectID: id, StorageKey: key, ContentType: "text/plain",
		PlaintextBytes: int64(len(body)), PlaintextSHA256: recovery.SHA256String(string(body)),
		Open: func(context.Context) (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(body)), nil },
	}
}

type currentObjectCodecFixture struct {
	storage recovery.StreamingBackupStorage
	catalog *recovery.BackupCatalog
}

func captureCurrentObjects(t *testing.T, members []recovery.ObjectMember) (currentObjectCodecFixture, recovery.CapturedBackup) {
	t.Helper()
	state := currentStateCatalog(t)
	storage, err := recovery.RequireStreamingBackupStorage(newEncryptedBackupStorage(t, t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	var providers []recovery.ObjectInventoryProvider
	for i, family := range state.Document().ObjectFamilies {
		var selected []recovery.ObjectMember
		if i == 0 {
			selected = members
		}
		providers = append(providers, recovery.NewObjectInventoryProvider(family.OwnerID, family.ObjectFamilyID, *family.InventoryAlgorithmID,
			func(context.Context, recovery.Snapshot) ([]recovery.ObjectMember, error) {
				return append([]recovery.ObjectMember(nil), selected...), nil
			}))
	}
	inventories, err := recovery.NewObjectInventoryCatalog(state, providers...)
	if err != nil {
		t.Fatal(err)
	}
	extensions := emptyExtensionBackupCatalog(t)
	capture, err := recovery.NewCaptureService(&snapshotRepositoryFake{position: currentMigrationPosition(t)}, storage, state, inventories, extensions, recoverytest.ProofScratch(t), currentMigrationPosition(t))
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 7, 24, 15, 0, 0, 0, time.UTC)
	captured, err := capture.Capture(t.Context(), recovery.CaptureParams{BackupSetID: uuid.New(), ConsistencyPointAt: at, CreatedAt: at, RetainedUntil: at.Add(31 * 24 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	return currentObjectCodecFixture{storage, recovery.NewBackupCatalog(nil, storage, extensions, state, currentMigrationPosition(t))}, captured
}

func readCurrentArtifact(t testing.TB, storage recovery.StreamingBackupStorage, proof recovery.BackupArtifactStreamProof) []byte {
	t.Helper()
	var body bytes.Buffer
	if err := storage.ReadArtifactStream(t.Context(), proof, &body); err != nil {
		t.Fatal(err)
	}
	return body.Bytes()
}

func currentStreamProof(proof recovery.ArtifactProof) recovery.BackupArtifactStreamProof {
	return recovery.BackupArtifactStreamProof{LogicalRef: proof.LogicalRef, EnvelopeRef: proof.EnvelopeRef, ContentType: proof.ContentType,
		PlaintextSHA256: proof.PlaintextSHA256, PlaintextBytes: proof.PlaintextBytes,
		EnvelopeSHA256: proof.EnvelopeSHA256}
}
