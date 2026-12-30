import {
  networkAnalysisSavedGraphEdgeTestId,
  networkAnalysisSavedGraphTestId,
  networkAnalysisSavedGraphVertexTestId,
  networkAnalysisTestId,
} from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  type RefObject,
  useCallback,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { normalizeSavedGraphDisplayName } from "../services/networkFlowContractAdapter";
import { Button, MenuItem, TextField } from "../shared/controls/controls";
import { countNoun } from "../shared/countNoun";
import { indexPaging, ListPaging } from "../shared/ListPaging";
import {
  GraphAnnouncement,
  GraphDrawingFit,
  GraphPresentationPanel,
  GraphPresentationTabs,
  GraphSelectionContext,
  useGraphPresentations,
} from "./graphDrawing/GraphPresentations";
import {
  graphDrawingLineKey,
  graphDrawingLineLabel,
  graphDrawingModel,
} from "./graphDrawing/graphDrawingModel";
import type { GraphDrawingSession } from "./graphDrawing/graphDrawingSession";
import {
  NetworkFlowActionGroup,
  NetworkFlowField,
} from "./NetworkFlowControls";
import { NetworkFlowGraphLineEdges } from "./NetworkFlowGraphLineEdges";
import type {
  NetworkFlowGraphResult,
  NetworkFlowGraphSelector,
  NetworkFlowTable,
} from "./networkFlowClient";
import {
  explorationEdgeLimit as edgePageSize,
  explorationObjects,
  explorationPresentation,
  explorationVertexLimit as vertexPageSize,
} from "./networkFlowExplorationNavigation";
import {
  graphSelectedEdge,
  graphSelectedVertex,
  graphSelectorId,
} from "./networkFlowGraphObjects";
import type { SavedGraphObservation } from "./savedGraphObservation";
import { savedGraphOperationGraphId } from "./savedGraphOperation";
import { useNetworkFlowModalFocus } from "./useNetworkFlowModalFocus";
import type { useNetworkFlowSavedGraphController } from "./useNetworkFlowSavedGraphController";

export type NetworkFlowSavedGraphPanelController = ReturnType<
  typeof useNetworkFlowSavedGraphController
