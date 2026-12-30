// The deck document of Report Composition §7 (Tables 7-A to 7-H, with the
// text nodes of Tables 7-F1a to 7-F1j) and the
// document limits of Table 13-A. The server decides what is saved; this
// check lets a drawing host refuse a document it was not meant to receive
// (BR-5.3). It walks the document as the server's decoder does: each
// object's unknown members first (in byte order), then its members in table
// order, and stops at the first failure with the member path.

import {
  isJSONObject,
  isWellFormed,
  type JSONObject,
  type JSONValue,
  parseStrictJSON,
} from "./json.ts";

export const deckSchemaID = "cartulary.report_composition.v3";

export const colors = ["red", "blue", "navy", "grey", "dashed"] as const;
export type Color = (typeof colors)[number];

export interface DeckDocument {
  readonly schema_id: typeof deckSchemaID;
  readonly slides: readonly Slide[];
}
export interface Slide {
  readonly slide_id: string;
  readonly title: string;
  readonly notes: string;
  readonly rows: readonly Row[];
}
export interface Row {
  readonly height: number | null;
  readonly columns: readonly Column[];
}
export interface Column {
  readonly width: number;
  readonly blocks: readonly Block[];
}
interface BlockCommon {
  readonly block_id: string;
  readonly height: number | null;
  readonly step: number;
  /** Drawn faded (REQ-RC-107). */
  readonly dimmed: boolean;
  readonly sources: readonly Source[];
}
export interface TextBlock extends BlockCommon {
  readonly kind: "text";
  readonly text: TextBody;
  readonly diagram: null;
  readonly image: null;
}
export interface DiagramBlock extends BlockCommon {
  readonly kind: "diagram";
  readonly text: null;
  readonly diagram: DiagramBody;
  readonly image: null;
}
export interface ImageBlock extends BlockCommon {
  readonly kind: "image";
  readonly text: null;
  readonly diagram: null;
  readonly image: ImageBody;
}
export type Block = TextBlock | DiagramBlock | ImageBlock;
// A text block's content is a small tree (Tables 7-F1a to 7-F1j): text nodes
// that hold runs of characters, badges and swatches. Every `text` and
// `marker` is characters and nothing else: no stored character is a mark.
export const runKinds = ["plain", "bold", "italic", "code"] as const;
// The languages a code block is colored as (Table 4-C `code_language`):
// PowerShell, a Unix shell, the Kusto Query Language, the Search Processing
// Language, the lines of a log, JSON and SQL.
export const codeLanguages = [
  "powershell",
  "shell",
  "kql",
  "spl",
  "log",
  "json",
  "sql",
] as const;
export type CodeLanguage = (typeof codeLanguages)[number];
export const itemKinds = ["badge", "swatch"] as const;
export type Run = {
  readonly kind: (typeof runKinds)[number];
  readonly text: string;
};
export type ColoredItem = {
  readonly kind: (typeof itemKinds)[number];
  readonly text: string;
  readonly color: Color;
};
export type InlineItem = Run | ColoredItem;
export interface ListItem {
  // In a numbered list, the number as it is drawn; empty in a bulleted one.
  readonly marker: string;
  // A badge that starts the content hangs in the margin (REQ-RC-102).
  readonly content: readonly InlineItem[];
}
export interface StripSegment {
  readonly text: string;
  readonly color: Color;
}
export interface TableCell {
  // Each line as a paragraph's; none in an empty cell.
  readonly lines: readonly (readonly InlineItem[])[];
}
export interface Table {
  readonly kind: "table";
  // Whether the first row holds the headings of the columns.
  readonly header: boolean;
  // A column's part of the table's width is its entry over their sum
  // (REQ-RC-100b).
  readonly widths: readonly number[];
  // Each row has a cell for each column.
  readonly rows: readonly (readonly TableCell[])[];
}
export type TextNode =
  | {
      readonly kind: "paragraph";
      readonly lines: readonly (readonly InlineItem[])[];
    }
  | {
      readonly kind: "code";
      readonly text: string;
      // The language the text is colored as, or null for one color
      // (REQ-RC-100a).
      readonly language: CodeLanguage | null;
    }
  | {
      readonly kind: "list";
      readonly ordered: boolean;
      readonly items: readonly ListItem[];
    }
  | { readonly kind: "strip"; readonly segments: readonly StripSegment[] }
  | Table;
