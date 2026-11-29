package timeline_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/app/timelineassembly"
	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents"
	incidentstoretest "github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	timelineadmission "github.com/JochiRaider/cartulary/internal/modules/timeline/admission"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport/asserttest"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport/fakeports"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/dbassert"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

func TestCreateCommitsAndAssignsIdentity_Unit(t *testing.T) {
	harness := storetest.StartStore(t, "timeline_mutation-u-3-01")
	store, actor, incidentID := newStoreFixture(t, harness, "U301", "txn-timeline_mutation-u-3-01-incident")

	summary := "First capture"
	request := timeline.CreateRequest{
		ClientTxnID:          "txn-timeline_mutation-u-3-01-row",
		ActivitySynopsisText: &summary,
	}
	result, err := store.CreateRow(context.Background(), actor, incidentID, request, timelineadmission.CreateRequestHash(request), "req-timeline_mutation-u-3-01-row", BaseTime())
	if err != nil {
		t.Fatalf("create row: %v", err)
	}

	if result.StatusCode != http.StatusCreated {
		t.Fatalf("unexpected status code: got %d want %d", result.StatusCode, http.StatusCreated)
	}
	if result.RecordID == uuid.Nil || result.ChangeSetID == uuid.Nil {
		t.Fatalf("expected committed record and change set identifiers, got %#v", result)
	}
	if result.RowVersion != 1 {
		t.Fatalf("expected row_version=1, got %d", result.RowVersion)
	}

	row := result.Payload["row"].(map[string]any)
	if row["record_id"] != result.RecordID.String() || row["row_version"] != int64(1) {
		t.Fatalf("unexpected create payload row: %#v", row)
	}
	if row["cells"].(map[string]any)["timeline.activity_synopsis_text"].(map[string]any)["value"] != summary {
		t.Fatalf("expected committed summary in payload row, got %#v", row)
	}

	if got := dbassert.CountPostgres(t, harness.DB, `SELECT COUNT(*) FROM timeline_events WHERE record_id = $1`, result.RecordID); got != 1 {
		t.Fatalf("expected one durable timeline row, got %d", got)
	}
	revisionsupport.RequireOneRecordChangeIntentPerRevisionPostgres(t, harness.DB, result.ChangeSetID.String())
	projection := asserttest.LookupProjectionRow(t, asserttest.PostgresDatabase(harness.DB), result.RecordID.String())
	if projection.RowVersion != 1 || projection.CaptureState != "rough" {
		t.Fatalf("unexpected projection row after create: %#v", projection)
	}
}

func TestInitialCreateState_Unit(t *testing.T) {
	harness := storetest.StartStore(t, "timeline_mutation-u-3-02")
	store, actor, incidentID := newStoreFixture(t, harness, "U302", "txn-timeline_mutation-u-3-02-incident")

	summary := "Rough capture"
	request := timeline.CreateRequest{
		ClientTxnID:          "txn-timeline_mutation-u-3-02-row",
		ActivitySynopsisText: &summary,
	}
	result, err := store.CreateRow(context.Background(), actor, incidentID, request, timelineadmission.CreateRequestHash(request), "req-timeline_mutation-u-3-02-row", BaseTime())
	if err != nil {
		t.Fatalf("create row: %v", err)
	}

	row := result.Payload["row"].(map[string]any)
	if got := row["cells"].(map[string]any)["timeline.capture_state"].(map[string]any)["value"]; got != "rough" {
		t.Fatalf("expected create payload capture_state rough, got %#v", row)
	}
	if result.RowVersion != 1 || result.Row.CaptureState != "rough" || result.Row.ReplacementRecordID != nil {
		t.Fatalf("unexpected source state after create: %#v", result)
	}
}

func TestCaptureStateLifecycle_Unit(t *testing.T) {
	harness := storetest.StartStore(t, "timeline_mutation-u-3-03")
	store, actor, incidentID := newStoreFixture(t, harness, "U303", "txn-timeline_mutation-u-3-03-incident")

	roughRow := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-03-rough", "rough row", BaseTime())
	roughReview := timeline.ActionRequest{
		BaseRowVersion: 1,
		ClientTxnID:    "txn-timeline_mutation-u-3-03-review-rough",
	}
	reviewedRough, err := store.MarkReviewed(context.Background(), actor, roughRow.RecordID, roughReview, timelineadmission.ActionRequestHash(roughReview.BaseRowVersion, roughReview.ClientTxnID, roughReview.Reason, nil), "req-timeline_mutation-u-3-03-review-rough", BaseTime().Add(time.Minute))
	if err != nil {
		t.Fatalf("mark rough row reviewed: %v", err)
	}
	if reviewedRough.Payload["capture_state"] != "reviewed" || reviewedRough.RowVersion != 2 {
		t.Fatalf("unexpected reviewed rough payload: %#v", reviewedRough.Payload)
	}

	enrichedRow := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-03-enriched", "enriched row", BaseTime().Add(2*time.Minute))
	patch := timeline.PatchRequest{
		ViewSchemaID:   timeline.TimelineViewSchemaID,
		BaseRowVersion: 1,
		ClientTxnID:    "txn-timeline_mutation-u-3-03-patch",
		CanonicalChange: []timeline.PatchChange{
			{FieldKey: "timeline.raw_activity_text", TextValue: storeStringPtr("material edit")},
		},
	}
	patched, err := store.PatchRow(context.Background(), actor, enrichedRow.RecordID, patch, timelineadmission.PatchRequestHash(patch), "req-timeline_mutation-u-3-03-patch", BaseTime().Add(3*time.Minute))
	if err != nil {
		t.Fatalf("patch rough row: %v", err)
	}
	if got := patched.Payload["row"].(map[string]any)["cells"].(map[string]any)["timeline.capture_state"].(map[string]any)["value"]; got != "enriched" {
		t.Fatalf("expected rough -> enriched patch transition, got %#v", patched.Payload)
	}

	enrichedReview := timeline.ActionRequest{
		BaseRowVersion: patched.RowVersion,
		ClientTxnID:    "txn-timeline_mutation-u-3-03-review-enriched",
	}
	reviewedEnriched, err := store.MarkReviewed(context.Background(), actor, enrichedRow.RecordID, enrichedReview, timelineadmission.ActionRequestHash(enrichedReview.BaseRowVersion, enrichedReview.ClientTxnID, enrichedReview.Reason, nil), "req-timeline_mutation-u-3-03-review-enriched", BaseTime().Add(4*time.Minute))
	if err != nil {
		t.Fatalf("mark enriched row reviewed: %v", err)
	}
	if reviewedEnriched.Payload["capture_state"] != "reviewed" || reviewedEnriched.RowVersion != 3 {
		t.Fatalf("unexpected reviewed enriched payload: %#v", reviewedEnriched.Payload)
	}
}

