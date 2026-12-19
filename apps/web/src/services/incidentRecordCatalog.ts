// The incident's records as the Report builder's Incident panel finds them
// (Design §13.2): one workbook view per kind, searched with the view's text
// predicate and read back by ID with its record-ID predicate (Core 01
// REQ-01-719, REQ-01-720). Screenshots are Evidence's, listed by the
// evidence image catalog. A page that does not hold up is refused rather
// than shown, as the evidence catalog refuses one.

import {
  findingsViewSchemaId,
  hostsViewSchemaId,
  identitiesViewSchemaId,
  listWorkbookSurfaceContracts,
  notesViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";

import { fetchHTTPOperation } from "./browserApi";
import { catalogDispatcher, searchableText } from "./catalogRead";
import type { BeginProtectedRequest } from "./protectedRequest";

export type IncidentRecordKind =
  | "event"
  | "host"
  | "account"
  | "finding"
  | "note";

const incidentRecordKinds: readonly IncidentRecordKind[] = [
  "event",
  "host",
  "account",
  "finding",
  "note",
];

/** A text of a record and the field it was read from, for `sources`. */
export interface RecordText {
  readonly field: string;
  readonly text: string;
}

export interface IncidentRecord {
  readonly kind: IncidentRecordKind;
  readonly recordId: string;
  /** The record's main text: an event's synopsis, a host's name, … */
  readonly title: RecordText | null;
  /** A second line that tells records apart, such as a host name. */
  readonly detail: string | null;
  /** An event's time as the analyst entered it. */
  readonly time: RecordText | null;
  /** A note's body. */
  readonly body: RecordText | null;
  /**
   * The text of every field the title, time and body are read from that has
   * text, as served, by field: what a deck's `sources` entries name.
   */
  readonly fields: Readonly<Record<string, string>>;
  /** The evidence attached to an event, in the event's order. */
  readonly attachedEvidence: readonly string[];
  /** An event's `timeline.activity_sort_ts`, as served. */
  readonly sortTs: string | null;
  /**
   * The hosts and then the accounts an event names, from the resolved items
   * of its `timeline.host_refs` and `timeline.identity_refs` in served
   * order, each record once (Report Composition REQ-RC-143).
   */
  readonly ends: readonly EventEnd[];
}

/** A host or account an event names. */
export interface EventEnd {
  readonly kind: "host" | "account";
  readonly recordId: string;
  /** The reference's display text in the event. */
  readonly displayText: string;
}

export type IncidentRecordPage =
  | {
      readonly kind: "page";
      readonly items: readonly IncidentRecord[];
      readonly nextCursor: string | null;
    }
  /** 401, 403 or a hidden incident: the incident's access must be confirmed. */
  | { readonly kind: "refused" }
  | { readonly kind: "temporary" }
  | { readonly kind: "failed" };

export interface IncidentRecordCatalog {
  /** A page of one kind, matching every word of `search` when it has one. */
  search(
    incidentId: string,
    kind: IncidentRecordKind,
    search: string,
    cursor: string | null,
    signal: AbortSignal,
  ): Promise<IncidentRecordPage>;
  /**
   * The active records among `recordIds` (at most recordReadLimit), in the
   * view's order; one that is gone is simply absent.
   */
  read(
    incidentId: string,
    kind: IncidentRecordKind,
    recordIds: readonly string[],
    signal: AbortSignal,
  ): Promise<IncidentRecordPage>;
}

/**
 * The kinds this deployment offers, in the panel's order: Findings is an
 * optional workbook surface (Core 01 §3.3.11) and appears only when offered.
 */
export function offeredRecordKinds(): readonly IncidentRecordKind[] {
  const offered = new Set(
    listWorkbookSurfaceContracts().map((surface) => surface.viewSchemaId),
  );
  return incidentRecordKinds.filter((kind) =>
    offered.has(kindViews[kind].viewSchemaId),
  );
}

export const incidentRecordPageSize = 50;
/** REQ-01-720: a record-ID filter names 1 to 100 records. */
export const recordReadLimit = 100;

interface KindView {
  readonly viewSchemaId: string;
  readonly prefix: string;
  /** Fields tried in order for the title. */
  readonly title: readonly string[];
  readonly detail: readonly string[];
  readonly time?: readonly string[];
  readonly body?: string;
}

const kindViews: Readonly<Record<IncidentRecordKind, KindView>> = {
  event: {
    viewSchemaId: timelineViewSchemaId,
    prefix: "timeline",
    title: ["timeline.activity_synopsis_text", "timeline.raw_activity_text"],
    detail: ["timeline.device_object_text", "timeline.ip_address_text"],
    time: ["timeline.activity_utc_text", "timeline.activity_local_text"],
  },
  host: {
    viewSchemaId: hostsViewSchemaId,
    prefix: "host",
    title: ["host.display_name", "host.hostname", "host.fqdn"],
    detail: ["host.fqdn", "host.hostname"],
  },
  account: {
    viewSchemaId: identitiesViewSchemaId,
    prefix: "identity",
    title: ["identity.display_name", "identity.upn", "identity.email"],
    detail: ["identity.upn", "identity.email", "identity.sam_account_name"],
  },
  finding: {
    viewSchemaId: findingsViewSchemaId,
    prefix: "finding",
    title: ["finding.statement"],
    detail: [],
  },
  note: {
    viewSchemaId: notesViewSchemaId,
    prefix: "note",
    title: ["note.title"],
    detail: [],
    body: "note.body",
  },
};

/** The field a record's main text is read from first. */
export function recordTitleField(kind: IncidentRecordKind): string {
  return kindViews[kind].title[0] as string;
}

/** The kind whose view holds a field, or null for no kind's field. */
export function recordKindOfField(field: string): IncidentRecordKind | null {
  return (
    incidentRecordKinds.find((kind) =>
      field.startsWith(`${kindViews[kind].prefix}.`),
    ) ?? null
  );
}

const failed = { kind: "failed" } as const;
type Cells = Readonly<Record<string, { readonly value: unknown } | undefined>>;

const text = (cells: Cells, field: string): RecordText | null => {
  const value = cells[field]?.value;
  return typeof value === "string" && value.trim() !== ""
    ? { field, text: value }
    : null;
};
const firstText = (cells: Cells, fields: readonly string[]) => {
  for (const field of fields) {
    const found = text(cells, field);
    if (found) return found;
  }
  return null;
};

function attached(cells: Cells): string[] {
  const value = cells["timeline.attached_evidence_ids"]?.value as
    | { readonly items?: unknown }
    | null
    | undefined;
  if (!value || !Array.isArray(value.items)) return [];
  return value.items.flatMap((item: unknown) => {
    const id = (item as { linked_record_id?: unknown } | null)
      ?.linked_record_id;
    return typeof id === "string" ? [id] : [];
  });
}

function ends(cells: Cells): EventEnd[] {
  const seen = new Set<string>();
  const found: EventEnd[] = [];
  for (const [field, kind] of [
    ["timeline.host_refs", "host"],
    ["timeline.identity_refs", "account"],
  ] as const) {
    const value = cells[field]?.value as
      | { readonly items?: unknown }
      | null
      | undefined;
    if (!value || !Array.isArray(value.items)) continue;
    for (const item of value.items as unknown[]) {
      const ref = item as {
        readonly item_kind?: unknown;
        readonly resolved_record_id?: unknown;
        readonly display_text?: unknown;
      } | null;
      const recordId = ref?.resolved_record_id;
      if (
        ref?.item_kind !== "resolved_ref" ||
        typeof recordId !== "string" ||
        recordId === "" ||
        seen.has(recordId)
      )
        continue;
      seen.add(recordId);
      found.push({
        kind,
        recordId,
        displayText:
          typeof ref.display_text === "string" ? ref.display_text : "",
      });
    }
  }
  return found;
}

function sortTs(cells: Cells): string | null {
  const value = cells["timeline.activity_sort_ts"]?.value;
  return typeof value === "string" && value !== "" ? value : null;
}

function record(
  kind: IncidentRecordKind,
  row: { readonly record_id: string; readonly cells: Cells },
): IncidentRecord {
  const view = kindViews[kind];
  const title = firstText(row.cells, view.title);
  const fields: Record<string, string> = {};
  for (const field of [
    ...view.title,
    ...(view.time ?? []),
    ...(view.body === undefined ? [] : [view.body]),
  ]) {
    const found = text(row.cells, field);
    if (found !== null) fields[field] = found.text;
  }
  const detail = firstText(
    row.cells,
    view.detail.filter((field) => field !== title?.field),
  );
  return {
    kind,
    recordId: row.record_id,
    title,
    detail: detail?.text === title?.text ? null : (detail?.text ?? null),
    time: view.time ? firstText(row.cells, view.time) : null,
    body: view.body ? text(row.cells, view.body) : null,
    fields,
    attachedEvidence: kind === "event" ? attached(row.cells) : [],
    sortTs: kind === "event" ? sortTs(row.cells) : null,
    ends: kind === "event" ? ends(row.cells) : [],
  };
}

export function createIncidentRecordCatalog(
  apiBase?: string,
  begin?: BeginProtectedRequest,
): IncidentRecordCatalog {
  const dispatch = catalogDispatcher(begin);
  const query = async (
    incidentId: string,
    kind: IncidentRecordKind,
    body: Record<string, unknown>,
    cursor: string | null,
    limit: number,
    signal: AbortSignal,
  ): Promise<IncidentRecordPage> => {
    const view = kindViews[kind];
    const result = await dispatch(signal, (onResponse) =>
      fetchHTTPOperation({
        onResponse,
        apiBase,
        operationID: "queryWorkbookView",
        pathParameters: {
          incident_id: incidentId,
          view_schema_id: view.viewSchemaId,
        },
        init: {
          method: "POST",
          body: JSON.stringify({
            ...body,
            limit,
            ...(cursor === null ? {} : { cursor_token: cursor }),
          }),
          signal,
          cache: "no-store",
        },
      }),
    );
    if (result.kind !== "ok") return result;
    const { data, meta } = result.payload;
    const paging = meta.paging;
    const ids = data.rows.map((row) => row.record_id);
    if (
      data.incident_id !== incidentId ||
      data.view_schema_id !== view.viewSchemaId ||
      new Set(ids).size !== ids.length ||
      ids.length > limit ||
      (paging.has_more
        ? paging.next_cursor === null ||
          paging.next_cursor === "" ||
          paging.next_cursor === cursor ||
          ids.length === 0
        : paging.next_cursor !== null)
    )
      return failed;
    return {
      kind: "page",
      items: data.rows.map((row) => record(kind, row)),
      nextCursor: paging.has_more ? paging.next_cursor : null,
    };
  };
  return {
    search(incidentId, kind, search, cursor, signal) {
      const filters = searchableText(search)
        ? [
            {
              field_key: `${kindViews[kind].prefix}.full_text`,
              op: "full_text",
              arg: { query: search },
            },
          ]
        : [];
      return query(
        incidentId,
        kind,
        { filters },
        cursor,
        incidentRecordPageSize,
        signal,
      );
    },
    async read(incidentId, kind, recordIds, signal) {
      const unique = [...new Set(recordIds)];
      if (unique.length === 0)
        return { kind: "page", items: [], nextCursor: null };
      if (unique.length > recordReadLimit) return failed;
      const page = await query(
        incidentId,
        kind,
        {
          filters: [
            {
              field_key: `${kindViews[kind].prefix}.record_id`,
              op: "eq",
              arg: { values: unique },
            },
          ],
        },
        null,
        recordReadLimit,
        signal,
      );
      // Every match fits one page; more would mean the filter was ignored.
      if (
        page.kind === "page" &&
        (page.nextCursor !== null ||
          page.items.some((item) => !unique.includes(item.recordId)))
      )
        return failed;
      return page;
    },
  };
}
