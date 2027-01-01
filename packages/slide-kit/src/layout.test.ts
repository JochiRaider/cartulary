import { describe, expect, it } from "vitest";

import { enters, inside, type Point, type Rect } from "./arrow-routes.ts";
import { type ArrangeLevel, arrange, placeNodes } from "./layout.ts";
import type { LayoutData, LayoutEdge, LayoutNode } from "./layout-data.ts";
import { routeArrows } from "./layout-lines.ts";

const rect = ({ x, y, width, height }: LayoutNode): Rect => ({
  l: x - width / 2,
  r: x + width / 2,
  t: y - height / 2,
  b: y + height / 2,
});

// Stands in for dagre, which needs Mermaid's build and a browser: rows of
// three boxes, an arrow from a box to itself beside the box, and other arrows
// with one bend, which may well lie behind a box.
const rows: ArrangeLevel = ({ nodes, edges }) => {
  let top = 0;
  for (let first = 0; first < nodes.length; first += 3) {
    const row = nodes.slice(first, first + 3);
    const height = Math.max(...row.map((node) => node.height));
    let left = 0;
    for (const node of row) {
      node.x = left + node.width / 2;
      node.y = top + height / 2;
      left += node.width + 50;
    }
    top += height + 50;
  }
  for (const edge of edges) {
    const [from, to] = [edge.start, edge.end].map((id) =>
      nodes.find((node) => node.id === id),
    ) as [LayoutNode, LayoutNode];
    if (from === to) {
      const side = from.x + from.width / 2;
      edge.points = [
        { x: side, y: from.y - 10 },
        { x: side + 20, y: from.y - 10 },
        { x: side + 20, y: from.y + 10 },
        { x: side, y: from.y + 10 },
      ];
      Object.assign(edge, { x: side + 20, y: from.y });
      continue;
    }
    const middle = { x: (from.x + to.x) / 2, y: (from.y + to.y) / 2 + 20 };
    edge.points = [{ x: from.x, y: from.y }, middle, { x: to.x, y: to.y }];
    Object.assign(edge, middle);
  }
};

// The same with dagre's promise kept: one box to a rank, a rank for the labels
// between two, and a bend in each rank that an arrow passes, beside the boxes.
const column: ArrangeLevel = ({ nodes, edges }) => {
  let top = 0;
  for (const node of nodes) {
    node.x = 0;
    node.y = top + node.height / 2;
    top += node.height + 60;
  }
  edges.forEach((edge, index) => {
    const [first, last] = [edge.start, edge.end].map((id) =>
      nodes.findIndex((node) => node.id === id),
    ) as [number, number];
    const x = 150 + 50 * index;
    const passed = nodes.slice(first, last + 1).flatMap((node) => [
      { x, y: node.y },
      { x, y: node.y + node.height / 2 + 30 },
    ]);
    edge.points = passed.slice(0, -1);
    if (edge.label) Object.assign(edge, edge.points[1]);
  });
};

const box = (id: string, parentId?: string): LayoutNode => ({
  id,
  x: 0,
  y: 0,
  width: 80,
  height: 40,
  ...(parentId ? { parentId } : {}),
});
const group = (id: string, name: number, parentId?: string): LayoutNode => ({
  ...box(id, parentId),
  isGroup: true,
  padding: 8,
  labelBBox: { width: name, height: name > 0 ? 20 : 0 },
});

// What the analyst sees wrong with a drawing (Report Composition REQ-RC-115a).
function faults({ nodes, edges }: LayoutData): string[] {
  const byID = new Map(nodes.map((node) => [node.id, node]));
  const boxes = nodes.filter((node) => !node.isGroup);
  return edges.flatMap((edge) => {
    const name = `${edge.start} to ${edge.end}`;
    const line = edge.points ?? [];
    const found: string[] = [];
    if (line.some(({ x, y }) => !Number.isFinite(x + y)) || line.length < 3)
      return [`${name} has no line`];
    let length = 0;
    line.forEach((point, index) => {
      const before = line[index - 1];
      if (!before) return;
      length += Math.hypot(point.x - before.x, point.y - before.y);
      for (const other of boxes)
        if (
          other.id !== edge.start &&
          other.id !== edge.end &&
          enters(before, point, rect(other))
        )
          found.push(`${name} runs behind ${other.id}`);
    });
    if (length < 10) found.push(`${name} is ${length} long`);
    for (const [id, end] of [
      [edge.start, line[0]],
      [edge.end, line.at(-1)],
    ] as [string, Point][]) {
      const { l, r, t, b } = rect(byID.get(id) as LayoutNode);
      const off = Math.min(
        Math.abs(end.x - l),
        Math.abs(end.x - r),
        Math.abs(end.y - t),
        Math.abs(end.y - b),
      );
      if (off > 0.01) found.push(`${name} ends away from the side of ${id}`);
    }
    return found;
  });
}

