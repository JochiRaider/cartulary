package revisions_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbookscenariotest"
)

// exerciseDeletedRevisionRowRestore shows that whole-row restore and deletion
// are independent (Core 01 REQ-01-098). The record envelope holds a record's
// soft-delete state, and a whole-row restore writes row-backed fields only.
// The revision a delete appends retains an envelope that is deleted, and it is
// a restore target like any other once the record is live again: restoring it
// writes the values the record held at deletion and leaves the record live.
func exerciseDeletedRevisionRowRestore(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies) {
	const view = "cartulary.view.hosts.v1"
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-deleted-revision-restore-incident",
		"incident_key":  "IR-P7-U705-DELETED-REVISION",
		"title":         "Whole-row restore of a revision retained while deleted",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	// The host is created through the route, so it has a first revision.
	row := WorkbookCreate(t, harness, login, incidentID, view, map[string]any{
		"client_txn_id":     "txn-deleted-revision-restore-create",
		"host.display_name": "Deleted Revision Created",
	})["row"].(map[string]any)
	host := mustUUID(t, row["record_id"].(string))

	version := func() int {
		t.Helper()
		return countRows(t, harness.DB, `SELECT row_version FROM records WHERE record_id = $1`, host)
	}
	live := func() bool {
		t.Helper()
		return countRows(t, harness.DB, `SELECT COUNT(*) FROM records WHERE record_id = $1 AND deleted_at IS NULL AND deleted_by_user_id IS NULL`, host) == 1
	}
	served := func() bool {
		t.Helper()
		return slices.ContainsFunc(workbookscenariotest.QueryViewRows(t, harness.Server.HTTP.URL, incidentID.String(), view, login), func(row map[string]any) bool {
			return row["record_id"] == host.String()
		})
	}
	// retainedDeletion is the deletion time that the revision's retained
	// envelope holds, or "live" when it holds none.
	retainedDeletion := func(revisionNo int) string {
		t.Helper()
		return stringScalar(t, harness.DB, `
SELECT coalesce(after_json #>> '{record,deleted_at}', 'live')
  FROM record_revisions
 WHERE record_id = $1 AND row_version = $2`, host, revisionNo)
	}
	rename := func(step, name string) {
		t.Helper()
		WorkbookPatch(t, harness, login, host, map[string]any{
			"view_schema_id":   view,
			"base_row_version": version(),
			"client_txn_id":    "txn-deleted-revision-restore-" + step,
			"changes":          []map[string]any{{"field_key": "host.display_name", "value": name}},
		})
	}
	rowRestore := func(step string, revisionNo int) *http.Response {
		t.Helper()
		return rollbackRecord(t, harness, login, host, map[string]any{
			"base_row_version": version(),
			"client_txn_id":    "txn-deleted-revision-restore-" + step,
			"target":           map[string]any{"kind": "row_restore", "restore_to_revision_no": revisionNo},
		})
	}
	items := func() []map[string]any {
		t.Helper()
		raw := historyItems(getHistory(t, harness.Server.HTTP.URL, login, host, ""))
		out := make([]map[string]any, 0, len(raw))
		for _, item := range raw {
			out = append(out, item.(map[string]any))
		}
		return out
	}
	offersRowRestore := func(item map[string]any) bool {
		actions, _ := item["available_rollback_actions"].([]any)
		return item["revision_no"] != nil && slices.Contains(actions, any("row_restore"))
	}

	rename("rename", "Deleted Revision At Deletion")
	httptestx.RequireSuccessEnvelope(t, deleteRecord(t, harness, login, host, map[string]any{"base_row_version": version(), "client_txn_id": "txn-deleted-revision-restore-delete"}), http.StatusOK)
	const deleteRevision = 3
	if got := version(); got != deleteRevision || live() {
		t.Fatalf("after the delete: row version %d, live %v", got, live())
	}
	if retainedDeletion(deleteRevision) == "live" {
		t.Fatalf("the delete's revision retains a live envelope")
	}

	// While the record is deleted, history offers no restore and the route
	// sends the caller to the restore route.
	for _, item := range items() {
		if actions, _ := item["available_rollback_actions"].([]any); item["revision_no"] != nil || len(actions) != 0 {
			t.Errorf("history of the deleted record offers an action: operation=%v revision_no=%v actions=%v", item["operation"], item["revision_no"], actions)
		}
	}
	httptestx.RequireErrorEnvelope(t, rowRestore("while-deleted", deleteRevision), http.StatusConflict, "record_deleted_use_restore")
	if got := version(); got != deleteRevision || live() {
		t.Fatalf("the refused restore changed the record: row version %d, live %v", got, live())
	}

	httptestx.RequireSuccessEnvelope(t, restoreRecord(t, harness, login, host, map[string]any{"base_row_version": version(), "client_txn_id": "txn-deleted-revision-restore-restore"}), http.StatusOK)
	rename("rename-again", "Deleted Revision After Restore")
	if got := version(); got != deleteRevision+2 || !live() {
		t.Fatalf("after the restore and the second rename: row version %d, live %v", got, live())
	}

	// Once the record is live, every numbered revision is a restore target,
	// the delete's among them.
	var deleteItem map[string]any
	for _, item := range items() {
		if !offersRowRestore(item) {
			t.Errorf("history of the live record withholds whole-row restore: operation=%v revision_no=%v actions=%v", item["operation"], item["revision_no"], item["available_rollback_actions"])
		}
		if item["operation"] == "soft_delete" {
			deleteItem = item
		}
	}
	if deleteItem == nil || deleteItem["revision_no"] != float64(deleteRevision) {
		t.Fatalf("the delete's history item does not name revision %d: %#v", deleteRevision, deleteItem)
	}

	restored := httptestx.RequireSuccessEnvelope(t, rowRestore("row-restore", deleteRevision), http.StatusOK)["data"].(map[string]any)
	if got := hostDisplayName(t, harness.DB, host); got != "Deleted Revision At Deletion" {
		t.Fatalf("the restore did not write the values held at deletion: display name %q", got)
	}
	if !live() || !served() {
		t.Fatalf("the restore did not leave the record live: live %v, served %v", live(), served())
	}
	if got := version(); got != deleteRevision+3 || restored["row_version"] != float64(deleteRevision+3) {
		t.Fatalf("the restore did not advance the row version once: stored %d, answered %v", got, restored["row_version"])
	}
	if got := retainedDeletion(deleteRevision + 3); got != "live" {
		t.Fatalf("the restore's revision retains a deleted envelope: %s", got)
	}
	changeSetID := restored["rollback_change_set_id"].(string)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_set_mutations WHERE change_set_id::text = $1`, changeSetID) != 1 ||
		countRows(t, harness.DB, `SELECT COUNT(*) FROM change_set_mutations WHERE change_set_id::text = $1 AND target_id = $2 AND operation_kind = 'row_restore'`, changeSetID, host.String()) != 1 {
		t.Fatalf("the restore did not append exactly one row_restore mutation")
	}
	requireAffectedRecords(t, restored, host)
}
