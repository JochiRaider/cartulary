package reporting

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/graphprojection"
	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/graphsourcecontract"
)

func TestGraphResultSelectionRulesPreserveExactProjectionOrder_Unit(t *testing.T) {
	result := reportingGraphSelectionFixture()
	depth := 2
	cases := []struct {
		name         string
		rule         diagramSelectionRule
		wantVertices string
		wantEdges    string
	}{
		{
			name:         "explicit",
			rule:         diagramSelectionRule{RuleID: "explicit_refs", VertexRefs: []string{"v2", "v1"}, EdgeRefs: []string{"e12"}, OverflowPolicy: "fail"},
			wantVertices: "v1,v2", wantEdges: "e12",
		},
		{
			name:         "neighborhood",
			rule:         diagramSelectionRule{RuleID: "neighborhood", SeedVertexRefs: []string{"v2"}, Depth: &depth, OverflowPolicy: "fail"},
			wantVertices: "v1,v2,v3,v4", wantEdges: "e12,e23,e34",
		},
		{
			name:         "all",
			rule:         diagramSelectionRule{RuleID: "all_with_bounds", OverflowPolicy: "fail"},
			wantVertices: "v1,v2,v3,v4", wantEdges: "e12,e23,e34",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vertices, edges, overflow, err := selectGraphDiagramObjects(result, tc.rule, 80)
			if err != nil || overflow != nil {
				t.Fatalf("select graph result: overflow=%#v err=%v", overflow, err)
			}
			if got := joinVertexIDs(vertices); got != tc.wantVertices {
				t.Fatalf("vertices = %q want %q", got, tc.wantVertices)
			}
			if got := joinEdgeIDs(edges); got != tc.wantEdges {
				t.Fatalf("edges = %q want %q", got, tc.wantEdges)
			}
		})
	}

	_, _, _, err := selectGraphDiagramObjects(result, diagramSelectionRule{RuleID: "explicit_refs", VertexRefs: []string{"v1", "v1"}, OverflowPolicy: "fail"}, 80)
	var renderErr *renderValidationError
	if !errors.As(err, &renderErr) || renderErr.ReasonCode != "diagram_selection_duplicate_ref" {
		t.Fatalf("duplicate selection error = %#v", err)
	}
	_, _, _, err = selectGraphDiagramObjects(result, diagramSelectionRule{RuleID: "explicit_refs", VertexRefs: []string{"missing"}, OverflowPolicy: "fail"}, 80)
	if !errors.As(err, &renderErr) || renderErr.ReasonCode != "diagram_selection_missing_ref" {
		t.Fatalf("missing selection error = %#v", err)
	}
}

