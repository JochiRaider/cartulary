package reportcomposition

import (
	"errors"

	"github.com/google/uuid"
)

// Local-authoring summaries (summary v3) for the three validate sources. Each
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
// under this resource. An error is a server fault, never a finding.
func validationSummaryForVersion(record resourceRecord, version versionRecord) (validationSummary, error) {
	_, err := decodeVersionSource(version.CanonicalComposition, versionSourceBinding(record, version.CompositionVersion, version.CompositionSHA256))
	findings, err := sourceFindings(record.CompositionID, err)
	if err != nil {
		return validationSummary{}, err
	}
	summary := findingsSummary(&record.CompositionID, findings)
	summary.CompositionVersion = optionalCompositionVersion(&version.CompositionVersion)
	summary.CompositionSHA256 = &version.CompositionSHA256
	return summary, nil
}

// validateInlineComposition validates an inline source, the object request
// admission decoded, against this resource. An error is a server fault, never
// a finding.
func validateInlineComposition(record resourceRecord, document map[string]any) (validationSummary, error) {
	source, decodeErr := readSource(document, versionSchema, func(source RenderSource) ValidationCode {
		return compositionResourceBinding(record, source)
	})
	findings, err := sourceFindings(record.CompositionID, decodeErr)
	if err != nil {
		return validationSummary{}, err
	}
	summary := findingsSummary(&record.CompositionID, findings)
	if decodeErr == nil {
		// Only an admitted inline document names a version or digest.
		summary.CompositionVersion = source.CompositionVersion
		summary.CompositionSHA256 = source.CompositionSHA256
	}
	return summary, nil
}

// findingsSummary is the summary of sorted distinct findings: the first
// maxSummaryIssues of them, and their count.
func findingsSummary(compositionID *uuid.UUID, findings []compositionFinding) validationSummary {
	issues, stage := publicCompositionFindings(findings)
	return validationSummary{
		CompositionID:   compositionID,
		IssueCount:      len(findings),
		Issues:          issues,
		Stage:           stage,
		Valid:           len(issues) == 0,
		ValidationScope: validationScopeLocalAuthoring,
	}
}

// sourceFindings are the findings of a source admission: none when it
// succeeded, every finding when the source was read far enough to judge its
// document, and otherwise the one code its envelope failed at. The readers
// report every content defect as a *RenderSourceError; any other error is a
// server fault and is returned as one.
func sourceFindings(compositionID uuid.UUID, err error) ([]compositionFinding, error) {
	if err == nil {
		return nil, nil
	}
	var invalid *RenderSourceError
	if !errors.As(err, &invalid) {
		return nil, err
	}
	if len(invalid.findings) > 0 {
		return invalid.findings, nil
	}
	return []compositionFinding{issue(invalid.Code, safeDetails{compositionID: compositionID.String(), field: invalid.field})}, nil
}
