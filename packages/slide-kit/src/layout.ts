// The slide kit's layout of flowcharts and state diagrams (Report Composition
// REQ-RC-115, REQ-RC-115a; Reporting REQ-RPT-081). Mermaid measures every box
// and label and paints them; this module says where they stand and how each
// arrow runs.
//
// dagre arranges, and leads the lines through the ranks it makes. It works from
// the inside out: the boxes of a group are arranged on their own, in the
// group's own direction, and the group then takes its place among its neighbors
// as one box of that size, with room for its name. An arrow between two groups
// is an arrow between those boxes at the level where both stand. So a group
// never grows over what is next to it, and dagre never sees a group at all.
//
// dagre knows nothing of a box that the analyst placed, or of what stands
// inside a group that an arrow enters. Only there is a line led around the
// boxes in its way.
//
// The parts of Mermaid it uses are not public, so the host supplies them from
// the pinned build; the kit itself imports nothing at run time.

import {
  distance,
  enters,
  grown,
  type Point,
  type Rect,
} from "./arrow-routes.ts";
import type { Position } from "./document.ts";
import {
  family,
  type LayoutData,
  type LayoutEdge,
  type LayoutNode,
  middleOf,
  nameOf,
  nameRoom,
  outline,
  rectOf,
} from "./layout-data.ts";
import { routeArrows } from "./layout-lines.ts";

// The name the profiles ask for and the hosts register.
export const slideLayoutName = "cartulary";

// The pinned Mermaid 12.2.0 parts: `chunks/mermaid.esm/chunk-WA6RL3DZ.mjs`
// (createCommonLayoutRenderer) and `chunks/mermaid.esm/dagre-WMVPSHVI.mjs`
// (prepareLayoutForDagre, runDagreLayoutCore).
export interface MermaidLayoutParts {
  createCommonLayoutRenderer(options: unknown): (...args: unknown[]) => unknown;
  prepareLayoutForDagre(data: LayoutData): { graph: DagreGraph };
  runDagreLayoutCore(data: LayoutData, context: unknown): unknown;
}

interface DagreGraph {
  graph(): object;
  setEdge(from: string, to: string, arrow: object, name?: string): unknown;
}

// Arranges boxes that hold no group: gives each box its centre, and each arrow
// its ends, a bend in each rank it passes and the middle of its label.
export type ArrangeLevel = (level: LayoutData) => void;

// The room dagre keeps between two boxes of a rank, between two ranks, and
// between the lines that pass through a rank.
const spacing = { nodesep: 30, ranksep: 54, edgesep: 10 };

export const dagreLevel =
  (parts: MermaidLayoutParts): ArrangeLevel =>
  (level) => {
    const isLoop = (edge: LayoutEdge) => edge.start === edge.end;
    const measuredLayout = parts.prepareLayoutForDagre({
      ...level,
      edges: level.edges.filter((edge) => !isLoop(edge)),
    });
    const { graph } = measuredLayout;
    Object.assign(graph.graph(), spacing);
    // dagre keeps room for an arrow from a box to itself beside the box, where
    // Mermaid would lead it over two more boxes.
    for (const edge of level.edges.filter(isLoop))
      graph.setEdge(edge.start, edge.end, { ...edge }, edge.id);
    parts.runDagreLayoutCore(level, { preparedLayout: { measuredLayout } });
  };

const around = (rects: readonly Rect[]): Rect =>
  rects.reduce((all, rect) => ({
    l: Math.min(all.l, rect.l),
    r: Math.max(all.r, rect.r),
    t: Math.min(all.t, rect.t),
    b: Math.max(all.b, rect.b),
  }));
