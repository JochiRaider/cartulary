package importassembly_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
)

// TestPartyImportRecordsCreateAndReuse_Integration pins what one import
// change set records for Party rows. Each row takes the next sequence number
// from the unit's sequencer. A created Party records its change-set mutation,
// a live revision and one record_changed intent. A row that reuses that Party
// by its claimed external reference records only a reuse mutation at the same
// row version.
func TestPartyImportRecordsCreateAndReuse_Integration(t *testing.T) {
	harness := newTasksDecisionsImportHarness(t, "party-import")
	facade, ok := harness.registry.Resolve(parties.ViewSchemaID, "parties.import_create")
	if !ok {
		t.Fatal("application import registry missing the Party import owner")
	}
	ctx := context.Background()
	tx, err := revisions.BeginTx(ctx, harness.db, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin Party import transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	now := time.Date(2026, time.December, 5, 14, 0, 0, 0, time.UTC)
	changeSetID, err := harness.appender.AppendChangeSetTx(ctx, tx, revisions.AppendChangeSetParams{
		IncidentID: harness.incidentID, ActorUserID: harness.actor.ID,
		Source: "imports.unit.apply", CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("append Party import change set: %v", err)
	}
	sequencer := ownerfacade.NewImportMutationSequencer()
	importRow := func(index int, displayName string) ownerfacade.ImportOwnerCreateResponse {
		t.Helper()
		text := func(field, value string) ownerfacade.ImportFieldValue {
			return ownerfacade.ImportFieldValue{FieldKey: field, NormalizedValue: ownerfacade.NewTextImportScalar(value)}
		}
		response, err := facade.CreateImportRowTx(ctx, tx, ownerfacade.ImportOwnerCreateCommand{
			Request: ownerfacade.ImportOwnerCreateRequest{
				IncidentID: harness.incidentID, ActorUserID: harness.actor.ID,
				TargetViewSchemaID: parties.ViewSchemaID,
				ImportSessionID:    uuid.New(), ImportUnitID: uuid.New(),
				MappingFingerprint: "party-import-mapping",
				SourceFileKind:     "csv", ParserProfileID: "synthetic", ParserVersion: "1",
				LocatorKind: "row", Locator: fmt.Sprint(index + 1), ClientTxnID: fmt.Sprintf("txn-party-import:%d", index+1),
				FieldValues: []ownerfacade.ImportFieldValue{
					text("party.display_name", displayName),
					text("party.party_kind", "organization"),
					text("party.external_ref", "EXT-PARTY-IMPORT"),
				},
			},
			ChangeSetID: changeSetID, SequenceNo: index + 1, MutationSequencer: sequencer, Now: now,
		})
		if err != nil {
			t.Fatalf("import Party row %d: %v", index+1, err)
		}
		return response
	}

	created := importRow(0, "Imported Party")
	reused := importRow(1, "Imported Party again")
	for _, check := range []struct {
		name     string
		response ownerfacade.ImportOwnerCreateResponse
		outcome  string
		sequence int
	}{
		{"created", created, "created", 1},
		{"reused", reused, "reused", 2},
	} {
		response := check.response
		wantRef := fmt.Sprintf("change_set_mutation:%s:%d", changeSetID, check.sequence)
		if response.RecordID != created.RecordID || response.RowVersion != 1 ||
			response.CreatedOrReused != check.outcome || response.OwnerResultCode != check.outcome ||
			response.ChangeSetMutationRef != wantRef || response.RowRefresh == nil {
			t.Fatalf("%s response = %+v; want record %s at version 1, outcome %s, ref %s", check.name, response, created.RecordID, check.outcome, wantRef)
		}
	}

	rows, err := tx.Query(ctx, `
SELECT sequence_no, target_kind, target_id, operation_kind, before_version_id IS NULL, after_version_id
  FROM change_set_mutations
 WHERE change_set_id = $1
 ORDER BY sequence_no`, changeSetID)
	if err != nil {
		t.Fatalf("load Party import mutations: %v", err)
	}
	var mutations []string
	for rows.Next() {
		var sequence int
		var targetKind, targetID, operation, afterVersionID string
		var noBefore bool
		if err := rows.Scan(&sequence, &targetKind, &targetID, &operation, &noBefore, &afterVersionID); err != nil {
			t.Fatalf("scan Party import mutation: %v", err)
		}
		mutations = append(mutations, fmt.Sprintf("%d %s %s %s no_before=%t %s", sequence, targetKind, targetID, operation, noBefore, afterVersionID))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("load Party import mutations: %v", err)
	}
	versionID := fmt.Sprintf("record:%s:1", created.RecordID)
	wantMutations := []string{
		fmt.Sprintf("1 record %s create no_before=true %s", created.RecordID, versionID),
		fmt.Sprintf("2 record %s reuse no_before=true %s", created.RecordID, versionID),
	}
	if fmt.Sprint(mutations) != fmt.Sprint(wantMutations) {
		t.Fatalf("Party import mutations:\n got %v\nwant %v", mutations, wantMutations)
	}

	var liveRevisions int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM record_revisions WHERE record_id = $1`, created.RecordID).Scan(&liveRevisions); err != nil {
		t.Fatalf("count Party live revisions: %v", err)
	}
	if liveRevisions != 1 {
		t.Fatalf("Party live revisions = %d, want 1 for the create only", liveRevisions)
	}
	// The routine's unit test pins the ordinal; here the create is the change
	// set's only record_changed intent.
	collaborationsupport.RequireIntentCount(t, tx, collaborationsupport.IntentSelector{
		EventFamily: "record_changed", SourceChangeSetID: changeSetID.String(),
	}, 1)
	if got := collaborationsupport.OrderedRecordChangeIntentRecordIDs(t, tx, changeSetID.String()); len(got) != 1 || got[0] != created.RecordID.String() {
		t.Fatalf("record_changed intents name %v, want only %s", got, created.RecordID)
	}
}