func TestReviewedDemotionAndSupersedeTerminality_Unit(t *testing.T) {
	harness := storetest.StartStore(t, "timeline_mutation-u-3-04")
	store, actor, incidentID := newStoreFixture(t, harness, "U304", "txn-timeline_mutation-u-3-04-incident")

	row := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-04-row", "lifecycle row", BaseTime())
	review := timeline.ActionRequest{
		BaseRowVersion: 1,
		ClientTxnID:    "txn-timeline_mutation-u-3-04-review",
	}
	reviewed, err := store.MarkReviewed(context.Background(), actor, row.RecordID, review, timelineadmission.ActionRequestHash(review.BaseRowVersion, review.ClientTxnID, review.Reason, nil), "req-timeline_mutation-u-3-04-review", BaseTime().Add(time.Minute))
	if err != nil {
		t.Fatalf("mark reviewed: %v", err)
	}
	if reviewed.Payload["capture_state"] != "reviewed" {
		t.Fatalf("expected reviewed state, got %#v", reviewed.Payload)
	}

	demotionPatch := timeline.PatchRequest{
		ViewSchemaID:   timeline.TimelineViewSchemaID,
		BaseRowVersion: reviewed.RowVersion,
		ClientTxnID:    "txn-timeline_mutation-u-3-04-demote",
		CanonicalChange: []timeline.PatchChange{
			{FieldKey: "timeline.activity_synopsis_text", TextValue: storeStringPtr("demoted after edit")},
		},
	}
	demoted, err := store.PatchRow(context.Background(), actor, row.RecordID, demotionPatch, timelineadmission.PatchRequestHash(demotionPatch), "req-timeline_mutation-u-3-04-demote", BaseTime().Add(2*time.Minute))
	if err != nil {
		t.Fatalf("patch reviewed row: %v", err)
	}
	if got := demoted.Payload["row"].(map[string]any)["cells"].(map[string]any)["timeline.capture_state"].(map[string]any)["value"]; got != "enriched" {
		t.Fatalf("expected reviewed row demotion to enriched, got %#v", demoted.Payload)
	}

	reviewAgain := timeline.ActionRequest{
		BaseRowVersion: demoted.RowVersion,
		ClientTxnID:    "txn-timeline_mutation-u-3-04-review-again",
	}
	reviewedAgain, err := store.MarkReviewed(context.Background(), actor, row.RecordID, reviewAgain, timelineadmission.ActionRequestHash(reviewAgain.BaseRowVersion, reviewAgain.ClientTxnID, reviewAgain.Reason, nil), "req-timeline_mutation-u-3-04-review-again", BaseTime().Add(3*time.Minute))
	if err != nil {
		t.Fatalf("mark reviewed again: %v", err)
	}

	tagOnlyPatch := timeline.PatchRequest{
		ViewSchemaID:   timeline.TimelineViewSchemaID,
		BaseRowVersion: reviewedAgain.RowVersion,
		ClientTxnID:    "txn-timeline_mutation-u-3-04-tag-only",
		CanonicalChange: []timeline.PatchChange{
			{
				FieldKey: "timeline.tags",
				ActionPayload: &timeline.CollectionActionPayload{Actions: []timeline.CollectionAction{
					{Op: "add_tag", RawText: "Needs Review", NormalizedText: "needs-review"},
				}},
			},
		},
	}
	tagged, err := store.PatchRow(context.Background(), actor, row.RecordID, tagOnlyPatch, timelineadmission.PatchRequestHash(tagOnlyPatch), "req-timeline_mutation-u-3-04-tag-only", BaseTime().Add(4*time.Minute))
	if err != nil {
		t.Fatalf("patch reviewed row with tag only: %v", err)
	}
	if got := tagged.Payload["row"].(map[string]any)["cells"].(map[string]any)["timeline.capture_state"].(map[string]any)["value"]; got != "reviewed" {
		t.Fatalf("expected tag-only patch to preserve reviewed state, got %#v", tagged.Payload)
	}

	replacement := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-04-replacement", "replacement row", BaseTime().Add(5*time.Minute))
	supersede := timeline.SupersedeRequest{
		BaseRowVersion:      tagged.RowVersion,
		ClientTxnID:         "txn-timeline_mutation-u-3-04-supersede",
		Reason:              "superseded by a better row",
		ReplacementRecordID: &replacement.RecordID,
	}
	superseded, err := store.Supersede(context.Background(), actor, row.RecordID, supersede, timelineadmission.ActionRequestHash(supersede.BaseRowVersion, supersede.ClientTxnID, &supersede.Reason, supersede.ReplacementRecordID), "req-timeline_mutation-u-3-04-supersede", BaseTime().Add(6*time.Minute))
	if err != nil {
		t.Fatalf("supersede row: %v", err)
	}
	if superseded.Payload["capture_state"] != "superseded" {
		t.Fatalf("expected superseded action payload, got %#v", superseded.Payload)
	}

	patchAfterSupersede := timeline.PatchRequest{
		ViewSchemaID:   timeline.TimelineViewSchemaID,
		BaseRowVersion: superseded.RowVersion,
		ClientTxnID:    "txn-timeline_mutation-u-3-04-after-supersede",
		CanonicalChange: []timeline.PatchChange{
			{FieldKey: "timeline.raw_activity_text", TextValue: storeStringPtr("blocked")},
		},
	}
	if _, err := store.PatchRow(context.Background(), actor, row.RecordID, patchAfterSupersede, timelineadmission.PatchRequestHash(patchAfterSupersede), "req-timeline_mutation-u-3-04-after-supersede", BaseTime().Add(7*time.Minute)); !errors.Is(err, timeline.ErrIllegalTransition) {
		t.Fatalf("expected superseded rows to reject ordinary patch semantics, got %v", err)
	}
}

func TestPatchReplayStability_Unit(t *testing.T) {
	harness := storetest.StartStore(t, "timeline_mutation-u-3-07")
	store, actor, incidentID := newStoreFixture(t, harness, "U307", "txn-timeline_mutation-u-3-07-incident")

	row := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-07-row", "replay row", BaseTime())
	patch := timeline.PatchRequest{
		ViewSchemaID:   timeline.TimelineViewSchemaID,
		BaseRowVersion: 1,
		ClientTxnID:    "txn-timeline_mutation-u-3-07-patch",
		CanonicalChange: []timeline.PatchChange{
			{FieldKey: "timeline.raw_activity_text", TextValue: storeStringPtr("details")},
			{FieldKey: "timeline.activity_synopsis_text", TextValue: storeStringPtr("summary")},
		},
	}
	first, err := store.PatchRow(context.Background(), actor, row.RecordID, patch, timelineadmission.PatchRequestHash(patch), "req-timeline_mutation-u-3-07-patch", BaseTime().Add(time.Minute))
	if err != nil {
		t.Fatalf("initial patch: %v", err)
	}
	revisionsupport.RequireOneRecordChangeIntentPerRevisionPostgres(t, harness.DB, first.ChangeSetID.String())
	beforeReplay := asserttest.SnapshotCounters(t, asserttest.PostgresDatabase(harness.DB), incidentID.String(), row.RecordID.String())

	replay, err := store.PatchRow(context.Background(), actor, row.RecordID, patch, timelineadmission.PatchRequestHash(patch), "req-timeline_mutation-u-3-07-patch-replay", BaseTime().Add(2*time.Minute))
	if err != nil {
		t.Fatalf("replay patch: %v", err)
	}
	if !replay.Replayed || replay.StatusCode != http.StatusOK || replay.Payload["change_set_id"] != first.Payload["change_set_id"] {
		t.Fatalf("expected replay to return original committed payload, got %#v", replay)
	}
	afterReplay := asserttest.SnapshotCounters(t, asserttest.PostgresDatabase(harness.DB), incidentID.String(), row.RecordID.String())
	if beforeReplay != afterReplay {
		t.Fatalf("replay must not create additional history rows: before=%#v after=%#v", beforeReplay, afterReplay)
	}
	revisionsupport.RequireOneRecordChangeIntentPerRevisionPostgres(t, harness.DB, first.ChangeSetID.String())

	divergent := patch
	divergent.CanonicalChange = []timeline.PatchChange{
		{FieldKey: "timeline.activity_synopsis_text", TextValue: storeStringPtr("different")},
	}
	if _, err := store.PatchRow(context.Background(), actor, row.RecordID, divergent, timelineadmission.PatchRequestHash(divergent), "req-timeline_mutation-u-3-07-divergent", BaseTime().Add(3*time.Minute)); !errors.Is(err, authn.ErrClientTxnConflict) {
		t.Fatalf("expected divergent replay conflict, got %v", err)
	}
}

