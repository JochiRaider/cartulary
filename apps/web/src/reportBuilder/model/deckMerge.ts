// The by-slide merge of REQ-RC-141. A merge takes three drafts: the base this
// browser last saw from the server, "mine" (the browser's draft) and
// "theirs" (the server's current draft). It never drops a slide one side
// changed: when both sides changed a slide, or one deleted what the other
// changed, the merged document holds the server's side and a conflict keeps
// this browser's side until the analyst picks. The deck title merges the same
// way.

import type { Block, DeckDocument, Slide } from "@cartulary/slide-kit";
import {
  addSlideIDs,
  admitDocument,
  type EditRefusal,
  freshID,
  type IdSource,
} from "./deckEdits";

/** What a save writes: the resource's title and its document. */
export type Draft = {
  readonly title: string;
  readonly document: DeckDocument;
};

/**
 * A slide this browser changed that the deck now holds differently. The
 * deck holds the server's side (or no slide when the server deleted it);
 * `mine` is this browser's side (`null` when this browser deleted it).
 * `position` is where `mine` goes back when the deck has no such slide.
 */
export type SlideConflict = {
  readonly slideId: string;
  readonly mine: Slide | null;
  readonly position: number;
};

export type MergeResult = {
  readonly draft: Draft;
  readonly conflicts: readonly SlideConflict[];
  /**
   * Both sides renamed the deck differently: the merged draft holds the
   * server's title, and this browser's waits for the analyst's pick.
   */
  readonly titleClash: boolean;
};

/** Structural equality of JSON values; shared references compare at once. */
export function sameJSON(left: unknown, right: unknown): boolean {
  if (left === right) return true;
  if (
    typeof left !== "object" ||
    typeof right !== "object" ||
    left === null ||
    right === null
  )
    return false;
  if (Array.isArray(left) !== Array.isArray(right)) return false;
  if (Array.isArray(left)) {
    const other = right as unknown[];
    return (
      left.length === other.length &&
      left.every((item, index) => sameJSON(item, other[index]))
    );
  }
  const a = left as Record<string, unknown>;
  const b = right as Record<string, unknown>;
  const keys = Object.keys(a);
  return (
    keys.length === Object.keys(b).length &&
    keys.every((key) => Object.hasOwn(b, key) && sameJSON(a[key], b[key]))
  );
}

export const sameDraft = (left: Draft, right: Draft) =>
  left.title === right.title && sameJSON(left.document, right.document);

const byID = (document: DeckDocument) =>
  new Map(document.slides.map((slide) => [slide.slide_id, slide]));
const order = (document: DeckDocument) =>
  document.slides.map((slide) => slide.slide_id);

/** Whether a side moved slides that it shares with the base. */
function reordered(base: readonly string[], side: readonly string[]) {
  const shared = new Set(side);
  const kept = base.filter((id) => shared.has(id));
  const inBase = new Set(base);
  const sideKept = side.filter((id) => inBase.has(id));
  return kept.some((id, index) => sideKept[index] !== id);
}

/**
 * The merged order: the primary side's order, then each slide the primary
 * side lacks placed after its nearest predecessor on the secondary side.
 */
function mergedOrder(
  primary: readonly string[],
  secondary: readonly string[],
  include: (id: string) => boolean,
): string[] {
  const result = primary.filter(include);
  secondary.forEach((id, index) => {
    if (!include(id) || result.includes(id)) return;
    let at = 0;
    for (let before = index - 1; before >= 0; before -= 1) {
      const found = result.indexOf(secondary[before] as string);
      if (found >= 0) {
        at = found + 1;
        break;
      }
    }
    result.splice(at, 0, id);
  });
  return result;
}

/** New block IDs for blocks of `slide` that `taken` already holds. */
function distinctBlocks(slide: Slide, taken: Set<string>, ids: IdSource) {
  let changed = false;
  const renamed = (block: Block): Block => {
    if (!taken.has(block.block_id)) {
      taken.add(block.block_id);
      return block;
    }
    changed = true;
    return { ...block, block_id: freshID("b", taken, ids) };
  };
  const rows = slide.rows.map((row) => ({
    ...row,
    columns: row.columns.map((column) => ({
      ...column,
      blocks: column.blocks.map(renamed),
    })),
  }));
  return changed ? { ...slide, rows } : slide;
}

/**
 * Merges by slide. A slide changed on one side only is taken from that
 * side; added slides on either side are kept; a slide deleted on one side
 * and unchanged on the other is deleted. A slide both sides changed
 * differently, deleted against changed, or added under one ID with different
 * content keeps the server's side in the deck and this browser's side as a
 * conflict. Slide order follows the side that
 * reordered, or the server's when both did, with each slide only one side
 * has placed after its predecessor there. A block both sides hold in
 * different slides (one side moved it) keeps the server's ID; the copy from
 * this browser gets a new one. `conflicts` already open stay open unless
 * the deck now holds their side.
 */