func TestGraphResultSelectionBoundsAndActualTopologyRendering_Unit(t *testing.T) {
	t.Run("profile redaction before canonical graph labels", testGraphProfileRedaction)
	t.Run("unknown direction and neutral port redaction", testUnknownGraphDirection)
	bounded := graphprojection.CompletedResultV2{}
	for index := 1; index <= 81; index++ {
		bounded.Vertices = append(bounded.Vertices, graphprojection.ResultVertexV2{VertexID: fmt.Sprintf("v%03d", index), SortKey: fmt.Sprintf("%03d", index)})
	}
	_, _, _, err := selectGraphDiagramObjects(bounded, diagramSelectionRule{RuleID: "all_with_bounds", OverflowPolicy: "fail"}, 80)
	var renderErr *renderValidationError
	if !errors.As(err, &renderErr) || renderErr.ReasonCode != "diagram_hard_limit_exceeded" {
		t.Fatalf("hard-limit error = %#v", err)
	}
	vertices, edges, overflow, err := selectGraphDiagramObjects(bounded, diagramSelectionRule{RuleID: "all_with_bounds", OverflowPolicy: "summarize"}, 80)
	if err != nil || len(vertices) != 80 || len(edges) != 0 || overflow == nil || overflow.OmittedVertexCount != 1 || overflow.FirstOmittedRef == nil || *overflow.FirstOmittedRef != "v081" {
		t.Fatalf("bounded summary = vertices=%d edges=%d overflow=%#v err=%v", len(vertices), len(edges), overflow, err)
	}

	ref := testSourceProjectionRef("gv-render", "gpres_"+strings.Repeat("d", 64))
	result := reportingGraphSelectionFixture()
	result.Binding = ref.binding()
	resolved := resolvedGraphResult{Ref: ref, Result: result, LabelCandidates: graphLabelCandidatesForResult(result)}
	diagram, err := fixtureGraphDiagramFromResult(reportcomposition.DiagramDecl{
		DeclID: "diagram-graph", DiagramSourceKind: "graph", DiagramKind: "flowchart",
		SelectionRule: diagramSelectionRule{SchemaID: "diagram_selection_rule.v1", RuleID: "explicit_refs", VertexRefs: []string{"v1", "v2"}, EdgeRefs: []string{"e12"}, OverflowPolicy: "fail"},
	}, ref, resolved, ReleaseScopeInternalReview)
	if err != nil {
		t.Fatalf("derive exact graph diagram: %v", err)
	}
	source, err := serializeMermaidSource(diagram)
	if err != nil {
		t.Fatalf("serialize exact graph topology: %v", err)
	}
	if len(diagram.Nodes) != 2 || len(diagram.Edges) != 1 || diagram.Nodes[0].Label != "192.0.2.1" ||
		diagram.Edges[0].Label != "protocol=6 to_port=443" || !strings.Contains(string(source), `n0001 -->|"protocol=6 to_port=443"| n0002`) || strings.Contains(string(source), "gv-render") {
		t.Fatalf("rendered graph topology is not exact or disclosed identity: diagram=%#v source=%s", diagram, source)
	}
	redacted := resolved
	redacted.LabelCandidates = graphLabelCandidatesForResult(result)
	redacted.LabelCandidates.VertexLabelCandidates[0].Endpoint.State = graphsourcecontract.ComponentStateRemoved
	redacted.LabelCandidates.VertexLabelCandidates[0].Endpoint.StringValue = ""
	redacted.LabelCandidates.EdgeLabelCandidates[0].Protocol.State = graphsourcecontract.ComponentStateMissing
	redacted.LabelCandidates.EdgeLabelCandidates[0].Protocol.IntegerValue = 0
	redacted.LabelCandidates.EdgeLabelCandidates[0].ToPort.State = graphsourcecontract.ComponentStateRemoved
	redacted.LabelCandidates.EdgeLabelCandidates[0].ToPort.IntegerValue = 0
	redactedDiagram, err := fixtureGraphDiagramFromResult(reportcomposition.DiagramDecl{
		DeclID: "diagram-redacted", DiagramSourceKind: "graph", DiagramKind: "flowchart",
		SelectionRule: diagramSelectionRule{SchemaID: "diagram_selection_rule.v1", RuleID: "explicit_refs", VertexRefs: []string{"v1", "v2"}, EdgeRefs: []string{"e12"}, OverflowPolicy: "fail"},
	}, ref, redacted, ReleaseScopeInternalReview)
	if err != nil || redactedDiagram.Nodes[0].Label != "Vertex 0001" || redactedDiagram.Edges[0].Label != "Edge 0001" {
		t.Fatalf("removed graph labels did not use ordinals: diagram=%#v err=%v", redactedDiagram, err)
	}
	temporal := resolved
	temporal.LabelCandidates = graphLabelCandidatesForResult(result)
	temporalEdge := &temporal.LabelCandidates.EdgeLabelCandidates[0]
	temporalEdge.Kind = "time_bucket_v1"
	start := testGraphLabelComponent("bucket_start_utc", "/graph/edges/0001/bucket_start_utc", graphsourcecontract.ValueKindString, "2026-08-16T12:00:00Z", 0)
	end := testGraphLabelComponent("bucket_end_utc", "/graph/edges/0001/bucket_end_utc", graphsourcecontract.ValueKindString, "2026-08-16T12:05:00Z", 0)
	temporalEdge.BucketStartUTC = &start
	temporalEdge.BucketEndUTC = &end
	temporalDiagram, err := fixtureGraphDiagramFromResult(reportcomposition.DiagramDecl{
		DeclID: "diagram-temporal", DiagramSourceKind: "graph", DiagramKind: "flowchart",
		SelectionRule: diagramSelectionRule{SchemaID: "diagram_selection_rule.v1", RuleID: "explicit_refs", VertexRefs: []string{"v1", "v2"}, EdgeRefs: []string{"e12"}, OverflowPolicy: "fail"},
	}, ref, temporal, ReleaseScopeInternalReview)
	if err != nil || temporalDiagram.Edges[0].Label != "[2026-08-16T12:00:00Z,2026-08-16T12:05:00Z) protocol=6 to_port=443" {
		t.Fatalf("temporal graph label = %#v err=%v", temporalDiagram.Edges, err)
	}
	_, err = fixtureGraphDiagramFromResult(reportcomposition.DiagramDecl{
		DeclID: "diagram-external", DiagramSourceKind: "graph", DiagramKind: "flowchart",
		SelectionRule: diagramSelectionRule{SchemaID: "diagram_selection_rule.v1", RuleID: "all_with_bounds", OverflowPolicy: "fail"},
	}, ref, resolved, ReleaseScopeExternal)
	if !errors.As(err, &renderErr) || renderErr.ReasonCode != "redaction_action_unresolved" {
		t.Fatalf("unclassified external graph values must fail closed, got %#v", err)
	}
}

