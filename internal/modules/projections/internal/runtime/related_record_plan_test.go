package runtime_test

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/projections/internal/queryengine"
	projectiontestsupport "github.com/JochiRaider/cartulary/internal/modules/projections/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

// TestRelatedRecordPredicatePlanIsOperandDriven runs the statement the query
// engine builds for the Core 01 REQ-01-709 predicate against a database with
// one heavily linked record. It checks that the predicate returns exactly the
// linked rows, that the link lookup runs once for the statement and not once
// for every surface row, and that both link directions can be answered from
// an index keyed by the operand, so the lookup does not scan the link table.
func TestRelatedRecordPredicatePlanIsOperandDriven(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "related-record-plan")
	projectionCatalog := projectiontestsupport.MustBuild(t, harness.DB)
	workbookStore := workbooksupport.NewWorkbookCatalog(harness.DB, conflicttest.NewCodec("workbook"))
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "related-plan@example.test", DisplayName: "Related Plan"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-related-plan-incident", "IR-RELATED-PLAN", "Related record plan")

	const linkedTasks, unlinkedTasks, unlinkedTimeline = 60, 60, 240
	hub := uuid.New()
	entitytest.SeedHostRecord(t, harness.DB, incident.ID, actor.ID, hub, "Related plan hub", "related-plan-hub", "", "")
	timeline := make([]uuid.UUID, linkedTasks+unlinkedTimeline)
	for index := range timeline {
		timeline[index] = uuid.New()
		timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, timeline[index])
	}
	if err := projectionCatalog.MaintenanceRebuilder().RebuildIncident(ctx, incident.ID); err != nil {
		t.Fatalf("rebuild seeded projections: %v", err)
	}
	now := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	var firstTask uuid.UUID
	for index := range linkedTasks + unlinkedTasks {
		collections := map[string]any{}
		if index < linkedTasks {
			// Each linked task points at the hub and at one Timeline row.
			collections["task.linked_record_ids"] = map[string]any{"kind": "collection_actions_v1", "actions": []map[string]any{
				{"op": "add_record_ref", "linked_record_id": hub.String()},
				{"op": "add_record_ref", "linked_record_id": timeline[index].String()},
			}}
		}
		task := mustCreateWorkbookProjectionRow(t, workbookStore, actor, incident.ID, tasksdecisions.TaskRequestsViewSchemaID,
			fmt.Sprintf("txn-related-plan-task-%03d", index),
			map[string]any{"task.title": fmt.Sprintf("Related plan task %03d", index), "task.task_kind": "request"},
			collections, now.Add(time.Duration(index)*time.Second))
		if index == 0 {
			firstTask = task.RecordID
		}
	}

	surfaces := map[string]queryengine.Surface{}
	for _, plan := range append(queryengine.TaskRequestPlans(), queryengine.TimelinePlans()...) {
		surface, err := queryengine.CompileSurface(plan)
		if err != nil {
			t.Fatalf("compile %s: %v", plan.ViewSchemaID, err)
		}
		surfaces[surface.ViewSchemaID] = surface
	}
	for _, tc := range []struct {
		name, viewSchemaID, predicate string
		operand                       uuid.UUID
		wantRows, surfaceRows         int
	}{
		// The hub is the link destination of every linked task.
		{"tasks related to a heavily linked host", tasksdecisions.TaskRequestsViewSchemaID, "task.related_record", hub, linkedTasks, linkedTasks + unlinkedTasks},
		// The task is the link source of its one Timeline row.
		{"timeline rows related to one task", "cartulary.view.timeline.v2", "timeline.related_record", firstTask, 1, linkedTasks + unlinkedTimeline},
	} {
		t.Run(tc.name, func(t *testing.T) {
			surface, ok := surfaces[tc.viewSchemaID]
			if !ok {
				t.Fatalf("no query surface for %s", tc.viewSchemaID)
			}
			query := defaultProjectionQuery(t, tc.viewSchemaID)
			query.Filters = []viewschema.Filter{{FieldKey: tc.predicate, Op: "eq", Arg: map[string]any{"value": tc.operand.String()}}}
			statement, args, err := queryengine.BuildQueryPageSQL(incident.ID, surface, query, querypage.Window{Limit: 500})
			if err != nil {
				t.Fatalf("build predicate statement: %v", err)
			}
			sqlText := sqlshape.Text(statement)

			tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
			if err != nil {
				t.Fatalf("begin plan probe: %v", err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			if _, err := tx.Exec(ctx, "ANALYZE"); err != nil {
				t.Fatalf("analyze: %v", err)
			}
			rows, err := tx.Query(ctx, sqlText, args...)
			if err != nil {
				t.Fatalf("run predicate statement: %v", err)
			}
			count := 0
			for rows.Next() {
				count++
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				t.Fatalf("read predicate rows: %v", err)
			}
			if count != tc.wantRows {
				t.Fatalf("predicate returned %d rows, want %d", count, tc.wantRows)
			}

			natural := explainPlan(t, ctx, tx, sqlText, args)
			t.Logf("planner's own choice:\n%s", natural)
			// The lookup belongs to the statement, not to each surface row.
			if line := perRowLinkScan(natural, tc.surfaceRows); line != "" {
				t.Fatalf("the link lookup runs once for every surface row: %s", line)
			}
			// A table this small is cheapest to scan whole. Withholding the
			// sequential scan shows the plan a large link table gets.
			if _, err := tx.Exec(ctx, "SET LOCAL enable_seqscan = off"); err != nil {
				t.Fatalf("withhold sequential scans: %v", err)
			}
			indexed := explainPlan(t, ctx, tx, sqlText, args)
			t.Logf("with sequential scans withheld:\n%s", indexed)
			for _, line := range strings.Split(indexed, "\n") {
				if strings.Contains(line, "Seq Scan on record_links") {
					t.Fatalf("the link lookup scans the link table: %s", strings.TrimSpace(line))
				}
			}
			if line := perRowLinkScan(indexed, tc.surfaceRows); line != "" {
				t.Fatalf("the link lookup runs once for every surface row: %s", line)
			}
			for _, direction := range []string{"src_record_id", "dst_record_id"} {
				if !planHasOperandIndexCondition(indexed, direction) {
					t.Fatalf("no index condition on record_links.%s keyed by the operand", direction)
				}
			}
		})
	}
}

func explainPlan(t testing.TB, ctx context.Context, tx pgx.Tx, sqlText string, args []any) string {
	t.Helper()
	rows, err := tx.Query(ctx, "EXPLAIN (ANALYZE, BUFFERS, COSTS OFF, TIMING OFF, SUMMARY OFF) "+sqlText, args...)
	if err != nil {
		t.Fatalf("explain predicate statement: %v", err)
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

// planHasOperandIndexCondition reports whether some index scan of the link
// table is bounded by the named endpoint column.
func planHasOperandIndexCondition(plan string, column string) bool {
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

// perRowLinkScan returns the first scan of the link table that the plan ran
// at least once for every row of the surface, or an empty string. A lookup
// driven from the operand runs once, or once for each of the operand's links.
func perRowLinkScan(plan string, surfaceRows int) string {
	for _, line := range strings.Split(plan, "\n") {
		if !strings.Contains(line, "record_links") {
			continue
		}
		_, after, found := strings.Cut(line, "loops=")
		if !found {
			continue
		}
		loops, err := strconv.Atoi(strings.TrimRight(strings.TrimSpace(after), ")"))
		if err != nil || loops >= surfaceRows {
			return strings.TrimSpace(line)
		}
	}
	return ""
}
