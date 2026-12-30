// What typing does to an edited text block (Report Composition REQ-RC-109).
// A typed or pasted character is that character; a line end ends the line,
// the paragraph, the list item or the strip segment the caret is in; and
// deleting across a line end puts the lower line's text on the upper one.
//
// A badge's and a swatch's edges are two places for the caret, inside and
// outside. A key pressed at one is therefore carried out here on the
// editor's own caret, because a browser takes the two for one.

import type { Fragment, ResolvedPos } from "prosemirror-model";
import { TextSelection, type Transaction } from "prosemirror-state";

import { isLabel, nodes } from "./slideTextDocument";
import {
  convertLines,
  type EditorLine,
  editorBlocks,
  joinLines,
} from "./slideTextLines";

export const caretAt = (tr: Transaction, at: number) =>
  tr.setSelection(TextSelection.create(tr.doc, at));

/** The caret's line, and its place among the lines of its block. */
function caretLine(tr: Transaction) {
  const at = tr.selection.from;
  const blocks = editorBlocks(tr.doc);
  for (const block of blocks)
    for (const [index, line] of block.lines.entries())
      if (at >= line.from && at <= line.to)
        return { blocks, block, line, index };
  return null;
}

/** Whether nothing but a badge's or a swatch's own edge lies between the
 * caret and the line's start or end. */
const atLineEdge = ($from: ResolvedPos, line: EditorLine, edge: 1 | -1) => {
  const inside = isLabel($from.parent);
  if (edge < 0)
    return inside
      ? $from.parentOffset === 0 && $from.before() === line.from
      : $from.pos === line.from;
  return inside
    ? $from.parentOffset === $from.parent.content.size &&
        $from.after() === line.to
    : $from.pos === line.to;
};

/**
 * Ends the caret's line: its paragraph, item or segment, or with `line` only
 * the line of a paragraph. In a list item or a segment without text it ends
 * the list or the strip instead. Above a line's first character it leaves
 * the caret on the new line, which only the caret keeps there.
 */
export function endLine(tr: Transaction, end: "block" | "line"): Transaction {
  tr.deleteSelection();
  const { $from } = tr.selection;
  if (isLabel($from.parent)) {
    if ($from.parentOffset === 0) caretAt(tr, $from.before());
    else if ($from.parentOffset === $from.parent.content.size)
      caretAt(tr, $from.after());
    else {
      tr.split($from.pos);
      caretAt(tr, $from.pos + 1);
    }
  }
  const { pos, parent, parentOffset } = tr.selection.$from;
  const line = caretLine(tr)?.line;
  if (!line) return tr;
  if (parent.type === nodes.code_block) return tr.insertText("\n");
  if (line.own && line.from === line.to)
    return convertLines(tr, { kind: "paragraph" });
  const above = pos === line.from && line.from < line.to;
  if (parent.type === nodes.paragraph && end === "line") {
    tr.insert(pos, nodes.line_break.create());
    return caretAt(tr, above ? pos : pos + 1);
  }
  if (parent.type === nodes.item) {
    tr.split(pos);
    return caretAt(tr, pos + 2);
  }
  tr.split(pos);
  return caretAt(tr, above && parentOffset === 0 ? pos : pos + 2);
}

const blankLine = /^[ \t]*$/;

/** Puts text in as typing it would: each character as it is, a line end
 * ending the line, and an empty line ending the paragraph. */
export function typeText(tr: Transaction, text: string): Transaction {
  tr.deleteSelection();
  const lines = text.split("\n");
  if (lines.length === 1 || tr.selection.$from.parent.type === nodes.code_block)
    return tr.insertText(text);
  let ended: "block" | "line" | null = null;
  for (const [index, line] of lines.entries()) {
    if (index > 0) ended ??= "line";
    if (blankLine.test(line)) {
      if (index > 0) ended = "block";
      continue;
    }
    const now = caretLine(tr)?.line;
    if (ended && now && now.from < now.to) endLine(tr, ended);
    tr.insertText(line);
    ended = null;
  }
  return tr;
}

/** Puts lines in with the forms their text has, a line end between two. */
export function typeLines(
  tr: Transaction,
  lines: readonly Fragment[],
): Transaction {
  tr.deleteSelection();
  for (const [index, line] of lines.entries()) {
    if (line.size === 0) continue;
    const now = caretLine(tr)?.line;
    if (index > 0 && now && now.from < now.to) endLine(tr, "block");
    const at = tr.selection.from;
    caretAt(tr.insert(at, line), at + line.size);
  }
  return tr;
}

const graphemes = new Intl.Segmenter(undefined, { granularity: "grapheme" });

/** Deletes the character beside the caret in its text or in the badge or
 * swatch next to it. */
