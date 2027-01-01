// Leads the arrows that dagre cannot (Report Composition REQ-RC-115a): to a box
// inside a group, from a group to what it holds, and around the boxes that the
// analyst placed. A line that runs clear stays as it is.

import {
  along,
  distance,
  enters,
  grown,
  inside,
  lengthOf,
  type Obstacle,
  overlap,
  type Point,
  type Rect,
  wayAround,
} from "./arrow-routes.ts";
import {
  family,
  type LayoutData,
  type LayoutEdge,
  type LayoutNode,
  middleOf,
  nameRect,
  nameRoom,
  outline,
  rectOf,
} from "./layout-data.ts";

// The ways out of a box: right, down, left and up.
const ways: readonly Point[] = [
  { x: 1, y: 0 },
  { x: 0, y: 1 },
  { x: -1, y: 0 },
  { x: 0, y: -1 },
];
// Where on a side a line may start, from its middle and as a share of it.
const sideShares = [0, -0.25, 0.25, -0.45, 0.45];
const beside = (node: LayoutNode, out: Point, by: number, over: number) => ({
  x: node.x + out.x * (node.width / 2 + by) + Math.abs(out.y) * over,
  y: node.y + out.y * (node.height / 2 + by) + Math.abs(out.x) * over,
});
// An arrow from a box to itself on one side of it.
const loopReach = 26;
function loopLine(
  node: LayoutNode,
  out: Point,
  depth: number,
  share: number,
): Point[] {
  const side = out.x === 0 ? node.width : node.height;
  const over = Math.min(12, side * 0.4);
  const [start, end] = [share * side - over, share * side + over];
  const [first, last] = [start, end].map((at) =>
    beside(node, out, depth, at),
  ) as [Point, Point];
  return [
    outline(node, first, beside(node, out, 0, start)),
    first,
    last,
    outline(node, last, beside(node, out, 0, end)),
  ];
}

// Room between a line and a box it is led around, and a name or label.
const boxRoom = 10;
// An arrow shorter than this shows a head and no line.
const leastLine = 14;

// Keeps every line that runs clear from the side of its one box to the side of
// its other, as dagre's do, and leads the others around the boxes that are not
// their ends, and where there is a way, around the names and labels.
export function routeArrows(data: LayoutData) {
  const { byID, holds } = family(data.nodes);
  // A box placed over a group is drawn inside it as a box of that group is.
  const surrounds = (group: LayoutNode, node: LayoutNode) =>
    holds(group, node) ||
    (group.isGroup === true &&
      !holds(node, group) &&
      inside(middleOf(node), rectOf(group)) &&
      group.width * group.height > node.width * node.height);
  const boxes = data.nodes.filter((node) => !node.isGroup);
  const names = data.nodes
    .filter((node) => node.isGroup)
    .map(nameRect)
    .filter((rect): rect is Rect => rect !== null)
    .map((rect): Obstacle => ({ rect, room: nameRoom }));
  // The boxes, and after them the labels that have their place.
  const taken: Rect[] = boxes.map(rectOf);
  const way = (
    p: Point,
    q: Point,
    others: readonly LayoutNode[],
    walls: readonly Obstacle[] = [],
  ) => {
    const solid = others.map(
      (node): Obstacle => ({ rect: rectOf(node), room: boxRoom }),
    );
    const labels = taken
      .slice(boxes.length)
      .map((rect): Obstacle => ({ rect, room: nameRoom }));
    return (
      wayAround(p, q, [...solid, ...walls, ...names, ...labels]) ??
      wayAround(p, q, [...solid, ...walls]) ??
      wayAround(p, q, solid)
    );
  };
  const detours = new Map<string, number>();
  const draw = (edge: LayoutEdge, line: readonly Point[]) => {
    settleLabel(edge, line, taken);
    edge.points = drawable(line);
  };
  const open: [LayoutEdge, LayoutNode, LayoutNode, LayoutNode[]][] = [];
  for (const edge of data.edges) {
    const [from, to] = [byID.get(edge.start), byID.get(edge.end)];
    // Mermaid would swing a curve away from the points.
    edge.curve = "rounded";
    if (!from || !to) continue;
    const others = boxes.filter((box) => box !== from && box !== to);
    const line = edge.points ?? [];
    if (isWhole(from, to, line) && isClear(line, others)) draw(edge, line);
    else open.push([edge, from, to, others]);
  }
  for (const [edge, from, to, others] of open) {
    if (from === to) {
      // Only a box placed beside it can be in the way: another side then.
      const free = [loopReach, leastLine]
        .flatMap((depth) =>
          ways.flatMap((out) =>
            sideShares.map((share) => loopLine(from, out, depth, share)),
          ),
        )
        .find((loop) => isClear(loop, others));
      draw(edge, free ?? edge.points ?? []);
      continue;
    }
    const own = surrounds(from, to) || surrounds(to, from);
    let line = own
      ? ownGroupLine(from, to, surrounds, others, way)
      : freeLine(from, to, edge.points ?? [], taken, others, way);
    if (!own && !(isSeen(from, to, line) && isClear(line, others))) {
      const pair = [edge.start, edge.end].sort().join("\u0000");
      const before = detours.get(pair) ?? 0;
      detours.set(pair, before + 1);
      line = detour(from, to, others, way, before) ?? line;
    }
    draw(edge, line);
  }
}

