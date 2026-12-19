// What the deck stage serves its print page, and what the page reports back
// (deck-page.ts). The page draws; the stage decides.

import type { Slide } from "../../slide-kit/src/document.ts";
import type { DeckPage } from "../../slide-kit/src/pages.ts";

// The slides without speaker notes, the pages to draw, and the image blocks
// whose bytes the stage serves by index.
export interface DeckPageData {
  readonly slides: readonly Slide[];
  readonly pages: readonly DeckPage[];
  readonly images: readonly string[];
}

export const deckDataPath = "/__cartulary/deck/data.json";
export const deckImagePath = (index: number) =>
  `/__cartulary/deck/image/${index}.png`;
export const deckStateAttribute = "data-cartulary-deck";

export interface DeckPageRefusal {
  readonly reason_code: string;
  readonly slide_id: string;
  readonly block_id: string;
  readonly construct: string | null;
}

export interface DeckPageState {
  refusal: DeckPageRefusal | null;
  failure: string | null;
  drawn: number;
}
