// The deck colors: ink draws lines, borders and badges; tint fills a
// swatch or a box, and text on a tint is slide text, white on navy. Slides
// and flowchart palette classes both draw with them, so they sit apart from
// either.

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
export const tint: Readonly<Record<Color, string>> = {
  red: "#ffd9d4",
  blue: "#d7e8ff",
  navy: ink.navy,
  grey: "#e4e4e7",
  dashed: paper,
};
