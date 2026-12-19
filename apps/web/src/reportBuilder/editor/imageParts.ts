// Highlights, arrows, labels and covers on an image block, drawn and changed
// on the canvas (Design §13.2). They are kept in the original's stored pixel
// grid (Report Composition §10.3); the picture on the slide shows the part
// of the image `shown`, so a slide rectangle and a grid area map through it.
// Marks are drawn over the picture by the slide kit; covers remove pixels.

import type { Area, Color, ImageBody, Mark } from "@cartulary/slide-kit";

import type { DeckEdit } from "../model/DeckController";
import { blockById, setImageCovers, setImageMarks } from "../model/deckEdits";
import { cropRect, type Point, type Rect } from "./canvasGeometry";
import { type ImageGrid, onGrid } from "./imageGrid";

/** What a ribbon tool draws: a mark of that kind, or a cover. */
export type ImageTool = Mark["kind"] | "cover";

/** A mark or a cover of an image block, by its place in its list. */
export interface ImagePart {
  readonly kind: "mark" | "cover";
  readonly index: number;
}

/** The ribbon's names for the tools. */
export const toolNames: Readonly<Record<ImageTool, string>> = {
  box: "Highlight",
  arrow: "Arrow",
  label: "Label",
  cover: "Cover",
};

/** The names of the colors a badge or a mark takes. */
export const colorNames: Readonly<Record<Color, string>> = {
  red: "Red",
  blue: "Blue",
  navy: "Navy",
  grey: "Grey",
  dashed: "Dashed",
};

/** The color a new mark takes. */
const newMarkColor: Color = "red";

/** The words a new label starts with, which the analyst then types over. */
export const newLabelText = "Label";

/**
 * A label of height 0 fits its words; on the slide one line is about this
 * many slide pixels tall (the kit's 17 px text, padding and border).
 */
const labelLineHeight = 34;

/** The picture of an image block on the slide, for its parts. */
export interface ImagePicture {
  /** The image's stored pixel grid. */
  readonly grid: ImageGrid;
  /** The part of the image the picture shows, in the grid. */
  readonly shown: Area;
  /** Where the kit drew the picture, in slide pixels. */
  readonly picture: Rect;
}

export const samePart = (left: ImagePart | null, right: ImagePart | null) =>
  left !== null &&
  right !== null &&
  left.kind === right.kind &&
  left.index === right.index;

export const partKey = (part: ImagePart) => `${part.kind}:${part.index}`;

/** A slide point as a whole pixel of the image's grid. */
export function gridPoint(at: ImagePicture, point: Point): Point {
  const { picture, shown } = at;
  return {
    x: Math.round(shown.x + ((point.x - picture.x) * shown.w) / picture.width),
    y: Math.round(shown.y + ((point.y - picture.y) * shown.h) / picture.height),
  };
}

/** A distance on the slide as one in the image's grid. */
export function gridDelta(at: ImagePicture, delta: Point): Point {
  const { picture, shown } = at;
  return {
    x: Math.round((delta.x * shown.w) / picture.width),
    y: Math.round((delta.y * shown.h) / picture.height),
  };
}

/** The area a grid rectangle with possibly negative sides covers. */
const spanned = (x: number, y: number, w: number, h: number): Area => ({
  x: Math.min(x, x + w),
  y: Math.min(y, y + h),
  w: Math.abs(w),
  h: Math.abs(h),
});

/**
 * Where a part is on the slide: a box, label or cover by its area, an arrow
 * by the rectangle between its ends. A label that fits its words is one line
 * tall.
 */
export function partRect(
  at: ImagePicture,
  body: ImageBody,
  part: ImagePart,
): Rect | null {
  if (part.kind === "cover") {
    const cover = body.covers[part.index];
    return cover === undefined ? null : cropRect(at.picture, at.shown, cover);
  }
  const mark = body.marks[part.index];
  if (mark === undefined) return null;
  const rect = cropRect(
    at.picture,
    at.shown,
    spanned(mark.x, mark.y, mark.w, mark.h),
  );
  return mark.kind === "label" && mark.h === 0
    ? { ...rect, height: labelLineHeight }
    : rect;
}

/** An arrow's ends on the slide, start first. */
export function arrowEnds(
  at: ImagePicture,
  mark: Mark,
): { readonly start: Point; readonly end: Point } {
  const start = cropRect(at.picture, at.shown, {
    x: mark.x,
    y: mark.y,
    w: 0,
    h: 0,
  });
  const end = cropRect(at.picture, at.shown, {
    x: mark.x + mark.w,
    y: mark.y + mark.h,
    w: 0,
    h: 0,
  });
  return { start: { x: start.x, y: start.y }, end: { x: end.x, y: end.y } };
}

/** The middle quarter of the picture: where the keyboard adds a part. */
export function middleArea(shown: Area): Area {
  const w = Math.max(1, Math.round(shown.w / 4));
  const h = Math.max(1, Math.round(shown.h / 4));
  return {
    x: shown.x + Math.round((shown.w - w) / 2),
    y: shown.y + Math.round((shown.h - h) / 2),
    w,
    h,
  };
}

