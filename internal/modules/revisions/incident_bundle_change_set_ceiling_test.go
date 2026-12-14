package revisions_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/testutil/portabilitysupport"
)

// TestRevisionsIncidentBundleChangeSetCeiling_Integration covers Core 04
// AC-670 at the Revisions participant: a bundle whose retained change set is
// reversible and above the Core 02 REQ-02-277 ceiling fails before anything
// is written with reason reversible_change_set_limit_exceeded, whatever
// source the change set carries: a bundle's rollback label is not evidence of
// what the change set reverses. One at the ceiling imports under either
// source.
func TestRevisionsIncidentBundleChangeSetCeiling_Integration(t *testing.T) {
	h := newRevisionsPortabilityHarness(t, "change-set-ceiling")
	// The retained change set sorts after the harness's creation, so the
	// bundle keeps its change sets and mutations in identity order.
	retained := "ffffffff-ffff-4fff-bfff-ffffffffffff"
	bundle := func(t *testing.T, source string, tags int) portabilitysupport.MapBundle {
		t.Helper()
		bundle := h.validBundle(t)
		changeSets := decodePortableRows(t, bundle[revisionsTestChangeSetsPath])
		second := clonePortableRow(t, changeSets[0])
		second["change_set_id"], second["source"], second["history_order"] = retained, source, 2
		bundle[revisionsTestChangeSetsPath] = encodePortableRows(t, append(changeSets, second))
		mutations := decodePortableRows(t, bundle[revisionsTestMutationsPath])
		for index := range tags {
			tagID := uuid.New()
			mutations = append(mutations, map[string]any{
				"change_set_id": retained, "sequence_no": index + 1,
				"target_kind": "record_tag", "target_id": "record_tag:" + h.recordID.String() + ":" + tagID.String(),
				"operation_kind": "create", "before_version_id": nil, "after_version_id": nil,
				"before_value": nil, "after_value": canonicalPortableTagValue(h, tagID),
			})
		}
		bundle[revisionsTestMutationsPath] = encodePortableRows(t, mutations)
		return bundle
	}

	// imported applies and validates the bundle in a transaction it rolls back,
	// and counts the retained change set's mutations.
	imported := func(t *testing.T, bundle portabilitysupport.MapBundle) int {
		t.Helper()
		input := h.freshImportContext()
		prepared, err := h.port.PrepareImport(context.Background(), bundle, input)
		if err != nil {
			t.Fatalf("prepare = %v", err)
		}
		tx, err := h.db.BeginTx(context.Background(), pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(context.Background()) }()
		if err := h.port.ApplyImportTx(context.Background(), tx, prepared, input); err != nil {
			t.Fatalf("apply = %v", err)
		}
		if err := h.port.ValidateImportTx(context.Background(), tx, prepared, input); err != nil {
			t.Fatalf("validate = %v", err)
		}
		var count int
		if err := tx.QueryRow(context.Background(), `SELECT count(*) FROM change_set_mutations WHERE change_set_id = $1::uuid`, retained).Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}

	for _, source := range []string{"workbook.bulk_mutations", "rollback"} {
		t.Run("one mutation above the ceiling: "+source, func(t *testing.T) {
			err := h.applyAndValidate(t, bundle(t, source, revisions.MaxReversibleChangeSetMutations+1))
			var failure *incidentportability.VerificationFailure
			if !errors.As(err, &failure) || failure.ReasonCode != "reversible_change_set_limit_exceeded" {
				t.Fatalf("import = %v", err)
			}
		})
		t.Run("at the ceiling: "+source, func(t *testing.T) {
			if count := imported(t, bundle(t, source, revisions.MaxReversibleChangeSetMutations)); count != revisions.MaxReversibleChangeSetMutations {
				t.Fatalf("imported %d retained mutations; want %d", count, revisions.MaxReversibleChangeSetMutations)
			}
		})
	}
}
