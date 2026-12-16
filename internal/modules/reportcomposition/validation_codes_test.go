package reportcomposition

import "testing"

// Every declared code carries its Table 12-E token and stage, and the stages
// follow Table 12-A order, so finding order and the first failing stage cannot
// drift from the tables. The check runs both ways: every Table 12-E token is
// declared here, or is one of the render-time codes only Reporting emits,
// under its own reason-code registry (Reporting Table 23-F). A new Table 12-E
// code must be placed on one side.
func TestCompositionValidationCodesFollowTable12E_Unit(t *testing.T) {
	stages := []string{
		"schema_validation", "resource_binding_validation", "canonical_digest_validation",
		"template_vocab_validation", "anchor_validation", "authored_text_validation",
		"diagram_validation", "operation_validation",
	}
	if len(validationStageTokens) != len(stages) {
		t.Fatalf("declared %d stages, Table 12-A has %d", len(validationStageTokens), len(stages))
	}
	for index, want := range stages {
		if got := validationStage(index).String(); got != want {
			t.Errorf("stage %d = %q, want %q", index, got, want)
		}
	}
	table12E := map[string]string{
		"composition_schema_invalid":                    "schema_validation",
		"composition_duplicate_id":                      "schema_validation",
		"composition_incident_mismatch":                 "resource_binding_validation",
		"composition_preview_input_invalid":             "resource_binding_validation",
		"composition_preview_limit_exceeded":            "resource_binding_validation",
		"composition_limit_exceeded":                    "schema_validation",
		"composition_template_mismatch":                 "resource_binding_validation",
		"composition_id_mismatch":                       "resource_binding_validation",
		"composition_not_found":                         "resource_binding_validation",
		"composition_version_not_found":                 "resource_binding_validation",
		"composition_draft_version_conflict":            "resource_binding_validation",
		"composition_version_bound":                     "resource_binding_validation",
		"composition_digest_mismatch":                   "canonical_digest_validation",
		"composition_source_invalid":                    "schema_validation",
		"composition_validation_context_invalid":        "resource_binding_validation",
		"composition_resource_retired":                  "resource_binding_validation",
		"composition_anchor_unresolved":                 "anchor_validation",
		"composition_anchor_ambiguous":                  "anchor_validation",
		"composition_drop_invalid_for_external_release": "anchor_validation",
		"composition_duplicate_diagram_insert":          "operation_validation",
		"authored_text_not_permitted":                   "authored_text_validation",
		"authored_title_limit_exceeded":                 "authored_text_validation",
		"authored_text_limit_exceeded":                  "authored_text_validation",
		"authored_subject_ref_unresolved":               "authored_text_validation",
		"raw_generated_source_invalid":                  "diagram_validation",
		"diagram_label_override_invalid":                "diagram_validation",
		"diagram_selection_missing_ref":                 "diagram_validation",
		"composition_replacement_target_missing":        "diagram_validation",
		"diagram_layout_invalid":                        "diagram_validation",
		"diagram_layout_missing_node_position":          "diagram_validation",
		"diagram_layout_duplicate_target":               "diagram_validation",
		"diagram_layout_unknown_target":                 "diagram_validation",
		"manual_layout_not_supported_for_output_kind":   "diagram_validation",
	}
	renderOnly := map[string]bool{
		"composition_anchor_unresolved":                 true,
		"composition_anchor_ambiguous":                  true,
		"composition_drop_invalid_for_external_release": true,
		"authored_text_not_permitted":                   true,
		"diagram_layout_missing_node_position":          true,
		"manual_layout_not_supported_for_output_kind":   true,
	}
	if codeNone.String() != "" {
		t.Fatalf("codeNone has token %q", codeNone.String())
	}
	seen := map[string]bool{}
	for code := codeNone + 1; int(code) < len(validationCodes); code++ {
		token := code.String()
		want, ok := table12E[token]
		switch {
		case !ok:
			t.Errorf("code %d declares %q, which Table 12-E does not define", code, token)
		case renderOnly[token]:
			t.Errorf("code %d declares %q, which only Reporting emits", code, token)
		case seen[token]:
			t.Errorf("code %d repeats %q", code, token)
		case code.stage().String() != want:
			t.Errorf("%s has stage %q, Table 12-E gives %q", token, code.stage(), want)
		}
		seen[token] = true
	}
	for token := range table12E {
		if !seen[token] && !renderOnly[token] {
			t.Errorf("Table 12-E defines %q, which no code declares and Reporting does not own", token)
		}
	}
	public := issue(CodeDiagramLayoutInvalid, nil).public()
	if public.Code != "diagram_layout_invalid" || public.MessageKey != "report_composition.diagram_layout_invalid" || public.Severity != "error" {
		t.Fatalf("issue does not carry its table token: %#v", public)
	}
	if err := newRenderSourceError(CodeIDMismatch); err.Error() != "reportcomposition: composition_id_mismatch" || err.Code != CodeIDMismatch {
		t.Fatalf("render-source error lost its code: %#v", err)
	}
}
