import { networkFlowContractEqual } from "../services/networkFlowContractAdapter";
import type {
  NetworkFlowGraphEdge,
  NetworkFlowGraphResult,
  NetworkFlowGraphSelector,
  NetworkFlowGraphVertex,
} from "./networkFlowClient";
import { networkFlowSemanticEdgeLabel } from "./networkFlowObservation";

type VertexSelector = Extract<NetworkFlowGraphSelector, { kind: "vertex" }>;
type EdgeSelector = Exclude<NetworkFlowGraphSelector, VertexSelector>;
/** A vertex of a graph result with the selector the result gives for it. */
export type GraphVertexEntry = {
  readonly object: NetworkFlowGraphVertex;
  readonly selector: VertexSelector;
  readonly label: string;
};
/** An edge of a graph result with the selector the result gives for it. */
export type GraphEdgeEntry = {
  readonly object: NetworkFlowGraphEdge;
  readonly selector: EdgeSelector;
  readonly label: string;
};
type Bucket = Extract<
  NetworkFlowGraphResult["result_variant"],
  { kind: "time_bucket_v1" }
>["time_buckets"][number];
/** The vertices and edges a graph presentation shows at once. */
export type GraphObjectSet = {
  readonly vertices: readonly GraphVertexEntry[];
  readonly edges: readonly GraphEdgeEntry[];
};
/**
 * One graph result's objects. The exploration panel and the saved result
 * viewer both read a result through it, so that the lists and the drawing of
 * either hold the same objects.
 */
export type GraphResultIndex = GraphObjectSet & {
  readonly vertexById: ReadonlyMap<string, GraphVertexEntry>;
  readonly edgeById: ReadonlyMap<string, GraphEdgeEntry>;
  readonly buckets: readonly Bucket[];
  readonly bucketObjects: readonly GraphObjectSet[];
  readonly temporal: boolean;
};

const compare = (a: string, b: string) => (a < b ? -1 : a > b ? 1 : 0);
/**
 * The objects of one graph result, in the order its lists show them. An
 * object is one the result gives a selector for, which a result does for
 * every vertex and edge it returns.
 */
export function graphResultIndex(
  result: NetworkFlowGraphResult,
): GraphResultIndex {
  const projectedVertices = new Map(
    result.graph_projection_result.vertices.map((v) => [v.vertex_id, v]),
  );
  const projectedEdges = new Map(
    result.graph_projection_result.edges.map((e) => [e.edge_id, e]),
  );
  const vertices = result.vertex_selectors
    .flatMap((binding) => {
      const object = projectedVertices.get(binding.projected_vertex_id);
      return object
        ? [
            {
              object,
              selector: binding.selector,
              label: binding.selector.endpoint_value,
            },
          ]
        : [];
    })
    .sort(
      (a, b) =>
        compare(a.selector.endpoint_value, b.selector.endpoint_value) ||
        compare(a.selector.source_vertex_id, b.selector.source_vertex_id),
    );
  const edges = result.edge_annotations
    .flatMap((annotation) => {
      const object = projectedEdges.get(annotation.projected_edge_id);
      return object
        ? [
            {
              object,
              selector: annotation.selector,
              label: networkFlowSemanticEdgeLabel(annotation.selector),
            },
          ]
        : [];
    })
    .sort(
      (a, b) =>
        compare(
          a.selector.source_endpoint_value,
          b.selector.source_endpoint_value,
        ) ||
        compare(
          a.selector.destination_endpoint_value,
          b.selector.destination_endpoint_value,
        ) ||
        a.selector.protocol - b.selector.protocol ||
        Number(a.selector.destination_port_present) -
          Number(b.selector.destination_port_present) ||
        (a.selector.destination_port_present
          ? a.selector.destination_port
          : 0) -
          (b.selector.destination_port_present
            ? b.selector.destination_port
            : 0) ||
        compare(a.selector.source_edge_id, b.selector.source_edge_id),
    );
  const temporal = result.result_variant.kind === "time_bucket_v1";
  const buckets =
    result.result_variant.kind === "time_bucket_v1"
      ? result.result_variant.time_buckets
      : [];
  const bucketEdges = new Map<string, GraphEdgeEntry[]>();
  for (const edge of edges) {
    if (edge.selector.kind !== "time_bucket_edge") continue;
    const key = JSON.stringify([
      edge.selector.bucket_start_utc,
      edge.selector.bucket_end_utc,
    ]);
    const items = bucketEdges.get(key) ?? [];
    items.push(edge);
    bucketEdges.set(key, items);
  }
  return {
    vertices,
    edges,
    temporal,
    buckets,
    vertexById: new Map(vertices.map((v) => [v.selector.source_vertex_id, v])),
    edgeById: new Map(edges.map((e) => [e.selector.source_edge_id, e])),
    bucketObjects: buckets.map((bucket) => {
      const bucketItems =
        bucketEdges.get(JSON.stringify([bucket.start_utc, bucket.end_utc])) ??
        [];
      const endpoints = new Set(
        bucketItems.flatMap((edge) => [
          edge.object.src_vertex_id,
          edge.object.dst_vertex_id,
        ]),
      );
      return {
        edges: bucketItems,
        vertices: vertices.filter((vertex) =>
          endpoints.has(vertex.object.vertex_id),
        ),
      };
    }),
  };
} /**
 * The identifier a selector's Select control carries, by which focus finds
 * the control of a selected object again.
 */
export function graphSelectorId(selector: NetworkFlowGraphSelector): string {
  return selector.kind === "vertex"
    ? selector.source_vertex_id
    : selector.source_edge_id;
}
/**
 * The vertex of a result that a selection names, or null: the selection is
 * no vertex's, or the result gives that identifier another selector.
 */
export function graphSelectedVertex(
  index: GraphResultIndex | null,
  selection: NetworkFlowGraphSelector | null,
): GraphVertexEntry | null {
  if (selection?.kind !== "vertex") return null;
  const entry = index?.vertexById.get(selection.source_vertex_id);
  return entry && networkFlowContractEqual(entry.selector, selection)
    ? entry
    : null;
}
/** The edge of a result that a selection names, as for a vertex. */
export function graphSelectedEdge(
  index: GraphResultIndex | null,
  selection: NetworkFlowGraphSelector | null,
): GraphEdgeEntry | null {
  if (selection === null || selection.kind === "vertex") return null;
  const entry = index?.edgeById.get(selection.source_edge_id);
  return entry && networkFlowContractEqual(entry.selector, selection)
    ? entry
    : null;
}
const noObjects: GraphObjectSet = { vertices: [], edges: [] };
/**
 * The objects shown for a result: those of the bucket at `bucketIndex` in
 * temporal mode, otherwise all of them.
 */
export function graphObjectSet(
  index: GraphResultIndex | null,
  bucketIndex: number,
): GraphObjectSet {
  if (index === null) return noObjects;
  return index.temporal
    ? (index.bucketObjects[bucketIndex] ?? noObjects)
    : index;
}
