import { createHash } from "node:crypto";
import { writeFile } from "node:fs/promises";
import path from "node:path";

import {
  diagramConstructs,
  diagramReasons,
} from "../../slide-kit/src/diagram-checks.ts";
import {
  type DeckDocument,
  deckBlocks,
  deckLimits,
  readDeckDocument,
  validLocalID,
} from "../../slide-kit/src/document.ts";
import {
  isJSONObject,
  type JSONValue,
  parseStrictJSON,
} from "../../slide-kit/src/json.ts";
import { deckPages, type PageMode } from "../../slide-kit/src/pages.ts";
import { pngSize } from "../../slide-kit/src/png.ts";
import { type DeckRenderResult, renderDeckPDF } from "./deck-render.ts";
import { RenderFailure } from "./failure.ts";
import { launchStageBrowser } from "./stage-browser.ts";

// Report Composition's deck stage protocol (tracker Phase 5): one closed
// request on standard input, one closed result on standard output.
export const deckStageRequestSchema =
  "cartulary.report_composition_deck_stage_request.v1";
const deckStageResultSchema =
  "cartulary.report_composition_deck_stage_result.v1";
const imagesDigestPrefix = "cartulary.report_composition_deck_stage_images.v1";

// Report Composition REQ-RC-133: at most 250 images and 100 MiB of them.
const deckImageLimits = Object.freeze({
  count: 250,
  bytes: 100 * 1024 * 1024,
});
// The largest request the members allow: a 4 MiB document whose every
// character JSON escapes to six bytes, 100 MiB of images in base64, and the
// image entries' own members.
export const deckStageRequestLimit =
  6 * deckLimits.documentBytes +
  Math.ceil(deckImageLimits.bytes / 3) * 4 +
  deckImageLimits.count * 256 +
  64 * 1024;
// 120 slides of 21 steps each.
const maximumPages = deckLimits.slides * (deckLimits.step + 1);

export interface DeckStageImage {
  readonly block_id: string;
  readonly sha256: string;
  readonly bytes: Uint8Array;
}

export interface DeckStageRequest {
  readonly schema_id: typeof deckStageRequestSchema;
  readonly operation: "deck_pdf";
  readonly document: string;
  readonly document_sha256: string;
  readonly pages: PageMode;
  readonly expected_pages: number;
  readonly images: readonly DeckStageImage[];
}

export interface DeckStageRefusal {
  readonly reason_code: string;
  readonly slide_id: string | null;
  readonly block_id: string | null;
  readonly construct: string | null;
}

export type DeckStageResult = {
  readonly schema_id: typeof deckStageResultSchema;
  readonly operation: "deck_pdf";
  readonly document_sha256: string;
  readonly images_sha256: string;
} & (
  | {
      readonly outcome: "rendered";
      readonly page_count: number;
      readonly pdf_sha256: string;
      readonly refusal: null;
    }
  | {
      readonly outcome: "refused";
      readonly page_count: null;
      readonly pdf_sha256: null;
      readonly refusal: DeckStageRefusal;
    }
);

const invalid = (): never => {
  throw new RenderFailure("deck_request_invalid", "deck_request_invalid");
};

const sha256 = (bytes: Uint8Array | string) =>
  createHash("sha256").update(bytes).digest("hex");

function closedObject(
  value: JSONValue | undefined,
  members: readonly string[],
): Record<string, JSONValue> {
  if (!isJSONObject(value)) return invalid();
  const names = Object.keys(value);
  if (
    names.length !== members.length ||
    members.some((member) => !Object.hasOwn(value, member))
  )
    invalid();
  return value;
}

// Padded standard base64 in its one canonical spelling, as Go's
// encoding/json writes []byte.
function decodeBase64(text: JSONValue | undefined): Uint8Array {
  if (
    typeof text !== "string" ||
    text.length === 0 ||
    text.length % 4 !== 0 ||
    !/^[A-Za-z0-9+/]*={0,2}$/.test(text)
  )
    return invalid();
  const bytes = Buffer.from(text, "base64");
  if (bytes.toString("base64") !== text) invalid();
  return new Uint8Array(bytes.buffer, bytes.byteOffset, bytes.byteLength);
}

