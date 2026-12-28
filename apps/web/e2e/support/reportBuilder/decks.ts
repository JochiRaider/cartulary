// Decks read and written through the Report Composition routes, for seeding a
// deck quickly and for checking what the builder saved. The builder itself is
// driven through the page in ./builder.

import { createHash } from "node:crypto";

import {
  buildHTTPOperationPath,
  type CreateReportCompositionRequest,
  type GetReportCompositionResponse,
  type ListReportCompositionExportsResponse,
} from "@cartulary/protocol-ts/http";
import type { Page } from "@playwright/test";

import { csrfHeaders } from "../auth/browserSession";
import { apiBase } from "../runtime/configuration";
import { uniqueTxn } from "../runtime/fixtureIdentity";
import {
  publicHttpOperation,
  publicHttpOperationFailure,
} from "../transport/publicHttpOperationClient";
import { atJsonOrigin } from "../transport/publicJsonClient";

export type DeckDocument = NonNullable<
  CreateReportCompositionRequest["document"]
>;
type DeckSlide = DeckDocument["slides"][number];
type DeckRow = DeckSlide["rows"][number];
type DeckBlock = DeckRow["columns"][number]["blocks"][number];
export type Deck = GetReportCompositionResponse["data"];
type DeckExport =
  ListReportCompositionExportsResponse["data"]["exports"][number];

export const deckSchemaId = "cartulary.report_composition.v3";

export type TextNode = NonNullable<DeckBlock["text"]>["content"][number];
type Paragraph = Extract<TextNode, { kind: "paragraph" }>;
type Strip = Extract<TextNode, { kind: "strip" }>;
type Line = Paragraph["lines"][number];
type InlineItem = Line[number];

// Text content as a deck stores it. Nothing here reads a mark out of text:
// a string is a line or an item of plain characters.
export const plain = (text: string): InlineItem => ({ kind: "plain", text });
export const bold = (text: string): InlineItem => ({ kind: "bold", text });
export const italic = (text: string): InlineItem => ({ kind: "italic", text });
export const code = (text: string): InlineItem => ({ kind: "code", text });

const line = (text: string | Line): Line =>
  typeof text === "string" ? [plain(text)] : text;

/** One paragraph of the given lines. */
export const paragraph = (
  first: string | Line,
  ...rest: (string | Line)[]
): TextNode => ({ kind: "paragraph", lines: [line(first), ...rest.map(line)] });

/** One bulleted list of the given items. */
export function bullets(
  first: string | Line,
  ...rest: (string | Line)[]
): TextNode {
  const item = (text: string | Line) => ({ marker: "", content: line(text) });
  return {
    kind: "list",
    ordered: false,
    items: [item(first), ...rest.map(item)],
  };
}

/** One strip of one segment. */
export const strip = (
  text: string,
  color: Strip["segments"][number]["color"],
): TextNode => ({ kind: "strip", segments: [{ text, color }] });

/** A text block; a string is a paragraph of one plain line. */
export function textBlock(
  blockId: string,
  ...content: (string | TextNode)[]
): DeckBlock {
  return {
    block_id: blockId,
    kind: "text",
    height: null,
    step: 0,
    dimmed: false,
    sources: [],
    text: {
      content: content.map((node) =>
        typeof node === "string" ? paragraph(node) : node,
      ),
      size: "normal",
    },
    diagram: null,
    image: null,
  };
}

type DiagramPositions = NonNullable<DeckBlock["diagram"]>["positions"];

/** A diagram block; `positions` places boxes of a flowchart by hand. */
export function diagramBlock(
  blockId: string,
  mermaid: string,
  positions: DiagramPositions = [],
): DeckBlock {
  return {
    block_id: blockId,
    kind: "diagram",
    height: null,
    step: 0,
    dimmed: false,
    sources: [],
    text: null,
    diagram: {
      mermaid,
      positions,
      reveals: [],
      dimmed_boxes: [],
      marks: [],
    },
    image: null,
  };
}

