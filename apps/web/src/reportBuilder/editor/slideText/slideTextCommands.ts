// The text tools' commands (Report Composition REQ-RC-109, Design §13.2), as
// changes to the editor's state. A run, a badge and a swatch are forms of the
// selected characters; a list, a code block, a strip and a table are forms of
// whole lines (slideTextLines). Every command keeps every character it works
// on, except those that remove a table's rows or columns (slideTextTables).

import type { CodeLanguage, Color } from "@cartulary/slide-kit";
import type { Node as EditorNode } from "prosemirror-model";
import {
  type EditorState,
  TextSelection,
  type Transaction,
} from "prosemirror-state";

import {
  isTableCommand,
  type TextCommand,
  type TextForm,
  type TextFormState,
} from "../textForms";
import { isLabel, marks, nodes, slideTextSchema } from "./slideTextDocument";
import {
  convertLines,
  type EditorLine,
  editorBlocks,
  type LineTarget,
  touchedLines,
} from "./slideTextLines";
import { holdsCells } from "./slideTextSelection";
import { tablePlace, tableTransaction } from "./slideTextTables";
import { markerNumber } from "./slideTextUpkeep";
import { columnPercent } from "./tableWidths";

type RunForm = "bold" | "italic" | "code";
type LabelForm = "badge" | "swatch";
type LineForm = Exclude<TextForm, RunForm | LabelForm>;
const runForms: readonly RunForm[] = ["bold", "italic", "code"];
const labelForms: readonly LabelForm[] = ["badge", "swatch"];
const lineForms: Readonly<Record<LineForm, LineTarget>> = {
  bullets: { kind: "list", ordered: false },
  numbers: { kind: "list", ordered: true },
  code_block: { kind: "code", language: null },
  strip: { kind: "strip" },
  table: { kind: "table" },
};

/** Whether a node's text can hold runs, badges and swatches. */
const holdsForms = (node: EditorNode) =>
  node.type === nodes.paragraph ||
  node.type === nodes.item ||
  node.type === nodes.words;

/** A stretch of selected characters in one text node. */
interface Stretch {
  readonly node: EditorNode;
  readonly parent: EditorNode;
  readonly from: number;
  readonly to: number;
}

function selectedStretches(state: EditorState): Stretch[] {
  const stretches: Stretch[] = [];
  for (const { $from, $to } of state.selection.ranges)
    state.doc.nodesBetween($from.pos, $to.pos, (node, pos, parent) => {
      if (!node.isText || !parent) return;
      const from = Math.max($from.pos, pos);
      const to = Math.min($to.pos, pos + node.nodeSize);
      if (to > from) stretches.push({ node, parent, from, to });
    });
  return stretches.sort((one, other) => one.from - other.from);
}

/** The nodes `wanted` accepts that hold the caret or selected characters. */
function touchedNodes(
  state: EditorState,
  wanted: (node: EditorNode) => boolean,
): { node: EditorNode; pos: number }[] {
  const { $from, empty, ranges } = state.selection;
  if (empty)
    return wanted($from.parent)
      ? [{ node: $from.parent, pos: $from.before() }]
      : [];
  const found: { node: EditorNode; pos: number }[] = [];
  for (const { $from, $to } of ranges)
    state.doc.nodesBetween($from.pos, $to.pos, (node, pos) => {
      if (
        wanted(node) &&
        pos + 1 < $to.pos &&
        pos + node.nodeSize - 1 > $from.pos
      )
        found.push({ node, pos });
    });
  return found.sort((one, other) => one.pos - other.pos);
}

const isColored = (node: EditorNode) =>
  isLabel(node) || node.type === nodes.segment;

const hasLineForm = (block: EditorNode | undefined, form: LineForm) => {
  const target = lineForms[form];
  switch (target.kind) {
    case "list":
      return (
        block?.type === nodes.list && block.attrs.ordered === target.ordered
      );
    case "code":
      return block?.type === nodes.code_block;
    default:
      return block?.type === nodes[target.kind];
  }
};

/** The one value all of `values` have; undefined when they differ. */
const shared = <Value>(values: readonly Value[]): Value | undefined =>
  values.every((value) => value === values[0]) ? values[0] : undefined;

