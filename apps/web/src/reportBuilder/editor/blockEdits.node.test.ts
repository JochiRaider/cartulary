import type { DeckDocument, Slide } from "@cartulary/slide-kit";
import { describe, expect, it, vi } from "vitest";

import {
  accepted,
  counterIds,
  deck,
  diagram,
  frozen,
  image,
  refused,
  slide,
  text,
} from "../model/deckModelTestSupport";
import {
  addCover,
  blockOnSlide,
  moveBlockToNewSlide,
  movingGivesRoom,
  newCover,
  oneBlockSlide,
  removeCover,
  setCover,
} from "./blockEdits";

const titled = (current: Slide, title: string): Slide => ({
  ...current,
  title,
});

describe("block drawer edits", () => {
  it("moves a diagram onto a new slide of its own right after its slide, with the slide's title, at full width", () => {
    const moved = { ...diagram("b_d"), step: 2 };
    const document = frozen(
      deck(
        titled(slide("s_a", [text("b_t")], [moved]), "What happened"),
        slide("s_b", [text("b_u")]),
      ),
    );
    const placed = vi.fn();
    const next = accepted(
      moveBlockToNewSlide("b_d", placed)(document, counterIds()),
    );
    expect(next.slides.map((current) => current.slide_id)).toEqual([
      "s_a",
      "s_t1",
      "s_b",
    ]);
    expect(blockOnSlide(next.slides[0] as Slide, "b_d")).toBeNull();
    expect(next.slides[1]).toEqual({
      slide_id: "s_t1",
      title: "What happened",
      notes: "",
      rows: [{ height: null, columns: [{ width: 12, blocks: [moved] }] }],
    });
    expect(placed).toHaveBeenCalledWith({ slide: 2, slides: 3 });
  });

  it("refuses the move when the deck holds its most slides or the block is gone", () => {
    const full = deck(
      slide("s_a", [text("b_t"), diagram("b_d")]),
      ...Array.from({ length: 119 }, (_, index) => slide(`s_${index}`)),
    );
    expect(
      refused(moveBlockToNewSlide("b_d")(full, counterIds())).message,
    ).toBe("A deck holds at most 120 slides.");
    expect(refused(moveBlockToNewSlide("b_x")(full, counterIds())).kind).toBe(
      "missing",
    );
  });

  it("offers the move only where it gives the block more room", () => {
    expect(movingGivesRoom(slide("s_a", [diagram("b_d")]), "b_d")).toBe(false);
    expect(
      movingGivesRoom(slide("s_a", [diagram("b_d"), text("b_t")]), "b_d"),
    ).toBe(true);
    expect(movingGivesRoom(slide("s_a", [diagram("b_d")], []), "b_d")).toBe(
      true,
    );
  });

  it("draws the block alone at full width filling the slide", () => {
    const block = diagram("b_d");
    expect(oneBlockSlide("s_a", { ...block, height: null })).toEqual({
      slide_id: "s_a",
      title: "",
      notes: "",
      rows: [
        {
          height: 1,
          columns: [{ width: 12, blocks: [{ ...block, height: 1 }] }],
        },
      ],
    });
  });

  it("adds, changes and removes covers as the deck holds them when the edit applies", () => {
    const document = frozen(deck(slide("s_a", [image("b_i", "r_1")])));
    const ids = counterIds();
    const added = accepted(
      addCover("b_i", { x: 5, y: 6, w: 7, h: 8 })(document, ids),
    );
    const covers = (current: DeckDocument) => {
      const block = blockOnSlide(current.slides[0] as Slide, "b_i");
      return block?.kind === "image" ? block.image.covers : null;
    };
    expect(covers(added)).toEqual([
      { x: 1, y: 1, w: 2, h: 2 },
      { x: 5, y: 6, w: 7, h: 8 },
    ]);
    const changed = accepted(
      setCover("b_i", 0, { x: 0, y: 0, w: 3, h: 3 })(added, ids),
    );
    expect(covers(changed)?.[0]).toEqual({ x: 0, y: 0, w: 3, h: 3 });
    const removed = accepted(removeCover("b_i", 0)(changed, ids));
    expect(covers(removed)).toEqual([{ x: 5, y: 6, w: 7, h: 8 }]);
    expect(refused(addCover("b_x", newCover(null))(document, ids)).kind).toBe(
      "missing",
    );
  });

  it("starts a new cover at the top left of the kept area", () => {
    expect(newCover(null)).toEqual({ x: 0, y: 0, w: 100, h: 100 });
    expect(newCover({ x: 40, y: 30, w: 10, h: 10 })).toEqual({
      x: 40,
      y: 30,
      w: 100,
      h: 100,
    });
  });
});
