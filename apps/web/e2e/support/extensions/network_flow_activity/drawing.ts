import { cartularyDesignTokenVars } from "@cartulary/ui-contracts";
import type { CDPSession, Locator, Page } from "@playwright/test";

export type DrawnPoint = { readonly x: number; readonly y: number };
/**
 * How a mark is painted: at rest, which a mark joined to the selection also
 * is; muted, as a mark the selection leaves out; or raised, as the selected
 * mark and the mark under the pointer are.
 */
export type DrawnPaint = "resting" | "muted" | "raised";
/** A drawn vertex: its center, and what its shape shows. All in CSS px. */
export type DrawnVertex = DrawnPoint & {
  readonly paint: DrawnPaint;
  /** How far the shape reaches across. */
  readonly diameter: number;
  /** A ring about the shape: its gap from the shape's edge and its width. */
  readonly ring: { readonly gap: number; readonly width: number } | null;
  /**
   * The side of the shape on which text lies where its label would, or null
   * for neither. A text between two shapes can lie so for both: it is then
   * the right of the first and the left of the second.
   */
  readonly label: "right" | "left" | null;
};
/** A straight line between two drawn vertices, to be measured. */
export type DrawnSegment = {
  readonly from: DrawnVertex;
  readonly to: DrawnVertex;
};
/** What shows of a line between two vertices, clear of both. */
export type DrawnLine = {
  /** Its paint, or null where too little of it shows to tell. */
  readonly paint: DrawnPaint | null;
  /** The paint laid across the line, in CSS px: its width times its strength. */
  readonly painted: number;
  /** How strongly its best-covered pixels are painted: 1, or a faint line's opacity. */
  readonly strength: number;
  /**
   * The paint laid across the line just before its second end, over
   * `painted`: more than one where the line widens into an arrowhead. Null
   * where a label or the second end's ring lies over that part of the line.
   * It tells nothing where many other lines run to the same end.
   */
  readonly head: number | null;
};

/** What a screenshot of the drawing's region shows, in the region's CSS px. */
export type DrawnMarks = {
  /**
   * Every vertex's shape that is found, from left to right: one of at least
   * the least diameter asked for, with at least four fifths of its edge
   * showing. A label over a vertex hides a part of its edge, and so does a
   * line, an arrowhead or another shape of its own color that runs into it.
   */
  readonly vertices: readonly DrawnVertex[];
  /** The pixels painted in a line's resting color. */
  readonly linePixels: number;
  /** Each segment asked about, in the order asked. */
  readonly lines: readonly DrawnLine[];
  readonly width: number;
  readonly height: number;
};

export function graphDrawingRegion(page: Page): Locator {
  return page.getByRole("application", { name: "Graph drawing" });
}

const captureSessions = new WeakMap<Page, CDPSession>();

/**
 * Has every reader below capture this page's drawing through `session`. A
 * Playwright screenshot puts the page back to its context's pixel ratio, so a
 * test that changes the ratio captures through the session that changed it.
 */
export function captureDrawingThrough(page: Page, session: CDPSession): void {
  captureSessions.set(page, session);
}

async function captureDrawing(page: Page): Promise<Buffer> {
  const session = captureSessions.get(page);
  if (!session)
    return await graphDrawingRegion(page).screenshot({
      animations: "disabled",
    });
  const { data } = await session.send("Page.captureScreenshot", {
    format: "png",
    clip: { ...(await captureFrame(page)), scale: 1 },
  });
  return Buffer.from(data, "base64");
}

/**
 * Reads the drawing as an analyst sees it. A mark on the canvas is not an
 * element, so the marks are found by the token colors they are painted in.
 * The four colors lie close to one line from the surface's color, so a pixel
 * is told by how far along its color's line it lies and how far off it.
 */
