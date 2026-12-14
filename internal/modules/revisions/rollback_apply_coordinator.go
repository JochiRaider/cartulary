package revisions

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type rollbackTransactionalApplier struct {
	*commandStore
	repository  rollbackQueryRepository
	publication rollbackPublicationService
}

func (a rollbackTransactionalApplier) applyRollbackPlanTx(ctx context.Context, tx pgx.Tx, actor ActorID, record rollbackRecordEnvelope, plan rollbackPlan, request RollbackRequest, requestID string, now time.Time) (rollbackApplyResult, error) {
	changeSetID, err := a.publication.appendChangeSetTx(ctx, tx, AppendChangeSetParams{
		IncidentID:  record.IncidentID,
		ActorUserID: actor.UUID(),
		Source:      "rollback",
		Reason:      request.Reason,
		ClientTxnID: &request.ClientTxnID,
		RequestID:   &requestID,
		CreatedAt:   now,
	})
	if err != nil {
		return rollbackApplyResult{}, err
	}
	sequenceNo := 1
	var changes []rollbackRecordChange
	if plan.WholeSet {
		changes, err = a.applyChangeSetRollbackPlanTx(ctx, tx, actor, record.IncidentID, plan, changeSetID, &sequenceNo, now)
		if err != nil {
			return rollbackApplyResult{}, err
		}
		return rollbackApplyResult{ChangeSetID: changeSetID, Changes: changes}, nil
	}
	dispatch, err := a.targetSemantics.dispatchClass(plan.Target.TargetKind)
	if err != nil {
		return rollbackApplyResult{}, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	switch dispatch {
	case rollbackcontract.DispatchRow:
		change, err := a.applyRowBackedRollbackTx(ctx, tx, actor, plan, changeSetID, &sequenceNo, now)
		if err != nil {
			return rollbackApplyResult{}, err
		}
		changes = append(changes, change)
	case rollbackcontract.DispatchNonRow:
		nonRowChanges, err := a.applyNonRowRollbackTx(ctx, tx, actor, record.IncidentID, plan, changeSetID, &sequenceNo, now)
		if err != nil {
			return rollbackApplyResult{}, err
		}
		changes = append(changes, nonRowChanges...)
	default:
		return rollbackApplyResult{}, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	return rollbackApplyResult{ChangeSetID: changeSetID, Changes: changes}, nil
}

func (a rollbackTransactionalApplier) applyChangeSetRollbackPlanTx(ctx context.Context, tx pgx.Tx, actor ActorID, incidentID uuid.UUID, plan rollbackPlan, changeSetID uuid.UUID, sequenceNo *int, now time.Time) ([]rollbackRecordChange, error) {
	beforeSnapshots, err := a.snapshotRollbackAffectedRecordsTx(ctx, tx, plan.Affected)
	if err != nil {
		return nil, err
	}
	dependents, err := a.captureDependentsTx(ctx, tx, plan.ProjectionRecords, plan.Affected...)
	if err != nil {
		return nil, err
	}
	nextVersions, err := a.advanceRollbackAffectedRecordsTx(ctx, tx, actor, plan.Affected, now)
	if err != nil {
		return nil, err
	}
	// Restores do not change record envelopes, so one read after the version
	// advance serves every step.
	steps := stepTargets(plan.ApplyOrder)
	stepEnvelopes, err := a.loadEnvelopeMapTx(ctx, tx, rowTargetRecordIDs(a.targetSemantics, steps))
	if err != nil {
		return nil, err
	}

	// A record's row mutations chain: the first starts from the record as it
	// stood before the rollback, read under the locks before the version
	// advance, and each later one from the previous one's after side.
	prior := make(map[uuid.UUID]rollbackRecordState, len(plan.Affected))
	for _, recordID := range plan.Affected {
		prior[recordID] = rollbackRecordState{version: plan.ExpectedVersions[recordID], snapshot: beforeSnapshots[recordID].captured}
	}

	// The planner's rounds order every step after the steps it conflicts with
	// (scheduleRollbackRounds), so each step still sees the effects it depends
	// on, and each batch is one owner call. Rollback mutations are appended in
	// the order they apply. A first-round step follows no step it conflicts
	// with, so the records its description under the locks named still stand
	// for it; a later round's owner describes its steps again.
	for roundIndex, round := range plan.ApplyRounds {
		for _, batch := range round {
			batchSteps := make([]rollbackMutationTarget, len(batch.steps))
			var described [][]uuid.UUID
			if roundIndex == 0 && batch.dispatch == rollbackcontract.DispatchNonRow {
				described = make([][]uuid.UUID, len(batch.steps))
			}
			for position, index := range batch.steps {
				batchSteps[position] = steps[index]
				if described != nil {
					described[position] = plan.ApplyOrder[index].Affected
				}
			}
			switch batch.dispatch {
			case rollbackcontract.DispatchRow:
				if err := a.applyRowBackedRollbackRoundTx(ctx, tx, actor, batchSteps, changeSetID, sequenceNo, now, prior, nextVersions, stepEnvelopes); err != nil {
					return nil, err
				}
			case rollbackcontract.DispatchNonRow:
				results, err := a.executeNonRowInversesTx(ctx, tx, actor, incidentID, batchSteps, described, now)
				if err != nil {
					return nil, err
				}
				if err := a.insertRollbackMutationsTx(ctx, tx, changeSetID, sequenceNo, batchSteps, results); err != nil {
					return nil, err
				}
			default:
				return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
			}
		}
	}
	if err := a.publication.refreshProjectionsTx(ctx, tx, incidentID, plan.ProjectionRecords); err != nil {
		return nil, err
	}

	changes, err := a.insertRollbackRecordRevisionsTx(ctx, tx, plan.Affected, changeSetID, beforeSnapshots, nextVersions)
	if err != nil {
		return nil, err
	}
	if err := a.publishDependentChangesTx(ctx, tx, changeSetID, dependents); err != nil {
		return nil, err
	}
	return changes, nil
}
