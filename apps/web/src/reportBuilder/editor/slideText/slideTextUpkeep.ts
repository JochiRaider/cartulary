// What the editor sees to after each change (Design §13.2; Report Composition
// REQ-RC-109):
//
// - Outside a code block a line end ends the line, also one that came with
//   the text of a code block joined to another line.
// - What holds no character and no deck stores (a paragraph, a line of one or
//   of a table cell, a badge, a swatch or a strip segment) stays only while
//   the caret stands in it.
// - A list whose items were added, removed or moved is numbered again, by
//   one from its start. Any other list keeps its markers as they are.
// - A caret never stands between a character and a variation selector that
//   belongs to it and is not drawn, and no selection starts or ends there.
// - A selection that leaves a table cell takes whole cells or whole tables
//   (slideTextSelection).
//
// Undo and content that came from the deck are left as they are: they bring
// back or carry markers that are already right.

import { isHistoryTransaction } from "prosemirror-history";
import type { Node as EditorNode } from "prosemirror-model";
import {
  Plugin,
  PluginKey,
  TextSelection,
  type Transaction,
} from "prosemirror-state";

import { startDigits } from "../textForms";
import { freshKey, isLabel, nodes } from "./slideTextDocument";
import { editorBlocks, together } from "./slideTextLines";
import { selectionBetween, WithTables } from "./slideTextSelection";
import { caretAt, endLine } from "./slideTextTyping";

/** Set on a transaction that the upkeep must not add to. */
export const asIs = new PluginKey("slideTextAsIs");

const numbered = new RegExp(`^([0-9]{1,${startDigits}})\\.$`);
/** The number a marker counts with, or null when it is another text. */
export const markerNumber = (marker: unknown): number | null => {
  const digits = typeof marker === "string" ? numbered.exec(marker)?.[1] : null;
  return digits ? Number(digits) : null;
};

/** Ends the line at each line end that text outside a code block holds. */
function endLines(tr: Transaction) {
  const ends: number[] = [];
  tr.doc.descendants((node, pos, parent) => {
    if (parent?.type === nodes.code_block) return;
    for (const match of node.text?.matchAll(/\n/g) ?? [])
      ends.push(pos + match.index);
  });
  if (ends.length === 0) return;
  const { anchor, head } = tr.selection;
  const before = tr.steps.length;
  for (const at of ends.reverse()) {
    tr.delete(at, at + 1);
    endLine(caretAt(tr, at), "line");
  }
  const mapping = tr.mapping.slice(before);
  tr.setSelection(
    TextSelection.between(
      tr.doc.resolve(mapping.map(anchor)),
      tr.doc.resolve(mapping.map(head)),
    ),
  );
}

/** Deletes what is empty and away from the selection; false when nothing is. */
function dropEmpty(tr: Transaction): boolean {
  const { from, to } = tr.selection;
  const away = (start: number, end: number) => to < start || from > end;
  const cuts: (readonly [number, number])[] = [];
  const blocks = editorBlocks(tr.doc);
  for (const { node, pos, lines } of blocks) {
    const texts =
      node.type === nodes.table
        ? together(lines, "cell")
        : node.type === nodes.paragraph || node.type === nodes.strip
          ? [lines]
          : [];
    for (const text of texts) {
      const kept = text.findIndex(
        (line) => line.from < line.to || !away(line.from, line.to),
      );
      if (kept < 0) {
        const [first, second] = text;
        // A cell stays, without a line.
        if (first && first.cell !== null) {
          if (second) cuts.push([first.from, text.at(-1)?.to ?? first.to]);
        } else if (blocks.length > 1) cuts.push([pos, pos + node.nodeSize]);
        continue;
      }
      text.forEach((line, index) => {
        if (line.from < line.to || !away(line.from, line.to)) return;
        // A segment goes whole; a line of a paragraph or a cell goes with the
        // break that sets it apart from the lines kept.
        if (line.own) cuts.push([line.from - 1, line.to + 1]);
        else if (index < kept) cuts.push([line.to, line.to + 1]);
        else cuts.push([line.from - 1, line.from]);
      });
    }
  }
  tr.doc.descendants((node, pos) => {
    if (isLabel(node) && node.content.size === 0 && away(pos + 1, pos + 1))
      cuts.push([pos, pos + node.nodeSize]);
  });
  for (const [start, end] of cuts.sort((left, right) => right[0] - left[0]))
    tr.delete(start, end);
  return cuts.length > 0;
}

