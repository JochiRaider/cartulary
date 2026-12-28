import { describe, expect, it } from "vitest";
import { explorationFixture } from "../explorationTestSupport";
import {
  emptyExploration,
  explorationObjects,
  transitionExploration,
} from "../networkFlowExplorationNavigation";
import type { GraphEdgeEntry } from "../networkFlowGraphObjects";
import {
  graphDrawingEdgeBound,
  graphDrawingLineKey,
  graphDrawingLineLabel,
  graphDrawingModel,
  graphDrawingOverBound,
  graphDrawingVertexBound,
} from "./graphDrawingModel";

function objects(vertexCount: number, edgeCount: number) {
  return explorationObjects(
    transitionExploration(emptyExploration("reader"), {
      type: "accept",
      result: explorationFixture(vertexCount, edgeCount),
    }),
  );
}

function withDirection(
  edge: GraphEdgeEntry,
  direction_kind: GraphEdgeEntry["selector"]["direction_kind"],
): GraphEdgeEntry {
  return { ...edge, selector: { ...edge.selector, direction_kind } };
}

describe("Graph drawing model", () => {
  it("gathers the edges of one direction and one pair of endpoints into a line and holds each object once", () => {
    // Seven edges around three vertices: 0→1 three times, 1→2 and 2→0 twice.
    const set = objects(3, 7);
    const model = graphDrawingModel(set);
    expect(model.vertices).toBe(set.vertices);
    expect(model.lines.map((line) => line.edges.length).sort()).toEqual([
      2, 2, 3,
    ]);
    // Each edge stands for one row, and a line for the rows of its edges.
    expect(model.lines.map((line) => line.rowCount).sort()).toEqual([2, 2, 3]);
    // A line's rows are its edges' rows summed, not its edges counted.
    const ofFour = graphDrawingModel({
      vertices: set.vertices,
      edges: set.edges.map((edge) => ({
        ...edge,
        object: {
          ...edge.object,
          properties: { ...edge.object.properties, flow_row_count: 4 },
        },
      })),
    });
    expect(
      ofFour.lines.map((line) => line.rowCount).sort((a, b) => a - b),
    ).toEqual([8, 8, 12]);
    const drawn = model.lines.flatMap((line) => line.edges);
    expect(drawn).toHaveLength(set.edges.length);
    expect(new Set(drawn)).toEqual(new Set(set.edges));
    for (const line of model.lines) {
      expect(line.directed).toBe(true);
      for (const edge of line.edges) {
        expect(graphDrawingLineKey(edge)).toBe(line.key);
        expect([edge.object.src_vertex_id, edge.object.dst_vertex_id]).toEqual([
          line.first,
          line.second,
        ]);
      }
      expect(graphDrawingLineLabel(line)).toBe(
        `${line.firstLabel} → ${line.secondLabel} · source → destination`,
      );
    }
    expect(new Set(model.lines.map((line) => line.key)).size).toBe(3);
  });

  it("draws the two orders of an unknown pair as one line without a direction and keeps directed edges apart", () => {
    // Two edges between two vertices, one each way.
    const { vertices, edges } = objects(2, 2);
    const [forward, backward] = edges;
    if (!forward || !backward) throw new Error("Missing fixture edges");
    expect(forward.object.src_vertex_id).toBe(backward.object.dst_vertex_id);

    const directed = graphDrawingModel({ vertices, edges });
    expect(directed.lines).toHaveLength(2);

    const unknown = graphDrawingModel({
      vertices,
      edges: [
        withDirection(forward, "unknown"),
        withDirection(backward, "unknown"),
      ],
    });
    expect(unknown.lines).toHaveLength(1);
    const [line] = unknown.lines;
    if (!line) throw new Error("Missing line");
    expect(line.directed).toBe(false);
    expect(line.edges).toHaveLength(2);
    expect(line.first < line.second).toBe(true);
    expect(graphDrawingLineLabel(line)).toBe(
      `${line.firstLabel} and ${line.secondLabel} · unknown direction`,
    );
    expect(graphDrawingLineLabel(line)).not.toMatch(/[→↔]/u);

    // One pair of endpoints under three direction kinds is three lines.
    const mixed = graphDrawingModel({
      vertices,
      edges: [
        forward,
        withDirection(forward, "client_to_server"),
        withDirection(forward, "unknown"),
      ],
    });
    expect(mixed.lines.map((entry) => entry.direction)).toEqual([
      "source_to_destination",
      "client_to_server",
      "unknown",
    ]);
    expect(
      mixed.lines.map((entry) => graphDrawingLineLabel(entry).split(" · ")[1]),
    ).toEqual(["source → destination", "client → server", "unknown direction"]);
  });

  it("holds a result at its bounds and no result over either", () => {
    expect([graphDrawingVertexBound, graphDrawingEdgeBound]).toEqual([
      5_000, 10_000,
    ]);
    expect(graphDrawingOverBound({ vertices: 5_000, edges: 10_000 })).toBe(
      false,
    );
    expect(graphDrawingOverBound({ vertices: 5_001, edges: 1 })).toBe(true);
    expect(graphDrawingOverBound({ vertices: 1, edges: 10_001 })).toBe(true);
  });
});
