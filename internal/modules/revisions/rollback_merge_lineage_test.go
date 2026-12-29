package revisions_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// exerciseMergeLineageRollback shows that a Host's or Identity's merge lineage
// changes only with the whole change set that changed it (Core 01 REQ-01-108).
// A merge is such a change set: none of its entries reverses alone, whatever
// else it holds, and a whole-row restore reaches no revision whose lineage
// differs from the record's current one. Either would detach an entity from
// its merge while its dependents stay where the merge put them. The merge's
// rollback changes lineage too, and a rollback's entries are not reversed at
// all (Core 01 REQ-01-723): the merge route merges again.
func exerciseMergeLineageRollback(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies) {
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-merge-lineage-incident",
		"incident_key":  "IR-P7-U705-LINEAGE",
		"title":         "Merge lineage rollback",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	// The rows are created through the routes, so each has a first revision.
	// A merge whose loser holds no identifier and has no dependent writes
	// nothing but the two entity rows. One whose loser holds a hostname also
	// preserves it on the survivor, and an assessment of the loser is an entry
	// of another owner in the merge.
	for _, entity := range []struct {
		name, slug, view, displayField, identifierField, assessedAs string
	}{
		{"host without an identifier", "host-plain", "cartulary.view.hosts.v1", "host.display_name", "", ""},
		{"host with a hostname and an assessment", "host-named", "cartulary.view.hosts.v1", "host.display_name", "host.hostname", "host"},
		{"identity without an identifier", "identity-plain", "cartulary.view.identities.v1", "identity.display_name", "", ""},
	} {
		t.Run(entity.name, func(t *testing.T) {
			txn := func(step string) string { return "txn-merge-lineage-" + entity.slug + "-" + step }
			create := func(role string) uuid.UUID {
				t.Helper()
				body := map[string]any{"client_txn_id": txn(role), entity.displayField: "Merge Lineage " + entity.slug + " " + role}
				if entity.identifierField != "" && role == "loser" {
					body[entity.identifierField] = "merge-lineage-" + entity.slug
				}
				row := WorkbookCreate(t, harness, login, incidentID, entity.view, body)["row"].(map[string]any)
				return mustUUID(t, row["record_id"].(string))
			}
			survivor, loser := create("survivor"), create("loser")
			dependents := []uuid.UUID{}
			if entity.assessedAs != "" {
				row := WorkbookCreate(t, harness, login, incidentID, "cartulary.view.assessments.v1", map[string]any{
					"client_txn_id":               txn("assessment"),
					"assessment.subject_ref":      loser.String(),
					"assessment.subject_type":     entity.assessedAs,
					"assessment.assessment_state": "suspected",
					"assessment.rationale":        "Merge lineage fixture",
				})["row"].(map[string]any)
				dependents = append(dependents, mustUUID(t, row["record_id"].(string)))
			}
			version := func(recordID uuid.UUID) int {
				t.Helper()
				return countRows(t, harness.DB, `SELECT row_version FROM records WHERE record_id = $1`, recordID)
			}
			mergedInto := func(recordID uuid.UUID) string {
				t.Helper()
				return stringScalar(t, harness.DB, `
SELECT coalesce(
           (SELECT coalesce(h.merged_into_record_id::text, 'none') FROM hosts h WHERE h.record_id = $1),
           (SELECT coalesce(i.merged_into_record_id::text, 'none') FROM identities i WHERE i.record_id = $1))`, recordID)
			}
			// Both entity rows, their row versions and the incident's change sets.
			stored := func() string {
				t.Helper()
				return stringScalar(t, harness.DB, `
SELECT string_agg(coalesce(
           (SELECT to_jsonb(h)::text FROM hosts h WHERE h.record_id = r.record_id),
           (SELECT to_jsonb(i)::text FROM identities i WHERE i.record_id = r.record_id))
           || ' row_version=' || r.row_version::text, ' | ' ORDER BY r.record_id)
       || ' change_sets=' || (SELECT count(*) FROM change_sets cs WHERE cs.incident_id = $3)::text
  FROM records r
 WHERE r.record_id IN ($1, $2)`, survivor, loser, incidentID)
			}
			offers := func(item map[string]any, action string) bool {
				actions, _ := item["available_rollback_actions"].([]any)
				return slices.Contains(actions, any(action))
			}
			// changeSetItems returns the record's history items of one change set.
			changeSetItems := func(recordID uuid.UUID, changeSetID string) []map[string]any {
				t.Helper()
				var found []map[string]any
				for _, raw := range historyItems(getHistory(t, harness.Server.HTTP.URL, login, recordID, "")) {
					if item := raw.(map[string]any); item["change_set_id"] == changeSetID {
						found = append(found, item)
					}
				}
				if len(found) == 0 {
					t.Fatalf("history of %s lists nothing of change set %s", recordID, changeSetID)
				}
				return found
			}
			revisionItems := func(recordID uuid.UUID, revisionNo int) []map[string]any {
				t.Helper()
				return changeSetItems(recordID, stringScalar(t, harness.DB, `SELECT change_set_id::text FROM record_revisions WHERE record_id = $1 AND row_version = $2`, recordID, revisionNo))
			}
			refused := 0
			requireRefused := func(what string, recordID uuid.UUID, target map[string]any, reason string) {
				t.Helper()
				refused++
				before := stored()
				requireRollbackReasonCode(t, rollbackRecord(t, harness, login, recordID, map[string]any{
					"base_row_version": version(recordID),
					"client_txn_id":    txn(fmt.Sprintf("refused-%d", refused)),
					"target":           target,
				}), reason)
				if got := stored(); got != before {
					t.Fatalf("%s was refused and changed state:\n got %s\nwant %s", what, got, before)
				}
			}
			// requireWholeChangeSetOnly requires that no entry of the change set
			// reverses alone on the record: history does not offer it and the
			// route refuses each entry.
			requireWholeChangeSetOnly := func(what string, recordID uuid.UUID, changeSetID string) {
				t.Helper()
				entries := 0
				for _, item := range changeSetItems(recordID, changeSetID) {
					if offers(item, "history_entry") {
						t.Errorf("history offers a single entry of %s: operation=%v actions=%v", what, item["operation"], item["available_rollback_actions"])
					}
					if ref, ok := item["history_entry_ref"].(string); ok {
						entries++
						requireRefused("a single entry of "+what, recordID, map[string]any{"kind": "history_entry", "history_entry_ref": ref}, "entry_requires_change_set")
					}
				}
				if entries == 0 {
					t.Fatalf("history of %s addresses no entry of %s", recordID, what)
				}
			}
			// requireNotReversed requires that rollback reverses nothing of the
			// change set on the record: history offers neither a single entry
			// nor the whole, and the route refuses both as not reversible.
			requireNotReversed := func(what string, recordID uuid.UUID, changeSetID string) {
				t.Helper()
				entries := 0
				for _, item := range changeSetItems(recordID, changeSetID) {
					if offers(item, "history_entry") || offers(item, "change_set") {
						t.Errorf("history offers a rollback of %s: operation=%v actions=%v", what, item["operation"], item["available_rollback_actions"])
					}
					if ref, ok := item["history_entry_ref"].(string); ok {
						entries++
						requireRefused("a single entry of "+what, recordID, map[string]any{"kind": "history_entry", "history_entry_ref": ref}, "target_not_reversible")
					}
				}
				if entries == 0 {
					t.Fatalf("history of %s addresses no entry of %s", recordID, what)
				}
				requireRefused("the whole of "+what, recordID, map[string]any{"kind": "change_set", "change_set_id": changeSetID}, "target_not_reversible")
			}
			requireRestoreWithheld := func(what string, recordID uuid.UUID, revisionNo int) {
				t.Helper()
				for _, item := range revisionItems(recordID, revisionNo) {
					if item["revision_no"] != nil || offers(item, "row_restore") {
						t.Errorf("history offers whole-row restore to %s: revision_no=%v actions=%v", what, item["revision_no"], item["available_rollback_actions"])
					}
				}
				requireRefused("whole-row restore to "+what, recordID, map[string]any{"kind": "row_restore", "restore_to_revision_no": revisionNo}, "target_not_reversible")
			}
			requireRestoreOffered := func(what string, recordID uuid.UUID, revisionNo int) {
				t.Helper()
				if !slices.ContainsFunc(revisionItems(recordID, revisionNo), func(item map[string]any) bool {
					return item["revision_no"] == float64(revisionNo) && offers(item, "row_restore")
				}) {
					t.Fatalf("history does not offer whole-row restore to %s", what)
				}
			}

			mergeChangeSetID := httptestx.RequireSuccessEnvelope(t, mergeRecords(t, harness, login, survivor, map[string]any{
				"loser_record_id":           loser.String(),
				"survivor_base_row_version": version(survivor),
				"loser_base_row_version":    version(loser),
				"client_txn_id":             txn("merge"),
			}), http.StatusOK)["data"].(map[string]any)["change_set_id"].(string)
			if got := mergedInto(loser); got != survivor.String() {
				t.Fatalf("merge left the loser merged into %s, want the survivor %s", got, survivor)
			}

			// The merge reverses as a whole and in no smaller scope, from either
			// entity or from a record of another owner that it changed.
			for _, recordID := range append([]uuid.UUID{loser, survivor}, dependents...) {
				for _, item := range changeSetItems(recordID, mergeChangeSetID) {
					if !offers(item, "change_set") {
						t.Errorf("history does not offer the merge's whole rollback: actions=%v", item["available_rollback_actions"])
					}
				}
				requireWholeChangeSetOnly("the merge", recordID, mergeChangeSetID)
			}
			// Revision 1 of the loser is not merged. Restoring it would detach
			// the loser while the merge stays applied.
			requireRestoreWithheld("the loser's revision before the merge", loser, 1)
			// The merge did not change the survivor's lineage, so its earlier
			// revision stays in reach.
			requireRestoreOffered("the survivor's revision before the merge", survivor, 1)

			rollbackChangeSetID := httptestx.RequireSuccessEnvelope(t, rollbackRecord(t, harness, login, survivor, map[string]any{
				"base_row_version": version(survivor),
				"client_txn_id":    txn("rollback-merge"),
				"target":           map[string]any{"kind": "change_set", "change_set_id": mergeChangeSetID},
			}), http.StatusOK)["data"].(map[string]any)["rollback_change_set_id"].(string)
			if got := mergedInto(loser); got != "none" {
				t.Fatalf("merge rollback left the loser merged into %s", got)
			}

			// The rollback changed the loser's lineage as the merge did. Its
			// entries are a rollback's, which are not reversed alone or as a
			// whole, and no answer sends the caller from one to the other.
			for _, recordID := range append([]uuid.UUID{loser}, dependents...) {
				requireNotReversed("the merge's rollback", recordID, rollbackChangeSetID)
			}
			// Revision 2 of the loser is the merged one. Restoring it would mark
			// the loser merged while nothing else of the merge is applied.
			requireRestoreWithheld("the loser's merged revision", loser, 2)
			// Revision 1 has the loser's current lineage again and restores.
			requireRestoreOffered("the loser's revision before the merge", loser, 1)
			httptestx.RequireSuccessEnvelope(t, rollbackRecord(t, harness, login, loser, map[string]any{
				"base_row_version": version(loser),
				"client_txn_id":    txn("restore"),
				"target":           map[string]any{"kind": "row_restore", "restore_to_revision_no": 1},
			}), http.StatusOK)
			if got, rowVersion := mergedInto(loser), version(loser); got != "none" || rowVersion != 4 {
				t.Fatalf("whole-row restore left the loser merged into %s at row version %d, want none at 4", got, rowVersion)
			}
		})
	}
}
