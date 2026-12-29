package recovery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	contractrecovery "github.com/JochiRaider/cartulary/internal/gen/contractrecovery"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/google/uuid"
)

func TestGraphRestoreCurrentProjectionContract_Unit(t *testing.T) {
	t.Parallel()
	projected := contractrecovery.CurrentRecoveryGeneration
	for _, artifact := range []struct {
		name, body, digest, selectedBody, selectedDigest string
	}{
		{"registry", contractrecovery.CurrentGraphProjectionRestoreSourceRegistryJSON, contractrecovery.CurrentGraphProjectionRestoreSourceRegistrySHA256, projected.GraphSourceRegistryJSON, projected.GraphSourceRegistrySHA256},
		{"binding", contractrecovery.CurrentGraphProjectionRestoreImplementationBindingJSON, contractrecovery.CurrentGraphProjectionRestoreImplementationBindingSHA256, projected.GraphImplementationBindingJSON, projected.GraphImplementationBindingSHA256},
	} {
		actual := fmt.Sprintf("%x", sha256.Sum256([]byte(artifact.body)))
		if actual != artifact.digest || actual != artifact.selectedDigest || artifact.body != artifact.selectedBody {
			t.Errorf("current Graph %s bytes, published digest and selected generation disagree", artifact.name)
		}
	}

	var registry struct {
		SchemaID string `json:"schema_id"`
		Entries  []struct {
			SourceOwnerID              string   `json:"source_owner_id"`
			AuthoritativeFamilyID      string   `json:"authoritative_family_id"`
			ProjectionInputContractID  string   `json:"projection_input_contract_id"`
			ProjectionResultContractID string   `json:"projection_result_contract_id"`
			SemanticQuerySchemaIDs     []string `json:"semantic_query_schema_ids"`
		} `json:"entries"`
	}
	if err := json.Unmarshal([]byte(contractrecovery.CurrentGraphProjectionRestoreSourceRegistryJSON), &registry); err != nil {
		t.Fatalf("decode generated Graph restore current registry: %v", err)
	}
	if registry.SchemaID != "cartulary.graph_projection_restore_source_registry.v6" || len(registry.Entries) != 1 {
		t.Fatalf("current Graph restore registry is not current v5: %#v", registry)
	}
	entry := registry.Entries[0]
	if entry.SourceOwnerID != "network_flow_activity" ||
		entry.AuthoritativeFamilyID != "network_flow_activity.graph_views" ||
		entry.ProjectionInputContractID != "graph_projection.v2" ||
		entry.ProjectionResultContractID != "graph_projection_result.v2" ||
		!slices.Equal(entry.SemanticQuerySchemaIDs, []string{"cartulary.network_flow.graph_semantic_query.v3"}) {
		t.Fatalf("current Graph restore registry entry drifted: %#v", entry)
	}

	var binding map[string]any
	if err := json.Unmarshal([]byte(contractrecovery.CurrentGraphProjectionRestoreImplementationBindingJSON), &binding); err != nil {
		t.Fatalf("decode generated Graph restore current binding: %v", err)
	}
	if binding["schema_id"] != "cartulary.graph_projection_restore_implementation_binding.v9" ||
		binding["algorithm_id"] != "graphprojection.restore_rebuild.v5" ||
		binding["binding_id"] != "graphprojection.restore_rebuild.network_flow_graph_views.v8" ||
		binding["projection_schema_id"] != "graph_projection.v2" ||
		binding["recovery_state_catalog_sha256"] != projected.CatalogDigestSHA256 ||
		binding["source_registry_sha256"] != projected.GraphSourceRegistrySHA256 ||
		projected.GraphSourceRegistrySchemaID != registry.SchemaID ||
		projected.GraphImplementationBindingSchemaID != binding["schema_id"] {
		t.Fatalf("current Graph restore implementation binding drifted: %#v", binding)
	}
}

func TestGraphRestoreArtifactsResolveOnlyCurrent_Unit(t *testing.T) {
	generation, err := loadCurrentRecoveryGeneration()
	if err != nil {
		t.Fatalf("load current Recovery generation: %v", err)
	}
	projected := contractrecovery.CurrentRecoveryGeneration
	storage := &graphRestoreArtifactStorage{bodies: map[string][]byte{
		"graph-registry-current": []byte(projected.GraphSourceRegistryJSON),
		"graph-binding-current":  []byte(projected.GraphImplementationBindingJSON),
	}}
	service := &restoreService{storage: storage, generation: generation}
	proofs := currentGraphRestoreProofs(projected)
	resolved, err := resolveGraphRestoreArtifacts(context.Background(), service, generation, proofs)
	if err != nil || resolved.AlgorithmID != "graphprojection.restore_rebuild.v5" ||
		resolved.RecoveryStateCatalogSHA256 != projected.CatalogDigestSHA256 ||
		resolved.SourceRegistrySHA256 != projected.GraphSourceRegistrySHA256 ||
		resolved.ImplementationBindingSHA256 != projected.GraphImplementationBindingSHA256 {
		t.Fatalf("resolve exact current Graph restore artifacts: result=%#v err=%v", resolved, err)
	}
	if storage.readCalls != 2 {
		t.Fatalf("current Graph artifact reads = %d, want 2", storage.readCalls)
	}
}

