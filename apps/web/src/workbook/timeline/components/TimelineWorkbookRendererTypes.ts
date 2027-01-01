import type {
  GridColumn,
  GridEditCommitResult,
  GridEditorFocusTarget,
} from "@cartulary/grid-adapter";
import type { KeyboardEvent as ReactKeyboardEvent, ReactNode } from "react";
import type {
  CollectionDraftKey,
  CollectionFieldKey,
  FocusFieldKey,
  RowValues,
  TimelineCollectionBinding,
  TimelineScalarBinding,
  TimelineScalarEditorSurface,
} from "../models/timelineFieldRegistry";
import type {
  CommittedWorkbookRow,
  TimelineCollectionTarget,
  WorkbookRow,
} from "../models/timelineRowModel";

export type TimelineEntityIndex = Record<string, { label: string }>;

export type TimelineScalarBlurCommit = (
  rowKey: string,
  field: keyof RowValues,
  surface: TimelineScalarEditorSurface,
  value: string,
) => void;

/** `value` is the editor's draft; the control's own text is not read. */
export type TimelineScalarKeyCommit = (
  event: ReactKeyboardEvent<HTMLInputElement | HTMLTextAreaElement>,
  rowKey: string,
  field: keyof RowValues,
  surface: TimelineScalarEditorSurface,
  value: string,
) => void;

/** Cancels a cell's editor: its draft goes, and so does a rejected value. */
export type TimelineScalarGridDiscard = (
  rowKey: string,
  field: keyof RowValues,
) => void;

export type TimelineScalarGridCommit = (
  rowKey: string,
  field: keyof RowValues,
  value: string,
  /** Only an editor left as it opened says so; any other value is an edit. */
  untouched?: boolean,
) => GridEditCommitResult;

export type RegisterTimelineInput = (
  rowKey: string,
  field: FocusFieldKey,
  surface: TimelineScalarEditorSurface,
  element: HTMLInputElement | HTMLTextAreaElement | null,
) => void;

export type TimelineCollectionSave = (
  target: TimelineCollectionTarget,
  fieldKey: CollectionFieldKey,
  focusField: CollectionDraftKey,
  draftValueOverride?: string,
) => void;

export type TimelineCollectionKeyDown = (
  event: ReactKeyboardEvent<HTMLInputElement>,
  target: TimelineCollectionTarget,
  fieldKey: CollectionFieldKey,
  draftKey: CollectionDraftKey,
) => void;

/** The Inspector shows a saved record only, so its row has an identifier. */
export type TimelineCollectionPlacement =
  | { readonly surface: "grid"; readonly row: WorkbookRow }
  | { readonly surface: "inspector"; readonly row: CommittedWorkbookRow };

export type RenderTimelineCollectionInput = (
  placement: TimelineCollectionPlacement,
  binding: TimelineCollectionBinding,
  focusTargetRef?:
    | ((element: GridEditorFocusTarget | null) => void)
    | undefined,
) => ReactNode;

export type RenderTimelineGridEditor = (
  row: WorkbookRow,
  binding: TimelineScalarBinding,
  closeGridEditor?: ((commit: boolean, draftValue: string) => void) | undefined,
  focusTargetRef?:
    | ((element: GridEditorFocusTarget | null) => void)
    | undefined,
  onControlledDraftChange?:
    | ((
        value: string,
        options?: { readonly advanceRevision?: boolean },
      ) => void)
    | undefined,
) => ReactNode;

export type RenderTimelineScalarCell = (
  row: WorkbookRow,
  binding: TimelineScalarBinding,
) => ReactNode;

export type TimelineWorkbookRenderers = {
  readonly renderTimelineCollectionInput: RenderTimelineCollectionInput;
  readonly renderTimelineGridEditor: RenderTimelineGridEditor;
  readonly timelineBindingLabel: (fieldKey: string) => string;
  readonly timelineColumns: readonly GridColumn<WorkbookRow>[];
};
