// How the builder names a block by its kind and place: on the canvas, and in
// the list of what differs between two versions of a slide.

import type { Block } from "@cartulary/slide-kit";

import type { BlockPlace } from "./model/deckEdits";

const kindNames: Readonly<Record<Block["kind"], string>> = {
  text: "Text",
  diagram: "Diagram",
  image: "Image",
};

/** `Text block 2 in column 1 of row 3`. */
export function blockPlaceName(kind: Block["kind"], place: BlockPlace): string {
  return `${kindNames[kind]} block ${place.index + 1} in column ${place.column + 1} of row ${place.row + 1}`;
}
