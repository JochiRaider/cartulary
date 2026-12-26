package database_migrations_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// Migration 60 gives every membership that has no per-user workbook
// preference object one that holds no home surface, and changes no object
// that exists.
func TestMemberPreferenceObjectBackfill_Integration(t *testing.T) {
	ctx := t.Context()
	database := pgtest.Start(t).MigrationDatabaseThroughT(t, 59)
	db := database.SQL()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	count := func(query string, args ...any) int {
		t.Helper()
		var got int
		if err := db.QueryRowContext(ctx, query, args...).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}

	creator, added, former, incident := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for index, user := range []uuid.UUID{creator, added, former} {
		exec(`INSERT INTO users(id,email,display_name,password_hash) VALUES ($1,$2,'Member','unused')`,
			user, fmt.Sprintf("member-preference-%d@example.test", index))
	}
	exec(`INSERT INTO incidents(id,incident_key,incident_key_canonical,title,status,created_by_user_id,updated_by_user_id)
VALUES ($1,'PREF','pref','Member preference objects','active',$2,$2)`, incident, creator)
	const join = `
WITH issued AS (
    INSERT INTO incident_membership_versions (incident_id, user_id, last_version)
    VALUES ($1, $2, 1) RETURNING last_version
)
INSERT INTO incident_memberships (
    incident_id, user_id, role, joined_at, added_by_user_id, updated_at, updated_by_user_id, membership_version
)
SELECT $1, $2, $3, now(), $4, now(), $4, last_version FROM issued`
	exec(join, incident, creator, "admin", creator)
	exec(join, incident, added, "viewer", creator)
	// The creator holds an object with a home surface. A former member holds
	// one that outlived the membership. The added member holds none.
	const object = `INSERT INTO user_workbook_preferences(incident_id,user_id,home_sheet_ref,created_at,updated_at)
VALUES ($1,$2,$3::text::jsonb,'2026-01-02T03:04:05Z','2026-02-03T04:05:06Z')`
	exec(object, incident, creator, `{"kind":"view_schema","id":"cartulary.view.timeline.v2"}`)
	exec(object, incident, former, nil)

	objects := func(where string, args ...any) string {
		t.Helper()
		var rows string
		if err := db.QueryRowContext(ctx, `
SELECT coalesce(jsonb_agg(to_jsonb(p) ORDER BY p.user_id)::text, '[]')
  FROM user_workbook_preferences p
 WHERE `+where, args...).Scan(&rows); err != nil {
			t.Fatal(err)
		}
		return rows
	}
	earlier := objects(`p.user_id <> $1`, added)
	var started time.Time
	if err := db.QueryRowContext(ctx, `SELECT now()`).Scan(&started); err != nil {
		t.Fatal(err)
	}

	if err := database.ApplyThrough(ctx, 60); err != nil {
		t.Fatal(err)
	}
	const withoutObject = `
SELECT count(*)
  FROM incident_memberships m
 WHERE NOT EXISTS (
       SELECT 1 FROM user_workbook_preferences p
        WHERE p.incident_id = m.incident_id AND p.user_id = m.user_id)`
	if got := count(withoutObject); got != 0 {
		t.Fatalf("memberships without a preference object after the migration = %d, want 0", got)
	}
	if got := count(`
SELECT count(*)
  FROM user_workbook_preferences
 WHERE incident_id = $1 AND user_id = $2
   AND home_sheet_ref IS NULL AND created_at = updated_at AND created_at >= $3`, incident, added, started); got != 1 {
		t.Fatalf("the added member's object with no home surface and the migration's time = %d, want 1", got)
	}
	if got := objects(`p.user_id <> $1`, added); got != earlier {
		t.Fatalf("the migration changed an object that existed:\n got %s\nwant %s", got, earlier)
	}
	if got := count(`SELECT count(*) FROM user_workbook_preferences`); got != 3 {
		t.Fatalf("preference objects after the migration = %d, want 3", got)
	}

	// The rollback changes no row, and a second pass inserts none.
	migrated := objects(`true`)
	if err := database.RollbackThrough(ctx, 59); err != nil {
		t.Fatal(err)
	}
	if got := objects(`true`); got != migrated {
		t.Fatalf("the rollback changed preference objects:\n got %s\nwant %s", got, migrated)
	}
	if err := database.ApplyThrough(ctx, 60); err != nil {
		t.Fatal(err)
	}
	if got := objects(`true`); got != migrated {
		t.Fatalf("a second pass changed preference objects:\n got %s\nwant %s", got, migrated)
	}
}
