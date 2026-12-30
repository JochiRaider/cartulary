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
type Table = Extract<TextNode, { kind: "table" }>;
type TableCell = Table["rows"][number][number];
type ListItem = Extract<TextNode, { kind: "list" }>["items"][number];
type Line = Paragraph["lines"][number];
type InlineItem = Line[number];
type InkColor = Strip["segments"][number]["color"];

// Text content as a deck stores it. Nothing here reads a mark out of text:
// a string is a line or an item of plain characters.
export const plain = (text: string): InlineItem => ({ kind: "plain", text });
export const bold = (text: string): InlineItem => ({ kind: "bold", text });
export const italic = (text: string): InlineItem => ({ kind: "italic", text });
export const code = (text: string): InlineItem => ({ kind: "code", text });
export const badge = (text: string, color: InkColor): InlineItem => ({
  kind: "badge",
  text,
  color,
});
export const swatch = (text: string, color: InkColor): InlineItem => ({
  kind: "swatch",
  text,
  color,
});

const line = (text: string | Line): Line =>
  typeof text === "string" ? [plain(text)] : text;

/** One paragraph of the given lines. */
export const paragraph = (
  first: string | Line,
  ...rest: (string | Line)[]
): TextNode => ({ kind: "paragraph", lines: [line(first), ...rest.map(line)] });

type ItemText = string | ListItem["content"];
const itemContent = (text: ItemText): ListItem["content"] =>
  typeof text === "string" ? [plain(text)] : text;

/** One bulleted list of the given items; `[]` is an item without text. */
export function bullets(first: ItemText, ...rest: ItemText[]): TextNode {
  const item = (text: ItemText): ListItem => ({
    marker: "",
    content: itemContent(text),
  });
  return {
    kind: "list",
    ordered: false,
    items: [item(first), ...rest.map(item)],
  };
}

/** One numbered list of the given items, numbered from `start`. */
export function numbers(
  start: number,
  first: ItemText,
  ...rest: ItemText[]
): TextNode {
  const item = (text: ItemText, index: number): ListItem => ({
    marker: `${start + index}.`,
    content: itemContent(text),
  });
  return {
    kind: "list",
    ordered: true,
    items: [
      item(first, 0),
      ...rest.map((text, index) => item(text, index + 1)),
    ],
  };
}

/** One strip of one segment. */
export const strip = (text: string, color: InkColor): TextNode => ({
  kind: "strip",
  segments: [{ text, color }],
});

/** A table cell of the given lines; `cell()` is an empty one. */
export const cell = (...lines: (string | Line)[]): TableCell => ({
  lines: lines.map(line),
});

/** A table; a string is a cell of one plain line, and "" an empty cell. Its
 * columns are as wide as each other unless `widths` says otherwise. */
export function table(
  rows: readonly (readonly (string | TableCell)[])[],
  {
    header = false,
    widths = (rows[0] ?? []).map(() => 50),
  }: { header?: boolean; widths?: readonly number[] } = {},
): TextNode {
  const cells = rows.map((row) =>
    row.map((held) =>
      typeof held === "string" ? (held === "" ? cell() : cell(held)) : held,
    ),
  );
  // The generated types spell out each number of rows and columns.
  return {
    kind: "table",
    header,
    widths: [...widths] as Table["widths"],
    rows: cells as unknown as Table["rows"],
  };
}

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
