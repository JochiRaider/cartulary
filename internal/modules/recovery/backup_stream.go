package recovery

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	contractrecovery "github.com/JochiRaider/cartulary/internal/gen/contractrecovery"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	recoverystate "github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

const (
	PostgresSnapshotArtifactV3SchemaID  = "cartulary.postgres_snapshot_artifact.v3"
	postgresSnapshotUnitV1SchemaID      = "cartulary.postgres_snapshot_unit.v1"
	ObjectStoreBackupManifestV2SchemaID = "cartulary.object_store_backup_manifest.v2"
	ObjectStoreBackupSummaryV2SchemaID  = "cartulary.object_store_backup_summary.v2"
	BackupIntegrityManifestV4SchemaID   = "cartulary.backup_integrity_manifest.v4"
	snapshotTransactionIsolation        = "repeatable_read_read_only"
	codecRegistryDomain                 = "CARTULARY-RECOVERY-CODEC-REGISTRY-V1\n"
	postgresSnapshotDigestDomain        = "CARTULARY-POSTGRES-SNAPSHOT-ARTIFACT-V3\n"
	objectManifestDigestDomain          = "CARTULARY-OBJECT-STORE-BACKUP-MANIFEST-V2\n"
	integrityManifestDigestDomain       = "CARTULARY-BACKUP-INTEGRITY-MANIFEST-V4\n"
	ndjsonContentType                   = "application/x-ndjson"
	jsonContentType                     = "application/json"
)

var ErrInvalidBackup = errors.New("recovery: invalid backup")

// Snapshot is a capability scoped to one repository-owned, read-only,
// repeatable-read transaction. Implementations must invoke visit once per row
// in canonical row order and must not retain the capability after the callback.
type Snapshot interface {
	StreamCanonicalTableRows(
		ctx context.Context,
		tableName string,
		visit func(json.RawMessage) error,
	) error
	QueryRows(context.Context, sqlshape.Fragment, ...any) (SnapshotRows, error)
}

type SnapshotRows interface {
	Next() bool
	Scan(...any) error
	Err() error
	Close()
}

// SnapshotRepository owns the concrete transaction and guarantees that
// every table, source-owner inventory and installation control record observes
// the same database snapshot. Control admission precedes artifact publication.
type SnapshotRepository interface {
	WithinRepeatableReadReadOnly(
		ctx context.Context,
		run func(Snapshot, TargetControl) error,
	) error
}

type ObjectMember struct {
	LogicalObjectID string
	StorageKey      string
	ContentType     string
	PlaintextBytes  int64
	PlaintextSHA256 string
	Open            func(context.Context) (io.ReadCloser, error)
}

type ObjectInventoryProvider interface {
	OwnerID() string
	ObjectFamilyID() string
	InventoryAlgorithmID() string
	Inventory(context.Context, Snapshot) ([]ObjectMember, error)
}

type objectInventoryProvider struct {
	ownerID     string
	familyID    string
	algorithmID string
	inventory   func(context.Context, Snapshot) ([]ObjectMember, error)
}

func NewObjectInventoryProvider(
	ownerID string,
	familyID string,
	algorithmID string,
	inventory func(context.Context, Snapshot) ([]ObjectMember, error),
) ObjectInventoryProvider {
	return objectInventoryProvider{
		ownerID: ownerID, familyID: familyID, algorithmID: algorithmID, inventory: inventory,
	}
}

func (provider objectInventoryProvider) OwnerID() string {
	return provider.ownerID
}

func (provider objectInventoryProvider) ObjectFamilyID() string {
	return provider.familyID
}

func (provider objectInventoryProvider) InventoryAlgorithmID() string {
	return provider.algorithmID
}

func (provider objectInventoryProvider) Inventory(
	ctx context.Context,
	snapshot Snapshot,
) ([]ObjectMember, error) {
	if provider.inventory == nil {
		return nil, fmt.Errorf("%w: inventory function is missing", ErrInvalidBackup)
	}
	return provider.inventory(ctx, snapshot)
}

type ObjectSource interface {
	OpenRecoveryObject(context.Context, string) (io.ReadCloser, error)
	StatRecoveryObject(context.Context, string) (ObjectSourceInfo, error)
}

type ObjectSourceInfo struct {
	PlaintextBytes int64
}

func StoredObjectMember(
	source ObjectSource,
	logicalObjectID string,
	storageKey string,
	contentType string,
	plaintextBytes int64,
	plaintextSHA256 string,
) ObjectMember {
	return ObjectMember{
		LogicalObjectID: logicalObjectID,
		StorageKey:      storageKey,
		ContentType:     contentType,
		PlaintextBytes:  plaintextBytes,
		PlaintextSHA256: plaintextSHA256,
		Open: func(ctx context.Context) (io.ReadCloser, error) {
			if source == nil {
				return nil, fmt.Errorf("%w: object source is unavailable", ErrInvalidBackup)
			}
			return source.OpenRecoveryObject(ctx, storageKey)
		},
	}
}

func LogicalObjectID(prefix string, values ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(values, "\x00")))
	return prefix + ":" + hex.EncodeToString(sum[:])
}

type ObjectInventoryCatalog struct {
	providers map[string]ObjectInventoryProvider
}

func NewObjectInventoryCatalog(
	stateCatalog *recoverystate.Catalog,
	providers ...ObjectInventoryProvider,
) (*ObjectInventoryCatalog, error) {
	if stateCatalog == nil {
		return nil, fmt.Errorf("%w: recovery-state catalog is required", ErrInvalidBackup)
	}
	if err := stateCatalog.ValidateFrozen(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBackup, err)
	}
	expected := make(map[string]recoverystate.CatalogObjectFamily)
	for _, family := range stateCatalog.Document().ObjectFamilies {
		if family.BackupInclusion == recoverystate.InclusionRequired {
			expected[family.ObjectFamilyID] = family
		}
	}
	registered := make(map[string]ObjectInventoryProvider, len(providers))
	for _, provider := range providers {
		if provider == nil {
			return nil, fmt.Errorf("%w: nil object inventory provider", ErrInvalidBackup)
		}
		familyID := strings.TrimSpace(provider.ObjectFamilyID())
		family, admitted := expected[familyID]
		if !admitted {
			return nil, fmt.Errorf("%w: unclassified object family %q", ErrInvalidBackup, familyID)
		}
		if _, duplicate := registered[familyID]; duplicate {
			return nil, fmt.Errorf("%w: duplicate inventory provider for %q", ErrInvalidBackup, familyID)
		}
		if provider.OwnerID() != family.OwnerID ||
			family.InventoryAlgorithmID == nil ||
			provider.InventoryAlgorithmID() != *family.InventoryAlgorithmID {
			return nil, fmt.Errorf("%w: inventory provider does not match owner facts for %q", ErrInvalidBackup, familyID)
		}
		registered[familyID] = provider
	}
	if len(registered) != len(expected) {
		missing := make([]string, 0)
		for familyID := range expected {
			if registered[familyID] == nil {
				missing = append(missing, familyID)
			}
		}
		sort.Strings(missing)
		return nil, fmt.Errorf("%w: missing object inventory providers: %s", ErrInvalidBackup, strings.Join(missing, ", "))
	}
	return &ObjectInventoryCatalog{providers: registered}, nil
}

