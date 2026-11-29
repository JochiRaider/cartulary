package evidence_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

func TestObjectBlobCreate_Unit(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "evidence_lifecycle-blob-create-route", TestRouteMode: appserver.TestRouteModeDisabled})
	login, adminID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-evidence_lifecycle-blob-create-incident",
		"incident_key":  "evidence_lifecycle-blob-create",
		"title":         "Evidence blob create",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	issuedAt := time.Now().UTC().Add(time.Minute).Truncate(time.Second)
	appserver.SetClockFixed(t, harness.Server, issuedAt)
	validSHA := fmt.Sprintf("%x", sha256.Sum256([]byte("evidence_lifecycle")))

	createURL := harness.Server.HTTP.URL + "/api/v1/object-blobs"
	beforeInvalid := countObjectBlobs(t, harness, incidentID)
	for _, tc := range []struct {
		name       string
		body       string
		txn        string
		field      string
		reasonCode string
	}{
		{
			name:       "malformed body",
			body:       `{`,
			reasonCode: "request_not_object",
		},
		{
			name:       "array body",
			body:       `[]`,
			reasonCode: "request_not_object",
		},
		{
			name:       "null body",
			body:       `null`,
			reasonCode: "request_not_object",
		},
		{
			name:       "multiple JSON values",
			body:       fmt.Sprintf(`{"incident_id":%q,"client_txn_id":"txn","byte_size":1} {}`, incidentID.String()),
			reasonCode: "request_not_object",
		},
		{
			name:       "missing incident_id",
			body:       `{"client_txn_id":"txn","byte_size":1}`,
			txn:        "txn",
			field:      "incident_id",
			reasonCode: "missing_required_field",
		},
		{
			name:       "null client_txn_id",
			body:       fmt.Sprintf(`{"incident_id":%q,"client_txn_id":null,"byte_size":1}`, incidentID.String()),
			field:      "client_txn_id",
			reasonCode: "field_not_nullable",
		},
		{
			name:       "empty client_txn_id after normalization",
			body:       fmt.Sprintf(`{"incident_id":%q,"client_txn_id":" \t ","byte_size":1}`, incidentID.String()),
			field:      "client_txn_id",
			reasonCode: "field_empty_after_normalization",
		},
		{
			name:       "unknown field",
			body:       fmt.Sprintf(`{"incident_id":%q,"client_txn_id":"txn-unknown","byte_size":1,"unexpected":true}`, incidentID.String()),
			txn:        "txn-unknown",
			field:      "unexpected",
			reasonCode: "unknown_field",
		},
		{
			name:       "server managed field",
			body:       fmt.Sprintf(`{"incident_id":%q,"client_txn_id":"txn-managed","byte_size":1,"object_blob_id":%q}`, incidentID.String(), uuid.NewString()),
			txn:        "txn-managed",
			field:      "object_blob_id",
			reasonCode: "server_managed_field",
		},
		{
			name:       "non integer byte_size",
			body:       fmt.Sprintf(`{"incident_id":%q,"client_txn_id":"txn","byte_size":1.5}`, incidentID.String()),
			field:      "byte_size",
			reasonCode: "invalid_byte_size",
		},
		{
			name:       "negative byte_size",
			body:       fmt.Sprintf(`{"incident_id":%q,"client_txn_id":"txn","byte_size":-1}`, incidentID.String()),
			field:      "byte_size",
			reasonCode: "invalid_byte_size",
		},
		{
			name:       "invalid sha256_hex",
			body:       fmt.Sprintf(`{"incident_id":%q,"client_txn_id":"txn","byte_size":1,"sha256_hex":"%s"}`, incidentID.String(), strings.ToUpper(validSHA)),
			field:      "sha256_hex",
			reasonCode: "invalid_sha256_hex",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, createURL, tc.body, authOptions(login)...)
			requireBlobCreateHTTPReason(t, resp, tc.field, tc.reasonCode)
			if got := countObjectBlobs(t, harness, incidentID); got != beforeInvalid {
				t.Fatalf("invalid request wrote object_blobs: got %d want %d", got, beforeInvalid)
			}
			if tc.txn != "" {
				if got := countBlobCreateIdempotency(t, harness, adminID, incidentID, tc.txn); got != 0 {
					t.Fatalf("invalid request wrote idempotency state for %s: got %d want 0", tc.txn, got)
				}
			}
		})
	}

	unauthenticated := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, createURL, map[string]any{
		"incident_id":   incidentID.String(),
		"client_txn_id": "txn-unauthenticated",
		"byte_size":     1,
	})
	httptestx.RequireErrorEnvelope(t, unauthenticated, http.StatusUnauthorized, "session_required")
	if got := countObjectBlobs(t, harness, incidentID); got != beforeInvalid {
		t.Fatalf("unauthenticated request wrote object_blobs: got %d want %d", got, beforeInvalid)
	}

	viewer := authflowtest.SeedLocalUserRecord(t, harness.DB, "evidence_lifecycle-blob-viewer@example.test", "EvidenceLifecycle Blob Viewer", "EvidenceLifecycleBlobViewer1!", false, false, true)
	storesupport.SeedMembershipSQL(t, harness.DB, incidentID, viewer.ID, "viewer", adminID)
	viewerLogin := authflowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, "evidence_lifecycle-blob-viewer@example.test", "EvidenceLifecycleBlobViewer1!", nil)
	denied := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, createURL, map[string]any{
		"incident_id":   incidentID.String(),
		"client_txn_id": "txn-viewer-denied",
		"byte_size":     1,
	}, authOptions(viewerLogin)...)
	httptestx.RequireErrorEnvelope(t, denied, http.StatusForbidden, "authorization_denied")
	if got := countObjectBlobs(t, harness, incidentID); got != beforeInvalid {
		t.Fatalf("viewer-denied request wrote object_blobs: got %d want %d", got, beforeInvalid)
	}
	if got := countBlobCreateIdempotency(t, harness, viewer.ID, incidentID, "txn-viewer-denied"); got != 0 {
		t.Fatalf("viewer-denied request wrote idempotency state: got %d want 0", got)
	}

	createResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, createURL, map[string]any{
		"incident_id":       incidentID.String(),
		"client_txn_id":     " txn-normalized ",
		"byte_size":         42,
		"filename_hint":     "  proof.txt  ",
		"content_type_hint": " text/plain ",
		"sha256_hex":        validSHA,
	}, authOptions(login)...)
	createData := httptestx.RequireSuccessEnvelope(t, createResp, http.StatusCreated)["data"].(map[string]any)
	if createData["incident_id"] != incidentID.String() || createData["upload_state"] != "pending" || createData["object_blob_id"] == "" {
		t.Fatalf("unexpected blob create payload: %#v", createData)
	}
	requireCreateExpiry(t, createData, "target_expires_at", issuedAt.Add(60*time.Minute))
	requireCreateExpiry(t, createData, "pending_expires_at", issuedAt.Add(24*time.Hour))
	uploadTarget := createData["upload_target"].(map[string]any)
	href, _ := uploadTarget["href"].(string)
	if uploadTarget["method"] != "PUT" || !strings.HasPrefix(href, "/api/v1/object-uploads/upl_") {
		t.Fatalf("unexpected upload_target: %#v", uploadTarget)
	}
	if strings.Contains(href, "object-blobs/") || strings.Contains(href, "://") {
		t.Fatalf("upload_target href should be an opaque same-origin capability: %#v", uploadTarget)
	}
	uploadHeaders := uploadTarget["headers"].(map[string]any)
	if uploadHeaders["Content-Type"] != "text/plain" {
		t.Fatalf("upload_target should carry the accepted content type: %#v", uploadHeaders)
	}
	requireAcceptedContract(t, createData["accepted_contract"].(map[string]any), map[string]any{
		"incident_id":       incidentID.String(),
		"byte_size":         float64(42),
		"filename_hint":     "proof.txt",
		"content_type_hint": "text/plain",
		"sha256_hex":        validSHA,
	})

	nullableResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, createURL, map[string]any{
		"incident_id":   incidentID.String(),
		"client_txn_id": "txn-nullable",
		"byte_size":     0,
	}, authOptions(login)...)
	nullableData := httptestx.RequireSuccessEnvelope(t, nullableResp, http.StatusCreated)["data"].(map[string]any)
	nullableHeaders := nullableData["upload_target"].(map[string]any)["headers"].(map[string]any)
	if nullableHeaders["Content-Type"] != "application/octet-stream" {
		t.Fatalf("upload_target should carry the default content type: %#v", nullableHeaders)
	}
	requireAcceptedContract(t, nullableData["accepted_contract"].(map[string]any), map[string]any{
		"incident_id":       incidentID.String(),
		"byte_size":         float64(0),
		"filename_hint":     nil,
		"content_type_hint": nil,
		"sha256_hex":        nil,
	})
}