// Low-level topology cases still pass typed source components through the
// production selector. They do not mark raw Graph labels as safe fixtures.
func fixtureGraphDiagramFromResult(decl reportcomposition.DiagramDecl, ref sourceProjectionRef, resolved resolvedGraphResult, scope string) (reportingDiagramModel, error) {
	selection := graphRedactionSelection{diagrams: map[string]selectedGraphDiagram{}, sources: map[string]reportingFieldSource{}}
	if err := selection.include(decl, ref, resolved, scope); err != nil {
		return reportingDiagramModel{}, err
	}
	profile := internalRedactionProfile()
	digest, _ := ValidateRedactionProfile(profile)
	view, _, _, err := BuildRedactionProfileView(profile, digest)
	if err != nil {
		return reportingDiagramModel{}, err
	}
	model := RedactedExportModel{admittedFieldPaths: map[string]string{}}
	for _, field := range selection.fields {
		model.admittedFieldPaths[field.Path] = field.Path
	}
	decisions, err := selectRedactionFields(selection.fields, model.admittedFieldPaths, view, scope, []string{"public", "internal_only"})
	if err != nil {
		return reportingDiagramModel{}, err
	}
	for _, decision := range decisions {
		if decision.Include {
			model.Fields = append(model.Fields, RedactedField{Path: decision.Field.Path, Value: decision.Value})
		}
	}
	return graphDiagramFromSelection(decl, selection.diagrams[decl.DeclID], model)
}

func TestDiagramSelectionRuleSchemaIsClosed_Unit(t *testing.T) {
	valid := `{"schema_id":"diagram_selection_rule.v1","rule_id":"all_with_bounds","vertex_refs":[],"edge_refs":[],"seed_vertex_refs":[],"depth":null,"edge_kind_filter":[],"timeline_record_ids":[],"overflow_policy":"fail"}`
	var rule diagramSelectionRule
	if err := json.Unmarshal([]byte(valid), &rule); err != nil {
		t.Fatalf("decode closed selection rule: %v", err)
	}
	for _, invalid := range []string{
		strings.Replace(valid, `,"overflow_policy"`, `,"unknown":true,"overflow_policy"`, 1),
		strings.Replace(valid, `"vertex_refs":[],`, "", 1),
		strings.Replace(valid, `"depth":null`, `"depth":1`, 1),
		strings.Replace(valid, `"overflow_policy":"fail"`, `"overflow_policy":"truncate"`, 1),
	} {
		if err := json.Unmarshal([]byte(invalid), &rule); err == nil {
			t.Fatalf("invalid selection rule was accepted: %s", invalid)
		}
	}
}

