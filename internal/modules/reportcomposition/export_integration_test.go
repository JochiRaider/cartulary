package reportcomposition_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/server"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition/deckpdf"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/renderprocess"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/reportingfixture"
)

// exportRuntime is the application fixture renderer, which a test can hold
// before a deck render or make refuse one. Reporting's stages pass through.
type exportRuntime struct {
	reportingfixture.Runtime
	mu      sync.Mutex
	gate    chan struct{}
	refusal map[string]any
	started chan struct{}
}

func (r *exportRuntime) Run(ctx context.Context, input []byte, outputs []renderprocess.Output) (renderprocess.Result, error) {
	var request struct {
		Operation      string `json:"operation"`
		DocumentSHA256 string `json:"document_sha256"`
		Images         []any  `json:"images"`
	}
	if err := json.Unmarshal(input, &request); err != nil || request.Operation != "deck_pdf" {
		return r.Runtime.Run(ctx, input, outputs)
	}
	r.mu.Lock()
	gate, refusal, started := r.gate, r.refusal, r.started
	r.mu.Unlock()
	if started != nil {
		started <- struct{}{}
	}
	if gate != nil {
		select {
		case <-gate:
		case <-ctx.Done():
			return renderprocess.Result{}, ctx.Err()
		}
	}
	if refusal == nil {
		return r.Runtime.Run(ctx, input, outputs)
	}
	if len(request.Images) != 0 {
		return renderprocess.Result{}, fmt.Errorf("the refusing fixture takes decks without images")
	}
	protocol, err := json.Marshal(map[string]any{
		"schema_id": "cartulary.report_composition_deck_stage_result.v1", "operation": "deck_pdf", "outcome": "refused",
		"document_sha256": request.DocumentSHA256,
		// The images digest of a deck without images.
		"images_sha256": "ec8053f4829ac6adc2431681347ba9141439aac4dc441ba0965812af412e4b6c",
		"page_count":    nil, "pdf_sha256": nil, "refusal": refusal,
	})
	return renderprocess.Result{Protocol: protocol, Files: map[string][]byte{}, NetworkObservations: []renderprocess.NetworkObservation{{Kind: "loopback_allowed", DestinationClass: "loopback", Allowed: true, Count: 1}}}, err
}

func (r *exportRuntime) set(gate chan struct{}, refusal map[string]any, started chan struct{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gate, r.refusal, r.started = gate, refusal, started
}

// exportDeck is a deck of seven slides, each with a text block; the last
// also has a diagram and a text block on step 2, so it shows three steps.
func exportDeck(extra ...string) json.RawMessage {
	slides := make([]string, 0, 7)
	for number := 1; number <= 7; number++ {
		blocks := fmt.Sprintf(`{"block_id":"words%d","kind":"text","height":null,"step":0,"dimmed":false,"sources":[],"diagram":null,"image":null,"text":{"content":[{"kind":"paragraph","lines":[[{"kind":"plain","text":"Slide %d"}]]}],"size":"normal"}}`, number, number)
		if number == 7 {
			blocks += `,{"block_id":"flow7","kind":"diagram","height":1,"step":0,"dimmed":false,"sources":[],"text":null,"image":null,"diagram":{"mermaid":"flowchart LR\n  A --> B","dimmed_boxes":[],"positions":[],"reveals":[],"marks":[]}}` +
				`,{"block_id":"later7","kind":"text","height":null,"step":2,"dimmed":false,"sources":[],"diagram":null,"image":null,"text":{"content":[{"kind":"paragraph","lines":[[{"kind":"plain","text":"Later"}]]}],"size":"normal"}}`
		}
		for _, block := range extra {
			if number == 3 {
				blocks += "," + block
			}
		}
		slides = append(slides, fmt.Sprintf(`{"slide_id":"slide%d","title":"Slide %d","notes":"Not printed.","rows":[{"height":null,"columns":[{"width":12,"blocks":[%s]}]}]}`, number, number, blocks))
	}
	return json.RawMessage(`{"schema_id":"cartulary.report_composition.v3","slides":[` + strings.Join(slides, ",") + `]}`)
}

// exportFixture is one server with an incident, an admin, an editor and a
// viewer, and the deck routes of that incident.
type exportFixture struct {
	t          *testing.T
	app        *appsupport.Runtime
	harness    *appsupport.ServerHarness
	runtime    *exportRuntime
	incidentID string
	collection string
	actors     map[string]authcookietest.AuthCookies
	userIDs    map[string]string
}

func startExportFixture(t *testing.T, prefix string) *exportFixture {
	t.Helper()
	renderer := &exportRuntime{}
	app := appsupport.StartRuntime(t)
	harness := app.StartServer(t, appsupport.ServerOptions{
		Prefix: prefix, TestRouteMode: appserver.TestRouteModeDisabled,
		ConfigureRuntime: func(options *server.Options) { options.ReportingRuntime = renderer },
	})
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
		"client_txn_id": prefix + "-incident", "incident_key": "IR-" + strings.ToUpper(prefix), "title": "Deck exports",
	})
	f := &exportFixture{t: t, app: app, harness: harness, runtime: renderer, incidentID: incident["incident_id"].(string),
		actors: map[string]authcookietest.AuthCookies{"admin": admin}, userIDs: map[string]string{}}
	f.collection = harness.Server.HTTP.URL + "/api/v1/incidents/" + f.incidentID + "/report-compositions"
	for _, role := range []string{"editor", "reviewer", "viewer", "outsider"} {
		email := prefix + "-" + role + "@example.test"
		f.userIDs[role] = flowtest.SeedLocalUserFlags(t, harness.DB, email, role, "DeckExports1!", false, false, true)
		f.actors[role] = flowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, email, "DeckExports1!", nil)
		if role != "outsider" {
			scenariotest.CreateMembership(t, harness.Server, admin, f.incidentID, map[string]any{
				"client_txn_id": prefix + "-membership-" + role, "user_id": f.userIDs[role], "role": role,
			})
		}
	}
	return f
}

