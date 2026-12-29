package revisions

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// loadChangeSetTargetsTx reads a change set's mutations in sequence order,
// leaving out the one at except when it is set. Only targets whose owner
// describes them carry their values, because only owner descriptions read
// them; a companion's values are read once it is selected.
func (r rollbackQueryRepository) loadChangeSetTargetsTx(ctx context.Context, tx pgx.Tx, changeSetID uuid.UUID, except *int) ([]rollbackMutationTarget, error) {
	_, describedKinds := r.store.targetSemantics.reversibleTargetKinds()
	rows, err := tx.Query(ctx, `
SELECT csm.change_set_id,
       cs.created_at,
       cs.source,
       csm.sequence_no,
       csm.target_kind,
       csm.target_id,
       csm.operation_kind,
       CASE WHEN csm.target_kind = ANY($3::text[]) THEN csm.before_value END,
       CASE WHEN csm.target_kind = ANY($3::text[]) THEN csm.after_value END
  FROM change_set_mutations csm
  JOIN change_sets cs
    ON cs.change_set_id = csm.change_set_id
 WHERE csm.change_set_id = $1
   AND csm.sequence_no IS DISTINCT FROM $2::int
 ORDER BY csm.sequence_no ASC
`, changeSetID, except, describedKinds)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var siblings []rollbackMutationTarget
	for rows.Next() {
		var (
			sibling   rollbackMutationTarget
			beforeRaw []byte
			afterRaw  []byte
		)
		if err := rows.Scan(&sibling.ChangeSetID, &sibling.CreatedAt, &sibling.Source, &sibling.SequenceNo, &sibling.TargetKind, &sibling.TargetID, &sibling.OperationKind, &beforeRaw, &afterRaw); err != nil {
			return nil, err
		}
		before, err := decodeRollbackValue(beforeRaw)
		if err != nil {
			return nil, err
		}
		after, err := decodeRollbackValue(afterRaw)
		if err != nil {
			return nil, err
		}
		sibling.BeforeValue = before
		sibling.AfterValue = after
		siblings = append(siblings, sibling)
	}
	return siblings, rows.Err()
}

// withRollbackTargetValuesTx returns targets, all of one change set, with the
// retained values that loadChangeSetTargetsTx left out read in one statement.
// Every current companion is owner-described and already carries its values;
// the contract still lets an owner name a row companion.
func (r rollbackQueryRepository) withRollbackTargetValuesTx(ctx context.Context, tx pgx.Tx, targets []rollbackMutationTarget) ([]rollbackMutationTarget, error) {
	_, describedKinds := r.store.targetSemantics.reversibleTargetKinds()
	var sequenceNos []int
	for _, target := range targets {
		if !slices.Contains(describedKinds, target.TargetKind) {
			sequenceNos = append(sequenceNos, target.SequenceNo)
		}
	}
	if len(sequenceNos) == 0 {
		return targets, nil
	}
	rows, err := tx.Query(ctx, `
SELECT csm.sequence_no, csm.before_value, csm.after_value
  FROM change_set_mutations csm
 WHERE csm.change_set_id = $1
   AND csm.sequence_no = ANY($2::int[])
`, targets[0].ChangeSetID, sequenceNos)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := slices.Clone(targets)
	for rows.Next() {
		var (
			sequenceNo          int
			beforeRaw, afterRaw []byte
		)
		if err := rows.Scan(&sequenceNo, &beforeRaw, &afterRaw); err != nil {
			return nil, err
		}
		index := slices.IndexFunc(result, func(target rollbackMutationTarget) bool { return target.SequenceNo == sequenceNo })
		if result[index].BeforeValue, err = decodeRollbackValue(beforeRaw); err != nil {
			return nil, err
		}
		if result[index].AfterValue, err = decodeRollbackValue(afterRaw); err != nil {
			return nil, err
		}
	}
	return result, rows.Err()
}

// rollbackDescription is one described target: its descriptor, as far as it
// could be described, and the precondition it meets, if any.
type rollbackDescription struct {
	descriptor rollbackcontract.TargetDescriptor
	err        error
}