function deleteCharacter(tr: Transaction, direction: 1 | -1): Transaction {
  let { $from } = tr.selection;
  if (isLabel($from.parent)) {
    // Out of a label whose edge the caret is on, on the key's side.
    if (direction < 0 && $from.parentOffset === 0)
      $from = tr.doc.resolve($from.before());
    else if (direction > 0 && $from.parentOffset === $from.parent.content.size)
      $from = tr.doc.resolve($from.after());
  }
  let beside = direction < 0 ? $from.nodeBefore : $from.nodeAfter;
  let at = $from.pos;
  if (isLabel(beside)) {
    at += direction;
    beside = (direction < 0 ? beside?.lastChild : beside?.firstChild) ?? null;
    if (!beside) {
      const label = tr.doc.resolve(at);
      return tr.delete(label.before(), label.after());
    }
  }
  const text = beside?.text;
  if (!text) return tr;
  const parts = [...graphemes.segment(text)];
  const size = (direction < 0 ? parts.at(-1) : parts[0])?.segment.length ?? 0;
  return direction < 0 ? tr.delete(at - size, at) : tr.delete(at, at + size);
}

/**
 * Backspace (`-1`) or Delete (`1`) where a browser would not do it right: at
 * a line's edge, beside a badge or a swatch, and beside a variation selector
 * that is not drawn. Null leaves the key to the browser. Backspace at the
 * start of a list, a code block or a strip takes its first line out of it.
 */
export function deleteBeside(
  tr: Transaction,
  direction: 1 | -1,
): Transaction | null {
  if (!tr.selection.empty) return tr.deleteSelection();
  const { $from } = tr.selection;
  if (isLabel($from.parent) && $from.parent.content.size === 0)
    return tr.delete($from.before(), $from.after());
  const place = caretLine(tr);
  if (!place) return null;
  const { blocks, block, line, index } = place;
  if (atLineEdge($from, line, direction)) {
    if (direction < 0) {
      const upper =
        block.lines[index - 1] ?? blocks[line.block - 1]?.lines.at(-1);
      if (index === 0 && block.node.type !== nodes.paragraph)
        return convertLines(tr, { kind: "paragraph" });
      return upper ? joinLines(tr, upper, line) : tr;
    }
    const lower = block.lines[index + 1] ?? blocks[line.block + 1]?.lines[0];
    return lower ? joinLines(tr, line, lower) : tr;
  }
  const beside = direction < 0 ? $from.nodeBefore : $from.nodeAfter;
  const hidden =
    direction < 0
      ? /\p{Variation_Selector}$/u.test(beside?.text ?? "")
      : /^.\p{Variation_Selector}/su.test(beside?.text ?? "");
  return hidden || isLabel($from.parent) || isLabel(beside)
    ? deleteCharacter(tr, direction)
    : null;
}

/** Moves the caret over a badge's or a swatch's edge, or to one that is a
 * character away: a browser would go on to the edge's far side. Null leaves
 * the key to the browser. */
export function crossLabelEdge(
  tr: Transaction,
  direction: 1 | -1,
): Transaction | null {
  const { $from, empty } = tr.selection;
  if (!empty) return null;
  const edge = edgeOneCharacterOn(tr, direction);
  if (edge !== null) return caretAt(tr, edge);
  if (isLabel($from.parent)) {
    if (direction < 0)
      return $from.parentOffset === 0 ? caretAt(tr, $from.before()) : null;
    return $from.parentOffset === $from.parent.content.size
      ? caretAt(tr, $from.after())
      : null;
  }
  return isLabel(direction < 0 ? $from.nodeBefore : $from.nodeAfter)
    ? caretAt(tr, $from.pos + direction)
    : null;
}

/** The place one character on, when a badge's or a swatch's edge is there. */
function edgeOneCharacterOn(
  { doc, selection: { $from } }: Transaction,
  direction: 1 | -1,
): number | null {
  const text = (direction < 0 ? $from.nodeBefore : $from.nodeAfter)?.text;
  if (!text || graphemes.segment(text).containing(0)?.segment !== text)
    return null;
  const at = $from.pos + direction * text.length;
  if (isLabel($from.parent)) return at;
  const { nodeBefore, nodeAfter } = doc.resolve(at);
  return isLabel(direction < 0 ? nodeBefore : nodeAfter) ? at : null;
}

/** An empty paragraph for the caret above the first block or below the last
 * one, when that block is not a paragraph itself; null when it is. */
export function paragraphBeside(
  tr: Transaction,
  direction: 1 | -1,
): Transaction | null {
  const edge = direction < 0 ? tr.doc.firstChild : tr.doc.lastChild;
  if (!edge || edge.type === nodes.paragraph) return null;
  const at = direction < 0 ? 0 : tr.doc.content.size;
  tr.insert(at, nodes.paragraph.create());
  return caretAt(tr, at + 1);
}
