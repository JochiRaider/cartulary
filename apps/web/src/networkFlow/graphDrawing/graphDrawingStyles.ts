import { cartularyDesignTokenVars } from "@cartulary/ui-contracts";
import type { BaseEdgeState, BaseGraphState, BaseNodeState } from "sigma/types";
import {
  type GraphDrawingLabelSide,
  graphDrawingLabelPadding,
  graphDrawingLabelTextSize,
  graphDrawingRingReach,
} from "./graphDrawingLabels";
import type { GraphDrawingLoop } from "./graphDrawingLineShapes";
import type { GraphDrawingScale } from "./graphDrawingScale";

const token = cartularyDesignTokenVars;

/** What the drawing keeps for each mark, and what the styles read. */
export type GraphDrawingVertexMark = {
  x: number;
  y: number;
  /** Its flow count, and the diameter that count gives it, in CSS px. */
  flowCount: number;
  diameter: number;
  label: string;
};
export type GraphDrawingLineMark = {
  /** The width its row count gives it, in CSS px. */
  width: number;
  directed: boolean;
  /** Where it lies when its two endpoints are one vertex, otherwise null. */
  loop: GraphDrawingLoop | null;
};
/** How a vertex's label is shown: not at all, or above the other labels. */
export type GraphDrawingLabelState = "none" | "placed" | "pointed";
export const graphDrawingVertexState = {
  selected: false as boolean,
  joined: false as boolean,
  /** Whether it is the mark under the pointer. */
  pointed: false as boolean,
  label: "none" as GraphDrawingLabelState,
  labelSide: "right" as GraphDrawingLabelSide,
};
export const graphDrawingLineState = {
  selected: false as boolean,
  joined: false as boolean,
  pointed: false as boolean,
};
/** Whether the drawing shows a selection, which mutes the marks not joined to it. */
export const graphDrawingViewState = { selection: false as boolean };

type VertexState = typeof graphDrawingVertexState & BaseNodeState;
type LineState = typeof graphDrawingLineState & BaseEdgeState;
type ViewState = typeof graphDrawingViewState & BaseGraphState;

/**
 * The order marks and labels are painted in, the first beneath the rest.
 * Muted marks lie beneath every other mark, labels above the marks at rest,
 * and the selected and the pointed-at vertex above the labels, so that no
 * label covers a ring.
 */
export const graphDrawingLayers = [
  "mutedEdges",
  "mutedNodes",
  "edges",
  "topEdges",
  "nodes",
  "labels",
  "pointedLabels",
  "topNodes",
] as const;

/** How much wider a selected line is drawn, in CSS px. */
export const graphDrawingSelectedLineExtra = 2;
const ringWidth = 2;
/** How far inside its size the library draws a vertex's edge, in CSS px. */
const smoothing = 0.5;

/** What the drawing's selection and the pointer make of one mark. */
type MarkState = Pick<
  typeof graphDrawingLineState,
  "selected" | "joined" | "pointed"
>;
/**
 * Neither selected nor joined to the selection the drawing shows. The library's
 * own hover state is not read anywhere: it does not follow Design's rule for
 * which mark is under the pointer.
 */
const muted = (state: MarkState, selection: boolean) =>
  selection && !state.selected && !state.joined;
const raised = (state: MarkState) => state.selected || state.pointed;

/**
 * The diameter a vertex is drawn at, in CSS px, and the layer it lies in. The
 * picture and the search for the vertex under the pointer both read it here.
 * The mark under the pointer changes color and layer only, so that it does
 * not move from under the pointer.
 */
export function graphDrawingVertexShown(
  scale: GraphDrawingScale,
  diameter: number,
  state: MarkState,
  selection: boolean,
) {
  const out = muted(state, selection);
  return {
    diameter: out ? scale.vertexLeast : diameter,
    layer: raised(state)
      ? ("topNodes" as const)
      : out
        ? ("mutedNodes" as const)
        : ("nodes" as const),
  };
}

/**
 * The library's sizes are not drawn sizes. It draws a line at half its size,
 * and so every length measured in that size, such as a loop's reach,
 * and a vertex one CSS px short of twice its size, on every screen; it places
 * a ring and a label from the vertex's size, not from its drawn edge. It
 * takes a ring's reach in pixels of the screen, where every other size here
 * is in CSS px, and draws the ring a quarter pixel of the screen thinner than
 * its border width. The browser rows measure what is drawn.
 */
export function graphDrawingSizes(pixelRatio: number) {
  return {
    line: (length: number) => 2 * length,
    vertex: (diameter: number) => diameter / 2 + smoothing,
    ringReach: pixelRatio * (graphDrawingRingReach - smoothing),
    ringWidth: ringWidth + 0.25 / pixelRatio,
  };
}

