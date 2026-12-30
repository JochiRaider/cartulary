// Pure edits of a deck document (Report Composition §7). Every edit returns
// a new document the server would accept (§§7, 13 and REQ-RC-019a), or a
// refusal the builder can show; none returns a document the kit's check
// refuses. Edits never mutate their input.

import {
  type Area,
  type Badge,
  type Block,
  type Column,
  checkDeckDocument,
  compareCodePoints,
  type DeckDocument,
  type DiagramBody,
  deckLimits,
  deckSchemaID,
  type ImageBody,
  type InlineItem,
  isWellFormed,
  type JSONValue,
  type Mark,
  type Position,
  type Reveal,
  type Row,
  type Slide,
  type Source,
  scalarCount,
  type TextBody,
  type TextContent,
  type TextNode,
  textSize,
  validBlockText,
  validDiagramRef,
  validIdentifier,
  validLineText,
  validLocalID,
  validSHA256Hex,
} from "@cartulary/slide-kit";

import { contentCharacters } from "./slideText";

export type EditRefusal = {
  readonly kind: "limit" | "invalid" | "missing" | "conflicted" | "read_only";
  readonly message: string;
};
export type EditResult =
  | {
      readonly ok: true;
      readonly document: DeckDocument;
      /** The text field typed into, so consecutive typing makes one undo step. */
      readonly field: string | null;
      /**
       * A consequence of the typing in `field`: it joins that typing's undo
       * step after any pause, while that step is the last.
       */
      readonly follows?: boolean;
    }
  | { readonly ok: false; readonly refusal: EditRefusal };

/** Makes a candidate `local_id`; callers keep it only when it is unused. */
export type IdSource = (prefix: "s" | "b") => string;
/** Where a block goes: a column of a row of its slide, and its index there. */
export type BlockPlace = {
  readonly row: number;
  readonly column: number;
  readonly index: number;
};
export type BlockContent =
  | { readonly kind: "text"; readonly text: TextBody }
  | { readonly kind: "diagram"; readonly diagram: DiagramBody }
  | { readonly kind: "image"; readonly image: ImageBody };
export type TextSize = TextBody["size"];

export const emptyDeck = (): DeckDocument => ({
  schema_id: deckSchemaID,
  slides: [],
});

const refuse = (
  code: EditRefusal["kind"],
  message: string,
): { readonly ok: false; readonly refusal: EditRefusal } => ({
  ok: false,
  refusal: { kind: code, message },
});
const limit = (message: string) => refuse("limit", message);
const invalid = (message: string) => refuse("invalid", message);
const missingSlide = refuse("missing", "This slide is no longer in the deck.");
const missingBlock = refuse("missing", "This block is no longer in the deck.");
const missingRow = refuse("missing", "This row is no longer on the slide.");
const missingColumn = refuse("missing", "This column is no longer in the row.");

const encoder = new TextEncoder();

/**
 * The server's checks on a whole document: structure and limits (§15
 * REQ-RC-170), well-formed Unicode (REQ-RC-019a), and the canonical 4 MiB
 * bound. Canonical JSON escapes as JSON.stringify does for every string a
 * document may hold, so the byte counts agree.
 */
export function admitDocument(document: DeckDocument): EditRefusal | null {
  const check = checkDeckDocument(document as unknown as JSONValue);
  if (!check.ok)
    return check.details.code === "composition_limit_exceeded"
      ? {
          kind: "limit",
          message: `The deck would exceed a limit at ${check.details.field}.`,
        }
      : {
          kind: "invalid",
          message: `The deck would not be valid at ${check.details.field}.`,
        };
  // JSON.stringify escapes a lone surrogate, so each string is checked.
  let wellFormed = true;
  const text = JSON.stringify(document, (_, value: unknown) => {
    if (typeof value === "string" && !isWellFormed(value)) wellFormed = false;
    return value;
  });
  if (!wellFormed)
    return {
      kind: "invalid",
      message: "This text contains characters a deck cannot hold.",
    };
  if (encoder.encode(text).byteLength > deckLimits.documentBytes)
    return { kind: "limit", message: "A deck holds at most 4 MiB." };
  return null;
}

const admitted = (document: DeckDocument, field: string | null = null) => {
  const refusal = admitDocument(document);
  return refusal === null
    ? ({ ok: true, document, field } as const)
    : ({ ok: false, refusal } as const);
};

// IDs

export const randomIdSource: IdSource = (prefix) => {
  const bytes = crypto.getRandomValues(new Uint8Array(6));
  return `${prefix}_${Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("")}`;
};

/** Every slide and block ID a document uses. */
export function deckIDs(document: DeckDocument): Set<string> {
  const ids = new Set<string>();
  for (const slide of document.slides) addSlideIDs(slide, ids);
  return ids;
}
export function addSlideIDs(slide: Slide, ids: Set<string>) {
  ids.add(slide.slide_id);
  for (const row of slide.rows)
    for (const column of row.columns)
      for (const block of column.blocks) ids.add(block.block_id);
}

/** A new `local_id` that `taken` does not hold; it is added to `taken`. */
export function freshID(
  prefix: "s" | "b",
  taken: Set<string>,
  ids: IdSource,
): string {
  for (let attempt = 0; attempt < 64; attempt += 1) {
    const id = ids(prefix);
    if (validLocalID(id) && !taken.has(id)) {
      taken.add(id);
      return id;
    }
  }
  throw new Error("The ID source repeats itself.");
}

