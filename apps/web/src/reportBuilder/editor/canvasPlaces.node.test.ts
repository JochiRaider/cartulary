import type { Slide } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import { diagram, text } from "../model/deckModelTestSupport";
import {
  addPlace,
  blockMovedMessage,
  blockMoveTarget,
  columnResize,
  defaultColumn,
} from "./canvasPlaces";

const findings: Slide = {
  slide_id: "s_1",
  title: "",
  notes: "",
  rows: [
    {
      height: null,
      columns: [
        { width: 6, blocks: [text("b_1"), text("b_2")] },
        { width: 6, blocks: [diagram("b_3")] },
      ],
    },
    { height: null, columns: [{ width: 12, blocks: [text("b_4")] }] },
  ],
};

describe("canvas places", () => {
  it("works in the first empty column when nothing is selected, else the first column", () => {
    expect(defaultColumn(findings)).toEqual({ row: 0, column: 0 });
    const withEmpty: Slide = {
      ...findings,
      rows: [
        ...findings.rows,
        {
          height: null,
          columns: [
            { width: 6, blocks: [text("b_5")] },
            { width: 6, blocks: [] },
          ],
        },
      ],
    };
    expect(defaultColumn(withEmpty)).toEqual({ row: 2, column: 1 });
  });

  it("adds a block after the selected block, else at the end of the column", () => {
    expect(
      addPlace(
        findings,
        { row: 0, column: 0, index: 0 },
        { row: 0, column: 0 },
      ),
    ).toEqual({ row: 0, column: 0, index: 1 });
    expect(addPlace(findings, null, { row: 0, column: 1 })).toEqual({
      row: 0,
      column: 1,
      index: 1,
    });
  });

  it("finds each keyboard move's target and none at an edge", () => {
    const first = { row: 0, column: 0, index: 0 };
    const second = { row: 0, column: 0, index: 1 };
    expect(blockMoveTarget(findings, first, "move-earlier")).toBeNull();
    expect(blockMoveTarget(findings, first, "move-later")).toEqual(second);
    expect(blockMoveTarget(findings, second, "move-later")).toBeNull();
    expect(blockMoveTarget(findings, second, "move-earlier")).toEqual(first);
    expect(blockMoveTarget(findings, first, "move-previous-column")).toBeNull();
    expect(blockMoveTarget(findings, first, "move-next-column")).toEqual({
      row: 0,
      column: 1,
      index: 1,
    });
    expect(
      blockMoveTarget(
        findings,
        { row: 0, column: 1, index: 0 },
        "move-next-column",
      ),
    ).toBeNull();
    expect(blockMoveTarget(findings, first, "move-previous-row")).toBeNull();
    // To the end of the nearest column of the next row.
    expect(
      blockMoveTarget(
        findings,
        { row: 0, column: 1, index: 0 },
        "move-next-row",
      ),
    ).toEqual({ row: 1, column: 0, index: 1 });
    expect(
      blockMoveTarget(
        findings,
        { row: 1, column: 0, index: 0 },
        "move-previous-row",
      ),
    ).toEqual({ row: 0, column: 0, index: 2 });
    expect(
      blockMoveTarget(
        findings,
        { row: 1, column: 0, index: 0 },
        "move-next-row",
      ),
    ).toBeNull();
  });

  it("widens and narrows a column against its right neighbour, or its left one when last", () => {
    expect(columnResize(findings, { row: 0, column: 0 }, 1)).toEqual({
      boundary: 0,
      delta: 1,
    });
    expect(columnResize(findings, { row: 0, column: 0 }, -1)).toEqual({
      boundary: 0,
      delta: -1,
    });
    expect(columnResize(findings, { row: 0, column: 1 }, 1)).toEqual({
      boundary: 0,
      delta: -1,
    });
    expect(columnResize(findings, { row: 0, column: 1 }, -1)).toEqual({
      boundary: 0,
      delta: 1,
    });
    expect(columnResize(findings, { row: 1, column: 0 }, 1)).toBeNull();
    expect(columnResize(findings, { row: 1, column: 0 }, -1)).toBeNull();
    const narrow: Slide = {
      ...findings,
      rows: [
        {
          height: null,
          columns: [
            { width: 1, blocks: [] },
            { width: 11, blocks: [] },
          ],
        },
      ],
    };
    expect(columnResize(narrow, { row: 0, column: 0 }, -1)).toBeNull();
    expect(columnResize(narrow, { row: 0, column: 1 }, 1)).toBeNull();
  });

  it("announces a moved block's row and column, with its position when the column holds others", () => {
    expect(
      blockMovedMessage(
        findings,
        { row: 0, column: 0, index: 0 },
        { row: 0, column: 1, index: 1 },
      ),
    ).toBe("Block moved to column 2 of row 1, position 2 of 2");
    expect(
      blockMovedMessage(
        findings,
        { row: 0, column: 0, index: 1 },
        { row: 0, column: 0, index: 0 },
      ),
    ).toBe("Block moved to column 1 of row 1, position 1 of 2");
    const lone: Slide = {
      ...findings,
      rows: [
        ...findings.rows,
        { height: null, columns: [{ width: 12, blocks: [] }] },
      ],
    };
    expect(
      blockMovedMessage(
        lone,
        { row: 0, column: 1, index: 0 },
        { row: 2, column: 0, index: 0 },
      ),
    ).toBe("Block moved to column 1 of row 3");
  });
});
