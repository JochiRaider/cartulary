package evidence_test

// Evidence access-handle lifecycle contracts.
import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/evidence/harnesscontrol"
	"github.com/JochiRaider/cartulary/internal/modules/evidence/testsupport/blobfixture"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

func TestHandleRedeemInvalidatesOnCurrentStateLoss_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "evidence_lifecycle-handle-redeem-invalidates", TestRouteMode: appserver.TestRouteModeDisabled})
	login, adminID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-evidence_lifecycle-i-03-incident",
		"incident_key":  "evidence_lifecycle-i-03",
		"title":         "Evidence handle invalidation",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))

	activeLogin := login
	activeAdminID := adminID
	activeIncidentID := incidentID

	t.Run("membership loss and wrong session hide the handle", func(t *testing.T) {
		recordID := uuid.New()
		seedEvidenceRecord(t, harness, activeIncidentID, activeAdminID, recordID)
		attachUploadedBlobWithMetadata(t, harness, activeLogin, activeIncidentID, recordID, []byte("membership body"), "membership.txt", "text/plain", "txn-evidence_lifecycle-i-03-membership-blob", "txn-evidence_lifecycle-i-03-membership-attach")
		handle := issueEvidenceHandle(t, harness, activeLogin, recordID, "preview-handle")
		if _, err := harness.DB.ExecContext(context.Background(), `
DELETE FROM incident_memberships
 WHERE incident_id = $1
   AND user_id = $2
`, activeIncidentID, activeAdminID); err != nil {
			t.Fatalf("remove incident membership: %v", err)
		}
		httptestx.RequireErrorEnvelope(t,
			httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+handle["href"].(string), nil, httptestx.WithCookies(activeLogin.Session)),
			http.StatusNotFound,
			"handle_not_found_or_revoked",
		)

		storesupport.SeedMembershipSQL(t, harness.DB, activeIncidentID, activeAdminID, "admin", activeAdminID)
		otherUser := authflowtest.SeedLocalUserRecord(t, harness.DB, "evidence_lifecycle-i-03-other@example.test", "EvidenceLifecycle Other", "EvidenceLifecycleOther1!", false, false, true)
		storesupport.SeedMembershipSQL(t, harness.DB, activeIncidentID, otherUser.ID, "admin", activeAdminID)
		otherLogin := authflowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, "evidence_lifecycle-i-03-other@example.test", "EvidenceLifecycleOther1!", nil)
		httptestx.RequireErrorEnvelope(t,
			httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+handle["href"].(string), nil, httptestx.WithCookies(otherLogin.Session)),
			http.StatusNotFound,
			"handle_not_found_or_revoked",
		)
	})

	scenarios := []struct {
		name       string
		reasonCode string
		mutate     func(t *testing.T, recordID uuid.UUID, objectBlobID uuid.UUID)
	}{
		{name: "blob detach", reasonCode: "no_visible_blob", mutate: func(t *testing.T, recordID uuid.UUID, objectBlobID uuid.UUID) {
			degradeAvailableBlob(t, harness, activeIncidentID, recordID, func() { updateEvidenceBlobLink(t, harness, recordID, nil) })
		}},
		{name: "blob replacement", reasonCode: "evidence_inconsistent", mutate: func(t *testing.T, recordID uuid.UUID, objectBlobID uuid.UUID) {
			replacementID := linkSeededBlob(t, harness, activeIncidentID, activeAdminID, recordID, "available", "available", "evidence_lifecycle/i-03/replacement-"+recordID.String())
			updateEvidenceBlobLink(t, harness, recordID, &replacementID)
		}},
		{name: "evidence delete", reasonCode: "evidence_inconsistent", mutate: func(t *testing.T, recordID uuid.UUID, objectBlobID uuid.UUID) {
			updateRecordDeletedState(t, harness, recordID, true)
		}},
		{name: "evidence restore", reasonCode: "evidence_inconsistent", mutate: func(t *testing.T, recordID uuid.UUID, objectBlobID uuid.UUID) {
			updateRecordDeletedState(t, harness, recordID, true)
			updateRecordDeletedState(t, harness, recordID, false)
		}},
		{name: "quarantine", reasonCode: "evidence_quarantined", mutate: func(t *testing.T, recordID uuid.UUID, objectBlobID uuid.UUID) {
			degradeAvailableBlob(t, harness, activeIncidentID, recordID, func() { blobfixture.Move(t, harness.Pool, objectBlobID, "quarantined") })
		}},
		{name: "pending transition", reasonCode: "blob_pending", mutate: func(t *testing.T, recordID uuid.UUID, objectBlobID uuid.UUID) {
			degradeAvailableBlob(t, harness, activeIncidentID, recordID, func() { blobfixture.Move(t, harness.Pool, objectBlobID, "pending") })
		}},
		{name: "failed transition", reasonCode: "blob_failed", mutate: func(t *testing.T, recordID uuid.UUID, objectBlobID uuid.UUID) {
			degradeAvailableBlob(t, harness, activeIncidentID, recordID, func() { blobfixture.Move(t, harness.Pool, objectBlobID, "failed") })
		}},
		{name: "object missing", reasonCode: "blob_missing", mutate: func(t *testing.T, recordID uuid.UUID, objectBlobID uuid.UUID) {
			deleteBlobObject(t, harness, blobStorageKey(t, harness, objectBlobID))
		}},
		{name: "metadata mismatch", reasonCode: "evidence_inconsistent", mutate: func(t *testing.T, recordID uuid.UUID, objectBlobID uuid.UUID) {
			updateBlobObservedMetadata(t, harness, objectBlobID, int64(999), "text/plain", "")
		}},
	}

	for _, scenario := range scenarios {
		for _, endpoint := range []string{"preview-handle", "download-handle"} {
			t.Run(endpoint+" "+scenario.name, func(t *testing.T) {
				recordID := uuid.New()
				seedEvidenceRecord(t, harness, activeIncidentID, activeAdminID, recordID)
				attachData := attachUploadedBlobWithMetadata(t, harness, activeLogin, activeIncidentID, recordID, []byte("evidence_lifecycle invalidation"), "invalidate.txt", "text/plain", "txn-"+recordID.String()+"-blob", "txn-"+recordID.String()+"-attach")
				objectBlobID := storesupport.MustUUID(t, attachData["object_blob_id"].(string))
				handle := issueEvidenceHandle(t, harness, activeLogin, recordID, endpoint)
				scenario.mutate(t, recordID, objectBlobID)
				requireEvidenceAccessUnavailableReason(t,
					httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+handle["href"].(string), nil, httptestx.WithCookies(activeLogin.Session)),
					scenario.reasonCode,
				)
			})
		}
	}

	t.Run("logout revokes issuing session before lookup", func(t *testing.T) {
		recordID := uuid.New()
		seedEvidenceRecord(t, harness, activeIncidentID, activeAdminID, recordID)
		attachUploadedBlobWithMetadata(t, harness, activeLogin, activeIncidentID, recordID, []byte("logout body"), "logout.txt", "text/plain", "txn-evidence_lifecycle-i-03-logout-blob", "txn-evidence_lifecycle-i-03-logout-attach")
		handle := issueEvidenceHandle(t, harness, activeLogin, recordID, "preview-handle")
		logout := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/auth/logout", map[string]any{}, authOptions(activeLogin)...)
		httptestx.RequireSuccessEnvelope(t, logout, http.StatusOK)
		httptestx.RequireErrorEnvelope(t,
			httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+handle["href"].(string), nil, httptestx.WithCookies(activeLogin.Session)),
			http.StatusUnauthorized,
			"session_required",
		)
	})
}

