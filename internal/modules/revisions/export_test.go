package revisions

import "github.com/jackc/pgx/v5"

// Errors that this package's external tests match and no other package uses.
var (
	ErrHistoryOrderMissing    = errHistoryOrderMissing
	ErrInvalidRecordSnapshot  = errInvalidRecordSnapshot
	ErrMissingTargetSemantics = errMissingTargetSemantics
)

// BegunTxForTest returns the transaction BeginTx wrapped, or tx itself when
// BeginTx did not begin it, so a test can check that a participant runs in
// the transaction its own database witness began.
func BegunTxForTest(tx pgx.Tx) pgx.Tx {
	if wrapped, ok := tx.(*changeSetTx); ok {
		return wrapped.Tx
	}
	return tx
}