func TestBlobCreateSizeCeiling_Unit(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "evidence_lifecycle-blob-size-ceiling", TestRouteMode: appserver.TestRouteModeDisabled})
	login, adminID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-evidence_lifecycle-size-incident",
		"incident_key":  "evidence_lifecycle-size",
		"title":         "Evidence size ceiling",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))

	maxCreate := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/object-blobs", map[string]any{
		"incident_id":   incidentID.String(),
		"client_txn_id": "txn-evidence_lifecycle-size-max",
		"byte_size":     int64(536870912),
	}, authOptions(login)...)
	maxData := httptestx.RequireSuccessEnvelope(t, maxCreate, http.StatusCreated)["data"].(map[string]any)
	if maxData["upload_state"] != "pending" || maxData["upload_target"] == nil || maxData["object_blob_id"] == nil {
		t.Fatalf("max-size create missing pending slot payload: %#v", maxData)
	}

	beforeRejected := countObjectBlobs(t, harness, incidentID)
	rejected := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/object-blobs", map[string]any{
		"incident_id":   incidentID.String(),
		"client_txn_id": "txn-evidence_lifecycle-size-too-large",
		"byte_size":     int64(536870913),
	}, authOptions(login)...)
	rejectedBody := httptestx.RequireErrorEnvelope(t, rejected, http.StatusRequestEntityTooLarge, "blob_create_rejected")
	details := rejectedBody["error"].(map[string]any)["details"].(map[string]any)
	if details["reason_code"] != "byte_size_exceeds_limit" {
		t.Fatalf("reason_code got %#v want byte_size_exceeds_limit", details["reason_code"])
	}
	if details["requested_byte_size"] != float64(536870913) || details["configured_limit_bytes"] != float64(536870912) {
		t.Fatalf("unexpected size details: %#v", details)
	}
	if _, ok := details["object_blob_id"]; ok {
		t.Fatalf("rejection exposed object_blob_id: %#v", details)
	}
	if got := countObjectBlobs(t, harness, incidentID); got != beforeRejected {
		t.Fatalf("oversize request created object_blobs: got %d want %d", got, beforeRejected)
	}
	if got := countBlobCreateIdempotency(t, harness, adminID, incidentID, "txn-evidence_lifecycle-size-too-large"); got != 0 {
		t.Fatalf("oversize request created idempotency success payload: got %d want 0", got)
	}
}