func reportingGraphSelectionFixture() graphprojection.CompletedResultV2 {
	return graphprojection.CompletedResultV2{
		Vertices: []graphprojection.ResultVertexV2{{VertexID: "v1"}, {VertexID: "v2"}, {VertexID: "v3"}, {VertexID: "v4"}},
		Edges: []graphprojection.ResultEdgeV2{
			{Direction: "directed", EdgeID: "e12", EdgeKind: "flow", SrcVertexID: "v1", DstVertexID: "v2"},
			{Direction: "directed", EdgeID: "e23", EdgeKind: "dns", SrcVertexID: "v2", DstVertexID: "v3"},
			{Direction: "directed", EdgeID: "e34", EdgeKind: "flow", SrcVertexID: "v3", DstVertexID: "v4"},
		},
	}
}

func graphLabelCandidatesForResult(result graphprojection.CompletedResultV2) graphsourcecontract.LabelCandidates {
	candidates := graphsourcecontract.LabelCandidates{
		SchemaID: resultLabelSchemaID(), SourceProjectionRef: result.Binding,
		VertexLabelCandidates: make([]graphsourcecontract.VertexLabelCandidate, 0, len(result.Vertices)),
		EdgeLabelCandidates:   make([]graphsourcecontract.EdgeLabelCandidate, 0, len(result.Edges)),
	}
	for index, vertex := range result.Vertices {
		candidates.VertexLabelCandidates = append(candidates.VertexLabelCandidates, graphsourcecontract.VertexLabelCandidate{
			ProjectedVertexID: vertex.VertexID,
			Endpoint:          testGraphLabelComponent("endpoint_value", fmt.Sprintf("/graph/vertices/%04d/endpoint_value", index+1), graphsourcecontract.ValueKindString, fmt.Sprintf("192.0.2.%d", index+1), 0),
		})
	}
	for index, edge := range result.Edges {
		port := testGraphLabelComponent("to_port", fmt.Sprintf("/graph/edges/%04d/to_port", index+1), graphsourcecontract.ValueKindInteger, "", 443)
		candidates.EdgeLabelCandidates = append(candidates.EdgeLabelCandidates, graphsourcecontract.EdgeLabelCandidate{
			Kind: "default_flow_edge_v1", ProjectedEdgeID: edge.EdgeID,
			Protocol:      testGraphLabelComponent("protocol", fmt.Sprintf("/graph/edges/%04d/protocol", index+1), graphsourcecontract.ValueKindInteger, "", 6),
			DirectionKind: "source_to_destination", ToPort: &port,
		})
	}
	return candidates
}

func resultLabelSchemaID() string { return graphsourcecontract.SchemaID }

