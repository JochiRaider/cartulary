package reportcomposition

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"
)

// TestCompositionCanonicalVectors_Unit pins canonical bytes and digests
// (REQ-RC-040, REQ-RC-041 and Table 6-J) for one document that holds every
// op_kind, both diagram source kinds, a manual layout, all three text roles
// and the characters the encoder escapes or keeps. The golden values were
// produced once and recomputed by an independent canonicalizer written from
// REQ-RC-040; the code under test never recomputes them. A change here is a
// change of every retained digest.
func TestCompositionCanonicalVectors_Unit(t *testing.T) {
	record := vectorResource(storedDraft(vectorDeckOps, vectorDiagramDecls, vectorAuthoredTexts))
	if summary := validateDraft(json.RawMessage(vectorDeckOps), json.RawMessage(vectorDiagramDecls), json.RawMessage(vectorAuthoredTexts)); !summary.Valid {
		t.Fatalf("vector draft is not valid: %#v", summary)
	}
	data, sha, err := canonicalComposition(record, 3)
	if err != nil || string(data) != goldenComposition || sha != goldenCompositionSHA256 {
		t.Fatalf("immutable composition drifted: %s %s %v", data, sha, err)
	}
	if digest, err := compositionDigest([]byte(goldenComposition)); err != nil || digest != goldenCompositionSHA256 {
		t.Fatalf("composition digest = %s, %v", digest, err)
	}
	if _, err := DecodeRenderSource([]byte(goldenComposition)); err != nil {
		t.Fatalf("golden composition rejected: %v", err)
	}
	version := &versionRecord{CompositionID: record.CompositionID, CanonicalComposition: []byte(goldenComposition), CompositionSHA256: goldenCompositionSHA256, CompositionVersion: 3}
	for _, source := range []struct {
		kind, golden, sha string
		version           *versionRecord
	}{
		{"draft", goldenDraftSource, goldenDraftSourceSHA256, nil},
		{"version", goldenVersionSource, goldenVersionSourceSHA256, version},
	} {
		raw, digest, _, _, err := previewSource(record, source.version, PreviewRequest{SourceKind: source.kind})
		if err != nil || string(raw) != source.golden || digest != source.sha {
			t.Fatalf("%s preview source drifted: %s %s %v", source.kind, raw, digest, err)
		}
		if digest, err := previewSourceDigest([]byte(source.golden)); err != nil || digest != source.sha {
			t.Fatalf("%s preview digest = %s, %v", source.kind, digest, err)
		}
		if _, err := DecodeRenderSource([]byte(source.golden)); err != nil {
			t.Fatalf("golden %s source rejected: %v", source.kind, err)
		}
	}
	// Member order and Unicode composition of a request do not reach the
	// bytes: the same draft with reversed item members and NFD bodies is
	// stored as the vector draft. A stored body must already be NFC.
	request, apiErr := decodeBody(testMembers(`{"client_txn_id":"vector","template_id":"cartulary.report.default","template_version":"1","deck_ops":`+
		reverseMembers(t, vectorDeckOps)+`,"diagram_decls":`+reverseMembers(t, vectorDiagramDecls)+`,"authored_texts":`+norm.NFD.String(reverseMembers(t, vectorAuthoredTexts))+`}`), decodeCreateDraftRequest)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	draft, err := admitDraft(request.Arrays.DeckOps, request.Arrays.DiagramDecls, request.Arrays.AuthoredTexts)
	if err != nil {
		t.Fatal(err)
	}
	// G-36: the stored draft holds the golden version's three arrays.
	var golden struct {
		AuthoredTexts json.RawMessage `json:"authored_texts"`
		DeckOps       json.RawMessage `json:"deck_ops"`
		DiagramDecls  json.RawMessage `json:"diagram_decls"`
	}
	if err := json.Unmarshal([]byte(goldenComposition), &golden); err != nil {
		t.Fatal(err)
	}
	if want := storedDraft(string(golden.DeckOps), string(golden.DiagramDecls), string(golden.AuthoredTexts)); !bytes.Equal(draft, want) {
		t.Fatalf("stored draft drifted:\n%s\n%s", draft, want)
	}
	if again, _, err := canonicalComposition(vectorResource(draft), 3); err != nil || !bytes.Equal(again, data) {
		t.Fatalf("input order or composition reached the bytes: %v", err)
	}
	if _, _, err := canonicalComposition(vectorResource(storedDraft(vectorDeckOps, vectorDiagramDecls, norm.NFD.String(vectorAuthoredTexts))), 3); err == nil {
		t.Fatal("a stored NFD body was admitted")
	}
}