func TestPreviewPayloadCeiling_Unit(t *testing.T) {
	const (
		maxPreviewBytes = int64(64)
		maxTextBytes    = int64(32)
	)
	harness := appsupport.StartRuntime(t).StartServer(t, appsupport.ServerOptions{
		Prefix:        "evidence_lifecycle-preview-size",
		TestRouteMode: appserver.TestRouteModeDisabled,
		Env: map[string]string{
			"CARTULARY__LIMITS__PREVIEWS__MAX_PREVIEWABLE_PAYLOAD_BYTES": "64",
			"CARTULARY__LIMITS__PREVIEWS__MAX_TEXT_INLINE_BYTES":         "32",
		},
	})
	login, adminID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-evidence_lifecycle-preview-size-incident",
		"incident_key":  "evidence_lifecycle-preview-size",
		"title":         "Evidence preview size",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))

	atLimitRecordID := uuid.New()
	seedEvidenceRecord(t, harness, incidentID, adminID, atLimitRecordID)
	attachUploadedBlobWithMetadata(t, harness, login, incidentID, atLimitRecordID, []byte(strings.Repeat("i", int(maxPreviewBytes))), "limit.png", "image/png", "txn-evidence_lifecycle-preview-limit-blob", "txn-evidence_lifecycle-preview-limit-attach")
	preview := issueEvidenceHandle(t, harness, login, atLimitRecordID, "preview-handle")
	if preview["handle_kind"] != "preview" || preview["preview_kind"] != "image_inline" {
		t.Fatalf("preview at limit failed to issue image_inline handle: %#v", preview)
	}

	oversizeRecordID := uuid.New()
	seedEvidenceRecord(t, harness, incidentID, adminID, oversizeRecordID)
	attachUploadedBlobWithMetadata(t, harness, login, incidentID, oversizeRecordID, []byte(strings.Repeat("i", int(maxPreviewBytes+1))), "oversize.png", "image/png", "txn-evidence_lifecycle-preview-oversize-blob", "txn-evidence_lifecycle-preview-oversize-attach")
	requireEvidenceAccessUnavailableReason(t,
		httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/evidence-records/"+oversizeRecordID.String()+"/preview-handle", map[string]any{}, authOptions(login)...),
		"preview_payload_too_large",
	)
	download := issueEvidenceHandle(t, harness, login, oversizeRecordID, "download-handle")
	if download["handle_kind"] != "download" {
		t.Fatalf("oversize preview should not block download issuance: %#v", download)
	}

	textAtLimitRecordID := uuid.New()
	seedEvidenceRecord(t, harness, incidentID, adminID, textAtLimitRecordID)
	attachUploadedBlobWithMetadata(t, harness, login, incidentID, textAtLimitRecordID, []byte(strings.Repeat("t", int(maxTextBytes))), "limit.txt", "text/plain", "txn-evidence_lifecycle-preview-text-limit-blob", "txn-evidence_lifecycle-preview-text-limit-attach")
	textPreview := issueEvidenceHandle(t, harness, login, textAtLimitRecordID, "preview-handle")
	if textPreview["handle_kind"] != "preview" || textPreview["preview_kind"] != "text_inline" || textPreview["size_bytes"] != float64(maxTextBytes) {
		t.Fatalf("text_inline preview at text limit failed: %#v", textPreview)
	}

	textOversizeRecordID := uuid.New()
	seedEvidenceRecord(t, harness, incidentID, adminID, textOversizeRecordID)
	attachUploadedBlobWithMetadata(t, harness, login, incidentID, textOversizeRecordID, []byte(strings.Repeat("t", int(maxTextBytes+1))), "oversize.txt", "text/plain", "txn-evidence_lifecycle-preview-text-oversize-blob", "txn-evidence_lifecycle-preview-text-oversize-attach")
	requireEvidenceAccessUnavailableReason(t,
		httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/evidence-records/"+textOversizeRecordID.String()+"/preview-handle", map[string]any{}, authOptions(login)...),
		"preview_payload_too_large",
	)
	textDownload := issueEvidenceHandle(t, harness, login, textOversizeRecordID, "download-handle")
	if textDownload["handle_kind"] != "download" || textDownload["size_bytes"] != float64(maxTextBytes+1) {
		t.Fatalf("text_inline preview-size block should leave download issuance legal: %#v", textDownload)
	}
}