export function mergeDrafts(
  base: Draft,
  mine: Draft,
  theirs: Draft,
  open: readonly SlideConflict[],
  ids: IdSource,
): MergeResult {
  const baseSlides = byID(base.document);
  const mineSlides = byID(mine.document);
  const theirSlides = byID(theirs.document);
  const chosen = new Map<string, { slide: Slide; mine: boolean }>();
  const conflicts: SlideConflict[] = [];
  const mineOrder = order(mine.document);

  const slideIDs = new Set([
    ...baseSlides.keys(),
    ...mineSlides.keys(),
    ...theirSlides.keys(),
  ]);
  for (const id of slideIDs) {
    const b = baseSlides.get(id);
    const m = mineSlides.get(id);
    const t = theirSlides.get(id);
    if (b === undefined) {
      if (t !== undefined) chosen.set(id, { slide: t, mine: false });
      else if (m !== undefined) chosen.set(id, { slide: m, mine: true });
      // Both sides added a different slide under one ID.
      if (m !== undefined && t !== undefined && !sameJSON(m, t))
        conflicts.push({ slideId: id, mine: m, position: 0 });
      continue;
    }
    const mineChanged = m === undefined || !sameJSON(m, b);
    const theirsChanged = t === undefined || !sameJSON(t, b);
    if (!mineChanged) {
      if (t !== undefined) chosen.set(id, { slide: t, mine: false });
    } else if (!theirsChanged) {
      if (m !== undefined) chosen.set(id, { slide: m, mine: true });
    } else if (m !== undefined && t !== undefined && sameJSON(m, t)) {
      chosen.set(id, { slide: t, mine: false });
    } else if (m === undefined && t === undefined) {
      // Both deleted it.
    } else {
      if (t !== undefined) chosen.set(id, { slide: t, mine: false });
      conflicts.push({ slideId: id, mine: m ?? null, position: 0 });
    }
  }

  const mineSequence = mineOrder;
  const theirSequence = order(theirs.document);
  const baseSequence = order(base.document);
  const [primary, secondary] =
    reordered(baseSequence, mineOrder) &&
    !reordered(baseSequence, theirSequence)
      ? [mineSequence, theirSequence]
      : [theirSequence, mineSequence];
  const sequence = mergedOrder(primary, secondary, (id) => chosen.has(id));

  // Server-side slides keep their block IDs; this browser's copies yield.
  const blockIDs = new Set<string>();
  for (const id of sequence) {
    const entry = chosen.get(id);
    if (entry && !entry.mine)
      for (const row of entry.slide.rows)
        for (const column of row.columns)
          for (const block of column.blocks) blockIDs.add(block.block_id);
  }
  for (const id of sequence) {
    const entry = chosen.get(id);
    if (entry?.mine)
      chosen.set(id, {
        slide: distinctBlocks(entry.slide, blockIDs, ids),
        mine: true,
      });
  }

  const slides = sequence.map(
    (id) => (chosen.get(id) as { slide: Slide }).slide,
  );
  const document: DeckDocument = { ...theirs.document, slides };
  const positioned = [
    ...open,
    ...conflicts.map((conflict) => ({
      ...conflict,
      position: placeOf(conflict.slideId, mineSequence, sequence),
    })),
  ];
  const titleClash =
    mine.title !== base.title &&
    theirs.title !== base.title &&
    mine.title !== theirs.title;
  return {
    draft: {
      title:
        mine.title !== base.title && !titleClash ? mine.title : theirs.title,
      document,
    },
    conflicts: settled(document, positioned),
    titleClash,
  };
}

/** Where a slide absent from `sequence` would stand after its predecessor. */
function placeOf(
  id: string,
  mineSequence: readonly string[],
  sequence: readonly string[],
): number {
  const index = mineSequence.indexOf(id);
  for (let before = index - 1; before >= 0; before -= 1) {
    const found = sequence.indexOf(mineSequence[before] as string);
    if (found >= 0) return found + 1;
  }
  return 0;
}

/** Drops conflicts the deck already resolves: it holds this browser's side. */
function settled(
  document: DeckDocument,
  conflicts: readonly SlideConflict[],
): SlideConflict[] {
  const slides = byID(document);
  return conflicts.filter((conflict) => {
    const current = slides.get(conflict.slideId);
    return conflict.mine === null
      ? current !== undefined
      : current === undefined || !sameJSON(current, conflict.mine);
  });
}

export type ResolveResult =
  | {
      readonly ok: true;
      readonly document: DeckDocument;
      readonly conflicts: readonly SlideConflict[];
    }
  | { readonly ok: false; readonly refusal: EditRefusal };

/**
 * Keeps this browser's side of a conflicted slide: it replaces the deck's
 * slide, returns to its position, or deletes the deck's slide. A block whose
 * ID the rest of the deck now uses gets a new one.
 */
export function keepMine(
  document: DeckDocument,
  conflicts: readonly SlideConflict[],
  slideId: string,
  ids: IdSource,
): ResolveResult {
  const conflict = conflicts.find((entry) => entry.slideId === slideId);
  if (conflict === undefined)
    return {
      ok: false,
      refusal: {
        kind: "missing",
        message: "This conflict is already resolved.",
      },
    };
  const rest = conflicts.filter((entry) => entry !== conflict);
  const index = document.slides.findIndex(
    (slide) => slide.slide_id === slideId,
  );
  let slides: Slide[];
  if (conflict.mine === null) {
    slides = document.slides.filter((slide) => slide.slide_id !== slideId);
  } else {
    const taken = new Set<string>();
    for (const slide of document.slides)
      if (slide.slide_id !== slideId) addSlideIDs(slide, taken);
    const mine = distinctBlocks(conflict.mine, taken, ids);
    slides =
      index >= 0
        ? document.slides.map((slide, at) => (at === index ? mine : slide))
        : [
            ...document.slides.slice(0, conflict.position),
            mine,
            ...document.slides.slice(conflict.position),
          ];
  }
  const next = { ...document, slides };
  const refusal = admitDocument(next);
  if (refusal) return { ok: false, refusal };
  return { ok: true, document: next, conflicts: rest };
}

/** Keeps the deck's side: this browser's side of the slide is discarded. */
export function keepTheirs(
  conflicts: readonly SlideConflict[],
  slideId: string,
): readonly SlideConflict[] {
  return conflicts.filter((entry) => entry.slideId !== slideId);
}
