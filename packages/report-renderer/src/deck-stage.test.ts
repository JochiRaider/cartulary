import { createHash } from "node:crypto";
import { readFile } from "node:fs/promises";
import { deflateSync } from "node:zlib";

import { describe, expect, it } from "vitest";

import {
  admitDeckDocument,
  type DeckStageImage,
  deckImagesDigest,
  deckStageRequestLimit,
  deckStageRequestSchema,
  deckStageResult,
  decodeDeckStageRequest,
} from "./deck-stage.ts";
import { requestSchemaID } from "./stage-schema.ts";

const sha256 = (bytes: Uint8Array | string) =>
  createHash("sha256").update(bytes).digest("hex");

// A PNG of the given size in one flat color.
function png(width: number, height: number): Buffer {
  const table = Array.from({ length: 256 }, (_, n) => {
    let c = n;
    for (let k = 0; k < 8; k += 1) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    return c >>> 0;
  });
  const crc = (bytes: Buffer) => {
    let c = 0xffffffff;
    for (const byte of bytes) c = (table[(c ^ byte) & 0xff] ?? 0) ^ (c >>> 8);
    return (c ^ 0xffffffff) >>> 0;
  };
  const chunk = (type: string, data: Buffer) => {
    const out = Buffer.alloc(12 + data.length);
    out.writeUInt32BE(data.length, 0);
    out.write(type, 4, "ascii");
    data.copy(out, 8);
    out.writeUInt32BE(crc(out.subarray(4, 8 + data.length)), 8 + data.length);
    return out;
  };
  const header = Buffer.alloc(13);
  header.writeUInt32BE(width, 0);
  header.writeUInt32BE(height, 4);
  header[8] = 8;
  header[9] = 2;
  const rows = Buffer.alloc((width * 3 + 1) * height, 0x40);
  for (let y = 0; y < height; y += 1) rows[y * (width * 3 + 1)] = 0;
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", header),
    chunk("IDAT", deflateSync(rows)),
    chunk("IEND", Buffer.alloc(0)),
  ]);
}

async function fixture(name: string): Promise<string> {
  const text = await readFile(
    new URL(
      //cartulary:reads contracts/report-composition/fixtures
      `../../../contracts/report-composition/fixtures/${name}.v2.json`,
      import.meta.url,
    ),
    "utf8",
  );
  return JSON.stringify(JSON.parse(text));
}

const image = (block_id: string, bytes: Buffer) => ({
  block_id,
  sha256: sha256(bytes),
  bytes: bytes.toString("base64"),
});

// key-step has two image blocks and two pages in steps mode.
async function keyStepRequest() {
  const document = await fixture("key-step");
  return {
    schema_id: deckStageRequestSchema,
    operation: "deck_pdf",
    document,
    document_sha256: sha256(document),
    pages: "steps",
    expected_pages: 2,
    images: [image("b_edr", png(4, 3)), image("b_service", png(2, 2))],
  } as Record<string, unknown>;
}

const encode = (value: unknown) => Buffer.from(JSON.stringify(value));
const refusedRequest = (bytes: Uint8Array) =>
  expect(() => decodeDeckStageRequest(bytes)).toThrow("deck_request_invalid");

