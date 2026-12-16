package reporting

import (
	"errors"
	"fmt"
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
)

// Source identifiers are assigned only from retained selection order. Opaque
// source refs never become Mermaid syntax or persist as a renderer ID mapping.
func serializeMermaidSource(diagram reportingDiagramModel) ([]byte, error) {
	issues := renderIssueCollector{stage: "mermaid_source"}
	invalid := func() {
		issues.add(newRenderValidationError("mermaid_invalid", "invalid_mermaid_construct"))
	}
	prefix, header, vertexLimit := "n", "flowchart TD", 80
	switch diagram.DiagramKind {
	case "flowchart":
	case "sequence":
		prefix, header, vertexLimit = "p", "sequenceDiagram", 24
	default:
		invalid()
	}
	if len(diagram.Nodes) == 0 {
		issues.add(newRenderValidationError("mermaid_invalid", "no_diagrams_selected"))
	}
	if len(diagram.Nodes) > vertexLimit || len(diagram.Edges) > 160 {
		issues.add(newRenderValidationError("mermaid_invalid", "diagram_hard_limit_exceeded"))
	}
	var out strings.Builder
	out.WriteString(header + "\n")
	ids := make(map[string]string, len(diagram.Nodes))
	for index, node := range diagram.Nodes {
		if node.NodeID == "" || ids[node.NodeID] != "" {
			invalid()
		}
		id := fmt.Sprintf("%s%04d", prefix, index+1)
		ids[node.NodeID] = id
		label, err := normalizeDiagramLabel(node.Label, false)
		if err != nil {
			issues.add(err)
			continue
		}
		if diagram.DiagramKind == "sequence" {
			fmt.Fprintf(&out, "  participant %s as %s\n", id, escapeMermaidLabel(label))
		} else {
			fmt.Fprintf(&out, "  %s[\"%s\"]\n", id, escapeMermaidLabel(label))
		}
	}
	edges := make(map[string]bool, len(diagram.Edges))
	for _, edge := range diagram.Edges {
		from, to := ids[edge.From], ids[edge.To]
		if from == "" || to == "" || edge.EdgeID == "" || edges[edge.EdgeID] {
			invalid()
		}
		edges[edge.EdgeID] = true
		label, err := normalizeDiagramLabel(edge.Label, false)
		if err != nil {
			issues.add(err)
			continue
		}
		connector, valid := diagramEdgeConnector(edge.Direction)
		if !valid || diagram.DiagramKind == "sequence" && (edge.Direction == "undirected" || edge.Direction == "bidirectional") {
			issues.add(newRenderValidationError("mermaid_invalid", "diagram_direction_unsupported"))
			continue
		}
		if edge.Direction == "reverse" {
			from, to = to, from
		}
		if diagram.DiagramKind == "sequence" {
			fmt.Fprintf(&out, "  %s->>%s: %s\n", from, to, escapeMermaidLabel(label))
		} else if label == "" {
			fmt.Fprintf(&out, "  %s %s %s\n", from, connector, to)
		} else {
			fmt.Fprintf(&out, "  %s %s|\"%s\"| %s\n", from, connector, escapeMermaidLabel(label), to)
		}
	}
	if err := issues.finish(); err != nil {
		return nil, err
	}
	return []byte(out.String()), nil
}

// normalizeDiagramLabel applies the shared label rule with the default limit,
// or with the hard limit and truncate_label_v1 when the template truncates.
func normalizeDiagramLabel(raw string, truncate bool) (string, error) {
	limit := textcontract.DiagramLabelDefaultLimit
	if truncate {
		limit = textcontract.DiagramLabelHardLimit
	}
	label, err := textcontract.NormalizeDiagramLabel(raw, limit)
	switch {
	case errors.Is(err, textcontract.ErrLabelLength):
		return "", newRenderValidationError("mermaid_invalid", "label_length_exceeded")
	case err != nil:
		return "", newRenderValidationError("mermaid_invalid", "invalid_mermaid_construct")
	}
	if runes := []rune(label); len(runes) > textcontract.DiagramLabelDefaultLimit {
		label = string(runes[:textcontract.DiagramLabelDefaultLimit-1]) + "…"
	}
	return label, nil
}
