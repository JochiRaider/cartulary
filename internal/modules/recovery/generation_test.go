package recovery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	contractrecovery "github.com/JochiRaider/cartulary/internal/gen/contractrecovery"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// testReleasePosition stands for the release's migration position in tests
// that read no database.
var testReleasePosition = MigrationPosition{LineageID: "cartulary.test_lineage.v1", Version: 7}

func TestRecoveryGenerationRegistryOwnsOneExactCurrentGeneration_Unit(t *testing.T) {
	generation, err := loadCurrentRecoveryGeneration()
	if err != nil {
		t.Fatalf("load current Recovery generation: %v", err)
	}
	emittedCodecs := []string{BackupArtifactEnvelopeV3SchemaID, BackupIntegrityManifestV5SchemaID,
		PostgresSnapshotArtifactV3SchemaID, postgresSnapshotUnitV1SchemaID, PostgresBindingProofV1SchemaID,
		ObjectStoreBackupManifestV2SchemaID, ObjectStoreBackupSummaryV2SchemaID, RecoveryJournalPayloadSchemaID,
		generation.registrySchemaID, generation.bindingSchemaID}
	slices.Sort(emittedCodecs)
	if generation.codecRegistrySHA256 != codecRegistrySHA256(emittedCodecs) {
		t.Fatalf("generation codec registry differs from emitted formats %v", emittedCodecs)
	}
	projected := contractrecovery.CurrentRecoveryGeneration
	if projected.GenerationID == "" ||
		generation.codecRegistrySHA256 != projected.CodecRegistrySHA256 ||
		generation.stateCatalog.DigestSHA256() != projected.CatalogDigestSHA256 {
		t.Fatalf("current generation %q did not load its projected pair", projected.GenerationID)
	}
	if !generation.admits(projected.CatalogDigestSHA256, projected.CodecRegistrySHA256) {
		t.Fatal("current generation did not admit its exact pair")
	}
	unknown := strings.Repeat("a", 64)
	for name, pair := range map[string][2]string{
		"unknown pair":    {unknown, strings.Repeat("b", 64)},
		"unknown catalog": {unknown, projected.CodecRegistrySHA256},
		"unknown codecs":  {projected.CatalogDigestSHA256, unknown},
	} {
		if generation.admits(pair[0], pair[1]) {
			t.Fatalf("%s was admitted", name)
		}
	}
}

// TestGenerationWithARebuildThatNobodyRunsDoesNotLoad_Unit takes the workbook
// rebuild off the list of later rebuilds. The current catalog then names one
// that no step carries out, and neither a capture nor a restore may start.
func TestGenerationWithARebuildThatNobodyRunsDoesNotLoad_Unit(t *testing.T) {
	generation, err := loadCurrentRecoveryGeneration()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range laterRebuilds {
		if _, err := PostgresDerivedRebuild(id); !errors.Is(err, ErrUnsupportedPostgresRebuild) {
			t.Fatalf("%s runs both in the restore transaction and after it: %v", id, err)
		}
	}
	all := laterRebuilds
	t.Cleanup(func() { laterRebuilds = all })
	laterRebuilds = all[:1]
	_, err = newRestoreService(unreadBackupStorage{}, generation.stateCatalog, &ExtensionBackupCatalog{}, testReleasePosition)
	if !errors.Is(err, ErrInvalidBackup) || !errors.Is(err, ErrUnsupportedPostgresRebuild) || !strings.Contains(err.Error(), all[1]) {
		t.Fatalf("restore service for a rebuild that nobody runs: %v", err)
	}
}

// unreadBackupStorage fails a test that reads or writes an artifact.
type unreadBackupStorage struct{ StreamingBackupStorage }

