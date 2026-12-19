import { expect, type Locator } from "@playwright/test";
import type { Rect, RGB, Size } from "./expectations";

// Read the pixels of the actual decoded image. Never sample overlaid marks,
// captions, or covers that only appear to obscure a retained source image.
export async function expectPicture(
  image: Locator,
  check: {
    size: Size;
    probe?: Size;
    colour?: RGB;
    absent?: RGB;
    black?: Rect;
    transparent?: boolean;
  },
) {
  await expect(image).toBeVisible();
  const result = await image.evaluate(async (node, options) => {
    if (!(node instanceof HTMLImageElement)) throw new Error("Not an image");
    await node.decode();
    const c = document.createElement("canvas");
    const w = node.naturalWidth;
    c.width = w;
    const h = node.naturalHeight;
    c.height = h;
    const ctx = c.getContext("2d");
    if (!ctx) throw new Error("No canvas");
    ctx.drawImage(node, 0, 0);
    const { data } = ctx.getImageData(0, 0, w, h);
    let forbidden = 0,
      transparent = 0,
      obscured = 0;
    const { absent, black, probe } = options;
    for (let at = 0; at < data.length; at += 4) {
      const x = (at / 4) % w,
        y = Math.floor(at / 4 / w);
      if (
        absent &&
        data[at] === absent[0] &&
        data[at + 1] === absent[1] &&
        data[at + 2] === absent[2]
      )
        forbidden++;
      if (data[at + 3] === 0) transparent++;
      if (
        black &&
        x >= black.x &&
        x < black.x + black.w &&
        y >= black.y &&
        y < black.y + black.h &&
        data[at] === 0 &&
        data[at + 1] === 0 &&
        data[at + 2] === 0 &&
        data[at + 3] === 255
      )
        obscured++;
    }
    const offset = probe ? 4 * (w * probe[1] + probe[0]) : 0;
    return {
      size: [w, h],
      colour: [...data.slice(offset, offset + 3)],
      forbidden,
      transparent,
      obscured,
    };
  }, check);
  expect(result.size).toEqual(check.size);
  expect(result.forbidden).toBe(0);
  if (check.colour) expect(result.colour).toEqual(check.colour);
  if (check.black) expect(result.obscured).toBe(check.black.w * check.black.h);
  if (check.transparent) {
    expect(result.transparent).toBeGreaterThan(0);
    expect(result.transparent).toBeLessThan(check.size[0] * check.size[1]);
  }
}
