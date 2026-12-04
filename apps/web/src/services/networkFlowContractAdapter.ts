import { errorEnvelopeDecoder } from "@cartulary/protocol-ts/http";
import {
  type Contributor,
  type DecodeFailure,
  type Decoder,
  type Filter,
  type GraphContributorQueryContinuation,
  type GraphContributorQueryRequestV3,
  type GraphContributorQueryResultV3,
  type GraphProjectionEdge,
  type GraphProjectionVertex,
  type GraphQueryRequestV3,
  type GraphQueryResultV3,
  type GraphSelectorV2,
  type GraphSemanticQueryV3,
  type GraphViewAcceptedV6,
  type GraphViewContributorQueryRequestV3,
  type GraphViewContributorQueryResultV3,
  type GraphViewGetV6,
  type GraphViewListV6,
  type GraphViewMutationResultV6,
  type GraphViewResultV6,
  type GraphViewV6,
  type ImportPreviewResult,
  type ImportSourceInspectionResult,
  type IndicatorLinkRequest,
  type IndicatorLinkResult,
  type IndicatorSelector,
  type IndicatorTarget,
  type MappingCandidate,
  type NetworkFlowRow,
  type NetworkFlowRowRef,
  type NetworkFlowTable,
  networkFlowContractDescriptor,
  networkFlowDecoders,
  networkFlowErrorRegistry,
  networkFlowMappingRegistry,
  networkFlowPresentationRegistry,
  networkFlowQueryMetadata,
  networkFlowTimestampMetadata,
  networkFlowWorkspaceEntryTargets,
  type PagingMeta,
  type RejectedRowDiagnostic,
  type RejectedRowsQueryContinuation,
  type RejectedRowsQueryRequest,
  type RejectedRowsQueryResult,
  type RowsQueryContinuation,
  type RowsQueryRequest,
  type RowsQueryResult,
  type Sort,
  type SourceProfileListV3,
  type TableList,
  type TableMutationResult,
  type TableQueryContinuation,
  type TableQueryRequest,
  type TableQueryResult,
  type TableScope,
} from "@cartulary/protocol-ts/network-flow";

export type { NetworkFlowRow, NetworkFlowRowRef, NetworkFlowTable };

export type NetworkFlowContributor = Contributor;
export type NetworkFlowContributorResult = GraphContributorQueryResultV3;
export type NetworkFlowDiagnostic = RejectedRowDiagnostic;
export type NetworkFlowGraphResult = GraphQueryResultV3;
export type NetworkFlowGraphEdge = GraphProjectionEdge;
export type NetworkFlowGraphVertex = GraphProjectionVertex;
export type NetworkFlowGraphSelector = GraphSelectorV2;
export type NetworkFlowGraphSemanticQuery = GraphSemanticQueryV3;
export type NetworkFlowGraphQueryRequest = GraphQueryRequestV3;
export type NetworkFlowSavedGraph = GraphViewV6;
export type NetworkFlowSavedGraphAccepted = GraphViewAcceptedV6;
export type NetworkFlowSavedGraphContributorQueryRequest =
  GraphViewContributorQueryRequestV3;
export type NetworkFlowSavedGraphContributorResult =
  GraphViewContributorQueryResultV3;
export type NetworkFlowSavedGraphResult = GraphViewResultV6;
export type NetworkFlowContributorPageRequest =
  | GraphContributorQueryRequestV3
  | GraphContributorQueryContinuation;
export type NetworkFlowIndicatorLinkResult = IndicatorLinkResult;
export type NetworkFlowIndicatorLinkRequest = IndicatorLinkRequest;
export type NetworkFlowIndicatorSelector = IndicatorSelector;
export type NetworkFlowIndicatorTarget = IndicatorTarget;
export type NetworkFlowImportPreviewResult = ImportPreviewResult;
export type NetworkFlowSourceInspection = ImportSourceInspectionResult;
export type NetworkFlowMappingCandidate = MappingCandidate;
export type NetworkFlowFilter = Filter;
export type NetworkFlowPaging = PagingMeta;
export type NetworkFlowTablePageMetadata = TableQueryResult["meta"];
export type NetworkFlowDiagnosticPageMetadata = RejectedRowsQueryResult["meta"];
export type NetworkFlowRejectedRowsQueryContinuation =
  RejectedRowsQueryContinuation;
