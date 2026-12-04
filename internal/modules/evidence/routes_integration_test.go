package evidence_test

// Shared Evidence route fixtures and OpenAPI contract.
import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/evidence/blobref"
	"github.com/JochiRaider/cartulary/internal/modules/evidence/harnesscontrol"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/google/uuid"
)

func TestEvidenceOpenAPIIncludesRouteFamily(t *testing.T) {
	//cartulary:reads contracts/openapi/cartulary.openapi.yaml
	data, err := os.ReadFile(checkout.Path(t, "contracts/openapi/cartulary.openapi.yaml"))
	if err != nil {
		t.Fatalf("read openapi contract: %v", err)
	}
	var document struct {
		Paths      map[string]map[string]json.RawMessage `json:"paths"`
		Components struct {
			Schemas map[string]struct {
				Properties map[string]map[string]any `json:"properties"`
				Required   []string                  `json:"required"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("decode openapi contract: %v", err)
	}
	create := document.Components.Schemas["EvidenceCreateRequest"]
	wantOwner := map[string]any{"type": []any{"string", "null"}, "format": "uuid"}
	if !reflect.DeepEqual(create.Properties["evidence.owner_user_id"], wantOwner) || !reflect.DeepEqual(create.Required, []string{"client_txn_id"}) {
		t.Fatalf("Evidence owner create schema=%#v required=%#v", create.Properties["evidence.owner_user_id"], create.Required)
	}
	for _, route := range []struct{ path, method, operation string }{
		{"/api/v1/object-blobs", "post", "createObjectBlobSlot"},
		{"/api/v1/object-uploads/{upload_token}", "put", "uploadObjectBlobContent"},
		{"/api/v1/object-blobs/{object_blob_id}/verify", "post", "verifyObjectBlob"},
		{"/api/v1/incidents/{incident_id}/evidence-metadata", "post", "queryEvidenceMetadata"},
		{"/api/v1/evidence-records/{record_id}/attach-blob", "post", "attachBlobToEvidenceRecord"},
		{"/api/v1/evidence-records/{record_id}/preview-handle", "post", "issueEvidencePreviewHandle"},
		{"/api/v1/evidence-records/{record_id}/download-handle", "post", "issueEvidenceDownloadHandle"},
		{"/api/v1/evidence-handles/{handle_token}", "get", "redeemEvidenceHandle"},
	} {
		var operation struct {
			OperationID string `json:"operationId"`
		}
		if err := json.Unmarshal(document.Paths[route.path][route.method], &operation); err != nil {
			t.Fatalf("decode Evidence OpenAPI %s %s: %v", route.method, route.path, err)
		}
		if operation.OperationID != route.operation {
			t.Fatalf("Evidence OpenAPI %s %s = %q, want %q", route.method, route.path, operation.OperationID, route.operation)
		}
	}
}

func authOptions(login authcookietest.AuthCookies) []func(*http.Request) {
	return []func(*http.Request){
		httptestx.WithCookies(login.Session, login.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
	}
}

func attachUploadedBlob(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies, incidentID uuid.UUID, recordID uuid.UUID, payload []byte, createTxn string, attachTxn string) map[string]any {
	t.Helper()
	sum := sha256.Sum256(payload)
	createBody := map[string]any{
		"incident_id":       incidentID.String(),
		"client_txn_id":     createTxn,
		"byte_size":         len(payload),
		"filename_hint":     " handle.txt ",
		"content_type_hint": "text/plain",
		"sha256_hex":        fmt.Sprintf("%x", sum[:]),
	}
	createResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/object-blobs", createBody, authOptions(login)...)
	createData := httptestx.RequireSuccessEnvelope(t, createResp, http.StatusCreated)["data"].(map[string]any)
	uploadTarget := createData["upload_target"].(map[string]any)
	putObject(t, harness.Server.HTTP.URL, uploadTarget["href"].(string), payload, "text/plain", login)
	verifyUploadedBlob(t, harness, login, createData["object_blob_id"], createTxn+"-verify", "succeeded")
	attachResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/evidence-records/"+recordID.String()+"/attach-blob", map[string]any{
		"object_blob_id":   createData["object_blob_id"],
		"base_row_version": 1,
		"client_txn_id":    attachTxn,
	}, authOptions(login)...)
	attachData := httptestx.RequireSuccessEnvelope(t, attachResp, http.StatusOK)["data"].(map[string]any)
	row := attachData["row"].(map[string]any)
	available := requireHTTPWorkbookPatch(t, harness, login, recordID, map[string]any{
		"view_schema_id":   "cartulary.view.evidence.v1",
		"base_row_version": int(row["row_version"].(float64)),
		"client_txn_id":    attachTxn + "-available",
		"changes": []map[string]any{{
			"field_key": "evidence.lifecycle_state",
			"value":     "available",
		}},
	})
	attachData["row"] = available["row"]
	return attachData
}

func countObjectBlobs(t *testing.T, harness *appsupport.ServerHarness, incidentID uuid.UUID) int {
	t.Helper()
	var count int
	if err := harness.DB.QueryRowContext(context.Background(), `SELECT count(*) FROM object_blobs WHERE incident_id = $1`, incidentID).Scan(&count); err != nil {
		t.Fatalf("count object_blobs: %v", err)
	}
	return count
}

func countAccessHandles(t *testing.T, harness *appsupport.ServerHarness, incidentID uuid.UUID) int {
	t.Helper()
	var count int
	if err := harness.DB.QueryRowContext(context.Background(), `SELECT count(*) FROM evidence_access_handles WHERE incident_id = $1`, incidentID).Scan(&count); err != nil {
		t.Fatalf("count evidence access handles: %v", err)
	}
	return count
}

func requireEvidenceAccessUnavailableReason(t *testing.T, resp *http.Response, wantReasonCode string) {
	t.Helper()
	body := httptestx.RequireErrorEnvelope(t, resp, http.StatusConflict, "evidence_access_unavailable")
	details := body["error"].(map[string]any)["details"].(map[string]any)
	if got := details["reason_code"]; got != wantReasonCode {
		t.Fatalf("unexpected evidence_access_unavailable reason_code: got %v want %s", got, wantReasonCode)
	}
}

func linkSeededBlob(t *testing.T, harness *appsupport.ServerHarness, incidentID uuid.UUID, actorID uuid.UUID, recordID uuid.UUID, uploadState string, evidenceLifecycle string, storageKey string) uuid.UUID {
	t.Helper()
	objectBlobID := uuid.New()
	return linkSeededBlobWithIDAndStorageKey(t, harness, incidentID, actorID, recordID, uploadState, evidenceLifecycle, objectBlobID, storageKey)
}

func linkSeededBlobWithCanonicalStorageKey(t *testing.T, harness *appsupport.ServerHarness, incidentID uuid.UUID, actorID uuid.UUID, recordID uuid.UUID, uploadState string, evidenceLifecycle string) uuid.UUID {
	t.Helper()
	objectBlobID := uuid.New()
	storageKey, err := blobref.ObjectBlobStorageKey(incidentID, objectBlobID, uuid.New())
	if err != nil {
		t.Fatalf("canonical storage key: %v", err)
	}
	return linkSeededBlobWithIDAndStorageKey(t, harness, incidentID, actorID, recordID, uploadState, evidenceLifecycle, objectBlobID, storageKey)
}

func linkSeededBlobWithIDAndStorageKey(t *testing.T, harness *appsupport.ServerHarness, incidentID uuid.UUID, actorID uuid.UUID, recordID uuid.UUID, uploadState string, evidenceLifecycle string, objectBlobID uuid.UUID, storageKey string) uuid.UUID {
	t.Helper()
	// REQ-02-189a coherent tuple: only finalized slots carry an observation, and
	// a failed slot carries a size-mismatch failure with cleanup due 45m later.
	if _, err := harness.DB.ExecContext(context.Background(), `
INSERT INTO object_blobs (
    object_blob_id, incident_id, created_by_user_id, storage_key, upload_state,
    byte_size, filename_hint, content_type_hint, observed_size, observed_content_type,
    observed_sha256_hex, target_expires_at, pending_expires_at, finalized_at,
    terminal_reason, failed_at, cleanup_due_at, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5,
    11, 'seed.txt', 'text/plain',
    CASE WHEN $5 IN ('available', 'quarantined') THEN 11 ELSE NULL END,
    CASE WHEN $5 IN ('available', 'quarantined') THEN 'text/plain' ELSE NULL END,
    CASE WHEN $5 IN ('available', 'quarantined') THEN '0000000000000000000000000000000000000000000000000000000000000000' ELSE NULL END,
    now() + interval '1 hour', now() + interval '24 hours',
    CASE WHEN $5 IN ('available', 'quarantined') THEN now() ELSE NULL END,
    CASE WHEN $5 = 'failed' THEN 'declared_size_mismatch' ELSE NULL END,
    CASE WHEN $5 = 'failed' THEN now() ELSE NULL END,
    CASE WHEN $5 = 'failed' THEN now() + interval '45 minutes' ELSE NULL END,
    now(), now()
)
`, objectBlobID, incidentID, actorID, storageKey, uploadState); err != nil {
		t.Fatalf("seed object blob: %v", err)
	}
	updateEvidenceBlobLink(t, harness, recordID, &objectBlobID)
	// Testing Harness §12.2.10: a lifecycle that violates REQ-02-190 over this
	// Blob is persisted only by the custody fault function, from the seeded
	// record's consistent `received` state.
	if harnesscontrol.IsCustodyFault(evidenceLifecycle, &uploadState) {
		setCustodyFault(t, harness, incidentID, recordID, evidenceLifecycle)
		return objectBlobID
	}
	updateEvidenceLifecycle(t, harness, recordID, evidenceLifecycle)
	return objectBlobID
}

// setCustodyFault persists one REQ-02-190 violation through the Evidence
// harness control function, which also refreshes the grid projection row.
func setCustodyFault(t *testing.T, harness *appsupport.ServerHarness, incidentID uuid.UUID, recordID uuid.UUID, lifecycleState string) harnesscontrol.CustodyFaultResult {
	t.Helper()
	result, err := harnesscontrol.SetCustodyFault(context.Background(), harness.Pool, harness.Projections.EvidenceMutationRows(), incidentID, recordID, lifecycleState)
	if err != nil {
		t.Fatalf("set custody fault %s: %v", lifecycleState, err)
	}
	return result
}

// degradeAvailableBlob runs change, which unlinks the available record's Blob
// or moves it out of the available upload state, while the record holds the
// consistent received state, then restores available through the custody
// fault function: under Testing Harness §12.2.10 no other test write persists
// available over such a Blob.
func degradeAvailableBlob(t *testing.T, harness *appsupport.ServerHarness, incidentID uuid.UUID, recordID uuid.UUID, change func()) {
	t.Helper()
	updateEvidenceLifecycle(t, harness, recordID, "received")
	change()
	setCustodyFault(t, harness, incidentID, recordID, "available")
}

func deleteBlobObject(t *testing.T, harness *appsupport.ServerHarness, storageKey string) {
	t.Helper()
	if err := harness.ObjectStore.DeleteObject(context.Background(), storageKey); err != nil {
		t.Fatalf("delete blob object: %v", err)
	}
}

func updateEvidenceBlobLink(t *testing.T, harness *appsupport.ServerHarness, recordID uuid.UUID, objectBlobID *uuid.UUID) {
	t.Helper()
	var blobArg any
	if objectBlobID != nil {
		blobArg = *objectBlobID
	}
	if _, err := harness.DB.ExecContext(context.Background(), `
UPDATE evidence
   SET object_blob_id = $2,
       upload_state = CASE WHEN $2::uuid IS NULL THEN 'pending' ELSE upload_state END,
       updated_at = now()
 WHERE record_id = $1
`, recordID, blobArg); err != nil {
		t.Fatalf("update evidence object_blob_id: %v", err)
	}
}

func updateEvidenceLifecycle(t *testing.T, harness *appsupport.ServerHarness, recordID uuid.UUID, lifecycleState string) {
	t.Helper()
	if _, err := harness.DB.ExecContext(context.Background(), `
UPDATE evidence
   SET lifecycle_state = $2,
       updated_at = now()
 WHERE record_id = $1
`, recordID, lifecycleState); err != nil {
		t.Fatalf("update evidence lifecycle_state: %v", err)
	}
}

func updateBlobStorageKey(t *testing.T, harness *appsupport.ServerHarness, objectBlobID uuid.UUID, storageKey string) {
	t.Helper()
	if _, err := harness.DB.ExecContext(context.Background(), `
UPDATE object_blobs
   SET storage_key = $2,
       updated_at = now()
 WHERE object_blob_id = $1
`, objectBlobID, storageKey); err != nil {
		t.Fatalf("update object blob storage_key: %v", err)
	}
}

func blobStorageKey(t *testing.T, harness *appsupport.ServerHarness, objectBlobID uuid.UUID) string {
	t.Helper()
	var storageKey string
	if err := harness.DB.QueryRowContext(context.Background(), `
SELECT storage_key
  FROM object_blobs
 WHERE object_blob_id = $1
`, objectBlobID).Scan(&storageKey); err != nil {
		t.Fatalf("load object blob storage_key: %v", err)
	}
	return storageKey
}

func seedEvidenceRecord(t *testing.T, harness *appsupport.ServerHarness, incidentID uuid.UUID, actorID uuid.UUID, recordID uuid.UUID) {
	t.Helper()
	if _, err := harness.DB.ExecContext(context.Background(), `
INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, updated_by_user_id, row_version)
VALUES ($1, $2, 'evidence', $3, $3, 1)
`, recordID, incidentID, actorID); err != nil {
		t.Fatalf("seed evidence record envelope: %v", err)
	}
	if _, err := harness.DB.ExecContext(context.Background(), `
INSERT INTO evidence (record_id, incident_id, title, lifecycle_state, upload_state, requested_at)
VALUES ($1, $2, 'Evidence payload', 'received', 'pending', now())
`, recordID, incidentID); err != nil {
		t.Fatalf("seed evidence row: %v", err)
	}
}

func putObject(t *testing.T, baseURL string, href string, payload []byte, contentType string, login authcookietest.AuthCookies) {
	t.Helper()
	if strings.HasPrefix(href, "/") {
		href = baseURL + href
	}
	req, err := http.NewRequest(http.MethodPut, href, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("create object upload request: %v", err)
	}
	req.Header.Set("Content-Type", contentType)
	for _, option := range authOptions(login) {
		option(req)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("upload object: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(resp.Body)
		t.Fatalf("upload object status %d: %s", resp.StatusCode, string(data))
	}
}

func redeemHandle(t *testing.T, href string, login authcookietest.AuthCookies) []byte {
	t.Helper()
	resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, href, nil, httptestx.WithCookies(login.Session))
	return httptestx.ReadResponseBody(t, resp, http.StatusOK)
}

// Exercise the public admission and observation path; never seed a successful
// verification proof for route-level product assurance.
func verifyUploadedBlob(t testing.TB, harness *appsupport.ServerHarness, login authcookietest.AuthCookies, blobID any, txn, wantStatus string) map[string]any {
	t.Helper()
	response := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/object-blobs/"+blobID.(string)+"/verify", map[string]any{"client_txn_id": txn}, authOptions(login)...)
	admitted := httptestx.RequireSuccessEnvelope(t, response, http.StatusAccepted)["data"].(map[string]any)
	deadline := time.Now().Add(10 * time.Second)
	job := admitted
	for job["status"] != "succeeded" && job["status"] != "failed" && job["status"] != "canceled" {
		if time.Now().After(deadline) {
			t.Fatalf("verification Job did not finish: %v", job["status"])
		}
		time.Sleep(10 * time.Millisecond)
		response = httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+job["status_route"].(string), nil, authOptions(login)...)
		job = httptestx.RequireSuccessEnvelope(t, response, http.StatusOK)["data"].(map[string]any)
	}
	if job["status"] != wantStatus {
		t.Fatalf("verification status=%v error=%v, want %s", job["status"], job["error_summary"], wantStatus)
	}
	replay := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/object-blobs/"+blobID.(string)+"/verify", map[string]any{"client_txn_id": txn}, authOptions(login)...)
	if got := httptestx.RequireSuccessEnvelope(t, replay, http.StatusAccepted)["data"].(map[string]any)["job_id"]; got != admitted["job_id"] {
		t.Fatal("verification replay created another Job")
	}
	return job
}
