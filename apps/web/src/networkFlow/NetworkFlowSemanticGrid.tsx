import {
  type GridCellAnchor,
  type GridCellRange,
  type GridDataRow,
  type GridDataState,
  type GridHandle,
  type GridSortEntry,
  GridViewport,
  SemanticDataGrid,
} from "@cartulary/grid-adapter";
import {
  networkAnalysisColumnActionTestId,
  networkAnalysisTestId,
} from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  type RefObject,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import type {
  NetworkFlowContributor,
  NetworkFlowDiagnostic,
  NetworkFlowRow,
  NetworkFlowSort,
  NetworkFlowTable,
} from "../services/networkFlowContractAdapter";
import { useWorkbookSecondaryPanel } from "../shared/WorkbookRecoveryBoundary";
import { NetworkFlowButton, NetworkFlowChoice } from "./NetworkFlowControls";
import type { NetworkFlowPageFeedback } from "./NetworkFlowQueryPagination";
import {
  isNetworkFlowProtectedStateLoss,
  type NetworkFlowRequestError,
} from "./networkFlowErrors";
import {
  compileNetworkFlowColumns,
  localizedNetworkFlowDiagnosticMessage,
  type NetworkFlowGridSchemaId,
  networkFlowClipboardValue,
  networkFlowColumnLabel,
  networkFlowContributorsForGrid,
  networkFlowDiagnosticsForGrid,
  networkFlowGridSurface,
  networkFlowPresentationColumns,
  networkFlowRowsForGrid,
} from "./networkFlowPresentation";
import { useNetworkFlowGridLayout } from "./useNetworkFlowGridLayout";
import type { NetworkFlowQueryLoadState } from "./useNetworkFlowPagedQuery";

export function NetworkFlowAcceptedGrid({
  counterSemantics,
  error,
  filtered,
  loadGenerationKey = 0,
  loadState,
  onResetQuery,
  onRetry,
  pageFeedback,
  onSortChange,
  resetKey,
  semanticPageSelection = false,
  rows,
  sort,
  onSelectionChange,
}: {
  readonly counterSemantics?: NetworkFlowTable["counter_semantics"] | undefined;
  readonly error: NetworkFlowRequestError | null;
  readonly filtered: boolean;
  readonly loadGenerationKey?: string | number | undefined;
  readonly loadState: NetworkFlowQueryLoadState;
  readonly onResetQuery: () => void;
  readonly onRetry: () => void;
  readonly pageFeedback?: NetworkFlowPageFeedback | undefined;
  readonly onSortChange: (sort: readonly NetworkFlowSort[]) => void;
  readonly resetKey: string;
  readonly semanticPageSelection?: boolean;
  readonly rows: readonly NetworkFlowRow[];
  readonly sort: readonly NetworkFlowSort[];
  readonly onSelectionChange: (
    activeAnchor: GridCellAnchor | null,
    cellRange: GridCellRange | null,
  ) => void;
}) {
  const layout = useNetworkFlowGridLayout("network_flow.accepted_rows.v1");
  const columns = useMemo(
    () =>
      compileNetworkFlowColumns<NetworkFlowRow>({
        gridSchemaId: "network_flow.accepted_rows.v1",
        counterSemantics,
        orderedVisibleFieldKeys: layout.orderedVisibleFieldKeys,
        widths: layout.columnWidths,
      }),
    [counterSemantics, layout.columnWidths, layout.orderedVisibleFieldKeys],
  );
  const dataRows = useStableGridProjection(rows, networkFlowRowsForGrid);
  const sortableFieldKeys = useMemo(
    () =>
      new Set(
        networkFlowPresentationColumns("network_flow.accepted_rows.v1")
          .filter((column) => column.sortable)
          .map((column) => column.field_key),
      ),
    [],
  );
  const dataState = networkFlowGridDataState({
    error,
    filtered,
    itemCount: rows.length,
    loadGenerationKey,
    loadState,
    onResetQuery,
    onRetry,
    pageFeedback,
    surfaceLabel: "accepted Network Flow rows",
  });
  return (
    <NetworkFlowGridFrame
      columnsControl={layout}
      gridSchemaId="network_flow.accepted_rows.v1"
      onSelectionChange={onSelectionChange}
      resetKey={resetKey}
      semanticPageSelection={semanticPageSelection}
      rows={rows}
    >
      {({
        activeAnchor,
        cellRange,
        gridRef,
        onActiveAnchorChange,
        onCellRangeChange,
      }) => (
        <SemanticDataGrid
          ref={gridRef}
          accessibleLabel="Accepted Network Flow rows"
          activeRowIdentity={activeAnchor?.rowIdentity ?? null}
          cellRange={cellRange}
          columns={columns}
          dataRows={dataRows}
          dataState={dataState}
          density="default"
          fillViewportInline
          interactionMode={{
            kind: "read_only",
            label:
              "Network Flow rows are read-only. Range selection and copy are available.",
          }}
          onActiveCellChange={onActiveAnchorChange}
          onCellRangeChange={onCellRangeChange}
          onColumnReorder={layout.onColumnReorder}
          onColumnSizingIntent={(intent) =>
            layout.onColumnSizingIntent(intent, gridRef.current?.columnSizing)
          }
          onSortChange={(nextSort) =>
            onSortChange(
              nextSort.flatMap((entry) =>
                sortableFieldKeys.has(entry.fieldKey)
                  ? [
                      {
                        field_key:
                          entry.fieldKey as NetworkFlowSort["field_key"],
                        direction: entry.direction,
                      },
                    ]
                  : [],
              ),
            )
          }
          rowGutter={{ label: "Source row", minWidth: 56, width: 64 }}
          sort={sort.map(
            (entry): GridSortEntry => ({
              fieldKey: entry.field_key,
              direction: entry.direction,
            }),
          )}
          surface={networkFlowGridSurface("network_flow.accepted_rows.v1")}
        />
      )}
    </NetworkFlowGridFrame>
  );
}

