import type { Block, Slide } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import { diagram, text } from "../model/deckModelTestSupport";
import {
  blockAtPoint,
  blockDropPlace,
  type CropHandle,
  canvasOverlay,
  columnBoundaryDelta,
  cropAfterDrag,
  cropHandles,
  cropRect,
  dropLine,
  insertDropPlace,
  type RowGeometry,
  rowBoundaryShares,
  type SlideGeometry,
  samePlace,
  shownArea,
  titleArea,
} from "./canvasGeometry";

// The kit's layout at 1280 by 720 with a title: body from y 78 to 700, rows
// splitting it with 12 px gaps, twelve tracks with 28 px gaps, blocks 100 px
// tall with 12 px gaps.
const track = (1200 - 11 * 28) / 12;
const twelfth = track + 28;

function geometryOf(slide: Slide, titled = true): SlideGeometry {
  const top = titled ? 78 : 26;
  const body = { x: 40, y: top, width: 1200, height: 700 - top };
  const height =
    (body.height - (slide.rows.length - 1) * 12) / slide.rows.length;
  const rows: RowGeometry[] = slide.rows.map((row, rowIndex) => {
    const rect = { ...body, y: top + rowIndex * (height + 12), height };
    let start = 0;
    return {
      rect,
      columns: row.columns.map((column) => {
        const x = 40 + start * twelfth;
        start += column.width;
        return {
          rect: { ...rect, x, width: column.width * twelfth - 28 },
          blocks: column.blocks.map((_, index) => ({
            x,
            y: rect.y + index * 112,
            width: column.width * twelfth - 28,
            height: 100,
          })),
        };
      }),
    };
  });
  return {
    slide,
    title: titled ? { x: 40, y: 26, width: 1200, height: 40 } : null,
    body,
    rows,
    pictures: new Map(),
    texts: new Map(),
  };
}

const slideOf = (...rows: (readonly (readonly Block[])[])[]): Slide => ({
  slide_id: "s_1",
  title: "Findings",
  notes: "",
  rows: rows.map((columns) => ({
    height: null,
    columns: columns.map((blocks) => ({
      width: 12 / columns.length,
      blocks,
    })),
  })),
});

const findings = slideOf(
  [[text("b_1"), text("b_2")], [diagram("b_3")]],
  [[text("b_4")]],
);

