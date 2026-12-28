import {
  type GridCellAnchor,
  type GridCellRange,
  type GridColumn,
  type GridDataRow,
  type GridDataState,
  type GridGroupingDescriptor,
  type GridHandle,
  type GridRowGutter,
  type GridRowIdentity,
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
  type ReactNode,
  type RefObject,
  useCallback,
  useEffect,
  useImperativeHandle,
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
import { Button, DisclosureSummary } from "../shared/controls/controls";
import { useWorkbookSecondaryPanel } from "../shared/WorkbookRecoveryBoundary";
import { NetworkFlowChoice } from "./NetworkFlowControls";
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
  focusPort,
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
  toolbarActions,
  onSelectionChange,
}: {
  readonly counterSemantics?: NetworkFlowTable["counter_semantics"] | undefined;
  readonly error: NetworkFlowRequestError | null;
  readonly filtered: boolean;
  readonly focusPort?: NetworkFlowGridFocusPort | undefined;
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
  /** The owner's commands on the rows, shown at the start of the toolbar. */
  readonly toolbarActions?: ReactNode;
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
    <NetworkFlowInspectedGrid
      columns={columns}
      dataRows={dataRows}
      dataState={dataState}
      focusPort={focusPort}
      gridSchemaId="network_flow.accepted_rows.v1"
      layout={layout}
      onSelectionChange={onSelectionChange}
      onSortChange={(nextSort) =>
        onSortChange(
          nextSort.flatMap((entry) =>
            sortableFieldKeys.has(entry.fieldKey)
              ? [
                  {
                    field_key: entry.fieldKey as NetworkFlowSort["field_key"],
                    direction: entry.direction,
                  },
                ]
              : [],
          ),
        )
      }
      resetKey={resetKey}
      rows={rows}
      semanticPageSelection={semanticPageSelection}
      sort={sort.map(
        (entry): GridSortEntry => ({
          fieldKey: entry.field_key,
          direction: entry.direction,
        }),
      )}
      toolbarActions={toolbarActions}
    />
  );
}

export function NetworkFlowRejectedGrid({
  diagnostics,
  error,
  filtered,
  focusPort,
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
  readonly focusPort?: NetworkFlowGridFocusPort | undefined;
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
    <NetworkFlowInspectedGrid
      columns={columns}
      dataRows={dataRows}
      dataState={dataState}
      focusPort={focusPort}
      gridSchemaId="network_flow.rejected_rows.v1"
      layout={layout}
      resetKey={resetKey}
      rows={diagnostics}
      semanticPageSelection={semanticPageSelection}
    />
  );
}

export function NetworkFlowContributorGrid({
  contributors,
  error,
  focusPort,
  loadGenerationKey = 0,
  loadState,
  onRetry,
  pageFeedback,
  semanticPageSelection = false,
  tables,
}: {
  readonly contributors: readonly NetworkFlowContributor[];
  readonly error: NetworkFlowRequestError | null;
  readonly focusPort?: NetworkFlowGridFocusPort | undefined;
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
  useGridFocusPort(focusPort, gridRef);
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
    <NetworkFlowGridFrame
      cellRange={semanticPageSelection ? range : undefined}
      columns={columns}
      dataRows={dataRows}
      dataState={dataState}
      gridRef={gridRef}
      gridSchemaId="network_flow.graph_contributors.v1"
      grouping={grouping}
      layout={layout}
      onActiveCellChange={semanticPageSelection ? setAnchor : undefined}
      onCellRangeChange={semanticPageSelection ? setRange : undefined}
    />
  );
}

/**
 * Seeded flow results (NF-REQ-054g): accepted rows that match the entry seed,
 * grouped by workspace table, in `nf.rows.query` server order (NF-REQ-054c).
 */
