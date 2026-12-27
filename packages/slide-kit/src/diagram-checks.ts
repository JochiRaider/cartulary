// Diagram checks of Report Composition §9.1 that run before Mermaid draws:
// the allowed types (REQ-RC-110) and the refused constructs of Table 9-A.
// Text checks read the diagram text; model checks read what Mermaid parsed,
// before anything is drawn, because Mermaid fetches an image's address while
// drawing and draws a placeholder, in a font outside the deck's, for an icon
// it holds no glyph for.

import { deckIconOf } from "./deck-icons.ts";

export const diagramReasons = [
  "diagram_unparsable",
  "diagram_layout_failed",
  "diagram_type_unsupported",
  "diagram_construct_refused",
  "diagram_conversion_refused",
] as const;
export type DiagramReason = (typeof diagramReasons)[number];

// Construct names carried with diagram_construct_refused.
export const diagramConstructs = [
  "directive",
  "front_matter",
  "click",
  "href",
  "call",
  "link",
  "links",
  "img",
  "icon",
  "url",
  "excludes",
  "flowchart_boxes",
  "flowchart_arrows",
  "sequence_participants",
  "sequence_messages",
  "gantt_tasks",
  "timeline_events",
  "state_states",
  "xychart_values",
  "pie_slices",
  "quadrant_points",
  "sankey_links",
  "fishbone_causes",
] as const;
export type DiagramConstruct = (typeof diagramConstructs)[number];

export interface DiagramFault {
  readonly reason: DiagramReason;
  readonly construct: DiagramConstruct | null;
}

// The allowed types (REQ-RC-110), in the NLSpec's order. xychart is the bar
// and line chart, quadrant the quadrant chart, and fishbone the diagram
// Mermaid calls ishikawa.
export const diagramTypes = [
  "flowchart",
  "sequence",
  "gantt",
  "timeline",
  "state",
  "xychart",
  "pie",
  "quadrant",
  "sankey",
  "fishbone",
] as const;
export type DiagramType = (typeof diagramTypes)[number];

// Mermaid's detector names for the allowed types. flowchart-elk is another
// layout engine, not the flowchart type of REQ-RC-110.
const detectedTypes: Readonly<Record<string, DiagramType>> = {
  flowchart: "flowchart",
  "flowchart-v2": "flowchart",
  sequence: "sequence",
  gantt: "gantt",
  timeline: "timeline",
  stateDiagram: "state",
  state: "state",
  xychart: "xychart",
  pie: "pie",
  quadrantChart: "quadrant",
  sankey: "sankey",
  ishikawa: "fishbone",
};

export function allowedDiagramType(detected: string): DiagramType | null {
  return Object.hasOwn(detectedTypes, detected)
    ? (detectedTypes[detected] ?? null)
    : null;
}

const refused = (construct: DiagramConstruct): DiagramFault => ({
  reason: "diagram_construct_refused",
  construct,
});

// Directives and front matter come first: they could change the security
// settings Mermaid uses to detect and parse the rest.
export function checkDiagramPreamble(text: string): DiagramFault | null {
  if (text.includes("%%{")) return refused("directive");
  const first = text.split("\n").find((line) => line.trim() !== "");
  if (first !== undefined && /^\s*-{3,}\s*$/.test(first))
    return refused("front_matter");
  return null;
}

// Statement keywords of Table 9-A, by type. Each lexer's own case rule
// applies: the flowchart lexer is case-sensitive, the others are not.
interface KeywordRules {
  readonly caseSensitive: boolean;
  readonly semicolonSeparates: boolean;
  readonly links: readonly ("click" | "href" | "call" | "link" | "links")[];
  readonly styles: readonly string[];
  // Statements refused for what Mermaid does with them. A Gantt chart's
  // excludes makes Mermaid walk every day of each task while it reads the
  // chart, with no bound on a task's length.
  readonly refusedStatements: readonly "excludes"[];
}