// TestInconsistentEvidenceAccessIsRestoredByALifecycleEdit_Integration proves
// the server part of AC-639. Evidence persisted `quarantined` while its linked
// Blob is `available` is inconsistent (Core 02 REQ-02-196), so preview and
// download fail closed and issue no handle. The ordinary lifecycle edit whose
// resulting state satisfies the bridge is the corrective action (REQ-02-196a,
// Core 03 REQ-03-327) and restores both; no repair route takes part.
func TestInconsistentEvidenceAccessIsRestoredByALifecycleEdit_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "evidence_lifecycle-corrective-edit", TestRouteMode: appserver.TestRouteModeDisabled})
	login, adminID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-evidence_lifecycle-corrective-incident",
		"incident_key":  "evidence_lifecycle-corrective",
		"title":         "Evidence corrective lifecycle edit",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	recordID := uuid.New()
	seedEvidenceRecord(t, harness, incidentID, adminID, recordID)
	attached := attachUploadedBlobWithMetadata(t, harness, login, incidentID, recordID, []byte("corrective body"), "corrective.txt", "text/plain", "txn-evidence_lifecycle-corrective-blob", "txn-evidence_lifecycle-corrective-attach")
	// Persisted quarantined over an available Blob: a state no legal mutation
	// produces, written by the harness custody fault fixture (Testing Harness
	// §12.2.10).
	fault, err := harnesscontrol.SetCustodyFault(context.Background(), harness.Pool, harness.Projections.EvidenceMutationRows(), incidentID, recordID, "quarantined")
	if err != nil {
		t.Fatalf("set custody fault: %v", err)
	}
	if fault.BlobUploadState == nil || *fault.BlobUploadState != "available" || fault.LifecycleState != "quarantined" {
		t.Fatalf("custody fault result = %+v", fault)
	}

	before := countAccessHandles(t, harness, incidentID)
	for _, endpoint := range []string{"preview-handle", "download-handle"} {
		resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/evidence-records/"+recordID.String()+"/"+endpoint, map[string]any{}, authOptions(login)...)
		requireEvidenceAccessUnavailableReason(t, resp, "evidence_quarantined")
	}
	if got := countAccessHandles(t, harness, incidentID); got != before {
		t.Fatalf("inconsistent Evidence issued a handle: got %d want %d", got, before)
	}

	// The fixture leaves the row version, so the attach result's version is
	// current.
	requireHTTPWorkbookPatch(t, harness, login, recordID, map[string]any{
		"view_schema_id":   "cartulary.view.evidence.v1",
		"base_row_version": int(attached["row"].(map[string]any)["row_version"].(float64)),
		"client_txn_id":    "txn-evidence_lifecycle-corrective-edit",
		"changes":          []map[string]any{{"field_key": "evidence.lifecycle_state", "value": "available"}},
	})
	for _, endpoint := range []string{"preview-handle", "download-handle"} {
		issueEvidenceHandle(t, harness, login, recordID, endpoint)
	}
}
