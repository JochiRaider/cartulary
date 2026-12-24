import {
  draftCellTestId,
  gridFilterApplyTestId,
  gridFilterFieldTestId,
  gridFilterValueTestId,
  gridGroupingSelectTestId,
  gridGroupRowTestId,
  gridRowTestId,
  gridRowVersionAttribute,
  gridSortHeaderTestId,
  rowCellTestId,
  saveStateTestId,
  timelineScalarEditorTestId,
  workbookFilterPopoverTriggerTestId,
} from "@cartulary/ui-contracts";
import { requireViewContract } from "@cartulary/view-contracts";
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { deferred, requireFetchCall } from "../testing/fetchMockTestSupport";
import { TimelineWorkbookRuntimeFixture } from "../testing/TimelineWorkbookRuntimeFixture";
import {
  changeInputValue,
  cleanupTimelineWorkbookTestGlobals,
  emitRecordChanged,
  extractTimelineJSONBody,
  extractTimelinePatchBody,
  findWorkbookCell,
  gridScalarInput,
  installTimelineWorkbookTestGlobals,
  latestTimelineWebSocket,
  requiredGridRow,
  type TimelineWorkbookFetchMock,
  visibleGridRows,
  waitForTimelineWorkbookReady,
  waitForVisibleGridRowRecordIds,
} from "../testing/timelineWorkbookTestSupport";
import {
  buildRecordChangedPayload,
  errorEnvelope,
  successEnvelope,
  timelineRow,
  withWorkbookQueryFixtureMetadata,
} from "../testing/workbookFixtureData";
import { timelineViewSchemaId } from "./models/workbookSurfaceRegistry";
import { decideWorkbookRecordFreshness } from "./timeline/models/workbookRecordFreshness";

vi.mock(
  "@cartulary/grid-adapter",
  async () => import("@cartulary/grid-adapter/test-support"),
);

const timelineContract = requireViewContract(timelineViewSchemaId);

