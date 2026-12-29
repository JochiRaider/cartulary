package networkflow

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

func TestStreamingDefaultGraphV2Metadata_Unit(t *testing.T) {
	incidentID := IncidentID()
	tableA := tableRecord{SourceProfileID: sourceProfileCiscoSNANetFlowCSV, IncidentID: incidentID, TableID: "nft_" + strings.Repeat("a", 64), MappingFingerprint: strings.Repeat("1", 64)}
	tableB := tableRecord{SourceProfileID: sourceProfileCiscoSNANetFlowCSV, IncidentID: incidentID, TableID: "nft_" + strings.Repeat("b", 64), MappingFingerprint: strings.Repeat("2", 64)}
	destinationPort := int32(443)
	start := time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC)
	rows := []flowRow{
		{
			NetworkFlowTableID: tableA.TableID, RowID: "nfr_" + strings.Repeat("a", 64), SourceRowNumber: 8,
			FlowStartUTC: start.Add(2 * time.Minute), FlowEndUTC: start.Add(3 * time.Minute),
			Direction: flowDirection{Kind: directionSourceDestination, FromEndpoint: "a"}, EndpointAIP: "192.0.2.10", EndpointBIP: "2001:db8::1", EndpointBPort: &destinationPort, IPProtocol: 6,
			BytesCount: "40", PacketsCount: "4", MappingFingerprint: tableA.MappingFingerprint,
		},
		{
			NetworkFlowTableID: tableB.TableID, RowID: "nfr_" + strings.Repeat("b", 64), SourceRowNumber: 3,
			FlowStartUTC: start, FlowEndUTC: start.Add(time.Minute),
			Direction: flowDirection{Kind: directionSourceDestination, FromEndpoint: "a"}, EndpointAIP: "192.0.2.10", EndpointBIP: "2001:db8::1", EndpointBPort: &destinationPort, IPProtocol: 6,
			BytesCount: "2", PacketsCount: "1", MappingFingerprint: tableB.MappingFingerprint,
		},
	}
	tableRanks := map[string]int{tableB.TableID: 0, tableA.TableID: 1}
	sortContributorRows(rows, tableRanks)
	limits := defaultEffectiveLimits()
	composition := graphComposition{
		SourceTables:     []tableRecord{tableB, tableA},
		TableRanks:       tableRanks,
		Vertices:         map[string]*graphVertex{},
		Edges:            map[string]*graphEdge{},
		SelectedTableIDs: []string{tableB.TableID, tableA.TableID},
		ResultLimits: graphResultLimits{
			MaxVertices:               int(limits.MaxGraphVertices),
			MaxEdges:                  int(limits.MaxGraphEdges),
			MaxExampleRowRefsPerEdge:  1,
			MaxAggregateCounterDigits: int(limits.MaxAggregateCounterDigits),
			MaxContributingRows:       int(limits.MaxContributingRowsPerGraph),
		},
		IncludeExamples: true,
	}
	if apiErr := composeGraphObjectsForTest(incidentID, factsForTest(rows), map[string]tableRecord{tableA.TableID: tableA, tableB.TableID: tableB}, &composition); apiErr != nil {
		t.Fatalf("compose streaming graph: %#v", apiErr)
	}
	if composition.ContributingRows != 2 || len(composition.Vertices) != 2 || len(composition.Edges) != 1 {
		t.Fatalf("streaming aggregate cardinality = rows:%d vertices:%d edges:%d", composition.ContributingRows, len(composition.Vertices), len(composition.Edges))
	}
	for _, vertex := range composition.Vertices {
		if vertex.FlowRowCount != 2 {
			t.Fatalf("vertex flow-row count = %d", vertex.FlowRowCount)
		}
	}
	edge := composition.Edges[declaredEdgeFixture(rows[0].facts()).identity(incidentID, nil, nil)]
	if edge == nil || edge.FlowRowCount != 2 || edge.BytesSum.String() != "42" || edge.PacketsSum.String() != "5" || len(edge.ExampleRows) != 1 || edge.ExampleRows[0].RowID != rows[0].RowID {
		t.Fatalf("streaming edge aggregate = %#v", edge)
	}
	if _, found := reflect.TypeOf(graphVertex{}).FieldByName("Rows"); found {
		t.Fatal("graph vertex retained contributor rows")
	}
	if _, found := reflect.TypeOf(graphEdge{}).FieldByName("Rows"); found {
		t.Fatal("graph edge retained contributor rows")
	}

	composition.Aggregation = graphAggregation{Mode: "default_flow_edge_v1", IncludeExampleRowRefs: true}
	projectedResult, err := newGraphProjectionAdapter().Project(context.Background(), "gv_streaming", mustCanonicalJSON(networkFlowProjectionInput("nfsnap_"+strings.Repeat("a", 64), composition)), nil)
	projection := projectedResult.Resource()
	if err != nil {
		t.Fatal(err)
	}
	requireGraphBindingFixture(t, projection, map[string]string{
		"graph_view_id":        "gv_streaming",
		"source_owner_id":      "network_flow_activity",
		"source_snapshot_id":   "nfsnap_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"projection_schema_id": "graph_projection.v2",
		"projection_version":   "network_flow_activity.v2",
	})
	composition.GraphProjection = projection
	if failure := bindGraphV2ResponseMetadata(&composition); failure != nil {
		t.Fatal(failure)
	}
	if len(composition.VertexSelectors) != 2 || len(composition.EdgeAnnotations) != 1 {
		t.Fatalf("current metadata cardinality: %+v", composition)
	}
	annotation := composition.EdgeAnnotations[0].(map[string]any)
	projected := projection["edges"].([]any)[0].(map[string]any)
	if annotation["projected_edge_id"] != projected["edge_id"] ||
		!reflect.DeepEqual(annotation["selector"], graphSelectorResource(graphSelectorForEdge(edge))) ||
		annotation["example_refs_total_count"] != 2 || annotation["example_refs_truncated"] != true ||
		!reflect.DeepEqual(annotation["example_row_refs"], []any{rowRefResource(rows[0].facts())}) {
		t.Fatalf("current metadata binding: %+v", annotation)
	}
	if !reflect.DeepEqual(graphQueryResultResource(composition)["edge_annotations"], composition.EdgeAnnotations) {
		t.Fatal("response omitted current metadata")
	}
}