>;
export function NetworkFlowSavedGraphPanel({
  canCreate,
  canRetire,
  controller,
  currentGraph,
  drawing,
  tables,
}: {
  readonly canCreate: boolean;
  readonly canRetire: boolean;
  readonly controller: NetworkFlowSavedGraphPanelController;
  readonly currentGraph: NetworkFlowGraphResult | null;
  /** The viewer's memory of its drawing, which outlives the viewer. */
  readonly drawing: GraphDrawingSession;
  readonly tables: readonly NetworkFlowTable[];
}) {
  // The result moves between its buckets and list pages, and holds its
  // selection, by the rules of unsaved exploration (Design §13.1).
  const { navigate, view } = controller;
  const bindingWithdrawn =
    controller.selectedGraph?.selected_result_binding != null &&
    controller.identity === null;
  const selectedObservation = controller.selectedGraph?.latest_job_id
    ? controller.observations[controller.selectedGraph.latest_job_id]
    : undefined;
  const statusMessage = savedGraphStatusMessage(
    controller.selectedGraph,
    selectedObservation,
    bindingWithdrawn,
  );
  // One sentence or two in one text: an element inside the line would have
  // a box of its own that runs past the place where the line is cut.
  const resultState =
    controller.selectedGraph?.selected_result_binding != null &&
    selectedObservation?.state === "observing" &&
    selectedObservation.job?.status !== "succeeded"
      ? `${statusMessage} ${retainedWhileBuildingNote}`
      : statusMessage;
  const contributorGroups = useMemo(() => {
    const groups = new Map<
      string,
      (typeof controller.contributors)[number][]
    >();
    for (const contributor of controller.contributors) {
      const id = contributor.row_ref.network_flow_table_id;
      const group = groups.get(id) ?? [];
      group.push(contributor);
      groups.set(id, group);
    }
    return [...groups.entries()];
  }, [controller.contributors]);
  const root = useRef<HTMLElement | null>(null);
  const reloadRef = useRef<HTMLButtonElement | null>(null);
  const vertexList = useRef<HTMLUListElement | null>(null);
  const edgeList = useRef<HTMLUListElement | null>(null);
  const contributorList = useRef<HTMLDivElement | null>(null);
  const contributorsBusy =
    controller.contributorState === "loading" ||
    controller.contributorState === "refreshing";
  const { index, selection } = view;
  const result = view.result?.graph_projection_result ?? null;
  const timeBuckets = index?.buckets ?? [];
  const presentation = explorationPresentation(view);
  const { bucketIndex, bucket: selectedBucket } = presentation;
  // The lists and the drawing read the result through one index, so both
  // hold the same objects (NF-REQ-054h).
  const objects = explorationObjects(view);
  const { vertices, edges } = objects;
  const model = useMemo(() => graphDrawingModel(objects), [objects]);
  const emptySet = result !== null && vertices.length + edges.length === 0;
  const presentations = useGraphPresentations({
    session: drawing,
    identity: controller.identity,
    counts: {
      vertices: result?.vertices.length ?? 0,
      edges: result?.edges.length ?? 0,
    },
  });
  const selectedVertex = graphSelectedVertex(index, selection);
  const selectedEdge = graphSelectedEdge(index, selection);
  // The line whose edges the drawer lists. A line is no selector, so it is
  // this viewer's own state, bound to the result it was pressed in.
  const [pressedLine, setPressedLine] = useState<{
    readonly identity: string | null;
    readonly key: string;
  } | null>(null);
  const openLine =
    pressedLine !== null &&
    pressedLine.identity === controller.identity &&
    selection === null
      ? (model.lines.find((line) => line.key === pressedLine.key) ?? null)
      : null;
  const drawerShown = selection !== null || openLine !== null;
  const select = (selector: NetworkFlowGraphSelector) => {
    setPressedLine(null);
    void navigate({ type: "select", selector });
  };
  const setBucket = (bucket: number) => {
    setPressedLine(null);
    void navigate({ type: "bucket", index: bucket });
  };
  // A stopped drawing keeps its region, out of sight; focus goes elsewhere.
  const drawingInSight = presentations.fault === null;
  const drawingRegion = presentations.region;
  /**
   * Where focus returns from the drawer (Design §13.1): the selected
   * semantic control of the shown presentation, which for the drawing is its
   * region; then the object-page navigation, the temporal navigation, and
   * the saved graphs' own Reload.
   */
  const focusReturnTarget = useCallback(
    (selector: NetworkFlowGraphSelector | null): HTMLElement | null => {
      const container = root.current;
      if (!container?.isConnected) return null;
      return (
        (drawingInSight ? drawingRegion.current : null) ??
        (selector === null
          ? null
          : container.querySelector<HTMLElement>(
              `[data-graph-selector-id="${graphSelectorId(selector)}"]`,
            )) ??
        container.querySelector<HTMLElement>(
          `nav[aria-label="${selector?.kind === "vertex" ? "vertices" : "edges"} navigation"] button`,
        ) ??
        container.querySelector<HTMLElement>(
          'nav[aria-label="Saved graph time bucket navigation"] button',
        ) ??
        reloadRef.current
      );
    },
    [drawingInSight, drawingRegion],
  );
  // Closing the drawer and revealing the selection ask for focus. The change
  // they made is on the page when this runs, and the request ends with it.
  // Closing ends the selection and leaves the lists where they are scrolled;
  // revealing keeps it and brings its control into view.
  const focusRequest = view.focus;
  useLayoutEffect(() => {
    if (focusRequest === null) return;
    void navigate({ type: "interact" });
    focusReturnTarget(focusRequest.selector)?.focus({
      preventScroll: selection === null,
    });
  }, [focusRequest, focusReturnTarget, navigate, selection]);
  const closeDrawer = () => {
    if (openLine === null) {
      void navigate({ type: "close" });
      return;
    }
    setPressedLine(null);
    focusReturnTarget(null)?.focus({ preventScroll: true });
  };

  return (
    <section
      ref={root}
      aria-label="Saved Network Flow graphs"
      data-testid={networkAnalysisTestId("saved-graphs")}
      style={{
        ...viewerStyle,
        gridTemplateColumns: drawerShown
          ? `${listColumn} minmax(0, 1fr) ${drawerColumn}`
          : `${listColumn} minmax(0, 1fr)`,
      }}
    >
      <nav
        aria-label="Saved graphs"
        className="network-flow-saved-list"
        style={listColumnStyle}
      >
        <div style={listHeaderStyle}>
          <h3 style={titleStyle}>Saved graphs</h3>
          <Button
            tone="secondary"
            ref={reloadRef}
            disabled={controller.listState === "loading"}
            pending={controller.listState === "loading"}
            onClick={() => {
              void controller.loadGraphs();
            }}
          >
            Reload
          </Button>
        </div>
        {canCreate ? (
          <Button
            tone="primary"
            data-testid={networkAnalysisTestId("saved-graph-create")}
            disabled={currentGraph === null || controller.mutationPending}
            pending={controller.mutationPending}
            onClick={() =>
              controller.openAction(
                "create",
                currentGraph?.semantic_query ?? null,
              )
            }
          >
            Save current graph
          </Button>
        ) : null}
        <strong>{controller.graphs.length} saved</strong>
        {controller.listState === "loading" ? (
          <p role="status" style={statementStyle}>
            Loading saved graphs…
          </p>
        ) : null}
        {controller.listError ? (
          <p role="alert" style={statementStyle}>
            {controller.listError.message}
          </p>
        ) : null}
        {controller.graphs.length === 0 ? (
          controller.listState === "ready" ? (
            <p style={statementStyle}>No saved graphs yet.</p>
          ) : null
        ) : (
          <div>
            <ul style={plainListStyle}>
              {controller.graphs.map((graph) => (
                <li key={graph.graph_view_id}>
                  <MenuItem
                    aria-current={
                      controller.selectedGraphViewId === graph.graph_view_id
                        ? "true"
                        : undefined
                    }
                    className="network-flow-list-action"
                    data-testid={networkAnalysisSavedGraphTestId(
                      graph.graph_view_id,
                    )}
                    onClick={() =>
                      controller.selectGraphView(graph.graph_view_id)
                    }
                  >
                    <span className="network-flow-truncate">
                      {graph.display_name}
                    </span>
                    <small>
                      {graph.latest_job_id
                        ? (controller.observations[
                            graph.latest_job_id
                          ]?.job?.status.replaceAll("_", " ") ??
                          "Status not read yet")
                        : graph.selected_result_binding !== null
                          ? "Selected result"
                          : graph.last_failure_code
                            ? "Source unavailable"
                            : "No result"}
                    </small>
                  </MenuItem>
                </li>
              ))}
            </ul>
          </div>
        )}
        {/* What the saved graphs' operations report stands with the list, so
            that it takes no room from the result. */}
        {controller.notice ? (
          <p
            aria-live="polite"
            className="network-flow-status"
            role="status"
            style={noticeStyle}
          >
            {controller.notice}
          </p>
        ) : null}
        <SavedGraphOtherJobs controller={controller} />
        {controller.operation?.phase === "acknowledged" ? (
          <SavedGraphAcknowledgement controller={controller} />
        ) : null}
        {controller.operation !== null &&
        !controller.dialogOpen &&
        controller.operation.phase !== "acknowledged" ? (
          <div role="status" style={noticeStyle}>
            <p style={statementStyle}>
              {controller.operation.intent.kind} ·{" "}
              {controller.operation.intent.target?.display_name ??
                controller.operation.draft}
              : {controller.operation.phase.replaceAll("_", " ")}. Closing a
              dialog does not cancel server work.
            </p>
            <Button tone="secondary" onClick={controller.reopenOperation}>
              Review saved graph operation
            </Button>
          </div>
        ) : null}
        <p style={listNoteStyle}>
          A result does not change. Refreshing a saved graph builds a new
          result.
        </p>
      </nav>

      <div style={resultColumnStyle}>
        <GraphAnnouncement line={openLine}>{view.notice}</GraphAnnouncement>
        {controller.selectedGraph === null ? (
          <div style={emptyStyle}>
            <strong>
              {controller.listState === "loading" ||
              controller.listState === "idle"
                ? "Loading saved graphs…"
                : controller.listError
                  ? "Saved graphs are unavailable. Reload to review current access."
                  : "Select or create a saved graph."}
            </strong>
            <span>
              Unsaved exploration remains available in the current graph view.
            </span>
          </div>
        ) : (
          <>
            <header style={resultHeaderStyle}>
              <div style={resultTitleStyle}>
                <h4
                  className="network-flow-truncate"
                  data-testid={networkAnalysisTestId("saved-graph-heading")}
                  style={resultNameStyle}
                  title={controller.selectedGraph.display_name}
                >
                  {controller.selectedGraph.display_name}
                </h4>
                <p
                  aria-live="polite"
                  className="network-flow-truncate"
                  style={resultStateStyle}
                  title={resultState}
                >
                  {resultState}
                </p>
              </div>
              <NetworkFlowActionGroup>
                {canCreate ? (
                  <>
                    <Button
                      tone="secondary"
                      disabled={controller.mutationPending}
                      onClick={() => controller.openAction("rename")}
                    >
                      Rename
                    </Button>
                    <Button
                      tone="secondary"
                      disabled={controller.mutationPending}
                      onClick={() => controller.openAction("refresh")}
                    >
                      Refresh
                    </Button>
                  </>
                ) : null}
                {canRetire ? (
                  <Button
                    tone="danger"
                    disabled={controller.mutationPending}
                    onClick={() => controller.openAction("retire")}
                  >
                    Retire
                  </Button>
                ) : null}
              </NetworkFlowActionGroup>
            </header>

            {selectedObservation?.state === "paused" ? (
              <p role="status" style={pausedStyle}>
                {selectedObservation.message}{" "}
                <Button
                  size="compact"
                  tone="secondary"
                  onClick={() => controller.resumeObservation()}
                >
                  Resume updates
                </Button>
              </p>
            ) : null}
            {controller.resultError || bindingWithdrawn ? (
              <div role="alert" style={noticeStyle}>
                <p>
                  {controller.resultError?.message ??
                    controller.contributorError?.message ??
                    "Access to this result was withdrawn. Reload the saved graph to see its current result."}
                </p>
                <Button
                  tone="secondary"
                  onClick={() => void controller.loadResult()}
                >
                  {controller.identity === null
                    ? "Reload saved graph"
                    : "Retry result"}
                </Button>
              </div>
            ) : null}
            {result === null && controller.resultState === "loading" ? (
              <p role="status" style={statementStyle}>
                Loading graph result…
              </p>
            ) : result === null ? (
              <div style={emptyStyle}>
                <strong>
                  {bindingWithdrawn
                    ? "Result access requires review."
                    : controller.resultError
                      ? "The result could not be loaded."
                      : controller.selectedGraph.last_failure_code !== null ||
                          selectedObservation?.job?.status === "failed"
                        ? "The graph could not be built; it has no result."
                        : "No result yet."}
                </strong>
                <span>
                  {bindingWithdrawn || controller.resultError
                    ? "Use the recovery action above to read the authorized result."
                    : controller.selectedGraph.last_failure_code !== null
                      ? `The last attempt failed${controller.selectedGraph.last_failure_code ? ` (${controller.selectedGraph.last_failure_code})` : ""}. Refresh to retry.`
                      : "The result appears when the graph has been built."}
                </span>
              </div>
            ) : (
              <div
                data-testid={networkAnalysisTestId("saved-graph-result")}
                data-graph-view-id={result.graph_view_id}
                data-projection-result-id={result.projection_result_id}
                style={resultBodyStyle}
              >
                <div style={presentationBarStyle}>
                  <GraphPresentationTabs presentations={presentations} />
                  <p style={summaryStyle}>
                    Result · {countNoun(vertices.length, "vertex", "vertices")}{" "}
                    · {countNoun(edges.length, "edge", "edges")}
                  </p>
                  <GraphDrawingFit
                    presentations={presentations}
                    drawn={index !== null && !emptySet}
                  />
                </div>
                {selectedBucket === null ? null : (
                  <nav
                    aria-label="Saved graph time bucket navigation"
                    style={pagingRowStyle}
                  >
                    <Button
                      tone="secondary"
                      disabled={bucketIndex === 0}
                      onClick={() => setBucket(bucketIndex - 1)}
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
                      · {countNoun(selectedBucket.edge_count, "edge", "edges")}{" "}
                      ·{" "}
                      {countNoun(
                        selectedBucket.contributing_row_count,
                        "row",
                        "rows",
                      )}
                    </span>
                    <Button
                      tone="secondary"
                      disabled={bucketIndex + 1 >= timeBuckets.length}
                      onClick={() => setBucket(bucketIndex + 1)}
                    >
                      Next bucket
                    </Button>
                  </nav>
                )}
                {emptySet ? (
                  <p className="network-flow-status">
                    {presentation.temporal
                      ? "No flows start in this bucket."
                      : "This graph has no matching flows."}
                  </p>
                ) : null}
                <GraphPresentationPanel
                  presentations={presentations}
                  style={presentationPanelStyle}
                  lists={
                    <div style={listsScrollStyle}>
                      {vertices.length > vertexPageSize ||
                      edges.length > edgePageSize ? (
                        <p style={mutedStyle}>
                          Large results are paged: at most {vertexPageSize}{" "}
                          vertices and {edgePageSize} edges are mounted at once.
                        </p>
                      ) : null}
                      {/* The list's name stays; its paging is drawn beside
                            it only while there is another page (Design
                            §12.8). */}
                      <div style={pagerStyle}>
                        <strong>vertices</strong>
                        <ListPaging
                          {...indexPaging({
                            go: (page) =>
                              void navigate({
                                type: "page",
                                kind: "vertices",
                                page,
                              }),
                            page: presentation.vertexPage,
                            pageCount: Math.ceil(
                              vertices.length / vertexPageSize,
                            ),
                          })}
                          focusList={() => vertexList.current?.focus()}
                          label="vertices navigation"
                          style={pagingRowStyle}
                        />
                      </div>
                      <ul
                        ref={vertexList}
                        aria-label="Saved graph vertices"
                        className="network-flow-object-list"
                        style={objectListStyle}
                        tabIndex={-1}
                      >
                        {presentation.vertices.map((vertex) => (
                          <li
                            data-testid={networkAnalysisSavedGraphVertexTestId(
                              vertex.object.vertex_id,
                            )}
                            key={vertex.object.vertex_id}
                          >
                            <SavedObjectEntry
                              label={vertex.label}
                              selected={vertex === selectedVertex}
                              selector={vertex.selector}
                              onSelect={select}
                            />
                          </li>
                        ))}
                      </ul>
                      <div style={pagerStyle}>
                        <strong>edges</strong>
                        <ListPaging
                          {...indexPaging({
                            go: (page) =>
                              void navigate({
                                type: "page",
                                kind: "edges",
                                page,
                              }),
                            page: presentation.edgePage,
                            pageCount: Math.ceil(edges.length / edgePageSize),
                          })}
                          focusList={() => edgeList.current?.focus()}
                          label="edges navigation"
                          style={pagingRowStyle}
                        />
                      </div>
                      <ul
                        ref={edgeList}
                        aria-label="Saved graph edges"
                        className="network-flow-object-list"
                        style={edgeListStyle}
                        tabIndex={-1}
                      >
                        {presentation.edges.map((edge) => (
                          <li
                            data-testid={networkAnalysisSavedGraphEdgeTestId(
                              edge.object.edge_id,
                            )}
                            key={edge.object.edge_id}
                          >
                            <SavedObjectEntry
                              label={edge.label}
                              selected={edge === selectedEdge}
                              selector={edge.selector}
                              onSelect={select}
                            />
                          </li>
                        ))}
                      </ul>
                    </div>
                  }
                  drawing={
                    index === null || emptySet
                      ? null
                      : {
                          index,
                          model,
                          selectedVertex:
                            selectedVertex?.object.vertex_id ?? null,
                          selectedLine:
                            openLine?.key ??
                            (selectedEdge === null
                              ? null
                              : graphDrawingLineKey(selectedEdge)),
                          selected:
                            openLine !== null
                              ? `line ${graphDrawingLineLabel(openLine)}`
                              : selectedVertex !== null
                                ? `vertex ${selectedVertex.label}`
                                : selectedEdge !== null
                                  ? `edge ${selectedEdge.label}`
                                  : null,
                          onSelect: select,
                          onOpenLine: (line) => {
                            // No object is selected while a line's edges
                            // are listed.
                            void navigate({ type: "select", selector: null });
                            setPressedLine({
                              identity: controller.identity,
                              key: line.key,
                            });
                          },
                        }
                  }
                />
              </div>
            )}
          </>
        )}
      </div>

      {drawerShown ? (
        <aside
          aria-label={
            openLine === null ? "Saved graph contributors" : "Edges of the line"
          }
          data-testid={networkAnalysisTestId("saved-graph-contributors")}
          style={drawerStyle}
          onKeyDown={(event) => {
            if (event.key === "Escape") {
              event.preventDefault();
              event.stopPropagation();
              closeDrawer();
            }
          }}
        >
          <header style={drawerHeaderStyle}>
            <strong style={drawerTitleStyle}>
              {openLine === null
                ? `${selectedVertex === null ? "Edge" : "Vertex"} ${presentation.selected?.label ?? ""}`
                : `Line ${graphDrawingLineLabel(openLine)}`}
            </strong>
            <Button tone="secondary" onClick={closeDrawer}>
              Close
            </Button>
          </header>
          <GraphSelectionContext
            presentations={presentations}
            line={openLine}
            selection={selection}
            offPage={presentation.offPage}
            onReveal={() => void navigate({ type: "reveal" })}
          />
          {openLine !== null ? (
            <NetworkFlowGraphLineEdges
              line={openLine}
              temporal={presentation.temporal}
              onSelect={select}
            />
          ) : (
            <>
              {controller.contributorState === "loading" ? (
                <p role="status" style={statementStyle}>
                  Loading contributors…
                </p>
              ) : controller.contributors.length === 0 &&
                controller.contributorState !== "error" ? (
                <p style={statementStyle}>No contributors were returned.</p>
              ) : (
                <div ref={contributorList} tabIndex={-1}>
                  {contributorGroups.map(([id, contributors]) => (
                    <section
                      key={id}
                      aria-label={`Contributors from ${tables.find((table) => table.network_flow_table_id === id)?.display_name ?? shortIdentity(id)}`}
                    >
                      <h4>
                        {tables.find(
                          (table) => table.network_flow_table_id === id,
                        )?.display_name ?? `Table ${shortIdentity(id)}`}
                      </h4>
                      <ol>
                        {contributors.map((contributor) => (
                          <li key={contributor.row_ref.network_flow_row_id}>
                            Row {contributor.row_ref.source_row_number} · table{" "}
                            {shortIdentity(id)}
                          </li>
                        ))}
                      </ol>
                    </section>
                  ))}
                </div>
              )}
              {controller.contributorError ? (
                <p role="alert" style={statementStyle}>
                  {controller.contributorError.message}
                </p>
              ) : null}
              <ListPaging
                focusList={() => contributorList.current?.focus()}
                label="Contributor pages"
                next={{
                  available:
                    controller.nextContributorCursor !== null &&
                    !contributorsBusy,
                  go: () => void controller.loadContributors(true),
                }}
                paged={
                  controller.contributorPage > 0 ||
                  controller.nextContributorCursor !== null
                }
                position={`Page ${controller.contributorPage + 1}`}
                style={pagingRowStyle}
              >
                <Button
                  tone="secondary"
                  disabled={contributorsBusy}
                  onClick={() => void controller.loadContributors()}
                >
                  Restart contributors
                </Button>
              </ListPaging>
            </>
          )}
        </aside>
      ) : null}

      {controller.dialogOpen && controller.operation !== null ? (
        <SavedGraphDialog
          controller={controller}
          currentGraph={currentGraph}
          fallbackFocusRef={reloadRef}
        />
      ) : null}
    </section>
  );
}

