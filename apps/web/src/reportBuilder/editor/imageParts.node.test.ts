import type { ImageBody, Mark } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";
import { setImageMarks } from "../model/deckEdits";
import {
  accepted,
  counterIds,
  deck,
  image,
  refused,
  slide,
} from "../model/deckModelTestSupport";
import {
  addPart,
  changeMark,
  drawnPart,
  gridPoint,
  type ImagePicture,
  keyStep,
  middleArea,
  movedPart,
  newPart,
  partLabel,
  partRect,
  removePart,
  resizedPart,
  shiftPart,
} from "./imageParts";

// An 800 by 400 image cropped to its right half, drawn 200 by 100 slide
// pixels at 40, 78: two grid pixels of the image to a slide pixel.
const at: ImagePicture = {
  grid: { width: 800, height: 400 },
  shown: { x: 400, y: 0, w: 400, h: 400 },
  picture: { x: 40, y: 78, width: 200, height: 200 },
};

const mark = (change: Partial<Mark>): Mark => ({
  kind: "box",
  step: 0,
  color: "red",
  x: 0,
  y: 0,
  w: 10,
  h: 10,
  text: "",
  ...change,
});

const body = (change: Partial<ImageBody>): ImageBody => ({
  evidence_record_id: "60000000-0000-4000-8000-000000000001",
  file_sha256: "a".repeat(64),
  crop: null,
  covers: [],
  badge: null,
  alt: "",
  caption: "",
  marks: [],
  ...change,
});

const imageOfDeck = (document: ReturnType<typeof deck>) =>
  document.slides[0]?.rows[0]?.columns[0]?.blocks[0]?.image;

