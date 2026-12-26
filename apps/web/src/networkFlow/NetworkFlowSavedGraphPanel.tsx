import {
  networkAnalysisSavedGraphEdgeTestId,
  networkAnalysisSavedGraphTestId,
  networkAnalysisSavedGraphVertexTestId,
  networkAnalysisTestId,
} from "@cartulary/ui-contracts";
import { type RefObject, useEffect, useMemo, useRef } from "react";
import { normalizeSavedGraphDisplayName } from "../services/networkFlowContractAdapter";
import { Button, MenuItem } from "../shared/controls/controls";
import { countNoun } from "../shared/countNoun";
import { indexPaging, ListPaging } from "../shared/ListPaging";
import {
  NetworkFlowActionGroup,
  NetworkFlowField,
  NetworkFlowTextInput,
} from "./NetworkFlowControls";
import type {
  NetworkFlowGraphEdge,
  NetworkFlowGraphResult,
  NetworkFlowGraphSelector,
  NetworkFlowGraphVertex,
  NetworkFlowTable,
} from "./networkFlowClient";
import { networkFlowSemanticEdgeLabel } from "./networkFlowObservation";
import type { SavedGraphObservation } from "./savedGraphObservation";
import { savedGraphOperationGraphId } from "./savedGraphOperation";
import { useNetworkFlowModalFocus } from "./useNetworkFlowModalFocus";
import type { useNetworkFlowSavedGraphController } from "./useNetworkFlowSavedGraphController";

const vertexPageSize = 500;
const edgePageSize = 1_000;

export type NetworkFlowSavedGraphPanelController = ReturnType<
  typeof useNetworkFlowSavedGraphController
>;
type SavedGraphQueryResult = NonNullable<
  NetworkFlowSavedGraphPanelController["result"]
>["result"];

