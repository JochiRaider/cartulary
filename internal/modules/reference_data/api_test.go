package reference_data

import (
	"bytes"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

func TestRequestValidationNormalizationAndClosedRegistries_Unit(t *testing.T) {
	t.Run("family admission order has no rejected-operation effects", testFamilyAdmissionEffects)
	t.Run("non-list empty query contract", func(t *testing.T) {
		for _, raw := range []string{"", "&", "&&"} {
			if err := validateEmptyAdministrativeQuery(raw); err != nil {
				t.Fatalf("empty parsed query %q: %v", raw, err)
			}
		}
		for _, tc := range []struct{ raw, code, reason string }{
			{"=value", "invalid_reference_pack_request", "unknown_query_member"},
			{"%6cimit=1", "invalid_pagination_request", "pagination_not_supported"},
			{"limit=1&x=%ff", "invalid_reference_pack_request", "malformed_query"},
			{"limit=1&x=%", "invalid_reference_pack_request", "malformed_query"},
		} {
			err := validateEmptyAdministrativeQuery(tc.raw)
			if err == nil || err.Code != tc.code || err.Details["reason_code"] != tc.reason {
				t.Fatalf("query %q: %v", tc.raw, err)
			}
		}
	})
	t.Run("semantic rejection projection", func(t *testing.T) {
		for _, tc := range []struct {
			err    error
			code   string
			status int
		}{
			{&requestRejection{Field: "reason", Reason: "missing_required_field"}, "invalid_reference_pack_request", http.StatusBadRequest},
			{&activationRejection{Reason: "already_active"}, "reference_pack_activation_rejected", http.StatusConflict},
			{&OperationRejection{Reason: "stale_admission_state"}, "reference_pack_operation_rejected", http.StatusConflict},
		} {
			got := coordinatorAPIError(tc.err)
			if got.Code != tc.code || got.Status != tc.status {
				t.Fatalf("semantic projection: %#v", got)
			}
		}
	})
	t.Run("staging rejection classification", testStagingRejectionClassification)
	envelope := httpapi.UploadEnvelope{
		Metadata: map[string]json.RawMessage{
			"client_txn_id": json.RawMessage(`"txn-import"`),
		},
		FileSHA256Hex: "abc123",
	}
	// Omitted and explicit staged_only admit the same request: the policy never
	// reaches admission, whose identity covers only the exact uploaded bytes.
	for _, metadata := range []map[string]json.RawMessage{
		{"client_txn_id": json.RawMessage(`"txn-import"`)},
		{"client_txn_id": json.RawMessage(`"txn-import"`), "activation_policy": json.RawMessage(`"staged_only"`)},
	} {
		admitted := envelope
		admitted.Metadata = metadata
		clientTxnID, apiErr := decodeImportMetadata(admitted)
		if apiErr != nil || clientTxnID != "txn-import" {
			t.Fatalf("staged_only import metadata %v: txn=%q err=%v", metadata, clientTxnID, apiErr)
		}
	}
	for _, tc := range []struct {
		policy, field, reason string
	}{
		{`"activate"`, "activation_policy", "auto_activation_not_supported"},
		{`null`, "activation_policy", "field_not_nullable"},
		{`true`, "activation_policy", "invalid_activation_policy"},
	} {
		rejected := envelope
		rejected.Metadata = map[string]json.RawMessage{
			"client_txn_id":     json.RawMessage(`"txn-import"`),
			"activation_policy": json.RawMessage(tc.policy),
		}
		if _, apiErr := decodeImportMetadata(rejected); apiErr == nil || apiErr.Details["field"] != tc.field || apiErr.Details["reason_code"] != tc.reason {
			t.Fatalf("activation_policy %s rejection = %#v", tc.policy, apiErr)
		}
	}
	unknown := envelope
	unknown.Metadata = map[string]json.RawMessage{"client_txn_id": json.RawMessage(`"txn-import"`), "file_sha256": json.RawMessage(`"abc123"`)}
	if _, apiErr := decodeImportMetadata(unknown); apiErr == nil || apiErr.Details["reason_code"] != "unknown_field" || apiErr.Details["field"] != "request" {
		t.Fatalf("unknown import metadata member = %#v", apiErr)
	}
	t.Run("import media types are an immutable route policy", func(t *testing.T) {
		want := []string{mediaTypeZip, mediaTypeTar, mediaTypeGzip, mediaTypeXGzip, mediaTypeOctetStream}
		first := referencePackFileContentTypes()
		if !slices.Equal(first, want) {
			t.Fatalf("media types = %v, want %v", first, want)
		}
		first[0] = "text/plain"
		if later := referencePackFileContentTypes(); !slices.Equal(later, want) {
			t.Fatalf("caller mutation leaked into the route policy: %v", later)
		}
	})

	action, apiErr := decodeActionRequest(bytes.NewBufferString(`{"client_txn_id":"txn-action","reason":" \r\n "}`), false)
	if apiErr != nil {
		t.Fatalf("DecodeActionRequest: %v", apiErr)
	}
	nullAction, apiErr := decodeActionRequest(bytes.NewBufferString(`{"client_txn_id":"txn-action","reason":null}`), false)
	if apiErr != nil {
		t.Fatalf("DecodeActionRequest null: %v", apiErr)
	}
	omittedAction, apiErr := decodeActionRequest(bytes.NewBufferString(`{"client_txn_id":"txn-action"}`), false)
	if apiErr != nil {
		t.Fatalf("DecodeActionRequest omitted: %v", apiErr)
	}
	for _, admitted := range []ActionRequest{action, nullAction, omittedAction} {
		identity, err := actionRequestIdentity("disable", "type_registry.host", "2", admitted)
		if err != nil {
			t.Fatal(err)
		}
		if want := `{"kind":"disable","pack_key":"type_registry.host","pack_version":"2","request":{"client_txn_id":"txn-action","reason":null}}`; string(identity) != want {
			t.Fatalf("empty, null, and omitted reason must share one identity: %s", identity)
		}
	}
	t.Run("durable request identity is frozen", testDurableRequestIdentity)
	t.Run("persisted identifiers are frozen", testPersistedIdentity)
	t.Run("closed administrative JSON and reason boundaries", func(t *testing.T) {
		for _, body := range []string{`{"client_txn_id":"a","client_txn_id":"b"}`, `{"client_txn_id":"a","reason":"\ud800"}`, `[]`, `null`, `{} {}`} {
			if _, err := decodeActionRequest(strings.NewReader(body), false); err == nil {
				t.Fatalf("invalid JSON admitted: %s", body)
			}
		}
		for _, tc := range []struct {
			reason string
			code   string
		}{
			{"  " + strings.Repeat("e\u0301", 4096) + "  ", ""},
			{strings.Repeat("😀", 4096), ""}, {strings.Repeat("😀", 4097), "reason_too_long"}, {"a\x00b", "invalid_reason"},
			// REQ-01-496: format characters are source data; controls are
			// rejected before trimming, so boundary controls cannot be hidden.
			{"Zoe\u200Cy \U0001F469\u200D\U0001F4BB", ""}, {"\u000Breason", "invalid_reason"}, {"reason\u0085", "invalid_reason"}, {" \u000C ", "invalid_reason"},
		} {
			body, _ := json.Marshal(map[string]any{"client_txn_id": "a", "reason": tc.reason})
			_, err := decodeActionRequest(bytes.NewReader(body), false)
			if (err == nil) != (tc.code == "") || err != nil && err.Details["reason_code"] != tc.code {
				t.Fatalf("reason boundary: %v", err)
			}
		}
		for _, tc := range []struct{ body, code string }{
			{`{"client_txn_id":"a"}`, "missing_required_field"}, {`{"client_txn_id":"a","reason":null}`, "field_not_nullable"}, {`{"client_txn_id":"a","reason":" "}`, "invalid_reason"}, {`{"client_txn_id":"a","reason":false}`, "invalid_reason"},
		} {
			if _, err := decodeActionRequest(strings.NewReader(tc.body), true); err == nil || err.Details["reason_code"] != tc.code {
				t.Fatalf("removal reason: %v", err)
			}
		}
		_, err := decodeActionRequest(strings.NewReader(`{"client_txn_id":"a","hostile-secret":1}`), false)
		if err == nil || err.Details["field"] != "request" {
			t.Fatalf("unknown field leaked: %v", err)
		}
		body := `{"client_txn_id":"a"}`
		if _, err := decodeActionRequest(strings.NewReader(body+strings.Repeat(" ", maxAdministrativeRequestBytes-len(body))), false); err != nil {
			t.Fatal(err)
		}
		if _, err := decodeActionRequest(strings.NewReader(body+strings.Repeat(" ", maxAdministrativeRequestBytes-len(body)+1)), false); err == nil || err.Details["reason_code"] != "request_too_large" {
			t.Fatalf("request byte bound: %v", err)
		}
	})

	// The decoder checks only the selector's wire type; admission normalizes it
	// and owns the empty and key-syntax rejections (request_identity_test.go).
	for _, tc := range []struct {
		body     string
		provided bool
		keys     []string
	}{
		{`{"client_txn_id":"txn-refresh"}`, false, nil},
		{`{"client_txn_id":"txn-refresh","pack_keys":["z","a","z"]}`, true, []string{"z", "a", "z"}},
		{`{"client_txn_id":"txn-refresh","pack_keys":[]}`, true, []string{}},
	} {
		refresh, apiErr := decodeRefreshRequest(strings.NewReader(tc.body))
		if apiErr != nil || refresh.ClientTxnID != "txn-refresh" || refresh.PackKeysProvided != tc.provided || !slices.Equal(refresh.PackKeys, tc.keys) {
			t.Fatalf("refresh %s decoded as %#v, %v", tc.body, refresh, apiErr)
		}
	}
	for _, tc := range []struct{ body, reason string }{
		{`{"client_txn_id":"txn-refresh","pack_keys":null}`, "field_not_nullable"},
		{`{"client_txn_id":"txn-refresh","pack_keys":"type_registry.host"}`, "invalid_pack_keys"},
		{`{"client_txn_id":"txn-refresh","pack_keys":["type_registry.host",1]}`, "invalid_pack_keys"},
		{`{"client_txn_id":"txn-refresh","pack_keys":[null]}`, "invalid_pack_keys"},
	} {
		if _, apiErr := decodeRefreshRequest(strings.NewReader(tc.body)); apiErr == nil || apiErr.Details["field"] != "pack_keys" || apiErr.Details["reason_code"] != tc.reason {
			t.Fatalf("refresh %s rejection = %#v", tc.body, apiErr)
		}
	}

}

func TestSupportReferencePackListQueryUsesSharedListQueryScope(t *testing.T) {
	valid, apiErr := parseReferencePackListScope("search=host+registry&pack_version_state=staged&active=false&limit=50")
	if apiErr != nil {
		t.Fatalf("parse valid reference pack query: %v", apiErr)
	}
	if valid.Scope["search"] != "host registry" ||
		valid.Scope["pack_version_state"] != "staged" ||
		valid.Scope["active"] != "false" {
		t.Fatalf("unexpected reference pack scope: %#v", valid.Scope)
	}

	cases := []struct {
		name       string
		query      string
		code       string
		reasonCode string
	}{
		{
			name:       "unknown member",
			query:      "sort=pack_key",
			code:       "invalid_list_query",
			reasonCode: "unknown_query_member",
		},
		{
			name:       "duplicate member",
			query:      "active=true&active=false",
			code:       "invalid_list_query",
			reasonCode: "duplicate_query_member",
		},
		{
			name:       "invalid state",
			query:      "pack_version_state=available",
			code:       "invalid_list_query",
			reasonCode: "invalid_filter_value",
		},
		{
			name:       "pagination alias",
			query:      "page_size=10",
			code:       "invalid_pagination_request",
			reasonCode: "invalid_limit",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, apiErr := parseReferencePackListScope(tc.query)
			if apiErr == nil || apiErr.Code != tc.code || apiErr.Details["reason_code"] != tc.reasonCode {
				t.Fatalf("unexpected error for %s: %#v", tc.name, apiErr)
			}
		})
	}
}

func TestSupportReferencePackListFilterAppliesSearchAndExactFilters(t *testing.T) {
	source := "https://offline.invalid/reference-packs/host"
	records := []AdministrativeVersion{
		{PackKey: "type_registry.host", PackKind: "type_registry", PackVersion: "2026.04", Condition: "staged", Health: "staged", SourceIdentifier: &source},
		{PackKey: "type_registry.indicator", PackKind: "type_registry", PackVersion: "1", Condition: "verified_available", Health: "verified_available", Active: true},
	}
	scope, err := parseReferencePackListScope("search=type_registry.host+2026.04&pack_version_state=staged&active=false")
	if err != nil {
		t.Fatal(err)
	}
	filtered := filterAdministrativeVersions(records, scope.Scope)
	if len(filtered) != 1 || filtered[0].PackKey != "type_registry.host" {
		t.Fatalf("unexpected filtered records: %#v", filtered)
	}
}
