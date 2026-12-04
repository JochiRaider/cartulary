package networkflow

import (
	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

// SeededRowsPageStatementsForTest returns two statements over the same
// arguments: the rows page a Network Analysis entry seed requests today
// (NF-REQ-054g: one endpoint filter and the table-identifier sort), and the
// workspace-ordered candidate, which orders each row by its table's position
// in the selected scope and keeps the table-identifier bound the current
// statement has. The candidate is what the W-13 plan measurement compares; it
// is not a request the route admits.
func SeededRowsPageStatementsForTest(incidentID uuid.UUID, tableIDs []string, endpoint string, limit int) (current, candidate string, args []any, err error) {
	filters := []queryFilter{{FieldKey: fieldEndpointIP, Op: "eq", Value: endpoint}}
	statement, args, err := rowsPageStatement(incidentID, tableIDs, filters, []sortSpec{{FieldKey: "network_flow_table_id", Direction: "asc"}}, nil, limit)
	if err != nil {
		return "", "", nil, err
	}
	candidateArgs := []any{incidentID, tableIDs}
	// The join alone leaves the table identifiers out of the index condition
	// and reads the whole incident; the explicit bound keeps the current
	// access path.
	where := []sqlshape.Fragment{sqlshape.Literal("network_flow_table_id = ANY($2::text[])")}
	for _, filter := range filters {
		clause, err := appendRowFilterSQL(filter, &candidateArgs)
		if err != nil {
			return "", "", nil, err
		}
		where = append(where, clause)
	}
	order := []sqlshape.Fragment{sqlshape.Literal("selected.table_rank ASC")}
	for _, spec := range effectiveSort(nil) {
		expression, _ := rowSQLExpression(spec.FieldKey)
		order = append(order, sqlshape.Format("%s ASC NULLS LAST", expression))
	}
	candidateArgs = append(candidateArgs, limit+1)
	ranked := sqlshape.Format(`SELECT %s FROM unnest($2::text[]) WITH ORDINALITY AS selected(selected_table_id, table_rank) JOIN network_flow_rows ON incident_id = $1 AND network_flow_table_id = selected.selected_table_id WHERE %s ORDER BY %s LIMIT %s`,
		sqlshape.Literal(flowRowColumnList()), sqlshape.Join(where, sqlshape.Literal("AND")), sqlshape.Join(order, sqlshape.Literal(",")), sqlshape.Parameter(len(candidateArgs)))
	return sqlshape.Text(statement), sqlshape.Text(ranked), args, nil
}