/** The slide with a new slide_id and new block_ids, none of them in `taken`. */
export function withFreshIDs(
  slide: Slide,
  taken: Set<string>,
  ids: IdSource,
): Slide {
  return {
    ...slide,
    slide_id: freshID("s", taken, ids),
    rows: slide.rows.map((row) => ({
      ...row,
      columns: row.columns.map((column) => ({
        ...column,
        blocks: column.blocks.map((block) => ({
          ...block,
          block_id: freshID("b", taken, ids),
        })),
      })),
    })),
  };
}

// Array helpers

const replaced = <T>(items: readonly T[], index: number, item: T): T[] =>
  items.map((current, at) => (at === index ? item : current));
const inserted = <T>(items: readonly T[], index: number, item: T): T[] => [
  ...items.slice(0, index),
  item,
  ...items.slice(index),
];
const removed = <T>(items: readonly T[], index: number): T[] =>
  items.filter((_, at) => at !== index);
const moved = <T>(items: readonly T[], from: number, to: number): T[] => {
  const item = items[from] as T;
  return inserted(removed(items, from), to, item);
};
const validIndex = (index: number, length: number) =>
  Number.isSafeInteger(index) && index >= 0 && index < length;
const validInsertion = (index: number, length: number) =>
  Number.isSafeInteger(index) && index >= 0 && index <= length;

// Text rules (Table 4-C)

function lineText(
  value: string,
  bound: number,
  what: string,
): EditRefusal | null {
  if (!isWellFormed(value) || !validLineText(value))
    return {
      kind: "invalid",
      message: `${what} cannot hold line breaks or control characters.`,
    };
  if (scalarCount(value) > bound)
    return {
      kind: "limit",
      message: `${what} holds at most ${bound.toLocaleString("en-US")} characters.`,
    };
  return null;
}
function blockText(
  value: string,
  bound: number,
  what: string,
): EditRefusal | null {
  if (!isWellFormed(value) || !validBlockText(value))
    return {
      kind: "invalid",
      message: `${what} cannot hold control characters other than tabs and line breaks.`,
    };
  if (scalarCount(value) > bound)
    return {
      kind: "limit",
      message: `${what} holds at most ${bound.toLocaleString("en-US")} characters.`,
    };
  return null;
}

/** The deck title is the resource's, not the document's (REQ-RC-022a). */
export function checkDeckTitle(title: string): EditRefusal | null {
  return lineText(title, 200, "A deck title");
}

// Slides

const slideIndex = (document: DeckDocument, slideId: string) =>
  document.slides.findIndex((slide) => slide.slide_id === slideId);

function withSlide(
  document: DeckDocument,
  slideId: string,
  change: (slide: Slide) => Slide | EditResult,
  field: string | null = null,
): EditResult {
  const index = slideIndex(document, slideId);
  const slide = document.slides[index];
  if (slide === undefined) return missingSlide;
  const next = change(slide);
  if ("ok" in next) return next;
  return admitted(
    { ...document, slides: replaced(document.slides, index, next) },
    field,
  );
}

export const blankSlide = (): Slide => ({
  slide_id: "s",
  title: "",
  notes: "",
  rows: [blankRow()],
});
const blankRow = (): Row => ({
  height: null,
  columns: [{ width: 12, blocks: [] }],
});

/** Inserts a slide at `at`: a blank one, or a copy of `slide` with new IDs. */
export function addSlide(
  document: DeckDocument,
  at: number,
  ids: IdSource,
  slide: Slide = blankSlide(),
): EditResult {
  if (!validInsertion(at, document.slides.length))
    return invalid("A slide cannot go there.");
  if (document.slides.length >= deckLimits.slides)
    return limit(`A deck holds at most ${deckLimits.slides} slides.`);
  const fresh = withFreshIDs(slide, deckIDs(document), ids);
  return admitted({
    ...document,
    slides: inserted(document.slides, at, fresh),
  });
}

/**
 * Puts a copy of a slide right after it in which every block but `keep` is
 * dimmed (Design §13.2, Copy slide and dim the rest). The kept block is not
 * dimmed; when `dimmedBoxes` is given, its flowchart dims exactly those
 * boxes. The original slide is unchanged.
 */
export function copySlideDimmingRest(
  document: DeckDocument,
  slideId: string,
  ids: IdSource,
  keep: {
    readonly blockId: string;
    readonly dimmedBoxes: readonly string[] | null;
  } | null,
): EditResult {
  const index = slideIndex(document, slideId);
  const slide = document.slides[index];
  if (slide === undefined) return missingSlide;
  const boxes =
    keep?.dimmedBoxes == null ? null : sortedNames(keep.dimmedBoxes);
  if (boxes === undefined) return invalid("A dimmed box names the box.");
  const dimmed: Slide = {
    ...slide,
    rows: slide.rows.map((row) => ({
      ...row,
      columns: row.columns.map((column) => ({
        ...column,
        blocks: column.blocks.map((block): Block => {
          if (block.block_id !== keep?.blockId)
            return { ...block, dimmed: true };
          if (block.kind !== "diagram" || boxes === null)
            return { ...block, dimmed: false };
          return {
            ...block,
            dimmed: false,
            diagram: { ...block.diagram, dimmed_boxes: boxes },
          };
        }),
      })),
    })),
  };
  return addSlide(document, index + 1, ids, dimmed);
}

/** Puts a copy of a slide, with new IDs, right after it. */
export function copySlide(
  document: DeckDocument,
  slideId: string,
  ids: IdSource,
): EditResult {
  const index = slideIndex(document, slideId);
  const slide = document.slides[index];
  if (slide === undefined) return missingSlide;
  return addSlide(document, index + 1, ids, slide);
}