export function NetworkFlowRejectedGrid({
  diagnostics,
  error,
  filtered,
  loadGenerationKey = 0,
  loadState,
  onResetQuery,
  onRetry,
  pageFeedback,
  resetKey,
  semanticPageSelection = false,
}: {
  readonly diagnostics: readonly NetworkFlowDiagnostic[];
  readonly error: NetworkFlowRequestError | null;
  readonly filtered: boolean;
  readonly loadGenerationKey?: string | number | undefined;
  readonly loadState: NetworkFlowQueryLoadState;
  readonly onResetQuery: () => void;
  readonly onRetry: () => void;
  readonly pageFeedback?: NetworkFlowPageFeedback | undefined;
  readonly resetKey: string;
  readonly semanticPageSelection?: boolean;
}) {
  const layout = useNetworkFlowGridLayout("network_flow.rejected_rows.v1");
  const columns = useMemo(
    () =>
      compileNetworkFlowColumns<NetworkFlowDiagnostic>({
        gridSchemaId: "network_flow.rejected_rows.v1",
        orderedVisibleFieldKeys: layout.orderedVisibleFieldKeys,
        widths: layout.columnWidths,
      }),
    [layout.columnWidths, layout.orderedVisibleFieldKeys],
  );
  const dataRows = useStableGridProjection(
    diagnostics,
    networkFlowDiagnosticsForGrid,
  );
  const dataState = networkFlowGridDataState({
    error,
    filtered,
    itemCount: diagnostics.length,
    loadGenerationKey,
    loadState,
    onResetQuery,
    onRetry,
    pageFeedback,
    surfaceLabel: "rejected-row diagnostics",
  });
  return (
    <NetworkFlowGridFrame
      columnsControl={layout}
      gridSchemaId="network_flow.rejected_rows.v1"
      resetKey={resetKey}
      semanticPageSelection={semanticPageSelection}
      rows={diagnostics}
    >
      {({
        activeAnchor,
        cellRange,
        gridRef,
        onActiveAnchorChange,
        onCellRangeChange,
      }) => (
        <SemanticDataGrid
          ref={gridRef}
          accessibleLabel="Rejected Network Flow diagnostics"
          activeRowIdentity={activeAnchor?.rowIdentity ?? null}
          cellRange={cellRange}
          columns={columns}
          dataRows={dataRows}
          dataState={dataState}
          density="default"
          fillViewportInline
          interactionMode={{
            kind: "read_only",
            label:
              "Rejected-row diagnostics are read-only. Range selection and copy are available.",
          }}
          onActiveCellChange={onActiveAnchorChange}
          onCellRangeChange={onCellRangeChange}
          onColumnReorder={layout.onColumnReorder}
          onColumnSizingIntent={(intent) =>
            layout.onColumnSizingIntent(intent, gridRef.current?.columnSizing)
          }
          surface={networkFlowGridSurface("network_flow.rejected_rows.v1")}
        />
      )}
    </NetworkFlowGridFrame>
  );
}

