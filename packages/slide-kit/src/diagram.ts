// Drawing one diagram block in a browser page (Report Composition §9): the
// checks of §9.1, Mermaid's drawing with the deck profile and the placed
// layout, and conversion to passive SVG with the deck list (§9.4). Runs in
// the page that shows the slide, so text is measured with the page's fonts.
// The host supplies the pinned Mermaid; the kit imports nothing at run time.

import { slideText } from "./colors.ts";
import { deckIconPack } from "./deck-icons.ts";
import {
  allowedDiagramType,
  checkDiagramKeywords,
  checkDiagramModel,
  checkDiagramPreamble,
  type DiagramFault,
  type DiagramType,
} from "./diagram-checks.ts";
import { type FlowchartPlaces, flowchartPlaces } from "./diagram-places.ts";
import type { DiagramBody, Position } from "./document.ts";
import { drawnText } from "./drawn-text.ts";
import { misreadLine } from "./flowchart-model.ts";
import { type MermaidLayoutParts, placedLayoutLoader } from "./layout.ts";
import { deckMermaidProfile, placedLayoutName } from "./mermaid-profile.ts";
import { deckSVGList, materializePassiveSVG } from "./passive-svg.ts";
import { planSankey, type SankeyGraph } from "./sankey-layout.ts";

const svgNamespace = "http://www.w3.org/2000/svg";

// The parts of Mermaid's default export the kit uses.
export interface MermaidEngine {
  initialize(config: unknown): void;
  detectType(text: string, config?: unknown): string;
  registerLayoutLoaders(loaders: unknown[]): void;
  registerIconPacks(packs: unknown[]): void;
  render(id: string, text: string): Promise<{ svg: string }>;
  mermaidAPI: {
    getDiagramFromText(text: string): Promise<{ type: string; db: unknown }>;
  };
}

export interface DiagramDrawing {
  readonly ok: true;
  readonly type: DiagramType;
  // svgs[k] is the drawing with the first k reveals applied; the last shows
  // everything. Other types and flowcharts without reveals have one.
  readonly svgs: readonly string[];
  // revealSteps[k - 1] is the step on which svgs[k] starts to show.
  readonly revealSteps: readonly number[];
  // Where a flowchart's boxes, groups and arrows were drawn, when the host
  // asked for them; null otherwise and for other types.
  readonly places: FlowchartPlaces | null;
  // With places, the first line the flowchart reader cannot read or reads
  // otherwise than Mermaid did (`misreadLine`), or null when it reads every
  // line as Mermaid does; null without places.
  readonly misreadLine: number | null;
}
export type DiagramResult =
  | DiagramDrawing
  | { readonly ok: false; readonly fault: DiagramFault };

// The ID a diagram block is drawn under, the same in every host, so two
// drawings of one block are the same (REQ-RC-113).
export const diagramRenderID = (blockID: string) => `cartulary-${blockID}`;

export interface DiagramDrawOptions {
  // Return where a flowchart's parts were drawn (the builder's drawing
  // editor); an export does not ask.
  readonly places?: boolean;
}

export interface DiagramDrawer {
  draw(
    body: DiagramBody,
    renderID: string,
    options?: DiagramDrawOptions,
  ): Promise<DiagramResult>;
}

const fault = (reason: DiagramFault["reason"]): DiagramResult => ({
  ok: false,
  fault: { reason, construct: null },
});

