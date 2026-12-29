package networkflow_test

import (
	"context"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	. "github.com/JochiRaider/cartulary/internal/modules/networkflow"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
)

// TestNetworkFlowSeededRowsPlanKeepsTableIndexAccess compares two plans for
// the rows page a Network Analysis entry seed requests, over the widest
// default scope (16 tables) in an incident that holds four more: a baseline
// sorted by table identifier, and the seeded request, sorted by
// network_flow_table_order, which ranks rows by each table's position in the
// selected scope through unnest WITH ORDINALITY. Both must match the same
// rows. With sequential scans withheld, as a large row table would be
// planned, the seeded plan must not scan network_flow_rows, must reach it
// through an index bounded by the table identifier as the baseline does, and
// must read at most twice the baseline's shared buffers.
func TestNetworkFlowSeededRowsPlanKeepsTableIndexAccess(t *testing.T) {
	ctx := context.Background()
	harness, actor, incidentID := startNetworkFlowStoreTest(t, "network-flow-seeded-plan")
	store := newTestNetworkFlowStore(t, harness.DB, revisionsupport.MustAppender(t))

	const seed = "198.51.100.77"
	const tables, unselected, rowsPerTable, matchEvery = 16, 4, 2000, 250
	tableIDs := make([]string, 0, tables)
	for sequence := 1; sequence <= tables+unselected; sequence++ {
		rows := make([]NormalizedRow, rowsPerTable)
		for index := range rows {
			row := testFlowRow(int64(index + 1))
			row.EndpointAIP = fmt.Sprintf("192.0.%d.%d", index/250, index%250+1)
			if index%matchEvery == sequence%matchEvery {
				row.EndpointBIP = seed
			}
			rows[index] = row
		}
		filename := fmt.Sprintf("seeded-plan-%02d.csv", sequence)
		sessionID, unitID := seedImportSessionUnitForSequence(t, harness.DB, incidentID, actor.ID, filename, sequence)
		table, err := store.CreateTable(ctx, planTableParams(incidentID, actor.ID, sessionID, unitID, filename, sequence, rows))
		if err != nil {
			t.Fatalf("create table %d: %v", sequence, err)
		}
		if sequence <= tables {
			tableIDs = append(tableIDs, table.TableID)
		}
	}
	const limit = 100
	baseline, seeded, args, err := SeededRowsPageStatementsForTest(incidentID, tableIDs, seed, limit)
	if err != nil {
		t.Fatalf("build seeded statements: %v", err)
	}

	tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin plan probe: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "ANALYZE network_flow_rows"); err != nil {
		t.Fatalf("analyze: %v", err)
	}

	// Both statements list the same matches: every selected table holds
	// eight, so the page is full and continues.
	baselineRows, seededRows := seededRowIDs(t, ctx, tx, baseline, args), seededRowIDs(t, ctx, tx, seeded, args)
	if len(baselineRows) != limit+1 || len(seededRows) != limit+1 {
		t.Fatalf("page rows: baseline %d, seeded %d; want %d each", len(baselineRows), len(seededRows), limit+1)
	}
	all := func(statement string) []string {
		unlimited := append(append([]any(nil), args[:len(args)-1]...), (tables+unselected)*rowsPerTable)
		ids := seededRowIDs(t, ctx, tx, statement, unlimited)
		sort.Strings(ids)
		return ids
	}
	if want, got := all(baseline), all(seeded); !reflect.DeepEqual(got, want) || len(want) != tables*rowsPerTable/matchEvery {
		t.Fatalf("seeded matches %d rows, baseline %d; want the same %d", len(got), len(want), tables*rowsPerTable/matchEvery)
	}

	t.Logf("baseline plan, planner's choice:\n%s", seededPlan(t, ctx, tx, baseline, args))
	t.Logf("seeded plan, planner's choice:\n%s", seededPlan(t, ctx, tx, seeded, args))
	// A table this small is cheapest to scan whole. Withholding sequential
	// scans shows the plans a large row table gets.
	if _, err := tx.Exec(ctx, "SET LOCAL enable_seqscan = off"); err != nil {
		t.Fatalf("withhold sequential scans: %v", err)
	}
	baselinePlan, seededStatementPlan := seededPlan(t, ctx, tx, baseline, args), seededPlan(t, ctx, tx, seeded, args)
	t.Logf("baseline plan, sequential scans withheld:\n%s", baselinePlan)
	t.Logf("seeded plan, sequential scans withheld:\n%s", seededStatementPlan)
	for name, plan := range map[string]string{"baseline": baselinePlan, "seeded": seededStatementPlan} {
		if strings.Contains(plan, "Seq Scan on network_flow_rows") {
			t.Fatalf("the %s plan scans network_flow_rows", name)
		}
		if !tableBoundedRowIndex(plan) {
			t.Fatalf("the %s plan reaches network_flow_rows through no index bounded by network_flow_table_id", name)
		}
	}
	baselineBuffers, seededBuffers := sharedBuffers(t, baselinePlan), sharedBuffers(t, seededStatementPlan)
	t.Logf("shared buffers: baseline %d, seeded %d", baselineBuffers, seededBuffers)
	if seededBuffers > 2*baselineBuffers {
		t.Fatalf("seeded reads %d shared buffers, more than twice the baseline %d", seededBuffers, baselineBuffers)
	}
}

