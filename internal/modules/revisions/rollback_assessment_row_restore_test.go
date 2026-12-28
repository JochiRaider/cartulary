package revisions_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// exerciseAssessmentWholeRowRestore shows that an Assessment has no whole-row
// restore (Core 02 REQ-02-265). An assessment cannot be edited after it is
// created, so a retained revision differs from the row only where a merge
// moved the subject. Restoring one would undo a single assessment's part of
// that merge, which the history_entry scope already refuses.
func exerciseAssessmentWholeRowRestore(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies) {
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-assessment-row-restore-incident",
		"incident_key":  "IR-P7-U705-ASSESSMENT",
		"title":         "Assessment whole-row restore",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	createRow := func(viewSchemaID string, body map[string]any) uuid.UUID {
		t.Helper()
		row := WorkbookCreate(t, harness, login, incidentID, viewSchemaID, body)["row"].(map[string]any)
		return mustUUID(t, row["record_id"].(string))
	}
	// The rows are created through the routes, so each has a first revision.
	survivor := createRow("cartulary.view.hosts.v1", map[string]any{"client_txn_id": "txn-assessment-row-restore-survivor", "host.display_name": "Row Restore Survivor", "host.hostname": "row-restore-survivor"})
	loser := createRow("cartulary.view.hosts.v1", map[string]any{"client_txn_id": "txn-assessment-row-restore-loser", "host.display_name": "Row Restore Loser", "host.hostname": "row-restore-loser"})
	assessment := createRow("cartulary.view.assessments.v1", map[string]any{
		"client_txn_id":               "txn-assessment-row-restore-assessment",
		"assessment.subject_ref":      loser.String(),
		"assessment.subject_type":     "host",
		"assessment.assessment_state": "suspected",
		"assessment.rationale":        "Whole-row restore fixture",
	})
	version := func(recordID uuid.UUID) int {
		t.Helper()
		return countRows(t, harness.DB, `SELECT row_version FROM records WHERE record_id = $1`, recordID)
	}
	stored := func() string {
		t.Helper()
		return stringScalar(t, harness.DB, `
SELECT to_jsonb(a)::text || ' row_version=' || r.row_version::text
  FROM assessments a
  JOIN records r ON r.record_id = a.record_id
 WHERE a.record_id = $1`, assessment)
	}
	offersWholeRowRestore := func(item map[string]any) bool {
		actions, _ := item["available_rollback_actions"].([]any)
		return item["revision_no"] != nil || slices.Contains(actions, any("row_restore"))
	}
	requireNoWholeRowRestore := func(when string) []any {
		t.Helper()
		items := historyItems(getHistory(t, harness.Server.HTTP.URL, login, assessment, ""))
		if len(items) == 0 {
			t.Fatalf("assessment history %s is empty", when)
		}
		for _, raw := range items {
			if item := raw.(map[string]any); offersWholeRowRestore(item) {
				t.Errorf("assessment history %s offers whole-row restore: operation=%v revision_no=%v actions=%v", when, item["operation"], item["revision_no"], item["available_rollback_actions"])
			}
		}
		return items
	}

	requireNoWholeRowRestore("after creation")

	mergeData := httptestx.RequireSuccessEnvelope(t, mergeRecords(t, harness, login, survivor, map[string]any{
		"loser_record_id":           loser.String(),
		"survivor_base_row_version": version(survivor),
		"loser_base_row_version":    version(loser),
		"client_txn_id":             "txn-assessment-row-restore-merge",
	}), http.StatusOK)["data"].(map[string]any)
	mergeChangeSetID := mergeData["change_set_id"].(string)
	if got := stringScalar(t, harness.DB, `SELECT subject_record_id::text FROM assessments WHERE record_id = $1`, assessment); got != survivor.String() {
		t.Fatalf("merge left the assessment on %s, want the survivor %s", got, survivor)
	}
	// The merge's repoint reverses with the whole change set and in no other scope.
	merged := false
	for _, raw := range requireNoWholeRowRestore("after the merge") {
		if item := raw.(map[string]any); item["change_set_id"] == mergeChangeSetID {
			requireHistoryActions(t, item, "change_set")
			merged = true
		}
	}
	if !merged {
		t.Fatal("assessment history does not list the merge")
	}

	// Revision 1 names the losing host. The route refuses it and changes nothing.
	before := stored()
	requireRollbackReasonCode(t, rollbackRecord(t, harness, login, assessment, map[string]any{
		"base_row_version": version(assessment),
		"client_txn_id":    "txn-assessment-row-restore-refused",
		"target":           map[string]any{"kind": "row_restore", "restore_to_revision_no": 1},
	}), "target_not_reversible")
	if got := stored(); got != before {
		t.Fatalf("a refused whole-row restore changed the assessment:\n got %s\nwant %s", got, before)
	}
	if got := countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE incident_id = $1 AND client_txn_id = 'txn-assessment-row-restore-refused'`, incidentID); got != 0 {
		t.Fatalf("a refused whole-row restore appended %d change sets", got)
	}
	// A selector that names no retained revision is a missing target, as for every record type.
	httptestx.RequireErrorEnvelope(t, rollbackRecord(t, harness, login, assessment, map[string]any{
		"base_row_version": version(assessment),
		"client_txn_id":    "txn-assessment-row-restore-missing",
		"target":           map[string]any{"kind": "row_restore", "restore_to_revision_no": 99},
	}), http.StatusNotFound, "rollback_target_not_found")

	// A record type whose owner makes no such declaration keeps the action.
	if !slices.ContainsFunc(historyItems(getHistory(t, harness.Server.HTTP.URL, login, survivor, "")), func(raw any) bool {
		item := raw.(map[string]any)
		actions, _ := item["available_rollback_actions"].([]any)
		return item["revision_no"] != nil && slices.Contains(actions, any("row_restore"))
	}) {
		t.Fatal("host history offers no whole-row restore")
	}

	// The merge still reverses as a whole. The revision that its rollback
	// leaves on the assessment offers no whole-row restore either.
	httptestx.RequireSuccessEnvelope(t, rollbackRecord(t, harness, login, survivor, map[string]any{
		"base_row_version": version(survivor),
		"client_txn_id":    "txn-assessment-row-restore-rollback-merge",
		"target":           map[string]any{"kind": "change_set", "change_set_id": mergeChangeSetID},
	}), http.StatusOK)
	if got := stringScalar(t, harness.DB, `SELECT subject_record_id::text FROM assessments WHERE record_id = $1`, assessment); got != loser.String() {
		t.Fatalf("merge rollback left the assessment on %s, want the loser %s", got, loser)
	}
	// The merge advanced the assessment to row version 2 and its rollback to 3.
	if got := version(assessment); got != 3 {
		t.Fatalf("merge rollback left the assessment at row version %d, want 3", got)
	}
	requireNoWholeRowRestore("after the merge's rollback")
}
