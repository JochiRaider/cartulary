import { cartularyDesignTokenVars } from "@cartulary/ui-contracts";
import Graph from "graphology";
import { afterAll, beforeAll, describe, expect, it, vi } from "vitest";
import { explorationFixture } from "../explorationTestSupport";
import {
  emptyExploration,
  transitionExploration,
} from "../networkFlowExplorationNavigation";
import type {
  GraphEdgeEntry,
  GraphResultIndex,
  GraphVertexEntry,
} from "../networkFlowGraphObjects";
import { graphDrawingEmphasis } from "./graphDrawingEmphasis";
import {
  type GraphDrawingLabelSite,
  graphDrawingLabelBox,
  graphDrawingLabelOrder,
  graphDrawingLabelSide,
  graphDrawingLabels,
  graphDrawingRingReach,
} from "./graphDrawingLabels";
import {
  type GraphDrawingLoop,
  graphDrawingLoops,
} from "./graphDrawingLineShapes";
import { graphDrawingModel } from "./graphDrawingModel";
import {
  type GraphDrawingCircle,
  graphDrawingPointerLayerOffset,
  graphDrawingVertexAt,
} from "./graphDrawingPointer";
import {
  graphDrawingDiameter,
  graphDrawingScale,
  graphDrawingWidth,
} from "./graphDrawingScale";
import {
  graphDrawingLayers,
  graphDrawingLineState,
  graphDrawingStyles,
  graphDrawingVertexShown,
  graphDrawingVertexState,
  graphDrawingViewState,
} from "./graphDrawingStyles";

function index(vertexCount: number, edgeCount: number, temporal = false) {
  const { index } = transitionExploration(emptyExploration("reader"), {
    type: "accept",
    result: explorationFixture(vertexCount, edgeCount, temporal),
  });
  if (!index) throw new Error("The fixture gives no result");
  return index;
}

function counted<Entry extends GraphVertexEntry | GraphEdgeEntry>(
  entry: Entry,
  flow_row_count: unknown,
): Entry {
  return {
    ...entry,
    object: {
      ...entry.object,
      properties: { ...entry.object.properties, flow_row_count },
    },
  };
}

const token = cartularyDesignTokenVars;
const ink = token["--ct-colors-ink"];
const inkMuted = token["--ct-colors-ink-muted"];
const inkSubtle = token["--ct-colors-ink-subtle"];
const inkTertiary = token["--ct-colors-ink-tertiary"];
const surface = token["--ct-colors-surface-1"];

