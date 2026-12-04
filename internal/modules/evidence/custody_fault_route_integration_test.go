package evidence_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/evidence/harnesscontrol"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// custodyFaultFootprint is everything a custody fault must leave unchanged
// besides the Evidence lifecycle state and its grid projection row: the record
// envelope's row version and timestamps, history, custody events and handles.
// Collaboration intents are the collaboration owner's table; the route writes
// through no product path that could append one.
type custodyFaultFootprint struct {
	RowVersion           int64
	RecordUpdatedAt      string
	EvidenceUpdated      string
	Revisions            int
	ChangeSets           int
	CustodyEvents        int
	AccessHandles        int
	LifecycleState       string
	EvidenceUploaded     string
	ProjectionLifecycle  string
	ProjectionRowVersion int64
}

func readCustodyFaultFootprint(t *testing.T, harness *appsupport.ServerHarness, incidentID, recordID uuid.UUID) custodyFaultFootprint {
	t.Helper()
	var footprint custodyFaultFootprint
	if err := harness.DB.QueryRowContext(context.Background(), `
SELECT r.row_version,
       r.updated_at::text,
       e.updated_at::text,
       (SELECT count(*) FROM record_revisions WHERE record_id = r.record_id),
       (SELECT count(*) FROM change_sets WHERE incident_id = r.incident_id),
       (SELECT count(*) FROM evidence_custody_events WHERE evidence_record_id = r.record_id),
       (SELECT count(*) FROM evidence_access_handles WHERE incident_id = r.incident_id),
       e.lifecycle_state,
       e.upload_state,
       coalesce(p.lifecycle_state, ''),
       coalesce(p.row_version, 0)
  FROM records r
  JOIN evidence e ON e.record_id = r.record_id
  LEFT JOIN evidence_grid_projection p ON p.record_id = r.record_id
 WHERE r.incident_id = $1
   AND r.record_id = $2`, incidentID, recordID).Scan(
		&footprint.RowVersion, &footprint.RecordUpdatedAt, &footprint.EvidenceUpdated,
		&footprint.Revisions, &footprint.ChangeSets, &footprint.CustodyEvents, &footprint.AccessHandles,
		&footprint.LifecycleState, &footprint.EvidenceUploaded,
		&footprint.ProjectionLifecycle, &footprint.ProjectionRowVersion,
	); err != nil {
		t.Fatalf("read custody fault footprint: %v", err)
	}
	return footprint
}

