package revisions_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// exerciseMergedReferenceRollback shows that a rollback leaves no live mention
// resolution and no live link on a Host or Identity that is merged once the
// rollback is applied (Core 02 REQ-02-220). A resolution or link taken away
// before a merge was never repointed by it, so its inverse would write it back
// on the merged entity. While the entity is merged, history does not offer
// that inverse and the route refuses it; once the merge is rolled back, the
// same inverse applies. The merge's own rollback writes such references to the
// losing entity and stays legal, because it returns that entity from merged.
func exerciseMergedReferenceRollback(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies) {
	t.Run("a mention resolution and its link", func(t *testing.T) {
		f := newMergedReferenceFixture(t, harness, login, "mention")
		incidentID := f.incidentID
		survivor := f.create("cartulary.view.hosts.v1", map[string]any{"host.display_name": "Merged Reference Mention Survivor", "host.hostname": "mrr-mention-survivor"})
		loser := f.create("cartulary.view.hosts.v1", map[string]any{"host.display_name": "Merged Reference Mention Loser", "host.hostname": "mrr-mention-loser"})
		mentionVersion := func(mention uuid.UUID) int {
			t.Helper()
			return countRows(t, harness.DB, `SELECT row_version FROM entity_mentions WHERE entity_mention_id = $1`, mention)
		}
		// resolvedEvent returns a Timeline event with one mention resolved to
		// the loser, and the mention.
		resolvedEvent := func(synopsis string) (uuid.UUID, uuid.UUID) {
			t.Helper()
			event := f.create("cartulary.view.timeline.v2", map[string]any{"timeline.activity_synopsis_text": synopsis})
			data := httptestx.RequireSuccessData(t, f.call(http.MethodPost, "/api/v1/incidents/"+incidentID.String()+"/views/cartulary.view.timeline.v2/clipboard-paste", map[string]any{
				"view_schema_id": "cartulary.view.timeline.v2", "client_txn_id": f.nextTxn("paste"), "clipboard_text": "mrr-mention-loser", "format": "tsv",
				"start_field_key": "timeline.host_refs", "columns": []string{"timeline.host_refs"},
				"targets": []map[string]any{{"kind": "record", "record_id": event.String(), "base_row_version": f.version(event)}},
			}), http.StatusOK)
			if conflicts, _ := data["conflicts"].([]any); len(conflicts) != 0 {
				t.Fatalf("host reference paste conflicts: %#v", conflicts[0])
			}
			mention := mustUUID(t, stringScalar(t, harness.DB, `SELECT entity_mention_id::text FROM entity_mentions WHERE source_record_id = $1`, event))
			if stringScalar(t, harness.DB, `SELECT resolution_status FROM entity_mentions WHERE entity_mention_id = $1`, mention) != "resolved" {
				httptestx.RequireSuccessEnvelope(t, f.call(http.MethodPost, "/api/v1/entity-mentions/"+mention.String()+"/resolve", map[string]any{
					"action": "resolve_item", "resolved_record_id": loser.String(), "client_txn_id": f.nextTxn("resolve"),
					"base_mention_row_version": mentionVersion(mention),
				}), http.StatusOK)
			}
			return event, mention
		}
		resolvedTo := func(mention uuid.UUID) string {
			t.Helper()
			return stringScalar(t, harness.DB, `SELECT coalesce(resolved_record_id::text, 'none') FROM entity_mentions WHERE entity_mention_id = $1`, mention)
		}
		liveLinks := func(event, host uuid.UUID) int {
			t.Helper()
			return countRows(t, harness.DB, `SELECT count(*) FROM record_links WHERE src_record_id = $1 AND dst_record_id = $2 AND deleted_at IS NULL`, event, host)
		}
		event, mention := resolvedEvent("Merged reference: resolution taken away before the merge")
		kept, keptMention := resolvedEvent("Merged reference: resolution kept through the merge")
		httptestx.RequireSuccessEnvelope(t, f.call(http.MethodPost, "/api/v1/entity-mentions/"+mention.String()+"/resolve", map[string]any{
			"action": "revert_to_unresolved", "client_txn_id": f.nextTxn("unresolve"),
			"base_mention_row_version": mentionVersion(mention),
		}), http.StatusOK)
		unresolve := f.latestChangeSet("entity_mention")
		if resolvedTo(mention) != "none" || liveLinks(event, loser) != 0 || resolvedTo(keptMention) != loser.String() || liveLinks(kept, loser) != 1 {
			t.Fatalf("fixture: mention resolved to %s with %d links, kept mention resolved to %s with %d links", resolvedTo(mention), liveLinks(event, loser), resolvedTo(keptMention), liveLinks(kept, loser))
		}
		f.requireOffered("the un-resolve before the merge", event, unresolve, "mention", "link")

		mergeChangeSetID := f.merge(survivor, loser)
		if resolvedTo(keptMention) != survivor.String() || liveLinks(kept, survivor) != 1 {
			t.Fatalf("the merge left the kept mention resolved to %s with %d links to the survivor", resolvedTo(keptMention), liveLinks(kept, survivor))
		}
		// Reversing the un-resolve would resolve the mention to the merged
		// loser again and restore its link there, as a whole or by either entry.
		f.requireWithheld("the un-resolve", event, unresolve, "mention", "link")

		// The merge's own rollback writes the kept resolution and its link
		// back to the loser, which it returns from merged.
		f.rollbackMerge(survivor, mergeChangeSetID)
		if resolvedTo(keptMention) != loser.String() || liveLinks(kept, loser) != 1 {
			t.Fatalf("the merge's rollback left the kept mention resolved to %s with %d links to the loser", resolvedTo(keptMention), liveLinks(kept, loser))
		}
		// The loser is no longer merged, so the same inverse applies.
		f.requireOffered("the un-resolve after the merge's rollback", event, unresolve, "mention", "link")
		// The mention's entry alone names the host without changing it, and
		// the event's link to the host is a tombstone, so the host is not
		// among the records that rollback protects. The route locks it for
		// its check: while another transaction holds the host, a merge that
		// commits beside the rollback cannot be ruled out, and the rollback
		// is refused as locked.
		holder, err := harness.DB.BeginTx(context.Background(), nil)
		if err != nil {
			t.Fatalf("begin host lock holder: %v", err)
		}
		if _, err := holder.ExecContext(context.Background(), `SELECT record_id FROM records WHERE record_id = $1 FOR NO KEY UPDATE`, loser); err != nil {
			_ = holder.Rollback()
			t.Fatalf("hold the host: %v", err)
		}
		beforeLocked := f.stored()
		locked := f.rollback(event, map[string]any{"kind": "history_entry", "history_entry_ref": f.entryRef(event, unresolve, "mention")})
		if err := holder.Rollback(); err != nil {
			t.Fatalf("release the host: %v", err)
		}
		httptestx.RequireErrorEnvelope(t, locked, http.StatusConflict, "record_locked")
		if got := f.stored(); got != beforeLocked {
			t.Fatalf("the locked rollback changed stored state:\n before %s\n after  %s", beforeLocked, got)
		}
		httptestx.RequireSuccessEnvelope(t, f.rollback(event, map[string]any{"kind": "change_set", "change_set_id": unresolve}), http.StatusOK)
		if resolvedTo(mention) != loser.String() || liveLinks(event, loser) != 1 || f.liveOnMerged() != 0 {
			t.Fatalf("the inverse left the mention resolved to %s with %d links to the loser and %d live references on a merged entity", resolvedTo(mention), liveLinks(event, loser), f.liveOnMerged())
		}
	})

	// Two mentions of one event resolve to the same host and share one link.
	// Taking one resolution away leaves the link in place, so the inverse
	// writes a resolution and no link. The mention's owner alone names the
	// host.
	t.Run("a mention resolution whose link stays", func(t *testing.T) {
		f := newMergedReferenceFixture(t, harness, login, "shared-link")
		survivor := f.create("cartulary.view.hosts.v1", map[string]any{"host.display_name": "Merged Reference Shared Survivor"})
		loser := f.create("cartulary.view.hosts.v1", map[string]any{"host.display_name": "Merged Reference Shared Loser"})
		event := f.create("cartulary.view.timeline.v2", map[string]any{"timeline.activity_synopsis_text": "Merged reference: two mentions of one host"})
		WorkbookPatch(t, harness, login, event, map[string]any{
			"view_schema_id": "cartulary.view.timeline.v2", "base_row_version": f.version(event), "client_txn_id": f.nextTxn("tokens"),
			"changes": []map[string]any{{"field_key": "timeline.host_refs", "action_payload": map[string]any{"kind": "collection_actions_v1", "actions": []map[string]any{
				{"op": "add_token", "raw_text": "shared loser by name"}, {"op": "add_token", "raw_text": "shared loser by address"},
			}}}},
		})
		resolve := func(mention uuid.UUID, action string) {
			t.Helper()
			body := map[string]any{"action": action, "client_txn_id": f.nextTxn(action),
				"base_mention_row_version": countRows(t, harness.DB, `SELECT row_version FROM entity_mentions WHERE entity_mention_id = $1`, mention)}
			if action == "resolve_item" {
				body["resolved_record_id"] = loser.String()
			}
			httptestx.RequireSuccessEnvelope(t, f.call(http.MethodPost, "/api/v1/entity-mentions/"+mention.String()+"/resolve", body), http.StatusOK)
		}
		mention := mustUUID(t, stringScalar(t, harness.DB, `SELECT entity_mention_id::text FROM entity_mentions WHERE source_record_id = $1 AND raw_text = 'shared loser by name'`, event))
		kept := mustUUID(t, stringScalar(t, harness.DB, `SELECT entity_mention_id::text FROM entity_mentions WHERE source_record_id = $1 AND raw_text = 'shared loser by address'`, event))
		resolve(mention, "resolve_item")
		resolve(kept, "resolve_item")
		state := func() string {
			t.Helper()
			return stringScalar(t, harness.DB, `
SELECT 'taken=' || (SELECT coalesce(resolved_record_id::text, 'none') FROM entity_mentions WHERE entity_mention_id = $1)
       || ' kept=' || (SELECT coalesce(resolved_record_id::text, 'none') FROM entity_mentions WHERE entity_mention_id = $2)
       || ' links=' || coalesce((SELECT string_agg(dst_record_id::text, ',' ORDER BY dst_record_id) FROM record_links WHERE src_record_id = $3 AND deleted_at IS NULL), 'none')`, mention, kept, event)
		}
		want := func(taken, keptOn, linkedTo string) string {
			return "taken=" + taken + " kept=" + keptOn + " links=" + linkedTo
		}
		resolve(mention, "revert_to_unresolved")
		unresolve := f.latestChangeSet("entity_mention")
		if got := state(); got != want("none", loser.String(), loser.String()) {
			t.Fatalf("fixture: %s", got)
		}
		if got := countRows(t, harness.DB, `SELECT count(*) FROM change_set_mutations WHERE change_set_id = $1 AND target_kind = 'record_link'`, unresolve); got != 0 {
			t.Fatalf("fixture: the un-resolve changed %d links, want none", got)
		}
		f.requireOffered("the un-resolve before the merge", event, unresolve, "mention")

		mergeChangeSetID := f.merge(survivor, loser)
		if got := state(); got != want("none", survivor.String(), survivor.String()) {
			t.Fatalf("after the merge: %s", got)
		}
		f.requireWithheld("the un-resolve", event, unresolve, "mention")

		f.rollbackMerge(survivor, mergeChangeSetID)
		f.requireOffered("the un-resolve after the merge's rollback", event, unresolve, "mention")
		httptestx.RequireSuccessEnvelope(t, f.rollback(event, map[string]any{"kind": "history_entry", "history_entry_ref": f.entryRef(event, unresolve, "mention")}), http.StatusOK)
		if got := state(); got != want(loser.String(), loser.String(), loser.String()) || f.liveOnMerged() != 0 {
			t.Fatalf("after the inverse: %s, with %d live references on a merged entity", got, f.liveOnMerged())
		}
	})

	for _, entity := range []struct{ name, view, displayField string }{
		{"host", "cartulary.view.hosts.v1", "host.display_name"},
		{"identity", "cartulary.view.identities.v1", "identity.display_name"},
	} {
		t.Run("a link from a merged "+entity.name, func(t *testing.T) {
			f := newMergedReferenceFixture(t, harness, login, "link-"+entity.name)
			survivor := f.create(entity.view, map[string]any{entity.displayField: "Merged Reference Link Survivor " + entity.name})
			loser := f.create(entity.view, map[string]any{entity.displayField: "Merged Reference Link Loser " + entity.name})
			httptestx.RequireSuccessEnvelope(t, f.call(http.MethodPost, "/api/v1/records/"+loser.String()+"/linked-notes", map[string]any{
				"client_txn_id": f.nextTxn("note"), "note.title": "Merged reference note " + entity.name, "note.body": "A note of the loser",
			}), http.StatusCreated)
			note := mustUUID(t, stringScalar(t, harness.DB, `SELECT dst_record_id::text FROM record_links WHERE src_record_id = $1 AND deleted_at IS NULL`, loser))
			liveLinks := func() int {
				t.Helper()
				return countRows(t, harness.DB, `SELECT count(*) FROM record_links WHERE src_record_id = $1 AND dst_record_id = $2 AND deleted_at IS NULL`, loser, note)
			}
			associations := httptestx.RequireSuccessData(t, f.call(http.MethodGet, "/api/v1/records/"+note.String()+"/note-associations?kind=source", nil), http.StatusOK)["items"].([]any)
			if len(associations) != 1 {
				t.Fatalf("fixture: the note has %d source associations, want 1", len(associations))
			}
			removal := httptestx.RequireSuccessData(t, f.call(http.MethodPost, "/api/v1/records/"+note.String()+"/note-associations", map[string]any{
				"kind": "source", "base_row_version": f.version(note), "client_txn_id": f.nextTxn("remove"),
				"actions": []map[string]any{{"op": "remove", "item_ref": associations[0].(map[string]any)["item_ref"]}},
			}), http.StatusOK)["change_set_id"].(string)
			if liveLinks() != 0 {
				t.Fatalf("fixture: the removal left %d live links from the loser to the note", liveLinks())
			}
			f.requireOffered("the link removal before the merge", note, removal, "link")

			mergeChangeSetID := f.merge(survivor, loser)
			// Reversing the removal would restore the link from the merged loser.
			f.requireWithheld("the link removal", note, removal, "link")

			f.rollbackMerge(survivor, mergeChangeSetID)
			f.requireOffered("the link removal after the merge's rollback", note, removal, "link")
			httptestx.RequireSuccessEnvelope(t, f.rollback(note, map[string]any{"kind": "history_entry", "history_entry_ref": f.entryRef(note, removal, "link")}), http.StatusOK)
			if liveLinks() != 1 || f.liveOnMerged() != 0 {
				t.Fatalf("the inverse left %d live links from the loser to the note and %d live references on a merged entity", liveLinks(), f.liveOnMerged())
			}
		})
	}
}

