import { useCallback, useLayoutEffect, useMemo, useRef, useState } from "react";
import {
  type ExtensionAvailabilityController,
  ExtensionAvailabilityUnavailableError,
} from "../extensions/extensionAvailability";
import { boundedRead } from "../services/asyncObservation";
import { validateNetworkFlowPageContinuation } from "../services/networkFlowContractAdapter";
import type { NetworkFlowTableController } from "./NetworkFlowTableController";
import type {
  NetworkFlowContributor,
  NetworkFlowContributorPageRequest,
  NetworkFlowGraphResult,
  NetworkFlowGraphSelector,
  NetworkFlowTable,
  NetworkFlowTableScope,
} from "./networkFlowClient";
import {
  queryNetworkFlowContributors,
  queryNetworkFlowGraph,
} from "./networkFlowClient";
import {
  isNetworkFlowAuthorizationLoss,
  isNetworkFlowProtectedStateLoss,
  type NetworkFlowRequestError,
  networkFlowErrorFromUnknown,
} from "./networkFlowErrors";
import {
  type ExplorationAction,
  type ExplorationNavigation,
  emptyExploration,
  explorationFocusCurrent,
  explorationPresentation,
  transitionExploration,
} from "./networkFlowExplorationNavigation";
import {
  type GraphQuerySettings,
  graphAggregation,
  type NetworkFlowAcceptedQuery,
  reconcileNetworkFlowContributors,
  validateGraphDraft,
} from "./networkFlowQueryModel";
import {
  type NetworkFlowQueryLoadState,
  useNetworkFlowPagedQuery,
} from "./useNetworkFlowPagedQuery";

function selectionContext(state: ExplorationNavigation): string {
  return JSON.stringify([
    state.contextKey,
    state.identity,
    state.selectionRevision,
    state.selection,
  ]);
}

type NetworkFlowGraphSelection = NetworkFlowGraphSelector;

