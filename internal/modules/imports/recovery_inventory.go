package imports

import (
	"context"
	"fmt"
	"io"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/chunkio"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

// RecoveryObjectInventory lists each session source once. Like the committed
// source inventory it retains metadata only and streams bounded chunks from
// the caller-owned Recovery snapshot on demand.
func RecoveryObjectInventory() recovery.ObjectInventoryProvider {
	return recovery.NewObjectInventoryProvider(
		"module.imports",
		"imports.source_streams",
		"imports.snapshot_source_stream_inventory.v1",
		func(ctx context.Context, snapshot recovery.Snapshot) ([]recovery.ObjectMember, error) {
			rows, err := snapshot.QueryRows(ctx, sqlshape.Literal(`
SELECT sources.import_session_id::text, sessions.source_media_type, sources.source_byte_size,
       sources.source_content_sha256
  FROM import_session_sources sources
  JOIN import_sessions sessions
    ON sessions.import_session_id = sources.import_session_id
 ORDER BY sources.import_session_id ASC
`))
			if err != nil {
				return nil, fmt.Errorf("inventory Import session sources: %w", err)
			}
			defer rows.Close()
			members := []recovery.ObjectMember{}
			for rows.Next() {
				var logicalID, contentType, digest string
				var size int64
				if err := rows.Scan(&logicalID, &contentType, &size, &digest); err != nil {
					return nil, fmt.Errorf("scan Import session source: %w", err)
				}
				members = append(members, recovery.ObjectMember{
					LogicalObjectID: logicalID,
					StorageKey:      "database-inline/import_session_sources/" + logicalID,
					ContentType:     contentType,
					PlaintextBytes:  size,
					PlaintextSHA256: digest,
					OpenInSnapshot: func(readCtx context.Context, snapshot recovery.Snapshot) (io.ReadCloser, error) {
						reader := newSourceReader(readCtx, nil, ImportSourceCapability{SourceStreamRef: logicalID, SourceContentSHA256: digest, SourceByteSize: size}, false)
						reader.readChunk = func(offset, length int64) ([]byte, error) {
							return snapshotChunk(readCtx, snapshot, sqlshape.Literal(sessionSourceChunkQuery), logicalID, offset, length)
						}
						return reader, nil
					},
				})
			}
			if err := rows.Err(); err != nil {
				return nil, fmt.Errorf("iterate Import session sources: %w", err)
			}
			return members, nil
		},
	)
}

// snapshotChunk reads one chunk through a Recovery snapshot and requires
// exactly one row.
func snapshotChunk(ctx context.Context, snapshot recovery.Snapshot, query sqlshape.Fragment, key string, offset int64, length int64) ([]byte, error) {
	chunks, err := snapshot.QueryRows(ctx, query, key, offset, length)
	if err != nil {
		return nil, err
	}
	defer chunks.Close()
	if !chunks.Next() {
		if err := chunks.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("source chunk unavailable")
	}
	var value []byte
	if err := chunks.Scan(&value); err != nil {
		return nil, err
	}
	if chunks.Next() {
		return nil, fmt.Errorf("source chunk is not unique")
	}
	return value, chunks.Err()
}

// CommittedSourceInventory retains metadata only. Each object streams
// bounded chunks from the same caller-owned Recovery snapshot on demand.
func CommittedSourceInventory() recovery.ObjectInventoryProvider {
	return recovery.NewObjectInventoryProvider("module.imports", "imports.committed_sources", "imports.snapshot_committed_source_inventory.v1",
		func(ctx context.Context, snapshot recovery.Snapshot) ([]recovery.ObjectMember, error) {
			rows, err := snapshot.QueryRows(ctx, sqlshape.Literal(`SELECT content_sha256,byte_size FROM import_committed_source_blobs ORDER BY content_sha256`))
			if err != nil {
				return nil, fmt.Errorf("inventory committed source blobs: %w", err)
			}
			defer rows.Close()
			members := []recovery.ObjectMember{}
			for rows.Next() {
				var digest string
				var size int64
				if err := rows.Scan(&digest, &size); err != nil {
					return nil, err
				}
				members = append(members, recovery.ObjectMember{LogicalObjectID: digest, StorageKey: "database-inline/import_committed_source_blobs/" + digest,
					ContentType: mediaTypeOctetStream, PlaintextBytes: size, PlaintextSHA256: digest,
					OpenInSnapshot: func(readCtx context.Context, snapshot recovery.Snapshot) (io.ReadCloser, error) {
						return chunkio.Open(readCtx, snapshotCommittedChunks{snapshot, digest}, size, digest), nil
					},
				})
			}
			return members, rows.Err()
		})
}

type snapshotCommittedChunks struct {
	snapshot recovery.Snapshot
	digest   string
}

func (c snapshotCommittedChunks) Chunk(ctx context.Context, ordinal int64) ([]byte, bool, error) {
	rows, err := c.snapshot.QueryRows(ctx, sqlshape.Literal(committedBlobChunkQuery), c.digest, ordinal)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, false, rows.Err()
	}
	data, found, err := chunkio.ScanChunk(rows, ordinal)
	if err == nil && rows.Next() {
		return nil, false, chunkio.ErrIntegrity
	}
	if err != nil {
		return nil, false, err
	}
	return data, found, rows.Err()
}
