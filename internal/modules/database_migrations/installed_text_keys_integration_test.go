package database_migrations_test

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	linkfacts "github.com/JochiRaider/cartulary/internal/modules/links/facts"
	linkportability "github.com/JochiRaider/cartulary/internal/modules/links/testsupport/portability"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// TestInstalledTextKeys_Integration proves which two values of an account
// address, an alias and a tag label are one for the installed schema. A deleted
// row holds no key, and restoring one takes the key again.
func TestInstalledTextKeys_Integration(t *testing.T) {
	db := pgtest.Start(t).MigrationDatabaseT(t).SQL()
	f := newTextKeyFixture(t, db)

	const addUser = `INSERT INTO users(email,display_name,password_hash) VALUES ($1,'Account','unused')`
	f.exec(addUser, "Audit.Änne@Example.test")
	f.refused("users_email_unique_idx", addUser, "AUDIT.Änne@example.TEST")
	// Only the letters A to Z fold in an address.
	f.exec(addUser, "audit.änne@example.test")
	assertCount(t, db, `SELECT count(*) FROM users WHERE email = 'Audit.Änne@Example.test'`, 1)

	const addAlias = `INSERT INTO entity_aliases(incident_id,record_id,entity_type,raw_text,normalized_text,classification,created_by_user_id) VALUES ($1,$2,'host',$3::text,$3::text,'suggestion_only',$4)`
	f.exec(addAlias, f.incident, f.host, "Straße", f.actor)
	f.refused("entity_aliases_record_unique_idx", addAlias, f.incident, f.host, "STRASSE", f.actor)
	f.exec(`UPDATE entity_aliases SET deleted_at = now() WHERE raw_text = 'Straße'`)
	f.exec(addAlias, f.incident, f.host, "STRASSE", f.actor)
	f.refused("entity_aliases_record_unique_idx", `UPDATE entity_aliases SET deleted_at = NULL WHERE raw_text = 'Straße'`)

	f.tag(f.event, "Straße", "strasse", false)
	f.refused("record_tags_label_key_v1_ck", addTag, f.event, f.incident, f.actor, "Other", "Other", false)
	f.refused("record_tags_active_unique_idx", addTag, f.event, f.incident, f.actor, "STRASSE", "strasse", false)
	f.exec(`UPDATE record_tags SET deleted_at = now(), deleted_by_user_id = $1 WHERE tag_name = 'Straße'`, f.actor)
	f.tag(f.event, "STRASSE", "strasse", false)
	f.refused("record_tags_active_unique_idx", `UPDATE record_tags SET deleted_at = NULL, deleted_by_user_id = NULL WHERE tag_name = 'Straße'`)
	// The writer and the constraint agree on letters newer than the Unicode
	// version of PostgreSQL, on two letters that have one fold, and on a run of
	// marks that is too long to be stream-safe.
	for _, raw := range []string{"\U00016ea0A\u035b\u1acf\u0323", "ꭰ", "E" + strings.Repeat("\u0301", 40), "Cafe\u0301"} {
		label, key, ok := fieldnorm.NormalizeTagLabel(raw)
		if !ok {
			t.Fatalf("label fixture %q", raw)
		}
		f.tag(f.event, label, key, false)
	}
	f.refused("record_tags_active_unique_idx", addTag, f.event, f.incident, f.actor, "Ꭰ", fieldnorm.TextSortKey("Ꭰ"), false)
}

