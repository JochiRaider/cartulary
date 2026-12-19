package evidence

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/evidence/imageport"
	evidencepolicy "github.com/JochiRaider/cartulary/internal/modules/evidence/internal/policy"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// ExportImageReaderDependencies are the capabilities of the deck-export image
// reader (Core 01 REQ-01-465a). PreviewMax is the deployment's
// limits.previews.max_previewable_payload_bytes, the same ceiling preview-handle
// issuance applies.
type ExportImageReaderDependencies struct {
	Postgres    dbport.DB
	ObjectStore objectstore.TypedStore
	PreviewMax  int64
}

type exportImageReader struct {
	access     accessHandleRepository
	store      objectstore.TypedStore
	previewMax int64
}

// NewExportImageReader returns the Evidence image reader for deck exports. It
// reads only: no record, blob, custody event, revision, projection, handle or
// idempotency record changes (REQ-01-465a).
func NewExportImageReader(dependencies ExportImageReaderDependencies) (imageport.Reader, error) {
	switch {
	case isNilCapability(dependencies.Postgres):
		return nil, errors.New("compose Evidence image reader: Postgres is required")
	case isNilCapability(dependencies.ObjectStore):
		return nil, errors.New("compose Evidence image reader: object store is required")
	case dependencies.PreviewMax < 1:
		return nil, errors.New("compose Evidence image reader: preview ceiling must be positive")
	}
	return exportImageReader{
		access:     accessHandleRepository{db: dependencies.Postgres},
		store:      dependencies.ObjectStore,
		previewMax: dependencies.PreviewMax,
	}, nil
}

func unavailableImage(reasonCode string) error {
	return &imageport.Unavailable{ReasonCode: reasonCode}
}

// Read applies preview-handle issuance's checks in issuance's order, so a
// refusal carries the reason issuance would return, then requires
// image_inline and reads the whole file against its recorded digest.
func (reader exportImageReader) Read(ctx context.Context, incidentID, recordID uuid.UUID) (imageport.File, error) {
	access, err := reader.access.loadIncidentEvidence(ctx, incidentID, recordID)
	if errors.Is(err, ErrEvidenceNotFound) {
		return imageport.File{}, imageport.ErrNotFound
	}
	if err != nil {
		return imageport.File{}, fmt.Errorf("evidence image: load record: %w", err)
	}
	if reason := classifyEvidenceAccess(access, nil); reason != "" {
		return imageport.File{}, unavailableImage(reason)
	}
	if access.StorageKey == nil || access.ObjectBlobID == nil {
		return imageport.File{}, unavailableImage("evidence_inconsistent")
	}
	if err := evidencepolicy.ValidatePersistedObjectBlobStorageKey(*access.StorageKey, access.IncidentID, *access.ObjectBlobID); err != nil {
		return imageport.File{}, fmt.Errorf("evidence image: storage key: %w", err)
	}
	if _, err := reader.store.Head(ctx, objectstore.HeadObjectRequest{Key: *access.StorageKey, Purpose: objectstore.PurposeProductRead}); err != nil {
		return imageport.File{}, objectReadFailure(err)
	}
	if access.PreviewKind == nil {
		return imageport.File{}, unavailableImage("unsupported_preview")
	}
	if access.SizeBytes > reader.previewMax {
		return imageport.File{}, unavailableImage("preview_payload_too_large")
	}
	if *access.PreviewKind != "image_inline" {
		return imageport.File{}, unavailableImage("unsupported_preview")
	}
	if access.SHA256 == nil {
		return imageport.File{}, unavailableImage("blob_missing")
	}
	return reader.readWhole(ctx, *access.StorageKey, access.SizeBytes, *access.SHA256)
}

func (reader exportImageReader) readWhole(ctx context.Context, key string, size int64, recorded string) (imageport.File, error) {
	object, _, err := reader.store.Get(ctx, objectstore.GetObjectRequest{Key: key, Purpose: objectstore.PurposeProductRead})
	if err != nil {
		return imageport.File{}, objectReadFailure(err)
	}
	defer object.Close()
	stopClose := context.AfterFunc(ctx, func() { _ = object.Close() })
	defer stopClose()
	// One byte past the recorded size is enough to see a longer object.
	bytes, err := io.ReadAll(io.LimitReader(object, size+1))
	if err != nil {
		if ctx.Err() != nil {
			return imageport.File{}, ctx.Err()
		}
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return imageport.File{}, unavailableImage("blob_missing")
		}
		return imageport.File{}, objectReadFailure(err)
	}
	digest := sha256.Sum256(bytes)
	observed := hex.EncodeToString(digest[:])
	if int64(len(bytes)) != size || observed != recorded {
		return imageport.File{}, unavailableImage("blob_missing")
	}
	return imageport.File{Bytes: bytes, SizeBytes: size, SHA256: observed}, nil
}

// objectReadFailure keeps object-store dependency failures as errors the Job
// may retry, and reports any other failure to find or open the object as
// blob_missing, as handle redemption does.
func objectReadFailure(err error) error {
	if objectStoreDependencyAPIError(err) != nil {
		return fmt.Errorf("evidence image: object store: %w", err)
	}
	return unavailableImage("blob_missing")
}
