package recovery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	recoverystate "github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/google/uuid"
)

type CaptureParams struct {
	SourceBindings     TargetBindingDigests
	BackupSetID        uuid.UUID
	ConsistencyPointAt time.Time
	CreatedAt          time.Time
	RetainedUntil      time.Time
	// Phases is told when the PostgreSQL phase and the object phase start.
	Phases PhaseReporter
}

// CaptureStage names the Core 01 backup_create phase whose work failed.
// Integrity proof is not a reported phase; its failure has its own reason.
type CaptureStage string

const (
	CaptureStagePostgresBackup CaptureStage = "postgres_backup"
	CaptureStageObjectBackup   CaptureStage = "object_backup"
	CaptureStageIntegrityProof CaptureStage = "integrity_proof"
)

// CaptureStageError attributes a capture failure to its stage. The cause stays
// wrapped, and the message is the cause's.
type CaptureStageError struct {
	Stage CaptureStage
	Cause error
}

func (err *CaptureStageError) Error() string {
	if err == nil || err.Cause == nil {
		return "recovery: capture stage failed"
	}
	return err.Cause.Error()
}

func (err *CaptureStageError) Unwrap() error {
	if err == nil {
		return nil
	}
	return err.Cause
}

func captureStageFailure(stage CaptureStage, cause error) error {
	if cause == nil {
		return nil
	}
	return &CaptureStageError{Stage: stage, Cause: cause}
}

type CaptureService struct {
	snapshots    SnapshotRepository
	storage      StreamingBackupStorage
	state        *recoverystate.Catalog
	inventories  *ObjectInventoryCatalog
	generation   *recoveryGeneration
	extensions   *ExtensionBackupCatalog
	proofScratch PrivateStaging // borrowed for this service's operation lifetime
	release      MigrationPosition
}

func NewCaptureService(
	snapshots SnapshotRepository,
	storage StreamingBackupStorage,
	stateCatalog *recoverystate.Catalog,
	inventories *ObjectInventoryCatalog,
	extensions *ExtensionBackupCatalog,
	proofScratch PrivateStaging,
	release MigrationPosition,
) (*CaptureService, error) {
	if snapshots == nil || storage == nil || stateCatalog == nil || inventories == nil || extensions == nil || proofScratch == nil {
		return nil, fmt.Errorf("%w: capture dependencies are required", ErrInvalidBackup)
	}
	if !release.Valid() {
		return nil, fmt.Errorf("%w: capture requires the release's migration position", ErrInvalidBackup)
	}
	if err := stateCatalog.ValidateFrozen(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBackup, err)
	}
	if len(stateCatalog.RequiredTableNames()) != recoverystate.RequiredTableCount {
		return nil, fmt.Errorf("%w: required table count drift", ErrInvalidBackup)
	}
	generation, err := loadCurrentRecoveryGeneration()
	if err != nil {
		return nil, err
	}
	if stateCatalog.DigestSHA256() != generation.stateCatalog.DigestSHA256() {
		return nil, fmt.Errorf("%w: capture requires the current Recovery generation catalog", ErrInvalidBackup)
	}
	if err := extensions.validateStateCatalog(stateCatalog); err != nil {
		return nil, err
	}
	return &CaptureService{
		snapshots: snapshots, storage: storage, state: stateCatalog, inventories: inventories,
		generation: generation, extensions: extensions, proofScratch: proofScratch,
		release: release,
	}, nil
}