// The points as Mermaid can draw them: none twice in a row, and at least one
// between the ends, without which it would put the label elsewhere.
function drawable(line: readonly Point[]): Point[] {
  const points = line.filter(
    (point, index) =>
      index === 0 || distance(point, line[index - 1] as Point) > 0.01,
  );
  const [start, end] = [points[0], points.at(-1)] as [Point, Point];
  return points.length > 2
    ? points
    : [start, { x: (start.x + end.x) / 2, y: (start.y + end.y) / 2 }, end];
}

type Way = (
  p: Point,
  q: Point,
  others: readonly LayoutNode[],
  walls?: readonly Obstacle[],
) => Point[] | null;

// A line between two boxes or groups, neither of which holds the other. Of its
// bends, those that lie in a box or too near to pass it with room, or on
// another arrow's label, are left out.
function freeLine(
  from: LayoutNode,
  to: LayoutNode,
  bends: readonly Point[],
  taken: readonly Rect[],
  others: readonly LayoutNode[],
  way: Way,
): Point[] {
  const ends = [from, to];
  const full = [
    ...taken,
    ...others.map((node) => grown(rectOf(node), boxRoom)),
    ...ends.map(rectOf),
  ];
  const kept = bends.filter((bend) => !full.some((rect) => inside(bend, rect)));
  // An arrow stays outside a group that is its end, and passes its other end
  // only where it starts or stops.
  const stops = [middleOf(from), ...kept, middleOf(to)];
  if (from.isGroup) stops[0] = outline(from, stops[1] as Point);
  if (to.isGroup) stops[stops.length - 1] = outline(to, stops.at(-2) as Point);
  const line: Point[] = [stops[0] as Point];
  for (let index = 1; index < stops.length; index += 1) {
    const [p, q] = [stops[index - 1], stops[index]] as [Point, Point];
    const walls = ends
      .filter(
        (end, which) =>
          end.isGroup || (which === 0 ? index > 1 : index < stops.length - 1),
      )
      .map((end): Obstacle => ({ rect: rectOf(end), room: 2 }));
    line.push(...(way(p, q, others, walls) ?? []), q);
  }
  return trimmed(from, to, line);
}

// Ends a line at the outlines of its boxes instead of their centres, and
// leaves out what it does inside them.
function trimmed(from: LayoutNode, to: LayoutNode, line: Point[]): Point[] {
  const ended = [...line];
  if (!from.isGroup) {
    while (ended.length > 2 && inside(ended[1] as Point, rectOf(from)))
      ended.splice(1, 1);
    ended[0] = outline(from, ended[1] as Point);
  }
  if (!to.isGroup) {
    while (ended.length > 2 && inside(ended.at(-2) as Point, rectOf(to)))
      ended.splice(-2, 1);
    ended[ended.length - 1] = outline(to, ended.at(-2) as Point);
  }
  return ended;
}

// Whether a line runs from the side of its one box to the side of its other.
const isWhole = (from: LayoutNode, to: LayoutNode, line: readonly Point[]) =>
  line.length > 1 &&
  inside(line[0] as Point, grown(rectOf(from), 1)) &&
  inside(line.at(-1) as Point, grown(rectOf(to), 1));
// Whether a line runs behind none of the boxes.
const isClear = (line: readonly Point[], boxes: readonly LayoutNode[]) =>
  !boxes.some((box) =>
    line.some(
      (point, index) =>
        index > 0 && enters(line[index - 1] as Point, point, rectOf(box)),
    ),
  );
// Whether a line shows between two boxes that stand close to each other or lie
// on each other.
const isSeen = (from: LayoutNode, to: LayoutNode, line: readonly Point[]) =>
  lengthOf(line) >= leastLine &&
  !inside(line[0] as Point, rectOf(to)) &&
  !inside(line.at(-1) as Point, rectOf(from));

