package reporting

import (
	"encoding/json"
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
)

// decodeCompositionRenderInput reads a retained composition document. A
// document Composition's reader refuses fails with its Table 23-F pair; any
// other error is a server fault and is returned as one.
func decodeCompositionRenderInput(raw json.RawMessage) (reportcomposition.RenderSource, error) {
	source, err := reportcomposition.DecodeRenderSource(raw)
	if err == nil {
		return source, nil
	}
	if refusal := compositionRefusal(err); refusal != nil {
		return reportcomposition.RenderSource{}, refusal
	}
	return reportcomposition.RenderSource{}, err
}

// compositionRegisteredReasons are the Table 12-E codes Reporting's closed
// reason-code registry (Table 23-F) lists for a composition input.
var compositionRegisteredReasons = map[reportcomposition.ValidationCode]bool{
	reportcomposition.CodeTemplateMismatch:             true,
	reportcomposition.CodeDigestMismatch:               true,
	reportcomposition.CodeAuthoredTitleLimitExceeded:   true,
	reportcomposition.CodeAuthoredTextLimitExceeded:    true,
	reportcomposition.CodeAuthoredSubjectRefUnresolved: true,
	reportcomposition.CodeDiagramLabelOverrideInvalid:  true,
	reportcomposition.CodeDiagramSelectionMissingRef:   true,
	reportcomposition.CodeReplacementTargetMissing:     true,
	reportcomposition.CodeDiagramLayoutInvalid:         true,
	reportcomposition.CodeDiagramLayoutDuplicateTarget: true,
	reportcomposition.CodeDiagramLayoutUnknownTarget:   true,
	reportcomposition.CodeDuplicateDiagramInsert:       true,
}

// compositionRefusal names, in Table 23-F, a composition document
// Composition's reader refused, or is nil when err is not such a refusal.
// Every such refusal is the composition input's defect, so its failure code is
// composition_invalid (REQ-RPT-079e): a code the registry lists keeps its
// token, a schema or source-kind defect is invalid_schema_id, and any other
// code invalid_scalar_value. Composition reports a missing selection reference
// only for a label override's target, the case Table 23-F pairs with
// composition_invalid (Reporting 1.6.0).
func compositionRefusal(err error) *renderValidationError {
	var invalid *reportcomposition.RenderSourceError
	if !errors.As(err, &invalid) {
		return nil
	}
	reason := "invalid_scalar_value"
	switch {
	case compositionRegisteredReasons[invalid.Code]:
		reason = invalid.Code.String()
	case invalid.Code == reportcomposition.CodeSchemaInvalid, invalid.Code == reportcomposition.CodeSourceInvalid:
		reason = "invalid_schema_id"
	}
	return newRenderValidationError("composition_invalid", reason)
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