func (service *CaptureService) Capture(
	ctx context.Context,
	params CaptureParams,
) (CapturedBackup, error) {
	if service == nil {
		return CapturedBackup{}, fmt.Errorf("%w: capture service is unavailable", ErrInvalidBackup)
	}
	if params.BackupSetID == uuid.Nil {
		params.BackupSetID = uuid.New()
	}
	params.ConsistencyPointAt = backupTimestamp(params.ConsistencyPointAt.UTC())
	params.CreatedAt = backupTimestamp(params.CreatedAt.UTC())
	params.RetainedUntil = backupTimestamp(params.RetainedUntil.UTC())
	if params.ConsistencyPointAt.IsZero() || params.CreatedAt.IsZero() ||
		!params.RetainedUntil.After(params.CreatedAt) {
		return CapturedBackup{}, fmt.Errorf("%w: capture timestamps are invalid", ErrInvalidBackup)
	}

	// The snapshot covers every database read. It is committed before the
	// members held in stores are streamed, so that streaming, which can take
	// hours, holds no snapshot.
	var snapshotted snapshotCapture
	var runErr error
	err := service.snapshots.WithinCapture(ctx, func(snapshot Snapshot, control TargetControl) error {
		snapshotted, runErr = service.captureSnapshot(ctx, snapshot, control, params)
		return runErr
	}, func() error {
		runErr = service.captureStoredObjects(ctx, params.BackupSetID, &snapshotted)
		return runErr
	})
	if err != nil {
		if runErr == nil {
			// The snapshot transaction failed around the capture: its
			// retention lease, begin, target-control read or commit.
			err = captureStageFailure(CaptureStagePostgresBackup, err)
		}
		return CapturedBackup{}, err
	}

	postgresProof, err := service.writePostgresSnapshot(ctx, params, snapshotted)
	if err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStagePostgresBackup, err)
	}
	objectManifestProof, objectSummaryProof, err := service.writeObjectManifest(ctx, params, snapshotted.objectEntries)
	if err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStageObjectBackup, err)
	}
	artifacts := append([]ArtifactProof(nil), snapshotted.unitProofs...)
	artifacts = append(artifacts,
		artifactProof("postgres_snapshot", PostgresSnapshotArtifactV3SchemaID, postgresProof),
		artifactProof("object_store_manifest", ObjectStoreBackupManifestV2SchemaID, objectManifestProof),
		artifactProof("object_store_summary", ObjectStoreBackupSummaryV2SchemaID, objectSummaryProof),
	)
	integrity, integrityProof, err := service.writeIntegrityManifest(ctx, params, snapshotted.position, artifacts, postgresProof.LogicalRef, objectManifestProof.LogicalRef)
	if err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStageIntegrityProof, err)
	}
	return CapturedBackup{
		BackupSetID: params.BackupSetID, PostgresProof: postgresProof,
		ObjectManifestProof: objectManifestProof,
		IntegrityProof:      integrityProof, IntegrityManifest: integrity,
	}, nil
}

// writePostgresSnapshot writes the snapshot artifact that lists the captured
// table units and binding proofs.
func (service *CaptureService) writePostgresSnapshot(ctx context.Context, params CaptureParams, snapshotted snapshotCapture) (BackupArtifactStreamProof, error) {
	artifact := PostgresSnapshotArtifact{
		SchemaID:                   PostgresSnapshotArtifactV3SchemaID,
		BackupSetID:                params.BackupSetID.String(),
		ConsistencyPointAt:         params.ConsistencyPointAt,
		RecoveryStateCatalogSHA256: service.state.DigestSHA256(),
		TransactionIsolation:       snapshotTransactionIsolation,
		Units:                      snapshotted.units,
		ExtensionBindingProofs:     snapshotted.bindingProofs,
	}
	var err error
	artifact.SnapshotSHA256, err = postgresSnapshotDigest(artifact)
	if err != nil {
		return BackupArtifactStreamProof{}, err
	}
	body, err := canonicaljson.MarshalExtension(artifact)
	if err != nil || len(body) > maxPostgresSnapshotMetadataBytes {
		return BackupArtifactStreamProof{}, fmt.Errorf("%w: snapshot metadata encoding or size", ErrInvalidBackup)
	}
	return service.writeRawJSONArtifact(ctx, params.BackupSetID, "postgres_snapshot", body)
}