const metadata = {
  size: Number.parseFloat(token["--ct-typography-metadata-fontSize"]),
  weight: token["--ct-typography-metadata-fontWeight"],
  family: token["--ct-typography-metadata-fontFamily"],
};
/** A label's font, as the browser's font loading and text measuring take it. */
export const graphDrawingLabelFont = `${metadata.weight} ${metadata.size}px ${metadata.family}`;

/**
 * Every mark's appearance (Design §13.1) for one result's scale, as values
 * of the mark and of its state. The library's own defaults are replaced
 * whole: every color it is given is a token's.
 */
export function graphDrawingStyles(
  scale: GraphDrawingScale,
  pixelRatio: number,
) {
  const sizes = graphDrawingSizes(pixelRatio);
  const ink = token["--ct-colors-ink"];
  const surface = token["--ct-colors-surface-1"];
  return {
    stage: { background: surface },
    nodes: {
      x: { attribute: "x" },
      y: { attribute: "y" },
      size: (
        mark: GraphDrawingVertexMark,
        state: VertexState,
        view: ViewState,
      ) =>
        sizes.vertex(
          graphDrawingVertexShown(scale, mark.diameter, state, view.selection)
            .diameter,
        ),
      color: (
        _: GraphDrawingVertexMark,
        state: VertexState,
        view: ViewState,
      ) =>
        raised(state)
          ? ink
          : token[
              muted(state, view.selection)
                ? "--ct-colors-ink-tertiary"
                : "--ct-colors-ink-muted"
            ],
      depth: (
        mark: GraphDrawingVertexMark,
        state: VertexState,
        view: ViewState,
      ) =>
        graphDrawingVertexShown(scale, mark.diameter, state, view.selection)
          .layer,
      label: { attribute: "label" },
      labelVisibility: (_: GraphDrawingVertexMark, state: VertexState) =>
        state.label === "none" ? ("hidden" as const) : ("visible" as const),
      labelDepth: (_: GraphDrawingVertexMark, state: VertexState) =>
        state.label === "pointed"
          ? ("pointedLabels" as const)
          : ("labels" as const),
      labelPosition: (_: GraphDrawingVertexMark, state: VertexState) =>
        state.labelSide,
      labelColor: ink,
      labelSize: graphDrawingLabelTextSize,
      labelFont: `${metadata.weight} ${metadata.family}`,
      labelBackgroundColor: surface,
      labelBackgroundPadding: graphDrawingLabelPadding,
      // The ring of a selected vertex.
      backdropVisibility: (_: GraphDrawingVertexMark, state: VertexState) =>
        state.selected ? ("visible" as const) : ("hidden" as const),
      backdropArea: "node" as const,
      backdropColor: surface,
      backdropBorderColor: ink,
      backdropBorderWidth: sizes.ringWidth,
      backdropPadding: sizes.ringReach,
      backdropCornerRadius: 0,
      backdropShadowBlur: 0,
      backdropShadowColor: surface,
    },
    edges: {
      size: (mark: GraphDrawingLineMark, state: LineState, view: ViewState) =>
        sizes.line(
          muted(state, view.selection)
            ? scale.lineLeast
            : mark.width + (state.selected ? graphDrawingSelectedLineExtra : 0),
        ),
      color: (_: GraphDrawingLineMark, state: LineState, view: ViewState) =>
        raised(state)
          ? ink
          : token[
              muted(state, view.selection)
                ? "--ct-colors-ink-tertiary"
                : "--ct-colors-ink-subtle"
            ],
      // A faint line is painted in full while it is selected, pointed at or
      // joined to the selection.
      opacity: (_: GraphDrawingLineMark, state: LineState) =>
        raised(state) || state.joined ? 1 : scale.lineOpacity,
      head: (mark: GraphDrawingLineMark) =>
        mark.directed ? ("arrow" as const) : ("none" as const),
      // A line shows no label; the color the library would give one is
      // replaced with the others.
      labelColor: ink,
      parallelPath: "curved",
      selfLoopPath: "loop",
      loopReach: (mark: GraphDrawingLineMark) =>
        sizes.line(mark.loop?.reach ?? 0),
      loopAngle: (mark: GraphDrawingLineMark) => mark.loop?.angle ?? 0,
      loopOpening: (mark: GraphDrawingLineMark) => mark.loop?.opening ?? 0,
      depth: (_: GraphDrawingLineMark, state: LineState, view: ViewState) =>
        raised(state)
          ? ("topEdges" as const)
          : muted(state, view.selection)
            ? ("mutedEdges" as const)
            : ("edges" as const),
    },
  };
}