func TestPatchFieldLevelConcurrency_Unit(t *testing.T) {
	t.Run("stale different-field patch rebases onto current row", func(t *testing.T) {
		harness := storetest.StartStore(t, "timeline_mutation-u-3-11-rebase")
		store, actor, incidentID := newStoreFixture(t, harness, "U311R", "txn-timeline_mutation-u-3-11-rebase-incident")

		row := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-11-rebase-row", "base summary", BaseTime())
		serverPatch := timeline.PatchRequest{
			ViewSchemaID:   timeline.TimelineViewSchemaID,
			BaseRowVersion: row.RowVersion,
			ClientTxnID:    "txn-timeline_mutation-u-3-11-rebase-server",
			CanonicalChange: []timeline.PatchChange{
				{FieldKey: "timeline.activity_synopsis_text", TextValue: storeStringPtr("server summary")},
			},
		}
		serverResult, err := store.PatchRow(context.Background(), actor, row.RecordID, serverPatch, timelineadmission.PatchRequestHash(serverPatch), "req-timeline_mutation-u-3-11-rebase-server", BaseTime().Add(time.Minute))
		if err != nil {
			t.Fatalf("server patch: %v", err)
		}

		stalePatch := timeline.PatchRequest{
			ViewSchemaID:   timeline.TimelineViewSchemaID,
			BaseRowVersion: row.RowVersion,
			ClientTxnID:    "txn-timeline_mutation-u-3-11-rebase-client",
			CanonicalChange: []timeline.PatchChange{
				{FieldKey: "timeline.raw_activity_text", TextValue: storeStringPtr("client details")},
			},
		}
		rebased, err := store.PatchRow(context.Background(), actor, row.RecordID, stalePatch, timelineadmission.PatchRequestHash(stalePatch), "req-timeline_mutation-u-3-11-rebase-client", BaseTime().Add(2*time.Minute))
		if err != nil {
			t.Fatalf("stale different-field patch should rebase: %v", err)
		}
		if rebased.RowVersion != serverResult.RowVersion+1 {
			t.Fatalf("expected rebased patch to advance once from current version, got %d after %d", rebased.RowVersion, serverResult.RowVersion)
		}
		cells := rebased.Payload["row"].(map[string]any)["cells"].(map[string]any)
		if got := cells["timeline.activity_synopsis_text"].(map[string]any)["value"]; got != "server summary" {
			t.Fatalf("expected rebased row to preserve server summary, got %#v", cells["timeline.activity_synopsis_text"])
		}
		if got := cells["timeline.raw_activity_text"].(map[string]any)["value"]; got != "client details" {
			t.Fatalf("expected rebased row to include client details, got %#v", cells["timeline.raw_activity_text"])
		}
	})

	t.Run("stale same-field text patch returns conflict payload without writes", func(t *testing.T) {
		harness := storetest.StartStore(t, "timeline_mutation-u-3-11-text-conflict")
		store, actor, incidentID := newStoreFixture(t, harness, "U311T", "txn-timeline_mutation-u-3-11-text-conflict-incident")

		row := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-11-text-conflict-row", "base summary", BaseTime())
		serverPatch := timeline.PatchRequest{
			ViewSchemaID:   timeline.TimelineViewSchemaID,
			BaseRowVersion: row.RowVersion,
			ClientTxnID:    "txn-timeline_mutation-u-3-11-text-conflict-server",
			CanonicalChange: []timeline.PatchChange{
				{FieldKey: "timeline.activity_synopsis_text", TextValue: storeStringPtr("server summary")},
			},
		}
		serverResult, err := store.PatchRow(context.Background(), actor, row.RecordID, serverPatch, timelineadmission.PatchRequestHash(serverPatch), "req-timeline_mutation-u-3-11-text-conflict-server", BaseTime().Add(time.Minute))
		if err != nil {
			t.Fatalf("server patch: %v", err)
		}
		beforeConflict := asserttest.SnapshotCounters(t, asserttest.PostgresDatabase(harness.DB), incidentID.String(), row.RecordID.String())

		stalePatch := timeline.PatchRequest{
			ViewSchemaID:   timeline.TimelineViewSchemaID,
			BaseRowVersion: row.RowVersion,
			ClientTxnID:    "txn-timeline_mutation-u-3-11-text-conflict-client",
			CanonicalChange: []timeline.PatchChange{
				{FieldKey: "timeline.activity_synopsis_text", TextValue: storeStringPtr("client summary")},
			},
		}
		_, err = store.PatchRow(context.Background(), actor, row.RecordID, stalePatch, timelineadmission.PatchRequestHash(stalePatch), "req-timeline_mutation-u-3-11-text-conflict-client", BaseTime().Add(2*time.Minute))
		var conflict *timeline.SameFieldConflictError
		if !errors.As(err, &conflict) {
			t.Fatalf("expected same-field conflict, got %v", err)
		}
		if conflict.Conflict.RecordID != row.RecordID ||
			conflict.Conflict.FieldKey != "timeline.activity_synopsis_text" ||
			conflict.Conflict.ConflictResolutionClass != "text_compare_merge" ||
			!conflict.Conflict.BaseValue.Present || conflict.Conflict.BaseValue.Value != "base summary" ||
			conflict.Conflict.ServerValue != "server summary" ||
			conflict.Conflict.ClientValue != "client summary" ||
			conflict.Conflict.ServerUpdatedBy != actor.ID {
			t.Fatalf("unexpected same-field conflict payload: %#v", conflict.Conflict)
		}
		if conflict.Conflict.BaseRowVersion != row.RowVersion || conflict.Conflict.CurrentRowVersion != serverResult.RowVersion || conflict.Conflict.ConflictToken == "" {
			t.Fatalf("missing same-field conflict version/token fields: %#v", conflict.Conflict)
		}
		afterConflict := asserttest.SnapshotCounters(t, asserttest.PostgresDatabase(harness.DB), incidentID.String(), row.RecordID.String())
		if beforeConflict != afterConflict {
			t.Fatalf("same-field conflict must not create writes: before=%#v after=%#v", beforeConflict, afterConflict)
		}
		if got := dbassert.CountPostgres(t, harness.DB, `
SELECT COUNT(*)
  FROM route_idempotency
 WHERE route_key = 'timeline.records.patch'
   AND actor_user_id::text = $1
   AND scope_key = $2
   AND client_txn_id = $3
`, actor.ID.String(), row.RecordID.String(), stalePatch.ClientTxnID); got != 0 {
			t.Fatalf("same-field conflict must not persist idempotency row, got %d", got)
		}
	})

	t.Run("stale same-field collection patch reports collection values", func(t *testing.T) {
		harness := storetest.StartStore(t, "timeline_mutation-u-3-11-collection-conflict")
		store, actor, incidentID := newStoreFixture(t, harness, "U311C", "txn-timeline_mutation-u-3-11-collection-conflict-incident")

		row := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-11-collection-conflict-row", "collection row", BaseTime())
		serverPatch := decodeStorePatchRequest(t, `{
			"view_schema_id": "cartulary.view.timeline.v2",
			"base_row_version": 1,
			"client_txn_id": "txn-timeline_mutation-u-3-11-collection-conflict-server",
			"changes": [
				{
					"field_key": "timeline.host_refs",
					"action_payload": {
						"kind": "collection_actions_v1",
						"actions": [{ "op": "add_token", "raw_text": "Server Host" }]
					}
				}
			]
		}`)
		serverResult, err := store.PatchRow(context.Background(), actor, row.RecordID, serverPatch, timelineadmission.PatchRequestHash(serverPatch), "req-timeline_mutation-u-3-11-collection-conflict-server", BaseTime().Add(time.Minute))
		if err != nil {
			t.Fatalf("server collection patch: %v", err)
		}

		stalePatch := decodeStorePatchRequest(t, `{
			"view_schema_id": "cartulary.view.timeline.v2",
			"base_row_version": 1,
			"client_txn_id": "txn-timeline_mutation-u-3-11-collection-conflict-client",
			"changes": [
				{
					"field_key": "timeline.host_refs",
					"action_payload": {
						"kind": "collection_actions_v1",
						"actions": [{ "op": "add_token", "raw_text": "Client Host" }]
					}
				}
			]
		}`)
		_, err = store.PatchRow(context.Background(), actor, row.RecordID, stalePatch, timelineadmission.PatchRequestHash(stalePatch), "req-timeline_mutation-u-3-11-collection-conflict-client", BaseTime().Add(2*time.Minute))
		var conflict *timeline.SameFieldConflictError
		if !errors.As(err, &conflict) {
			t.Fatalf("expected collection same-field conflict, got %v", err)
		}
		if conflict.Conflict.FieldKey != "timeline.host_refs" ||
			conflict.Conflict.ConflictResolutionClass != "collection_review" ||
			conflict.Conflict.BaseRowVersion != row.RowVersion ||
			conflict.Conflict.CurrentRowVersion != serverResult.RowVersion {
			t.Fatalf("unexpected collection conflict metadata: %#v", conflict.Conflict)
		}
		if !conflict.Conflict.BaseValue.Present {
			t.Fatal("collection conflict omitted its base value")
		}
		requireCollectionConflictValue(t, conflict.Conflict.BaseValue.Value, "")
		requireCollectionConflictValue(t, conflict.Conflict.ServerValue, "Server Host")
		requireCollectionConflictValue(t, conflict.Conflict.ClientValue, "Client Host")
	})

	t.Run("stale same-field tag patch reports canonical client tag refs", func(t *testing.T) {
		harness := storetest.StartStore(t, "timeline_mutation-u-3-11-tag-conflict")
		store, actor, incidentID := newStoreFixture(t, harness, "U311TG", "txn-timeline_mutation-u-3-11-tag-conflict-incident")

		row := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-11-tag-conflict-row", "tag conflict row", BaseTime())
		serverPatch := decodeStorePatchRequest(t, `{
			"view_schema_id": "cartulary.view.timeline.v2",
			"base_row_version": 1,
			"client_txn_id": "txn-timeline_mutation-u-3-11-tag-conflict-server",
			"changes": [
				{
					"field_key": "timeline.tags",
					"action_payload": {
						"kind": "collection_actions_v1",
						"actions": [{ "op": "add_tag", "tag_name": "server-tag" }]
					}
				}
			]
		}`)
		serverResult, err := store.PatchRow(context.Background(), actor, row.RecordID, serverPatch, timelineadmission.PatchRequestHash(serverPatch), "req-timeline_mutation-u-3-11-tag-conflict-server", BaseTime().Add(time.Minute))
		if err != nil {
			t.Fatalf("server tag patch: %v", err)
		}

		stalePatch := decodeStorePatchRequest(t, `{
			"view_schema_id": "cartulary.view.timeline.v2",
			"base_row_version": 1,
			"client_txn_id": "txn-timeline_mutation-u-3-11-tag-conflict-client",
			"changes": [
				{
					"field_key": "timeline.tags",
					"action_payload": {
						"kind": "collection_actions_v1",
						"actions": [{ "op": "add_tag", "tag_name": "client-tag" }]
					}
				}
			]
		}`)
		_, err = store.PatchRow(context.Background(), actor, row.RecordID, stalePatch, timelineadmission.PatchRequestHash(stalePatch), "req-timeline_mutation-u-3-11-tag-conflict-client", BaseTime().Add(2*time.Minute))
		var conflict *timeline.SameFieldConflictError
		if !errors.As(err, &conflict) {
			t.Fatalf("expected tag same-field conflict, got %v", err)
		}
		if conflict.Conflict.FieldKey != "timeline.tags" ||
			conflict.Conflict.ConflictResolutionClass != "collection_review" ||
			conflict.Conflict.BaseRowVersion != row.RowVersion ||
			conflict.Conflict.CurrentRowVersion != serverResult.RowVersion {
			t.Fatalf("unexpected tag conflict metadata: %#v", conflict.Conflict)
		}
		if !conflict.Conflict.BaseValue.Present {
			t.Fatal("tag conflict omitted its base value")
		}
		requireCollectionConflictValue(t, conflict.Conflict.BaseValue.Value, "")
		requireTagConflictItem(t, conflict.Conflict.ServerValue, row.RecordID, "server-tag")
		requireTagConflictItem(t, conflict.Conflict.ClientValue, row.RecordID, "client-tag")
	})

	t.Run("stale patch after lifecycle-only change applies against current lifecycle", func(t *testing.T) {
		harness := storetest.StartStore(t, "timeline_mutation-u-3-11-lifecycle-rebase")
		store, actor, incidentID := newStoreFixture(t, harness, "U311L", "txn-timeline_mutation-u-3-11-lifecycle-rebase-incident")

		row := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-11-lifecycle-rebase-row", "lifecycle row", BaseTime())
		review := timeline.ActionRequest{
			BaseRowVersion: row.RowVersion,
			ClientTxnID:    "txn-timeline_mutation-u-3-11-lifecycle-rebase-review",
		}
		reviewed, err := store.MarkReviewed(context.Background(), actor, row.RecordID, review, timelineadmission.ActionRequestHash(review.BaseRowVersion, review.ClientTxnID, review.Reason, nil), "req-timeline_mutation-u-3-11-lifecycle-rebase-review", BaseTime().Add(time.Minute))
		if err != nil {
			t.Fatalf("mark reviewed: %v", err)
		}

		stalePatch := timeline.PatchRequest{
			ViewSchemaID:   timeline.TimelineViewSchemaID,
			BaseRowVersion: row.RowVersion,
			ClientTxnID:    "txn-timeline_mutation-u-3-11-lifecycle-rebase-patch",
			CanonicalChange: []timeline.PatchChange{
				{FieldKey: "timeline.raw_activity_text", TextValue: storeStringPtr("stale lifecycle edit")},
			},
		}
		rebased, err := store.PatchRow(context.Background(), actor, row.RecordID, stalePatch, timelineadmission.PatchRequestHash(stalePatch), "req-timeline_mutation-u-3-11-lifecycle-rebase-patch", BaseTime().Add(2*time.Minute))
		if err != nil {
			t.Fatalf("stale lifecycle-only patch should apply: %v", err)
		}
		if rebased.RowVersion != reviewed.RowVersion+1 {
			t.Fatalf("expected lifecycle rebase to advance once, got %d after %d", rebased.RowVersion, reviewed.RowVersion)
		}
		cells := rebased.Payload["row"].(map[string]any)["cells"].(map[string]any)
		if got := cells["timeline.capture_state"].(map[string]any)["value"]; got != "enriched" {
			t.Fatalf("expected patch against reviewed current state to demote to enriched, got %#v", cells["timeline.capture_state"])
		}
	})
}

