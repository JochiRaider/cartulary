import { cartularyDesignTokenVars } from "@cartulary/ui-contracts";
import type { Locator, Page } from "@playwright/test";

export type DrawnPoint = { readonly x: number; readonly y: number };
/** A drawn line between two vertices' centers, to be measured. */
export type DrawnSegment = {
  readonly from: DrawnPoint;
  readonly to: DrawnPoint;
  readonly selected: boolean;
};

/** What a screenshot of the drawing's region shows, in the region's CSS px. */
export type DrawnMarks = {
  /** The center of every vertex's shape, selected or not. */
  readonly vertices: readonly DrawnPoint[];
  /** The center of the pixels painted as selected, when there are any. */
  readonly selected: DrawnPoint | null;
  readonly selectedPixels: number;
  /** The pixels painted in a line's resting color. */
  readonly linePixels: number;
  /** How far a resting vertex's shape reaches across, in CSS px. */
  readonly vertexDiameter: number | null;
  /**
   * The selected vertex along a line through its center: the painted length
   * (its shape and the ring's two sides) and the ring's outer extent.
   */
  readonly selectedVertex: {
    readonly painted: number;
    readonly outer: number;
  } | null;
  /** The drawn width of each segment asked about, in CSS px. */
  readonly lineWidths: readonly number[];
  readonly width: number;
  readonly height: number;
};

export function graphDrawingRegion(page: Page): Locator {
  return page.getByRole("application", { name: "Graph drawing" });
}

/**
 * Reads the drawing as an analyst sees it. A mark on the canvas is not an
 * element, so the marks are found by the token colors they are painted in:
 * a resting vertex, a selected mark and a resting line each have their own.
 */