describe("deck stage request decoding", () => {
  it("accepts the closed request and refuses open objects, wrong members, bad digests, bad images and out-of-bound sizes", async () => {
    const valid = await keyStepRequest();
    const decoded = decodeDeckStageRequest(encode(valid));
    expect(decoded.document).toBe(valid.document);
    expect(decoded.pages).toBe("steps");
    expect(decoded.expected_pages).toBe(2);
    expect(decoded.images.map((item) => item.block_id)).toEqual([
      "b_edr",
      "b_service",
    ]);
    expect(Buffer.from(decoded.images[0]?.bytes ?? []).equals(png(4, 3))).toBe(
      true,
    );
    const textOnly = await fixture("text-only");
    expect(
      decodeDeckStageRequest(
        encode({
          ...valid,
          document: textOnly,
          document_sha256: sha256(textOnly),
          expected_pages: 1,
          images: [],
        }),
      ).images,
    ).toEqual([]);

    const changed = (change: (request: Record<string, unknown>) => void) => {
      const request = structuredClone(valid);
      change(request);
      return encode(request);
    };
    const images = (request: Record<string, unknown>) =>
      request.images as Record<string, unknown>[];
    const cases: [string, Uint8Array][] = [
      ["empty", new Uint8Array()],
      ["not UTF-8", Buffer.from([0x7b, 0xff, 0x7d])],
      [
        "byte order mark",
        Buffer.concat([Buffer.from([0xef, 0xbb, 0xbf]), encode(valid)]),
      ],
      ["not an object", encode([valid])],
      [
        "duplicate member",
        Buffer.from(JSON.stringify(valid).replace("{", '{"pages":"slides",')),
      ],
      [
        "extra member",
        changed((request) => {
          request.extra = null;
        }),
      ],
      [
        "missing member",
        changed((request) => {
          delete request.pages;
        }),
      ],
      [
        "schema",
        changed((request) => {
          request.schema_id = "cartulary.reporting_render_stage_request.v5";
        }),
      ],
      [
        "operation",
        changed((request) => {
          request.operation = "slidev_pdf";
        }),
      ],
      [
        "document type",
        changed((request) => {
          request.document = JSON.parse(String(request.document));
        }),
      ],
      [
        "document digest",
        changed((request) => {
          request.document_sha256 = sha256("other");
        }),
      ],
      [
        "document digest case",
        changed((request) => {
          request.document_sha256 = String(
            request.document_sha256,
          ).toUpperCase();
        }),
      ],
      [
        "document size",
        changed((request) => {
          request.document = " ".repeat(4 * 1024 * 1024 + 1);
          request.document_sha256 = sha256(String(request.document));
        }),
      ],
      [
        "pages",
        changed((request) => {
          request.pages = "all";
        }),
      ],
      [
        "expected pages zero",
        changed((request) => {
          request.expected_pages = 0;
        }),
      ],
      [
        "expected pages over the deck bound",
        changed((request) => {
          request.expected_pages = 2521;
        }),
      ],
      [
        "expected pages string",
        changed((request) => {
          request.expected_pages = "2";
        }),
      ],
      [
        "expected pages fraction",
        Buffer.from(
          JSON.stringify(valid).replace(
            '"expected_pages":2',
            '"expected_pages":2.5',
          ),
        ),
      ],
      [
        "images null",
        changed((request) => {
          request.images = null;
        }),
      ],
      [
        "images object",
        changed((request) => {
          request.images = {};
        }),
      ],
      [
        "image count",
        changed((request) => {
          request.images = Array.from({ length: 251 }, () => ({}));
        }),
      ],
      [
        "image extra member",
        changed((request) => {
          Object.assign(images(request)[0] ?? {}, { media_type: "image/png" });
        }),
      ],
      [
        "image missing member",
        changed((request) => {
          delete images(request)[0]?.sha256;
        }),
      ],
      [
        "image order",
        changed((request) => {
          request.images = [...images(request)].reverse();
        }),
      ],
      [
        "image duplicate",
        changed((request) => {
          request.images = [images(request)[0], images(request)[0]];
        }),
      ],
      [
        "image block id",
        changed((request) => {
          Object.assign(images(request)[0] ?? {}, { block_id: "../b_edr" });
        }),
      ],
      [
        "image digest",
        changed((request) => {
          Object.assign(images(request)[0] ?? {}, { sha256: sha256("other") });
        }),
      ],
      [
        "image digest case",
        changed((request) => {
          const item = images(request)[0] ?? {};
          item.sha256 = String(item.sha256).toUpperCase();
        }),
      ],
      [
        "image base64 unpadded",
        changed((request) => {
          const item = images(request)[0] ?? {};
          item.bytes = String(item.bytes).replace(/=+$/, "");
        }),
      ],
      [
        "image base64 URL alphabet",
        changed((request) => {
          const bytes = Buffer.from([0xfb, 0xff, 0xbf, ...png(1, 1)]);
          Object.assign(images(request)[0] ?? {}, {
            bytes: bytes.toString("base64url"),
            sha256: sha256(bytes),
          });
        }),
      ],
      [
        "image base64 whitespace",
        changed((request) => {
          const item = images(request)[0] ?? {};
          item.bytes = `${String(item.bytes).slice(0, 4)}\n${String(item.bytes).slice(4)}`;
        }),
      ],
      [
        "image not a PNG",
        changed((request) => {
          const bytes = Buffer.from("GIF89a not a PNG");
          Object.assign(images(request)[0] ?? {}, {
            bytes: bytes.toString("base64"),
            sha256: sha256(bytes),
          });
        }),
      ],
      ["request size", new Uint8Array(deckStageRequestLimit + 1)],
    ];
    for (const [name, bytes] of cases) {
      expect(() => decodeDeckStageRequest(bytes), name).toThrow(
        "deck_request_invalid",
      );
    }
    refusedRequest(new Uint8Array([0x7b, 0x7d]));
  });

  it("digests the images by block id and bytes in request order as the Go worker does", () => {
    const item = (block_id: string, bytes: Uint8Array): DeckStageImage => ({
      block_id,
      sha256: sha256(bytes),
      bytes,
    });
    expect(deckImagesDigest([])).toBe(
      "ec8053f4829ac6adc2431681347ba9141439aac4dc441ba0965812af412e4b6c",
    );
    const vector = [
      item("a", new Uint8Array([0x89, 0x50, 0x4e, 0x47])),
      item("b1", Buffer.from("xyz")),
    ];
    expect(deckImagesDigest(vector)).toBe(
      "4ee41fa6be7bf49023526a6b1fe1a9b3e99418f2b84c0a3d76402d0a8b8cef6f",
    );
    // Lengths separate the block id from the bytes.
    expect(deckImagesDigest([item("a1", Buffer.from("x"))])).not.toBe(
      deckImagesDigest([item("a", Buffer.from("1x"))]),
    );
  });

  it("finds the top-level schema id without decoding the request", () => {
    expect(
      requestSchemaID(
        Buffer.from(`{"schema_id":"${deckStageRequestSchema}","images":[]}`),
      ),
    ).toBe(deckStageRequestSchema);
    expect(
      requestSchemaID(
        Buffer.from(
          ` { "operation" : "deck_pdf", "document": "{\\"schema_id\\":\\"x\\"}", "images": [{"schema_id": "y"}], "expected_pages": 1, "schema_id" : "z" }`,
        ),
      ),
    ).toBe("z");
    for (const text of [
      "",
      "[]",
      '{"schema_id":1}',
      '{"schema_id":"\\u0078"}',
      '{"other":"x"}',
      '{"schema_id"',
    ]) {
      expect(requestSchemaID(Buffer.from(text)), text).toBeNull();
    }
  });
});

