package parties_test

import (
	"context"
	"slices"
	"testing"
	"time"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

// TestPartyMixedPatchKeepsEqualityEquivalentSpelling_Integration holds the
// per-field effective-change rule of REQ-01-668: a change whose equality value
// equals the current one is a no-op for that field whether or not another
// field in the same patch changes. Its stored spelling, changed keys, revision
// conflict facts and published field keys must not move.
func TestPartyMixedPatchKeepsEqualityEquivalentSpelling_Integration(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "parties-mixed-patch")
	owner := workbooksupport.NewPartyOwner(harness.DB, conflicttest.NewCodec("workbook"))
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "mixed-patch@example.test", DisplayName: "Mixed Patch"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-party-mixed-patch-incident", "IR-MIXED-PATCH", "Party mixed patch")

	created, err := createPartyRow(ctx, owner, actor, incident.ID, partyCreateRequest{
		ViewSchemaID: parties.ViewSchemaID,
		ClientTxnID:  "txn-party-mixed-patch-create",
		Values: map[string]partyFieldValue{
			"party.display_name":  textChange("Mixed Original"),
			"party.party_kind":    textChange("person"),
			"party.primary_email": textChange("Mixed@Example.Test"),
		},
	}, "req-party-mixed-patch-create", time.Date(2026, 12, 4, 22, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("create Party: %v", err)
	}

	admission, err := admitPartyPatchRequest(partyPatchRequest{
		ViewSchemaID: parties.ViewSchemaID, BaseRowVersion: created.RowVersion,
		ClientTxnID: "txn-party-mixed-patch",
		Changes: []partyPatchChange{
			{FieldKey: "party.display_name", Value: fieldValuePointer(textChange("Mixed Renamed"))},
			{FieldKey: "party.primary_email", Value: fieldValuePointer(textChange("mixed@example.test"))},
		},
	})
	if err != nil {
		t.Fatalf("admit mixed patch: %v", err)
	}
	patched, err := owner.Patch(ctx, parties.PatchCommand{
		ActorUserID: actor.ID, RecordID: created.RecordID, Admission: admission,
		RequestID: "req-party-mixed-patch", Now: time.Date(2026, 12, 4, 22, 0, 1, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("mixed patch: %v", err)
	}
	if patched.Outcome != parties.MutationUpdated || patched.RowVersion != created.RowVersion+1 {
		t.Fatalf("mixed patch outcome = %s version %d, want updated version %d", patched.Outcome, patched.RowVersion, created.RowVersion+1)
	}
	if !slices.Contains(patched.ChangedFieldKeys, "party.display_name") || slices.Contains(patched.ChangedFieldKeys, "party.primary_email") {
		t.Fatalf("mixed patch changed keys = %v, want display name and not primary email", patched.ChangedFieldKeys)
	}

	var storedEmail, storedName string
	if err := harness.DB.QueryRow(ctx, `SELECT primary_email, display_name FROM parties WHERE record_id = $1`, created.RecordID).Scan(&storedEmail, &storedName); err != nil {
		t.Fatalf("load patched Party: %v", err)
	}
	if storedEmail != "Mixed@Example.Test" || storedName != "Mixed Renamed" {
		t.Fatalf("stored Party = (%q, %q), want the original email spelling and the new name", storedEmail, storedName)
	}

	rows, err := harness.DB.Query(ctx, `
SELECT fact.field_key
  FROM record_revisions AS revision
  JOIN record_revision_conflict_facts AS fact ON fact.revision_id = revision.revision_id
 WHERE revision.record_id = $1
   AND revision.row_version = $2
 ORDER BY fact.field_key`, created.RecordID, patched.RowVersion)
	if err != nil {
		t.Fatalf("load revision conflict facts: %v", err)
	}
	defer rows.Close()
	var factKeys []string
	for rows.Next() {
		var fieldKey string
		if err := rows.Scan(&fieldKey); err != nil {
			t.Fatalf("scan revision conflict fact: %v", err)
		}
		factKeys = append(factKeys, fieldKey)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read revision conflict facts: %v", err)
	}
	if !slices.Equal(factKeys, patched.ChangedFieldKeys) {
		t.Fatalf("revision conflict facts %v differ from changed keys %v", factKeys, patched.ChangedFieldKeys)
	}
}