describe("image marks and covers", () => {
  it("maps slide points to the image's grid through the picture, and places marks, arrows, one-line labels and covers on the slide", () => {
    expect(gridPoint(at, { x: 40, y: 78 })).toEqual({ x: 400, y: 0 });
    expect(gridPoint(at, { x: 140.4, y: 128 })).toEqual({ x: 601, y: 100 });
    const parts = body({
      covers: [{ x: 500, y: 100, w: 100, h: 40 }],
      marks: [
        mark({ x: 600, y: 200, w: 40, h: 20 }),
        // An arrow drawn up and left is placed by the rectangle between its
        // ends.
        mark({ kind: "arrow", x: 700, y: 300, w: -100, h: -200 }),
        mark({ kind: "label", x: 420, y: 40, w: 100, h: 0, text: "Admin" }),
      ],
    });
    expect(partRect(at, parts, { kind: "cover", index: 0 })).toEqual({
      x: 90,
      y: 128,
      width: 50,
      height: 20,
    });
    expect(partRect(at, parts, { kind: "mark", index: 0 })).toEqual({
      x: 140,
      y: 178,
      width: 20,
      height: 10,
    });
    expect(partRect(at, parts, { kind: "mark", index: 1 })).toEqual({
      x: 140,
      y: 128,
      width: 50,
      height: 100,
    });
    // A label that fits its words is one line of the kit's text tall.
    expect(partRect(at, parts, { kind: "mark", index: 2 })).toEqual({
      x: 50,
      y: 98,
      width: 50,
      height: 34,
    });
    expect(partRect(at, parts, { kind: "mark", index: 3 })).toBeNull();
  });

  it("draws a part from a drag, an arrow pointing the way it was drawn, adds one in the middle of the picture from the keyboard, and draws nothing from a drag over no pixel", () => {
    expect(middleArea(at.shown)).toEqual({ x: 550, y: 150, w: 100, h: 100 });
    expect(newPart("box", middleArea(at.shown))).toEqual(
      mark({ x: 550, y: 150, w: 100, h: 100 }),
    );
    expect(newPart("label", middleArea(at.shown))).toEqual(
      mark({ kind: "label", x: 550, y: 150, w: 100, h: 0, text: "Label" }),
    );
    expect(newPart("cover", middleArea(at.shown))).toEqual({
      x: 550,
      y: 150,
      w: 100,
      h: 100,
    });
    expect(drawnPart("box", { x: 600, y: 300 }, { x: 500, y: 100 })).toEqual(
      mark({ x: 500, y: 100, w: 100, h: 200 }),
    );
    expect(drawnPart("arrow", { x: 600, y: 300 }, { x: 500, y: 100 })).toEqual(
      mark({ kind: "arrow", x: 600, y: 300, w: -100, h: -200 }),
    );
    expect(drawnPart("cover", { x: 500, y: 100 }, { x: 560, y: 120 })).toEqual({
      x: 500,
      y: 100,
      w: 60,
      h: 20,
    });
    // A label takes the drag's width and fits its words.
    expect(drawnPart("label", { x: 500, y: 100 }, { x: 560, y: 100 })).toEqual(
      mark({ kind: "label", x: 500, y: 100, w: 60, h: 0, text: "Label" }),
    );
    expect(drawnPart("arrow", { x: 5, y: 5 }, { x: 5, y: 5 })).toBeNull();
    expect(drawnPart("box", { x: 5, y: 5 }, { x: 9, y: 5 })).toBeNull();
  });

  it("moves and resizes a part by whole pixels of the image and keeps it on the image, a label fitting its words and an arrow with two ends", () => {
    const { grid } = at;
    expect(keyStep(grid, false)).toBe(8);
    expect(keyStep(grid, true)).toBe(80);
    expect(keyStep({ width: 40, height: 30 }, false)).toBe(1);
    const parts = body({
      covers: [{ x: 700, y: 10, w: 80, h: 40 }],
      marks: [
        mark({ x: 790, y: 395, w: 10, h: 5 }),
        mark({ kind: "arrow", x: 100, y: 100, w: 50, h: 0 }),
        mark({ kind: "label", x: 0, y: 0, w: 100, h: 0, text: "Admin" }),
      ],
    });
    // A cover stops at the image's edge.
    expect(
      movedPart(parts, { kind: "cover", index: 0 }, { x: 80, y: -80 }, grid),
    ).toEqual({ x: 720, y: 0, w: 80, h: 40 });
    expect(
      resizedPart(parts, { kind: "cover", index: 0 }, { x: 80, y: -100 }, grid),
    ).toEqual({ x: 700, y: 10, w: 100, h: 1 });
    // A mark's corner stays on the image.
    expect(
      movedPart(parts, { kind: "mark", index: 0 }, { x: 80, y: 80 }, grid),
    ).toEqual(mark({ x: 800, y: 400, w: 10, h: 5 }));
    // Both ends of an arrow move together as far as both can go.
    expect(
      movedPart(parts, { kind: "mark", index: 1 }, { x: 700, y: -8 }, grid),
    ).toEqual(mark({ kind: "arrow", x: 750, y: 92, w: 50, h: 0 }));
    expect(
      resizedPart(parts, { kind: "mark", index: 1 }, { x: -50, y: 0 }, grid),
    ).toBeNull();
    expect(
      resizedPart(parts, { kind: "mark", index: 1 }, { x: -58, y: 8 }, grid),
    ).toEqual(mark({ kind: "arrow", x: 100, y: 100, w: -8, h: 8 }));
    expect(
      resizedPart(parts, { kind: "mark", index: 2 }, { x: -200, y: 80 }, grid),
    ).toEqual(mark({ kind: "label", x: 0, y: 0, w: 1, h: 0, text: "Admin" }));
    expect(
      movedPart(parts, { kind: "mark", index: 5 }, { x: 1, y: 1 }, grid),
    ).toBeNull();
  });

  it("names each part by its kind and number with its words, place and step", () => {
    const parts = body({
      covers: [{ x: 1, y: 2, w: 30, h: 40 }],
      marks: [
        mark({ kind: "arrow", x: 10, y: 20, w: 5, h: -5 }),
        mark({ x: 7, y: 8, step: 2 }),
        mark({ kind: "arrow", x: 0, y: 0, w: 1, h: 1 }),
        mark({ kind: "label", x: 3, y: 4, w: 10, text: "Admin panel" }),
      ],
    });
    expect(
      [
        { kind: "cover", index: 0 },
        { kind: "mark", index: 0 },
        { kind: "mark", index: 1 },
        { kind: "mark", index: 2 },
        { kind: "mark", index: 3 },
      ].map((part) =>
        partLabel(parts, part as Parameters<typeof partLabel>[1]),
      ),
    ).toEqual([
      "Cover 1, 30 by 40 pixels at 1, 2",
      "Arrow 1, from 10, 20 to 15, 15",
      "Highlight 1, at 7, 8, from step 2",
      "Arrow 2, from 0, 0 to 1, 1",
      "Label 1 “Admin panel”, at 3, 4",
    ]);
  });

  it("adds, changes and removes marks and covers as deck edits on the image as it is when they apply, refusing a 51st mark and a label without words", () => {
    const ids = counterIds();
    const start = deck(
      slide("s", [image("b", "60000000-0000-4000-8000-000000000001")]),
    );
    const added = accepted(
      addPart("b", mark({ kind: "arrow", x: 1, y: 1, w: 3, h: 0 }))(start, ids),
    );
    expect(imageOfDeck(added)?.marks).toHaveLength(2);
    const covered = accepted(
      addPart("b", { x: 4, y: 4, w: 2, h: 2 })(added, ids),
    );
    expect(imageOfDeck(covered)?.covers).toEqual([
      { x: 1, y: 1, w: 2, h: 2 },
      { x: 4, y: 4, w: 2, h: 2 },
    ]);
    // A shift applies to the part as it is then, so two key presses made
    // before the canvas draws add up; it keeps the kind, step, color and
    // words.
    const arrow = { kind: "mark", index: 1 } as const;
    const grid = { width: 20, height: 20 };
    const nudge = shiftPart("b", arrow, "moved", { x: 1, y: 1 }, grid);
    const moved = accepted(
      shiftPart(
        "b",
        arrow,
        "resized",
        { x: 0, y: 1 },
        grid,
      )(accepted(nudge(accepted(nudge(covered, ids)), ids)), ids),
    );
    expect(imageOfDeck(moved)?.marks[1]).toEqual(
      mark({ kind: "arrow", x: 3, y: 3, w: 3, h: 1 }),
    );
    // A shift that changes nothing leaves the deck as it is.
    const still = shiftPart(
      "b",
      { kind: "cover", index: 1 },
      "moved",
      { x: 0, y: 0 },
      grid,
    )(moved, ids);
    expect(still.ok && still.document).toBe(moved);
    const changed = accepted(
      changeMark("b", 1, { color: "navy", step: 2 })(moved, ids),
    );
    expect(imageOfDeck(changed)?.marks[1]).toMatchObject({
      color: "navy",
      step: 2,
    });
    const removed = accepted(
      removePart("b", { kind: "cover", index: 0 })(
        accepted(removePart("b", { kind: "mark", index: 0 })(changed, ids)),
        ids,
      ),
    );
    expect(imageOfDeck(removed)?.covers).toEqual([{ x: 4, y: 4, w: 2, h: 2 }]);
    expect(imageOfDeck(removed)?.marks).toEqual([
      mark({ kind: "arrow", x: 3, y: 3, w: 3, h: 1, color: "navy", step: 2 }),
    ]);

    const full = accepted(
      setImageMarks(
        start,
        "b",
        Array.from({ length: 50 }, () => mark({})),
      ),
    );
    expect(refused(addPart("b", mark({}))(full, ids))).toMatchObject({
      kind: "limit",
      message: "An image holds at most 50 marks.",
    });
    expect(
      refused(
        setImageMarks(start, "b", [mark({ kind: "label", w: 5, text: "" })]),
      ),
    ).toMatchObject({ kind: "invalid", message: "A label needs words." });
    expect(
      refused(
        setImageMarks(start, "b", [
          mark({ kind: "label", w: 5, text: "a\nb" }),
        ]),
      ).kind,
    ).toBe("invalid");
  });
});
