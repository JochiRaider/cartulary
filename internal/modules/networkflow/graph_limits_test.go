package networkflow

import (
	"bytes"
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// orderedGraphReader serves one table's rows in the order it is given and
// counts how many were asked for.
type orderedGraphReader struct {
	table   tableRecord
	rows    []flowFacts
	visited int
}

func (r *orderedGraphReader) ListActiveTables(context.Context, uuid.UUID) ([]tableRecord, error) {
	return []tableRecord{r.table}, nil
}

func (r *orderedGraphReader) GetActiveTable(context.Context, uuid.UUID, string) (tableRecord, error) {
	return tableRecord{}, errTableNotFound
}

func (r *orderedGraphReader) IterateRowsForTables(_ context.Context, _ uuid.UUID, _ []string, visit func(flowFacts) error) error {
	for _, row := range r.rows {
		r.visited++
		if err := visit(row); err != nil {
			return fmt.Errorf("visit row: %w", err)
		}
	}
	return nil
}

// One selection is put over every combination of a graph's limits, and its five
// rows are read in every order. The answer is the first limit exceeded in the
// contract's order, whatever the reader served first.
func TestGraphRefusalIsTheSameInEveryRowOrder_Unit(t *testing.T) {
	const (
		overBuckets = 1 << iota
		overRows
		overVertices
		overEdges
		overBytes
		overPackets
		combinations
	)
	incidentID := IncidentID()
	table := tableRecord{SourceProfileID: sourceProfileCiscoSNANetFlowCSV, IncidentID: incidentID, TableID: "nft_" + strings.Repeat("a", 64), MappingFingerprint: strings.Repeat("1", 64)}
	start := time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC)
	end := start.Add(3 * time.Minute)
	port := int32(443)
	// Four addresses and three edges, each edge in a minute of its own. The first
	// two edges share their addresses, so the edges can pass their limit before
	// the vertices do. The sums of the first and the last edge reach six and
	// three digits, and the first edge's sum passes one digit by two rows as well
	// as by all three.
	minutes := []int{0, 0, 0, 1, 2}
	large := []string{"9", "8", "100000", "1", "999"}
	small := []string{"1", "1", "1", "1", "1"}
	selection := func(over int) []flowFacts {
		rows := []flowFacts{}
		for index, ends := range [][2]string{{"192.0.2.1", "192.0.2.2"}, {"192.0.2.1", "192.0.2.2"}, {"192.0.2.1", "192.0.2.2"}, {"192.0.2.2", "192.0.2.1"}, {"192.0.2.3", "192.0.2.4"}} {
			row := temporalTestRow(start.Add(time.Duration(minutes[index])*time.Minute), int64(index+1), small[index], small[index], &port)
			row.NetworkFlowTableID, row.EndpointAIP, row.EndpointBIP = table.TableID, ends[0], ends[1]
			if over&overBytes != 0 {
				row.BytesCount = large[index]
			}
			if over&overPackets != 0 {
				row.PacketsCount = large[index]
			}
			rows = append(rows, row)
		}
		return rows
	}
	for _, mode := range []string{"default_flow_edge_v1", "time_bucket_v1"} {
		aggregation := graphAggregation{Mode: mode, IncludeExampleRowRefs: true}
		edgeID := func(row flowFacts) string {
			if mode != "time_bucket_v1" {
				return declaredEdgeFixture(row).identity(incidentID, nil, nil)
			}
			bucketEnd := row.FlowStartUTC.Add(time.Minute)
			return declaredEdgeFixture(row).identity(incidentID, &row.FlowStartUTC, &bucketEnd)
		}
		if mode == "time_bucket_v1" {
			aggregation.BucketWidthSeconds = 60
		}
		for over := 0; over < combinations; over++ {
			if over&overBuckets != 0 && mode != "time_bucket_v1" {
				continue
			}
			rows := selection(over)
			limits := graphResultLimits{MaxTimeBuckets: 3, MaxContributingRows: 5, MaxVertices: 4, MaxEdges: 3, MaxAggregateCounterDigits: 39, MaxExampleRowRefsPerEdge: 2}
			want, wantVisited := "accepted", len(rows)
			// From the last limit to the first, so that the first one stands.
			if over&(overBytes|overPackets) != 0 {
				limits.MaxAggregateCounterDigits = 1
				digits := 6
				if edgeID(rows[4]) < edgeID(rows[0]) {
					digits = 3
				}
				want = fmt.Sprintf("network_flow_counter_sum_limit_exceeded packets_sum_digit_limit_exceeded 1 %d graph_composition", digits)
				if over&overBytes != 0 {
					want = strings.Replace(want, "packets_sum", "bytes_sum", 1)
				}
			}
			if over&overEdges != 0 {
				limits.MaxEdges = 1
				want = "network_flow_graph_limit_exceeded edge_limit_exceeded 1 2 graph_composition"
			}
			if over&overVertices != 0 {
				limits.MaxVertices = 2
				want = "network_flow_graph_limit_exceeded vertex_limit_exceeded 2 3 graph_composition"
			}
			if over&overRows != 0 {
				limits.MaxContributingRows = 3
				want, wantVisited = "network_flow_graph_limit_exceeded contributing_row_limit_exceeded 3 4 graph_composition", 4
			}
			if over&overBuckets != 0 {
				limits.MaxTimeBuckets = 1
				want, wantVisited = "network_flow_graph_limit_exceeded time_bucket_limit_exceeded 1 2 graph_admission", 0
			}
			var accepted []byte
			everyRowOrder(rows, func(order []flowFacts) {
				reader := &orderedGraphReader{table: table, rows: order}
				composer, err := newGraphSourceComposer(reader, defaultEffectiveLimits(), newGraphProjectionAdapter(), nil)
				if err != nil {
					t.Fatal(err)
				}
				composition, failure := composer.composeGraphSource(t.Context(), incidentID, graphQueryRequest{
					TableScope: tableScope{Mode: "all_active_tables"}, TimeRange: graphTimeRange{StartUTC: &start, EndUTC: &end}, Aggregation: aggregation, Limits: limits,
				})
				got := "accepted"
				if failure != nil {
					got = fmt.Sprintf("%s %s %v %v %s", failure.kind, failure.reason, failure.details.Limit, failure.details.Actual, failure.details.Phase)
					if !reflect.DeepEqual(composition, graphComposition{}) {
						t.Fatalf("%s %06b: a refusal returned partial output", mode, over)
					}
				} else {
					input := mustCanonicalJSON([]any{networkFlowProjectionInput("nfsnap_test", composition), timeBucketSummariesResource(composition.TimeBuckets)})
					if accepted == nil {
						accepted = input
					}
					if !bytes.Equal(accepted, input) {
						t.Fatalf("%s %06b: an accepted graph follows the order of its rows", mode, over)
					}
				}
				if got != want || reader.visited != wantVisited {
					t.Fatalf("%s %06b, rows %d %d %d %d %d: %s after %d rows, want %s after %d", mode, over,
						order[0].SourceRowNumber, order[1].SourceRowNumber, order[2].SourceRowNumber, order[3].SourceRowNumber, order[4].SourceRowNumber, got, reader.visited, want, wantVisited)
				}
			})
		}
	}
}