// Moves an arrow's bends and its label.
function moveLine(edge: LayoutEdge, dx: number, dy: number) {
  for (const point of edge.points ?? [])
    Object.assign(point, { x: point.x + dx, y: point.y + dy });
  if (edge.x !== undefined && edge.y !== undefined)
    Object.assign(edge, { x: edge.x + dx, y: edge.y + dy });
}
// Room inside a group: beside and under its boxes, and between its name and
// its boxes. A note's group and a region of a state have no name.
const groupPadding = 22;
const underName = 14;
function groupRoom(group: LayoutNode) {
  if (group.shape === "noteGroup") return { side: 0, top: 0, least: 0 };
  const name = nameOf(group);
  return {
    side: groupPadding,
    top: name.height > 0 ? name.height + underName : groupPadding,
    // Mermaid widens a narrower group when it paints it.
    least: name.width + (group.padding ?? 0) + 2,
  };
}
const sidewaysIn = (direction: string | undefined) =>
  direction === "LR" || direction === "RL";

// How far a line runs straight before it meets its box, so that its head points
// at the box; and the room between two lines at the same side of a box.
const straightIn = 8;
const lineRoom = 12;

// dagre puts the boxes in ranks and every label in a rank of its own between
// them. A line that crosses each rank straight, at its bend there, and turns
// only in the free space between two ranks meets no box and no label but its
// own. A rank that holds nothing is free space too. The line is given without
// its ends on the outlines of its boxes.
//
// `boxAcross` says where across the side of a group the box stands that the
// line belongs to, when nothing in the group is in the way from there.
function leadThroughRanks(
  { direction, nodes, edges }: LayoutData,
  boxAcross: (edge: LayoutEdge, atEnd: boolean, side: 1 | -1) => number | null,
) {
  const sideways = sidewaysIn(direction);
  // Along the arrows of the level, and across them.
  const along = ({ x, y }: Point) => (sideways ? x : y);
  const across = ({ x, y }: Point) => (sideways ? y : x);
  const point = (c: number, a: number): Point =>
    sideways ? { x: a, y: c } : { x: c, y: a };
  const depth = ({ width = 0, height = 0 }: Partial<LayoutNode>) =>
    sideways ? width : height;
  const breadth = (node: LayoutNode) => (sideways ? node.height : node.width);

  const ranks: { at: number; half: number }[] = [];
  const rankAt = (at: number) => {
    let rank = ranks.find((known) => Math.abs(known.at - at) < 1);
    if (!rank) {
      rank = { at, half: 0 };
      ranks.push(rank);
    }
    return rank;
  };
  const hold = (middle: Point, half: number) => {
    const rank = rankAt(along(middle));
    rank.half = Math.max(rank.half, half);
  };
  for (const node of nodes) hold(node, depth(node) / 2 + straightIn);
  for (const edge of edges) edge.points = (edge.points ?? []).slice(1, -1);
  const arrows = edges.filter((edge) => edge.start !== edge.end);
  for (const { label, x, y, ...size } of arrows)
    if (label && x !== undefined && y !== undefined)
      hold({ x, y }, depth(size) / 2);

  const byID = new Map(nodes.map((node) => [node.id, node]));
  // The arrows at each side of each box, and where across it each would go
  // straight on.
  interface Stop {
    edge: LayoutEdge;
    atEnd: boolean;
    want: number;
  }
  const sides = new Map<
    string,
    { node: LayoutNode; at: number; stops: Stop[] }
  >();
  for (const edge of arrows)
    for (const atEnd of [false, true]) {
      const node = byID.get(atEnd ? edge.end : edge.start) as LayoutNode;
      const bend = edge.points?.at(atEnd ? -1 : 0) ?? node;
      const side = along(bend) > along(node) ? 1 : -1;
      const rank = rankAt(along(node));
      const key = `${side} ${node.id}`;
      const known = sides.get(key) ?? {
        node,
        at: rank.at + side * rank.half,
        stops: [],
      };
      sides.set(key, known);
      const inGroup = boxAcross(edge, atEnd, side);
      const want = inGroup === null ? across(bend) : across(node) + inGroup;
      known.stops.push({ edge, atEnd, want });
    }
  const starts = new Map<LayoutEdge, Point>();
  const ends = new Map<LayoutEdge, Point>();
  for (const { node, at, stops } of sides.values()) {
    const reach = Math.max(breadth(node) * 0.4, breadth(node) / 2 - 16);
    const room = Math.min(
      lineRoom,
      (2 * reach) / Math.max(stops.length - 1, 1),
    );
    stops.sort((a, b) => a.want - b.want);
    let least = across(node) - reach;
    stops.forEach(({ edge, atEnd, want }, index) => {
      const most = across(node) + reach - room * (stops.length - 1 - index);
      const place = Math.min(Math.max(want, least), most);
      least = place + room;
      (atEnd ? ends : starts).set(edge, point(place, at));
    });
  }
  for (const edge of arrows) {
    const [start, end] = [starts.get(edge), ends.get(edge)] as [Point, Point];
    const way = along(end) > along(start) ? 1 : -1;
    const passed = (edge.points ?? []).flatMap((bend) => {
      const { at, half } = rankAt(along(bend));
      return half === 0
        ? []
        : [-way, way].map((side) => point(across(bend), at + side * half));
    });
    edge.points = [start, ...passed, end];
  }
}

