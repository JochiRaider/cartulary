package reportcomposition_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/server"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/renderprocess"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// stageCall is one deck stage request the export Job sent the renderer, and
// the PDF the renderer answered with.
type stageCall struct {
	Members        map[string]json.RawMessage `json:"-"`
	Document       string                     `json:"document"`
	DocumentSHA256 string                     `json:"document_sha256"`
	ExpectedPages  int                        `json:"expected_pages"`
	Images         []struct {
		BlockID string `json:"block_id"`
		Bytes   []byte `json:"bytes"`
		SHA256  string `json:"sha256"`
	} `json:"images"`
	PDF []byte `json:"-"`
}

// stageRecorder is the fixture renderer of exportRuntime that also keeps
// every deck stage request in the order the renderer received it.
// Reporting's stages pass through unrecorded.
type stageRecorder struct {
	*exportRuntime
	mu    sync.Mutex
	calls []*stageCall
}

func (r *stageRecorder) Run(ctx context.Context, input []byte, outputs []renderprocess.Output) (renderprocess.Result, error) {
	call := &stageCall{}
	if err := json.Unmarshal(input, &call.Members); err != nil || string(call.Members["operation"]) != `"deck_pdf"` {
		return r.exportRuntime.Run(ctx, input, outputs)
	}
	if err := json.Unmarshal(input, call); err != nil {
		return renderprocess.Result{}, err
	}
	r.mu.Lock()
	r.calls = append(r.calls, call)
	r.mu.Unlock()
	result, err := r.exportRuntime.Run(ctx, input, outputs)
	r.mu.Lock()
	call.PDF = result.Files["deck.pdf"]
	r.mu.Unlock()
	return result, err
}

// deckCalls copies the deck stage requests received so far.
func (r *stageRecorder) deckCalls() []stageCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	calls := make([]stageCall, len(r.calls))
	for i, call := range r.calls {
		calls[i] = *call
	}
	return calls
}

// startRecordedExportFixture is startExportFixture with a stage recorder as
// the renderer. With attemptSlots above zero the server runs at most that
// many Job attempts at once and scans for queued Jobs every 100 ms (Core 01
// lets harness composition shorten the Jobs policy), so a test can keep
// admitted exports queued behind a held one.
func startRecordedExportFixture(t *testing.T, prefix string, attemptSlots int) (*exportFixture, *stageRecorder) {
	t.Helper()
	recorder := &stageRecorder{exportRuntime: &exportRuntime{}}
	app := appsupport.StartRuntime(t)
	harness := app.StartServer(t, appsupport.ServerOptions{
		Prefix: prefix, TestRouteMode: appserver.TestRouteModeDisabled,
		ConfigureRuntime: func(options *server.Options) {
			options.ReportingRuntime = recorder
			if attemptSlots > 0 {
				policy := jobs.ProductionRuntimePolicy()
				policy.HandlerConcurrency = attemptSlots
				policy.RecoveryScan = 100 * time.Millisecond
				options.JobPolicy = &policy
			}
		},
	})
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
		"client_txn_id": prefix + "-incident", "incident_key": "IR-" + strings.ToUpper(prefix), "title": "Deck exports",
	})
	f := &exportFixture{t: t, app: app, harness: harness, runtime: recorder.exportRuntime, incidentID: incident["incident_id"].(string),
		actors: map[string]authcookietest.AuthCookies{"admin": admin}, userIDs: map[string]string{}}
	f.collection = harness.Server.HTTP.URL + "/api/v1/incidents/" + f.incidentID + "/report-compositions"
	for _, role := range []string{"editor", "reviewer", "viewer"} {
		f.addUser(prefix, role, role)
	}
	f.addUser(prefix, "outsider", "")
	return f, recorder
}

