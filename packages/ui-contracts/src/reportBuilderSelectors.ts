import type { StableTestId } from "./selectorCore";
import { encodedTestId, stableTestId } from "./selectorCore";

// Report builder selectors. Decks, slides, blocks, evidence records and
// exports are named by their own identifiers, never by a title, a position or
// a visible label (Design §13.2). Rows and columns have no identifier in the
// deck document, so they are named by their slide and place.

export type ReportBuilderSelector =
  | "tab"
  | "workspace"
  | "live-region"
  | "status"
  | "deck-list"
  | "deck-list-empty"
  | "deck-list-more"
  | "deck-create"
  | "deck-create-dialog"
  | "deck-create-title"
  | "deck-create-empty"
  | "deck-create-starter-deck"
  | "deck-create-starter-slide"
  | "deck-create-starter"
  | "deck-create-submit"
  | "deck-create-cancel"
  | "deck-retire-dialog"
  | "deck-retire-confirm"
  | "deck-retire-cancel"
  | "deck"
  | "header"
  | "back"
  | "title"
  | "title-input"
  | "save-state"
  | "save-announcement"
  | "save-problem"
  | "undo"
  | "redo"
  | "present"
  | "export"
  | "past-exports"
  | "ribbon"
  | "slide-menu"
  | "slide-context-menu"
  | "slide-list"
  | "slide-add"
  | "slide-add-starter"
  | "refusal"
  | "canvas"
  | "canvas-slide"
  | "canvas-text-editor"
  | "text-bold"
  | "text-italic"
  | "text-code"
  | "text-bullets"
  | "text-numbers"
  | "text-code-block"
  | "text-strip"
  | "text-table"
  | "text-badge"
  | "text-swatch"
  | "text-language"
  | "text-color"
  | "text-start"
  | "text-table-parts"
  | "text-column-width"
  | "text-done"
  | "slide-title-input"
  | "notes"
  | "step-previous"
  | "step-next"
  | "step-status"
  | "step-menu"
  | "dim"
  | "changed-menu"
  | "changed-compare"
  | "changed-comparison"
  | "conflict-view"
  | "conflict-differences"
  | "drawer"
  | "drawer-close"
  | "block-open"
  | "block-menu"
  | "column-menu"
  | "row-menu"
  | "block-controls"
  | "block-add-text"
  | "block-add-diagram"
  | "block-add-image"
  | "diagram-editor"
  | "diagram-text"
  | "diagram-line-mark"
  | "image-drawing"
  | "diagram-error"
  | "diagram-small-text"
  | "diagram-text-only"
  | "diagram-split"
  | "crop-x"
  | "crop-y"
  | "crop-width"
  | "crop-height"
  | "crop-reset"
  | "image-use-new-file"
  | "image-parts"
  | "image-draw"
  | "image-highlight"
  | "image-arrow"
  | "image-label"
  | "image-cover"
  | "image-color"
  | "image-step"
  | "image-delete"
  | "image-label-input"
  | "incident-open"
  | "incident-panel"
  | "incident-kind"
  | "incident-search"
  | "incident-results"
  | "incident-more"
  | "incident-attached"
  | "incident-select-shown"
  | "incident-draft-map"
  | "insert-menu"
  | "drawing"
  | "drawing-outline"
  | "drawing-edit"
  | "drawing-done"
  | "drawing-add-box"
  | "drawing-add-group"
  | "drawing-connect"
  | "drawing-label"
  | "drawing-label-input"
  | "drawing-shape"
  | "drawing-color"
  | "drawing-line"
  | "drawing-delete"
  | "drawing-step"
  | "drawing-dim"
  | "drawing-arrange"
  | "export-panel"
  | "export-pages-slides"
  | "export-pages-steps"
  | "export-start"
  | "export-progress"
  | "export-result"
  | "export-failure"
  | "export-history"
  | "presenting";

export type ReportBuilderDeckAction =
  | "open"
  | "rename"
  | "rename-input"
  | "rename-submit"
  | "rename-cancel"
  | "copy"
  | "retire";

export type ReportBuilderSlideAction =
  | "select"
  | "copy"
  | "delete"
  | "move-earlier"
  | "move-later"
  | "copy-dim"
  | "changed"
  | "keep-mine"
  | "keep-theirs";