export type TextContent = readonly TextNode[];
export interface TextBody {
  readonly content: TextContent;
  readonly size: "small" | "normal" | "large";
}
export interface Position {
  readonly box: string;
  readonly x: number;
  readonly y: number;
}
export interface Reveal {
  readonly step: number;
  readonly boxes: readonly string[];
  readonly arrows: readonly string[];
}
export interface DiagramBody {
  readonly mermaid: string;
  readonly positions: readonly Position[];
  readonly reveals: readonly Reveal[];
  /** Boxes drawn faded, ordered by code point, each once (REQ-RC-107). */
  readonly dimmed_boxes: readonly string[];
  readonly marks: readonly Mark[];
}
export interface Area {
  readonly x: number;
  readonly y: number;
  readonly w: number;
  readonly h: number;
}
export interface Badge {
  readonly label: string;
  readonly color: Color;
}
export interface ImageBody {
  readonly evidence_record_id: string;
  /** The file the crop, covers and marks were set on (REQ-RC-120). */
  readonly file_sha256: string;
  readonly crop: Area | null;
  readonly covers: readonly Area[];
  readonly badge: Badge | null;
  readonly alt: string;
  readonly caption: string;
  readonly marks: readonly Mark[];
}
export interface Mark {
  readonly kind: "box" | "arrow" | "label";
  readonly step: number;
  readonly color: Color;
  readonly x: number;
  readonly y: number;
  readonly w: number;
  readonly h: number;
  readonly text: string;
}
export interface Source {
  readonly record_id: string;
  readonly field: string;
  readonly text_sha256: string;
  readonly target: string | null;
}

// Table 13-A limits a saved document holds to.
export const deckLimits = Object.freeze({
  slides: 120,
  rowsPerSlide: 3,
  columnsPerRow: 4,
  blocksPerSlide: 30,
  step: 20,
  slideTitle: 200,
  notes: 10_000,
  textCharacters: 5_000,
  textParts: 2_000,
  itemText: 200,
  listMarker: 16,
  tableRows: 40,
  tableColumns: 12,
  mermaidBytes: 64 * 1024,
  positions: 500,
  marks: 50,
  covers: 50,
  sources: 200,
  dimmedBoxes: 500,
  documentBytes: 4 * 1024 * 1024,
});

// Report Composition's validation codes (Table 15-A). A deck route's error
// carries one as `error.details.code` (REQ-RC-171); the list is closed, so a
// comparison with any other literal is a type error.
export const compositionValidationCodes = [
  "composition_schema_invalid",
  "composition_duplicate_id",
  "composition_limit_exceeded",
  "composition_not_found",
  "composition_export_not_found",
  "composition_draft_version_conflict",
  "composition_resource_retired",
  "composition_digest_mismatch",
  "composition_export_empty",
  "composition_export_limit_exceeded",
  "composition_export_storage_exceeded",
] as const;
export type CompositionValidationCode =
  (typeof compositionValidationCodes)[number];

/** The validation code an error's details carry, or null for none. */
export function compositionValidationCode(
  details: unknown,
): CompositionValidationCode | null {
  const code =
    details !== null && typeof details === "object" && !Array.isArray(details)
      ? (details as { readonly code?: unknown }).code
      : undefined;
  return (compositionValidationCodes as readonly unknown[]).includes(code)
    ? (code as CompositionValidationCode)
    : null;
}

/**
 * The details a deck route's error carries for a document the check refuses
 * (REQ-RC-171): its code, the member at fault and the limit it exceeds.
 */
export type DeckRejection = {
  readonly code: Extract<
    CompositionValidationCode,
    | "composition_schema_invalid"
    | "composition_duplicate_id"
    | "composition_limit_exceeded"
  >;
  readonly field: string;
  readonly limit: number | null;
};

export type DeckCheck =
  | { readonly ok: true; readonly deck: DeckDocument }
  | { readonly ok: false; readonly details: DeckRejection };

const maxFiniteInteger = Number.MAX_SAFE_INTEGER;
const encoder = new TextEncoder();

class Rejection {
  readonly code: DeckRejection["code"];
  readonly field: string;
  readonly limit: number | null;
  constructor(
    code: Rejection["code"],
    field: string,
    limit: number | null = null,
  ) {
    this.code = code;
    this.field = field;
    this.limit = limit;
  }
}

