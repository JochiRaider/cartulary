import type {
  ExplorationEdge,
  ExplorationVertex,
} from "../networkFlowExplorationNavigation";

/** The largest result a drawing holds (NF-REQ-054h). */
export const graphDrawingVertexBound = 5_000;
export const graphDrawingEdgeBound = 10_000;

/**
 * The edges of one drawing that share a direction kind and two endpoints
 * (NF-REQ-054h). A line is presentation of one accepted result: it is not a
 * graph selector, and its key reaches no request, storage or digest.
 */
export type GraphDrawingLine = {
  readonly key: string;
  /** False for `unknown` edges, whose two endpoints match in either order. */
  readonly directed: boolean;
  /** Projected vertex identifiers. A directed line runs from first to second. */
  readonly first: string;
  readonly second: string;
  readonly firstLabel: string;
  readonly secondLabel: string;
  readonly direction: ExplorationEdge["selector"]["direction_kind"];
  readonly edges: readonly ExplorationEdge[];
  /** The sum of its edges' flow row counts. Nothing but the drawing reads it. */
  readonly rowCount: number;
};

export type GraphDrawingModel = {
  readonly vertices: readonly ExplorationVertex[];
  readonly lines: readonly GraphDrawingLine[];
};

type LineEnds = Pick<
  GraphDrawingLine,
  "directed" | "first" | "second" | "firstLabel" | "secondLabel"
>;

function lineEnds(edge: ExplorationEdge): LineEnds {
  const { src_vertex_id: source, dst_vertex_id: destination } = edge.object;
  const directed = edge.selector.direction_kind !== "unknown";
  // An undirected line keeps its smaller endpoint first, so that the two
  // orders of one pair of endpoints are one line.
  const forward = directed || source <= destination;
  return {
    directed,
    first: forward ? source : destination,
    second: forward ? destination : source,
    firstLabel: forward
      ? edge.selector.source_endpoint_value
      : edge.selector.destination_endpoint_value,
    secondLabel: forward
      ? edge.selector.destination_endpoint_value
      : edge.selector.source_endpoint_value,
  };
}

/** A count a result gives for one of its objects, or zero where it gives none. */
export function graphDrawingCount(value: unknown): number {
  return typeof value === "number" && Number.isFinite(value) && value > 0
    ? value
    : 0;
}

const lineKey = (direction: string, ends: LineEnds) =>
  JSON.stringify([direction, ends.first, ends.second]);

/** The key of the line an edge belongs to. Each edge belongs to exactly one. */
export function graphDrawingLineKey(edge: ExplorationEdge): string {
  return lineKey(edge.selector.direction_kind, lineEnds(edge));
}

/**
 * The drawing of one object set: its vertices, and its edges gathered into
 * lines. It holds exactly the objects it is given.
 */
export function graphDrawingModel(objects: {
  readonly vertices: readonly ExplorationVertex[];
  readonly edges: readonly ExplorationEdge[];
}): GraphDrawingModel {
  const lines = new Map<
    string,
    Omit<GraphDrawingLine, "edges" | "rowCount"> & {
      readonly edges: ExplorationEdge[];
      rowCount: number;
    }
  >();
  for (const edge of objects.edges) {
    const ends = lineEnds(edge);
    const direction = edge.selector.direction_kind;
    const key = lineKey(direction, ends);
    const rowCount = graphDrawingCount(edge.object.properties.flow_row_count);
    const line = lines.get(key);
    if (line) {
      line.edges.push(edge);
      line.rowCount += rowCount;
    } else lines.set(key, { key, direction, ...ends, edges: [edge], rowCount });
  }
  return { vertices: objects.vertices, lines: [...lines.values()] };
}

/** A line's two endpoints and its direction, in words. */
export function graphDrawingLineLabel(line: GraphDrawingLine): string {
  if (!line.directed)
    return `${line.firstLabel} and ${line.secondLabel} · unknown direction`;
  return `${line.firstLabel} → ${line.secondLabel} · ${
    line.direction === "client_to_server"
      ? "client → server"
      : "source → destination"
  }`;
}

/** Whether a result is too large for a drawing (NF-REQ-054h). */
export function graphDrawingOverBound(counts: {
  readonly vertices: number;
  readonly edges: number;
}): boolean {
  return (
    counts.vertices > graphDrawingVertexBound ||
    counts.edges > graphDrawingEdgeBound
  );
}
