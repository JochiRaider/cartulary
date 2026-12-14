package main

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestExplicitMutationDeclaration(t *testing.T) {
	for _, value := range []any{nil, "false", 0, []any{}, map[string]any{}, false, true} {
		input := map[string]any{"x-cartulary-state-changing": value}
		got, err := stateChangingDeclaration(input)
		want, valid := value.(bool)
		if valid {
			if err != nil || got != want {
				t.Fatalf("boolean declaration: %v %v", got, err)
			}
		} else if err == nil {
			t.Fatalf("invalid declaration admitted: %#v", value)
		}
	}
	if _, err := stateChangingDeclaration(map[string]any{}); err == nil {
		t.Fatal("missing declaration admitted")
	}
	operations := []operation{{OperationID: "preview", Method: "POST", StateChanging: false}, {OperationID: "apply", Method: "POST", StateChanging: true}}
	generated, err := render(catalogMetadata{DocumentVersion: "2.0.0", SHA256: "fixture"}, operations)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(generated, []byte(`OperationID: "preview", Availability: "", StateChanging: false`)) || !bytes.Contains(generated, []byte(`OperationID: "apply", Availability: "", StateChanging: true`)) {
		t.Fatal("render did not preserve explicit same-method semantics")
	}
}

// TestPathParameterProjection covers the S-1089 projection of Core 01
// REQ-01-707 path-parameter declarations: parameters are projected in template
// order from path-item and operation declarations (the operation's wins),
// through parameter and schema components, with the not-found code's declared
// status and fixed details; an incomplete declaration fails generation.
func TestPathParameterProjection(t *testing.T) {
	parameterComponents := map[string]map[string]any{
		"SharedIncident": {"name": "incident_id", "in": "path", "required": true, "schema": map[string]any{"type": "string", "format": "uuid"}, "x-cartulary-not-found-code": "incident_not_found"},
	}
	schemaComponents := map[string]map[string]any{
		"Version": {"type": "string", "pattern": "^v[1-9][0-9]*$"},
	}
	errorCodes := map[int][]string{404: {"incident_not_found", "not_found"}, 409: {"thing_rejected"}}
	pathItem := map[string]any{"parameters": []any{
		map[string]any{"$ref": "#/components/parameters/SharedIncident"},
		map[string]any{"name": "version", "in": "path", "required": true, "schema": map[string]any{"type": "string"}},
	}}
	operationObject := map[string]any{"parameters": []any{
		map[string]any{"name": "version", "in": "path", "required": true, "schema": map[string]any{"$ref": "#/components/schemas/Version"},
			"x-cartulary-not-found-code": "not_found", "x-cartulary-not-found-details": map[string]any{"validation_code": "version_not_found"}},
		map[string]any{"name": "token", "in": "path", "required": true, "schema": map[string]any{"type": "string", "pattern": "^[A-Za-z0-9._~-]+$", "minLength": float64(1), "maxLength": float64(4096)},
			"x-cartulary-not-found-code": "thing_rejected", "x-cartulary-not-found-details": map[string]any{"reason_code": "thing_not_visible"}},
		map[string]any{"name": "limit", "in": "query", "schema": map[string]any{"type": "integer"}},
	}}
	got, err := projectPathParameters("/api/v1/incidents/{incident_id}/things/{token}/versions/{version}", pathItem, operationObject, errorCodes, parameterComponents, schemaComponents)
	if err != nil {
		t.Fatal(err)
	}
	want := []pathParameter{
		{Name: "incident_id", Format: "uuid", NotFoundCode: "incident_not_found", NotFoundStatus: 404},
		{Name: "token", Pattern: "^[A-Za-z0-9._~-]+$", MinLength: 1, MaxLength: 4096, NotFoundCode: "thing_rejected", NotFoundStatus: 409, NotFoundDetails: map[string]string{"reason_code": "thing_not_visible"}},
		{Name: "version", Pattern: "^v[1-9][0-9]*$", NotFoundCode: "not_found", NotFoundStatus: 404, NotFoundDetails: map[string]string{"validation_code": "version_not_found"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("projection = %#v\nwant %#v", got, want)
	}
	generated, err := render(catalogMetadata{DocumentVersion: "2.0.0", SHA256: "fixture"}, []operation{{OperationID: "readThing", Method: "GET", PathParameters: want}, {OperationID: "listThings", Method: "GET"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{
		`PathParameters: []PathParameter{{Name: "incident_id", Format: "uuid", Pattern: "", MinLength: 0, MaxLength: 0, NotFoundCode: "incident_not_found", NotFoundStatus: 404, NotFoundDetails: nil}`,
		`{Name: "token", Format: "", Pattern: "^[A-Za-z0-9._~-]+$", MinLength: 1, MaxLength: 4096, NotFoundCode: "thing_rejected", NotFoundStatus: 409, NotFoundDetails: map[string]string{"reason_code": "thing_not_visible"}}`,
		`OperationID: "listThings", Availability: "", StateChanging: false, SuccessStatuses: []int(nil), ErrorCodes: map[int][]string{}, Security: [][]string(nil), PathParameters: nil}`,
		"type PathParameter struct",
	} {
		if !bytes.Contains(generated, []byte(fragment)) {
			t.Fatalf("generated catalog lacks %q", fragment)
		}
	}
	for _, tc := range []struct {
		name      string
		parameter map[string]any
		wantError string
	}{
		{"missing not-found code", map[string]any{"name": "token", "in": "path", "schema": map[string]any{"type": "string", "format": "uuid"}}, "requires x-cartulary-not-found-code"},
		{"undeclared not-found code", map[string]any{"name": "token", "in": "path", "schema": map[string]any{"type": "string", "format": "uuid"}, "x-cartulary-not-found-code": "ghost_not_found"}, "is not declared by the operation"},
		{"neither format nor pattern", map[string]any{"name": "token", "in": "path", "schema": map[string]any{"type": "string"}, "x-cartulary-not-found-code": "incident_not_found"}, "exactly one of format and pattern"},
		{"empty details", map[string]any{"name": "token", "in": "path", "schema": map[string]any{"type": "string", "format": "uuid"}, "x-cartulary-not-found-code": "incident_not_found", "x-cartulary-not-found-details": map[string]any{}}, "must be a non-empty object"},
		{"fractional bound", map[string]any{"name": "token", "in": "path", "schema": map[string]any{"type": "string", "pattern": "^a$", "maxLength": 1.5}, "x-cartulary-not-found-code": "incident_not_found"}, "must be a non-negative integer"},
		{"missing declaration", map[string]any{"name": "other", "in": "path", "schema": map[string]any{"type": "string", "format": "uuid"}, "x-cartulary-not-found-code": "incident_not_found"}, `"token" has no declaration`},
	} {
		_, err := projectPathParameters("/api/v1/things/{token}", nil, map[string]any{"parameters": []any{tc.parameter}}, errorCodes, parameterComponents, schemaComponents)
		if err == nil || !strings.Contains(err.Error(), tc.wantError) {
			t.Errorf("%s: error = %v, want substring %q", tc.name, err, tc.wantError)
		}
	}
	if _, err := projectPathParameters("/api/v1/incidents/{incident_id}", map[string]any{"parameters": []any{map[string]any{"$ref": "#/components/parameters/Missing"}}}, nil, errorCodes, parameterComponents, schemaComponents); err == nil || !strings.Contains(err.Error(), "unknown component") {
		t.Errorf("unknown parameter component: error = %v", err)
	}
}

// TestRequestBodyProjection covers the projection of Core 01 REQ-01-715 JSON
// request-body declarations: a requestBody's x-cartulary-json-body projects
// its malformed-body codes and byte bound, an operation without one projects
// nil, and an incomplete or inconsistent declaration fails generation.
func TestRequestBodyProjection(t *testing.T) {
	errorCodes := map[int][]string{400: {"invalid_rollback_request"}, 409: {"thing_rejected"}, 413: {"request_body_too_large"}}
	withDeclaration := func(declaration any) map[string]any {
		return map[string]any{"requestBody": map[string]any{
			"required":              true,
			"content":               map[string]any{"application/json": map[string]any{}},
			"x-cartulary-json-body": declaration,
		}}
	}
	got, err := projectRequestBody(withDeclaration(map[string]any{"malformed_error_code": "invalid_rollback_request", "malformed_reason_code": "request_not_object", "max_bytes": float64(65536)}), errorCodes)
	if err != nil {
		t.Fatal(err)
	}
	want := &requestBody{ErrorCode: "invalid_rollback_request", ReasonCode: "request_not_object", MaxBytes: 65536}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("projection = %#v, want %#v", got, want)
	}
	for name, operationObject := range map[string]map[string]any{
		"no body":               {},
		"undeclared form body":  {"requestBody": map[string]any{"content": map[string]any{"application/x-www-form-urlencoded": map[string]any{}}}},
		"undeclared octet body": {"requestBody": map[string]any{"content": map[string]any{"application/octet-stream": map[string]any{}}}},
	} {
		if got, err := projectRequestBody(operationObject, errorCodes); err != nil || got != nil {
			t.Fatalf("%s: projection = %#v, %v; want none", name, got, err)
		}
	}
	if got, err := projectRequestBody(withDeclaration(map[string]any{"malformed_error_code": "invalid_rollback_request"}), errorCodes); err != nil || !reflect.DeepEqual(got, &requestBody{ErrorCode: "invalid_rollback_request"}) {
		t.Fatalf("code-only projection = %#v, %v", got, err)
	}
	if got, err := projectRequestBody(withDeclaration(map[string]any{"malformed_error_code": "invalid_rollback_request", "empty_body_object": true}), errorCodes); err != nil || !reflect.DeepEqual(got, &requestBody{ErrorCode: "invalid_rollback_request", EmptyBodyObject: true}) {
		t.Fatalf("empty-body projection = %#v, %v", got, err)
	}
	full := map[string]any{
		"malformed_error_code":  "invalid_rollback_request",
		"malformed_reason_code": "request_not_object",
		"class_reason_codes":    map[string]any{"duplicate_member": "duplicate_object_member"},
		"details":               map[string]any{"field": "request", "expected_contract": nil, "actual_kind": nil},
		"strict_unicode":        true,
		"max_bytes":             float64(262144),
		"over_bound":            map[string]any{"status": float64(413), "error_code": "request_body_too_large", "details": map[string]any{"scope": "body"}, "limit_detail": "limit_bytes"},
	}
	wantFull := &requestBody{
		ErrorCode: "invalid_rollback_request", ReasonCode: "request_not_object",
		ClassReasonCodes: map[string]string{"duplicate_member": "duplicate_object_member"},
		Details:          map[string]string{"field": "request"}, NullDetails: []string{"actual_kind", "expected_contract"}, StrictUnicode: true, MaxBytes: 262144,
		OverBound: &requestBodyOverBound{Status: 413, ErrorCode: "request_body_too_large", Details: map[string]string{"scope": "body"}, LimitDetail: "limit_bytes"},
	}
	if got, err := projectRequestBody(withDeclaration(full), errorCodes); err != nil || !reflect.DeepEqual(got, wantFull) {
		t.Fatalf("full projection = %#v, %v", got, err)
	}
	with := func(member string, value any) map[string]any {
		declaration := map[string]any{"malformed_error_code": "invalid_rollback_request", "max_bytes": float64(16)}
		declaration[member] = value
		return withDeclaration(declaration)
	}
	for _, tc := range []struct {
		name            string
		operationObject map[string]any
		wantError       string
	}{
		{"non-object declaration", withDeclaration("invalid_rollback_request"), "must be an object"},
		{"missing error code", withDeclaration(map[string]any{"malformed_reason_code": "request_not_object"}), "requires a non-empty malformed_error_code"},
		{"error code not declared at 400", withDeclaration(map[string]any{"malformed_error_code": "thing_rejected"}), "is not declared by the operation at 400"},
		{"empty reason code", withDeclaration(map[string]any{"malformed_error_code": "invalid_rollback_request", "malformed_reason_code": ""}), "malformed_reason_code must be a non-empty string"},
		{"fractional bound", withDeclaration(map[string]any{"malformed_error_code": "invalid_rollback_request", "max_bytes": 1.5}), "max_bytes must be a positive integer"},
		{"zero bound", withDeclaration(map[string]any{"malformed_error_code": "invalid_rollback_request", "max_bytes": float64(0)}), "max_bytes must be a positive integer"},
		{"unknown member", withDeclaration(map[string]any{"malformed_error_code": "invalid_rollback_request", "empty_body": "object"}), `unknown member "empty_body"`},
		{"non-boolean empty body", withDeclaration(map[string]any{"malformed_error_code": "invalid_rollback_request", "empty_body_object": "true"}), "empty_body_object must be a boolean"},
		{"non-boolean strict unicode", with("strict_unicode", "yes"), "strict_unicode must be a boolean"},
		{"unknown class", with("class_reason_codes", map[string]any{"oversize": "too_big"}), `unknown class "oversize"`},
		{"empty class reason", with("class_reason_codes", map[string]any{"malformed": ""}), "members must be non-empty strings"},
		{"empty details", with("details", map[string]any{}), "details must be a non-empty object"},
		{"non-string detail", with("details", map[string]any{"limit": float64(1)}), "members must be non-empty strings or null"},
		{"empty string detail", with("details", map[string]any{"field": ""}), "members must be non-empty strings or null"},
		{"detail named reason_code", with("details", map[string]any{"reason_code": "x"}), "must not name reason_code"},
		{"null detail named reason_code", with("details", map[string]any{"reason_code": nil}), "must not name reason_code"},
		{"over bound without bound", withDeclaration(map[string]any{"malformed_error_code": "invalid_rollback_request", "over_bound": map[string]any{"status": float64(400), "error_code": "invalid_rollback_request"}}), "over_bound requires max_bytes"},
		{"over bound status", with("over_bound", map[string]any{"status": float64(409), "error_code": "thing_rejected"}), "over_bound status must be 400 or 413"},
		{"over bound code not declared", with("over_bound", map[string]any{"status": float64(413), "error_code": "invalid_rollback_request"}), "is not declared by the operation at 413"},
		{"over bound unknown member", with("over_bound", map[string]any{"status": float64(400), "error_code": "invalid_rollback_request", "limit": "x"}), `over_bound has unknown member "limit"`},
		{"over bound empty reason", with("over_bound", map[string]any{"status": float64(400), "error_code": "invalid_rollback_request", "reason_code": ""}), "over_bound reason_code must be a non-empty string"},
		{"limit detail collides", with("over_bound", map[string]any{"status": float64(400), "error_code": "invalid_rollback_request", "details": map[string]any{"limit_bytes": "x"}, "limit_detail": "limit_bytes"}), "limit_detail must name"},
		{"non-json body", map[string]any{"requestBody": map[string]any{
			"content":               map[string]any{"multipart/form-data": map[string]any{}},
			"x-cartulary-json-body": map[string]any{"malformed_error_code": "invalid_rollback_request"},
		}}, "requires an application/json request body"},
		{"undeclared json body", map[string]any{"requestBody": map[string]any{
			"content": map[string]any{"application/json": map[string]any{}},
		}}, "an application/json request body requires x-cartulary-json-body"},
	} {
		if _, err := projectRequestBody(tc.operationObject, errorCodes); err == nil || !strings.Contains(err.Error(), tc.wantError) {
			t.Errorf("%s: error = %v, want substring %q", tc.name, err, tc.wantError)
		}
	}
	generated, err := render(catalogMetadata{DocumentVersion: "2.0.0", SHA256: "fixture"}, []operation{{OperationID: "rollbackThing", Method: "POST", RequestBody: want}, {OperationID: "createThing", Method: "POST", RequestBody: wantFull}, {OperationID: "readThing", Method: "GET"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{
		`PathParameters: nil, RequestBody: &RequestBody{ErrorCode: "invalid_rollback_request", ReasonCode: "request_not_object", ClassReasonCodes: nil, Details: nil, NullDetails: nil, StrictUnicode: false, MaxBytes: 65536, OverBound: nil, EmptyBodyObject: false}}`,
		`RequestBody: &RequestBody{ErrorCode: "invalid_rollback_request", ReasonCode: "request_not_object", ClassReasonCodes: map[string]string{"duplicate_member": "duplicate_object_member"}, Details: map[string]string{"field": "request"}, NullDetails: []string{"actual_kind", "expected_contract"}, StrictUnicode: true, MaxBytes: 262144, OverBound: &RequestBodyOverBound{Status: 413, ErrorCode: "request_body_too_large", ReasonCode: "", Details: map[string]string{"scope": "body"}, LimitDetail: "limit_bytes"}, EmptyBodyObject: false}}`,
		"copied.OverBound = &bound",
		`OperationID: "readThing", Availability: "", StateChanging: false, SuccessStatuses: []int(nil), ErrorCodes: map[int][]string{}, Security: [][]string(nil), PathParameters: nil}`,
		"type RequestBody struct",
		"result[index].RequestBody = &copied",
	} {
		if !bytes.Contains(generated, []byte(fragment)) {
			t.Fatalf("generated catalog lacks %q", fragment)
		}
	}
}
