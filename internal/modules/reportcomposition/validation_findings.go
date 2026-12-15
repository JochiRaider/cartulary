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
	code        validationCode
	details     map[string]any
	sourceArray int
	sourceIndex int
}

func issue(code validationCode, details map[string]any) compositionFinding {
	safe := make(map[string]any, len(details))
	for key, value := range details {
		switch key {
		case "composition_id", "composition_version", "composition_op_id", "diagram_id", "authored_text_id", "template_id", "template_version", "graph_view_id", "target_ref":
			if validCompositionIdentifier(value) {
				safe[key] = value
			}
		case "field", "limit", "composition_anchor_kind", "source_kind", "release_scope", "layout_mode", "output_kind":
			// These values are emitted by the validator's closed branches.
			safe[key] = value
		}
	}
	return compositionFinding{code: code, details: safe, sourceArray: 5, sourceIndex: -1}
}

func compositionIssueAt(array, index int) func(validationCode, map[string]any) compositionFinding {
	return func(code validationCode, details map[string]any) compositionFinding {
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

func (finding compositionFinding) public() map[string]any {
	return map[string]any{
		"severity": "error", "code": finding.code.String(),
		"message_key":  "report_composition." + finding.code.String(),
		"safe_details": finding.details,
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
			left, leftPresent := a.details[key].(string)
			right, rightPresent := b.details[key].(string)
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
func publicCompositionFindings(sorted []compositionFinding) ([]map[string]any, any) {
	public := make([]map[string]any, 0, len(sorted))
	var stage any
	for _, finding := range sorted {
		public = append(public, finding.public())
	}
	if len(sorted) > 0 {
		stage = sorted[0].code.stage().String()
	}
	return public, stage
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