export function deleteSlide(
  document: DeckDocument,
  slideId: string,
): EditResult {
  const index = slideIndex(document, slideId);
  if (index < 0) return missingSlide;
  return admitted({ ...document, slides: removed(document.slides, index) });
}

/** Moves a slide so that it ends at index `to`. */
export function moveSlide(
  document: DeckDocument,
  slideId: string,
  to: number,
): EditResult {
  const index = slideIndex(document, slideId);
  if (index < 0) return missingSlide;
  if (!validIndex(to, document.slides.length))
    return invalid("A slide cannot go there.");
  return admitted({ ...document, slides: moved(document.slides, index, to) });
}

export function setSlideTitle(
  document: DeckDocument,
  slideId: string,
  title: string,
): EditResult {
  const refusal = lineText(title, deckLimits.slideTitle, "A slide title");
  if (refusal) return { ok: false, refusal };
  return withSlide(
    document,
    slideId,
    (slide) => ({ ...slide, title }),
    `slide:${slideId}:title`,
  );
}

export function setSlideNotes(
  document: DeckDocument,
  slideId: string,
  notes: string,
): EditResult {
  const refusal = blockText(notes, deckLimits.notes, "Speaker notes");
  if (refusal) return { ok: false, refusal };
  return withSlide(
    document,
    slideId,
    (slide) => ({ ...slide, notes }),
    `slide:${slideId}:notes`,
  );
}

// Rows

const shareRefusal = (height: number | null) =>
  height !== null &&
  !(Number.isSafeInteger(height) && height >= 1 && height <= 12)
    ? invalid("A height is a share from 1 to 12, or automatic.")
    : null;

/** Inserts an empty row (automatic height, one full-width column). */
export function addRow(
  document: DeckDocument,
  slideId: string,
  at: number,
): EditResult {
  return withSlide(document, slideId, (slide) => {
    if (slide.rows.length >= deckLimits.rowsPerSlide)
      return limit(`A slide holds at most ${deckLimits.rowsPerSlide} rows.`);
    if (!validInsertion(at, slide.rows.length))
      return invalid("A row cannot go there.");
    return { ...slide, rows: inserted(slide.rows, at, blankRow()) };
  });
}

/** Removes a row and the blocks in it. */
export function deleteRow(
  document: DeckDocument,
  slideId: string,
  row: number,
): EditResult {
  return withSlide(document, slideId, (slide) => {
    if (!validIndex(row, slide.rows.length)) return missingRow;
    if (slide.rows.length === 1)
      return invalid("A slide keeps at least one row.");
    return { ...slide, rows: removed(slide.rows, row) };
  });
}

export function moveRow(
  document: DeckDocument,
  slideId: string,
  from: number,
  to: number,
): EditResult {
  return withSlide(document, slideId, (slide) => {
    if (!validIndex(from, slide.rows.length)) return missingRow;
    if (!validIndex(to, slide.rows.length))
      return invalid("A row cannot go there.");
    return { ...slide, rows: moved(slide.rows, from, to) };
  });
}

export function setRowHeight(
  document: DeckDocument,
  slideId: string,
  row: number,
  height: number | null,
): EditResult {
  const refusal = shareRefusal(height);
  if (refusal) return refusal;
  return withSlide(document, slideId, (slide) => {
    const current = slide.rows[row];
    if (current === undefined) return missingRow;
    return {
      ...slide,
      rows: replaced(slide.rows, row, { ...current, height }),
    };
  });
}

// Columns

function withRow(
  document: DeckDocument,
  slideId: string,
  row: number,
  change: (current: Row) => Row | EditResult,
): EditResult {
  return withSlide(document, slideId, (slide) => {
    const current = slide.rows[row];
    if (current === undefined) return missingRow;
    const next = change(current);
    if ("ok" in next) return next;
    return { ...slide, rows: replaced(slide.rows, row, next) };
  });
}

/** 12 split evenly: one to four columns divide it without a remainder. */
const evenWidths = (columns: readonly Column[]): Column[] =>
  columns.map((column) => ({ ...column, width: 12 / columns.length }));

/** Inserts an empty column; the row's columns then share its width evenly. */
export function addColumn(
  document: DeckDocument,
  slideId: string,
  row: number,
  at: number,
): EditResult {
  return withRow(document, slideId, row, (current) => {
    if (current.columns.length >= deckLimits.columnsPerRow)
      return limit(`A row holds at most ${deckLimits.columnsPerRow} columns.`);
    if (!validInsertion(at, current.columns.length))
      return invalid("A column cannot go there.");
    return {
      ...current,
      columns: evenWidths(
        inserted(current.columns, at, { width: 12, blocks: [] }),
      ),
    };
  });
}

/** Removes a column and its blocks; the rest then share the width evenly. */
export function deleteColumn(
  document: DeckDocument,
  slideId: string,
  row: number,
  column: number,
): EditResult {
  return withRow(document, slideId, row, (current) => {
    if (!validIndex(column, current.columns.length)) return missingColumn;
    if (current.columns.length === 1)
      return invalid("A row keeps at least one column.");
    return {
      ...current,
      columns: evenWidths(removed(current.columns, column)),
    };
  });
}

export function moveColumn(
  document: DeckDocument,
  slideId: string,
  row: number,
  from: number,
  to: number,
): EditResult {
  return withRow(document, slideId, row, (current) => {
    if (!validIndex(from, current.columns.length)) return missingColumn;
    if (!validIndex(to, current.columns.length))
      return invalid("A column cannot go there.");
    return { ...current, columns: moved(current.columns, from, to) };
  });
}

const widthsRefusal = invalid(
  "Column widths are whole numbers from 1 to 12 that add up to 12.",
);

