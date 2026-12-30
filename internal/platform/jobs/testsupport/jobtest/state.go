package jobtest

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

// Attempt describes the attempt that a started job runs. A nil AttemptID is a
// random one. UpdatedAt stays as it is when zero.
type Attempt struct {
	AttemptID      uuid.UUID
	StartedAt      time.Time
	UpdatedAt      time.Time
	LeaseExpiresAt time.Time
}

// StartJob puts a job into the running state of an attempt that no runner of
// the test holds.
func StartJob(t testing.TB, db any, jobID uuid.UUID, attempt Attempt) {
	t.Helper()
	if attempt.AttemptID == uuid.Nil {
		attempt.AttemptID = uuid.New()
	}
	var updatedAt any
	if !attempt.UpdatedAt.IsZero() {
		updatedAt = attempt.UpdatedAt
	}
	changeJob(t, db, "start job", sqlshape.Command(`
UPDATE jobs
   SET status = 'running',
       started_at = $2,
       updated_at = COALESCE($3::timestamptz, updated_at),
       handler_attempt_id = $4,
       handler_lease_expires_at = $5
 WHERE job_id = $1
`), jobID, attempt.StartedAt, updatedAt, attempt.AttemptID, attempt.LeaseExpiresAt)
}

// EndLease makes the lease of a running job's attempt a thing of the past.
func EndLease(t testing.TB, db any, jobID uuid.UUID) {
	t.Helper()
	changeJob(t, db, "end job lease", sqlshape.Command(`
UPDATE jobs
   SET handler_lease_expires_at = clock_timestamp() - interval '1 second'
 WHERE job_id = $1
   AND handler_attempt_id IS NOT NULL
`), jobID)
}

// EndLeaseSinceTransactionStart ends the lease at an instant after the
// caller's transaction started and before now, so a reader that takes the
// transaction's start for the current time would still find it live.
func EndLeaseSinceTransactionStart(t testing.TB, tx any, jobID uuid.UUID) {
	t.Helper()
	var afterStart, beforeNow bool
	if err := fixturesql.QueryRow(tx, sqlshape.Command(`
UPDATE jobs
   SET handler_lease_expires_at = transaction_timestamp() + (clock_timestamp() - transaction_timestamp()) / 2
 WHERE job_id = $1
RETURNING handler_lease_expires_at > transaction_timestamp(), handler_lease_expires_at < clock_timestamp()
`), []any{jobID}, &afterStart, &beforeNow); err != nil {
		t.Fatalf("end job lease since transaction start: %v", err)
	}
	if !afterStart || !beforeNow {
		t.Fatalf("job lease ends after transaction start: %t, before now: %t", afterStart, beforeNow)
	}
}

// SetFailureCount records how many attempts of a job have failed.
func SetFailureCount(t testing.TB, db any, jobID uuid.UUID, failures int) {
	t.Helper()
	changeJob(t, db, "set job failure count", sqlshape.Command(`
UPDATE jobs SET handler_failure_count = $2 WHERE job_id = $1
`), jobID, failures)
}

// DeferJobs lets no runner claim the jobs before an instant.
func DeferJobs(t testing.TB, db any, until time.Time, jobIDs ...uuid.UUID) {
	t.Helper()
	for _, jobID := range jobIDs {
		changeJob(t, db, "defer job", sqlshape.Command(`
UPDATE jobs SET handler_next_attempt_at = $2 WHERE job_id = $1
`), jobID, until)
	}
}

// ReleaseDeferredJobs lets a runner claim the jobs again.
func ReleaseDeferredJobs(t testing.TB, db any, jobIDs ...uuid.UUID) {
	t.Helper()
	for _, jobID := range jobIDs {
		changeJob(t, db, "release deferred job", sqlshape.Command(`
UPDATE jobs SET handler_next_attempt_at = NULL WHERE job_id = $1
`), jobID)
	}
}

// RequestCancel records a cancellation request without the transition that
// the job manager validates.
func RequestCancel(t testing.TB, db any, jobID uuid.UUID) {
	t.Helper()
	changeJob(t, db, "request job cancellation", sqlshape.Command(`
UPDATE jobs SET status = 'cancel_requested', cancelable = false WHERE job_id = $1
`), jobID)
}

// changeJob runs a statement whose first argument names the one job it must
// change.
func changeJob(t testing.TB, db any, what string, statement sqlshape.Statement, jobID uuid.UUID, args ...any) {
	t.Helper()
	fixturesql.Change(t, db, what+" "+jobID.String(), statement, append([]any{jobID}, args...)...)
}
