import {
  gridGroupRowSelector,
  gridScrollportClassName,
  workbookGridRowHeightPx,
} from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  createEvent,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { type ChangeEvent, createRef, useMemo, useState } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { decodeGridClipboard } from "./clipboardCodec";
import {
  assertGridRows,
  type GridCellAnchor,
  type GridCellStateInput,
  type GridEditorRenderContext,
  type SemanticDataGridProps,
} from "./core";
import { SemanticDataGrid as SemanticDataGridDomUnit } from "./domUnitBinding";
import { GridOperationalStatePlane } from "./GridOperationalStatePlane";
import {
  type GridColumn,
  type GridDataRow,
  type GridDensity,
  type GridHandle,
  type GridSortEntry,
  GridViewport,
  SemanticDataGrid,
} from "./index";
import { SemanticDataGrid as SemanticDataGridTestSupport } from "./test-support";

type HarnessRow = {
  readonly label: string;
  readonly state: string;
};

const columns: readonly GridColumn<HarnessRow>[] = [
  {
    fieldKey: "label",
    headerTestId: "label-header",
    label: "Label",
    renderCell: ({ row }) => row.label,
    sortableFieldKey: "label",
  },
  {
    fieldKey: "state",
    headerTestId: "state-header",
    label: "State",
    renderCell: ({ row }) => row.state,
    sortableFieldKey: "state",
    sortDisabled: true,
    sortDisabledReason: "State sorting disabled in this harness",
  },
];

function recordSelectionPresentation(row: GridDataRow<HarnessRow>) {
  return {
    label: `Select test record: ${row.data.label}`,
    description:
      row.rowIdentity.kind === "core_record"
        ? `Record ID: ${row.rowIdentity.recordId}`
        : undefined,
  };
}

const testSurface = { kind: "view_schema", viewSchemaId: "test.view" } as const;

const semanticContractBindings = [
  { Grid: SemanticDataGridDomUnit, name: "production DOM-unit" },
  { Grid: SemanticDataGridTestSupport, name: "test-support" },
] as const;

function decodeTestClipboard(
  offered: import("./clipboardCodec").ClipboardRepresentations,
) {
  const rawText = offered["text/plain"] ?? "";
  return { kind: "scalar" as const, rawText, value: rawText };
}

function gridAnchor(recordId: string, fieldKey: string) {
  return {
    fieldKey,
    rowIdentity: { kind: "core_record" as const, recordId },
    surface: testSurface,
  };
}

function ownRowClassNames(row: HTMLElement): readonly string[] {
  return row.className
    .split(" ")
    .filter((name) => name.startsWith("cartulary-grid-row"))
    .sort();
}