type PostgresUnitDescriptor struct {
	TableName       string `json:"table_name"`
	CodecID         string `json:"codec_id"`
	LogicalRef      string `json:"logical_ref"`
	RowCount        int64  `json:"row_count"`
	PlaintextBytes  int64  `json:"plaintext_bytes"`
	PlaintextSHA256 string `json:"plaintext_sha256"`
}

type PostgresSnapshotArtifact struct {
	SchemaID                   string                   `json:"schema_id"`
	BackupSetID                string                   `json:"backup_set_id"`
	ConsistencyPointAt         time.Time                `json:"consistency_point_at"`
	RecoveryStateCatalogSHA256 string                   `json:"recovery_state_catalog_sha256"`
	TransactionIsolation       string                   `json:"transaction_isolation"`
	Units                      []PostgresUnitDescriptor `json:"units"`
	ExtensionBindingProofs     []PostgresBindingProof   `json:"extension_binding_proofs"`
	SnapshotSHA256             string                   `json:"snapshot_sha256"`
}

type ObjectManifestEntry struct {
	OwnerID         string `json:"owner_id"`
	ObjectFamilyID  string `json:"object_family_id"`
	LogicalObjectID string `json:"logical_object_id"`
	StorageKey      string `json:"storage_key"`
	ContentType     string `json:"content_type"`
	PlaintextBytes  int64  `json:"plaintext_bytes"`
	PlaintextSHA256 string `json:"plaintext_sha256"`
	ArtifactRef     string `json:"artifact_ref"`
}

type ObjectStoreBackupManifest struct {
	SchemaID                   string                `json:"schema_id"`
	BackupSetID                string                `json:"backup_set_id"`
	ConsistencyPointAt         time.Time             `json:"consistency_point_at"`
	RecoveryStateCatalogSHA256 string                `json:"recovery_state_catalog_sha256"`
	Objects                    []ObjectManifestEntry `json:"objects"`
	ManifestSHA256             string                `json:"manifest_sha256"`
}

type artifactCount struct {
	Kind  string `json:"kind"`
	Count int64  `json:"count"`
}

type ObjectStoreBackupSummary struct {
	SchemaID            string          `json:"schema_id"`
	BackupSetID         string          `json:"backup_set_id"`
	ConsistencyPointAt  time.Time       `json:"consistency_point_at"`
	ObjectCount         int64           `json:"object_count"`
	TotalPlaintextBytes int64           `json:"total_plaintext_bytes"`
	FamilyCounts        []artifactCount `json:"family_counts"`
	ManifestSHA256      string          `json:"manifest_sha256"`
}

type ArtifactProof struct {
	Kind            string `json:"kind"`
	SchemaID        string `json:"schema_id"`
	LogicalRef      string `json:"logical_ref"`
	ContentType     string `json:"content_type"`
	PlaintextBytes  int64  `json:"plaintext_bytes"`
	PlaintextSHA256 string `json:"plaintext_sha256"`
	EnvelopeRef     string `json:"envelope_ref"`
	EnvelopeSHA256  string `json:"envelope_sha256"`
}

type BackupIntegrityManifest struct {
	ApplicationCryptoFormat    string          `json:"application_crypto_format"`
	SchemaID                   string          `json:"schema_id"`
	BackupSetID                string          `json:"backup_set_id"`
	ConsistencyPointAt         time.Time       `json:"consistency_point_at"`
	CreatedAt                  time.Time       `json:"created_at"`
	RetainedUntil              time.Time       `json:"retained_until"`
	RecoveryStateCatalogSHA256 string          `json:"recovery_state_catalog_sha256"`
	CodecRegistrySHA256        string          `json:"codec_registry_sha256"`
	PostgresSnapshotRef        string          `json:"postgres_snapshot_ref"`
	ObjectStoreManifestRef     string          `json:"object_store_manifest_ref"`
	Artifacts                  []ArtifactProof `json:"artifacts"`
	ManifestSHA256             string          `json:"manifest_sha256"`
}

type CapturedBackup struct {
	BackupSetID         uuid.UUID
	PostgresProof       BackupArtifactStreamProof
	ObjectManifestProof BackupArtifactStreamProof
	IntegrityProof      BackupArtifactStreamProof
	IntegrityManifest   BackupIntegrityManifest
}

type graphProjectionRestoreArtifacts struct {
	AlgorithmID                 string
	RecoveryStateCatalogSHA256  string
	SourceRegistryJSON          []byte
	SourceRegistrySHA256        string
	ImplementationBindingJSON   []byte
	ImplementationBindingSHA256 string
}

type CaptureParams struct {
	SourceBindings     TargetBindingDigests
	BackupSetID        uuid.UUID
	ConsistencyPointAt time.Time
	CreatedAt          time.Time
	RetainedUntil      time.Time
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
}

