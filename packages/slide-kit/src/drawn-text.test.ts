import { describe, expect, it } from "vitest";

import { drawnText } from "./drawn-text.ts";

describe("slide kit drawn text", () => {
  it("leaves out every variation selector and keeps every other character, joiners and line ends among them", () => {
    // Every character Unicode gives the property Variation_Selector: the
    // four Mongolian ones, the sixteen of the first block and the 240 of
    // the supplement.
    const selectors = [
      0x180b,
      0x180c,
      0x180d,
      0x180f,
      ...Array.from({ length: 16 }, (_, index) => 0xfe00 + index),
      ...Array.from({ length: 240 }, (_, index) => 0xe0100 + index),
    ].map((point) => String.fromCodePoint(point));
    expect(selectors).toHaveLength(260);
    for (const selector of selectors)
      expect(drawnText(`a${selector}b`)).toBe("ab");
    expect(drawnText(`\u26a0\ufe0f next \u2139\ufe0e \u6f22\u{e0100}`)).toBe(
      "\u26a0 next \u2139 \u6f22",
    );
    // A keycap keeps its digit and its combining mark.
    expect(drawnText("1\ufe0f\u20e3")).toBe("1\u20e3");
    // What stands beside the selectors' blocks, and what joins or shapes
    // text, is drawn as typed.
    const kept = [
      "plain text, 123",
      "a\nb\r\nc\td",
      "\ufdff\ufe10\ufe20\u{e00ff}\u{e01f0}",
      "\u{1f468}\u200d\u{1f469}\u200d\u{1f467}",
      "\u{1f44d}\u{1f3fd} \u{1f1e9}\u{1f1ea}",
      "a\u200cb\u00adc\u200bd\u2060e",
      "\u180a\u180e\u1810",
      "e\u0301 \u0633\u0644\u0627\u0645",
      "<b>&amp;</b> {{ x }}",
      "",
    ];
    for (const text of kept) expect(drawnText(text)).toBe(text);
  });
});
