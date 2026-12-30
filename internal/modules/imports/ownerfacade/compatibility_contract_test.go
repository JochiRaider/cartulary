package ownerfacade

import (
	"errors"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

func TestNormalizeImportScalarUsesCanonicalEmptyValuePolicy(t *testing.T) {
	t.Parallel()

	value, include, err := NormalizeImportScalar(
		"cartulary.view.hosts.v1",
		"host.location",
		"",
		"write_null",
	)
	if err != nil || !include || value.Kind() != ImportScalarNull || !value.IsValid() {
		t.Fatalf("write_null = value %#v include=%v err=%v", value, include, err)
	}

	value, include, err = NormalizeImportScalar(
		"cartulary.view.hosts.v1",
		"host.location",
		"",
		"omit_field",
	)
	if err != nil || include || value.IsValid() {
		t.Fatalf("omit_field = value %#v include=%v err=%v", value, include, err)
	}

	if _, _, err := NormalizeImportScalar(
		"cartulary.view.hosts.v1",
		"host.location",
		"",
		"use_null",
	); err == nil {
		t.Fatal("legacy use_null token unexpectedly accepted")
	}

}

func TestNormalizeImportScalarRejectsNullForNonNullableCreateField(t *testing.T) {
	t.Parallel()

	_, _, err := NormalizeImportScalar(
		"cartulary.view.indicators.v1",
		"indicator.display_value",
		"",
		"write_null",
	)
	var ownerErr *ImportOwnerCreateError
	if !errors.As(err, &ownerErr) ||
		ownerErr.OwnerCode != ImportOwnerCreateValidationFailed ||
		ownerErr.ReasonCode != "field_not_nullable" ||
		ownerErr.Field != "indicator.display_value" ||
		ownerErr.Guard != "clearable" ||
		ownerErr.Retryable {
		t.Fatalf("non-nullable write_null error = %#v", err)
	}
	detail, ok := ImportOwnerCreateErrorDetail(err)
	if !ok {
		t.Fatal("typed owner error did not produce safe detail")
	}
	safeDetails, _ := detail["safe_details"].(map[string]any)
	if safeDetails["reason_code"] != "field_not_nullable" ||
		safeDetails["field"] != "indicator.display_value" ||
		safeDetails["guard"] != "clearable" {
		t.Fatalf("safe detail = %#v", detail)
	}
}

// An imported cell is admitted under the string contract its field declares:
// the same bound, the same refusal of a control code point at an edge, and the
// contract's identifier as the guard that the refusal names.
func TestNormalizeImportScalarAppliesTheDeclaredStringContract(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ viewSchemaID, fieldKey string }{
		{"cartulary.view.evidence.v1", "evidence.title"},
		{"cartulary.view.evidence.v1", "evidence.storage_ref"},
		{"cartulary.view.evidence.v1", "evidence.source_party_text"},
		{"cartulary.view.parties.v1", "party.external_ref"},
		{"cartulary.view.task_requests.v1", "task.external_ticket_ref"},
		{"cartulary.view.decisions.v1", "decision.rationale"},
	} {
		field, known := viewschema.LookupField(test.viewSchemaID, test.fieldKey)
		contract, bound := viewschema.StringContract(field)
		if !known || !bound || contract.IsZero() {
			t.Fatalf("%s declares no registered string contract", test.fieldKey)
		}
		longest := strings.Repeat("é", contract.MaxScalars())
		value, include, err := NormalizeImportScalar(test.viewSchemaID, test.fieldKey, " "+longest+"\u2003", "omit_field")
		if text, ok := value.Text(); err != nil || !include || !ok || text != longest {
			t.Fatalf("%s refused text at its bound after trimming: %v", test.fieldKey, err)
		}
		for name, raw := range map[string]string{
			"over the bound":           longest + "é",
			"control at an edge":       "text\u000b",
			"control in the text":      "te\u0085xt",
			"control and no text":      " \u000b ",
			"bytes that are not UTF-8": "te\xffxt",
		} {
			_, _, err := NormalizeImportScalar(test.viewSchemaID, test.fieldKey, raw, "omit_field")
			var ownerErr *ImportOwnerCreateError
			if !errors.As(err, &ownerErr) || ownerErr.ReasonCode != "invalid_text" || ownerErr.Field != test.fieldKey || ownerErr.Guard != contract.ID() {
				t.Fatalf("%s, %s: error = %#v", test.fieldKey, name, err)
			}
		}
	}
}

func TestPartyMatchConflictDetailIsClosedSortedAndValueFree(t *testing.T) {
	t.Parallel()

	err := NewPartyMatchConflictError(
		"cross_key_exact_match",
		[]string{"party.external_ref", "party.primary_email"},
		errors.New("private source value and storage diagnostic"),
	)
	detail, ok := ImportOwnerCreateErrorDetail(err)
	if !ok {
		t.Fatal("valid Party match conflict did not produce safe detail")
	}
	safeDetails, _ := detail["safe_details"].(map[string]any)
	fields, _ := safeDetails["conflicting_field_keys"].([]string)
	if detail["owner_code"] != ImportOwnerCreateValidationFailed ||
		detail["retryable"] != false ||
		safeDetails["reason_code"] != "party_match_conflict" ||
		safeDetails["party_reason_code"] != "cross_key_exact_match" ||
		len(fields) != 2 || fields[0] != "party.external_ref" || fields[1] != "party.primary_email" {
		t.Fatalf("Party safe detail = %#v", detail)
	}
	if _, leaked := safeDetails["cause"]; leaked {
		t.Fatalf("Party safe detail leaked cause: %#v", detail)
	}

	for _, invalid := range []*ImportOwnerCreateError{
		NewPartyMatchConflictError("unknown", []string{"party.primary_email"}, nil),
		NewPartyMatchConflictError("exact_match_key_claimed", []string{"party.primary_email", "party.external_ref"}, nil),
		NewPartyMatchConflictError("exact_match_key_claimed", []string{"party.primary_email", "party.primary_email"}, nil),
	} {
		if detail, ok := ImportOwnerCreateErrorDetail(invalid); ok || detail != nil {
			t.Fatalf("invalid Party match conflict produced detail: %#v", detail)
		}
	}
}
