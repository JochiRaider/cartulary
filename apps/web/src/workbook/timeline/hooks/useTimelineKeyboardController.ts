import type {
  GridCellAnchor,
  GridNavigationIntent,
} from "@cartulary/grid-adapter";
import {
  adjacentTabStop,
  gridEditorDepartureChord,
} from "@cartulary/grid-adapter";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  useCallback,
  useLayoutEffect,
} from "react";
import type { WorkbookContinuityAnchor } from "../../continuity/workbookContinuityPort";
import {
  type WorkbookInspectorFeedback,
  workbookInspectorMessageFeedback,
} from "../../inspector/workbookInspectorErrorModel";
import type { WorkbookRecordHistoryState } from "../../inspector/workbookRecordHistoryModel";
import { timelineViewSchemaId } from "../../models/workbookSurfaceRegistry";
import type { TimelineInspectorElementRegistry } from "../focus/timelineInspectorElementRegistry";
import type {
  TimelineDiscardRejectedCollectionEdit,
  TimelineQueueCollectionSave,
  TimelineQueueScalarSave,
} from "../models/timelineControllerPorts";
import {
  type CollectionDraftKey,
  type CollectionFieldKey,
  hasCollectionDraft,
  type RowValues,
  type TimelineScalarEditorSurface,
  timelineScalarBindings,
} from "../models/timelineFieldRegistry";
import {
  mapTimelineScalarEditorIntent,
  mapTimelineWorkAreaInspectorIntent,
  type TimelineEditorKeyboardIntent,
} from "../models/timelineKeyboardIntentModel";
import type { WorkbookRow } from "../models/timelineRowModel";

type QueueScalarSave = TimelineQueueScalarSave;
type QueueCollectionSave = TimelineQueueCollectionSave;

function executeScalarEditorIntent({
  anchor,
  closeInspector,
  focusField,
  intent,
  navigate,
  priorGridAnchor,
  queueSave,
  recordTiming,
  restoreFocus,
  rowKey,
  surface,
  value,
}: {
  readonly anchor: GridCellAnchor | null;
  readonly closeInspector: (anchor: GridCellAnchor | null) => boolean;
  readonly focusField: keyof RowValues;
  readonly intent: TimelineEditorKeyboardIntent;
  readonly navigate: (
    anchor: GridCellAnchor,
    intent: GridNavigationIntent,
  ) => void;
  readonly priorGridAnchor: WorkbookContinuityAnchor | null;
  readonly queueSave: QueueScalarSave;
  readonly recordTiming: (
    name: string,
    details?: Record<string, unknown>,
  ) => void;
  readonly restoreFocus: (anchor: WorkbookContinuityAnchor) => unknown;
  readonly rowKey: string;
  readonly surface: TimelineScalarEditorSurface;
  readonly value: string;
}) {
  switch (intent.kind) {
    case "restore_prior_grid_focus":
      if (priorGridAnchor !== null) restoreFocus(priorGridAnchor);
      return;
    case "close_inspector":
      closeInspector(anchor);
      return;
    case "navigate":
      if (anchor !== null) navigate(anchor, intent.navigation);
      return;
    case "save":
      executeScalarSaveIntent({
        anchor,
        focusField,
        intent,
        navigate,
        queueSave,
        recordTiming,
        rowKey,
        surface,
        value,
      });
      return;
    case "none":
      return;
  }
}

function executeScalarSaveIntent({
  anchor,
  focusField,
  intent,
  navigate,
  queueSave,
  recordTiming,
  rowKey,
  surface,
  value,
}: {
  readonly anchor: GridCellAnchor | null;
  readonly focusField: keyof RowValues;
  readonly intent: Extract<TimelineEditorKeyboardIntent, { kind: "save" }>;
  readonly navigate: (
    anchor: GridCellAnchor,
    intent: GridNavigationIntent,
  ) => void;
  readonly queueSave: QueueScalarSave;
  readonly recordTiming: (
    name: string,
    details?: Record<string, unknown>,
  ) => void;
  readonly rowKey: string;
  readonly surface: TimelineScalarEditorSurface;
  readonly value: string;
}) {
  if (intent.recordBlankRowTiming) {
    recordTiming("blank_row_commit_accepted", {
      field: "timeline.activity_synopsis_text",
      surface,
    });
  }
  // Departure is gated on local admission, never on the server's answer.
  const admission = queueSave(
    rowKey,
    focusField,
    {
      continueOnFreshDraft: true,
      preserveInputFocus: intent.preserveInputFocus,
      surface,
    },
    value,
  );
  if (
    admission.kind === "admitted" &&
    intent.navigateAfterSave !== null &&
    anchor !== null
  )
    navigate(anchor, intent.navigateAfterSave);
}

