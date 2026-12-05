package parties_test

import (
	"slices"
	"testing"

	"github.com/JochiRaider/cartulary/internal/gen/partypolicy"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// TestPartySourceColumnsFollowRegistry_Integration holds the current
// parties table to the generated Party registry: its columns are the record
// identity plus exactly one source column per registry field. Clocks and
// actors belong to the Records envelope, so a duplicate clock column fails
// here, as does a registry field without a column or a column outside the
// registry.
func TestPartySourceColumnsFollowRegistry_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "parties-source-columns")
	rows, err := db.Query(t.Context(), `
SELECT attname
  FROM pg_catalog.pg_attribute
 WHERE attrelid = 'public.parties'::regclass
   AND attnum > 0
   AND NOT attisdropped`)
	if err != nil {
		t.Fatalf("list parties columns: %v", err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var column string
		if err := rows.Scan(&column); err != nil {
			t.Fatalf("scan parties column: %v", err)
		}
		got = append(got, column)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("list parties columns: %v", err)
	}

	want := []string{"record_id", "incident_id"}
	for _, fieldKey := range partypolicy.FieldKeys() {
		field, ok := partypolicy.LookupField(fieldKey)
		if !ok || field.SourceColumn == "" {
			t.Fatalf("registry field %s has no source column", fieldKey)
		}
		want = append(want, field.SourceColumn)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("parties columns differ from the registry:\n got %v\nwant %v", got, want)
	}
}
