import { cartularyDesignTokenVars } from "@cartulary/ui-contracts";
import Graph from "graphology";
import {
  type CSSProperties,
  type KeyboardEvent,
  type RefObject,
  useEffect,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import Sigma from "sigma";
import {
  layerFill,
  layerPlain,
  pathCurved,
  pathLine,
  sdfCircle,
} from "sigma/rendering";
import type { CameraState } from "sigma/types";
import type { GraphResultIndex } from "../networkFlowGraphObjects";
import { GraphDrawingPending } from "./GraphDrawingPending";
import {
  type GraphDrawingPositions,
  graphDrawingArrangement,
} from "./graphDrawingArrangement";
import {
  type GraphDrawingEmphasis,
  graphDrawingEmphasis,
} from "./graphDrawingEmphasis";
import {
  type GraphDrawingLabelSide,
  type GraphDrawingLabelSite,
  graphDrawingLabelMargin,
  graphDrawingLabelOrder,
  graphDrawingLabels,
  graphDrawingLabelTextSize,
} from "./graphDrawingLabels";
import { arrangeGraphDrawing } from "./graphDrawingLayout";
import {
  type GraphDrawingLoop,
  graphDrawingArrowhead,
  graphDrawingLoopPath,
  graphDrawingLoops,
} from "./graphDrawingLineShapes";
import {
  type GraphDrawingLine,
  type GraphDrawingModel,
  graphDrawingCount,
} from "./graphDrawingModel";
import {
  graphDrawingHitReach,
  graphDrawingPointerLayerOffset,
  graphDrawingVertexAt,
} from "./graphDrawingPointer";
import {
  type GraphDrawingScale,
  graphDrawingDiameter,
  graphDrawingScale,
  graphDrawingWidth,
} from "./graphDrawingScale";
import type { GraphDrawingMemory } from "./graphDrawingSession";
import {
  type GraphDrawingLabelState,
  type GraphDrawingLineMark,
  type GraphDrawingVertexMark,
  graphDrawingLabelFont,
  graphDrawingLayers,
  graphDrawingLineState,
  graphDrawingSelectedLineExtra,
  graphDrawingSizes,
  graphDrawingStyles,
  graphDrawingVertexShown,
  graphDrawingVertexState,
  graphDrawingViewState,
} from "./graphDrawingStyles";

type DrawnGraph = Graph<
  GraphDrawingVertexMark,
  GraphDrawingLineMark,
  {
    /** Its vertices in the order their labels are offered room. */
    labelOrder: readonly string[];
  }
>;
type DrawingSigma = ReturnType<typeof createDrawing>;

export type GraphDrawingSurfaceProps = {
  /**
   * The accepted result: its identity, and all of it, which one layout and
   * one scale of sizes serve.
   */
  readonly identity: string;
  readonly result: GraphResultIndex;
  /** The object set to draw: the result's, or its selected bucket's. */
  readonly model: GraphDrawingModel;
  readonly memory: GraphDrawingMemory;
  /** The selected vertex's projected identifier, and the selected line's key. */
  readonly selectedVertex: string | null;
  readonly selectedLine: string | null;
  readonly description: string;
  readonly regionRef: RefObject<HTMLDivElement | null>;
  /** Receives the command that centers the selected mark. */
  readonly centerPort: RefObject<(() => void) | null>;
  /** Receives the command that fits every mark in the region. */
  readonly fitPort: RefObject<(() => void) | null>;
  readonly onPressVertex: (vertexId: string) => void;
  readonly onPressLine: (lineKey: string) => void;
  readonly onSelectionInView: (inView: boolean) => void;
  /** The graphics context was lost, or the layout failed. */
  readonly onStopped: () => void;
  readonly onRestored: () => void;
  /** No drawing could be made in this browser. */
  readonly onUnavailable: () => void;
};

/**
 * The drawing of one accepted result (NF-REQ-054h, Design §13.1): its
 * positions, computed once and kept in the panel's memory, then one canvas.
 * This module holds the drawing library, so it loads when a drawing is first
 * shown.
 */
export default function GraphDrawingSurface(props: GraphDrawingSurfaceProps) {
  const { identity, result, memory, onStopped } = props;
  const [positions, setPositions] = useState(() => memory.positions(identity));
  // The library draws a label's glyphs once, from the font as it then is.
  const [fontReady, setFontReady] = useState(() =>
    document.fonts.check(graphDrawingLabelFont),
  );
  useEffect(() => {
    if (fontReady) return;
    let shown = true;
    // A font that cannot be had leaves the labels in the next of its family.
    const ready = () => {
      if (shown) setFontReady(true);
    };
    document.fonts.load(graphDrawingLabelFont).then(ready, ready);
    return () => {
      shown = false;
    };
  }, [fontReady]);
  const scale = useMemo(() => graphDrawingScale(result), [result]);
  const pending = positions === null;
  const input = useRef({ result, onStopped });
  input.current = { result, onStopped };
  useEffect(() => {
    if (!pending) return;
    const layout = arrangeGraphDrawing(
      graphDrawingArrangement(input.current.result),
      (computed) => {
        memory.keep(identity, computed);
        setPositions(computed);
      },
      () => input.current.onStopped(),
    );
    return layout.stop;
  }, [identity, memory, pending]);
  if (positions === null || !fontReady)
    return <GraphDrawingPending count={result.vertices.length} />;
  return <GraphDrawingCanvas {...props} positions={positions} scale={scale} />;
}

const token = cartularyDesignTokenVars;
const milliseconds = (value: string) => Number.parseFloat(value);
const zoomStep = 1.5;
const moveShare = 1 / 8;

/**
 * One Sigma instance on one element, with the marks of one result's scale
 * and the drawing's input.
 */
function createDrawing(
  graph: DrawnGraph,
  element: HTMLElement,
  scale: GraphDrawingScale,
) {
  return new Sigma(graph, element, {
    customNodeState: graphDrawingVertexState,
    customEdgeState: graphDrawingLineState,
    customGraphState: graphDrawingViewState,
    primitives: {
      depthLayers: [...graphDrawingLayers],
      nodes: {
        shapes: [sdfCircle()],
        layers: [layerFill()],
        label: { margin: graphDrawingLabelMargin },
      },
      edges: {
        paths: [pathLine(), pathCurved(), graphDrawingLoopPath()],
        extremities: [graphDrawingArrowhead()],
        layers: [layerPlain()],
        defaultHead: "none",
        defaultTail: "none",
      },
    },
    styles: graphDrawingStyles(scale, window.devicePixelRatio),
    settings: {
      allowInvalidContainer: true,
      enableEdgeEvents: true,
      enableNodeDrag: false,
      enableCameraRotation: false,
      enableCameraMouseRotation: false,
      // A press is a press. Two in quick succession are two presses, not the
      // library's zoom, which would also swallow the second.
      doubleClickTimeout: 0,
      // A mark keeps its size in CSS px at every zoom.
      itemSizesReference: "screen",
      zoomToSizeRatioFunction: () => 1,
      minEdgeThickness: graphDrawingSizes(window.devicePixelRatio).line(
        scale.lineLeast,
      ),
      // The library is asked for the line under the pointer only. Its picking
      // image paints a vertex's margin over the vertex drawn before it, so
      // the drawing finds the vertex itself (`vertexUnder`), and no margin
      // hides a line here. The image has the picture's own resolution, and
      // its padding is twice the reach wanted.
      pickingDownSizingRatio: 1,
      nodePickingPadding: 0,
      edgePickingPadding: 2 * graphDrawingHitReach,
    },
  });
}

function noMarks(): DrawnGraph {
  const graph: DrawnGraph = new Graph({
    multi: true,
    type: "mixed",
    allowSelfLoops: true,
  });
  graph.setAttribute("labelOrder", []);
  return graph;
}

/**
 * Frames the drawing by the whole result and then gives it one object set's
 * marks. The frame comes first: the library places marks as it takes them,
 * by the frame it holds at that moment.
 */
function showMarks(
  sigma: DrawingSigma,
  marks: DrawnGraph,
  positions: GraphDrawingPositions,
) {
  sigma.setCustomBBox(positionsBox(positions));
  sigma.setGraph(marks);
}

/**
 * The marks of one object set at the result's positions and sizes, or null
 * when the set cannot be drawn whole: a line ends at no vertex of the set,
 * which a result of the contract never holds. Each line is added under its
 * own key, so the graph library never draws a key at random.
 */
function drawnGraph(
  model: GraphDrawingModel,
  positions: GraphDrawingPositions,
  scale: GraphDrawingScale,
): DrawnGraph | null {
  const graph = noMarks();
  graph.setAttribute("labelOrder", graphDrawingLabelOrder(model));
  for (const vertex of model.vertices) {
    const at = positions.get(vertex.object.vertex_id);
    if (at === undefined) return null;
    const flowCount = graphDrawingCount(
      vertex.object.properties.flow_row_count,
    );
    graph.addNode(vertex.object.vertex_id, {
      x: at.x,
      y: at.y,
      flowCount,
      diameter: graphDrawingDiameter(scale, flowCount),
      label: vertex.label,
    });
  }
  for (const line of model.lines)
    if (!graph.hasNode(line.first) || !graph.hasNode(line.second)) return null;
  const loops = drawnLoops(model.lines, graph, positions, scale);
  for (const line of model.lines) {
    const mark = {
      width: graphDrawingWidth(scale, line.rowCount),
      directed: line.directed,
      loop: loops.get(line.key) ?? null,
    };
    if (line.directed)
      graph.addDirectedEdgeWithKey(line.key, line.first, line.second, mark);
    else
      graph.addUndirectedEdgeWithKey(line.key, line.first, line.second, mark);
  }
  return graph;
}

/**
 * Where each loop of the drawing lies, by its line's key. A loop is placed for
 * the greatest width it is drawn at, so that selecting it does not move it.
 */
function drawnLoops(
  lines: GraphDrawingModel["lines"],
  graph: DrawnGraph,
  positions: GraphDrawingPositions,
  scale: GraphDrawingScale,
): ReadonlyMap<string, GraphDrawingLoop> {
  const atVertex = new Map<
    string,
    { readonly own: GraphDrawingLine[]; readonly others: number[] }
  >();
  for (const line of lines) {
    if (line.first !== line.second) continue;
    const held = atVertex.get(line.first);
    if (held) held.own.push(line);
    else atVertex.set(line.first, { own: [line], others: [] });
  }
  for (const { first, second } of lines) {
    if (first === second) continue;
    for (const [near, far] of [
      [first, second],
      [second, first],
    ] as const) {
      const from = positions.get(near);
      const to = positions.get(far);
      if (from && to)
        atVertex
          .get(near)
          ?.others.push(Math.atan2(to.y - from.y, to.x - from.x));
    }
  }
  const { x, y } = positionsBox(positions);
  const middle = { x: (x[0] + x[1]) / 2, y: (y[0] + y[1]) / 2 };
  const loops = new Map<string, GraphDrawingLoop>();
  for (const [vertex, { own, others }] of atVertex)
    graphDrawingLoops(
      graph.getNodeAttributes(vertex),
      middle,
      own.map(
        ({ rowCount }) =>
          graphDrawingWidth(scale, rowCount) + graphDrawingSelectedLineExtra,
      ),
      others,
    ).forEach((loop, index) => {
      const line = own[index];
      if (line) loops.set(line.key, loop);
    });
  return loops;
}

/** The size and layer a vertex is drawn at, by what the drawing now shows. */
function shownVertex(
  drawing: {
    readonly scale: GraphDrawingScale;
    readonly emphasis: GraphDrawingEmphasis | null;
    readonly pointedVertex: string | null;
  },
  key: string,
  diameter: number,
) {
  const { scale, emphasis, pointedVertex } = drawing;
  return graphDrawingVertexShown(
    scale,
    diameter,
    {
      selected: emphasis?.vertex === key,
      joined: emphasis?.joinedVertices.has(key) ?? false,
      pointed: pointedVertex === key,
    },
    emphasis !== null,
  );
}

/** Measures a label's text as the browser sets it, once for each text. */
function labelMeasure(): (text: string) => number {
  const context = document.createElement("canvas").getContext("2d");
  if (context) context.font = graphDrawingLabelFont;
  const widths = new Map<string, number>();
  return (text) => {
    let width = widths.get(text);
    if (width === undefined) {
      // With no context to measure in, a text is taken at its widest.
      width =
        context?.measureText(text).width ??
        text.length * graphDrawingLabelTextSize;
      widths.set(text, width);
    }
    return width;
  };
}

/** How one vertex's label is drawn. */
type ShownLabel = {
  readonly label: GraphDrawingLabelState;
  readonly labelSide: GraphDrawingLabelSide;
};
const noLabels: ReadonlyMap<string, ShownLabel> = new Map();

/** The extent of every position of the result, whichever bucket is drawn. */
function positionsBox(positions: GraphDrawingPositions) {
  let minX = Infinity;
  let maxX = -Infinity;
  let minY = Infinity;
  let maxY = -Infinity;
  for (const { x, y } of positions.values()) {
    minX = Math.min(minX, x);
    maxX = Math.max(maxX, x);
    minY = Math.min(minY, y);
    maxY = Math.max(maxY, y);
  }
  return { x: [minX, maxX], y: [minY, maxY] } as {
    x: [number, number];
    y: [number, number];
  };
}

type Point = { readonly x: number; readonly y: number };

/** Whether the segment from `a` to `b` has a point in the box at the origin. */
function segmentInBox(a: Point, b: Point, width: number, height: number) {
  // Liang-Barsky: the part of the segment inside each of the four edges.
  let from = 0;
  let to = 1;
  const clip = (delta: number, room: number) => {
    if (delta === 0) return room >= 0;
    const at = room / delta;
    if (delta < 0) from = Math.max(from, at);
    else to = Math.min(to, at);
    return from <= to;
  };
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  return (
    clip(-dx, a.x) &&
    clip(dx, width - a.x) &&
    clip(-dy, a.y) &&
    clip(dy, height - a.y)
  );
}

/**
 * Runs `change` whenever the screen's pixels per CSS px change, as they do
 * when the window moves to another screen, until `ended`.
 */
function followPixelRatio(ended: AbortSignal, change: () => void) {
  // A query holds for one ratio, so each change needs the next query.
  const ratio = window.matchMedia(
    `(resolution: ${window.devicePixelRatio}dppx)`,
  );
  ratio.addEventListener(
    "change",
    () => {
      followPixelRatio(ended, change);
      change();
    },
    { once: true, signal: ended },
  );
}

/**
 * Lays the library's pointer layer over the picture on the screen and returns
 * its box, from which every mark's pointer is measured. The library sets the
 * layer's size and leaves its place, and the page can move the region without
 * a word to the drawing, so this comes before each measure.
 */
function pointerLayerBox(sigma: DrawingSigma, canvas: HTMLElement): DOMRect {
  const { left, top } = canvas.getBoundingClientRect();
  const ratio = window.devicePixelRatio;
  const layer = sigma.getMouseLayer();
  layer.style.left = `${graphDrawingPointerLayerOffset(left, ratio)}px`;
  layer.style.top = `${graphDrawingPointerLayerOffset(top, ratio)}px`;
  return layer.getBoundingClientRect();
}

function reducedMotion(): boolean {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function GraphDrawingCanvas({
  model,
  positions,
  scale,
  selectedVertex,
  selectedLine,
  description,
  regionRef,
  centerPort,
  fitPort,
  onPressVertex,
  onPressLine,
  onSelectionInView,
  onStopped,
  onRestored,
  onUnavailable,
}: GraphDrawingSurfaceProps & {
  readonly positions: GraphDrawingPositions;
  readonly scale: GraphDrawingScale;
}) {
  const container = useRef<HTMLDivElement | null>(null);
  const drawing = useRef<{
    readonly sigma: DrawingSigma;
    readonly scale: GraphDrawingScale;
    readonly measure: (text: string) => number;
    model: GraphDrawingModel;
    vertex: string | null;
    line: string | null;
    /** What was last reported; null before the first report. */
    inView: boolean | null;
    /** What the selection picks out of the marks shown, or null for nothing. */
    emphasis: GraphDrawingEmphasis | null;
    /** Where the pointer is on the canvas, in client CSS px; null while off it. */
    pointer: Point | null;
    /** The line the library last found the pointer on. */
    lineUnder: string | null;
    /** The mark drawn as under the pointer: a vertex, a line or neither. */
    pointedVertex: string | null;
    pointedLine: string | null;
    /** The vertices whose labels are shown. */
    labels: ReadonlyMap<string, ShownLabel>;
    /** The view and size the labels were chosen for; null to choose again. */
    labelView: string | null;
  } | null>(null);
  const descriptionId = useId();
  const current = useRef({
    model,
    selectedVertex,
    selectedLine,
    onPressVertex,
    onPressLine,
    onSelectionInView,
    onStopped,
    onRestored,
    onUnavailable,
  });
  current.current = {
    model,
    selectedVertex,
    selectedLine,
    onPressVertex,
    onPressLine,
    onSelectionInView,
    onStopped,
    onRestored,
    onUnavailable,
  };

  /** Reports whether the selection shown is in view, when that changes. */
  const reportInView = useRef(() => {
    const held = drawing.current;
    if (held === null) return;
    const { sigma, vertex, line } = held;
    const graph = sigma.getGraph();
    const at = (key: string) => {
      const { x, y } = graph.getNodeAttributes(key);
      return sigma.graphToViewport({ x, y });
    };
    /** A line's other end from its first; a loop's is its far point. */
    const farEnd = (key: string) => {
      const { loop } = graph.getEdgeAttributes(key);
      const end = at(graph.target(key));
      return loop === null
        ? end
        : {
            x: end.x + loop.reach * Math.cos(loop.angle),
            y: end.y - loop.reach * Math.sin(loop.angle),
          };
    };
    const { width, height } = sigma.getDimensions();
    const inView =
      vertex !== null && graph.hasNode(vertex)
        ? segmentInBox(at(vertex), at(vertex), width, height)
        : line !== null && graph.hasEdge(line)
          ? segmentInBox(at(graph.source(line)), farEnd(line), width, height)
          : true;
    if (held.inView !== inView) {
      held.inView = inView;
      current.current.onSelectionInView(inView);
    }
  }).current;
  /**
   * Takes the selection off the marks shown. The library keeps a mark's state
   * for as long as marks of its key are shown, across object sets too.
   */
  const clearSelection = useRef(() => {
    const held = drawing.current;
    if (held === null) return;
    const { sigma, emphasis } = held;
    if (emphasis !== null) {
      const off = { selected: false, joined: false };
      sigma.setNodesState(
        [...emphasis.joinedVertices].concat(emphasis.vertex ?? []),
        off,
      );
      sigma.setEdgesState(
        [...emphasis.joinedLines].concat(emphasis.line ?? []),
        off,
      );
      sigma.setGraphState({ selection: false });
    }
    held.emphasis = null;
    held.vertex = null;
    held.line = null;
    held.labelView = null;
  }).current;
  /** Shows a selection on its marks and on the marks joined to them. */
  const showSelection = useRef((vertex: string | null, line: string | null) => {
    const held = drawing.current;
    if (held === null) return;
    if (held.vertex !== vertex || held.line !== line) {
      clearSelection();
      const { sigma } = held;
      const emphasis = graphDrawingEmphasis(held.model, vertex, line);
      if (emphasis !== null) {
        if (emphasis.vertex !== null)
          sigma.setNodeState(emphasis.vertex, { selected: true });
        if (emphasis.line !== null)
          sigma.setEdgeState(emphasis.line, { selected: true });
        sigma.setNodesState([...emphasis.joinedVertices], { joined: true });
        sigma.setEdgesState([...emphasis.joinedLines], { joined: true });
        sigma.setGraphState({ selection: true });
      }
      held.emphasis = emphasis;
      held.vertex = vertex;
      held.line = line;
    }
    reportInView();
  }).current;
  /**
   * The vertex that answers at a point of the canvas, as it is now drawn. The
   * point is measured from the library's pointer layer.
   */
  const vertexUnder = useRef((point: Point): string | null => {
    const held = drawing.current;
    if (held === null) return null;
    const { sigma } = held;
    // Distances are measured in CSS px from the graph's own origin: the view
    // is moved and zoomed and never turned, so one factor serves both axes.
    const unit = sigma.getGraphToViewportRatio();
    const at = sigma.viewportToGraph(point);
    const circles = sigma.getGraph().mapNodes((key, mark) => {
      const shown = shownVertex(held, key, mark.diameter);
      return {
        key,
        x: mark.x * unit,
        y: mark.y * unit,
        radius: shown.diameter / 2,
        layer: graphDrawingLayers.indexOf(shown.layer),
      };
    });
    return graphDrawingVertexAt(circles, { x: at.x * unit, y: at.y * unit });
  }).current;
  /** Draws a mark as the one under the pointer, in place of the one before. */
  const showPointed = useRef((vertex: string | null, line: string | null) => {
    const held = drawing.current;
    if (held === null) return;
    const { sigma, pointedVertex, pointedLine } = held;
    if (vertex === pointedVertex && line === pointedLine) return;
    if (vertex !== pointedVertex) {
      if (pointedVertex !== null)
        sigma.setNodeState(pointedVertex, { pointed: false });
      if (vertex !== null) sigma.setNodeState(vertex, { pointed: true });
    }
    if (line !== pointedLine) {
      if (pointedLine !== null)
        sigma.setEdgeState(pointedLine, { pointed: false });
      if (line !== null) sigma.setEdgeState(line, { pointed: true });
    }
    held.pointedVertex = vertex;
    held.pointedLine = line;
    held.labelView = null;
  }).current;
  /**
   * Finds the mark under the pointer again, by the rule a press follows. The
   * pointer moves over the marks, and the marks move under a still pointer.
   */
  const followPointer = useRef(() => {
    const held = drawing.current;
    const element = container.current;
    if (held === null || element === null) return;
    const { sigma, pointer, lineUnder } = held;
    if (pointer === null) {
      showPointed(null, null);
      return;
    }
    const box = pointerLayerBox(sigma, element);
    const vertex = vertexUnder({
      x: pointer.x - box.left,
      y: pointer.y - box.top,
    });
    // The line the library found may have been replaced since.
    const line =
      vertex === null &&
      lineUnder !== null &&
      sigma.getGraph().hasEdge(lineUnder) &&
      sigma.getEdgeState(lineUnder).isHovered
        ? lineUnder
        : null;
    showPointed(vertex, line);
  }).current;
  /** Takes every label off, before the marks they belong to are replaced. */
  const clearLabels = useRef(() => {
    const held = drawing.current;
    if (held === null) return;
    held.sigma.setNodesState([...held.labels.keys()], { label: "none" });
    held.labels = noLabels;
    held.labelView = null;
  }).current;
  /**
   * Chooses the labels for the frame just drawn, where its view, its size,
   * its selection or the marks under the pointer differ from the frame the
   * labels were last chosen for. A label may change sides as its vertex nears
   * the region's edge, so moving the view alone chooses them again.
   */
  const chooseLabels = useRef(() => {
    const held = drawing.current;
    if (held === null) return;
    const { sigma, emphasis } = held;
    const { width, height } = sigma.getDimensions();
    const { x, y, ratio } = sigma.getCamera().getState();
    const view = `${x} ${y} ${ratio} ${width} ${height}`;
    if (held.labelView === view) return;
    held.labelView = view;
    const graph = sigma.getGraph();
    // The view is moved and zoomed and never turned, so one origin and one
    // factor along each axis place every vertex.
    const origin = sigma.graphToViewport({ x: 0, y: 0 });
    const unit = sigma.graphToViewport({ x: 1, y: 1 });
    // The library places a label from the size it holds for its vertex.
    const sizes = graphDrawingSizes(window.devicePixelRatio);
    const site = (key: string): GraphDrawingLabelSite => {
      const mark = graph.getNodeAttributes(key);
      return {
        key,
        x: origin.x + mark.x * (unit.x - origin.x),
        y: origin.y + mark.y * (unit.y - origin.y),
        radius: sizes.vertex(shownVertex(held, key, mark.diameter).diameter),
        flowCount: mark.flowCount,
        textWidth: held.measure(mark.label),
      };
    };
    const sites = (keys: readonly (string | null)[]) =>
      keys.flatMap((key) =>
        key !== null && graph.hasNode(key) ? [site(key)] : [],
      );
    const ends = (line: string | null) =>
      line !== null && graph.hasEdge(line)
        ? [graph.source(line), graph.target(line)]
        : [];
    const pointed = sites([held.pointedVertex, ...ends(held.pointedLine)]);
    const selected = sites([
      emphasis?.vertex ?? null,
      ...ends(emphasis?.line ?? null),
    ]);
    const drawn = graphDrawingLabels(
      [...selected, ...pointed],
      graph.getAttribute("labelOrder").map(site),
      sites([emphasis?.vertex ?? null])[0] ?? null,
      { width, height },
    );
    const above = new Set(pointed.map(({ key }) => key));
    const labels = new Map<string, ShownLabel>();
    for (const [key, labelSide] of drawn)
      labels.set(key, {
        label: above.has(key) ? "pointed" : "placed",
        labelSide,
      });
    const off = [...held.labels.keys()].filter((key) => !labels.has(key));
    if (off.length > 0) sigma.setNodesState(off, { label: "none" });
    for (const label of ["placed", "pointed"] as const)
      for (const labelSide of ["right", "left"] as const) {
        const changed: string[] = [];
        for (const [key, shown] of labels) {
          if (shown.label !== label || shown.labelSide !== labelSide) continue;
          const before = held.labels.get(key);
          if (before?.label !== label || before.labelSide !== labelSide)
            changed.push(key);
        }
        if (changed.length > 0)
          sigma.setNodesState(changed, { label, labelSide });
      }
    held.labels = labels;
  }).current;
  /** Has the labels chosen again once the next frame is drawn. */
  const staleLabels = useRef(() => {
    const held = drawing.current;
    if (held === null) return;
    held.labelView = null;
    held.sigma.scheduleRender();
  }).current;

  // Where the view is going while a move of its own is under way. A second
  // key adds to that, so quick presses each count in full.
  const goal = useRef<CameraState | null>(null);
  /** Moves the view at once under reduced motion, otherwise within the token. */
  const moveView = useRef(
    (
      change: (from: CameraState, sigma: DrawingSigma) => Partial<CameraState>,
    ) => {
      const sigma = drawing.current?.sigma;
      if (!sigma) return;
      const camera = sigma.getCamera();
      const from = goal.current ?? camera.getState();
      const to = { ...from, ...change(from, sigma) };
      if (reducedMotion()) {
        goal.current = null;
        camera.setState(to);
        return;
      }
      goal.current = to;
      void camera
        .animate(to, {
          duration: milliseconds(token["--ct-motion-duration-normal"]),
        })
        .then(() => {
          if (goal.current === to) goal.current = null;
        });
    },
  ).current;

  // One drawing for this canvas. It ends with the canvas.
  useLayoutEffect(() => {
    const element = container.current;
    if (element === null) return;
    const marks = drawnGraph(current.current.model, positions, scale);
    if (marks === null) {
      current.current.onStopped();
      return;
    }
    let sigma: DrawingSigma;
    try {
      sigma = createDrawing(noMarks(), element, scale);
    } catch {
      // The browser gave no graphics context for the canvas.
      current.current.onUnavailable();
      return;
    }
    // The whole result frames every bucket, so a vertex keeps its place.
    showMarks(sigma, marks, positions);
    const held = {
      sigma,
      scale,
      measure: labelMeasure(),
      model: current.current.model,
      vertex: null,
      line: null,
      inView: null,
      emphasis: null,
      pointer: null as Point | null,
      lineUnder: null as string | null,
      pointedVertex: null,
      pointedLine: null,
      labels: noLabels,
      labelView: null,
    };
    drawing.current = held;
    // The library tells a press from a drag, and which line it was on. The
    // vertex is the drawing's to find, wherever the library places the press.
    const press = (point: Point, line: string | null) => {
      const vertex = vertexUnder(point);
      if (vertex !== null) current.current.onPressVertex(vertex);
      else if (line !== null) current.current.onPressLine(line);
    };
    sigma.on("clickNode", ({ event }) => press(event, null));
    sigma.on("clickEdge", ({ event, edge }) => press(event, edge));
    sigma.on("clickStage", ({ event }) => press(event, null));
    sigma.on("enterEdge", ({ edge }) => {
      held.lineUnder = edge;
      followPointer();
    });
    sigma.on("leaveEdge", ({ edge }) => {
      if (held.lineUnder === edge) held.lineUnder = null;
      followPointer();
    });
    const listening = new AbortController();
    const pointer = (at: Point | null) => {
      held.pointer = at;
      followPointer();
    };
    // In the capture phase, so that the library's layer is in place before the
    // library measures the event from it.
    for (const type of ["pointermove", "pointerdown"] as const)
      element.addEventListener(
        type,
        ({ clientX, clientY }) => pointer({ x: clientX, y: clientY }),
        { capture: true, signal: listening.signal },
      );
    // The browser gives a turn of the wheel in whole CSS px, so the pointer's
    // place stays the one of its last move.
    element.addEventListener("wheel", () => pointerLayerBox(sigma, element), {
      capture: true,
      passive: true,
      signal: listening.signal,
    });
    for (const type of ["pointerleave", "pointercancel"] as const)
      element.addEventListener(type, () => pointer(null), {
        signal: listening.signal,
      });
    sigma.on("afterRender", () => {
      followPointer();
      chooseLabels();
    });
    sigma.on("webglContextLost", () => current.current.onStopped());
    sigma.on("webglContextRestored", () => current.current.onRestored());
    sigma.getCamera().on("updated", reportInView);
    // Sigma follows the window's size only; the region also changes size
    // when the drawer opens beside it.
    const resized = new ResizeObserver(() => sigma.scheduleRender());
    resized.observe(element);
    // It gives its canvas new pixels only when the region's CSS size changes,
    // and the sizes its styles hold are for one ratio.
    followPixelRatio(listening.signal, () => {
      sigma.resize(true);
      sigma.setStyles(graphDrawingStyles(scale, window.devicePixelRatio));
    });
    centerPort.current = () => {
      const held = drawing.current;
      if (held === null) return;
      const graph = held.sigma.getGraph();
      const framed = (key: string) => held.sigma.getNodeDisplayData(key);
      const ends =
        held.vertex !== null && graph.hasNode(held.vertex)
          ? [framed(held.vertex), framed(held.vertex)]
          : held.line !== null && graph.hasEdge(held.line)
            ? [framed(graph.source(held.line)), framed(graph.target(held.line))]
            : [];
      const [first, second] = ends;
      if (first && second)
        moveView(() => ({
          x: (first.x + second.x) / 2,
          y: (first.y + second.y) / 2,
        }));
    };
    fitPort.current = () => moveView(fitted);
    showSelection(current.current.selectedVertex, current.current.selectedLine);
    return () => {
      centerPort.current = null;
      fitPort.current = null;
      listening.abort();
      resized.disconnect();
      drawing.current = null;
      sigma.kill();
    };
  }, [
    positions,
    scale,
    centerPort,
    fitPort,
    moveView,
    reportInView,
    showSelection,
    vertexUnder,
    followPointer,
    chooseLabels,
  ]);

  // Another object set of the same result, such as another bucket, replaces
  // the marks and keeps the canvas, the view and the positions.
  useLayoutEffect(() => {
    const held = drawing.current;
    if (held === null) return;
    if (held.model !== model) {
      const marks = drawnGraph(model, positions, scale);
      if (marks === null) {
        current.current.onStopped();
        return;
      }
      clearSelection();
      showPointed(null, null);
      clearLabels();
      showMarks(held.sigma, marks, positions);
      held.model = model;
    }
    showSelection(selectedVertex, selectedLine);
    staleLabels();
  }, [
    model,
    positions,
    scale,
    selectedVertex,
    selectedLine,
    showSelection,
    clearSelection,
    showPointed,
    clearLabels,
    staleLabels,
  ]);

  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    const step = {
      ArrowLeft: [-1, 0],
      ArrowRight: [1, 0],
      ArrowUp: [0, -1],
      ArrowDown: [0, 1],
    }[event.key];
    if (step !== undefined)
      moveView((from, sigma) => {
        const { width, height } = sigma.getDimensions();
        // The point that many CSS px from the center, in the view the move
        // starts from, becomes the center.
        const { x, y } = sigma.viewportToFramedGraph(
          {
            x: width / 2 + (step[0] ?? 0) * width * moveShare,
            y: height / 2 + (step[1] ?? 0) * height * moveShare,
          },
          { cameraState: from },
        );
        return { x, y };
      });
    else if (event.key === "+" || event.key === "-")
      moveView(({ ratio }) => ({
        ratio: event.key === "+" ? ratio / zoomStep : ratio * zoomStep,
      }));
    else if (event.key === "0") moveView(fitted);
    else return;
    event.preventDefault();
  };
  // A pointer's own move of the view ends a move of the keys'.
  const ownView = () => {
    goal.current = null;
  };

  // The region takes the keys that move its view, so it is an application
  // to assistive technology; its marks are not controls. The host's bar holds
  // the `Fit` command, so the region has the surface's whole block size.
  return (
    <div
      ref={regionRef}
      role="application"
      aria-label="Graph drawing"
      aria-describedby={descriptionId}
      className="network-flow-graph-drawing"
      style={regionStyle}
      // biome-ignore lint/a11y/noNoninteractiveTabindex: the region is the drawing's one tab stop (Design §13.1).
      tabIndex={0}
      onKeyDown={onKeyDown}
      onPointerDownCapture={ownView}
      onWheelCapture={ownView}
    >
      <div ref={container} style={canvasStyle} />
      <span id={descriptionId} hidden>
        {description}
      </span>
    </div>
  );
}

/** The view that shows every mark in the region. */
const fitted = () => ({ x: 0.5, y: 0.5, ratio: 1 });

const regionStyle = {
  flex: "1 1 0",
  position: "relative",
  minBlockSize: 0,
  minInlineSize: 0,
  background: "var(--ct-colors-surface-1)",
} satisfies CSSProperties;

/** The canvas stays clear of the band the region's focus ring is drawn in. */
const canvasStyle = {
  position: "absolute",
  inset: "var(--ct-component-focus-ring-offset)",
} satisfies CSSProperties;