// mergedReferenceFixture drives one case of exerciseMergedReferenceRollback
// in an incident of its own, so its counts see no other case.
type mergedReferenceFixture struct {
	t          *testing.T
	harness    *appsupport.ServerHarness
	login      authcookietest.AuthCookies
	incidentID uuid.UUID
	slug       string
	sequence   int
}

func newMergedReferenceFixture(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies, slug string) *mergedReferenceFixture {
	t.Helper()
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-merged-reference-incident-" + slug,
		"incident_key":  "IR-P7-U706-" + strings.ToUpper(slug),
		"title":         "Merged reference rollback: " + slug,
	})
	return &mergedReferenceFixture{t: t, harness: harness, login: login, slug: slug,
		incidentID: storesupport.MustUUID(t, incident["incident_id"].(string))}
}

func (f *mergedReferenceFixture) call(method, path string, body any) *http.Response {
	return httptestx.DoJSON(f.t, http.DefaultClient, method, f.harness.Server.HTTP.URL+path, body,
		httptestx.WithCookies(f.login.Session, f.login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, f.login.CSRF.Value))
}

func (f *mergedReferenceFixture) nextTxn(step string) string {
	f.sequence++
	return fmt.Sprintf("txn-merged-reference-%s-%s-%d", f.slug, step, f.sequence)
}