func requireBlobCreateHTTPReason(t testing.TB, resp *http.Response, field string, reasonCode string) {
	t.Helper()
	body := httptestx.RequireErrorEnvelope(t, resp, http.StatusBadRequest, "invalid_blob_create_request")
	details := body["error"].(map[string]any)["details"].(map[string]any)
	if field != "" && details["field"] != field {
		t.Fatalf("field got %#v want %q in %#v", details["field"], field, details)
	}
	if reasonCode != "" && details["reason_code"] != reasonCode {
		t.Fatalf("reason_code got %#v want %q in %#v", details["reason_code"], reasonCode, details)
	}
}

func requireAcceptedContract(t testing.TB, got map[string]any, want map[string]any) {
	t.Helper()
	for key, wantValue := range want {
		if value, present := got[key]; !present || value != wantValue {
			t.Fatalf("accepted_contract[%s] got %#v want %#v in %#v", key, got[key], wantValue, got)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("accepted_contract got extra keys: %#v", got)
	}
}

func countBlobCreateIdempotency(t testing.TB, harness *appsupport.ServerHarness, actorID uuid.UUID, incidentID uuid.UUID, clientTxnID string) int {
	t.Helper()
	var count int
	if err := harness.DB.QueryRowContext(context.Background(), `
SELECT count(*)
  FROM route_idempotency
 WHERE route_key = 'object_blobs.create'
   AND actor_user_id = $1
   AND scope_key = $2
   AND client_txn_id = $3
`, actorID, incidentID.String(), clientTxnID).Scan(&count); err != nil {
		t.Fatalf("count blob-create idempotency: %v", err)
	}
	return count
}
