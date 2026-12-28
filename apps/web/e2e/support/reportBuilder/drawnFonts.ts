// Which font files Chromium drew text from. The browser a test runs in holds
// fonts of its machine that the reporting runtime does not, so a glyph that
// shows on the page says nothing about where it came from: the answer is
// read from the browser's own account of each element's text.

import type { Locator, Page } from "@playwright/test";

/** An element's own text and the font files that drew it. */
export interface DrawnText {
  /** The element's local name. */
  readonly element: string;
  /** The text of the element's own text nodes. */
  readonly text: string;
  /** Whether the element is part of a diagram. */
  readonly diagram: boolean;
  /** Glyphs drawn from each file the page declared, by PostScript name. */
  readonly fonts: Readonly<Record<string, number>>;
  /** Fonts of the machine the browser runs on that drew any of the text. */
  readonly machineFonts: readonly string[];
}

/**
 * Every element of a drawn slide that holds text of its own, in document
 * order, with the fonts that drew that text. `slide` is the slide's host or
 * an element inside it.
 */
export async function drawnTexts(
  page: Page,
  slide: Locator,
): Promise<DrawnText[]> {
  const holders = await slide.evaluate((element) => {
    const ownText = (holder: Element) =>
      [...holder.childNodes]
        .filter((node) => node.nodeType === Node.TEXT_NODE)
        .map((node) => node.nodeValue ?? "")
        .join("");
    const found = [
      ...(element.shadowRoot ?? element).querySelectorAll("*"),
    ].filter(
      (holder) => holder.localName !== "style" && ownText(holder).trim() !== "",
    );
    (
      globalThis as unknown as { drawnTextHolders: Element[] }
    ).drawnTextHolders = found;
    return found.map((holder) => ({
      element: holder.localName,
      text: ownText(holder),
      diagram: holder.closest(".diagram") !== null,
    }));
  });
  const session = await page.context().newCDPSession(page);
  try {
    await session.send("DOM.enable");
    await session.send("CSS.enable");
    await session.send("DOM.getDocument", { depth: 0 });
    const drawn: DrawnText[] = [];
    for (const [index, holder] of holders.entries()) {
      const { result } = await session.send("Runtime.evaluate", {
        expression: `globalThis.drawnTextHolders[${index}]`,
      });
      if (result.objectId === undefined)
        throw new Error(`No element holds the text ${holder.text}`);
      const { nodeId } = await session.send("DOM.requestNode", {
        objectId: result.objectId,
      });
      const { fonts } = await session.send("CSS.getPlatformFontsForNode", {
        nodeId,
      });
      drawn.push({
        ...holder,
        fonts: Object.fromEntries(
          fonts
            .filter((font) => font.isCustomFont)
            .map((font) => [font.postScriptName, font.glyphCount]),
        ),
        machineFonts: fonts
          .filter((font) => !font.isCustomFont)
          .map((font) => font.postScriptName),
      });
    }
    return drawn;
  } finally {
    await session.detach();
    await page.evaluate(() => {
      Reflect.deleteProperty(globalThis, "drawnTextHolders");
    });
  }
}

/** The glyphs drawn from each font file over several elements' text. */
export function glyphsByFont(
  texts: readonly DrawnText[],
): Record<string, number> {
  const total: Record<string, number> = {};
  for (const text of texts)
    for (const [font, glyphs] of Object.entries(text.fonts))
      total[font] = (total[font] ?? 0) + glyphs;
  return total;
}
