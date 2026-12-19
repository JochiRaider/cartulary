// The deck's fonts. Faces are declared on the page, never in a slide's
// shadow root: Chromium does not load faces declared inside a shadow root
// (tracker §3.3). A host either has the Liberation fonts installed (the
// renderer, through its font configuration) or serves the files itself.

export const deckFontFamily = "Liberation Sans";
export const deckMonoFamily = "Liberation Mono";

export type DeckFontSource =
  | { readonly kind: "local" }
  | { readonly kind: "url"; readonly base: string };

// Each face's file, named in full so the font manifest's check can prove this
// module declares every Liberation file the manifest lists.
const faces = [
  [deckFontFamily, "LiberationSans-Regular.ttf", "", 400, "normal"],
  [deckFontFamily, "LiberationSans-Bold.ttf", "Bold", 700, "normal"],
  [deckFontFamily, "LiberationSans-Italic.ttf", "Italic", 400, "italic"],
  [
    deckFontFamily,
    "LiberationSans-BoldItalic.ttf",
    "Bold Italic",
    700,
    "italic",
  ],
  [deckMonoFamily, "LiberationMono-Regular.ttf", "", 400, "normal"],
  [deckMonoFamily, "LiberationMono-Bold.ttf", "Bold", 700, "normal"],
] as const;

export function deckFontFaceCSS(source: DeckFontSource): string {
  return faces
    .map(([family, file, face, weight, style]) => {
      // A local face goes by its full name, then its PostScript name.
      const full = face === "" ? family : `${family} ${face}`;
      const postScript = file.replace(/(?:-Regular)?\.ttf$/, "");
      const src =
        source.kind === "local"
          ? `local(${JSON.stringify(full)}), local(${JSON.stringify(postScript)})`
          : `url(${JSON.stringify(`${source.base}/${file}`)}) format("truetype")`;
      return `@font-face { font-family: ${JSON.stringify(family)}; src: ${src}; font-weight: ${weight}; font-style: ${style}; font-display: block; }`;
    })
    .join("\n");
}

const styleID = "cartulary-deck-fonts";

// Declares the faces on the page once and waits until every face has
// loaded, so text is measured and drawn with the deck font or not at all.
export async function installDeckFonts(
  document: Document,
  source: DeckFontSource,
): Promise<void> {
  if (!document.getElementById(styleID)) {
    const style = document.createElement("style");
    style.id = styleID;
    style.textContent = deckFontFaceCSS(source);
    document.head.appendChild(style);
  }
  const declared = [...document.fonts].filter((face) =>
    [deckFontFamily, deckMonoFamily].includes(
      face.family.replace(/^"|"$/g, ""),
    ),
  );
  if (declared.length !== faces.length) throw new Error("deck_fonts_missing");
  await Promise.all(declared.map((face) => face.load()));
  if (declared.some((face) => face.status !== "loaded"))
    throw new Error("deck_fonts_missing");
}