describe("grid-adapter", () => {
  it("keeps gutter header content and names aligned through empty explicit and grouped labels in both bindings", async () => {
    for (const { Grid } of semanticContractBindings) {
      const props: SemanticDataGridProps<HarnessRow> = {
        columns,
        dataRows: [
          {
            kind: "data",
            data: { label: "Alpha", state: "open" },
            rowIdentity: { kind: "core_record", recordId: "header-row" },
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
            gutterContent: (
              <span role="img" aria-label="Analyst focused on this row">
                A
              </span>
            ),
          },
        ],
        surface: testSurface,
      };
      const view = render(
        <Grid
          {...props}
          rowGutter={{ headerTestId: "gutter-header", width: 48 }}
        />,
      );
      for (const label of [
        undefined,
        null,
        false,
        true,
        "",
        " \t ",
        "Source row",
        <span key="explicit">Source row</span>,
      ]) {
        view.rerender(
          <Grid
            {...props}
            rowGutter={{ label, headerTestId: "gutter-header", width: 48 }}
          />,
        );
        const name =
          label === "Source row" ||
          (typeof label === "object" && label !== null)
            ? "Source row"
            : "Row";
        const header = screen.getByRole("columnheader", { name });
        expect(header.textContent).toBe(name);
        expect(screen.getByTestId("gutter-header")).toBe(header);
        expect(screen.getAllByRole("columnheader")).toHaveLength(3);
        expect(
          screen.getByLabelText("Analyst focused on this row"),
        ).toBeTruthy();
      }
      for (const rowGutter of [undefined, { label: "Source row", width: 48 }]) {
        for (const label of [undefined, "Grouped state"]) {
          view.rerender(
            <Grid
              {...props}
              rowGutter={rowGutter}
              grouping={{
                fieldKey: "state",
                label,
                getValue: (row) => row.state,
                formatLabel: (value) => String(value),
              }}
            />,
          );
          const header = screen.getByRole("columnheader", {
            name: label ?? "state",
          });
          expect(header.textContent).toBe(label ?? "state");
          expect(
            screen.queryByRole("columnheader", { name: "Row" }),
          ).toBeNull();
          expect(
            screen.queryByRole("columnheader", {
              name: "Source row",
            }),
          ).toBeNull();
          expect(screen.getAllByRole("columnheader")).toHaveLength(3);
        }
      }
      view.rerender(
        <Grid {...props} dataRows={[]} rowGutter={{ label: "" }} />,
      );
      expect(
        screen.getByRole("columnheader", { name: "Row" }).textContent,
      ).toBe("Row");
      // A header whose visible label abbreviates its name keeps the name.
      view.rerender(
        <Grid
          {...props}
          rowGutter={{
            accessibleLabel: "Source row",
            headerTestId: "gutter-header",
          }}
        />,
      );
      const abbreviated = screen.getByRole("columnheader", {
        name: "Source row",
      });
      expect(abbreviated.textContent).toBe("Row");
      expect(screen.getByTestId("gutter-header")).toBe(abbreviated);
      view.rerender(
        <Grid {...props} rowGutter={{ headerTestId: "gutter-header" }} />,
      );
      expect(
        screen.getByRole("columnheader", { name: "Row" }).textContent,
      ).toBe("Row");
      view.rerender(<Grid {...props} />);
      expect(screen.getAllByRole("columnheader")).toHaveLength(2);
      view.unmount();
    }
  });

  it("keeps readable record selection presentation bound to identity through updates and reorder in both bindings", async () => {
    for (const { Grid } of semanticContractBindings) {
      const firstRow: GridDataRow<HarnessRow> = {
        kind: "data",
        rowIdentity: { kind: "core_record", recordId: "presentation-first" },
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        data: { label: "Alpha", state: "open" },
        testId: "presentation-first-row",
      };
      const secondRow: GridDataRow<HarnessRow> = {
        ...firstRow,
        rowIdentity: { kind: "core_record", recordId: "presentation-second" },
        data: { label: "Alpha", state: "open" },
        testId: "presentation-second-row",
      };
      const onChange = vi.fn();
      const renderRows = (rows: readonly GridDataRow<HarnessRow>[]) => (
        <Grid
          surface={testSurface}
          columns={columns}
          dataRows={rows}
          coreRecordBulkSelection={{
            getRecordSelectionPresentation: recordSelectionPresentation,
            onSelectedRecordIdsChange: onChange,
            selectedRecordIds: new Set(["presentation-first"]),
          }}
        />
      );
      const view = render(renderRows([firstRow, secondRow]));
      const row = await screen.findByTestId("presentation-first-row");
      const first = within(row).getByRole("checkbox") as HTMLInputElement;
      expect(
        within(row).getByRole("checkbox", {
          name: "Select test record: Alpha",
        }),
      ).toBe(first);
      expect(first.getAttribute("aria-description")).toBe(
        "Record ID: presentation-first",
      );
      expect(
        within(screen.getByTestId("presentation-second-row"))
          .getByRole("checkbox")
          .getAttribute("aria-description"),
      ).toBe("Record ID: presentation-second");
      expect(first.checked).toBe(true);
      first.focus();
      view.rerender(
        renderRows([
          secondRow,
          {
            ...firstRow,
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 2 },
            data: { label: "Updated Alpha", state: "open" },
          },
        ]),
      );
      await waitFor(() =>
        expect(
          within(screen.getByTestId("presentation-first-row")).getByRole(
            "checkbox",
            { name: "Select test record: Updated Alpha" },
          ),
        ).toBe(first),
      );
      expect(document.activeElement).toBe(first);
      expect(first.checked).toBe(true);
      expect(
        screen
          .getByTestId("presentation-first-row")
          .getAttribute("data-grid-record-id"),
      ).toBe("presentation-first");
      expect(
        (
          screen.getByRole("checkbox", {
            name: "Select all loaded records",
          }) as HTMLInputElement
        ).indeterminate,
      ).toBe(true);
      expect(onChange).not.toHaveBeenCalled();
      fireEvent.click(first);
      expect(onChange).toHaveBeenCalledWith(new Set());
      view.unmount();
    }
  });
  it("restores overlay cell focus without replacing an independently selected range", async () => {
    for (const Grid of [SemanticDataGrid, SemanticDataGridTestSupport]) {
      const handle = createRef<GridHandle>();
      const changed = vi.fn();
      const range = {
        start: gridAnchor("a", "label"),
        end: gridAnchor("b", "state"),
      };
      render(
        <Grid
          ref={handle}
          surface={testSurface}
          columns={columns}
          dataRows={["a", "b", "c"].map((recordId) => ({
            kind: "data" as const,
            rowIdentity: { kind: "core_record" as const, recordId },
            data: { label: recordId, state: "open" },
          }))}
          cellRange={range}
          onCellRangeChange={changed}
          cellRangeSelection={{
            kind: "contiguous",
            scopeKey: "overlay",
            keyboardEntry: "cycle",
          }}
        />,
      );
      await act(async () => {
        expect(
          await handle.current?.requestFocus(
            { kind: "cell", anchor: gridAnchor("c", "label") },
            { preserveSelection: true },
          ),
        ).toBe("focused");
      });
      expect(changed).not.toHaveBeenCalled();
      expect(document.activeElement?.getAttribute("role")).toBe("gridcell");
      await act(async () => {
        await handle.current?.requestFocus({
          kind: "cell",
          anchor: gridAnchor("c", "label"),
        });
      });
      expect(changed).toHaveBeenLastCalledWith({
        start: gridAnchor("c", "label"),
        end: gridAnchor("c", "label"),
      });
      cleanup();
    }
  });
  it("returns focus to a cell outside the viewport without moving the scrollport", async () => {
    const handle = createRef<GridHandle>();
    const wideColumns: readonly GridColumn<HarnessRow>[] = Array.from(
      { length: 24 },
      (_, index) => ({
        fieldKey: `wide-${index}`,
        label: `Wide ${index}`,
        renderCell: ({ row }) => `${row.label} ${index}`,
        width: 180,
      }),
    );
    render(
      <GridViewport testId="focus-return-grid-shell">
        <SemanticDataGrid
          ref={handle}
          surface={testSurface}
          columns={wideColumns}
          dataRows={Array.from({ length: 200 }, (_, index) => ({
            kind: "data" as const,
            rowIdentity: {
              kind: "core_record" as const,
              recordId: `return-${index}`,
            },
            data: { label: `Record ${index}`, state: "open" },
          }))}
        />
      </GridViewport>,
    );
    const scrollport = handle.current?.getScrollElement();
    if (!scrollport) throw new Error("Missing grid viewport");
    const scrollTo = vi.fn((options?: ScrollToOptions | number) => {
      if (typeof options !== "object") return;
      scrollport.scrollLeft = options.left ?? scrollport.scrollLeft;
      scrollport.scrollTop = options.top ?? scrollport.scrollTop;
    });
    scrollport.scrollTo = scrollTo;
    const scrollIntoView = vi
      .spyOn(HTMLElement.prototype, "scrollIntoView")
      .mockImplementation(() => {
        scrollport.scrollLeft = 830;
      });
    const hidden = gridAnchor("return-199", "wide-23");
    const requestReturn = async () => {
      // The request settles after the render that mounts its cell.
      let result: ReturnType<GridHandle["requestFocus"]> | undefined;
      await act(async () => {
        result = handle.current?.requestFocus(
          { kind: "cell", anchor: hidden },
          { preserveViewport: true },
        );
      });
      await act(async () => {
        expect(await result).toBe("focused");
      });
    };

    // The vendor mounts the cell it has selected, so nothing has to scroll.
    expect(handle.current?.isAnchorRendered(hidden)).toBe(false);
    await requestReturn();
    expect(handle.current?.isAnchorRendered(hidden)).toBe(true);
    expect(document.activeElement?.textContent).toBe("Record 199 23");
    expect(scrollIntoView).not.toHaveBeenCalled();
    expect(scrollTo).not.toHaveBeenCalled();
    expect(scrollport.scrollLeft).toBe(0);

    // Selecting the vendor's selected cell again scrolls it into view. A
    // return puts the scrollport back.
    scrollport.focus();
    await requestReturn();
    expect(document.activeElement?.textContent).toBe("Record 199 23");
    expect(scrollport.scrollLeft).toBe(0);

    // Any other request reveals its target.
    scrollIntoView.mockClear();
    scrollTo.mockClear();
    await act(async () => {
      void handle.current?.requestFocus({
        kind: "cell",
        anchor: gridAnchor("return-150", "wide-20"),
      });
    });
    expect(
      scrollIntoView.mock.calls.length + scrollTo.mock.calls.length,
    ).toBeGreaterThan(0);
    scrollIntoView.mockRestore();
  });
  it("captures clear from Delete and the action handle while retaining the range and native keys", async () => {
    for (const { Grid } of semanticContractBindings) {
      const handle = createRef<GridHandle>();
      const onClearCells = vi.fn();
      const range = {
        start: gridAnchor("b", "state"),
        end: gridAnchor("a", "label"),
      };
      const dataRows: GridDataRow<HarnessRow>[] = ["a", "b"].map(
        (recordId) => ({
          kind: "data",
          rowIdentity: { kind: "core_record", recordId },
          mutationIdentity: { kind: "core_row_version", baseRowVersion: 2 },
          data: { label: recordId, state: "open" },
        }),
      );
      const changed = vi.fn();
      const view = render(
        <Grid
          ref={handle}
          surface={testSurface}
          columns={columns}
          dataRows={dataRows}
          cellRange={range}
          cellRangeSelection={{
            kind: "contiguous",
            scopeKey: "clear",
            keyboardEntry: "cycle",
          }}
          onCellRangeChange={changed}
          onClearCells={onClearCells}
        />,
      );
      await act(async () => {
        await handle.current?.requestFocus({ kind: "cell", anchor: range.end });
      });
      const active = document.activeElement;
      if (!(active instanceof HTMLElement)) throw new Error("Missing cell");
      const event = new KeyboardEvent("keydown", {
        key: "Delete",
        bubbles: true,
        cancelable: true,
      });
      fireEvent(active, event);
      expect(onClearCells).toHaveBeenCalledTimes(1);
      fireEvent(active, event);
      expect(onClearCells).toHaveBeenCalledTimes(1);
      fireEvent.keyDown(active, { key: "Delete", repeat: true });
      expect(onClearCells).toHaveBeenCalledTimes(1);
      expect(onClearCells.mock.calls[0]?.[0].targets).toHaveLength(4);
      expect(handle.current?.captureClearIntent?.()?.targets).toHaveLength(4);
      expect(changed).not.toHaveBeenCalled();
      fireEvent.keyDown(active, { key: "Backspace" });
      expect(onClearCells).toHaveBeenCalledTimes(1);
      fireEvent.keyDown(active, { key: "Delete", isComposing: true });
      expect(onClearCells).toHaveBeenCalledTimes(1);
      fireEvent.keyDown(active, { key: "Delete" });
      expect(onClearCells).toHaveBeenCalledTimes(2);
      view.unmount();
    }
  });
  it("detaches an unsubmitted editor for explicit browsing without committing or reopening it on return", async () => {
    const handle = createRef<GridHandle>();
    const commit = vi.fn(() => ({ kind: "admitted" as const }));
    const retainDraft = vi.fn();
    const cancel = vi.fn();
    const editable: readonly GridColumn<HarnessRow>[] = [
      {
        fieldKey: "label",
        label: "Label",
        contractWritable: true,
        renderCell: ({ row }) => (
          <span data-testid="browse-source">{row.label}</span>
        ),
        editor: {
          commit,
          discardDraft: cancel,
          retainDraft,
          initialDraftValue: (row) => row.label,
          renderEditor: (context) => (
            <input
              ref={context.focusTargetRef}
              aria-label="Browsing draft"
              value={String(context.draftValue)}
              onChange={(event) =>
                context.setDraftValue(event.currentTarget.value)
              }
            />
          ),
        },
      },
    ];
    const rows: readonly GridDataRow<HarnessRow>[] = [
      {
        kind: "data",
        rowIdentity: { kind: "core_record", recordId: "original" },
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 2 },
        data: { label: "Original", state: "open" },
      },
    ];
    const grid = (dataRows: typeof rows) => (
      <>
        <button
          type="button"
          data-grid-editor-external-action="true"
          onPointerDown={() => handle.current?.detachEdit?.()}
        >
          Load more
        </button>
        <SemanticDataGrid
          ref={handle}
          columns={editable}
          dataRows={dataRows}
          surface={testSurface}
        />
      </>
    );
    const view = render(grid(rows));
    const cell = screen
      .getByTestId("browse-source")
      .closest<HTMLElement>('[role="gridcell"]');
    if (!cell) throw new Error("Missing source cell");
    fireEvent.mouseDown(cell);
    fireEvent.click(cell);
    const editor = await screen.findByRole("textbox", {
      name: "Browsing draft",
    });
    fireEvent.change(editor, { target: { value: "unsubmitted exact value" } });
    const more = screen.getByRole("button", { name: "Load more" });
    fireEvent.pointerDown(more);
    act(() => more.focus());
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(commit).not.toHaveBeenCalled();
    expect(cancel).not.toHaveBeenCalled();
    expect(retainDraft).toHaveBeenCalled();
    view.rerender(grid([]));
    view.rerender(grid(rows));
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(document.activeElement).toBe(more);
  });
  beforeEach(() => {
    vi.stubGlobal(
      "IntersectionObserver",
      class {
        disconnect() {}
        observe() {}
        unobserve() {}
      },
    );
    vi.stubGlobal(
      "ResizeObserver",
      class {
        disconnect() {}
        observe() {}
        unobserve() {}
      },
    );
    vi.spyOn(HTMLElement.prototype, "clientHeight", "get").mockReturnValue(720);
    vi.spyOn(HTMLElement.prototype, "clientWidth", "get").mockReturnValue(1280);
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("publishes full presented membership and excludes collapsed records without depending on mounted cells", async () => {
    const handle = createRef<GridHandle>();
    const rows: GridDataRow<HarnessRow>[] = Array.from(
      { length: 80 },
      (_, index) => ({
        kind: "data",
        rowIdentity: { kind: "core_record", recordId: `presented-${index}` },
        data: {
          label: `Presented ${index}`,
          state: index < 40 ? "open" : "reviewed",
        },
      }),
    );
    render(
      <SemanticDataGrid
        ref={handle}
        surface={testSurface}
        columns={columns}
        dataRows={rows}
        grouping={{
          fieldKey: "state",
          getValue: (row) => row.state,
          formatLabel: (value) => String(value),
        }}
      />,
    );
    expect(
      handle.current?.presentation?.getSnapshot()?.rowIdentities,
    ).toHaveLength(80);
    expect(handle.current?.presentation?.getSnapshot()?.fieldKeys).toEqual([
      "label",
      "state",
    ]);
    const changed = vi.fn();
    const unsubscribe = handle.current?.presentation?.subscribe(changed);
    fireEvent.click(screen.getByRole("button", { name: "open" }));
    await waitFor(() =>
      expect(
        handle.current?.presentation?.getSnapshot()?.rowIdentities,
      ).toHaveLength(40),
    );
    expect(
      handle.current?.presentation?.getSnapshot()?.rowIdentities[0],
    ).toEqual(rows[40]?.rowIdentity);
    expect(changed).toHaveBeenCalled();
    unsubscribe?.();
  });

  it("forwards caller cancellation through the production focus wrapper before late registration", async () => {
    const handle = createRef<GridHandle>();
    const view = (ready: boolean) => (
      <SemanticDataGrid
        ref={handle}
        surface={testSurface}
        columns={[
          {
            fieldKey: "label",
            label: "Label",
            draftWritable: true,
            renderCell: ({ row }: { row: HarnessRow }) => row.label,
            renderDraftCell: ({ focusTargetRef }) =>
              ready ? (
                <input aria-label="Late find focus" ref={focusTargetRef} />
              ) : null,
          },
        ]}
        dataRows={[]}
        draftRow={{ kind: "draft", data: { label: "", state: "" } }}
      />
    );
    const rendered = render(view(false));
    const abort = new AbortController();
    const pending = handle.current?.requestFocus(
      { kind: "draft", fieldKey: "label" },
      { signal: abort.signal },
    );
    abort.abort();
    expect(await pending).toBe("cancelled");
    rendered.rerender(view(true));
    await act(async () => {});
    expect(document.activeElement).not.toBe(
      screen.getByRole("textbox", { name: "Late find focus" }),
    );
  });

  it("rejects missing and duplicate saved record identities", async () => {
    expect(() =>
      assertGridRows([
        {
          data: { label: "Alpha", state: "open" },
          kind: "data",
          rowIdentity: { kind: "core_record", recordId: " " },
        },
      ]),
    ).toThrow(/invalid semantic identity/i);

    expect(() =>
      assertGridRows([
        {
          data: { label: "Alpha", state: "open" },
          kind: "data",
          rowIdentity: { kind: "core_record", recordId: "record-1" },
        },
        {
          data: { label: "Beta", state: "open" },
          kind: "data",
          rowIdentity: { kind: "core_record", recordId: "record-1" },
        },
      ]),
    ).toThrow(/duplicate semantic row identity/i);
  });

  it("runs identity, state, grouping, sorting, and selection through both semantic bindings", async () => {
    for (const { Grid, name } of semanticContractBindings) {
      const onSelectedRecordIdsChange = vi.fn();
      const onSortChange = vi.fn();
      const contractColumns: readonly GridColumn<HarnessRow>[] = [
        {
          fieldKey: "label",
          headerTestId: `contract-label-header-${name}`,
          label: "Label",
          renderCell: ({ row }) => row.label,
          sortableFieldKey: "label",
        },
        {
          fieldKey: "state",
          label: "State",
          renderCell: ({ row }) => row.state,
        },
      ];
      const contractRows: readonly GridDataRow<HarnessRow>[] = [
        {
          data: { label: "Alpha", state: "open" },
          kind: "data",
          mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
          rowIdentity: { kind: "core_record", recordId: "contract-1" },
          testId: `contract-row-${name}`,
        },
      ];
      const view = render(
        <Grid
          activeRowIdentity={{
            kind: "core_record",
            recordId: "contract-1",
          }}
          columns={contractColumns}
          coreRecordBulkSelection={{
            getRecordSelectionPresentation: recordSelectionPresentation,
            onSelectedRecordIdsChange,
            selectedRecordIds: new Set(),
          }}
          dataRows={contractRows}
          dataState={{ kind: "stale_error", message: "Refresh failed." }}
          getCellState={({ anchor }) =>
            anchor.fieldKey === "label" ? { conflicted: true } : {}
          }
          grouping={{
            fieldKey: "state",
            formatLabel: (value) => (value === null ? null : String(value)),
            getTestId: () => `contract-group-${name}`,
            getValue: (row) => row.state,
          }}
          onSortChange={onSortChange}
          surface={testSurface}
        />,
      );

      expect(await screen.findByTestId(`contract-group-${name}`)).toBeTruthy();
      const row = screen.getByTestId(`contract-row-${name}`);
      expect(row.getAttribute("data-grid-row-identity-kind")).toBe(
        "core_record",
      );
      expect(row.getAttribute("data-grid-record-id")).toBe("contract-1");
      expect(row.getAttribute("aria-current")).toBe("true");
      const labelCell = row.querySelector<HTMLElement>(
        '[role="gridcell"][data-grid-field-key="label"], [data-grid-field-key="label"]',
      );
      expect(
        labelCell?.closest<HTMLElement>('[role="gridcell"]')?.dataset
          .gridPrimaryState ?? labelCell?.dataset.gridPrimaryState,
      ).toBe("conflicted");
      fireEvent.click(screen.getByTestId(`contract-label-header-${name}`));
      expect(onSortChange).toHaveBeenCalledWith([
        { direction: "asc", fieldKey: "label" },
      ]);
      fireEvent.click(within(row).getByRole("checkbox"));
      expect(onSelectedRecordIdsChange).toHaveBeenCalledWith(
        new Set(["contract-1"]),
      );
      expect(
        screen.getByText(
          "Refresh failed. Previously loaded rows may be stale.",
        ),
      ).toBeTruthy();

      view.unmount();
      cleanup();
    }
  });

  it("runs fail-closed capability admission through both semantic bindings", async () => {
    const admissionMessage =
      "Extension grid surfaces cannot enable Core mutation or bulk-selection capabilities.";
    for (const { Grid, name } of semanticContractBindings) {
      const safeExtensionProps = {
        columns: [
          {
            contractWritable: true,
            editor: {
              commit: () => ({ kind: "admitted" as const }),
              initialDraftValue: (row: HarnessRow) => row.label,
              renderEditor: ({
                focusTargetRef,
              }: GridEditorRenderContext<HarnessRow>) => (
                <input
                  aria-label={`Unsafe editor ${name}`}
                  ref={focusTargetRef}
                />
              ),
            },
            fieldKey: "label",
            label: "Label",
            renderCell: ({ row }: { readonly row: HarnessRow }) => row.label,
          },
        ],
        dataRows: [
          {
            data: { label: "Extension row", state: "accepted" },
            kind: "data" as const,
            rowIdentity: {
              extensionProfileId: "network_flow_activity",
              kind: "extension_resource" as const,
              resourceId: "contract-extension-1",
              resourceKind: "accepted_flow_row",
            },
          },
        ],
        readOnlyDescription: "Extension rows are read-only.",
        surface: {
          extensionProfileId: "network_flow_activity",
          gridSchemaId: "network_flow.accepted_rows.v1",
          kind: "extension_grid" as const,
          workspaceKey: "contract-workspace",
        },
      } as unknown as SemanticDataGridProps<HarnessRow>;
      render(<Grid {...safeExtensionProps} />);
      expect(await screen.findByText("Extension row")).toBeTruthy();
      cleanup();
      // Each capability alone must fail closed, so a binding that drops one
      // forwarded capability is detected.
      for (const [capability, value] of [
        [
          "actionsColumn",
          {
            label: "Unsafe actions",
            renderCell: () => <button type="button">Unsafe action</button>,
          },
        ],
        ["allowPasteCreateRows", true],
        ["clipboardPaste", { decode: decodeTestClipboard, onPaste: vi.fn() }],
        [
          "coreRecordBulkSelection",
          {
            onSelectedRecordIdsChange: vi.fn(),
            selectedRecordIds: new Set<string>(),
          },
        ],
        [
          "draftRow",
          {
            data: { label: "Unsafe draft", state: "draft" },
            kind: "draft" as const,
          },
        ],
        ["interactionMode", { kind: "editable" as const }],
        ["onFillCells", vi.fn()],
        ["onClearCells", vi.fn()],
      ] as const) {
        const unsafeExtensionProps = {
          ...safeExtensionProps,
          [capability]: value,
        } as unknown as SemanticDataGridProps<HarnessRow>;
        expect(
          () => render(<Grid {...unsafeExtensionProps} />),
          `${name} ${capability}`,
        ).toThrow(admissionMessage);
        cleanup();
      }
    }
  });

  it("separates recordless table insertion from native draft clipboard editing", () => {
    for (const { Grid, name } of semanticContractBindings) {
      const onDraftPaste = vi.fn(() => true);
      const onPaste = vi.fn();
      const onError = vi.fn();
      const insertionColumns: readonly GridColumn<HarnessRow>[] = [
        {
          fieldKey: "label",
          label: "Label",
          contractWritable: true,
          renderCell: ({ row }) => row.label,
          renderDraftCell: () => (
            <input
              aria-label={`Insertion ${name}`}
              onPaste={(event) => event.stopPropagation()}
            />
          ),
          editor: {
            commit: () => ({ kind: "admitted" as const }),
            initialDraftValue: (row) => row.label,
            renderEditor: () => <input aria-label={`Committed ${name}`} />,
          },
        },
        {
          fieldKey: "state",
          label: "State",
          renderCell: ({ row }) => row.state,
        },
      ];
      const props = {
        columns: insertionColumns,
        surface: testSurface,
        dataRows: [
          {
            kind: "data" as const,
            data: { label: "Existing", state: "open" },
            rowIdentity: {
              kind: "core_record" as const,
              recordId: "existing-1",
            },
            mutationIdentity: {
              kind: "core_row_version" as const,
              baseRowVersion: 3,
            },
          },
        ],
        draftRow: { kind: "draft" as const, data: { label: "", state: "" } },
        clipboardPaste: {
          decode: decodeGridClipboard,
          onPaste,
          onDraftPaste,
          onError,
        },
        allowPasteCreateRows: true,
      };
      const view = render(<Grid {...props} />);
      const editor = screen.getByLabelText(`Insertion ${name}`);
      const cell = editor.closest<HTMLElement>('[role="gridcell"]');
      if (!cell) throw new Error("Missing insertion cell");
      const paste = (element: HTMLElement, value: string) =>
        fireEvent.paste(element, {
          clipboardData: { types: ["text/plain"], getData: () => value },
        });
      editor.focus();
      expect(paste(editor, "First\nSecond")).toBe(true);
      expect(onDraftPaste).not.toHaveBeenCalled();
      fireEvent.keyDown(editor, { key: "Escape" });
      expect(document.activeElement).toBe(cell);
      expect(paste(cell, "First\nSecond")).toBe(false);
      expect(onDraftPaste).toHaveBeenCalledExactlyOnceWith({
        fieldKey: "label",
        input: expect.objectContaining({
          kind: "table",
          values: [["First"], ["Second"]],
        }),
        targetResolution: {
          columns: ["label"],
          rowTargets: [
            { kind: "create", createIndex: 0, surface: testSurface },
            { kind: "create", createIndex: 1, surface: testSurface },
          ],
        },
      });
      expect(onPaste).not.toHaveBeenCalled();
      expect(screen.getByText("Existing")).toBeTruthy();
      onDraftPaste.mockClear();
      paste(cell, "First\tRead only");
      expect(onError).toHaveBeenCalled();
      paste(cell, "Scalar");
      expect(onDraftPaste).not.toHaveBeenCalled();
      fireEvent.keyDown(cell, { key: "Enter" });
      expect(document.activeElement).toBe(editor);
      fireEvent.input(editor, { target: { value: "Retained draft" } });
      fireEvent.keyDown(editor, { key: "Escape" });
      expect(document.activeElement).toBe(editor);
      view.rerender(<Grid {...props} allowPasteCreateRows={false} />);
      paste(cell, "First\nSecond");
      expect(onDraftPaste).not.toHaveBeenCalled();
      view.unmount();
      cleanup();
    }
  });

  it("runs active-cell, navigation, range, copy, paste, fill, and handle behavior through both semantic bindings", async () => {
    for (const { Grid, name } of semanticContractBindings) {
      const handle = createRef<GridHandle>();
      const onActiveCellChange = vi.fn();
      const onCellRangeChange = vi.fn();
      const onCopyCell = vi.fn();
      const onFillCells = vi.fn();
      const onPaste = vi.fn();
      const interactiveColumns: readonly GridColumn<HarnessRow>[] = [
        {
          contractWritable: true,
          editor: {
            commit: () => ({ kind: "admitted" as const }),
            initialDraftValue: (row) => row.label,
            renderEditor: ({ focusTargetRef }) => (
              <input
                aria-label={`Contract label editor ${name}`}
                ref={focusTargetRef}
              />
            ),
          },
          fieldKey: "label",
          getClipboardValue: (row) => row.label,
          label: "Label",
          renderCell: ({ row }) => row.label,
        },
        {
          fieldKey: "state",
          getClipboardValue: (row) => row.state,
          label: "State",
          renderCell: ({ row }) => row.state,
        },
      ];
      const interactiveRows: readonly GridDataRow<HarnessRow>[] = [
        {
          data: { label: "Alpha", state: "open" },
          kind: "data",
          mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
          rowIdentity: { kind: "core_record", recordId: "contract-1" },
        },
        {
          data: { label: "Beta", state: "reviewed" },
          kind: "data",
          mutationIdentity: { kind: "core_row_version", baseRowVersion: 2 },
          rowIdentity: { kind: "core_record", recordId: "contract-2" },
        },
      ];
      const view = render(
        <Grid
          ref={handle}
          clipboardPaste={{ decode: decodeTestClipboard, onPaste }}
          columns={interactiveColumns}
          dataRows={interactiveRows}
          onActiveCellChange={onActiveCellChange}
          onCellRangeChange={onCellRangeChange}
          onCopyCell={onCopyCell}
          onFillCells={onFillCells}
          surface={testSurface}
        />,
      );
      const alpha = gridAnchor("contract-1", "label");
      const alphaState = gridAnchor("contract-1", "state");
      const beta = gridAnchor("contract-2", "label");

      expect(
        await handle.current?.requestFocus({ kind: "cell", anchor: alpha }),
      ).toBe("focused");
      expect(onActiveCellChange).toHaveBeenCalledTimes(1);
      expect(
        await handle.current?.requestFocus({ kind: "cell", anchor: alpha }),
      ).toBe("focused");
      expect(onActiveCellChange).toHaveBeenCalledTimes(1);
      expect(handle.current?.moveFocus(alpha, { key: "ArrowRight" })).toEqual(
        alphaState,
      );
      await waitFor(() => expect(onActiveCellChange).toHaveBeenCalledTimes(2));
      await act(async () => {
        expect(
          await handle.current?.requestFocus({ kind: "cell", anchor: alpha }),
        ).toBe("focused");
      });

      const alphaCell = screen
        .getByText("Alpha")
        .closest<HTMLElement>('[role="gridcell"]');
      if (alphaCell === null) throw new Error(`Missing ${name} Alpha cell`);
      fireEvent.keyDown(alphaCell, { key: "ArrowDown", shiftKey: true });
      await waitFor(() =>
        expect(onCellRangeChange).toHaveBeenCalledWith({
          end: beta,
          start: alpha,
        }),
      );
      const betaCell = screen
        .getByText("Beta")
        .closest<HTMLElement>('[role="gridcell"]');
      if (betaCell === null) throw new Error(`Missing ${name} Beta cell`);
      const setClipboardData = vi.fn();
      fireEvent.copy(betaCell, {
        clipboardData: { setData: setClipboardData },
      });
      expect(setClipboardData).toHaveBeenCalledWith(
        "text/plain",
        "Alpha\nBeta",
      );
      expect(onCopyCell).toHaveBeenCalledWith(
        expect.objectContaining({ anchor: beta }),
      );

      fireEvent.keyDown(betaCell, { ctrlKey: true, key: "d" });
      await waitFor(() => expect(onFillCells).toHaveBeenCalledTimes(1));
      expect(onFillCells).toHaveBeenCalledWith(
        expect.objectContaining({
          range: { end: beta, start: alpha },
          targets: [expect.objectContaining(beta)],
        }),
      );
      fireEvent.paste(betaCell, {
        clipboardData: { types: ["text/plain"], getData: () => "Gamma" },
      });
      expect(onPaste).toHaveBeenCalledWith(
        expect.objectContaining({ target: expect.objectContaining(beta) }),
      );
      expect(
        handle.current?.planPasteTargets(alpha, {
          columnCount: 1,
          rowCount: 2,
        }),
      ).toEqual(
        expect.objectContaining({
          columns: ["label"],
          rowTargets: expect.any(Array),
        }),
      );
      expect(await handle.current?.requestFocus({ kind: "root" })).toBe(
        "focused",
      );
      expect(document.activeElement).toBe(handle.current?.getScrollElement());

      view.unmount();
      cleanup();
    }
  });

  it("keeps creation focus independent from patch eligibility through registration and authority changes", async () => {
    for (const { Grid } of semanticContractBindings) {
      const handle = createRef<GridHandle>();
      const row: GridDataRow<HarnessRow> = {
        data: { label: "Alpha", state: "open" },
        kind: "data",
        rowIdentity: { kind: "core_record", recordId: "create-only" },
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 7 },
      };
      const view = (
        registered: boolean,
        mode: "authoring" | "read_only" = "authoring",
        disabled = false,
        hidden = false,
      ) => (
        <Grid
          ref={handle}
          surface={testSurface}
          interactionMode={
            mode === "authoring"
              ? { kind: "editable" }
              : { kind: "read_only", label: "Read only" }
          }
          columns={[
            {
              fieldKey: "label",
              label: "Label",
              contractWritable: false,
              draftWritable: true,
              renderCell: ({ row }) => row.label,
              renderDraftCell: ({ focusTargetRef }) =>
                registered ? (
                  <input
                    aria-label="Creation only"
                    ref={focusTargetRef}
                    disabled={disabled}
                    hidden={hidden}
                  />
                ) : null,
            },
          ]}
          dataRows={[row]}
          draftRow={{ kind: "draft", data: { label: "", state: "open" } }}
        />
      );
      const rendered = render(view(false));
      const finished = vi.fn();
      const request = handle.current?.requestFocus({
        kind: "draft",
        fieldKey: "label",
      });
      void request?.then(finished);
      await act(async () => {});
      expect(finished).not.toHaveBeenCalled();
      rendered.rerender(view(true));
      expect(await request).toBe("focused");
      expect(document.activeElement).toBe(
        screen.getByRole("textbox", { name: "Creation only" }),
      );
      expect(
        handle.current?.activateEdit(gridAnchor("create-only", "label")),
      ).toBe(false);
      rendered.rerender(view(true, "authoring", true));
      expect(
        await handle.current?.requestFocus({
          kind: "draft",
          fieldKey: "label",
        }),
      ).toBe("unavailable");
      rendered.rerender(view(true, "authoring", false, true));
      expect(
        await handle.current?.requestFocus({
          kind: "draft",
          fieldKey: "label",
        }),
      ).toBe("unavailable");
      rendered.rerender(view(false));
      const revoked = handle.current?.requestFocus({
        kind: "draft",
        fieldKey: "label",
      });
      rendered.rerender(view(true, "read_only"));
      expect(await revoked).toBe("cancelled");
      expect(
        await handle.current?.requestFocus({
          kind: "cell",
          anchor: gridAnchor("create-only", "label"),
        }),
      ).toBe("focused");
      rendered.rerender(view(false));
      const unmounted = handle.current?.requestFocus({
        kind: "draft",
        fieldKey: "label",
      });
      rendered.unmount();
      expect(await unmounted).toBe("cancelled");
    }
  });

  it("runs editor outcomes and draft focus through both semantic bindings", async () => {
    for (const { Grid, name } of semanticContractBindings) {
      const handle = createRef<GridHandle>();
      const commit = vi
        .fn()
        .mockReturnValueOnce({
          kind: "validation_error",
          message: "Correct the contract value.",
        })
        .mockReturnValue({ kind: "admitted" });
      const onActiveCellChange = vi.fn();
      const view = render(
        <Grid
          ref={handle}
          columns={[
            {
              contractWritable: true,
              editor: {
                commit,
                initialDraftValue: (row: HarnessRow) => row.label,
                renderEditor: (context) => (
                  <div>
                    <input
                      aria-label={`Contract editor ${name}`}
                      ref={context.focusTargetRef}
                      value={String(context.draftValue)}
                      onChange={(event) =>
                        context.setDraftValue(event.currentTarget.value)
                      }
                    />
                    <button type="button" onClick={() => void context.commit()}>
                      Save contract value
                    </button>
                    {context.outcome?.kind === "validation_error" ? (
                      <span>{context.outcome.message}</span>
                    ) : null}
                  </div>
                ),
              },
              fieldKey: "label",
              label: "Label",
              renderCell: ({ row }) => row.label,
              draftWritable: true,
              renderDraftCell: ({ focusTargetRef }) => (
                <input
                  aria-label={`Contract draft ${name}`}
                  ref={focusTargetRef}
                />
              ),
            },
          ]}
          dataRows={[
            {
              data: { label: "Alpha", state: "open" },
              kind: "data",
              mutationIdentity: {
                kind: "core_row_version",
                baseRowVersion: 1,
              },
              rowIdentity: { kind: "core_record", recordId: "contract-1" },
            },
            {
              data: { label: "Beta", state: "open" },
              kind: "data",
              mutationIdentity: {
                kind: "core_row_version",
                baseRowVersion: 1,
              },
              rowIdentity: { kind: "core_record", recordId: "contract-2" },
            },
          ]}
          draftRow={{
            data: { label: "", state: "open" },
            kind: "draft",
          }}
          getCellState={() => ({ invalid: { message: "Earlier rejection." } })}
          onActiveCellChange={onActiveCellChange}
          surface={testSurface}
        />,
      );
      const anchor = gridAnchor("contract-1", "label");

      expect(
        await handle.current?.requestFocus({
          kind: "draft",
          fieldKey: "label",
        }),
      ).toBe("focused");
      expect(document.activeElement).toBe(
        screen.getByRole("textbox", { name: `Contract draft ${name}` }),
      );
      expect(handle.current?.activateEdit(anchor)).toBe(true);
      expect(
        handle.current?.activateEdit({
          ...anchor,
          fieldKey: "missing",
        }),
      ).toBe(false);
      expect(
        await screen.findByRole("textbox", { name: `Contract editor ${name}` }),
      ).toBeTruthy();
      // An editor opened on a rejected cell starts with that rejection.
      expect(screen.getAllByText("Earlier rejection.").length).toBeGreaterThan(
        0,
      );
      fireEvent.click(
        screen.getByRole("button", { name: "Save contract value" }),
      );
      expect(
        (await screen.findAllByText("Correct the contract value.")).length,
      ).toBeGreaterThan(0);
      expect(screen.queryByText("Earlier rejection.")).toBeNull();
      expect(
        screen.getByRole("textbox", { name: `Contract editor ${name}` }),
      ).toBeTruthy();
      fireEvent.click(
        screen.getByRole("button", { name: "Save contract value" }),
      );
      await waitFor(() =>
        expect(
          screen.queryByRole("textbox", { name: `Contract editor ${name}` }),
        ).toBeNull(),
      );

      // Enter commits from the grid's own editor frame, so an editor needs no
      // handler of its own: the next row's cell takes focus, and Shift+Enter
      // goes back.
      const press = async (from: GridCellAnchor, shiftKey: boolean) => {
        expect(handle.current?.activateEdit(from)).toBe(true);
        const key = createEvent.keyDown(
          await screen.findByRole("textbox", {
            name: `Contract editor ${name}`,
          }),
          { key: "Enter", shiftKey },
        );
        fireEvent(document.activeElement as HTMLElement, key);
        expect(key.defaultPrevented).toBe(true);
        await waitFor(() =>
          expect(
            screen.queryByRole("textbox", { name: `Contract editor ${name}` }),
          ).toBeNull(),
        );
      };
      const below = gridAnchor("contract-2", "label");
      await press(anchor, false);
      expect(commit).toHaveBeenCalledTimes(3);
      await waitFor(() =>
        expect(onActiveCellChange).toHaveBeenLastCalledWith(below),
      );
      await press(below, true);
      expect(commit).toHaveBeenCalledTimes(4);
      await waitFor(() =>
        expect(onActiveCellChange).toHaveBeenLastCalledWith(anchor),
      );

      view.unmount();
      cleanup();
    }
  });

  it("closes an editor without an edit and leaves its owner alone through both semantic bindings", async () => {
    for (const { Grid, name } of semanticContractBindings) {
      const handle = createRef<GridHandle>();
      const commit = vi.fn(() => ({ kind: "admitted" as const }));
      const onActiveCellChange = vi.fn();
      const edits = new Map<string, unknown>();
      const retainDraft = vi.fn((row: HarnessRow, value: unknown) => {
        edits.set(row.label, value);
      });
      const row = (recordId: string, label: string) => ({
        data: { label, state: "open" },
        kind: "data" as const,
        mutationIdentity: {
          kind: "core_row_version" as const,
          baseRowVersion: 1,
        },
        rowIdentity: { kind: "core_record" as const, recordId },
      });
      const grid = (rows: readonly GridDataRow<HarnessRow>[]) => (
        <Grid
          ref={handle}
          columns={[
            {
              contractWritable: true,
              editor: {
                commit,
                hasEdit: (row: HarnessRow) => edits.has(row.label),
                initialDraftValue: (row: HarnessRow) =>
                  edits.get(row.label) ?? row.label,
                renderEditor: (context) => (
                  <input
                    aria-label={`Unchanged editor ${name}`}
                    ref={context.focusTargetRef}
                    value={String(context.draftValue)}
                    onChange={(event) =>
                      context.setDraftValue(event.currentTarget.value)
                    }
                  />
                ),
                retainDraft,
              },
              fieldKey: "label",
              label: "Label",
              renderCell: ({ row }) => row.label,
            },
          ]}
          dataRows={rows}
          onActiveCellChange={onActiveCellChange}
          surface={testSurface}
        />
      );
      const top = row("unchanged-0", "Top"),
        from = row("unchanged-1", "Alpha"),
        below = row("unchanged-2", "Beta");
      const view = render(grid([top, from, below]));
      const editor = () =>
        screen.findByRole<HTMLInputElement>("textbox", {
          name: `Unchanged editor ${name}`,
        });
      const leave = async () => {
        fireEvent.keyDown(await editor(), { key: "Enter" });
        await waitFor(() =>
          expect(
            screen.queryByRole("textbox", { name: `Unchanged editor ${name}` }),
          ).toBeNull(),
        );
        await waitFor(() =>
          expect(onActiveCellChange).toHaveBeenLastCalledWith(
            gridAnchor("unchanged-2", "label"),
          ),
        );
      };
      const anchor = gridAnchor("unchanged-1", "label");

      // Enter leads to the next row, and there was nothing to write.
      expect(handle.current?.activateEdit(anchor)).toBe(true);
      await leave();
      expect(commit).not.toHaveBeenCalled();

      // A caret the analyst placed is no edit, also where the editor is
      // mounted again because a row above it left.
      expect(handle.current?.activateEdit(anchor)).toBe(true);
      const placed = await editor();
      placed.setSelectionRange(2, 2);
      fireEvent.select(placed);
      view.rerender(grid([from, below]));
      await leave();
      expect(retainDraft).not.toHaveBeenCalled();
      expect(commit).not.toHaveBeenCalled();

      // The owner decides what its edit is worth, equal text included.
      expect(handle.current?.activateEdit(anchor)).toBe(true);
      fireEvent.change(await editor(), { target: { value: "Alpha x" } });
      fireEvent.change(await editor(), { target: { value: "Alpha" } });
      await leave();
      expect(commit).toHaveBeenCalledTimes(1);
      expect(commit).toHaveBeenLastCalledWith(
        expect.objectContaining({ draftValue: "Alpha" }),
      );

      // So is an edit the owner kept from an earlier editor.
      expect(handle.current?.activateEdit(anchor)).toBe(true);
      await leave();
      expect(commit).toHaveBeenCalledTimes(2);

      view.unmount();
      cleanup();
    }
  });

  it("renders, selects, and focuses extension resources without Core identities", async () => {
    const handle = createRef<GridHandle>();
    const onSelectRow = vi.fn();
    const extensionSurface = {
      kind: "extension_grid",
      extensionProfileId: "network_flow_activity",
      workspaceKey: "incident-1",
      gridSchemaId: "network_flow.accepted_rows.v1",
    } as const;
    const rowIdentity = {
      kind: "extension_resource",
      extensionProfileId: "network_flow_activity",
      resourceKind: "accepted_flow_row",
      resourceId: "flow-row-1",
    } as const;

    const grid = (label: string) => (
      <SemanticDataGrid
        ref={handle}
        accessibleLabel={label}
        columns={[
          {
            fieldKey: "label",
            getClipboardValue: (row) => row.label,
            label: "Label",
            renderCell: ({ row }) => (
              <span data-testid="extension-live-cell">{row.label}</span>
            ),
          },
        ]}
        dataRows={[
          {
            data: { label: "Flow 1", state: "accepted" },
            kind: "data",
            rowIdentity,
            testId: "extension-live-row",
          },
        ]}
        onSelectRow={onSelectRow}
        readOnlyDescription="Analysis rows are read-only. Selection and copy are available."
        surface={extensionSurface}
      />
    );
    const rendered = render(grid("Accepted Network Flow resources"));

    // A grid that never edits declares no interaction mode: it draws no state
    // over its rows, and its description says what it is (Design §12.8).
    const liveGrid = screen.getByRole("grid", {
      name: "Accepted Network Flow resources",
    });
    expect(liveGrid.getAttribute("aria-description")).toContain(
      "Analysis rows are read-only. Selection and copy are available.",
    );
    await waitFor(() =>
      expect(liveGrid.getAttribute("aria-readonly")).toBe("true"),
    );
    expect(
      rendered.container.querySelector(
        ".cartulary-grid-operational-state-plane",
      ),
    ).toBeNull();
    const row = await screen.findByTestId("extension-live-row");
    expect(row.getAttribute("data-grid-row-identity-kind")).toBe(
      "extension_resource",
    );
    expect(row.getAttribute("data-grid-record-id")).toBeNull();
    const cell = await screen.findByTestId("extension-live-cell");
    fireEvent.click(cell.closest('[role="gridcell"]') as HTMLElement);
    expect(onSelectRow).toHaveBeenCalledWith(rowIdentity);
    const anchor = {
      fieldKey: "label",
      rowIdentity,
      surface: extensionSurface,
    };
    const viewport = handle.current?.getScrollElement();
    if (!viewport) throw new Error("Missing grid viewport");
    const scroll = vi
      .spyOn(HTMLElement.prototype, "scrollIntoView")
      .mockImplementation(() => {
        viewport.scrollLeft = 830;
      });
    expect(
      await handle.current?.requestFocus({ kind: "cell", anchor: anchor }),
    ).toBe("focused");
    viewport.scrollLeft = 752;
    // A later projection render must not continue a completed focus scroll.
    rendered.rerender(grid("Refreshed Network Flow resources"));
    expect(viewport.scrollLeft).toBe(752);
    scroll.mockRestore();
  });

  it("groups extension resources in the live grid without changing their identities", async () => {
    render(
      <SemanticDataGrid
        columns={columns}
        dataRows={[
          {
            data: { label: "Flow 1", state: "accepted" },
            kind: "data",
            rowIdentity: {
              kind: "extension_resource",
              extensionProfileId: "network_flow_activity",
              resourceKind: "graph_contributor",
              resourceId: "contributor-1",
            },
            testId: "extension-grouped-row",
          },
        ]}
        grouping={{
          fieldKey: "state",
          formatLabel: (value) => (value === null ? null : String(value)),
          getTestId: () => "extension-group-row",
          getValue: (row) => row.state,
        }}
        readOnlyDescription="Contributors are read-only."
        surface={{
          kind: "extension_grid",
          extensionProfileId: "network_flow_activity",
          workspaceKey: "incident-1",
          gridSchemaId: "network_flow.graph_contributors.v1",
        }}
      />,
    );

    expect(await screen.findByTestId("extension-group-row")).toBeTruthy();
    const row = await screen.findByTestId("extension-grouped-row");
    expect(row.getAttribute("data-grid-row-identity-kind")).toBe(
      "extension_resource",
    );
    expect(row.getAttribute("data-grid-record-id")).toBeNull();
  });

  it("fails closed when untyped callers attach Core mutation capabilities to extension grids", async () => {
    const unsafe = {
      columns,
      dataRows: [],
      onFillCells: vi.fn(),
      surface: {
        kind: "extension_grid",
        extensionProfileId: "network_flow_activity",
        workspaceKey: "incident-1",
        gridSchemaId: "network_flow.accepted_rows.v1",
      },
    } as unknown as SemanticDataGridProps<HarnessRow>;

    expect(() => render(<SemanticDataGrid {...unsafe} />)).toThrow(
      "Extension grid surfaces cannot enable Core mutation or bulk-selection capabilities.",
    );
  });

  it("renders semantic data states without manufacturing rows and keeps interaction mode independent", async () => {
    const onAction = vi.fn();
    const { container, rerender } = render(
      <SemanticDataGrid
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
        columns={columns}
        dataState={{
          generationKey: "records-1",
          kind: "initial_loading",
          surfaceLabel: "Records",
        }}
        interactionMode={{ kind: "read_only", label: "Closed, read-only" }}
        dataRows={[]}
      />,
    );

    expect(screen.getByText("Loading Records…")).toBeTruthy();
    expect(screen.getByText("Closed, read-only")).toBeTruthy();
    await waitFor(() => {
      expect(screen.getByRole("grid").getAttribute("aria-busy")).toBe("true");
      expect(screen.getByRole("grid").getAttribute("aria-readonly")).toBe(
        "true",
      );
    });
    expect(
      container.querySelector('[data-cartulary-grid-row-kind="data"]'),
    ).toBeNull();

    rerender(
      <SemanticDataGrid
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
        columns={columns}
        dataState={{
          action: { label: "Clear filters", onInvoke: onAction },
          kind: "filtered_empty",
        }}
        dataRows={[]}
      />,
    );
    expect(screen.getByText("No rows match the current filters.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Clear filters" }));
    expect(onAction).toHaveBeenCalledOnce();

    rerender(
      <SemanticDataGrid
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
        columns={columns}
        dataState={{
          kind: "stale_error",
          message: "Refresh failed.",
        }}
        dataRows={[
          {
            data: { label: "Retained", state: "saved" },
            kind: "data",
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 4 },
            rowIdentity: { kind: "core_record", recordId: "record-retained" },
          },
        ]}
      />,
    );
    expect(
      screen.getByText("Refresh failed. Previously loaded rows may be stale."),
    ).toBeTruthy();
    expect(
      container.querySelector('[data-grid-record-id="record-retained"]'),
    ).toBeTruthy();
  });

  it("applies the same closed operational-state retention and composition policy in production and test support", async () => {
    for (const { Grid, name } of semanticContractBindings) {
      const labelColumn = columns[0];
      const stateColumn = columns[1];
      if (labelColumn === undefined || stateColumn === undefined) {
        throw new Error("Operational-state fixture requires two columns.");
      }
      const ownerRow: GridDataRow<HarnessRow> = {
        data: { label: "Authorized", state: "saved" },
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        rowIdentity: {
          kind: "core_record",
          recordId: `operational-${name}`,
        },
        testId: `operational-row-${name}`,
      };
      const operationalColumns: readonly GridColumn<HarnessRow>[] = [
        {
          ...labelColumn,
          draftWritable: true,
          renderDraftCell: ({ focusTargetRef }) => (
            <input aria-label={`Draft label ${name}`} ref={focusTargetRef} />
          ),
        },
        stateColumn,
      ];
      const operationalProps = {
        columns: operationalColumns,
        dataRows: [ownerRow],
        draftRow: {
          data: { label: "", state: "" },
          kind: "draft" as const,
          testId: `operational-draft-${name}`,
        },
        surface: testSurface,
      };
      const onCreate = vi.fn();
      const view = render(
        <Grid
          {...operationalProps}
          dataState={{
            action: { label: "Add row", onInvoke: onCreate },
            kind: "empty",
            message: "Query completed with no records.",
          }}
        />,
      );

      expect(screen.getByText("Query completed with no records.")).toBeTruthy();
      expect(screen.queryByTestId(`operational-row-${name}`)).toBeNull();
      expect(screen.getByTestId(`operational-draft-${name}`)).toBeTruthy();
      expect(screen.getByRole("button", { name: "Add row" })).toBeTruthy();

      view.rerender(
        <Grid
          {...operationalProps}
          dataState={{
            generationKey: "initial-1",
            kind: "initial_loading",
            surfaceLabel: "Records",
          }}
          interactionMode={{ kind: "read_only", label: "Closed, read-only" }}
        />,
      );
      expect(screen.getByText("Loading Records…")).toBeTruthy();
      expect(screen.getByText("Closed, read-only")).toBeTruthy();
      expect(screen.queryByTestId(`operational-row-${name}`)).toBeNull();
      expect(screen.queryByTestId(`operational-draft-${name}`)).toBeNull();
      expect(screen.queryByRole("button", { name: "Retry" })).toBeNull();

      const onClearFilters = vi.fn();
      view.rerender(
        <Grid
          {...operationalProps}
          dataState={{
            action: {
              label: "Clear filters",
              onInvoke: onClearFilters,
            },
            kind: "filtered_empty",
          }}
        />,
      );
      expect(
        screen.getByText("No rows match the current filters."),
      ).toBeTruthy();
      expect(screen.queryByTestId(`operational-row-${name}`)).toBeNull();
      expect(screen.getByTestId(`operational-draft-${name}`)).toBeTruthy();

      view.rerender(
        <Grid
          {...operationalProps}
          dataState={{ kind: "refreshing", surfaceLabel: "Records" }}
        />,
      );
      expect(screen.getByText("Refreshing Records…")).toBeTruthy();
      expect(screen.getByTestId(`operational-row-${name}`)).toBeTruthy();
      expect(screen.getByTestId(`operational-draft-${name}`)).toBeTruthy();

      view.rerender(
        <Grid
          {...operationalProps}
          dataState={{ kind: "stale_error", message: "Refresh failed." }}
        />,
      );
      expect(screen.getByRole("alert").textContent).toContain(
        "Previously loaded rows may be stale.",
      );
      expect(screen.getByTestId(`operational-row-${name}`)).toBeTruthy();

      view.rerender(
        <Grid
          {...operationalProps}
          dataState={{ kind: "unavailable", message: "Records unavailable." }}
        />,
      );
      expect(screen.getByText("Records unavailable.")).toBeTruthy();
      expect(screen.queryByTestId(`operational-row-${name}`)).toBeNull();
      expect(screen.queryByTestId(`operational-draft-${name}`)).toBeNull();
      expect(
        screen
          .getByRole("grid")
          .closest(".cartulary-grid-binding-content")
          ?.hasAttribute("inert"),
      ).toBe(true);

      view.rerender(
        <Grid
          {...operationalProps}
          dataState={{ kind: "permission_denied" }}
          interactionMode={{ kind: "read_only", label: "Closed, read-only" }}
        />,
      );
      expect(
        screen.getByText("You no longer have access to this workbook."),
      ).toBeTruthy();
      expect(screen.queryByText("Closed, read-only")).toBeNull();
      // The retained inert grid may still contain disabled column headers.
      // Permission loss must remove actionable controls and record content.
      expect(screen.queryByRole("button", { name: "Add row" })).toBeNull();
      expect(screen.queryByRole("button", { name: "Retry" })).toBeNull();
      expect(screen.queryByTestId(`operational-row-${name}`)).toBeNull();
      expect(screen.queryByTestId(`operational-draft-${name}`)).toBeNull();

      view.rerender(
        <Grid
          {...operationalProps}
          dataState={{ kind: "ready" }}
          interactionMode={{ kind: "read_only", label: "Closed, read-only" }}
        />,
      );
      expect(screen.getByText("Closed, read-only")).toBeTruthy();
      expect(screen.getByTestId(`operational-row-${name}`)).toBeTruthy();

      view.unmount();
      cleanup();
    }
  });

  it("shows the delayed loading message once per active generation and cancels it on terminal state", async () => {
    vi.useFakeTimers();
    const { rerender, unmount } = render(
      <SemanticDataGrid
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
        columns={columns}
        dataRows={[]}
        dataState={{
          generationKey: "generation-1",
          kind: "initial_loading",
          surfaceLabel: "Records",
        }}
      />,
    );
    act(() => vi.advanceTimersByTime(1999));
    expect(screen.queryByText("Still loading this surface")).toBeNull();
    act(() => vi.advanceTimersByTime(1));
    expect(screen.getByText("Still loading this surface")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Retry" })).toBeNull();

    rerender(
      <SemanticDataGrid
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
        columns={columns}
        dataRows={[]}
        dataState={{
          generationKey: "generation-1",
          kind: "initial_loading",
          surfaceLabel: "Records",
        }}
      />,
    );
    expect(screen.getByText("Still loading this surface")).toBeTruthy();

    rerender(
      <SemanticDataGrid
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
        columns={columns}
        dataRows={[]}
        dataState={{
          generationKey: "generation-2",
          kind: "initial_loading",
          surfaceLabel: "Records",
        }}
      />,
    );
    expect(screen.getByText("Loading Records…")).toBeTruthy();
    rerender(
      <SemanticDataGrid
        surface={{ kind: "view_schema", viewSchemaId: "other.view" }}
        columns={columns}
        dataRows={[]}
        dataState={{
          generationKey: "generation-2",
          kind: "initial_loading",
          surfaceLabel: "Records",
        }}
      />,
    );
    expect(screen.getByText("Loading Records…")).toBeTruthy();
    act(() => vi.advanceTimersByTime(1999));
    expect(screen.queryByText("Still loading this surface")).toBeNull();
    act(() => vi.advanceTimersByTime(1));
    expect(screen.getByText("Still loading this surface")).toBeTruthy();
    rerender(
      <SemanticDataGrid
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
        columns={columns}
        dataRows={[]}
        dataState={{ kind: "ready" }}
      />,
    );
    act(() => vi.advanceTimersByTime(2000));
    expect(screen.queryByText("Still loading this surface")).toBeNull();
    unmount();
    render(
      <SemanticDataGridTestSupport
        surface={{ kind: "view_schema", viewSchemaId: "support.view" }}
        columns={columns}
        dataRows={[]}
        dataState={{
          generationKey: "support-generation",
          kind: "initial_loading",
          surfaceLabel: "Support records",
        }}
      />,
    );
    expect(screen.getByText("Loading Support records…")).toBeTruthy();
    act(() => vi.advanceTimersByTime(2000));
    expect(screen.getByText("Still loading this surface")).toBeTruthy();
    vi.useRealTimers();
  });

  it("returns focus to the semantic grid root when an activated state action is replaced without owner focus", async () => {
    let accept = () => {};
    const completion = new Promise<void>((resolve) => {
      accept = resolve;
    });
    render(<OperationalActionReplacementHarness completion={completion} />);
    const clearFilters = screen.getByRole("button", { name: "Clear filters" });
    clearFilters.focus();
    fireEvent.click(clearFilters);
    // An accepted query now changes the action after transport, not at dispatch.
    clearFilters.blur();
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 0));
    });
    expect(document.activeElement).toBe(document.body);
    await act(async () => accept());

    await waitFor(() =>
      expect(document.activeElement).toBe(screen.getByRole("grid")),
    );
    expect(screen.queryByRole("button", { name: "Clear filters" })).toBeNull();
  });

  it("keeps action focus pending across replacement presentation callbacks and cancels on departure", () => {
    const requestFocus = vi.fn<GridHandle["requestFocus"]>(
      () => new Promise(() => {}),
    );
    const renderState = (ready: boolean) => (
      <GridOperationalStatePlane
        surface={testSurface}
        requestFocus={requestFocus}
        interactionMode={{ kind: "editable" }}
        dataState={
          ready
            ? {
                kind: "empty",
                message: "No records",
                action: { label: "Add record", onInvoke: () => {} },
              }
            : {
                kind: "filtered_empty",
                action: { label: "Clear filters", onInvoke: () => {} },
              }
        }
      />
    );
    const view = render(renderState(false));
    const clear = screen.getByRole("button", { name: "Clear filters" });
    clear.focus();
    fireEvent.click(clear);
    clear.blur();
    view.rerender(renderState(true));
    expect(requestFocus).toHaveBeenCalledOnce();
    const signal = requestFocus.mock.calls[0]?.[1]?.signal;
    expect(signal?.aborted).toBe(false);
    view.rerender(renderState(true));
    expect(signal?.aborted).toBe(false);
    expect(requestFocus).toHaveBeenCalledOnce();
    view.unmount();
    expect(signal?.aborted).toBe(true);
  });

  it("compiles semantic row and cell state into private classes, markers, and ARIA", async () => {
    const statefulRow: GridDataRow<HarnessRow> = {
      data: { label: "Alpha", state: "invalid" },
      kind: "data",
      mutationIdentity: { kind: "core_row_version", baseRowVersion: 7 },
      rowIdentity: { kind: "core_record", recordId: "record-stateful" },
      testId: "stateful-row",
    };

    render(
      <SemanticDataGrid
        activeRowIdentity={{ kind: "core_record", recordId: "record-stateful" }}
        coreRecordBulkSelection={{
          getRecordSelectionPresentation: recordSelectionPresentation,
          onSelectedRecordIdsChange: vi.fn(),
          selectedRecordIds: new Set(["record-stateful"]),
        }}
        columns={columns}
        dataState={{ kind: "stale_error", message: "Refresh failed." }}
        getCellState={({ anchor }) =>
          anchor.fieldKey === "label"
            ? { conflicted: true, findMatch: "current" }
            : { invalid: { message: "Choose an allowed state" } }
        }
        dataRows={[statefulRow]}
        rowGutter={{ label: "Row", width: 48 }}
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
      />,
    );

    const row = await screen.findByTestId("stateful-row");
    await waitFor(() => {
      expect(row.getAttribute("aria-current")).toBe("true");
      expect(row.getAttribute("aria-selected")).toBe("true");
    });
    // A row shows only the selection the adapter owns. A stale block is told
    // by the grid's body state and a write by its cell, so neither marks the
    // row or its gutter.
    expect(ownRowClassNames(row)).toEqual([
      "cartulary-grid-row",
      "cartulary-grid-row-is-bulk-selected",
      "cartulary-grid-row-is-inspector-active",
    ]);
    expect(row.getAttribute("aria-busy")).toBeNull();
    expect(row.getAttribute("aria-description")).toBe(
      "data row is open in the inspector. data row is selected for bulk actions",
    );
    const gutter = row.querySelector<HTMLElement>(
      '[data-grid-field-key="__cartulary_row_gutter__"]',
    );
    expect(gutter).toBeTruthy();
    expect(gutter?.querySelector("[data-grid-state-marker]")).toBeNull();

    const labelContent = row.querySelector<HTMLElement>(
      '[data-grid-field-key="label"]',
    );
    const stateContent = row.querySelector<HTMLElement>(
      '[data-grid-field-key="state"]',
    );
    const labelCell = labelContent?.closest<HTMLElement>('[role="gridcell"]');
    const stateCell = stateContent?.closest<HTMLElement>('[role="gridcell"]');
    expect(labelCell?.dataset.gridPrimaryState).toBe("conflicted");
    expect(labelCell?.className).toContain(
      "cartulary-grid-cell-is-find-current",
    );
    expect(labelCell?.getAttribute("aria-description")).toContain(
      "Current Find match",
    );
    expect(
      labelContent?.querySelector('[aria-label="Current Find match"]'),
    ).toBeTruthy();
    expect(labelCell?.getAttribute("aria-readonly")).toBe("true");
    expect(
      labelContent?.querySelector('[aria-label="Conflict on Label"]'),
    ).toBeTruthy();
    expect(stateCell?.dataset.gridPrimaryState).toBe("invalid");
    expect(stateCell?.getAttribute("aria-invalid")).toBe("true");
    expect(stateCell?.getAttribute("aria-description")).toContain(
      "Choose an allowed state",
    );
    expect(
      stateContent?.querySelector(
        '[aria-label="Invalid State: Choose an allowed state"]',
      ),
    ).toBeTruthy();

    const supportHandle = createRef<GridHandle>();
    const onSupportAction = vi.fn();
    const onSupportActiveCellChange = vi.fn();
    const onSupportSelectRow = vi.fn();
    render(
      <SemanticDataGridTestSupport
        ref={supportHandle}
        actionsColumn={{
          label: "Actions",
          renderCell: () => (
            <button
              data-testid="support-row-action"
              type="button"
              onClick={onSupportAction}
            >
              Inspect
            </button>
          ),
        }}
        activeRowIdentity={{ kind: "core_record", recordId: "record-stateful" }}
        coreRecordBulkSelection={{
          getRecordSelectionPresentation: recordSelectionPresentation,
          onSelectedRecordIdsChange: vi.fn(),
          selectedRecordIds: new Set(["record-stateful"]),
        }}
        columns={columns}
        dataState={{ kind: "stale_error", message: "Refresh failed." }}
        getCellState={({ anchor }) =>
          anchor.fieldKey === "label"
            ? { conflicted: true }
            : { invalid: { message: "Choose an allowed state" } }
        }
        onActiveCellChange={onSupportActiveCellChange}
        onSelectRow={onSupportSelectRow}
        dataRows={[{ ...statefulRow, testId: "stateful-row-test-support" }]}
        rowGutter={{ label: "Row", width: 48 }}
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
      />,
    );
    const supportRow = screen.getByTestId("stateful-row-test-support");
    const supportGutter = supportRow.querySelector<HTMLElement>(
      '[data-grid-field-key="__cartulary_row_gutter__"]',
    );
    expect(supportGutter).toBeTruthy();
    expect(supportGutter?.querySelector("[data-grid-state-marker]")).toBeNull();
    const supportLabelCell = supportRow.querySelector<HTMLElement>(
      '[role="gridcell"][data-grid-field-key="label"]',
    );
    const supportStateCell = supportRow.querySelector<HTMLElement>(
      '[role="gridcell"][data-grid-field-key="state"]',
    );
    expect(ownRowClassNames(supportRow)).toEqual([
      "cartulary-grid-row",
      "cartulary-grid-row-is-bulk-selected",
      "cartulary-grid-row-is-inspector-active",
    ]);
    expect(supportRow.getAttribute("aria-busy")).toBeNull();
    expect(supportRow.getAttribute("aria-current")).toBe("true");
    expect(supportRow.getAttribute("aria-selected")).toBe("true");
    expect(supportLabelCell?.dataset.gridPrimaryState).toBe("conflicted");
    expect(supportStateCell?.dataset.gridPrimaryState).toBe("invalid");
    const labelAnchor = gridAnchor("record-stateful", "label");
    const stateAnchor = gridAnchor("record-stateful", "state");
    expect(
      await supportHandle.current?.requestFocus({
        kind: "cell",
        anchor: labelAnchor,
      }),
    ).toBe("focused");
    expect(onSupportActiveCellChange).toHaveBeenCalledTimes(1);
    expect(onSupportActiveCellChange).toHaveBeenLastCalledWith(labelAnchor);
    expect(
      await supportHandle.current?.requestFocus({
        kind: "cell",
        anchor: labelAnchor,
      }),
    ).toBe("focused");
    expect(onSupportActiveCellChange).toHaveBeenCalledTimes(1);
    expect(
      supportHandle.current?.moveFocus(labelAnchor, { key: "ArrowRight" }),
    ).toEqual(stateAnchor);
    await waitFor(() =>
      expect(onSupportActiveCellChange).toHaveBeenCalledTimes(2),
    );
    expect(onSupportActiveCellChange).toHaveBeenLastCalledWith(stateAnchor);
    expect(
      supportHandle.current?.planPasteTargets(labelAnchor, {
        columnCount: 1,
        rowCount: 1,
      }),
    ).toBeNull();
    const wrongSurfaceAnchor = {
      ...labelAnchor,
      surface: { kind: "view_schema", viewSchemaId: "wrong.view" } as const,
    };
    expect(
      await supportHandle.current?.requestFocus({
        kind: "cell",
        anchor: wrongSurfaceAnchor,
      }),
    ).toBe("unavailable");
    expect(
      supportHandle.current?.planPasteTargets(wrongSurfaceAnchor, {
        columnCount: 1,
        rowCount: 1,
      }),
    ).toBeNull();
    fireEvent.click(screen.getByTestId("support-row-action"));
    expect(onSupportAction).toHaveBeenCalledTimes(1);
    expect(onSupportSelectRow).not.toHaveBeenCalled();
  });

  it("presents explicit action authoring independently of scalar editing and current read-only authority", async () => {
    const actionColumns: readonly GridColumn<HarnessRow>[] = [
      {
        contractWritable: true,
        editor: {
          commit: () => ({ kind: "admitted" as const }),
          initialDraftValue: () => "",
          renderEditor: () => null,
        },
        fieldKey: "label",
        label: "Label",
        renderCell: ({ row }) => row.label,
      },
      {
        authoringPresentation: "explicit_action",
        contractWritable: false,
        fieldKey: "action",
        label: "Action",
        renderCell: () => <button type="button">Add</button>,
      },
      {
        fieldKey: "derived",
        label: "Derived",
        renderCell: () => "2",
      },
      {
        fieldKey: "undeclared",
        label: "Undeclared",
        renderCell: () => "value",
      },
    ];
    const dataRows: readonly GridDataRow<HarnessRow>[] = [
      {
        kind: "data",
        rowIdentity: { kind: "core_record", recordId: "action-record" },
        data: { label: "Alpha", state: "open" },
        testId: "action-row",
      },
    ];
    const grid = (
      mode: "editable" | "read_only",
      ownerState: GridCellStateInput = {},
    ) => (
      <SemanticDataGrid
        columns={actionColumns}
        dataRows={dataRows}
        getCellState={({ anchor }) =>
          anchor.fieldKey === "action" ? ownerState : {}
        }
        interactionMode={
          mode === "editable"
            ? { kind: "editable" }
            : { kind: "read_only", label: "Closed, read-only" }
        }
        surface={testSurface}
      />
    );
    const view = render(grid("editable"));
    const cell = (fieldKey: string) =>
      screen
        .getByTestId("action-row")
        .querySelector<HTMLElement>(`[data-grid-field-key="${fieldKey}"]`)
        ?.closest<HTMLElement>('[role="gridcell"]');
    await waitFor(() => expect(cell("action")).toBeTruthy());
    expect(cell("action")?.getAttribute("aria-readonly")).toBe("false");
    expect(cell("action")?.dataset.gridPrimaryState).toBe("saved");
    expect(cell("action")?.getAttribute("aria-description")).toBeNull();
    expect(
      cell("action")?.querySelector('[data-grid-state-marker="read-only"]'),
    ).toBeNull();
    expect(cell("label")?.getAttribute("aria-readonly")).toBe("false");
    expect(cell("derived")?.getAttribute("aria-readonly")).toBe("true");
    expect(cell("undeclared")?.getAttribute("aria-readonly")).toBe("true");

    view.rerender(grid("editable", { active: true, findMatch: "match" }));
    expect(cell("action")?.dataset.gridPrimaryState).toBe("active");
    expect(cell("action")?.getAttribute("aria-readonly")).toBe("false");
    expect(cell("action")?.getAttribute("aria-description")).toBe("Find match");

    const actionCell = cell("action");
    if (!actionCell) throw new Error("Action cell is missing");
    const mutations = new MutationObserver(() => {});
    mutations.observe(actionCell, { attributes: true });
    view.rerender(grid("editable", { active: true, findMatch: "match" }));
    expect(mutations.takeRecords()).toEqual([]);
    mutations.disconnect();

    view.rerender(grid("read_only"));
    expect(cell("action")?.getAttribute("aria-readonly")).toBe("true");
    expect(cell("action")?.getAttribute("aria-description")).toBe(
      "Read-only Action",
    );
    expect(
      cell("action")?.querySelector('[data-grid-state-marker="read-only"]'),
    ).toBeTruthy();

    view.rerender(grid("editable", { readOnlyOrDerived: true }));
    expect(cell("action")?.getAttribute("aria-readonly")).toBe("true");
    view.rerender(grid("editable", { pending: true }));
    expect(cell("action")?.dataset.gridPrimaryState).toBe("pending");
    expect(cell("action")?.getAttribute("aria-readonly")).toBe("false");
    expect(cell("action")?.getAttribute("aria-description")).toBe(
      "Pending Action",
    );
    view.rerender(
      grid("editable", { invalid: { message: "Rejected" }, pending: true }),
    );
    expect(cell("action")?.dataset.gridPrimaryState).toBe("invalid");
    expect(cell("action")?.getAttribute("aria-readonly")).toBe("false");
    view.rerender(
      grid("editable", {
        conflicted: true,
        invalid: { message: "Rejected" },
        pending: true,
        readOnlyOrDerived: true,
      }),
    );
    expect(cell("action")?.dataset.gridPrimaryState).toBe("conflicted");
    expect(cell("action")?.getAttribute("aria-readonly")).toBe("true");
    expect(cell("action")?.getAttribute("aria-description")).toBe(
      "Conflict on Action",
    );

    view.unmount();
    const supportView = render(
      <SemanticDataGridTestSupport
        columns={actionColumns}
        dataRows={dataRows}
        surface={testSurface}
      />,
    );
    expect(
      screen
        .getByTestId("action-row")
        .querySelector('[data-grid-field-key="action"]')
        ?.getAttribute("data-grid-primary-state"),
    ).toBe("saved");
    supportView.unmount();
    render(
      <SemanticDataGrid
        columns={actionColumns}
        dataRows={[
          {
            kind: "data",
            rowIdentity: {
              kind: "extension_resource",
              extensionProfileId: "test_extension",
              resourceKind: "row",
              resourceId: "extension-row",
            },
            data: { label: "Extension", state: "open" },
            testId: "extension-action-row",
          },
        ]}
        readOnlyDescription="Extension rows are read-only."
        surface={{
          kind: "extension_grid",
          extensionProfileId: "test_extension",
          workspaceKey: "incident-1",
          gridSchemaId: "test.rows.v1",
        }}
      />,
    );
    await waitFor(() =>
      expect(screen.getByTestId("extension-action-row")).toBeTruthy(),
    );
    expect(
      screen
        .getByTestId("extension-action-row")
        .querySelector('[data-grid-field-key="action"]')
        ?.closest('[role="gridcell"]')
        ?.getAttribute("aria-readonly"),
    ).toBe("true");
  });

  it("keeps inspector context distinct from opt-in record selection", async () => {
    function SelectionHarness() {
      const [selectedRecordIds, setSelectedRecordIds] = useState<
        ReadonlySet<string>
      >(() => new Set());
      return (
        <SemanticDataGrid
          activeRowIdentity={{ kind: "core_record", recordId: "record-2" }}
          coreRecordBulkSelection={{
            getRecordSelectionPresentation: recordSelectionPresentation,
            isRecordSelectable: (row) =>
              row.rowIdentity.kind === "core_record" &&
              row.rowIdentity.recordId !== "record-2",
            onSelectedRecordIdsChange: setSelectedRecordIds,
            selectedRecordIds,
          }}
          columns={columns}
          dataRows={[
            {
              kind: "data",
              mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
              rowIdentity: { kind: "core_record", recordId: "record-1" },
              data: { label: "Alpha", state: "open" },
              testId: "selection-record-1",
            },
            {
              kind: "data",
              mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
              rowIdentity: { kind: "core_record", recordId: "record-2" },
              data: { label: "Beta", state: "reviewed" },
              testId: "selection-record-2",
            },
          ]}
          surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
        />
      );
    }

    render(<SelectionHarness />);
    const first = within(
      await screen.findByTestId("selection-record-1"),
    ).getByRole("checkbox");
    expect(
      within(screen.getByTestId("selection-record-2")).queryByRole("checkbox"),
    ).toBeNull();
    fireEvent.click(first);
    expect((first as HTMLInputElement).checked).toBe(true);
    const activeRow = document.querySelector(
      '[data-grid-record-id="record-2"]',
    );
    expect(activeRow?.getAttribute("data-inspector-active")).toBe("true");
    expect(activeRow?.getAttribute("aria-selected")).not.toBe("true");
    fireEvent.click(
      screen.getByRole("checkbox", {
        name: "Select all loaded records",
      }),
    );
    expect((first as HTMLInputElement).checked).toBe(false);
  });

  it("keeps the bottom create draft recordless and usable with zero committed rows", async () => {
    const onPasteCell = vi.fn();
    const handle = createRef<GridHandle>();
    render(
      <SemanticDataGrid
        ref={handle}
        coreRecordBulkSelection={{
          getRecordSelectionPresentation: recordSelectionPresentation,
          onSelectedRecordIdsChange: vi.fn(),
          selectedRecordIds: new Set(),
        }}
        columns={[
          {
            contractWritable: true,
            fieldKey: "label",
            label: "Label",
            renderCell: ({ row }) => row.label,
            draftWritable: true,
            renderDraftCell: ({ focusTargetRef }) => (
              <input
                aria-label="Zero-row create draft"
                defaultValue=""
                ref={focusTargetRef}
              />
            ),
          },
          {
            fieldKey: "state",
            label: "State",
            renderCell: ({ row }) => row.state,
            draftWritable: true,
            renderDraftCell: ({ focusTargetRef }) => (
              <input
                aria-label="Disabled create draft"
                disabled
                ref={focusTargetRef}
              />
            ),
          },
        ]}
        draftRow={{
          data: { label: "", state: "open" },
          kind: "draft",
          pending: true,
          testId: "zero-row-create-draft",
        }}
        clipboardPaste={{
          decode: decodeTestClipboard,
          onPaste: onPasteCell,
        }}
        dataRows={[]}
        rowGutter={{ label: "Row", width: 48 }}
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
      />,
    );

    const draftInput = await screen.findByRole("textbox", {
      name: "Zero-row create draft",
    });
    const draftRow = draftInput.closest('[role="row"]');
    expect(draftRow).toBeTruthy();
    expect(draftRow?.getAttribute("data-cartulary-grid-draft-row")).toBe(
      "true",
    );
    expect(draftRow?.getAttribute("data-grid-record-id")).toBeNull();
    // A creation in flight is one pending marker in the row's gutter.
    expect(
      draftRow?.querySelectorAll('[role="img"][aria-label="Pending new row"]'),
    ).toHaveLength(1);
    expect(draftRow?.querySelectorAll('input[type="checkbox"]')).toHaveLength(
      0,
    );
    expect(document.querySelectorAll("[data-grid-record-id]")).toHaveLength(0);
    expect(
      await handle.current?.requestFocus({
        kind: "draft",
        fieldKey: "missing",
      }),
    ).toBe("unavailable");
    expect(
      await handle.current?.requestFocus({ kind: "draft", fieldKey: "state" }),
    ).toBe("unavailable");
    expect(
      await handle.current?.requestFocus({ kind: "draft", fieldKey: "label" }),
    ).toBe("focused");
    expect(document.activeElement).toBe(draftInput);
    fireEvent.change(draftInput, { target: { value: "Draft remains usable" } });
    expect((draftInput as HTMLInputElement).value).toBe("Draft remains usable");
    fireEvent.paste(draftInput, {
      clipboardData: {
        types: ["text/plain"],
        getData: () => "must not become a record paste",
      },
    });
    expect(onPasteCell).not.toHaveBeenCalled();
  });

  it("keeps the create draft's control, focus and text as committed rows arrive", async () => {
    const handle = createRef<GridHandle>();
    const grid = (committed: number) => (
      <SemanticDataGrid
        ref={handle}
        columns={[
          {
            fieldKey: "label",
            label: "Label",
            renderCell: ({ row }) => row.label,
            draftWritable: true,
            renderDraftCell: ({ focusTargetRef }) => (
              <input
                aria-label="Arriving-row create draft"
                defaultValue=""
                ref={focusTargetRef}
              />
            ),
          },
        ]}
        draftRow={{ data: { label: "", state: "open" }, kind: "draft" }}
        dataRows={Array.from({ length: committed }, (_, index) => ({
          data: { label: `Arrived ${index}`, state: "open" },
          kind: "data" as const,
          rowIdentity: {
            kind: "core_record" as const,
            recordId: `arrived-${index}`,
          },
        }))}
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
      />
    );
    const view = render(grid(0));
    const draftInput = await screen.findByRole<HTMLInputElement>("textbox", {
      name: "Arriving-row create draft",
    });
    expect(
      await handle.current?.requestFocus({ kind: "draft", fieldKey: "label" }),
    ).toBe("focused");
    fireEvent.change(draftInput, {
      target: { value: "Typed before rows arrive" },
    });
    draftInput.setSelectionRange(2, 5);

    // The draft row is one row however many committed rows precede it.
    for (const committed of [1, 3]) {
      view.rerender(grid(committed));
      await waitFor(() =>
        expect(document.querySelectorAll("[data-grid-record-id]")).toHaveLength(
          committed,
        ),
      );
      expect(
        screen.getByRole("textbox", { name: "Arriving-row create draft" }),
      ).toBe(draftInput);
      expect(document.activeElement).toBe(draftInput);
      expect(draftInput.value).toBe("Typed before rows arrive");
      expect([draftInput.selectionStart, draftInput.selectionEnd]).toEqual([
        2, 5,
      ]);
    }
  });

  it("keeps test-support draft focus and committed measurement semantic", async () => {
    const handle = createRef<GridHandle>();
    render(
      <SemanticDataGridTestSupport
        ref={handle}
        columns={[
          {
            fieldKey: "label",
            label: "Label",
            renderCell: ({ row }) => row.label,
            draftWritable: true,
            renderDraftCell: ({ focusTargetRef }) => (
              <input aria-label="Support draft" ref={focusTargetRef} />
            ),
          },
        ]}
        dataRows={[
          {
            data: { label: "Alpha", state: "open" },
            kind: "data",
            rowIdentity: { kind: "core_record", recordId: "record-1" },
          },
        ]}
        draftRow={{
          data: { label: "", state: "open" },
          kind: "draft",
        }}
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
      />,
    );

    const input = screen.getByRole("textbox", { name: "Support draft" });
    expect(
      await handle.current?.requestFocus({ kind: "draft", fieldKey: "label" }),
    ).toBe("focused");
    expect(document.activeElement).toBe(input);
    expect(
      handle.current?.getAnchorRect(gridAnchor("record-1", "label")),
    ).toEqual(expect.anything());
    expect(
      handle.current?.getAnchorRect({
        ...gridAnchor("record-1", "label"),
        surface: { kind: "view_schema", viewSchemaId: "wrong.view" },
      }),
    ).toBeNull();
  });

  it("refocuses an already-active readable cell after focus leaves the grid", async () => {
    render(
      <>
        <button type="button">External focus</button>
        <SemanticDataGrid
          surface={testSurface}
          columns={columns}
          dataRows={[
            {
              kind: "data",
              rowIdentity: { kind: "core_record", recordId: "readable" },
              mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
              data: { label: "Readable cell", state: "open" },
            },
          ]}
        />
      </>,
    );
    const target = screen.getByText("Readable cell");
    fireEvent.click(target);
    const cell = target.closest('[role="gridcell"]');
    await waitFor(() => expect(document.activeElement).toBe(cell));
    screen.getByRole("button", { name: "External focus" }).focus();
    fireEvent.click(target);
    await waitFor(() => expect(document.activeElement).toBe(cell));
    expect(screen.queryByRole("textbox")).toBeNull();
  });

  it("gates range gestures on the production editor and keeps a refused draft", async () => {
    const commit = vi
      .fn()
      .mockReturnValueOnce({ kind: "validation_error", message: "Rejected" })
      .mockReturnValue({ kind: "admitted" });
    const onRange = vi.fn();
    const inspect = vi.fn();
    const rows: readonly GridDataRow<HarnessRow>[] = ["a", "b", "c"].map(
      (id) => ({
        kind: "data",
        rowIdentity: { kind: "core_record", recordId: id },
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        data: { label: id, state: "open" },
      }),
    );
    render(
      <SemanticDataGrid
        surface={testSurface}
        dataRows={rows}
        cellRangeSelection={{ kind: "contiguous", scopeKey: "accepted-query" }}
        onCellRangeChange={onRange}
        onSelectRow={inspect}
        columns={[
          {
            fieldKey: "label",
            label: "Label",
            contractWritable: true,
            renderCell: ({ row }) => (
              <span data-testid={`gate-${row.label}`}>{row.label}</span>
            ),
            editor: {
              commit,
              initialDraftValue: (row) => row.label,
              renderEditor: (context) => (
                <input
                  aria-label="Range draft"
                  ref={context.focusTargetRef}
                  value={String(context.draftValue)}
                  onChange={(event) =>
                    context.setDraftValue(event.target.value)
                  }
                />
              ),
            },
          },
        ]}
      />,
    );
    fireEvent.click(screen.getByTestId("gate-a"));
    const input = await screen.findByRole("textbox", { name: "Range draft" });
    fireEvent.change(input, { target: { value: " exact rejected draft " } });
    onRange.mockClear();
    inspect.mockClear();
    // A refused commit spends the gesture: no preview, no range, and the
    // editor keeps its exact draft and its focus.
    fireEvent.click(screen.getByTestId("gate-b"), { shiftKey: true });
    expect(commit).toHaveBeenCalledTimes(1);
    expect(document.activeElement).toBe(input);
    expect((input as HTMLInputElement).value).toBe(" exact rejected draft ");
    expect(
      document.querySelectorAll(".cartulary-grid-cell-is-range-preview"),
    ).toHaveLength(0);
    expect(onRange).not.toHaveBeenCalled();
    expect(screen.getByText("Selection canceled.")).toBeTruthy();
    // An admitted commit lets the gesture complete at once.
    fireEvent.change(input, { target: { value: "accepted draft" } });
    fireEvent.click(screen.getByTestId("gate-b"), { shiftKey: true });
    expect(commit).toHaveBeenCalledTimes(2);
    expect(screen.queryByText("Waiting for the edit to save.")).toBeNull();
    await waitFor(() =>
      expect(onRange.mock.calls.at(-1)?.[0]).toEqual({
        start: gridAnchor("a", "label"),
        end: gridAnchor("b", "label"),
      }),
    );
    fireEvent.click(screen.getByTestId("gate-c"), { shiftKey: true });
    expect(commit).toHaveBeenCalledTimes(2);
    await waitFor(() =>
      expect(onRange.mock.calls.at(-1)?.[0]).toEqual({
        start: gridAnchor("a", "label"),
        end: gridAnchor("c", "label"),
      }),
    );
    expect(inspect).not.toHaveBeenCalled();
    expect(screen.queryByRole("textbox", { name: "Range draft" })).toBeNull();
    expect(screen.getByTestId("gate-c").closest('[role="gridcell"]')).toBe(
      document.activeElement,
    );
    expect(
      document.querySelectorAll(".cartulary-grid-cell-is-range-preview"),
    ).toHaveLength(0);
  });

  it("translates live cell events and the restricted handle through semantic coordinates", async () => {
    const onActiveCellChange = vi.fn();
    const onCopyCell = vi.fn();
    const onPasteCell = vi.fn();
    const handle = createRef<GridHandle>();
    render(
      <SemanticDataGrid
        ref={handle}
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
        columns={[
          {
            contractWritable: true,
            fieldKey: "label",
            label: "Label",
            renderCell: ({ row }) => (
              // biome-ignore lint/a11y/noStaticElementInteractions lint/a11y/useKeyWithClickEvents: this test fixture deliberately models vendor click interception on passive cell content.
              <span
                data-testid="semantic-live-cell"
                onClick={(event) => event.stopPropagation()}
              >
                {row.label}
              </span>
            ),
            editor: {
              commit: () => ({ kind: "admitted" as const }),
              initialDraftValue: (row) => row.label,
              renderEditor: ({ cancel, draftValue, focusTargetRef }) => (
                <input
                  aria-label="Semantic editor"
                  defaultValue={String(draftValue)}
                  ref={focusTargetRef}
                  onKeyDown={(event) => {
                    if (event.key === "Escape") cancel();
                  }}
                />
              ),
            },
          },
        ]}
        onActiveCellChange={onActiveCellChange}
        onCopyCell={onCopyCell}
        clipboardPaste={{
          decode: decodeTestClipboard,
          onPaste: onPasteCell,
        }}
        dataRows={[
          {
            kind: "data",
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 7 },
            rowIdentity: { kind: "core_record", recordId: "record-1" },
            data: { label: "Alpha", state: "open" },
          },
        ]}
      />,
    );
    const cellContent = await screen.findByTestId("semantic-live-cell");
    const cell = cellContent.closest('[role="gridcell"]');
    if (!(cell instanceof HTMLElement))
      throw new Error("Expected live RDG cell");
    // Exercise the production pointer path: users click the rendered static
    // content, not the vendor-owned gridcell wrapper.
    const pointer = (type: string) => {
      const event = new MouseEvent(type, {
        bubbles: true,
        cancelable: true,
        button: 0,
        buttons: type === "pointerup" ? 0 : 1,
      });
      Object.defineProperties(event, {
        pointerId: { value: 1 },
        pointerType: { value: "mouse" },
      });
      fireEvent(cellContent, event);
    };
    Object.defineProperty(document, "elementFromPoint", {
      configurable: true,
      value: () => cellContent,
    });
    pointer("pointerdown");
    pointer("pointerup");
    fireEvent.click(cellContent, { detail: 1 });
    Reflect.deleteProperty(document, "elementFromPoint");
    await waitFor(() => expect(onActiveCellChange).toHaveBeenCalled());
    const editor = await screen.findByRole("textbox", {
      name: "Semantic editor",
    });
    expect(document.activeElement).toBe(editor);
    expect((editor as HTMLInputElement).selectionStart).toBe(5);
    expect((editor as HTMLInputElement).selectionEnd).toBe(5);
    fireEvent.keyDown(editor, { key: "Escape" });
    const liveGrid = screen.getByRole("grid");
    fireEvent.copy(liveGrid);
    fireEvent.paste(liveGrid);
    const anchor = gridAnchor("record-1", "label");
    const target = {
      ...anchor,
      mutationIdentity: {
        kind: "core_row_version" as const,
        baseRowVersion: 7,
      },
    };
    expect(onActiveCellChange).toHaveBeenCalledWith(anchor);
    expect(onCopyCell).toHaveBeenCalledWith(
      expect.objectContaining({ anchor }),
    );
    expect(onPasteCell).toHaveBeenCalledWith(
      expect.objectContaining({
        input: { kind: "scalar", rawText: "", value: "" },
        target,
      }),
    );
    expect(handle.current?.getScrollElement()).toBeTruthy();
    expect(handle.current?.getAnchorRect(anchor)).toEqual(expect.anything());
    expect(
      handle.current?.getAnchorRect({
        ...anchor,
        surface: { kind: "view_schema", viewSchemaId: "wrong.view" },
      }),
    ).toBeNull();
    expect(
      handle.current?.planPasteTargets(anchor, {
        columnCount: 1,
        rowCount: 1,
      }),
    ).toEqual({
      columns: ["label"],
      rowTargets: [
        {
          kind: "record",
          mutationIdentity: {
            kind: "core_row_version",
            baseRowVersion: 7,
          },
          rowIdentity: { kind: "core_record", recordId: "record-1" },
          surface: testSurface,
        },
      ],
    });
    expect(await handle.current?.requestFocus({ kind: "root" })).toBe(
      "focused",
    );
    expect(document.activeElement).toBe(handle.current?.getScrollElement());
    expect(handle.current?.scrollToAnchor(anchor)).toBe(true);
    const externalButton = document.createElement("button");
    document.body.append(externalButton);
    externalButton.focus();
    expect(document.activeElement).toBe(externalButton);
    expect(
      await handle.current?.requestFocus({ kind: "cell", anchor: anchor }),
    ).toBe("focused");
    await waitFor(() => {
      const currentContent = document.querySelector(
        '[role="row"][data-grid-record-id="record-1"] [data-grid-field-key="label"]',
      );
      expect(document.activeElement).toBe(
        currentContent?.closest('[role="gridcell"]'),
      );
    });
    expect(
      await handle.current?.requestFocus({ kind: "cell", anchor: anchor }),
    ).toBe("focused");
    await new Promise<void>((resolve) => {
      window.setTimeout(() => {
        externalButton.focus();
        resolve();
      }, 0);
    });
    await new Promise<void>((resolve) => window.setTimeout(resolve, 0));
    expect(document.activeElement).toBe(externalButton);
    const interruptingButton = document.createElement("button");
    document.body.append(interruptingButton);
    expect(
      await handle.current?.requestFocus({ kind: "cell", anchor: anchor }),
    ).toBe("focused");
    interruptingButton.focus();
    await new Promise<void>((resolve) => window.setTimeout(resolve, 0));
    await new Promise<void>((resolve) => window.setTimeout(resolve, 0));
    expect(document.activeElement).toBe(interruptingButton);
    interruptingButton.remove();
    externalButton.remove();
    expect(
      await handle.current?.requestFocus({
        kind: "cell",
        anchor: {
          ...anchor,
          surface: { kind: "view_schema", viewSchemaId: "wrong.view" },
        },
      }),
    ).toBe("unavailable");
  });

  it("owns semantic navigation, range extension, keyboard entry, cancellation, and grid exit", async () => {
    const onActiveCellChange = vi.fn();
    const commit = vi.fn().mockReturnValue({ kind: "admitted" });
    const keyboardColumns: readonly GridColumn<HarnessRow>[] = [
      {
        contractWritable: true,
        editor: {
          clearDraftValue: "",
          commit,
          initialDraftValue: (row) => row.label,
          renderEditor: (context) => (
            <input
              aria-label="Keyboard editor"
              ref={context.focusTargetRef}
              value={String(context.draftValue)}
              onChange={(event) =>
                context.setDraftValue(event.currentTarget.value)
              }
            />
          ),
        },
        fieldKey: "label",
        label: "Label",
        renderCell: ({ row }) => (
          <span data-testid={`keyboard-${row.label}`}>{row.label}</span>
        ),
      },
      {
        fieldKey: "state",
        label: "State",
        renderCell: ({ row }) => row.state,
      },
    ];
    render(
      <>
        <button type="button">Before grid</button>
        <SemanticDataGrid
          columns={keyboardColumns}
          onActiveCellChange={onActiveCellChange}
          dataRows={[
            {
              data: { label: "Alpha", state: "open" },
              kind: "data",
              mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
              rowIdentity: { kind: "core_record", recordId: "record-1" },
            },
            {
              data: { label: "Beta", state: "open" },
              kind: "data",
              mutationIdentity: { kind: "core_row_version", baseRowVersion: 2 },
              rowIdentity: { kind: "core_record", recordId: "record-2" },
            },
            {
              data: { label: "Gamma", state: "closed" },
              kind: "data",
              mutationIdentity: { kind: "core_row_version", baseRowVersion: 3 },
              rowIdentity: { kind: "core_record", recordId: "record-3" },
            },
          ]}
          surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
        />
        <button type="button">After grid</button>
      </>,
    );

    let alphaCell = (await screen.findByTestId("keyboard-Alpha")).closest(
      '[role="gridcell"]',
    );
    if (!(alphaCell instanceof HTMLElement)) {
      throw new Error("Expected Alpha grid cell");
    }
    fireEvent.click(alphaCell);
    fireEvent.keyDown(
      await screen.findByRole("textbox", { name: "Keyboard editor" }),
      { key: "Escape" },
    );
    alphaCell = screen
      .getByTestId("keyboard-Alpha")
      .closest('[role="gridcell"]');
    if (!(alphaCell instanceof HTMLElement))
      throw new Error("Missing focused source");
    fireEvent.keyDown(alphaCell, { key: "ArrowDown", shiftKey: true });
    expect(
      await screen.findByText("Selected 2 rows by 1 columns."),
    ).toBeTruthy();
    const betaCell = screen
      .getByTestId("keyboard-Beta")
      .closest<HTMLElement>('[role="gridcell"]');
    expect(betaCell?.getAttribute("aria-selected")).toBe("true");

    fireEvent.keyDown(betaCell as HTMLElement, {
      ctrlKey: true,
      key: "End",
    });
    await waitFor(() =>
      expect(onActiveCellChange).toHaveBeenLastCalledWith(
        gridAnchor("record-3", "state"),
      ),
    );

    fireEvent.keyDown(
      screen
        .getByTestId("keyboard-Gamma")
        .closest('[role="gridcell"]') as HTMLElement,
      { ctrlKey: true, key: "Home" },
    );
    await waitFor(() =>
      expect(onActiveCellChange).toHaveBeenLastCalledWith(
        gridAnchor("record-1", "label"),
      ),
    );

    fireEvent.keyDown(alphaCell, { key: "Z" });
    const editor = await screen.findByRole("textbox", {
      name: "Keyboard editor",
    });
    expect((editor as HTMLInputElement).value).toBe("Z");
    fireEvent.keyDown(editor, { key: "Escape" });
    await waitFor(() =>
      expect(
        screen.queryByRole("textbox", { name: "Keyboard editor" }),
      ).toBeNull(),
    );
    expect(commit).not.toHaveBeenCalled();

    fireEvent.keyDown(
      screen
        .getByTestId("keyboard-Alpha")
        .closest('[role="gridcell"]') as HTMLElement,
      { key: "Delete" },
    );
    expect(
      (
        await screen.findByRole("textbox", { name: "Keyboard editor" })
      ).getAttribute("value"),
    ).toBe("");
    fireEvent.keyDown(
      screen.getByRole("textbox", { name: "Keyboard editor" }),
      { key: "Escape" },
    );
    fireEvent.keyDown(
      screen
        .getByTestId("keyboard-Alpha")
        .closest('[role="gridcell"]') as HTMLElement,
      { key: "Enter" },
    );
    const acceptedEditor = await screen.findByRole("textbox", {
      name: "Keyboard editor",
    });
    fireEvent.change(acceptedEditor, { target: { value: "Accepted" } });
    fireEvent.keyDown(acceptedEditor, { key: "Enter" });
    await waitFor(() => expect(commit).toHaveBeenCalledTimes(1));
    await waitFor(() =>
      expect(onActiveCellChange).toHaveBeenLastCalledWith(
        gridAnchor("record-2", "label"),
      ),
    );
    fireEvent.keyDown(
      screen
        .getByTestId("keyboard-Beta")
        .closest('[role="gridcell"]') as HTMLElement,
      { key: "Tab" },
    );
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "After grid" }),
    );
  });

  it("keeps embedded actions independent and routes labeled pointer and keyboard fill through semantic targets", async () => {
    const onAction = vi.fn();
    const onFillCells = vi.fn();
    const fillColumns: readonly GridColumn<HarnessRow>[] = [
      {
        contractWritable: true,
        editor: {
          commit: () => ({ kind: "admitted" as const }),
          initialDraftValue: (row) => row.label,
          renderEditor: (context) => (
            <input
              aria-label="Fill editor"
              ref={context.focusTargetRef}
              value={String(context.draftValue)}
              onChange={(event) =>
                context.setDraftValue(event.currentTarget.value)
              }
            />
          ),
        },
        fieldKey: "label",
        label: "Label",
        renderCell: ({ row }) => (
          <span data-testid={`fill-${row.label}`}>{row.label}</span>
        ),
      },
      {
        fieldKey: "state",
        label: "State",
        renderCell: ({ row }) => (
          <button type="button" onClick={onAction}>
            Inspect {row.state}
          </button>
        ),
      },
    ];
    const fillRows: GridDataRow<HarnessRow>[] = [
      {
        data: { label: "Alpha", state: "open" },
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        rowIdentity: { kind: "core_record", recordId: "record-1" },
      },
      {
        data: { label: "Beta", state: "open" },
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 2 },
        rowIdentity: { kind: "core_record", recordId: "record-2" },
      },
    ];
    const grid = (dataRows: readonly GridDataRow<HarnessRow>[]) => (
      <SemanticDataGrid
        columns={fillColumns}
        onFillCells={onFillCells}
        dataRows={dataRows}
        surface={testSurface}
      />
    );
    const view = render(grid(fillRows));

    fireEvent.click(
      screen.getAllByRole("button", { name: "Inspect open" })[0] as HTMLElement,
    );
    expect(onAction).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole("textbox", { name: "Fill editor" })).toBeNull();

    let alphaCell = screen
      .getByTestId("fill-Alpha")
      .closest<HTMLElement>('[role="gridcell"]');
    if (alphaCell === null) throw new Error("Expected fill source cell");
    fireEvent.click(alphaCell);
    fireEvent.keyDown(
      await screen.findByRole("textbox", { name: "Fill editor" }),
      { key: "Escape" },
    );
    alphaCell = screen
      .getByTestId("fill-Alpha")
      .closest<HTMLElement>('[role="gridcell"]');
    if (alphaCell === null) throw new Error("Missing focused fill source");
    const fillHandle = await waitFor(() => {
      const handle = document.querySelector<HTMLElement>(
        ".rdg-cell-drag-handle",
      );
      expect(handle).toBeTruthy();
      expect(handle?.getAttribute("aria-hidden")).toBe("true");
      expect(handle?.getAttribute("data-cartulary-fill-handle")).toBe("true");
      expect(alphaCell?.getAttribute("aria-description")).toContain(
        "Drag to fill this value",
      );
      return handle as HTMLElement;
    });
    fireEvent.doubleClick(fillHandle);
    expect(onFillCells).not.toHaveBeenCalled();
    const alphaToBetaFill = {
      range: {
        end: gridAnchor("record-2", "label"),
        start: gridAnchor("record-1", "label"),
      },
      source: {
        ...gridAnchor("record-1", "label"),
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
      },
      target: {
        ...gridAnchor("record-2", "label"),
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 2 },
      },
      targets: [
        {
          ...gridAnchor("record-2", "label"),
          mutationIdentity: { kind: "core_row_version", baseRowVersion: 2 },
        },
      ],
    };

    // Pointer fill: drag the labeled handle from Alpha over the Beta row. The
    // header and data rows share the density row height.
    const rowHeight = workbookGridRowHeightPx("default");
    const handleCapture = vi.fn();
    Object.defineProperty(fillHandle, "setPointerCapture", {
      configurable: true,
      value: handleCapture,
    });
    const dragFillHandle = (type: string, clientY: number) => {
      const event = new MouseEvent(type, {
        bubbles: true,
        button: 0,
        buttons: 1,
        cancelable: true,
        clientY,
      });
      Object.defineProperties(event, {
        pointerId: { value: 1 },
        pointerType: { value: "mouse" },
      });
      fireEvent(fillHandle, event);
    };
    dragFillHandle("pointerdown", rowHeight * 1.5);
    expect(handleCapture).toHaveBeenCalledWith(1);
    dragFillHandle("pointermove", rowHeight * 2.5);
    fireEvent(fillHandle, new Event("lostpointercapture", { bubbles: true }));
    await waitFor(() => expect(onFillCells).toHaveBeenCalledTimes(1));
    expect(onFillCells).toHaveBeenLastCalledWith(alphaToBetaFill);
    onFillCells.mockClear();

    fireEvent.keyDown(alphaCell, { key: "ArrowDown", shiftKey: true });
    const betaCell = screen
      .getByTestId("fill-Beta")
      .closest<HTMLElement>('[role="gridcell"]');
    if (betaCell === null) throw new Error("Expected fill target cell");
    fireEvent.keyDown(betaCell, { ctrlKey: true, key: "d" });
    await waitFor(() => expect(onFillCells).toHaveBeenCalledTimes(1));
    expect(onFillCells).toHaveBeenCalledWith(alphaToBetaFill);
    view.rerender(
      grid(fillRows.map((row) => ({ ...row, data: { ...row.data } }))),
    );
    await waitFor(() =>
      expect(betaCell.getAttribute("aria-description")).toContain(
        "Drag to fill this value",
      ),
    );
    expect(alphaCell.getAttribute("aria-description") ?? "").not.toContain(
      "Drag to fill this value",
    );
    view.rerender(grid(fillRows.slice(0, 1)));
    await waitFor(() => expect(betaCell.isConnected).toBe(false));
    expect(betaCell.getAttribute("aria-description") ?? "").not.toContain(
      "Drag to fill this value",
    );
    let remainingCell = screen
      .getByTestId("fill-Alpha")
      .closest<HTMLElement>('[role="gridcell"]');
    if (!remainingCell) throw new Error("Missing remaining fill cell");
    fireEvent.click(remainingCell);
    fireEvent.keyDown(
      await screen.findByRole("textbox", { name: "Fill editor" }),
      { key: "Escape" },
    );
    remainingCell = screen
      .getByTestId("fill-Alpha")
      .closest<HTMLElement>('[role="gridcell"]');
    if (!remainingCell) throw new Error("Missing restored fill cell");
    await waitFor(() =>
      expect(remainingCell.getAttribute("aria-description")).toContain(
        "Drag to fill this value",
      ),
    );
    view.unmount();
    expect(remainingCell.getAttribute("aria-description") ?? "").not.toContain(
      "Drag to fill this value",
    );
  });

  it("does not republish an unchanged semantic anchor when the active record updates", async () => {
    const onActiveCellChange = vi.fn();

    function UpdatingRecordHarness() {
      const [version, setVersion] = useState(1);
      return (
        <>
          <button type="button" onClick={() => setVersion(2)}>
            Apply record update
          </button>
          <SemanticDataGrid
            surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
            columns={columns}
            onActiveCellChange={onActiveCellChange}
            dataRows={[
              {
                kind: "data",
                mutationIdentity: {
                  kind: "core_row_version",
                  baseRowVersion: version,
                },
                rowIdentity: { kind: "core_record", recordId: "record-1" },
                data: { label: `Alpha ${version}`, state: "open" },
              },
            ]}
          />
        </>
      );
    }

    render(<UpdatingRecordHarness />);
    const cell = screen.getByText("Alpha 1").closest('[role="gridcell"]');
    if (!(cell instanceof HTMLElement)) throw new Error("Expected live cell");
    fireEvent.mouseDown(cell);
    fireEvent.click(cell);
    await waitFor(() => expect(onActiveCellChange).toHaveBeenCalledTimes(1));

    fireEvent.click(
      screen.getByRole("button", { name: "Apply record update" }),
    );

    expect(await screen.findByText("Alpha 2")).toBeTruthy();
    expect(onActiveCellChange).toHaveBeenCalledTimes(1);
  });

  it("does not repeat seed retention on rerender and closes at once on an admitted commit", async () => {
    let retained: unknown;
    const handle = createRef<GridHandle>(),
      retainDraft = vi.fn((_row: HarnessRow, value: unknown) => {
        retained = value;
      }),
      discardDraft = vi.fn();
    const commit = vi.fn(() => ({ kind: "admitted" as const }));
    const grid = (readOnly = false) => (
      <>
        <button type="button">Inspector destination</button>
        <SemanticDataGrid
          ref={handle}
          surface={testSurface}
          interactionMode={
            readOnly
              ? { kind: "read_only", label: "Closed" }
              : { kind: "editable" }
          }
          keyboardNavigation="spreadsheet"
          columns={[
            {
              fieldKey: "label",
              label: "Label",
              contractWritable: true,
              renderCell: ({ row }) => row.label,
              editor: {
                initialDraftValue: (row: HarnessRow) => retained ?? row.label,
                discardDraft,
                retainDraft,
                commit,
                renderEditor: (context) => (
                  <input
                    aria-label="Generation draft"
                    ref={context.focusTargetRef}
                    value={String(context.draftValue)}
                    onInput={(event) =>
                      context.setDraftValue(event.currentTarget.value, {
                        advanceRevision: true,
                      })
                    }
                  />
                ),
              },
            },
          ]}
          dataRows={[
            {
              kind: "data",
              rowIdentity: { kind: "core_record", recordId: "record-1" },
              mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
              data: { label: "Saved", state: "open" },
            },
          ]}
        />
      </>
    );
    const rendered = render(grid());
    act(() =>
      handle.current?.activateEdit(gridAnchor("record-1", "label"), {
        value: "Seed",
      }),
    );
    const input = await screen.findByRole("textbox", {
      name: "Generation draft",
    });
    expect(retainDraft).toHaveBeenCalledTimes(1);
    rendered.rerender(grid());
    expect(retainDraft).toHaveBeenCalledTimes(1);
    // The commit answers locally, so Enter closes the editor in the same
    // dispatch: nothing waits on the write's authoritative outcome.
    fireEvent.keyDown(input, { key: "Enter" });
    expect(commit).toHaveBeenCalledTimes(1);
    expect(
      screen.queryByRole("textbox", { name: "Generation draft" }),
    ).toBeNull();
    // Focus that leaves the editor commits it and is not pulled back.
    act(() => handle.current?.activateEdit(gridAnchor("record-1", "label")));
    await screen.findByRole("textbox", { name: "Generation draft" });
    const outside = screen.getByRole("button", {
      name: "Inspector destination",
    });
    act(() => outside.focus());
    expect(commit).toHaveBeenCalledTimes(2);
    expect(document.activeElement).toBe(outside);
    expect(
      screen.queryByRole("textbox", { name: "Generation draft" }),
    ).toBeNull();
    act(() => handle.current?.activateEdit(gridAnchor("record-1", "label")));
    fireEvent.input(
      await screen.findByRole("textbox", { name: "Generation draft" }),
      { target: { value: "  retained on closure  " } },
    );
    rendered.rerender(grid(true));
    expect(
      screen.queryByRole("textbox", { name: "Generation draft" }),
    ).toBeNull();
    expect(discardDraft).not.toHaveBeenCalled();
    expect(commit).toHaveBeenCalledTimes(2);
    rendered.rerender(grid(false));
    expect(
      screen.queryByRole("textbox", { name: "Generation draft" }),
    ).toBeNull();
    act(() => handle.current?.activateEdit(gridAnchor("record-1", "label")));
    expect(
      (
        (await screen.findByRole("textbox", {
          name: "Generation draft",
        })) as HTMLInputElement
      ).value,
    ).toBe("  retained on closure  ");
  });

  it("retains semantic editor drafts on a refused commit and closes on admission", async () => {
    const handle = createRef<GridHandle>();
    const commit = vi
      .fn()
      .mockReturnValueOnce({
        kind: "validation_error",
        message: "Enter a valid value.",
      })
      .mockReturnValueOnce({ kind: "admitted" });
    render(
      <SemanticDataGrid
        ref={handle}
        keyboardNavigation="spreadsheet"
        columns={[
          {
            contractWritable: true,
            editor: {
              commit,
              initialDraftValue: (row: HarnessRow) => row.label,
              renderEditor: (context) => (
                <div>
                  <input
                    aria-label="Retained semantic draft"
                    ref={context.focusTargetRef}
                    value={String(context.draftValue)}
                    onChange={(event) =>
                      context.setDraftValue(event.currentTarget.value)
                    }
                  />
                  <button type="button" onClick={() => void context.commit()}>
                    Commit semantic edit
                  </button>
                </div>
              ),
            },
            fieldKey: "label",
            label: "Label",
            renderCell: ({ row }) => (
              <span
                data-testid={
                  row.label === "Alpha"
                    ? "semantic-edit-cell"
                    : "second-semantic-edit-cell"
                }
              >
                {row.label}
              </span>
            ),
          },
        ]}
        dataRows={[
          {
            data: { label: "Alpha", state: "open" },
            kind: "data",
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 7 },
            rowIdentity: { kind: "core_record", recordId: "record-1" },
          },
          {
            data: { label: "Beta", state: "open" },
            kind: "data",
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
            rowIdentity: { kind: "core_record", recordId: "record-2" },
          },
        ]}
        surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
      />,
    );
    const cell = (await screen.findByTestId("semantic-edit-cell")).closest(
      '[role="gridcell"]',
    );
    if (!(cell instanceof HTMLElement)) {
      throw new Error("Expected live RDG cell");
    }
    fireEvent.mouseDown(cell);
    fireEvent.click(cell);
    const input = await screen.findByRole("textbox", {
      name: "Retained semantic draft",
    });
    fireEvent.change(input, { target: { value: "invalid draft" } });
    fireEvent.click(
      screen.getByRole("button", { name: "Commit semantic edit" }),
    );
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Enter a valid value.",
    );
    expect((input as HTMLInputElement).value).toBe("invalid draft");
    fireEvent.click(
      screen.getByRole("button", { name: "Commit semantic edit" }),
    );
    await waitFor(() =>
      expect(
        screen.queryByRole("textbox", { name: "Retained semantic draft" }),
      ).toBeNull(),
    );
    expect(commit).toHaveBeenLastCalledWith({
      draftValue: "invalid draft",
      row: { label: "Alpha", state: "open" },
      target: {
        fieldKey: "label",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 7 },
        rowIdentity: { kind: "core_record", recordId: "record-1" },
        surface: testSurface,
      },
    });
    // An editor that loses focus commits and closes at once.
    commit.mockReturnValue({ kind: "admitted" });
    const beforeBlur = commit.mock.calls.length;
    act(() => handle.current?.activateEdit(gridAnchor("record-1", "label")));
    const oldEditor = await screen.findByRole("textbox", {
      name: "Retained semantic draft",
    });
    fireEvent.blur(oldEditor);
    expect(commit.mock.calls.length).toBe(beforeBlur + 1);
    expect(oldEditor.isConnected).toBe(false);
    act(() => handle.current?.activateEdit(gridAnchor("record-2", "label")));
    const nextEditor = await screen.findByRole("textbox", {
      name: "Retained semantic draft",
    });
    expect((nextEditor as HTMLInputElement).value).toBe("Beta");
    expect(document.activeElement).toBe(nextEditor);
    // A commit refused on blur keeps the editor, its draft and its focus.
    commit.mockReturnValueOnce({
      kind: "validation_error",
      message: "Still invalid.",
    });
    fireEvent.change(nextEditor, { target: { value: "Repeated text" } });
    fireEvent.blur(nextEditor);
    expect(commit.mock.calls.length).toBe(beforeBlur + 2);
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Still invalid.",
    );
    expect(nextEditor.isConnected).toBe(true);
    expect((nextEditor as HTMLInputElement).value).toBe("Repeated text");
    await waitFor(() => expect(document.activeElement).toBe(nextEditor));
    const recoveryHeading = document.createElement("h2");
    recoveryHeading.tabIndex = -1;
    recoveryHeading.textContent = "Recovery";
    document.body.append(recoveryHeading);
    recoveryHeading.focus();
    act(() => handle.current?.cancelEdit(gridAnchor("record-2", "label")));
    expect(document.activeElement).toBe(recoveryHeading);
    recoveryHeading.remove();
    act(() =>
      handle.current?.activateEdit(gridAnchor("record-2", "label"), {
        value: "Repeated text",
      }),
    );
    const replacement = await screen.findByRole("textbox", {
      name: "Retained semantic draft",
    });
    expect(replacement).not.toBe(nextEditor);
    expect((replacement as HTMLInputElement).value).toBe("Repeated text");
    act(() =>
      handle.current?.moveFocus(gridAnchor("record-2", "label"), {
        key: "Tab",
      }),
    );
    await waitFor(() =>
      expect(
        screen.queryByRole("textbox", { name: "Retained semantic draft" }),
      ).toBeNull(),
    );
  });

  it("keeps a refused inter-cell transition on its semantic draft and opens the destination on admission", async () => {
    const commit = vi
      .fn()
      .mockReturnValueOnce({
        kind: "validation_error",
        message: "Keep the original draft.",
      })
      .mockReturnValueOnce({ kind: "admitted" });
    const transitionColumns: readonly GridColumn<HarnessRow>[] = [
      {
        contractWritable: true,
        editor: {
          commit,
          initialDraftValue: (row) => row.label,
          renderEditor: (context) => (
            <input
              aria-label={`${context.row.label} transition editor`}
              ref={context.focusTargetRef}
              value={String(context.draftValue)}
              onChange={(event) =>
                context.setDraftValue(event.currentTarget.value)
              }
            />
          ),
        },
        fieldKey: "label",
        label: "Label",
        renderCell: ({ row }) => (
          <span data-testid={`transition-${row.label}`}>{row.label}</span>
        ),
      },
    ];
    render(
      <SemanticDataGrid
        columns={transitionColumns}
        dataRows={[
          {
            data: { label: "Alpha", state: "open" },
            kind: "data",
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 4 },
            rowIdentity: { kind: "core_record", recordId: "record-1" },
          },
          {
            data: { label: "Beta", state: "open" },
            kind: "data",
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 9 },
            rowIdentity: { kind: "core_record", recordId: "record-2" },
          },
        ]}
        surface={testSurface}
      />,
    );

    const alphaCell = screen
      .getByTestId("transition-Alpha")
      .closest<HTMLElement>('[role="gridcell"]');
    const betaCell = screen
      .getByTestId("transition-Beta")
      .closest<HTMLElement>('[role="gridcell"]');
    if (alphaCell === null || betaCell === null) {
      throw new Error("Expected transition cells");
    }
    fireEvent.mouseDown(alphaCell);
    fireEvent.click(alphaCell);
    const alphaEditor = await screen.findByRole("textbox", {
      name: "Alpha transition editor",
    });
    fireEvent.change(alphaEditor, { target: { value: "unsaved exact draft" } });

    fireEvent.mouseDown(betaCell);
    fireEvent.click(betaCell);
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Keep the original draft.",
    );
    expect(alphaEditor).toHaveProperty("value", "unsaved exact draft");
    expect(document.activeElement).toBe(alphaEditor);
    expect(commit).toHaveBeenCalledTimes(1);
    expect(
      screen.queryByRole("textbox", { name: "Beta transition editor" }),
    ).toBeNull();

    fireEvent.mouseDown(betaCell);
    fireEvent.click(betaCell);
    const betaEditor = await screen.findByRole("textbox", {
      name: "Beta transition editor",
    });
    expect(document.activeElement).toBe(betaEditor);
    expect(betaEditor).toHaveProperty("value", "Beta");
    expect(commit).toHaveBeenCalledTimes(2);
    expect(commit).toHaveBeenLastCalledWith({
      draftValue: "unsaved exact draft",
      row: { label: "Alpha", state: "open" },
      target: {
        fieldKey: "label",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 4 },
        rowIdentity: { kind: "core_record", recordId: "record-1" },
        surface: testSurface,
      },
    });
  });

  it("renders stable semantic row attributes, sort translation, and presentation-only group rows", async () => {
    const onSortChange = vi.fn();
    const groupedHandle = createRef<GridHandle>();
    const rows: readonly GridDataRow<HarnessRow>[] = [
      {
        gutterLabel: "1",
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        rowIdentity: { kind: "core_record", recordId: "record-1" },
        data: {
          label: "Alpha",
          state: "open",
        },
        testId: "row-record-1",
      },
      {
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        rowIdentity: { kind: "core_record", recordId: "record-2" },
        data: {
          label: "Beta",
          state: "reviewed",
        },
        testId: "row-record-2",
      },
    ];

    const { unmount } = render(
      <GridViewport testId="grid-shell">
        <SemanticDataGrid
          ref={groupedHandle}
          surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
          actionsColumn={{
            label: "Actions",
            renderCell: ({ rowIdentity }) => (
              <span>
                {rowIdentity.kind === "core_record"
                  ? rowIdentity.recordId
                  : "extension"}
              </span>
            ),
          }}
          columns={columns}
          grouping={{
            fieldKey: "state",
            formatLabel: (value) => (value === null ? null : String(value)),
            getTestId: (fieldKey, _value, label) =>
              label === null ? undefined : `group-${fieldKey}-${label}`,
            getValue: (row) => row.state,
          }}
          onSortChange={onSortChange}
          dataRows={rows}
          sort={[{ fieldKey: "label", direction: "asc" }]}
        />
      </GridViewport>,
    );

    const gridShell = await screen.findByTestId("grid-shell");
    const grid = gridShell.querySelector('[role="treegrid"]') as HTMLElement;
    expect(grid).toBeTruthy();
    expect(grid.classList.contains(gridScrollportClassName())).toBe(true);
    expect(
      gridShell.querySelector('[data-grid-record-id="record-1"]'),
    ).toBeTruthy();
    expect(
      gridShell.querySelector('[data-grid-record-id="record-2"]'),
    ).toBeTruthy();
    expect(screen.getByTestId("group-state-open")).toBeTruthy();
    expect(screen.getByTestId("group-state-reviewed")).toBeTruthy();
    expect(gridShell.querySelectorAll(gridGroupRowSelector())).toHaveLength(2);
    expect(
      gridShell.querySelectorAll("[data-grid-record-id][aria-expanded]"),
    ).toHaveLength(0);
    const openGroupToggle = screen.getByTestId("group-state-open");
    expect(screen.getByRole("button", { name: "open" })).toBe(openGroupToggle);
    const openGroupRow = openGroupToggle.closest('[role="row"]');
    expect(openGroupRow).toBeTruthy();
    if (openGroupRow === null) {
      throw new Error("Expected open group toggle to have row ancestor");
    }
    expect(openGroupRow.getAttribute("data-grid-record-id")).toBeNull();
    expect(openGroupRow.matches(gridGroupRowSelector(true))).toBe(true);
    expect(openGroupRow.getAttribute("data-grid-row-kind")).toBeNull();
    expect(openGroupRow.getAttribute("data-grid-primary-state")).toBeNull();
    expect(openGroupRow.classList.contains("cartulary-grid-group-row")).toBe(
      false,
    );
    expect(
      openGroupRow.querySelectorAll("input, textarea, select"),
    ).toHaveLength(0);
    expect(openGroupRow.querySelectorAll("button")).toHaveLength(1);
    expect(openGroupToggle.getAttribute("aria-expanded")).toBe("true");
    const sink = grid.querySelector<HTMLElement>(
      ":scope > div:not([role])[tabindex]",
    );
    expect(sink?.getAttribute("aria-hidden")).toBe("true");
    expect(sink?.getAttribute("tabindex")).toBe("-1");
    expect(openGroupToggle.getAttribute("tabindex")).toBe("-1");
    expect(
      screen.getByTestId("group-state-reviewed").getAttribute("tabindex"),
    ).toBe("-1");
    fireEvent.mouseDown(openGroupToggle);
    await waitFor(() => expect(document.activeElement).toBe(openGroupToggle));
    expect(openGroupToggle.getAttribute("tabindex")).toBe("0");
    expect(sink?.getAttribute("aria-hidden")).toBe("true");
    expect(sink?.getAttribute("tabindex")).toBe("-1");
    fireEvent.click(openGroupToggle);
    expect(openGroupToggle.getAttribute("aria-expanded")).toBe("false");
    expect(openGroupRow.matches(gridGroupRowSelector(false))).toBe(true);
    const external = document.createElement("button");
    document.body.append(external);
    external.focus();
    expect(document.activeElement).toBe(external);
    fireEvent.mouseDown(openGroupToggle);
    expect(document.activeElement).toBe(openGroupToggle);
    external.remove();
    expect(screen.queryByTestId("row-record-1")).toBeNull();
    expect(
      await groupedHandle.current?.requestFocus({
        kind: "cell",
        anchor: gridAnchor("record-1", "label"),
      }),
    ).toBe("unavailable");
    expect(
      groupedHandle.current?.moveFocus(gridAnchor("record-2", "label"), {
        key: "ArrowUp",
      }),
    ).toBeNull();
    fireEvent.click(openGroupToggle);
    expect(openGroupToggle.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByTestId("row-record-1")).toBeTruthy();
    expect(
      await groupedHandle.current?.requestFocus({
        kind: "cell",
        anchor: gridAnchor("record-2", "label"),
      }),
    ).toBe("focused");

    const labelHeader = screen.getByTestId("label-header");
    expect(labelHeader.getAttribute("data-grid-field-key")).toBe("label");
    fireEvent.click(labelHeader);
    expect(onSortChange).toHaveBeenCalledWith([
      { fieldKey: "label", direction: "desc" },
    ]);

    const stateHeader = screen.getByTestId("state-header");
    expect(stateHeader.getAttribute("title")).toBe(
      "State sorting disabled in this harness",
    );
    fireEvent.click(stateHeader);
    expect(onSortChange).toHaveBeenCalledTimes(1);
    unmount();
    expect(sink?.isConnected).toBe(false);
  });

  it("preserves typed bucket order, scoped expansion, and draft exclusion", async () => {
    type GroupRow = {
      readonly group: boolean | number | string | null;
      readonly label: string;
    };
    const typedColumns: readonly GridColumn<GroupRow>[] = [
      {
        fieldKey: "label",
        label: "Label",
        renderCell: ({ row }) => row.label,
        renderDraftCell: ({ row }) => (
          <input aria-label="Typed draft" defaultValue={row.label} />
        ),
      },
    ];
    const rows: readonly GridDataRow<GroupRow>[] = [
      {
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        rowIdentity: { kind: "core_record", recordId: "string" },
        data: { group: "1", label: "String" },
      },
      {
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        rowIdentity: { kind: "core_record", recordId: "number" },
        data: { group: 1, label: "Number" },
      },
      {
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        rowIdentity: { kind: "core_record", recordId: "boolean" },
        data: { group: true, label: "Boolean" },
      },
      {
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        rowIdentity: { kind: "core_record", recordId: "null" },
        data: { group: null, label: "Null" },
      },
    ];
    const grid = (fieldKey: string | null, recordRows = rows) => (
      <SemanticDataGrid
        surface={{ kind: "view_schema", viewSchemaId: "typed.view" }}
        columns={typedColumns}
        draftRow={{
          kind: "draft",
          data: { group: "draft-only", label: "Draft" },
        }}
        grouping={
          fieldKey === null
            ? null
            : {
                fieldKey,
                formatLabel: (value) => (value === null ? null : String(value)),
                getTestId: (key, value) =>
                  `typed-${key}-${value === null ? "null" : typeof value}-${String(value)}`,
                getValue: (row) => row.group,
              }
        }
        dataRows={recordRows}
      />
    );
    const { rerender } = render(grid("primary"));
    expect(
      screen
        .getAllByTestId(/^typed-primary-/)
        .map((group) => group.getAttribute("data-cartulary-grid-group-id")),
    ).toEqual(["s:1", "d:1", "b:true", "n:null"]);
    expect(screen.getByLabelText("Typed draft")).toBeTruthy();
    expect(
      document.querySelector('[data-cartulary-grid-group-id="s:draft-only"]'),
    ).toBeNull();

    const stringGroup = screen.getByTestId("typed-primary-string-1");
    fireEvent.mouseDown(stringGroup);
    await waitFor(() => expect(document.activeElement).toBe(stringGroup));
    fireEvent.click(stringGroup);
    rerender(grid("secondary"));
    expect(
      screen
        .getByTestId("typed-secondary-string-1")
        .getAttribute("aria-expanded"),
    ).toBe("true");
    rerender(grid("primary"));
    expect(
      screen
        .getByTestId("typed-primary-string-1")
        .getAttribute("aria-expanded"),
    ).toBe("false");
    rerender(grid("primary", rows.slice(1)));
    await waitFor(() =>
      expect(screen.queryByTestId("typed-primary-string-1")).toBeNull(),
    );
    expect(document.activeElement?.getAttribute("role")).toBe("treegrid");
    rerender(grid("primary"));
    await waitFor(() =>
      expect(
        screen
          .getByTestId("typed-primary-string-1")
          .getAttribute("aria-expanded"),
      ).toBe("true"),
    );
    const restoredGroup = screen.getByTestId("typed-primary-string-1");
    fireEvent.mouseDown(restoredGroup);
    await waitFor(() => expect(document.activeElement).toBe(restoredGroup));
    rerender(
      grid("primary", [
        {
          ...rows[0],
          data: { group: "replacement", label: "Replacement" },
        } as GridDataRow<GroupRow>,
        ...rows.slice(1),
      ]),
    );
    await waitFor(() =>
      expect(
        screen.getByTestId("typed-primary-string-replacement"),
      ).toBeTruthy(),
    );
    expect(document.activeElement?.getAttribute("role")).toBe("treegrid");
    const external = document.createElement("button");
    document.body.append(external);
    external.focus();
    rerender(grid(null));
    expect(document.activeElement).toBe(external);
    expect(document.querySelector('[role="treegrid"]')).toBeNull();
    rerender(grid("primary"));
    const regroupedGrid =
      document.querySelector<HTMLElement>('[role="treegrid"]');
    expect(regroupedGrid).toBeTruthy();
    const regroupedSink = regroupedGrid?.querySelector<HTMLElement>(
      ":scope > div:not([role])[tabindex]",
    );
    expect(regroupedSink?.getAttribute("aria-hidden")).toBe("true");
    expect(regroupedSink?.getAttribute("tabindex")).toBe("-1");
    expect(document.activeElement).toBe(external);
    external.remove();
  });

  it("fills available inline space", async () => {
    const rows: readonly GridDataRow<HarnessRow>[] = [
      {
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        rowIdentity: { kind: "core_record", recordId: "record-1" },
        data: {
          label: "Alpha",
          state: "open",
        },
      },
    ];

    render(
      <GridViewport testId="fill-grid-shell">
        <SemanticDataGrid
          surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
          actionsColumn={{
            label: "Actions",
            renderCell: ({ rowIdentity }) => (
              <span>
                {rowIdentity.kind === "core_record"
                  ? rowIdentity.recordId
                  : "extension"}
              </span>
            ),
          }}
          columns={columns}
          dataRows={rows}
        />
      </GridViewport>,
    );

    // Every grid fills its viewport and scrolls inside it, so no column
    // lies beyond the viewport's clip.
    const gridShell = await screen.findByTestId("fill-grid-shell");
    const grid = gridShell.querySelector('[role="grid"]') as HTMLElement;
    expect(["0", "0px"]).toContain(grid.style.minWidth);
    expect(grid.style.width).toBe("100%");
  });

  it("returns concealed rows to their former place without moving focus", async () => {
    const rowHeight = workbookGridRowHeightPx("default");
    const rowFor = (recordId: string): GridDataRow<HarnessRow> => ({
      kind: "data",
      mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
      rowIdentity: { kind: "core_record", recordId },
      data: { label: recordId, state: "open" },
    });
    const rows = Array.from({ length: 80 }, (_, index) =>
      rowFor(`record-${index}`),
    );
    // A grouped grid places one group header above its records.
    for (const grouping of [
      null,
      {
        fieldKey: "state",
        getValue: (row: HarnessRow) => row.state,
        formatLabel: (value: unknown) => String(value),
      },
    ]) {
      function Concealment({
        dataRows,
        rowsConcealed,
      }: {
        readonly dataRows: readonly GridDataRow<HarnessRow>[];
        readonly rowsConcealed: boolean;
      }) {
        return (
          <>
            <button type="button">Outside</button>
            <GridViewport testId="concealed-grid-shell">
              <SemanticDataGrid
                surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
                columns={columns}
                dataRows={dataRows}
                grouping={grouping}
                rowsConcealed={rowsConcealed}
              />
            </GridViewport>
          </>
        );
      }

      const view = render(
        <Concealment dataRows={rows} rowsConcealed={false} />,
      );
      const gridShell = await screen.findByTestId("concealed-grid-shell");
      const scrollport = gridShell.querySelector(
        '[role="grid"], [role="treegrid"]',
      ) as HTMLElement;
      const outside = screen.getByRole("button", { name: "Outside" });
      outside.focus();
      const place = 30 * rowHeight + 7;
      scrollport.scrollTop = place;

      // Concealment withdraws the rows. A browser then clamps the emptied
      // scrollport to the top; jsdom has no layout, so the test resets it.
      view.rerender(<Concealment dataRows={[]} rowsConcealed />);
      scrollport.scrollTop = 0;
      // The rows return with two records added above the place. The record
      // that sat at the top returns there, and focus stays outside.
      view.rerender(
        <Concealment
          dataRows={[rowFor("added-1"), rowFor("added-2"), ...rows]}
          rowsConcealed
        />,
      );
      expect(scrollport.scrollTop).toBe(place + 2 * rowHeight);
      expect(document.activeElement).toBe(outside);

      // Rows withdrawn without concealment return at the top.
      view.rerender(<Concealment dataRows={[]} rowsConcealed={false} />);
      scrollport.scrollTop = 0;
      view.rerender(<Concealment dataRows={rows} rowsConcealed={false} />);
      expect(scrollport.scrollTop).toBe(0);
      view.unmount();
    }
  });

  it("renders the production DataGrid with bounded fixed-height row output", async () => {
    const rowCount = 500;
    const handle = createRef<GridHandle>();
    const rows: readonly GridDataRow<HarnessRow>[] = Array.from(
      { length: rowCount },
      (_, index) => ({
        kind: "data" as const,
        mutationIdentity: {
          kind: "core_row_version" as const,
          baseRowVersion: 1,
        },
        rowIdentity: {
          kind: "core_record" as const,
          recordId: `virtual-record-${index}`,
        },
        data: {
          label: `Record ${index}`,
          state: index % 2 === 0 ? "open" : "reviewed",
        },
      }),
    );
    const wideColumns: readonly GridColumn<HarnessRow>[] = Array.from(
      { length: 24 },
      (_, index) => ({
        fieldKey: `wide-${index}`,
        label: `Wide ${index}`,
        renderCell: ({ row }) => `${row.label} ${index}`,
        width: 180,
      }),
    );

    const { rerender } = render(
      <GridViewport testId="virtualized-grid-shell">
        <SemanticDataGrid
          key="ungrouped-virtualized-grid"
          ref={handle}
          surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
          columns={wideColumns}
          dataRows={rows}
        />
      </GridViewport>,
    );

    const shell = screen.getByTestId("virtualized-grid-shell");
    const grid = shell.querySelector('[role="grid"]');
    const mountedRecordRows = shell.querySelectorAll(
      '[role="row"][data-grid-record-id]',
    );
    expect(grid?.getAttribute("aria-rowcount")).toBe(String(rowCount + 1));
    expect(mountedRecordRows.length).toBeGreaterThan(0);
    expect(mountedRecordRows.length).toBeLessThan(rowCount);
    const mountedHeaders = shell.querySelectorAll('[role="columnheader"]');
    expect(mountedHeaders.length).toBeGreaterThan(0);
    expect(mountedHeaders.length).toBeLessThan(wideColumns.length);

    const lastAnchor = gridAnchor("virtual-record-499", "wide-23");
    expect(handle.current?.isAnchorRendered(lastAnchor)).toBe(false);
    expect(handle.current?.scrollToAnchor(lastAnchor)).toBe(true);
    expect(handle.current?.isAnchorRendered(lastAnchor)).toBe(false);

    rerender(
      <GridViewport testId="virtualized-grid-shell">
        <SemanticDataGrid
          key="grouped-virtualized-grid"
          ref={handle}
          surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
          columns={wideColumns}
          grouping={{
            fieldKey: "state",
            formatLabel: (value) => (value === null ? null : String(value)),
            getTestId: (fieldKey, _value, label) =>
              label === null ? undefined : `virtual-group-${fieldKey}-${label}`,
            getValue: (row) => row.state,
          }}
          dataRows={rows}
        />
      </GridViewport>,
    );

    expect(shell.querySelector('[role="treegrid"]')).toBeTruthy();
    expect(screen.getByTestId("virtual-group-state-open")).toBeTruthy();
    expect(
      shell.querySelectorAll('[role="row"][data-grid-record-id]').length,
    ).toBeLessThan(rowCount);
    expect(handle.current?.scrollToAnchor(lastAnchor)).toBe(true);

    render(
      <GridViewport testId="dom-unit-grid-shell">
        <SemanticDataGridDomUnit
          surface={{ kind: "view_schema", viewSchemaId: "test.dom-unit" }}
          columns={wideColumns}
          dataRows={rows.slice(0, 50)}
        />
      </GridViewport>,
    );
    const domUnitShell = screen.getByTestId("dom-unit-grid-shell");
    expect(
      domUnitShell.querySelectorAll('[role="row"][data-grid-record-id]'),
    ).toHaveLength(50);
    expect(
      shell.querySelectorAll('[role="row"][data-grid-record-id]').length,
    ).toBeLessThan(rowCount);
  });

  it("keeps standalone block sizing by default and supports shell-owned fill block sizing", async () => {
    const rows: readonly GridDataRow<HarnessRow>[] = [
      {
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        rowIdentity: { kind: "core_record", recordId: "record-1" },
        data: {
          label: "Alpha",
          state: "open",
        },
      },
    ];

    const { rerender } = render(
      <GridViewport testId="block-sizing-grid-shell">
        <SemanticDataGrid
          surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
          columns={columns}
          dataRows={rows}
        />
      </GridViewport>,
    );

    const gridShell = await screen.findByTestId("block-sizing-grid-shell");
    const grid = gridShell.querySelector('[role="grid"]') as HTMLElement;
    expect(gridShell.style.blockSize).toBe("min(70vh, 46rem)");
    expect(gridShell.style.minBlockSize).toBe("18rem");
    expect(grid.style.blockSize).toBe("100%");
    expect(grid.style.overflow).toBe("auto");

    rerender(
      <GridViewport blockSizing="fill" testId="block-sizing-grid-shell">
        <SemanticDataGrid
          surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
          columns={columns}
          dataRows={rows}
        />
      </GridViewport>,
    );

    expect(gridShell.style.blockSize).toBe("100%");
    expect(gridShell.style.boxSizing).toBe("border-box");
    expect(["0", "0px"]).toContain(gridShell.style.minBlockSize);
    expect(grid.style.blockSize).toBe("100%");
    expect(grid.style.overflow).toBe("auto");
  });

  it("renders data and actions columns without freezing implementation geometry", async () => {
    const rows: readonly GridDataRow<HarnessRow>[] = [
      {
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        rowIdentity: { kind: "core_record", recordId: "record-1" },
        data: {
          label: "Alpha",
          state: "open",
        },
      },
    ];
    const sizedColumns: readonly GridColumn<HarnessRow>[] = [
      {
        fieldKey: "label",
        label: "Label",
        renderCell: ({ row }) => row.label,
        width: 320,
      },
      {
        fieldKey: "state",
        label: "State",
        renderCell: ({ row }) => row.state,
      },
    ];

    render(
      <GridViewport testId="sized-grid-shell">
        <SemanticDataGrid
          surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
          actionsColumn={{
            label: "Actions",
            minWidth: 64,
            renderCell: ({ rowIdentity }) => (
              <span>
                {rowIdentity.kind === "core_record"
                  ? rowIdentity.recordId
                  : "extension"}
              </span>
            ),
            width: 96,
          }}
          columns={sizedColumns}
          dataRows={rows}
        />
      </GridViewport>,
    );

    const grid = (await screen.findByTestId("sized-grid-shell")).querySelector(
      '[role="grid"]',
    );
    expect(grid).toBeTruthy();
    expect(screen.getAllByText("record-1").length).toBeGreaterThan(0);
    expect(grid?.getAttribute("data-grid-freeze-state")).toBe("none");
    for (const prefix of [
      ["state"],
      ["label", "label"],
      ["label", "unknown"],
    ]) {
      expect(() =>
        render(
          <SemanticDataGrid
            surface={testSurface}
            columns={sizedColumns}
            dataRows={rows}
            frozenDataColumnPrefix={prefix}
          />,
        ),
      ).toThrow("contiguous leading semantic prefix");
    }
  });

  it("selects density token variables explicitly for every supported mode", async () => {
    const rows: readonly GridDataRow<HarnessRow>[] = [
      {
        kind: "data",
        mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        rowIdentity: { kind: "core_record", recordId: "record-1" },
        data: {
          label: "Alpha",
          state: "open",
        },
      },
    ];

    function DensityGrid({ density }: { density?: GridDensity }) {
      return (
        <GridViewport testId="density-grid-shell">
          <SemanticDataGrid
            actionsColumn={{
              label: "Actions",
              renderCell: () => <button type="button">Inspect</button>,
            }}
            coreRecordBulkSelection={{
              getRecordSelectionPresentation: recordSelectionPresentation,
              onSelectedRecordIdsChange: vi.fn(),
              selectedRecordIds: new Set(),
            }}
            surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
            columns={columns}
            density={density}
            dataRows={rows}
            rowGutter={{ label: "Row", width: 48 }}
          />
        </GridViewport>
      );
    }

    const { rerender } = render(<DensityGrid />);

    const grid = (
      await screen.findByTestId("density-grid-shell")
    ).querySelector('[role="grid"]') as HTMLElement;
    expect(grid.style.getPropertyValue("--cartulary-grid-density")).toBe(
      "default",
    );
    expect(grid.style.getPropertyValue("--cartulary-grid-row-height")).toBe(
      "var(--ct-density-default-rowHeight)",
    );
    expect(grid.style.getPropertyValue("--cartulary-grid-cell-padding")).toBe(
      "var(--ct-density-default-cellPadding)",
    );
    expect(
      grid.style.getPropertyValue("--cartulary-grid-cell-padding-block"),
    ).toBe("3px");
    expect(
      grid.style.getPropertyValue("--cartulary-grid-cell-padding-inline"),
    ).toBe("7px");
    expect(grid.style.getPropertyValue("--cartulary-grid-row-boundary")).toBe(
      "1px",
    );
    expect(grid.style.getPropertyValue("--cartulary-grid-font-size")).toBe(
      "var(--ct-density-default-fontSize)",
    );
    expect(grid.style.getPropertyValue("--cartulary-grid-line-height")).toBe(
      "var(--ct-density-default-lineHeight)",
    );
    expect(
      grid.querySelector('[role="columnheader"]')?.getAttribute("style"),
    ).toContain("padding-block-start");
    expect(
      grid.querySelectorAll(".cartulary-grid-header-content"),
    ).toHaveLength(5);
    expect(
      grid.querySelector(".cartulary-grid-selection-content"),
    ).toBeTruthy();
    expect(grid.querySelector(".cartulary-grid-gutter-content")).toBeTruthy();
    expect(grid.querySelector(".cartulary-grid-actions-content")).toBeTruthy();

    rerender(<DensityGrid density="compact" />);

    expect(grid.style.getPropertyValue("--cartulary-grid-density")).toBe(
      "compact",
    );
    expect(grid.style.getPropertyValue("--cartulary-grid-row-height")).toBe(
      "var(--ct-density-compact-rowHeight)",
    );
    expect(grid.style.getPropertyValue("--cartulary-grid-cell-padding")).toBe(
      "var(--ct-density-compact-cellPadding)",
    );
    expect(
      grid.style.getPropertyValue("--cartulary-grid-cell-padding-block"),
    ).toBe("2px");
    expect(
      grid.style.getPropertyValue("--cartulary-grid-cell-padding-inline"),
    ).toBe("5px");
    expect(grid.style.getPropertyValue("--cartulary-grid-row-boundary")).toBe(
      "1px",
    );
    expect(grid.style.getPropertyValue("--cartulary-grid-font-size")).toBe(
      "var(--ct-density-compact-fontSize)",
    );
    expect(grid.style.getPropertyValue("--cartulary-grid-line-height")).toBe(
      "var(--ct-density-compact-lineHeight)",
    );

    rerender(<DensityGrid density="comfortable" />);

    expect(grid.style.getPropertyValue("--cartulary-grid-density")).toBe(
      "comfortable",
    );
    expect(grid.style.getPropertyValue("--cartulary-grid-row-height")).toBe(
      "var(--ct-density-comfortable-rowHeight)",
    );
    expect(grid.style.getPropertyValue("--cartulary-grid-cell-padding")).toBe(
      "var(--ct-density-comfortable-cellPadding)",
    );
    expect(
      grid.style.getPropertyValue("--cartulary-grid-cell-padding-block"),
    ).toBe("5px");
    expect(
      grid.style.getPropertyValue("--cartulary-grid-cell-padding-inline"),
    ).toBe("9px");
    expect(grid.style.getPropertyValue("--cartulary-grid-row-boundary")).toBe(
      "1px",
    );
    expect(grid.style.getPropertyValue("--cartulary-grid-font-size")).toBe(
      "var(--ct-density-comfortable-fontSize)",
    );
    expect(grid.style.getPropertyValue("--cartulary-grid-line-height")).toBe(
      "var(--ct-density-comfortable-lineHeight)",
    );
  });

  it("keeps editable cells mounted across repeated parent renders with an actions column", async () => {
    function EditableGridHarness() {
      const [label, setLabel] = useState("Alpha");
      const [renderMarker, setRenderMarker] = useState(0);
      const editableColumns = useMemo<readonly GridColumn<HarnessRow>[]>(
        () => [
          {
            fieldKey: "label",
            label: "Label",
            renderCell: ({ row }) => (
              <input
                data-testid="editable-label"
                type="text"
                value={row.label}
                onChange={(event: ChangeEvent<HTMLInputElement>) => {
                  setLabel(event.target.value);
                }}
              />
            ),
          },
          {
            fieldKey: "state",
            label: "State",
            renderCell: ({ row }) => row.state,
          },
        ],
        [],
      );
      const editableRows = useMemo<readonly GridDataRow<HarnessRow>[]>(
        () => [
          {
            kind: "data",
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
            rowIdentity: { kind: "core_record", recordId: "record-1" },
            data: {
              label,
              state: "open",
            },
            testId: "row-record-1",
          },
        ],
        [label],
      );
      const actionsColumn = useMemo(
        () => ({
          label: "Actions",
          renderCell: (row: GridDataRow<HarnessRow>) => (
            <span data-testid="row-action">
              {row.rowIdentity.kind === "core_record"
                ? row.rowIdentity.recordId
                : "extension"}
            </span>
          ),
        }),
        [],
      );

      return (
        <GridViewport testId="editable-grid-shell">
          <button
            data-testid="force-rerender"
            type="button"
            onClick={() => {
              setRenderMarker((current) => current + 1);
            }}
          >
            Render {renderMarker}
          </button>
          <SemanticDataGrid
            surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
            actionsColumn={actionsColumn}
            columns={editableColumns}
            dataRows={editableRows}
          />
        </GridViewport>
      );
    }

    render(<EditableGridHarness />);

    const input = await screen.findByTestId("editable-label");
    fireEvent.change(input, { target: { value: "Beta" } });
    fireEvent.click(screen.getByTestId("force-rerender"));
    expect(screen.getByTestId("force-rerender").textContent).toBe("Render 1");
    // A remount would replace the input node, so identity is the subject.
    expect(screen.getByTestId("editable-label")).toBe(input);
    fireEvent.change(screen.getByTestId("editable-label"), {
      target: { value: "Gamma" },
    });

    expect(screen.getByTestId("editable-label")).toBe(input);
    expect(
      (screen.getByTestId("editable-label") as HTMLInputElement).value,
    ).toBe("Gamma");
    expect(screen.getByTestId("row-action").textContent).toBe("record-1");
    expect(screen.getByTestId("editable-grid-shell")).toBeTruthy();
  });

  it("keeps RDG row identity stable across reorder, sort, rerender, and editable cells", async () => {
    const handle = createRef<GridHandle>();
    const commit = vi.fn(() => ({ kind: "admitted" as const }));
    type EditableHarnessRow = HarnessRow & {
      readonly recordId: string;
    };

    function ReorderedGridHarness() {
      const [fieldsReversed, setFieldsReversed] = useState(false);
      const [rows, setRows] = useState<readonly EditableHarnessRow[]>([
        { recordId: "record-1", label: "Alpha", state: "open" },
        { recordId: "record-2", label: "Zulu", state: "reviewed" },
      ]);
      const [renderMarker, setRenderMarker] = useState(0);
      const [sort, setSort] = useState<readonly GridSortEntry[]>([
        { fieldKey: "label", direction: "asc" },
      ]);
      const editableColumns = useMemo<
        readonly GridColumn<EditableHarnessRow>[]
      >(
        () => [
          {
            fieldKey: "label",
            headerTestId: "reorder-label-header",
            label: "Label",
            contractWritable: true,
            editor: {
              initialDraftValue: (row) => row.label,
              commit,
              renderEditor: (context) => (
                <input
                  aria-label="Reordered semantic editor"
                  ref={context.focusTargetRef}
                  value={String(context.draftValue)}
                  onChange={(event) =>
                    context.setDraftValue(event.currentTarget.value)
                  }
                />
              ),
            },
            renderCell: ({ row }) => (
              <input
                data-testid={`editable-label-${row.recordId}`}
                type="text"
                value={row.label}
                onChange={(event: ChangeEvent<HTMLInputElement>) => {
                  const nextLabel = event.target.value;
                  setRows((current) =>
                    current.map((candidate) =>
                      candidate.recordId === row.recordId
                        ? { ...candidate, label: nextLabel }
                        : candidate,
                    ),
                  );
                }}
              />
            ),
            sortableFieldKey: "label",
          },
          {
            fieldKey: "state",
            label: "State",
            renderCell: ({ row }) => row.state,
          },
        ],
        [],
      );
      const gridRows = useMemo<readonly GridDataRow<EditableHarnessRow>[]>(
        () =>
          rows.map((row) => ({
            kind: "data",
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
            rowIdentity: { kind: "core_record", recordId: row.recordId },
            data: row,
            testId: `rdg-row-${row.recordId}`,
          })),
        [rows],
      );
      const orderedColumns = useMemo(
        () =>
          fieldsReversed ? [...editableColumns].reverse() : editableColumns,
        [editableColumns, fieldsReversed],
      );

      return (
        <GridViewport testId="reordered-grid-shell">
          <button
            type="button"
            onClick={() => setFieldsReversed((value) => !value)}
          >
            Reverse fields
          </button>
          <button
            data-testid="reverse-rows"
            type="button"
            onClick={() => {
              setRows((current) => [...current].reverse());
            }}
          >
            Reverse
          </button>
          <button
            data-testid="rerender-reordered-grid"
            data-grid-editor-external-action="true"
            type="button"
            onClick={() => {
              setRenderMarker((current) => current + 1);
            }}
          >
            Render {renderMarker}
          </button>
          <button
            type="button"
            onClick={() =>
              setRows((current) =>
                current.filter((row) => row.recordId === "record-1"),
              )
            }
          >
            Shrink query page
          </button>
          <SemanticDataGrid
            ref={handle}
            surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
            columns={orderedColumns}
            onSortChange={(nextSort) => {
              setSort(nextSort);
              setRows((current) =>
                [...current].sort((left, right) =>
                  right.label.localeCompare(left.label),
                ),
              );
            }}
            dataRows={gridRows}
            sort={sort}
          />
        </GridViewport>
      );
    }

    render(<ReorderedGridHarness />);

    fireEvent.click(await screen.findByTestId("reverse-rows"));
    fireEvent.click(screen.getByTestId("reorder-label-header"));
    fireEvent.click(screen.getByTestId("rerender-reordered-grid"));
    fireEvent.change(screen.getByTestId("editable-label-record-1"), {
      target: { value: "Alpha edited" },
    });

    const shell = screen.getByTestId("reordered-grid-shell");
    const savedRows = Array.from(
      shell.querySelectorAll('[role="row"][data-grid-record-id]'),
    );
    expect(
      savedRows.map((row) => row.getAttribute("data-grid-record-id")),
    ).toEqual(["record-2", "record-1"]);
    expect(
      (screen.getByTestId("editable-label-record-1") as HTMLInputElement).value,
    ).toBe("Alpha edited");
    act(() => handle.current?.activateEdit(gridAnchor("record-1", "label")));
    const editor = await screen.findByRole("textbox", {
      name: "Reordered semantic editor",
    });
    fireEvent.change(editor, {
      target: { value: "Uncommitted through reorder" },
    });
    (editor as HTMLInputElement).setSelectionRange(4, 4);
    fireEvent.select(editor);
    fireEvent.click(screen.getByTestId("reverse-rows"));
    const restored = await waitFor(() => {
      const current = screen.getByRole("textbox", {
        name: "Reordered semantic editor",
      });
      expect(
        current
          .closest("[data-grid-record-id]")
          ?.getAttribute("data-grid-record-id"),
      ).toBe("record-1");
      return current;
    });
    expect(document.activeElement).toBe(restored);
    expect((restored as HTMLInputElement).value).toBe(
      "Uncommitted through reorder",
    );
    expect((restored as HTMLInputElement).selectionStart).toBe(4);
    expect(
      restored
        .closest("[data-grid-record-id]")
        ?.getAttribute("data-grid-record-id"),
    ).toBe("record-1");
    for (const external of [
      screen.getByTestId("rerender-reordered-grid"),
      screen.getByTestId("reverse-rows"),
    ]) {
      external.focus();
      for (const command of [
        screen.getByTestId("reverse-rows"),
        screen.getByRole("button", { name: "Reverse fields" }),
      ]) {
        fireEvent.click(command);
        await waitFor(() => {
          const current = screen.getByRole("textbox", {
            name: "Reordered semantic editor",
          });
          expect(
            current
              .closest("[data-grid-record-id]")
              ?.getAttribute("data-grid-record-id"),
          ).toBe("record-1");
          expect(
            current
              .closest("[data-grid-field-key]")
              ?.getAttribute("data-grid-field-key"),
          ).toBe("label");
          expect((current as HTMLInputElement).value).toBe(
            "Uncommitted through reorder",
          );
          expect((current as HTMLInputElement).selectionStart).toBe(4);
          expect(document.activeElement).toBe(external);
        });
      }
    }
    expect(commit).not.toHaveBeenCalled();
    screen.getByRole("textbox", { name: "Reordered semantic editor" }).focus();
    fireEvent.click(screen.getByTestId("reverse-rows"));
    await waitFor(() =>
      expect(
        document.activeElement
          ?.closest("[data-grid-record-id]")
          ?.getAttribute("data-grid-record-id"),
      ).toBe("record-1"),
    );
    fireEvent.click(screen.getByRole("button", { name: "Shrink query page" }));
    const afterShrink = await screen.findByRole("textbox", {
      name: "Reordered semantic editor",
    });
    expect(document.activeElement).toBe(afterShrink);
    expect((afterShrink as HTMLInputElement).value).toBe(
      "Uncommitted through reorder",
    );
    expect((afterShrink as HTMLInputElement).selectionStart).toBe(4);
    fireEvent.keyDown(afterShrink, { key: "Escape" });
    expect(
      document.activeElement
        ?.closest("[data-grid-record-id]")
        ?.getAttribute("data-grid-record-id"),
    ).toBe("record-1");
  });

  it("reopens an editor on its record when rows above it leave beside a draft row", async () => {
    const handle = createRef<GridHandle>();
    const commit = vi.fn(() => ({ kind: "admitted" as const }));
    type EditableHarnessRow = HarnessRow & {
      readonly recordId: string;
    };
    const editableColumns: readonly GridColumn<EditableHarnessRow>[] = [
      {
        fieldKey: "label",
        label: "Label",
        contractWritable: true,
        editor: {
          initialDraftValue: (row) => row.label,
          commit,
          renderEditor: (context) => (
            <input
              aria-label="Last row semantic editor"
              ref={context.focusTargetRef}
              value={String(context.draftValue)}
              onChange={(event) =>
                context.setDraftValue(event.currentTarget.value)
              }
            />
          ),
        },
        renderCell: ({ row }) => row.label,
      },
      {
        fieldKey: "state",
        label: "State",
        renderCell: ({ row }) => row.state,
      },
    ];

    function ShrinkingGridHarness() {
      const [rows, setRows] = useState<readonly EditableHarnessRow[]>([
        { recordId: "record-1", label: "Alpha", state: "open" },
        { recordId: "record-2", label: "Beta", state: "open" },
        { recordId: "record-3", label: "Gamma", state: "open" },
      ]);
      const gridRows = useMemo<readonly GridDataRow<EditableHarnessRow>[]>(
        () =>
          rows.map((row) => ({
            kind: "data",
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
            rowIdentity: { kind: "core_record", recordId: row.recordId },
            data: row,
          })),
        [rows],
      );
      return (
        <GridViewport testId="shrinking-grid-shell">
          <button
            type="button"
            onClick={() => setRows((current) => current.slice(1))}
          >
            Remove first row
          </button>
          <SemanticDataGrid
            ref={handle}
            surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
            columns={editableColumns}
            dataRows={gridRows}
            draftRow={{
              kind: "draft",
              data: { recordId: "", label: "", state: "" },
            }}
          />
        </GridViewport>
      );
    }

    render(<ShrinkingGridHarness />);
    await screen.findByText("Gamma");
    act(() => handle.current?.activateEdit(gridAnchor("record-3", "label")));
    const editor = await screen.findByRole("textbox", {
      name: "Last row semantic editor",
    });
    fireEvent.change(editor, { target: { value: "Kept through removal" } });
    (editor as HTMLInputElement).setSelectionRange(4, 4);
    fireEvent.select(editor);
    // The edited record is the last one. Once the first row leaves, its old
    // vendor index is the draft row's, which the vendor counts as in bounds.
    fireEvent.click(screen.getByRole("button", { name: "Remove first row" }));
    const restored = await waitFor(() => {
      const current = screen.getByRole("textbox", {
        name: "Last row semantic editor",
      });
      expect(
        current
          .closest("[data-grid-record-id]")
          ?.getAttribute("data-grid-record-id"),
      ).toBe("record-3");
      return current;
    });
    expect(document.activeElement).toBe(restored);
    expect((restored as HTMLInputElement).value).toBe("Kept through removal");
    expect((restored as HTMLInputElement).selectionStart).toBe(4);
    expect(commit).not.toHaveBeenCalled();
  });

  it("keeps grouped editable draft cells stable across repeated local edits", async () => {
    type EditableHarnessRow = HarnessRow & {
      readonly recordId: string;
    };

    function DraftInputCell({ row }: { readonly row: EditableHarnessRow }) {
      const [draftValue, setDraftValue] = useState(row.label);
      return (
        <input
          data-testid={`grouped-editable-label-${row.recordId}`}
          type="text"
          value={draftValue}
          onChange={(event: ChangeEvent<HTMLInputElement>) => {
            setDraftValue(event.target.value);
          }}
        />
      );
    }

    function GroupedEditableGridHarness() {
      const [renderMarker, setRenderMarker] = useState(0);
      const rows = useMemo<readonly EditableHarnessRow[]>(
        () => [
          { recordId: "record-1", label: "Alpha", state: "open" },
          { recordId: "record-2", label: "Beta", state: "reviewed" },
          { recordId: "record-3", label: "Gamma", state: "open" },
        ],
        [],
      );
      const editableColumns = useMemo<
        readonly GridColumn<EditableHarnessRow>[]
      >(
        () => [
          {
            fieldKey: "label",
            label: "Label",
            renderCell: ({ row }) => <DraftInputCell row={row} />,
          },
          {
            fieldKey: "state",
            label: "State",
            renderCell: ({ row }) => row.state,
          },
        ],
        [],
      );
      const gridRows = useMemo<readonly GridDataRow<EditableHarnessRow>[]>(
        () =>
          rows.map((row) => ({
            kind: "data",
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
            rowIdentity: { kind: "core_record", recordId: row.recordId },
            data: row,
            testId: `grouped-editable-row-${row.recordId}`,
          })),
        [rows],
      );

      return (
        <GridViewport testId="grouped-editable-grid-shell">
          <button
            data-testid="rerender-grouped-editable-grid"
            type="button"
            onClick={() => {
              setRenderMarker((current) => current + 1);
            }}
          >
            Render {renderMarker}
          </button>
          <SemanticDataGrid
            surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
            columns={editableColumns}
            grouping={{
              fieldKey: "state",
              formatLabel: (value) => (value === null ? null : String(value)),
              getTestId: (fieldKey, _value, label) =>
                label === null
                  ? undefined
                  : `grouped-editable-group-${fieldKey}-${label}`,
              getValue: (row) => row.state,
            }}
            dataRows={gridRows}
          />
        </GridViewport>
      );
    }

    render(<GroupedEditableGridHarness />);

    const input = await screen.findByTestId("grouped-editable-label-record-3");
    for (const value of ["Gamma draft 1", "Gamma draft 2", "Gamma final"]) {
      fireEvent.change(input, { target: { value } });
      expect((input as HTMLInputElement).value).toBe(value);
    }
    fireEvent.click(screen.getByTestId("rerender-grouped-editable-grid"));

    expect(
      (
        screen.getByTestId(
          "grouped-editable-label-record-3",
        ) as HTMLInputElement
      ).value,
    ).toBe("Gamma final");
    const shell = screen.getByTestId("grouped-editable-grid-shell");
    expect(
      shell.querySelectorAll(
        '[data-testid="grouped-editable-group-state-open"]',
      ),
    ).toHaveLength(1);
    expect(screen.getByTestId("grouped-editable-row-record-3")).toBeTruthy();
  });

  it("survives jsdom layout measurement when row pending state rerenders the RDG grid", async () => {
    function PendingGridHarness() {
      const [pending, setPending] = useState(false);
      const draftRow = useMemo(
        () => ({
          kind: "draft" as const,
          data: {
            label: pending ? "Pending" : "Ready",
            state: pending ? "pending" : "draft",
          },
        }),
        [pending],
      );
      const actionsColumn = useMemo(
        () => ({
          label: "Actions",
          renderCell: (row: GridDataRow<HarnessRow>) =>
            row.rowIdentity.kind === "core_record"
              ? row.rowIdentity.recordId
              : "extension",
          renderDraftCell: (row: { readonly data: HarnessRow }) => (
            <button
              data-testid="pending-row-action"
              disabled={row.data.state === "pending"}
              type="button"
              onMouseDown={(event) => {
                event.preventDefault();
                setPending(true);
              }}
            >
              {row.data.state}
            </button>
          ),
        }),
        [],
      );

      return (
        <GridViewport testId="pending-grid-shell">
          <SemanticDataGrid
            surface={{ kind: "view_schema", viewSchemaId: "test.view" }}
            actionsColumn={actionsColumn}
            columns={columns}
            draftRow={draftRow}
            dataRows={[]}
          />
        </GridViewport>
      );
    }

    render(<PendingGridHarness />);

    expect(() => {
      fireEvent.mouseDown(screen.getByTestId("pending-row-action"));
    }).not.toThrow();

    expect(
      (await screen.findByRole("button", {
        name: "pending",
      })) as HTMLButtonElement,
    ).toHaveProperty("disabled", true);
    expect(screen.getByTestId("pending-grid-shell")).toBeTruthy();
  });
});