// writeObjectManifest writes the object manifest and its summary.
func (service *CaptureService) writeObjectManifest(ctx context.Context, params CaptureParams, entries []ObjectManifestEntry) (manifestProof BackupArtifactStreamProof, summaryProof BackupArtifactStreamProof, _ error) {
	manifest := ObjectStoreBackupManifest{
		SchemaID:                   ObjectStoreBackupManifestV2SchemaID,
		BackupSetID:                params.BackupSetID.String(),
		ConsistencyPointAt:         params.ConsistencyPointAt,
		RecoveryStateCatalogSHA256: service.state.DigestSHA256(),
		Objects:                    entries,
	}
	if err := assignSelfDigest(objectManifestDigestDomain, &manifest.ManifestSHA256, manifest); err != nil {
		return BackupArtifactStreamProof{}, BackupArtifactStreamProof{}, err
	}
	body, err := canonicaljson.MarshalExtension(manifest)
	if err != nil {
		return BackupArtifactStreamProof{}, BackupArtifactStreamProof{}, fmt.Errorf("encode object_store_manifest: %w", err)
	}
	if err := requireObjectManifestSize(int64(len(body))); err != nil {
		return BackupArtifactStreamProof{}, BackupArtifactStreamProof{}, err
	}
	manifestProof, err = service.writeRawJSONArtifact(ctx, params.BackupSetID, "object_store_manifest", body)
	if err != nil {
		return BackupArtifactStreamProof{}, BackupArtifactStreamProof{}, err
	}
	summaryProof, err = service.writeJSONArtifact(
		ctx, params.BackupSetID, "object_store_summary", ObjectStoreBackupSummaryV2SchemaID, buildObjectSummary(params, manifest),
	)
	if err != nil {
		return BackupArtifactStreamProof{}, BackupArtifactStreamProof{}, err
	}
	return manifestProof, summaryProof, nil
}

// writeIntegrityManifest writes the Graph Projection restore registry and
// binding, which are generation proofs the integrity manifest binds, and then
// the integrity manifest over artifacts and those two.
func (service *CaptureService) writeIntegrityManifest(
	ctx context.Context,
	params CaptureParams,
	position MigrationPosition,
	artifacts []ArtifactProof,
	postgresSnapshotRef string,
	objectStoreManifestRef string,
) (BackupIntegrityManifest, BackupArtifactStreamProof, error) {
	registryProof, err := service.writeRawJSONArtifact(
		ctx, params.BackupSetID, "graph_projection_restore_source_registry", service.generation.graph.SourceRegistryJSON,
	)
	if err != nil {
		return BackupIntegrityManifest{}, BackupArtifactStreamProof{}, err
	}
	bindingProof, err := service.writeRawJSONArtifact(
		ctx, params.BackupSetID, "graph_projection_restore_implementation_binding", service.generation.graph.ImplementationBindingJSON,
	)
	if err != nil {
		return BackupIntegrityManifest{}, BackupArtifactStreamProof{}, err
	}
	artifacts = append(artifacts,
		artifactProof("graph_projection_restore_implementation_binding", service.generation.bindingSchemaID, bindingProof),
		artifactProof("graph_projection_restore_source_registry", service.generation.registrySchemaID, registryProof),
	)
	sort.Slice(artifacts, func(left, right int) bool {
		if artifacts[left].Kind != artifacts[right].Kind {
			return artifacts[left].Kind < artifacts[right].Kind
		}
		return artifacts[left].LogicalRef < artifacts[right].LogicalRef
	})
	integrity := BackupIntegrityManifest{
		ApplicationCryptoFormat:    ApplicationCryptoFormatID,
		SchemaID:                   BackupIntegrityManifestV5SchemaID,
		BackupSetID:                params.BackupSetID.String(),
		ConsistencyPointAt:         params.ConsistencyPointAt,
		CreatedAt:                  params.CreatedAt,
		RetainedUntil:              params.RetainedUntil,
		MigrationLineageID:         position.LineageID,
		MigrationVersion:           position.Version,
		RecoveryStateCatalogSHA256: service.state.DigestSHA256(),
		CodecRegistrySHA256:        service.generation.codecRegistrySHA256,
		PostgresSnapshotRef:        postgresSnapshotRef,
		ObjectStoreManifestRef:     objectStoreManifestRef,
		Artifacts:                  artifacts,
	}
	if err := assignSelfDigest(integrityManifestDigestDomain, &integrity.ManifestSHA256, integrity); err != nil {
		return BackupIntegrityManifest{}, BackupArtifactStreamProof{}, err
	}
	proof, err := service.writeJSONArtifact(
		ctx, params.BackupSetID, "integrity_manifest", BackupIntegrityManifestV5SchemaID, integrity,
	)
	if err != nil {
		return BackupIntegrityManifest{}, BackupArtifactStreamProof{}, err
	}
	return integrity, proof, nil
}

