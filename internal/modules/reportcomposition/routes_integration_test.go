package reportcomposition_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// lifecycleDeck is a deck with a diagram, a text block on a later step and a
// covered image (Tables 7-A to 7-H).
const lifecycleDeck = `{"schema_id":"cartulary.report_composition.v3","slides":[{"slide_id":"s1","title":"What happened","notes":"Start here.","rows":[{"height":null,"columns":[
 {"width":8,"blocks":[{"block_id":"map","kind":"diagram","height":1,"step":0,"dimmed":false,"sources":[],"text":null,"image":null,
   "diagram":{"mermaid":"flowchart LR\n  A e1@--> B","dimmed_boxes":[],"positions":[{"box":"A","x":10,"y":20}],"reveals":[{"step":1,"boxes":["B"],"arrows":["e1"]}],"marks":[]}}]},
 {"width":4,"blocks":[{"block_id":"note","kind":"text","height":null,"step":1,"dimmed":false,"sources":[],"diagram":null,"image":null,"text":{"content":[{"kind":"list","ordered":false,"items":[{"marker":"","content":[{"kind":"bold","text":"First"},{"kind":"plain","text":" step"}]}]}],"size":"small"}},
   {"block_id":"shot","kind":"image","height":null,"step":0,"dimmed":false,"sources":[],"text":null,"diagram":null,
    "image":{"evidence_record_id":"5b0c6f8e-2a41-4d7e-9f3a-0c1d2e3f4a51","file_sha256":"21258b31e40b50267b8d5da89ad7e9f0260cf70a7b0f46c5d68f1e603850dab2","crop":null,"covers":[{"x":1,"y":2,"w":30,"h":4}],"badge":{"label":"1","color":"red"},"alt":"Console","caption":"","marks":[]}}]}]}]}]}`

// canonicalDigest is a document's REQ-RC-041 digest, computed from the
// document as sent.
func canonicalDigest(t *testing.T, document []byte) string {
	t.Helper()
	canonical, err := canonicaljson.CanonicalizeExtension(document)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(bytes.TrimSuffix(canonical, []byte("\n")))
	return hex.EncodeToString(sum[:])
}