function OperationalActionReplacementHarness({
  completion,
}: {
  completion?: Promise<void>;
}) {
  const [ready, setReady] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  return (
    <SemanticDataGrid
      columns={columns}
      dataRows={[]}
      dataState={
        ready
          ? {
              kind: "empty",
              message: "No records yet.",
              // Real empty surfaces keep a newly presented create action.
              action: { label: "Add record", onInvoke: () => {} },
            }
          : refreshing
            ? { kind: "refreshing", surfaceLabel: "Support records" }
            : {
                action: {
                  label: "Clear filters",
                  onInvoke: () => {
                    setRefreshing(true);
                    if (completion !== undefined)
                      void completion.then(() => setReady(true));
                    else setReady(true);
                  },
                },
                kind: "filtered_empty",
              }
      }
      surface={testSurface}
    />
  );
}

it("defers nested editor navigation and dismissal without submitting the parent cell", async () => {
  function Editor({
    context,
  }: {
    context: GridEditorRenderContext<HarnessRow>;
  }) {
    const [open, setOpen] = useState(false);
    return (
      <div>
        <input
          aria-label="Reference ID"
          ref={context.focusTargetRef}
          value={String(context.draftValue)}
          onChange={(event) => context.setDraftValue(event.target.value)}
        />
        <button
          type="button"
          data-grid-editor-interaction="true"
          onClick={() => setOpen(true)}
        >
          Choose reference
        </button>
        {open ? (
          <div
            role="dialog"
            data-grid-editor-interaction="true"
            onKeyDown={(event) => {
              if (event.key === "Escape") {
                event.preventDefault();
                event.stopPropagation();
                setOpen(false);
              }
            }}
          >
            <input aria-label="Picker query" />
            <button
              type="button"
              onClick={() => {
                setOpen(false);
                void context.commit("exact-selected-id");
              }}
            >
              Accept choice
            </button>
          </div>
        ) : null}
      </div>
    );
  }
  for (const Grid of [SemanticDataGrid, SemanticDataGridDomUnit]) {
    const commit = vi.fn((_intent: unknown) => ({
      kind: "admitted" as const,
    }));
    render(
      <Grid
        keyboardNavigation="spreadsheet"
        surface={testSurface}
        columns={[
          {
            contractWritable: true,
            fieldKey: "label",
            label: "Label",
            renderCell: ({ row }) => (
              <span data-testid="reference-cell">{row.label}</span>
            ),
            editor: {
              commit,
              initialDraftValue: () => "saved-id",
              renderEditor: (context) => <Editor context={context} />,
            },
          },
        ]}
        dataRows={[
          {
            kind: "data",
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
            rowIdentity: { kind: "core_record", recordId: "record-1" },
            data: { label: "Row", state: "open" },
          },
        ]}
      />,
    );
    const cell = await screen.findByTestId("reference-cell");
    fireEvent.mouseDown(cell);
    fireEvent.mouseUp(cell);
    fireEvent.click(cell);
    const input = await screen.findByRole("textbox", { name: "Reference ID" });
    fireEvent.change(input, { target: { value: "unfinished-id" } });
    const trigger = screen.getByRole("button", { name: "Choose reference" });
    fireEvent.keyDown(trigger, { key: "Enter" });
    expect(commit).not.toHaveBeenCalled();
    fireEvent.click(trigger);
    const query = screen.getByRole("textbox", { name: "Picker query" });
    for (const key of ["ArrowDown", "Enter", "Tab"])
      fireEvent.keyDown(query, { key });
    expect(commit).not.toHaveBeenCalled();
    fireEvent.keyDown(query, { key: "Escape" });
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(
      (
        screen.getByRole("textbox", {
          name: "Reference ID",
        }) as HTMLInputElement
      ).value,
    ).toBe("unfinished-id");
    fireEvent.click(trigger);
    fireEvent.click(screen.getByRole("button", { name: "Accept choice" }));
    await waitFor(() => expect(commit).toHaveBeenCalledTimes(1));
    expect(commit.mock.calls[0]?.[0]).toMatchObject({
      draftValue: "exact-selected-id",
    });
    cleanup();
  }
});

