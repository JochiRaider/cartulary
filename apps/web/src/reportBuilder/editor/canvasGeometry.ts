// Where the slide kit drew a slide's title, rows, columns, blocks and image
// pictures, in pixels of the 1280 by 720 slide, and the canvas drags read
// against it (design §13.2). The kit draws `.title`, then `.body` > `.row` >
// `.column` > `.block` in the document's order, so drawn elements map to the
// document by order. Positions are layout offsets inside the slide, which the
// view's scaling transform does not change.

import {
  type Area,
  type Block,
  type Slide,
  slideWidth,
} from "@cartulary/slide-kit";

import type { BlockPlace } from "../model/deckEdits";
import type { ImageGrid } from "./imageGrid";

export interface Rect {
  readonly x: number;
  readonly y: number;
  readonly width: number;
  readonly height: number;
}

/** How the kit laid out a text block, for the editor that covers it. */
export interface TextLayout {
  /** The block's box without the rounding of the other boxes. */
  readonly rect: Rect;
  /** Whether the kit tightened the block's column to fit it on the slide,
   * and the small text size it then drew; null for the size's own. */
  readonly compact: boolean;
  readonly smallTextSize: string | null;
}

interface ColumnGeometry {
  readonly rect: Rect;
  readonly blocks: readonly Rect[];
}

export interface RowGeometry {
  readonly rect: Rect;
  readonly columns: readonly ColumnGeometry[];
}

export interface SlideGeometry {
  /** The slide as drawn; rows, columns and blocks below follow its order. */
  readonly slide: Slide;
  /** Null when the title is empty: the kit draws no title then. */
  readonly title: Rect | null;
  readonly body: Rect;
  readonly rows: readonly RowGeometry[];
  /**
   * The picture each image block draws, by block_id: the crop of its image
   * scaled into the block. Absent while the image loads and when it is
   * withheld.
   */
  readonly pictures: ReadonlyMap<string, Rect>;
  /** The text blocks' layouts, by block_id. */
  readonly texts: ReadonlyMap<string, TextLayout>;
}

export interface Point {
  readonly x: number;
  readonly y: number;
}

const rectOf = (element: HTMLElement): Rect => ({
  x: element.offsetLeft,
  y: element.offsetTop,
  width: element.offsetWidth,
  height: element.offsetHeight,
});

const childrenWith = (parent: ParentNode, className: string) =>
  [...parent.children].filter(
    (child): child is HTMLElement =>
      child instanceof HTMLElement && child.classList.contains(className),
  );

// The picture an image block draws at `block`: the kit puts the image at the
// top left of the block's positioned frame, which the positioned block holds.
// While new covers are read, the view draws a canvas in its place.
function pictureOf(element: HTMLElement, block: Rect): Rect | null {
  const image = element.querySelector(
    ".frame > img, .frame > canvas.pending-covers",
  );
  const frame = image?.parentElement;
  if (!(image instanceof HTMLElement) || !frame) return null;
  const rect = {
    x: block.x + frame.offsetLeft + image.offsetLeft,
    y: block.y + frame.offsetTop + image.offsetTop,
    width: image.offsetWidth,
    height: image.offsetHeight,
  };
  return rect.width > 0 && rect.height > 0 ? rect : null;
}

// Text wraps by fractions of a pixel, so its box is read unrounded, off the
// slide's own box, which the view has scaled to the screen.
function textLayoutOf(page: HTMLElement, element: HTMLElement): TextLayout {
  const slide = page.getBoundingClientRect();
  const box = element.getBoundingClientRect();
  const scale = slide.width / slideWidth || 1;
  // The browser lays out in 64ths of a pixel.
  const at = (length: number) => Math.round((length / scale) * 64) / 64;
  const column = element.parentElement;
  return {
    rect: {
      x: at(box.left - slide.left),
      y: at(box.top - slide.top),
      width: at(box.width),
      height: at(box.height),
    },
    compact: column?.classList.contains("compact") ?? false,
    smallTextSize: column?.style.getPropertyValue("--small-text-size") || null,
  };
}

