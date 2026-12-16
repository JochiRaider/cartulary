package reportcomposition

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// TestCompositionClosedObjectsNameOmittedMembers_Unit holds the closed-object
// check to REQ-RC-019b: omitting any member of an object in Tables 10-A to
// 10-G or 11-A, or of a Table 11-B payload, fails with
// composition_schema_invalid naming that member's path, and so does omitting
// a Table 7-A member of an inline document. A narrower code applies only to
// an object that passed the check: an unknown member of a layout object stays
// the layout's own (REQ-RC-063d), as does any defect of a waypoint, whose
// Table 10-H lies outside REQ-RC-019b. An unknown member's name is never
// echoed. A member of the wrong type or token is named the same way, and a
// layout's whole tree passes the check before any rule judges its values.
func TestCompositionClosedObjectsNameOmittedMembers_Unit(t *testing.T) {
	const (
		section   = `{"anchor_kind":"section_anchor","template_section_decl_id":"summary","expansion_key":null}`
		block     = `{"anchor_kind":"block_anchor","section_anchor":` + section + `,"block_kind":"paragraph","record_anchor":null}`
		owned     = `{"anchor_kind":"diagram_anchor","decl_id":"owned"}`
		templated = `{"anchor_kind":"diagram_anchor","decl_id":"template-diagram"}`
		override  = `{"target":{"target_kind":"vertex","ref":"vx_opaque-mermaid"},"label":"Renamed"}`
		texts     = `[` +
			`{"authored_text_id":"title","text_role":"title_override","body":"Title","disclosure_partition_ref":"internal_only"},` +
			`{"authored_text_id":"notes","text_role":"speaker_notes","body":"Notes","disclosure_partition_ref":"internal_only"},` +
			`{"authored_text_id":"text","text_role":"authored_text","body":"Text","disclosure_partition_ref":"internal_only"}]`
	)
	ownedDecl := strings.Replace(testGraphDecl, `"decl_id":"diagram"`, `"decl_id":"owned"`, 1)
	overriding := strings.Replace(testManualDecl(testManualLayout), `"label_overrides":[]`, `"label_overrides":[`+override+`]`, 1)
	op := func(kind, payload string) string {
		return `{"op_id":"op","op_kind":"` + kind + `","on_unresolved":"fail","payload":{` + payload + `}}`
	}
	payloads := map[string]string{
		"exclude_section":         `"section_anchor":` + section,
		"reorder_sections":        `"section_anchors":[` + section + `]`,
		"override_slide_layout":   `"section_anchor":` + section + `,"layout_id":"two-column"`,
		"override_title":          `"section_anchor":` + section + `,"authored_text_ref":"title"`,
		"set_speaker_notes":       `"section_anchor":` + section + `,"authored_text_ref":"notes"`,
		"insert_authored_block":   `"block_anchor":` + block + `,"position":"after","authored_text_ref":"text"`,
		"exclude_block":           `"block_anchor":` + block,
		"override_click_profile":  `"section_anchor":` + section + `,"click_profile":"reveal_blocks"`,
		"insert_diagram_slide":    `"diagram_anchor":` + owned + `,"section_anchor":` + section + `,"position":"before"`,
		"exclude_diagram":         `"diagram_anchor":` + templated,
		"override_diagram_labels": `"diagram_anchor":` + templated + `,"label_overrides":[` + override + `]`,
	}
	if len(payloads) != len(operationPayloadMembers) {
		t.Fatalf("the table covers %d op_kinds, Table 11-B has %d", len(payloads), len(operationPayloadMembers))
	}
	// edit decodes an item, applies change to it and encodes it again.
	edit := func(item string, change func(map[string]any)) string {
		t.Helper()
		value, err := decodeCanonical([]byte(item))
		if err != nil {
			t.Fatal(err)
		}
		change(value.(map[string]any))
		encoded, err := canonicalJSON(value)
		if err != nil {
			t.Fatal(err)
		}
		return string(encoded)
	}
	// at is the object a path names inside an item; an array step takes its
	// first element.
	at := func(item map[string]any, path []string) map[string]any {
		object := item
		for _, step := range path {
			switch next := object[step].(type) {
			case map[string]any:
				object = next
			case []any:
				object = next[0].(map[string]any)
			default:
				t.Fatalf("no object at %s", step)
			}
		}
		return object
	}
	expect := func(name string, summary validationSummary, code, field string) {
		t.Helper()
		if summary.Valid || len(summary.Issues) != 1 || summary.Issues[0].Code != code || summary.Issues[0].SafeDetails["field"] != field {
			t.Errorf("%s: issues %v, want one %s naming %q", name, summary.Issues, code, field)
		}
	}
	type document struct{ ops, decls string }
	validate := func(doc document) validationSummary {
		return validateDraft(json.RawMessage(doc.ops), json.RawMessage(doc.decls), json.RawMessage(texts))
	}
	// omitEach omits, one at a time, every member of the object at path in
	// the item place puts in a document.
	omitEach := func(item string, path []string, members []string, place func(string) document) {
		t.Helper()
		if !validate(place(item)).Valid {
			t.Fatalf("base item for %v is invalid: %v", path, validate(place(item)).Issues)
		}
		prefix := strings.Join(path, ".")
		for _, member := range members {
			want := member
			if prefix != "" {
				want = prefix + "." + member
			}
			omitted := edit(item, func(object map[string]any) { delete(at(object, path), member) })
			expect("omitted "+want, validate(place(omitted)), "composition_schema_invalid", want)
		}
	}
	// malformEach gives, one at a time, every member of the object at path a
	// value of no member's type.
	malformEach := func(item string, path []string, members []string, place func(string) document) {
		t.Helper()
		prefix := strings.Join(path, ".")
		for _, member := range members {
			want := member
			if prefix != "" {
				want = prefix + "." + member
			}
			malformed := edit(item, func(object map[string]any) { at(object, path)[member] = true })
			expect("malformed "+want, validate(place(malformed)), "composition_schema_invalid", want)
		}
	}
	asDecl := func(item string) document { return document{ops: `[]`, decls: `[` + item + `]`} }
	asOp := func(item string) document { return document{ops: `[` + item + `]`, decls: `[` + ownedDecl + `]`} }

	// Tables 10-A to 10-G.
	omitEach(overriding, nil, diagramDeclMembers, asDecl)
	omitEach(overriding, []string{"label_overrides"}, []string{"target", "label"}, asDecl)
	omitEach(overriding, []string{"label_overrides", "target"}, []string{"target_kind", "ref"}, asDecl)
	omitEach(overriding, []string{"layout"}, []string{"schema_id", "coordinate_space", "node_positions", "edge_routes"}, asDecl)
	omitEach(overriding, []string{"layout", "coordinate_space"}, []string{"unit", "origin", "width", "height"}, asDecl)
	omitEach(overriding, []string{"layout", "node_positions"}, []string{"target_ref", "x", "y", "width", "height"}, asDecl)
	omitEach(overriding, []string{"layout", "edge_routes"}, []string{"target_ref", "route_kind", "waypoints"}, asDecl)
	// Table 11-A and every Table 11-B payload.
	omitEach(op("exclude_section", payloads["exclude_section"]), nil, operationMembers, asOp)
	for kind, payload := range payloads {
		omitEach(op(kind, payload), []string{"payload"}, operationPayloadMembers[kind], asOp)
	}
	omitEach(op("override_diagram_labels", payloads["override_diagram_labels"]), []string{"payload", "label_overrides"}, []string{"target", "label"}, asOp)
	// Table 8-A: each anchor, and each anchor inside one, names its member.
	sectionMembers := []string{"anchor_kind", "template_section_decl_id", "expansion_key"}
	recorded := op("exclude_block", `"block_anchor":`+strings.Replace(block, `"record_anchor":null`, `"record_anchor":{"anchor_kind":"record_anchor","record_id":"record-1"}`, 1))
	anchors := []struct {
		item    string
		path    []string
		members []string
	}{
		{op("exclude_section", payloads["exclude_section"]), []string{"payload", "section_anchor"}, sectionMembers},
		{op("reorder_sections", payloads["reorder_sections"]), []string{"payload", "section_anchors"}, sectionMembers},
		{op("exclude_block", payloads["exclude_block"]), []string{"payload", "block_anchor"}, []string{"anchor_kind", "section_anchor", "block_kind", "record_anchor"}},
		{op("exclude_block", payloads["exclude_block"]), []string{"payload", "block_anchor", "section_anchor"}, sectionMembers},
		{recorded, []string{"payload", "block_anchor", "record_anchor"}, []string{"anchor_kind", "record_id"}},
		{op("exclude_diagram", payloads["exclude_diagram"]), []string{"payload", "diagram_anchor"}, []string{"anchor_kind", "decl_id"}},
	}
	for _, anchor := range anchors {
		omitEach(anchor.item, anchor.path, anchor.members, asOp)
		malformEach(anchor.item, anchor.path, anchor.members, asOp)
	}

	// Tables 10-A to 10-C, 11-A and 11-B: a member of the wrong type or token
	// is named like an omitted one. A layout of the wrong type is the
	// layout's own defect.
	declMembers := make([]string, 0, len(diagramDeclMembers))
	for _, member := range diagramDeclMembers {
		if member != "layout" {
			declMembers = append(declMembers, member)
		}
	}
	malformEach(overriding, nil, declMembers, asDecl)
	malformEach(overriding, []string{"label_overrides"}, []string{"label"}, asDecl)
	malformEach(overriding, []string{"label_overrides", "target"}, []string{"target_kind", "ref"}, asDecl)
	expect("malformed layout", validate(asDecl(edit(overriding, func(item map[string]any) { item["layout"] = true }))), "diagram_layout_invalid", "layout")
	malformEach(op("exclude_section", payloads["exclude_section"]), nil, operationMembers, asOp)
	for kind, payload := range payloads {
		malformEach(op(kind, payload), []string{"payload"}, operationPayloadMembers[kind], asOp)
	}

	// REQ-RC-019b before REQ-RC-063d: an omission anywhere in a layout's tree
	// is reported whatever rule its values, or its declaration, also break.
	manual := testManualDecl(testManualLayout)
	for name, change := range map[string]func(map[string]any){
		"wrong schema_id": func(item map[string]any) {
			at(item, []string{"layout"})["schema_id"] = "other"
			delete(at(item, []string{"layout", "node_positions"}), "x")
		},
		"empty coordinate space": func(item map[string]any) {
			at(item, []string{"layout", "coordinate_space"})["width"] = 0
			delete(at(item, []string{"layout", "node_positions"}), "x")
		},
		"auto mode": func(item map[string]any) {
			item["layout_mode"] = "auto"
			delete(at(item, []string{"layout", "node_positions"}), "x")
		},
		"sequence diagram": func(item map[string]any) {
			item["diagram_kind"] = "sequence"
			delete(at(item, []string{"layout", "node_positions"}), "x")
		},
	} {
		expect(name+" over an omission", validate(asDecl(edit(manual, change))), "composition_schema_invalid", "layout.node_positions.x")
	}

	// An unknown member names the object that holds it, never itself. In a
	// layout object it is the layout's own defect.
	unknown := func(object map[string]any) { object["secret_name"] = true }
	expect("unknown declaration member", validate(asDecl(edit(overriding, unknown))), "composition_schema_invalid", "diagram_decls")
	expect("unknown target member", validate(asDecl(edit(overriding, func(item map[string]any) { unknown(at(item, []string{"label_overrides", "target"})) }))), "composition_schema_invalid", "label_overrides.target")
	expect("unknown payload member", validate(asOp(edit(op("exclude_section", payloads["exclude_section"]), func(item map[string]any) { unknown(at(item, []string{"payload"})) }))), "composition_schema_invalid", "payload")
	expect("unknown layout member", validate(asDecl(edit(overriding, func(item map[string]any) { unknown(at(item, []string{"layout"})) }))), "diagram_layout_invalid", "layout")
	expect("unknown node position member", validate(asDecl(edit(overriding, func(item map[string]any) { unknown(at(item, []string{"layout", "node_positions"})) }))), "diagram_layout_invalid", "layout.node_positions")
	// Table 10-H is one of REQ-RC-019b's tables (SP-22): an omitted waypoint
	// member is a schema defect, and an unknown one the layout's own.
	expect("omitted waypoint member", validate(asDecl(edit(overriding, func(item map[string]any) {
		delete(at(item, []string{"layout", "edge_routes", "waypoints"}), "y")
	}))), "composition_schema_invalid", "layout.edge_routes.waypoints.y")
	expect("unknown waypoint member", validate(asDecl(edit(overriding, func(item map[string]any) {
		unknown(at(item, []string{"layout", "edge_routes", "waypoints"}))
	}))), "diagram_layout_invalid", "layout.edge_routes.waypoints")

	// Table 11-C and REQ-RC-071: no two overrides share a target, in a
	// declaration or a payload; Table 10-A: a replaced declaration is named by
	// an identifier.
	twice := `[` + override + `,` + strings.Replace(override, "Renamed", "Other", 1) + `]`
	expect("duplicate declaration targets", validate(asDecl(strings.Replace(overriding, `"label_overrides":[`+override+`]`, `"label_overrides":`+twice, 1))), "composition_schema_invalid", "label_overrides")
	expect("duplicate payload targets", validate(asOp(op("override_diagram_labels", `"diagram_anchor":`+templated+`,"label_overrides":`+twice))), "composition_schema_invalid", "payload.label_overrides")
	for _, replaced := range []string{`""`, `"other/diagram"`, `1`} {
		expect("replaces_decl_id "+replaced, validate(asDecl(strings.Replace(testGraphDecl, `"replaces_decl_id":null`, `"replaces_decl_id":`+replaced, 1))), "composition_schema_invalid", "replaces_decl_id")
	}

	// Table 7-A: an inline document missing a member, or carrying the
	// preview-source schema, is refused at its envelope (G-40).
	record := resourceRecord{CompositionID: uuid.New(), IncidentID: uuid.New(), TemplateID: "template", TemplateVersion: "1", Draft: storedDraft(`[]`, `[]`, `[]`)}
	sealed, _, err := canonicalComposition(record, 1)
	if err != nil {
		t.Fatal(err)
	}
	if summary := inlineSummary(t, record, sealed); !summary.Valid {
		t.Fatalf("base inline document is invalid: %v", summary.Issues)
	}
	for _, member := range versionSourceMembers {
		omitted := edit(string(sealed), func(object map[string]any) { delete(object, member) })
		expect("inline document without "+member, inlineSummary(t, record, json.RawMessage(omitted)), "composition_schema_invalid", member)
	}
	preview := edit(string(sealed), func(object map[string]any) { object["schema_id"] = PreviewSourceSchemaID })
	expect("inline preview source", inlineSummary(t, record, json.RawMessage(preview)), "composition_schema_invalid", "schema_id")
	// Each envelope member the reader judges is named when its value fails.
	for _, member := range []string{"composition_id", "incident_id", "template_id", "template_version", "authored_against_snapshot_id", "composition_version", "composition_sha256"} {
		malformed := edit(string(sealed), func(object map[string]any) { object[member] = true })
		expect("inline document with a malformed "+member, inlineSummary(t, record, json.RawMessage(malformed)), "composition_schema_invalid", member)
	}
}