const keywordRules: Readonly<Record<DiagramType, KeywordRules>> = {
  flowchart: {
    caseSensitive: true,
    semicolonSeparates: true,
    links: ["click", "href", "call"],
    styles: ["classDef", "style", "linkStyle"],
    refusedStatements: [],
  },
  sequence: {
    caseSensitive: false,
    semicolonSeparates: true,
    links: ["link", "links"],
    styles: [],
    refusedStatements: [],
  },
  gantt: {
    caseSensitive: false,
    semicolonSeparates: false,
    links: ["click", "href", "call"],
    styles: [],
    refusedStatements: ["excludes"],
  },
  timeline: {
    caseSensitive: false,
    semicolonSeparates: false,
    links: [],
    styles: [],
    refusedStatements: [],
  },
  state: {
    caseSensitive: false,
    semicolonSeparates: true,
    links: ["click", "href", "call"],
    styles: ["classDef", "style"],
    refusedStatements: [],
  },
  // Neither chart has a statement that links, calls or styles.
  xychart: {
    caseSensitive: false,
    semicolonSeparates: false,
    links: [],
    styles: [],
    refusedStatements: [],
  },
  pie: {
    caseSensitive: false,
    semicolonSeparates: false,
    links: [],
    styles: [],
    refusedStatements: [],
  },
  // A quadrant chart's classDef styles its points.
  quadrant: {
    caseSensitive: false,
    semicolonSeparates: false,
    links: [],
    styles: ["classDef"],
    refusedStatements: [],
  },
  // A Sankey's text is rows of a source, a target and a value, and a
  // fishbone's is indented lines of any words: neither has a statement.
  sankey: {
    caseSensitive: false,
    semicolonSeparates: false,
    links: [],
    styles: [],
    refusedStatements: [],
  },
  fishbone: {
    caseSensitive: false,
    semicolonSeparates: false,
    links: [],
    styles: [],
    refusedStatements: [],
  },
};

function statements(text: string, semicolonSeparates: boolean): string[] {
  return text
    .split("\n")
    .filter((line) => !/^\s*%%/.test(line))
    .flatMap((line) => (semicolonSeparates ? line.split(";") : [line]))
    .map((statement) => statement.trim())
    .filter((statement) => statement !== "");
}