function SavedGraphOtherJobs({
  controller,
}: {
  readonly controller: NetworkFlowSavedGraphPanelController;
}) {
  const receipt = controller.operation?.receipt;
  const operationJob =
    receipt?.kind === "accepted" ? receipt.value.job.job_id : null;
  const otherJobs = Object.values(controller.observations).filter(
    (observation) =>
      observation.target.jobId !== operationJob &&
      observation.target.jobId !== controller.selectedGraph?.latest_job_id,
  );
  if (otherJobs.length === 0) return null;
  return (
    <section aria-label="Saved graph job recovery" style={noticeStyle}>
      {otherJobs.map((observation) => {
        const graphId = observation.target.graphId;
        const name =
          controller.graphs.find((graph) => graph.graph_view_id === graphId)
            ?.display_name ?? shortIdentity(graphId);
        return (
          <div key={observation.target.jobId}>
            <p role="status">
              {name} · {shortIdentity(observation.target.jobId)}:{" "}
              {observation.message ??
                (observation.job
                  ? `Build ${observation.job.status.replaceAll("_", " ")}.`
                  : "Build status not loaded yet.")}
            </p>
            {controller.declarationErrors[graphId] ? (
              <p role="alert">
                {controller.declarationErrors[graphId]?.message}
              </p>
            ) : null}
            <NetworkFlowActionGroup>
              <Button
                tone="secondary"
                disabled={observation.state !== "paused"}
                onClick={() =>
                  controller.resumeObservation(observation.target.jobId)
                }
              >
                Resume updates for {name}
              </Button>
              <Button
                tone="secondary"
                onClick={() => void controller.reloadGraph(graphId)}
              >
                Reload graph {name}
              </Button>
            </NetworkFlowActionGroup>
          </div>
        );
      })}
    </section>
  );
}

