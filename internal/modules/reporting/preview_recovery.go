package reporting

import (
	"context"
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ValidateRetainedPreviews validates immutable admission and output in one
// consistent read. It never renders, selects a current draft/profile or leases
// graph results. Pending, failed and canceled attempts must have no output.
func ValidateRetainedPreviews(ctx context.Context, jobReader jobs.RetainedJobReader, pool *pgxpool.Pool, references reference_data.RetainedBindingValidator) error {
	if jobReader == nil || pool == nil || references == nil {
		return errors.New("reporting: incomplete preview recovery dependencies")
	}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var admissions, outputs int64
	err = forEachRetainedRenderJobTx(ctx, tx, reportingJobKindCompositionPreview, retainedRenderPageSize, func(id uuid.UUID) error {
		output, err := validateRetainedPreviewTx(ctx, jobReader, tx, references, id)
		if err != nil {
			return err
		}
		admissions++
		if output {
			outputs++
		}
		return nil
	})
	if err != nil {
		return err
	}
	// Every preview Job matched its own Composition admission (render attempt
	// IDs are unique there). More admissions or outputs than the Jobs reached
	// are orphans, not additional coverage.
	storedAdmissions, err := reportcomposition.CountRetainedPreviewsTx(ctx, tx)
	if err != nil {
		return err
	}
	var storedOutputs int64
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM reporting_composition_preview_outputs`).Scan(&storedOutputs); err != nil {
		return err
	}
	if storedAdmissions != admissions || storedOutputs != outputs {
		return errors.New("reporting: orphaned preview admission or output")
	}
	return tx.Commit(ctx)
}

// validateRetainedPreviewTx validates one retained preview Job against its
// Composition admission and reports whether the preview has retained output.
func validateRetainedPreviewTx(ctx context.Context, jobReader jobs.RetainedJobReader, tx pgx.Tx, references reference_data.RetainedBindingValidator, id uuid.UUID) (bool, error) {
	a, digest, retained, err := readRetainedRenderTx(ctx, jobReader, tx, id)
	if err != nil {
		return false, err
	}
	seal, _, err := readRenderPreparationTx(ctx, tx, id, a, digest)
	if err != nil {
		return false, err
	}
	if err := references.ValidateBindingTx(ctx, tx, a.ReferencePacks); err != nil {
		return false, err
	}
	metadata, err := renderAdmissionMetadata(a, seal)
	if err != nil {
		return false, err
	}
	payload, err := previewPayloadFromPrepared(a, metadata)
	if err != nil {
		return false, err
	}
	if seal != nil {
		payload, err = getPreviewPayloadTx(ctx, jobReader, tx, id)
		if err != nil {
			return false, err
		}
	}
	if seal == nil && retained.Resource.Status == jobs.StatusSucceeded {
		return false, errors.New("reporting: successful preview lacks preparation")
	}
	if err := validateRetainedPreviewFailureTx(ctx, jobReader, tx, id, payload.renderInput, retained); err != nil {
		return false, err
	}
	_, err = loadRetainedPreviewOutputTx(ctx, tx, payload, id)
	if retained.Resource.Status != jobs.StatusSucceeded {
		if !errors.Is(err, pgx.ErrNoRows) {
			return false, errors.New("reporting: unfinished preview has output or invalid retained output")
		}
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, validatePreviewJobOutcome(retained)
}

func validatePreviewJobOutcome(retained jobs.RetainedExtensionJob) error {
	r := retained.Resource
	if r.Status != jobs.StatusSucceeded || retained.ExpiredAt == nil && (r.ResultSummary == nil || r.ResultSummary.Code != reportingJobPreviewCreatedCode || len(r.ResultSummary.ResourceRefs) != 0) {
		return errors.New("reporting: preview output differs from Jobs outcome")
	}
	return nil
}

func loadRetainedPreviewOutputTx(ctx context.Context, tx pgx.Tx, payload compositionPreviewJobPayload, jobID uuid.UUID) (RenderedRelease, error) {
	result, err := loadRetainedPreviewArtifactsTx(ctx, tx, payload, jobID)
	if err != nil {
		return result, err
	}
	if err := validateRenderCandidateBindingContext(ctx, payload.renderInput, result); err != nil {
		return result, err
	}
	return result, nil
}

func loadRetainedPreviewArtifactsTx(ctx context.Context, tx pgx.Tx, payload compositionPreviewJobPayload, jobID uuid.UUID) (RenderedRelease, error) {
	var result RenderedRelease
	b := &result.RenderBundle
	var id uuid.UUID
	var scope, kind, profileID, profileVersion string
	err := tx.QueryRow(ctx, `SELECT preview_attempt_id,release_scope,output_kind,output_media_type,output_sha256,redaction_profile_id,redaction_profile_version,redaction_profile_sha256,redaction_manifest_sha256,redaction_manifest_json,bundle_manifest_sha256,bundle_manifest_json,primary_bundle_path,primary_media_type FROM reporting_composition_preview_outputs WHERE render_attempt_id=$1`, jobID).Scan(
		&id, &scope, &kind, &result.OutputMediaType, &result.OutputSHA256, &profileID, &profileVersion, &result.ProfileSHA256, &result.RedactionManifestSHA256, &result.RedactionManifestJSON, &b.ManifestSHA256, &b.ManifestJSON, &b.PrimaryPath, &b.PrimaryMedia)
	if err != nil {
		return result, err
	}
	if id != payload.PreviewAttemptID || scope != payload.ReleaseScope || kind != payload.OutputKind || profileID != payload.RedactionProfileID || profileVersion != payload.RedactionProfileVersion {
		return result, errors.New("reporting: retained preview row differs from admission")
	}
	result.Profile = payload.RedactionProfile
	b.Manifest, b.ManifestJSON, err = decodePortableObject[RenderBundleManifest](b.ManifestJSON, b.ManifestSHA256)
	if err != nil {
		return result, err
	}
	result.RedactionManifestJSON, err = canonicalReportingBytes(result.RedactionManifestJSON)
	if err != nil {
		return result, err
	}
	rows, err := tx.Query(ctx, `SELECT bundle_path,role,media_type,file_sha256,size_bytes,storage_kind,inline_bytes FROM reporting_composition_preview_output_files WHERE preview_attempt_id=$1 ORDER BY bundle_path`, id)
	if err != nil {
		return result, err
	}
	if err := loadRetainedRenderFiles(rows, &result); err != nil {
		return result, err
	}
	err = tx.QueryRow(ctx, `SELECT reveal_map_sha256,canonical_bytes FROM reporting_preview_reveal_maps WHERE preview_attempt_id=$1`, id).Scan(&result.Redaction.RevealMapSHA256, &result.Redaction.RevealMapJSON)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return result, err
	}
	return result, nil
}
