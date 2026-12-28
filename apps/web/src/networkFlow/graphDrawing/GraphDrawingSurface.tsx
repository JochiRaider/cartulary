import { cartularyDesignTokenVars } from "@cartulary/ui-contracts";
import Graph from "graphology";
import {
  type CSSProperties,
  type KeyboardEvent,
  type RefObject,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import Sigma from "sigma";
import {
  layerFill,
  layerPlain,
  pathCurved,
  pathLine,
  pathLoop,
  sdfCircle,
} from "sigma/rendering";
import type { CameraState } from "sigma/types";
import { Button } from "../../shared/controls/controls";
import { GraphDrawingPending } from "./GraphDrawingPending";
import {
  type GraphDrawingPositions,
  graphDrawingArrangement,
} from "./graphDrawingArrangement";
import { arrangeGraphDrawing } from "./graphDrawingLayout";
import type { GraphDrawingModel } from "./graphDrawingModel";
import type { GraphDrawingMemory } from "./graphDrawingSession";

type DrawnGraph = Graph<{ x: number; y: number }>;
type DrawingSigma = ReturnType<typeof createDrawing>;

export type GraphDrawingSurfaceProps = {
  /** The accepted result: its identity, and all of it, which one layout serves. */
  readonly identity: string;
  readonly result: Parameters<typeof graphDrawingArrangement>[0];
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
  if (positions === null)
    return <GraphDrawingPending count={result.vertices.length} />;
  return <GraphDrawingCanvas {...props} positions={positions} />;
}

const token = cartularyDesignTokenVars;
const milliseconds = (value: string) => Number.parseFloat(value);
/** Every mark is the least size of Design §13.1's table; counts size none yet. */
const vertexDiameterCssPx = 6;
const lineWidthCssPx = 1;
const selectedLineExtraCssPx = 2;
const ringWidthCssPx = 2;
const ringGapCssPx = 2;
/**
 * The library's sizes are not drawn sizes. It draws a line at half its size,
 * reaches half a picking padding beyond a mark, and draws a vertex one
 * smoothing pixel of the screen short of twice its size. The browser rows
 * measure what is drawn.
 */
const lineSize = (widthCssPx: number) => 2 * widthCssPx;
const vertexSize = (diameterCssPx: number) =>
  diameterCssPx / 2 + 0.5 / window.devicePixelRatio;
/** The ring is measured from the vertex's size, not from its drawn edge. */
const ringReach = (beyondEdgeCssPx: number) =>
  beyondEdgeCssPx - 0.5 / window.devicePixelRatio;
/** The ring is drawn a quarter pixel thinner than its border width. */
const ringSize = (widthCssPx: number) => widthCssPx + 0.25;
/** A mark's hit area reaches 4 CSS px beyond its drawn edge. */
const pickingPadding = 2 * 4;
const zoomStep = 1.5;
const moveShare = 1 / 8;

/** One Sigma instance on one element, with the drawing's marks and input. */
function createDrawing(graph: DrawnGraph, element: HTMLElement) {
  return new Sigma(graph, element, {
    customNodeState: { selected: false as boolean },
    customEdgeState: { selected: false as boolean },
    primitives: {
      nodes: { shapes: [sdfCircle()], layers: [layerFill()] },
      edges: {
        paths: [pathLine(), pathCurved(), pathLoop()],
        layers: [layerPlain()],
        defaultHead: "none",
        defaultTail: "none",
      },
    },
    styles: {
      stage: { background: token["--ct-colors-surface-1"] },
      // A value that changes with the selection is a function of the
      // mark's state.
      nodes: {
        x: { attribute: "x" },
        y: { attribute: "y" },
        size: vertexSize(vertexDiameterCssPx),
        color: (_, { selected }) =>
          token[selected ? "--ct-colors-ink" : "--ct-colors-ink-muted"],
        labelVisibility: "hidden",
        depth: (_, { selected }) => (selected ? "topNodes" : "nodes"),
        // The ring of a selected vertex.
        backdropVisibility: (_, { selected }) =>
          selected ? "visible" : "hidden",
        backdropArea: "node",
        backdropColor: token["--ct-colors-surface-1"],
        backdropBorderColor: token["--ct-colors-ink"],
        backdropBorderWidth: ringSize(ringWidthCssPx),
        backdropPadding: ringReach(ringGapCssPx + ringWidthCssPx),
        backdropCornerRadius: 0,
        backdropShadowBlur: 0,
        backdropShadowColor: token["--ct-colors-surface-1"],
      },
      edges: {
        size: (_, { selected }) =>
          lineSize(lineWidthCssPx + (selected ? selectedLineExtraCssPx : 0)),
        color: (_, { selected }) =>
          token[selected ? "--ct-colors-ink" : "--ct-colors-ink-subtle"],
        parallelPath: "curved",
        selfLoopPath: "loop",
        depth: (_, { selected }) => (selected ? "topEdges" : "edges"),
      },
    },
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
      minEdgeThickness: lineSize(lineWidthCssPx),
      nodePickingPadding: pickingPadding,
      edgePickingPadding: pickingPadding,
    },
  });
}

const noMarks = (): DrawnGraph =>
  new Graph({ multi: true, type: "mixed", allowSelfLoops: true });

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
 * The marks of one object set at the result's positions, or null when the
 * set cannot be drawn whole: a line ends at no vertex of the set, which a
 * result of the contract never holds. Each line is added under its own key,
 * so the graph library never draws a key at random.
 */