export function NetworkFlowContributorGrid({
  contributors,
  error,
  loadGenerationKey = 0,
  loadState,
  onRetry,
  pageFeedback,
  semanticPageSelection = false,
  tables,
}: {
  readonly contributors: readonly NetworkFlowContributor[];
  readonly error: NetworkFlowRequestError | null;
  readonly loadGenerationKey?: string | number | undefined;
  readonly loadState: NetworkFlowQueryLoadState;
  readonly onRetry: () => void;
  readonly pageFeedback?: NetworkFlowPageFeedback | undefined;
  readonly semanticPageSelection?: boolean;
  readonly tables: readonly NetworkFlowTable[];
}) {
  const layout = useNetworkFlowGridLayout("network_flow.graph_contributors.v1");
  const counterKinds = new Set(
    tables
      .filter((table) =>
        contributors.some(
          (item) =>
            item.row_ref.network_flow_table_id === table.network_flow_table_id,
        ),
      )
      .map((table) => table.counter_semantics),
  );
  const counterSemantics =
    counterKinds.size === 1 ? counterKinds.values().next().value : undefined;
  const columns = useMemo(
    () =>
      compileNetworkFlowColumns<NetworkFlowRow>({
        gridSchemaId: "network_flow.graph_contributors.v1",
        counterSemantics,
        orderedVisibleFieldKeys: layout.orderedVisibleFieldKeys,
        widths: layout.columnWidths,
      }),
    [counterSemantics, layout.columnWidths, layout.orderedVisibleFieldKeys],
  );
  const tableNames = useMemo(
    () =>
      new Map(
        tables.map((table) => [
          table.network_flow_table_id,
          table.display_name,
        ]),
      ),
    [tables],
  );
  const dataRows = useStableGridProjection(
    contributors,
    networkFlowContributorsForGrid,
  );
  const gridRef = useRef<GridHandle | null>(null);
  const [anchor, setAnchor] = useState<GridCellAnchor | null>(null);
  const [range, setRange] = useState<GridCellRange | null>(null);
  const resourceIds = contributors.map(
    (item) => item.row_ref.network_flow_row_id,
  );
  const resourceKey = JSON.stringify(resourceIds);
  const priorResources = useRef(resourceIds);
  const hadGridFocus = useRef(false);
  hadGridFocus.current =
    gridRef.current?.getScrollElement()?.contains(document.activeElement) ===
    true;
  useEffect(() => {
    const previous = priorResources.current;
    const incoming: string[] = JSON.parse(resourceKey);
    priorResources.current = incoming;
    if (!semanticPageSelection || anchor === null) return;
    const visible = (value: GridCellAnchor) =>
      value.rowIdentity.kind === "extension_resource" &&
      incoming.includes(value.rowIdentity.resourceId) &&
      layout.orderedVisibleFieldKeys.includes(value.fieldKey);
    if (
      !visible(anchor) ||
      (range !== null &&
        (!visible(range.start) ||
          !visible(range.end) ||
          !selectedResourcesRemainVisible(range, previous, incoming)))
    ) {
      setAnchor(null);
      setRange(null);
      if (hadGridFocus.current) focusGridRoot(gridRef);
    }
  }, [
    anchor,
    range,
    resourceKey,
    semanticPageSelection,
    layout.orderedVisibleFieldKeys,
  ]);
  const grouping = useMemo(
    () => networkFlowTableGrouping(tableNames),
    [tableNames],
  );
  const dataState = networkFlowGridDataState({
    error,
    filtered: false,
    itemCount: contributors.length,
    loadGenerationKey,
    loadState,
    onResetQuery: () => undefined,
    onRetry,
    pageFeedback,
    surfaceLabel: "graph contributors",
  });
  return (
    <div style={gridFrameStyle}>
      <ColumnLayoutControls control={layout} />
      <GridViewport
        blockSizing="fill"
        style={gridViewportStyle}
        testId={networkAnalysisTestId("contributor-grid")}
      >
        <SemanticDataGrid
          ref={gridRef}
          accessibleLabel="Network Flow graph contributors"
          cellRange={semanticPageSelection ? range : undefined}
          onActiveCellChange={semanticPageSelection ? setAnchor : undefined}
          onCellRangeChange={semanticPageSelection ? setRange : undefined}
          columns={columns}
          dataRows={dataRows}
          dataState={dataState}
          density="default"
          fillViewportInline
          grouping={grouping}
          interactionMode={{
            kind: "read_only",
            label:
              "Network Flow contributors are read-only and preserve server order within workspace table groups.",
          }}
          onColumnReorder={layout.onColumnReorder}
          onColumnSizingIntent={(intent) =>
            layout.onColumnSizingIntent(intent, gridRef.current?.columnSizing)
          }
          rowGutter={{ label: "Source row", minWidth: 56, width: 64 }}
          surface={networkFlowGridSurface("network_flow.graph_contributors.v1")}
        />
      </GridViewport>
    </div>
  );
}

/**
 * Seeded flow results (NF-REQ-054g): accepted rows that match the entry seed,
 * grouped by workspace table, in `nf.rows.query` server order (NF-REQ-054c).
 */
