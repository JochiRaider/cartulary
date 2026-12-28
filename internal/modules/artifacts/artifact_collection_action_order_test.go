package artifacts_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

type artifactActionOrderState struct {
	source, publication [32]byte
}

// exerciseArtifactCollectionActionOrder patches Links-backed Artifact
// collections with actions that name one item more than once. Core 01
// REQ-01-069 applies collection_actions_v1 atomically and in request order.
func exerciseArtifactCollectionActionOrder(t *testing.T, harness *storesupport.StoreHarness, facade *artifacts.MutationFacade, incidentID, actorID uuid.UUID, now time.Time) {
	ctx := context.Background()
	target := seedArtifactContractRecord(t, harness, incidentID, actorID, "evidence", now)
	party := seedArtifactContractRecord(t, harness, incidentID, actorID, "party", now)
	if _, err := harness.DB.Exec(ctx, `INSERT INTO parties (record_id, incident_id, display_name, party_kind) VALUES ($1, $2, 'Ordered responder', 'person')`, party, incidentID); err != nil {
		t.Fatalf("seed party subtype: %v", err)
	}
	payload := func(actions ...map[string]any) map[string]any { return artifactCollectionPayload(actions...) }
	sequence := 0
	clock := func() time.Time {
		sequence++
		return now.Add(time.Duration(sequence) * time.Minute)
	}
	create := func(t *testing.T, view, prefix string, values map[string]any, collections map[string]any) uuid.UUID {
		t.Helper()
		result, err := facade.Create(ctx, artifacts.CreateCommand{
			ActorUserID: actorID, IncidentID: incidentID,
			Admission: mustArtifactCreateAdmission(t, view, prefix+"-create", values, collections),
			RequestID: "req-" + prefix + "-create", Now: clock(),
		})
		if err != nil {
			t.Fatalf("create ordered-action fixture: %v", err)
		}
		return result.RecordID
	}
	patch := func(t *testing.T, view, prefix, field string, recordID uuid.UUID, actions []map[string]any) artifacts.PatchCommand {
		t.Helper()
		return artifacts.PatchCommand{
			ActorUserID: actorID, RecordID: recordID,
			Admission: mustArtifactPatchAdmission(t, view, 1, prefix+"-patch", []map[string]any{{"field_key": field, "action_payload": payload(actions...)}}),
			RequestID: "req-" + prefix + "-patch", Now: clock(),
		}
	}
	requireRefused := func(t *testing.T, field string, err error) {
		t.Helper()
		var invalid *links.CollectionValidationError
		if !errors.As(err, &invalid) || invalid.Field != field {
			t.Fatalf("ordered actions error = %v, want a collection validation error for %s", err, field)
		}
	}

	references := []struct {
		family, view, field string
		values              map[string]any
		add, remove         map[string]any
		dst                 uuid.UUID
	}{
		{
			family: "record_ref", view: artifacts.FindingsViewSchemaID, field: "finding.supporting_refs",
			values: artifactTextValues("finding.statement", "Ordered references"),
			add:    map[string]any{"op": "add_record_ref", "linked_record_id": target.String()},
			remove: map[string]any{"op": "remove_record_ref", "item_ref": links.RecordRefItemRef(target)},
			dst:    target,
		},
		{
			family: "party_ref", view: artifacts.CommLogViewSchemaID, field: "comm_log.audience_party_ids",
			values: artifactTextValues("comm_log.comm_type", "briefing", "comm_log.audience", "responders", "comm_log.channel_or_meeting", "bridge", "comm_log.summary", "Ordered party references"),
			add:    map[string]any{"op": "add_party_ref", "party_id": party.String()},
			remove: map[string]any{"op": "remove_party_ref", "item_ref": links.PartyRefItemRef(party)},
			dst:    party,
		},
	}
	for _, family := range references {
		add, remove := family.add, family.remove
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
			t.Run(family.family+"/"+tc.name, func(t *testing.T) {
				prefix := "artifact-order-" + family.family + "-" + tc.name
				collections := map[string]any{}
				if tc.seeded {
					collections[family.field] = payload(add)
				}
				recordID := create(t, family.view, prefix, family.values, collections)
				initialLink := ""
				if tc.seeded {
					if err := harness.DB.QueryRow(ctx, `SELECT record_link_id::text FROM record_links WHERE src_record_id=$1 AND field_key=$2 AND deleted_at IS NULL`, recordID, family.field).Scan(&initialLink); err != nil {
						t.Fatal(err)
					}
				}
				command := patch(t, family.view, prefix, family.field, recordID, tc.actions)
				before := snapshotArtifactActionOrderState(t, harness, incidentID)
				result, err := facade.Patch(ctx, command)
				if tc.invalid {
					requireRefused(t, family.field, err)
					if after := snapshotArtifactActionOrderState(t, harness, incidentID); after != before {
						t.Fatal("refused ordered actions left effects")
					}
					return
				}
				if err != nil {
					t.Fatalf("ordered actions: %v", err)
				}
				if result.RecordID != recordID || result.RowVersion != 2 || result.ChangeSetID == nil {
					t.Fatalf("ordered actions result = %#v; want one advance of the original record", result)
				}
				mutations := artifactOrderMutations(t, harness, *result.ChangeSetID, "record_link")
				if len(mutations) != len(tc.operations) {
					t.Fatalf("ordered link history count %d, want %d", len(mutations), len(tc.operations))
				}
				lastID := initialLink
				createdIDs := map[string]bool{}
				for i, m := range mutations {
					after := m["after"].(map[string]any)
					target := m["target"].(string)
					if m["sequence"] != float64(i+2) || m["op"] != tc.operations[i] || after["record_link_id"] != target || after["src_record_id"] != recordID.String() || after["dst_record_id"] != family.dst.String() || after["field_key"] != family.field {
						t.Fatalf("ordered link history at %d = %v", i, m)
					}
					if tc.operations[i] == "create" {
						if m["before"] != nil || after["deleted_at"] != nil || target == lastID || createdIDs[target] {
							t.Fatal("an addition reused a deleted link identity")
						}
						createdIDs[target] = true
						lastID = target
						continue
					}
					prior := m["before"].(map[string]any)
					if target != lastID || prior["record_link_id"] != target || prior["deleted_at"] != nil || after["deleted_at"] == nil {
						t.Fatal("a removal did not tombstone the link active at that point")
					}
				}
				var active, physical int
				if err := harness.DB.QueryRow(ctx, `SELECT count(*) FILTER (WHERE deleted_at IS NULL), count(*) FROM record_links WHERE src_record_id=$1 AND field_key=$2`, recordID, family.field).Scan(&active, &physical); err != nil {
					t.Fatal(err)
				}
				wantActive, wantPhysical := 0, len(createdIDs)
				if tc.active {
					wantActive = 1
				}
				if tc.seeded {
					wantPhysical++
				}
				if active != wantActive || physical != wantPhysical {
					t.Fatalf("active/physical links %d/%d, want %d/%d", active, physical, wantActive, wantPhysical)
				}
				requireArtifactOrderReplay(t, harness, facade, incidentID, command, result)
			})
		}
	}

	addTag := map[string]any{"op": "add_tag", "tag_name": "original"}
	duplicateTag := map[string]any{"op": "add_tag", "tag_name": " ORIGINAL "}
	for _, tc := range []struct {
		name   string
		steps  []string
		ops    []string
		active int
		reason string
	}{
		{"remove-add", []string{"remove", "add"}, []string{"delete", "create"}, 1, ""},
		{"add-remove", []string{"add", "remove"}, []string{"delete"}, 0, ""},
		{"remove-add-duplicate", []string{"remove", "add", "duplicate"}, []string{"delete", "create"}, 1, ""},
		{"late-invalid", []string{"remove", "add", "remove"}, nil, 1, "invalid_value"},
		{"missing-first", []string{"missing", "add"}, nil, 1, "invalid_value"},
		{"duplicate-only", []string{"add", "duplicate"}, nil, 1, "no_effective_change"},
	} {
		t.Run("tag/"+tc.name, func(t *testing.T) {
			prefix := "artifact-order-tag-" + tc.name
			recordID := create(t, artifacts.NotesViewSchemaID, prefix, artifactTextValues("note.title", "Ordered tags"), map[string]any{"note.tags": payload(addTag)})
			var originalID string
			if err := harness.DB.QueryRow(ctx, `SELECT record_tag_id::text FROM record_tags WHERE record_id=$1 AND deleted_at IS NULL`, recordID).Scan(&originalID); err != nil {
				t.Fatal(err)
			}
			originalRef := links.RecordTagItemRef(recordID, uuid.MustParse(originalID))
			actions := []map[string]any{}
			for _, step := range tc.steps {
				switch step {
				case "add":
					actions = append(actions, addTag)
				case "duplicate":
					actions = append(actions, duplicateTag)
				case "remove":
					actions = append(actions, map[string]any{"op": "remove_tag", "item_ref": originalRef})
				case "missing":
					actions = append(actions, map[string]any{"op": "remove_tag", "item_ref": links.RecordTagItemRef(recordID, uuid.New())})
				}
			}
			command := patch(t, artifacts.NotesViewSchemaID, prefix, "note.tags", recordID, actions)
			before := snapshotArtifactActionOrderState(t, harness, incidentID)
			result, err := facade.Patch(ctx, command)
			switch tc.reason {
			case "invalid_value":
				requireRefused(t, "note.tags", err)
			case "no_effective_change":
				var validation *artifacts.ValidationError
				if !errors.As(err, &validation) || validation.ReasonCode != mutationreason.NoEffectiveChange {
					t.Fatalf("duplicate-only tag actions error = %v, want no_effective_change", err)
				}
			}
			if tc.reason != "" {
				if after := snapshotArtifactActionOrderState(t, harness, incidentID); after != before {
					t.Fatal("refused ordered tag actions left effects")
				}
				return
			}
			if err != nil {
				t.Fatalf("ordered tag actions: %v", err)
			}
			if result.RecordID != recordID || result.RowVersion != 2 || result.ChangeSetID == nil {
				t.Fatalf("ordered tag result = %#v", result)
			}
			mutations := artifactOrderMutations(t, harness, *result.ChangeSetID, "record_tag")
			if len(mutations) != len(tc.ops) {
				t.Fatalf("tag history count %d, want %d", len(mutations), len(tc.ops))
			}
			replacement := ""
			for i, m := range mutations {
				after := m["after"].(map[string]any)
				if m["sequence"] != float64(i+2) || m["op"] != tc.ops[i] || after["record_id"] != recordID.String() || after["tag_name"] != "original" {
					t.Fatalf("tag history at %d = %v", i, m)
				}
				if tc.ops[i] == "delete" {
					prior := m["before"].(map[string]any)
					if m["target"] != originalRef || prior["record_tag_id"] != originalID || prior["deleted_at"] != nil || after["record_tag_id"] != originalID || after["deleted_at"] == nil {
						t.Fatal("a removal lost the original tag identity")
					}
					continue
				}
				replacement = after["record_tag_id"].(string)
				if replacement == originalID || m["before"] != nil || after["deleted_at"] != nil || m["target"] != links.RecordTagItemRef(recordID, uuid.MustParse(replacement)) {
					t.Fatal("a re-added tag did not get its own identity")
				}
			}
			var physical, active int
			if err := harness.DB.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE deleted_at IS NULL) FROM record_tags WHERE record_id=$1`, recordID).Scan(&physical, &active); err != nil {
				t.Fatal(err)
			}
			if active != tc.active || physical != 1+tc.active {
				t.Fatalf("physical/active tags %d/%d, want %d/%d", physical, active, 1+tc.active, tc.active)
			}
			requireArtifactOrderReplay(t, harness, facade, incidentID, command, result)
		})
	}
}

func artifactOrderMutations(t *testing.T, harness *storesupport.StoreHarness, changeSetID uuid.UUID, targetKind string) []map[string]any {
	t.Helper()
	var raw []byte
	if err := harness.DB.QueryRow(context.Background(), `SELECT coalesce(jsonb_agg(jsonb_build_object('sequence',sequence_no,'target',target_id,'op',operation_kind,'before',before_value,'after',after_value) ORDER BY sequence_no),'[]') FROM change_set_mutations WHERE change_set_id=$1 AND target_kind=$2`, changeSetID, targetKind).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var mutations []map[string]any
	if err := json.Unmarshal(raw, &mutations); err != nil {
		t.Fatal(err)
	}
	return mutations
}

func requireArtifactOrderReplay(t *testing.T, harness *storesupport.StoreHarness, facade *artifacts.MutationFacade, incidentID uuid.UUID, command artifacts.PatchCommand, first artifacts.MutationResult) {
	t.Helper()
	before := snapshotArtifactActionOrderState(t, harness, incidentID)
	replayed, err := facade.Patch(context.Background(), command)
	if err != nil || replayed.Outcome != artifacts.MutationOutcomeReplayed || replayed.RecordID != first.RecordID || replayed.RowVersion != first.RowVersion || replayed.ChangeSetID == nil || *replayed.ChangeSetID != *first.ChangeSetID {
		t.Fatalf("ordered actions replay = %#v, %v; want the original result", replayed, err)
	}
	if after := snapshotArtifactActionOrderState(t, harness, incidentID); after != before {
		t.Fatal("ordered actions replay wrote effects")
	}
}

func snapshotArtifactActionOrderState(t *testing.T, harness *storesupport.StoreHarness, incidentID uuid.UUID) artifactActionOrderState {
	t.Helper()
	var content string
	if err := harness.DB.QueryRow(context.Background(), `SELECT jsonb_build_object(
 'records',(SELECT coalesce(jsonb_agg(to_jsonb(r) ORDER BY record_id),'[]') FROM records r WHERE incident_id=$1),
 'links',(SELECT coalesce(jsonb_agg(to_jsonb(l) ORDER BY record_link_id),'[]') FROM record_links l WHERE incident_id=$1),
 'tags',(SELECT coalesce(jsonb_agg(to_jsonb(g) ORDER BY record_tag_id),'[]') FROM record_tags g WHERE incident_id=$1),
 'changes',(SELECT coalesce(jsonb_agg(to_jsonb(c) ORDER BY change_set_id),'[]') FROM change_sets c WHERE incident_id=$1),
 'mutations',(SELECT coalesce(jsonb_agg(to_jsonb(m) ORDER BY m.change_set_id, sequence_no),'[]') FROM change_set_mutations m JOIN change_sets c USING (change_set_id) WHERE c.incident_id=$1),
 'revisions',(SELECT coalesce(jsonb_agg(to_jsonb(v) ORDER BY to_jsonb(v)::text),'[]') FROM record_revisions v JOIN records r USING (record_id) WHERE r.incident_id=$1)
)::text`, incidentID).Scan(&content); err != nil {
		t.Fatalf("snapshot ordered-action state: %v", err)
	}
	return artifactActionOrderState{source: sha256.Sum256([]byte(content)), publication: collaborationsupport.SnapshotIntentContent(t, harness.DB, incidentID)}
}
