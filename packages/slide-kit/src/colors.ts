// The deck colors: ink draws lines, borders and badges; tint fills a
// swatch or a box, and text on a tint is slide text, white on navy. Slides
// and flowchart palette classes both draw with them, so they sit apart from
// either.

import type { TokenKind } from "./code-readers.ts";
import type { Color } from "./document.ts";

export const ink: Readonly<Record<Color, string>> = {
  red: "#b3261e",
  blue: "#1d4f91",
  navy: "#0b2545",
  grey: "#52525b",
  dashed: "#6b7280",
};
export const paper = "#ffffff";
export const slideText = "#18181b";
// A code block and a code run are drawn on this fill, and a colored block
// draws each kind of token in its ink (REQ-RC-100a). An ink says what kind a
// token is and nothing about whether it is right: none is the deck's red.
// Each has a contrast of at least 4.5:1 on the fill, as slide text has.
export const codeFill = "#f0f4f8";
export const codeInk: Readonly<Record<TokenKind, string>> = {
  comment: "#606773",
  string: "#166534",
  constant: "#8a4b08",
  keyword: ink.blue,
  variable: "#6d28d9",
  command: "#0e6070",
};
// The lines between a table's cells (REQ-RC-100b): a contrast of at least
// 3:1 on the paper and on the grey tint the headings stand on, as a mark has.
export const tableLine = "#7f7f89";
export const tint: Readonly<Record<Color, string>> = {
  red: "#ffd9d4",
  blue: "#d7e8ff",
  navy: ink.navy,
  grey: "#e4e4e7",
  dashed: paper,
};