function SavedGraphAcknowledgement({
  controller,
}: {
  readonly controller: NetworkFlowSavedGraphPanelController;
}) {
  const operation = controller.operation;
  if (
    operation?.phase !== "acknowledged" ||
    operation.receipt.kind === "retired"
  )
    return null;
  const graphId = savedGraphOperationGraphId(operation);
  const graph =
    operation.receipt.kind === "accepted"
      ? operation.receipt.value.graph_view
      : operation.receipt.value;
  const job =
    operation.receipt.kind === "accepted" ? operation.receipt.value.job : null;
  const observation =
    job === null ? undefined : controller.observations[job.job_id];
  const error =
    graphId === null ? undefined : controller.declarationErrors[graphId];
  return (
    <section
      aria-label="Saved graph operation"
      className="network-flow-status"
      style={noticeStyle}
    >
      <p role="status">
        {graph.display_name} ·{" "}
        {operation.intent.kind === "create"
          ? "Created"
          : operation.intent.kind === "refresh"
            ? "Refresh accepted"
            : "Renamed"}
        .{job ? " Its result is built separately." : ""}
      </p>
      {error ? <p role="alert">{error.message}</p> : null}
      {observation?.state === "paused" ? (
        <p role="status">{observation.message}</p>
      ) : null}
      <NetworkFlowActionGroup>
        <Button
          tone="secondary"
          onClick={() => void controller.reloadOperationGraph()}
        >
          Reload operation graph
        </Button>
        {job !== null && observation?.state !== "terminal" ? (
          <Button
            tone="secondary"
            disabled={observation?.state === "observing"}
            onClick={controller.resumeOperationObservation}
          >
            Resume updates
          </Button>
        ) : null}
      </NetworkFlowActionGroup>
    </section>
  );
}

