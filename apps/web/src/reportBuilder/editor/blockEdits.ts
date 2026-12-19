// Deck edits the block drawer makes, composed from the model's edits so each
// is one change and one undo step, and the slide the drawer draws one block
// on (design §13.2).

import {
  type Area,
  type Block,
  type DeckDocument,
  deckSchemaID,
  type ImageBody,
  type Slide,
} from "@cartulary/slide-kit";

import type { DeckEdit } from "../model/DeckController";
import {
  addSlide,
  deleteBlock,
  type EditResult,
  findBlock,
  type IdSource,
  setImageCovers,
} from "../model/deckEdits";

const missingBlock: EditResult = {
  ok: false,
  refusal: { kind: "missing", message: "This block is no longer in the deck." },
};

function blockAt(document: DeckDocument, blockId: string) {
  const location = findBlock(document, blockId);
  if (location === null) return null;
  const slide = document.slides[location.slide] as Slide;
  const block = slide.rows[location.row]?.columns[location.column]?.blocks[
    location.index
  ] as Block;
  return { slideIndex: location.slide, slide, block };
}

/** The block of `slide` with this ID, or null when the slide no longer holds it. */
export function blockOnSlide(slide: Slide, blockId: string): Block | null {
  return (
    blockAt({ schema_id: deckSchemaID, slides: [slide] }, blockId)?.block ??
    null
  );
}

/** The slide the drawer draws: a copy of the block alone, at full width. */
export function oneBlockSlide(slideId: string, block: Block): Slide {
  return {
    slide_id: slideId,
    title: "",
    notes: "",
    rows: [
      {
        // The row and its block each take a share of the free height, so
        // the visual fills the slide. An automatic row is only as high as its
        // content, and a share block has none of its own: the row would be
        // 0 px high and the visual drawn into nothing.
        height: 1,
        columns: [{ width: 12, blocks: [{ ...block, height: 1 }] }],
      },
    ],
  };
}

/**
 * Whether moving the block to a slide of its own gives it more room: not
 * when it is already the only block, in the only full-width column of the
 * only row.
 */
export function movingGivesRoom(slide: Slide, blockId: string): boolean {
  const [row, ...otherRows] = slide.rows;
  const [column, ...otherColumns] = row?.columns ?? [];
  return !(
    otherRows.length === 0 &&
    otherColumns.length === 0 &&
    column?.blocks.length === 1 &&
    column.blocks[0]?.block_id === blockId
  );
}

/** Where a moved block landed, counted from 1. */
export type SlidePosition = { readonly slide: number; readonly slides: number };

/**
 * Moves a block onto a new slide of its own, right after its slide, at full
 * width (REQ-RC-114's split). The new slide keeps the old slide's title; the
 * block keeps its block_id, height, step and content (Table 7-E), so this is
 * a move, not a copy. `placed` hears where the block went.
 */
export function moveBlockToNewSlide(
  blockId: string,
  placed?: (position: SlidePosition) => void,
): DeckEdit {
  return (document, ids) => {
    const found = blockAt(document, blockId);
    if (found === null) return missingBlock;
    const remaining = deleteBlock(document, blockId);
    if (!remaining.ok) return remaining;
    // addSlide takes every ID of the slide it inserts from the ID source;
    // the block's own ID is free once the block has left its old slide.
    const keepBlockId: IdSource = (prefix) =>
      prefix === "b" ? blockId : ids(prefix);
    const result = addSlide(
      remaining.document,
      found.slideIndex + 1,
      keepBlockId,
      {
        slide_id: "s",
        title: found.slide.title,
        notes: "",
        rows: [
          { height: null, columns: [{ width: 12, blocks: [found.block] }] },
        ],
      },
    );
    if (result.ok)
      placed?.({
        slide: found.slideIndex + 2,
        slides: result.document.slides.length,
      });
    return result;
  };
}

function imageCovers(
  document: DeckDocument,
  blockId: string,
): readonly Area[] | null {
  const block = blockAt(document, blockId)?.block;
  return block?.kind === "image" ? block.image.covers : null;
}

/** Changes the image's covers as they are in the deck when the edit applies. */
function withCovers(
  blockId: string,
  change: (covers: readonly Area[]) => readonly Area[],
): DeckEdit {
  return (document) => {
    const covers = imageCovers(document, blockId);
    // setImageCovers names a missing block or another kind itself.
    return setImageCovers(document, blockId, change(covers ?? []));
  };
}

/**
 * A new cover: 100 pixels square at the top left of the kept area. The
 * analyst then moves and sizes it.
 */
export function newCover(crop: ImageBody["crop"]): Area {
  return { x: crop?.x ?? 0, y: crop?.y ?? 0, w: 100, h: 100 };
}

export const addCover = (blockId: string, cover: Area): DeckEdit =>
  withCovers(blockId, (covers) => [...covers, cover]);

export const setCover = (blockId: string, index: number, cover: Area) =>
  withCovers(blockId, (covers) =>
    covers.map((current, at) => (at === index ? cover : current)),
  );

export const removeCover = (blockId: string, index: number) =>
  withCovers(blockId, (covers) => covers.filter((_, at) => at !== index));