export function NetworkFlowSeededGrid({
  emptyMessage,
  error,
  loadGenerationKey = 0,
  loadState,
  onRetry,
  pageFeedback,
  rows,
  tables,
}: {
  /** States the searched scope; an empty scope is not absence of flows. */
  readonly emptyMessage: string;
  readonly error: NetworkFlowRequestError | null;
  readonly loadGenerationKey?: string | number | undefined;
  readonly loadState: NetworkFlowQueryLoadState;
  readonly onRetry: () => void;
  readonly pageFeedback?: NetworkFlowPageFeedback | undefined;
  readonly rows: readonly NetworkFlowRow[];
  readonly tables: readonly NetworkFlowTable[];
}) {
  const gridSchemaId = "network_flow.seeded_rows.v1";
  const layout = useNetworkFlowGridLayout(gridSchemaId);
  const counterKinds = new Set(
    tables
      .filter((table) =>
        rows.some(
          (row) => row.network_flow_table_id === table.network_flow_table_id,
        ),
      )
      .map((table) => table.counter_semantics),
  );
  const counterSemantics =
    counterKinds.size === 1 ? counterKinds.values().next().value : undefined;
  const columns = useMemo(
    () =>
      compileNetworkFlowColumns<NetworkFlowRow>({
        gridSchemaId,
        counterSemantics,
        orderedVisibleFieldKeys: layout.orderedVisibleFieldKeys,
        widths: layout.columnWidths,
      }),
    [counterSemantics, layout.columnWidths, layout.orderedVisibleFieldKeys],
  );
  const tableNames = useMemo(
    () =>
      new Map(
        tables.map((table) => [
          table.network_flow_table_id,
          table.display_name,
        ]),
      ),
    [tables],
  );
  const grouping = useMemo(
    () => networkFlowTableGrouping(tableNames),
    [tableNames],
  );
  const dataRows = useStableGridProjection(rows, networkFlowRowsForGrid);
  const gridRef = useRef<GridHandle | null>(null);
  const loaded = networkFlowGridDataState({
    error,
    filtered: false,
    itemCount: rows.length,
    loadGenerationKey,
    loadState,
    onResetQuery: () => undefined,
    onRetry,
    pageFeedback,
    surfaceLabel: "seeded flow results",
  });
  const dataState: GridDataState =
    loaded.kind === "empty" ? { kind: "empty", message: emptyMessage } : loaded;
  return (
    <div style={gridFrameStyle}>
      <ColumnLayoutControls control={layout} />
      <GridViewport
        blockSizing="fill"
        style={gridViewportStyle}
        testId={networkAnalysisTestId("seeded-grid")}
      >
        <SemanticDataGrid
          ref={gridRef}
          accessibleLabel="Seeded flow results"
          columns={columns}
          dataRows={dataRows}
          dataState={dataState}
          density="default"
          fillViewportInline
          grouping={grouping}
          interactionMode={{
            kind: "read_only",
            label:
              "Seeded flow results are read-only and preserve server order within workspace table groups.",
          }}
          onColumnReorder={layout.onColumnReorder}
          onColumnSizingIntent={(intent) =>
            layout.onColumnSizingIntent(intent, gridRef.current?.columnSizing)
          }
          rowGutter={{ label: "Source row", minWidth: 56, width: 64 }}
          surface={networkFlowGridSurface(gridSchemaId)}
        />
      </GridViewport>
    </div>
  );
}

/** Groups accepted rows by workspace table, labelled by display name. */
function networkFlowTableGrouping(tableNames: ReadonlyMap<string, string>) {
  return {
    fieldKey: "network_flow_table_id",
    label: "Table",
    getValue: (row: NetworkFlowRow) => row.network_flow_table_id,
    formatLabel: (value: boolean | number | string | null) =>
      typeof value === "string"
        ? (tableNames.get(value) ?? "Unavailable table")
        : null,
  };
}

