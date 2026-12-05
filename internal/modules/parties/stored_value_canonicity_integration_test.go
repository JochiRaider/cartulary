package parties_test

import (
	"context"
	"errors"
	"testing"
	"time"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

// TestPartyPatchRefusesNonCanonicalStoredValue_Integration holds that a patch
// never rewrites a field it does not name. A stored value the current rules
// would normalize differently is an integrity failure, not an input: the patch
// fails, and every stored spelling stays as it was.
func TestPartyPatchRefusesNonCanonicalStoredValue_Integration(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "parties-stored-canonicity")
	owner := workbooksupport.NewPartyOwner(harness.DB, conflicttest.NewCodec("workbook"))
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "stored-canonicity@example.test", DisplayName: "Stored Canonicity"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-party-stored-canonicity-incident", "IR-STORED-CANONICITY", "Party stored canonicity")

	created, err := createPartyRow(ctx, owner, actor, incident.ID, partyCreateRequest{
		ViewSchemaID: parties.ViewSchemaID,
		ClientTxnID:  "txn-party-stored-canonicity-create",
		Values: map[string]partyFieldValue{
			"party.display_name": textChange("Canonical Original"),
			"party.party_kind":   textChange("person"),
			"party.role_title":   textChange("Analyst"),
		},
	}, "req-party-stored-canonicity-create", time.Date(2026, 12, 5, 16, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("create Party: %v", err)
	}
	const nonCanonicalRole = "  Analyst  "
	if _, err := harness.DB.Exec(ctx, `UPDATE parties SET role_title = $2 WHERE record_id = $1`, created.RecordID, nonCanonicalRole); err != nil {
		t.Fatalf("store a non-canonical role title: %v", err)
	}

	admission, err := admitPartyPatchRequest(partyPatchRequest{
		ViewSchemaID: parties.ViewSchemaID, BaseRowVersion: created.RowVersion,
		ClientTxnID: "txn-party-stored-canonicity-patch",
		Changes: []partyPatchChange{
			{FieldKey: "party.display_name", Value: fieldValuePointer(textChange("Canonical Renamed"))},
		},
	})
	if err != nil {
		t.Fatalf("admit patch: %v", err)
	}
	result, err := owner.Patch(ctx, parties.PatchCommand{
		ActorUserID: actor.ID, RecordID: created.RecordID, Admission: admission,
		RequestID: "req-party-stored-canonicity-patch", Now: time.Date(2026, 12, 5, 16, 0, 1, 0, time.UTC),
	})
	if err == nil {
		t.Fatalf("patch over a non-canonical stored value = %s version %d, want an integrity failure", result.Outcome, result.RowVersion)
	}
	var validation *parties.ValidationError
	if errors.As(err, &validation) {
		t.Fatalf("patch error = %v, want an integrity failure, not a request validation error", err)
	}

	var storedRole, storedName string
	if err := harness.DB.QueryRow(ctx, `SELECT role_title, display_name FROM parties WHERE record_id = $1`, created.RecordID).Scan(&storedRole, &storedName); err != nil {
		t.Fatalf("load Party: %v", err)
	}
	if storedRole != nonCanonicalRole || storedName != "Canonical Original" {
		t.Fatalf("stored Party = (%q, %q), want (%q, %q) unchanged", storedRole, storedName, nonCanonicalRole, "Canonical Original")
	}
}
