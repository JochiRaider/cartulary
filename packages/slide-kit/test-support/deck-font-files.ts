// The deck's vendored font files for a test page of the kit: the page
// declares the faces from the fonts directory, as the builder's page does,
// and each request for a file is answered from the repository's copy.
import { readFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

export const deckFontBase = "/fonts";

const fontsDirectory = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "../../../apps/web/public/assets/fonts",
);

export async function deckFontAsset(
  pathname: string,
): Promise<{ type: string; body: Buffer } | null> {
  const file = /^\/fonts\/([a-z0-9-]+\/[A-Za-z0-9-]+\.(ttf|otf))$/.exec(
    pathname,
  );
  if (!file?.[1]) return null;
  return {
    type: `font/${file[2]}`,
    //cartulary:reads apps/web/public/assets/fonts
    body: await readFile(path.join(fontsDirectory, file[1])),
  };
}
