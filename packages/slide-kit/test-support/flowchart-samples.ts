// Seeded flowchart texts and edits for the drawing editor's tests, kept
// outside src so the renderer's copy of the kit never holds them: every
// construct the reader reads, written with the trivia analysts put around
// them (indentation, comments, blank lines, `;`, CRLF, no final newline),
// and what each edit should change in the model. Pure, so the Node and
// Chromium tests draw the same charts from the same seeds.

import { deckIconNames } from "../src/deck-icons.ts";
import {
  type FlowchartEdit,
  newArrowId,
  newBoxId,
  newGroupId,
} from "../src/flowchart-edit.ts";
import { shownLabel } from "../src/flowchart-label.ts";
import { arrowColors, boxColors } from "../src/flowchart-palette.ts";
import {
  type Flowchart,
  type FlowchartModel,
  type FlowHead,
  type FlowLineStyle,
  type FlowModelArrow,
  type FlowModelBox,
  type FlowModelGroup,
  flowShapes,
} from "../src/flowchart-text.ts";

interface Random {
  below(count: number): number;
  chance(probability: number): boolean;
  pick<T>(list: readonly T[]): T;
}

// Mulberry32: small, fast and the same everywhere.
export function seeded(seed: number): Random {
  let state = seed >>> 0;
  const next = () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let t = state;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
  const below = (count: number) => Math.floor(next() * count);
  return {
    below,
    chance: (probability) => next() < probability,
    pick: (list) => list[below(list.length)] as (typeof list)[number],
  };
}

const boxIds = [
  "A",
  "B",
  "C",
  "D",
  "E",
  "F",
  "n1",
  "n_2",
  "x.y",
  "a-b",
  "Node3",
  "s1",
  "t-2",
  "_u",
  "42",
  "DC",
  "WS207",
  "v1",
];
const groupIds = ["g1", "grp_2", "zone-a", "out", "users"];
const headers = [
  "flowchart TB",
  "flowchart TD",
  "flowchart LR",
  "flowchart RL",
  "flowchart BT",
  "graph TB",
  "graph LR",
  "graph",
];
const shapes: readonly (readonly [string, string])[] = [
  ["[", "]"],
  ["(", ")"],
  ["([", "])"],
  ["[[", "]]"],
  ["[(", ")]"],
  ["((", "))"],
  ["(((", ")))"],
  ["{", "}"],
  ["{{", "}}"],
  ["[/", "/]"],
  ["[\\", "\\]"],
  ["[/", "\\]"],
  ["[\\", "/]"],
  [">", "]"],
];
const plainBoxLabels = [
  "Start",
  "Web server",
  "a.lee",
  "DC-01",
  "step 2",
  "C:/temp",
  "x, y",
  "WS-207<br>a.lee",
  "one<br/>two",
  "a#quot;b",
  "a#34;b",
  "#35;1 host",
  "love #9829; it",
  "R&D",
  "a &lt; b",
  "50 percent",
  "Mail: gw",
];
const quotedLabels = [
  "Web server",
  "Quoted [x] {y} (z)",
  "pipes | and -- dashes",
  "a:::b",
  "end",
  "%% not a comment",
  "Café 日本 🔥",
  "line one<br>line two",
  "#quot;x#quot;",
  "tab\there",
  "  padded  ",
  "C:#92;new",
  "a > b",
  "x &amp; y",
];
const markdownLabels = [
  "**bold** text",
  "plain words",
  "*it* and **strong**",
  "a<br>b",
];
const edgeLabels = [
  "1",
  "yes",
  "no",
  "step 3",
  "C2 beacon",
  "a.lee",
  "#35;7",
  "a<br>b",
];
const links = [
  "-->",
  "---",
  "-.->",
  "-.-",
  "==>",
  "===",
  "~~~",
  "--o",
  "--x",
  "<-->",
  "o--o",
  "x--x",
  "--->",
  "-...->",
  "====>",
  "<==>",
  "<-.->",
  "==o",
  "-.-x",
  "----",
];
// Links with a label written between their two parts.
const splitLinks: readonly (readonly [string, string])[] = [
  ["--", "-->"],
  ["--", "---"],
  ["==", "==>"],
  ["==", "==="],
  ["-.", ".->"],
  ["-.", ".-"],
];
const comments = [
  "%% incident map",
  "%% boxes and arrows",
  "%%   indented note: x --> y",
  "%% subgraph end class",
];
const indents = ["", "  ", "    ", "\t", " \t", "  "];
const analystClasses = [
  "classDef hit fill:#fde2e1,stroke:#b42318,stroke-width:2px,color:#1f2933",
  "classDef failed fill:#ffffff,stroke:#6b7280,stroke-width:2px,stroke-dasharray:4 3,color:#1f2933",
  "classDef attacker fill:#111,color:#fff",
];
const paletteClasses = [
  "classDef red fill:#ffd9d4,stroke:#b3261e,stroke-width:2px,color:#18181b",
  "classDef blue fill:#d7e8ff,stroke:#1d4f91,stroke-width:2px,color:#18181b",
  "classDef red_line stroke:#b3261e,fill:none",
];
const classNames = ["hit", "failed", "attacker", "red", "blue"];
// Icon forms as analysts write them: the icon alone, with Mermaid's other
// members in any order, with and without spaces, and with a label.
const iconForms = [
  '@{ icon: "deck:server" }',
  '@{ icon: "deck:user", form: "circle" }',
  '@{ icon: "deck:firewall", form: "square", pos: "t" }',
  '@{ icon: "deck:database", label: "Customer DB" }',
  '@{ icon: "deck:mail", label: "Mail relay", h: 64 }',
  '@{icon: "deck:attacker"}',
  '@{  icon: "deck:command-and-control" ,  w: 40,h: 40  }',
  '@{ icon: "deck:cloud", label: "**Bold** cloud<br/>two lines" }',
  '@{ pos: "b", icon: "deck:key" }',
];

