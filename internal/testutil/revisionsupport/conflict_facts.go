package revisionsupport

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
)

// RequireRecordConflictFacts requires the one live revision that changeSetID
// recorded for recordID to store private conflict facts for exactly the
// fields in want, each a change of that field's stored value. db is a
// *sql.DB-style handle or a pgx-style handle.
func RequireRecordConflictFacts(t testing.TB, db any, changeSetID string, recordID string, want []string) {
	t.Helper()
	var revisions int
	var keysJSON string
	var unchanged int
	if err := queryRow(t, db, `
SELECT (SELECT count(*)
          FROM record_revisions
         WHERE change_set_id::text = $1
           AND record_id::text = $2),
       COALESCE(jsonb_agg(fact.field_key ORDER BY fact.field_key), '[]'::jsonb)::text,
       count(*) FILTER (WHERE fact.before_present = fact.after_present
                          AND fact.before_value IS NOT DISTINCT FROM fact.after_value)
  FROM record_revision_conflict_facts AS fact
  JOIN record_revisions AS revision
    ON revision.revision_id = fact.revision_id
 WHERE revision.change_set_id::text = $1
   AND revision.record_id::text = $2
`, changeSetID, recordID).Scan(&revisions, &keysJSON, &unchanged); err != nil {
		t.Fatalf("load conflict facts for record %s in change set %s: %v", recordID, changeSetID, err)
	}
	if revisions != 1 {
		t.Fatalf("change set %s recorded %d live revisions for record %s, want 1", changeSetID, revisions, recordID)
	}
	got := []string{}
	if err := json.Unmarshal([]byte(keysJSON), &got); err != nil {
		t.Fatalf("decode conflict fact keys %s: %v", keysJSON, err)
	}
	wantSorted := slices.Sorted(slices.Values(want))
	if !slices.Equal(got, wantSorted) {
		t.Fatalf("record %s conflict facts in change set %s = %v, want %v", recordID, changeSetID, got, wantSorted)
	}
	if unchanged != 0 {
		t.Fatalf("record %s stored %d conflict facts whose value did not change in change set %s", recordID, unchanged, changeSetID)
	}
}

type rowScanner interface {
	Scan(...any) error
}

func queryRow(t testing.TB, db any, query string, args ...any) rowScanner {
	t.Helper()
	switch typed := db.(type) {
	case interface {
		QueryRowContext(context.Context, string, ...any) *sql.Row
	}:
		return typed.QueryRowContext(context.Background(), query, args...)
	case interface {
		QueryRow(context.Context, string, ...any) pgx.Row
	}:
		return typed.QueryRow(context.Background(), query, args...)
	default:
		t.Fatalf("unsupported Revisions assertion database %T", db)
		return nil
	}
}
