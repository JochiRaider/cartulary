import { describe, expect, it } from "vitest";

import {
  deckFontFamily,
  deckFontFiles,
  deckMonoFamily,
  installDeckFonts,
} from "./fonts.ts";

// A page's font set as the kit uses it: each face is recorded as declared
// and loads unless the test says its file is missing.
interface Declared {
  family: string;
  source: string | ArrayBuffer;
  weight: string;
  style: string;
  display: string;
  range: string | undefined;
}

function page(
  missing: (source: string | ArrayBuffer) => boolean = () => false,
) {
  const declared: Declared[] = [];
  class Face {
    status = "unloaded";
    readonly source: string | ArrayBuffer;
    constructor(
      family: string,
      source: string | ArrayBuffer,
      descriptors: Record<string, string>,
    ) {
      this.source = source;
      declared.push({
        family,
        source,
        weight: descriptors.weight ?? "",
        style: descriptors.style ?? "",
        display: descriptors.display ?? "",
        range: descriptors.unicodeRange,
      });
    }
    async load() {
      if (missing(this.source)) {
        this.status = "error";
        throw new Error("no such font");
      }
      this.status = "loaded";
      return this;
    }
  }
  const added: unknown[] = [];
  const document = {
    defaultView: { FontFace: Face },
    fonts: { add: (face: unknown) => added.push(face) },
  } as unknown as Document;
  return { document, declared, added };
}

const beyond = [
  "noto-sans-symbols-2/NotoSansSymbols2-Regular.ttf",
  "noto-sans-math/NotoSansMath-Regular.ttf",
  "noto-sans-symbols/NotoSansSymbols-Regular.ttf",
  "noto-emoji/NotoEmoji-wght.ttf",
  "adobe-notdef/AND-Regular.otf",
];
// Each style of a family with the files a character is looked up in, first
// to last.
const styles: [string, string, string, string[]][] = [
  [deckFontFamily, "400", "normal", ["liberation/LiberationSans-Regular.ttf"]],
  [deckFontFamily, "700", "normal", ["liberation/LiberationSans-Bold.ttf"]],
  [deckFontFamily, "400", "italic", ["liberation/LiberationSans-Italic.ttf"]],
  [
    deckFontFamily,
    "700",
    "italic",
    ["liberation/LiberationSans-BoldItalic.ttf"],
  ],
  [
    deckMonoFamily,
    "400",
    "normal",
    [
      "liberation/LiberationMono-Regular.ttf",
      "liberation/LiberationSans-Regular.ttf",
    ],
  ],
  [
    deckMonoFamily,
    "700",
    "normal",
    [
      "liberation/LiberationMono-Bold.ttf",
      "liberation/LiberationSans-Bold.ttf",
    ],
  ],
];
const expected = styles.flatMap(([family, weight, style, own]) =>
  // A browser looks in the later of two faces of one style first, so the
  // file looked in first is declared last.
  [...own, ...beyond]
    .reverse()
    .map((file) => ({ family, weight, style, file })),
);

