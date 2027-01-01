// Lines around boxes (Report Composition REQ-RC-115a). Points, rectangles and
// the shortest way between two points that enters none of the rectangles in
// between. Only geometry: layout-lines.ts decides which line goes where.

export interface Point {
  x: number;
  y: number;
}
export interface Rect {
  l: number;
  r: number;
  t: number;
  b: number;
}

export const distance = (p: Point, q: Point) =>
  Math.hypot(p.x - q.x, p.y - q.y);

export const grown = (rect: Rect, by: number): Rect => ({
  l: rect.l - by,
  r: rect.r + by,
  t: rect.t - by,
  b: rect.b + by,
});

export const inside = ({ x, y }: Point, { l, r, t, b }: Rect) =>
  x > l && x < r && y > t && y < b;

export const overlap = (a: Rect, b: Rect) =>
  a.l < b.r && b.l < a.r && a.t < b.b && b.t < a.b;

// The part of the line from p to q inside the rectangle, as two fractions of
// its length; null when it only touches a side or stays outside.
function within(p: Point, q: Point, rect: Rect): [number, number] | null {
  let from = 0;
  let to = 1;
  for (const [step, low, high] of [
    [q.x - p.x, rect.l - p.x, rect.r - p.x],
    [q.y - p.y, rect.t - p.y, rect.b - p.y],
  ] as const) {
    if (Math.abs(step) < 1e-9) {
      if (low >= -1e-6 || high <= 1e-6) return null;
      continue;
    }
    from = Math.max(from, Math.min(low / step, high / step));
    to = Math.min(to, Math.max(low / step, high / step));
  }
  return to - from > 1e-6 ? [from, to] : null;
}

export const enters = (p: Point, q: Point, rect: Rect) =>
  within(p, q, rect) !== null;

// Where a line that starts inside the rectangle and ends at q leaves it.
export function leaves(p: Point, q: Point, rect: Rect): Point {
  const [, to] = within(p, q, rect) ?? [0, 0];
  return { x: p.x + (q.x - p.x) * to, y: p.y + (q.y - p.y) * to };
}

// What a line must not enter, and the room it keeps from it where there is
// that much.
export interface Obstacle {
  readonly rect: Rect;
  readonly room: number;
}

// The corners of the shortest way from p to q around the obstacles, without p
// and q themselves: none when the straight line is clear, null when there is
// no way. Each bend counts as some more length, so that a way with fewer bends
// wins over one that is hardly shorter. An obstacle that p or q stands close
// to gives up its room, and one that holds p or q is not in the way at all.
const bendCost = 12;
export function wayAround(
  p: Point,
  q: Point,
  obstacles: readonly Obstacle[],
): Point[] | null {
  const rects: Rect[] = [];
  for (const { rect, room } of obstacles)
    for (const by of [room, 5, 2, 0]) {
      if (by > room) continue;
      const kept = grown(rect, by);
      if (inside(p, kept) || inside(q, kept)) continue;
      rects.push(kept);
      break;
    }
  // Only what a way has run into is led around, so a drawing of many boxes
  // costs no more than the few that stand in between. What is found around
  // those, and clear of all the others, is the shortest way around them all.
  const met = new Set<Rect>();
  for (;;) {
    const way = shortestAround(p, q, [...met]);
    if (!way) return null;
    const line = [p, ...way, q];
    const before = met.size;
    for (const rect of rects)
      if (
        !met.has(rect) &&
        line.some(
          (point, index) =>
            index > 0 && enters(line[index - 1] as Point, point, rect),
        )
      )
        met.add(rect);
    if (met.size === before) return way;
  }
}

function shortestAround(
  p: Point,
  q: Point,
  rects: readonly Rect[],
): Point[] | null {
  const clear = (a: Point, b: Point) =>
    !rects.some((rect) => enters(a, b, rect));
  if (clear(p, q)) return [];
  const corners = rects
    .flatMap(({ l, r, t, b }) => [
      { x: l, y: t },
      { x: r, y: t },
      { x: l, y: b },
      { x: r, y: b },
    ])
    .filter((corner) => !rects.some((rect) => inside(corner, rect)));
  interface Stop {
    at: Point;
    so: number;
    left: number;
    by: Stop | null;
    done: boolean;
  }
  const stops = [p, q, ...corners].map(
    (at): Stop => ({
      at,
      so: Number.POSITIVE_INFINITY,
      left: distance(at, q),
      by: null,
      done: false,
    }),
  );
  const [start, end] = stops as [Stop, Stop];
  start.so = 0;
  while (!end.done) {
    let next: Stop | null = null;
    for (const stop of stops)
      if (!stop.done && (!next || stop.so + stop.left < next.so + next.left))
        next = stop;
    if (!next || next.so === Number.POSITIVE_INFINITY) return null;
    next.done = true;
    for (const stop of stops) {
      if (stop.done) continue;
      const so =
        next.so + distance(next.at, stop.at) + (stop === end ? 0 : bendCost);
      if (so < stop.so && clear(next.at, stop.at)) {
        stop.so = so;
        stop.by = next;
      }
    }
  }
  const way: Point[] = [];
  for (let stop = end.by; stop && stop !== start; stop = stop.by)
    way.unshift(stop.at);
  return way;
}

export const lengthOf = (line: readonly Point[]) =>
  line.reduce(
    (sum, point, index) => sum + distance(line[index - 1] ?? point, point),
    0,
  );

// The point that far along the line.
export function along(line: readonly Point[], length: number): Point {
  let left = length;
  for (let index = 1; index < line.length; index += 1) {
    const [p, q] = [line[index - 1], line[index]] as [Point, Point];
    const step = distance(p, q);
    if (left <= step && step > 0)
      return {
        x: p.x + ((q.x - p.x) * left) / step,
        y: p.y + ((q.y - p.y) * left) / step,
      };
    left -= step;
  }
  return line.at(-1) as Point;
}
