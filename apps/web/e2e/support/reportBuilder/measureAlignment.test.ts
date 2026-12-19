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

it("refuses empty or truncated comparisons", () => {
  const white = Buffer.alloc(slideWidth * slideHeight * 4, 255);
  expect(measureAlignment(white, white).aligned).toBe(false);
  const faint = Buffer.from(white);
  rect(faint, 48, 48, 60, 1, 200);
  expect(measureAlignment(faint, white).aligned).toBe(false);
  expect(measureAlignment(white, faint).aligned).toBe(false);
  expect(() => measureAlignment(page(), white.subarray(4))).toThrow();
});
