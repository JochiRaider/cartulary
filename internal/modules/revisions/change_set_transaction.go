package revisions

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// The Core 02 REQ-02-277 safety ceiling. A write other than a rollback must not
// commit a reversible change set that names more affected records, or holds
// more mutations, than these. They are product constants, the same in every
// deployment, because Incident Bundles carry retained change sets between
// deployments.
const (
	MaxReversibleChangeSetAffectedRecords = 5000
	MaxReversibleChangeSetMutations       = 20000
)

// ErrReversibleChangeSetLimitExceeded reports that a transaction would commit a
// reversible change set above the safety ceiling. The transaction is rolled
// back, so nothing it wrote commits. A producer that states its own answer for
// the ceiling (Core 02 REQ-02-277) maps this error; for any other producer it
// is an internal error.
var ErrReversibleChangeSetLimitExceeded = errors.New("revisions: reversible change set limit exceeded")

// errNotChangeSetTransaction reports a change-set write in a transaction that
// BeginTx did not begin.
var errNotChangeSetTransaction = errors.New("revisions: change sets are written only in a transaction begun by revisions.BeginTx")

// TxBeginner begins a database transaction, as a pgxpool.Pool or a pgx.Conn
// does.
type TxBeginner interface {
	BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error)
}

// BeginTx begins a transaction that can hold change sets. The Appender writes a
// change set only in such a transaction, and counts each one as it is filled:
// its mutations, the records they name, and whether a mutation makes it
// irreversible (Core 02 REQ-02-275). Commit refuses a reversible change set
// above the safety ceiling, so the ceiling holds for every writer whatever its
// own admission limits. A change set is opened and filled in one transaction;
// the transaction takes no savepoint, since a savepoint's rollback would undo
// mutations the count still holds.
func BeginTx(ctx context.Context, db TxBeginner, options pgx.TxOptions) (pgx.Tx, error) {
	tx, err := db.BeginTx(ctx, options)
	if err != nil {
		return nil, err
	}
	return &changeSetTx{Tx: tx, changeSets: make(map[uuid.UUID]*changeSetCount)}, nil
}

// changeSetTx is a transaction begun by BeginTx, with the count of each change
// set opened in it, in opening order.
type changeSetTx struct {
	pgx.Tx
	changeSets map[uuid.UUID]*changeSetCount
	opened     []uuid.UUID
}

// Commit commits the transaction unless a change set opened in it is reversible
// and above the safety ceiling. Then it rolls the transaction back and returns
// ErrReversibleChangeSetLimitExceeded. Rollback change sets are exempt: one
// names no more records and holds no more mutations than the change set it
// reverses.
func (tx *changeSetTx) Commit(ctx context.Context) error {
	for _, changeSetID := range tx.opened {
		count := tx.changeSets[changeSetID]
		if count.exceedsCeiling() {
			_ = tx.Tx.Rollback(ctx)
			return fmt.Errorf("%w: change set %s holds %d mutations naming %d or more records",
				ErrReversibleChangeSetLimitExceeded, changeSetID, count.mutations, len(count.affected))
		}
	}
	return tx.Tx.Commit(ctx)
}

// Begin refuses a savepoint. See BeginTx.
func (*changeSetTx) Begin(context.Context) (pgx.Tx, error) {
	return nil, errors.New("revisions: a change-set transaction takes no savepoint")
}

// openChangeSet starts the count of a change set opened in the transaction.
func (tx *changeSetTx) openChangeSet(changeSetID uuid.UUID, source string) error {
	if _, opened := tx.changeSets[changeSetID]; opened {
		return fmt.Errorf("revisions: change set %s is already open in this transaction", changeSetID)
	}
	tx.changeSets[changeSetID] = &changeSetCount{exempt: source == "rollback", affected: make(map[uuid.UUID]struct{})}
	tx.opened = append(tx.opened, changeSetID)
	return nil
}

// changeSet returns the count of a change set opened in the transaction.
func (tx *changeSetTx) changeSet(changeSetID uuid.UUID) (*changeSetCount, error) {
	count, opened := tx.changeSets[changeSetID]
	if !opened {
		return nil, fmt.Errorf("revisions: change set %s was not opened in this transaction", changeSetID)
	}
	return count, nil
}

// changeSetTransaction returns tx as a change-set transaction, or an error when
// BeginTx did not begin it.
func changeSetTransaction(tx pgx.Tx) (*changeSetTx, error) {
	changeSetTransaction, ok := tx.(*changeSetTx)
	if !ok {
		return nil, errNotChangeSetTransaction
	}
	return changeSetTransaction, nil
}

// changeSetCount is what the ceiling needs to know about one change set: its
// mutations, the distinct records their history names (its affected records,
// Core 02 REQ-02-275), and whether it can be reversed. Once the change set is
// irreversible, or names more records than the ceiling, its record set stops
// growing.
type changeSetCount struct {
	exempt       bool
	irreversible bool
	mutations    int
	affected     map[uuid.UUID]struct{}
}

// countMutation adds one appended mutation. Reversibility follows
// changeSetReversibleByKindTx: a target kind rollback cannot dispatch, or a row
// mutation whose stored before value is absent or null or whose history record
// set is empty, makes the change set irreversible. Storage requires every
// mutation's history record set, so an empty set is the only one that names
// no record.
func (count *changeSetCount) countMutation(reversibleKind bool, dispatch rollbackcontract.DispatchClass, storedBefore any, historyRecordIDs []uuid.UUID) {
	count.mutations++
	if count.irreversible {
		return
	}
	if !reversibleKind || dispatch == rollbackcontract.DispatchRow &&
		(storedJSONAbsent(storedBefore) || len(historyRecordIDs) == 0) {
		count.irreversible = true
		count.affected = nil
		return
	}
	for _, recordID := range historyRecordIDs {
		if len(count.affected) > MaxReversibleChangeSetAffectedRecords {
			return
		}
		count.affected[recordID] = struct{}{}
	}
}

func (count *changeSetCount) exceedsCeiling() bool {
	return !count.exempt && !count.irreversible &&
		(count.mutations > MaxReversibleChangeSetMutations || len(count.affected) > MaxReversibleChangeSetAffectedRecords)
}

// storedJSONAbsent reports a stored value that is SQL NULL or JSON null.
func storedJSONAbsent(stored any) bool {
	payload, ok := stored.([]byte)
	return stored == nil || ok && bytes.Equal(bytes.TrimSpace(payload), []byte("null"))
}
