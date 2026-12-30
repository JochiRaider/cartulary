import {
  type Area,
  type DeckDocument,
  deckLimits,
  type TextNode,
  validLocalID,
} from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";
import {
  addBlock,
  addColumn,
  addRow,
  addSlide,
  admitDocument,
  arrangeAutomatically,
  checkDeckTitle,
  copySlide,
  copySlideDimmingRest,
  deckIDs,
  deleteBlock,
  deleteColumn,
  deleteRow,
  deleteSlide,
  diagramContent,
  emptyDeck,
  findBlock,
  imageContent,
  moveBlock,
  moveColumn,
  moveColumnBoundary,
  moveRow,
  moveSlide,
  placeBox,
  randomIdSource,
  setBlockDimmed,
  setBlockHeight,
  setBlockStep,
  setBoxesDimmed,
  setColumnWidths,
  setDiagram,
  setDiagramMermaid,
  setDiagramSteps,
  setImageAlt,
  setImageBadge,
  setImageCaption,
  setImageCovers,
  setImageCrop,
  setImageEvidence,
  setRowHeight,
  setSlideNotes,
  setSlideTitle,
  setTextContent,
  setTextSize,
  textContent,
} from "./deckEdits";
import {
  accepted,
  counterIds,
  deck,
  diagram,
  expectServerAccepts,
  frozen,
  image,
  refused,
  slide,
  styled,
  text,
  wordsOf,
} from "./deckModelTestSupport";
import { plainContent } from "./slideText";

const evidence = "5b0c6f8e-2a41-4d7e-9f3a-0c1d2e3f4a51";
const sample = () =>
  frozen(
    deck(
      slide(
        "s_one",
        [text("b_a", "first"), text("b_b", "second")],
        [image("b_img", evidence)],
      ),
      slide("s_two", [diagram("b_dia")]),
    ),
  );
const blocksOf = (document: DeckDocument, slideIndex: number) =>
  document.slides[slideIndex]?.rows.map((row) =>
    row.columns.map((column) => column.blocks.map((block) => block.block_id)),
  );
const manySlides = (count: number) =>
  deck(...Array.from({ length: count }, (_, index) => slide(`s_${index}`)));