func TestCreateAndPatchWriteHistory_Unit(t *testing.T) {
	harness := storetest.StartStore(t, "timeline_mutation-u-3-09")
	store, actor, incidentID := newStoreFixture(t, harness, "U309", "txn-timeline_mutation-u-3-09-incident")

	createSummary := "history row"
	createRequest := timeline.CreateRequest{
		ClientTxnID:          "txn-timeline_mutation-u-3-09-create",
		ActivitySynopsisText: &createSummary,
	}
	created, err := store.CreateRow(context.Background(), actor, incidentID, createRequest, timelineadmission.CreateRequestHash(createRequest), "req-timeline_mutation-u-3-09-create", BaseTime())
	if err != nil {
		t.Fatalf("create row: %v", err)
	}
	requireTimelineMutationRecorded(t, harness.DB, created.ChangeSetID.String(), created.RecordID.String(), actor.ID.String(), "timeline.rows.create", createRequest.ClientTxnID, 1, 1)
	asserttest.RequireTimelineRecordMutation(t, asserttest.PostgresDatabase(harness.DB), created.ChangeSetID.String(), asserttest.TimelineRecordMutationExpectation{
		SequenceNo:      1,
		RecordID:        created.RecordID.String(),
		OperationKind:   "create",
		AfterRowVersion: asserttest.RowVersion(1),
		AfterCells: map[string]any{
			"timeline.activity_synopsis_text": "history row",
			"timeline.capture_state":          "rough",
		},
	})

	patch := timeline.PatchRequest{
		ViewSchemaID:   timeline.TimelineViewSchemaID,
		BaseRowVersion: 1,
		ClientTxnID:    "txn-timeline_mutation-u-3-09-patch",
		CanonicalChange: []timeline.PatchChange{
			{FieldKey: "timeline.raw_activity_text", TextValue: storeStringPtr("patched")},
		},
	}
	patched, err := store.PatchRow(context.Background(), actor, created.RecordID, patch, timelineadmission.PatchRequestHash(patch), "req-timeline_mutation-u-3-09-patch", BaseTime().Add(time.Minute))
	if err != nil {
		t.Fatalf("patch row: %v", err)
	}
	requireTimelineMutationRecorded(t, harness.DB, patched.ChangeSetID.String(), created.RecordID.String(), actor.ID.String(), "timeline.records.patch", patch.ClientTxnID, 1, 2)
	asserttest.RequireTimelineRecordMutation(t, asserttest.PostgresDatabase(harness.DB), patched.ChangeSetID.String(), asserttest.TimelineRecordMutationExpectation{
		SequenceNo:       1,
		RecordID:         created.RecordID.String(),
		OperationKind:    "patch",
		BeforeRowVersion: asserttest.RowVersion(1),
		AfterRowVersion:  asserttest.RowVersion(2),
		BeforeCells: map[string]any{
			"timeline.raw_activity_text": nil,
			"timeline.capture_state":     "rough",
		},
		AfterCells: map[string]any{
			"timeline.raw_activity_text": "patched",
			"timeline.capture_state":     "enriched",
		},
	})

}

