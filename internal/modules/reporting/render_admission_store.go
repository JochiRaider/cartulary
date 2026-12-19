package reporting

import (
	"context"
	"errors"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func readRenderAdmissionTx(ctx context.Context, jobReader jobs.RetainedJobReader, tx pgx.Tx, jobID uuid.UUID) (renderAdmission, string, error) {
	a, digest, _, err := readRetainedRenderTx(ctx, jobReader, tx, jobID)
	return a, digest, err
}

// readRetainedRenderTx reads and validates one render admission, and returns
// the retained Job it validated the admission against, so readiness reads that
// Job once (G-33).
func readRetainedRenderTx(ctx context.Context, jobReader jobs.RetainedJobReader, tx pgx.Tx, jobID uuid.UUID) (renderAdmission, string, jobs.RetainedExtensionJob, error) {
	var raw []byte
	var digest, kind, profileSHA, templateSHA, graphSHA string
	var incident, actor uuid.UUID
	var at time.Time
	err := tx.QueryRow(ctx, `SELECT request_json,render_admission_sha256,job_kind,incident_id,actor_user_id,created_at,admitted_profile_sha256,admitted_template_manifest_sha256,admitted_graph_sources_sha256 FROM reporting_job_payloads WHERE job_id=$1 AND job_kind='release_create'`, jobID).Scan(&raw, &digest, &kind, &incident, &actor, &at, &profileSHA, &templateSHA, &graphSHA)
	if errors.Is(err, pgx.ErrNoRows) {
		return renderAdmission{}, "", jobs.RetainedExtensionJob{}, retainedRenderInputMissing()
	}
	if err != nil {
		return renderAdmission{}, "", jobs.RetainedExtensionJob{}, err
	}
	a, err := decodeRenderAdmission(raw, digest, jobID, incident, actor, at)
	if err != nil {
		return a, "", jobs.RetainedExtensionJob{}, retainedRenderInputMismatch()
	}
	if a.ProfileSHA256 != profileSHA || a.TemplateSHA256 != templateSHA || a.GraphSourcesSHA256 != graphSHA || kind != "release_create" {
		return a, "", jobs.RetainedExtensionJob{}, retainedRenderInputMismatch()
	}
	retained, err := jobReader.ReadRetainedExtensionJob(ctx, tx, jobID)
	if err != nil {
		return a, "", jobs.RetainedExtensionJob{}, err
	}
	if err := validateRenderJobAdmission(a, jobID, retained); err != nil {
		return a, "", jobs.RetainedExtensionJob{}, retainedRenderInputMismatch()
	}
	d, err := readSnapshotDescriptorTx(ctx, jobReader, tx, uuid.MustParse(a.SnapshotID))
	if errors.Is(err, ErrNotFound) {
		return a, "", jobs.RetainedExtensionJob{}, retainedRenderInputMissing()
	}
	var unsupported *UnsupportedSnapshotDerivationError
	if errors.As(err, &unsupported) {
		return a, "", jobs.RetainedExtensionJob{}, retainedRenderInputMismatch()
	}
	if err != nil {
		return a, "", jobs.RetainedExtensionJob{}, err
	}
	if d.Incident.String() != a.IncidentID || !d.At.Equal(a.SnapshotAt) || d.Boundary != a.SourceChangeSetHighWatermark ||
		d.Derivation != a.DerivationVersion || d.CaptureSHA256 != a.SourceCaptureSHA256 || !sameReportingValue(d.ReferencePacks, a.ReferencePacks) {
		return a, "", jobs.RetainedExtensionJob{}, retainedRenderInputMismatch()
	}
	return a, digest, retained, nil
}

func validateRenderJobAdmission(a renderAdmission, id uuid.UUID, retained jobs.RetainedExtensionJob) error {
	invalid := errors.New("reporting: render recipe differs from Jobs admission")
	incident, err := uuid.Parse(a.IncidentID)
	if err != nil {
		return invalid
	}
	actor, err := uuid.Parse(a.ActorUserID)
	if err != nil {
		return invalid
	}
	at, err := time.Parse(reportingTimestampLayout, a.Identity.RenderAdmittedAt)
	if err != nil {
		return invalid
	}
	kind, route, scopeKey := ReleaseCreateJobKind, "releases.create", a.SnapshotID
	r := retained.Resource
	if r.JobID != id.String() || retained.JobKind != kind || retained.HandlerName != JobWorkerKind || retained.OwnerProfileID != ProfileID ||
		r.AuthPolicy != jobs.AuthPolicyIncidentMembership || r.Scope.Kind != jobs.ScopeKindIncident || r.Scope.IncidentID == nil || *r.Scope.IncidentID != incident ||
		r.SubmittedByUserID == nil || *r.SubmittedByUserID != a.ActorUserID || !r.SubmittedAt.Equal(at) {
		return invalid
	}
	if retained.ExpiredAt != nil {
		if r.Status != jobs.StatusSucceeded && r.Status != jobs.StatusFailed && r.Status != jobs.StatusCanceled ||
			len(retained.IdempotencyIdentity) != 0 || retained.RequestSHA256 != "" || retained.RouteKey != "" || retained.ScopeKey != "" {
			return invalid
		}
		return nil
	}
	expected, err := jobs.NewExtensionJobAdmission(ProfileID, jobs.NewRouteIdempotencyKey(route, actor, scopeKey, a.ClientTxnID), jobs.Scope{Kind: jobs.ScopeKindIncident, IncidentID: &incident}, a.NormalizedRequest)
	if err != nil || retained.RequestSHA256 != expected.NormalizedRequestSHA256 || retained.RouteKey != expected.IdempotencyRouteKey ||
		retained.ScopeKey != expected.IdempotencyScopeKey || !equalFrozenJSON(retained.IdempotencyIdentity, expected.IdempotencyIdentity) {
		return invalid
	}
	return nil
}
