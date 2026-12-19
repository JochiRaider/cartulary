import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  errorEnvelope,
  workbookQueryMeta,
} from "../testing/workbookFixtureData";
import {
  createIncidentRecordCatalog,
  incidentRecordPageSize,
  recordReadLimit,
} from "./incidentRecordCatalog";

const incidentId = "10000000-0000-4000-8000-000000000001";
const event = "30000000-0000-4000-8000-000000000001";
const host = "30000000-0000-4000-8000-000000000002";
const shot = "30000000-0000-4000-8000-000000000003";
const account = "30000000-0000-4000-8000-000000000004";
const timeline = "cartulary.view.timeline.v2";
const hosts = "cartulary.view.hosts.v1";

function json(body: unknown) {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { "Content-Type": "application/json" },
  });
}

const cell = (value: unknown) => ({ value });

function viewPage(
  viewSchemaId: string,
  rows: readonly { record_id: string; cells: Record<string, unknown> }[],
  paging = {
    limit: incidentRecordPageSize,
    has_more: false,
    next_cursor: null as string | null,
  },
) {
  return json({
    data: {
      incident_id: incidentId,
      view_schema_id: viewSchemaId,
      rows: rows.map((row) => ({ ...row, row_version: 1 })),
    },
    meta: { ...workbookQueryMeta(viewSchemaId), paging },
  });
}

