package links_test

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/links/internal/rowstore"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// TestRecordReferenceWindowPlanIsSubjectDriven reads the plan of the
// record-reference window (Core 01 REQ-01-712) for one heavily cited record in
// a link table that holds many unrelated links. Each direction must be
// answered from an index keyed by the subject, run once, and never scan the
// link table. The logged plans and execution time are the G-B2 measurement
// behind the D-4 index decision.
func TestRecordReferenceWindowPlanIsSubjectDriven(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "record-reference-plan")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "reference-plan@example.test", DisplayName: "Reference Plan"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-reference-plan-incident", "IR-REFERENCE-PLAN", "Record reference plan")

	const citing, background, outgoing = 2000, 4000, 100
	seedRecords := func(count int, recordType string) []uuid.UUID {
		t.Helper()
		rows, err := harness.DB.Query(ctx, `
INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, updated_by_user_id)
SELECT gen_random_uuid(), $1, $2, $3, $3 FROM generate_series(1, $4)
RETURNING record_id`, incident.ID, recordType, actor.ID, count)
		if err != nil {
			t.Fatalf("seed %s records: %v", recordType, err)
		}
		defer rows.Close()
		ids := make([]uuid.UUID, 0, count)
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return ids
	}
	subject := seedRecords(1, "decision")[0]
	citingIDs := seedRecords(citing, "task_request")
	backgroundIDs := seedRecords(background, "timeline_event")
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := harness.DB.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed links: %v", err)
		}
	}
	// Every citing record links to the subject once, cycling through the six
	// member types and one excluded type, a third of them field-routed; every
	// eleventh is tombstoned.
	exec(`
INSERT INTO record_links (incident_id, src_record_id, dst_record_id, link_type, field_key, provenance, owner_user_id, created_by_user_id, decided_at, created_at)
SELECT $1, c.id, $2,
       (ARRAY['references_record','supported_by','references_artifact','attached_evidence','derived_from','supersedes','observed_on_host'])[1 + (c.n % 7)::int],
       CASE WHEN c.n % 3 = 0 THEN 'task.linked_record_ids' END,
       'manual', $3, $3, $5::timestamptz + c.n * interval '1 second', $5::timestamptz + c.n * interval '1 second'
  FROM unnest($4::uuid[]) WITH ORDINALITY AS c(id, n)
 WHERE NOT ((ARRAY['references_record','supported_by','references_artifact','attached_evidence','derived_from','supersedes','observed_on_host'])[1 + (c.n % 7)::int] = 'supersedes' AND c.n > 7)`,
		incident.ID, subject, actor.ID, citingIDs, start)
	exec(`UPDATE record_links SET deleted_at = created_at, deleted_by_user_id = $2 WHERE incident_id = $1 AND dst_record_id = $3 AND extract(epoch FROM created_at)::bigint % 11 = 0`, incident.ID, actor.ID, subject)
	// The subject holds outgoing null-field links and field-routed ones.
	exec(`
INSERT INTO record_links (incident_id, src_record_id, dst_record_id, link_type, field_key, provenance, owner_user_id, created_by_user_id, decided_at, created_at)
SELECT $1, $2, b.id, 'references_record', CASE WHEN b.n % 2 = 0 THEN 'decision.related_record_ids' END, 'manual', $3, $3, $5::timestamptz + b.n * interval '1 minute', $5::timestamptz + b.n * interval '1 minute'
  FROM unnest($4::uuid[]) WITH ORDINALITY AS b(id, n)`,
		incident.ID, subject, actor.ID, backgroundIDs[:outgoing], start)
	// Unrelated links: each background record cites the next three.
	exec(`
INSERT INTO record_links (incident_id, src_record_id, dst_record_id, link_type, provenance, owner_user_id, created_by_user_id, decided_at, created_at)
SELECT $1, ids[i], ids[1 + (i + k - 1) % cardinality(ids)], 'references_record', 'manual', $2, $2, $4::timestamptz, $4::timestamptz
  FROM (SELECT $3::uuid[] AS ids) s, generate_series(1, cardinality($3::uuid[])) AS i, generate_series(1, 3) AS k`,
		incident.ID, actor.ID, backgroundIDs, start)

	window := rowstore.ReferenceWindow{IncidentID: incident.ID, RecordID: subject, LinkTypes: links.RecordReferenceLinkTypesForTest(), Incoming: true, Outgoing: true, Limit: 101}
	tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin plan probe: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "ANALYZE record_links"); err != nil {
		t.Fatalf("analyze: %v", err)
	}
	first, err := rowstore.ListReferenceWindowTx(ctx, tx, window)
	if err != nil || len(first) != window.Limit {
		t.Fatalf("first window: %d facts, %v", len(first), err)
	}
	last := first[len(first)-1]
	continued := window
	continued.BeforeTime, continued.BeforeID = &last.CreatedAt, last.RecordLinkID
	// Each plan is the plan of the statement and arguments that the window
	// read itself sends.
	sent := func(probe rowstore.ReferenceWindow) (string, []any) {
		t.Helper()
		recorder := &linkStatementRecorder{Tx: tx}
		if _, err := rowstore.ListReferenceWindowTx(ctx, recorder, probe); err != nil || len(recorder.statements) != 1 {
			t.Fatalf("window read sent %d statements: %v", len(recorder.statements), err)
		}
		return recorder.statements[0], recorder.arguments[0]
	}
	for name, probe := range map[string]rowstore.ReferenceWindow{"first window": window, "continuation": continued} {
		statement, args := sent(probe)
		natural := explainReferencePlan(t, ctx, tx, statement, args, false)
		t.Logf("%s, planner's own choice:\n%s", name, natural)
		t.Logf("%s, measured:\n%s", name, explainReferencePlan(t, ctx, tx, statement, args, true))
		if line := repeatedLinkScan(natural); line != "" {
			t.Fatalf("%s: a link scan runs more than once: %s", name, line)
		}
	}
	// Withholding the sequential scan shows the plan a large link table gets.
	if _, err := tx.Exec(ctx, "SET LOCAL enable_seqscan = off"); err != nil {
		t.Fatalf("withhold sequential scans: %v", err)
	}
	statement, args := sent(window)
	indexed := explainReferencePlan(t, ctx, tx, statement, args, false)
	t.Logf("with sequential scans withheld:\n%s", indexed)
	for _, line := range strings.Split(indexed, "\n") {
		if strings.Contains(line, "Seq Scan on record_links") {
			t.Fatalf("the window scans the link table: %s", strings.TrimSpace(line))
		}
	}
	if line := repeatedLinkScan(indexed); line != "" {
		t.Fatalf("a link scan runs more than once: %s", line)
	}
	for _, column := range []string{"src_record_id", "dst_record_id"} {
		if !referencePlanHasSubjectIndexCondition(indexed, column) {
			t.Fatalf("no index condition on record_links.%s keyed by the subject", column)
		}
	}
}

