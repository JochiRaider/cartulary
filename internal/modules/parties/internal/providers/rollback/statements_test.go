package rollback

import (
	"fmt"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

// TestRestoreStatementFollowsRegistry pins the restore statement to the
// registry order that RestoreRowsTx binds: field i takes its presence flag
// from array $(2i+2) and its value from array $(2i+3).
func TestRestoreStatementFollowsRegistry(t *testing.T) {
	columns := policy.SourceColumns()
	assignments := make([]string, 0, len(columns))
	arrays := []string{"$1::uuid[]"}
	names := []string{"record_id"}
	for index, column := range columns {
		assignments = append(assignments, fmt.Sprintf("%s = CASE WHEN v.has_%s THEN v.%s ELSE p.%s END", column, column, column, column))
		arrays = append(arrays, fmt.Sprintf("$%d::boolean[]", 2*index+2), fmt.Sprintf("$%d::text[]", 2*index+3))
		names = append(names, "has_"+column, column)
	}
	want := "UPDATE parties p SET " + strings.Join(assignments, ", ") + " FROM unnest(" + strings.Join(arrays, ", ") + ") AS v(" + strings.Join(names, ", ") + ") WHERE p.record_id = v.record_id"
	if got := strings.Join(strings.Fields(restorePartySQL), " "); got != want {
		t.Fatalf("restore statement does not follow the registry:\n got %s\nwant %s", got, want)
	}
}
