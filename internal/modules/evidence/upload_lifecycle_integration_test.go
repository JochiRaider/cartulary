package evidence_test

// Evidence upload lifecycle and atomic-create contracts.
import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/modules/evidence/testsupport/blobfixture"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

func TestObjectUploadAtomicEvidenceCreate_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "evidence-atomic-initial-blob-create", TestRouteMode: appserver.TestRouteModeDisabled})
	login, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-evidence-atomic-create-incident",
		"incident_key":  "evidence-atomic-create",
		"title":         "Evidence atomic initial blob create",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	payload := []byte("atomic evidence object")
	sum := sha256.Sum256(payload)

	createSlot := func(clientTxnID string) map[string]any {
		response := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/object-blobs", map[string]any{
			"incident_id":       incidentID.String(),
			"client_txn_id":     clientTxnID,
			"byte_size":         len(payload),
			"filename_hint":     "atomic.txt",
			"content_type_hint": "text/plain",
			"sha256_hex":        fmt.Sprintf("%x", sum[:]),
		}, authOptions(login)...)
		return httptestx.RequireSuccessEnvelope(t, response, http.StatusCreated)["data"].(map[string]any)
	}

	pending := createSlot("txn-evidence-atomic-create-pending-slot")
	pendingCreate := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/views/cartulary.view.evidence.v1/rows", map[string]any{
		"client_txn_id":                   "txn-evidence-atomic-create-pending-row",
		"evidence.initial_object_blob_id": pending["object_blob_id"],
	}, authOptions(login)...)
	pendingError := httptestx.RequireErrorEnvelope(t, pendingCreate, http.StatusConflict, "evidence_attach_rejected")
	httptestx.RequireErrorDetail(t, pendingError, "reason_code", "blob_pending")

	slot := createSlot("txn-evidence-atomic-create-slot")
	target := slot["upload_target"].(map[string]any)
	putObject(t, harness.Server.HTTP.URL, target["href"].(string), payload, "text/plain", login)
	verifyUploadedBlob(t, harness, login, slot["object_blob_id"], "verify-atomic-create", "succeeded")
	createBody := map[string]any{
		"client_txn_id":                   "txn-evidence-atomic-create-row",
		"evidence.initial_object_blob_id": slot["object_blob_id"],
	}
	createResponse := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/views/cartulary.view.evidence.v1/rows", createBody, authOptions(login)...)
	createData := httptestx.RequireSuccessEnvelope(t, createResponse, http.StatusCreated)["data"].(map[string]any)
	if _, exposed := createData["object_blob_id"]; exposed {
		t.Fatalf("generic create response exposed sibling object_blob_id: %#v", createData)
	}
	row := createData["row"].(map[string]any)
	recordID := storesupport.MustUUID(t, row["record_id"].(string))
	cells := row["cells"].(map[string]any)
	if lifecycle := cells["evidence.lifecycle_state"].(map[string]any)["value"]; lifecycle != "requested" {
		t.Fatalf("blob-backed create lifecycle = %#v, want requested", lifecycle)
	}
	if got := countEvidenceBlobLinks(t, harness, recordID); got != 1 {
		t.Fatalf("blob-backed create links = %d, want 1", got)
	}
	if got := countEvidenceRevisions(t, harness, recordID); got != 1 {
		t.Fatalf("blob-backed create revisions = %d, want 1", got)
	}

	replayResponse := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/views/cartulary.view.evidence.v1/rows", createBody, authOptions(login)...)
	replayData := httptestx.RequireSuccessEnvelope(t, replayResponse, http.StatusOK)["data"].(map[string]any)
	if replayData["change_set_id"] != createData["change_set_id"] {
		t.Fatalf("replay change_set_id = %#v, want %#v", replayData["change_set_id"], createData["change_set_id"])
	}

	reuseResponse := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/views/cartulary.view.evidence.v1/rows", map[string]any{
		"client_txn_id":                   "txn-evidence-atomic-create-reuse",
		"evidence.title":                  "must not commit",
		"evidence.initial_object_blob_id": slot["object_blob_id"],
	}, authOptions(login)...)
	reuseError := httptestx.RequireErrorEnvelope(t, reuseResponse, http.StatusConflict, "evidence_attach_rejected")
	httptestx.RequireErrorDetail(t, reuseError, "reason_code", evidence.AttachReasonBlobNotVisible)
	var rowCount int
	if err := harness.DB.QueryRowContext(context.Background(), `
SELECT count(*)
  FROM evidence
 WHERE incident_id = $1
`, incidentID).Scan(&rowCount); err != nil {
		t.Fatalf("count Evidence rows: %v", err)
	}
	if rowCount != 1 {
		t.Fatalf("Evidence row count after losing create = %d, want 1", rowCount)
	}

	t.Run("incomplete transfer cannot finalize stored bytes", func(t *testing.T) {
		incomplete := createSlot("txn-evidence-incomplete-transfer")
		putObject(t, harness.Server.HTTP.URL, incomplete["upload_target"].(map[string]any)["href"].(string), payload, "text/plain", login)
		// Model object storage accepting bytes before lease completion commits.
		if _, err := harness.DB.ExecContext(context.Background(), `UPDATE evidence_object_upload_leases SET lease_state = 'claimed', completed_at = NULL WHERE object_blob_id = $1`, incomplete["object_blob_id"]); err != nil {
			t.Fatal(err)
		}
		response := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/views/cartulary.view.evidence.v1/rows", map[string]any{
			"client_txn_id": "txn-evidence-incomplete-create", "evidence.initial_object_blob_id": incomplete["object_blob_id"],
		}, authOptions(login)...)
		httptestx.RequireErrorDetail(t, httptestx.RequireErrorEnvelope(t, response, http.StatusConflict, "evidence_attach_rejected"), "reason_code", "blob_pending")
		var associations int
		if err := harness.DB.QueryRowContext(context.Background(), `SELECT count(*) FROM evidence WHERE object_blob_id = $1`, incomplete["object_blob_id"]).Scan(&associations); err != nil {
			t.Fatal(err)
		}
		if associations != 0 {
			t.Fatalf("incomplete-lease denial changed associations=%d", associations)
		}
	})

	for _, operation := range []string{"create", "attach"} {
		for _, mismatch := range []string{"size", "hash"} {
			t.Run(operation+" terminal "+mismatch+" mismatch has no association", func(t *testing.T) {
				candidate := createSlot("txn-integrity-" + operation + "-" + mismatch)
				putObject(t, harness.Server.HTTP.URL, candidate["upload_target"].(map[string]any)["href"].(string), payload, "text/plain", login)
				var key string
				if err := harness.DB.QueryRowContext(context.Background(), `SELECT storage_key FROM object_blobs WHERE object_blob_id=$1`, candidate["object_blob_id"]).Scan(&key); err != nil {
					t.Fatal(err)
				}
				changed := append([]byte(nil), payload...)
				if mismatch == "size" {
					changed = append(changed, 'x')
				} else {
					changed[0] = 'x'
				}
				if err := harness.ObjectStore.PutObject(context.Background(), key, bytes.NewReader(changed), int64(len(changed)), "text/plain"); err != nil {
					t.Fatal(err)
				}
				route := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID.String() + "/views/cartulary.view.evidence.v1/rows"
				body := map[string]any{"client_txn_id": "txn-finalize-integrity-" + operation + "-" + mismatch, "evidence.initial_object_blob_id": candidate["object_blob_id"]}
				if operation == "attach" {
					metadata := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route, map[string]any{"client_txn_id": "txn-integrity-metadata-" + mismatch, "evidence.title": "Retained metadata"}, authOptions(login)...)
					row := httptestx.RequireSuccessEnvelope(t, metadata, http.StatusCreated)["data"].(map[string]any)["row"].(map[string]any)
					route = harness.Server.HTTP.URL + "/api/v1/evidence-records/" + row["record_id"].(string) + "/attach-blob"
					body = map[string]any{"client_txn_id": "txn-integrity-attach-" + mismatch, "object_blob_id": candidate["object_blob_id"], "base_row_version": row["row_version"]}
				}
				job := verifyUploadedBlob(t, harness, login, candidate["object_blob_id"], "verify-integrity-"+operation+"-"+mismatch, "failed")
				summary := job["error_summary"].(map[string]any)
				if summary["details"].(map[string]any)["reason_code"] != "accepted_contract_mismatch" {
					t.Fatal("mismatch Job did not retain the exact failure")
				}
				response := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route, body, authOptions(login)...)
				httptestx.RequireErrorDetail(t, httptestx.RequireErrorEnvelope(t, response, http.StatusConflict, "evidence_attach_rejected"), "reason_code", "blob_failed")
				var state, reason string
				var associations int
				if err := harness.DB.QueryRowContext(context.Background(), `SELECT upload_state,terminal_reason,(SELECT count(*) FROM evidence WHERE object_blob_id=$1) FROM object_blobs WHERE object_blob_id=$1`, candidate["object_blob_id"]).Scan(&state, &reason, &associations); err != nil {
					t.Fatal(err)
				}
				want := "declared_size_mismatch"
				if mismatch == "hash" {
					want = "expected_sha256_mismatch"
				}
				if state != "failed" || reason != want || associations != 0 {
					t.Fatalf("integrity state=%s reason=%s associations=%d", state, reason, associations)
				}
			})
		}
	}
	t.Run("concurrent atomic creates associate the uploaded blob once", func(t *testing.T) {
		candidate := createSlot("txn-concurrent-blob")
		putObject(t, harness.Server.HTTP.URL, candidate["upload_target"].(map[string]any)["href"].(string), payload, "text/plain", login)
		verifyUploadedBlob(t, harness, login, candidate["object_blob_id"], "verify-"+candidate["object_blob_id"].(string), "succeeded")
		responses := concurrentEvidenceCreates(t,
			harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/views/cartulary.view.evidence.v1/rows",
			[]map[string]any{
				{"client_txn_id": "txn-concurrent-create-0", "evidence.initial_object_blob_id": candidate["object_blob_id"]},
				{"client_txn_id": "txn-concurrent-create-1", "evidence.initial_object_blob_id": candidate["object_blob_id"]},
			}, login)
		accepted := 0
		for _, response := range responses {
			if response.StatusCode == http.StatusCreated {
				accepted++
				httptestx.RequireSuccessEnvelope(t, response, http.StatusCreated)
			} else {
				httptestx.RequireErrorDetail(t, httptestx.RequireErrorEnvelope(t, response, http.StatusConflict, "evidence_attach_rejected"), "reason_code", evidence.AttachReasonBlobNotVisible)
			}
		}
		var links int
		if err := harness.DB.QueryRowContext(context.Background(), `SELECT count(*) FROM evidence WHERE object_blob_id=$1`, candidate["object_blob_id"]).Scan(&links); err != nil {
			t.Fatal(err)
		}
		if accepted != 1 || links != 1 {
			t.Fatalf("atomic winners=%d associations=%d", accepted, links)
		}
	})

	t.Run("concurrent exact atomic creates return one receipt", func(t *testing.T) {
		candidate := createSlot("txn-concurrent-exact-blob")
		putObject(t, harness.Server.HTTP.URL, candidate["upload_target"].(map[string]any)["href"].(string), payload, "text/plain", login)
		verifyUploadedBlob(t, harness, login, candidate["object_blob_id"], "verify-"+candidate["object_blob_id"].(string), "succeeded")
		body := map[string]any{"client_txn_id": "txn-concurrent-exact-create", "evidence.initial_object_blob_id": candidate["object_blob_id"]}
		responses := concurrentEvidenceCreates(t,
			harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/views/cartulary.view.evidence.v1/rows",
			[]map[string]any{body, body}, login)
		var changeSet any
		for _, response := range responses {
			status := response.StatusCode
			data := httptestx.RequireSuccessEnvelope(t, response, status)["data"].(map[string]any)
			if status != http.StatusCreated && status != http.StatusOK {
				t.Fatalf("unexpected concurrent create status: %d", status)
			}
			if changeSet == nil {
				changeSet = data["change_set_id"]
			} else if data["change_set_id"] != changeSet {
				t.Fatal("concurrent exact create produced a different receipt")
			}
		}
		var links int
		if err := harness.DB.QueryRowContext(context.Background(), `SELECT count(*) FROM evidence WHERE object_blob_id=$1`, candidate["object_blob_id"]).Scan(&links); err != nil {
			t.Fatal(err)
		}
		if links != 1 {
			t.Fatalf("exact create associations=%d", links)
		}
	})

	for _, operation := range []string{"create", "attach"} {
		t.Run(operation+" missing verification remains effect-free", func(t *testing.T) {
			missing := createSlot("txn-evidence-missing-bytes-" + operation)
			putObject(t, harness.Server.HTTP.URL, missing["upload_target"].(map[string]any)["href"].(string), payload, "text/plain", login)
			var storageKey string
			if err := harness.DB.QueryRowContext(context.Background(), `SELECT storage_key FROM object_blobs WHERE object_blob_id = $1`, missing["object_blob_id"]).Scan(&storageKey); err != nil {
				t.Fatal(err)
			}
			deleteBlobObject(t, harness, storageKey)
			route := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID.String() + "/views/cartulary.view.evidence.v1/rows"
			body := map[string]any{"client_txn_id": "txn-evidence-missing-finalize-" + operation, "evidence.initial_object_blob_id": missing["object_blob_id"]}
			if operation == "attach" {
				metadata := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route, map[string]any{"client_txn_id": "txn-evidence-missing-metadata", "evidence.title": "awaiting bytes"}, authOptions(login)...)
				metadataRow := httptestx.RequireSuccessEnvelope(t, metadata, http.StatusCreated)["data"].(map[string]any)["row"].(map[string]any)
				route = harness.Server.HTTP.URL + "/api/v1/evidence-records/" + metadataRow["record_id"].(string) + "/attach-blob"
				body = map[string]any{"client_txn_id": "txn-evidence-missing-finalize-attach", "object_blob_id": missing["object_blob_id"], "base_row_version": metadataRow["row_version"]}
			}
			job := verifyUploadedBlob(t, harness, login, missing["object_blob_id"], "verify-missing-"+operation, "failed")
			if job["error_summary"].(map[string]any)["details"].(map[string]any)["reason_code"] != "blob_pending" {
				t.Fatal("missing stored bytes did not remain pending")
			}
			for attempt := 1; attempt <= 4; attempt++ {
				response := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route, body, authOptions(login)...)
				httptestx.RequireErrorDetail(t, httptestx.RequireErrorEnvelope(t, response, http.StatusConflict, "evidence_attach_rejected"), "reason_code", "blob_pending")
				var state string
				var associations int
				if err := harness.DB.QueryRowContext(context.Background(), `SELECT upload_state,(SELECT count(*) FROM evidence WHERE object_blob_id=$1) FROM object_blobs WHERE object_blob_id=$1`, missing["object_blob_id"]).Scan(&state, &associations); err != nil {
					t.Fatal(err)
				}
				if state != "pending" || associations != 0 {
					t.Fatalf("attempt %d changed state=%s associations=%d", attempt, state, associations)
				}
			}
		})
	}
}

