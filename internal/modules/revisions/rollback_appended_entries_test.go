package revisions_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// exerciseAppendedEntriesNotReversed shows that the rollback route reverses no
// entry that a rollback request appended, whichever target kind the request
// had, and no entry that the delete or the restore of a record appended (Core
// 01 REQ-01-723, Core 02 REQ-02-275). On every item of such an entry, history
// offers neither history_entry nor change_set. A request with either target
// kind answers target_not_reversible, whatever the reversed change set held,
// and changes nothing. What a rollback undid is done again through the route
// that first did it.
func exerciseAppendedEntriesNotReversed(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies) {
	const hosts, assessments = "cartulary.view.hosts.v1", "cartulary.view.assessments.v1"
	// rollbackChangeSet applies the rollback and returns the change set it
	// wrote.
	rollbackChangeSet := func(f *mergedReferenceFixture, recordID uuid.UUID, target map[string]any) string {
		t.Helper()
		return httptestx.RequireSuccessData(t, f.rollback(recordID, target), http.StatusOK)["rollback_change_set_id"].(string)
	}
	assess := func(f *mergedReferenceFixture, subject uuid.UUID, rationale string) uuid.UUID {
		t.Helper()
		return f.create(assessments, map[string]any{
			"assessment.subject_ref": subject.String(), "assessment.subject_type": "host",
			"assessment.assessment_state": "suspected", "assessment.rationale": rationale,
		})
	}
	subjectOf := func(assessment uuid.UUID) string {
		t.Helper()
		return stringScalar(t, harness.DB, `SELECT subject_record_id::text FROM assessments WHERE record_id = $1`, assessment)
	}
	// onMerged counts the incident's assessments whose subject is a merged
	// Host.
	onMerged := func(f *mergedReferenceFixture) int {
		t.Helper()
		return countRows(t, harness.DB, `
SELECT count(*)
  FROM assessments a
  JOIN hosts h ON h.record_id = a.subject_record_id
 WHERE a.incident_id = $1 AND h.merged_into_record_id IS NOT NULL`, f.incidentID)
	}
	patch := func(f *mergedReferenceFixture, recordID uuid.UUID, change map[string]any) string {
		t.Helper()
		WorkbookPatch(t, harness, login, recordID, map[string]any{
			"view_schema_id": hosts, "base_row_version": f.version(recordID), "client_txn_id": f.nextTxn("patch"),
			"changes": []map[string]any{change},
		})
		return f.latestChangeSet("host")
	}

	t.Run("the rollback of a merge", func(t *testing.T) {
		f := newMergedReferenceFixture(t, harness, login, "redo-merge")
		survivor := f.create(hosts, map[string]any{"host.display_name": "Appended Entries Survivor"})
		loser := f.create(hosts, map[string]any{"host.display_name": "Appended Entries Loser"})
		before := assess(f, loser, "judged before the merge")
		undo := rollbackChangeSet(f, survivor, map[string]any{"kind": "change_set", "change_set_id": f.merge(survivor, loser)})
		after := assess(f, loser, "judged after the merge's rollback")
		if subjectOf(before) != loser.String() || subjectOf(after) != loser.String() {
			t.Fatalf("fixture: subjects %s and %s, want the former loser %s", subjectOf(before), subjectOf(after), loser)
		}
		// Reversing the merge's rollback would replay the merge's stored
		// values without the merge's checks, and leave the later assessment on
		// a merged host.
		for _, recordID := range []uuid.UUID{survivor, loser, before} {
			f.requireNotReversed("the merge's rollback", recordID, undo)
		}
		if got := onMerged(f) + f.liveOnMerged(); got != 0 {
			t.Fatalf("%d assessments and live references name a merged host", got)
		}
		// The merge route merges again, and moves both assessments.
		f.merge(survivor, loser)
		if subjectOf(before) != survivor.String() || subjectOf(after) != survivor.String() || onMerged(f) != 0 {
			t.Fatalf("the second merge left subjects %s and %s, want the survivor %s", subjectOf(before), subjectOf(after), survivor)
		}
	})

	t.Run("the rollback of a merge that preserved an identifier", func(t *testing.T) {
		f := newMergedReferenceFixture(t, harness, login, "redo-identifier")
		survivor := f.create(hosts, map[string]any{"host.display_name": "Appended Entries Named Survivor", "host.hostname": "appended-entries-survivor"})
		loser := f.create(hosts, map[string]any{"host.display_name": "Appended Entries Named Loser", "host.hostname": "appended-entries-loser"})
		undo := rollbackChangeSet(f, survivor, map[string]any{"kind": "change_set", "change_set_id": f.merge(survivor, loser)})
		// The rollback changed merge lineage, which reverses only as a whole.
		// Its entries are not reversible first, so no answer sends the caller
		// to a change_set rollback that is refused too.
		for _, recordID := range []uuid.UUID{survivor, loser} {
			f.requireNotReversed("the rollback of the merge that preserved an identifier", recordID, undo)
		}
	})

	t.Run("the rollback of a patch", func(t *testing.T) {
		f := newMergedReferenceFixture(t, harness, login, "redo-patch")
		host := f.create(hosts, map[string]any{"host.display_name": "Appended Entries Named"})
		rename := patch(f, host, map[string]any{"field_key": "host.display_name", "value": "Appended Entries Renamed"})
		undo := rollbackChangeSet(f, host, map[string]any{"kind": "history_entry", "history_entry_ref": f.entryRef(host, rename, "field")})
		if got := hostDisplayName(t, harness.DB, host); got != "Appended Entries Named" {
			t.Fatalf("fixture: the rollback left the display name %q", got)
		}
		f.requireNotReversed("the patch's rollback", host, undo)
		// The patch route renames again.
		patch(f, host, map[string]any{"field_key": "host.display_name", "value": "Appended Entries Renamed"})
		if got := hostDisplayName(t, harness.DB, host); got != "Appended Entries Renamed" {
			t.Fatalf("the second patch left the display name %q", got)
		}
	})

	// The rollback of a patch that added an alias writes a row entry and an
	// alias entry. Neither is reversed, so the row entry alone cannot advance
	// the row and leave the alias deleted.
	t.Run("the rollback of a patch that added an alias", func(t *testing.T) {
		f := newMergedReferenceFixture(t, harness, login, "redo-alias")
		host := f.create(hosts, map[string]any{"host.display_name": "Appended Entries Aliased", "host.hostname": "appended-entries-aliased"})
		added := patch(f, host, map[string]any{"field_key": "host.aliases", "action_payload": map[string]any{
			"kind": "collection_actions_v1", "actions": []map[string]any{{"op": "add_alias", "alias_text": "Appended Entries Alias"}},
		}})
		undo := rollbackChangeSet(f, host, map[string]any{"kind": "change_set", "change_set_id": added})
		liveAliases := func() int {
			t.Helper()
			return countRows(t, harness.DB, `SELECT count(*) FROM entity_aliases WHERE record_id = $1 AND deleted_at IS NULL`, host)
		}
		if liveAliases() != 0 {
			t.Fatalf("fixture: the rollback left %d live aliases", liveAliases())
		}
		f.requireNotReversed("the alias patch's rollback", host, undo)
		if liveAliases() != 0 {
			t.Fatalf("a refused rollback left %d live aliases", liveAliases())
		}
	})

	// The link that the rollback restored is removed again, so its owner
	// would call the rollback's entry stale. The entry is not reversible
	// before any owner is asked.
	t.Run("the rollback of a link removal, after the link was removed again", func(t *testing.T) {
		f := newMergedReferenceFixture(t, harness, login, "redo-link")
		host := f.create(hosts, map[string]any{"host.display_name": "Appended Entries Linked"})
		httptestx.RequireSuccessEnvelope(t, f.call(http.MethodPost, "/api/v1/records/"+host.String()+"/linked-notes", map[string]any{
			"client_txn_id": f.nextTxn("note"), "note.title": "Appended entries note", "note.body": "A note of the host",
		}), http.StatusCreated)
		note := mustUUID(t, stringScalar(t, harness.DB, `SELECT dst_record_id::text FROM record_links WHERE src_record_id = $1 AND deleted_at IS NULL`, host))
		removeAssociation := func() string {
			t.Helper()
			associations := httptestx.RequireSuccessData(t, f.call(http.MethodGet, "/api/v1/records/"+note.String()+"/note-associations?kind=source", nil), http.StatusOK)["items"].([]any)
			if len(associations) != 1 {
				t.Fatalf("the note has %d source associations, want 1", len(associations))
			}
			return httptestx.RequireSuccessData(t, f.call(http.MethodPost, "/api/v1/records/"+note.String()+"/note-associations", map[string]any{
				"kind": "source", "base_row_version": f.version(note), "client_txn_id": f.nextTxn("remove"),
				"actions": []map[string]any{{"op": "remove", "item_ref": associations[0].(map[string]any)["item_ref"]}},
			}), http.StatusOK)["change_set_id"].(string)
		}
		undo := rollbackChangeSet(f, note, map[string]any{"kind": "change_set", "change_set_id": removeAssociation()})
		removeAssociation()
		f.requireNotReversed("the link removal's rollback", note, undo)
	})

	t.Run("a whole-row restore", func(t *testing.T) {
		f := newMergedReferenceFixture(t, harness, login, "row-restore")
		host := f.create(hosts, map[string]any{"host.display_name": "Appended Entries First"})
		patch(f, host, map[string]any{"field_key": "host.display_name", "value": "Appended Entries Second"})
		restore := rollbackChangeSet(f, host, map[string]any{"kind": "row_restore", "restore_to_revision_no": 1})
		if got := hostDisplayName(t, harness.DB, host); got != "Appended Entries First" {
			t.Fatalf("fixture: the whole-row restore left the display name %q", got)
		}
		f.requireNotReversed("the whole-row restore", host, restore)
		// A whole-row restore is undone by another whole-row restore, and
		// history still offers one on every numbered revision.
		for _, raw := range historyItems(getHistory(t, harness.Server.HTTP.URL, login, host, "")) {
			if item := raw.(map[string]any); item["revision_no"] == nil || !historyItemOffers(item, "row_restore") {
				t.Errorf("history withholds whole-row restore: operation=%v revision_no=%v actions=%v", item["operation"], item["revision_no"], item["available_rollback_actions"])
			}
		}
		rollbackChangeSet(f, host, map[string]any{"kind": "row_restore", "restore_to_revision_no": 2})
		if got := hostDisplayName(t, harness.DB, host); got != "Appended Entries Second" {
			t.Fatalf("the second whole-row restore left the display name %q", got)
		}
	})

	for _, kind := range []string{"host", "assessment"} {
		t.Run("the delete and the restore of a "+kind, func(t *testing.T) {
			f := newMergedReferenceFixture(t, harness, login, "lifecycle-"+kind)
			record := f.create(hosts, map[string]any{"host.display_name": "Appended Entries Lifecycle"})
			if kind == "assessment" {
				record = assess(f, record, "deleted and restored")
			}
			remove := func() string {
				t.Helper()
				httptestx.RequireSuccessEnvelope(t, deleteRecord(t, harness, login, record, map[string]any{"base_row_version": f.version(record), "client_txn_id": f.nextTxn("delete")}), http.StatusOK)
				return f.latestChangeSet("record")
			}
			restore := func() string {
				t.Helper()
				httptestx.RequireSuccessEnvelope(t, restoreRecord(t, harness, login, record, map[string]any{"base_row_version": f.version(record), "client_txn_id": f.nextTxn("restore")}), http.StatusOK)
				return f.latestChangeSet("record")
			}
			live := func() bool {
				t.Helper()
				return countRows(t, harness.DB, `SELECT count(*) FROM records WHERE record_id = $1 AND deleted_at IS NULL`, record) == 1
			}
			deleted, restored := remove(), restore()
			// The restore route reversed the delete, and the delete route
			// reverses the restore. Rollback writes no soft-delete state, so
			// it reverses neither entry.
			f.requireNotReversed("the delete", record, deleted)
			f.requireNotReversed("the restore", record, restored)
			if !live() {
				t.Fatalf("a refused rollback deleted the record")
			}
			// While the record is deleted, the route sends the caller to the
			// restore route before it looks at the target.
			restoreRef := f.entryRef(record, restored, "record")
			remove()
			for _, target := range []map[string]any{
				{"kind": "history_entry", "history_entry_ref": restoreRef},
				{"kind": "change_set", "change_set_id": restored},
				{"kind": "change_set", "change_set_id": deleted},
			} {
				httptestx.RequireErrorEnvelope(t, f.rollback(record, target), http.StatusConflict, "record_deleted_use_restore")
			}
			restore()
			if !live() {
				t.Fatalf("the restore route did not restore the record")
			}
		})
	}
}