// A box ID an icon form can hold as the box's label.
const formLabel = (id: string) => shownLabel(id, "box", "markdown") === id;

interface Lines {
  readonly lines: { readonly depth: number; readonly text: string }[];
}

// One flowchart text. Every chart reads, and Mermaid draws it.
export function sampleFlowchart(seed: number): string {
  const random = seeded(seed);
  const ids = boxIds.filter(() => random.chance(0.45));
  while (ids.length < 3) ids.push(boxIds[ids.length] as string);
  const out: Lines = { lines: [] };
  let arrows = 0;
  let arrowIds = 0;
  const userArrows: string[] = [];
  const groups: string[] = [];
  const box = () => random.pick(ids);
  const labelled = new Set<string>();
  const mention = () => {
    const id = box();
    let text = id;
    if (random.chance(0.4)) {
      const [open, close] = random.pick(shapes);
      const form = random.below(10);
      const label =
        form < 5
          ? random.pick(plainBoxLabels)
          : form < 8
            ? `"${random.pick(quotedLabels)}"`
            : `"\`${random.pick(markdownLabels)}\`"`;
      // An odd shape's `>` reads as a link end after some labels.
      text +=
        open === ">" && form < 5
          ? `${open}Note${close}`
          : `${open}${label}${close}`;
    }
    if (random.chance(0.12)) text += `:::${random.pick(classNames)}`;
    if (random.chance(0.12)) {
      const form =
        formLabel(id) && random.chance(0.2)
          ? `@{ icon: "deck:workstation", label: "${id}" }`
          : random.pick(iconForms);
      // After a form whose label is the box's ID, a form without a label
      // would leave an empty markdown label, which the reader does not
      // follow.
      if (form.includes("label:")) labelled.add(id);
      if (form.includes("label:") || !labelled.has(id)) text += form;
    }
    return text;
  };
  const nodes = () => {
    const list = [mention()];
    while (random.chance(0.2)) list.push(mention());
    return list.join(" & ");
  };
  const link = (count: number) => {
    let id: string | null = null;
    // Mermaid gives the ID to one arrow of the link.
    if (random.chance(0.35)) {
      arrowIds += 1;
      id = `e${arrowIds}`;
      userArrows.push(id);
    }
    arrows += count;
    const form = random.below(10);
    const prefix = id ? `${id}@` : "";
    if (form < 2) {
      const [start, end] = random.pick(splitLinks);
      return ` ${prefix}${start} ${random.pick(["calls", "step 3", "sends data", '"quoted"'])} ${end} `;
    }
    const written = random.pick(links);
    if (form < 5) return ` ${prefix}${written} `;
    const label =
      form < 8 ? random.pick(edgeLabels) : `"${random.pick(quotedLabels)}"`;
    return ` ${prefix}${written}|${label}| `;
  };
  const chain = () => {
    let text = nodes();
    let left = text.split(" & ").length;
    const length = random.below(3);
    for (let index = 0; index < length; index += 1) {
      const right = nodes();
      const count = right.split(" & ").length;
      const linked = link(left * count);
      // Mermaid takes no space between an icon form and a link's ID.
      if (/^ e\d+@/.test(linked)) text = text.replace(/@\{[^}]*\}$/, "");
      text += linked + right;
      left = count;
    }
    return text;
  };
  const push = (depth: number, text: string) => out.lines.push({ depth, text });
  const body = (depth: number) => {
    const count = 1 + random.below(3);
    for (let index = 0; index < count; index += 1) {
      const kind = random.below(10);
      if (kind < 2 && depth < 3) group(depth);
      else if (kind < 3 && depth > 0)
        push(depth, `direction ${random.pick(["TB", "LR", "RL", "BT"])}`);
      else push(depth, chain());
    }
  };
  const open: string[] = [];
  const group = (depth: number) => {
    const free = groupIds.filter((id) => !groups.includes(id));
    // A group may be reopened once it has ended, adding to its boxes.
    const ended = groups.filter((id) => !open.includes(id));
    const reopen =
      ended.length > 0 && (free.length === 0 || random.chance(0.05));
    const id = reopen
      ? random.pick(ended)
      : random.pick(free.length ? free : groupIds);
    if (!groups.includes(id)) groups.push(id);
    open.push(id);
    const form = random.below(7);
    const header = [
      `subgraph ${id}`,
      `subgraph ${id} [Title of ${id}]`,
      `subgraph ${id}[Zone ${id}]`,
      `subgraph ${id}["Quoted ${id} | title"]`,
      `subgraph "Auto title ${depth}"`,
      `subgraph Two words ${depth}`,
      `subgraph ${id}["\`**Bold** zone\`"]`,
    ][form] as string;
    push(depth, header);
    body(depth + 1);
    push(depth, "end");
    open.pop();
  };
  push(0, random.pick(headers));
  if (random.chance(0.15)) push(0, `accTitle: Incident map ${seed}`);
  if (random.chance(0.1)) push(0, "accDescr: How the attack spread");
  if (random.chance(0.08)) push(0, "accDescr {\n  Line one\n  line two\n}");
  body(0);
  if (random.chance(0.5)) body(0);
  if (groups.length > 0 && random.chance(0.2)) {
    push(0, `${box()} --> ${random.pick(groups)}`);
    arrows += 1;
  }
  const styles: string[] = [];
  if (random.chance(0.6))
    styles.push(...analystClasses.filter(() => random.chance(0.5)));
  if (random.chance(0.6))
    styles.push(...paletteClasses.filter(() => random.chance(0.6)));
  if (random.chance(0.4))
    styles.push(
      `class ${[box(), box()].filter((id, i, all) => all.indexOf(id) === i).join(",")} ${random.pick(classNames)}`,
    );
  if (userArrows.length > 0 && random.chance(0.4))
    styles.push(`class ${random.pick(userArrows)} red_line`);
  if (random.chance(0.4))
    styles.push(
      `style ${box()} fill:#f9f,stroke:#333,stroke-width:2px${random.chance(0.3) ? ";" : ""}`,
    );
  if (groups.length > 0 && random.chance(0.2))
    styles.push(`style ${random.pick(groups)} fill:#f5f5f5,stroke:#d4d4d4`);
  if (arrows > 0 && random.chance(0.5))
    styles.push(
      `linkStyle ${[random.below(arrows), random.below(arrows)].join(",")} stroke:#b42318,stroke-width:3px`,
    );
  if (arrows > 0 && random.chance(0.15))
    styles.push("linkStyle default stroke:#999");
  if (arrows > 0 && random.chance(0.1))
    styles.push(
      `linkStyle ${random.below(arrows)} interpolate basis stroke:#555`,
    );
  for (const style of styles) push(0, style);
  return written(out, random);
}

