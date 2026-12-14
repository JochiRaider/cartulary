package source

import (
	"fmt"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

// TestSourceStatementsFollowRegistry pins every source statement's Party
// column list to the registry, in registry order, because sourceArgs binds
// values positionally in that order.
func TestSourceStatementsFollowRegistry(t *testing.T) {
	columns := policy.SourceColumns()
	if len(sourceArgs(nil)) != len(columns) {
		t.Fatalf("sourceArgs binds %d values for %d registry columns", len(sourceArgs(nil)), len(columns))
	}
	placeholders := make([]string, 0, len(columns)+2)
	assignments := make([]string, 0, len(columns))
	for index := range len(columns) + 2 {
		placeholders = append(placeholders, fmt.Sprintf("$%d", index+1))
	}
	for index, column := range columns {
		assignments = append(assignments, fmt.Sprintf("%s = $%d", column, index+3))
	}
	for _, statement := range []struct {
		name, sql, want string
	}{
		{"insert", insertPartySQL, "INSERT INTO parties ( record_id, incident_id, " + strings.Join(columns, ", ") + " ) VALUES (" + strings.Join(placeholders, ", ") + ")"},
		{"select for update", selectPartiesForUpdateSQL, "SELECT record_id, incident_id, " + strings.Join(columns, ", ") + " FROM parties"},
		{"update", updatePartySQL, "UPDATE parties SET " + strings.Join(assignments, ", ") + " WHERE incident_id = $1 AND record_id = $2"},
	} {
		if got := normalizedSQL(statement.sql); !strings.Contains(got, statement.want) {
			t.Errorf("%s statement does not name the registry columns in order:\n got %s\nwant %s", statement.name, got, statement.want)
		}
	}
}

func normalizedSQL(sql string) string { return strings.Join(strings.Fields(sql), " ") }