export function useTimelineKeyboardController({
  prepareTimelineCollectionNavigation,
  navigateTimelineDraftFocus,
  clearRowHistory,
  currentTimelineAnchorFor,
  elementRegistry,
  onSpaceEvidence,
  handleTimelineGridContextKeyDown,
  navigateTimelineFocusAnchor,
  discardRejectedCollectionEdit,
  queueCollectionSave,
  queueScalarSave,
  recordTiming,
  restoreTimelineFocusAnchor,
  rowHistory,
  selectedRowId,
  setInspectorMessage,
  setIsInspectorOpen,
  setSelectedMentionRef,
  setSelectedRowId,
  timelineRowForEventTarget,
  workbookFocusAnchorRef,
}: {
  readonly prepareTimelineCollectionNavigation: (
    rowKey: string,
    fieldKey: string,
    intent: GridNavigationIntent,
  ) => (() => void) | null;
  readonly navigateTimelineDraftFocus: (
    rowKey: string,
    fieldKey: string,
    intent: GridNavigationIntent,
  ) => void;
  readonly clearRowHistory: () => void;
  readonly currentTimelineAnchorFor: (
    rowKey: string,
    fieldKey: string,
  ) => GridCellAnchor | null;
  readonly elementRegistry: Pick<
    TimelineInspectorElementRegistry,
    "focusPanel" | "focusEvidenceList" | "cancelPendingFocus"
  >;
  readonly onSpaceEvidence: (row: WorkbookRow) => void;
  readonly handleTimelineGridContextKeyDown: (
    event: ReactKeyboardEvent<HTMLDivElement>,
  ) => void;
  readonly navigateTimelineFocusAnchor: (
    anchor: GridCellAnchor,
    intent: GridNavigationIntent,
  ) => void;
  readonly discardRejectedCollectionEdit: TimelineDiscardRejectedCollectionEdit;
  readonly queueCollectionSave: QueueCollectionSave;
  readonly queueScalarSave: QueueScalarSave;
  readonly recordTiming: (
    name: string,
    details?: Record<string, unknown>,
  ) => void;
  readonly restoreTimelineFocusAnchor: (
    anchor: GridCellAnchor | WorkbookContinuityAnchor,
    options?: { readonly presentation: "cell" },
  ) => unknown;
  readonly rowHistory: WorkbookRecordHistoryState;
  readonly selectedRowId: string | null;
  readonly setInspectorMessage: (
    message: WorkbookInspectorFeedback | null,
  ) => void;
  readonly setIsInspectorOpen: (isOpen: boolean) => void;
  readonly setSelectedMentionRef: (itemRef: string | null) => void;
  readonly setSelectedRowId: (recordId: string | null) => void;
  readonly timelineRowForEventTarget: (target: Element) => WorkbookRow | null;
  readonly workbookFocusAnchorRef: {
    readonly current: WorkbookContinuityAnchor | null;
  };
}) {
  useLayoutEffect(() => {
    const advance = () => {
      elementRegistry.cancelPendingFocus();
    };
    document.addEventListener("keydown", advance, true);
    document.addEventListener("pointerdown", advance, true);
    document.addEventListener("wheel", advance, true);
    return () => {
      advance();
      document.removeEventListener("keydown", advance, true);
      document.removeEventListener("pointerdown", advance, true);
      document.removeEventListener("wheel", advance, true);
    };
  }, [elementRegistry]);
  const closeInspectorFromEditor = useCallback(
    (anchor: GridCellAnchor | null) => {
      if (anchor === null) return false;
      setSelectedRowId(null);
      setSelectedMentionRef(null);
      setInspectorMessage(null);
      clearRowHistory();
      restoreTimelineFocusAnchor(anchor);
      return true;
    },
    [
      clearRowHistory,
      restoreTimelineFocusAnchor,
      setInspectorMessage,
      setSelectedMentionRef,
      setSelectedRowId,
    ],
  );

  const onScalarEditorKeyDown = useCallback(
    (
      event: ReactKeyboardEvent<HTMLInputElement | HTMLTextAreaElement>,
      rowKey: string,
      focusField: keyof RowValues,
      surface: TimelineScalarEditorSurface,
      value: string,
    ) => {
      if (event.defaultPrevented) return;
      if (
        event.nativeEvent.isComposing ||
        event.key.startsWith("Arrow") ||
        event.key === "Home" ||
        event.key === "End"
      ) {
        event.stopPropagation();
        return;
      }
      const priorGridAnchor = workbookFocusAnchorRef.current;
      const binding = timelineScalarBindings.find(
        (candidate) => candidate.key === focusField,
      );
      const fieldKey = binding?.fieldKey ?? focusField;
      const departure = gridEditorDepartureChord(event);
      if (surface === "grid" && departure !== null) {
        event.preventDefault();
        event.stopPropagation();
        const navigation: GridNavigationIntent = {
          key: departure,
          shiftKey: event.shiftKey,
        };
        // Enter from the creation row has no row below it yet: its
        // destination is the creation row's own field, which the accepted
        // create hands to the next new row. Every other departure has its
        // destination now.
        const departsToNextCreationRow =
          departure === "Enter" &&
          !event.shiftKey &&
          currentTimelineAnchorFor(rowKey, fieldKey) === null;
        // Departure is gated on local admission; a refused commit keeps the
        // input, its draft and its focus (Core 03 REQ-03-300).
        const admission = queueScalarSave(
          rowKey,
          focusField,
          {
            continueOnFreshDraft: false,
            departsToNextCreationRow,
            preserveInputFocus: false,
            surface,
          },
          value,
        );
        if (admission.kind === "admitted" && !departsToNextCreationRow)
          navigateTimelineDraftFocus(rowKey, fieldKey, navigation);
        return;
      }
      const anchor = currentTimelineAnchorFor(rowKey, fieldKey);
      const intent = mapTimelineScalarEditorIntent({
        event,
        focusField,
        hasCommittedAnchor: anchor !== null,
        inspectorCanClose:
          surface === "inspector" ||
          selectedRowId !== null ||
          rowHistory.subject !== null ||
          rowHistory.phase !== "idle",
        priorTimelineGridAnchor:
          priorGridAnchor?.viewSchemaId === timelineViewSchemaId,
        surface,
      });
      if (intent.preventDefault) event.preventDefault();
      if (intent.stopPropagation) event.stopPropagation();
      const original = event.currentTarget;
      executeScalarEditorIntent({
        anchor,
        closeInspector: closeInspectorFromEditor,
        focusField,
        intent,
        navigate: (target, navigation) => {
          if (!original.readOnly)
            navigateTimelineFocusAnchor(target, navigation);
        },
        priorGridAnchor,
        queueSave: queueScalarSave,
        recordTiming,
        restoreFocus: restoreTimelineFocusAnchor,
        rowKey,
        surface,
        value,
      });
    },
    [
      closeInspectorFromEditor,
      currentTimelineAnchorFor,
      navigateTimelineFocusAnchor,
      navigateTimelineDraftFocus,
      queueScalarSave,
      recordTiming,
      restoreTimelineFocusAnchor,
      rowHistory.phase,
      rowHistory.subject,
      selectedRowId,
      workbookFocusAnchorRef,
    ],
  );

  const onCollectionEditorKeyDown = useCallback(
    (
      event: ReactKeyboardEvent<HTMLInputElement>,
      rowKey: string,
      fieldKey: CollectionFieldKey,
      draftKey: CollectionDraftKey,
      surface: TimelineScalarEditorSurface = "grid",
    ) => {
      if (
        event.nativeEvent.isComposing ||
        event.key.startsWith("Arrow") ||
        event.key === "Home" ||
        event.key === "End"
      ) {
        event.stopPropagation();
        return;
      }
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        // The input's text is already cleared: a rejected action goes too.
        if (surface === "grid") discardRejectedCollectionEdit(rowKey, fieldKey);
        const anchor = currentTimelineAnchorFor(rowKey, fieldKey);
        if (surface === "grid" && anchor)
          restoreTimelineFocusAnchor(anchor, { presentation: "cell" });
        return;
      }
      if (
        event.altKey ||
        event.ctrlKey ||
        event.metaKey ||
        (event.key !== "Enter" && event.key !== "Tab")
      )
        return;
      event.preventDefault();
      event.stopPropagation();
      const original = event.currentTarget;
      const destination =
        surface === "inspector" && event.key === "Tab"
          ? adjacentTabStop(original, event.shiftKey)
          : null;
      const inspectorEnterAnchor =
        surface === "inspector" &&
        event.key === "Enter" &&
        hasCollectionDraft(fieldKey, original.value)
          ? currentTimelineAnchorFor(rowKey, "timeline.activity_synopsis_text")
          : null;
      // As for a scalar, Enter from the creation row has no row below it
      // yet: the accepted create hands this field to the next new row.
      const departsToNextCreationRow =
        surface === "grid" &&
        event.key === "Enter" &&
        !event.shiftKey &&
        currentTimelineAnchorFor(rowKey, fieldKey) === null;
      const navigate =
        surface === "grid" && !departsToNextCreationRow
          ? prepareTimelineCollectionNavigation(rowKey, fieldKey, {
              key: event.key,
              shiftKey: event.shiftKey,
            })
          : null;
      // Departure is gated on local admission; a refused commit keeps the
      // input, its draft and its focus (Core 03 REQ-03-300).
      const admission = queueCollectionSave(
        rowKey,
        fieldKey,
        draftKey,
        original.value,
        surface,
        { callerDeparts: true, departsToNextCreationRow },
      );
      if (admission.kind !== "admitted") {
        original.focus({ preventScroll: true });
        return;
      }
      navigate?.();
      if (inspectorEnterAnchor)
        restoreTimelineFocusAnchor(inspectorEnterAnchor, {
          presentation: "cell",
        });
      if (
        destination?.isConnected &&
        !destination.hasAttribute("disabled") &&
        !destination.closest('[hidden], [inert], [aria-hidden="true"]')
      )
        destination.focus({ preventScroll: true });
    },
    [
      currentTimelineAnchorFor,
      prepareTimelineCollectionNavigation,
      discardRejectedCollectionEdit,
      queueCollectionSave,
      restoreTimelineFocusAnchor,
    ],
  );

  const focusInspectorSection = useCallback(
    (section: "evidence" | "history", row: WorkbookRow) => {
      if (row.recordId === null || row.rowVersion === null) return;
      const identity = {
        recordId: row.recordId,
        rowVersion: row.rowVersion,
        viewSchemaId: timelineViewSchemaId,
      };
      if (section === "evidence") elementRegistry.focusEvidenceList(identity);
      else elementRegistry.focusPanel(identity, section);
    },
    [elementRegistry],
  );

  const onWorkAreaKeyDown = useCallback(
    (event: ReactKeyboardEvent<HTMLDivElement>) => {
      if (event.defaultPrevented || event.nativeEvent.isComposing) return;
      handleTimelineGridContextKeyDown(event);
      if (event.defaultPrevented || !(event.target instanceof Element)) return;
      if (
        event.target.closest(
          "input, textarea, select, button, a, [contenteditable='true'], [role='menu'], [role='dialog'], [role='listbox'], [role='option']",
        ) !== null
      ) {
        return;
      }
      const row = timelineRowForEventTarget(event.target);
      const fieldElement = event.target.closest<HTMLElement>(
        "[data-grid-field-key]",
      );
      const fieldKey = fieldElement?.dataset.gridFieldKey;
      const intent = mapTimelineWorkAreaInspectorIntent({
        event,
        fieldKey,
        row,
      });
      if (intent.kind === "none") return;

      if (intent.preventDefault) event.preventDefault();
      if (intent.stopPropagation) event.stopPropagation();
      const recordId = intent.row.recordId;
      if (recordId === null) return;
      if (intent.kind === "open_panel" && intent.panelId === "history") {
        setSelectedRowId(recordId);
        setIsInspectorOpen(true);
        setInspectorMessage(null);
        focusInspectorSection("history", intent.row);
        return;
      }
      if (intent.kind === "open_panel") {
        setSelectedRowId(recordId);
        setIsInspectorOpen(true);
        setInspectorMessage(null);
        focusInspectorSection("evidence", intent.row);
        onSpaceEvidence(intent.row);
        return;
      }

      setSelectedRowId(recordId);
      setIsInspectorOpen(true);
      if (intent.itemRef === null) {
        setInspectorMessage({
          ...workbookInspectorMessageFeedback(
            "No unresolved mention is available for quick link.",
            "none",
          ),
          sourceRecordId: recordId,
          destination: { kind: "panel", panel: "relationships" },
        });
      } else {
        setSelectedMentionRef(intent.itemRef);
        setInspectorMessage(null);
      }
    },
    [
      focusInspectorSection,
      handleTimelineGridContextKeyDown,
      onSpaceEvidence,
      setInspectorMessage,
      setIsInspectorOpen,
      setSelectedMentionRef,
      setSelectedRowId,
      timelineRowForEventTarget,
    ],
  );

  return {
    commands: {
      onCollectionEditorKeyDown,
      onScalarEditorKeyDown,
      onWorkAreaKeyDown,
    },
  };
}
