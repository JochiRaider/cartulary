package rollback

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	assessmentpolicy "github.com/JochiRaider/cartulary/internal/modules/assessments/internal/policy"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type Provider struct{}

var _ rollbackcontract.RowSourceProvider = Provider{}

func NewProvider() Provider { return Provider{} }

func (Provider) ValidateRollbackValue(value map[string]any) error {
	source, ok := sourceForRollbackValue(value)
	if !ok {
		return rollbackcontract.ErrTargetNotReversible
	}
	if raw, present := source["subject_type"]; present {
		text, valid := raw.(string)
		if !valid || !assessmentpolicy.ValidSubjectType(text) {
			return rollbackcontract.ErrTargetNotReversible
		}
	}
	if raw, present := source["assessment_state"]; present {
		text, valid := raw.(string)
		if !valid || !assessmentpolicy.ValidState(text) {
			return rollbackcontract.ErrTargetNotReversible
		}
	}
	for _, key := range []string{"subject_record_id", "assessor_user_id"} {
		if _, present, err := requiredUUID(source, key); present && err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
	}
	if raw, present := source["confidence_score"]; present && raw != nil {
		score, valid := numericInt(raw)
		if !valid {
			return rollbackcontract.ErrTargetNotReversible
		}
		if _, valid := assessmentpolicy.ConfidenceBand(&score); !valid {
			return rollbackcontract.ErrTargetNotReversible
		}
	}
	if raw, present := source["rationale"]; present {
		if _, valid := raw.(string); !valid {
			return rollbackcontract.ErrTargetNotReversible
		}
	}
	if raw, present := source["assessed_at"]; present && raw == nil {
		return rollbackcontract.ErrTargetNotReversible
	}
	return nil
}

func (Provider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	sources := make([]map[string]any, len(requests))
	recordIDs := make([]uuid.UUID, len(requests))
	for index, request := range requests {
		source, ok := sourceForRollbackValue(request.RetainedValue)
		if !ok {
			return rollbackcontract.ErrTargetNotReversible
		}
		if err := (Provider{}).ValidateRollbackValue(request.RetainedValue); err != nil {
			return err
		}
		sources[index] = source
		recordIDs[index] = request.RecordID
	}
	current, err := loadAssessmentSubjectsTx(ctx, tx, recordIDs)
	if err != nil {
		return err
	}
	subjects := make([]assessmentSubject, len(requests))
	for index, request := range requests {
		subject, found := current[request.RecordID]
		if !found {
			return rollbackcontract.ErrTargetNotFound
		}
		source := sources[index]
		if parsed, present, _ := requiredUUID(source, "subject_record_id"); present {
			subject.recordID = parsed
		}
		if raw, present := source["subject_type"]; present {
			subject.recordType = raw.(string)
		}
		subjects[index] = subject
	}
	exists, err := assessmentSubjectsExistTx(ctx, tx, subjects)
	if err != nil {
		return err
	}
	rows := make([][]any, 0, len(requests))
	for index, request := range requests {
		if !exists[index] {
			return rollbackcontract.ErrTargetNotReversible
		}
		source := sources[index]
		row := make([]any, 0, 16)
		row = append(row, request.RecordID)
		for _, key := range []string{
			"subject_record_id", "subject_type", "assessment_state", "confidence_score",
			"rationale", "assessor_user_id", "assessed_at",
		} {
			value, present := source[key]
			if key == "subject_record_id" || key == "assessor_user_id" {
				value, _, _ = requiredUUID(source, key)
			}
			if key == "confidence_score" && present && value != nil {
				value, _ = numericInt(value) // ValidateRollbackValue admitted the score above.
			}
			row = append(row, present, value)
		}
		rows = append(rows, append(row, request.Now.UTC()))
	}
	columns, err := rollbackcontract.RestoreColumns(rows)
	if err != nil {
		return err
	}
	// assessed_at arrives as retained text and takes the same timestamptz
	// input conversion a text parameter would.
	_, err = tx.Exec(ctx, `
UPDATE assessments a
   SET subject_record_id = CASE WHEN v.has_subject_record_id THEN v.subject_record_id ELSE a.subject_record_id END,
       subject_type = CASE WHEN v.has_subject_type THEN v.subject_type ELSE a.subject_type END,
       assessment_state = CASE WHEN v.has_assessment_state THEN v.assessment_state ELSE a.assessment_state END,
       confidence_score = CASE WHEN v.has_confidence_score THEN v.confidence_score ELSE a.confidence_score END,
       rationale = CASE WHEN v.has_rationale THEN v.rationale ELSE a.rationale END,
       assessor_user_id = CASE WHEN v.has_assessor_user_id THEN v.assessor_user_id ELSE a.assessor_user_id END,
       assessed_at = CASE WHEN v.has_assessed_at THEN v.assessed_at::timestamptz ELSE a.assessed_at END,
       updated_at = v.updated_at,
       deleted_at = NULL,
       deleted_by_user_id = NULL
  FROM unnest($1::uuid[], $2::boolean[], $3::uuid[], $4::boolean[], $5::text[], $6::boolean[], $7::text[], $8::boolean[], $9::integer[],
              $10::boolean[], $11::text[], $12::boolean[], $13::uuid[], $14::boolean[], $15::text[], $16::timestamptz[])
       AS v(record_id, has_subject_record_id, subject_record_id, has_subject_type, subject_type, has_assessment_state, assessment_state,
            has_confidence_score, confidence_score, has_rationale, rationale, has_assessor_user_id, assessor_user_id, has_assessed_at, assessed_at, updated_at)
 WHERE a.record_id = v.record_id
`, columns...)
	return err
}

