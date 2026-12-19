import {
  buildHTTPOperationPath,
  type GetJobResponse,
  type GetReportCompositionExportResponse,
  type GetReportCompositionResponse,
  type HTTPOperationID,
  type ListReportCompositionsResponse,
  type StartReportCompositionExportResponse,
} from "@cartulary/protocol-ts/http";
import {
  checkDeckDocument,
  type DeckDocument,
  deckSchemaID,
  type JSONValue,
} from "@cartulary/slide-kit";
import {
  apiPath,
  type HTTPOperationError,
  type HTTPOperationResult,
} from "./browserApi";
import {
  type BeginProtectedRequest,
  protectedJSON,
  protectedRequest,
} from "./protectedRequest";
import { readStoredFile, type StoredFileResult } from "./storedFileContent";

// Report Composition routes (NLSpec §6 Table 6-A). Resource payloads come back
// unwrapped, and every deck document read from the server passes the slide
// kit's document check, so callers receive the kit's DeckDocument type.

/** A deck resource (Table 6-G) whose document passed the slide kit's check. */
export type DeckResource = Readonly<
  Omit<GetReportCompositionResponse["data"], "document">
> & { readonly document: DeckDocument };
/** One item of the deck list (REQ-RC-034a): a deck resource without its document. */
export type DeckListItem = Readonly<
  ListReportCompositionsResponse["data"]["composition_resources"][number]
>;
/** One export (REQ-RC-136). */
export type DeckExport = Readonly<GetReportCompositionExportResponse["data"]>;
/** The common Job an export start admits (REQ-RC-130). */
export type DeckExportJob = StartReportCompositionExportResponse["data"];
/** The same Job as the common Job routes read it (Core 01 §3.3.9.1). */
export type DeckExportJobState = GetJobResponse["data"];
export type DeckExportPages = DeckExport["pages"];

export type DeckCreateRequest = {
  readonly client_txn_id: string;
  readonly title?: string;
  readonly document?: DeckDocument;
};
/** Table 6-C: a save names its base version and carries a title, a document or both. */
export type DeckSaveRequest = {
  readonly client_txn_id: string;
  readonly base_draft_version: number;
  readonly title?: string;
  readonly document?: DeckDocument;
};
export type DeckRetireRequest = {
  readonly client_txn_id: string;
  readonly base_draft_version: number;
};
export type DeckExportRequest = {
  readonly client_txn_id: string;
  readonly base_draft_version: number;
  readonly pages: DeckExportPages;
};
export type DeckExportDeleteRequest = { readonly client_txn_id: string };
export type DeckExportCancelRequest = {
  readonly client_txn_id: string;
  readonly reason: null;
};

export type DeckOperationResult<
  T,
  OperationID extends HTTPOperationID,
> = HTTPOperationResult<T, OperationID>;
export type DeckFailure<OperationID extends HTTPOperationID> =
  HTTPOperationError<OperationID>;
export type DeckSaveResult = DeckOperationResult<
  DeckResource,
  "updateReportCompositionDraft"
>;
export type DeckReadResult = DeckOperationResult<
  DeckResource,
  "getReportComposition"
>;
export type ExportContentResult = StoredFileResult;

/** One page of a list route; `nextCursor` asks for the next page. */
export type DeckPage<T> = {
  readonly items: readonly T[];
  readonly nextCursor: string | null;
};
/** The page size the builder asks for (Core 01 cursor paging). */
const deckListPageSize = 50;

export interface ReportCompositionClient {
  list(
    incidentId: string,
    cursor: string | null,
    signal: AbortSignal,
  ): Promise<
    DeckOperationResult<DeckPage<DeckListItem>, "listReportCompositions">
  >;
  create(
    incidentId: string,
    request: DeckCreateRequest,
    signal: AbortSignal,
  ): Promise<DeckOperationResult<DeckResource, "createReportComposition">>;
  read(
    incidentId: string,
    compositionId: string,
    signal: AbortSignal,
  ): Promise<DeckReadResult>;
  save(
    incidentId: string,
    compositionId: string,
    request: DeckSaveRequest,
    signal: AbortSignal,
  ): Promise<DeckSaveResult>;
  retire(
    incidentId: string,
    compositionId: string,
    request: DeckRetireRequest,
    signal: AbortSignal,
  ): Promise<DeckOperationResult<DeckResource, "retireReportComposition">>;
  listExports(
    incidentId: string,
    compositionId: string,
    cursor: string | null,
    signal: AbortSignal,
  ): Promise<
    DeckOperationResult<DeckPage<DeckExport>, "listReportCompositionExports">
  >;
  startExport(
    incidentId: string,
    compositionId: string,
    request: DeckExportRequest,
    signal: AbortSignal,
  ): Promise<
    DeckOperationResult<DeckExportJob, "startReportCompositionExport">
  >;
  /** Reads an export's Job through the common Job route. */
  readExportJob(
    jobId: string,
    signal: AbortSignal,
  ): Promise<DeckOperationResult<DeckExportJobState, "getJob">>;
  /** Asks the common Job route to cancel an export's Job. */
  cancelExportJob(
    jobId: string,
    request: DeckExportCancelRequest,
    signal: AbortSignal,
  ): Promise<DeckOperationResult<DeckExportJobState, "cancelJob">>;
  readExport(
    incidentId: string,
    compositionId: string,
    exportId: string,
    signal: AbortSignal,
  ): Promise<DeckOperationResult<DeckExport, "getReportCompositionExport">>;
  deleteExport(
    incidentId: string,
    compositionId: string,
    exportId: string,
    request: DeckExportDeleteRequest,
    signal: AbortSignal,
  ): Promise<DeckOperationResult<DeckExport, "deleteReportCompositionExport">>;
  /** The content route, for a `Download` link. */
  exportContentHref(
    incidentId: string,
    compositionId: string,
    exportId: string,
  ): string;
  /** Reads an export's PDF into browser memory, typed as a PDF. */
  exportContent(
    incidentId: string,
    compositionId: string,
    exportId: string,
    signal: AbortSignal,
  ): Promise<ExportContentResult>;
}

