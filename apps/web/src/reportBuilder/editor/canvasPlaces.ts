// Places on a slide for the canvas's keyboard controls (design §13.2): the
// column the controls act on, where a new block goes, where each block move
// takes a block, which boundary a column's Wider and Narrower move, and the
// words announced after a move (design §14.2).

import type { Slide } from "@cartulary/slide-kit";

import type { BlockPlace } from "../model/deckEdits";

/** A column of a row, each counted from 0. */
export type ColumnPlace = { readonly row: number; readonly column: number };

export type BlockMove =
  | "move-earlier"
  | "move-later"
  | "move-previous-column"
  | "move-next-column"
  | "move-previous-row"
  | "move-next-row";

const columnOf = (slide: Slide, place: ColumnPlace) =>
  slide.rows[place.row]?.columns[place.column];

export const validColumn = (slide: Slide, place: ColumnPlace) =>
  columnOf(slide, place) !== undefined;

/** The first column without blocks, else the first column of the slide. */
export function defaultColumn(slide: Slide): ColumnPlace {
  for (const [row, { columns }] of slide.rows.entries())
    for (const [column, { blocks }] of columns.entries())
      if (blocks.length === 0) return { row, column };
  return { row: 0, column: 0 };
}

/**
 * Where an added block goes: right after the selected block, else at the
 * end of the chosen column.
 */
export function addPlace(
  slide: Slide,
  selected: BlockPlace | null,
  column: ColumnPlace,
): BlockPlace {
  if (selected !== null) return { ...selected, index: selected.index + 1 };
  return { ...column, index: columnOf(slide, column)?.blocks.length ?? 0 };
}

/** Where a keyboard move takes the block at `from`, or null at an edge. */
export function blockMoveTarget(
  slide: Slide,
  from: BlockPlace,
  move: BlockMove,
): BlockPlace | null {
  const row = slide.rows[from.row];
  const column = row?.columns[from.column];
  if (!row || !column) return null;
  // A block moved to another column or row goes to the end of it.
  const end = (place: ColumnPlace): BlockPlace | null => {
    const target = columnOf(slide, place);
    return target ? { ...place, index: target.blocks.length } : null;
  };
  const inRow = (rowIndex: number) => {
    const target = slide.rows[rowIndex];
    return target
      ? end({
          row: rowIndex,
          column: Math.min(from.column, target.columns.length - 1),
        })
      : null;
  };
  switch (move) {
    case "move-earlier":
      return from.index > 0 ? { ...from, index: from.index - 1 } : null;
    case "move-later":
      return from.index < column.blocks.length - 1
        ? { ...from, index: from.index + 1 }
        : null;
    case "move-previous-column":
      return from.column > 0
        ? end({ row: from.row, column: from.column - 1 })
        : null;
    case "move-next-column":
      return end({ row: from.row, column: from.column + 1 });
    case "move-previous-row":
      return from.row > 0 ? inRow(from.row - 1) : null;
    case "move-next-row":
      return inRow(from.row + 1);
  }
}

/**
 * The boundary a column's Wider (+1) or Narrower (-1) moves, as
 * `moveColumnBoundary` takes it: the one on the column's right, or on its
 * left for the last column, so each step is one a boundary drag makes.
 */
export function columnResize(
  slide: Slide,
  place: ColumnPlace,
  change: 1 | -1,
): { readonly boundary: number; readonly delta: number } | null {
  const columns = slide.rows[place.row]?.columns;
  const column = columns?.[place.column];
  if (!columns || !column) return null;
  const left = columns[place.column - 1];
  const right = columns[place.column + 1];
  if (change === 1) {
    if (right && right.width > 1) return { boundary: place.column, delta: 1 };
    if (left && left.width > 1)
      return { boundary: place.column - 1, delta: -1 };
    return null;
  }
  if (column.width <= 1) return null;
  if (right) return { boundary: place.column, delta: -1 };
  if (left) return { boundary: place.column - 1, delta: 1 };
  return null;
}

/**
 * The announcement after a block move completes (design §14.2): its new row
 * and column, and its position when the column holds more than it. No deck
 * text. `slide` is the slide before the move.
 */
export function blockMovedMessage(
  slide: Slide,
  from: BlockPlace,
  to: BlockPlace,
): string {
  const same = from.row === to.row && from.column === to.column;
  const count = (columnOf(slide, to)?.blocks.length ?? 0) + (same ? 0 : 1);
  const where = `Block moved to column ${to.column + 1} of row ${to.row + 1}`;
  return count > 1 ? `${where}, position ${to.index + 1} of ${count}` : where;
}