describe("canvas geometry", () => {
  it("finds where a dragged block lands, counting its index after it leaves its place", () => {
    const geometry = geometryOf(findings);
    // Below the diagram in column 2 of row 1.
    expect(blockDropPlace(geometry, "b_1", { x: 900, y: 300 })).toEqual({
      row: 0,
      column: 1,
      index: 1,
    });
    // Above the diagram's middle.
    expect(blockDropPlace(geometry, "b_1", { x: 900, y: 100 })).toEqual({
      row: 0,
      column: 1,
      index: 0,
    });
    // Its own column, below the other block: index 1 once it has left.
    expect(blockDropPlace(geometry, "b_1", { x: 200, y: 260 })).toEqual({
      row: 0,
      column: 0,
      index: 1,
    });
    // In the gap between rows and left of the slide: the nearest row and
    // column.
    expect(blockDropPlace(geometry, "b_3", { x: 0, y: 389 })).toEqual({
      row: 0,
      column: 0,
      index: 2,
    });
    expect(blockDropPlace(geometry, "b_3", { x: 600, y: 650 })).toEqual({
      row: 1,
      column: 0,
      index: 1,
    });
    expect(blockDropPlace(geometry, "b_9", { x: 0, y: 0 })).toBeNull();
    expect(
      samePlace(
        { row: 0, column: 0, index: 0 },
        { row: 0, column: 0, index: 0 },
      ),
    ).toBe(true);
    expect(
      samePlace(
        { row: 0, column: 0, index: 0 },
        { row: 0, column: 1, index: 0 },
      ),
    ).toBe(false);
  });

  it("finds where dropped content is inserted and which block a drop falls on", () => {
    const geometry = geometryOf(findings);
    // Between the two text blocks of column 1, row 1.
    expect(insertDropPlace(geometry, { x: 200, y: 184 })).toEqual({
      row: 0,
      column: 0,
      index: 1,
    });
    expect(blockAtPoint(geometry, { x: 200, y: 184 })).toBeNull();
    expect(blockAtPoint(geometry, { x: 200, y: 170 })).toBe("b_1");
    // On the diagram, below its middle.
    expect(insertDropPlace(geometry, { x: 900, y: 150 })).toEqual({
      row: 0,
      column: 1,
      index: 1,
    });
    expect(blockAtPoint(geometry, { x: 900, y: 150 })).toBe("b_3");
    // Off the slide: the nearest row and column.
    expect(insertDropPlace(geometry, { x: 2000, y: 719 })).toEqual({
      row: 1,
      column: 0,
      index: 1,
    });
    expect(insertDropPlace(geometryOf(slideOf()), { x: 0, y: 0 })).toBeNull();
  });

  it("draws the landing line between the blocks the place falls between", () => {
    const geometry = geometryOf(findings);
    const column = geometry.rows[0]?.columns[0]?.rect;
    expect(dropLine(geometry, "b_3", { row: 0, column: 0, index: 1 })).toEqual({
      x: column?.x,
      y: 78 + 106,
      width: column?.width,
      height: 0,
    });
    expect(dropLine(geometry, "b_3", { row: 0, column: 0, index: 0 })?.y).toBe(
      78,
    );
    expect(dropLine(geometry, "b_3", { row: 0, column: 0, index: 2 })?.y).toBe(
      78 + 212,
    );
    // An empty column, once its only block has left.
    expect(dropLine(geometry, "b_3", { row: 0, column: 1, index: 0 })?.y).toBe(
      78,
    );
  });

  it("turns a column boundary drag into whole twelfths that leave both columns at least one", () => {
    const geometry = geometryOf(findings);
    expect(columnBoundaryDelta(geometry, 0, 0, 0.4 * twelfth)).toBe(0);
    expect(columnBoundaryDelta(geometry, 0, 0, 1.6 * twelfth)).toBe(2);
    expect(columnBoundaryDelta(geometry, 0, 0, -2.4 * twelfth)).toBe(-2);
    expect(columnBoundaryDelta(geometry, 0, 0, 20 * twelfth)).toBe(5);
    expect(columnBoundaryDelta(geometry, 0, 0, -20 * twelfth)).toBe(-5);
    expect(columnBoundaryDelta(geometry, 1, 0, twelfth)).toBe(0);
  });

  it("chooses the height shares that bring both rows closest to a dragged row boundary", () => {
    const geometry = geometryOf(findings);
    expect(rowBoundaryShares(geometry, 0, 0)).toEqual([1, 1]);
    expect(rowBoundaryShares(geometry, 0, 100)).toEqual([2, 1]);
    expect(rowBoundaryShares(geometry, 0, -200)).toEqual([1, 5]);
    expect(rowBoundaryShares(geometry, 1, 0)).toBeNull();
    // A third row with a share keeps it; the pair shares the rest.
    const three: Slide = {
      ...findings,
      rows: [
        ...findings.rows,
        { height: 2, columns: [{ width: 12, blocks: [] }] },
      ],
    };
    const shares = rowBoundaryShares(geometryOf(three), 0, 0);
    expect(shares).toEqual([2, 2]);
  });

  it("shows the part of a crop inside the image, the whole image without a crop, and nothing for a crop off the image", () => {
    const grid = { width: 800, height: 400 };
    expect(shownArea(null, grid)).toEqual({ x: 0, y: 0, w: 800, h: 400 });
    const inside = { x: 100, y: 50, w: 400, h: 200 };
    expect(shownArea(inside, grid)).toEqual(inside);
    expect(shownArea({ x: -50, y: 300, w: 300, h: 300 }, grid)).toEqual({
      x: 0,
      y: 300,
      w: 250,
      h: 100,
    });
    expect(shownArea({ x: 800, y: 0, w: 10, h: 10 }, grid)).toBeNull();
    expect(shownArea({ x: 10, y: 10, w: 0, h: 10 }, grid)).toBeNull();
  });

  it("moves the edges each crop handle holds by a drag, to whole pixels", () => {
    const grid = { width: 800, height: 400 };
    const crop = { x: 100, y: 50, w: 400, h: 200 };
    const after = (dx: number, dy: number) =>
      Object.fromEntries(
        cropHandles.map((handle: CropHandle) => [
          handle,
          cropAfterDrag(crop, grid, handle, dx, dy),
        ]),
      );
    expect(after(10.4, -20.6)).toEqual({
      "top-left": { x: 110, y: 29, w: 390, h: 221 },
      top: { x: 100, y: 29, w: 400, h: 221 },
      "top-right": { x: 100, y: 29, w: 410, h: 221 },
      right: { x: 100, y: 50, w: 410, h: 200 },
      "bottom-right": { x: 100, y: 50, w: 410, h: 179 },
      bottom: { x: 100, y: 50, w: 400, h: 179 },
      "bottom-left": { x: 110, y: 50, w: 390, h: 179 },
      left: { x: 110, y: 50, w: 390, h: 200 },
    });
    // No drag keeps the crop; without one, it starts from the whole image.
    expect(cropAfterDrag(crop, grid, "top-left", 0, 0)).toEqual(crop);
    expect(cropAfterDrag(null, grid, "right", -100.4, 0)).toEqual({
      x: 0,
      y: 0,
      w: 700,
      h: 400,
    });
    expect(cropAfterDrag(null, grid, "top", 0, 0.3)).toBeNull();
  });

  it("keeps a dragged crop on the image and at least one pixel across, and leaves no crop for the whole image", () => {
    const grid = { width: 800, height: 400 };
    const crop = { x: 100, y: 50, w: 400, h: 200 };
    // Outward as far as the image's edges.
    expect(cropAfterDrag(crop, grid, "top-left", -1000, -1000)).toEqual({
      x: 0,
      y: 0,
      w: 500,
      h: 250,
    });
    expect(cropAfterDrag(crop, grid, "bottom-right", 1000, 1000)).toEqual({
      x: 100,
      y: 50,
      w: 700,
      h: 350,
    });
    expect(cropAfterDrag(crop, grid, "left", -100.3, 0)).toEqual({
      x: 0,
      y: 50,
      w: 500,
      h: 200,
    });
    // Inward to one pixel from the opposite edge.
    expect(cropAfterDrag(crop, grid, "left", 1000, 0)).toEqual({
      x: 499,
      y: 50,
      w: 1,
      h: 200,
    });
    expect(cropAfterDrag(crop, grid, "right", -1000, 0)).toEqual({
      x: 100,
      y: 50,
      w: 1,
      h: 200,
    });
    expect(cropAfterDrag(crop, grid, "top", 0, 1000)).toEqual({
      x: 100,
      y: 249,
      w: 400,
      h: 1,
    });
    expect(cropAfterDrag(crop, grid, "bottom", 0, -1000)).toEqual({
      x: 100,
      y: 50,
      w: 400,
      h: 1,
    });
    // Out to the whole image: no crop.
    expect(
      cropAfterDrag({ x: 0, y: 0, w: 800, h: 300 }, grid, "bottom", 0, 500),
    ).toBeNull();
    expect(
      cropAfterDrag(
        { x: 0, y: 0, w: 500, h: 250 },
        grid,
        "bottom-right",
        1000,
        1000,
      ),
    ).toBeNull();
    // A crop reaching off the image starts from the part shown; one off it
    // entirely starts from the whole image.
    expect(
      cropAfterDrag({ x: -50, y: -50, w: 300, h: 300 }, grid, "right", 10, 0),
    ).toEqual({ x: 0, y: 0, w: 260, h: 250 });
    expect(
      cropAfterDrag({ x: 900, y: 0, w: 10, h: 10 }, grid, "right", -100, 0),
    ).toEqual({ x: 0, y: 0, w: 700, h: 400 });
  });

  it("places an area of the image on the slide through the picture that shows the crop", () => {
    const picture = { x: 40, y: 78, width: 200, height: 100 };
    const shown = { x: 100, y: 50, w: 400, h: 200 };
    expect(cropRect(picture, shown, shown)).toEqual(picture);
    expect(cropRect(picture, shown, { x: 0, y: 0, w: 800, h: 400 })).toEqual({
      x: -10,
      y: 53,
      width: 400,
      height: 200,
    });
    expect(cropRect(picture, shown, { x: 300, y: 150, w: 100, h: 50 })).toEqual(
      { x: 140, y: 128, width: 50, height: 25 },
    );
  });

  it("puts the title control over the title, or over the band above the body without one", () => {
    expect(titleArea(geometryOf(findings))).toEqual({
      x: 40,
      y: 26,
      width: 1200,
      height: 40,
    });
    expect(titleArea(geometryOf(findings, false))).toEqual({
      x: 40,
      y: 0,
      width: 1200,
      height: 26,
    });
  });

  it("lays a control on each column and block and a handle in each gap, at least the handle size across", () => {
    const overlay = canvasOverlay(geometryOf(findings), 40);
    expect(overlay.columns.map((item) => item.key)).toEqual([
      "0:0",
      "0:1",
      "1:0",
    ]);
    // Each column's control covers its share of the row's band: down to the
    // next row's top (395), and for the last row to the body's end (700).
    expect(overlay.columns.map(({ rect }) => [rect.y, rect.height])).toEqual([
      [78, 317],
      [78, 317],
      [395, 305],
    ]);
    expect(overlay.columns[1]?.rect.x).toBe(40 + 6 * twelfth);
    // An empty automatic row draws zero high and keeps its band.
    const empty = geometryOf(slideOf([[]], [[]]));
    const collapsed: SlideGeometry = {
      ...empty,
      rows: empty.rows.map((row, index) => {
        const y = index === 0 ? 78 : 90;
        return {
          rect: { ...row.rect, y, height: 0 },
          columns: row.columns.map((column) => ({
            ...column,
            rect: { ...column.rect, y, height: 0 },
          })),
        };
      }),
    };
    expect(
      canvasOverlay(collapsed, 40).columns.map(({ rect }) => [
        rect.y,
        rect.height,
      ]),
    ).toEqual([
      [78, 12],
      [90, 610],
    ]);
    expect(
      overlay.blocks.map(({ block, place }) => [block.block_id, place]),
    ).toEqual([
      ["b_1", { row: 0, column: 0, index: 0 }],
      ["b_2", { row: 0, column: 0, index: 1 }],
      ["b_3", { row: 0, column: 1, index: 0 }],
      ["b_4", { row: 1, column: 0, index: 0 }],
    ]);
    expect(overlay.columnBoundaries).toHaveLength(1);
    const [boundary] = overlay.columnBoundaries;
    expect(boundary).toMatchObject({ key: "column:0:0", row: 0, boundary: 0 });
    // Centred on the 28 px gap after column 1, which ends at 626.
    expect(boundary?.rect.x).toBeCloseTo(626 + 14 - 20);
    expect(boundary?.rect.width).toBe(40);
    expect(boundary?.rect.y).toBe(78);
    expect(boundary?.rect.height).toBe(305);
    expect(overlay.rowBoundaries).toEqual([
      {
        key: "row:0",
        boundary: 0,
        rect: { x: 40, y: 78 + 305 + 6 - 20, width: 1200, height: 40 },
      },
    ]);
  });
});
