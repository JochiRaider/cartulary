package timeline_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/mutationpolicy"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
)

// TestBatchChangeSetCeilingRefusesTheBatch_Integration covers Core 02
// REQ-02-277 for Timeline explicit bulk mutation and clipboard paste. No
// admitted request reaches the ceiling, so the test drives the owner batch
// store directly (46-A): 500 targets whose tag cell carries 41 actions each
// make 20,500 mutations. The batch fails with the Revisions error and leaves
// no mutation, projection, history, idempotency or collaboration effect.
func TestBatchChangeSetCeilingRefusesTheBatch_Integration(t *testing.T) {
	harness := storetest.StartStore(t, "timeline-change-set-ceiling")
	store, actor, incidentID := newStoreFixture(t, harness, "ceiling", "txn-timeline-ceiling-incident")
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	targets := make([]timeline.OwnerBatchTargetV1, 0, mutationpolicy.MaxOwnerBatchTargets)
	for index := range mutationpolicy.MaxOwnerBatchTargets {
		created := createTimelineSummaryRow(t, store, actor, incidentID, fmt.Sprintf("txn-ceiling-row-%d", index), fmt.Sprintf("Ceiling row %d", index), now)
		targets = append(targets, timeline.OwnerBatchTargetV1{Kind: "record", RecordID: created.RecordID, BaseRowVersion: created.RowVersion})
	}
	const tagsPerRow = 41
	if mutationpolicy.MaxOwnerBatchTargets*tagsPerRow <= revisions.MaxReversibleChangeSetMutations || tagsPerRow > mutationpolicy.MaxCollectionActions {
		t.Fatal("the batch does not exceed the mutation ceiling within the per-field action limit")
	}
	effects := func(t *testing.T, clientTxnID string) string {
		t.Helper()
		var snapshot string
		if err := harness.DB.QueryRow(context.Background(), `SELECT jsonb_build_object(
 'change_sets', (SELECT count(*) FROM change_sets WHERE incident_id=$1),
 'mutations', (SELECT count(*) FROM change_set_mutations m JOIN change_sets c USING (change_set_id) WHERE c.incident_id=$1),
 'revisions', (SELECT count(*) FROM record_revisions v JOIN records r USING (record_id) WHERE r.incident_id=$1),
 'row_versions', (SELECT sum(row_version) FROM records WHERE incident_id=$1),
 'projection_versions', (SELECT sum(row_version) FROM timeline_grid_projection WHERE incident_id=$1),
 'tags', (SELECT count(*) FROM record_tags WHERE incident_id=$1),
 'receipts', (SELECT count(*) FROM route_idempotency WHERE client_txn_id=$2))::text`, incidentID, clientTxnID).Scan(&snapshot); err != nil {
			t.Fatal(err)
		}
		return snapshot
	}
	for _, operation := range []string{timeline.OwnerBatchOperationMultiRowTagAssignmentV1, timeline.OwnerBatchOperationClipboardPasteV1} {
		t.Run(operation, func(t *testing.T) {
			clientTxnID := "txn-ceiling-" + operation
			before := effects(t, clientTxnID)
			published := collaborationsupport.SnapshotPublicationState(t, harness.DB, incidentID)
			_, err := timeline.ApplyTagBatchBeyondAdmissionForTest(store.facade, t.Context(), actor, incidentID, operation, clientTxnID, targets, tagsPerRow, now.Add(time.Hour))
			if !errors.Is(err, revisions.ErrReversibleChangeSetLimitExceeded) {
				t.Fatalf("batch = %v", err)
			}
			if after := effects(t, clientTxnID); after != before {
				t.Fatalf("the refused batch left effects: before %s, after %s", before, after)
			}
			if !maps.Equal(collaborationsupport.SnapshotPublicationState(t, harness.DB, incidentID), published) {
				t.Fatal("the refused batch left a collaboration publication")
			}
		})
	}
}
