import {
  cellPresenceMarkerTestId,
  gridRowTestId,
  gridRowVersionAttribute,
  gridShellTestId,
  rowCellTestId,
  rowInspectButtonTestId,
  saveStateActionButtonTestId,
  saveStateTestId,
  timelineScalarEditorTestId,
  workbookConflictControlTestId,
  workbookConflictLocalValueTestId,
  workbookConflictResolverTestId,
  workbookConflictSavedValueTestId,
  workbookConflictSummaryTestId,
  workbookEditRecoveryDiscardButtonTestId,
  workbookEditRecoveryRetryButtonTestId,
  workbookEditRecoveryTestId,
  workbookPresenceSummaryTestId,
  workbookRowContextMenuTestId,
} from "@cartulary/ui-contracts";
import {
  act,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { deferred } from "../testing/fetchMockTestSupport";
import { TimelineWorkbookRuntimeFixture } from "../testing/TimelineWorkbookRuntimeFixture";
import {
  changeInputValue,
  changeQueuedCellValue,
  cleanupTimelineWorkbookTestGlobals,
  extractTimelineConflictResolutionBody,
  extractTimelineRecordPatchBody,
  findWorkbookCell,
  flushWorkbookAsync,
  installTimelineWorkbookTestGlobals,
  latestTimelineWebSocket,
  routeTimelineWorkbookFetchMock,
  type TimelineWorkbookFetchMock,
  timelineRecordPatchCallURLs,
  waitForPendingQueueState,
  waitForTimelineConflictResolutionCalls,
  waitForTimelineRecordPatchCalls,
  workbookDisplayCell,
} from "../testing/timelineWorkbookTestSupport";
import {
  buildRecordChangedPayload,
  errorEnvelope,
  successEnvelope,
  timelineRow,
} from "../testing/workbookFixtureData";
import { createWorkbookPendingMutationAdapter } from "./adapters/createWorkbookPendingMutationAdapter";
import { timelineViewSchemaId } from "./models/workbookSurfaceRegistry";
import { createBrowserSecureTransactionIdPort } from "./mutations/secureTransactionId";
import { createWorkbookMutationRuntime } from "./runtime/createWorkbookMutationRuntime";
import { pendingReplayCapacity } from "./runtime/pending/workbookPendingQueue";

vi.mock(
  "@cartulary/grid-adapter",
  async () => import("@cartulary/grid-adapter/test-support"),
);

async function openConflictRecovery() {
  await waitFor(() =>
    expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Conflict"),
  );
  fireEvent.click(screen.getByTestId(saveStateActionButtonTestId()));
}

describe("workbook collaboration coverage", () => {
  let fetchMock: TimelineWorkbookFetchMock;

  beforeEach(() => {
    fetchMock = installTimelineWorkbookTestGlobals();
  });

  afterEach(() => {
    cleanupTimelineWorkbookTestGlobals();
  });

  function retryableErrorEnvelope(code: string, status: number) {
    return new Response(
      JSON.stringify({
        error: {
          status,
          code,
          message: code,
          request_id: "req-retryable-error",
          retryable: true,
          details: {},
        },
      }),
      {
        status,
        headers: { "Content-Type": "application/json" },
      },
    );
  }

  it("presence indicators render from keyed socket state without changing save-state", async () => {
    vi.spyOn(Date, "now").mockReturnValue(Date.parse("2026-05-05T12:00:00Z"));
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 1,
            summary: "Presence base",
            captureState: "rough",
          }),
        ],
      }),
    );

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    const activatedEditor = await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    );
    fireEvent.keyDown(activatedEditor, { key: "Escape" });
    await waitFor(() => {
      expect(latestTimelineWebSocket()).not.toBeNull();
    });
    const socket = latestTimelineWebSocket();
    await waitFor(() => {
      expect(socket?.sentMessages.length).toBeGreaterThan(0);
    });
    socket?.emit({
      type: "hello_ack",
      payload: {
        connection_id: "self-connection",
        resume_token: "resume-presence",
        server_time: "2026-07-13T12:00:00Z",
        heartbeat_interval_ms: 15_000,
        presence_ttl_ms: 45_000,
        resume_window_ms: 300_000,
      },
    });
    socket?.emit({
      type: "presence_snapshot",
      payload: {
        presences: [
          {
            connection_id: "self-connection",
            user_id: "self-user",
            display_name: "Self Analyst",
            sheet_ref: { kind: "view_schema", id: timelineViewSchemaId },
            record_id: "20000000-0000-4000-8000-000000000001",
            mode: "editing",
            field_key: "timeline.activity_synopsis_text",
            observed_at: "2026-05-05T12:00:00Z",
            expires_at: "2026-05-05T12:01:00Z",
          },
          {
            connection_id: "other-connection",
            user_id: "other-user",
            display_name: "Other Analyst",
            sheet_ref: { kind: "view_schema", id: timelineViewSchemaId },
            record_id: "20000000-0000-4000-8000-000000000001",
            mode: "editing",
            field_key: "timeline.activity_synopsis_text",
            observed_at: "2026-05-05T12:00:00Z",
            expires_at: "2026-05-05T12:01:00Z",
          },
          {
            connection_id: "saved-view-connection",
            user_id: "saved-view-user",
            display_name: "Saved View Analyst",
            sheet_ref: { kind: "saved_view", id: timelineViewSchemaId },
            record_id: "20000000-0000-4000-8000-000000000001",
            mode: "editing",
            field_key: "timeline.activity_synopsis_text",
            observed_at: "2026-05-05T12:00:00Z",
            expires_at: "2026-05-05T12:01:00Z",
          },
        ],
      },
    });

    await waitFor(() => {
      expect(
        screen.getByTestId(workbookPresenceSummaryTestId()).textContent,
      ).toContain("OA");
    });
    expect(
      screen.getByTestId(workbookPresenceSummaryTestId()).textContent,
    ).not.toContain("SV");
    await waitFor(() => {
      expect(
        screen.getByTestId(
          cellPresenceMarkerTestId(
            "20000000-0000-4000-8000-000000000001",
            "timeline.activity_synopsis_text",
          ),
        ).textContent,
      ).toContain("OA");
    });
    expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Saved");

    socket?.emit({
      type: "presence_delta",
      payload: {
        delta_kind: "remove",
        presence: { connection_id: "other-connection" },
      },
    });
    await waitFor(() => {
      expect(
        screen.getByTestId(workbookPresenceSummaryTestId()).textContent,
      ).not.toContain("OA");
    });
  });

  it("keeps Timeline row actions and their focus across a collaboration re-establishment without an authority change", async () => {
    const recordId = "20000000-0000-4000-8000-000000000001";
    const helloAck = (connectionId: string) => ({
      type: "hello_ack",
      payload: {
        connection_id: connectionId,
        resume_token: `resume-${connectionId}`,
        server_time: "2026-07-13T12:00:00Z",
        heartbeat_interval_ms: 15_000,
        presence_ttl_ms: 45_000,
        resume_window_ms: 300_000,
      },
    });
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId,
            rowVersion: 1,
            summary: "Reconnect base",
            captureState: "rough",
          }),
        ],
      }),
    );
    render(
      <TimelineWorkbookRuntimeFixture
        incidentId="10000000-0000-4000-8000-000000000001"
        currentIncidentRole="admin"
      />,
    );
    const summaryCell = await screen.findByTestId(
      rowCellTestId(recordId, "timeline.activity_synopsis_text"),
    );
    await waitFor(() => {
      expect(latestTimelineWebSocket()?.sentMessages.length).toBeGreaterThan(0);
    });
    const first = latestTimelineWebSocket();
    act(() => first?.emit(helloAck("first-connection")));

    summaryCell.focus();
    fireEvent.keyDown(summaryCell, { key: "F10", shiftKey: true });
    const menu = await screen.findByTestId(
      workbookRowContextMenuTestId(timelineViewSchemaId, recordId),
    );
    const inspect = screen.getByTestId(rowInspectButtonTestId(recordId));
    expect(document.activeElement).toBe(inspect);

    // A transient close (for example a slow-consumer reset) reconnects at
    // once; the server re-derives authorization but reports no new authority.
    const random = vi.spyOn(Math, "random").mockReturnValue(0);
    try {
      act(() => first?.close());
      await waitFor(() => {
        const next = latestTimelineWebSocket();
        expect(next).not.toBe(first);
        expect(next?.sentMessages.length).toBeGreaterThan(0);
      });
    } finally {
      random.mockRestore();
    }
    expect(
      screen.getByTestId(
        workbookRowContextMenuTestId(timelineViewSchemaId, recordId),
      ),
    ).toBe(menu);
    act(() => latestTimelineWebSocket()?.emit(helloAck("second-connection")));
    await act(async () => {
      await Promise.resolve();
    });

    expect(
      screen.getByTestId(
        workbookRowContextMenuTestId(timelineViewSchemaId, recordId),
      ),
    ).toBe(menu);
    expect(document.activeElement).toBe(inspect);
    fireEvent.keyDown(inspect, { key: "Escape" });
    await waitFor(() => {
      expect(
        screen.queryByTestId(
          workbookRowContextMenuTestId(timelineViewSchemaId, recordId),
        ),
      ).toBeNull();
    });
    expect(document.activeElement?.contains(summaryCell)).toBe(true);
  });

  it("applies sparse live patches by record_id without moving an active cell draft", async () => {
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 1,
            summary: "Local base",
            details: "Old details",
            captureState: "rough",
          }),
        ],
      }),
    );

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    const input = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    input.focus();
    await changeInputValue(input, "Unsaved local");
    latestTimelineWebSocket()?.emit({
      type: "record_changed",
      stream_seq: 1,
      payload: buildRecordChangedPayload({
        recordId: "20000000-0000-4000-8000-000000000001",
        rowVersion: 2,
        clientTxnId: "remote-patch",
        changedFieldKeys: ["timeline.raw_activity_text"],
        affectedViews: [
          {
            view_schema_id: timelineViewSchemaId,
            change_kind: "patch",
            patch_cells: {
              record_id: "20000000-0000-4000-8000-000000000001",
              row_version: 2,
              cells: {
                "timeline.raw_activity_text": { value: "Remote details" },
              },
            },
          },
        ],
      }),
    });

    await waitFor(() => {
      expect(
        screen
          .getByTestId(
            gridRowTestId(
              timelineViewSchemaId,
              "20000000-0000-4000-8000-000000000001",
            ),
          )
          .getAttribute(gridRowVersionAttribute),
      ).toBe("2");
    });
    expect(input.value).toBe("Unsaved local");
    expect(document.activeElement).toBe(input);
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it("refreshes once for a first out-of-window Timeline sighting and not for later placement-neutral patches", async () => {
    const incidentId = "10000000-0000-4000-8000-000000000001";
    const visibleRecordId = "20000000-0000-4000-8000-000000000001";
    const outsideRecordId = "20000000-0000-4000-8000-000000000099";
    fetchMock.mockImplementation(async () =>
      successEnvelope({
        incident_id: incidentId,
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: visibleRecordId,
            rowVersion: 1,
            summary: "Visible base",
            captureState: "rough",
          }),
        ],
      }),
    );
    const timelineQueries = () =>
      fetchMock.mock.calls.filter(([input]) =>
        (input instanceof Request ? input.url : String(input)).endsWith(
          `/views/${timelineViewSchemaId}/query`,
        ),
      ).length;
    const emitOutsidePatch = (rowVersion: number, streamSeq: number) =>
      latestTimelineWebSocket()?.emit({
        type: "record_changed",
        stream_seq: streamSeq,
        payload: buildRecordChangedPayload({
          recordId: outsideRecordId,
          rowVersion,
          clientTxnId: `remote-outside-${rowVersion}`,
          changedFieldKeys: ["timeline.data_source_text"],
          affectedViews: [
            {
              view_schema_id: timelineViewSchemaId,
              change_kind: "patch",
              patch_cells: {
                record_id: outsideRecordId,
                row_version: rowVersion,
                cells: {
                  "timeline.data_source_text": {
                    value: `Remote ${rowVersion}`,
                  },
                },
              },
            },
          ],
        }),
      });
    const settle = (ms: number) =>
      act(async () => {
        await new Promise((resolve) => setTimeout(resolve, ms));
      });

    render(<TimelineWorkbookRuntimeFixture incidentId={incidentId} />);
    await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      visibleRecordId,
      "timeline.activity_synopsis_text",
    );
    expect(timelineQueries()).toBe(1);

    // A first sighting may be a remote create, so the window is reconciled once.
    act(() => {
      emitOutsidePatch(2, 1);
    });
    await waitFor(() => expect(timelineQueries()).toBe(2));
    await settle(20);

    act(() => {
      emitOutsidePatch(3, 2);
      emitOutsidePatch(4, 3);
    });
    await settle(50);
    expect(timelineQueries()).toBe(2);
    expect(
      screen.queryByTestId(
        gridRowTestId(timelineViewSchemaId, outsideRecordId),
      ),
    ).toBeNull();
    expect(
      screen
        .getByTestId(gridRowTestId(timelineViewSchemaId, visibleRecordId))
        .getAttribute(gridRowVersionAttribute),
    ).toBe("1");
  });

  it("keeps the grid visible, conflict unresolved, and focus bound to the same cell", async () => {
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 1,
            summary: "Saved base",
            captureState: "rough",
          }),
        ],
      }),
    );
    fetchMock.mockResolvedValueOnce(
      errorEnvelope("same_field_conflict", 409, {
        conflict_token: "conflict-token-1",
        record_id: "20000000-0000-4000-8000-000000000001",
        field_key: "timeline.activity_synopsis_text",
        conflict_resolution_class: "text_compare_merge",
        base_row_version: 1,
        current_row_version: 2,
        base_value: "Saved base",
        server_value: "Server value",
        client_value: "Unsaved local value",
        server_updated_by: "user-server",
        server_updated_at: "2026-05-05T12:00:00Z",
      }),
    );

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );

    const input = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.focus(input);
    await changeInputValue(input, "Unsaved local value");
    fireEvent.blur(input);

    await openConflictRecovery();
    const resolver = await screen.findByTestId(
      workbookConflictResolverTestId(),
    );
    expect(resolver).toBeTruthy();
    expect(
      screen
        .getByRole("region", { name: "Workbook recovery" })
        .closest<HTMLElement>('[data-workbook-slot="inspector"]')?.style
        .background,
    ).toBe("var(--ct-colors-surface-1)");
    expect(
      screen
        .getByRole("region", { name: "Workbook recovery" })
        .closest<HTMLElement>('[data-workbook-slot="inspector"]')?.style
        .boxShadow,
    ).toBe("none");
    expect(
      Array.from(resolver.querySelectorAll<HTMLElement>("[style]"))
        .map((element) => element.getAttribute("style"))
        .join(" "),
    ).not.toMatch(
      /--ct-(?:colors-(?:surface-(?:raised|muted)|border-(?:subtle|strong))|shadow-lg)/u,
    );
    expect(
      screen.getByTestId(gridShellTestId(timelineViewSchemaId)),
    ).toBeTruthy();
    expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Conflict");
    expect(
      screen
        .getByTestId(workbookConflictResolverTestId())
        .getAttribute("data-conflict-field-key"),
    ).toBe("timeline.activity_synopsis_text");
    expect(
      screen.getByTestId(workbookConflictSavedValueTestId()),
    ).toHaveProperty("value", "Server value");
    expect(
      screen.getByTestId(workbookConflictLocalValueTestId()),
    ).toHaveProperty("value", "Unsaved local value");
    expect(
      screen
        .getByTestId(workbookConflictControlTestId("use-merged"))
        .getAttribute("data-ct-tone"),
    ).toBe("secondary");

    fireEvent.keyDown(screen.getByTestId(workbookConflictSummaryTestId()), {
      key: "Enter",
    });
    expect(fetchMock).toHaveBeenCalledTimes(2);

    fireEvent.click(screen.getByTestId(workbookConflictControlTestId("close")));
    await waitFor(() => {
      expect(screen.queryByTestId(workbookConflictResolverTestId())).toBeNull();
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe(
        "Conflict",
      );
      expect(document.activeElement).toBe(
        screen.getByTestId(saveStateActionButtonTestId()),
      );
      expect(input).toHaveProperty("value", "Unsaved local value");
    });
  });

  it("resolver keep-saved action submits an explicit outcome and applies returned row state", async () => {
    const routedFetch = routeTimelineWorkbookFetchMock(fetchMock);
    routedFetch.mockRowQueryOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 1,
            summary: "Base",
            captureState: "rough",
          }),
        ],
      }),
    );
    routedFetch.mockRecordPatchOnce(
      errorEnvelope("same_field_conflict", 409, {
        conflict_token: "conflict-token-keep",
        record_id: "20000000-0000-4000-8000-000000000001",
        field_key: "timeline.activity_synopsis_text",
        conflict_resolution_class: "text_compare_merge",
        base_row_version: 1,
        current_row_version: 2,
        base_value: "Base",
        server_value: "Server",
        client_value: "Local",
        server_updated_by: "user-server",
        server_updated_at: "2026-05-05T12:00:00Z",
      }),
    );
    routedFetch.mockConflictResolutionOnce(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000001",
          rowVersion: 2,
          summary: "Server",
          captureState: "rough",
        }),
      }),
    );

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );

    const input = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.focus(input);
    await changeInputValue(input, "Local");
    fireEvent.blur(input);
    await openConflictRecovery();
    await screen.findByTestId(workbookConflictResolverTestId());
    fireEvent.click(
      screen.getByTestId(workbookConflictControlTestId("keep-saved")),
    );
    await waitForTimelineConflictResolutionCalls(fetchMock, 1);

    await waitFor(() => {
      expect(screen.queryByTestId(workbookConflictResolverTestId())).toBeNull();
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Saved");
      expect(
        screen
          .getByTestId(
            gridRowTestId(
              timelineViewSchemaId,
              "20000000-0000-4000-8000-000000000001",
            ),
          )
          .getAttribute(gridRowVersionAttribute),
      ).toBe("2");
    });
    expect(extractTimelineConflictResolutionBody(fetchMock, 0)).toEqual({
      conflict_token: "conflict-token-keep",
      resolution_kind: "keep_saved",
      client_txn_id: expect.any(String),
    });
  });

  it("resolver use-unsaved action submits an explicit outcome and applies returned row state", async () => {
    const routedFetch = routeTimelineWorkbookFetchMock(fetchMock);
    routedFetch.mockRowQueryOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 3,
            summary: "Base again",
            captureState: "rough",
          }),
        ],
      }),
    );
    routedFetch.mockRecordPatchOnce(
      errorEnvelope("same_field_conflict", 409, {
        conflict_token: "conflict-token-use",
        record_id: "20000000-0000-4000-8000-000000000001",
        field_key: "timeline.activity_synopsis_text",
        conflict_resolution_class: "text_compare_merge",
        base_row_version: 3,
        current_row_version: 4,
        base_value: "Base again",
        server_value: "Server again",
        client_value: "Use local",
        suggested_merged_value: "Server again\nUse local",
      }),
    );
    routedFetch.mockConflictResolutionOnce(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000001",
          rowVersion: 5,
          summary: "Use local",
          captureState: "enriched",
        }),
      }),
    );

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    const input = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.focus(input);
    await changeInputValue(input, "Use local");
    fireEvent.blur(input);
    await openConflictRecovery();
    await screen.findByTestId(workbookConflictResolverTestId());
    // The server's suggestion can be copied into the editor first.
    fireEvent.click(
      screen.getByTestId(
        workbookConflictControlTestId("use-server-suggestion"),
      ),
    );
    await waitFor(() =>
      expect(
        screen.getByTestId(workbookConflictControlTestId("merged-value")),
      ).toHaveProperty("value", "Server again\nUse local"),
    );
    fireEvent.click(
      screen.getByTestId(workbookConflictControlTestId("use-unsaved")),
    );
    await waitForTimelineConflictResolutionCalls(fetchMock, 1);

    await waitFor(() => {
      expect(screen.queryByTestId(workbookConflictResolverTestId())).toBeNull();
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Saved");
      expect(
        screen
          .getByTestId(
            gridRowTestId(
              timelineViewSchemaId,
              "20000000-0000-4000-8000-000000000001",
            ),
          )
          .getAttribute(gridRowVersionAttribute),
      ).toBe("5");
    });
    expect(extractTimelineConflictResolutionBody(fetchMock, 0)).toEqual({
      conflict_token: "conflict-token-use",
      resolution_kind: "use_unsaved",
      client_txn_id: expect.any(String),
      resolved_value: "Use local",
    });
  });

  it("resolver merged-value action submits an explicit outcome and applies returned row state", async () => {
    const routedFetch = routeTimelineWorkbookFetchMock(fetchMock);
    routedFetch.mockRowQueryOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 6,
            summary: "Merge base",
            captureState: "rough",
          }),
        ],
      }),
    );
    routedFetch.mockRecordPatchOnce(
      errorEnvelope("same_field_conflict", 409, {
        conflict_token: "conflict-token-merged",
        record_id: "20000000-0000-4000-8000-000000000001",
        field_key: "timeline.activity_synopsis_text",
        conflict_resolution_class: "text_compare_merge",
        base_row_version: 6,
        current_row_version: 7,
        base_value: "Merge base",
        // A Windows line ending the analyst does not edit is kept.
        server_value: "Merge\r\nserver",
        client_value: "Merge local",
        suggested_merged_value: "Merge server\nMerge local",
      }),
    );
    routedFetch.mockConflictResolutionOnce(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000001",
          rowVersion: 8,
          summary: "Merge final",
          captureState: "enriched",
        }),
      }),
    );

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    const input = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.focus(input);
    await changeInputValue(input, "Merge local");
    fireEvent.blur(input);
    await openConflictRecovery();
    await screen.findByTestId(workbookConflictResolverTestId());
    expect(
      screen.getByTestId(workbookConflictControlTestId("merged-value")),
    ).toHaveProperty("value", "Merge\nserver");
    fireEvent.change(
      screen.getByTestId(workbookConflictControlTestId("merged-value")),
      {
        target: { value: "Merge\nserver final" },
      },
    );
    fireEvent.click(
      screen.getByTestId(workbookConflictControlTestId("use-merged")),
    );
    await waitForTimelineConflictResolutionCalls(fetchMock, 1);

    await waitFor(() => {
      expect(screen.queryByTestId(workbookConflictResolverTestId())).toBeNull();
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Saved");
      expect(
        screen
          .getByTestId(
            gridRowTestId(
              timelineViewSchemaId,
              "20000000-0000-4000-8000-000000000001",
            ),
          )
          .getAttribute(gridRowVersionAttribute),
      ).toBe("8");
    });
    expect(extractTimelineConflictResolutionBody(fetchMock, 0)).toEqual({
      conflict_token: "conflict-token-merged",
      resolution_kind: "merged_value",
      client_txn_id: expect.any(String),
      resolved_value: "Merge\r\nserver final",
    });
  });

  it("keeps save-state labels and pending queue replay bounded and explicit", async () => {
    const firstPendingPatch = deferred<Response>();
    const secondPendingPatch = deferred<Response>();
    const routedFetch = routeTimelineWorkbookFetchMock(fetchMock);
    routedFetch.mockRowQueryOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 1,
            summary: "One",
            captureState: "rough",
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 1,
            summary: "Two",
            captureState: "rough",
          }),
        ],
      }),
    );
    routedFetch.mockRecordPatchOnce(firstPendingPatch.promise);
    routedFetch.mockRecordPatchOnce(secondPendingPatch.promise);

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );

    const firstInput = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.keyDown(
      await changeQueuedCellValue(firstInput, "One in flight"),
      { key: "Enter" },
    );
    await waitForTimelineRecordPatchCalls(fetchMock, 1);
    await waitFor(() => {
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Syncing");
    });

    // The cell was left at admission. Reopened while its write is in flight,
    // it starts from the submitted value and takes a newer edit.
    await waitFor(() => expect(firstInput.isConnected).toBe(false));
    const reopenedInput = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    expect(reopenedInput.value).toBe("One in flight");
    fireEvent.blur(
      await changeQueuedCellValue(reopenedInput, "One queued final"),
    );
    await waitForPendingQueueState({
      expectedPendingUnits: 2,
      expectedSaveState: "Syncing",
    });
    expect(timelineRecordPatchCallURLs(fetchMock)).toHaveLength(1);

    firstPendingPatch.resolve(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000001",
          rowVersion: 2,
          summary: "One in flight",
          captureState: "rough",
        }),
      }),
    );

    await waitForTimelineRecordPatchCalls(fetchMock, 2);
    expect(extractTimelineRecordPatchBody(fetchMock, 1).changes).toEqual([
      {
        field_key: "timeline.activity_synopsis_text",
        value: "One queued final",
      },
    ]);

    secondPendingPatch.resolve(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000001",
          rowVersion: 3,
          summary: "One queued final",
          captureState: "rough",
        }),
      }),
    );

    await waitFor(() => {
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Saved");
    });
  });

  it("does not coalesce non-contiguous same-record pending patches", () => {
    const runtime = createWorkbookMutationRuntime(
      {
        clientInstanceId: "client-non-contiguous",
        incidentId: "10000000-0000-4000-8000-000000000001",
      },
      createBrowserSecureTransactionIdPort(),
      createWorkbookPendingMutationAdapter({
        apiBase: undefined,
        incidentId: "10000000-0000-4000-8000-000000000001",
      }),
    );
    runtime.applyAuthorizationRecoveryState("paused");
    for (const [recordId, value, version] of [
      ["20000000-0000-4000-8000-000000000001", "A1 queued", 1],
      ["20000000-0000-4000-8000-000000000002", "B1 queued", 1],
      ["20000000-0000-4000-8000-000000000001", "A2 queued", 2],
    ] as const) {
      expect(
        runtime.enqueuePatch({
          baseRowVersion: version,
          changes: [
            {
              field_key: "timeline.activity_synopsis_text",
              value,
            },
          ],
          fieldKey: "timeline.activity_synopsis_text",
          localValue: value,
          recordId,
          rowLabel: recordId,
          surfaceLabel: "Timeline",
          viewSchemaId: timelineViewSchemaId,
        }),
      ).toMatchObject({ kind: "admitted" });
    }
    expect(
      runtime
        .pendingQueue()
        .model.snapshot()
        .units.map((unit) => unit.recordId),
    ).toEqual([
      "20000000-0000-4000-8000-000000000001",
      "20000000-0000-4000-8000-000000000002",
      "20000000-0000-4000-8000-000000000001",
    ]);
  });

  it("exposes the browser-runtime pending queue capacity as exactly 64 replay units", () => {
    expect(pendingReplayCapacity).toBe(64);
  });

  it("clears protected rows and blocks new edits after session revocation", async () => {
    const routedFetch = routeTimelineWorkbookFetchMock(fetchMock);
    routedFetch.mockRowQueryOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 1,
            summary: "Auth base",
            captureState: "rough",
          }),
        ],
      }),
    );
    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    const input = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    await waitFor(() => {
      expect(latestTimelineWebSocket()).not.toBeNull();
    });
    latestTimelineWebSocket()?.emit({
      type: "session_revoked",
      payload: { reason_code: "session_revoked" },
    });

    await waitFor(() => {
      expect(input.isConnected).toBe(false);
    });
    expect(timelineRecordPatchCallURLs(fetchMock)).toEqual([]);
    expect(
      screen.queryByTestId(
        timelineScalarEditorTestId({
          fieldKey: "timeline.activity_synopsis_text",
          recordId: "20000000-0000-4000-8000-000000000001",
          surface: "grid",
        }),
      ),
    ).toBeNull();
  });

  it("moves a blocking same-field conflict out of the pending queue and retains its editor", async () => {
    const firstPendingPatch = deferred<Response>();
    const routedFetch = routeTimelineWorkbookFetchMock(fetchMock);
    routedFetch.mockRowQueryOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 1,
            summary: "One",
            captureState: "rough",
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 1,
            summary: "Two",
            captureState: "rough",
          }),
        ],
      }),
    );
    routedFetch.mockRecordPatchOnce(firstPendingPatch.promise);

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    const firstInput = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.blur(await changeQueuedCellValue(firstInput, "Conflict local"));
    await waitForTimelineRecordPatchCalls(fetchMock, 1);

    firstPendingPatch.resolve(
      errorEnvelope("same_field_conflict", 409, {
        conflict_token: "conflict-token-queued",
        record_id: "20000000-0000-4000-8000-000000000001",
        field_key: "timeline.activity_synopsis_text",
        conflict_resolution_class: "text_compare_merge",
        base_row_version: 1,
        current_row_version: 2,
        base_value: "One",
        server_value: "Server",
        client_value: "Conflict local",
      }),
    );

    await openConflictRecovery();
    await waitFor(() => {
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe(
        "Conflict",
      );
      expect(screen.getByTestId(workbookConflictResolverTestId())).toBeTruthy();
      expect(firstInput.value).toBe("Conflict local");
    });
    expect(timelineRecordPatchCallURLs(fetchMock)).toHaveLength(1);
  });

  it("drives WorkbookShell admission, coalescing, and save-state from the shared pending queue model", async () => {
    const routedFetch = routeTimelineWorkbookFetchMock(fetchMock);
    routedFetch.mockRowQueryOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 1,
            summary: "Queue 1",
            captureState: "rough",
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 1,
            summary: "Queue 2",
            captureState: "rough",
          }),
        ],
      }),
    );
    routedFetch.mockRecordPatchOnce(errorEnvelope("session_required", 401));

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    const firstInput = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.blur(await changeQueuedCellValue(firstInput, "Queue 1 local"));
    await waitForTimelineRecordPatchCalls(fetchMock, 1);
    await waitForPendingQueueState({
      expectedPendingUnits: 1,
      expectedSaveState: "Syncing",
      secondaryIncludes: "Authentication is required",
    });

    expect(timelineRecordPatchCallURLs(fetchMock)).toHaveLength(1);
    expect(firstInput.value).toBe("Queue 1 local");
  });

  it("drives WorkbookShell retry and success settlement from the shared pending queue model", async () => {
    const retrySuccess = deferred<Response>();
    const routedFetch = routeTimelineWorkbookFetchMock(fetchMock);
    routedFetch.mockRowQueryOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 1,
            summary: "Retry one",
            captureState: "rough",
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 1,
            summary: "Retry two",
            captureState: "rough",
          }),
        ],
      }),
    );
    routedFetch.mockRecordPatchOnce(
      retryableErrorEnvelope("future_retryable_public_error", 409),
    );
    routedFetch.mockRecordPatchOnce(retrySuccess.promise);
    routedFetch.mockRecordPatchOnce(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000002",
          rowVersion: 2,
          summary: "Retry behind",
          captureState: "rough",
        }),
      }),
    );

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    const retryFirstInput = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.blur(await changeQueuedCellValue(retryFirstInput, "Retry head"));
    await waitForTimelineRecordPatchCalls(fetchMock, 2);
    // No editor waits on the retry: the cell was left at admission and shows
    // the submitted value as pending.
    expect(
      screen.queryByTestId(
        timelineScalarEditorTestId({
          fieldKey: "timeline.activity_synopsis_text",
          recordId: "20000000-0000-4000-8000-000000000001",
          surface: "grid",
        }),
      ),
    ).toBeNull();
    const pendingCell = workbookDisplayCell(
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    );
    expect(pendingCell.display.textContent).toContain("Retry head");
    expect(pendingCell.gridCell.dataset.gridPrimaryState).toBe("pending");
    const retrySecondInput = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000002",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.blur(
      await changeQueuedCellValue(retrySecondInput, "Retry behind"),
    );
    await waitForPendingQueueState({
      expectedPendingUnits: 2,
      expectedSaveState: "Syncing",
    });
    retrySuccess.resolve(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000001",
          rowVersion: 2,
          summary: "Retry head",
          captureState: "rough",
        }),
      }),
    );
    await waitForTimelineRecordPatchCalls(fetchMock, 3);
    await waitFor(() => {
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Saved");
    });
    expect(timelineRecordPatchCallURLs(fetchMock)).toEqual([
      "/api/v1/records/20000000-0000-4000-8000-000000000001",
      "/api/v1/records/20000000-0000-4000-8000-000000000001",
      "/api/v1/records/20000000-0000-4000-8000-000000000002",
    ]);
  });

  it("drives WorkbookShell terminal halt presentation from the shared pending queue model", async () => {
    const routedFetch = routeTimelineWorkbookFetchMock(fetchMock);
    routedFetch.mockRowQueryOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000102",
            rowVersion: 1,
            summary: "Halt base",
            captureState: "rough",
          }),
        ],
      }),
    );
    routedFetch.mockRecordPatchOnce(
      new Response(
        JSON.stringify({
          error: {
            status: 409,
            code: "illegal_transition",
            message:
              "illegal_transition txn=raw-transaction-id unit=raw-unit-id route=/api/v1/private token=secret-token payload={unsafe:true} stack=/srv/private/handler.go:42",
            request_id: "raw-request-id",
            retryable: false,
            details: {
              client_txn_id: "raw-transaction-id",
              unit_id: "raw-unit-id",
              route: "/api/v1/private",
              token: "secret-token",
            },
          },
        }),
        { status: 409, headers: { "Content-Type": "application/json" } },
      ),
    );
    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    const haltInput = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000102",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.blur(await changeQueuedCellValue(haltInput, "Halt local"));
    await openConflictRecovery();
    const recoveryPanel = await screen.findByTestId(
      workbookEditRecoveryTestId(),
    );
    await waitFor(() => {
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe(
        "Conflict",
      );
    });
    expect(recoveryPanel.textContent).toContain("Queued edits");
    expect(recoveryPanel.textContent).toContain(
      "A queued edit was not saved. Correct it in its cell, or discard the blocked edit to continue with later queued edits.",
    );
    expect(recoveryPanel.textContent).not.toContain("illegal_transition");
    expect(document.body.textContent).not.toMatch(
      /raw-transaction-id|raw-unit-id|\/api\/v1\/private|secret-token|unsafe:true|handler\.go/u,
    );
    expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Conflict");
    expect(
      document.querySelector('[data-grid-data-state="stale_error"]'),
    ).toBeNull();
    expect(
      screen.queryByTestId(workbookEditRecoveryRetryButtonTestId()),
    ).toBeNull();
    expect(
      (
        screen.getByTestId(
          workbookEditRecoveryDiscardButtonTestId(),
        ) as HTMLButtonElement
      ).disabled,
    ).toBe(false);

    // The rejection stays on its cell: the refused value, marked, with no
    // editor reopened. Its reason holds no server text.
    const haltRecord = "20000000-0000-4000-8000-000000000102";
    const haltField = "timeline.activity_synopsis_text";
    const patchCount = () =>
      fetchMock.mock.calls.filter(
        ([, init]) => (init as RequestInit | undefined)?.method === "PATCH",
      ).length;
    const marked = workbookDisplayCell(haltRecord, haltField);
    expect(marked.display.textContent).toBe("Halt local");
    expect(marked.gridCell.dataset.gridPrimaryState).toBe("invalid");
    expect(marked.gridCell.getAttribute("aria-description")).toContain(
      "This edit was not saved.",
    );
    expect(patchCount()).toBe(1);

    // Activating the cell restores the refused draft. Committing it again
    // unchanged sends nothing and keeps the editor.
    const reopened = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      haltRecord,
      haltField,
    )) as HTMLInputElement;
    expect(reopened.value).toBe("Halt local");
    fireEvent.keyDown(reopened, { key: "Enter" });
    await flushWorkbookAsync();
    expect(patchCount()).toBe(1);
    expect(
      (
        (await findWorkbookCell(
          document.body,
          timelineViewSchemaId,
          haltRecord,
          haltField,
        )) as HTMLInputElement
      ).value,
    ).toBe("Halt local");

    // A correction replaces the refused value: one new request carries only
    // the correction, and the save state recovers without Recovery.
    routedFetch.mockRecordPatchOnce(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000002",
        row: timelineRow({
          recordId: haltRecord,
          rowVersion: 2,
          summary: "Halt corrected",
          captureState: "rough",
        }),
      }),
    );
    fireEvent.blur(await changeQueuedCellValue(reopened, "Halt corrected"));
    await waitFor(() => {
      expect(patchCount()).toBe(2);
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Saved");
    });
    const corrected = fetchMock.mock.calls
      .filter(
        ([, init]) => (init as RequestInit | undefined)?.method === "PATCH",
      )
      .at(-1);
    const correctedBody = String(
      (corrected?.[1] as RequestInit | undefined)?.body,
    );
    expect(correctedBody).toContain("Halt corrected");
    expect(correctedBody).not.toContain("Halt local");
    await waitFor(() => {
      const saved = workbookDisplayCell(haltRecord, haltField);
      expect(saved.display.textContent).toBe("Halt corrected");
      expect(saved.gridCell.dataset.gridPrimaryState).not.toBe("invalid");
    });
  });

  it("recovers a Timeline client transaction conflict with a fresh opaque request ID", async () => {
    const routedFetch = routeTimelineWorkbookFetchMock(fetchMock);
    const retrySuccess = deferred<Response>();
    routedFetch.mockRowQueryOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000103",
            rowVersion: 1,
            summary: "Retry base",
            captureState: "rough",
          }),
        ],
      }),
    );
    routedFetch.mockRecordPatchOnce(
      new Response(
        JSON.stringify({
          error: {
            status: 409,
            code: "client_txn_conflict",
            message:
              "client_txn_conflict txn=raw-transaction-id unit=raw-unit-id route=/api/v1/private token=secret-token payload={unsafe:true} stack=/srv/private/handler.go:42",
            request_id: "raw-request-id",
            retryable: false,
            details: {
              client_txn_id: "raw-transaction-id",
              unit_id: "raw-unit-id",
              route: "/api/v1/private",
              token: "secret-token",
            },
          },
        }),
        { status: 409, headers: { "Content-Type": "application/json" } },
      ),
    );
    routedFetch.mockRecordPatchOnce(retrySuccess.promise);
    const retryResponse = successEnvelope({
      view_schema_id: timelineViewSchemaId,
      change_set_id: "30000000-0000-4000-8000-000000000001",
      row: timelineRow({
        recordId: "20000000-0000-4000-8000-000000000103",
        rowVersion: 2,
        summary: "Retry local",
        captureState: "rough",
      }),
    });

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    const input = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000103",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.blur(await changeQueuedCellValue(input, "Retry local"));

    await openConflictRecovery();
    const recoveryPanel = await screen.findByTestId(
      workbookEditRecoveryTestId(),
    );
    expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Conflict");
    expect(
      screen.getByRole("button", { name: "Retry with a new request ID" }),
    ).toBe(screen.getByTestId(workbookEditRecoveryRetryButtonTestId()));
    expect(screen.getByRole("button", { name: "Discard blocked edit" })).toBe(
      screen.getByTestId(workbookEditRecoveryDiscardButtonTestId()),
    );
    expect(recoveryPanel.textContent).toContain("Queued edits");
    expect(recoveryPanel.textContent).toContain(
      "A queued edit could not be replayed safely. Retry it with a new request ID, or discard the blocked edit to continue.",
    );
    expect(recoveryPanel.textContent).not.toMatch(
      /client_txn_conflict|timeline-client-|\/api\/v1|conflict-token/u,
    );
    expect(document.body.textContent).not.toMatch(
      /raw-transaction-id|raw-unit-id|\/api\/v1\/private|secret-token|unsafe:true|handler\.go/u,
    );
    expect(
      screen
        .getByRole("region", { name: "Workbook recovery" })
        .closest<HTMLElement>('[data-workbook-slot="inspector"]')?.style
        .background,
    ).toBe("var(--ct-colors-surface-1)");
    const recoveryStatus = screen.getByRole("status", {
      name: "Queued edit recovery message",
    });
    expect(recoveryStatus.getAttribute("aria-live")).toBe("polite");
    expect(recoveryStatus.getAttribute("aria-atomic")).toBe("true");

    fireEvent.click(screen.getByTestId(saveStateActionButtonTestId()));
    expect(document.activeElement).toBe(
      within(screen.getByRole("region", { name: "Recovery navigation" }))
        .getAllByRole("heading", { level: 2 })
        .find((heading) => heading.tabIndex === -1),
    );
    expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Conflict");
    expect(
      document.querySelector('[data-grid-data-state="stale_error"]'),
    ).toBeNull();
    const retryButton = screen.getByTestId(
      workbookEditRecoveryRetryButtonTestId(),
    ) as HTMLButtonElement;
    const discardButton = screen.getByTestId(
      workbookEditRecoveryDiscardButtonTestId(),
    ) as HTMLButtonElement;
    fireEvent.click(retryButton);
    expect(retryButton.disabled).toBe(true);
    expect(discardButton.disabled).toBe(true);
    fireEvent.click(retryButton);
    await waitForTimelineRecordPatchCalls(fetchMock, 2);
    expect(timelineRecordPatchCallURLs(fetchMock)).toHaveLength(2);
    retrySuccess.resolve(retryResponse);
    await waitFor(() => {
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Saved");
    });

    const first = extractTimelineRecordPatchBody(fetchMock, 0) as ReturnType<
      typeof extractTimelineRecordPatchBody
    > & { client_txn_id: string };
    const retried = extractTimelineRecordPatchBody(fetchMock, 1) as ReturnType<
      typeof extractTimelineRecordPatchBody
    > & { client_txn_id: string };
    expect(first.client_txn_id).toMatch(/^timeline-client-[0-9a-f-]{36}$/u);
    expect(retried.client_txn_id).toMatch(/^workbook-recovery-[0-9a-f-]{36}$/u);
    expect(retried.client_txn_id).not.toBe(first.client_txn_id);
    expect(retried.base_row_version).toBe(1);
    expect(retried.changes).toEqual(first.changes);
  });

  it("routes a same-field conflict from transaction recovery into the normal resolver", async () => {
    const routedFetch = routeTimelineWorkbookFetchMock(fetchMock);
    routedFetch.mockRowQueryOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000104",
            rowVersion: 3,
            summary: "Resolver base",
            captureState: "rough",
          }),
        ],
      }),
    );
    routedFetch.mockRecordPatchOnce(errorEnvelope("client_txn_conflict", 409));
    routedFetch.mockRecordPatchOnce(
      errorEnvelope("same_field_conflict", 409, {
        conflict_token: "conflict-token-retry",
        record_id: "20000000-0000-4000-8000-000000000104",
        field_key: "timeline.activity_synopsis_text",
        conflict_resolution_class: "text_compare_merge",
        base_row_version: 3,
        current_row_version: 4,
        client_value: "Resolver local",
        server_value: "Resolver saved",
        base_value: "Resolver base",
      }),
    );

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    const input = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000104",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.blur(await changeQueuedCellValue(input, "Resolver local"));
    await openConflictRecovery();
    const retry = await screen.findByTestId(
      workbookEditRecoveryRetryButtonTestId(),
    );
    retry.focus();
    fireEvent.click(retry);

    expect(
      await screen.findByTestId(workbookConflictResolverTestId()),
    ).toBeTruthy();
    fireEvent.click(screen.getByTestId(saveStateActionButtonTestId()));
    await waitFor(() => {
      expect(document.activeElement).toBe(
        within(screen.getByRole("region", { name: "Recovery navigation" }))
          .getAllByRole("heading", { level: 2 })
          .find((heading) => heading.tabIndex === -1),
      );
    });
    expect(screen.queryByTestId(workbookEditRecoveryTestId())).toBeNull();
    expect(
      (
        screen.getByTestId(
          workbookConflictLocalValueTestId(),
        ) as HTMLInputElement
      ).value,
    ).toBe("Resolver local");
    expect(
      (
        screen.getByTestId(
          workbookConflictSavedValueTestId(),
        ) as HTMLInputElement
      ).value,
    ).toBe("Resolver saved");
  });

  it("discards a blocked edit locally without issuing another mutation", async () => {
    const routedFetch = routeTimelineWorkbookFetchMock(fetchMock);
    routedFetch.mockRowQueryOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000101",
            rowVersion: 1,
            summary: "Discard base",
            captureState: "rough",
          }),
        ],
      }),
    );
    routedFetch.mockRecordPatchOnce(errorEnvelope("client_txn_conflict", 409));

    render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    const input = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000101",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    fireEvent.blur(await changeQueuedCellValue(input, "Discard local"));
    await openConflictRecovery();
    fireEvent.click(
      await screen.findByTestId(workbookEditRecoveryDiscardButtonTestId()),
    );

    await waitFor(() => {
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Saved");
    });
    expect(timelineRecordPatchCallURLs(fetchMock)).toEqual([
      "/api/v1/records/20000000-0000-4000-8000-000000000101",
    ]);
    const restored = (await findWorkbookCell(
      document.body,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000101",
      "timeline.activity_synopsis_text",
    )) as HTMLInputElement;
    expect(restored.value).toBe("Discard base");
  });
});
