// Edits the drawing editor makes to flowchart text (Design §13.2). An edit
// changes only the statements holding what it concerns, the class, style
// and linkStyle statements naming it, and new lines for what it adds; every
// other byte stays as the analyst wrote it. Text the editor writes is
// canonical: quoted labels, an `id@` on every new arrow, palette classes
// for colors and an icon form after the node for an icon.

import { type DeckIconName, deckIconText } from "./deck-icons.ts";
import { shownLabel, writtenLabel } from "./flowchart-label.ts";
import {
  type ArrowColor,
  type BoxColor,
  type PaletteClass,
  paletteClassDef,
} from "./flowchart-palette.ts";
import {
  type FlowArrow,
  type Flowchart,
  type FlowFormKey,
  type FlowGroup,
  type FlowHead,
  type FlowIconForm,
  type FlowLineStyle,
  type FlowLink,
  type FlowMention,
  type FlowShape,
  type FlowStatement,
  readFlowchart,
  styleSemicolons,
  type TextSpan,
} from "./flowchart-text.ts";

export type FlowchartEdit =
  | {
      readonly kind: "add_box";
      readonly id: string;
      readonly label: string;
      readonly shape: FlowShape;
      readonly group?: string | null;
      readonly color?: BoxColor | null;
    }
  | {
      readonly kind: "set_box_label";
      readonly box: string;
      readonly label: string;
    }
  // A box is drawn as its shape or as an icon: giving it a shape takes its
  // icon away.
  | {
      readonly kind: "set_box_shape";
      readonly box: string;
      readonly shape: FlowShape;
    }
  // Gives the box an icon of the deck icon list (Report Composition
  // REQ-RC-119) or, with null, takes its icon away. The box keeps the label
  // it shows, except that an icon box without a label shows its ID once its
  // icon is gone, where its text gives it no other label.
  | {
      readonly kind: "set_box_icon";
      readonly box: string;
      readonly icon: DeckIconName | null;
    }
  | {
      readonly kind: "set_box_color";
      readonly box: string;
      readonly color: BoxColor | null;
    }
  | { readonly kind: "delete_box"; readonly box: string }
  | {
      readonly kind: "add_arrow";
      readonly id: string;
      readonly from: string;
      readonly to: string;
      readonly label: string;
      readonly line: FlowLineStyle;
      readonly head: FlowHead;
      readonly bothEnds?: boolean;
    }
  | {
      readonly kind: "set_arrow_label";
      readonly arrow: number;
      readonly label: string;
    }
  | {
      readonly kind: "set_arrow_style";
      readonly arrow: number;
      readonly line: FlowLineStyle;
      readonly head: FlowHead;
      readonly bothEnds: boolean;
      // Turns the arrow around: Mermaid draws a single arrowhead only at an
      // arrow's end, so an arrowhead at its start is one at the end of the
      // arrow running the other way. The arrow keeps its place, ID and label.
      readonly reverse?: boolean;
    }
  | {
      readonly kind: "set_arrow_color";
      readonly arrow: number;
      readonly color: ArrowColor | null;
    }
  | { readonly kind: "delete_arrow"; readonly arrow: number }
  // Gives each listed arrow without an ID the lowest free `e` ID, in the
  // order listed, so a deck can name it (a step or a source's target). An
  // arrow that has an ID keeps it. Arrows keep their order and their text.
  | { readonly kind: "name_arrows"; readonly arrows: readonly number[] }
  | {
      readonly kind: "add_group";
      readonly id: string;
      readonly title: string;
      readonly boxes: readonly string[];
    }
  | {
      readonly kind: "set_group_title";
      readonly group: string;
      readonly title: string;
    }
  | { readonly kind: "ungroup"; readonly group: string }
  | {
      readonly kind: "move_box";
      readonly box: string;
      readonly group: string | null;
    };

// --- IDs ---------------------------------------------------------------------

// Every name an ID could clash with: boxes, groups, written arrow IDs, the
// IDs Mermaid generates for the other arrows (a box of that name would be
// dropped), class names and the IDs class statements name.
function takenNames(chart: Flowchart): Set<string> {
  const names = new Set([
    ...chart.boxes.map((box) => box.id),
    ...chart.groups.map((group) => group.id),
    ...chart.classNames,
    // A class statement may name a box before it exists.
    ...chart.statements.flatMap((st) =>
      st.kind === "class" ? st.ids.map(({ id }) => id) : [],
    ),
  ]);
  const between = new Map<string, number>();
  for (const arrow of chart.arrows) {
    if (arrow.id) names.add(arrow.id);
    const ends = `${arrow.from}_${arrow.to}`;
    const count = between.get(ends) ?? 0;
    names.add(`L_${ends}_${count === 0 ? 0 : count + 1}`);
    between.set(ends, count + 1);
  }
  return names;
}

// A letter and a number never spell a Mermaid keyword.
function unusedId(chart: Flowchart, prefix: string): string {
  const taken = takenNames(chart);
  let number = 1;
  while (taken.has(`${prefix}${number}`)) number += 1;
  return `${prefix}${number}`;
}

export const newBoxId = (chart: Flowchart) => unusedId(chart, "n");
export const newArrowId = (chart: Flowchart) => unusedId(chart, "e");
export const newGroupId = (chart: Flowchart) => unusedId(chart, "g");

// An ID the caller chose must be free and read back as itself.
function checkNewId(
  chart: Flowchart,
  id: string,
  kind: "box" | "arrow" | "group",
): void {
  const probe = {
    box: `flowchart TB\n${id}\n`,
    arrow: `flowchart TB\n${id}x0 ${id}@--> ${id}x1\n`,
    group: `flowchart TB\nsubgraph ${id}["t"]\nend\n`,
  }[kind];
  const reading = readFlowchart(probe);
  const read =
    reading.ok &&
    {
      box: reading.chart.boxes[0]?.id,
      arrow: reading.chart.arrows[0]?.id,
      group: reading.chart.groups[0]?.id,
    }[kind] === id;
  if (!read || takenNames(chart).has(id))
    throw new Error(`flowchart_edit_unusable_id: ${JSON.stringify(id)}`);
}

// --- Writing -----------------------------------------------------------------

