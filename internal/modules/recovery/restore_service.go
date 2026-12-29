package recovery

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"sort"

	recoverystate "github.com/JochiRaider/cartulary/internal/platform/recoverystate"
)

type RestoreMutation interface {
	PreparePostgresTables(context.Context, []string) error
	InsertPostgresRow(context.Context, string, json.RawMessage) error
	FinishPostgresTable(context.Context, string) error
	ValidatePostgresBinding(context.Context, ExtensionBackupBinding, PostgresBindingProof) error
	RestoreObject(context.Context, ObjectManifestEntry, io.Reader) error
	RunCatalogAlgorithm(context.Context, string) error
}

type AtomicRestoreTarget interface {
	WithAtomicRestore(context.Context, *recoverystate.Catalog, func(RestoreMutation) error) error
}

func RequiredRestoreAlgorithmIDs(stateCatalog *recoverystate.Catalog) []string {
	if stateCatalog == nil {
		return nil
	}
	seen := make(map[string]struct{})
	for _, table := range stateCatalog.Document().Tables {
		if table.AlgorithmID != nil {
			seen[*table.AlgorithmID] = struct{}{}
		}
	}
	for _, family := range stateCatalog.Document().ObjectFamilies {
		if family.ValidationAlgorithmID != nil {
			seen[*family.ValidationAlgorithmID] = struct{}{}
		}
		if family.RestoreAlgorithmID != nil {
			seen[*family.RestoreAlgorithmID] = struct{}{}
		}
	}
	result := make([]string, 0, len(seen))
	for algorithmID := range seen {
		result = append(result, algorithmID)
	}
	sort.Strings(result)
	return result
}

type restoreService struct {
	storage    StreamingBackupStorage
	generation *recoveryGeneration
	extensions *ExtensionBackupCatalog
	// release is the migration position of this release, the only position
	// whose backups it admits.
	release MigrationPosition
}

type restoreVerificationEvidence struct {
	ManifestSHA256        string
	RestoredObjectCount   int64
	GraphRestoreArtifacts graphProjectionRestoreArtifacts
	stateCatalog          *recoverystate.Catalog
	codecRegistrySHA256   string
}

func newRestoreService(
	storage StreamingBackupStorage,
	stateCatalog *recoverystate.Catalog,
	extensions *ExtensionBackupCatalog,
	release MigrationPosition,
) (*restoreService, error) {
	if storage == nil || stateCatalog == nil || extensions == nil {
		return nil, fmt.Errorf("%w: restore dependencies are required", ErrInvalidBackup)
	}
	if !release.Valid() {
		return nil, fmt.Errorf("%w: restore composition requires the release's migration position", ErrInvalidBackup)
	}
	if err := stateCatalog.ValidateFrozen(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBackup, err)
	}
	generation, err := loadCurrentRecoveryGeneration()
	if err != nil {
		return nil, err
	}
	if stateCatalog.DigestSHA256() != generation.stateCatalog.DigestSHA256() {
		return nil, fmt.Errorf("%w: restore composition requires the current Recovery catalog", ErrInvalidBackup)
	}
	if err := extensions.validateStateCatalog(stateCatalog); err != nil {
		return nil, err
	}
	return &restoreService{
		storage: storage, generation: generation, extensions: extensions, release: release,
	}, nil
}

func (service *restoreService) restoreUnit(
	ctx context.Context,
	mutation RestoreMutation,
	unit PostgresUnitDescriptor,
	proof BackupArtifactStreamProof,
) error {
	reader, writer := io.Pipe()
	streamErr := make(chan error, 1)
	go func() {
		err := service.storage.ReadArtifactStream(ctx, proof, writer)
		streamErr <- err
		_ = writer.CloseWithError(err)
	}()
	parseErr := decodePostgresUnit(reader, unit, func(row json.RawMessage) error {
		return mutation.InsertPostgresRow(ctx, unit.TableName, row)
	})
	_ = reader.Close()
	readErr := <-streamErr
	if parseErr != nil {
		return parseErr
	}
	if readErr != nil {
		return readErr
	}
	return mutation.FinishPostgresTable(ctx, unit.TableName)
}