describe("deck stage admission", () => {
  it("refuses invalid documents, image sets that differ from the image blocks and page counts the document does not give", async () => {
    const valid = decodeDeckStageRequest(encode(await keyStepRequest()));
    const admitted = admitDeckDocument(valid);
    expect(admitted.pages).toEqual([
      { slideIndex: 0, step: 0 },
      { slideIndex: 0, step: 1 },
    ]);
    const slides = { ...valid, pages: "slides" as const, expected_pages: 1 };
    expect(admitDeckDocument(slides).pages).toEqual([
      { slideIndex: 0, step: 1 },
    ]);
    const invalidDocument = JSON.stringify({
      schema_id: "cartulary.report_composition.v2",
      slides: [],
      notes: "",
    });
    expect(() =>
      admitDeckDocument({
        ...valid,
        document: invalidDocument,
        document_sha256: sha256(invalidDocument),
      }),
    ).toThrow("deck_document_invalid");
    expect(() =>
      admitDeckDocument({ ...valid, images: valid.images.slice(1) }),
    ).toThrow("deck_images_mismatch");
    const extra = {
      block_id: "b_zz",
      sha256: sha256(png(1, 1)),
      bytes: png(1, 1),
    };
    expect(() =>
      admitDeckDocument({ ...valid, images: [...valid.images, extra] }),
    ).toThrow("deck_images_mismatch");
    expect(() => admitDeckDocument({ ...valid, expected_pages: 3 })).toThrow(
      "deck_page_count_mismatch",
    );
    expect(() => admitDeckDocument({ ...slides, expected_pages: 2 })).toThrow(
      "deck_page_count_mismatch",
    );
  });
});