export type NetworkFlowRejectedRowsQueryRequest = RejectedRowsQueryRequest;
export type NetworkFlowRowsQueryContinuation = RowsQueryContinuation;
export type NetworkFlowRowsQueryRequest = RowsQueryRequest;
export type NetworkFlowRowsPageMetadata = RowsQueryResult["meta"];
export type NetworkFlowNormalizedTableScope = RowsQueryResult["table_scope"];
export type NetworkFlowSort = Sort;
export type NetworkFlowTableScope = TableScope;
export type NetworkFlowTableQueryContinuation = TableQueryContinuation;
export type NetworkFlowTableQueryRequest = TableQueryRequest;

export { networkFlowContractDescriptor };
export const networkFlowMappingMetadata = networkFlowMappingRegistry;
export { networkFlowTimestampMetadata };
export const networkFlowMappingCandidateSchemaId =
  "cartulary.network_flow.mapping_candidate.v2";
export const networkFlowErrorMetadata = networkFlowErrorRegistry;

export function networkFlowRouteError(code: string, status: number) {
  return networkFlowErrorMetadata.errors.find(
    (entry) =>
      entry.code === code &&
      entry.http_status === status &&
      entry.contexts.some((context) => context === "route"),
  );
}
export const networkFlowPresentationMetadata = networkFlowPresentationRegistry;
export { networkFlowQueryMetadata, networkFlowWorkspaceEntryTargets };
export const decodeNetworkFlowFilter = networkFlowDecoders.filter.decode;

const supportedNetworkFlowContractMajors = new Set<number>([
  networkFlowContractDescriptor.contract_major,
]);

export function isSupportedNetworkFlowContract(
  descriptor: {
    readonly contract_major: number;
  } = networkFlowContractDescriptor,
): boolean {
  return supportedNetworkFlowContractMajors.has(descriptor.contract_major);
}

export function isNetworkFlowClaimed(
  profiles: readonly {
    readonly claimed: boolean;
    readonly profile_id: string;
  }[],
): boolean {
  return (
    isSupportedNetworkFlowContract() &&
    profiles.some(
      (profile) =>
        profile.profile_id === networkFlowContractDescriptor.profile_id &&
        profile.claimed,
    )
  );
}

/** Saved-route error certainty requires a complete envelope matching the HTTP status. */
export function validNetworkFlowErrorEnvelope(
  status: number,
  payload: unknown,
): boolean {
  const decoded = errorEnvelopeDecoder.decode(payload);
  if (!decoded.ok || decoded.value.error.status !== status) return false;
  const code = decoded.value.error.code;
  return (
    !code.startsWith("network_flow_") ||
    networkFlowRouteError(code, status) !== undefined
  );
}

export class NetworkFlowContractDecodeError extends Error {
  readonly failure: DecodeFailure;

  constructor(failure: DecodeFailure) {
    super(
      `Network Flow response failed ${failure.schemaId} validation at ${
        failure.instancePath || "/"
      } (${failure.reasonCategory})`,
    );
    this.name = "NetworkFlowContractDecodeError";
    this.failure = failure;
  }
}

function decodeOrThrow<T>(decoder: Decoder<T>, value: unknown): T {
  const result = decoder.decode(value);
  if (!result.ok) {
    throw new NetworkFlowContractDecodeError(result.error);
  }
  return result.value;
}

export function decodeNetworkFlowTableList(value: unknown): TableList {
  return decodeOrThrow(networkFlowDecoders.tableList, value);
}

export function decodeNetworkFlowTableMutationResult(
  value: unknown,
): TableMutationResult {
  return decodeOrThrow(networkFlowDecoders.tableMutationResult, value);
}