// Mermaid puts the name of a Gantt marker 60 px under the last task and ends
// the marker's line two bars under it. With the deck's bars both are past the
// chart's lower edge, and a long name on the first or last day is past its
// side. The line ends at the axis instead, where it crosses no date, and the
// name stands under the dates, inside the chart. Mermaid also writes every
// name on one line. A name that would meet another goes one line lower, and
// the chart grows by the lines it needs.
function placeGanttMarkers(root: SVGSVGElement) {
  const axis = root.querySelector<SVGGElement>(":scope > g.grid");
  if (!axis) return;
  const { width, height } = root.viewBox.baseVal;
  const margin = 4;
  const end = axis.transform.baseVal.getItem(0).matrix.f;
  for (const line of root.querySelectorAll<SVGRectElement>("rect.vert"))
    line.setAttribute("height", `${end - line.y.baseVal.value}`);
  const names = [...root.querySelectorAll<SVGTextElement>("text.vertText")].map(
    (name) => ({
      name,
      box: name.getBBox(),
      at: name.x.baseVal.getItem(0).value,
    }),
  );
  // Where the last name of each line ends. Mermaid writes the names in the
  // order of their dates.
  const ends: number[] = [];
  const pitch = Math.max(0, ...names.map(({ box }) => box.height));
  for (const { name, box, at } of names) {
    // A browser rounds a letter's width at each size a slide is shown in, so
    // a name can grow by some 7% from the width it has here. One that could
    // reach a side is held at that side and grows away from it.
    const reach = box.width * 0.55;
    const from = Math.max(margin, Math.min(at, width - margin - reach) - reach);
    if (at - reach < margin) {
      name.style.textAnchor = "start";
      name.setAttribute("x", `${margin}`);
    } else if (at + reach > width - margin) {
      name.style.textAnchor = "end";
      name.setAttribute("x", `${width - margin}`);
    }
    const free = ends.findIndex((last) => last + 2 * margin <= from);
    const line = free < 0 ? ends.length : free;
    ends[line] = from + 2 * reach;
    const lower = height - margin - box.height - box.y + line * pitch;
    name.setAttribute("y", `${name.y.baseVal.getItem(0).value + lower}`);
  }
  if (ends.length > 1) lengthen(root, (ends.length - 1) * pitch);
}

// Make the drawing longer at its lower edge.
function lengthen(root: SVGSVGElement, by: number) {
  const { x, y, width, height } = root.viewBox.baseVal;
  root.setAttribute("viewBox", `${x} ${y} ${width} ${height + by}`);
  root.setAttribute("height", `${height + by}`);
}

// The pinned Mermaid leaves three faults in a timeline drawn from top to
// bottom. It names the arrowhead `undefined-arrowhead`, while the lines ask
// for `arrowhead`. It stacks the parts in slots, starts a section's heading
// above the end of the slot before it, and sizes a slot without the lines a
// period's name breaks into, so a heading or a period can cover the events
// above it. And it starts the axis inside the title. Here each heading and
// period moves down until it is clear of what is above it, by the gaps
// Mermaid leaves elsewhere: 20 px under a heading and 30 px under a period.
// The axis starts under the title, and it and the drawing grow by the moves.
function stackTimeline(root: SVGSVGElement) {
  root
    .querySelector("marker#undefined-arrowhead")
    ?.setAttribute("id", "arrowhead");
  // Mermaid lowers the axis behind everything, so it is the first line.
  const axis = root.querySelector<SVGLineElement>(":scope > .lineWrapper line");
  if (!axis) return;
  let lower = Number.NEGATIVE_INFINITY;
  let gap = 0;
  let moved = 0;
  for (const part of root.querySelectorAll<SVGGElement>(":scope > g")) {
    if (part.contains(axis) || !part.firstElementChild) continue;
    const heading = !part.hasAttribute("class");
    const period = part.classList.contains("taskWrapper");
    const box = part.getBBox();
    const placed = part.transform.baseVal;
    const top =
      box.y + (placed.numberOfItems > 0 ? placed.getItem(0).matrix.f : 0);
    if (heading || period) {
      moved += Math.max(0, lower + gap - (top + moved));
      gap = heading ? 20 : 30;
    }
    lower = Math.max(lower, top + box.height + moved);
    part.setAttribute(
      "transform",
      `translate(0 ${moved}) ${part.getAttribute("transform") ?? ""}`,
    );
  }
  const title = root.querySelector<SVGTextElement>(":scope > text")?.getBBox();
  const start = axis.y1.baseVal.value;
  axis.setAttribute(
    "y1",
    `${title ? Math.max(start, title.y + title.height) : start}`,
  );
  axis.setAttribute("y2", `${axis.y2.baseVal.value + moved}`);
  lengthen(root, moved);
}