function NetworkFlowGridFrame<Row extends object>({
  children,
  columnsControl,
  gridSchemaId,
  onSelectionChange,
  resetKey,
  semanticPageSelection = false,
  rows,
}: {
  readonly children: (state: {
    readonly activeAnchor: GridCellAnchor | null;
    readonly cellRange: GridCellRange | null;
    readonly gridRef: RefObject<GridHandle | null>;
    readonly onActiveAnchorChange: (anchor: GridCellAnchor | null) => void;
    readonly onCellRangeChange: (range: GridCellRange | null) => void;
  }) => React.ReactNode;
  readonly columnsControl: ReturnType<typeof useNetworkFlowGridLayout>;
  readonly gridSchemaId: Extract<
    NetworkFlowGridSchemaId,
    "network_flow.accepted_rows.v1" | "network_flow.rejected_rows.v1"
  >;
  readonly onSelectionChange?:
    | ((
        activeAnchor: GridCellAnchor | null,
        cellRange: GridCellRange | null,
      ) => void)
    | undefined;
  readonly resetKey: string;
  readonly semanticPageSelection?: boolean;
  readonly rows: readonly Row[];
}) {
  const [activeAnchor, setActiveAnchor] = useState<GridCellAnchor | null>(null);
  const [cellRange, setCellRange] = useState<GridCellRange | null>(null);
  const [inspectorOpen, setInspectorOpen] = useState(false);
  useWorkbookSecondaryPanel(inspectorOpen, () => setInspectorOpen(false));
  const gridRef = useRef<GridHandle | null>(null);
  const focusRestorationRef = useRef(false);
  const lastRowIndexRef = useRef(0);
  const restoreGridAnchor = useCallback((anchor: GridCellAnchor) => {
    focusRestorationRef.current = true;
    const handle = gridRef.current;
    void (async () => {
      try {
        const result = await handle?.requestFocus({ kind: "cell", anchor });
        if (result === "unavailable" && gridRef.current === handle) {
          await handle?.requestFocus({ kind: "root" });
        }
      } finally {
        focusRestorationRef.current = false;
      }
    })();
  }, []);
  const rowResourceIds = useMemo(
    () =>
      rows.flatMap((row) => {
        const resourceId = resourceIdForRow(row, gridSchemaId);
        return resourceId === null ? [] : [resourceId];
      }),
    [gridSchemaId, rows],
  );
  const rowResourceKey = rowResourceIds.join("\u0000");
  const priorGridStateRef = useRef({
    resetKey,
    rowResourceKey,
    rowResourceIds,
  });
  const gridHadFocus = useRef(false);
  gridHadFocus.current =
    gridRef.current?.getScrollElement()?.contains(document.activeElement) ===
    true;
  const handleActiveAnchorChange = useCallback(
    (anchor: GridCellAnchor | null) => {
      setActiveAnchor(anchor);
      if (anchor !== null) {
        const resourceId =
          anchor.rowIdentity.kind === "extension_resource"
            ? anchor.rowIdentity.resourceId
            : null;
        const rowIndex =
          resourceId === null ? -1 : rowResourceIds.indexOf(resourceId);
        if (rowIndex >= 0) lastRowIndexRef.current = rowIndex;
        if (!focusRestorationRef.current) setInspectorOpen(true);
      }
    },
    [rowResourceIds],
  );
  useEffect(() => {
    const previous = priorGridStateRef.current;
    const resetChanged = previous.resetKey !== resetKey;
    const rowsChanged = previous.rowResourceKey !== rowResourceKey;
    priorGridStateRef.current = { resetKey, rowResourceKey, rowResourceIds };
    if (resetChanged) {
      const hadSemanticSelection =
        activeAnchor !== null || cellRange !== null || inspectorOpen;
      setActiveAnchor(null);
      setCellRange(null);
      setInspectorOpen(false);
      if (
        hadSemanticSelection &&
        (!semanticPageSelection || gridHadFocus.current)
      )
        focusGridRoot(gridRef);
      return;
    }
    if (!rowsChanged || activeAnchor === null) return;
    const activeResourceId =
      activeAnchor.rowIdentity.kind === "extension_resource"
        ? activeAnchor.rowIdentity.resourceId
        : null;
    const exactIndex =
      activeResourceId === null ? -1 : rowResourceIds.indexOf(activeResourceId);
    if (semanticPageSelection) {
      const anchorVisible = (anchor: GridCellAnchor) =>
        anchor.rowIdentity.kind === "extension_resource" &&
        rowResourceIds.includes(anchor.rowIdentity.resourceId) &&
        columnsControl.orderedVisibleFieldKeys.includes(anchor.fieldKey);
      const rangeVisible =
        cellRange === null ||
        (anchorVisible(cellRange.start) &&
          anchorVisible(cellRange.end) &&
          selectedResourcesRemainVisible(
            cellRange,
            previous.rowResourceIds,
            rowResourceIds,
          ));
      if (!anchorVisible(activeAnchor) || !rangeVisible) {
        setActiveAnchor(null);
        setCellRange(null);
        setInspectorOpen(false);
        if (gridHadFocus.current) focusGridRoot(gridRef);
      } else if (gridHadFocus.current) restoreGridAnchor(activeAnchor);
      return;
    }
    if (exactIndex >= 0) {
      lastRowIndexRef.current = exactIndex;
      if (gridHadFocus.current) restoreGridAnchor(activeAnchor);
      return;
    }
    const nearestResourceId =
      rowResourceIds[
        Math.min(lastRowIndexRef.current, rowResourceIds.length - 1)
      ];
    if (
      nearestResourceId === undefined ||
      activeAnchor.rowIdentity.kind !== "extension_resource"
    ) {
      setActiveAnchor(null);
      setCellRange(null);
      setInspectorOpen(false);
      if (gridHadFocus.current) focusGridRoot(gridRef);
      return;
    }
    const nextAnchor: GridCellAnchor = {
      ...activeAnchor,
      rowIdentity: {
        ...activeAnchor.rowIdentity,
        resourceId: nearestResourceId,
      },
    };
    lastRowIndexRef.current = rowResourceIds.indexOf(nearestResourceId);
    setActiveAnchor(nextAnchor);
    setCellRange({ end: nextAnchor, start: nextAnchor });
    if (gridHadFocus.current) restoreGridAnchor(nextAnchor);
  }, [
    activeAnchor,
    cellRange,
    inspectorOpen,
    resetKey,
    semanticPageSelection,
    columnsControl.orderedVisibleFieldKeys,
    restoreGridAnchor,
    rowResourceIds,
    rowResourceKey,
  ]);
  const visibleFieldKey = columnsControl.orderedVisibleFieldKeys.join("\u0000");
  useEffect(() => {
    void visibleFieldKey;
    if (
      activeAnchor === null ||
      columnsControl.orderedVisibleFieldKeys.includes(activeAnchor.fieldKey)
    ) {
      return;
    }
    setActiveAnchor(null);
    setCellRange(null);
    setInspectorOpen(false);
    if (!semanticPageSelection || gridHadFocus.current) focusGridRoot(gridRef);
  }, [
    activeAnchor,
    columnsControl.orderedVisibleFieldKeys,
    visibleFieldKey,
    semanticPageSelection,
  ]);
  useEffect(() => {
    onSelectionChange?.(activeAnchor, cellRange);
  }, [activeAnchor, cellRange, onSelectionChange]);
  const activeRow = activeAnchor
    ? (rows.find(
        (row) =>
          resourceIdForRow(row, gridSchemaId) ===
          (activeAnchor.rowIdentity.kind === "extension_resource"
            ? activeAnchor.rowIdentity.resourceId
            : null),
      ) ?? null)
    : null;

  return (
    <div style={gridFrameStyle}>
      <ColumnLayoutControls control={columnsControl} />
      <div style={gridAndInspectorStyle}>
        <GridViewport
          blockSizing="fill"
          style={gridViewportStyle}
          testId={networkAnalysisTestId(
            gridSchemaId === "network_flow.accepted_rows.v1"
              ? "accepted-grid"
              : "rejected-grid",
          )}
        >
          {children({
            activeAnchor,
            cellRange,
            gridRef,
            onActiveAnchorChange: handleActiveAnchorChange,
            onCellRangeChange: setCellRange,
          })}
        </GridViewport>
        {activeRow === null ||
        activeAnchor === null ||
        !inspectorOpen ? null : (
          <NetworkFlowInspector
            anchor={activeAnchor}
            gridSchemaId={gridSchemaId}
            row={activeRow}
            onClose={() => {
              setInspectorOpen(false);
              restoreGridAnchor(activeAnchor);
            }}
          />
        )}
      </div>
    </div>
  );
}