// snapshotCapture is what one repeatable-read snapshot yields: the Postgres
// units and binding proofs, the object inventory entries, and the migration
// position of the database it read.
type snapshotCapture struct {
	position      MigrationPosition
	units         []PostgresUnitDescriptor
	unitProofs    []ArtifactProof
	bindingProofs []PostgresBindingProof
	inventory     []inventoriedObject
	objectEntries []ObjectManifestEntry
}

// inventoriedObject is one member of the object inventory the snapshot listed.
type inventoriedObject struct {
	ownerID  string
	familyID string
	member   ObjectMember
}

// captureSnapshot reads one snapshot: the table units, the binding proofs,
// the object inventory and the members whose bytes the database holds. A
// source that is not serving fails before any phase starts, so that failure
// carries no stage.
func (service *CaptureService) captureSnapshot(
	ctx context.Context,
	snapshot Snapshot,
	control TargetControl,
	params CaptureParams,
) (snapshotCapture, error) {
	if snapshot == nil {
		return snapshotCapture{}, fmt.Errorf("%w: snapshot capability is nil", ErrInvalidBackup)
	}
	if err := control.RequireServing(params.SourceBindings); err != nil {
		return snapshotCapture{}, err
	}
	// A backup restores only at the position it records, and this release
	// restores only at its own (Core 01 REQ-01-648). A source elsewhere fails
	// like a source that is not serving: before any phase, with no stage.
	position, err := snapshot.MigrationPosition(ctx)
	if err != nil {
		return snapshotCapture{}, fmt.Errorf("%w: %w", ErrSourceMigrationPosition, err)
	}
	if position != service.release {
		return snapshotCapture{}, fmt.Errorf("%w: source at %s, release at %s", ErrSourceMigrationPosition, position, service.release)
	}
	params.Phases.start(PhasePostgresBackup)
	captured := snapshotCapture{position: position, bindingProofs: make([]PostgresBindingProof, 0, len(service.extensions.bindings))}
	for _, tableName := range service.state.RequiredTableNames() {
		proof, rowCount, err := service.captureTableUnit(ctx, snapshot, params.BackupSetID, tableName)
		if err != nil {
			return snapshotCapture{}, captureStageFailure(CaptureStagePostgresBackup, err)
		}
		captured.units = append(captured.units, PostgresUnitDescriptor{
			TableName: tableName, CodecID: postgresSnapshotUnitV1SchemaID,
			LogicalRef: proof.LogicalRef, RowCount: rowCount,
			PlaintextBytes: proof.PlaintextBytes, PlaintextSHA256: proof.PlaintextSHA256,
		})
		captured.unitProofs = append(captured.unitProofs, artifactProof("postgres_snapshot_unit", postgresSnapshotUnitV1SchemaID, proof))
	}
	for _, binding := range service.extensions.bindings {
		proof, err := computePostgresBindingProof(ctx, binding, service.proofScratch, snapshot.QueryRows)
		if err != nil {
			return snapshotCapture{}, captureStageFailure(
				CaptureStagePostgresBackup,
				fmt.Errorf("%w: logical binding capture failed: %w", ErrExtensionBindingInvalid, err),
			)
		}
		captured.bindingProofs = append(captured.bindingProofs, proof)
	}
	params.Phases.start(PhaseObjectBackup)
	inventory, err := service.inventoryObjects(ctx, snapshot)
	if err != nil {
		return snapshotCapture{}, captureStageFailure(CaptureStageObjectBackup, err)
	}
	captured.inventory = inventory
	captured.objectEntries, err = service.captureObjects(ctx, params.BackupSetID, inventory, snapshot)
	if err != nil {
		return snapshotCapture{}, captureStageFailure(CaptureStageObjectBackup, err)
	}
	return captured, nil
}

