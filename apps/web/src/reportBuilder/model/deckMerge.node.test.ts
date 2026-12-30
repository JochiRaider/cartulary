import type { DeckDocument, Slide } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";
import {
  type Draft,
  keepMine,
  keepTheirs,
  mergeDrafts,
  type SlideConflict,
  sameDraft,
  sameJSON,
} from "./deckMerge";
import {
  counterIds,
  deck,
  expectServerAccepts,
  slide,
  text,
  wordsOf,
} from "./deckModelTestSupport";

const titled = (each: Slide, title: string): Slide => ({ ...each, title });
const draft = (document: DeckDocument, title = "Deck"): Draft => ({
  title,
  document,
});
const a = slide("s_a", [text("b_a", "a")]);
const b = slide("s_b", [text("b_b", "b")]);
const c = slide("s_c", [text("b_c", "c")]);
const base = draft(deck(a, b, c));
const ids = (document: DeckDocument) =>
  document.slides.map((each) => each.slide_id);
const merge = (
  mine: Draft,
  theirs: Draft,
  open: readonly SlideConflict[] = [],
) => {
  const result = mergeDrafts(base, mine, theirs, open, counterIds());
  expectServerAccepts(result.draft.document);
  return result;
};

describe("merging by slide", () => {
  it("takes a slide changed on one side only from that side", () => {
    const result = merge(
      draft(deck(titled(a, "mine"), b, c)),
      draft(deck(a, titled(b, "theirs"), c)),
    );
    expect(result.draft.document.slides.map((each) => each.title)).toEqual([
      "mine",
      "theirs",
      "",
    ]);
    expect(result.conflicts).toEqual([]);
  });

  it("keeps slides added on either side after their predecessor", () => {
    const mineNew = slide("s_m", [text("b_m")]);
    const theirNew = slide("s_t", [text("b_t")]);
    const result = merge(
      draft(deck(a, mineNew, b, c)),
      draft(deck(a, b, c, theirNew)),
    );
    expect(ids(result.draft.document)).toEqual([
      "s_a",
      "s_m",
      "s_b",
      "s_c",
      "s_t",
    ]);
  });

  it("deletes a slide deleted on one side and unchanged on the other", () => {
    expect(
      ids(merge(draft(deck(a, c)), draft(deck(a, b, c))).draft.document),
    ).toEqual(["s_a", "s_c"]);
    expect(
      ids(merge(draft(deck(a, b, c)), draft(deck(b, c))).draft.document),
    ).toEqual(["s_b", "s_c"]);
  });

  it("keeps the server's side of a slide both changed and holds this browser's side as a conflict", () => {
    const mine = titled(b, "mine");
    const result = merge(
      draft(deck(a, mine, c)),
      draft(deck(a, titled(b, "theirs"), c)),
    );
    expect(result.draft.document.slides[1]?.title).toBe("theirs");
    expect(result.conflicts).toEqual([{ slideId: "s_b", mine, position: 1 }]);
  });

  it("keeps a slide this browser deleted and the server changed, with the deletion as a conflict", () => {
    const result = merge(
      draft(deck(a, c)),
      draft(deck(a, titled(b, "theirs"), c)),
    );
    expect(ids(result.draft.document)).toEqual(["s_a", "s_b", "s_c"]);
    expect(result.conflicts).toEqual([
      { slideId: "s_b", mine: null, position: 0 },
    ]);
  });

  it("holds a slide this browser changed and the server deleted as a conflict with its place", () => {
    const mine = titled(b, "mine");
    const result = merge(draft(deck(a, mine, c)), draft(deck(a, c)));
    expect(ids(result.draft.document)).toEqual(["s_a", "s_c"]);
    expect(result.conflicts).toEqual([{ slideId: "s_b", mine, position: 1 }]);
  });

  it("takes a slide both sides changed the same way without a conflict", () => {
    const same = titled(b, "same");
    const result = merge(draft(deck(a, same, c)), draft(deck(a, same, c)));
    expect(result.conflicts).toEqual([]);
    expect(result.draft.document.slides[1]?.title).toBe("same");
  });

  it("follows the order of the side that reordered, or the server's when both did", () => {
    expect(
      ids(merge(draft(deck(c, a, b)), draft(deck(a, b, c))).draft.document),
    ).toEqual(["s_c", "s_a", "s_b"]);
    expect(
      ids(merge(draft(deck(a, b, c)), draft(deck(b, a, c))).draft.document),
    ).toEqual(["s_b", "s_a", "s_c"]);
    expect(
      ids(merge(draft(deck(c, a, b)), draft(deck(b, a, c))).draft.document),
    ).toEqual(["s_b", "s_a", "s_c"]);
  });

  it("merges the deck title like a slide, holding the server's title when both renamed and saying they clash", () => {
    expect(
      merge(draft(base.document, "Mine"), draft(base.document)).draft.title,
    ).toBe("Mine");
    expect(
      merge(draft(base.document), draft(base.document, "Theirs")).draft.title,
    ).toBe("Theirs");
    const both = merge(
      draft(base.document, "Mine"),
      draft(base.document, "Theirs"),
    );
    expect([both.draft.title, both.titleClash]).toEqual(["Theirs", true]);
    const same = merge(
      draft(base.document, "Same"),
      draft(base.document, "Same"),
    );
    expect([same.draft.title, same.titleClash]).toEqual(["Same", false]);
  });

  it("gives this browser's copy of a block the server also holds a new block ID", () => {
    // This browser moved b_a from s_a to s_b; the server changed s_a.
    const mineA = slide("s_a");
    const mineB = slide("s_b", [text("b_b", "b"), text("b_a", "a")]);
    const theirsA = titled(a, "theirs");
    const result = merge(
      draft(deck(mineA, mineB, c)),
      draft(deck(theirsA, b, c)),
    );
    expect(result.draft.document.slides[0]).toEqual(theirsA);
    expect(
      result.draft.document.slides[1]?.rows[0]?.columns[0]?.blocks.map(
        (block) => [block.block_id, wordsOf(block)],
      ),
    ).toEqual([
      ["b_b", "b"],
      ["b_t1", "a"],
    ]);
    expect(result.conflicts).toEqual([
      { slideId: "s_a", mine: mineA, position: 0 },
    ]);
  });

  it("holds a slide both sides added under one ID with different content as a conflict", () => {
    const mineNew = slide("s_n", [text("b_m")]);
    const theirNew = slide("s_n", [text("b_t")]);
    const result = merge(
      draft(deck(a, b, c, mineNew)),
      draft(deck(a, b, c, theirNew)),
    );
    expect(result.draft.document.slides[3]).toEqual(theirNew);
    expect(result.conflicts).toEqual([
      { slideId: "s_n", mine: mineNew, position: 3 },
    ]);
  });

  it("keeps an open conflict until the deck holds this browser's side", () => {
    const open: SlideConflict = {
      slideId: "s_b",
      mine: titled(b, "mine"),
      position: 1,
    };
    const still = merge(
      draft(deck(a, b, c)),
      draft(deck(a, b, titled(c, "x"))),
      [open],
    );
    expect(still.conflicts).toEqual([open]);
    const settled = merge(
      draft(deck(a, b, c)),
      draft(deck(a, titled(b, "mine"), c)),
      [open],
    );
    expect(settled.conflicts).toEqual([]);
  });
});