/** Sets every width of a row at once: whole numbers from 1 that add up to 12. */
export function setColumnWidths(
  document: DeckDocument,
  slideId: string,
  row: number,
  widths: readonly number[],
): EditResult {
  return withRow(document, slideId, row, (current) => {
    if (
      widths.length !== current.columns.length ||
      widths.some((width) => !Number.isSafeInteger(width) || width < 1) ||
      widths.reduce((sum, width) => sum + width, 0) !== 12
    )
      return widthsRefusal;
    return {
      ...current,
      columns: current.columns.map((column, index) => ({
        ...column,
        width: widths[index] as number,
      })),
    };
  });
}

/**
 * Moves the boundary after column `boundary` by `delta` twelfths: the
 * column on its left grows by `delta` and the one on its right shrinks by
 * it. Both keep at least one twelfth.
 */
export function moveColumnBoundary(
  document: DeckDocument,
  slideId: string,
  row: number,
  boundary: number,
  delta: number,
): EditResult {
  const slide = document.slides[slideIndex(document, slideId)];
  if (slide === undefined) return missingSlide;
  const current = slide.rows[row];
  if (current === undefined) return missingRow;
  const left = current.columns[boundary];
  const right = current.columns[boundary + 1];
  if (left === undefined || right === undefined) return missingColumn;
  return setColumnWidths(
    document,
    slideId,
    row,
    current.columns.map((column, index) =>
      index === boundary
        ? column.width + delta
        : index === boundary + 1
          ? column.width - delta
          : column.width,
    ),
  );
}

// Blocks

export type BlockLocation = {
  readonly slide: number;
  readonly row: number;
  readonly column: number;
  readonly index: number;
};

export function findBlock(
  document: DeckDocument,
  blockId: string,
): BlockLocation | null {
  for (const [slide, current] of document.slides.entries())
    for (const [row, { columns }] of current.rows.entries())
      for (const [column, { blocks }] of columns.entries()) {
        const index = blocks.findIndex((block) => block.block_id === blockId);
        if (index >= 0) return { slide, row, column, index };
      }
  return null;
}

const columnAt = (slide: Slide, place: { row: number; column: number }) =>
  slide.rows[place.row]?.columns[place.column];

function withColumns(
  slide: Slide,
  change: (columns: Column[][]) => void,
): Slide {
  const columns = slide.rows.map((row) => [...row.columns]);
  change(columns);
  return {
    ...slide,
    rows: slide.rows.map((row, index) => ({
      ...row,
      columns: columns[index] as Column[],
    })),
  };
}

function setBlocks(
  columns: Column[][],
  place: { row: number; column: number },
  blocks: readonly Block[],
) {
  const row = columns[place.row] as Column[];
  row[place.column] = { ...(row[place.column] as Column), blocks };
}

const blockCount = (slide: Slide) =>
  slide.rows.reduce(
    (sum, row) =>
      sum +
      row.columns.reduce((count, column) => count + column.blocks.length, 0),
    0,
  );

export const textContent = (content: TextContent = []): BlockContent => ({
  kind: "text",
  text: { content, size: "normal" },
});
export const diagramContent = (mermaid: string): BlockContent => ({
  kind: "diagram",
  diagram: { mermaid, positions: [], reveals: [], dimmed_boxes: [], marks: [] },
});
/**
 * An image block shows one evidence record's file, the one with SHA-256
 * `fileSha256`, which the preview handle names when it is inserted.
 */
export const imageContent = (
  evidenceRecordId: string,
  fileSha256: string,
): BlockContent => ({
  kind: "image",
  image: {
    evidence_record_id: evidenceRecordId,
    file_sha256: fileSha256,
    crop: null,
    covers: [],
    badge: null,
    alt: "",
    caption: "",
    marks: [],
  },
});

function newBlock(
  content: BlockContent,
  blockId: string,
  sources: readonly Source[],
): Block {
  const common = {
    block_id: blockId,
    height: null,
    step: 0,
    dimmed: false,
    sources: [...sources],
  };
  switch (content.kind) {
    case "text":
      return {
        ...common,
        kind: "text",
        text: content.text,
        diagram: null,
        image: null,
      };
    case "diagram":
      return {
        ...common,
        kind: "diagram",
        text: null,
        diagram: content.diagram,
        image: null,
      };
    case "image":
      return {
        ...common,
        kind: "image",
        text: null,
        diagram: null,
        image: content.image,
      };
  }
}

/**
 * Adds a block at `at`. Content copied from an incident record carries
 * `sources` saying where it came from (Report Composition REQ-RC-106).
 */
export function addBlock(
  document: DeckDocument,
  slideId: string,
  at: BlockPlace,
  content: BlockContent,
  ids: IdSource,
  sources: readonly Source[] = [],
): EditResult {
  if (
    content.kind === "image" &&
    (!validIdentifier(content.image.evidence_record_id) ||
      !validSHA256Hex(content.image.file_sha256))
  )
    return invalid("An image block shows one evidence record.");
  return withSlide(document, slideId, (slide) => {
    const column = columnAt(slide, at);
    if (column === undefined) return missingColumn;
    if (!validInsertion(at.index, column.blocks.length))
      return invalid("A block cannot go there.");
    if (blockCount(slide) >= deckLimits.blocksPerSlide)
      return limit(
        `A slide holds at most ${deckLimits.blocksPerSlide} blocks.`,
      );
    const block = newBlock(
      content,
      freshID("b", deckIDs(document), ids),
      sources,
    );
    return withColumns(slide, (columns) =>
      setBlocks(columns, at, inserted(column.blocks, at.index, block)),
    );
  });
}

