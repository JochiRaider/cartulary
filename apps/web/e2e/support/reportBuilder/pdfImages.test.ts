import { PDFDocument, PDFHexString, PDFName } from "pdf-lib";
import { beforeAll, expect, it } from "vitest";
import {
  artist,
  assertConfidentialExport,
  type ConfidentialImage,
  confidentialImage,
  croppedCover,
  location,
} from "./confidentialImages";

let source: ConfidentialImage;
beforeAll(async () => {
  source = await confidentialImage("png");
});

// Build the positive control independently of the product. Include a
// page resource and let pdf-lib put dictionaries in compressed objects.
async function candidate(mutate?: (pdf: PDFDocument, pixels: Buffer) => void) {
  const pdf = await PDFDocument.create();
  const { w, h } = source.crop;
  const pixels = Buffer.alloc(w * h * 3, source.background);
  const cover = croppedCover(source);
  for (let y = cover.y; y < cover.y + cover.h; y++) {
    const start = 3 * (y * w + cover.x);
    pixels.fill(0, start, start + cover.w * 3);
  }
  const page = pdf.addPage();
  mutate?.(pdf, pixels);
  const image = pdf.context.flateStream(pixels, {
    Type: "XObject",
    Subtype: "Image",
    ColorSpace: "DeviceRGB",
    Width: w,
    Height: h,
    BitsPerComponent: 8,
  });
  page.node.setXObject(PDFName.of("Covered"), pdf.context.register(image));
  page.node.addContentStream(
    pdf.context.register(pdf.context.flateStream("/Covered Do")),
  );
  return assertConfidentialExport(Buffer.from(await pdf.save()), [source]);
}

it("accepts only the expected crop with an opaque cover", async () => {
  await candidate();
  await expect(
    candidate((_, pixels) => {
      const { x, y } = croppedCover(source);
      pixels[3 * (y * source.crop.w + x)] = 96;
    }),
  ).rejects.toThrow(/Unexpected png pixel/);
  await expect(
    candidate((_, pixels) => {
      pixels[0] = 48;
    }),
  ).rejects.toThrow(/Unexpected png pixel/);
});

it("detects private text in compressed dictionaries and streams", async () => {
  await expect(
    candidate(({ context }) => {
      context.register(context.obj({ Author: PDFHexString.fromText(artist) }));
    }),
  ).rejects.toThrow(/Source metadata/);
  await expect(
    candidate(({ context }) => {
      context.register(context.flateStream(location));
    }),
  ).rejects.toThrow(/Source metadata/);
});

it("rejects extra images and unsupported stream encodings", async () => {
  await expect(
    candidate(({ context }) => {
      context.register(
        context.flateStream(Buffer.alloc(3), {
          Type: "XObject",
          Subtype: "Image",
          ColorSpace: "DeviceRGB",
          Width: 1,
          Height: 1,
          BitsPerComponent: 8,
        }),
      );
    }),
  ).rejects.toThrow(/image inventory/);
  await expect(
    candidate(({ context }) => {
      context.register(
        context.stream(Buffer.alloc(8), {
          Subtype: "Image",
          Filter: "DCTDecode",
        }),
      );
    }),
  ).rejects.toThrow(/Unsupported PDF stream encoding/);
  await expect(
    candidate(({ context }) => {
      context.register(context.flateStream("BI /W 1 /H 1 ID abc EI"));
    }),
  ).rejects.toThrow(/Inline PDF image/);
});

it("rejects hidden originals and thumbnails outside the page tree", async () => {
  for (const file of [source.source, source.thumbnail]) {
    await expect(
      candidate(({ context }) => {
        context.register(context.flateStream(file));
      }),
    ).rejects.toThrow(/Source file or thumbnail/);
  }
  await expect(
    candidate((pdf) => {
      pdf
        .getPage(0)
        .node.set(
          PDFName.of("Thumb"),
          pdf.context.register(pdf.context.stream("hidden")),
        );
    }),
  ).rejects.toThrow(/private PDF resource/);
  await expect(
    candidate(({ context }) => {
      context.register(context.flateStream("extra", { Type: "EmbeddedFile" }));
    }),
  ).rejects.toThrow(/private PDF resource/);
});

it("verifies both source formats carry metadata and an original thumbnail", async () => {
  for (const image of [source, await confidentialImage("jpeg")]) {
    expect(image.source.includes(image.thumbnail)).toBe(true);
    expect(image.source.includes(artist)).toBe(true);
    expect(image.source.includes(location)).toBe(true);
  }
});
