package recovery

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	contractrecovery "github.com/JochiRaider/cartulary/internal/gen/contractrecovery"
	recoverystate "github.com/JochiRaider/cartulary/internal/platform/recoverystate"
)

// recoveryGeneration is the one Recovery generation this release captures and
// restores. A backup is admitted only when its catalog and codec-registry pair
// names this generation exactly.
type recoveryGeneration struct {
	stateCatalog        *recoverystate.Catalog
	transactionRebuilds []string
	codecRegistrySHA256 string
	graph               graphProjectionRestoreArtifacts
	registrySchemaID    string
	bindingSchemaID     string
}

// RecoveryGenerationIdentity is the closed identity selected from a backup's
// exact recovery-state catalog and codec-registry pair.
type RecoveryGenerationIdentity struct {
	RecoveryStateCatalogSHA256       string
	CodecRegistrySHA256              string
	GraphSourceRegistrySHA256        string
	GraphImplementationBindingSHA256 string
	GraphAlgorithmID                 string
}

func (generation *recoveryGeneration) identity() RecoveryGenerationIdentity {
	if generation == nil {
		return RecoveryGenerationIdentity{}
	}
	return RecoveryGenerationIdentity{
		RecoveryStateCatalogSHA256:       generation.stateCatalog.DigestSHA256(),
		CodecRegistrySHA256:              generation.codecRegistrySHA256,
		GraphSourceRegistrySHA256:        generation.graph.SourceRegistrySHA256,
		GraphImplementationBindingSHA256: generation.graph.ImplementationBindingSHA256,
		GraphAlgorithmID:                 generation.graph.AlgorithmID,
	}
}

// admits reports whether a backup's catalog and codec-registry pair names this
// generation.
func (generation *recoveryGeneration) admits(catalogSHA256 string, codecRegistrySHA256 string) bool {
	return generation != nil &&
		catalogSHA256 == generation.stateCatalog.DigestSHA256() &&
		codecRegistrySHA256 == generation.codecRegistrySHA256
}

func loadCurrentRecoveryGeneration() (*recoveryGeneration, error) {
	if contractrecovery.RecoveryGenerationRegistrySchemaID != "cartulary.recovery_generation_registry.v1" {
		return nil, fmt.Errorf("%w: generated Recovery generation registry is malformed", ErrInvalidBackup)
	}
	return loadRecoveryGeneration(contractrecovery.CurrentRecoveryGeneration)
}