export function deleteBlock(
  document: DeckDocument,
  blockId: string,
): EditResult {
  const location = findBlock(document, blockId);
  if (location === null) return missingBlock;
  const slide = document.slides[location.slide] as Slide;
  const column = columnAt(slide, location) as Column;
  return admitted({
    ...document,
    slides: replaced(
      document.slides,
      location.slide,
      withColumns(slide, (columns) =>
        setBlocks(columns, location, removed(column.blocks, location.index)),
      ),
    ),
  });
}

/**
 * Moves a block within its slide: to another index of its column, or into
 * another column of any row. `to.index` is its index in the target column
 * after the block has left its old place.
 */
export function moveBlock(
  document: DeckDocument,
  blockId: string,
  to: BlockPlace,
): EditResult {
  const location = findBlock(document, blockId);
  if (location === null) return missingBlock;
  const slide = document.slides[location.slide] as Slide;
  const block = (columnAt(slide, location) as Column).blocks[
    location.index
  ] as Block;
  const target = columnAt(slide, to);
  if (target === undefined) return missingColumn;
  const same = to.row === location.row && to.column === location.column;
  const length = target.blocks.length - (same ? 1 : 0);
  if (!validInsertion(to.index, length))
    return invalid("A block cannot go there.");
  const next = withColumns(slide, (columns) => {
    const source = (columns[location.row] as Column[])[
      location.column
    ] as Column;
    setBlocks(columns, location, removed(source.blocks, location.index));
    const destination = (columns[to.row] as Column[])[to.column] as Column;
    setBlocks(columns, to, inserted(destination.blocks, to.index, block));
  });
  return admitted({
    ...document,
    slides: replaced(document.slides, location.slide, next),
  });
}

function withBlock(
  document: DeckDocument,
  blockId: string,
  change: (block: Block) => Block | EditResult,
  field: string | null = null,
): EditResult {
  const location = findBlock(document, blockId);
  if (location === null) return missingBlock;
  const slide = document.slides[location.slide] as Slide;
  const column = columnAt(slide, location) as Column;
  const next = change(column.blocks[location.index] as Block);
  if ("ok" in next) return next;
  return admitted(
    {
      ...document,
      slides: replaced(
        document.slides,
        location.slide,
        withColumns(slide, (columns) =>
          setBlocks(
            columns,
            location,
            replaced(column.blocks, location.index, next),
          ),
        ),
      ),
    },
    field,
  );
}

export function setBlockHeight(
  document: DeckDocument,
  blockId: string,
  height: number | null,
): EditResult {
  const refusal = shareRefusal(height);
  if (refusal) return refusal;
  return withBlock(document, blockId, (block) => ({ ...block, height }));
}

const wrongKind = (kind: string) =>
  invalid(`This block is not a${kind === "image" ? "n" : ""} ${kind} block.`);

function withText(
  document: DeckDocument,
  blockId: string,
  change: (text: TextBody) => TextBody,
  field: string | null = null,
) {
  return withBlock(
    document,
    blockId,
    (block) =>
      block.kind === "text"
        ? { ...block, text: change(block.text) }
        : wrongKind("text"),
    field,
  );
}

function inlineOf(node: TextNode): readonly (readonly InlineItem[])[] {
  switch (node.kind) {
    case "paragraph":
      return node.lines;
    case "list":
      return node.items.map((item) => item.content);
    case "table":
      return node.rows.flatMap((row) => row.flatMap((cell) => cell.lines));
    default:
      return [];
  }
}

/** The characters of each badge, swatch and strip segment. */
const labelsOf = (content: TextContent): string[] =>
  content.flatMap((node) =>
    node.kind === "strip"
      ? node.segments.map((segment) => segment.text)
      : inlineOf(node).flatMap((items) =>
          items.flatMap((item) => ("color" in item ? [item.text] : [])),
        ),
  );

/** What a text block cannot hold (Tables 7-F1a to 7-F1j and 13-A), in words
 * an analyst reads. */
function textRefusal(content: TextContent): EditRefusal | null {
  const text = contentCharacters(content);
  if (!isWellFormed(text) || !validBlockText(text))
    return {
      kind: "invalid",
      message:
        "A text block cannot hold control characters other than tabs and line breaks.",
    };
  if (
    labelsOf(content).some((label) => scalarCount(label) > deckLimits.itemText)
  )
    return {
      kind: "limit",
      message: `A badge, a swatch or a part of a strip holds at most ${deckLimits.itemText} characters.`,
    };
  const size = textSize(content);
  if (size.characters > deckLimits.textCharacters)
    return {
      kind: "limit",
      message: `A text block holds at most ${deckLimits.textCharacters.toLocaleString("en-US")} characters.`,
    };
  if (size.parts > deckLimits.textParts)
    return {
      kind: "limit",
      message: `A text block holds at most ${deckLimits.textParts.toLocaleString("en-US")} lines, list items, table cells and runs of text.`,
    };
  const tables = content.filter((node) => node.kind === "table");
  if (tables.some((table) => table.rows.length > deckLimits.tableRows))
    return {
      kind: "limit",
      message: `A table holds at most ${deckLimits.tableRows} rows.`,
    };
  if (tables.some((table) => table.widths.length > deckLimits.tableColumns))
    return {
      kind: "limit",
      message: `A table holds at most ${deckLimits.tableColumns} columns.`,
    };
  return null;
}

/** Gives a text block other content. Typing goes together into one change
 * for Undo; `ownStep` makes this change one by itself. */
