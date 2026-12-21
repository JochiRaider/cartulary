package tasksdecisions_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// exerciseTaskRefusalPrecedence sends Task creates and patches in which a
// member reference and a linked-record addition are both refused, and pins
// which refusal the response names. Both are reference checks that run before
// the first write, so a refused request leaves no record, link, history entry,
// revision identifier, receipt or publication. A request checks its fields in
// field-key order, a patch's changes and a create's values and collections
// alike, so it names the refused field whose key sorts first, whatever order
// the request lists them in (tracker F-047).
func exerciseTaskRefusalPrecedence(t *testing.T, h *appsupport.ServerHarness, incidentID uuid.UUID, createURL string, options []func(*http.Request)) {
	const view = "cartulary.view.task_requests.v1"
	const owner, linked = "task.owner_user_id", "task.linked_record_ids"
	stranger := uuid.New().String()
	addMissing := func() map[string]any {
		return map[string]any{"kind": "collection_actions_v1", "actions": []map[string]any{{"op": "add_record_ref", "linked_record_id": uuid.New().String()}}}
	}
	created := httptestx.RequireSuccessData(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, createURL, map[string]any{"client_txn_id": "task-refusal-fixture", "task.title": "Refusal precedence", "task.task_kind": "collection"}, options...), http.StatusCreated)
	recordID := created["row"].(map[string]any)["record_id"].(string)
	requireRefusal := func(t *testing.T, response *http.Response, field string) {
		t.Helper()
		failure := httptestx.RequireErrorEnvelope(t, response, http.StatusBadRequest, "invalid_mutation_payload")
		details := failure["error"].(map[string]any)["details"].(map[string]any)
		if details["field"] != field || details["reason_code"] != "invalid_value" {
			t.Fatalf("refusal details = %#v, want invalid_value for %s", details, field)
		}
	}
	for _, tc := range []struct {
		name, field string
		changes     []map[string]any
	}{
		{"patch/member listed first", linked, []map[string]any{{"field_key": owner, "value": stranger}, {"field_key": linked, "action_payload": addMissing()}}},
		{"patch/collection listed first", linked, []map[string]any{{"field_key": linked, "action_payload": addMissing()}, {"field_key": owner, "value": stranger}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := snapshotTaskRefusalState(t, h, incidentID)
			patch := map[string]any{"client_txn_id": "task-refusal-" + tc.name, "view_schema_id": view, "base_row_version": 1, "changes": tc.changes}
			requireRefusal(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPatch, h.Server.HTTP.URL+"/api/v1/records/"+recordID, patch, options...), tc.field)
			if after := snapshotTaskRefusalState(t, h, incidentID); after != before {
				t.Fatal("refused patch left effects")
			}
		})
	}
	t.Run("create/member and collection", func(t *testing.T) {
		before := snapshotTaskRefusalState(t, h, incidentID)
		body := map[string]any{"client_txn_id": "task-refusal-create", "task.title": "Refused create", "task.task_kind": "collection", owner: stranger, linked: addMissing()}
		requireRefusal(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, createURL, body, options...), linked)
		if after := snapshotTaskRefusalState(t, h, incidentID); after != before {
			t.Fatal("refused create left effects")
		}
	})
}

// snapshotTaskRefusalState adds the revision identifier sequence, which a
// rolled-back write would still advance, to the ordered-action state.
func snapshotTaskRefusalState(t *testing.T, h *appsupport.ServerHarness, incidentID uuid.UUID) string {
	t.Helper()
	var last int64
	var called bool
	if err := h.DB.QueryRowContext(t.Context(), `SELECT last_value, is_called FROM record_revisions_revision_id_seq`).Scan(&last, &called); err != nil {
		t.Fatalf("read revision identifier sequence: %v", err)
	}
	return fmt.Sprintf("%v %d %t", snapshotTaskActionOrderState(t, h, incidentID), last, called)
}
