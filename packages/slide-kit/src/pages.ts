// Reveal steps (REQ-RC-104) and export pages (Table 11-A). A block, a mark or
// a diagram reveal with step n is hidden before step n; a slide's step count
// is its highest step plus one.

import { type DeckDocument, deckBlocks, type Slide } from "./document.ts";

export type PageMode = "slides" | "steps";

export interface DeckPage {
  readonly slideIndex: number;
  // The step drawn; in slides mode the slide's last step, so every step shows.
  readonly step: number;
}

export function slideStepCount(slide: Slide): number {
  let highest = 0;
  for (const block of deckBlocks(slide)) {
    highest = Math.max(highest, block.step);
    if (block.kind === "diagram") {
      for (const reveal of block.diagram.reveals)
        highest = Math.max(highest, reveal.step);
      for (const mark of block.diagram.marks)
        highest = Math.max(highest, mark.step);
    } else if (block.kind === "image") {
      for (const mark of block.image.marks)
        highest = Math.max(highest, mark.step);
    }
  }
  return highest + 1;
}

export function deckPages(deck: DeckDocument, mode: PageMode): DeckPage[] {
  return deck.slides.flatMap((slide, slideIndex) => {
    const steps = slideStepCount(slide);
    return mode === "slides"
      ? [{ slideIndex, step: steps - 1 }]
      : Array.from({ length: steps }, (_, step) => ({ slideIndex, step }));
  });
}
