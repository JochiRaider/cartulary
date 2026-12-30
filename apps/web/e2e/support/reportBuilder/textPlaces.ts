import { reportBuilderTestId } from "@cartulary/ui-contracts";
import type { Page } from "@playwright/test";

/** A drawn character and where it stands, in the window's pixels. */
export interface CharacterPlace {
  readonly character: string;
  readonly x: number;
  readonly y: number;
}

/**
 * The characters of every text block the slide on the canvas shows, block by
 * block, or those of the editor that is open on one. A block that the editor
 * covers is not shown.
 */
export const characterPlaces = (
  page: Page,
  from: "canvas-slide" | "canvas-text-editor",
): Promise<CharacterPlace[][]> =>
  page.getByTestId(reportBuilderTestId(from)).evaluate((host) => {
    const places: CharacterPlace[][] = [];
    const blocks = host.shadowRoot?.querySelectorAll(".block") ?? [];
    for (const block of blocks) {
      if (getComputedStyle(block).visibility === "hidden") continue;
      const found: CharacterPlace[] = [];
      const texts = document.createTreeWalker(block, NodeFilter.SHOW_TEXT);
      const range = document.createRange();
      for (let node = texts.nextNode(); node; node = texts.nextNode()) {
        let at = 0;
        for (const character of node.textContent ?? "") {
          range.setStart(node, at);
          at += character.length;
          range.setEnd(node, at);
          const box = range.getBoundingClientRect();
          if (character !== "\n" && box.width + box.height > 0)
            found.push({ character, x: box.left, y: box.top });
        }
      }
      places.push(found);
    }
    return places;
  });

/** How far the farthest character moved. The characters must be the same. */
export function farthestMove(
  before: readonly CharacterPlace[],
  after: readonly CharacterPlace[],
): number {
  const words = (places: readonly CharacterPlace[]) =>
    places.map((place) => place.character).join("");
  if (words(before) !== words(after))
    throw new Error(`"${words(before)}" is drawn as "${words(after)}"`);
  return before.reduce((farthest, place, index) => {
    const now = after[index] ?? place;
    return Math.max(
      farthest,
      Math.abs(place.x - now.x),
      Math.abs(place.y - now.y),
    );
  }, 0);
}