func TestGraphRestoreArtifactsRejectRetiredBeforeArtifactRead_Unit(t *testing.T) {
	generation, err := loadCurrentRecoveryGeneration()
	if err != nil {
		t.Fatalf("load current Recovery generation: %v", err)
	}
	projected := contractrecovery.CurrentRecoveryGeneration
	for _, schemas := range retiredGraphRestoreSchemaPairs(t, projected) {
		t.Run(schemas[0]+"-"+schemas[1], func(t *testing.T) {
			storage := &graphRestoreArtifactStorage{bodies: map[string][]byte{}}
			service := &restoreService{storage: storage, generation: generation, release: testReleasePosition}
			proofs := currentGraphRestoreProofs(projected)
			registryProof := proofs["graph-registry-current"]
			registryProof.SchemaID = "cartulary.graph_projection_restore_source_registry." + schemas[0]
			proofs["graph-registry-current"] = registryProof
			bindingProof := proofs["graph-binding-current"]
			bindingProof.SchemaID = "cartulary.graph_projection_restore_implementation_binding." + schemas[1]
			proofs["graph-binding-current"] = bindingProof
			if _, err := resolveGraphRestoreArtifacts(context.Background(), service, generation, proofs); !errors.Is(err, ErrInvalidBackup) {
				t.Fatalf("retired Graph %v artifacts were admitted: %v", schemas, err)
			}
			if storage.readCalls != 0 {
				t.Fatalf("retired Graph %v artifacts caused %d reads before rejection", schemas, storage.readCalls)
			}
		})
	}
}

func TestRestoreRejectsRetiredGraphBindingsBeforeTargetMutation_Unit(t *testing.T) {
	generation, err := loadCurrentRecoveryGeneration()
	if err != nil {
		t.Fatalf("load current Recovery generation: %v", err)
	}
	projected := contractrecovery.CurrentRecoveryGeneration
	for _, schemas := range append(retiredGraphRestoreSchemaPairs(t, projected), [2]string{"reference_pack", "v1"}) {
		t.Run(schemas[0]+"-"+schemas[1], func(t *testing.T) {
			proofs := currentGraphRestoreProofs(projected)
			registryProof := proofs["graph-registry-current"]
			if schemas[0] != "reference_pack" {
				registryProof.SchemaID = "cartulary.graph_projection_restore_source_registry." + schemas[0]
				proofs["graph-registry-current"] = registryProof
				bindingProof := proofs["graph-binding-current"]
				bindingProof.SchemaID = "cartulary.graph_projection_restore_implementation_binding." + schemas[1]
				proofs["graph-binding-current"] = bindingProof
			}
			otherProof := ArtifactProof{
				Kind: "postgres_snapshot", SchemaID: PostgresSnapshotArtifactV3SchemaID,
				LogicalRef: "postgres", ContentType: "application/json", PlaintextBytes: 2,
			}
			at := time.Date(2026, 8, 29, 20, 0, 0, 0, time.UTC)
			manifest := BackupIntegrityManifest{
				ApplicationCryptoFormat: ApplicationCryptoFormatID,
				SchemaID:                BackupIntegrityManifestV5SchemaID, BackupSetID: "00000000-0000-0000-0000-000000009401",
				ConsistencyPointAt: at, CreatedAt: at.Add(time.Minute), RetainedUntil: at.Add(30 * 24 * time.Hour),
				MigrationLineageID: testReleasePosition.LineageID, MigrationVersion: testReleasePosition.Version,
				RecoveryStateCatalogSHA256: projected.CatalogDigestSHA256,
				CodecRegistrySHA256:        projected.CodecRegistrySHA256,
				PostgresSnapshotRef:        "postgres", ObjectStoreManifestRef: "postgres",
				Artifacts: []ArtifactProof{proofs["graph-registry-current"], proofs["graph-binding-current"], otherProof},
			}
			if schemas[0] == "reference_pack" {
				manifest.RecoveryStateCatalogSHA256 = "b2b352c3fb2105c7371ae6d03f62572408fd7814fddd7203e5a3f00d25530be1"
			}
			if err := assignSelfDigest(integrityManifestDigestDomain, &manifest.ManifestSHA256, manifest); err != nil {
				t.Fatalf("digest old-Graph manifest: %v", err)
			}
			manifestBody, err := canonicaljson.MarshalExtension(manifest)
			if err != nil {
				t.Fatalf("encode old-Graph manifest: %v", err)
			}
			storage := &graphRestoreArtifactStorage{bodies: map[string][]byte{
				"integrity":              manifestBody,
				"graph-registry-current": []byte(projected.GraphSourceRegistryJSON),
				"graph-binding-current":  []byte(projected.GraphImplementationBindingJSON),
				"postgres":               []byte(`{}`),
			}}
			service := &restoreService{storage: storage, generation: generation, release: testReleasePosition}
			if _, err := service.validateIntegrityManifest(manifest); err != nil && schemas[0] != "reference_pack" {
				t.Fatalf("negative fixture fails unrelated manifest admission: %v", err)
			}
			manifestDigest := sha256.Sum256(manifestBody)
			verified := &VerifiedBackup{service: service, backupSet: BackupSet{
				BackupSetID: uuid.MustParse(manifest.BackupSetID), ConsistencyPointAt: manifest.ConsistencyPointAt,
				IntegrityManifestKey: "integrity", IntegrityManifestSizeBytes: int64(len(manifestBody)),
				IntegrityManifestSHA256: hex.EncodeToString(manifestDigest[:]),
			}}
			if err := verified.readManifests(context.Background()); !errors.Is(err, ErrInvalidBackup) {
				t.Fatalf("retired Graph %v verification error = %v, want ErrInvalidBackup", schemas, err)
			}
			// The integrity manifest is the only artifact read: a retired
			// generation is refused from the proofs that manifest lists.
			if storage.readCalls != 1 {
				t.Fatalf("retired Graph %v fixture read %d artifacts, want the integrity manifest alone", schemas, storage.readCalls)
			}
			// A backup that did not finish verification restores nothing.
			target := &recordingAtomicRestoreTarget{}
			if err := verified.Restore(context.Background(), target, nil); !errors.Is(err, ErrInvalidBackup) {
				t.Fatalf("retired Graph %v restore error = %v, want ErrInvalidBackup", schemas, err)
			}
			if target.atomicCalls != 0 {
				t.Fatalf("retired Graph %v restore entered target mutation %d times", schemas, target.atomicCalls)
			}
		})
	}
}

