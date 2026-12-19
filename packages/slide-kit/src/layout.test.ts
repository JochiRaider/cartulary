import { describe, expect, it } from "vitest";

import { type LayoutData, type LayoutNode, placeNodes } from "./layout.ts";

// A drawing as Mermaid's dagre layout leaves it: the layout data and the
// measured graph hold separate copies of each node.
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
  const copies = new Map(nodes.map((node) => [node.id, { ...node }]));
  const measured = {
    graph: {
      hasNode: (id: string) => copies.has(id),
      node: (id: string) => copies.get(id),
      children: (id: string) =>
        nodes.filter((node) => node.parentId === id).map((node) => node.id),
    },
  };
  return { data, measured, copies };
}

describe("slide kit hand placement", () => {
  it("moves named boxes, regrows their group, bends parallel arrows apart and repeats exactly", () => {
    const positions = [
      { box: "A", x: 20, y: 300 },
      { box: "G", x: 0, y: 0 },
      { box: "missing", x: 5, y: 5 },
    ];
    const first = arranged();
    placeNodes(first.data, first.measured, positions);
    const second = arranged();
    placeNodes(second.data, second.measured, positions);
    expect(JSON.stringify(second.data)).toBe(JSON.stringify(first.data));
    expect(JSON.stringify([...second.copies])).toBe(
      JSON.stringify([...first.copies]),
    );

    const node = (id: string) =>
      first.data.nodes.find((item) => item.id === id);
    // The box's centre is the given point in both copies; a group named in
    // positions and a name not in the drawing are ignored.
    expect(node("A")).toMatchObject({ x: 20, y: 300 });
    expect(first.copies.get("A")).toMatchObject({ x: 20, y: 300 });
    expect(node("C")).toMatchObject({ x: 400, y: 100 });
    // The group keeps its padding around its boxes: 30 at the sides and 40
    // above and below, as Mermaid drew it before the move.
    expect(node("G")).toMatchObject({ x: 80, y: 210, width: 240, height: 300 });
    expect(first.copies.get("G")).toMatchObject({
      x: 80,
      y: 210,
      width: 240,
      height: 300,
    });

    const [toC, fromC, toB] = first.data.edges;
    if (!toC?.points || !fromC?.points || !toB?.points)
      throw new Error("missing edges");
    // Each arrow at a moved box runs from centre to centre through its middle.
    expect(toB.points).toEqual([
      { x: 20, y: 300 },
      { x: 80, y: 210 },
      { x: 140, y: 120 },
    ]);
    expect(toB).toMatchObject({ x: 80, y: 210 });
    // The two arrows between A and C bend to opposite sides of the line.
    const middle = { x: 210, y: 200 };
    const offset = (point: { x: number; y: number } | undefined) =>
      point ? Math.hypot(point.x - middle.x, point.y - middle.y) : Number.NaN;
    expect(offset(toC.points[1])).toBeCloseTo(14, 6);
    expect(offset(fromC.points[1])).toBeCloseTo(14, 6);
    const bentA = toC.points[1];
    const bentB = fromC.points[1];
    if (!bentA || !bentB) throw new Error("missing middle points");
    expect(bentA.x + bentB.x).toBeCloseTo(2 * middle.x, 9);
    expect(bentA.y + bentB.y).toBeCloseTo(2 * middle.y, 9);
    expect(bentA).not.toEqual(bentB);
    expect(toC.points[0]).toEqual({ x: 20, y: 300 });
    expect(fromC.points[0]).toEqual({ x: 400, y: 100 });
  });

  it("leaves Mermaid's arrangement untouched when no named box is in the drawing", () => {
    const drawing = arranged();
    const before = JSON.stringify(drawing.data);
    placeNodes(drawing.data, drawing.measured, [
      { box: "missing", x: 1, y: 2 },
    ]);
    placeNodes(drawing.data, drawing.measured, []);
    expect(JSON.stringify(drawing.data)).toBe(before);
  });
});
