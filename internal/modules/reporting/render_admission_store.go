package reporting

import (
	"context"
	"errors"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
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
	err := tx.QueryRow(ctx, `SELECT request_json,render_admission_sha256,job_kind,incident_id,actor_user_id,created_at,admitted_profile_sha256,admitted_template_manifest_sha256,admitted_graph_sources_sha256 FROM reporting_job_payloads WHERE job_id=$1 AND job_kind IN ('release_create','composition_preview')`, jobID).Scan(&raw, &digest, &kind, &incident, &actor, &at, &profileSHA, &templateSHA, &graphSHA)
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
	if a.ProfileSHA256 != profileSHA || a.TemplateSHA256 != templateSHA || a.GraphSourcesSHA256 != graphSHA ||
		(kind == "release_create") != (a.Identity.ReleaseID != nil) {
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
	if a.Identity.PreviewAttemptID != nil {
		source, err := reportcomposition.PreviewSourceForRenderTx(ctx, tx, jobID)
		if err != nil {
			return a, "", jobs.RetainedExtensionJob{}, retainedCompositionInputError(err)
		}
		if source.PreviewAttemptID.String() != *a.Identity.PreviewAttemptID || source.RenderAttemptID != jobID ||
			source.IncidentID != incident || source.CreatedByUserID != actor || !source.CreatedAt.Equal(at) ||
			a.CompositionID == nil || source.CompositionID.String() != *a.CompositionID ||
			source.SnapshotID != a.SnapshotID || source.DerivationVersion != a.DerivationVersion ||
			source.TemplateID != a.TemplateContract.TemplateID || source.TemplateVersion != a.TemplateContract.TemplateVersion ||
			source.RedactionProfileID != a.Profile.ProfileID || source.RedactionProfileVersion != a.Profile.Version ||
			a.ExpectedProfileSHA256 == nil || source.RedactionProfileSHA256 != *a.ExpectedProfileSHA256 ||
			source.OutputKind != a.OutputKind || source.RenderEnvironmentProfile != "cartulary.reporting.local.v1" ||
			!equalFrozenJSON(source.OutputOptions, a.OutputOptions) || !equalFrozenJSON(source.GraphProjectionRefs, a.GraphProjectionRefs) ||
			!equalFrozenJSON(source.RecipientPartitionRefs, []byte(`[]`)) || !equalFrozenJSON(source.PreviewSourceJSON, a.CompositionJSON) ||
			!equalOptionalString(source.CompositionSHA256, a.CompositionSHA256) {
			return a, "", jobs.RetainedExtensionJob{}, retainedRenderInputMismatch()
		}
	} else if a.CompositionID != nil {
		compositionID, err := uuid.Parse(*a.CompositionID)
		if err != nil {
			return a, "", jobs.RetainedExtensionJob{}, retainedRenderInputMismatch()
		}
		composition, err := reportcomposition.ResolveReleaseTupleTx(ctx, tx, incident, a.TemplateContract.TemplateID, a.TemplateContract.TemplateVersion, reportcomposition.ReleaseTuple{CompositionID: compositionID, CompositionVersion: derefString(a.CompositionVersion), CompositionSHA256: derefString(a.CompositionSHA256)})
		if err != nil {
			return a, "", jobs.RetainedExtensionJob{}, retainedCompositionInputError(err)
		}
		if !equalFrozenJSON(composition, a.CompositionJSON) {
			return a, "", jobs.RetainedExtensionJob{}, retainedRenderInputMismatch()
		}
	}
	return a, digest, retained, nil
}

// retainedRenderPageSize is how many render Jobs readiness reads per page.
const retainedRenderPageSize = 128

// forEachRetainedRenderJobTx visits every retained render Job of one kind in
// Job order, reading keyset pages of pageSize (G-33). The first page and every
// later page have their own statement, so each is a plain range on the primary
// key under a generic plan. A page's rows are closed before any is visited, so
// visit may read through the same transaction.
func forEachRetainedRenderJobTx(ctx context.Context, tx pgx.Tx, kind string, pageSize int, visit func(uuid.UUID) error) error {
	var after *uuid.UUID
	for {
		var rows pgx.Rows
		var err error
		if after == nil {
			rows, err = tx.Query(ctx, `SELECT job_id FROM reporting_job_payloads WHERE job_kind=$1 ORDER BY job_id LIMIT $2`, kind, pageSize)
		} else {
			rows, err = tx.Query(ctx, `SELECT job_id FROM reporting_job_payloads WHERE job_kind=$1 AND job_id>$3 ORDER BY job_id LIMIT $2`, kind, pageSize, *after)
		}
		if err != nil {
			return err
		}
		page, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for _, id := range page {
			if err := visit(id); err != nil {
				return err
			}
		}
		if len(page) < pageSize {
			return nil
		}
		after = &page[len(page)-1]
	}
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
	if a.Identity.PreviewAttemptID != nil {
		if a.CompositionID == nil {
			return invalid
		}
		kind, route, scopeKey = CompositionPreviewJobKind, reportcomposition.PreviewRouteKey, *a.CompositionID
	}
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

func retainedCompositionInputError(err error) error {
	if errors.Is(err, reportcomposition.ErrNotFound) {
		return retainedRenderInputMissing()
	}
	var tuple *reportcomposition.ReleaseTupleError
	if errors.As(err, &tuple) {
		if tuple.Code == reportcomposition.CodeNotFound || tuple.Code == reportcomposition.CodeVersionNotFound {
			return retainedRenderInputMissing()
		}
		return retainedRenderInputMismatch()
	}
	var source *reportcomposition.RenderSourceError
	if errors.As(err, &source) {
		return retainedRenderInputMismatch()
	}
	return err
}
