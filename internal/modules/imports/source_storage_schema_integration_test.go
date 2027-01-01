package imports_test

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	platformpostgres "github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/jackc/pgx/v5/pgconn"
)

// TestImportSessionSourceStorage_Integration proves that the source of a session
// is stored once, in uncompressed chunks, for all its units.
func TestImportSessionSourceStorage_Integration(t *testing.T) {
	db := pgtest.Start(t).OpenIsolatedDatabaseT(t, "import-session-source", platformpostgres.PurposeMigration)
	ctx := t.Context()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	const actor = "10000000-0000-0000-0000-000000000001"
	const incident = "10000000-0000-0000-0000-000000000002"
	const session = "10000000-0000-0000-0000-000000000003"
	const unit = "10000000-0000-0000-0000-000000000004"
	const copiedUnit = "10000000-0000-0000-0000-000000000005"
	const ref = "impsrc_10000000000000000000000000000001"
	content := bytes.Repeat([]byte("current source\x00\r\n"), 32768)
	digest := fmt.Sprintf("%x", sha256.Sum256(content))
	exec(`INSERT INTO users (id,email,display_name,password_hash) VALUES ($1,'storage@example.test','Storage','unused')`, actor)
	exec(`INSERT INTO incidents (id,incident_key,incident_key_canonical,title,status,created_by_user_id,updated_by_user_id)
VALUES ($1,'STORAGE','storage','Storage','active',$2,$2)`, incident, actor)
	exec(`INSERT INTO import_sessions (import_session_id,incident_id,created_by_user_id,client_txn_id,assistant_profile,
source_file_kind,original_filename,source_content_sha256,source_media_type,source_byte_size,parser_profile_id,parser_version,session_status)
VALUES ($1,$2,$3,'storage','test','csv','storage.csv',$4,'text/csv',$5,'test','1','discovered')`, session, incident, actor, digest, len(content))
	for i, id := range []string{unit, copiedUnit} {
		exec(`INSERT INTO import_units (import_unit_id,import_session_id,unit_status,locator_kind,locator,discovery_sequence)
VALUES ($1,$2,'discovered','csv_file','file',$3)`, id, session, i+1)
	}
	// A unit's capability cannot exist before its session source.
	if _, err := db.ExecContext(ctx, `INSERT INTO import_source_streams (source_stream_ref,import_session_id,import_unit_id) VALUES ($1,$2,$3)`, ref, session, unit); err == nil {
		t.Fatal("source capability admitted without a session source")
	}
	// Source bytes are 64 KiB chunks of a session source, never a chunk alone.
	if _, err := db.ExecContext(ctx, `INSERT INTO import_session_source_chunks (import_session_id,chunk_ordinal,source_bytes) VALUES ($1,0,$2)`, session, content[:65536]); err == nil {
		t.Fatal("source chunk admitted without a session source")
	}
	exec(`INSERT INTO import_session_sources (import_session_id,source_content_sha256,source_byte_size) VALUES ($1,$2,$3)`, session, digest, len(content))
	if _, err := db.ExecContext(ctx, `INSERT INTO import_session_source_chunks (import_session_id,chunk_ordinal,source_bytes) VALUES ($1,0,$2)`, session, content[:65537]); err == nil {
		t.Fatal("oversized source chunk admitted")
	}
	for offset := 0; offset < len(content); offset += 65536 {
		exec(`INSERT INTO import_session_source_chunks (import_session_id,chunk_ordinal,source_bytes) VALUES ($1,$2,$3)`, session, offset/65536, content[offset:min(offset+65536, len(content))])
	}
	var compressed bool
	if err := db.QueryRowContext(ctx, `SELECT bool_or(pg_column_compression(source_bytes) IS NOT NULL) FROM import_session_source_chunks WHERE import_session_id=$1`, session).Scan(&compressed); err != nil || compressed {
		t.Fatalf("current source storage must be uncompressed: compressed=%v err=%v", compressed, err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE import_units SET source_rows_json='[]' WHERE import_unit_id=$1`, unit); err == nil {
		t.Fatal("partially present projection admitted")
	}
	var storage string
	if err := db.QueryRowContext(ctx, `SELECT attstorage FROM pg_attribute WHERE attrelid='public.import_session_source_chunks'::regclass AND attname='source_bytes'`).Scan(&storage); err != nil || storage != "e" {
		t.Fatalf("external storage policy: %q %v", storage, err)
	}
	// Every unit of a session, an operator region included, reads the one
	// stored source through its own capability.
	exec(`INSERT INTO import_source_streams (source_stream_ref,import_session_id,import_unit_id) VALUES ($1,$2,$3)`, ref, session, unit)
	exec(`INSERT INTO import_source_streams (source_stream_ref,import_session_id,import_unit_id) VALUES ('impsrc_10000000000000000000000000000002',$1,$2)`, session, copiedUnit)
	var sources int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM import_session_sources`).Scan(&sources); err != nil || sources != 1 {
		t.Fatalf("session source count: %d %v", sources, err)
	}
	rows, err := db.QueryContext(ctx, `SELECT (SELECT string_agg(chunks.source_bytes,''::bytea ORDER BY chunks.chunk_ordinal) FROM import_session_source_chunks chunks WHERE chunks.import_session_id=sources.import_session_id),
       sources.source_content_sha256,sources.source_byte_size,
       (SELECT bool_or(pg_column_compression(chunks.source_bytes) IS NOT NULL) FROM import_session_source_chunks chunks WHERE chunks.import_session_id=sources.import_session_id)
FROM import_source_streams streams JOIN import_session_sources sources ON sources.import_session_id=streams.import_session_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var got []byte
		var gotDigest string
		var size int
		if err := rows.Scan(&got, &gotDigest, &size, &compressed); err != nil {
			t.Fatal(err)
		}
		if compressed || size != len(content) || gotDigest != digest || !bytes.Equal(got, content) || fmt.Sprintf("%x", sha256.Sum256(got)) != digest {
			t.Fatal("source storage changed logical content or retained compression")
		}
		count++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("source capability count: %d", count)
	}
}

// TestCommittedSourceAssociationPrivileges_Integration proves that the server can
// only append to the record of which source row gave which record, that Recovery
// can restore it exactly, and that it ends with its source.
func TestCommittedSourceAssociationPrivileges_Integration(t *testing.T) {
	database := pgtest.Start(t).PrepareIsolatedDatabaseT(t, "import-source-associations")
	open := func(purpose platformpostgres.Purpose) *sql.DB {
		t.Helper()
		db, err := pgtest.OpenPurposeDatabase(t.Context(), database.DSN, purpose)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		return db
	}
	db := open(platformpostgres.PurposeMigration)
	// Synthetic rows exercise the stored association, not document acquisition
	// or an alternative Imports application path.
	for _, statement := range []string{
		`INSERT INTO public.users(id,email,display_name,password_hash) VALUES ('00000000-0000-4000-8000-000000000001','index@example.test','Index fixture','unused')`,
		`INSERT INTO public.incidents(id,incident_key,incident_key_canonical,title,status,created_by_user_id,updated_by_user_id)
VALUES ('00000000-0000-4000-8000-000000000002','INDEX','index','Index fixture','active','00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000001')`,
		`INSERT INTO public.records(record_id,incident_id,record_type,created_by_user_id,updated_by_user_id)
VALUES ('00000000-0000-4000-8000-000000000003','00000000-0000-4000-8000-000000000002','timeline_event','00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000001')`,
		`INSERT INTO public.import_committed_source_blobs(content_sha256,byte_size) VALUES(encode(sha256(''::bytea),'hex'),0)`,
		`INSERT INTO public.import_committed_sources(committed_source_id,incident_id,content_sha256,source_file_kind,source_media_type,original_filename,parser_profile_id,parser_version,locator_kind,locator,source_rect_a1,header_row_ref,data_start_row_ref,approved_mapping_json,mapping_fingerprint,target_kind,target_view_schema_id,extension_profile_id,origin_import_session_id,origin_import_unit_id,created_by_user_id,committed_at)
VALUES('00000000-0000-4000-8000-000000000004','00000000-0000-4000-8000-000000000002',encode(sha256(''::bytea),'hex'),'csv','text/csv','fixture.csv','fixture','1','csv_file','fixture','A1:A2',1,2,'{}',repeat('a',64),'view_schema','cartulary.view.timeline.v2','','00000000-0000-4000-8000-000000000005','00000000-0000-4000-8000-000000000006','00000000-0000-4000-8000-000000000001','2026-01-01T00:00:00Z')`,
		`INSERT INTO public.import_committed_source_records(incident_id,committed_source_id,source_row_ref,record_id)
VALUES('00000000-0000-4000-8000-000000000002','00000000-0000-4000-8000-000000000004',2,'00000000-0000-4000-8000-000000000003')`,
	} {
		if _, err := db.ExecContext(t.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}
	before := sourceAssociationState(t, db)
	runtime, recovery := open(platformpostgres.PurposeRuntime), open(platformpostgres.PurposeRecovery)
	for _, statement := range []string{
		`UPDATE public.import_committed_source_records SET source_row_ref=3`,
		`DELETE FROM public.import_committed_source_records`,
		`TRUNCATE public.import_committed_source_records`,
	} {
		_, err := runtime.ExecContext(t.Context(), statement)
		var denied *pgconn.PgError
		if !errors.As(err, &denied) || denied.Code != "42501" {
			t.Fatalf("append-only operation was not denied: %v", err)
		}
	}
	if before != sourceAssociationState(t, runtime) {
		t.Fatal("denied operations changed provenance")
	}
	// Recovery may restore exact rows even though runtime cannot delete them.
	tx, err := recovery.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(t.Context(), `DELETE FROM public.import_committed_source_records`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), `INSERT INTO public.import_committed_source_records VALUES('00000000-0000-4000-8000-000000000002','00000000-0000-4000-8000-000000000004',2,'00000000-0000-4000-8000-000000000003')`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if before != sourceAssociationState(t, recovery) {
		t.Fatal("Recovery changed exact association data")
	}
	if _, err := runtime.ExecContext(t.Context(), `INSERT INTO public.import_committed_source_records VALUES('00000000-0000-4000-8000-000000000002','00000000-0000-4000-8000-000000000004',3,'00000000-0000-4000-8000-000000000003')`); err != nil {
		t.Fatal("runtime append", err)
	}
	if _, err := runtime.ExecContext(t.Context(), `UPDATE public.records SET deleted_at=updated_at,deleted_by_user_id=created_by_user_id`); err != nil {
		t.Fatal(err)
	}
	assertAssociationCount(t, runtime, 2)
	if _, err := runtime.ExecContext(t.Context(), `DELETE FROM public.import_committed_sources`); err != nil {
		t.Fatal("parent cascade", err)
	}
	assertAssociationCount(t, runtime, 0)
}

func sourceAssociationState(t testing.TB, db *sql.DB) string {
	t.Helper()
	var value string
	if err := db.QueryRowContext(t.Context(), `SELECT jsonb_build_object(
'sources',(SELECT jsonb_agg(to_jsonb(s) ORDER BY committed_source_id) FROM public.import_committed_sources s),
'bindings',(SELECT jsonb_agg(to_jsonb(r) ORDER BY committed_source_id,source_row_ref) FROM public.import_committed_source_records r))::text`).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func assertAssociationCount(t testing.TB, db *sql.DB, want int) {
	t.Helper()
	var count int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM public.import_committed_source_records`).Scan(&count); err != nil || count != want {
		t.Fatalf("association count=%d, want %d: %v", count, want, err)
	}
}