// The statements with trivia: indentation, comments, blank lines, `;`
// separators, trailing spaces, line ends and the final newline.
function written(out: Lines, random: Random): string {
  const crlf = random.chance(0.3);
  const lines: string[] = [];
  if (random.chance(0.1)) lines.push(random.pick(comments));
  const unit = random.pick(["  ", "    ", "\t"]);
  let shareable = false;
  out.lines.forEach(({ depth, text }, index) => {
    const chain =
      !/^(classDef|class|style|linkStyle|subgraph|accTitle|accDescr|direction|end|flowchart|graph)\b/.test(
        text,
      );
    // Two arrow statements may share a line.
    if (chain && shareable && random.chance(0.1)) {
      lines[lines.length - 1] += `; ${text}`;
      return;
    }
    if (index > 0 && random.chance(0.15))
      lines.push(random.pick(["", "  ", "\t"]));
    if (index > 0 && random.chance(0.15))
      lines.push(random.pick(indents) + random.pick(comments));
    const indent = random.chance(0.7)
      ? unit.repeat(depth)
      : random.pick(indents);
    let line = indent + text.replace(/\n/g, `\n${indent}`);
    shareable = chain;
    if (chain && random.chance(0.15)) {
      line += ";";
      shareable = false;
    }
    if (chain && random.chance(0.15)) {
      line += random.pick([" ", "  ", "\t"]);
      shareable = false;
    }
    lines.push(line);
  });
  const end = crlf ? "\r\n" : "\n";
  const text = lines.join(end).replace(/\r?\n/g, end);
  return random.chance(0.2) ? text : text + end;
}