const schema = (field: string): never => {
  throw new Rejection("composition_schema_invalid", field);
};

// Unicode scalar values compare in code point order, which is UTF-8 byte
// order; UTF-16 code unit order differs above U+FFFF.
export function compareCodePoints(left: string, right: string): number {
  const a = [...left];
  const b = [...right];
  for (let index = 0; index < Math.min(a.length, b.length); index += 1) {
    const difference =
      (a[index]?.codePointAt(0) ?? 0) - (b[index]?.codePointAt(0) ?? 0);
    if (difference !== 0) return difference;
  }
  return a.length - b.length;
}

export function scalarCount(value: string): number {
  let count = 0;
  for (const _ of value) count += 1;
  return count;
}

// C0 and C1 controls and DEL; block text also allows tab and line feed.
const isControl = (code: number) =>
  code <= 0x1f || (code >= 0x7f && code <= 0x9f);
const someCodeUnit = (value: string, test: (code: number) => boolean) => {
  for (let index = 0; index < value.length; index += 1)
    if (test(value.charCodeAt(index))) return true;
  return false;
};
const hasControl = (value: string) => someCodeUnit(value, isControl);
const hasBlockTextControl = (value: string) =>
  someCodeUnit(
    value,
    (code) => isControl(code) && code !== 0x09 && code !== 0x0a,
  );
const whiteSpace = /\p{White_Space}/u;

export const validLocalID = (value: string) =>
  /^[A-Za-z0-9_-]{1,64}$/.test(value);
export const validDiagramRef = (value: string) =>
  value !== "" &&
  scalarCount(value) <= 128 &&
  !hasControl(value) &&
  !whiteSpace.test(value);
export const validLineText = (value: string) => !hasControl(value);
export const validBlockText = (value: string) => !hasBlockTextControl(value);
// `inline_text` (Table 4-C): block text on one line, with at least one
// character. A run holds any length; a badge's, a swatch's or a strip
// segment's words and a list marker are bounded.
export const validInlineText = (value: string) =>
  value !== "" && validBlockText(value) && !value.includes("\n");
export const validItemText = (value: string) =>
  validInlineText(value) && scalarCount(value) <= deckLimits.itemText;
export const validListMarker = (value: string) =>
  validInlineText(value) && scalarCount(value) <= deckLimits.listMarker;

/**
 * What Table 13-A counts in a text block: the scalar values of every `text`
 * and `marker`, and the parts: text nodes, lines, list items, strip segments,
 * table rows, table cells and inline items together.
 */