// The pinned Mermaid starts the label of a `cloud` and of a `bang` half its
// width too far to the left, outside the shape. The comment shapes (`brace`,
// `brace-r`, `braces`) have no fill behind their label, and a `console` draws
// its prompt in the line color. A class with a dark fill gives white text,
// which is then on the slide's paper, beside a prompt that is grey on dark.
// The label goes to the middle of its shape. White text without a fill takes
// the slide's text color, but not in a dark group, where it can be read. The
// prompt is as white as its label.
function settleFlowLabels(
  root: SVGSVGElement,
  db: unknown,
  boxes: FlowParts["boxes"],
) {
  const white = "rgb(255, 255, 255)";
  const before = root.getBBox();
  const darkGroups = [
    ...root.querySelectorAll<SVGGraphicsElement>("g.cluster > rect"),
  ].filter((group) => {
    const fill = /^rgb\((\d+), (\d+), (\d+)\)$/.exec(
      getComputedStyle(group).fill,
    );
    const [red = 0, green = 0, blue = 0] = fill?.slice(1).map(Number) ?? [];
    return fill !== null && 0.299 * red + 0.587 * green + 0.114 * blue < 128;
  });
  for (const [name, { type }] of (db as FlowDB).getVertices()) {
    const box = boxes.get(name);
    const label = box?.querySelector<SVGGElement>(":scope > g.label");
    if (!box || !label) continue;
    if (type === "cloud" || type === "bang") {
      const { f } = label.transform.baseVal.getItem(0).matrix;
      label.setAttribute("transform", `translate(0, ${f})`);
    }
    const comment = box.querySelector(":scope > g.text");
    const prompt = box.querySelector<SVGTextElement>("text.console-glyph");
    const letters = label.querySelectorAll<SVGElement>("text, tspan");
    const [first] = letters;
    if (!(comment || prompt) || !first) continue;
    if (getComputedStyle(first).fill !== white) continue;
    prompt?.style.setProperty("fill", white, "important");
    if (!comment) continue;
    const { x, y, width, height } = label.getBoundingClientRect();
    const inDarkGroup = darkGroups.some((group) => {
      const { left, right, top, bottom } = group.getBoundingClientRect();
      const [across, down] = [x + width / 2, y + height / 2];
      return left < across && across < right && top < down && down < bottom;
    });
    if (inDarkGroup) continue;
    for (const part of letters)
      part.style.setProperty("fill", slideText, "important");
  }
  // A label that no longer starts outside its shape leaves the drawing's side
  // empty.
  const after = root.getBBox();
  const { x, y, width, height } = root.viewBox.baseVal;
  const narrower = before.width - after.width;
  if (narrower === 0) return;
  root.setAttribute(
    "viewBox",
    `${x + after.x - before.x} ${y} ${width - narrower} ${height}`,
  );
  root.setAttribute("width", `${width - narrower}`);
}