// addUser seeds and logs in a user called name and, when role is not empty,
// makes them a member of the fixture's incident with that role.
func (f *exportFixture) addUser(prefix, name, role string) {
	f.t.Helper()
	email := prefix + "-" + name + "@example.test"
	f.userIDs[name] = flowtest.SeedLocalUserFlags(f.t, f.harness.DB, email, name, "DeckExports1!", false, false, true)
	f.actors[name] = flowtest.LoginLocalUser(f.t, http.DefaultClient, f.harness.Server.HTTP.URL, email, "DeckExports1!", nil)
	if role != "" {
		scenariotest.CreateMembership(f.t, f.harness.Server, f.actors["admin"], f.incidentID, map[string]any{
			"client_txn_id": prefix + "-membership-" + name, "user_id": f.userIDs[name], "role": role,
		})
	}
}

// extraText is a text block for exportDeck's third slide, which makes a deck
// whose document differs from the plain exportDeck.
func extraText(blockID string) string {
	return fmt.Sprintf(`{"block_id":%q,"kind":"text","height":null,"step":0,"dimmed":false,"sources":[],"diagram":null,"image":null,"text":{"content":[{"kind":"paragraph","lines":[[{"kind":"plain","text":%q}]]}],"size":"normal"}}`, blockID, "Only in "+blockID)
}

// startedJob starts an export of the deck's first draft as role and returns
// the admitted Job.
func (f *exportFixture) startedJob(role string, deck map[string]any, txn string) string {
	f.t.Helper()
	return f.data(f.start(role, deck["composition_id"].(string), txn, 1, ""), http.StatusAccepted)["job_id"].(string)
}

// jobStatus reads a Job's status as the incident's admin.
func (f *exportFixture) jobStatus(jobID string) string {
	f.t.Helper()
	return f.data(f.do("admin", http.MethodGet, f.harness.Server.HTTP.URL+"/api/v1/jobs/"+jobID, nil), http.StatusOK)["status"].(string)
}

// settled waits, as the incident's admin, until the Job ends with status. A
// requester removed from the incident cannot read their own Job, so the
// admin reads it. The wait is a hang guard bounded by the test's deadline.
func (f *exportFixture) settled(jobID, status string) map[string]any {
	f.t.Helper()
	return httptestx.PollJob(f.t, f.harness.Server.HTTP.URL, jobID, httptestx.PollOptions{
		Request: []func(*http.Request){httptestx.WithCookies(f.actors["admin"].Session)},
	}, status)
}

// failedWith waits for the Job to fail with composition_export_failed and
// returns the error's details.
func (f *exportFixture) failedWith(jobID string) map[string]any {
	f.t.Helper()
	summary := f.settled(jobID, "failed")["error_summary"].(map[string]any)
	if summary["code"] != "composition_export_failed" {
		f.t.Fatalf("error summary = %#v", summary)
	}
	return summary["details"].(map[string]any)
}

