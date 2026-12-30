import { describe, expect, expectTypeOf, it } from "vitest";

import {
  reportBuilderBlockTestId,
  reportBuilderColumnTestId,
  reportBuilderDeckTestId,
  reportBuilderDrawingPartTestId,
  reportBuilderEvidenceTestId,
  reportBuilderExportTestId,
  reportBuilderImagePartTestId,
  reportBuilderRecordTestId,
  reportBuilderRowTestId,
  reportBuilderSlideTestId,
  reportBuilderTestId,
} from "./index";

const reportBuilderSelectors = [
  "tab",
  "workspace",
  "live-region",
  "status",
  "deck-list",
  "deck-list-empty",
  "deck-list-more",
  "deck-create",
  "deck-create-dialog",
  "deck-create-title",
  "deck-create-empty",
  "deck-create-starter-deck",
  "deck-create-starter-slide",
  "deck-create-starter",
  "deck-create-submit",
  "deck-create-cancel",
  "deck-retire-dialog",
  "deck-retire-confirm",
  "deck-retire-cancel",
  "deck",
  "header",
  "back",
  "title",
  "title-input",
  "save-state",
  "save-announcement",
  "save-problem",
  "undo",
  "redo",
  "present",
  "export",
  "past-exports",
  "ribbon",
  "slide-menu",
  "slide-context-menu",
  "slide-list",
  "slide-add",
  "slide-add-starter",
  "refusal",
  "canvas",
  "canvas-slide",
  "canvas-text-editor",
  "text-bold",
  "text-italic",
  "text-code",
  "text-bullets",
  "text-numbers",
  "text-code-block",
  "text-strip",
  "text-table",
  "text-badge",
  "text-swatch",
  "text-language",
  "text-color",
  "text-start",
  "text-table-parts",
  "text-column-width",
  "text-done",
  "slide-title-input",
  "notes",
  "step-previous",
  "step-next",
  "step-status",
  "step-menu",
  "dim",
  "changed-menu",
  "changed-compare",
  "changed-comparison",
  "conflict-view",
  "conflict-differences",
  "drawer",
  "drawer-close",
  "block-open",
  "block-menu",
  "column-menu",
  "row-menu",
  "block-controls",
  "block-add-text",
  "block-add-diagram",
  "block-add-image",
  "diagram-editor",
  "diagram-text",
  "diagram-line-mark",
  "image-drawing",
  "diagram-error",
  "diagram-small-text",
  "diagram-text-only",
  "diagram-split",
  "crop-x",
  "crop-y",
  "crop-width",
  "crop-height",
  "crop-reset",
  "image-use-new-file",
  "image-parts",
  "image-draw",
  "image-highlight",
  "image-arrow",
  "image-label",
  "image-cover",
  "image-color",
  "image-step",
  "image-delete",
  "image-label-input",
  "incident-open",
  "incident-panel",
  "incident-kind",
  "incident-search",
  "incident-results",
  "incident-more",
  "incident-attached",
  "incident-select-shown",
  "incident-draft-map",
  "insert-menu",
  "drawing",
  "drawing-outline",
  "drawing-edit",
  "drawing-done",
  "drawing-add-box",
  "drawing-add-group",
  "drawing-connect",
  "drawing-label",
  "drawing-label-input",
  "drawing-shape",
  "drawing-color",
  "drawing-line",
  "drawing-delete",
  "drawing-step",
  "drawing-dim",
  "drawing-arrange",
  "export-panel",
  "export-pages-slides",
  "export-pages-steps",
  "export-start",
  "export-progress",
  "export-result",
  "export-failure",
  "export-history",
  "presenting",
] as const;

