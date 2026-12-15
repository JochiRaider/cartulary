package incidentbundles

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

func TestDecodeExportRequestCanonicalizesAndRejectsModes_Unit(t *testing.T) {
	requireExpectedRequest := func(got exportRequest, txnID, mode string, sections []string, normalizedSections []any) {
		t.Helper()
		normalizedBytes := got.Normalized
		got.Normalized = nil
		want := exportRequest{
			exportSelection: exportSelection{
				BlobMode:             "full",
				HistoryMode:          "full",
				IncidentID:           uuid.MustParse("11111111-1111-1111-1111-111111111111"),
				ReferencePackMode:    mode,
				OptionalSections:     sections,
				RequiredCapabilities: []string{},
			},
			ClientTxnID: txnID,
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("decoded export request = %#v, want %#v", got, want)
		}
		var normalized map[string]any
		if err := json.Unmarshal(normalizedBytes, &normalized); err != nil {
			t.Fatal(err)
		}
		wantNormalized := map[string]any{
			"incident_id":           "11111111-1111-1111-1111-111111111111",
			"reference_pack_mode":   mode,
			"optional_sections":     normalizedSections,
			"required_capabilities": []any{},
			"history_mode":          "full",
			"blob_mode":             "full",
		}
		if !reflect.DeepEqual(normalized, wantNormalized) {
			t.Fatalf("normalized export request = %#v, want %#v", normalized, wantNormalized)
		}
	}
	request, apiErr := decodeExportBody(bytes.NewBufferString(`{
		"incident_id":"11111111-1111-1111-1111-111111111111",
		"client_txn_id":"txn-export",
		"optional_sections":["reference_packs","snapshots","reference_packs"],
		"required_capabilities":[],
		"reference_pack_mode":"embedded"
	}`))
	if apiErr != nil {
		t.Fatalf("decodeExportRequest returned error: %#v", apiErr)
	}
	requireExpectedRequest(request, "txn-export", "embedded",
		[]string{"reference_packs", "snapshots"}, []any{"reference_packs", "snapshots"})
	omitted, omittedErr := decodeExportBody(bytes.NewBufferString(`{
		"incident_id":"11111111-1111-1111-1111-111111111111",
		"client_txn_id":"txn-export-equivalent"
	}`))
	explicitEmpty, emptyErr := decodeExportBody(bytes.NewBufferString(`{
		"incident_id":"11111111-1111-1111-1111-111111111111",
		"client_txn_id":"txn-export-equivalent",
		"optional_sections":[],
		"required_capabilities":[],
		"reference_pack_mode":"refs_only"
	}`))
	if omittedErr != nil || emptyErr != nil {
		t.Fatalf("omitted/empty equivalent requests failed: omitted=%#v empty=%#v", omittedErr, emptyErr)
	}
	requireExpectedRequest(omitted, "txn-export-equivalent", "refs_only", []string{}, []any{})
	requireExpectedRequest(explicitEmpty, "txn-export-equivalent", "refs_only", []string{}, []any{})
	if !bytes.Equal(omitted.Normalized, explicitEmpty.Normalized) {
		t.Fatalf("omitted and explicit-empty defaults normalize differently:\n omitted=%s\nexplicit=%s", omitted.Normalized, explicitEmpty.Normalized)
	}

	// Each member must be a JSON string; null is not read as "" (Core 01
	// REQ-01-484).
	for _, capabilities := range []string{`[1]`, `[null]`, `["capability",null]`, `[{}]`, `[[]]`, `[true]`} {
		_, apiErr = decodeExportBody(bytes.NewBufferString(`{
		"incident_id":"11111111-1111-1111-1111-111111111111",
		"client_txn_id":"txn-export-malformed-capability",
		"required_capabilities":` + capabilities + `
	}`))
		if apiErr == nil || apiErr.Status != http.StatusBadRequest || apiErr.Code != "invalid_incident_bundle_request" || apiErr.Details["reason_code"] != "invalid_required_capabilities" {
			t.Fatalf("capability list %s must remain a structural request failure: %#v", capabilities, apiErr)
		}
	}

	activation, apiErr := decodeExportBody(bytes.NewBufferString(`{
		"incident_id":"11111111-1111-1111-1111-111111111111",
		"client_txn_id":"txn-export-required-capability",
		"required_capabilities":["future-capability","future-capability"]
	}`))
	if apiErr != nil || !activation.CapabilityActivationRequested || len(activation.RequiredCapabilities) != 0 || strings.Contains(string(activation.Normalized), "future-capability") {
		t.Fatalf("valid capability activation was classified or retained: request=%#v error=%#v", activation, apiErr)
	}

	for _, body := range []string{
		`{"incident_id":"11111111-1111-1111-1111-111111111111","client_txn_id":"txn","history_mode":"partial"}`,
		`{"incident_id":"11111111-1111-1111-1111-111111111111","client_txn_id":"txn","blob_mode":"metadata_only"}`,
	} {
		_, apiErr := decodeExportBody(bytes.NewBufferString(body))
		if apiErr == nil || apiErr.Code != "invalid_incident_bundle_request" {
			t.Fatalf("forbidden modes must fail with invalid_incident_bundle_request, got %#v", apiErr)
		}
	}
	// Two unknown members: the first in key order is reported every time.
	for run := range 64 {
		_, apiErr := decodeExportBody(bytes.NewBufferString(`{"incident_id":"11111111-1111-1111-1111-111111111111","client_txn_id":"txn","zeta":1,"alpha":2}`))
		if apiErr == nil || apiErr.Details["reason_code"] != "unknown_field" || apiErr.Details["field"] != "alpha" {
			t.Fatalf("run %d: two unknown members reported %#v, want field alpha", run, apiErr)
		}
	}
}