type Envelope<T> = { readonly data: T };
type PagedEnvelope<T> = {
  readonly data: T;
  readonly meta: {
    readonly paging?: {
      readonly has_more: boolean;
      readonly next_cursor: string | null;
    };
  };
};

function mapData<T, U, OperationID extends HTTPOperationID>(
  result: HTTPOperationResult<Envelope<T>, OperationID>,
  map: (data: T) => U,
): HTTPOperationResult<U, OperationID> {
  return result.ok
    ? { ok: true, status: result.status, payload: map(result.payload.data) }
    : result;
}

/**
 * A list page whose paging does not hold up (Core 01 cursor paging) could
 * repeat or skip items, so it is reported as a broken response.
 */
function deckPage<T, U, OperationID extends HTTPOperationID>(
  operationID: OperationID,
  envelopeSchemaID: string,
  cursor: string | null,
  result: HTTPOperationResult<PagedEnvelope<T>, OperationID>,
  items: (data: T) => readonly U[],
): HTTPOperationResult<DeckPage<U>, OperationID> {
  if (!result.ok) return result;
  const list = items(result.payload.data);
  const paging = result.payload.meta.paging;
  const holds =
    paging !== undefined &&
    (paging.has_more
      ? typeof paging.next_cursor === "string" &&
        paging.next_cursor !== "" &&
        paging.next_cursor !== cursor &&
        list.length > 0
      : paging.next_cursor === null);
  if (!holds)
    return invalidResponse(
      operationID,
      result.status,
      "/meta/paging",
      envelopeSchemaID,
    );
  return {
    ok: true,
    status: result.status,
    payload: {
      items: list,
      nextCursor: paging.has_more ? paging.next_cursor : null,
    },
  };
}

/**
 * The server stores only documents that pass §7 and §13, so a document the
 * kit refuses is a broken response, reported as the transport reports one.
 */
function deckResource<OperationID extends HTTPOperationID>(
  operationID: OperationID,
  result: HTTPOperationResult<
    Envelope<GetReportCompositionResponse["data"]>,
    OperationID
  >,
): HTTPOperationResult<DeckResource, OperationID> {
  if (!result.ok) return result;
  const { document, ...resource } = result.payload.data;
  const check = checkDeckDocument(document as unknown as JSONValue);
  if (check.ok)
    return {
      ok: true,
      status: result.status,
      payload: { ...resource, document: check.deck },
    };
  const pointer = check.details.field
    .replace(/\[(\d+)\]/g, ".$1")
    .split(".")
    .filter((part) => part !== "")
    .map((part) => `/${part}`)
    .join("");
  return invalidResponse(
    operationID,
    result.status,
    `/data/document${pointer}`,
    deckSchemaID,
  );
}

function invalidResponse<OperationID extends HTTPOperationID>(
  operationID: OperationID,
  responseStatus: number,
  instancePath: string,
  schemaID: string,
): HTTPOperationResult<never, OperationID> {
  return {
    ok: false,
    status: 502,
    payload: {
      error: {
        code: "invalid_public_contract_response",
        details: {
          instance_path: instancePath,
          operation_id: operationID,
          response_status: responseStatus,
          schema_id: schemaID,
        },
        message: "The server returned an invalid public contract response.",
        retryable: true,
        status: 502,
      },
    },
  };
}

const pageQuery = (cursor: string | null) => ({
  limit: deckListPageSize,
  ...(cursor === null ? {} : { cursor_token: cursor }),
});

export function exportResourcePath(
  incidentId: string,
  compositionId: string,
  exportId: string,
) {
  return buildHTTPOperationPath("getReportCompositionExport", {
    incident_id: incidentId,
    composition_id: compositionId,
    export_id: exportId,
  });
}

