package database_migrations_test

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// TestComparisonKeyAudit_Integration holds the migration that introduces the
// comparison keys of accounts and aliases to its audit: stored values that
// would share a key stop it in either direction, the message counts them and
// shows none, and the database stays as it was.
func TestComparisonKeyAudit_Integration(t *testing.T) {
	ctx := t.Context()
	database := pgtest.Start(t).MigrationDatabaseThroughT(t, 63)
	db := database.SQL()
	// A trigger function keeps the column types that its session saw first. No
	// session of a server outlives an upgrade, and none here outlives a step.
	db.SetMaxIdleConns(0)
	actor, incident, record := uuid.New(), uuid.New(), uuid.New()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	const addUser = `INSERT INTO users(id,email,display_name,password_hash) VALUES ($1,$2,'Audited','unused')`
	const addAlias = `INSERT INTO entity_aliases(incident_id,record_id,entity_type,raw_text,normalized_text,classification,created_by_user_id) VALUES ($1,$2,'host',$3::text,$3::text,'suggestion_only',$4)`
	exec(addUser, actor, "Audit.Änne@Example.test")
	exec(`INSERT INTO incidents(id,incident_key,incident_key_canonical,title,status,created_by_user_id,updated_by_user_id)
VALUES ($1,'KEYS','keys','Comparison keys','active',$2,$2)`, incident, actor)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, statement := range []string{
		`INSERT INTO records(record_id,incident_id,record_type,created_by_user_id,updated_by_user_id) VALUES ($1,$2,'host',$3,$3)`,
		`INSERT INTO hosts(record_id,incident_id,display_name,host_state,created_by_user_id,updated_by_user_id) VALUES ($1,$2,'Audited','stub',$3,$3)`,
	} {
		if _, err := tx.ExecContext(ctx, statement, record, incident, actor); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	state := func() string {
		t.Helper()
		var value string
		if err := db.QueryRowContext(ctx, `SELECT jsonb_build_array(
    (SELECT jsonb_agg(to_jsonb(u) ORDER BY id) FROM users u),
    (SELECT jsonb_agg(to_jsonb(a) ORDER BY entity_alias_id) FROM entity_aliases a),
    (SELECT jsonb_agg(jsonb_build_array(table_name,udt_name) ORDER BY table_name) FROM information_schema.columns
      WHERE table_schema='public' AND (table_name,column_name) IN (('users','email'),('entity_aliases','normalized_text'))),
    (SELECT jsonb_agg(indexdef ORDER BY indexname) FROM pg_indexes WHERE schemaname='public' AND tablename IN ('users','entity_aliases')),
    (SELECT jsonb_agg(proname ORDER BY proname) FROM pg_proc WHERE proname IN ('links_tag_label_key_v1','cartulary_text_fold_key_v1')),
    (SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conname='record_tags_label_key_v1_ck'))::text`).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	refused := func(move func() error, head int64, emails, aliases string) {
		t.Helper()
		before := state()
		err := move()
		if err == nil || !strings.Contains(err.Error(), emails+" collisions of email_address_v1, "+aliases+" collisions of alias_text_v1") {
			t.Fatalf("audit answered %v, want %s email and %s alias collisions", err, emails, aliases)
		}
		for _, value := range []string{"audit.", "stra", "istanbul"} {
			if strings.Contains(strings.ToLower(err.Error()), value) {
				t.Fatalf("the audit shows a stored value: %v", err)
			}
		}
		assertMigrationHead(t, db, head)
		if after := state(); after != before {
			t.Fatalf("a refused migration changed the database:\n%s\n%s", before, after)
		}
	}
	up, down := func() error { return database.ApplyThrough(ctx, 64) }, func() error { return database.RollbackThrough(ctx, 63) }

	// Lowercasing keeps these two aliases apart and full case folding does
	// not. A deleted spelling holds no key.
	exec(addAlias, incident, record, "Straße", actor)
	exec(addAlias, incident, record, "STRASSE", actor)
	refused(up, 63, "0", "1")
	exec(`UPDATE entity_aliases SET deleted_at=now() WHERE raw_text='STRASSE'`)
	// The old unique constraint already keeps two such accounts out. The audit
	// does not rely on it.
	exec(`ALTER TABLE users DROP CONSTRAINT users_email_key`)
	twin := uuid.New()
	exec(addUser, twin, "audit.Änne@example.TEST")
	refused(up, 63, "1", "0")
	exec(`DELETE FROM users WHERE id=$1`, twin)
	exec(`ALTER TABLE users ADD CONSTRAINT users_email_key UNIQUE (email)`)
	if err := up(); err != nil {
		t.Fatal(err)
	}
	assertCount(t, db, `SELECT count(*) FROM users WHERE email='Audit.Änne@Example.test'`, 1)
	assertCount(t, db, `SELECT count(*) FROM entity_aliases WHERE raw_text=normalized_text AND raw_text IN ('Straße','STRASSE')`, 2)
	requireUniqueIndex(t, db, "users_email_unique_idx", addUser, uuid.New(), "AUDIT.Änne@example.test")
	requireUniqueIndex(t, db, "entity_aliases_record_unique_idx", addAlias, incident, record, "strasse", actor)

	// Under the new keys these pairs are two accounts and two aliases, and the
	// old column type cannot hold them.
	exec(addUser, twin, "audit.änne@example.test")
	refused(down, 64, "1", "0")
	exec(`DELETE FROM users WHERE id=$1`, twin)
	exec(addAlias, incident, record, "istanbul", actor)
	exec(addAlias, incident, record, "İstanbul", actor)
	refused(down, 64, "0", "1")
	exec(`DELETE FROM entity_aliases WHERE raw_text='İstanbul'`)
	if err := down(); err != nil {
		t.Fatal(err)
	}
	requireUniqueIndex(t, db, "users_email_key", addUser, uuid.New(), "audit.änne@example.test")
	if err := up(); err != nil {
		t.Fatal(err)
	}
}

func requireUniqueIndex(t *testing.T, db *sql.DB, index, statement string, args ...any) {
	t.Helper()
	if _, err := db.ExecContext(t.Context(), statement, args...); err == nil || !strings.Contains(err.Error(), index) {
		t.Fatalf("a second value with one key answered %v, want %s", err, index)
	}
}