func TestRecoveryGenerationSelectionDrivesCatalogCodecAndGraphValidation_Unit(t *testing.T) {
	generation, err := loadCurrentRecoveryGeneration()
	if err != nil {
		t.Fatalf("load current Recovery generation: %v", err)
	}
	service := &restoreService{generation: generation, extensions: &ExtensionBackupCatalog{}, release: testReleasePosition}
	projected := contractrecovery.CurrentRecoveryGeneration
	integrity := BackupIntegrityManifest{
		ApplicationCryptoFormat: ApplicationCryptoFormatID,
		SchemaID:                BackupIntegrityManifestV5SchemaID, BackupSetID: "00000000-0000-0000-0000-000000000901",
		ConsistencyPointAt:         time.Date(2026, 8, 19, 6, 0, 0, 0, time.UTC),
		CreatedAt:                  time.Date(2026, 8, 19, 6, 1, 0, 0, time.UTC),
		RetainedUntil:              time.Date(2026, 9, 18, 6, 1, 0, 0, time.UTC),
		MigrationLineageID:         testReleasePosition.LineageID,
		MigrationVersion:           testReleasePosition.Version,
		RecoveryStateCatalogSHA256: projected.CatalogDigestSHA256,
		CodecRegistrySHA256:        projected.CodecRegistrySHA256,
		PostgresSnapshotRef:        "postgres", ObjectStoreManifestRef: "objects",
		Artifacts: []ArtifactProof{{LogicalRef: "postgres"}, {LogicalRef: "objects"}, {LogicalRef: "graph"}},
	}
	if err := assignSelfDigest(integrityManifestDigestDomain, &integrity.ManifestSHA256, integrity); err != nil {
		t.Fatalf("digest integrity manifest: %v", err)
	}
	selected, err := service.validateIntegrityManifest(integrity)
	if err != nil || selected != generation {
		t.Fatalf("select integrity generation: selected=%v err=%v", selected, err)
	}
	// An authentic manifest at another migration position is intact and is
	// not this release's to restore, which is a different answer from damage.
	for name, move := range map[string]func(*BackupIntegrityManifest){
		"earlier version": func(manifest *BackupIntegrityManifest) { manifest.MigrationVersion-- },
		"later version":   func(manifest *BackupIntegrityManifest) { manifest.MigrationVersion++ },
		"another lineage": func(manifest *BackupIntegrityManifest) { manifest.MigrationLineageID = "cartulary.other_lineage.v1" },
	} {
		elsewhere := integrity
		move(&elsewhere)
		// Unsigned, the moved manifest is damaged and proves no position.
		if _, err := service.validateIntegrityManifest(elsewhere); !errors.Is(err, ErrInvalidBackup) || errors.Is(err, ErrBackupMigrationPosition) {
			t.Fatalf("%s, unauthentic: got %v want %v alone", name, err, ErrInvalidBackup)
		}
		elsewhere.ManifestSHA256 = ""
		if err := assignSelfDigest(integrityManifestDigestDomain, &elsewhere.ManifestSHA256, elsewhere); err != nil {
			t.Fatalf("digest moved integrity manifest: %v", err)
		}
		if _, err := service.validateIntegrityManifest(elsewhere); !errors.Is(err, ErrBackupMigrationPosition) || errors.Is(err, ErrInvalidBackup) {
			t.Fatalf("%s: got %v want %v alone", name, err, ErrBackupMigrationPosition)
		}
	}
	// A manifest that names no position is invalid, signed or not.
	unplaced := integrity
	unplaced.MigrationVersion, unplaced.ManifestSHA256 = 0, ""
	if err := assignSelfDigest(integrityManifestDigestDomain, &unplaced.ManifestSHA256, unplaced); err != nil {
		t.Fatalf("digest unplaced integrity manifest: %v", err)
	}
	if _, err := service.validateIntegrityManifest(unplaced); !errors.Is(err, ErrInvalidBackup) || errors.Is(err, ErrBackupMigrationPosition) {
		t.Fatalf("manifest with no migration position: got %v want %v alone", err, ErrInvalidBackup)
	}

	tables := generation.stateCatalog.RequiredTableNames()
	proofs := make(map[string]ArtifactProof, len(tables))
	units := make([]PostgresUnitDescriptor, 0, len(tables))
	for index, tableName := range tables {
		logicalRef := "table-" + tableName
		units = append(units, PostgresUnitDescriptor{
			TableName: tableName, CodecID: postgresSnapshotUnitV1SchemaID,
			LogicalRef: logicalRef, RowCount: int64(index), PlaintextSHA256: strings.Repeat("a", 64),
		})
		proofs[logicalRef] = ArtifactProof{
			SchemaID: postgresSnapshotUnitV1SchemaID, LogicalRef: logicalRef,
			PlaintextSHA256: strings.Repeat("a", 64),
		}
	}
	postgres := PostgresSnapshotArtifact{
		SchemaID: PostgresSnapshotArtifactV3SchemaID, BackupSetID: integrity.BackupSetID,
		ConsistencyPointAt:         integrity.ConsistencyPointAt,
		RecoveryStateCatalogSHA256: generation.stateCatalog.DigestSHA256(),
		TransactionIsolation:       snapshotTransactionIsolation, Units: units, ExtensionBindingProofs: []PostgresBindingProof{},
	}
	if postgres.SnapshotSHA256, err = postgresSnapshotDigest(postgres); err != nil {
		t.Fatalf("digest Postgres artifact: %v", err)
	}
	if err := service.validatePostgresArtifact(integrity, generation, postgres, proofs); err != nil {
		t.Fatalf("validate generation Postgres order: %v", err)
	}
	for _, name := range []string{"missing", "extra", "reordered", "unknown"} {
		invalid := postgres
		invalid.Units = slices.Clone(postgres.Units)
		switch name {
		case "missing":
			invalid.Units = invalid.Units[1:]
		case "extra":
			invalid.Units = append(invalid.Units, invalid.Units[0])
		case "reordered":
			invalid.Units[0], invalid.Units[1] = invalid.Units[1], invalid.Units[0]
		case "unknown":
			invalid.Units[0].TableName = "unregistered_table"
		}
		invalid.SnapshotSHA256 = ""
		if invalid.SnapshotSHA256, err = postgresSnapshotDigest(invalid); err != nil {
			t.Fatal(err)
		}
		if err := service.validatePostgresArtifact(integrity, generation, invalid, proofs); !errors.Is(err, ErrInvalidBackup) {
			t.Fatalf("%s table membership admitted: %v", name, err)
		}
	}

	objects := ObjectStoreBackupManifest{
		SchemaID: ObjectStoreBackupManifestV2SchemaID, BackupSetID: integrity.BackupSetID,
		ConsistencyPointAt:         integrity.ConsistencyPointAt,
		RecoveryStateCatalogSHA256: generation.stateCatalog.DigestSHA256(),
		Objects:                    []ObjectManifestEntry{},
	}
	if err := assignSelfDigest(objectManifestDigestDomain, &objects.ManifestSHA256, objects); err != nil {
		t.Fatalf("digest object manifest: %v", err)
	}
	if err := service.validateObjectManifest(integrity, generation, objects); err != nil {
		t.Fatalf("validate generation object families: %v", err)
	}
	if !slices.Contains(rebuildAlgorithmIDs(generation.stateCatalog), generation.graph.AlgorithmID) {
		t.Fatalf("selected generation catalog omits Graph algorithm %s", generation.graph.AlgorithmID)
	}
	if !generation.identity().AdmitsRestoreGeneration(RestoreGenerationEvidence{TargetGenerationID: uuid.New(), RecoveryStateCatalogSHA256: projected.CatalogDigestSHA256, CodecRegistrySHA256: projected.CodecRegistrySHA256}) {
		t.Fatal("selected generation replay identity was rejected")
	}
	if generation.identity().AdmitsRestoreGeneration(RestoreGenerationEvidence{TargetGenerationID: uuid.New(), RecoveryStateCatalogSHA256: strings.Repeat("f", 64), CodecRegistrySHA256: projected.CodecRegistrySHA256}) {
		t.Fatal("unknown-generation replay identity was admitted")
	}
	t.Run("transfer closure rejects repeated artifacts", func(t *testing.T) {
		// Every member of a transfer is one stored envelope. Two artifacts
		// that name the same envelope are no closure.
		integrity := BackupArtifactStreamProof{EnvelopeRef: "integrity.json.envelope.json", EnvelopeSHA256: strings.Repeat("b", 64)}
		repeated := &VerifiedBackup{integrityProof: integrity, artifacts: map[string]BackupArtifactStreamProof{"objects/manifest.json": integrity}}
		if _, err := repeated.envelopes(); !errors.Is(err, ErrInvalidTransfer) {
			t.Errorf("repeated artifacts: closure error %v; want %v", err, ErrInvalidTransfer)
		}
	})
	t.Run("transfer manifest bound", func(t *testing.T) {
		// The manifest is built from the verified backup alone, and bounded,
		// before export copies anything.
		at := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
		release := strings.Repeat("a", 64)
		digest := func(seed string) string {
			sum := sha256.Sum256([]byte(seed))
			return hex.EncodeToString(sum[:])
		}
		envelope := func(ref string, size int64) BackupArtifactStreamProof {
			return BackupArtifactStreamProof{LogicalRef: ref, EnvelopeRef: BackupArtifactEnvelopeRef(ref), EnvelopeSHA256: digest(ref), EnvelopeBytes: size}
		}
		build := func(padding int) *VerifiedBackup {
			verified := &VerifiedBackup{
				backupSet:      BackupSet{BackupSetID: uuid.MustParse("10000000-0000-4000-8000-000000000043"), ConsistencyPointAt: at, CreatedAt: at, RetainedUntil: at.Add(time.Hour)},
				generation:     generation,
				integrityProof: envelope("integrity.json", 9000),
				artifacts:      map[string]BackupArtifactStreamProof{},
				objectProofs:   map[string]BackupArtifactStreamProof{},
			}
			for _, ref := range []string{"objects/manifest.json", "postgres/snapshot.json"} {
				verified.artifacts[ref] = envelope(ref, 1<<20)
			}
			for index := range 1000 {
				ref := fmt.Sprintf("backup_sets/b/objects/f/object-%04d", index)
				if index == 0 {
					ref += strings.Repeat("p", padding)
				}
				verified.objectProofs[ref] = envelope(ref, int64(1000+index))
			}
			return verified
		}
		manifest, body, err := transferManifestFor(build(0), release, at.Add(time.Minute))
		if err != nil {
			t.Fatalf("build transfer manifest: %v", err)
		}
		canonical, err := canonicaljson.Marshal(manifest)
		if err != nil || !bytes.Equal(canonical, body) {
			t.Fatalf("the manifest body is not the manifest's canonical bytes: %v", err)
		}
		if len(manifest.Artifacts) != 1003 || manifest.Artifacts[0].Reference != "backup_sets/b/objects/f/object-0000.envelope.json" || manifest.Artifacts[1002].Reference != "postgres/snapshot.json.envelope.json" {
			t.Fatalf("the manifest does not list every envelope once in reference order: %d members", len(manifest.Artifacts))
		}
		for _, artifact := range manifest.Artifacts {
			if artifact.SizeBytes <= 0 || artifact.SHA256 != digest(strings.TrimSuffix(artifact.Reference, ".envelope.json")) {
				t.Fatalf("member %s does not carry the envelope the backup was verified with: %#v", artifact.Reference, artifact)
			}
		}
		atBound := TransferManifestMaximumBytes - len(body)
		if _, exact, err := transferManifestFor(build(atBound), release, at.Add(time.Minute)); err != nil || len(exact) != TransferManifestMaximumBytes {
			t.Fatalf("a manifest of exactly the maximum was rejected or mis-sized: %d bytes, %v", len(exact), err)
		}
		if _, _, err := transferManifestFor(build(atBound+1), release, at.Add(time.Minute)); !errors.Is(err, ErrInvalidTransfer) {
			t.Fatalf("a manifest one byte over the maximum: error %v; want %v", err, ErrInvalidTransfer)
		}
		// An export of that backup fails on the bound before it reads the
		// source or writes to the destination. Both are nil underneath here,
		// so either use would panic.
		over := build(atBound + 1)
		over.service = &restoreService{storage: encryptedBackupStorage{}}
		destination := struct{ TransferDirectory }{}
		err = (&BackupCatalog{}).ExportTransfer(context.Background(), over, release, at.Add(time.Minute), destination)
		if !errors.Is(err, ErrInvalidTransfer) || !strings.Contains(err.Error(), "transfer manifest needs more than") {
			t.Fatalf("an export over the manifest bound: error %v; want the bound failure", err)
		}
	})
}

