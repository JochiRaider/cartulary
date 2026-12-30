package jobtest

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

// ExpireJobs ends the public retention of finished jobs. The rows stay until
// the expiry pass compacts them.
func ExpireJobs(t testing.TB, db any, jobIDs ...uuid.UUID) {
	t.Helper()
	for _, jobID := range jobIDs {
		changeJob(t, db, "expire job", sqlshape.Command(`
UPDATE jobs
   SET retained_until = now() - interval '1 second'
 WHERE job_id = $1
   AND finished_at IS NOT NULL
`), jobID)
	}
}

// ExpireJobFinishedAgo dates a finished job back as a whole, so that its
// retention ended in the ordinary course.
func ExpireJobFinishedAgo(t testing.TB, db any, jobID uuid.UUID, age time.Duration) {
	t.Helper()
	changeJob(t, db, "date finished job back", sqlshape.Command(`
UPDATE jobs
   SET submitted_at = now() - $2::bigint * interval '1 microsecond',
       started_at = now() - $2::bigint * interval '1 microsecond',
       finished_at = now() - $2::bigint * interval '1 microsecond',
       updated_at = now() - $2::bigint * interval '1 microsecond',
       retained_until = now() - interval '1 second'
 WHERE job_id = $1
   AND finished_at IS NOT NULL
`), jobID, age.Microseconds())
}

// ExpireAsCanceled finishes a job as canceled some time ago and ends its
// public retention.
func ExpireAsCanceled(t testing.TB, db any, jobID uuid.UUID, age time.Duration) {
	t.Helper()
	changeJob(t, db, "expire job as canceled", sqlshape.Command(`
UPDATE jobs
   SET status = 'canceled',
       finished_at = now() - $2::bigint * interval '1 microsecond',
       updated_at = now() - $2::bigint * interval '1 microsecond',
       retained_until = now() - interval '1 second',
       result_summary_json = '{"code":"job_canceled","message":"Job canceled."}',
       handler_attempt_id = NULL,
       handler_lease_expires_at = NULL,
       handler_next_attempt_at = NULL
 WHERE job_id = $1
`), jobID, age.Microseconds())
}

// CompactJob leaves the tombstone that the expiry pass leaves of a finished
// job: its payload, its public response and its idempotency identity are
// erased. It runs no expiry pass and changes no clock.
func CompactJob(t testing.TB, db any, jobID uuid.UUID) {
	t.Helper()
	changeJob(t, db, "compact job", sqlshape.Command(`
UPDATE jobs
   SET retained_until = finished_at,
       expired_at = now(),
       handler_payload_json = NULL,
       handler_attempt_id = NULL,
       handler_lease_expires_at = NULL,
       handler_failure_count = 0,
       handler_next_attempt_at = NULL,
       handler_last_attempted_at = NULL,
       handler_last_error = NULL,
       result_summary_json = NULL,
       error_summary_json = NULL,
       message = NULL,
       extension_idempotency_identity = NULL,
       extension_idempotency_route_key = NULL,
       extension_idempotency_scope_key = NULL,
       extension_normalized_request_sha256 = NULL
 WHERE job_id = $1
   AND finished_at IS NOT NULL
`), jobID)
}
