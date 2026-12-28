import { type GraphDrawingModel, graphDrawingCount } from "./graphDrawingModel";

/**
 * Which vertices' labels a drawing shows (Design §13.1). A label lies to the
 * right of its vertex. Everything here is in CSS px of the view, and nothing
 * depends on where the view has been moved to, only on its zoom: moving the
 * view moves every label alike.
 */

/** A drawing's vertices in descending flow count, the order labels are offered in. */
export function graphDrawingLabelOrder(
  model: GraphDrawingModel,
): readonly string[] {
  return model.vertices
    .map((vertex) => ({
      key: vertex.object.vertex_id,
      count: graphDrawingCount(vertex.object.properties.flow_row_count),
    }))
    .sort(
      (a, b) =>
        b.count - a.count || (a.key < b.key ? -1 : a.key > b.key ? 1 : 0),
    )
    .map(({ key }) => key);
}

/** A label's text height, and the backdrop's reach beyond the text. */
export const graphDrawingLabelTextSize = 12;
export const graphDrawingLabelPadding = 2;
/** How far beyond its drawn edge a selected vertex's ring reaches. */
export const graphDrawingRingReach = 4;
/**
 * The gap from a vertex's edge to its label's text. The backdrop then begins
 * where a ring would end, so that a label covers no part of its own vertex
 * or of that vertex's ring.
 */
export const graphDrawingLabelMargin =
  graphDrawingRingReach + graphDrawingLabelPadding;

export type GraphDrawingBox = {
  readonly minX: number;
  readonly minY: number;
  readonly maxX: number;
  readonly maxY: number;
};

/**
 * A vertex that may show its label: its center and drawn radius, its flow
 * count, and its label's text width.
 */
export type GraphDrawingLabelSite = {
  readonly key: string;
  readonly x: number;
  readonly y: number;
  readonly radius: number;
  readonly flowCount: number;
  readonly textWidth: number;
};

/** What a site's label would cover: its text and the backdrop around it. */
export function graphDrawingLabelBox(
  site: GraphDrawingLabelSite,
): GraphDrawingBox {
  const textStart = site.x + site.radius + graphDrawingLabelMargin;
  const half = graphDrawingLabelTextSize / 2 + graphDrawingLabelPadding;
  return {
    minX: textStart - graphDrawingLabelPadding,
    maxX: textStart + site.textWidth + graphDrawingLabelPadding,
    minY: site.y - half,
    maxY: site.y + half,
  };
}

/** What a selected vertex and its ring cover. */
export function graphDrawingRingBox(
  site: Pick<GraphDrawingLabelSite, "x" | "y" | "radius">,
): GraphDrawingBox {
  const reach = site.radius + graphDrawingRingReach;
  return {
    minX: site.x - reach,
    maxX: site.x + reach,
    minY: site.y - reach,
    maxY: site.y + reach,
  };
}

const overlap = (a: GraphDrawingBox, b: GraphDrawingBox) =>
  a.minX < b.maxX && a.maxX > b.minX && a.minY < b.maxY && a.maxY > b.minY;

/** Whether a box covers a part of a vertex's shape. */
function coversShape(
  box: GraphDrawingBox,
  shape: Pick<GraphDrawingLabelSite, "x" | "y" | "radius">,
) {
  const dx = Math.max(box.minX - shape.x, 0, shape.x - box.maxX);
  const dy = Math.max(box.minY - shape.y, 0, shape.y - box.maxY);
  return dx * dx + dy * dy < shape.radius * shape.radius;
}

const cell = 64;

/** Things found by the cells of a grid that their boxes lie in. */
function placed<Thing>() {
  const cells = new Map<string, Thing[]>();
  const each = (box: GraphDrawingBox, visit: (key: string) => boolean) => {
    for (
      let column = Math.floor(box.minX / cell);
      column <= Math.floor(box.maxX / cell);
      column += 1
    )
      for (
        let row = Math.floor(box.minY / cell);
        row <= Math.floor(box.maxY / cell);
        row += 1
      )
        if (visit(`${column} ${row}`)) return true;
    return false;
  };
  return {
    put(box: GraphDrawingBox, thing: Thing) {
      each(box, (key) => {
        const held = cells.get(key);
        if (held) held.push(thing);
        else cells.set(key, [thing]);
        return false;
      });
    },
    /** Whether a thing whose box may meet this one passes the test. */
    some(box: GraphDrawingBox, test: (thing: Thing) => boolean): boolean {
      return each(box, (key) => cells.get(key)?.some(test) ?? false);
    },
  };
}

/**
 * The vertices whose labels are drawn. Every site of `always` shows its
 * label. The sites of `others` are taken in the order given, which is
 * descending flow count, and each shows its label only where that label
 * covers no label already drawn, no part of `keepClear`, and no vertex of
 * at least its own flow count: a label hides no vertex as busy as its own.
 */
export function graphDrawingLabels(
  always: readonly GraphDrawingLabelSite[],
  others: readonly GraphDrawingLabelSite[],
  keepClear: readonly GraphDrawingBox[],
): ReadonlySet<string> {
  const taken = placed<GraphDrawingBox>();
  const shapes = placed<GraphDrawingLabelSite>();
  const drawn = new Set<string>();
  for (const box of keepClear) taken.put(box, box);
  for (const site of [...always, ...others])
    shapes.put(
      {
        minX: site.x - site.radius,
        maxX: site.x + site.radius,
        minY: site.y - site.radius,
        maxY: site.y + site.radius,
      },
      site,
    );
  for (const site of always) {
    drawn.add(site.key);
    const box = graphDrawingLabelBox(site);
    taken.put(box, box);
  }
  for (const site of others) {
    if (drawn.has(site.key)) continue;
    const box = graphDrawingLabelBox(site);
    if (taken.some(box, (other) => overlap(box, other))) continue;
    if (
      shapes.some(
        box,
        (other) =>
          other.key !== site.key &&
          other.flowCount >= site.flowCount &&
          coversShape(box, other),
      )
    )
      continue;
    drawn.add(site.key);
    taken.put(box, box);
  }
  return drawn;
}
