package networkflow

import (
	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

// SeededRowsPageStatementsForTest returns two rows-page statements over the
// same arguments, both built by the route's statement builder: the baseline,
// one endpoint filter sorted by table identifier, and the seeded request
// (NF-REQ-054g), the same filter sorted by network_flow_table_order, which
// ranks each row by its table's position in the selected scope.
func SeededRowsPageStatementsForTest(incidentID uuid.UUID, tableIDs []string, endpoint string, limit int) (baseline, seeded string, args []any, err error) {
	filters := []queryFilter{{FieldKey: fieldEndpointIP, Op: "eq", Value: endpoint}}
	statement := func(field string) (string, []any, error) {
		fragment, args, err := rowsPageStatement(incidentID, tableIDs, filters, []sortSpec{{FieldKey: field, Direction: "asc"}}, nil, limit)
		return sqlshape.Text(fragment), args, err
	}
	if baseline, args, err = statement("network_flow_table_id"); err != nil {
		return "", "", nil, err
	}
	if seeded, _, err = statement(fieldTableOrder); err != nil {
		return "", "", nil, err
	}
	return baseline, seeded, args, nil
}