// describeRollbackTargetsTx describes targets, mutations of one change set
// whose every mutation changeSet lists in sequence order, against current
// state. A row target is described by its retained history and a non-row
// target by its owner, with one owner call per target kind. A non-row target
// is not reversible when another mutation of its change set has a kind with
// no dispatch class. The error is for a failure that is not one target's
// precondition.
//
// An entry that a rollback request or a record's delete or restore appended
// is not reversible (Core 01 REQ-01-723) and is handed to no owner, whether
// it is asked about as the target of a request or as a sibling of one.
func (r rollbackQueryRepository) describeRollbackTargetsTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	addressedRecordID uuid.UUID,
	changeSet []rollbackMutationTarget,
	targets []rollbackMutationTarget,
) ([]rollbackDescription, error) {
	semantics := r.store.targetSemantics
	facts, unknownKinds := r.changeSetFacts(changeSet)
	results := make([]rollbackDescription, len(targets))
	var kinds []string
	byKind := map[string][]int{}
	for index, target := range targets {
		dispatch, err := semantics.dispatchClass(target.TargetKind)
		if err != nil || semantics.appendedByRollbackOrLifecycle(target.TargetKind, target.OperationKind) {
			results[index].err = &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
			continue
		}
		history, err := semantics.describeMutation(storedMutationOf(target))
		if err != nil {
			results[index].err = &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
			continue
		}
		switch dispatch {
		case rollbackcontract.DispatchRow:
			results[index].descriptor = rollbackcontract.TargetDescriptor{AffectedRecordIDs: history.HistoryRecordIDs}
		case rollbackcontract.DispatchNonRow:
			if _, err := semantics.nonRowProvider(target.TargetKind); err != nil || unknownKinds {
				results[index].err = &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
				continue
			}
			if _, seen := byKind[target.TargetKind]; !seen {
				kinds = append(kinds, target.TargetKind)
			}
			byKind[target.TargetKind] = append(byKind[target.TargetKind], index)
		default:
			results[index].err = &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
	}
	if len(kinds) == 0 {
		return results, nil
	}
	var described []rollbackMutationTarget
	for _, kind := range kinds {
		for _, index := range byKind[kind] {
			described = append(described, targets[index])
		}
	}
	runtimeTargets, err := r.store.runtimeNonRowTargetsTx(ctx, tx, incidentID, described)
	if err != nil {
		return nil, err
	}
	next := 0
	for _, kind := range kinds {
		indexes := byKind[kind]
		provider, _ := semantics.nonRowProvider(kind)
		descriptions, err := provider.DescribeTargetsTx(ctx, tx, rollbackcontract.DescribeTargetsRequest{
			AddressedRecordID: addressedRecordID,
			ChangeSet:         facts,
			Targets:           runtimeTargets[next : next+len(indexes)],
		})
		if err != nil {
			return nil, err
		}
		if len(descriptions) != len(indexes) {
			return nil, fmt.Errorf("revisions: %s owner described %d of %d targets", kind, len(descriptions), len(indexes))
		}
		for position, index := range indexes {
			results[index] = rollbackDescription{descriptor: descriptions[position].Descriptor, err: descriptions[position].Err}
		}
		next += len(indexes)
	}
	return results, nil
}

// changeSetFacts derives the facts a non-row owner receives about the
// mutations of a change set, and whether any of them has a kind with no
// dispatch class.
func (r rollbackQueryRepository) changeSetFacts(changeSet []rollbackMutationTarget) ([]rollbackcontract.SiblingTarget, bool) {
	facts := make([]rollbackcontract.SiblingTarget, len(changeSet))
	unknown := false
	for index, target := range changeSet {
		dispatch, err := r.store.targetSemantics.dispatchClass(target.TargetKind)
		if err != nil {
			unknown = true
		}
		facts[index] = rollbackcontract.SiblingTarget{
			TargetReference: rollbackcontract.TargetReference{TargetKind: target.TargetKind, TargetID: target.TargetID},
			SequenceNo:      target.SequenceNo,
			DispatchClass:   dispatch,
		}
	}
	return facts, unknown
}

func storedMutationOf(target rollbackMutationTarget) StoredMutation {
	return StoredMutation{
		TargetKind:    target.TargetKind,
		TargetID:      target.TargetID,
		OperationKind: target.OperationKind,
		BeforeValue:   target.BeforeValue,
		AfterValue:    target.AfterValue,
	}
}

// historyEntryRequiresChangeSetTx reports whether target can be reversed
// only with its whole change set because the description of another
// owner-described mutation of the change set names it. Only a row mutation
// is named so, and a change set that its owner binds as a whole is refused
// before this is asked (changeSetReversesOnlyWholeTx). The other mutations
// are judged in sequence order, and the first that names the target, or
// whose description failed for a reason that is not a precondition, decides.
func (r rollbackQueryRepository) historyEntryRequiresChangeSetTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	reads *rollbackChangeSetReads,
	target rollbackMutationTarget,
) (bool, error) {
	dispatch, err := r.store.targetSemantics.dispatchClass(target.TargetKind)
	if err != nil {
		return false, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	if dispatch != rollbackcontract.DispatchRow {
		return false, nil
	}
	// Only a mutation its owner describes can name another: a row mutation's
	// descriptor names affected records and nothing else, and any other kind
	// is refused before it is described.
	described, err := r.ownerDescribedMutationsTx(ctx, tx, reads)
	if err != nil {
		return false, err
	}
	if !slices.ContainsFunc(described, func(mutation rollbackMutationTarget) bool { return mutation.SequenceNo != target.SequenceNo }) {
		return false, nil
	}
	described, descriptions, err := r.wholeChangeSetDescriptionsTx(ctx, tx, incidentID, reads)
	if err != nil {
		return false, err
	}
	targetReference := rollbackcontract.TargetReference{TargetKind: target.TargetKind, TargetID: target.TargetID}
	for index, description := range descriptions {
		if described[index].SequenceNo == target.SequenceNo {
			continue
		}
		if description.err != nil {
			adapted := adaptRowRollbackProviderError(description.err)
			var precondition *RollbackPreconditionError
			if !errors.Is(adapted, ErrRollbackTargetNotFound) && !errors.As(adapted, &precondition) {
				return false, adapted
			}
		}
		if containsTargetReference(description.descriptor.RequiresWholeChangeSetWith, targetReference) {
			return true, nil
		}
	}
	return false, nil
}

// selectRollbackCompanions picks, from the change set's mutations other than
// the one at exceptSequenceNo, the companion each reference names.
func selectRollbackCompanions(references []rollbackcontract.TargetReference, mutations []rollbackMutationTarget, exceptSequenceNo int) ([]rollbackMutationTarget, error) {
	selected := make([]rollbackMutationTarget, 0, len(references))
	seen := make(map[int]struct{}, len(references))
	for _, reference := range references {
		matched := false
		for _, sibling := range mutations {
			if sibling.SequenceNo == exceptSequenceNo || sibling.TargetKind != reference.TargetKind || sibling.TargetID != reference.TargetID {
				continue
			}
			if _, duplicate := seen[sibling.SequenceNo]; duplicate {
				return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
			}
			seen[sibling.SequenceNo] = struct{}{}
			selected = append(selected, sibling)
			matched = true
			break
		}
		if !matched {
			return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
	}
	return selected, nil
}

func containsTargetReference(values []rollbackcontract.TargetReference, target rollbackcontract.TargetReference) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
