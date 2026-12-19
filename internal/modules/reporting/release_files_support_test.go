package reporting_test

import (
	"context"
	"database/sql"
	"testing"
)

// storedReleaseFileSQL reads one stored release file's bytes from its chunks,
// taking the release and the bundle path.
const storedReleaseFileSQL = `SELECT COALESCE(string_agg(content,''::bytea ORDER BY chunk_ordinal),''::bytea) FROM reporting_render_bundle_file_chunks WHERE release_id=$1 AND bundle_path=$2`

// rewriteStoredReleaseFile replaces one stored release file's chunks with
// content, as a substitution in storage would.
func rewriteStoredReleaseFile(ctx context.Context, t *testing.T, tx *sql.Tx, release any, path string, content []byte) {
	t.Helper()
	if _, err := tx.ExecContext(ctx, `DELETE FROM reporting_render_bundle_file_chunks WHERE release_id=$1 AND bundle_path=$2`, release, path); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO reporting_render_bundle_file_chunks (release_id,bundle_path,chunk_ordinal,content)
SELECT $1::uuid,$2::text,part/65536,substring($3::bytea FROM (part+1)::integer FOR 65536) FROM generate_series(0::bigint,octet_length($3::bytea)-1,65536) AS part`, release, path, content); err != nil {
		t.Fatal(err)
	}
}
