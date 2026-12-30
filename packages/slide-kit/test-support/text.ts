// Text block content for tests, built as the tree a deck stores (Report
// Composition Tables 7-F1a to 7-F1j). Nothing here reads a mark out of
// text: a string is a line or an item of plain characters.

import type {
  CodeLanguage,
  Color,
  InlineItem,
  TableCell,
  TextNode,
} from "../src/document.ts";

export const plain = (text: string): InlineItem => ({ kind: "plain", text });
export const bold = (text: string): InlineItem => ({ kind: "bold", text });
export const italic = (text: string): InlineItem => ({ kind: "italic", text });
export const code = (text: string): InlineItem => ({ kind: "code", text });
export const badge = (text: string, color: Color): InlineItem => ({
  kind: "badge",
  text,
  color,
});
export const swatch = (text: string, color: Color): InlineItem => ({
  kind: "swatch",
  text,
  color,
});

type Line = string | readonly InlineItem[];
const items = (line: Line): InlineItem[] =>
  typeof line === "string" ? (line === "" ? [] : [plain(line)]) : [...line];

/** One paragraph of the given lines. */
export const paragraph = (...lines: readonly Line[]): TextNode => ({
  kind: "paragraph",
  lines: lines.map(items),
});

/** One bulleted list of the given items. */
export const bullets = (...entries: readonly Line[]): TextNode => ({
  kind: "list",
  ordered: false,
  items: entries.map((entry) => ({ marker: "", content: items(entry) })),
});

/** One numbered list that counts from `first`. */
export const numbered = (
  first: number,
  ...entries: readonly Line[]
): TextNode => ({
  kind: "list",
  ordered: true,
  items: entries.map((entry, index) => ({
    marker: `${first + index}.`,
    content: items(entry),
  })),
});

/** A code block, in one color unless a language is named. */
export const codeBlock = (
  text: string,
  language: CodeLanguage | null = null,
): TextNode => ({ kind: "code", text, language });

/** A table cell of the given lines; "" is an empty cell. */
export const cell = (...lines: readonly Line[]): TableCell => ({
  lines: lines.map(items).filter((line) => line.length > 0),
});

/** A table of the given rows, its columns as wide as each other unless
 * `widths` says otherwise. A string is a cell of one line. */
export const table = (
  rows: readonly (readonly (string | TableCell)[])[],
  {
    header = false,
    widths = (rows[0] ?? []).map(() => 1),
  }: { header?: boolean; widths?: readonly number[] } = {},
): TextNode => ({
  kind: "table",
  header,
  widths,
  rows: rows.map((row) =>
    row.map((held) => (typeof held === "string" ? cell(held) : held)),
  ),
});

export const strip = (
  ...segments: readonly (readonly [text: string, color: Color])[]
): TextNode => ({
  kind: "strip",
  segments: segments.map(([text, color]) => ({ text, color })),
});
