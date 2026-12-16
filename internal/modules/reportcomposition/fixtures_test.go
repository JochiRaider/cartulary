package reportcomposition

import (
	"encoding/json"
	"strings"
)

// validateDraft is the local summary of a stored draft of these arrays alone,
// naming no composition.
func validateDraft(deckOps json.RawMessage, diagramDecls json.RawMessage, authoredTexts json.RawMessage) validationSummary {
	_, findings := decodeDocument(storedDraftArrays(storedDraft(string(deckOps), string(diagramDecls), string(authoredTexts))))
	return findingsSummary(nil, findings)
}

// storedDraft is a stored draft of these array texts, in canonical member
// order: the form admitDraft stores when each array is canonical.
func storedDraft(deckOps, diagramDecls, authoredTexts string) json.RawMessage {
	return json.RawMessage(`{"authored_texts":` + authoredTexts + `,"deck_ops":` + deckOps + `,"diagram_decls":` + diagramDecls + `}`)
}

// One valid declaration of each source kind, with every Table 10-A member
// present. Tests derive their cases from these instead of keeping copies.
const (
	testExplicitRefsRule = `{"schema_id":"diagram_selection_rule.v1","rule_id":"explicit_refs","vertex_refs":["vx_opaque-mermaid"],"edge_refs":[],"seed_vertex_refs":[],"depth":null,"edge_kind_filter":[],"timeline_record_ids":[],"overflow_policy":"fail"}`
	testTimelineRule     = `{"schema_id":"diagram_selection_rule.v1","rule_id":"timeline_sequence","vertex_refs":[],"edge_refs":[],"seed_vertex_refs":[],"depth":null,"edge_kind_filter":[],"timeline_record_ids":["record-1","record-2"],"overflow_policy":"fail"}`
	testGraphDecl        = `{"decl_id":"diagram","replaces_decl_id":null,"diagram_kind":"flowchart","diagram_source_kind":"graph","source_graph_view_id":"mermaid-view","selection_rule":` + testExplicitRefsRule + `,"label_overrides":[],"layout_mode":"auto","layout":null}`
	testTimelineDecl     = `{"decl_id":"timeline","replaces_decl_id":null,"diagram_kind":"sequence","diagram_source_kind":"timeline","source_graph_view_id":null,"selection_rule":` + testTimelineRule + `,"label_overrides":[],"layout_mode":"auto","layout":null}`
	testManualLayout     = `{"schema_id":"composition_diagram_layout.v1","coordinate_space":{"unit":"css_px","origin":"top_left","width":100,"height":100},"node_positions":[{"target_ref":"a","x":0,"y":0,"width":10,"height":10},{"target_ref":"b","x":50,"y":50,"width":50,"height":50}],"edge_routes":[{"target_ref":"e","route_kind":"polyline","waypoints":[{"x":100,"y":100}]},{"target_ref":"f","route_kind":"polyline","waypoints":[]}]}`
)

// testManualDecl is testGraphDecl with a manual layout.
func testManualDecl(layout string) string {
	return strings.Replace(testGraphDecl, `"layout_mode":"auto","layout":null`, `"layout_mode":"manual","layout":`+layout, 1)
}