export async function drawnMarks(
  page: Page,
  segments: readonly DrawnSegment[] = [],
  /**
   * The least diameter of a shape taken for a vertex. The least vertex of a
   * drawing of at most 1,000 lines is 6 CSS px across, and a stroke of a
   * label and the arrowhead of a muted line are smaller. A shape of about
   * that size is not told from a square as wide: a piece of a selected line
   * that shows between a vertex and a label reads as a vertex as wide as
   * the line, and so does a clump of smaller marks. Where a drawing has
   * such pieces, ask for more than their width. A larger drawing's least
   * vertex is 3 CSS px across; asked for those, the reader also returns a
   * label's strokes.
   */
  least = 5.2,
  /**
   * Reads only the vertices whose center lies within `reach` CSS px of a
   * point. Finding a vertex takes most of the time a drawing of a thousand
   * needs.
   */
  about: (DrawnPoint & { readonly reach: number }) | null = null,
): Promise<DrawnMarks> {
  const image = await captureDrawing(page);
  const frame = await captureFrame(page);
  return await page.evaluate(
    async ({ encoded, colors, cssWidth, segments, least, about }) => {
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
      const scale = width / cssWidth;
      const rgb = (hex: string) =>
        [1, 3, 5].map((at) => Number.parseInt(hex.slice(at, at + 2), 16));
      const surface = rgb(colors.surface);
      type Paint = "resting" | "muted" | "raised";
      /** Each paint's color as a step from the surface's color. */
      const step = (hex: string) =>
        rgb(hex).map((channel, index) => channel - (surface[index] ?? 0));
      const steps = {
        vertex: step(colors.vertex),
        line: step(colors.line),
        muted: step(colors.muted),
        raised: step(colors.raised),
      };
      const dot = (a: readonly number[], b: readonly number[]) =>
        a.reduce((sum, value, index) => sum + value * (b[index] ?? 0), 0);
      /**
       * The pixel a point lies in, read against one color: how far its
       * color lies from the surface's, how far along the line to that color
       * and how far off that line. Pixel `n` reaches from `n` to `n + 1`.
       */
      const against = (x: number, y: number, to: readonly number[]) => {
        const px = Math.floor(x);
        const py = Math.floor(y);
        if (px < 0 || py < 0 || px >= width || py >= height)
          return { far: 0, along: 0, off: 0 };
        const at = 4 * (py * width + px);
        const from = surface.map((channel, index) => {
          return (data[at + index] ?? 0) - channel;
        });
        const along = dot(from, to) / dot(to, to);
        return {
          far: Math.hypot(...from),
          along,
          off: Math.hypot(
            ...from.map((value, index) => value - along * (to[index] ?? 0)),
          ),
        };
      };
      /**
       * How much of a pixel is painted in a color over the surface, or zero
       * where the pixel's color lies off that color's line: another color
       * of the four at any strength worth counting does.
       */
      const share = (x: number, y: number, to: readonly number[]) => {
        // Most of a drawing is bare surface, which holds no paint.
        const at = 4 * (Math.floor(y) * width + Math.floor(x));
        if (
          data[at] === surface[0] &&
          data[at + 1] === surface[1] &&
          data[at + 2] === surface[2]
        )
          return 0;
        const { far, along, off } = against(x, y, to);
        if (off > 1.5 + 0.02 * far) return 0;
        return Math.min(1, Math.max(0, along));
      };
      /**
       * A color's share at a point between pixels: each of the four pixels
       * about the point counts by how near its center lies.
       */
      const shareBetween = (x: number, y: number, to: readonly number[]) => {
        const left = Math.floor(x - 0.5) + 0.5;
        const top = Math.floor(y - 0.5) + 0.5;
        const right = x - left;
        const down = y - top;
        return (
          (1 - right) * (1 - down) * share(left, top, to) +
          right * (1 - down) * share(left + 1, top, to) +
          (1 - right) * down * share(left, top + 1, to) +
          right * down * share(left + 1, top + 1, to)
        );
      };
      const vertexStep: Record<Paint, readonly number[]> = {
        resting: steps.vertex,
        muted: steps.muted,
        raised: steps.raised,
      };
      const lineStep: Record<Paint, readonly number[]> = {
        resting: steps.line,
        muted: steps.muted,
        raised: steps.raised,
      };
      const paints: readonly Paint[] = ["resting", "muted", "raised"];
      const middle = (values: number[], at = 0.5) => {
        const sorted = [...values].sort((a, b) => a - b);
        return sorted[Math.floor((sorted.length - 1) * at)] ?? 0;
      };

      /**
       * A vertex is a disc of one paint. Along a ray from a point inside it
       * the paint ends at the disc's edge. A line, an arrowhead or a
       * touching shape of the same paint carries the paint further on the
       * rays it lies on, and a label over the disc ends the rays under it
       * sooner, so the disc's edge is where the most rays end. Lengths from
       * here to the found shapes are in the capture's pixels.
       */
      const rays = 48;
      const pace = 0.25;
      /**
       * How far apart two rays end that end at one edge. Another color
       * under a disc's edge moves where the edge reads by up to a quarter
       * of a pixel.
       */
      const same = 0.4;
      type Point = { x: number; y: number };
      type Direction = { dx: number; dy: number };
      const directions: readonly Direction[] = Array.from(
        { length: rays },
        (_, ray) => {
          const angle = (2 * Math.PI * ray) / rays;
          return { dx: Math.cos(angle), dy: Math.sin(angle) };
        },
      );
      /**
       * Where along a ray a color's share next passes one half, falling or
       * rising: between the two readings it passes between. Null where it
       * does not before `end`.
       */
      const passes = (
        from: Point,
        { dx, dy }: Direction,
        to: readonly number[],
        start: number,
        end: number,
        falling: boolean,
      ) => {
        let before = shareBetween(from.x + dx * start, from.y + dy * start, to);
        for (let at = start + pace; at <= end; at += pace) {
          const here = shareBetween(from.x + dx * at, from.y + dy * at, to);
          if (
            falling ? before >= 0.5 && here < 0.5 : before < 0.5 && here >= 0.5
          )
            return at - pace + (pace * (before - 0.5)) / (before - here);
          before = here;
        }
        return null;
      };
      /** How far a paint reaches from a point inside it, on each ray. */
      const reachesFrom = (from: Point, paint: Paint) => {
        const to = vertexStep[paint];
        const end = 24 * scale;
        const inside = shareBetween(from.x, from.y, to) >= 0.5;
        return directions.map((direction) =>
          inside ? (passes(from, direction, to, 0, end, true) ?? end) : 0,
        );
      };
      /**
       * The rays that end at a shape's own edge: those of the reach that
       * the most rays end within `slack` of.
       */
      const edgeOf = (reaches: readonly number[], slack: number) => {
        let most: number[] = [];
        for (const about of reaches) {
          const together = reaches.flatMap((reach, ray) =>
            Math.abs(reach - about) <= slack ? [ray] : [],
          );
          if (together.length > most.length) most = together;
        }
        return most;
      };
      /**
       * The disc that the rays of an edge end at: its radius, and how far
       * the point they start from lies from its center. A ray's reach is
       * the radius less the point's offset along the ray; the least squares
       * over the rays give the three numbers. Null where the rays are too
       * few to give them.
       */
      const discFrom = (
        reaches: readonly number[],
        edge: readonly number[],
      ) => {
        let n = 0;
        let sx = 0;
        let sy = 0;
        let sxx = 0;
        let sxy = 0;
        let syy = 0;
        let sr = 0;
        let srx = 0;
        let sry = 0;
        for (const ray of edge) {
          const { dx, dy } = directions[ray] ?? { dx: 0, dy: 0 };
          const reach = reaches[ray] ?? 0;
          n += 1;
          sx += dx;
          sy += dy;
          sxx += dx * dx;
          sxy += dx * dy;
          syy += dy * dy;
          sr += reach;
          srx += reach * dx;
          sry += reach * dy;
        }
        // reach = radius - x * dx - y * dy, for every ray of the edge.
        const det = (m: readonly number[]) =>
          (m[0] ?? 0) *
            ((m[4] ?? 0) * (m[8] ?? 0) - (m[5] ?? 0) * (m[7] ?? 0)) -
          (m[1] ?? 0) *
            ((m[3] ?? 0) * (m[8] ?? 0) - (m[5] ?? 0) * (m[6] ?? 0)) +
          (m[2] ?? 0) * ((m[3] ?? 0) * (m[7] ?? 0) - (m[4] ?? 0) * (m[6] ?? 0));
        const whole = det([n, -sx, -sy, -sx, sxx, sxy, -sy, sxy, syy]);
        if (n < 3 || whole < 1e-6) return null;
        return {
          radius: det([sr, -sx, -sy, -srx, sxx, sxy, -sry, sxy, syy]) / whole,
          x: det([n, sr, -sy, -sx, -srx, sxy, -sy, -sry, syy]) / whole,
          y: det([n, -sx, sr, -sx, sxx, -srx, -sy, sxy, -sry]) / whole,
        };
      };
      /**
       * The disc about a point inside a shape: its center, found from the
       * point by the rays of its edge, its radius, and whether the shape is
       * a disc at all. It is one where at least four fifths of the rays
       * end at its edge: a vertex that a line and an arrowhead of its own
       * paint run into keeps over nine tenths. A line is none, whose paint
       * ends at its two sides only, nor is a piece of a line that shows
       * between two labels, which keeps about two thirds. Neither is an
       * arrowhead, nor a patch that many crossing lines of one paint fill
       * beside a vertex.
       */
      const discAbout = (start: Point, paint: Paint) => {
        let center = start;
        let reaches = reachesFrom(center, paint);
        // The point lies up to a pixel from the center at first, and the
        // rays of the edge then end up to a pixel apart.
        let slack = 1;
        for (let pass = 0; pass < 6; pass += 1) {
          const fit = discFrom(reaches, edgeOf(reaches, slack));
          if (fit === null) break;
          const off = Math.hypot(fit.x, fit.y);
          // A point this far from the center it implies is in no disc.
          if (off > 2 + fit.radius / 2) break;
          slack = same;
          if (off < 0.03) break;
          center = { x: center.x - fit.x, y: center.y - fit.y };
          reaches = reachesFrom(center, paint);
        }
        const edge = edgeOf(reaches, same);
        const radius = middle(edge.map((ray) => reaches[ray] ?? 0));
        return {
          center,
          reaches,
          edge,
          radius,
          round: edge.length >= 0.8 * rays,
        };
      };
      /**
       * A ring about a disc: on the rays of the disc's edge, a band of the
       * raised color beyond a gap. Its gap from the disc's edge and its
       * width, each the middle one over those rays.
       */
      const ringAbout = (
        center: Point,
        reaches: readonly number[],
        edge: readonly number[],
      ) => {
        const gaps: number[] = [];
        const widths: number[] = [];
        for (const ray of edge) {
          const direction = directions[ray] ?? { dx: 0, dy: 0 };
          const reach = reaches[ray] ?? 0;
          const end = reach + 8 * scale;
          const begins = passes(
            center,
            direction,
            steps.raised,
            reach,
            end,
            false,
          );
          if (begins === null || begins - reach > 3.5 * scale) continue;
          const ends = passes(
            center,
            direction,
            steps.raised,
            begins,
            end,
            true,
          );
          if (ends === null) continue;
          gaps.push((begins - reach) / scale);
          widths.push((ends - begins) / scale);
        }
        return gaps.length >= 0.6 * edge.length
          ? { gap: middle(gaps), width: middle(widths) }
          : null;
      };
      /**
       * Whether text lies beside a shape where its own label would: several
       * strokes in a row. A label's text begins 6 CSS px past its vertex's
       * edge and a ring ends 4 past it, so the row is read from 5 past the
       * edge, and text whose first stroke begins over 8 CSS px on is another
       * vertex's.
       */
      const textBeside = (
        center: { x: number; y: number },
        radius: number,
        away: 1 | -1,
      ) => {
        const from = center.x + away * (radius + 5) * scale;
        for (let row = -2; row <= 2; row += 1) {
          let strokes = 0;
          let inked = false;
          let begins = Number.POSITIVE_INFINITY;
          for (let at = 0; at < 40 * scale; at += 1) {
            const part = share(
              from + away * at,
              center.y + row * scale,
              steps.raised,
            );
            if (part >= 0.5 && !inked) {
              strokes += 1;
              begins = Math.min(begins, at);
            }
            inked = part >= 0.5;
          }
          if (strokes >= 4 && begins <= 8 * scale) return true;
        }
        return false;
      };

      // A pixel belongs to a paint's shapes where it is wholly that paint.
      const whole = (at: number, to: readonly number[]) =>
        share(at % width, Math.floor(at / width), to) >= 0.92;
      let linePixels = 0;
      for (let at = 0; at < width * height; at += 1)
        if (share(at % width, Math.floor(at / width), steps.line) >= 0.3)
          linePixels += 1;
      /**
       * The centers of a mask's widest places: each is farther from the
       * mask's edge than every pixel about it, and at least as far as a
       * shape of the least diameter is. A shape is widest at its center,
       * whatever line, arrowhead or second shape of its own paint runs into
       * it; a line's or an arrowhead's widest place is narrower than a
       * shape's.
       */
      const widest = (mask: Uint8Array) => {
        // How far each pixel is from the nearest pixel outside the mask, in
        // thirds of a pixel: three for a step along a row or a column and
        // four for a step across both.
        const far = new Uint16Array(width * height);
        const reach = (x: number, y: number) =>
          x < 0 || y < 0 || x >= width || y >= height ? 0 : far[y * width + x];
        for (let y = 0; y < height; y += 1)
          for (let x = 0; x < width; x += 1)
            if (mask[y * width + x])
              far[y * width + x] = Math.min(
                (reach(x - 1, y) ?? 0) + 3,
                (reach(x, y - 1) ?? 0) + 3,
                (reach(x - 1, y - 1) ?? 0) + 4,
                (reach(x + 1, y - 1) ?? 0) + 4,
              );
        for (let y = height - 1; y >= 0; y -= 1)
          for (let x = width - 1; x >= 0; x -= 1)
            if (mask[y * width + x])
              far[y * width + x] = Math.min(
                far[y * width + x] ?? 0,
                (reach(x + 1, y) ?? 0) + 3,
                (reach(x, y + 1) ?? 0) + 3,
                (reach(x + 1, y + 1) ?? 0) + 4,
                (reach(x - 1, y + 1) ?? 0) + 4,
              );
        const leastFar = Math.max(
          3,
          Math.round(3 * ((least * scale) / 2 - 0.6)),
        );
        const peaks: number[] = [];
        for (let y = 0; y < height; y += 1)
          for (let x = 0; x < width; x += 1) {
            const here = far[y * width + x] ?? 0;
            if (here < leastFar) continue;
            let peak = true;
            for (let dy = -1; dy <= 1 && peak; dy += 1)
              for (let dx = -1; dx <= 1; dx += 1)
                if ((reach(x + dx, y + dy) ?? 0) > here) peak = false;
            if (peak) peaks.push(y * width + x);
          }
        peaks.sort((a, b) => (far[b] ?? 0) - (far[a] ?? 0) || a - b);
        // The widest first: a place inside one already taken is that place.
        const taken = new Uint8Array(width * height);
        const centers: { x: number; y: number }[] = [];
        for (const at of peaks) {
          if (taken[at]) continue;
          const x = at % width;
          const y = Math.floor(at / width);
          const radius = (far[at] ?? 0) / 3 + 0.5;
          let count = 0;
          let sumX = 0;
          let sumY = 0;
          for (let dy = -Math.ceil(radius); dy <= Math.ceil(radius); dy += 1)
            for (
              let dx = -Math.ceil(radius);
              dx <= Math.ceil(radius);
              dx += 1
            ) {
              const nx = x + dx;
              const ny = y + dy;
              if (nx < 0 || ny < 0 || nx >= width || ny >= height) continue;
              if (dx * dx + dy * dy > radius * radius) continue;
              taken[ny * width + nx] = 1;
              if (!mask[ny * width + nx]) continue;
              count += 1;
              sumX += nx + 0.5;
              sumY += ny + 0.5;
            }
          centers.push({ x: sumX / count, y: sumY / count });
        }
        return centers;
      };
      const found: {
        x: number;
        y: number;
        paint: Paint;
        diameter: number;
        ring: { gap: number; width: number } | null;
        label: "right" | "left" | null;
      }[] = [];
      for (const paint of paints) {
        const to = vertexStep[paint];
        const mask = new Uint8Array(width * height);
        for (let at = 0; at < width * height; at += 1)
          if (whole(at, to)) mask[at] = 1;
        for (const start of widest(mask)) {
          if (
            about !== null &&
            Math.hypot(start.x / scale - about.x, start.y / scale - about.y) >
              about.reach
          )
            continue;
          const disc = discAbout(start, paint);
          const diameter = (2 * disc.radius) / scale;
          if (!disc.round || diameter < least) continue;
          found.push({
            x: disc.center.x / scale,
            y: disc.center.y / scale,
            paint,
            diameter,
            ring:
              paint === "raised"
                ? ringAbout(disc.center, disc.reaches, disc.edge)
                : null,
            label: textBeside(disc.center, diameter / 2, 1)
              ? "right"
              : textBeside(disc.center, diameter / 2, -1)
                ? "left"
                : null,
          });
        }
      }
      // A shape found from two places is one shape: its center is one.
      // Two shapes that touch or overlap are two, as vertices drawn close
      // together are.
      const vertices: typeof found = [];
      for (const shape of found.sort((a, b) => b.diameter - a.diameter))
        if (
          !vertices.some(
            (seen) => Math.hypot(seen.x - shape.x, seen.y - shape.y) < 1,
          )
        )
          vertices.push(shape);
      vertices.sort((a, b) => a.x - b.x || a.y - b.y);

      const lines = segments.map(({ from, to }) => {
        const length = Math.hypot(to.x - from.x, to.y - from.y) * scale;
        const along = {
          x: ((to.x - from.x) * scale) / length,
          y: ((to.y - from.y) * scale) / length,
        };
        const reach = 20 * scale;
        /**
         * The paint laid across the line at one place along it, read
         * between pixels, and the share of its best-covered pixel there.
         */
        const across = (run: number, step: readonly number[]) => {
          let sum = 0;
          let best = 0;
          for (let off = -reach; off <= reach; off += pace) {
            const x = from.x * scale + along.x * run - along.y * off;
            const y = from.y * scale + along.y * run + along.x * off;
            sum += shareBetween(x, y, step) * pace;
            best = Math.max(best, share(x, y, step));
          }
          return { sum: sum / scale, best };
        };
        // The middle third of the segment is clear of both vertices and of
        // an arrowhead. A label may lie over a part of it.
        const places: number[] = [];
        for (let run = length / 3; run < (2 * length) / 3; run += 1)
          places.push(run);
        // The line's paint is the one whose line its best-covered pixels
        // lie nearest: a faint line's pixels lie on its own color's line,
        // not far along it.
        const votes: Record<Paint, number> = {
          resting: 0,
          muted: 0,
          raised: 0,
        };
        let shown = 0;
        for (const run of places) {
          let best = { far: 0, x: 0, y: 0 };
          for (let off = -reach; off <= reach; off += 1) {
            const x = from.x * scale + along.x * run - along.y * off;
            const y = from.y * scale + along.y * run + along.x * off;
            const { far } = against(x, y, steps.line);
            if (far > best.far) best = { far, x, y };
          }
          if (best.far < 12) continue;
          shown += 1;
          const [nearest] = paints
            .map((paint) => ({
              paint,
              off: against(best.x, best.y, lineStep[paint]).off,
            }))
            .sort((a, b) => a.off - b.off);
          if (nearest) votes[nearest.paint] += best.far;
        }
        const [paint] = [...paints].sort((a, b) => votes[b] - votes[a]);
        if (!paint || shown < 8)
          return { paint: null, painted: 0, strength: 0, head: null };
        const sections = places
          .map((run) => across(run, lineStep[paint]))
          .filter((section) => section.best >= 0.1);
        const most = {
          paint,
          painted: middle(sections.map((section) => section.sum)),
          strength: middle(
            sections.map((section) => section.best),
            0.9,
          ),
        };
        // An arrowhead is five times as long as its line is wide and four
        // times as wide, and ends at the second vertex's edge.
        const wide = most.painted / Math.max(most.strength, 0.2);
        const tip = length - (to.diameter / 2) * scale;
        const heads: number[] = [];
        // A ring's gap hides the end of a line that runs into its vertex.
        let covered = to.ring !== null;
        for (
          let back = 2.5 * wide * scale;
          back <= 4 * wide * scale;
          back += 0.5
        ) {
          heads.push(across(tip - back, lineStep[most.paint]).sum);
          // A label lies beside its vertex, a text's height tall.
          for (const side of [-2 * wide * scale, 0, 2 * wide * scale]) {
            const x =
              (from.x * scale + along.x * (tip - back) - along.y * side) /
              scale;
            const y =
              (from.y * scale + along.y * (tip - back) + along.x * side) /
              scale;
            covered ||= vertices.some((vertex) => {
              if (vertex.label === null) return false;
              const away = vertex.label === "right" ? 1 : -1;
              const beyond = away * (x - vertex.x) - vertex.diameter / 2;
              return beyond > 0 && beyond < 100 && Math.abs(y - vertex.y) < 10;
            });
          }
        }
        return {
          paint: most.paint,
          painted: most.painted,
          strength: most.strength,
          head: covered ? null : middle(heads) / most.painted,
        };
      });
      return {
        vertices,
        linePixels,
        lines,
        width: width / scale,
        height: height / scale,
      };
    },
    {
      encoded: image.toString("base64"),
      segments: [...segments],
      least,
      about,
      colors: {
        vertex: cartularyDesignTokenVars["--ct-colors-ink-muted"],
        line: cartularyDesignTokenVars["--ct-colors-ink-subtle"],
        muted: cartularyDesignTokenVars["--ct-colors-ink-tertiary"],
        raised: cartularyDesignTokenVars["--ct-colors-ink"],
        surface: cartularyDesignTokenVars["--ct-colors-surface-1"],
      },
      cssWidth: frame.width,
    },
  );
}