function savedGraphStatusMessage(
  graph: NetworkFlowSavedGraphPanelController["selectedGraph"],
  observation: SavedGraphObservation | undefined,
  bindingWithdrawn: boolean,
): string {
  if (graph === null) return "";
  if (bindingWithdrawn)
    return "The selected result is unavailable until the saved graph is checked again.";
  const retained = graph.selected_result_binding !== null;
  if (observation?.job?.status === "failed" || graph.last_failure_code !== null)
    return retained
      ? "Refresh failed; the last successful result remains available."
      : "The graph could not be built; it has no result.";
  if (observation?.job?.status === "cancel_requested")
    return retained
      ? "Refresh cancellation requested; server work may continue. The last successful result remains available."
      : "Cancellation requested; the build may still finish.";
  if (observation?.job?.status === "canceled")
    return retained
      ? "Refresh was canceled; the last successful result remains available."
      : "The build was canceled.";
  if (observation?.job?.status === "succeeded")
    return retained
      ? "Graph built."
      : "The graph was built. Reload the saved graph to see its result.";
  if (observation?.job?.status === "running") return "Building the graph…";
  if (observation?.job?.status === "queued") return "Waiting to build.";
  return retained
    ? "Showing the selected result. The build status is reported separately."
    : "No result yet. The graph has been requested but not built.";
}