func explainReferencePlan(t testing.TB, ctx context.Context, tx pgx.Tx, statement string, args []any, measured bool) string {
	t.Helper()
	options := "ANALYZE, BUFFERS, COSTS OFF, TIMING OFF, SUMMARY OFF"
	if measured {
		options = "ANALYZE, BUFFERS, SUMMARY ON"
	}
	rows, err := tx.Query(ctx, "EXPLAIN ("+options+") "+statement, args...)
	if err != nil {
		t.Fatalf("explain window: %v", err)
	}
	defer rows.Close()
	lines := []string{}
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("scan plan line: %v", err)
		}
		lines = append(lines, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read plan: %v", err)
	}
	return strings.Join(lines, "\n")
}

// referencePlanHasSubjectIndexCondition reports whether some index scan of the
// link table is bounded by the named endpoint column.
func referencePlanHasSubjectIndexCondition(plan string, column string) bool {
	lines := strings.Split(plan, "\n")
	for index, line := range lines {
		if !strings.Contains(line, "Index") || !strings.Contains(line, "record_links") {
			continue
		}
		for _, next := range lines[index+1 : min(index+3, len(lines))] {
			if strings.Contains(next, "Index Cond") && strings.Contains(next, column) {
				return true
			}
		}
	}
	return false
}

// repeatedLinkScan returns the first scan of the link table that ran more
// than once, or an empty string.
func repeatedLinkScan(plan string) string {
	for _, line := range strings.Split(plan, "\n") {
		if !strings.Contains(line, "record_links") {
			continue
		}
		_, after, found := strings.Cut(line, "loops=")
		if !found {
			continue
		}
		loops, err := strconv.Atoi(strings.TrimRight(strings.TrimSpace(after), ")"))
		if err != nil || loops > 1 {
			return strings.TrimSpace(line)
		}
	}
	return ""
}
