import type { Locator } from "@playwright/test";

import {
  badge,
  bold,
  cell,
  code,
  type DeckDocument,
  deckSchemaId,
  italic,
  oneRowSlide,
  plain,
  swatch,
  table,
  textBlock,
} from "./decks";

const most = { rows: 40, columns: 12 };

/** The characters of a cell of the largest table a deck may hold. */
export const cellOf = (row: number, column: number) => `r${row}c${column}`;

const largest = table(
  Array.from({ length: most.rows }, (_, row) =>
    Array.from({ length: most.columns }, (_, column) =>
      cellOf(row + 1, column + 1),
    ),
  ),
  { widths: Array.from({ length: most.columns }, () => 8) },
);

/** Letters that no space parts, wider than any column but the widest. */
export const unbroken = "abcdefgh".repeat(8);

const sized = (
  blockId: string,
  content: ReturnType<typeof table>,
  size: "small" | "normal" | "large",
) => {
  const block = textBlock(blockId, content);
  return {
    ...block,
    text: block.text === null ? null : { ...block.text, size },
  };
};

export const partWidths = [1, 30, 100] as const;

// The narrowest column holds what takes one line there, and in the last row
// letters whose lines the slide's edge cuts.
const words = cell([
  plain("Plain, "),
  bold("bold"),
  plain(", "),
  italic("italic"),
  plain(" and "),
  code("whoami /all"),
]);
const everyCell = table(
  [
    ["H", cell("Host", "Name"), cell("Host", "Name")],
    ["", words, words],
    ["", unbroken, unbroken],
    ...[
      cell([badge("Compromised", "red")]),
      cell([swatch("Contained", "blue")]),
      cell(),
    ].map((held) => [held, held, held]),
    [unbroken, "Last", "Last"],
  ],
  { header: true, widths: partWidths },
);

const sizes = ["small", "normal", "large"] as const;

/**
 * Report Composition RC-FIX-133: the largest table a deck may hold, and in
 * each text size a table whose columns are as unlike as they may be and whose
 * cells hold each thing a cell may hold.
 */
export function tableDeck(): DeckDocument {
  return {
    schema_id: deckSchemaId,
    slides: [
      oneRowSlide("s_largest", "Every host", [
        { width: 12, blocks: [sized("b_largest", largest, "small")] },
      ]),
      ...sizes.map((size) =>
        oneRowSlide(`s_${size}`, `Text size ${size}`, [
          { width: 12, blocks: [sized(`b_${size}`, everyCell, size)] },
        ]),
      ),
    ],
  };
}

/** How the tables of a slide are laid out, in parts of the table's width. */
export const columnParts = (slide: Locator): Promise<number[][]> =>
  slide.locator("table").evaluateAll((tables) =>
    tables.map((each) => {
      const cells = [...(each.querySelector("tr")?.children ?? [])].map(
        (cell) => cell.getBoundingClientRect().width,
      );
      const all = cells.reduce((total, width) => total + width, 0);
      return cells.map((width) => width / all);
    }),
  );

/** How many rows of a slide's table stand whole on the slide's body. */
export const rowsOnSlide = (slide: Locator): Promise<number> =>
  slide.evaluate((root) => {
    const end = root.querySelector(".body")?.getBoundingClientRect().bottom;
    return [...root.querySelectorAll("tr")].filter(
      (row) => row.getBoundingClientRect().bottom <= (end ?? 0),
    ).length;
  });

/**
 * The pixels that the cells of a drawn slide put outside themselves: each
 * cell's text is shown while the cells beside, above and below it hold none,
 * and compared with the slide without any cell's text.
 */
export async function pixelsOutsideCells(slide: Locator): Promise<number> {
  const { default: sharp } = await import("sharp");
  const picture = async () =>
    sharp(await slide.screenshot({ scale: "css", animations: "disabled" }))
      .ensureAlpha()
      .raw()
      .toBuffer({ resolveWithObject: true });
  /** Shows the text of every other cell of every other row. */
  const show = (turn: number | null) =>
    slide.evaluate((root, shown) => {
      const from = root.getBoundingClientRect();
      const boxes: [number, number, number, number][] = [];
      for (const [row, line] of [...root.querySelectorAll("tr")].entries())
        for (const [column, cell] of [...line.children].entries()) {
          const own = (row % 2) * 2 + (column % 2) === shown;
          const text = cell.firstElementChild as HTMLElement;
          text.style.visibility = own ? "visible" : "hidden";
          const box = cell.getBoundingClientRect();
          if (own)
            boxes.push([
              Math.floor(box.left - from.left),
              Math.floor(box.top - from.top),
              Math.ceil(box.right - from.left),
              Math.ceil(box.bottom - from.top),
            ]);
        }
      return boxes;
    }, turn);
  await show(null);
  const empty = await picture();
  const { width } = empty.info;
  let outside = 0;
  let inside = 0;
  for (const turn of [0, 1, 2, 3]) {
    const boxes = await show(turn);
    const drawn = await picture();
    for (let at = 0; at < drawn.data.length; at += 4) {
      if (
        [0, 1, 2].every(
          (part) => drawn.data[at + part] === empty.data[at + part],
        )
      )
        continue;
      const x = (at / 4) % width;
      const y = Math.floor(at / 4 / width);
      if (
        boxes.some(
          ([left, top, right, bottom]) =>
            x >= left && x < right && y >= top && y < bottom,
        )
      )
        inside += 1;
      else outside += 1;
    }
  }
  await slide.evaluate((root) => {
    for (const text of root.querySelectorAll<HTMLElement>("td > *, th > *"))
      text.style.removeProperty("visibility");
  });
  if (inside === 0) throw new Error("The slide's cells draw nothing");
  return outside;
}
