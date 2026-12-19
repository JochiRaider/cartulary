// Where a flowchart's drawn boxes, groups and arrows sit on the slide, for the
// drawing editing controls (Design §13.2). The slide kit draws a diagram's
// view box into its block at the largest scale that fits, centred (`slide.ts`,
// `preserveAspectRatio="xMidYMid meet"`); the places the drawing frame returns
// are in that view box's units, and hand placements (REQ-RC-115) are box
// centres in the same units.

import type {
  DrawnPoint,
  DrawnRect,
  FlowchartPlaces,
  Position,
} from "@cartulary/slide-kit";

import type { Point, Rect } from "./canvasGeometry";

/** A drawing drawn into a block: slide point = origin + drawing point × scale. */
export interface DrawingFit {
  readonly originX: number;
  readonly originY: number;
  readonly scale: number;
}

/** How the slide kit fits `view` into `block`; null when either is empty. */
export function drawingFit(block: Rect, view: DrawnRect): DrawingFit | null {
  if (!(view.width > 0 && view.height > 0)) return null;
  if (!(block.width > 0 && block.height > 0)) return null;
  const scale = Math.min(block.width / view.width, block.height / view.height);
  return {
    scale,
    originX: block.x + (block.width - view.width * scale) / 2 - view.x * scale,
    originY:
      block.y + (block.height - view.height * scale) / 2 - view.y * scale,
  };
}

export const drawnPointOnSlide = (
  fit: DrawingFit,
  point: DrawnPoint,
): Point => ({
  x: fit.originX + point.x * fit.scale,
  y: fit.originY + point.y * fit.scale,
});

/** A slide point in the drawing's units, rounded to whole units. */
export const slidePointInDrawing = (
  fit: DrawingFit,
  point: Point,
): DrawnPoint => ({
  x: Math.round((point.x - fit.originX) / fit.scale),
  y: Math.round((point.y - fit.originY) / fit.scale),
});

export const drawnRectOnSlide = (fit: DrawingFit, rect: DrawnRect): Rect => ({
  ...drawnPointOnSlide(fit, rect),
  width: rect.width * fit.scale,
  height: rect.height * fit.scale,
});

/** A drawing editing control: a box, a group's title band, or an arrow's middle. */
export type DrawingPart =
  | { readonly kind: "box"; readonly id: string }
  | { readonly kind: "group"; readonly id: string }
  | { readonly kind: "arrow"; readonly index: number };

export const drawingPartKey = (part: DrawingPart) =>
  part.kind === "arrow" ? `arrow:${part.index}` : `${part.kind}:${part.id}`;

export interface DrawingControl {
  readonly part: DrawingPart;
  /** In slide units. */
  readonly rect: Rect;
}

// A group's control is the band along its top, where Mermaid writes its
// title, so the boxes inside stay reachable; an arrow's is a square on its
// middle. Both are at least this many screen pixels across.
const handleScreenSize = 16;
const groupBandShare = 0.25;

/**
 * The drawing's editing controls on the slide, in Tab order: boxes, then
 * groups, then arrows, each in the drawing's own order (Design §13.2).
 */
export function drawingControls(
  places: FlowchartPlaces,
  fit: DrawingFit,
  screenScale: number,
): readonly DrawingControl[] {
  const handle = handleScreenSize / (screenScale || 1);
  const boxes = places.boxes.map(
    (box): DrawingControl => ({
      part: { kind: "box", id: box.id },
      rect: drawnRectOnSlide(fit, box.rect),
    }),
  );
  const groups = places.groups.map((group): DrawingControl => {
    const rect = drawnRectOnSlide(fit, group.rect);
    return {
      part: { kind: "group", id: group.id },
      rect: {
        ...rect,
        height: Math.min(
          rect.height,
          Math.max(handle, rect.height * groupBandShare),
        ),
      },
    };
  });
  const arrows = places.arrows.map((arrow): DrawingControl => {
    const middle = drawnPointOnSlide(fit, arrow.middle);
    return {
      part: { kind: "arrow", index: arrow.index },
      rect: {
        x: middle.x - handle / 2,
        y: middle.y - handle / 2,
        width: handle,
        height: handle,
      },
    };
  });
  return [...boxes, ...groups, ...arrows];
}

// The label field is at least this many screen pixels across, centred on
// its part: an arrow's control is only a handle.
const labelScreenWidth = 160;
const labelScreenHeight = 28;

/** Where a part's label is edited in place, in slide units. */
export function labelRect(control: DrawingControl, screenScale: number): Rect {
  const by = screenScale || 1;
  const width = Math.max(control.rect.width, labelScreenWidth / by);
  const height = labelScreenHeight / by;
  return {
    x: control.rect.x + control.rect.width / 2 - width / 2,
    y: control.rect.y + control.rect.height / 2 - height / 2,
    width,
    height,
  };
}

/** A keyboard move's distance in drawing units; Shift moves further. */
export const boxStep = 10;
export const boxStepLarge = 50;

/**
 * Where a box goes after it moves by `delta` slide units: its new centre in
 * whole drawing units, as hand placements are written.
 */
export function movedBox(
  places: FlowchartPlaces,
  fit: DrawingFit,
  box: string,
  delta: Point,
): Position | null {
  const drawn = places.boxes.find((item) => item.id === box);
  if (drawn === undefined || !(fit.scale > 0)) return null;
  return {
    box,
    x: Math.round(drawn.rect.x + drawn.rect.width / 2 + delta.x / fit.scale),
    y: Math.round(drawn.rect.y + drawn.rect.height / 2 + delta.y / fit.scale),
  };
}

/**
 * The keyboard move of a box: one step, or a large step with Shift, from its
 * hand placement when it has one, else from where it is drawn. A placement
 * is read first so steps taken before the drawing comes back redrawn add up.
 */
export function steppedBox(
  places: FlowchartPlaces,
  positions: readonly Position[],
  box: string,
  key: string,
  large: boolean,
): Position | null {
  const direction = arrowKeys[key];
  if (direction === undefined) return null;
  const placed = positions.find((item) => item.box === box);
  const drawn = places.boxes.find((item) => item.id === box);
  const centre =
    placed ??
    (drawn === undefined
      ? undefined
      : {
          x: drawn.rect.x + drawn.rect.width / 2,
          y: drawn.rect.y + drawn.rect.height / 2,
        });
  if (centre === undefined) return null;
  const step = large ? boxStepLarge : boxStep;
  return {
    box,
    x: Math.round(centre.x + direction.x * step),
    y: Math.round(centre.y + direction.y * step),
  };
}

const arrowKeys: Readonly<Record<string, Point>> = {
  ArrowLeft: { x: -1, y: 0 },
  ArrowRight: { x: 1, y: 0 },
  ArrowUp: { x: 0, y: -1 },
  ArrowDown: { x: 0, y: 1 },
};
