import { networkAnalysisTestId } from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  lazy,
  Suspense,
  useCallback,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { Button, IconButton, MenuItem } from "../shared/controls/controls";
import { Icon } from "../shared/controls/icons";
import { countNoun } from "../shared/countNoun";
import { dataTableTechnicalCellClassName } from "../shared/dataTable";
import { useWorkbookSecondaryPanel } from "../shared/WorkbookRecoveryBoundary";
import { GraphDrawingPending } from "./graphDrawing/GraphDrawingPending";
import {
  type GraphDrawingLine,
  graphDrawingEdgeBound,
  graphDrawingLineKey,
  graphDrawingLineLabel,
  graphDrawingModel,
  graphDrawingOverBound,
  graphDrawingVertexBound,
} from "./graphDrawing/graphDrawingModel";
import type {
  GraphDrawingSession,
  GraphPresentation,
} from "./graphDrawing/graphDrawingSession";
import { graphDrawingSupported } from "./graphDrawing/graphDrawingSupport";
import {
  graphScalar,
  graphTableClassName,
  NetworkFlowExplorationLists,
} from "./NetworkFlowExplorationLists";
import {
  NetworkFlowQueryPagination,
  pageFailureFeedback,
} from "./NetworkFlowQueryPagination";
import { NetworkFlowContributorGrid } from "./NetworkFlowSemanticGrid";
import { ViewTabs } from "./NetworkFlowViewTabs";
import type {
  NetworkFlowContributor,
  NetworkFlowGraphSelector,
  NetworkFlowTable,
} from "./networkFlowClient";
import {
  type ExplorationAction,
  type ExplorationFocus,
  type ExplorationNavigation,
  explorationObjects,
  explorationPresentation,
  explorationSelectionId,
} from "./networkFlowExplorationNavigation";
import {
  networkFlowEdgeLinkCandidate,
  networkFlowVertexLinkCandidate,
} from "./networkFlowIndicatorLinkModel";
import type {
  NetworkFlowPageNavigation,
  NetworkFlowQueryLoadState,
} from "./useNetworkFlowPagedQuery";

// The drawing brings its library with it, so it is a module of its own that
// loads when a drawing is first shown.
const GraphDrawingSurface = lazy(
  () => import("./graphDrawing/GraphDrawingSurface"),
);

const presentationPanelId = "network-flow-graph-presentation-panel";
const presentationTabId = (presentation: GraphPresentation) =>
  `network-flow-graph-presentation-tab-${presentation}`;
const wholeNumber = (value: number) => value.toLocaleString("en-US");

