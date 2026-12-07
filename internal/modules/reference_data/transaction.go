package reference_data

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// rollbackTimeout bounds a rollback that outlives its request.
const rollbackTimeout = 5 * time.Second

// rollback ends a transaction that its owner did not commit, and reports a
// rollback that failed. It keeps ctx's values but survives ctx's cancellation,
// so a cancelled request still releases its locks, and it is bounded so a lost
// connection cannot block the caller. After a commit or an earlier rollback it
// does nothing.
func rollback(ctx context.Context, tx pgx.Tx) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
	defer cancel()
	err := tx.Rollback(ctx)
	if errors.Is(err, pgx.ErrTxClosed) {
		return nil
	}
	return err
}

// rollbackTx is rollback for a deferred call, whose caller has already
// returned its own result. A rollback that fails there leaves the connection
// to the pool, which discards it.
func rollbackTx(ctx context.Context, tx pgx.Tx) {
	_ = rollback(ctx, tx)
}
