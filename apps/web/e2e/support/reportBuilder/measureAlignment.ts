import assert from "node:assert/strict";

// Keep the reference dimensions independent of the renderer.
export const slideWidth = 1280;
export const slideHeight = 720;
const tileWidth = 160;
const tileHeight = 144;
const tolerance = 1;
const radius = tolerance + 1;
const stride = slideWidth + 2 * radius;

// Test the origin first so a featureless area or the length of a straight
// line cannot create displacement on a visually indistinguishable axis.
const offsets: { dx: number; dy: number; delta: number }[] = [];
for (let dy = -radius; dy <= radius; dy++) {
  for (let dx = -radius; dx <= radius; dx++) {
    offsets.push({ dx, dy, delta: dy * stride + dx });
  }
}
const distance = (x: number, y: number) => Math.max(Math.abs(x), Math.abs(y));
offsets.sort((a, b) => a.dx ** 2 + a.dy ** 2 - (b.dx ** 2 + b.dy ** 2));

// The error of one pixel that one picture inks fully and the other leaves
// blank: the measure counts it from both pictures.
const wholePixel = 2 * 255 ** 2;

// `evidence` is how much less error a place beyond the tolerance must have
// than the best place within it.
function bestOffset(errors: Float64Array, evidence = 0) {
  let best = Infinity;
  let shift = { dx: 0, dy: 0 };
  let far = Infinity;
  let farShift = shift;
  for (const [i, { dx, dy }] of offsets.entries()) {
    const error = errors[i] ?? Infinity;
    if (distance(dx, dy) > tolerance) {
      if (error < far) {
        far = error;
        farShift = { dx, dy };
      }
    } else if (error < best) {
      best = error;
      shift = { dx, dy };
    }
  }
  return far < best - evidence ? farShift : shift;
}

// Compare coverage. Subpixel smoothing on screen can split the channels
// of a glyph edge. The PDF rasterizer uses grayscale smoothing. Pad each
// side with paper so looking left of x=0 never samples the previous row.
function ink(rgba: Uint8Array) {
  assert.equal(rgba.length, slideWidth * slideHeight * 4);
  const result = new Uint8Array(stride * (slideHeight + 2 * radius));
  let src = 0;
  for (let y = 0; y < slideHeight; y++) {
    let dest = (y + radius) * stride + radius;
    for (let x = 0; x < slideWidth; x++, src += 4) {
      const sum =
        (rgba[src] ?? 0) + (rgba[src + 1] ?? 0) + (rgba[src + 2] ?? 0);
      result[dest++] = 255 - Math.round(sum / 3);
    }
  }
  return result;
}

// A coherent shift can be smaller than one tile. For each pixel in either
// picture, check how much ink the other lacks anywhere within one pixel.
// Include missing white space (a filled-in hole) as well as missing strokes.
function unsupported(value: number, other: Uint8Array, at: number) {
  let low = 255,
    high = 0;
  for (let row = at - stride; row <= at + stride; row += stride) {
    for (let i = row - 1; i <= row + 1; i++) {
      const sample = other[i] ?? 0;
      low = Math.min(low, sample);
      high = Math.max(high, sample);
    }
  }
  return Math.max(low - value, value - high, 0);
}

export function measureAlignment(screen: Uint8Array, print: Uint8Array) {
  const a = ink(screen),
    b = ink(print);
  const page = new Float64Array(offsets.length);
  let occupied = 0;
  let worst = { x: 0, y: 0, dx: 0, dy: 0 };
  let peak = { x: 0, y: 0, ink: 0 };
  for (let top = 0; top < slideHeight; top += tileHeight) {
    for (let left = 0; left < slideWidth; left += tileWidth) {
      const tile = new Float64Array(offsets.length);
      let content = false;
      for (let y = top; y < top + tileHeight; y++) {
        let i = (y + radius) * stride + radius + left;
        for (let x = left; x < left + tileWidth; x++, i++) {
          const live = a[i] ?? 0,
            pdf = b[i] ?? 0;
          if (live || pdf) content = true;
          if (live !== pdf) {
            const gap = Math.max(
              unsupported(live, b, i),
              unsupported(pdf, a, i),
            );
            if (gap > peak.ink) peak = { x, y, ink: gap };
          }
          // Symmetric squared error includes the background, so moving
          // across a tile boundary cannot hide a missing or extra element.
          for (let k = 0; k < offsets.length; k++) {
            const delta = offsets[k]?.delta ?? 0;
            tile[k] =
              (tile[k] ?? 0) +
              (live - (b[i + delta] ?? 0)) ** 2 +
              (pdf - (a[i - delta] ?? 0)) ** 2;
          }
        }
      }
      for (let k = 0; k < tile.length; k++)
        page[k] = (page[k] ?? 0) + (tile[k] ?? 0);
      if (!content) continue;
      occupied++;
      // A tile is placed by its ink. Where the edge of a curve crosses a
      // tile's corner the tile holds a few part-covered pixels, which the
      // screen and the PDF rasterizer shade differently; sliding one
      // picture along that edge fits them a little better at any distance.
      // So a tile lies beyond the tolerance only when that fits it better
      // than every place within the tolerance by a whole pixel of ink.
      const { dx, dy } = bestOffset(tile, wholePixel);
      if (distance(dx, dy) > distance(worst.dx, worst.dy))
        worst = { x: left, y: top, dx, dy };
    }
  }
  const global = bestOffset(page);
  // A majority of a pixel of uncovered ink is a missing feature, even
  // when the remainder of the region is perfectly aligned.
  const aligned =
    a.some(Boolean) &&
    b.some(Boolean) &&
    distance(global.dx, global.dy) <= tolerance &&
    distance(worst.dx, worst.dy) <= tolerance &&
    peak.ink < 128;
  return { aligned, global, occupied, worst, peak };
}