func NewCaptureService(
	snapshots SnapshotRepository,
	storage StreamingBackupStorage,
	stateCatalog *recoverystate.Catalog,
	inventories *ObjectInventoryCatalog,
	extensions *ExtensionBackupCatalog,
	proofScratch PrivateStaging,
) (*CaptureService, error) {
	if snapshots == nil || storage == nil || stateCatalog == nil || inventories == nil || extensions == nil || proofScratch == nil {
		return nil, fmt.Errorf("%w: capture dependencies are required", ErrInvalidBackup)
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

	var snapshotted snapshotCapture
	var runErr error
	err := service.snapshots.WithinRepeatableReadReadOnly(ctx, func(snapshot Snapshot, control TargetControl) error {
		snapshotted, runErr = service.captureSnapshot(ctx, snapshot, control, params)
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

	postgresArtifact := PostgresSnapshotArtifact{
		SchemaID:                   PostgresSnapshotArtifactV3SchemaID,
		BackupSetID:                params.BackupSetID.String(),
		ConsistencyPointAt:         params.ConsistencyPointAt,
		RecoveryStateCatalogSHA256: service.state.DigestSHA256(),
		TransactionIsolation:       snapshotTransactionIsolation,
		Units:                      snapshotted.units,
		ExtensionBindingProofs:     snapshotted.bindingProofs,
	}
	postgresArtifact.SnapshotSHA256, err = postgresSnapshotDigest(postgresArtifact)
	if err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStagePostgresBackup, err)
	}
	postgresBody, err := canonicaljson.MarshalExtension(postgresArtifact)
	if err != nil || len(postgresBody) > maxPostgresSnapshotMetadataBytes {
		return CapturedBackup{}, captureStageFailure(CaptureStagePostgresBackup, fmt.Errorf("%w: snapshot metadata encoding or size", ErrInvalidBackup))
	}
	postgresProof, err := service.writeRawJSONArtifact(ctx, params.BackupSetID, "postgres_snapshot", postgresBody)
	if err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStagePostgresBackup, err)
	}

	objectManifest := ObjectStoreBackupManifest{
		SchemaID:                   ObjectStoreBackupManifestV2SchemaID,
		BackupSetID:                params.BackupSetID.String(),
		ConsistencyPointAt:         params.ConsistencyPointAt,
		RecoveryStateCatalogSHA256: service.state.DigestSHA256(),
		Objects:                    snapshotted.objectEntries,
	}
	if err := assignSelfDigest(objectManifestDigestDomain, &objectManifest.ManifestSHA256, objectManifest); err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStageObjectBackup, err)
	}
	objectManifestBody, err := json.Marshal(objectManifest)
	if err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStageObjectBackup, fmt.Errorf("encode object_store_manifest: %w", err))
	}
	if err := requireObjectManifestSize(int64(len(objectManifestBody))); err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStageObjectBackup, err)
	}
	objectManifestProof, err := service.writeRawJSONArtifact(ctx, params.BackupSetID, "object_store_manifest", objectManifestBody)
	if err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStageObjectBackup, err)
	}
	summary := buildObjectSummary(params, objectManifest)
	objectSummaryProof, err := service.writeJSONArtifact(
		ctx, params.BackupSetID, "object_store_summary", ObjectStoreBackupSummaryV2SchemaID, summary,
	)
	if err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStageObjectBackup, err)
	}
	// The Graph restore registry and binding are generation proofs that the
	// integrity manifest binds, so their failures belong to integrity proof.
	graphSourceRegistryProof, err := service.writeRawJSONArtifact(
		ctx,
		params.BackupSetID,
		"graph_projection_restore_source_registry",
		service.generation.graph.SourceRegistryJSON,
	)
	if err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStageIntegrityProof, err)
	}
	graphImplementationBindingProof, err := service.writeRawJSONArtifact(
		ctx,
		params.BackupSetID,
		"graph_projection_restore_implementation_binding",
		service.generation.graph.ImplementationBindingJSON,
	)
	if err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStageIntegrityProof, err)
	}

	artifacts := append([]ArtifactProof(nil), snapshotted.unitProofs...)
	artifacts = append(artifacts,
		artifactProof("graph_projection_restore_implementation_binding", service.generation.bindingSchemaID, graphImplementationBindingProof),
		artifactProof("graph_projection_restore_source_registry", service.generation.registrySchemaID, graphSourceRegistryProof),
		artifactProof("postgres_snapshot", PostgresSnapshotArtifactV3SchemaID, postgresProof),
		artifactProof("object_store_manifest", ObjectStoreBackupManifestV2SchemaID, objectManifestProof),
		artifactProof("object_store_summary", ObjectStoreBackupSummaryV2SchemaID, objectSummaryProof),
	)
	sort.Slice(artifacts, func(left, right int) bool {
		if artifacts[left].Kind != artifacts[right].Kind {
			return artifacts[left].Kind < artifacts[right].Kind
		}
		return artifacts[left].LogicalRef < artifacts[right].LogicalRef
	})
	integrity := BackupIntegrityManifest{
		ApplicationCryptoFormat:    ApplicationCryptoFormatID,
		SchemaID:                   BackupIntegrityManifestV4SchemaID,
		BackupSetID:                params.BackupSetID.String(),
		ConsistencyPointAt:         params.ConsistencyPointAt,
		CreatedAt:                  params.CreatedAt,
		RetainedUntil:              params.RetainedUntil,
		RecoveryStateCatalogSHA256: service.state.DigestSHA256(),
		CodecRegistrySHA256:        service.generation.codecRegistrySHA256,
		PostgresSnapshotRef:        postgresProof.LogicalRef,
		ObjectStoreManifestRef:     objectManifestProof.LogicalRef,
		Artifacts:                  artifacts,
	}
	if err := assignSelfDigest(integrityManifestDigestDomain, &integrity.ManifestSHA256, integrity); err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStageIntegrityProof, err)
	}
	integrityProof, err := service.writeJSONArtifact(
		ctx, params.BackupSetID, "integrity_manifest", BackupIntegrityManifestV4SchemaID, integrity,
	)
	if err != nil {
		return CapturedBackup{}, captureStageFailure(CaptureStageIntegrityProof, err)
	}
	return CapturedBackup{
		BackupSetID: params.BackupSetID, PostgresProof: postgresProof,
		ObjectManifestProof: objectManifestProof,
		IntegrityProof:      integrityProof, IntegrityManifest: integrity,
	}, nil
}

// snapshotCapture is what one repeatable-read snapshot yields: the Postgres
// units and binding proofs, and the object inventory entries.
type snapshotCapture struct {
	units         []PostgresUnitDescriptor
	unitProofs    []ArtifactProof
	bindingProofs []PostgresBindingProof
	objectEntries []ObjectManifestEntry
}

// captureSnapshot reads one snapshot. A source that is not serving fails
// before any phase starts, so that failure carries no stage.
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
	captured := snapshotCapture{bindingProofs: make([]PostgresBindingProof, 0, len(service.extensions.bindings))}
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
	objectEntries, err := service.captureObjectInventories(ctx, snapshot, params.BackupSetID)
	if err != nil {
		return snapshotCapture{}, captureStageFailure(CaptureStageObjectBackup, err)
	}
	captured.objectEntries = objectEntries
	return captured, nil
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