// restoreObject streams one object member into the target under its proof.
func (service *restoreService) restoreObject(
	ctx context.Context,
	mutation RestoreMutation,
	object ObjectManifestEntry,
	proof BackupArtifactStreamProof,
) error {
	reader, writer := io.Pipe()
	streamErr := make(chan error, 1)
	go func() {
		err := service.storage.ReadArtifactStream(ctx, proof, writer)
		streamErr <- err
		_ = writer.CloseWithError(err)
	}()
	restoreErr := mutation.RestoreObject(ctx, object, reader)
	_ = reader.Close()
	readErr := <-streamErr
	if restoreErr != nil {
		return restoreErr
	}
	return readErr
}

// decodePostgresUnit reads one table unit: a header line, the row lines and a
// trailer line. It passes each row to insert and requires the trailer's count
// and digest of the rows.
func decodePostgresUnit(
	reader io.Reader,
	unit PostgresUnitDescriptor,
	insert func(json.RawMessage) error,
) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), 64*1024*1024)
	decoder := postgresUnitDecoder{unit: unit, insert: insert, rowsHasher: sha256.New()}
	for scanner.Scan() {
		if err := decoder.record(append([]byte(nil), scanner.Bytes()...)); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if !decoder.trailerSeen {
		return fmt.Errorf("%w: unit trailer is missing", ErrInvalidBackup)
	}
	return nil
}

type postgresUnitDecoder struct {
	unit        PostgresUnitDescriptor
	insert      func(json.RawMessage) error
	line        int64
	rowCount    int64
	rowsHasher  hash.Hash
	trailerSeen bool
}

func (decoder *postgresUnitDecoder) record(raw []byte) error {
	decoder.line++
	var discriminator struct {
		SchemaID   string `json:"schema_id"`
		RecordKind string `json:"record_kind"`
	}
	if err := json.Unmarshal(raw, &discriminator); err != nil {
		return fmt.Errorf("%w: decode unit line %d: %v", ErrInvalidBackup, decoder.line, err)
	}
	if discriminator.SchemaID != postgresSnapshotUnitV1SchemaID {
		return fmt.Errorf("%w: wrong unit schema", ErrInvalidBackup)
	}
	switch discriminator.RecordKind {
	case "header":
		return decoder.header(raw)
	case "row":
		return decoder.row(raw)
	case "trailer":
		return decoder.trailer(raw)
	default:
		return fmt.Errorf("%w: invalid unit record kind", ErrInvalidBackup)
	}
}

func (decoder *postgresUnitDecoder) header(raw []byte) error {
	if decoder.line != 1 {
		return fmt.Errorf("%w: misplaced unit header", ErrInvalidBackup)
	}
	var header struct {
		SchemaID   string `json:"schema_id"`
		RecordKind string `json:"record_kind"`
		TableName  string `json:"table_name"`
	}
	if err := decodeBackupDocument(append(raw, '\n'), &header); err != nil || header.TableName != decoder.unit.TableName {
		return fmt.Errorf("%w: unit header mismatch", ErrInvalidBackup)
	}
	return nil
}

func (decoder *postgresUnitDecoder) row(raw []byte) error {
	if decoder.line == 1 || decoder.trailerSeen {
		return fmt.Errorf("%w: misplaced unit row", ErrInvalidBackup)
	}
	var record struct {
		SchemaID   string          `json:"schema_id"`
		RecordKind string          `json:"record_kind"`
		Row        json.RawMessage `json:"row"`
	}
	if err := strictDecodeJSON(raw, &record); err != nil {
		return fmt.Errorf("%w: invalid unit row: %v", ErrInvalidBackup, err)
	}
	canonical, err := encodeUnitRowLine(record.Row)
	if err != nil || !bytes.Equal(canonical, append(raw, '\n')) {
		return fmt.Errorf("%w: non-canonical unit row", ErrInvalidBackup)
	}
	_, _ = decoder.rowsHasher.Write(append(raw, '\n'))
	if err := decoder.insert(record.Row); err != nil {
		return err
	}
	decoder.rowCount++
	return nil
}

func (decoder *postgresUnitDecoder) trailer(raw []byte) error {
	if decoder.line == 1 || decoder.trailerSeen {
		return fmt.Errorf("%w: misplaced unit trailer", ErrInvalidBackup)
	}
	var trailer struct {
		SchemaID   string `json:"schema_id"`
		RecordKind string `json:"record_kind"`
		RowCount   int64  `json:"row_count"`
		RowsSHA256 string `json:"rows_sha256"`
	}
	if err := decodeBackupDocument(append(raw, '\n'), &trailer); err != nil ||
		trailer.RowCount != decoder.rowCount ||
		trailer.RowCount != decoder.unit.RowCount ||
		trailer.RowsSHA256 != hex.EncodeToString(decoder.rowsHasher.Sum(nil)) {
		return fmt.Errorf("%w: unit trailer mismatch", ErrInvalidBackup)
	}
	decoder.trailerSeen = true
	return nil
}