// Many charts from one seed.
export function sampleFlowcharts(count: number, seed: number): string[] {
  return Array.from({ length: count }, (_, index) =>
    sampleFlowchart(seed * 100_003 + index),
  );
}

// --- Edits -------------------------------------------------------------------

// Labels that would break Mermaid's reading if written as they are.
export const hostileLabels = [
  'He said "hi"',
  "#quot;literal#quot;",
  "<b>not bold</b>",
  "a --> b",
  "x | y",
  "[x] and ]",
  "{y} and }",
  "a:::b",
  "%% not a comment",
  "end",
  "subgraph",
  "Café 日本",
  "🔥 fire 🧯",
  "line one\nline two",
  "C:\\temp\\new",
  "100% & more",
  "`tick`",
  "#35;",
  "&amp; &lt;",
  "direction LR",
  "style A fill:#f00;",
  "classDef x fill:#000;",
  "a;b",
  "",
  `long ${"word ".repeat(60).trim()}`,
];

const lineHeads: readonly (readonly [FlowLineStyle, FlowHead, boolean])[] = [
  ["solid", "arrow", false],
  ["solid", "none", false],
  ["solid", "circle", false],
  ["solid", "cross", false],
  ["solid", "arrow", true],
  ["solid", "circle", true],
  ["solid", "cross", true],
  ["dotted", "arrow", false],
  ["dotted", "none", false],
  ["dotted", "cross", false],
  ["dotted", "arrow", true],
  ["thick", "arrow", false],
  ["thick", "none", false],
  ["thick", "circle", false],
  ["thick", "arrow", true],
  ["invisible", "none", false],
];