/**
 * Whether the drawing is painted in the color of a raised mark at each point
 * read in a capture. A raised vertex lies over every label and every mark at
 * rest, so its center is one such point however crowded the drawing is. The
 * contributor drawer casts a shadow on the drawing beside it, so ask no point
 * within 60 CSS px of an open drawer.
 */
export async function drawnRaisedAt(
  page: Page,
  points: readonly DrawnPoint[],
): Promise<readonly boolean[]> {
  const image = await captureDrawing(page);
  const frame = await captureFrame(page);
  return await page.evaluate(
    async ({ encoded, raised, cssWidth, points }) => {
      const picture = new Image();
      picture.src = `data:image/png;base64,${encoded}`;
      await picture.decode();
      const canvas = document.createElement("canvas");
      canvas.width = picture.naturalWidth;
      canvas.height = picture.naturalHeight;
      const context = canvas.getContext("2d");
      if (!context) throw new Error("No 2D context to read the capture");
      context.drawImage(picture, 0, 0);
      const scale = picture.naturalWidth / cssWidth;
      const color = [1, 3, 5].map((at) =>
        Number.parseInt(raised.slice(at, at + 2), 16),
      );
      return points.map(({ x, y }) => {
        const { data } = context.getImageData(
          Math.floor(x * scale),
          Math.floor(y * scale),
          1,
          1,
        );
        return color.every(
          (channel, index) => Math.abs((data[index] ?? 0) - channel) <= 4,
        );
      });
    },
    {
      encoded: image.toString("base64"),
      raised: cartularyDesignTokenVars["--ct-colors-ink"],
      cssWidth: frame.width,
      points: [...points],
    },
  );
}

