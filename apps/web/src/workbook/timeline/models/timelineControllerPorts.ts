import type {
  GridCellAnchor,
  GridEditCommitResult,
  GridPasteTargetResolution,
} from "@cartulary/grid-adapter";
import type { SheetRef } from "../../../shared/sheetRef";
import type {
  CollectionDraftKey,
  CollectionFieldKey,
  RowValues,
  TimelineScalarEditorSurface,
} from "./timelineFieldRegistry";
import type { TimelineCollectionTarget, WorkbookRow } from "./timelineRowModel";

export type TimelineMutableRef<T> = {
  current: T;
};

export type TimelineRowsUpdater = (current: WorkbookRow[]) => WorkbookRow[];

export type TimelineCommittedRecordIdleResult = {
  readonly row: WorkbookRow | null;
  readonly rowVersion: number;
};

/**
 * Committed record evidence that outlives presentation. Admitted record actions
 * prepare through it, so a sheet switch cannot cancel them (REQ-03-100).
 */
export type TimelineRetainedRecordPort = {
  /** Settles after earlier writes to the record; null when cancelled. */
  readonly committedRecord: (
    recordId: string,
    signal: AbortSignal,
  ) => Promise<{ readonly row: WorkbookRow | null } | null>;
  /** Unsaved grid or Inspector authoring differs from the committed row. */
  readonly hasLocalAuthoring: (committed: WorkbookRow) => boolean;
};

export type TimelineCommittedInspectorRecords = {
  readonly currentCommittedTimelineRow: (
    recordId: string,
  ) => WorkbookRow | null;
  readonly retainInspectorRecord: (recordId: string | null) => void;
};

/** A Review owner retains this scope until Inspector mention focus settles. */
export type DisclosureReviewNavigationScope = {
  readonly signal: AbortSignal;
  readonly isCurrent: () => boolean;
  readonly runOwnedFocus: (focus: () => boolean) => boolean;
  readonly settle: (focused: boolean) => void;
};

export type TimelineRowContextMenuPosition = {
  readonly x: number;
  readonly y: number;
};

export type TimelineRowStoreCommands = {
  readonly replaceRows: (rows: WorkbookRow[]) => void;
  readonly updateRows: (updater: TimelineRowsUpdater) => void;
};

export type TimelinePasteTargetResolution = {
  readonly anchor: GridCellAnchor | null;
  readonly targetResolution: GridPasteTargetResolution;
};

export type TimelineScalarSaveOptions = {
  readonly allowZeroFieldCreate?: boolean | undefined;
  readonly continueOnFreshDraft: boolean;
  /**
   * The caller leaves the creation row for the next one, which exists only
   * once this row's create is accepted: the accepted create gives that row's
   * same field the focus, unless the analyst has done something newer.
   */
  readonly departsToNextCreationRow?: boolean;
  readonly surface: TimelineScalarEditorSurface;
  /** The value is the text an editor opened with: there is nothing to write. */
  readonly untouched?: boolean | undefined;
};

export type TimelineRowMutationEditorPort = {
  readonly activateEdit: (input: {
    readonly fieldKey: string;
    readonly recordId: string;
    readonly value: unknown;
    readonly selectionRange?:
      | { readonly start: number; readonly end: number }
      | undefined;
  }) => void;
  readonly cancelEdit: (input: {
    readonly fieldKey: string;
    readonly recordId: string;
  }) => void;
  readonly focus: (input: {
    readonly fieldKey: string;
    readonly recordId: string;
  }) => void;
};

/** Caller-owned admission intent; retained capture is constructed by the driver. */
export type TimelineReplayAdmissionContext = {
  /** Where the analyst authored what this admission carries. */
  surface: TimelineScalarEditorSurface;
  rowSnapshot: WorkbookRow;
  continueOnFreshDraft: boolean;
  detectAutoResolution: boolean;
  viewportContinuityToken: number | undefined;
};

/**
 * A unit holds every write that joined it, so it has no surface of its own:
 * each captured draft names where its field was authored.
 */
export type TimelineReplayContext = Omit<
  TimelineReplayAdmissionContext,
  "surface"
> & {
  capturePredecessor?: string;
  draftRevisions: ReadonlyMap<string, number>;
  sheetRef: SheetRef;
};

export type TimelineCollectionSaveOptions = {
  /**
   * The caller moves focus itself once the save is admitted, so the save
   * restores no viewport or focus of its own after acceptance.
   */
  readonly callerDeparts?: boolean;
  /**
   * The caller leaves the creation row for the next one, which exists only
   * once this row's create is accepted: the accepted create gives that row's
   * same field the focus, unless the analyst has done something newer.
   */
  readonly departsToNextCreationRow?: boolean;
};

/**
 * Source-owned saves, shared by keyboard departure, paste and local Find. Each
 * answers at once: the queue took the write, or the reason it did not.
 */
export type TimelineQueueScalarSave = (
  rowKey: string,
  field: keyof RowValues,
  options: TimelineScalarSaveOptions,
  currentValue?: string,
) => GridEditCommitResult;
/** Discards a cell's value that was rejected or refused, if there is one. */
export type TimelineDiscardUnsavedWrite = (
  rowKey: string,
  fieldKey: string,
) => void;
export type TimelineQueueCollectionSave = (
  target: TimelineCollectionTarget,
  field: CollectionFieldKey,
  draft: CollectionDraftKey,
  currentValue?: string,
  options?: TimelineCollectionSaveOptions,
) => GridEditCommitResult;
