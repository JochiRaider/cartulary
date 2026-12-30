// The lines of an edited text block: a paragraph's lines, a code block's
// lines, a list's items and a strip's segments. The line forms of Report
// Composition REQ-RC-109 (a list, a code block, a strip, a paragraph) act on
// whole lines, so each command takes the lines the selection touches out of
// their blocks and makes the new block of them, one line for one line: no two
// lines' text is ever joined.

import type { CodeLanguage, Color } from "@cartulary/slide-kit";
import { type Node as EditorNode, Fragment } from "prosemirror-model";
import { TextSelection, type Transaction } from "prosemirror-state";

import { nodes, slideTextSchema } from "./slideTextDocument";

/** A line's text and its place, as positions in the editor's document. */
export interface EditorLine {
  readonly block: number;
  readonly from: number;
  readonly to: number;
  /** The list item or strip segment that is the line; null in a block whose
   * lines are parts of its text. */
  readonly own: EditorNode | null;
}

export interface EditorBlock {
  readonly node: EditorNode;
  readonly pos: number;
  readonly lines: readonly EditorLine[];
}

export function editorBlocks(document: EditorNode): EditorBlock[] {
  const blocks: EditorBlock[] = [];
  document.forEach((node, pos, block) => {
    const lines: EditorLine[] = [];
    let from = pos + 1;
    const line = (to: number, own: EditorNode | null = null) =>
      lines.push({ block, from, to, own });
    if (node.type === nodes.paragraph) {
      node.forEach((child, offset) => {
        if (child.type !== nodes.line_break) return;
        line(pos + 1 + offset);
        from = pos + 1 + offset + 1;
      });
      line(pos + 1 + node.content.size);
    } else if (node.type === nodes.code_block)
      for (const text of node.textContent.split("\n")) {
        line(from + text.length);
        from += text.length + 1;
      }
    else
      node.forEach((child, offset) => {
        from = pos + 1 + offset + 1;
        line(from + child.content.size, child);
      });
    blocks.push({ node, pos, lines });
  });
  return blocks;
}

/** The lines a selection touches. One that ends where a line starts takes
 * nothing of that line. */
export function touchedLines(
  blocks: readonly EditorBlock[],
  { from, to }: { readonly from: number; readonly to: number },
): readonly EditorLine[] {
  const touched = blocks
    .flatMap((block) => block.lines)
    .filter((line) => to >= line.from && from <= line.to);
  return touched.length > 1 && touched.at(-1)?.from === to
    ? touched.slice(0, -1)
    : touched;
}

/** The block a line form makes of lines. */
export type LineTarget =
  | { readonly kind: "paragraph" }
  | { readonly kind: "code"; readonly language: CodeLanguage | null }
  | { readonly kind: "list"; readonly ordered: boolean }
  | { readonly kind: "strip" };

/** Whether a block holds its lines as text alone. */
const isFlat = (node: EditorNode) =>
  node.type === nodes.code_block || node.type === nodes.strip;

// A block made of lines, and the line each of its own lines is; null for a
// line that was put in.
interface Made {
  readonly node: EditorNode;
  readonly lines: readonly (EditorLine | null)[];
}

function paragraphOf(document: EditorNode, lines: readonly EditorLine[]): Made {
  return {
    node: nodes.paragraph.create(
      null,
      lines.flatMap((line, index) => [
        ...(index > 0 ? [nodes.line_break.create()] : []),
        ...document.slice(line.from, line.to).content.content,
      ]),
    ),
    lines,
  };
}

function codeOf(
  document: EditorNode,
  lines: readonly (EditorLine | null)[],
  language: CodeLanguage | null,
): Made {
  const text = lines
    .map((line) => (line ? document.textBetween(line.from, line.to) : ""))
    .join("\n");
  return {
    node: nodes.code_block.create(
      { language },
      text === "" ? null : slideTextSchema.text(text),
    ),
    lines,
  };
}