func TestSupersedeReplayAndRollbackCoupling_Unit(t *testing.T) {
	t.Run("illegal targets and replay stay fail-closed and single-write", func(t *testing.T) {
		harness := storetest.StartStore(t, "timeline_mutation-u-3-10")
		store, actor, incidentID := newStoreFixture(t, harness, "U310", "txn-timeline_mutation-u-3-10-incident")
		otherIncident := createIncidentInStore(t, harness, actor, "txn-timeline_mutation-u-3-10-other-incident", "IR-U310X", "Timeline timeline-storage other")

		row := createReviewedTimelineRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-10-row", "row", BaseTime())
		replacement := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-10-replacement", "replacement", BaseTime().Add(time.Minute))
		crossIncidentReplacement := createTimelineSummaryRow(t, store, actor, otherIncident.ID, "txn-timeline_mutation-u-3-10-cross", "cross", BaseTime().Add(2*time.Minute))
		supersededReplacement := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-10-superseded-replacement", "superseded replacement", BaseTime().Add(3*time.Minute))
		supersededReplacementNext := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-10-superseded-replacement-next", "replacement for superseded replacement", BaseTime().Add(4*time.Minute))
		supersedeReplacement := timeline.SupersedeRequest{
			BaseRowVersion:      supersededReplacement.RowVersion,
			ClientTxnID:         "txn-timeline_mutation-u-3-10-supersede-replacement",
			Reason:              "make replacement superseded",
			ReplacementRecordID: &supersededReplacementNext.RecordID,
		}
		if _, err := store.Supersede(context.Background(), actor, supersededReplacement.RecordID, supersedeReplacement, timelineadmission.ActionRequestHash(supersedeReplacement.BaseRowVersion, supersedeReplacement.ClientTxnID, &supersedeReplacement.Reason, supersedeReplacement.ReplacementRecordID), "req-timeline_mutation-u-3-10-supersede-replacement", BaseTime().Add(5*time.Minute)); err != nil {
			t.Fatalf("supersede replacement fixture: %v", err)
		}
		activeTarget := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-10-active-target", "target with active incoming replacement", BaseTime().Add(6*time.Minute))
		activeIncomingReplacement := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-10-active-incoming-replacement", "active incoming replacement", BaseTime().Add(7*time.Minute))
		if _, err := harness.DB.Exec(context.Background(), `
INSERT INTO record_links (incident_id, src_record_id, dst_record_id, link_type, provenance, owner_user_id, created_by_user_id)
VALUES ($1, $2, $3, 'supersedes', 'manual', $4, $4)
`, incidentID, activeIncomingReplacement.RecordID, activeTarget.RecordID, actor.ID); err != nil {
			t.Fatalf("seed active incoming supersedes link: %v", err)
		}

		self := timeline.SupersedeRequest{
			BaseRowVersion:      row.RowVersion,
			ClientTxnID:         "txn-timeline_mutation-u-3-10-self",
			Reason:              "self replacement",
			ReplacementRecordID: &row.RecordID,
		}
		requireSupersedeRejectedWithGuards(t, harness.DB, store, actor, incidentID, row.RecordID, self, "req-timeline_mutation-u-3-10-self", "reviewed", "superseded", []string{"replacement_must_differ_from_target"}, BaseTime().Add(8*time.Minute))

		crossIncident := timeline.SupersedeRequest{
			BaseRowVersion:      row.RowVersion,
			ClientTxnID:         "txn-timeline_mutation-u-3-10-cross-incident",
			Reason:              "cross incident replacement",
			ReplacementRecordID: &crossIncidentReplacement.RecordID,
		}
		requireSupersedeRejectedWithGuards(t, harness.DB, store, actor, incidentID, row.RecordID, crossIncident, "req-timeline_mutation-u-3-10-cross-incident", "reviewed", "superseded", []string{"replacement_must_be_active_in_incident"}, BaseTime().Add(9*time.Minute))

		alreadySuperseded := timeline.SupersedeRequest{
			BaseRowVersion:      row.RowVersion,
			ClientTxnID:         "txn-timeline_mutation-u-3-10-already-superseded",
			Reason:              "replacement already superseded",
			ReplacementRecordID: &supersededReplacement.RecordID,
		}
		requireSupersedeRejectedWithGuards(t, harness.DB, store, actor, incidentID, row.RecordID, alreadySuperseded, "req-timeline_mutation-u-3-10-already-superseded", "reviewed", "superseded", []string{"replacement_must_not_be_superseded"}, BaseTime().Add(10*time.Minute))

		randomReplacementID := uuid.New()
		notVisible := timeline.SupersedeRequest{
			BaseRowVersion:      row.RowVersion,
			ClientTxnID:         "txn-timeline_mutation-u-3-10-not-visible",
			Reason:              "replacement not visible",
			ReplacementRecordID: &randomReplacementID,
		}
		requireSupersedeRejectedWithGuards(t, harness.DB, store, actor, incidentID, row.RecordID, notVisible, "req-timeline_mutation-u-3-10-not-visible", "reviewed", "superseded", []string{"replacement_must_be_active_in_incident"}, BaseTime().Add(11*time.Minute))

		activeIncoming := timeline.SupersedeRequest{
			BaseRowVersion:      activeTarget.RowVersion,
			ClientTxnID:         "txn-timeline_mutation-u-3-10-active-incoming",
			Reason:              "target already replaced",
			ReplacementRecordID: &replacement.RecordID,
		}
		requireSupersedeRejectedWithGuards(t, harness.DB, store, actor, incidentID, activeTarget.RecordID, activeIncoming, "req-timeline_mutation-u-3-10-active-incoming", "rough", "superseded", []string{"target_must_not_have_active_replacement"}, BaseTime().Add(12*time.Minute))

		supersede := timeline.SupersedeRequest{
			BaseRowVersion:      row.RowVersion,
			ClientTxnID:         "txn-timeline_mutation-u-3-10-supersede",
			Reason:              "superseded by a better row",
			ReplacementRecordID: &replacement.RecordID,
		}
		first, err := store.Supersede(context.Background(), actor, row.RecordID, supersede, timelineadmission.ActionRequestHash(supersede.BaseRowVersion, supersede.ClientTxnID, &supersede.Reason, supersede.ReplacementRecordID), "req-timeline_mutation-u-3-10-supersede", BaseTime().Add(13*time.Minute))
		if err != nil {
			t.Fatalf("supersede row: %v", err)
		}
		asserttest.RequireSupersedeCoupledChangeSet(t, asserttest.PostgresDatabase(harness.DB), first.ChangeSetID.String(), row.RecordID.String(), replacement.RecordID.String(), first.RowVersion)
		if got := asserttest.CountActiveSupersedesLinks(t, asserttest.PostgresDatabase(harness.DB), incidentID.String(), replacement.RecordID.String(), row.RecordID.String()); got != 1 {
			t.Fatalf("expected one active supersedes link, got %d", got)
		}
		beforeReplay := asserttest.SnapshotCounters(t, asserttest.PostgresDatabase(harness.DB), incidentID.String(), row.RecordID.String())

		replay, err := store.Supersede(context.Background(), actor, row.RecordID, supersede, timelineadmission.ActionRequestHash(supersede.BaseRowVersion, supersede.ClientTxnID, &supersede.Reason, supersede.ReplacementRecordID), "req-timeline_mutation-u-3-10-supersede-replay", BaseTime().Add(14*time.Minute))
		if err != nil {
			t.Fatalf("replay supersede: %v", err)
		}
		if !replay.Replayed || replay.Payload["change_set_id"] != first.Payload["change_set_id"] {
			t.Fatalf("expected replay to return original committed payload, got %#v", replay)
		}
		afterReplay := asserttest.SnapshotCounters(t, asserttest.PostgresDatabase(harness.DB), incidentID.String(), row.RecordID.String())
		if beforeReplay != afterReplay {
			t.Fatalf("replay must not create additional history rows: before=%#v after=%#v", beforeReplay, afterReplay)
		}
		if got := asserttest.CountActiveSupersedesLinks(t, asserttest.PostgresDatabase(harness.DB), incidentID.String(), replacement.RecordID.String(), row.RecordID.String()); got != 1 {
			t.Fatalf("replay must keep one active supersedes link, got %d", got)
		}

		divergent := supersede
		divergent.ReplacementRecordID = &crossIncidentReplacement.RecordID
		if _, err := store.Supersede(context.Background(), actor, row.RecordID, divergent, timelineadmission.ActionRequestHash(divergent.BaseRowVersion, divergent.ClientTxnID, &divergent.Reason, divergent.ReplacementRecordID), "req-timeline_mutation-u-3-10-divergent", BaseTime().Add(15*time.Minute)); !errors.Is(err, authn.ErrClientTxnConflict) {
			t.Fatalf("expected divergent supersede replay conflict, got %v", err)
		}
	})

	t.Run("rollback removes lifecycle and replacement link together", func(t *testing.T) {
		harness := storetest.StartStore(t, "timeline_mutation-u-3-10-rollback")
		actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "timeline_mutation-U310R@example.test", DisplayName: "TimelineMutation U310R"})
		incident := createIncidentInStore(t, harness, actor, "txn-timeline_mutation-u-3-10-rollback-incident", "IR-U310R", "Timeline U310R")

		rollbackEnabled := false
		store := newEventTimelineCommandsWithProjectionFailure(t, harness.DB,
			func(workbookprojection.ProjectionMutation) error {
				if rollbackEnabled {
					return errors.New("forced rollback")
				}
				return nil
			},
		)
		row := createReviewedTimelineRow(t, store, actor, incident.ID, "txn-timeline_mutation-u-3-10-rollback-row", "row", BaseTime())
		replacement := createTimelineSummaryRow(t, store, actor, incident.ID, "txn-timeline_mutation-u-3-10-rollback-replacement", "replacement", BaseTime().Add(time.Minute))
		rollbackEnabled = true

		request := timeline.SupersedeRequest{
			BaseRowVersion:      row.RowVersion,
			ClientTxnID:         "txn-timeline_mutation-u-3-10-rollback",
			Reason:              "rollback supersede",
			ReplacementRecordID: &replacement.RecordID,
		}
		beforeRollback := asserttest.SnapshotCounters(t, asserttest.PostgresDatabase(harness.DB), incident.ID.String(), row.RecordID.String())
		if _, err := store.Supersede(context.Background(), actor, row.RecordID, request, timelineadmission.ActionRequestHash(request.BaseRowVersion, request.ClientTxnID, &request.Reason, request.ReplacementRecordID), "req-timeline_mutation-u-3-10-rollback", BaseTime().Add(2*time.Minute)); err == nil || !strings.Contains(err.Error(), "forced rollback") {
			t.Fatalf("expected forced supersede rollback, got %v", err)
		}
		afterRollback := asserttest.SnapshotCounters(t, asserttest.PostgresDatabase(harness.DB), incident.ID.String(), row.RecordID.String())
		if beforeRollback != afterRollback {
			t.Fatalf("rollback must keep counters stable, before=%+v after=%+v", beforeRollback, afterRollback)
		}

		projection := asserttest.LookupProjectionRow(t, asserttest.PostgresDatabase(harness.DB), row.RecordID.String())
		if projection.CaptureState != "reviewed" || projection.ReplacementRecordID != nil {
			t.Fatalf("rollback must preserve reviewed source projection without replacement link, got %#v", projection)
		}
		if got := asserttest.CountActiveSupersedesLinks(t, asserttest.PostgresDatabase(harness.DB), incident.ID.String(), replacement.RecordID.String(), row.RecordID.String()); got != 0 {
			t.Fatalf("rollback must not leave an active supersedes link, got %d", got)
		}
	})
}