/**
 * An image block showing one evidence record, uncropped and uncovered, set on
 * the record's file `file`.
 */
export function imageBlock(
  blockId: string,
  evidenceRecordId: string,
  file: Buffer,
  alt: string,
): DeckBlock {
  return {
    block_id: blockId,
    kind: "image",
    height: null,
    step: 0,
    dimmed: false,
    sources: [],
    text: null,
    diagram: null,
    image: {
      evidence_record_id: evidenceRecordId,
      file_sha256: createHash("sha256").update(file).digest("hex"),
      crop: null,
      covers: [],
      badge: null,
      alt,
      caption: "",
      marks: [],
    },
  };
}

/** A slide of one row; the columns' widths add up to twelve. */
export function oneRowSlide(
  slideId: string,
  title: string,
  columns: DeckRow["columns"],
): DeckSlide {
  return {
    slide_id: slideId,
    title,
    notes: "",
    rows: [{ height: null, columns }],
  };
}

/** Every block of a slide, row by row and column by column. */
export function slideBlocks(slide: DeckSlide): DeckBlock[] {
  return slide.rows.flatMap((row) =>
    row.columns.flatMap((column) => column.blocks),
  );
}

/** The item at `index`, or an error naming what is missing. */
export function itemAt<T>(items: readonly T[], index: number, what: string) {
  const item = items[index];
  if (item === undefined) throw new Error(`${what} ${index + 1} is missing`);
  return item;
}

/** The path the builder saves a deck to (PATCH). */
export function deckSavePath(incidentId: string, compositionId: string) {
  return buildHTTPOperationPath("updateReportCompositionDraft", {
    incident_id: incidentId,
    composition_id: compositionId,
  });
}

/** The path the builder creates a deck at (POST). */
export function deckCreatePath(incidentId: string) {
  return buildHTTPOperationPath("createReportComposition", {
    incident_id: incidentId,
  });
}

const jsonRequest = (page: Page) => atJsonOrigin(page.request, apiBase);

/** Creates a deck through the deck routes, as the signed-in analyst. */
export async function seedDeck(
  page: Page,
  incidentId: string,
  deck: { readonly title: string; readonly document: DeckDocument },
): Promise<string> {
  const response = await publicHttpOperation({
    body: {
      client_txn_id: uniqueTxn("report-builder-deck"),
      title: deck.title,
      document: deck.document,
    },
    headers: await csrfHeaders(page),
    operationID: "createReportComposition",
    pathParameters: { incident_id: incidentId },
    request: jsonRequest(page),
  });
  if (!response.ok)
    throw new Error(
      publicHttpOperationFailure(
        "createReportComposition",
        response.status,
        response.payload,
      ),
    );
  return response.payload.data.composition_id;
}

/** The deck as the server holds it now. */
export async function readDeck(
  page: Page,
  incidentId: string,
  compositionId: string,
): Promise<Deck> {
  const response = await publicHttpOperation({
    operationID: "getReportComposition",
    pathParameters: {
      incident_id: incidentId,
      composition_id: compositionId,
    },
    request: jsonRequest(page),
  });
  if (!response.ok)
    throw new Error(
      publicHttpOperationFailure(
        "getReportComposition",
        response.status,
        response.payload,
      ),
    );
  return response.payload.data;
}

/** The deck's exports, newest first, as the server lists them. */
export async function listDeckExports(
  page: Page,
  incidentId: string,
  compositionId: string,
): Promise<DeckExport[]> {
  const response = await publicHttpOperation({
    operationID: "listReportCompositionExports",
    pathParameters: {
      incident_id: incidentId,
      composition_id: compositionId,
    },
    query: { limit: 50 },
    request: jsonRequest(page),
  });
  if (!response.ok)
    throw new Error(
      publicHttpOperationFailure(
        "listReportCompositionExports",
        response.status,
        response.payload,
      ),
    );
  return response.payload.data.exports;
}
