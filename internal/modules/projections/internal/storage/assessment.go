package storage

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	assessmentprojection "github.com/JochiRaider/cartulary/internal/modules/assessments/workbookprojection"
)

// assessmentProjectionRowsSQL writes a set of rows, each record at most once,
// with one statement. Its parameters are the columns of
// assessmentProjectionRowArguments, one array each.
const assessmentProjectionRowsSQL = `
INSERT INTO assessment_grid_projection (
    record_id, incident_id, row_version, subject_ref, subject_type,
    assessment_state, confidence_score, confidence_band, rationale,
    assessor, assessed_at, supporting_link_count
)
SELECT * FROM unnest(
    $1::uuid[], $2::uuid[], $3::bigint[], $4::uuid[], $5::text[],
    $6::text[], $7::integer[], $8::text[], $9::text[], $10::uuid[],
    $11::timestamptz[], $12::integer[]
)
ON CONFLICT (record_id) DO UPDATE
SET incident_id = EXCLUDED.incident_id,
    row_version = EXCLUDED.row_version,
    subject_ref = EXCLUDED.subject_ref,
    subject_type = EXCLUDED.subject_type,
    assessment_state = EXCLUDED.assessment_state,
    confidence_score = EXCLUDED.confidence_score,
    confidence_band = EXCLUDED.confidence_band,
    rationale = EXCLUDED.rationale,
    assessor = EXCLUDED.assessor,
    assessed_at = EXCLUDED.assessed_at,
    supporting_link_count = EXCLUDED.supporting_link_count
`

func assessmentProjectionRowArguments(input assessmentprojection.ProjectionInput) ([]any, error) {
	return []any{
		input.RecordID, input.IncidentID, input.RowVersion, input.SubjectRef,
		input.SubjectType, input.AssessmentState, input.ConfidenceScore,
		input.ConfidenceBand, input.Rationale, input.Assessor,
		input.AssessedAt.UTC(), input.SupportingLinkCount,
	}, nil
}

// UpsertAssessmentRowsTx writes a set of rows with one statement.
func (store *Store) UpsertAssessmentRowsTx(ctx context.Context, tx pgx.Tx, inputs []assessmentprojection.ProjectionInput) error {
	parameters, err := projectionRowColumns(inputs, assessmentProjectionRowArguments, "assessment")
	if err != nil || parameters == nil {
		return err
	}
	tag, err := tx.Exec(ctx, assessmentProjectionRowsSQL, parameters...)
	return projectionRowsWritten(tag, err, len(inputs), "assessment")
}

// DeleteAssessmentRowsTx removes the rows of a set of records.
func (store *Store) DeleteAssessmentRowsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	if len(recordIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM assessment_grid_projection WHERE record_id = ANY($1::uuid[])`, recordIDs); err != nil {
		return fmt.Errorf("delete assessment projection rows: %w", err)
	}
	return nil
}

func (store *Store) DeleteAssessmentIncidentTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM assessment_grid_projection WHERE incident_id = $1`, incidentID); err != nil {
		return fmt.Errorf("clear assessment projection rows: %w", err)
	}
	return nil
}
