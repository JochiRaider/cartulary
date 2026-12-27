// What Mermaid's Sankey layout will do with a diagram, worked out before
// Mermaid draws it (Report Composition REQ-RC-111 and REQ-RC-112). The layout
// is d3-sankey's under Mermaid's "justify" alignment, which the deck profile
// names.
//
// The drawer needs it for two things. Mermaid draws a Sankey at one size
// whatever it holds, and once a column has more nodes than that height has
// room for the gaps between them, the layout gives every node no height. So
// the profile sizes each Sankey by its columns. And Mermaid writes NaN, which
// a browser reports as an error, for values its arithmetic cannot scale: such
// a diagram fails during layout and is not handed to Mermaid.

// Mermaid's parsed Sankey, as its model's getGraph returns it.
export interface SankeyGraph {
  readonly nodes: readonly { readonly id: string }[];
  readonly links: readonly {
    readonly source: string;
    readonly target: string;
    readonly value: unknown;
  }[];
}

export interface SankeyPlan {
  // The nodes, in the order the text first names them.
  readonly nodes: readonly string[];
  // How many columns the nodes stand in, and how many the fullest holds.
  readonly columns: number;
  readonly tallest: number;
}

// Mermaid sizes a node and a link by the value's share of its column, and
// places them by sums of a place on the page times a value. A value that is
// no number, or is below zero, has no share. One past either end here can
// take such a product or quotient out of the range of a number.
const leastValue = 1e-290;
const mostValue = 1e290;

const scales = (value: unknown) =>
  typeof value === "number" &&
  (value === 0 || (value >= leastValue && value <= mostValue));

// Mermaid looks a node's color up by its name in a plain object, and its
// settings keep no member of this name. The node would take no color and the
// links that leave it would not be drawn.
const nameWithoutColor = "__proto__";

// null when Mermaid cannot lay the diagram out: a value it cannot scale, no
// value above zero, links that run in a circle, or a node it cannot color.
export function planSankey(graph: SankeyGraph): SankeyPlan | null {
  if (!graph.links.every(({ value }) => scales(value))) return null;
  if (!graph.links.some(({ value }) => value !== 0)) return null;
  const nodes = graph.nodes.map(({ id }) => id);
  if (nodes.includes(nameWithoutColor)) return null;
  const targets = new Map<string, string[]>();
  for (const { source, target } of graph.links) {
    const known = targets.get(source);
    if (known) known.push(target);
    else targets.set(source, [target]);
  }
  // A node's depth is the longest run of links that reaches it. A run with
  // more links than there are nodes passes through one of them twice.
  const depth = new Map<string, number>();
  let reached: ReadonlySet<string> = new Set(nodes);
  for (let step = 0; reached.size > 0; step += 1) {
    if (step >= nodes.length) return null;
    const next = new Set<string>();
    for (const node of reached) {
      depth.set(node, step);
      for (const target of targets.get(node) ?? []) next.add(target);
    }
    reached = next;
  }
  const columns = Math.max(...depth.values()) + 1;
  // A node stands in the column of its depth; one that no link leaves
  // stands in the last.
  const held = new Map<number, number>();
  for (const node of nodes) {
    const column = targets.has(node) ? (depth.get(node) ?? 0) : columns - 1;
    held.set(column, (held.get(column) ?? 0) + 1);
  }
  return { nodes, columns, tallest: Math.max(...held.values()) };
}