export function setTextContent(
  document: DeckDocument,
  blockId: string,
  content: TextContent,
  ownStep = false,
): EditResult {
  const refusal = textRefusal(content);
  if (refusal) return { ok: false, refusal };
  return withText(
    document,
    blockId,
    (text) => ({ ...text, content }),
    ownStep ? null : `block:${blockId}:text`,
  );
}

export function setTextSize(
  document: DeckDocument,
  blockId: string,
  size: TextSize,
): EditResult {
  if (!["small", "normal", "large"].includes(size))
    return invalid("Text is small, normal or large.");
  return withText(document, blockId, (text) => ({ ...text, size }));
}

export function setDiagramMermaid(
  document: DeckDocument,
  blockId: string,
  mermaid: string,
): EditResult {
  if (!isWellFormed(mermaid) || !validBlockText(mermaid))
    return invalid(
      "Diagram text cannot hold control characters other than tabs and line breaks.",
    );
  if (encoder.encode(mermaid).byteLength > deckLimits.mermaidBytes)
    return limit("Diagram text holds at most 64 KiB.");
  return withBlock(
    document,
    blockId,
    (block) =>
      block.kind === "diagram"
        ? { ...block, diagram: { ...block.diagram, mermaid } }
        : wrongKind("diagram"),
    `block:${blockId}:mermaid`,
  );
}

/**
 * Drops the hand placements of boxes a diagram's text no longer holds
 * (REQ-RC-141), once the analyst leaves the text. `boxes` names every box the
 * text holds now. It joins the typing's undo step however long the analyst
 * paused, so undoing the typing brings the placements back with the text.
 */
export function dropGonePlacements(
  document: DeckDocument,
  blockId: string,
  boxes: ReadonlySet<string>,
): EditResult {
  const result = withBlock(
    document,
    blockId,
    (block) =>
      block.kind === "diagram"
        ? {
            ...block,
            diagram: {
              ...block.diagram,
              positions: block.diagram.positions.filter(({ box }) =>
                boxes.has(box),
              ),
            },
          }
        : wrongKind("diagram"),
    `block:${blockId}:mermaid`,
  );
  return result.ok ? { ...result, follows: true } : result;
}

export function blockById(
  document: DeckDocument,
  blockId: string,
): Block | null {
  const at = findBlock(document, blockId);
  return at === null
    ? null
    : (document.slides[at.slide]?.rows[at.row]?.columns[at.column]?.blocks[
        at.index
      ] ?? null);
}

/**
 * Hand placement (Report Composition REQ-RC-115): one entry per box, in code
 * point order of box name, each a whole drawing unit.
 */
function sortedPositions(positions: readonly Position[]): Position[] | null {
  const byBox = new Map<string, Position>();
  for (const { box, x, y } of positions) {
    if (!validDiagramRef(box) || !Number.isFinite(x) || !Number.isFinite(y))
      return null;
    byBox.set(box, { box, x: Math.round(x), y: Math.round(y) });
  }
  return [...byBox.values()].sort((left, right) =>
    compareCodePoints(left.box, right.box),
  );
}

/**
 * A drawing change: new text and hand placement together, one undo step,
 * with the block's `sources` replaced when given (Report Composition
 * REQ-RC-106: a box or arrow made from a record names it as its target).
 * A later position for the same box wins.
 */
export function setDiagram(
  document: DeckDocument,
  blockId: string,
  mermaid: string,
  positions: readonly Position[],
  sources?: readonly Source[],
): EditResult {
  const placed = sortedPositions(positions);
  if (placed === null) return invalid("A box's place names the box.");
  if (placed.length > deckLimits.positions)
    return limit(
      `A diagram holds hand places for at most ${deckLimits.positions} boxes.`,
    );
  if (sources !== undefined && sources.length > deckLimits.sources)
    return limit(
      `A block records where its content came from at most ${deckLimits.sources} times.`,
    );
  if (
    sources?.some(({ target }) => target !== null && !validDiagramRef(target))
  )
    return invalid("A source's target names a box or an arrow.");
  const text = setDiagramMermaid(document, blockId, mermaid);
  if (!text.ok) return text;
  return withBlock(document, blockId, (block) =>
    block.kind === "diagram"
      ? {
          ...block,
          sources: sources === undefined ? block.sources : [...sources],
          diagram: { ...block.diagram, mermaid, positions: placed },
        }
      : wrongKind("diagram"),
  );
}

/**
 * Replaces a block's `sources`: `Keep mine` and `Update` give a changed
 * record's entries the current text's digest (Report Composition
 * REQ-RC-106).
 */
export function setBlockSources(
  document: DeckDocument,
  blockId: string,
  sources: readonly Source[],
): EditResult {
  if (sources.length > deckLimits.sources)
    return limit(
      `A block records where its content came from at most ${deckLimits.sources} times.`,
    );
  if (sources.some(({ target }) => target !== null && !validDiagramRef(target)))
    return invalid("A source's target names a box or an arrow.");
  return withBlock(document, blockId, (block) => ({
    ...block,
    sources: [...sources],
  }));
}

/** Puts a box's centre at (x, y) in drawing units, keeping the text. */
export function placeBox(
  document: DeckDocument,
  blockId: string,
  box: string,
  x: number,
  y: number,
): EditResult {
  const block = blockById(document, blockId);
  if (block === null) return missingBlock;
  if (block.kind !== "diagram") return wrongKind("diagram");
  return setDiagram(document, blockId, block.diagram.mermaid, [
    ...block.diagram.positions,
    { box, x, y },
  ]);
}

