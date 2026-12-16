package reportcomposition

import (
	"bytes"
	"cmp"
	"slices"
	"strings"

	reportingjson "github.com/JochiRaider/cartulary/internal/modules/reporting/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
)

// maxSummaryIssues is the most issues a validation summary lists (Table
// 12-C); issue_count still counts every distinct one.
const maxSummaryIssues = 500

// sourceArray is a Table 12-D1 source array. Constants are in sort order.
type sourceArray uint8

const (
	sourceDeckOps sourceArray = iota
	sourceDiagramDecls
	sourceAuthoredTexts
	sourceNodePositions
	sourceEdgeRoutes
	sourceUnattributed
)

// safeDetails is an issue's safe_details: the Table 12-F keys a composition
// validator emits, each empty when absent. Identities are kept only when they
// are safe identifiers; field and layout_mode come from the validator's
// closed branches. limit, Table 12-F's eighth key, belongs to a refusal
// (limitRejection), never to an issue.
type safeDetails struct {
	compositionID   string
	compositionOpID string
	diagramID       string
	authoredTextID  string
	targetRef       string
	field           string
	layoutMode      string
}

// public is the details as Table 12-F keys, absent ones omitted.
func (d safeDetails) public() map[string]string {
	public := make(map[string]string, 7)
	for _, entry := range []struct{ key, value string }{
		{"composition_id", d.compositionID},
		{"composition_op_id", d.compositionOpID},
		{"diagram_id", d.diagramID},
		{"authored_text_id", d.authoredTextID},
		{"target_ref", d.targetRef},
		{"field", d.field},
		{"layout_mode", d.layoutMode},
	} {
		if entry.value != "" {
			public[entry.key] = entry.value
		}
	}
	return public
}

// canonical is Table 12-D1's last sort key: the details' Reporting canonical
// JSON. Strings always encode.
func (d safeDetails) canonical() []byte {
	public := d.public()
	values := make(map[string]any, len(public))
	for key, value := range public {
		values[key] = value
	}
	encoded, _ := reportingjson.Encode(values)
	return encoded
}

// compositionFinding is one finding: its code, its safe details and the
// source item it arises from (Table 12-D1's source array and index, -1 for
// none). Provenance is validation-local: it orders diagnostics without adding
// public schema members. A finding is comparable, and two equal findings are
// the same issue (Table 12-C).
type compositionFinding struct {
	code        ValidationCode
	details     safeDetails
	sourceArray sourceArray
	sourceIndex int
}

// issue is a finding no source item carries.
func issue(code ValidationCode, details safeDetails) compositionFinding {
	return issueAt(sourceUnattributed, -1, code, details)
}

// issueAt is a finding of the source item at index of array.
func issueAt(array sourceArray, index int, code ValidationCode, details safeDetails) compositionFinding {
	for _, identity := range []*string{&details.compositionID, &details.compositionOpID, &details.diagramID, &details.authoredTextID, &details.targetRef} {
		if !textcontract.ValidIdentifier(*identity) {
			*identity = ""
		}
	}
	return compositionFinding{code: code, details: details, sourceArray: array, sourceIndex: index}
}

func (finding compositionFinding) public() compositionIssue {
	return compositionIssue{
		Code:        finding.code.String(),
		MessageKey:  "report_composition." + finding.code.String(),
		SafeDetails: finding.details.public(),
		Severity:    "error",
	}
}

// findingSet collects distinct findings: a repeat of one already held is
// the same issue and is not kept again.
type findingSet struct {
	held     map[compositionFinding]struct{}
	findings []compositionFinding
}

func (s *findingSet) add(finding compositionFinding) {
	if _, repeated := s.held[finding]; repeated {
		return
	}
	if s.held == nil {
		s.held = map[compositionFinding]struct{}{}
	}
	s.held[finding] = struct{}{}
	s.findings = append(s.findings, finding)
}

// sortCompositionFindings puts distinct findings in Table 12-D1 order. Stage
// comes from each code's Table 12-E entry, never from its spelling.
func sortCompositionFindings(findings []compositionFinding) {
	slices.SortFunc(findings, compareFindings)
}

func compareFindings(a, b compositionFinding) int {
	for _, order := range []int{
		cmp.Compare(a.code.stage(), b.code.stage()),
		cmp.Compare(a.sourceArray, b.sourceArray),
		compareCompositionSourceIndex(a.sourceIndex, b.sourceIndex),
		comparePresentFirst(a.details.compositionOpID, b.details.compositionOpID),
		comparePresentFirst(a.details.diagramID, b.details.diagramID),
		comparePresentFirst(a.details.authoredTextID, b.details.authoredTextID),
		comparePresentFirst(a.details.targetRef, b.details.targetRef),
		strings.Compare(a.code.String(), b.code.String()),
	} {
		if order != 0 {
			return order
		}
	}
	if a.details == b.details {
		return 0
	}
	return bytes.Compare(a.details.canonical(), b.details.canonical())
}

// comparePresentFirst orders a stable local identity: present before
// absent, then by exact value.
func comparePresentFirst(a, b string) int {
	if (a == "") != (b == "") {
		if a != "" {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

// publicCompositionFindings renders the first maxSummaryIssues of sorted
// distinct findings as summary issues and reports the first failing stage,
// or nil when there is none.
func publicCompositionFindings(sorted []compositionFinding) ([]compositionIssue, *string) {
	listed := sorted[:min(len(sorted), maxSummaryIssues)]
	public := make([]compositionIssue, 0, len(listed))
	for _, finding := range listed {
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