/** A new part of `tool` over `area`, an arrow from its top left corner. */
export function newPart(tool: ImageTool, area: Area): Mark | Area {
  if (tool === "cover") return area;
  return {
    kind: tool,
    step: 0,
    color: newMarkColor,
    x: area.x,
    y: area.y,
    w: area.w,
    h: tool === "label" ? 0 : area.h,
    text: tool === "label" ? newLabelText : "",
  };
}

/**
 * The part a drag from `from` to `to` draws, in grid pixels; an arrow points
 * the way it was drawn. Null when the drag spans no pixel.
 */
export function drawnPart(
  tool: ImageTool,
  from: Point,
  to: Point,
): Mark | Area | null {
  const w = to.x - from.x;
  const h = to.y - from.y;
  if (tool === "arrow") {
    if (w === 0 && h === 0) return null;
    return {
      kind: "arrow",
      step: 0,
      color: newMarkColor,
      x: from.x,
      y: from.y,
      w,
      h,
      text: "",
    };
  }
  const area = spanned(from.x, from.y, w, h);
  if (area.w < 1 || (tool !== "label" && area.h < 1)) return null;
  return newPart(tool, area);
}

/** Whole-pixel steps an arrow key takes, Shift with it ten times as far. */
export function keyStep(grid: ImageGrid, large: boolean): number {
  const step = Math.max(1, Math.round(Math.max(grid.width, grid.height) / 100));
  return large ? step * 10 : step;
}

const arrowKeys: Readonly<Record<string, Point>> = {
  ArrowLeft: { x: -1, y: 0 },
  ArrowRight: { x: 1, y: 0 },
  ArrowUp: { x: 0, y: -1 },
  ArrowDown: { x: 0, y: 1 },
};

/** The direction of an arrow key, or null for any other key. */
export const keyDirection = (key: string): Point | null =>
  arrowKeys[key] ?? null;

const clamp = (value: number, low: number, high: number) =>
  Math.min(Math.max(value, low), high);

/** A mark kept on the image: its start, and an arrow's end, on the grid. */
function markOnGrid(mark: Mark, grid: ImageGrid): Mark {
  const x = clamp(mark.x, 0, grid.width);
  const y = clamp(mark.y, 0, grid.height);
  if (mark.kind !== "arrow") return { ...mark, x, y };
  const w = clamp(mark.x + mark.w, 0, grid.width) - x;
  const h = clamp(mark.y + mark.h, 0, grid.height) - y;
  return w === 0 && h === 0 ? { ...mark, x, y } : { ...mark, x, y, w, h };
}

/** A part moved by `delta` grid pixels, kept on the image. */
export function movedPart(
  body: ImageBody,
  part: ImagePart,
  delta: Point,
  grid: ImageGrid,
): Mark | Area | null {
  if (part.kind === "cover") {
    const cover = body.covers[part.index];
    if (cover === undefined) return null;
    const moved = onGrid(
      {
        ...cover,
        x: clamp(cover.x + delta.x, 0, grid.width - cover.w),
        y: clamp(cover.y + delta.y, 0, grid.height - cover.h),
      },
      grid,
    );
    return moved;
  }
  const mark = body.marks[part.index];
  if (mark === undefined) return null;
  if (mark.kind === "arrow") {
    // Both ends move together, as far as the image lets both go.
    const left = Math.min(mark.x, mark.x + mark.w);
    const top = Math.min(mark.y, mark.y + mark.h);
    const dx = clamp(delta.x, -left, grid.width - (left + Math.abs(mark.w)));
    const dy = clamp(delta.y, -top, grid.height - (top + Math.abs(mark.h)));
    return { ...mark, x: mark.x + dx, y: mark.y + dy };
  }
  return markOnGrid(
    { ...mark, x: mark.x + delta.x, y: mark.y + delta.y },
    grid,
  );
}

/**
 * A part resized by `delta` grid pixels at its far corner, an arrow at its
 * end. A size never drops below one pixel; a label that fits its words keeps
 * fitting them. Null when nothing would change.
 */
export function resizedPart(
  body: ImageBody,
  part: ImagePart,
  delta: Point,
  grid: ImageGrid,
): Mark | Area | null {
  if (part.kind === "cover") {
    const cover = body.covers[part.index];
    if (cover === undefined) return null;
    return onGrid(
      {
        ...cover,
        w: Math.max(1, cover.w + delta.x),
        h: Math.max(1, cover.h + delta.y),
      },
      grid,
    );
  }
  const mark = body.marks[part.index];
  if (mark === undefined) return null;
  if (mark.kind === "arrow") {
    const resized = markOnGrid(
      { ...mark, w: mark.w + delta.x, h: mark.h + delta.y },
      grid,
    );
    return resized.w === 0 && resized.h === 0 ? null : resized;
  }
  return {
    ...mark,
    w: clamp(mark.w + delta.x, 1, Math.max(1, grid.width - mark.x)),
    h:
      mark.kind === "label" && mark.h === 0
        ? 0
        : clamp(mark.h + delta.y, 1, Math.max(1, grid.height - mark.y)),
  };
}