/** A picture of the drawing, to be read or compared with a later one. */
export async function drawnPicture(page: Page): Promise<string> {
  return (await captureDrawing(page)).toString("base64");
}

/** Some whole CSS px of a capture, each named by its upper left corner. */
export type DrawnPixels = {
  readonly width: number;
  readonly height: number;
  readonly pixels: readonly DrawnPoint[];
};

/**
 * What two pictures of one drawing differ in: the pixels whose color changed
 * by at least half of the greatest change. Where a mark at rest came to be
 * drawn raised and nothing else changed, those are the pixels the mark
 * covers by half or more, whatever its shape and wherever other marks lie
 * under it. A label over the mark is left out.
 */
export async function drawnChange(
  page: Page,
  before: string,
  after: string,
): Promise<DrawnPixels> {
  return await readPixels(page, [before, after], null);
}

/**
 * The part of each pixel that a mark covers, from 0 to 1, by the same two
 * pictures as `drawnChange`. A pixel on the mark's edge changes its color by
 * as much as the mark covers of it, so the parts place the edge to a fraction
 * of a pixel. That holds for a mark that covers some pixel whole, and where
 * no other mark lies under it.
 */
export async function drawnCover(
  page: Page,
  before: string,
  after: string,
): Promise<readonly (DrawnPoint & { readonly part: number })[]> {
  return (await readPixels(page, [before, after], null, 0.02)).pixels;
}

