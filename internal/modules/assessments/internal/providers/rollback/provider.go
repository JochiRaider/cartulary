package rollback

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/assessments/internal/recordscope"
	"github.com/JochiRaider/cartulary/internal/modules/assessments/internal/sourcevalue"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// Provider restores retained Assessment source values. A retained value is
// restored whole or refused: its source is the complete stored value that
// snapshot admission accepts. The provider reads its own source rows and asks
// scopes where each restored subject is.
type Provider struct {
	scopes recordscope.Reader
}

var _ rollbackcontract.RowSourceProvider = Provider{}

func NewProvider(scopes recordscope.Reader) Provider { return Provider{scopes: scopes} }

func (Provider) ValidateRollbackValue(value map[string]any) error {
	_, err := retainedRow(value)
	return err
}

// retainedRow admits a retained value as snapshot admission does and returns
// its source as the typed stored value.
func retainedRow(value map[string]any) (sourcevalue.Row, error) {
	record, recordOK := value["record"].(map[string]any)
	source, sourceOK := value["source"].(map[string]any)
	if !recordOK || !sourceOK {
		return sourcevalue.Row{}, rollbackcontract.ErrTargetNotReversible
	}
	row, err := sourcevalue.AdmitSnapshot(record, source)
	if err != nil {
		return sourcevalue.Row{}, rollbackcontract.ErrTargetNotReversible
	}
	return row, nil
}

func (p Provider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	retained := make([]sourcevalue.Row, len(requests))
	recordIDs := make([]uuid.UUID, len(requests))
	for index, request := range requests {
		row, err := retainedRow(request.RetainedValue)
		if err != nil {
			return err
		}
		if row.RecordID != request.RecordID {
			return rollbackcontract.ErrTargetNotReversible
		}
		retained[index] = row
		recordIDs[index] = request.RecordID
	}
	incidents, err := loadAssessmentIncidentsTx(ctx, tx, recordIDs)
	if err != nil {
		return err
	}
	subjectIDs := make([]uuid.UUID, len(retained))
	for index, row := range retained {
		incidentID, found := incidents[row.RecordID]
		if !found {
			return rollbackcontract.ErrTargetNotFound
		}
		if incidentID != row.IncidentID {
			return rollbackcontract.ErrTargetNotReversible
		}
		subjectIDs[index] = row.SubjectRecordID
	}
	// Every subject is admitted before the one statement that writes: the
	// restored subject must be a record of its declared type in the
	// Assessment's incident. A soft-deleted subject is admitted, since a
	// rollback may restore the subject after the Assessment that names it.
	scopes, err := p.scopes.LoadRecordScopesTx(ctx, tx, subjectIDs)
	if err != nil {
		return err
	}
	rows := make([][]any, 0, len(requests))
	for index, row := range retained {
		if !recordscope.Holds(scopes, row.IncidentID, row.SubjectRecordID, row.SubjectType) {
			return rollbackcontract.ErrTargetNotReversible
		}
		var score any
		if row.ConfidenceScore != nil {
			score = *row.ConfidenceScore
		}
		rows = append(rows, []any{
			row.RecordID, row.SubjectRecordID, row.SubjectType, row.AssessmentState, score,
			row.Rationale, row.AssessorUserID, row.AssessedAt, requests[index].Now.UTC(),
		})
	}
	columns, err := rollbackcontract.RestoreColumns(rows)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
UPDATE assessments a
   SET subject_record_id = v.subject_record_id,
       subject_type = v.subject_type,
       assessment_state = v.assessment_state,
       confidence_score = v.confidence_score,
       rationale = v.rationale,
       assessor_user_id = v.assessor_user_id,
       assessed_at = v.assessed_at,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::uuid[], $3::text[], $4::text[], $5::integer[], $6::text[], $7::uuid[], $8::timestamptz[], $9::timestamptz[])
       AS v(record_id, subject_record_id, subject_type, assessment_state, confidence_score, rationale, assessor_user_id, assessed_at, updated_at)
 WHERE a.record_id = v.record_id
`, columns...)
	return err
}

// loadAssessmentIncidentsTx reads the incident of every requested Assessment
// with one statement; a record without a source row is absent.
func loadAssessmentIncidentsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `SELECT record_id, incident_id FROM assessments WHERE record_id = ANY($1::uuid[])`, recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	incidents := make(map[uuid.UUID]uuid.UUID, len(recordIDs))
	for rows.Next() {
		var recordID, incidentID uuid.UUID
		if err := rows.Scan(&recordID, &incidentID); err != nil {
			return nil, err
		}
		incidents[recordID] = incidentID
	}
	return incidents, rows.Err()
}