const shapeBrackets: Readonly<Record<FlowShape, readonly [string, string]>> = {
  square: ["[", "]"],
  round: ["(", ")"],
  stadium: ["([", "])"],
  subroutine: ["[[", "]]"],
  cylinder: ["[(", ")]"],
  circle: ["((", "))"],
  doublecircle: ["(((", ")))"],
  diamond: ["{", "}"],
  hexagon: ["{{", "}}"],
  lean_right: ["[/", "/]"],
  lean_left: ["[\\", "\\]"],
  trapezoid: ["[/", "\\]"],
  inv_trapezoid: ["[\\", "/]"],
  odd: [">", "]"],
};

const headMarks: Readonly<Record<FlowHead, readonly [string, string]>> = {
  arrow: ["<", ">"],
  none: ["", ""],
  circle: ["o", "o"],
  cross: ["x", "x"],
};

// The link Mermaid reads as this line, head and length.
function linkText(
  line: FlowLineStyle,
  head: FlowHead,
  bothEnds: boolean,
  length: number,
): string {
  if (
    (line === "invisible" && head !== "none") ||
    (bothEnds && head === "none")
  )
    throw new Error(`flowchart_edit_unwritable_arrow: ${line} ${head}`);
  if (line === "invisible") return "~".repeat(length + 2);
  if (line === "dotted") {
    const [start, end] = headMarks[head];
    return `${bothEnds ? start : ""}-${".".repeat(length)}-${end}`;
  }
  const stroke = line === "thick" ? "=" : "-";
  if (head === "none") return stroke.repeat(length + 2);
  const [start, end] = headMarks[head];
  return `${bothEnds ? start : ""}${stroke.repeat(length + 1)}${end}`;
}

const pipedLabel = (label: string) =>
  label === "" ? "" : `|${writtenLabel(label)}|`;

const shaped = (shape: FlowShape, label: string) => {
  const [open, close] = shapeBrackets[shape];
  return `${open}${writtenLabel(label)}${close}`;
};

// An arrow as the text of its own statement.
interface ArrowWrite {
  readonly id: string | null;
  // The link and its label.
  readonly link: string;
  // Written from its `to` box to its `from` box.
  readonly reverse?: boolean;
}
const arrowStatement = (from: string, write: ArrowWrite, to: string) =>
  `${from} ${write.id === null ? "" : `${write.id}@`}${write.link} ${to}`;

// A line Mermaid's encodeEntities would cut a `;` from ends with one.
function guarded(line: string): string {
  const cut = styleSemicolons.some((pattern) =>
    new RegExp(pattern.source).test(line),
  );
  return cut && !line.trimEnd().endsWith(";") ? `${line};` : line;
}

// --- The draft ---------------------------------------------------------------

interface Change {
  readonly from: number;
  readonly to: number;
  readonly text: string;
}

// Changes to the chart's lines, applied together when printed. A changed
// line left blank is dropped; new lines take the chart's line end.
class Draft {
  private readonly chart: Flowchart;
  private readonly changes = new Map<number, Change[]>();
  private readonly before = new Map<number, string[]>();
  private readonly after = new Map<number, string[]>();

  constructor(chart: Flowchart) {
    this.chart = chart;
  }

  text(line: number): string {
    return (this.chart.lines[line - 1]?.pieces ?? [])
      .map((piece) => piece.text)
      .join("");
  }

  slice(span: TextSpan): string {
    return this.text(span.line).slice(span.from, span.to);
  }

  indent(line: number): string {
    return /^[^\S\n]*/.exec(this.text(line))?.[0] ?? "";
  }

  replace(span: TextSpan, text: string): void {
    const changes = this.changes.get(span.line) ?? [];
    if (
      changes.some((change) => change.from < span.to && span.from < change.to)
    )
      throw new Error("flowchart_edit_overlap");
    changes.push({ from: span.from, to: span.to, text });
    this.changes.set(span.line, changes);
  }

  insertBefore(line: number, lines: readonly string[]): void {
    this.before.set(line, [...(this.before.get(line) ?? []), ...lines]);
  }

  insertAfter(line: number, lines: readonly string[]): void {
    this.after.set(line, [...(this.after.get(line) ?? []), ...lines]);
  }

  print(): string {
    const eol = this.chart.lines.find((line) => line.end !== "")?.end ?? "\n";
    const out: { text: string; end: string }[] = [];
    const add = (lines: readonly string[] | undefined) => {
      for (const text of lines ?? [])
        out.push({ text: guarded(text), end: eol });
    };
    this.chart.lines.forEach((line, index) => {
      const number = index + 1;
      add(this.before.get(number));
      const changes = this.changes.get(number);
      let text = this.text(number);
      if (changes) {
        for (const change of [...changes].sort((a, b) => b.from - a.from))
          text =
            text.slice(0, change.from) + change.text + text.slice(change.to);
        if (text.trim() !== "")
          out.push({ text: guarded(text), end: line.end });
      } else out.push({ text, end: line.end });
      add(this.after.get(number));
    });
    // The text keeps ending as it did: the reader's last line has no end.
    return out
      .map((line, index) =>
        index === out.length - 1 ? line.text : line.text + (line.end || eol),
      )
      .join("");
  }
}

// --- Statements --------------------------------------------------------------

type Chain = Extract<FlowStatement, { kind: "chain" }>;
type Subgraph = Extract<FlowStatement, { kind: "subgraph" }>;
type ClassStatement = Extract<FlowStatement, { kind: "class" }>;

const chains = (chart: Flowchart) =>
  chart.statements.filter((st): st is Chain => st.kind === "chain");

function removeStatement(draft: Draft, st: FlowStatement): void {
  draft.replace(
    {
      line: st.span.line,
      from: st.span.from,
      to: st.separator?.to ?? st.span.to,
    },
    "",
  );
}

// Puts statements in place of one: on its line, the first in its place and
// the others on lines after it; beside other statements, all in its place.
function replaceStatement(
  draft: Draft,
  st: FlowStatement,
  texts: readonly string[],
): void {
  const [first, ...rest] = texts;
  if (first === undefined) {
    removeStatement(draft, st);
    return;
  }
  const line = draft.text(st.span.line);
  const alone =
    line.slice(0, st.span.from).trim() === "" &&
    line.slice(st.separator?.to ?? st.span.to).trim() === "";
  if (!alone) {
    draft.replace(st.span, texts.join("; "));
    return;
  }
  draft.replace(st.span, first);
  const indent = draft.indent(st.span.line);
  draft.insertAfter(
    st.span.line,
    rest.map((text) => indent + text),
  );
}