function ColumnLayoutControls({
  control,
}: {
  readonly control: ReturnType<typeof useNetworkFlowGridLayout>;
}) {
  const [announcement, setAnnouncement] = useState("");
  return (
    <div style={layoutToolbarStyle}>
      <details
        className="network-flow-advanced"
        data-testid={networkAnalysisTestId("column-menu")}
      >
        <summary>Columns</summary>
        <div className="network-flow-popover" style={columnMenuStyle}>
          {control.allColumns.map((column) => {
            const checked = control.visibleFieldKeys.has(column.field_key);
            const visibleIndex = control.orderedVisibleFieldKeys.indexOf(
              column.field_key,
            );
            return (
              <div key={column.field_key} style={columnControlRowStyle}>
                <label
                  htmlFor={`network-flow-column-toggle-${column.field_key}`}
                  style={columnToggleStyle}
                >
                  <NetworkFlowChoice
                    checked={checked}
                    data-testid={networkAnalysisColumnActionTestId(
                      column.field_key,
                      "toggle",
                    )}
                    disabled={checked && control.visibleFieldKeys.size === 1}
                    id={`network-flow-column-toggle-${column.field_key}`}
                    type="checkbox"
                    onChange={(event) => {
                      control.setColumnVisible(
                        column.field_key,
                        event.currentTarget.checked,
                      );
                      setAnnouncement(
                        `${networkFlowColumnLabel(column.label_key)} column ${event.currentTarget.checked ? "shown" : "hidden"}.`,
                      );
                    }}
                  />
                  {networkFlowColumnLabel(column.label_key)}
                </label>
                {checked ? (
                  <span style={columnMoveActionsStyle}>
                    <NetworkFlowButton
                      aria-label={`Move ${networkFlowColumnLabel(column.label_key)} earlier`}
                      data-testid={networkAnalysisColumnActionTestId(
                        column.field_key,
                        "move-earlier",
                      )}
                      disabled={visibleIndex <= 0}
                      variant="ghost"
                      onClick={() => {
                        const target =
                          control.orderedVisibleFieldKeys[visibleIndex - 1];
                        if (target === undefined) return;
                        control.onColumnReorder(column.field_key, target);
                        setAnnouncement(
                          `${networkFlowColumnLabel(column.label_key)} column moved earlier.`,
                        );
                      }}
                    >
                      Earlier
                    </NetworkFlowButton>
                    <NetworkFlowButton
                      aria-label={`Move ${networkFlowColumnLabel(column.label_key)} later`}
                      data-testid={networkAnalysisColumnActionTestId(
                        column.field_key,
                        "move-later",
                      )}
                      disabled={
                        visibleIndex < 0 ||
                        visibleIndex ===
                          control.orderedVisibleFieldKeys.length - 1
                      }
                      variant="ghost"
                      onClick={() => {
                        const target =
                          control.orderedVisibleFieldKeys[visibleIndex + 1];
                        if (target === undefined) return;
                        control.onColumnReorder(column.field_key, target);
                        setAnnouncement(
                          `${networkFlowColumnLabel(column.label_key)} column moved later.`,
                        );
                      }}
                    >
                      Later
                    </NetworkFlowButton>
                  </span>
                ) : null}
              </div>
            );
          })}
        </div>
      </details>
      <NetworkFlowButton
        data-testid={networkAnalysisTestId("layout-reset")}
        variant="secondary"
        onClick={() => {
          control.reset();
          setAnnouncement("Network Flow column layout reset to defaults.");
        }}
      >
        Reset layout
      </NetworkFlowButton>
      <span aria-live="polite" style={visuallyHiddenStyle}>
        {announcement}
      </span>
    </div>
  );
}