export function decodeNetworkFlowTableQueryResult(
  value: unknown,
  tableId?: string,
  incidentId?: string,
): TableQueryResult {
  const result = decodeOrThrow(networkFlowDecoders.tableQueryResult, value);
  validateNetworkFlowPage(result.rows, result.meta.paging);
  if (
    (tableId !== undefined && result.network_flow_table_id !== tableId) ||
    result.meta.query.table_ids.length !== 1 ||
    result.meta.query.table_ids[0] !== result.network_flow_table_id ||
    result.rows.some(
      (row) =>
        row.network_flow_table_id !== result.network_flow_table_id ||
        (incidentId !== undefined && row.incident_id !== incidentId),
    ) ||
    new Set(result.rows.map((row) => row.network_flow_row_id)).size !==
      result.rows.length
  )
    rejectNetworkFlowPage("/rows");
  return result;
}

/**
 * A cross-table row page (`nf.rows.query`): every row belongs to the incident
 * and to a table of the server-resolved scope, the echoed tables equal that
 * scope, and an explicitly selected scope resolves to exactly the requested
 * tables.
 */
export function decodeNetworkFlowRowsQueryResult(
  value: unknown,
  request?: RowsQueryRequest["table_scope"],
  incidentId?: string,
): RowsQueryResult {
  const result = decodeOrThrow(networkFlowDecoders.rowsQueryResult, value);
  validateNetworkFlowPage(result.rows, result.meta.paging);
  const scopeTables = new Set(result.table_scope.table_ids);
  if (
    (request !== undefined &&
      (result.table_scope.mode !== request.mode ||
        (request.mode === "selected_tables" &&
          !sameMembers(
            request.selected_table_ids,
            result.table_scope.table_ids,
          )) ||
        (request.mode === "active_table" &&
          !sameMembers(
            [request.active_table_id],
            result.table_scope.table_ids,
          )))) ||
    scopeTables.size !== result.table_scope.table_ids.length ||
    !sameMembers(result.meta.query.table_ids, result.table_scope.table_ids)
  )
    rejectNetworkFlowPage("/table_scope");
  if (
    result.rows.some(
      (row) =>
        !scopeTables.has(row.network_flow_table_id) ||
        (incidentId !== undefined && row.incident_id !== incidentId),
    ) ||
    new Set(result.rows.map((row) => row.network_flow_row_id)).size !==
      result.rows.length
  )
    rejectNetworkFlowPage("/rows");
  return result;
}

function sameMembers(
  left: readonly string[],
  right: readonly string[],
): boolean {
  const members = new Set(left);
  return (
    members.size === left.length &&
    left.length === right.length &&
    right.every((member) => members.has(member))
  );
}

export function decodeNetworkFlowRejectedRowsQueryResult(
  value: unknown,
  tableId?: string,
): RejectedRowsQueryResult {
  const result = decodeOrThrow(
    networkFlowDecoders.rejectedRowsQueryResult,
    value,
  );
  validateNetworkFlowPage(result.diagnostics, result.meta.paging);
  if (
    (tableId !== undefined && result.network_flow_table_id !== tableId) ||
    new Set(result.diagnostics.map((row) => row.diagnostic_id)).size !==
      result.diagnostics.length
  )
    rejectNetworkFlowPage("/diagnostics");
  return result;
}

export function decodeNetworkFlowGraphResult(
  value: unknown,
): GraphQueryResultV3 {
  return decodeOrThrow(networkFlowDecoders.graphQueryResult, value);
}

export function decodeNetworkFlowContributorResult(
  value: unknown,
  context?: GraphContributorQueryRequestV3,
  incidentId?: string,
): GraphContributorQueryResultV3 {
  const result = decodeOrThrow(
    networkFlowDecoders.graphContributorQueryResult,
    value,
  );
  validateNetworkFlowPage(result.contributors, result.meta.paging);
  if (
    context &&
    (result.meta.paging.limit !== context.limit ||
      result.graph_query_digest !== context.graph_query_digest ||
      !networkFlowContractEqual(result.selector, context.selector) ||
      result.contributors.some(
        (item) =>
          !context.graph_query.selected_table_ids.includes(
            item.row_ref.network_flow_table_id,
          ),
      ))
  )
    rejectNetworkFlowPage("/selector");
  if (
    new Set(result.contributors.map((item) => item.row_ref.network_flow_row_id))
      .size !== result.contributors.length ||
    result.contributors.some(
      (item) =>
        (incidentId !== undefined && item.row.incident_id !== incidentId) ||
        item.row_ref.network_flow_row_id !== item.row.network_flow_row_id ||
        item.row_ref.network_flow_table_id !== item.row.network_flow_table_id ||
        item.row_ref.source_row_number !== item.row.source_row_number ||
        item.row_ref.mapping_fingerprint !== item.row.mapping_fingerprint,
    )
  )
    rejectNetworkFlowPage("/contributors");
  return result;
}