// ProofFromMetadata resolves the stream proof of the artifact a backup_sets
// key names. A malformed key fails before any storage read.
func ProofFromMetadata(
	ctx context.Context,
	storage StreamingBackupStorage,
	key string,
	plaintextBytes int64,
	plaintextSHA256 string,
) (BackupArtifactStreamProof, error) {
	if err := validateMetadataKey(key); err != nil {
		return BackupArtifactStreamProof{}, err
	}
	resolver, ok := storage.(ObjectProofResolver)
	if !ok {
		return BackupArtifactStreamProof{}, fmt.Errorf("%w: object proof resolver is required", ErrInvalidBackup)
	}
	return resolver.ResolveObjectProof(ctx, ObjectManifestEntry{
		LogicalObjectID: "metadata",
		StorageKey:      key,
		ContentType:     jsonContentType,
		PlaintextBytes:  plaintextBytes,
		PlaintextSHA256: plaintextSHA256,
		ArtifactRef:     key,
	})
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
		canonical, err := canonicalJSONObject(raw)
		if err != nil {
			return fmt.Errorf("%w: table %s row is not canonicalizable: %v", ErrInvalidBackup, tableName, err)
		}
		record := struct {
			SchemaID   string          `json:"schema_id"`
			RecordKind string          `json:"record_kind"`
			Row        json.RawMessage `json:"row"`
		}{postgresSnapshotUnitV1SchemaID, "row", canonical}
		line, err := json.Marshal(record)
		if err != nil {
			return err
		}
		line = append(line, '\n')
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

func (service *CaptureService) captureObjectInventories(
	ctx context.Context,
	snapshot Snapshot,
	backupSetID uuid.UUID,
) ([]ObjectManifestEntry, error) {
	familyIDs := make([]string, 0, len(service.inventories.providers))
	for familyID := range service.inventories.providers {
		familyIDs = append(familyIDs, familyID)
	}
	sort.Strings(familyIDs)
	entries := make([]ObjectManifestEntry, 0)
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
			body, err := member.Open(ctx)
			if err != nil {
				return nil, fmt.Errorf("open object %s/%s: %w", familyID, member.LogicalObjectID, err)
			}
			logicalRef := fmt.Sprintf(
				"backup_sets/%s/objects/%s/%s",
				backupSetID, familyID, member.LogicalObjectID,
			)
			proof, writeErr := service.storage.WriteArtifactStream(ctx, BackupArtifactStreamWriteRequest{
				LogicalRef: logicalRef, EnvelopeRef: logicalRef + ".envelope.json",
				ContentType: member.ContentType, Plaintext: body,
			})
			closeErr := body.Close()
			if writeErr != nil {
				return nil, fmt.Errorf("capture object %s/%s: %w", familyID, member.LogicalObjectID, writeErr)
			}
			if closeErr != nil {
				return nil, fmt.Errorf("close object %s/%s: %w", familyID, member.LogicalObjectID, closeErr)
			}
			if proof.PlaintextBytes != member.PlaintextBytes ||
				proof.PlaintextSHA256 != member.PlaintextSHA256 {
				return nil, fmt.Errorf("%w: object changed during capture: %s/%s", ErrInvalidBackup, familyID, member.LogicalObjectID)
			}
			entries = append(entries, ObjectManifestEntry{
				OwnerID: provider.OwnerID(), ObjectFamilyID: familyID,
				LogicalObjectID: member.LogicalObjectID, StorageKey: member.StorageKey,
				ContentType: member.ContentType, PlaintextBytes: member.PlaintextBytes,
				PlaintextSHA256: member.PlaintextSHA256, ArtifactRef: logicalRef,
			})
		}
	}
	sort.Slice(entries, func(left, right int) bool {
		if entries[left].ObjectFamilyID != entries[right].ObjectFamilyID {
			return entries[left].ObjectFamilyID < entries[right].ObjectFamilyID
		}
		return entries[left].LogicalObjectID < entries[right].LogicalObjectID
	})
	return entries, nil
}

func (service *CaptureService) writeJSONArtifact(
	ctx context.Context,
	backupSetID uuid.UUID,
	kind string,
	schemaID string,
	value any,
) (BackupArtifactStreamProof, error) {
	body, err := json.Marshal(value)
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

func CodecRegistrySHA256() string {
	return contractrecovery.CurrentRecoveryGeneration.CodecRegistrySHA256
}

func artifactProof(kind string, schemaID string, proof BackupArtifactStreamProof) ArtifactProof {
	return ArtifactProof{
		Kind: kind, SchemaID: schemaID, LogicalRef: proof.LogicalRef,
		ContentType: proof.ContentType, PlaintextBytes: proof.PlaintextBytes,
		PlaintextSHA256: proof.PlaintextSHA256, EnvelopeRef: proof.EnvelopeRef,
		EnvelopeSHA256: proof.EnvelopeSHA256,
	}
}

func streamProof(proof ArtifactProof) BackupArtifactStreamProof {
	return BackupArtifactStreamProof{
		LogicalRef: proof.LogicalRef, ContentType: proof.ContentType,
		PlaintextBytes: proof.PlaintextBytes, PlaintextSHA256: proof.PlaintextSHA256,
		EnvelopeRef: proof.EnvelopeRef, EnvelopeSHA256: proof.EnvelopeSHA256,
	}
}

func validateObjectMember(member ObjectMember) error {
	if strings.TrimSpace(member.LogicalObjectID) == "" ||
		strings.TrimSpace(member.StorageKey) == "" ||
		strings.ContainsAny(member.StorageKey, "\x00\r\n") ||
		member.PlaintextBytes < 0 ||
		!validSHA256Hex(member.PlaintextSHA256) ||
		member.Open == nil {
		return fmt.Errorf("%w: invalid object inventory member", ErrInvalidBackup)
	}
	if _, err := validateBackupContentType(member.ContentType); err != nil {
		return err
	}
	return nil
}

func canonicalJSONObject(raw json.RawMessage) (json.RawMessage, error) {
	decoded, err := canonicaljson.DecodeStrict(raw)
	if err != nil {
		return nil, err
	}
	value, ok := decoded.(map[string]any)
	if !ok || len(value) == 0 {
		return nil, fmt.Errorf("row object is empty")
	}
	return json.Marshal(value)
}

func writeCanonicalJSONLine(writer io.Writer, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	body = append(body, '\n')
	_, err = writer.Write(body)
	return err
}

func assignSelfDigest(domain string, destination *string, value any) error {
	*destination = ""
	body, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("%w: encode digest preimage: %v", ErrInvalidBackup, err)
	}
	sum := sha256.Sum256(append([]byte(domain), body...))
	*destination = hex.EncodeToString(sum[:])
	return nil
}

