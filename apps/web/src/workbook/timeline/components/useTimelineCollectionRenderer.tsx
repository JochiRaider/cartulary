import { useCallback } from "react";
import type { TimelineEditorDraftRegistry } from "../editing/useTimelineEditorDraftRegistry";
import type { TimelineInspectorElementRegistry } from "../focus/timelineInspectorElementRegistry";
import type {
  CollectionFieldKey,
  TimelineCollectionBinding,
} from "../models/timelineFieldRegistry";
import { TimelineCollectionCell } from "./TimelineCollectionCell";
import type { TimelineInspectorDetailsOwner } from "./TimelineInspectorDetails";
import type {
  RegisterTimelineInput,
  TimelineCollectionKeyDown,
  TimelineCollectionPlacement,
  TimelineCollectionSave,
  TimelineEntityIndex,
} from "./TimelineWorkbookRendererTypes";

export function useTimelineCollectionRenderer({
  entityIndex,
  editorDraftRegistry,
  elementRegistry,
  handleInspectCollection,
  handleCollectionKeyDown,
  handleSelectRow,
  queueCollectionSave,
  readOnly,
  tagRemovalOwner,
  registerInput,
  timelineBindingLabel,
  updateTimelineSurfaceFocusAnchor,
}: {
  readonly entityIndex: TimelineEntityIndex;
  readonly editorDraftRegistry: TimelineEditorDraftRegistry;
  readonly elementRegistry: TimelineInspectorElementRegistry;
  readonly handleInspectCollection: (
    recordId: string,
    fieldKey: CollectionFieldKey,
    itemRef: string,
  ) => void;
  readonly handleCollectionKeyDown: TimelineCollectionKeyDown;
  readonly handleSelectRow: (recordId: string) => void;
  readonly queueCollectionSave: TimelineCollectionSave;
  readonly readOnly: boolean;
  readonly tagRemovalOwner: TimelineInspectorDetailsOwner;
  readonly registerInput: RegisterTimelineInput;
  readonly timelineBindingLabel: (fieldKey: string) => string;
  readonly updateTimelineSurfaceFocusAnchor: (
    recordId: string | null,
    fieldKey: string,
  ) => void;
}) {
  return useCallback(
    (
      placement: TimelineCollectionPlacement,
      binding: TimelineCollectionBinding,
      focusTargetRef?: (element: HTMLInputElement | null) => void,
    ) => (
      <TimelineCollectionCell
        {...placement}
        isInspectionControlTarget={elementRegistry.isInspectionControlTarget}
        registerCollectionItem={elementRegistry.registerCollectionItem}
        registerTrigger={elementRegistry.registerCollectionTrigger}
        rememberReturnFocus={elementRegistry.rememberCollectionReturnFocus}
        handleInspectCollection={handleInspectCollection}
        editorDraftRegistry={editorDraftRegistry}
        binding={binding}
        entityIndex={entityIndex}
        {...(focusTargetRef === undefined ? {} : { focusTargetRef })}
        handleCollectionKeyDown={handleCollectionKeyDown}
        handleSelectRow={handleSelectRow}
        label={timelineBindingLabel(binding.fieldKey)}
        queueCollectionSave={queueCollectionSave}
        readOnly={readOnly}
        tagRemovalOwner={
          placement.surface === "inspector" ? tagRemovalOwner : undefined
        }
        registerInput={registerInput}
        updateTimelineSurfaceFocusAnchor={updateTimelineSurfaceFocusAnchor}
      />
    ),
    [
      entityIndex,
      editorDraftRegistry,
      elementRegistry,
      handleInspectCollection,
      handleCollectionKeyDown,
      handleSelectRow,
      queueCollectionSave,
      readOnly,
      tagRemovalOwner,
      registerInput,
      timelineBindingLabel,
      updateTimelineSurfaceFocusAnchor,
    ],
  );
}