// TestEvidenceCustodyFaultRoute_Integration proves the harness custody fault
// route (Testing Harness §12.2.10): the test route guard decides before the
// body or record is read; malformed and non-fault requests receive
// invalid_mutation_payload; absent incidents and records receive their
// enveloped not-found codes; and a fault changes only the Evidence lifecycle
// state and, in the same transaction, the record's grid projection row, with
// no row version, history, collaboration, custody or handle effect. Every
// REQ-02-190 violation for the current Blob is admitted.
func TestEvidenceCustodyFaultRoute_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	controls := harnesscontrol.NewControls()
	harness := runtime.StartServer(t, appsupport.ServerOptions{
		Prefix:           "evidence-custody-fault-route",
		AdditionalRoutes: []httpapi.RouteRegistrar{controls.RegisterTestRoutes()},
		TestRouteMode:    appserver.TestRouteModeHarnessOwned,
	})
	controls.ObserveProjections(harness.Projections.EvidenceMutationRows())
	login, adminID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-evidence-custody-fault-incident",
		"incident_key":  "evidence-custody-fault",
		"title":         "Evidence custody fault route",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	uploadedID := uuid.New()
	seedEvidenceRecord(t, harness, incidentID, adminID, uploadedID)
	attachUploadedBlobWithMetadata(t, harness, login, incidentID, uploadedID, []byte("custody body"), "custody.txt", "text/plain", "txn-evidence-custody-fault-blob", "txn-evidence-custody-fault-attach")
	unlinkedID := uuid.New()
	seedEvidenceRecord(t, harness, incidentID, adminID, unlinkedID)
	pendingID := uuid.New()
	seedEvidenceRecord(t, harness, incidentID, adminID, pendingID)
	linkSeededBlob(t, harness, incidentID, adminID, pendingID, "pending", "received", "custody-fault/pending")

	route := func(incident, record string) string {
		return harness.Server.HTTP.URL + "/api/v1/test/incidents/" + incident + "/evidence/" + record + "/custody-state"
	}
	body := func(state string) map[string]any {
		return map[string]any{"schema_id": harnesscontrol.CustodyFaultSchemaID, "lifecycle_state": state}
	}
	token := httptestx.WithHeader(httpapi.TestRouteTokenHeader, httptestx.TestRouteToken)
	uploadedRoute := route(incidentID.String(), uploadedID.String())
	before := readCustodyFaultFootprint(t, harness, incidentID, uploadedID)

	t.Run("guard decides before the body and record", func(t *testing.T) {
		for _, target := range []string{uploadedRoute, route("not-a-uuid", "not-a-uuid")} {
			httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, target, map[string]any{"unexpected": true}), http.StatusForbidden, "test_route_forbidden")
			httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, target, body("quarantined"),
				httptestx.WithHeader(httpapi.TestRouteTokenHeader, "wrong-token")), http.StatusForbidden, "test_route_forbidden")
			// An ordinary admin session is no substitute for the token.
			httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, target, body("quarantined"), authOptions(login)...), http.StatusForbidden, "test_route_forbidden")
		}
	})

	t.Run("malformed and non-fault requests are refused", func(t *testing.T) {
		for name, payload := range map[string]any{
			"missing schema":         map[string]any{"lifecycle_state": "quarantined"},
			"other schema":           map[string]any{"schema_id": "cartulary.test.evidence_custody_fault.v2", "lifecycle_state": "quarantined"},
			"extra member":           map[string]any{"schema_id": harnesscontrol.CustodyFaultSchemaID, "lifecycle_state": "quarantined", "row_version": 1},
			"null state":             map[string]any{"schema_id": harnesscontrol.CustodyFaultSchemaID, "lifecycle_state": nil},
			"non-string state":       map[string]any{"schema_id": harnesscontrol.CustodyFaultSchemaID, "lifecycle_state": 3},
			"array body":             []any{harnesscontrol.CustodyFaultSchemaID},
			"unknown state":          body("misplaced"),
			"bridge-consistent edit": body("available"),
			"product-reachable":      body("received"),
		} {
			t.Run(name, func(t *testing.T) {
				httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, uploadedRoute, payload, token), http.StatusBadRequest, "invalid_mutation_payload")
			})
		}
		for name, raw := range map[string]string{
			"duplicate member": `{"schema_id":"` + harnesscontrol.CustodyFaultSchemaID + `","lifecycle_state":"quarantined","lifecycle_state":"quarantined"}`,
			"invalid json":     `{"schema_id":"` + harnesscontrol.CustodyFaultSchemaID + `","lifecycle_state":`,
			"trailing data":    `{"schema_id":"` + harnesscontrol.CustodyFaultSchemaID + `","lifecycle_state":"quarantined"} {}`,
			"empty body":       ``,
		} {
			t.Run(name, func(t *testing.T) {
				httptestx.RequireErrorEnvelope(t, httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, uploadedRoute, raw, token), http.StatusBadRequest, "invalid_mutation_payload")
			})
		}
		// Quarantined needs an available Blob; without one it satisfies the
		// bridge and is not a fault.
		httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route(incidentID.String(), unlinkedID.String()), body("quarantined"), token), http.StatusBadRequest, "invalid_mutation_payload")
	})

	t.Run("absent incident and record are enveloped not-found", func(t *testing.T) {
		for _, tc := range []struct {
			target string
			code   string
		}{
			{route("not-a-uuid", uploadedID.String()), "incident_not_found"},
			{route(uuid.NewString(), uploadedID.String()), "incident_not_found"},
			{route(incidentID.String(), "not-a-uuid"), "evidence_record_not_found"},
			{route(incidentID.String(), uuid.NewString()), "evidence_record_not_found"},
		} {
			httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, tc.target, body("quarantined"), token), http.StatusNotFound, tc.code)
		}
	})

	if after := readCustodyFaultFootprint(t, harness, incidentID, uploadedID); after != before {
		t.Fatalf("refused requests changed the record: before=%+v after=%+v", before, after)
	}

	t.Run("a fault changes only the lifecycle state", func(t *testing.T) {
		data := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, uploadedRoute, body("quarantined"), token), http.StatusOK)["data"].(map[string]any)
		want := map[string]any{
			"schema_id":         harnesscontrol.CustodyFaultResultSchemaID,
			"record_id":         uploadedID.String(),
			"lifecycle_state":   "quarantined",
			"blob_upload_state": "available",
		}
		if len(data) != len(want) {
			t.Fatalf("custody fault data = %#v", data)
		}
		for key, value := range want {
			if data[key] != value {
				t.Fatalf("custody fault data[%s] = %#v, want %#v", key, data[key], value)
			}
		}
		after := readCustodyFaultFootprint(t, harness, incidentID, uploadedID)
		if after.LifecycleState != "quarantined" || after.ProjectionLifecycle != "quarantined" {
			t.Fatalf("lifecycle state after fault = %q, grid projection %q", after.LifecycleState, after.ProjectionLifecycle)
		}
		after.LifecycleState, after.ProjectionLifecycle = before.LifecycleState, before.ProjectionLifecycle
		if after != before {
			t.Fatalf("custody fault changed more than the lifecycle state: before=%+v after=%+v", before, after)
		}
		for _, endpoint := range []string{"preview-handle", "download-handle"} {
			resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/evidence-records/"+uploadedID.String()+"/"+endpoint, map[string]any{}, authOptions(login)...)
			requireEvidenceAccessUnavailableReason(t, resp, "evidence_quarantined")
		}
	})

	t.Run("every REQ-02-190 violation for the current blob is admitted", func(t *testing.T) {
		pendingRoute := route(incidentID.String(), pendingID.String())
		pendingBefore := readCustodyFaultFootprint(t, harness, incidentID, pendingID)
		data := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, pendingRoute, body("available"), token), http.StatusOK)["data"].(map[string]any)
		if data["lifecycle_state"] != "available" || data["blob_upload_state"] != "pending" {
			t.Fatalf("custody fault over a pending blob = %#v", data)
		}
		after := readCustodyFaultFootprint(t, harness, incidentID, pendingID)
		// The seed wrote no projection row; the fault writes it from the row.
		if after.LifecycleState != "available" || after.ProjectionLifecycle != "available" || after.ProjectionRowVersion != after.RowVersion {
			t.Fatalf("custody fault over a pending blob = %+v", after)
		}
		after.LifecycleState, after.ProjectionLifecycle, after.ProjectionRowVersion = pendingBefore.LifecycleState, pendingBefore.ProjectionLifecycle, pendingBefore.ProjectionRowVersion
		if after != pendingBefore {
			t.Fatalf("custody fault over a pending blob changed more than the lifecycle state: before=%+v after=%+v", pendingBefore, after)
		}
		for _, endpoint := range []string{"preview-handle", "download-handle"} {
			resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/evidence-records/"+pendingID.String()+"/"+endpoint, map[string]any{}, authOptions(login)...)
			requireEvidenceAccessUnavailableReason(t, resp, "blob_pending")
		}
		// Released over the same pending Blob is a violation too; received is not.
		httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, pendingRoute, body("released"), token), http.StatusOK)
		httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, pendingRoute, body("received"), token), http.StatusBadRequest, "invalid_mutation_payload")
	})
}
