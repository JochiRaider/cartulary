package reporting

import (
	"fmt"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

// TestReportingFactsFollowRegistry pins the reporting fact members to the
// registry: the record identity, then one member per registry field named by
// its source column in registry order, then the envelope clocks.
func TestReportingFactsFollowRegistry(t *testing.T) {
	t.Parallel()
	members := []string{"'record_id', p.record_id"}
	for _, column := range policy.SourceColumns() {
		members = append(members, fmt.Sprintf("'%s', p.%s", column, column))
	}
	members = append(members, "'created_at', r.created_at", "'updated_at', r.updated_at")
	want := "jsonb_build_object( " + strings.Join(members, ", ") + " ) FROM parties p"
	if got := strings.Join(strings.Fields(partyReportingFactsSQL), " "); !strings.Contains(got, want) {
		t.Fatalf("reporting facts do not name the registry columns in order:\n got %s\nwant %s", got, want)
	}
}
