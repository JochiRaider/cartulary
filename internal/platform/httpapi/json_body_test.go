package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// TestAdmitJSONBody covers platform JSON request-body admission (Core 01
// REQ-01-715) through a bound operation: a declared body admits exactly one
// duplicate-free JSON object within its byte bound; every malformed class
// receives the operation's declared malformed-body code, the reason it
// declares for that failure class and its static details, with no effect; a
// body over the bound receives the operation's over-bound answer; and an
// operation that declares no JSON body cannot admit one.
func TestAdmitJSONBody(t *testing.T) {
	declared := &JSONBodyDeclaration{ErrorCode: "invalid_fixture_request", ReasonCode: "request_not_object"}
	operations := []ContractOperation{
		fixtureBodyOperation("admitFixture", "/api/v1/fixtures", declared),
		fixtureBodyOperation("admitBoundedFixture", "/api/v1/fixtures/bounded", &JSONBodyDeclaration{ErrorCode: "invalid_fixture_request", MaxBytes: 16}),
		fixtureBodyOperation("admitUndeclaredFixture", "/api/v1/fixtures/undeclared", nil),
		fixtureBodyOperation("queryFixture", "/api/v1/fixtures/query", &JSONBodyDeclaration{ErrorCode: "invalid_fixture_request", ReasonCode: "request_not_object", EmptyBodyObject: true}),
		fixtureBodyOperation("admitClassedFixture", "/api/v1/fixtures/classed", &JSONBodyDeclaration{
			ErrorCode: "invalid_fixture_request", ReasonCode: "request_not_object",
			ClassReasonCodes: map[JSONBodyFailureClass]string{JSONBodyDuplicateMember: "duplicate_object_member", JSONBodyTrailingData: "trailing_value"},
			Details:          map[string]string{"field": "request"}, StrictUnicode: true, MaxBytes: 64,
			OverBound: &JSONBodyOverBound{Status: http.StatusRequestEntityTooLarge, ErrorCode: "request_body_too_large", Details: map[string]string{"scope": "body"}, LimitDetail: "limit_bytes"},
		}),
	}
	registry, err := newRouteRegistry(operations, nil)
	if err != nil {
		t.Fatalf("create registry: %v", err)
	}
	var admitted []map[string]json.RawMessage
	admit := func(writer http.ResponseWriter, request *http.Request) {
		members, apiErr := AdmitJSONBody(request)
		if apiErr != nil {
			WriteAPIError(writer, request, apiErr)
			return
		}
		admitted = append(admitted, members)
		writer.WriteHeader(http.StatusOK)
	}
	mux := http.NewServeMux()
	for _, operation := range operations {
		if err := registry.Bind(mux, "module.fixture", operation.OperationID, admit); err != nil {
			t.Fatalf("bind %s: %v", operation.OperationID, err)
		}
	}
	handler := withRequestID(registry.Handler(mux), nil)
	serve := func(path string, body string) *httptest.ResponseRecorder {
		admitted = nil
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
		return recorder
	}

	t.Run("one object admits its members", func(t *testing.T) {
		recorder := serve("/api/v1/fixtures", ` {"a": 1, "nested": {"b": [true, {"c": null}]}} `)
		if recorder.Code != http.StatusOK || len(admitted) != 1 {
			t.Fatalf("status = %d, admissions = %d: %s", recorder.Code, len(admitted), recorder.Body)
		}
		want := map[string]json.RawMessage{"a": json.RawMessage(`1`), "nested": json.RawMessage(`{"b": [true, {"c": null}]}`)}
		if !reflect.DeepEqual(admitted[0], want) {
			t.Fatalf("members = %q, want %q", admitted[0], want)
		}
	})
	malformed := map[string]string{
		"empty body":              ``,
		"malformed json":          `{"a": }`,
		"unterminated object":     `{"a": 1`,
		"string scalar":           `"a"`,
		"number scalar":           `1`,
		"array":                   `[{"a": 1}]`,
		"top-level null":          `null`,
		"top-level duplicate":     `{"a": 1, "a": 2}`,
		"nested duplicate":        `{"a": {"b": 1, "b": 1}}`,
		"duplicate in array item": `{"a": [{"b": 1, "b": 2}]}`,
		"trailing object":         `{"a": 1} {"b": 2}`,
		"trailing garbage":        `{"a": 1} x`,
	}
	for name, body := range malformed {
		t.Run(name, func(t *testing.T) {
			recorder := serve("/api/v1/fixtures", body)
			requireMalformedJSONBody(t, recorder, "invalid_fixture_request", map[string]any{"reason_code": "request_not_object"})
			if len(admitted) != 0 {
				t.Fatalf("malformed body admitted: %q", admitted)
			}
		})
	}
	t.Run("the handler cannot read a declared JSON body", func(t *testing.T) {
		declaredRead := fixtureBodyOperation("readFixture", "/api/v1/fixtures/read", declared)
		undeclaredRead := fixtureBodyOperation("readUndeclaredFixture", "/api/v1/fixtures/read-undeclared", nil)
		readRegistry, err := newRouteRegistry([]ContractOperation{declaredRead, undeclaredRead}, nil)
		if err != nil {
			t.Fatalf("create registry: %v", err)
		}
		reads := map[string][]byte{}
		var members map[string]json.RawMessage
		readMux := http.NewServeMux()
		for _, operation := range []ContractOperation{declaredRead, undeclaredRead} {
			if err := readRegistry.Bind(readMux, "module.fixture", operation.OperationID, func(writer http.ResponseWriter, request *http.Request) {
				direct, err := io.ReadAll(request.Body)
				if err != nil {
					t.Errorf("%s read: %v", operation.OperationID, err)
				}
				reads[operation.OperationID] = direct
				if operation.JSONBody != nil {
					var apiErr *APIError
					if members, apiErr = AdmitJSONBody(request); apiErr != nil {
						t.Errorf("admit after a direct read: %#v", apiErr)
					}
				}
				writer.WriteHeader(http.StatusOK)
			}); err != nil {
				t.Fatalf("bind %s: %v", operation.OperationID, err)
			}
		}
		readHandler := withRequestID(readRegistry.Handler(readMux), nil)
		for _, path := range []string{"/api/v1/fixtures/read", "/api/v1/fixtures/read-undeclared"} {
			readHandler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"a": 1}`)))
		}
		if len(reads["readFixture"]) != 0 || !reflect.DeepEqual(members, map[string]json.RawMessage{"a": json.RawMessage(`1`)}) {
			t.Fatalf("declared operation: handler read %q, admission gave %q", reads["readFixture"], members)
		}
		if string(reads["readUndeclaredFixture"]) != `{"a": 1}` {
			t.Fatalf("an operation without a JSON body keeps its body for the handler, read %q", reads["readUndeclaredFixture"])
		}
	})
	t.Run("byte bound", func(t *testing.T) {
		if recorder := serve("/api/v1/fixtures/bounded", `{"a":"12345678"}`); recorder.Code != http.StatusOK || len(admitted) != 1 {
			t.Fatalf("16-byte body at the bound: status = %d: %s", recorder.Code, recorder.Body)
		}
		recorder := serve("/api/v1/fixtures/bounded", `{"a":"123456789"}`)
		requireMalformedJSONBody(t, recorder, "invalid_fixture_request", map[string]any{})
		if len(admitted) != 0 {
			t.Fatalf("body over the bound admitted: %q", admitted)
		}
	})
	t.Run("empty body as an empty object", func(t *testing.T) {
		for _, body := range []string{``, " \t\r\n "} {
			if recorder := serve("/api/v1/fixtures/query", body); recorder.Code != http.StatusOK || len(admitted) != 1 || len(admitted[0]) != 0 {
				t.Fatalf("body %q: status = %d, admissions = %q: %s", body, recorder.Code, admitted, recorder.Body)
			}
		}
		for _, body := range []string{`{"a": 1, "a": 2}`, `{} {}`, `null`, "\f"} {
			recorder := serve("/api/v1/fixtures/query", body)
			requireMalformedJSONBody(t, recorder, "invalid_fixture_request", map[string]any{"reason_code": "request_not_object"})
			if len(admitted) != 0 {
				t.Fatalf("body %q admitted: %q", body, admitted)
			}
		}
	})
	t.Run("failure classes", func(t *testing.T) {
		reasons := map[string]string{
			"empty body":                      "request_not_object",
			"truncated array":                 "request_not_object",
			"malformed json":                  "request_not_object",
			"garbage after the object":        "request_not_object",
			"lone surrogate":                  "request_not_object",
			"invalid utf-8":                   "request_not_object",
			"duplicate before the truncation": "duplicate_object_member",
			"nested duplicate":                "duplicate_object_member",
			"trailing object":                 "trailing_value",
			"duplicate then invalid utf-8":    "request_not_object",
			"lone surrogate then duplicate":   "request_not_object",
		}
		bodies := map[string]string{
			"empty body":                      ``,
			"truncated array":                 `[1,`,
			"malformed json":                  `{"a": }`,
			"garbage after the object":        `{"a": 1} x`,
			"lone surrogate":                  `{"a": "\ud800"}`,
			"invalid utf-8":                   "{\"a\": \"\xff\"}",
			"duplicate before the truncation": `{"a": 1, "a": 2,`,
			"nested duplicate":                `{"a": [{"b": 1, "b": 2}]}`,
			"trailing object":                 `{"a": 1} {}`,
			"duplicate then invalid utf-8":    "{\"a\": 1, \"a\": \"\xff\"}",
			"lone surrogate then duplicate":   `{"a": "\udc00", "a": 1}`,
		}
		for name, body := range bodies {
			recorder := serve("/api/v1/fixtures/classed", body)
			requireMalformedJSONBody(t, recorder, "invalid_fixture_request", map[string]any{"field": "request", "reason_code": reasons[name]})
			if len(admitted) != 0 {
				t.Fatalf("%s: body admitted: %q", name, admitted)
			}
		}
		if recorder := serve("/api/v1/fixtures/classed", `{"a": "\ud83d\ude00"}`); recorder.Code != http.StatusOK || len(admitted) != 1 {
			t.Fatalf("paired surrogates: status = %d: %s", recorder.Code, recorder.Body)
		}
		if recorder := serve("/api/v1/fixtures", `{"a": "\ud800"}`); recorder.Code != http.StatusOK || len(admitted) != 1 {
			t.Fatalf("lone surrogate without strict Unicode: status = %d: %s", recorder.Code, recorder.Body)
		}
	})
	t.Run("over-bound answer", func(t *testing.T) {
		atBound := `{"a":"` + strings.Repeat("x", 56) + `"}`
		if recorder := serve("/api/v1/fixtures/classed", atBound); recorder.Code != http.StatusOK || len(admitted) != 1 {
			t.Fatalf("64-byte body at the bound: status = %d: %s", recorder.Code, recorder.Body)
		}
		recorder := serve("/api/v1/fixtures/classed", `{"a":"`+strings.Repeat("x", 57)+`"}`)
		var envelope ErrorEnvelope
		if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil || recorder.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, decode = %v: %s", recorder.Code, err, recorder.Body)
		}
		if envelope.Error.Code != "request_body_too_large" || envelope.Error.Message != overBoundJSONBodyMessage || !reflect.DeepEqual(envelope.Error.Details, map[string]any{"scope": "body", "limit_bytes": float64(64)}) {
			t.Fatalf("envelope = %#v", envelope.Error)
		}
		if len(admitted) != 0 {
			t.Fatalf("body over the bound admitted: %q", admitted)
		}
	})
	t.Run("undeclared operation", func(t *testing.T) {
		recorder := serve("/api/v1/fixtures/undeclared", `{"a": 1}`)
		if recorder.Code != http.StatusInternalServerError || len(admitted) != 0 {
			t.Fatalf("status = %d, admissions = %d: %s", recorder.Code, len(admitted), recorder.Body)
		}
	})
	t.Run("declarations must match the operation", func(t *testing.T) {
		for want, body := range map[string]*JSONBodyDeclaration{
			"does not declare at 400":              {ErrorCode: "fixture_conflict"},
			`unknown malformed-body failure class`: {ErrorCode: "invalid_fixture_request", ClassReasonCodes: map[JSONBodyFailureClass]string{"oversize": "too_big"}},
			"without a byte bound":                 {ErrorCode: "invalid_fixture_request", OverBound: &JSONBodyOverBound{Status: http.StatusRequestEntityTooLarge, ErrorCode: "request_body_too_large"}},
			"does not declare at 413":              {ErrorCode: "invalid_fixture_request", MaxBytes: 8, OverBound: &JSONBodyOverBound{Status: http.StatusRequestEntityTooLarge, ErrorCode: "fixture_conflict"}},
		} {
			if err := validateContractOperation(fixtureBodyOperation("admitFixture", "/api/v1/fixtures", body)); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("validate = %v, want %q", err, want)
			}
		}
	})
}

func fixtureBodyOperation(operationID string, path string, body *JSONBodyDeclaration) ContractOperation {
	return ContractOperation{
		OwnerID:         "module.fixture",
		Method:          http.MethodPost,
		PathTemplate:    path,
		Pattern:         http.MethodPost + " " + path,
		OperationID:     operationID,
		Availability:    BaseOperationAvailability,
		StateChanging:   true,
		SuccessStatuses: []int{http.StatusOK},
		ErrorCodes:      map[int][]string{http.StatusBadRequest: {"invalid_fixture_request"}, http.StatusConflict: {"fixture_conflict"}, http.StatusRequestEntityTooLarge: {"request_body_too_large"}},
		JSONBody:        body,
	}
}

func requireMalformedJSONBody(t *testing.T, recorder *httptest.ResponseRecorder, code string, details map[string]any) {
	t.Helper()
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", recorder.Code, recorder.Body)
	}
	var envelope ErrorEnvelope
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode envelope %q: %v", recorder.Body, err)
	}
	if envelope.Error.Code != code || envelope.Error.Status != http.StatusBadRequest || envelope.Error.Message != malformedJSONBodyMessage || envelope.Error.Retryable {
		t.Fatalf("envelope = %#v, want 400 %s", envelope.Error, code)
	}
	if !reflect.DeepEqual(envelope.Error.Details, details) {
		t.Fatalf("details = %#v, want %#v", envelope.Error.Details, details)
	}
}
