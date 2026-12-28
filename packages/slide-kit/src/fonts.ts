// The deck's fonts. Faces are declared on the page, never in a slide's
// shadow root: Chromium does not load faces declared inside a shadow root
// (tracker §3.3). Every host draws from the same vendored files: the
// renderer finds them in its font set, the builder page reads each from the
// web build once, and the diagram frame, which fetches nothing, is sent the
// bytes the page read.

export const deckFontFamily = "Liberation Sans";
export const deckMonoFamily = "Liberation Mono";

export type DeckFontSource =
  // The files are installed: a face goes by its full and PostScript names.
  | { readonly kind: "local" }
  // The host holds the files or reads them: `file` answers with the bytes
  // of the one at `path`. It is asked for each file once, and only by a
  // page that has font faces to declare.
  | {
      readonly kind: "bytes";
      readonly file: (path: string) => ArrayBuffer | Promise<ArrayBuffer>;
    };

// One vendored file: its directory and name under the fonts directory, each
// name written in full so the font manifest's check can prove this module
// declares every file the manifest lists for the report deck, and the names
// an installed copy goes by.
interface FontFile {
  readonly directory: string;
  readonly file: string;
  readonly local: readonly [full: string, postScript: string];
  // The characters the file is used for, when not every one it holds.
  readonly range?: string;
}

const liberation = (
  file: string,
  full: string,
  postScript: string,
): FontFile => ({ directory: "liberation", file, local: [full, postScript] });

const sansRegular = liberation(
  "LiberationSans-Regular.ttf",
  "Liberation Sans",
  "LiberationSans",
);
const sansBold = liberation(
  "LiberationSans-Bold.ttf",
  "Liberation Sans Bold",
  "LiberationSans-Bold",
);
const sansItalic = liberation(
  "LiberationSans-Italic.ttf",
  "Liberation Sans Italic",
  "LiberationSans-Italic",
);
const sansBoldItalic = liberation(
  "LiberationSans-BoldItalic.ttf",
  "Liberation Sans Bold Italic",
  "LiberationSans-BoldItalic",
);
const monoRegular = liberation(
  "LiberationMono-Regular.ttf",
  "Liberation Mono",
  "LiberationMono",
);
const monoBold = liberation(
  "LiberationMono-Bold.ttf",
  "Liberation Mono Bold",
  "LiberationMono-Bold",
);

// What Liberation lacks, in the order a character is looked up: symbols,
// mathematics and arrows, more symbols, and emoji in one ink. The last file
// holds a crossed box for every character, so a character no other file
// holds is drawn the same in every host and never from a font of the
// machine the page runs on. Each file has one weight and no italic; text of
// every weight and style draws these glyphs as they are.
const beyondLiberation: readonly FontFile[] = [
  {
    directory: "noto-sans-symbols-2",
    file: "NotoSansSymbols2-Regular.ttf",
    local: ["Noto Sans Symbols 2 Regular", "NotoSansSymbols2-Regular"],
  },
  {
    directory: "noto-sans-math",
    file: "NotoSansMath-Regular.ttf",
    local: ["Noto Sans Math Regular", "NotoSansMath-Regular"],
    // The file holds Arabic letters as the bases of mathematical forms. It
    // cannot join them, so Arabic text is left to the crossed box, like
    // every other script the deck has no font for.
    range: "U+0-5FF, U+700-10FFFF",
  },
  {
    directory: "noto-sans-symbols",
    file: "NotoSansSymbols-Regular.ttf",
    local: ["Noto Sans Symbols Regular", "NotoSansSymbols-Regular"],
  },
  {
    directory: "noto-emoji",
    file: "NotoEmoji-wght.ttf",
    local: ["Noto Emoji Regular", "NotoEmoji-Regular"],
  },
  {
    directory: "adobe-notdef",
    file: "AND-Regular.otf",
    local: ["Adobe NotDef", "AND-Regular"],
  },
];

