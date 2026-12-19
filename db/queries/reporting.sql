-- name: GetReportingSnapshot :one
SELECT s.snapshot_id, s.incident_id, s.created_by_user_id, s.client_txn_id, s.snapshot_at,
       s.source_change_set_high_watermark, s.derivation_version, s.source_capture_sha256,
       s.source_boundary_json, (p.request_json->'source_capture')::jsonb AS source_capture_json, s.create_job_id, s.created_at
  FROM reporting_snapshots s JOIN reporting_job_payloads p ON p.job_id=s.create_job_id
 WHERE s.snapshot_id = $1;

-- name: CreateReportingSnapshot :one
INSERT INTO reporting_snapshots (
    snapshot_id, incident_id, created_by_user_id, client_txn_id, snapshot_at,
    source_change_set_high_watermark, derivation_version, source_capture_sha256,
    source_boundary_json, create_job_id, created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $5)
RETURNING snapshot_id;

-- name: GetReportingRelease :one
SELECT *
  FROM reporting_releases
 WHERE release_id = $1;

-- name: GetReportingReleaseForUpdate :one
SELECT *
  FROM reporting_releases
 WHERE release_id = $1
 FOR UPDATE;

-- name: ListIncidentReportingReleases :many
-- One page of an incident's releases, newest first: created_at descending,
-- then release_id descending, after the cursor's last listed release.
SELECT *
  FROM reporting_releases
 WHERE incident_id = sqlc.arg(incident_id)
   AND (sqlc.narg(after_created_at)::timestamptz IS NULL
        OR (created_at, release_id) < (sqlc.narg(after_created_at)::timestamptz, sqlc.narg(after_release_id)::uuid))
 ORDER BY created_at DESC, release_id DESC
 LIMIT sqlc.arg(page_limit);

-- name: GetReportingReleaseByCreateJob :one
SELECT *
  FROM reporting_releases
 WHERE create_job_id = $1;

-- name: CreateReportingRelease :one
INSERT INTO reporting_releases (
    release_id, incident_id, snapshot_id, created_by_user_id, client_txn_id, release_scope, release_state,
    snapshot_at, source_change_set_high_watermark, derivation_version, export_model_sha256,
    template_id, template_version, redaction_profile_id, redaction_profile_version, redaction_profile_sha256,
    output_kind, output_options, graph_projection_refs, render_admitted_at,
    output_media_type, output_sha256, redaction_manifest_sha256, redaction_manifest_json,
    create_job_id, recipient_partition_refs, approved_at, created_at, updated_at
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11,
    $12, $13, $14, $15, $16,
    $17, $18, $19, $20,
    $21, $22, $23, $24,
    $25, $26, $27, $28, $28
)
RETURNING *;

-- name: CreateRenderFailedReportingRelease :one
INSERT INTO reporting_releases (
    release_id, incident_id, snapshot_id, created_by_user_id, client_txn_id, release_scope, release_state,
    snapshot_at, source_change_set_high_watermark, derivation_version, export_model_sha256,
    template_id, template_version, redaction_profile_id, redaction_profile_version, redaction_profile_sha256,
    output_kind, output_options, graph_projection_refs, render_admitted_at,
    output_media_type, output_sha256, redaction_manifest_sha256, redaction_manifest_json,
    create_job_id, render_failed_reason_code, recipient_partition_refs, created_at, updated_at
)
VALUES (
    $1, $2, $3, $4, $5, $6, 'render_failed',
    $7, $8, $9, $10,
    $11, $12, $13, $14, $15,
    $16, $17, $18, $19,
    NULL, NULL, NULL, NULL,
    $20, $21, $22, $23, $23
)
RETURNING *;

-- name: InsertReportingReleaseApproval :exec
INSERT INTO reporting_release_approvals (
    release_id, actor_user_id, approval_role, reason, approval_tuple_json,
    redaction_profile_sha256, output_sha256, redaction_manifest_sha256, created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: ReportingReleaseApprovalExists :one
SELECT EXISTS (
    SELECT 1
      FROM reporting_release_approvals
     WHERE release_id = $1
       AND actor_user_id = $2
       AND approval_role = $3
);

-- name: ListReportingReleaseApprovals :many
SELECT approval_role, actor_user_id
  FROM reporting_release_approvals
 WHERE release_id = $1
 ORDER BY approval_role ASC, created_at ASC, approval_id ASC;

-- name: InvalidateSupersededReportingReleases :exec
UPDATE reporting_releases
   SET release_state = 'invalidated',
       invalidated_at = COALESCE(invalidated_at, $12),
       invalidation_reason = COALESCE(invalidation_reason, 'superseded_by_new_render'),
       updated_at = $12
 WHERE snapshot_id = $1
   AND output_kind = $2
   AND release_scope = $3
   AND template_id = $4
   AND template_version = $5
   AND redaction_profile_id = $6
   AND redaction_profile_version = $7
   AND recipient_partition_refs = $8
   AND output_options = $9
   AND graph_projection_refs = $10
   AND release_id <> $11
   AND release_state IN ('pending_approval', 'approved', 'published');

-- name: UpdateReportingReleaseState :one
UPDATE reporting_releases
   SET release_state = $2,
       approved_at = CASE WHEN $2 = 'approved' THEN COALESCE(approved_at, $3) ELSE approved_at END,
       published_at = CASE WHEN $2 = 'published' THEN COALESCE(published_at, $3) ELSE published_at END,
       updated_at = $3
 WHERE release_id = $1
RETURNING *;

-- name: InvalidateReportingRelease :one
UPDATE reporting_releases
   SET release_state = 'invalidated',
       invalidated_at = COALESCE(invalidated_at, $2),
       invalidation_reason = COALESCE($3, invalidation_reason, 'explicit_invalidation'),
       updated_at = $2
 WHERE release_id = $1
RETURNING *;

-- name: CreateReportingJobPayload :exec
INSERT INTO reporting_job_payloads (
    job_id, job_kind, incident_id, actor_user_id, request_json, created_at, updated_at, admitted_profile_sha256, admitted_graph_sources_sha256, admitted_template_manifest_sha256
)
VALUES ($1, $2, $3, $4, $5, $6, $6, $7, $8, $9);

-- name: GetReportingJobPayload :one
SELECT job_id, job_kind, incident_id, actor_user_id, request_json, created_at, updated_at, admitted_profile_sha256, admitted_graph_sources_sha256, admitted_template_manifest_sha256
  FROM reporting_job_payloads
 WHERE job_id = $1;