/** Names once each, in UTF-8 byte order; undefined when one is no name. */
function sortedNames(names: Iterable<string>): string[] | undefined {
  const unique = [...new Set(names)];
  if (!unique.every(validDiagramRef)) return undefined;
  return unique.sort(compareCodePoints);
}

const stepRefusal = (step: number): EditResult | null => {
  if (!Number.isInteger(step) || step < 0)
    return invalid("A step is a whole number from 0.");
  if (step > deckLimits.step)
    return limit(`A slide shows at most ${deckLimits.step} steps.`);
  return null;
};

/**
 * Shows a block from step `step` on, or always for 0 (Report Composition
 * REQ-RC-104).
 */
export function setBlockStep(
  document: DeckDocument,
  blockId: string,
  step: number,
): EditResult {
  const refusal = stepRefusal(step);
  if (refusal) return refusal;
  return withBlock(document, blockId, (block) => ({ ...block, step }));
}

/** Draws a block faded, or not (Report Composition REQ-RC-107). */
export function setBlockDimmed(
  document: DeckDocument,
  blockId: string,
  dimmed: boolean,
): EditResult {
  return withBlock(document, blockId, (block) => ({ ...block, dimmed }));
}

/**
 * Shows a flowchart's boxes and arrows from step `step` on, or always for 0
 * (REQ-RC-116): each leaves the reveal it was in. `mermaid` is the text that
 * names them, which may give arrows IDs the old text lacked; the new text and
 * the reveals are one undo step.
 */
export function setDiagramSteps(
  document: DeckDocument,
  blockId: string,
  mermaid: string,
  parts: {
    readonly boxes: readonly string[];
    readonly arrows: readonly string[];
  },
  step: number,
): EditResult {
  const refusal = stepRefusal(step);
  if (refusal) return refusal;
  const boxes = sortedNames(parts.boxes);
  const arrows = sortedNames(parts.arrows);
  if (boxes === undefined || arrows === undefined)
    return invalid("A step names the boxes and arrows it shows.");
  const text = setDiagramMermaid(document, blockId, mermaid);
  if (!text.ok) return text;
  return withBlock(document, blockId, (block) =>
    block.kind === "diagram"
      ? {
          ...block,
          diagram: {
            ...block.diagram,
            mermaid,
            reveals: revealsWith(block.diagram.reveals, boxes, arrows, step),
          },
        }
      : wrongKind("diagram"),
  );
}

function revealsWith(
  reveals: readonly Reveal[],
  boxes: readonly string[],
  arrows: readonly string[],
  step: number,
): Reveal[] {
  const movedBoxes = new Set(boxes);
  const movedArrows = new Set(arrows);
  const kept = reveals.map((reveal) => ({
    step: reveal.step,
    boxes: reveal.boxes.filter((box) => !movedBoxes.has(box)),
    arrows: reveal.arrows.filter((arrow) => !movedArrows.has(arrow)),
  }));
  if (step > 0) {
    const at = kept.find((reveal) => reveal.step === step);
    const joined = {
      step,
      boxes: sortedNames([...(at?.boxes ?? []), ...boxes]) ?? [],
      arrows: sortedNames([...(at?.arrows ?? []), ...arrows]) ?? [],
    };
    if (at === undefined) kept.push(joined);
    else kept[kept.indexOf(at)] = joined;
  }
  return kept
    .filter((reveal) => reveal.boxes.length + reveal.arrows.length > 0)
    .sort((left, right) => left.step - right.step);
}

/** Dims a flowchart's boxes, or stops dimming them (REQ-RC-107). */
export function setBoxesDimmed(
  document: DeckDocument,
  blockId: string,
  boxes: readonly string[],
  dimmed: boolean,
): EditResult {
  const named = sortedNames(boxes);
  if (named === undefined) return invalid("A dimmed box names the box.");
  return withBlock(document, blockId, (block) => {
    if (block.kind !== "diagram") return wrongKind("diagram");
    const chosen = new Set(named);
    const next =
      (dimmed
        ? sortedNames([...block.diagram.dimmed_boxes, ...named])
        : block.diagram.dimmed_boxes.filter((box) => !chosen.has(box))) ?? [];
    if (next.length > deckLimits.dimmedBoxes)
      return limit(`A diagram dims at most ${deckLimits.dimmedBoxes} boxes.`);
    return { ...block, diagram: { ...block.diagram, dimmed_boxes: next } };
  });
}

/** Leaves every box where Mermaid's own layout puts it. */
export function arrangeAutomatically(
  document: DeckDocument,
  blockId: string,
): EditResult {
  const block = blockById(document, blockId);
  if (block === null) return missingBlock;
  if (block.kind !== "diagram") return wrongKind("diagram");
  return setDiagram(document, blockId, block.diagram.mermaid, []);
}

function withImage(
  document: DeckDocument,
  blockId: string,
  change: (image: ImageBody) => ImageBody,
  field: string | null = null,
) {
  return withBlock(
    document,
    blockId,
    (block) =>
      block.kind === "image"
        ? { ...block, image: change(block.image) }
        : wrongKind("image"),
    field,
  );
}

/**
 * Shows another evidence record's file, the one with SHA-256 `fileSha256`.
 * Crop, covers and marks are read in the old file's pixel grid (§10.3), so
 * they are cleared; the words are kept.
 */
