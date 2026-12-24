import { requireViewContract } from "@cartulary/view-contracts";
import { type SetStateAction, useCallback, useRef } from "react";
import type {
  WorkbookContinuityAnchor,
  WorkbookContinuityPort,
  WorkbookContinuityToken,
} from "../../continuity/workbookContinuityPort";
import { useWorkbookInspectorCoordinator } from "../../inspector/useWorkbookInspectorCoordinator";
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
  observedMentions,
  inspectorResetKey,
  readScope,
  suspended,
  rows,
  selectedMentionRef,
  workbookFocusAnchorRef,
}: {
  readonly committedRecords?: TimelineCommittedInspectorRecords;
  readonly continuity: WorkbookContinuityPort;
  readonly currentIncidentRole: string | null | undefined;
  readonly dismissedMentionsByRow: Record<string, DismissedMention[]>;
  readonly observedMentions: readonly MentionSubject[];
  readonly inspectorResetKey: string;
  readonly readScope: WorkbookReadScope | null;
  /** The runtime's authority suspension (REQ-03-100). */
  readonly suspended: boolean;
  readonly rows: readonly WorkbookRow[];
  readonly selectedMentionRef: string | null;
  readonly workbookFocusAnchorRef: {
    readonly current: WorkbookContinuityAnchor | null;
  };
}) {
  const inspectorContinuityTokenRef = useRef<WorkbookContinuityToken | null>(
    null,
  );
  // Whether that token holds an active cell. One that does is the whole
  // return path: its restore can give way to the analyst, so nothing follows.
  const returnsToActiveCellRef = useRef(false);
  // An invoker that is gone once the Inspector is open, such as a row-menu
  // item, leaves its own way back for a close with no active cell (design
  // §8.5).
  const invokerReturnFocusRef = useRef<(() => void) | null>(null);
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
  const restoreFocus = async () => {
    const token = inspectorContinuityTokenRef.current;
    const toActiveCell = token !== null && returnsToActiveCellRef.current;
    const invokerReturnFocus = invokerReturnFocusRef.current;
    inspectorContinuityTokenRef.current = null;
    invokerReturnFocusRef.current = null;
    if (elementRegistry.restoreCollectionReturnFocus()) return true;
    if (token !== null && (await continuity.restore(token))) return true;
    if (toActiveCell || invokerReturnFocus === null) return false;
    invokerReturnFocus();
    return true;
  };
  const coordinator = useWorkbookInspectorCoordinator({
    actionPorts: {
      resetOwnerState: ({ scope }) => {
        selection.commands.setInspectorMessage(null);
        if (scope === "surface") {
          continuity.clear();
          selection.commands.setSelectedRowId(null);
        }
      },
      restoreFocus,
    },
    config: timelineInspectorConfig,
    lifecycleKey: inspectorResetKey,
    subject: inspectorSubject,
  });
  const isOpen = workbookInspectorStateIsOpen(coordinator.snapshot);
  const elementRegistry = useTimelineInspectorElementRegistry(
    coordinator.snapshot,
    JSON.stringify([currentIncidentRole, readScope]),
  );
  const setCoordinatorOpen = coordinator.commands.setOpen;
  const setOpen = useCallback(
    (next: SetStateAction<boolean>) => {
      const nextOpen = typeof next === "function" ? next(isOpen) : next;
      if (!nextOpen) elementRegistry.cancelPendingFocus();
      if (nextOpen && !isOpen) {
        performance.mark("cartulary.workbook.timeline_inspector_open_accepted");
        returnsToActiveCellRef.current = continuity.snapshot().anchor !== null;
        inspectorContinuityTokenRef.current = continuity.capture();
        invokerReturnFocusRef.current = null;
      } else if (!nextOpen && isOpen) {
        const anchor = workbookFocusAnchorRef.current;
        returnsToActiveCellRef.current = anchor !== null;
        inspectorContinuityTokenRef.current = continuity.capture(anchor);
      }
      setCoordinatorOpen(next);
    },
    [
      continuity,
      elementRegistry,
      setCoordinatorOpen,
      isOpen,
      workbookFocusAnchorRef,
    ],
  );
  const rememberInvokerReturnFocus = useCallback((returnFocus: () => void) => {
    invokerReturnFocusRef.current = returnFocus;
  }, []);
  return {
    commands: {
      history: history.commands,
      publishFeedback: selection.commands.setInspectorMessage,
      rememberInvokerReturnFocus,
      selectRow: selection.commands.setSelectedRowId,
      setOpen,
    },
    ports: { elements: elementRegistry, restoreFocus },
    refs: {
      continuityToken: inspectorContinuityTokenRef,
    },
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
