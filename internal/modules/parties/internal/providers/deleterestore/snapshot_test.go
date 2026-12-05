package deleterestore

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

// TestPartySnapshotSourceAdmitsOnlyCanonicalStoredValues holds the snapshot
// validator to the stored-value policy: it accepts canonical values for
// every Party kind and explicit nulls for optional fields, refuses each
// noncanonical value, and never repairs the source it reads.
func TestPartySnapshotSourceAdmitsOnlyCanonicalStoredValues(t *testing.T) {
	record := map[string]any{"record_id": "11111111-1111-4111-8111-111111111111", "incident_id": "22222222-2222-4222-8222-222222222222"}
	base := map[string]any{
		"record_id": record["record_id"], "incident_id": record["incident_id"],
		"display_name": "Café Team", "party_kind": "team", "organization_name": "Acme", "role_title": "Responder",
		"primary_email": "Case.Sensitive@Example.test", "timezone_name": "Etc/UTC", "external_ref": "case/123", "notes": "Line one\n\tLine two",
	}
	if len(base) != len(policy.SourceColumns())+2 {
		t.Fatalf("snapshot fixture has %d columns, want the record identity and %d source columns", len(base), len(policy.SourceColumns()))
	}
	requireUnchanged := func(t *testing.T, source map[string]any, validate func() error) error {
		t.Helper()
		before, err := json.Marshal(source)
		if err != nil {
			t.Fatal(err)
		}
		validationErr := validate()
		after, err := json.Marshal(source)
		if err != nil || string(after) != string(before) {
			t.Fatalf("validation changed the source: %s / %s (%v)", before, after, err)
		}
		return validationErr
	}

	for _, kind := range []string{"person", "team", "organization", "distribution_list", "other"} {
		source := maps.Clone(base)
		source["party_kind"] = kind
		if err := requireUnchanged(t, source, func() error { return ValidateSnapshotSource(record, source) }); err != nil {
			t.Fatalf("valid %s snapshot: %v", kind, err)
		}
	}
	optionalNulls := maps.Clone(base)
	for _, field := range policy.Fields() {
		if !field.Required {
			optionalNulls[field.SourceColumn] = nil
		}
	}
	if err := ValidateSnapshotSource(record, optionalNulls); err != nil {
		t.Fatalf("explicit optional nulls rejected: %v", err)
	}

	for _, test := range []struct{ name, column, value string }{
		{"empty required", "display_name", ""},
		{"display interior control", "display_name", "Café\tTeam"},
		{"display NFC", "display_name", "Café Team"},
		{"unknown kind", "party_kind", "Team"},
		{"organization trim", "organization_name", " Acme "},
		{"role control", "role_title", "Role\x00"},
		{"email syntax", "primary_email", "invalid"},
		{"timezone registry", "timezone_name", "utc"},
		{"external empty", "external_ref", ""},
		{"notes newline", "notes", "Line one\r\nLine two"},
		{"name bound", "display_name", strings.Repeat("a", 4096)},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := maps.Clone(base)
			source[test.column] = test.value
			if err := requireUnchanged(t, source, func() error { return ValidateSnapshotSource(record, source) }); err == nil {
				t.Fatal("invalid stored value accepted")
			}
		})
	}
}