/**
 * The pixels of a picture that lines cover whole: lines at rest, or the ones
 * drawn raised because they are selected or pointed at.
 */
export async function drawnLinePixels(
  page: Page,
  picture: string,
  state: "resting" | "raised",
): Promise<DrawnPixels> {
  return await readPixels(
    page,
    [picture],
    state === "raised"
      ? cartularyDesignTokenVars["--ct-colors-ink"]
      : cartularyDesignTokenVars["--ct-colors-ink-subtle"],
  );
}

async function readPixels(
  page: Page,
  pictures: readonly string[],
  color: string | null,
  least = 0.5,
) {
  const frame = await captureFrame(page);
  return await page.evaluate(
    async ({ pictures, color, least, width, height }) => {
      const read = await Promise.all(
        pictures.map(async (encoded) => {
          const picture = new Image();
          picture.src = `data:image/png;base64,${encoded}`;
          await picture.decode();
          const canvas = document.createElement("canvas");
          canvas.width = width;
          canvas.height = height;
          const context = canvas.getContext("2d");
          if (!context) throw new Error("No 2D context to read the capture");
          context.imageSmoothingEnabled = false;
          context.drawImage(picture, 0, 0, width, height);
          return context.getImageData(0, 0, width, height).data;
        }),
      );
      const [first, second] = read;
      if (!first) throw new Error("No picture to read");
      const asked = color
        ? [1, 3, 5].map((at) => Number.parseInt(color.slice(at, at + 2), 16))
        : null;
      const far = new Float32Array(width * height);
      let greatest = 0;
      for (let at = 0; at < far.length; at += 1) {
        const channel = (index: number) =>
          Math.abs(
            (first[4 * at + index] ?? 0) -
              (asked?.[index] ?? second?.[4 * at + index] ?? 0),
          );
        far[at] = Math.max(channel(0), channel(1), channel(2));
        greatest = Math.max(greatest, far[at] ?? 0);
      }
      const pixels: { x: number; y: number; part: number }[] = [];
      for (let at = 0; at < far.length; at += 1) {
        const by = far[at] ?? 0;
        // Two captures of one picture are equal to the last bit.
        const part = asked ? Number(by <= 4) : greatest > 8 ? by / greatest : 0;
        if (part >= least)
          pixels.push({ x: at % width, y: Math.floor(at / width), part });
      }
      return { width, height, pixels };
    },
    {
      pictures: [...pictures],
      color,
      least,
      width: frame.width,
      height: frame.height,
    },
  );
}