/** What the ribbon shows for the selection. */
export function textFormState(state: EditorState): TextFormState {
  const { $from, empty } = state.selection;
  const blocks = editorBlocks(state.doc);
  const lines = touchedLines(blocks, state.selection);
  const touched = lines.flatMap((line) => blocks[line.block]?.node ?? []);
  const stretches = selectedStretches(state);
  const markable = stretches.filter(({ parent }) => holdsForms(parent));
  const typedNext = state.storedMarks ?? $from.marks();
  const selected = new Set<TextForm>();
  const available = new Set<TextForm>();
  for (const form of runForms) {
    if (empty ? !holdsForms($from.parent) : markable.length === 0) continue;
    available.add(form);
    if (
      empty
        ? typedNext.some((mark) => mark.type === marks[form])
        : markable.length === stretches.length &&
          markable.every(({ node }) => node.marks[0]?.type === marks[form])
    )
      selected.add(form);
  }
  const tables = touched.filter((block) => block.type === nodes.table);
  for (const form of Object.keys(lineForms) as LineForm[]) {
    // A table takes no other line form, and gives up its own whole.
    if (
      tables.length > 0 &&
      (form !== "table" || tables.length < touched.length)
    )
      continue;
    available.add(form);
    if (touched.every((block) => hasLineForm(block, form))) selected.add(form);
  }
  if (
    (empty || stretches.length > 0) &&
    touched.every(
      (block) =>
        block.type === nodes.paragraph ||
        block.type === nodes.list ||
        block.type === nodes.table,
    )
  )
    for (const form of labelForms) {
      available.add(form);
      if (
        empty
          ? $from.parent.type === nodes[form]
          : stretches.every(({ parent }) => parent.type === nodes[form])
      )
        selected.add(form);
    }
  const colored =
    empty || stretches.every(({ parent }) => isColored(parent))
      ? touchedNodes(state, isColored)
      : [];
  const list = touched[0];
  const place = tablePlace(state.selection);
  return {
    selected,
    available,
    language: touched.every((block) => block.type === nodes.code_block)
      ? {
          value: shared(
            touched.map((block) => block.attrs.language as CodeLanguage | null),
          ),
        }
      : null,
    color:
      colored.length > 0
        ? {
            value: shared(colored.map(({ node }) => node.attrs.color as Color)),
          }
        : null,
    start:
      list?.type === nodes.list &&
      list.attrs.ordered &&
      lines.every((line) => line.block === lines[0]?.block)
        ? { value: markerNumber(list.firstChild?.attrs.marker) }
        : null,
    table: place && {
      header: place.table.attrs.header as boolean,
      columnPercent: columnPercent(
        place.table.attrs.widths as readonly number[],
        place.column,
      ),
    },
  };
}

function formRun(state: EditorState, form: RunForm, has: boolean): Transaction {
  const { tr } = state;
  const mark = marks[form].create();
  if (state.selection.empty) return tr.setStoredMarks(has ? [] : [mark]);
  // Characters in code, a strip, a badge or a swatch take no mark.
  for (const { node, from, to } of selectedStretches(state)) {
    if (has) tr.removeMark(from, to, marks[form]);
    else if (node.marks[0]?.type !== marks[form]) tr.addMark(from, to, mark);
  }
  return tr;
}

/** The selected part of a line that a badge or a swatch takes: whole badges
 * and swatches, and no white space at its ends. */
function labelRange(state: EditorState, line: EditorLine) {
  const { doc, selection } = state;
  const range = selection.ranges.find(
    ({ $from, $to }) => $to.pos >= line.from && $from.pos <= line.to,
  );
  const outside = (at: number, side: "before" | "after") => {
    const $at = doc.resolve(at);
    return isLabel($at.parent) ? $at[side]() : at;
  };
  let from = outside(
    Math.max(range?.$from.pos ?? line.from, line.from),
    "before",
  );
  let to = outside(Math.min(range?.$to.pos ?? line.to, line.to), "after");
  const blank = /^\p{White_Space}*/u;
  const lead = blank.exec(doc.resolve(from).nodeAfter?.text ?? "")?.[0] ?? "";
  if (from + lead.length < to) from += lead.length;
  const ending = doc.resolve(to).nodeBefore?.text ?? "";
  const trail = /\p{White_Space}*$/u.exec(ending)?.[0] ?? "";
  if (to - trail.length > from) to -= trail.length;
  return { from, to, text: from < to ? doc.textBetween(from, to) : "" };
}

