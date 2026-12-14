package revisions

import (
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type rollbackPlanner struct {
	targetSemantics *TargetSemanticsCatalog
}

func (p rollbackPlanner) finalize(plan rollbackPlan, envelopes map[uuid.UUID]rollbackRecordEnvelope) (rollbackPlan, error) {
	plan.Affected = canonicalRecordIDs(plan.Affected)
	plan.ExpectedVersions = make(map[uuid.UUID]int64, len(plan.Affected))
	for _, recordID := range plan.Affected {
		envelope, ok := envelopes[recordID]
		if !ok {
			return rollbackPlan{}, ErrRollbackTargetNotFound
		}
		plan.ExpectedVersions[recordID] = envelope.RowVersion
	}

	targets := make([]rollbackMutationTarget, 0, len(plan.Targets)+len(plan.Companion)+1)
	var targetAffected [][]uuid.UUID
	switch {
	case plan.WholeSet:
		if len(plan.TargetAffected) != len(plan.Targets) {
			return rollbackPlan{}, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		targets = wholeSetApplyOrder(plan.Targets)
		targetAffected = wholeSetApplyOrder(plan.TargetAffected)
	default:
		targets = append(targets, plan.Target)
		targets = append(targets, plan.Companion...)
	}
	plan.ApplyOrder = make([]rollbackPlanStep, 0, len(targets))
	for index, target := range targets {
		providerID, err := p.providerID(target, envelopes)
		if err != nil {
			return rollbackPlan{}, err
		}
		step := rollbackPlanStep{
			Order:          index + 1,
			TargetIdentity: fmt.Sprintf("%s:%s:%s:%d", target.TargetKind, target.TargetID, target.ChangeSetID, target.SequenceNo),
			ProviderID:     providerID,
			Target:         target,
		}
		if targetAffected != nil {
			step.Affected = targetAffected[index]
		}
		plan.ApplyOrder = append(plan.ApplyOrder, step)
	}
	if err := p.validateFinalizedPlan(plan); err != nil {
		return rollbackPlan{}, err
	}
	if plan.WholeSet {
		rounds, err := p.scheduleRollbackRounds(plan.ApplyOrder)
		if err != nil {
			return rollbackPlan{}, err
		}
		plan.ApplyRounds = rounds
	}
	return plan, nil
}

// wholeSetApplyOrder returns what a whole change set holds per mutation, given
// in sequence order, in the order its rollback reverses the mutations: the
// latest first.
func wholeSetApplyOrder[T any](sequence []T) []T {
	ordered := slices.Clone(sequence)
	slices.Reverse(ordered)
	return ordered
}

func (p rollbackPlanner) providerID(target rollbackMutationTarget, envelopes map[uuid.UUID]rollbackRecordEnvelope) (string, error) {
	dispatch, err := p.targetSemantics.dispatchClass(target.TargetKind)
	if err != nil {
		return "", &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	switch dispatch {
	case rollbackcontract.DispatchRow:
		recordID, err := uuid.Parse(target.TargetID)
		if err != nil || recordID == uuid.Nil {
			return "", &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		envelope, ok := envelopes[recordID]
		if !ok {
			return "", ErrRollbackTargetNotFound
		}
		if _, err := p.targetSemantics.rowProvider(target.TargetKind, envelope.RecordType); err != nil {
			return "", &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		return "row/" + envelope.RecordType, nil
	case rollbackcontract.DispatchNonRow:
		if _, err := p.targetSemantics.nonRowProvider(target.TargetKind); err != nil {
			return "", &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		return "nonrow/" + target.TargetKind, nil
	default:
		return "", &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
}

func (p rollbackPlanner) validateFinalizedPlan(plan rollbackPlan) error {
	if err := p.validateRollbackPlan(plan); err != nil {
		return err
	}
	if len(plan.Affected) == 0 || len(plan.ExpectedVersions) != len(plan.Affected) || len(plan.ApplyOrder) == 0 {
		return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	for index, step := range plan.ApplyOrder {
		if step.Order != index+1 || step.TargetIdentity == "" || step.ProviderID == "" {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
	}
	return nil
}

func (p rollbackPlanner) validateRollbackPlan(plan rollbackPlan) error {
	if plan.DeferredErr != nil {
		return plan.DeferredErr
	}
	if plan.RestoreRevisionNo > 0 {
		if len(plan.Affected) != 1 || plan.RestoreSnapshot == nil {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		return nil
	}
	if plan.RequiresChangeSet {
		return &RollbackPreconditionError{ReasonCode: "entry_requires_change_set"}
	}
	if plan.WholeSet {
		if len(plan.Targets) == 0 {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		for _, target := range plan.Targets {
			if err := p.validateRollbackTarget(target); err != nil {
				return err
			}
		}
		return nil
	}
	return p.validateRollbackTarget(plan.Target)
}

func deferableRollbackProviderError(err error) bool {
	if errors.Is(err, ErrRollbackTargetNotFound) {
		return true
	}
	var precondition *RollbackPreconditionError
	return errors.As(err, &precondition)
}

func (p rollbackPlanner) validateRollbackTarget(target rollbackMutationTarget) error {
	dispatch, err := p.targetSemantics.dispatchClass(target.TargetKind)
	if err != nil {
		return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	switch dispatch {
	case rollbackcontract.DispatchRow:
		if target.BeforeValue == nil {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		return nil
	case rollbackcontract.DispatchNonRow:
		if _, err := p.targetSemantics.nonRowProvider(target.TargetKind); err == nil {
			return nil
		}
	}
	return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
}

func nonRowContractTarget(incidentID uuid.UUID, target rollbackMutationTarget) rollbackcontract.NonRowTarget {
	return rollbackcontract.NonRowTarget{
		IncidentID:    incidentID,
		ChangeSetID:   target.ChangeSetID,
		SequenceNo:    target.SequenceNo,
		TargetKind:    target.TargetKind,
		TargetID:      target.TargetID,
		OperationKind: target.OperationKind,
		BeforeValue:   target.BeforeValue,
		AfterValue:    target.AfterValue,
	}
}