function drawnGraph(
  model: GraphDrawingModel,
  positions: GraphDrawingPositions,
): DrawnGraph | null {
  const graph = noMarks();
  for (const vertex of model.vertices) {
    const at = positions.get(vertex.object.vertex_id);
    if (at === undefined) return null;
    graph.addNode(vertex.object.vertex_id, { x: at.x, y: at.y });
  }
  for (const line of model.lines) {
    if (!graph.hasNode(line.first) || !graph.hasNode(line.second)) return null;
    if (line.directed)
      graph.addDirectedEdgeWithKey(line.key, line.first, line.second);
    else graph.addUndirectedEdgeWithKey(line.key, line.first, line.second);
  }
  return graph;
}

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

function reducedMotion(): boolean {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function GraphDrawingCanvas({
  model,
  positions,
  selectedVertex,
  selectedLine,
  description,
  regionRef,
  centerPort,
  onPressVertex,
  onPressLine,
  onSelectionInView,
  onStopped,
  onRestored,
  onUnavailable,
}: GraphDrawingSurfaceProps & { readonly positions: GraphDrawingPositions }) {
  const container = useRef<HTMLDivElement | null>(null);
  const drawing = useRef<{
    readonly sigma: DrawingSigma;
    model: GraphDrawingModel;
    vertex: string | null;
    line: string | null;
    inView: boolean;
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
    const { width, height } = sigma.getDimensions();
    const inView =
      vertex !== null && graph.hasNode(vertex)
        ? segmentInBox(at(vertex), at(vertex), width, height)
        : line !== null && graph.hasEdge(line)
          ? segmentInBox(
              at(graph.source(line)),
              at(graph.target(line)),
              width,
              height,
            )
          : true;
    if (held.inView !== inView) {
      held.inView = inView;
      current.current.onSelectionInView(inView);
    }
  }).current;
  /** Shows a selection on its marks. */
  const showSelection = useRef((vertex: string | null, line: string | null) => {
    const held = drawing.current;
    if (held === null) return;
    const { sigma } = held;
    const graph = sigma.getGraph();
    if (held.vertex !== vertex) {
      if (held.vertex !== null && graph.hasNode(held.vertex))
        sigma.setNodeState(held.vertex, { selected: false });
      if (vertex !== null && graph.hasNode(vertex))
        sigma.setNodeState(vertex, { selected: true });
      held.vertex = vertex;
    }
    if (held.line !== line) {
      if (held.line !== null && graph.hasEdge(held.line))
        sigma.setEdgeState(held.line, { selected: false });
      if (line !== null && graph.hasEdge(line))
        sigma.setEdgeState(line, { selected: true });
      held.line = line;
    }
    reportInView();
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
    const marks = drawnGraph(current.current.model, positions);
    if (marks === null) {
      current.current.onStopped();
      return;
    }
    let sigma: DrawingSigma;
    try {
      sigma = createDrawing(noMarks(), element);
    } catch {
      // The browser gave no graphics context for the canvas.
      current.current.onUnavailable();
      return;
    }
    // The whole result frames every bucket, so a vertex keeps its place.
    showMarks(sigma, marks, positions);
    drawing.current = {
      sigma,
      model: current.current.model,
      vertex: null,
      line: null,
      inView: true,
    };
    sigma.on("clickNode", ({ node }) => current.current.onPressVertex(node));
    sigma.on("clickEdge", ({ edge }) => current.current.onPressLine(edge));
    sigma.on("webglContextLost", () => current.current.onStopped());
    sigma.on("webglContextRestored", () => current.current.onRestored());
    sigma.getCamera().on("updated", reportInView);
    // Sigma follows the window's size only; the region also changes size
    // when the drawer opens beside it.
    const resized = new ResizeObserver(() => sigma.scheduleRender());
    resized.observe(element);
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
    showSelection(current.current.selectedVertex, current.current.selectedLine);
    return () => {
      centerPort.current = null;
      resized.disconnect();
      drawing.current = null;
      sigma.kill();
    };
  }, [positions, centerPort, moveView, reportInView, showSelection]);

  // Another object set of the same result, such as another bucket, replaces
  // the marks and keeps the canvas, the view and the positions.
  useLayoutEffect(() => {
    const held = drawing.current;
    if (held === null) return;
    if (held.model !== model) {
      const marks = drawnGraph(model, positions);
      if (marks === null) {
        current.current.onStopped();
        return;
      }
      showMarks(held.sigma, marks, positions);
      held.model = model;
      held.vertex = null;
      held.line = null;
    }
    showSelection(selectedVertex, selectedLine);
  }, [model, positions, selectedVertex, selectedLine, showSelection]);

  const fitView = () => moveView(() => ({ x: 0.5, y: 0.5, ratio: 1 }));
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
    else if (event.key === "0") fitView();
    else return;
    event.preventDefault();
  };
  // A pointer's own move of the view ends a move of the keys'.
  const ownView = () => {
    goal.current = null;
  };

  return (
    <div style={surfaceStyle}>
      <div style={barStyle}>
        <Button size="compact" tone="secondary" onClick={fitView}>
          Fit
        </Button>
      </div>
      {/* The region takes the keys that move its view, so it is an
          application to assistive technology; its marks are not controls. */}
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
    </div>
  );
}

const surfaceStyle = {
  flex: "1 1 0",
  display: "grid",
  gridTemplateRows: "auto minmax(0, 1fr)",
  minBlockSize: 0,
  minInlineSize: 0,
} satisfies CSSProperties;

const barStyle = {
  display: "flex",
  alignItems: "center",
  gap: "var(--ct-spacing-xs)",
  padding: "var(--ct-spacing-xs) var(--ct-spacing-md)",
  borderBlockEnd: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-1)",
} satisfies CSSProperties;

const regionStyle = {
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
