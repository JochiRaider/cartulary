import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  jsonResponse,
  operationErrorResponse,
} from "../testing/fetchMockTestSupport";
import { createReportCompositionClient } from "./reportCompositionClient";

const incidentId = "10000000-0000-4000-8000-000000000001";
const compositionId = "70000000-0000-4000-8000-000000000001";
const exportId = "80000000-0000-4000-8000-000000000001";
const userId = "40000000-0000-4000-8000-000000000001";
const jobId = "90000000-0000-4000-8000-000000000001";
const root = `/api/v1/incidents/${incidentId}/report-compositions`;
const meta = { request_id: "request-test" };
const lastPage = {
  ...meta,
  paging: { limit: 50, has_more: false, next_cursor: null },
};
const morePages = (next: string) => ({
  ...meta,
  paging: { limit: 50, has_more: true, next_cursor: next },
});

const document = {
  schema_id: "cartulary.report_composition.v3",
  slides: [
    {
      slide_id: "s_a",
      title: "One",
      notes: "",
      rows: [
        {
          height: null,
          columns: [
            {
              width: 12,
              blocks: [
                {
                  block_id: "b_a",
                  kind: "text",
                  height: null,
                  step: 0,
                  dimmed: false,
                  sources: [],
                  text: {
                    content: [
                      {
                        kind: "paragraph",
                        lines: [[{ kind: "plain", text: "a" }]],
                      },
                    ],
                    size: "normal",
                  },
                  diagram: null,
                  image: null,
                },
              ],
            },
          ],
        },
      ],
    },
  ],
} as const;
const listed = {
  composition_id: compositionId,
  incident_id: incidentId,
  title: "Deck",
  draft_version: 3,
  document_sha256: "a".repeat(64),
  created_at: "2026-12-17T00:00:00Z",
  updated_at: "2026-12-17T00:00:01Z",
  updated_by_user_id: userId,
  retired_at: null,
};
const deckResource = { ...listed, document };
const exported = {
  export_id: exportId,
  composition_id: compositionId,
  draft_version: 3,
  document_sha256: "a".repeat(64),
  pages: "slides",
  page_count: 1,
  byte_size: 10,
  pdf_sha256: "b".repeat(64),
  created_at: "2026-12-17T00:00:02Z",
  created_by_user_id: userId,
} as const;
const job = {
  job_id: jobId,
  scope: { kind: "incident", incident_id: incidentId },
  status: "queued",
  status_route: `/api/v1/jobs/${jobId}`,
  submitted_by_user_id: userId,
  submitted_at: "2026-12-17T00:00:00Z",
  updated_at: "2026-12-17T00:00:00Z",
  started_at: null,
  finished_at: null,
  retained_until: null,
  progress: { completed: 0, total: 1 },
  cancelable: true,
  result_summary: null,
  error_summary: null,
};

const fetchMock = vi.fn<typeof fetch>();
const signal = () => new AbortController().signal;
const call = (index: number) => {
  const [input, init] = fetchMock.mock.calls[index] ?? [];
  return {
    url: String(input),
    method: init?.method ?? "GET",
    body: init?.body === undefined ? undefined : JSON.parse(String(init.body)),
    cache: init?.cache,
  };
};
beforeEach(() => {
  fetchMock.mockReset();
  vi.stubGlobal("fetch", fetchMock);
});
afterEach(() => vi.unstubAllGlobals());

