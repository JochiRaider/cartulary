package rollback

import (
	"errors"
	"maps"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// admitPartySource stands in for the snapshot admission that composition
// injects. It holds the field values to the stored-value policy, which is the
// owner's part of that admission.
func admitPartySource(_, source map[string]any) error {
	_, err := policy.AdmitStoredSource(source)
	return err
}

// retainedParty returns a retained value of the record that holds every Party
// field, after edit has changed its source.
func retainedParty(recordID uuid.UUID, edit func(source map[string]any)) map[string]any {
	source := map[string]any{
		"record_id":         recordID.String(),
		"incident_id":       "00000000-0000-4000-8000-0000000000a1",
		"display_name":      "Incident Lead",
		"party_kind":        "person",
		"organization_name": "Example Org",
		"role_title":        "Lead",
		"primary_email":     "Lead@Example.test",
		"timezone_name":     "Etc/UTC",
		"external_ref":      "Directory/Lead",
		"notes":             "first\nsecond",
	}
	if edit != nil {
		edit(source)
	}
	return map[string]any{"record": map[string]any{"record_id": recordID.String()}, "source": source}
}

func requireNotReversible(t *testing.T, what string, err error) {
	t.Helper()
	if !errors.Is(err, rollbackcontract.ErrTargetNotReversible) {
		t.Errorf("%s: error=%v, want not reversible", what, err)
	}
}

func TestPartyRollbackSourceIsComplete(t *testing.T) {
	t.Parallel()
	recordID := uuid.New()
	provider := NewProvider(admitPartySource)
	if err := provider.ValidateRollbackValue(retainedParty(recordID, nil)); err != nil {
		t.Fatalf("a complete source is refused: %v", err)
	}
	if err := provider.ValidateRollbackValue(retainedParty(recordID, func(source map[string]any) {
		for _, field := range policy.Fields() {
			if !field.Required {
				source[field.SourceColumn] = nil
			}
		}
	})); err != nil {
		t.Fatalf("a complete source with every optional field null is refused: %v", err)
	}
	for _, column := range policy.SourceColumns() {
		requireNotReversible(t, "a source without "+column, provider.ValidateRollbackValue(retainedParty(recordID, func(source map[string]any) { delete(source, column) })))
	}
	complete := retainedParty(recordID, nil)
	requireNotReversible(t, "a value without a record", provider.ValidateRollbackValue(map[string]any{"source": complete["source"]}))
	requireNotReversible(t, "a value without a source", provider.ValidateRollbackValue(map[string]any{"record": complete["record"]}))
	requireNotReversible(t, "a row outside a retained value", provider.ValidateRollbackValue(maps.Clone(complete["source"].(map[string]any))))
	requireNotReversible(t, "no value", provider.ValidateRollbackValue(nil))
	// What admission refuses is not restorable, whatever its reason, and a
	// provider without admission restores nothing.
	denied := NewProvider(func(_, _ map[string]any) error { return errors.New("admission refused") })
	requireNotReversible(t, "a value that admission refuses", denied.ValidateRollbackValue(complete))
	requireNotReversible(t, "a provider without admission", NewProvider(nil).ValidateRollbackValue(complete))
}

func TestPartyRollbackEveryFieldUsesGeneratedPolicy(t *testing.T) {
	t.Parallel()
	recordID := uuid.New()
	provider := NewProvider(admitPartySource)
	refuse := func(column string, value any) {
		t.Helper()
		requireNotReversible(t, column, provider.ValidateRollbackValue(retainedParty(recordID, func(source map[string]any) { source[column] = value })))
	}
	for _, field := range policy.Fields() {
		refuse(field.SourceColumn, 42)
		if field.Required {
			refuse(field.SourceColumn, nil)
		}
	}
	refuse("display_name", " Incident Lead ")
	refuse("party_kind", "invalid")
	refuse("primary_email", "not an email")
	refuse("timezone_name", "Etc/Not_A_Zone")
	refuse("notes", "bad\x00control")
}
