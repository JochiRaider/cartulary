package reportcomposition

import (
	"encoding/json"
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/diagramcontract"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
)

func validateDiagramDecls(raw json.RawMessage, ids map[string]struct{}) []compositionFinding {
	items, issues := decodeObjectArray(raw, "diagram_decls")
	if len(issues) > 0 {
		return attributeCompositionFindings(issues, 1, -1)
	}
	issues = append(issues, duplicateIDIssuesFromItems(items, "decl_id", "diagram_id", 1)...)
	for index, item := range items {
		issue := compositionIssueAt(1, index)
		if !objectHasOnly(item, "decl_id", "replaces_decl_id", "diagram_kind", "diagram_source_kind", "source_graph_view_id", "selection_rule", "label_overrides", "layout_mode", "layout") {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"field": "diagram_decls"}))
			continue
		}
		id, _ := item["decl_id"].(string)
		if !validCompositionIdentifier(id) {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"diagram_id": id}))
			continue
		}
		ids[id] = struct{}{}
		if !objectHasRequired(item, "diagram_kind", "diagram_source_kind", "selection_rule") {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"diagram_id": id}))
		}
		if _, present := item["source_graph_view_id"]; !present {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"diagram_id": id, "field": "source_graph_view_id"}))
		}
		if replacement, present := item["replaces_decl_id"]; present && replacement != nil && replacement != id {
			issues = append(issues, issue(CodeReplacementTargetMissing, map[string]any{"diagram_id": id}))
		}
		sourceKind, _ := item["diagram_source_kind"].(string)
		sourceGraph, graphIsString := item["source_graph_view_id"].(string)
		if sourceKind == "graph" {
			if !graphIsString || !validCompositionIdentifier(sourceGraph) {
				issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"diagram_id": id, "field": "source_graph_view_id"}))
			}
		} else if sourceKind == "timeline" {
			if value, ok := item["source_graph_view_id"]; ok && value != nil {
				issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"diagram_id": id, "field": "source_graph_view_id"}))
			}
		} else {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"diagram_id": id, "field": "diagram_source_kind"}))
		}
		if hasRawGeneratedSource(item) {
			issues = append(issues, issue(CodeRawGeneratedSourceInvalid, map[string]any{"diagram_id": id}))
		}
		if selectionRule, ok := item["selection_rule"].(map[string]any); !ok || hasRawGeneratedSource(selectionRule) {
			issues = append(issues, issue(CodeRawGeneratedSourceInvalid, map[string]any{"diagram_id": id, "field": "selection_rule"}))
		}
		var selection diagramcontract.SelectionRule
		selectionBytes, selectionErr := canonicalJSON(item["selection_rule"])
		if selectionErr != nil || json.Unmarshal(selectionBytes, &selection) != nil || !selection.CompatibleSource(sourceKind) {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"diagram_id": id, "field": "selection_rule"}))
		}
		if item["diagram_kind"] != "flowchart" && item["diagram_kind"] != "sequence" {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"diagram_id": id, "field": "diagram_kind"}))
		}
		if labelOverrides, ok := item["label_overrides"]; ok {
			issues = append(issues, attributeCompositionFindings(validateLabelOverrides(labelOverrides, id), 1, index)...)
		}
		layoutMode := "auto"
		if value, present := item["layout_mode"]; present {
			var ok bool
			layoutMode, ok = value.(string)
			if !ok {
				layoutMode = ""
			}
		}
		switch layoutMode {
		case "auto":
			if layout, ok := item["layout"]; ok && layout != nil {
				issues = append(issues, issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": id, "layout_mode": layoutMode}))
			}
		case "manual":
			if item["diagram_kind"] != "flowchart" {
				issues = append(issues, issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": id, "layout_mode": layoutMode}))
			}
			layout, ok := item["layout"].(map[string]any)
			if !ok {
				issues = append(issues, issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": id, "layout_mode": layoutMode}))
				continue
			}
			issues = append(issues, attributeCompositionFindings(validateDiagramLayout(id, layout), 1, index)...)
		default:
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"diagram_id": id, "field": "layout_mode"}))
		}
	}
	return issues
}

