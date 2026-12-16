package reportcomposition

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
)

// TestCompositionOperationMatrix_Unit holds the shared validator to Tables
// 11-A to 11-D and REQ-RC-063, 070, 071 and 071a: every op_kind with a valid
// payload, a missing member and an extra member, then each rule of Tables
// 11-C and 11-D that needs no template or snapshot, and the Table 9-B hard
// limits Reporting owns.
func TestCompositionOperationMatrix_Unit(t *testing.T) {
	const (
		section      = `{"anchor_kind":"section_anchor","template_section_decl_id":"summary","expansion_key":null}`
		otherSection = `{"anchor_kind":"section_anchor","template_section_decl_id":"findings","expansion_key":"k1"}`
		record       = `{"anchor_kind":"record_anchor","record_id":"record-1"}`
		block        = `{"anchor_kind":"block_anchor","section_anchor":` + section + `,"block_kind":"paragraph","record_anchor":null}`
		owned        = `{"anchor_kind":"diagram_anchor","decl_id":"owned"}`
		templated    = `{"anchor_kind":"diagram_anchor","decl_id":"template-diagram"}`
		override     = `{"target":{"target_kind":"vertex","ref":"vx_opaque-mermaid"},"label":"Renamed"}`
	)
	texts := `[` +
		`{"authored_text_id":"title","text_role":"title_override","body":"Title","disclosure_partition_ref":"internal_only"},` +
		`{"authored_text_id":"notes","text_role":"speaker_notes","body":"Notes","disclosure_partition_ref":"internal_only"},` +
		`{"authored_text_id":"text","text_role":"authored_text","body":"Text","disclosure_partition_ref":"internal_only"}]`
	decls := `[{"decl_id":"owned","diagram_kind":"flowchart","diagram_source_kind":"graph","source_graph_view_id":"mermaid-view","selection_rule":{"schema_id":"diagram_selection_rule.v1","rule_id":"explicit_refs","vertex_refs":["vx_opaque-mermaid"],"edge_refs":[],"seed_vertex_refs":[],"depth":null,"edge_kind_filter":[],"timeline_record_ids":[],"overflow_policy":"fail"}}]`
	validate := func(ops ...string) validationSummary {
		return validateDraft(json.RawMessage(`[`+strings.Join(ops, ",")+`]`), json.RawMessage(decls), json.RawMessage(texts))
	}
	op := func(id, kind, payload string) string {
		return `{"op_id":"` + id + `","op_kind":"` + kind + `","on_unresolved":"fail","payload":{` + payload + `}}`
	}
	codes := func(summary validationSummary) []string {
		out := make([]string, 0, len(summary.Issues))
		for _, issue := range summary.Issues {
			out = append(out, issue.Code)
		}
		return out
	}
	expect := func(name, want string, ops ...string) {
		t.Helper()
		summary := validate(ops...)
		got := codes(summary)
		if want == "" {
			if !summary.Valid {
				t.Errorf("%s: rejected a valid draft: %v", name, got)
			}
			return
		}
		if summary.Valid || len(got) != 1 || got[0] != want {
			t.Errorf("%s: issues %v, want exactly %s", name, got, want)
		}
	}

	// Table 11-B: one valid payload per op_kind, in declaration order. The
	// first required member, and an extra member, each fail the schema.
	valid := []struct{ kind, payload, first string }{
		{"exclude_section", `"section_anchor":` + section, `"section_anchor":` + section},
		{"reorder_sections", `"section_anchors":[` + section + `,` + otherSection + `]`, `"section_anchors":[` + section + `,` + otherSection + `]`},
		{"override_slide_layout", `"section_anchor":` + section + `,"layout_id":"two-column"`, `"section_anchor":` + section},
		{"override_title", `"section_anchor":` + section + `,"authored_text_ref":"title"`, `"section_anchor":` + section},
		{"set_speaker_notes", `"section_anchor":` + section + `,"authored_text_ref":"notes"`, `"section_anchor":` + section},
		{"insert_authored_block", `"block_anchor":` + block + `,"position":"after","authored_text_ref":"text"`, `"block_anchor":` + block},
		{"exclude_block", `"block_anchor":` + block, `"block_anchor":` + block},
		{"override_click_profile", `"section_anchor":` + section + `,"click_profile":"reveal_blocks"`, `"section_anchor":` + section},
		{"insert_diagram_slide", `"diagram_anchor":` + owned + `,"section_anchor":` + section + `,"position":"before"`, `"diagram_anchor":` + owned},
		{"exclude_diagram", `"diagram_anchor":` + templated, `"diagram_anchor":` + templated},
		{"override_diagram_labels", `"diagram_anchor":` + templated + `,"label_overrides":[` + override + `]`, `"diagram_anchor":` + templated},
	}
	if len(valid) != len(operationPayloadMembers) {
		t.Fatalf("matrix covers %d op_kinds, Table 11-B has %d", len(valid), len(operationPayloadMembers))
	}
	all := make([]string, 0, len(valid))
	for _, row := range valid {
		if _, declared := operationPayloadMembers[row.kind]; !declared {
			t.Fatalf("%s is not a declared op_kind", row.kind)
		}
		expect(row.kind+" valid", "", op("op", row.kind, row.payload))
		all = append(all, op(row.kind, row.kind, row.payload))
		missing := strings.Replace(row.payload, row.first, "", 1)
		missing = strings.TrimPrefix(missing, ",")
		expect(row.kind+" missing member", "composition_schema_invalid", op("op", row.kind, missing))
		expect(row.kind+" extra member", "composition_schema_invalid", op("op", row.kind, row.payload+`,"note":"x"`))
	}
	expect("every op_kind in one draft", "", all...)

	// Table 11-A: the operation object itself.
	expect("unknown op_kind", "composition_schema_invalid", op("op", "rename_section", `"section_anchor":`+section))
	expect("on_unresolved outside its values", "composition_schema_invalid", strings.Replace(op("op", "exclude_section", `"section_anchor":`+section), `"fail"`, `"ignore"`, 1))
	expect("on_unresolved drop", "", strings.Replace(op("op", "exclude_section", `"section_anchor":`+section), `"fail"`, `"drop"`, 1))
	expect("extra operation member", "composition_schema_invalid", strings.Replace(op("op", "exclude_section", `"section_anchor":`+section), `"op_id"`, `"note":"x","op_id"`, 1))
	expect("op_id outside the identifier grammar", "composition_schema_invalid", op("op/1", "exclude_section", `"section_anchor":`+section))
	expect("duplicate op_id", "composition_duplicate_id", op("op", "exclude_section", `"section_anchor":`+section), op("op", "exclude_block", `"block_anchor":`+block))

	// REQ-RC-070 and Table 11-B: each anchor field holds its own anchor kind.
	expect("record anchor as section anchor", "composition_schema_invalid", op("op", "exclude_section", `"section_anchor":`+record))
	expect("block anchor as section anchor", "composition_schema_invalid", op("op", "override_title", `"section_anchor":`+block+`,"authored_text_ref":"title"`))
	expect("section anchor as block anchor", "composition_schema_invalid", op("op", "exclude_block", `"block_anchor":`+section))
	expect("section anchor as diagram anchor", "composition_schema_invalid", op("op", "exclude_diagram", `"diagram_anchor":`+section))
	expect("diagram anchor in a section list", "composition_schema_invalid", op("op", "reorder_sections", `"section_anchors":[`+section+`,`+templated+`]`))
	expect("record anchor inside a block anchor's section", "composition_schema_invalid", op("op", "exclude_block", `"block_anchor":`+strings.Replace(block, `"section_anchor":`+section, `"section_anchor":`+record, 1)))
	expect("block anchor with a record", "", op("op", "exclude_block", `"block_anchor":`+strings.Replace(block, `"record_anchor":null`, `"record_anchor":`+record, 1)))
	expect("block anchor without record_anchor", "composition_schema_invalid", op("op", "exclude_block", `"block_anchor":`+strings.Replace(block, `,"record_anchor":null`, "", 1)))
	expect("section anchor without expansion_key", "composition_schema_invalid", op("op", "exclude_section", `"section_anchor":`+strings.Replace(section, `,"expansion_key":null`, "", 1)))

	// Table 11-C.
	expect("empty section list", "composition_schema_invalid", op("op", "reorder_sections", `"section_anchors":[]`))
	expect("duplicate section anchors", "composition_schema_invalid", op("op", "reorder_sections", `"section_anchors":[`+section+`,`+section+`]`))
	expect("layout outside the identifier grammar", "composition_schema_invalid", op("op", "override_slide_layout", `"section_anchor":`+section+`,"layout_id":"two/column"`))
	for kind, wrong := range map[string]string{"override_title": "notes", "set_speaker_notes": "text", "insert_authored_block": "title"} {
		payload := `"section_anchor":` + section + `,"authored_text_ref":"` + wrong + `"`
		if kind == "insert_authored_block" {
			payload = `"block_anchor":` + block + `,"position":"after","authored_text_ref":"` + wrong + `"`
		}
		expect(kind+" with another role", "composition_schema_invalid", op("op", kind, payload))
		expect(kind+" with an unknown text", "composition_schema_invalid", op("op", kind, strings.Replace(payload, `"`+wrong+`"`, `"absent"`, 1)))
	}
	expect("position outside its values", "composition_schema_invalid", op("op", "insert_authored_block", `"block_anchor":`+block+`,"position":"inside","authored_text_ref":"text"`))
	expect("click profile outside its values", "composition_schema_invalid", op("op", "override_click_profile", `"section_anchor":`+section+`,"click_profile":"reveal_all"`))
	expect("insert of a template-owned diagram", "composition_schema_invalid", op("op", "insert_diagram_slide", `"diagram_anchor":`+templated+`,"section_anchor":`+section+`,"position":"before"`))
	expect("exclude of a composition-owned diagram", "composition_schema_invalid", op("op", "exclude_diagram", `"diagram_anchor":`+owned))
	expect("empty label overrides", "composition_schema_invalid", op("op", "override_diagram_labels", `"diagram_anchor":`+templated+`,"label_overrides":[]`))
	expect("duplicate label targets", "diagram_label_override_invalid", op("op", "override_diagram_labels", `"diagram_anchor":`+templated+`,"label_overrides":[`+override+`,`+strings.Replace(override, "Renamed", "Other", 1)+`]`))

	// REQ-RC-063: labels follow Reporting's normalization and hard limit.
	label := func(text string) string {
		encoded, _ := json.Marshal(text)
		return op("op", "override_diagram_labels", `"diagram_anchor":`+templated+`,"label_overrides":[`+strings.Replace(override, `"Renamed"`, string(encoded), 1)+`]`)
	}
	expect("label at the hard limit", "", label(strings.Repeat("é", textcontract.DiagramLabelHardLimit)))
	expect("label at the hard limit after whitespace collapse", "", label(strings.Repeat("a", textcontract.DiagramLabelHardLimit-2)+"   b"))
	expect("label above the hard limit", "diagram_label_override_invalid", label(strings.Repeat("a", textcontract.DiagramLabelHardLimit+1)))
	for name, text := range map[string]string{"LF": "a\nb", "C0": "a\x01b", "C1": "a\u0085b", "angle bracket": "a<b", "code fence": "a```b"} {
		expect("label with "+name, "diagram_label_override_invalid", label(text))
	}

	// Table 11-D: one insert per composition-owned declaration; repeated
	// excludes, reorders and overrides stay valid.
	insert := func(id, position string) string {
		return op(id, "insert_diagram_slide", `"diagram_anchor":`+owned+`,"section_anchor":`+section+`,"position":"`+position+`"`)
	}
	expect("second insert of one declaration", "composition_duplicate_diagram_insert", insert("first", "before"), insert("second", "after"))
	if summary := validate(insert("first", "before"), insert("second", "after")); summaryStage(summary) != "operation_validation" || summary.Issues[0].SafeDetails["composition_op_id"] != "second" {
		t.Errorf("duplicate insert names the wrong stage or operation: %#v", summary)
	}
	expect("repeated excludes, reorders and overrides", "",
		op("a", "exclude_section", `"section_anchor":`+section), op("b", "exclude_section", `"section_anchor":`+section),
		op("c", "reorder_sections", `"section_anchors":[`+section+`]`), op("d", "reorder_sections", `"section_anchors":[`+otherSection+`]`),
		op("e", "override_title", `"section_anchor":`+section+`,"authored_text_ref":"title"`), op("f", "override_title", `"section_anchor":`+section+`,"authored_text_ref":"title"`),
		op("g", "override_diagram_labels", `"diagram_anchor":`+templated+`,"label_overrides":[`+override+`]`), op("h", "override_diagram_labels", `"diagram_anchor":`+templated+`,"label_overrides":[`+override+`]`))

	// Table 9-B and REQ-RC-055: local validation applies Reporting's hard
	// limit for each role.
	for _, row := range []struct {
		role, code string
		limit      int
	}{
		{"title_override", "authored_title_limit_exceeded", textcontract.AuthoredTitleHardLimit},
		{"authored_text", "authored_text_limit_exceeded", textcontract.AuthoredTextHardLimit},
		{"speaker_notes", "authored_text_limit_exceeded", textcontract.SpeakerNotesHardLimit},
	} {
		text := func(body string) json.RawMessage {
			encoded, _ := json.Marshal(body)
			return json.RawMessage(`[{"authored_text_id":"t","text_role":"` + row.role + `","body":` + string(encoded) + `,"disclosure_partition_ref":"internal_only"}]`)
		}
		if summary := validateDraft(json.RawMessage(`[]`), json.RawMessage(`[]`), text(strings.Repeat("a", row.limit))); !summary.Valid {
			t.Errorf("%s at its hard limit rejected: %v", row.role, codes(summary))
		}
		if summary := validateDraft(json.RawMessage(`[]`), json.RawMessage(`[]`), text(strings.Repeat("a", row.limit+1))); summary.Valid || codes(summary)[0] != row.code {
			t.Errorf("%s above its hard limit: %v", row.role, codes(summary))
		}
	}
}