func validateSelfDigest(domain string, actual string, value any) error {
	if !validSHA256Hex(actual) {
		return fmt.Errorf("%w: invalid self digest", ErrInvalidBackup)
	}
	body, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("%w: encode digest preimage: %v", ErrInvalidBackup, err)
	}
	sum := sha256.Sum256(append([]byte(domain), body...))
	if hex.EncodeToString(sum[:]) != actual {
		return fmt.Errorf("%w: self digest mismatch", ErrInvalidBackup)
	}
	return nil
}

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

type RestoreService struct {
	storage    StreamingBackupStorage
	generation *recoveryGeneration
	extensions *ExtensionBackupCatalog
}

type restoreVerificationEvidence struct {
	ManifestSHA256        string
	RestoredObjectCount   int64
	GraphRestoreArtifacts graphProjectionRestoreArtifacts
	stateCatalog          *recoverystate.Catalog
	codecRegistrySHA256   string
}

func NewRestoreService(
	storage StreamingBackupStorage,
	stateCatalog *recoverystate.Catalog,
	extensions *ExtensionBackupCatalog,
) (*RestoreService, error) {
	if storage == nil || stateCatalog == nil || extensions == nil {
		return nil, fmt.Errorf("%w: restore dependencies are required", ErrInvalidBackup)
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
	return &RestoreService{
		storage: storage, generation: generation, extensions: extensions,
	}, nil
}

func (service *RestoreService) readVerificationEvidence(
	ctx context.Context,
	integrityProof BackupArtifactStreamProof,
) (restoreVerificationEvidence, error) {
	if service == nil {
		return restoreVerificationEvidence{}, fmt.Errorf("%w: restore service is required", ErrInvalidBackup)
	}
	integrityBody, err := service.readJSONArtifact(ctx, integrityProof, 32<<20)
	if err != nil {
		return restoreVerificationEvidence{}, err
	}
	var integrity BackupIntegrityManifest
	if err := strictDecodeJSON(integrityBody, &integrity); err != nil {
		return restoreVerificationEvidence{}, fmt.Errorf("%w: decode integrity manifest: %v", ErrInvalidBackup, err)
	}
	generation, err := service.validateIntegrityManifest(integrity)
	if err != nil {
		return restoreVerificationEvidence{}, err
	}
	proofs := make(map[string]ArtifactProof, len(integrity.Artifacts))
	var objectManifestProof ArtifactProof
	for _, proof := range integrity.Artifacts {
		if _, duplicate := proofs[proof.LogicalRef]; duplicate {
			return restoreVerificationEvidence{}, fmt.Errorf("%w: duplicate artifact proof", ErrInvalidBackup)
		}
		proofs[proof.LogicalRef] = proof
		if proof.LogicalRef == integrity.ObjectStoreManifestRef {
			objectManifestProof = proof
		}
	}
	graphArtifacts, err := service.resolveGraphProjectionRestoreArtifacts(ctx, generation, proofs)
	if err != nil {
		return restoreVerificationEvidence{}, err
	}
	if objectManifestProof.SchemaID != ObjectStoreBackupManifestV2SchemaID {
		return restoreVerificationEvidence{}, fmt.Errorf("%w: object manifest proof is missing", ErrInvalidBackup)
	}
	objectManifest, err := service.readObjectManifest(ctx, integrity, generation, objectManifestProof)
	if err != nil {
		return restoreVerificationEvidence{}, err
	}
	return restoreVerificationEvidence{
		ManifestSHA256:        integrity.ManifestSHA256,
		RestoredObjectCount:   int64(len(objectManifest.Objects)),
		GraphRestoreArtifacts: graphArtifacts,
		stateCatalog:          generation.stateCatalog,
		codecRegistrySHA256:   generation.codecRegistrySHA256,
	}, nil
}

func (service *RestoreService) Restore(
	ctx context.Context,
	target AtomicRestoreTarget,
	integrityProof BackupArtifactStreamProof,
) error {
	if service == nil || target == nil {
		return fmt.Errorf("%w: restore service and target are required", ErrInvalidBackup)
	}
	integrityBody, err := service.readJSONArtifact(ctx, integrityProof, 32<<20)
	if err != nil {
		return err
	}
	var integrity BackupIntegrityManifest
	if err := strictDecodeJSON(integrityBody, &integrity); err != nil {
		return fmt.Errorf("%w: decode integrity manifest: %v", ErrInvalidBackup, err)
	}
	generation, err := service.validateIntegrityManifest(integrity)
	if err != nil {
		return err
	}
	proofs := make(map[string]ArtifactProof, len(integrity.Artifacts))
	for _, proof := range integrity.Artifacts {
		if _, duplicate := proofs[proof.LogicalRef]; duplicate {
			return fmt.Errorf("%w: duplicate artifact proof %q", ErrInvalidBackup, proof.LogicalRef)
		}
		proofs[proof.LogicalRef] = proof
		if err := service.storage.ReadArtifactStream(ctx, streamProof(proof), io.Discard); err != nil {
			return fmt.Errorf("preflight artifact %s: %w", proof.LogicalRef, err)
		}
	}
	if _, err := service.resolveGraphProjectionRestoreArtifacts(ctx, generation, proofs); err != nil {
		return err
	}
	postgresProof, admitted := proofs[integrity.PostgresSnapshotRef]
	if !admitted || postgresProof.SchemaID != PostgresSnapshotArtifactV3SchemaID {
		return fmt.Errorf("%w: postgres snapshot proof is missing", ErrInvalidBackup)
	}
	objectManifestProof, admitted := proofs[integrity.ObjectStoreManifestRef]
	if !admitted || objectManifestProof.SchemaID != ObjectStoreBackupManifestV2SchemaID {
		return fmt.Errorf("%w: object manifest proof is missing", ErrInvalidBackup)
	}
	postgresBody, err := service.readJSONArtifact(ctx, streamProof(postgresProof), maxPostgresSnapshotMetadataBytes)
	if err != nil {
		return err
	}
	var postgresArtifact PostgresSnapshotArtifact
	if err := decodePostgresSnapshot(postgresBody, &postgresArtifact); err != nil {
		return fmt.Errorf("%w: decode postgres snapshot: %v", ErrInvalidBackup, err)
	}
	if err := service.validatePostgresArtifact(integrity, generation, postgresArtifact, proofs); err != nil {
		return err
	}
	objectManifest, objectProofs, err := service.readObjectClosure(ctx, integrity, generation, objectManifestProof)
	if err != nil {
		return err
	}

	return target.WithAtomicRestore(ctx, generation.stateCatalog, func(mutation RestoreMutation) error {
		tableNames := generation.stateCatalog.RequiredTableNames()
		if err := mutation.PreparePostgresTables(ctx, tableNames); err != nil {
			return err
		}
		unitsByTable := make(map[string]PostgresUnitDescriptor, len(postgresArtifact.Units))
		for _, unit := range postgresArtifact.Units {
			unitsByTable[unit.TableName] = unit
		}
		boundTables := make(map[string]bool, len(service.extensions.bindings))
		for index, binding := range service.extensions.bindings {
			table := binding.CurrentCodec.Postgres.Mapping().TableName
			unit := unitsByTable[table]
			if err := service.restoreUnit(ctx, mutation, unit, proofs[unit.LogicalRef]); err != nil {
				return err
			}
			if err := mutation.ValidatePostgresBinding(ctx, binding, postgresArtifact.ExtensionBindingProofs[index]); err != nil {
				return err
			}
			boundTables[table] = true
		}
		for _, unit := range postgresArtifact.Units {
			if boundTables[unit.TableName] {
				continue
			}
			if err := service.restoreUnit(ctx, mutation, unit, proofs[unit.LogicalRef]); err != nil {
				return err
			}
		}
		for _, object := range objectManifest.Objects {
			proof := objectProofs[object.ArtifactRef]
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
				return restoreStageFailure(RestoreStepObjectStoreRestore, restoreErr)
			}
			if readErr != nil {
				return restoreStageFailure(RestoreStepObjectStoreRestore, readErr)
			}
		}
		for _, algorithmID := range RequiredRestoreAlgorithmIDs(generation.stateCatalog) {
			if err := mutation.RunCatalogAlgorithm(ctx, algorithmID); err != nil {
				return fmt.Errorf("run catalog restore algorithm %s: %w", algorithmID, err)
			}
		}
		return nil
	})
}