// A graph over a limit is read on without holding more than one item past it.
func TestGraphOverALimitHoldsOneItemPastIt_Unit(t *testing.T) {
	port := int32(443)
	start := time.Unix(0, 0).UTC()
	for _, limits := range []graphResultLimits{
		{MaxVertices: 2, MaxEdges: 9, MaxAggregateCounterDigits: 39, MaxContributingRows: 64},
		{MaxVertices: 256, MaxEdges: 2, MaxAggregateCounterDigits: 39, MaxContributingRows: 64},
	} {
		composition := graphComposition{Vertices: map[string]*graphVertex{}, Edges: map[string]*graphEdge{}, ResultLimits: limits}
		for index := range 64 {
			row := temporalTestRow(start, int64(index+1), "1", "1", &port)
			row.EndpointAIP, row.EndpointBIP = fmt.Sprintf("192.0.2.%d", index), fmt.Sprintf("198.51.100.%d", index)
			if failure := composeGraphRow(IncidentID(), row, declaredTableFixture(row), &composition); failure != nil {
				t.Fatal(failure)
			}
			if len(composition.Vertices) > limits.MaxVertices+1 || len(composition.Edges) > limits.MaxEdges+1 {
				t.Fatalf("row %d: %d vertices and %d edges held under limits of %d and %d", index+1, len(composition.Vertices), len(composition.Edges), limits.MaxVertices, limits.MaxEdges)
			}
		}
		if composition.ContributingRows != 64 {
			t.Fatalf("%d contributing rows counted, want 64", composition.ContributingRows)
		}
	}
}

func everyRowOrder(rows []flowFacts, visit func([]flowFacts)) {
	if len(rows) < 2 {
		visit(rows)
		return
	}
	for index := range rows {
		rest := slices.Delete(slices.Clone(rows), index, index+1)
		everyRowOrder(rest, func(tail []flowFacts) { visit(append([]flowFacts{rows[index]}, tail...)) })
	}
}