function SavedGraphDialog({
  controller,
  currentGraph,
  fallbackFocusRef,
}: {
  readonly controller: NetworkFlowSavedGraphPanelController;
  readonly currentGraph: NetworkFlowGraphResult | null;
  /** Where focus goes on close when the control that opened the dialog is gone. */
  readonly fallbackFocusRef: RefObject<HTMLElement | null>;
}) {
  const operation = controller.operation;
  const kind = operation?.intent.kind ?? "create";
  const label =
    kind === "create"
      ? "Save current graph"
      : kind === "rename"
        ? "Rename saved graph"
        : kind === "refresh"
          ? "Refresh saved graph"
          : "Retire saved graph";
  const nameRef = useRef<HTMLInputElement | null>(null);
  const focus = useNetworkFlowModalFocus<HTMLDivElement>({
    onDismiss: controller.closeDialog,
    initialFocusRef: nameRef,
    fallbackFocusRef,
  });
  if (operation === null) return null;
  const named = kind === "create" || kind === "rename";
  const name = normalizeSavedGraphDisplayName(operation.draft);
  const nameRejected =
    operation.failure?.detail?.code === "network_flow_invalid_display_name";
  // The name is judged once the analyst has typed in it or submitted it.
  const nameFault = operation.nameEntered && !name.ok;
  const locked =
    operation.phase === "submitting" ||
    operation.phase === "uncertain" ||
    operation.phase === "acknowledged";
  const action =
    kind === "create"
      ? "Save graph"
      : kind === "rename"
        ? "Rename graph"
        : kind === "refresh"
          ? "Refresh graph"
          : "Retire graph";
  return (
    <div className="network-flow-dialog-backdrop">
      <div
        ref={focus.dialogRef}
        aria-label={label}
        aria-modal="true"
        className="network-flow-dialog"
        data-testid={networkAnalysisTestId("saved-graph-dialog")}
        role="dialog"
        onKeyDown={focus.onKeyDown}
      >
        <form
          // The form answers a wrong name at the field itself.
          noValidate
          className="network-flow-dialog-form"
          onSubmit={(event) => {
            event.preventDefault();
            if (named && !name.ok) nameRef.current?.focus();
            void controller.submit();
          }}
        >
          <h3>{label}</h3>
          {operation.intent.target ? (
            <p
              data-declaration-version={
                operation.intent.target.graph_view_version
              }
            >
              Target: {operation.intent.target.display_name} ·{" "}
              {shortIdentity(operation.intent.target.graph_view_id)}
            </p>
          ) : (
            <p>
              This request's query includes{" "}
              {operation.intent.query?.selected_table_ids.length ?? 0} source
              tables.
            </p>
          )}
          {kind === "retire" ? (
            <p>
              The saved graph leaves the list. Results in use stay available.
            </p>
          ) : kind === "refresh" ? (
            <p>
              The graph is built on the server. The selected result stays
              available while a new one is built.
            </p>
          ) : null}
          {named ? (
            <NetworkFlowField
              htmlFor="network-flow-saved-graph-name"
              label="Display name"
            >
              <TextField
                ref={nameRef}
                data-testid={networkAnalysisTestId("saved-graph-name")}
                id="network-flow-saved-graph-name"
                required
                value={operation.draft}
                disabled={locked}
                aria-invalid={nameFault || nameRejected || undefined}
                aria-describedby={
                  nameRejected
                    ? "saved-graph-name-guidance saved-graph-operation-error"
                    : "saved-graph-name-guidance"
                }
                onChange={(event) =>
                  controller.setDraft(event.currentTarget.value)
                }
              />
              <span id="saved-graph-name-guidance" aria-live="polite">
                Up to 64 characters; accented and non-Latin characters count as
                more than one. Two saved graphs may have the same name.
                {name.ok
                  ? ` ${new TextEncoder().encode(name.name).length} bytes.`
                  : !nameFault
                    ? ""
                    : name.reason === "display_name_too_long"
                      ? " This name exceeds 64 bytes."
                      : name.reason === "forbidden_control"
                        ? " Remove control characters."
                        : " Enter a nonempty name."}
              </span>
            </NetworkFlowField>
          ) : null}
          {kind === "create" && currentGraph !== null && !locked ? (
            <Button
              tone="secondary"
              onClick={() =>
                controller.prepareCurrentQuery(currentGraph.semantic_query)
              }
            >
              Use current query
            </Button>
          ) : null}
          {operation.failure ? (
            <div
              id="saved-graph-operation-error"
              role="alert"
              className="network-flow-status"
            >
              <p>{operation.failure.message}</p>
              <p>
                {operation.failure.category.replaceAll("_", " ")}
                {operation.failure.detail?.reasonCode
                  ? ` · ${operation.failure.detail.reasonCode}`
                  : ""}
              </p>
            </div>
          ) : null}
          {operation.phase === "submitting" ? (
            <p role="status">
              Sending the request. Closing this dialog does not cancel it.
            </p>
          ) : null}
          {operation.phase === "uncertain" ? (
            <p role="status">
              The outcome is unknown. Send again repeats the original request.
            </p>
          ) : null}
          <NetworkFlowActionGroup>
            <Button tone="secondary" onClick={controller.closeDialog}>
              Close
            </Button>
            {operation.phase === "uncertain" ? (
              <Button tone="secondary" onClick={() => void controller.replay()}>
                Send again
              </Button>
            ) : operation.phase === "awaiting_review" ? (
              <Button
                tone="secondary"
                onClick={() => void controller.reviewCurrent()}
              >
                Review current graph
              </Button>
            ) : (
              <Button
                tone={kind === "retire" ? "danger" : "primary"}
                type="submit"
                disabled={locked}
                pending={operation.phase === "submitting"}
              >
                {action}
              </Button>
            )}
          </NetworkFlowActionGroup>
        </form>
      </div>
    </div>
  );
}

