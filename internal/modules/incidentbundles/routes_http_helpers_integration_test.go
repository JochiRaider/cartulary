package incidentbundles_test

// HTTP and jobs: export, import, download, history and job polling through
// the public routes.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

const (
	incidentPortabilityProfileID = "incident_portability"
	incidentBundleExportedCode   = "incident_bundle_exported"
	incidentBundleImportedCode   = "incident_bundle_imported"
	incidentBundleZIPMediaType   = "application/zip"
)

func postExport(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, body map[string]any) *http.Response {
	t.Helper()
	return httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/incident-bundles/export", body,
		httptestx.WithCookies(login.Session, login.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
	)
}

func postImport(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, metadata string, file []byte, filename string) *http.Response {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	metadataPart, err := writer.CreatePart(textprotoMIMEHeader(map[string]string{
		"Content-Disposition": `form-data; name="metadata"`,
		"Content-Type":        "application/json; charset=utf-8",
	}))
	if err != nil {
		t.Fatalf("create metadata part: %v", err)
	}
	if _, err := io.WriteString(metadataPart, metadata); err != nil {
		t.Fatalf("write metadata: %v", err)
	}
	filePart, err := writer.CreatePart(textprotoMIMEHeader(map[string]string{
		"Content-Disposition": `form-data; name="file"; filename="` + filename + `"`,
		"Content-Type":        incidentBundleZIPMediaType,
	}))
	if err != nil {
		t.Fatalf("create file part: %v", err)
	}
	if _, err := filePart.Write(file); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, server.HTTP.URL+"/api/v1/incident-bundles/import", &body)
	if err != nil {
		t.Fatalf("create import request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.AddCookie(login.Session)
	req.AddCookie(login.CSRF)
	req.Header.Set(authn.CSRFHeaderName, login.CSRF.Value)
	return httptestx.Do(t, http.DefaultClient, req)
}

// incidentBundleJobPoll observes a job through the shared poll helper
// (TH-HARNESS-REQ-864) with the submitter's session. These waits are hang
// guards, so the test's deadline bounds them, not a fixed duration.
func incidentBundleJobPoll(login authcookietest.AuthCookies) httptestx.PollOptions {
	return httptestx.PollOptions{Interval: 25 * time.Millisecond, Request: []func(*http.Request){httptestx.WithCookies(login.Session)}}
}

func waitJob(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, jobID string) map[string]any {
	t.Helper()
	return httptestx.PollJob(t, server.HTTP.URL, jobID, incidentBundleJobPoll(login), "succeeded")
}

func waitJobWithStatus(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, jobID string, wantStatus string) map[string]any {
	t.Helper()
	return httptestx.PollJob(t, server.HTTP.URL, jobID, incidentBundleJobPoll(login), wantStatus)
}

func waitFailedJob(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, jobID string) map[string]any {
	t.Helper()
	return httptestx.PollJob(t, server.HTTP.URL, jobID, incidentBundleJobPoll(login), "failed")
}

func postRollback(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, recordID string, body map[string]any) *http.Response {
	t.Helper()
	return httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/records/"+recordID+"/rollback", body,
		httptestx.WithCookies(login.Session, login.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
	)
}

func patchRecord(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, recordID string, body map[string]any) *http.Response {
	t.Helper()
	return httptestx.DoJSON(t, http.DefaultClient, http.MethodPatch, server.HTTP.URL+"/api/v1/records/"+recordID, body,
		httptestx.WithCookies(login.Session, login.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
	)
}

func getRecordHistoryItems(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, recordID string) []any {
	return getRecordHistoryPages(t, server, login, recordID, 100)
}

func getRecordHistoryPages(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, recordID string, limit int) []any {
	t.Helper()
	query := fmt.Sprintf("?limit=%d", limit)
	var result []any
	for page := 0; page < 100; page++ {
		resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/records/"+recordID+"/history"+query, nil, httptestx.WithCookies(login.Session))
		body := httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)
		result = append(result, body["data"].(map[string]any)["items"].([]any)...)
		paging := body["meta"].(map[string]any)["paging"].(map[string]any)
		if paging["has_more"] == false {
			return result
		}
		query = fmt.Sprintf("?limit=%d&cursor_token=%s", limit, url.QueryEscape(paging["next_cursor"].(string)))
	}
	t.Fatal("History continuation did not terminate")
	return nil
}

func requireHistoryItemForChangeSet(t testing.TB, items []any, changeSetID string) map[string]any {
	t.Helper()
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if item["change_set_id"] == changeSetID {
			return item
		}
	}
	t.Fatalf("history item for change_set_id=%s not found in %#v", changeSetID, items)
	return nil
}

func textprotoMIMEHeader(values map[string]string) textproto.MIMEHeader {
	header := textproto.MIMEHeader{}
	for key, value := range values {
		header.Set(key, value)
	}
	return header
}

func jsonRaw(t testing.TB, value any) []byte {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal fixture json: %v", err)
	}
	return payload
}