/**
 * Reads the drawn slide in `root`. Null when nothing is drawn, or when the
 * drawing does not have the shape of `slide`.
 */
export function measureSlide(
  root: ShadowRoot,
  slide: Slide,
): SlideGeometry | null {
  const page = childrenWith(root, "slide")[0];
  const body = page ? childrenWith(page, "body")[0] : undefined;
  if (!page || !body) return null;
  const title = childrenWith(page, "title")[0];
  const rowElements = childrenWith(body, "row");
  if (rowElements.length !== slide.rows.length) return null;
  const rows: RowGeometry[] = [];
  const pictures = new Map<string, Rect>();
  const texts = new Map<string, TextLayout>();
  for (const [rowIndex, rowElement] of rowElements.entries()) {
    const row = slide.rows[rowIndex];
    const columnElements = childrenWith(rowElement, "column");
    if (!row || columnElements.length !== row.columns.length) return null;
    const columns: ColumnGeometry[] = [];
    for (const [columnIndex, columnElement] of columnElements.entries()) {
      const elements = childrenWith(columnElement, "block");
      const drawn = row.columns[columnIndex]?.blocks;
      if (elements.length !== drawn?.length) return null;
      const blocks = elements.map(rectOf);
      for (const [index, block] of drawn.entries()) {
        const element = elements[index];
        const rect = blocks[index];
        const picture =
          block.kind === "image" && element && rect
            ? pictureOf(element, rect)
            : null;
        if (picture) pictures.set(block.block_id, picture);
        if (block.kind === "text" && element)
          texts.set(block.block_id, textLayoutOf(page, element));
      }
      columns.push({ rect: rectOf(columnElement), blocks });
    }
    rows.push({ rect: rectOf(rowElement), columns });
  }
  return {
    slide,
    title: title ? rectOf(title) : null,
    body: rectOf(body),
    rows,
    pictures,
    texts,
  };
}

/** Where the title control sits: the title, or the band above the body. */
export function titleArea(geometry: SlideGeometry): Rect {
  return (
    geometry.title ?? {
      x: geometry.body.x,
      y: 0,
      width: geometry.body.width,
      height: geometry.body.y,
    }
  );
}

const right = (rect: Rect) => rect.x + rect.width;
const bottom = (rect: Rect) => rect.y + rect.height;

// The span holding `at`, or the nearest one.
function nearest(spans: readonly (readonly [number, number])[], at: number) {
  let best = 0;
  let distance = Number.POSITIVE_INFINITY;
  for (const [index, [start, end]] of spans.entries()) {
    const away = at < start ? start - at : at > end ? at - end : 0;
    if (away < distance) {
      best = index;
      distance = away;
    }
  }
  return best;
}

/** A block's row, column and index in its column. */
export function blockPlace(slide: Slide, blockId: string): BlockPlace | null {
  for (const [row, { columns }] of slide.rows.entries())
    for (const [column, { blocks }] of columns.entries()) {
      const index = blocks.findIndex((block) => block.block_id === blockId);
      if (index >= 0) return { row, column, index };
    }
  return null;
}

// The rectangles of a column's blocks once the moving block has left it.
function remaining(
  geometry: SlideGeometry,
  origin: BlockPlace,
  row: number,
  column: number,
): readonly Rect[] {
  const blocks = geometry.rows[row]?.columns[column]?.blocks ?? [];
  return row === origin.row && column === origin.column
    ? blocks.filter((_, index) => index !== origin.index)
    : blocks;
}

/**
 * Where a dragged block lands for a pointer at `point`: the row and column
 * under it, or the nearest ones, and the index among the column's other
 * blocks by their middles. The index is counted after the block has left
 * its old place, as `moveBlock` takes it.
 */
export function blockDropPlace(
  geometry: SlideGeometry,
  blockId: string,
  point: Point,
): BlockPlace | null {
  const origin = blockPlace(geometry.slide, blockId);
  if (origin === null || geometry.rows.length === 0) return null;
  const row = nearest(
    geometry.rows.map(({ rect }) => [rect.y, bottom(rect)] as const),
    point.y,
  );
  const columns = geometry.rows[row]?.columns ?? [];
  if (columns.length === 0) return null;
  const column = nearest(
    columns.map(({ rect }) => [rect.x, right(rect)] as const),
    point.x,
  );
  const index = remaining(geometry, origin, row, column).filter(
    (rect) => rect.y + rect.height / 2 < point.y,
  ).length;
  return { row, column, index };
}