/**
 * The point of a capture that zooming with the keys keeps in place: the
 * middle of the region.
 */
export async function drawingMiddle(page: Page): Promise<DrawnPoint> {
  const box = await graphDrawingRegion(page).boundingBox();
  if (!box) throw new Error("The drawing's region has no box");
  const frame = await captureFrame(page);
  return {
    x: box.x + box.width / 2 - frame.x,
    y: box.y + box.height / 2 - frame.y,
  };
}

/**
 * Where a capture of the region lies on the page, in CSS px. A capture of
 * an element holds the whole pixels its box touches, and the region's box
 * begins at a fraction of a pixel, so a capture begins at the whole pixel at
 * or before the box's corner. A point read in a capture lies on the page at
 * this frame's corner plus the point, not at the box's corner plus it.
 */
async function captureFrame(page: Page) {
  const box = await graphDrawingRegion(page).boundingBox();
  if (!box) throw new Error("The drawing's region has no box");
  // Playwright takes a corner within a thousandth of a whole pixel as on it.
  const x = Math.floor(box.x + 1e-3);
  const y = Math.floor(box.y + 1e-3);
  return {
    x,
    y,
    width: Math.ceil(box.x + box.width - 1e-3) - x,
    height: Math.ceil(box.y + box.height - 1e-3) - y,
  };
}