describe("report composition client", () => {
  const client = createReportCompositionClient();

  it("binds each protected operation to one authority observation including export continuations", async () => {
    const report = vi.fn(() => "reported" as const);
    const guarded = createReportCompositionClient(undefined, () => report);
    const operation = "listReportCompositionExports";
    for (const cursor of [null, "next"]) {
      for (const response of [
        new Response("bad", { status: 401 }),
        new Response("bad", { status: 403 }),
        operationErrorResponse(operation, {
          status: 401,
          code: "session_required",
        }),
        operationErrorResponse(operation, {
          status: 404,
          code: "incident_not_found",
        }),
      ]) {
        report.mockClear();
        fetchMock.mockResolvedValueOnce(response);
        await guarded
          .listExports(incidentId, compositionId, cursor, signal())
          .catch(() => null);
        expect(report).toHaveBeenCalledTimes(1);
      }
      report.mockClear();
      fetchMock.mockResolvedValueOnce(
        operationErrorResponse(operation, { status: 404, code: "not_found" }),
      );
      await guarded.listExports(incidentId, compositionId, cursor, signal());
      expect(report).not.toHaveBeenCalled();
    }
    const obsolete = vi.fn(() => "obsolete" as const);
    let current: () => "obsolete" | "reported" = obsolete;
    const changing = createReportCompositionClient(undefined, () => current);
    fetchMock
      .mockResolvedValueOnce(new Response("bad", { status: 401 }))
      .mockResolvedValueOnce(
        jsonResponse({ data: { exports: [] }, meta: lastPage }),
      );
    const pending = changing.listExports(
      incidentId,
      compositionId,
      "next",
      signal(),
    );
    current = report;
    expect((await pending).ok).toBe(true);
    expect(obsolete).toHaveBeenCalledOnce();
    const stop = new AbortController();
    fetchMock.mockResolvedValueOnce(new Response("bad", { status: 401 }));
    const cancelled = changing.list(incidentId, null, stop.signal);
    stop.abort();
    await cancelled.catch(() => null);
    expect(report).not.toHaveBeenCalled();
    const suspended = createReportCompositionClient(undefined, () => null);
    fetchMock.mockClear();
    await expect(
      suspended.read(incidentId, compositionId, signal()),
    ).rejects.toThrow();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("lists the incident's decks without documents", async () => {
    fetchMock
      .mockResolvedValueOnce(
        jsonResponse({
          data: { composition_resources: [listed] },
          meta: morePages("next-1"),
        }),
      )
      .mockResolvedValueOnce(
        jsonResponse({
          data: { composition_resources: [listed] },
          meta: lastPage,
        }),
      );
    expect(await client.list(incidentId, null, signal())).toEqual({
      ok: true,
      status: 200,
      payload: { items: [listed], nextCursor: "next-1" },
    });
    expect(call(0)).toMatchObject({
      url: `${root}?limit=50`,
      method: "GET",
      cache: "no-store",
    });
    expect(await client.list(incidentId, "next-1", signal())).toEqual({
      ok: true,
      status: 200,
      payload: { items: [listed], nextCursor: null },
    });
    expect(call(1).url).toBe(`${root}?cursor_token=next-1&limit=50`);
    // Paging that would repeat or skip decks is a broken response: none, a
    // next cursor equal to the one asked, or one the paging schema refuses.
    for (const broken of [
      meta,
      morePages("next-1"),
      { ...meta, paging: { limit: 50, has_more: false, next_cursor: "x" } },
    ]) {
      fetchMock.mockResolvedValueOnce(
        jsonResponse({
          data: { composition_resources: [listed] },
          meta: broken,
        }),
      );
      expect(await client.list(incidentId, "next-1", signal())).toMatchObject({
        ok: false,
        status: 502,
        payload: {
          error: {
            code: "invalid_public_contract_response",
            details: {
              instance_path: expect.stringMatching(/^\/meta\/paging/),
            },
          },
        },
      });
    }
  });

  it("reads a deck whose document passes the slide kit's check", async () => {
    fetchMock.mockResolvedValueOnce(jsonResponse({ data: deckResource, meta }));
    expect(await client.read(incidentId, compositionId, signal())).toEqual({
      ok: true,
      status: 200,
      payload: deckResource,
    });
    expect(call(0)).toMatchObject({
      url: `${root}/${compositionId}`,
      cache: "no-store",
    });
  });

  it("reports a document the slide kit refuses as an invalid response", async () => {
    const duplicate = {
      ...document,
      slides: [document.slides[0], document.slides[0]],
    };
    fetchMock.mockResolvedValueOnce(
      jsonResponse({ data: { ...deckResource, document: duplicate }, meta }),
    );
    expect(await client.read(incidentId, compositionId, signal())).toEqual({
      ok: false,
      status: 502,
      payload: {
        error: expect.objectContaining({
          code: "invalid_public_contract_response",
          details: {
            instance_path: "/data/document/slides/1/slide_id",
            operation_id: "getReportComposition",
            response_status: 200,
            schema_id: "cartulary.report_composition.v3",
          },
        }),
      },
    });
  });

  it("creates, saves and retires a deck with the request body as given", async () => {
    fetchMock
      .mockResolvedValueOnce(jsonResponse({ data: deckResource, meta }, 201))
      .mockResolvedValueOnce(jsonResponse({ data: deckResource, meta }))
      .mockResolvedValueOnce(
        jsonResponse({
          data: { ...deckResource, retired_at: "2026-12-17T00:00:03Z" },
          meta,
        }),
      );
    const create = { client_txn_id: "c-1", title: "Deck", document };
    const save = { client_txn_id: "s-1", base_draft_version: 2, document };
    const retire = { client_txn_id: "r-1", base_draft_version: 3 };
    expect((await client.create(incidentId, create, signal())).ok).toBe(true);
    expect(
      (await client.save(incidentId, compositionId, save, signal())).ok,
    ).toBe(true);
    expect(
      await client.retire(incidentId, compositionId, retire, signal()),
    ).toMatchObject({
      ok: true,
      payload: { retired_at: "2026-12-17T00:00:03Z" },
    });
    expect([call(0), call(1), call(2)]).toEqual([
      { url: root, method: "POST", body: create, cache: undefined },
      {
        url: `${root}/${compositionId}`,
        method: "PATCH",
        body: save,
        cache: undefined,
      },
      {
        url: `${root}/${compositionId}`,
        method: "DELETE",
        body: retire,
        cache: undefined,
      },
    ]);
  });

  it("passes a version conflict through with its details", async () => {
    fetchMock.mockResolvedValueOnce(
      operationErrorResponse(
        "updateReportCompositionDraft",
        { code: "conflict", status: 409 },
        {
          details: {
            code: "composition_draft_version_conflict",
            current_draft_version: 4,
          },
        },
      ),
    );
    expect(
      await client.save(
        incidentId,
        compositionId,
        { client_txn_id: "s-1", base_draft_version: 2, title: "x" },
        signal(),
      ),
    ).toMatchObject({
      ok: false,
      status: 409,
      payload: {
        error: {
          code: "conflict",
          details: { current_draft_version: 4 },
        },
      },
    });
  });

  it("lists, starts, reads and deletes exports", async () => {
    fetchMock
      .mockResolvedValueOnce(
        jsonResponse({ data: { exports: [exported] }, meta: lastPage }),
      )
      .mockResolvedValueOnce(jsonResponse({ data: job, meta }, 202))
      .mockResolvedValueOnce(jsonResponse({ data: exported, meta }))
      .mockResolvedValueOnce(jsonResponse({ data: exported, meta }));
    const start = {
      client_txn_id: "e-1",
      base_draft_version: 3,
      pages: "steps",
    } as const;
    expect(
      await client.listExports(incidentId, compositionId, null, signal()),
    ).toMatchObject({
      ok: true,
      payload: { items: [exported], nextCursor: null },
    });
    expect(
      await client.startExport(incidentId, compositionId, start, signal()),
    ).toMatchObject({ ok: true, status: 202, payload: { job_id: jobId } });
    expect(
      await client.readExport(incidentId, compositionId, exportId, signal()),
    ).toMatchObject({ ok: true, payload: exported });
    expect(
      await client.deleteExport(
        incidentId,
        compositionId,
        exportId,
        { client_txn_id: "d-1" },
        signal(),
      ),
    ).toMatchObject({ ok: true, payload: exported });
    const exports = `${root}/${compositionId}/exports`;
    expect([call(0), call(1), call(2), call(3)]).toEqual([
      {
        url: `${exports}?limit=50`,
        method: "GET",
        body: undefined,
        cache: "no-store",
      },
      { url: exports, method: "POST", body: start, cache: undefined },
      {
        url: `${exports}/${exportId}`,
        method: "GET",
        body: undefined,
        cache: "no-store",
      },
      {
        url: `${exports}/${exportId}`,
        method: "DELETE",
        body: { client_txn_id: "d-1" },
        cache: undefined,
      },
    ]);
  });

  it("reads and cancels an export's Job through the common Job routes", async () => {
    const canceling = {
      ...job,
      status: "cancel_requested",
      cancelable: false,
      updated_at: "2026-12-17T00:00:01Z",
    };
    fetchMock
      .mockResolvedValueOnce(jsonResponse({ data: job, meta }))
      .mockResolvedValueOnce(jsonResponse({ data: canceling, meta }));
    expect(await client.readExportJob(jobId, signal())).toMatchObject({
      ok: true,
      payload: job,
    });
    const cancel = { client_txn_id: "c-1", reason: null } as const;
    expect(await client.cancelExportJob(jobId, cancel, signal())).toMatchObject(
      { ok: true, payload: canceling },
    );
    expect([call(0), call(1)]).toEqual([
      {
        url: `/api/v1/jobs/${jobId}`,
        method: "GET",
        body: undefined,
        cache: "no-store",
      },
      {
        url: `/api/v1/jobs/${jobId}/cancel`,
        method: "POST",
        body: cancel,
        cache: undefined,
      },
    ]);
  });

  it("reads an export's PDF into memory typed as a PDF", async () => {
    fetchMock.mockResolvedValueOnce(
      new Response("%PDF-", {
        status: 200,
        headers: { "Content-Type": "application/pdf" },
      }),
    );
    const result = await client.exportContent(
      incidentId,
      compositionId,
      exportId,
      signal(),
    );
    expect(result.kind === "file" && result.file.type).toBe("application/pdf");
    expect(result.kind === "file" && (await result.file.text())).toBe("%PDF-");
    expect(client.exportContentHref(incidentId, compositionId, exportId)).toBe(
      `${root}/${compositionId}/exports/${exportId}/content`,
    );
    expect(call(0)).toMatchObject({
      url: `${root}/${compositionId}/exports/${exportId}/content`,
      cache: "no-store",
    });
  });

  it("refuses export content that is not a PDF or does not arrive", async () => {
    fetchMock
      .mockResolvedValueOnce(
        new Response("<html>", {
          status: 200,
          headers: { "Content-Type": "text/html" },
        }),
      )
      .mockRejectedValueOnce(new TypeError("network"));
    expect(
      await client.exportContent(incidentId, compositionId, exportId, signal()),
    ).toEqual({ kind: "failed", status: 200 });
    expect(
      await client.exportContent(incidentId, compositionId, exportId, signal()),
    ).toEqual({ kind: "failed", status: null });
  });

  it("decodes export errors and distinguishes incident denial from temporary outage", async () => {
    const report = vi.fn(() => "reported" as const);
    const guarded = createReportCompositionClient(undefined, () => report);
    const read = () =>
      guarded.exportContent(incidentId, compositionId, exportId, signal());
    const operation = "getReportCompositionExportContent";
    fetchMock
      .mockResolvedValueOnce(
        operationErrorResponse(operation, {
          code: "service_unavailable",
          status: 503,
        }),
      )
      .mockResolvedValueOnce(new Response("{", { status: 503 }))
      .mockResolvedValueOnce(
        operationErrorResponse(operation, {
          code: "incident_not_found",
          status: 404,
        }),
      )
      .mockResolvedValueOnce(new Response("{", { status: 401 }));
    expect(await read()).toMatchObject({ kind: "failed", temporary: true });
    expect(await read()).toMatchObject({ kind: "failed", invalid: true });
    expect(report).not.toHaveBeenCalled();
    await read();
    expect(report).toHaveBeenCalledOnce();
    await read();
    expect(report).toHaveBeenCalledTimes(2);
  });

  it("prefixes every route with the API base", () => {
    expect(
      createReportCompositionClient("https://api.example/").exportContentHref(
        incidentId,
        compositionId,
        exportId,
      ),
    ).toBe(
      `https://api.example${root}/${compositionId}/exports/${exportId}/content`,
    );
  });
});
