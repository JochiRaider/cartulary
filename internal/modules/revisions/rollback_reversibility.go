package revisions

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// The operation kinds of the mutation entries that Revisions appends itself.
// An entry's operation kind is all that says who appended it: Core 02
// REQ-02-275 decides reversibility from a change set's mutations and stores
// no class.
const (
	// operationRollback is on each inverse that a history_entry or change_set
	// rollback applied.
	operationRollback = "rollback"
	// operationRowRestore is on the entry of a whole-row restore.
	operationRowRestore = "row_restore"
	// operationSoftDelete and operationRestore are on the row entry of a
	// record's delete and of its restore.
	operationSoftDelete = "soft_delete"
	operationRestore    = "restore"
)

// The closed list of the entries that the rollback route does not reverse
// because of who appended them (Core 01 REQ-01-723), by operation kind. Every
// form of the rule reads these two lists and nothing else.
var (
	// rollbackRequestOperationKinds mark an entry that a rollback request
	// appended, whichever target kind the request had and whichever target
	// kind the entry has.
	rollbackRequestOperationKinds = []string{operationRollback, operationRowRestore}
	// recordLifecycleOperationKinds mark the entry that the delete or the
	// restore of a record appended. It is a row entry: a non-row owner's own
	// operation of either name is that owner's.
	recordLifecycleOperationKinds = []string{operationRestore, operationSoftDelete}
)

// appendedByRollbackOrLifecycle reports an entry that Core 01 REQ-01-723
// takes out of the rollback route: one that a rollback request appended, or
// the row entry of a record's delete or restore. The route refuses such an
// entry before it asks anything else about the entry or its change set, and
// the description step hands no owner one.
func (catalog *TargetSemanticsCatalog) appendedByRollbackOrLifecycle(targetKind, operationKind string) bool {
	if slices.Contains(rollbackRequestOperationKinds, operationKind) {
		return true
	}
	dispatch, err := catalog.dispatchClass(targetKind)
	return err == nil && dispatch == rollbackcontract.DispatchRow && slices.Contains(recordLifecycleOperationKinds, operationKind)
}

// reversesMutation is the reversibility rule of Core 02 REQ-02-275 for one
// mutation: rollback reverses it unless no rollback provider owns its target
// kind, a rollback request or a record's delete or restore appended it, or it
// is a row mutation with no retained before value. A change set is reversible
// when rollback reverses each of its mutations. changeSetReversibleTx is the
// same rule over a stored change set.
func (catalog *TargetSemanticsCatalog) reversesMutation(targetKind, operationKind string, beforeAbsent bool) bool {
	dispatch, owned := catalog.reversibleTargetKind(targetKind)
	switch {
	case !owned, catalog.appendedByRollbackOrLifecycle(targetKind, operationKind):
		return false
	case dispatch == rollbackcontract.DispatchRow:
		return !beforeAbsent
	default:
		return true
	}
}

// reversesTarget is reversesMutation for a mutation read with its values.
func (catalog *TargetSemanticsCatalog) reversesTarget(target rollbackMutationTarget) bool {
	return catalog.reversesMutation(target.TargetKind, target.OperationKind, target.BeforeValue == nil)
}

// reversesChangeSet reports whether rollback reverses every one of a change
// set's mutations, read with their values.
func (catalog *TargetSemanticsCatalog) reversesChangeSet(mutations []rollbackMutationTarget) bool {
	return !slices.ContainsFunc(mutations, func(target rollbackMutationTarget) bool { return !catalog.reversesTarget(target) })
}

// changeSetReversibleTx answers, with one statement, whether rollback
// reverses every mutation of a stored change set: reversesMutation over the
// stored rows. The test stops at its first match, so an irreversible change
// set, such as an import unit that starts with a creation, is refused without
// reading the rest of it.
func changeSetReversibleTx(ctx context.Context, tx pgx.Tx, catalog *TargetSemanticsCatalog, changeSetID uuid.UUID) (bool, error) {
	rowKinds, nonRowKinds := catalog.reversibleTargetKinds()
	var irreversible bool
	err := tx.QueryRow(ctx, `
SELECT EXISTS (
    SELECT 1
      FROM change_set_mutations csm
     WHERE csm.change_set_id = $1
       AND (
           NOT (csm.target_kind = ANY($2::text[]) OR csm.target_kind = ANY($3::text[]))
           OR csm.operation_kind = ANY($4::text[])
           OR (
               csm.target_kind = ANY($2::text[])
               AND (
                   csm.operation_kind = ANY($5::text[])
                   OR csm.before_value IS NULL
                   OR jsonb_typeof(csm.before_value) = 'null'
               )
           )
       )
)
`, changeSetID, rowKinds, nonRowKinds, rollbackRequestOperationKinds, recordLifecycleOperationKinds).Scan(&irreversible)
	return err == nil && !irreversible, err
}
