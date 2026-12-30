// The commands that work on a table by its cells (Report Composition
// REQ-RC-109, Design §13.2). Each leaves the cells it does not name, the
// headings and the other columns' widths as they were. No cell spans places,
// so a row's place in the table is its index and a cell's is its column.

import type { Node as EditorNode, Fragment } from "prosemirror-model";
import {
  type Selection,
  TextSelection,
  type Transaction,
} from "prosemirror-state";
import { CellSelection, cellAround, nextCell } from "prosemirror-tables";

import type { TableCommand } from "../textForms";
import { cellOf, nodes } from "./slideTextDocument";
import { withColumnPercent } from "./tableWidths";

/** The table the caret or the selected cells are in. */
export interface TablePlace {
  readonly table: EditorNode;
  readonly pos: number;
  /** The caret's cell, or the cell a selection of cells ends in. */
  readonly row: number;
  readonly column: number;
  /** The selected cells; `bottom` and `right` are behind the last. */
  readonly top: number;
  readonly bottom: number;
  readonly left: number;
  readonly right: number;
}

/** Null unless the selection is cells of one table or text in one cell. */
export function tablePlace(selection: Selection): TablePlace | null {
  const isCells = selection instanceof CellSelection;
  if (!isCells && !(selection instanceof TextSelection)) return null;
  const one = isCells ? selection.$anchorCell : cellAround(selection.$anchor);
  const other = isCells ? selection.$headCell : cellAround(selection.$head);
  if (!one || !other || (!isCells && one.pos !== other.pos)) return null;
  // The document holds the table, the table its rows and a row its cells.
  const [row, column] = [other.index(1), other.index(2)];
  return {
    table: one.node(1),
    pos: one.before(1),
    row,
    column,
    top: Math.min(one.index(1), row),
    bottom: Math.max(one.index(1), row) + 1,
    left: Math.min(one.index(2), column),
    right: Math.max(one.index(2), column) + 1,
  };
}

const widthsOf = (table: EditorNode) => table.attrs.widths as readonly number[];

/** The place in front of a row, or behind the last one. */
function rowAt(table: EditorNode, pos: number, row: number): number {
  let at = pos + 1;
  for (const { nodeSize } of table.children.slice(0, row)) at += nodeSize;
  return at;
}

/** The place in front of a cell, or behind the last one of its row. */
function cellAt(
  table: EditorNode,
  pos: number,
  row: number,
  column: number,
): number {
  let at = rowAt(table, pos, row) + 1;
  for (const { nodeSize } of table.child(row).children.slice(0, column))
    at += nodeSize;
  return at;
}

/** Puts the caret at the end of a cell's text. */
export function caretInCell(
  tr: Transaction,
  pos: number,
  row: number,
  column: number,
): Transaction {
  const table = tr.doc.nodeAt(pos);
  if (!table) return tr;
  return tr.setSelection(
    TextSelection.create(tr.doc, cellAt(table, pos, row, column + 1) - 2),
  );
}

const emptyRow = (columns: number) =>
  nodes.row.create(
    null,
    Array.from({ length: columns }, () => cellOf()),
  );

const addRow = (tr: Transaction, { table, pos }: TablePlace, row: number) =>
  tr.insert(rowAt(table, pos, row), emptyRow(widthsOf(table).length));

/** Adds an empty column as wide as the one it is put beside. */
function addColumn(
  tr: Transaction,
  { table, pos }: TablePlace,
  column: number,
  beside: number,
): Transaction {
  const widths = widthsOf(table);
  for (let row = table.childCount - 1; row >= 0; row -= 1)
    tr.insert(cellAt(table, pos, row, column), cellOf());
  return tr.setNodeAttribute(pos, "widths", [
    ...widths.slice(0, column),
    widths[beside] ?? 1,
    ...widths.slice(column),
  ]);
}

/** An empty paragraph takes the table's place, for the caret. */
function removeTable(tr: Transaction, { table, pos }: TablePlace) {
  tr.replaceWith(pos, pos + table.nodeSize, nodes.paragraph.create());
  return tr.setSelection(TextSelection.create(tr.doc, pos + 1));
}

function removeRows(tr: Transaction, place: TablePlace): Transaction {
  const { table, pos, top, bottom, column } = place;
  const left = table.childCount - (bottom - top);
  if (left === 0) return removeTable(tr, place);
  tr.delete(rowAt(table, pos, top), rowAt(table, pos, bottom));
  return caretInCell(tr, pos, Math.min(top, left - 1), column);
}

function removeColumns(tr: Transaction, place: TablePlace): Transaction {
  const { table, pos, left, right, row: caretRow } = place;
  const widths = widthsOf(table).filter(
    (_, column) => column < left || column >= right,
  );
  if (widths.length === 0) return removeTable(tr, place);
  for (let row = table.childCount - 1; row >= 0; row -= 1)
    tr.delete(cellAt(table, pos, row, left), cellAt(table, pos, row, right));
  tr.setNodeAttribute(pos, "widths", widths);
  return caretInCell(tr, pos, caretRow, Math.min(left, widths.length - 1));
}

