package rollback

import (
	"fmt"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

// TestRestoreStatementFollowsRegistry pins the restore statement to the
// registry order that RestoreRowsTx binds: field i takes its value from array
// $(i+2), whatever that value is.
func TestRestoreStatementFollowsRegistry(t *testing.T) {
	columns := policy.SourceColumns()
	assignments := make([]string, 0, len(columns))
	arrays := []string{"$1::uuid[]"}
	names := []string{"record_id"}
	for index, column := range columns {
		assignments = append(assignments, fmt.Sprintf("%s = v.%s", column, column))
		arrays = append(arrays, fmt.Sprintf("$%d::text[]", index+2))
		names = append(names, column)
	}
	want := "UPDATE parties p SET " + strings.Join(assignments, ", ") + " FROM unnest(" + strings.Join(arrays, ", ") + ") AS v(" + strings.Join(names, ", ") + ") WHERE p.record_id = v.record_id"
	if got := strings.Join(strings.Fields(restorePartySQL), " "); got != want {
		t.Fatalf("restore statement does not follow the registry:\n got %s\nwant %s", got, want)
	}
}
