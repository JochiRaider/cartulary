package authn

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type requestValueKey struct{}

// lifecycleTx records how a transaction ended. Methods it does not override
// panic through the nil embedded interface.
type lifecycleTx struct {
	pgx.Tx
	commitErr error
	queryErr  error
	exists    bool
	commits   int
	rollbacks []rollbackCall
}

// rollbackCall is a rollback's context and that context's state when the
// rollback ran.
type rollbackCall struct {
	ctx context.Context
	err error
}

func (tx *lifecycleTx) Commit(context.Context) error {
	tx.commits++
	return tx.commitErr
}

func (tx *lifecycleTx) Rollback(ctx context.Context) error {
	tx.rollbacks = append(tx.rollbacks, rollbackCall{ctx: ctx, err: ctx.Err()})
	if tx.commits > 0 {
		return pgx.ErrTxClosed
	}
	return nil
}

func (tx *lifecycleTx) QueryRow(context.Context, string, ...any) pgx.Row {
	return existsRow{exists: tx.exists, err: tx.queryErr}
}

type existsRow struct {
	exists bool
	err    error
}

func (row existsRow) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	*dest[0].(*bool) = row.exists
	return nil
}

type lifecycleDB struct {
	dbport.DB
	tx       *lifecycleTx
	beginErr error
	options  []pgx.TxOptions
}

func (db *lifecycleDB) BeginTx(_ context.Context, options pgx.TxOptions) (pgx.Tx, error) {
	db.options = append(db.options, options)
	if db.beginErr != nil {
		return nil, db.beginErr
	}
	return db.tx, nil
}

// TestStoreTransactionsOwnTheirLifecycle pins the one transaction runner every
// store write uses: commit only after the operation succeeds, roll back on
// every other exit on a context that survives request cancellation, keeps
// request values and is bounded, and label begin and commit failures.
func TestStoreTransactionsOwnTheirLifecycle(t *testing.T) {
	options := pgx.TxOptions{IsoLevel: pgx.ReadCommitted}

	t.Run("success commits once and returns the value", func(t *testing.T) {
		db := &lifecycleDB{tx: &lifecycleTx{}}
		got, err := inTxResult(context.Background(), db, options, "probe transaction", func(pgx.Tx) (string, error) {
			return "committed", nil
		})
		if err != nil || got != "committed" {
			t.Fatalf("inTxResult = %q, %v", got, err)
		}
		if db.tx.commits != 1 {
			t.Fatalf("commits = %d, want 1", db.tx.commits)
		}
		if len(db.options) != 1 || db.options[0] != options {
			t.Fatalf("begin options = %#v, want %#v", db.options, options)
		}
	})

	t.Run("an operation error rolls back without committing", func(t *testing.T) {
		db := &lifecycleDB{tx: &lifecycleTx{}}
		domainErr := errors.New("domain refusal")
		got, err := inTxResult(context.Background(), db, options, "probe transaction", func(pgx.Tx) (string, error) {
			return "", domainErr
		})
		if err != domainErr || got != "" {
			t.Fatalf("inTxResult = %q, %v; want the operation's error unchanged", got, err)
		}
		if db.tx.commits != 0 || len(db.tx.rollbacks) != 1 {
			t.Fatalf("commits = %d, rollbacks = %d; want 0 and 1", db.tx.commits, len(db.tx.rollbacks))
		}
	})

	t.Run("the rollback outlives request cancellation, is bounded and keeps request values", func(t *testing.T) {
		db := &lifecycleDB{tx: &lifecycleTx{}}
		ctx, cancel := context.WithCancel(context.WithValue(context.Background(), requestValueKey{}, "request-7"))
		called := time.Now()
		err := inTx(ctx, db, options, "probe transaction", func(pgx.Tx) error {
			cancel()
			return ctx.Err()
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("inTx = %v, want the cancellation", err)
		}
		if len(db.tx.rollbacks) != 1 {
			t.Fatalf("rollbacks = %d, want 1", len(db.tx.rollbacks))
		}
		rollback := db.tx.rollbacks[0]
		if rollback.err != nil {
			t.Fatalf("rollback ran on a done context: %v", rollback.err)
		}
		deadline, ok := rollback.ctx.Deadline()
		if !ok || deadline.Before(called) || deadline.After(time.Now().Add(cleanupTimeout)) {
			t.Fatalf("rollback deadline = %v (set %v), want within %v of the call", deadline, ok, cleanupTimeout)
		}
		if got := rollback.ctx.Value(requestValueKey{}); got != "request-7" {
			t.Fatalf("rollback context value = %v, want the request's", got)
		}
	})

	t.Run("begin and commit failures name the transaction", func(t *testing.T) {
		beginErr := errors.New("pool exhausted")
		db := &lifecycleDB{beginErr: beginErr}
		called := false
		err := inTx(context.Background(), db, options, "probe transaction", func(pgx.Tx) error {
			called = true
			return nil
		})
		if !errors.Is(err, beginErr) || !strings.HasPrefix(err.Error(), "begin probe transaction: ") || called {
			t.Fatalf("begin failure = %v (operation called %v)", err, called)
		}

		commitErr := errors.New("connection lost")
		db = &lifecycleDB{tx: &lifecycleTx{commitErr: commitErr}}
		got, err := inTxResult(context.Background(), db, options, "probe transaction", func(pgx.Tx) (string, error) {
			return "uncommitted", nil
		})
		if !errors.Is(err, commitErr) || !strings.HasPrefix(err.Error(), "commit probe transaction: ") || got != "" {
			t.Fatalf("commit failure = %q, %v; want no value and a labelled error", got, err)
		}
	})
}

// TestEnterpriseBindingChecksReturnQueryErrors pins that the binding create and
// rotate guards never read a failed query as "no active binding".
func TestEnterpriseBindingChecksReturnQueryErrors(t *testing.T) {
	ctx := context.Background()
	userID, providerID := uuid.New(), uuid.New()
	checks := []struct {
		name  string
		label string
		check func(pgx.Tx) (bool, error)
	}{
		{
			name:  "user and provider",
			label: "check active enterprise binding for user and provider: ",
			check: func(tx pgx.Tx) (bool, error) {
				return hasActiveEnterpriseBindingForUserProviderTx(ctx, tx, userID, providerID)
			},
		},
		{
			name:  "provider subject",
			label: "check active enterprise binding for provider subject: ",
			check: func(tx pgx.Tx) (bool, error) {
				return hasActiveEnterpriseBindingForProviderSubjectTx(ctx, tx, providerID, "subject-1")
			},
		},
	}
	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			queryErr := errors.New("current transaction is aborted")
			exists, err := tc.check(&lifecycleTx{exists: true, queryErr: queryErr})
			if !errors.Is(err, queryErr) || !strings.HasPrefix(err.Error(), tc.label) || exists {
				t.Fatalf("failed check = %v, %v; want false and an error naming the check", exists, err)
			}
			for _, want := range []bool{true, false} {
				exists, err := tc.check(&lifecycleTx{exists: want})
				if err != nil || exists != want {
					t.Fatalf("check = %v, %v; want %v", exists, err, want)
				}
			}
		})
	}
}