func exportBundleBytes(t testing.TB, harness *appsupport.ServerHarness, login authcookietest.AuthCookies, incidentID string, clientTxnID string, mode ...string) []byte {
	t.Helper()
	request := map[string]any{"incident_id": incidentID, "client_txn_id": clientTxnID}
	if len(mode) > 0 {
		request["reference_pack_mode"] = mode[0]
		request["optional_sections"] = []string{"reference_packs"}
	}
	job := httptestx.RequireSuccessEnvelope(t, postExport(t, harness.Server, login, request), http.StatusAccepted)["data"].(map[string]any)
	terminal := waitJob(t, harness.Server, login, job["job_id"].(string))
	ref := terminal["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)
	return downloadBundle(t, harness, login, ref["id"].(string))
}

// downloadBundle reads a published bundle through its content route and
// proves the response: an attachment of the stored archive's exact bytes,
// typed, sized and tagged by its digest, never cached or sniffed.
func downloadBundle(t testing.TB, harness *appsupport.ServerHarness, login authcookietest.AuthCookies, bundleID string) []byte {
	t.Helper()
	var storageRef, digest string
	var size int64
	if err := harness.DB.QueryRowContext(t.Context(), `SELECT bundle_storage_ref, bundle_sha256, bundle_byte_size FROM incident_bundle_exports WHERE bundle_id = $1`, bundleID).Scan(&storageRef, &digest, &size); err != nil {
		t.Fatalf("read export descriptor: %v", err)
	}
	stored, err := os.ReadFile(exportedBundleTestPath(t, harness.Server, storageRef))
	if err != nil {
		t.Fatalf("read exported bundle: %v", err)
	}
	response := httptestx.DoJSON(t, harness.Server.HTTP.Client(), http.MethodGet, harness.Server.HTTP.URL+"/api/v1/incident-bundles/"+bundleID+"/content", nil, httptestx.WithCookies(login.Session))
	headers := response.Header.Clone()
	body := httptestx.ReadResponseBody(t, response, http.StatusOK)
	want := map[string]string{
		"Content-Type":           "application/zip",
		"Content-Disposition":    `attachment; filename="incident-` + bundleID + `.zip"`,
		"Content-Length":         strconv.FormatInt(size, 10),
		"Cache-Control":          httptestx.APICacheControl,
		"X-Content-Type-Options": "nosniff",
		"ETag":                   `"sha256:` + digest + `"`,
	}
	for name, value := range want {
		if got := headers.Values(name); len(got) != 1 || got[0] != value {
			t.Fatalf("bundle download %s = %q, want %q", name, got, value)
		}
	}
	if !bytes.Equal(body, stored) || hashHexBytes(body) != digest {
		t.Fatalf("bundle download served %d bytes of digest %s; stored %d bytes, descriptor digest %s", len(body), hashHexBytes(body), len(stored), digest)
	}
	return body
}

func importBundleAndWait(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, bundle []byte, clientTxnID string) map[string]any {
	t.Helper()
	resp := postImport(t, server, login, `{"client_txn_id":"`+clientTxnID+`"}`, bundle, "bundle.zip")
	job := httptestx.RequireSuccessEnvelope(t, resp, http.StatusAccepted)["data"].(map[string]any)
	return waitJob(t, server, login, job["job_id"].(string))
}

func requireFailedJobReason(t testing.TB, job map[string]any, wantCode string, wantReason string) {
	t.Helper()
	errorSummary := job["error_summary"].(map[string]any)
	if errorSummary["code"] != wantCode {
		t.Fatalf("failed job code mismatch: got %#v want %s", errorSummary, wantCode)
	}
	details := errorSummary["details"].(map[string]any)
	if details["reason_code"] != wantReason {
		t.Fatalf("failed job reason mismatch: got %#v want %s", details, wantReason)
	}
}

func requireTimelineQueryRow(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, incidentID string, recordID string) map[string]any {
	t.Helper()
	resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/views/"+timeline.TimelineViewSchemaID+"/query", map[string]any{}, httptestx.WithCookies(login.Session))
	rows := httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)["data"].(map[string]any)["rows"].([]any)
	for _, raw := range rows {
		row := raw.(map[string]any)
		if row["record_id"] == recordID {
			return row
		}
	}
	t.Fatalf("timeline query row %s not found in %#v", recordID, rows)
	return nil
}

func timelineCellValue(t testing.TB, row map[string]any, fieldKey string) any {
	t.Helper()
	cells := row["cells"].(map[string]any)
	cell := cells[fieldKey].(map[string]any)
	return cell["value"]
}

type uploadPart struct {
	Name        string
	Filename    string
	ContentType string
	Body        []byte
}

func jsonUploadPart(name string, filename string, body string) uploadPart {
	return uploadPart{Name: name, Filename: filename, ContentType: "application/json; charset=utf-8", Body: []byte(body)}
}

func fileUploadPart(name string, filename string, contentType string, body []byte) uploadPart {
	return uploadPart{Name: name, Filename: filename, ContentType: contentType, Body: body}
}

func newImportEnvelopeRequest(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, parts []uploadPart) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, part := range parts {
		disposition := `form-data; name="` + part.Name + `"`
		if part.Filename != "" {
			disposition += `; filename="` + part.Filename + `"`
		}
		w, err := writer.CreatePart(textprotoMIMEHeader(map[string]string{
			"Content-Disposition": disposition,
			"Content-Type":        part.ContentType,
		}))
		if err != nil {
			t.Fatalf("create multipart part %s: %v", part.Name, err)
		}
		if _, err := w.Write(part.Body); err != nil {
			t.Fatalf("write multipart part %s: %v", part.Name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, server.HTTP.URL+"/api/v1/incident-bundles/import", &body)
	if err != nil {
		t.Fatalf("create import request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	addImportAuth(req, login)
	return req
}

func addImportAuth(req *http.Request, login authcookietest.AuthCookies) {
	req.AddCookie(login.Session)
	req.AddCookie(login.CSRF)
	req.Header.Set(authn.CSRFHeaderName, login.CSRF.Value)
}

func stringArray(t testing.TB, raw any) []string {
	t.Helper()
	items, ok := raw.([]any)
	if !ok {
		t.Fatalf("expected JSON array, got %T %#v", raw, raw)
	}
	result := make([]string, 0, len(items))
	for _, item := range items {
		value, ok := item.(string)
		if !ok {
			t.Fatalf("expected string array item, got %T %#v", item, item)
		}
		result = append(result, value)
	}
	return result
}