// Gives every box, group and arrow its place, in one set of coordinates.
export function arrange(data: LayoutData, arrangeLevel: ArrangeLevel) {
  const { byID, groupsOf, holds } = family(data.nodes);
  // The arrows of each level, under the group they stand in, with the two
  // boxes of that level that hold their ends.
  interface LevelArrow {
    edge: LayoutEdge;
    start: string;
    end: string;
  }
  const levels = new Map<LayoutNode | null, LevelArrow[]>();
  for (const edge of data.edges) {
    const [from, to] = [byID.get(edge.start), byID.get(edge.end)];
    if (!from || !to) continue;
    // An arrow between a group and what it holds stands in no level: it runs
    // from the one to the other's side.
    if (holds(from, to) || holds(to, from)) continue;
    const common = groupsOf(from).find((group) => holds(group, to)) ?? null;
    const standsIn = (node: LayoutNode) =>
      [node, ...groupsOf(node)].find(
        (item) => (groupsOf(item)[0] ?? null) === common,
      ) ?? node;
    const level = levels.get(common) ?? [];
    levels.set(common, level);
    level.push({ edge, start: standsIn(from).id, end: standsIn(to).id });
  }
  const directionOf = (group: LayoutNode | null): string =>
    (group
      ? [group, ...groupsOf(group)].find((item) => item.dir)?.dir
      : undefined) ??
    data.direction ??
    "TB";

  const order = new Map<LayoutNode, number>();
  data.nodes.forEach((box, index) => {
    if (box.isGroup) return;
    for (const node of [box, ...groupsOf(box)])
      if (!order.has(node)) order.set(node, index);
  });
  const firstBox = (node: LayoutNode) => order.get(node) ?? data.nodes.length;

  // Arranges what stands in a group (null for the drawing itself) around its
  // own origin and returns the room it takes.
  const arrangeIn = (group: LayoutNode | null): Rect | null => {
    // In the order of the text, which a group takes from its first box: dagre
    // turns an arrow around where arrows run in a circle, and then the one that
    // leads back to what the text names first.
    const members = data.nodes
      .filter((node) => (groupsOf(node)[0] ?? null) === group)
      .sort((a, b) => firstBox(a) - firstBox(b));
    if (members.length === 0) return null;
    const level: LayoutData = {
      ...data,
      direction: directionOf(group),
      nodes: [],
      edges: [],
    };
    const inner = new Map<LayoutNode, { dx: number; dy: number }>();
    for (const member of members) {
      if (member.isGroup) {
        const room = arrangeIn(member);
        const { side, top, least } = groupRoom(member);
        const width = room ? room.r - room.l : 0;
        const height = room ? room.b - room.t : 0;
        member.width = Math.max(width + 2 * side, least);
        member.height = height + top + side;
        if (room)
          inner.set(member, {
            dx: -(room.l + room.r) / 2,
            dy: -member.height / 2 + top - room.t,
          });
      }
      const { id, width, height } = member;
      level.nodes.push({ id, x: 0, y: 0, width, height });
    }
    const arrows = levels.get(group) ?? [];
    arrows.forEach(({ edge, start, end }, index) => {
      // Without the points of an earlier arrangement, and under an ID that no
      // other arrow of the level has.
      const { points: _points, ...rest } = edge;
      level.edges.push({ ...rest, id: `${index}`, start, end });
    });
    arrangeLevel(level);
    const sideways = sidewaysIn(level.direction);
    leadThroughRanks(level, ({ id }, atEnd, side) => {
      const { edge, start, end } = arrows[Number(id)] as LevelArrow;
      const [member, node] = (
        atEnd ? [end, edge.end] : [start, edge.start]
      ).map((name) => byID.get(name)) as [LayoutNode, LayoutNode];
      const by = inner.get(member);
      if (!by || node === member) return null;
      const far = side * (member.width + member.height);
      const out = {
        x: node.x + (sideways ? far : 0),
        y: node.y + (sideways ? 0 : far),
      };
      const isOpen = data.nodes.every(
        (other) =>
          other.isGroup ||
          other === node ||
          !holds(member, other) ||
          !enters(middleOf(node), out, grown(rectOf(other), nameRoom)),
      );
      if (!isOpen) return null;
      return sideways ? node.y + by.dy : node.x + by.dx;
    });
    const placed = new Map(level.nodes.map((node) => [node.id, node]));
    const taken: Rect[] = [];
    for (const member of members) {
      const spot = placed.get(member.id);
      if (!spot) continue;
      taken.push(rectOf(spot));
      Object.assign(member, { x: spot.x, y: spot.y });
      const by = inner.get(member);
      if (by) shift(member, member.x + by.dx, member.y + by.dy);
    }
    for (const bent of level.edges) {
      const arrow = arrows[Number(bent.id)];
      if (!arrow) continue;
      const line = (bent.points ?? []).map(({ x, y }) => ({ x, y }));
      for (const { x, y } of line) taken.push({ l: x, r: x, t: y, b: y });
      // An end inside a group of this level is still to be reached.
      const [from, to] = [arrow.edge.start, arrow.edge.end];
      if (arrow.start === from)
        line.unshift(outline(byID.get(from) as LayoutNode, line[0] as Point));
      if (arrow.end === to)
        line.push(outline(byID.get(to) as LayoutNode, line.at(-1) as Point));
      arrow.edge.points = line;
      if (!arrow.edge.label || bent.x === undefined || bent.y === undefined)
        continue;
      const { width = 0, height = 0 } = arrow.edge;
      Object.assign(arrow.edge, { x: bent.x, y: bent.y });
      taken.push(rectOf({ id: "", x: bent.x, y: bent.y, width, height }));
    }
    return taken.length > 0 ? around(taken) : null;
  };
  // Moves everything a group holds, its arrows too.
  const shift = (group: LayoutNode, dx: number, dy: number) => {
    const moveEdges = (of: LayoutNode) => {
      for (const { edge } of levels.get(of) ?? []) moveLine(edge, dx, dy);
    };
    moveEdges(group);
    for (const node of data.nodes) {
      if (!holds(group, node)) continue;
      Object.assign(node, { x: node.x + dx, y: node.y + dy });
      if (node.isGroup) moveEdges(node);
    }
  };
  arrangeIn(null);
}

