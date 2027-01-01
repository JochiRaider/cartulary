import type { GridCellAnchor, GridHandle } from "@cartulary/grid-adapter";
import {
  gridGroupRowTestId,
  timelineMutationSubstrateReadyTestId,
} from "@cartulary/ui-contracts";
import { requireViewContract } from "@cartulary/view-contracts";
import {
  type MouseEvent,
  useCallback,
  useLayoutEffect,
  useMemo,
  useSyncExternalStore,
} from "react";
import { sheetRefKey } from "../../../shared/sheetRef";
import { WorkbookParkedGridDrafts } from "../../components/WorkbookParkedGridDrafts";
import { WorkbookRowGutterContent } from "../../components/WorkbookPresenceMarkers";
import { useWorkbookSemanticGridFocus } from "../../hooks/useWorkbookSemanticGridFocus";
import { useWorkbookColumnSizingBinding } from "../../layout/useWorkbookColumnSizingBinding";
import {
  applyWorkbookLayoutToColumns,
  workbookFrozenDataColumnPrefix,
} from "../../layout/workbookColumnLayout";
import {
  type WorkbookQueryLoadState,
  workbookGridDataState,
} from "../../models/workbookGridState";
import { workbookInspectorStateIsOpen } from "../../models/workbookInspectorModel";
import { timelineViewSchemaId } from "../../models/workbookSurfaceRegistry";
import { useWorkbookQueryRestart } from "../../query/WorkbookQueryBrowsingContext";
import { DraftRowCreateButton } from "../components/TimelineDraftRowActions";
import { useTimelineWorkbookRenderers } from "../components/TimelineWorkbookRenderers";
import {
  timelineGridShellStyle,
  timelineRowGutterWidth,
} from "../components/TimelineWorkbookStyles";
import type { TimelineWorkbookCompositionResult } from "../composition/useTimelineWorkbookComposition";
import type { TimelineEditorDraftRegistry } from "../editing/useTimelineEditorDraftRegistry";
import type { TimelineDiscardUnsavedWrite } from "../models/timelineControllerPorts";
import { timelineRelationshipLabel } from "../models/timelineFieldRegistry";
import { timelineGroupLabel } from "../models/timelineLayoutPolicy";
import type { WorkbookRow } from "../models/timelineRowModel";
import { buildTimelineGridRows } from "../models/timelineRowsModel";
import type { TimelineWorkbookSurfaceRuntime } from "../models/timelineWorkbookSurfaceRuntime";
import { useTimelineInspectorPresentation } from "./useTimelineInspectorPresentation";

const timelineContract = requireViewContract(timelineViewSchemaId);
const timelineInspectorConfig = timelineContract.inspectorConfig;

export type TimelineWorkbookPresentationRuntime = {
  readonly currentIncidentRole: TimelineWorkbookSurfaceRuntime["incident"]["currentRole"];
  readonly gridEntryFocus: TimelineWorkbookSurfaceRuntime["gridEntryFocus"];
  readonly entities: Pick<
    TimelineWorkbookSurfaceRuntime["entities"],
    "hosts" | "identities" | "index"
  >;
  readonly layout: TimelineWorkbookSurfaceRuntime["layout"];
  readonly onActivateConflict: TimelineWorkbookSurfaceRuntime["onActivateConflict"];
  readonly queryControls: Pick<
    TimelineWorkbookSurfaceRuntime["query"],
    "viewBarWorkingSet"
  >;
  /** An authority suspension conceals the rows; they return in place. */
  readonly rowsConcealed: boolean;
};

