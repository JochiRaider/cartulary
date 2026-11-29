package incidents_test

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/mutationtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/dbassert"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/lifecyclecontract"
)

func TestIncidentLifecycleCloseReopenAuthorizationReplayAndTransitions_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "incident-lifecycle-close-reopen", TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, adminID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-incident-lifecycle-create",
		"incident_key":  "IR-LIFECYCLE",
		"title":         "Lifecycle contract",
	})
	incidentID := incident["incident_id"].(string)
	path := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID

	noSession := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		path+"/close",
		map[string]any{
			"base_incident_version": 1,
			"client_txn_id":         "txn-lifecycle-no-session",
			"reason":                "unauthenticated",
		},
	)
	httptestx.RequireErrorEnvelope(t, noSession, http.StatusUnauthorized, "session_required")

	noCSRF := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		path+"/close",
		map[string]any{
			"base_incident_version": 1,
			"client_txn_id":         "txn-lifecycle-no-csrf",
			"reason":                "missing csrf",
		},
		httptestx.WithCookies(adminLogin.Session),
	)
	httptestx.RequireErrorEnvelope(t, noCSRF, http.StatusForbidden, "csrf_verification_failed")

	const viewerSecretBase32 = "RPS5CE6AQ4OODIJC22FH374UBK33BGWY37H5TKC2UXA2ZQBGE6PA"
	viewerID := flowtest.SeedLocalUserWithActiveTOTP(
		t,
		harness.DB,
		"incident-lifecycle-viewer@example.test",
		"Incident Lifecycle Viewer",
		"IncidentLifecycleViewer1!",
		true,
		false,
		viewerSecretBase32,
	)
	viewerLogin := flowtest.LoginLocalUserWithSecondFactor(
		t, http.DefaultClient,
		harness.Server.HTTP.URL,
		"incident-lifecycle-viewer@example.test",
		"IncidentLifecycleViewer1!",
		flowtest.GenerateTOTPCode(t, viewerSecretBase32),
	)
	scenariotest.CreateMembership(t, harness.Server, adminLogin, incidentID, map[string]any{
		"client_txn_id": "txn-lifecycle-viewer-membership",
		"user_id":       viewerID,
		"role":          "viewer",
	})
	viewerDenied := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		path+"/close",
		map[string]any{"unexpected": true},
		httptestx.WithCookies(viewerLogin.Session, viewerLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, viewerLogin.CSRF.Value),
	)
	httptestx.RequireErrorEnvelope(t, viewerDenied, http.StatusForbidden, "authorization_denied")

	const deploymentAdminSecretBase32 = "BSSBKZHRDS77C7GTONCVUS5RFAJC5DBQCIBOEDGFXWOJFXHRSYSA"
	secondAdminID := flowtest.SeedLocalUserWithActiveTOTP(
		t,
		harness.DB,
		"incident-lifecycle-nonmember@example.test",
		"Incident Lifecycle Nonmember",
		"IncidentLifecycleNonmember1!",
		true,
		true,
		deploymentAdminSecretBase32,
	)
	deploymentAdminLogin := flowtest.LoginLocalUserWithSecondFactor(
		t, http.DefaultClient,
		harness.Server.HTTP.URL,
		"incident-lifecycle-nonmember@example.test",
		"IncidentLifecycleNonmember1!",
		flowtest.GenerateTOTPCode(t, deploymentAdminSecretBase32),
	)
	hidden := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		path+"/reopen",
		map[string]any{"unexpected": true},
		httptestx.WithCookies(deploymentAdminLogin.Session, deploymentAdminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, deploymentAdminLogin.CSRF.Value),
	)
	httptestx.RequireErrorEnvelope(t, hidden, http.StatusNotFound, "incident_not_found")

	// The close commit instant follows creation (Core 01 §3.3.5.3).
	createdAt, err := time.Parse(time.RFC3339Nano, incident["created_at"].(string))
	if err != nil {
		t.Fatalf("parse incident created_at: %v", err)
	}
	// One minute stays after creation and within the admin session lifetime.
	closeTime := createdAt.UTC().Truncate(time.Second).Add(time.Minute)
	appserver.SetClockFixed(t, harness.Server, closeTime)
	closeRequest := map[string]any{
		"base_incident_version": 1,
		"client_txn_id":         "txn-lifecycle-close",
		"reason":                "  Close after review.\r\nReady.  ",
	}
	closeResponse := lifecycleRequest(t, path+"/close", closeRequest, adminLogin)
	closeData := httptestx.RequireSuccessEnvelope(t, closeResponse, http.StatusOK)["data"].(map[string]any)
	if closeData["status"] != "closed" ||
		closeData["incident_version"] != float64(2) ||
		closeData["closed_at"] != closeTime.Format(time.RFC3339) ||
		closeData["updated_at"] != closeTime.Format(time.RFC3339) ||
		closeData["updated_by_user_id"] != adminID.String() {
		t.Fatalf("unexpected close resource: %#v", closeData)
	}

	replayRequest := map[string]any{
		"base_incident_version": 1,
		"client_txn_id":         "txn-lifecycle-close",
		"reason":                "Close after review.\nReady.",
	}
	replayData := httptestx.RequireSuccessEnvelope(
		t,
		lifecycleRequest(t, path+"/close", replayRequest, adminLogin),
		http.StatusOK,
	)["data"].(map[string]any)
	if !reflect.DeepEqual(closeData, replayData) {
		t.Fatalf("close replay changed the committed resource: first=%#v replay=%#v", closeData, replayData)
	}
	divergent := lifecycleRequest(t, path+"/close", map[string]any{
		"base_incident_version": 1,
		"client_txn_id":         "txn-lifecycle-close",
		"reason":                "different",
	}, adminLogin)
	httptestx.RequireErrorEnvelope(t, divergent, http.StatusConflict, "client_txn_conflict")

	repeatedClose := lifecycleRequest(t, path+"/close", map[string]any{
		"base_incident_version": 2,
		"client_txn_id":         "txn-lifecycle-close-again",
		"reason":                "close twice",
	}, adminLogin)
	repeatedCloseBody := httptestx.RequireErrorEnvelope(t, repeatedClose, http.StatusConflict, "illegal_transition")
	requireLifecycleReasonCode(t, repeatedCloseBody, "incident_already_closed")
	requireLifecycleTransitionDetails(t, repeatedCloseBody, "closed")

	staleReopen := lifecycleRequest(t, path+"/reopen", map[string]any{
		"base_incident_version": 1,
		"client_txn_id":         "txn-lifecycle-reopen-stale",
		"reason":                "stale reopen",
	}, adminLogin)
	httptestx.RequireErrorEnvelope(t, staleReopen, http.StatusConflict, "incident_version_conflict")

	scenariotest.CreateMembership(t, harness.Server, adminLogin, incidentID, map[string]any{
		"client_txn_id": "txn-lifecycle-second-admin", "user_id": secondAdminID, "role": "admin",
	})
	reopenTime := closeTime.Add(time.Minute)
	appserver.SetClockFixed(t, harness.Server, reopenTime)
	reopenResponse := lifecycleRequest(t, path+"/reopen", map[string]any{
		"base_incident_version": 2,
		"client_txn_id":         "txn-lifecycle-reopen",
		"reason":                "Resume response.",
	}, deploymentAdminLogin)
	reopenData := httptestx.RequireSuccessEnvelope(t, reopenResponse, http.StatusOK)["data"].(map[string]any)
	if reopenData["status"] != "active" ||
		reopenData["incident_version"] != float64(3) ||
		reopenData["closed_at"] != nil ||
		reopenData["updated_at"] != reopenTime.Format(time.RFC3339) ||
		reopenData["updated_by_user_id"] != secondAdminID {
		t.Fatalf("unexpected reopen resource: %#v", reopenData)
	}

	historical := httptestx.RequireSuccessEnvelope(t, lifecycleRequest(t, path+"/close", closeRequest, adminLogin), http.StatusOK)["data"].(map[string]any)
	if !reflect.DeepEqual(historical, closeData) {
		t.Fatalf("historical receipt changed: %#v", historical)
	}
	observed := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, path, nil, httptestx.WithCookies(adminLogin.Session)), http.StatusOK)["data"].(map[string]any)
	if !reflect.DeepEqual(observed, reopenData) {
		t.Fatalf("replay rolled back current resource: %#v", observed)
	}
	// Receipt recovery still requires current administration, even for its original actor.
	scenariotest.UpdateMembershipRole(t, harness.Server, deploymentAdminLogin, incidentID, adminID.String(), 1, "viewer")
	httptestx.RequireErrorEnvelope(t, lifecycleRequest(t, path+"/close", closeRequest, adminLogin), http.StatusForbidden, "authorization_denied")
	scenariotest.UpdateMembershipRole(t, harness.Server, deploymentAdminLogin, incidentID, adminID.String(), 2, "admin")

	repeatedReopen := lifecycleRequest(t, path+"/reopen", map[string]any{
		"base_incident_version": 3,
		"client_txn_id":         "txn-lifecycle-reopen-again",
		"reason":                "reopen twice",
	}, adminLogin)
	repeatedReopenBody := httptestx.RequireErrorEnvelope(t, repeatedReopen, http.StatusConflict, "illegal_transition")
	requireLifecycleReasonCode(t, repeatedReopenBody, "incident_not_closed")
	requireLifecycleTransitionDetails(t, repeatedReopenBody, "active")

	invalid := lifecycleRequest(t, path+"/close", map[string]any{
		"base_incident_version": 3,
		"client_txn_id":         "txn-lifecycle-invalid",
		"reason":                nil,
	}, adminLogin)
	invalidBody := httptestx.RequireErrorEnvelope(t, invalid, http.StatusBadRequest, "invalid_incident_lifecycle_request")
	requireLifecycleReasonCode(t, invalidBody, "field_not_nullable")

	events := mutationtest.LookupOwnerMutations(
		t,
		mutationtest.SQLDatabase(harness.DB),
		mutationtest.MutationSelector{IncidentID: incidentID},
		mutationtest.MutationOwnerIncidentResource,
	)
	lifecycleEvents := make([]mutationtest.AuditEventRecord, 0, 2)
	for _, event := range events {
		if event.EventKind == "incident_close" || event.EventKind == "incident_reopen" {
			lifecycleEvents = append(lifecycleEvents, event)
		}
	}
	if len(lifecycleEvents) != 2 ||
		lifecycleEvents[0].EventKind != "incident_close" ||
		lifecycleEvents[0].ReasonCode != "Close after review.\nReady." ||
		lifecycleEvents[0].ActorUserID != adminID.String() ||
		lifecycleEvents[1].ActorUserID != secondAdminID ||
		lifecycleEvents[1].EventKind != "incident_reopen" ||
		lifecycleEvents[1].ReasonCode != "Resume response." {
		t.Fatalf("unexpected lifecycle audit events: %#v", lifecycleEvents)
	}
	if got := dbassert.CountSQL(t, harness.DB, `
SELECT COUNT(*)
  FROM route_idempotency
 WHERE route_key IN ('incidents.close', 'incidents.reopen')
   AND scope_key = $1
`, incidentID); got != 2 {
		t.Fatalf("expected exactly two committed lifecycle idempotency rows, got %d", got)
	}

	boundaryIncident := scenariotest.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-lifecycle-boundary-create", "incident_key": "IR-LC-BOUNDARY", "title": "Lifecycle reason boundary",
	})
	boundaryPath := harness.Server.HTTP.URL + "/api/v1/incidents/" + boundaryIncident["incident_id"].(string)
	for index, reason := range []string{"  " + strings.Repeat("e\u0301", 4096) + "  ", strings.Repeat("😀", 4096), strings.Repeat("x", 4096)} {
		action := "/close"
		if index == 1 {
			action = "/reopen"
		}
		request := map[string]any{"base_incident_version": index + 1, "client_txn_id": "txn-lifecycle-boundary-" + []string{"0", "1", "2"}[index], "reason": reason}
		httptestx.RequireSuccessEnvelope(t, lifecycleRequest(t, boundaryPath+action, request, adminLogin), http.StatusOK)
	}
	oversized := lifecycleRequest(t, boundaryPath+"/reopen", map[string]any{"base_incident_version": 4, "client_txn_id": "txn-lifecycle-boundary-rejected", "reason": strings.Repeat("😀", 4097)}, adminLogin)
	httptestx.RequireErrorEnvelope(t, oversized, http.StatusBadRequest, "invalid_incident_lifecycle_request")

	bearerIncident := scenariotest.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-incident-lifecycle-bearer-create",
		"incident_key":  "IR-LIFECYCLE-BEARER",
		"title":         "Lifecycle bearer contract",
	})
	bearerClose := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+bearerIncident["incident_id"].(string)+"/close",
		map[string]any{
			"base_incident_version": 1,
			"client_txn_id":         "txn-lifecycle-bearer-close",
			"reason":                "Bearer session requires no CSRF proof.",
		},
		httptestx.WithHeader("Authorization", "Bearer "+adminLogin.Session.Value),
	)
	httptestx.RequireSuccessEnvelope(t, bearerClose, http.StatusOK)
}

