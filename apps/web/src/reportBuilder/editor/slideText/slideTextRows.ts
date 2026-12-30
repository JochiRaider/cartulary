// Home, End and the arrows up and down beside a badge or a swatch and in a
// table. A badge is a box in the line, and Chromium takes the box for a line
// of its own: Home and End stop at it, and the arrows do not leave it. Between
// the cells of a table an arrow would go to the start of the text of the next
// cell, wherever the caret stood. Where the caret's row holds one, or the
// arrow goes from or to a cell, the editor therefore finds the row itself,
// from where the characters are drawn. Every other row is left to the browser.

import type { Node as EditorNode } from "prosemirror-model";
import { type Command, TextSelection } from "prosemirror-state";
import { nextCell } from "prosemirror-tables";
import type { EditorView } from "prosemirror-view";

import { isLabel, nodes } from "./slideTextDocument";
import {
  type EditorBlock,
  type EditorLine,
  editorBlocks,
} from "./slideTextLines";

type Direction = 1 | -1;

/** What is drawn at one height of a line: all of it, or what fits between
 * two places where it wraps. */
interface Row {
  readonly line: EditorLine;
  readonly from: number;
  readonly to: number;
}

/** The box of the character before (`-1`) or after a place of a line. One
 * that is not drawn has no box, and the one before it gives its own. */
function boxAt(view: EditorView, line: EditorLine, at: number, side: number) {
  let box = view.coordsAtPos(at, side);
  for (let place = at - 1; box.top === box.bottom && place >= line.from; )
    box = view.coordsAtPos(place--, side);
  return box;
}

/** The row of a line that the character on `side` of a place is in. */
function rowAt(
  view: EditorView,
  line: EditorLine,
  at: number,
  side: Direction,
): Row {
  const own = boxAt(view, line, at, side);
  const inRow = (place: number, facing: Direction) => {
    const box = boxAt(view, line, place, facing);
    // A badge is drawn smaller than the text beside it, and higher.
    const apart = Math.abs(box.top + box.bottom - own.top - own.bottom) / 2;
    return apart < Math.max(box.bottom - box.top, own.bottom - own.top) / 2;
  };
  const edge = (end: number, facing: Direction) => {
    if (inRow(end, facing)) return end;
    let [near, far] = [at, end];
    while (Math.abs(far - near) > 1) {
      const middle = (near + far) >> 1;
      if (inRow(middle, facing)) near = middle;
      else far = middle;
    }
    return near;
  };
  return { line, from: edge(line.from, 1), to: edge(line.to, -1) };
}

// Where text without spaces wraps, one place is the end of a row and the
// start of the next. A browser that End took there shows the end; this holds
// that place.
const rowEnds = new WeakMap<EditorView, number>();

/** The caret's row, and whether it holds a badge or a swatch. */
function caretRow(view: EditorView) {
  const { doc, selection } = view.state;
  const at = selection.head;
  const blocks = editorBlocks(doc);
  const line = blocks
    .flatMap((block) => block.lines)
    .find(({ from, to }) => at >= from && at <= to);
  const holds = ({ from, to }: { from: number; to: number }) => {
    let held = isLabel(selection.$head.parent);
    doc.nodesBetween(from, to, (node) => {
      held ||= isLabel(node);
    });
    return held;
  };
  if (!line) return null;
  const side: Direction = at === line.to || rowEnds.get(view) === at ? -1 : 1;
  const row = rowAt(view, line, at, side);
  return { row, blocks, side, lineHolds: holds(line), held: holds(row) };
}

/** The line above (`-1`) or below another: from cell to cell in a column, and
 * into a table in the column that `x` is in. */
function lineBeyond(
  view: EditorView,
  blocks: readonly EditorBlock[],
  line: EditorLine,
  direction: Direction,
  x: number,
): EditorLine | undefined {
  const near = (lines: readonly EditorLine[]) =>
    lines.at(direction < 0 ? -1 : 0);
  const lines = blocks[line.block]?.lines ?? [];
  const beside = lines[lines.indexOf(line) + direction];
  if (beside && beside.cell === line.cell) return beside;
  if (line.cell !== null) {
    const $cell = view.state.doc.resolve(line.cell);
    const next = nextCell($cell, "vert", direction)?.pos;
    if (next !== undefined)
      return near(lines.filter((other) => other.cell === next));
  }
  const block = blocks[line.block + direction];
  if (!block || block.node.type !== nodes.table)
    return near(block?.lines ?? []);
  const row = direction < 0 ? block.node.childCount - 1 : 0;
  const inRow = block.lines.filter(
    ({ cell }) =>
      cell !== null && view.state.doc.resolve(cell).index(1) === row,
  );
  const right = ({ cell }: EditorLine) =>
    (view.nodeDOM(cell ?? 0) as Element).getBoundingClientRect().right;
  const cell = (inRow.find((other) => x < right(other)) ?? inRow.at(-1))?.cell;
  return near(inRow.filter((other) => other.cell === cell));
}