export type ReportBuilderBlockAction =
  | "select"
  | "delete"
  | "move-earlier"
  | "move-later"
  | "move-previous-column"
  | "move-next-column"
  | "move-previous-row"
  | "move-next-row"
  | "height"
  | "crop"
  | "step"
  | "changed"
  | "use-new-file";

export type ReportBuilderPlaceAction =
  | "add"
  | "delete"
  | "move-earlier"
  | "move-later"
  | "size"
  | "grow"
  | "shrink";

export type ReportBuilderExportAction = "open" | "download" | "delete";

export function reportBuilderTestId(
  selector: ReportBuilderSelector,
): StableTestId {
  return stableTestId(`report-builder-${selector}`);
}

export function reportBuilderDeckTestId(
  compositionId: string,
  action?: ReportBuilderDeckAction,
): StableTestId {
  const deck = encodedTestId(
    "report-builder-deck",
    compositionId,
    "composition_id",
  );
  return stableTestId(action === undefined ? deck : `${deck}-${action}`);
}

export function reportBuilderSlideTestId(
  slideId: string,
  action?: ReportBuilderSlideAction,
): StableTestId {
  const slide = encodedTestId("report-builder-slide", slideId, "slide_id");
  return stableTestId(action === undefined ? slide : `${slide}-${action}`);
}

export function reportBuilderBlockTestId(
  blockId: string,
  action?: ReportBuilderBlockAction,
): StableTestId {
  const block = encodedTestId("report-builder-block", blockId, "block_id");
  return stableTestId(action === undefined ? block : `${block}-${action}`);
}

function placeOrdinal(value: number, name: string): number {
  if (!Number.isSafeInteger(value) || value < 1)
    throw new Error(`${name} must be a positive safe integer`);
  return value;
}

/** A row of a slide, counted from 1 in the slide's order. */
export function reportBuilderRowTestId(
  slideId: string,
  row: number,
  action?: ReportBuilderPlaceAction,
): StableTestId {
  const place = `${encodedTestId("report-builder-row", slideId, "slide_id")}-${placeOrdinal(row, "row")}`;
  return stableTestId(action === undefined ? place : `${place}-${action}`);
}

/** A column of a row of a slide, each counted from 1. */
export function reportBuilderColumnTestId(
  slideId: string,
  row: number,
  column: number,
  action?: ReportBuilderPlaceAction,
): StableTestId {
  const place = `${encodedTestId("report-builder-column", slideId, "slide_id")}-${placeOrdinal(row, "row")}-${placeOrdinal(column, "column")}`;
  return stableTestId(action === undefined ? place : `${place}-${action}`);
}

export function reportBuilderEvidenceTestId(recordId: string): StableTestId {
  return stableTestId(
    encodedTestId("report-builder-evidence", recordId, "record_id"),
  );
}

/** A box, group or arrow control of a flowchart in drawing editing. */
export function reportBuilderDrawingPartTestId(
  blockId: string,
  kind: "box" | "group" | "arrow",
  name: string,
  action?: "step",
): StableTestId {
  const drawing = encodedTestId("report-builder-drawing", blockId, "block_id");
  const part = encodedTestId(`${drawing}-${kind}`, name, kind);
  return stableTestId(action === undefined ? part : `${part}-${action}`);
}

/**
 * A mark or cover of an image block on the canvas, by its place in its list,
 * and its resize handle.
 */
export function reportBuilderImagePartTestId(
  blockId: string,
  kind: "mark" | "cover",
  index: number,
  action?: "resize",
): StableTestId {
  const image = encodedTestId("report-builder-image", blockId, "block_id");
  const part = `${image}-${kind}-${placeOrdinal(index + 1, kind)}`;
  return stableTestId(action === undefined ? part : `${part}-${action}`);
}

/**
 * An Incident panel result, its Insert menu button and selection, and a
 * changed record's `Update` and `Keep mine` items.
 */
export function reportBuilderRecordTestId(
  recordId: string,
  action?: "insert" | "select" | "update" | "keep",
): StableTestId {
  const record = encodedTestId("report-builder-record", recordId, "record_id");
  return stableTestId(action === undefined ? record : `${record}-${action}`);
}

export function reportBuilderExportTestId(
  exportId: string,
  action?: ReportBuilderExportAction,
): StableTestId {
  const exported = encodedTestId(
    "report-builder-export",
    exportId,
    "export_id",
  );
  return stableTestId(
    action === undefined ? exported : `${exported}-${action}`,
  );
}