// One drawer per page: it registers the placed layout and the deck icon
// list once and draws one diagram at a time, because Mermaid's configuration
// is global.
export function createDiagramDrawer(
  document: Document,
  mermaid: MermaidEngine,
  layoutParts: MermaidLayoutParts,
): DiagramDrawer {
  let positions: readonly Position[] = [];
  mermaid.registerLayoutLoaders([
    placedLayoutLoader(placedLayoutName, layoutParts, () => positions),
  ]);
  // The list's glyphs are inline data (REQ-RC-119). A pack with a loader
  // would fetch while drawing, and none is registered.
  mermaid.registerIconPacks([deckIconPack()]);
  let queue: Promise<unknown> = Promise.resolve();
  const drawOne = async (
    body: DiagramBody,
    renderID: string,
    options: DiagramDrawOptions,
  ): Promise<DiagramResult> => {
    // Mermaid reads the text as it is drawn; lines keep their numbers.
    const text = drawnText(body.mermaid);
    const preamble = checkDiagramPreamble(text);
    if (preamble) return { ok: false, fault: preamble };
    mermaid.initialize(deckMermaidProfile());
    let detected: string;
    try {
      detected = mermaid.detectType(text, deckMermaidProfile());
    } catch {
      return fault("diagram_type_unsupported");
    }
    const type = allowedDiagramType(detected);
    if (!type) return fault("diagram_type_unsupported");
    const keywords = checkDiagramKeywords(text, type);
    if (keywords) return { ok: false, fault: keywords };
    const placed = type === "flowchart" && body.positions.length > 0;
    mermaid.initialize(deckMermaidProfile({ placed }));
    let parsed: { type: string; db: unknown };
    try {
      parsed = await mermaid.mermaidAPI.getDiagramFromText(text);
    } catch {
      return fault("diagram_unparsable");
    }
    const model = checkDiagramModel(type, parsed.db);
    if (model) return { ok: false, fault: model };
    // A Sankey's size and colors go by its nodes and columns, which only the
    // parsed text gives. One Mermaid cannot lay out is not handed to it.
    if (type === "sankey") {
      const plan = planSankey((parsed.db as SankeyDB).getGraph());
      if (!plan) return fault("diagram_layout_failed");
      mermaid.initialize(deckMermaidProfile({ sankey: plan }));
    }
    let svg: string;
    positions = placed ? body.positions : [];
    try {
      svg = (await mermaid.render(renderID, text)).svg;
    } catch {
      return fault("diagram_layout_failed");
    } finally {
      positions = [];
    }
    const scratch = document.createElement("div");
    scratch.id = `${renderID}-passive`;
    scratch.setAttribute(
      "style",
      "position: absolute; left: -100000px; top: 0; visibility: visible;",
    );
    document.body.appendChild(scratch);
    try {
      scratch.innerHTML = svg;
      const root = scratch.firstElementChild;
      if (!(root instanceof SVGSVGElement))
        return fault("diagram_conversion_refused");
      // A Gantt chart marks the day it is drawn on. Two drawings of the same
      // text must be the same (REQ-RC-113), so the mark is taken out; the
      // chart's view box does not depend on it.
      if (type === "gantt") {
        for (const today of root.querySelectorAll(":scope > g.today"))
          today.remove();
        placeGanttMarkers(root);
      }
      // Mermaid paints a Sankey's half-transparent links over its names and
      // the names' halos. The names go after the links, so each stands on
      // its halo whatever crosses there.
      if (type === "sankey")
        for (const names of root.querySelectorAll(":scope > g.node-labels"))
          root.append(names);
      if (
        type === "timeline" &&
        (parsed.db as TimelineDB).getDirection() === "TD"
      )
        stackTimeline(root);
      const parts =
        type === "flowchart" ? flowParts(root, parsed.db, renderID) : null;
      if (parts) settleFlowLabels(root, parsed.db, parts.boxes);
      const places =
        type === "flowchart" && options.places === true
          ? flowchartPlaces(root, parsed.db, renderID)
          : null;
      const reveals = type === "flowchart" ? body.reveals : [];
      if (parts) dimParts(document, parts, new Set(body.dimmed_boxes));
      const convert = () =>
        materializePassiveSVG({
          selector: `#${scratch.id} > svg`,
          list: deckSVGList,
        });
      // Convert the full drawing, then take reveals away from the last, so
      // svgs[k] holds the first k reveals. Hidden boxes keep their space; an
      // arrow goes while either end is hidden, and a group while all of its
      // boxes are (REQ-RC-116).
      const svgs = [convert()];
      const hidden = new Set<string>();
      for (let index = reveals.length - 1; index >= 0; index -= 1) {
        const reveal = reveals[index];
        if (!reveal || !parts) continue;
        for (const name of reveal.boxes) hidden.add(name);
        for (const element of hiddenElements(parts, hidden, reveal.arrows))
          element.remove();
        svgs.unshift(convert());
      }
      return {
        ok: true,
        type,
        svgs,
        revealSteps: reveals.map((reveal) => reveal.step),
        places,
        misreadLine:
          places === null ? null : misreadLine(body.mermaid, parsed.db),
      };
    } catch {
      return fault("diagram_conversion_refused");
    } finally {
      scratch.remove();
    }
  };
  return {
    draw(body, renderID, options = {}) {
      const result = queue.then(() => drawOne(body, renderID, options));
      queue = result.catch(() => undefined);
      return result;
    },
  };
}

interface SankeyDB {
  getGraph(): SankeyGraph;
}

interface TimelineDB {
  getDirection(): string;
}

interface FlowDB {
  getVertices(): Map<string, { domId?: string; type?: string }>;
  getEdges(): readonly {
    start: string;
    end: string;
    id?: string;
    isUserDefinedId?: boolean;
  }[];
  getSubGraphs(): readonly { id: string; nodes: readonly string[] }[];
}

// A flowchart's drawn parts by name. Boxes are the flowchart's vertices;
// an arrow is named only when its ID is written with `id@`, but every arrow
// knows its ends; a group knows every box inside it, nested groups included.
// A name that is not in the drawing has no elements and is ignored.
interface FlowParts {
  readonly boxes: ReadonlyMap<string, Element>;
  readonly arrows: readonly {
    readonly id: string | null;
    readonly start: string;
    readonly end: string;
    readonly elements: readonly Element[];
  }[];
  readonly groups: readonly {
    readonly element: Element;
    readonly boxes: ReadonlySet<string>;
  }[];
}