func testUnknownGraphDirection(t *testing.T) {
	ref := testSourceProjectionRef("gv-undirected", "gpres_"+strings.Repeat("e", 64))
	result := reportingGraphSelectionFixture()
	result.Binding = ref.binding()
	result.Edges[0].Direction = "undirected"
	labels := graphLabelCandidatesForResult(result)
	edge := &labels.EdgeLabelCandidates[0]
	edge.DirectionKind, edge.ToPort = "unknown", nil
	a := testGraphLabelComponent("endpoint_a_port", "/graph/edges/0001/endpoint_a_port", graphsourcecontract.ValueKindInteger, "", 57455)
	b := testGraphLabelComponent("endpoint_b_port", "/graph/edges/0001/endpoint_b_port", graphsourcecontract.ValueKindInteger, "", 5432)
	edge.EndpointAPort, edge.EndpointBPort = &a, &b
	resolved := resolvedGraphResult{Ref: ref, Result: result, LabelCandidates: labels}
	frozen, err := freezeGraphSources([]resolvedGraphResult{resolved})
	if err != nil || validateFrozenGraphSources(frozen, []sourceProjectionRef{ref}) != nil {
		t.Fatal("unknown direction did not survive freezing", err)
	}
	// Mutating the source after admission cannot mutate retained direction or
	// components. The renderer subsequently has only the frozen input.
	result.Edges[0].Direction = "directed"
	a.IntegerValue = 1
	retained := frozen.Results[0]
	decl := reportcomposition.DiagramDecl{DeclID: "unknown", DiagramSourceKind: "graph", DiagramKind: "flowchart",
		SelectionRule: diagramSelectionRule{SchemaID: "diagram_selection_rule.v1", RuleID: "explicit_refs", VertexRefs: []string{"v1", "v2"}, EdgeRefs: []string{"e12"}, OverflowPolicy: "fail"}}
	diagram, err := fixtureGraphDiagramFromResult(decl, ref, retained, ReleaseScopeInternalReview)
	if err != nil {
		t.Fatal(err)
	}
	source, err := serializeMermaidSource(diagram)
	if err != nil || diagram.Edges[0].Direction != "undirected" || !strings.Contains(string(source), `n0001 ---|"protocol=6 endpoint_a_port=57455 endpoint_b_port=5432"| n0002`) {
		t.Fatalf("unknown connection acquired an arrow or lost neutral ports: %s %v", source, err)
	}
	component := retained.LabelCandidates.EdgeLabelCandidates[0].EndpointAPort
	component.State, component.IntegerValue = graphsourcecontract.ComponentStateRemoved, 0
	diagram, err = fixtureGraphDiagramFromResult(decl, ref, retained, ReleaseScopeInternalReview)
	if err != nil || strings.Contains(diagram.Edges[0].Label, "57455") || strings.Contains(diagram.Edges[0].Label, "to_port") || diagram.Edges[0].Label != "protocol=6 endpoint_b_port=5432" {
		t.Fatalf("neutral port redaction fell back to source values: %#v %v", diagram, err)
	}
	diagram.DiagramKind = "sequence"
	_, err = serializeMermaidSource(diagram)
	var failure *renderValidationError
	if !errors.As(err, &failure) || failure.ReasonCode != "diagram_direction_unsupported" {
		t.Fatal("unknown connection became a sequence message", err)
	}
}

func testGraphLabelComponent(kind, path, valueKind, stringValue string, integerValue int64) graphsourcecontract.LabelComponent {
	return graphsourcecontract.LabelComponent{
		ComponentKind: kind, FieldPath: path, SourceObjectRef: "network-flow-source-object",
		Classification:       graphsourcecontract.ClassificationDerivedAnalytic,
		DisclosurePartitions: []string{graphsourcecontract.DisclosurePartitionInternal},
		RedactionBehavior:    graphsourcecontract.RedactionInternalOnly,
		State:                graphsourcecontract.ComponentStatePresent, ValueKind: valueKind,
		StringValue: stringValue, IntegerValue: integerValue,
	}
}

func joinVertexIDs(vertices []graphprojection.ResultVertexV2) string {
	ids := make([]string, 0, len(vertices))
	for _, vertex := range vertices {
		ids = append(ids, vertex.VertexID)
	}
	return strings.Join(ids, ",")
}

func joinEdgeIDs(edges []graphprojection.ResultEdgeV2) string {
	ids := make([]string, 0, len(edges))
	for _, edge := range edges {
		ids = append(ids, edge.EdgeID)
	}
	return strings.Join(ids, ",")
}
