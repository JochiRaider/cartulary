package reportcomposition

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// createPreviewAttempt admits a preview and returns its response and the
// render attempt the caller dispatches after commit. A replay returns the
// receipt and uuid.Nil: its step does not run, because its attempt was
// dispatched when admitted.
func (s *compositionStore) createPreviewAttempt(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, actorUserID uuid.UUID, request PreviewRequest, previewJobs PreviewJobPort, now time.Time) (mutationResult, uuid.UUID, error) {
	now = now.UTC().Truncate(time.Microsecond)
	var admitted uuid.UUID
	result, err := s.mutate(ctx, incidentID, actorUserID, mutation{
		routeKey: PreviewRouteKey, clientTxnID: request.ClientTxnID, normalized: request.Normalized,
		addressed: &addressedResource{compositionID: compositionID, lock: lockForShare},
		step: func(ctx context.Context, fresh freshMutation) (mutationResult, error) {
			resource := fresh.record
			if resource.TemplateID != request.TemplateID || resource.TemplateVersion != request.TemplateVersion {
				return mutationResult{}, reject(classInvalid, CodeTemplateMismatch)
			}
			var version *versionRecord
			if request.SourceKind == sourceKindVersion {
				selected, err := selectIncidentVersion(ctx, fresh.tx, incidentID, compositionID, *request.CompositionVersion)
				if err != nil {
					return mutationResult{}, err
				}
				version = &selected
			}
			sourceJSON, sourceSHA, draftVersion, compositionSHA, err := previewSource(resource, version, request)
			if err != nil {
				return mutationResult{}, unreadableSource(err)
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
			renderAttemptID, err := previewJobs.AdmitPreviewJob(ctx, fresh.tx, PreviewJobAdmission{
				Source:         source,
				IdempotencyKey: fresh.key,
				Request:        request,
			})
			if err != nil {
				return mutationResult{}, err
			}
			if _, err := fresh.tx.Exec(ctx, `
INSERT INTO report_composition_preview_attempts (
    incident_id, composition_id, source_kind, draft_version, composition_version,
    preview_source_sha256, composition_sha256, preview_source_bytes, snapshot_id, derivation_version,
    template_id, template_version, redaction_profile_id, redaction_profile_version, redaction_profile_sha256,
    render_environment_profile_id, output_kind, output_options, recipient_partition_refs, graph_projection_refs,
    render_attempt_id, created_by_user_id, created_at, preview_attempt_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24)
`, incidentID, compositionID, request.SourceKind, draftVersion, request.CompositionVersion, sourceSHA, compositionSHA, []byte(sourceJSON), request.SnapshotID, request.DerivationVersion, request.TemplateID, request.TemplateVersion, request.RedactionProfileID, request.RedactionProfileVersion, request.RedactionProfileSHA256, request.RenderEnvironmentProfile, request.OutputKind, []byte(request.OutputOptions), []byte(request.RecipientPartitionRefs), []byte(request.GraphProjectionRefs), renderAttemptID, actorUserID, now, previewAttemptID); err != nil {
				return mutationResult{}, err
			}
			source.RenderAttemptID = renderAttemptID
			admitted = renderAttemptID
			return mutationResult{payload: newPreviewView(source), status: http.StatusAccepted}, nil
		},
	})
	if err != nil {
		return mutationResult{}, uuid.Nil, err
	}
	return result, admitted, nil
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

// CountRetainedPreviewsTx counts the immutable preview admissions Composition
// retains, in the caller's consistent read. Readiness reads each admission
// through the render Job that admitted it (PreviewSourceForRenderTx) and
// compares its tally with this count, so an admission no Job reaches is found.
func CountRetainedPreviewsTx(ctx context.Context, tx pgx.Tx) (int64, error) {
	var count int64
	err := tx.QueryRow(ctx, `SELECT count(*) FROM report_composition_preview_attempts`).Scan(&count)
	return count, err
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
	// pgx copies each scanned column into memory the source owns.
	if err := verifyPreviewRenderSource(source); err != nil {
		return PreviewRenderSource{}, err
	}
	source.CreatedAt = source.CreatedAt.UTC()
	return source, nil
}

// verifyPreviewRenderSource is the preview reader's check: the descriptor
// decodes through the shared decoder and states exactly the identity, source
// selection and digests of the attempt it is stored with. The writer encodes
// the descriptor from the document that decoder produced, so every preview it
// admits passes (TestCompositionWritersAdmitOnlyReadableSources_Integration).
func verifyPreviewRenderSource(source PreviewRenderSource) error {
	document, err := DecodePreviewSource(source.PreviewSourceJSON)
	if err != nil {
		return err
	}
	if document.IncidentID != source.IncidentID.String() || document.CompositionID != source.CompositionID.String() || document.TemplateID != source.TemplateID || document.TemplateVersion != source.TemplateVersion || document.SourceKind != source.SourceKind || document.PreviewSourceSHA256 != source.PreviewSourceSHA256 || !sameOptionalString(document.CompositionSHA256, source.CompositionSHA256) || !sameOptionalInt64(document.DraftVersion, source.DraftVersion) {
		return newRenderSourceError(CodeDigestMismatch)
	}
	var version *string
	if source.CompositionVersion != nil {
		value := FormatCompositionVersion(*source.CompositionVersion)
		version = &value
	}
	if !sameOptionalString(document.CompositionVersion, version) {
		return newRenderSourceError(CodeDigestMismatch)
	}
	return nil
}
