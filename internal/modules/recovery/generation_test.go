package recovery

import (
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

func TestRecoveryGenerationRegistryOwnsOneExactCurrentGeneration_Unit(t *testing.T) {
	generation, err := loadCurrentRecoveryGeneration()
	if err != nil {
		t.Fatalf("load current Recovery generation: %v", err)
	}
	emittedCodecs := []string{BackupArtifactEnvelopeV3SchemaID, BackupIntegrityManifestV4SchemaID,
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

func TestRecoveryGenerationSelectionDrivesCatalogCodecAndGraphValidation_Unit(t *testing.T) {
	generation, err := loadCurrentRecoveryGeneration()
	if err != nil {
		t.Fatalf("load current Recovery generation: %v", err)
	}
	service := &RestoreService{generation: generation, extensions: &ExtensionBackupCatalog{}}
	projected := contractrecovery.CurrentRecoveryGeneration
	integrity := BackupIntegrityManifest{
		ApplicationCryptoFormat: ApplicationCryptoFormatID,
		SchemaID:                BackupIntegrityManifestV4SchemaID, BackupSetID: "00000000-0000-0000-0000-000000000901",
		ConsistencyPointAt:         time.Date(2026, 8, 19, 6, 0, 0, 0, time.UTC),
		CreatedAt:                  time.Date(2026, 8, 19, 6, 1, 0, 0, time.UTC),
		RetainedUntil:              time.Date(2026, 9, 18, 6, 1, 0, 0, time.UTC),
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
	if !slices.Contains(RequiredRestoreAlgorithmIDs(generation.stateCatalog), generation.graph.AlgorithmID) {
		t.Fatalf("selected generation catalog omits Graph algorithm %s", generation.graph.AlgorithmID)
	}
	if !generation.identity().AdmitsRestoreGeneration(RestoreGenerationEvidence{TargetGenerationID: uuid.New(), RecoveryStateCatalogSHA256: projected.CatalogDigestSHA256, CodecRegistrySHA256: projected.CodecRegistrySHA256}) {
		t.Fatal("selected generation replay identity was rejected")
	}
	if generation.identity().AdmitsRestoreGeneration(RestoreGenerationEvidence{TargetGenerationID: uuid.New(), RecoveryStateCatalogSHA256: strings.Repeat("f", 64), CodecRegistrySHA256: projected.CodecRegistrySHA256}) {
		t.Fatal("unknown-generation replay identity was admitted")
	}
	t.Run("transfer closure rejects repeated artifacts", func(t *testing.T) {
		// The rejection happens before the closure reads the object manifest,
		// which this selection has no restore service to read.
		const manifestRef = "objects/manifest.json"
		integrity := BackupArtifactStreamProof{EnvelopeRef: "integrity.json.envelope.json", EnvelopeSHA256: strings.Repeat("b", 64)}
		repeated := map[string]ArtifactProof{manifestRef: {LogicalRef: manifestRef, EnvelopeRef: integrity.EnvelopeRef, EnvelopeSHA256: integrity.EnvelopeSHA256}}
		selection := backupGenerationSelection{integrity: BackupIntegrityManifest{ObjectStoreManifestRef: manifestRef}, generation: generation, proofs: repeated}
		if _, err := transferClosure(t.Context(), selection, integrity); !errors.Is(err, ErrInvalidTransfer) {
			t.Errorf("repeated artifacts: closure error %v; want %v", err, ErrInvalidTransfer)
		}
	})
	t.Run("transfer manifest lower bound", func(t *testing.T) {
		at := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
		frame := TransferManifest{SchemaID: TransferManifestSchemaID, ApplicationCryptoFormat: ApplicationCryptoFormatID, ReleaseSHA256: strings.Repeat("a", 64),
			Generation: transferGeneration(generation.identity()), ExportedAt: at.Add(time.Minute),
			Selection: transferSelection(BackupSet{BackupSetID: uuid.MustParse("10000000-0000-4000-8000-000000000043"), ConsistencyPointAt: at, CreatedAt: at, RetainedUntil: at.Add(time.Hour)})}
		digest := func(seed string) string {
			sum := sha256.Sum256([]byte(seed))
			return hex.EncodeToString(sum[:])
		}
		proofs := map[string]ArtifactProof{}
		for _, ref := range []string{"objects/manifest.json", "postgres/snapshot.json"} {
			proofs[ref] = ArtifactProof{LogicalRef: ref, EnvelopeRef: ref + ".envelope.json", EnvelopeSHA256: digest(ref)}
		}
		objects := make([]ObjectManifestEntry, 1000)
		for index := range objects {
			objects[index].ArtifactRef = fmt.Sprintf("backup_sets/b/objects/f/object-%04d", index)
		}
		size := func(artifacts []TransferArtifact) int {
			t.Helper()
			manifest := frame
			manifest.Artifacts = artifacts
			body, err := canonicaljson.Marshal(manifest)
			if err != nil {
				t.Fatal(err)
			}
			return len(body)
		}
		// summed is the manifest the bound adds up. exported is the one export
		// writes: it adds the integrity envelope, and every object has its
		// envelope reference, size and digest.
		summed := func() int {
			artifacts := []TransferArtifact{}
			for _, proof := range proofs {
				artifacts = append(artifacts, TransferArtifact{Reference: proof.EnvelopeRef, SHA256: proof.EnvelopeSHA256})
			}
			for _, object := range objects {
				artifacts = append(artifacts, TransferArtifact{Reference: object.ArtifactRef, SHA256: strings.Repeat("0", 64)})
			}
			return size(artifacts)
		}
		exported := func() int {
			artifacts := []TransferArtifact{{Reference: "integrity.json.envelope.json", SizeBytes: 9000, SHA256: digest("integrity")}}
			for _, proof := range proofs {
				artifacts = append(artifacts, TransferArtifact{Reference: proof.EnvelopeRef, SizeBytes: 1 << 20, SHA256: proof.EnvelopeSHA256})
			}
			for index, object := range objects {
				artifacts = append(artifacts, TransferArtifact{Reference: object.ArtifactRef + ".envelope.json", SizeBytes: int64(1000 + index), SHA256: digest(object.ArtifactRef)})
			}
			return size(artifacts)
		}
		pad := func(count int) { objects[0].ArtifactRef += strings.Repeat("p", count) }

		pad(TransferManifestMaximumBytes - exported())
		if got := exported(); got != TransferManifestMaximumBytes {
			t.Fatalf("padded exported manifest is %d bytes; want %d", got, TransferManifestMaximumBytes)
		}
		if err := requireTransferManifestLowerBound(frame, proofs, objects); err != nil {
			t.Fatalf("an exported manifest of exactly the maximum was rejected: %v", err)
		}
		pad(TransferManifestMaximumBytes - summed())
		if err := requireTransferManifestLowerBound(frame, proofs, objects); err != nil {
			t.Fatalf("a summed manifest of exactly the maximum was rejected: %v", err)
		}
		pad(1)
		if err := requireTransferManifestLowerBound(frame, proofs, objects); !errors.Is(err, ErrInvalidTransfer) {
			t.Fatalf("a summed manifest one byte over the maximum: error %v; want %v", err, ErrInvalidTransfer)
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
