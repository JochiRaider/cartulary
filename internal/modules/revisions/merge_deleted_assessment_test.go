package revisions_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// exerciseMergeOfSoftDeletedAssessments shows that a merge carries every
// assessment of the losing entity, whether or not it is soft-deleted (Core 02
// REQ-02-066). A soft-deleted assessment left on the loser would become an
// active assessment of a merged entity the moment it is restored.
//
// The server clock is fixed and moved one minute at each step, starting after
// the instant the caller passes, so that each stored time is known.
func exerciseMergeOfSoftDeletedAssessments(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies, after time.Time) {
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-merge-deleted-assessment-incident",
		"incident_key":  "IR-P7-I705-TOMBSTONE",
		"title":         "Merge of a soft-deleted assessment",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	step := 0
	advanceClock := func() time.Time {
		step++
		now := after.Add(time.Duration(step) * time.Minute)
		appserver.SetClockFixed(t, harness.Server, now)
		return now
	}
	createRow := func(viewSchemaID string, body map[string]any) uuid.UUID {
		t.Helper()
		row := WorkbookCreate(t, harness, login, incidentID, viewSchemaID, body)["row"].(map[string]any)
		return mustUUID(t, row["record_id"].(string))
	}
	createHost := func(name string) uuid.UUID {
		t.Helper()
		return createRow("cartulary.view.hosts.v1", map[string]any{"client_txn_id": "txn-merge-deleted-assessment-" + name, "host.display_name": name, "host.hostname": name})
	}
	createAssessment := func(name string, subject uuid.UUID) uuid.UUID {
		t.Helper()
		return createRow("cartulary.view.assessments.v1", map[string]any{
			"client_txn_id":               "txn-merge-deleted-assessment-" + name,
			"assessment.subject_ref":      subject.String(),
			"assessment.subject_type":     "host",
			"assessment.assessment_state": "suspected",
			"assessment.rationale":        "Merge fixture " + name,
		})
	}
	version := func(recordID uuid.UUID) int {
		t.Helper()
		return countRows(t, harness.DB, `SELECT row_version FROM records WHERE record_id = $1`, recordID)
	}
	deleteAssessment := func(name string, recordID uuid.UUID) {
		t.Helper()
		httptestx.RequireSuccessEnvelope(t, deleteRecord(t, harness, login, recordID, map[string]any{
			"base_row_version": version(recordID),
			"client_txn_id":    "txn-merge-deleted-assessment-delete-" + name,
		}), http.StatusOK)
	}
	restoreAssessment := func(name string, recordID uuid.UUID) {
		t.Helper()
		httptestx.RequireSuccessEnvelope(t, restoreRecord(t, harness, login, recordID, map[string]any{
			"base_row_version": version(recordID),
			"client_txn_id":    "txn-merge-deleted-assessment-restore-" + name,
		}), http.StatusOK)
	}
	merge := func(name string, survivor, loser uuid.UUID) map[string]any {
		t.Helper()
		return httptestx.RequireSuccessEnvelope(t, mergeRecords(t, harness, login, survivor, map[string]any{
			"loser_record_id":           loser.String(),
			"survivor_base_row_version": version(survivor),
			"loser_base_row_version":    version(loser),
			"client_txn_id":             "txn-merge-deleted-assessment-merge-" + name,
		}), http.StatusOK)["data"].(map[string]any)
	}
	rollbackMerge := func(name string, survivor uuid.UUID, mergeChangeSetID string) *http.Response {
		t.Helper()
		return rollbackRecord(t, harness, login, survivor, map[string]any{
			"base_row_version": version(survivor),
			"client_txn_id":    "txn-merge-deleted-assessment-rollback-" + name,
			"target":           map[string]any{"kind": "change_set", "change_set_id": mergeChangeSetID},
		})
	}
	// The source row without the two members a repoint and its inverse write.
	unmoved := func(recordID uuid.UUID) string {
		t.Helper()
		return stringScalar(t, harness.DB, `SELECT (to_jsonb(a) - '{subject_record_id,updated_at}'::text[])::text FROM assessments a WHERE record_id = $1`, recordID)
	}
	requireAssessment := func(when string, recordID, wantSubject uuid.UUID, wantDeleted bool, wantUpdatedAt time.Time) {
		t.Helper()
		var subject uuid.UUID
		var sourceDeleted, envelopeDeleted bool
		var updatedAt time.Time
		if err := harness.DB.QueryRow(`
SELECT a.subject_record_id, a.deleted_at IS NOT NULL, r.deleted_at IS NOT NULL, a.updated_at
  FROM assessments a
  JOIN records r ON r.record_id = a.record_id
 WHERE a.record_id = $1`, recordID).Scan(&subject, &sourceDeleted, &envelopeDeleted, &updatedAt); err != nil {
			t.Fatalf("load assessment %s: %v", when, err)
		}
		if subject != wantSubject {
			t.Errorf("assessment %s names %s, want %s", when, subject, wantSubject)
		}
		if sourceDeleted != wantDeleted || envelopeDeleted != wantDeleted {
			t.Errorf("assessment %s deleted: source=%v envelope=%v, want %v", when, sourceDeleted, envelopeDeleted, wantDeleted)
		}
		if !updatedAt.Equal(wantUpdatedAt) {
			t.Errorf("assessment %s updated_at = %s, want %s", when, updatedAt.UTC().Format(time.RFC3339Nano), wantUpdatedAt.UTC().Format(time.RFC3339Nano))
		}
	}
	requireNoneNames := func(when string, merged uuid.UUID) {
		t.Helper()
		if got := countRows(t, harness.DB, `SELECT COUNT(*) FROM assessments WHERE incident_id = $1 AND subject_record_id = $2`, incidentID, merged); got != 0 {
			t.Errorf("%d assessments name the merged host %s", got, when)
		}
	}
	repointCount := func(mergeData map[string]any) any {
		return mergeData["merge_summary"].(map[string]any)["repointed_assessment_count"]
	}

	// An active and a soft-deleted assessment on the loser. The merge moves
	// both and changes nothing else on either; its rollback returns both.
	advanceClock()
	survivor, loser := createHost("tombstone-survivor"), createHost("tombstone-loser")
	active, deleted := createAssessment("active", loser), createAssessment("deleted", loser)
	deletedAt := advanceClock()
	deleteAssessment("deleted", deleted)
	activeBefore, deletedBefore := unmoved(active), unmoved(deleted)

	mergedAt := advanceClock()
	mergeData := merge("first", survivor, loser)
	mergeChangeSetID := mergeData["change_set_id"].(string)
	if got := repointCount(mergeData); got != float64(2) {
		t.Errorf("repointed_assessment_count = %v, want 2: the active assessment and the soft-deleted one", got)
	}
	requireAssessment("active, after the merge", active, survivor, false, mergedAt)
	requireAssessment("soft-deleted, after the merge", deleted, survivor, true, mergedAt)
	requireNoneNames("after the merge", loser)
	if t.Failed() {
		t.FailNow()
	}
	if got := unmoved(active); got != activeBefore {
		t.Fatalf("merge changed more than the subject of the active assessment:\n got %s\nwant %s", got, activeBefore)
	}
	if got := unmoved(deleted); got != deletedBefore {
		t.Fatalf("merge changed more than the subject of the soft-deleted assessment:\n got %s\nwant %s", got, deletedBefore)
	}
	// The deletion precedes the merge's write, as the source row requires.
	if got := countRows(t, harness.DB, `SELECT COUNT(*) FROM assessments WHERE record_id = $1 AND deleted_at = $2`, deleted, deletedAt); got != 1 {
		t.Fatal("merge moved the deletion time of the soft-deleted assessment")
	}
	requireAssessmentRepointMutation(t, harness.DB, mergeChangeSetID, active, loser, survivor, mergedAt)
	requireAssessmentRepointMutation(t, harness.DB, mergeChangeSetID, deleted, loser, survivor, mergedAt)

	rolledBackAt := advanceClock()
	rollbackData := httptestx.RequireSuccessEnvelope(t, rollbackMerge("first", survivor, mergeChangeSetID), http.StatusOK)["data"].(map[string]any)
	requireAffectedRecords(t, rollbackData, survivor, loser, active, deleted)
	requireAssessment("active, after the merge's rollback", active, loser, false, rolledBackAt)
	requireAssessment("soft-deleted, after the merge's rollback", deleted, loser, true, rolledBackAt)
	if got := unmoved(active); got != activeBefore {
		t.Fatalf("merge rollback changed more than the subject of the active assessment:\n got %s\nwant %s", got, activeBefore)
	}
	if got := unmoved(deleted); got != deletedBefore {
		t.Fatalf("merge rollback changed more than the subject of the soft-deleted assessment:\n got %s\nwant %s", got, deletedBefore)
	}
	restoredAt := advanceClock()
	restoreAssessment("deleted", deleted)
	requireAssessment("restored after the merge's rollback", deleted, loser, false, restoredAt)

	// A soft-deleted assessment restored after the merge is active on the
	// survivor. The restore is a later change to a record the merge wrote, so
	// the merge no longer reverses.
	advanceClock()
	laterSurvivor, laterLoser := createHost("tombstone-later-survivor"), createHost("tombstone-later-loser")
	later := createAssessment("later", laterLoser)
	advanceClock()
	deleteAssessment("later", later)
	laterMergedAt := advanceClock()
	laterMergeData := merge("later", laterSurvivor, laterLoser)
	if got := repointCount(laterMergeData); got != float64(1) {
		t.Errorf("repointed_assessment_count = %v, want 1: the soft-deleted assessment", got)
	}
	requireAssessment("soft-deleted, after the later merge", later, laterSurvivor, true, laterMergedAt)
	laterRestoredAt := advanceClock()
	restoreAssessment("later", later)
	requireAssessment("restored after the later merge", later, laterSurvivor, false, laterRestoredAt)
	requireNoneNames("after the restore", laterLoser)
	if t.Failed() {
		t.FailNow()
	}
	advanceClock()
	requireRollbackReasonCode(t, rollbackMerge("later", laterSurvivor, laterMergeData["change_set_id"].(string)), "dependent_later_changes")
	requireAssessment("after the refused rollback of the later merge", later, laterSurvivor, false, laterRestoredAt)
}