func TestClosedIncidentWriteBarrier_Unit(t *testing.T) {
	harness := storetest.StartStore(t, "timeline_mutation-u-3-14")
	store, actor, incidentID := newStoreFixture(t, harness, "U314", "txn-timeline_mutation-u-3-14-incident")

	summary := "closed incident replay row"
	create := timeline.CreateRequest{
		ClientTxnID:          "txn-timeline_mutation-u-3-14-create",
		ActivitySynopsisText: &summary,
	}
	first, err := store.CreateRow(context.Background(), actor, incidentID, create, timelineadmission.CreateRequestHash(create), "req-timeline_mutation-u-3-14-create", BaseTime())
	if err != nil {
		t.Fatalf("create before close: %v", err)
	}
	if _, err := harness.DB.Exec(context.Background(), `
	UPDATE incidents
	   SET status = 'closed',
	       closed_at = GREATEST(created_at, clock_timestamp())
	 WHERE id = $1
`, incidentID); err != nil {
		t.Fatalf("close incident: %v", err)
	}

	schema, ok := viewschema.Lookup(timeline.TimelineViewSchemaID)
	if !ok {
		t.Fatalf("timeline schema not registered")
	}
	rows, err := store.QueryRows(context.Background(), incidentID, schema.DefaultQueryMeta())
	if err != nil {
		t.Fatalf("query closed incident timeline rows: %v", err)
	}
	if len(rows) != 1 || rows[0]["record_id"] != first.RecordID.String() {
		t.Fatalf("closed incident read should remain available, got %#v", rows)
	}

	replay, err := store.CreateRow(context.Background(), actor, incidentID, create, timelineadmission.CreateRequestHash(create), "req-timeline_mutation-u-3-14-create-replay", BaseTime().Add(2*time.Minute))
	if err != nil {
		t.Fatalf("exact replay after close: %v", err)
	}
	if !replay.Replayed || replay.RecordID != first.RecordID {
		t.Fatalf("expected exact replay to return original row before closed check, got %#v", replay)
	}

	divergentSummary := "closed incident divergent row"
	divergent := create
	divergent.ActivitySynopsisText = &divergentSummary
	if _, err := store.CreateRow(context.Background(), actor, incidentID, divergent, timelineadmission.CreateRequestHash(divergent), "req-timeline_mutation-u-3-14-create-divergent", BaseTime().Add(3*time.Minute)); !errors.Is(err, authn.ErrClientTxnConflict) {
		t.Fatalf("expected divergent replay conflict before closed check, got %v", err)
	}

	before := asserttest.SnapshotCounters(t, asserttest.PostgresDatabase(harness.DB), incidentID.String(), first.RecordID.String())
	freshSummary := "closed incident fresh row"
	fresh := timeline.CreateRequest{
		ClientTxnID:          "txn-timeline_mutation-u-3-14-create-fresh",
		ActivitySynopsisText: &freshSummary,
	}
	if _, err := store.CreateRow(context.Background(), actor, incidentID, fresh, timelineadmission.CreateRequestHash(fresh), "req-timeline_mutation-u-3-14-create-fresh", BaseTime().Add(4*time.Minute)); !errors.Is(err, timeline.ErrIncidentClosed) {
		t.Fatalf("expected fresh create to reject closed incident, got %v", err)
	}
	patch := timeline.PatchRequest{
		ViewSchemaID:   timeline.TimelineViewSchemaID,
		BaseRowVersion: first.RowVersion,
		ClientTxnID:    "txn-timeline_mutation-u-3-14-patch",
		CanonicalChange: []timeline.PatchChange{
			{FieldKey: "timeline.activity_synopsis_text", TextValue: storeStringPtr("blocked after close")},
		},
	}
	if _, err := store.PatchRow(context.Background(), actor, first.RecordID, patch, timelineadmission.PatchRequestHash(patch), "req-timeline_mutation-u-3-14-patch", BaseTime().Add(5*time.Minute)); !errors.Is(err, timeline.ErrIncidentClosed) {
		t.Fatalf("expected fresh patch to reject closed incident, got %v", err)
	}
	after := asserttest.SnapshotCounters(t, asserttest.PostgresDatabase(harness.DB), incidentID.String(), first.RecordID.String())
	if before != after {
		t.Fatalf("closed incident rejected writes must not create history or projection rows, before=%+v after=%+v", before, after)
	}
}

