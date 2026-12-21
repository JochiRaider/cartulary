package links

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// RecordReferenceWindowForTest is the private keyset window of the
// record-reference read, exposed to the plan test only.
type RecordReferenceWindowForTest = recordReferenceWindow

// ListRecordReferenceWindowForTest runs one private window as RecordReferences
// does, without authorization or counterpart eligibility.
func ListRecordReferenceWindowForTest(ctx context.Context, tx pgx.Tx, w RecordReferenceWindowForTest) ([]RecordReferenceFact, error) {
	return listRecordReferenceWindowTx(ctx, tx, w)
}

// RecordReferenceWindowStatementForTest returns the statement and arguments
// that a window runs for w, so the plan test reads the plan of the production
// statement.
func RecordReferenceWindowStatementForTest(w RecordReferenceWindowForTest) (string, []any) {
	return recordReferenceWindowSQL, recordReferenceWindowArgs(w)
}