// A line from a side of the one box that lies free to one of the other: the
// shortest, or the next ones for further arrows between the same two.
function detour(
  from: LayoutNode,
  to: LayoutNode,
  others: readonly LayoutNode[],
  way: Way,
  before: number,
): Point[] | null {
  const exits = (node: LayoutNode, other: LayoutNode) =>
    ways.flatMap((out) =>
      sideShares.flatMap((share) => {
        const over = share * (out.x === 0 ? node.width : node.height);
        const end = beside(node, out, leastLine, over);
        const side = outline(node, end, beside(node, out, 0, over));
        return isClear([side, end], [...others, other]) ? [{ side, end }] : [];
      }),
    );
  const walls = [from, to].map((end) => ({ rect: rectOf(end), room: 2 }));
  const starts = exits(from, to);
  const lines = exits(to, from).flatMap((stop) =>
    starts.flatMap((start) => {
      const between = way(start.end, stop.end, others, walls);
      return between
        ? [[start.side, start.end, ...between, stop.end, stop.side]]
        : [];
    }),
  );
  lines.sort((a, b) => lengthOf(a) - lengthOf(b));
  return lines[before % Math.max(lines.length, 1)] ?? null;
}

// An arrow between a group and a box or group inside it: from the inner one to
// the nearest place on the group's side that a line can reach.
function ownGroupLine(
  from: LayoutNode,
  to: LayoutNode,
  surrounds: (group: LayoutNode, node: LayoutNode) => boolean,
  others: readonly LayoutNode[],
  way: Way,
): Point[] {
  const outward = surrounds(to, from);
  const [inner, group] = outward ? [from, to] : [to, from];
  const wall = rectOf(group);
  const self = rectOf(inner);
  let best: { line: Point[]; length: number } | null = null;
  for (const share of sideShares) {
    const x = inner.x + inner.width * share;
    const y = inner.y + inner.height * share;
    for (const end of [
      { x: wall.r, y },
      { x: wall.l, y },
      { x, y: wall.b },
      { x, y: wall.t },
    ]) {
      const start = {
        x: end.x === x ? x : Math.min(Math.max(end.x, self.l), self.r),
        y: end.y === y ? y : Math.min(Math.max(end.y, self.t), self.b),
      };
      const corners = way(start, end, others);
      if (!corners) continue;
      const line = [start, ...corners, end];
      const length = lengthOf(line);
      if (!isClear(line, others)) continue;
      if (length >= leastLine && (!best || length < best.length - 1))
        best = { line, length };
    }
  }
  const line = best?.line ?? [
    middleOf(inner),
    { x: wall.r, y: middleOf(inner).y },
  ];
  return outward ? line : line.reverse();
}

// An arrow's label keeps its place while no box and no other label is there.
// Otherwise it goes to the free place nearest to the line's middle, on the line
// if there is one.
function settleLabel(edge: LayoutEdge, line: readonly Point[], taken: Rect[]) {
  if (!edge.label) return;
  const { width = 0, height = 0 } = edge;
  const rectAt = ({ x, y }: Point) => rectOf({ id: "", x, y, width, height });
  const spot = labelSpots(edge, line).find(
    (place) => !taken.some((rect) => overlap(rectAt(place), rect)),
  );
  const place = spot ?? along(line, lengthOf(line) / 2);
  Object.assign(edge, place);
  taken.push(rectAt(place));
}

function labelSpots({ x, y }: LayoutEdge, line: readonly Point[]): Point[] {
  const half = lengthOf(line) / 2;
  const middle = along(line, half);
  const spots: Point[] = [];
  if (x !== undefined && y !== undefined) {
    const near = { l: x - 1, r: x + 1, t: y - 1, b: y + 1 };
    const onLine = line.some(
      (point, index) =>
        index > 0 && enters(line[index - 1] as Point, point, near),
    );
    // A label beside its line belongs to an arrow from a box to itself.
    if (onLine || distance(line[0] as Point, line.at(-1) as Point) < half)
      spots.push({ x, y });
  }
  for (let off = 0; off < half; off += 4)
    spots.push(along(line, half - off), along(line, half + off));
  for (let off = 4; off <= 400; off += 4)
    for (let turn = 0; turn < 24; turn += 1) {
      const angle = (turn * Math.PI) / 12;
      spots.push({
        x: middle.x + off * Math.cos(angle),
        y: middle.y + off * Math.sin(angle),
      });
    }
  return spots;
}
