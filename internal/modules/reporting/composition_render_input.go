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
// reason-code registry (Table 23-F) lists, each with its registered failure
// code.
var compositionRegisteredReasons = map[reportcomposition.ValidationCode]string{
	reportcomposition.CodeTemplateMismatch:             "composition_invalid",
	reportcomposition.CodeDigestMismatch:               "composition_invalid",
	reportcomposition.CodeAuthoredTitleLimitExceeded:   "composition_invalid",
	reportcomposition.CodeAuthoredTextLimitExceeded:    "composition_invalid",
	reportcomposition.CodeAuthoredSubjectRefUnresolved: "composition_invalid",
	reportcomposition.CodeDiagramLabelOverrideInvalid:  "composition_invalid",
	reportcomposition.CodeDiagramSelectionMissingRef:   "graph_projection_unavailable",
	reportcomposition.CodeReplacementTargetMissing:     "composition_invalid",
	reportcomposition.CodeDiagramLayoutInvalid:         "composition_invalid",
	reportcomposition.CodeDiagramLayoutDuplicateTarget: "composition_invalid",
	reportcomposition.CodeDiagramLayoutUnknownTarget:   "composition_invalid",
	reportcomposition.CodeDuplicateDiagramInsert:       "composition_invalid",
}

// compositionRefusal names, in Table 23-F, a composition document
// Composition's reader refused, or is nil when err is not such a refusal. A
// code the registry lists keeps its token and its registered failure code; a
// schema or source-kind defect is invalid_schema_id, and any other code
// invalid_scalar_value, both under composition_invalid.
func compositionRefusal(err error) *renderValidationError {
	var invalid *reportcomposition.RenderSourceError
	if !errors.As(err, &invalid) {
		return nil
	}
	if failure, listed := compositionRegisteredReasons[invalid.Code]; listed {
		return newRenderValidationError(failure, invalid.Code.String())
	}
	switch invalid.Code {
	case reportcomposition.CodeSchemaInvalid, reportcomposition.CodeSourceInvalid:
		return newRenderValidationError("composition_invalid", "invalid_schema_id")
	}
	return newRenderValidationError("composition_invalid", "invalid_scalar_value")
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