function validateNetworkFlowPage(
  items: readonly unknown[],
  paging: NetworkFlowPaging,
): void {
  if (
    paging.returned_count !== items.length ||
    items.length > paging.limit ||
    paging.limit > 1000 ||
    (items.length === 0 && paging.next_cursor_token !== null)
  )
    rejectNetworkFlowPage("/meta/paging");
}

export function validateNetworkFlowPageContinuation(
  incoming: unknown,
  previous: unknown,
  limit: number,
  previousLimit: number,
): void {
  if (limit !== previousLimit || !networkFlowContractEqual(incoming, previous))
    rejectNetworkFlowPage("/meta/query");
}

/** Object member order is not semantic; array order remains owner-defined. */
export function networkFlowContractEqual(
  left: unknown,
  right: unknown,
): boolean {
  if (Object.is(left, right)) return true;
  if (Array.isArray(left) && Array.isArray(right))
    return (
      left.length === right.length &&
      left.every((v, i) => networkFlowContractEqual(v, right[i]))
    );
  if (
    left &&
    right &&
    typeof left === "object" &&
    typeof right === "object" &&
    !Array.isArray(left) &&
    !Array.isArray(right)
  ) {
    const a = left as Record<string, unknown>,
      b = right as Record<string, unknown>;
    return (
      Object.keys(a).length === Object.keys(b).length &&
      Object.keys(a).every(
        (key) =>
          Object.hasOwn(b, key) && networkFlowContractEqual(a[key], b[key]),
      )
    );
  }
  return false;
}

function rejectNetworkFlowPage(instancePath: string): never {
  throw new NetworkFlowContractDecodeError({
    boundary: "generated_protocol",
    schemaId: "cartulary.network_flow.page",
    instancePath,
    reasonCategory: "constraint_violation",
  });
}

export function decodeNetworkFlowSavedGraphList(
  value: unknown,
): GraphViewListV6 {
  const result = decodeOrThrow(networkFlowDecoders.graphViewList, value);
  for (const graph of result.graph_views) validateSavedGraphDeclaration(graph);
  return result;
}

export function decodeNetworkFlowSavedGraphAccepted(
  value: unknown,
): GraphViewAcceptedV6 {
  const result = decodeOrThrow(networkFlowDecoders.graphViewAccepted, value);
  validateSavedGraphDeclaration(result.graph_view);
  if (
    result.job.job_id !== result.graph_view.latest_job_id ||
    result.job.status_route !== `/api/v1/jobs/${result.job.job_id}`
  ) {
    rejectSavedGraphProjection("/job");
  }
  return result;
}

export function decodeNetworkFlowSavedGraphMutationResult(
  value: unknown,
): GraphViewMutationResultV6 {
  const result = decodeOrThrow(
    networkFlowDecoders.graphViewMutationResult,
    value,
  );
  validateSavedGraphDeclaration(result.graph_view);
  return result;
}

export function decodeNetworkFlowSavedGraphResult(
  value: unknown,
): GraphViewResultV6 {
  const result = decodeOrThrow(networkFlowDecoders.graphViewResult, value);
  validateSavedGraphDeclaration(result.graph_view);
  const binding = result.graph_view.selected_result_binding;
  const projection = result.result.graph_projection_result;
  if (
    result.graph_view.state !== "active" ||
    binding === null ||
    projection.graph_view_id !== result.graph_view.graph_view_id ||
    projection.source_owner_id !== "network_flow_activity" ||
    savedGraphBindingMembers.some((key) => binding[key] !== projection[key])
  ) {
    rejectSavedGraphProjection("/result/graph_projection_result");
  }
  return result;
}

