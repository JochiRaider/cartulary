import { describe, expect, it } from "vitest";

import {
  columnPercent,
  evenWidths,
  withColumnPercent,
  withEdgeAt,
} from "./tableWidths";

/** The part of the table each column takes. */
const parts = (widths: readonly number[]) => {
  const all = widths.reduce((sum, width) => sum + width, 0);
  return widths.map((width) => width / all);
};
const expectStorable = (widths: readonly number[], columns: number) => {
  expect(widths).toHaveLength(columns);
  for (const width of widths) {
    expect(Number.isInteger(width)).toBe(true);
    expect(width).toBeGreaterThanOrEqual(1);
    expect(width).toBeLessThanOrEqual(100);
  }
};

describe("the widths of a table's columns", () => {
  it("gives the caret's column the whole percent typed and leaves the others as wide as each other as they were", () => {
    expect(evenWidths(2)).toEqual([50, 50]);
    expect(evenWidths(12)).toEqual(Array(12).fill(8));
    expect(withColumnPercent([50, 50], 0, 30)).toEqual([3, 7]);
    for (const widths of [
      [50, 50],
      [1, 1, 1],
      [20, 30, 50],
      [7, 13, 29, 51],
      evenWidths(12),
    ])
      for (const [column] of widths.entries())
        for (let percent = 5; percent <= 80; percent += 5) {
          const set = withColumnPercent(widths, column, percent);
          expectStorable(set, widths.length);
          const name = `${widths} column ${column} at ${percent}`;
          expect(columnPercent(set, column), name).toBe(percent);
          const rest = 1 - (parts(set)[column] ?? 0);
          const was = 1 - (parts(widths)[column] ?? 0);
          parts(set).forEach((part, other) => {
            if (other !== column)
              expect(
                Math.abs(part / rest - (parts(widths)[other] ?? 0) / was),
                name,
              ).toBeLessThan(0.02);
          });
        }
  });

  it("keeps every column in the table, however wide or narrow one is set", () => {
    expect(withColumnPercent([100], 0, 40)).toEqual([100]);
    expect(withColumnPercent([50, 50], 0, 0)).toEqual([1, 99]);
    expect(withColumnPercent([50, 50], 0, 100)).toEqual([99, 1]);
    for (const percent of [-5, 0, 1, 50, 99, 100, 1000])
      expectStorable(withColumnPercent(evenWidths(12), 3, percent), 12);
  });

  it("moves width from one column to the next with the edge between them", () => {
    expect(withEdgeAt([50, 50], 0, 0.25)).toEqual([1, 3]);
    for (const widths of [
      [50, 50],
      [20, 30, 50],
      [7, 13, 29, 51],
    ])
      for (let column = 0; column < widths.length - 1; column += 1)
        for (let step = 0; step <= 20; step += 1) {
          const share = step / 20;
          const set = withEdgeAt(widths, column, share);
          expectStorable(set, widths.length);
          const [now, was] = [parts(set), parts(widths)];
          const room = (was[column] ?? 0) + (was[column + 1] ?? 0);
          now.forEach((part, other) => {
            const wanted =
              other === column
                ? room * share
                : other === column + 1
                  ? room * (1 - share)
                  : (was[other] ?? 0);
            // One at the end of its room still has the least width.
            expect(
              Math.abs(part - wanted),
              `${widths} edge ${column} at ${share}`,
            ).toBeLessThan(0.012);
          });
        }
  });
});
