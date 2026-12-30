// Copying and pasting slide text (Report Composition REQ-RC-109). A copy
// carries its characters for every other place, and its forms under a type of
// the builder's own. Pasting in the builder brings the forms back; anything
// else pasted arrives as its characters and no form is read from it.

import { type Node as EditorNode, Fragment, Slice } from "prosemirror-model";
import type { EditorState, Transaction } from "prosemirror-state";

import { contentCharacters } from "../../model/slideText";
import {
  isLabel,
  nodes,
  shownContent,
  slideTextSchema,
  storedContent,
} from "./slideTextDocument";
import { editorBlocks } from "./slideTextLines";
import { typeLines, typeText } from "./slideTextTyping";

/** The builder's own type, for text that keeps its forms. */
export const slideTextType = "application/x-cartulary-slide-text";

const lineEnds = (text: string) => text.replace(/\r\n?/g, "\n");

/** The characters of a selection: a list item with its marker and an empty
 * line between blocks when it runs over more than one line. */
function selectedCharacters(state: EditorState): string {
  const { $from, $to, from, to } = state.selection;
  return $from.parent.inlineContent && $from.sameParent($to)
    ? state.doc.textBetween(from, to, "\n", (leaf) =>
        leaf.type === nodes.line_break ? "\n" : "",
      )
    : contentCharacters(
        storedContent(
          shownContent(
            nodes.doc.create(null, state.selection.content().content),
          ),
        ),
      );
}

/** Puts the selected text on the clipboard. */
export function copyText(state: EditorState, data: DataTransfer) {
  data.setData("text/plain", selectedCharacters(state));
  data.setData(
    slideTextType,
    JSON.stringify(state.selection.content().toJSON()),
  );
}

// A pasted item is a new item, even of the list it was copied from.
const asNewItems = (content: Fragment): Fragment =>
  Fragment.from(
    content.content.map((node) =>
      node.isText
        ? node
        : node.type === nodes.item
          ? node.type.create(
              { ...node.attrs, key: null },
              asNewItems(node.content),
              node.marks,
            )
          : node.copy(asNewItems(node.content)),
    ),
  );

/** The slice a copy of the builder's own carries; null for data that is not
 * one, which any page can put under the type. */
function ownSlice(data: string): Slice | null {
  if (data === "") return null;
  try {
    const slice = Slice.fromJSON(slideTextSchema, JSON.parse(data));
    slice.content.forEach((node) => {
      node.check();
    });
    // The lines of a code block stay lines of one: its text never runs into
    // the text it is pasted by. A paragraph's always does, also when the
    // whole text was copied.
    const open = (block: EditorNode | null, depth: number) =>
      block?.type === nodes.code_block
        ? 0
        : block?.type === nodes.paragraph
          ? 1
          : depth;
    return new Slice(
      asNewItems(slice.content),
      open(slice.content.firstChild, slice.openStart),
      open(slice.content.lastChild, slice.openEnd),
    );
  } catch {
    return null;
  }
}

/** Whether a node's text takes no form: a code block, a strip segment, a
 * badge or a swatch. */
const holdsCharactersOnly = (node: EditorNode) =>
  node.type === nodes.code_block ||
  node.type === nodes.segment ||
  isLabel(node);

/** The characters a drop or a paste brings from outside the builder. */
export const outsideText = (data: DataTransfer) =>
  lineEnds(data.getData("text/plain"));

/** Pastes in place of the selection; null when nothing pasted is text. */
export function pasteText(
  state: EditorState,
  data: DataTransfer,
): Transaction | null {
  const { $from, $to } = state.selection;
  const own =
    holdsCharactersOnly($from.parent) || holdsCharactersOnly($to.parent)
      ? null
      : ownSlice(data.getData(slideTextType));
  if (own && $from.parent.type === nodes.item) {
    // In a list each line pasted is an item of it.
    const from = nodes.doc.create(null, own.content);
    return typeLines(
      state.tr,
      editorBlocks(from).flatMap(({ lines }) =>
        lines.map((line) => from.slice(line.from, line.to).content),
      ),
    );
  }
  if (own) return state.tr.replaceSelection(own);
  const text = outsideText(data);
  return text === "" ? null : typeText(state.tr, text);
}
