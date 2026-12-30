// Slide text in short form and editor states for the slide text editor's
// tests that need no browser. A selection is named by the words it runs from
// and to.

import type { TextContent, TextNode } from "@cartulary/slide-kit";
import { history } from "prosemirror-history";
import { EditorState, TextSelection } from "prosemirror-state";
import { CellSelection, cellAround } from "prosemirror-tables";

import type { TextCommand, TextForm } from "../textForms";
import { commandTransaction } from "./slideTextCommands";
import {
  editorDocument,
  shownContent,
  storedContent,
} from "./slideTextDocument";
import { slideTextUpkeep } from "./slideTextUpkeep";

export const plain = (text: string) => ({ kind: "plain", text }) as const;
export const paragraph = (...lines: string[]): TextNode => ({
  kind: "paragraph",
  lines: lines.map((line) => [plain(line)]),
});
const list = (ordered: boolean, items: [string, string][]): TextNode => ({
  kind: "list",
  ordered,
  items: items.map(([marker, text]) => ({
    marker,
    content: text === "" ? [] : [plain(text)],
  })),
});
export const numbers = (...items: [string, string][]) => list(true, items);
export const bullets = (...items: string[]) =>
  list(
    false,
    items.map((text) => ["", text]),
  );
export const code = (text: string): TextNode => ({
  kind: "code",
  text,
  language: null,
});
export const strip = (...segments: string[]): TextNode => ({
  kind: "strip",
  segments: segments.map((text) => ({ text, color: "grey" })),
});

/** A table of rows of cells; a line end in a cell's text ends its line. */
export const table = (
  rows: readonly (readonly string[])[],
  {
    header = false,
    widths = (rows[0] ?? []).map(() => 50),
  }: { header?: boolean; widths?: readonly number[] } = {},
): TextNode => ({
  kind: "table",
  header,
  widths,
  rows: rows.map((row) =>
    row.map((text) => ({
      lines: text === "" ? [] : text.split("\n").map((line) => [plain(line)]),
    })),
  ),
});

export const stateOf = (content: TextContent) =>
  EditorState.create({
    doc: editorDocument(content),
    plugins: [slideTextUpkeep, history()],
  });

/** The place of `word`'s start in the editor's document, or of its end. */
export function placeOf(state: EditorState, word: string, end = false): number {
  let place = -1;
  state.doc.descendants((node, pos) => {
    const index = node.text?.indexOf(word) ?? -1;
    if (place < 0 && index >= 0) place = pos + index + (end ? word.length : 0);
  });
  if (place < 0) throw new Error(`no "${word}" in the text`);
  return place;
}

export const select = (state: EditorState, anchor: number, head = anchor) =>
  state.apply(
    state.tr.setSelection(TextSelection.create(state.doc, anchor, head)),
  );

/** An editor on `content` with the text from one word to another selected. */
export function editing(content: TextContent, from: string, to = from) {
  const state = stateOf(content);
  return select(state, placeOf(state, from), placeOf(state, to, true));
}

/** Selects the cells from the one that holds `from` to the one with `to`. */
export function selectCells(state: EditorState, from: string, to = from) {
  const cell = (word: string) => {
    const $cell = cellAround(state.doc.resolve(placeOf(state, word)));
    if (!$cell) throw new Error(`"${word}" is in no cell`);
    return $cell;
  };
  return state.apply(
    state.tr.setSelection(new CellSelection(cell(from), cell(to))),
  );
}

/** Carries out a command, which must do something. */
export function act(state: EditorState, command: TextCommand) {
  const transaction = commandTransaction(state, command);
  if (!transaction) throw new Error("the command does nothing here");
  return state.apply(transaction);
}
export const form = (state: EditorState, name: TextForm) =>
  act(state, { kind: "form", form: name });

export const stored = (state: EditorState) =>
  storedContent(shownContent(state.doc));
