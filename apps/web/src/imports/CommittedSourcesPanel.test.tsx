import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ImportClient } from "../services/importClient";
import type { CommittedImportSource } from "../services/importContractAdapter";
import { readyExtensionAvailability } from "../testing/extensionAvailabilityTestSupport";
import { jsonResponse } from "../testing/fetchMockTestSupport";
import {
  importTestIds as ids,
  importTestEnvelope,
  importTestMapping,
} from "../testing/workbookImportTestSupport";
import { CommittedSourcesPanel } from "./CommittedSourcesPanel";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});
const source: CommittedImportSource = {
  schema_id: "cartulary.imports.committed_source.v1",
  committed_source_id: ids.unit,
  incident_id: ids.incident,
  content_sha256: "b".repeat(64),
  byte_size: 123,
  source_file_kind: "csv",
  source_media_type: "text/csv",
  original_filename: "<img src=x onerror=alert(1)>.csv",
  parser_profile_id: "cartulary.import.workbook.v2",
  parser_version: "workbook_import_adapter_v2",
  locator_kind: "csv_file",
  locator: "",
  source_rect_a1: "A1:A2",
  header_row_ref: 1,
  data_start_row_ref: 2,
  approved_mapping: {
    ...importTestMapping,
    source_columns: importTestMapping.source_columns.map((column) => ({
      ...column,
    })),
  },
  mapping_fingerprint: "a".repeat(64),
  target_kind: "view_schema",
  target_view_schema_id: "cartulary.view.timeline.v2",
  extension_profile_id: "",
  origin_import_session_id: ids.session,
  origin_import_unit_id: ids.unit,
  created_by_user_id: ids.actor,
  committed_at: "2026-11-06T12:00:00Z",
};
const client = () =>
  new ImportClient({
    availability: readyExtensionAvailability(ids.incident),
    incidentId: ids.incident,
  });

it("inspects distinct application identities and renders source text inertly with deliberate download", async () => {
  const second = { ...source, committed_source_id: ids.secondUnit };
  const summary = (value: CommittedImportSource) => ({
    committed_source_id: value.committed_source_id,
    content_sha256: value.content_sha256,
    original_filename: value.original_filename,
    target_kind: value.target_kind,
    target_view_schema_id: value.target_view_schema_id,
    extension_profile_id: value.extension_profile_id,
    committed_at: value.committed_at,
  });
  const fetch = vi
    .fn()
    .mockResolvedValueOnce(
      jsonResponse({
        data: { committed_sources: [summary(source), summary(second)] },
        meta: {
          request_id: "sources",
          paging: { limit: 50, has_more: false, next_cursor: null },
        },
      }),
    )
    .mockResolvedValueOnce(jsonResponse(importTestEnvelope(second)));
  vi.stubGlobal("fetch", fetch);
  const view = render(
    <CommittedSourcesPanel
      client={client()}
      initialSourceId={null}
      recordId={ids.unit}
    />,
  );
  const buttons = await screen.findAllByRole("button", {
    name: source.original_filename,
  });
  expect(buttons).toHaveLength(2);
  expect(String(fetch.mock.calls[0]?.[0])).toContain(`record_id=${ids.unit}`);
  fireEvent.click(buttons[1] as HTMLElement);
  const download = await screen.findByRole("link", {
    name: "Download original source",
  });
  expect(download.getAttribute("href")).toBe(
    `/api/v1/incidents/${ids.incident}/committed-sources/${ids.secondUnit}/content`,
  );
  expect(view.container.querySelector("img")).toBeNull();
  expect(fetch).toHaveBeenCalledTimes(2);
  expect(screen.getByRole("heading", { name: "Source history" })).toBe(
    document.activeElement,
  );
  expect(screen.getByText(ids.actor)).toBeTruthy();
});

