package revisions_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// TestChangeSetRollbackReversesPastedMentions pastes an auto-resolving host
// reference onto an existing Timeline record and reverses the paste's change
// set. The paste records the Mention's creation, and its reversal is refused
// while a Host names the Mention as its seed (Core 02 Mention history). The
// rollback must then leave the record as it was before the paste: no mention,
// no mention-backed link and no reference in the Timeline view row.
func TestChangeSetRollbackReversesPastedMentions(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "revisions-pasted-mention-rollback", TestRouteMode: appserver.TestRouteModeDisabled})
	login, _ := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	call := func(method, path string, body any) *http.Response {
		return httptestx.DoJSON(t, http.DefaultClient, method, harness.Server.HTTP.URL+path, body,
			httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
	}
	incidentID := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "pasted-mention-incident", "incident_key": "IR-PASTED-MENTION", "title": "Pasted mention rollback",
	})["incident_id"].(string)
	paste := func(view, clientTxnID string, columns []string, line string, target map[string]any) map[string]any {
		t.Helper()
		data := httptestx.RequireSuccessData(t, call(http.MethodPost, "/api/v1/incidents/"+incidentID+"/views/"+view+"/clipboard-paste", map[string]any{
			"view_schema_id": view, "client_txn_id": clientTxnID, "clipboard_text": line, "format": "tsv",
			"start_field_key": columns[0], "columns": columns, "targets": []map[string]any{target},
		}), http.StatusOK)
		if conflicts, _ := data["conflicts"].([]any); len(conflicts) != 0 {
			t.Fatalf("%s paste conflicts: %#v", view, conflicts[0])
		}
		return data
	}
	create := map[string]any{"kind": "create"}
	hostID := paste("cartulary.view.hosts.v1", "pasted-mention-host", []string{"host.hostname", "host.aliases"}, "pmr-host-01\tpmr-alias", create)["rows"].([]any)[0].(map[string]any)["record_id"].(string)
	source := paste("cartulary.view.timeline.v2", "pasted-mention-source", []string{"timeline.activity_synopsis_text"}, "Mention source", create)["rows"].([]any)[0].(map[string]any)
	sourceID := source["record_id"].(string)
	gesture := paste("cartulary.view.timeline.v2", "pasted-mention-gesture", []string{"timeline.tags", "timeline.host_refs"}, "Pasted\tpmr-alias",
		map[string]any{"kind": "record", "record_id": sourceID, "base_row_version": source["row_version"]})
	pasted := gesture["rows"].([]any)[0].(map[string]any)

	mentions := func() int {
		return storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM entity_mentions WHERE source_record_id=$1::uuid`, sourceID)
	}
	links := func() int {
		return storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM record_links WHERE src_record_id=$1::uuid AND deleted_at IS NULL`, sourceID)
	}
	viewHostRefs := func() string {
		t.Helper()
		data := httptestx.RequireSuccessData(t, call(http.MethodPost, "/api/v1/incidents/"+incidentID+"/views/cartulary.view.timeline.v2/query", map[string]any{"limit": 10}), http.StatusOK)
		for _, raw := range data["rows"].([]any) {
			row := raw.(map[string]any)
			if row["record_id"] == sourceID {
				encoded, err := json.Marshal(row["cells"].(map[string]any)["timeline.host_refs"])
				if err != nil {
					t.Fatal(err)
				}
				return string(encoded)
			}
		}
		t.Fatalf("Timeline view has no row for %s", sourceID)
		return ""
	}
	if mentions() != 1 || links() != 1 || !strings.Contains(viewHostRefs(), `"pmr-alias"`) {
		t.Fatalf("paste did not add one resolved host reference: mentions=%d links=%d host_refs=%s", mentions(), links(), viewHostRefs())
	}

	// mutationList lists a change set's mutations in sequence order, or by
	// target kind when byKind is set.
	mutationList := func(changeSetID any, byKind bool) string {
		t.Helper()
		var got string
		if err := harness.DB.QueryRow(`SELECT string_agg(target_kind || ' ' || operation_kind || ' ' || CASE WHEN after_value IS NULL OR after_value = 'null'::jsonb THEN 'null' ELSE 'value' END, ', ' ORDER BY CASE WHEN $2 THEN target_kind END, sequence_no) FROM change_set_mutations WHERE change_set_id=$1::uuid`, changeSetID, byKind).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got, want := mutationList(gesture["change_set_id"], false), "timeline_record patch value, entity_mention create value, record_link create value, record_tag create value"; got != want {
		t.Fatalf("paste change set mutations = %q, want %q", got, want)
	}

	rollback := func(clientTxnID string) *http.Response {
		resp := call(http.MethodPost, "/api/v1/records/"+sourceID+"/rollback", map[string]any{
			"base_row_version": pasted["row_version"], "client_txn_id": clientTxnID,
			"target": map[string]any{"kind": "change_set", "change_set_id": gesture["change_set_id"]},
		})
		requireRollbackWithinReversed(t, harness.DB, resp)
		return resp
	}
	setSeed := func(seed string) {
		t.Helper()
		if _, err := harness.DB.Exec(`UPDATE hosts SET seed_entity_mention_id = (SELECT entity_mention_id FROM entity_mentions WHERE source_record_id=$1::uuid AND $3) WHERE record_id=$2::uuid`, sourceID, hostID, seed == "pasted"); err != nil {
			t.Fatal(err)
		}
	}
	setSeed("pasted")
	requireRollbackReasonCode(t, rollback("pasted-mention-rollback-seeded"), "dependent_later_changes")
	if mentions() != 1 || links() != 1 {
		t.Fatalf("refused rollback changed state: mentions=%d links=%d", mentions(), links())
	}
	setSeed("none")
	reversed := httptestx.RequireSuccessData(t, rollback("pasted-mention-rollback"), http.StatusOK)
	if got, want := mutationList(reversed["rollback_change_set_id"], true), "entity_mention rollback null, record_link rollback value, record_tag rollback value, timeline_record rollback value"; got != want {
		t.Errorf("rollback change set mutations = %q, want %q", got, want)
	}
	if got := mentions(); got != 0 {
		t.Errorf("rollback left %d pasted mentions", got)
	}
	if got := links(); got != 0 {
		t.Errorf("rollback left %d mention-backed links", got)
	}
	if refs := viewHostRefs(); strings.Contains(refs, `"pmr-alias"`) {
		t.Errorf("Timeline view still shows the pasted reference after rollback: %s", refs)
	}
}