describe("slide kit deck fonts", () => {
  it("declares for each style of the two families Liberation and then the symbol, mathematics, emoji and box files, the file looked in first declared last, all with the style's own weight and slant", async () => {
    const { document, declared, added } = page();
    await installDeckFonts(document, { kind: "url", base: "/assets/fonts" });
    expect(
      declared.map(({ family, weight, style, source }) => ({
        family,
        weight,
        style,
        file: /^url\("\/assets\/fonts\/(.+)"\)$/.exec(String(source))?.[1],
      })),
    ).toEqual(expected);
    expect(added).toHaveLength(38);
    expect(new Set(declared.map((face) => face.display))).toEqual(
      new Set(["block"]),
    );
    // Only the mathematics file is kept from characters it holds: the Arabic
    // block, whose letters it cannot join.
    for (const face of declared)
      expect(face.range).toBe(
        String(face.source).includes("NotoSansMath")
          ? "U+0-5FF, U+700-10FFFF"
          : undefined,
      );
    expect(deckFontFiles()).toEqual([
      "liberation/LiberationSans-Regular.ttf",
      ...beyond,
      "liberation/LiberationSans-Bold.ttf",
      "liberation/LiberationSans-Italic.ttf",
      "liberation/LiberationSans-BoldItalic.ttf",
      "liberation/LiberationMono-Regular.ttf",
      "liberation/LiberationMono-Bold.ttf",
    ]);
  });

  it("names an installed file by its full and PostScript names, and takes a file a host hands over as bytes once for every style that draws from it", async () => {
    const local = page();
    await installDeckFonts(local.document, { kind: "local" });
    const sources = new Set(local.declared.map((face) => face.source));
    for (const names of [
      ["Liberation Sans", "LiberationSans"],
      ["Liberation Sans Bold", "LiberationSans-Bold"],
      ["Liberation Sans Italic", "LiberationSans-Italic"],
      ["Liberation Sans Bold Italic", "LiberationSans-BoldItalic"],
      ["Liberation Mono", "LiberationMono"],
      ["Liberation Mono Bold", "LiberationMono-Bold"],
      ["Noto Sans Symbols 2 Regular", "NotoSansSymbols2-Regular"],
      ["Noto Sans Math Regular", "NotoSansMath-Regular"],
      ["Noto Sans Symbols Regular", "NotoSansSymbols-Regular"],
      ["Noto Emoji Regular", "NotoEmoji-Regular"],
      ["Adobe NotDef", "AND-Regular"],
    ])
      expect(sources).toContain(`local("${names[0]}"), local("${names[1]}")`);
    expect(sources.size).toBe(11);

    // The diagram frame holds the sans family's files and nothing else.
    const handed = page();
    const asked: string[] = [];
    const held = new Map<string, ArrayBuffer>();
    await installDeckFonts(
      handed.document,
      {
        kind: "bytes",
        file: (path) => {
          asked.push(path);
          const bytes = new ArrayBuffer(asked.length);
          held.set(path, bytes);
          return bytes;
        },
      },
      [deckFontFamily],
    );
    expect([...asked].sort()).toEqual(
      [...deckFontFiles([deckFontFamily])].sort(),
    );
    expect(asked).toHaveLength(9);
    expect(handed.declared).toHaveLength(24);
    expect(handed.declared.map((face) => face.family)).toEqual(
      Array.from({ length: 24 }, () => deckFontFamily),
    );
    // Each style's faces are the same bytes of the file, not a copy.
    for (const path of beyond)
      expect(
        handed.declared.filter((face) => face.source === held.get(path)),
      ).toHaveLength(4);
  });

  it("answers deck_fonts_missing when one file does not load or the page has no font faces, and declares a page's faces once however often it is asked", async () => {
    const one = page((source) => String(source).includes("AND-Regular"));
    await expect(
      installDeckFonts(one.document, { kind: "local" }),
    ).rejects.toThrow("deck_fonts_missing");
    for (const document of [
      { defaultView: null, fonts: { add: () => undefined } },
      { defaultView: {}, fonts: { add: () => undefined } },
      { defaultView: page().document.defaultView },
      { defaultView: page().document.defaultView, fonts: [] },
    ])
      await expect(
        installDeckFonts(document as unknown as Document, { kind: "local" }),
      ).rejects.toThrow("deck_fonts_missing");
    await expect(
      installDeckFonts(page().document, {
        kind: "bytes",
        file: () => {
          throw new Error("no such file");
        },
      }),
    ).rejects.toThrow("deck_fonts_missing");

    const twice = page();
    const first = installDeckFonts(twice.document, { kind: "local" });
    expect(installDeckFonts(twice.document, { kind: "local" })).toBe(first);
    await first;
    await installDeckFonts(twice.document, { kind: "local" });
    expect(twice.added).toHaveLength(38);
  });
});