function flowParts(root: SVGSVGElement, db: unknown, renderID: string) {
  const flow = db as FlowDB;
  const byID = new Map<string, Element>();
  for (const element of root.querySelectorAll("[id]"))
    byID.set(element.getAttribute("id") ?? "", element);
  const boxes = new Map<string, Element>();
  for (const [name, vertex] of flow.getVertices()) {
    const element = vertex.domId
      ? byID.get(`${renderID}-${vertex.domId}`)
      : undefined;
    // Mermaid draws an icon box as a group of its own class.
    if (element?.matches("g.node, g.icon-shape")) boxes.set(name, element);
  }
  // An arrow's path and its label carry its edge ID; the label is drawn in
  // its own group beside the path.
  const drawn = new Map<string, Element[]>();
  for (const element of root.querySelectorAll("[data-id]")) {
    const label = element.parentElement;
    const part = label?.classList.contains("edgeLabel") ? label : element;
    const id = element.getAttribute("data-id") ?? "";
    drawn.set(id, [...(drawn.get(id) ?? []), part]);
  }
  const arrows = flow.getEdges().map((edge) => ({
    id: edge.isUserDefinedId === true && edge.id ? edge.id : null,
    start: edge.start,
    end: edge.end,
    elements: edge.id ? (drawn.get(edge.id) ?? []) : [],
  }));
  const subgraphs = new Map(
    flow.getSubGraphs().map((group) => [group.id, group]),
  );
  const boxesIn = (id: string, seen: Set<string>): string[] => {
    if (seen.has(id)) return [];
    seen.add(id);
    return (subgraphs.get(id)?.nodes ?? []).flatMap((node) =>
      subgraphs.has(node) ? boxesIn(node, seen) : [node],
    );
  };
  const groups = [...subgraphs.keys()].flatMap((id) => {
    const element = byID.get(`${renderID}-${id}`);
    return element ? [{ element, boxes: new Set(boxesIn(id, new Set())) }] : [];
  });
  return { boxes, arrows, groups } satisfies FlowParts;
}

// Every box, arrow and group drawn while `hidden` boxes and the named
// `arrows` are hidden.
function hiddenElements(
  parts: FlowParts,
  hidden: ReadonlySet<string>,
  arrows: readonly string[],
): Element[] {
  const named = new Set(arrows);
  return [
    ...[...hidden].flatMap((name) => {
      const element = parts.boxes.get(name);
      return element ? [element] : [];
    }),
    ...parts.arrows
      .filter(
        (arrow) =>
          (arrow.id !== null && named.has(arrow.id)) ||
          hidden.has(arrow.start) ||
          hidden.has(arrow.end),
      )
      .flatMap((arrow) => arrow.elements),
    ...parts.groups
      .filter(
        (group) =>
          group.boxes.size > 0 &&
          [...group.boxes].every((box) => hidden.has(box)),
      )
      .map((group) => group.element),
  ];
}

// Dimmed boxes, every arrow with a dimmed end and every group whose boxes are
// all dimmed are drawn at 40% opacity (REQ-RC-107). A group element carries
// the opacity itself; an arrow's path is wrapped in a group that carries it,
// because conversion draws the path's arrowheads beside the path, not in it.
function dimParts(
  document: Document,
  parts: FlowParts,
  dimmed: ReadonlySet<string>,
) {
  if (dimmed.size === 0) return;
  const elements = [
    ...[...dimmed].flatMap((name) => {
      const element = parts.boxes.get(name);
      return element ? [element] : [];
    }),
    ...parts.arrows
      .filter((arrow) => dimmed.has(arrow.start) || dimmed.has(arrow.end))
      .flatMap((arrow) => arrow.elements),
    ...parts.groups
      .filter(
        (group) =>
          group.boxes.size > 0 &&
          [...group.boxes].every((box) => dimmed.has(box)),
      )
      .map((group) => group.element),
  ];
  for (const element of elements) {
    if (!(element instanceof SVGGeometryElement)) {
      (element as SVGElement).style.opacity = "0.4";
      continue;
    }
    const wrapper = document.createElementNS(svgNamespace, "g");
    wrapper.style.opacity = "0.4";
    element.replaceWith(wrapper);
    wrapper.append(element);
  }
}

export function revealIndex(drawing: DiagramDrawing, step: number): number {
  return drawing.revealSteps.filter((revealStep) => revealStep <= step).length;
}