func vectorResource(draft json.RawMessage) resourceRecord {
	snapshot := "snapshot-7"
	return resourceRecord{
		CompositionID: uuid.MustParse("10000000-0000-4000-8000-000000000001"), IncidentID: uuid.MustParse("20000000-0000-4000-8000-000000000002"),
		TemplateID: "cartulary.report.default", TemplateVersion: "1", DraftVersion: 4, AuthoredAgainstSnapshotID: &snapshot,
		Draft: draft,
	}
}

// reverseMembers re-encodes a JSON array with every object's members in
// reverse byte order, without changing any value.
func reverseMembers(t *testing.T, raw string) string {
	t.Helper()
	var value any
	decoder := json.NewDecoder(bytes.NewReader([]byte(raw)))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	var write func(any)
	write = func(value any) {
		switch typed := value.(type) {
		case map[string]any:
			keys := make([]string, 0, len(typed))
			for key := range typed {
				keys = append(keys, key)
			}
			slices.Sort(keys)
			slices.Reverse(keys)
			out.WriteByte('{')
			for index, key := range keys {
				if index > 0 {
					out.WriteByte(',')
				}
				encoded, _ := json.Marshal(key)
				out.Write(encoded)
				out.WriteByte(':')
				write(typed[key])
			}
			out.WriteByte('}')
		case []any:
			out.WriteByte('[')
			for index, item := range typed {
				if index > 0 {
					out.WriteByte(',')
				}
				write(item)
			}
			out.WriteByte(']')
		default:
			encoded, _ := json.Marshal(typed)
			out.Write(encoded)
		}
	}
	write(value)
	return out.String()
}

