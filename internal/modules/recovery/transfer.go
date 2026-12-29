package recovery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

const TransferManifestSchemaID = "cartulary.recovery_transfer_manifest.v1"
const TransferManifestName = "transfer-manifest.sealed"
const TransferManifestMaximumBytes = 16 << 20

var ErrInvalidTransfer = errors.New("recovery: invalid transfer bundle")
var ErrTransferReleaseMismatch = errors.New("recovery: transfer requires matching release")

// TransferSource is an external read capability. Authentication and capture must
// never require staging plaintext or writing inside the supplied transfer media.
// ListArtifacts returns every member and rejects media holding more than
// maximum members.
type TransferSource interface {
	ReadArtifact(context.Context, string, int64) ([]byte, error)
	OpenStoredArtifact(context.Context, string) (io.ReadCloser, int64, error)
	ListArtifacts(ctx context.Context, maximum int) ([]string, error)
}

// TransferStorage is a readable transfer: the stored-artifact capability that
// the encryption layer reads through, and the complete member inventory.
type TransferStorage interface {
	StoredStreamingBackupStorage
	ListArtifacts(ctx context.Context, maximum int) ([]string, error)
}

// TransferStageOwner reports whether the export operation whose ID names an
// export stage is an earlier export recorded in this deployment's journal.
// Export removes only such a stage (Core 01 REQ-01-678, tracker RB-019).
type TransferStageOwner func(ctx context.Context, operationID uuid.UUID) (bool, error)

// TransferDirectory is a private, confined publication capability. Until Publish
// succeeds Close discards its unpublished files. It never replaces a destination.
type TransferDirectory interface {
	TransferStorage
	Publish(context.Context) error
	Close() error
}

type TransferArtifact struct {
	Reference string `json:"reference"`
	SizeBytes int64  `json:"size_bytes"`
	SHA256    string `json:"sha256"`
}

type TransferManifest struct {
	SchemaID                string             `json:"schema_id"`
	ApplicationCryptoFormat string             `json:"application_crypto_format"`
	ReleaseSHA256           string             `json:"release_sha256"`
	Generation              TransferGeneration `json:"generation"`
	Selection               TransferSelection  `json:"selection"`
	Artifacts               []TransferArtifact `json:"artifacts"`
	ExportedAt              time.Time          `json:"exported_at"`
}

// ExportTransfer copies the stored envelopes of a verified backup, byte for
// byte, into destination and validates the copy. Each source envelope is read
// once here, and must still be the envelope the verification pass read. The
// transfer manifest is built and bounded before the first byte is copied. The
// caller holds source retention exclusion.
func (catalog *BackupCatalog) ExportTransfer(ctx context.Context, verified *VerifiedBackup, release string, now time.Time, destination TransferDirectory) error {
	if catalog == nil || verified == nil || verified.service == nil {
		return ErrInvalidTransfer
	}
	// The envelopes come from the storage the backup was verified on.
	encrypted, ok := verified.service.storage.(encryptedBackupStorage)
	if !ok || !validSHA256Hex(release) || destination == nil {
		return ErrInvalidTransfer
	}
	manifest, body, err := transferManifestFor(verified, release, now)
	if err != nil {
		return err
	}
	for _, artifact := range manifest.Artifacts {
		if err := ctx.Err(); err != nil {
			return err
		}
		reader, size, err := encrypted.backend.OpenStoredArtifact(ctx, artifact.Reference)
		if err != nil {
			return err
		}
		copyErr := error(ErrInvalidTransfer)
		if size == artifact.SizeBytes {
			var proof BackupArtifactProof
			proof, copyErr = destination.WriteStoredArtifact(ctx, artifact.Reference, "application/octet-stream", func(w io.Writer) error {
				return copyTransferArtifact(ctx, w, reader, size, artifact.SHA256)
			})
			if copyErr == nil && (proof.SizeBytes != size || proof.SHA256 != artifact.SHA256) {
				copyErr = ErrInvalidTransfer
			}
		}
		if err := errors.Join(copyErr, reader.Close()); err != nil {
			return err
		}
	}
	sealed, err := encrypted.key.key.Seal(TransferManifestSchemaID, []string{ApplicationCryptoFormatID}, body, nil)
	if err != nil {
		return err
	}
	if _, err := destination.WriteArtifact(ctx, TransferManifestName, sealed, "application/octet-stream"); err != nil {
		return err
	}
	_, _, err = catalog.validateTransfer(ctx, destination, encrypted.key, release)
	return err
}

