import type { ViewContract } from "@cartulary/view-contracts";
import { useCallback } from "react";
import type { PresenceScope } from "../../collaboration/workbookPresencePresentation";
import type { WorkbookCellWriteReader } from "../../hooks/useWorkbookCellWriteState";
import type { TimelineEditorDraftRegistry } from "../editing/useTimelineEditorDraftRegistry";
import type { TimelineInspectorElementRegistry } from "../focus/timelineInspectorElementRegistry";
import type {
  CollectionFieldKey,
  FocusFieldKey,
  TimelineScalarEditorSurface,
} from "../models/timelineFieldRegistry";
import type { WorkbookRow } from "../models/timelineRowModel";
import type { TimelineInspectorDetailsOwner } from "./TimelineInspectorDetails";
import type {
  TimelineCollectionKeyDown,
  TimelineCollectionSave,
  TimelineEntityIndex,
  TimelineScalarBlurCommit,
  TimelineScalarGridCommit,
  TimelineScalarGridDiscard,
  TimelineScalarKeyCommit,
  TimelineWorkbookRenderers,
} from "./TimelineWorkbookRendererTypes";
import { useTimelineCollectionRenderer } from "./useTimelineCollectionRenderer";
import { useTimelineColumnAssembly } from "./useTimelineColumnAssembly";
import { useTimelineScalarRenderers } from "./useTimelineScalarRenderers";

export type { TimelineWorkbookRenderers } from "./TimelineWorkbookRendererTypes";

export function useTimelineWorkbookRenderers({
  activateConflictCell,
  cellWriteState,
  conflictQueue,
  commitScalarGridEdit,
  discardScalarGridEdit,
  editorDraftRegistry,
  elementRegistry,
  handleInspectCollection,
  editingPresenceForCell,
  entityIndex,
  gridShellWidth,
  handleBlur,
  handleCollectionKeyDown,
  handleEditModePresence,
  handleKeyDown,
  handleSelectRow,
  queueCollectionSave,
  readOnly,
  tagRemovalOwner,
  readCurrentRow,
  rowGutterWidth,
  timelineContract,
  updateTimelineSurfaceFocusAnchor,
}: {
  readonly activateConflictCell: (key: string | null) => void;
  readonly cellWriteState: WorkbookCellWriteReader;
  readonly conflictQueue: Record<string, { readonly key: string }>;
  readonly commitScalarGridEdit: TimelineScalarGridCommit;
  readonly discardScalarGridEdit: TimelineScalarGridDiscard;
  readonly editorDraftRegistry: TimelineEditorDraftRegistry;
  readonly elementRegistry: TimelineInspectorElementRegistry;
  readonly handleInspectCollection: (
    recordId: string,
    fieldKey: CollectionFieldKey,
    itemRef: string,
  ) => void;
  readonly editingPresenceForCell: (
    recordId: string | null,
    fieldKey: string,
  ) => PresenceScope;
  readonly entityIndex: TimelineEntityIndex;
  readonly gridShellWidth: number;
  readonly handleBlur: TimelineScalarBlurCommit;
  readonly handleCollectionKeyDown: TimelineCollectionKeyDown;
  readonly handleEditModePresence: (
    recordId: string | null,
    fieldKey: string,
    editing: boolean,
  ) => void;
  readonly handleKeyDown: TimelineScalarKeyCommit;
  readonly handleSelectRow: (recordId: string) => void;
  readonly queueCollectionSave: TimelineCollectionSave;
  readonly readOnly: boolean;
  readonly tagRemovalOwner: TimelineInspectorDetailsOwner;
  readonly readCurrentRow?: ((row: WorkbookRow) => WorkbookRow) | undefined;
  readonly rowGutterWidth: number;
  readonly timelineContract: ViewContract;
  readonly updateTimelineSurfaceFocusAnchor: (
    recordId: string | null,
    fieldKey: string,
  ) => void;
}): TimelineWorkbookRenderers {
  const registerInput = useCallback(
    (
      rowKey: string,
      field: FocusFieldKey,
      surface: TimelineScalarEditorSurface,
      element: HTMLInputElement | HTMLTextAreaElement | null,
    ) => {
      editorDraftRegistry.registerInput({ field, rowKey, surface }, element);
    },
    [editorDraftRegistry],
  );
  const timelineBindingLabel = useCallback(
    (fieldKey: string) =>
      timelineContract.fieldMap[fieldKey]?.label ?? fieldKey,
    [timelineContract],
  );

  const { renderTimelineGridEditor, renderTimelineScalarCell } =
    useTimelineScalarRenderers({
      cellWriteState,
      conflictQueue,
      editingPresenceForCell,
      editorDraftRegistry,
      handleBlur,
      handleEditModePresence,
      handleKeyDown,
      handleSelectRow,
      readOnly,
      readCurrentRow,
      registerInput,
      setActiveConflictKey: activateConflictCell,
      timelineBindingLabel,
      updateTimelineSurfaceFocusAnchor,
    });
  const renderTimelineCollectionInput = useTimelineCollectionRenderer({
    editorDraftRegistry,
    elementRegistry,
    handleInspectCollection,
    entityIndex,
    handleCollectionKeyDown,
    handleSelectRow,
    queueCollectionSave,
    readOnly,
    tagRemovalOwner,
    registerInput,
    timelineBindingLabel,
    updateTimelineSurfaceFocusAnchor,
  });
  const timelineColumns = useTimelineColumnAssembly({
    commitScalarGridEdit,
    discardScalarGridEdit,
    editorDraftRegistry,
    cellWriteState,
    gridShellWidth,
    readCurrentRow,
    renderTimelineCollectionInput,
    renderTimelineGridEditor,
    renderTimelineScalarCell,
    rowGutterWidth,
    timelineBindingLabel,
    timelineContract,
  });

  return {
    renderTimelineCollectionInput,
    renderTimelineGridEditor,
    timelineBindingLabel,
    timelineColumns,
  };
}
