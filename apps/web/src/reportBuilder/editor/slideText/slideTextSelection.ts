// The ends of the edited text, all of it selected, and what a selection takes
// of a table. In a list the first thing drawn is a marker, which is not text,
// and Chromium neither moves a caret nor starts a selection in front of one.
// So the editor finds the text's ends in its own document and hands the
// browser places in the text.
//
// A selection takes text of one cell, or whole cells of one table (Design
// §13.2), or whole tables with text around them. It never takes a part of a
// table that is neither, so typing over a selection or deleting it cannot
// join the text of two cells or leave a row short of one.

import {
  type Node as EditorNode,
  type ResolvedPos,
  Slice,
} from "prosemirror-model";
import {
  AllSelection,
  Plugin,
  Selection,
  SelectionRange,
  TextSelection,
  type Transaction,
} from "prosemirror-state";
import {
  CellSelection,
  cellAround,
  inSameTable,
  tableEditingKey,
} from "prosemirror-tables";
import type { Mappable } from "prosemirror-transform";

import { isLabel, nodes } from "./slideTextDocument";

/** The first or last place of the text for a caret. In front of a badge or a
 * swatch the first is inside it, where a badge in a list's margin stays. */
export function textEnd(doc: EditorNode, direction: 1 | -1): number {
  const { $from } =
    direction < 0 ? Selection.atStart(doc) : Selection.atEnd(doc);
  return direction < 0 && isLabel($from.nodeAfter) ? $from.pos + 1 : $from.pos;
}

/** All of the text: shown from its first character to its last, and typed
 * over or deleted with every block it is in. */
export class WholeText extends Selection {
  constructor(doc: EditorNode) {
    super(doc.resolve(textEnd(doc, -1)), doc.resolve(textEnd(doc, 1)), [
      new SelectionRange(doc.resolve(0), doc.resolve(doc.content.size)),
    ]);
  }
  override replace(tr: Transaction, content = Slice.empty) {
    new AllSelection(tr.doc).replace(tr, content);
  }
  override map(doc: EditorNode): Selection {
    return new WholeText(doc);
  }
  override eq(other: Selection): boolean {
    return other instanceof WholeText;
  }
  override getBookmark() {
    const bookmark = {
      map: () => bookmark,
      resolve: (doc: EditorNode): Selection => new WholeText(doc),
    };
    return bookmark;
  }
  override toJSON() {
    return { type: "whole_text" };
  }
}

/** Text from outside a table into one, or from one table into another: shown
 * between its two places, and typed over or deleted with each table that one
 * of them is in. */
export class WithTables extends Selection {
  constructor($anchor: ResolvedPos, $head: ResolvedPos) {
    const doc = $anchor.node(0);
    const outside = ($at: ResolvedPos, side: "before" | "after") =>
      $at.depth > 0 && $at.node(1).type === nodes.table
        ? doc.resolve($at[side](1))
        : $at;
    const forward = $anchor.pos <= $head.pos;
    super($anchor, $head, [
      new SelectionRange(
        outside(forward ? $anchor : $head, "before"),
        outside(forward ? $head : $anchor, "after"),
      ),
    ]);
  }
  override replace(tr: Transaction, content = Slice.empty) {
    const { $from, $to, from, to } = this;
    if ($from.depth === 0 && $to.depth === 0)
      tr.replaceWith(from, to, nodes.paragraph.create());
    else tr.delete(from, to);
    tr.setSelection(
      Selection.near(tr.doc.resolve(from), $from.depth === 0 ? 1 : -1),
    );
    if (content.size > 0) tr.replaceSelection(content);
  }
  override replaceWith(tr: Transaction, node: EditorNode) {
    this.replace(tr);
    tr.replaceSelectionWith(node, false);
  }
  override map(doc: EditorNode, mapping: Mappable): Selection {
    return selectionBetween(
      doc.resolve(mapping.map(this.anchor)),
      doc.resolve(mapping.map(this.head)),
    );
  }
  override eq(other: Selection): boolean {
    return (
      other instanceof WithTables &&
      other.anchor === this.anchor &&
      other.head === this.head
    );
  }
  override getBookmark() {
    const at = (anchor: number, head: number) => ({
      map: (mapping: Mappable) => at(mapping.map(anchor), mapping.map(head)),
      resolve: (doc: EditorNode): Selection =>
        selectionBetween(doc.resolve(anchor), doc.resolve(head)),
    });
    return at(this.anchor, this.head);
  }
  override toJSON() {
    return { type: "with_tables", anchor: this.anchor, head: this.head };
  }
}

/** What two places of the text select. */
export function selectionBetween(
  $anchor: ResolvedPos,
  $head: ResolvedPos,
): Selection {
  const text = TextSelection.between($anchor, $head);
  if (!(text instanceof TextSelection)) return text;
  const one = cellAround(text.$anchor);
  const other = cellAround(text.$head);
  if (one?.pos === other?.pos) return text;
  return one && other && inSameTable(one, other)
    ? new CellSelection(one, other)
    : new WithTables(text.$anchor, text.$head);
}

/** Whether a selection holds whole cells or tables, and stays on them when
 * their text takes another form. */
export const holdsCells = (selection: Selection) =>
  selection instanceof CellSelection || selection instanceof WithTables;

/** What the browser's selection selects. While the pointer is dragged from
 * cell to cell the tables library says it. */
export const slideTextSelections = new Plugin({
  props: {
    createSelectionBetween: (view, $anchor, $head) =>
      tableEditingKey.getState(view.state) == null
        ? selectionBetween($anchor, $head)
        : null,
  },
});