func (service *restoreService) validateIntegrityManifest(
	manifest BackupIntegrityManifest,
) (*recoveryGeneration, error) {
	generation := service.generation
	position := manifest.MigrationPosition()
	if manifest.ApplicationCryptoFormat != ApplicationCryptoFormatID || manifest.SchemaID != BackupIntegrityManifestV5SchemaID ||
		!generation.admits(manifest.RecoveryStateCatalogSHA256, manifest.CodecRegistrySHA256) ||
		len(manifest.Artifacts) < 3 || len(manifest.Artifacts) > 4096 || !position.Valid() {
		return nil, fmt.Errorf("%w: integrity manifest facts mismatch", ErrInvalidBackup)
	}
	actual := manifest.ManifestSHA256
	copyValue := manifest
	copyValue.ManifestSHA256 = ""
	if err := validateSelfDigest(integrityManifestDigestDomain, actual, copyValue); err != nil {
		return nil, err
	}
	// The manifest is authentic. One that records another position is intact
	// and is not this release's to restore (Core 01 REQ-01-648), which is a
	// different answer from damage.
	if position != service.release {
		return nil, fmt.Errorf("%w: backup at %s, release at %s", ErrBackupMigrationPosition, position, service.release)
	}
	return generation, nil
}

// graphRestoreProofs selects the two Graph Projection restore artifacts an
// integrity manifest lists and requires the digests of the generation.
func graphRestoreProofs(
	generation *recoveryGeneration,
	proofs map[string]ArtifactProof,
) (registry ArtifactProof, binding ArtifactProof, _ error) {
	registries, bindings := 0, 0
	for _, proof := range proofs {
		switch proof.Kind {
		case "graph_projection_restore_source_registry":
			registry = proof
			registries++
		case "graph_projection_restore_implementation_binding":
			binding = proof
			bindings++
		}
	}
	if generation == nil || registries != 1 || bindings != 1 {
		return ArtifactProof{}, ArtifactProof{}, fmt.Errorf("%w: Graph Projection restore artifacts are missing or duplicated", ErrInvalidBackup)
	}
	if registry.SchemaID != generation.registrySchemaID ||
		registry.PlaintextSHA256 != generation.graph.SourceRegistrySHA256 ||
		binding.SchemaID != generation.bindingSchemaID ||
		binding.PlaintextSHA256 != generation.graph.ImplementationBindingSHA256 {
		return ArtifactProof{}, ArtifactProof{}, fmt.Errorf("%w: Graph Projection restore artifact binding mismatch", ErrInvalidBackup)
	}
	return registry, binding, nil
}

// graphRestoreArtifacts requires the canonical bytes of the generation.
func graphRestoreArtifacts(
	generation *recoveryGeneration,
	registry ArtifactProof,
	binding ArtifactProof,
	registryBody []byte,
	bindingBody []byte,
) (graphProjectionRestoreArtifacts, error) {
	if !bytes.Equal(registryBody, generation.graph.SourceRegistryJSON) ||
		!bytes.Equal(bindingBody, generation.graph.ImplementationBindingJSON) {
		return graphProjectionRestoreArtifacts{}, fmt.Errorf("%w: Graph Projection restore artifact canonical bytes mismatch", ErrInvalidBackup)
	}
	return graphProjectionRestoreArtifacts{
		AlgorithmID:                 generation.graph.AlgorithmID,
		RecoveryStateCatalogSHA256:  generation.stateCatalog.DigestSHA256(),
		SourceRegistryJSON:          append([]byte(nil), registryBody...),
		SourceRegistrySHA256:        registry.PlaintextSHA256,
		ImplementationBindingJSON:   append([]byte(nil), bindingBody...),
		ImplementationBindingSHA256: binding.PlaintextSHA256,
	}, nil
}