describe("deck stage results", () => {
  it("carry the page count and PDF digest, or only a refusal naming the slide, block, reason and construct", async () => {
    const request = decodeDeckStageRequest(encode(await keyStepRequest()));
    const admitted = admitDeckDocument(request);
    const identity = {
      schema_id: "cartulary.report_composition_deck_stage_result.v1",
      operation: "deck_pdf",
      document_sha256: request.document_sha256,
      images_sha256: deckImagesDigest(request.images),
    };
    const bytes = Buffer.from("%PDF-1.7 synthetic");
    const rendered = deckStageResult(request, admitted, {
      outcome: "rendered",
      bytes,
    });
    expect(rendered).toEqual({
      ...identity,
      outcome: "rendered",
      page_count: 2,
      pdf_sha256: sha256(bytes),
      refusal: null,
    });
    expect(Object.keys(rendered)).toEqual([
      "schema_id",
      "operation",
      "document_sha256",
      "images_sha256",
      "outcome",
      "page_count",
      "pdf_sha256",
      "refusal",
    ]);
    const refusal = (value: Partial<Record<string, string | null>>) => ({
      outcome: "refused" as const,
      refusal: {
        reason_code: "diagram_construct_refused",
        slide_id: "s_key",
        block_id: "b_key",
        construct: "href",
        ...value,
      },
    });
    const refused = deckStageResult(request, admitted, refusal({}));
    expect(refused).toEqual({
      ...identity,
      outcome: "refused",
      page_count: null,
      pdf_sha256: null,
      refusal: {
        reason_code: "diagram_construct_refused",
        slide_id: "s_key",
        block_id: "b_key",
        construct: "href",
      },
    });
    expect(Object.keys(refused)).toEqual(Object.keys(rendered));
    expect(
      deckStageResult(
        request,
        admitted,
        refusal({ reason_code: "diagram_unparsable", construct: null }),
      ).refusal,
    ).toEqual({
      reason_code: "diagram_unparsable",
      slide_id: "s_key",
      block_id: "b_key",
      construct: null,
    });
    expect(
      deckStageResult(
        request,
        admitted,
        refusal({ reason_code: "diagram_layout_failed", construct: null }),
      ).refusal,
    ).toEqual({
      reason_code: "diagram_layout_failed",
      slide_id: "s_key",
      block_id: "b_key",
      construct: null,
    });
    expect(
      deckStageResult(request, admitted, {
        outcome: "refused",
        refusal: {
          reason_code: "export_too_large",
          slide_id: null,
          block_id: null,
          construct: null,
        },
      }).refusal,
    ).toEqual({
      reason_code: "export_too_large",
      slide_id: null,
      block_id: null,
      construct: null,
    });
    // A refusal must name a diagram block of the document with a known
    // reason, and a construct only for a refused construct.
    for (const wrong of [
      refusal({ slide_id: "s_missing" }),
      refusal({ block_id: "b_edr" }),
      refusal({ reason_code: "diagram_drawn_badly" }),
      refusal({ construct: "script" }),
      refusal({ construct: null }),
      refusal({ reason_code: "diagram_unparsable" }),
      refusal({ reason_code: "export_too_large" }),
    ])
      expect(() => deckStageResult(request, admitted, wrong)).toThrow(
        "deck_refusal_invalid",
      );
  });
});