export function NetworkFlowSeededGrid({
  emptyMessage,
  error,
  focusPort,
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
  readonly focusPort?: NetworkFlowGridFocusPort | undefined;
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
  useGridFocusPort(focusPort, gridRef);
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
    <NetworkFlowGridFrame
      columns={columns}
      dataRows={dataRows}
      dataState={dataState}
      gridRef={gridRef}
      gridSchemaId={gridSchemaId}
      grouping={grouping}
      layout={layout}
    />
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

/** What the grid itself takes from each of the four grids. */
type NetworkFlowGridContent<GridRow> = {
  readonly activeRowIdentity?: GridRowIdentity | null | undefined;
  readonly cellRange?: GridCellRange | null | undefined;
  readonly columns: readonly GridColumn<GridRow>[];
  readonly dataRows: readonly GridDataRow<GridRow>[];
  readonly dataState: GridDataState;
  readonly grouping?: GridGroupingDescriptor<GridRow> | undefined;
  readonly onActiveCellChange?:
    | ((anchor: GridCellAnchor | null) => void)
    | undefined;
  readonly onCellRangeChange?:
    | ((range: GridCellRange | null) => void)
    | undefined;
  readonly onSortChange?:
    | ((sort: readonly GridSortEntry[]) => void)
    | undefined;
  readonly sort?: readonly GridSortEntry[] | undefined;
};

/**
 * What a Network Analysis grid declares by its schema. None of them edits
 * (NF-REQ-054d), so each has a description and no interaction mode: nothing
 * is drawn over the rows to say they are read-only (Design §12.8).
 */
const networkFlowGridDeclarations: Readonly<
  Record<
    NetworkFlowGridSchemaId,
    {
      readonly accessibleLabel: string;
      readonly readOnlyDescription: string;
      /** The rows carry their source row number in the gutter. */
      readonly sourceRowGutter: boolean;
      readonly viewportTestId: string | undefined;
    }
  >
> = {
  "network_flow.accepted_rows.v1": {
    accessibleLabel: "Accepted Network Flow rows",
    readOnlyDescription:
      "Network Flow rows are read-only. Range selection and copy are available.",
    sourceRowGutter: true,
    viewportTestId: networkAnalysisTestId("accepted-grid"),
  },
  "network_flow.rejected_rows.v1": {
    accessibleLabel: "Rejected Network Flow diagnostics",
    readOnlyDescription:
      "Rejected-row diagnostics are read-only. Range selection and copy are available.",
    sourceRowGutter: false,
    viewportTestId: networkAnalysisTestId("rejected-grid"),
  },
  "network_flow.graph_contributors.v1": {
    accessibleLabel: "Network Flow graph contributors",
    readOnlyDescription:
      "Network Flow contributors are read-only and preserve server order within workspace table groups.",
    sourceRowGutter: true,
    viewportTestId: networkAnalysisTestId("contributor-grid"),
  },
  "network_flow.seeded_rows.v1": {
    accessibleLabel: "Seeded flow results",
    readOnlyDescription:
      "Seeded flow results are read-only and preserve server order within workspace table groups.",
    sourceRowGutter: true,
    viewportTestId: undefined,
  },
};

// The gutter is too narrow for its name, so its header shows the adapter's
// `Row` and keeps the name for assistive technology.
const sourceRowGutter = {
  accessibleLabel: "Source row",
  minWidth: 56,
  width: 64,
} satisfies GridRowGutter;

/**
 * The frame of every Network Analysis grid: the column commands over the
 * grid, an optional panel beside it, and what the grids declare alike.
 */
function NetworkFlowGridFrame<GridRow>({
  aside,
  gridRef,
  gridSchemaId,
  layout,
  toolbarActions,
  ...content
}: NetworkFlowGridContent<GridRow> & {
  readonly aside?: ReactNode;
  readonly gridRef: RefObject<GridHandle | null>;
  readonly gridSchemaId: NetworkFlowGridSchemaId;
  readonly layout: ReturnType<typeof useNetworkFlowGridLayout>;
  readonly toolbarActions?: ReactNode;
}) {
  const declaration = networkFlowGridDeclarations[gridSchemaId];
  return (
    <div style={gridFrameStyle}>
      <GridToolbar actions={toolbarActions} control={layout} />
      <div style={gridAndAsideStyle}>
        <GridViewport
          blockSizing="fill"
          style={gridViewportStyle}
          testId={declaration.viewportTestId}
        >
          <SemanticDataGrid
            {...content}
            ref={gridRef}
            accessibleLabel={declaration.accessibleLabel}
            density="default"
            onColumnReorder={layout.onColumnReorder}
            onColumnSizingIntent={(intent) =>
              layout.onColumnSizingIntent(intent, gridRef.current?.columnSizing)
            }
            readOnlyDescription={declaration.readOnlyDescription}
            rowGutter={
              declaration.sourceRowGutter ? sourceRowGutter : undefined
            }
            surface={networkFlowGridSurface(gridSchemaId)}
          />
        </GridViewport>
        {aside}
      </div>
    </div>
  );
}

/**
 * An accepted-row or rejected-row grid: the frame, with the selection the
 * workspace reads and the inspector of the active cell.
 */
function NetworkFlowInspectedGrid<Row extends object, GridRow>({
  columns,
  dataRows,
  dataState,
  focusPort,
  gridSchemaId,
  layout,
  onSelectionChange,
  onSortChange,
  resetKey,
  semanticPageSelection = false,
  rows,
  sort,
  toolbarActions,
}: Pick<
  NetworkFlowGridContent<GridRow>,
  "columns" | "dataRows" | "dataState" | "onSortChange" | "sort"
> & {
  readonly focusPort?: NetworkFlowGridFocusPort | undefined;
  readonly gridSchemaId: Extract<
    NetworkFlowGridSchemaId,
    "network_flow.accepted_rows.v1" | "network_flow.rejected_rows.v1"
  >;
  readonly layout: ReturnType<typeof useNetworkFlowGridLayout>;
  readonly onSelectionChange?:
    | ((
        activeAnchor: GridCellAnchor | null,
        cellRange: GridCellRange | null,
      ) => void)
    | undefined;
  readonly resetKey: string;
  readonly semanticPageSelection?: boolean;
  readonly rows: readonly Row[];
  readonly toolbarActions?: ReactNode;
}) {
  const [activeAnchor, setActiveAnchor] = useState<GridCellAnchor | null>(null);
  const [cellRange, setCellRange] = useState<GridCellRange | null>(null);
  const [inspectorOpen, setInspectorOpen] = useState(false);
  useWorkbookSecondaryPanel(inspectorOpen, () => setInspectorOpen(false));
  const gridRef = useRef<GridHandle | null>(null);
  useGridFocusPort(focusPort, gridRef);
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
        layout.orderedVisibleFieldKeys.includes(anchor.fieldKey);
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
    layout.orderedVisibleFieldKeys,
    restoreGridAnchor,
    rowResourceIds,
    rowResourceKey,
  ]);
  const visibleFieldKey = layout.orderedVisibleFieldKeys.join("\u0000");
  useEffect(() => {
    void visibleFieldKey;
    if (
      activeAnchor === null ||
      layout.orderedVisibleFieldKeys.includes(activeAnchor.fieldKey)
    ) {
      return;
    }
    setActiveAnchor(null);
    setCellRange(null);
    setInspectorOpen(false);
    if (!semanticPageSelection || gridHadFocus.current) focusGridRoot(gridRef);
  }, [
    activeAnchor,
    layout.orderedVisibleFieldKeys,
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
    <NetworkFlowGridFrame
      activeRowIdentity={activeAnchor?.rowIdentity ?? null}
      aside={
        activeRow === null || activeAnchor === null || !inspectorOpen ? null : (
          <NetworkFlowInspector
            anchor={activeAnchor}
            gridSchemaId={gridSchemaId}
            row={activeRow}
            onClose={() => {
              setInspectorOpen(false);
              restoreGridAnchor(activeAnchor);
            }}
          />
        )
      }
      cellRange={cellRange}
      columns={columns}
      dataRows={dataRows}
      dataState={dataState}
      gridRef={gridRef}
      gridSchemaId={gridSchemaId}
      layout={layout}
      onActiveCellChange={handleActiveAnchorChange}
      onCellRangeChange={setCellRange}
      onSortChange={onSortChange}
      sort={sort}
      toolbarActions={toolbarActions}
    />
  );
}

/**
 * The one row of commands over a grid: the owner's commands on its rows at
 * the start, the column layout commands at the end.
 */
function GridToolbar({
  actions,
  control,
}: {
  readonly actions?: ReactNode;
  readonly control: ReturnType<typeof useNetworkFlowGridLayout>;
}) {
  const [announcement, setAnnouncement] = useState("");
  return (
    <div style={layoutToolbarStyle}>
      <div style={toolbarActionsStyle}>{actions}</div>
      <details
        className="network-flow-advanced"
        data-testid={networkAnalysisTestId("column-menu")}
        style={columnMenuAnchorStyle}
      >
        <DisclosureSummary tone="secondary">Columns</DisclosureSummary>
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
                    <Button
                      tone="ghost"
                      aria-label={`Move ${networkFlowColumnLabel(column.label_key)} earlier`}
                      data-testid={networkAnalysisColumnActionTestId(
                        column.field_key,
                        "move-earlier",
                      )}
                      disabled={visibleIndex <= 0}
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
                    </Button>
                    <Button
                      tone="ghost"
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
                    </Button>
                  </span>
                ) : null}
              </div>
            );
          })}
        </div>
      </details>
      <Button
        tone="secondary"
        data-testid={networkAnalysisTestId("layout-reset")}
        onClick={() => {
          control.reset();
          setAnnouncement("Network Flow column layout reset to defaults.");
        }}
      >
        Reset layout
      </Button>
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
        <Button
          tone="secondary"
          aria-label="Close cell inspector"
          data-testid={networkAnalysisTestId("inspector-close")}
          onClick={onClose}
        >
          Close
        </Button>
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

/**
 * How a grid's surroundings move focus to it: the grid fills the port with a
 * function that focuses its root. The paging of a result uses it when its
 * focused command is no longer drawn (Design §12.8).
 */
export type NetworkFlowGridFocusPort = RefObject<(() => void) | null>;

function useGridFocusPort(
  port: NetworkFlowGridFocusPort | undefined,
  gridRef: RefObject<GridHandle | null>,
) {
  useImperativeHandle(port, () => () => focusGridRoot(gridRef), [gridRef]);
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

const gridAndAsideStyle = {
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
  padding: "var(--ct-spacing-xs) var(--ct-spacing-md)",
} satisfies CSSProperties;

// Takes the row's free room, which keeps the layout commands at its end.
const toolbarActionsStyle = {
  alignItems: "center",
  display: "flex",
  flex: "1 1 0",
  gap: "var(--ct-spacing-sm)",
  minInlineSize: 0,
} satisfies CSSProperties;

// The menu is placed from its own disclosure.
const columnMenuAnchorStyle = {
  position: "relative",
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
