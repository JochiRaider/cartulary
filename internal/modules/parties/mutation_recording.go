package parties

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	collabprotocol "github.com/JochiRaider/cartulary/internal/modules/collaboration/protocol"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

// partyOperation is the revision operation kind of one Party mutation.
type partyOperation string

const (
	partyOperationCreate partyOperation = "create"
	partyOperationReuse  partyOperation = "reuse"
	partyOperationPatch  partyOperation = "patch"
)

// partyMutationTarget is the revision target kind of every Party mutation.
const partyMutationTarget = "record"

// partyClockCell is the Party view cell that renders the Records envelope
// clock. It is the only cell on a Party row that is not a registry field.
const partyClockCell = "party.updated_at"

// changesParty reports whether the operation changes the Party. Create and
// patch append a live revision and publish record_changed. Reuse records only
// the change-set mutation that names the existing Party.
func (operation partyOperation) changesParty() bool {
	return operation != partyOperationReuse
}

// outcome is the result a Workbook or import caller reports for the operation.
func (operation partyOperation) outcome() MutationOutcome {
	switch operation {
	case partyOperationCreate:
		return MutationCreated
	case partyOperationReuse:
		return MutationReused
	default:
		return MutationUpdated
	}
}

// storedResult tags a Workbook receipt with the route kind that replays it:
// create and reuse answer the create route, and patch answers the patch and
// conflict-resolution routes.
func (operation partyOperation) storedResult(result StoredRowMutationResult) StoredMutationResult {
	if operation == partyOperationPatch {
		return NewStoredPatchResult(result)
	}
	return NewStoredCreateResult(result)
}

// MutationRevisionRecorder is the Revisions surface a committed Party
// mutation is recorded through, and the Revisions capability that
// ImportDependencies requires. Opening a change set is not part of it:
// Workbook opens one per request, and Imports owns the batch change set.
type MutationRevisionRecorder interface {
	CaptureRecordSnapshotTx(context.Context, pgx.Tx, uuid.UUID) (revisions.RecordSnapshot, error)
	AppendRecordMutationTx(context.Context, pgx.Tx, revisions.AppendRecordMutationParams) error
	AppendLiveRevisionTx(context.Context, pgx.Tx, revisions.LiveRevisionInput) error
}

// partyMutation is the recording input of one committed Party mutation. The
// mutation is member sequenceNo of change set changeSetID; its zero-based
// position there is its record_changed mutation ordinal. A patch carries the
// registry fields whose value changed, as the source write reported them.
type partyMutation struct {
	operation     partyOperation
	incidentID    uuid.UUID
	actorUserID   uuid.UUID
	clientTxnID   string
	recordID      uuid.UUID
	changeSetID   uuid.UUID
	sequenceNo    int
	before        *partyMutationBefore
	changedFields []string
	afterVersion  int64
	afterRow      map[string]any
	createdAt     time.Time
}

// partyMutationBefore is the state a patch replaced, captured before the
// source write.
type partyMutationBefore struct {
	version  int64
	snapshot revisions.RecordSnapshot
	row      map[string]any
}

// mutationRecorder writes the effects of every committed Party mutation, from
// Workbook and from Imports, in one order.
type mutationRecorder struct {
	revisions    MutationRevisionRecorder
	publications collaboration.RecordChangedAppender
}