/** The part of a block that keeps its form when other lines leave it. */
function rest(
  document: EditorNode,
  block: EditorBlock,
  lines: readonly EditorLine[],
): Made[] {
  if (lines.length === 0) return [];
  if (block.node.type === nodes.paragraph)
    return [paragraphOf(document, lines)];
  if (block.node.type === nodes.code_block)
    return [
      codeOf(document, lines, block.node.attrs.language as CodeLanguage | null),
    ];
  return [
    {
      node: block.node.copy(
        Fragment.from(lines.flatMap((line) => line.own ?? [])),
      ),
      lines,
    },
  ];
}

/** The lines in runs that stood in one block. */
function byBlock(lines: readonly EditorLine[]): EditorLine[][] {
  const groups: EditorLine[][] = [];
  for (const line of lines) {
    const group = groups.at(-1);
    if (group?.[0]?.block === line.block) group.push(line);
    else groups.push([line]);
  }
  return groups;
}

function make(
  document: EditorNode,
  blocks: readonly EditorBlock[],
  lines: readonly EditorLine[],
  target: LineTarget,
): Made[] {
  const inline = (line: EditorLine) =>
    document.slice(line.from, line.to).content;
  if (target.kind === "list")
    return [
      {
        node: nodes.list.create(
          { ordered: target.ordered },
          lines.map((line) => {
            const item = line.own?.type === nodes.item ? line.own : null;
            return nodes.item.create(
              {
                ordered: target.ordered,
                key: item?.attrs.key ?? null,
                marker:
                  target.ordered && item?.attrs.ordered
                    ? item.attrs.marker
                    : "",
              },
              inline(line),
            );
          }),
        ),
        lines,
      },
    ];
  if (target.kind === "strip")
    return [
      {
        node: nodes.strip.create(
          null,
          lines.map((line) => {
            const text = document.textBetween(line.from, line.to);
            const color: Color =
              line.own?.type === nodes.segment
                ? (line.own.attrs.color as Color)
                : "grey";
            return nodes.segment.create(
              { color },
              text === "" ? null : slideTextSchema.text(text),
            );
          }),
        ),
        lines,
      },
    ];
  const groups = byBlock(lines);
  const isParagraph = (group: readonly EditorLine[]) =>
    blocks[group[0]?.block ?? -1]?.node.type === nodes.paragraph;
  if (target.kind === "code")
    // Two paragraphs stay apart by an empty line, which is how paragraphs
    // come back out of a code block below.
    return [
      codeOf(
        document,
        groups.flatMap((group, index) => {
          const before = groups[index - 1];
          return before && isParagraph(before) && isParagraph(group)
            ? [null, ...group]
            : group;
        }),
        target.language,
      ),
    ];
  return groups.flatMap((group) => {
    if (blocks[group[0]?.block ?? -1]?.node.type !== nodes.code_block)
      return [paragraphOf(document, group)];
    // An empty line of code separates paragraphs. It becomes an empty
    // paragraph, which stays only while the caret stands in it.
    const parts: EditorLine[][] = [];
    let open = false;
    for (const line of group) {
      const empty = line.from === line.to;
      if (open && !empty) parts.at(-1)?.push(line);
      else parts.push([line]);
      open = !empty;
    }
    return parts.map((part) => paragraphOf(document, part));
  });
}

const sameList = (left: EditorNode | undefined, right: EditorNode) =>
  left?.type === nodes.list &&
  right.type === nodes.list &&
  left.attrs.ordered === right.attrs.ordered;

const joined = (left: Made, right: Made): Made => ({
  node: left.node.copy(left.node.content.append(right.node.content)),
  lines: [...left.lines, ...right.lines],
});

/**
 * Makes `target` of the lines the selection touches; the other lines of
 * their blocks keep their form, and a list joins a list of its kind right
 * before or after it. The selection stays on the characters it was on.
 */