export const editKinds = [
  "add_box",
  "set_box_label",
  "set_box_shape",
  "set_box_icon",
  "set_box_color",
  "delete_box",
  "add_arrow",
  "set_arrow_label",
  "set_arrow_style",
  "set_arrow_color",
  "delete_arrow",
  "name_arrows",
  "add_group",
  "set_group_title",
  "ungroup",
  "move_box",
] as const satisfies readonly FlowchartEdit["kind"][];

// One edit of the kind on the chart, or null when the chart has nothing
// the kind edits.
export function sampleEdit(
  chart: Flowchart,
  kind: FlowchartEdit["kind"],
  seed: number,
): FlowchartEdit | null {
  const random = seeded(seed);
  const box = () => random.pick(chart.boxes).id;
  const arrow = () => random.below(chart.arrows.length);
  const group = () => random.pick(chart.groups).id;
  const label = () => random.pick(hostileLabels);
  const hasBoxes = chart.boxes.length > 0;
  const hasArrows = chart.arrows.length > 0;
  const hasGroups = chart.groups.length > 0;
  switch (kind) {
    case "add_box":
      return {
        kind,
        id: newBoxId(chart),
        label: label(),
        shape: random.pick(flowShapes),
        group: hasGroups && random.chance(0.5) ? group() : null,
        color: random.chance(0.5) ? random.pick(boxColors) : null,
      };
    case "set_box_label": {
      if (!hasBoxes) return null;
      const id = box();
      // A box's own ID is a label too, which an icon box needs said.
      return { kind, box: id, label: random.chance(0.15) ? id : label() };
    }
    case "set_box_shape":
      return hasBoxes
        ? { kind, box: box(), shape: random.pick(flowShapes) }
        : null;
    case "set_box_icon":
      return hasBoxes
        ? {
            kind,
            box: box(),
            icon: random.chance(0.75) ? random.pick(deckIconNames) : null,
          }
        : null;
    case "set_box_color":
      return hasBoxes
        ? {
            kind,
            box: box(),
            color: random.chance(0.8) ? random.pick(boxColors) : null,
          }
        : null;
    case "delete_box":
      return hasBoxes ? { kind, box: box() } : null;
    case "add_arrow": {
      if (!hasBoxes) return null;
      const [line, head, bothEnds] = random.pick(lineHeads);
      return {
        kind,
        id: newArrowId(chart),
        from: box(),
        to: box(),
        label: random.chance(0.5) ? label() : "",
        line,
        head,
        bothEnds,
      };
    }
    case "set_arrow_label":
      return hasArrows ? { kind, arrow: arrow(), label: label() } : null;
    case "set_arrow_style": {
      if (!hasArrows) return null;
      const [line, head, bothEnds] = random.pick(lineHeads);
      return {
        kind,
        arrow: arrow(),
        line,
        head,
        bothEnds,
        reverse: random.chance(0.3),
      };
    }
    case "set_arrow_color":
      return hasArrows
        ? {
            kind,
            arrow: arrow(),
            color: random.chance(0.8) ? random.pick(arrowColors) : null,
          }
        : null;
    case "delete_arrow":
      return hasArrows ? { kind, arrow: arrow() } : null;
    case "name_arrows":
      return hasArrows
        ? {
            kind,
            arrows: chart.arrows
              .filter(() => random.chance(0.5))
              .map((each) => each.index)
              .reverse(),
          }
        : null;
    case "add_group":
      return {
        kind,
        id: newGroupId(chart),
        title: label(),
        boxes: [
          ...new Set(
            chart.boxes.filter(() => random.chance(0.3)).map((b) => b.id),
          ),
        ],
      };
    case "set_group_title":
      return hasGroups ? { kind, group: group(), title: label() } : null;
    case "ungroup":
      return hasGroups ? { kind, group: group() } : null;
    case "move_box":
      return hasBoxes
        ? {
            kind,
            box: box(),
            group: hasGroups && random.chance(0.6) ? group() : null,
          }
        : null;
  }
}