func TestRecoveryGenerationSelectionDrivesVerificationBasisAndCadence_Unit(t *testing.T) {
	generation, err := loadCurrentRecoveryGeneration()
	if err != nil {
		t.Fatalf("load current Recovery generation: %v", err)
	}
	base := RestoreVerificationBasis{
		ApplicationCryptoFormat:           ApplicationCryptoFormatID,
		MechanismID:                       BackupMechanismID,
		DatabaseBindingSHA256:             strings.Repeat("a", 64),
		ObjectStoreBindingSHA256:          strings.Repeat("b", 64),
		ReferencePackStorageBindingSHA256: strings.Repeat("d", 64),
		ExportOutputsBindingSHA256:        SHA256String("test-export-root"),
		BackupStorageBindingSHA256:        strings.Repeat("c", 64),
		RecoveryStateCatalogSHA256:        generation.stateCatalog.DigestSHA256(),
		CodecRegistrySHA256:               generation.codecRegistrySHA256,
	}
	asOf := time.Date(2026, 8, 19, 7, 0, 0, 0, time.UTC)
	recentlyVerifiedAt := asOf.Add(-24 * time.Hour)
	basis := restoreVerificationBasisForGeneration(base, generation.identity())
	basisSHA256, err := basis.SHA256()
	if err != nil {
		t.Fatalf("generation verification basis: %v", err)
	}
	backupSet := BackupSet{
		LastVerifiedRestoreAt:       &recentlyVerifiedAt,
		LastVerificationBasisSHA256: basisSHA256,
	}
	if backupDueForRestoreVerification(backupSet, asOf, basisSHA256) {
		t.Fatal("recent exact-generation verification was incorrectly due")
	}
	staleVerifiedAt := asOf.Add(-restoreVerificationMaximumAge)
	backupSet.LastVerifiedRestoreAt = &staleVerifiedAt
	if !backupDueForRestoreVerification(backupSet, asOf, basisSHA256) {
		t.Fatal("seven-day-old exact-generation verification was not due")
	}
}

