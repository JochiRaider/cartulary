package networkflow

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

func TestTransactionLifecycle(t *testing.T) {
	assertTransactionInputContracts(t)
	ctx := context.Background()
	operationErr := errors.New("operation failed")
	beginErr := errors.New("begin failed")
	commitErr := errors.New("commit failed")
	rollbackErr := errors.New("rollback failed")

	tests := []struct {
		name      string
		db        dbport.DB
		operation func(pgx.Tx) error
		wantErr   error
		wantCalls []string
	}{
		{
			name:      "unavailable database",
			db:        nil,
			operation: func(pgx.Tx) error { return nil },
			wantCalls: nil,
		},
		{
			name:      "begin failure",
			db:        &transactionLifecycleDB{beginErr: beginErr},
			operation: func(pgx.Tx) error { return nil },
			wantErr:   beginErr,
			wantCalls: []string{"begin"},
		},
		{
			name: "operation failure preserves the primary error after rollback failure",
			db:   &transactionLifecycleDB{tx: &transactionLifecycleTx{rollbackErr: rollbackErr}},
			operation: func(tx pgx.Tx) error {
				tx.(*transactionLifecycleTx).calls = append(tx.(*transactionLifecycleTx).calls, "operation")
				return operationErr
			},
			wantErr:   operationErr,
			wantCalls: []string{"begin", "operation", "rollback"},
		},
		{
			name: "success commits then performs defensive rollback",
			db:   &transactionLifecycleDB{tx: &transactionLifecycleTx{}},
			operation: func(tx pgx.Tx) error {
				tx.(*transactionLifecycleTx).calls = append(tx.(*transactionLifecycleTx).calls, "operation")
				return nil
			},
			wantCalls: []string{"begin", "operation", "commit", "rollback"},
		},
		{
			name: "commit failure is returned",
			db:   &transactionLifecycleDB{tx: &transactionLifecycleTx{commitErr: commitErr}},
			operation: func(tx pgx.Tx) error {
				tx.(*transactionLifecycleTx).calls = append(tx.(*transactionLifecycleTx).calls, "operation")
				return nil
			},
			wantErr:   commitErr,
			wantCalls: []string{"begin", "operation", "commit", "rollback"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := withinTransaction(ctx, test.db, pgx.TxOptions{}, test.operation)
			if test.db == nil {
				if err == nil {
					t.Fatal("expected unavailable-transaction error")
				}
				return
			}
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("transaction error = %v, want %v", err, test.wantErr)
			}
			db := test.db.(*transactionLifecycleDB)
			gotCalls := append([]string{}, db.calls...)
			if db.tx != nil {
				gotCalls = append(gotCalls, db.tx.(*transactionLifecycleTx).calls...)
			}
			if !reflect.DeepEqual(gotCalls, test.wantCalls) {
				t.Fatalf("lifecycle calls = %#v, want %#v", gotCalls, test.wantCalls)
			}
		})
	}
}

type transactionRequestValueKey struct{}

