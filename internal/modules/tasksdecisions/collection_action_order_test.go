package tasksdecisions_test

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/workbookscenariotest"
)

type taskActionOrderState struct {
	links   [32]byte
	effects workbookscenariotest.MutationEffects
}

// exerciseTaskCollectionActionOrder patches a Task's linked records with
// actions that name one record more than once. Core 01 REQ-01-069 applies
// collection_actions_v1 atomically and in request order.
func exerciseTaskCollectionActionOrder(t *testing.T, h *appsupport.ServerHarness, incidentID uuid.UUID, createURL string, options []func(*http.Request)) {
	const view = "cartulary.view.task_requests.v1"
	const field = "task.linked_record_ids"
	createTask := func(t *testing.T, txn string, members map[string]any) string {
		t.Helper()
		body := map[string]any{"client_txn_id": txn, "task.title": "Ordered " + txn, "task.task_kind": "collection"}
		for key, value := range members {
			body[key] = value
		}
		created := httptestx.RequireSuccessData(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, createURL, body, options...), http.StatusCreated)
		return created["row"].(map[string]any)["record_id"].(string)
	}
	target := createTask(t, "task-order-target", nil)
	add := map[string]any{"op": "add_record_ref", "linked_record_id": target}
	remove := map[string]any{"op": "remove_record_ref", "item_ref": "record_ref:" + target}
	payload := func(actions ...map[string]any) map[string]any {
		return map[string]any{"kind": "collection_actions_v1", "actions": actions}
	}
	for _, tc := range []struct {
		name                    string
		seeded, active, invalid bool
		actions                 []map[string]any
		operations              []string
	}{
		{"replace", true, true, false, []map[string]any{remove, add}, []string{"delete", "create"}},
		{"transient", false, false, false, []map[string]any{add, remove}, []string{"create", "delete"}},
		{"duplicate", false, true, false, []map[string]any{add, add}, []string{"create"}},
		{"recreate", false, true, false, []map[string]any{add, remove, add}, []string{"create", "delete", "create"}},
		{"missing-first", false, false, true, []map[string]any{remove, add}, nil},
		{"later-invalid", true, true, true, []map[string]any{remove, add, remove, remove}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prefix := "task-order-" + tc.name
			members := map[string]any{}
			if tc.seeded {
				members[field] = payload(add)
			}
			id := createTask(t, prefix+"-create", members)
			initialLink := ""
			if tc.seeded {
				if err := h.DB.QueryRowContext(t.Context(), `SELECT record_link_id::text FROM record_links WHERE src_record_id=$1 AND field_key=$2 AND deleted_at IS NULL`, id, field).Scan(&initialLink); err != nil {
					t.Fatal(err)
				}
			}
			patch := map[string]any{"client_txn_id": prefix + "-patch", "view_schema_id": view, "base_row_version": 1, "changes": []map[string]any{{"field_key": field, "action_payload": payload(tc.actions...)}}}
			send := func() *http.Response {
				return httptestx.DoJSON(t, http.DefaultClient, http.MethodPatch, h.Server.HTTP.URL+"/api/v1/records/"+id, patch, options...)
			}
			before := snapshotTaskActionOrderState(t, h, incidentID)
			if tc.invalid {
				failure := httptestx.RequireErrorEnvelope(t, send(), http.StatusBadRequest, "invalid_mutation_payload")
				details := failure["error"].(map[string]any)["details"].(map[string]any)
				if details["field"] != field || details["reason_code"] != "invalid_value" {
					t.Fatalf("refused ordered actions details=%#v", details)
				}
				if after := snapshotTaskActionOrderState(t, h, incidentID); after != before {
					t.Fatal("refused ordered actions changed source, history, receipt or publication")
				}
				return
			}
			changed := httptestx.RequireSuccessData(t, send(), http.StatusOK)
			row := changed["row"].(map[string]any)
			if row["record_id"] != id || row["row_version"] != float64(2) {
				t.Fatal("ordered actions did not advance the original record once")
			}
			items := row["cells"].(map[string]any)[field].(map[string]any)["value"].(map[string]any)["items"].([]any)
			wantItems := 0
			if tc.active {
				wantItems = 1
			}
			if len(items) != wantItems || wantItems == 1 && items[0].(map[string]any)["linked_record_id"] != target {
				t.Fatalf("linked records = %#v, want %d naming %s", items, wantItems, target)
			}
			var raw []byte
			if err := h.DB.QueryRowContext(t.Context(), `SELECT coalesce(jsonb_agg(jsonb_build_object('sequence',sequence_no,'target',target_id,'op',operation_kind,'before',before_value,'after',after_value) ORDER BY sequence_no),'[]') FROM change_set_mutations WHERE change_set_id=$1 AND target_kind='record_link'`, changed["change_set_id"]).Scan(&raw); err != nil {
				t.Fatal(err)
			}
			var mutations []map[string]any
			if err := json.Unmarshal(raw, &mutations); err != nil {
				t.Fatal(err)
			}
			if len(mutations) != len(tc.operations) {
				t.Fatalf("ordered link history count %d, want %d", len(mutations), len(tc.operations))
			}
			lastID := initialLink
			createdIDs := map[string]bool{}
			for i, m := range mutations {
				after := m["after"].(map[string]any)
				linkID := m["target"].(string)
				if m["sequence"] != float64(i+2) || m["op"] != tc.operations[i] || after["record_link_id"] != linkID || after["src_record_id"] != id || after["dst_record_id"] != target || after["field_key"] != field {
					t.Fatalf("ordered link history at %d = %v", i, m)
				}
				if tc.operations[i] == "create" {
					if m["before"] != nil || after["deleted_at"] != nil || linkID == lastID || createdIDs[linkID] {
						t.Fatal("an addition reused a deleted link identity")
					}
					createdIDs[linkID] = true
					lastID = linkID
					continue
				}
				prior := m["before"].(map[string]any)
				if linkID != lastID || prior["record_link_id"] != linkID || prior["deleted_at"] != nil || after["deleted_at"] == nil {
					t.Fatal("a removal did not tombstone the link active at that point")
				}
			}
			var active, physical int
			if err := h.DB.QueryRowContext(t.Context(), `SELECT count(*) FILTER (WHERE deleted_at IS NULL), count(*) FROM record_links WHERE src_record_id=$1 AND field_key=$2`, id, field).Scan(&active, &physical); err != nil {
				t.Fatal(err)
			}
			wantPhysical := len(createdIDs)
			if tc.seeded {
				wantPhysical++
			}
			if active != wantItems || physical != wantPhysical {
				t.Fatalf("active/physical links %d/%d, want %d/%d", active, physical, wantItems, wantPhysical)
			}
			before = snapshotTaskActionOrderState(t, h, incidentID)
			if replay := httptestx.RequireSuccessData(t, send(), http.StatusOK); !reflect.DeepEqual(changed, replay) {
				t.Fatal("ordered actions replay changed its receipt")
			}
			if after := snapshotTaskActionOrderState(t, h, incidentID); after != before {
				t.Fatal("ordered actions replay wrote effects")
			}
		})
	}
}

func snapshotTaskActionOrderState(t testing.TB, h *appsupport.ServerHarness, incidentID uuid.UUID) taskActionOrderState {
	t.Helper()
	var links string
	if err := h.DB.QueryRowContext(t.Context(), `SELECT coalesce(jsonb_agg(to_jsonb(l) ORDER BY record_link_id),'[]')::text FROM record_links l WHERE incident_id=$1`, incidentID).Scan(&links); err != nil {
		t.Fatal(err)
	}
	return taskActionOrderState{links: sha256.Sum256([]byte(links)), effects: workbookscenariotest.SnapshotIncidentMutationEffects(t, h.DB, incidentID.String())}
}
