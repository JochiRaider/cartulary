// The ends of the edited text, and all of it selected. In a list the first
// thing drawn is a marker, which is not text, and Chromium neither moves a
// caret nor starts a selection in front of one. So the editor finds the
// text's ends in its own document and hands the browser places in the text.

import { type Node as EditorNode, Slice } from "prosemirror-model";
import {
  AllSelection,
  Selection,
  SelectionRange,
  type Transaction,
} from "prosemirror-state";

import { isLabel } from "./slideTextDocument";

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