export function NetworkFlowSavedGraphPanel({
  canCreate,
  canRetire,
  controller,
  currentGraph,
  tables,
}: {
  readonly canCreate: boolean;
  readonly canRetire: boolean;
  readonly controller: NetworkFlowSavedGraphPanelController;
  readonly currentGraph: NetworkFlowGraphResult | null;
  readonly tables: readonly NetworkFlowTable[];
}) {
  const { vertexPage, edgePage, bucketIndex } = controller;
  const setVertexPage = (page: number) =>
    controller.setPage("vertexPage", page);
  const setEdgePage = (page: number) => controller.setPage("edgePage", page);
  const bindingWithdrawn =
    controller.selectedGraph?.selected_result_binding != null &&
    controller.identity === null;
  const selectedObservation = controller.selectedGraph?.latest_job_id
    ? controller.observations[controller.selectedGraph.latest_job_id]
    : undefined;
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
  const selectedObjectButtonRef = useRef<HTMLButtonElement | null>(null);
  const reloadRef = useRef<HTMLButtonElement | null>(null);
  const vertexList = useRef<HTMLUListElement | null>(null);
  const edgeList = useRef<HTMLUListElement | null>(null);
  const contributorList = useRef<HTMLDivElement | null>(null);
  const contributorsBusy =
    controller.contributorState === "loading" ||
    controller.contributorState === "refreshing";
  const graphResult = controller.result?.result ?? null;
  const result = graphResult?.graph_projection_result ?? null;
  const timeBuckets =
    graphResult?.schema_id === "cartulary.network_flow.graph_query_result.v3" &&
    graphResult.result_variant.kind === "time_bucket_v1"
      ? graphResult.result_variant.time_buckets
      : [];
  const selectedBucket = timeBuckets[bucketIndex] ?? null;
  const visibleTemporalEdgeIDs = useMemo(
    () =>
      new Set(
        graphResult?.schema_id ===
          "cartulary.network_flow.graph_query_result.v3" &&
          selectedBucket !== null
          ? graphResult.edge_annotations.flatMap((annotation) =>
              annotation.selector.kind === "time_bucket_edge" &&
              annotation.selector.bucket_start_utc ===
                selectedBucket.start_utc &&
              annotation.selector.bucket_end_utc === selectedBucket.end_utc
                ? [annotation.projected_edge_id]
                : [],
            )
          : [],
      ),
    [graphResult, selectedBucket],
  );
  const visibleTemporalVertexIDs = useMemo(() => {
    const ids = new Set<string>();
    if (selectedBucket === null) return ids;
    for (const edge of result?.edges ?? []) {
      if (visibleTemporalEdgeIDs.has(edge.edge_id)) {
        ids.add(edge.src_vertex_id);
        ids.add(edge.dst_vertex_id);
      }
    }
    return ids;
  }, [result, selectedBucket, visibleTemporalEdgeIDs]);
  const vertices = useMemo(
    () =>
      [...(result?.vertices ?? [])]
        .filter(
          (vertex) =>
            selectedBucket === null ||
            visibleTemporalVertexIDs.has(vertex.vertex_id),
        )
        .sort((left, right) =>
          savedVertexLabel(left).localeCompare(savedVertexLabel(right)),
        ),
    [result, selectedBucket, visibleTemporalVertexIDs],
  );
  const edges = useMemo(
    () =>
      [...(result?.edges ?? [])]
        .filter(
          (edge) =>
            selectedBucket === null || visibleTemporalEdgeIDs.has(edge.edge_id),
        )
        .sort((left, right) =>
          savedEdgeLabel(graphResult, left).localeCompare(
            savedEdgeLabel(graphResult, right),
          ),
        ),
    [graphResult, result, selectedBucket, visibleTemporalEdgeIDs],
  );
  const visibleVertices = vertices.slice(
    vertexPage * vertexPageSize,
    (vertexPage + 1) * vertexPageSize,
  );
  const visibleEdges = edges.slice(
    edgePage * edgePageSize,
    (edgePage + 1) * edgePageSize,
  );

  useEffect(() => {
    if (
      controller.selection === null &&
      selectedObjectButtonRef.current?.isConnected === true
    ) {
      selectedObjectButtonRef.current.focus({ preventScroll: true });
    }
  }, [controller.selection]);

  return (
    <section
      aria-label="Saved Network Flow graphs"
      data-testid={networkAnalysisTestId("saved-graphs")}
      style={panelStyle}
    >
      <header style={headerStyle}>
        <div>
          <h3 style={titleStyle}>Saved graphs</h3>
          <p style={mutedStyle}>
            A result does not change. Refreshing a saved graph builds a new
            result.
          </p>
        </div>
        {canCreate ? (
          <Button
            tone="primary"
            data-testid={networkAnalysisTestId("saved-graph-create")}
            disabled={currentGraph === null || controller.mutationPending}
            aria-busy={controller.mutationPending || undefined}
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
      </header>

      <div className="network-flow-saved-workspace">
        <nav aria-label="Saved graphs" className="network-flow-saved-list">
          <div style={listHeaderStyle}>
            <strong>{controller.graphs.length} saved</strong>
            <Button
              tone="secondary"
              ref={reloadRef}
              aria-disabled={controller.listState === "loading"}
              aria-busy={controller.listState === "loading" || undefined}
              onClick={() => {
                if (controller.listState !== "loading")
                  void controller.loadGraphs();
              }}
            >
              Reload
            </Button>
          </div>
          {controller.listState === "loading" ? (
            <p role="status">Loading saved graphs…</p>
          ) : null}
          {controller.listError ? (
            <p role="alert">{controller.listError.message}</p>
          ) : null}
          {controller.graphs.length === 0 ? (
            controller.listState === "ready" ? (
              <p>No saved graphs yet.</p>
            ) : null
          ) : (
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
          )}
        </nav>

        <div className="network-flow-saved-result">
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
                <div>
                  <h4
                    data-testid={networkAnalysisTestId("saved-graph-heading")}
                    style={titleStyle}
                  >
                    {controller.selectedGraph.display_name}
                  </h4>
                  <p aria-live="polite" style={mutedStyle}>
                    {savedGraphStatusMessage(
                      controller.selectedGraph,
                      selectedObservation,
                      bindingWithdrawn,
                    )}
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
              {controller.selectedGraph.selected_result_binding !== null &&
              selectedObservation?.state === "observing" &&
              selectedObservation.job?.status !== "succeeded" ? (
                <p
                  className="network-flow-status"
                  data-tone="stale"
                  role="status"
                  style={noticeStyle}
                >
                  Showing the last successful result while refresh continues.
                </p>
              ) : null}
              {selectedObservation?.state === "paused" ? (
                <div role="status" style={noticeStyle}>
                  <p>{selectedObservation.message}</p>
                  <Button
                    tone="secondary"
                    onClick={() => controller.resumeObservation()}
                  >
                    Resume updates
                  </Button>
                </div>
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
                <p role="status">Loading graph result…</p>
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
                >
                  <p style={summaryStyle}>
                    Result · {countNoun(vertices.length, "vertex", "vertices")}{" "}
                    · {countNoun(edges.length, "edge", "edges")}
                  </p>
                  {vertices.length > vertexPageSize ||
                  edges.length > edgePageSize ? (
                    <p style={mutedStyle}>
                      Large results are paged: at most {vertexPageSize} vertices
                      and {edgePageSize} edges are mounted at once.
                    </p>
                  ) : null}
                  {selectedBucket === null ? null : (
                    <nav
                      aria-label="Saved graph time bucket navigation"
                      style={pagerStyle}
                    >
                      <Button
                        tone="secondary"
                        disabled={bucketIndex === 0}
                        onClick={() =>
                          controller.setPage("bucketIndex", bucketIndex - 1)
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
                        ·{" "}
                        {countNoun(selectedBucket.edge_count, "edge", "edges")}{" "}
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
                        onClick={() =>
                          controller.setPage("bucketIndex", bucketIndex + 1)
                        }
                      >
                        Next bucket
                      </Button>
                    </nav>
                  )}
                  {/* The list's name stays; its paging is drawn beside it
                      only while there is another page (Design §12.8). */}
                  <div style={pagerStyle}>
                    <strong>vertices</strong>
                    <ListPaging
                      {...indexPaging({
                        go: setVertexPage,
                        page: vertexPage,
                        pageCount: Math.ceil(vertices.length / vertexPageSize),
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
                    {visibleVertices.map((vertex) => {
                      const selector = savedVertexSelector(graphResult, vertex);
                      return (
                        <li
                          data-testid={networkAnalysisSavedGraphVertexTestId(
                            vertex.vertex_id,
                          )}
                          key={vertex.vertex_id}
                        >
                          <SavedObjectEntry
                            disabled={selector === null}
                            label={savedVertexLabel(vertex)}
                            onSelect={(entry) => {
                              selectedObjectButtonRef.current = entry;
                              void controller.selectObject(selector);
                            }}
                          />
                        </li>
                      );
                    })}
                  </ul>
                  <div style={pagerStyle}>
                    <strong>edges</strong>
                    <ListPaging
                      {...indexPaging({
                        go: setEdgePage,
                        page: edgePage,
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
                    {visibleEdges.map((edge) => {
                      const selector = savedEdgeSelector(graphResult, edge);
                      return (
                        <li
                          data-testid={networkAnalysisSavedGraphEdgeTestId(
                            edge.edge_id,
                          )}
                          key={edge.edge_id}
                        >
                          <SavedObjectEntry
                            disabled={selector === null}
                            label={savedEdgeLabel(graphResult, edge)}
                            onSelect={(entry) => {
                              selectedObjectButtonRef.current = entry;
                              void controller.selectObject(selector);
                            }}
                          />
                        </li>
                      );
                    })}
                  </ul>
                </div>
              )}
            </>
          )}
        </div>
      </div>

      {controller.selection ? (
        <aside
          aria-label="Saved graph contributors"
          data-testid={networkAnalysisTestId("saved-graph-contributors")}
          style={drawerStyle}
          onKeyDown={(event) => {
            if (event.key === "Escape") {
              event.preventDefault();
              event.stopPropagation();
              void controller.selectObject(null);
            }
          }}
        >
          <header style={listHeaderStyle}>
            <strong>
              Contributors · {controller.selectedGraph?.display_name}
            </strong>
            <Button
              tone="secondary"
              onClick={() => void controller.selectObject(null)}
            >
              Close
            </Button>
          </header>
          {controller.contributorState === "loading" ? (
            <p role="status">Loading contributors…</p>
          ) : controller.contributors.length === 0 &&
            controller.contributorState !== "error" ? (
            <p>No contributors were returned.</p>
          ) : (
            <div ref={contributorList} tabIndex={-1}>
              {contributorGroups.map(([id, contributors]) => (
                <section
                  key={id}
                  aria-label={`Contributors from ${tables.find((table) => table.network_flow_table_id === id)?.display_name ?? shortIdentity(id)}`}
                >
                  <h4>
                    {tables.find((table) => table.network_flow_table_id === id)
                      ?.display_name ?? `Table ${shortIdentity(id)}`}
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
            <p role="alert">{controller.contributorError.message}</p>
          ) : null}
          <ListPaging
            focusList={() => contributorList.current?.focus()}
            label="Contributor pages"
            next={{
              available:
                controller.nextContributorCursor !== null && !contributorsBusy,
              go: () => void controller.loadContributors(true),
            }}
            paged={
              controller.contributorPage > 0 ||
              controller.nextContributorCursor !== null
            }
            position={`Page ${controller.contributorPage + 1}`}
            style={pagerStyle}
          >
            <Button
              tone="secondary"
              disabled={contributorsBusy}
              onClick={() => void controller.loadContributors()}
            >
              Restart contributors
            </Button>
          </ListPaging>
        </aside>
      ) : null}

      {controller.notice && controller.selectedGraph === null ? (
        <p
          className="network-flow-status"
          data-tone="info"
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
          <p>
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
                `Job ${observation.job?.status.replaceAll("_", " ") ?? "unobserved"}.`}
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
              <NetworkFlowTextInput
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
                aria-busy={operation.phase === "submitting" || undefined}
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

function savedVertexSelector(
  graph: SavedGraphQueryResult | null,
  vertex: NetworkFlowGraphVertex,
): Extract<NetworkFlowGraphSelector, { readonly kind: "vertex" }> | null {
  return (
    graph?.vertex_selectors.find(
      (binding) => binding.projected_vertex_id === vertex.vertex_id,
    )?.selector ?? null
  );
}
function savedEdgeSelector(
  graph: SavedGraphQueryResult | null,
  edge: NetworkFlowGraphEdge,
): Exclude<NetworkFlowGraphSelector, { readonly kind: "vertex" }> | null {
  return (
    graph?.edge_annotations.find(
      (annotation) => annotation.projected_edge_id === edge.edge_id,
    )?.selector ?? null
  );
}

/**
 * A vertex or an edge of a saved result. It is one line: a label longer than
 * its column is cut short there and kept whole in the entry's name and title.
 */
function SavedObjectEntry({
  disabled,
  label,
  onSelect,
}: {
  readonly disabled: boolean;
  readonly label: string;
  readonly onSelect: (entry: HTMLButtonElement) => void;
}) {
  return (
    <Button
      tone="secondary"
      disabled={disabled}
      title={label}
      onClick={(event) => onSelect(event.currentTarget)}
    >
      <span className="network-flow-object-label">{label}</span>
    </Button>
  );
}

function savedVertexLabel(vertex: NetworkFlowGraphVertex): string {
  const value = vertex.properties.endpoint_value;
  return typeof value === "string" && value.length > 0
    ? value
    : shortIdentity(vertex.vertex_id);
}

function savedEdgeLabel(
  graph: SavedGraphQueryResult | null,
  edge: NetworkFlowGraphEdge,
): string {
  const selector = savedEdgeSelector(graph, edge);
  return selector === null
    ? shortIdentity(edge.edge_id)
    : networkFlowSemanticEdgeLabel(selector);
}

function shortIdentity(value: string): string {
  return value.length <= 18
    ? value
    : `${value.slice(0, 10)}…${value.slice(-6)}`;
}

// The view pads itself by the workspace's inline margin, as each band does.
const panelStyle = {
  display: "grid",
  gap: "var(--ct-spacing-md)",
  minHeight: 320,
  minWidth: 0,
  padding: "var(--ct-spacing-md)",
} as const;
const headerStyle = {
  display: "flex",
  justifyContent: "space-between",
  gap: "var(--ct-spacing-lg)",
  alignItems: "start",
  flexWrap: "wrap",
} as const;
const titleStyle = { margin: 0 } as const;
const mutedStyle = {
  color: "var(--ct-colors-ink-muted)",
  margin: "var(--ct-spacing-xs) 0 0",
} as const;
const listHeaderStyle = {
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
  gap: "var(--ct-spacing-sm)",
} as const;
const plainListStyle = {
  listStyle: "none",
  margin: "var(--ct-spacing-sm) 0 0",
  padding: 0,
  display: "grid",
  gap: "var(--ct-spacing-xs)",
} as const;
const resultHeaderStyle = {
  display: "flex",
  justifyContent: "space-between",
  gap: "var(--ct-spacing-md)",
  alignItems: "start",
  flexWrap: "wrap",
} as const;
const noticeStyle = {
  padding: "var(--ct-spacing-sm)",
  borderRadius: "var(--ct-rounded-sm)",
  background: "var(--ct-colors-surface-2)",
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
} as const;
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
  border: "var(--ct-border-hairline)",
  borderRadius: "var(--ct-rounded-md)",
  padding: "var(--ct-spacing-md)",
} as const;