// Decoding checks the request alone: closed objects, the document's digest
// and bound, the images' order, digests and bounds. The document itself is
// checked when the stage runs (BR-5.3).
export function decodeDeckStageRequest(bytes: Uint8Array): DeckStageRequest {
  if (bytes.byteLength === 0 || bytes.byteLength > deckStageRequestLimit)
    invalid();
  let value: JSONValue;
  try {
    const text = new TextDecoder("utf-8", {
      fatal: true,
      ignoreBOM: true,
    }).decode(bytes);
    value = parseStrictJSON(text);
  } catch {
    return invalid();
  }
  const request = closedObject(value, [
    "schema_id",
    "operation",
    "document",
    "document_sha256",
    "pages",
    "expected_pages",
    "images",
  ]);
  const document = request.document;
  if (
    request.schema_id !== deckStageRequestSchema ||
    request.operation !== "deck_pdf" ||
    typeof document !== "string" ||
    Buffer.byteLength(document, "utf8") > deckLimits.documentBytes ||
    typeof request.document_sha256 !== "string" ||
    !/^[a-f0-9]{64}$/.test(request.document_sha256) ||
    sha256(Buffer.from(document, "utf8")) !== request.document_sha256 ||
    (request.pages !== "slides" && request.pages !== "steps") ||
    typeof request.expected_pages !== "number" ||
    !Number.isSafeInteger(request.expected_pages) ||
    request.expected_pages < 1 ||
    request.expected_pages > maximumPages ||
    !Array.isArray(request.images) ||
    request.images.length > deckImageLimits.count
  )
    invalid();
  let total = 0;
  const images = (request.images as JSONValue[]).map((item, index, all) => {
    const image = closedObject(item, ["block_id", "sha256", "bytes"]);
    const blockID = image.block_id;
    const previous = index > 0 ? all[index - 1] : undefined;
    if (
      typeof blockID !== "string" ||
      !validLocalID(blockID) ||
      (isJSONObject(previous) &&
        typeof previous.block_id === "string" &&
        previous.block_id >= blockID) ||
      typeof image.sha256 !== "string" ||
      !/^[a-f0-9]{64}$/.test(image.sha256)
    )
      invalid();
    const decoded = decodeBase64(image.bytes);
    total += decoded.byteLength;
    if (
      total > deckImageLimits.bytes ||
      sha256(decoded) !== image.sha256 ||
      pngSize(decoded) === null
    )
      invalid();
    return {
      block_id: blockID as string,
      sha256: image.sha256 as string,
      bytes: decoded,
    };
  });
  return {
    schema_id: deckStageRequestSchema,
    operation: "deck_pdf",
    document: document as string,
    document_sha256: request.document_sha256 as string,
    pages: request.pages as PageMode,
    expected_pages: request.expected_pages as number,
    images,
  };
}

// SHA-256 over a fixed prefix and, for each image in request order, the
// block_id and the decoded bytes, each preceded by its decimal byte length
// and a colon (the form of Reporting's assets digest).
export function deckImagesDigest(images: readonly DeckStageImage[]): string {
  const hash = createHash("sha256");
  hash.update(`${imagesDigestPrefix}\u0000`);
  for (const image of images) {
    hash.update(`${Buffer.byteLength(image.block_id)}:${image.block_id}`);
    hash.update(`${image.bytes.byteLength}:`);
    hash.update(image.bytes);
  }
  return hash.digest("hex");
}