export function convertLines(tr: Transaction, target: LineTarget): Transaction {
  const { doc, selection } = tr;
  const blocks = editorBlocks(doc);
  const touched = touchedLines(blocks, selection);
  const first = blocks[touched[0]?.block ?? -1];
  const last = blocks[touched.at(-1)?.block ?? -1];
  if (!first || !last) return tr;
  const before = first.lines.slice(
    0,
    first.lines.indexOf(touched[0] as EditorLine),
  );
  const after = last.lines.slice(
    last.lines.indexOf(touched.at(-1) as EditorLine) + 1,
  );
  let made = [
    ...rest(doc, first, before),
    ...make(doc, blocks, touched, target),
    ...rest(doc, last, after),
  ];
  let start = blocks.indexOf(first);
  let end = blocks.indexOf(last);
  if (target.kind === "list") {
    const left = blocks[start - 1];
    const right = blocks[end + 1];
    if (
      before.length === 0 &&
      left &&
      sameList(left.node, made[0]?.node ?? doc)
    ) {
      made = [{ node: left.node, lines: left.lines }, ...made];
      start -= 1;
    }
    if (
      after.length === 0 &&
      right &&
      sameList(right.node, made.at(-1)?.node ?? doc)
    ) {
      made = [...made, { node: right.node, lines: right.lines }];
      end += 1;
    }
    const lists: Made[] = [];
    for (const next of made) {
      const previous = lists.at(-1);
      if (previous && sameList(previous.node, next.node))
        lists[lists.length - 1] = joined(previous, next);
      else lists.push(next);
    }
    made = lists;
  }
  const from = blocks[start]?.pos ?? 0;
  const until = blocks[end];
  tr.replaceWith(
    from,
    until ? until.pos + until.node.nodeSize : from,
    made.map(({ node }) => node),
  );
  // Each new line is an old one, so a place in the old line has its place in
  // the new one: as far in, or as many characters in where only text stayed.
  const now = editorBlocks(tr.doc).slice(start, start + made.length);
  const places = new Map<EditorLine, { line: EditorLine; flat: boolean }>();
  now.forEach(({ node, lines }, block) => {
    lines.forEach((line, index) => {
      const old = made[block]?.lines[index];
      if (old) places.set(old, { line, flat: isFlat(node) });
    });
  });
  const place = (at: number) => {
    const known = [...places.keys()];
    const old =
      known.find((line) => at >= line.from && at <= line.to) ??
      (at < (known[0]?.from ?? 0) ? known[0] : known.at(-1));
    const to = old && places.get(old);
    if (!old || !to) return from + 1;
    const inside = Math.min(Math.max(at, old.from), old.to);
    return (
      to.line.from +
      (to.flat ? doc.textBetween(old.from, inside).length : inside - old.from)
    );
  };
  tr.setSelection(
    TextSelection.create(
      tr.doc,
      place(selection.anchor),
      place(selection.head),
    ),
  );
  return tr;
}

/** Puts the text of `lower`, the line after `upper`, at the end of `upper`.
 * Other lines of its block stay as they are. */
export function joinLines(
  tr: Transaction,
  upper: EditorLine,
  lower: EditorLine,
): Transaction {
  const blocks = editorBlocks(tr.doc);
  const into = blocks[upper.block];
  const out = blocks[lower.block];
  if (!into || !out) return tr;
  const text = tr.doc.textBetween(lower.from, lower.to);
  const moved = isFlat(into.node)
    ? text === ""
      ? Fragment.empty
      : Fragment.from(slideTextSchema.text(text))
    : tr.doc.slice(lower.from, lower.to).content;
  if (out.lines.length === 1) tr.delete(out.pos, out.pos + out.node.nodeSize);
  else if (lower.own) tr.delete(lower.from - 1, lower.to + 1);
  else if (upper.block === lower.block) tr.delete(upper.to, lower.to);
  else tr.delete(lower.from, lower.to + 1);
  tr.insert(upper.to, moved);
  return tr.setSelection(TextSelection.create(tr.doc, upper.to));
}
