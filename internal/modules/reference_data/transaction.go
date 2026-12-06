package reference_data

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// rollbackTimeout bounds a rollback that outlives its request.
const rollbackTimeout = 5 * time.Second

// rollbackTx ends a transaction its owner did not commit. It keeps ctx's
// values but survives ctx's cancellation, so a cancelled request still
// releases its locks, and it is bounded so a lost connection cannot block the
// caller. After a commit it is a no-op.
func rollbackTx(ctx context.Context, tx pgx.Tx) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
	defer cancel()
	_ = tx.Rollback(ctx)
}