/**
 * Where content dropped at `point` is inserted: the row and column under it,
 * or the nearest ones, and the index among the column's blocks by their
 * middles.
 */
export function insertDropPlace(
  geometry: SlideGeometry,
  point: Point,
): BlockPlace | null {
  if (geometry.rows.length === 0) return null;
  const row = nearest(
    geometry.rows.map(({ rect }) => [rect.y, bottom(rect)] as const),
    point.y,
  );
  const columns = geometry.rows[row]?.columns ?? [];
  if (columns.length === 0) return null;
  const column = nearest(
    columns.map(({ rect }) => [rect.x, right(rect)] as const),
    point.x,
  );
  const index = (columns[column]?.blocks ?? []).filter(
    (rect) => rect.y + rect.height / 2 < point.y,
  ).length;
  return { row, column, index };
}

/** The block drawn under `point`, if any. */
export function blockAtPoint(
  geometry: SlideGeometry,
  point: Point,
): string | null {
  for (const [row, { columns }] of geometry.rows.entries())
    for (const [column, { blocks }] of columns.entries())
      for (const [index, rect] of blocks.entries())
        if (
          point.x >= rect.x &&
          point.x <= right(rect) &&
          point.y >= rect.y &&
          point.y <= bottom(rect)
        )
          return (
            geometry.slide.rows[row]?.columns[column]?.blocks[index]
              ?.block_id ?? null
          );
  return null;
}

export function samePlace(left: BlockPlace, right: BlockPlace): boolean {
  return (
    left.row === right.row &&
    left.column === right.column &&
    left.index === right.index
  );
}

/** The line drawn where a dragged block would land: across its column. */
export function dropLine(
  geometry: SlideGeometry,
  blockId: string,
  place: BlockPlace,
): Rect | null {
  const origin = blockPlace(geometry.slide, blockId);
  const column = geometry.rows[place.row]?.columns[place.column];
  if (origin === null || column === undefined) return null;
  const blocks = remaining(geometry, origin, place.row, place.column);
  const before = blocks[place.index - 1];
  const after = blocks[place.index];
  const y =
    before && after
      ? (bottom(before) + after.y) / 2
      : before
        ? bottom(before)
        : after
          ? after.y
          : column.rect.y;
  return { x: column.rect.x, y, width: column.rect.width, height: 0 };
}

/**
 * The whole twelfths a drag of `dx` slide pixels moves the boundary after
 * column `boundary` of a row, keeping both columns at least one twelfth.
 */
export function columnBoundaryDelta(
  geometry: SlideGeometry,
  row: number,
  boundary: number,
  dx: number,
): number {
  const drawn = geometry.rows[row];
  const left = drawn?.columns[boundary];
  const next = drawn?.columns[boundary + 1];
  const widths = geometry.slide.rows[row]?.columns;
  const leftWidth = widths?.[boundary]?.width;
  const rightWidth = widths?.[boundary + 1]?.width;
  if (!drawn || !left || !next || !leftWidth || !rightWidth) return 0;
  // A twelfth is one grid track and one gap: the row is 12 tracks and 11 gaps.
  const gap = next.rect.x - right(left.rect);
  const twelfth = (drawn.rect.width + gap) / 12;
  if (!(twelfth > 0)) return 0;
  const delta = Math.round(dx / twelfth);
  return Math.min(Math.max(delta, 1 - leftWidth), rightWidth - 1);
}

/**
 * The height shares rows `boundary` and `boundary + 1` take when the
 * boundary between them is dragged by `dy` slide pixels. Rows with a share
 * split the body's free height by their shares (the kit's flex layout);
 * automatic rows keep their drawn height. Both rows become shares, chosen so
 * their heights come closest to the dragged ones; other rows keep theirs.
 */
