package reporting

import "sort"

// templateDiagramDeclarations returns the template's diagram declarations in
// diagram identity order. Template validation already refuses a repeated
// declaration identity; this reader keeps the refusal for any other caller.
func templateDiagramDeclarations(contract TemplateContract) ([]TemplateDiagramDeclaration, error) {
	seen := map[string]bool{}
	decls := []TemplateDiagramDeclaration{}
	for _, s := range contract.Sections {
		for _, d := range s.DiagramDecls {
			if seen[d.DeclID] {
				return nil, newRenderValidationError("export_model_invalid", "duplicate_stable_id")
			}
			seen[d.DeclID] = true
			decls = append(decls, d)
		}
	}
	sort.Slice(decls, func(i, j int) bool { return decls[i].DeclID < decls[j].DeclID })
	return decls, nil
}

func diagramReferenceBlock(d reportingDiagramModel) ReportingBlock {
	return ReportingBlock{SchemaID: ReportingBlockSchemaID, BlockKind: "diagram_ref", ContentClass: ContentClassDerivedAnalytic,
		Fields:   []ReportingField{{SchemaID: "cartulary.reporting_field.v1", FieldKey: "diagram_id", FieldOrdinal: 1, SourceValueState: "derived", RedactedValueState: "unchanged", Value: d.DiagramID, SourceRefs: append([]string{}, d.SourceRefs...), SupportRefs: append([]string{}, d.SupportRefs...), DisclosurePartitionRefs: append([]string{}, d.DisclosurePartitionRefs...)}},
		Children: []ReportingBlock{}, SourceRefs: append([]string{}, d.SourceRefs...), SupportRefs: append([]string{}, d.SupportRefs...), DisclosurePartitionRefs: append([]string{}, d.DisclosurePartitionRefs...)}
}

func diagramEdgeConnector(direction string) (string, bool) {
	switch direction {
	case "forward", "reverse":
		return "-->", true
	case "undirected":
		return "---", true
	case "bidirectional":
		return "<-->", true
	default:
		return "", false
	}
}

func reportingProjectionDirection(direction string) string {
	if direction == "directed" {
		return "forward"
	}
	return direction
}
