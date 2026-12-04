import type {
  NetworkFlowFilter,
  NetworkFlowRowsQueryContinuation,
  NetworkFlowRowsQueryRequest,
  NetworkFlowSort,
  NetworkFlowTable,
} from "../services/networkFlowContractAdapter";
import {
  type NetworkAnalysisSeedOffer,
  networkAnalysisSeedTargets,
} from "./networkAnalysisSeedOffer";
import {
  compilePredicate,
  type NetworkFlowAcceptedQuery,
  queryField,
  queryOperator,
} from "./networkFlowQueryModel";

/**
 * An admitted entry seed (NF-REQ-054g): the one filter its value applies and
 * the working query that holds exactly that filter at its defaults.
 */
export type NetworkAnalysisSeed = {
  readonly filter: NetworkFlowFilter;
  readonly query: NetworkFlowAcceptedQuery;
};

/**
 * One table scope of the seeded result, in workspace order. `first` and
 * `last` are the 1-based workspace positions of its first and last table.
 */
export type NetworkAnalysisSeededScope = {
  readonly first: number;
  readonly last: number;
  readonly tableIds: readonly string[];
  readonly tableScope: NetworkFlowRowsQueryRequest["table_scope"];
};

/**
 * Admits a seed whose target this workspace declares and whose value
 * satisfies that target's filter contract (Table 13-E), unchanged; returns
 * null for anything else. A rejected seed never reaches a request.
 */
export function admitNetworkAnalysisSeedOffer(
  seed: NetworkAnalysisSeedOffer,
): NetworkAnalysisSeed | null {
  if (typeof seed.entry_target !== "string" || typeof seed.value !== "string")
    return null;
  const target = networkAnalysisSeedTargets.get(seed.entry_target);
  const field = target ? queryField(target.fieldKey)?.field_key : undefined;
  const op = target ? queryOperator(target.op) : null;
  if (field === undefined || op === null) return null;
  const compiled = compilePredicate({
    id: "entry-seed",
    field,
    op,
    input: { kind: "scalar", text: seed.value },
    slot: "advanced",
  });
  if (!compiled.ok) return null;
  return {
    filter: compiled.value,
    query: { filters: [compiled.value], sort: [], timeWindow: null },
  };
}

/**
 * The table scopes that cover every active table: one `all_active_tables`
 * scope within the selected-table limit, otherwise consecutive
 * `selected_tables` scopes of at most `limit` tables in workspace order.
 */
export function seededTableScopes(
  tables: readonly NetworkFlowTable[],
  limit: number,
): readonly NetworkAnalysisSeededScope[] {
  const ids = tables.map((table) => table.network_flow_table_id);
  if (ids.length === 0 || !Number.isInteger(limit) || limit < 1) return [];
  if (ids.length <= limit)
    return [
      {
        first: 1,
        last: ids.length,
        tableIds: ids,
        tableScope: { mode: "all_active_tables" },
      },
    ];
  const scopes: NetworkAnalysisSeededScope[] = [];
  for (let start = 0; start < ids.length; start += limit) {
    const [head, ...rest] = ids.slice(start, start + limit);
    if (head === undefined) break;
    scopes.push({
      first: start + 1,
      last: start + 1 + rest.length,
      tableIds: [head, ...rest],
      tableScope: {
        mode: "selected_tables",
        selected_table_ids: [head, ...rest],
      },
    });
  }
  return scopes;
}

/** Names the tables one scope covers, in workspace positions. */
export function seededScopeLabel(
  scope: NetworkAnalysisSeededScope,
  tableCount: number,
): string {
  if (scope.tableScope.mode === "all_active_tables")
    return tableCount === 1
      ? "the 1 active table"
      : `all ${tableCount} active tables`;
  return scope.first === scope.last
    ? `table ${scope.first} of ${tableCount}`
    : `tables ${scope.first}–${scope.last} of ${tableCount}`;
}

/**
 * The caller sort that keeps each table's rows together, with tables in
 * workspace order (NF-REQ-054g).
 */
const seededRowsSort: readonly NetworkFlowSort[] = [
  { field_key: "network_flow_table_order", direction: "asc" },
];

export function seededRowsInitialRequest(
  seed: NetworkAnalysisSeed,
  scope: NetworkAnalysisSeededScope,
): NetworkFlowRowsQueryRequest {
  return {
    schema_id: "cartulary.network_flow.rows_query_request.v3",
    table_scope: scope.tableScope,
    filters: [seed.filter],
    sort: [...seededRowsSort],
  };
}

export function seededRowsContinuationRequest(
  cursorToken: string,
): NetworkFlowRowsQueryContinuation {
  return {
    schema_id: "cartulary.network_flow.rows_query_continuation.v3",
    cursor_token: cursorToken,
  };
}