func (f *mergedReferenceFixture) version(recordID uuid.UUID) int {
	f.t.Helper()
	return countRows(f.t, f.harness.DB, `SELECT row_version FROM records WHERE record_id = $1`, recordID)
}

func (f *mergedReferenceFixture) create(view string, body map[string]any) uuid.UUID {
	f.t.Helper()
	body["client_txn_id"] = f.nextTxn("create")
	row := WorkbookCreate(f.t, f.harness, f.login, f.incidentID, view, body)["row"].(map[string]any)
	return mustUUID(f.t, row["record_id"].(string))
}

// liveOnMerged counts the incident's live links and mention resolutions that
// name a merged Host or Identity.
func (f *mergedReferenceFixture) liveOnMerged() int {
	f.t.Helper()
	return countRows(f.t, f.harness.DB, `
WITH merged AS (
    SELECT h.record_id FROM hosts h WHERE h.incident_id = $1 AND h.merged_into_record_id IS NOT NULL
    UNION ALL
    SELECT i.record_id FROM identities i WHERE i.incident_id = $1 AND i.merged_into_record_id IS NOT NULL
)
SELECT (SELECT count(*)
          FROM record_links l
         WHERE l.incident_id = $1
           AND l.deleted_at IS NULL
           AND (l.src_record_id IN (SELECT record_id FROM merged) OR l.dst_record_id IN (SELECT record_id FROM merged)))
     + (SELECT count(*)
          FROM entity_mentions m
         WHERE m.resolved_record_id IN (SELECT record_id FROM merged))`, f.incidentID)
}