// transferManifestFor builds the transfer manifest of a verified backup and
// its canonical body, and refuses one over TransferManifestMaximumBytes. It
// reads nothing: every envelope's size and digest is in the verified value.
func transferManifestFor(verified *VerifiedBackup, release string, now time.Time) (TransferManifest, []byte, error) {
	envelopes, err := verified.envelopes()
	if err != nil {
		return TransferManifest{}, nil, err
	}
	manifest := TransferManifest{
		SchemaID: TransferManifestSchemaID, ApplicationCryptoFormat: ApplicationCryptoFormatID, ReleaseSHA256: release,
		Generation: transferGeneration(verified.GenerationIdentity()), Selection: transferSelection(verified.backupSet),
		ExportedAt: now.UTC(), Artifacts: make([]TransferArtifact, 0, len(envelopes)),
	}
	for ref, proof := range envelopes {
		manifest.Artifacts = append(manifest.Artifacts, TransferArtifact{Reference: ref, SizeBytes: proof.EnvelopeBytes, SHA256: proof.EnvelopeSHA256})
	}
	sort.Slice(manifest.Artifacts, func(i, j int) bool {
		return manifest.Artifacts[i].Reference < manifest.Artifacts[j].Reference
	})
	body, err := canonicaljson.Marshal(manifest)
	if err != nil {
		return TransferManifest{}, nil, ErrInvalidTransfer
	}
	if len(body) > TransferManifestMaximumBytes {
		return TransferManifest{}, nil, fmt.Errorf("%w: transfer manifest needs more than %d bytes", ErrInvalidTransfer, TransferManifestMaximumBytes)
	}
	return manifest, body, nil
}

// ValidateTransfer authenticates the transfer manifest and exact membership,
// then reads the backup it carries once, in full. No source database or object
// service is used by this path.
func (catalog *BackupCatalog) ValidateTransfer(ctx context.Context, storage TransferStorage, key RecoveryEncryptionKey, release string) (TransferManifest, error) {
	manifest, _, err := catalog.validateTransfer(ctx, storage, key, release)
	return manifest, err
}

// validateTransfer also returns the backup as that one pass read it. Every
// member is an envelope of the backup, so the pass reads each member once, and
// the envelope it read must be the one the transfer manifest records.
func (catalog *BackupCatalog) validateTransfer(ctx context.Context, storage TransferStorage, key RecoveryEncryptionKey, release string) (TransferManifest, *VerifiedBackup, error) {
	manifest, _, err := readTransferManifest(ctx, storage, key, release)
	if err != nil {
		return TransferManifest{}, nil, err
	}
	encrypted, err := NewEncryptedBackupStorage(storage, key)
	if err != nil {
		return TransferManifest{}, nil, err
	}
	verified, err := verifyBackup(ctx, encrypted, catalog.stateCatalog, catalog.extensionBackups, catalog.release, manifest.Selection.BackupSet())
	if err != nil {
		if ctx.Err() != nil {
			return TransferManifest{}, nil, err
		}
		// A member that does not authenticate, or a backup that does not
		// verify, makes the transfer invalid. The cause keeps its own identity.
		return TransferManifest{}, nil, fmt.Errorf("%w: %w", ErrInvalidTransfer, err)
	}
	if transferGeneration(verified.GenerationIdentity()) != manifest.Generation {
		return TransferManifest{}, nil, ErrInvalidTransfer
	}
	envelopes, err := verified.envelopes()
	if err != nil {
		return TransferManifest{}, nil, err
	}
	if len(envelopes) != len(manifest.Artifacts) {
		return TransferManifest{}, nil, ErrInvalidTransfer
	}
	for _, artifact := range manifest.Artifacts {
		proof, member := envelopes[artifact.Reference]
		if !member || proof.EnvelopeSHA256 != artifact.SHA256 || proof.EnvelopeBytes != artifact.SizeBytes {
			return TransferManifest{}, nil, ErrInvalidTransfer
		}
	}
	return manifest, verified, nil
}

func copyTransferArtifact(ctx context.Context, destination io.Writer, source io.Reader, size int64, digest string) error {
	// The current chunked envelope bound is shared with encrypted artifact reads.
	maximum, err := maximumBackupArtifactEnvelopeBytes(int64(BackupArtifactChunkPlaintextBytes) * int64(backupArtifactMaximumChunks))
	if err != nil || size <= 0 || uint64(size) > maximum {
		return ErrInvalidTransfer
	}
	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(destination, hash), &transferContextReader{ctx: ctx, reader: io.LimitReader(source, size+1)})
	if err != nil {
		return err
	}
	if written != size || hex.EncodeToString(hash.Sum(nil)) != digest {
		return ErrInvalidTransfer
	}
	return nil
}

type transferContextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r *transferContextReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(b)
}

type TransferGeneration struct {
	RecoveryStateCatalogSHA256       string `json:"recovery_state_catalog_sha256"`
	CodecRegistrySHA256              string `json:"codec_registry_sha256"`
	GraphSourceRegistrySHA256        string `json:"graph_source_registry_sha256"`
	GraphImplementationBindingSHA256 string `json:"graph_implementation_binding_sha256"`
	GraphAlgorithmID                 string `json:"graph_algorithm_id"`
}

func transferGeneration(g RecoveryGenerationIdentity) TransferGeneration {
	return TransferGeneration(g)
}