function removeClassTargets(
  draft: Draft,
  st: ClassStatement,
  ids: ReadonlySet<string>,
): void {
  const kept = st.ids.filter(({ id }) => !ids.has(id));
  if (kept.length === st.ids.length) return;
  if (kept.length === 0) {
    removeStatement(draft, st);
    return;
  }
  const first = st.ids[0]?.span as TextSpan;
  const last = st.ids[st.ids.length - 1]?.span as TextSpan;
  draft.replace(
    { line: first.line, from: first.from, to: last.to },
    kept.map(({ id }) => id).join(","),
  );
}

// Points every linkStyle index at its arrow's new index, dropping deleted
// arrows and the statements left with none.
function remapLinkStyles(
  draft: Draft,
  chart: Flowchart,
  moved: (index: number) => number | null,
  skip: ReadonlySet<FlowStatement> = new Set(),
): void {
  for (const st of chart.statements) {
    if (st.kind !== "linkStyle" || !st.indexes || !st.list || skip.has(st))
      continue;
    const indexes = st.indexes
      .map(moved)
      .filter((index): index is number => index !== null);
    if (indexes.length === 0) removeStatement(draft, st);
    else if (indexes.join() !== st.indexes.join())
      draft.replace(st.list, indexes.join(","));
  }
}

// The mention that creates each box: its first, where Mermaid adds the
// vertex. A style statement creates its box too.
function creatingMentions(chart: Flowchart): Set<FlowMention> {
  const seen = new Set<string>();
  const creating = new Set<FlowMention>();
  for (const st of chart.statements) {
    if (st.kind === "style") seen.add(st.id);
    if (st.kind !== "chain") continue;
    for (const mention of st.nodes.flat())
      if (!seen.has(mention.id)) {
        seen.add(mention.id);
        creating.add(mention);
      }
  }
  return creating;
}

type Place = readonly [line: number, column: number];
const placeOf = (span: TextSpan): Place => [span.line, span.from];
const earlier = (a: Place, b: Place) =>
  a[0] < b[0] || (a[0] === b[0] && a[1] < b[1]);

// Where Mermaid creates a box: its first mention or style statement.
function creation(chart: Flowchart, box: string): Place {
  const st = chart.statements.find(
    (candidate) =>
      (candidate.kind === "style" && candidate.id === box) ||
      (candidate.kind === "chain" &&
        candidate.nodes.some((group) =>
          group.some((mention) => mention.id === box),
        )),
  );
  return st ? placeOf(st.span) : [Number.POSITIVE_INFINITY, 0];
}

// A class statement before a box exists names nothing. When a new mention
// creates boxes earlier, they leave the class statements between, which
// would otherwise start to name them.
function keepDeadClasses(
  draft: Draft,
  chart: Flowchart,
  boxes: readonly string[],
  mentioned: Place,
): void {
  const created = new Map(boxes.map((box) => [box, creation(chart, box)]));
  for (const st of chart.statements) {
    if (st.kind !== "class" || !earlier(mentioned, placeOf(st.span))) continue;
    const dead = st.ids
      .map(({ id }) => id)
      .filter((id) => {
        const place = created.get(id);
        return place !== undefined && earlier(placeOf(st.span), place);
      });
    if (dead.length > 0) removeClassTargets(draft, st, new Set(dead));
  }
}

// Mentions as statements that say what each says, in the order Mermaid
// makes it so. Mermaid gives a node its icon form once it has read the next
// node of its `&` list, so a form whose neighbours change goes on a line of
// its own, where Mermaid applies it at once. `kept` tells the boxes that
// stay; `said` tells whether a mention's ID, brackets and class say
// anything.
function mentionLines(
  draft: Draft,
  lists: readonly (readonly FlowMention[])[],
  kept: (mention: FlowMention) => boolean,
  said: (mention: FlowMention) => boolean,
): string[] {
  const effects: { mention: FlowMention; form: FlowIconForm | null }[] = [];
  for (const list of lists) {
    list.forEach((mention, index) => {
      effects.push({ mention, form: null });
      const before = list[index - 1];
      if (before?.form) effects.push({ mention: before, form: before.form });
    });
    const last = list.at(-1);
    if (last?.form) effects.push({ mention: last, form: last.form });
  }
  const live = effects.filter(({ mention }) => kept(mention));
  const lines: string[] = [];
  let line: string[] = [];
  const end = () => {
    if (line.length > 0) lines.push(line.join(" & "));
    line = [];
  };
  live.forEach(({ mention, form }, index) => {
    if (form) {
      // A form right after its own mention stayed with it.
      if (live[index - 1]?.mention === mention && !live[index - 1]?.form)
        return;
      end();
      lines.push(mention.id + draft.slice(form.span));
    } else if (live[index + 1]?.mention === mention && live[index + 1]?.form) {
      line.push(draft.slice(mention.span));
      end();
    } else if (said(mention))
      line.push(
        draft.slice({
          ...mention.span,
          to: mention.form?.span.from ?? mention.span.to,
        }),
      );
  });
  end();
  return lines;
}

interface ChainPlan {
  readonly dropBoxes: ReadonlySet<string>;
  readonly dropArrows: ReadonlySet<number>;
  readonly rewrite: ReadonlyMap<number, ArrowWrite>;
  readonly creating: ReadonlySet<FlowMention>;
}

