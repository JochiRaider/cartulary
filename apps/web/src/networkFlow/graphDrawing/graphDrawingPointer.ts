/** How far beyond its drawn edge a mark answers the pointer, in CSS px. */
export const graphDrawingHitReach = 4;

/**
 * A vertex as it is drawn: its center and its circle's radius, in CSS px of
 * one frame with the pointer, and its layer, the higher painted over the
 * lower. A selected vertex's ring is no part of its circle.
 */
export type GraphDrawingCircle = {
  readonly key: string;
  readonly x: number;
  readonly y: number;
  readonly radius: number;
  readonly layer: number;
};

/**
 * The vertex that answers the pointer (Design §13.1): the one whose circle
 * holds it, and the uppermost of them where several circles do; where none
 * does, the one whose drawn edge is nearest, within its hit area. Null where
 * no vertex answers, which leaves the point to a line.
 *
 * The circles come in the order they are painted in within a layer. They are
 * opaque and of one color there, so of two that overlap in one layer the
 * picture does not show which lies above.
 */
export function graphDrawingVertexAt(
  circles: Iterable<GraphDrawingCircle>,
  pointer: { readonly x: number; readonly y: number },
): string | null {
  let answer: GraphDrawingCircle | null = null;
  let least = graphDrawingHitReach;
  for (const circle of circles) {
    const beyond = Math.max(
      0,
      Math.hypot(circle.x - pointer.x, circle.y - pointer.y) - circle.radius,
    );
    if (beyond > least) continue;
    if (answer !== null && beyond === least && circle.layer < answer.layer)
      continue;
    answer = circle;
    least = beyond;
  }
  return answer?.key ?? null;
}

/**
 * How far from its canvas's box the library's pointer layer begins along one
 * axis, in CSS px. The library measures the pointer from that layer and then
 * looks up the pixel the point falls in, counting the rows from the bottom.
 * The browser draws the canvas on whole pixels of the screen, and the box may
 * begin between two. So the layer begins half a pixel of the screen before the
 * picture does: a pointer on a pixel is then measured at that pixel's middle,
 * which falls in the same pixel from either end.
 */
export function graphDrawingPointerLayerOffset(
  edge: number,
  pixelRatio: number,
): number {
  return (Math.round(edge * pixelRatio) - 0.5) / pixelRatio - edge;
}