// stored is every link, mention and row version of the incident, and the
// number of its change sets.
func (f *mergedReferenceFixture) stored() string {
	f.t.Helper()
	return stringScalar(f.t, f.harness.DB, `
SELECT coalesce((SELECT string_agg(l.record_link_id::text || ':' || l.src_record_id::text || '>' || l.dst_record_id::text || ':' || (l.deleted_at IS NULL)::text, ' ' ORDER BY l.record_link_id)
                   FROM record_links l WHERE l.incident_id = $1), 'no links')
       || ' | ' || coalesce((SELECT string_agg(m.entity_mention_id::text || ':' || m.resolution_status || ':' || coalesce(m.resolved_record_id::text, 'none') || ':' || m.row_version::text, ' ' ORDER BY m.entity_mention_id)
                               FROM entity_mentions m JOIN records r ON r.record_id = m.source_record_id WHERE r.incident_id = $1), 'no mentions')
       || ' | ' || (SELECT string_agg(r.record_id::text || ':' || r.row_version::text, ' ' ORDER BY r.record_id) FROM records r WHERE r.incident_id = $1)
       || ' | change_sets=' || (SELECT count(*) FROM change_sets cs WHERE cs.incident_id = $1)::text`, f.incidentID)
}

// changeSetItems returns the record's history items of one change set.
func (f *mergedReferenceFixture) changeSetItems(recordID uuid.UUID, changeSetID string) []map[string]any {
	f.t.Helper()
	var found []map[string]any
	for _, raw := range historyItems(getHistory(f.t, f.harness.Server.HTTP.URL, f.login, recordID, "")) {
		if item := raw.(map[string]any); item["change_set_id"] == changeSetID {
			found = append(found, item)
		}
	}
	if len(found) == 0 {
		f.t.Fatalf("history of %s lists nothing of change set %s", recordID, changeSetID)
	}
	return found
}

