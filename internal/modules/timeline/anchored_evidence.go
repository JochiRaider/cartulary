package timeline

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/versionid"
)

// AttachedEvidenceFieldKey is the Timeline collection an anchored Evidence
// create joins (Core 01 REQ-01-713).
const AttachedEvidenceFieldKey = "timeline.attached_evidence_ids"

// AnchoredEvidenceAddition adds one Evidence record, created in the caller's
// transaction, to a Timeline record's timeline.attached_evidence_ids. The
// caller owns the change set and the sequence numbers before SequenceNo.
type AnchoredEvidenceAddition struct {
	IncidentID       uuid.UUID
	TimelineRecordID uuid.UUID
	EvidenceRecordID uuid.UUID
	ActorUserID      uuid.UUID
	ChangeSetID      uuid.UUID
	ClientTxnID      string
	SequenceNo       int
	// MutationOrdinal orders the Timeline record_changed after the caller's.
	MutationOrdinal int
	Now             time.Time
}

// ErrAnchorUnavailable reports a Timeline anchor that is not a live record of
// the addition's incident.
var ErrAnchorUnavailable = errors.New("timeline: anchor record is unavailable")

// AddAnchoredEvidenceTx runs the addition as an ordinary collection addition of
// timeline.attached_evidence_ids, which Timeline owns (Core 01 REQ-01-713):
// the row is locked before any write, a superseded row rejects it as a patch
// would, the row version advances exactly once, and a record_changed is
// appended. The request carries no base version, so a concurrent edit of
// another field neither blocks nor loses the addition. It returns the next
// unused sequence number of the change set.
func (f *Facade) AddAnchoredEvidenceTx(ctx context.Context, tx pgx.Tx, addition AnchoredEvidenceAddition) (int, error) {
	if f == nil || f.store == nil {
		return 0, fmt.Errorf("timeline anchored evidence addition is not configured")
	}
	return f.store.addAnchoredEvidenceTx(ctx, tx, addition)
}

func (s *store) addAnchoredEvidenceTx(ctx context.Context, tx pgx.Tx, addition AnchoredEvidenceAddition) (int, error) {
	if addition.IncidentID == uuid.Nil || addition.TimelineRecordID == uuid.Nil || addition.EvidenceRecordID == uuid.Nil ||
		addition.ActorUserID == uuid.Nil || addition.ChangeSetID == uuid.Nil || addition.SequenceNo < 1 || addition.Now.IsZero() {
		return 0, fmt.Errorf("timeline anchored evidence addition is incomplete")
	}
	now := addition.Now.UTC()
	current, err := s.loadSourceRecordForIncidentTx(ctx, tx, addition.IncidentID, addition.TimelineRecordID)
	if errors.Is(err, ErrRecordNotFound) {
		return 0, ErrAnchorUnavailable
	}
	if err != nil {
		return 0, err
	}
	if current.CaptureState == captureStateSuperseded {
		return 0, newIllegalTransitionError(reasonTransitionNotAllowed, current.CaptureState, supersededPatchTargetState([]string{AttachedEvidenceFieldKey}))
	}
	beforeProjected := projectRecord(current, nil)
	if err := s.hydrateProjectedCollections(ctx, tx, &beforeProjected); err != nil {
		return 0, err
	}
	evidenceID := addition.EvidenceRecordID
	linkMutations, err := s.applyAttachedEvidenceActionsTx(ctx, tx, addition.ActorUserID, addition.IncidentID, current.RecordID, &CollectionActionPayload{
		Actions: []CollectionAction{{Op: "add_record_ref", LinkedRecordID: &evidenceID}},
	}, now)
	if err != nil {
		return 0, err
	}
	if len(linkMutations) != 1 {
		return 0, fmt.Errorf("timeline anchored evidence addition wrote %d relationships, want 1", len(linkMutations))
	}

	next := current
	next.CaptureState, err = captureStateAfterMaterialPatch(current.CaptureState)
	if err != nil {
		return 0, err
	}
	beforeSnapshot, err := s.revisionsStore.CaptureRecordSnapshotTx(ctx, tx, current.RecordID)
	if err != nil {
		return 0, err
	}
	next.RowVersion, err = s.recordStore.AdvanceVersionTx(ctx, tx, current.RecordID, addition.ActorUserID, now)
	if err != nil {
		return 0, err
	}
	next.EditedAt = now
	next.UpdatedByUserID = addition.ActorUserID
	if current.CaptureState == captureStateReviewed {
		next.ReviewedAt = nil
		next.ReviewedByUserID = nil
	}
	if err := writePatchedRecordTx(ctx, tx, &next); err != nil {
		return 0, err
	}
	afterProjected := projectRecord(next, nil)
	if err := s.hydrateProjectedCollections(ctx, tx, &afterProjected); err != nil {
		return 0, err
	}
	afterSnapshot, err := s.revisionsStore.CaptureRecordSnapshotTx(ctx, tx, current.RecordID)
	if err != nil {
		return 0, err
	}
	beforeVersion := versionid.Format(current.RecordID, current.RowVersion)
	afterVersion := versionid.Format(next.RecordID, next.RowVersion)
	if err := s.revisionsStore.AppendRecordMutationTx(ctx, tx, revisions.AppendRecordMutationParams{
		ChangeSetID:     addition.ChangeSetID,
		SequenceNo:      addition.SequenceNo,
		TargetKind:      "timeline_record",
		RecordID:        current.RecordID,
		OperationKind:   "patch",
		BeforeVersionID: &beforeVersion,
		AfterVersionID:  &afterVersion,
		BeforeSnapshot:  &beforeSnapshot,
		AfterSnapshot:   &afterSnapshot,
	}); err != nil {
		return 0, err
	}
	if err := s.insertAttachedEvidenceMutationEntriesTx(ctx, tx, addition.ChangeSetID, addition.SequenceNo+1, linkMutations); err != nil {
		return 0, err
	}
	beforeRow := buildRow(beforeProjected)
	afterRow := buildRow(afterProjected)
	changedFieldKeys := computeChangedFieldKeys(&beforeProjected, afterProjected)
	if err := s.revisionsStore.AppendLiveRevisionTx(ctx, tx, revisions.LiveRevisionInput{
		ChangeSetID:    addition.ChangeSetID,
		RecordID:       current.RecordID,
		RowVersion:     next.RowVersion,
		BeforeSnapshot: &beforeSnapshot,
		AfterSnapshot:  &afterSnapshot,
		ConflictFacts:  revisions.WritableValueFacts(s.conflictFields, beforeRow, afterRow),
	}); err != nil {
		return 0, err
	}
	if err := s.upsertProjectionTx(ctx, tx, afterProjected); err != nil {
		return 0, err
	}
	if err := s.appendRecordChangeIntentTx(
		ctx,
		tx,
		addition.IncidentID,
		current.RecordID,
		afterProjected.RowVersion,
		addition.ChangeSetID,
		addition.ClientTxnID,
		addition.ActorUserID,
		changedFieldKeys,
		afterRow,
		addition.MutationOrdinal,
		now,
	); err != nil {
		return 0, err
	}
	return addition.SequenceNo + 1 + len(linkMutations), nil
}
