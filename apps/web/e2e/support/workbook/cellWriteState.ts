import {
  dataTestIdSelector,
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

/**
 * Records each text a committed cell shows, frame by frame, from this call
 * until `stop`, which returns them in order without repeats. A value that
 * returns for one frame is in the record, which a retried assertion would
 * miss.
 */
export async function recordCellText(
  page: Page,
  recordId: string,
  fieldKey: string,
) {
  const selector = dataTestIdSelector(rowCellTestId(recordId, fieldKey));
  await page.evaluate((selector) => {
    const records = window as unknown as Record<
      string,
      { running: boolean; readonly texts: string[] } | undefined
    >;
    const record = { running: true, texts: [] as string[] };
    records[selector] = record;
    const sample = () => {
      if (!record.running) return;
      const text = document.querySelector(selector)?.textContent;
      if (typeof text === "string" && record.texts.at(-1) !== text)
        record.texts.push(text);
      requestAnimationFrame(sample);
    };
    sample();
  }, selector);
  return {
    stop: () =>
      page.evaluate((selector) => {
        const record = (
          window as unknown as Record<
            string,
            { running: boolean; readonly texts: string[] } | undefined
          >
        )[selector];
        if (!record) throw new Error("No cell text was recorded");
        record.running = false;
        return [...record.texts];
      }, selector),
  };
}
