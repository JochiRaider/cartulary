import type { Block, Slide } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import { diagram, image, slide, text } from "../model/deckModelTestSupport";
import { slideDifferences } from "./slideDifferences";

const record = "50000000-0000-4000-8000-0000000000a1";

describe("slide differences", () => {
  it("lists the title, the notes and each differing block in slide order, with both texts of a text block and of a diagram whose text differs", () => {
    const saved: Slide = {
      ...slide(
        "s_a",
        [text("b_same", "Same"), text("b_text", "Saved words")],
        [diagram("b_map", "flowchart LR\n  A --> B\n")],
      ),
      title: "Saved title",
      notes: "Saved notes",
    };
    const mine: Slide = {
      ...slide(
        "s_a",
        [text("b_same", "Same"), text("b_text", "My words")],
        [diagram("b_map", "flowchart LR\n  A --> C\n")],
      ),
      title: "My title",
      notes: "My notes",
    };
    expect(slideDifferences(mine, saved)).toEqual([
      {
        part: "title",
        texts: { unit: "words", mine: "My title", theirs: "Saved title" },
      },
      {
        part: "notes",
        texts: { unit: "words", mine: "My notes", theirs: "Saved notes" },
      },
      {
        part: "block",
        blockId: "b_text",
        kind: "text",
        place: { row: 0, column: 0, index: 1 },
        holds: "both",
        texts: { unit: "words", mine: "My words", theirs: "Saved words" },
      },
      {
        part: "block",
        blockId: "b_map",
        kind: "diagram",
        place: { row: 0, column: 1, index: 0 },
        holds: "both",
        texts: {
          unit: "lines",
          mine: "flowchart LR\n  A --> C\n",
          theirs: "flowchart LR\n  A --> B\n",
        },
      },
    ]);
    // One part alone: the rest is not listed.
    expect(slideDifferences({ ...saved, notes: "Other" }, saved)).toEqual([
      {
        part: "notes",
        texts: { unit: "words", mine: "Other", theirs: "Saved notes" },
      },
    ]);
    expect(slideDifferences(saved, structuredClone(saved))).toEqual([]);
  });

  it("names without texts a block that differs in another way or that one version alone holds, this version's blocks first, and lists nothing for a change of layout alone", () => {
    const saved = slide(
      "s_a",
      [text("b_text", "Same words"), diagram("b_map"), image("b_shot", record)],
      [text("b_theirs", "Only saved")],
    );
    // The same words at another size, a box placed by hand, and another
    // crop: none is a text to compare.
    const changed = (block: Block): Block => {
      if (block.kind === "text")
        return { ...block, text: { ...block.text, size: "large" } };
      if (block.kind === "diagram")
        return {
          ...block,
          diagram: {
            ...block.diagram,
            positions: [{ box: "A", x: 10, y: 10 }],
          },
        };
      return { ...block, image: { ...block.image, crop: null } };
    };
    const mine = slide(
      "s_a",
      [
        text("b_mine", "Only mine"),
        changed(text("b_text", "Same words")),
        changed(diagram("b_map")),
        changed(image("b_shot", record)),
      ],
      [],
    );
    expect(
      slideDifferences(mine, saved).map((difference) =>
        difference.part === "block"
          ? [
              difference.blockId,
              difference.kind,
              difference.holds,
              difference.place,
              difference.texts,
            ]
          : difference.part,
      ),
    ).toEqual([
      ["b_mine", "text", "mine", { row: 0, column: 0, index: 0 }, null],
      ["b_text", "text", "both", { row: 0, column: 0, index: 1 }, null],
      ["b_map", "diagram", "both", { row: 0, column: 0, index: 2 }, null],
      ["b_shot", "image", "both", { row: 0, column: 0, index: 3 }, null],
      // The saved version's own block, at its place there.
      ["b_theirs", "text", "theirs", { row: 0, column: 1, index: 0 }, null],
    ]);
    // The same blocks in other columns, at other widths and heights: the
    // two drawings show that, and the list holds nothing.
    const one = slide("s_b", [text("b_1", "One"), text("b_2", "Two")]);
    const moved: Slide = {
      ...one,
      rows: [
        {
          height: 3,
          columns: [
            { width: 4, blocks: [text("b_2", "Two")] },
            { width: 8, blocks: [text("b_1", "One")] },
          ],
        },
      ],
    };
    expect(slideDifferences(moved, one)).toEqual([]);
  });
});
