package reportcomposition

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"reflect"
	"strings"
	"testing"
)

func TestCompositionLocalValidationScopeAndOrdering_Unit(t *testing.T) {
	for _, raw := range []string{`{"validation_context":null}`, `{"validation_context":{}}`, `{"release_scope":"external_release"}`, `{"release_scope":null}`, `{"snapshot_id":"ignored"}`} {
		if _, err := decodeValidateRequest(testMembers(raw)); err == nil || answerOf(err).Status != 400 {
			t.Fatal("retired contextual validation input was accepted", raw, err)
		}
	}
	// Source array order wins over validator call order and local ID spelling.
	ops := json.RawMessage(`[{"op_id":"z","op_kind":"unknown","on_unresolved":"fail","payload":{}},{"op_id":"a","op_kind":"unknown","on_unresolved":"fail","payload":{}}]`)
	diagrams := json.RawMessage(`[{"decl_id":"diagram","unknown":true}]`)
	texts := json.RawMessage(`[{"authored_text_id":"text","unknown":true}]`)
	summary := validateDraft(ops, diagrams, texts)
	if summary.ValidationScope != "local_authoring" || summary.Valid || summaryStage(summary) != "schema_validation" {
		t.Fatal("ambiguous validation scope", summary)
	}
	issues := summary.Issues
	if len(issues) != 4 || issues[0].SafeDetails["composition_op_id"] != "z" || issues[1].SafeDetails["composition_op_id"] != "a" || issues[2].SafeDetails["field"] != "replaces_decl_id" || issues[3].SafeDetails["field"] != "text_role" {
		t.Fatal("issue order depended on traversal or ID spelling", issues)
	}
	// A later stage in an earlier source array cannot precede a schema
	// defect in a later one: the second insert of one diagram (operation
	// validation, in deck_ops) follows an authored text missing its members.
	insert := `{"op_id":"%s","op_kind":"insert_diagram_slide","on_unresolved":"fail","payload":{"diagram_anchor":{"anchor_kind":"diagram_anchor","decl_id":"diagram"},"section_anchor":{"anchor_kind":"section_anchor","template_section_decl_id":"summary","expansion_key":null},"position":"after"}}`
	twice := json.RawMessage(`[` + fmt.Sprintf(insert, "first") + `,` + fmt.Sprintf(insert, "second") + `]`)
	summary = validateDraft(twice, json.RawMessage(`[`+testGraphDecl+`]`), texts)
	issues = summary.Issues
	if len(issues) < 2 || issues[0].Code != "composition_schema_invalid" || issues[0].SafeDetails["field"] != "text_role" || issues[len(issues)-1].Code != "composition_duplicate_diagram_insert" {
		t.Fatal("a later stage in an earlier source array preceded a schema defect", issues)
	}
	badTitle := json.RawMessage(`[{"authored_text_id":"title","text_role":"title_override","body":"bad\nline","disclosure_partition_ref":"internal_only"}]`)
	if only := validateDraft(json.RawMessage(`[]`), json.RawMessage(`[]`), badTitle); summaryStage(only) != "authored_text_validation" {
		t.Fatal("first failing stage was mislabeled", only)
	}
	// Schema beats a bad digest; resource binding beats digest and later semantics.
	record := resourceRecord{CompositionID: uuid.New(), IncidentID: uuid.New(), TemplateID: "template", TemplateVersion: "1", Draft: storedDraft(`[]`, `[]`, `[]`)}
	raw, _, err := canonicalComposition(record, 1)
	if err != nil {
		t.Fatal(err)
	}
	object, _ := decodeCompositionObject(raw)
	object["composition_sha256"] = strings.Repeat("0", 64)
	object["deck_ops"] = []any{map[string]any{"op_id": "bad", "op_kind": "unknown", "on_unresolved": "fail", "payload": map[string]any{}}}
	raw, _ = canonicalJSON(object)
	if result := inlineSummary(t, record, raw); summaryStage(result) != "schema_validation" {
		t.Fatal("digest masked a schema defect", result)
	}
	object["deck_ops"] = []any{}
	object["incident_id"] = uuid.NewString()
	raw, _ = canonicalJSON(object)
	if result := inlineSummary(t, record, raw); summaryStage(result) != "resource_binding_validation" {
		t.Fatal("digest masked a binding defect", result)
	}
	// Each source states its own metadata. An inline document names a version
	// only once it is admitted; a retained version always names its stored
	// version and digest, valid or not.
	metadata := func(summary validationSummary) [3]any {
		var id, version, digest any
		if summary.CompositionID != nil {
			id = summary.CompositionID.String()
		}
		if summary.CompositionVersion != nil {
			version = *summary.CompositionVersion
		}
		if summary.CompositionSHA256 != nil {
			digest = *summary.CompositionSHA256
		}
		return [3]any{id, version, digest}
	}
	id := record.CompositionID.String()
	if got := metadata(inlineSummary(t, record, raw)); got != [3]any{id, nil, nil} {
		t.Fatal("invalid inline summary named a version", got)
	}
	canonical, digest, err := canonicalComposition(record, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := metadata(inlineSummary(t, record, canonical)); got != [3]any{id, "v1", digest} {
		t.Fatal("valid inline summary lost its declared version", got)
	}
	retained := versionRecord{CompositionID: record.CompositionID, CompositionVersion: 1, CompositionSHA256: digest, CanonicalComposition: canonical}
	if got := metadata(versionSummary(t, record, retained)); got != [3]any{id, "v1", digest} {
		t.Fatal("valid retained summary lost its stored identity", got)
	}
	retained.CompositionSHA256 = strings.Repeat("0", 64)
	if summary := versionSummary(t, record, retained); summary.Valid || metadata(summary) != [3]any{id, "v1", retained.CompositionSHA256} {
		t.Fatal("invalid retained summary lost its stored identity", summary)
	}
	if got := metadata(validationSummaryForResource(record)); got != [3]any{id, nil, nil} {
		t.Fatal("draft summary named a version", got)
	}
	// Nested source positions and field details stay independent of append order.
	findings := []compositionFinding{
		compositionIssueAt(sourceEdgeRoutes, 0)(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": "d", "target_ref": "edge"}),
		compositionIssueAt(sourceNodePositions, 1)(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": "d", "target_ref": "a"}),
		compositionIssueAt(sourceNodePositions, 0)(CodeDiagramLayoutUnknownTarget, map[string]any{"diagram_id": "d", "target_ref": "z"}),
	}
	sortCompositionFindings(findings)
	first, stage := publicCompositionFindings(findings)
	if stage == nil || *stage != "diagram_validation" || first[0].SafeDetails["target_ref"] != "z" || first[2].SafeDetails["target_ref"] != "edge" {
		t.Fatal("nested source order changed", first)
	}
	reverse := []compositionFinding{findings[2], findings[1], findings[0]}
	sortCompositionFindings(reverse)
	second, _ := publicCompositionFindings(reverse)
	if !reflect.DeepEqual(first, second) {
		t.Fatal("diagnostics depend on append order")
	}
	// Each locally emitted diagram code has a single-defect witness.
	const validDiagram = testGraphDecl
	if clean := validateDraft(json.RawMessage(`[]`), json.RawMessage(`[`+validDiagram+`]`), json.RawMessage(`[]`)); !clean.Valid {
		t.Fatal("valid diagram declaration rejected", clean)
	}
	for code, decls := range map[string]string{
		"composition_duplicate_id":               `[` + validDiagram + `,` + validDiagram + `]`,
		"composition_replacement_target_missing": `[` + strings.Replace(validDiagram, `"replaces_decl_id":null`, `"replaces_decl_id":"other"`, 1) + `]`,
		"raw_generated_source_invalid":           `[` + strings.Replace(validDiagram, `"rule_id":"explicit_refs",`, `"rule_id":"explicit_refs","mermaid_source":"graph TD",`, 1) + `]`,
		"diagram_label_override_invalid":         `[` + strings.Replace(validDiagram, `"label_overrides":[]`, `"label_overrides":[{"target":{"target_kind":"vertex","ref":"vx_opaque-mermaid"},"label":"Re\nnamed"}]`, 1) + `]`,
		// A target's closed tokens are schema, not the override's (G-29).
		"composition_schema_invalid": `[` + strings.Replace(validDiagram, `"label_overrides":[]`, `"label_overrides":[{"target":{"target_kind":"section","ref":"vx_opaque-mermaid"},"label":"Renamed"}]`, 1) + `]`,
	} {
		summary := validateDraft(json.RawMessage(`[]`), json.RawMessage(decls), json.RawMessage(`[]`))
		found := false
		for _, issue := range summary.Issues {
			found = found || issue.Code == code
		}
		if summary.Valid || !found {
			t.Fatalf("%s was not reported: %#v", code, summary)
		}
	}
	// REQ-RC-044: anchor grammar defects, including generated-ID members and
	// kinds, fail closed-schema validation with exactly one schema issue.
	titleText := json.RawMessage(`[{"authored_text_id":"text","text_role":"title_override","body":"Title","disclosure_partition_ref":"internal_only"}]`)
	titleOp := func(anchor string) json.RawMessage {
		return json.RawMessage(`[{"op_id":"op","op_kind":"override_title","on_unresolved":"fail","payload":{"section_anchor":` + anchor + `,"authored_text_ref":"text"}}]`)
	}
	if clean := validateDraft(titleOp(`{"anchor_kind":"section_anchor","template_section_decl_id":"summary","expansion_key":null}`), json.RawMessage(`[]`), titleText); !clean.Valid {
		t.Fatal("valid section anchor rejected", clean)
	}
	for name, anchor := range map[string]string{
		"generated section member": `{"anchor_kind":"section_anchor","template_section_decl_id":"summary","expansion_key":null,"generated_section_id":"section-3"}`,
		"generated slide kind":     `{"anchor_kind":"generated_slide","slide_id":"slide-3"}`,
		"generated path":           `{"anchor_kind":"section_anchor","template_section_decl_id":"slides/3","expansion_key":null}`,
	} {
		summary := validateDraft(titleOp(anchor), json.RawMessage(`[]`), titleText)
		issues := summary.Issues
		if summary.Valid || len(issues) != 1 || issues[0].Code != "composition_schema_invalid" {
			t.Fatalf("%s anchor: %#v", name, summary)
		}
	}
	unsafe := issue(CodeSchemaInvalid, map[string]any{"composition_op_id": "secret/value", "target_ref": "https://private.invalid", "unexpected": "raw payload", "field": "deck_ops"}).public()
	if details := unsafe.SafeDetails; len(details) != 1 || details["field"] != "deck_ops" {
		t.Fatal("unsafe diagnostic values escaped", unsafe)
	}
}

// summaryStage is the summary's stage token, or nil when it has none.
func summaryStage(summary validationSummary) any {
	if summary.Stage == nil {
		return nil
	}
	return *summary.Stage
}

// inlineSummary is validateInlineComposition for a source that cannot cause
// a server fault.
func inlineSummary(t *testing.T, record resourceRecord, raw json.RawMessage) validationSummary {
	t.Helper()
	summary, err := validateInlineComposition(record, raw)
	if err != nil {
		t.Fatal("inline validation answered a server fault", err)
	}
	return summary
}

// versionSummary is validationSummaryForVersion for a version that cannot
// cause a server fault.
func versionSummary(t *testing.T, record resourceRecord, version versionRecord) validationSummary {
	t.Helper()
	summary, err := validationSummaryForVersion(record, version)
	if err != nil {
		t.Fatal("version validation answered a server fault", err)
	}
	return summary
}
