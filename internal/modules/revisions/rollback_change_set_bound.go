package revisions

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// changeSetChangedBoundStateTx reports whether the change set changed state
// that a source owner binds to whole change sets: one of its row mutations is
// of a record type whose owner declared such members
// (RecordProviderContribution.ChangeSetBoundMembers), and its two retained
// sides differ in one. Such a change set reverses only as a whole, whatever
// else it holds (Core 01 REQ-01-108).
//
// The statement brings no row value into the process, so its cost is the
// change set's row mutations of the admitting target kinds. A side that is
// absent, as before a creation, holds null for every member.
func (r rollbackQueryRepository) changeSetChangedBoundStateTx(ctx context.Context, tx pgx.Tx, reads *rollbackChangeSetReads) (bool, error) {
	if reads.boundStateRead {
		return reads.boundStateChanged, nil
	}
	targetKinds, recordTypes, members := r.store.targetSemantics.changeSetBoundRows()
	if len(members) != 0 {
		if err := tx.QueryRow(ctx, `
SELECT EXISTS (
    SELECT 1
      FROM change_set_mutations csm
      JOIN unnest($3::text[], $4::text[]) AS bound(record_type, member)
        ON bound.record_type = COALESCE(csm.after_value, csm.before_value) -> 'record' ->> 'record_type'
     WHERE csm.change_set_id = $1
       AND csm.target_kind = ANY($2::text[])
       AND COALESCE(csm.before_value -> 'source' -> bound.member, 'null'::jsonb)
           <> COALESCE(csm.after_value -> 'source' -> bound.member, 'null'::jsonb)
)
`, reads.changeSetID, targetKinds, recordTypes, members).Scan(&reads.boundStateChanged); err != nil {
			return false, err
		}
	}
	reads.boundStateRead = true
	return reads.boundStateChanged, nil
}
