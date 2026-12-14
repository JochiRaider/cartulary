package storage

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	decisionprojection "github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/projectioncontract"
)

// decisionProjectionRowsSQL writes a set of rows, each record at most once,
// with one statement. Its parameters are the columns of
// decisionProjectionRowArguments, one array each.
const decisionProjectionRowsSQL = `
INSERT INTO decision_grid_projection (
    record_id, incident_id, row_version, summary, status, owner_user_id,
    decision_type, decided_at, rationale, affected_record_count,
    supersedes_record_id, updated_at, is_superseded
)
SELECT * FROM unnest(
    $1::uuid[], $2::uuid[], $3::bigint[], $4::text[], $5::text[],
    $6::uuid[], $7::text[], $8::timestamptz[], $9::text[], $10::integer[],
    $11::uuid[], $12::timestamptz[], $13::boolean[]
)
ON CONFLICT (record_id) DO UPDATE
SET incident_id = EXCLUDED.incident_id,
    row_version = EXCLUDED.row_version,
    summary = EXCLUDED.summary,
    status = EXCLUDED.status,
    owner_user_id = EXCLUDED.owner_user_id,
    decision_type = EXCLUDED.decision_type,
    decided_at = EXCLUDED.decided_at,
    rationale = EXCLUDED.rationale,
    affected_record_count = EXCLUDED.affected_record_count,
    supersedes_record_id = EXCLUDED.supersedes_record_id,
    updated_at = EXCLUDED.updated_at,
    is_superseded = EXCLUDED.is_superseded
`

func decisionProjectionRowArguments(input decisionprojection.DecisionProjectionInput) ([]any, error) {
	return []any{
		input.RecordID, input.IncidentID, input.RowVersion, input.Summary,
		input.Status, input.OwnerUserID, input.DecisionType, input.DecidedAt,
		input.Rationale, input.AffectedRecordCount, input.SupersedesRecordID,
		input.UpdatedAt.UTC(), input.IsSuperseded,
	}, nil
}

// UpsertDecisionRowsTx writes a set of rows with one statement.
func (store *Store) UpsertDecisionRowsTx(ctx context.Context, tx pgx.Tx, inputs []decisionprojection.DecisionProjectionInput) error {
	parameters, err := projectionRowColumns(inputs, decisionProjectionRowArguments, "Decision")
	if err != nil || parameters == nil {
		return err
	}
	tag, err := tx.Exec(ctx, decisionProjectionRowsSQL, parameters...)
	return projectionRowsWritten(tag, err, len(inputs), "Decision")
}

// DeleteDecisionRowsTx removes the rows of a set of records.
func (store *Store) DeleteDecisionRowsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	if len(recordIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM decision_grid_projection WHERE record_id = ANY($1::uuid[])`, recordIDs); err != nil {
		return fmt.Errorf("delete Decision projection rows: %w", err)
	}
	return nil
}

func (store *Store) DeleteDecisionIncidentTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM decision_grid_projection WHERE incident_id = $1`, incidentID); err != nil {
		return fmt.Errorf("clear Decision projection rows: %w", err)
	}
	return nil
}