export function setImageEvidence(
  document: DeckDocument,
  original: Extract<Block, { kind: "image" }>,
  evidenceRecordId: string,
  fileSha256: string,
): EditResult {
  if (!validIdentifier(evidenceRecordId) || !validSHA256Hex(fileSha256))
    return invalid("An image block shows one evidence record.");
  return withBlock(document, original.block_id, (block) => {
    // Replacement clears pixel edits. Only the immutable image the
    // analyst selected may lose its crop, covers and marks.
    if (block.kind !== "image" || block.image !== original.image)
      return invalid(
        "The selected image changed. Choose the replacement again.",
      );
    if (
      block.image.evidence_record_id === evidenceRecordId &&
      block.image.file_sha256 === fileSha256
    )
      return block;
    return {
      ...block,
      image: {
        ...block.image,
        evidence_record_id: evidenceRecordId,
        file_sha256: fileSha256,
        crop: null,
        covers: [],
        marks: [],
      },
    };
  });
}

/**
 * `Use the new file`: the block's crop, covers and marks now apply to the
 * evidence record's current file, the one with SHA-256 `fileSha256`
 * (Report Composition REQ-RC-120).
 */
export function adoptImageFile(
  document: DeckDocument,
  original: Extract<Block, { kind: "image" }>,
  fileSha256: string,
): EditResult {
  if (!validSHA256Hex(fileSha256))
    return invalid("An image block names its file by SHA-256.");
  return withBlock(document, original.block_id, (block) => {
    if (
      block.kind !== "image" ||
      block.image.evidence_record_id !== original.image.evidence_record_id ||
      block.image.file_sha256 !== original.image.file_sha256
    )
      return invalid("The selected image changed. Review the new file again.");
    return { ...block, image: { ...block.image, file_sha256: fileSha256 } };
  });
}

const finiteArea = (area: Area) =>
  [area.x, area.y, area.w, area.h].every((value) =>
    Number.isSafeInteger(value),
  );

/** Sets the kept area in the original's pixels, or `null` to keep it all. */
export function setImageCrop(
  document: DeckDocument,
  blockId: string,
  crop: Area | null,
): EditResult {
  if (crop !== null && (!finiteArea(crop) || crop.w <= 0 || crop.h <= 0))
    return invalid("A crop has whole-pixel edges and a positive size.");
  return withImage(document, blockId, (image) => ({
    ...image,
    crop: crop === null ? null : { x: crop.x, y: crop.y, w: crop.w, h: crop.h },
  }));
}

/** Replaces the areas an export removes from the image's pixels. */
export function setImageCovers(
  document: DeckDocument,
  blockId: string,
  covers: readonly Area[],
): EditResult {
  if (covers.length > deckLimits.covers)
    return limit(`An image holds at most ${deckLimits.covers} covers.`);
  if (!covers.every(finiteArea))
    return invalid("A cover has whole-pixel edges.");
  return withImage(document, blockId, (image) => ({
    ...image,
    covers: covers.map(({ x, y, w, h }) => ({ x, y, w, h })),
  }));
}

/**
 * Replaces the highlights, arrows and labels drawn over the image, in its
 * stored pixel grid (Table 7-G).
 */
export function setImageMarks(
  document: DeckDocument,
  blockId: string,
  marks: readonly Mark[],
): EditResult {
  if (marks.length > deckLimits.marks)
    return limit(`An image holds at most ${deckLimits.marks} marks.`);
  for (const mark of marks) {
    if (
      ![mark.x, mark.y, mark.w, mark.h, mark.step].every((value) =>
        Number.isSafeInteger(value),
      )
    )
      return invalid("A mark has whole-pixel coordinates.");
    if (mark.step < 0 || mark.step > deckLimits.step)
      return limit(`A step is at most ${deckLimits.step}.`);
    if (mark.kind === "label") {
      if (mark.text === "") return invalid("A label needs words.");
      const refusal = lineText(mark.text, 300, "A label");
      if (refusal) return { ok: false, refusal };
    }
  }
  return withImage(document, blockId, (image) => ({
    ...image,
    marks: marks.map(({ kind, step, color, x, y, w, h, text }) => ({
      kind,
      step,
      color,
      x,
      y,
      w,
      h,
      text,
    })),
  }));
}

export function setImageAlt(
  document: DeckDocument,
  blockId: string,
  alt: string,
): EditResult {
  const refusal = lineText(alt, 500, "Alt text");
  if (refusal) return { ok: false, refusal };
  return withImage(
    document,
    blockId,
    (image) => ({ ...image, alt }),
    `block:${blockId}:alt`,
  );
}

export function setImageCaption(
  document: DeckDocument,
  blockId: string,
  caption: string,
): EditResult {
  const refusal = lineText(caption, 300, "A caption");
  if (refusal) return { ok: false, refusal };
  return withImage(
    document,
    blockId,
    (image) => ({ ...image, caption }),
    `block:${blockId}:caption`,
  );
}

/**
 * Sets the short label beside the image, or removes it with `null`. Typing
 * the label of a badge whose color stays is one undo step.
 */
export function setImageBadge(
  document: DeckDocument,
  blockId: string,
  badge: Badge | null,
): EditResult {
  if (badge !== null) {
    const refusal = lineText(badge.label, 16, "A badge label");
    if (refusal) return { ok: false, refusal };
    if (badge.label === "")
      return invalid("A badge label has 1 to 16 characters.");
  }
  const location = findBlock(document, blockId);
  const current = location
    ? columnAt(document.slides[location.slide] as Slide, location)?.blocks[
        location.index
      ]
    : undefined;
  const typing =
    badge !== null &&
    current?.kind === "image" &&
    current.image.badge?.color === badge.color;
  return withImage(
    document,
    blockId,
    (image) => ({
      ...image,
      badge: badge === null ? null : { label: badge.label, color: badge.color },
    }),
    typing ? `block:${blockId}:badge` : null,
  );
}