// The document the request carries, checked again before drawing: its
// structure and limits, one image for each image block and none other, and
// the page count the Job expects.
export function admitDeckDocument(request: DeckStageRequest): {
  deck: DeckDocument;
  pages: ReturnType<typeof deckPages>;
} {
  const checked = readDeckDocument(request.document);
  if (!checked.ok)
    throw new RenderFailure("deck_request_invalid", "deck_document_invalid");
  const deck = checked.deck;
  const imageBlocks = deck.slides
    .flatMap(deckBlocks)
    .filter((block) => block.kind === "image")
    .map((block) => block.block_id)
    .sort();
  const supplied = request.images.map((image) => image.block_id);
  if (
    imageBlocks.length !== supplied.length ||
    imageBlocks.some((blockID, index) => blockID !== supplied[index])
  )
    throw new RenderFailure("deck_request_invalid", "deck_images_mismatch");
  const pages = deckPages(deck, request.pages);
  if (pages.length !== request.expected_pages)
    throw new RenderFailure(
      "deck_request_invalid",
      "deck_page_count_mismatch",
      {
        expected: request.expected_pages,
        observed: pages.length,
        source: "slides",
      },
    );
  return { deck, pages };
}

// A refusal must name a diagram block of the document, with a reason and
// construct from the closed sets; only export_too_large names nothing.
function admitRefusal(
  deck: DeckDocument,
  refusal: DeckStageRefusal,
): DeckStageRefusal {
  const invalidRefusal = (): never => {
    throw new RenderFailure("deck_export_failed", "deck_refusal_invalid");
  };
  if (refusal.reason_code === "export_too_large") {
    if (
      refusal.slide_id !== null ||
      refusal.block_id !== null ||
      refusal.construct !== null
    )
      invalidRefusal();
    return {
      reason_code: refusal.reason_code,
      slide_id: null,
      block_id: null,
      construct: null,
    };
  }
  const slide = deck.slides.find((item) => item.slide_id === refusal.slide_id);
  const block = slide
    ? deckBlocks(slide).find((item) => item.block_id === refusal.block_id)
    : undefined;
  const constructed = refusal.reason_code === "diagram_construct_refused";
  if (
    block?.kind !== "diagram" ||
    !(diagramReasons as readonly string[]).includes(refusal.reason_code) ||
    (constructed
      ? !(diagramConstructs as readonly (string | null)[]).includes(
          refusal.construct,
        )
      : refusal.construct !== null)
  )
    invalidRefusal();
  return {
    reason_code: refusal.reason_code,
    slide_id: refusal.slide_id,
    block_id: refusal.block_id,
    construct: refusal.construct,
  };
}

// The closed result for what the page drew: the PDF's digest and page count,
// or the admitted refusal with nothing else.
export function deckStageResult(
  request: DeckStageRequest,
  admitted: ReturnType<typeof admitDeckDocument>,
  rendered: DeckRenderResult,
): DeckStageResult {
  const identity = {
    schema_id: deckStageResultSchema,
    operation: "deck_pdf",
    document_sha256: request.document_sha256,
    images_sha256: deckImagesDigest(request.images),
  } as const;
  if (rendered.outcome === "refused")
    return {
      ...identity,
      outcome: "refused",
      page_count: null,
      pdf_sha256: null,
      refusal: admitRefusal(admitted.deck, rendered.refusal),
    };
  return {
    ...identity,
    outcome: "rendered",
    page_count: admitted.pages.length,
    pdf_sha256: sha256(rendered.bytes),
    refusal: null,
  };
}

const deckPDFName = "deck.pdf";

// Called only after the outer supervisor installed the private namespaces
// and runtime mounts. A refusal is the deck's fault and a normal result; any
// other fault is a process failure.
export async function executeDeckStage(
  request: DeckStageRequest,
  workDirectory: string,
  port: number,
): Promise<DeckStageResult> {
  const admitted = admitDeckDocument(request);
  const browser = await launchStageBrowser(workDirectory);
  try {
    const rendered = await renderDeckPDF(
      {
        deck: admitted.deck,
        pages: admitted.pages,
        images: request.images,
        documentSHA256: request.document_sha256,
      },
      {
        workDirectory,
        endpoint: { port, portRef: "render-loopback-1" },
        browser,
      },
    );
    const result = deckStageResult(request, admitted, rendered);
    if (rendered.outcome === "rendered")
      await writeFile(path.join(workDirectory, deckPDFName), rendered.bytes, {
        flag: "wx",
        mode: 0o600,
      });
    return result;
  } finally {
    await browser.close();
  }
}
