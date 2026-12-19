// The deck colors a drawing editor gives flowchart boxes and arrows, as
// Mermaid classes. A class is a palette color when its classDef styles are
// exactly the ones below, whatever its name, so an analyst's own class of
// the same name is never taken for one.

import { ink, paper, slideText, tint } from "./colors.ts";
import { type Color, colors } from "./document.ts";

export type BoxColor = Color;
export const boxColors = colors;
export const arrowColors = ["red", "blue", "navy", "grey"] as const;
export type ArrowColor = (typeof arrowColors)[number];

// The dashed box is white with a dashed grey border; navy is filled with
// its ink and takes white text.
export function boxColorStyles(color: BoxColor): readonly string[] {
  return [
    `fill:${tint[color]}`,
    `stroke:${ink[color]}`,
    "stroke-width:2px",
    ...(color === "dashed" ? ["stroke-dasharray:4 3"] : []),
    `color:${color === "navy" ? paper : slideText}`,
  ];
}

// Mermaid draws an arrow's class styles on its path and colors the arrow
// head with the stroke; fill:none keeps the path unfilled.
export function arrowColorStyles(color: ArrowColor): readonly string[] {
  return [`stroke:${ink[color]}`, "fill:none"];
}

export type PaletteClass =
  | { readonly kind: "box"; readonly color: BoxColor }
  | { readonly kind: "arrow"; readonly color: ArrowColor };

const sameStyles = (a: readonly string[], b: readonly string[]) =>
  a.length === b.length && a.every((style, index) => style === b[index]);

// The palette color a class's Mermaid styles draw, or null.
export function paletteClass(styles: readonly string[]): PaletteClass | null {
  for (const color of boxColors)
    if (sameStyles(styles, boxColorStyles(color)))
      return { kind: "box", color };
  for (const color of arrowColors)
    if (sameStyles(styles, arrowColorStyles(color)))
      return { kind: "arrow", color };
  return null;
}

// The classDef statement text for a palette class.
export const paletteClassDef = (name: string, palette: PaletteClass) =>
  `classDef ${name} ${(
    palette.kind === "box"
      ? boxColorStyles(palette.color)
      : arrowColorStyles(palette.color)
  ).join(",")}`;
