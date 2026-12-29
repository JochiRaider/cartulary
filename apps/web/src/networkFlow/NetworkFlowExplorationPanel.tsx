import { networkAnalysisTestId } from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  useCallback,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { Button, IconButton } from "../shared/controls/controls";
import { Icon } from "../shared/controls/icons";
import { countNoun } from "../shared/countNoun";
import { useWorkbookSecondaryPanel } from "../shared/WorkbookRecoveryBoundary";
import {
  GraphDrawingFit,
  GraphPresentationPanel,
  GraphPresentationTabs,
  GraphSelectionOutsideView,
  useGraphPresentations,
} from "./graphDrawing/GraphPresentations";
import {
  type GraphDrawingLine,
  graphDrawingLineKey,
  graphDrawingLineLabel,
  graphDrawingModel,
} from "./graphDrawing/graphDrawingModel";
import type { GraphDrawingSession } from "./graphDrawing/graphDrawingSession";
import { NetworkFlowExplorationLists } from "./NetworkFlowExplorationLists";
import { NetworkFlowGraphLineEdges } from "./NetworkFlowGraphLineEdges";
import {
  NetworkFlowQueryPagination,
  pageFailureFeedback,
} from "./NetworkFlowQueryPagination";
import { NetworkFlowContributorGrid } from "./NetworkFlowSemanticGrid";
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
} from "./networkFlowExplorationNavigation";
import { graphSelectorId } from "./networkFlowGraphObjects";
import {
  networkFlowEdgeLinkCandidate,
  networkFlowVertexLinkCandidate,
} from "./networkFlowIndicatorLinkModel";
import type {
  NetworkFlowPageNavigation,
  NetworkFlowQueryLoadState,
} from "./useNetworkFlowPagedQuery";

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
  // this panel's own state. It is bound to the result it was pressed in,
  // which the workspace replaces, and cleared by the panel's own navigation.
  const [pressedLine, setPressedLine] = useState<{
    readonly identity: string | null;
    readonly key: string;
  } | null>(null);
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
    navigation.selection === null
      ? (model.lines.find((line) => line.key === pressedLine.key) ?? null)
      : null;
  const drawerOpen = (!!selectedObject || openLine !== null) && drawerAttached;

  const resultCounts = {
    vertices: graph?.graph_projection_result.vertices.length ?? 0,
    edges: graph?.graph_projection_result.edges.length ?? 0,
  };
  const presentations = useGraphPresentations({
    session: drawing,
    identity: navigation.identity,
    counts: resultCounts,
  });
  const { shown, region } = presentations;
  const emptySet =
    graph !== null &&
    objects.edges.length === 0 &&
    objects.vertices.length === 0;
  const drawable = graph !== null && navigation.index !== null && !emptySet;
  const selectedLineKey =
    openLine?.key ??
    (selectedEdgeEntry === null
      ? null
      : graphDrawingLineKey(selectedEdgeEntry));

  const root = useRef<HTMLElement | null>(null);
  // A stopped drawing keeps its region, out of sight; focus goes elsewhere.
  const drawingInSight = presentations.fault === null;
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
              `[data-graph-selector-id="${graphSelectorId(selector)}"]`,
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
    [drawingInSight, region],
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
          <GraphPresentationTabs presentations={presentations} />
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
          <GraphDrawingFit presentations={presentations} drawn={drawable} />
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
        <GraphPresentationPanel
          presentations={presentations}
          style={presentationPanelStyle}
          lists={
            <NetworkFlowExplorationLists
              navigation={navigation}
              tables={tables}
              selectedVertex={selectedVertex}
              selectedEdge={selectedEdge}
              onNavigate={onNavigate}
            />
          }
          drawing={
            !drawable || navigation.index === null
              ? null
              : {
                  index: navigation.index,
                  model,
                  selectedVertex: selectedVertex?.vertex_id ?? null,
                  selectedLine: selectedLineKey,
                  selected:
                    openLine !== null
                      ? `line ${graphDrawingLineLabel(openLine)}`
                      : presentation.selected
                        ? `${selectedVertex ? "vertex" : "edge"} ${presentation.selected.label}`
                        : null,
                  onSelect: (selector) =>
                    onNavigate({ type: "select", selector }),
                  onOpenLine: (line) => {
                    // No object is selected while a line's edges are listed.
                    onNavigate({ type: "select", selector: null });
                    setPressedLine({
                      identity: navigation.identity,
                      key: line.key,
                    });
                  },
                }
          }
        />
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
            <GraphSelectionOutsideView presentations={presentations} />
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
            <NetworkFlowGraphLineEdges
              line={openLine}
              temporal={presentation.temporal}
              onSelect={(selector) => onNavigate({ type: "select", selector })}
            />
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

// Design §13.1: the panel fills the work area, at whatever block size the
// rows above the work area leave it, and the drawer has the panel's whole
// block size beside the presentations.
const graphLayoutStyle = {
  position: "relative",
  display: "grid",
  gridTemplateColumns: "minmax(0, 1fr)",
  gridTemplateRows: "minmax(0, 1fr)",
  blockSize: "100%",
  minBlockSize: 0,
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

/**
 * The panel of the presentation tablist. A statement takes its own height
 * and a presentation fills the rest, beside the contributor drawer: the
 * block size that the rows above it leave, with no least of its own.
 */
const presentationPanelStyle = {
  flex: "1 1 0",
  display: "flex",
  flexDirection: "column",
  minBlockSize: 0,
  minWidth: 0,
  background: "var(--ct-colors-surface-1)",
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
