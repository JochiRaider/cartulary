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
// REQ-01-715, REQ-01-716 and REQ-01-724) through a bound operation: a declared
// body admits exactly one duplicate-free JSON object within its byte bound;
// every malformed class receives the operation's declared malformed-body code,
// the reason it declares for that failure class and its static details, with
// no effect; a body over the bound receives 413 request_body_too_large with
// the bound as its only detail, before any malformed class and from no more
// than the bound plus one bytes; a request without the JSON media type
// receives 415 unsupported_media_type with empty details, before the bound and
// without a byte of its body read; and an operation that declares no JSON body
// cannot admit one.
func TestAdmitJSONBody(t *testing.T) {
	declared := &JSONBodyDeclaration{ErrorCode: "invalid_fixture_request", ReasonCode: "request_not_object", MaxBytes: 4096}
	operations := []ContractOperation{
		fixtureBodyOperation("admitFixture", "/api/v1/fixtures", declared),
		fixtureBodyOperation("admitBoundedFixture", "/api/v1/fixtures/bounded", &JSONBodyDeclaration{ErrorCode: "invalid_fixture_request", MaxBytes: 16}),
		fixtureBodyOperation("admitUndeclaredFixture", "/api/v1/fixtures/undeclared", nil),
		fixtureBodyOperation("queryFixture", "/api/v1/fixtures/query", &JSONBodyDeclaration{ErrorCode: "invalid_fixture_request", ReasonCode: "request_not_object", MaxBytes: 4096, EmptyBodyObject: true}),
		fixtureBodyOperation("admitClassedFixture", "/api/v1/fixtures/classed", &JSONBodyDeclaration{
			ErrorCode: "invalid_fixture_request", ReasonCode: "request_not_object",
			ClassReasonCodes: map[JSONBodyFailureClass]string{JSONBodyDuplicateMember: "duplicate_object_member", JSONBodyTrailingData: "trailing_value"},
			Details:          map[string]string{"field": "request"}, StrictUnicode: true, MaxBytes: 64,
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
		handler.ServeHTTP(recorder, jsonFixtureRequest(path, strings.NewReader(body)))
		return recorder
	}
	// send serves a body through a reader that counts what admission takes
	// from it, with the given declared length (-1 is unknown) and, when any
	// is given, those Content-Type lines in place of the JSON one.
	send := func(path string, body io.Reader, contentLength int64, mediaTypes ...string) (*httptest.ResponseRecorder, *countingReader) {
		admitted = nil
		counted := &countingReader{reader: body}
		request := jsonFixtureRequest(path, counted)
		request.ContentLength = contentLength
		if len(mediaTypes) > 0 {
			request.Header["Content-Type"] = mediaTypes
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder, counted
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
			readHandler.ServeHTTP(httptest.NewRecorder(), jsonFixtureRequest(path, strings.NewReader(`{"a": 1}`)))
		}
		if len(reads["readFixture"]) != 0 || !reflect.DeepEqual(members, map[string]json.RawMessage{"a": json.RawMessage(`1`)}) {
			t.Fatalf("declared operation: handler read %q, admission gave %q", reads["readFixture"], members)
		}
		if string(reads["readUndeclaredFixture"]) != `{"a": 1}` {
			t.Fatalf("an operation without a JSON body keeps its body for the handler, read %q", reads["readUndeclaredFixture"])
		}
	})
	t.Run("byte bound", func(t *testing.T) {
		requireOverBound := func(t *testing.T, recorder *httptest.ResponseRecorder, limit int) {
			t.Helper()
			var envelope ErrorEnvelope
			if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil || recorder.Code != http.StatusRequestEntityTooLarge {
				t.Fatalf("status = %d, decode = %v: %s", recorder.Code, err, recorder.Body)
			}
			if envelope.Error.Code != "request_body_too_large" || envelope.Error.Status != http.StatusRequestEntityTooLarge || envelope.Error.Message != overBoundJSONBodyMessage || envelope.Error.Retryable ||
				!reflect.DeepEqual(envelope.Error.Details, map[string]any{"limit_bytes": float64(limit)}) {
				t.Fatalf("envelope = %#v, want 413 request_body_too_large with only limit_bytes %d", envelope.Error, limit)
			}
			if len(admitted) != 0 {
				t.Fatalf("body over the bound admitted: %q", admitted)
			}
		}
		if recorder := serve("/api/v1/fixtures/bounded", `{"a":"12345678"}`); recorder.Code != http.StatusOK || len(admitted) != 1 {
			t.Fatalf("16-byte body at the bound: status = %d: %s", recorder.Code, recorder.Body)
		}
		if recorder := serve("/api/v1/fixtures/bounded", `{"a":1}`+strings.Repeat(" ", 9)); recorder.Code != http.StatusOK || len(admitted) != 1 {
			t.Fatalf("body padded with whitespace to the bound: status = %d: %s", recorder.Code, recorder.Body)
		}
		requireOverBound(t, serve("/api/v1/fixtures/bounded", `{"a":"123456789"}`), 16)
		requireOverBound(t, serve("/api/v1/fixtures/bounded", `{"a":1}`+strings.Repeat(" ", 10)), 16)
		// The bound is each operation's own, and its excess is answered the
		// same way whatever else the operation declares.
		atBound := `{"a":"` + strings.Repeat("x", 56) + `"}`
		if recorder := serve("/api/v1/fixtures/classed", atBound); recorder.Code != http.StatusOK || len(admitted) != 1 {
			t.Fatalf("64-byte body at the bound: status = %d: %s", recorder.Code, recorder.Body)
		}
		requireOverBound(t, serve("/api/v1/fixtures/classed", `{"a":"`+strings.Repeat("x", 57)+`"}`), 64)
		// The excess precedes every malformed-body class.
		for name, body := range map[string]string{
			"not an object":    `[` + strings.Repeat("1,", 40) + `1]`,
			"malformed json":   `{"a": }` + strings.Repeat("x", 80),
			"duplicate member": `{"a": 1, "a": 2, "b": "` + strings.Repeat("x", 60) + `"}`,
			"trailing data":    `{"a": 1} ` + strings.Repeat("{}", 40),
			"invalid utf-8":    "{\"a\": \"\xff" + strings.Repeat("x", 80) + "\"}",
		} {
			t.Run(name, func(t *testing.T) {
				requireOverBound(t, serve("/api/v1/fixtures/classed", body), 64)
			})
		}
		t.Run("a declared length over the bound is refused unread", func(t *testing.T) {
			recorder, counted := send("/api/v1/fixtures/bounded", strings.NewReader(`{"a":"123456789"}`), 17)
			requireOverBound(t, recorder, 16)
			if counted.read != 0 {
				t.Fatalf("admission read %d bytes of a body whose declared length exceeds the bound", counted.read)
			}
		})
		t.Run("an undeclared length is read to one byte over the bound", func(t *testing.T) {
			recorder, counted := send("/api/v1/fixtures/bounded", strings.NewReader(`{"a":"`+strings.Repeat("x", 1<<20)+`"}`), -1)
			requireOverBound(t, recorder, 16)
			if counted.read != 17 {
				t.Fatalf("admission read %d bytes, want the bound plus one, 17", counted.read)
			}
		})
		t.Run("a body longer than its declared length is still bounded", func(t *testing.T) {
			recorder, counted := send("/api/v1/fixtures/bounded", strings.NewReader(`{"a":"`+strings.Repeat("x", 1<<20)+`"}`), 8)
			requireOverBound(t, recorder, 16)
			if counted.read != 17 {
				t.Fatalf("admission read %d bytes, want the bound plus one, 17", counted.read)
			}
		})
		t.Run("a read that fails one byte over the bound is the excess, not a malformed body", func(t *testing.T) {
			recorder, _ := send("/api/v1/fixtures/bounded", &failingReader{data: `{"a":"123456789"}`}, -1)
			requireOverBound(t, recorder, 16)
		})
		t.Run("a read failure within the bound is a malformed body", func(t *testing.T) {
			recorder, _ := send("/api/v1/fixtures/bounded", &failingReader{data: `{"a":1`}, -1)
			requireMalformedJSONBody(t, recorder, "invalid_fixture_request", map[string]any{})
			if len(admitted) != 0 {
				t.Fatalf("unreadable body admitted: %q", admitted)
			}
		})
		t.Run("an undeclared length at the bound is admitted", func(t *testing.T) {
			recorder, counted := send("/api/v1/fixtures/bounded", strings.NewReader(`{"a":"12345678"}`), -1)
			if recorder.Code != http.StatusOK || len(admitted) != 1 || counted.read != 16 {
				t.Fatalf("status = %d, admissions = %d, read = %d: %s", recorder.Code, len(admitted), counted.read, recorder.Body)
			}
		})
	})
	t.Run("media type", func(t *testing.T) {
		const valid = `{"a":1}`
		for _, mediaType := range []string{
			"application/json", "Application/JSON", "application/json;", "application/json; charset=utf-8",
			"application/json;Charset=UTF-8", `application/json; charset="utf-8"`,
		} {
			t.Run("admits "+mediaType, func(t *testing.T) {
				if recorder, _ := send("/api/v1/fixtures", strings.NewReader(valid), int64(len(valid)), mediaType); recorder.Code != http.StatusOK || len(admitted) != 1 {
					t.Fatalf("status = %d, admissions = %d: %s", recorder.Code, len(admitted), recorder.Body)
				}
			})
		}
		refused := map[string][]string{
			"absent":                         nil,
			"empty":                          {""},
			"repeated":                       {"application/json", "application/json"},
			"repeated with another type":     {"application/json", "text/plain"},
			"two types in one line":          {"application/json, application/json"},
			"unparseable":                    {"application/json; charset"},
			"another type":                   {"text/plain"},
			"another JSON type":              {"application/problem+json"},
			"a form":                         {"application/x-www-form-urlencoded"},
			"another charset":                {"application/json; charset=iso-8859-1"},
			"another parameter":              {"application/json; profile=fixture"},
			"another parameter with charset": {"application/json; charset=utf-8; profile=fixture"},
		}
		// Each body would be admitted or be refused by a later check, and
		// none is read.
		bodies := map[string]struct {
			path, body string
		}{
			"a valid body":              {"/api/v1/fixtures", valid},
			"an empty body":             {"/api/v1/fixtures", ``},
			"a malformed body":          {"/api/v1/fixtures/classed", `{"a": 1, "a": 2}`},
			"a body over the bound":     {"/api/v1/fixtures/bounded", `{"a":"123456789"}`},
			"a view query with a body":  {"/api/v1/fixtures/query", valid},
			"a view query over a bound": {"/api/v1/fixtures/query", `{"a":"` + strings.Repeat("x", 4096) + `"}`},
		}
		for name, mediaTypes := range refused {
			for label, target := range bodies {
				t.Run(name+" with "+label, func(t *testing.T) {
					body := &countingReader{reader: strings.NewReader(target.body)}
					admitted = nil
					request := httptest.NewRequest(http.MethodPost, target.path, body)
					request.ContentLength = int64(len(target.body))
					request.Header["Content-Type"] = mediaTypes
					recorder := httptest.NewRecorder()
					handler.ServeHTTP(recorder, request)
					requireUnsupportedMediaType(t, recorder)
					if len(admitted) != 0 || body.read != 0 {
						t.Fatalf("admissions = %q after %d body bytes read, want none", admitted, body.read)
					}
				})
			}
		}
		// A view query without one body byte needs no media type; the first
		// byte, even whitespace, makes the header required.
		withoutHeader := func(body string, contentLength int64) (*httptest.ResponseRecorder, *countingReader) {
			admitted = nil
			counted := &countingReader{reader: strings.NewReader(body)}
			request := httptest.NewRequest(http.MethodPost, "/api/v1/fixtures/query", counted)
			request.ContentLength = contentLength
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			return recorder, counted
		}
		for name, contentLength := range map[string]int64{"declared": 0, "undeclared": -1} {
			t.Run("a view query without a body, length "+name, func(t *testing.T) {
				if recorder, _ := withoutHeader("", contentLength); recorder.Code != http.StatusOK || len(admitted) != 1 || len(admitted[0]) != 0 {
					t.Fatalf("status = %d, admissions = %q: %s", recorder.Code, admitted, recorder.Body)
				}
			})
		}
		t.Run("a view query with whitespace, length undeclared", func(t *testing.T) {
			recorder, counted := withoutHeader("  ", -1)
			requireUnsupportedMediaType(t, recorder)
			if len(admitted) != 0 || counted.read > 1 {
				t.Fatalf("admissions = %q after %d body bytes read, want none and at most 1", admitted, counted.read)
			}
		})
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
	t.Run("undeclared operation", func(t *testing.T) {
		recorder := serve("/api/v1/fixtures/undeclared", `{"a": 1}`)
		if recorder.Code != http.StatusInternalServerError || len(admitted) != 0 {
			t.Fatalf("status = %d, admissions = %d: %s", recorder.Code, len(admitted), recorder.Body)
		}
	})
	t.Run("declarations must match the operation", func(t *testing.T) {
		for want, body := range map[string]*JSONBodyDeclaration{
			"does not declare at 400":              {ErrorCode: "fixture_conflict", MaxBytes: 8},
			`unknown malformed-body failure class`: {ErrorCode: "invalid_fixture_request", MaxBytes: 8, ClassReasonCodes: map[JSONBodyFailureClass]string{"oversize": "too_big"}},
			"without a byte bound":                 {ErrorCode: "invalid_fixture_request"},
		} {
			if err := validateContractOperation(fixtureBodyOperation("admitFixture", "/api/v1/fixtures", body)); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("validate = %v, want %q", err, want)
			}
		}
		// An operation whose codes REQ-01-702 governs declares the over-bound
		// answer; one an owner registry governs carries the platform's answer
		// without declaring it.
		undeclared := fixtureBodyOperation("admitFixture", "/api/v1/fixtures", &JSONBodyDeclaration{ErrorCode: "invalid_fixture_request", MaxBytes: 8})
		delete(undeclared.ErrorCodes, http.StatusRequestEntityTooLarge)
		if err := validateContractOperation(undeclared); err == nil || !strings.Contains(err.Error(), "without request_body_too_large at 413") {
			t.Errorf("validate = %v, want the missing 413 declaration", err)
		}
		undeclared.ErrorCodeRegistry = "fixture_errors"
		if err := validateContractOperation(undeclared); err != nil {
			t.Errorf("an owner-registry operation without a 413 declaration: validate = %v", err)
		}
		// The same holds for the media type answer.
		undeclared = fixtureBodyOperation("admitFixture", "/api/v1/fixtures", &JSONBodyDeclaration{ErrorCode: "invalid_fixture_request", MaxBytes: 8})
		delete(undeclared.ErrorCodes, http.StatusUnsupportedMediaType)
		if err := validateContractOperation(undeclared); err == nil || !strings.Contains(err.Error(), "without unsupported_media_type at 415") {
			t.Errorf("validate = %v, want the missing 415 declaration", err)
		}
		undeclared.ErrorCodeRegistry = "fixture_errors"
		if err := validateContractOperation(undeclared); err != nil {
			t.Errorf("an owner-registry operation without a 415 declaration: validate = %v", err)
		}
	})
}

// jsonFixtureRequest is a POST of body with the JSON media type.
func jsonFixtureRequest(path string, body io.Reader) *http.Request {
	request := httptest.NewRequest(http.MethodPost, path, body)
	request.Header.Set("Content-Type", "application/json")
	return request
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
		ErrorCodes:      map[int][]string{http.StatusBadRequest: {"invalid_fixture_request"}, http.StatusConflict: {"fixture_conflict"}, http.StatusRequestEntityTooLarge: {"request_body_too_large"}, http.StatusUnsupportedMediaType: {"unsupported_media_type"}},
		JSONBody:        body,
	}
}

func requireUnsupportedMediaType(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()
	var envelope ErrorEnvelope
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil || recorder.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, decode = %v: %s", recorder.Code, err, recorder.Body)
	}
	if envelope.Error.Code != "unsupported_media_type" || envelope.Error.Status != http.StatusUnsupportedMediaType || envelope.Error.Retryable || len(envelope.Error.Details) != 0 {
		t.Fatalf("envelope = %#v, want 415 unsupported_media_type with empty details", envelope.Error)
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

// countingReader counts the bytes a reader has given up.
type countingReader struct {
	reader io.Reader
	read   int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.reader.Read(p)
	c.read += n
	return n, err
}

// failingReader gives up its data and fails in the same read, as a transfer
// cut off after those bytes does.
type failingReader struct{ data string }

func (f *failingReader) Read(p []byte) (int, error) {
	n := copy(p, f.data)
	f.data = f.data[n:]
	return n, io.ErrUnexpectedEOF
}