// Pin Network Flow-owned source/version bindings. Graph Projection owns its
// canonical hash vectors; this boundary also verifies the public result identity.
func requireGraphBindingFixture(t *testing.T, projection map[string]any, want map[string]string) {
	t.Helper()
	fields := []string{"cartulary.graph_projection_result_identity.v2"}
	for _, key := range []string{"graph_view_id", "source_owner_id", "source_snapshot_id", "projection_version", "normalized_configuration_sha256", "normalized_source_sha256", "canonical_output_sha256"} {
		value, ok := projection[key].(string)
		if !ok || value == "" {
			t.Fatalf("missing binding %s", key)
		}
		if strings.HasSuffix(key, "sha256") {
			if decoded, err := hex.DecodeString(value); err != nil || len(decoded) != 32 {
				t.Fatalf("invalid digest %s", key)
			}
		}
		fields = append(fields, value)
	}
	transcript := []byte{}
	for _, field := range fields {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(field)))
		transcript = append(transcript, n[:]...)
		transcript = append(transcript, []byte(field)...)
	}
	sum := sha256.Sum256(transcript)
	if projection["projection_result_id"] != "gpres_"+hex.EncodeToString(sum[:]) {
		t.Fatal("result identity does not bind the returned envelope")
	}
	for key, expected := range want {
		if projection[key] != expected {
			t.Fatalf("production binding %s = %v, want %s", key, projection[key], expected)
		}
	}
}

