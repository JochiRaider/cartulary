// Mermaid's flowchart database reduced to the model the reader builds, and
// their comparison. The diagram frame runs both after Mermaid parsed the
// text (`misreadLine`): where they disagree, the drawing editor's reading is
// not what Mermaid draws, and the editor refuses the text from that line.

import { deckIconOf } from "./deck-icons.ts";
import { drawnText } from "./drawn-text.ts";
import { type LabelType, shownLabel } from "./flowchart-label.ts";
import { type PaletteClass, paletteClass } from "./flowchart-palette.ts";
import {
  arrowEnds,
  arrowLine,
  classColors,
  type Flowchart,
  type FlowchartModel,
  type FlowDirection,
  type FlowHead,
  type FlowLineStyle,
  type FlowModelArrow,
  type FlowModelBox,
  type FlowModelGroup,
  type FlowShape,
  groupDirection,
  readFlowchart,
} from "./flowchart-text.ts";

// The parts of Mermaid's flowchart database the model reads.
interface FlowDB {
  getDirection(): string | undefined;
  getVertices(): Map<
    string,
    {
      text?: string;
      type?: string;
      labelType?: string;
      classes: string[];
      icon?: unknown;
    }
  >;
  getEdges(): readonly {
    id?: string;
    isUserDefinedId?: boolean;
    start: string;
    end: string;
    type?: string;
    stroke?: string;
    length?: number;
    text?: string;
    labelType?: string;
    classes?: string[];
  }[];
  getSubGraphs(): readonly {
    id: string;
    nodes: string[];
    title: string;
    dir?: string;
    labelType?: string;
  }[];
  getClasses(): Map<string, { styles: string[] }>;
}

const labelType = (type: string | undefined): LabelType =>
  type === "string" || type === "markdown" ? type : "text";

export function flowchartModelFromDB(db: unknown): FlowchartModel {
  const flow = db as FlowDB;
  const subGraphs = flow.getSubGraphs();
  const groupIDs = new Set(subGraphs.map((group) => group.id));
  const vertices = flow.getVertices();
  const isBox = (id: string) => vertices.has(id) && !groupIDs.has(id);
  // getData's membership: the first subgraph listing a node holds it.
  const parentOf = new Map<string, string>();
  for (const group of [...subGraphs].reverse())
    for (const node of group.nodes) parentOf.set(node, group.id);
  const groupParent = new Map<string, string>();
  for (const group of subGraphs)
    for (const node of group.nodes)
      if (groupIDs.has(node)) groupParent.set(node, group.id);
  const palette: Record<string, PaletteClass> = {};
  for (const [name, found] of flow.getClasses()) {
    const color = paletteClass(found.styles);
    if (color) palette[name] = color;
  }
  const { boxColor, arrowColor } = classColors(palette);
  const raw = flow.getDirection() ?? "TB";
  const boxes = [...vertices]
    .filter(([id]) => !groupIDs.has(id))
    .map(
      ([id, vertex]): FlowModelBox => ({
        id,
        label: shownLabel(
          vertex.text ?? id,
          "box",
          labelType(vertex.labelType),
        ),
        labelWritten: vertex.type !== undefined,
        shape: (vertex.type ?? "square") as FlowShape,
        group: parentOf.get(id) ?? null,
        color: boxColor(vertex.classes),
        classes: [...vertex.classes],
        icon: deckIconOf(vertex.icon),
      }),
    );
  const arrows = flow.getEdges().map((edge, index): FlowModelArrow => {
    const ends = arrowEnds(edge.type ?? "");
    const classes = [...(edge.classes ?? [])];
    return {
      index,
      id: edge.isUserDefinedId === true ? (edge.id ?? null) : null,
      from: edge.start,
      to: edge.end,
      label: shownLabel(edge.text ?? "", "arrow", labelType(edge.labelType)),
      line: (arrowLine(edge.stroke ?? "") ?? edge.stroke) as FlowLineStyle,
      head: (ends?.head ?? edge.type) as FlowHead,
      bothEnds: ends?.bothEnds ?? false,
      length: edge.length ?? 1,
      color: arrowColor(classes),
      classes,
    };
  });
  const groups = subGraphs.map(
    (group): FlowModelGroup => ({
      id: group.id,
      title: shownLabel(group.title, "group", labelType(group.labelType)),
      parent: groupParent.get(group.id) ?? null,
      direction: groupDirection(group.dir),
      boxes: group.nodes.filter(isBox),
    }),
  );
  return {
    direction: (groupDirection(raw) ?? raw) as FlowDirection,
    boxes,
    arrows,
    groups,
  };
}

const same = (a: unknown, b: unknown) =>
  JSON.stringify(a) === JSON.stringify(b);

// A label is compared as it is drawn: Mermaid is handed the text without
// variation selectors (drawn-text.ts), and the reader reads the stored text.
// A name is compared as written, so a name that holds a selector is a line
// the reader reads otherwise.
const drawn = (label: string | null) =>
  label === null ? null : drawnText(label);
const boxFacts = (box: FlowModelBox | undefined) =>
  box && [
    box.id,
    drawn(box.label),
    box.labelWritten,
    box.shape,
    box.group,
    box.color,
    box.classes,
    box.icon,
  ];
const arrowFacts = (arrow: FlowModelArrow | undefined) =>
  arrow && [
    arrow.index,
    arrow.id,
    arrow.from,
    arrow.to,
    drawn(arrow.label),
    arrow.line,
    arrow.head,
    arrow.bothEnds,
    arrow.length,
    arrow.color,
    arrow.classes,
  ];
const groupFacts = (group: FlowModelGroup | undefined) =>
  group && [
    group.id,
    drawn(group.title),
    group.parent,
    group.direction,
    group.boxes,
  ];

// The first line of a flowchart's text that the reader cannot read, or reads
// otherwise than Mermaid's database of the text as drawn; null when the reader
// reads every line as Mermaid does. The drawing editor is offered only then
// (Report Composition REQ-RC-141).
export function misreadLine(text: string, db: unknown): number | null {
  const reading = readFlowchart(text);
  return reading.ok
    ? firstDisagreement(reading.chart, flowchartModelFromDB(db))
    : reading.line;
}

// The first line of the chart's text where its model and Mermaid's
// disagree, or null when they agree. An item Mermaid has and the reader
// lacks is placed at the text's last line.
export function firstDisagreement(
  chart: Flowchart,
  model: FlowchartModel,
): number | null {
  const lastLine = chart.lines.length;
  const lines: number[] = [];
  if (chart.direction !== model.direction)
    lines.push(chart.statements[0]?.span.line ?? 1);
  const compare = <T extends { readonly textLine: number }, M>(
    read: readonly T[],
    drawn: readonly M[],
    facts: (item: T | M | undefined) => unknown,
  ) => {
    for (let index = 0; index < Math.max(read.length, drawn.length); index += 1)
      if (!same(facts(read[index]), facts(drawn[index])))
        lines.push(read[index]?.textLine ?? lastLine);
  };
  compare(chart.boxes, model.boxes, (box) => boxFacts(box as FlowModelBox));
  compare(chart.arrows, model.arrows, (arrow) =>
    arrowFacts(arrow as FlowModelArrow),
  );
  compare(chart.groups, model.groups, (group) =>
    groupFacts(group as FlowModelGroup),
  );
  return lines.length === 0 ? null : Math.min(...lines);
}
