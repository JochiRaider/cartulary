import type { GridHandle } from "@cartulary/grid-adapter";
import { requireViewContract } from "@cartulary/view-contracts";
import { type RefObject, type SetStateAction, useCallback } from "react";
import type { WorkbookContinuityPort } from "../../continuity/workbookContinuityPort";
import { useWorkbookInspectorCoordinator } from "../../inspector/useWorkbookInspectorCoordinator";
import { useWorkbookInspectorReturn } from "../../inspector/useWorkbookInspectorReturn";
import { workbookInspectorStateIsOpen } from "../../models/workbookInspectorModel";
import { timelineViewSchemaId } from "../../models/workbookSurfaceRegistry";
import type { WorkbookReadScope } from "../../query/WorkbookQueryRow";
import type { MentionSubject } from "../actions/timelineMentionOperationModel";
import { useTimelineInspectorElementRegistry } from "../focus/timelineInspectorElementRegistry";
import { useTimelineHistoryState } from "../hooks/useTimelineHistoryState";
import { useTimelineInspectorSelection } from "../hooks/useTimelineInspectorSelection";
import type { TimelineCommittedInspectorRecords } from "../models/timelineControllerPorts";
import { selectTimelineInspectorHistorySubject } from "../models/timelineHistoryModel";
import type { WorkbookRow } from "../models/timelineRowModel";
import type { DismissedMention } from "../models/workbookMentionChips";

const timelineInspectorConfig =
  requireViewContract(timelineViewSchemaId).inspectorConfig;

export function useTimelineInspectorStateComposition({
  committedRecords,
  continuity,
  currentIncidentRole,
  dismissedMentionsByRow,
  gridHandleRef,
  observedMentions,
  inspectorResetKey,
  readScope,
  suspended,
  rows,
  selectedMentionRef,
}: {
  readonly committedRecords?: TimelineCommittedInspectorRecords;
  readonly continuity: WorkbookContinuityPort;
  readonly currentIncidentRole: string | null | undefined;
  readonly dismissedMentionsByRow: Record<string, DismissedMention[]>;
  readonly gridHandleRef: RefObject<GridHandle | null>;
  readonly observedMentions: readonly MentionSubject[];
  readonly inspectorResetKey: string;
  readonly readScope: WorkbookReadScope | null;
  /** The runtime's authority suspension (REQ-03-100). */
  readonly suspended: boolean;
  readonly rows: readonly WorkbookRow[];
  readonly selectedMentionRef: string | null;
}) {
  // Closing returns focus to what the Inspector was invoked from. The
  // Inspector's row does not follow the grid's active cell here, so the row
  // it was opened from is the one recorded at the invocation.
  const inspectorReturn = useWorkbookInspectorReturn({
    gridHandleRef,
    viewSchemaId: timelineViewSchemaId,
  });
  const selection = useTimelineInspectorSelection({
    ...(committedRecords ? { committedRecords } : {}),
    readScope,
    suspended,
    currentIncidentRole,
    dismissedMentionsByRow,
    observedMentions,
    rows,
    selectedMentionRef,
  });
  const selectedRow = selection.snapshot.selectedRow;
  const history = useTimelineHistoryState({
    draftRow: selection.snapshot.draftRow,
    selectedRow,
  });
  const inspectorSubject = selectTimelineInspectorHistorySubject({
    draftRow: selection.snapshot.draftRow,
    rowHistory: history.snapshot.rowHistory,
    selectedRow,
  });
  const coordinator = useWorkbookInspectorCoordinator({
    actionPorts: {
      resetOwnerState: ({ scope }) => {
        selection.commands.setInspectorMessage(null);
        if (scope === "surface") {
          continuity.clear();
          selection.commands.setSelectedRowId(null);
        }
      },
    },
    config: timelineInspectorConfig,
    lifecycleKey: inspectorResetKey,
    subject: inspectorSubject,
  });
  const isOpen = workbookInspectorStateIsOpen(coordinator.snapshot);
  const elementRegistry = useTimelineInspectorElementRegistry(
    coordinator.snapshot,
    JSON.stringify([currentIncidentRole, readScope]),
    // A collection trigger in a cell: the trigger as the registry finds it
    // at the return, and the cell around it.
    ({ control, fieldKey, recordId }) =>
      inspectorReturn.invoked({
        cell: {
          fieldKey,
          rowIdentity: { kind: "core_record", recordId },
          surface: { kind: "view_schema", viewSchemaId: timelineViewSchemaId },
        },
        control,
      }),
  );
  const setCoordinatorOpen = coordinator.commands.setOpen;
  const setOpen = useCallback(
    (next: SetStateAction<boolean>) => {
      const nextOpen = typeof next === "function" ? next(isOpen) : next;
      if (!nextOpen) elementRegistry.cancelPendingFocus();
      // Every opening command is an invocation, also while the Inspector is
      // open: it takes another row from outside itself.
      if (nextOpen) inspectorReturn.invoked();
      if (nextOpen && !isOpen)
        performance.mark("cartulary.workbook.timeline_inspector_open_accepted");
      setCoordinatorOpen(next);
    },
    [elementRegistry, inspectorReturn, setCoordinatorOpen, isOpen],
  );
  return {
    commands: {
      history: history.commands,
      publishFeedback: selection.commands.setInspectorMessage,
      selectRow: selection.commands.setSelectedRowId,
      setOpen,
    },
    ports: { elements: elementRegistry, inspectorReturn },
    snapshot: {
      history: history.snapshot,
      lifecycle: coordinator.snapshot,
      selection: {
        ...selection.snapshot,
        selectedRowWorkflowSubject:
          inspectorSubject?.kind === "live" ? inspectorSubject : null,
      },
    },
  };
}
