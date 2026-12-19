package reporting

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/chunkio"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// releaseFileQueryer reads from the pool or an internal snapshot.
type releaseFileQueryer interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// releaseFileChunks is the chunk source of one stored release file.
type releaseFileChunks struct {
	query   releaseFileQueryer
	release uuid.UUID
	path    string
}

func (c releaseFileChunks) Chunk(ctx context.Context, ordinal int64) ([]byte, bool, error) {
	row := c.query.QueryRow(ctx, `SELECT chunk_ordinal, content FROM reporting_render_bundle_file_chunks
 WHERE release_id=$1 AND bundle_path=$2 AND chunk_ordinal >= $3
 ORDER BY chunk_ordinal LIMIT 1`, c.release, c.path, ordinal)
	return chunkio.ScanChunk(row, ordinal)
}

// openReleaseFile streams one stored release file a chunk at a time. Read
// returns io.EOF only after the size and SHA-256 match the file's record, and
// chunkio.ErrIntegrity for any mismatch.
func openReleaseFile(ctx context.Context, query releaseFileQueryer, release uuid.UUID, file RenderBundleManifestFile) io.ReadCloser {
	return chunkio.Open(ctx, releaseFileChunks{query: query, release: release, path: file.Path}, file.SizeBytes, file.SHA256)
}

// readReleaseFile reads one whole stored release file. Only recovery replays
// and bounded redaction evidence read a file whole.
func readReleaseFile(ctx context.Context, query releaseFileQueryer, release uuid.UUID, file RenderBundleManifestFile) ([]byte, error) {
	reader := openReleaseFile(ctx, query, release, file)
	data, err := io.ReadAll(reader)
	return data, errors.Join(err, reader.Close())
}

// writeReleaseFileTx stores one release file's record and its chunks. The
// chunks go in with one COPY; the record's size and digest must describe the
// bytes exactly.
func writeReleaseFileTx(ctx context.Context, tx pgx.Tx, release uuid.UUID, file RenderBundleFile, now time.Time) error {
	if file.Path == "" || file.Role == "" || file.MediaType == "" || file.SHA256 == "" {
		return fmt.Errorf("reporting render bundle file is incomplete")
	}
	if _, err := tx.Exec(ctx, `
INSERT INTO reporting_render_bundle_files (release_id, bundle_path, role, media_type, file_sha256, size_bytes, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
`, release, file.Path, file.Role, file.MediaType, file.SHA256, file.SizeBytes, now); err != nil {
		return err
	}
	rows := chunkio.NewRows(bytes.NewReader(file.Bytes), release, file.Path)
	written, err := tx.CopyFrom(ctx, pgx.Identifier{"reporting_render_bundle_file_chunks"}, []string{"release_id", "bundle_path", "chunk_ordinal", "content"}, rows)
	if err != nil {
		return err
	}
	if written != rows.Chunks() || rows.Size() != file.SizeBytes || rows.SHA256() != file.SHA256 {
		return fmt.Errorf("reporting render bundle file %s does not match its record", file.Path)
	}
	return nil
}

// loadReleaseFilesTx reads every stored file of one release, in path order,
// for a recovery replay that compares the whole bundle.
func loadReleaseFilesTx(ctx context.Context, tx pgx.Tx, release uuid.UUID) ([]RenderBundleFile, error) {
	rows, err := tx.Query(ctx, `SELECT bundle_path,role,media_type,file_sha256,size_bytes FROM reporting_render_bundle_files WHERE release_id=$1 ORDER BY bundle_path`, release)
	if err != nil {
		return nil, err
	}
	var files []RenderBundleFile
	for rows.Next() {
		var f RenderBundleFile
		if err := rows.Scan(&f.Path, &f.Role, &f.MediaType, &f.SHA256, &f.SizeBytes); err != nil {
			rows.Close()
			return nil, err
		}
		files = append(files, f)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range files {
		if files[i].Bytes, err = readReleaseFile(ctx, tx, release, files[i].RenderBundleManifestFile); err != nil {
			return nil, err
		}
	}
	return files, nil
}
