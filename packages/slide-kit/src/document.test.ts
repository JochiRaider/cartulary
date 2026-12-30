import { readFile } from "node:fs/promises";

import { describe, expect, it } from "vitest";

import {
  badge,
  bold,
  bullets,
  cell,
  code,
  codeBlock,
  italic,
  paragraph,
  plain,
  strip,
  swatch,
  table,
} from "../test-support/text.ts";
import {
  codeLanguages,
  deckBlocks,
  deckLimits,
  readDeckDocument,
} from "./document.ts";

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
      `../../../contracts/report-composition/fixtures/${name}.v3.json`,
      import.meta.url,
    ),
    "utf8",
  );
}

// A one-slide deck with a single text block; tests change one member.
function textDeck() {
  return {
    schema_id: "cartulary.report_composition.v3",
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
                    text: {
                      content: [paragraph("Text")] as unknown[],
                      size: "normal",
                    },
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
      expect(checked.deck.schema_id).toBe("cartulary.report_composition.v3");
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

    // A text block's content (Tables 7-F1a to 7-F1j). Each refusal names the
    // member the saved-document check names for the same content.
    const text = "slides[0].rows[0].columns[0].blocks[0].text";
    const withContent = (content: unknown) =>
      changed((deck) => {
        const block = deck.slides[0]?.rows[0]?.columns[0]?.blocks[0];
        if (block) block.text.content = content as unknown[];
      });
    // Every node and inline item kind once.
    const every = () =>
      JSON.parse(
        JSON.stringify([
          paragraph(
            [bold("First"), plain(" step\twith a tab")],
            [italic("then"), code("*.log"), swatch("Compromised", "red")],
          ),
          codeBlock("rule beacon:\n\tevery 60 s", "kql"),
          {
            kind: "list",
            ordered: true,
            items: [
              {
                marker: "1.",
                content: [badge("A", "navy"), plain("Phishing")],
              },
              { marker: "12.", content: [] },
            ],
          },
          bullets("- **typed** marks stay characters"),
          strip(["2 Nov", "grey"]),
          table(
            [
              ["Host", "", "State"],
              [
                cell([code("WS207"), badge("KEY", "red")], "10.0.4.207"),
                "",
                cell([swatch("Compromised", "red")]),
              ],
            ],
            { header: true, widths: [30, 1, 100] },
          ),
        ]),
        // biome-ignore lint/suspicious/noExplicitAny: each case breaks one member of a valid tree.
      ) as any[];
    expect(readDeckDocument(withContent(every())).ok).toBe(true);
    expect(readDeckDocument(withContent([])).ok).toBe(true);
    expect(readDeckDocument(withContent([codeBlock("")])).ok).toBe(true);
    // A code block names one of the seven languages or none (REQ-RC-100a),
    // and the document read holds what it names.
    for (const language of [...codeLanguages, null]) {
      const read = readDeckDocument(withContent([codeBlock("x", language)]));
      if (!read.ok) throw new Error(`a code block in ${language} is refused`);
      expect(
        read.deck.slides[0]?.rows[0]?.columns[0]?.blocks[0]?.text?.content,
      ).toEqual([{ kind: "code", text: "x", language }]);
    }
    expect([...codeLanguages]).toEqual([
      "powershell",
      "shell",
      "kql",
      "spl",
      "log",
      "json",
      "sql",
    ]);
    const refusals: [
      name: string,
      // biome-ignore lint/suspicious/noExplicitAny: as above.
      change: (content: any[]) => unknown,
      field: string,
    ][] = [
      [
        "run with DEL",
        (c) => {
          c[0].lines[0][0].text = "one\u007f";
        },
        "content[0].lines[0][0].text",
      ],
      [
        "run with a line feed",
        (c) => {
          c[0].lines[0][0].text = "one\ntwo";
        },
        "content[0].lines[0][0].text",
      ],
      [
        "empty run",
        (c) => {
          c[0].lines[0][0].text = "";
        },
        "content[0].lines[0][0].text",
      ],
      [
        "run with a color",
        (c) => {
          c[0].lines[0][0].color = "red";
        },
        "content[0].lines[0][0].color",
      ],
      [
        "another inline kind",
        (c) => {
          c[0].lines[0][0].kind = "link";
        },
        "content[0].lines[0][0].kind",
      ],
      [
        "inline item without a kind",
        (c) => {
          delete c[0].lines[0][0].kind;
        },
        "content[0].lines[0][0].kind",
      ],
      [
        "inline item that is no object",
        (c) => {
          c[0].lines[0][0] = "First";
        },
        "content[0].lines[0][0]",
      ],
      [
        "swatch without a color",
        (c) => {
          delete c[0].lines[1][2].color;
        },
        "content[0].lines[1][2].color",
      ],
      [
        "swatch of another color",
        (c) => {
          c[0].lines[1][2].color = "green";
        },
        "content[0].lines[1][2].color",
      ],
      [
        "badge of 201 scalar values",
        (c) => {
          c[2].items[0].content[0].text = "\u{1f4dd}".repeat(201);
        },
        "content[2].items[0].content[0].text",
      ],
      [
        "empty badge",
        (c) => {
          c[2].items[0].content[0].text = "";
        },
        "content[2].items[0].content[0].text",
      ],
      [
        "another text node kind",
        (c) => {
          c[0].kind = "quote";
        },
        "content[0].kind",
      ],
      [
        "text node of another kind's members",
        (c) => {
          c[0].kind = "code";
        },
        "content[0].lines",
      ],
      [
        "text node without a kind",
        (c) => {
          delete c[0].kind;
        },
        "content[0].kind",
      ],
      [
        "text node that is no object",
        (c) => {
          c[0] = "First step";
        },
        "content[0]",
      ],
      ["content that is no array", () => "First step", "content"],
      [
        "paragraph without a line",
        (c) => {
          c[0].lines = [];
        },
        "content[0].lines",
      ],
      [
        "empty line",
        (c) => {
          c[0].lines[1] = [];
        },
        "content[0].lines[1]",
      ],
      [
        "line that is no array",
        (c) => {
          c[0].lines[1] = "then";
        },
        "content[0].lines[1]",
      ],
      [
        "code text with a carriage return",
        (c) => {
          c[1].text = "one\r\ntwo";
        },
        "content[1].text",
      ],
      [
        "code block without a language",
        (c) => {
          delete c[1].language;
        },
        "content[1].language",
      ],
      [
        "code block in another language",
        (c) => {
          c[1].language = "python";
        },
        "content[1].language",
      ],
      [
        "code language in another letter case",
        (c) => {
          c[1].language = "KQL";
        },
        "content[1].language",
      ],
      [
        "empty code language",
        (c) => {
          c[1].language = "";
        },
        "content[1].language",
      ],
      [
        "code language that is no string",
        (c) => {
          c[1].language = 1;
        },
        "content[1].language",
      ],
      [
        "list without an item",
        (c) => {
          c[2].items = [];
        },
        "content[2].items",
      ],
      [
        "ordered that is no boolean",
        (c) => {
          c[2].ordered = "yes";
        },
        "content[2].ordered",
      ],
      [
        "numbered item without a marker",
        (c) => {
          c[2].items[0].marker = "";
        },
        "content[2].items[0].marker",
      ],
      [
        "marker of 17 scalar values",
        (c) => {
          c[2].items[1].marker = `${"1".repeat(16)}.`;
        },
        "content[2].items[1].marker",
      ],
      [
        "marker with a line feed",
        (c) => {
          c[2].items[1].marker = "1\n.";
        },
        "content[2].items[1].marker",
      ],
      [
        "bulleted item with a marker",
        (c) => {
          c[3].items[0].marker = "-";
        },
        "content[3].items[0].marker",
      ],
      [
        "list item content that is no array",
        (c) => {
          c[3].items[0].content = null;
        },
        "content[3].items[0].content",
      ],
      [
        "strip without a segment",
        (c) => {
          c[4].segments = [];
        },
        "content[4].segments",
      ],
      [
        "empty segment",
        (c) => {
          c[4].segments[0].text = "";
        },
        "content[4].segments[0].text",
      ],
      [
        "segment of another color",
        (c) => {
          c[4].segments[0].color = "green";
        },
        "content[4].segments[0].color",
      ],
      [
        "header that is no boolean",
        (c) => {
          c[5].header = "yes";
        },
        "content[5].header",
      ],
      [
        "table without a column",
        (c) => {
          c[5].widths = [];
        },
        "content[5].widths",
      ],
      [
        "widths that is no array",
        (c) => {
          c[5].widths = 3;
        },
        "content[5].widths",
      ],
      [
        "column width 0",
        (c) => {
          c[5].widths[1] = 0;
        },
        "content[5].widths[1]",
      ],
      [
        "column width 101",
        (c) => {
          c[5].widths[1] = 101;
        },
        "content[5].widths[1]",
      ],
      [
        "column width as text",
        (c) => {
          c[5].widths[1] = "30";
        },
        "content[5].widths[1]",
      ],
      [
        "table without a row",
        (c) => {
          c[5].rows = [];
        },
        "content[5].rows",
      ],
      [
        "row that is no array",
        (c) => {
          c[5].rows[1] = {};
        },
        "content[5].rows[1]",
      ],
      [
        "row of fewer cells than columns",
        (c) => {
          c[5].rows[1].pop();
        },
        "content[5].rows[1]",
      ],
      [
        "row of more cells than columns",
        (c) => {
          c[5].rows[0].push({ lines: [] });
        },
        "content[5].rows[0]",
      ],
      [
        "cell that is no object",
        (c) => {
          c[5].rows[1][0] = "WS207";
        },
        "content[5].rows[1][0]",
      ],
      [
        "cell lines that is no array",
        (c) => {
          c[5].rows[1][0].lines = null;
        },
        "content[5].rows[1][0].lines",
      ],
      [
        "empty line in a cell",
        (c) => {
          c[5].rows[1][0].lines[1] = [];
        },
        "content[5].rows[1][0].lines[1]",
      ],
      [
        "text node in a cell",
        (c) => {
          c[5].rows[1][0].lines[0][0] = paragraph();
        },
        "content[5].rows[1][0].lines[0][0].kind",
      ],
      [
        "cell badge of another color",
        (c) => {
          c[5].rows[1][0].lines[0][1].color = "green";
        },
        "content[5].rows[1][0].lines[0][1].color",
      ],
      [
        "table without its rows",
        (c) => {
          delete c[5].rows;
        },
        "content[5].rows",
      ],
      [
        "cell with another member",
        (c) => {
          c[5].rows[1][0].span = 2;
        },
        "content[5].rows[1][0].span",
      ],
    ];
    for (const [name, change, field] of refusals) {
      const content = every();
      expect(failure(withContent(change(content) ?? content)), name).toEqual({
        code: "composition_schema_invalid",
        field: `${text}.${field}`,
        limit: null,
      });
    }
    // 5,000 scalar values over every text and marker, then 2,000 parts.
    const filled = (characters: number) => [
      {
        kind: "list",
        ordered: true,
        items: [{ marker: "12.", content: [badge("ab", "red")] }],
      },
      codeBlock("\u{1f4dd}\n"),
      strip(["abc", "grey"]),
      table([[cell([plain("\u00e9"), swatch("ab", "red")])]]),
      paragraph("a".repeat(characters - 13)),
    ];
    const most = deckLimits.textCharacters;
    expect(readDeckDocument(withContent(filled(most))).ok).toBe(true);
    expect(failure(withContent(filled(most + 1)))).toEqual({
      code: "composition_limit_exceeded",
      field: `${text}.content`,
      limit: most,
    });
    // A list is one part and each item another; a paragraph is one part,
    // its line a second and the line's run a third. A table is one, each of
    // its two rows and six cells another, and the line and its run two more.
    const parted = (parts: number) => [
      bullets(...Array.from({ length: parts - 15 }, () => "")),
      paragraph("a"),
      table([
        ["a", "", ""],
        ["", "", ""],
      ]),
    ];
    expect(readDeckDocument(withContent(parted(deckLimits.textParts))).ok).toBe(
      true,
    );
    expect(failure(withContent(parted(deckLimits.textParts + 1)))).toEqual({
      code: "composition_limit_exceeded",
      field: `${text}.content`,
      limit: deckLimits.textParts,
    });
    // A table's own bounds name the member that is past its bound.
    const sized = (rows: number, columns: number) =>
      table(
        Array.from({ length: rows }, () =>
          Array.from({ length: columns }, () => ""),
        ),
      );
    expect(readDeckDocument(withContent([sized(40, 12)])).ok).toBe(true);
    expect(failure(withContent([sized(1, 1), sized(41, 12)]))).toEqual({
      code: "composition_limit_exceeded",
      field: `${text}.content[1].rows`,
      limit: 40,
    });
    expect(failure(withContent([sized(1, 1), sized(40, 13)]))).toEqual({
      code: "composition_limit_exceeded",
      field: `${text}.content[1].widths`,
      limit: 12,
    });
    // Both bounds passed: the characters are named.
    expect(
      failure(
        withContent([
          bullets(...Array.from({ length: deckLimits.textParts }, () => "abc")),
        ]),
      ).limit,
    ).toBe(most);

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
