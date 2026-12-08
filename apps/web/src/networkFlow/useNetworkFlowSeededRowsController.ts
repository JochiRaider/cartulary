import { useCallback, useEffect, useMemo, useState } from "react";
import {
  type ExtensionAvailabilityController,
  ExtensionAvailabilityUnavailableError,
} from "../extensions/extensionAvailability";
import {
  type NetworkFlowRowsQueryContinuation,
  type NetworkFlowRowsQueryRequest,
  type NetworkFlowTable,
  validateNetworkFlowPageContinuation,
} from "../services/networkFlowContractAdapter";
import {
  type NetworkAnalysisSeed,
  seededRowsContinuationRequest,
  seededRowsInitialRequest,
  seededTableScopes,
} from "./networkAnalysisSeededQuery";
import {
  getNetworkFlowSelectedTableLimit,
  queryNetworkFlowRows,
} from "./networkFlowClient";
import {
  type NetworkFlowRequestError,
  networkFlowErrorFromUnknown,
} from "./networkFlowErrors";
import { reconcileNetworkFlowRows } from "./networkFlowQueryModel";
import { useNetworkFlowPagedQuery } from "./useNetworkFlowPagedQuery";

type SeededRowsRequest =
  | NetworkFlowRowsQueryRequest
  | NetworkFlowRowsQueryContinuation;

type LimitState =
  | { readonly kind: "loading" }
  | { readonly kind: "ready"; readonly limit: number }
  | { readonly kind: "error"; readonly error: NetworkFlowRequestError };

/** One limit applies to any number of tables within the smallest limit. */
const minimumSelectedTableLimit = 1;

const unusedRequest: NetworkFlowRowsQueryRequest = {
  schema_id: "cartulary.network_flow.rows_query_request.v3",
  table_scope: { mode: "all_active_tables" },
};

/**
 * The seeded flow results of NF-REQ-054g: `nf.rows.query` with the seed's one
 * filter over every active table, or over consecutive selected-table scopes
 * when the active tables exceed the caller's selected-table limit. Only the
 * first page of the first scope loads by itself; another scope or page loads
 * on explicit action.
 */
export function useNetworkFlowSeededRowsController({
  availability,
  apiBase,
  enabled,
  incidentId,
  isCurrentRead,
  onError,
  onAuthorizationDenied,
  onProtectedStateLoss,
  readIdentity,
  seed,
  tables,
}: {
  readonly availability: ExtensionAvailabilityController;
  readonly apiBase: string | undefined;
  readonly enabled: boolean;
  readonly incidentId: string;
  readonly isCurrentRead: () => boolean;
  readonly onError: (error: NetworkFlowRequestError | null) => void;
  readonly onAuthorizationDenied: (() => void) | undefined;
  readonly onProtectedStateLoss: (error: NetworkFlowRequestError) => void;
  readonly readIdentity: string | null;
  readonly seed: NetworkAnalysisSeed | null;
  readonly tables: readonly NetworkFlowTable[];
}) {
  const active = enabled && seed !== null && readIdentity !== null;
  // Within the smallest configurable limit no limit read is needed.
  const limitNeeded = tables.length > minimumSelectedTableLimit;
  const [limitAttempt, setLimitAttempt] = useState(0);
  const [limitState, setLimitState] = useState<LimitState>({
    kind: "loading",
  });
  useEffect(() => {
    void limitAttempt;
    if (!active || !limitNeeded) return;
    const controller = new AbortController();
    setLimitState({ kind: "loading" });
    getNetworkFlowSelectedTableLimit({
      availability,
      apiBase,
      incidentId,
      signal: controller.signal,
    }).then(
      (limit) => {
        if (!controller.signal.aborted) setLimitState({ kind: "ready", limit });
      },
      (error: unknown) => {
        if (controller.signal.aborted) return;
        const failure = networkFlowErrorFromUnknown(
          error,
          "The Network Flow table limit could not be read.",
        );
        setLimitState({ kind: "error", error: failure });
        onError(failure);
      },
    );
    return () => controller.abort();
  }, [
    active,
    apiBase,
    availability,
    incidentId,
    limitAttempt,
    limitNeeded,
    onError,
  ]);
  const limit = !limitNeeded
    ? minimumSelectedTableLimit
    : limitState.kind === "ready"
      ? limitState.limit
      : null;
  const scopes = useMemo(
    () => (limit === null ? [] : seededTableScopes(tables, limit)),
    [limit, tables],
  );
  const [selectedScope, setSelectedScope] = useState(0);
  useEffect(() => {
    void seed;
    setSelectedScope(0);
  }, [seed]);
  const scopeIndex = selectedScope < scopes.length ? selectedScope : 0;
  const scope = scopes[scopeIndex] ?? null;
  const initialRequest = useMemo(
    () =>
      seed === null || scope === null
        ? null
        : seededRowsInitialRequest(seed, scope),
    [scope, seed],
  );
  const fetchPage = useCallback(
    async (request: SeededRowsRequest, signal: AbortSignal) => {
      if (initialRequest === null)
        throw new Error("network_flow_seeded_scope_unavailable");
      const result = await queryNetworkFlowRows({
        availability,
        apiBase,
        incidentId,
        request,
        scope: initialRequest.table_scope,
        signal,
        authorizeDispatch: () => {
          if (!isCurrentRead())
            throw new ExtensionAvailabilityUnavailableError();
        },
      });
      return {
        items: result.rows,
        paging: result.paging,
        metadata: result.metadata,
      };
    },
    [apiBase, availability, incidentId, initialRequest, isCurrentRead],
  );
  const paged = useNetworkFlowPagedQuery({
    enabled: active && initialRequest !== null,
    fetchPage,
    initialRequest: initialRequest ?? unusedRequest,
    isContinuation: (request) => "cursor_token" in request,
    makeContinuation: seededRowsContinuationRequest,
    onError,
    onAuthorizationDenied,
    onProtectedStateLoss,
    readIdentity,
    isCurrent: isCurrentRead,
    queryKey: JSON.stringify([apiBase, incidentId, initialRequest]),
    validatePage: (page, previous, request) => {
      if ("cursor_token" in request && previous)
        validateNetworkFlowPageContinuation(
          page.metadata,
          previous.metadata,
          page.paging.limit,
          previous.paging.limit,
        );
    },
    reconcile: reconcileNetworkFlowRows,
  });
  return {
    ...paged,
    rows: paged.items,
    limit,
    limitError:
      limitNeeded && limitState.kind === "error" ? limitState.error : null,
    retryLimit: () => setLimitAttempt((attempt) => attempt + 1),
    scope,
    scopeIndex,
    scopes,
    selectScope: (index: number) => {
      if (index >= 0 && index < scopes.length) setSelectedScope(index);
    },
  };
}