// ObjectProofResolver binds object-manifest entries to immutable envelope
// metadata without expanding the manifest's adopted v2 wire shape.
type ObjectProofResolver interface {
	ResolveObjectProof(context.Context, ObjectManifestEntry) (BackupArtifactStreamProof, error)
}

func (service *RestoreService) restoreUnit(
	ctx context.Context,
	mutation RestoreMutation,
	unit PostgresUnitDescriptor,
	proof ArtifactProof,
) error {
	reader, writer := io.Pipe()
	streamErr := make(chan error, 1)
	go func() {
		err := service.storage.ReadArtifactStream(ctx, streamProof(proof), writer)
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

func decodePostgresUnit(
	reader io.Reader,
	unit PostgresUnitDescriptor,
	insert func(json.RawMessage) error,
) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), 64*1024*1024)
	line := int64(0)
	rowCount := int64(0)
	rowsHasher := sha256.New()
	trailerSeen := false
	for scanner.Scan() {
		line++
		raw := append([]byte(nil), scanner.Bytes()...)
		var discriminator struct {
			SchemaID   string `json:"schema_id"`
			RecordKind string `json:"record_kind"`
		}
		if err := json.Unmarshal(raw, &discriminator); err != nil {
			return fmt.Errorf("%w: decode unit line %d: %v", ErrInvalidBackup, line, err)
		}
		if discriminator.SchemaID != postgresSnapshotUnitV1SchemaID {
			return fmt.Errorf("%w: wrong unit schema", ErrInvalidBackup)
		}
		switch discriminator.RecordKind {
		case "header":
			if line != 1 {
				return fmt.Errorf("%w: misplaced unit header", ErrInvalidBackup)
			}
			var header struct {
				SchemaID   string `json:"schema_id"`
				RecordKind string `json:"record_kind"`
				TableName  string `json:"table_name"`
			}
			if err := strictDecodeJSON(raw, &header); err != nil || header.TableName != unit.TableName {
				return fmt.Errorf("%w: unit header mismatch", ErrInvalidBackup)
			}
		case "row":
			if line == 1 || trailerSeen {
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
			canonical, err := canonicalJSONObject(record.Row)
			if err != nil || !bytes.Equal(canonical, record.Row) {
				return fmt.Errorf("%w: non-canonical unit row", ErrInvalidBackup)
			}
			_, _ = rowsHasher.Write(append(raw, '\n'))
			if err := insert(record.Row); err != nil {
				return err
			}
			rowCount++
		case "trailer":
			if line == 1 || trailerSeen {
				return fmt.Errorf("%w: misplaced unit trailer", ErrInvalidBackup)
			}
			var trailer struct {
				SchemaID   string `json:"schema_id"`
				RecordKind string `json:"record_kind"`
				RowCount   int64  `json:"row_count"`
				RowsSHA256 string `json:"rows_sha256"`
			}
			if err := strictDecodeJSON(raw, &trailer); err != nil ||
				trailer.RowCount != rowCount ||
				trailer.RowCount != unit.RowCount ||
				trailer.RowsSHA256 != hex.EncodeToString(rowsHasher.Sum(nil)) {
				return fmt.Errorf("%w: unit trailer mismatch", ErrInvalidBackup)
			}
			trailerSeen = true
		default:
			return fmt.Errorf("%w: invalid unit record kind", ErrInvalidBackup)
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if !trailerSeen {
		return fmt.Errorf("%w: unit trailer is missing", ErrInvalidBackup)
	}
	return nil
}

func (service *RestoreService) readJSONArtifact(
	ctx context.Context,
	proof BackupArtifactStreamProof,
	maxBytes int64,
) ([]byte, error) {
	if proof.PlaintextBytes > maxBytes {
		return nil, fmt.Errorf("%w: JSON artifact exceeds bound", ErrInvalidBackup)
	}
	var body bytes.Buffer
	if err := service.storage.ReadArtifactStream(ctx, proof, &body); err != nil {
		return nil, err
	}
	return body.Bytes(), nil
}

func (service *RestoreService) validateIntegrityManifest(
	manifest BackupIntegrityManifest,
) (*recoveryGeneration, error) {
	generation := service.generation
	if manifest.ApplicationCryptoFormat != ApplicationCryptoFormatID || manifest.SchemaID != BackupIntegrityManifestV4SchemaID ||
		!generation.admits(manifest.RecoveryStateCatalogSHA256, manifest.CodecRegistrySHA256) ||
		len(manifest.Artifacts) < 3 || len(manifest.Artifacts) > 4096 {
		return nil, fmt.Errorf("%w: integrity manifest facts mismatch", ErrInvalidBackup)
	}
	actual := manifest.ManifestSHA256
	copyValue := manifest
	copyValue.ManifestSHA256 = ""
	if err := validateSelfDigest(integrityManifestDigestDomain, actual, copyValue); err != nil {
		return nil, err
	}
	return generation, nil
}

func (service *RestoreService) resolveGraphProjectionRestoreArtifacts(
	ctx context.Context,
	generation *recoveryGeneration,
	proofs map[string]ArtifactProof,
) (graphProjectionRestoreArtifacts, error) {
	var registryProofs []ArtifactProof
	var bindingProofs []ArtifactProof
	for _, proof := range proofs {
		switch proof.Kind {
		case "graph_projection_restore_source_registry":
			registryProofs = append(registryProofs, proof)
		case "graph_projection_restore_implementation_binding":
			bindingProofs = append(bindingProofs, proof)
		}
	}
	if generation == nil || len(registryProofs) != 1 || len(bindingProofs) != 1 {
		return graphProjectionRestoreArtifacts{}, fmt.Errorf("%w: Graph Projection restore artifacts are missing or duplicated", ErrInvalidBackup)
	}
	registryProof := registryProofs[0]
	bindingProof := bindingProofs[0]
	if registryProof.Kind != "graph_projection_restore_source_registry" ||
		bindingProof.Kind != "graph_projection_restore_implementation_binding" {
		return graphProjectionRestoreArtifacts{}, fmt.Errorf("%w: Graph Projection restore artifact binding mismatch", ErrInvalidBackup)
	}
	if registryProof.SchemaID != generation.registrySchemaID ||
		registryProof.PlaintextSHA256 != generation.graph.SourceRegistrySHA256 ||
		bindingProof.SchemaID != generation.bindingSchemaID ||
		bindingProof.PlaintextSHA256 != generation.graph.ImplementationBindingSHA256 {
		return graphProjectionRestoreArtifacts{}, fmt.Errorf("%w: Graph Projection restore artifact binding mismatch", ErrInvalidBackup)
	}
	registryBody, err := service.readJSONArtifact(ctx, streamProof(registryProof), 1<<20)
	if err != nil {
		return graphProjectionRestoreArtifacts{}, err
	}
	bindingBody, err := service.readJSONArtifact(ctx, streamProof(bindingProof), 1<<20)
	if err != nil {
		return graphProjectionRestoreArtifacts{}, err
	}
	if !bytes.Equal(registryBody, generation.graph.SourceRegistryJSON) ||
		!bytes.Equal(bindingBody, generation.graph.ImplementationBindingJSON) {
		return graphProjectionRestoreArtifacts{}, fmt.Errorf("%w: Graph Projection restore artifact canonical bytes mismatch", ErrInvalidBackup)
	}
	return graphProjectionRestoreArtifacts{
		AlgorithmID:                 generation.graph.AlgorithmID,
		RecoveryStateCatalogSHA256:  generation.stateCatalog.DigestSHA256(),
		SourceRegistryJSON:          append([]byte(nil), registryBody...),
		SourceRegistrySHA256:        registryProof.PlaintextSHA256,
		ImplementationBindingJSON:   append([]byte(nil), bindingBody...),
		ImplementationBindingSHA256: bindingProof.PlaintextSHA256,
	}, nil
}

func (service *RestoreService) validatePostgresArtifact(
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

func (service *RestoreService) validateObjectManifest(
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

func strictDecodeJSON(body []byte, destination any) error {
	if _, err := canonicaljson.DecodeStrict(body); err != nil {
		return fmt.Errorf("invalid JSON admission: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return fmt.Errorf("trailing JSON value")
		}
		return err
	}
	return nil
}

func verifyBackupSetDurability(
	ctx context.Context,
	storage BackupStorage,
	stateCatalog *recoverystate.Catalog,
	extensions *ExtensionBackupCatalog,
	backupSet BackupSet,
) error {
	selection, err := readBackupSetGeneration(ctx, storage, stateCatalog, extensions, backupSet)
	if err != nil {
		return err
	}
	restore := selection.restore
	integrity := selection.integrity
	generation := selection.generation
	proofs := selection.proofs
	for _, proof := range proofs {
		if err := restore.storage.ReadArtifactStream(ctx, streamProof(proof), io.Discard); err != nil {
			return err
		}
	}
	if backupSet.PostgresArtifactKey != integrity.PostgresSnapshotRef {
		return fmt.Errorf("%w: postgres metadata selector mismatch", ErrInvalidBackup)
	}
	postgresProof, ok := proofs[backupSet.PostgresArtifactKey]
	if !ok ||
		postgresProof.PlaintextBytes != backupSet.PostgresArtifactSizeBytes ||
		postgresProof.PlaintextSHA256 != backupSet.PostgresArtifactSHA256 {
		return fmt.Errorf("%w: postgres metadata proof mismatch", ErrInvalidBackup)
	}
	postgresBody, err := restore.readJSONArtifact(ctx, streamProof(postgresProof), maxPostgresSnapshotMetadataBytes)
	if err != nil {
		return err
	}
	var postgresArtifact PostgresSnapshotArtifact
	if err := decodePostgresSnapshot(postgresBody, &postgresArtifact); err != nil {
		return fmt.Errorf("%w: decode postgres snapshot: %v", ErrInvalidBackup, err)
	}
	if err := restore.validatePostgresArtifact(integrity, generation, postgresArtifact, proofs); err != nil {
		return err
	}
	if backupSet.ObjectStoreArtifactKey != integrity.ObjectStoreManifestRef {
		return fmt.Errorf("%w: object metadata selector mismatch", ErrInvalidBackup)
	}
	objectProof, ok := proofs[backupSet.ObjectStoreArtifactKey]
	if !ok ||
		objectProof.PlaintextBytes != backupSet.ObjectStoreArtifactSizeBytes ||
		objectProof.PlaintextSHA256 != backupSet.ObjectStoreArtifactSHA256 {
		return fmt.Errorf("%w: object metadata proof mismatch", ErrInvalidBackup)
	}
	if _, _, err := restore.readObjectClosure(ctx, integrity, generation, objectProof); err != nil {
		return err
	}

	return nil
}

type backupGenerationSelection struct {
	restore    *RestoreService
	integrity  BackupIntegrityManifest
	generation *recoveryGeneration
	proofs     map[string]ArtifactProof
}

func readBackupSetGeneration(
	ctx context.Context,
	storage BackupStorage,
	stateCatalog *recoverystate.Catalog,
	extensions *ExtensionBackupCatalog,
	backupSet BackupSet,
) (backupGenerationSelection, error) {
	if stateCatalog == nil {
		return backupGenerationSelection{}, fmt.Errorf("%w: current recovery-state catalog is required", ErrInvalidBackup)
	}
	streaming, err := RequireStreamingBackupStorage(storage)
	if err != nil {
		return backupGenerationSelection{}, err
	}
	integrityProof, err := ProofFromMetadata(
		ctx,
		streaming,
		backupSet.IntegrityManifestKey,
		backupSet.IntegrityManifestSizeBytes,
		backupSet.IntegrityManifestSHA256,
	)
	if err != nil {
		return backupGenerationSelection{}, err
	}
	if integrityProof.PlaintextBytes > 32<<20 {
		return backupGenerationSelection{}, fmt.Errorf("%w: integrity manifest exceeds bound", ErrInvalidBackup)
	}
	var integrityBody bytes.Buffer
	if err := streaming.ReadArtifactStream(ctx, integrityProof, &integrityBody); err != nil {
		return backupGenerationSelection{}, err
	}
	var integrity BackupIntegrityManifest
	if err := strictDecodeJSON(integrityBody.Bytes(), &integrity); err != nil {
		return backupGenerationSelection{}, fmt.Errorf("%w: decode integrity manifest: %v", ErrInvalidBackup, err)
	}
	restore, err := NewRestoreService(streaming, stateCatalog, extensions)
	if err != nil {
		return backupGenerationSelection{}, err
	}
	generation, err := restore.validateIntegrityManifest(integrity)
	if err != nil {
		return backupGenerationSelection{}, err
	}
	if integrity.BackupSetID != backupSet.BackupSetID.String() ||
		!integrity.ConsistencyPointAt.Equal(backupSet.ConsistencyPointAt) {
		return backupGenerationSelection{}, fmt.Errorf("%w: integrity manifest does not match backup metadata", ErrInvalidBackup)
	}
	proofs := make(map[string]ArtifactProof, len(integrity.Artifacts))
	for _, proof := range integrity.Artifacts {
		if _, duplicate := proofs[proof.LogicalRef]; duplicate {
			return backupGenerationSelection{}, fmt.Errorf("%w: duplicate artifact proof", ErrInvalidBackup)
		}
		proofs[proof.LogicalRef] = proof
	}
	if _, err := restore.resolveGraphProjectionRestoreArtifacts(ctx, generation, proofs); err != nil {
		return backupGenerationSelection{}, err
	}
	return backupGenerationSelection{
		restore: restore, integrity: integrity, generation: generation, proofs: proofs,
	}, nil
}

// maxObjectManifestBytes bounds the object-store manifest. Restore reads no
// larger manifest, so capture refuses to write one.
const maxObjectManifestBytes = 1 << 30

func requireObjectManifestSize(size int64) error {
	if size > maxObjectManifestBytes {
		return fmt.Errorf("%w: object manifest is %d bytes; restore reads at most %d", ErrInvalidBackup, size, int64(maxObjectManifestBytes))
	}
	return nil
}

// readObjectManifest reads, decodes and validates the object-store manifest
// without reading any object.
func (service *RestoreService) readObjectManifest(ctx context.Context, integrity BackupIntegrityManifest, generation *recoveryGeneration, objectManifestProof ArtifactProof) (ObjectStoreBackupManifest, error) {
	objectBody, err := service.readJSONArtifact(ctx, streamProof(objectManifestProof), maxObjectManifestBytes)
	if err != nil {
		return ObjectStoreBackupManifest{}, err
	}
	var objectManifest ObjectStoreBackupManifest
	if err := strictDecodeJSON(objectBody, &objectManifest); err != nil {
		return ObjectStoreBackupManifest{}, fmt.Errorf("%w: decode object manifest: %v", ErrInvalidBackup, err)
	}
	if err := service.validateObjectManifest(integrity, generation, objectManifest); err != nil {
		return ObjectStoreBackupManifest{}, err
	}
	return objectManifest, nil
}

// readObjectClosure is the single authenticated traversal of private object
// manifests used by restore, durability admission and portable distribution.
func (service *RestoreService) readObjectClosure(ctx context.Context, integrity BackupIntegrityManifest, generation *recoveryGeneration, objectManifestProof ArtifactProof) (ObjectStoreBackupManifest, map[string]BackupArtifactStreamProof, error) {
	objectManifest, err := service.readObjectManifest(ctx, integrity, generation, objectManifestProof)
	if err != nil {
		return ObjectStoreBackupManifest{}, nil, err
	}
	objectProofs := make(map[string]BackupArtifactStreamProof, len(objectManifest.Objects))
	// Object envelopes are not top-level integrity artifacts, so restore needs
	// their exact envelope digests. V2 object entries deliberately omit that
	// field; resolve it through the storage proof resolver capability.
	resolver, ok := service.storage.(ObjectProofResolver)
	if len(objectManifest.Objects) != 0 && !ok {
		return ObjectStoreBackupManifest{}, nil, fmt.Errorf("%w: object proof resolver is required", ErrInvalidBackup)
	}
	for _, object := range objectManifest.Objects {
		proof, err := resolver.ResolveObjectProof(ctx, object)
		if err != nil {
			return ObjectStoreBackupManifest{}, nil, err
		}
		if proof.LogicalRef != object.ArtifactRef ||
			proof.PlaintextBytes != object.PlaintextBytes ||
			proof.PlaintextSHA256 != object.PlaintextSHA256 ||
			proof.ContentType != object.ContentType {
			return ObjectStoreBackupManifest{}, nil, fmt.Errorf("%w: resolved object proof mismatch", ErrInvalidBackup)
		}
		if err := service.storage.ReadArtifactStream(ctx, proof, io.Discard); err != nil {
			return ObjectStoreBackupManifest{}, nil, fmt.Errorf("preflight object %s: %w", object.ArtifactRef, err)
		}
		objectProofs[object.ArtifactRef] = proof
	}

	return objectManifest, objectProofs, nil
}