function NetworkFlowInspector<Row extends object>({
  anchor,
  gridSchemaId,
  onClose,
  row,
}: {
  readonly anchor: GridCellAnchor;
  readonly gridSchemaId:
    | "network_flow.accepted_rows.v1"
    | "network_flow.rejected_rows.v1";
  readonly onClose: () => void;
  readonly row: Row;
}) {
  const metadata = networkFlowPresentationColumns(gridSchemaId);
  return (
    <aside
      aria-label="Network Flow cell inspector"
      data-testid={networkAnalysisTestId("inspector")}
      style={inspectorStyle}
      onKeyDown={(event) => {
        if (event.key === "Escape") {
          event.preventDefault();
          onClose();
        }
      }}
    >
      <div style={inspectorHeaderStyle}>
        <div>
          <strong>Cell inspector</strong>
          <div style={mutedStyle}>
            {networkFlowColumnLabel(
              metadata.find((column) => column.field_key === anchor.fieldKey)
                ?.label_key ?? anchor.fieldKey,
            )}
          </div>
        </div>
        <NetworkFlowButton
          aria-label="Close cell inspector"
          data-testid={networkAnalysisTestId("inspector-close")}
          variant="secondary"
          onClick={onClose}
        >
          Close
        </NetworkFlowButton>
      </div>
      <dl style={inspectorListStyle}>
        {metadata.map((column) => {
          const value =
            column.renderer_kind === "diagnostic_message"
              ? localizedNetworkFlowDiagnosticMessage(
                  row as NetworkFlowDiagnostic,
                )
              : networkFlowClipboardValue(row, column);
          return (
            <div key={column.field_key} style={inspectorEntryStyle}>
              <dt style={mutedStyle}>
                {networkFlowColumnLabel(column.label_key)}
              </dt>
              <dd style={inspectorValueStyle}>{value === "" ? "—" : value}</dd>
            </div>
          );
        })}
      </dl>
    </aside>
  );
}

function focusGridRoot(gridRef: RefObject<GridHandle | null>) {
  queueMicrotask(() => gridRef.current?.requestFocus({ kind: "root" }));
}

function useStableGridProjection<Owner, Row>(
  owners: readonly Owner[],
  project: (
    owners: readonly Owner[],
    previous: readonly GridDataRow<Row>[],
  ) => readonly GridDataRow<Row>[],
): readonly GridDataRow<Row>[] {
  const previousRef = useRef<readonly GridDataRow<Row>[]>([]);
  const projected = useMemo(
    () => project(owners, previousRef.current),
    [owners, project],
  );
  useEffect(() => {
    previousRef.current = projected;
  }, [projected]);
  return projected;
}

function networkFlowGridDataState(options: {
  readonly error: NetworkFlowRequestError | null;
  readonly filtered: boolean;
  readonly itemCount: number;
  readonly loadGenerationKey: string | number;
  readonly loadState: NetworkFlowQueryLoadState;
  readonly onResetQuery: () => void;
  readonly onRetry: () => void;
  readonly pageFeedback?: NetworkFlowPageFeedback | undefined;
  readonly surfaceLabel: string;
}): GridDataState {
  if (options.loadState === "loading") {
    return {
      generationKey: options.loadGenerationKey,
      kind: "initial_loading",
      surfaceLabel: options.surfaceLabel,
    };
  }
  if (options.loadState === "refreshing") {
    return { kind: "refreshing", surfaceLabel: options.surfaceLabel };
  }
  if (options.loadState === "error") {
    if (
      options.error !== null &&
      isNetworkFlowProtectedStateLoss(options.error)
    ) {
      return { kind: "permission_denied", message: options.error.message };
    }
    const action =
      options.pageFeedback !== undefined
        ? undefined
        : options.error === null || options.error.retryable
          ? { label: "Retry", onInvoke: options.onRetry }
          : undefined;
    return (options.pageFeedback?.retained ?? options.itemCount > 0)
      ? {
          kind: "stale_error",
          message:
            options.pageFeedback?.message ??
            options.error?.message ??
            "Refresh failed.",
          action,
        }
      : {
          kind: "unavailable",
          message:
            options.pageFeedback?.message ??
            options.error?.message ??
            "Network Flow rows are unavailable.",
          action,
        };
  }
  if (options.itemCount === 0) {
    return options.filtered
      ? {
          kind: "filtered_empty",
          action: { label: "Clear filters", onInvoke: options.onResetQuery },
        }
      : { kind: "empty", message: `No ${options.surfaceLabel}.` };
  }
  return { kind: "ready" };
}

