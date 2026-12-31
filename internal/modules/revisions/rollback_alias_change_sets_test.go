package revisions_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// exerciseAliasChangeSetsReverseWhole shows that a change set that holds an
// alias mutation reverses only as a whole, whichever route wrote it: the
// owner of the alias target kind declares so (Core 02 REQ-02-265). History
// offers history_entry on none of the record's items of such a change set,
// and a request that names one of its entries changes nothing. The whole
// change set is offered, and reverses, and the refused entry answers
// entry_requires_change_set, unless the change set holds the record's
// creation: then nothing of it reverses, and a request answers
// target_not_reversible whichever kind it has (Core 01 REQ-01-108). Each
// route has its own record, so one route's answer does not hide another's.
func exerciseAliasChangeSetsReverseWhole(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies) {
	for _, kind := range []string{"host", "identity"} {
		t.Run(kind, func(t *testing.T) {
			view, identifier, value := "cartulary.view.hosts.v1", "host.hostname", "alias-whole-host"
			if kind == "identity" {
				view, identifier, value = "cartulary.view.identities.v1", "identity.upn", "alias-whole@example.test"
			}
			actions := func(action map[string]any) map[string]any {
				return map[string]any{"kind": "collection_actions_v1", "actions": []map[string]any{action}}
			}
			// Each route starts from a record that was created with one alias.
			start := func(t *testing.T, route string) aliasChangeSetCase {
				t.Helper()
				f := newMergedReferenceFixture(t, harness, login, "alias-"+kind+"-"+route)
				return aliasChangeSetCase{t: t, f: f, record: f.create(view, map[string]any{
					kind + ".display_name": "Alias Whole " + kind, identifier: value,
					kind + ".aliases": actions(map[string]any{"op": "add_alias", "alias_text": "Alias Whole Initial"}),
				})}
			}
			patch := func(c aliasChangeSetCase, action map[string]any) string {
				c.t.Helper()
				WorkbookPatch(c.t, harness, login, c.record, map[string]any{
					"view_schema_id": view, "base_row_version": c.f.version(c.record), "client_txn_id": c.f.nextTxn("patch"),
					"changes": []map[string]any{{"field_key": kind + ".aliases", "action_payload": actions(action)}},
				})
				return c.f.latestChangeSet("entity_alias")
			}
			t.Run("a creation with an alias", func(t *testing.T) {
				c := start(t, "create")
				// A creation is never reversed, so its change set is not offered
				// either.
				created := c.f.latestChangeSet("entity_alias")
				c.requireWholeOnly(created, false)
				before, aliases := c.f.stored(), c.liveAliases()
				requireRollbackReasonCode(t, c.f.rollback(c.record, map[string]any{"kind": "change_set", "change_set_id": created}), "target_not_reversible")
				if got := c.f.stored(); got != before || c.liveAliases() != aliases {
					t.Fatalf("a refused change set changed state:\n got %s\nwant %s", got, before)
				}
			})
			t.Run("a patch that adds an alias", func(t *testing.T) {
				c := start(t, "add")
				added := patch(c, map[string]any{"op": "add_alias", "alias_text": "Alias Whole Added"})
				c.requireWholeOnly(added, true)
				c.reverseWhole(added, 1)
			})
			t.Run("a patch that removes an alias", func(t *testing.T) {
				c := start(t, "remove")
				initial := stringScalar(t, harness.DB, `SELECT entity_alias_id::text FROM entity_aliases WHERE record_id = $1 AND raw_text = $2`, c.record, "Alias Whole Initial")
				removed := patch(c, map[string]any{"op": "remove_alias", "item_ref": "entity_alias:" + initial})
				c.requireWholeOnly(removed, true)
				c.reverseWhole(removed, 1)
			})
			t.Run("a paste that adds an alias", func(t *testing.T) {
				c := start(t, "paste")
				// A paste whose row matches the record by its identifier adds
				// the alias to it.
				pasted := httptestx.RequireSuccessData(t, c.f.call(http.MethodPost, "/api/v1/incidents/"+c.f.incidentID.String()+"/views/"+view+"/clipboard-paste", map[string]any{
					"view_schema_id": view, "client_txn_id": c.f.nextTxn("paste"), "clipboard_text": value + "\tAlias Whole Pasted", "format": "tsv",
					"start_field_key": identifier, "columns": []string{identifier, kind + ".aliases"}, "targets": []map[string]any{{"kind": "create"}},
				}), http.StatusOK)
				if conflicts, _ := pasted["conflicts"].([]any); len(conflicts) != 0 {
					t.Fatalf("fixture: the paste conflicts: %#v", conflicts[0])
				}
				if got := mustUUID(t, pasted["rows"].([]any)[0].(map[string]any)["record_id"].(string)); got != c.record || c.liveAliases() != 2 {
					t.Fatalf("fixture: the paste wrote record %s with %d live aliases, want %s with 2", got, c.liveAliases(), c.record)
				}
				c.requireWholeOnly(pasted["change_set_id"].(string), true)
				c.reverseWhole(pasted["change_set_id"].(string), 1)
			})
		})
	}
}

// aliasChangeSetCase is one Host or Identity, created with one alias, and the
// change set under test on it.
type aliasChangeSetCase struct {
	t      *testing.T
	f      *mergedReferenceFixture
	record uuid.UUID
}

func (c aliasChangeSetCase) liveAliases() int {
	c.t.Helper()
	return countRows(c.t, c.f.harness.DB, `SELECT count(*) FROM entity_aliases WHERE record_id = $1 AND deleted_at IS NULL`, c.record)
}

// requireWholeOnly requires that no entry of the change set reverses alone on
// the record, and that history offers the whole change set exactly when
// wholeOffered says so. The refusal of an entry points at the whole change
// set only where that one reverses.
func (c aliasChangeSetCase) requireWholeOnly(changeSetID string, wholeOffered bool) {
	c.t.Helper()
	reason := "entry_requires_change_set"
	if !wholeOffered {
		reason = "target_not_reversible"
	}
	entries := 0
	for _, item := range c.f.changeSetItems(c.record, changeSetID) {
		if historyItemOffers(item, "history_entry") {
			c.t.Errorf("history offers a single entry: operation=%v actions=%v", item["operation"], item["available_rollback_actions"])
		}
		if historyItemOffers(item, "change_set") != wholeOffered {
			c.t.Errorf("history offers the whole change set: %v, want %v: actions=%v", !wholeOffered, wholeOffered, item["available_rollback_actions"])
		}
		ref, ok := item["history_entry_ref"].(string)
		if !ok {
			continue
		}
		entries++
		before, aliases := c.f.stored(), c.liveAliases()
		requireRollbackReasonCode(c.t, c.f.rollback(c.record, map[string]any{"kind": "history_entry", "history_entry_ref": ref}), reason)
		if got := c.f.stored(); got != before || c.liveAliases() != aliases {
			c.t.Fatalf("a refused entry changed state:\n got %s\nwant %s", got, before)
		}
	}
	if entries == 0 {
		c.t.Fatalf("history of %s addresses no entry of the change set", c.record)
	}
}

func (c aliasChangeSetCase) reverseWhole(changeSetID string, wantLive int) {
	c.t.Helper()
	httptestx.RequireSuccessEnvelope(c.t, c.f.rollback(c.record, map[string]any{"kind": "change_set", "change_set_id": changeSetID}), http.StatusOK)
	if got := c.liveAliases(); got != wantLive {
		c.t.Fatalf("the whole rollback left %d live aliases, want %d", got, wantLive)
	}
}
