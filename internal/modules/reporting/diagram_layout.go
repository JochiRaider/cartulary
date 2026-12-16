package reporting

import (
	"fmt"
	"html"
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
)

// resolveDiagramLayout places a manual layout on the selected diagram.
// Composition's reader admitted the layout itself: its shape, bounds, target
// order and distinct targets (Tables 10-D to 10-G). What is left needs the
// selection: each target names an included vertex or edge, and every node
// has a position.
func resolveDiagramLayout(d reportingDiagramModel) (map[string]reportcomposition.NodePosition, map[string][]reportcomposition.Point, error) {
	invalid := func(reason string) (map[string]reportcomposition.NodePosition, map[string][]reportcomposition.Point, error) {
		return nil, nil, compositionFailure(reason)
	}
	l := d.CompositionLayout
	if l == nil || len(d.Nodes) == 0 || len(d.Nodes) != len(d.IncludedVertexRefs) || len(d.Edges) != len(d.IncludedEdgeRefs) {
		return invalid("diagram_layout_invalid")
	}
	vertices, edges := map[string]string{}, map[string]string{}
	for i, ref := range d.IncludedVertexRefs {
		if ref == "" || vertices[ref] != "" || d.Nodes[i].NodeID == "" {
			return invalid("diagram_layout_invalid")
		}
		vertices[ref] = d.Nodes[i].NodeID
	}
	for i, ref := range d.IncludedEdgeRefs {
		if ref == "" || edges[ref] != "" || d.Edges[i].EdgeID == "" {
			return invalid("diagram_layout_invalid")
		}
		edges[ref] = d.Edges[i].EdgeID
	}
	positions, routes := map[string]reportcomposition.NodePosition{}, map[string][]reportcomposition.Point{}
	for _, p := range l.NodePositions {
		id := vertices[p.TargetRef]
		if id == "" {
			return invalid("diagram_layout_unknown_target")
		}
		positions[id] = p
	}
	if len(positions) != len(d.Nodes) {
		return invalid("diagram_layout_missing_node_position")
	}
	for _, r := range l.EdgeRoutes {
		id := edges[r.TargetRef]
		if id == "" {
			return invalid("diagram_layout_unknown_target")
		}
		routes[id] = append([]reportcomposition.Point{}, r.Waypoints...)
	}
	return positions, routes, nil
}

func diagramNodeCenter(p reportcomposition.NodePosition) reportcomposition.Point {
	return reportcomposition.Point{X: p.X + p.Width/2, Y: p.Y + p.Height/2}
}
func diagramEdgeEndpoint(p reportcomposition.NodePosition, toward reportcomposition.Point) (reportcomposition.Point, error) {
	c := diagramNodeCenter(p)
	dx, dy := toward.X-c.X, toward.Y-c.Y
	if dx == 0 && dy == 0 {
		return reportcomposition.Point{}, compositionFailure("diagram_layout_invalid")
	}
	abs := func(v int) int {
		if v < 0 {
			return -v
		}
		return v
	}
	if abs(dx) >= abs(dy) {
		c.X = p.X
		if dx > 0 {
			c.X += p.Width
		}
	} else {
		c.Y = p.Y
		if dy > 0 {
			c.Y += p.Height
		}
	}
	return c, nil
}

func serializeManualDiagramSVG(d reportingDiagramModel) ([]byte, error) {
	positions, routes, err := resolveDiagramLayout(d)
	if err != nil {
		return nil, err
	}
	var out strings.Builder
	s := d.CompositionLayout.CoordinateSpace
	fmt.Fprintf(&out, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %d %d\">\n", s.Width, s.Height)
	seen := map[string]bool{}
	for _, e := range d.Edges {
		from, okFrom := positions[e.From]
		to, okTo := positions[e.To]
		if !okFrom || !okTo || seen[e.EdgeID] {
			return nil, compositionFailure("diagram_layout_invalid")
		}
		seen[e.EdgeID] = true
		points := append([]reportcomposition.Point{diagramNodeCenter(from)}, routes[e.EdgeID]...)
		points = append(points, diagramNodeCenter(to))
		start, err := diagramEdgeEndpoint(from, points[1])
		if err != nil {
			return nil, err
		}
		end, err := diagramEdgeEndpoint(to, points[len(points)-2])
		if err != nil {
			return nil, err
		}
		points[0], points[len(points)-1] = start, end
		out.WriteString("  <path d=\"")
		for i, p := range points {
			command := " L"
			if i == 0 {
				command = "M"
			}
			fmt.Fprintf(&out, "%s%d %d", command, p.X, p.Y)
		}
		out.WriteString("\" fill=\"none\" stroke=\"#334155\" stroke-width=\"2\"/>\n")
		if _, ok := diagramEdgeConnector(e.Direction); !ok || d.DiagramKind == "sequence" && (e.Direction == "undirected" || e.Direction == "bidirectional") {
			return nil, newRenderValidationError("mermaid_invalid", "diagram_direction_unsupported")
		}
		if e.Direction == "forward" || e.Direction == "bidirectional" {
			writeDiagramArrow(&out, points[len(points)-1], points[len(points)-2])
		}
		if e.Direction == "reverse" || e.Direction == "bidirectional" {
			writeDiagramArrow(&out, points[0], points[1])
		}
		label, err := normalizeDiagramLabel(e.Label, false)
		if err != nil {
			return nil, err
		}
		if label != "" {
			start, end := points[0], points[len(points)-1]
			fmt.Fprintf(&out, "  <text x=\"%d\" y=\"%d\" font-family=\"sans-serif\" font-size=\"12\" fill=\"#0f172a\">%s</text>\n", (start.X+end.X)/2, (start.Y+end.Y)/2, html.EscapeString(label))
		}
	}
	seen = map[string]bool{}
	for _, n := range d.Nodes {
		if seen[n.NodeID] {
			return nil, compositionFailure("diagram_layout_invalid")
		}
		seen[n.NodeID] = true
		p := positions[n.NodeID]
		label, err := normalizeDiagramLabel(n.Label, false)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&out, "  <rect x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\" fill=\"#ffffff\" stroke=\"#334155\" stroke-width=\"1\"/>\n", p.X, p.Y, p.Width, p.Height)
		c := diagramNodeCenter(p)
		fmt.Fprintf(&out, "  <text x=\"%d\" y=\"%d\" font-family=\"sans-serif\" font-size=\"14\" text-anchor=\"middle\" fill=\"#0f172a\">%s</text>\n", c.X, c.Y, html.EscapeString(label))
	}
	out.WriteString("</svg>\n")
	data := []byte(out.String())
	if err := validateRenderedSVG(data); err != nil {
		return nil, err
	}
	return data, nil
}
