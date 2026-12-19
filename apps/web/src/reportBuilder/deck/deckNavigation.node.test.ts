import type { Slide } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import { deck, slide, text } from "../model/deckModelTestSupport";
import {
  nextPlace,
  type PresentPlace,
  previousPlace,
  slideEntries,
  slidePosition,
} from "./deckNavigation";

/** A slide whose last block shows at `steps - 1`, so it has `steps` steps. */
const stepped = (slideId: string, steps: number): Slide =>
  slide(slideId, [{ ...text(`${slideId}_b`), step: steps - 1 }]);

describe("open deck slide list entries", () => {
  it("lists the deck's slides in order with their conflicts", () => {
    const document = deck(slide("s_a"), slide("s_b"));
    const conflict = { slideId: "s_b", mine: null, position: 1 };
    expect(slideEntries(document, [conflict])).toEqual([
      {
        kind: "slide",
        slideId: "s_a",
        slide: document.slides[0],
        index: 0,
        conflict: null,
      },
      {
        kind: "slide",
        slideId: "s_b",
        slide: document.slides[1],
        index: 1,
        conflict,
      },
    ]);
  });

  it("puts a slide the saved deck deleted at the place it would go back to", () => {
    const document = deck(slide("s_a"), slide("s_b"));
    const first = { slideId: "s_x", mine: slide("s_x"), position: 0 };
    const middle = { slideId: "s_y", mine: slide("s_y"), position: 1 };
    const past = { slideId: "s_z", mine: slide("s_z"), position: 9 };
    expect(
      slideEntries(document, [past, middle, first]).map((entry) => [
        entry.kind,
        entry.slideId,
      ]),
    ).toEqual([
      ["deleted", "s_x"],
      ["slide", "s_a"],
      ["deleted", "s_y"],
      ["slide", "s_b"],
      ["deleted", "s_z"],
    ]);
  });
});

describe("open deck presenting order", () => {
  const slides = [stepped("s_a", 2), stepped("s_b", 1), stepped("s_c", 3)];

  it("advances one step, then to the next slide's first step, and stays at the end", () => {
    let place: PresentPlace = { slide: 0, step: 1 };
    const visited = [place];
    for (let move = 0; move < 6; move += 1) {
      place = nextPlace(slides, place);
      visited.push(place);
    }
    expect(visited).toEqual([
      { slide: 0, step: 1 },
      { slide: 0, step: 2 },
      { slide: 1, step: 1 },
      { slide: 2, step: 1 },
      { slide: 2, step: 2 },
      { slide: 2, step: 3 },
      { slide: 2, step: 3 },
    ]);
  });

  it("goes back one step, then to the previous slide's last step, and stays at the start", () => {
    let place: PresentPlace = { slide: 2, step: 2 };
    const visited = [place];
    for (let move = 0; move < 6; move += 1) {
      place = previousPlace(slides, place);
      visited.push(place);
    }
    expect(visited).toEqual([
      { slide: 2, step: 2 },
      { slide: 2, step: 1 },
      { slide: 1, step: 1 },
      { slide: 0, step: 2 },
      { slide: 0, step: 1 },
      { slide: 0, step: 1 },
      { slide: 0, step: 1 },
    ]);
  });

  it("names a slide's place as Slide n of total", () => {
    expect(slidePosition(2, 8)).toBe("Slide 3 of 8");
  });
});
