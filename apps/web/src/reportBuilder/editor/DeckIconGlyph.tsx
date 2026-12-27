// A glyph of the deck icon list (Report Composition REQ-RC-119) as a box
// with that icon shows it, drawn from the slide kit's own glyph data. It is
// deck content, not an icon of the interface (Design §13.2), so it does not
// come from the icon registry. It stands beside the icon's name, which says
// what it is; the glyph itself is decoration.

import {
  type DeckIconName,
  deckIconGlyphs,
  deckIconGrid,
  deckIconStroke,
} from "@cartulary/slide-kit";
import { createElement } from "react";

// The kit names the stroke by SVG attribute; React takes the property names.
const stroke = Object.fromEntries(
  Object.entries(deckIconStroke).map(([attribute, value]) => [
    attribute.replace(/-([a-z])/g, (_, letter: string) => letter.toUpperCase()),
    value,
  ]),
);

export function DeckIconGlyph({ name }: { readonly name: DeckIconName }) {
  return (
    <svg
      {...stroke}
      aria-hidden="true"
      className="rb-deck-icon"
      viewBox={`0 0 ${deckIconGrid} ${deckIconGrid}`}
    >
      {deckIconGlyphs[name].map(([tag, attributes]) =>
        createElement(tag, {
          ...attributes,
          key: `${tag} ${Object.values(attributes).join(" ")}`,
        }),
      )}
    </svg>
  );
}
