import { useMemo, useRef } from "react";
import { workbookInspectorStateIsOpen } from "../../models/workbookInspectorModel";
import { authorityDenialReport } from "../../mutations/workbookMutationAuthority";
import { workbookRowIsAdmissible } from "../../query/workbookRowObservation";
import { useTimelineCaptureActions } from "../actions/useTimelineCaptureActions";
import { useTimelineEvidenceMetadata } from "../hooks/useTimelineEvidenceMetadata";
import { useTimelineFindSource } from "../hooks/useTimelineFindSource";
import { useTimelineLinkedEvidenceReview } from "../hooks/useTimelineLinkedEvidenceReview";
import { useTimelineObservationSource } from "../hooks/useTimelineObservationSource";
import { useTimelineSourceWriteCoordination } from "../hooks/useTimelineSourceWriteCoordination";
import type { TimelineViewportContinuityScope } from "../hooks/useTimelineViewportContinuityController";
import type { TimelineWorkbookSurfaceRuntime } from "../models/timelineWorkbookSurfaceRuntime";
import { useTimelineGridEnvironment } from "./useTimelineGridEnvironment";
import { useTimelineInspectorStateComposition } from "./useTimelineInspectorStateComposition";
import { useTimelineInspectorWorkflowComposition } from "./useTimelineInspectorWorkflowComposition";
import { useTimelineInteractionComposition } from "./useTimelineInteractionComposition";
import { useTimelineMutationComposition } from "./useTimelineMutationComposition";
import { useTimelineSurfaceFoundation } from "./useTimelineSurfaceFoundation";

