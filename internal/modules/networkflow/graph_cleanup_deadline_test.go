package networkflow

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type stalledCleanupDatabase struct {
	dbport.DB
	tx *stalledCleanupTransaction
}

func (db stalledCleanupDatabase) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return db.tx, nil
}

type stalledCleanupTransaction struct {
	pgx.Tx
	deadline  time.Time
	rollbacks []transactionRollbackCall
}

func (tx *stalledCleanupTransaction) QueryRow(ctx context.Context, _ string, _ ...any) pgx.Row {
	return stalledCleanupRow{tx: tx, ctx: ctx}
}

type stalledCleanupRow struct {
	tx  *stalledCleanupTransaction
	ctx context.Context
}

func (row stalledCleanupRow) Scan(...any) error {
	var ok bool
	row.tx.deadline, ok = row.ctx.Deadline()
	if !ok {
		return errors.New("cleanup query has no deadline")
	}
	<-row.ctx.Done()
	return row.ctx.Err()
}
func (tx *stalledCleanupTransaction) Rollback(ctx context.Context) error {
	tx.rollbacks = append(tx.rollbacks, transactionRollbackCall{ctx: ctx, err: ctx.Err()})
	return nil
}

type cleanupRequestValueKey struct{}

// assertCleanupDatabaseDeadline pins that a sweep whose deadline expires inside
// a candidate transaction returns the deadline and still rolls the transaction
// back on a live, bounded context that keeps the caller's values.

func assertCleanupDatabaseDeadline(t *testing.T) {
	tx := &stalledCleanupTransaction{}
	db := stalledCleanupDatabase{tx: tx}
	service, err := newGraphResultCleanupService(db, &store{})
	if err != nil {
		t.Fatal(err)
	}
	service.maximumDuration = 10 * time.Millisecond
	started := time.Now()
	ctx := context.WithValue(context.Background(), cleanupRequestValueKey{}, "sweep-3")
	result, err := service.SweepGraphResults(ctx, started, nil)
	returned := time.Now()
	if !errors.Is(err, context.DeadlineExceeded) || tx.deadline.IsZero() || len(tx.rollbacks) != 1 || result.Examined != 0 || returned.Sub(started) > time.Second {
		t.Fatalf("stalled cleanup escaped deadline: %#v %v %#v", result, err, tx)
	}
	rollback := tx.rollbacks[0]
	if rollback.err != nil {
		t.Fatalf("cleanup rollback started on a done context: %v", rollback.err)
	}
	deadline, ok := rollback.ctx.Deadline()
	if !ok || deadline.Before(started) || deadline.After(returned.Add(transactionCleanupTimeout)) {
		t.Fatalf("cleanup rollback deadline = %v (set %v), want within %v of the sweep", deadline, ok, transactionCleanupTimeout)
	}
	if got := rollback.ctx.Value(cleanupRequestValueKey{}); got != "sweep-3" {
		t.Fatalf("cleanup rollback context value = %v, want the caller's", got)
	}
}
