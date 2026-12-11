package parties_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

// TestPartyChangedFieldsAgreeAcrossEffects_Integration pins which view cells
// each Party mutation reports as changed, and requires the result, the live
// revision's conflict facts and the record_changed intent to agree. A create
// reports every cell on its row. A patch or conflict resolution reports the
// source fields whose stored value changed, plus party.updated_at when the
// envelope clock moved; an equality-equivalent change and an unmoved clock
// report nothing. The live revision's private facts are the same keys less the
// read-only party.updated_at system cell.
func TestPartyChangedFieldsAgreeAcrossEffects_Integration(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "parties-changed-fields")
	owner := workbooksupport.NewPartyOwner(harness.DB, conflicttest.NewCodec("workbook"))
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "changed-fields@example.test", DisplayName: "Changed Fields"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-party-changed-fields-incident", "IR-CHANGED-FIELDS", "Party changed fields")
	at := func(second int) time.Time { return time.Date(2026, 12, 5, 15, 0, second, 0, time.UTC) }

	requireChanged := func(t *testing.T, operation string, result parties.MutationResult, want []string) {
		t.Helper()
		if !slices.Equal(result.ChangedFieldKeys, want) {
			t.Fatalf("%s changed keys = %v, want %v", operation, result.ChangedFieldKeys, want)
		}
		rows, err := harness.DB.Query(ctx, `
SELECT fact.field_key
  FROM record_revisions AS revision
  JOIN record_revision_conflict_facts AS fact ON fact.revision_id = revision.revision_id
 WHERE revision.record_id = $1
   AND revision.row_version = $2
 ORDER BY fact.field_key`, result.RecordID, result.RowVersion)
		if err != nil {
			t.Fatalf("%s: load revision conflict facts: %v", operation, err)
		}
		defer rows.Close()
		facts := []string{}
		for rows.Next() {
			var fieldKey string
			if err := rows.Scan(&fieldKey); err != nil {
				t.Fatalf("%s: scan revision conflict fact: %v", operation, err)
			}
			facts = append(facts, fieldKey)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("%s: read revision conflict facts: %v", operation, err)
		}
		wantFacts := slices.DeleteFunc(slices.Clone(want), func(fieldKey string) bool { return fieldKey == "party.updated_at" })
		if !slices.Equal(facts, wantFacts) {
			t.Fatalf("%s revision conflict facts = %v, want %v", operation, facts, wantFacts)
		}
		selector := collaborationsupport.IntentSelector{
			EventFamily: "record_changed", SourceChangeSetID: result.ChangeSetID.String(), SourceRecordID: result.RecordID.String(),
		}
		collaborationsupport.RequireIntentCount(t, harness.DB, selector, 1)
		var payload struct {
			ChangedFieldKeys []string `json:"changed_field_keys"`
		}
		if err := json.Unmarshal(collaborationsupport.LoadLatestIntent(t, harness.DB, selector).CanonicalPayload, &payload); err != nil {
			t.Fatalf("%s: decode record_changed intent: %v", operation, err)
		}
		if published := payload.ChangedFieldKeys; !slices.Equal(published, want) {
			t.Fatalf("%s published field keys = %v, want %v", operation, published, want)
		}
	}

	created, err := createPartyRow(ctx, owner, actor, incident.ID, partyCreateRequest{
		ViewSchemaID: parties.ViewSchemaID,
		ClientTxnID:  "txn-party-changed-fields-create",
		Values: map[string]partyFieldValue{
			"party.display_name":      textChange("Changed Original"),
			"party.party_kind":        textChange("organization"),
			"party.organization_name": textChange("Original Org"),
			"party.primary_email":     textChange("Changed@Example.Test"),
		},
	}, "req-party-changed-fields-create", at(0))
	if err != nil {
		t.Fatalf("create Party: %v", err)
	}
	requireChanged(t, "create", created, []string{
		"party.display_name", "party.external_ref", "party.notes", "party.organization_name", "party.party_kind",
		"party.primary_email", "party.role_title", "party.timezone_name", "party.updated_at",
	})

	current := created
	patch := func(operation string, now time.Time, changes []partyPatchChange) parties.MutationResult {
		t.Helper()
		admission, err := admitPartyPatchRequest(partyPatchRequest{
			ViewSchemaID: parties.ViewSchemaID, BaseRowVersion: current.RowVersion,
			ClientTxnID: "txn-party-changed-fields-" + operation, Changes: changes,
		})
		if err != nil {
			t.Fatalf("admit %s: %v", operation, err)
		}
		result, err := owner.Patch(ctx, parties.PatchCommand{
			ActorUserID: actor.ID, RecordID: created.RecordID, Admission: admission,
			RequestID: "req-party-changed-fields-" + operation, Now: now,
		})
		if err != nil || result.Outcome != parties.MutationUpdated || result.RowVersion != current.RowVersion+1 {
			t.Fatalf("%s = %s version %d, %v; want updated version %d", operation, result.Outcome, result.RowVersion, err, current.RowVersion+1)
		}
		current = result
		return result
	}
	change := func(fieldKey string, value *partyFieldValue) partyPatchChange {
		return partyPatchChange{FieldKey: fieldKey, Value: value}
	}

	requireChanged(t, "patch", patch("patch", at(1), []partyPatchChange{
		change("party.display_name", fieldValuePointer(textChange("Changed Renamed"))),
	}), []string{"party.display_name", "party.updated_at"})
	requireChanged(t, "clear", patch("clear", at(2), []partyPatchChange{
		change("party.organization_name", nil),
	}), []string{"party.organization_name", "party.updated_at"})
	requireChanged(t, "mixed patch", patch("mixed", at(3), []partyPatchChange{
		change("party.role_title", fieldValuePointer(textChange("Analyst"))),
		change("party.primary_email", fieldValuePointer(textChange("changed@example.test"))),
	}), []string{"party.role_title", "party.updated_at"})
	requireChanged(t, "unmoved clock", patch("unmoved-clock", at(3), []partyPatchChange{
		change("party.notes", fieldValuePointer(textChange("Same instant"))),
	}), []string{"party.notes"})

	resolve := func(operation string, now time.Time, members map[string]any) parties.MutationResult {
		t.Helper()
		members["client_txn_id"] = "txn-party-changed-fields-" + operation
		result, err := owner.ResolveConflict(ctx, parties.ConflictCommand{
			ActorUserID: actor.ID, Admission: mustAdmitPartyConflict(t, created.RecordID, current.RowVersion, members),
			RequestID: "req-party-changed-fields-" + operation, Now: now,
		})
		if err != nil || result.Outcome != parties.MutationUpdated || result.RowVersion != current.RowVersion+1 {
			t.Fatalf("%s = %s version %d, %v; want updated version %d", operation, result.Outcome, result.RowVersion, err, current.RowVersion+1)
		}
		current = result
		return result
	}
	requireChanged(t, "use_unsaved", resolve("use-unsaved", at(4), map[string]any{
		"resolution_kind": "use_unsaved", "resolved_value": "Lead",
	}), []string{"party.role_title", "party.updated_at"})
	requireChanged(t, "merged_value", resolve("merged-value", at(5), map[string]any{
		"resolution_kind": "merged_value", "resolved_value": "Lead Analyst",
	}), []string{"party.role_title", "party.updated_at"})
}
