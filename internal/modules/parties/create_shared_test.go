package parties

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

func TestPartyCreateAdmissionDefaultsAreShared_Unit(t *testing.T) {
	displayName := "Acme"
	partyKind := "organization"
	values, admissionErr := admitCreateValues(map[string]*string{
		"party.display_name": &displayName,
		"party.party_kind":   &partyKind,
	})
	if admissionErr != nil {
		t.Fatalf("admit shared Party create values: %#v", admissionErr)
	}
	if len(values) != len(policy.Fields()) {
		t.Fatalf("admitted Party value count = %d, want %d", len(values), len(policy.Fields()))
	}
	for _, field := range policy.Fields() {
		if field.Required {
			continue
		}
		if _, present := values[field.FieldKey].StoredValue(); present {
			t.Fatalf("omitted optional field %s did not default to null", field.FieldKey)
		}
	}
	if _, admissionErr := admitCreateValues(map[string]*string{
		"party.party_kind": &partyKind,
	}); admissionErr == nil || admissionErr.field != "party.display_name" || admissionErr.reasonCode != mutationreason.MissingRequiredField {
		t.Fatalf("missing required field admission = %#v", admissionErr)
	}
}

func TestPartyImportCreateScalarAdmissionMatrix_Unit(t *testing.T) {
	displayName := "Acme"
	partyKind := "organization"
	values, err := valuesFromImport(map[string]ownerfacade.ImportScalarValue{
		"party.display_name": ownerfacade.NewTextImportScalar(displayName),
		"party.party_kind":   ownerfacade.NewTextImportScalar(partyKind),
		"party.notes":        ownerfacade.NewNullImportScalar(),
	})
	if err != nil {
		t.Fatalf("admit text/null Party import values: %v", err)
	}
	if len(values) != len(policy.Fields()) {
		t.Fatalf("Party import default count = %d, want %d", len(values), len(policy.Fields()))
	}
	if _, present := values["party.notes"].StoredValue(); present {
		t.Fatal("explicit Party import null was not preserved")
	}

	timestamp := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	id := uuid.New()
	for name, malformed := range map[string]ownerfacade.ImportScalarValue{
		"zero":       {},
		"timestamp":  ownerfacade.NewTimestampImportScalar(timestamp),
		"uuid":       ownerfacade.NewUUIDImportScalar(id),
		"number":     ownerfacade.NewNumberImportScalar(1),
		"bool":       ownerfacade.NewBoolImportScalar(true),
		"collection": ownerfacade.NewCollectionTokenImportScalar(ownerfacade.ImportCollectionToken{}),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := valuesFromImport(map[string]ownerfacade.ImportScalarValue{
				"party.display_name": malformed,
				"party.party_kind":   ownerfacade.NewTextImportScalar(partyKind),
			})
			detail, ok := ownerfacade.ImportOwnerCreateErrorDetail(err)
			if !ok {
				t.Fatalf("malformed Party import scalar error = %v", err)
			}
			safe := detail["safe_details"].(map[string]any)
			if safe["reason_code"] != "invalid_text" || safe["field"] != "party.display_name" {
				t.Fatalf("malformed Party import scalar detail = %#v", detail)
			}
		})
	}
}