// A chain statement as the statements that keep its vertex and arrow order
// without the dropped boxes and arrows, or null when the plan leaves it
// alone. Unchanged runs of the chain keep their text; a link that keeps
// only some of its arrows makes every arrow its own statement.
function rewrittenChain(
  draft: Draft,
  chart: Flowchart,
  st: Chain,
  plan: ChainPlan,
): string[] | null {
  const groups = st.nodes.map((group) =>
    group.filter((mention) => !plan.dropBoxes.has(mention.id)),
  );
  const intact = (index: number) =>
    groups[index]?.length === st.nodes[index]?.length;
  const states = st.links.map((link, index) => {
    const kept = link.arrows.filter((arrow) => !plan.dropArrows.has(arrow));
    if (kept.length === 0) return "gone";
    return kept.length === link.arrows.length &&
      intact(index) &&
      intact(index + 1) &&
      !link.arrows.some((arrow) => plan.rewrite.has(arrow))
      ? "intact"
      : "partial";
  });
  if (
    states.every((state) => state === "intact") &&
    groups.every((_, i) => intact(i))
  )
    return null;
  // A bare mention outside groups that does not create its box says nothing.
  const mentions = (lists: readonly (readonly FlowMention[])[]) =>
    mentionLines(
      draft,
      lists,
      (mention) => !plan.dropBoxes.has(mention.id),
      (mention) =>
        st.parent !== null ||
        mention.shape !== null ||
        mention.className !== null ||
        plan.creating.has(mention),
    );
  if (states.includes("partial")) {
    const arrows = st.links.flatMap((link) =>
      link.arrows
        .filter((index) => !plan.dropArrows.has(index))
        .map((index) => {
          const arrow = chart.arrows[index] as FlowArrow;
          const write = plan.rewrite.get(index) ?? {
            id: arrow.id,
            link: link.written,
          };
          return write.reverse
            ? arrowStatement(arrow.to, write, arrow.from)
            : arrowStatement(arrow.from, write, arrow.to);
        }),
    );
    return [...mentions(st.nodes), ...arrows];
  }
  const texts: string[] = [];
  let first = 0;
  for (let index = 0; index <= st.links.length; index += 1) {
    if (states[index] === "intact") continue;
    const start = st.nodes[first]?.[0]?.span as TextSpan;
    const end = st.nodes[index]?.at(-1)?.span as TextSpan;
    if (index > first)
      texts.push(draft.text(start.line).slice(start.from, end.to));
    else texts.push(...mentions([st.nodes[first] ?? []]));
    first = index + 1;
  }
  return texts;
}

function arrowPlace(
  chart: Flowchart,
  index: number,
): { readonly st: Chain; readonly link: FlowLink } {
  for (const st of chains(chart))
    for (const link of st.links)
      if (link.arrows.includes(index)) return { st, link };
  throw new Error(`flowchart_edit_unknown_arrow: ${index}`);
}

// Drops boxes, arrows and what names them; later arrows move up.
function drop(
  draft: Draft,
  chart: Flowchart,
  boxes: ReadonlySet<string>,
  arrows: ReadonlySet<number>,
): void {
  const plan = {
    dropBoxes: boxes,
    dropArrows: arrows,
    rewrite: new Map(),
    creating: creatingMentions(chart),
  };
  for (const st of chains(chart)) {
    const texts = rewrittenChain(draft, chart, st, plan);
    if (texts) replaceStatement(draft, st, texts);
  }
  const names = new Set([
    ...boxes,
    ...[...arrows].map((index) => chart.arrows[index]?.id ?? ""),
  ]);
  for (const st of chart.statements) {
    if (st.kind === "style" && boxes.has(st.id)) removeStatement(draft, st);
    if (st.kind === "class") removeClassTargets(draft, st, names);
  }
  remapLinkStyles(draft, chart, (index) =>
    arrows.has(index)
      ? null
      : index - [...arrows].filter((dropped) => dropped < index).length,
  );
}

const touches = (arrow: FlowArrow, ids: ReadonlySet<string>) =>
  ids.has(arrow.from) || ids.has(arrow.to);

// --- Anchors -----------------------------------------------------------------

const startsLine = (draft: Draft, st: FlowStatement) =>
  draft.text(st.span.line).slice(0, st.span.from).trim() === "";

// The indentation of top-level statements.
function topIndent(draft: Draft, chart: Flowchart): string {
  const st = chart.statements.find(
    (candidate) =>
      candidate.parent === null &&
      candidate.kind !== "header" &&
      startsLine(draft, candidate),
  );
  return st ? draft.indent(st.span.line) : "  ";
}

// The line after which new boxes and arrows come last in Mermaid's order.
const contentLine = (chart: Flowchart) =>
  Math.max(
    ...chart.statements
      .filter(
        (st) =>
          st.parent === null &&
          (st.kind === "header" ||
            st.kind === "chain" ||
            st.kind === "subgraph"),
      )
      .map((st) => st.lastLine),
  );

const lastLine = (chart: Flowchart) =>
  Math.max(...chart.statements.map((st) => st.lastLine));

// Adds top-level statements after the boxes they name exist: Mermaid
// creates a box where it is first named, and a style statement after the
// arrows can create one.
function addContent(
  draft: Draft,
  chart: Flowchart,
  lines: readonly string[],
  names: readonly string[] = [],
): void {
  const indent = topIndent(draft, chart);
  const created = names.map((name) => {
    const index = chart.statements.findIndex(
      (st) => st.kind === "style" && st.id === name,
    );
    const top = index < 0 ? null : (outermost(chart, index) ?? index);
    return top === null ? 0 : (chart.statements[top]?.lastLine ?? 0);
  });
  draft.insertAfter(
    Math.max(contentLine(chart), ...created),
    lines.map((line) => indent + line),
  );
}

function groupStatements(chart: Flowchart, group: string): Subgraph[] {
  return chart.statements.filter(
    (st): st is Subgraph => st.kind === "subgraph" && st.group === group,
  );
}

// Adds a statement at the end of a group's body; returns where it reads.
function addToGroup(
  draft: Draft,
  chart: Flowchart,
  group: string,
  text: string,
): Place {
  const st = groupStatements(chart, group).at(-1) as Subgraph;
  const index = chart.statements.indexOf(st);
  const end = st.end;
  const place: Place = [end.line, end.from - 0.5];
  if (
    end.line === st.span.line ||
    draft.text(end.line).slice(0, end.from).trim() !== ""
  ) {
    draft.replace(
      { line: end.line, from: end.from, to: end.from },
      `${text}; `,
    );
    return place;
  }
  const member = chart.statements.find(
    (candidate) => candidate.parent === index && startsLine(draft, candidate),
  );
  const indent = member
    ? draft.indent(member.span.line)
    : `${draft.indent(st.span.line)}  `;
  draft.insertBefore(end.line, [indent + text]);
  return place;
}

