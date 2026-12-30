// Copying and pasting slide text (Report Composition REQ-RC-109). A copy
// carries its characters for every other place, and its forms under a type of
// the builder's own. Pasting in the builder brings the forms back; anything
// else pasted arrives as its characters and no form is read from it, except
// the cells of a table (copiedCells).

import { neutralizedClipboardValue } from "@cartulary/grid-adapter/clipboard";
import { deckLimits, type TextContent } from "@cartulary/slide-kit";
import { type Node as EditorNode, Fragment, Slice } from "prosemirror-model";
import {
  type EditorState,
  Selection,
  type Transaction,
} from "prosemirror-state";
import { CellSelection } from "prosemirror-tables";

import { contentCharacters } from "../../model/slideText";
import { type CopiedCells, copiedCells } from "./copiedCells";
import {
  cellOf,
  isLabel,
  nodes,
  shownContent,
  slideTextSchema,
  storedContent,
} from "./slideTextDocument";
import { editorBlocks } from "./slideTextLines";
import {
  cellTexts,
  fillCells,
  insertTable,
  tablePlace,
} from "./slideTextTables";
import {
  clearForText,
  deleteSelected,
  typeLines,
  typeText,
} from "./slideTextTyping";
import { evenWidths } from "./tableWidths";

/** The builder's own type, for text that keeps its forms. */
export const slideTextType = "application/x-cartulary-slide-text";

const lineEnds = (text: string) => text.replace(/\r\n?/g, "\n");

/** The selected text with its forms. Text of one cell is text of a paragraph,
 * and two or more cells are a table of their own. */
function selectedSlice({ selection }: EditorState): Slice {
  const place = tablePlace(selection);
  if (!place) return selection.content();
  const { table, top, bottom, left, right } = place;
  if (!(selection instanceof CellSelection)) {
    // The text lies in a cell, its row and the table.
    const { content, openStart, openEnd } = selection.content();
    const words = content.firstChild?.firstChild?.firstChild?.firstChild;
    return new Slice(
      Fragment.from(nodes.paragraph.create(null, words?.content)),
      openStart - 3,
      openEnd - 3,
    );
  }
  const rows = table.children
    .slice(top, bottom)
    .map((row) => row.copy(Fragment.from(row.children.slice(left, right))));
  const [cell, another] = rows.flatMap((row) => row.children);
  if (cell && !another)
    return new Slice(
      Fragment.from(nodes.paragraph.create(null, cell.child(0).content)),
      1,
      1,
    );
  return new Slice(
    Fragment.from(
      nodes.table.create(
        {
          header: table.attrs.header && top === 0,
          widths: table.attrs.widths.slice(left, right),
        },
        rows,
      ),
    ),
    0,
    0,
  );
}

const contentOf = (slice: Slice) =>
  storedContent(shownContent(nodes.doc.create(null, slice.content)));

/** The characters of a selection: a list item with its marker, an empty line
 * between blocks and a tab between cells when it runs over more than one line
 * or cell. A spreadsheet reads cells that way, so a value that it would take
 * for a formula has an apostrophe before it (Core 04 REQ-04-053). */
function selectedCharacters(state: EditorState): string {
  const { $from, $to, from, to } = state.selection;
  if ($from.parent.inlineContent && $from.sameParent($to))
    return state.doc.textBetween(from, to, "\n", (leaf) =>
      leaf.type === nodes.line_break ? "\n" : "",
    );
  const slice = selectedSlice(state);
  const content: TextContent = contentOf(slice);
  return contentCharacters(
    content.map((node) =>
      node.kind !== "table"
        ? node
        : {
            ...node,
            rows: node.rows.map((row) =>
              row.map(({ lines: [first, ...rest] }) => ({
                lines: first
                  ? [
                      first.map((item, index) =>
                        index > 0
                          ? item
                          : {
                              ...item,
                              text: neutralizedClipboardValue(item.text),
                            },
                      ),
                      ...rest,
                    ]
                  : [],
              })),
            ),
          },
    ),
  );
}

