package entities_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	workbookscenariotest "github.com/JochiRaider/cartulary/internal/testutil/workbookscenariotest"
)

const mergeDependentNotesView = "cartulary.view.notes.v1"

// exerciseMergeDependentPublication merges two hosts that one note cites. The
// repoint leaves the note one live link where it had two, so the count the
// Notes view serves for it changes. A merge refreshes and publishes every
// direct dependent whose served row it changes, of whatever record type
// (Core 01 REQ-01-194, REQ-01-351), and the refresh alone leaves the
// dependent's row version and history as they were.
func exerciseMergeDependentPublication(t *testing.T) {
	h := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "merge-dependent-publication", TestRouteMode: appserver.TestRouteModeDisabled})
	login, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, h.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, h.Server, login, map[string]any{"client_txn_id": "merge-dependent-publication", "incident_key": "IR-MERGE-DEPENDENT", "title": "Merge dependent publication"})["incident_id"].(string)
	requests := 0
	send := func(wantStatus int, method, path string, body map[string]any) map[string]any {
		t.Helper()
		requests++
		body["client_txn_id"] = fmt.Sprintf("merge-dependent-publication-%d", requests)
		return httptestx.RequireSuccessData(t, httptestx.DoJSON(t, http.DefaultClient, method, h.Server.HTTP.URL+path, body,
			httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value)), wantStatus)
	}
	createHost := func(name string) uuid.UUID {
		t.Helper()
		row := send(http.StatusCreated, http.MethodPost, "/api/v1/incidents/"+incident+"/views/cartulary.view.hosts.v1/rows", map[string]any{"host.display_name": name, "host.hostname": name})["row"].(map[string]any)
		return uuid.MustParse(row["record_id"].(string))
	}
	version := func(record uuid.UUID) int64 {
		t.Helper()
		var value int64
		if err := h.DB.QueryRow(`SELECT row_version FROM records WHERE record_id = $1`, record).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	servedCount := func(note uuid.UUID) (any, any) {
		t.Helper()
		row := workbookscenariotest.FindRow(t, workbookscenariotest.QueryViewRows(t, h.Server.HTTP.URL, incident, mergeDependentNotesView, login), note.String())
		return row["cells"].(map[string]any)["note.linked_record_count"].(map[string]any)["value"], row["row_version"]
	}

	survivor, loser := createHost("dependent-survivor"), createHost("dependent-loser")
	send(http.StatusCreated, http.MethodPost, "/api/v1/records/"+loser.String()+"/linked-notes", map[string]any{"note.title": "Cited by both hosts", "note.body": "Dependent publication fixture"})
	// The note is the other end of the loser's one link.
	var note uuid.UUID
	if err := h.DB.QueryRow(`
SELECT CASE WHEN src_record_id = $1 THEN dst_record_id ELSE src_record_id END
  FROM record_links
 WHERE deleted_at IS NULL
   AND $1 IN (src_record_id, dst_record_id)`, loser).Scan(&note); err != nil {
		t.Fatalf("find the linked note: %v", err)
	}
	send(http.StatusOK, http.MethodPost, "/api/v1/records/"+note.String()+"/note-associations", map[string]any{
		"kind": "source", "base_row_version": version(note),
		"actions": []map[string]any{{"op": "add", "counterpart_record_id": survivor.String()}},
	})
	noteVersion := version(note)
	if count, rowVersion := servedCount(note); count != float64(2) || rowVersion != float64(noteVersion) {
		t.Fatalf("before the merge the note serves linked_record_count=%v at row version %v, want 2 at %d", count, rowVersion, noteVersion)
	}
	noteRevisions := 0
	if err := h.DB.QueryRow(`SELECT count(*) FROM record_revisions WHERE record_id = $1`, note).Scan(&noteRevisions); err != nil {
		t.Fatal(err)
	}

	survivorVersion, loserVersion := version(survivor), version(loser)
	merged := send(http.StatusOK, http.MethodPost, "/api/v1/records/"+survivor.String()+"/merge", map[string]any{
		"loser_record_id": loser.String(), "survivor_base_row_version": survivorVersion, "loser_base_row_version": loserVersion,
	})

	// The survivor, the loser and the note publish once each for the merge, in
	// that order, and nothing else does.
	changeSetID := merged["change_set_id"].(string)
	want := []string{survivor.String(), loser.String(), note.String()}
	if got := collaborationsupport.OrderedRecordChangeIntentRecordIDs(t, h.DB, changeSetID); !slices.Equal(got, want) {
		t.Fatalf("the merge published for %v, want the survivor, the loser and the note: %v", got, want)
	}
	for record, rowVersion := range map[uuid.UUID]int64{survivor: survivorVersion + 1, loser: loserVersion + 1, note: noteVersion} {
		collaborationsupport.RequireIntentCount(t, h.DB, collaborationsupport.IntentSelector{
			EventFamily: "record_changed", SourceChangeSetID: changeSetID, SourceRecordID: record.String(), SourceRowVersion: &rowVersion,
		}, 1)
	}
	// The note's event is an invalidate of its view at its own row version, and
	// it names the count.
	var noteEvent struct {
		ChangedFieldKeys []string `json:"changed_field_keys"`
		AffectedViews    []struct {
			ViewSchemaID string `json:"view_schema_id"`
			ChangeKind   string `json:"change_kind"`
		} `json:"affected_views"`
	}
	intent := collaborationsupport.LoadLatestIntent(t, h.DB, collaborationsupport.IntentSelector{
		EventFamily: "record_changed", SourceChangeSetID: changeSetID, SourceRecordID: note.String(),
	})
	if err := json.Unmarshal(intent.CanonicalPayload, &noteEvent); err != nil {
		t.Fatalf("decode the note's record_changed: %v", err)
	}
	if !slices.Equal(noteEvent.ChangedFieldKeys, []string{"note.linked_record_count"}) || len(noteEvent.AffectedViews) != 1 ||
		noteEvent.AffectedViews[0].ViewSchemaID != mergeDependentNotesView || noteEvent.AffectedViews[0].ChangeKind != "invalidate" {
		t.Fatalf("the note's record_changed = %+v, want one invalidate of %s that names note.linked_record_count", noteEvent, mergeDependentNotesView)
	}
	if count, rowVersion := servedCount(note); count != float64(1) || rowVersion != float64(noteVersion) {
		t.Fatalf("after the merge the note serves linked_record_count=%v at row version %v, want 1 at %d", count, rowVersion, noteVersion)
	}
	// The refresh is not a source change of the note.
	var revisions int
	if err := h.DB.QueryRow(`SELECT count(*) FROM record_revisions WHERE record_id = $1`, note).Scan(&revisions); err != nil {
		t.Fatal(err)
	}
	if got := version(note); got != noteVersion || revisions != noteRevisions {
		t.Fatalf("the merge left the note at row version %d with %d revisions, want %d and %d", got, revisions, noteVersion, noteRevisions)
	}
}
