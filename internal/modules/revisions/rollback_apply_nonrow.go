package revisions

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// nonRowRollbackRoundEnd returns the end of the round that starts at start:
// consecutive targets of one kind, each named once. A target's next mutation
// starts another round, so it sees the effects of the one before it.
func nonRowRollbackRoundEnd(targets []rollbackMutationTarget, start int) int {
	seen := map[string]struct{}{targets[start].TargetID: {}}
	end := start + 1
	for ; end < len(targets); end++ {
		if targets[end].TargetKind != targets[start].TargetKind {
			break
		}
		if _, repeated := seen[targets[end].TargetID]; repeated {
			break
		}
		seen[targets[end].TargetID] = struct{}{}
	}
	return end
}

// executeNonRowInversesTx reverses one round of non-row targets, distinct
// targets of one change set and kind. Once their retained history passes its
// checks, it resolves their imported actors and makes one owner inverse, whose
// results must name the records each target's description named. described
// holds, for each target, the records the plan's description named, when no
// step applied before this round changes what that description read; when it
// is nil the owner first describes the targets again. The inverse checks
// itself that each target is still current.
func (a rollbackTransactionalApplier) executeNonRowInversesTx(ctx context.Context, tx pgx.Tx, actor ActorID, incidentID uuid.UUID, targets []rollbackMutationTarget, described [][]uuid.UUID, now time.Time) ([]rollbackcontract.ApplyInverseResult, error) {
	for _, target := range targets {
		if _, err := a.targetSemantics.describeMutation(storedMutationOf(target)); err != nil {
			return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
	}
	kind := targets[0].TargetKind
	provider, err := a.targetSemantics.nonRowProvider(kind)
	if err != nil {
		return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	runtimeTargets, err := a.runtimeNonRowTargetsTx(ctx, tx, incidentID, targets)
	if err != nil {
		return nil, err
	}
	if described == nil {
		descriptions, err := provider.DescribeTargetsTx(ctx, tx, rollbackcontract.DescribeTargetsRequest{Targets: runtimeTargets})
		if err != nil {
			return nil, adaptRowRollbackProviderError(err)
		}
		if len(descriptions) != len(targets) {
			return nil, fmt.Errorf("revisions: %s owner described %d of %d targets", kind, len(descriptions), len(targets))
		}
		described = make([][]uuid.UUID, len(descriptions))
		for index, description := range descriptions {
			if description.Err != nil {
				return nil, adaptRowRollbackProviderError(description.Err)
			}
			described[index] = description.Descriptor.AffectedRecordIDs
		}
	} else if len(described) != len(targets) {
		return nil, fmt.Errorf("revisions: %d descriptions for %d %s targets", len(described), len(targets), kind)
	}
	results, err := provider.ApplyInversesTx(ctx, tx, rollbackcontract.ApplyInversesRequest{
		ActorUserID: actor.UUID(),
		Now:         now,
		Targets:     runtimeTargets,
	})
	if err != nil {
		return nil, adaptRowRollbackProviderError(err)
	}
	if len(results) != len(targets) {
		return nil, fmt.Errorf("revisions: %s owner reversed %d of %d targets", kind, len(results), len(targets))
	}
	for index, result := range results {
		if err := validateNonRowApplyResult(rollbackcontract.TargetDescriptor{AffectedRecordIDs: described[index]}, result); err != nil {
			return nil, err
		}
	}
	return results, nil
}

// applyNonRowRollbackTx reverses a single history entry with a non-row
// target and the companions its owner named, in that order and in rounds.
func (a rollbackTransactionalApplier) applyNonRowRollbackTx(ctx context.Context, tx pgx.Tx, actor ActorID, incidentID uuid.UUID, plan rollbackPlan, changeSetID uuid.UUID, sequenceNo *int, now time.Time) ([]rollbackRecordChange, error) {
	beforeSnapshots, err := a.snapshotRollbackAffectedRecordsTx(ctx, tx, plan.Affected)
	if err != nil {
		return nil, err
	}
	dependents, err := a.captureDependentsTx(ctx, tx, plan.ProjectionRecords, plan.Affected...)
	if err != nil {
		return nil, err
	}
	targets := append([]rollbackMutationTarget{plan.Target}, plan.Companion...)
	results := make([]rollbackcontract.ApplyInverseResult, 0, len(targets))
	for start := 0; start < len(targets); {
		end := nonRowRollbackRoundEnd(targets, start)
		round, err := a.executeNonRowInversesTx(ctx, tx, actor, incidentID, targets[start:end], nil, now)
		if err != nil {
			return nil, err
		}
		if start == 0 {
			if err := validateNonRowApplyResult(rollbackcontract.TargetDescriptor{AffectedRecordIDs: plan.Affected}, round[0]); err != nil {
				return nil, err
			}
		}
		results = append(results, round...)
		start = end
	}
	nextVersions, err := a.advanceRollbackAffectedRecordsTx(ctx, tx, actor, plan.Affected, now)
	if err != nil {
		return nil, err
	}
	if err := a.publication.refreshProjectionsTx(ctx, tx, incidentID, plan.ProjectionRecords); err != nil {
		return nil, err
	}
	if err := a.insertRollbackMutationsTx(ctx, tx, changeSetID, sequenceNo, targets, results); err != nil {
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

// insertRollbackMutationsTx appends one rollback mutation per reversed
// target, in order and with consecutive sequence numbers, with one statement.
func (a rollbackTransactionalApplier) insertRollbackMutationsTx(ctx context.Context, tx pgx.Tx, changeSetID uuid.UUID, sequenceNo *int, targets []rollbackMutationTarget, results []rollbackcontract.ApplyInverseResult) error {
	params := make([]AppendNonRowMutationParams, len(targets))
	for index, target := range targets {
		params[index] = AppendNonRowMutationParams{
			ChangeSetID:   changeSetID,
			SequenceNo:    *sequenceNo + index,
			TargetKind:    target.TargetKind,
			TargetID:      target.TargetID,
			OperationKind: operationRollback,
			BeforeValue:   results[index].BeforeValue,
			AfterValue:    results[index].AfterValue,
		}
	}
	if err := a.publication.appendNonRowMutationsTx(ctx, tx, params); err != nil {
		return err
	}
	*sequenceNo += len(targets)
	return nil
}
