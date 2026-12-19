import { describe, expect, it } from "vitest";

import { readStoredImage } from "./storedImage";

const bytes = (...parts: (number[] | string | Uint8Array)[]) =>
  Uint8Array.from(
    parts.flatMap((part) =>
      typeof part === "string"
        ? [...part].map((character) => character.charCodeAt(0))
        : [...part],
    ),
  );
const u32 = (value: number) => [
  value >>> 24,
  (value >>> 16) & 255,
  (value >>> 8) & 255,
  value & 255,
];
const u16 = (value: number) => [value >>> 8, value & 255];

const pngChunk = (type: string, data: number[]) =>
  bytes(u32(data.length), type, data, [0, 0, 0, 0]);
const png = (...chunks: Uint8Array[]) =>
  bytes([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a], ...chunks);
const ihdr = (width: number, height: number, sampleBits = 8) =>
  pngChunk("IHDR", [...u32(width), ...u32(height), sampleBits, 6, 0, 0, 0]);

const segment = (marker: number, data: number[] | Uint8Array) =>
  bytes([0xff, marker], u16(data.length + 2), data);
// A frame header with one component for each H<<4|V sampling byte.
const sof = (
  marker: number,
  width: number,
  height: number,
  sampling: number[] = [0x11],
) =>
  segment(marker, [
    8,
    ...u16(height),
    ...u16(width),
    sampling.length,
    ...sampling.flatMap((value, index) => [index + 1, value, 0]),
  ]);
const exif = segment(
  0xe1,
  bytes(
    "Exif\0\0",
    "MM\0*",
    [0, 0, 0, 8, 0, 1, 1, 0x12, 0, 3, 0, 0, 0, 1, 0, 6, 0, 0],
  ),
);
const xmp = segment(0xe1, bytes("http://ns.adobe.com/xap/1.0/\0<x/>"));
const jfif = segment(0xe0, bytes("JFIF\0", [1, 1, 0, 0, 1, 0, 1, 0, 0]));
const scan = bytes(
  segment(0xda, [1, 1, 0, 0, 63, 0]),
  [0x12, 0xff, 0x00, 0x34, 0xff, 0xd9],
);
const jpeg = (...segments: Uint8Array[]) =>
  bytes([0xff, 0xd8], ...segments, scan);

describe("stored image grid", () => {
  it("reads a PNG's grid and sample depth from its header and leaves out its eXIf and animation chunks only", () => {
    const kept = [
      ihdr(640, 480),
      pngChunk("tEXt", [0x61, 0, 0x62]),
      pngChunk("IDAT", [1, 2, 3]),
      pngChunk("IEND", []),
    ];
    const image = readStoredImage(
      png(
        kept[0] as Uint8Array,
        pngChunk("eXIf", [0x4d, 0x4d, 0, 0x2a]),
        // An animated PNG: the export draws the default image, IDAT.
        pngChunk("acTL", [...u32(2), ...u32(0)]),
        kept[1] as Uint8Array,
        pngChunk("fcTL", [...u32(0), ...u32(640), ...u32(480)]),
        kept[2] as Uint8Array,
        pngChunk("fcTL", [...u32(1), ...u32(640), ...u32(480)]),
        pngChunk("fdAT", [...u32(2), 4, 5, 6]),
        kept[3] as Uint8Array,
      ),
    );
    expect(image).toMatchObject({
      type: "png",
      width: 640,
      height: 480,
      sampleBits: 8,
    });
    expect(
      readStoredImage(png(ihdr(640, 480, 16), pngChunk("IEND", [])))
        ?.sampleBits,
    ).toBe(16);
    expect(image?.bytes).toEqual(png(...kept));
  });

  it("reads a baseline or progressive JPEG's grid and leaves out its Exif segments only", () => {
    for (const marker of [0xc0, 0xc1, 0xc2]) {
      const image = readStoredImage(jpeg(jfif, exif, xmp, sof(marker, 40, 20)));
      expect(image).toMatchObject({
        type: "jpeg",
        width: 40,
        height: 20,
        sampleBits: 8,
      });
      expect(image?.bytes).toEqual(jpeg(jfif, xmp, sof(marker, 40, 20)));
    }
  });

  it("counts a progressive JPEG's samples over its components at their sampling", () => {
    const samples = (marker: number, sampling: number[]) =>
      readStoredImage(jpeg(sof(marker, 41, 21, sampling)))?.progressiveSamples;
    expect(samples(0xc2, [0x11])).toBe(41 * 21);
    expect(samples(0xc2, [0x11, 0x11, 0x11])).toBe(3 * 41 * 21);
    // 4:2:0: chroma at half width and half height, rounded up.
    expect(samples(0xc2, [0x22, 0x11, 0x11])).toBe(41 * 21 + 2 * 21 * 11);
    expect(samples(0xc0, [0x22, 0x11, 0x11])).toBeNull();
    expect(samples(0xc1, [0x11])).toBeNull();
  });

  it("reads a GIF's grid from its logical screen and keeps every byte", () => {
    const gif = bytes("GIF89a", [0x2c, 0x01, 0x90, 0x00, 0, 0, 0], [0x3b]);
    expect(readStoredImage(gif)).toEqual({
      type: "gif",
      width: 300,
      height: 144,
      sampleBits: 8,
      progressiveSamples: null,
      bytes: gif,
    });
  });

  it("refuses other formats, JPEG frames the export does not decode, broken structure and empty grids", () => {
    for (const refused of [
      bytes("RIFF", [0, 0, 0, 0], "WEBPVP8 "),
      bytes("<svg/>"),
      png(ihdr(10, 10), pngChunk("IDAT", [1])),
      png(pngChunk("IDAT", [1]), ihdr(10, 10), pngChunk("IEND", [])),
      png(ihdr(10, 10), bytes(u32(100), "IDAT", [1])),
      png(ihdr(0, 10), pngChunk("IEND", [])),
      jpeg(sof(0xc3, 40, 20)),
      jpeg(sof(0xc9, 40, 20)),
      jpeg(jfif),
      jpeg(sof(0xc0, 40, 0)),
      jpeg(sof(0xc0, 40, 20), sof(0xc2, 40, 20)),
      jpeg(sof(0xc2, 40, 20, [])),
      jpeg(sof(0xc2, 40, 20, [0x10])),
      jpeg(segment(0xc2, [8, ...u16(20), ...u16(40), 2, 1, 0x11, 0])),
      bytes([0xff, 0xd8], sof(0xc0, 40, 20)),
      bytes("GIF89a", [10, 0, 0, 0, 0, 0, 0]),
    ])
      expect(readStoredImage(refused)).toBeNull();
  });
});
