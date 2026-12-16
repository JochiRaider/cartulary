package reportcomposition

import (
	"bytes"
	"cmp"
	"slices"
	"strings"
)

// Provenance is validation-local. It orders diagnostics without adding public
// schema members, trusting supplied ordinals, or exposing invalid source values.
type compositionFinding struct {
	code        ValidationCode
	details     map[string]string
	sourceArray int
	sourceIndex int
}

func issue(code ValidationCode, details map[string]any) compositionFinding {
	safe := make(map[string]string, len(details))
	for key, value := range details {
		text, ok := value.(string)
		if !ok {
			continue
		}
		// The Table 12-F keys a composition validator emits. Identities are
		// kept only when they are safe identifiers.
		switch key {
		case "composition_id", "composition_op_id", "diagram_id", "authored_text_id", "target_ref":
			if validCompositionIdentifier(text) {
				safe[key] = text
			}
		case "field", "layout_mode":
			// These values are emitted by the validator's closed branches.
			safe[key] = text
		}
	}
	return compositionFinding{code: code, details: safe, sourceArray: 5, sourceIndex: -1}
}

func compositionIssueAt(array, index int) func(ValidationCode, map[string]any) compositionFinding {
	return func(code ValidationCode, details map[string]any) compositionFinding {
		finding := issue(code, details)
		finding.sourceArray, finding.sourceIndex = array, index
		return finding
	}
}

func attributeCompositionFindings(findings []compositionFinding, array, index int) []compositionFinding {
	for i := range findings {
		if findings[i].sourceArray == 5 {
			findings[i].sourceArray, findings[i].sourceIndex = array, index
		}
	}
	return findings
}

func (finding compositionFinding) public() compositionIssue {
	return compositionIssue{
		Code:        finding.code.String(),
		MessageKey:  "report_composition." + finding.code.String(),
		SafeDetails: finding.details,
		Severity:    "error",
	}
}

// sortCompositionFindings puts findings in Table 12-D1 order. Stage comes from
// each code's Table 12-E entry, never from its spelling.
func sortCompositionFindings(findings []compositionFinding) {
	slices.SortFunc(findings, func(a, b compositionFinding) int {
		for _, order := range []int{
			cmp.Compare(a.code.stage(), b.code.stage()),
			cmp.Compare(a.sourceArray, b.sourceArray),
			compareCompositionSourceIndex(a.sourceIndex, b.sourceIndex),
		} {
			if order != 0 {
				return order
			}
		}
		for _, key := range []string{"composition_op_id", "diagram_id", "authored_text_id", "target_ref"} {
			left, leftPresent := a.details[key]
			right, rightPresent := b.details[key]
			if leftPresent != rightPresent {
				if leftPresent {
					return -1
				}
				return 1
			}
			if order := strings.Compare(left, right); order != 0 {
				return order
			}
		}
		if order := strings.Compare(a.code.String(), b.code.String()); order != 0 {
			return order
		}
		left, _ := canonicalJSON(a.details)
		right, _ := canonicalJSON(b.details)
		return bytes.Compare(left, right)
	})
}

// publicCompositionFindings renders sorted findings as summary issues and
// reports the first failing stage, or nil when there is none.
func publicCompositionFindings(sorted []compositionFinding) ([]compositionIssue, *string) {
	public := make([]compositionIssue, 0, len(sorted))
	for _, finding := range sorted {
		public = append(public, finding.public())
	}
	if len(sorted) == 0 {
		return public, nil
	}
	stage := sorted[0].code.stage().String()
	return public, &stage
}

func compareCompositionSourceIndex(a, b int) int {
	if a < 0 && b >= 0 {
		return 1
	}
	if b < 0 && a >= 0 {
		return -1
	}
	return cmp.Compare(a, b)
}