func loadRecoveryGeneration(projected contractrecovery.RecoveryGeneration) (*recoveryGeneration, error) {
	if strings.TrimSpace(projected.GenerationID) == "" {
		return nil, fmt.Errorf("%w: Recovery generation ID is missing", ErrInvalidBackup)
	}
	if sha256Hex([]byte(projected.CatalogJSON)) != projected.CatalogCanonicalSHA256 ||
		sha256Hex([]byte(projected.GraphSourceRegistryJSON)) != projected.GraphSourceRegistrySHA256 ||
		sha256Hex([]byte(projected.GraphImplementationBindingJSON)) != projected.GraphImplementationBindingSHA256 {
		return nil, fmt.Errorf("%w: Recovery generation canonical artifact digest mismatch", ErrInvalidBackup)
	}
	catalog, err := recoverystate.NewFrozenCatalogJSON(
		[]byte(projected.CatalogJSON),
		recoverystate.FrozenShape{
			ContributionCount: projected.ContributionCount, AuthoredTableCount: projected.AuthoredTableCount,
			RequiredTableCount: projected.RequiredTableCount, ObjectFamilyCount: projected.ObjectFamilyCount,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%w: generation %s: %v", ErrInvalidBackup, projected.GenerationID, err)
	}
	if catalog.DigestSHA256() != projected.CatalogDigestSHA256 {
		return nil, fmt.Errorf("%w: generation %s catalog digest mismatch", ErrInvalidBackup, projected.GenerationID)
	}
	rebuilds, err := transactionRebuilds(catalog)
	if err != nil {
		return nil, fmt.Errorf("%w: generation %s: %w", ErrInvalidBackup, projected.GenerationID, err)
	}
	codecSchemaIDs := append([]string(nil), projected.CodecSchemaIDs...)
	requiredCodecs := contractrecovery.RequiredCodecSchemaIDs()
	emittedCodecs := []string{BackupArtifactEnvelopeV3SchemaID, BackupIntegrityManifestV5SchemaID,
		PostgresSnapshotArtifactV3SchemaID, postgresSnapshotUnitV1SchemaID, PostgresBindingProofV1SchemaID,
		ObjectStoreBackupManifestV2SchemaID, ObjectStoreBackupSummaryV2SchemaID, RecoveryJournalPayloadSchemaID,
		projected.GraphSourceRegistrySchemaID, projected.GraphImplementationBindingSchemaID}
	slices.Sort(emittedCodecs)
	if !slices.Equal(codecSchemaIDs, requiredCodecs) || !slices.Equal(codecSchemaIDs, emittedCodecs) {
		return nil, fmt.Errorf("%w: generation codec membership differs from required emitted formats", ErrInvalidBackup)
	}
	if err := validatePackagedRecoveryCodecs(requiredCodecs, contractrecovery.Artifacts); err != nil {
		return nil, err
	}
	if !sort.StringsAreSorted(codecSchemaIDs) || hasDuplicateStrings(codecSchemaIDs) ||
		codecRegistrySHA256(codecSchemaIDs) != projected.CodecRegistrySHA256 {
		return nil, fmt.Errorf("%w: generation %s codec registry mismatch", ErrInvalidBackup, projected.GenerationID)
	}
	var binding struct {
		SchemaID                   string `json:"schema_id"`
		AlgorithmID                string `json:"algorithm_id"`
		RecoveryStateCatalogSHA256 string `json:"recovery_state_catalog_sha256"`
		SourceRegistrySHA256       string `json:"source_registry_sha256"`
	}
	if err := json.Unmarshal([]byte(projected.GraphImplementationBindingJSON), &binding); err != nil ||
		binding.SchemaID != projected.GraphImplementationBindingSchemaID ||
		binding.AlgorithmID != projected.GraphAlgorithmID ||
		binding.RecoveryStateCatalogSHA256 != projected.CatalogDigestSHA256 ||
		binding.SourceRegistrySHA256 != projected.GraphSourceRegistrySHA256 {
		return nil, fmt.Errorf("%w: generation %s Graph implementation binding mismatch", ErrInvalidBackup, projected.GenerationID)
	}
	var sourceRegistry struct {
		SchemaID string `json:"schema_id"`
	}
	if err := json.Unmarshal([]byte(projected.GraphSourceRegistryJSON), &sourceRegistry); err != nil ||
		sourceRegistry.SchemaID != projected.GraphSourceRegistrySchemaID {
		return nil, fmt.Errorf("%w: generation %s Graph source registry mismatch", ErrInvalidBackup, projected.GenerationID)
	}
	return &recoveryGeneration{
		stateCatalog:        catalog,
		transactionRebuilds: rebuilds,
		codecRegistrySHA256: projected.CodecRegistrySHA256,
		registrySchemaID:    projected.GraphSourceRegistrySchemaID,
		bindingSchemaID:     projected.GraphImplementationBindingSchemaID,
		graph: graphProjectionRestoreArtifacts{
			AlgorithmID: projected.GraphAlgorithmID, RecoveryStateCatalogSHA256: projected.CatalogDigestSHA256,
			SourceRegistryJSON:          []byte(projected.GraphSourceRegistryJSON),
			SourceRegistrySHA256:        projected.GraphSourceRegistrySHA256,
			ImplementationBindingJSON:   []byte(projected.GraphImplementationBindingJSON),
			ImplementationBindingSHA256: projected.GraphImplementationBindingSHA256,
		},
	}, nil
}

func codecRegistrySHA256(schemaIDs []string) string {
	sum := sha256.Sum256([]byte(codecRegistryDomain + strings.Join(schemaIDs, "\n") + "\n"))
	return hex.EncodeToString(sum[:])
}

func hasDuplicateStrings(values []string) bool {
	for index := 1; index < len(values); index++ {
		if values[index-1] == values[index] {
			return true
		}
	}
	return false
}

// Resolve the selected codecs against the packaged schema bytes, independently
// of the generation's self-consistent ID list and digest.
func validatePackagedRecoveryCodecs(required []string, artifacts []contractrecovery.Artifact) error {
	resolved := make(map[string]bool, len(required))
	for _, artifact := range artifacts {
		if !strings.HasSuffix(artifact.Path, ".schema.json") {
			continue
		}
		var schema struct {
			ID string `json:"$id"`
		}
		if err := json.Unmarshal([]byte(artifact.JSON), &schema); err != nil {
			return fmt.Errorf("%w: malformed packaged Recovery schema", ErrInvalidBackup)
		}
		if !slices.Contains(required, schema.ID) {
			continue
		}
		if resolved[schema.ID] || sha256Hex([]byte(artifact.JSON)) != artifact.SHA256 {
			return fmt.Errorf("%w: packaged Recovery codec integrity mismatch", ErrInvalidBackup)
		}
		resolved[schema.ID] = true
	}
	if len(resolved) != len(required) {
		return fmt.Errorf("%w: required Recovery codec is not packaged", ErrInvalidBackup)
	}
	return nil
}