func TestGraphRestoreArtifactsFailClosedWhenMissingOrUnselected_Unit(t *testing.T) {
	generation, err := loadCurrentRecoveryGeneration()
	if err != nil {
		t.Fatalf("load current Recovery generation: %v", err)
	}
	service := &restoreService{generation: generation}
	if _, err := resolveGraphRestoreArtifacts(context.Background(), service, generation, map[string]ArtifactProof{}); !errors.Is(err, ErrInvalidBackup) {
		t.Fatalf("missing Graph restore artifacts were admitted: %v", err)
	}
	if _, err := resolveGraphRestoreArtifacts(context.Background(), service, nil, currentGraphRestoreProofs(contractrecovery.CurrentRecoveryGeneration)); !errors.Is(err, ErrInvalidBackup) {
		t.Fatalf("unselected Graph restore generation was admitted: %v", err)
	}
	projected := contractrecovery.CurrentRecoveryGeneration
	for _, ref := range []string{"graph-registry-current", "graph-binding-current"} {
		for _, corruptProof := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/proof=%t", ref, corruptProof), func(t *testing.T) {
				storage := &graphRestoreArtifactStorage{bodies: map[string][]byte{
					"graph-registry-current": []byte(projected.GraphSourceRegistryJSON),
					"graph-binding-current":  []byte(projected.GraphImplementationBindingJSON),
				}}
				proofs := currentGraphRestoreProofs(projected)
				if corruptProof {
					proof := proofs[ref]
					proof.PlaintextSHA256 = "unsupported"
					proofs[ref] = proof
				} else {
					// Still valid JSON, but not the generation's exact canonical bytes.
					storage.bodies[ref] = append(storage.bodies[ref], ' ')
				}
				service := &restoreService{storage: storage, generation: generation, release: testReleasePosition}
				if _, err := resolveGraphRestoreArtifacts(context.Background(), service, generation, proofs); !errors.Is(err, ErrInvalidBackup) {
					t.Fatalf("corrupted current Graph artifact admitted: %v", err)
				}
				if corruptProof && storage.readCalls != 0 {
					t.Fatal("unsupported digest caused artifact reads")
				}
			})
		}
	}
}

