package reportcomposition

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

// createPreviewAttempt admits a preview and returns its response and the
// render attempt the caller dispatches after commit. A replay returns the
// receipt and uuid.Nil, because its attempt was dispatched when admitted.
func (s *compositionStore) createPreviewAttempt(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, actorUserID uuid.UUID, request PreviewRequest, previewJobs PreviewJobPort, now time.Time) (mutationResult, uuid.UUID, error) {
	now = now.UTC().Truncate(time.Microsecond)
	if previewJobs == nil {
		return mutationResult{}, uuid.Nil, errors.New("reportcomposition: preview job port is unavailable")
	}
	requestHash := hashRequest(request.Normalized)
	key := authn.RouteIdempotencyKey{
		RouteKey:    "report_compositions.preview",
		ActorUserID: actorUserID,
		ScopeKey:    compositionID.String(),
		ClientTxnID: request.ClientTxnID,
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return mutationResult{}, uuid.Nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	resource, mutation, ok, err := openResourceMutation(ctx, tx, incidentID, compositionID, key, requestHash)
	if ok || err != nil {
		return mutation, uuid.Nil, err
	}
	if resource.RetiredAt != nil {
		return mutationResult{}, uuid.Nil, errResourceRetired
	}
	if resource.TemplateID != request.TemplateID || resource.TemplateVersion != request.TemplateVersion {
		return mutationResult{}, uuid.Nil, &validationStoreError{Status: http.StatusBadRequest, Code: "invalid_request", ValidationCode: CodeTemplateMismatch}
	}
	var version *versionRecord
	if request.SourceKind == sourceKindVersion {
		selected, err := selectIncidentVersion(ctx, tx, incidentID, compositionID, *request.CompositionVersion)
		if err != nil {
			return mutationResult{}, uuid.Nil, err
		}
		version = &selected
	}
	sourceJSON, sourceSHA, draftVersion, compositionSHA, err := previewSource(resource, version, request)
	if err != nil {
		return mutationResult{}, uuid.Nil, unreadableSourceError(err)
	}
	previewAttemptID := uuid.New()
	source := PreviewRenderSource{
		PreviewAttemptID: previewAttemptID, IncidentID: incidentID, CompositionID: compositionID,
		SourceKind: request.SourceKind, DraftVersion: draftVersion, CompositionVersion: request.CompositionVersion,
		PreviewSourceSHA256: sourceSHA, CompositionSHA256: compositionSHA, PreviewSourceJSON: sourceJSON,
		SnapshotID: request.SnapshotID, DerivationVersion: request.DerivationVersion,
		TemplateID: request.TemplateID, TemplateVersion: request.TemplateVersion,
		RedactionProfileID: request.RedactionProfileID, RedactionProfileVersion: request.RedactionProfileVersion,
		RedactionProfileSHA256: request.RedactionProfileSHA256, RenderEnvironmentProfile: request.RenderEnvironmentProfile,
		OutputKind: request.OutputKind, OutputOptions: request.OutputOptions, RecipientPartitionRefs: request.RecipientPartitionRefs,
		GraphProjectionRefs: request.GraphProjectionRefs, CreatedByUserID: actorUserID, CreatedAt: now,
	}
	// Admit only a source the preview reader accepts, before Reporting is
	// asked for a Job.
	if err := verifyPreviewRenderSource(source); err != nil {
		return mutationResult{}, uuid.Nil, unreadableSourceError(err)
	}
	renderAttemptID, err := previewJobs.AdmitPreviewJob(ctx, tx, PreviewJobAdmission{
		Source:         source,
		IdempotencyKey: key,
		Normalized:     request.Normalized,
	})
	if err != nil {
		return mutationResult{}, uuid.Nil, err
	}
	if _, err := tx.Exec(ctx, `
INSERT INTO report_composition_preview_attempts (
    incident_id, composition_id, source_kind, draft_version, composition_version,
    preview_source_sha256, composition_sha256, preview_source_bytes, snapshot_id, derivation_version,
    template_id, template_version, redaction_profile_id, redaction_profile_version, redaction_profile_sha256,
    render_environment_profile_id, output_kind, output_options, recipient_partition_refs, graph_projection_refs,
    render_attempt_id, created_by_user_id, created_at, preview_attempt_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24)
`, incidentID, compositionID, request.SourceKind, draftVersion, request.CompositionVersion, sourceSHA, compositionSHA, []byte(sourceJSON), request.SnapshotID, request.DerivationVersion, request.TemplateID, request.TemplateVersion, request.RedactionProfileID, request.RedactionProfileVersion, request.RedactionProfileSHA256, request.RenderEnvironmentProfile, request.OutputKind, []byte(request.OutputOptions), []byte(request.RecipientPartitionRefs), []byte(request.GraphProjectionRefs), renderAttemptID, actorUserID, now.UTC(), previewAttemptID); err != nil {
		return mutationResult{}, uuid.Nil, err
	}
	source.RenderAttemptID = renderAttemptID
	payload := newPreviewView(source)
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, key, nil, requestHash, http.StatusAccepted, payload); err != nil {
		return mutationResult{}, uuid.Nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return mutationResult{}, uuid.Nil, err
	}
	return mutationResult{payload: payload, status: http.StatusAccepted}, renderAttemptID, nil
}