/**
 * Where the pointer is put for a point read in a capture, as a point of a
 * capture. The browser gives a pointer event a whole pixel, so the pointer
 * is put on the whole pixel nearest the point and is known to be there.
 */
export function pointerSpot(at: DrawnPoint): DrawnPoint {
  return { x: Math.round(at.x), y: Math.round(at.y) };
}

async function pagePoint(page: Page, at: DrawnPoint): Promise<DrawnPoint> {
  const frame = await captureFrame(page);
  const spot = pointerSpot(at);
  return { x: frame.x + spot.x, y: frame.y + spot.y };
}

/** Moves the pointer to a point read in a capture: to its `pointerSpot`. */
export async function pointAtDrawing(page: Page, at: DrawnPoint) {
  const to = await pagePoint(page, at);
  await page.mouse.move(to.x, to.y);
}

/** Rests the pointer in the region's corner, where a fitted drawing has no mark. */
export async function restPointer(page: Page) {
  await pointAtDrawing(page, { x: 2, y: 2 });
}

/** Presses the drawing at a point read in a capture and leaves the pointer there. */
export async function pressDrawingAt(page: Page, at: DrawnPoint) {
  const to = await pagePoint(page, at);
  await page.mouse.click(to.x, to.y);
}

/**
 * Presses the drawing at a point, then rests the pointer. A press that
 * opens the drawer moves the drawing under the pointer, and the mark that
 * came to lie there would be drawn raised.
 */
export async function pressDrawing(page: Page, at: DrawnPoint) {
  await pressDrawingAt(page, at);
  await restPointer(page);
}
