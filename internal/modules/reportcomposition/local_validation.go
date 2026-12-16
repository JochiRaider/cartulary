package reportcomposition

import (
	"encoding/json"
	"errors"

	"github.com/google/uuid"
)

// Local-authoring summaries (summary v2) for the three validate sources. They
// read no request or transport state, so the route adapter only selects the
// source and writes the result. Each source states its own composition
// metadata: a draft names no version, an inline document names the version it
// declares once it is admitted, and a retained version always names its stored
// version and digest.

// validationScopeLocalAuthoring is Table 12-C's only validation scope.
const validationScopeLocalAuthoring = "local_authoring"

func validationSummaryForResource(record resourceRecord) validationSummary {
	summary := validateDraft(record.DeckOps, record.DiagramDecls, record.AuthoredTexts)
	summary.CompositionID = &record.CompositionID
	return summary
}

func validationSummaryForVersion(record resourceRecord, version versionRecord) validationSummary {
	code := CodeIDMismatch
	if version.CompositionID == record.CompositionID {
		code = codeNone
		if _, err := decodeBoundRenderSource(version.CanonicalComposition, versionSourceBinding(record, version.CompositionVersion, version.CompositionSHA256)); err != nil {
			code = renderSourceFailureCode(err)
		}
	}
	summary := validSummary(version.CompositionID)
	if code != codeNone {
		summary = invalidLocalSummary(version.CompositionID, code)
	}
	summary.CompositionVersion = optionalCompositionVersion(&version.CompositionVersion)
	summary.CompositionSHA256 = &version.CompositionSHA256
	return summary
}

func validateInlineComposition(record resourceRecord, raw json.RawMessage) validationSummary {
	source, err := decodeBoundRenderSource(raw, func(source RenderSource) ValidationCode {
		return compositionResourceBinding(record, source)
	})
	if err != nil {
		// An inline document that fails admission names no version or digest.
		return invalidLocalSummary(record.CompositionID, renderSourceFailureCode(err))
	}
	summary := validSummary(record.CompositionID)
	summary.CompositionVersion = source.CompositionVersion
	summary.CompositionSHA256 = source.CompositionSHA256
	return summary
}

func validSummary(compositionID uuid.UUID) validationSummary {
	return validationSummary{
		CompositionID:   &compositionID,
		Issues:          []compositionIssue{},
		Valid:           true,
		ValidationScope: validationScopeLocalAuthoring,
	}
}

// invalidLocalSummary reports a source that fails admission at one code
// before its findings can be listed. The caller adds the source's version
// metadata.
func invalidLocalSummary(compositionID uuid.UUID, code ValidationCode) validationSummary {
	stage := code.stage().String()
	return validationSummary{
		CompositionID:   &compositionID,
		Issues:          []compositionIssue{issue(code, map[string]any{"composition_id": compositionID.String()}).public()},
		Stage:           &stage,
		ValidationScope: validationScopeLocalAuthoring,
	}
}

// renderSourceFailureCode is the validation code of a failed source admission.
func renderSourceFailureCode(err error) ValidationCode {
	var invalid *RenderSourceError
	if errors.As(err, &invalid) && invalid.Code != codeNone {
		return invalid.Code
	}
	return CodeSchemaInvalid
}