function resourceIdForRow(
  row: object,
  gridSchemaId:
    | "network_flow.accepted_rows.v1"
    | "network_flow.rejected_rows.v1",
): string | null {
  const key =
    gridSchemaId === "network_flow.accepted_rows.v1"
      ? "network_flow_row_id"
      : "diagnostic_id";
  const value = (row as Record<string, unknown>)[key];
  return typeof value === "string" ? value : null;
}

const gridFrameStyle = {
  display: "grid",
  gridTemplateRows: "auto minmax(0, 1fr)",
  minBlockSize: 0,
  minWidth: 0,
} satisfies CSSProperties;

const gridAndInspectorStyle = {
  display: "grid",
  gridTemplateColumns: "minmax(0, 1fr) auto",
  minBlockSize: 0,
  minWidth: 0,
} satisfies CSSProperties;

const gridViewportStyle = {
  minBlockSize: 0,
  minWidth: 0,
} satisfies CSSProperties;

const layoutToolbarStyle = {
  alignItems: "center",
  background: "var(--ct-colors-surface-1)",
  borderBlockEnd: "var(--ct-border-hairline)",
  display: "flex",
  gap: "var(--ct-spacing-sm)",
  justifyContent: "flex-end",
  padding: "var(--ct-spacing-xs) var(--ct-spacing-md)",
} satisfies CSSProperties;

const columnMenuStyle = {
  background: "var(--ct-colors-surface-1)",
  border: "var(--ct-border-hairline)",
  boxShadow: "var(--ct-elevation-popover)",
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  insetInlineEnd: 0,
  maxBlockSize: "20rem",
  maxInlineSize: "calc(100vw - 2 * var(--ct-spacing-sm))",
  minInlineSize: "min(28rem, calc(100vw - 2 * var(--ct-spacing-sm)))",
  overflow: "auto",
  padding: "var(--ct-spacing-sm)",
  position: "absolute",
  zIndex: 5,
} satisfies CSSProperties;

const columnToggleStyle = {
  alignItems: "center",
  display: "flex",
  gap: "var(--ct-spacing-xs)",
  whiteSpace: "nowrap",
} satisfies CSSProperties;

const columnControlRowStyle = {
  alignItems: "center",
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
  justifyContent: "space-between",
} satisfies CSSProperties;

const columnMoveActionsStyle = {
  display: "inline-flex",
  gap: "var(--ct-spacing-xs)",
} satisfies CSSProperties;

const inspectorStyle = {
  background: "var(--ct-colors-surface-1)",
  borderInlineStart: "var(--ct-border-hairline)",
  inlineSize: "min(24rem, 35vw)",
  overflow: "auto",
  padding: "var(--ct-spacing-md)",
} satisfies CSSProperties;

const inspectorHeaderStyle = {
  alignItems: "flex-start",
  display: "flex",
  gap: "var(--ct-spacing-md)",
  justifyContent: "space-between",
} satisfies CSSProperties;

const inspectorListStyle = {
  display: "grid",
  gap: "var(--ct-spacing-sm)",
  margin: "var(--ct-spacing-md) 0 0",
} satisfies CSSProperties;

const inspectorEntryStyle = {
  borderBlockEnd: "var(--ct-border-hairline)",
  display: "grid",
  gap: "0.125rem",
  paddingBlockEnd: "var(--ct-spacing-xs)",
} satisfies CSSProperties;

const inspectorValueStyle = {
  margin: 0,
  overflowWrap: "anywhere",
  whiteSpace: "pre-wrap",
} satisfies CSSProperties;

const mutedStyle = {
  color: "var(--ct-colors-ink-muted)",
  fontSize: "0.75rem",
} satisfies CSSProperties;

const visuallyHiddenStyle = {
  blockSize: 1,
  clip: "rect(0 0 0 0)",
  clipPath: "inset(50%)",
  inlineSize: 1,
  overflow: "hidden",
  position: "absolute",
  whiteSpace: "nowrap",
} satisfies CSSProperties;

function selectedResourcesRemainVisible(
  range: GridCellRange,
  previous: readonly string[],
  incoming: readonly string[],
): boolean {
  const indexOf = (anchor: GridCellAnchor) =>
    anchor.rowIdentity.kind === "extension_resource"
      ? previous.indexOf(anchor.rowIdentity.resourceId)
      : -1;
  const start = indexOf(range.start),
    end = indexOf(range.end);
  return (
    start >= 0 &&
    end >= 0 &&
    previous
      .slice(Math.min(start, end), Math.max(start, end) + 1)
      .every((id) => incoming.includes(id))
  );
}