// entryRef returns the reference of the record's history entry of the change
// set whose first diff unit has the kind.
func (f *mergedReferenceFixture) entryRef(recordID uuid.UUID, changeSetID, kind string) string {
	f.t.Helper()
	for _, item := range f.changeSetItems(recordID, changeSetID) {
		if ref, ok := item["history_entry_ref"].(string); ok && historyItemUnitKind(item) == kind {
			return ref
		}
	}
	f.t.Fatalf("history of %s has no %s entry of change set %s", recordID, kind, changeSetID)
	return ""
}

func (f *mergedReferenceFixture) rollback(recordID uuid.UUID, target map[string]any) *http.Response {
	f.t.Helper()
	return rollbackRecord(f.t, f.harness, f.login, recordID, map[string]any{
		"base_row_version": f.version(recordID),
		"client_txn_id":    f.nextTxn("rollback"),
		"target":           target,
	})
}

// requireWithheld requires that history offers neither the whole rollback of
// the change set on any of the record's items of it nor the single entries of
// the given kinds, that the route refuses each of them and changes nothing,
// and that no live reference names a merged entity afterwards.
func (f *mergedReferenceFixture) requireWithheld(what string, recordID uuid.UUID, changeSetID string, entryKinds ...string) {
	f.t.Helper()
	for _, item := range f.changeSetItems(recordID, changeSetID) {
		if historyItemOffers(item, "change_set") {
			f.t.Errorf("history offers the whole rollback of %s on its %s entry: actions=%v", what, historyItemUnitKind(item), item["available_rollback_actions"])
		}
		if slices.Contains(entryKinds, historyItemUnitKind(item)) && historyItemOffers(item, "history_entry") {
			f.t.Errorf("history offers the %s entry of %s alone: actions=%v", historyItemUnitKind(item), what, item["available_rollback_actions"])
		}
	}
	targets := []map[string]any{{"kind": "change_set", "change_set_id": changeSetID}}
	for _, kind := range entryKinds {
		targets = append(targets, map[string]any{"kind": "history_entry", "history_entry_ref": f.entryRef(recordID, changeSetID, kind)})
	}
	before := f.stored()
	for _, target := range targets {
		resp := f.rollback(recordID, target)
		if resp.StatusCode == http.StatusOK {
			f.t.Fatalf("the route applied a rollback of %s with target %v: %d live references on a merged entity", what, target, f.liveOnMerged())
		}
		requireRollbackReasonCode(f.t, resp, "target_not_reversible")
		if got := f.stored(); got != before {
			f.t.Fatalf("a refused rollback of %s with target %v changed state:\n got %s\nwant %s", what, target, got, before)
		}
	}
	if got := f.liveOnMerged(); got != 0 {
		f.t.Fatalf("%d live references on a merged entity after the refusals", got)
	}
}