function formLabel(
  state: EditorState,
  form: LabelForm,
  has: boolean,
): Transaction {
  const { tr, doc, selection } = state;
  const { $from, empty } = selection;
  const labels = touchedNodes(state, isLabel);
  if (has) {
    // The words stay, as plain characters where the badge stood.
    let { anchor, head } = selection;
    for (const { node, pos } of labels.reverse()) {
      const inside = (at: number) =>
        at > pos + node.nodeSize - 1 ? at - 2 : at > pos ? at - 1 : at;
      tr.replaceWith(pos, pos + node.nodeSize, node.content);
      anchor = inside(anchor);
      head = inside(head);
    }
    if (holdsCells(selection)) return tr;
    return tr.setSelection(TextSelection.create(tr.doc, anchor, head));
  }
  if (
    empty
      ? isLabel($from.parent)
      : selectedStretches(state).every(({ parent }) => isLabel(parent))
  ) {
    const { anchor, head } = selection;
    for (const { node, pos } of labels)
      tr.setNodeMarkup(pos, nodes[form], node.attrs);
    if (holdsCells(selection)) return tr;
    return tr.setSelection(TextSelection.create(tr.doc, anchor, head));
  }
  if (empty)
    return tr
      .insert($from.pos, nodes[form].create())
      .setSelection(TextSelection.create(tr.doc, $from.pos + 1));
  const ranges = touchedLines(editorBlocks(doc), selection)
    .map((line) => labelRange(state, line))
    .filter(({ text }) => text !== "");
  for (const { from, to, text } of [...ranges].reverse())
    tr.replaceWith(
      from,
      to,
      nodes[form].create(null, slideTextSchema.text(text)),
    );
  const first = ranges[0];
  const last = ranges.at(-1);
  if (!first || !last || holdsCells(selection)) return tr;
  const end = tr.mapping.map(last.to) - 1;
  return tr.setSelection(TextSelection.create(tr.doc, first.from + 1, end));
}

function formLines(state: EditorState, form: LineForm, has: boolean) {
  if (has) return convertLines(state.tr, { kind: "paragraph" });
  const target = lineForms[form];
  if (target.kind !== "code") return convertLines(state.tr, target);
  const blocks = editorBlocks(state.doc);
  const code = touchedLines(blocks, state.selection)
    .map((line) => blocks[line.block]?.node)
    .find((block) => block?.type === nodes.code_block);
  return convertLines(state.tr, {
    kind: "code",
    language: (code?.attrs.language ?? null) as CodeLanguage | null,
  });
}

/** What a text tool, a menu or a field of the ribbon does; null when the
 * selection takes nothing of it. */
export function commandTransaction(
  state: EditorState,
  command: TextCommand,
): Transaction | null {
  if (isTableCommand(command)) return tableTransaction(state.tr, command);
  const forms = textFormState(state);
  if (command.kind === "form") {
    const { form } = command;
    if (!forms.available.has(form)) return null;
    const has = forms.selected.has(form);
    if (form === "bold" || form === "italic" || form === "code")
      return formRun(state, form, has);
    if (form === "badge" || form === "swatch")
      return formLabel(state, form, has);
    return formLines(state, form, has);
  }
  const { tr } = state;
  if (command.kind === "color") {
    if (!forms.color) return null;
    for (const { pos } of touchedNodes(state, isColored))
      tr.setNodeAttribute(pos, "color", command.color);
    return tr;
  }
  const blocks = editorBlocks(state.doc);
  const touched = new Set(
    touchedLines(blocks, state.selection).map((line) => line.block),
  );
  if (command.kind === "language") {
    if (!forms.language) return null;
    for (const block of touched)
      tr.setNodeAttribute(
        blocks[block]?.pos ?? 0,
        "language",
        command.language,
      );
    return tr;
  }
  if (!forms.start) return null;
  for (const block of touched) {
    const { node, pos } = blocks[block] ?? {};
    node?.forEach((_, offset, index) => {
      tr.setNodeAttribute(
        (pos ?? 0) + 1 + offset,
        "marker",
        `${command.start + index}.`,
      );
    });
  }
  return tr;
}
