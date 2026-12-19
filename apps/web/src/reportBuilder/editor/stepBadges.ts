// Where the canvas puts its step numbers (Design §13.2): one beside each
// block, and each flowchart box and arrow, that has a step, at the top left
// of a block, the top right of a box and above the middle of an arrow. They
// are builder controls over the slide, never drawn into it, so thumbnails,
// presenting and exports never show them.

import type { Block, FlowchartPlaces } from "@cartulary/slide-kit";
import {
  reportBuilderBlockTestId,
  reportBuilderDrawingPartTestId,
  type StableTestId,
} from "@cartulary/ui-contracts";

import type { Point, Rect } from "./canvasGeometry";
import {
  drawingFit,
  drawnPointOnSlide,
  drawnRectOnSlide,
} from "./drawingGeometry";
import { revealSteps } from "./drawingSelection";

export interface StepBadge {
  readonly key: string;
  readonly testId: StableTestId;
  readonly step: number;
  /** The number's centre, in slide units. */
  readonly at: Point;
}

/**
 * The step numbers for the blocks on the canvas. `inset` is how far, in
 * slide units, a number sits inside a block's corner or off a part's.
 */
export function stepBadges(
  blocks: readonly { readonly block: Block; readonly rect: Rect }[],
  places: (blockId: string) => FlowchartPlaces | null,
  inset: number,
): StepBadge[] {
  const badges: StepBadge[] = [];
  for (const { block, rect } of blocks) {
    const id = block.block_id;
    if (block.step > 0)
      badges.push({
        key: `block:${id}`,
        testId: reportBuilderBlockTestId(id, "step"),
        step: block.step,
        at: { x: rect.x + inset, y: rect.y + inset },
      });
    if (block.kind !== "diagram" || block.diagram.reveals.length === 0)
      continue;
    const drawn = places(id);
    const fit = drawn === null ? null : drawingFit(rect, drawn.view);
    if (drawn === null || fit === null) continue;
    const steps = revealSteps(block.diagram);
    for (const box of drawn.boxes) {
      const step = steps.get(box.id);
      if (step === undefined) continue;
      const shown = drawnRectOnSlide(fit, box.rect);
      badges.push({
        key: `box:${id}:${box.id}`,
        testId: reportBuilderDrawingPartTestId(id, "box", box.id, "step"),
        step,
        at: { x: shown.x + shown.width, y: shown.y },
      });
    }
    for (const arrow of drawn.arrows) {
      const step = arrow.id === null ? undefined : steps.get(arrow.id);
      if (step === undefined) continue;
      const middle = drawnPointOnSlide(fit, arrow.middle);
      badges.push({
        key: `arrow:${id}:${arrow.index}`,
        testId: reportBuilderDrawingPartTestId(
          id,
          "arrow",
          String(arrow.index),
          "step",
        ),
        step,
        at: { x: middle.x + inset, y: middle.y - inset },
      });
    }
  }
  return badges;
}