/**
 * A vertex or an edge of a saved result, which is its Select control. It is
 * one line: a label longer than its column is cut short there and kept whole
 * in the entry's name and title. The selected object's entry is pressed, in
 * whichever presentation it was selected (Design §13.1).
 */
function SavedObjectEntry({
  label,
  selected,
  selector,
  onSelect,
}: {
  readonly label: string;
  readonly selected: boolean;
  readonly selector: NetworkFlowGraphSelector;
  readonly onSelect: (selector: NetworkFlowGraphSelector) => void;
}) {
  return (
    <Button
      tone="secondary"
      aria-pressed={selected}
      data-graph-selector-id={graphSelectorId(selector)}
      title={label}
      onClick={() => onSelect(selector)}
    >
      <span className="network-flow-object-label">{label}</span>
    </Button>
  );
}

function shortIdentity(value: string): string {
  return value.length <= 18
    ? value
    : `${value.slice(0, 10)}…${value.slice(-6)}`;
}

// Design §13.1: the viewer arranges a saved result as the Graph view arranges
// an accepted one. The list of saved graphs, the result and the open
// contributor drawer lie side by side and fill the work area, which does not
// scroll. Each scrolls inside itself where its content needs more room.
// The view pads itself by the workspace's inline margin, as each band does.
const viewerStyle = {
  display: "grid",
  gridTemplateRows: "minmax(0, 1fr)",
  blockSize: "100%",
  minBlockSize: 0,
  minWidth: 0,
  paddingInline: "var(--ct-spacing-md)",
  borderBlockStart: "var(--ct-border-hairline)",
} satisfies CSSProperties;
/**
 * The list's column: a part of the viewer's inline size, within two bounds.
 * The lower one keeps `Save current graph` on one line.
 */
const listColumn = "clamp(11rem, 18%, 15rem)";
/** The drawer's column. Its rows are short, so it is narrower than the Graph view's. */
const drawerColumn = "min(40%, var(--ct-layout-inspectorDefaultWidth))";
// A part that scrolls inside itself keeps the room of a focus indicator
// around what it holds, so that it cuts none.
const scrollInsetStyle = {
  minBlockSize: 0,
  minInlineSize: 0,
  overflow: "auto",
  padding: "var(--ct-spacing-xs)",
} satisfies CSSProperties;
/**
 * The list's column: the saved graphs, the command that saves one and what
 * their operations report. Its rows take their own heights from its start.
 */
