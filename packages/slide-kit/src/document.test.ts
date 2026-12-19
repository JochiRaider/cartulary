import { readFile } from "node:fs/promises";

import { describe, expect, it } from "vitest";

import { deckBlocks, readDeckDocument } from "./document.ts";

const decks = [
  "before-after",
  "full-map",
  "key-step",
  "overlap",
  "sequence",
  "text-only",
] as const;

async function fixture(name: string): Promise<string> {
  return readFile(
    new URL(
      //cartulary:reads contracts/report-composition/fixtures
      `../../../contracts/report-composition/fixtures/${name}.v2.json`,
      import.meta.url,
    ),
    "utf8",
  );
}

// A one-slide deck with a single text block; tests change one member.
function textDeck() {
  return {
    schema_id: "cartulary.report_composition.v2",
    slides: [
      {
        slide_id: "s_one",
        title: "One",
        notes: "",
        rows: [
          {
            height: null,
            columns: [
              {
                width: 12,
                blocks: [
                  {
                    block_id: "b_one",
                    kind: "text",
                    step: 0,
                    dimmed: false,
                    height: null,
                    sources: [],
                    text: { markdown: "Text", size: "normal" },
                    diagram: null,
                    image: null,
                  },
                ],
              },
            ],
          },
        ],
      },
    ],
  };
}

const failure = (text: string) => {
  const checked = readDeckDocument(text);
  if (checked.ok) throw new Error("the document was accepted");
  return checked.details;
};

describe("slide kit deck document check", () => {
  it("accepts the six shared decks with every block in reading order", async () => {
    for (const name of decks) {
      const checked = readDeckDocument(await fixture(name));
      if (!checked.ok)
        throw new Error(
          `${name}: ${checked.details.code} ${checked.details.field}`,
        );
      expect(checked.deck.schema_id).toBe("cartulary.report_composition.v2");
      expect(checked.deck.slides.length).toBeGreaterThan(0);
      for (const slide of checked.deck.slides)
        expect(deckBlocks(slide).length).toBeGreaterThan(0);
    }
    const checked = readDeckDocument(await fixture("text-only"));
    if (!checked.ok) throw new Error("text-only refused");
    const slide = checked.deck.slides[0];
    if (!slide) throw new Error("missing slide");
    expect(deckBlocks(slide).map((block) => block.block_id)).toEqual([
      "b_changed",
      "b_next",
    ]);
  });

  it("refuses open and incomplete objects, duplicate ids, limits and non-canonical JSON like the saved-document check", () => {
    expect(readDeckDocument(JSON.stringify(textDeck())).ok).toBe(true);
    const changed = (
      change: (deck: ReturnType<typeof textDeck>) => unknown,
    ) => {
      const deck = textDeck();
      return JSON.stringify(change(deck) ?? deck);
    };
    expect(failure(changed((deck) => ({ ...deck, extra: 1 })))).toEqual({
      code: "composition_schema_invalid",
      field: "extra",
      limit: null,
    });
    expect(
      failure(
        changed((deck) => {
          const slide: Record<string, unknown> = { ...deck.slides[0] };
          delete slide.title;
          return { ...deck, slides: [slide] };
        }),
      ),
    ).toEqual({
      code: "composition_schema_invalid",
      field: "slides[0].title",
      limit: null,
    });
    // An unknown member is reported before a missing one.
    expect(
      failure(
        changed((deck) => {
          const slide: Record<string, unknown> = { ...deck.slides[0], zz: 1 };
          delete slide.title;
          return { ...deck, slides: [slide] };
        }),
      ).field,
    ).toBe("slides[0].zz");
    expect(
      failure(
        changed((deck) => ({
          ...deck,
          schema_id: "cartulary.report_composition.v1",
        })),
      ),
    ).toEqual({
      code: "composition_schema_invalid",
      field: "schema_id",
      limit: null,
    });
    expect(
      failure(
        changed((deck) => {
          const block = deck.slides[0]?.rows[0]?.columns[0]?.blocks[0];
          if (block) Object.assign(block, { kind: "diagram" });
        }),
      ),
    ).toEqual({
      code: "composition_schema_invalid",
      field: "slides[0].rows[0].columns[0].blocks[0].text",
      limit: null,
    });
    expect(
      failure(
        changed((deck) => {
          const column = deck.slides[0]?.rows[0]?.columns[0];
          const block = column?.blocks[0];
          if (column && block) column.blocks.push({ ...block });
        }),
      ),
    ).toEqual({
      code: "composition_duplicate_id",
      field: "slides[0].rows[0].columns[0].blocks[1].block_id",
      limit: null,
    });
    expect(
      failure(
        changed((deck) => {
          const block = deck.slides[0]?.rows[0]?.columns[0]?.blocks[0];
          if (block) block.step = 21;
        }),
      ),
    ).toEqual({
      code: "composition_limit_exceeded",
      field: "slides[0].rows[0].columns[0].blocks[0].step",
      limit: 20,
    });
    const slides = changed((deck) => {
      const slide = deck.slides[0];
      if (!slide) return deck;
      return {
        ...deck,
        slides: Array.from({ length: 121 }, (_, index) => ({
          ...slide,
          slide_id: `s_${index}`,
          rows: slide.rows.map((row) => ({
            ...row,
            columns: row.columns.map((column) => ({
              ...column,
              blocks: column.blocks.map((block) => ({
                ...block,
                block_id: `b_${index}`,
              })),
            })),
          })),
        })),
      };
    });
    expect(failure(slides)).toMatchObject({
      code: "composition_limit_exceeded",
      limit: 120,
    });
    const canonical = JSON.stringify(textDeck());
    for (const text of [
      '{"schema_id":"a","schema_id":"b","slides":[]}',
      canonical.replace('"step":0', '"step":0.5'),
      canonical.replace('"step":0', '"step":1e0'),
      canonical.replace('"step":0', '"step":-0'),
      canonical.replace('"title":"One"', '"title":"\\ud800"'),
      `${canonical} x`,
    ])
      expect(failure(text)).toEqual({
        code: "composition_schema_invalid",
        field: "",
        limit: null,
      });
    expect(
      failure(
        JSON.stringify({ ...textDeck(), pad: "x".repeat(4 * 1024 * 1024) }),
      ),
    ).toEqual({
      code: "composition_limit_exceeded",
      field: "",
      limit: 4 * 1024 * 1024,
    });
  });
});