it("appends later pages, keeps the list while a source is open and keeps loaded rows when a later page fails", async () => {
  const named = (id: string, name: string) => ({
    committed_source_id: id,
    content_sha256: source.content_sha256,
    original_filename: name,
    target_kind: source.target_kind,
    target_view_schema_id: source.target_view_schema_id,
    extension_profile_id: source.extension_profile_id,
    committed_at: source.committed_at,
  });
  const page = (
    sources: readonly ReturnType<typeof named>[],
    next: string | null,
  ) =>
    jsonResponse({
      data: { committed_sources: sources },
      meta: {
        request_id: "sources",
        paging: { limit: 50, has_more: next !== null, next_cursor: next },
      },
    });
  let settleSecond!: (value: Response) => void;
  const fetch = vi
    .fn()
    .mockResolvedValueOnce(page([named(ids.unit, "first.csv")], "cursor-2"))
    .mockResolvedValueOnce(
      jsonResponse(
        {
          error: { code: "internal_error", details: {}, retryable: true },
          meta: { request_id: "failed" },
        },
        500,
      ),
    )
    .mockImplementationOnce(
      () =>
        new Promise<Response>((resolve) => {
          settleSecond = resolve;
        }),
    )
    .mockResolvedValueOnce(
      jsonResponse(
        importTestEnvelope({ ...source, committed_source_id: ids.secondUnit }),
      ),
    );
  vi.stubGlobal("fetch", fetch);
  render(<CommittedSourcesPanel client={client()} initialSourceId={null} />);
  const more = await screen.findByRole("button", {
    name: "Load more sources",
  });
  expect(screen.queryByRole("button", { name: "Next sources" })).toBeNull();
  expect(screen.queryByRole("button", { name: "Back to sources" })).toBeNull();

  // A later page that fails keeps the rows already loaded, and its command
  // becomes the retry of that read.
  act(() => more.focus());
  fireEvent.click(more);
  await screen.findByRole("alert");
  expect(screen.getByRole("button", { name: "first.csv" })).toBeTruthy();
  expect(screen.getByRole("button", { name: "Retry" })).toBe(more);
  expect(
    screen.queryByRole("button", { name: "Load more sources" }),
  ).toBeNull();
  expect(document.activeElement).toBe(more);

  // While the page is read the command stays in place and holds focus.
  fireEvent.click(more);
  await waitFor(() => expect(fetch).toHaveBeenCalledTimes(3));
  expect(String(fetch.mock.calls[2]?.[0])).toContain("cursor_token=cursor-2");
  expect(more.isConnected).toBe(true);
  expect(more.textContent).toBe("Load more sources");
  expect(more.getAttribute("aria-busy")).toBe("true");
  expect(more.getAttribute("aria-disabled")).toBe("true");
  expect(more.hasAttribute("disabled")).toBe(false);
  fireEvent.click(more);
  expect(fetch).toHaveBeenCalledTimes(3);
  settleSecond(page([named(ids.secondUnit, "second.csv")], null));

  // The last page goes under the first. No row takes focus: the command
  // keeps it, unavailable, until focus departs.
  const second = await screen.findByRole("button", { name: "second.csv" });
  expect(
    screen
      .getAllByRole("listitem")
      .map((item) => item.querySelector("button")?.textContent),
  ).toEqual(["first.csv", "second.csv"]);
  expect(screen.queryByRole("alert")).toBeNull();
  expect(document.activeElement).toBe(more);
  expect(more.hasAttribute("aria-busy")).toBe(false);
  expect(more.getAttribute("aria-disabled")).toBe("true");
  act(() => second.focus());
  expect(
    screen.queryByRole("button", { name: "Load more sources" }),
  ).toBeNull();

  // Opening a source keeps the list: Back to sources reads nothing again and
  // returns to the row that was opened.
  fireEvent.click(second);
  await screen.findByRole("link", { name: "Download original source" });
  expect(screen.queryByRole("button", { name: "first.csv" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Back to sources" }));
  expect(screen.getByRole("button", { name: "first.csv" })).toBeTruthy();
  expect(document.activeElement).toBe(
    screen.getByRole("button", { name: "second.csv" }),
  );
  expect(fetch).toHaveBeenCalledTimes(4);
});

it("withdraws source details on rejected reads and ignores a detached observation", async () => {
  let settle!: (value: Response) => void;
  const fetch = vi
    .fn()
    .mockImplementationOnce(
      () =>
        new Promise<Response>((resolve) => {
          settle = resolve;
        }),
    )
    .mockResolvedValue(
      jsonResponse(
        {
          error: {
            code: "authorization_denied",
            details: {},
            retryable: false,
          },
          meta: { request_id: "denied" },
        },
        403,
      ),
    );
  vi.stubGlobal("fetch", fetch);
  const view = render(
    <CommittedSourcesPanel client={client()} initialSourceId={ids.unit} />,
  );
  await waitFor(() => expect(fetch).toHaveBeenCalledTimes(1));
  view.unmount();
  render(
    <CommittedSourcesPanel
      client={client()}
      initialSourceId={ids.secondUnit}
    />,
  );
  settle(jsonResponse(importTestEnvelope(source)));
  await screen.findByRole("alert");
  expect(screen.queryByText(source.original_filename)).toBeNull();
  expect(
    screen.queryByRole("link", { name: "Download original source" }),
  ).toBeNull();
  expect(
    screen.getByRole("button", { name: "Retry source read" }),
  ).toBeTruthy();
});
