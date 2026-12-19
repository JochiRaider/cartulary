// An evidence image in its stored pixel grid (Report Composition REQ-RC-126):
// the file's pixels as stored, with no orientation applied. Browsers apply a
// file's Exif orientation when they decode it, even when asked not to
// (Chromium treats createImageBitmap's imageOrientation "none" as
// "from-image"), so the builder takes the Exif data out of the file before it
// is decoded. Type and size come from the bytes, as the export reads them
// (internal/modules/reportcomposition/deckimage): PNG, baseline or progressive
// JPEG, and GIF, whose grid is its logical screen. The export draws a PNG's
// default image and ignores animation chunks, while a browser plays an
// animated PNG, so the builder takes those chunks out too.

export interface StoredImage {
  readonly type: "png" | "jpeg" | "gif";
  readonly width: number;
  readonly height: number;
  // 16 for a PNG whose header declares 16-bit samples, which decode at twice
  // the bytes a pixel (REQ-RC-123); the export reads every other image at 8.
  readonly sampleBits: 8 | 16;
  // A progressive JPEG's samples, summed over its components at their
  // sampling (ITU-T T.81 A.1.1): the export decodes one at four bytes a
  // sample (REQ-RC-123). Null for every other image.
  readonly progressiveSamples: number | null;
  // The file without its Exif data; every other byte as it was.
  readonly bytes: Uint8Array;
}

const pngSignature = [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a];
const ascii = (bytes: Uint8Array, from: number, to: number) =>
  String.fromCharCode(...bytes.subarray(from, to));
const join = (parts: readonly Uint8Array[]) => {
  const joined = new Uint8Array(
    parts.reduce((sum, part) => sum + part.length, 0),
  );
  let offset = 0;
  for (const part of parts) {
    joined.set(part, offset);
    offset += part.length;
  }
  return joined;
};

const droppedPNGChunks = new Set(["eXIf", "acTL", "fcTL", "fdAT"]);

function readPNG(bytes: Uint8Array, view: DataView): StoredImage | null {
  const parts = [bytes.subarray(0, 8)];
  let size: {
    width: number;
    height: number;
    sampleBits: 8 | 16;
  } | null = null;
  for (let offset = 8; offset + 12 <= bytes.length; ) {
    const end = offset + 12 + view.getUint32(offset);
    const type = ascii(bytes, offset + 4, offset + 8);
    if (end > bytes.length) return null;
    if (size === null) {
      if (type !== "IHDR" || end - offset !== 25) return null;
      size = {
        width: view.getUint32(offset + 8),
        height: view.getUint32(offset + 12),
        sampleBits: bytes[offset + 16] === 16 ? 16 : 8,
      };
    }
    // eXIf carries the orientation a browser would apply; acTL, fcTL and
    // fdAT make an animation a browser would play.
    if (!droppedPNGChunks.has(type)) parts.push(bytes.subarray(offset, end));
    if (type === "IEND")
      return (
        size && {
          type: "png",
          ...size,
          progressiveSamples: null,
          bytes: join(parts),
        }
      );
    offset = end;
  }
  return null;
}

function readJPEG(bytes: Uint8Array, view: DataView): StoredImage | null {
  const parts = [bytes.subarray(0, 2)];
  let size: {
    width: number;
    height: number;
    progressiveSamples: number | null;
  } | null = null;
  for (let offset = 2; offset + 4 <= bytes.length; ) {
    if (bytes[offset] !== 0xff) return null;
    const start = offset;
    while (bytes[offset + 1] === 0xff) offset += 1;
    const marker = bytes[offset + 1] ?? 0;
    // Markers without a length: TEM and the restart markers.
    if (marker === 0x01 || (marker >= 0xd0 && marker <= 0xd7)) {
      parts.push(bytes.subarray(start, offset + 2));
      offset += 2;
      continue;
    }
    if (marker === 0xd8 || marker === 0xd9 || offset + 4 > bytes.length)
      return null;
    const end = offset + 2 + view.getUint16(offset + 2);
    if (end > bytes.length || end < offset + 4) return null;
    // Start of scan: the rest is image data.
    if (marker === 0xda)
      return (
        size && {
          type: "jpeg",
          ...size,
          sampleBits: 8,
          bytes: join([...parts, bytes.subarray(start)]),
        }
      );
    const frame =
      marker >= 0xc0 && marker <= 0xcf && ![0xc4, 0xc8, 0xcc].includes(marker);
    if (frame) {
      // The export decodes baseline and progressive JPEG only.
      if (marker > 0xc2 || size !== null) return null;
      size = readJPEGFrame(bytes, view, offset, end, marker === 0xc2);
      if (size === null) return null;
    }
    const exif =
      marker === 0xe1 && ascii(bytes, offset + 4, offset + 10) === "Exif\0\0";
    if (!exif) parts.push(bytes.subarray(start, end));
    offset = end;
  }
  return null;
}

// A frame header: P, Y, X, Nf, then C, H<<4|V and Tq for each component. A
// component's samples are ceil(X*H/Hmax) * ceil(Y*V/Vmax), as the export
// counts them (internal/modules/reportcomposition/deckimage).
function readJPEGFrame(
  bytes: Uint8Array,
  view: DataView,
  offset: number,
  end: number,
  progressive: boolean,
) {
  const components = bytes[offset + 9] ?? 0;
  if (components < 1 || end !== offset + 10 + 3 * components) return null;
  const sampling = Array.from({ length: components }, (_, index) => {
    const value = bytes[offset + 11 + 3 * index] ?? 0;
    return { h: value >> 4, v: value & 0x0f };
  });
  if (sampling.some(({ h, v }) => h < 1 || v < 1)) return null;
  const height = view.getUint16(offset + 5);
  const width = view.getUint16(offset + 7);
  const hMax = Math.max(...sampling.map(({ h }) => h));
  const vMax = Math.max(...sampling.map(({ v }) => v));
  const samples = sampling.reduce(
    (sum, { h, v }) =>
      sum + Math.ceil((width * h) / hMax) * Math.ceil((height * v) / vMax),
    0,
  );
  return { width, height, progressiveSamples: progressive ? samples : null };
}

export function readStoredImage(bytes: Uint8Array): StoredImage | null {
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  let image: StoredImage | null = null;
  if (pngSignature.every((byte, index) => bytes[index] === byte))
    image = readPNG(bytes, view);
  else if (bytes[0] === 0xff && bytes[1] === 0xd8 && bytes[2] === 0xff)
    image = readJPEG(bytes, view);
  else if (
    bytes.length >= 13 &&
    ["GIF87a", "GIF89a"].includes(ascii(bytes, 0, 6))
  )
    image = {
      type: "gif",
      width: view.getUint16(6, true),
      height: view.getUint16(8, true),
      sampleBits: 8,
      progressiveSamples: null,
      bytes,
    };
  return image && image.width >= 1 && image.height >= 1 ? image : null;
}
