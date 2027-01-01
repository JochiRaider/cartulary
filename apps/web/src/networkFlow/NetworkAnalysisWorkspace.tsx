import type { GridCellAnchor, GridCellRange } from "@cartulary/grid-adapter";
import {
  networkAnalysisTableTabTestId,
  networkAnalysisTestId,
} from "@cartulary/ui-contracts";
import type { ReactNode } from "react";
import {
  type ComponentType,
  type CSSProperties,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import { IncidentCollaborationBoundary } from "../collaboration/IncidentCollaborationSession";
import { useExtensionAvailabilityController } from "../extensions/ExtensionAvailabilityContext";
import {
  Button,
  FieldGroup,
  FileInput,
  IconButton,
  Tab,
} from "../shared/controls/controls";
import { Icon } from "../shared/controls/icons";
import { countNoun } from "../shared/countNoun";
import type {
  WorkspaceStatusItem,
  WorkspaceStatusStrip,
} from "../shared/WorkspaceStatusLine";
import type { WorkbookIncidentRole } from "../shared/workbookShellContracts";
import { useGraphPanelDrawing } from "./graphDrawing/graphDrawingSession";
import {
  NetworkFlowChromeStyles,
  networkFlowChromeRootClassName,
  networkFlowWorkspaceRows,
} from "./NetworkFlowControls";
import { NetworkFlowExplorationPanel } from "./NetworkFlowExplorationPanel";
import type { NetworkFlowImportController } from "./NetworkFlowImportController";
import type { NetworkFlowIndicatorLinkController } from "./NetworkFlowIndicatorLinkController";
import {
  NetworkFlowAcceptedQueryControls,
  NetworkFlowAppliedGraphQuery,
  NetworkFlowGraphQueryControls,
  NetworkFlowRejectedQueryControls,
} from "./NetworkFlowQueryControls";
import {
  NetworkFlowQueryPagination,
  pageFailureFeedback,
} from "./NetworkFlowQueryPagination";
import { NetworkFlowSavedGraphPanel } from "./NetworkFlowSavedGraphPanel";
import {
  NetworkFlowAcceptedGrid,
  NetworkFlowRejectedGrid,
  NetworkFlowSeededGrid,
} from "./NetworkFlowSemanticGrid";
import type { NetworkFlowTableController } from "./NetworkFlowTableController";
import { TableLifecycleControls } from "./NetworkFlowTableLifecycle";
import { followTabListKey, ViewTabs } from "./NetworkFlowViewTabs";
import {
  admitNetworkAnalysisSeedOffer,
  type NetworkAnalysisSeed,
  seededScopeLabel,
} from "./networkAnalysisSeededQuery";
import type {
  NetworkAnalysisSeedOffer,
  NetworkAnalysisSeedOfferPort,
} from "./networkAnalysisSeedOffer";
import type {
  NetworkFlowDiagnostic,
  NetworkFlowRow,
  NetworkFlowTable,
} from "./networkFlowClient";
import { networkAnalysisSheetRef } from "./networkFlowClient";
import {
  isNetworkFlowAuthorizationLoss,
  isNetworkFlowLifecycleLoss,
  isNetworkFlowProtectedStateLoss,
  NetworkFlowRequestError,
  type NetworkFlowWorkspaceError,
} from "./networkFlowErrors";
import { networkFlowImportStatus } from "./networkFlowImportState";
import {
  type NetworkFlowRowLinkSelection,
  networkFlowEdgeLinkCandidate,
  networkFlowRowLinkCandidate,
  networkFlowVertexLinkCandidate,
  resolveNetworkFlowRowLinkSelection,
} from "./networkFlowIndicatorLinkModel";
import {
  acceptedQueryIdentity,
  type NetworkFlowAcceptedQuery,
  type NetworkFlowRejectedQuery,
} from "./networkFlowQueryModel";
import { networkFlowWorkspaceStatus } from "./networkFlowWorkspaceStatus";
import type { SavedGraphController } from "./SavedGraphController";
import { useNetworkFlowCollaborationController } from "./useNetworkFlowCollaborationController";
import { useNetworkFlowGraphController } from "./useNetworkFlowGraphController";
import { useNetworkFlowImportController } from "./useNetworkFlowImportController";
import { useNetworkFlowIndicatorLinkController } from "./useNetworkFlowIndicatorLinkController";
import type {
  NetworkFlowPageNavigation,
  NetworkFlowQueryLoadState,
} from "./useNetworkFlowPagedQuery";
import { useNetworkFlowQueryAuthoring } from "./useNetworkFlowQueryAuthoring";
import { useNetworkFlowRejectedRowsController } from "./useNetworkFlowRejectedRowsController";
import { useNetworkFlowRowsController } from "./useNetworkFlowRowsController";
import { useNetworkFlowSavedGraphController } from "./useNetworkFlowSavedGraphController";
import { useNetworkFlowSeededRowsController } from "./useNetworkFlowSeededRowsController";
import { useNetworkFlowTableController } from "./useNetworkFlowTableController";

type NetworkAnalysisMode = "rows" | "rejected" | "graph";

/** The panels of the workspace's tablists, and the tab that names each. */
const workAreaId = "network-flow-work-area";
const graphSurfacePanelId = "network-flow-graph-surface-panel";
const viewTabId = (view: NetworkAnalysisMode | NetworkFlowGraphSurface) =>
  `network-flow-view-tab-${view}`;

type NetworkFlowGraphSurface = "explore" | "saved";

export type NetworkAnalysisWorkspaceProps = {
  readonly tableController: NetworkFlowTableController;
  readonly indicatorLinkController: NetworkFlowIndicatorLinkController;
  readonly savedGraphController: SavedGraphController;
  readonly importController: NetworkFlowImportController;
  /**
   * The workspace's status strip, complete, holding the status reported to
   * it. Workbook composition supplies it; the workspace places it as its last
   * row.
   */
  readonly statusStrip: WorkspaceStatusStrip;
  readonly workAreaFrame: ComponentType<{ readonly children: ReactNode }>;
  readonly workbookNavigation?: ReactNode;
  readonly apiBase?: string | undefined;
  readonly currentUserId?: string | null | undefined;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly incidentId: string;
  /**
   * Receives a denied protected read. A denial makes the incident's
   * authorization uncertain; it never establishes access loss by itself (Core
   * 03 REQ-03-100).
   */
  readonly onAuthorizationDenied?: (() => void) | undefined;
  /** The shell's in-memory seed hand-off for this workspace (NF-REQ-054g). */
  readonly entrySeed?: NetworkAnalysisSeedOfferPort | undefined;
};

const activeTableScopeLabel = networkAnalysisSheetRef();
const subscribeToNoSeed = () => () => undefined;
const noPendingSeed = (): NetworkAnalysisSeedOffer | null => null;

function NetworkAnalysisWorkspaceContent({
  tableController: tableOperation,
  indicatorLinkController: indicatorLinkOperation,
  importController: importOperation,
  savedGraphController: savedGraphOperation,
  statusStrip,
  workbookNavigation,
  workAreaFrame,
  apiBase,
  currentIncidentRole,
  incidentId,
  onAuthorizationDenied,
  entrySeed,
}: NetworkAnalysisWorkspaceProps) {
  const extensionAvailability = useExtensionAvailabilityController();
  const fileInputRef = useRef<HTMLInputElement | null>(null);
  const [mode, setMode] = useState<NetworkAnalysisMode>("rows");
  const [graphSurface, setGraphSurface] =
    useState<NetworkFlowGraphSurface>("explore");
  const [message, setMessage] = useState<string | null>(null);
  const clearMessage = useCallback(() => setMessage(null), []);
  const [errorMessage, setErrorMessage] =
    useState<NetworkFlowWorkspaceError | null>(null);
  const [protectedStateError, setProtectedStateError] =
    useState<NetworkFlowRequestError | null>(null);
  const [rowGridSelection, setRowGridSelection] = useState<{
    readonly activeAnchor: GridCellAnchor | null;
    readonly cellRange: GridCellRange | null;
  }>({ activeAnchor: null, cellRange: null });
  const failedObservation = useRef(-1);
  const handleWorkspaceError = useCallback(
    (error: NetworkFlowWorkspaceError | null) => {
      setErrorMessage(error);
      if (
        error instanceof NetworkFlowRequestError &&
        isNetworkFlowProtectedStateLoss(error)
      ) {
        failedObservation.current =
          tableOperation.getSnapshot().observationRevision;
        setProtectedStateError(error);
      }
    },
    [tableOperation],
  );
  const canRead =
    currentIncidentRole === "viewer" ||
    currentIncidentRole === "editor" ||
    currentIncidentRole === "reviewer" ||
    currentIncidentRole === "admin";
  const canImport =
    currentIncidentRole === "editor" ||
    currentIncidentRole === "reviewer" ||
    currentIncidentRole === "admin";
  const canLink =
    currentIncidentRole === "editor" || currentIncidentRole === "admin";
  const canDelete =
    currentIncidentRole === "reviewer" || currentIncidentRole === "admin";
  const canManageSavedGraphs =
    currentIncidentRole === "editor" || currentIncidentRole === "admin";
  const tableController = useNetworkFlowTableController({
    controller: tableOperation,
    enabled: canRead,
  });
  const queryAuthoring = useNetworkFlowQueryAuthoring({
    contextKey:
      protectedStateError !== null &&
      isNetworkFlowAuthorizationLoss(protectedStateError)
        ? null
        : tableOperation.queryContextIdentity(),
    activeTableId: tableController.activeTableId,
    mode,
    tables: tableController.tables,
  });
  // NF-REQ-054g: a seed offered for this incident and workspace is read
  // during render, so no unseeded table query starts while it is pending.
  const offeredSeed = useSyncExternalStore(
    entrySeed?.subscribe ?? subscribeToNoSeed,
    entrySeed?.pending ?? noPendingSeed,
  );
  const [arrivingSeed, setArrivingSeed] = useState<NetworkAnalysisSeed | null>(
    null,
  );
  const [seed, setSeed] = useState<NetworkAnalysisSeed | null>(null);
  const [seedRejected, setSeedRejected] = useState(false);
  useEffect(() => {
    if (offeredSeed === null || entrySeed === undefined) return;
    const taken = entrySeed.take();
    if (taken === null) return;
    // One seed per navigation; it replaces any earlier one.
    const admitted = admitNetworkAnalysisSeedOffer(taken);
    setSeed(null);
    setArrivingSeed(admitted);
    setSeedRejected(admitted === null);
  }, [entrySeed, offeredSeed]);
  const seedAccepted = queryAuthoring.seedAccepted;
  useEffect(() => {
    if (arrivingSeed === null || tableController.loadState !== "ready") return;
    if (tableController.tables.length === 0) {
      // NF-REQ-050 applies: the empty state shows and the seed is discarded.
      setArrivingSeed(null);
      return;
    }
    if (queryAuthoring.contextKey === null) return;
    if (!seedAccepted(arrivingSeed.query)) return;
    setArrivingSeed(null);
    setRowGridSelection({ activeAnchor: null, cellRange: null });
    setMode("rows");
    setSeed(arrivingSeed);
  }, [
    arrivingSeed,
    queryAuthoring.contextKey,
    seedAccepted,
    tableController.loadState,
    tableController.tables.length,
  ]);
  const workingQueryIdentity = useMemo(
    () => acceptedQueryIdentity(queryAuthoring.acceptedQuery),
    [queryAuthoring.acceptedQuery],
  );
  const seedApplied =
    seed !== null && acceptedQueryIdentity(seed.query) === workingQueryIdentity;
  useEffect(() => {
    // Removing or changing the seeded filter gives the unseeded view.
    if (seed !== null && !seedApplied) setSeed(null);
  }, [seed, seedApplied]);
  const seedArriving = offeredSeed !== null || arrivingSeed !== null;
  const seededActive = seedApplied && mode === "rows";
  const readIdentity = tableOperation.readContextIdentity();
  const isCurrentRead = useCallback(
    () =>
      readIdentity !== null &&
      tableOperation.readContextIdentity() === readIdentity,
    [readIdentity, tableOperation],
  );
  const onQueryProtectedStateLoss = useCallback(
    (error: NetworkFlowRequestError) => {
      handleWorkspaceError(error);
      tableOperation.onQueryFailure(
        error,
        tableOperation.getSnapshot().activeTableId ?? undefined,
      );
    },
    [handleWorkspaceError, tableOperation],
  );
  const rowsController = useNetworkFlowRowsController({
    readIdentity,
    isCurrentRead,
    onProtectedStateLoss: onQueryProtectedStateLoss,
    query: queryAuthoring.acceptedQuery,
    revision: queryAuthoring.acceptedRevision,
    onQueryResult: queryAuthoring.acceptedResult,
    activeTableId: tableController.activeTableId,
    availability: extensionAvailability,
    apiBase,
    enabled:
      mode === "rows" &&
      queryAuthoring.contextKey !== null &&
      !seedArriving &&
      !seededActive,
    incidentId,
    onError: handleWorkspaceError,
    onAuthorizationDenied,
  });
  const seededRowsController = useNetworkFlowSeededRowsController({
    availability: extensionAvailability,
    apiBase,
    enabled: seededActive && queryAuthoring.contextKey !== null,
    incidentId,
    isCurrentRead,
    onError: handleWorkspaceError,
    onAuthorizationDenied,
    onProtectedStateLoss: onQueryProtectedStateLoss,
    readIdentity,
    seed,
    tables: tableController.tables,
  });
  const rejectedRowsController = useNetworkFlowRejectedRowsController({
    readIdentity,
    isCurrentRead,
    onProtectedStateLoss: onQueryProtectedStateLoss,
    query: queryAuthoring.rejectedQuery,
    revision: queryAuthoring.rejectedRevision,
    onQueryResult: queryAuthoring.rejectedResult,
    activeTableId: tableController.activeTableId,
    availability: extensionAvailability,
    apiBase,
    enabled: mode === "rejected" && queryAuthoring.contextKey !== null,
    incidentId,
    onError: handleWorkspaceError,
    onAuthorizationDenied,
  });
  const graphSelectionChanged = useRef<(context: string) => void>(() => {});
  const graphController = useNetworkFlowGraphController({
    active: graphSurface === "explore" && mode === "graph",
    onNavigationContextChange: (context) =>
      graphSelectionChanged.current(context),
    readIdentity,
    isCurrentRead,
    onProtectedStateLoss: onQueryProtectedStateLoss,
    settings: queryAuthoring.graphSettings,
    applicationRevision: queryAuthoring.graphApplicationRevision,
    revision: queryAuthoring.acceptedRevision,
    onQueryResult: queryAuthoring.acceptedResult,
    tableLifecycle: tableOperation,
    activeTableId: tableController.activeTableId,
    availability: extensionAvailability,
    apiBase,
    enabled: mode === "graph" && queryAuthoring.contextKey !== null,
    incidentId,
    onError: handleWorkspaceError,
    onAuthorizationDenied,
    query: rowsController.query,
    tables: tableController.tables,
  });
  const savedGraphController = useNetworkFlowSavedGraphController({
    controller: savedGraphOperation,
    enabled: mode === "graph" && graphSurface === "saved" && canRead,
  });
  // The drawings' memory is the workspace's, so it outlives either panel
  // while that panel's result remains (NF-REQ-054h).
  const graphDrawing = useGraphPanelDrawing({
    exploration: graphController.retainedIdentity,
    saved: savedGraphController.identity,
  });
  const importController = useNetworkFlowImportController({
    controller: importOperation,
    onImported: tableController.handoffImportedTable,
  });
  const clearRows = rowsController.clearRows;
  const clearDiagnostics = rejectedRowsController.clearDiagnostics;
  const clearGraph = graphController.clearGraph;
  const purgeQueries = queryAuthoring.purge;
  const clearResources = useCallback(() => {
    // A seed is session memory bound to the resources it would query.
    setArrivingSeed(null);
    setSeed(null);
    purgeQueries();
    clearRows();
    clearDiagnostics();
    clearGraph();
    setRowGridSelection({ activeAnchor: null, cellRange: null });
    setMode("rows");
    setGraphSurface("explore");
  }, [clearDiagnostics, clearGraph, clearRows, purgeQueries]);
  const clearActiveTable = useCallback(() => {
    clearRows();
    clearDiagnostics();
    setRowGridSelection({ activeAnchor: null, cellRange: null });
  }, [clearRows, clearDiagnostics]);
  useNetworkFlowCollaborationController({
    controller: tableOperation,
    activeTableId: tableController.activeTableId,
    clearResources,
    clearActiveTable,
    onMessage: setMessage,
    onProtectedStateLoss: handleWorkspaceError,
  });
  const workspaceSelectionContext = (
    graphContext: string,
    surface = graphSurface,
  ) =>
    JSON.stringify([
      incidentId,
      mode,
      surface,
      tableController.activeTableId,
      rowsController.query,
      rowGridSelection,
      graphContext,
      graphController.aggregationMode,
      graphController.bucketWidthSeconds,
      graphController.scopeMode,
      graphController.selectedTableIds,
      tableController.activeTable?.mapping_fingerprint,
      importController.state.write?.request,
      importController.state.draft,
    ]);
  graphSelectionChanged.current = (context) =>
    indicatorLinkOperation.setSelectionContext(
      workspaceSelectionContext(context),
    );
  const changeGraphSurface = (surface: NetworkFlowGraphSurface) => {
    graphController.setActive(surface === "explore");
    indicatorLinkOperation.setSelectionContext(
      workspaceSelectionContext(graphController.selectionContext, surface),
    );
    setGraphSurface(surface);
    setErrorMessage(null);
  };
  const indicatorLinkController = useNetworkFlowIndicatorLinkController({
    controller: indicatorLinkOperation,
    selectionContext: workspaceSelectionContext(
      graphController.selectionContext,
    ),
  });
  const effectiveStatus = networkFlowWorkspaceStatus({
    graphStale:
      mode === "graph" &&
      graphSurface === "explore" &&
      graphController.graphStale,
    importStatus: networkFlowImportStatus(importController.state),
    linkStatus: indicatorLinkController.status,
    graphState:
      mode === "graph" && graphSurface === "explore"
        ? graphController.graphLoadState
        : "idle",
    hasGraph:
      mode === "graph" &&
      graphSurface === "explore" &&
      graphController.graph !== null,
    rejectedRows: tableController.activeTable?.row_count_rejected ?? null,
  });
  const rowLinkSelection = useMemo(
    () =>
      resolveNetworkFlowRowLinkSelection({
        activeAnchor: rowGridSelection.activeAnchor,
        bindingSourceRowLimit: indicatorLinkController.sourceLimit,
        cellRange: rowGridSelection.cellRange,
        rows: rowsController.rows,
      }),
    [
      indicatorLinkController.sourceLimit,
      rowGridSelection.activeAnchor,
      rowGridSelection.cellRange,
      rowsController.rows,
    ],
  );
  const handleRowGridSelectionChange = useCallback(
    (activeAnchor: GridCellAnchor | null, cellRange: GridCellRange | null) => {
      setRowGridSelection({ activeAnchor, cellRange });
    },
    [],
  );
  useEffect(() => {
    void incidentId;
    setErrorMessage(null);
    setProtectedStateError(null);
  }, [incidentId]);
  useEffect(() => {
    const error =
      protectedStateError ??
      (errorMessage instanceof NetworkFlowRequestError
        ? errorMessage
        : tableController.error);
    if (error === null || !isNetworkFlowProtectedStateLoss(error)) {
      return;
    }
    if (
      isNetworkFlowAuthorizationLoss(error) ||
      error.code === "incident_closed"
    ) {
      clearResources();
      if (
        error.code === "incident_closed" ||
        error.status === 401 ||
        error.code === "session_required"
      )
        tableOperation.onProtectedFailure(error);
      else tableController.clearAuthorization();
      return;
    }
    if (isNetworkFlowLifecycleLoss(error)) {
      if (mode === "graph") graphController.markGraphStale();
      else clearActiveTable();
      void tableController.loadTables();
    }
  }, [
    clearResources,
    clearActiveTable,
    mode,
    graphController.markGraphStale,
    errorMessage,
    protectedStateError,
    tableOperation,
    tableController.clearAuthorization,
    tableController.error,
    tableController.loadTables,
  ]);
  useEffect(() => {
    if (
      protectedStateError !== null &&
      protectedStateError.code !== "incident_closed" &&
      (isNetworkFlowLifecycleLoss(protectedStateError) ||
        protectedStateError.status === 401) &&
      tableController.loadState === "ready" &&
      tableController.observationRevision > failedObservation.current &&
      (tableController.activeTableId !== null ||
        protectedStateError.status === 401)
    ) {
      setErrorMessage(null);
      setProtectedStateError(null);
    }
  }, [
    protectedStateError,
    tableController.activeTableId,
    tableController.observationRevision,
    tableController.loadState,
  ]);
  const empty =
    tableController.loadState === "ready" &&
    tableController.tables.length === 0;
  const visibleError =
    protectedStateError ?? errorMessage ?? tableController.error;
  // What the workspace reports on the status strip, in reading order. The
  // strip joins, announces and times the items.
  const statusItems: WorkspaceStatusItem[] = [
    {
      kind: "state",
      text:
        tableController.loadState === "loading"
          ? "Loading"
          : tableController.loadState === "refreshing"
            ? "Refreshing table metadata"
            : countNoun(
                tableController.tables.length,
                "active table",
                "active tables",
              ),
    },
  ];
  // A notice of a finished table operation, else the workspace's own message.
  // Either is a confirmation, which its owner ends when the strip's clock
  // runs out.
  if (tableController.notice)
    statusItems.push({
      kind: "confirmation",
      text: tableController.notice,
      onDismiss: tableOperation.dismissNotice,
    });
  else if (message)
    statusItems.push({
      kind: "confirmation",
      text: message,
      onDismiss: clearMessage,
    });
  if (
    tableController.operation?.status === "acknowledged" &&
    tableController.loadState === "error"
  )
    statusItems.push({
      kind: "state",
      text: "Completed; current table metadata could not be refreshed.",
    });
  if (effectiveStatus !== null) {
    statusItems.push({
      kind: "state",
      text: effectiveStatus.replaceAll("_", " "),
    });
    const importMessage = importController.hasWork
      ? importController.state.message
      : null;
    if (
      importMessage !== null &&
      networkFlowImportStatus(importController.state) !== null
    )
      statusItems.push({ kind: "state", text: importMessage });
  }
  // A failed query says itself in full where its result would stand, so the
  // strip only names it.
  const errorText =
    visibleError instanceof NetworkFlowRequestError
      ? visibleError === tableController.error
        ? visibleError.message
        : visibleError.brief
      : visibleError;
  if (errorText) statusItems.push({ kind: "error", text: errorText });
  const blockingState = networkFlowWorkspaceBlockingState({
    canRead,
    error: visibleError,
    loadState: tableController.loadState,
    tableCount: tableController.tables.length,
  });

  const WorkAreaFrame = workAreaFrame;
  // The Graph view's own tablist, while the view shows its panel. It shares
  // the query band's first row, so the view has no bar of its own for it.
  const graphSurfaceTabs =
    mode === "graph" && blockingState === null && !empty ? (
      <ViewTabs
        label="Graph workspace mode"
        panelId={graphSurfacePanelId}
        tabId={viewTabId}
        selected={graphSurface}
        style={viewTabsStyle}
        tabs={[
          {
            value: "explore",
            testId: networkAnalysisTestId("graph-surface-explore"),
            enabled: true,
            content: "Unsaved exploration",
          },
          {
            value: "saved",
            testId: networkAnalysisTestId("graph-surface-saved"),
            enabled: true,
            content: "Saved graphs",
          },
        ]}
        onSelect={changeGraphSurface}
      />
    ) : null;
  return (
    <section
      aria-label="Network Analysis"
      className={networkFlowChromeRootClassName}
      data-extension-profile-id={activeTableScopeLabel.extension_profile_id}
      data-testid={networkAnalysisTestId("workspace")}
      data-workspace-key={activeTableScopeLabel.workspace_key}
      style={workspaceStyle}
      tabIndex={-1}
    >
      <NetworkFlowChromeStyles />
      <div style={workspaceBodyStyle}>
        <header
          data-testid={networkAnalysisTestId("workspace-header")}
          style={workspaceHeaderStyle}
        >
          <div style={workspaceLeadStyle}>
            <h2 style={workspaceTitleStyle}>Network Analysis</h2>
            <div
              aria-label="Network Flow tables"
              role="tablist"
              style={tabsStyle}
            >
              {tableController.tables.map((table, index) => {
                const selected =
                  table.network_flow_table_id === tableController.activeTableId;
                return (
                  <Tab
                    key={table.network_flow_table_id}
                    aria-controls={workAreaId}
                    data-network-flow-table-id={table.network_flow_table_id}
                    aria-selected={selected}
                    data-testid={networkAnalysisTableTabTestId(
                      table.network_flow_table_id,
                    )}
                    role="tab"
                    tabIndex={selected ? 0 : -1}
                    onKeyDown={(event) =>
                      followTabListKey(
                        event,
                        index,
                        tableController.tables.map(() => true),
                        (target) => {
                          const targetTable = tableController.tables[target];
                          if (targetTable === undefined) return;
                          tableController.selectTable(
                            targetTable.network_flow_table_id,
                          );
                          setSeed(null);
                          setMode("rows");
                        },
                      )
                    }
                    onClick={() => {
                      tableController.selectTable(table.network_flow_table_id);
                      setSeed(null);
                      setMode("rows");
                    }}
                  >
                    <span className="network-flow-truncate">
                      {table.display_name}
                    </span>
                    <small style={tabCountStyle}>{index + 1}</small>
                  </Tab>
                );
              })}
            </div>
          </div>
          <div style={viewActionsStyle}>
            <TableLifecycleControls controller={tableOperation} />
            <IconButton
              label="Refresh tables"
              data-testid={networkAnalysisTestId("refresh")}
              onClick={() => {
                void tableController.loadTables();
              }}
            >
              <Icon id="refresh" />
            </IconButton>
            <FileInput
              ref={fileInputRef}
              accept=".csv,text/csv"
              data-testid={networkAnalysisTestId("import-input")}
              hidden
              onChange={importController.handleImportChange}
            />
            {/* The view's primary command is its next step: applying the
                query, saving the graph, or the empty state's import. */}
            {canImport || importController.hasWork ? (
              <Button
                tone="secondary"
                data-testid={networkAnalysisTestId("import-trigger")}
                disabled={
                  !importController.state.canWrite && !importController.hasWork
                }
                onClick={() =>
                  importController.hasWork
                    ? importOperation.setPresented(true)
                    : fileInputRef.current?.click()
                }
              >
                <Icon id="import" />
                {importController.hasWork
                  ? "Review current import"
                  : "Import NetFlow CSV"}
              </Button>
            ) : null}
          </div>
        </header>
        <div style={modeBarStyle}>
          {workbookNavigation}
          <ViewTabs
            label="Network Analysis views"
            panelId={workAreaId}
            tabId={viewTabId}
            selected={mode}
            style={viewTabsStyle}
            tabs={[
              {
                value: "rows",
                testId: networkAnalysisTestId("mode-rows"),
                enabled: tableController.activeTable !== null,
                content: (
                  <>
                    <Icon id="rows" size={15} />
                    Rows
                  </>
                ),
              },
              {
                value: "rejected",
                testId: networkAnalysisTestId("mode-rejected"),
                enabled: tableController.activeTable !== null,
                content: "Rejected",
              },
              {
                value: "graph",
                testId: networkAnalysisTestId("mode-graph"),
                enabled: tableController.tables.length > 0,
                content: (
                  <>
                    <Icon id="graph" size={15} />
                    Graph
                  </>
                ),
              },
            ]}
            onSelect={setMode}
          />
          {/* The import facts belong to the rows of the active table. A graph
              has a scope of its own, which its query band names. */}
          {tableController.activeTable === null || mode === "graph" ? null : (
            <DiagnosticsSummary table={tableController.activeTable} />
          )}
        </div>

        <div style={queryBandsStyle}>
          {seedRejected ? (
            <p
              data-testid={networkAnalysisTestId("entry-seed-notice")}
              role="status"
              style={seedNoticeStyle}
            >
              <span>
                The selected record could not be applied as a Network Flow
                filter, so Network Analysis opened without one.
              </span>
              <Button tone="secondary" onClick={() => setSeedRejected(false)}>
                Dismiss
              </Button>
            </p>
          ) : null}
        </div>

        {/* The view's query band: a child of the body's grid, so that its
            opened controls can lie in the work area's row. */}
        {tableController.activeTable === null ? (
          graphSurfaceTabs === null ? null : (
            <div className="network-flow-query-band">
              <div className="network-flow-query-meta">{graphSurfaceTabs}</div>
            </div>
          )
        ) : mode === "rejected" ? (
          <NetworkFlowRejectedQueryControls
            draft={queryAuthoring.rejectedDraft}
            onDraftChange={queryAuthoring.setRejectedDraft}
            onApply={queryAuthoring.applyRejected}
            onClear={queryAuthoring.clearRejected}
            appliedQuery={queryAuthoring.appliedRejected}
            issues={queryAuthoring.rejectedIssues}
            status={queryAuthoring.rejectedStatus}
            earlier={
              queryAuthoring.rejectedEarlier ? earlierQueryApplies : null
            }
          />
        ) : (
          // One band serves the rows view and both surfaces of the Graph
          // view, so the Graph view's tablist keeps its place, and focus,
          // across its two surfaces.
          <NetworkFlowAcceptedQueryControls
            graphMode={mode === "graph"}
            graphOwnQueries={graphSurface === "saved"}
            graphDirty={queryAuthoring.graphDirty}
            temporal={
              mode === "graph" &&
              queryAuthoring.graphDraft.aggregation.mode === "time_bucket_v1"
            }
            tableLabel={
              seededActive && seededRowsController.scope !== null
                ? seededScopeLabel(
                    seededRowsController.scope,
                    tableController.tables.length,
                  )
                : tableController.activeTable.display_name
            }
            draft={queryAuthoring.acceptedDraft}
            onDraftChange={queryAuthoring.setAcceptedDraft}
            onApply={queryAuthoring.applyAccepted}
            onClear={queryAuthoring.clearAccepted}
            appliedQuery={queryAuthoring.appliedAccepted}
            issues={queryAuthoring.acceptedIssues}
            status={queryAuthoring.acceptedStatus}
            earlier={
              mode === "graph"
                ? graphController.graph === null
                  ? null
                  : "The earlier graph still applies."
                : queryAuthoring.acceptedEarlier
                  ? earlierQueryApplies
                  : null
            }
            graphTabs={graphSurfaceTabs}
            graphApplied={
              <NetworkFlowAppliedGraphQuery
                applied={queryAuthoring.appliedGraph}
                tables={tableController.tables}
                activeTableId={tableController.activeTableId}
              />
            }
            graphControls={
              <NetworkFlowGraphQueryControls
                draft={queryAuthoring.graphDraft}
                onChange={queryAuthoring.setGraphDraft}
                tables={tableController.tables}
                activeTableId={tableController.activeTableId}
                issues={queryAuthoring.acceptedIssues}
              />
            }
          />
        )}

        <div
          aria-labelledby={viewTabId(mode)}
          id={workAreaId}
          role="tabpanel"
          style={workAreaStyle}
        >
          <WorkAreaFrame>
            {blockingState !== null ? (
              <NetworkFlowBlockingState
                state={blockingState}
                onRetry={() => {
                  void tableController.loadTables();
                }}
              />
            ) : empty ? (
              <EmptyNetworkAnalysisState
                canImport={canImport}
                importing={importController.importing}
                onImport={() => fileInputRef.current?.click()}
              />
            ) : mode === "graph" ? (
              <section
                aria-label="Network Flow graph workspace"
                style={graphWorkspaceStyle}
              >
                <div
                  aria-labelledby={viewTabId(graphSurface)}
                  id={graphSurfacePanelId}
                  role="tabpanel"
                  style={graphSurfacePanelStyle}
                >
                  {graphSurface === "saved" ? (
                    <NetworkFlowSavedGraphPanel
                      canCreate={canManageSavedGraphs}
                      canRetire={canDelete}
                      controller={savedGraphController}
                      drawing={graphDrawing.saved}
                      tables={tableController.tables}
                      currentGraph={
                        queryAuthoring.acceptedStatus === "pending"
                          ? null
                          : graphController.graph
                      }
                    />
                  ) : (
                    <NetworkFlowExplorationPanel
                      canLink={
                        canLink && queryAuthoring.acceptedStatus !== "pending"
                      }
                      contributorPage={graphController.contributorPage}
                      drawing={graphDrawing.exploration}
                      navigation={graphController.navigation}
                      status={{
                        loadState: graphController.graphLoadState,
                        stale: graphController.graphStale,
                        failure: graphController.graphFailure,
                        validationMessage: graphController.validationMessage,
                      }}
                      tables={tableController.tables}
                      onNavigate={graphController.navigate}
                      isFocusCurrent={graphController.isFocusCurrent}
                      onLinkEdge={(fieldKey) => {
                        const candidate = networkFlowEdgeLinkCandidate({
                          edge: graphController.selectedEdge,
                          fieldKey,
                          graph: graphController.graph,
                        });
                        if (candidate !== null)
                          indicatorLinkOperation.openDraft(candidate);
                      }}
                      onLinkVertex={() => {
                        const candidate = networkFlowVertexLinkCandidate(
                          graphController.graph,
                          graphController.selectedVertex,
                        );
                        if (candidate !== null)
                          indicatorLinkOperation.openDraft(candidate);
                      }}
                      onRefreshGraph={graphController.refreshGraph}
                    />
                  )}
                </div>
              </section>
            ) : mode === "rejected" ? (
              <RejectedRowsPanel
                activeTable={tableController.activeTable}
                diagnostics={rejectedRowsController.diagnostics}
                error={rejectedRowsController.error}
                loadGenerationKey={rejectedRowsController.loadGenerationKey}
                loadState={rejectedRowsController.loadState}
                query={rejectedRowsController.query}
                onResetQuery={queryAuthoring.clearRejected}
                page={rejectedRowsController}
                onRefreshResource={() => {
                  void tableController.loadTables().then((refreshed) => {
                    if (refreshed && isCurrentRead())
                      rejectedRowsController.restartAfterResourceRefresh();
                  });
                }}
              />
            ) : seededActive ? (
              <SeededResultsPanel
                controller={seededRowsController}
                tables={tableController.tables}
                onRefreshResource={() => {
                  void tableController.loadTables().then((refreshed) => {
                    if (refreshed && isCurrentRead())
                      seededRowsController.restartAfterResourceRefresh();
                  });
                }}
              />
            ) : (
              <RowsPanel
                linkLimitError={indicatorLinkController.limitError}
                onRetryLinkLimit={indicatorLinkOperation.loadLimit}
                activeTable={tableController.activeTable}
                canLink={canLink && queryAuthoring.acceptedStatus === "applied"}
                loadGenerationKey={rowsController.loadGenerationKey}
                loadState={rowsController.loadState}
                error={rowsController.error}
                query={rowsController.query}
                rows={rowsController.rows}
                rowLinkSelection={rowLinkSelection}
                onBeginLink={() => {
                  if (rowLinkSelection !== null)
                    indicatorLinkOperation.openDraft(
                      networkFlowRowLinkCandidate(rowLinkSelection),
                    );
                }}
                onResetQuery={queryAuthoring.clearAccepted}
                page={rowsController}
                onRefreshResource={() => {
                  void tableController.loadTables().then((refreshed) => {
                    if (refreshed && isCurrentRead())
                      rowsController.restartAfterResourceRefresh();
                  });
                }}
                onSortChange={queryAuthoring.sortAccepted}
                onSelectionChange={handleRowGridSelectionChange}
              />
            )}
          </WorkAreaFrame>
        </div>
      </div>

      {statusStrip({
        items: statusItems,
        testId: networkAnalysisTestId("status"),
      })}
    </section>
  );
}

export function NetworkAnalysisWorkspace(props: NetworkAnalysisWorkspaceProps) {
  return (
    <IncidentCollaborationBoundary
      apiBase={props.apiBase}
      incidentId={props.incidentId}
      initialPresence={{
        sheet_ref: networkAnalysisSheetRef(),
        mode: "viewing",
      }}
    >
      <NetworkAnalysisWorkspaceContent {...props} />
    </IncidentCollaborationBoundary>
  );
}

/** Beside a failed rows query: the query answered before it is still applied. */
const earlierQueryApplies = "The last successful query still applies.";

type NetworkFlowBlockingState =
  | { readonly kind: "lifecycle"; readonly message: string }
  | { readonly kind: "loading"; readonly message: string }
  | { readonly kind: "permission"; readonly message: string }
  | { readonly kind: "unavailable"; readonly message: string };

function networkFlowWorkspaceBlockingState(options: {
  readonly canRead: boolean;
  readonly error: NetworkFlowWorkspaceError | null;
  readonly loadState: "error" | "loading" | "ready" | "refreshing";
  readonly tableCount: number;
}): NetworkFlowBlockingState | null {
  if (!options.canRead) {
    return {
      kind: "permission",
      message:
        "You no longer have access to Network Analysis for this incident.",
    };
  }
  if (options.error instanceof NetworkFlowRequestError) {
    if (isNetworkFlowAuthorizationLoss(options.error)) {
      return { kind: "permission", message: options.error.message };
    }
    if (isNetworkFlowLifecycleLoss(options.error)) {
      return { kind: "lifecycle", message: options.error.message };
    }
  }
  if (
    options.tableCount === 0 &&
    (options.loadState === "loading" || options.loadState === "refreshing")
  ) {
    return { kind: "loading", message: "Loading Network Analysis…" };
  }
  if (options.tableCount === 0 && options.loadState === "error") {
    return {
      kind: "unavailable",
      message:
        (options.error instanceof NetworkFlowRequestError
          ? options.error.message
          : options.error) ?? "Network Analysis is unavailable.",
    };
  }
  return null;
}

function NetworkFlowBlockingState({
  onRetry,
  state,
}: {
  readonly onRetry: () => void;
  readonly state: NetworkFlowBlockingState;
}) {
  return (
    <section
      aria-label={`Network Analysis ${state.kind} state`}
      aria-live={state.kind === "loading" ? "polite" : "assertive"}
      style={emptyStateStyle}
    >
      <strong>
        {state.kind === "permission"
          ? "Access changed"
          : state.kind === "lifecycle"
            ? "Resource unavailable"
            : state.kind === "loading"
              ? "Loading"
              : "Unavailable"}
      </strong>
      <span>{state.message}</span>
      {state.kind === "unavailable" ? (
        <Button tone="secondary" onClick={onRetry}>
          Retry
        </Button>
      ) : null}
    </section>
  );
}

function EmptyNetworkAnalysisState({
  canImport,
  importing,
  onImport,
}: {
  readonly canImport: boolean;
  readonly importing: boolean;
  readonly onImport: () => void;
}) {
  return (
    <section
      aria-label="Empty Network Analysis workspace"
      style={emptyStateStyle}
    >
      {canImport ? (
        <Button
          tone="primary"
          pending={importing}
          disabled={importing}
          onClick={onImport}
        >
          <Icon id="import" />
          Import NetFlow CSV
        </Button>
      ) : (
        <span style={mutedTextStyle}>No active Network Flow tables.</span>
      )}
    </section>
  );
}

function RowsPanel({
  linkLimitError,
  onRetryLinkLimit,
  activeTable,
  page,
  onRefreshResource,
  canLink,
  error,
  loadState,
  loadGenerationKey,
  onBeginLink,
  onResetQuery,
  onSortChange,
  onSelectionChange,
  query,
  rows,
  rowLinkSelection,
}: {
  readonly linkLimitError: string | null;
  readonly onRetryLinkLimit: () => void;
  readonly page: NetworkFlowPageNavigation;
  readonly onRefreshResource: () => void;
  readonly activeTable: NetworkFlowTable | null;
  readonly canLink: boolean;
  readonly error: NetworkFlowRequestError | null;
  readonly loadState: NetworkFlowQueryLoadState;
  readonly loadGenerationKey: string | number;
  readonly onBeginLink: () => void;
  readonly onResetQuery: () => void;
  readonly onSortChange: (sort: NetworkFlowAcceptedQuery["sort"]) => void;
  readonly onSelectionChange: (
    activeAnchor: GridCellAnchor | null,
    cellRange: GridCellRange | null,
  ) => void;
  readonly query: NetworkFlowAcceptedQuery;
  readonly rows: readonly NetworkFlowRow[];
  readonly rowLinkSelection: NetworkFlowRowLinkSelection | null;
}) {
  const focusRows = useRef<(() => void) | null>(null);
  return (
    <section aria-label="Network Flow table rows" style={ledPanelGridStyle}>
      {/* The table's name and counts are in its tab and the diagnostics
          line, so the panel starts with how to read its counters. */}
      <p style={counterNoteStyle}>
        {activeTable?.counter_semantics === "conversation_total"
          ? "Bytes and packets are conversation totals; the arrow shows exporter-reported client/server orientation."
          : "Bytes and packets are source-reported flow totals; the arrow shows declared source/destination direction."}
      </p>
      <NetworkFlowAcceptedGrid
        counterSemantics={activeTable?.counter_semantics}
        error={error}
        focusPort={focusRows}
        toolbarActions={
          canLink ? (
            <>
              <Button
                tone="secondary"
                disabled={rowLinkSelection === null}
                onClick={onBeginLink}
              >
                <Icon id="link" size={15} />
                {rowLinkSelection === null
                  ? "Select one IP cell or same-value IP range"
                  : `Link ${countNoun(rowLinkSelection.rows.length, "selected row", "selected rows")}`}
              </Button>
              {linkLimitError !== null ? (
                <>
                  <span role="alert">{linkLimitError}</span>
                  <Button tone="secondary" onClick={onRetryLinkLimit}>
                    Retry link limits
                  </Button>
                </>
              ) : null}
            </>
          ) : undefined
        }
        filtered={query.filters.length > 0 || query.timeWindow !== null}
        loadGenerationKey={loadGenerationKey}
        loadState={loadState}
        resetKey={`${activeTable?.network_flow_table_id ?? "none"}:${JSON.stringify(query)}`}
        rows={rows}
        sort={query.sort}
        onResetQuery={onResetQuery}
        onRetry={page.retry}
        pageFeedback={pageFailureFeedback(page)}
        semanticPageSelection
        onSelectionChange={onSelectionChange}
        onSortChange={onSortChange}
      />
      <NetworkFlowQueryPagination
        focusList={() => focusRows.current?.()}
        page={page}
        onRefreshResource={onRefreshResource}
      />
    </section>
  );
}

/**
 * Seeded flow results (NF-REQ-054g, Table 7-A): the rows that match the
 * entry seed across the current table scope, the statement of that scope,
 * and the remaining tables as further explicit scopes.
 */
function SeededResultsPanel({
  controller,
  onRefreshResource,
  tables,
}: {
  readonly controller: ReturnType<typeof useNetworkFlowSeededRowsController>;
  readonly onRefreshResource: () => void;
  readonly tables: readonly NetworkFlowTable[];
}) {
  const { scope, scopeIndex, scopes } = controller;
  const scopeLabel =
    scope === null ? null : seededScopeLabel(scope, tables.length);
  const scopePending = scope === null;
  const focusRows = useRef<(() => void) | null>(null);
  return (
    <section
      aria-label="Seeded flow results"
      data-testid={networkAnalysisTestId("seeded-results")}
      style={ledPanelGridStyle}
    >
      <div style={seededHeaderStyle}>
        <strong>Seeded flow results</strong>
        <span
          data-testid={networkAnalysisTestId("seeded-scope")}
          style={mutedTextStyle}
        >
          {scopeLabel === null
            ? controller.limitError === null
              ? "Determining the table scope."
              : "The table scope could not be determined."
            : scope?.tableScope.mode === "all_active_tables"
              ? `Flows with this address as either endpoint in ${scopeLabel}.`
              : `Flows with this address as either endpoint in ${scopeLabel}. One query covers at most ${countNoun(controller.limit ?? 0, "table", "tables")}; the remaining tables are further scopes.`}
        </span>
        {scopes.length > 1 ? (
          <FieldGroup
            data-testid={networkAnalysisTestId("seeded-further-scopes")}
            style={seededScopesStyle}
          >
            <legend style={visuallyHiddenStyle}>Further table scopes</legend>
            {scopes.map((candidate, index) =>
              index === scopeIndex ? null : (
                <Button
                  tone="secondary"
                  key={candidate.first}
                  onClick={() => controller.selectScope(index)}
                >
                  Search {seededScopeLabel(candidate, tables.length)}
                </Button>
              ),
            )}
          </FieldGroup>
        ) : null}
      </div>
      <NetworkFlowSeededGrid
        focusPort={focusRows}
        emptyMessage={
          scopeLabel === null
            ? ""
            : scopes.length > 1
              ? `No accepted row in ${scopeLabel} has this address as either endpoint. Tables outside this scope were not searched.`
              : `No accepted row in ${scopeLabel} has this address as either endpoint.`
        }
        error={scopePending ? controller.limitError : controller.error}
        loadGenerationKey={controller.loadGenerationKey}
        loadState={
          scopePending
            ? controller.limitError === null
              ? "loading"
              : "error"
            : controller.loadState
        }
        onRetry={scopePending ? controller.retryLimit : controller.retry}
        pageFeedback={
          scopePending ? undefined : pageFailureFeedback(controller)
        }
        rows={controller.rows}
        tables={tables}
      />
      <NetworkFlowQueryPagination
        focusList={() => focusRows.current?.()}
        page={controller}
        onRefreshResource={onRefreshResource}
      />
    </section>
  );
}

function RejectedRowsPanel({
  activeTable,
  page,
  onRefreshResource,
  diagnostics,
  error,
  loadState,
  loadGenerationKey,
  onResetQuery,
  query,
}: {
  readonly page: NetworkFlowPageNavigation;
  readonly onRefreshResource: () => void;
  readonly activeTable: NetworkFlowTable | null;
  readonly diagnostics: readonly NetworkFlowDiagnostic[];
  readonly error: NetworkFlowRequestError | null;
  readonly loadState: NetworkFlowQueryLoadState;
  readonly loadGenerationKey: string | number;
  readonly onResetQuery: () => void;
  readonly query: NetworkFlowRejectedQuery;
}) {
  const focusRows = useRef<(() => void) | null>(null);
  return (
    <section aria-label="Network Flow rejected rows" style={panelGridStyle}>
      <NetworkFlowRejectedGrid
        diagnostics={diagnostics}
        error={error}
        focusPort={focusRows}
        filtered={
          query.errorCodes.length > 0 ||
          query.fieldKeys.length > 0 ||
          query.sourceRowRange !== null
        }
        loadState={loadState}
        loadGenerationKey={loadGenerationKey}
        resetKey={`${activeTable?.network_flow_table_id ?? "none"}:${JSON.stringify(query)}`}
        onResetQuery={onResetQuery}
        onRetry={page.retry}
        pageFeedback={pageFailureFeedback(page)}
        semanticPageSelection
      />
      <NetworkFlowQueryPagination
        focusList={() => focusRows.current?.()}
        page={page}
        onRefreshResource={onRefreshResource}
      />
    </section>
  );
}

function DiagnosticsSummary({ table }: { readonly table: NetworkFlowTable }) {
  return (
    <section
      aria-label="Network Flow diagnostics summary"
      data-testid={networkAnalysisTestId("diagnostics-summary")}
      style={diagnosticsSummaryStyle}
    >
      <span>
        <strong>{table.row_count_accepted}</strong> accepted
      </span>
      <span>
        <strong>{table.row_count_rejected}</strong> rejected
      </span>
      <span>
        Mapping <code>{table.source_profile_id}</code>
      </span>
      <span>
        Parser <code>{table.parser_profile_id}</code>
      </span>
      <span>
        Source <strong>{table.source_filename_display}</strong>
      </span>
      <span>
        Diagnostics {table.diagnostics_truncated ? "truncated" : "complete"}
      </span>
    </section>
  );
}

// The workspace's rows: the header with the table tabs, the views with the
// active table's import facts, the notices, the query band, the work area
// and, last, the status strip.
const workspaceStyle = {
  display: "grid",
  gridTemplateRows: "auto auto auto auto minmax(0, 1fr) auto",
  blockSize: "100%",
  minBlockSize: 0,
  minWidth: 0,
  background: "var(--ct-colors-canvas)",
  color: "var(--ct-colors-ink)",
} satisfies CSSProperties;

// Every row above the strip, sized by the workspace's own tracks. What floats
// over the workspace, such as the filter editor, is placed in this box, so it
// ends where the strip starts whatever the rows measure.
const workspaceBodyStyle = {
  display: "grid",
  gridRow: `1 / span ${networkFlowWorkspaceRows.workArea}`,
  gridTemplateColumns: "minmax(0, 1fr)",
  gridTemplateRows: "subgrid",
  minWidth: 0,
  position: "relative",
} satisfies CSSProperties;

const queryBandsStyle = {
  minWidth: 0,
} satisfies CSSProperties;

// One row of the View bar's height (Design §7.1): the workspace's name, its
// tables and the commands on the active table. The commands go to a line of
// their own where the row cannot hold them beside every table's tab.
const workspaceHeaderStyle = {
  alignItems: "center",
  background: "var(--ct-colors-surface-1)",
  borderBlockEnd: "var(--ct-border-hairline)",
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-xs) var(--ct-spacing-md)",
  minBlockSize: "var(--ct-layout-viewBarHeight)",
  padding: "var(--ct-spacing-xs) var(--ct-spacing-md)",
} satisfies CSSProperties;