describe("slide edits", () => {
  it("adds a blank slide with a new valid ID at the requested place", () => {
    const document = accepted(addSlide(sample(), 1, counterIds()));
    expect(document.slides.map((each) => each.slide_id)).toEqual([
      "s_one",
      "s_t1",
      "s_two",
    ]);
    expect(document.slides[1]?.rows).toEqual([
      { height: null, columns: [{ width: 12, blocks: [] }] },
    ]);
  });

  it("copies a slide after itself with a new slide ID and new block IDs", () => {
    const document = accepted(copySlide(sample(), "s_one", counterIds()));
    const copy = document.slides[1];
    expect(copy?.slide_id).toBe("s_t1");
    expect(blocksOf(document, 1)).toEqual([[["b_t2", "b_t3"], ["b_t4"]]]);
    expect(wordsOf(copy?.rows[0]?.columns[0]?.blocks[0])).toBe("first");
    expect(deckIDs(document).size).toBe(10);
  });

  it("copies a slide after itself with every block but the kept one dimmed, the kept flowchart dimming the boxes given, and leaves the original", () => {
    const base = accepted(setBlockDimmed(sample(), "b_b", true));
    const copied = accepted(
      copySlideDimmingRest(base, "s_one", counterIds(), {
        blockId: "b_b",
        dimmedBoxes: null,
      }),
    );
    const dimmedOf = (document: DeckDocument, index: number) =>
      document.slides[index]?.rows.flatMap((row) =>
        row.columns.flatMap((column) =>
          column.blocks.map((block) => block.dimmed),
        ),
      );
    expect(blocksOf(copied, 1)).toEqual([[["b_t2", "b_t3"], ["b_t4"]]]);
    expect(dimmedOf(copied, 1)).toEqual([true, false, true]);
    expect(dimmedOf(copied, 0)).toEqual([false, true, false]);
    // Without a kept block every block is dimmed.
    expect(
      dimmedOf(
        accepted(copySlideDimmingRest(sample(), "s_one", counterIds(), null)),
        1,
      ),
    ).toEqual([true, true, true]);
    // A kept flowchart dims exactly the boxes given, once each in order.
    const flow = accepted(
      copySlideDimmingRest(
        accepted(setBoxesDimmed(sample(), "b_dia", ["z"], true)),
        "s_two",
        counterIds(),
        { blockId: "b_dia", dimmedBoxes: ["c", "a", "c"] },
      ),
    );
    expect(flow.slides[2]?.rows[0]?.columns[0]?.blocks[0]).toMatchObject({
      dimmed: false,
      diagram: { dimmed_boxes: ["a", "c"] },
    });
    expect(
      flow.slides[1]?.rows[0]?.columns[0]?.blocks[0]?.diagram?.dimmed_boxes,
    ).toEqual(["z"]);
    expect(
      refused(
        copySlideDimmingRest(sample(), "s_two", counterIds(), {
          blockId: "b_dia",
          dimmedBoxes: ["has space"],
        }),
      ).kind,
    ).toBe("invalid");
    expect(
      refused(copySlideDimmingRest(sample(), "s_gone", counterIds(), null))
        .kind,
    ).toBe("missing");
  });

  it("draws new IDs again when the source repeats an ID the deck uses", () => {
    const repeats = ["s_one", "s_one", "s_new"];
    const document = accepted(
      addSlide(sample(), 0, () => repeats.shift() ?? "s_end"),
    );
    expect(document.slides[0]?.slide_id).toBe("s_new");
  });

  it("makes random IDs that satisfy the local ID rules", () => {
    for (const prefix of ["s", "b"] as const) {
      const id = randomIdSource(prefix);
      expect(validLocalID(id)).toBe(true);
      expect(id.startsWith(`${prefix}_`)).toBe(true);
    }
  });

  it("deletes and reorders slides by slide ID", () => {
    expect(
      accepted(deleteSlide(sample(), "s_one")).slides.map(
        (each) => each.slide_id,
      ),
    ).toEqual(["s_two"]);
    expect(
      accepted(moveSlide(sample(), "s_one", 1)).slides.map(
        (each) => each.slide_id,
      ),
    ).toEqual(["s_two", "s_one"]);
    expect(refused(moveSlide(sample(), "s_one", 2)).kind).toBe("invalid");
    expect(refused(deleteSlide(sample(), "s_gone")).kind).toBe("missing");
  });

  it("holds a deck at 120 slides and refuses the 121st with the limit", () => {
    const full = accepted(addSlide(manySlides(119), 119, counterIds()));
    expect(full.slides).toHaveLength(deckLimits.slides);
    expect(refused(addSlide(full, 0, counterIds()))).toEqual({
      kind: "limit",
      message: "A deck holds at most 120 slides.",
    });
    expect(refused(copySlide(full, "s_0", counterIds())).kind).toBe("limit");
  });

  it("sets a slide title up to 200 characters on one line", () => {
    const title = "é".repeat(200);
    expect(
      accepted(setSlideTitle(sample(), "s_one", title)).slides[0]?.title,
    ).toBe(title);
    expect(refused(setSlideTitle(sample(), "s_one", `${title}x`))).toEqual({
      kind: "limit",
      message: "A slide title holds at most 200 characters.",
    });
    expect(refused(setSlideTitle(sample(), "s_one", "a\nb")).kind).toBe(
      "invalid",
    );
    expect(refused(setSlideTitle(sample(), "s_one", "\ud800")).kind).toBe(
      "invalid",
    );
  });

  it("sets speaker notes up to 10,000 characters with tabs and line feeds", () => {
    const notes = `a\tb\n${"x".repeat(deckLimits.notes - 4)}`;
    expect(
      accepted(setSlideNotes(sample(), "s_one", notes)).slides[0]?.notes,
    ).toBe(notes);
    expect(refused(setSlideNotes(sample(), "s_one", `${notes}x`)).kind).toBe(
      "limit",
    );
    expect(refused(setSlideNotes(sample(), "s_one", "a\r\nb")).kind).toBe(
      "invalid",
    );
  });

  it("names the typed field so typing can join one undo step", () => {
    expect(setSlideTitle(sample(), "s_one", "x")).toMatchObject({
      field: "slide:s_one:title",
    });
    expect(setSlideNotes(sample(), "s_one", "x")).toMatchObject({
      field: "slide:s_one:notes",
    });
    expect(moveSlide(sample(), "s_one", 1)).toMatchObject({ field: null });
  });
});

