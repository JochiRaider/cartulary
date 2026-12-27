package assessments

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

type MergeProtectedSetChangedError struct {
	RecordID uuid.UUID
}

func (e *MergeProtectedSetChangedError) Error() string {
	return "assessments: merge protected set changed"
}

// MergeMutation is one repointed assessment as merge history retains it: the
// record's snapshot before the repoint and after it.
type MergeMutation struct {
	TargetKind     string
	TargetID       string
	OperationKind  string
	BeforeSnapshot *revisions.RecordSnapshot
	AfterSnapshot  *revisions.RecordSnapshot
}

type MergeProjectionPort interface {
	RefreshAssessmentProjectionTx(context.Context, pgx.Tx, uuid.UUID) error
}

type MergeSnapshotCapturePort interface {
	CaptureRecordSnapshotTx(context.Context, pgx.Tx, uuid.UUID) (revisions.RecordSnapshot, error)
}

type MergeEffects struct {
	projections MergeProjectionPort
	snapshots   MergeSnapshotCapturePort
}

func NewMergeEffects(projections MergeProjectionPort, snapshots MergeSnapshotCapturePort) (*MergeEffects, error) {
	if isNilDependency(projections) {
		return nil, errors.New("construct assessment merge effects: projection port is required")
	}
	if isNilDependency(snapshots) {
		return nil, errors.New("construct assessment merge effects: snapshot capture port is required")
	}
	return &MergeEffects{projections: projections, snapshots: snapshots}, nil
}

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
	// The repoint needs each assessment's identity only: the two snapshots
	// carry the row. The order fixes the mutations' sequence in the change
	// set, and the lock holds the set until the transaction ends. The set is
	// the one LoadProtectedRecordIDsTx names, soft-deleted assessments
	// included; the repoint leaves each one's deletion state as it is.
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
		beforeSnapshot, err := e.snapshots.CaptureRecordSnapshotTx(ctx, tx, recordID)
		if err != nil {
			return nil, 0, err
		}
		if _, err := tx.Exec(ctx, `
UPDATE assessments
   SET subject_record_id = $2,
       updated_at = $3
 WHERE record_id = $1
`, recordID, survivorRecordID, now.UTC()); err != nil {
			return nil, 0, fmt.Errorf("repoint merged assessment: %w", err)
		}
		if err := e.projections.RefreshAssessmentProjectionTx(ctx, tx, recordID); err != nil {
			return nil, 0, err
		}
		afterSnapshot, err := e.snapshots.CaptureRecordSnapshotTx(ctx, tx, recordID)
		if err != nil {
			return nil, 0, err
		}
		mutations = append(mutations, MergeMutation{
			TargetKind:     "assessment",
			TargetID:       recordID.String(),
			OperationKind:  "patch",
			BeforeSnapshot: &beforeSnapshot,
			AfterSnapshot:  &afterSnapshot,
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