// captureStoredObjects streams the members held in stores. It runs after the
// snapshot is committed and completes the object entries, in manifest order.
func (service *CaptureService) captureStoredObjects(ctx context.Context, backupSetID uuid.UUID, captured *snapshotCapture) error {
	entries, err := service.captureObjects(ctx, backupSetID, captured.inventory, nil)
	if err != nil {
		return captureStageFailure(CaptureStageObjectBackup, err)
	}
	captured.objectEntries = append(captured.objectEntries, entries...)
	sort.Slice(captured.objectEntries, func(left, right int) bool {
		entries := captured.objectEntries
		if entries[left].ObjectFamilyID != entries[right].ObjectFamilyID {
			return entries[left].ObjectFamilyID < entries[right].ObjectFamilyID
		}
		return entries[left].LogicalObjectID < entries[right].LogicalObjectID
	})
	return nil
}

// validateMetadataKey admits a backup_sets artifact key. The key is the
// artifact's logical ref in canonical form, so each artifact has one key.
func validateMetadataKey(key string) error {
	if _, err := validateBackupLogicalRef(key); err != nil {
		return fmt.Errorf("backup metadata key: %w", err)
	}
	if canonical, err := normalizeArtifactKey(key); err != nil || canonical != key {
		return fmt.Errorf("%w: backup metadata key is not a canonical logical reference", ErrInvalidBackupArtifact)
	}
	return nil
}

func (service *CaptureService) captureTableUnit(
	ctx context.Context,
	snapshot Snapshot,
	backupSetID uuid.UUID,
	tableName string,
) (BackupArtifactStreamProof, int64, error) {
	logicalRef := fmt.Sprintf("backup_sets/%s/postgres/%s.ndjson", backupSetID, tableName)
	envelopeRef := logicalRef + ".envelope.json"
	reader, writer := io.Pipe()
	rowCountResult := make(chan int64, 1)
	go func() {
		rowCount, err := writePostgresUnit(ctx, writer, snapshot, tableName)
		rowCountResult <- rowCount
		_ = writer.CloseWithError(err)
	}()
	proof, writeErr := service.storage.WriteArtifactStream(ctx, BackupArtifactStreamWriteRequest{
		LogicalRef: logicalRef, EnvelopeRef: envelopeRef,
		ContentType: ndjsonContentType, Plaintext: reader,
	})
	_ = reader.Close()
	rowCount := <-rowCountResult
	if writeErr != nil {
		return BackupArtifactStreamProof{}, 0, fmt.Errorf("capture table %s: %w", tableName, writeErr)
	}
	return proof, rowCount, nil
}