export function rowBoundaryShares(
  geometry: SlideGeometry,
  boundary: number,
  dy: number,
): readonly [number, number] | null {
  const upper = geometry.rows[boundary];
  const lower = geometry.rows[boundary + 1];
  if (!upper || !lower) return null;
  const rows = geometry.slide.rows;
  const gap = lower.rect.y - bottom(upper.rect);
  let fixed = 0;
  let otherShares = 0;
  for (const [index, row] of rows.entries()) {
    if (index === boundary || index === boundary + 1) continue;
    if (row.height === null) fixed += geometry.rows[index]?.rect.height ?? 0;
    else otherShares += row.height;
  }
  const free = geometry.body.height - (rows.length - 1) * gap - fixed;
  if (!(free > 0)) return null;
  const pair = upper.rect.height + lower.rect.height;
  const wantUpper = Math.min(Math.max(upper.rect.height + dy, 0), pair);
  const wantLower = pair - wantUpper;
  let best: readonly [number, number] | null = null;
  let bestError = Number.POSITIVE_INFINITY;
  for (let first = 1; first <= 12; first += 1)
    for (let second = 1; second <= 12; second += 1) {
      const total = first + second + otherShares;
      const error =
        ((first / total) * free - wantUpper) ** 2 +
        ((second / total) * free - wantLower) ** 2;
      if (error < bestError - 1e-9) {
        best = [first, second];
        bestError = error;
      }
    }
  return best;
}

/** An edge or a corner of a crop, as its handle on the canvas names it. */
export type CropHandle =
  | "top-left"
  | "top"
  | "top-right"
  | "right"
  | "bottom-right"
  | "bottom"
  | "bottom-left"
  | "left";

// The edges each handle moves: across, then down.
const handleEdges: Readonly<
  Record<
    CropHandle,
    readonly ["left" | "right" | null, "top" | "bottom" | null]
  >
> = {
  "top-left": ["left", "top"],
  top: [null, "top"],
  "top-right": ["right", "top"],
  right: ["right", null],
  "bottom-right": ["right", "bottom"],
  bottom: [null, "bottom"],
  "bottom-left": ["left", "bottom"],
  left: ["left", null],
};

export const cropHandles = Object.keys(handleEdges) as readonly CropHandle[];

const whole = (grid: ImageGrid): Area => ({
  x: 0,
  y: 0,
  w: grid.width,
  h: grid.height,
});

/**
 * The part of the image the kit draws for a crop, in the image's stored
 * pixel grid: the crop cut to the image, or the whole image without a crop.
 * Null when the crop keeps none of it; the image is withheld then.
 */
export function shownArea(crop: Area | null, grid: ImageGrid): Area | null {
  if (crop === null) return whole(grid);
  const left = Math.max(crop.x, 0);
  const top = Math.max(crop.y, 0);
  const right = Math.min(crop.x + crop.w, grid.width);
  const bottom = Math.min(crop.y + crop.h, grid.height);
  return crop.w < 1 || crop.h < 1 || left >= right || top >= bottom
    ? null
    : { x: left, y: top, w: right - left, h: bottom - top };
}

const clamp = (value: number, low: number, high: number) =>
  Math.min(Math.max(value, low), high);

/**
 * The crop after its `handle` is dragged by `dx` and `dy` pixels of the
 * image's grid, from the part of the image shown (the whole image when the
 * crop keeps none of it). The edges the handle holds move to the nearest
 * whole pixel, outward as far as the image's edges and inward to one pixel
 * from the opposite edge. A crop of the whole image is null.
 */
export function cropAfterDrag(
  crop: Area | null,
  grid: ImageGrid,
  handle: CropHandle,
  dx: number,
  dy: number,
): Area | null {
  const from = shownArea(crop, grid) ?? whole(grid);
  let left = from.x;
  let top = from.y;
  let right = from.x + from.w;
  let bottom = from.y + from.h;
  const [across, down] = handleEdges[handle];
  if (across === "left") left = clamp(Math.round(left + dx), 0, right - 1);
  if (across === "right")
    right = clamp(Math.round(right + dx), left + 1, grid.width);
  if (down === "top") top = clamp(Math.round(top + dy), 0, bottom - 1);
  if (down === "bottom")
    bottom = clamp(Math.round(bottom + dy), top + 1, grid.height);
  return left === 0 &&
    top === 0 &&
    right === grid.width &&
    bottom === grid.height
    ? null
    : { x: left, y: top, w: right - left, h: bottom - top };
}