export function useTimelineWorkbookPresentation({
  composition,
  runtime,
}: {
  readonly composition: TimelineWorkbookCompositionResult["presentation"];
  readonly runtime: TimelineWorkbookPresentationRuntime;
}) {
  const { foundation, grid, inspector, interaction, mutation, workflow, find } =
    composition;
  const {
    currentIncidentRole,
    gridEntryFocus,
    entities,
    layout,
    onActivateConflict,
    queryControls,
    rowsConcealed,
  } = runtime;
  const { viewBarWorkingSet } = queryControls;
  const { index: entityIndex } = entities;
  const {
    commands: {
      onColumnReorder: handleColumnReorder,
      onColumnSizingIntent: handleColumnSizingIntent,
    },
    snapshot: {
      chromeMode,
      density,
      incidentClosed,
      interactionMode,
      showStatusPresence,
      state: layoutState,
    },
  } = layout;
  const {
    initialLoadGenerationKey,
    lifecycle: {
      isInitialLoading,
      isRefreshing,
      loadAccessLost,
      loadError,
      refreshError,
      operationError,
    },
  } = foundation.snapshot;
  const { handleQuerySortChange, setQueryState } = foundation.commands.query;
  const { queryState: requestedQueryState } = foundation.snapshot.query;
  const queryState =
    mutation.commands.query.browser?.presentationQuery(requestedQueryState) ??
    requestedQueryState;
  const browser = mutation.commands.query.browser;
  const rows = foundation.snapshot.rows;
  const fileOwner = composition.fileOwner;
  const editorDraftRegistry = foundation.refs.editorDraftRegistry;
  const currentRows = foundation.refs.rows;
  const readCurrentRow = useCallback(
    (row: WorkbookRow) =>
      currentRows.current.find((candidate) => candidate.key === row.key) ?? row,
    [currentRows],
  );
  const gridShellRef = grid.refs.gridShell;
  const timelineGridShellWidth = grid.snapshot.gridShellWidth;
  const { workbookFocusAnchor } = grid.snapshot;
  const updateTimelineSurfaceFocusAnchor =
    grid.commands.updateTimelineSurfaceFocusAnchor;

  const {
    activateConflictCell,
    commitScalarGridEdit,
    discardScalarGridEdit,
    discardUnsavedWrite,
    handleBlur,
    handleCollectionKeyDown,
    handleKeyDown,
    queueCollectionSave,
  } = interaction.commands.editor;
  const {
    clipboardPaste: timelineClipboardPaste,
    focusDraftRow,
    handleCreateBlankDraftRow,
    handleFillCells,
    handleClearCells,
    handleWorkAreaKeyDown: handleTimelineWorkAreaKeyDown,
  } = interaction.commands.grid;
  const timelineBulkSelection = interaction.snapshot.bulk.gridSelection;
  const {
    inspectorMessage,
    inspectorMentions,
    selectedMention,
    selectedRow,
    selectedRowConcealed,
    selectedRowId,
  } = inspector.snapshot.selection;
  const setInspectorMessage = inspector.commands.publishFeedback;
  const setIsInspectorOpen = inspector.commands.setOpen;
  const isInspectorOpen = workbookInspectorStateIsOpen(
    inspector.snapshot.lifecycle,
  );
  const {
    currentHistoryDeleted,
    currentHistoryRecordId,
    inspectorHistorySubject,
    rowHistory,
  } = inspector.snapshot.history;
  const { cancelRowHistoryPendingAction } = inspector.commands.history;
  const createRelatedWorkflow = workflow.snapshot.createRelatedWorkflow;
  const indicatorInspectorHandler = workflow.snapshot.indicatorHandler;
  const { handleFeatureAction: handleInspectorFeatureAction } =
    workflow.commands.feature;

  const closeInspector = workflow.commands.closeInspector;

  const { cellWriteState, conflictQueue, getCellState } =
    mutation.snapshot.conflict;
  const findCellMatch = find.cellMatch;
  const getFindCellState = useCallback(
    (input: { recordId: string; fieldKey: string }) => ({
      ...getCellState(input),
      findMatch: findCellMatch({
        surface: { kind: "view_schema", viewSchemaId: timelineViewSchemaId },
        rowIdentity: { kind: "core_record", recordId: input.recordId },
        fieldKey: input.fieldKey,
      }),
    }),
    [getCellState, findCellMatch],
  );

  const { loadRows } = mutation.commands.query;
  const presence = mutation.snapshot.collaboration.presence.header;
  const { editingPresenceForCell, presenceForRow } = mutation.snapshot.presence;
  const { publishEditModePresence: handleEditModePresence } =
    mutation.commands.presence;
  const rowContextMenu = workflow.snapshot.rowMenu;
  const { handleTimelineGridContextMenu, handleTimelineGridPointerDown } =
    workflow.commands.rowMenu;
  const {
    handleInspectCollection,
    handleSelectMention,
    handleSelectRow,
    openInspectorForRow,
    requestRowPanelFocus,
  } = workflow.commands.rowInteractions;
  const captureActions = composition.captureActions;
  const {
    confirmRowHistoryPendingAction,
    openRowHistory,
    previewRowHistoryDeleteRestore,
    previewRowHistoryRollback,
    historyBrowsingControls,
  } = workflow.commands.history;
  const {
    handleUndoAutoResolutionNotice,
    handleRetryUndoAutoResolutionNotice,
    retryingUndoKey,
  } = workflow.commands.mentions;
  const handleTimelineEvidenceFiles = workflow.commands.evidence;

  const readOnly = interactionMode.kind === "read_only";
  const { renderTimelineCollectionInput, timelineColumns } =
    useTimelineWorkbookRenderers({
      activateConflictCell,
      elementRegistry: inspector.ports.elements,
      handleInspectCollection,
      commitScalarGridEdit,
      discardScalarGridEdit,
      cellWriteState,
      conflictQueue,
      editorDraftRegistry,
      editingPresenceForCell,
      entityIndex,
      gridShellWidth: timelineGridShellWidth,
      handleBlur,
      handleCollectionKeyDown,
      handleEditModePresence,
      handleKeyDown,
      handleSelectRow,
      queueCollectionSave,
      readOnly,
      tagRemovalOwner: composition.inspectorDetails,
      readCurrentRow,
      rowGutterWidth: timelineRowGutterWidth,
      timelineContract,
      updateTimelineSurfaceFocusAnchor,
    });
  useWorkbookColumnSizingBinding({
    columns: timelineColumns,
    commands: layout.commands,
    gridHandleRef: grid.refs.gridHandle,
  });
  const visibleTimelineColumns = useMemo(
    () =>
      applyWorkbookLayoutToColumns(
        timelineContract,
        timelineColumns,
        layoutState,
      ),
    [layoutState, timelineColumns],
  );
  useLayoutEffect(() => {
    grid.commands.registerVisibleColumns(visibleTimelineColumns);
  }, [grid.commands, visibleTimelineColumns]);

  const timelineRowGutter = useMemo(
    () => ({
      label: "",
      width: timelineRowGutterWidth,
      minWidth: timelineRowGutterWidth,
    }),
    [],
  );
  const timelineGrid = useMemo(
    () =>
      buildTimelineGridRows({
        presenceForRow,
        renderDraftGutterContent: (row) => (
          <DraftRowCreateButton
            row={row}
            onCreate={handleCreateBlankDraftRow}
            onFilesSelected={handleTimelineEvidenceFiles}
          />
        ),
        renderSavedGutterContent: ({ ordinal, presences, recordId }) => (
          <>
            <WorkbookRowGutterContent
              ordinal={ordinal}
              presences={presences}
              recordId={recordId}
            />
            {isInspectorOpen && !selectedRowConcealed ? (
              <span aria-hidden="true" data-timeline-inspector-marker />
            ) : null}
          </>
        ),
        rows,
      }),
    [
      handleCreateBlankDraftRow,
      handleTimelineEvidenceFiles,
      isInspectorOpen,
      presenceForRow,
      rows,
      selectedRowConcealed,
    ],
  );
  const timelineGridRows = timelineGrid.recordRows;
  const timelineDraftRow = timelineGrid.draftRow;
  const getTimelineGroupLabel = useCallback(
    (row: WorkbookRow, fieldKey: string) => timelineGroupLabel(row, fieldKey),
    [],
  );
  const getTimelineGroupRowTestId = useCallback(
    (fieldKey: string, value: string) =>
      gridGroupRowTestId(timelineViewSchemaId, fieldKey, value),
    [],
  );

  const timelineInspector = useTimelineInspectorPresentation({
    currentHistoryDeleted,
    currentHistoryRecordId,
    isOpen: isInspectorOpen,
    model: {
      collectionReadOnlyReason: !readOnly
        ? null
        : incidentClosed
          ? "This incident is closed. Mentions and tags are read-only."
          : "Mentions and tags are read-only with your current role.",
      concealed: selectedRowConcealed,
      currentHistoryDeleted,
      currentIncidentRole,
      elementRegistry: inspector.ports.elements,
      incidentClosed,
      currentHistoryRecordId,
      entityIndex,
      getRelationshipLabel: timelineRelationshipLabel,
      indicatorInspectorHandler,
      inspectorConfig: timelineInspectorConfig,
      inspectorMentions,
      inspectorMessage,
      loadRows,
      onClose: closeInspector,
      mentionActions: workflow.commands.mentions,
      captureEditor: captureActions.editor,
      captureResult: captureActions.result,
      additionalDisabledReasons: captureActions.additionalDisabledReasons,
      onFeatureAction: (
        capability: Parameters<typeof handleInspectorFeatureAction>[0],
      ) => {
        if (capability.kind === "timeline_capture")
          captureActions.activate(
            capability.featureGroup.featureGroupKey === "timeline.mark_reviewed"
              ? "mark-reviewed"
              : "supersede",
          );
        else handleInspectorFeatureAction(capability);
      },
      onSelectMention: handleSelectMention,
      onSetInspectorMessage: setInspectorMessage,
      selectedMention,
      selectedRow,
      observationSource: composition.observationSource,
    },
    sections: {
      cancelRowHistoryPendingAction,
      canMutateHistory:
        !incidentClosed &&
        currentIncidentRole !== null &&
        currentIncidentRole !== "viewer",
      confirmRowHistoryPendingAction,
      createRelatedWorkflow,
      handleTimelineEvidenceFiles,
      inspectorHistorySubject,
      openRowHistory,
      previewRowHistoryDeleteRestore,
      previewRowHistoryRollback,
      historyBrowsingControls,
      renderTimelineCollectionInput,
      detailsOwner: composition.inspectorDetails,
      rowHistory,
      linkedEvidenceReview: composition.linkedEvidenceReview,
      elementRegistry: inspector.ports.elements,
    },
  });

  const timelineLoadState: WorkbookQueryLoadState = isInitialLoading
    ? { generationKey: initialLoadGenerationKey, kind: "initial_loading" }
    : loadError !== null
      ? loadAccessLost
        ? { kind: "permission_denied", message: loadError }
        : { kind: "unavailable", message: loadError }
      : isRefreshing
        ? { kind: "refreshing" }
        : refreshError !== null
          ? { kind: "stale_error", message: refreshError }
          : { kind: "ready" };
  const handleClearFilters = useCallback(() => {
    setQueryState((current) => {
      const intent = browser?.canonicalIntent(current) ?? current;
      return intent.filters.length === 0 ? intent : { ...intent, filters: [] };
    });
  }, [browser, setQueryState]);
  const restartQuery = useWorkbookQueryRestart(timelineViewSchemaId);
  const handleRetry = useCallback(() => {
    void restartQuery();
  }, [restartQuery]);
  const timelineDataState = workbookGridDataState({
    emptyAction:
      interactionMode.kind === "editable"
        ? { label: "Add row", onInvoke: focusDraftRow }
        : undefined,
    emptyMessage: "No Timeline records have been added.",
    loadState: timelineLoadState,
    onClearFilters: handleClearFilters,
    onRetry: handleRetry,
    queryState,
    rowCount: timelineGridRows.length,
    surfaceLabel: timelineContract.title,
  });
  const timelineDraftFieldKeys = useMemo(
    () =>
      timelineDraftRow === undefined
        ? []
        : visibleTimelineColumns
            .filter((column) => column.renderDraftCell !== undefined)
            .map((column) => column.fieldKey),
    [timelineDraftRow, visibleTimelineColumns],
  );
  const registerTimelineGridHandle = useWorkbookSemanticGridFocus({
    onNavigateRecord: handleSelectRow,
    dataRows: timelineGridRows,
    dataState: timelineDataState,
    draftFieldKeys: timelineDraftFieldKeys,
    focusOwner: gridEntryFocus,
    gridHandleRef: grid.refs.gridHandle,
    visibleColumns: visibleTimelineColumns,
    viewSchemaId: timelineViewSchemaId,
  });
  const registerFindGrid = useCallback(
    (handle: GridHandle | null) => {
      registerTimelineGridHandle(handle);
      find.bindGrid(handle);
    },
    [registerTimelineGridHandle, find.bindGrid],
  );
  const handleActiveCellChange = useCallback(
    (anchor: GridCellAnchor | null) => {
      mutation.commands.presence.publishFocusedPresence(
        anchor?.rowIdentity.kind === "core_record"
          ? anchor.rowIdentity.recordId
          : null,
        anchor?.fieldKey ?? null,
      );
      updateTimelineSurfaceFocusAnchor(
        anchor?.rowIdentity.kind === "core_record"
          ? anchor.rowIdentity.recordId
          : null,
        anchor?.fieldKey ?? "",
      );
    },
    [
      updateTimelineSurfaceFocusAnchor,
      mutation.commands.presence.publishFocusedPresence,
    ],
  );
  // Every row-menu item opens the Inspector at a panel. The chosen item is gone
  // once it is open, so focus moves to that panel, and the Inspector is
  // invoked from the cell the menu was opened on.
  const focusInspectorFromRowMenu = (
    recordId: string,
    panel: "details" | "history",
  ) => {
    requestRowPanelFocus(recordId, panel);
    if (rowContextMenu)
      inspector.ports.inspectorReturn.invoked({ cell: rowContextMenu.anchor });
  };
  // Both capture actions live in History. One that cannot start dismisses the
  // menu to its invoking cell like any other dismissal.
  const startCaptureFromRowMenu = (
    rowKey: string,
    action: "mark-reviewed" | "supersede",
  ) => {
    const recordId = rowContextMenu?.row?.recordId;
    if (recordId && captureActions.start(rowKey, action))
      focusInspectorFromRowMenu(recordId, "history");
    else rowContextMenu?.onRestoreFocus();
  };
  const handleInspectorToggle = useCallback(() => {
    setIsInspectorOpen(true);
  }, [setIsInspectorOpen]);

  return {
    grid: {
      operationFeedback:
        !loadAccessLost && currentIncidentRole && operationError ? (
          <div
            role="alert"
            aria-label="Timeline operation feedback"
            style={{ padding: "var(--ct-spacing-xs) var(--ct-spacing-sm)" }}
          >
            {operationError.message}
          </div>
        ) : null,
      parkedDrafts:
        !loadAccessLost && currentIncidentRole ? (
          <TimelineParkedGridDrafts
            registry={editorDraftRegistry}
            discardUnsavedWrite={discardUnsavedWrite}
            canEdit={interactionMode.kind === "editable" && !incidentClosed}
            rows={rows}
            fieldKeys={visibleTimelineColumns.map((column) => column.fieldKey)}
            focusScopeKey={sheetRefKey(mutation.sheetRef)}
            gridHandleRef={grid.refs.gridHandle}
          />
        ) : null,
      fileOwner: !loadAccessLost && currentIncidentRole ? fileOwner : undefined,
      onFilesSelected: handleTimelineEvidenceFiles,
      onFileAdmission: fileOwner.reportAdmission,
      fileEditorRegistry: editorDraftRegistry,
      activeRecordId: selectedRowId,
      bulkSelection: timelineBulkSelection,
      clipboardPaste: timelineClipboardPaste,
      cellRangeScopeKey: mutation.snapshot.cellRangeScopeKey,
      columns: visibleTimelineColumns,
      frozenDataColumnPrefix: workbookFrozenDataColumnPrefix(layoutState),
      dataState: timelineDataState,
      density,
      getCellState: getFindCellState,
      getGroupLabel: getTimelineGroupLabel,
      getGroupRowTestId: getTimelineGroupRowTestId,
      groupBy: queryState.groupBy,
      interactionMode,
      onActiveCellChange: handleActiveCellChange,
      onColumnReorder: handleColumnReorder,
      onColumnSizingIntent: handleColumnSizingIntent,
      onFillCells: handleFillCells,
      onClearCells: handleClearCells,
      onSelectRecord: handleSelectRow,
      onSortChange: handleQuerySortChange,
      ref: registerFindGrid,
      rowGutter: timelineRowGutter,
      rows,
      rowsConcealed,
      shellRef: gridShellRef,
      sort: queryState.sort,
      style: timelineGridShellStyle,
      timelineDraftRow,
      timelineGridRows,
    },
    inspector: timelineInspector,
    layout: {
      chromeMode,
      onRequestInspectorClose: closeInspector,
      onRequestPreviewClose:
        composition.linkedEvidenceReview.access.closePreview,
      inspectorReturn: inspector.ports.inspectorReturn,
      onWorkAreaContextMenu: handleTimelineGridContextMenu,
      onWorkAreaPointerDown: handleTimelineGridPointerDown,
      onWorkAreaKeyDown: handleTimelineWorkAreaKeyDown,
      testId: timelineMutationSubstrateReadyTestId(),
      viewSchemaId: timelineViewSchemaId,
      workAreaAriaLabel: "Timeline row interaction layer",
    },
    overlays: {
      evidencePreview: composition.linkedEvidenceReview.access.overlay,
      contextMenu:
        rowContextMenu === null
          ? null
          : {
              ...rowContextMenu,
              reviewDisabledReason: captureActions.reason(
                rowContextMenu.row,
                "mark-reviewed",
              ),
              supersedeDisabledReason: captureActions.reason(
                rowContextMenu.row,
                "supersede",
              ),
              onInspectRow: (recordId: string) => {
                openInspectorForRow(recordId);
                focusInspectorFromRowMenu(recordId, "details");
              },
              onMarkReviewed: (rowKey: string) => {
                startCaptureFromRowMenu(rowKey, "mark-reviewed");
              },
              onOpenHistory: (recordId: string) => {
                openRowHistory(recordId);
                focusInspectorFromRowMenu(recordId, "history");
              },
              onSupersede: (rowKey: string) => {
                startCaptureFromRowMenu(rowKey, "supersede");
              },
            },
    },
    notices: {
      owner: workflow.commands.mentions.owner,
      entityIndex,
      density,
      reviewFeedback: workflow.commands.mentions.reviewFeedback,
      onReviewAutoResolution: (
        notice: import("../actions/WorkbookTimelineMentionOperationOwner").AutoResolutionDisclosure,
      ) => {
        workflow.commands.mentions.startDisclosureReview(
          notice,
          handleSelectMention,
        );
      },
      onUndoAutoResolution: handleUndoAutoResolutionNotice,
      onRetryUndoAutoResolution: handleRetryUndoAutoResolutionNotice,
      retryingUndoKey,
    },
    status: {
      presence,
      onActivateConflict,
      source: mutation.statusSource,
      sheetRef: mutation.sheetRef,
      chromeMode,
      showPresence: showStatusPresence,
      workbookFocusAnchor,
    },
    bulkTag: interaction.ports.bulkTag,
    viewBar: {
      find: find.control,
      clearContents: {
        run: (event: MouseEvent<HTMLButtonElement>) =>
          handleClearCells(
            grid.refs.gridHandle.current?.captureClearIntent?.(
              event.nativeEvent,
            ) ?? null,
          ),
        unavailable:
          interactionMode.kind === "read_only" ? interactionMode.label : null,
      },
      addRowDisabled: interactionMode.kind === "read_only",
      chromeMode,
      workingSet: viewBarWorkingSet,
      onAddRow: focusDraftRow,
      onInspectorOpen: handleInspectorToggle,
      surface: timelineViewSchemaId,
    },
  };
}

