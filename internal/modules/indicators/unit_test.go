package indicators_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"

	"github.com/JochiRaider/cartulary/internal/modules/indicators"
	indicatortest "github.com/JochiRaider/cartulary/internal/modules/indicators/testsupport"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// indicator-storage / REQ-02-027, REQ-02-056..REQ-02-057, REQ-02-072..REQ-02-082 / AC-017, AC-077..AC-079.
func TestIndicatorObservationSeparation_Integration(t *testing.T) {
	harness := storesupport.StartStore(t, "entity_linking-u-4-07-indicators")
	application := newIndicatorTestApplication(t, harness.DB, revisionsupport.MustAppender(t))
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "u407@example.test", DisplayName: "U407"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-entity_linking-u-4-07-incident", "IR-U407", "Record relationships indicators")

	create := func(clientTxnID string) indicators.CreateResult {
		t.Helper()
		example := indicatortest.PrimaryExample()
		result, err := application.CreateIndicatorRow(context.Background(), actor.ID, incident.ID, indicators.CreateCommand{
			ClientTxnID:   clientTxnID,
			IndicatorType: example.IndicatorType,
			ValueKind:     example.ValueKind,
			DisplayValue:  example.DisplayValue,
		}, "req-"+clientTxnID)
		if err != nil {
			t.Fatalf("create indicator: %v", err)
		}
		return result
	}
	first := create("txn-entity_linking-u-4-07-first")
	second := create("txn-entity_linking-u-4-07-second")
	replayed := create("txn-entity_linking-u-4-07-second")
	if first.RecordID != second.RecordID || !first.Created || first.Replayed || second.Created || second.Replayed ||
		!replayed.Replayed || replayed.Created || replayed.RecordID != second.RecordID || replayed.ChangeSetID != second.ChangeSetID {
		t.Fatalf("canonical indicator dedupe/replay failed: first=%#v second=%#v replay=%#v", first, second, replayed)
	}

	timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, timelinetest.RecordID)
	timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, timelinetest.SiblingRecordID)
	for index, sourceRecordID := range []struct {
		id    uuid.UUID
		field string
	}{
		{id: timelinetest.RecordID, field: timelinetest.FieldSourceText},
		{id: timelinetest.SiblingRecordID, field: timelinetest.FieldSummary},
	} {
		result, err := application.CreateIndicatorObservation(context.Background(), actor.ID, manualObservationParams(
			incident.ID, sourceRecordID.id, sourceRecordID.field, &first.RecordID,
			"txn-entity-linking-observation-"+string(rune('1'+index)),
		))
		if err != nil || result.Observation.ObservationID == first.RecordID {
			t.Fatalf("create source-bound observation %d: %#v %v", index, result, err)
		}
	}
	if _, err := application.AppendIndicatorLifecycleInterval(context.Background(), actor.ID, lifecycleAppendParams(
		incident.ID, first.RecordID, 3, indicatortest.PastTime(), "txn-entity-linking-lifecycle",
	)); err != nil {
		t.Fatalf("append lifecycle interval: %v", err)
	}
	projection := lookupIndicatorProjection(t, harness.DB, first.RecordID)
	if projection.ObservationCount != 2 || projection.FirstObservedAt == nil || projection.LastObservedAt == nil || projection.LifecycleSummary == nil || *projection.LifecycleSummary != "active" {
		t.Fatalf("observations did not remain distinct in projection: %#v", projection)
	}
}