describe("row and column edits", () => {
  it("adds rows up to three and refuses a fourth", () => {
    let document: DeckDocument = sample();
    document = accepted(addRow(document, "s_one", 0));
    document = accepted(addRow(document, "s_one", 2));
    expect(document.slides[0]?.rows).toHaveLength(3);
    expect(document.slides[0]?.rows[1]?.columns[0]?.blocks).toHaveLength(2);
    expect(refused(addRow(document, "s_one", 0))).toEqual({
      kind: "limit",
      message: "A slide holds at most 3 rows.",
    });
  });

  it("deletes a row with its blocks but keeps the last row", () => {
    const two = accepted(addRow(sample(), "s_one", 1));
    const document = accepted(deleteRow(two, "s_one", 0));
    expect(blocksOf(document, 0)).toEqual([[[]]]);
    expect(refused(deleteRow(document, "s_one", 0)).kind).toBe("invalid");
    expect(refused(deleteRow(document, "s_one", 3)).kind).toBe("missing");
  });

  it("reorders rows and sets their height shares", () => {
    const two = accepted(addRow(sample(), "s_one", 1));
    const moved = accepted(moveRow(two, "s_one", 0, 1));
    expect(blocksOf(moved, 0)).toEqual([[[]], [["b_a", "b_b"], ["b_img"]]]);
    expect(
      accepted(setRowHeight(moved, "s_one", 1, 12)).slides[0]?.rows[1]?.height,
    ).toBe(12);
    expect(
      accepted(setRowHeight(moved, "s_one", 1, null)).slides[0]?.rows[1]
        ?.height,
    ).toBeNull();
    expect(refused(setRowHeight(moved, "s_one", 1, 13)).kind).toBe("invalid");
    expect(refused(setRowHeight(moved, "s_one", 1, 0.5)).kind).toBe("invalid");
  });

  it("adds columns up to four with widths that stay whole and add up to 12", () => {
    let document: DeckDocument = sample();
    const widths = () =>
      document.slides[0]?.rows[0]?.columns.map((column) => column.width);
    document = accepted(addColumn(document, "s_one", 0, 2));
    expect(widths()).toEqual([4, 4, 4]);
    document = accepted(addColumn(document, "s_one", 0, 0));
    expect(widths()).toEqual([3, 3, 3, 3]);
    expect(refused(addColumn(document, "s_one", 0, 0))).toEqual({
      kind: "limit",
      message: "A row holds at most 4 columns.",
    });
  });

  it("deletes a column with its blocks but keeps the last column", () => {
    const document = accepted(deleteColumn(sample(), "s_one", 0, 0));
    expect(blocksOf(document, 0)).toEqual([[["b_img"]]]);
    expect(document.slides[0]?.rows[0]?.columns[0]?.width).toBe(12);
    expect(refused(deleteColumn(document, "s_one", 0, 0)).kind).toBe("invalid");
  });

  it("reorders columns with their widths", () => {
    const wide = accepted(setColumnWidths(sample(), "s_one", 0, [8, 4]));
    const moved = accepted(moveColumn(wide, "s_one", 0, 1, 0));
    expect(
      moved.slides[0]?.rows[0]?.columns.map((column) => [
        column.width,
        column.blocks.length,
      ]),
    ).toEqual([
      [4, 1],
      [8, 2],
    ]);
  });

  it("sets widths only to whole numbers from 1 that add up to 12", () => {
    expect(
      accepted(setColumnWidths(sample(), "s_one", 0, [11, 1])).slides[0]
        ?.rows[0]?.columns[1]?.width,
    ).toBe(1);
    for (const widths of [[6, 5], [12, 0], [6.5, 5.5], [12], [4, 4, 4]])
      expect(refused(setColumnWidths(sample(), "s_one", 0, widths))).toEqual({
        kind: "invalid",
        message:
          "Column widths are whole numbers from 1 to 12 that add up to 12.",
      });
  });

  it("moves a column boundary while each column keeps a twelfth", () => {
    const moved = accepted(moveColumnBoundary(sample(), "s_one", 0, 0, 5));
    expect(
      moved.slides[0]?.rows[0]?.columns.map((column) => column.width),
    ).toEqual([11, 1]);
    expect(refused(moveColumnBoundary(moved, "s_one", 0, 0, 1)).kind).toBe(
      "invalid",
    );
    expect(refused(moveColumnBoundary(moved, "s_one", 0, 1, 1)).kind).toBe(
      "missing",
    );
  });
});

