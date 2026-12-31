import type { EdgeExtremity, EdgePath } from "sigma/rendering";

/**
 * The two shapes of a line that the drawing library does not draw as Design
 * §13.1 has them: a loop, and an arrowhead's hit area. Both are values the
 * library takes beside its own. They read names of its shaders, so a release
 * that renames one fails to compile them, and the drawing's browser rows with
 * them.
 */

/** An arrowhead's length and its width, in widths of its line. */
const arrowheadLength = 5;
const arrowheadWidth = 4;

/**
 * An arrowhead as the library paints it, with a hit area of its own. The
 * library paints a head on a strip and measures across it by the strip's
 * share. For the hit area it widens the strip and not the measure, which
 * makes the head wider the thicker its line is. Here the hit area takes the
 * pointer's distance to the line's axis instead, and its distance to the
 * head's side at a right angle to that side.
 *
 * To be removed for the library's own once a release measures it so.
 */
export function graphDrawingArrowhead(): EdgeExtremity {
  return {
    name: "arrow",
    length: arrowheadLength,
    widthFactor: arrowheadWidth,
    margin: 0,
    uniforms: [],
    attributes: [],
    // `uv` runs along the head from its base, and across it from the axis, in
    // widths of the line. `context.sdf` is the distance to the edge of the
    // line's body, half a width from the axis.
    glsl: /* glsl */ `
float extremity_arrow(vec2 uv, float lengthRatio, float widthRatio) {
  float halfWidth = widthRatio * 0.5;
  #ifdef PICKING_MODE
    float across = context.sdf / v_thickness + 0.5;
    float slope = lengthRatio / length(vec2(lengthRatio, halfWidth));
  #else
    float across = abs(uv.y);
    float slope = 1.0;
  #endif
  if (uv.x > lengthRatio) return length(vec2(uv.x - lengthRatio, across));
  float side = halfWidth * (1.0 - max(0.0, uv.x) / lengthRatio);
  return max(-uv.x, (across - side) * slope);
}
`,
  };
}

/** Where a loop lies at its vertex. Angles are in radians, `y` upwards. */
export type GraphDrawingLoop = {
  /** From the vertex's center to the loop's far point, in CSS px. */
  readonly reach: number;
  /** The direction of the far point. */
  readonly angle: number;
  /** The angle between the loop's two ends at the vertex. */
  readonly opening: number;
};

const degree = Math.PI / 180;
/**
 * How far a loop reaches beyond its vertex's edge, in widths of its line. The
 * library bends a line straight where its arrowhead takes too much of it, and
 * a straight loop is a point. Eleven widths leave a loop its shape at every
 * opening used here.
 */
const loopReachWidths = 11;
const loneLoopOpening = 50 * degree;
/** Loops that share a vertex are narrower, and lie side by side. */
const sharedLoopOpening = 30 * degree;
const sharedLoopStep = 50 * degree;
/** How far from upright a loop may lie and still pass clear of a label. */
const loopLean = 75 * degree;
const loopTurns = 5;

/**
 * Where the loops of one vertex lie, in the order of `widths`: the greatest
 * width each of them is drawn at. They lie side by side, from upright towards
 * the middle of the drawing, so that a loop at the drawing's edge lies inside
 * the fitted view. Short of the vertex's label they turn to where they lie
 * farthest from its other lines, which run in the directions `others`.
 */
export function graphDrawingLoops(
  vertex: { readonly x: number; readonly y: number; readonly diameter: number },
  middle: { readonly x: number; readonly y: number },
  widths: readonly number[],
  others: readonly number[],
): GraphDrawingLoop[] {
  const upright = (vertex.y > middle.y ? -90 : 90) * degree;
  // Turning from above to the right runs clockwise, and so does turning from
  // below to the left.
  const turn = vertex.y > middle.y === vertex.x > middle.x ? -1 : 1;
  const opening = widths.length > 1 ? sharedLoopOpening : loneLoopOpening;
  const angles = (turned: number) =>
    widths.map(
      (_, index) => upright + turn * (turned + index * sharedLoopStep),
    );
  const spare = loopLean - opening / 2 - (widths.length - 1) * sharedLoopStep;
  let best = angles(0);
  let clearest = leastAngleBetween(best, others);
  for (let step = 1; step <= loopTurns && spare > 0; step += 1) {
    const turned = angles((step * spare) / loopTurns);
    const clear = leastAngleBetween(turned, others);
    // Two turns as clear as each other can differ in the last digit.
    if (clear > clearest + 1e-9) [best, clearest] = [turned, clear];
  }
  return widths.map((width, index) => ({
    reach: vertex.diameter / 2 + loopReachWidths * width,
    angle: best[index] ?? upright,
    opening,
  }));
}

function leastAngleBetween(some: readonly number[], others: readonly number[]) {
  let least = Math.PI;
  for (const a of some)
    for (const b of others) least = Math.min(least, Math.acos(Math.cos(a - b)));
  return least;
}

/**
 * A loop: a cubic curve that leaves its vertex's center and comes back to it.
 * The library's own loop reaches a multiple of its vertex's drawn size, which
 * leaves no room for an arrowhead and changes when a selection mutes the
 * vertex. This one reaches as far as it is told, in the library's line sizes.
 */
export function graphDrawingLoopPath(): EdgePath {
  const value = (name: string) => ({
    name,
    size: 1 as const,
    type: WebGL2RenderingContext.FLOAT,
  });
  return {
    name: "loop",
    segments: 32,
    uniforms: [],
    attributes: [value("loopReach"), value("loopAngle"), value("loopOpening")],
    variables: {
      loopReach: { type: "number", default: 1 },
      loopAngle: { type: "number", default: 0 },
      loopOpening: { type: "number", default: 1 },
    },
    // Half way along, the curve is at 3/4 of its handles' length times the
    // cosine of half the opening: its far point.
    glsl: /* glsl */ `
vec2 path_loop_position(float t, vec2 source, vec2 target) {
  float halfOpening = v_loopOpening * 0.5;
  float handle = v_loopReach * u_correctionRatio / u_sizeRatio
    / (0.75 * cos(halfOpening));
  vec2 leaving = vec2(cos(v_loopAngle - halfOpening), sin(v_loopAngle - halfOpening));
  vec2 returning = vec2(cos(v_loopAngle + halfOpening), sin(v_loopAngle + halfOpening));
  return source
    + 3.0 * t * (1.0 - t) * handle * ((1.0 - t) * leaving + t * returning);
}
`,
  };
}