export function createReportCompositionClient(
  apiBase?: string,
  begin?: BeginProtectedRequest,
): ReportCompositionClient {
  const dispatch = protectedJSON(begin);
  const deck = (incidentId: string, compositionId: string) => ({
    incident_id: incidentId,
    composition_id: compositionId,
  });
  const exportPath = (
    incidentId: string,
    compositionId: string,
    exportId: string,
  ) => ({ ...deck(incidentId, compositionId), export_id: exportId });
  const write = (method: string, body: unknown, signal: AbortSignal) => ({
    method,
    body: JSON.stringify(body),
    signal,
  });
  const contentPath = (
    incidentId: string,
    compositionId: string,
    exportId: string,
  ) =>
    apiPath(
      apiBase,
      buildHTTPOperationPath(
        "getReportCompositionExportContent",
        exportPath(incidentId, compositionId, exportId),
      ),
    );
  return {
    list: async (incidentId, cursor, signal) =>
      deckPage(
        "listReportCompositions",
        "cartulary.core_http.ReportCompositionListEnvelope.v1",
        cursor,
        await dispatch({
          apiBase,
          operationID: "listReportCompositions",
          pathParameters: { incident_id: incidentId },
          query: pageQuery(cursor),
          init: { signal, cache: "no-store" },
        }),
        (data) => data.composition_resources,
      ),
    create: async (incidentId, request, signal) =>
      deckResource(
        "createReportComposition",
        await dispatch({
          apiBase,
          operationID: "createReportComposition",
          pathParameters: { incident_id: incidentId },
          init: write("POST", request, signal),
        }),
      ),
    read: async (incidentId, compositionId, signal) =>
      deckResource(
        "getReportComposition",
        await dispatch({
          apiBase,
          operationID: "getReportComposition",
          pathParameters: deck(incidentId, compositionId),
          init: { signal, cache: "no-store" },
        }),
      ),
    save: async (incidentId, compositionId, request, signal) =>
      deckResource(
        "updateReportCompositionDraft",
        await dispatch({
          apiBase,
          operationID: "updateReportCompositionDraft",
          pathParameters: deck(incidentId, compositionId),
          init: write("PATCH", request, signal),
        }),
      ),
    retire: async (incidentId, compositionId, request, signal) =>
      deckResource(
        "retireReportComposition",
        await dispatch({
          apiBase,
          operationID: "retireReportComposition",
          pathParameters: deck(incidentId, compositionId),
          init: write("DELETE", request, signal),
        }),
      ),
    listExports: async (incidentId, compositionId, cursor, signal) =>
      deckPage(
        "listReportCompositionExports",
        "cartulary.core_http.ReportCompositionExportListEnvelope.v1",
        cursor,
        await dispatch({
          apiBase,
          operationID: "listReportCompositionExports",
          pathParameters: deck(incidentId, compositionId),
          query: pageQuery(cursor),
          init: { signal, cache: "no-store" },
        }),
        (data) => data.exports,
      ),
    startExport: async (incidentId, compositionId, request, signal) =>
      mapData(
        await dispatch({
          apiBase,
          operationID: "startReportCompositionExport",
          pathParameters: deck(incidentId, compositionId),
          init: write("POST", request, signal),
        }),
        (data) => data,
      ),
    readExportJob: async (jobId, signal) =>
      mapData(
        await dispatch({
          apiBase,
          operationID: "getJob",
          pathParameters: { job_id: jobId },
          init: { signal, cache: "no-store" },
        }),
        (data) => data,
      ),
    cancelExportJob: async (jobId, request, signal) =>
      mapData(
        await dispatch({
          apiBase,
          operationID: "cancelJob",
          pathParameters: { job_id: jobId },
          init: write("POST", request, signal),
        }),
        (data) => data,
      ),
    readExport: async (incidentId, compositionId, exportId, signal) =>
      mapData(
        await dispatch({
          apiBase,
          operationID: "getReportCompositionExport",
          pathParameters: exportPath(incidentId, compositionId, exportId),
          init: { signal, cache: "no-store" },
        }),
        (data) => data,
      ),
    deleteExport: async (
      incidentId,
      compositionId,
      exportId,
      request,
      signal,
    ) =>
      mapData(
        await dispatch({
          apiBase,
          operationID: "deleteReportCompositionExport",
          pathParameters: exportPath(incidentId, compositionId, exportId),
          init: write("DELETE", request, signal),
        }),
        (data) => data,
      ),
    exportContentHref: contentPath,
    exportContent: async (incidentId, compositionId, exportId, signal) => {
      return protectedRequest(signal, begin, "read", (observer) =>
        readStoredFile(
          "getReportCompositionExportContent",
          contentPath(incidentId, compositionId, exportId),
          "application/pdf",
          signal,
          undefined,
          observer,
        ),
      ).catch(() => ({ kind: "failed", status: null }) as const);
    },
  };
}