describe("block edits", () => {
  it("adds text, diagram and image blocks with new IDs where asked", () => {
    const ids = counterIds();
    let document: DeckDocument = sample();
    document = accepted(
      addBlock(
        document,
        "s_one",
        { row: 0, column: 0, index: 1 },
        textContent([
          { kind: "paragraph", lines: [[{ kind: "plain", text: "x" }]] },
        ]),
        ids,
      ),
    );
    document = accepted(
      addBlock(
        document,
        "s_two",
        { row: 0, column: 0, index: 0 },
        diagramContent("flowchart LR\n  A --> B\n"),
        ids,
      ),
    );
    document = accepted(
      addBlock(
        document,
        "s_one",
        { row: 0, column: 1, index: 1 },
        imageContent(evidence, "a".repeat(64)),
        ids,
      ),
    );
    expect(blocksOf(document, 0)).toEqual([
      [
        ["b_a", "b_t1", "b_b"],
        ["b_img", "b_t3"],
      ],
    ]);
    expect(blocksOf(document, 1)).toEqual([[["b_t2", "b_dia"]]]);
  });

  it("refuses an image block without an evidence record", () => {
    expect(
      refused(
        addBlock(
          sample(),
          "s_one",
          { row: 0, column: 0, index: 0 },
          imageContent("", "a".repeat(64)),
          counterIds(),
        ),
      ).kind,
    ).toBe("invalid");
  });

  it("holds 30 blocks on a slide and refuses the 31st", () => {
    const blocks = Array.from({ length: 29 }, (_, index) => text(`b_${index}`));
    const ids = counterIds();
    const full = accepted(
      addBlock(
        deck(slide("s_full", blocks)),
        "s_full",
        { row: 0, column: 0, index: 29 },
        textContent(),
        ids,
      ),
    );
    expect(
      refused(
        addBlock(
          full,
          "s_full",
          { row: 0, column: 0, index: 0 },
          textContent(),
          ids,
        ),
      ),
    ).toEqual({ kind: "limit", message: "A slide holds at most 30 blocks." });
  });

  it("deletes a block by its ID", () => {
    expect(blocksOf(accepted(deleteBlock(sample(), "b_a")), 0)).toEqual([
      [["b_b"], ["b_img"]],
    ]);
    expect(refused(deleteBlock(sample(), "b_gone")).kind).toBe("missing");
  });

  it("reorders a block within its column", () => {
    expect(
      blocksOf(
        accepted(moveBlock(sample(), "b_a", { row: 0, column: 0, index: 1 })),
        0,
      ),
    ).toEqual([[["b_b", "b_a"], ["b_img"]]]);
    expect(
      refused(moveBlock(sample(), "b_a", { row: 0, column: 0, index: 2 })).kind,
    ).toBe("invalid");
  });

  it("moves a block to another column and to another row, keeping its ID", () => {
    const toColumn = accepted(
      moveBlock(sample(), "b_a", { row: 0, column: 1, index: 0 }),
    );
    expect(blocksOf(toColumn, 0)).toEqual([[["b_b"], ["b_a", "b_img"]]]);
    const twoRows = accepted(addRow(sample(), "s_one", 1));
    const toRow = accepted(
      moveBlock(twoRows, "b_img", { row: 1, column: 0, index: 0 }),
    );
    expect(blocksOf(toRow, 0)).toEqual([[["b_a", "b_b"], []], [["b_img"]]]);
    expect(
      refused(moveBlock(sample(), "b_a", { row: 1, column: 0, index: 0 })).kind,
    ).toBe("missing");
  });

  it("sets a block's height share or makes it automatic", () => {
    expect(
      findBlock(accepted(setBlockHeight(sample(), "b_a", 3)), "b_a"),
    ).toEqual({ slide: 0, row: 0, column: 0, index: 0 });
    expect(
      accepted(setBlockHeight(sample(), "b_a", 3)).slides[0]?.rows[0]
        ?.columns[0]?.blocks[0]?.height,
    ).toBe(3);
    expect(refused(setBlockHeight(sample(), "b_a", 0)).kind).toBe("invalid");
  });

  it("sets a text block's content up to 5,000 characters and its size", () => {
    const words = (...lines: string[]): TextNode => ({
      kind: "paragraph",
      lines: lines.map((line) => [styled("plain", line)]),
    });
    const items = (count: number): TextNode => ({
      kind: "list",
      ordered: true,
      items: Array.from({ length: count }, () => ({
        marker: "1.",
        content: [styled("plain", "a")],
      })),
    });
    // A mark is a character like any other, and an item's marker counts.
    const filler = "€".repeat(deckLimits.textCharacters - 13);
    const content = [items(1), words("\t- **two**", filler)];
    const document = accepted(setTextContent(sample(), "b_a", content));
    expect(document.slides[0]?.rows[0]?.columns[0]?.blocks[0]?.text).toEqual({
      content,
      size: "normal",
    });
    expect(
      refused(
        setTextContent(sample(), "b_a", [
          items(1),
          words("\t- **two**", `${filler}x`),
        ]),
      ),
    ).toEqual({
      kind: "limit",
      message: "A text block holds at most 5,000 characters.",
    });
    // A list item is two parts with its text, and the list one more.
    const most = Math.floor((deckLimits.textParts - 1) / 2);
    expect(setTextContent(sample(), "b_a", [items(most)]).ok).toBe(true);
    expect(refused(setTextContent(sample(), "b_a", [items(most + 1)]))).toEqual(
      {
        kind: "limit",
        message:
          "A text block holds at most 2,000 lines, list items, table cells and runs of text.",
      },
    );
    for (const text of ["a\u0000", "a\rb", "a\ud800"])
      expect(
        refused(setTextContent(sample(), "b_a", [words(text)])),
        JSON.stringify(text),
      ).toEqual({
        kind: "invalid",
        message:
          "A text block cannot hold control characters other than tabs and line breaks.",
      });
    // A badge, a swatch and a part of a strip are short.
    const label = "€".repeat(deckLimits.itemText);
    const labels = (text: string): TextNode[][] => [
      [{ kind: "paragraph", lines: [[{ kind: "badge", text, color: "red" }]] }],
      [
        {
          kind: "list",
          ordered: false,
          items: [
            { marker: "", content: [{ kind: "swatch", text, color: "red" }] },
          ],
        },
      ],
      [{ kind: "strip", segments: [{ text, color: "red" }] }],
      [
        {
          kind: "table",
          header: false,
          widths: [1],
          rows: [[{ lines: [[{ kind: "badge", text, color: "red" }]] }]],
        },
      ],
    ];
    for (const each of labels(label))
      expect(setTextContent(sample(), "b_a", each).ok).toBe(true);
    for (const each of labels(`${label}x`))
      expect(refused(setTextContent(sample(), "b_a", each))).toEqual({
        kind: "limit",
        message:
          "A badge, a swatch or a part of a strip holds at most 200 characters.",
      });
    // A table is refused whole past its rows or its columns.
    const table = (rows: number, columns: number): TextNode => ({
      kind: "table",
      header: false,
      widths: Array.from({ length: columns }, () => 1),
      rows: Array.from({ length: rows }, () =>
        Array.from({ length: columns }, () => ({ lines: [] })),
      ),
    });
    const sized = (rows: number, columns: number) =>
      setTextContent(sample(), "b_a", [table(1, 1), table(rows, columns)]);
    expect(sized(40, 12).ok).toBe(true);
    expect(refused(sized(41, 12))).toEqual({
      kind: "limit",
      message: "A table holds at most 40 rows.",
    });
    expect(refused(sized(40, 13))).toEqual({
      kind: "limit",
      message: "A table holds at most 12 columns.",
    });
    expect(
      accepted(setTextSize(sample(), "b_a", "large")).slides[0]?.rows[0]
        ?.columns[0]?.blocks[0]?.text?.size,
    ).toBe("large");
    expect(refused(setTextContent(sample(), "b_img", content)).kind).toBe(
      "invalid",
    );
  });

  it("sets Mermaid text up to 64 KiB of UTF-8", () => {
    const mermaid =
      "€".repeat(deckLimits.mermaidBytes / 4) +
      "a".repeat(deckLimits.mermaidBytes / 4);
    expect(new TextEncoder().encode(mermaid).byteLength).toBe(
      deckLimits.mermaidBytes,
    );
    expect(
      accepted(setDiagramMermaid(sample(), "b_dia", mermaid)).slides[1]?.rows[0]
        ?.columns[0]?.blocks[0]?.diagram?.mermaid,
    ).toBe(mermaid);
    expect(
      refused(setDiagramMermaid(sample(), "b_dia", `${mermaid}a`)),
    ).toEqual({ kind: "limit", message: "Diagram text holds at most 64 KiB." });
    expect(refused(setDiagramMermaid(sample(), "b_a", "x")).kind).toBe(
      "invalid",
    );
  });

  it("places boxes by hand in whole drawing units, one entry per box in code point order, and arranges automatically", () => {
    const diagramOf = (document: DeckDocument) =>
      document.slides[1]?.rows[0]?.columns[0]?.blocks[0]?.diagram;
    const placed = accepted(placeBox(sample(), "b_dia", "b", 10.4, -3.6));
    const again = accepted(placeBox(placed, "b_dia", "a", 0, 0));
    const moved = accepted(placeBox(again, "b_dia", "b", 20, 5));
    expect(diagramOf(moved)?.positions).toEqual([
      { box: "a", x: 0, y: 0 },
      { box: "b", x: 20, y: 5 },
    ]);
    expect(diagramOf(placed)?.positions).toEqual([{ box: "b", x: 10, y: -4 }]);
    const changed = accepted(
      setDiagram(moved, "b_dia", "flowchart LR\n  a --> c", [
        { box: "c", x: 1, y: 2 },
        { box: "a", x: 3, y: 4 },
      ]),
    );
    expect(diagramOf(changed)).toMatchObject({
      mermaid: "flowchart LR\n  a --> c",
      positions: [
        { box: "a", x: 3, y: 4 },
        { box: "c", x: 1, y: 2 },
      ],
    });
    expect(
      diagramOf(accepted(arrangeAutomatically(moved, "b_dia")))?.positions,
    ).toEqual([]);
    expect(refused(placeBox(sample(), "b_dia", "has space", 0, 0)).kind).toBe(
      "invalid",
    );
    expect(refused(placeBox(sample(), "b_a", "a", 0, 0)).kind).toBe("invalid");
    expect(refused(arrangeAutomatically(sample(), "b_gone")).kind).toBe(
      "missing",
    );
    const many = Array.from(
      { length: deckLimits.positions + 1 },
      (_, index) => ({
        box: `n${index}`,
        x: index,
        y: 0,
      }),
    );
    expect(
      refused(setDiagram(sample(), "b_dia", "flowchart LR", many)).kind,
    ).toBe("limit");
  });

  it("sets a block's step from 0 to 20 and its dimming, and a flowchart's box and arrow steps and dimmed boxes, each name in one reveal", () => {
    const blockOf = (document: DeckDocument) =>
      document.slides[0]?.rows[0]?.columns[0]?.blocks[1];
    const stepped = accepted(setBlockStep(sample(), "b_b", 20));
    expect(blockOf(stepped)?.step).toBe(20);
    expect(blockOf(accepted(setBlockStep(stepped, "b_b", 0)))?.step).toBe(0);
    expect(refused(setBlockStep(sample(), "b_b", 21)).kind).toBe("limit");
    for (const bad of [-1, 1.5, Number.NaN])
      expect(refused(setBlockStep(sample(), "b_b", bad)).kind).toBe("invalid");
    expect(
      blockOf(accepted(setBlockDimmed(sample(), "b_b", true)))?.dimmed,
    ).toBe(true);

    const diagramOf = (document: DeckDocument) =>
      document.slides[1]?.rows[0]?.columns[0]?.blocks[0]?.diagram;
    const named = "flowchart LR\n  a e1@--> b\n  b e2@--> c";
    const first = accepted(
      setDiagramSteps(
        sample(),
        "b_dia",
        named,
        { boxes: ["b", "a"], arrows: ["e1"] },
        2,
      ),
    );
    expect(diagramOf(first)).toMatchObject({
      mermaid: named,
      reveals: [{ step: 2, boxes: ["a", "b"], arrows: ["e1"] }],
    });
    // A name moves to its new step; a reveal left empty goes; steps stay in
    // order.
    const second = accepted(
      setDiagramSteps(
        first,
        "b_dia",
        named,
        { boxes: ["b", "c"], arrows: [] },
        1,
      ),
    );
    expect(diagramOf(second)?.reveals).toEqual([
      { step: 1, boxes: ["b", "c"], arrows: [] },
      { step: 2, boxes: ["a"], arrows: ["e1"] },
    ]);
    const always = accepted(
      setDiagramSteps(
        second,
        "b_dia",
        named,
        { boxes: ["a"], arrows: ["e1"] },
        0,
      ),
    );
    expect(diagramOf(always)?.reveals).toEqual([
      { step: 1, boxes: ["b", "c"], arrows: [] },
    ]);
    expect(
      refused(
        setDiagramSteps(
          sample(),
          "b_dia",
          named,
          { boxes: [], arrows: [] },
          21,
        ),
      ).kind,
    ).toBe("limit");
    expect(
      refused(
        setDiagramSteps(sample(), "b_a", named, { boxes: [], arrows: [] }, 1),
      ).kind,
    ).toBe("invalid");

    const dimmed = accepted(
      setBoxesDimmed(sample(), "b_dia", ["c", "a"], true),
    );
    expect(diagramOf(dimmed)?.dimmed_boxes).toEqual(["a", "c"]);
    expect(
      diagramOf(accepted(setBoxesDimmed(dimmed, "b_dia", ["a", "b"], true)))
        ?.dimmed_boxes,
    ).toEqual(["a", "b", "c"]);
    expect(
      diagramOf(accepted(setBoxesDimmed(dimmed, "b_dia", ["a"], false)))
        ?.dimmed_boxes,
    ).toEqual(["c"]);
    const many = Array.from(
      { length: deckLimits.dimmedBoxes + 1 },
      (_, index) => `n${index}`,
    );
    expect(refused(setBoxesDimmed(sample(), "b_dia", many, true)).kind).toBe(
      "limit",
    );
  });

  it("changing an image's evidence record sets its file, clears its crop, covers and marks and keeps its words", () => {
    const other = "5b0c6f8e-2a41-4d7e-9f3a-0c1d2e3f4a52";
    const file = "b".repeat(64);
    const start = sample();
    const original = start.slides[0]?.rows[0]?.columns[1]?.blocks[0];
    if (original?.kind !== "image") throw new Error("missing image");
    const edited = accepted(setImageCrop(start, "b_img", null));
    expect(refused(setImageEvidence(edited, original, other, file)).kind).toBe(
      "invalid",
    );
    const document = accepted(setImageEvidence(start, original, other, file));
    expect(document.slides[0]?.rows[0]?.columns[1]?.blocks[0]?.image).toEqual({
      evidence_record_id: other,
      file_sha256: file,
      crop: null,
      covers: [],
      badge: { label: "1", color: "red" },
      alt: "alt",
      caption: "caption",
      marks: [],
    });
    expect(refused(setImageEvidence(start, original, " x", file)).kind).toBe(
      "invalid",
    );
    expect(
      refused(setImageEvidence(start, original, other, "B".repeat(64))).kind,
    ).toBe("invalid");
  });

  it("sets an image's crop with a positive size, or removes it", () => {
    const crop: Area = { x: -4, y: 0, w: 5, h: 6 };
    const image = (document: DeckDocument) =>
      document.slides[0]?.rows[0]?.columns[1]?.blocks[0]?.image;
    expect(
      image(accepted(setImageCrop(sample(), "b_img", crop)))?.crop,
    ).toEqual(crop);
    expect(
      image(accepted(setImageCrop(sample(), "b_img", null)))?.crop,
    ).toBeNull();
    expect(
      refused(setImageCrop(sample(), "b_img", { ...crop, w: 0 })).kind,
    ).toBe("invalid");
    expect(
      refused(setImageCrop(sample(), "b_img", { ...crop, x: 0.5 })).kind,
    ).toBe("invalid");
  });

  it("sets up to 50 covers on an image and refuses the 51st", () => {
    const covers = Array.from({ length: deckLimits.covers }, (_, index) => ({
      x: index,
      y: 0,
      w: 1,
      h: 1,
    }));
    expect(
      accepted(setImageCovers(sample(), "b_img", covers)).slides[0]?.rows[0]
        ?.columns[1]?.blocks[0]?.image?.covers,
    ).toHaveLength(50);
    expect(
      refused(
        setImageCovers(sample(), "b_img", [...covers, covers[0] as Area]),
      ),
    ).toEqual({ kind: "limit", message: "An image holds at most 50 covers." });
  });

  it("sets alt text, a caption and a badge within their lengths", () => {
    const body = (document: DeckDocument) =>
      document.slides[0]?.rows[0]?.columns[1]?.blocks[0]?.image;
    expect(
      body(accepted(setImageAlt(sample(), "b_img", "a".repeat(500))))?.alt,
    ).toHaveLength(500);
    expect(refused(setImageAlt(sample(), "b_img", "a".repeat(501))).kind).toBe(
      "limit",
    );
    expect(
      body(accepted(setImageCaption(sample(), "b_img", "c".repeat(300))))
        ?.caption,
    ).toHaveLength(300);
    expect(
      refused(setImageCaption(sample(), "b_img", "c".repeat(301))).kind,
    ).toBe("limit");
    expect(
      body(
        accepted(
          setImageBadge(sample(), "b_img", {
            label: "x".repeat(16),
            color: "navy",
          }),
        ),
      )?.badge,
    ).toEqual({ label: "x".repeat(16), color: "navy" });
    expect(
      body(accepted(setImageBadge(sample(), "b_img", null)))?.badge,
    ).toBeNull();
    expect(
      refused(setImageBadge(sample(), "b_img", { label: "", color: "red" }))
        .kind,
    ).toBe("invalid");
    expect(
      refused(
        setImageBadge(sample(), "b_img", {
          label: "x".repeat(17),
          color: "red",
        }),
      ).kind,
    ).toBe("limit");
  });

  it("joins badge typing into one step only while the badge color stays", () => {
    expect(
      setImageBadge(sample(), "b_img", { label: "12", color: "red" }),
    ).toMatchObject({ field: "block:b_img:badge" });
    expect(
      setImageBadge(sample(), "b_img", { label: "1", color: "blue" }),
    ).toMatchObject({ field: null });
  });
});