const meets = ({ points = [] }: LayoutEdge, area: Rect) =>
  points.some(
    (point, index) =>
      index > 0 && enters(points[index - 1] as Point, point, area),
  );

// Drawings of many shapes, the same ones in every run.
function drawing(seed: number): LayoutData {
  let state = seed;
  const upTo = (limit: number) => {
    state = (Math.imul(state, 1103515245) + 12345) & 0x7fffffff;
    return (state >>> 8) % limit;
  };
  const groups = [
    group("G0", 60),
    group("G1", 300),
    group("G2", 0, "G0"),
    group("G3", 40, "G2"),
  ].slice(0, upTo(5));
  const count = 4 + upTo(14);
  const boxes = Array.from({ length: count }, (_, index) => {
    const parent = groups[upTo(groups.length + 2)];
    return { ...box(`N${index}`, parent?.id), width: 50 + upTo(120) };
  });
  const names = [...boxes, ...groups].map((node) => node.id);
  const edges = Array.from({ length: count + upTo(count) }, () => ({
    start: names[upTo(names.length)] as string,
    end: names[upTo(names.length)] as string,
    ...(upTo(3) === 0 ? { label: "step", width: 40, height: 20 } : {}),
  }));
  // A group around a box is an end of its own; what an empty group shows is
  // Mermaid's.
  const filled = (id: string) =>
    !groups.some((item) => item.id === id) ||
    boxes.some((item) => item.parentId === id);
  return {
    direction: ["TB", "LR", "BT", "RL"][upTo(4)] ?? "TB",
    nodes: [...groups, ...boxes],
    edges: edges.filter(({ start, end }) => filled(start) && filled(end)),
  };
}

