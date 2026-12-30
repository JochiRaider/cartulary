import { type GraphDrawingModel, graphDrawingCount } from "./graphDrawingModel";

/**
 * Which vertices' labels a drawing shows, and on which side of its vertex
 * each lies (Design §13.1). Everything here is in CSS px of the drawing's
 * region, measured from its upper left corner.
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

/** The side of its vertex that a label lies on. */
export type GraphDrawingLabelSide = "right" | "left";

/** What a site's label covers on a side: its text and the backdrop around it. */
export function graphDrawingLabelBox(
  site: GraphDrawingLabelSite,
  side: GraphDrawingLabelSide,
): GraphDrawingBox {
  const near = site.radius + graphDrawingLabelMargin - graphDrawingLabelPadding;
  const far = near + site.textWidth + 2 * graphDrawingLabelPadding;
  const half = graphDrawingLabelTextSize / 2 + graphDrawingLabelPadding;
  return {
    minX: side === "right" ? site.x + near : site.x - far,
    maxX: side === "right" ? site.x + far : site.x - near,
    minY: site.y - half,
    maxY: site.y + half,
  };
}

/** The size of the drawing's region. */
export type GraphDrawingRegionSize = {
  readonly width: number;
  readonly height: number;
};

/**
 * The side a site's label lies on: the right, unless the region ends before
 * the label does there and holds the whole label on the left. A label that
 * neither side holds begins beside its vertex and loses its end.
 */
export function graphDrawingLabelSide(
  site: GraphDrawingLabelSite,
  { width, height }: GraphDrawingRegionSize,
): GraphDrawingLabelSide {
  if (graphDrawingLabelBox(site, "right").maxX <= width) return "right";
  const left = graphDrawingLabelBox(site, "left");
  return left.minX >= 0 &&
    left.maxX <= width &&
    left.minY >= 0 &&
    left.maxY <= height
    ? "left"
    : "right";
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
/** More rows of cells than a drawing has at any zoom that can be read. */
const rows = 2 ** 24;

/**
 * Things found by the cells of a grid that their boxes lie in. A cell's key
 * is one number: the labels are chosen again on every frame the view moves.
 */
function placed<Thing>() {
  const cells = new Map<number, Thing[]>();
  const each = (box: GraphDrawingBox, visit: (key: number) => boolean) => {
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
        if (visit(column * rows + row)) return true;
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
 * The vertices whose labels are drawn, and the side each label lies on. No
 * label but its own is drawn where it covers a part of the `selected`
 * vertex's ring. Every other site of `always` shows its label. The sites of
 * `others` are taken in the order given, which is descending flow count, and
 * each shows its label only where that label covers no label already drawn
 * and no vertex of at least its own flow count: a label hides no vertex as
 * busy as its own.
 */
export function graphDrawingLabels(
  always: readonly GraphDrawingLabelSite[],
  others: readonly GraphDrawingLabelSite[],
  selected: GraphDrawingLabelSite | null,
  region: GraphDrawingRegionSize,
): ReadonlyMap<string, GraphDrawingLabelSide> {
  const taken = placed<GraphDrawingBox>();
  const shapes = placed<GraphDrawingLabelSite>();
  const drawn = new Map<string, GraphDrawingLabelSide>();
  const coversRing = (site: GraphDrawingLabelSite, box: GraphDrawingBox) =>
    selected !== null &&
    selected.key !== site.key &&
    coversShape(box, {
      ...selected,
      radius: selected.radius + graphDrawingRingReach,
    });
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
    const side = graphDrawingLabelSide(site, region);
    const box = graphDrawingLabelBox(site, side);
    if (coversRing(site, box)) continue;
    drawn.set(site.key, side);
    taken.put(box, box);
  }
  for (const site of others) {
    if (drawn.has(site.key)) continue;
    const side = graphDrawingLabelSide(site, region);
    const box = graphDrawingLabelBox(site, side);
    if (coversRing(site, box)) continue;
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
    drawn.set(site.key, side);
    taken.put(box, box);
  }
  return drawn;
}
