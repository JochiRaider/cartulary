package httptestx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/internal/platform/harnessredact"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// A failed status assertion reports the response body (TH-HARNESS-REQ-864),
// redacted by the shared harness rules (TH-HARNESS-REQ-600, REQ-601) and
// bounded. Redaction reads at most redactionInputLimit bytes; the report keeps
// at most reportedBodyLimit bytes of the redacted text.
const (
	reportedBodyLimit   = 4 << 10
	redactionInputLimit = 64 << 10
)

// reportedValue renders a decoded response object like reportedBody.
func reportedValue(value map[string]any) string {
	payload, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return reportedBody(payload)
}

// reportedBody renders response bytes for a failure message. A JSON body is
// redacted structurally, so secret-named members such as tokens never appear;
// other text uses the shared value rules. The result is quoted by callers, so
// control bytes cannot forge further output lines.
func reportedBody(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	var text string
	if len(body) <= redactionInputLimit && utf8.Valid(body) {
		text = strings.TrimSuffix(harnessredact.StructuredString(string(body)), "\n")
	} else {
		text = harnessredact.String(strings.ToValidUTF8(string(body[:min(len(body), redactionInputLimit)]), "\uFFFD"))
	}
	if len(text) <= reportedBodyLimit {
		return text
	}
	cut := reportedBodyLimit
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return fmt.Sprintf("%s...[%d more bytes]", text[:cut], len(text)-cut)
}

