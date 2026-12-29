package recovery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"

	contractrecovery "github.com/JochiRaider/cartulary/internal/gen/contractrecovery"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

const (
	PostgresSnapshotArtifactV3SchemaID  = "cartulary.postgres_snapshot_artifact.v3"
	postgresSnapshotUnitV1SchemaID      = "cartulary.postgres_snapshot_unit.v1"
	ObjectStoreBackupManifestV2SchemaID = "cartulary.object_store_backup_manifest.v2"
	ObjectStoreBackupSummaryV2SchemaID  = "cartulary.object_store_backup_summary.v2"
	BackupIntegrityManifestV5SchemaID   = "cartulary.backup_integrity_manifest.v5"
	snapshotTransactionIsolation        = "repeatable_read_read_only"
	codecRegistryDomain                 = "CARTULARY-RECOVERY-CODEC-REGISTRY-V1\n"
	postgresSnapshotDigestDomain        = "CARTULARY-POSTGRES-SNAPSHOT-ARTIFACT-V3\n"
	objectManifestDigestDomain          = "CARTULARY-OBJECT-STORE-BACKUP-MANIFEST-V2\n"
	integrityManifestDigestDomain       = "CARTULARY-BACKUP-INTEGRITY-MANIFEST-V5\n"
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
	// MigrationPosition reports the migration position of the database as
	// this snapshot sees it. The Database Migrations owner reads it.
	MigrationPosition(context.Context) (MigrationPosition, error)
}

type SnapshotRows interface {
	Next() bool
	Scan(...any) error
	Err() error
	Close()
}

// SnapshotRepository owns the concrete transaction and guarantees that every
// table, source-owner inventory, database-held object and installation control
// record observes the same database snapshot. It runs snapshot inside that
// transaction, commits it, and then runs stored, which therefore holds no
// snapshot. Whatever keeps the listed object bytes in place is held from
// before the transaction begins until stored returns. Control admission
// precedes artifact publication.
type SnapshotRepository interface {
	WithinCapture(
		ctx context.Context,
		snapshot func(Snapshot, TargetControl) error,
		stored func() error,
	) error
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
	MigrationLineageID         string          `json:"migration_lineage_id"`
	MigrationVersion           int64           `json:"migration_version"`
	RecoveryStateCatalogSHA256 string          `json:"recovery_state_catalog_sha256"`
	CodecRegistrySHA256        string          `json:"codec_registry_sha256"`
	PostgresSnapshotRef        string          `json:"postgres_snapshot_ref"`
	ObjectStoreManifestRef     string          `json:"object_store_manifest_ref"`
	Artifacts                  []ArtifactProof `json:"artifacts"`
	ManifestSHA256             string          `json:"manifest_sha256"`
}

// MigrationPosition is the migration position of the database the backup was
// captured from.
func (manifest BackupIntegrityManifest) MigrationPosition() MigrationPosition {
	return MigrationPosition{LineageID: manifest.MigrationLineageID, Version: manifest.MigrationVersion}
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

// encodeUnitRowLine returns the row line of a snapshot unit for one table row,
// with its LF. It follows the member-order, string and whitespace rules of
// extension_registry_canonical_json_v1 and keeps each number exactly as
// PostgreSQL wrote it (Core 01 REQ-01-648).
func encodeUnitRowLine(raw json.RawMessage) ([]byte, error) {
	decoded, err := canonicaljson.DecodeStrict(raw)
	if err != nil {
		return nil, err
	}
	row, ok := decoded.(map[string]any)
	if !ok || len(row) == 0 {
		return nil, fmt.Errorf("row object is empty")
	}
	return canonicaljson.EncodeExtensionExactNumbers(map[string]any{
		"schema_id": postgresSnapshotUnitV1SchemaID, "record_kind": "row", "row": row,
	})
}

// writeCanonicalJSONLine writes a header or trailer line of a snapshot unit in
// extension_registry_canonical_json_v1, whose final LF ends the line.
func writeCanonicalJSONLine(writer io.Writer, value any) error {
	body, err := canonicaljson.MarshalExtension(value)
	if err != nil {
		return err
	}
	_, err = writer.Write(body)
	return err
}

// The preimage of a self digest is the domain followed by the document's
// extension_registry_canonical_json_v1 bytes, final LF included, with the
// digest member empty (Core 01 REQ-01-648).
func assignSelfDigest(domain string, destination *string, value any) error {
	*destination = ""
	body, err := canonicaljson.MarshalExtension(value)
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
	body, err := canonicaljson.MarshalExtension(value)
	if err != nil {
		return fmt.Errorf("%w: encode digest preimage: %v", ErrInvalidBackup, err)
	}
	sum := sha256.Sum256(append([]byte(domain), body...))
	if hex.EncodeToString(sum[:]) != actual {
		return fmt.Errorf("%w: self digest mismatch", ErrInvalidBackup)
	}
	return nil
}

// decodeBackupDocument decodes a document stored in a backup set. Its bytes
// must be exactly extension_registry_canonical_json_v1, final LF included.
func decodeBackupDocument(body []byte, destination any) error {
	if _, err := canonicaljson.DecodeExtension(body); err != nil {
		return fmt.Errorf("document is not canonical: %w", err)
	}
	return strictDecodeJSON(body, destination)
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

// maxObjectManifestBytes bounds the object-store manifest. Restore reads no
// larger manifest, so capture refuses to write one.
const maxObjectManifestBytes = 1 << 30

func requireObjectManifestSize(size int64) error {
	if size > maxObjectManifestBytes {
		return fmt.Errorf("%w: object manifest is %d bytes; restore reads at most %d", ErrInvalidBackup, size, int64(maxObjectManifestBytes))
	}
	return nil
}
