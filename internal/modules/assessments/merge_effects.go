package assessments

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type MergeProtectedSetChangedError struct {
	RecordID uuid.UUID
}

func (e *MergeProtectedSetChangedError) Error() string {
	return "assessments: merge protected set changed"
}

// MergeMutation names one repointed assessment for the merge's history.
type MergeMutation struct {
	TargetKind    string
	TargetID      string
	OperationKind string
}

// MergeEffects is the Assessment source's part of an entity merge: naming the
// loser's assessments and moving their subject to the survivor. A repointed
// assessment is a changed first-class record (Core 01 REQ-01-191), and the
// merge has Revisions commit it: its row version, its revision, its read
// model and its record_changed are not written here.
type MergeEffects struct{}

func NewMergeEffects() *MergeEffects { return &MergeEffects{} }

// LoadProtectedRecordIDsTx names every assessment whose subject is the losing
// entity. A soft-deleted assessment is one of them (Core 02 REQ-02-066): left
// on the loser, it would be active on a merged entity once it is restored.
func (e *MergeEffects) LoadProtectedRecordIDsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, subjectType string, loserRecordID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `
SELECT record_id
  FROM assessments
 WHERE incident_id = $1
   AND subject_type = $2
   AND subject_record_id = $3
 ORDER BY record_id ASC
`, incidentID, subjectType, loserRecordID)
	if err != nil {
		return nil, fmt.Errorf("load merge assessment protected set: %w", err)
	}
	return collectMergeRecordIDs(rows, "merge assessment protected set")
}

func (e *MergeEffects) RepointTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	subjectType string,
	survivorRecordID uuid.UUID,
	loserRecordID uuid.UUID,
	protectedRecordIDs map[uuid.UUID]struct{},
	now time.Time,
) ([]MergeMutation, int, error) {
	// The order fixes the mutations' sequence in the change set, and the lock
	// holds the set until the transaction ends. The set is the one
	// LoadProtectedRecordIDsTx names, soft-deleted assessments included; the
	// repoint leaves each one's deletion state as it is.
	rows, err := tx.Query(ctx, `
SELECT record_id
  FROM assessments
 WHERE incident_id = $1
   AND subject_type = $2
   AND subject_record_id = $3
 ORDER BY assessed_at ASC, record_id ASC
 FOR UPDATE
`, incidentID, subjectType, loserRecordID)
	if err != nil {
		return nil, 0, fmt.Errorf("load merged assessments: %w", err)
	}
	recordIDs, err := collectMergeRecordIDs(rows, "merged assessments")
	if err != nil {
		return nil, 0, err
	}

	mutations := make([]MergeMutation, 0, len(recordIDs))
	for _, recordID := range recordIDs {
		if _, ok := protectedRecordIDs[recordID]; !ok {
			return nil, 0, &MergeProtectedSetChangedError{RecordID: recordID}
		}
		if _, err := tx.Exec(ctx, `
UPDATE assessments
   SET subject_record_id = $2,
       updated_at = $3
 WHERE record_id = $1
`, recordID, survivorRecordID, now.UTC()); err != nil {
			return nil, 0, fmt.Errorf("repoint merged assessment: %w", err)
		}
		mutations = append(mutations, MergeMutation{
			TargetKind:    "assessment",
			TargetID:      recordID.String(),
			OperationKind: "patch",
		})
	}
	return mutations, len(recordIDs), nil
}

// collectMergeRecordIDs reads a one-column result of record identifiers and
// closes it.
func collectMergeRecordIDs(rows pgx.Rows, what string) ([]uuid.UUID, error) {
	defer rows.Close()
	recordIDs := make([]uuid.UUID, 0)
	for rows.Next() {
		var recordID uuid.UUID
		if err := rows.Scan(&recordID); err != nil {
			return nil, fmt.Errorf("scan %s: %w", what, err)
		}
		recordIDs = append(recordIDs, recordID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate %s: %w", what, err)
	}
	return recordIDs, nil
}
