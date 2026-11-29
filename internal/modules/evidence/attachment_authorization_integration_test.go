package evidence_test

// Evidence attachment and authorization contracts.
import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

func TestEvidenceAuthorizationMatrixAC543_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "evidence-authorization-matrix-ac543", TestRouteMode: appserver.TestRouteModeDisabled})
	bootstrapLogin, bootstrapAdminID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, bootstrapLogin, map[string]any{
		"client_txn_id": "txn-evidence-ac543-incident",
		"incident_key":  "evidence-ac543",
		"title":         "Evidence authorization matrix AC-543",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	uploader := authflowtest.SeedLocalUserRecord(t, harness.DB, "evidence-ac543-uploader@example.test", "Evidence AC543 Uploader", "EvidenceAC543Uploader1!", false, true, true)
	storesupport.SeedMembershipSQL(t, harness.DB, incidentID, uploader.ID, "editor", bootstrapAdminID)
	issuingLogin := authflowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, "evidence-ac543-uploader@example.test", "EvidenceAC543Uploader1!", nil)
	otherSessionLogin := authflowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, "evidence-ac543-uploader@example.test", "EvidenceAC543Uploader1!", nil)

	type slot struct {
		blobID     uuid.UUID
		href       string
		storageKey string
		headers    map[string]string
	}
	createSlot := func(t *testing.T, suffix string, login authcookietest.AuthCookies) slot {
		t.Helper()
		response := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/object-blobs", map[string]any{
			"incident_id":       incidentID.String(),
			"client_txn_id":     "txn-evidence-ac543-" + suffix,
			"byte_size":         5,
			"filename_hint":     suffix + ".txt",
			"content_type_hint": "text/plain",
		}, authOptions(login)...)
		data := httptestx.RequireSuccessEnvelope(t, response, http.StatusCreated)["data"].(map[string]any)
		blobID := storesupport.MustUUID(t, data["object_blob_id"].(string))
		target := data["upload_target"].(map[string]any)
		headers := map[string]string{}
		for name, value := range target["headers"].(map[string]any) {
			headers[name] = value.(string)
		}
		var storageKey string
		if err := harness.DB.QueryRowContext(context.Background(), `
SELECT storage_key
  FROM object_blobs
 WHERE object_blob_id = $1
`, blobID).Scan(&storageKey); err != nil {
			t.Fatalf("load AC-543 storage key: %v", err)
		}
		return slot{blobID: blobID, href: target["href"].(string), storageKey: storageKey, headers: headers}
	}
	put := func(t *testing.T, candidate slot, login *authcookietest.AuthCookies, contentType string, includeCSRF bool) *http.Response {
		t.Helper()
		request, err := http.NewRequest(http.MethodPut, harness.Server.HTTP.URL+candidate.href, strings.NewReader("hello"))
		if err != nil {
			t.Fatalf("create AC-543 upload request: %v", err)
		}
		for name, value := range candidate.headers {
			request.Header.Set(name, value)
		}
		if contentType != "" {
			request.Header.Set("Content-Type", contentType)
		}
		if login != nil {
			if includeCSRF {
				for _, option := range authOptions(*login) {
					option(request)
				}
			} else {
				httptestx.WithCookies(login.Session, login.CSRF)(request)
			}
		}
		return httptestx.Do(t, http.DefaultClient, request)
	}
	requireLeaseState := func(t *testing.T, blobID uuid.UUID, want string) {
		t.Helper()
		var got string
		if err := harness.DB.QueryRowContext(context.Background(), `
SELECT lease_state
  FROM evidence_object_upload_leases
 WHERE object_blob_id = $1
`, blobID).Scan(&got); err != nil {
			t.Fatalf("load AC-543 lease state: %v", err)
		}
		if got != want {
			t.Fatalf("AC-543 lease state = %q, want %q", got, want)
		}
	}
	requireObjectCount := func(t *testing.T, candidate slot, want int) {
		t.Helper()
		objects, err := harness.ObjectStore.ListObjects(context.Background(), candidate.storageKey)
		if err != nil {
			t.Fatalf("list AC-543 objects: %v", err)
		}
		if len(objects) != want {
			t.Fatalf("AC-543 object count for %q = %d, want %d", candidate.storageKey, len(objects), want)
		}
	}
	setRole := func(t *testing.T, role string) {
		t.Helper()
		storesupport.SeedMembershipSQL(t, harness.DB, incidentID, uploader.ID, role, bootstrapAdminID)
	}

	t.Run("authentication precedes opaque token diagnostics", func(t *testing.T) {
		unknown := slot{href: "/api/v1/object-uploads/not-a-token", headers: map[string]string{"Content-Type": "text/plain"}}
		httptestx.RequireErrorEnvelope(t, put(t, unknown, nil, "", false), http.StatusUnauthorized, "session_required")
	})
	t.Run("CSRF precedes capability diagnostics", func(t *testing.T) {
		unknown := slot{href: "/api/v1/object-uploads/not-a-token", headers: map[string]string{"Content-Type": "text/plain"}}
		httptestx.RequireErrorEnvelope(t, put(t, unknown, &issuingLogin, "", false), http.StatusForbidden, "csrf_verification_failed")
	})
	// REQ-01-246 and REQ-01-703: upload declares the session cookie with CSRF
	// or the issuing bearer session; the declared-security guard of the test
	// server fails any other authentication.
	t.Run("cookie upload without CSRF leaves a live capability unused", func(t *testing.T) {
		candidate := createSlot(t, "cookie-without-csrf", issuingLogin)
		httptestx.RequireErrorEnvelope(t, put(t, candidate, &issuingLogin, "", false), http.StatusForbidden, "csrf_verification_failed")
		requireLeaseState(t, candidate.blobID, "issued")
		requireObjectCount(t, candidate, 0)
	})
	t.Run("issuing bearer session uploads without CSRF", func(t *testing.T) {
		candidate := createSlot(t, "bearer-session", issuingLogin)
		request, err := http.NewRequest(http.MethodPut, harness.Server.HTTP.URL+candidate.href, strings.NewReader("hello"))
		if err != nil {
			t.Fatalf("create AC-543 bearer upload request: %v", err)
		}
		for name, value := range candidate.headers {
			request.Header.Set(name, value)
		}
		request.Header.Set("Authorization", "Bearer "+issuingLogin.Session.Value)
		httptestx.RequireNoContent(t, httptestx.Do(t, http.DefaultClient, request))
		requireLeaseState(t, candidate.blobID, "completed")
		requireObjectCount(t, candidate, 1)
	})
	t.Run("current role denial leaves lease and object untouched", func(t *testing.T) {
		candidate := createSlot(t, "role-denied", issuingLogin)
		setRole(t, "viewer")
		httptestx.RequireErrorEnvelope(t, put(t, candidate, &issuingLogin, "", true), http.StatusForbidden, "authorization_denied")
		requireLeaseState(t, candidate.blobID, "issued")
		requireObjectCount(t, candidate, 0)
		setRole(t, "editor")
	})
	t.Run("cross-session capability is concealed without effects", func(t *testing.T) {
		candidate := createSlot(t, "cross-session", issuingLogin)
		httptestx.RequireErrorEnvelope(t, put(t, candidate, &otherSessionLogin, "", true), http.StatusNotFound, "object_upload_not_found_or_revoked")
		requireLeaseState(t, candidate.blobID, "issued")
		requireObjectCount(t, candidate, 0)
	})
	t.Run("required-header mismatch precedes claim and storage", func(t *testing.T) {
		candidate := createSlot(t, "header-mismatch", issuingLogin)
		body := httptestx.RequireErrorEnvelope(t, put(t, candidate, &issuingLogin, "application/json", true), http.StatusBadRequest, "object_upload_invalid")
		httptestx.RequireErrorDetail(t, body, "reason_code", "upload_contract_mismatch")
		requireLeaseState(t, candidate.blobID, "issued")
		requireObjectCount(t, candidate, 0)
	})
	t.Run("membership loss defeats deployment admin and conceals capability", func(t *testing.T) {
		candidate := createSlot(t, "membership-loss", issuingLogin)
		if _, err := harness.DB.ExecContext(context.Background(), `
DELETE FROM incident_memberships
 WHERE incident_id = $1
   AND user_id = $2
`, incidentID, uploader.ID); err != nil {
			t.Fatalf("remove AC-543 membership: %v", err)
		}
		httptestx.RequireErrorEnvelope(t, put(t, candidate, &issuingLogin, "", true), http.StatusNotFound, "object_upload_not_found_or_revoked")
		requireLeaseState(t, candidate.blobID, "issued")
		requireObjectCount(t, candidate, 0)
		storesupport.SeedMembershipSQL(t, harness.DB, incidentID, uploader.ID, "editor", bootstrapAdminID)
	})
	t.Run("closed incident rejects before claim and storage", func(t *testing.T) {
		candidate := createSlot(t, "closed-incident", issuingLogin)
		if _, err := harness.DB.ExecContext(context.Background(), `
UPDATE incidents
   SET status = 'closed',
       closed_at = now()
 WHERE id = $1
`, incidentID); err != nil {
			t.Fatalf("close AC-543 incident: %v", err)
		}
		httptestx.RequireErrorEnvelope(t, put(t, candidate, &issuingLogin, "", true), http.StatusConflict, "incident_closed")
		requireLeaseState(t, candidate.blobID, "issued")
		requireObjectCount(t, candidate, 0)
		if _, err := harness.DB.ExecContext(context.Background(), `
UPDATE incidents
   SET status = 'active',
       closed_at = NULL
 WHERE id = $1
`, incidentID); err != nil {
			t.Fatalf("reopen AC-543 incident: %v", err)
		}
	})
	t.Run("verification denies before admission and preserves the completed slot", func(t *testing.T) {
		candidate := createSlot(t, "verification-security", issuingLogin)
		httptestx.RequireNoContent(t, put(t, candidate, &issuingLogin, "", true))
		route := harness.Server.HTTP.URL + "/api/v1/object-blobs/" + candidate.blobID.String() + "/verify"
		body := map[string]any{"client_txn_id": "verify-denials"}
		httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route, body), http.StatusUnauthorized, "session_required")
		httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route, body, httptestx.WithCookies(issuingLogin.Session, issuingLogin.CSRF)), http.StatusForbidden, "csrf_verification_failed")
		setRole(t, "viewer")
		httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route, body, authOptions(issuingLogin)...), http.StatusForbidden, "authorization_denied")
		setRole(t, "editor")
		unknown := harness.Server.HTTP.URL + "/api/v1/object-blobs/" + uuid.NewString() + "/verify"
		httptestx.RequireErrorDetail(t, httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, unknown, body, authOptions(issuingLogin)...), http.StatusConflict, "evidence_attach_rejected"), "reason_code", "blob_not_visible")
		if _, err := harness.DB.ExecContext(context.Background(), `DELETE FROM incident_memberships WHERE incident_id=$1 AND user_id=$2`, incidentID, uploader.ID); err != nil {
			t.Fatal(err)
		}
		httptestx.RequireErrorDetail(t, httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route, body, authOptions(issuingLogin)...), http.StatusConflict, "evidence_attach_rejected"), "reason_code", "blob_not_visible")
		storesupport.SeedMembershipSQL(t, harness.DB, incidentID, uploader.ID, "editor", bootstrapAdminID)
		if _, err := harness.DB.ExecContext(context.Background(), `UPDATE incidents SET status='closed',closed_at=now() WHERE id=$1`, incidentID); err != nil {
			t.Fatal(err)
		}
		httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route, body, authOptions(issuingLogin)...), http.StatusConflict, "incident_closed")
		if _, err := harness.DB.ExecContext(context.Background(), `UPDATE incidents SET status='active',closed_at=NULL WHERE id=$1`, incidentID); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := harness.DB.QueryRowContext(context.Background(), `SELECT count(*) FROM jobs WHERE job_kind='evidence.verify_blob_v1'`).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("denials admitted %d verification Jobs", count)
		}
		requireLeaseState(t, candidate.blobID, "completed")
		requireObjectCount(t, candidate, 1)
	})
	t.Run("a corrupted verification receipt is internal_error without effects", func(t *testing.T) {
		// The receipt's request hash covers only the object_blob_id that its
		// identity already binds, so a replay can never diverge; a stored hash
		// that differs is corrupt state, not client_txn_conflict (REQ-01-706).
		candidate := createSlot(t, "verification-receipt", issuingLogin)
		httptestx.RequireNoContent(t, put(t, candidate, &issuingLogin, "", true))
		const transactionID = "verify-corrupt-receipt"
		admitted := verifyUploadedBlob(t, harness, issuingLogin, candidate.blobID.String(), transactionID, "succeeded")
		corrupted := []byte("corrupted request hash")
		if result, err := harness.DB.ExecContext(context.Background(), `
UPDATE route_idempotency
   SET request_hash = $1
 WHERE route_key = 'evidence.blobs.verify'
   AND scope_key = $2
   AND client_txn_id = $3
`, corrupted, candidate.blobID.String(), transactionID); err != nil {
			t.Fatalf("corrupt verification receipt: %v", err)
		} else if rows, err := result.RowsAffected(); err != nil || rows != 1 {
			t.Fatalf("corrupt verification receipt affected %d rows: %v", rows, err)
		}
		receipts := func() (int, string) {
			t.Helper()
			var count int
			var response string
			if err := harness.DB.QueryRowContext(context.Background(), `
SELECT count(*), COALESCE(min(response_json::text), '')
  FROM route_idempotency
 WHERE route_key = 'evidence.blobs.verify'
   AND scope_key = $1
`, candidate.blobID.String()).Scan(&count, &response); err != nil {
				t.Fatalf("read verification receipts: %v", err)
			}
			return count, response
		}
		jobs := func() int {
			t.Helper()
			var count int
			if err := harness.DB.QueryRowContext(context.Background(), `
SELECT count(*)
  FROM jobs
 WHERE job_kind = 'evidence.verify_blob_v1'
   AND handler_payload_json->>'object_blob_id' = $1
`, candidate.blobID.String()).Scan(&count); err != nil {
				t.Fatalf("count verification Jobs: %v", err)
			}
			return count
		}
		beforeReceipts, beforeResponse := receipts()
		beforeJobs := jobs()
		route := harness.Server.HTTP.URL + "/api/v1/object-blobs/" + candidate.blobID.String() + "/verify"
		body := httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route, map[string]any{"client_txn_id": transactionID}, authOptions(issuingLogin)...), http.StatusInternalServerError, "internal_error")
		if details := body["error"].(map[string]any)["details"].(map[string]any); len(details) != 0 {
			t.Fatalf("internal_error details = %#v, want empty", details)
		}
		if afterReceipts, afterResponse := receipts(); afterReceipts != beforeReceipts || afterResponse != beforeResponse {
			t.Fatalf("verification receipts changed: before %d %s, after %d %s", beforeReceipts, beforeResponse, afterReceipts, afterResponse)
		}
		if afterJobs := jobs(); afterJobs != beforeJobs || beforeJobs != 1 {
			t.Fatalf("verification Jobs before %d, after %d, want one Job %v", beforeJobs, afterJobs, admitted["job_id"])
		}
		var stored []byte
		if err := harness.DB.QueryRowContext(context.Background(), `
SELECT request_hash
  FROM route_idempotency
 WHERE route_key = 'evidence.blobs.verify'
   AND scope_key = $1
   AND client_txn_id = $2
`, candidate.blobID.String(), transactionID).Scan(&stored); err != nil {
			t.Fatalf("read corrupted receipt: %v", err)
		}
		if string(stored) != string(corrupted) {
			t.Fatalf("corrupted receipt hash was rewritten to %x", stored)
		}
	})
	for _, role := range []string{"editor", "reviewer", "admin"} {
		t.Run(role+" may use one capability exactly once", func(t *testing.T) {
			setRole(t, role)
			candidate := createSlot(t, "allowed-"+role, issuingLogin)
			httptestx.RequireNoContent(t, put(t, candidate, &issuingLogin, "", true))
			requireLeaseState(t, candidate.blobID, "completed")
			requireObjectCount(t, candidate, 1)
			verifyUploadedBlob(t, harness, issuingLogin, candidate.blobID.String(), "verify-allowed-"+role, "succeeded")
			httptestx.RequireErrorEnvelope(t, put(t, candidate, &issuingLogin, "", true), http.StatusNotFound, "object_upload_not_found_or_revoked")
			requireLeaseState(t, candidate.blobID, "completed")
			requireObjectCount(t, candidate, 1)
		})
	}
}

