package revisions

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
)

// changeSetRollbackExecutableTx reports whether a history item of the record
// offers the change_set rollback action: whether the rollback would accept the
// whole change set now (REQ-01-563). The item came from the record's own
// history in this transaction, so the change set is in the record's incident
// and visible from it.
//
// It reads the change set with set-level statements instead of building the
// rollback plan, and shares the read of its mutations with the page's
// history-entry plans. A change set that the reversibility rule refuses
// (changeSetReversibleTx) is refused at a cost that does not depend on its size. One that can costs a light row per
// mutation, one envelope read, one currentness statement and one owner
// description per non-row target kind, and the reference rule's reads when an
// inverse leaves a live reference. Retained row values were described when they
// were appended, so their stored history record IDs stand for a fresh
// description; the rollback itself still validates every value.
func (e historyRollbackActionEvaluator) changeSetRollbackExecutableTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, reads *rollbackChangeSetReads) (bool, error) {
	semantics := e.repository.store.targetSemantics
	reversible, err := changeSetReversibleTx(ctx, tx, semantics, reads.changeSetID)
	if err != nil || !reversible {
		return false, err
	}
	_, nonRowKinds := semantics.reversibleTargetKinds()
	targets, err := e.repository.changeSetMutationsTx(ctx, tx, reads)
	if err != nil {
		return false, err
	}
	var described []rollbackMutationTarget
	for _, target := range targets {
		if slices.Contains(nonRowKinds, target.TargetKind) {
			described = append(described, target)
		}
	}
	descriptions, err := e.repository.describeRollbackTargetsTx(ctx, tx, record.IncidentID, record.RecordID, targets, described)
	if err != nil {
		return false, err
	}
	for _, description := range descriptions {
		if description.err != nil {
			adapted := adaptRowRollbackProviderError(description.err)
			if deferableRollbackProviderError(adapted) {
				return false, nil
			}
			return false, adapted
		}
		if len(canonicalRecordIDs(description.descriptor.AffectedRecordIDs)) == 0 {
			return false, nil
		}
	}
	// The rollback's own currentness rule, so the action is offered exactly
	// when the rollback would find every target current.
	if err := e.repository.ensureTargetsCurrentTx(ctx, tx, targets, true); err != nil {
		if errors.Is(err, ErrRollbackPreconditionFailed) {
			return false, nil
		}
		return false, err
	}
	// The rollback's own reference rule. The light rows hold no row values,
	// so the retained value of a referenced record that the change set also
	// restores is read here: none for most change sets, and the entities of a
	// merge for its own.
	references := finalLiveReferences(described, descriptions)
	restored, err := e.repository.withRollbackTargetValuesTx(ctx, tx, e.repository.restoredReferenceRows(references, targets))
	if err != nil {
		return false, err
	}
	if err := e.repository.ensureLiveReferencesOpenTx(ctx, tx, references, restored); err != nil {
		if rollbackEligibilityFailure(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
