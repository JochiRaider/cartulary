import assert from "node:assert/strict";
import { inflateSync } from "node:zlib";
import {
  PDFArray,
  PDFDict,
  PDFDocument,
  PDFHexString,
  PDFName,
  PDFNumber,
  type PDFObject,
  PDFRawStream,
  PDFString,
} from "pdf-lib";

export interface EmbeddedImage {
  width: number;
  height: number;
  rgb: Buffer;
  encoded: Buffer;
}

const key = PDFName.of;

// The pinned renderer emits unfiltered or Flate streams. Refuse other
// encodings instead of silently excluding a possible source image.
function contents(stream: PDFRawStream) {
  const filter = stream.dict.lookup(key("Filter"));
  const raw = Buffer.from(stream.contents);
  if (!filter) return raw;
  assert(
    filter === key("FlateDecode") && !stream.dict.has(key("DecodeParms")),
    "Unsupported PDF stream encoding",
  );
  return inflateSync(raw, { maxOutputLength: 128 * 1024 * 1024 });
}

function rgbImage(stream: PDFRawStream, rgb: Buffer): EmbeddedImage {
  const d = stream.dict;
  const space = d.lookup(key("ColorSpace"));
  const components =
    space instanceof PDFArray && space.lookup(0) === key("ICCBased")
      ? space
          .lookup(1, PDFRawStream)
          .dict.lookup(key("N"), PDFNumber)
          .asNumber()
      : undefined;
  assert(
    space === key("DeviceRGB") || components === 3,
    "Unsupported PDF image colour space",
  );
  assert.equal(d.lookup(key("BitsPerComponent"), PDFNumber).asNumber(), 8);
  const width = d.lookup(key("Width"), PDFNumber).asNumber();
  const height = d.lookup(key("Height"), PDFNumber).asNumber();
  assert(
    width > 0 && height > 0 && rgb.length === width * height * 3,
    "Invalid PDF image data",
  );
  return { width, height, rgb, encoded: Buffer.from(stream.contents) };
}

export interface PrivateData {
  markers: readonly string[];
  files: readonly Buffer[];
}

// Walk direct values (including object-stream members) as well as physical
// stream data. Refs need no recursion: we visit every indirect object once,
// even when the page tree cannot reach it.
function disclosureCheck(privateData: PrivateData) {
  function scan(data: Buffer) {
    // Report a complete retained file before its constituent EXIF fields.
    for (const file of privateData.files)
      assert(!data.includes(file), "Source file or thumbnail in PDF");
    for (const marker of privateData.markers)
      assert(!data.includes(marker), "Source metadata in PDF");
  }
  function visit(object: PDFObject) {
    if (object instanceof PDFRawStream) visit(object.dict);
    else if (object instanceof PDFDict) {
      for (const [name, value] of object.entries()) {
        assert(
          ![
            "Thumb",
            "Metadata",
            "EmbeddedFiles",
            "EF",
            "AF",
            "Alternates",
            "SMask",
            "Mask",
          ].includes(name.decodeText()),
          "Unexpected private PDF resource " + name,
        );
        visit(name);
        visit(value);
      }
    } else if (object instanceof PDFArray) {
      for (const value of object.asArray()) visit(value);
    } else if (object instanceof PDFString || object instanceof PDFHexString) {
      scan(Buffer.from(object.asBytes()));
      scan(Buffer.from(object.decodeText()));
    } else if (object instanceof PDFName) {
      const name = object.decodeText();
      assert(
        !["EmbeddedFile", "Filespec", "FileAttachment", "Metadata"].includes(
          name,
        ),
        "Unexpected private PDF resource " + name,
      );
      scan(Buffer.from(name));
    }
  }
  return { scan, visit };
}

export async function pdfRGBImages(
  bytes: Uint8Array,
  privateData?: PrivateData,
) {
  const check = privateData && disclosureCheck(privateData);
  check?.scan(Buffer.from(bytes));
  const pdf = await PDFDocument.load(bytes, {
    updateMetadata: false,
    throwOnInvalidObject: true,
  });
  const images: EmbeddedImage[] = [];
  for (const [, object] of pdf.context.enumerateIndirectObjects()) {
    check?.visit(object);
    if (!(object instanceof PDFRawStream)) continue;
    const image = object.dict.lookup(key("Subtype")) === key("Image");
    if (!image && !check) continue;
    const data = contents(object);
    if (check) {
      check.scan(data);
      if (!image) {
        // This profile uses image XObjects. Inline images would evade
        // inventory, including in nested Form XObjects.
        assert(
          !/(?:^|\s)BI\s+\//u.test(data.toString("latin1")),
          "Inline PDF image",
        );
      }
    }
    if (!image) continue;
    // Ordinary transparent screenshots have a separate grayscale alpha
    // mask. Opaque confidentiality fixtures forbid all masks.
    if (!check && object.dict.lookup(key("ColorSpace")) === key("DeviceGray"))
      continue;
    images.push(rgbImage(object, data));
  }
  return images;
}