func TestObjectUploadCapabilityRoute_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "evidence_lifecycle-object-upload-capability", TestRouteMode: appserver.TestRouteModeDisabled})
	login, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-evidence_lifecycle-upload-capability-incident",
		"incident_key":  "evidence_lifecycle-upload-capability",
		"title":         "Evidence upload capability",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))

	createSlot := func(t *testing.T, txn string) map[string]any {
		t.Helper()
		resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/object-blobs", map[string]any{
			"incident_id":       incidentID.String(),
			"client_txn_id":     txn,
			"byte_size":         5,
			"filename_hint":     "capability.txt",
			"content_type_hint": "text/plain",
		}, authOptions(login)...)
		data := httptestx.RequireSuccessEnvelope(t, resp, http.StatusCreated)["data"].(map[string]any)
		target := data["upload_target"].(map[string]any)
		href, _ := target["href"].(string)
		if !strings.HasPrefix(href, "/api/v1/object-uploads/upl_") || strings.Contains(href, "://") {
			t.Fatalf("upload target must be an opaque same-origin capability: %#v", target)
		}
		return data
	}
	// putUploadBody sends a body of unknown length (chunked, no
	// Content-Length) unless body is a *strings.Reader.
	putUploadBody := func(t *testing.T, href string, body io.Reader) *http.Response {
		t.Helper()
		req, err := http.NewRequest(http.MethodPut, harness.Server.HTTP.URL+href, body)
		if err != nil {
			t.Fatalf("create upload request: %v", err)
		}
		req.Header.Set("Content-Type", "text/plain")
		for _, option := range authOptions(login) {
			option(req)
		}
		return httptestx.Do(t, http.DefaultClient, req)
	}
	putUpload := func(t *testing.T, href string, payload string) *http.Response {
		t.Helper()
		return putUploadBody(t, href, strings.NewReader(payload))
	}

	malformed := putUpload(t, "/api/v1/object-uploads/not-a-token", "hello")
	httptestx.RequireErrorEnvelope(t, malformed, http.StatusNotFound, "object_upload_not_found_or_revoked")

	undersizeData := createSlot(t, "txn-evidence_lifecycle-upload-capability-undersize")
	undersizeTarget := undersizeData["upload_target"].(map[string]any)
	undersizeResp := putUpload(t, undersizeTarget["href"].(string), "hell")
	undersizeBody := httptestx.RequireErrorEnvelope(t, undersizeResp, http.StatusBadRequest, "object_upload_invalid")
	httptestx.RequireErrorDetail(t, undersizeBody, "reason_code", "byte_size_mismatch")
	httptestx.RequireErrorDetail(t, undersizeBody, "requested_byte_size", float64(4))
	httptestx.RequireErrorDetail(t, undersizeBody, "contracted_byte_size", float64(5))

	oversizeData := createSlot(t, "txn-evidence_lifecycle-upload-capability-oversize")
	oversizeTarget := oversizeData["upload_target"].(map[string]any)
	oversizeResp := putUpload(t, oversizeTarget["href"].(string), "helloo")
	oversizeBody := httptestx.RequireErrorEnvelope(t, oversizeResp, http.StatusRequestEntityTooLarge, "request_body_too_large")
	httptestx.RequireErrorDetail(t, oversizeBody, "reason_code", "byte_size_exceeds_contract")
	httptestx.RequireErrorDetail(t, oversizeBody, "requested_byte_size", float64(6))
	httptestx.RequireErrorDetail(t, oversizeBody, "contracted_byte_size", float64(5))

	lengthlessData := createSlot(t, "txn-evidence_lifecycle-upload-capability-lengthless")
	lengthlessTarget := lengthlessData["upload_target"].(map[string]any)
	lengthlessResp := putUploadBody(t, lengthlessTarget["href"].(string), io.MultiReader(strings.NewReader("hello")))
	lengthlessBody := httptestx.RequireErrorEnvelope(t, lengthlessResp, http.StatusLengthRequired, "object_upload_length_required")
	httptestx.RequireErrorDetail(t, lengthlessBody, "reason_code", "content_length_required")

	wrongStateData := createSlot(t, "txn-evidence_lifecycle-upload-capability-wrong-state")
	wrongStateBlobID := storesupport.MustUUID(t, wrongStateData["object_blob_id"].(string))
	blobfixture.Move(t, harness.Pool, wrongStateBlobID, "available")
	wrongStateTarget := wrongStateData["upload_target"].(map[string]any)
	wrongStateResp := putUpload(t, wrongStateTarget["href"].(string), "hello")
	wrongStateBody := httptestx.RequireErrorEnvelope(t, wrongStateResp, http.StatusConflict, "object_upload_rejected")
	httptestx.RequireErrorDetail(t, wrongStateBody, "reason_code", "blob_not_pending")

	successData := createSlot(t, "txn-evidence_lifecycle-upload-capability-success")
	successTarget := successData["upload_target"].(map[string]any)
	successResp := putUpload(t, successTarget["href"].(string), "hello")
	httptestx.RequireNoContent(t, successResp)
	// Losing the transfer acknowledgement does not make PUT replayable.
	repeated := putUpload(t, successTarget["href"].(string), "hello")
	httptestx.RequireErrorEnvelope(t, repeated, http.StatusNotFound, "object_upload_not_found_or_revoked")
}