type TransferSelection struct {
	BackupSetID        uuid.UUID        `json:"backup_set_id"`
	ConsistencyPointAt time.Time        `json:"consistency_point_at"`
	CreatedAt          time.Time        `json:"created_at"`
	RetainedUntil      time.Time        `json:"retained_until"`
	Postgres           TransferArtifact `json:"postgres"`
	Objects            TransferArtifact `json:"objects"`
	Integrity          TransferArtifact `json:"integrity"`
}

func transferSelection(b BackupSet) TransferSelection {
	return TransferSelection{
		BackupSetID: b.BackupSetID, ConsistencyPointAt: b.ConsistencyPointAt, CreatedAt: b.CreatedAt, RetainedUntil: b.RetainedUntil,
		Postgres: TransferArtifact{b.PostgresArtifactKey, b.PostgresArtifactSizeBytes, b.PostgresArtifactSHA256}, Objects: TransferArtifact{b.ObjectStoreArtifactKey, b.ObjectStoreArtifactSizeBytes, b.ObjectStoreArtifactSHA256}, Integrity: TransferArtifact{b.IntegrityManifestKey, b.IntegrityManifestSizeBytes, b.IntegrityManifestSHA256},
	}
}
func (s TransferSelection) BackupSet() BackupSet {
	return BackupSet{
		BackupSetID: s.BackupSetID, ConsistencyPointAt: s.ConsistencyPointAt, CreatedAt: s.CreatedAt, RetainedUntil: s.RetainedUntil,
		PostgresArtifactKey: s.Postgres.Reference, PostgresArtifactSizeBytes: s.Postgres.SizeBytes, PostgresArtifactSHA256: s.Postgres.SHA256,
		ObjectStoreArtifactKey: s.Objects.Reference, ObjectStoreArtifactSizeBytes: s.Objects.SizeBytes, ObjectStoreArtifactSHA256: s.Objects.SHA256,
		IntegrityManifestKey: s.Integrity.Reference, IntegrityManifestSizeBytes: s.Integrity.SizeBytes, IntegrityManifestSHA256: s.Integrity.SHA256,
		VerificationState: VerificationUnverified,
	}
}

// readTransferManifest opens and validates the sealed transfer manifest and
// requires that the transfer holds exactly the members it lists. It reads no
// member. The sealed bytes are returned for a caller that copies them.
func readTransferManifest(ctx context.Context, storage TransferSource, key RecoveryEncryptionKey, release string) (TransferManifest, []byte, error) {
	sealed, err := storage.ReadArtifact(ctx, TransferManifestName, TransferManifestMaximumBytes+65536)
	if err != nil {
		return TransferManifest{}, nil, err
	}
	body, err := key.key.Open(TransferManifestSchemaID, []string{ApplicationCryptoFormatID}, sealed, nil)
	if err != nil || len(body) > TransferManifestMaximumBytes {
		return TransferManifest{}, nil, ErrInvalidTransfer
	}
	var manifest TransferManifest
	if err := strictDecodeJSON(body, &manifest); err != nil {
		return TransferManifest{}, nil, ErrInvalidTransfer
	}
	canonical, err := canonicaljson.Marshal(manifest)
	if err != nil || !bytes.Equal(body, canonical) || manifest.SchemaID != TransferManifestSchemaID || manifest.ApplicationCryptoFormat != ApplicationCryptoFormatID || len(manifest.Artifacts) == 0 || manifest.ExportedAt.IsZero() || manifest.Selection.ConsistencyPointAt.After(manifest.ExportedAt) {
		return TransferManifest{}, nil, ErrInvalidTransfer
	}
	if manifest.Selection.BackupSetID == uuid.Nil || manifest.Selection.CreatedAt.IsZero() || manifest.Selection.CreatedAt.After(manifest.ExportedAt) || !manifest.Selection.RetainedUntil.After(manifest.Selection.ConsistencyPointAt) {
		return TransferManifest{}, nil, ErrInvalidTransfer
	}
	if !validSHA256Hex(release) || manifest.ReleaseSHA256 != release {
		return TransferManifest{}, nil, ErrTransferReleaseMismatch
	}
	expected := map[string]bool{TransferManifestName: true}
	previous := ""
	for _, artifact := range manifest.Artifacts {
		if _, err := validateBackupLogicalRef(artifact.Reference); err != nil || artifact.Reference <= previous || expected[artifact.Reference] || !validSHA256Hex(artifact.SHA256) || artifact.SizeBytes <= 0 {
			return TransferManifest{}, nil, ErrInvalidTransfer
		}
		previous = artifact.Reference
		expected[artifact.Reference] = true
	}
	names, err := storage.ListArtifacts(ctx, len(expected))
	if err != nil {
		return TransferManifest{}, nil, err
	}
	if len(names) != len(expected) {
		return TransferManifest{}, nil, ErrInvalidTransfer
	}
	for _, name := range names {
		if !expected[name] {
			return TransferManifest{}, nil, ErrInvalidTransfer
		}
	}
	return manifest, sealed, nil
}