// --- Palette -----------------------------------------------------------------

// The name of the palette class for a color, adding its classDef at the end
// of the text when the chart has none: the color's name when free.
function paletteName(
  draft: Draft,
  chart: Flowchart,
  palette: PaletteClass,
): string {
  const existing = Object.entries(chart.paletteClasses).find(
    ([, found]) => found.kind === palette.kind && found.color === palette.color,
  );
  if (existing) return existing[0];
  const suffix = palette.kind === "arrow" ? "_line" : "";
  const taken = takenNames(chart);
  let name = `${palette.color}${suffix}`;
  for (let number = 1; taken.has(name); number += 1)
    name = `deck_${palette.color}${suffix}${number === 1 ? "" : `_${number}`}`;
  draft.insertAfter(lastLine(chart), [
    topIndent(draft, chart) + paletteClassDef(name, palette),
  ]);
  return name;
}

const isPalette = (
  chart: Flowchart,
  name: string | null,
  kind: PaletteClass["kind"],
) => name !== null && chart.paletteClasses[name]?.kind === kind;

// --- Edits -------------------------------------------------------------------

function knownBox(chart: Flowchart, id: string) {
  const box = chart.boxes.find((candidate) => candidate.id === id);
  if (!box)
    throw new Error(`flowchart_edit_unknown_box: ${JSON.stringify(id)}`);
  return box;
}

function knownArrow(chart: Flowchart, index: number): FlowArrow {
  const arrow = chart.arrows[index];
  if (!arrow) throw new Error(`flowchart_edit_unknown_arrow: ${index}`);
  return arrow;
}

function knownGroup(chart: Flowchart, id: string): FlowGroup {
  const group = chart.groups.find((candidate) => candidate.id === id);
  if (!group)
    throw new Error(`flowchart_edit_unknown_group: ${JSON.stringify(id)}`);
  return group;
}

const mentionsOf = (chart: Flowchart, box: string) =>
  chains(chart).flatMap((st) =>
    st.nodes.flat().filter((mention) => mention.id === box),
  );

// The mention Mermaid takes a box's label and shape from: its last with
// brackets.
const labelMention = (chart: Flowchart, box: string) =>
  mentionsOf(chart, box)
    .filter((mention) => mention.shape !== null)
    .at(-1);

// Writes brackets after a box's first mention or, when only a style
// statement names the box, a mention after the statement that creates it,
// outside any group.
function bracketBox(
  draft: Draft,
  chart: Flowchart,
  box: string,
  brackets: string,
) {
  const first = mentionsOf(chart, box)[0];
  if (first) {
    const at = first.span.from + box.length;
    return draft.replace({ line: first.span.line, from: at, to: at }, brackets);
  }
  const index = chart.statements.findIndex(
    (st) => st.kind === "style" && st.id === box,
  );
  const top = outermost(chart, index);
  const st = chart.statements[top ?? index] as FlowStatement;
  draft.insertAfter(st.lastLine, [
    `${draft.indent(st.span.line)}${box}${brackets}`,
  ]);
}

function setBoxLabel(
  draft: Draft,
  chart: Flowchart,
  box: string,
  label: string,
) {
  knownBox(chart, box);
  const mention = labelMention(chart, box);
  if (mention?.label) draft.replace(mention.label, writtenLabel(label));
  else bracketBox(draft, chart, box, shaped("square", label));
}

function setBoxShape(
  draft: Draft,
  chart: Flowchart,
  box: string,
  shape: FlowShape,
) {
  const found = knownBox(chart, box);
  const mention = labelMention(chart, box);
  if (!mention?.opening || !mention.closing || !mention.label)
    return bracketBox(draft, chart, box, shaped(shape, found.label));
  // An unquoted label may read differently between other brackets.
  const label = mention.labelQuoted
    ? draft.slice(mention.label)
    : writtenLabel(found.label);
  const [open, close] = shapeBrackets[shape];
  draft.replace(
    {
      line: mention.opening.line,
      from: mention.opening.from,
      to: mention.closing.to,
    },
    `${open}${label}${close}`,
  );
}

function setBoxColor(
  draft: Draft,
  chart: Flowchart,
  box: string,
  color: BoxColor | null,
) {
  if (knownBox(chart, box).color === color) return;
  const name =
    color === null ? null : paletteName(draft, chart, { kind: "box", color });
  // The color goes on the first mention free of other classes; the box's
  // other palette classes go.
  const target = mentionsOf(chart, box).find(
    (mention) =>
      mention.className === null || isPalette(chart, mention.className, "box"),
  );
  for (const mention of mentionsOf(chart, box)) {
    const suffix = mention === target && name !== null ? `:::${name}` : "";
    if (mention.classSpan && isPalette(chart, mention.className, "box"))
      draft.replace(mention.classSpan, suffix);
    else if (suffix) {
      // A class goes before the mention's icon form.
      const at = mention.form?.span.from ?? mention.span.to;
      draft.replace({ line: mention.span.line, from: at, to: at }, suffix);
    }
  }
  for (const st of chart.statements)
    if (st.kind === "class" && isPalette(chart, st.className, "box"))
      removeClassTargets(draft, st, new Set([box]));
  if (name !== null && !target)
    draft.insertAfter(lastLine(chart), [
      `${topIndent(draft, chart)}class ${box} ${name}`,
    ]);
}

// --- Icons -------------------------------------------------------------------

type FormMention = FlowMention & { readonly form: FlowIconForm };

// The box's mentions that carry an icon form, in the text's order. Mermaid
// draws the icon of the last.
const formMentions = (chart: Flowchart, box: string) =>
  mentionsOf(chart, box).filter(
    (mention): mention is FormMention => mention.form !== null,
  );

const formText = (members: readonly (readonly [FlowFormKey, string])[]) =>
  `@{ ${members.map(([key, value]) => `${key}: ${value}`).join(", ")} }`;

// A label an icon form can hold so that Mermaid shows exactly that text.
// Mermaid reads a form's label as a markdown string.
const formLabelWritable = (label: string) =>
  label !== "" &&
  !label.includes("\n") &&
  shownLabel(label, "box", "markdown") === label;