const sameArea = (left: Area, right: Area) =>
  left.x === right.x &&
  left.y === right.y &&
  left.w === right.w &&
  left.h === right.h;

/** Whether `next` would change the part. */
export function changesPart(
  body: ImageBody,
  part: ImagePart,
  next: Mark | Area,
): boolean {
  const current =
    part.kind === "cover" ? body.covers[part.index] : body.marks[part.index];
  return current === undefined || !sameArea(current, next);
}

/** The image body of a block as it is in the deck when an edit applies. */
const imageOf = (
  document: Parameters<DeckEdit>[0],
  blockId: string,
): ImageBody | null => {
  const block = blockById(document, blockId);
  return block?.kind === "image" ? block.image : null;
};

/** Changes an image's marks as they are when the edit applies. */
const withMarks =
  (
    blockId: string,
    change: (marks: readonly Mark[]) => readonly Mark[],
  ): DeckEdit =>
  (document) =>
    setImageMarks(
      document,
      blockId,
      change(imageOf(document, blockId)?.marks ?? []),
    );

const withCovers =
  (
    blockId: string,
    change: (covers: readonly Area[]) => readonly Area[],
  ): DeckEdit =>
  (document) =>
    setImageCovers(
      document,
      blockId,
      change(imageOf(document, blockId)?.covers ?? []),
    );

/** Adds a part at the end of its list. */
export function addPart(blockId: string, part: Mark | Area): DeckEdit {
  return "kind" in part
    ? withMarks(blockId, (marks) => [...marks, part])
    : withCovers(blockId, (covers) => [...covers, part]);
}

/** Puts `next` in place of a part. */
function setPart(
  blockId: string,
  part: ImagePart,
  next: Mark | Area,
): DeckEdit {
  if (part.kind === "cover")
    return withCovers(blockId, (covers) =>
      covers.map((cover, at) => (at === part.index ? (next as Area) : cover)),
    );
  return withMarks(blockId, (marks) =>
    marks.map((mark, at) =>
      at === part.index ? { ...mark, ...next, kind: mark.kind } : mark,
    ),
  );
}

/**
 * Moves or resizes a part by `delta` grid pixels from where it is when the
 * edit applies, kept on the image, so quick key presses add up even before
 * the canvas draws the last. Changes nothing when the part cannot move.
 */
export function shiftPart(
  blockId: string,
  part: ImagePart,
  how: "moved" | "resized",
  delta: Point,
  grid: ImageGrid,
): DeckEdit {
  return (document, ids) => {
    const body = imageOf(document, blockId);
    const next =
      body === null
        ? null
        : how === "moved"
          ? movedPart(body, part, delta, grid)
          : resizedPart(body, part, delta, grid);
    if (body === null || next === null || !changesPart(body, part, next))
      return { ok: true, document, field: null };
    return setPart(blockId, part, next)(document, ids);
  };
}

export function removePart(blockId: string, part: ImagePart): DeckEdit {
  return part.kind === "cover"
    ? withCovers(blockId, (covers) =>
        covers.filter((_, at) => at !== part.index),
      )
    : withMarks(blockId, (marks) => marks.filter((_, at) => at !== part.index));
}

/** Changes one mark's step, color or words. */
export function changeMark(
  blockId: string,
  index: number,
  change: Partial<Pick<Mark, "step" | "color" | "text">>,
): DeckEdit {
  return withMarks(blockId, (marks) =>
    marks.map((mark, at) => (at === index ? { ...mark, ...change } : mark)),
  );
}

/** A part's name for the analyst: `Highlight 2`, `Cover 1`. */
export function partName(body: ImageBody, part: ImagePart): string {
  if (part.kind === "cover") return `Cover ${part.index + 1}`;
  const mark = body.marks[part.index];
  if (mark === undefined) return "Mark";
  const number = body.marks
    .slice(0, part.index + 1)
    .filter((other) => other.kind === mark.kind).length;
  return `${toolNames[mark.kind]} ${number}`;
}

/** A part's accessible name: its name, words, place and step. */
export function partLabel(body: ImageBody, part: ImagePart): string {
  const name = partName(body, part);
  if (part.kind === "cover") {
    const cover = body.covers[part.index];
    return cover === undefined
      ? name
      : `${name}, ${cover.w} by ${cover.h} pixels at ${cover.x}, ${cover.y}`;
  }
  const mark = body.marks[part.index];
  if (mark === undefined) return name;
  const place =
    mark.kind === "arrow"
      ? `from ${mark.x}, ${mark.y} to ${mark.x + mark.w}, ${mark.y + mark.h}`
      : `at ${mark.x}, ${mark.y}`;
  const words = mark.kind === "label" ? ` “${mark.text}”` : "";
  const step = mark.step > 0 ? `, from step ${mark.step}` : "";
  return `${name}${words}, ${place}${step}`;
}
