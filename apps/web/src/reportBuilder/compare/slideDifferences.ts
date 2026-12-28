// What differs between two versions of one slide (Design §13.2): its title,
// its speaker notes, and each block the versions hold differently, in slide
// order. Layout, the rows, columns and their sizes, is not listed: the two
// drawings show it.

import type { Block, Slide } from "@cartulary/slide-kit";

import type { BlockPlace } from "../model/deckEdits";
import { sameJSON } from "../model/deckMerge";
import { contentCharacters } from "../model/slideText";
import type { DifferenceUnit } from "./textDifference";

/** Two texts to show with marks, and the unit their marks cover. */
export interface ComparedTexts {
  readonly unit: DifferenceUnit;
  readonly mine: string;
  readonly theirs: string;
}

export type SlideDifference =
  | {
      readonly part: "title" | "notes";
      readonly texts: ComparedTexts;
    }
  | {
      readonly part: "block";
      readonly blockId: string;
      readonly kind: Block["kind"];
      /** Where the block is: in this browser's version when it holds it. */
      readonly place: BlockPlace;
      readonly holds: "both" | "mine" | "theirs";
      /**
       * Both texts of a text block whose text differs, or of a diagram whose
       * Mermaid text differs; null for a block that differs in another way
       * or that one version alone holds.
       */
      readonly texts: ComparedTexts | null;
    };

interface Placed {
  readonly block: Block;
  readonly place: BlockPlace;
}

function placed(slide: Slide): Placed[] {
  return slide.rows.flatMap((row, rowIndex) =>
    row.columns.flatMap((column, columnIndex) =>
      column.blocks.map((block, index) => ({
        block,
        place: { row: rowIndex, column: columnIndex, index },
      })),
    ),
  );
}

function blockTexts(mine: Block, theirs: Block): ComparedTexts | null {
  // A text block is compared by its characters as the slide shows them, so
  // a marked word is a word of the text. Two versions that differ only in
  // how the same characters are set have no words to mark.
  if (mine.kind === "text" && theirs.kind === "text") {
    const texts = {
      unit: "words" as const,
      mine: contentCharacters(mine.text.content),
      theirs: contentCharacters(theirs.text.content),
    };
    return texts.mine === texts.theirs ? null : texts;
  }
  if (
    mine.kind === "diagram" &&
    theirs.kind === "diagram" &&
    mine.diagram.mermaid !== theirs.diagram.mermaid
  )
    return {
      unit: "lines",
      mine: mine.diagram.mermaid,
      theirs: theirs.diagram.mermaid,
    };
  return null;
}

/**
 * The title, the notes, then this browser's blocks in slide order, then the
 * blocks the saved version alone holds, in its order. Empty when the two
 * versions differ in layout only.
 */
export function slideDifferences(
  mine: Slide,
  theirs: Slide,
): SlideDifference[] {
  const differences: SlideDifference[] = [];
  if (mine.title !== theirs.title)
    differences.push({
      part: "title",
      texts: { unit: "words", mine: mine.title, theirs: theirs.title },
    });
  if (mine.notes !== theirs.notes)
    differences.push({
      part: "notes",
      texts: { unit: "words", mine: mine.notes, theirs: theirs.notes },
    });
  const saved = new Map(
    placed(theirs).map((item) => [item.block.block_id, item]),
  );
  const here = new Set<string>();
  for (const { block, place } of placed(mine)) {
    here.add(block.block_id);
    const other = saved.get(block.block_id)?.block;
    if (other !== undefined && sameJSON(block, other)) continue;
    differences.push({
      part: "block",
      blockId: block.block_id,
      kind: block.kind,
      place,
      holds: other === undefined ? "mine" : "both",
      texts: other === undefined ? null : blockTexts(block, other),
    });
  }
  for (const { block, place } of saved.values())
    if (!here.has(block.block_id))
      differences.push({
        part: "block",
        blockId: block.block_id,
        kind: block.kind,
        place,
        holds: "theirs",
        texts: null,
      });
  return differences;
}