export type TimelineWorkbookPresentationModel = ReturnType<
  typeof useTimelineWorkbookPresentation
>;

function TimelineParkedGridDrafts({
  registry,
  discardUnsavedWrite,
  canEdit,
  rows,
  fieldKeys,
  focusScopeKey,
  gridHandleRef,
}: {
  registry: TimelineEditorDraftRegistry;
  discardUnsavedWrite: TimelineDiscardUnsavedWrite;
  canEdit: boolean;
  rows: readonly WorkbookRow[];
  fieldKeys: readonly string[];
  focusScopeKey: string;
  gridHandleRef: { current: GridHandle | null };
}) {
  useSyncExternalStore(registry.subscribe, registry.getSnapshot);
  return (
    <WorkbookParkedGridDrafts
      focusScopeKey={focusScopeKey}
      gridHandleRef={gridHandleRef}
      drafts={registry.retainedGridDrafts().flatMap((draft) => {
        const reason = !canEdit
          ? "Editing is unavailable."
          : !rows.some((row) => row.key === draft.rowKey)
            ? "Original row is outside this result."
            : !fieldKeys.includes(draft.fieldKey)
              ? "Original field is unavailable."
              : null;
        return reason
          ? [
              {
                ...draft,
                recordId: draft.rowKey,
                label:
                  timelineContract.fieldMap[draft.fieldKey]?.label ??
                  draft.fieldKey,
                reason,
                // Discards the cell's edit as its editor does.
                discard: () => {
                  draft.discard();
                  discardUnsavedWrite(draft.rowKey, draft.fieldKey);
                },
              },
            ]
          : [];
      })}
    />
  );
}