func (f *exportFixture) do(role, method, url string, body any) *http.Response {
	f.t.Helper()
	a := f.actors[role]
	return httptestx.DoJSON(f.t, http.DefaultClient, method, url, body, httptestx.WithCookies(a.Session, a.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, a.CSRF.Value))
}

func (f *exportFixture) data(response *http.Response, status int) map[string]any {
	f.t.Helper()
	return httptestx.RequireSuccessEnvelope(f.t, response, status)["data"].(map[string]any)
}

func (f *exportFixture) denied(response *http.Response, status int, code string, details map[string]any) {
	f.t.Helper()
	body := httptestx.RequireErrorEnvelope(f.t, response, status, code)
	if details != nil {
		if got := httptestx.RequireErrorDetails(f.t, body); !reflect.DeepEqual(got, details) {
			f.t.Fatalf("%s details = %#v, want %#v", code, got, details)
		}
	}
}

func (f *exportFixture) createDeck(txn, title string, document json.RawMessage) map[string]any {
	f.t.Helper()
	return f.data(f.do("editor", http.MethodPost, f.collection, map[string]any{"client_txn_id": txn, "title": title, "document": document}), http.StatusCreated)
}

func (f *exportFixture) start(role, compositionID, txn string, version any, pages string) *http.Response {
	f.t.Helper()
	body := map[string]any{"client_txn_id": txn, "base_draft_version": version}
	if pages != "" {
		body["pages"] = pages
	}
	return f.do(role, http.MethodPost, f.collection+"/"+compositionID+"/exports", body)
}

func (f *exportFixture) job(jobID string, status string) map[string]any {
	f.t.Helper()
	return httptestx.PollJob(f.t, f.harness.Server.HTTP.URL, jobID, httptestx.PollOptions{
		Timeout: 20 * time.Second, Request: []func(*http.Request){httptestx.WithCookies(f.actors["editor"].Session)},
	}, status)
}

// frozenInputs counts export Job inputs still stored.
func (f *exportFixture) frozenInputs() int {
	f.t.Helper()
	var count int
	if err := f.harness.DB.QueryRowContext(f.t.Context(), `SELECT count(*) FROM report_composition_export_jobs`).Scan(&count); err != nil {
		f.t.Fatal(err)
	}
	return count
}