func lifecycleRequest(
	t testing.TB,
	url string,
	body map[string]any,
	login authcookietest.AuthCookies,
) *http.Response {
	t.Helper()
	return httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		url,
		body,
		httptestx.WithCookies(login.Session, login.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
	)
}

// requireLifecycleTransitionDetails asserts REQ-01-231: a rejected action leaves
// the incident in its persisted state and lists no guard.
func requireLifecycleTransitionDetails(t testing.TB, body map[string]any, status string) {
	t.Helper()
	details := body["error"].(map[string]any)["details"].(map[string]any)
	guards, ok := details["violated_guards"].([]any)
	if details["from_status"] != status || details["to_status"] != status || !ok || len(guards) != 0 {
		t.Fatalf("lifecycle transition details = %#v, want %s -> %s with []", details, status, status)
	}
	// AC-606: the emitted vocabulary is registered for this machine.
	lifecyclecontract.RequireDetails(t, "incident.status", details)
}

func requireLifecycleReasonCode(t testing.TB, body map[string]any, want string) {
	t.Helper()
	errorObject := body["error"].(map[string]any)
	details := errorObject["details"].(map[string]any)
	if details["reason_code"] != want {
		t.Fatalf("reason_code got %#v want %q", details["reason_code"], want)
	}
}