func writePostgresUnit(
	ctx context.Context,
	writer io.Writer,
	snapshot Snapshot,
	tableName string,
) (int64, error) {
	rowsHasher := sha256.New()
	if err := writeCanonicalJSONLine(writer, struct {
		SchemaID   string `json:"schema_id"`
		RecordKind string `json:"record_kind"`
		TableName  string `json:"table_name"`
	}{postgresSnapshotUnitV1SchemaID, "header", tableName}); err != nil {
		return 0, err
	}
	var rowCount int64
	err := snapshot.StreamCanonicalTableRows(ctx, tableName, func(raw json.RawMessage) error {
		line, err := encodeUnitRowLine(raw)
		if err != nil {
			return fmt.Errorf("%w: table %s row is not canonicalizable: %v", ErrInvalidBackup, tableName, err)
		}
		if _, err := rowsHasher.Write(line); err != nil {
			return err
		}
		if _, err := writer.Write(line); err != nil {
			return err
		}
		rowCount++
		return nil
	})
	if err != nil {
		return 0, err
	}
	if err := writeCanonicalJSONLine(writer, struct {
		SchemaID   string `json:"schema_id"`
		RecordKind string `json:"record_kind"`
		RowCount   int64  `json:"row_count"`
		RowsSHA256 string `json:"rows_sha256"`
	}{
		postgresSnapshotUnitV1SchemaID, "trailer", rowCount,
		hex.EncodeToString(rowsHasher.Sum(nil)),
	}); err != nil {
		return 0, err
	}
	return rowCount, nil
}

// inventoryObjects lists every object family's members through the snapshot
// and validates the list. It reads no member.
func (service *CaptureService) inventoryObjects(ctx context.Context, snapshot Snapshot) ([]inventoriedObject, error) {
	familyIDs := make([]string, 0, len(service.inventories.providers))
	for familyID := range service.inventories.providers {
		familyIDs = append(familyIDs, familyID)
	}
	sort.Strings(familyIDs)
	inventory := make([]inventoriedObject, 0)
	seenStorageKeys := make(map[string]struct{})
	for _, familyID := range familyIDs {
		provider := service.inventories.providers[familyID]
		members, err := provider.Inventory(ctx, snapshot)
		if err != nil {
			return nil, fmt.Errorf("inventory object family %s: %w", familyID, err)
		}
		sort.Slice(members, func(left, right int) bool {
			if members[left].LogicalObjectID != members[right].LogicalObjectID {
				return members[left].LogicalObjectID < members[right].LogicalObjectID
			}
			return members[left].StorageKey < members[right].StorageKey
		})
		seenIDs := make(map[string]struct{}, len(members))
		for _, member := range members {
			if err := validateObjectMember(member); err != nil {
				return nil, fmt.Errorf("inventory object family %s: %w", familyID, err)
			}
			if _, duplicate := seenIDs[member.LogicalObjectID]; duplicate {
				return nil, fmt.Errorf("%w: duplicate logical object %s/%s", ErrInvalidBackup, familyID, member.LogicalObjectID)
			}
			seenIDs[member.LogicalObjectID] = struct{}{}
			if _, duplicate := seenStorageKeys[member.StorageKey]; duplicate {
				return nil, fmt.Errorf("%w: storage key %q is owned more than once", ErrInvalidBackup, member.StorageKey)
			}
			seenStorageKeys[member.StorageKey] = struct{}{}
			inventory = append(inventory, inventoriedObject{ownerID: provider.OwnerID(), familyID: familyID, member: member})
		}
	}
	return inventory, nil
}