// TestInstalledTimelineTagLabels_Integration covers the relation that proves
// the tag labels of a restored database: it shows deleted tags and the tags of
// deleted records, and only those of Timeline events.
func TestInstalledTimelineTagLabels_Integration(t *testing.T) {
	ctx := t.Context()
	harness := pgtest.Start(t)
	db := harness.MigrationDatabaseT(t).SQL()
	pool := openSchemaReadinessPoolForDatabase(t, harness.AdminDSN(), migrationScratchDatabaseName(t, db))
	f := newTextKeyFixture(t, db)
	f.tag(f.event, "Active", "active", false)
	f.tag(f.event, "Deleted", "deleted", true)
	f.tag(f.deletedEvent, "Of a deleted event", "of a deleted event", false)
	f.tag(f.host, "Of a host", "of a host", false)
	var labels string
	if err := db.QueryRowContext(ctx, `SELECT string_agg(tag_name, ', ' ORDER BY tag_name) FROM links_timeline_tag_labels_v1`).Scan(&labels); err != nil || labels != "Active, Deleted, Of a deleted event" {
		t.Fatalf("Timeline tag labels = %q, %v", labels, err)
	}
	canonical := func() bool {
		t.Helper()
		tx, err := pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		valid, err := linkfacts.TimelineTagLabelsAreCanonicalTx(ctx, tx)
		if err != nil {
			t.Fatal(err)
		}
		return valid
	}
	if !canonical() {
		t.Fatal("canonical tag labels were rejected")
	}
	linkportability.RequireTagExportImportRoundTrip(t, pool, f.incident, f.actor)

	// The key constraint reads a label in NFC, so it admits a decomposed one.
	// The writer never stores it, and the check of a restore finds it.
	f.tag(f.deletedEvent, "Cafe\u0301", "café", true)
	if canonical() {
		t.Fatal("a decomposed label of a deleted tag was accepted")
	}
}

const addTag = `INSERT INTO record_tags(record_id,incident_id,created_by_user_id,tag_name,normalized_tag_name,deleted_by_user_id,deleted_at)
VALUES ($1,$2,$3,$4,$5,CASE WHEN $6::boolean THEN $3::uuid END,CASE WHEN $6::boolean THEN now() END)`

type textKeyFixture struct {
	t                                          *testing.T
	db                                         *sql.DB
	actor, incident, event, deletedEvent, host uuid.UUID
}

func newTextKeyFixture(t *testing.T, db *sql.DB) textKeyFixture {
	t.Helper()
	f := textKeyFixture{t: t, db: db, actor: uuid.New(), incident: uuid.New(), event: uuid.New(), deletedEvent: uuid.New(), host: uuid.New()}
	f.exec(`INSERT INTO users(id,email,display_name,password_hash) VALUES ($1,'actor@example.test','Actor','unused')`, f.actor)
	f.exec(`INSERT INTO incidents(id,incident_key,incident_key_canonical,title,status,created_by_user_id,updated_by_user_id) VALUES ($1,'KEYS','keys','Installed keys','active',$2,$2)`, f.incident, f.actor)
	// A host and its record must exist together at commit.
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, record := range []struct {
		id      uuid.UUID
		kind    string
		deleted bool
	}{{f.event, "timeline_event", false}, {f.deletedEvent, "timeline_event", true}, {f.host, "host", false}} {
		if _, err := tx.ExecContext(t.Context(), `INSERT INTO records(record_id,incident_id,record_type,created_by_user_id,updated_by_user_id,deleted_by_user_id,deleted_at)
VALUES ($1,$2,$3,$4,$4,CASE WHEN $5::boolean THEN $4::uuid END,CASE WHEN $5::boolean THEN now() END)`, record.id, f.incident, record.kind, f.actor, record.deleted); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tx.ExecContext(t.Context(), `INSERT INTO hosts(record_id,incident_id,display_name,host_state,created_by_user_id,updated_by_user_id) VALUES ($1,$2,'Host','stub',$3,$3)`, f.host, f.incident, f.actor); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f textKeyFixture) exec(query string, args ...any) {
	f.t.Helper()
	if _, err := f.db.ExecContext(f.t.Context(), query, args...); err != nil {
		f.t.Fatal(err)
	}
}

func (f textKeyFixture) tag(record uuid.UUID, label, key string, deleted bool) {
	f.t.Helper()
	f.exec(addTag, record, f.incident, f.actor, label, key, deleted)
}

func (f textKeyFixture) refused(constraint, query string, args ...any) {
	f.t.Helper()
	var refusal *pgconn.PgError
	if _, err := f.db.ExecContext(f.t.Context(), query, args...); !errors.As(err, &refusal) || refusal.ConstraintName != constraint {
		f.t.Fatalf("got %v, want a refusal by %s", err, constraint)
	}
}