it("cycles a retained rectangle through production editing refusal departure and Escape", async () => {
  const handle = createRef<GridHandle>();
  const commit = vi
    .fn()
    .mockReturnValueOnce({ kind: "validation_error", message: "Rejected" })
    .mockReturnValue({ kind: "admitted" });
  const rangeChange = vi.fn();
  const shellEscape = vi.fn();
  render(
    // biome-ignore lint/a11y/noStaticElementInteractions: observes the parent Escape ladder.
    <section onKeyDown={shellEscape}>
      <SemanticDataGrid
        ref={handle}
        surface={testSurface}
        keyboardNavigation="spreadsheet"
        cellRangeSelection={{
          kind: "contiguous",
          scopeKey: "accepted",
          keyboardEntry: "cycle",
        }}
        onCellRangeChange={rangeChange}
        columns={["label", "state"].map((fieldKey) => ({
          fieldKey,
          label: fieldKey,
          contractWritable: true,
          renderCell: ({ row }: { row: HarnessRow }) => (
            <span data-testid={`${row.label}-${fieldKey}`}>
              {row[fieldKey as keyof HarnessRow]}
            </span>
          ),
          editor: {
            commit,
            initialDraftValue: (row: HarnessRow) =>
              row[fieldKey as keyof HarnessRow],
            renderEditor: (context: GridEditorRenderContext<HarnessRow>) => (
              <input
                aria-label="Range entry"
                ref={context.focusTargetRef}
                value={String(context.draftValue)}
                onChange={(event) => context.setDraftValue(event.target.value)}
              />
            ),
          },
        }))}
        dataRows={["A", "B"].map((label) => ({
          kind: "data" as const,
          data: { label, state: "open" },
          rowIdentity: { kind: "core_record" as const, recordId: label },
          mutationIdentity: {
            kind: "core_row_version" as const,
            baseRowVersion: 1,
          },
        }))}
      />
    </section>,
  );
  const cell = (row: string, field: string) => {
    const value = screen
      .getByTestId(`${row}-${field}`)
      .closest<HTMLElement>('[role="gridcell"]');
    if (!value) throw new Error("Missing range cell");
    return value;
  };
  await act(async () => {
    await handle.current?.requestFocus({
      kind: "cell",
      anchor: gridAnchor("A", "label"),
    });
  });
  fireEvent.keyDown(cell("A", "label"), { key: "ArrowRight", shiftKey: true });
  fireEvent.keyDown(cell("A", "state"), { key: "ArrowDown", shiftKey: true });
  const range = {
    start: gridAnchor("A", "label"),
    end: gridAnchor("B", "state"),
  };
  expect(rangeChange).toHaveBeenLastCalledWith(range);
  expect(document.activeElement).toBe(cell("B", "state"));
  fireEvent.keyDown(document.activeElement as Element, { key: "Tab" });
  expect(document.activeElement).toBe(cell("A", "label"));
  expect(rangeChange).toHaveBeenLastCalledWith(range);
  fireEvent.keyDown(document.activeElement as Element, { key: "F2" });
  const input = (await screen.findByRole("textbox", {
    name: "Range entry",
  })) as HTMLInputElement;
  expect(input.value).toBe("A");
  expect(input.selectionStart).toBe(1);
  expect(
    input.closest('[role="gridcell"]')?.getAttribute("aria-selected"),
  ).toBe("true");
  fireEvent.change(input, { target: { value: " raw rejected " } });
  // A refused commit keeps the editor, its exact draft and the rectangle.
  fireEvent.keyDown(input, { key: "Tab" });
  expect(commit).toHaveBeenCalledTimes(1);
  expect(document.activeElement).toBe(input);
  expect(input.value).toBe(" raw rejected ");
  expect(rangeChange).toHaveBeenLastCalledWith(range);
  // An admitted commit departs at once, inside the retained rectangle.
  fireEvent.keyDown(input, { key: "Tab" });
  expect(commit).toHaveBeenCalledTimes(2);
  await waitFor(() => expect(document.activeElement).toBe(cell("A", "state")));
  expect(screen.queryByRole("textbox", { name: "Range entry" })).toBeNull();
  expect(rangeChange).toHaveBeenLastCalledWith(range);
  expect(commit.mock.calls[1]).toEqual([
    expect.objectContaining({
      draftValue: " raw rejected ",
      target: expect.objectContaining(gridAnchor("A", "label")),
    }),
  ]);
  shellEscape.mockClear();
  fireEvent.keyDown(document.activeElement as Element, { key: "Escape" });
  expect(shellEscape).not.toHaveBeenCalled();
  expect(rangeChange).toHaveBeenLastCalledWith({
    start: gridAnchor("A", "state"),
    end: gridAnchor("A", "state"),
  });
  expect(
    screen
      .getByText("Selection collapsed to the active cell.")
      .getAttribute("role"),
  ).toBe("status");
});