// One style of a family and the files a character of it is looked up in,
// first to last. Text in the mono family goes to Liberation Sans for what
// Liberation Mono lacks before it goes on.
interface FaceGroup {
  readonly family: string;
  readonly weight: 400 | 700;
  readonly style: "normal" | "italic";
  readonly files: readonly FontFile[];
}

const group = (
  family: string,
  weight: 400 | 700,
  style: "normal" | "italic",
  ...own: FontFile[]
): FaceGroup => ({
  family,
  weight,
  style,
  files: [...own, ...beyondLiberation],
});

const groups: readonly FaceGroup[] = [
  group(deckFontFamily, 400, "normal", sansRegular),
  group(deckFontFamily, 700, "normal", sansBold),
  group(deckFontFamily, 400, "italic", sansItalic),
  group(deckFontFamily, 700, "italic", sansBoldItalic),
  group(deckMonoFamily, 400, "normal", monoRegular, sansRegular),
  group(deckMonoFamily, 700, "normal", monoBold, sansBold),
];

const deckFamilies: readonly string[] = [deckFontFamily, deckMonoFamily];
const pathOf = (file: FontFile) => `${file.directory}/${file.file}`;

// The files the given families draw from, each once, as paths under the
// fonts directory: what a host that hands over bytes is asked for.
export function deckFontFiles(
  families: readonly string[] = deckFamilies,
): readonly string[] {
  return [
    ...new Set(
      groups
        .filter((entry) => families.includes(entry.family))
        .flatMap((entry) => entry.files.map(pathOf)),
    ),
  ];
}

// What each page's font set has been given, by the families asked for.
const installed = new WeakMap<object, Map<string, Promise<void>>>();

// Declares the faces of the given families on the page once and waits until
// every one has loaded, so text is measured and drawn with the deck's fonts
// or not at all. A page whose faces did not load keeps that answer.
export function installDeckFonts(
  document: Document,
  source: DeckFontSource,
  families: readonly string[] = deckFamilies,
): Promise<void> {
  const set: unknown = document.fonts;
  if (typeof set !== "object" || set === null)
    return Promise.reject(new Error("deck_fonts_missing"));
  const key = [...families].sort().join("\n");
  const byFamilies = installed.get(set) ?? new Map<string, Promise<void>>();
  installed.set(set, byFamilies);
  const existing = byFamilies.get(key);
  if (existing) return existing;
  const loading = declareAndLoad(document, source, families);
  byFamilies.set(key, loading);
  return loading;
}

async function declareAndLoad(
  document: Document,
  source: DeckFontSource,
  families: readonly string[],
): Promise<void> {
  try {
    const view = document.defaultView;
    if (!view || typeof view.FontFace !== "function")
      throw new Error("no font faces");
    // Every face of a file is made from the same bytes, never a copy.
    const bytes = new Map<string, ArrayBuffer>();
    if (source.kind === "bytes")
      await Promise.all(
        deckFontFiles(families).map(async (path) => {
          bytes.set(path, await source.file(path));
        }),
      );
    const sourceOf = (file: FontFile): string | ArrayBuffer => {
      if (source.kind === "local")
        return file.local
          .map((name) => `local(${JSON.stringify(name)})`)
          .join(", ");
      const held = bytes.get(pathOf(file));
      if (!held) throw new Error("no font file");
      return held;
    };
    const faces: FontFace[] = [];
    for (const entry of groups) {
      if (!families.includes(entry.family)) continue;
      // Of two faces of one style, the browser looks in the later one first.
      for (const file of [...entry.files].reverse()) {
        const face = new view.FontFace(entry.family, sourceOf(file), {
          weight: String(entry.weight),
          style: entry.style,
          display: "block",
          ...(file.range ? { unicodeRange: file.range } : {}),
        });
        document.fonts.add(face);
        faces.push(face);
      }
    }
    await Promise.all(faces.map((face) => face.load()));
  } catch {
    throw new Error("deck_fonts_missing");
  }
}
