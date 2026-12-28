import {
  networkAnalysisEdgeTestId,
  networkAnalysisVertexTestId,
} from "@cartulary/ui-contracts";
import { type CSSProperties, useMemo, useRef } from "react";
import { MenuItem } from "../shared/controls/controls";
import {
  dataTableClassName,
  dataTableTechnicalCellClassName,
} from "../shared/dataTable";
import { indexPaging, ListPaging } from "../shared/ListPaging";
import type {
  NetworkFlowGraphEdge,
  NetworkFlowGraphVertex,
  NetworkFlowTable,
} from "./networkFlowClient";
import {
  type ExplorationAction,
  type ExplorationNavigation,
  explorationObjects,
  explorationPresentation,
  explorationEdgeLimit as graphEdgeRenderLimit,
  explorationVertexLimit as graphVertexRenderLimit,
} from "./networkFlowExplorationNavigation";

/**
 * The object lists of the Graph panel (NF-REQ-054h): the paged lists of an
 * accepted result's vertices and edges, with the Select control of each. They
 * are complete without the drawing.
 */
export function NetworkFlowExplorationLists({
  navigation,
  tables,
  selectedVertex,
  selectedEdge,
  onNavigate,
}: {
  readonly navigation: ExplorationNavigation;
  readonly tables: readonly NetworkFlowTable[];
  readonly selectedVertex: NetworkFlowGraphVertex | null;
  readonly selectedEdge: NetworkFlowGraphEdge | null;
  readonly onNavigate: (action: ExplorationAction) => void;
}) {
  const presentation = explorationPresentation(navigation);
  const { vertices: allVertices, edges: allEdges } =
    explorationObjects(navigation);
  const endpointLabels = useMemo(
    () =>
      new Map(
        navigation.index?.vertices.map((entry) => [
          entry.selector.source_vertex_id,
          entry.label,
        ]) ?? [],
      ),
    [navigation.index],
  );
  const tableLabels = useMemo(
    () =>
      new Map(
        tables.map((table) => [
          table.network_flow_table_id,
          table.display_name,
        ]),
      ),
    [tables],
  );
  const vertexTable = useRef<HTMLTableElement | null>(null);
  const edgeTable = useRef<HTMLTableElement | null>(null);
  const paged =
    allVertices.length > graphVertexRenderLimit ||
    allEdges.length > graphEdgeRenderLimit;
  return (
    <div style={listsStyle}>
      {paged ? (
        <div style={pagingBarStyle}>
          <span style={mutedTextStyle}>
            Large results are paged: at most {graphVertexRenderLimit} vertices
            and {graphEdgeRenderLimit} edges are mounted at once.
          </span>
          <ListPaging
            {...indexPaging({
              go: (page) =>
                onNavigate({ type: "page", kind: "vertices", page }),
              name: "Vertices",
              page: presentation.vertexPage,
              pageCount: Math.ceil(allVertices.length / graphVertexRenderLimit),
            })}
            focusList={() => vertexTable.current?.focus()}
            label="vertices navigation"
            style={boundedNavigationStyle}
          />
          <ListPaging
            {...indexPaging({
              go: (page) => onNavigate({ type: "page", kind: "edges", page }),
              name: "Edges",
              page: presentation.edgePage,
              pageCount: Math.ceil(allEdges.length / graphEdgeRenderLimit),
            })}
            focusList={() => edgeTable.current?.focus()}
            label="edges navigation"
            style={boundedNavigationStyle}
          />
        </div>
      ) : null}
      <div style={tableScrollStyle}>
        <h3 style={sectionTitleStyle}>Vertices</h3>
        <table
          ref={vertexTable}
          className={graphTableClassName}
          style={graphTableLayoutStyle}
          tabIndex={-1}
        >
          <thead>
            <tr>
              <th>Endpoint</th>
              <th>Query-wide flows</th>
              <th>Tables</th>
              <th>Select</th>
            </tr>
          </thead>
          <tbody>
            {presentation.vertices.map((entry) => {
              const vertex = entry.object;
              const selector = entry.selector;
              return (
                <tr
                  key={vertex.vertex_id}
                  data-testid={networkAnalysisVertexTestId(
                    selector.source_vertex_id,
                  )}
                >
                  <td className={dataTableTechnicalCellClassName}>
                    {graphScalar(vertex.properties.endpoint_value)}
                  </td>
                  <td className={dataTableTechnicalCellClassName}>
                    {graphScalar(vertex.properties.flow_row_count)}
                  </td>
                  <td className={dataTableTechnicalCellClassName}>
                    {graphTableList(
                      vertex.properties.contributing_table_ids,
                      tableLabels,
                    )}
                  </td>
                  <td>
                    <MenuItem
                      data-graph-selector-id={selector.source_vertex_id}
                      aria-label={`Select vertex ${entry.label}`}
                      aria-pressed={selectedVertex === vertex}
                      onClick={() => onNavigate({ type: "select", selector })}
                    >
                      Select vertex
                    </MenuItem>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
        <h3 style={sectionTitleStyle}>Edges</h3>
        <table
          ref={edgeTable}
          className={graphTableClassName}
          style={graphTableLayoutStyle}
          tabIndex={-1}
        >
          <thead>
            <tr>
              <th>First endpoint</th>
              <th>Second endpoint</th>
              <th>Direction</th>
              <th>Protocol</th>
              <th>
                {presentation.temporal ? "Bucket rows" : "Query-wide rows"}
              </th>
              <th>Select</th>
            </tr>
          </thead>
          <tbody>
            {presentation.edges.map((entry) => {
              const edge = entry.object;
              const edgeId = entry.selector.source_edge_id;
              return (
                <tr
                  key={edge.edge_id}
                  data-testid={networkAnalysisEdgeTestId(edgeId)}
                >
                  <td className={dataTableTechnicalCellClassName}>
                    {graphEndpointLabel(
                      edge.properties.src_endpoint_id,
                      endpointLabels,
                    )}
                  </td>
                  <td className={dataTableTechnicalCellClassName}>
                    {graphEndpointLabel(
                      edge.properties.dst_endpoint_id,
                      endpointLabels,
                    )}
                  </td>
                  <td className={dataTableTechnicalCellClassName}>
                    {graphScalar(edge.properties.direction_kind) === "unknown"
                      ? "Unknown"
                      : graphScalar(edge.properties.direction_kind) ===
                          "client_to_server"
                        ? "Client → server"
                        : "Source → destination"}
                  </td>
                  <td className={dataTableTechnicalCellClassName}>
                    {graphScalar(edge.properties.ip_protocol)}
                  </td>
                  <td className={dataTableTechnicalCellClassName}>
                    {graphScalar(edge.properties.flow_row_count)}
                  </td>
                  <td>
                    <MenuItem
                      data-graph-selector-id={entry.selector.source_edge_id}
                      aria-label={`Select edge ${entry.label}`}
                      aria-pressed={selectedEdge === edge}
                      onClick={() =>
                        onNavigate({
                          type: "select",
                          selector: entry.selector,
                        })
                      }
                    >
                      Select edge
                    </MenuItem>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function graphString(value: unknown): string | null {
  return typeof value === "string" && value !== "" ? value : null;
}

/** A scalar of a graph object's properties, as the lists show it. */
export function graphScalar(value: unknown): string {
  return typeof value === "string" || typeof value === "number"
    ? String(value)
    : "—";
}

function graphEndpointLabel(
  value: unknown,
  labels: ReadonlyMap<string, string>,
): string {
  const endpointId = graphString(value);
  return endpointId === null
    ? "—"
    : (labels.get(endpointId) ?? "Unavailable endpoint");
}

function graphTableList(
  value: unknown,
  labels: ReadonlyMap<string, string>,
): string {
  if (!Array.isArray(value)) return "—";
  return value
    .filter((item): item is string => typeof item === "string")
    .map((tableId) => labels.get(tableId) ?? "Unavailable table")
    .join(", ");
}

const listsStyle = {
  flex: "1 1 0",
  display: "flex",
  flexDirection: "column",
  minBlockSize: 0,
  minWidth: 0,
} satisfies CSSProperties;

const pagingBarStyle = {
  display: "flex",
  alignItems: "center",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
  padding: "var(--ct-spacing-xs) var(--ct-spacing-md)",
  borderBlockEnd: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-1)",
} satisfies CSSProperties;

const tableScrollStyle = {
  flex: "1 1 0",
  minBlockSize: 0,
  minWidth: 0,
  overflow: "auto",
  background: "var(--ct-colors-surface-1)",
} satisfies CSSProperties;

/** The shared table, with this panel's header that stays in view. */
export const graphTableClassName = `${dataTableClassName} network-flow-graph-table`;
/** The vertex and edge tables keep their columns readable, and scroll. */
const graphTableLayoutStyle = {
  minInlineSize: "48rem",
} satisfies CSSProperties;

const boundedNavigationStyle = {
  alignItems: "center",
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-xs)",
} satisfies CSSProperties;

const sectionTitleStyle = {
  background: "var(--ct-colors-surface-2)",
  borderBlockEnd: "var(--ct-border-hairline)",
  fontSize: "0.8125rem",
  margin: 0,
  padding: "var(--ct-spacing-xs) var(--ct-spacing-sm)",
} satisfies CSSProperties;

const mutedTextStyle = {
  color: "var(--ct-colors-ink-muted)",
} satisfies CSSProperties;