/** Puts the selected text on the clipboard. */
export function copyText(state: EditorState, data: DataTransfer) {
  data.setData("text/plain", selectedCharacters(state));
  data.setData(slideTextType, JSON.stringify(selectedSlice(state).toJSON()));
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

const isTable = (node: EditorNode) => node.type === nodes.table;

/** The slice a copy of the builder's own carries; null for data that is not
 * one, which any page can put under the type. */
function ownSlice(data: string): Slice | null {
  if (data === "") return null;
  try {
    const slice = Slice.fromJSON(slideTextSchema, JSON.parse(data));
    slice.content.forEach((node) => {
      node.check();
      if (
        isTable(node) &&
        node.children.some((row) => row.childCount !== node.attrs.widths.length)
      )
        throw new RangeError("not a table");
    });
    // The lines of a code block stay lines of one: its text never runs into
    // the text it is pasted by, and a table is pasted whole. A paragraph's
    // text always runs into it, also when the whole text was copied.
    const open = (block: EditorNode | null, depth: number) =>
      block && (block.type === nodes.code_block || isTable(block))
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

/** A table of cells copied outside. One place more than a table holds is
 * enough of it for the deck to refuse it with its reason. */
function tableOf({ rows }: CopiedCells): EditorNode {
  const cells = rows
    .slice(0, deckLimits.tableRows + 1)
    .map((row) => row.slice(0, deckLimits.tableColumns + 1));
  return nodes.table.create(
    { widths: evenWidths(cells[0]?.length ?? 1) },
    cells.map((row) =>
      nodes.row.create(
        null,
        row.map((text) =>
          cellOf(
            text
              .split("\n")
              .flatMap((line, index) => [
                ...(index > 0 ? [nodes.line_break.create()] : []),
                ...(line === "" ? [] : [slideTextSchema.text(line)]),
              ]),
          ),
        ),
      ),
    ),
  );
}

/** Puts text with its forms in place of the selection, as far as the place
 * takes them. */
function placeSlice(tr: Transaction, slice: Slice): Transaction {
  const { $from, $to } = tr.selection;
  const { firstChild: only, childCount } = slice.content;
  const table = childCount === 1 && only && isTable(only) ? only : null;
  const inCell = tablePlace(tr.selection) !== null;
  if (holdsCharactersOnly($from.parent) || holdsCharactersOnly($to.parent))
    return typeText(tr, contentCharacters(contentOf(slice)));
  if (inCell && table) return fillCells(tr, cellTexts(table));
  if (inCell || $from.parent.type === nodes.item) {
    // Each line is an item of the list it is put in, or a line of the cell.
    const from = nodes.doc.create(null, slice.content);
    return typeLines(
      tr,
      editorBlocks(from).flatMap(({ lines }) =>
        lines.map((line) => from.slice(line.from, line.to).content),
      ),
    );
  }
  if (table) {
    clearForText(tr);
    if (tr.selection.$from.parent.type === nodes.paragraph)
      return insertTable(tr, table);
  }
  return tr.replaceSelection(slice);
}

/** Pastes in place of the selection; null when nothing pasted is text. */
export function pasteText(
  state: EditorState,
  data: DataTransfer,
): Transaction | null {
  const { selection, tr } = state;
  const { $from, $to } = selection;
  const charactersOnly =
    holdsCharactersOnly($from.parent) || holdsCharactersOnly($to.parent);
  const own = ownSlice(data.getData(slideTextType));
  // The characters of a table's copy have the apostrophes that its slice has
  // not.
  if (own && (!charactersOnly || own.content.content.some(isTable)))
    return placeSlice(tr, own);
  const copied = own ? null : copiedCells(data.getData("text/html"));
  if (
    copied &&
    copied.count > 1 &&
    !charactersOnly &&
    ($from.parent.type === nodes.paragraph || tablePlace(selection))
  )
    return placeSlice(tr, new Slice(Fragment.from(tableOf(copied)), 0, 0));
  const text = copied?.fromWorkbook
    ? copied.rows.map((row) => row.join("\t")).join("\n")
    : outsideText(data);
  return text === "" ? null : typeText(tr, text);
}

/** Puts text dragged within the block at `pos`. Null leaves to the library
 * what neither comes out of a table nor goes into one. */
export function dropText(
  state: EditorState,
  pos: number,
  moved: boolean,
): Transaction | null {
  const { selection, tr, doc } = state;
  const slice = selectedSlice(state);
  const at = Selection.near(doc.resolve(pos));
  if (
    !tablePlace(selection) &&
    !tablePlace(at) &&
    !slice.content.content.some(isTable)
  )
    return null;
  if (
    selection.ranges.some(
      ({ $from, $to }) => pos >= $from.pos && pos <= $to.pos,
    )
  )
    return tr;
  if (moved) deleteSelected(tr);
  tr.setSelection(Selection.near(tr.doc.resolve(tr.mapping.map(at.head))));
  return placeSlice(tr, slice);
}
