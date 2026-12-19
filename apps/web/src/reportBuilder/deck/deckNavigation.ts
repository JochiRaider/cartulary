// The open deck's slide list and presenting order, without React (Design
// §13.2). The list shows the deck's slides in presentation order, plus each
// slide this browser changed that the saved deck deleted: such a slide waits
// for the analyst's pick at the place it would go back to.

import {
  type DeckDocument,
  type Slide,
  slideStepCount,
} from "@cartulary/slide-kit";

import type { SlideConflict } from "../model/deckMerge";

export type SlideEntry =
  | {
      readonly kind: "slide";
      readonly slideId: string;
      readonly slide: Slide;
      /** Index in the deck's slides. */
      readonly index: number;
      readonly conflict: SlideConflict | null;
    }
  | {
      /** The saved deck deleted this slide; this browser's side waits. */
      readonly kind: "deleted";
      readonly slideId: string;
      readonly mine: Slide;
      readonly conflict: SlideConflict;
    };

export function slideEntries(
  document: DeckDocument,
  conflicts: readonly SlideConflict[],
): SlideEntry[] {
  const byId = new Map(conflicts.map((each) => [each.slideId, each]));
  const present = new Set(document.slides.map((slide) => slide.slide_id));
  const deleted = conflicts
    .filter((each) => !present.has(each.slideId) && each.mine !== null)
    .map((each) => ({
      at: Math.max(0, Math.min(each.position, document.slides.length)),
      entry: {
        kind: "deleted",
        slideId: each.slideId,
        mine: each.mine as Slide,
        conflict: each,
      } as const,
    }))
    .sort((left, right) => left.at - right.at);
  const entries: SlideEntry[] = [];
  let next = 0;
  const emitDeleted = (upTo: number) => {
    while (next < deleted.length && (deleted[next]?.at ?? 0) <= upTo) {
      entries.push((deleted[next] as (typeof deleted)[number]).entry);
      next += 1;
    }
  };
  document.slides.forEach((slide, index) => {
    emitDeleted(index);
    entries.push({
      kind: "slide",
      slideId: slide.slide_id,
      slide,
      index,
      conflict: byId.get(slide.slide_id) ?? null,
    });
  });
  emitDeleted(Number.POSITIVE_INFINITY);
  return entries;
}

/** Where presenting is: a slide of the deck and its step, counted from 1. */
export type PresentPlace = { readonly slide: number; readonly step: number };

/** One step on, then the next slide's first step; the last step stays. */
export function nextPlace(
  slides: readonly Slide[],
  place: PresentPlace,
): PresentPlace {
  const current = slides[place.slide];
  if (current === undefined) return place;
  if (place.step < slideStepCount(current))
    return { slide: place.slide, step: place.step + 1 };
  if (place.slide + 1 < slides.length)
    return { slide: place.slide + 1, step: 1 };
  return place;
}

/** One step back, then the previous slide's last step; the first stays. */
export function previousPlace(
  slides: readonly Slide[],
  place: PresentPlace,
): PresentPlace {
  if (place.step > 1) return { slide: place.slide, step: place.step - 1 };
  const previous = slides[place.slide - 1];
  if (previous === undefined) return place;
  return { slide: place.slide - 1, step: slideStepCount(previous) };
}

/** The announced place of a slide after a move or while presenting (§14.2). */
export const slidePosition = (index: number, total: number) =>
  `Slide ${index + 1} of ${total}`;
