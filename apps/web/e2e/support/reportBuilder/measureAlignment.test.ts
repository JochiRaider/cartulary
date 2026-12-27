import { expect, it } from "vitest";
import { measureAlignment, slideHeight, slideWidth } from "./measureAlignment";

function page(dx = 0, dy = 0) {
  const data = Buffer.alloc(slideWidth * slideHeight * 4, 255);
  for (const [x, y] of [
    [20, 30],
    [480, 600],
    [1020, 300],
  ] as const) {
    rect(data, x + dx, y + dy, 75, 30, 24);
  }
  return data;
}

function rect(
  data: Buffer,
  x: number,
  y: number,
  w: number,
  h: number,
  grey: number,
) {
  for (let row = y; row < y + h; row++) {
    const start = (row * slideWidth + x) * 4;
    for (let p = start; p < start + w * 4; p += 4) data.fill(grey, p, p + 3);
  }
}

it("accepts one CSS pixel on either axis and reports the direction", () => {
  const shifted = page(1, -1);
  expect(measureAlignment(page(), shifted)).toMatchObject({
    aligned: true,
    global: { dx: 1, dy: -1 },
  });
});

it("rejects two pixels of page drift and larger shifts outside the search window", () => {
  expect(measureAlignment(page(), page(-2, 0))).toMatchObject({
    aligned: false,
    global: { dx: -2, dy: 0 },
  });
  expect(measureAlignment(page(), page(0, 14)).aligned).toBe(false);
});

it("detects local movement with stationary anchors and subpixel edge shading", () => {
  const live = page(),
    pdf = page();
  rect(live, 360, 320, 32, 12, 176);
  rect(pdf, 360, 322, 32, 12, 180);
  expect(measureAlignment(live, pdf)).toMatchObject({
    aligned: false,
    global: { dx: 0, dy: 0 },
    worst: { x: 320, y: 288, dx: 0, dy: 2 },
  });
});

it("detects missing and extra detail inside an otherwise aligned region", () => {
  const live = page(),
    pdf = page();
  rect(live, 108, 30, 1, 4, 0);
  for (const [a, b] of [
    [live, pdf],
    [pdf, live],
  ] as const) {
    expect(measureAlignment(a, b)).toMatchObject({
      aligned: false,
      global: { dx: 0, dy: 0 },
      peak: { x: 108, y: 30 },
    });
  }
});

// The edge of a pie chart's slice where it crosses the corner of a tile, as
// the screen and then the PDF rasterizer shaded it: grey by pixel, in rows
// from (638, 141). The tile at (640, 0) holds the corner of it: one pixel with
// ink on the screen and two in the PDF.
const screenEdge = [
  [255, 255, 255, 255, 255, 255],
  [188, 254, 255, 255, 255, 255],
  [84, 115, 215, 255, 255, 255],
  [84, 84, 84, 151, 246, 255],
  [84, 84, 84, 84, 103, 215],
  [84, 84, 84, 84, 84, 84],
];
const printEdge = [
  [255, 255, 255, 255, 255, 255],
  [159, 246, 255, 254, 255, 255],
  [84, 101, 196, 255, 255, 255],
  [84, 84, 84, 131, 233, 255],
  [84, 84, 84, 84, 92, 180],
  [84, 84, 84, 84, 84, 84],
];

function edge(data: Buffer, greys: readonly (readonly number[])[]) {
  for (const [row, line] of greys.entries())
    for (const [column, grey] of line.entries())
      rect(data, 638 + column, 141 + row, 1, 1, grey);
}

it("places a tile by a whole pixel of ink and not by the shading of an edge", () => {
  // Sliding one picture two pixels along the edge fits the tile's corner
  // best, and shows nothing: the two pictures are in one place.
  const live = page(),
    pdf = page();
  edge(live, screenEdge);
  edge(pdf, printEdge);
  expect(measureAlignment(live, pdf)).toMatchObject({
    aligned: true,
    worst: { dx: 0, dy: 0 },
  });
  // One whole pixel found two pixels away is a moved feature.
  const moved = page();
  edge(moved, printEdge);
  rect(live, 700, 100, 1, 1, 0);
  rect(moved, 702, 100, 1, 1, 0);
  expect(measureAlignment(live, moved)).toMatchObject({
    aligned: false,
    worst: { x: 640, y: 0, dx: 2, dy: 0 },
  });
});

it("refuses empty or truncated comparisons", () => {
  const white = Buffer.alloc(slideWidth * slideHeight * 4, 255);
  expect(measureAlignment(white, white).aligned).toBe(false);
  const faint = Buffer.from(white);
  rect(faint, 48, 48, 60, 1, 200);
  expect(measureAlignment(faint, white).aligned).toBe(false);
  expect(measureAlignment(white, faint).aligned).toBe(false);
  expect(() => measureAlignment(page(), white.subarray(4))).toThrow();
});
