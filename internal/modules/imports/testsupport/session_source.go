package testsupport

import (
	"context"
	"database/sql"
)

// SessionSourceWriter is a privileged test connection or transaction. The
// runtime role may not rewrite a session source.
type SessionSourceWriter interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// ReplaceSessionSource rewrites the session source behind a unit's stream
// reference: its 64 KiB chunks, size and recorded digest. A digest that does
// not match content models a corrupted source.
func ReplaceSessionSource(ctx context.Context, db SessionSourceWriter, ref string, content []byte, digest string) error {
	if _, err := db.ExecContext(ctx, `DELETE FROM import_session_source_chunks chunks USING import_source_streams streams
WHERE streams.source_stream_ref=$1 AND chunks.import_session_id=streams.import_session_id`, ref); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `UPDATE import_session_sources sources SET source_byte_size=$2,source_content_sha256=$3
FROM import_source_streams streams WHERE streams.source_stream_ref=$1 AND sources.import_session_id=streams.import_session_id`, ref, len(content), digest); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `INSERT INTO import_session_source_chunks (import_session_id,chunk_ordinal,source_bytes)
SELECT streams.import_session_id,part.byte_offset/65536,substring($2::bytea FROM (part.byte_offset+1)::integer FOR 65536)
FROM import_source_streams streams
CROSS JOIN LATERAL generate_series(0::bigint,octet_length($2::bytea)-1,65536::bigint) AS part(byte_offset)
WHERE streams.source_stream_ref=$1`, ref, content)
	return err
}
