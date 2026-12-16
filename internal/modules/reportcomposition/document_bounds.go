package reportcomposition

import (
	"strconv"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/limitcontract"
)

// Table 6-G1 bounds and the canonical draft bound (REQ-RC-034b). Two are
// Reporting's hard maxima, so authoring refuses what rendering would refuse.
// The waypoints of one edge route keep Table 10-G's layoutMaxWaypoints.
const (
	maxDeckOps        = 1000
	maxDiagramDecls   = limitcontract.DiagramsCountHardLimit
	maxAuthoredTexts  = 1000
	maxSectionAnchors = limitcontract.SectionsCountHardLimit
	// maxDeclItems bounds each of label_overrides, node_positions and
	// edge_routes of one declaration, and the label_overrides of one
	// override_diagram_labels operation.
	maxDeclItems = 1000
	// maxDraftBytes bounds a draft's canonical document: the canonical JSON
	// object of its three arrays.
	maxDraftBytes = 4 << 20
)

// documentBounds checks the arrays of a request document against Table 6-G1
// before the document reader judges any of their members (REQ-RC-034b). The
// prefix names the request member that carries the document. A value that is
// not an array has no count; the reader reports it.
func documentBounds(prefix string, deckOps, diagramDecls, authoredTexts any) *rejection {
	for _, member := range []struct {
		field string
		value any
		limit int
	}{
		{prefix + "deck_ops", deckOps, maxDeckOps},
		{prefix + "diagram_decls", diagramDecls, maxDiagramDecls},
		{prefix + "authored_texts", authoredTexts, maxAuthoredTexts},
	} {
		if r := boundedArray(member.field, member.value, member.limit); r != nil {
			return r
		}
	}
	ops, _ := deckOps.([]any)
	for index, op := range ops {
		object, _ := op.(map[string]any)
		payload, _ := object["payload"].(map[string]any)
		path := itemPath(prefix+"deck_ops", index)
		if r := boundedArray(path+".payload.section_anchors", payload["section_anchors"], maxSectionAnchors); r != nil {
			return r
		}
		if r := boundedArray(path+".payload.label_overrides", payload["label_overrides"], maxDeclItems); r != nil {
			return r
		}
	}
	decls, _ := diagramDecls.([]any)
	for index, decl := range decls {
		object, _ := decl.(map[string]any)
		path := itemPath(prefix+"diagram_decls", index)
		if r := boundedArray(path+".label_overrides", object["label_overrides"], maxDeclItems); r != nil {
			return r
		}
		layout, _ := object["layout"].(map[string]any)
		if r := boundedArray(path+".layout.node_positions", layout["node_positions"], maxDeclItems); r != nil {
			return r
		}
		if r := boundedArray(path+".layout.edge_routes", layout["edge_routes"], maxDeclItems); r != nil {
			return r
		}
		routes, _ := layout["edge_routes"].([]any)
		for route, item := range routes {
			object, _ := item.(map[string]any)
			if r := boundedArray(itemPath(path+".layout.edge_routes", route)+".waypoints", object["waypoints"], layoutMaxWaypoints); r != nil {
				return r
			}
		}
	}
	return nil
}

func boundedArray(field string, value any, limit int) *rejection {
	if items, ok := value.([]any); ok && len(items) > limit {
		return limitRejection(field, limit)
	}
	return nil
}

func itemPath(array string, index int) string {
	return array + "[" + strconv.Itoa(index) + "]"
}
