import Graph from "graphology";
import forceAtlas2 from "graphology-layout-forceatlas2";
import { describe, expect, it, vi } from "vitest";
import { explorationFixture } from "../explorationTestSupport";
import {
  emptyExploration,
  transitionExploration,
} from "../networkFlowExplorationNavigation";
import {
  graphDrawingArrangement,
  graphDrawingLayoutIterations,
  graphDrawingPositions,
  graphDrawingStartPosition,
} from "./graphDrawingArrangement";
import { arrangeGraphDrawing } from "./graphDrawingLayout";
import {
  graphDrawingLayoutOutcome,
  graphDrawingLayoutSettings,
} from "./graphDrawingLayoutSteps";

function indexOf(vertexCount: number, edgeCount: number, temporal = false) {
  const { index } = transitionExploration(emptyExploration("reader"), {
    type: "accept",
    result: explorationFixture(vertexCount, edgeCount, temporal),
  });
  if (index === null) throw new Error("Missing exploration index");
  return index;
}

/** The package's documented function over the same vertices and pairs. */
function packageOutcome(count: number, pairs: Uint32Array, iterations: number) {
  const graph = new Graph({ type: "undirected" });
  for (let index = 0; index < count; index += 1)
    graph.addNode(String(index), { ...graphDrawingStartPosition(index) });
  for (let pair = 0; pair < pairs.length / 2; pair += 1)
    graph.addEdge(String(pairs[2 * pair]), String(pairs[2 * pair + 1]));
  const positions = forceAtlas2(graph, {
    iterations,
    settings: graphDrawingLayoutSettings(count),
  });
  return Float32Array.from(
    Array.from({ length: count }, (_, index) => {
      const at = positions[String(index)];
      if (!at) throw new Error("Missing package position");
      return [at.x, at.y];
    }).flat(),
  );
}

describe("Graph drawing arrangement", () => {
  it("arranges one result the same way each time, from any order of its objects, with no random source", () => {
    const random = vi.spyOn(Math, "random");
    const index = indexOf(40, 90);
    const arrangement = graphDrawingArrangement(index);
    expect(
      graphDrawingArrangement({
        vertices: [...index.vertices].reverse(),
        edges: [...index.edges].reverse(),
      }),
    ).toEqual(arrangement);
    const job = {
      count: arrangement.joined.length,
      pairs: arrangement.pairs,
      iterations: graphDrawingLayoutIterations,
    };
    const first = graphDrawingLayoutOutcome(job);
    expect(graphDrawingLayoutOutcome(job)).toEqual(first);
    expect([...first].every(Number.isFinite)).toBe(true);
    expect(graphDrawingPositions(arrangement, first)).toEqual(
      graphDrawingPositions(arrangement, first),
    );
    expect(random).not.toHaveBeenCalled();
    random.mockRestore();
  });

  it("computes the outcome of the layout package's own function, with exact and with approximated repulsion", () => {
    expect(graphDrawingLayoutIterations).toBe(150);
    for (const [vertexCount, edgeCount, iterations] of [
      [40, 90, graphDrawingLayoutIterations],
      [1_001, 1_500, 20],
    ] as const) {
      const arrangement = graphDrawingArrangement(
        indexOf(vertexCount, edgeCount),
      );
      const count = arrangement.joined.length;
      expect(count).toBe(vertexCount);
      expect(graphDrawingLayoutSettings(count).barnesHutOptimize).toBe(
        vertexCount > 1_000,
      );
      const ours = graphDrawingLayoutOutcome({
        count,
        pairs: arrangement.pairs,
        iterations,
      });
      expect(ours).toEqual(
        packageOutcome(count, arrangement.pairs, iterations),
      );
      // The layout moved the vertices from where they started.
      const start = graphDrawingStartPosition(0);
      expect([ours[0], ours[1]]).not.toEqual([
        Math.fround(start.x),
        Math.fround(start.y),
      ]);
    }
  });

  it("gives every vertex one position for every bucket and sets unjoined vertices beside the joined ones", () => {
    // Five vertices and three edges in each of two buckets: 0→1, 1→2, 2→3.
    // The fifth vertex has no edge.
    const index = indexOf(5, 3, true);
    expect(index.edges).toHaveLength(6);
    const arrangement = graphDrawingArrangement(index);
    expect(arrangement.joined).toHaveLength(4);
    expect(arrangement.unjoined).toHaveLength(1);
    // A pair that two buckets hold is one pair of the arrangement.
    expect(arrangement.pairs).toHaveLength(6);
    expect([...arrangement.joined]).toEqual([...arrangement.joined].sort());

    const positions = graphDrawingPositions(
      arrangement,
      graphDrawingLayoutOutcome({
        count: arrangement.joined.length,
        pairs: arrangement.pairs,
        iterations: graphDrawingLayoutIterations,
      }),
    );
    expect([...positions.keys()].sort()).toEqual(
      index.vertices.map((vertex) => vertex.object.vertex_id).sort(),
    );
    expect(
      new Set([...positions.values()].map(({ x, y }) => `${x},${y}`)).size,
    ).toBe(5);
    const [alone] = arrangement.unjoined;
    const lowest = Math.min(
      ...arrangement.joined.map((id) => positions.get(id)?.y ?? Number.NaN),
    );
    expect(positions.get(alone ?? "")?.y).toBeLessThan(lowest);

    // A result with no joined vertices needs no layout: its positions are
    // ready at once, and no two vertices share one.
    const unjoinedOnly = graphDrawingArrangement({
      vertices: index.vertices,
      edges: [],
    });
    let ready: ReadonlyMap<string, unknown> | null = null;
    arrangeGraphDrawing(
      unjoinedOnly,
      (computed) => {
        ready = computed;
      },
      () => {
        throw new Error("The layout failed");
      },
    );
    expect(ready).toEqual(
      new Map(
        unjoinedOnly.unjoined.map((id, place) => [
          id,
          graphDrawingStartPosition(place),
        ]),
      ),
    );
  });
});
