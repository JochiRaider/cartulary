package storage

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	indicatorprojection "github.com/JochiRaider/cartulary/internal/modules/indicators/workbookprojection"
)

// indicatorProjectionRowsSQL writes a set of rows, each record at most once,
// with one statement. Its parameters are the columns of
// indicatorProjectionRowArguments, one array each.
const indicatorProjectionRowsSQL = `
INSERT INTO indicator_grid_projection (
    record_id, incident_id, row_version, indicator_type, value_kind,
    display_value, normalized_value, dedupe_key, defanged_value,
    hash_algorithm, hash_value, stix_pattern, first_observed_at,
    last_observed_at, observation_count, lifecycle_summary,
    supporting_link_count, edited_at
)
SELECT * FROM unnest(
    $1::uuid[], $2::uuid[], $3::bigint[], $4::text[], $5::text[],
    $6::text[], $7::text[], $8::text[], $9::text[], $10::text[],
    $11::text[], $12::text[], $13::timestamptz[], $14::timestamptz[],
    $15::integer[], $16::text[], $17::integer[], $18::timestamptz[]
)
ON CONFLICT (record_id) DO UPDATE
SET incident_id = EXCLUDED.incident_id,
    row_version = EXCLUDED.row_version,
    indicator_type = EXCLUDED.indicator_type,
    value_kind = EXCLUDED.value_kind,
    display_value = EXCLUDED.display_value,
    normalized_value = EXCLUDED.normalized_value,
    dedupe_key = EXCLUDED.dedupe_key,
    defanged_value = EXCLUDED.defanged_value,
    hash_algorithm = EXCLUDED.hash_algorithm,
    hash_value = EXCLUDED.hash_value,
    stix_pattern = EXCLUDED.stix_pattern,
    first_observed_at = EXCLUDED.first_observed_at,
    last_observed_at = EXCLUDED.last_observed_at,
    observation_count = EXCLUDED.observation_count,
    lifecycle_summary = EXCLUDED.lifecycle_summary,
    supporting_link_count = EXCLUDED.supporting_link_count,
    edited_at = EXCLUDED.edited_at
`

func indicatorProjectionRowArguments(input indicatorprojection.ProjectionInput) ([]any, error) {
	return []any{
		input.RecordID, input.IncidentID, input.RowVersion, input.IndicatorType,
		input.ValueKind, input.DisplayValue, input.NormalizedValue, input.DedupeKey,
		input.DefangedValue, input.HashAlgorithm, input.HashValue, input.STIXPattern,
		input.FirstObservedAt, input.LastObservedAt, input.ObservationCount,
		input.LifecycleSummary, input.SupportingLinkCount, input.EditedAt.UTC(),
	}, nil
}

// UpsertIndicatorRowsTx writes a set of rows with one statement.
func (store *Store) UpsertIndicatorRowsTx(ctx context.Context, tx pgx.Tx, inputs []indicatorprojection.ProjectionInput) error {
	parameters, err := projectionRowColumns(inputs, indicatorProjectionRowArguments, "Indicator")
	if err != nil || parameters == nil {
		return err
	}
	tag, err := tx.Exec(ctx, indicatorProjectionRowsSQL, parameters...)
	return projectionRowsWritten(tag, err, len(inputs), "Indicator")
}

// DeleteIndicatorRowsTx removes the rows of a set of records.
func (store *Store) DeleteIndicatorRowsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	if len(recordIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM indicator_grid_projection WHERE record_id = ANY($1::uuid[])`, recordIDs); err != nil {
		return fmt.Errorf("delete Indicator projection rows: %w", err)
	}
	return nil
}

func (store *Store) DeleteIndicatorIncidentTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM indicator_grid_projection WHERE incident_id = $1`, incidentID); err != nil {
		return fmt.Errorf("clear Indicator projection rows: %w", err)
	}
	return nil
}