// assessmentSubject is the incident and subject an Assessment restore must
// find among the incident's records.
type assessmentSubject struct {
	incidentID uuid.UUID
	recordID   uuid.UUID
	recordType string
}

// loadAssessmentSubjectsTx reads the incident and current subject of every
// requested Assessment with one statement; a record without a source row is
// absent.
func loadAssessmentSubjectsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]assessmentSubject, error) {
	rows, err := tx.Query(ctx, `SELECT record_id, incident_id, subject_record_id, subject_type FROM assessments WHERE record_id = ANY($1::uuid[])`, recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	subjects := make(map[uuid.UUID]assessmentSubject, len(recordIDs))
	for rows.Next() {
		var recordID uuid.UUID
		var subject assessmentSubject
		if err := rows.Scan(&recordID, &subject.incidentID, &subject.recordID, &subject.recordType); err != nil {
			return nil, err
		}
		subjects[recordID] = subject
	}
	return subjects, rows.Err()
}

// assessmentSubjectsExistTx reports, for each subject in order, whether its
// incident holds a record with that identifier and type, with one statement.
func assessmentSubjectsExistTx(ctx context.Context, tx pgx.Tx, subjects []assessmentSubject) ([]bool, error) {
	incidents := make([]uuid.UUID, len(subjects))
	records := make([]uuid.UUID, len(subjects))
	types := make([]string, len(subjects))
	for index, subject := range subjects {
		incidents[index], records[index], types[index] = subject.incidentID, subject.recordID, subject.recordType
	}
	rows, err := tx.Query(ctx, `
SELECT subject.ordinal
  FROM unnest($1::uuid[], $2::uuid[], $3::text[]) WITH ORDINALITY AS subject(incident_id, record_id, record_type, ordinal)
 WHERE EXISTS (
    SELECT 1 FROM records r
     WHERE r.incident_id = subject.incident_id
       AND r.record_id = subject.record_id
       AND r.record_type = subject.record_type
)
`, incidents, records, types)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	exists := make([]bool, len(subjects))
	for rows.Next() {
		var ordinal int64
		if err := rows.Scan(&ordinal); err != nil {
			return nil, err
		}
		exists[ordinal-1] = true
	}
	return exists, rows.Err()
}

func sourceForRollbackValue(value map[string]any) (map[string]any, bool) {
	if source, ok := objectMap(value, "source"); ok {
		return source, len(source) > 0
	}
	return nil, false
}

func objectMap(value map[string]any, key string) (map[string]any, bool) {
	raw, ok := value[key]
	if !ok || raw == nil {
		return nil, false
	}
	typed, ok := raw.(map[string]any)
	return typed, ok
}

func requiredUUID(value map[string]any, key string) (uuid.UUID, bool, error) {
	raw, present := value[key]
	if !present {
		return uuid.Nil, false, nil
	}
	text, valid := raw.(string)
	if !valid || strings.TrimSpace(text) == "" {
		return uuid.Nil, true, errors.New("missing uuid")
	}
	parsed, err := uuid.Parse(text)
	return parsed, true, err
}

func numericInt(value any) (int, bool) {
	switch typed := value.(type) {
	case int:
		return typed, true
	case int64:
		return int(typed), true
	case json.Number:
		parsed, err := typed.Int64()
		return int(parsed), err == nil && int64(int(parsed)) == parsed
	case float64:
		return int(typed), math.Trunc(typed) == typed
	default:
		return 0, false
	}
}
