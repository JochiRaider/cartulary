package testsupport

import (
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport/eventtest"
)

const (
	FieldHostRefs     = "timeline.host_refs"
	FieldIdentityRefs = "timeline.identity_refs"
	FieldSummary      = "timeline.activity_synopsis_text"
	FieldSourceText   = "timeline.raw_activity_text"
)

var (
	RecordID        = uuid.MustParse("40000000-0000-0000-0000-000000000201")
	SiblingRecordID = uuid.MustParse("40000000-0000-0000-0000-000000000202")
	MixedRecordID   = uuid.MustParse("40000000-0000-0000-0000-000000000203")
)

func SeedTimelineRecord(
	t testing.TB,
	db any,
	incidentID uuid.UUID,
	actorUserID uuid.UUID,
	recordID uuid.UUID,
) {
	SeedTimelineRecordWithSourceText(t, db, incidentID, actorUserID, recordID, "record-support-source-row")
}

func SeedTimelineRecordWithSourceText(
	t testing.TB,
	db any,
	incidentID uuid.UUID,
	actorUserID uuid.UUID,
	recordID uuid.UUID,
	sourceText string,
) {
	t.Helper()
	envelopetest.SeedRecordEnvelope(t, db, incidentID, actorUserID, recordID, "timeline_event")
	eventtest.InsertEvent(t, db, eventtest.Event{
		RecordID: recordID, IncidentID: incidentID, Synopsis: sourceText, RawActivity: sourceText,
		CaptureState: "reviewed", CreatedBy: actorUserID,
	})
}

func CollectionActions(actions ...map[string]any) map[string]any {
	return map[string]any{
		"kind":    "collection_actions_v1",
		"actions": append([]map[string]any(nil), actions...),
	}
}

func AddTokenAction(rawText string) map[string]any {
	return map[string]any{"op": "add_token", "raw_text": rawText}
}

func AddResolvedRefAction(rawText string, resolvedRecordID uuid.UUID) map[string]any {
	return map[string]any{
		"op":                 "add_resolved_ref",
		"raw_text":           rawText,
		"resolved_record_id": resolvedRecordID.String(),
	}
}

func TimelineCollectionPatchPayload(
	fieldKey string,
	baseRowVersion int64,
	clientTxnID string,
	actionPayload map[string]any,
) map[string]any {
	return map[string]any{
		"view_schema_id":   timeline.TimelineViewSchemaID,
		"base_row_version": baseRowVersion,
		"client_txn_id":    clientTxnID,
		"changes": []map[string]any{{
			"field_key":      fieldKey,
			"action_payload": actionPayload,
		}},
	}
}
