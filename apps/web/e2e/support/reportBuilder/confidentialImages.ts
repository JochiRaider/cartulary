import assert from "node:assert/strict";
import { crc32 } from "node:zlib";
import sharp from "sharp";
import type { Rect } from "./expectations";
import { pdfRGBImages } from "./pdfImages";

// Separate from the frozen incident files. Both formats contain a real EXIF
// thumbnail of the *uncropped* image. The location field is independently
// identifiable even if a writer discards the rest of the EXIF directory.
export const artist = "Confidential-Artist-8351";
export const location = "Confidential-Location-2497";

function exif(thumbnail: Buffer) {
  // TIFF offsets are relative to the byte-order marker. IFD0 contains
  // Artist and GPSInfo, the GPS IFD contains GPSAreaInformation and IFD1
  // holds a JPEG thumbnail (Compression, JPEGInterchangeFormat and Length).
  const author = Buffer.from(artist + "\0");
  const area = Buffer.from("ASCII\0\0\0" + location);
  const directorySize = (entries: number) => 2 + 12 * entries + 4;
  const main = 8;
  const gps = main + directorySize(2);
  const preview = gps + directorySize(1);
  const authorOffset = preview + directorySize(3);
  const areaOffset = authorOffset + author.length + (author.length % 2);
  const imageOffset = areaOffset + area.length + (area.length % 2);
  const header = Buffer.alloc(imageOffset);
  header.write("II");
  header.writeUInt16LE(42, 2);
  header.writeUInt32LE(main, 4);
  function directory(
    at: number,
    entries: [number, number, number, number][],
    next = 0,
  ) {
    at = header.writeUInt16LE(entries.length, at);
    for (const [tag, type, count, value] of entries) {
      at = header.writeUInt16LE(tag, at);
      at = header.writeUInt16LE(type, at);
      at = header.writeUInt32LE(count, at);
      at = header.writeUInt32LE(value, at);
    }
    header.writeUInt32LE(next, at);
  }
  directory(
    main,
    [
      [0x013b, 2, author.length, authorOffset],
      [0x8825, 4, 1, gps],
    ],
    preview,
  );
  directory(gps, [[0x001c, 7, area.length, areaOffset]]);
  directory(preview, [
    [0x0103, 3, 1, 6],
    [0x0201, 4, 1, imageOffset],
    [0x0202, 4, 1, thumbnail.length],
  ]);
  author.copy(header, authorOffset);
  area.copy(header, areaOffset);
  return Buffer.concat([header, thumbnail]);
}

function withExif(format: "png" | "jpeg", bytes: Buffer, tiff: Buffer) {
  if (format === "jpeg") {
    const app = Buffer.from("\xff\xe1\0\0Exif\0\0", "latin1");
    app.writeUInt16BE(tiff.length + app.length - 2, 2);
    return Buffer.concat([bytes.subarray(0, 2), app, tiff, bytes.subarray(2)]);
  }
  // PNG eXIf immediately follows the signature and IHDR.
  const chunk = Buffer.alloc(tiff.length + 12);
  chunk.writeUInt32BE(tiff.length);
  chunk.write("eXIf", 4);
  tiff.copy(chunk, 8);
  chunk.writeUInt32BE(crc32(chunk.subarray(4, -4)), chunk.length - 4);
  return Buffer.concat([bytes.subarray(0, 33), chunk, bytes.subarray(33)]);
}

export interface ConfidentialImage {
  format: "png" | "jpeg";
  source: Buffer;
  thumbnail: Buffer;
  crop: Rect;
  cover: Rect;
  background: number;
}

export async function confidentialImage(
  format: "png" | "jpeg",
): Promise<ConfidentialImage> {
  // Aligned, flat regions avoid JPEG ringing. The discarded border, secret
  // and retained pixels each have a different value in both images.
  const width = format === "png" ? 160 : 192;
  const background = format === "png" ? 224 : 192;
  const raw = { width, height: 128, channels: 3 as const };
  const pixels = Buffer.alloc(width * raw.height * 3, 48);
  const crop = { x: 16, y: 16, w: width - 32, h: 96 };
  const cover = { x: 48, y: 32, w: 64, h: 48 };
  for (const [rect, grey] of [
    [crop, background],
    [cover, 96],
  ] as const) {
    for (let y = rect.y; y < rect.y + rect.h; y++) {
      const start = 3 * (width * y + rect.x);
      pixels.fill(grey, start, start + 3 * rect.w);
    }
  }
  const image = sharp(pixels, { raw });
  const thumbnail = await image.clone().resize(40).jpeg().toBuffer();
  const encoded = format === "png" ? image.png() : image.jpeg({ quality: 100 });
  const source = withExif(format, await encoded.toBuffer(), exif(thumbnail));
  const metadata = await sharp(source).metadata();
  assert(metadata.exif, "Missing source EXIF");
  assert(metadata.exif.includes(artist) && metadata.exif.includes(location));
  assert(metadata.exif.includes(thumbnail), "Missing source thumbnail");
  return { format, source, thumbnail, crop, cover, background };
}

export function croppedCover({ crop, cover }: ConfidentialImage) {
  return { ...cover, x: cover.x - crop.x, y: cover.y - crop.y };
}

// Only the two cropped, opaque rasters belong in this export. Checking the
// underlying samples also rejects a PDF that merely paints over a secret.
export async function assertConfidentialExport(
  pdf: Buffer,
  sources: ConfidentialImage[],
) {
  const images = await pdfRGBImages(pdf, {
    markers: [artist, location],
    files: sources.flatMap((image) => [image.source, image.thumbnail]),
  });
  assert.equal(images.length, sources.length, "Unexpected PDF image inventory");
  for (const source of sources) {
    const { w, h } = source.crop;
    const image = images.find((i) => i.width === w && i.height === h);
    assert(image, "Missing cropped " + source.format);
    const cover = croppedCover(source);
    for (let y = 0; y < h; y++) {
      for (let x = 0; x < w; x++) {
        const hidden =
          x >= cover.x &&
          x < cover.x + cover.w &&
          y >= cover.y &&
          y < cover.y + cover.h;
        const expected = hidden ? 0 : source.background;
        for (let c = 0; c < 3; c++) {
          if (image.rgb[3 * (y * w + x) + c] !== expected)
            throw new Error(
              "Unexpected " + source.format + " pixel at " + x + "," + y,
            );
        }
      }
    }
  }
}
