package revisions

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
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
// history-entry plans. A change set that cannot be reversed by kind is refused at a
// cost that does not depend on its size. One that can costs a light row per
// mutation, one envelope read, one currentness statement and one owner
// description per non-row target kind, and the reference rule's reads when an
// inverse leaves a live reference. Retained row values were described when they
// were appended, so their stored history record IDs stand for a fresh
// description; the rollback itself still validates every value.
func (e historyRollbackActionEvaluator) changeSetRollbackExecutableTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, reads *rollbackChangeSetReads) (bool, error) {
	semantics := e.repository.store.targetSemantics
	rowKinds, nonRowKinds := semantics.reversibleTargetKinds()
	reversible, err := changeSetReversibleByKindTx(ctx, tx, reads.changeSetID, rowKinds, nonRowKinds)
	if err != nil || !reversible {
		return false, err
	}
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

// changeSetReversibleByKindTx answers, with one statement, whether every
// mutation of the change set can be reversed by kind: a known target kind, and
// no row mutation without a before-value or history records. The test stops at
// its first match, so an irreversible change set, such as an import unit that
// starts with a creation, is refused without reading the rest of it.
func changeSetReversibleByKindTx(ctx context.Context, tx pgx.Tx, changeSetID uuid.UUID, rowKinds, nonRowKinds []string) (bool, error) {
	var irreversible bool
	err := tx.QueryRow(ctx, `
SELECT EXISTS (
    SELECT 1
      FROM change_set_mutations csm
     WHERE csm.change_set_id = $1
       AND (
           NOT (csm.target_kind = ANY($2::text[]) OR csm.target_kind = ANY($3::text[]))
           OR (
               csm.target_kind = ANY($2::text[])
               AND (
                   csm.before_value IS NULL
                   OR jsonb_typeof(csm.before_value) = 'null'
                   OR cardinality(csm.history_record_ids) = 0
               )
           )
       )
)
`, changeSetID, rowKinds, nonRowKinds).Scan(&irreversible)
	return err == nil && !irreversible, err
}