it("keeps multiline select and composition keys local in the production editor", async () => {
  for (const kind of ["text", "select"] as const) {
    const commit = vi.fn(() => ({ kind: "admitted" as const }));
    const handle = createRef<GridHandle>();
    render(
      <SemanticDataGrid
        ref={handle}
        surface={testSurface}
        keyboardNavigation="spreadsheet"
        cellRangeSelection={{
          kind: "contiguous",
          scopeKey: "accepted",
          keyboardEntry: "cycle",
        }}
        columns={[
          {
            fieldKey: "label",
            label: "Label",
            contractWritable: true,
            renderCell: ({ row }: { row: HarnessRow }) => row.label,
            editor: {
              commit,
              initialDraftValue: (row) => row.label,
              renderEditor: (context) =>
                kind === "text" ? (
                  <textarea
                    aria-label="Local control"
                    ref={context.focusTargetRef}
                    value={String(context.draftValue)}
                    onChange={(event) =>
                      context.setDraftValue(event.target.value)
                    }
                  />
                ) : (
                  <select
                    aria-label="Local control"
                    ref={context.focusTargetRef}
                    value={String(context.draftValue)}
                    onChange={(event) =>
                      context.setDraftValue(event.target.value)
                    }
                  >
                    <option>A</option>
                    <option>B</option>
                  </select>
                ),
            },
          },
        ]}
        dataRows={[
          {
            kind: "data",
            data: { label: "A", state: "open" },
            rowIdentity: { kind: "core_record", recordId: "A" },
            mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
          },
        ]}
      />,
    );
    await act(async () => {
      await handle.current?.requestFocus({
        kind: "cell",
        anchor: gridAnchor("A", "label"),
      });
    });
    fireEvent.keyDown(document.activeElement as Element, { key: "F2" });
    const control = await screen.findByLabelText<
      HTMLTextAreaElement | HTMLSelectElement
    >("Local control");
    if (control instanceof HTMLTextAreaElement) {
      // Alt+Enter alone enters a line break, at the caret and over a
      // selection; the editor stays open and nothing is committed.
      control.setSelectionRange(1, 1);
      for (const modifier of ["ctrlKey", "metaKey", "shiftKey"] as const)
        fireEvent.keyDown(control, {
          key: "Enter",
          altKey: true,
          [modifier]: true,
        });
      expect(control.value).toBe("A");
      expect(fireEvent.keyDown(control, { key: "Enter", altKey: true })).toBe(
        false,
      );
      expect(control.value).toBe("A\n");
      expect(control.selectionStart).toBe(2);
      control.setSelectionRange(0, 2);
      fireEvent.keyDown(control, { key: "Enter", altKey: true });
      expect(control.value).toBe("\n");
    } else {
      expect(fireEvent.keyDown(control, { key: "Enter" })).toBe(true);
    }
    for (const altKey of [false, true])
      for (const key of ["Enter", "Tab", "Escape"])
        fireEvent.keyDown(control, { key, altKey, isComposing: true });
    expect(document.activeElement).toBe(control);
    expect(commit).not.toHaveBeenCalled();
    // Shift+Enter leaves a multiline editor as it leaves any other.
    fireEvent.keyDown(
      control,
      kind === "text" ? { key: "Enter", shiftKey: true } : { key: "Tab" },
    );
    await waitFor(() => expect(commit).toHaveBeenCalledTimes(1));
    expect(commit).toHaveBeenLastCalledWith(
      expect.objectContaining({ draftValue: kind === "text" ? "\n" : "A" }),
    );
    cleanup();
  }
});

