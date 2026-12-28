/**
 * What a layout of one accepted result is computed from, and how its outcome
 * becomes positions (NF-REQ-054h). Nothing here is random: one result gives
 * one arrangement each time. Positions are presentation state. They are never
 * identity, and they reach no request, storage or digest.
 */
export type GraphDrawingArrangement = {
  /** The vertices joined to another vertex, in identifier order. */
  readonly joined: readonly string[];
  /** Index pairs into `joined`: each joined pair of vertices once. */
  readonly pairs: Uint32Array;
  /** The vertices with no line to another vertex, in identifier order. */
  readonly unjoined: readonly string[];
};

export type GraphDrawingPositions = ReadonlyMap<
  string,
  { readonly x: number; readonly y: number }
>;

/** The layout stops after this many iterations, whatever the result's size. */
export const graphDrawingLayoutIterations = 150;

const byIdentifier = (a: string, b: string) => (a < b ? -1 : a > b ? 1 : 0);

/**
 * The arrangement input of a whole result: every vertex, and every pair of
 * vertices that an edge of any bucket joins. One arrangement therefore serves
 * every bucket, and a vertex keeps its position from bucket to bucket.
 */
export function graphDrawingArrangement(result: {
  readonly vertices: readonly { readonly object: { vertex_id: string } }[];
  readonly edges: readonly {
    readonly object: { src_vertex_id: string; dst_vertex_id: string };
  }[];
}): GraphDrawingArrangement {
  const known = new Set(result.vertices.map((entry) => entry.object.vertex_id));
  const neighbours = new Map<string, Set<string>>();
  for (const { object } of result.edges) {
    const a = object.src_vertex_id;
    const b = object.dst_vertex_id;
    if (a === b || !known.has(a) || !known.has(b)) continue;
    const [low, high] = a < b ? [a, b] : [b, a];
    const set = neighbours.get(low) ?? new Set<string>();
    set.add(high);
    neighbours.set(low, set);
  }
  const joinedSet = new Set<string>();
  for (const [low, highs] of neighbours) {
    joinedSet.add(low);
    for (const high of highs) joinedSet.add(high);
  }
  const joined = [...joinedSet].sort(byIdentifier);
  const place = new Map(joined.map((id, index) => [id, index]));
  const pairs: number[] = [];
  for (const low of joined)
    for (const high of [...(neighbours.get(low) ?? [])].sort(byIdentifier))
      pairs.push(place.get(low) ?? 0, place.get(high) ?? 0);
  return {
    joined,
    pairs: Uint32Array.from(pairs),
    unjoined: [...known].filter((id) => !joinedSet.has(id)).sort(byIdentifier),
  };
}

/**
 * Where vertex `index` starts: a point of a spiral, by its place in
 * identifier order. No two vertices start at one point.
 */
export function graphDrawingStartPosition(index: number): {
  readonly x: number;
  readonly y: number;
} {
  const radius = Math.sqrt(index + 1) * 10;
  const angle = index * 2.399963229728653;
  return { x: radius * Math.cos(angle), y: radius * Math.sin(angle) };
}

/**
 * The positions of every vertex of an arrangement, from the layout's
 * outcome: `x, y` for each joined vertex in order. A vertex with no line to
 * another vertex takes no part in the layout, which would push it far from
 * the rest; it is placed in rows beside them.
 */
export function graphDrawingPositions(
  arrangement: GraphDrawingArrangement,
  outcome: Float32Array,
): GraphDrawingPositions {
  const positions = new Map<string, { x: number; y: number }>();
  let minX = Infinity;
  let maxX = -Infinity;
  let maxY = -Infinity;
  let minY = Infinity;
  arrangement.joined.forEach((id, index) => {
    const x = outcome[2 * index] ?? 0;
    const y = outcome[2 * index + 1] ?? 0;
    positions.set(id, { x, y });
    minX = Math.min(minX, x);
    maxX = Math.max(maxX, x);
    minY = Math.min(minY, y);
    maxY = Math.max(maxY, y);
  });
  const count = arrangement.unjoined.length;
  if (count === 0) return positions;
  if (arrangement.joined.length === 0) {
    arrangement.unjoined.forEach((id, index) => {
      positions.set(id, graphDrawingStartPosition(index));
    });
    return positions;
  }
  const columns = Math.ceil(Math.sqrt(count));
  const extent = Math.max(maxX - minX, maxY - minY, 1);
  const step = extent / Math.max(columns, 8);
  arrangement.unjoined.forEach((id, index) => {
    positions.set(id, {
      x: minX + step * (index % columns),
      y: minY - step * (1 + Math.floor(index / columns)),
    });
  });
  return positions;
}
