package reportcomposition_test

// Report composition route admission order (Core 01 REQ-01-707, Core 04
// AC-617).
import (
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// TestReportCompositionRouteAdmissionOrder_Integration drives the five deck
// operations through central admission. Authentication and CSRF precede path
// parameters; a malformed incident_id or composition_id receives the
// parameter's declared not-found response, which for a deck carries its
// validation code and is identical to the response for a missing deck; an
// encoded slash stays inside its segment; undeclared methods and HEAD are
// enveloped 405s, and the routes of the retired model are unknown routes
// (BR-3.10). Visibility precedes the role gate, and both precede query and
// body validation. No rejected request commits an effect.
func TestReportCompositionRouteAdmissionOrder_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "composition-admission-order", TestRouteMode: appserver.TestRouteModeDisabled})
	base := harness.Server.HTTP.URL
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, base)
	incidentID := scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
		"client_txn_id": "txn-composition-admission-order-incident",
		"incident_key":  "IR-COMPOSITION-ADMISSION-ORDER",
		"title":         "Composition route admission order",
	})["incident_id"].(string)
	viewerPassword := "CompositionAdmissionViewer1!"
	viewer := flowtest.SeedLocalUserRecord(t, harness.DB, "composition-admission-viewer@example.test", "Composition Admission Viewer", viewerPassword, false, false, true)
	scenariotest.CreateMembership(t, harness.Server, admin, incidentID, map[string]any{
		"client_txn_id": "txn-composition-admission-order-viewer", "user_id": viewer.ID.String(), "role": "viewer",
	})
	viewerLogin := flowtest.LoginLocalUser(t, http.DefaultClient, base, viewer.Email, viewerPassword, nil)
	outsiderPassword := "CompositionAdmissionOutsider1!"
	outsider := flowtest.SeedLocalUserRecord(t, harness.DB, "composition-admission-outsider@example.test", "Composition Admission Outsider", outsiderPassword, false, false, true)
	outsiderLogin := flowtest.LoginLocalUser(t, http.DefaultClient, base, outsider.Email, outsiderPassword, nil)
	// A redirect is never followed, so a 3xx would surface as itself.
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	send := func(t testing.TB, method string, path string, login authcookietest.AuthCookies, body any) *http.Response {
		t.Helper()
		return httptestx.DoJSON(t, client, method, base+path, body, httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
	}
	requireError := func(t testing.TB, response *http.Response, status int, code string, details map[string]any) map[string]any {
		t.Helper()
		body := httptestx.RequireErrorEnvelope(t, response, status, code)
		if got := httptestx.RequireErrorDetails(t, body); !reflect.DeepEqual(got, details) {
			t.Fatalf("%s details = %#v, want %#v", code, got, details)
		}
		delete(body["error"].(map[string]any), "request_id")
		return body
	}
	requireAlike := func(t testing.TB, existing, missing *http.Response, status int, code string, details map[string]any) {
		t.Helper()
		if first, second := requireError(t, existing, status, code, details), requireError(t, missing, status, code, details); !reflect.DeepEqual(first, second) {
			t.Fatalf("existing-resource response %v differs from missing-resource response %v", first, second)
		}
	}
	requireMethodNotAllowed := func(t testing.TB, response *http.Response, allow ...string) {
		t.Helper()
		if got := response.Header.Get("Allow"); got != strings.Join(allow, ", ") {
			t.Fatalf("Allow = %q, want %q", got, strings.Join(allow, ", "))
		}
		want := make([]any, 0, len(allow))
		for _, method := range allow {
			want = append(want, method)
		}
		requireError(t, response, http.StatusMethodNotAllowed, "method_not_allowed", map[string]any{"allowed_methods": want})
	}

	collection := "/api/v1/incidents/" + incidentID + "/report-compositions"
	created := httptestx.RequireSuccessData(t, send(t, http.MethodPost, collection, admin, map[string]any{
		"client_txn_id": "txn-composition-admission-order-create", "title": "Admission order",
	}), http.StatusCreated)
	compositionID := created["composition_id"].(string)
	// Path identifiers are admitted in either case.
	httptestx.RequireSuccessData(t, send(t, http.MethodGet, "/api/v1/incidents/"+strings.ToUpper(incidentID)+"/report-compositions/"+strings.ToUpper(compositionID), viewerLogin, nil), http.StatusOK)

	incidentNotFound := map[string]any{}
	compositionNotFound := map[string]any{"code": "composition_not_found"}
	saveBody := map[string]any{"client_txn_id": "txn-composition-admission-order-missing", "base_draft_version": 1, "title": "Missing"}
	retireBody := map[string]any{"client_txn_id": "txn-composition-admission-order-missing-retire", "base_draft_version": 1}
	// Each deck-addressed operation with a body its handler accepts up to
	// the deck lookup, so a missing deck is classified as such.
	type route struct {
		name, method string
		csrf         bool
		body         any
		notFound     map[string]any
	}
	compositionRoutes := []route{
		{name: "getReportComposition", method: http.MethodGet, notFound: compositionNotFound},
		{name: "updateReportCompositionDraft", method: http.MethodPatch, csrf: true, body: saveBody, notFound: compositionNotFound},
		{name: "retireReportComposition", method: http.MethodDelete, csrf: true, body: retireBody, notFound: compositionNotFound},
	}
	collectionRoutes := []route{
		{name: "listReportCompositions", method: http.MethodGet},
		{name: "createReportComposition", method: http.MethodPost, csrf: true, body: map[string]any{}},
	}
	effects := func(t testing.TB) string {
		t.Helper()
		var state string
		if err := harness.DB.QueryRow(`SELECT jsonb_build_object(
 'resources',(SELECT coalesce(jsonb_agg(to_jsonb(r) ORDER BY composition_id),'[]') FROM report_compositions r),
 'jobs',(SELECT count(*) FROM jobs),
 'receipts',(SELECT count(*) FROM route_idempotency)
 )::text`).Scan(&state); err != nil {
			t.Fatalf("read composition state: %v", err)
		}
		return state + " collaboration_intents=" + strconv.Itoa(collaborationsupport.CountIntents(t, harness.DB, collaborationsupport.IntentSelector{}))
	}
	before := effects(t)

	t.Run("authentication and CSRF precede path parameters", func(t *testing.T) {
		malformedIncident := "/api/v1/incidents/not-an-incident-id/report-compositions"
		paths := func(r route) []string {
			if r.name == "listReportCompositions" || r.name == "createReportComposition" {
				return []string{malformedIncident}
			}
			return []string{malformedIncident + "/" + compositionID, collection + "/not-a-composition-id"}
		}
		for _, r := range append(append([]route{}, collectionRoutes...), compositionRoutes...) {
			for _, path := range paths(r) {
				httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, client, r.method, base+path, []any{1}), http.StatusUnauthorized, "session_required")
				if r.csrf {
					withoutCSRF := httptestx.DoJSON(t, client, r.method, base+path, []any{1}, httptestx.WithCookies(admin.Session))
					httptestx.RequireErrorEnvelope(t, withoutCSRF, http.StatusForbidden, "csrf_verification_failed")
				}
			}
		}
	})
	t.Run("a malformed identifier is a missing resource", func(t *testing.T) {
		missingIncident := "/api/v1/incidents/" + uuid.NewString() + "/report-compositions"
		missingComposition := collection + "/" + uuid.NewString()
		for _, malformed := range []string{"not-an-id", strings.ReplaceAll(compositionID, "-", ""), "%7B" + compositionID + "%7D"} {
			malformedIncident := "/api/v1/incidents/" + malformed + "/report-compositions"
			for _, r := range collectionRoutes {
				requireAlike(t, send(t, r.method, malformedIncident, admin, r.body), send(t, r.method, missingIncident, admin, r.body), http.StatusNotFound, "incident_not_found", incidentNotFound)
			}
			for _, r := range compositionRoutes {
				requireAlike(t, send(t, r.method, malformedIncident+"/"+compositionID, admin, r.body), send(t, r.method, missingIncident+"/"+compositionID, admin, r.body), http.StatusNotFound, "incident_not_found", incidentNotFound)
				requireAlike(t, send(t, r.method, collection+"/"+malformed, admin, r.body), send(t, r.method, missingComposition, admin, r.body), http.StatusNotFound, "not_found", r.notFound)
			}
		}
	})
	t.Run("an encoded slash stays inside the identifier", func(t *testing.T) {
		missingComposition := collection + "/" + uuid.NewString()
		requireAlike(t, send(t, http.MethodGet, collection+"/"+compositionID+"%2Fversions", admin, nil), send(t, http.MethodGet, missingComposition, admin, nil), http.StatusNotFound, "not_found", compositionNotFound)
		requireAlike(t, send(t, http.MethodPatch, collection+"/"+compositionID+"%2Fx", admin, saveBody), send(t, http.MethodPatch, missingComposition, admin, saveBody), http.StatusNotFound, "not_found", compositionNotFound)
		requireAlike(t, send(t, http.MethodGet, "/api/v1/incidents/"+incidentID+"%2Fx/report-compositions", admin, nil), send(t, http.MethodGet, "/api/v1/incidents/"+uuid.NewString()+"/report-compositions", admin, nil), http.StatusNotFound, "incident_not_found", incidentNotFound)
		// POST on the resource template is not a route of the family.
		requireMethodNotAllowed(t, send(t, http.MethodPost, collection+"/"+compositionID+"%2Fversions", admin, saveBody), http.MethodDelete, http.MethodGet, http.MethodPatch)
	})
	t.Run("route resolution rejections are enveloped", func(t *testing.T) {
		for path, allow := range map[string]string{collection: "GET, POST", collection + "/" + compositionID: "DELETE, GET, PATCH"} {
			head := httptestx.DoJSON(t, client, http.MethodHead, base+path, nil, httptestx.WithCookies(admin.Session))
			body, err := io.ReadAll(head.Body)
			_ = head.Body.Close()
			if err != nil || head.StatusCode != http.StatusMethodNotAllowed || head.Header.Get("Allow") != allow || len(body) != 0 {
				t.Fatalf("HEAD %s = %d Allow=%q body=%q err=%v, want 405 Allow %s without a body", path, head.StatusCode, head.Header.Get("Allow"), body, err, allow)
			}
		}
		requireMethodNotAllowed(t, send(t, http.MethodPut, collection, admin, map[string]any{}), http.MethodGet, http.MethodPost)
		requireError(t, send(t, http.MethodGet, collection+"/"+compositionID+"/unknown", admin, nil), http.StatusNotFound, "route_not_found", map[string]any{})
		// BR-3.10: the routes of the retired model have no alias.
		for _, retired := range []struct{ method, suffix string }{
			{http.MethodPost, "/versions"}, {http.MethodGet, "/versions"}, {http.MethodGet, "/versions/v1"},
			{http.MethodPost, "/validate"}, {http.MethodPost, "/preview"},
		} {
			requireError(t, send(t, retired.method, collection+"/"+compositionID+retired.suffix, admin, saveBody), http.StatusNotFound, "route_not_found", map[string]any{})
		}
	})
	t.Run("visibility precedes the role gate and query and body validation", func(t *testing.T) {
		missingIncident := "/api/v1/incidents/" + uuid.NewString() + "/report-compositions"
		for _, r := range collectionRoutes {
			requireAlike(t, send(t, r.method, collection+"?unknown=1", outsiderLogin, []any{1}), send(t, r.method, missingIncident+"?unknown=1", outsiderLogin, []any{1}), http.StatusNotFound, "incident_not_found", incidentNotFound)
		}
		for _, r := range compositionRoutes {
			body := any([]any{1})
			if r.method == http.MethodGet {
				body = nil
			}
			requireAlike(t, send(t, r.method, collection+"/"+compositionID+"?limit=1", outsiderLogin, body), send(t, r.method, missingIncident+"/"+compositionID+"?limit=1", outsiderLogin, body), http.StatusNotFound, "incident_not_found", incidentNotFound)
		}
		// A visible viewer is denied the editor routes before the body is
		// validated.
		httptestx.RequireErrorEnvelope(t, send(t, http.MethodPost, collection, viewerLogin, []any{1}), http.StatusForbidden, "authorization_denied")
		for _, r := range compositionRoutes {
			if r.csrf {
				httptestx.RequireErrorEnvelope(t, send(t, r.method, collection+"/"+compositionID, viewerLogin, []any{1}), http.StatusForbidden, "authorization_denied")
			}
		}
		// A permitted caller then meets the query and body validation.
		// Core 01 REQ-01-583: an unknown list member is a list-query error.
		httptestx.RequireErrorEnvelope(t, send(t, http.MethodGet, collection+"?unknown=1", viewerLogin, nil), http.StatusBadRequest, "invalid_list_query")
		httptestx.RequireErrorEnvelope(t, send(t, http.MethodGet, collection+"/"+compositionID+"?limit=1", viewerLogin, nil), http.StatusBadRequest, "invalid_pagination_request")
		// A body that is not one object is the request's defect, with the
		// deck code the body admission declares.
		schemaInvalid := map[string]any{"code": "composition_schema_invalid"}
		requireError(t, send(t, http.MethodPost, collection, admin, []any{1}), http.StatusBadRequest, "invalid_request", schemaInvalid)
		requireError(t, send(t, http.MethodPatch, collection+"/"+compositionID, admin, []any{1}), http.StatusBadRequest, "invalid_request", schemaInvalid)
	})
	if after := effects(t); after != before {
		t.Fatalf("rejected composition admission requests committed an effect:\nbefore=%s\nafter=%s", before, after)
	}
}