// exportedID waits for the Job to succeed and returns the export it stored.
func (f *exportFixture) exportedID(jobID string) string {
	f.t.Helper()
	return f.settled(jobID, "succeeded")["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)["id"].(string)
}

// exportsOf counts the stored exports of a deck.
func (f *exportFixture) exportsOf(deck map[string]any) int {
	f.t.Helper()
	var count int
	if err := f.harness.DB.QueryRowContext(f.t.Context(), `SELECT count(*) FROM report_composition_exports WHERE composition_id = $1`, deck["composition_id"]).Scan(&count); err != nil {
		f.t.Fatal(err)
	}
	return count
}

// inputsOf counts the frozen inputs a Job still has.
func (f *exportFixture) inputsOf(jobID string) int {
	f.t.Helper()
	var count int
	if err := f.harness.DB.QueryRowContext(f.t.Context(), `SELECT count(*) FROM report_composition_export_jobs WHERE job_id = $1`, jobID).Scan(&count); err != nil {
		f.t.Fatal(err)
	}
	return count
}

// holdAttemptSlot starts an export of deck as role and returns once the
// renderer holds it. On a fixture with one attempt slot, every export
// admitted afterwards stays queued, its frozen input unread, until release
// is called. Later renders are not held.
func (f *exportFixture) holdAttemptSlot(role string, deck map[string]any, txn string) (jobID string, release func()) {
	f.t.Helper()
	gate, started := make(chan struct{}), make(chan struct{}, 4)
	f.runtime.set(gate, nil, started)
	jobID = f.startedJob(role, deck, txn)
	select {
	case <-started:
	case <-time.After(30 * time.Second):
		f.t.Fatal("the held export never reached the renderer")
	}
	// The held render has its gate; no later render waits.
	f.runtime.set(nil, nil, nil)
	return jobID, func() { close(gate) }
}

// TestCompositionExportAccessBeforeRead_Integration proves REQ-RC-131's
// first check (before the Job reads the frozen document), Core 04
// REQ-04-046h and AC-690, and RC-FIX-115's first case: a requester removed
// from the incident, and one demoted to viewer, after their export is
// admitted and before its Job reads the deck each end with access_lost, keep
// no frozen input and store no export, and the renderer never receives their
// document; an export by a requester whose access is unchanged, admitted
// alongside them, finishes. The server runs one Job attempt at a time, so
// the three exports stay queued behind a held one while the memberships
// change. Without the first check each would render before the store-time
// check refused it, and the renderer would receive its document.
func TestCompositionExportAccessBeforeRead_Integration(t *testing.T) {
	const prefix = "deck-access-before-read"
	f, recorder := startRecordedExportFixture(t, prefix, 1)
	f.addUser(prefix, "leaver", "editor")
	f.addUser(prefix, "demoted", "editor")
	steady := f.createDeck("steady", "Steady", exportDeck())
	leaving := f.createDeck("leaving", "Leaving", exportDeck(extraText("leaving")))
	demoting := f.createDeck("demoting", "Demoting", exportDeck(extraText("demoting")))

	blocker, release := f.holdAttemptSlot("editor", steady, "blocker")
	leaverJob := f.startedJob("leaver", leaving, "leaver-export")
	demotedJob := f.startedJob("demoted", demoting, "demoted-export")
	steadyJob := f.startedJob("editor", steady, "steady-export")
	scenariotest.DeleteMembershipVersion(t, f.harness.Server, f.actors["admin"], f.incidentID, f.userIDs["leaver"], 1)
	scenariotest.UpdateMembershipRole(t, f.harness.Server, f.actors["admin"], f.incidentID, f.userIDs["demoted"], 1, "viewer")
	// The memberships changed while no queued Job had started.
	for _, jobID := range []string{leaverJob, demotedJob, steadyJob} {
		if status := f.jobStatus(jobID); status != "queued" {
			t.Fatalf("Job %s is %s before the held export ends, want queued", jobID, status)
		}
	}
	release()

	f.exportedID(blocker)
	for _, jobID := range []string{leaverJob, demotedJob} {
		if details := f.failedWith(jobID); !reflect.DeepEqual(details, map[string]any{"reason_code": "access_lost"}) {
			t.Fatalf("Job %s details = %#v, want access_lost", jobID, details)
		}
		if inputs := f.inputsOf(jobID); inputs != 0 {
			t.Fatalf("Job %s kept %d frozen inputs", jobID, inputs)
		}
	}
	f.exportedID(steadyJob)
	for _, deck := range []map[string]any{leaving, demoting} {
		listed := f.data(f.do("admin", http.MethodGet, f.collection+"/"+deck["composition_id"].(string)+"/exports", nil), http.StatusOK)["exports"].([]any)
		if stored := f.exportsOf(deck); stored != 0 || len(listed) != 0 {
			t.Fatalf("deck %v stored %d exports and lists %d", deck["composition_id"], stored, len(listed))
		}
	}
	if stored := f.exportsOf(steady); stored != 2 {
		t.Fatalf("the steady requester's deck stored %d exports, want 2", stored)
	}
	calls := recorder.deckCalls()
	if len(calls) != 2 {
		t.Fatalf("the renderer received %d deck stage requests, want 2", len(calls))
	}
	for _, call := range calls {
		if call.DocumentSHA256 != steady["document_sha256"] {
			t.Fatalf("the renderer received document %s; only the steady deck %s may reach it", call.DocumentSHA256, steady["document_sha256"])
		}
	}
}
