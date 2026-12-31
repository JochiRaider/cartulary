package revisions

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// rollbackChangeSetReads holds the reads of one change set that the rollback
// plans and checks of one transaction share, each made on first use: whether
// rollback reverses the change set, whether an owner binds it to its whole
// rollback, the change set's
// mutations, and the owner descriptions of its owner-described mutations
// against the whole change set with no addressed record, which say whether
// one of them names a row entry that must reverse with it. A history page plans
// every entry of a change set over one set of reads, so its cost does not
// grow with the entries times the change set's size.
type rollbackChangeSetReads struct {
	changeSetID           uuid.UUID
	reversible            bool
	reversibleRead        bool
	reversesOnlyWhole     bool
	reversesOnlyWholeRead bool
	mutations             []rollbackMutationTarget
	mutationsRead         bool
	described             []rollbackMutationTarget
	descriptions          []rollbackDescription
	descriptionsRead      bool
}

func newRollbackChangeSetReads(changeSetID uuid.UUID) *rollbackChangeSetReads {
	return &rollbackChangeSetReads{changeSetID: changeSetID}
}

// reversibleChangeSetTx reports whether rollback reverses every mutation of
// the change set (changeSetReversibleTx).
func (r rollbackQueryRepository) reversibleChangeSetTx(ctx context.Context, tx pgx.Tx, reads *rollbackChangeSetReads) (bool, error) {
	if !reads.reversibleRead {
		reversible, err := changeSetReversibleTx(ctx, tx, r.store.targetSemantics, reads.changeSetID)
		if err != nil {
			return false, err
		}
		reads.reversible, reads.reversibleRead = reversible, true
	}
	return reads.reversible, nil
}

// boundEntryRefusalTx returns the refusal of an entry that reverses only with
// its whole change set (Core 01 REQ-01-108): entry_requires_change_set where
// rollback reverses that change set, and target_not_reversible where it does
// not, so no answer sends a caller to a request that is refused too.
func (r rollbackQueryRepository) boundEntryRefusalTx(ctx context.Context, tx pgx.Tx, reads *rollbackChangeSetReads) (*RollbackPreconditionError, error) {
	reversible, err := r.reversibleChangeSetTx(ctx, tx, reads)
	if err != nil {
		return nil, err
	}
	if !reversible {
		return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}, nil
	}
	return &RollbackPreconditionError{ReasonCode: "entry_requires_change_set"}, nil
}

// changeSetMutationsTx returns the change set's mutations in sequence order;
// only owner-described ones carry their values (loadChangeSetTargetsTx).
func (r rollbackQueryRepository) changeSetMutationsTx(ctx context.Context, tx pgx.Tx, reads *rollbackChangeSetReads) ([]rollbackMutationTarget, error) {
	if !reads.mutationsRead {
		mutations, err := r.loadChangeSetTargetsTx(ctx, tx, reads.changeSetID, nil)
		if err != nil {
			return nil, err
		}
		reads.mutations, reads.mutationsRead = mutations, true
	}
	return reads.mutations, nil
}

// ownerDescribedMutationsTx returns the change set's owner-described
// mutations in sequence order.
func (r rollbackQueryRepository) ownerDescribedMutationsTx(ctx context.Context, tx pgx.Tx, reads *rollbackChangeSetReads) ([]rollbackMutationTarget, error) {
	if reads.described == nil {
		mutations, err := r.changeSetMutationsTx(ctx, tx, reads)
		if err != nil {
			return nil, err
		}
		_, describedKinds := r.store.targetSemantics.reversibleTargetKinds()
		described := []rollbackMutationTarget{}
		for _, mutation := range mutations {
			if slices.Contains(describedKinds, mutation.TargetKind) {
				described = append(described, mutation)
			}
		}
		reads.described = described
	}
	return reads.described, nil
}

// wholeChangeSetDescriptionsTx returns the change set's owner-described
// mutations and their descriptions against the whole change set with no
// addressed record, one owner call per target kind.
func (r rollbackQueryRepository) wholeChangeSetDescriptionsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, reads *rollbackChangeSetReads) ([]rollbackMutationTarget, []rollbackDescription, error) {
	described, err := r.ownerDescribedMutationsTx(ctx, tx, reads)
	if err != nil {
		return nil, nil, err
	}
	if !reads.descriptionsRead {
		descriptions, err := r.describeRollbackTargetsTx(ctx, tx, incidentID, uuid.Nil, reads.mutations, described)
		if err != nil {
			return nil, nil, err
		}
		reads.descriptions, reads.descriptionsRead = descriptions, true
	}
	return described, reads.descriptions, nil
}
