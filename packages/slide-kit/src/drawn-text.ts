// Deck text as it is drawn (Report Composition §8). A variation selector, a
// character with the Unicode property Variation_Selector, asks for one of
// several forms of the character before it, such as a plain form or a
// picture. The deck's fonts hold one form of a character, so a selector
// changes nothing an export prints; a browser that honours it would take
// another form from a font of the machine it runs on, which the export does
// not have. The stored text keeps every selector; none is drawn.
const variationSelectors = /\p{Variation_Selector}/gu;

export function drawnText(text: string): string {
  return text.replace(variationSelectors, "");
}
