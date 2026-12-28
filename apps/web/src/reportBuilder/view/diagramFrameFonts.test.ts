import { afterEach, describe, expect, it } from "vitest";

import { deckFontBytes } from "./diagramFrameFonts";

// An element as the build writes it into the frame's document.
const deckFontBlock = (path: string, text: string) =>
  `<script type="application/octet-stream" data-deck-font="${path}">${text}</script>`;
// A file's text as the build writes it: gzip, then lowercase hex digits.
async function held(bytes: Uint8Array<ArrayBuffer>): Promise<string> {
  const body = new Response(bytes).body;
  if (!body) throw new Error("no body");
  const packed = new Uint8Array(
    await new Response(
      body.pipeThrough(new CompressionStream("gzip")),
    ).arrayBuffer(),
  );
  return [...packed].map((byte) => byte.toString(16).padStart(2, "0")).join("");
}

afterEach(() => {
  document.head.replaceChildren();
});

describe("diagram frame fonts", () => {
  it("hands the frame's script the bytes of each font file the build wrote into the document, once each, and names a file the document does not hold", async () => {
    // Every byte value, so nothing is lost between the build and the frame.
    const all = Uint8Array.from({ length: 256 }, (_, index) => index);
    const other = Uint8Array.from([0, 255, 1, 254]);
    const texts = [await held(all), await held(other)];
    // The text holds digits and the letters a to f only, so it spells none
    // of the words a browser file may not hold.
    for (const text of texts) expect(text).toMatch(/^[0-9a-f]+$/u);
    document.head.innerHTML = [
      deckFontBlock("noto-emoji/NotoEmoji-wght.ttf", texts[0] ?? ""),
      deckFontBlock("adobe-notdef/AND-Regular.otf", texts[1] ?? ""),
      // Text that is not hex digits, an odd count of them, and hex digits
      // that are no gzip stream.
      deckFontBlock("liberation/Base64.ttf", "AAEC/w=="),
      deckFontBlock("liberation/Odd.ttf", "1f8"),
      deckFontBlock("liberation/Plain.ttf", "00ff01fe"),
    ].join("\n");
    // The blocks are data to the browser: never a script it runs.
    const blocks = [...document.head.querySelectorAll("script")];
    expect(new Set(blocks.map((block) => block.type))).toEqual(
      new Set(["application/octet-stream"]),
    );
    expect(
      new Uint8Array(
        await deckFontBytes(document, "adobe-notdef/AND-Regular.otf"),
      ),
    ).toEqual(other);
    expect(
      new Uint8Array(
        await deckFontBytes(document, "noto-emoji/NotoEmoji-wght.ttf"),
      ),
    ).toEqual(all);
    await expect(
      deckFontBytes(document, "liberation/Base64.ttf"),
    ).rejects.toThrow(
      "The frame's deck font file liberation/Base64.ttf is not hex digits",
    );
    await expect(deckFontBytes(document, "liberation/Odd.ttf")).rejects.toThrow(
      "The frame's deck font file liberation/Odd.ttf is not hex digits",
    );
    await expect(
      deckFontBytes(document, "liberation/Plain.ttf"),
    ).rejects.toThrow();
    // A file is read once: the document does not keep its text.
    expect(document.head.querySelectorAll("script")).toHaveLength(0);
    await expect(
      deckFontBytes(document, "noto-emoji/NotoEmoji-wght.ttf"),
    ).rejects.toThrow(
      "The frame holds no deck font file noto-emoji/NotoEmoji-wght.ttf",
    );
    await expect(
      deckFontBytes(document, "liberation/Other.ttf"),
    ).rejects.toThrow("The frame holds no deck font file liberation/Other.ttf");
  });
});
