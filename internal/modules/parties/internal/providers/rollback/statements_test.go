package rollback

import (
	"fmt"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

// TestRestoreStatementFollowsRegistry pins the restore statement to the
// registry order that RestoreTx binds: field i takes its presence flag from
// $(2i+2) and its value from $(2i+3).
func TestRestoreStatementFollowsRegistry(t *testing.T) {
	columns := policy.SourceColumns()
	assignments := make([]string, 0, len(columns))
	for index, column := range columns {
		assignments = append(assignments, fmt.Sprintf("%s = CASE WHEN $%d THEN $%d::text ELSE %s END", column, 2*index+2, 2*index+3, column))
	}
	want := "UPDATE parties SET " + strings.Join(assignments, ", ") + " WHERE record_id = $1"
	if got := strings.Join(strings.Fields(restorePartySQL), " "); got != want {
		t.Fatalf("restore statement does not follow the registry:\n got %s\nwant %s", got, want)
	}
}