describe("resolving a conflict", () => {
  const theirs = deck(a, titled(b, "theirs"), c);

  it("keeps this browser's side in place of the deck's slide", () => {
    const mine = titled(b, "mine");
    const result = keepMine(
      theirs,
      [{ slideId: "s_b", mine, position: 1 }],
      "s_b",
      counterIds(),
    );
    expect(result).toMatchObject({ ok: true, conflicts: [] });
    if (!result.ok) return;
    expect(result.document.slides[1]).toEqual(mine);
    expectServerAccepts(result.document);
  });

  it("puts this browser's side back at its place when the server deleted the slide", () => {
    const mine = titled(b, "mine");
    const result = keepMine(
      deck(a, c),
      [{ slideId: "s_b", mine, position: 1 }],
      "s_b",
      counterIds(),
    );
    expect(result.ok && ids(result.document)).toEqual(["s_a", "s_b", "s_c"]);
  });

  it("deletes the deck's slide when this browser's side is its deletion", () => {
    const result = keepMine(
      theirs,
      [{ slideId: "s_b", mine: null, position: 0 }],
      "s_b",
      counterIds(),
    );
    expect(result.ok && ids(result.document)).toEqual(["s_a", "s_c"]);
  });

  it("gives a kept block whose ID the deck now uses elsewhere a new ID", () => {
    const mine = slide("s_b", [text("b_c", "mine")]);
    const result = keepMine(
      theirs,
      [{ slideId: "s_b", mine, position: 1 }],
      "s_b",
      counterIds(),
    );
    expect(
      result.ok &&
        result.document.slides[1]?.rows[0]?.columns[0]?.blocks[0]?.block_id,
    ).toBe("b_t1");
    if (result.ok) expectServerAccepts(result.document);
  });

  it("refuses to keep a side that would exceed a limit", () => {
    const full = deck(
      ...Array.from({ length: 120 }, (_, index) => slide(`s_${index}`)),
    );
    const result = keepMine(
      full,
      [{ slideId: "s_x", mine: slide("s_x"), position: 0 }],
      "s_x",
      counterIds(),
    );
    expect(result).toMatchObject({ ok: false, refusal: { kind: "limit" } });
  });

  it("keeps the deck's side by dropping only that conflict", () => {
    const one: SlideConflict = { slideId: "s_a", mine: null, position: 0 };
    const two: SlideConflict = { slideId: "s_b", mine: null, position: 0 };
    expect(keepTheirs([one, two], "s_a")).toEqual([two]);
  });
});

describe("structural equality", () => {
  it("compares JSON values by content and member names, not member order", () => {
    expect(sameJSON({ x: [1, { y: "z" }] }, { x: [1, { y: "z" }] })).toBe(true);
    expect(sameJSON({ x: 1, y: 2 }, { y: 2, x: 1 })).toBe(true);
    expect(sameJSON({ x: 1 }, { x: 1, y: undefined })).toBe(false);
    expect(sameJSON([1], { 0: 1 })).toBe(false);
    expect(sameDraft(base, draft(base.document, "Other"))).toBe(false);
  });
});
