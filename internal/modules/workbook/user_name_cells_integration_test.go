package workbook_test

import (
	"cmp"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/projections/testsupport/rowtest"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// TestUserNameCells_Integration checks the Core 01 REQ-01-725 cell of a user
// field through the public routes. A create response, a patch response, the
// live patch of that change and a query page carry the user's current display
// name beside the identifier, whatever became of the user since; a null value
// stands alone. A sort follows the names, across pages and through Locate.
func TestUserNameCells_Integration(t *testing.T) {
	const (
		decisions = "cartulary.view.decisions.v1"
		evidence  = "cartulary.view.evidence.v1"
		notes     = "cartulary.view.notes.v1"
		tasks     = "cartulary.view.task_requests.v1"
		ownerKey  = "decision.owner_user_id"
	)
	h, login, actor, incident := ConflictFixture(t, "user-name-cells", "IR-USER-NAMES")
	member := func(email, name string) string {
		t.Helper()
		user := flowtest.SeedLocalUserRecord(t, h.DB, email, name, "UserNameCellsPass1!", false, false, true)
		storesupport.SeedMembershipSQL(t, h.DB, incident, user.ID, "editor", actor)
		return user.ID.String()
	}
	create := func(view string, body map[string]any) map[string]any {
		t.Helper()
		return requireWorkbookCreate(t, h, login, incident, view, body)["row"].(map[string]any)
	}
	cell := func(row map[string]any, fieldKey string) map[string]any {
		t.Helper()
		value, ok := row["cells"].(map[string]any)[fieldKey].(map[string]any)
		if !ok {
			t.Fatalf("row has no cell %s: %#v", fieldKey, row["cells"])
		}
		return value
	}
	route := func(view, action string) string {
		return h.Server.HTTP.URL + "/api/v1/incidents/" + incident.String() + "/views/" + view + "/" + action
	}
	queried := func(view, recordID string) map[string]any {
		t.Helper()
		for _, raw := range queryWorkbook(t, h, login, route(view, "query"), map[string]any{})["data"].(map[string]any)["rows"].([]any) {
			if row := raw.(map[string]any); row["record_id"] == recordID {
				return row
			}
		}
		t.Fatalf("%s page lacks record %s", view, recordID)
		return nil
	}
	requireName := func(where string, got map[string]any, id, name string) {
		t.Helper()
		if want := map[string]any{"value": id, "display_text": name}; !reflect.DeepEqual(got, want) {
			t.Fatalf("%s cell = %#v, want %#v", where, got, want)
		}
	}
	requireNullAlone := func(where string, got map[string]any) {
		t.Helper()
		if value, present := got["value"]; !present || value != nil || len(got) != 1 {
			t.Fatalf("%s cell without a user must carry a null value alone, got %#v", where, got)
		}
	}
	// The live patch of a change is the stored intent the socket publishes.
	livePatchCell := func(recordID string, rowVersion int64, fieldKey string) map[string]any {
		t.Helper()
		intent := collaborationsupport.LoadLatestIntent(t, h.DB, collaborationsupport.IntentSelector{
			EventFamily: "record_changed", SourceRecordID: recordID, SourceRowVersion: &rowVersion,
		})
		var payload struct {
			AffectedViews []struct {
				PatchCells struct {
					Cells map[string]map[string]any `json:"cells"`
				} `json:"patch_cells"`
			} `json:"affected_views"`
		}
		if err := json.Unmarshal(intent.CanonicalPayload, &payload); err != nil {
			t.Fatalf("decode record_changed: %v", err)
		}
		for _, view := range payload.AffectedViews {
			if value, ok := view.PatchCells.Cells[fieldKey]; ok {
				return value
			}
		}
		t.Fatalf("record_changed of %s carries no cell %s: %s", recordID, fieldKey, intent.CanonicalPayload)
		return nil
	}

	zoe, adam := member("zoe@example.test", "Zoe Quill"), member("adam@example.test", "adam ridge")

	created := create(decisions, map[string]any{
		"client_txn_id": "un-decision", "decision.summary": "Isolate the host",
		"decision.decision_type": "containment", "decision.rationale": "It beacons", ownerKey: zoe,
	})
	decisionID := created["record_id"].(string)
	requireName("create", cell(created, ownerKey), zoe, "Zoe Quill")
	requireName("live create", livePatchCell(decisionID, 1, ownerKey), zoe, "Zoe Quill")
	patched := requireWorkbookPatch(t, h, login, storesupport.MustUUID(t, decisionID), map[string]any{
		"view_schema_id": decisions, "base_row_version": 1, "client_txn_id": "un-decision-patch",
		"changes": []map[string]any{{"field_key": ownerKey, "value": adam}},
	})["row"].(map[string]any)
	requireName("patch", cell(patched, ownerKey), adam, "adam ridge")
	requireName("live patch", livePatchCell(decisionID, 2, ownerKey), adam, "adam ridge")
	requireName("page", cell(queried(decisions, decisionID), ownerKey), adam, "adam ridge")

	// Evidence builds its write response from source state, and a creator
	// field has no reference contract; both carry what a page carries.
	item := create(evidence, map[string]any{"client_txn_id": "un-evidence", "evidence.title": "Disk image", "evidence.owner_user_id": zoe})
	requireName("evidence create", cell(item, "evidence.owner_user_id"), zoe, "Zoe Quill")
	requireName("evidence page", cell(queried(evidence, item["record_id"].(string)), "evidence.owner_user_id"), zoe, "Zoe Quill")
	var actorName string
	if err := h.DB.QueryRow(`SELECT display_name FROM users WHERE id = $1`, actor).Scan(&actorName); err != nil {
		t.Fatal(err)
	}
	note := CreateNote(t, h, login, incident, "un-note", "A note", "Body")
	requireName("note creator", cell(note, "note.created_by_user_id"), actor.String(), actorName)
	requireName("note creator page", cell(queried(notes, note["record_id"].(string)), "note.created_by_user_id"), actor.String(), actorName)
	unowned := create(evidence, map[string]any{"client_txn_id": "un-evidence-unowned", "evidence.title": "Unowned image"})
	requireNullAlone("evidence create", cell(unowned, "evidence.owner_user_id"))
	requireNullAlone("evidence page", cell(queried(evidence, unowned["record_id"].(string)), "evidence.owner_user_id"))

	// A new name shows on the next read, and stays when the user is made
	// inactive and leaves the incident.
	execSeed(t, h, `UPDATE users SET display_name = 'Adam Ridge-Cole' WHERE id = $1`, adam)
	requireName("renamed", cell(queried(decisions, decisionID), ownerKey), adam, "Adam Ridge-Cole")
	execSeed(t, h, `UPDATE users SET is_active = false WHERE id = $1`, adam)
	execSeed(t, h, `DELETE FROM incident_memberships WHERE incident_id = $1 AND user_id = $2`, incident, adam)
	requireName("departed", cell(queried(decisions, decisionID), ownerKey), adam, "Adam Ridge-Cole")

	// The identifier stays the filter operand, compared without case.
	filtered := queryWorkbook(t, h, login, route(decisions, "query"), map[string]any{
		"filters": []map[string]any{{"field_key": ownerKey, "op": "eq", "arg": map[string]any{"value": strings.ToUpper(adam)}}},
	})["data"].(map[string]any)["rows"].([]any)
	if len(filtered) != 1 || filtered[0].(map[string]any)["record_id"] != decisionID {
		t.Fatalf("an identifier filter must match one decision, got %d rows", len(filtered))
	}

	t.Run("sorts by name, then identifier, with no user last", func(t *testing.T) {
		// Two users share a name but for its case, so the identifier decides.
		same := []string{member("same-1@example.test", "Mia Vale"), member("same-2@example.test", "MIA VALE")}
		slices.Sort(same)
		owners := []string{zoe, "", same[1], same[0], zoe, same[1]}
		want := map[string][]string{
			"asc":  {same[0], same[1], same[1], zoe, zoe, ""},
			"desc": {zoe, zoe, same[1], same[1], same[0], ""},
		}
		for index, owner := range owners {
			task := create(tasks, map[string]any{
				"client_txn_id": "un-task-" + string(rune('a'+index)), "task.title": "Task",
				"task.task_kind": "request", "task.owner_user_id": cmp.Or(owner, zoe),
			})
			if owner == "" {
				// No route stores a task without an owner, but the column allows it.
				rowtest.ClearTaskOwner(t, h.DB, uuid.MustParse(task["record_id"].(string)))
			}
		}
		ownersOf := func(rows []any) ([]string, []string) {
			ids, held := []string{}, []string{}
			for _, raw := range rows {
				row := raw.(map[string]any)
				value, _ := cell(row, "task.owner_user_id")["value"].(string)
				ids, held = append(ids, row["record_id"].(string)), append(held, value)
			}
			return ids, held
		}
		for direction, wantOwners := range want {
			sort := []map[string]any{{"field_key": "task.owner_user_id", "direction": direction}}
			ids, held := ownersOf(queryWorkbook(t, h, login, route(tasks, "query"), map[string]any{"sort": sort})["data"].(map[string]any)["rows"].([]any))
			if !slices.Equal(held, wantOwners) {
				t.Fatalf("%s owners = %v, want %v", direction, held, wantOwners)
			}
			// One row a page: every page boundary falls inside a tie once.
			paged := []string{}
			body := map[string]any{"sort": sort, "limit": 1}
			for len(paged) <= len(ids) {
				page := queryWorkbook(t, h, login, route(tasks, "query"), body)
				pageIDs, _ := ownersOf(page["data"].(map[string]any)["rows"].([]any))
				paged = append(paged, pageIDs...)
				next := page["meta"].(map[string]any)["paging"].(map[string]any)["next_cursor"]
				if next == nil {
					break
				}
				body["cursor_token"] = next
			}
			if !slices.Equal(paged, ids) {
				t.Fatalf("%s pages = %v, want %v", direction, paged, ids)
			}
			for index, id := range ids {
				located := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route(tasks, "locate"),
					map[string]any{"record_id": id, "sort": sort}, httptestx.WithCookies(login.Session)), http.StatusOK)["data"].(map[string]any)
				windowIDs, _ := ownersOf(located["rows"].([]any))
				if located["outcome"] != "located" || !slices.Equal(windowIDs, ids[index:]) {
					t.Fatalf("%s locate %d = %v, want %v", direction, index, windowIDs, ids[index:])
				}
			}
		}
	})
}