// The chart of text the editor wrote from a chart it read.
function reread(text: string): Flowchart {
  const reading = readFlowchart(text);
  if (!reading.ok)
    throw new Error(
      `flowchart_edit_unread: ${reading.reason} at line ${reading.line}`,
    );
  return reading.chart;
}

function edited(chart: Flowchart, change: (draft: Draft) => void): string {
  const draft = new Draft(chart);
  change(draft);
  return draft.print();
}

// A label for a box that has an icon. It goes in brackets as any box's
// does, and the forms' own labels go. Mermaid shows no bracket label that
// is the box's ID once a form gives the box an icon: the last form then
// says that label too or, where no form can hold it, a mention on a line
// after the last form does.
function setIconBoxLabel(chart: Flowchart, box: string, label: string) {
  const bare = reread(
    edited(chart, (draft) => {
      for (const mention of formMentions(chart, box))
        if (mention.form.label !== null)
          draft.replace(
            mention.form.span,
            formText(mention.form.members.filter(([key]) => key !== "label")),
          );
    }),
  );
  const bracketed = edited(bare, (draft) =>
    setBoxLabel(draft, bare, box, label),
  );
  if (knownBox(reread(bracketed), box).label === label) return bracketed;
  // Brackets the box has keep its shape and take the label; a box without
  // brackets gets none.
  const base = labelMention(bare, box) ? reread(bracketed) : bare;
  const last = formMentions(base, box).at(-1) as FormMention;
  if (formLabelWritable(label))
    return edited(base, (draft) =>
      draft.replace(
        last.form.span,
        formText([...last.form.members, ["label", `"${label}"`]]),
      ),
    );
  const st = chains(base).find((chain) =>
    chain.nodes.flat().includes(last),
  ) as Chain;
  return edited(base, (draft) =>
    draft.insertAfter(st.lastLine, [
      `${draft.indent(st.span.line)}${box}${shaped(knownBox(base, box).shape, label)}`,
    ]),
  );
}

function setBoxIcon(
  chart: Flowchart,
  box: string,
  icon: DeckIconName | null,
): string {
  const found = knownBox(chart, box);
  const forms = formMentions(chart, box);
  if (icon === null) {
    const plain = edited(chart, (draft) => {
      for (const mention of forms) draft.replace(mention.form.span, "");
    });
    // A label a form gave moves into brackets.
    const shown = knownBox(reread(plain), box).label;
    return shown === found.label || found.label === ""
      ? plain
      : editFlowchart(reread(plain), {
          kind: "set_box_label",
          box,
          label: found.label,
        });
  }
  const written = `"${deckIconText(icon)}"`;
  const last = forms.at(-1);
  if (last)
    return edited(chart, (draft) =>
      draft.replace(
        last.form.span,
        formText(
          last.form.members.map(([key, value]) =>
            key === "icon" ? [key, written] : [key, value],
          ),
        ),
      ),
    );
  // The form goes after the mention Mermaid takes the box's label from, or
  // the box's first. Where Mermaid reads no form there (before a space and
  // a link's ID or a `;`), and for a box only a style statement names, a
  // mention on a line of its own holds it.
  const target = labelMention(chart, box) ?? mentionsOf(chart, box)[0];
  const formed = (members: readonly (readonly [FlowFormKey, string])[]) => {
    if (target) {
      const inline = edited(chart, (draft) =>
        draft.replace(
          { line: target.span.line, from: target.span.to, to: target.span.to },
          formText(members),
        ),
      );
      if (readFlowchart(inline).ok) return inline;
    }
    const index = target
      ? chains(chart).findIndex((st) => st.nodes.flat().includes(target))
      : -1;
    const styled = chart.statements.findIndex(
      (st) => st.kind === "style" && st.id === box,
    );
    const st = (
      target
        ? chains(chart)[index]
        : chart.statements[outermost(chart, styled) ?? styled]
    ) as FlowStatement;
    return edited(chart, (draft) =>
      draft.insertAfter(st.lastLine, [
        `${draft.indent(st.span.line)}${box}${formText(members)}`,
      ]),
    );
  };
  const text = formed([["icon", written]]);
  // Where the box showed its ID, the form says that label, or a mention
  // after it does.
  if (knownBox(reread(text), box).label === found.label) return text;
  return formLabelWritable(found.label)
    ? formed([
        ["icon", written],
        ["label", `"${found.label}"`],
      ])
    : editFlowchart(reread(text), {
        kind: "set_box_label",
        box,
        label: found.label,
      });
}

// Rewrites one arrow's link: in place when the link draws only that arrow,
// otherwise as a statement of its own.
function rewriteArrow(
  draft: Draft,
  chart: Flowchart,
  index: number,
  write: ArrowWrite,
) {
  const { st, link } = arrowPlace(chart, index);
  // An arrow sharing its link, or turned around, is written as its own
  // statement; otherwise only its link changes.
  if (link.arrows.length > 1 || write.reverse) {
    const texts = rewrittenChain(draft, chart, st, {
      dropBoxes: new Set(),
      dropArrows: new Set(),
      rewrite: new Map([[index, write]]),
      creating: creatingMentions(chart),
    });
    return replaceStatement(draft, st, texts ?? []);
  }
  const line = draft.text(link.span.line);
  const after = /\s/.test(line[link.span.to] ?? " ") ? "" : " ";
  const written = `${write.id === null ? "" : `${write.id}@`}${write.link}${after}`;
  // Mermaid takes no space between an icon form and a link's ID.
  const node = st.nodes[st.links.indexOf(link)]?.at(-1);
  if (node?.form && write.id !== null)
    return draft.replace(
      { line: link.span.line, from: node.span.to, to: link.span.to },
      written,
    );
  const before = /\s/.test(line[link.span.from - 1] ?? " ") ? "" : " ";
  draft.replace(link.span, `${before}${written}`);
}

// The arrow's label as written, for a link written anew.
function labelOf(draft: Draft, arrow: FlowArrow, link: FlowLink): string {
  if (!link.label) return "";
  const line = draft.text(link.label.line);
  const piped =
    line[link.label.from - 1] === "|" && line[link.label.to] === "|";
  return piped || link.labelQuoted
    ? `|${draft.slice(link.label)}|`
    : pipedLabel(arrow.label);
}

