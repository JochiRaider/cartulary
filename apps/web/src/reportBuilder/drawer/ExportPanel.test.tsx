import {
  reportBuilderExportTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { CommonJobResource } from "../../services/commonJobContract";
import type {
  DeckExport,
  ReportCompositionClient,
} from "../../services/reportCompositionClient";
import { BuilderContext, type BuilderServices } from "../builderContext";
import type { DeckView } from "../model/DeckController";
import { deck, incidentId, slide } from "../model/deckModelTestSupport";
import type { SaveState } from "../model/savePolicy";
import { builderServices, renderInBuilder } from "./drawerTestSupport";
import { ExportPanel, ExportRunsProvider } from "./ExportPanel";
import { exportPollInterval } from "./exportRuns";

const compositionId = "70000000-0000-4000-8000-000000000001";
const jobId = "90000000-0000-4000-8000-000000000001";
const userId = "40000000-0000-4000-8000-000000000001";
const exportId = (n: number) =>
  `80000000-0000-4000-8000-${String(n).padStart(12, "0")}`;

const deckView: DeckView = {
  compositionId,
  title: "Incident briefing",
  document: deck(
    { ...slide("s1"), title: "Overview" },
    { ...slide("s2"), title: "Lateral movement" },
  ),
  draftVersion: 7,
  retired: false,
};

const pastExport = (
  n: number,
  overrides: Partial<DeckExport> = {},
): DeckExport => ({
  export_id: exportId(n),
  composition_id: compositionId,
  draft_version: 5,
  document_sha256: "a".repeat(64),
  pages: "slides",
  page_count: 2,
  byte_size: 2048,
  pdf_sha256: "b".repeat(64),
  created_at: `2026-12-1${n}T10:00:00Z`,
  created_by_user_id: userId,
  ...overrides,
});

function job(
  status: CommonJobResource["status"],
  overrides: Partial<CommonJobResource> = {},
): CommonJobResource {
  const terminal = ["succeeded", "failed", "canceled"].includes(status);
  return {
    job_id: jobId,
    scope: { kind: "incident", incident_id: incidentId },
    status,
    status_route: `/api/v1/jobs/${jobId}`,
    cancelable: status === "queued" || status === "running",
    submitted_by_user_id: userId,
    submitted_at: "2026-12-17T00:00:00Z",
    updated_at: "2026-12-17T00:00:05Z",
    started_at: status === "queued" ? null : "2026-12-17T00:00:01Z",
    finished_at: terminal ? "2026-12-17T00:00:05Z" : null,
    retained_until: terminal ? "2026-12-24T00:00:05Z" : null,
    progress: { completed: 0, total: 2 },
    result_summary: null,
    error_summary: null,
    ...overrides,
  } as CommonJobResource;
}

const ok = <T,>(payload: T, status = 200) =>
  ({ ok: true, status, payload }) as const;
const page = (items: DeckExport[], nextCursor: string | null = null) =>
  ok({ items, nextCursor });

function fakeClient(overrides: Partial<Record<string, unknown>> = {}) {
  return {
    listExports: vi.fn(async () => page([pastExport(2), pastExport(1)])),
    startExport: vi.fn(),
    readExportJob: vi.fn(),
    cancelExportJob: vi.fn(),
    deleteExport: vi.fn(async () => ok(pastExport(1))),
    exportContent: vi.fn(async () => ({
      kind: "file",
      file: new Blob(["%PDF"], { type: "application/pdf" }),
    })),
    exportContentHref: (_incident: string, _deck: string, id: string) =>
      `/content/${id}`,
    ...overrides,
  } as unknown as ReportCompositionClient &
    Record<string, ReturnType<typeof vi.fn>>;
}

const saved: SaveState = { label: "Saved" };

function renderPanel(
  services: BuilderServices,
  props: Partial<Parameters<typeof ExportPanel>[0]> = {},
) {
  const element = (extra: Partial<Parameters<typeof ExportPanel>[0]> = {}) => (
    <ExportRunsProvider>
      <ExportPanel
        deck={deckView}
        saveState={saved}
        exportsRevision={0}
        writable
        {...props}
        {...extra}
      />
    </ExportRunsProvider>
  );
  const view = renderInBuilder(element(), services);
  return {
    ...view,
    update: (extra: Partial<Parameters<typeof ExportPanel>[0]>) =>
      view.rerender(element(extra)),
  };
}

// Lets answers and the effects they cause settle.
const flush = () => act(async () => vi.advanceTimersByTimeAsync(0));

describe("Report builder export panel", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    Object.defineProperty(URL, "createObjectURL", {
      configurable: true,
      value: () => "blob:export-pdf",
    });
    Object.defineProperty(URL, "revokeObjectURL", {
      configurable: true,
      value: vi.fn(),
    });
  });

  afterEach(() => {
    cleanup();
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it("lists past exports newest first with time, page choice, Open and Download, and reads them again when the deck's exports change", async () => {
    const client = fakeClient();
    const { update } = renderPanel(builderServices({ client }));
    expect(screen.getByText("Loading exports")).toBeTruthy();
    await flush();
    const rows = screen
      .getByTestId(reportBuilderTestId("export-history"))
      .querySelectorAll("li");
    expect([...rows].map((row) => row.getAttribute("data-testid"))).toEqual([
      reportBuilderExportTestId(exportId(2)),
      reportBuilderExportTestId(exportId(1)),
    ]);
    expect(rows[0]?.textContent).toContain("One page per slide");
    expect(rows[0]?.querySelector("time")?.getAttribute("dateTime")).toBe(
      "2026-12-12T10:00:00Z",
    );
    const download = screen.getByTestId(
      reportBuilderExportTestId(exportId(2), "download"),
    );
    expect(download.getAttribute("href")).toBe(`/content/${exportId(2)}`);
    expect(download.hasAttribute("download")).toBe(true);
    expect(client.listExports).toHaveBeenCalledWith(
      incidentId,
      compositionId,
      null,
      expect.any(AbortSignal),
    );
    update({ exportsRevision: 1 });
    await flush();
    expect(client.listExports).toHaveBeenCalledTimes(2);
  });

  it("starts an export of the saved deck with the chosen pages, shows slides drawn with Cancel and ends with Open and Download", async () => {
    const client = fakeClient({
      listExports: vi.fn(async () => page([pastExport(3)])),
      // A deck of one slide: the progress names its noun in the singular.
      startExport: vi.fn(async () =>
        ok(job("queued", { progress: { completed: 0, total: 1 } }), 202),
      ),
      readExportJob: vi
        .fn()
        .mockResolvedValueOnce(
          ok(job("running", { progress: { completed: 0, total: 1 } })),
        )
        .mockResolvedValueOnce(
          ok(
            job("succeeded", {
              progress: { completed: 1, total: 1 },
              result_summary: {
                code: "composition_exported",
                message: "Exported",
                resource_refs: [
                  {
                    kind: "composition_export",
                    id: exportId(3),
                    route:
                      "/api/v1/incidents/" +
                      incidentId +
                      "/report-compositions/" +
                      compositionId +
                      "/exports/" +
                      exportId(3),
                  },
                ],
              },
            }),
          ),
        ),
    });
    const services = builderServices({ client });
    renderPanel(services);
    await flush();
    fireEvent.click(screen.getByRole("radio", { name: "One page per step" }));
    fireEvent.click(screen.getByRole("button", { name: "Export PDF" }));
    await flush();
    expect(client.startExport).toHaveBeenCalledWith(
      incidentId,
      compositionId,
      expect.objectContaining({ base_draft_version: 7, pages: "steps" }),
      expect.any(AbortSignal),
    );
    expect(services.announce).toHaveBeenCalledWith("Export started");
    expect(screen.queryByRole("button", { name: "Export PDF" })).toBeNull();
    expect(screen.getByRole("button", { name: "Cancel" })).toBeTruthy();

    await act(async () => vi.advanceTimersByTimeAsync(exportPollInterval));
    expect(
      screen.getByTestId(reportBuilderTestId("export-progress")).textContent,
    ).toContain("0 of 1 slide drawn");
    expect(
      screen.getByRole("progressbar", { name: "Slides drawn" }),
    ).toBeTruthy();

    await act(async () => vi.advanceTimersByTimeAsync(exportPollInterval));
    const result = screen.getByTestId(reportBuilderTestId("export-result"));
    expect(result.textContent).toContain("Export ready");
    expect(
      screen
        .getByRole("link", { name: "Download the new export" })
        .getAttribute("href"),
    ).toBe(`/content/${exportId(3)}`);
    expect(services.announce).toHaveBeenLastCalledWith("Export ready");
    // The finished export joins the past exports.
    expect(client.listExports).toHaveBeenCalledTimes(2);
  });

  it("cancels a running export", async () => {
    const client = fakeClient({
      startExport: vi.fn(async () => ok(job("running"), 202)),
      cancelExportJob: vi.fn(async () =>
        ok(job("cancel_requested", { cancelable: false })),
      ),
      readExportJob: vi.fn(async () =>
        ok(
          job("canceled", {
            result_summary: { code: "job_canceled", message: "Canceled" },
          }),
        ),
      ),
    });
    renderPanel(builderServices({ client }));
    await flush();
    fireEvent.click(screen.getByRole("button", { name: "Export PDF" }));
    await flush();
    expect(
      screen.getByTestId(reportBuilderTestId("export-progress")).textContent,
    ).toContain("0 of 2 slides drawn");
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(
      screen
        .getByRole("button", { name: "Canceling…" })
        .hasAttribute("disabled"),
    ).toBe(true);
    await act(async () => vi.advanceTimersByTimeAsync(exportPollInterval));
    expect(client.cancelExportJob).toHaveBeenCalledTimes(1);
    expect(screen.getByText("Export canceled")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Export PDF" })).toBeTruthy();
  });

  it("waits for the deck to save before exporting and names a failing slide", async () => {
    const client = fakeClient({
      startExport: vi.fn(async () => ok(job("queued"), 202)),
      readExportJob: vi.fn(async () =>
        ok(
          job("failed", {
            error_summary: {
              code: "composition_export_failed",
              message: "failed",
              retryable: false,
              details: {
                reason_code: "diagram_unparsable",
                slide_number: 2,
                slide_id: "s2",
              },
            },
          }),
        ),
      ),
    });
    const services = builderServices({ client });
    const { update } = renderPanel(services, {
      saveState: { label: "Syncing" },
    });
    await flush();
    expect(
      screen
        .getByRole("button", { name: "Export PDF" })
        .hasAttribute("disabled"),
    ).toBe(true);
    expect(screen.getByText("Waiting for the deck to save")).toBeTruthy();
    update({ saveState: saved });
    fireEvent.click(screen.getByRole("button", { name: "Export PDF" }));
    await flush();
    await act(async () => vi.advanceTimersByTimeAsync(exportPollInterval));
    const message = "Slide 2, “Lateral movement”: The diagram does not parse.";
    expect(
      screen.getByTestId(reportBuilderTestId("export-failure")).textContent,
    ).toBe(message);
    expect(services.announce).toHaveBeenLastCalledWith(message);
  });

  it("gives viewers past exports only and opens a PDF from memory in a new tab", async () => {
    const client = fakeClient();
    const tab = {
      opener: {} as unknown,
      location: { replace: vi.fn() },
      close: vi.fn(),
    };
    vi.stubGlobal(
      "open",
      vi.fn(() => tab),
    );
    renderPanel(builderServices({ client, writable: false }), {
      writable: false,
    });
    await flush();
    expect(screen.queryByRole("button", { name: "Export PDF" })).toBeNull();
    expect(screen.queryByRole("radio")).toBeNull();
    expect(screen.queryByRole("button", { name: /^Delete/ })).toBeNull();
    fireEvent.click(
      screen.getByTestId(reportBuilderExportTestId(exportId(1), "open")),
    );
    expect(window.open).toHaveBeenCalledWith("", "_blank");
    expect(tab.opener).toBeNull();
    await flush();
    expect(client.exportContent).toHaveBeenCalledWith(
      incidentId,
      compositionId,
      exportId(1),
      expect.any(AbortSignal),
    );
    expect(tab.location.replace).toHaveBeenCalledWith("blob:export-pdf");
    // The file leaves this page's memory once the tab has had time to load it.
    expect(URL.revokeObjectURL).not.toHaveBeenCalled();
    await act(async () => vi.advanceTimersByTimeAsync(60_000));
    expect(URL.revokeObjectURL).toHaveBeenCalledWith("blob:export-pdf");

    vi.stubGlobal(
      "open",
      vi.fn(() => null),
    );
    fireEvent.click(
      screen.getByTestId(reportBuilderExportTestId(exportId(2), "open")),
    );
    expect(
      screen.getByText(
        "The browser blocked the new tab. Use Download instead.",
      ),
    ).toBeTruthy();

    // Closing the panel stops a read still running and closes its tab.
    const pendingTab = { ...tab, close: vi.fn() };
    vi.stubGlobal(
      "open",
      vi.fn(() => pendingTab),
    );
    let reading: AbortSignal | null = null;
    vi.mocked(client.exportContent).mockImplementationOnce(
      (_incident, _composition, _export, signal) => {
        reading = signal;
        return new Promise((resolve) =>
          signal.addEventListener("abort", () =>
            resolve({ kind: "failed", status: null }),
          ),
        );
      },
    );
    fireEvent.click(
      screen.getByTestId(reportBuilderExportTestId(exportId(2), "open")),
    );
    cleanup();
    await flush();
    expect((reading as AbortSignal | null)?.aborted).toBe(true);
    expect(pendingTab.close).toHaveBeenCalled();

    // An earlier PDF cannot open in a recovered workspace even if its
    // transport ignores cancellation and eventually succeeds.
    let finish!: () => void;
    vi.mocked(client.exportContent).mockImplementationOnce(
      (_incident, _composition, _export, signal) => {
        reading = signal;
        return new Promise((resolve) => {
          finish = () => resolve({ kind: "file", file: new Blob(["%PDF"]) });
        });
      },
    );
    const services = builderServices({ client });
    const panel = (accessSuspended: boolean) => (
      <BuilderContext.Provider value={{ ...services, accessSuspended }}>
        <ExportRunsProvider>
          <ExportPanel
            deck={deckView}
            saveState={saved}
            exportsRevision={0}
            writable={false}
          />
        </ExportRunsProvider>
      </BuilderContext.Provider>
    );
    const mounted = render(panel(false));
    await flush();
    fireEvent.click(
      screen.getByTestId(reportBuilderExportTestId(exportId(2), "open")),
    );
    mounted.rerender(panel(true));
    expect((reading as AbortSignal | null)?.aborted).toBe(true);
    mounted.rerender(panel(false));
    finish();
    await flush();
    expect(pendingTab.close).toHaveBeenCalledTimes(2);
    expect(tab.location.replace).toHaveBeenCalledTimes(1);
  });

  it("retires the displayed result after deletion or authoritative eviction", async () => {
    for (const cause of ["delete", "lost", "remote", "evicted"]) {
      const item = pastExport(1);
      const ready = ok(
        job("succeeded", {
          progress: { completed: 2, total: 2 },
          result_summary: {
            code: "composition_exported",
            message: "Ready",
            resource_refs: [
              {
                kind: "composition_export",
                id: item.export_id,
                route:
                  "/api/v1/incidents/" +
                  incidentId +
                  "/report-compositions/" +
                  compositionId +
                  "/exports/" +
                  item.export_id,
              },
            ],
          },
        }),
        202,
      );
      const list = vi.fn(async () => page([item]));
      const remove = vi.fn(async () => ok(item));
      const client = fakeClient({
        listExports: list,
        readExport: vi.fn(async () => ok(item)),
        startExport: vi.fn(async () => ready),
        deleteExport: remove,
      });
      const services = builderServices({ client });
      const view = renderPanel(services);
      await flush();
      fireEvent.click(screen.getByRole("button", { name: "Export PDF" }));
      await flush();
      expect(screen.getByText("Export ready")).toBeTruthy();
      list.mockResolvedValue(
        page(
          cause === "evicted"
            ? Array.from({ length: 20 }, (_, i) => pastExport(i + 2))
            : [],
        ),
      );
      if (cause === "remote") {
        list.mockResolvedValueOnce(page([pastExport(2)], "more"));
        view.update({ exportsRevision: 1 });
        await flush();
        expect(client.readExport).toHaveBeenCalledWith(
          incidentId,
          compositionId,
          item.export_id,
          expect.any(AbortSignal),
        );
        expect(screen.getByText("Export ready")).toBeTruthy();
        list.mockRejectedValueOnce(new Error("lost"));
        view.update({ exportsRevision: 2 });
        await flush();
        expect(
          screen.queryByText("The exported PDF is no longer available."),
        ).toBeNull();
        list.mockResolvedValueOnce(page([item]));
        view.update({ exportsRevision: 3 });
        await flush();
        expect(screen.getByText("Export ready")).toBeTruthy();
      }
      if (cause === "remote" || cause === "evicted") {
        view.update({ exportsRevision: 1 });
      } else {
        if (cause === "lost") remove.mockRejectedValueOnce(new Error("lost"));
        fireEvent.click(
          screen.getByTestId(
            reportBuilderExportTestId(item.export_id, "delete"),
          ),
        );
        fireEvent.click(screen.getByRole("button", { name: "Delete" }));
      }
      await flush();
      expect(screen.queryByText("Export ready")).toBeNull();
      expect(
        screen.queryByRole("link", { name: "Download the new export" }),
      ).toBeNull();
      expect(
        screen.queryByRole("button", { name: "Open the new export" }),
      ).toBeNull();
      cleanup();
    }
  });
  it("requires a fresh editor confirmation after access changes on a retired deck", async () => {
    const client = fakeClient();
    const services = builderServices({ client });
    const panel = (writable: boolean) => (
      <BuilderContext.Provider value={{ ...services, writable }}>
        <ExportRunsProvider>
          <ExportPanel
            deck={{ ...deckView, retired: true }}
            saveState={saved}
            exportsRevision={0}
            writable={false}
          />
        </ExportRunsProvider>
      </BuilderContext.Provider>
    );
    const mounted = render(panel(true));
    await flush();
    const button = reportBuilderExportTestId(exportId(2), "delete");
    expect(screen.queryByRole("radio")).toBeNull();
    fireEvent.click(screen.getByTestId(button));
    mounted.rerender(panel(false));
    expect(screen.queryByText("Delete this export?")).toBeNull();
    expect(screen.queryByTestId(button)).toBeNull();
    mounted.rerender(panel(true));
    expect(screen.queryByText("Delete this export?")).toBeNull();
    fireEvent.click(screen.getByTestId(button));
    fireEvent.click(screen.getByRole("button", { name: "Delete" }));
    await flush();
    expect(client.deleteExport).toHaveBeenCalledTimes(1);
  });

  it("deletes an export after a confirmation whose Cancel takes focus first", async () => {
    const client = fakeClient();
    renderPanel(builderServices({ client }));
    await flush();
    fireEvent.click(
      screen.getByTestId(reportBuilderExportTestId(exportId(2), "delete")),
    );
    expect(screen.getByText("Delete this export?")).toBeTruthy();
    expect(document.activeElement?.textContent).toBe("Cancel");
    fireEvent.click(screen.getByRole("button", { name: "Delete" }));
    await flush();
    expect(client.deleteExport).toHaveBeenCalledWith(
      incidentId,
      compositionId,
      exportId(2),
      { client_txn_id: expect.any(String) },
      expect.any(AbortSignal),
    );
    expect(client.listExports).toHaveBeenCalledTimes(2);
    expect(document.activeElement?.textContent).toBe("Past exports");
  });

  it("offers Retry when past exports cannot be read and asks the workspace to confirm access when refused", async () => {
    const client = fakeClient({
      listExports: vi
        .fn()
        .mockResolvedValueOnce({ ok: false, status: 503, payload: {} })
        .mockResolvedValueOnce(page([])),
    });
    renderPanel(builderServices({ client }));
    await flush();
    expect(screen.getByText("Exports could not be loaded.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    await flush();
    expect(screen.getByText("No exports yet.")).toBeTruthy();
    cleanup();

    const outage = {
      ok: false,
      status: 503,
      payload: { error: { code: "service_unavailable", status: 503 } },
    };
    const pages = vi
      .fn()
      .mockResolvedValueOnce(outage)
      .mockResolvedValueOnce(ok({ items: [pastExport(2)], nextCursor: "more" }))
      .mockResolvedValueOnce(outage)
      .mockResolvedValueOnce({
        ok: false,
        status: 502,
        payload: { error: { code: "invalid_public_contract_response" } },
      })
      .mockResolvedValueOnce(page([pastExport(1)]));
    renderPanel(
      builderServices({ client: fakeClient({ listExports: pages }) }),
    );
    await flush();
    expect(screen.getByText(/temporarily unavailable.*Retry/)).toBeTruthy();
    fireEvent.click(screen.getByText("Retry"));
    await flush();
    // A next page that fails is stated beside its command, which becomes the
    // retry of that read.
    const more = screen.getByText("Show more");
    fireEvent.click(more);
    await flush();
    expect(screen.getByText(/temporarily unavailable.*Retry/)).toBeTruthy();
    expect(screen.queryByText("Show more")).toBeNull();
    expect(screen.getByText("Retry")).toBe(more);
    fireEvent.click(more);
    await flush();
    expect(screen.getByText("More exports could not be loaded.")).toBeTruthy();
    fireEvent.click(screen.getByText("Retry"));
    await flush();
    expect(pages.mock.calls.slice(2).map((call) => call[2])).toEqual([
      "more",
      "more",
      "more",
    ]);
    expect(screen.queryByText("Show more")).toBeNull();
    cleanup();

    const refused = builderServices({
      client: fakeClient({
        listExports: vi.fn(async () => ({
          ok: false,
          status: 403,
          payload: {},
        })),
      }),
    });
    renderPanel(refused);
    await flush();
    expect(
      screen.getByText("You no longer have access to these exports."),
    ).toBeTruthy();
    expect(refused.onAuthorizationDenied).not.toHaveBeenCalled();
    cleanup();
    const listExports = vi
      .fn()
      .mockResolvedValueOnce(ok({ items: [pastExport(2)], nextCursor: "next" }))
      .mockResolvedValueOnce({
        ok: false,
        status: 404,
        payload: { error: { code: "incident_not_found" } },
      });
    renderPanel(builderServices({ client: fakeClient({ listExports }) }));
    await flush();
    fireEvent.click(screen.getByText("Show more"));
    await flush();
    expect(
      screen.getByText("You no longer have access to these exports."),
    ).toBeTruthy();
    expect(screen.queryByText("Show more")).toBeNull();
  });
});