export function checkDiagramKeywords(
  text: string,
  type: DiagramType,
): DiagramFault | null {
  const rules = keywordRules[type];
  const flags = rules.caseSensitive ? "u" : "iu";
  for (const statement of statements(text, rules.semicolonSeparates)) {
    for (const keyword of rules.links) {
      if (!new RegExp(`^${keyword}(?![A-Za-z0-9_-])`, flags).test(statement))
        continue;
      // A click statement names its target kind; report what it opens.
      if (keyword === "click") {
        if (new RegExp("\\shref(?![A-Za-z0-9_-])", flags).test(statement))
          return refused("href");
        if (new RegExp("\\scall(?![A-Za-z0-9_-])", flags).test(statement))
          return refused("call");
      }
      return refused(keyword);
    }
    for (const keyword of rules.styles) {
      if (
        new RegExp(`^${keyword}(?![A-Za-z0-9_-])`, "iu").test(statement) &&
        /url\(/i.test(statement)
      )
        return refused("url");
    }
    for (const keyword of rules.refusedStatements)
      if (new RegExp(`^${keyword}(?![A-Za-z0-9_-])`, flags).test(statement))
        return refused(keyword);
  }
  return null;
}

// The parts of Mermaid's parsed models the model checks read.
interface FlowModel {
  getVertices(): Map<
    string,
    {
      img?: unknown;
      icon?: unknown;
      // The `h` and `w` members of a box's form, as numbers.
      assetHeight?: unknown;
      assetWidth?: unknown;
    }
  >;
  getEdges(): readonly unknown[];
}

// An icon's side as Mermaid can draw it: a length above zero.
const drawableSide = (side: unknown) =>
  side === undefined ||
  (typeof side === "number" && Number.isFinite(side) && side > 0);
interface SequenceModel {
  getActors(): Map<
    string,
    { properties?: Record<string, unknown>; links?: Record<string, unknown> }
  >;
  getMessages(): readonly { from?: unknown; to?: unknown; type?: unknown }[];
}
interface GanttModel {
  getTasks(): readonly unknown[];
}
interface TimelineModel {
  getTasks(): readonly { events?: readonly unknown[] }[];
}
interface StateModel {
  getData(): { nodes: readonly { shape?: unknown }[] };
}
interface XYChartModel {
  getXYChartData(): {
    // The value axis: where it starts and where it ends.
    yAxis: { min?: unknown; max?: unknown };
    // A statement's pairs of a place on the x-axis and a value.
    plots: readonly {
      type?: unknown;
      data: readonly (readonly [unknown, unknown])[];
    }[];
  };
}
interface PieModel {
  getSections(): ReadonlyMap<string, unknown>;
}
interface QuadrantModel {
  getQuadrantData(): { points: readonly unknown[] };
}
interface SankeyModel {
  getLinks(): readonly unknown[];
}
interface FishboneCause {
  readonly children: readonly FishboneCause[];
}
interface FishboneModel {
  // The effect, which the first line names; absent while there is no line.
  getRoot(): FishboneCause | undefined;
}

// Mermaid's sequence message type for notes.
const sequenceNote = 2;
export const diagramSizeLimits = Object.freeze({
  flowchartBoxes: 80,
  flowchartArrows: 160,
  sequenceParticipants: 24,
  sequenceMessages: 160,
  ganttTasks: 160,
  timelineEvents: 160,
  stateStates: 160,
  xychartValues: 400,
  pieSlices: 160,
  quadrantPoints: 160,
  sankeyLinks: 160,
  fishboneCauses: 160,
});

export function checkDiagramModel(
  type: DiagramType,
  model: unknown,
): DiagramFault | null {
  const limits = diagramSizeLimits;
  switch (type) {
    case "flowchart": {
      const flow = model as FlowModel;
      const vertices = [...flow.getVertices().values()];
      // A box may name an icon of the deck icon list (REQ-RC-119) and no
      // other.
      for (const vertex of vertices) {
        if (vertex.img) return refused("img");
        if (vertex.icon && deckIconOf(vertex.icon) === null)
          return refused("icon");
      }
      if (vertices.length > limits.flowchartBoxes)
        return refused("flowchart_boxes");
      if (flow.getEdges().length > limits.flowchartArrows)
        return refused("flowchart_arrows");
      // Mermaid writes a size that is no number, or none above zero, into
      // the drawing as it stands, and no browser draws such a length. The
      // box fails during layout (REQ-RC-111), and is refused here, before
      // Mermaid writes anything.
      if (
        vertices.some(
          (vertex) =>
            vertex.icon &&
            !(
              drawableSide(vertex.assetHeight) &&
              drawableSide(vertex.assetWidth)
            ),
        )
      )
        return { reason: "diagram_layout_failed", construct: null };
      return null;
    }
    case "sequence": {
      const sequence = model as SequenceModel;
      const actors = [...sequence.getActors().values()];
      // A details statement can add links and properties without the
      // link, links or properties keyword.
      for (const actor of actors) {
        if (actor.links && Object.keys(actor.links).length > 0)
          return refused("links");
        if (actor.properties && Object.hasOwn(actor.properties, "icon"))
          return refused("icon");
      }
      if (actors.length > limits.sequenceParticipants)
        return refused("sequence_participants");
      const messages = sequence
        .getMessages()
        .filter(
          (message) =>
            message.from !== undefined &&
            message.to !== undefined &&
            message.type !== sequenceNote,
        );
      if (messages.length > limits.sequenceMessages)
        return refused("sequence_messages");
      return null;
    }
    case "gantt":
      return (model as GanttModel).getTasks().length > limits.ganttTasks
        ? refused("gantt_tasks")
        : null;
    case "timeline": {
      // A period and each of its events count.
      const count = (model as TimelineModel)
        .getTasks()
        .reduce((sum, period) => sum + 1 + (period.events?.length ?? 0), 0);
      return count > limits.timelineEvents ? refused("timeline_events") : null;
    }
    case "state": {
      const count = (model as StateModel)
        .getData()
        .nodes.filter(
          (node) => node.shape !== "note" && node.shape !== "noteGroup",
        ).length;
      return count > limits.stateStates ? refused("state_states") : null;
    }
    case "xychart": {
      // What each bar and line statement plots: Mermaid holds one value for
      // each category of a listed axis, and otherwise one for each value
      // given.
      const { plots, yAxis } = (model as XYChartModel).getXYChartData();
      const count = plots.reduce((sum, plot) => sum + plot.data.length, 0);
      if (count > limits.xychartValues) return refused("xychart_values");
      // Mermaid cannot place two things, and writes for each a length no
      // browser draws: a category its statement gives no value, and a bar
      // whose value lies before the start of the value axis, which a range
      // can set. Such a chart fails during layout (REQ-RC-111), and is
      // refused here, before Mermaid writes anything.
      const start = Number(yAxis.min);
      const span = Number(yAxis.max) - start;
      const placed = plots.every((plot) =>
        plot.data.every(
          ([, value]) =>
            typeof value === "number" &&
            Number.isFinite(value) &&
            (plot.type !== "bar" || (value - start) * span >= 0),
        ),
      );
      return placed
        ? null
        : { reason: "diagram_layout_failed", construct: null };
    }
    case "pie":
      // Every slice counts, drawn or not: Mermaid leaves a slice under 1%
      // out of the circle and keeps it in the legend.
      return (model as PieModel).getSections().size > limits.pieSlices
        ? refused("pie_slices")
        : null;
    case "quadrant":
      return (model as QuadrantModel).getQuadrantData().points.length >
        limits.quadrantPoints
        ? refused("quadrant_points")
        : null;
    case "sankey":
      return (model as SankeyModel).getLinks().length > limits.sankeyLinks
        ? refused("sankey_links")
        : null;
    case "fishbone": {
      // Every line after the first is a cause, at any depth.
      let count = 0;
      const open = [...((model as FishboneModel).getRoot()?.children ?? [])];
      for (let cause = open.pop(); cause; cause = open.pop()) {
        count += 1;
        open.push(...cause.children);
      }
      return count > limits.fishboneCauses ? refused("fishbone_causes") : null;
    }
  }
}