// requireNotReversed requires that the change set is one whose entries the
// rollback route does not reverse: history offers neither history_entry nor
// change_set on any of the record's items of it, at least one of those items
// still carries a history entry reference, and a rollback of the change set
// and of each referenced entry answers target_not_reversible and changes
// nothing.
func (f *mergedReferenceFixture) requireNotReversed(what string, recordID uuid.UUID, changeSetID string) {
	f.t.Helper()
	targets := []map[string]any{{"kind": "change_set", "change_set_id": changeSetID}}
	for _, item := range f.changeSetItems(recordID, changeSetID) {
		if historyItemOffers(item, "history_entry") || historyItemOffers(item, "change_set") {
			f.t.Errorf("history offers a rollback of %s on its %s entry: actions=%v", what, historyItemUnitKind(item), item["available_rollback_actions"])
		}
		if ref, ok := item["history_entry_ref"].(string); ok {
			targets = append(targets, map[string]any{"kind": "history_entry", "history_entry_ref": ref})
		}
	}
	if len(targets) == 1 {
		f.t.Fatalf("no item of %s carries a history entry reference", what)
	}
	before := f.stored()
	for _, target := range targets {
		resp := f.rollback(recordID, target)
		if resp.StatusCode == http.StatusOK {
			f.t.Fatalf("the route applied a rollback of %s with target %v", what, target)
		}
		requireRollbackReasonCode(f.t, resp, "target_not_reversible")
		if got := f.stored(); got != before {
			f.t.Fatalf("a refused rollback of %s with target %v changed state:\n got %s\nwant %s", what, target, got, before)
		}
	}
}
