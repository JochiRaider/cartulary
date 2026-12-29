package networkflow_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	. "github.com/JochiRaider/cartulary/internal/modules/networkflow"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
)

// TestNetworkFlowGraphRowsPlanReadsOnlySelectedTables plans the statement a
// graph query reads its rows with, over three of an incident's twelve tables.
// The planner's own choice must reach network_flow_rows through an index
// bounded by the table identifier. A plan that reads every row of the
// incident costs a graph over one small table what the incident's largest
// tables cost.
func TestNetworkFlowGraphRowsPlanReadsOnlySelectedTables(t *testing.T) {
	ctx := context.Background()
	harness, actor, incidentID := startNetworkFlowStoreTest(t, "network-flow-graph-rows-plan")
	store := newTestNetworkFlowStore(t, harness.DB, revisionsupport.MustAppender(t))

	const selected, unselected, rowsPerTable = 3, 9, 1000
	tableIDs := make([]string, 0, selected)
	for sequence := 1; sequence <= selected+unselected; sequence++ {
		rows := make([]NormalizedRow, rowsPerTable)
		for index := range rows {
			rows[index] = testFlowRow(int64(index + 1))
		}
		filename := fmt.Sprintf("graph-rows-plan-%02d.csv", sequence)
		sessionID, unitID := seedImportSessionUnitForSequence(t, harness.DB, incidentID, actor.ID, filename, sequence)
		table, err := store.CreateTable(ctx, planTableParams(incidentID, actor.ID, sessionID, unitID, filename, sequence, rows))
		if err != nil {
			t.Fatalf("create table %d: %v", sequence, err)
		}
		if sequence <= selected {
			tableIDs = append(tableIDs, table.TableID)
		}
	}

	tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin plan probe: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "ANALYZE network_flow_rows"); err != nil {
		t.Fatalf("analyze: %v", err)
	}
	statement, args := GraphRowsStatementForTest(), []any{incidentID, tableIDs}
	if read := len(seededRowIDs(t, ctx, tx, statement, args)); read != selected*rowsPerTable {
		t.Fatalf("the statement reads %d rows; want the selected tables' %d", read, selected*rowsPerTable)
	}
	plan := seededPlan(t, ctx, tx, statement, args)
	t.Logf("graph rows plan:\n%s", plan)
	if strings.Contains(plan, "Seq Scan on network_flow_rows") || !tableBoundedRowIndex(plan) {
		t.Fatalf("the plan reaches network_flow_rows through no index bounded by network_flow_table_id:\n%s", plan)
	}
}