describe("whole-document admission", () => {
  it("refuses an edit that would take the canonical document past 4 MiB", () => {
    const notes = "€".repeat(deckLimits.notes);
    let document: DeckDocument = deck(
      ...Array.from({ length: deckLimits.slides }, (_, index) => ({
        ...slide(`s_${index}`, [text(`b_${index}_0`), text(`b_${index}_1`)]),
        notes,
      })),
    );
    expectServerAccepts(document);
    const content = plainContent("€".repeat(deckLimits.textCharacters));
    let last: DeckDocument = document;
    let refusal = null;
    for (
      let index = 0;
      index < deckLimits.slides * 2 && refusal === null;
      index += 1
    ) {
      const result = setTextContent(
        document,
        `b_${Math.floor(index / 2)}_${index % 2}`,
        content,
      );
      if (result.ok) document = result.document;
      else refusal = result.refusal;
      last = document;
    }
    expect(refusal).toEqual({
      kind: "limit",
      message: "A deck holds at most 4 MiB.",
    });
    expect(
      new TextEncoder().encode(JSON.stringify(last)).byteLength,
    ).toBeLessThanOrEqual(deckLimits.documentBytes);
    expectServerAccepts(last);
  });

  it("refuses a document the server's structure check refuses", () => {
    expect(admitDocument(deck(slide("s_a"), slide("s_a")))).toEqual({
      kind: "invalid",
      message: "The deck would not be valid at slides[1].slide_id.",
    });
    expect(admitDocument(emptyDeck())).toBeNull();
  });

  it("checks a deck title as a line of at most 200 characters", () => {
    expect(checkDeckTitle("t".repeat(200))).toBeNull();
    expect(checkDeckTitle("t".repeat(201))?.kind).toBe("limit");
    expect(checkDeckTitle("a\tb")?.kind).toBe("invalid");
  });

  it("leaves its input document unchanged", () => {
    const input = sample();
    const before = JSON.stringify(input);
    accepted(moveBlock(input, "b_a", { row: 0, column: 1, index: 0 }));
    accepted(setColumnWidths(input, "s_one", 0, [3, 9]));
    accepted(copySlide(input, "s_two", counterIds()));
    expect(JSON.stringify(input)).toBe(before);
  });
});
