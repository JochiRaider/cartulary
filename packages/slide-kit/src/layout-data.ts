// What the slide kit's layout works on: the boxes, groups and arrows of one
// drawing as Mermaid measured them, and where each stands.

import { leaves, type Point, type Rect } from "./arrow-routes.ts";

export interface LayoutNode {
  id: string;
  x: number;
  y: number;
  width: number;
  height: number;
  isGroup?: boolean;
  parentId?: string;
  // A group's own direction, where the text gives one.
  dir?: string;
  shape?: string;
  // The room Mermaid wants beside a group's name, and the size of the name.
  padding?: number;
  labelBBox?: { width: number; height: number };
  // Where the line between the box's centre and a point crosses its outline.
  intersect?(point: Point): Point;
}
export interface LayoutEdge {
  id?: string;
  start: string;
  end: string;
  label?: string;
  // The size of the label, when the arrow has one.
  width?: number;
  height?: number;
  points?: Point[];
  x?: number;
  y?: number;
  curve?: unknown;
}
export interface LayoutData {
  nodes: LayoutNode[];
  edges: LayoutEdge[];
  direction?: string;
}

// Room between a line and a name, a label, or a box it passes.
export const nameRoom = 4;

export const rectOf = ({ x, y, width, height }: LayoutNode): Rect => ({
  l: x - width / 2,
  r: x + width / 2,
  t: y - height / 2,
  b: y + height / 2,
});
export const middleOf = ({ x, y }: LayoutNode): Point => ({ x, y });
const isPlaced = (point: Point) =>
  Number.isFinite(point.x) && Number.isFinite(point.y);

// The boxes and groups of a drawing and which stands in which.
export function family(nodes: readonly LayoutNode[]) {
  const byID = new Map(nodes.map((node) => [node.id, node]));
  const parentOf = (node: LayoutNode) =>
    node.parentId === undefined ? undefined : byID.get(node.parentId);
  const within = new Map<LayoutNode, LayoutNode[]>();
  for (const node of nodes) {
    const groups: LayoutNode[] = [];
    for (
      let group = parentOf(node);
      group && !groups.includes(group) && group !== node;
      group = parentOf(group)
    )
      groups.push(group);
    within.set(node, groups);
  }
  return {
    byID,
    // The groups around a box or group, the nearest first.
    groupsOf: (node: LayoutNode) => within.get(node) ?? [],
    holds: (group: LayoutNode, node: LayoutNode) =>
      (within.get(node) ?? []).includes(group),
  };
}

export const nameOf = (group: LayoutNode) =>
  group.shape === "noteGroup" || group.shape === "divider"
    ? { width: 0, height: 0 }
    : (group.labelBBox ?? { width: 0, height: 0 });
// Where Mermaid paints a group's name: on its middle, at its upper side.
export function nameRect(group: LayoutNode): Rect | null {
  const { width, height } = nameOf(group);
  if (width === 0 || height === 0) return null;
  const top = group.y - group.height / 2;
  return {
    l: group.x - width / 2,
    r: group.x + width / 2,
    t: top,
    b: top + height,
  };
}

// Where the line from a box's centre to a point leaves the box. Mermaid's
// shapes answer for their own outline, and some of them not at all when the
// point is their centre.
export function outline(node: LayoutNode, to: Point, fallback?: Point): Point {
  const point = node.isGroup
    ? leaves(middleOf(node), to, rectOf(node))
    : node.intersect?.(to);
  return point && isPlaced(point)
    ? { x: point.x, y: point.y }
    : (fallback ?? leaves(middleOf(node), to, rectOf(node)));
}