const previewRenderSourceQuery = `
SELECT preview_attempt_id, render_attempt_id, incident_id, composition_id, source_kind,
       draft_version, composition_version, preview_source_sha256, composition_sha256,
       preview_source_bytes, snapshot_id, derivation_version, template_id, template_version,
       redaction_profile_id, redaction_profile_version, redaction_profile_sha256,
       render_environment_profile_id, output_kind, output_options,
       recipient_partition_refs, graph_projection_refs, created_by_user_id, created_at
  FROM report_composition_preview_attempts
`

// PreviewSourceForRenderTx supplies the immutable Composition-owned source in
// the caller's consistent read; it neither reselects a draft nor creates state.
func PreviewSourceForRenderTx(ctx context.Context, tx pgx.Tx, renderAttemptID uuid.UUID) (PreviewRenderSource, error) {
	return decodePreviewRenderSourceRow(tx.QueryRow(ctx, previewRenderSourceQuery+" WHERE render_attempt_id=$1", renderAttemptID))
}

// NextRetainedPreviewTx enumerates Composition-owned immutable admissions in a
// bounded caller-owned read. Missing payloads must not hide an admitted source.
func NextRetainedPreviewTx(ctx context.Context, tx pgx.Tx, after *uuid.UUID) (PreviewRenderSource, bool, error) {
	source, err := decodePreviewRenderSourceRow(tx.QueryRow(ctx, previewRenderSourceQuery+" WHERE ($1::uuid IS NULL OR render_attempt_id>$1) ORDER BY render_attempt_id LIMIT 1", after))
	if errors.Is(err, ErrNotFound) {
		return PreviewRenderSource{}, false, nil
	}
	return source, err == nil, err
}

func decodePreviewRenderSourceRow(row pgx.Row) (PreviewRenderSource, error) {
	var source PreviewRenderSource
	if err := row.Scan(
		&source.PreviewAttemptID,
		&source.RenderAttemptID,
		&source.IncidentID,
		&source.CompositionID,
		&source.SourceKind,
		&source.DraftVersion,
		&source.CompositionVersion,
		&source.PreviewSourceSHA256,
		&source.CompositionSHA256,
		&source.PreviewSourceJSON,
		&source.SnapshotID,
		&source.DerivationVersion,
		&source.TemplateID,
		&source.TemplateVersion,
		&source.RedactionProfileID,
		&source.RedactionProfileVersion,
		&source.RedactionProfileSHA256,
		&source.RenderEnvironmentProfile,
		&source.OutputKind,
		&source.OutputOptions,
		&source.RecipientPartitionRefs,
		&source.GraphProjectionRefs,
		&source.CreatedByUserID,
		&source.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PreviewRenderSource{}, ErrNotFound
		}
		return PreviewRenderSource{}, err
	}
	if err := verifyPreviewRenderSource(source); err != nil {
		return PreviewRenderSource{}, err
	}
	source.PreviewSourceJSON = cloneRaw(source.PreviewSourceJSON)
	source.OutputOptions = cloneRaw(source.OutputOptions)
	source.RecipientPartitionRefs = cloneRaw(source.RecipientPartitionRefs)
	source.GraphProjectionRefs = cloneRaw(source.GraphProjectionRefs)
	source.CreatedAt = source.CreatedAt.UTC()
	return source, nil
}

// verifyPreviewRenderSource is the preview reader's check: the descriptor
// decodes through the shared decoder and states exactly the identity, source
// selection and digests of the attempt it is stored with. The writer applies
// it before admission, so every acknowledged preview can be read back.
func verifyPreviewRenderSource(source PreviewRenderSource) error {
	document, err := DecodeRenderSource(source.PreviewSourceJSON)
	if err != nil {
		return err
	}
	if document.SchemaID != PreviewSourceSchemaID || document.IncidentID != source.IncidentID.String() || document.CompositionID != source.CompositionID.String() || document.TemplateID != source.TemplateID || document.TemplateVersion != source.TemplateVersion || document.SourceKind != source.SourceKind || document.PreviewSourceSHA256 != source.PreviewSourceSHA256 || !sameOptionalString(document.CompositionSHA256, source.CompositionSHA256) || !sameOptionalInt64(document.DraftVersion, source.DraftVersion) {
		return newRenderSourceError(CodeDigestMismatch)
	}
	var version *string
	if source.CompositionVersion != nil {
		value := formatCompositionVersion(*source.CompositionVersion)
		version = &value
	}
	if !sameOptionalString(document.CompositionVersion, version) {
		return newRenderSourceError(CodeDigestMismatch)
	}
	return nil
}
