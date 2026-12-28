// The diagram frame fetches nothing, so its document holds each deck font
// file it draws with once, in an inert script element named by the file's
// path under the fonts directory:
//
//   <script type="application/octet-stream" data-deck-font="PATH">HEX</script>
//
// The text is the file compressed with gzip and written as lowercase hex
// digits. The web build's files are read as text for words no browser file
// may hold (contracts/otel/import_boundary.json), and hex digits spell none
// of them, where the letters of base64 spell any short word by chance.
// Compressed, the text is also shorter than base64 of the file.
//
// The build writes the elements (vite.config.ts); the frame's script reads
// each one once.

const deckFontBlockAttribute = "data-deck-font";
const hexPairs = /^(?:[0-9a-f]{2})+$/u;
// The value of a lowercase hex digit by its character code.
const digit = (code: number) => (code <= 57 ? code - 48 : code - 87);

// The bytes of the file at `path`. The element is removed once read, so the
// document does not keep the text beside the bytes.
export async function deckFontBytes(
  document: Document,
  path: string,
): Promise<ArrayBuffer> {
  const block = [
    ...document.querySelectorAll(`script[${deckFontBlockAttribute}]`),
  ].find((element) => element.getAttribute(deckFontBlockAttribute) === path);
  if (!block) throw new Error(`The frame holds no deck font file ${path}`);
  const text = block.textContent ?? "";
  block.remove();
  if (!hexPairs.test(text))
    throw new Error(`The frame's deck font file ${path} is not hex digits`);
  const packed = new Uint8Array(text.length / 2);
  for (let index = 0; index < packed.length; index += 1)
    packed[index] =
      (digit(text.charCodeAt(2 * index)) << 4) |
      digit(text.charCodeAt(2 * index + 1));
  const body = new Response(packed).body;
  if (!body) throw new Error(`The frame cannot read deck font file ${path}`);
  return new Response(
    body.pipeThrough(new DecompressionStream("gzip")),
  ).arrayBuffer();
}