describe("@cartulary/ui-contracts report builder selectors", () => {
  it("preserves every closed report builder selector in exact order", () => {
    // The list must be exactly the selector vocabulary.
    expectTypeOf<(typeof reportBuilderSelectors)[number]>().toEqualTypeOf<
      Parameters<typeof reportBuilderTestId>[0]
    >();
    expect(reportBuilderSelectors.map(reportBuilderTestId)).toEqual(
      reportBuilderSelectors.map((selector) => `report-builder-${selector}`),
    );
  });

  it("names decks, slides, blocks, evidence, exports and starters by their own identifiers, with an action after", () => {
    expect(reportBuilderDeckTestId("deck/1")).toBe(
      "report-builder-deck-deck%2F1",
    );
    expect(reportBuilderDeckTestId("deck/1", "rename-input")).toBe(
      "report-builder-deck-deck%2F1-rename-input",
    );
    expect(reportBuilderSlideTestId("s 1", "keep-theirs")).toBe(
      "report-builder-slide-s%201-keep-theirs",
    );
    expect(reportBuilderBlockTestId("b:1")).toBe("report-builder-block-b%3A1");
    expect(reportBuilderBlockTestId("b:1", "crop")).toBe(
      "report-builder-block-b%3A1-crop",
    );
    expect(reportBuilderBlockTestId("b:1", "step")).toBe(
      "report-builder-block-b%3A1-step",
    );
    expect(reportBuilderSlideTestId("s 1", "copy-dim")).toBe(
      "report-builder-slide-s%201-copy-dim",
    );
    expect(reportBuilderSlideTestId("s 1", "changed")).toBe(
      "report-builder-slide-s%201-changed",
    );
    expect(reportBuilderBlockTestId("b:1", "changed")).toBe(
      "report-builder-block-b%3A1-changed",
    );
    expect(reportBuilderBlockTestId("b:1", "use-new-file")).toBe(
      "report-builder-block-b%3A1-use-new-file",
    );
    expect(reportBuilderEvidenceTestId("record/1")).toBe(
      "report-builder-evidence-record%2F1",
    );
    expect(reportBuilderRecordTestId("record/1")).toBe(
      "report-builder-record-record%2F1",
    );
    expect(reportBuilderRecordTestId("record/1", "insert")).toBe(
      "report-builder-record-record%2F1-insert",
    );
    expect(reportBuilderRecordTestId("record/1", "select")).toBe(
      "report-builder-record-record%2F1-select",
    );
    expect(reportBuilderRecordTestId("record/1", "update")).toBe(
      "report-builder-record-record%2F1-update",
    );
    expect(reportBuilderRecordTestId("record/1", "keep")).toBe(
      "report-builder-record-record%2F1-keep",
    );
    expect(reportBuilderExportTestId("export 1", "download")).toBe(
      "report-builder-export-export%201-download",
    );
    expect(reportBuilderDrawingPartTestId("b:1", "box", "WS 207")).toBe(
      "report-builder-drawing-b%3A1-box-WS%20207",
    );
    expect(reportBuilderDrawingPartTestId("b:1", "arrow", "3")).toBe(
      "report-builder-drawing-b%3A1-arrow-3",
    );
    expect(reportBuilderDrawingPartTestId("b:1", "box", "n1", "step")).toBe(
      "report-builder-drawing-b%3A1-box-n1-step",
    );
    // An image's marks and covers are counted from 1 in their lists.
    expect(reportBuilderImagePartTestId("b:1", "mark", 0)).toBe(
      "report-builder-image-b%3A1-mark-1",
    );
    expect(reportBuilderImagePartTestId("b:1", "cover", 2, "resize")).toBe(
      "report-builder-image-b%3A1-cover-3-resize",
    );
    expect(() => reportBuilderImagePartTestId("b:1", "mark", -1)).toThrow();
  });

  it("names rows and columns by their slide and places counted from 1", () => {
    expect(reportBuilderRowTestId("s/1", 2)).toBe("report-builder-row-s%2F1-2");
    expect(reportBuilderRowTestId("s/1", 2, "size")).toBe(
      "report-builder-row-s%2F1-2-size",
    );
    expect(reportBuilderColumnTestId("s/1", 2, 3)).toBe(
      "report-builder-column-s%2F1-2-3",
    );
    expect(reportBuilderColumnTestId("s/1", 2, 3, "grow")).toBe(
      "report-builder-column-s%2F1-2-3-grow",
    );
  });

  it("fails closed for an empty identifier or a place that is not a positive whole number", () => {
    expect(() => reportBuilderDeckTestId("")).toThrow();
    expect(() => reportBuilderSlideTestId("")).toThrow();
    expect(() => reportBuilderBlockTestId("")).toThrow();
    for (const place of [0, -1, 1.5, Number.NaN])
      expect(() => reportBuilderRowTestId("s", place)).toThrow(
        "row must be a positive safe integer",
      );
    expect(() => reportBuilderColumnTestId("s", 1, 0)).toThrow(
      "column must be a positive safe integer",
    );
  });
});
