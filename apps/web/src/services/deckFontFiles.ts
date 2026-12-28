/** Answers with the bytes of one deck font file, named by its path. */
export type DeckFontFileReader = (path: string) => Promise<ArrayBuffer>;

/**
 * A reader of the deck's vendored font files as the web build serves them
 * under base. Each file is requested once however often it is read, and its
 * bytes, or its failure, are the answer for the reader's life: the builder
 * page declares its own faces from them and sends the same bytes to each
 * diagram frame it opens, so no file is downloaded twice.
 */
export function createDeckFontFileReader(base: string): DeckFontFileReader {
  const read = new Map<string, Promise<ArrayBuffer>>();
  return (path) => {
    let bytes = read.get(path);
    if (!bytes) {
      bytes = fetch(`${base}/${path}`, { credentials: "same-origin" }).then(
        (response) => {
          if (response.status !== 200)
            throw new Error(`Deck font file ${path}: ${response.status}`);
          return response.arrayBuffer();
        },
      );
      read.set(path, bytes);
    }
    return bytes;
  };
}