// Vary each retired identity independently while keeping its counterpart current.
func retiredGraphRestoreSchemaPairs(t *testing.T, projected contractrecovery.RecoveryGeneration) [][2]string {
	t.Helper()
	registryCurrent := graphRestoreSchemaVersion(t, projected.GraphSourceRegistrySchemaID, "cartulary.graph_projection_restore_source_registry.v")
	bindingCurrent := graphRestoreSchemaVersion(t, projected.GraphImplementationBindingSchemaID, "cartulary.graph_projection_restore_implementation_binding.v")
	pairs := make([][2]string, 0, registryCurrent+bindingCurrent)
	for version := 2; version < registryCurrent; version++ {
		pairs = append(pairs, [2]string{fmt.Sprintf("v%d", version), fmt.Sprintf("v%d", bindingCurrent)})
	}
	for version := 2; version < bindingCurrent; version++ {
		pairs = append(pairs, [2]string{fmt.Sprintf("v%d", registryCurrent), fmt.Sprintf("v%d", version)})
	}
	return pairs
}

func graphRestoreSchemaVersion(t *testing.T, schemaID string, prefix string) int {
	t.Helper()
	version, err := strconv.Atoi(strings.TrimPrefix(schemaID, prefix))
	if !strings.HasPrefix(schemaID, prefix) || err != nil || version < 2 {
		t.Fatalf("current Graph restore schema %q does not follow %sN", schemaID, prefix)
	}
	return version
}

func currentGraphRestoreProofs(projected contractrecovery.RecoveryGeneration) map[string]ArtifactProof {
	return map[string]ArtifactProof{
		"graph-registry-current": {
			Kind: "graph_projection_restore_source_registry", SchemaID: projected.GraphSourceRegistrySchemaID,
			LogicalRef: "graph-registry-current", PlaintextBytes: int64(len(projected.GraphSourceRegistryJSON)),
			PlaintextSHA256: projected.GraphSourceRegistrySHA256,
		},
		"graph-binding-current": {
			Kind: "graph_projection_restore_implementation_binding", SchemaID: projected.GraphImplementationBindingSchemaID,
			LogicalRef: "graph-binding-current", PlaintextBytes: int64(len(projected.GraphImplementationBindingJSON)),
			PlaintextSHA256: projected.GraphImplementationBindingSHA256,
		},
	}
}

type graphRestoreArtifactStorage struct {
	bodies    map[string][]byte
	readCalls int
}

type recordingAtomicRestoreTarget struct{ atomicCalls int }

func (target *recordingAtomicRestoreTarget) WithAtomicRestore(
	context.Context,
	*recoverystate.Catalog,
	func(RestoreMutation) error,
) error {
	target.atomicCalls++
	return errors.New("unexpected target mutation")
}

func (*graphRestoreArtifactStorage) WriteArtifact(context.Context, string, []byte, string) (BackupArtifactProof, error) {
	return BackupArtifactProof{}, errors.New("unexpected artifact write")
}

func (storage *graphRestoreArtifactStorage) ReadArtifact(_ context.Context, key string, _ int64) ([]byte, error) {
	storage.readCalls++
	body, ok := storage.bodies[key]
	if !ok {
		return nil, errors.New("artifact unavailable")
	}
	return append([]byte(nil), body...), nil
}

func (*graphRestoreArtifactStorage) WriteArtifactStream(context.Context, BackupArtifactStreamWriteRequest) (BackupArtifactStreamProof, error) {
	return BackupArtifactStreamProof{}, errors.New("unexpected artifact stream write")
}

func (storage *graphRestoreArtifactStorage) ResolveArtifactStream(_ context.Context, identity BackupArtifactIdentity, destination io.Writer) (BackupArtifactStreamProof, error) {
	storage.readCalls++
	body, ok := storage.bodies[identity.LogicalRef]
	if !ok {
		return BackupArtifactStreamProof{}, errors.New("artifact unavailable")
	}
	_, err := destination.Write(body)
	return BackupArtifactStreamProof{LogicalRef: identity.LogicalRef}, err
}

func (*graphRestoreArtifactStorage) ReadArtifactStream(context.Context, BackupArtifactStreamProof, io.Writer) error {
	return errors.New("unexpected artifact read under a proof")
}

// resolveGraphRestoreArtifacts runs the Graph Projection step of a
// verification pass over the proofs an integrity manifest would list.
func resolveGraphRestoreArtifacts(ctx context.Context, service *restoreService, generation *recoveryGeneration, proofs map[string]ArtifactProof) (graphProjectionRestoreArtifacts, error) {
	verified := &VerifiedBackup{service: service, generation: generation, listed: proofs, artifacts: map[string]BackupArtifactStreamProof{}}
	err := verified.readGraphArtifacts(ctx)
	return verified.graph, err
}
