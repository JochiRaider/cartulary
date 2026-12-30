// Package jobtest writes rows of the jobs table for tests: jobs that no
// handler admitted, and states that a test cannot reach or wait for through
// the job manager. It starts no runner and changes no clock.
package jobtest

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

// Job describes one queued job to insert. A nil IncidentID makes it a
// deployment job. SubmittedAt is the database clock when zero.
type Job struct {
	JobID          uuid.UUID
	IncidentID     uuid.UUID
	SubmittedBy    uuid.UUID
	SubmittedAt    time.Time
	HandlerName    string
	JobKind        string
	ProgressUnitID string
}

// InsertQueuedJob inserts one queued, cancelable job without a payload. An
// incident job is readable by the incident's members, a deployment job by its
// submitter and deployment administrators.
func InsertQueuedJob(t testing.TB, db any, job Job) {
	t.Helper()
	var incidentID, submittedAt any
	if job.IncidentID != uuid.Nil {
		incidentID = job.IncidentID
	}
	if !job.SubmittedAt.IsZero() {
		submittedAt = job.SubmittedAt
	}
	fixturesql.Change(t, db, "insert queued job", sqlshape.Command(`
INSERT INTO jobs (
    job_id, scope_kind, incident_id, status, cancelable, submitted_by_user_id,
    submitted_at, updated_at, progress_completed, auth_policy,
    handler_name, job_kind, progress_unit_id
)
VALUES (
    $1, CASE WHEN $2::uuid IS NULL THEN 'deployment' ELSE 'incident' END, $2, 'queued', true, $3,
    COALESCE($4::timestamptz, now()), COALESCE($4::timestamptz, now()), 0,
    CASE WHEN $2::uuid IS NULL THEN 'submitter_or_deployment_admin' ELSE 'incident_membership' END,
    $5, $6, $7
)
`), job.JobID, incidentID, job.SubmittedBy, submittedAt, job.HandlerName, job.JobKind, job.ProgressUnitID)
}

// Copy describes how a copied job differs from its source. An empty member
// keeps the source's value. A copy of another incident names that incident in
// its handler payload too, and a copy with a terminal status is a finished job
// whose public result is still retained.
type Copy struct {
	JobID          uuid.UUID
	IncidentID     uuid.UUID
	Status         string
	JobKind        string
	OwnerProfileID string
	NotCancelable  bool
}

// CopyJob inserts a copy of an existing job.
func CopyJob(t testing.TB, db any, sourceID uuid.UUID, duplicate Copy) {
	t.Helper()
	var incidentID any
	if duplicate.IncidentID != uuid.Nil {
		incidentID = duplicate.IncidentID
	}
	fixturesql.Change(t, db, "copy job", sqlshape.Command(`
INSERT INTO jobs
SELECT fixture.*
  FROM jobs source
 CROSS JOIN LATERAL (
       SELECT COALESCE(NULLIF($3, ''), source.status) AS status,
              COALESCE($4::uuid, source.incident_id) AS incident_id
 ) wanted
 CROSS JOIN LATERAL jsonb_populate_record(source, jsonb_build_object(
       'job_id', $2::uuid,
       'status', wanted.status,
       'incident_id', wanted.incident_id,
       'job_kind', COALESCE(NULLIF($5, ''), source.job_kind),
       'extension_owner_profile_id', COALESCE(NULLIF($6, ''), source.extension_owner_profile_id),
       'cancelable', source.cancelable AND NOT $7::boolean,
       'handler_payload_json',
       source.handler_payload_json || jsonb_build_object('incident_id', wanted.incident_id)
 )) open_job
 CROSS JOIN LATERAL jsonb_populate_record(open_job, CASE
       WHEN wanted.status IN ('succeeded', 'failed', 'canceled') THEN jsonb_build_object(
            'handler_attempt_id', NULL,
            'handler_lease_expires_at', NULL,
            'progress_completed', 1,
            'finished_at', now(),
            'retained_until', now() + interval '1 day',
            'result_summary_json', CASE WHEN wanted.status = 'failed' THEN NULL ELSE '{}'::jsonb END,
            'error_summary_json', CASE WHEN wanted.status = 'failed' THEN '{}'::jsonb END)
       ELSE '{}'::jsonb
 END) fixture
 WHERE source.job_id = $1
`), sourceID, duplicate.JobID, duplicate.Status, incidentID, duplicate.JobKind, duplicate.OwnerProfileID, duplicate.NotCancelable)
}
