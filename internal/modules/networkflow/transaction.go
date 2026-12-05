package networkflow

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// transactionCleanupTimeout bounds the rollback that ends a transaction the
// operation or the request abandoned.
const transactionCleanupTimeout = 5 * time.Second

// withinTransaction runs operation in one transaction: it commits only when
// operation returns nil and rolls back on every other exit. The rollback keeps
// ctx's values but survives ctx's cancellation, bounded by
// transactionCleanupTimeout, so a cancelled request still ends its transaction
// cleanly instead of dropping the connection. Effects that must follow the
// commit belong to the caller after withinTransaction returns.
func withinTransaction(ctx context.Context, db dbport.DB, options pgx.TxOptions, operation func(pgx.Tx) error) error {
	if db == nil {
		return fmt.Errorf("network flow PostgreSQL transaction unavailable")
	}
	tx, err := db.BeginTx(ctx, options)
	if err != nil {
		return fmt.Errorf("begin network flow PostgreSQL transaction: %w", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), transactionCleanupTimeout)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()
	if err := operation(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit network flow PostgreSQL transaction: %w", err)
	}
	return nil
}