/**
 * Where an area of the image's grid lies on the slide while the part
 * `shown` is drawn as `picture`. The area may reach beyond the picture.
 */
export function cropRect(picture: Rect, shown: Area, area: Area): Rect {
  const across = picture.width / shown.w;
  const down = picture.height / shown.h;
  return {
    x: picture.x + (area.x - shown.x) * across,
    y: picture.y + (area.y - shown.y) * down,
    width: area.w * across,
    height: area.h * down,
  };
}

export const columnKey = (row: number, column: number) => `${row}:${column}`;

interface CanvasOverlay {
  readonly columns: readonly {
    readonly key: string;
    readonly row: number;
    readonly column: number;
    readonly rect: Rect;
  }[];
  readonly blocks: readonly {
    readonly block: Block;
    readonly place: BlockPlace;
    readonly rect: Rect;
  }[];
  /** Between column `boundary` and the next, in each row. */
  readonly columnBoundaries: readonly {
    readonly key: string;
    readonly row: number;
    readonly boundary: number;
    readonly rect: Rect;
  }[];
  /** Between row `boundary` and the next. */
  readonly rowBoundaries: readonly {
    readonly key: string;
    readonly boundary: number;
    readonly rect: Rect;
  }[];
}

/**
 * The canvas's controls over a drawn slide: one per column and block, and a
 * handle in each gap between columns and between rows, at least `handle`
 * slide pixels across.
 */
export function canvasOverlay(
  geometry: SlideGeometry,
  handle: number,
): CanvasOverlay {
  const { rows } = geometry;
  return {
    // A column is chosen anywhere in its share of its row's band, which runs
    // to the next row or the body's end. The slide draws an empty automatic
    // row zero high, as the export prints it; its columns stay choosable.
    columns: rows.flatMap((row, rowIndex) => {
      const end = rows[rowIndex + 1]?.rect.y ?? bottom(geometry.body);
      const y = row.rect.y;
      const height = Math.max(end - y, row.rect.height);
      return row.columns.map(({ rect }, column) => ({
        key: columnKey(rowIndex, column),
        row: rowIndex,
        column,
        rect: { x: rect.x, y, width: rect.width, height },
      }));
    }),
    blocks: geometry.slide.rows.flatMap((row, rowIndex) =>
      row.columns.flatMap((column, columnIndex) =>
        column.blocks.flatMap((block, index) => {
          const rect = rows[rowIndex]?.columns[columnIndex]?.blocks[index];
          return rect
            ? [
                {
                  block,
                  rect,
                  place: { row: rowIndex, column: columnIndex, index },
                },
              ]
            : [];
        }),
      ),
    ),
    columnBoundaries: rows.flatMap((row, rowIndex) =>
      row.columns.flatMap(({ rect: left }, boundary) => {
        const next = row.columns[boundary + 1];
        if (!next) return [];
        const gap = next.rect.x - right(left);
        const width = Math.max(gap, handle);
        return [
          {
            key: `column:${rowIndex}:${boundary}`,
            row: rowIndex,
            boundary,
            rect: {
              x: right(left) + gap / 2 - width / 2,
              y: row.rect.y,
              width,
              height: row.rect.height,
            },
          },
        ];
      }),
    ),
    rowBoundaries: rows.flatMap((upper, boundary) => {
      const lower = rows[boundary + 1];
      if (!lower) return [];
      const gap = lower.rect.y - bottom(upper.rect);
      const height = Math.max(gap, handle);
      return [
        {
          key: `row:${boundary}`,
          boundary,
          rect: {
            x: geometry.body.x,
            y: bottom(upper.rect) + gap / 2 - height / 2,
            width: geometry.body.width,
            height,
          },
        },
      ];
    }),
  };
}