func (service *restoreService) validatePostgresArtifact(
	integrity BackupIntegrityManifest,
	generation *recoveryGeneration,
	artifact PostgresSnapshotArtifact,
	proofs map[string]ArtifactProof,
) error {
	if artifact.SchemaID != PostgresSnapshotArtifactV3SchemaID ||
		artifact.BackupSetID != integrity.BackupSetID ||
		!artifact.ConsistencyPointAt.Equal(integrity.ConsistencyPointAt) ||
		artifact.RecoveryStateCatalogSHA256 != integrity.RecoveryStateCatalogSHA256 ||
		artifact.TransactionIsolation != snapshotTransactionIsolation ||
		generation == nil ||
		len(artifact.Units) != len(generation.stateCatalog.RequiredTableNames()) {
		return fmt.Errorf("%w: postgres snapshot facts mismatch", ErrInvalidBackup)
	}
	digest, err := postgresSnapshotDigest(artifact)
	if err != nil || digest != artifact.SnapshotSHA256 {
		return fmt.Errorf("%w: snapshot digest mismatch", ErrInvalidBackup)
	}
	if artifact.ExtensionBindingProofs == nil || len(artifact.ExtensionBindingProofs) != len(service.extensions.bindings) {
		return fmt.Errorf("%w: binding proof coverage mismatch", ErrExtensionBindingInvalid)
	}
	for index, binding := range service.extensions.bindings {
		if err := admitPostgresBindingProof(artifact.ExtensionBindingProofs[index], binding); err != nil {
			return err
		}
	}
	expectedTables := generation.stateCatalog.RequiredTableNames()
	seenRefs := make(map[string]bool, len(artifact.Units))
	for index, unit := range artifact.Units {
		if unit.LogicalRef == "" || seenRefs[unit.LogicalRef] {
			return fmt.Errorf("%w: duplicate or missing unit reference", ErrInvalidBackup)
		}
		seenRefs[unit.LogicalRef] = true
		if unit.TableName != expectedTables[index] ||
			unit.CodecID != postgresSnapshotUnitV1SchemaID ||
			unit.RowCount < 0 ||
			!validSHA256Hex(unit.PlaintextSHA256) {
			return fmt.Errorf("%w: postgres unit facts mismatch", ErrInvalidBackup)
		}
		proof, ok := proofs[unit.LogicalRef]
		if !ok || proof.SchemaID != postgresSnapshotUnitV1SchemaID ||
			proof.PlaintextBytes != unit.PlaintextBytes ||
			proof.PlaintextSHA256 != unit.PlaintextSHA256 {
			return fmt.Errorf("%w: postgres unit proof mismatch", ErrInvalidBackup)
		}
	}
	return nil
}

func (service *restoreService) validateObjectManifest(
	integrity BackupIntegrityManifest,
	generation *recoveryGeneration,
	manifest ObjectStoreBackupManifest,
) error {
	if manifest.SchemaID != ObjectStoreBackupManifestV2SchemaID ||
		manifest.BackupSetID != integrity.BackupSetID ||
		!manifest.ConsistencyPointAt.Equal(integrity.ConsistencyPointAt) ||
		generation == nil ||
		manifest.RecoveryStateCatalogSHA256 != generation.stateCatalog.DigestSHA256() {
		return fmt.Errorf("%w: object manifest facts mismatch", ErrInvalidBackup)
	}
	actual := manifest.ManifestSHA256
	copyValue := manifest
	copyValue.ManifestSHA256 = ""
	if err := validateSelfDigest(objectManifestDigestDomain, actual, copyValue); err != nil {
		return err
	}
	families := make(map[string]recoverystate.CatalogObjectFamily)
	for _, family := range generation.stateCatalog.Document().ObjectFamilies {
		families[family.ObjectFamilyID] = family
	}
	seen := make(map[string]struct{}, len(manifest.Objects))
	previous := ""
	for _, object := range manifest.Objects {
		family, admitted := families[object.ObjectFamilyID]
		identity := object.ObjectFamilyID + "\x00" + object.LogicalObjectID
		if !admitted || family.OwnerID != object.OwnerID ||
			(previous != "" && identity <= previous) ||
			!validSHA256Hex(object.PlaintextSHA256) ||
			object.PlaintextBytes < 0 {
			return fmt.Errorf("%w: object manifest entry mismatch", ErrInvalidBackup)
		}
		if _, duplicate := seen[identity]; duplicate {
			return fmt.Errorf("%w: duplicate object manifest entry", ErrInvalidBackup)
		}
		seen[identity] = struct{}{}
		previous = identity
	}
	return nil
}