function setArrowColor(
  draft: Draft,
  chart: Flowchart,
  index: number,
  color: ArrowColor | null,
) {
  const arrow = knownArrow(chart, index);
  if (arrow.color === color) return;
  if (arrow.id !== null)
    for (const st of chart.statements)
      if (st.kind === "class" && isPalette(chart, st.className, "arrow"))
        removeClassTargets(draft, st, new Set([arrow.id]));
  if (color === null) return;
  let id = arrow.id;
  if (id === null) {
    id = newArrowId(chart);
    rewriteArrow(draft, chart, index, {
      id,
      link: arrowPlace(chart, index).link.written,
    });
  }
  const name = paletteName(draft, chart, { kind: "arrow", color });
  draft.insertAfter(lastLine(chart), [
    `${topIndent(draft, chart)}class ${id} ${name}`,
  ]);
}

function nameArrows(
  draft: Draft,
  chart: Flowchart,
  indexes: readonly number[],
): void {
  const taken = takenNames(chart);
  const writes = new Map<Chain, Map<number, ArrowWrite>>();
  for (const index of indexes) {
    const arrow = knownArrow(chart, index);
    const { st, link } = arrowPlace(chart, index);
    if (arrow.id !== null || writes.get(st)?.has(index)) continue;
    let number = 1;
    while (taken.has(`e${number}`)) number += 1;
    const id = `e${number}`;
    taken.add(id);
    const planned = writes.get(st) ?? new Map<number, ArrowWrite>();
    planned.set(index, { id, link: link.written });
    writes.set(st, planned);
  }
  for (const [st, rewrite] of writes) {
    // A statement with an arrow sharing its link is written anew once, with
    // every arrow of it named here; in any other only the links change.
    const shared = [...rewrite.keys()].some(
      (index) => arrowPlace(chart, index).link.arrows.length > 1,
    );
    if (shared) {
      const texts = rewrittenChain(draft, chart, st, {
        dropBoxes: new Set(),
        dropArrows: new Set(),
        rewrite,
        creating: creatingMentions(chart),
      });
      replaceStatement(draft, st, texts ?? []);
      continue;
    }
    for (const [index, write] of rewrite)
      rewriteArrow(draft, chart, index, write);
  }
}

// The outermost group holding a statement, as its statement index.
function outermost(chart: Flowchart, index: number): number | null {
  let at = chart.statements[index]?.parent ?? null;
  while (at !== null && chart.statements[at]?.parent !== null)
    at = chart.statements[at]?.parent ?? null;
  return at;
}

// Takes boxes out of every group: their mentions and arrows inside groups
// move to just after the outermost group's end, with the class and
// linkStyle statements that need to stay after them. Mermaid puts a node in
// the first group that mentions it, so no group may mention the boxes.
function moveOut(
  draft: Draft,
  chart: Flowchart,
  boxes: ReadonlySet<string>,
): void {
  const creating = creatingMentions(chart);
  const tops = chart.statements.map((_, index) => outermost(chart, index));
  const movedFrom = new Map<number, number>();
  chart.statements.forEach((st, index) => {
    const top = tops[index];
    if (st.kind !== "chain" || top === null || top === undefined) return;
    for (const link of st.links)
      for (const arrow of link.arrows)
        if (touches(chart.arrows[arrow] as FlowArrow, boxes))
          movedFrom.set(arrow, top);
  });
  // Arrows keep their order except the moved, which follow their group.
  const place = (arrow: number): [number, number] => {
    const top = movedFrom.get(arrow);
    if (top !== undefined)
      return [chart.statements[top]?.lastLine ?? 0, Number.POSITIVE_INFINITY];
    const { st } = arrowPlace(chart, arrow);
    return [st.span.line, st.span.from];
  };
  const order = chart.arrows
    .map((arrow) => arrow.index)
    .sort((a, b) => {
      const [lineA, columnA] = place(a);
      const [lineB, columnB] = place(b);
      return lineA - lineB || columnA - columnB || a - b;
    });
  const moved = new Map(order.map((old, index) => [old, index]));
  const blocks = new Map<number, string[]>();
  const handled = new Set<FlowStatement>();
  // What has moved so far from each group: a class or linkStyle statement
  // after it in the group follows it.
  const created = new Map<string, number>();
  const arrowIds = new Map<string, number>();
  chart.statements.forEach((st, index) => {
    const top = tops[index];
    if (top === null || top === undefined) return;
    const block = blocks.get(top) ?? [];
    blocks.set(top, block);
    if (st.kind === "chain") {
      const mentions = st.nodes
        .flat()
        .filter((mention) => boxes.has(mention.id));
      if (mentions.length === 0) return;
      const arrows = st.links.flatMap((link) =>
        link.arrows.filter((arrow) => movedFrom.has(arrow)),
      );
      const texts = rewrittenChain(draft, chart, st, {
        dropBoxes: boxes,
        dropArrows: new Set(arrows),
        rewrite: new Map(),
        creating,
      });
      replaceStatement(draft, st, texts ?? []);
      for (const mention of mentions)
        if (creating.has(mention)) created.set(mention.id, top);
      block.push(
        ...mentionLines(
          draft,
          st.nodes,
          (mention) => boxes.has(mention.id),
          (mention) =>
            mention.shape !== null ||
            mention.className !== null ||
            creating.has(mention),
        ),
      );
      for (const arrow of arrows) {
        const found = chart.arrows[arrow] as FlowArrow;
        if (found.id !== null) arrowIds.set(found.id, top);
        const { link } = arrowPlace(chart, arrow);
        block.push(
          arrowStatement(
            found.from,
            { id: found.id, link: link.written },
            found.to,
          ),
        );
      }
    } else if (st.kind === "class") {
      const along = new Set(
        st.ids
          .map(({ id }) => id)
          .filter((id) => created.get(id) === top || arrowIds.get(id) === top),
      );
      if (along.size === 0) return;
      removeClassTargets(draft, st, along);
      block.push(`class ${[...along].join(",")} ${st.className}`);
    } else if (st.kind === "linkStyle" && st.indexes && st.list) {
      const along = st.indexes.filter((arrow) => movedFrom.get(arrow) === top);
      if (along.length === 0) return;
      handled.add(st);
      const kept = st.indexes.filter((arrow) => movedFrom.get(arrow) !== top);
      if (kept.length === 0) removeStatement(draft, st);
      else
        draft.replace(st.list, kept.map((arrow) => moved.get(arrow)).join(","));
      const styles = draft.slice({
        ...st.list,
        from: st.list.to,
        to: st.span.to,
      });
      block.push(
        `linkStyle ${along.map((arrow) => moved.get(arrow)).join(",")}${styles}`,
      );
    }
  });
  remapLinkStyles(draft, chart, (arrow) => moved.get(arrow) ?? null, handled);
  for (const [top, lines] of blocks) {
    const st = chart.statements[top] as FlowStatement;
    const indent = draft.indent(st.span.line);
    draft.insertAfter(
      st.lastLine,
      lines.map((line) => indent + line),
    );
  }
}

