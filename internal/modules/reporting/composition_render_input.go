package reporting

import (
	"encoding/json"
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
)

func decodeCompositionRenderInput(raw json.RawMessage) (reportcomposition.RenderSource, error) {
	source, err := reportcomposition.DecodeRenderSource(raw)
	if err == nil {
		return source, nil
	}
	var invalid *reportcomposition.RenderSourceError
	reason := "invalid_scalar_value"
	if errors.As(err, &invalid) {
		switch invalid.Code {
		case reportcomposition.CodeDigestMismatch, reportcomposition.CodeTemplateMismatch,
			reportcomposition.CodeAuthoredTitleLimitExceeded, reportcomposition.CodeAuthoredTextLimitExceeded,
			reportcomposition.CodeDiagramLabelOverrideInvalid, reportcomposition.CodeDiagramLayoutInvalid,
			reportcomposition.CodeDiagramLayoutDuplicateTarget, reportcomposition.CodeDiagramLayoutUnknownTarget,
			reportcomposition.CodeDuplicateDiagramInsert:
			reason = invalid.Code.String()
		case reportcomposition.CodeSchemaInvalid, reportcomposition.CodeSourceInvalid:
			reason = "invalid_schema_id"
		}
	}
	return reportcomposition.RenderSource{}, newRenderValidationError("composition_invalid", reason)
}

func validateCompositionRenderBinding(source *reportcomposition.RenderSource, contract TemplateContract, model RedactedExportModel, scope string, profile RedactionProfileView) error {
	if source == nil {
		return nil
	}
	if source.TemplateID != contract.TemplateID || source.TemplateVersion != contract.TemplateVersion {
		return newRenderValidationError("composition_invalid", "composition_template_mismatch")
	}
	if source.IncidentID != model.IncidentID {
		return newRenderValidationError("composition_invalid", "composition_digest_mismatch")
	}
	preview := model.PreviewAttemptID != nil
	if (source.SchemaID == reportcomposition.PreviewSourceSchemaID) != preview || (preview && scope != ReleaseScopeInternalDraft) {
		return newRenderValidationError("composition_invalid", "invalid_schema_id")
	}
	if scope == ReleaseScopeExternal {
		for _, op := range source.DeckOps {
			if op.OnUnresolved == "drop" {
				return compositionFailure("composition_drop_invalid_for_external_release")
			}
		}
		if !profile.AllowAuthoredPresentationText && len(source.AuthoredTexts) != 0 {
			return newRenderValidationError("composition_invalid", "authored_text_not_permitted")
		}
	}
	return nil
}
