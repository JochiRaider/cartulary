import {
  gridCellPrimaryStateAttribute,
  rowCellTestId,
} from "@cartulary/ui-contracts";
import { expect, type Locator, type Page } from "@playwright/test";

/** Unsaved work shown on a committed cell whose editor has closed. */
export type CellWriteMarker = "pending" | "invalid" | "conflicted";

/** The grid cell that holds a committed record's field. */
export function committedGridCell(
  page: Page,
  recordId: string,
  fieldKey: string,
): Locator {
  return page
    .getByTestId(rowCellTestId(recordId, fieldKey))
    .locator("xpath=ancestor::*[@role='gridcell'][1]");
}

/**
 * The cell carries its write: `pending` from queue admission until the server
 * answers, `invalid` once a rejection names it, `conflicted` while a same-field
 * conflict is unresolved.
 */
export async function expectCellWriteMarker(
  cell: Locator,
  marker: CellWriteMarker,
) {
  await expect(cell).toHaveAttribute(gridCellPrimaryStateAttribute, marker);
}

/**
 * The cell carries no write: its last one was accepted, corrected or
 * discarded. A closed editor does not show this, because an editor closes at
 * queue admission.
 */
export async function expectCellWriteSettled(cell: Locator) {
  await expect(cell).not.toHaveAttribute(
    gridCellPrimaryStateAttribute,
    /^(?:pending|invalid|conflicted)$/,
  );
}