interface OldList {
  readonly keys: readonly unknown[];
  readonly start: number;
  continued: boolean;
}

const keysOf = (list: EditorNode) =>
  list.children.map((item) => item.attrs.key as unknown);

/** Numbers each list that is not one of `before` with the same items. */
function number(before: EditorNode, tr: Transaction) {
  const lists: OldList[] = [];
  const listOf = new Map<unknown, OldList>();
  before.forEach((list) => {
    if (list.type !== nodes.list || !list.attrs.ordered) return;
    const old: OldList = {
      keys: keysOf(list),
      start: markerNumber(list.firstChild?.attrs.marker) ?? 1,
      continued: false,
    };
    lists.push(old);
    for (const key of old.keys) listOf.set(key, old);
  });
  const seen = new Set<unknown>();
  tr.doc.forEach((list, pos) => {
    if (list.type !== nodes.list) return;
    const keys = keysOf(list);
    const same = lists.find(
      (old) =>
        !old.continued &&
        old.keys.length === keys.length &&
        old.keys.every((key, index) => key === keys[index]),
    );
    let start = 1;
    if (same) same.continued = true;
    else if (list.attrs.ordered) {
      // The list that holds a list's items goes on from that list's start.
      // A second one, split off below it, goes on from the number its first
      // item held, and one pasted in from the number it was copied with.
      const known = list.children.find((item) => listOf.has(item.attrs.key));
      const old = known && listOf.get(known.attrs.key);
      start =
        (old && !old.continued
          ? old.start
          : markerNumber((known ?? list.firstChild)?.attrs.marker)) ?? 1;
      if (old) old.continued = true;
    }
    list.forEach((item, offset, index) => {
      const at = pos + 1 + offset;
      const { key, marker } = item.attrs;
      if (key === null || seen.has(key))
        tr.setNodeAttribute(at, "key", freshKey());
      else seen.add(key);
      const now = same ? marker : list.attrs.ordered ? `${start + index}.` : "";
      if (marker !== now) tr.setNodeAttribute(at, "marker", now);
      // An item pasted or dropped into a list of the other kind.
      if (item.attrs.ordered !== list.attrs.ordered)
        tr.setNodeAttribute(at, "ordered", list.attrs.ordered);
    });
  });
}

/** Moves a caret, or an end of a selection, in front of a variation selector
 * to behind it. */
function passSelectors(tr: Transaction) {
  const { selection, doc } = tr;
  if (!(selection instanceof TextSelection || selection instanceof WithTables))
    return;
  const behind = (at: number) => {
    const after = doc.resolve(at).nodeAfter?.text ?? "";
    return at + (/^\p{Variation_Selector}+/u.exec(after)?.[0].length ?? 0);
  };
  const { anchor, head } = selection;
  if (behind(anchor) !== anchor || behind(head) !== head)
    tr.setSelection(
      selectionBetween(doc.resolve(behind(anchor)), doc.resolve(behind(head))),
    );
}

/** Selects whole cells or tables where a command or a key left text of two
 * cells selected. */
function takeCells(tr: Transaction) {
  const { selection } = tr;
  if (!(selection instanceof TextSelection) || selection.empty) return;
  const whole = selectionBetween(selection.$anchor, selection.$head);
  if (!whole.eq(selection)) tr.setSelection(whole);
}

export const slideTextUpkeep = new Plugin({
  appendTransaction(transactions, before, state) {
    if (
      transactions.some((one) => one.getMeta(asIs) || isHistoryTransaction(one))
    )
      return null;
    const { tr } = state;
    endLines(tr);
    while (dropEmpty(tr));
    if (tr.docChanged || transactions.some((one) => one.docChanged))
      number(before.doc, tr);
    passSelectors(tr);
    takeCells(tr);
    return tr.docChanged || tr.selectionSet ? tr : null;
  },
});
