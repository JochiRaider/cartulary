package reportcomposition

import (
	"encoding/json"
	"errors"

	"github.com/google/uuid"
)

// Local-authoring summaries (summary v2) for the three validate sources. Each
// reports every finding of its source, so one defective document gets the
// same issues whichever source holds it (RC-AC-VALID-002). Each source
// states its own composition metadata: a draft names no version, an inline
// document names the version it declares once it is admitted, and a retained
// version always names its stored version and digest.

// validationScopeLocalAuthoring is Table 12-C's only validation scope.
const validationScopeLocalAuthoring = "local_authoring"

// validationSummaryForResource validates the draft as freeze would read it.
func validationSummaryForResource(record resourceRecord) validationSummary {
	_, findings := draftFindings(record)
	return findingsSummary(&record.CompositionID, findings)
}

// validationSummaryForVersion validates a version the version lookup read
// under this resource.
func validationSummaryForVersion(record resourceRecord, version versionRecord) validationSummary {
	_, err := decodeBoundRenderSource(version.CanonicalComposition, versionSourceBinding(record, version.CompositionVersion, version.CompositionSHA256))
	summary := findingsSummary(&record.CompositionID, sourceFindings(record.CompositionID, err))
	summary.CompositionVersion = optionalCompositionVersion(&version.CompositionVersion)
	summary.CompositionSHA256 = &version.CompositionSHA256
	return summary
}

func validateInlineComposition(record resourceRecord, raw json.RawMessage) validationSummary {
	source, err := decodeBoundRenderSource(raw, func(source RenderSource) ValidationCode {
		return compositionResourceBinding(record, source)
	})
	summary := findingsSummary(&record.CompositionID, sourceFindings(record.CompositionID, err))
	if err == nil {
		// Only an admitted inline document names a version or digest.
		summary.CompositionVersion = source.CompositionVersion
		summary.CompositionSHA256 = source.CompositionSHA256
	}
	return summary
}

// findingsSummary is the summary of sorted findings.
func findingsSummary(compositionID *uuid.UUID, findings []compositionFinding) validationSummary {
	issues, stage := publicCompositionFindings(findings)
	return validationSummary{
		CompositionID:   compositionID,
		Issues:          issues,
		Stage:           stage,
		Valid:           len(issues) == 0,
		ValidationScope: validationScopeLocalAuthoring,
	}
}

// sourceFindings are the findings of a source admission: none when it
// succeeded, every finding when the source was read far enough to judge its
// document, and otherwise the one code its envelope failed at.
func sourceFindings(compositionID uuid.UUID, err error) []compositionFinding {
	if err == nil {
		return nil
	}
	var invalid *RenderSourceError
	if !errors.As(err, &invalid) || invalid.Code == codeNone {
		invalid = newRenderSourceError(CodeSchemaInvalid)
	}
	if len(invalid.findings) > 0 {
		return invalid.findings
	}
	return []compositionFinding{issue(invalid.Code, map[string]any{"composition_id": compositionID.String()})}
}
