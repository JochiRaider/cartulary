package rollbackprovider

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type TimelineProvider struct{}

var _ rollbackcontract.RowSourceProvider = TimelineProvider{}

func NewTimelineProvider() TimelineProvider {
	return TimelineProvider{}
}

func (TimelineProvider) ValidateRollbackValue(value map[string]any) error {
	_, ok, err := sourceForRollbackValue(value)
	if err != nil {
		return err
	}
	if !ok {
		return rollbackcontract.ErrTargetNotReversible
	}
	return nil
}

func (TimelineProvider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	rows := make([][]any, 0, len(requests))
	for _, request := range requests {
		source, ok, err := sourceForRollbackValue(request.RetainedValue)
		if err != nil {
			return err
		}
		if !ok {
			return rollbackcontract.ErrTargetNotReversible
		}
		row, err := sourceRow(request.RecordID, request.ActorUserID, request.Now, request.NextRowVersion, source)
		if err != nil {
			return err
		}
		rows = append(rows, row)
	}
	columns, err := rollbackcontract.RestoreColumns(rows)
	if err != nil {
		return err
	}
	// reviewed_at and superseded_at arrive as retained text and take the same
	// timestamptz input conversion a text parameter would.
	_, err = tx.Exec(ctx, `
UPDATE timeline_events t
   SET date_entered_text = v.date_entered_text,
       analyst_text = v.analyst_text,
       mitre_stage_text = v.mitre_stage_text,
       device_object_text = v.device_object_text,
       ip_address_text = v.ip_address_text,
       activity_utc_text = v.activity_utc_text,
       activity_local_text = v.activity_local_text,
       raw_activity_text = v.raw_activity_text,
       activity_synopsis_text = v.activity_synopsis_text,
       data_source_text = v.data_source_text,
       activity_utc_generated = v.activity_utc_generated,
       activity_local_generated = v.activity_local_generated,
       activity_time_pair_state = v.activity_time_pair_state,
       capture_state = v.capture_state,
       row_version = v.row_version,
       edited_at = v.edited_at,
       updated_by_user_id = v.updated_by_user_id,
       reviewed_by_user_id = v.reviewed_by_user_id,
       reviewed_at = v.reviewed_at::timestamptz,
       superseded_by_user_id = v.superseded_by_user_id,
       superseded_at = v.superseded_at::timestamptz
  FROM unnest($1::uuid[], $2::text[], $3::text[], $4::text[], $5::text[], $6::text[], $7::text[], $8::text[], $9::text[], $10::text[], $11::text[],
              $12::text[], $13::text[], $14::bigint[], $15::timestamptz[], $16::uuid[], $17::uuid[], $18::text[], $19::uuid[], $20::text[], $21::boolean[], $22::boolean[])
       AS v(record_id, date_entered_text, analyst_text, mitre_stage_text, device_object_text, ip_address_text, activity_utc_text, activity_local_text,
            raw_activity_text, activity_synopsis_text, data_source_text, activity_time_pair_state, capture_state, row_version, edited_at, updated_by_user_id,
            reviewed_by_user_id, reviewed_at, superseded_by_user_id, superseded_at, activity_utc_generated, activity_local_generated)
 WHERE t.record_id = v.record_id
`, columns...)
	return err
}

func sourceForRollbackValue(value map[string]any) (map[string]any, bool, error) {
	if source, ok := objectMap(value, "source"); ok {
		return source, len(source) > 0, nil
	}
	return nil, false, nil
}

// sourceRow checks one retained Timeline source and returns its restore
// statement parameters, in the order RestoreRowsTx unnests them.
func sourceRow(recordID uuid.UUID, actorUserID uuid.UUID, now time.Time, rowVersion int64, source map[string]any) ([]any, error) {
	captureState, ok := stringFromMap(source, "capture_state")
	if !ok || captureState == "" {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	pairState, ok := stringFromMap(source, "activity_time_pair_state")
	if !ok || pairState == "" {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	generatedUTC, utcOK := source["activity_utc_generated"].(bool)
	generatedLocal, localOK := source["activity_local_generated"].(bool)
	if !utcOK || !localOK {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	return []any{recordID,
		nullableStringAny(source, "date_entered_text"),
		nullableStringAny(source, "analyst_text"),
		nullableStringAny(source, "mitre_stage_text"),
		nullableStringAny(source, "device_object_text"),
		nullableStringAny(source, "ip_address_text"),
		nullableStringAny(source, "activity_utc_text"),
		nullableStringAny(source, "activity_local_text"),
		nullableStringAny(source, "raw_activity_text"),
		nullableStringAny(source, "activity_synopsis_text"),
		nullableStringAny(source, "data_source_text"),
		pairState,
		captureState,
		rowVersion,
		now.UTC(),
		actorUserID,
		nullableUUIDAny(source, "reviewed_by_user_id"),
		nullableAny(source, "reviewed_at"),
		nullableUUIDAny(source, "superseded_by_user_id"),
		nullableAny(source, "superseded_at"),
		generatedUTC,
		generatedLocal}, nil
}

func objectMap(value map[string]any, key string) (map[string]any, bool) {
	raw, ok := value[key]
	if !ok || raw == nil {
		return nil, false
	}
	typed, ok := raw.(map[string]any)
	return typed, ok
}

func stringFromMap(value map[string]any, key string) (string, bool) {
	raw, ok := value[key]
	if !ok || raw == nil {
		return "", false
	}
	text, ok := raw.(string)
	return text, ok
}

func nullableStringAny(value map[string]any, key string) any {
	if raw, ok := value[key]; ok {
		return raw
	}
	return nil
}

func nullableAny(value map[string]any, key string) any {
	if raw, ok := value[key]; ok {
		return raw
	}
	return nil
}

func nullableUUIDAny(value map[string]any, key string) any {
	raw, ok := value[key]
	if !ok || raw == nil {
		return nil
	}
	text, ok := raw.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return nil
	}
	parsed, err := uuid.Parse(text)
	if err != nil {
		return nil
	}
	return parsed
}