describe("slide kit layout", () => {
  it("arranges each group on its own in its own direction, with room for its name, and places it among its neighbors as one box", () => {
    const directions: string[] = [];
    const data: LayoutData = {
      direction: "LR",
      nodes: [
        { ...group("inner", 300, "outer"), dir: "TB" },
        group("outer", 40),
        box("A", "inner"),
        box("B", "inner"),
        box("C", "outer"),
        box("D"),
      ],
      edges: [
        { start: "A", end: "B" },
        { start: "B", end: "C" },
        { start: "D", end: "A" },
      ],
    };
    const levels: string[] = [];
    arrange(data, (level) => {
      directions.push(level.direction ?? "");
      levels.push(
        `${level.nodes.map((node) => node.id).join(" ")}: ${level.edges
          .map((edge) => `${edge.start}>${edge.end}`)
          .join(" ")}`,
      );
      rows(level);
    });
    // The arrow from D to A is an arrow between D and the outer group where
    // both stand, and what the text names first comes first.
    expect(levels).toEqual([
      "A B: A>B",
      "inner C: inner>C",
      "outer D: D>outer",
    ]);
    expect(directions).toEqual(["TB", "LR", "LR"]);
    const at = (id: string) =>
      rect(data.nodes.find((node) => node.id === id) as LayoutNode);
    const holds = (around: Rect, item: Rect) =>
      item.l >= around.l &&
      item.r <= around.r &&
      item.t >= around.t + 20 &&
      item.b <= around.b;
    // Every box stands under the name of the group around it.
    expect(holds(at("inner"), at("A"))).toBe(true);
    expect(holds(at("inner"), at("B"))).toBe(true);
    expect(holds(at("outer"), at("inner"))).toBe(true);
    expect(holds(at("outer"), at("C"))).toBe(true);
    // A name wider than the boxes under it widens its group.
    expect(at("inner").r - at("inner").l).toBe(310);
    expect(at("D").l).toBeGreaterThan(at("outer").r);
  });

  it("leads every line around the boxes that are not its ends, from side to side, and repeats exactly", () => {
    for (let seed = 1; seed <= 200; seed += 1) {
      const draw = () => {
        const data = drawing(seed);
        arrange(data, rows);
        routeArrows(data);
        return data;
      };
      const data = draw();
      expect(faults(data), `drawing ${seed}`).toEqual([]);
      expect(JSON.stringify(draw())).toBe(JSON.stringify(data));
    }

    // dagre's own line crosses each rank straight, boxes and labels alike, and
    // turns only between two ranks; it passes a rank that holds nothing as it
    // would any free space. Two lines leave a box apart.
    const led: LayoutData = {
      nodes: [box("A"), { ...box("T"), height: 120 }, box("B")],
      edges: [
        { start: "A", end: "B" },
        { start: "A", end: "T", label: "step", width: 40, height: 20 },
      ],
    };
    arrange(led, column);
    const before = JSON.stringify(led.edges[0]?.points);
    routeArrows(led);
    expect(faults(led)).toEqual([]);
    expect(JSON.stringify(led.edges[0]?.points)).toBe(before);
    expect(led.edges[0]?.points?.slice(1, -1)).toEqual([
      { x: 20, y: 48 },
      { x: 150, y: 60 },
      { x: 150, y: 80 },
      { x: 150, y: 92 },
      { x: 150, y: 228 },
      { x: 32, y: 272 },
    ]);
    expect(led.edges[1]?.points?.[1]).toEqual({ x: 32, y: 48 });
    expect(led.edges[1]).toMatchObject({ x: 200, y: 70 });

    // It enters a group straight across from the box it is for, unless another
    // box of the group stands in the way.
    const entered: LayoutData = {
      nodes: [box("D"), group("G", 40), box("E", "G"), box("F", "G")],
      edges: [
        { start: "D", end: "E" },
        { start: "D", end: "F" },
      ],
    };
    arrange(entered, column);
    expect(entered.edges.map((edge) => edge.points?.at(-1))).toEqual([
      { x: 0, y: 92 },
      { x: 49.6, y: 92 },
    ]);
    routeArrows(entered);
    expect(faults(entered)).toEqual([]);
    // And it goes around the group's name, which stands on the way to E.
    const name = { l: -20, r: 20, t: 100, b: 120 };
    expect(entered.edges.some((edge) => meets(edge, name))).toBe(false);

    // It passes a box that was placed on its way with room, also where one of
    // its bends stands right beside that box.
    const passed: LayoutData = {
      nodes: [{ ...box("A"), y: -150 }, box("C"), { ...box("B"), y: 150 }],
      edges: [
        {
          start: "A",
          end: "B",
          points: [-130, -28, 28, 130].map((y) => ({ x: 0, y })),
        },
      ],
    };
    routeArrows(passed);
    expect(
      meets(passed.edges[0] as LayoutEdge, { l: -49, r: 49, t: -29, b: 29 }),
    ).toBe(false);

    // A line led by hand goes around the label of a line that dagre led, also
    // where it would bend on the label and comes first in the text.
    const labelled: LayoutData = {
      nodes: [
        { ...box("A"), x: -200 },
        { ...box("B"), x: 200 },
        { ...box("C"), y: -100 },
        { ...box("D"), y: 100 },
      ],
      edges: [
        { start: "C", end: "D", points: [{ x: 0, y: 0 }] },
        {
          start: "A",
          end: "B",
          points: [
            { x: -160, y: 0 },
            { x: 0, y: 0 },
            { x: 160, y: 0 },
          ],
          ...{ label: "step", x: 0, y: 0, width: 60, height: 20 },
        },
      ],
    };
    routeArrows(labelled);
    expect(faults(labelled)).toEqual([]);
    const [crossing, across] = labelled.edges as [LayoutEdge, LayoutEdge];
    expect(across).toMatchObject({ x: 0, y: 0 });
    expect(meets(crossing, { l: -30, r: 30, t: -10, b: 10 })).toBe(false);

    // A box beside one stretch of a line changes that stretch and not the
    // arrangement's bends, which keep the lines of a drawing apart.
    const bend = { x: 200, y: -100 };
    const beside: LayoutData = {
      nodes: [
        box("A"),
        { ...box("C"), x: 100, y: -50 },
        { ...box("B"), x: 400 },
      ],
      edges: [{ start: "A", end: "B", points: [{ ...bend }] }],
    };
    routeArrows(beside);
    expect(faults(beside)).toEqual([]);
    expect(beside.edges[0]?.points).toContainEqual(bend);
  });

  it("leads every line around the boxes that the analyst placed, also where they touch and overlap", () => {
    for (let seed = 1; seed <= 200; seed += 1) {
      const data = drawing(seed);
      const boxes = data.nodes.filter((node) => !node.isGroup);
      arrange(data, rows);
      // Three boxes next to or partly on a fourth.
      const [first, second, third, still] = boxes as LayoutNode[] as [
        LayoutNode,
        LayoutNode,
        LayoutNode,
        LayoutNode,
      ];
      placeNodes(data, [
        { box: first.id, x: still.x + still.width / 2 + 20, y: still.y - 25 },
        { box: second.id, x: still.x, y: still.y + 42 },
        { box: third.id, x: still.x - still.width / 2 - 35, y: still.y + 20 },
      ]);
      routeArrows(data);
      const covered = (id: string) => {
        const node = data.nodes.find((item) => item.id === id) as LayoutNode;
        return boxes.some(
          (other) => other.id !== id && inside(node, rect(other)),
        );
      };
      expect(
        faults({
          ...data,
          edges: data.edges.filter(
            ({ start, end }) => !covered(start) && !covered(end),
          ),
        }),
        `drawing ${seed}`,
      ).toEqual([]);
    }
  });

  it("keeps a label off every box and every other label", () => {
    for (let seed = 1; seed <= 200; seed += 1) {
      const data = drawing(seed);
      arrange(data, rows);
      routeArrows(data);
      const taken = data.nodes.filter((node) => !node.isGroup).map(rect);
      for (const { label, x = 0, y = 0, width = 0, height = 0 } of data.edges) {
        if (!label) continue;
        const own = rect({ id: "", x, y, width, height });
        expect(
          taken.filter(
            (other) =>
              own.l < other.r &&
              other.l < own.r &&
              own.t < other.b &&
              other.t < own.b,
          ),
          `drawing ${seed}`,
        ).toEqual([]);
        taken.push(own);
      }
    }
  });
});