const listColumnStyle = {
  ...scrollInsetStyle,
  display: "flex",
  flexDirection: "column",
  gap: "var(--ct-spacing-sm)",
  paddingBlock: "var(--ct-spacing-sm)",
  paddingInlineEnd: "var(--ct-spacing-sm)",
  borderInlineEnd: "var(--ct-border-hairline)",
} satisfies CSSProperties;
const resultColumnStyle = {
  ...scrollInsetStyle,
  position: "relative",
  display: "flex",
  flexDirection: "column",
  gap: "var(--ct-spacing-sm)",
  padding: "var(--ct-spacing-sm)",
} satisfies CSSProperties;
/** The result's tabs and rows take their own heights; its presentation fills the rest. */
const resultBodyStyle = {
  flex: "1 1 0",
  display: "flex",
  flexDirection: "column",
  gap: "var(--ct-spacing-sm)",
  minBlockSize: 0,
  minWidth: 0,
} satisfies CSSProperties;
const titleStyle = { margin: 0 } as const;
const mutedStyle = {
  color: "var(--ct-colors-ink-muted)",
  margin: "var(--ct-spacing-xs) 0 0",
} as const;
/** A sentence that is a row of its column: the column's gap spaces it. */
const statementStyle = { margin: 0 } as const;
const listHeaderStyle = {
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
} as const;
const plainListStyle = {
  listStyle: "none",
  margin: 0,
  padding: 0,
  display: "grid",
  gap: "var(--ct-spacing-xs)",
} as const;
const listNoteStyle = {
  color: "var(--ct-colors-ink-muted)",
  fontSize: "var(--ct-typography-metadata-fontSize)",
  margin: 0,
} as const;
/**
 * The result's name and state, then its commands. A build begins and ends
 * while its result is shown, and what the state says then changes length.
 * The header's block size must not follow it, or the region below would
 * change size and every drawn mark would move under the pointer. So the
 * commands take a second line by the header's inline size alone, and the
 * state keeps one line.
 */
const resultHeaderStyle = {
  display: "flex",
  justifyContent: "space-between",
  gap: "var(--ct-spacing-sm) var(--ct-spacing-md)",
  alignItems: "center",
  flexWrap: "wrap",
} as const;
/** The name whole while it fits, then the state in the inline size left. */
const resultTitleStyle = {
  display: "flex",
  alignItems: "baseline",
  flex: "1 1 18rem",
  gap: "var(--ct-spacing-sm)",
  minInlineSize: 0,
} as const;
const resultNameStyle = { flex: "0 1 auto", margin: 0 } as const;
const resultStateStyle = {
  color: "var(--ct-colors-ink-muted)",
  flex: "1 1 0",
  margin: 0,
} as const;
/** Said after the state while a build runs over a result that is shown. */
const retainedWhileBuildingNote =
  "Showing the last successful result while refresh continues.";
const noticeStyle = {
  padding: "var(--ct-spacing-sm)",
  borderRadius: "var(--ct-rounded-sm)",
  background: "var(--ct-colors-surface-2)",
} as const;
/**
 * The paused updates of a build whose graph is shown: the one row above a
 * drawing that comes and goes. It takes its block size from the drawing, so
 * its command follows the sentence on the same line where that fits.
 */
const pausedStyle = {
  ...noticeStyle,
  margin: 0,
  paddingBlock: "var(--ct-spacing-xs)",
} as const;

const emptyStyle = {
  minHeight: 120,
  display: "grid",
  placeContent: "center",
  gap: "var(--ct-spacing-sm)",
  textAlign: "center",
} as const;
const summaryStyle = {
  fontFamily: "var(--ct-typography-mono-fontFamily)",
  color: "var(--ct-colors-ink-muted)",
  margin: 0,
} as const;
// The presentation tabs and the count of what they show, on one line.
const presentationBarStyle = {
  display: "flex",
  alignItems: "center",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
} satisfies CSSProperties;
/**
 * The panel of the presentation tablist: the block size that the result's
 * rows above it leave, with no least of its own, as in the Graph view.
 */
const presentationPanelStyle = {
  flex: "1 1 0",
  display: "flex",
  flexDirection: "column",
  minBlockSize: 0,
  minWidth: 0,
} satisfies CSSProperties;
/** The lists fill the panel and scroll inside it. */
const listsScrollStyle = {
  ...scrollInsetStyle,
  flex: "1 1 0",
} satisfies CSSProperties;
const pagerStyle = {
  display: "flex",
  alignItems: "center",
  gap: "var(--ct-spacing-sm)",
  margin: "var(--ct-spacing-md) 0 var(--ct-spacing-sm)",
  flexWrap: "wrap",
} as const;
const pagingRowStyle = {
  display: "flex",
  alignItems: "center",
  gap: "var(--ct-spacing-sm)",
  flexWrap: "wrap",
} as const;
const objectListStyle = {
  display: "grid",
  gridTemplateColumns: "repeat(auto-fill, minmax(190px, 1fr))",
  gap: "var(--ct-spacing-xs)",
  listStyle: "none",
  margin: 0,
  padding: 0,
  maxHeight: 280,
  overflow: "auto",
} as const;
// An edge's label names both endpoints, their direction and their protocol,
// so its column is wide enough for a whole IPv4 label.
const edgeListStyle = {
  ...objectListStyle,
  gridTemplateColumns: "repeat(auto-fill, minmax(min(100%, 40rem), 1fr))",
} as const;
const drawerStyle = {
  ...scrollInsetStyle,
  display: "flex",
  flexDirection: "column",
  gap: "var(--ct-spacing-sm)",
  padding: "var(--ct-spacing-sm)",
  borderInlineStart: "var(--ct-border-hairline)",
  background: "var(--ct-component-inspector-backgroundColor)",
} satisfies CSSProperties;
const drawerHeaderStyle = {
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
  gap: "var(--ct-spacing-sm)",
} as const;
const drawerTitleStyle = {
  minInlineSize: 0,
  overflowWrap: "anywhere",
} as const;