export async function drawnMarks(
  page: Page,
  segments: readonly DrawnSegment[] = [],
): Promise<DrawnMarks> {
  const region = graphDrawingRegion(page);
  const image = await region.screenshot({ animations: "disabled" });
  return await page.evaluate(
    async ({ encoded, colors, segments }) => {
      const picture = new Image();
      picture.src = `data:image/png;base64,${encoded}`;
      await picture.decode();
      const { naturalWidth: width, naturalHeight: height } = picture;
      const canvas = document.createElement("canvas");
      canvas.width = width;
      canvas.height = height;
      const context = canvas.getContext("2d");
      if (!context) throw new Error("No 2D context to read the capture");
      context.drawImage(picture, 0, 0);
      const { data } = context.getImageData(0, 0, width, height);
      const rgb = (hex: string) =>
        [1, 3, 5].map((at) => Number.parseInt(hex.slice(at, at + 2), 16));
      const scale = width / colors.cssWidth;
      const near = (at: number, hex: string, by: number) =>
        rgb(hex).every(
          (channel, index) =>
            Math.abs((data[4 * at + index] ?? 0) - channel) <= by,
        );
      // A line a pixel wide is smoothed, so its pixels lie between the
      // surface's color and the line's.
      const surface = rgb(colors.surface);
      const blended = (at: number, hex: string) => {
        const shares = rgb(hex).map(
          (channel, index) =>
            ((data[4 * at + index] ?? 0) - (surface[index] ?? 0)) /
            (channel - (surface[index] ?? 0)),
        );
        const share = shares.reduce((sum, value) => sum + value, 0) / 3;
        return (
          share >= 0.3 &&
          share <= 1.05 &&
          shares.every((value) => Math.abs(value - share) <= 0.12)
        );
      };
      /** How much of a pixel is painted in a color over the surface. */
      const share = (x: number, y: number, hex: string) => {
        if (x < 0 || y < 0 || x >= width || y >= height) return 0;
        const at = Math.round(y) * width + Math.round(x);
        const parts = rgb(hex).map(
          (channel, index) =>
            ((data[4 * at + index] ?? 0) - (surface[index] ?? 0)) /
            (channel - (surface[index] ?? 0)),
        );
        const mean = parts.reduce((sum, value) => sum + value, 0) / 3;
        return Math.min(1, Math.max(0, mean));
      };
      /**
       * The painted length through a center, along its row and along its
       * column. A line that leaves the center along one of the two adds to
       * that one only, so the lesser is the mark's own.
       */
      const across = (
        center: { x: number; y: number },
        hex: string,
        reach: number,
      ) => {
        const sums = [0, 0];
        const ends = [
          [reach, -reach],
          [reach, -reach],
        ];
        for (let step = -reach; step <= reach; step += 1) {
          const parts = [
            share(center.x + step, center.y, hex),
            share(center.x, center.y + step, hex),
          ];
          parts.forEach((part, axis) => {
            sums[axis] = (sums[axis] ?? 0) + part;
            const end = ends[axis];
            if (part < 0.5 || end === undefined) return;
            end[0] = Math.min(end[0] ?? 0, step);
            end[1] = Math.max(end[1] ?? 0, step);
          });
        }
        const axis = (sums[0] ?? 0) <= (sums[1] ?? 0) ? 0 : 1;
        const end = ends[axis] ?? [0, 0];
        return {
          painted: (sums[axis] ?? 0) / scale,
          outer: ((end[1] ?? 0) - (end[0] ?? 0) + 1) / scale,
        };
      };
      // 1 is a resting vertex's color and 2 the selected color; 0 once read.
      const painted = new Uint8Array(width * height);
      let selectedPixels = 0;
      let selectedX = 0;
      let selectedY = 0;
      let linePixels = 0;
      for (let at = 0; at < width * height; at += 1) {
        if (near(at, colors.selected, 6)) {
          painted[at] = 2;
          selectedPixels += 1;
          selectedX += at % width;
          selectedY += Math.floor(at / width);
        } else if (near(at, colors.vertex, 8)) painted[at] = 1;
        else if (blended(at, colors.line)) linePixels += 1;
      }
      // A shape is a run of touching pixels of one of the two colors. A
      // selected line is long and thin, so it is told from a selected shape
      // by its extent.
      const shapes: { x: number; y: number; count: number; color: number }[] =
        [];
      for (let start = 0; start < width * height; start += 1) {
        const color = painted[start] ?? 0;
        if (color === 0) continue;
        const queue = [start];
        painted[start] = 0;
        let count = 0;
        let sumX = 0;
        let sumY = 0;
        let minX = width;
        let maxX = 0;
        let minY = height;
        let maxY = 0;
        while (queue.length > 0) {
          const at = queue.pop() ?? 0;
          const x = at % width;
          const y = Math.floor(at / width);
          count += 1;
          sumX += x;
          sumY += y;
          minX = Math.min(minX, x);
          maxX = Math.max(maxX, x);
          minY = Math.min(minY, y);
          maxY = Math.max(maxY, y);
          for (let dy = -1; dy <= 1; dy += 1)
            for (let dx = -1; dx <= 1; dx += 1) {
              const nx = x + dx;
              const ny = y + dy;
              if (nx < 0 || ny < 0 || nx >= width || ny >= height) continue;
              const next = ny * width + nx;
              if (painted[next] !== color) continue;
              painted[next] = 0;
              queue.push(next);
            }
        }
        const extent = Math.max(maxX - minX, maxY - minY) / scale;
        if (count >= 6 && extent <= 16)
          shapes.push({ x: sumX / count, y: sumY / count, count, color });
      }
      // A selected vertex's ring and its disc are two runs about one center.
      const vertices: { x: number; y: number }[] = [];
      for (const shape of shapes.sort((a, b) => b.count - a.count)) {
        const at = { x: shape.x / scale, y: shape.y / scale };
        if (
          !vertices.some((seen) => Math.hypot(seen.x - at.x, seen.y - at.y) < 8)
        )
          vertices.push(at);
      }
      vertices.sort((a, b) => a.x - b.x || a.y - b.y);
      const diameters = shapes
        .filter((shape) => shape.color === 1)
        .map((shape) => across(shape, colors.vertex, 8 * scale).painted)
        .sort((a, b) => a - b);
      const median = diameters[Math.floor(diameters.length / 2)];
      const selectedShape = shapes.find((shape) => shape.color === 2);
      const lineWidths = segments.map(({ from, to, selected }) => {
        // The middle third of the segment, clear of both vertices.
        const length = Math.hypot(to.x - from.x, to.y - from.y) * scale;
        const along = {
          x: ((to.x - from.x) * scale) / length,
          y: ((to.y - from.y) * scale) / length,
        };
        const reach = 6 * scale;
        const hex = selected ? colors.selected : colors.line;
        let painted = 0;
        const [x0, x1] = [from.x, to.x]
          .map((x) => x * scale)
          .sort((a, b) => a - b);
        const [y0, y1] = [from.y, to.y]
          .map((y) => y * scale)
          .sort((a, b) => a - b);
        for (
          let y = Math.floor((y0 ?? 0) - reach);
          y <= (y1 ?? 0) + reach;
          y += 1
        )
          for (
            let x = Math.floor((x0 ?? 0) - reach);
            x <= (x1 ?? 0) + reach;
            x += 1
          ) {
            const dx = x - from.x * scale;
            const dy = y - from.y * scale;
            const run = dx * along.x + dy * along.y;
            const off = dy * along.x - dx * along.y;
            if (run < length / 3 || run >= (2 * length) / 3) continue;
            if (Math.abs(off) > reach) continue;
            painted += share(x, y, hex);
          }
        return painted / (length / 3) / scale;
      });
      return {
        vertices,
        selected:
          selectedPixels === 0
            ? null
            : {
                x: selectedX / selectedPixels / scale,
                y: selectedY / selectedPixels / scale,
              },
        selectedPixels,
        linePixels,
        vertexDiameter: median ?? null,
        selectedVertex: selectedShape
          ? across(selectedShape, colors.selected, 12 * scale)
          : null,
        lineWidths,
        width: width / scale,
        height: height / scale,
      };
    },
    {
      encoded: image.toString("base64"),
      segments: [...segments],
      colors: {
        vertex: cartularyDesignTokenVars["--ct-colors-ink-muted"],
        selected: cartularyDesignTokenVars["--ct-colors-ink"],
        line: cartularyDesignTokenVars["--ct-colors-ink-subtle"],
        surface: cartularyDesignTokenVars["--ct-colors-surface-1"],
        cssWidth: (await region.boundingBox())?.width ?? 1,
      },
    },
  );
}

/** Presses the drawing at a point of its region. */
export async function pressDrawing(page: Page, at: DrawnPoint) {
  await graphDrawingRegion(page).click({ position: { x: at.x, y: at.y } });
}
