package authn

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// cleanupTimeout bounds the rollback or connection close that ends work a
// request abandoned.
const cleanupTimeout = 5 * time.Second

// cleanupContext is the context that ends a transaction or connection. It keeps
// ctx's values, survives ctx's cancellation so that a cancelled request still
// releases its locks, and is bounded by cleanupTimeout.
func cleanupContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
}

// inTx runs operation in one transaction and owns its whole lifecycle: begin,
// commit when operation returns nil, and rollback on every other exit on a
// cleanupContext. Effects that must follow the commit, such as socket
// publications, belong to the caller after inTx returns. label names the
// transaction in begin and commit errors.
func inTx(ctx context.Context, db dbport.DB, options pgx.TxOptions, label string, operation func(pgx.Tx) error) error {
	tx, err := db.BeginTx(ctx, options)
	if err != nil {
		return fmt.Errorf("begin %s: %w", label, err)
	}
	defer func() {
		cleanup, cancel := cleanupContext(ctx)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()
	if err := operation(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit %s: %w", label, err)
	}
	return nil
}

// inTxResult is inTx for an operation that produces a value. The value is
// returned only when the transaction committed.
func inTxResult[T any](ctx context.Context, db dbport.DB, options pgx.TxOptions, label string, operation func(pgx.Tx) (T, error)) (T, error) {
	var result T
	err := inTx(ctx, db, options, label, func(tx pgx.Tx) error {
		var err error
		result, err = operation(tx)
		return err
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return result, nil
}
