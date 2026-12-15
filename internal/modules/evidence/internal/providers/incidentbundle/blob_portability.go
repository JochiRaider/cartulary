package incidentbundle

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/evidence/blobref"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
)

type blobPortability struct {
	store   objectstore.TypedStore
	staging stagedobjects.ResourceAllocator
}

var ErrBlobMetadata = errors.New("finalized blob metadata does not describe exported bytes")

// ErrUnreferencedBlob reports a bundle blob member that no available or
// quarantined object blob row names (Core 01 REQ-01-428).
var ErrUnreferencedBlob = errors.New("bundle blob member is named by no object blob row")

func NewBlobPortability(store objectstore.TypedStore, staging stagedobjects.ResourceAllocator) *blobPortability {
	return &blobPortability{store: store, staging: staging}
}

// blobFile is one distinct blob an export copies.
type blobFile struct {
	storageKey, sha string
	size            int64
}

// ExportBlobFiles reads the incident's finalized blobs in the caller's
// snapshot and returns their copy. The copy runs without the snapshot: an
// absent object is missing_required_blob, any other store failure is the
// store's, and bytes that differ from the digest or size the snapshot read
// fail as they did inside it.
func (portability *blobPortability) ExportBlobFiles(
	ctx context.Context,
	queryer incidentportability.Queryer,
	incidentID uuid.UUID,
) (func(context.Context, incidentportability.MemberWriter) error, error) {
	rows, err := queryer.Query(ctx, `
SELECT storage_key, observed_sha256_hex, byte_size, observed_size, expected_sha256_hex
  FROM object_blobs
 WHERE incident_id = $1
   AND upload_state IN ('available', 'quarantined')
 ORDER BY observed_sha256_hex
`, incidentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var files []blobFile
	for rows.Next() {
		var storageKey string
		var observedDigest, expectedDigest *string
		var size int64
		var observedSize *int64
		if err := rows.Scan(&storageKey, &observedDigest, &size, &observedSize, &expectedDigest); err != nil {
			return nil, err
		}
		if observedDigest == nil || len(*observedDigest) != 64 || strings.ToLower(*observedDigest) != *observedDigest ||
			size < 0 || observedSize == nil || *observedSize != size ||
			(expectedDigest != nil && *expectedDigest != *observedDigest) {
			return nil, ErrBlobMetadata
		}
		sha := *observedDigest
		if _, err := hex.DecodeString(sha); err != nil {
			return nil, ErrBlobMetadata
		}
		if last := len(files) - 1; last >= 0 && files[last].sha == sha {
			if size != files[last].size {
				return nil, ErrBlobMetadata
			}
			continue
		}
		files = append(files, blobFile{storageKey: storageKey, sha: sha, size: size})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return func(ctx context.Context, members incidentportability.MemberWriter) error {
		for _, file := range files {
			if err := portability.copyBlob(ctx, members, file); err != nil {
				return err
			}
		}
		return nil
	}, nil
}

func (portability *blobPortability) copyBlob(ctx context.Context, members incidentportability.MemberWriter, file blobFile) error {
	reader, _, err := portability.store.Get(ctx, objectstore.GetObjectRequest{
		Key:     file.storageKey,
		Purpose: objectstore.PurposeMigrationCopy,
	})
	if objectstore.IsObjectNotFound(err) {
		return &incidentportability.VerificationFailure{ReasonCode: "missing_required_blob"}
	}
	if err != nil {
		return fmt.Errorf("read blob %s: %w", file.sha, err)
	}
	member, writeErr := members.WriteMember(ctx, "blobs/sha256/"+file.sha, reader)
	closeErr := reader.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if member.SHA256 != file.sha {
		return &incidentportability.VerificationFailure{ReasonCode: "blob_hash_mismatch"}
	}
	if member.ByteSize != file.size {
		return ErrBlobMetadata
	}
	return nil
}

func (portability *blobPortability) RewriteAndStageObjectBlobs(
	ctx context.Context,
	members incidentportability.MemberReader,
	destination incidentportability.MemberWriter,
	incidentID uuid.UUID,
	operationID string,
) (prepared *stagedobjects.PreparedResources, failure error) {
	scope, err := stagedobjects.NewScope(operationID, "evidence", portability.staging)
	if err != nil {
		return nil, err
	}
	defer func() {
		if prepared == nil {
			failure = errors.Join(failure, scope.Abandon(context.WithoutCancel(ctx)))
		}
	}()
	publications := []stagedobjects.Publication{}
	// Each digest a row names; after the walk, every blob member must be one.
	referenced := map[string]struct{}{}
	// Core 01 REQ-01-695: zero Blob rows stage no rewritten member.
	_, err = incidentportability.WriteStagedMemberFrom(ctx, destination, "data/object_blobs.ndjson", func(ctx context.Context, output io.Writer) error {
		return incidentportability.WalkPath(ctx, members, "data/object_blobs.ndjson", func(row map[string]any) error {
			objectBlobText, _ := row["object_blob_id"].(string)
			objectBlobID, err := uuid.Parse(objectBlobText)
			if err != nil {
				return &incidentportability.VerificationFailure{ReasonCode: "malformed_manifest"}
			}
			storageKey, err := blobref.ObjectBlobStorageKey(incidentID, objectBlobID, uuid.New())
			if err != nil {
				return &incidentportability.VerificationFailure{ReasonCode: "malformed_manifest"}
			}
			row["storage_key"] = storageKey
			state, _ := row["upload_state"].(string)
			if state == "available" || state == "quarantined" {
				sha, _ := row["observed_sha256_hex"].(string)
				referenced[sha] = struct{}{}
				bound, err := incidentportability.BindMembers(members, []string{"blobs/sha256/" + sha})
				if err != nil {
					return &incidentportability.VerificationFailure{ReasonCode: "missing_required_blob"}
				}
				member := bound.Members()[0]
				if member.SHA256 != sha {
					return &incidentportability.VerificationFailure{ReasonCode: "blob_hash_mismatch"}
				}
				reader, err := incidentportability.OpenVerifiedMember(ctx, bound, member)
				if err != nil {
					return err
				}
				resource := stagedobjects.ResourceBinding{Kind: "object_blob", ID: incidentID.String() + ":" + objectBlobID.String()}
				sealed, identity, writeErr := scope.AllocateResourceStream(ctx, operationID, resource, reader, member.ByteSize)
				if writeErr != nil {
					_ = reader.Close()
					return writeErr
				}
				if sealed.ByteSize != member.ByteSize || sealed.SHA256 != sha {
					_ = reader.Close()
					return &incidentportability.VerificationFailure{ReasonCode: "blob_hash_mismatch"}
				}
				row["storage_key"] = identity
				publications = append(publications, stagedobjects.Publication{StagingID: sealed.StagingID, ResourceKind: resource.Kind, ResourceID: resource.ID, ByteSize: sealed.ByteSize, SHA256: sealed.SHA256})
				var probe [1]byte
				n, readErr := reader.Read(probe[:])
				closeErr := reader.Close()
				if n != 0 || readErr != io.EOF {
					return &incidentportability.VerificationFailure{ReasonCode: "blob_hash_mismatch"}
				}
				if closeErr != nil {
					return closeErr
				}
			}
			return incidentportability.WriteNDJSONRecord(output, row)
		})
	})
	if err != nil {
		return nil, err
	}
	for _, member := range members.Members() {
		digest, isBlob := strings.CutPrefix(member.Path, "blobs/sha256/")
		if _, named := referenced[digest]; isBlob && !named {
			return nil, ErrUnreferencedBlob
		}
	}
	return scope.PrepareResources(publications)
}