func (f *exportFixture) failure(jobID string) map[string]any {
	f.t.Helper()
	job := f.job(jobID, "failed")
	summary := job["error_summary"].(map[string]any)
	if summary["code"] != "composition_export_failed" {
		f.t.Fatalf("error summary = %#v", summary)
	}
	return summary["details"].(map[string]any)
}

// TestCompositionExportLifecycle_Integration drives the export routes of
// Table 6-A end to end (REQ-RC-130, REQ-RC-133, REQ-RC-135, REQ-RC-136,
// RC-FIX-114): refusals that start nothing, a frozen input that later saves
// do not change, the stored export and its PDF download, both page modes,
// replays, roles, deletion, retention of the newest 20 and a retired deck's
// exports.
func TestCompositionExportLifecycle_Integration(t *testing.T) {
	f := startExportFixture(t, "deck-export")
	deck := f.createDeck("deck", `Review: "phase/2"`, exportDeck())
	compositionID := deck["composition_id"].(string)
	exports := f.collection + "/" + compositionID + "/exports"

	empty := f.createDeck("empty", "Empty", json.RawMessage(`{"schema_id":"cartulary.report_composition.v3","slides":[]}`))
	f.denied(f.start("editor", empty["composition_id"].(string), "empty-export", 1, ""), http.StatusConflict, "conflict", map[string]any{"code": "composition_export_empty"})
	f.denied(f.start("editor", compositionID, "stale-export", 2, ""), http.StatusConflict, "conflict", map[string]any{"code": "composition_draft_version_conflict", "current_draft_version": float64(1)})
	f.denied(f.start("viewer", compositionID, "viewer-export", 1, ""), http.StatusForbidden, "authorization_denied", nil)
	f.denied(f.start("outsider", compositionID, "outsider-export", 1, ""), http.StatusNotFound, "incident_not_found", nil)
	f.denied(f.start("editor", compositionID, "bad-pages", 1, "all"), http.StatusBadRequest, "invalid_request", map[string]any{"code": "composition_schema_invalid", "field": "pages"})
	f.denied(f.do("editor", http.MethodPost, exports, map[string]any{"client_txn_id": "extra", "base_draft_version": 1, "format": "pdf"}), http.StatusBadRequest, "invalid_request", nil)
	if f.frozenInputs() != 0 {
		t.Fatal("a refused export start stored a frozen input")
	}

	// The Job renders the document as it was when the export started: a
	// save while the render is held changes nothing the export stores.
	gate, started := make(chan struct{}), make(chan struct{}, 1)
	f.runtime.set(gate, nil, started)
	job := f.data(f.start("editor", compositionID, "export-one", 1, ""), http.StatusAccepted)
	if job["status"] != "queued" || job["progress"].(map[string]any)["total"] != float64(7) {
		t.Fatalf("export Job = %#v", job)
	}
	<-started
	if replay := f.data(f.start("editor", compositionID, "export-one", 1, ""), http.StatusAccepted); replay["job_id"] != job["job_id"] {
		t.Fatalf("replayed export start = %#v, want Job %v", replay, job["job_id"])
	}
	f.denied(f.start("editor", compositionID, "export-one", 1, "steps"), http.StatusConflict, "client_txn_conflict", nil)
	saved := f.data(f.do("editor", http.MethodPatch, f.collection+"/"+compositionID, map[string]any{
		"client_txn_id": "save-during-export", "base_draft_version": 1, "document": exportDeck(`{"block_id":"added","kind":"text","height":null,"step":0,"dimmed":false,"sources":[],"diagram":null,"image":null,"text":{"content":[{"kind":"paragraph","lines":[[{"kind":"plain","text":"New"}]]}],"size":"normal"}}`),
	}), http.StatusOK)
	close(gate)
	f.runtime.set(nil, nil, nil)
	done := f.job(job["job_id"].(string), "succeeded")
	summary := done["result_summary"].(map[string]any)
	refs := summary["resource_refs"].([]any)
	if summary["code"] != "composition_exported" || len(refs) != 1 {
		t.Fatalf("result summary = %#v", summary)
	}
	ref := refs[0].(map[string]any)
	exportID := ref["id"].(string)
	if ref["kind"] != "composition_export" || ref["route"] != "/api/v1/incidents/"+f.incidentID+"/report-compositions/"+compositionID+"/exports/"+exportID {
		t.Fatalf("resource reference = %#v", ref)
	}
	if f.frozenInputs() != 0 {
		t.Fatal("a finished export kept its frozen input")
	}
	view := f.data(f.do("viewer", http.MethodGet, exports+"/"+exportID, nil), http.StatusOK)
	if len(view) != 10 || view["export_id"] != exportID || view["composition_id"] != compositionID || view["draft_version"] != float64(1) ||
		view["document_sha256"] != deck["document_sha256"] || view["document_sha256"] == saved["document_sha256"] ||
		view["pages"] != "slides" || view["page_count"] != float64(7) || view["created_by_user_id"] != f.userIDs["editor"] {
		t.Fatalf("export view = %#v", view)
	}

	download := f.do("viewer", http.MethodGet, exports+"/"+exportID+"/content", nil)
	pdf, err := io.ReadAll(download.Body)
	_ = download.Body.Close()
	if err != nil || download.StatusCode != http.StatusOK {
		t.Fatalf("download = %d, %v", download.StatusCode, err)
	}
	sum := sha256.Sum256(pdf)
	_, params, _ := mime.ParseMediaType(download.Header.Get("Content-Disposition"))
	if hex.EncodeToString(sum[:]) != view["pdf_sha256"] || int64(len(pdf)) != int64(view["byte_size"].(float64)) ||
		download.Header.Get("Content-Type") != "application/pdf" || download.Header.Get("Content-Length") != strconv.Itoa(len(pdf)) ||
		params["filename"] != "Review_ _phase_2_.pdf" || download.Header.Get("X-Content-Type-Options") != "nosniff" ||
		download.Header.Get("Cache-Control") != httptestx.APICacheControl || download.Header.Get("Content-Security-Policy") != "sandbox; default-src 'none'" {
		t.Fatalf("download headers = %#v, %d bytes", download.Header, len(pdf))
	}
	if summary, err := deckpdf.Inspect(pdf); err != nil || summary.Pages != 7 {
		t.Fatalf("downloaded PDF = %+v, %v", summary, err)
	}
	f.denied(f.do("viewer", http.MethodGet, exports+"/"+exportID+"?limit=1", nil), http.StatusBadRequest, "invalid_pagination_request", nil)

	// steps: one page per step of each slide. A reviewer exports as an
	// editor does (AC-689).
	steps := f.data(f.start("reviewer", compositionID, "export-steps", 2, "steps"), http.StatusAccepted)
	stepsID := f.job(steps["job_id"].(string), "succeeded")["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)["id"].(string)
	if stepsView := f.data(f.do("editor", http.MethodGet, exports+"/"+stepsID, nil), http.StatusOK); stepsView["pages"] != "steps" || stepsView["page_count"] != float64(9) || stepsView["draft_version"] != float64(2) {
		t.Fatalf("steps export = %#v", stepsView)
	}
	listed := f.data(f.do("viewer", http.MethodGet, exports, nil), http.StatusOK)["exports"].([]any)
	if len(listed) != 2 || listed[0].(map[string]any)["export_id"] != stepsID || listed[1].(map[string]any)["export_id"] != exportID {
		t.Fatalf("export list = %#v", listed)
	}
	if got := collaborationsupport.CountIntents(t, f.harness.DB, collaborationsupport.IntentSelector{IncidentID: f.incidentID, PayloadReasonCode: "exports_changed"}); got != 2 {
		t.Fatalf("exports_changed events = %d, want 2", got)
	}

	// Deleting an export removes it and its PDF; a replay answers the same.
	// A reviewer deletes as an editor does (AC-689).
	f.denied(f.do("viewer", http.MethodDelete, exports+"/"+exportID, map[string]any{"client_txn_id": "delete-one"}), http.StatusForbidden, "authorization_denied", nil)
	deleted := f.data(f.do("reviewer", http.MethodDelete, exports+"/"+exportID, map[string]any{"client_txn_id": "delete-one"}), http.StatusOK)
	if !reflect.DeepEqual(deleted, view) {
		t.Fatalf("deleted export = %#v, want %#v", deleted, view)
	}
	if replay := f.data(f.do("reviewer", http.MethodDelete, exports+"/"+exportID, map[string]any{"client_txn_id": "delete-one"}), http.StatusOK); !reflect.DeepEqual(replay, view) {
		t.Fatalf("replayed delete = %#v", replay)
	}
	missing := map[string]any{"code": "composition_export_not_found"}
	// The receipt names the deck and the export (REQ-RC-033): the same key
	// through another deck of the incident replays nothing and finds nothing.
	f.denied(f.do("reviewer", http.MethodDelete, f.collection+"/"+empty["composition_id"].(string)+"/exports/"+exportID, map[string]any{"client_txn_id": "delete-one"}), http.StatusNotFound, "not_found", missing)
	f.denied(f.do("viewer", http.MethodGet, exports+"/"+exportID, nil), http.StatusNotFound, "not_found", missing)
	f.denied(f.do("viewer", http.MethodGet, exports+"/"+exportID+"/content", nil), http.StatusNotFound, "not_found", missing)
	f.denied(f.do("editor", http.MethodDelete, exports+"/"+exportID, map[string]any{"client_txn_id": "delete-again"}), http.StatusNotFound, "not_found", missing)
	f.denied(f.do("viewer", http.MethodGet, f.collection+"/"+empty["composition_id"].(string)+"/exports/"+stepsID, nil), http.StatusNotFound, "not_found", missing)
	var chunks int
	if err := f.harness.DB.QueryRowContext(t.Context(), `SELECT count(*) FROM report_composition_export_chunks WHERE export_id = $1`, exportID).Scan(&chunks); err != nil || chunks != 0 {
		t.Fatalf("deleted export kept %d chunks: %v", chunks, err)
	}
	if got := collaborationsupport.CountIntents(t, f.harness.DB, collaborationsupport.IntentSelector{IncidentID: f.incidentID, PayloadReasonCode: "exports_changed"}); got != 3 {
		t.Fatalf("exports_changed events = %d, want 3", got)
	}

	// A deck keeps its newest 20 exports (REQ-RC-135, RC-FIX-114).
	for n := range 20 {
		started := f.data(f.start("editor", compositionID, "retention-"+strconv.Itoa(n), 2, ""), http.StatusAccepted)
		f.job(started["job_id"].(string), "succeeded")
	}
	page := f.data(f.do("viewer", http.MethodGet, exports+"?limit=50", nil), http.StatusOK)["exports"].([]any)
	if len(page) != 20 {
		t.Fatalf("deck keeps %d exports, want 20", len(page))
	}
	for _, listedExport := range page {
		if listedExport.(map[string]any)["export_id"] == stepsID {
			t.Fatal("the oldest export survived the 21st")
		}
	}
	first := httptestx.RequireSuccessEnvelope(t, f.do("viewer", http.MethodGet, exports+"?limit=15", nil), http.StatusOK)
	cursor := first["meta"].(map[string]any)["paging"].(map[string]any)["next_cursor"].(string)
	rest := f.data(f.do("viewer", http.MethodGet, exports+"?limit=15&cursor_token="+cursor, nil), http.StatusOK)["exports"].([]any)
	if len(first["data"].(map[string]any)["exports"].([]any)) != 15 || len(rest) != 5 || !reflect.DeepEqual(append(first["data"].(map[string]any)["exports"].([]any), rest...), page) {
		t.Fatal("export pages do not continue the export order")
	}

	// A retired deck exports no more, and its exports stay readable and
	// deletable (REQ-RC-027).
	f.data(f.do("editor", http.MethodDelete, f.collection+"/"+compositionID, map[string]any{"client_txn_id": "retire", "base_draft_version": 2}), http.StatusOK)
	f.denied(f.start("editor", compositionID, "retired-export", 2, ""), http.StatusConflict, "conflict", map[string]any{"code": "composition_resource_retired"})
	kept := page[0].(map[string]any)["export_id"].(string)
	f.data(f.do("viewer", http.MethodGet, exports+"/"+kept, nil), http.StatusOK)
	f.data(f.do("editor", http.MethodDelete, exports+"/"+kept, map[string]any{"client_txn_id": "delete-retired"}), http.StatusOK)
}

// TestCompositionExportFailures_Integration checks that a failed or
// canceled export stores nothing and says why (REQ-RC-131, REQ-RC-134,
// Table 11-B): a renderer refusal names slide 7, an unavailable image names
// its slide and block, the requester's lost role ends the Job, the incident
// runs at most four exports, the worker one attempt at a time, and a canceled
// Job leaves no input.
func TestCompositionExportFailures_Integration(t *testing.T) {
	f := startExportFixture(t, "deck-export-failures")
	deck := f.createDeck("deck", "Failures", exportDeck())
	compositionID := deck["composition_id"].(string)
	stored := func() int {
		t.Helper()
		var count int
		if err := f.harness.DB.QueryRowContext(t.Context(), `SELECT count(*) FROM report_composition_exports`).Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}

	f.runtime.set(nil, map[string]any{"reason_code": "diagram_construct_refused", "slide_id": "slide7", "block_id": "flow7", "construct": "click"}, nil)
	refused := f.data(f.start("editor", compositionID, "refused", 1, ""), http.StatusAccepted)
	if details := f.failure(refused["job_id"].(string)); !reflect.DeepEqual(details, map[string]any{
		"reason_code": "diagram_construct_refused", "slide_number": float64(7), "slide_id": "slide7", "block_id": "flow7", "construct": "click",
	}) {
		t.Fatalf("refusal details = %#v", details)
	}
	f.runtime.set(nil, map[string]any{"reason_code": "diagram_layout_failed", "slide_id": "slide7", "block_id": "flow7", "construct": nil}, nil)
	layout := f.data(f.start("editor", compositionID, "layout-failure", 1, ""), http.StatusAccepted)
	if details := f.failure(layout["job_id"].(string)); !reflect.DeepEqual(details, map[string]any{
		"reason_code": "diagram_layout_failed", "slide_number": float64(7), "slide_id": "slide7", "block_id": "flow7",
	}) {
		t.Fatalf("layout failure details = %#v", details)
	}
	f.runtime.set(nil, map[string]any{"reason_code": "diagram_unparsable", "slide_id": "slide9", "block_id": nil, "construct": nil}, nil)
	broken := f.data(f.start("editor", compositionID, "broken-protocol", 1, ""), http.StatusAccepted)
	if details := f.failure(broken["job_id"].(string)); !reflect.DeepEqual(details, map[string]any{"reason_code": "render_failed"}) {
		t.Fatalf("a refusal naming no slide of the deck = %#v, want render_failed", details)
	}
	f.runtime.set(nil, nil, nil)

	image := f.createDeck("image-deck", "Image", exportDeck(`{"block_id":"shot","kind":"image","height":null,"step":0,"dimmed":false,"sources":[],"text":null,"diagram":null,"image":{"evidence_record_id":"5b0c6f8e-2a41-4d7e-9f3a-0c1d2e3f4a51","file_sha256":"21258b31e40b50267b8d5da89ad7e9f0260cf70a7b0f46c5d68f1e603850dab2","crop":null,"covers":[],"badge":null,"alt":"Console","caption":"","marks":[]}}`))
	unavailable := f.data(f.start("editor", image["composition_id"].(string), "image", 1, ""), http.StatusAccepted)
	if details := f.failure(unavailable["job_id"].(string)); !reflect.DeepEqual(details, map[string]any{
		"reason_code": "image_unavailable", "image_reason": "not_found", "slide_number": float64(3), "slide_id": "slide3", "block_id": "shot",
	}) {
		t.Fatalf("image details = %#v", details)
	}

	// The incident runs at most four exports; a fifth is refused until one
	// ends.
	gate, started := make(chan struct{}), make(chan struct{}, 8)
	f.runtime.set(gate, nil, started)
	held := []string{}
	for n := range 4 {
		held = append(held, f.data(f.start("editor", compositionID, "held-"+strconv.Itoa(n), 1, ""), http.StatusAccepted)["job_id"].(string))
	}
	f.denied(f.start("editor", compositionID, "fifth", 1, ""), http.StatusConflict, "conflict", map[string]any{"code": "composition_export_limit_exceeded"})
	// The worker runs one attempt at a time (REQ-RC-131): the first export
	// holds it and the other three wait queued.
	<-started
	for _, jobID := range held[1:] {
		f.job(jobID, "queued")
	}
	select {
	case <-started:
		t.Fatal("a second export attempt started while the first held the worker")
	case <-time.After(time.Second):
	}

	// A canceled Job stores nothing and leaves no input.
	f.data(f.do("editor", http.MethodPost, f.harness.Server.HTTP.URL+"/api/v1/jobs/"+held[0]+"/cancel", map[string]any{"client_txn_id": "cancel-held"}), http.StatusOK)
	f.job(held[0], "canceled")

	// A requester who is no longer an editor loses the export.
	scenariotest.UpdateMembershipRole(t, f.harness.Server, f.actors["admin"], f.incidentID, f.userIDs["editor"], 1, "viewer")
	close(gate)
	f.runtime.set(nil, nil, nil)
	for _, jobID := range held[1:] {
		if details := f.failure(jobID); !reflect.DeepEqual(details, map[string]any{"reason_code": "access_lost"}) {
			t.Fatalf("access lost details = %#v", details)
		}
	}
	if stored() != 0 || f.frozenInputs() != 0 {
		t.Fatalf("failed exports stored %d exports and kept %d inputs", stored(), f.frozenInputs())
	}
}

// TestCompositionExportStorageBound_Integration is RC-FIX-124 (REQ-RC-130,
// Table 13-A): while the PDFs of an incident's stored exports hold 5 GiB, a
// new export of any of its decks is refused and admits no Job; once an export
// is deleted it starts. The stored exports are rows whose byte_size the
// bound reads; their PDF chunks are left out, since the test database cannot
// hold 5 GiB.
func TestCompositionExportStorageBound_Integration(t *testing.T) {
	f := startExportFixture(t, "deck-export-storage")
	full := f.createDeck("full", "Full", exportDeck())["composition_id"].(string)
	other := f.createDeck("other", "Other", exportDeck())["composition_id"].(string)
	seed := func(compositionID string, count int, byteSize int64) {
		t.Helper()
		if _, err := f.harness.DB.ExecContext(t.Context(), `
INSERT INTO report_composition_exports (
    export_id, incident_id, composition_id, draft_version, pages, document_bytes, document_sha256,
    page_count, byte_size, pdf_sha256, created_at, created_by_user_id
)
SELECT gen_random_uuid(), $1, $2, 1, 'slides', '\x7b7d'::bytea, repeat('a', 64),
       1, $3, repeat('b', 64), now() - make_interval(secs => n), $4
  FROM generate_series(1, $5::int) AS n`, f.incidentID, compositionID, byteSize, f.userIDs["editor"], count); err != nil {
			t.Fatal(err)
		}
	}
	// Twenty exports at the 250 MiB PDF bound and one of 120 MiB hold exactly
	// 5 GiB.
	seed(full, 20, 250<<20)
	seed(other, 1, 120<<20)
	f.denied(f.start("editor", full, "at-bound", 1, ""), http.StatusConflict, "conflict", map[string]any{"code": "composition_export_storage_exceeded"})
	f.denied(f.start("editor", other, "at-bound-other", 1, ""), http.StatusConflict, "conflict", map[string]any{"code": "composition_export_storage_exceeded"})
	if f.frozenInputs() != 0 {
		t.Fatal("a refused export start stored a frozen input")
	}

	otherExports := f.collection + "/" + other + "/exports"
	page := f.data(f.do("viewer", http.MethodGet, otherExports, nil), http.StatusOK)["exports"].([]any)
	if len(page) != 1 {
		t.Fatalf("the other deck lists %d exports, want 1", len(page))
	}
	deleted := page[0].(map[string]any)["export_id"].(string)
	f.data(f.do("editor", http.MethodDelete, otherExports+"/"+deleted, map[string]any{"client_txn_id": "make-room"}), http.StatusOK)
	started := f.data(f.start("editor", full, "below-bound", 1, ""), http.StatusAccepted)
	f.job(started["job_id"].(string), "succeeded")
}
