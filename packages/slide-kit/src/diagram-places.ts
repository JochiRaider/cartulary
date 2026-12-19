// Where Mermaid drew a flowchart's boxes, groups and arrows, in the drawing's
// own units, so a builder can place its editing controls over the passive
// drawing it shows (Core 04 REQ-04-046e; Design §13.2 drawing editing). The
// names are the diagram text's: box IDs, group IDs and, for an arrow written
// with `id@`, its ID. Runs in the page that drew the diagram, before the
// drawing is converted, because the converted SVG keeps no names.

export interface DrawnRect {
  readonly x: number;
  readonly y: number;
  readonly width: number;
  readonly height: number;
}

export interface DrawnPoint {
  readonly x: number;
  readonly y: number;
}

export interface DrawnBox {
  readonly id: string;
  readonly rect: DrawnRect;
}

export interface DrawnArrow {
  // The arrow's place in Mermaid's edge order, which names arrows without an
  // `id@`.
  readonly index: number;
  readonly id: string | null;
  readonly from: string;
  readonly to: string;
  readonly start: DrawnPoint;
  readonly middle: DrawnPoint;
  readonly end: DrawnPoint;
}

export interface FlowchartPlaces {
  // The drawing's view box: the units of every place below and of the
  // converted SVG's view box.
  readonly view: DrawnRect;
  readonly boxes: readonly DrawnBox[];
  readonly groups: readonly DrawnBox[];
  readonly arrows: readonly DrawnArrow[];
}

interface FlowPlacesDB {
  getVertices(): Map<string, { domId?: string }>;
  getEdges(): readonly {
    start: string;
    end: string;
    id?: string;
    isUserDefinedId?: boolean;
  }[];
  getSubGraphs(): readonly { id: string }[];
}

// Hundredths of a drawing unit: below a screen pixel at any slide scale, and
// the same in every drawing of the same text.
const round = (value: number) => Math.round(value * 100) / 100;

export function flowchartPlaces(
  root: SVGSVGElement,
  db: unknown,
  renderID: string,
): FlowchartPlaces {
  const flow = db as FlowPlacesDB;
  const toRoot = root.getScreenCTM()?.inverse();
  if (!toRoot) throw new Error("drawing_not_laid_out");
  const point = (element: SVGGraphicsElement, x: number, y: number) => {
    const matrix = element.getScreenCTM();
    if (!matrix) throw new Error("drawing_not_laid_out");
    const placed = new DOMPoint(x, y)
      .matrixTransform(matrix)
      .matrixTransform(toRoot);
    return { x: round(placed.x), y: round(placed.y) };
  };
  const rect = (element: SVGGraphicsElement): DrawnRect => {
    const box = element.getBBox();
    const corners = [
      point(element, box.x, box.y),
      point(element, box.x + box.width, box.y + box.height),
    ];
    const [a, b] = corners as [DrawnPoint, DrawnPoint];
    return {
      x: Math.min(a.x, b.x),
      y: Math.min(a.y, b.y),
      width: round(Math.abs(b.x - a.x)),
      height: round(Math.abs(b.y - a.y)),
    };
  };
  const byID = (id: string) => {
    const element = root.querySelector(`[id="${CSS.escape(id)}"]`);
    return element instanceof SVGGraphicsElement ? element : null;
  };
  const view = root.viewBox.baseVal;
  const boxes: DrawnBox[] = [];
  for (const [id, vertex] of flow.getVertices()) {
    const element = vertex.domId ? byID(`${renderID}-${vertex.domId}`) : null;
    if (element) boxes.push({ id, rect: rect(element) });
  }
  const groups: DrawnBox[] = [];
  for (const group of flow.getSubGraphs()) {
    const element = byID(`${renderID}-${group.id}`);
    if (element) groups.push({ id: group.id, rect: rect(element) });
  }
  const arrows: DrawnArrow[] = [];
  flow.getEdges().forEach((edge, index) => {
    const path = edge.id ? byID(`${renderID}-${edge.id}`) : null;
    if (!(path instanceof SVGPathElement)) return;
    const length = path.getTotalLength();
    const at = (distance: number) => {
      const local = path.getPointAtLength(distance);
      return point(path, local.x, local.y);
    };
    arrows.push({
      index,
      id: edge.isUserDefinedId === true && edge.id ? edge.id : null,
      from: edge.start,
      to: edge.end,
      start: at(0),
      middle: at(length / 2),
      end: at(length),
    });
  });
  return {
    view: {
      x: round(view.x),
      y: round(view.y),
      width: round(view.width),
      height: round(view.height),
    },
    boxes,
    groups,
    arrows,
  };
}