// --- What an edit should change ----------------------------------------------

const boxView = (box: FlowModelBox, palette: ReadonlySet<string>) => ({
  id: box.id,
  label: box.label,
  labelWritten: box.labelWritten,
  shape: box.shape,
  group: box.group,
  color: box.color,
  classes: box.classes.filter((name) => !palette.has(name)),
  icon: box.icon,
});
const arrowView = (
  arrow: FlowModelArrow,
  palette: ReadonlySet<string>,
  style: string | undefined,
) => ({
  id: arrow.id,
  from: arrow.from,
  to: arrow.to,
  label: arrow.label,
  line: arrow.line,
  head: arrow.head,
  bothEnds: arrow.bothEnds,
  length: arrow.length,
  color: arrow.color,
  classes: arrow.classes.filter((name) => !palette.has(name)),
  style: style ?? "",
});
const groupView = (group: FlowModelGroup) => ({
  id: group.id,
  title: group.title,
  parent: group.parent,
  direction: group.direction,
  boxes: [...group.boxes].sort(),
});

type BoxView = ReturnType<typeof boxView>;
type ArrowView = ReturnType<typeof arrowView>;
type GroupView = ReturnType<typeof groupView>;

const text = (value: unknown) => JSON.stringify(value);
const sorted = <T>(list: readonly T[]) => list.map(text).sort();