const (
	vectorSection   = `{"template_section_decl_id":"summary","expansion_key":null,"anchor_kind":"section_anchor"}`
	vectorKeyed     = `{"anchor_kind":"section_anchor","template_section_decl_id":"findings","expansion_key":"2026/Q3 é"}`
	vectorRecord    = `{"anchor_kind":"record_anchor","record_id":"record-1"}`
	vectorBlock     = `{"anchor_kind":"block_anchor","section_anchor":` + vectorSection + `,"block_kind":"paragraph","record_anchor":` + vectorRecord + `}`
	vectorOwned     = `{"anchor_kind":"diagram_anchor","decl_id":"diagram"}`
	vectorTemplated = `{"anchor_kind":"diagram_anchor","decl_id":"template-diagram"}`
	vectorOverride  = `{"label":"Primary host","target":{"ref":"vx_opaque-mermaid","target_kind":"vertex"}}`
	vectorDeckOps   = `[` +
		`{"payload":{"section_anchor":` + vectorKeyed + `},"op_kind":"exclude_section","op_id":"op-01","on_unresolved":"drop"},` +
		`{"op_id":"op-02","op_kind":"reorder_sections","on_unresolved":"fail","payload":{"section_anchors":[` + vectorKeyed + `,` + vectorSection + `]}},` +
		`{"op_id":"op-03","op_kind":"override_slide_layout","on_unresolved":"fail","payload":{"section_anchor":` + vectorSection + `,"layout_id":"two-column"}},` +
		`{"op_id":"op-04","op_kind":"override_title","on_unresolved":"fail","payload":{"section_anchor":` + vectorSection + `,"authored_text_ref":"title"}},` +
		`{"op_id":"op-05","op_kind":"set_speaker_notes","on_unresolved":"fail","payload":{"section_anchor":` + vectorSection + `,"authored_text_ref":"notes"}},` +
		`{"op_id":"op-06","op_kind":"insert_authored_block","on_unresolved":"fail","payload":{"block_anchor":` + vectorBlock + `,"position":"after","authored_text_ref":"text"}},` +
		`{"op_id":"op-07","op_kind":"exclude_block","on_unresolved":"drop","payload":{"block_anchor":` + vectorBlock + `}},` +
		`{"op_id":"op-08","op_kind":"override_click_profile","on_unresolved":"fail","payload":{"section_anchor":` + vectorSection + `,"click_profile":"reveal_list_items"}},` +
		`{"op_id":"op-09","op_kind":"insert_diagram_slide","on_unresolved":"fail","payload":{"diagram_anchor":` + vectorOwned + `,"section_anchor":` + vectorSection + `,"position":"before"}},` +
		`{"op_id":"op-10","op_kind":"exclude_diagram","on_unresolved":"fail","payload":{"diagram_anchor":` + vectorTemplated + `}},` +
		`{"op_id":"op-11","op_kind":"override_diagram_labels","on_unresolved":"fail","payload":{"diagram_anchor":` + vectorTemplated + `,"label_overrides":[` + vectorOverride + `]}}]`
	vectorDiagramDecls = `[` +
		`{"decl_id":"diagram","replaces_decl_id":null,"diagram_kind":"flowchart","diagram_source_kind":"graph","source_graph_view_id":"mermaid-view","selection_rule":{"schema_id":"diagram_selection_rule.v1","rule_id":"explicit_refs","vertex_refs":["vx_opaque-mermaid","vx_other"],"edge_refs":["ex_link"],"seed_vertex_refs":[],"depth":null,"edge_kind_filter":[],"timeline_record_ids":[],"overflow_policy":"summarize"},"label_overrides":[` + vectorOverride + `],"layout_mode":"manual","layout":{"schema_id":"composition_diagram_layout.v1","coordinate_space":{"unit":"css_px","origin":"top_left","width":640,"height":360},"node_positions":[{"target_ref":"vx_opaque-mermaid","x":0,"y":0,"width":120,"height":40},{"target_ref":"vx_other","x":400,"y":300,"width":240,"height":60}],"edge_routes":[{"target_ref":"ex_link","route_kind":"polyline","waypoints":[{"x":200,"y":20},{"x":200,"y":330}]}]}},` +
		`{"decl_id":"timeline","replaces_decl_id":null,"diagram_kind":"sequence","diagram_source_kind":"timeline","source_graph_view_id":null,"selection_rule":{"schema_id":"diagram_selection_rule.v1","rule_id":"timeline_sequence","vertex_refs":[],"edge_refs":[],"seed_vertex_refs":[],"depth":null,"edge_kind_filter":[],"timeline_record_ids":["record-1","record-2"],"overflow_policy":"fail"},"label_overrides":[],"layout_mode":"auto","layout":null},` +
		`{"decl_id":"template-replaced","replaces_decl_id":"template-replaced","diagram_kind":"flowchart","diagram_source_kind":"graph","source_graph_view_id":"mermaid-view","selection_rule":{"schema_id":"diagram_selection_rule.v1","rule_id":"neighborhood","vertex_refs":[],"edge_refs":[],"seed_vertex_refs":["vx_opaque-mermaid"],"depth":2,"edge_kind_filter":["connects","owns"],"timeline_record_ids":[],"overflow_policy":"fail"},"label_overrides":[],"layout_mode":"auto","layout":null}]`
	vectorAuthoredTexts = `[` +
		`{"authored_text_id":"title","text_role":"title_override","body":"Q3 \"incident\" review: R&D <ops> — café","disclosure_partition_ref":"internal_only"},` +
		`{"authored_text_id":"notes","text_role":"speaker_notes","body":"Line one\nLine two \\ path   sep 🙂","disclosure_partition_ref":"party:legal-team"},` +
		`{"authored_text_id":"text","text_role":"authored_text","body":"Contact {{subject:host-1}} today.","disclosure_partition_ref":"public"}]`
)