function rowStart(doc: EditorNode, { line, from }: Row, head: number): number {
  const first = doc.resolve(from).nodeAfter;
  if (!first || !isLabel(first)) return from;
  // A badge in a list's margin stands where a marker would, so the text
  // starts behind it. From there the next Home goes to the badge.
  const behind = from + first.nodeSize;
  return first.type === nodes.badge &&
    line.own?.type === nodes.item &&
    from === line.from &&
    head > behind
    ? behind
    : from + 1;
}

/** The last place of a row. A place where a line wraps is shown at the start
 * of the next row, so there it is the one in front of the space or in the
 * badge that ends the row. Null when neither does. */
function rowEnd(doc: EditorNode, { line, to }: Row): number | null {
  if (to === line.to) return to;
  const last = doc.resolve(to).nodeBefore;
  return isLabel(last) || /\s$/.test(last?.text ?? "") ? to - 1 : null;
}

const select =
  (anchor: number, head: number, extend: boolean): Command =>
  (state, dispatch) => {
    const { doc, tr } = state;
    tr.setSelection(TextSelection.create(doc, extend ? anchor : head, head));
    dispatch?.(tr.scrollIntoView());
    return true;
  };

/** Home (`-1`) and End (`1`), and with `extend` the selection up to there. */
export const toRowEdge =
  (direction: Direction, extend = false): Command =>
  (state, dispatch, view) => {
    const place = view && caretRow(view);
    if (!view || !place?.lineHolds) return false;
    const { row, held } = place;
    const { anchor, head } = state.selection;
    if (direction < 0)
      return (
        held &&
        select(anchor, rowStart(state.doc, row, head), extend)(state, dispatch)
      );
    const at = rowEnd(state.doc, row);
    if (held && at !== null) return select(anchor, at, extend)(state, dispatch);
    // From the text that ends the row the browser finds the end itself, and
    // only it can show the caret there.
    rowEnds.set(view, row.to);
    if (held) select(anchor, row.to - 1, extend)(state, dispatch);
    return false;
  };

const graphemes = new Intl.Segmenter(undefined, { granularity: "grapheme" });

/** The place of a row that is drawn nearest to `x`. */
function nearest(view: EditorView, row: Row, x: number): number {
  const { line, from, to } = row;
  const places = [from];
  view.state.doc.nodesBetween(from, to, (node, pos) => {
    if (!node.isText) return;
    for (const { index } of graphemes.segment(node.text ?? ""))
      places.push(pos + index);
    places.push(pos + node.nodeSize);
  });
  if (to === line.to) places.push(to);
  let best = from;
  let least = Number.POSITIVE_INFINITY;
  for (const at of places) {
    // The place where the line wraps is shown on the next row.
    if (at < from || at > to || (at === to && to < line.to)) continue;
    const { left } = boxAt(view, line, at, at === to ? -1 : 1);
    const away = Math.abs(left - x);
    if (away >= least) continue;
    least = away;
    best = at;
  }
  return best;
}

// Where the arrows go down or up from, until the caret moves another way: a
// short row between two long ones does not draw it to the left.
const columns = new WeakMap<EditorView, { x: number; head: number }>();

/** The arrows up (`-1`) and down (`1`), and with `extend` the selection. */
export const toNextRow =
  (direction: Direction, extend = false): Command =>
  (state, dispatch, view) => {
    const place = view && caretRow(view);
    if (!view || !place) return false;
    const { row, blocks, side, held } = place;
    const { anchor, head } = state.selection;
    const kept = columns.get(view);
    const x =
      kept?.head === head ? kept.x : boxAt(view, row.line, head, side).left;
    const wraps =
      direction < 0 ? row.from > row.line.from : row.to < row.line.to;
    const line = wraps
      ? row.line
      : lineBeyond(view, blocks, row.line, direction, x);
    // Without a badge, a swatch or a table the browser finds the row.
    if (
      !held &&
      (wraps || (row.line.cell === null && !(line && line.cell !== null)))
    )
      return false;
    if (!line) return toRowEdge(direction, extend)(state, dispatch, view);
    const next = wraps
      ? rowAt(view, line, direction < 0 ? row.from : row.to, direction)
      : direction < 0
        ? rowAt(view, line, line.to, -1)
        : rowAt(view, line, line.from, 1);
    const at = nearest(view, next, x);
    columns.set(view, { x, head: at });
    return select(anchor, at, extend)(state, dispatch);
  };