// The differences between the model after an edit and the model the edit
// should make from the chart before it: an empty list when the edit made
// exactly its change. Palette class names are left out of the classes,
// since the editor names them; their effect is the color. Each arrow's
// linkStyle styles, when given, must follow it.
export function editProblems(
  before: Flowchart,
  edit: FlowchartEdit,
  after: FlowchartModel,
  afterPalette: ReadonlySet<string>,
  styles: {
    readonly before: readonly string[];
    readonly after: readonly string[];
  } = {
    before: [],
    after: [],
  },
): string[] {
  const palette = new Set(Object.keys(before.paletteClasses));
  let boxes: BoxView[] = before.boxes.map((box) => boxView(box, palette));
  let arrows: ArrowView[] = before.arrows.map((arrow, index) =>
    arrowView(arrow, palette, styles.before[index]),
  );
  let groups: GroupView[] = before.groups.map(groupView);
  // Edits that move statements keep the relative order of everything else.
  let ordered = true;
  const setBox = (id: string, change: Partial<BoxView>) => {
    boxes = boxes.map((box) => (box.id === id ? { ...box, ...change } : box));
  };
  const setArrow = (index: number, change: Partial<ArrowView>) => {
    arrows = arrows.map((arrow, at) =>
      at === index ? { ...arrow, ...change } : arrow,
    );
  };
  const inGroup = (id: string, group: string | null) => {
    groups = groups.map((found) => ({
      ...found,
      boxes: [
        ...found.boxes.filter((box) => box !== id),
        ...(found.id === group ? [id] : []),
      ].sort(),
    }));
    setBox(id, { group });
  };
  const loose: string[] = [];
  const misnamed: string[] = [];
  const was = (id: string) => before.boxes.find((box) => box.id === id);
  const now = (id: string) => after.boxes.find((box) => box.id === id);
  // The label a box shows once its icon is gone: the one it showed, or for
  // an icon box that showed none, its ID where its text gives no other.
  const labelOf = (id: string) => was(id)?.label ?? null;
  const withoutIcon = (id: string) => {
    const box = was(id);
    return box?.icon && box.label === "" && now(id)?.label === id
      ? id
      : labelOf(id);
  };
  switch (edit.kind) {
    case "add_box":
      boxes.push({
        id: edit.id,
        label: edit.label,
        labelWritten: true,
        shape: edit.shape,
        group: edit.group ?? null,
        color: edit.color ?? null,
        classes: [],
        icon: null,
      });
      if (edit.group) inGroup(edit.id, edit.group);
      loose.push(edit.id);
      break;
    case "set_box_label":
      // An icon box draws no shape, and a label that is its ID is its
      // form's, written without brackets.
      setBox(edit.box, {
        label: edit.label,
        labelWritten:
          (was(edit.box)?.icon ? now(edit.box)?.labelWritten : null) ?? true,
      });
      break;
    case "set_box_shape":
      setBox(edit.box, {
        shape: edit.shape,
        labelWritten: true,
        icon: null,
        label: withoutIcon(edit.box),
      });
      break;
    case "set_box_icon":
      // The box keeps the label it shows. Brackets say nothing of a box
      // that has or had an icon.
      setBox(edit.box, {
        icon: edit.icon,
        label: edit.icon === null ? withoutIcon(edit.box) : labelOf(edit.box),
        labelWritten:
          (was(edit.box)?.icon || edit.icon
            ? now(edit.box)?.labelWritten
            : null) ??
          was(edit.box)?.labelWritten ??
          false,
      });
      break;
    case "set_box_color":
      setBox(edit.box, { color: edit.color });
      break;
    case "delete_box":
      boxes = boxes.filter((box) => box.id !== edit.box);
      arrows = arrows.filter(
        (arrow) => arrow.from !== edit.box && arrow.to !== edit.box,
      );
      groups = groups.map((group) => ({
        ...group,
        boxes: group.boxes.filter((box) => box !== edit.box),
      }));
      break;
    case "add_arrow":
      arrows.push({
        id: edit.id,
        from: edit.from,
        to: edit.to,
        label: edit.label,
        line: edit.line,
        head: edit.head,
        bothEnds: edit.bothEnds ?? false,
        length: 1,
        color: null,
        classes: [],
        style: "",
      });
      break;
    case "set_arrow_label":
      setArrow(edit.arrow, { label: edit.label });
      break;
    case "set_arrow_style": {
      const arrow = arrows[edit.arrow];
      setArrow(edit.arrow, {
        line: edit.line,
        head: edit.head,
        bothEnds: edit.bothEnds,
        ...(edit.reverse && arrow ? { from: arrow.to, to: arrow.from } : {}),
      });
      break;
    }
    case "set_arrow_color": {
      const id = after.arrows[edit.arrow]?.id ?? null;
      if (arrows[edit.arrow]?.id === null && edit.color !== null)
        setArrow(edit.arrow, { id });
      setArrow(edit.arrow, { color: edit.color });
      break;
    }
    case "delete_arrow":
      arrows = arrows.filter((_, index) => index !== edit.arrow);
      break;
    case "name_arrows": {
      // Each arrow named keeps everything else; each new ID is free and
      // read back as written.
      const taken = new Set(arrows.flatMap((arrow) => arrow.id ?? []));
      for (const index of edit.arrows) {
        if (arrows[index]?.id !== null) continue;
        const id = after.arrows[index]?.id ?? null;
        if (id === null || taken.has(id) || !/^e\d+$/.test(id))
          misnamed.push(`arrow ${index} named ${String(id)}`);
        else taken.add(id);
        setArrow(index, { id });
      }
      break;
    }
    case "add_group":
      ordered = false;
      groups.push({
        id: edit.id,
        title: edit.title,
        parent: null,
        direction: null,
        boxes: [],
      });
      for (const box of edit.boxes) inGroup(box, edit.id);
      break;
    case "set_group_title":
      groups = groups.map((group) =>
        group.id === edit.group ? { ...group, title: edit.title } : group,
      );
      break;
    case "ungroup": {
      const gone = groups.find((group) => group.id === edit.group) as GroupView;
      arrows = arrows.filter(
        (arrow) => arrow.from !== edit.group && arrow.to !== edit.group,
      );
      groups = groups
        .filter((group) => group.id !== edit.group)
        .map((group) => ({
          ...group,
          parent: group.parent === edit.group ? gone.parent : group.parent,
        }));
      // Its boxes go to the first group still mentioning them, which the
      // text decides: only their leaving it is checked.
      for (const id of gone.boxes) loose.push(id);
      break;
    }
    case "move_box":
      ordered = false;
      inGroup(edit.box, edit.group);
      break;
  }
  // Removing a group renumbers the groups Mermaid names after it. A group
  // written twice belongs to the group listing it last, which removing
  // another group can change: parents are then left unchecked.
  if (edit.kind === "ungroup") {
    const written = before.statements.flatMap((st) =>
      st.kind === "subgraph" ? [st.group] : [],
    );
    const reopened = new Set(written).size !== written.length;
    const generated = (id: string | null) =>
      id && /^subGraph\d+$/.test(id) ? "subGraph" : id;
    const renamed = (group: GroupView | FlowModelGroup): GroupView => ({
      ...groupView(group as FlowModelGroup),
      id: generated(group.id) as string,
      parent: reopened ? null : generated(group.parent),
    });
    groups = groups.map(renamed);
    after = {
      ...after,
      boxes: after.boxes.map((box) => ({
        ...box,
        group: generated(box.group),
      })),
      groups: after.groups.map(renamed),
    };
    boxes = boxes.map((box) => ({ ...box, group: generated(box.group) }));
  }
  const afterPaletteFree = {
    boxes: after.boxes.map((box) => boxView(box, afterPalette)),
    arrows: after.arrows.map((arrow, index) =>
      arrowView(arrow, afterPalette, styles.after[index]),
    ),
    groups: after.groups.map(groupView),
  };
  const problems: string[] = [...misnamed];
  if (after.direction !== before.direction) problems.push("direction changed");
  // Loose boxes: the box exists, and a box out of an ungrouped group is in
  // no group or another one.
  const firm = (list: BoxView[]) =>
    list.map((box) =>
      loose.includes(box.id) && edit.kind === "ungroup"
        ? { ...box, group: null }
        : box,
    );
  const expectedBoxes = firm(boxes);
  const actualBoxes = firm(afterPaletteFree.boxes);
  if (edit.kind === "ungroup")
    for (const box of afterPaletteFree.boxes)
      if (box.group === edit.group)
        problems.push(`box ${box.id} still in ${edit.group}`);
  const looseInOrder = (list: BoxView[]) =>
    list.filter((box) => !loose.includes(box.id) || edit.kind === "ungroup");
  if (ordered) {
    if (text(looseInOrder(actualBoxes)) !== text(looseInOrder(expectedBoxes)))
      problems.push(
        `boxes: ${text(looseInOrder(actualBoxes))} != ${text(looseInOrder(expectedBoxes))}`,
      );
    if (text(afterPaletteFree.arrows) !== text(arrows))
      problems.push(
        `arrows: ${text(afterPaletteFree.arrows)} != ${text(arrows)}`,
      );
  }
  if (text(sorted(actualBoxes)) !== text(sorted(expectedBoxes)))
    problems.push(`box set: ${text(actualBoxes)} != ${text(expectedBoxes)}`);
  if (text(sorted(afterPaletteFree.arrows)) !== text(sorted(arrows)))
    problems.push(
      `arrow set: ${text(afterPaletteFree.arrows)} != ${text(arrows)}`,
    );
  const groupFacts = (list: GroupView[]) =>
    sorted(
      list.map((group) =>
        edit.kind === "ungroup"
          ? {
              ...group,
              boxes: group.boxes.filter((box) => !loose.includes(box)),
            }
          : group,
      ),
    );
  if (text(groupFacts(afterPaletteFree.groups)) !== text(groupFacts(groups)))
    problems.push(
      `groups: ${text(afterPaletteFree.groups)} != ${text(groups)}`,
    );
  return problems;
}