describe("slide kit hand placement", () => {
  function arranged() {
    const nodes: LayoutNode[] = [
      { id: "G", x: 100, y: 100, width: 200, height: 160, isGroup: true },
      { id: "A", x: 60, y: 80, width: 60, height: 40, parentId: "G" },
      { id: "B", x: 140, y: 120, width: 60, height: 40, parentId: "G" },
      { id: "C", x: 400, y: 100, width: 80, height: 40 },
    ];
    const data: LayoutData = {
      nodes,
      edges: [
        { start: "A", end: "C", points: [{ x: 0, y: 0 }] },
        { start: "C", end: "A", points: [{ x: 0, y: 0 }] },
        { start: "A", end: "B", points: [{ x: 0, y: 0 }] },
      ],
    };
    return data;
  }

  it("moves named boxes, regrows their group, bends parallel arrows apart and repeats exactly", () => {
    const positions = [
      { box: "A", x: 20, y: 300 },
      { box: "G", x: 0, y: 0 },
      { box: "missing", x: 5, y: 5 },
    ];
    const first = arranged();
    placeNodes(first, positions);
    const second = arranged();
    placeNodes(second, positions);
    expect(JSON.stringify(second)).toBe(JSON.stringify(first));

    const node = (id: string) => first.nodes.find((item) => item.id === id);
    // The box's centre is the given point; a group named in positions and a
    // name not in the drawing are ignored.
    expect(node("A")).toMatchObject({ x: 20, y: 300 });
    expect(node("B")).toMatchObject({ x: 140, y: 120 });
    expect(node("C")).toMatchObject({ x: 400, y: 100 });
    // The group keeps its padding around its boxes: 30 at the sides and 40
    // above and below, as it was before the move.
    expect(node("G")).toMatchObject({ x: 80, y: 210, width: 240, height: 300 });

    const [toC, fromC, toB] = first.edges;
    if (!toC?.points?.[0] || !fromC?.points?.[0] || !toB?.points)
      throw new Error("missing edges");
    // Each arrow at a moved box runs through the middle between the centres.
    expect(toB.points).toEqual([{ x: 80, y: 210 }]);
    expect(toB).toMatchObject({ x: 80, y: 210 });
    // The two arrows between A and C bend to opposite sides of the line.
    const middle = { x: 210, y: 200 };
    const offset = (point: Point) =>
      Math.hypot(point.x - middle.x, point.y - middle.y);
    const [bentA, bentB] = [toC.points[0], fromC.points[0]];
    expect(offset(bentA)).toBeCloseTo(14, 6);
    expect(offset(bentB)).toBeCloseTo(14, 6);
    expect(bentA.x + bentB.x).toBeCloseTo(2 * middle.x, 9);
    expect(bentA.y + bentB.y).toBeCloseTo(2 * middle.y, 9);
    expect(bentA).not.toEqual(bentB);
  });

  it("leaves the arrangement untouched when no named box is in the drawing", () => {
    const drawn = arranged();
    const before = JSON.stringify(drawn);
    placeNodes(drawn, [{ box: "missing", x: 1, y: 2 }]);
    placeNodes(drawn, []);
    expect(JSON.stringify(drawn)).toBe(before);
  });
});