// recordTx captures the after snapshot and appends the change-set mutation.
// For an operation that changes the Party it then appends the live revision
// with its conflict facts and publishes record_changed. It returns the
// changed view cells, which are empty for reuse. A changing operation whose
// projected rows carry no cells map fails before recording anything.
func (r mutationRecorder) recordTx(ctx context.Context, tx pgx.Tx, mutation partyMutation) ([]string, error) {
	if mutation.changeSetID == uuid.Nil || mutation.sequenceNo < 1 {
		return nil, fmt.Errorf("parties: mutation has no change-set membership")
	}
	if mutation.operation.changesParty() {
		if !hasRowCells(mutation.afterRow) || (mutation.before != nil && !hasRowCells(mutation.before.row)) {
			return nil, fmt.Errorf("parties: projected Party row has no cells")
		}
	}
	afterSnapshot, err := r.revisions.CaptureRecordSnapshotTx(ctx, tx, mutation.recordID)
	if err != nil {
		return nil, err
	}
	afterVersionID := recordVersionID(mutation.recordID, mutation.afterVersion)
	params := revisions.AppendRecordMutationParams{
		ChangeSetID:    mutation.changeSetID,
		SequenceNo:     mutation.sequenceNo,
		TargetKind:     partyMutationTarget,
		RecordID:       mutation.recordID,
		OperationKind:  string(mutation.operation),
		AfterVersionID: &afterVersionID,
		AfterSnapshot:  &afterSnapshot,
	}
	var beforeRow map[string]any
	var beforeSnapshot *revisions.RecordSnapshot
	if mutation.before != nil {
		beforeVersionID := recordVersionID(mutation.recordID, mutation.before.version)
		beforeRow = mutation.before.row
		beforeSnapshot = &mutation.before.snapshot
		params.BeforeVersionID = &beforeVersionID
		params.BeforeSnapshot = beforeSnapshot
	}
	if err := r.revisions.AppendRecordMutationTx(ctx, tx, params); err != nil {
		return nil, err
	}
	if !mutation.operation.changesParty() {
		return []string{}, nil
	}
	changed := mutation.changedCells()
	if err := r.revisions.AppendLiveRevisionTx(ctx, tx, revisions.LiveRevisionInput{
		ChangeSetID:    mutation.changeSetID,
		RecordID:       mutation.recordID,
		RowVersion:     mutation.afterVersion,
		BeforeSnapshot: beforeSnapshot,
		AfterSnapshot:  &afterSnapshot,
		ConflictFacts:  partyRevisionFacts(beforeRow, mutation.afterRow, changed),
	}); err != nil {
		return nil, err
	}
	patch := collabprotocol.BuildViewRowPatch(mutation.afterRow, changed)
	changeKind := "invalidate"
	if patch != nil {
		changeKind = "patch"
	}
	if err := r.publications.AppendRecordChangedTx(ctx, tx, collaboration.RecordChangeIntentInput{
		IncidentID:      mutation.incidentID,
		RecordID:        mutation.recordID,
		ChangeSetID:     mutation.changeSetID,
		ActorUserID:     mutation.actorUserID,
		RowVersion:      mutation.afterVersion,
		ClientTxnID:     mutation.clientTxnID,
		MutationOrdinal: mutation.sequenceNo - 1,
		CreatedAt:       mutation.createdAt.UTC(),
		PublicFieldKeys: changed,
		AffectedViews: []collaboration.AffectedViewChange{{
			ViewSchemaID: ViewSchemaID, RecordID: mutation.recordID, RowVersion: mutation.afterVersion,
			ChangeKind: changeKind, PatchCells: patch,
		}},
	}); err != nil {
		return nil, err
	}
	return changed, nil
}

// changedCells is the one decision of which view cells a mutation changed. A
// create changes every cell on its row. A patch changes the registry fields
// the source write reported, plus the clock cell when the envelope clock
// moved; a patch at the instant of the previous write leaves it unchanged.
func (mutation partyMutation) changedCells() []string {
	var changed []string
	if mutation.before == nil {
		cells, _ := mutation.afterRow["cells"].(map[string]any)
		for fieldKey := range cells {
			changed = append(changed, fieldKey)
		}
	} else {
		changed = append(changed, mutation.changedFields...)
		if clockCellMoved(mutation.before.row, mutation.afterRow) {
			changed = append(changed, partyClockCell)
		}
	}
	if changed == nil {
		return []string{}
	}
	slices.Sort(changed)
	return slices.Compact(changed)
}

// clockCellMoved compares the clock cell of two Party rows. The projection
// renders it as text; any other rendering counts as moved, so a change is
// never hidden.
func clockCellMoved(before, after map[string]any) bool {
	beforeValue, beforePresent := rowCellValue(before, partyClockCell)
	afterValue, afterPresent := rowCellValue(after, partyClockCell)
	if !beforePresent || !afterPresent {
		return beforePresent != afterPresent
	}
	beforeText, beforeIsText := beforeValue.(string)
	afterText, afterIsText := afterValue.(string)
	return !beforeIsText || !afterIsText || beforeText != afterText
}

func hasRowCells(row map[string]any) bool {
	_, ok := row["cells"].(map[string]any)
	return ok
}

func partyRevisionFacts(beforeRow map[string]any, afterRow map[string]any, fieldKeys []string) []revisions.RevisionConflictFact {
	before, _ := beforeRow["cells"].(map[string]any)
	after, _ := afterRow["cells"].(map[string]any)
	facts := make([]revisions.RevisionConflictFact, 0, len(fieldKeys))
	for _, key := range fieldKeys {
		beforeValue, beforePresent := before[key]
		afterValue, afterPresent := after[key]
		facts = append(facts, revisions.RevisionConflictFact{FieldKey: key, BeforePresent: beforePresent, BeforeValue: beforeValue, AfterPresent: afterPresent, AfterValue: afterValue})
	}
	return facts
}

func recordVersionID(recordID uuid.UUID, rowVersion int64) string {
	return fmt.Sprintf("record:%s:%d", recordID.String(), rowVersion)
}