function luminance(hex: string) {
  const [r = 0, g = 0, b = 0] = [1, 3, 5].map((at) => {
    const channel = Number.parseInt(hex.slice(at, at + 2), 16) / 255;
    return channel <= 0.04045
      ? channel / 12.92
      : ((channel + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}
function contrast(foreground: string, background: string) {
  const [light = 0, dark = 0] = [
    luminance(foreground),
    luminance(background),
  ].sort((a, b) => b - a);
  return (light + 0.05) / (dark + 0.05);
}

const site = (
  key: string,
  x: number,
  y: number,
  textWidth = 60,
  radius = 3,
  flowCount = 1,
): GraphDrawingLabelSite => ({ key, x, y, radius, flowCount, textWidth });
/** The vertices that show a label in a region whose edges are far away. */
const shown = (
  always: readonly GraphDrawingLabelSite[],
  others: readonly GraphDrawingLabelSite[],
  selected: GraphDrawingLabelSite | null = null,
) => [
  ...graphDrawingLabels(always, others, selected, {
    width: Number.POSITIVE_INFINITY,
    height: Number.POSITIVE_INFINITY,
  }).keys(),
];

describe("Graph drawing marks", () => {
  it("sizes a vertex and a line by the square root of its count's share of the result's greatest", () => {
    // Three vertices and seven edges: lines of three, two and two rows.
    const whole = index(3, 7);
    const [first, second, third] = whole.vertices;
    if (!first || !second || !third) throw new Error("Missing vertices");
    const result = {
      ...whole,
      vertices: [counted(first, 400), counted(second, 100), third],
    };
    const scale = graphDrawingScale(result);
    expect(scale).toEqual({
      vertexLeast: 6,
      vertexSpan: 22,
      lineLeast: 1,
      lineSpan: 5,
      lineOpacity: 1,
      greatestFlowCount: 400,
      greatestRowCount: 3,
    });
    // A quarter of the greatest count is half the span: area follows count.
    expect(graphDrawingDiameter(scale, 400)).toBe(28);
    expect(graphDrawingDiameter(scale, 100)).toBe(17);
    expect(graphDrawingDiameter(scale, 0)).toBe(6);
    expect(graphDrawingWidth(scale, 3)).toBe(6);
    expect(graphDrawingWidth(scale, 0.75)).toBe(3.5);
    expect(graphDrawingWidth(scale, 0)).toBe(1);
    // No count reaches past the greatest of the result.
    expect(graphDrawingDiameter(scale, 4_000)).toBe(28);
    expect(graphDrawingWidth(scale, 30)).toBe(6);

    // A count the result does not give as a number counts for nothing, and
    // a result with no count draws every mark at its least size.
    const uncounted = graphDrawingScale({
      ...whole,
      vertices: whole.vertices.map((vertex) => counted(vertex, "7")),
      edges: whole.edges.map((edge) => counted(edge, null)),
    });
    expect(uncounted.greatestFlowCount).toBe(0);
    expect(uncounted.greatestRowCount).toBe(0);
    expect(graphDrawingDiameter(uncounted, 5)).toBe(6);
    expect(graphDrawingWidth(uncounted, 5)).toBe(1);
  });

  it("takes the table's second row in every bucket once any one drawing holds more than 1,000 lines", () => {
    const first = { vertexLeast: 6, vertexSpan: 22, lineLeast: 1, lineSpan: 5 };
    const second = {
      vertexLeast: 3,
      vertexSpan: 19,
      lineLeast: 1,
      lineSpan: 2,
    };
    // A ring of n vertices and n edges is n lines.
    expect(graphDrawingScale(index(1_000, 1_000))).toMatchObject({
      ...first,
      lineOpacity: 1,
    });
    expect(graphDrawingScale(index(1_001, 1_001))).toMatchObject({
      ...second,
      lineOpacity: 0.25,
    });
    // Many edges on few lines are few lines.
    expect(graphDrawingScale(index(3, 1_500))).toMatchObject(first);

    // A temporal result's lines are counted bucket by bucket, not together:
    // two buckets of 600 lines are no drawing of more than 1,000.
    const apart = index(600, 600, true);
    expect(apart.edges).toHaveLength(1_200);
    expect(graphDrawingScale(apart)).toMatchObject(first);
    // One bucket over the number gives every bucket the second row.
    const [early, empty, late] = index(1_001, 1_001, true).bucketObjects;
    if (!early || !empty || !late) throw new Error("Missing buckets");
    const few = { ...late, edges: late.edges.slice(0, 5) };
    const uneven: GraphResultIndex = {
      ...index(1_001, 1_001, true),
      bucketObjects: [early, empty, few],
    };
    expect(graphDrawingModel(few).lines).toHaveLength(5);
    expect(graphDrawingScale(uneven)).toMatchObject(second);

    // The greatest row count is taken over the lines of every bucket, and
    // the greatest flow count over the whole result.
    const small = index(3, 7, true);
    const [one, none, other] = small.bucketObjects;
    if (!one || !none || !other) throw new Error("Missing buckets");
    const heavy = {
      ...other,
      edges: other.edges.map((edge) => counted(edge, 5)),
    };
    const scale = graphDrawingScale({
      ...small,
      bucketObjects: [one, none, heavy],
    });
    expect(scale.greatestRowCount).toBe(15);
    expect(scale.greatestFlowCount).toBe(2);
    expect(graphDrawingWidth(scale, 3)).toBeCloseTo(1 + 5 * Math.sqrt(3 / 15));
  });

  it("picks out a selected vertex's lines and the vertices at their other ends, and a selected line's two endpoints", () => {
    // A ring of four: 0→1, 1→2, 2→3 and 3→0.
    const model = graphDrawingModel(index(4, 4));
    const [v0, v1, v2, v3] = model.vertices.map(
      (vertex) => vertex.object.vertex_id,
    );
    if (!v0 || !v1 || !v2 || !v3) throw new Error("Missing vertices");
    const line = (from: string, to: string) => {
      const found = model.lines.find(
        (each) => each.first === from && each.second === to,
      );
      if (!found) throw new Error("Missing line");
      return found.key;
    };

    expect(graphDrawingEmphasis(model, v1, null)).toEqual({
      vertex: v1,
      line: null,
      joinedVertices: new Set([v0, v2]),
      joinedLines: new Set([line(v0, v1), line(v1, v2)]),
    });
    expect(graphDrawingEmphasis(model, null, line(v1, v2))).toEqual({
      vertex: null,
      line: line(v1, v2),
      joinedVertices: new Set([v1, v2]),
      joinedLines: new Set(),
    });
    // A selected mark is not also joined to the selection.
    expect(graphDrawingEmphasis(model, v1, line(v1, v2))).toEqual({
      vertex: v1,
      line: line(v1, v2),
      joinedVertices: new Set([v0, v2]),
      joinedLines: new Set([line(v0, v1)]),
    });
    // A selection the drawing holds none of mutes nothing in it.
    expect(graphDrawingEmphasis(model, null, null)).toBeNull();
    expect(graphDrawingEmphasis(model, "vx_other", "no such line")).toBeNull();
    // A line that begins and ends at the selected vertex joins no other.
    const [edge] = index(1, 1).edges;
    const [alone] = index(1, 1).vertices;
    if (!edge || !alone) throw new Error("Missing loop");
    const loop = graphDrawingModel({ vertices: [alone], edges: [edge] });
    expect(
      graphDrawingEmphasis(loop, alone.object.vertex_id, null),
    ).toMatchObject({
      joinedVertices: new Set(),
      joinedLines: new Set([loop.lines[0]?.key]),
    });
  });

  it("gives the pointer to the vertex whose circle holds it, the uppermost first, then to the one whose drawn edge is nearest within its hit area", () => {
    const circle = (
      key: string,
      x: number,
      radius: number,
      layer = 1,
    ): GraphDrawingCircle => ({ key, x, y: 0, radius, layer });
    const under = (circles: readonly GraphDrawingCircle[], x: number, y = 0) =>
      graphDrawingVertexAt(circles, { x, y });
    // `small` stands 3 px clear of `large`, so the margin of each covers a
    // part of the other's circle. The circle that holds the pointer answers,
    // in whichever order the two are painted.
    const large = circle("large", 0, 10);
    const small = circle("small", 16, 3);
    for (const both of [
      [large, small],
      [small, large],
    ]) {
      expect(under(both, 9.9)).toBe("large");
      expect(under(both, 13.1)).toBe("small");
      // Between them the nearer edge answers, not the nearer center: at 11.4
      // the center of `small` is the nearer.
      expect(under(both, 11.4)).toBe("large");
      expect(under(both, 11.6)).toBe("small");
      // A hit area ends 4 px beyond the drawn edge, in every direction.
      expect(under(both, -14)).toBe("large");
      expect(under(both, -14.01)).toBeNull();
      expect(under(both, 0, 14)).toBe("large");
      expect(under(both, 0, 14.01)).toBeNull();
      expect(under(both, 23)).toBe("small");
      expect(under(both, 23.01)).toBeNull();
    }

    // Of circles that overlap, the uppermost: the higher layer, whatever the
    // order, and within a layer the one painted later.
    const near = circle("near", 6, 5);
    expect(under([large, near], 4)).toBe("near");
    expect(under([near, large], 4)).toBe("large");
    const top = circle("top", 6, 5, 2);
    expect(under([large, top], 4)).toBe("top");
    expect(under([top, large], 4)).toBe("top");
    // A higher layer does not answer from its margin where a circle does.
    expect(under([large, top], 0.5)).toBe("large");
    expect(under([], 0)).toBeNull();

    // A canvas whose box begins between two pixels of the screen is drawn from
    // the nearest, and the library's pointer layer begins half a pixel before.
    expect(graphDrawingPointerLayerOffset(200, 1)).toBe(-0.5);
    expect(graphDrawingPointerLayerOffset(200.4375, 1)).toBe(-0.9375);
    expect(graphDrawingPointerLayerOffset(200.75, 1)).toBe(-0.25);
    expect(graphDrawingPointerLayerOffset(200.75, 2)).toBe(0);
    expect(graphDrawingPointerLayerOffset(200.5, 2)).toBe(-0.25);
    // The library looks up a picture's pixel by the pointer's distance to the
    // layer's edge, and counts the rows from the bottom. The browser keeps a
    // length to a sixty-fourth of a pixel. Each pixel of the picture is then
    // the one that the library looks up for a pointer on it.
    const size = 431;
    const wrong: string[] = [];
    for (const ratio of [1, 1.25, 1.5, 2, 3])
      for (let edge = 100; edge < 102; edge += 1 / 64) {
        const begins = Math.round(edge * ratio);
        const layer =
          Math.round(
            64 * (edge + graphDrawingPointerLayerOffset(edge, ratio)),
          ) / 64;
        for (const pixel of [0, 1, 215, size - 1]) {
          const along = (begins + pixel) / ratio - layer;
          const column = Math.floor(along * ratio);
          const row = size - 1 - Math.floor(size - along * ratio);
          if (column !== pixel || row !== pixel)
            wrong.push(`${ratio} ${edge} ${pixel}: ${column} ${row}`);
        }
      }
    expect(wrong).toEqual([]);

    // The circle is the one drawn: a vertex a selection mutes is drawn at the
    // least diameter, beneath the others, and answers at that size.
    const scale = graphDrawingScale(index(3, 7));
    const state = { selected: false, joined: false, pointed: false };
    expect(graphDrawingVertexShown(scale, 20, state, false)).toEqual({
      diameter: 20,
      layer: "nodes",
    });
    expect(graphDrawingVertexShown(scale, 20, state, true)).toEqual({
      diameter: 6,
      layer: "mutedNodes",
    });
    expect(
      graphDrawingVertexShown(scale, 20, { ...state, joined: true }, true),
    ).toEqual({ diameter: 20, layer: "nodes" });
    for (const raised of ["selected", "pointed"] as const)
      expect(
        graphDrawingVertexShown(scale, 20, { ...state, [raised]: true }, true)
          .layer,
      ).toBe("topNodes");
  });

  it("offers labels in descending flow count and draws each only where it covers no label already drawn and no vertex of at least its own flow count", () => {
    const whole = index(4, 4);
    const counts = [3, 9, 3, 1];
    const model = graphDrawingModel({
      ...whole,
      vertices: whole.vertices.map((vertex, at) => counted(vertex, counts[at])),
    });
    const keys = model.vertices.map((vertex) => vertex.object.vertex_id);
    // The greatest count first, and equal counts in identifier order.
    expect(graphDrawingLabelOrder(model)).toEqual([
      keys[1],
      keys[0],
      keys[2],
      keys[3],
    ]);

    const a = site("a", 0, 0);
    const beside = site("beside", 40, -12);
    const below = site("below", 0, 16);
    const far = site("far", 0, 500);
    // No label here covers a vertex. `beside` would cover the label of `a`,
    // which came first; `below` touches it and covers none of it.
    expect(shown([], [a, beside, below, far])).toEqual(["a", "below", "far"]);
    // The order given decides which of two labels is drawn.
    expect(shown([], [beside, a, below, far])).toEqual([
      "beside",
      "below",
      "far",
    ]);
    // A label that is always drawn takes its room first, and is drawn even
    // where it covers another that is always drawn. `across` would cover
    // both.
    const across = site("across", 30, 4);
    expect(shown([beside, a], [across, below, far])).toEqual([
      "beside",
      "a",
      "below",
      "far",
    ]);
    expect(shown([], [across, below, far])).toEqual(["across", "far"]);
    // A label hides no vertex as busy as its own. `under` lies where the
    // label of `over` would: of two equal counts the label that covers the
    // other's vertex is not drawn, though its vertex is offered first.
    const over = (flowCount: number) => site("over", 0, 0, 60, 3, flowCount);
    const under = site("under", 40, 0, 60, 3, 4);
    expect(shown([], [over(4), under])).toEqual(["under"]);
    // The busier vertex's label is drawn over the lesser vertex, whose own
    // label would then cover it.
    expect(shown([], [over(5), under])).toEqual(["over"]);
    // A label that is always drawn is drawn whatever it covers.
    expect(shown([over(1)], [under])).toEqual(["over"]);
    // A vertex is covered where a part of its shape lies under the label,
    // and not where it stands just clear of it. Neither label meets the
    // other here.
    const busier = (y: number) => site("busier", 68, y, 60, 3, 9);
    expect(shown([], [busier(10.5), over(1)])).toEqual(["busier"]);
    expect(shown([], [busier(11.5), over(1)])).toEqual(["busier", "over"]);
    // Where no label meets the region's edge, moving the view moves every
    // label alike and changes none of them.
    const moved = (by: number) =>
      [a, beside, below, far].map((each) => ({
        ...each,
        x: each.x + by,
        y: each.y - 3 * by,
      }));
    for (const by of [-70_000.5, -31, 17.25, 90_000])
      expect(shown([], moved(by))).toEqual(["a", "below", "far"]);
  });

  it("lays a label to the right of its vertex, to the left where the region cuts it on the right and holds it on the left, and off the selected vertex's ring", () => {
    // A label begins where a ring of its vertex would end, on either side.
    const each = site("a", 100, 50, 60, 10);
    const right = graphDrawingLabelBox(each, "right");
    expect(right).toEqual({ minX: 114, maxX: 178, minY: 42, maxY: 58 });
    expect(right.minX).toBe(100 + 10 + graphDrawingRingReach);
    const left = graphDrawingLabelBox(each, "left");
    expect(left).toEqual({ minX: 22, maxX: 86, minY: 42, maxY: 58 });
    expect(left.maxX).toBe(100 - 10 - graphDrawingRingReach);

    const side = (x: number, y: number, width = 400, height = 300) =>
      graphDrawingLabelSide(site("a", x, y, 60, 10), { width, height });
    // The label ends 78 past its vertex's center.
    expect(side(200, 150)).toBe("right");
    expect(side(322, 150)).toBe("right");
    expect(side(322.5, 150)).toBe("left");
    expect(side(400, 150)).toBe("left");
    // Neither side holds it: the region is too narrow, its upper or lower
    // edge cuts it, or its vertex has left the region.
    expect(side(77.5, 150, 155)).toBe("right");
    expect(side(78, 150, 155)).toBe("left");
    expect(side(350, 8)).toBe("left");
    expect(side(350, 7.5)).toBe("right");
    expect(side(350, 292)).toBe("left");
    expect(side(350, 292.5)).toBe("right");
    expect(side(414, 150)).toBe("left");
    expect(side(414.5, 150)).toBe("right");

    // A label takes its room on the side it lies on, always drawn or not:
    // `edge` lies to the left and covers there what the label of `inner`
    // would, which reaches the right.
    const region = { width: 400, height: 300 };
    const edge = site("edge", 380, 150);
    const inner = site("inner", 270, 150);
    expect([...graphDrawingLabels([], [edge, inner], null, region)]).toEqual([
      ["edge", "left"],
    ]);
    expect([...graphDrawingLabels([edge], [inner], null, region)]).toEqual([
      ["edge", "left"],
    ]);
    expect([...graphDrawingLabels([], [inner, edge], null, region)]).toEqual([
      ["inner", "right"],
    ]);

    // No other label covers a part of the selected vertex's ring, whichever
    // way it is shown; the selected vertex's own label begins at its end.
    const selected = site("selected", 30, 0, 60, 8, 1);
    const near = site("near", -50, 0);
    const clear = site("clear", 0, 200);
    expect(shown([], [near, clear])).toEqual(["near", "clear"]);
    expect(shown([], [near, clear], selected)).toEqual(["clear"]);
    expect(shown([selected, near], [clear], selected)).toEqual([
      "selected",
      "clear",
    ]);
    // The ring is a circle 4 px beyond the vertex, not the box about it: a
    // label that ends in the box's corner covers none of it.
    const ringed = (x: number, y: number) =>
      shown([], [site("near", x, y, 60, 3)], selected);
    // This label ends 71 past its vertex's center, 8 below it.
    expect(ringed(30 - 12 - 71, 0)).toEqual(["near"]);
    expect(ringed(30 - 11.5 - 71, 0)).toEqual([]);
    expect(ringed(30 - 9 - 71, -8 - 9)).toEqual(["near"]);
    expect(ringed(30 - 8 - 71, -8 - 8)).toEqual([]);
  });

  it("lays a vertex's loops side by side towards the middle of the drawing, as far as their lines need and clear of its other lines", () => {
    const degrees = (radians: number) =>
      Math.round((((radians * 180) / Math.PI) % 360) + 360) % 360;
    const middle = { x: 0, y: 0 };
    const corner = (x: number, y: number) => ({ x, y, diameter: 20 });
    const angles = (
      x: number,
      y: number,
      widths: readonly number[],
      others: readonly number[] = [],
    ) =>
      graphDrawingLoops(
        corner(x, y),
        middle,
        widths,
        others.map((angle) => (angle * Math.PI) / 180),
      ).map(({ angle }) => degrees(angle));

    // A loop reaches 11 widths of its line beyond the vertex's edge, and one
    // that shares its vertex is narrower. `y` runs upwards.
    const [alone] = graphDrawingLoops(corner(50, 50), middle, [4], []);
    expect(alone?.reach).toBe(10 + 44);
    expect(degrees(alone?.opening ?? 0)).toBe(50);
    const shared = graphDrawingLoops(corner(50, 50), middle, [4, 8, 1], []);
    expect(shared.map(({ reach }) => reach)).toEqual([54, 98, 21]);
    for (const { opening } of shared) expect(degrees(opening)).toBe(30);

    // From each quarter of the drawing the loops lie towards its middle: first
    // below or above the vertex, then towards the middle's side. Two beside
    // each other are farther apart than they are wide.
    expect(angles(50, 50, [4, 4, 4])).toEqual([270, 220, 170]);
    expect(angles(-50, 50, [4, 4, 4])).toEqual([270, 320, 10]);
    expect(angles(50, -50, [4, 4, 4])).toEqual([90, 140, 190]);
    expect(angles(-50, -50, [4, 4, 4])).toEqual([90, 40, 350]);

    // A loop turns to where it lies farthest from its vertex's other lines, by
    // 50 degrees at most: its near side is then 15 degrees from the middle of
    // a label.
    expect(angles(50, 50, [4], [0])).toEqual([220]);
    expect(angles(50, 50, [4], [270])).toEqual([220]);
    expect(angles(50, 50, [4], [280])).toEqual([220]);
    expect(angles(50, 50, [4], [225])).toEqual([270]);
    expect(angles(50, 50, [4], [270, 180])).toEqual([230]);
    expect(angles(-50, -50, [4], [90])).toEqual([40]);
    // Two turn by 10 at most, and three have no room to turn.
    expect(angles(50, 50, [4, 4], [270])).toEqual([260, 210]);
    expect(angles(50, 50, [4, 4, 4], [270])).toEqual([270, 220, 170]);
  });

  describe("as the library evaluates them", () => {
    // The library reads constants of the browser's graphics class as its
    // modules load. No graphics are used here.
    let library: typeof import("sigma/types");
    beforeAll(async () => {
      vi.stubGlobal("WebGL2RenderingContext", class {});
      library = await import("sigma/types");
    });
    afterAll(() => vi.unstubAllGlobals());

    const few = graphDrawingScale(index(3, 7));
    const many = graphDrawingScale(index(1_001, 1_001));
    const graph = new Graph();
    const atRest = {
      isHovered: false,
      isLabelHovered: false,
      isHidden: false,
      isHighlighted: false,
    };
    const view = (selection: boolean) => ({
      ...graphDrawingViewState,
      selection,
      isIdle: true,
      isPanning: false,
      isZooming: false,
      isDragging: false,
      hasHovered: false,
      hasHighlighted: false,
    });
    const vertex = (
      scale: typeof few,
      state: Partial<typeof graphDrawingVertexState & typeof atRest>,
      selection: boolean,
    ) =>
      library.evaluateNodeStyle(
        graphDrawingStyles(scale, 1).nodes,
        { x: 0, y: 0, diameter: 20, label: "192.0.2.1" },
        { ...graphDrawingVertexState, ...atRest, isDragged: false, ...state },
        view(selection),
        graph,
      );
    const line = (
      scale: typeof few,
      state: Partial<typeof graphDrawingLineState & typeof atRest>,
      selection: boolean,
      directed = true,
      loop: GraphDrawingLoop | null = null,
    ) =>
      library.evaluateEdgeStyle(
        graphDrawingStyles(scale, 1).edges,
        { width: 4, directed, loop },
        {
          ...graphDrawingLineState,
          ...atRest,
          parallelIndex: 0,
          parallelCount: 1,
          ...state,
        },
        view(selection),
        graph,
      );
    const flags = [false, true];

    it("paints every state of a vertex and a line from the tokens, with every color-bearing default replaced", () => {
      const tokens = new Set<string>([
        ink,
        inkMuted,
        inkSubtle,
        inkTertiary,
        surface,
      ]);
      const color = /^(#|rgb|hsl|transparent$)/u;
      let seen = 0;
      const check = (shown: object) => {
        for (const [name, value] of Object.entries(shown)) {
          if (typeof value !== "string" || !color.test(value)) continue;
          seen += 1;
          expect(tokens.has(value), `${name} is ${value}`).toBe(true);
        }
      };
      for (const scale of [few, many])
        for (const selected of flags)
          for (const joined of flags)
            for (const pointed of flags)
              for (const selection of flags) {
                for (const label of ["none", "placed", "pointed"] as const)
                  for (const labelSide of ["right", "left"] as const)
                    check(
                      vertex(
                        scale,
                        { selected, joined, pointed, label, labelSide },
                        selection,
                      ),
                    );
                for (const directed of flags)
                  check(
                    line(
                      scale,
                      { selected, joined, pointed },
                      selection,
                      directed,
                    ),
                  );
              }
      // A vertex gives its fill, its label, the label's backdrop and the
      // three colors of its ring; a line its own and a label's.
      expect(seen).toBe(2 * 16 * (2 * 3 * 6 + 2 * 2));
      expect(graphDrawingStyles(few, 1).stage.background).toBe(surface);
      // Each mark color is told from the surface, and a label is read on it.
      for (const mark of [ink, inkMuted, inkSubtle, inkTertiary])
        expect(contrast(mark, surface)).toBeGreaterThanOrEqual(3);
      expect(contrast(ink, surface)).toBeGreaterThanOrEqual(4.5);
    });

    it("mutes the marks not joined to a selection, raises the selected and the pointed-at, and keeps a faint line whole while it is either or joined", () => {
      // At rest: the diameter and width the counts give, half a CSS px of
      // smoothing and a doubling away from the library's sizes.
      expect(vertex(few, {}, false)).toMatchObject({
        size: 10.5,
        color: inkMuted,
        depth: "nodes",
        labelVisibility: "hidden",
        backdropVisibility: "hidden",
      });
      expect(line(few, {}, false)).toMatchObject({
        size: 8,
        color: inkSubtle,
        opacity: 1,
        depth: "edges",
        head: "arrow",
      });
      // A loop reaches as far in every state, in the library's sizes.
      const loop = { reach: 54, angle: 2, opening: 0.5 };
      for (const state of [{}, { selected: true }, { pointed: true }])
        for (const selection of flags)
          expect(line(few, state, selection, true, loop)).toMatchObject({
            loopReach: 108,
            loopAngle: 2,
            loopOpening: 0.5,
          });
      // A line of unknown direction has no arrowhead at either end.
      expect(line(few, {}, false, false)).toMatchObject({
        head: "none",
        tail: "none",
      });

      // Under a selection a mark not joined to it is muted: the least size,
      // beneath the others. A joined mark keeps its color and size.
      expect(vertex(few, {}, true)).toMatchObject({
        size: 3.5,
        color: inkTertiary,
        depth: "mutedNodes",
      });
      expect(line(few, {}, true)).toMatchObject({
        size: 2,
        color: inkTertiary,
        depth: "mutedEdges",
      });
      expect(vertex(few, { joined: true }, true)).toMatchObject({
        size: 10.5,
        color: inkMuted,
        depth: "nodes",
      });
      expect(line(few, { joined: true }, true)).toMatchObject({
        size: 8,
        color: inkSubtle,
        depth: "edges",
      });
      // The selected vertex keeps its size and gains its ring; the selected
      // line is 2 CSS px wider. Both differ from rest by more than color.
      expect(vertex(few, { selected: true }, true)).toMatchObject({
        size: 10.5,
        color: ink,
        depth: "topNodes",
        backdropVisibility: "visible",
        backdropBorderColor: ink,
      });
      expect(line(few, { selected: true }, true)).toMatchObject({
        size: 12,
        color: ink,
        depth: "topEdges",
      });
      // The mark under the pointer changes color and is raised; its size is
      // the one it had, muted or not.
      expect(vertex(few, { pointed: true }, false)).toMatchObject({
        size: 10.5,
        color: ink,
        depth: "topNodes",
        backdropVisibility: "hidden",
      });
      expect(vertex(few, { pointed: true }, true)).toMatchObject({
        size: 3.5,
        color: ink,
        depth: "topNodes",
      });
      expect(line(few, { pointed: true }, true)).toMatchObject({
        size: 2,
        color: ink,
        depth: "topEdges",
      });

      // The library's own hover state changes nothing: it does not follow the
      // rule for which mark is under the pointer.
      for (const selection of flags) {
        expect(vertex(few, { isHovered: true }, selection)).toEqual(
          vertex(few, {}, selection),
        );
        expect(line(many, { isHovered: true }, selection)).toEqual(
          line(many, {}, selection),
        );
      }

      // A label is shown where it was placed, above the others where it is
      // pointed at, and in every case beneath the selected vertex's ring.
      expect(vertex(few, { label: "placed" }, false)).toMatchObject({
        label: "192.0.2.1",
        labelVisibility: "visible",
        labelPosition: "right",
        labelDepth: "labels",
        labelColor: ink,
        labelBackgroundColor: surface,
      });
      expect(
        vertex(few, { label: "placed", labelSide: "left" }, false)
          .labelPosition,
      ).toBe("left");
      expect(vertex(few, { label: "pointed" }, false).labelDepth).toBe(
        "pointedLabels",
      );
      const layer = (name: (typeof graphDrawingLayers)[number]) =>
        graphDrawingLayers.indexOf(name);
      expect(layer("mutedEdges")).toBeLessThan(layer("mutedNodes"));
      expect(layer("mutedNodes")).toBeLessThan(layer("edges"));
      expect(layer("topEdges")).toBeLessThan(layer("nodes"));
      expect(layer("nodes")).toBeLessThan(layer("labels"));
      expect(layer("labels")).toBeLessThan(layer("pointedLabels"));
      expect(layer("pointedLabels")).toBeLessThan(layer("topNodes"));

      // Above 1,000 lines a line is faint, and whole while it is selected,
      // pointed at or joined to the selection. A vertex is never faint.
      expect(line(many, {}, false).opacity).toBe(0.25);
      expect(line(many, {}, true).opacity).toBe(0.25);
      expect(line(many, { selected: true }, true).opacity).toBe(1);
      expect(line(many, { pointed: true }, false).opacity).toBe(1);
      expect(line(many, { joined: true }, true).opacity).toBe(1);
      for (const selection of flags)
        for (const joined of flags)
          expect(vertex(many, { joined }, selection).opacity).toBe(1);
    });
  });
});