export function useNetworkFlowGraphController({
  availability,
  tableLifecycle,
  activeTableId,
  apiBase,
  enabled,
  active = enabled,
  onNavigationContextChange,
  incidentId,
  onError,
  onAuthorizationDenied,
  query,
  tables,
  settings,
  revision,
  applicationRevision,
  readIdentity,
  isCurrentRead,
  onProtectedStateLoss,
  onQueryResult,
}: {
  readonly active?: boolean;
  readonly onNavigationContextChange?: (context: string) => void;
  readonly readIdentity?: string | null;
  readonly isCurrentRead?: () => boolean;
  readonly onProtectedStateLoss?: (error: NetworkFlowRequestError) => void;
  readonly settings: GraphQuerySettings;
  readonly applicationRevision: number;
  readonly revision: number;
  readonly onQueryResult: (
    revision: number,
    error: NetworkFlowRequestError | null,
  ) => void;
  readonly tableLifecycle: NetworkFlowTableController;
  readonly availability: ExtensionAvailabilityController;
  readonly activeTableId: string | null;
  readonly apiBase: string | undefined;
  readonly enabled: boolean;
  readonly incidentId: string;
  readonly onError: (error: NetworkFlowRequestError | null) => void;
  readonly onAuthorizationDenied: (() => void) | undefined;
  readonly query: NetworkFlowAcceptedQuery;
  readonly tables: readonly NetworkFlowTable[];
}) {
  const tableIdsKey = JSON.stringify(
    tables.map((table) => table.network_flow_table_id),
  );
  const tableIds = useMemo<readonly string[]>(
    () => JSON.parse(tableIdsKey),
    [tableIdsKey],
  );
  const { scopeMode, selectedTableIds, aggregation } = settings;
  const aggregationMode = aggregation.mode;
  const bucketWidthSeconds =
    aggregation.mode === "time_bucket_v1"
      ? aggregation.bucket_width_seconds
      : 3600;
  const staleRef = useRef(false);
  const [graphStale, setGraphStale] = useState(false);
  const [storedNavigation, setNavigation] = useState(() =>
    emptyExploration("", active),
  );
  const navigationRef = useRef(storedNavigation);
  const navigationChanged = useRef(onNavigationContextChange);
  navigationChanged.current = onNavigationContextChange;
  const contributorContext = useRef("");
  const clearContributors = useRef<() => void>(() => {});
  const navigate = useCallback((action: ExplorationAction) => {
    const previous = navigationRef.current;
    const next = transitionExploration(previous, action);
    if (next === previous) return;
    navigationRef.current = next;
    if (selectionContext(previous) !== selectionContext(next)) {
      contributorContext.current = "";
      clearContributors.current();
      navigationChanged.current?.(selectionContext(next));
    }
    setNavigation(next);
  }, []);
  const setGraph = useCallback(
    (result: NetworkFlowGraphResult | null) => {
      navigate(result ? { type: "accept", result } : { type: "clear" });
    },
    [navigate],
  );
  const [graphLoadState, setGraphLoadState] =
    useState<NetworkFlowQueryLoadState>("idle");
  const [graphGeneration, setGraphGeneration] = useState(0);
  const [graphFailure, setGraphFailure] =
    useState<NetworkFlowRequestError | null>(null);
  // The last accepted graph. A changed query withdraws it from view while it
  // runs; a query that then fails gives it back (Design §10.8). It ends with
  // the authority it was read under and with the sources it was read from.
  const graphOwner = JSON.stringify([apiBase, incidentId, readIdentity]);
  const accepted = useRef<{
    readonly identity: string | null;
    readonly owner: string;
    readonly result: NetworkFlowGraphResult;
    readonly scopeMode: GraphQuerySettings["scopeMode"];
  } | null>(null);
  if (accepted.current !== null && accepted.current.owner !== graphOwner)
    accepted.current = null;
  const graphControllerRef = useRef<AbortController | null>(null);

  const clearGraph = useCallback(() => {
    staleRef.current = false;
    setGraphStale(false);
    graphControllerRef.current?.abort();
    clearContributors.current();
    accepted.current = null;
    setGraph(null);
    setGraphFailure(null);
    setGraphLoadState("idle");
  }, [setGraph]);
  const markGraphStale = useCallback(() => {
    graphControllerRef.current?.abort();
    clearContributors.current();
    staleRef.current = true;
    setGraphStale(true);
    accepted.current = null;
    setGraph(null);
    setGraphFailure(null);
    setGraphLoadState("error");
  }, [setGraph]);
  const derivedTableScope = useMemo<NetworkFlowTableScope | null>(() => {
    if (tableIds.length === 0) {
      return null;
    }
    if (scopeMode === "all_active_tables") {
      return { mode: "all_active_tables" };
    }
    if (scopeMode === "selected_tables") {
      const ordered = selectedTableIds;
      const [first, ...remaining] = ordered;
      return first === undefined
        ? null
        : {
            mode: "selected_tables",
            selected_table_ids: [first, ...remaining],
          };
    }
    return activeTableId === null
      ? null
      : { mode: "active_table", active_table_id: activeTableId };
  }, [activeTableId, scopeMode, selectedTableIds, tableIds]);
  const tableScopeKey = JSON.stringify(derivedTableScope);
  const stableScope = useRef({ key: tableScopeKey, value: derivedTableScope });
  if (stableScope.current.key !== tableScopeKey)
    stableScope.current = { key: tableScopeKey, value: derivedTableScope };
  const tableScope = stableScope.current.value;
  const resolvedSourceIds =
    scopeMode === "all_active_tables"
      ? tableIds
      : scopeMode === "selected_tables"
        ? selectedTableIds
        : activeTableId
          ? [activeTableId]
          : [];
  const resolvedSourceKey = JSON.stringify(resolvedSourceIds);
  const validationMessage =
    validateGraphDraft(settings, query, activeTableId, tables)[0]?.message ??
    null;
  useLayoutEffect(() => {
    void applicationRevision;
    staleRef.current = false;
    setGraphStale(false);
  }, [applicationRevision]);

  const sourceState = useRef({
    ids:
      navigationRef.current.result?.semantic_query.selected_table_ids ??
      resolvedSourceIds,
    displayed:
      navigationRef.current.result !== null || graphLoadState === "loading",
  });
  sourceState.current = {
    ids:
      navigationRef.current.result?.semantic_query.selected_table_ids ??
      resolvedSourceIds,
    displayed:
      navigationRef.current.result !== null || graphLoadState === "loading",
  };
  useLayoutEffect(
    () =>
      tableLifecycle.subscribeChanges((change) => {
        if (
          change.changeKind !== "remove" ||
          change.resourceKind !== "network_flow_table"
        )
          return;
        if (
          accepted.current?.result.semantic_query.selected_table_ids.includes(
            change.resourceId,
          )
        )
          accepted.current = null;
        if (
          sourceState.current.displayed &&
          sourceState.current.ids.includes(change.resourceId)
        )
          markGraphStale();
      }),
    [tableLifecycle, markGraphStale],
  );
  const previousMembership = useRef(tableIdsKey);
  useLayoutEffect(() => {
    if (previousMembership.current !== tableIdsKey) {
      const held = accepted.current;
      const displayedScope =
        navigationRef.current.result === null
          ? scopeMode
          : (held?.scopeMode ?? scopeMode);
      if (held?.scopeMode === "all_active_tables") accepted.current = null;
      if (
        displayedScope === "all_active_tables" &&
        sourceState.current.displayed
      )
        markGraphStale();
    }
    previousMembership.current = tableIdsKey;
  }, [tableIdsKey, scopeMode, markGraphStale]);

  const graphContextKey = JSON.stringify([
    apiBase,
    incidentId,
    readIdentity,
    revision,
    graphGeneration,
    tableScopeKey,
    resolvedSourceKey,
    query,
    aggregation,
    enabled,
  ]);
  // Withdraw mismatched exposure during render; request effects never repair visible bounds.
  if (navigationRef.current.contextKey !== graphContextKey) {
    navigationRef.current = transitionExploration(navigationRef.current, {
      type: "context",
      contextKey: graphContextKey,
      active,
    });
  }
  const navigation = navigationRef.current;
  const graph = navigation.result;
  const selection = navigation.selection;
  const presentation = explorationPresentation(navigation);
  const activeRef = useRef(active);
  activeRef.current = active;
  // A read reports its denial through the callback current when it was
  // dispatched, so the report carries the revision the read began under and a
  // new callback does not restart the read (REQ-03-100).
  const authorizationDenied = useRef(onAuthorizationDenied);
  authorizationDenied.current = onAuthorizationDenied;
  const graphContext = useRef(graphContextKey);
  graphContext.current = graphContextKey;
  useLayoutEffect(() => {
    navigate({ type: "active", active });
    if (!active) {
      graphControllerRef.current?.abort();
      setGraphLoadState((current) =>
        current === "loading" ? "idle" : current,
      );
    }
  }, [active, navigate]);
  useLayoutEffect(() => {
    graphControllerRef.current?.abort();
    if (!enabled) {
      staleRef.current = false;
      setGraphStale(false);
    }
    if (
      !enabled ||
      graphStale ||
      staleRef.current ||
      tableScope === null ||
      validationMessage !== null
    ) {
      accepted.current = null;
      setGraph(null);
      setGraphFailure(null);
      setGraphLoadState(graphStale && enabled ? "error" : "idle");
      return;
    }
    if (!active || navigationRef.current.result !== null) return;
    const accepts = () =>
      activeRef.current &&
      graphContext.current === graphContextKey &&
      isCurrentRead?.() !== false;
    const controller = new AbortController();
    graphControllerRef.current = controller;
    const reportDenied = authorizationDenied.current;
    const settleStoppedRead = () => {
      if (
        !controller.signal.aborted &&
        graphContext.current === graphContextKey
      ) {
        setGraph(null);
        setGraphLoadState("idle");
      }
    };
    setGraph(null);
    setGraphFailure(null);
    setGraphLoadState("loading");
    onError(null);
    void boundedRead(
      (signal) =>
        queryNetworkFlowGraph({
          availability,
          aggregation: graphAggregation(
            aggregationMode === "time_bucket_v1" ? bucketWidthSeconds : null,
          ),
          apiBase,
          filters: [...query.filters],
          incidentId,
          tableScope,
          timeRange:
            query.timeWindow === null
              ? null
              : {
                  start_utc: query.timeWindow.startUTC,
                  end_utc: query.timeWindow.endUTC,
                },
          signal,
          authorizeDispatch: () => {
            if (!accepts()) throw new ExtensionAvailabilityUnavailableError();
          },
        }),
      controller.signal,
    )
      .then((nextGraph) => {
        if (controller.signal.aborted || !accepts()) {
          settleStoppedRead();
          return;
        }
        setGraph(nextGraph);
        accepted.current = {
          identity: navigationRef.current.identity,
          owner: graphOwner,
          result: nextGraph,
          scopeMode,
        };
        setGraphLoadState("ready");
        onQueryResult(revision, null);
        if (accepts()) onError(null);
      })
      .catch((caught: unknown) => {
        if (controller.signal.aborted || !accepts()) {
          settleStoppedRead();
          return;
        }
        if (caught instanceof ExtensionAvailabilityUnavailableError) {
          setGraphLoadState("idle");
          return;
        }
        const requestError = networkFlowErrorFromUnknown(
          caught,
          "Network Flow graph query failed.",
        );
        if (isGraphSourceLoss(requestError)) {
          markGraphStale();
          if (accepts()) onQueryResult(revision, requestError);
          void tableLifecycle.loadTables();
          return;
        }
        if (isNetworkFlowAuthorizationLoss(requestError)) {
          onProtectedStateLoss?.(requestError);
          if (accepts()) reportDenied?.();
        }
        if (!accepts()) return;
        if (isNetworkFlowProtectedStateLoss(requestError))
          accepted.current = null;
        const earlier = accepted.current?.result ?? null;
        setGraph(earlier);
        setGraphFailure(requestError);
        setGraphLoadState(earlier === null ? "error" : "ready");
        onQueryResult(revision, requestError);
        if (accepts()) onError(requestError);
      });
    return () => controller.abort();
  }, [
    active,
    setGraph,
    availability,
    graphContextKey,
    graphOwner,
    isCurrentRead,
    onProtectedStateLoss,
    markGraphStale,
    tableLifecycle,
    revision,
    onQueryResult,
    aggregationMode,
    apiBase,
    enabled,
    graphStale,
    incidentId,
    onError,
    query,
    bucketWidthSeconds,
    scopeMode,
    tableScope,
    validationMessage,
  ]);

  const selectedVertex =
    selection?.kind === "vertex"
      ? (navigation.index?.vertexById.get(selection.source_vertex_id)?.object ??
        null)
      : null;
  const selectedEdge =
    selection && selection.kind !== "vertex"
      ? (navigation.index?.edgeById.get(selection.source_edge_id)?.object ??
        null)
      : null;
  const selectionKey = graph && selection ? selectionContext(navigation) : "";
  contributorContext.current = selectionKey;
  const contributorInitial = useMemo<Extract<
    NetworkFlowContributorPageRequest,
    { schema_id: "cartulary.network_flow.graph_contributor_query_request.v3" }
  > | null>(
    () =>
      graph && selection
        ? {
            schema_id:
              "cartulary.network_flow.graph_contributor_query_request.v3",
            graph_query: graph.semantic_query,
            graph_query_digest: graph.graph_query_digest,
            selector: selection,
            limit: 500,
          }
        : null,
    [graph, selection],
  );
  const contributorPage = useNetworkFlowPagedQuery<
    NetworkFlowContributor,
    NetworkFlowContributorPageRequest
  >({
    active,
    enabled: enabled && !graphStale && contributorInitial !== null,
    // The disabled hook never dispatches this placeholder.
    initialRequest: contributorInitial ?? {
      schema_id:
        "cartulary.network_flow.graph_contributor_query_continuation.v2",
      cursor_token: "",
    },
    readIdentity,
    queryKey: selectionKey,
    isCurrent: () =>
      contributorContext.current === selectionKey &&
      graphContext.current === graphContextKey &&
      isCurrentRead?.() !== false &&
      !staleRef.current,
    fetchPage: async (request, signal) => {
      if (contributorInitial === null)
        throw new ExtensionAvailabilityUnavailableError();
      const result = await queryNetworkFlowContributors({
        availability,
        apiBase,
        incidentId,
        request,
        signal,
        context: contributorInitial,
        authorizeDispatch: () => {
          if (
            contributorContext.current !== selectionKey ||
            graphContext.current !== graphContextKey ||
            isCurrentRead?.() === false ||
            staleRef.current
          )
            throw new ExtensionAvailabilityUnavailableError();
        },
      });
      return { items: result.contributors, paging: result.meta.paging };
    },
    isContinuation: (request) => "cursor_token" in request,
    makeContinuation: (cursor_token) => ({
      schema_id:
        "cartulary.network_flow.graph_contributor_query_continuation.v2",
      cursor_token,
    }),
    reconcile: reconcileNetworkFlowContributors,
    onError,
    onAuthorizationDenied,
    onProtectedStateLoss: (error) => {
      if (isGraphSourceLoss(error)) {
        markGraphStale();
        void tableLifecycle.loadTables();
      } else {
        clearGraph();
        onProtectedStateLoss?.(error);
      }
    },
    onGraphStale: markGraphStale,
    validatePage: (page, previous, request) => {
      if ("cursor_token" in request && previous)
        validateNetworkFlowPageContinuation(
          null,
          null,
          page.paging.limit,
          previous.paging.limit,
        );
    },
  });
  clearContributors.current = contributorPage.clear;
  const selectGraphObject = useCallback(
    (selector: NetworkFlowGraphSelection | null) => {
      navigate({ type: "select", selector });
    },
    [navigate],
  );

  return {
    navigation,
    presentation,
    navigate,
    selectionContext: selectionContext(navigation),
    setActive: (value: boolean) => {
      activeRef.current = value;
      if (!value) {
        graphControllerRef.current?.abort();
        contributorPage.pause();
      }
      navigate({ type: "active", active: value });
    },
    isFocusCurrent: (focus: NonNullable<ExplorationNavigation["focus"]>) =>
      activeRef.current &&
      isCurrentRead?.() !== false &&
      explorationFocusCurrent(navigationRef.current, focus) &&
      graphContext.current === graphContextKey,
    graphStale,
    aggregationMode,
    bucketWidthSeconds,
    contributorPage,
    canNextContributorPage: contributorPage.canNext,
    canPreviousContributorPage: contributorPage.canPrevious,
    clearGraph,
    contributorError: contributorPage.error,
    contributorLoadState: contributorPage.loadState,
    contributorLoadGenerationKey: contributorPage.loadGenerationKey,
    contributorPageNumber: contributorPage.pageNumber,
    contributors: contributorPage.items,
    firstContributor: contributorPage.items[0] ?? null,
    graph,
    /** Why the last query gave no graph; `graph` is then the earlier one. */
    graphFailure,
    graphLoadState,
    markGraphStale,
    nextContributorPage: contributorPage.nextPage,
    previousContributorPage: contributorPage.previousPage,
    /** The accepted graph's identity, also while a later query runs. */
    retainedIdentity: accepted.current?.identity ?? navigation.identity,
    refreshGraph: () => {
      setGraph(null);
      staleRef.current = false;
      setGraphStale(false);
      setGraphGeneration((current) => current + 1);
    },
    retryContributorPage: contributorPage.retry,
    scopeMode,
    selectGraphObject,
    selectedEdge,
    selectedTableIds,
    selectedVertex,
    selection,
    validationMessage,
  };
}

function isGraphSourceLoss(error: NetworkFlowRequestError): boolean {
  return (
    error.code === "network_flow_table_not_active" ||
    error.code === "network_flow_table_not_found" ||
    error.code === "network_flow_graph_query_stale" ||
    (error.code === "network_flow_cursor_invalid" &&
      error.reasonCode === "scope_stale")
  );
}