// The workspace's name and its table tabs, which stay on one line.
const workspaceLeadStyle = {
  alignItems: "center",
  display: "flex",
  flex: "1 1 auto",
  gap: "var(--ct-spacing-md)",
  minWidth: 0,
} satisfies CSSProperties;

const workspaceTitleStyle = {
  flex: "none",
  fontSize: "1rem",
  margin: 0,
} satisfies CSSProperties;

// The active table's import facts follow the views in their row, but for the
// Graph view, and go to a line of their own where the row has no room for them.
const diagnosticsSummaryStyle = {
  alignItems: "center",
  display: "flex",
  flex: "1 1 auto",
  flexWrap: "wrap",
  fontSize: "0.75rem",
  gap: "var(--ct-spacing-xs) var(--ct-spacing-md)",
  minInlineSize: 0,
  overflowWrap: "anywhere",
} satisfies CSSProperties;

// The tab strip takes its tabs' inline size, so that the commands give way to
// it. It scrolls only where a whole line cannot hold its tabs.
const tabsStyle = {
  display: "flex",
  flex: "0 1 auto",
  gap: "var(--ct-spacing-xs)",
  minWidth: 0,
  overflowX: "auto",
} satisfies CSSProperties;

const tabCountStyle = {
  fontVariantNumeric: "tabular-nums",
  color: "var(--ct-colors-ink-muted)",
} satisfies CSSProperties;