/** Carries out a table command; null without a caret or cells in a table. */
export function tableTransaction(
  tr: Transaction,
  command: TableCommand,
): Transaction | null {
  const place = tablePlace(tr.selection);
  if (!place) return null;
  const { table, pos, top, bottom, left, right, column } = place;
  switch (command.kind) {
    case "row_above":
      return addRow(tr, place, top);
    case "row_below":
      return addRow(tr, place, bottom);
    case "column_left":
      return addColumn(tr, place, left, left);
    case "column_right":
      return addColumn(tr, place, right, right - 1);
    case "remove_rows":
      return removeRows(tr, place);
    case "remove_columns":
      return removeColumns(tr, place);
    case "header_row":
      return tr.setNodeAttribute(pos, "header", !table.attrs.header);
    case "column_width":
      return tr.setNodeAttribute(
        pos,
        "widths",
        withColumnPercent(widthsOf(table), column, command.percent),
      );
  }
}

/** Moves the caret to the next cell (`1`), row by row, or to the one before
 * (`-1`). Behind the last cell it adds a row; null before the first cell and
 * outside a table. */
export function toCell(tr: Transaction, direction: 1 | -1): Transaction | null {
  const place = tablePlace(tr.selection);
  if (!place) return null;
  const { table, pos, row, column } = place;
  const columns = widthsOf(table).length;
  const next = row * columns + column + direction;
  if (next < 0) return null;
  if (next === table.childCount * columns) addRow(tr, place, table.childCount);
  return caretInCell(tr, pos, Math.floor(next / columns), next % columns);
}

/** What an arrow does to selected cells: the caret goes to the start or the
 * end of the text of the cell the selection ends in. With `extend` they stay
 * selected where the table has no further cell. Null where nothing of this
 * is so. */
export function leaveCells(
  tr: Transaction,
  axis: "horiz" | "vert",
  direction: 1 | -1,
  extend: boolean,
): Transaction | null {
  const { selection } = tr;
  if (!(selection instanceof CellSelection)) return null;
  const { $headCell } = selection;
  if (extend) return nextCell($headCell, axis, direction) ? null : tr;
  const { pos, nodeAfter } = $headCell;
  return tr.setSelection(
    TextSelection.create(
      tr.doc,
      direction < 0 ? pos + 2 : pos + (nodeAfter?.nodeSize ?? 0) - 2,
    ),
  );
}

/** Empties the selected cells and keeps them, and their selection. */
export function emptyCells(tr: Transaction): Transaction {
  const { selection } = tr;
  const texts: (readonly [from: number, to: number])[] = [];
  if (selection instanceof CellSelection)
    selection.forEachCell((cell, pos) => {
      texts.push([pos + 2, pos + cell.nodeSize - 2]);
    });
  for (const [from, to] of texts.sort((one, other) => other[0] - one[0]))
    if (from < to) tr.delete(from, to);
  return tr;
}

/** The text of cells, in rows of one length. */
export type CellTexts = readonly (readonly Fragment[])[];

export const cellTexts = (table: EditorNode): CellTexts =>
  table.children.map((row) =>
    row.children.map((cell) => cell.child(0).content),
  );

/** Puts texts in the cells from the first selected one on, to the right and
 * below, and adds the rows and columns they need. */
export function fillCells(tr: Transaction, texts: CellTexts): Transaction {
  const place = tablePlace(tr.selection);
  if (!place) return tr;
  const { table, pos, top, left } = place;
  const widths = widthsOf(table);
  const bottom = top + texts.length;
  const right = left + (texts[0]?.length ?? 0);
  const rows = Array.from(
    { length: Math.max(table.childCount, bottom) },
    (_, row) =>
      nodes.row.create(
        null,
        Array.from({ length: Math.max(widths.length, right) }, (_, column) => {
          const text = texts[row - top]?.[column - left];
          return text
            ? cellOf(text)
            : (table.maybeChild(row)?.maybeChild(column) ?? cellOf());
        }),
      ),
  );
  const wider = rows[0]?.childCount ?? 0;
  tr.replaceWith(
    pos,
    pos + table.nodeSize,
    nodes.table.create(
      {
        ...table.attrs,
        widths: Array.from(
          { length: wider },
          (_, column) => widths[column] ?? widths.at(-1),
        ),
      },
      rows,
    ),
  );
  return caretInCell(tr, pos, bottom - 1, right - 1);
}

/** Puts a table where the caret is in a paragraph, whose text before and
 * after the caret stays before and after the table. */
export function insertTable(tr: Transaction, table: EditorNode): Transaction {
  const { $from } = tr.selection;
  const { parent, parentOffset } = $from;
  let pos = $from.before();
  if (parent.content.size === 0) tr.replaceWith(pos, $from.after(), table);
  else {
    if (parentOffset === parent.content.size) pos = $from.after();
    else if (parentOffset > 0) {
      tr.split($from.pos);
      pos = $from.pos + 1;
    }
    tr.insert(pos, table);
  }
  return caretInCell(
    tr,
    pos,
    table.childCount - 1,
    table.child(0).childCount - 1,
  );
}
