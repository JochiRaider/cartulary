// Hand placement for flowcharts (Report Composition REQ-RC-115). Mermaid
// arranges every box with its own dagre layout first; each box named in
// `positions` then moves so its centre is at the given point, each group is
// redrawn around its boxes with its own padding, and an arrow touching a
// moved box runs straight between its ends, with arrows between the same two
// boxes bent apart. Shapes, colors, arrows and labels stay Mermaid's.
//
// The plug-in uses Mermaid's own layout parts. They are not part of Mermaid's
// public surface, so the host supplies them from the pinned Mermaid build;
// the kit itself imports nothing at run time.

import type { Position } from "./document.ts";

export interface LayoutNode {
  id: string;
  x: number;
  y: number;
  width: number;
  height: number;
  isGroup?: boolean;
  parentId?: string;
}
export interface LayoutEdge {
  start: string;
  end: string;
  points?: { x: number; y: number }[];
  x?: number;
  y?: number;
}
export interface LayoutData {
  nodes: LayoutNode[];
  edges: LayoutEdge[];
}
interface LayoutGraph {
  hasNode(id: string): boolean;
  node(id: string): LayoutNode | undefined;
  children(id: string): string[] | undefined;
}
interface Measured {
  graph: LayoutGraph;
}

// The pinned Mermaid 12.2.0 parts: `chunks/mermaid.esm/chunk-WA6RL3DZ.mjs`
// (clusterDb, createCommonLayoutRenderer, sortNodesByHierarchy) and
// `chunks/mermaid.esm/dagre-WMVPSHVI.mjs` (measureDagreLayout,
// prepareLayoutForDagre, runDagreLayoutCore).
export interface MermaidLayoutParts {
  clusterDb: unknown;
  createCommonLayoutRenderer(options: unknown): LayoutRender;
  sortNodesByHierarchy(graph: LayoutGraph): string[];
  measureDagreLayout: unknown;
  prepareLayoutForDagre: unknown;
  runDagreLayoutCore(data: LayoutData, context: unknown): Measured;
}
type LayoutRender = (...args: unknown[]) => unknown;

interface Bounds {
  l: number;
  r: number;
  t: number;
  b: number;
}
const bounds = (node: LayoutNode): Bounds => ({
  l: node.x - node.width / 2,
  r: node.x + node.width / 2,
  t: node.y - node.height / 2,
  b: node.y + node.height / 2,
});
const union = (all: Bounds[]): Bounds =>
  all.reduce((u, b) => ({
    l: Math.min(u.l, b.l),
    r: Math.max(u.r, b.r),
    t: Math.min(u.t, b.t),
    b: Math.max(u.b, b.b),
  }));

// Distance between arrows bent apart, in drawing units.
const bendSpacing = 28;

export function placeNodes(
  data: LayoutData,
  measured: Measured,
  positions: readonly Position[],
) {
  const graph = measured.graph;
  const byID = new Map(data.nodes.map((node) => [node.id, node]));
  const twins = (id: string) =>
    [byID.get(id), graph.hasNode(id) ? graph.node(id) : undefined].filter(
      (node): node is LayoutNode => node !== undefined,
    );
  const before = new Map(data.nodes.map((node) => [node.id, bounds(node)]));
  const moved = new Set<string>();
  for (const position of positions) {
    const node = byID.get(position.box);
    // A name that is not a box of the drawing is kept and ignored.
    if (!node || node.isGroup) continue;
    for (const twin of twins(position.box))
      Object.assign(twin, { x: position.x, y: position.y });
    moved.add(position.box);
  }
  if (moved.size === 0) return;
  const depth = (node: LayoutNode | undefined): number =>
    node?.parentId ? 1 + depth(byID.get(node.parentId)) : 0;
  const groups = data.nodes
    .filter((node) => node.isGroup)
    .sort((a, b) => depth(b) - depth(a));
  for (const group of groups) {
    const children = data.nodes.filter((node) => node.parentId === group.id);
    if (!children.some((child) => moved.has(child.id))) continue;
    const outer = before.get(group.id);
    const inner = union(
      children.map((child) => before.get(child.id) ?? bounds(child)),
    );
    const now = union(children.map(bounds));
    if (!outer) continue;
    const next = {
      l: now.l - (inner.l - outer.l),
      r: now.r + (outer.r - inner.r),
      t: now.t - (inner.t - outer.t),
      b: now.b + (outer.b - inner.b),
    };
    for (const twin of twins(group.id))
      Object.assign(twin, {
        x: (next.l + next.r) / 2,
        y: (next.t + next.b) / 2,
        width: next.r - next.l,
        height: next.b - next.t,
      });
    moved.add(group.id);
  }
  const pairs = new Map<string, LayoutEdge[]>();
  for (const edge of data.edges) {
    if (!moved.has(edge.start) && !moved.has(edge.end)) continue;
    const key = [edge.start, edge.end].sort().join("\u0000");
    pairs.set(key, [...(pairs.get(key) ?? []), edge]);
  }
  for (const edges of pairs.values()) {
    edges.forEach((edge, index) => {
      const a = byID.get(edge.start);
      const b = byID.get(edge.end);
      if (!a || !b) return;
      const length = Math.hypot(b.x - a.x, b.y - a.y) || 1;
      // Signed by a fixed order of the two names, so arrows in opposite
      // directions bend to opposite sides.
      const flip = edge.start < edge.end ? 1 : -1;
      const offset = (index - (edges.length - 1) / 2) * bendSpacing * flip;
      const middle = {
        x: (a.x + b.x) / 2 - ((b.y - a.y) / length) * offset,
        y: (a.y + b.y) / 2 + ((b.x - a.x) / length) * offset,
      };
      edge.points = [{ x: a.x, y: a.y }, middle, { x: b.x, y: b.y }];
      // The arrow's label sits on its middle point.
      Object.assign(edge, middle);
    });
  }
}

// A Mermaid layout loader whose positions are read when a drawing starts;
// the host sets them before each flowchart it draws.
export function placedLayoutLoader(
  name: string,
  parts: MermaidLayoutParts,
  currentPositions: () => readonly Position[],
) {
  const render = (...args: unknown[]) =>
    parts.createCommonLayoutRenderer({
      prepareLayout: parts.prepareLayoutForDagre,
      measureLayout: parts.measureDagreLayout,
      runLayoutCore: (data: LayoutData, context: unknown) => {
        const measured = parts.runDagreLayoutCore(data, context);
        placeNodes(data, measured, currentPositions());
        return measured;
      },
      paintOptions: {
        clusterDb: parts.clusterDb,
        getNodes: (_data: unknown, { measure }: { measure: Measured }) =>
          parts
            .sortNodesByHierarchy(measure.graph)
            .map((id) => measure.graph.node(id))
            .filter(Boolean),
        getEdgeNode: (
          id: string,
          _edge: unknown,
          { measure }: { measure: Measured },
        ) => (id ? measure.graph.node(id) : undefined),
        skipNode: (node: LayoutNode, { measure }: { measure: Measured }) =>
          !measure.graph.hasNode(node.id),
        isCluster: (node: LayoutNode, { measure }: { measure: Measured }) =>
          measure.graph.hasNode(node.id) &&
          (measure.graph.children(node.id) ?? []).length > 0,
      },
    })(...args);
  return { name, loader: async () => ({ render }) };
}