func TestImportBundleRequestIDIsDeterministic_Unit(t *testing.T) {
	jobID := uuid.MustParse("00000000-0000-0000-0000-000000000905")
	want := "incident_bundle_import:00000000-0000-0000-0000-000000000905"
	if first, second := importBundleRequestID(jobID), importBundleRequestID(jobID); first != want || second != want {
		t.Fatalf("request IDs = %q and %q, want %q", first, second, want)
	}
}

func TestDecodeImportMetadataUsesUploadHash_Unit(t *testing.T) {
	wantMediaTypes := []string{
		"application/zip",
		"application/x-tar",
		"application/gzip",
		"application/x-gzip",
		"application/octet-stream",
	}
	firstMediaTypes := acceptedIncidentBundleFileContentTypes()
	if !slices.Equal(firstMediaTypes, wantMediaTypes) {
		t.Fatalf("incident bundle upload media types = %#v; want %#v", firstMediaTypes, wantMediaTypes)
	}
	firstMediaTypes[0] = "application/x-mutated-by-caller"
	if laterMediaTypes := acceptedIncidentBundleFileContentTypes(); !slices.Equal(laterMediaTypes, wantMediaTypes) {
		t.Fatalf("incident bundle upload media types retained caller mutation: %#v", laterMediaTypes)
	}
	for _, contentType := range wantMediaTypes {
		t.Run(contentType, func(t *testing.T) {
			envelope, envelopeErr, receiveErr := httpapi.ParseStreamingUploadEnvelope(
				incidentBundleUploadEnvelopeRequest(t, contentType),
				httpapi.UploadEnvelopePolicy{FileContentTypes: acceptedIncidentBundleFileContentTypes()},
				incidentportability.MaxControlMemberBytes,
				func(source io.Reader) (string, error) { _, err := io.Copy(io.Discard, source); return "", err },
			)
			if envelopeErr != nil || receiveErr != nil {
				t.Fatalf("exact media type %q was rejected: %v %v", contentType, envelopeErr, receiveErr)
			}
			if envelope.FileContentType != contentType {
				t.Fatalf("normalized media type = %q; want %q", envelope.FileContentType, contentType)
			}
		})
	}

	request, apiErr := decodeImportMetadata(httpapi.UploadEnvelope{
		Metadata: map[string]json.RawMessage{
			"client_txn_id": json.RawMessage(`"txn-import"`),
		},
		FileSHA256Hex: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	})
	if apiErr != nil {
		t.Fatalf("decodeImportMetadata returned error: %#v", apiErr)
	}
	if request.ClientTxnID != "txn-import" {
		t.Fatalf("decoded transaction identity = %q; want txn-import", request.ClientTxnID)
	}
	var normalized map[string]any
	if err := json.Unmarshal(request.Normalized, &normalized); err != nil {
		t.Fatalf("decode normalized import request: %v", err)
	}
	if len(normalized) != 1 || normalized["file_sha256"] != "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Fatalf("normalized import request must contain only the expected file hash: %#v", normalized)
	}
	for _, field := range []string{"clone_mode", "merge_mode", "identifier_remap", "remote_fetch"} {
		_, apiErr := decodeImportMetadata(httpapi.UploadEnvelope{
			Metadata: map[string]json.RawMessage{
				"client_txn_id": json.RawMessage(`"txn-import"`),
				field:           json.RawMessage(`true`),
			},
			FileSHA256Hex: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		})
		if apiErr == nil || apiErr.Code != "invalid_incident_bundle_request" {
			t.Fatalf("%s must be rejected with invalid_incident_bundle_request, got %#v", field, apiErr)
		}
	}
	for run := range 64 {
		_, apiErr := decodeImportMetadata(httpapi.UploadEnvelope{
			Metadata: map[string]json.RawMessage{
				"client_txn_id": json.RawMessage(`"txn-import"`),
				"zeta":          json.RawMessage(`true`),
				"alpha":         json.RawMessage(`true`),
			},
			FileSHA256Hex: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		})
		if apiErr == nil || apiErr.Details["field"] != "alpha" {
			t.Fatalf("run %d: two unknown metadata members reported %#v, want field alpha", run, apiErr)
		}
	}
}

func incidentBundleUploadEnvelopeRequest(t testing.TB, contentType string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, part := range []struct {
		name        string
		filename    string
		contentType string
		body        string
	}{
		{name: "metadata", contentType: "application/json", body: `{"client_txn_id":"txn-import"}`},
		{name: "file", filename: "bundle.bin", contentType: contentType, body: "bundle"},
	} {
		header := textproto.MIMEHeader{}
		parameters := map[string]string{"name": part.name}
		if part.filename != "" {
			parameters["filename"] = part.filename
		}
		header.Set("Content-Disposition", mime.FormatMediaType("form-data", parameters))
		header.Set("Content-Type", part.contentType)
		partWriter, err := writer.CreatePart(header)
		if err != nil {
			t.Fatalf("create %s upload part: %v", part.name, err)
		}
		if _, err := io.WriteString(partWriter, part.body); err != nil {
			t.Fatalf("write %s upload part: %v", part.name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close incident bundle upload envelope: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/incident-bundles/import", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

// decodeExportBody stands in for platform body admission (REQ-01-715) before
// the export member decoder; fixture bodies are valid JSON objects.
func decodeExportBody(reader io.Reader) (exportRequest, *httpapi.APIError) {
	members, err := httpapi.DecodeStrictJSONObject(reader)
	if err != nil {
		return exportRequest{}, httpapi.InternalAPIError(err)
	}
	return decodeExportRequest(members)
}