// requireOffered requires that history offers the whole rollback of the
// change set on each of the record's items of it, and the single entries of
// the given kinds.
func (f *mergedReferenceFixture) requireOffered(what string, recordID uuid.UUID, changeSetID string, entryKinds ...string) {
	f.t.Helper()
	for _, item := range f.changeSetItems(recordID, changeSetID) {
		if !historyItemOffers(item, "change_set") {
			f.t.Errorf("history does not offer the whole rollback of %s on its %s entry: actions=%v", what, historyItemUnitKind(item), item["available_rollback_actions"])
		}
		if slices.Contains(entryKinds, historyItemUnitKind(item)) && !historyItemOffers(item, "history_entry") {
			f.t.Errorf("history does not offer the %s entry of %s: actions=%v", historyItemUnitKind(item), what, item["available_rollback_actions"])
		}
	}
}

// merge merges loser into survivor and returns the merge's change set.
func (f *mergedReferenceFixture) merge(survivor, loser uuid.UUID) string {
	f.t.Helper()
	changeSetID := httptestx.RequireSuccessEnvelope(f.t, mergeRecords(f.t, f.harness, f.login, survivor, map[string]any{
		"loser_record_id":           loser.String(),
		"survivor_base_row_version": f.version(survivor),
		"loser_base_row_version":    f.version(loser),
		"client_txn_id":             f.nextTxn("merge"),
	}), http.StatusOK)["data"].(map[string]any)["change_set_id"].(string)
	if got := f.liveOnMerged(); got != 0 {
		f.t.Fatalf("the merge left %d live references on the merged entity", got)
	}
	return changeSetID
}

// rollbackMerge reverses the merge as a whole, which leaves no entity of the
// case merged.
func (f *mergedReferenceFixture) rollbackMerge(survivor uuid.UUID, mergeChangeSetID string) {
	f.t.Helper()
	// The merge's inverses write references back to the losing entity, which
	// the same rollback returns from merged, so history offers it.
	items := f.changeSetItems(survivor, mergeChangeSetID)
	if len(items) == 0 {
		f.t.Fatalf("the survivor's history holds no entry of the merge")
	}
	for _, item := range items {
		if !historyItemOffers(item, "change_set") {
			f.t.Fatalf("history does not offer the merge's own rollback on its %s entry: actions=%v", historyItemUnitKind(item), item["available_rollback_actions"])
		}
	}
	httptestx.RequireSuccessEnvelope(f.t, f.rollback(survivor, map[string]any{"kind": "change_set", "change_set_id": mergeChangeSetID}), http.StatusOK)
	if got := f.liveOnMerged(); got != 0 {
		f.t.Fatalf("the merge's rollback left %d live references on a merged entity", got)
	}
}

// latestChangeSet returns the incident's latest change set that holds a
// mutation of the target kind.
func (f *mergedReferenceFixture) latestChangeSet(targetKind string) string {
	f.t.Helper()
	return stringScalar(f.t, f.harness.DB, `
SELECT cs.change_set_id::text
  FROM change_sets cs
 WHERE cs.incident_id = $1
   AND EXISTS (SELECT 1 FROM change_set_mutations csm WHERE csm.change_set_id = cs.change_set_id AND csm.target_kind = $2)
 ORDER BY cs.history_order DESC
 LIMIT 1`, f.incidentID, targetKind)
}

func historyItemOffers(item map[string]any, action string) bool {
	actions, _ := item["available_rollback_actions"].([]any)
	return slices.Contains(actions, any(action))
}

// historyItemUnitKind is the kind of the item's first diff unit: record,
// mention or link for the entries of this exercise.
func historyItemUnitKind(item map[string]any) string {
	diff, _ := item["diff_summary"].(map[string]any)
	units, _ := diff["units"].([]any)
	if len(units) == 0 {
		return ""
	}
	kind, _ := units[0].(map[string]any)["kind"].(string)
	return kind
}
