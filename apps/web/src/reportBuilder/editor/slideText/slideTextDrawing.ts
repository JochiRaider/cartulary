// What the slide kit draws of a text block beyond its elements and
// characters (Report Composition REQ-RC-100 to REQ-RC-108), as decorations of
// the editor's own drawing: a badge of three or more characters is a tag, a
// badge that starts a list item stands in its marker's place, code is
// colored in its language, a variation selector is not drawn, and a line with
// nothing drawn in it keeps a line's room. With these the edited block looks
// as the slide draws it, so starting and leaving the edit moves nothing
// (Design §13.2). The outline of selected cells is the editor's own.

import {
  type CodeLanguage,
  drawnText,
  readCode,
  scalarCount,
  tableRoles,
} from "@cartulary/slide-kit";
import type { Node as EditorNode } from "prosemirror-model";
import { type EditorState, Plugin } from "prosemirror-state";
import { CellSelection } from "prosemirror-tables";
import { Decoration, DecorationSet } from "prosemirror-view";

import { cssToken } from "../../builderStyles";
import { isLabel, nodes } from "./slideTextDocument";
import { editorBlocks, together } from "./slideTextLines";

const selectors = /\p{Variation_Selector}+/gu;

/** The colored tokens of a code block, by the places of its stored text. */
function codeTokens(node: EditorNode, pos: number): Decoration[] {
  const text = node.textContent;
  const tokens: Decoration[] = [];
  // The kit reads the drawn text; this gives each of its places in the
  // stored one.
  const stored: number[] = [];
  let from = 0;
  for (const match of [...text.matchAll(selectors), null]) {
    const end = match?.index ?? text.length;
    for (let at = from; at < end; at += 1) stored.push(at);
    from = end + (match?.[0].length ?? 0);
  }
  readCode(
    drawnText(text),
    node.attrs.language as CodeLanguage,
    (start, end, kind) => {
      tokens.push(
        Decoration.inline(
          pos + 1 + (stored[start] ?? 0),
          pos + 1 + (stored[end - 1] ?? 0) + 1,
          { class: `t-${kind}` },
        ),
      );
    },
  );
  return tokens;
}

function drawingOf(document: EditorNode): DecorationSet {
  const decorations: Decoration[] = [];
  const named = (node: EditorNode, pos: number, name: string) =>
    decorations.push(
      Decoration.node(pos, pos + node.nodeSize, { class: name }),
    );
  document.descendants((node, pos, parent, index) => {
    if (node.type === nodes.badge) {
      if (scalarCount(node.textContent) > 2) named(node, pos, "tag");
      if (parent?.type === nodes.item && index === 0) named(node, pos, "lead");
    } else if (node.type === nodes.item) {
      if (node.firstChild?.type === nodes.badge) named(node, pos, "hanging");
    } else if (node.type === nodes.code_block && node.attrs.language)
      decorations.push(...codeTokens(node, pos));
    else if (node.type === nodes.table && node.attrs.header)
      node.firstChild?.forEach((cell, offset) => {
        const at = pos + 2 + offset;
        decorations.push(
          Decoration.node(at, at + cell.nodeSize, { role: tableRoles.heading }),
        );
      });
    for (const match of node.text?.matchAll(selectors) ?? [])
      decorations.push(
        Decoration.inline(
          pos + match.index,
          pos + match.index + match[0].length,
          { class: "undrawn" },
        ),
      );
  });
  // The editor gives an empty line its room; one that holds only what is not
  // drawn needs it from here.
  for (const { node, lines } of editorBlocks(document))
    for (const line of node.type === nodes.paragraph
      ? lines.slice(-1)
      : node.type === nodes.code_block
        ? []
        : node.type === nodes.table
          ? together(lines, "cell").flatMap((cell) => cell.slice(-1))
          : lines) {
      let drawn = line.from === line.to;
      document.nodesBetween(line.from, line.to, (inner) => {
        if (isLabel(inner) || (inner.isText && drawnText(inner.text ?? "")))
          drawn = true;
      });
      if (!drawn)
        decorations.push(
          Decoration.widget(
            line.to,
            (view) => view.dom.ownerDocument.createElement("br"),
            { side: 1, key: "room" },
          ),
        );
    }
  return DecorationSet.create(document, decorations);
}

/** The cells in a selection of whole tables. The tables library marks the
 * selected cells of one table the same way. */
function selectedCells({ doc, selection }: EditorState): Decoration[] {
  if (selection.empty || selection instanceof CellSelection) return [];
  const cells: Decoration[] = [];
  for (const { $from, $to } of selection.ranges)
    doc.nodesBetween($from.pos, $to.pos, (node, pos) => {
      const end = pos + node.nodeSize;
      if (node.type === nodes.cell && pos >= $from.pos && end <= $to.pos)
        cells.push(Decoration.node(pos, end, { class: "selectedCell" }));
    });
  return cells;
}

export const slideTextDrawing: Plugin<DecorationSet> = new Plugin({
  state: {
    init: (_, state) => drawingOf(state.doc),
    apply: (transaction, drawing) =>
      transaction.docChanged ? drawingOf(transaction.doc) : drawing,
  },
  props: {
    decorations: (state) =>
      slideTextDrawing.getState(state)?.add(state.doc, selectedCells(state)),
  },
});

/** How far the slide's paper reaches past the block in edit, in pixels of the
 * slide: letters reach past the box they are laid out in, and are smoothed as
 * the slide's only where all of them stand on it. Blocks are 12 apart. */
export const paperEdge = 6;

/**
 * The rules the edited block needs beside the kit's stylesheet. The kit's
 * page and column are here only so its rules find the block in them.
 */
export const slideTextEditorStyle = `
.slide { position: absolute; margin: -${paperEdge}px; padding: ${paperEdge}px; overflow: visible; display: block; }
.column { display: block; }
.block.text { white-space: pre-wrap; outline: none; cursor: text; }
.undrawn { display: none; }
.item.hanging > .marker { display: none; }
.list .item.hanging > .content > .badge.lead { position: absolute; left: 0; top: 0.1em; }
/* As the canvas's ring, with a dark line along it that shows on white paper. */
.selectedCell { outline: ${cssToken("--ct-component-focus-ring-border")}; outline-offset: -2px;
  box-shadow: inset 0 0 0 3px ${cssToken("--ct-colors-canvas")}; }
/* Cells are selected whole, so nothing in them is shown as selected text. */
.ProseMirror-hideselection { caret-color: transparent; }
.ProseMirror-hideselection *::selection { background: transparent; }
.slide.edge .block.text { cursor: col-resize; }
.table.dragged tr { grid-template-columns: var(--dragged-columns); }
`;