const viewActionsStyle = {
  display: "flex",
  alignItems: "center",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-xs)",
  justifyContent: "flex-end",
  marginInlineStart: "auto",
  minWidth: 0,
} satisfies CSSProperties;

const modeBarStyle = {
  display: "flex",
  flexWrap: "wrap",
  alignItems: "center",
  gap: "var(--ct-spacing-xs) var(--ct-spacing-md)",
  padding: "var(--ct-spacing-xs) var(--ct-spacing-md)",
  borderBlockEnd: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-1)",
} satisfies CSSProperties;

/** A tablist of views: its tabs in a line, spaced as the bar's other controls. */
const viewTabsStyle = {
  display: "flex",
  flexWrap: "wrap",
  alignItems: "center",
  gap: "var(--ct-spacing-xs)",
} satisfies CSSProperties;

/** The panel of the graph's tablist: one cell that its surface fills. */
const graphSurfacePanelStyle = {
  display: "grid",
  gridTemplateColumns: "minmax(0, 1fr)",
  gridTemplateRows: "minmax(0, 1fr)",
  minBlockSize: 0,
  minWidth: 0,
} satisfies CSSProperties;

const workAreaStyle = {
  gridArea: `${networkFlowWorkspaceRows.workArea} / 1`,
  position: "relative",
  minBlockSize: 0,
  minWidth: 0,
  overflow: "hidden",
} satisfies CSSProperties;

