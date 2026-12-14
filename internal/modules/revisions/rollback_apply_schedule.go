package revisions

import (
	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// rollbackApplyRound is one round of a whole-change-set rollback. No step of a
// round conflicts with another step of it, so its batches may apply in any
// order; they apply in the order their first steps hold in the apply order.
type rollbackApplyRound []rollbackApplyBatch

// rollbackApplyBatch is the steps of a round that one owner call applies:
// every row step of the round, or its non-row steps of one kind. Steps are
// indexes into the plan's ApplyOrder, in apply order.
type rollbackApplyBatch struct {
	dispatch   rollbackcontract.DispatchClass
	targetKind string
	steps      []int
}

// scheduleRollbackRounds groups a whole-change-set rollback's steps, given in
// apply order, into rounds by how they interact rather than by where they
// stand. Two steps conflict when
//
//   - they reverse the same target, a row target meaning its record;
//   - one is a row step and the other is a non-row step whose description
//     names that row's record; or
//   - they are non-row steps of different kinds from one source owner whose
//     descriptions name a common record, since an owner may relate its kinds.
//
// Each step joins the round after the last round that holds a step it
// conflicts with, so conflicting steps keep their apply order. Non-row steps
// of one kind whose descriptions name a common record do not conflict but may
// contend for one of the kind's unique entries, which those records key: the
// later step joins no round before the earlier one's, and within a round their
// owner writes its batch in apply order (rollbackcontract.KeyDisjointRuns).
// Every other pair of steps commutes: a non-row inverse reads and writes only
// its kind's state and the rows of the records its description names, row
// steps on distinct records are independent, and identifier claims are
// prepared before and finalized after the whole sequence. The rounds are
// therefore one order of the steps that reverses the change set exactly as
// the apply order does, with as few owner calls as the conflicts and that
// order allow, whatever order the change set's producer appended its
// mutations in.
func (p rollbackPlanner) scheduleRollbackRounds(steps []rollbackPlanStep) ([]rollbackApplyRound, error) {
	type ownerRecord struct {
		owner    string
		recordID uuid.UUID
	}
	targetRound := map[string]int{}
	rowRound := map[uuid.UUID]int{}
	namedRound := map[uuid.UUID]int{}
	ownerKindRound := map[ownerRecord]map[string]int{}
	stepRound := make([]int, len(steps))
	roundCount := 0
	for index, step := range steps {
		kind := step.Target.TargetKind
		dispatch, err := p.targetSemantics.dispatchClass(kind)
		if err != nil {
			return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		var round int
		switch dispatch {
		case rollbackcontract.DispatchRow:
			recordID, err := uuid.Parse(step.Target.TargetID)
			if err != nil || recordID == uuid.Nil {
				return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
			}
			round = max(rowRound[recordID], namedRound[recordID]) + 1
			rowRound[recordID] = round
		case rollbackcontract.DispatchNonRow:
			owner, err := p.targetSemantics.sourceOwner(kind)
			if err != nil {
				return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
			}
			target := kind + "\x00" + step.Target.TargetID
			round = targetRound[target]
			for _, recordID := range step.Affected {
				round = max(round, rowRound[recordID])
				for otherKind, otherRound := range ownerKindRound[ownerRecord{owner: owner, recordID: recordID}] {
					if otherKind != kind {
						round = max(round, otherRound)
					} else {
						// The same kind shares a round but never moves ahead.
						round = max(round, otherRound-1)
					}
				}
			}
			round++
			targetRound[target] = round
			for _, recordID := range step.Affected {
				namedRound[recordID] = max(namedRound[recordID], round)
				key := ownerRecord{owner: owner, recordID: recordID}
				kinds := ownerKindRound[key]
				if kinds == nil {
					kinds = map[string]int{}
					ownerKindRound[key] = kinds
				}
				kinds[kind] = max(kinds[kind], round)
			}
		default:
			return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		stepRound[index] = round
		roundCount = max(roundCount, round)
	}

	rounds := make([]rollbackApplyRound, roundCount)
	batchIndex := make([]map[string]int, roundCount)
	for index, step := range steps {
		round := stepRound[index] - 1
		if batchIndex[round] == nil {
			batchIndex[round] = map[string]int{}
		}
		dispatch, _ := p.targetSemantics.dispatchClass(step.Target.TargetKind)
		batch := rollbackApplyBatch{dispatch: dispatch}
		key := string(dispatch)
		if dispatch == rollbackcontract.DispatchNonRow {
			batch.targetKind = step.Target.TargetKind
			key += "\x00" + step.Target.TargetKind
		}
		position, found := batchIndex[round][key]
		if !found {
			position = len(rounds[round])
			batchIndex[round][key] = position
			rounds[round] = append(rounds[round], batch)
		}
		rounds[round][position].steps = append(rounds[round][position].steps, index)
	}
	return rounds, nil
}