// captureObjects streams one kind of inventoried member into backup storage
// and requires the size and digest the inventory recorded. With a snapshot it
// streams the members the database holds, through that snapshot. Without one
// it streams the members held in stores.
func (service *CaptureService) captureObjects(
	ctx context.Context,
	backupSetID uuid.UUID,
	inventory []inventoriedObject,
	snapshot Snapshot,
) ([]ObjectManifestEntry, error) {
	entries := make([]ObjectManifestEntry, 0)
	for _, object := range inventory {
		member, familyID := object.member, object.familyID
		if (member.OpenInSnapshot != nil) != (snapshot != nil) {
			continue
		}
		open := member.Open
		if snapshot != nil {
			open = func(ctx context.Context) (io.ReadCloser, error) { return member.OpenInSnapshot(ctx, snapshot) }
		}
		body, err := open(ctx)
		if err != nil {
			return nil, fmt.Errorf("open object %s/%s: %w", familyID, member.LogicalObjectID, err)
		}
		logicalRef := fmt.Sprintf("backup_sets/%s/objects/%s/%s", backupSetID, familyID, member.LogicalObjectID)
		proof, writeErr := service.storage.WriteArtifactStream(ctx, BackupArtifactStreamWriteRequest{
			LogicalRef: logicalRef, EnvelopeRef: BackupArtifactEnvelopeRef(logicalRef),
			ContentType: member.ContentType, Plaintext: body,
		})
		closeErr := body.Close()
		if writeErr != nil {
			return nil, fmt.Errorf("capture object %s/%s: %w", familyID, member.LogicalObjectID, writeErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close object %s/%s: %w", familyID, member.LogicalObjectID, closeErr)
		}
		if proof.PlaintextBytes != member.PlaintextBytes || proof.PlaintextSHA256 != member.PlaintextSHA256 {
			return nil, fmt.Errorf("%w: object changed during capture: %s/%s", ErrInvalidBackup, familyID, member.LogicalObjectID)
		}
		entries = append(entries, ObjectManifestEntry{
			OwnerID: object.ownerID, ObjectFamilyID: familyID,
			LogicalObjectID: member.LogicalObjectID, StorageKey: member.StorageKey,
			ContentType: member.ContentType, PlaintextBytes: member.PlaintextBytes,
			PlaintextSHA256: member.PlaintextSHA256, ArtifactRef: logicalRef,
		})
	}
	return entries, nil
}

func (service *CaptureService) writeJSONArtifact(
	ctx context.Context,
	backupSetID uuid.UUID,
	kind string,
	schemaID string,
	value any,
) (BackupArtifactStreamProof, error) {
	body, err := canonicaljson.MarshalExtension(value)
	if err != nil {
		return BackupArtifactStreamProof{}, fmt.Errorf("encode %s: %w", kind, err)
	}
	logicalRef := fmt.Sprintf("backup_sets/%s/%s.json", backupSetID, kind)
	return service.storage.WriteArtifactStream(ctx, BackupArtifactStreamWriteRequest{
		LogicalRef: logicalRef, EnvelopeRef: logicalRef + ".envelope.json",
		ContentType: jsonContentType, Plaintext: bytes.NewReader(body),
	})
}

func (service *CaptureService) writeRawJSONArtifact(
	ctx context.Context,
	backupSetID uuid.UUID,
	kind string,
	body []byte,
) (BackupArtifactStreamProof, error) {
	logicalRef := fmt.Sprintf("backup_sets/%s/%s.json", backupSetID, kind)
	return service.storage.WriteArtifactStream(ctx, BackupArtifactStreamWriteRequest{
		LogicalRef: logicalRef, EnvelopeRef: logicalRef + ".envelope.json",
		ContentType: jsonContentType, Plaintext: bytes.NewReader(body),
	})
}

func buildObjectSummary(
	params CaptureParams,
	manifest ObjectStoreBackupManifest,
) ObjectStoreBackupSummary {
	counts := make(map[string]int64)
	var total int64
	for _, object := range manifest.Objects {
		counts[object.ObjectFamilyID]++
		total += object.PlaintextBytes
	}
	families := make([]string, 0, len(counts))
	for family := range counts {
		families = append(families, family)
	}
	sort.Strings(families)
	familyCounts := make([]artifactCount, 0, len(families))
	for _, family := range families {
		familyCounts = append(familyCounts, artifactCount{Kind: family, Count: counts[family]})
	}
	return ObjectStoreBackupSummary{
		SchemaID:           ObjectStoreBackupSummaryV2SchemaID,
		BackupSetID:        params.BackupSetID.String(),
		ConsistencyPointAt: params.ConsistencyPointAt,
		ObjectCount:        int64(len(manifest.Objects)), TotalPlaintextBytes: total,
		FamilyCounts: familyCounts, ManifestSHA256: manifest.ManifestSHA256,
	}
}