// Design §13.1: the Graph view fills the work area, which does not scroll.
// What needs more room than its part of the view has scrolls inside itself.
const graphWorkspaceStyle = {
  blockSize: "100%",
  display: "grid",
  gridTemplateRows: "minmax(0, 1fr)",
  minBlockSize: 0,
  minWidth: 0,
  overflow: "hidden",
} satisfies CSSProperties;

const emptyStateStyle = {
  display: "flex",
  alignItems: "center",
  flexDirection: "column",
  gap: "var(--ct-spacing-sm)",
  justifyContent: "center",
  blockSize: "100%",
  minBlockSize: "12rem",
  borderBlockEnd: "var(--ct-border-hairline)",
} satisfies CSSProperties;

// A grid panel: its grid, which takes the room, over its paging.
const panelGridStyle = {
  display: "grid",
  gridTemplateRows: "minmax(0, 1fr) auto",
  blockSize: "100%",
  minBlockSize: 0,
  minWidth: 0,
} satisfies CSSProperties;

// A grid panel that starts with a line of its own: the rows panel's note on
// how to read its counters, the seeded results' heading.
const ledPanelGridStyle = {
  ...panelGridStyle,
  gridTemplateRows: "auto minmax(0, 1fr) auto",
} satisfies CSSProperties;

const counterNoteStyle = {
  margin: 0,
  padding: "var(--ct-spacing-xs) var(--ct-spacing-md)",
  color: "var(--ct-colors-ink-muted)",
} satisfies CSSProperties;

const mutedTextStyle = {
  color: "var(--ct-colors-ink-muted)",
} satisfies CSSProperties;

const seedNoticeStyle = {
  alignItems: "center",
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
  margin: 0,
  padding: "var(--ct-spacing-xs) var(--ct-spacing-md)",
  borderBlockEnd: "var(--ct-border-hairline)",
} satisfies CSSProperties;

const seededHeaderStyle = {
  display: "flex",
  flexWrap: "wrap",
  alignItems: "center",
  gap: "var(--ct-spacing-sm)",
  padding: "var(--ct-spacing-sm) var(--ct-spacing-md)",
  borderBlockEnd: "var(--ct-border-hairline)",
} satisfies CSSProperties;

const seededScopesStyle = {
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-xs)",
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