function ungroup(draft: Draft, chart: Flowchart, group: string) {
  knownGroup(chart, group);
  for (const st of groupStatements(chart, group)) {
    removeStatement(draft, st);
    draft.replace(st.end, "");
    const index = chart.statements.indexOf(st);
    // A direction left in the body would set the parent group's.
    for (const member of chart.statements)
      if (member.parent === index && member.kind === "direction")
        removeStatement(draft, member);
  }
  // Without the group, arrows to it and its other mentions would draw a box.
  const ids = new Set([group]);
  drop(
    draft,
    chart,
    ids,
    new Set(
      chart.arrows
        .filter((arrow) => touches(arrow, ids))
        .map((arrow) => arrow.index),
    ),
  );
}

function setGroupTitle(
  draft: Draft,
  chart: Flowchart,
  group: string,
  title: string,
) {
  knownGroup(chart, group);
  for (const st of groupStatements(chart, group)) {
    const end = st.title ?? st.name;
    draft.replace(
      { line: st.name.line, from: st.name.from, to: end.to },
      `${group}[${writtenLabel(title)}]`,
    );
  }
}

export function editFlowchart(chart: Flowchart, edit: FlowchartEdit): string {
  const draft = new Draft(chart);
  switch (edit.kind) {
    case "add_box": {
      checkNewId(chart, edit.id, "box");
      if (edit.group) knownGroup(chart, edit.group);
      const name = edit.color
        ? `:::${paletteName(draft, chart, { kind: "box", color: edit.color })}`
        : "";
      const text = `${edit.id}${shaped(edit.shape, edit.label)}${name}`;
      if (edit.group) addToGroup(draft, chart, edit.group, text);
      else addContent(draft, chart, [text]);
      break;
    }
    case "set_box_label":
      if (knownBox(chart, edit.box).icon !== null)
        return setIconBoxLabel(chart, edit.box, edit.label);
      setBoxLabel(draft, chart, edit.box, edit.label);
      break;
    case "set_box_shape":
      if (knownBox(chart, edit.box).icon !== null)
        return editFlowchart(reread(setBoxIcon(chart, edit.box, null)), edit);
      setBoxShape(draft, chart, edit.box, edit.shape);
      break;
    case "set_box_icon":
      return setBoxIcon(chart, edit.box, edit.icon);
    case "set_box_color":
      setBoxColor(draft, chart, edit.box, edit.color);
      break;
    case "delete_box": {
      knownBox(chart, edit.box);
      const ids = new Set([edit.box]);
      const arrows = chart.arrows.filter((arrow) => touches(arrow, ids));
      drop(draft, chart, ids, new Set(arrows.map((arrow) => arrow.index)));
      break;
    }
    case "add_arrow": {
      checkNewId(chart, edit.id, "arrow");
      for (const end of [edit.from, edit.to])
        if (!chart.groups.some((group) => group.id === end))
          knownBox(chart, end);
      const link =
        linkText(edit.line, edit.head, edit.bothEnds ?? false, 1) +
        pipedLabel(edit.label);
      addContent(
        draft,
        chart,
        [arrowStatement(edit.from, { id: edit.id, link }, edit.to)],
        [edit.from, edit.to],
      );
      break;
    }
    case "set_arrow_label": {
      const arrow = knownArrow(chart, edit.arrow);
      const link =
        linkText(arrow.line, arrow.head, arrow.bothEnds, arrow.length) +
        pipedLabel(edit.label);
      rewriteArrow(draft, chart, edit.arrow, { id: arrow.id, link });
      break;
    }
    case "set_arrow_style": {
      const arrow = knownArrow(chart, edit.arrow);
      const { link } = arrowPlace(chart, edit.arrow);
      const text =
        linkText(edit.line, edit.head, edit.bothEnds, arrow.length) +
        labelOf(draft, arrow, link);
      rewriteArrow(draft, chart, edit.arrow, {
        id: arrow.id,
        link: text,
        reverse: edit.reverse ?? false,
      });
      break;
    }
    case "set_arrow_color":
      setArrowColor(draft, chart, edit.arrow, edit.color);
      break;
    case "name_arrows":
      nameArrows(draft, chart, edit.arrows);
      break;
    case "delete_arrow":
      knownArrow(chart, edit.arrow);
      drop(draft, chart, new Set(), new Set([edit.arrow]));
      break;
    case "add_group": {
      checkNewId(chart, edit.id, "group");
      for (const box of edit.boxes) knownBox(chart, box);
      moveOut(draft, chart, new Set(edit.boxes));
      keepDeadClasses(draft, chart, edit.boxes, [
        contentLine(chart),
        Number.POSITIVE_INFINITY,
      ]);
      const indent = topIndent(draft, chart);
      addContent(draft, chart, [
        `subgraph ${edit.id}[${writtenLabel(edit.title)}]`,
        ...edit.boxes.map((box) => `${indent || "  "}${box}`),
        "end",
      ]);
      break;
    }
    case "set_group_title":
      setGroupTitle(draft, chart, edit.group, edit.title);
      break;
    case "ungroup":
      ungroup(draft, chart, edit.group);
      break;
    case "move_box": {
      const box = knownBox(chart, edit.box);
      if (edit.group !== null) knownGroup(chart, edit.group);
      if (box.group === edit.group) break;
      moveOut(draft, chart, new Set([edit.box]));
      if (edit.group === null) break;
      keepDeadClasses(
        draft,
        chart,
        [edit.box],
        addToGroup(draft, chart, edit.group, edit.box),
      );
      break;
    }
  }
  return draft.print();
}