func TestStreamingGraphRetainedStateFollowsAggregateCardinality_Unit(t *testing.T) {
	incidentID := IncidentID()
	port := int32(443)
	row := flowFacts{
		NetworkFlowTableID: "nft_" + strings.Repeat("a", 64), RowID: "nfr_" + strings.Repeat("a", 64), SourceRowNumber: 1,
		FlowStartUTC: time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC), FlowEndUTC: time.Date(2026, 7, 13, 12, 1, 0, 0, time.UTC),
		Direction: flowDirection{Kind: directionSourceDestination, FromEndpoint: "a"}, EndpointAIP: "192.0.2.10", EndpointBIP: "198.51.100.20", EndpointBPort: &port, IPProtocol: 6, BytesCount: "1", PacketsCount: "1",
	}
	const contributingRows = 4096
	composition := graphComposition{
		Vertices: map[string]*graphVertex{}, Edges: map[string]*graphEdge{},
		ResultLimits: graphResultLimits{
			MaxVertices: 2, MaxEdges: 1, MaxExampleRowRefsPerEdge: 2,
			MaxAggregateCounterDigits: 39, MaxContributingRows: contributingRows,
		},
		IncludeExamples: true,
	}
	for index := 0; index < contributingRows; index++ {
		row.SourceRowNumber = int64(index + 1)
		if apiErr := composeGraphRow(incidentID, row, declaredTableFixture(row), &composition); apiErr != nil {
			t.Fatalf("compose repeated contributor %d: %#v", index, apiErr)
		}
	}
	edge := composition.Edges[declaredEdgeFixture(row).identity(incidentID, nil, nil)]
	if composition.ContributingRows != contributingRows || len(composition.Vertices) != 2 || len(composition.Edges) != 1 || edge == nil || edge.FlowRowCount != contributingRows || len(edge.ExampleRows) != 2 {
		t.Fatalf("retained aggregate state = rows:%d vertices:%d edges:%d edge:%#v", composition.ContributingRows, len(composition.Vertices), len(composition.Edges), edge)
	}
}

func TestStreamingGraphLimitsAndCanonicalSelectors_Unit(t *testing.T) {
	incidentID := IncidentID()
	port := int32(443)
	row := flowFacts{
		NetworkFlowTableID: "nft_" + strings.Repeat("a", 64), RowID: "nfr_" + strings.Repeat("a", 64), SourceRowNumber: 1,
		FlowStartUTC: time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC), FlowEndUTC: time.Date(2026, 7, 13, 12, 1, 0, 0, time.UTC),
		Direction: flowDirection{Kind: directionSourceDestination, FromEndpoint: "a"}, EndpointAIP: "192.0.2.10", EndpointBIP: "198.51.100.20", EndpointBPort: &port, IPProtocol: 6, BytesCount: "1", PacketsCount: "1",
	}
	composition := graphComposition{
		Vertices: map[string]*graphVertex{}, Edges: map[string]*graphEdge{},
		ResultLimits: graphResultLimits{MaxVertices: 2, MaxEdges: 1, MaxExampleRowRefsPerEdge: 0, MaxAggregateCounterDigits: 39, MaxContributingRows: 1},
	}
	if apiErr := composeGraphObjectsForTest(incidentID, []flowFacts{row, row}, declaredTableFixture(row), &composition); apiErr == nil || string(apiErr.kind) != "network_flow_graph_limit_exceeded" || apiErr.reason != "contributing_row_limit_exceeded" || apiErr.details.Actual != 2 {
		t.Fatalf("contributing-row limit+1 = %#v", apiErr)
	}

	vertexLimited := graphComposition{Vertices: map[string]*graphVertex{}, Edges: map[string]*graphEdge{}, ResultLimits: graphResultLimits{MaxVertices: 1, MaxEdges: 1, MaxAggregateCounterDigits: 39, MaxContributingRows: 2}}
	if apiErr := composeGraphObjectsForTest(incidentID, []flowFacts{row}, declaredTableFixture(row), &vertexLimited); apiErr == nil || apiErr.reason != "vertex_limit_exceeded" || len(vertexLimited.Vertices) != 2 {
		t.Fatalf("vertex limit+1 = %#v / %d", apiErr, len(vertexLimited.Vertices))
	}

	edgeID := declaredEdgeFixture(row).identity(incidentID, nil, nil)
	raw, _ := json.Marshal(map[string]any{
		"kind": "default_edge", "source_edge_id": edgeID, "direction_kind": directionSourceDestination, "counter_semantics": "source_reported_flow_total",
		"source_endpoint_value": row.EndpointAIP, "destination_endpoint_value": row.EndpointBIP,
		"protocol": row.IPProtocol, "destination_port_present": true, "destination_port": port,
	})
	selector, apiErr := decodeGraphSelector(raw)
	if apiErr != nil {
		t.Fatalf("decode canonical edge selector: %#v", apiErr)
	}
	predicate, apiErr := canonicalGraphContributorPredicate(incidentID, selector)
	if apiErr != nil || predicate.Kind != "default_edge" || predicate.DestinationPort == nil || *predicate.DestinationPort != port {
		t.Fatalf("canonical edge predicate = %#v err=%#v", predicate, apiErr)
	}
	wrongKey := declaredEdgeFixture(row)
	wrongKey.First.IP, wrongKey.Second.IP = wrongKey.Second.IP, wrongKey.First.IP
	selector.SourceEdgeID = wrongKey.identity(incidentID, nil, nil)
	if _, apiErr := canonicalGraphContributorPredicate(incidentID, selector); apiErr == nil || apiErr.reason != "id_key_mismatch" {
		t.Fatalf("mismatched selector ID = %#v", apiErr)
	}
	if _, apiErr := decodeGraphSelector(json.RawMessage(`{"kind":"default_edge","source_edge_id":"nff_invalid","source_endpoint_value":"192.0.2.10","destination_endpoint_value":"198.51.100.20","protocol":6,"destination_port_present":false,"destination_port":443}`)); apiErr == nil || apiErr.reason != "variant_member_conflict" {
		t.Fatalf("conflicting destination-port selector = %#v", apiErr)
	}
}