describe("Incident record catalog", () => {
  let fetchMock: ReturnType<typeof vi.fn>;
  const signal = new AbortController().signal;

  beforeEach(() => {
    fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  const body = (call: number) =>
    JSON.parse(
      String((fetchMock.mock.calls[call] as [string, RequestInit])[1].body),
    );

  it("searches a kind's view with its text predicate and reads each record's title, detail, time, attached evidence, sort time, and the resolved hosts and accounts it names, each once", async () => {
    fetchMock.mockResolvedValueOnce(
      viewPage(
        timeline,
        [
          {
            record_id: event,
            cells: {
              "timeline.activity_synopsis_text": cell("Password sprayed"),
              "timeline.device_object_text": cell("WS-114"),
              "timeline.activity_utc_text": cell("2026-11-02 08:14"),
              "timeline.activity_sort_ts": cell("2026-11-02T08:14:00Z"),
              "timeline.host_refs": cell({
                kind: "collection_value_v1",
                ordered: true,
                items: [
                  {
                    item_ref: "m1",
                    item_kind: "unresolved_mention",
                    entity_type: "host",
                    display_text: "WS-115",
                  },
                  {
                    item_ref: "m2",
                    item_kind: "resolved_ref",
                    entity_type: "host",
                    display_text: "WS-114",
                    resolved_record_id: host,
                  },
                  {
                    item_ref: "m3",
                    item_kind: "resolved_ref",
                    entity_type: "host",
                    display_text: "ws-114.corp.example",
                    resolved_record_id: host,
                  },
                ],
              }),
              "timeline.identity_refs": cell({
                kind: "collection_value_v1",
                ordered: true,
                items: [
                  {
                    item_ref: "m4",
                    item_kind: "resolved_ref",
                    entity_type: "identity",
                    display_text: "j.doe",
                    resolved_record_id: account,
                  },
                ],
              }),
              "timeline.attached_evidence_ids": cell({
                kind: "collection_value_v1",
                ordered: false,
                items: [
                  {
                    item_ref: "r1",
                    item_kind: "record_ref",
                    display_text: "Login page",
                    linked_record_id: shot,
                  },
                ],
              }),
            },
          },
        ],
        { limit: incidentRecordPageSize, has_more: true, next_cursor: "next" },
      ),
    );
    const catalog = createIncidentRecordCatalog("/base");
    await expect(
      catalog.search(incidentId, "event", "sprayed WS", "this", signal),
    ).resolves.toEqual({
      kind: "page",
      items: [
        {
          kind: "event",
          recordId: event,
          title: {
            field: "timeline.activity_synopsis_text",
            text: "Password sprayed",
          },
          detail: "WS-114",
          time: {
            field: "timeline.activity_utc_text",
            text: "2026-11-02 08:14",
          },
          body: null,
          fields: {
            "timeline.activity_synopsis_text": "Password sprayed",
            "timeline.activity_utc_text": "2026-11-02 08:14",
          },
          attachedEvidence: [shot],
          sortTs: "2026-11-02T08:14:00Z",
          ends: [
            { kind: "host", recordId: host, displayText: "WS-114" },
            { kind: "account", recordId: account, displayText: "j.doe" },
          ],
        },
      ],
      nextCursor: "next",
    });
    const [url] = fetchMock.mock.calls[0] as [string];
    expect(url).toBe(
      `/base/api/v1/incidents/${incidentId}/views/${timeline}/query`,
    );
    expect(body(0)).toEqual({
      filters: [
        {
          field_key: "timeline.full_text",
          op: "full_text",
          arg: { query: "sprayed WS" },
        },
      ],
      limit: incidentRecordPageSize,
      cursor_token: "this",
    });
  });

  it("lists a kind without a filter when the search has no letter or number, and falls back through a kind's title fields", async () => {
    fetchMock.mockResolvedValueOnce(
      viewPage(hosts, [
        {
          record_id: host,
          cells: {
            "host.display_name": cell("  "),
            "host.hostname": cell("ws-114"),
            "host.fqdn": cell("ws-114.corp.example"),
          },
        },
      ]),
    );
    const page = await createIncidentRecordCatalog().search(
      incidentId,
      "host",
      " -- ",
      null,
      signal,
    );
    expect(page).toEqual({
      kind: "page",
      items: [
        {
          kind: "host",
          recordId: host,
          title: { field: "host.hostname", text: "ws-114" },
          detail: "ws-114.corp.example",
          time: null,
          body: null,
          fields: {
            "host.hostname": "ws-114",
            "host.fqdn": "ws-114.corp.example",
          },
          attachedEvidence: [],
          sortTs: null,
          ends: [],
        },
      ],
      nextCursor: null,
    });
    expect(body(0)).toEqual({ filters: [], limit: incidentRecordPageSize });
  });

  it("reads records by ID with the record-ID predicate in one request, and refuses more IDs than the predicate takes or rows it did not ask for", async () => {
    fetchMock.mockResolvedValueOnce(
      viewPage(hosts, [
        { record_id: host, cells: { "host.display_name": cell("WS-114") } },
      ]),
    );
    const catalog = createIncidentRecordCatalog();
    const read = await catalog.read(
      incidentId,
      "host",
      [host, host, event],
      signal,
    );
    expect(
      read.kind === "page" && read.items.map((item) => item.recordId),
    ).toEqual([host]);
    expect(body(0)).toEqual({
      filters: [
        {
          field_key: "host.record_id",
          op: "eq",
          arg: { values: [host, event] },
        },
      ],
      limit: recordReadLimit,
    });

    const tooMany = Array.from(
      { length: recordReadLimit + 1 },
      (_, index) =>
        `40000000-0000-4000-8000-${String(index).padStart(12, "0")}`,
    );
    await expect(
      catalog.read(incidentId, "host", tooMany, signal),
    ).resolves.toEqual({
      kind: "failed",
    });
    await expect(catalog.read(incidentId, "host", [], signal)).resolves.toEqual(
      {
        kind: "page",
        items: [],
        nextCursor: null,
      },
    );
    expect(fetchMock).toHaveBeenCalledTimes(1);

    fetchMock.mockResolvedValueOnce(
      viewPage(hosts, [{ record_id: event, cells: {} }]),
    );
    await expect(
      catalog.read(incidentId, "host", [host], signal),
    ).resolves.toEqual({
      kind: "failed",
    });
  });

  it("refuses a page for another incident or view, and reports a refused session or hidden incident apart from other failures", async () => {
    const report = vi.fn(() => "reported" as const);
    const protectedCatalog = createIncidentRecordCatalog(
      undefined,
      () => report,
    );
    for (const status of [401, 403]) {
      fetchMock.mockResolvedValueOnce(new Response("{", { status }));
      expect(
        await protectedCatalog.read(incidentId, "event", [event], signal),
      ).toEqual({ kind: "refused" });
    }
    expect(report).toHaveBeenCalledTimes(2);
    const old = vi.fn(() => "obsolete" as const);
    const begin = vi
      .fn(() => report as () => "reported" | "obsolete")
      .mockReturnValueOnce(old);
    fetchMock
      .mockResolvedValueOnce(errorEnvelope("session_required", 401))
      .mockResolvedValueOnce(viewPage(hosts, []));
    const retry = createIncidentRecordCatalog(undefined, begin);
    expect(
      (await retry.search(incidentId, "host", "", null, signal)).kind,
    ).toBe("page");
    expect(old).toHaveBeenCalledOnce();
    const abort = new AbortController();
    fetchMock.mockResolvedValueOnce(new Response(null, { status: 403 }));
    const cancelled = retry.read(incidentId, "host", [host], abort.signal);
    abort.abort();
    await cancelled;
    expect(report).toHaveBeenCalledTimes(2);
    const catalog = createIncidentRecordCatalog();
    fetchMock.mockResolvedValueOnce(viewPage(hosts, []));
    await expect(
      catalog.search(incidentId, "event", "", null, signal),
    ).resolves.toEqual({ kind: "failed" });
    fetchMock.mockResolvedValueOnce(errorEnvelope("incident_not_found", 404));
    await expect(
      catalog.search(incidentId, "note", "plan", null, signal),
    ).resolves.toEqual({ kind: "refused" });
    fetchMock
      .mockResolvedValueOnce(errorEnvelope("service_unavailable", 503))
      .mockResolvedValueOnce(new Response("bad", { status: 503 }))
      .mockResolvedValueOnce(viewPage(hosts, []));
    expect((await catalog.read(incidentId, "host", [host], signal)).kind).toBe(
      "temporary",
    );
    expect((await catalog.read(incidentId, "host", [host], signal)).kind).toBe(
      "failed",
    );
    expect((await catalog.read(incidentId, "host", [host], signal)).kind).toBe(
      "page",
    );
    fetchMock.mockResolvedValueOnce(errorEnvelope("invalid_view_query", 400));
    await expect(
      catalog.search(incidentId, "finding", "plan", null, signal),
    ).resolves.toEqual({ kind: "failed" });
    fetchMock.mockRejectedValueOnce(new Error("offline"));
    await expect(
      catalog.search(incidentId, "account", "", null, signal),
    ).resolves.toEqual({ kind: "failed" });
  });
});