func TestAttachRouteContract_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	testDB := runtime.PrepareIsolatedDatabase(t, "evidence_lifecycle-attach-route-contract")
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "evidence_lifecycle-attach-route-contract", Database: testDB, TestRouteMode: appserver.TestRouteModeDisabled})
	login, adminID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	objectStoreAdmin := authflowtest.SeedLocalUserRecord(t, harness.DB, "evidence_lifecycle-object-store-admin@example.test", "EvidenceLifecycle Object Store Admin", "EvidenceLifecycleObjectStoreAdmin1!", false, true, true)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-evidence_lifecycle-attach-route-incident",
		"incident_key":  "evidence_lifecycle-attach-route",
		"title":         "Evidence attach route contract",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	otherIncident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-evidence_lifecycle-attach-route-other",
		"incident_key":  "evidence_lifecycle-attach-route-other",
		"title":         "Evidence attach route other",
	})
	otherIncidentID := storesupport.MustUUID(t, otherIncident["incident_id"].(string))

	recordID := uuid.New()
	seedEvidenceRecord(t, harness, incidentID, adminID, recordID)
	availableBlobID := insertRouteBlob(t, harness, incidentID, adminID, "available")
	attachURL := harness.Server.HTTP.URL + "/api/v1/evidence-records/" + recordID.String() + "/attach-blob"

	for _, tc := range []struct {
		name string
		body string
	}{
		{name: "array", body: `[]`},
		{name: "missing object_blob_id", body: `{"base_row_version":1,"client_txn_id":"txn-route-shape"}`},
		{name: "missing base_row_version", body: `{"object_blob_id":"` + availableBlobID.String() + `","client_txn_id":"txn-route-shape"}`},
		{name: "missing client_txn_id", body: `{"object_blob_id":"` + availableBlobID.String() + `","base_row_version":1}`},
		{name: "null client_txn_id", body: `{"object_blob_id":"` + availableBlobID.String() + `","base_row_version":1,"client_txn_id":null}`},
		{name: "unknown member", body: `{"object_blob_id":"` + availableBlobID.String() + `","base_row_version":1,"client_txn_id":"txn-route-shape","extra":true}`},
	} {
		t.Run("shape "+tc.name, func(t *testing.T) {
			httptestx.RequireErrorEnvelope(t, httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, attachURL, tc.body, authOptions(login)...), http.StatusBadRequest, "invalid_mutation_payload")
		})
	}

	t.Run("viewer cannot attach", func(t *testing.T) {
		viewer := authflowtest.SeedLocalUserRecord(t, harness.DB, "evidence_lifecycle-attach-viewer@example.test", "EvidenceLifecycle Attach Viewer", "EvidenceLifecycleAttachViewer1!", false, false, true)
		storesupport.SeedMembershipSQL(t, harness.DB, incidentID, viewer.ID, "viewer", adminID)
		viewerLogin := authflowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, "evidence_lifecycle-attach-viewer@example.test", "EvidenceLifecycleAttachViewer1!", nil)
		resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, attachURL, map[string]any{
			"object_blob_id":   availableBlobID.String(),
			"base_row_version": 1,
			"client_txn_id":    "txn-evidence_lifecycle-viewer-denied",
		}, authOptions(viewerLogin)...)
		httptestx.RequireErrorEnvelope(t, resp, http.StatusForbidden, "authorization_denied")
		requireEvidenceStates(t, harness, recordID, "received", "pending")
	})

	t.Run("route-owned failures use canonical envelopes", func(t *testing.T) {
		cases := []struct {
			name       string
			blobID     uuid.UUID
			base       int
			wantStatus int
			wantCode   string
			wantReason string
		}{
			{name: "row version conflict", blobID: availableBlobID, base: 9, wantStatus: http.StatusConflict, wantCode: "row_version_conflict"},
			{name: "missing blob", blobID: uuid.New(), base: 1, wantStatus: http.StatusConflict, wantCode: "evidence_attach_rejected", wantReason: evidence.AttachReasonBlobNotVisible},
			{name: "foreign blob", blobID: insertRouteBlob(t, harness, otherIncidentID, adminID, "available"), base: 1, wantStatus: http.StatusConflict, wantCode: "evidence_attach_rejected", wantReason: evidence.AttachReasonBlobNotVisible},
			{name: "pending blob", blobID: insertRouteBlob(t, harness, incidentID, adminID, "pending"), base: 1, wantStatus: http.StatusConflict, wantCode: "evidence_attach_rejected", wantReason: "blob_pending"},
			{name: "failed blob", blobID: insertRouteBlob(t, harness, incidentID, adminID, "failed"), base: 1, wantStatus: http.StatusConflict, wantCode: "evidence_attach_rejected", wantReason: "blob_failed"},
			{name: "quarantined blob", blobID: insertRouteBlob(t, harness, incidentID, adminID, "quarantined"), base: 1, wantStatus: http.StatusConflict, wantCode: "evidence_attach_rejected", wantReason: "blob_quarantined"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, attachURL, map[string]any{
					"object_blob_id":   tc.blobID.String(),
					"base_row_version": tc.base,
					"client_txn_id":    "txn-evidence_lifecycle-route-" + strings.ReplaceAll(tc.name, " ", "-"),
				}, authOptions(login)...)
				body := httptestx.RequireErrorEnvelope(t, resp, tc.wantStatus, tc.wantCode)
				if tc.wantReason != "" {
					details := body["error"].(map[string]any)["details"].(map[string]any)
					if got := details["reason_code"]; got != tc.wantReason {
						t.Fatalf("reason_code got %v want %s", got, tc.wantReason)
					}
				}
				requireEvidenceStates(t, harness, recordID, "received", "pending")
			})
		}
	})

	t.Run("divergent replay is rejected through HTTP", func(t *testing.T) {
		replayRecordID := uuid.New()
		seedEvidenceRecord(t, harness, incidentID, adminID, replayRecordID)
		firstBlobID := insertRouteBlob(t, harness, incidentID, adminID, "available")
		replayURL := harness.Server.HTTP.URL + "/api/v1/evidence-records/" + replayRecordID.String() + "/attach-blob"
		body := map[string]any{"object_blob_id": firstBlobID.String(), "base_row_version": 1, "client_txn_id": "txn-evidence_lifecycle-route-divergent"}
		first := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, replayURL, body, authOptions(login)...), http.StatusOK)["data"].(map[string]any)
		beforeRevisions := countEvidenceRevisions(t, harness, replayRecordID)
		secondBlobID := insertRouteBlob(t, harness, incidentID, adminID, "available")
		resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, replayURL, map[string]any{
			"object_blob_id":   secondBlobID.String(),
			"base_row_version": 2,
			"client_txn_id":    "txn-evidence_lifecycle-route-divergent",
		}, authOptions(login)...)
		httptestx.RequireErrorEnvelope(t, resp, http.StatusConflict, "client_txn_conflict")
		if got := countEvidenceRevisions(t, harness, replayRecordID); got != beforeRevisions {
			t.Fatalf("divergent replay changed revision count: got %d want %d", got, beforeRevisions)
		}
		if got := countEvidenceBlobLinks(t, harness, replayRecordID); got != 1 {
			t.Fatalf("divergent replay changed blob link count: got %d want 1", got)
		}
		if first["object_blob_id"] != firstBlobID.String() {
			t.Fatalf("first attach object_blob_id got %#v want %s", first["object_blob_id"], firstBlobID)
		}
	})
	// The application-process lease intentionally forbids overlapping runtimes on
	// one database. The dependency-error cases below replace the server with
	// different object-store adapters, so release the contract fixture server first.
	harness.Server.Close()

	t.Run("object-store dependency errors use owner public mapping", func(t *testing.T) {
		requireObjectStoreDependencyErrorsUseOwnerPublicMapping(
			t,
			func(t testing.TB, prefix string, store objectstore.Store) *appsupport.ServerHarness {
				return runtime.StartServer(t, appsupport.ServerOptions{Prefix: prefix, Database: testDB, ObjectStore: store, TestRouteMode: appserver.TestRouteModeDisabled})
			},
			ObjectStoreDependencyAdmin{
				email:    objectStoreAdmin.Email,
				password: "EvidenceLifecycleObjectStoreAdmin1!",
				userID:   objectStoreAdmin.ID,
			},
		)
	})
}