// TestWithinTransactionRollbackSurvivesRequestCancellation pins how
// withinTransaction ends a transaction: commit once only after the operation
// succeeds; roll back without committing on an operation error; run that
// rollback on a context that is not yet done when a cancelled request abandons
// the transaction, keeps the request's values and is bounded; and label begin
// and commit failures while keeping them matchable.
func TestWithinTransactionRollbackSurvivesRequestCancellation(t *testing.T) {
	options := pgx.TxOptions{IsoLevel: pgx.ReadCommitted}

	t.Run("success commits once", func(t *testing.T) {
		tx := &transactionLifecycleTx{}
		if err := withinTransaction(context.Background(), &transactionLifecycleDB{tx: tx}, options, func(pgx.Tx) error { return nil }); err != nil {
			t.Fatalf("withinTransaction = %v, want nil", err)
		}
		if got := tx.count("commit"); got != 1 {
			t.Fatalf("commits = %d, want 1", got)
		}
	})

	t.Run("an operation error rolls back without committing", func(t *testing.T) {
		tx := &transactionLifecycleTx{}
		operationErr := errors.New("domain refusal")
		err := withinTransaction(context.Background(), &transactionLifecycleDB{tx: tx}, options, func(pgx.Tx) error { return operationErr })
		if err != operationErr {
			t.Fatalf("withinTransaction = %v, want the operation's error unchanged", err)
		}
		if commits, rollbacks := tx.count("commit"), tx.count("rollback"); commits != 0 || rollbacks != 1 {
			t.Fatalf("commits = %d, rollbacks = %d; want 0 and 1", commits, rollbacks)
		}
	})

	t.Run("the rollback outlives request cancellation, is bounded and keeps request values", func(t *testing.T) {
		tx := &transactionLifecycleTx{}
		ctx, cancel := context.WithCancel(context.WithValue(context.Background(), transactionRequestValueKey{}, "request-7"))
		defer cancel()
		called := time.Now()
		err := withinTransaction(ctx, &transactionLifecycleDB{tx: tx}, options, func(pgx.Tx) error {
			cancel()
			return ctx.Err()
		})
		returned := time.Now()
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("withinTransaction = %v, want the cancellation", err)
		}
		if tx.count("commit") != 0 || len(tx.rollbacks) != 1 {
			t.Fatalf("commits = %d, rollbacks = %d; want 0 and 1", tx.count("commit"), len(tx.rollbacks))
		}
		rollback := tx.rollbacks[0]
		if rollback.err != nil {
			t.Fatalf("rollback started on a done context: %v", rollback.err)
		}
		deadline, ok := rollback.ctx.Deadline()
		if !ok || deadline.Before(called) || deadline.After(returned.Add(transactionCleanupTimeout)) {
			t.Fatalf("rollback deadline = %v (set %v), want within %v of the call", deadline, ok, transactionCleanupTimeout)
		}
		if got := rollback.ctx.Value(transactionRequestValueKey{}); got != "request-7" {
			t.Fatalf("rollback context value = %v, want the request's", got)
		}
	})

	t.Run("begin and commit failures are labelled", func(t *testing.T) {
		beginErr := errors.New("pool exhausted")
		operationCalled := false
		err := withinTransaction(context.Background(), &transactionLifecycleDB{beginErr: beginErr}, options, func(pgx.Tx) error {
			operationCalled = true
			return nil
		})
		if !errors.Is(err, beginErr) || !strings.HasPrefix(err.Error(), "begin network flow PostgreSQL transaction: ") || operationCalled {
			t.Fatalf("begin failure = %v (operation called %v); want a labelled error and no operation", err, operationCalled)
		}

		commitErr := errors.New("connection lost")
		tx := &transactionLifecycleTx{commitErr: commitErr}
		err = withinTransaction(context.Background(), &transactionLifecycleDB{tx: tx}, options, func(pgx.Tx) error { return nil })
		if !errors.Is(err, commitErr) || !strings.HasPrefix(err.Error(), "commit network flow PostgreSQL transaction: ") {
			t.Fatalf("commit failure = %v, want a labelled error", err)
		}
		if got := tx.count("commit"); got != 1 {
			t.Fatalf("commits = %d, want 1", got)
		}
	})
}

type transactionLifecycleDB struct {
	dbport.DB
	tx       pgx.Tx
	beginErr error
	calls    []string
}

func (db *transactionLifecycleDB) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	db.calls = append(db.calls, "begin")
	return db.tx, db.beginErr
}

type transactionLifecycleTx struct {
	pgx.Tx
	calls       []string
	commitErr   error
	rollbackErr error
	rollbacks   []transactionRollbackCall
}

// transactionRollbackCall is a rollback's context and that context's state at
// the moment the rollback was called.
type transactionRollbackCall struct {
	ctx context.Context
	err error
}

func (tx *transactionLifecycleTx) count(call string) int {
	n := 0
	for _, got := range tx.calls {
		if got == call {
			n++
		}
	}
	return n
}

func (tx *transactionLifecycleTx) Commit(context.Context) error {
	tx.calls = append(tx.calls, "commit")
	return tx.commitErr
}

func (tx *transactionLifecycleTx) Rollback(ctx context.Context) error {
	tx.calls = append(tx.calls, "rollback")
	tx.rollbacks = append(tx.rollbacks, transactionRollbackCall{ctx: ctx, err: ctx.Err()})
	return tx.rollbackErr
}