describe("Timeline workbook grid coverage", () => {
  let fetchMock: TimelineWorkbookFetchMock;

  beforeEach(() => {
    fetchMock = installTimelineWorkbookTestGlobals();
    vi.stubGlobal("fetch", withWorkbookQueryFixtureMetadata(fetchMock));
  });

  afterEach(() => {
    cleanupTimelineWorkbookTestGlobals();
  });

  it("classifies committed Timeline row freshness by record_id and row_version", () => {
    expect(
      decideWorkbookRecordFreshness(
        { recordId: "20000000-0000-4000-8000-000000000001", rowVersion: 1 },
        2,
      ),
    ).toEqual({ comparable: true, stale: true });
    expect(
      decideWorkbookRecordFreshness(
        { recordId: "20000000-0000-4000-8000-000000000001", rowVersion: 2 },
        2,
      ),
    ).toEqual({ comparable: true, stale: false });
    expect(
      decideWorkbookRecordFreshness(
        { recordId: "20000000-0000-4000-8000-000000000001", rowVersion: 3 },
        2,
      ),
    ).toEqual({ comparable: true, stale: false });
    expect(
      decideWorkbookRecordFreshness({ recordId: null, rowVersion: null }, 2),
    ).toEqual({ comparable: false, stale: false });
  });

  it("binds Timeline grid columns from the active view_schema and commits writable cells by field_key", async () => {
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 4,
            summary: "Alpha",
            captureState: "rough",
            tags: ["critical-host"],
          }),
        ],
      }),
    );
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000001",
          rowVersion: 5,
          summary: "Bound summary",
          captureState: "enriched",
          tags: ["critical-host"],
        }),
      }),
    );
    const { container } = render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );

    await screen.findByTestId(saveStateTestId());
    const grid = await waitForTimelineWorkbookReady(container, 1);
    const headerFields = Array.from(
      grid.querySelectorAll('[role="columnheader"] [data-grid-field-key]'),
    ).map((node) => node.getAttribute("data-grid-field-key"));
    expect(headerFields).toEqual(timelineContract.defaultVisibleFields);

    for (const fieldKey of timelineContract.defaultVisibleFields) {
      expect(
        within(grid).getByText(
          timelineContract.fieldMap[fieldKey]?.label ?? fieldKey,
        ),
      ).toBeTruthy();
    }

    const summaryInput = gridScalarInput(
      container,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    ) as HTMLInputElement;
    await changeInputValue(summaryInput, "Bound summary");
    fireEvent.blur(summaryInput);

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(2);
    });
    const requestBody = extractTimelinePatchBody(fetchMock, 1);
    expect(requestBody.changes[0]).toEqual({
      field_key: "timeline.activity_synopsis_text",
      value: "Bound summary",
    });
    expect(requestBody.changes).toHaveLength(1);
    const synopsisLabel =
      timelineContract.fieldMap["timeline.activity_synopsis_text"]?.label;
    expect(synopsisLabel).toBeTruthy();
    expect(JSON.stringify(requestBody)).not.toContain(synopsisLabel);

    await waitFor(() => {
      expect(visibleGridRows(container)).toHaveLength(1);
    });
    expect(
      requiredGridRow(container, 0).getAttribute("data-grid-record-id"),
    ).toBe("20000000-0000-4000-8000-000000000001");
  });

  it("binds saved rows by record_id and row_version instead of visible row index", async () => {
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 3,
            summary: "Alpha",
            captureState: "rough",
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 7,
            summary: "Zulu",
            captureState: "reviewed",
          }),
        ],
      }),
    );
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000001",
          rowVersion: 8,
          summary: "Zulu rebound",
          captureState: "enriched",
        }),
      }),
    );

    const { container } = render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );

    await screen.findByTestId(saveStateTestId());
    await waitForTimelineWorkbookReady(container, 2);
    const firstVisibleRow = requiredGridRow(container, 0);
    const secondVisibleRow = requiredGridRow(container, 1);
    expect(firstVisibleRow.getAttribute("data-grid-record-id")).toBe(
      "20000000-0000-4000-8000-000000000002",
    );
    expect(secondVisibleRow.getAttribute("data-grid-record-id")).toBe(
      "20000000-0000-4000-8000-000000000001",
    );
    expect(within(secondVisibleRow).getByText("Zulu")).toBeTruthy();
    expect(
      screen
        .getByTestId(
          gridRowTestId(
            timelineViewSchemaId,
            "20000000-0000-4000-8000-000000000001",
          ),
        )
        .getAttribute(gridRowVersionAttribute),
    ).toBe("7");

    const summaryInput = gridScalarInput(
      container,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    ) as HTMLInputElement;
    await changeInputValue(summaryInput, "Zulu rebound");
    fireEvent.blur(summaryInput);

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(2);
    });
    expect(
      String(requireFetchCall(fetchMock, 1, "timeline patch request #1")[0]),
    ).toContain("/api/v1/records/20000000-0000-4000-8000-000000000001");
    expect(extractTimelinePatchBody(fetchMock, 1).base_row_version).toBe(7);
  });

  it("preserves draft row edits across projection refresh before create commit", async () => {
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [],
      }),
    );
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [],
      }),
    );
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000010",
          rowVersion: 1,
          summary: "First browser fact",
          captureState: "rough",
        }),
      }),
    );

    const { container } = render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );

    await screen.findByTestId(saveStateTestId());
    await waitForTimelineWorkbookReady(container, 0);

    const initialDraftSummary = screen.getByTestId(
      draftCellTestId("timeline.activity_synopsis_text"),
    ) as HTMLInputElement;
    await changeInputValue(initialDraftSummary, "   ");

    emitRecordChanged(
      latestTimelineWebSocket(),
      buildRecordChangedPayload({
        recordId: "external-record",
        rowVersion: 1,
        clientTxnId: "external-client-txn",
        changedFieldKeys: ["timeline.activity_synopsis_text"],
      }),
    );

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(2);
    });
    const refreshedDraftSummary = screen.getByTestId(
      draftCellTestId("timeline.activity_synopsis_text"),
    ) as HTMLInputElement;
    expect(refreshedDraftSummary.value).toBe("   ");

    await changeInputValue(refreshedDraftSummary, "First browser fact");

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(3);
    });
    expect(extractTimelineJSONBody(fetchMock, 2)).toMatchObject({
      "timeline.activity_synopsis_text": "First browser fact",
    });

    await waitFor(() => {
      expect(visibleGridRows(container)).toHaveLength(1);
    });
    expect(
      screen.getByTestId(
        timelineScalarEditorTestId({
          recordId: "20000000-0000-4000-8000-000000000010",
          fieldKey: "timeline.activity_synopsis_text",
          surface: "grid",
        }),
      ),
    ).toHaveProperty("value", "First browser fact");
    expect(
      (
        screen.getByTestId(
          draftCellTestId("timeline.activity_synopsis_text"),
        ) as HTMLInputElement
      ).value,
    ).toBe("");
  });

  it("preserves an in-flight draft create across unrelated projection refresh", async () => {
    const pendingCreate = deferred<Response>();
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [],
      }),
    );
    fetchMock.mockReturnValueOnce(pendingCreate.promise);
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [],
      }),
    );

    const { container } = render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );

    await screen.findByTestId(saveStateTestId());
    await waitForTimelineWorkbookReady(container, 0);

    const draftSummary = screen.getByTestId(
      draftCellTestId("timeline.activity_synopsis_text"),
    ) as HTMLInputElement;
    await changeInputValue(draftSummary, "Pending browser fact");
    fireEvent.keyDown(draftSummary, { key: "Enter" });

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(2);
    });
    expect(extractTimelineJSONBody(fetchMock, 1)).toMatchObject({
      "timeline.activity_synopsis_text": "Pending browser fact",
    });

    emitRecordChanged(
      latestTimelineWebSocket(),
      buildRecordChangedPayload({
        recordId: "external-record",
        rowVersion: 1,
        clientTxnId: "external-client-txn",
        changedFieldKeys: ["timeline.raw_activity_text"],
      }),
    );

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(3);
    });
    expect(
      (
        screen.getByTestId(
          draftCellTestId("timeline.activity_synopsis_text"),
        ) as HTMLInputElement
      ).value,
    ).toBe("Pending browser fact");

    pendingCreate.resolve(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000011",
          rowVersion: 1,
          summary: "Pending browser fact",
          captureState: "rough",
        }),
      }),
    );

    await waitFor(() => {
      expect(visibleGridRows(container)).toHaveLength(1);
    });
    expect(
      screen.getByTestId(
        rowCellTestId(
          "20000000-0000-4000-8000-000000000011",
          "timeline.activity_synopsis_text",
        ),
      ).textContent,
    ).toBe("Pending browser fact");
    expect(
      (
        screen.getByTestId(
          draftCellTestId("timeline.activity_synopsis_text"),
        ) as HTMLInputElement
      ).value,
    ).toBe("");
    // Enter left for the next creation row while the create was in flight.
    // That row exists only now, and takes focus in the same field.
    await waitFor(() => {
      expect(document.activeElement).toBe(
        screen.getByTestId(draftCellTestId("timeline.activity_synopsis_text")),
      );
    });
  });

  it("keeps Timeline controls mounted while a sorted query refresh is pending", async () => {
    const pendingSortedRows = deferred<Response>();
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 7,
            summary: "Zulu",
            captureState: "rough",
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 3,
            summary: "Alpha",
            captureState: "rough",
          }),
        ],
      }),
    );
    fetchMock.mockReturnValueOnce(pendingSortedRows.promise);

    const { container } = render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );

    await screen.findByTestId(saveStateTestId());
    await waitForTimelineWorkbookReady(container, 2);

    fireEvent.click(
      screen.getByTestId(
        workbookFilterPopoverTriggerTestId(timelineViewSchemaId),
      ),
    );

    fireEvent.click(
      await screen.findByTestId(
        gridSortHeaderTestId(
          timelineViewSchemaId,
          "timeline.activity_synopsis_text",
        ),
      ),
    );
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(2);
    });

    expect(
      screen.getByTestId(gridFilterFieldTestId(timelineViewSchemaId)),
    ).toBeTruthy();
    expect(
      screen.getByTestId(gridFilterValueTestId(timelineViewSchemaId)),
    ).toBeTruthy();
    expect(visibleGridRows(container)).toHaveLength(2);

    pendingSortedRows.resolve(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 3,
            summary: "Alpha",
            captureState: "rough",
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 7,
            summary: "Zulu",
            captureState: "rough",
          }),
        ],
      }),
    );
    await waitForVisibleGridRowRecordIds(container, [
      "20000000-0000-4000-8000-000000000002",
      "20000000-0000-4000-8000-000000000001",
    ]);
  });

  it("surfaces a sorted query refresh failure without unmounting Timeline controls", async () => {
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 7,
            summary: "Zulu",
            captureState: "rough",
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 3,
            summary: "Alpha",
            captureState: "rough",
          }),
        ],
      }),
    );
    fetchMock.mockResolvedValueOnce(errorEnvelope("projection_failed", 500));

    const { container } = render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );

    await screen.findByTestId(saveStateTestId());
    await waitForTimelineWorkbookReady(container, 2);

    fireEvent.click(
      screen.getByTestId(
        workbookFilterPopoverTriggerTestId(timelineViewSchemaId),
      ),
    );

    fireEvent.click(
      await screen.findByTestId(
        gridSortHeaderTestId(
          timelineViewSchemaId,
          "timeline.activity_synopsis_text",
        ),
      ),
    );
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(2);
    });

    await waitFor(() => {
      expect(
        container.querySelector('[data-grid-data-state="stale_error"]'),
      ).toBeTruthy();
    });
    expect(
      screen.getByTestId(gridFilterFieldTestId(timelineViewSchemaId)),
    ).toBeTruthy();
    expect(visibleGridRows(container)).toHaveLength(2);
  });

  it("keeps accepted committed row state across stale invalidation queries and replay responses", async () => {
    const staleInvalidationQuery = deferred<Response>();
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 1,
            summary: "Alpha summary",
            captureState: "rough",
          }),
        ],
      }),
    );
    fetchMock.mockReturnValueOnce(staleInvalidationQuery.promise);
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000001",
          rowVersion: 2,
          summary: "Zulu anchored",
          captureState: "enriched",
        }),
      }),
    );
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 2,
            summary: "Zulu anchored",
            captureState: "enriched",
          }),
        ],
      }),
    );
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000001",
          rowVersion: 1,
          summary: "Alpha summary",
          captureState: "rough",
        }),
      }),
    );

    const { container } = render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    await screen.findByTestId(saveStateTestId());
    await waitForTimelineWorkbookReady(container, 1);

    emitRecordChanged(
      latestTimelineWebSocket(),
      buildRecordChangedPayload({
        recordId: "external-record",
        rowVersion: 1,
        clientTxnId: "external-stale-query",
        changedFieldKeys: ["timeline.raw_activity_text"],
      }),
    );
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(2);
    });

    const summaryInput = await findWorkbookCell(
      container,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    );
    await changeInputValue(summaryInput, "Zulu anchored");
    fireEvent.blur(summaryInput);
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(3);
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
      expect(
        screen.getByTestId(
          rowCellTestId(
            "20000000-0000-4000-8000-000000000001",
            "timeline.activity_synopsis_text",
          ),
        ).textContent,
      ).toBe("Zulu anchored");
    });

    staleInvalidationQuery.resolve(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 1,
            summary: "Alpha summary",
            captureState: "rough",
          }),
        ],
      }),
    );
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(4);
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
      expect(
        screen.getByTestId(
          rowCellTestId(
            "20000000-0000-4000-8000-000000000001",
            "timeline.activity_synopsis_text",
          ),
        ).textContent,
      ).toBe("Zulu anchored");
    });

    const replayInput = await findWorkbookCell(
      container,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    );
    await changeInputValue(replayInput, "Replay should not regress");
    fireEvent.blur(replayInput);
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(5);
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
      // A receipt older than this new request's base is uncorrelated. Keep
      // the accepted row version and the current raw editor until recovery.
      expect((replayInput as HTMLInputElement).value).toBe(
        "Replay should not regress",
      );
      expect(screen.getByTestId(saveStateTestId()).textContent).toBe("Syncing");
    });
  });

  it("ignores stale query errors after a newer committed row response", async () => {
    const staleInvalidationQuery = deferred<Response>();
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 1,
            summary: "Alpha summary",
            captureState: "rough",
          }),
        ],
      }),
    );
    fetchMock.mockReturnValueOnce(staleInvalidationQuery.promise);
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000001",
          rowVersion: 2,
          summary: "Zulu anchored",
          captureState: "enriched",
        }),
      }),
    );
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 2,
            summary: "Zulu anchored",
            captureState: "enriched",
          }),
        ],
      }),
    );

    const { container } = render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    await screen.findByTestId(saveStateTestId());
    await waitForTimelineWorkbookReady(container, 1);

    emitRecordChanged(
      latestTimelineWebSocket(),
      buildRecordChangedPayload({
        recordId: "external-record",
        rowVersion: 1,
        clientTxnId: "external-stale-error",
        changedFieldKeys: ["timeline.raw_activity_text"],
      }),
    );
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(2);
    });

    const summaryInput = await findWorkbookCell(
      container,
      timelineViewSchemaId,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    );
    await changeInputValue(summaryInput, "Zulu anchored");
    fireEvent.blur(summaryInput);
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(3);
    });

    staleInvalidationQuery.resolve(errorEnvelope("projection_failed", 500));
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(4);
    });
    await waitFor(() => {
      expect(
        container.querySelector('[data-grid-data-state="stale_error"]'),
      ).toBeNull();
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
      expect(
        screen.getByTestId(
          rowCellTestId(
            "20000000-0000-4000-8000-000000000001",
            "timeline.activity_synopsis_text",
          ),
        ).textContent,
      ).toBe("Zulu anchored");
    });
  });

  it("ignores stale sparse live row patches after a newer committed row is accepted", async () => {
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 2,
            summary: "Zulu anchored",
            captureState: "enriched",
          }),
        ],
      }),
    );

    const { container } = render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );
    await screen.findByTestId(saveStateTestId());
    await waitForTimelineWorkbookReady(container, 1);

    emitRecordChanged(latestTimelineWebSocket(), {
      record_id: "20000000-0000-4000-8000-000000000001",
      row_version: 1,
      change_set_id: "30000000-0000-4000-8000-000000000001",
      client_txn_id: "external-stale-live",
      actor_user_id: "user-2",
      changed_field_keys: ["timeline.activity_synopsis_text"],
      affected_views: [
        {
          view_schema_id: timelineViewSchemaId,
          change_kind: "patch",
          patch_cells: {
            record_id: "20000000-0000-4000-8000-000000000001",
            row_version: 1,
            cells: {
              "timeline.activity_synopsis_text": { value: "Alpha summary" },
            },
          },
        },
      ],
    });

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(1);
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
      expect(
        screen.getByTestId(
          rowCellTestId(
            "20000000-0000-4000-8000-000000000001",
            "timeline.activity_synopsis_text",
          ),
        ).textContent,
      ).toBe("Zulu anchored");
    });
  });

  it("keeps sorted and filtered local edits bound to the original record_id, base_row_version, and field_key", async () => {
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 7,
            summary: "Zulu",
            captureState: "rough",
            hasEvidence: false,
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 3,
            summary: "Alpha",
            captureState: "rough",
            hasEvidence: false,
          }),
        ],
      }),
    );
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 3,
            summary: "Alpha",
            captureState: "rough",
            hasEvidence: false,
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 7,
            summary: "Zulu",
            captureState: "rough",
            hasEvidence: false,
          }),
        ],
      }),
    );
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 3,
            summary: "Alpha",
            captureState: "rough",
            hasEvidence: false,
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 7,
            summary: "Zulu",
            captureState: "rough",
            hasEvidence: false,
          }),
        ],
      }),
    );
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 3,
            summary: "Alpha",
            captureState: "rough",
            hasEvidence: false,
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 7,
            summary: "Zulu",
            captureState: "rough",
            hasEvidence: false,
          }),
        ],
      }),
    );
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        view_schema_id: timelineViewSchemaId,
        change_set_id: "30000000-0000-4000-8000-000000000001",
        row: timelineRow({
          recordId: "20000000-0000-4000-8000-000000000001",
          rowVersion: 8,
          summary: "Filtered anchor",
          captureState: "enriched",
          hasEvidence: false,
        }),
      }),
    );
    fetchMock.mockResolvedValueOnce(
      successEnvelope({
        incident_id: "10000000-0000-4000-8000-000000000001",
        view_schema_id: timelineViewSchemaId,
        rows: [
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000002",
            rowVersion: 3,
            summary: "Alpha",
            captureState: "rough",
            hasEvidence: false,
          }),
          timelineRow({
            recordId: "20000000-0000-4000-8000-000000000001",
            rowVersion: 8,
            summary: "Filtered anchor",
            captureState: "enriched",
            hasEvidence: false,
          }),
        ],
      }),
    );

    const { container } = render(
      <TimelineWorkbookRuntimeFixture incidentId="10000000-0000-4000-8000-000000000001" />,
    );

    await screen.findByTestId(saveStateTestId());
    await waitForTimelineWorkbookReady(container, 2);

    fireEvent.click(
      await screen.findByTestId(
        gridSortHeaderTestId(
          timelineViewSchemaId,
          "timeline.activity_synopsis_text",
        ),
      ),
    );
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(2);
    });
    expect(extractTimelineJSONBody(fetchMock, 1)).toEqual({
      limit: 100,
      sort: [
        { direction: "asc", field_key: "timeline.activity_synopsis_text" },
      ],
    });
    await waitForVisibleGridRowRecordIds(container, [
      "20000000-0000-4000-8000-000000000002",
      "20000000-0000-4000-8000-000000000001",
    ]);

    fireEvent.click(
      screen.getByTestId(
        workbookFilterPopoverTriggerTestId(timelineViewSchemaId),
      ),
    );
    fireEvent.change(
      screen.getByTestId(gridFilterFieldTestId(timelineViewSchemaId)),
      {
        target: { value: "timeline.has_evidence" },
      },
    );
    fireEvent.change(
      screen.getByTestId(gridFilterValueTestId(timelineViewSchemaId)),
      {
        target: { value: "false" },
      },
    );
    fireEvent.click(
      screen.getByTestId(gridFilterApplyTestId(timelineViewSchemaId)),
    );
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(3);
    });
    expect(extractTimelineJSONBody(fetchMock, 2)).toEqual({
      limit: 100,
      filters: [
        {
          arg: { value: false },
          field_key: "timeline.has_evidence",
          op: "eq",
        },
      ],
      sort: [
        { direction: "asc", field_key: "timeline.activity_synopsis_text" },
      ],
    });

    await waitForVisibleGridRowRecordIds(container, [
      "20000000-0000-4000-8000-000000000002",
      "20000000-0000-4000-8000-000000000001",
    ]);

    fireEvent.change(
      screen.getByTestId(gridGroupingSelectTestId(timelineViewSchemaId)),
      {
        target: { value: "timeline.capture_state" },
      },
    );
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(4);
    });
    expect(extractTimelineJSONBody(fetchMock, 3)).toEqual({
      limit: 100,
      filters: [
        {
          arg: { value: false },
          field_key: "timeline.has_evidence",
          op: "eq",
        },
      ],
      group_by: "timeline.capture_state",
      sort: [
        { direction: "asc", field_key: "timeline.activity_synopsis_text" },
      ],
    });
    expect(
      screen.getByTestId(
        gridGroupRowTestId(
          timelineViewSchemaId,
          "timeline.capture_state",
          "rough",
        ),
      ),
    ).toBeTruthy();
    await waitForVisibleGridRowRecordIds(container, [
      "20000000-0000-4000-8000-000000000002",
      "20000000-0000-4000-8000-000000000001",
    ]);

    const summaryInput = gridScalarInput(
      container,
      "20000000-0000-4000-8000-000000000001",
      "timeline.activity_synopsis_text",
    ) as HTMLInputElement;
    await changeInputValue(summaryInput, "Filtered anchor");
    expect(fetchMock).toHaveBeenCalledTimes(4);
    fireEvent.blur(summaryInput);

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(6);
    });
    expect(
      String(requireFetchCall(fetchMock, 4, "timeline patch request #4")[0]),
    ).toContain("/api/v1/records/20000000-0000-4000-8000-000000000001");
    expect(extractTimelinePatchBody(fetchMock, 4)).toMatchObject({
      base_row_version: 7,
      changes: [
        {
          field_key: "timeline.activity_synopsis_text",
          value: "Filtered anchor",
        },
      ],
    });
  });
});