// Golden values. ASCII escapes keep the file free of invisible characters;
// each string holds the exact UTF-8 bytes.
const (
	goldenCompositionSHA256   = "a1107515c4ea3c4d4fd196623ac40b81c56597df2b97fd4d82ff0989345fef63"
	goldenDraftSourceSHA256   = "d6b45a866a6e9dc74d355a4218dc39c8629d78822d4b53d8ec3d8b72fe972b6e"
	goldenVersionSourceSHA256 = "c59fcbcf51d1f9e8605fe70822a41397bb7520f90422d6e8ebc61d533a03e1fa"
	goldenComposition         = "{\"authored_against_snapshot_id\":\"snapshot-7\",\"authored_texts\":[{\"authored_text_id\":\"title\",\"body\":\"Q3 \\\"incident\\\" review: R&D <ops> \u2014 caf\u00e9\",\"disclosure_partition_ref\":\"internal_only\",\"text_role\":\"title_override\"},{\"authored_text_id\":\"notes\",\"body\":\"Line one\\nLine two \\\\ path \u2028 sep \U0001f642\",\"disclosure_partition_ref\":\"party:legal-team\",\"text_role\":\"speaker_notes\"},{\"authored_text_id\":\"text\",\"body\":\"Contact {{subject:host-1}} today.\",\"disclosure_partition_ref\":\"public\",\"text_role\":\"authored_text\"}],\"composition_id\":\"10000000-0000-4000-8000-000000000001\",\"composition_sha256\":\"a1107515c4ea3c4d4fd196623ac40b81c56597df2b97fd4d82ff0989345fef63\",\"composition_version\":\"v3\",\"deck_ops\":[{\"on_unresolved\":\"drop\",\"op_id\":\"op-01\",\"op_kind\":\"exclude_section\",\"payload\":{\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":\"2026/Q3 \u00e9\",\"template_section_decl_id\":\"findings\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-02\",\"op_kind\":\"reorder_sections\",\"payload\":{\"section_anchors\":[{\"anchor_kind\":\"section_anchor\",\"expansion_key\":\"2026/Q3 \u00e9\",\"template_section_decl_id\":\"findings\"},{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}]}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-03\",\"op_kind\":\"override_slide_layout\",\"payload\":{\"layout_id\":\"two-column\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-04\",\"op_kind\":\"override_title\",\"payload\":{\"authored_text_ref\":\"title\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-05\",\"op_kind\":\"set_speaker_notes\",\"payload\":{\"authored_text_ref\":\"notes\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-06\",\"op_kind\":\"insert_authored_block\",\"payload\":{\"authored_text_ref\":\"text\",\"block_anchor\":{\"anchor_kind\":\"block_anchor\",\"block_kind\":\"paragraph\",\"record_anchor\":{\"anchor_kind\":\"record_anchor\",\"record_id\":\"record-1\"},\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}},\"position\":\"after\"}},{\"on_unresolved\":\"drop\",\"op_id\":\"op-07\",\"op_kind\":\"exclude_block\",\"payload\":{\"block_anchor\":{\"anchor_kind\":\"block_anchor\",\"block_kind\":\"paragraph\",\"record_anchor\":{\"anchor_kind\":\"record_anchor\",\"record_id\":\"record-1\"},\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-08\",\"op_kind\":\"override_click_profile\",\"payload\":{\"click_profile\":\"reveal_list_items\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-09\",\"op_kind\":\"insert_diagram_slide\",\"payload\":{\"diagram_anchor\":{\"anchor_kind\":\"diagram_anchor\",\"decl_id\":\"diagram\"},\"position\":\"before\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-10\",\"op_kind\":\"exclude_diagram\",\"payload\":{\"diagram_anchor\":{\"anchor_kind\":\"diagram_anchor\",\"decl_id\":\"template-diagram\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-11\",\"op_kind\":\"override_diagram_labels\",\"payload\":{\"diagram_anchor\":{\"anchor_kind\":\"diagram_anchor\",\"decl_id\":\"template-diagram\"},\"label_overrides\":[{\"label\":\"Primary host\",\"target\":{\"ref\":\"vx_opaque-mermaid\",\"target_kind\":\"vertex\"}}]}}],\"diagram_decls\":[{\"decl_id\":\"diagram\",\"diagram_kind\":\"flowchart\",\"diagram_source_kind\":\"graph\",\"label_overrides\":[{\"label\":\"Primary host\",\"target\":{\"ref\":\"vx_opaque-mermaid\",\"target_kind\":\"vertex\"}}],\"layout\":{\"coordinate_space\":{\"height\":360,\"origin\":\"top_left\",\"unit\":\"css_px\",\"width\":640},\"edge_routes\":[{\"route_kind\":\"polyline\",\"target_ref\":\"ex_link\",\"waypoints\":[{\"x\":200,\"y\":20},{\"x\":200,\"y\":330}]}],\"node_positions\":[{\"height\":40,\"target_ref\":\"vx_opaque-mermaid\",\"width\":120,\"x\":0,\"y\":0},{\"height\":60,\"target_ref\":\"vx_other\",\"width\":240,\"x\":400,\"y\":300}],\"schema_id\":\"composition_diagram_layout.v1\"},\"layout_mode\":\"manual\",\"replaces_decl_id\":null,\"selection_rule\":{\"depth\":null,\"edge_kind_filter\":[],\"edge_refs\":[\"ex_link\"],\"overflow_policy\":\"summarize\",\"rule_id\":\"explicit_refs\",\"schema_id\":\"diagram_selection_rule.v1\",\"seed_vertex_refs\":[],\"timeline_record_ids\":[],\"vertex_refs\":[\"vx_opaque-mermaid\",\"vx_other\"]},\"source_graph_view_id\":\"mermaid-view\"},{\"decl_id\":\"timeline\",\"diagram_kind\":\"sequence\",\"diagram_source_kind\":\"timeline\",\"label_overrides\":[],\"layout\":null,\"layout_mode\":\"auto\",\"replaces_decl_id\":null,\"selection_rule\":{\"depth\":null,\"edge_kind_filter\":[],\"edge_refs\":[],\"overflow_policy\":\"fail\",\"rule_id\":\"timeline_sequence\",\"schema_id\":\"diagram_selection_rule.v1\",\"seed_vertex_refs\":[],\"timeline_record_ids\":[\"record-1\",\"record-2\"],\"vertex_refs\":[]},\"source_graph_view_id\":null},{\"decl_id\":\"template-replaced\",\"diagram_kind\":\"flowchart\",\"diagram_source_kind\":\"graph\",\"label_overrides\":[],\"layout\":null,\"layout_mode\":\"auto\",\"replaces_decl_id\":\"template-replaced\",\"selection_rule\":{\"depth\":2,\"edge_kind_filter\":[\"connects\",\"owns\"],\"edge_refs\":[],\"overflow_policy\":\"fail\",\"rule_id\":\"neighborhood\",\"schema_id\":\"diagram_selection_rule.v1\",\"seed_vertex_refs\":[\"vx_opaque-mermaid\"],\"timeline_record_ids\":[],\"vertex_refs\":[]},\"source_graph_view_id\":\"mermaid-view\"}],\"incident_id\":\"20000000-0000-4000-8000-000000000002\",\"schema_id\":\"cartulary.report_composition.v1\",\"template_id\":\"cartulary.report.default\",\"template_version\":\"1\"}"
	goldenDraftSource         = "{\"authored_against_snapshot_id\":\"snapshot-7\",\"authored_texts\":[{\"authored_text_id\":\"title\",\"body\":\"Q3 \\\"incident\\\" review: R&D <ops> \u2014 caf\u00e9\",\"disclosure_partition_ref\":\"internal_only\",\"text_role\":\"title_override\"},{\"authored_text_id\":\"notes\",\"body\":\"Line one\\nLine two \\\\ path \u2028 sep \U0001f642\",\"disclosure_partition_ref\":\"party:legal-team\",\"text_role\":\"speaker_notes\"},{\"authored_text_id\":\"text\",\"body\":\"Contact {{subject:host-1}} today.\",\"disclosure_partition_ref\":\"public\",\"text_role\":\"authored_text\"}],\"composition_id\":\"10000000-0000-4000-8000-000000000001\",\"composition_sha256\":null,\"composition_version\":null,\"deck_ops\":[{\"on_unresolved\":\"drop\",\"op_id\":\"op-01\",\"op_kind\":\"exclude_section\",\"payload\":{\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":\"2026/Q3 \u00e9\",\"template_section_decl_id\":\"findings\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-02\",\"op_kind\":\"reorder_sections\",\"payload\":{\"section_anchors\":[{\"anchor_kind\":\"section_anchor\",\"expansion_key\":\"2026/Q3 \u00e9\",\"template_section_decl_id\":\"findings\"},{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}]}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-03\",\"op_kind\":\"override_slide_layout\",\"payload\":{\"layout_id\":\"two-column\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-04\",\"op_kind\":\"override_title\",\"payload\":{\"authored_text_ref\":\"title\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-05\",\"op_kind\":\"set_speaker_notes\",\"payload\":{\"authored_text_ref\":\"notes\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-06\",\"op_kind\":\"insert_authored_block\",\"payload\":{\"authored_text_ref\":\"text\",\"block_anchor\":{\"anchor_kind\":\"block_anchor\",\"block_kind\":\"paragraph\",\"record_anchor\":{\"anchor_kind\":\"record_anchor\",\"record_id\":\"record-1\"},\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}},\"position\":\"after\"}},{\"on_unresolved\":\"drop\",\"op_id\":\"op-07\",\"op_kind\":\"exclude_block\",\"payload\":{\"block_anchor\":{\"anchor_kind\":\"block_anchor\",\"block_kind\":\"paragraph\",\"record_anchor\":{\"anchor_kind\":\"record_anchor\",\"record_id\":\"record-1\"},\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-08\",\"op_kind\":\"override_click_profile\",\"payload\":{\"click_profile\":\"reveal_list_items\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-09\",\"op_kind\":\"insert_diagram_slide\",\"payload\":{\"diagram_anchor\":{\"anchor_kind\":\"diagram_anchor\",\"decl_id\":\"diagram\"},\"position\":\"before\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-10\",\"op_kind\":\"exclude_diagram\",\"payload\":{\"diagram_anchor\":{\"anchor_kind\":\"diagram_anchor\",\"decl_id\":\"template-diagram\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-11\",\"op_kind\":\"override_diagram_labels\",\"payload\":{\"diagram_anchor\":{\"anchor_kind\":\"diagram_anchor\",\"decl_id\":\"template-diagram\"},\"label_overrides\":[{\"label\":\"Primary host\",\"target\":{\"ref\":\"vx_opaque-mermaid\",\"target_kind\":\"vertex\"}}]}}],\"diagram_decls\":[{\"decl_id\":\"diagram\",\"diagram_kind\":\"flowchart\",\"diagram_source_kind\":\"graph\",\"label_overrides\":[{\"label\":\"Primary host\",\"target\":{\"ref\":\"vx_opaque-mermaid\",\"target_kind\":\"vertex\"}}],\"layout\":{\"coordinate_space\":{\"height\":360,\"origin\":\"top_left\",\"unit\":\"css_px\",\"width\":640},\"edge_routes\":[{\"route_kind\":\"polyline\",\"target_ref\":\"ex_link\",\"waypoints\":[{\"x\":200,\"y\":20},{\"x\":200,\"y\":330}]}],\"node_positions\":[{\"height\":40,\"target_ref\":\"vx_opaque-mermaid\",\"width\":120,\"x\":0,\"y\":0},{\"height\":60,\"target_ref\":\"vx_other\",\"width\":240,\"x\":400,\"y\":300}],\"schema_id\":\"composition_diagram_layout.v1\"},\"layout_mode\":\"manual\",\"replaces_decl_id\":null,\"selection_rule\":{\"depth\":null,\"edge_kind_filter\":[],\"edge_refs\":[\"ex_link\"],\"overflow_policy\":\"summarize\",\"rule_id\":\"explicit_refs\",\"schema_id\":\"diagram_selection_rule.v1\",\"seed_vertex_refs\":[],\"timeline_record_ids\":[],\"vertex_refs\":[\"vx_opaque-mermaid\",\"vx_other\"]},\"source_graph_view_id\":\"mermaid-view\"},{\"decl_id\":\"timeline\",\"diagram_kind\":\"sequence\",\"diagram_source_kind\":\"timeline\",\"label_overrides\":[],\"layout\":null,\"layout_mode\":\"auto\",\"replaces_decl_id\":null,\"selection_rule\":{\"depth\":null,\"edge_kind_filter\":[],\"edge_refs\":[],\"overflow_policy\":\"fail\",\"rule_id\":\"timeline_sequence\",\"schema_id\":\"diagram_selection_rule.v1\",\"seed_vertex_refs\":[],\"timeline_record_ids\":[\"record-1\",\"record-2\"],\"vertex_refs\":[]},\"source_graph_view_id\":null},{\"decl_id\":\"template-replaced\",\"diagram_kind\":\"flowchart\",\"diagram_source_kind\":\"graph\",\"label_overrides\":[],\"layout\":null,\"layout_mode\":\"auto\",\"replaces_decl_id\":\"template-replaced\",\"selection_rule\":{\"depth\":2,\"edge_kind_filter\":[\"connects\",\"owns\"],\"edge_refs\":[],\"overflow_policy\":\"fail\",\"rule_id\":\"neighborhood\",\"schema_id\":\"diagram_selection_rule.v1\",\"seed_vertex_refs\":[\"vx_opaque-mermaid\"],\"timeline_record_ids\":[],\"vertex_refs\":[]},\"source_graph_view_id\":\"mermaid-view\"}],\"draft_version\":4,\"incident_id\":\"20000000-0000-4000-8000-000000000002\",\"preview_source_sha256\":\"d6b45a866a6e9dc74d355a4218dc39c8629d78822d4b53d8ec3d8b72fe972b6e\",\"schema_id\":\"cartulary.report_composition_preview_source.v1\",\"source_kind\":\"draft\",\"template_id\":\"cartulary.report.default\",\"template_version\":\"1\"}"
	goldenVersionSource       = "{\"authored_against_snapshot_id\":\"snapshot-7\",\"authored_texts\":[{\"authored_text_id\":\"title\",\"body\":\"Q3 \\\"incident\\\" review: R&D <ops> \u2014 caf\u00e9\",\"disclosure_partition_ref\":\"internal_only\",\"text_role\":\"title_override\"},{\"authored_text_id\":\"notes\",\"body\":\"Line one\\nLine two \\\\ path \u2028 sep \U0001f642\",\"disclosure_partition_ref\":\"party:legal-team\",\"text_role\":\"speaker_notes\"},{\"authored_text_id\":\"text\",\"body\":\"Contact {{subject:host-1}} today.\",\"disclosure_partition_ref\":\"public\",\"text_role\":\"authored_text\"}],\"composition_id\":\"10000000-0000-4000-8000-000000000001\",\"composition_sha256\":\"a1107515c4ea3c4d4fd196623ac40b81c56597df2b97fd4d82ff0989345fef63\",\"composition_version\":\"v3\",\"deck_ops\":[{\"on_unresolved\":\"drop\",\"op_id\":\"op-01\",\"op_kind\":\"exclude_section\",\"payload\":{\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":\"2026/Q3 \u00e9\",\"template_section_decl_id\":\"findings\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-02\",\"op_kind\":\"reorder_sections\",\"payload\":{\"section_anchors\":[{\"anchor_kind\":\"section_anchor\",\"expansion_key\":\"2026/Q3 \u00e9\",\"template_section_decl_id\":\"findings\"},{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}]}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-03\",\"op_kind\":\"override_slide_layout\",\"payload\":{\"layout_id\":\"two-column\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-04\",\"op_kind\":\"override_title\",\"payload\":{\"authored_text_ref\":\"title\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-05\",\"op_kind\":\"set_speaker_notes\",\"payload\":{\"authored_text_ref\":\"notes\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-06\",\"op_kind\":\"insert_authored_block\",\"payload\":{\"authored_text_ref\":\"text\",\"block_anchor\":{\"anchor_kind\":\"block_anchor\",\"block_kind\":\"paragraph\",\"record_anchor\":{\"anchor_kind\":\"record_anchor\",\"record_id\":\"record-1\"},\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}},\"position\":\"after\"}},{\"on_unresolved\":\"drop\",\"op_id\":\"op-07\",\"op_kind\":\"exclude_block\",\"payload\":{\"block_anchor\":{\"anchor_kind\":\"block_anchor\",\"block_kind\":\"paragraph\",\"record_anchor\":{\"anchor_kind\":\"record_anchor\",\"record_id\":\"record-1\"},\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-08\",\"op_kind\":\"override_click_profile\",\"payload\":{\"click_profile\":\"reveal_list_items\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-09\",\"op_kind\":\"insert_diagram_slide\",\"payload\":{\"diagram_anchor\":{\"anchor_kind\":\"diagram_anchor\",\"decl_id\":\"diagram\"},\"position\":\"before\",\"section_anchor\":{\"anchor_kind\":\"section_anchor\",\"expansion_key\":null,\"template_section_decl_id\":\"summary\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-10\",\"op_kind\":\"exclude_diagram\",\"payload\":{\"diagram_anchor\":{\"anchor_kind\":\"diagram_anchor\",\"decl_id\":\"template-diagram\"}}},{\"on_unresolved\":\"fail\",\"op_id\":\"op-11\",\"op_kind\":\"override_diagram_labels\",\"payload\":{\"diagram_anchor\":{\"anchor_kind\":\"diagram_anchor\",\"decl_id\":\"template-diagram\"},\"label_overrides\":[{\"label\":\"Primary host\",\"target\":{\"ref\":\"vx_opaque-mermaid\",\"target_kind\":\"vertex\"}}]}}],\"diagram_decls\":[{\"decl_id\":\"diagram\",\"diagram_kind\":\"flowchart\",\"diagram_source_kind\":\"graph\",\"label_overrides\":[{\"label\":\"Primary host\",\"target\":{\"ref\":\"vx_opaque-mermaid\",\"target_kind\":\"vertex\"}}],\"layout\":{\"coordinate_space\":{\"height\":360,\"origin\":\"top_left\",\"unit\":\"css_px\",\"width\":640},\"edge_routes\":[{\"route_kind\":\"polyline\",\"target_ref\":\"ex_link\",\"waypoints\":[{\"x\":200,\"y\":20},{\"x\":200,\"y\":330}]}],\"node_positions\":[{\"height\":40,\"target_ref\":\"vx_opaque-mermaid\",\"width\":120,\"x\":0,\"y\":0},{\"height\":60,\"target_ref\":\"vx_other\",\"width\":240,\"x\":400,\"y\":300}],\"schema_id\":\"composition_diagram_layout.v1\"},\"layout_mode\":\"manual\",\"replaces_decl_id\":null,\"selection_rule\":{\"depth\":null,\"edge_kind_filter\":[],\"edge_refs\":[\"ex_link\"],\"overflow_policy\":\"summarize\",\"rule_id\":\"explicit_refs\",\"schema_id\":\"diagram_selection_rule.v1\",\"seed_vertex_refs\":[],\"timeline_record_ids\":[],\"vertex_refs\":[\"vx_opaque-mermaid\",\"vx_other\"]},\"source_graph_view_id\":\"mermaid-view\"},{\"decl_id\":\"timeline\",\"diagram_kind\":\"sequence\",\"diagram_source_kind\":\"timeline\",\"label_overrides\":[],\"layout\":null,\"layout_mode\":\"auto\",\"replaces_decl_id\":null,\"selection_rule\":{\"depth\":null,\"edge_kind_filter\":[],\"edge_refs\":[],\"overflow_policy\":\"fail\",\"rule_id\":\"timeline_sequence\",\"schema_id\":\"diagram_selection_rule.v1\",\"seed_vertex_refs\":[],\"timeline_record_ids\":[\"record-1\",\"record-2\"],\"vertex_refs\":[]},\"source_graph_view_id\":null},{\"decl_id\":\"template-replaced\",\"diagram_kind\":\"flowchart\",\"diagram_source_kind\":\"graph\",\"label_overrides\":[],\"layout\":null,\"layout_mode\":\"auto\",\"replaces_decl_id\":\"template-replaced\",\"selection_rule\":{\"depth\":2,\"edge_kind_filter\":[\"connects\",\"owns\"],\"edge_refs\":[],\"overflow_policy\":\"fail\",\"rule_id\":\"neighborhood\",\"schema_id\":\"diagram_selection_rule.v1\",\"seed_vertex_refs\":[\"vx_opaque-mermaid\"],\"timeline_record_ids\":[],\"vertex_refs\":[]},\"source_graph_view_id\":\"mermaid-view\"}],\"draft_version\":null,\"incident_id\":\"20000000-0000-4000-8000-000000000002\",\"preview_source_sha256\":\"c59fcbcf51d1f9e8605fe70822a41397bb7520f90422d6e8ebc61d533a03e1fa\",\"schema_id\":\"cartulary.report_composition_preview_source.v1\",\"source_kind\":\"version\",\"template_id\":\"cartulary.report.default\",\"template_version\":\"1\"}"
)