func TestDefaultGraphV2IdentityFixture_Unit(t *testing.T) {
	incidentID := IncidentID()
	tables := []string{"nft_" + strings.Repeat("b", 32), "nft_" + strings.Repeat("a", 32)}
	aggregation := graphAggregation{Mode: "default_flow_edge_v1", IncludeExampleRowRefs: true}
	timeRange := graphTimeRange{Omitted: true}
	digest := mustGraphQueryDigestV2(incidentID, tables, nil, timeRange, aggregation)
	// Independent unsigned-length frames with declared closed-object member order.
	if digest != "f22da4a519c63d482c4c5c88922ff0dc179cdb330c8869e7975d9a237ea6adc6" {
		t.Fatalf("default semantic-query-v2 digest fixture = %s", digest)
	}
	if reversed := mustGraphQueryDigestV2(incidentID, []string{tables[1], tables[0]}, []queryFilter{}, timeRange, aggregation); reversed != digest {
		t.Fatalf("v2 table order changed digest: %s != %s", reversed, digest)
	}
}

func TestStreamingGraphDatabaseErrorsRemainVisible_Unit(t *testing.T) {
	sentinel := errors.New("ordered graph query failed")
	store := newStore(&graphQueryErrorDB{queryErr: sentinel}, defaultEffectiveLimits())
	err := store.IterateRowsForTables(context.Background(), IncidentID(), []string{"nft_" + strings.Repeat("a", 64)}, func(flowFacts) error {
		t.Fatal("visitor ran after query failure")
		return nil
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("ordered graph query error = %v", err)
	}
}

type graphQueryErrorDB struct {
	dbport.DB
	queryErr error
}

func (db *graphQueryErrorDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, db.queryErr
}

var _ dbport.DB = (*graphQueryErrorDB)(nil)

func composeGraphObjectsForTest(incidentID uuid.UUID, rows []flowFacts, tableByID map[string]tableRecord, composition *graphComposition) *semanticFailure {
	for _, row := range rows {
		if apiErr := composeGraphRow(incidentID, row, tableByID, composition); apiErr != nil {
			return apiErr
		}
	}
	return nil
}

func factsForTest(rows []flowRow) []flowFacts {
	facts := make([]flowFacts, 0, len(rows))
	for _, row := range rows {
		facts = append(facts, row.facts())
	}
	return facts
}

func declaredTableFixture(row flowFacts) map[string]tableRecord {
	return map[string]tableRecord{row.NetworkFlowTableID: {TableID: row.NetworkFlowTableID, SourceProfileID: sourceProfileCiscoSNANetFlowCSV}}
}
func declaredEdgeFixture(row flowFacts) edgeSemantics {
	return edgeSemantics{DirectionKind: directionSourceDestination, CounterSemantics: "source_reported_flow_total", First: flowEndpoint{IP: row.EndpointAIP}, Second: flowEndpoint{IP: row.EndpointBIP, Port: row.EndpointBPort}, Protocol: row.IPProtocol}
}