// planTableParams describes one of the tables a plan test fills an incident
// with.
func planTableParams(incidentID, actorID, sessionID, unitID uuid.UUID, filename string, sequence int, rows []NormalizedRow) CreateTableParams {
	return CreateTableParams{
		IncidentID: incidentID, ActorUserID: actorID, ImportSessionID: sessionID, ImportUnitID: unitID,
		SourceContentSHA256: testSHA1, OriginalFilename: filename,
		SourceFilenameDigest: testSHA2, SourceFilenameDigestKeyID: "nf-test-key",
		MappingFingerprint: testSHA3, SourceProfileID: SourceProfileCiscoSNANetFlowCSV,
		ParserProfileID: ParserProfileRFC4180HeaderedCSV, Rows: rows,
		Now: time.Date(2026, 7, 10, 13, sequence, 0, 0, time.UTC),
	}
}

func seededRowIDs(t testing.TB, ctx context.Context, tx pgx.Tx, statement string, args []any) []string {
	t.Helper()
	rows, err := tx.Query(ctx, statement, args...)
	if err != nil {
		t.Fatalf("run seeded statement: %v", err)
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			t.Fatalf("read seeded row: %v", err)
		}
		ids = append(ids, fmt.Sprint(values[0]))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read seeded rows: %v", err)
	}
	return ids
}

func seededPlan(t testing.TB, ctx context.Context, tx pgx.Tx, statement string, args []any) string {
	t.Helper()
	rows, err := tx.Query(ctx, "EXPLAIN (ANALYZE, BUFFERS, COSTS OFF, TIMING OFF, SUMMARY OFF) "+statement, args...)
	if err != nil {
		t.Fatalf("explain seeded statement: %v", err)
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

// tableBoundedRowIndex reports whether some index scan of network_flow_rows
// carries an index condition on the table identifier.
func tableBoundedRowIndex(plan string) bool {
	lines := strings.Split(plan, "\n")
	for index, line := range lines {
		if !strings.Contains(line, "Index") || !strings.Contains(line, "network_flow_rows") {
			continue
		}
		for _, next := range lines[index+1 : min(index+3, len(lines))] {
			if strings.Contains(next, "Index Cond") && strings.Contains(next, "network_flow_table_id") {
				return true
			}
		}
	}
	return false
}

var sharedBuffersPattern = regexp.MustCompile(`Buffers: shared(?: hit=(\d+))?(?: read=(\d+))?`)

// sharedBuffers returns the shared buffers the plan's top node reports, hit
// and read together.
func sharedBuffers(t testing.TB, plan string) int {
	t.Helper()
	match := sharedBuffersPattern.FindStringSubmatch(plan)
	if match == nil {
		t.Fatalf("plan reports no shared buffers:\n%s", plan)
	}
	total := 0
	for _, value := range match[1:] {
		if value != "" {
			count, err := strconv.Atoi(value)
			if err != nil {
				t.Fatalf("parse buffers %q: %v", value, err)
			}
			total += count
		}
	}
	return total
}
