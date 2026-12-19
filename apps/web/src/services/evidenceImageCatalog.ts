// The incident's evidence as the Report builder's screenshot picker lists it
// (Design §13.2): pages of the Evidence view for the records and their order,
// searched with its text predicate or read by ID with its record-ID predicate
// (Core 01 REQ-01-719, REQ-01-720), each page completed with Evidence's
// preview metadata (Core 01 REQ-01-328a) for the preview kind and
// eligibility. A page that does not hold up is refused rather than shown, as
// the deck client refuses one.

import { fetchHTTPOperation } from "./browserApi";
import { catalogDispatcher, searchableText } from "./catalogRead";
import type { BeginProtectedRequest } from "./protectedRequest";

export const evidenceViewSchemaID = "cartulary.view.evidence.v1";
/** The view page size; Evidence's metadata route takes at most 100 IDs. */
const evidenceCatalogPageSize = 100;

export type EvidencePreviewKind = "image_inline" | "pdf_inline" | "text_inline";

export type EvidencePreviewIneligibility =
  | "no_visible_blob"
  | "blob_pending"
  | "blob_failed"
  | "blob_missing"
  | "evidence_quarantined"
  | "evidence_inconsistent"
  | "unsupported_preview"
  | "preview_payload_too_large";

export type EvidenceCatalogItem = {
  readonly rowVersion: number;
  readonly recordId: string;
  readonly title: string | null;
  readonly previewKind: EvidencePreviewKind | null;
  /** Why Evidence would not preview it, or `null` when it would. */
  readonly ineligible: EvidencePreviewIneligibility | null;
};

export type EvidenceCatalogPage =
  | {
      readonly kind: "page";
      readonly items: readonly EvidenceCatalogItem[];
      readonly nextCursor: string | null;
    }
  /** 401, 403 or a hidden incident: the incident's access must be confirmed. */
  | { readonly kind: "refused" }
  | { readonly kind: "temporary" }
  | { readonly kind: "failed" };

export interface EvidenceImageCatalog {
  /** A page of evidence, matching every word of `search` when it has one. */
  page(
    incidentId: string,
    cursor: string | null,
    signal: AbortSignal,
    search?: string,
  ): Promise<EvidenceCatalogPage>;
  /**
   * The active evidence among `recordIds` (at most evidenceCatalogPageSize),
   * in the view's order; a record that is gone is simply absent.
   */
  read(
    incidentId: string,
    recordIds: readonly string[],
    signal: AbortSignal,
  ): Promise<EvidenceCatalogPage>;
}

const failed = { kind: "failed" } as const;
const previewKinds: ReadonlySet<string> = new Set([
  "image_inline",
  "pdf_inline",
  "text_inline",
]);

export function createEvidenceImageCatalog(
  apiBase?: string,
  begin?: BeginProtectedRequest,
): EvidenceImageCatalog {
  const dispatch = catalogDispatcher(begin);
  const page = async (
    incidentId: string,
    cursor: string | null,
    signal: AbortSignal,
    filters: readonly unknown[],
  ): Promise<EvidenceCatalogPage> => {
    // Linked records and ordinary pages use the same two protected calls.
    // Each carries its own dispatch revision, including later quiet pages.
    const view = await dispatch(signal, (onResponse) =>
      fetchHTTPOperation({
        onResponse,
        apiBase,
        operationID: "queryWorkbookView",
        pathParameters: {
          incident_id: incidentId,
          view_schema_id: evidenceViewSchemaID,
        },
        init: {
          method: "POST",
          body: JSON.stringify({
            limit: evidenceCatalogPageSize,
            ...(filters.length === 0 ? {} : { filters }),
            ...(cursor === null ? {} : { cursor_token: cursor }),
          }),
          signal,
          cache: "no-store",
        },
      }),
    );
    if (view.kind !== "ok") return view;
    const { data, meta } = view.payload;
    const paging = meta.paging;
    const ids = data.rows.map((row) => row.record_id);
    if (
      data.incident_id !== incidentId ||
      data.view_schema_id !== evidenceViewSchemaID ||
      new Set(ids).size !== ids.length ||
      ids.length > evidenceCatalogPageSize ||
      (paging.has_more
        ? paging.next_cursor === null ||
          paging.next_cursor === "" ||
          paging.next_cursor === cursor ||
          ids.length === 0
        : paging.next_cursor !== null)
    )
      return failed;
    const nextCursor = paging.has_more ? paging.next_cursor : null;
    if (ids.length === 0) return { kind: "page", items: [], nextCursor };
    const metadata = await dispatch(signal, (onResponse) =>
      fetchHTTPOperation({
        onResponse,
        apiBase,
        operationID: "queryEvidenceMetadata",
        pathParameters: { incident_id: incidentId },
        init: {
          method: "POST",
          body: JSON.stringify({ record_ids: ids }),
          signal,
          cache: "no-store",
        },
      }),
    );
    if (metadata.kind !== "ok") return metadata;
    const { incident_id, items } = metadata.payload.data;
    if (
      incident_id !== incidentId ||
      items.length !== ids.length ||
      items.some(
        (item, index) =>
          item.record_id !== ids[index] ||
          item.preview_eligibility.eligible !==
            (item.preview_eligibility.reason_code === null) ||
          (item.preview_kind !== null && !previewKinds.has(item.preview_kind)),
      )
    )
      return failed;
    return {
      kind: "page",
      items: items.map((item) => ({
        recordId: item.record_id,
        rowVersion: item.row_version,
        title: item.title,
        previewKind: item.preview_kind as EvidencePreviewKind | null,
        ineligible: item.preview_eligibility
          .reason_code as EvidencePreviewIneligibility | null,
      })),
      nextCursor,
    };
  };
  return {
    page: (incidentId, cursor, signal, search = "") =>
      page(
        incidentId,
        cursor,
        signal,
        searchableText(search)
          ? [
              {
                field_key: "evidence.full_text",
                op: "full_text",
                arg: { query: search },
              },
            ]
          : [],
      ),
    async read(incidentId, recordIds, signal) {
      const unique = [...new Set(recordIds)];
      if (unique.length === 0)
        return { kind: "page", items: [], nextCursor: null };
      if (unique.length > evidenceCatalogPageSize) return failed;
      const found = await page(incidentId, null, signal, [
        { field_key: "evidence.record_id", op: "eq", arg: { values: unique } },
      ]);
      // Every match fits one page; more would mean the filter was ignored.
      if (
        found.kind === "page" &&
        (found.nextCursor !== null ||
          found.items.some((item) => !unique.includes(item.recordId)))
      )
        return failed;
      return found;
    },
  };
}
