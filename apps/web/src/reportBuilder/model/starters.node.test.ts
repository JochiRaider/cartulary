import { deckBlocks } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";
import { addSlide, randomIdSource } from "./deckEdits";
import {
  accepted,
  counterIds,
  deck,
  expectServerAccepts,
  slide,
} from "./deckModelTestSupport";
import {
  starterDeck,
  starterLabels,
  starterNames,
  starterSlide,
} from "./starters";

describe("starters", () => {
  it("offers the seven starters of the design in its order", () => {
    expect(starterNames.map((name) => starterLabels[name])).toEqual([
      "Full map",
      "Key step with evidence",
      "Before and after",
      "Overlap",
      "Sequence",
      "Text",
      "Blank",
    ]);
  });

  it("makes every starter deck a document the server accepts", () => {
    for (const name of starterNames)
      expectServerAccepts(starterDeck(name, randomIdSource));
  });

  it("inserts every starter slide into a deck as an accepted edit", () => {
    const ids = counterIds();
    let document = deck(slide("s_existing"));
    for (const name of starterNames)
      document = accepted(addSlide(document, 1, ids, starterSlide(name, ids)));
    expect(document.slides).toHaveLength(8);
  });

  it("gives starter content fresh IDs on every use", () => {
    for (const name of starterNames) {
      const first = starterDeck(name, randomIdSource);
      const second = starterDeck(name, randomIdSource);
      const ids = (document: typeof first) =>
        document.slides.flatMap((each) => [
          each.slide_id,
          ...deckBlocks(each).map((block) => block.block_id),
        ]);
      expect(ids(first).filter((id) => ids(second).includes(id))).toEqual([]);
    }
  });

  it("takes every ID from the ID source, so no ID records the starter", () => {
    for (const name of starterNames) {
      const ids: string[] = [];
      const source = counterIds();
      const document = starterDeck(name, (prefix) => {
        const id = source(prefix);
        ids.push(id);
        return id;
      });
      expect(
        document.slides.flatMap((each) => [
          each.slide_id,
          ...deckBlocks(each).map((block) => block.block_id),
        ]),
      ).toEqual(ids);
      expectServerAccepts(document);
    }
  });

  it("leaves image placement to the analyst, with no image block", () => {
    for (const name of starterNames)
      for (const each of starterDeck(name, randomIdSource).slides)
        expect(deckBlocks(each).some((block) => block.kind === "image")).toBe(
          false,
        );
    const keyStep = starterSlide("key_step", randomIdSource);
    expect(
      keyStep.rows[0]?.columns.map((column) => column.blocks.length),
    ).toEqual([1, 0]);
  });

  it("makes before and after two slides as a deck and one slide alone", () => {
    expect(starterDeck("before_after", randomIdSource).slides).toHaveLength(2);
    expect(
      starterSlide("before_after", randomIdSource).rows[0]?.columns,
    ).toHaveLength(2);
    for (const name of starterNames.filter((each) => each !== "before_after"))
      expect(starterDeck(name, randomIdSource).slides).toHaveLength(1);
  });

  it("makes the blank starter one empty full-width slide", () => {
    const blank = starterSlide("blank", counterIds());
    expect(blank).toEqual({
      slide_id: "s_t1",
      title: "",
      notes: "",
      rows: [{ height: null, columns: [{ width: 12, blocks: [] }] }],
    });
  });
});