export function decodeNetworkFlowSavedGraphContributorResult(
  value: unknown,
): GraphViewContributorQueryResultV3 {
  return decodeOrThrow(
    networkFlowDecoders.graphViewContributorQueryResult,
    value,
  );
}

export function decodeNetworkFlowIndicatorLinkResult(
  value: unknown,
): IndicatorLinkResult {
  return decodeOrThrow(networkFlowDecoders.indicatorLinkResult, value);
}

export function decodeNetworkFlowSourceProfileList(
  value: unknown,
): SourceProfileListV3 {
  return decodeOrThrow(networkFlowDecoders.sourceProfileList, value);
}

export function decodeNetworkFlowSourceInspection(
  value: unknown,
): ImportSourceInspectionResult {
  const result = decodeOrThrow(
    networkFlowDecoders.importSourceInspectionResult,
    value,
  );
  if (
    result.source_columns.some(
      (column, i) => column.source_column_ordinal !== i + 1,
    )
  )
    throw new Error("Invalid source column order");
  return result;
}

export function decodeNetworkFlowImportPreviewResult(
  value: unknown,
): ImportPreviewResult {
  return decodeOrThrow(networkFlowDecoders.importPreviewResult, value);
}

export function decodeNetworkFlowSavedGraphGet(value: unknown): GraphViewGetV6 {
  const result = decodeOrThrow(networkFlowDecoders.graphViewGet, value);
  validateSavedGraphDeclaration(result.graph_view);
  return result;
}

const savedGraphBindingMembers = [
  "projection_result_id",
  "source_snapshot_id",
  "projection_schema_id",
  "projection_version",
  "normalized_configuration_sha256",
  "normalized_source_sha256",
  "canonical_output_sha256",
] as const;

export function savedGraphBindingIdentity(
  graph: NetworkFlowSavedGraph,
): string | null {
  const binding = graph.selected_result_binding;
  return binding === null
    ? null
    : JSON.stringify([
        graph.incident_id,
        graph.graph_view_id,
        ...savedGraphBindingMembers.map((key) => binding[key]),
      ]);
}

export function normalizeSavedGraphDisplayName(value: string):
  | { readonly ok: true; readonly name: string }
  | {
      readonly ok: false;
      readonly reason:
        | "forbidden_control"
        | "empty_display_name"
        | "display_name_too_long";
    } {
  if (
    Array.from(value).some((char) => {
      const cp = char.codePointAt(0) ?? 0;
      return cp <= 31 || (cp >= 127 && cp <= 159);
    }) ||
    /[\ud800-\udfff]/u.test(value)
  ) {
    return { ok: false, reason: "forbidden_control" };
  }
  // Exact owner whitespace: FEFF is intentionally not JavaScript trim space.
  const name = value
    .normalize("NFC")
    .replace(
      /^[\u0020\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]+|[\u0020\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]+$/gu,
      "",
    );
  if (name.length === 0) return { ok: false, reason: "empty_display_name" };
  if (new TextEncoder().encode(name).byteLength > 64)
    return { ok: false, reason: "display_name_too_long" };
  return { ok: true, name };
}

function validateSavedGraphDeclaration(graph: NetworkFlowSavedGraph): void {
  const name = normalizeSavedGraphDisplayName(graph.display_name);
  if (!name.ok || name.name !== graph.display_name)
    rejectSavedGraphProjection("/graph_view/display_name");
}

function rejectSavedGraphProjection(instancePath: string): never {
  throw new NetworkFlowContractDecodeError({
    boundary: "generated_protocol",
    schemaId: "cartulary.network_flow.graph_view.v6",
    instancePath,
    reasonCategory: "constraint_violation",
  });
}

export const decodeNetworkFlowGraphRequest =
  networkFlowDecoders.graphQueryRequest.decode;