export type ExplorationContributorPage = NetworkFlowPageNavigation & {
  readonly items: readonly NetworkFlowContributor[];
  readonly loadState: NetworkFlowQueryLoadState;
  readonly loadGenerationKey: string | number;
};
export function NetworkFlowExplorationPanel({
  navigation,
  contributorPage,
  status,
  tables,
  canLink,
  drawing,
  onNavigate: navigate,
  onRefreshGraph,
  onLinkEdge,
  onLinkVertex,
  isFocusCurrent,
}: {
  readonly navigation: ExplorationNavigation;
  readonly contributorPage: ExplorationContributorPage;
  readonly status: {
    readonly loadState: NetworkFlowQueryLoadState;
    readonly stale: boolean;
    readonly validationMessage: string | null;
  };
  readonly tables: readonly NetworkFlowTable[];
  readonly canLink: boolean;
  /** The panel's memory of its drawing, which outlives the panel. */
  readonly drawing: GraphDrawingSession;
  readonly onNavigate: (action: ExplorationAction) => void;
  readonly onRefreshGraph: () => void;
  readonly onLinkEdge: (
    fieldKey: "network_flow.endpoint_a_ip" | "network_flow.endpoint_b_ip",
  ) => void;
  readonly onLinkVertex: () => void;
  readonly isFocusCurrent: (focus: ExplorationFocus) => boolean;
}) {
  const [drawerAttached, setDrawerAttached] = useState(true);
  // The line whose edges the drawer lists. A line is no selector, so it is
  // this panel's own state, bound to the object set it was pressed in.
  const [pressedLine, setPressedLine] = useState<{
    readonly identity: string | null;
    readonly bucketIndex: number;
    readonly key: string;
  } | null>(null);
  // Why the current result's canvas is not drawing, when it is not.
  const [fault, setFault] = useState<{
    readonly identity: string | null;
    readonly kind: "stopped" | "unavailable";
  } | null>(null);
  const [attempt, setAttempt] = useState(0);
  const [selectionInView, setSelectionInView] = useState(true);
  const onNavigate = useCallback(
    (action: ExplorationAction) => {
      if (action.type === "select") setDrawerAttached(true);
      if (
        action.type === "select" ||
        action.type === "bucket" ||
        action.type === "close"
      )
        setPressedLine(null);
      navigate(action);
    },
    [navigate],
  );
  const graph = navigation.result;
  const presentation = explorationPresentation(navigation);
  const {
    loadState: graphLoadState,
    stale: graphStale,
    validationMessage,
  } = status;
  const contributorLoadState = contributorPage.loadState;
  const contributorLoadGenerationKey = contributorPage.loadGenerationKey;
  const contributorError = contributorPage.error;
  const contributors = contributorPage.items;
  const selectedVertex =
    navigation.selection?.kind === "vertex"
      ? (navigation.index?.vertexById.get(navigation.selection.source_vertex_id)
          ?.object ?? null)
      : null;
  const selectedEdgeEntry =
    navigation.selection && navigation.selection.kind !== "vertex"
      ? (navigation.index?.edgeById.get(navigation.selection.source_edge_id) ??
        null)
      : null;
  const selectedEdge = selectedEdgeEntry?.object ?? null;
  const selectedObject = selectedVertex ?? selectedEdge;
  const { bucketIndex, bucket: selectedBucket } = presentation;
  const timeBuckets = navigation.index?.buckets ?? [];
  const objects = explorationObjects(navigation);
  const model = useMemo(() => graphDrawingModel(objects), [objects]);
  const openLine: GraphDrawingLine | null =
    pressedLine !== null &&
    pressedLine.identity === navigation.identity &&
    pressedLine.bucketIndex === bucketIndex &&
    navigation.selection === null
      ? (model.lines.find((line) => line.key === pressedLine.key) ?? null)
      : null;
  const drawerOpen = (!!selectedObject || openLine !== null) && drawerAttached;

  const resultCounts = {
    vertices: graph?.graph_projection_result.vertices.length ?? 0,
    edges: graph?.graph_projection_result.edges.length ?? 0,
  };
  const overBound = graph !== null && graphDrawingOverBound(resultCounts);
  const supported = graphDrawingSupported();
  // The drawing is shown first where one can be shown (NF-REQ-054h).
  const shown: GraphPresentation =
    drawing.chosen ?? (supported && !overBound ? "drawing" : "lists");
  const currentFault =
    fault !== null && fault.identity === navigation.identity
      ? fault.kind
      : null;
  const emptySet =
    graph !== null &&
    objects.edges.length === 0 &&
    objects.vertices.length === 0;
  const selectedLineKey =
    openLine?.key ??
    (selectedEdgeEntry === null
      ? null
      : graphDrawingLineKey(selectedEdgeEntry));

  const root = useRef<HTMLElement | null>(null);
  // A stopped drawing keeps its region, out of sight; focus goes elsewhere.
  const drawingInSight = currentFault === null;
  const region = useRef<HTMLDivElement | null>(null);
  const centerSelection = useRef<(() => void) | null>(null);
  const focusContributors = useRef<(() => void) | null>(null);
  const ownsFocus = useRef(false);
  const coordinated = useWorkbookSecondaryPanel(drawerOpen, () =>
    setDrawerAttached(false),
  );
  /**
   * Where focus returns from the drawer (Design §13.1): the selected
   * semantic control of the shown presentation, which for the drawing is its
   * region; then the object-page navigation, the temporal navigation, and the
   * graph region.
   */
  const focusReturnTarget = useCallback(
    (selector: NetworkFlowGraphSelector | null): HTMLElement | null => {
      const container = root.current;
      if (!container?.isConnected) return null;
      return (
        (drawingInSight ? region.current : null) ??
        (selector === null
          ? null
          : container.querySelector<HTMLElement>(
              `[data-graph-selector-id="${explorationSelectionId(selector)}"]`,
            )) ??
        container.querySelector<HTMLElement>(
          `nav[aria-label="${selector?.kind === "vertex" ? "vertices" : "edges"} navigation"] button`,
        ) ??
        container.querySelector<HTMLElement>(
          'nav[aria-label="Time bucket navigation"] button',
        ) ??
        container
      );
    },
    [drawingInSight],
  );
  useLayoutEffect(() => {
    const intent = navigation.focus;
    if (intent === null || !isFocusCurrent(intent)) return;
    if (coordinated.current) {
      onNavigate({ type: "interact" });
      return;
    }
    const target = focusReturnTarget(intent.selector);
    if (target === null) return;
    onNavigate({ type: "interact" });
    target.focus();
  }, [
    navigation.focus,
    isFocusCurrent,
    onNavigate,
    coordinated,
    focusReturnTarget,
  ]);
  useLayoutEffect(() => {
    // A removed control has no mounted semantic realization. Only restore the
    // region if focus belonged here and no newer control received it.
    const container = root.current;
    if (
      navigation.active &&
      ownsFocus.current &&
      container?.isConnected &&
      container.ownerDocument.activeElement === container.ownerDocument.body
    ) {
      container.focus();
    }
  }, [navigation]);

  const pressVertex = (vertexId: string) => {
    const entry = objects.vertices.find(
      (vertex) => vertex.object.vertex_id === vertexId,
    );
    if (entry) onNavigate({ type: "select", selector: entry.selector });
  };
  const pressLine = (key: string) => {
    const line = model.lines.find((candidate) => candidate.key === key);
    const [only, ...others] = line?.edges ?? [];
    if (only === undefined) return;
    if (others.length === 0) {
      onNavigate({ type: "select", selector: only.selector });
      return;
    }
    // A line of several edges lists them; no object is selected meanwhile.
    onNavigate({ type: "select", selector: null });
    setPressedLine({ identity: navigation.identity, bucketIndex, key });
  };
  const closeDrawer = () => {
    if (openLine === null) {
      onNavigate({ type: "close" });
      return;
    }
    setPressedLine(null);
    focusReturnTarget(null)?.focus();
  };

  return (
    <section
      ref={root}
      tabIndex={-1}
      onFocusCapture={() => {
        ownsFocus.current = true;
      }}
      onBlurCapture={(event) => {
        if (
          event.relatedTarget &&
          !event.currentTarget.contains(event.relatedTarget)
        )
          ownsFocus.current = false;
      }}
      onPointerDownCapture={() => onNavigate({ type: "interact" })}
      onKeyDownCapture={() => onNavigate({ type: "interact" })}
      aria-label="Network Flow graph"
      data-testid={networkAnalysisTestId("graph-panel")}
      style={{
        ...graphLayoutStyle,
        gridTemplateColumns: drawerOpen
          ? "minmax(0, 1fr) min(45%, var(--ct-layout-inspectorDefaultWidth))"
          : "minmax(0, 1fr)",
      }}
    >
      <div style={graphMainStyle}>
        {validationMessage === null ? null : (
          <p className="network-flow-status" data-tone="error" role="alert">
            {validationMessage}
          </p>
        )}
        {selectedBucket === null ? null : (
          <nav
            aria-label="Time bucket navigation"
            style={boundedNavigationStyle}
          >
            <Button
              tone="secondary"
              disabled={bucketIndex === 0}
              onClick={() =>
                onNavigate({ type: "bucket", index: bucketIndex - 1 })
              }
            >
              Previous bucket
            </Button>
            <strong>
              Bucket {bucketIndex + 1} of {timeBuckets.length}
            </strong>
            <span>
              [{selectedBucket.start_utc}, {selectedBucket.end_utc}) ·{" "}
              {countNoun(
                selectedBucket.unique_vertex_count,
                "vertex",
                "vertices",
              )}{" "}
              · {countNoun(selectedBucket.edge_count, "edge", "edges")} ·{" "}
              {countNoun(selectedBucket.contributing_row_count, "row", "rows")}
            </span>
            <Button
              tone="secondary"
              disabled={bucketIndex + 1 >= timeBuckets.length}
              onClick={() =>
                onNavigate({ type: "bucket", index: bucketIndex + 1 })
              }
            >
              Next bucket
            </Button>
          </nav>
        )}
        <div style={graphSummaryStyle}>
          <ViewTabs
            label="Graph presentation"
            panelId={presentationPanelId}
            selected={shown}
            style={presentationTabsStyle}
            tabId={presentationTabId}
            tabs={[
              {
                value: "drawing",
                testId: networkAnalysisTestId("graph-presentation-drawing"),
                enabled: true,
                content: "Drawing",
              },
              {
                value: "lists",
                testId: networkAnalysisTestId("graph-presentation-lists"),
                enabled: true,
                content: "Lists",
              },
            ]}
            onSelect={(presentation) => {
              // Leaving a stopped drawing ends it; returning draws anew.
              setFault((current) =>
                current?.kind === "stopped" ? null : current,
              );
              drawing.choose(presentation);
            }}
          />
          <Icon id="graph" size={18} />
          <span>
            {graphLoadState === "loading"
              ? "Loading graph…"
              : graphStale
                ? "Graph sources changed. Recompute to continue."
                : graph
                  ? "Graph ready"
                  : graphLoadState === "error"
                    ? "Graph computation failed."
                    : "No graph"}
          </span>
          <span style={mutedTextStyle}>
            Query totals:{" "}
            {countNoun(graph?.source_table_refs.length ?? 0, "table", "tables")}{" "}
            · {countNoun(resultCounts.vertices, "vertex", "vertices")} ·{" "}
            {countNoun(resultCounts.edges, "edge", "edges")}
          </span>
          {graphStale || graphLoadState === "error" ? (
            <Button tone="secondary" onClick={onRefreshGraph}>
              <Icon id="refresh" size={14} />{" "}
              {graphStale ? "Recompute graph" : "Retry graph"}
            </Button>
          ) : null}
        </div>
        {emptySet ? (
          <p className="network-flow-status">
            {presentation.temporal
              ? "No flows start in this bucket."
              : "This graph has no matching flows."}
          </p>
        ) : null}
        {presentation.temporal ? (
          <p style={contextStyle}>
            Vertices shown occur in this bucket; vertex flow counts and
            contributors cover the full query.
          </p>
        ) : null}
        <div
          aria-labelledby={presentationTabId(shown)}
          id={presentationPanelId}
          role="tabpanel"
          style={presentationPanelStyle}
        >
          {shown === "lists" ? (
            <NetworkFlowExplorationLists
              navigation={navigation}
              tables={tables}
              selectedVertex={selectedVertex}
              selectedEdge={selectedEdge}
              onNavigate={onNavigate}
            />
          ) : graph === null ||
            navigation.index === null ||
            navigation.identity === null ||
            emptySet ? null : !supported || currentFault === "unavailable" ? (
            <p className="network-flow-status">
              This browser cannot draw the graph. Lists shows the same result.
            </p>
          ) : overBound ? (
            <p className="network-flow-status">
              This result has {wholeNumber(resultCounts.vertices)} vertices and{" "}
              {wholeNumber(resultCounts.edges)} edges. A drawing holds at most{" "}
              {wholeNumber(graphDrawingVertexBound)} vertices and{" "}
              {wholeNumber(graphDrawingEdgeBound)} edges. Lists shows the whole
              result.
            </p>
          ) : (
            <>
              {currentFault === "stopped" ? (
                <div className="network-flow-status" style={statementStyle}>
                  <span>The drawing stopped. Lists shows the same result.</span>
                  <Button
                    tone="secondary"
                    onClick={() => {
                      setFault(null);
                      setAttempt((current) => current + 1);
                    }}
                  >
                    Draw again
                  </Button>
                </div>
              ) : null}
              {/* A stopped drawing keeps its canvas out of sight: the browser
                  may restore its graphics context, and the drawing then
                  returns as it was. */}
              <div
                style={
                  currentFault === "stopped" ? withheldStyle : presentationStyle
                }
              >
                <Suspense
                  fallback={
                    <GraphDrawingPending
                      count={navigation.index.vertices.length}
                    />
                  }
                >
                  <GraphDrawingSurface
                    key={`${navigation.identity}:${attempt}`}
                    identity={navigation.identity}
                    result={navigation.index}
                    model={model}
                    memory={drawing.memory}
                    selectedVertex={selectedVertex?.vertex_id ?? null}
                    selectedLine={selectedLineKey}
                    description={`${countNoun(model.vertices.length, "vertex", "vertices")} and ${countNoun(objects.edges.length, "edge", "edges")} drawn. ${
                      openLine !== null
                        ? `Selected: line ${graphDrawingLineLabel(openLine)}. `
                        : presentation.selected
                          ? `Selected: ${selectedVertex ? "vertex" : "edge"} ${presentation.selected.label}. `
                          : ""
                    }Lists holds the same objects.`}
                    regionRef={region}
                    centerPort={centerSelection}
                    onPressVertex={pressVertex}
                    onPressLine={pressLine}
                    onSelectionInView={setSelectionInView}
                    onStopped={() =>
                      setFault({
                        identity: navigation.identity,
                        kind: "stopped",
                      })
                    }
                    onRestored={() => setFault(null)}
                    onUnavailable={() =>
                      setFault({
                        identity: navigation.identity,
                        kind: "unavailable",
                      })
                    }
                  />
                </Suspense>
              </div>
            </>
          )}
        </div>
      </div>
      {drawerOpen ? (
        <aside
          aria-label={
            openLine === null ? "Graph contributors" : "Edges of the line"
          }
          data-testid={networkAnalysisTestId("contributor-drawer")}
          style={{
            ...drawerStyle,
            gridTemplateRows:
              openLine === null
                ? "auto auto minmax(0, 1fr) auto"
                : "auto auto minmax(0, 1fr)",
          }}
          onKeyDown={(event) => {
            if (event.key !== "Escape") return;
            event.preventDefault();
            event.stopPropagation();
            closeDrawer();
          }}
        >
          <div style={drawerHeaderStyle}>
            <strong>
              {openLine === null
                ? `${selectedVertex ? "Vertex" : "Edge"} ${presentation.selected?.label ?? ""}`
                : `Line ${graphDrawingLineLabel(openLine)}`}
            </strong>
            <IconButton
              label={
                openLine === null
                  ? "Close graph contributors"
                  : "Close the line's edges"
              }
              data-testid={networkAnalysisTestId("contributor-close")}
              onClick={closeDrawer}
            >
              <Icon id="close" size={15} />
            </IconButton>
          </div>
          <div style={linkActionsStyle}>
            <p style={contextStyle}>
              {openLine !== null
                ? `This line stands for ${countNoun(openLine.edges.length, "edge", "edges")}. Select one to see its contributors.`
                : navigation.selection?.kind === "time_bucket_edge"
                  ? `Contributors in bucket [${navigation.selection.bucket_start_utc}, ${navigation.selection.bucket_end_utc}).`
                  : "Contributors across the full query range."}
            </p>
            {shown === "drawing" && !selectionInView ? (
              <div>
                <span>Selected object is outside the view. </span>
                <Button
                  tone="secondary"
                  onClick={() => centerSelection.current?.()}
                >
                  Center selected object
                </Button>
              </div>
            ) : null}
            {shown === "lists" && presentation.offPage ? (
              <div>
                <span>Selected object is off-page. </span>
                <Button
                  tone="secondary"
                  onClick={() => onNavigate({ type: "reveal" })}
                >
                  Reveal selected object
                </Button>
              </div>
            ) : null}
            {canLink &&
            graphLoadState === "ready" &&
            networkFlowVertexLinkCandidate(graph, selectedVertex) !== null ? (
              <Button tone="secondary" onClick={onLinkVertex}>
                <Icon id="link" size={15} />
                Link vertex
              </Button>
            ) : null}
            {(
              [
                "network_flow.endpoint_a_ip",
                "network_flow.endpoint_b_ip",
              ] as const
            ).map((fieldKey) =>
              canLink &&
              graphLoadState === "ready" &&
              networkFlowEdgeLinkCandidate({
                graph,
                edge: selectedEdge,
                fieldKey,
              }) !== null ? (
                <Button
                  tone="secondary"
                  key={fieldKey}
                  onClick={() => onLinkEdge(fieldKey)}
                >
                  <Icon id="link" size={15} />
                  {fieldKey === "network_flow.endpoint_a_ip"
                    ? "Link endpoint A"
                    : "Link endpoint B"}
                </Button>
              ) : null,
            )}
          </div>
          {openLine === null ? (
            <>
              <NetworkFlowContributorGrid
                contributors={contributors}
                error={contributorError}
                focusPort={focusContributors}
                loadGenerationKey={contributorLoadGenerationKey}
                loadState={contributorLoadState}
                tables={tables}
                onRetry={contributorPage.retry}
                pageFeedback={pageFailureFeedback(contributorPage)}
                semanticPageSelection
              />
              <NetworkFlowQueryPagination
                focusList={() => focusContributors.current?.()}
                page={contributorPage}
                onRefreshResource={onRefreshGraph}
              />
            </>
          ) : (
            <div style={lineEdgesStyle}>
              <table className={graphTableClassName}>
                <thead>
                  <tr>
                    <th>Edge</th>
                    <th>
                      {presentation.temporal
                        ? "Bucket rows"
                        : "Query-wide rows"}
                    </th>
                    <th>Select</th>
                  </tr>
                </thead>
                <tbody>
                  {openLine.edges.map((entry) => (
                    <tr key={entry.object.edge_id}>
                      <td className={dataTableTechnicalCellClassName}>
                        {entry.label}
                      </td>
                      <td className={dataTableTechnicalCellClassName}>
                        {graphScalar(entry.object.properties.flow_row_count)}
                      </td>
                      <td>
                        <MenuItem
                          aria-label={`Select edge ${entry.label}`}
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
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </aside>
      ) : null}
      <span
        aria-live="polite"
        data-testid={networkAnalysisTestId("graph-live-region")}
        style={visuallyHiddenStyle}
      >
        {openLine !== null
          ? `${countNoun(openLine.edges.length, "edge", "edges")} listed for the line ${graphDrawingLineLabel(openLine)}.`
          : navigation.notice ||
            (graphLoadState === "loading"
              ? "Loading Network Flow graph."
              : graphStale
                ? "Graph sources changed. Recompute to continue."
                : graphLoadState === "error"
                  ? "Graph computation failed."
                  : graph
                    ? "Network Flow graph ready. Select a vertex or edge to inspect contributors."
                    : "Network Flow graph unavailable.")}
      </span>
    </section>
  );
}

const graphLayoutStyle = {
  position: "relative",
  display: "grid",
  gridTemplateColumns: "minmax(0, 1fr)",
  blockSize: "100%",
  minBlockSize: "24rem",
  minWidth: 0,
} satisfies CSSProperties;

const graphMainStyle = {
  display: "flex",
  flexDirection: "column",
  overflow: "auto",
  minBlockSize: 0,
  minWidth: 0,
} satisfies CSSProperties;

const graphSummaryStyle = {
  display: "flex",
  alignItems: "center",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
  padding: "var(--ct-spacing-sm) var(--ct-spacing-md)",
  borderBlockEnd: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-1)",
} satisfies CSSProperties;

const presentationTabsStyle = {
  display: "flex",
  alignItems: "center",
  gap: "var(--ct-spacing-xs)",
} satisfies CSSProperties;

/**
 * The panel of the presentation tablist. A statement takes its own height
 * and a presentation fills the rest.
 */
const presentationPanelStyle = {
  flex: "1 0 12rem",
  display: "flex",
  flexDirection: "column",
  minBlockSize: 0,
  minWidth: 0,
  background: "var(--ct-colors-surface-1)",
} satisfies CSSProperties;

const presentationStyle = {
  flex: "1 1 0",
  display: "flex",
  flexDirection: "column",
  minBlockSize: 0,
  minWidth: 0,
} satisfies CSSProperties;

const withheldStyle = { display: "none" } satisfies CSSProperties;

const statementStyle = {
  display: "flex",
  alignItems: "center",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
} satisfies CSSProperties;

const boundedNavigationStyle = {
  alignItems: "center",
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-xs)",
} satisfies CSSProperties;

const drawerStyle = {
  minBlockSize: 0,
  minInlineSize: 0,
  overflow: "auto",
  display: "grid",
  borderInlineStart: "var(--ct-border-hairline)",
  background: "var(--ct-component-inspector-backgroundColor)",
  boxShadow: "var(--ct-elevation-drawer)",
  zIndex: 3,
} satisfies CSSProperties;

const drawerHeaderStyle = {
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
  gap: "var(--ct-spacing-sm)",
  padding: "var(--ct-spacing-sm)",
  borderBlockEnd: "var(--ct-border-hairline)",
} satisfies CSSProperties;

const linkActionsStyle = {
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-xs)",
  padding: "var(--ct-spacing-sm)",
  borderBlockEnd: "var(--ct-border-hairline)",
} satisfies CSSProperties;

const lineEdgesStyle = {
  minBlockSize: 0,
  minInlineSize: 0,
  overflow: "auto",
} satisfies CSSProperties;

const mutedTextStyle = {
  color: "var(--ct-colors-ink-muted)",
} satisfies CSSProperties;
const contextStyle = {
  margin: 0,
  padding: "var(--ct-spacing-xs)",
  overflowWrap: "anywhere",
  fontSize: "var(--ct-typography-metadata-fontSize)",
} satisfies CSSProperties;
const visuallyHiddenStyle = {
  blockSize: 1,
  clip: "rect(0 0 0 0)",
  clipPath: "inset(50%)",
  inlineSize: 1,
  overflow: "hidden",
  position: "absolute",
  whiteSpace: "nowrap",
} satisfies CSSProperties;
