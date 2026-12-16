package reporting

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Admission freezes selectors and owner bytes without expanding source content.
// The worker verifies the requested materialized profile digest during preparation.
// The source and request are what Composition admitted in this transaction:
// the request decoder already refused recipients, and the admission's own
// decoder, which insertRenderAdmissionTx runs before it writes, reads the
// source descriptor and the normalized request back and checks both against
// the admission, the source's digest included.
func buildPreviewAdmissionTx(ctx context.Context, jobReader jobs.RetainedJobReader, tx pgx.Tx, source reportcomposition.PreviewRenderSource, request reportcomposition.PreviewRequest, templates *TemplatePackRegistry) (renderAdmission, error) {
	var empty renderAdmission
	if source.RenderEnvironmentProfile != localRenderEnvironmentProfileID {
		return empty, reportcomposition.ErrPreviewInputRejected
	}
	if source.PreviewAttemptID == uuid.Nil || source.DerivationVersion != DerivationVersion {
		return empty, errors.New("reporting: invalid preview source binding")
	}
	snapshotID, err := uuid.Parse(source.SnapshotID)
	if err != nil {
		return empty, reportcomposition.ErrPreviewInputRejected
	}
	snapshot, err := readSnapshotDescriptorTx(ctx, jobReader, tx, snapshotID)
	if errors.Is(err, ErrNotFound) {
		return empty, reportcomposition.ErrPreviewInputRejected
	}
	if err != nil {
		return empty, err
	}
	if snapshot.Incident != source.IncidentID || snapshot.Derivation != source.DerivationVersion {
		return empty, reportcomposition.ErrPreviewInputRejected
	}
	pack, ok := templates.resolve(source.TemplateID, source.TemplateVersion)
	if !ok || !pack.Manifest.SupportsOutputKind(source.OutputKind) || !pack.Manifest.SupportsReleaseScope(ReleaseScopeInternalDraft) {
		return empty, reportcomposition.ErrPreviewInputRejected
	}
	profile, err := selectedRedactionProfile(source.RedactionProfileID, source.RedactionProfileVersion, nil)
	if err != nil || !profileSupportsScope(RedactionProfileView{ProfileStatus: profile.ProfileStatus, AllowedReleaseScopes: profile.AllowedReleaseScopes}, ReleaseScopeInternalDraft) {
		return empty, reportcomposition.ErrPreviewInputRejected
	}
	profileSHA, err := ValidateRedactionProfile(profile)
	if err != nil {
		return empty, err
	}
	if _, err := parseRenderOutputOptions(source.OutputOptions, source.OutputKind, ReleaseScopeInternalDraft); err != nil {
		return empty, reportcomposition.ErrPreviewInputRejected
	}
	templateSHA, err := templateManifestDigest(pack.Manifest)
	if err != nil {
		return empty, err
	}
	compositionID, previewID := source.CompositionID.String(), source.PreviewAttemptID.String()
	var version *string
	if source.CompositionVersion != nil {
		value := reportcomposition.FormatCompositionVersion(*source.CompositionVersion)
		version = &value
	}
	stamp, err := normalizedReportingTimestamp(source.CreatedAt)
	if err != nil {
		return empty, err
	}
	return renderAdmission{
		SchemaID: renderAdmissionSchema, Algorithm: renderPreparationAlgorithm,
		Identity:    RenderIdentity{PreviewAttemptID: &previewID, RenderAdmittedAt: stamp},
		ActorUserID: source.CreatedByUserID.String(), IncidentID: snapshot.Incident.String(), SnapshotID: snapshot.ID.String(), SnapshotAt: snapshot.At,
		SourceChangeSetHighWatermark: snapshot.Boundary, DerivationVersion: snapshot.Derivation, SourceCaptureSHA256: snapshot.CaptureSHA256, ReferencePacks: snapshot.ReferencePacks,
		TemplateContract: pack.Manifest, TemplateFiles: append([]TemplatePackFile{}, pack.Files...), TemplateSHA256: templateSHA,
		Profile: profile, ProfileSHA256: profileSHA, ExpectedProfileSHA256: &source.RedactionProfileSHA256,
		ReleaseScope: ReleaseScopeInternalDraft, RecipientPartitionRefs: []string{}, OutputKind: source.OutputKind,
		OutputOptions: append(json.RawMessage(nil), source.OutputOptions...), GraphProjectionRefs: append(json.RawMessage(nil), source.GraphProjectionRefs...),
		CompositionJSON: append(json.RawMessage(nil), source.PreviewSourceJSON...), CompositionID: &compositionID, CompositionVersion: version, CompositionSHA256: cloneStringPtr(source.CompositionSHA256),
		ClientTxnID: request.ClientTxnID, NormalizedRequest: append([]byte(nil), request.Normalized...),
	}, nil
}