// ReadResponseBody consumes and closes resp.Body, then checks the transport status.
// Headers remain available. The caller must not read or close the body again.
func ReadResponseBody(t testing.TB, resp *http.Response, wantStatus int) []byte {
	t.Helper()
	body, err := readResponseBody(resp, wantStatus)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func readResponseBody(resp *http.Response, wantStatus int) ([]byte, error) {
	body, readErr := io.ReadAll(resp.Body)
	closeErr := resp.Body.Close()
	var statusErr error
	if resp.StatusCode != wantStatus {
		statusErr = fmt.Errorf("unexpected HTTP status: got %d want %d; body: %q", resp.StatusCode, wantStatus, reportedBody(body))
	}
	if readErr != nil {
		readErr = fmt.Errorf("read response body: %w", readErr)
	}
	if closeErr != nil {
		closeErr = fmt.Errorf("close response body: %w", closeErr)
	}
	return body, errors.Join(statusErr, readErr, closeErr)
}

// RequireNoContent consumes the response and requires HTTP 204 with an empty body.
func RequireNoContent(t testing.TB, resp *http.Response) {
	t.Helper()
	if err := readNoContent(resp); err != nil {
		t.Fatal(err)
	}
}

func readNoContent(resp *http.Response) error {
	body, err := readResponseBody(resp, http.StatusNoContent)
	if err != nil {
		return err
	}
	if len(body) != 0 {
		return errors.New("expected empty HTTP 204 response body")
	}
	return nil
}

// ReadJSONBody consumes and closes the body and requires one complete JSON object.
// It does not assert a transport status or an envelope contract.
func ReadJSONBody(t testing.TB, resp *http.Response) map[string]any {
	t.Helper()
	body, err := readJSONResponse(resp, resp.StatusCode)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func readJSONResponse(resp *http.Response, wantStatus int) (map[string]any, error) {
	payload, err := readResponseBody(resp, wantStatus)
	if err != nil {
		return nil, err
	}
	var body map[string]any
	if err := json.Unmarshal(payload, &body); err != nil {
		return nil, fmt.Errorf("decode response object: %w", err)
	}
	if body == nil {
		return nil, errors.New("expected response object, got null")
	}
	return body, nil
}

// APICacheControl is the one Cache-Control field of every answer under /api
// (Core 01 REQ-01-730).
const APICacheControl = "no-store, no-transform"

// RequireAPICacheControl fails unless resp carries that field, once.
func RequireAPICacheControl(t testing.TB, resp *http.Response) {
	t.Helper()
	if got := resp.Header.Values("Cache-Control"); len(got) != 1 || got[0] != APICacheControl {
		subject := "the answer"
		if resp.Request != nil {
			subject = resp.Request.Method + " " + resp.Request.URL.Path
		}
		t.Fatalf("%s = %d with Cache-Control %q, want one %q", subject, resp.StatusCode, got, APICacheControl)
	}
}

// RequireRequestID checks only the header; it does not consume the response.
func RequireRequestID(t testing.TB, resp *http.Response) string {
	t.Helper()
	requestID := resp.Header.Get(httpapi.RequestIDHeader)
	if requestID == "" {
		t.Fatal("missing request id header")
	}
	return requestID
}

// RequireSuccessEnvelope consumes the response and checks the shared JSON contract.
// Resource shape, paging and other route-specific guarantees belong to the caller.
func RequireSuccessEnvelope(t testing.TB, resp *http.Response, wantStatus int) map[string]any {
	t.Helper()
	body, err := readSuccessEnvelope(resp, wantStatus)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// RequireSuccessData consumes a success envelope whose route returns an object.
func RequireSuccessData(t testing.TB, resp *http.Response, wantStatus int) map[string]any {
	t.Helper()
	data, err := readSuccessData(resp, wantStatus)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func readSuccessData(resp *http.Response, wantStatus int) (map[string]any, error) {
	body, err := readSuccessEnvelope(resp, wantStatus)
	if err != nil {
		return nil, err
	}
	data, ok := body["data"].(map[string]any)
	if !ok {
		return nil, errors.New("expected route success data object")
	}
	return data, nil
}

func readSuccessEnvelope(resp *http.Response, wantStatus int) (map[string]any, error) {
	body, err := readJSONResponse(resp, wantStatus)
	if err != nil {
		return nil, err
	}
	requestID := resp.Header.Get(httpapi.RequestIDHeader)
	if requestID == "" {
		return nil, errors.New("missing request id header")
	}
	meta, ok := body["meta"].(map[string]any)
	if !ok || meta["request_id"] != requestID {
		return nil, errors.New("expected success meta object with matching request_id")
	}
	if _, ok := body["data"]; !ok {
		return nil, errors.New("missing success data member")
	}
	return body, nil
}

// RequireErrorEnvelope consumes the response and checks the shared JSON contract.
// Optional details and code-specific policy remain assertions at their route owner.
func RequireErrorEnvelope(t testing.TB, resp *http.Response, wantStatus int, wantCode string) map[string]any {
	t.Helper()
	body, err := readErrorEnvelope(resp, wantStatus, wantCode)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func readErrorEnvelope(resp *http.Response, wantStatus int, wantCode string) (map[string]any, error) {
	body, err := readJSONResponse(resp, wantStatus)
	if err != nil {
		return nil, err
	}
	requestID := resp.Header.Get(httpapi.RequestIDHeader)
	if requestID == "" {
		return nil, errors.New("missing request id header")
	}
	value, ok := body["error"].(map[string]any)
	if !ok {
		return nil, errors.New("expected error object")
	}
	if value["request_id"] != requestID {
		return nil, errors.New("error.request_id does not match header")
	}
	if value["code"] != wantCode {
		return nil, fmt.Errorf("unexpected error code: got %v want %s; body: %q", value["code"], wantCode, reportedValue(body))
	}
	if message, ok := value["message"].(string); !ok || strings.TrimSpace(message) == "" {
		return nil, errors.New("expected nonempty error.message string")
	}
	if value["status"] != float64(wantStatus) {
		return nil, errors.New("error.status does not match transport status")
	}
	if _, ok := value["retryable"].(bool); !ok {
		return nil, errors.New("expected error.retryable boolean")
	}
	return body, nil
}

func RequireErrorDetails(t testing.TB, body map[string]any) map[string]any {
	t.Helper()
	errorValue, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("expected error object, got %T", body["error"])
	}
	details, ok := errorValue["details"].(map[string]any)
	if !ok {
		t.Fatalf("expected error details object, got %T", errorValue["details"])
	}
	return details
}

func RequireErrorDetail(t testing.TB, body map[string]any, key string, want any) {
	t.Helper()
	details := RequireErrorDetails(t, body)
	if got := details[key]; got != want {
		t.Fatalf("unexpected error.details.%s: got %#v want %#v in %#v", key, got, want, details)
	}
}

func RequireErrorDetailStrings(t testing.TB, body map[string]any, key string, want []string) {
	t.Helper()
	details := RequireErrorDetails(t, body)
	raw, ok := details[key].([]any)
	if !ok {
		t.Fatalf("expected error.details.%s array, got %T in %#v", key, details[key], details)
	}
	if len(raw) != len(want) {
		t.Fatalf("unexpected error.details.%s length: got %#v want %#v", key, raw, want)
	}
	for index, value := range raw {
		if value != want[index] {
			t.Fatalf("unexpected error.details.%s[%d]: got %#v want %#v in %#v", key, index, value, want[index], raw)
		}
	}
}
