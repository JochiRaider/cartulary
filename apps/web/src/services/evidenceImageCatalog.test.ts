import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  errorEnvelope,
  workbookQueryMeta,
} from "../testing/workbookFixtureData";
import {
  createEvidenceImageCatalog,
  evidenceViewSchemaID,
} from "./evidenceImageCatalog";

const incidentId = "10000000-0000-4000-8000-000000000001";
const first = "20000000-0000-4000-8000-000000000001";
const second = "20000000-0000-4000-8000-000000000002";

function json(body: unknown) {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { "Content-Type": "application/json" },
  });
}

function viewPage(
  ids: readonly string[],
  paging = { limit: 100, has_more: false, next_cursor: null as string | null },
  data: Record<string, unknown> = {},
) {
  return json({
    data: {
      incident_id: incidentId,
      view_schema_id: evidenceViewSchemaID,
      rows: ids.map((record_id) => ({ record_id, row_version: 1, cells: {} })),
      ...data,
    },
    meta: { ...workbookQueryMeta(evidenceViewSchemaID), paging },
  });
}

function metadataItem(
  record_id: string,
  overrides: Record<string, unknown> = {},
) {
  return {
    record_id,
    row_version: 1,
    title: `Screenshot ${record_id.slice(-1)}`,
    lifecycle_state: "available",
    has_blob: true,
    upload_state: "available",
    preview_kind: "image_inline",
    preview_eligibility: { eligible: true, reason_code: null },
    ...overrides,
  };
}

function metadata(items: readonly unknown[], incident = incidentId) {
  return json({
    data: { incident_id: incident, items },
    meta: { request_id: "req-metadata" },
  });
}