export function textSize(content: TextContent): {
  characters: number;
  parts: number;
} {
  let characters = 0;
  let parts = 0;
  const inline = (items: readonly InlineItem[]) => {
    parts += items.length;
    for (const item of items) characters += scalarCount(item.text);
  };
  const lines = (held: readonly (readonly InlineItem[])[]) => {
    parts += held.length;
    held.forEach(inline);
  };
  for (const node of content) {
    parts += 1;
    if (node.kind === "paragraph") lines(node.lines);
    else if (node.kind === "code") characters += scalarCount(node.text);
    else if (node.kind === "list") {
      parts += node.items.length;
      for (const item of node.items) {
        characters += scalarCount(item.marker);
        inline(item.content);
      }
    } else if (node.kind === "table")
      for (const row of node.rows) {
        parts += 1 + row.length;
        for (const cell of row) lines(cell.lines);
      }
    else {
      parts += node.segments.length;
      for (const segment of node.segments)
        characters += scalarCount(segment.text);
    }
  }
  return { characters, parts };
}
export const validIdentifier = (value: string) =>
  value !== "" &&
  scalarCount(value) <= 128 &&
  !/^\p{White_Space}|\p{White_Space}$/u.test(value) &&
  !hasControl(value) &&
  !/[/\\#]/.test(value);
export const validSHA256Hex = (value: string) => /^[0-9a-f]{64}$/.test(value);

const indexPath = (path: string, index: number) => `${path}[${index}]`;

class ObjectReader {
  readonly path: string;
  readonly members: JSONObject;
  constructor(value: JSONValue | undefined, path: string, names: string[]) {
    if (!isJSONObject(value)) schema(path);
    this.path = path;
    this.members = value as JSONObject;
    const unknown = Object.keys(this.members)
      .filter((name) => !names.includes(name))
      .sort(compareCodePoints);
    if (unknown[0] !== undefined) schema(this.field(unknown[0]));
    for (const name of names)
      if (!Object.hasOwn(this.members, name)) schema(this.field(name));
  }
  field(name: string) {
    return this.path === "" ? name : `${this.path}.${name}`;
  }
  string(name: string, valid: (value: string) => boolean): string {
    const value = this.members[name];
    if (typeof value !== "string" || !valid(value)) schema(this.field(name));
    return value as string;
  }
  token<T extends string>(name: string, set: readonly T[]): T {
    return this.string(name, (value) =>
      (set as readonly string[]).includes(value),
    ) as T;
  }
  nullableToken<T extends string>(name: string, set: readonly T[]): T | null {
    return this.members[name] === null ? null : this.token(name, set);
  }
  integer(name: string, low: number, high: number): number {
    const value = this.members[name];
    if (
      typeof value !== "number" ||
      !Number.isSafeInteger(value) ||
      value < low ||
      value > high
    )
      schema(this.field(name));
    return value as number;
  }
  boolean(name: string): boolean {
    const value = this.members[name];
    if (typeof value !== "boolean") schema(this.field(name));
    return value as boolean;
  }
  share(name: string): number | null {
    return this.members[name] === null ? null : this.integer(name, 1, 12);
  }
  array(name: string): JSONValue[] {
    const value = this.members[name];
    if (!Array.isArray(value)) schema(this.field(name));
    return value as JSONValue[];
  }
  nonEmptyArray(name: string): JSONValue[] {
    const items = this.array(name);
    if (items.length === 0) schema(this.field(name));
    return items;
  }
  body(name: string, named: boolean): JSONValue {
    const value = this.members[name] ?? null;
    if ((value !== null) !== named) schema(this.field(name));
    return value;
  }
  diagramRefs(name: string): string[] {
    return this.array(name).map((item, index) => {
      if (typeof item !== "string" || !validDiagramRef(item))
        schema(indexPath(this.field(name), index));
      return item as string;
    });
  }
  marks(name: string): Mark[] {
    return this.array(name).map((item, index) =>
      readMark(item, indexPath(this.field(name), index)),
    );
  }
}

function readArea(value: JSONValue, path: string): Area {
  const object = new ObjectReader(value, path, ["x", "y", "w", "h"]);
  const integer = (name: string) =>
    object.integer(name, -maxFiniteInteger, maxFiniteInteger);
  return { x: integer("x"), y: integer("y"), w: integer("w"), h: integer("h") };
}

function readMark(value: JSONValue, path: string): Mark {
  const object = new ObjectReader(value, path, [
    "kind",
    "step",
    "color",
    "x",
    "y",
    "w",
    "h",
    "text",
  ]);
  const kind = object.token("kind", ["box", "arrow", "label"] as const);
  const step = object.integer("step", 0, maxFiniteInteger);
  const color = object.token("color", colors);
  const integer = (name: string) =>
    object.integer(name, -maxFiniteInteger, maxFiniteInteger);
  const x = integer("x");
  const y = integer("y");
  const w = integer("w");
  const h = integer("h");
  const text = object.string("text", validLineText);
  if (kind === "box") {
    if (w <= 0) schema(object.field("w"));
    if (h <= 0) schema(object.field("h"));
  } else if (kind === "label") {
    if (w <= 0) schema(object.field("w"));
    if (h < 0) schema(object.field("h"));
  } else if (w === 0 && h === 0) schema(object.field("w"));
  const count = scalarCount(text);
  if (kind === "label" ? count < 1 || count > 300 : count !== 0)
    schema(object.field("text"));
  return { kind, step, color, x, y, w, h, text };
}

function readSource(value: JSONValue, path: string): Source {
  const object = new ObjectReader(value, path, [
    "record_id",
    "field",
    "text_sha256",
    "target",
  ]);
  const record_id = object.string("record_id", validIdentifier);
  const field = object.string(
    "field",
    (text) =>
      validLineText(text) && scalarCount(text) >= 1 && scalarCount(text) <= 128,
  );
  const text_sha256 = object.string("text_sha256", validSHA256Hex);
  const target = object.members.target ?? null;
  if (
    target !== null &&
    (typeof target !== "string" || !validDiagramRef(target))
  )
    schema(object.field("target"));
  return { record_id, field, text_sha256, target: target as string | null };
}

function readDiagram(value: JSONValue, path: string): DiagramBody {
  const object = new ObjectReader(value, path, [
    "mermaid",
    "positions",
    "reveals",
    "dimmed_boxes",
    "marks",
  ]);
  const mermaid = object.string("mermaid", validBlockText);
  const positions: Position[] = [];
  object.array("positions").forEach((item, index) => {
    const entry = new ObjectReader(
      item,
      indexPath(object.field("positions"), index),
      ["box", "x", "y"],
    );
    const box = entry.string("box", validDiagramRef);
    const previous = positions[index - 1];
    if (previous && compareCodePoints(box, previous.box) <= 0)
      schema(entry.field("box"));
    positions.push({
      box,
      x: entry.integer("x", -maxFiniteInteger, maxFiniteInteger),
      y: entry.integer("y", -maxFiniteInteger, maxFiniteInteger),
    });
  });
  const reveals: Reveal[] = [];
  object.array("reveals").forEach((item, index) => {
    const entry = new ObjectReader(
      item,
      indexPath(object.field("reveals"), index),
      ["step", "boxes", "arrows"],
    );
    const step = entry.integer("step", 1, maxFiniteInteger);
    const previous = reveals[index - 1];
    if (previous && step <= previous.step) schema(entry.field("step"));
    reveals.push({
      step,
      boxes: entry.diagramRefs("boxes"),
      arrows: entry.diagramRefs("arrows"),
    });
  });
  const dimmed_boxes = object.diagramRefs("dimmed_boxes");
  dimmed_boxes.forEach((box, index) => {
    const previous = dimmed_boxes[index - 1];
    if (previous !== undefined && compareCodePoints(box, previous) <= 0)
      schema(indexPath(object.field("dimmed_boxes"), index));
  });
  return {
    mermaid,
    positions,
    reveals,
    dimmed_boxes,
    marks: object.marks("marks"),
  };
}

function readImage(value: JSONValue, path: string): ImageBody {
  const object = new ObjectReader(value, path, [
    "evidence_record_id",
    "file_sha256",
    "crop",
    "covers",
    "badge",
    "alt",
    "caption",
    "marks",
  ]);
  const evidence_record_id = object.string(
    "evidence_record_id",
    validIdentifier,
  );
  const file_sha256 = object.string("file_sha256", validSHA256Hex);
  let crop: Area | null = null;
  if (object.members.crop !== null) {
    crop = readArea(object.members.crop as JSONValue, object.field("crop"));
    if (crop.w <= 0) schema(`${object.field("crop")}.w`);
    if (crop.h <= 0) schema(`${object.field("crop")}.h`);
  }
  const covers = object
    .array("covers")
    .map((item, index) =>
      readArea(item, indexPath(object.field("covers"), index)),
    );
  let badge: Badge | null = null;
  if (object.members.badge !== null) {
    const entry = new ObjectReader(
      object.members.badge as JSONValue,
      object.field("badge"),
      ["label", "color"],
    );
    badge = {
      label: entry.string(
        "label",
        (label) =>
          validLineText(label) &&
          scalarCount(label) >= 1 &&
          scalarCount(label) <= 16,
      ),
      color: entry.token("color", colors),
    };
  }
  const alt = object.string(
    "alt",
    (text) => validLineText(text) && scalarCount(text) <= 500,
  );
  const caption = object.string(
    "caption",
    (text) => validLineText(text) && scalarCount(text) <= 300,
  );
  return {
    evidence_record_id,
    file_sha256,
    crop,
    covers,
    badge,
    alt,
    caption,
    marks: object.marks("marks"),
  };
}

class DeckWalk {
  readonly slideIDs = new Set<string>();
  readonly blockIDs = new Set<string>();

  deck(value: JSONValue): DeckDocument {
    const object = new ObjectReader(value, "", ["schema_id", "slides"]);
    object.string("schema_id", (id) => id === deckSchemaID);
    return {
      schema_id: deckSchemaID,
      slides: object
        .array("slides")
        .map((item, index) =>
          this.slide(item, indexPath(object.field("slides"), index)),
        ),
    };
  }

  slide(value: JSONValue, path: string): Slide {
    const object = new ObjectReader(value, path, [
      "slide_id",
      "title",
      "notes",
      "rows",
    ]);
    const slide_id = object.string("slide_id", validLocalID);
    if (this.slideIDs.has(slide_id))
      throw new Rejection("composition_duplicate_id", object.field("slide_id"));
    this.slideIDs.add(slide_id);
    const title = object.string("title", validLineText);
    const notes = object.string("notes", validBlockText);
    const rows = object
      .nonEmptyArray("rows")
      .map((item, index) =>
        this.row(item, indexPath(object.field("rows"), index)),
      );
    return { slide_id, title, notes, rows };
  }

  row(value: JSONValue, path: string): Row {
    const object = new ObjectReader(value, path, ["height", "columns"]);
    const height = object.share("height");
    const columns = object
      .nonEmptyArray("columns")
      .map((item, index) =>
        this.column(item, indexPath(object.field("columns"), index)),
      );
    if (columns.reduce((sum, column) => sum + column.width, 0) !== 12)
      schema(object.field("columns"));
    return { height, columns };
  }

  column(value: JSONValue, path: string): Column {
    const object = new ObjectReader(value, path, ["width", "blocks"]);
    const width = object.integer("width", 1, 12);
    const blocks = object
      .array("blocks")
      .map((item, index) =>
        this.block(item, indexPath(object.field("blocks"), index)),
      );
    return { width, blocks };
  }

  block(value: JSONValue, path: string): Block {
    const object = new ObjectReader(value, path, [
      "block_id",
      "kind",
      "height",
      "step",
      "dimmed",
      "sources",
      "text",
      "diagram",
      "image",
    ]);
    const block_id = object.string("block_id", validLocalID);
    if (this.blockIDs.has(block_id))
      throw new Rejection("composition_duplicate_id", object.field("block_id"));
    this.blockIDs.add(block_id);
    const kind = object.token("kind", ["text", "diagram", "image"] as const);
    const height = object.share("height");
    const step = object.integer("step", 0, maxFiniteInteger);
    const dimmed = object.boolean("dimmed");
    const sources = object
      .array("sources")
      .map((item, index) =>
        readSource(item, indexPath(object.field("sources"), index)),
      );
    const common = { block_id, height, step, dimmed, sources };
    const text = object.body("text", kind === "text");
    const textBody =
      text === null ? null : readText(text, object.field("text"));
    const diagram = object.body("diagram", kind === "diagram");
    const diagramBody =
      diagram === null ? null : readDiagram(diagram, object.field("diagram"));
    const image = object.body("image", kind === "image");
    const imageBody =
      image === null ? null : readImage(image, object.field("image"));
    if (textBody)
      return {
        ...common,
        kind: "text",
        text: textBody,
        diagram: null,
        image: null,
      };
    if (diagramBody)
      return {
        ...common,
        kind: "diagram",
        text: null,
        diagram: diagramBody,
        image: null,
      };
    return {
      ...common,
      kind: "image",
      text: null,
      diagram: null,
      image: imageBody as ImageBody,
    };
  }
}

// An object whose `kind` names its table: the kind is read first, because it
// decides which members the object holds.
function readKind<T extends string>(
  value: JSONValue,
  path: string,
  kinds: readonly T[],
): T {
  if (!isJSONObject(value)) schema(path);
  const kind = (value as JSONObject).kind;
  if (typeof kind !== "string" || !(kinds as readonly string[]).includes(kind))
    schema(path === "" ? "kind" : `${path}.kind`);
  return kind as T;
}

function readInline(value: JSONValue, path: string): InlineItem {
  const kind = readKind(value, path, [...runKinds, ...itemKinds]);
  if (kind === "badge" || kind === "swatch") {
    const object = new ObjectReader(value, path, ["kind", "text", "color"]);
    return {
      kind,
      text: object.string("text", validItemText),
      color: object.token("color", colors),
    };
  }
  const object = new ObjectReader(value, path, ["kind", "text"]);
  return { kind, text: object.string("text", validInlineText) };
}

function readInlineItems(items: JSONValue[], path: string): InlineItem[] {
  return items.map((item, index) => readInline(item, indexPath(path, index)));
}

// The lines of a paragraph or a table cell: each holds one or more items.
function readLines(lines: JSONValue[], path: string): InlineItem[][] {
  return lines.map((line, index) => {
    const linePath = indexPath(path, index);
    if (!Array.isArray(line) || line.length === 0) schema(linePath);
    return readInlineItems(line as JSONValue[], linePath);
  });
}

function readTable(value: JSONValue, path: string): Table {
  const object = new ObjectReader(value, path, [
    "kind",
    "header",
    "widths",
    "rows",
  ]);
  const header = object.boolean("header");
  const widths = object.nonEmptyArray("widths").map((entry, index) => {
    const width = entry as number;
    if (!Number.isSafeInteger(entry) || width < 1 || width > 100)
      schema(indexPath(object.field("widths"), index));
    return width;
  });
  const rows = object.nonEmptyArray("rows").map((row, rowIndex) => {
    const rowPath = indexPath(object.field("rows"), rowIndex);
    if (!Array.isArray(row) || row.length !== widths.length) schema(rowPath);
    return (row as JSONValue[]).map((item, index) => {
      const cell = new ObjectReader(item, indexPath(rowPath, index), ["lines"]);
      return { lines: readLines(cell.array("lines"), cell.field("lines")) };
    });
  });
  return { kind: "table", header, widths, rows };
}

function readTextNode(value: JSONValue, path: string): TextNode {
  const kind = readKind(value, path, [
    "paragraph",
    "code",
    "list",
    "strip",
    "table",
  ] as const);
  if (kind === "table") return readTable(value, path);
  if (kind === "paragraph") {
    const object = new ObjectReader(value, path, ["kind", "lines"]);
    return {
      kind,
      lines: readLines(object.nonEmptyArray("lines"), object.field("lines")),
    };
  }
  if (kind === "code") {
    const object = new ObjectReader(value, path, ["kind", "text", "language"]);
    return {
      kind,
      text: object.string("text", validBlockText),
      language: object.nullableToken("language", codeLanguages),
    };
  }
  if (kind === "list") {
    const object = new ObjectReader(value, path, ["kind", "ordered", "items"]);
    const ordered = object.boolean("ordered");
    const itemsPath = object.field("items");
    return {
      kind,
      ordered,
      items: object.nonEmptyArray("items").map((item, index) => {
        const entry = new ObjectReader(item, indexPath(itemsPath, index), [
          "marker",
          "content",
        ]);
        // A numbered item is drawn with its marker; a bulleted one has none.
        const marker = entry.string("marker", (text) =>
          ordered ? validListMarker(text) : text === "",
        );
        return {
          marker,
          content: readInlineItems(
            entry.array("content"),
            entry.field("content"),
          ),
        };
      }),
    };
  }
  const object = new ObjectReader(value, path, ["kind", "segments"]);
  const segmentsPath = object.field("segments");
  return {
    kind,
    segments: object.nonEmptyArray("segments").map((item, index) => {
      const segment = new ObjectReader(item, indexPath(segmentsPath, index), [
        "text",
        "color",
      ]);
      return {
        text: segment.string("text", validItemText),
        color: segment.token("color", colors),
      };
    }),
  };
}

function readText(value: JSONValue, path: string): TextBody {
  const object = new ObjectReader(value, path, ["content", "size"]);
  const contentPath = object.field("content");
  return {
    content: object
      .array("content")
      .map((node, index) => readTextNode(node, indexPath(contentPath, index))),
    size: object.token("size", ["small", "normal", "large"] as const),
  };
}

function checkLimits(deck: DeckDocument) {
  const limit = (field: string, bound: number): never => {
    throw new Rejection("composition_limit_exceeded", field, bound);
  };
  if (deck.slides.length > deckLimits.slides)
    limit("slides", deckLimits.slides);
  deck.slides.forEach((slide, slideIndex) => {
    const slidePath = indexPath("slides", slideIndex);
    if (scalarCount(slide.title) > deckLimits.slideTitle)
      limit(`${slidePath}.title`, deckLimits.slideTitle);
    if (scalarCount(slide.notes) > deckLimits.notes)
      limit(`${slidePath}.notes`, deckLimits.notes);
    if (slide.rows.length > deckLimits.rowsPerSlide)
      limit(`${slidePath}.rows`, deckLimits.rowsPerSlide);
    const blocks = slide.rows
      .flatMap((row) => row.columns)
      .reduce((sum, column) => sum + column.blocks.length, 0);
    if (blocks > deckLimits.blocksPerSlide)
      limit(slidePath, deckLimits.blocksPerSlide);
    slide.rows.forEach((row, rowIndex) => {
      const rowPath = indexPath(`${slidePath}.rows`, rowIndex);
      if (row.columns.length > deckLimits.columnsPerRow)
        limit(`${rowPath}.columns`, deckLimits.columnsPerRow);
      row.columns.forEach((column, columnIndex) => {
        const columnPath = indexPath(`${rowPath}.columns`, columnIndex);
        column.blocks.forEach((block, blockIndex) => {
          blockLimits(
            block,
            indexPath(`${columnPath}.blocks`, blockIndex),
            limit,
          );
        });
      });
    });
  });
}

function blockLimits(
  block: Block,
  path: string,
  limit: (field: string, bound: number) => never,
) {
  const markLimits = (marks: readonly Mark[], marksPath: string) => {
    if (marks.length > deckLimits.marks) limit(marksPath, deckLimits.marks);
    marks.forEach((mark, index) => {
      if (mark.step > deckLimits.step)
        limit(`${indexPath(marksPath, index)}.step`, deckLimits.step);
    });
  };
  if (block.step > deckLimits.step) limit(`${path}.step`, deckLimits.step);
  if (block.sources.length > deckLimits.sources)
    limit(`${path}.sources`, deckLimits.sources);
  if (block.kind === "text") {
    const size = textSize(block.text.content);
    if (size.characters > deckLimits.textCharacters)
      limit(`${path}.text.content`, deckLimits.textCharacters);
    if (size.parts > deckLimits.textParts)
      limit(`${path}.text.content`, deckLimits.textParts);
    block.text.content.forEach((node, index) => {
      if (node.kind !== "table") return;
      const nodePath = indexPath(`${path}.text.content`, index);
      if (node.widths.length > deckLimits.tableColumns)
        limit(`${nodePath}.widths`, deckLimits.tableColumns);
      if (node.rows.length > deckLimits.tableRows)
        limit(`${nodePath}.rows`, deckLimits.tableRows);
    });
  } else if (block.kind === "diagram") {
    const diagramPath = `${path}.diagram`;
    if (
      encoder.encode(block.diagram.mermaid).byteLength > deckLimits.mermaidBytes
    )
      limit(`${diagramPath}.mermaid`, deckLimits.mermaidBytes);
    if (block.diagram.positions.length > deckLimits.positions)
      limit(`${diagramPath}.positions`, deckLimits.positions);
    if (block.diagram.dimmed_boxes.length > deckLimits.dimmedBoxes)
      limit(`${diagramPath}.dimmed_boxes`, deckLimits.dimmedBoxes);
    block.diagram.reveals.forEach((reveal, index) => {
      if (reveal.step > deckLimits.step)
        limit(
          `${indexPath(`${diagramPath}.reveals`, index)}.step`,
          deckLimits.step,
        );
    });
    markLimits(block.diagram.marks, `${diagramPath}.marks`);
  } else {
    const imagePath = `${path}.image`;
    if (block.image.covers.length > deckLimits.covers)
      limit(`${imagePath}.covers`, deckLimits.covers);
    markLimits(block.image.marks, `${imagePath}.marks`);
  }
}

// checkDeckDocument reads a decoded document: structure (§7) first, then the
// limits (§13), each in document order.
export function checkDeckDocument(value: JSONValue): DeckCheck {
  try {
    const deck = new DeckWalk().deck(value);
    checkLimits(deck);
    return { ok: true, deck };
  } catch (error) {
    if (!(error instanceof Rejection)) throw error;
    return {
      ok: false,
      details: { code: error.code, field: error.field, limit: error.limit },
    };
  }
}

// readDeckDocument checks a document given as JSON text: the canonical
// bound, then strict JSON, then checkDeckDocument.
export function readDeckDocument(text: string): DeckCheck {
  const invalid: DeckCheck = {
    ok: false,
    details: { code: "composition_schema_invalid", field: "", limit: null },
  };
  if (!isWellFormed(text)) return invalid;
  if (encoder.encode(text).byteLength > deckLimits.documentBytes)
    return {
      ok: false,
      details: {
        code: "composition_limit_exceeded",
        field: "",
        limit: deckLimits.documentBytes,
      },
    };
  let value: JSONValue;
  try {
    value = parseStrictJSON(text);
  } catch {
    return invalid;
  }
  return checkDeckDocument(value);
}

export function deckBlocks(slide: Slide): Block[] {
  return slide.rows.flatMap((row) =>
    row.columns.flatMap((column) => [...column.blocks]),
  );
}
