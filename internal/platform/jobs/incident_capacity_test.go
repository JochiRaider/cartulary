package jobs_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// TestIncidentJobCapacityNeedsReadCommitted_Integration pins the condition the
// capacity step's guarantee rests on: its count, taken after the lock, must
// see the Jobs committed while it waited, which only read committed does. The
// step counts in such a transaction and refuses every other level.
func TestIncidentJobCapacityNeedsReadCommitted_Integration(t *testing.T) {
	ctx := context.Background()
	manager, actorID, incidentID, pool := newJobsHarnessWithPool(t, "jobs-incident-capacity", func() time.Time { return time.Now().UTC() })
	value, present := testJobCompositions.Load(manager)
	if !present {
		t.Fatal("test Jobs composition is unavailable")
	}
	transactions := value.(testJobComposition).transactions
	if _, err := enqueueTestJob(t, manager, jobs.EnqueueParams{
		JobKind:           testJobKind,
		Scope:             jobs.Scope{Kind: jobs.ScopeKindIncident, IncidentID: &incidentID},
		SubmittedByUserID: actorID,
		Cancelable:        true,
		Progress:          jobs.Progress{Completed: 0},
	}); err != nil {
		t.Fatalf("create incident job: %v", err)
	}
	for _, level := range []pgx.TxIsoLevel{pgx.ReadCommitted, pgx.RepeatableRead, pgx.Serializable} {
		t.Run(string(level), func(t *testing.T) {
			tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: level})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			count, err := transactions.HoldIncidentJobCapacityTx(ctx, tx, incidentID, testJobKind, 4)
			switch {
			case level == pgx.ReadCommitted && (err != nil || count != 1):
				t.Fatalf("read committed: count %d, %v; want 1", count, err)
			case level != pgx.ReadCommitted && err == nil:
				t.Fatalf("the capacity step counted in a %s transaction", level)
			}
		})
	}
}