describe("Evidence image catalog", () => {
  let fetchMock: ReturnType<typeof vi.fn>;
  const signal = new AbortController().signal;

  beforeEach(() => {
    fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("pages the Evidence view and completes each page with Evidence's preview metadata in view order", async () => {
    fetchMock
      .mockResolvedValueOnce(
        viewPage([first, second], {
          limit: 100,
          has_more: true,
          next_cursor: "next-page",
        }),
      )
      .mockResolvedValueOnce(
        metadata([
          metadataItem(first),
          metadataItem(second, {
            title: null,
            preview_kind: "pdf_inline",
            preview_eligibility: {
              eligible: false,
              reason_code: "unsupported_preview",
            },
          }),
        ]),
      );
    const page = await createEvidenceImageCatalog("/base").page(
      incidentId,
      "this-page",
      signal,
    );
    expect(page).toEqual({
      kind: "page",
      items: [
        {
          recordId: first,
          title: "Screenshot 1",
          previewKind: "image_inline",
          rowVersion: 1,
          ineligible: null,
        },
        {
          recordId: second,
          title: null,
          previewKind: "pdf_inline",
          rowVersion: 1,
          ineligible: "unsupported_preview",
        },
      ],
      nextCursor: "next-page",
    });
    const [viewURL, viewInit] = fetchMock.mock.calls[0] as [
      string,
      RequestInit,
    ];
    expect(viewURL).toBe(
      `/base/api/v1/incidents/${incidentId}/views/${evidenceViewSchemaID}/query`,
    );
    expect(viewInit.method).toBe("POST");
    expect(JSON.parse(String(viewInit.body))).toEqual({
      limit: 100,
      cursor_token: "this-page",
    });
    const [metadataURL, metadataInit] = fetchMock.mock.calls[1] as [
      string,
      RequestInit,
    ];
    expect(metadataURL).toBe(
      `/base/api/v1/incidents/${incidentId}/evidence-metadata`,
    );
    expect(JSON.parse(String(metadataInit.body))).toEqual({
      record_ids: [first, second],
    });
  });

  it("returns an empty last page without asking for metadata", async () => {
    fetchMock.mockResolvedValueOnce(viewPage([]));
    expect(
      await createEvidenceImageCatalog().page(incidentId, null, signal),
    ).toEqual({ kind: "page", items: [], nextCursor: null });
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(
      JSON.parse(
        String((fetchMock.mock.calls[0] as [string, RequestInit])[1].body),
      ),
    ).toEqual({ limit: 100 });
  });

  it("searches with Evidence's text predicate and reads chosen records with its record-ID predicate", async () => {
    const catalog = createEvidenceImageCatalog();
    fetchMock
      .mockResolvedValueOnce(viewPage([first]))
      .mockResolvedValueOnce(metadata([metadataItem(first)]));
    const found = await catalog.page(incidentId, null, signal, "login page");
    expect(
      found.kind === "page" && found.items.map((item) => item.recordId),
    ).toEqual([first]);
    expect(
      JSON.parse(
        String((fetchMock.mock.calls[0] as [string, RequestInit])[1].body),
      ),
    ).toEqual({
      limit: 100,
      filters: [
        {
          field_key: "evidence.full_text",
          op: "full_text",
          arg: { query: "login page" },
        },
      ],
    });

    fetchMock
      .mockResolvedValueOnce(viewPage([second]))
      .mockResolvedValueOnce(metadata([metadataItem(second)]));
    const read = await catalog.read(
      incidentId,
      [second, first, second],
      signal,
    );
    expect(
      read.kind === "page" && read.items.map((item) => item.recordId),
    ).toEqual([second]);
    expect(
      JSON.parse(
        String((fetchMock.mock.calls[2] as [string, RequestInit])[1].body),
      ),
    ).toEqual({
      limit: 100,
      filters: [
        {
          field_key: "evidence.record_id",
          op: "eq",
          arg: { values: [second, first] },
        },
      ],
    });
    expect(await catalog.read(incidentId, [], signal)).toEqual({
      kind: "page",
      items: [],
      nextCursor: null,
    });
    expect(fetchMock).toHaveBeenCalledTimes(4);
    fetchMock.mockResolvedValueOnce(viewPage([second]));
    expect(await catalog.read(incidentId, [first], signal)).toEqual({
      kind: "failed",
    });
  });

  it("observes denial before parsing either response and reports once", async () => {
    const report = vi.fn();
    const catalog = createEvidenceImageCatalog(undefined, () => report);
    for (const metadata of [false, true]) {
      for (const status of [401, 403]) {
        for (const body of [null, "{", "<html>Denied</html>"]) {
          report.mockClear();
          if (metadata) fetchMock.mockResolvedValueOnce(viewPage([first]));
          fetchMock.mockResolvedValueOnce(
            new Response(body, {
              status,
              headers: {
                "Content-Type": body === "{" ? "application/json" : "text/html",
              },
            }),
          );
          expect(await catalog.read(incidentId, [first], signal)).toEqual({
            kind: "refused",
          });
          expect(report).toHaveBeenCalledTimes(1);
        }
      }
    }
  });

  it("reports a permission refusal from either read and a failure for anything else", async () => {
    const old = vi.fn();
    const current = vi.fn();
    let report: typeof old | null = old;
    const catalog = createEvidenceImageCatalog(undefined, () => report);
    fetchMock.mockResolvedValueOnce(errorEnvelope("session_required", 401));
    const pending = catalog.page(incidentId, "next", signal);
    report = current;
    expect(await pending).toEqual({ kind: "refused" });
    expect(old).toHaveBeenCalledTimes(1);
    expect(current).not.toHaveBeenCalled();

    // The shell accepted newer authority without a suspension. Repeat
    // only the obsolete metadata request under that authority.
    const obsolete = vi.fn(() => "obsolete" as const);
    fetchMock
      .mockImplementationOnce(() => {
        report = obsolete;
        return Promise.resolve(viewPage([first]));
      })
      .mockImplementationOnce(() => {
        report = current;
        return Promise.resolve(errorEnvelope("session_required", 401));
      })
      .mockResolvedValueOnce(metadata([metadataItem(first)]));
    expect(await catalog.page(incidentId, "next", signal)).toMatchObject({
      kind: "page",
      items: [{ recordId: first }],
    });
    expect(obsolete).toHaveBeenCalledTimes(1);
    expect(current).not.toHaveBeenCalled();
    report = obsolete;
    fetchMock
      .mockResolvedValueOnce(errorEnvelope("incident_not_found", 404))
      .mockResolvedValueOnce(errorEnvelope("incident_not_found", 404));
    expect(await catalog.read(incidentId, [first], signal)).toEqual({
      kind: "failed",
    });
    expect(obsolete).toHaveBeenCalledTimes(3);
    report = current;
    fetchMock
      .mockResolvedValueOnce(errorEnvelope("service_unavailable", 503))
      .mockResolvedValueOnce(viewPage([first]))
      .mockResolvedValueOnce(errorEnvelope("service_unavailable", 503))
      .mockResolvedValueOnce(new Response("bad", { status: 503 }))
      .mockRejectedValueOnce(new Error("transport"))
      .mockResolvedValueOnce(viewPage([first]))
      .mockResolvedValueOnce(metadata([metadataItem(first)]));
    for (const kind of ["temporary", "temporary", "failed", "failed", "page"])
      expect((await catalog.page(incidentId, "next", signal)).kind).toBe(kind);
    expect(current).not.toHaveBeenCalled();

    fetchMock
      .mockResolvedValueOnce(viewPage([]))
      .mockResolvedValueOnce(errorEnvelope("session_required", 401));
    expect(await catalog.page(incidentId, null, signal)).toMatchObject({
      kind: "page",
    });
    expect(await catalog.read(incidentId, [first], signal)).toEqual({
      kind: "refused",
    });
    expect(current).toHaveBeenCalledTimes(1);
    fetchMock.mockResolvedValueOnce(errorEnvelope("session_required", 401));
    expect(await catalog.page(incidentId, null, signal)).toEqual({
      kind: "refused",
    });
    fetchMock.mockResolvedValueOnce(errorEnvelope("incident_not_found", 404));
    expect(await catalog.page(incidentId, null, signal)).toEqual({
      kind: "refused",
    });
    fetchMock
      .mockResolvedValueOnce(viewPage([first]))
      .mockResolvedValueOnce(errorEnvelope("csrf_verification_failed", 403));
    expect(await catalog.page(incidentId, null, signal)).toEqual({
      kind: "refused",
    });
    fetchMock
      .mockResolvedValueOnce(viewPage([first]))
      .mockResolvedValueOnce(errorEnvelope("evidence_record_not_found", 404));
    expect(await catalog.page(incidentId, null, signal)).toEqual({
      kind: "failed",
    });
    fetchMock.mockResolvedValueOnce(errorEnvelope("internal_error", 500));
    expect(await catalog.page(incidentId, null, signal)).toEqual({
      kind: "failed",
    });
    fetchMock.mockRejectedValueOnce(new TypeError("network"));
    expect(await catalog.page(incidentId, null, signal)).toEqual({
      kind: "failed",
    });
    expect(current).toHaveBeenCalledTimes(4);
    const aborted = new AbortController();
    fetchMock.mockResolvedValueOnce(errorEnvelope("session_required", 401));
    const stale = catalog.read(incidentId, [second], aborted.signal);
    aborted.abort();
    await stale;
    expect(current).toHaveBeenCalledTimes(4);
    for (const metadata of [false, true]) {
      current.mockClear();
      if (metadata) fetchMock.mockResolvedValueOnce(viewPage([first]));
      fetchMock.mockResolvedValueOnce(
        errorEnvelope("credential_bootstrap_rejected", 409),
      );
      expect(await catalog.page(incidentId, null, signal)).toEqual({
        kind: "refused",
      });
      expect(current).toHaveBeenCalledOnce();
    }
    report = null;
    fetchMock.mockClear();
    await catalog.page(incidentId, null, signal);
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("refuses a page that names another incident, repeats a record, breaks paging or does not match its metadata", async () => {
    const catalog = createEvidenceImageCatalog();
    const broken: (() => void)[] = [
      () =>
        fetchMock.mockResolvedValueOnce(
          viewPage([first], undefined, {
            incident_id: "10000000-0000-4000-8000-000000000009",
          }),
        ),
      () => fetchMock.mockResolvedValueOnce(viewPage([first, first])),
      () =>
        fetchMock.mockResolvedValueOnce(
          viewPage([first], { limit: 100, has_more: true, next_cursor: null }),
        ),
      () =>
        fetchMock.mockResolvedValueOnce(
          viewPage([first], {
            limit: 100,
            has_more: true,
            next_cursor: "same",
          }),
        ),
      () =>
        fetchMock.mockResolvedValueOnce(
          viewPage([], { limit: 100, has_more: true, next_cursor: "more" }),
        ),
      () =>
        fetchMock.mockResolvedValueOnce(
          viewPage([first], {
            limit: 100,
            has_more: false,
            next_cursor: "stray",
          }),
        ),
      () =>
        fetchMock
          .mockResolvedValueOnce(viewPage([first, second]))
          .mockResolvedValueOnce(
            metadata([metadataItem(second), metadataItem(first)]),
          ),
      () =>
        fetchMock
          .mockResolvedValueOnce(viewPage([first]))
          .mockResolvedValueOnce(
            metadata(
              [metadataItem(first)],
              "10000000-0000-4000-8000-000000000009",
            ),
          ),
      () =>
        fetchMock
          .mockResolvedValueOnce(viewPage([first]))
          .mockResolvedValueOnce(
            metadata([
              metadataItem(first, {
                preview_eligibility: {
                  eligible: true,
                  reason_code: "blob_failed",
                },
              }),
            ]),
          ),
    ];
    for (const [index, arrange] of broken.entries()) {
      fetchMock.mockReset();
      arrange();
      expect(
        await catalog.page(incidentId, "same", signal),
        `case ${index}`,
      ).toEqual({ kind: "failed" });
    }
  });
});