// TestCompositionPublicLifecycleAndAuthority_Integration drives the deck
// routes end to end (RC-FIX-105, RC-FIX-116, RC-FIX-117, RC-FIX-118): Table
// 6-A roles, create, read, save, retire, replay and conflicts, the Table 6-A2
// refusals that change nothing, the REQ-RC-140 events, list order and paging,
// and replay only through the deck's incident.
func TestCompositionPublicLifecycleAndAuthority_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "composition-lifecycle", TestRouteMode: appserver.TestRouteModeDisabled})
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
		"client_txn_id": "composition-lifecycle-incident", "incident_key": "IR-COMPOSITION", "title": "Composition lifecycle",
	})
	incidentID := incident["incident_id"].(string)
	collection := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID + "/report-compositions"
	type actor struct{ session, csrf *http.Cookie }
	userIDs := map[string]string{}
	actors := map[string]actor{"admin": {admin.Session, admin.CSRF}}
	for _, role := range []string{"viewer", "editor", "reviewer", "outsider", "deployment_admin"} {
		email := "composition-" + role + "@example.test"
		user := flowtest.SeedLocalUserFlags(t, harness.DB, email, role, "CompositionLifecycle1!", false, role == "deployment_admin", true)
		login := flowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, email, "CompositionLifecycle1!", nil)
		actors[role] = actor{login.Session, login.CSRF}
		userIDs[role] = user
		if role != "outsider" && role != "deployment_admin" {
			scenariotest.CreateMembership(t, harness.Server, admin, incidentID, map[string]any{
				"client_txn_id": "composition-membership-" + role, "user_id": user, "role": role,
			})
		}
	}
	do := func(role, method, url string, body any) *http.Response {
		t.Helper()
		a := actors[role]
		return httptestx.DoJSON(t, http.DefaultClient, method, url, body, httptestx.WithCookies(a.session, a.csrf), httptestx.WithHeader(authn.CSRFHeaderName, a.csrf.Value))
	}
	raw := func(role, method, url, body string) *http.Response {
		t.Helper()
		a := actors[role]
		return httptestx.DoRawJSON(t, http.DefaultClient, method, url, body, httptestx.WithCookies(a.session, a.csrf), httptestx.WithHeader(authn.CSRFHeaderName, a.csrf.Value))
	}
	data := func(response *http.Response, status int) map[string]any {
		t.Helper()
		return httptestx.RequireSuccessEnvelope(t, response, status)["data"].(map[string]any)
	}
	// denied checks an error answer and, when details are given, exactly the
	// details it carries.
	denied := func(response *http.Response, status int, code string, details ...map[string]any) {
		t.Helper()
		body := httptestx.RequireErrorEnvelope(t, response, status, code)
		if len(details) == 0 {
			return
		}
		if got := httptestx.RequireErrorDetails(t, body); !reflect.DeepEqual(got, details[0]) {
			t.Fatalf("%s details = %#v, want %#v", code, got, details[0])
		}
	}
	codeOnly := func(code string) map[string]any { return map[string]any{"code": code} }
	// The deck state, receipts and events of this incident, which no refused
	// request may change.
	state := func() string {
		t.Helper()
		var snapshot string
		if err := harness.DB.QueryRowContext(t.Context(), `SELECT jsonb_build_object(
 'decks',(SELECT coalesce(jsonb_agg(to_jsonb(c) ORDER BY composition_id),'[]') FROM report_compositions c),
 'receipts',(SELECT count(*) FROM route_idempotency WHERE route_key LIKE 'report_compositions.%')
)::text`).Scan(&snapshot); err != nil {
			t.Fatal(err)
		}
		return snapshot + " events=" + strconv.Itoa(collaborationsupport.CountIntents(t, harness.DB, collaborationsupport.IntentSelector{IncidentID: incidentID, EventFamily: "extension_resource_changed"}))
	}
	events := func(compositionID, reason string) int {
		t.Helper()
		return collaborationsupport.CountIntents(t, harness.DB, collaborationsupport.IntentSelector{
			IncidentID: incidentID, EventFamily: "extension_resource_changed", PayloadReasonCode: reason,
			SourceIdentity: reportcomposition.ResourceKind + ":" + compositionID,
		})
	}

	// Table 6-A: only an editor or higher creates, and deployment_admin
	// alone grants nothing.
	create := map[string]any{"client_txn_id": "create", "title": "Briefing <one>", "document": json.RawMessage(lifecycleDeck)}
	before := state()
	for _, role := range []string{"viewer", "outsider", "deployment_admin"} {
		status, code := http.StatusForbidden, "authorization_denied"
		if role == "outsider" || role == "deployment_admin" {
			status, code = http.StatusNotFound, "incident_not_found"
		}
		denied(do(role, http.MethodPost, collection, create), status, code)
	}
	denied(httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, collection, create, httptestx.WithCookies(actors["editor"].session)), http.StatusForbidden, "csrf_verification_failed")
	if after := state(); after != before {
		t.Fatalf("denied creates changed state:\n%s\n%s", before, after)
	}
	if listed := data(do("viewer", http.MethodGet, collection, nil), http.StatusOK); len(listed["composition_resources"].([]any)) != 0 {
		t.Fatal("denied requests created a deck")
	}

	// BR-3.6: a deck is created from a full document.
	created := data(do("editor", http.MethodPost, collection, create), http.StatusCreated)
	compositionID := created["composition_id"].(string)
	resource := collection + "/" + compositionID
	var sent any
	if err := json.Unmarshal([]byte(lifecycleDeck), &sent); err != nil {
		t.Fatal(err)
	}
	if created["draft_version"] != float64(1) || created["retired_at"] != nil || created["title"] != "Briefing <one>" || created["incident_id"] != incidentID ||
		created["updated_by_user_id"] != userIDs["editor"] || created["created_at"] != created["updated_at"] ||
		!reflect.DeepEqual(created["document"], sent) || created["document_sha256"] != canonicalDigest(t, []byte(lifecycleDeck)) {
		t.Fatal("invalid created deck", created)
	}
	if events(compositionID, "created") != 1 {
		t.Fatal("create was not announced once")
	}
	if replay := data(do("editor", http.MethodPost, collection, create), http.StatusCreated); !reflect.DeepEqual(created, replay) || events(compositionID, "created") != 1 {
		t.Fatal("create replay changed the committed deck or announced again")
	}
	// Table 6-A2: a committed key with a different normalized body is a Core
	// conflict; an omitted member compares as its default.
	denied(do("editor", http.MethodPost, collection, map[string]any{"client_txn_id": "create", "title": "Other", "document": json.RawMessage(lifecycleDeck)}), http.StatusConflict, "client_txn_conflict")
	empty := data(do("editor", http.MethodPost, collection, map[string]any{"client_txn_id": "create-empty"}), http.StatusCreated)
	if empty["title"] != "" || !reflect.DeepEqual(empty["document"], map[string]any{"schema_id": "cartulary.report_composition.v3", "slides": []any{}}) {
		t.Fatal("an empty create did not take the defaults", empty)
	}
	if replay := data(do("editor", http.MethodPost, collection, map[string]any{"client_txn_id": "create-empty", "title": "", "document": map[string]any{"slides": []any{}, "schema_id": "cartulary.report_composition.v3"}}), http.StatusCreated); !reflect.DeepEqual(replay, empty) {
		t.Fatal("explicit defaults did not replay the empty create", replay)
	}
	for _, role := range []string{"viewer", "editor", "reviewer", "admin"} {
		if read := data(do(role, http.MethodGet, resource, nil), http.StatusOK); !reflect.DeepEqual(created, read) {
			t.Fatal("member read changed the deck", role)
		}
	}
	for _, role := range []string{"outsider", "deployment_admin"} {
		denied(do(role, http.MethodGet, resource, nil), http.StatusNotFound, "incident_not_found")
		denied(do(role, http.MethodGet, collection, nil), http.StatusNotFound, "incident_not_found")
	}

	// Saving: a viewer may not, an editor may.
	rename := map[string]any{"client_txn_id": "rename", "base_draft_version": 1, "title": "Briefing"}
	before = state()
	for _, role := range []string{"viewer"} {
		denied(do(role, http.MethodPatch, resource, rename), http.StatusForbidden, "authorization_denied")
		denied(do(role, http.MethodDelete, resource, map[string]any{"client_txn_id": "retire-denied", "base_draft_version": 1}), http.StatusForbidden, "authorization_denied")
	}
	if after := state(); after != before {
		t.Fatalf("denied saves changed state:\n%s\n%s", before, after)
	}
	// A title-only save is a rename: no document bytes change.
	renamed := data(do("editor", http.MethodPatch, resource, rename), http.StatusOK)
	if renamed["draft_version"] != float64(2) || renamed["title"] != "Briefing" || renamed["document_sha256"] != created["document_sha256"] ||
		!reflect.DeepEqual(renamed["document"], created["document"]) || renamed["created_at"] != created["created_at"] || renamed["updated_at"] == created["updated_at"] {
		t.Fatal("a rename changed more than the title", renamed)
	}
	if events(compositionID, "renamed") != 1 || events(compositionID, "saved") != 0 {
		t.Fatal("a rename was not announced as renamed")
	}
	if replay := data(do("editor", http.MethodPatch, resource, rename), http.StatusOK); !reflect.DeepEqual(renamed, replay) || events(compositionID, "renamed") != 1 {
		t.Fatal("rename replay changed output or announced again")
	}
	originalRename := renamed
	// A document save; then one with both members.
	saved := data(do("admin", http.MethodPatch, resource, map[string]any{"client_txn_id": "save", "base_draft_version": 2, "document": map[string]any{"schema_id": "cartulary.report_composition.v3", "slides": []any{}}}), http.StatusOK)
	if saved["draft_version"] != float64(3) || saved["title"] != "Briefing" || saved["document_sha256"] != empty["document_sha256"] || saved["updated_by_user_id"] == renamed["updated_by_user_id"] {
		t.Fatal("a document save changed the wrong members", saved)
	}
	both := data(do("editor", http.MethodPatch, resource, map[string]any{"client_txn_id": "save-both", "base_draft_version": 3, "title": "Final", "document": json.RawMessage(lifecycleDeck)}), http.StatusOK)
	if both["draft_version"] != float64(4) || both["title"] != "Final" || both["document_sha256"] != created["document_sha256"] {
		t.Fatal("a save of both members", both)
	}
	if events(compositionID, "saved") != 2 {
		t.Fatal("document saves were not announced as saved")
	}
	// RC-FIX-105: a stale base fails with the current draft version and
	// changes nothing; a committed key with another body is a Core conflict.
	before = state()
	denied(do("editor", http.MethodPatch, resource, map[string]any{"client_txn_id": "stale", "base_draft_version": 1, "title": "Stale"}), http.StatusConflict, "conflict",
		map[string]any{"code": "composition_draft_version_conflict", "current_draft_version": float64(4)})
	// Receipts are scoped to their actor: the editor reuses its own key.
	denied(do("editor", http.MethodPatch, resource, map[string]any{"client_txn_id": "save-both", "base_draft_version": 4, "title": "Other"}), http.StatusConflict, "client_txn_conflict")
	// Table 6-A2: a body this NLSpec refuses changes nothing and keeps no
	// receipt, and its code and field are those of §15.
	deep := strings.Repeat("[", 6000) + strings.Repeat("]", 6000)
	var slides []string
	for i := range 121 {
		slides = append(slides, `{"slide_id":"s`+strconv.Itoa(i)+`","title":"","notes":"","rows":[{"height":null,"columns":[{"width":12,"blocks":[]}]}]}`)
	}
	overLimit := `{"schema_id":"cartulary.report_composition.v3","slides":[` + strings.Join(slides, ",") + `]}`
	for _, refused := range []struct {
		name, method, url, body string
		details                 map[string]any
	}{
		{"duplicate member", http.MethodPatch, resource, `{"client_txn_id":"bad","base_draft_version":4,"base_draft_version":4,"title":"x"}`, codeOnly("composition_schema_invalid")},
		{"version with a fraction", http.MethodPatch, resource, `{"client_txn_id":"bad","base_draft_version":4.0,"title":"x"}`, map[string]any{"code": "composition_schema_invalid", "field": "base_draft_version"}},
		{"unknown member", http.MethodPatch, resource, `{"client_txn_id":"bad","base_draft_version":4,"deck_ops":[]}`, map[string]any{"code": "composition_schema_invalid", "field": "deck_ops"}},
		{"neither title nor document", http.MethodPatch, resource, `{"client_txn_id":"bad","base_draft_version":4}`, codeOnly("composition_schema_invalid")},
		{"null document", http.MethodPatch, resource, `{"client_txn_id":"bad","base_draft_version":4,"document":null}`, map[string]any{"code": "composition_schema_invalid", "field": "document"}},
		{"title with a line feed", http.MethodPost, collection, `{"client_txn_id":"bad","title":"a\nb"}`, map[string]any{"code": "composition_schema_invalid", "field": "title"}},
		{"omitted document member", http.MethodPost, collection, `{"client_txn_id":"bad","document":{"schema_id":"cartulary.report_composition.v3"}}`, map[string]any{"code": "composition_schema_invalid", "field": "document.slides"}},
		{"duplicate slide", http.MethodPost, collection, `{"client_txn_id":"bad","document":{"schema_id":"cartulary.report_composition.v3","slides":[` + slides[0] + `,` + slides[0] + `]}}`, map[string]any{"code": "composition_duplicate_id", "field": "document.slides[1].slide_id"}},
		{"slides over the limit", http.MethodPost, collection, `{"client_txn_id":"bad","document":` + overLimit + `}`, map[string]any{"code": "composition_limit_exceeded", "field": "document.slides", "limit": float64(120)}},
		{"deep nesting", http.MethodPatch, resource, `{"client_txn_id":"bad","base_draft_version":4,"document":` + deep + `}`, map[string]any{"code": "composition_schema_invalid", "field": "document"}},
		// REQ-RC-019d: U+0000 anywhere is refused first, naming its member.
		{"U+0000 in a document", http.MethodPatch, resource, `{"client_txn_id":"bad","base_draft_version":4,"document":{"slides":[{"notes":"a\u0000"}]}}`, map[string]any{"code": "composition_schema_invalid", "field": "document"}},
		{"U+0000 in a key", http.MethodDelete, resource, `{"client_txn_id":"retire\u0000","base_draft_version":4}`, map[string]any{"code": "composition_schema_invalid", "field": "client_txn_id"}},
		{"U+0000 in a member name", http.MethodPost, collection, `{"client_txn_id":"bad","ti\u0000tle":""}`, codeOnly("composition_schema_invalid")},
		// A committed key does not reach its replay or conflict check.
		{"U+0000 under a committed key", http.MethodPatch, resource, `{"client_txn_id":"rename","base_draft_version":1,"title":"Briefing\u0000"}`, map[string]any{"code": "composition_schema_invalid", "field": "title"}},
	} {
		denied(raw("editor", refused.method, refused.url, refused.body), http.StatusBadRequest, "invalid_request", refused.details)
	}
	// SP-19 (G-55): a client_txn_id over its 128-byte bound is the request's
	// defect on every mutating route. The key is incompressible: PostgreSQL
	// compresses an index entry before it applies its size limit.
	var longKey strings.Builder
	for i := 0; longKey.Len() < 4096; i++ {
		sum := sha256.Sum256([]byte(strconv.Itoa(i)))
		longKey.WriteString(hex.EncodeToString(sum[:]))
	}
	for _, refused := range []struct {
		method, url string
		body        map[string]any
	}{
		{http.MethodPost, collection, map[string]any{"client_txn_id": longKey.String()}},
		{http.MethodPatch, resource, map[string]any{"client_txn_id": longKey.String(), "base_draft_version": 4, "title": "x"}},
		{http.MethodDelete, resource, map[string]any{"client_txn_id": longKey.String(), "base_draft_version": 4}},
	} {
		denied(do("editor", refused.method, refused.url, refused.body), http.StatusBadRequest, "invalid_request", map[string]any{"code": "composition_schema_invalid", "field": "client_txn_id"})
	}
	if after := state(); after != before {
		t.Fatalf("refused requests changed state:\n%s\n%s", before, after)
	}

	// REQ-RC-034a: a list item is the resource view without its document,
	// and the list holds every deck of the incident.
	resources := data(do("viewer", http.MethodGet, collection, nil), http.StatusOK)["composition_resources"].([]any)
	item := maps.Clone(both)
	delete(item, "document")
	emptyItem := maps.Clone(empty)
	delete(emptyItem, "document")
	if want := []any{item, emptyItem}; !reflect.DeepEqual(resources, want) {
		t.Fatalf("list = %#v, want %#v", resources, want)
	}
	// Singleton reads reject pagination members (REQ-RC-031a).
	denied(do("viewer", http.MethodGet, resource+"?limit=1", nil), http.StatusBadRequest, "invalid_pagination_request")

	// RC-FIX-118: retire, then read and save.
	retire := map[string]any{"client_txn_id": "retire", "base_draft_version": 4}
	retired := data(do("editor", http.MethodDelete, resource, retire), http.StatusOK)
	if retired["retired_at"] == nil || retired["retired_at"] != retired["updated_at"] || retired["draft_version"] != float64(4) || retired["title"] != "Final" {
		t.Fatal("retirement lost its state", retired)
	}
	if events(compositionID, "soft_deleted") != 1 {
		t.Fatal("retirement was not announced")
	}
	if replay := data(do("editor", http.MethodDelete, resource, retire), http.StatusOK); !reflect.DeepEqual(retired, replay) || events(compositionID, "soft_deleted") != 1 {
		t.Fatal("retirement replay changed its timestamp or announced again")
	}
	before = state()
	for _, operation := range []struct {
		method string
		body   map[string]any
	}{
		{http.MethodPatch, map[string]any{"client_txn_id": "after-retire", "base_draft_version": 4, "title": "Late"}},
		{http.MethodPatch, map[string]any{"client_txn_id": "after-retire-stale", "base_draft_version": 1, "title": "Late"}},
		{http.MethodDelete, map[string]any{"client_txn_id": "retire-again", "base_draft_version": 4}},
	} {
		denied(do("editor", operation.method, resource, operation.body), http.StatusConflict, "conflict", codeOnly("composition_resource_retired"))
	}
	denied(do("editor", http.MethodDelete, resource, map[string]any{"client_txn_id": "retire", "base_draft_version": 3}), http.StatusConflict, "client_txn_conflict")
	if read := data(do("viewer", http.MethodGet, resource, nil), http.StatusOK); !reflect.DeepEqual(retired, read) {
		t.Fatal("a retired deck is not readable as retired")
	}
	if replay := data(do("editor", http.MethodPatch, resource, rename), http.StatusOK); !reflect.DeepEqual(replay, originalRename) {
		t.Fatal("exact replay was changed by retirement", replay)
	}
	if after := state(); after != before {
		t.Fatalf("requests after retirement changed state:\n%s\n%s", before, after)
	}

	// REQ-RC-033: a committed result is replayed only through the incident
	// that owns its deck.
	otherIncident := scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
		"client_txn_id": "composition-lifecycle-other-incident", "incident_key": "IR-COMPOSITION-OTHER", "title": "Other composition incident",
	})
	otherIncidentID := otherIncident["incident_id"].(string)
	scenariotest.CreateMembership(t, harness.Server, admin, otherIncidentID, map[string]any{
		"client_txn_id": "composition-membership-other-editor", "user_id": userIDs["editor"], "role": "editor",
	})
	foreign := harness.Server.HTTP.URL + "/api/v1/incidents/" + otherIncidentID + "/report-compositions/" + compositionID
	for _, committed := range []struct {
		method string
		body   map[string]any
	}{{http.MethodPatch, rename}, {http.MethodDelete, retire}, {http.MethodGet, nil}} {
		denied(do("editor", committed.method, foreign, committed.body), http.StatusNotFound, "not_found", codeOnly("composition_not_found"))
	}
	if after := state(); after != before {
		t.Fatalf("a cross-incident replay changed state:\n%s\n%s", before, after)
	}

	// REQ-RC-031a and Core 01 REQ-01-554: the list pages by keyset, active
	// decks first, newest first, then composition_id; a deck retired between
	// pages moves to the retired half and is listed again there.
	otherCollection := harness.Server.HTTP.URL + "/api/v1/incidents/" + otherIncidentID + "/report-compositions"
	ids := map[string]string{}
	for _, name := range []string{"d1", "d2", "d3", "d4", "d5"} {
		ids[name] = data(do("editor", http.MethodPost, otherCollection, map[string]any{"client_txn_id": "page-" + name, "title": name}), http.StatusCreated)["composition_id"].(string)
		time.Sleep(2 * time.Millisecond)
	}
	// d2 and d3 tie on updated_at; composition_id orders them.
	if _, err := harness.DB.ExecContext(t.Context(), `UPDATE report_compositions SET updated_at = (SELECT updated_at FROM report_compositions WHERE composition_id = $1) WHERE composition_id = $2`, ids["d3"], ids["d2"]); err != nil {
		t.Fatal(err)
	}
	tied := []string{ids["d2"], ids["d3"]}
	if tied[1] < tied[0] {
		tied[0], tied[1] = tied[1], tied[0]
	}
	data(do("editor", http.MethodDelete, otherCollection+"/"+ids["d1"], map[string]any{"client_txn_id": "page-retire-d1", "base_draft_version": 1}), http.StatusOK)
	order := []string{ids["d5"], ids["d4"], tied[0], tied[1], ids["d1"]}
	page := func(role, query string) ([]string, *string) {
		t.Helper()
		body := httptestx.RequireSuccessEnvelope(t, do(role, http.MethodGet, otherCollection+query, nil), http.StatusOK)
		listed := []string{}
		for _, item := range body["data"].(map[string]any)["composition_resources"].([]any) {
			listed = append(listed, item.(map[string]any)["composition_id"].(string))
		}
		paging := body["meta"].(map[string]any)["paging"].(map[string]any)
		next, _ := paging["next_cursor"].(string)
		if (next != "") != paging["has_more"].(bool) {
			t.Fatalf("paging %v disagrees with its cursor", paging)
		}
		if next == "" {
			return listed, nil
		}
		return listed, &next
	}
	walk := func(role string, limit int, between func(int)) []string {
		t.Helper()
		all, cursor := page(role, "?limit="+strconv.Itoa(limit))
		for pages := 1; cursor != nil; pages++ {
			if pages > len(order) {
				t.Fatalf("limit %d still had a next page after %d pages", limit, pages)
			}
			if between != nil {
				between(pages)
			}
			var listed []string
			listed, cursor = page(role, "?cursor_token="+url.QueryEscape(*cursor))
			if len(listed) == 0 || len(listed) > limit {
				t.Fatalf("page %d held %d items with limit %d", pages+1, len(listed), limit)
			}
			all = append(all, listed...)
		}
		return all
	}
	for _, limit := range []int{1, 2, 5} {
		if got := walk("editor", limit, nil); !reflect.DeepEqual(got, order) {
			t.Fatalf("limit %d listed %v, want %v", limit, got, order)
		}
	}
	// Core 01 REQ-01-583: the list query is the platform's.
	for _, query := range []struct{ query, code, reason string }{
		{"?limit=1&limit=2", "invalid_list_query", "duplicate_query_member"},
		{"?zeta=1", "invalid_list_query", "unknown_query_member"},
		{"?page_size=1", "invalid_pagination_request", "invalid_limit"},
		{"?offset=1", "invalid_pagination_request", "invalid_limit"},
	} {
		refused := httptestx.RequireErrorEnvelope(t, do("viewer", http.MethodGet, collection+query.query, nil), http.StatusBadRequest, query.code)
		if reason := refused["error"].(map[string]any)["details"].(map[string]any)["reason_code"]; reason != query.reason {
			t.Fatalf("list query %s: reason %v, want %s", query.query, reason, query.reason)
		}
	}
	// Another actor's cursor and a cursor of another incident are refused.
	scenariotest.CreateMembership(t, harness.Server, admin, otherIncidentID, map[string]any{
		"client_txn_id": "composition-membership-other-viewer", "user_id": userIDs["viewer"], "role": "viewer",
	})
	_, cursor := page("editor", "?limit=1")
	denied(do("viewer", http.MethodGet, otherCollection+"?cursor_token="+url.QueryEscape(*cursor), nil), http.StatusBadRequest, "invalid_pagination_request")
	denied(do("editor", http.MethodGet, collection+"?cursor_token="+url.QueryEscape(*cursor), nil), http.StatusBadRequest, "invalid_pagination_request")
	got := walk("editor", 2, func(pages int) {
		if pages == 1 {
			data(do("editor", http.MethodDelete, otherCollection+"/"+ids["d5"], map[string]any{"client_txn_id": "page-retire-d5", "base_draft_version": 1}), http.StatusOK)
		}
	})
	if want := []string{ids["d5"], ids["d4"], tied[0], tied[1], ids["d5"], ids["d1"]}; !reflect.DeepEqual(got, want) {
		t.Fatalf("a retirement between pages listed %v, want %v", got, want)
	}

	// AC-689: a reviewer creates, saves and retires as an editor does.
	reviewed := data(do("reviewer", http.MethodPost, collection, map[string]any{"client_txn_id": "reviewer-create", "title": "Reviewed", "document": json.RawMessage(lifecycleDeck)}), http.StatusCreated)
	reviewedResource := collection + "/" + reviewed["composition_id"].(string)
	if saved := data(do("reviewer", http.MethodPatch, reviewedResource, map[string]any{"client_txn_id": "reviewer-save", "base_draft_version": 1, "title": "Reviewed again"}), http.StatusOK); saved["title"] != "Reviewed again" || saved["updated_by_user_id"] != userIDs["reviewer"] {
		t.Fatal("a reviewer's save", saved)
	}
	data(do("reviewer", http.MethodDelete, reviewedResource, map[string]any{"client_txn_id": "reviewer-retire", "base_draft_version": 2}), http.StatusOK)

	// A committed replay is not authority: a removed member cannot retrieve it.
	scenariotest.DeleteMembershipVersion(t, harness.Server, admin, incidentID, userIDs["editor"], 1)
	denied(do("editor", http.MethodPatch, resource, rename), http.StatusNotFound, "incident_not_found")
	denied(do("editor", http.MethodPost, collection, create), http.StatusNotFound, "incident_not_found")
	denied(do("editor", http.MethodGet, resource, nil), http.StatusNotFound, "incident_not_found")
}