it("keeps modified departure chords out of the production editor acceptance gate", async () => {
  const commit = vi.fn(() => ({ kind: "admitted" as const }));
  const handle = createRef<GridHandle>();
  render(
    <SemanticDataGrid
      ref={handle}
      surface={testSurface}
      keyboardNavigation="spreadsheet"
      cellRangeSelection={{
        kind: "contiguous",
        scopeKey: "modified-departure",
        keyboardEntry: "cycle",
      }}
      columns={[
        {
          fieldKey: "label",
          label: "Label",
          contractWritable: true,
          renderCell: ({ row }: { row: HarnessRow }) => row.label,
          editor: {
            commit,
            initialDraftValue: (row) => row.label,
            renderEditor: (context) => (
              <input
                aria-label="Modified departure editor"
                ref={context.focusTargetRef}
                value={String(context.draftValue)}
                onChange={(event) => context.setDraftValue(event.target.value)}
              />
            ),
          },
        },
      ]}
      dataRows={[
        {
          kind: "data",
          data: { label: "Saved", state: "open" },
          rowIdentity: { kind: "core_record", recordId: "A" },
          mutationIdentity: { kind: "core_row_version", baseRowVersion: 1 },
        },
      ]}
    />,
  );
  await act(async () => {
    await handle.current?.requestFocus({
      kind: "cell",
      anchor: gridAnchor("A", "label"),
    });
  });
  fireEvent.keyDown(document.activeElement as Element, { key: "F2" });
  const input = (await screen.findByRole("textbox", {
    name: "Modified departure editor",
  })) as HTMLInputElement;
  fireEvent.change(input, { target: { value: "  exact raw draft  " } });
  for (const key of ["Enter", "Tab"] as const) {
    for (const modifier of ["ctrlKey", "metaKey", "altKey"] as const) {
      for (const shiftKey of [false, true]) {
        await act(async () => {
          fireEvent.keyDown(input, { key, [modifier]: true, shiftKey });
        });
        expect(
          commit,
          `${modifier}+${key}+shift:${shiftKey}`,
        ).not.toHaveBeenCalled();
        expect(document.activeElement).toBe(input);
        expect(input.value).toBe("  exact raw draft  ");
      }
    }
  }
  await act(async () => {
    fireEvent.keyDown(input, { key: "Enter", shiftKey: true });
  });
  expect(commit).toHaveBeenCalledTimes(1);
});
