package revisions

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// changeSetReversesOnlyWholeTx reports whether a source owner binds the
// change set to its whole rollback (Core 01 REQ-01-108, Core 02 REQ-02-265).
// An owner does so in one of two ways, both declared as data and compiled
// into the catalog:
//
//   - the change set holds a mutation of a non-row target kind that its owner
//     binds (NonRowProviderContribution.ChangeSetBound);
//   - one of its row mutations is of a record type whose owner declared bound
//     members (RecordProviderContribution.ChangeSetBoundMembers), and its two
//     retained sides differ in one.
//
// Such a change set reverses only as a whole, whatever else it holds.
// Revisions compares a declared member by its declared name and gives the
// name no meaning.
//
// The statement brings no value into the process, so its cost is the change
// set's mutations of the declared target kinds. A side that is absent, as
// before a creation, holds null for every member.
func (r rollbackQueryRepository) changeSetReversesOnlyWholeTx(ctx context.Context, tx pgx.Tx, reads *rollbackChangeSetReads) (bool, error) {
	if reads.reversesOnlyWholeRead {
		return reads.reversesOnlyWhole, nil
	}
	semantics := r.store.targetSemantics
	targetKinds, recordTypes, members := semantics.changeSetBoundRows()
	nonRowTargetKinds := semantics.changeSetBoundNonRowTargetKinds()
	if len(members) != 0 || len(nonRowTargetKinds) != 0 {
		if err := tx.QueryRow(ctx, `
SELECT EXISTS (
    SELECT 1
      FROM change_set_mutations csm
     WHERE csm.change_set_id = $1
       AND csm.target_kind = ANY($5::text[])
) OR EXISTS (
    SELECT 1
      FROM change_set_mutations csm
      JOIN unnest($3::text[], $4::text[]) AS bound(record_type, member)
        ON bound.record_type = COALESCE(csm.after_value, csm.before_value) -> 'record' ->> 'record_type'
     WHERE csm.change_set_id = $1
       AND csm.target_kind = ANY($2::text[])
       AND COALESCE(csm.before_value -> 'source' -> bound.member, 'null'::jsonb)
           <> COALESCE(csm.after_value -> 'source' -> bound.member, 'null'::jsonb)
)
`, reads.changeSetID, targetKinds, recordTypes, members, nonRowTargetKinds).Scan(&reads.reversesOnlyWhole); err != nil {
			return false, err
		}
	}
	reads.reversesOnlyWholeRead = true
	return reads.reversesOnlyWhole, nil
}