export function useTimelineWorkbookComposition({
  runtime,
}: {
  readonly runtime: TimelineWorkbookSurfaceRuntime;
}) {
  const foundation = useTimelineSurfaceFoundation({
    apiBase: runtime.incident.apiBase,
    clipboardPaste: runtime.clipboardPaste,
    incidentId: runtime.incident.id,
    mutationCommands: runtime.mutationCommands,
    mutationRuntime: runtime.mutationRuntime,
    query: runtime.query,
  });
  const continuityScopeSnapshot = useRef(() => ({ key: "", readable: false }));
  const continuityScope = useMemo<TimelineViewportContinuityScope>(
    () => ({
      getSnapshot: () => continuityScopeSnapshot.current(),
      subscribe: (listener) => {
        const collaboration =
          runtime.collaborationProjection.subscribe(listener);
        const mutations =
          runtime.mutationRuntime.statusSource.subscribe(listener);
        return () => {
          collaboration();
          mutations();
        };
      },
    }),
    [runtime.collaborationProjection, runtime.mutationRuntime],
  );
  const grid = useTimelineGridEnvironment({
    continuityScope,
    continuityResetKey: runtime.incident.continuityResetKey,
    editorDraftRegistry: foundation.refs.editorDraftRegistry,
    rowsRef: foundation.refs.rows,
  });
  const inspector = useTimelineInspectorStateComposition({
    committedRecords: foundation.ports.committedRows,
    continuity: grid.ports.continuity,
    currentIncidentRole: runtime.incident.currentRole,
    dismissedMentionsByRow: foundation.snapshot.mentions.dismissedMentionsByRow,
    observedMentions: foundation.snapshot.mentions.observedMentions,
    inspectorResetKey: runtime.incident.inspectorResetKey,
    readScope:
      runtime.mutationRuntime.recordReadScope?.actorId ===
      runtime.incident.currentUserId
        ? runtime.mutationRuntime.recordReadScope
        : null,
    suspended: runtime.mutationRuntime.isAuthoritySuspended(),
    rows: foundation.snapshot.rows,
    selectedMentionRef: foundation.snapshot.mentions.selectedMentionRef,
    workbookFocusAnchorRef: grid.refs.workbookFocusAnchor,
  });
  const mutation = useTimelineMutationComposition({
    collaborationProjection: runtime.collaborationProjection,
    foundation: {
      committedRows: foundation.ports.committedRows,
      editorDraftRegistry: foundation.refs.editorDraftRegistry,
      loadAccessLost: foundation.snapshot.lifecycle.loadAccessLost,
      nextDraftIndex: foundation.commands.rows.allocateDraftIndex,
      pendingSavesRefs: foundation.refs.pendingSaves,
      recordWorkbookTiming: foundation.commands.recordTiming,
      rowStoreCommands: foundation.commands.rows,
      rowsRef: foundation.refs.rows,
      setInitialLoadGenerationKey:
        foundation.commands.lifecycle.setInitialLoadGenerationKey,
      setIsInitialLoading: foundation.commands.lifecycle.setIsInitialLoading,
      setIsRefreshing: foundation.commands.lifecycle.setIsRefreshing,
      setLoadAccessLost: foundation.commands.lifecycle.setLoadAccessLost,
      setLoadError: foundation.commands.lifecycle.setLoadError,
      setRefreshError: foundation.commands.lifecycle.setRefreshError,
      setMutationError: foundation.commands.lifecycle.setMutationError,
    },
    grid: {
      advanceViewportContinuity:
        grid.commands.viewportContinuity.advanceViewportContinuity,
      beginViewportContinuity:
        grid.commands.viewportContinuity.beginViewportContinuity,
      clearViewportContinuity:
        grid.commands.viewportContinuity.clearViewportContinuity,
      completeAcceptedViewportContinuity:
        grid.commands.viewportContinuity.completeAcceptedViewportContinuity,
      editorPort: grid.ports.mutationEditor,
      failViewportContinuity:
        grid.commands.viewportContinuity.failViewportContinuity,
      viewportContinuityCurrent:
        grid.commands.viewportContinuity.viewportContinuityCurrent,
      viewportContinuityRequest: grid.snapshot.viewportContinuityRequest,
    },
    incident: {
      continuityResetKey: runtime.incident.continuityResetKey,
      id: runtime.incident.id,
      reloadToken: runtime.incident.reloadToken,
      sheetRef: runtime.incident.sheetRef,
    },
    inspector: {
      selectedRowId: inspector.snapshot.selection.selectedRowId,
      selectRow: inspector.commands.selectRow,
    },
    mutationCommands: runtime.mutationCommands,
    mutationRuntime: runtime.mutationRuntime,
    authority: runtime.authority,
    query: {
      queryState: foundation.snapshot.query.queryState,
      viewQuery: runtime.query.viewQuery,
    },
  });
  continuityScopeSnapshot.current = () => ({
    key: JSON.stringify([
      mutation.snapshot.cellRangeScopeKey,
      runtime.incident.currentRole,
      runtime.mutationRuntime.authorizationEpoch,
      runtime.layout.snapshot.incidentClosed,
    ]),
    readable:
      runtime.collaborationProjection.getReadAuthorization() &&
      !!runtime.incident.currentRole &&
      !foundation.snapshot.lifecycle.loadAccessLost,
  });
  const workflow = useTimelineInspectorWorkflowComposition({
    rowMenuScopeKey: JSON.stringify([
      mutation.snapshot.cellRangeScopeKey,
      runtime.incident.currentRole,
      runtime.mutationRuntime.authorizationEpoch,
      runtime.layout.snapshot.incidentClosed,
    ]),
    mentionOwner: foundation.ports.mentionOwner,
    mentionCandidates: foundation.ports.mentionCandidates,
    earlierSaves: foundation.refs.pendingSaves.saveQueueRef,
    retainedRecords: foundation.ports.retainedRecords,
    activeSheetRef: mutation.ports.activeSheetRef,
    foundation: {
      currentCommittedRow:
        foundation.ports.committedRows.currentCommittedTimelineRow,
      acceptDisclosureSource:
        foundation.ports.committedRows.acceptCommittedTimelineRow,
      evidenceAttachmentPort: foundation.ports.evidenceAttachment,
      loadAccessLost: foundation.snapshot.lifecycle.loadAccessLost,
      selectedTargetId: foundation.snapshot.mentions.selectedResolveTargetId,
      rows: foundation.snapshot.rows,
      rowsRef: foundation.refs.rows,
      selectedMentionRef: foundation.snapshot.mentions.selectedMentionRef,
      setSelectedMentionRef: foundation.commands.mentions.setSelectedMentionRef,
      setSelectedResolveTargetId:
        foundation.commands.mentions.setSelectedResolveTargetId,
    },
    grid: {
      gridHandleRef: grid.refs.gridHandle,
      gridShellRef: grid.refs.gridShell,
      focusContinuity: grid.commands.viewportContinuity,

      restoreTimelineFocusAnchor:
        grid.commands.anchors.restoreTimelineFocusAnchor,

      workbookFocusAnchorRef: grid.refs.workbookFocusAnchor,
    },
    incident: {
      continuityResetKey: runtime.incident.continuityResetKey,
      currentRole: runtime.incident.currentRole,
      currentUserId: runtime.incident.currentUserId,
      incidentPort: runtime.incident.incidentPort,
      inspectorResetKey: runtime.incident.inspectorResetKey,
    },
    inspector: {
      elementRegistry: inspector.ports.elements,
      history: {
        commands: inspector.commands.history,
        snapshot: inspector.snapshot.history,
      },
      lifecycle: inspector.snapshot.lifecycle,
      publishFeedback: inspector.commands.publishFeedback,
      selectRow: inspector.commands.selectRow,
      selection: inspector.snapshot.selection,
      setOpen: inspector.commands.setOpen,
    },
    mutation: {
      activeConflict: mutation.snapshot.conflict.activeConflict,
      commands: {
        acceptTimelineRecordVersion:
          mutation.commands.save.acceptTimelineRecordVersion,
        enqueueOrderedRead: mutation.commands.save.enqueueOrderedRead,
      },
      loadRows: mutation.commands.query.loadRows,
      publishViewingPresence: mutation.commands.presence.publishViewingPresence,
      waitForCommittedRecordIdle: mutation.ports.waitForCommittedRecordIdle,
    },
  });
  const evidenceContext = {
    rowsRef: foundation.refs.rows,
    selectedRowId: inspector.snapshot.selection.selectedRowId,
    inspectorOpen: workbookInspectorStateIsOpen(inspector.snapshot.lifecycle),
    readScope:
      runtime.mutationRuntime.recordReadScope?.actorId ===
      runtime.incident.currentUserId
        ? runtime.mutationRuntime.recordReadScope
        : null,
    canRead:
      runtime.collaborationProjection.getReadAuthorization() &&
      !!runtime.incident.currentRole &&
      !foundation.snapshot.lifecycle.loadAccessLost,
    scopeKey: JSON.stringify([
      runtime.incident.continuityResetKey,
      runtime.incident.inspectorResetKey,
      runtime.mutationRuntime.authorizationEpoch,
      runtime.mutationRuntime.recordReadScope,
      runtime.incident.currentRole,
    ]),
    elementRegistry: inspector.ports.elements,
    // Evidence reads dispatch inside their hooks, which keep the latest
    // callback; a denial reports under the revision of this render's scope.
    onAccessFailure: authorityDenialReport(runtime.authority),
    onRestoreGridFocus: (recordId: string) => {
      const anchor = grid.refs.workbookFocusAnchor.current;
      if (anchor?.recordId === recordId)
        void grid.commands.anchors.restoreTimelineFocusAnchor(anchor);
    },
  };
  const linkedEvidenceReview = {
    ...useTimelineLinkedEvidenceReview({
      ...evidenceContext,
      port: runtime.evidenceAccess,
    }),
    metadata: useTimelineEvidenceMetadata({
      ...evidenceContext,
      port: runtime.evidenceMetadata,
      row:
        foundation.snapshot.rows.find(
          (row) => row.recordId === evidenceContext.selectedRowId,
        ) ?? null,
    }),
  };
  const interaction = useTimelineInteractionComposition({
    foundation: {
      editorDraftRegistry: foundation.refs.editorDraftRegistry,
      bulkTagPort: foundation.ports.bulkTag,
      bulkTagAuthoring: foundation.ports.bulkTagAuthoring,
      bulkTagReadiness: foundation.ports.bulkTagReadiness,
      clipboardPastePort: foundation.ports.clipboardPaste,
      pendingSavesRefs: foundation.refs.pendingSaves,
      recordTiming: foundation.commands.recordTiming,
      rows: foundation.snapshot.rows,
      rowsRef: foundation.refs.rows,
      setOperationError: foundation.commands.lifecycle.setOperationError,
      setSelectedMentionRef: foundation.commands.mentions.setSelectedMentionRef,
    },
    grid: {
      currentTimelineAnchorFor: grid.commands.anchors.currentTimelineAnchorFor,
      focusDraftRow: grid.commands.focusDraftRow,
      prepareTimelineCollectionNavigation:
        grid.commands.anchors.prepareTimelineCollectionNavigation,
      navigateTimelineDraftFocus:
        grid.commands.anchors.navigateTimelineDraftFocus,
      navigateTimelineFocusAnchor:
        grid.commands.anchors.navigateTimelineFocusAnchor,
      resolveTimelinePasteTargetResolution:
        grid.commands.anchors.resolveTimelinePasteTargetResolution,
      resolveTimelineDraftPasteTargetResolution:
        grid.commands.anchors.resolveTimelineDraftPasteTargetResolution,
      captureCreatedPasteReveal:
        grid.commands.anchors.captureCreatedPasteReveal,
      restoreTimelineFocusAnchor:
        grid.commands.anchors.restoreTimelineFocusAnchor,
      timelineAnchorColumnsRef: grid.refs.timelineAnchorColumns,
      updateTimelineSurfaceFocusAnchor:
        grid.commands.updateTimelineSurfaceFocusAnchor,
      workbookFocusAnchorRef: grid.refs.workbookFocusAnchor,
    },
    inspector: {
      clearRowHistory: inspector.commands.history.clearRowHistory,
      elementRegistry: inspector.ports.elements,
      publishFeedback: inspector.commands.publishFeedback,
      rowHistory: inspector.snapshot.history.rowHistory,
      selectedRowId: inspector.snapshot.selection.selectedRowId,
      selectRow: inspector.commands.selectRow,
      setOpen: inspector.commands.setOpen,
    },
    interactionMode: runtime.layout.snapshot.interactionMode,
    loadAccessLost: foundation.snapshot.lifecycle.loadAccessLost,
    mutation: {
      activateConflict: mutation.commands.save.activateConflict,
      captureCreatedBatchPresentation:
        mutation.commands.save.captureCreatedBatchPresentation,
      commitScalarGridEdit: mutation.commands.mutation.commitScalarGridEdit,
      discardRejectedCollectionEdit:
        mutation.commands.mutation.discardRejectedCollectionEdit,
      discardScalarGridEdit: mutation.commands.mutation.discardScalarGridEdit,
      mutationCommands: runtime.mutationCommands,
      queueCollectionSave: mutation.commands.mutation.queueCollectionSave,
      queueScalarSave: mutation.commands.mutation.queueScalarSave,
    },
    queryState: foundation.snapshot.query.queryState,
    role: runtime.incident.currentRole,
    onSpaceEvidence: linkedEvidenceReview.startSpace,
    workflow: {
      handleTimelineGridContextKeyDown:
        workflow.commands.rowMenu.handleTimelineGridContextKeyDown,
      timelineRowForEventTarget:
        workflow.commands.rowInteractions.timelineRowForEventTarget,
    },
  });

  useTimelineSourceWriteCoordination({
    committedRow: foundation.ports.committedRows.currentCommittedTimelineRow,
    owner: runtime.mutationRuntime.timelineFiles,
    rows: foundation.refs.rows,
    drafts: foundation.refs.editorDraftRegistry,
    available: !foundation.snapshot.lifecycle.loadAccessLost,
    waitForIdle: mutation.ports.waitForCommittedRecordIdle,
  });
  useTimelineSourceWriteCoordination({
    committedRow: foundation.ports.committedRows.currentCommittedTimelineRow,
    owner: runtime.mutationRuntime.anchoredEvidence,
    rows: foundation.refs.rows,
    drafts: foundation.refs.editorDraftRegistry,
    available: !foundation.snapshot.lifecycle.loadAccessLost,
    waitForIdle: mutation.ports.waitForCommittedRecordIdle,
  });
  useTimelineSourceWriteCoordination({
    committedRow: foundation.ports.committedRows.currentCommittedTimelineRow,
    owner: runtime.mutationRuntime.noteCreate,
    rows: foundation.refs.rows,
    drafts: foundation.refs.editorDraftRegistry,
    available: !foundation.snapshot.lifecycle.loadAccessLost,
    waitForIdle: mutation.ports.waitForCommittedRecordIdle,
  });
  useTimelineSourceWriteCoordination({
    committedRow: foundation.ports.committedRows.currentCommittedTimelineRow,
    owner: runtime.mutationRuntime.coordinationCreate,
    rows: foundation.refs.rows,
    drafts: foundation.refs.editorDraftRegistry,
    available: !foundation.snapshot.lifecycle.loadAccessLost,
    waitForIdle: mutation.ports.waitForCommittedRecordIdle,
  });
  const captureActions = useTimelineCaptureActions({
    runtime: runtime.mutationRuntime,
    selectedRow: inspector.snapshot.selection.selectedRow,
    selectedId: inspector.snapshot.selection.selectedRowId,
    isOpen: workbookInspectorStateIsOpen(inspector.snapshot.lifecycle),
    deleted:
      inspector.snapshot.selection.selectedRowWorkflowSubject?.kind !== "live",
    concealed: foundation.snapshot.lifecycle.loadAccessLost,
    originKey: runtime.incident.inspectorResetKey,
    rowsRef: foundation.refs.rows,
    records: foundation.ports.retainedRecords,
    pending: foundation.refs.pendingSaves,
    openHistory: workflow.commands.history.openRowHistory,
    focusHistory: (recordId) =>
      workflow.commands.rowInteractions.requestRowPanelFocus(
        recordId,
        "history",
      ),
    loadRows: mutation.commands.query.loadRows,
    acceptReceipt: (receipt, baseVersion) => {
      const data = receipt.data;
      mutation.commands.save.acceptTimelineActionResult({
        ...(receipt.observation ? { observation: receipt.observation } : {}),
        baseRowVersion: baseVersion,
        captureState: data.capture_state,
        changeSetId: data.change_set_id,
        incidentId: data.incident_id,
        reason: data.reason,
        recordId: data.record_id,
        replacementRecordId: data.replacement_record_id,
        rowVersion: data.row_version,
      });
      foundation.commands.rows.updateRows((rows) =>
        rows.map((row) =>
          row.recordId === data.record_id &&
          row.rawRow &&
          receipt.observation &&
          workbookRowIsAdmissible(
            row.rawRow,
            data.record_id,
            receipt.observation.scope,
          ) &&
          row.rowVersion === baseVersion
            ? {
                ...row,
                captureState: data.capture_state,
                rowVersion: data.row_version,
                rawRow: {
                  ...row.rawRow,
                  row_version: data.row_version,
                  observation: receipt.observation,
                  cells: {
                    ...row.rawRow.cells,
                    "timeline.capture_state": { value: data.capture_state },
                    "timeline.replacement_record_id": {
                      value: data.replacement_record_id,
                    },
                  },
                },
              }
            : row,
        ),
      );
    },
  });
  const observationSource = useTimelineObservationSource({
    runtime: runtime.mutationRuntime,
    selectedRow: inspector.snapshot.selection.selectedRow,
    available:
      workbookInspectorStateIsOpen(inspector.snapshot.lifecycle) &&
      workflow.snapshot.indicatorHandler?.action ===
        "indicator.observations.manage" &&
      inspector.snapshot.selection.selectedRowWorkflowSubject?.kind ===
        "live" &&
      !foundation.snapshot.lifecycle.loadAccessLost,
    rowsRef: foundation.refs.rows,
    drafts: foundation.refs.editorDraftRegistry,
    waitForIdle: mutation.ports.waitForCommittedRecordIdle,
  });
  const find = useTimelineFindSource({
    runtime,
    browser: mutation.commands.query.browser,
    rows: foundation.snapshot.rows,
    registry: foundation.refs.editorDraftRegistry,
    accessLost: foundation.snapshot.lifecycle.loadAccessLost,
    stale: foundation.snapshot.lifecycle.refreshError !== null,
    interruptViewportContinuity:
      grid.commands.viewportContinuity.interruptViewportContinuity,
    queueScalarSave: mutation.commands.mutation.queueScalarSave,
    queueCollectionSave: mutation.commands.mutation.queueCollectionSave,
  });
  const presentation = {
    linkedEvidenceReview,
    find,
    observationSource,
    captureActions,
    fileOwner: runtime.mutationRuntime.timelineFiles,
    inspectorDetails: {
      patches: runtime.mutationRuntime.explicitPatches,
      drafts: runtime.mutationRuntime.inspectorDrafts,
      sheetRef: runtime.incident.sheetRef,
      presentation: runtime.incident.continuityResetKey,
      accepted: mutation.commands.save.applyAcceptedRowMutation,
    },
    foundation: {
      commands: {
        query: foundation.commands.query,
      },
      refs: {
        editorDraftRegistry: foundation.refs.editorDraftRegistry,
        rows: foundation.refs.rows,
      },
      snapshot: {
        initialLoadGenerationKey: foundation.snapshot.initialLoadGenerationKey,
        lifecycle: foundation.snapshot.lifecycle,
        mentions: foundation.snapshot.mentions,
        query: foundation.snapshot.query,
        rows: foundation.snapshot.rows,
      },
    },
    grid: {
      commands: {
        registerVisibleColumns: grid.commands.registerVisibleColumns,
        updateTimelineSurfaceFocusAnchor:
          grid.commands.updateTimelineSurfaceFocusAnchor,
      },
      refs: {
        gridHandle: grid.refs.gridHandle,
        gridShell: grid.refs.gridShell,
      },
      snapshot: {
        gridShellWidth: grid.snapshot.gridShellWidth,
        workbookFocusAnchor: grid.snapshot.workbookFocusAnchor,
      },
    },
    inspector: {
      commands: {
        history: {
          cancelRowHistoryPendingAction:
            workflow.commands.history.cancelRowHistoryPendingAction,
        },
        publishFeedback: inspector.commands.publishFeedback,
        rememberInvokerReturnFocus:
          inspector.commands.rememberInvokerReturnFocus,
        setOpen: inspector.commands.setOpen,
      },
      ports: {
        elements: inspector.ports.elements,
        restoreFocus: inspector.ports.restoreFocus,
      },
      snapshot: inspector.snapshot,
    },
    interaction: {
      ports: interaction.ports,
      commands: interaction.commands,
      snapshot: interaction.snapshot,
    },
    mutation: {
      statusSource: runtime.mutationRuntime.statusSource,
      sheetRef: runtime.incident.sheetRef,
      commands: {
        presence: {
          publishEditModePresence:
            mutation.commands.presence.publishEditModePresence,
          publishFocusedPresence:
            mutation.commands.presence.publishFocusedPresence,
        },
        query: {
          loadRows: mutation.commands.query.loadRows,
          browser: mutation.commands.query.browser,
        },
      },
      snapshot: {
        cellRangeScopeKey: mutation.snapshot.cellRangeScopeKey,
        collaboration: {
          presence: mutation.snapshot.collaboration.presence,
        },
        conflict: {
          conflictQueue: mutation.snapshot.conflict.conflictQueue,
          cellWriteState: mutation.snapshot.conflict.cellWriteState,
          getCellState: mutation.snapshot.conflict.getCellState,
        },
        presence: mutation.snapshot.presence,
      },
    },
    workflow: {
      commands: workflow.commands,
      snapshot: workflow.snapshot,
    },
  };

  return {
    foundation,
    grid,
    inspector,
    interaction,
    mutation,
    presentation,
    workflow,
  };
}

export type TimelineWorkbookCompositionResult = ReturnType<
  typeof useTimelineWorkbookComposition
>;
