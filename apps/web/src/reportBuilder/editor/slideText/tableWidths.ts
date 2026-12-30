// The widths of a table's columns (Report Composition REQ-RC-100b): whole
// numbers from 1 to 100, of whose sum each column has its part of the table.

import { deckLimits } from "@cartulary/slide-kit";

const most = 100;
const sum = (values: readonly number[]) =>
  values.reduce((total, value) => total + value, 0);
const within = (value: number, low: number, high: number) =>
  Math.min(high, Math.max(low, value));

/** Equal widths for a new table. */
export const evenWidths = (columns: number): number[] =>
  Array<number>(columns).fill(Math.floor(most / columns));

/** The part of the table a column takes, in whole percent. */
export const columnPercent = (
  widths: readonly number[],
  column: number,
): number => Math.round((100 * (widths[column] ?? 0)) / sum(widths));

/**
 * The widths nearest to the parts of the table the columns are to take, which
 * are 1 together. Columns with one part have one width. A column named in
 * `exact` takes its part in whole percent, and the others what is left.
 */
function nearestWidths(parts: readonly number[], exact?: number): number[] {
  let best: number[] = [];
  let least = Number.POSITIVE_INFINITY;
  for (let total = 1; total <= most * deckLimits.tableColumns; total += 1) {
    const widths = parts.map((part) => Math.max(1, Math.round(part * total)));
    if (exact !== undefined) {
      const part = parts[exact] ?? 0;
      const others = sum(widths) - (widths[exact] ?? 0);
      widths[exact] = within(Math.round((others * part) / (1 - part)), 1, most);
    }
    if (Math.max(...widths) > most) break;
    const all = sum(widths);
    const off =
      Math.max(
        ...widths.map((width, column) =>
          Math.abs(width / all - (parts[column] ?? 0)),
        ),
      ) +
      (exact === undefined ||
      columnPercent(widths, exact) === Math.round(100 * (parts[exact] ?? 0))
        ? 0
        : 1);
    if (off < least - 1e-9) [best, least] = [widths, off];
  }
  return best;
}

/** Widths with which `column` takes `percent` of the table, or as much as
 * widths of 1 to 100 give it; the others share the rest as they did. */
export function withColumnPercent(
  widths: readonly number[],
  column: number,
  percent: number,
): number[] {
  if (widths.length === 1) return [...widths];
  const part = within(percent, 1, 99) / 100;
  const others = sum(widths) - (widths[column] ?? 0);
  return nearestWidths(
    widths.map((width, index) =>
      index === column ? part : ((1 - part) * width) / others,
    ),
    column,
  );
}

/** Widths with the edge after `column` moved, so that the column takes
 * `share` (0 to 1) of the room it has together with the next one. */
export function withEdgeAt(
  widths: readonly number[],
  column: number,
  share: number,
): number[] {
  const all = sum(widths);
  const room = ((widths[column] ?? 0) + (widths[column + 1] ?? 0)) / all;
  return nearestWidths(
    widths.map((width, index) =>
      index === column
        ? share * room
        : index === column + 1
          ? (1 - share) * room
          : width / all,
    ),
  );
}
