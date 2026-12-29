package networkflow

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GraphRowsStatementForTest is the statement a graph query reads its rows with.
var GraphRowsStatementForTest = graphRowsStatement

// WholeRowFactsForTest reads each row of a table whole and reduces it to the
// facts a graph reads, in the graph's order within one table.
func WholeRowFactsForTest(ctx context.Context, pool *pgxpool.Pool, incidentID uuid.UUID, tableID string) ([]FlowFacts, error) {
	rows, err := pool.Query(ctx, `SELECT `+flowRowColumnList()+` FROM network_flow_rows
 WHERE incident_id = $1 AND network_flow_table_id = $2
 ORDER BY flow_start_utc, flow_end_utc, source_row_number, network_flow_row_id`, incidentID, tableID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var facts []FlowFacts
	for rows.Next() {
		row, err := scanFlowRow(rows)
		if err != nil {
			return nil, err
		}
		facts = append(facts, row.facts())
	}
	return facts, rows.Err()
}