func validateDiagramLayout(diagramID string, layout map[string]any) []compositionFinding {
	issues := []compositionFinding{}
	if !objectHasOnly(layout, "schema_id", "coordinate_space", "node_positions", "edge_routes") || layout["schema_id"] != "composition_diagram_layout.v1" {
		return []compositionFinding{issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": diagramID})}
	}
	space, ok := layout["coordinate_space"].(map[string]any)
	if !ok || !objectHasOnly(space, "unit", "origin", "width", "height") || space["unit"] != "css_px" || space["origin"] != "top_left" {
		issues = append(issues, issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": diagramID, "field": "coordinate_space"}))
	}
	width, widthOK := int64Value(space["width"])
	height, heightOK := int64Value(space["height"])
	if !widthOK || !heightOK || width < 1 || height < 1 || width > 10000 || height > 10000 {
		issues = append(issues, issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": diagramID, "field": "coordinate_space"}))
	}
	issues = append(issues, validateNodePositions(diagramID, layout["node_positions"], width, height)...)
	issues = append(issues, validateEdgeRoutes(diagramID, layout["edge_routes"], width, height)...)
	return issues
}

func validateNodePositions(diagramID string, raw any, maxWidth int64, maxHeight int64) []compositionFinding {
	items, ok := raw.([]any)
	if !ok {
		return []compositionFinding{compositionIssueAt(3, -1)(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": diagramID, "field": "node_positions"})}
	}
	issues := []compositionFinding{}
	seen := map[string]struct{}{}
	var previous string
	for index, rawItem := range items {
		issue := compositionIssueAt(3, index)
		item, ok := rawItem.(map[string]any)
		if !ok || !objectHasOnly(item, "target_ref", "x", "y", "width", "height") {
			issues = append(issues, issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": diagramID, "field": "node_positions"}))
			continue
		}
		target, _ := item["target_ref"].(string)
		if target == "" {
			issues = append(issues, issue(CodeDiagramLayoutUnknownTarget, map[string]any{"diagram_id": diagramID, "target_ref": target}))
		}
		if previous != "" && target < previous {
			issues = append(issues, issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": diagramID, "target_ref": target}))
		}
		previous = target
		if _, ok := seen[target]; ok {
			issues = append(issues, issue(CodeDiagramLayoutDuplicateTarget, map[string]any{"diagram_id": diagramID, "target_ref": target}))
		}
		seen[target] = struct{}{}
		x, xOK := int64Value(item["x"])
		y, yOK := int64Value(item["y"])
		w, wOK := int64Value(item["width"])
		h, hOK := int64Value(item["height"])
		if !xOK || !yOK || !wOK || !hOK || x < 0 || y < 0 || w < 1 || h < 1 || x+w > maxWidth || y+h > maxHeight {
			issues = append(issues, issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": diagramID, "target_ref": target}))
		}
	}
	return issues
}

func validateEdgeRoutes(diagramID string, raw any, maxWidth int64, maxHeight int64) []compositionFinding {
	items, ok := raw.([]any)
	if !ok {
		return []compositionFinding{compositionIssueAt(4, -1)(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": diagramID, "field": "edge_routes"})}
	}
	issues := []compositionFinding{}
	seen := map[string]struct{}{}
	var previous string
	for index, rawItem := range items {
		issue := compositionIssueAt(4, index)
		item, ok := rawItem.(map[string]any)
		if !ok || !objectHasOnly(item, "target_ref", "route_kind", "waypoints") || item["route_kind"] != "polyline" {
			issues = append(issues, issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": diagramID, "field": "edge_routes"}))
			continue
		}
		target, _ := item["target_ref"].(string)
		if target == "" {
			issues = append(issues, issue(CodeDiagramLayoutUnknownTarget, map[string]any{"diagram_id": diagramID, "target_ref": target}))
		}
		if previous != "" && target < previous {
			issues = append(issues, issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": diagramID, "target_ref": target}))
		}
		previous = target
		if _, ok := seen[target]; ok {
			issues = append(issues, issue(CodeDiagramLayoutDuplicateTarget, map[string]any{"diagram_id": diagramID, "target_ref": target}))
		}
		seen[target] = struct{}{}
		waypoints, ok := item["waypoints"].([]any)
		if !ok || len(waypoints) > 32 {
			issues = append(issues, issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": diagramID, "target_ref": target}))
			continue
		}
		for _, waypoint := range waypoints {
			point, ok := waypoint.(map[string]any)
			x, xOK := int64Value(point["x"])
			y, yOK := int64Value(point["y"])
			if !ok || !objectHasOnly(point, "x", "y") || !xOK || !yOK || x < 0 || y < 0 || x > maxWidth || y > maxHeight {
				issues = append(issues, issue(CodeDiagramLayoutInvalid, map[string]any{"diagram_id": diagramID, "target_ref": target}))
			}
		}
	}
	return issues
}

// validOverrideLabel is REQ-RC-063: no LF, and a label Reporting's
// normalization admits within its hard limit.
func validOverrideLabel(label string) bool {
	if strings.Contains(label, "\n") {
		return false
	}
	_, err := textcontract.NormalizeDiagramLabel(label, textcontract.DiagramLabelHardLimit)
	return err == nil
}

func validateLabelOverrides(raw any, ownerID string) []compositionFinding {
	items, ok := raw.([]any)
	if !ok {
		return []compositionFinding{issue(CodeSchemaInvalid, map[string]any{"diagram_id": ownerID, "field": "label_overrides"})}
	}
	issues := []compositionFinding{}
	seen := map[string]struct{}{}
	for _, rawItem := range items {
		item, ok := rawItem.(map[string]any)
		if !ok || !objectHasOnly(item, "target", "label") || !objectHasRequired(item, "target", "label") {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"diagram_id": ownerID, "field": "label_overrides"}))
			continue
		}
		target, ok := item["target"].(map[string]any)
		label, labelOK := item["label"].(string)
		if !ok || !objectHasOnly(target, "target_kind", "ref") || !objectHasRequired(target, "target_kind", "ref") || !labelOK || !validOverrideLabel(label) {
			issues = append(issues, issue(CodeDiagramLabelOverrideInvalid, map[string]any{"diagram_id": ownerID}))
			continue
		}
		if target["target_kind"] != "vertex" && target["target_kind"] != "edge" {
			issues = append(issues, issue(CodeDiagramLabelOverrideInvalid, map[string]any{"diagram_id": ownerID}))
		}
		ref, _ := target["ref"].(string)
		if ref == "" {
			issues = append(issues, issue(CodeDiagramSelectionMissingRef, map[string]any{"diagram_id": ownerID, "target_ref": ref}))
		}
		canonical, _ := canonicalJSON(target)
		if _, ok := seen[string(canonical)]; ok {
			issues = append(issues, issue(CodeDiagramLabelOverrideInvalid, map[string]any{"diagram_id": ownerID, "target_ref": ref}))
		}
		seen[string(canonical)] = struct{}{}
	}
	return issues
}

func hasRawGeneratedSource(value any) bool {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			switch key {
			case "raw_mermaid", "mermaid", "mermaid_source", "generated_source", "raw_generated_source", "raw_graph_query", "renderer_syntax", "mmd", "raw_markdown", "raw_html", "nodes", "edges", "vertices":
				return true
			}
			if hasRawGeneratedSource(child) {
				return true
			}
		}
	case []any:
		for _, child := range typed {
			if hasRawGeneratedSource(child) {
				return true
			}
		}

	}
	return false
}