func TestQuerySortsByEvidenceCount_Unit(t *testing.T) {
	harness := storetest.StartStore(t, "timeline_mutation-u-3-15")
	store, actor, incidentID := newStoreFixture(t, harness, "U315", "txn-timeline_mutation-u-3-15-incident")

	low := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-15-low", "low evidence", BaseTime())
	high := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-15-high", "high evidence", BaseTime().Add(time.Minute))
	mid := createTimelineSummaryRow(t, store, actor, incidentID, "txn-timeline_mutation-u-3-15-mid", "mid evidence", BaseTime().Add(2*time.Minute))
	setTimelineProjectionEvidenceCount(t, harness.DB, low.RecordID, 0)
	setTimelineProjectionEvidenceCount(t, harness.DB, high.RecordID, 5)
	setTimelineProjectionEvidenceCount(t, harness.DB, mid.RecordID, 2)

	ascRows, err := store.QueryRows(context.Background(), incidentID, viewschema.QueryMeta{
		Sort: []viewschema.SortEntry{{FieldKey: "timeline.evidence_count", Direction: "asc"}},
	})
	if err != nil {
		t.Fatalf("query evidence_count asc: %v", err)
	}
	requireTimelineRecordOrder(t, ascRows, low.RecordID, mid.RecordID, high.RecordID)

	descRows, err := store.QueryRows(context.Background(), incidentID, viewschema.QueryMeta{
		Sort: []viewschema.SortEntry{{FieldKey: "timeline.evidence_count", Direction: "desc"}},
	})
	if err != nil {
		t.Fatalf("query evidence_count desc: %v", err)
	}
	requireTimelineRecordOrder(t, descRows, high.RecordID, mid.RecordID, low.RecordID)
}

func createIncidentInStore(t testing.TB, harness *storetest.StoreHarness, actor authn.UserRecord, clientTxnID string, incidentKey string, title string) incidents.IncidentRecord {
	t.Helper()

	result := incidentstoretest.CreateIncidentInStore(t, harness.Incidents, actor, clientTxnID, incidentKey, title)
	return result.Incident
}

func newStoreFixture(t testing.TB, harness *storetest.StoreHarness, suffix string, incidentTxn string) (*eventTimelineCommands, authn.UserRecord, uuid.UUID) {
	t.Helper()

	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "timeline_mutation-" + suffix + "@example.test", DisplayName: "TimelineMutation " + suffix})
	incident := createIncidentInStore(t, harness, actor, incidentTxn, "IR-"+suffix, "Timeline "+suffix)
	return newEventTimelineCommands(t, harness.DB), actor, incident.ID
}

func createTimelineSummaryRow(t testing.TB, store *eventTimelineCommands, actor authn.UserRecord, incidentID uuid.UUID, clientTxnID string, summary string, now time.Time) timeline.MutationResult {
	t.Helper()

	request := timeline.CreateRequest{
		ClientTxnID:          clientTxnID,
		ActivitySynopsisText: &summary,
	}
	result, err := store.CreateRow(context.Background(), actor, incidentID, request, timelineadmission.CreateRequestHash(request), "req-"+clientTxnID, now)
	if err != nil {
		t.Fatalf("create summary row: %v", err)
	}
	return result
}

func createReviewedTimelineRow(t testing.TB, store *eventTimelineCommands, actor authn.UserRecord, incidentID uuid.UUID, clientTxnID string, summary string, now time.Time) timeline.MutationResult {
	t.Helper()

	created := createTimelineSummaryRow(t, store, actor, incidentID, clientTxnID, summary, now)
	review := timeline.ActionRequest{
		BaseRowVersion: created.RowVersion,
		ClientTxnID:    clientTxnID + "-review",
	}
	reviewed, err := store.MarkReviewed(context.Background(), actor, created.RecordID, review, timelineadmission.ActionRequestHash(review.BaseRowVersion, review.ClientTxnID, review.Reason, nil), "req-"+review.ClientTxnID, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("mark reviewed: %v", err)
	}
	return reviewed
}

func setTimelineProjectionEvidenceCount(t testing.TB, db dbport.DB, recordID uuid.UUID, count int) {
	t.Helper()

	if _, err := db.Exec(context.Background(), `
UPDATE timeline_grid_projection
   SET evidence_count = $1,
       has_evidence = $2
 WHERE record_id = $3
`, count, count > 0, recordID); err != nil {
		t.Fatalf("set timeline projection evidence_count: %v", err)
	}
}

func requireTimelineRecordOrder(t testing.TB, rows []map[string]any, wantRecordIDs ...uuid.UUID) {
	t.Helper()

	if len(rows) != len(wantRecordIDs) {
		t.Fatalf("unexpected row count: got %d want %d rows=%#v", len(rows), len(wantRecordIDs), rows)
	}
	for index, want := range wantRecordIDs {
		if got := rows[index]["record_id"]; got != want.String() {
			t.Fatalf("unexpected row at %d: got %v want %s rows=%#v", index, got, want, rows)
		}
	}
}

type eventTimelineCommands struct {
	facade      *timeline.Facade
	projections timelineProjectionQuery
}

type timelineProjectionQuery interface {
	QueryRows(context.Context, uuid.UUID, string, viewschema.QueryMeta) ([]map[string]any, error)
}

func newEventTimelineCommands(t testing.TB, pool dbport.DB) *eventTimelineCommands {
	t.Helper()
	bundle, projections := newTestTimelineComposition(t, pool, conflicttest.NewCodec("timeline"))
	return &eventTimelineCommands{
		facade:      bundle.Facade,
		projections: projections.RestoreProbeQuery(),
	}
}

func newEventTimelineCommandsWithProjectionFailure(t testing.TB, pool dbport.DB, fail func(workbookprojection.ProjectionMutation) error) *eventTimelineCommands {
	t.Helper()
	revisionComposition := revisionsupport.MustComposition(t)
	appender := revisionComposition.Runtime.Appender()
	projections := mustBuildProjectionRuntime(t, pool)
	conflictTokens := conflicttest.NewCodec("timeline-query")
	evidenceOwner := workbooksupport.NewEvidenceSourceRuntimeForTimeline(
		pool,
		conflictTokens,
		appender,
		revisionComposition.RecordChanges,
		projections,
	)
	collaborators, err := timelineassembly.NewCollaborators(timelineassembly.Dependencies{
		Postgres:            pool,
		ConflictTokens:      conflictTokens,
		ConflictFields:      revisionComposition.Runtime.ConflictFieldResolver(),
		Revisions:           appender,
		Collaboration:       revisionComposition.RecordChanges,
		EvidenceAttachments: evidenceOwner.TimelineAttachmentContribution(),
		TimelineProjection:  projections.TimelinePorts().Writer,
		EntityProjection:    projections.EntityMutationRows(),
		AssessmentRows:      projections.AssessmentPorts().Rows,
	})
	if err != nil {
		t.Fatalf("compose Timeline collaborators with projection failure: %v", err)
	}
	collaborators.Commit.Projection = fakeports.Projection{Delegate: collaborators.Commit.Projection, FailApply: fail}
	return &eventTimelineCommands{
		facade:      timeline.NewFacade(pool, collaborators, conflicttest.NewCodec("timeline")),
		projections: projections.RestoreProbeQuery(),
	}
}

func (c *eventTimelineCommands) CreateRow(ctx context.Context, actor authn.UserRecord, incidentID uuid.UUID, request timeline.CreateRequest, requestHash []byte, requestID string, now time.Time) (timeline.MutationResult, error) {
	return c.facade.CreateRow(ctx, timeline.CreateRowCommand{
		Actor:       actor,
		IncidentID:  incidentID,
		Request:     request,
		RequestHash: requestHash,
		RequestID:   requestID,
		Now:         now,
	})
}