func TestRecoveryGenerationRegistryRejectsMalformedAndNonCurrentEntries_Unit(t *testing.T) {
	tests := []struct {
		name  string
		build func() contractrecovery.RecoveryGeneration
	}{
		{
			name: "missing generation ID",
			build: func() contractrecovery.RecoveryGeneration {
				value := cloneRecoveryGeneration(contractrecovery.CurrentRecoveryGeneration)
				value.GenerationID = " "
				return value
			},
		},
		{
			name: "malformed frozen catalog",
			build: func() contractrecovery.RecoveryGeneration {
				value := cloneRecoveryGeneration(contractrecovery.CurrentRecoveryGeneration)
				value.CatalogJSON = `{"schema_id":"cartulary.recovery_state_catalog.v2"}`
				value.CatalogCanonicalSHA256 = sha256Hex([]byte(value.CatalogJSON))
				return value
			},
		},
		{
			name: "unsorted codec IDs",
			build: func() contractrecovery.RecoveryGeneration {
				value := cloneRecoveryGeneration(contractrecovery.CurrentRecoveryGeneration)
				value.CodecSchemaIDs[0], value.CodecSchemaIDs[1] = value.CodecSchemaIDs[1], value.CodecSchemaIDs[0]
				return value
			},
		},
		{
			name: "wrong Graph binding schema",
			build: func() contractrecovery.RecoveryGeneration {
				value := cloneRecoveryGeneration(contractrecovery.CurrentRecoveryGeneration)
				const bindingPrefix = "cartulary.graph_projection_restore_implementation_binding.v"
				current := graphRestoreSchemaVersion(t, value.GraphImplementationBindingSchemaID, bindingPrefix)
				value.GraphImplementationBindingSchemaID = fmt.Sprintf("%s%d", bindingPrefix, current-1)
				return value
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := loadRecoveryGeneration(test.build()); !errors.Is(err, ErrInvalidBackup) {
				t.Fatalf("load malformed Recovery generation error = %v, want ErrInvalidBackup", err)
			}
		})
	}
	for _, name := range []string{"retired", "omitted", "unresolved", "extra current"} {
		t.Run("self-consistent "+name, func(t *testing.T) {
			value := cloneRecoveryGeneration(contractrecovery.CurrentRecoveryGeneration)
			ids := value.CodecSchemaIDs
			switch name {
			case "retired":
				ids[0] = "cartulary.backup_artifact_envelope.v2"
			case "omitted":
				ids = ids[1:]
			case "unresolved":
				ids[0] = "cartulary.backup_artifact_envelope.v999"
			case "extra current":
				ids = append(ids, "cartulary.operator_recovery_progress.v2")
			}
			slices.Sort(ids)
			value.CodecSchemaIDs = ids
			value.CodecRegistrySHA256 = codecRegistrySHA256(ids)
			if _, err := loadRecoveryGeneration(value); !errors.Is(err, ErrInvalidBackup) {
				t.Fatalf("self-consistent incompatible registry admitted: %v", err)
			}
		})
	}
	for _, name := range []string{"missing", "duplicate", "corrupted digest"} {
		t.Run("packaged schema "+name, func(t *testing.T) {
			artifacts := slices.Clone(contractrecovery.Artifacts)
			for i, artifact := range artifacts {
				if artifact.Path != "contracts/recovery/backup-artifact-envelope.v3.schema.json" {
					continue
				}
				switch name {
				case "missing":
					artifacts = append(artifacts[:i], artifacts[i+1:]...)
				case "duplicate":
					artifacts = append(artifacts, artifact)
				case "corrupted digest":
					artifacts[i].SHA256 = strings.Repeat("0", 64)
				}
				break
			}
			if err := validatePackagedRecoveryCodecs(contractrecovery.RequiredCodecSchemaIDs(), artifacts); !errors.Is(err, ErrInvalidBackup) {
				t.Fatalf("invalid packaged codec admitted: %v", err)
			}
		})
	}
	ids := contractrecovery.RequiredCodecSchemaIDs()
	ids[0] = "mutated"
	if slices.Contains(contractrecovery.RequiredCodecSchemaIDs(), "mutated") {
		t.Fatal("required codec projection is mutable")
	}

}

func cloneRecoveryGeneration(value contractrecovery.RecoveryGeneration) contractrecovery.RecoveryGeneration {
	value.CodecSchemaIDs = append([]string(nil), value.CodecSchemaIDs...)
	return value
}
