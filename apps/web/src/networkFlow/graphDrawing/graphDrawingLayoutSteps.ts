import type { ForceAtlas2Settings } from "graphology-layout-forceatlas2";
import iterate from "graphology-layout-forceatlas2/iterate.js";
import { graphDrawingStartPosition } from "./graphDrawingArrangement";

/** The joined vertices of an arrangement, by count, and their pairs. */
export type GraphDrawingLayoutJob = {
  readonly count: number;
  readonly pairs: Uint32Array;
  readonly iterations: number;
};

// The layout package's matrices at the pinned version: ten numbers a node
// (x, y, four of movement, mass, convergence, size, fixed) and three an edge
// (the two nodes' offsets, weight). A unit test holds this module's outcome
// equal to the package's documented function, so a version that changes the
// matrices fails there.
const perNode = 10;
const perEdge = 3;

export function graphDrawingLayoutSettings(
  count: number,
): Required<ForceAtlas2Settings> {
  return {
    linLogMode: false,
    outboundAttractionDistribution: false,
    adjustSizes: false,
    edgeWeightInfluence: 1,
    scalingRatio: 10,
    strongGravityMode: true,
    gravity: 0.05,
    slowDown: 1 + Math.log(count),
    // Exact repulsion is quicker for a small drawing and far slower for a
    // large one.
    barnesHutOptimize: count > 1_000,
    barnesHutTheta: 0.5,
  };
}

/**
 * Runs one layout to its end and returns `x, y` for each vertex in order. The
 * matrices are kept across iterations, so the outcome does not depend on how
 * the work is divided, and no random source is used.
 */
export function graphDrawingLayoutOutcome(
  job: GraphDrawingLayoutJob,
): Float32Array {
  const nodes = new Float32Array(job.count * perNode);
  for (let index = 0; index < job.count; index += 1) {
    const start = graphDrawingStartPosition(index);
    const at = index * perNode;
    nodes[at] = start.x;
    nodes[at + 1] = start.y;
    nodes[at + 6] = 1;
    nodes[at + 7] = 1;
    nodes[at + 8] = 1;
  }
  const edges = new Float32Array((job.pairs.length / 2) * perEdge);
  for (let pair = 0; pair < job.pairs.length / 2; pair += 1) {
    const first = (job.pairs[2 * pair] ?? 0) * perNode;
    const second = (job.pairs[2 * pair + 1] ?? 0) * perNode;
    edges[pair * perEdge] = first;
    edges[pair * perEdge + 1] = second;
    edges[pair * perEdge + 2] = 1;
    // A node's mass is one more than the number of its pairs.
    nodes[first + 6] = (nodes[first + 6] ?? 0) + 1;
    nodes[second + 6] = (nodes[second + 6] ?? 0) + 1;
  }
  const settings = graphDrawingLayoutSettings(job.count);
  for (let done = 0; done < job.iterations; done += 1)
    iterate(settings, nodes, edges);
  const outcome = new Float32Array(job.count * 2);
  for (let index = 0; index < job.count; index += 1) {
    outcome[2 * index] = nodes[index * perNode] ?? 0;
    outcome[2 * index + 1] = nodes[index * perNode + 1] ?? 0;
  }
  return outcome;
}