func (c *eventTimelineCommands) PatchRow(ctx context.Context, actor authn.UserRecord, recordID uuid.UUID, request timeline.PatchRequest, requestHash []byte, requestID string, now time.Time) (timeline.MutationResult, error) {
	return c.facade.PatchRow(ctx, timeline.PatchRowCommand{
		Actor:       actor,
		RecordID:    recordID,
		Request:     request,
		RequestHash: requestHash,
		RequestID:   requestID,
		Now:         now,
	})
}

func (c *eventTimelineCommands) MarkReviewed(ctx context.Context, actor authn.UserRecord, recordID uuid.UUID, request timeline.ActionRequest, requestHash []byte, requestID string, now time.Time) (timeline.MutationResult, error) {
	return c.facade.MarkReviewedRow(ctx, timeline.MarkReviewedCommand{
		Actor:       actor,
		RecordID:    recordID,
		Request:     request,
		RequestHash: requestHash,
		RequestID:   requestID,
		Now:         now,
	})
}

func (c *eventTimelineCommands) Supersede(ctx context.Context, actor authn.UserRecord, recordID uuid.UUID, request timeline.SupersedeRequest, requestHash []byte, requestID string, now time.Time) (timeline.MutationResult, error) {
	return c.facade.SupersedeRow(ctx, timeline.SupersedeCommand{
		Actor:       actor,
		RecordID:    recordID,
		Request:     request,
		RequestHash: requestHash,
		RequestID:   requestID,
		Now:         now,
	})
}

func (c *eventTimelineCommands) QueryRows(ctx context.Context, incidentID uuid.UUID, query viewschema.QueryMeta) ([]map[string]any, error) {
	return c.projections.QueryRows(ctx, incidentID, timeline.TimelineViewSchemaID, query)
}

func requireTimelineMutationRecorded(t testing.TB, db dbport.DB, changeSetID string, recordID string, wantActorUserID string, wantSource string, wantClientTxnID string, wantMutationRows int, wantRevisions int) {
	t.Helper()

	changeSet := asserttest.LookupChangeSet(t, asserttest.PostgresDatabase(db), changeSetID)
	if changeSet.ActorUserID != wantActorUserID || changeSet.Source != wantSource || changeSet.ClientTxnID != wantClientTxnID || changeSet.RequestID == "" || changeSet.CreatedAt.IsZero() {
		t.Fatalf("unexpected mutation attribution: %#v", changeSet)
	}
	if got := asserttest.CountChangeSetMutations(t, asserttest.PostgresDatabase(db), changeSetID); got != wantMutationRows {
		t.Fatalf("unexpected mutation row count for %s: got %d want %d", changeSetID, got, wantMutationRows)
	}
	if got := asserttest.CountRecordRevisions(t, asserttest.PostgresDatabase(db), recordID); got != wantRevisions {
		t.Fatalf("unexpected record revision count for %s: got %d want %d", recordID, got, wantRevisions)
	}
}

func requireSupersedeRejectedWithGuards(t testing.TB, db dbport.DB, store *eventTimelineCommands, actor authn.UserRecord, incidentID uuid.UUID, recordID uuid.UUID, request timeline.SupersedeRequest, requestID string, wantFrom string, wantTo string, wantGuards []string, now time.Time) {
	t.Helper()

	before := asserttest.SnapshotCounters(t, asserttest.PostgresDatabase(db), incidentID.String(), recordID.String())
	_, err := store.Supersede(context.Background(), actor, recordID, request, timelineadmission.ActionRequestHash(request.BaseRowVersion, request.ClientTxnID, &request.Reason, request.ReplacementRecordID), requestID, now)
	if !errors.Is(err, timeline.ErrIllegalTransition) {
		t.Fatalf("expected supersede to fail with illegal transition, got %v", err)
	}
	var transitionErr *timeline.IllegalTransitionError
	if !errors.As(err, &transitionErr) {
		t.Fatalf("expected typed illegal transition details, got %T %v", err, err)
	}
	if transitionErr.FromStatus != wantFrom || transitionErr.ToStatus != wantTo {
		t.Fatalf("unexpected transition status details: got %s -> %s want %s -> %s", transitionErr.FromStatus, transitionErr.ToStatus, wantFrom, wantTo)
	}
	if transitionErr.ReasonCode != "guards_not_satisfied" {
		t.Fatalf("supersede guard failure reason = %q, want guards_not_satisfied", transitionErr.ReasonCode)
	}
	if len(transitionErr.ViolatedGuards) != len(wantGuards) {
		t.Fatalf("unexpected guard count: got %#v want %#v", transitionErr.ViolatedGuards, wantGuards)
	}
	for index, want := range wantGuards {
		if transitionErr.ViolatedGuards[index] != want {
			t.Fatalf("unexpected guard at %d: got %#v want %#v in %#v", index, transitionErr.ViolatedGuards[index], want, transitionErr.ViolatedGuards)
		}
	}
	after := asserttest.SnapshotCounters(t, asserttest.PostgresDatabase(db), incidentID.String(), recordID.String())
	if before != after {
		t.Fatalf("rejected supersede must not write history or projection rows: before=%#v after=%#v", before, after)
	}
}

func decodeStorePatchRequest(t testing.TB, body string) timeline.PatchRequest {
	t.Helper()

	request, apiErr := timelineadmission.DecodeTimelinePatchRequest(strings.NewReader(body))
	if apiErr != nil {
		t.Fatalf("decode patch request: %#v", apiErr)
	}
	return request
}

func requireCollectionConflictValue(t testing.TB, value any, wantRawText string) {
	t.Helper()

	items := collectionConflictItems(t, value)
	if wantRawText == "" {
		if len(items) != 0 {
			t.Fatalf("expected empty base collection, got %#v", value)
		}
		return
	}
	if len(items) != 1 {
		t.Fatalf("expected one collection item, got %#v", value)
	}
	if items[0]["raw_text"] != wantRawText || items[0]["item_kind"] != "unresolved_mention" {
		t.Fatalf("unexpected collection item: %#v", items[0])
	}
}

func requireTagConflictItem(t testing.TB, value any, recordID uuid.UUID, wantText string) {
	t.Helper()

	items := collectionConflictItems(t, value)
	if len(items) != 1 {
		t.Fatalf("expected one tag item, got %#v", value)
	}
	item := items[0]
	if item["item_kind"] != "tag" || item["display_text"] != wantText {
		t.Fatalf("unexpected tag conflict item: %#v", item)
	}
	itemRef, ok := item["item_ref"].(string)
	if !ok {
		t.Fatalf("expected tag item_ref string, got %#v", item["item_ref"])
	}
	gotRecordID, gotTagID, err := links.ParseRecordTagItemRef(itemRef)
	if err != nil {
		t.Fatalf("expected canonical record tag item_ref, got %q: %v", itemRef, err)
	}
	if gotRecordID != recordID {
		t.Fatalf("tag item_ref record id got %s want %s", gotRecordID, recordID)
	}
	if gotTagID == uuid.Nil || item["tag_id"] != gotTagID.String() {
		t.Fatalf("tag item_ref/tag_id mismatch: item=%#v parsed_tag_id=%s", item, gotTagID)
	}
}

func collectionConflictItems(t testing.TB, value any) []map[string]any {
	t.Helper()

	collection, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("expected collection conflict value object, got %T", value)
	}
	if collection["kind"] != "collection_value_v1" {
		t.Fatalf("expected collection_value_v1, got %#v", collection)
	}
	items, ok := collection["items"].([]map[string]any)
	if !ok {
		rawItems, rawOK := collection["items"].([]any)
		if !rawOK {
			t.Fatalf("expected collection items array, got %T", collection["items"])
		}
		items = make([]map[string]any, 0, len(rawItems))
		for _, rawItem := range rawItems {
			item, itemOK := rawItem.(map[string]any)
			if !itemOK {
				t.Fatalf("expected collection item object, got %T", rawItem)
			}
			items = append(items, item)
		}
	}
	return items
}

func BaseTime() time.Time {
	return time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
}

func storeStringPtr(value string) *string {
	return &value
}
