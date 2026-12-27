// The deck icon list (Report Composition REQ-RC-119, Table 9-C): the names a
// flowchart box may give in its `icon` member, written as `deck:` and the
// name, and the glyph each is drawn with. The glyphs are data in this
// package, the same in the builder's diagram frame and in the renderer, so
// drawing an icon takes nothing from an address, a font or another file.

import {
  type DeckIconName,
  type DeckIconShape,
  deckIconGlyphs,
  deckIconGroups,
} from "./deck-icon-glyphs.ts";

export {
  type DeckIconName,
  type DeckIconShape,
  deckIconGlyphs,
  deckIconGroups,
};

export const deckIconNames: readonly DeckIconName[] = deckIconGroups.flatMap(
  (group) => [...group.names],
);

// The prefix every listed icon is written with, and the name Mermaid knows
// the list's pack by.
export const deckIconPrefix = "deck";

const listed: ReadonlySet<string> = new Set(deckIconNames);

// What a box's `icon` member holds for a listed icon.
export const deckIconText = (name: DeckIconName) => `${deckIconPrefix}:${name}`;

// The listed icon an `icon` member names, as Mermaid's flowchart database
// holds the member; null for anything else, a name of another pack included.
export function deckIconOf(written: unknown): DeckIconName | null {
  if (typeof written !== "string") return null;
  const name = written.startsWith(`${deckIconPrefix}:`)
    ? written.slice(deckIconPrefix.length + 1)
    : null;
  return name !== null && listed.has(name) ? (name as DeckIconName) : null;
}

// Each glyph is drawn on this square, as strokes of the box's line color.
export const deckIconGrid = 24;
export const deckIconStroke = Object.freeze({
  fill: "none",
  stroke: "currentColor",
  "stroke-linecap": "round",
  "stroke-linejoin": "round",
  "stroke-width": "2",
});

const attributes = (values: Readonly<Record<string, string>>) =>
  Object.entries(values)
    .map(([name, value]) => ` ${name}="${value}"`)
    .join("");

const glyphBody = (shapes: readonly DeckIconShape[]) =>
  `<g${attributes(deckIconStroke)}>${shapes
    .map(([tag, values]) => `<${tag}${attributes(values)}/>`)
    .join("")}</g>`;

// The list as the icon pack Mermaid draws from: inline data, with no loader.
export function deckIconPack(): {
  readonly name: string;
  readonly icons: unknown;
} {
  return {
    name: deckIconPrefix,
    icons: {
      prefix: deckIconPrefix,
      width: deckIconGrid,
      height: deckIconGrid,
      icons: Object.fromEntries(
        deckIconNames.map((name) => [
          name,
          { body: glyphBody(deckIconGlyphs[name]) },
        ]),
      ),
    },
  };
}