func TestExpiredSlotReplay_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "evidence_lifecycle-expired-slot-replay", TestRouteMode: appserver.TestRouteModeDisabled})
	login, adminID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-evidence_lifecycle-expired-slot-incident",
		"incident_key":  "evidence_lifecycle-expired-slot",
		"title":         "Evidence expired slot replay",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))

	issuedAt := time.Now().UTC().Add(time.Minute).Truncate(time.Second)
	appserver.SetClockFixed(t, harness.Server, issuedAt)
	createBody := map[string]any{
		"incident_id":       incidentID.String(),
		"client_txn_id":     "txn-evidence_lifecycle-expired-slot",
		"byte_size":         17,
		"filename_hint":     " expired.txt ",
		"content_type_hint": "text/plain",
	}
	createResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/object-blobs", createBody, authOptions(login)...)
	createData := httptestx.RequireSuccessEnvelope(t, createResp, http.StatusCreated)["data"].(map[string]any)
	requireCreateExpiry(t, createData, "target_expires_at", issuedAt.Add(60*time.Minute))
	requireCreateExpiry(t, createData, "pending_expires_at", issuedAt.Add(24*time.Hour))

	replayAt := issuedAt.Add(61 * time.Minute)
	extendSessionForClockJump(t, harness, adminID, replayAt.Add(30*time.Minute))
	appserver.SetClockFixed(t, harness.Server, replayAt)
	replayResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/object-blobs", createBody, authOptions(login)...)
	replayData := httptestx.RequireSuccessEnvelope(t, replayResp, http.StatusOK)["data"].(map[string]any)
	for _, key := range []string{"object_blob_id", "target_expires_at", "pending_expires_at"} {
		if replayData[key] != createData[key] {
			t.Fatalf("expired replay refreshed %s: replay=%#v create=%#v", key, replayData, createData)
		}
	}
	replayedTarget := mustParseTime(t, replayData["target_expires_at"].(string))
	if !replayedTarget.Before(replayAt) {
		t.Fatalf("replayed target should remain expired: got %s replay_at %s", replayedTarget, replayAt)
	}
	replayedUploadTarget := replayData["upload_target"].(map[string]any)
	replayedHref, _ := replayedUploadTarget["href"].(string)
	expiredReq, err := http.NewRequest(http.MethodPut, harness.Server.HTTP.URL+replayedHref, strings.NewReader(strings.Repeat("x", 17)))
	if err != nil {
		t.Fatalf("create expired upload request: %v", err)
	}
	expiredReq.Header.Set("Content-Type", "text/plain")
	for _, option := range authOptions(login) {
		option(expiredReq)
	}
	expiredUpload := httptestx.Do(t, http.DefaultClient, expiredReq)
	httptestx.RequireErrorEnvelope(t, expiredUpload, http.StatusGone, "object_upload_expired")

	freshBody := map[string]any{
		"incident_id":       incidentID.String(),
		"client_txn_id":     "txn-evidence_lifecycle-expired-slot-fresh",
		"byte_size":         17,
		"filename_hint":     " expired.txt ",
		"content_type_hint": "text/plain",
	}
	freshResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/object-blobs", freshBody, authOptions(login)...)
	freshData := httptestx.RequireSuccessEnvelope(t, freshResp, http.StatusCreated)["data"].(map[string]any)
	if freshData["object_blob_id"] == createData["object_blob_id"] {
		t.Fatalf("fresh client_txn_id reused expired object_blob_id: %#v", freshData)
	}
	requireCreateExpiry(t, freshData, "target_expires_at", replayAt.Add(60*time.Minute))
	requireCreateExpiry(t, freshData, "pending_expires_at", replayAt.Add(24*time.Hour))
	if got := countObjectBlobs(t, harness, incidentID); got != 2 {
		t.Fatalf("fresh target should create exactly one additional blob slot: got %d want 2", got)
	}
	// Completed bytes remain finalizable after the single-use target expires.
	freshTarget := freshData["upload_target"].(map[string]any)
	putObject(t, harness.Server.HTTP.URL, freshTarget["href"].(string), []byte(strings.Repeat("x", 17)), "text/plain", login)
	finalizeAt := replayAt.Add(61 * time.Minute)
	extendSessionForClockJump(t, harness, adminID, finalizeAt.Add(48*time.Hour))
	appserver.SetClockFixed(t, harness.Server, finalizeAt)
	verifyUploadedBlob(t, harness, login, freshData["object_blob_id"], "verify-expired-target", "succeeded")
	createRoute := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID.String() + "/views/cartulary.view.evidence.v1/rows"
	completed := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, createRoute, map[string]any{"client_txn_id": "txn-expired-target-completed", "evidence.initial_object_blob_id": freshData["object_blob_id"]}, authOptions(login)...)
	httptestx.RequireSuccessEnvelope(t, completed, http.StatusCreated)

	// The separate pending deadline ends eligibility even for completed bytes.
	freshBody["client_txn_id"] = "txn-pending-deadline-slot"
	pendingResponse := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/object-blobs", freshBody, authOptions(login)...)
	pendingData := httptestx.RequireSuccessEnvelope(t, pendingResponse, http.StatusCreated)["data"].(map[string]any)
	putObject(t, harness.Server.HTTP.URL, pendingData["upload_target"].(map[string]any)["href"].(string), []byte(strings.Repeat("x", 17)), "text/plain", login)
	verifyUploadedBlob(t, harness, login, pendingData["object_blob_id"], "verify-pending-expiry", "succeeded")
	extendSessionForClockJump(t, harness, adminID, finalizeAt.Add(48*time.Hour))
	appserver.SetClockFixed(t, harness.Server, finalizeAt.Add(25*time.Hour))
	expiredFinalize := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, createRoute, map[string]any{"client_txn_id": "txn-pending-deadline-finalize", "evidence.initial_object_blob_id": pendingData["object_blob_id"]}, authOptions(login)...)
	httptestx.RequireErrorDetail(t, httptestx.RequireErrorEnvelope(t, expiredFinalize, http.StatusConflict, "evidence_attach_rejected"), "reason_code", "blob_failed")
	var associations int
	if err := harness.DB.QueryRowContext(context.Background(), `SELECT count(*) FROM evidence WHERE object_blob_id=$1`, pendingData["object_blob_id"]).Scan(&associations); err != nil {
		t.Fatal(err)
	}
	if associations != 0 {
		t.Fatalf("expired pending blob associations=%d", associations)
	}

}

func concurrentEvidenceCreates(t *testing.T, route string, bodies []map[string]any, login authcookietest.AuthCookies) []*http.Response {
	t.Helper()
	requests := make([]*http.Request, len(bodies))
	for index, body := range bodies {
		request := httptestx.NewJSONRequest(t, http.MethodPost, route, body).WithContext(t.Context())
		for _, option := range authOptions(login) {
			option(request)
		}
		requests[index] = request
	}
	type outcome struct {
		response *http.Response
		err      error
	}
	outcomes := make(chan outcome, len(requests))
	for _, request := range requests {
		go func(request *http.Request) {
			response, err := http.DefaultClient.Do(request)
			outcomes <- outcome{response: response, err: err}
		}(request)
	}
	responses := make([]*http.Response, 0, len(requests))
	failed := false
	for range requests {
		result := <-outcomes
		if result.response != nil {
			t.Cleanup(func() { _ = result.response.Body.Close() })
		}
		if result.err != nil {
			t.Errorf("concurrent Evidence create: %v", result.err)
			failed = true
		}
		responses = append(responses, result.response)
	}
	if failed {
		t.FailNow()
	}
	return responses
}
