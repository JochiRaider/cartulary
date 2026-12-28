import {
  bold,
  bullets,
  code,
  type DeckDocument,
  deckSchemaId,
  diagramBlock,
  italic,
  oneRowSlide,
  textBlock,
} from "./decks";

// A check mark, an arrow, a flag, a fire and an information sign: one from
// each of the four files beyond Liberation, the last two from one.
export const symbols = "\u2713 \u21d2 \u2691 \u{1f525} \u2139";

const list = bullets(
  symbols,
  [bold(symbols)],
  [italic(symbols)],
  [code(symbols)],
  // A Han character and an Arabic letter: no deck file draws either.
  "\u6f22 \u0633",
  // A warning sign as an emoji picker writes it, and as typed plainly.
  "\u26a0\ufe0f next",
  "\u26a0 next",
);

const map = [
  "flowchart LR",
  '  A["\u26a0\ufe0f Alert \u2713"] -->|"\u2139 seen"| B["\u6f22 \u21d2 Note"]',
].join("\n");

/**
 * A deck of one slide, `s_symbols`: text of every style and a flowchart
 * that hold symbols, emoji, a warning sign written with a variation
 * selector, and characters no deck font holds.
 */
export function symbolsDeck(): DeckDocument {
  return {
    schema_id: deckSchemaId,
    slides: [
      oneRowSlide("s_symbols", "Symbols print as they are drawn", [
        { width: 6, blocks: [textBlock("b_symbols", list)] },
        { width: 6, blocks: [diagramBlock("b_map", map)] },
      ]),
    ],
  };
}