// Distance between arrows bent apart, in drawing units.
const bendSpacing = 28;

// Hand placement: each box named in `positions` moves so that its centre is at
// the given point, and each group around it is redrawn around its boxes with
// its own padding. No other box moves. An arrow that touches a moved box runs
// straight between its ends, with arrows between the same two boxes bent
// apart.
export function placeNodes(
  data: LayoutData,
  positions: readonly Position[],
): void {
  const { byID, groupsOf } = family(data.nodes);
  const before = new Map(data.nodes.map((node) => [node, rectOf(node)]));
  const moved = new Set<LayoutNode>();
  for (const position of positions) {
    const node = byID.get(position.box);
    // A name that is not a box of the drawing is kept and ignored.
    if (!node || node.isGroup) continue;
    Object.assign(node, { x: position.x, y: position.y });
    moved.add(node);
  }
  if (moved.size === 0) return;
  const groups = data.nodes
    .filter((node) => node.isGroup)
    .sort((a, b) => groupsOf(b).length - groupsOf(a).length);
  for (const group of groups) {
    const children = data.nodes.filter((node) => groupsOf(node)[0] === group);
    if (!children.some((child) => moved.has(child))) continue;
    const outer = before.get(group) as Rect;
    const inner = around(children.map((child) => before.get(child) as Rect));
    const now = around(children.map(rectOf));
    const next = {
      l: now.l - (inner.l - outer.l),
      r: now.r + (outer.r - inner.r),
      t: now.t - (inner.t - outer.t),
      b: now.b + (outer.b - inner.b),
    };
    Object.assign(group, {
      x: (next.l + next.r) / 2,
      y: (next.t + next.b) / 2,
      width: next.r - next.l,
      height: next.b - next.t,
    });
    moved.add(group);
  }
  const pairs = new Map<string, LayoutEdge[]>();
  for (const edge of data.edges) {
    const [from, to] = [byID.get(edge.start), byID.get(edge.end)];
    if (!from || !to || !(moved.has(from) || moved.has(to))) continue;
    if (from === to) {
      const [was, is] = [before.get(from) as Rect, rectOf(from)];
      moveLine(edge, is.r - was.r, is.b - was.b);
      continue;
    }
    const key = [edge.start, edge.end].sort().join("\u0000");
    pairs.set(key, [...(pairs.get(key) ?? []), edge]);
  }
  for (const edges of pairs.values())
    edges.forEach((edge, index) => {
      const a = byID.get(edge.start) as LayoutNode;
      const b = byID.get(edge.end) as LayoutNode;
      const length = distance(a, b) || 1;
      // Signed by a fixed order of the two names, so arrows in opposite
      // directions bend to opposite sides.
      const flip = edge.start < edge.end ? 1 : -1;
      const offset = (index - (edges.length - 1) / 2) * bendSpacing * flip;
      const middle = {
        x: (a.x + b.x) / 2 - ((b.y - a.y) / length) * offset,
        y: (a.y + b.y) / 2 + ((b.x - a.x) / length) * offset,
      };
      edge.points = [middle];
      // The arrow's label sits on its middle point.
      Object.assign(edge, middle);
    });
}

// The Mermaid layout loader that the hosts register. The positions are read
// when a drawing starts; the host sets them before each diagram it draws.
export function slideLayoutLoader(
  parts: MermaidLayoutParts,
  currentPositions: () => readonly Position[] = () => [],
) {
  const arrangeLevel = dagreLevel(parts);
  const render = parts.createCommonLayoutRenderer({
    runLayoutCore: (data: LayoutData) => {
      arrange(data, arrangeLevel);
      placeNodes(data, currentPositions());
      routeArrows(data);
    },
    paintOptions: {
      // A group is painted before what stands in it.
      getNodes: ({ nodes }: LayoutData) => {
        const { groupsOf } = family(nodes);
        return [...nodes].sort(
          (a, b) => groupsOf(a).length - groupsOf(b).length,
        );
      },
      // The lines already end at the outlines of their boxes.
      skipIntersect: true,
    },
  });
  return { name: slideLayoutName, loader: async () => ({ render }) };
}
