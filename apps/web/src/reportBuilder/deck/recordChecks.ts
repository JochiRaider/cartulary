// Change checks when a deck opens (Report Composition REQ-RC-106, Design
// §13.2): the text a deck copied from incident records is compared with the
// records' text now, read through the workbook query's record-ID predicate,
// one request per record kind for each 100 records. A block whose copy
// changed is offered `Keep mine`, and `Update` where the record's text now
// has a place in the block, with each text `Update` would change beside the
// text it would put. Nothing here changes the deck until the analyst
// chooses, and either choice is one ordinary edit that Undo reverses.

import {
  type Block,
  type DeckDocument,
  deckBlocks,
  type Source,
  type TextContent,
} from "@cartulary/slide-kit";

import {
  type IncidentRecord,
  type IncidentRecordKind,
  recordKindOfField,
  recordReadLimit,
} from "../../services/incidentRecordCatalog";
import { labelLine, recordCopy, recordName } from "../drawer/recordInsertion";
import { drawingChange, readableFlowchart } from "../editor/drawingEdits";
import type { DrawingPart } from "../editor/drawingGeometry";
import type { DeckEdit } from "../model/DeckController";
import {
  blockById,
  type EditResult,
  setBlockSources,
  setDiagram,
  setTextContent,
} from "../model/deckEdits";
import { sameJSON } from "../model/deckMerge";
import { contentCharacters } from "../model/slideText";

/** A record a deck copied from, as the incident holds it now. */
export type CurrentRecord =
  | {
      readonly state: "present";
      readonly record: IncidentRecord;
      /**
       * SHA-256 of the text now in each field the deck's entries name, of
       * the empty text for a field that has none.
       */
      readonly digests: ReadonlyMap<string, string>;
    }
  | { readonly state: "gone"; readonly kind: IncidentRecordKind };

/** One read of a deck's opening check: up to 100 records of one kind. */
export interface RecordRead {
  readonly kind: IncidentRecordKind;
  readonly recordIds: readonly string[];
}

function* entries(
  document: DeckDocument,
): Generator<{ readonly block: Block; readonly source: Source }> {
  for (const slide of document.slides)
    for (const block of deckBlocks(slide))
      for (const source of block.sources) yield { block, source };
}

/**
 * The reads a deck's opening check makes: each record its entries name,
 * once, by the kind its field belongs to, in the order offered and then the
 * deck's order. A field of a kind this deployment does not offer is skipped.
 */
export function recordReads(
  document: DeckDocument,
  offered: readonly IncidentRecordKind[],
): RecordRead[] {
  const byKind = new Map<IncidentRecordKind, Set<string>>(
    offered.map((kind) => [kind, new Set()]),
  );
  for (const { source } of entries(document)) {
    const kind = recordKindOfField(source.field);
    if (kind !== null) byKind.get(kind)?.add(source.record_id);
  }
  return [...byKind].flatMap(([kind, ids]) => {
    const all = [...ids];
    const reads: RecordRead[] = [];
    for (let at = 0; at < all.length; at += recordReadLimit)
      reads.push({ kind, recordIds: all.slice(at, at + recordReadLimit) });
    return reads;
  });
}

/** The fields each record's entries name, by record. */
export function sourceFields(
  document: DeckDocument,
): ReadonlyMap<string, ReadonlySet<string>> {
  const fields = new Map<string, Set<string>>();
  for (const { source } of entries(document)) {
    const named = fields.get(source.record_id) ?? new Set<string>();
    named.add(source.field);
    fields.set(source.record_id, named);
  }
  return fields;
}

const entryKey = (blockId: string, source: Source) =>
  JSON.stringify([blockId, source.record_id, source.field, source.target]);

/**
 * The entries a deck's opening check covers: those the deck held when it
 * opened. Content copied later was read later, so it is not offered.
 */
export function checkedEntries(document: DeckDocument): ReadonlySet<string> {
  const keys = new Set<string>();
  for (const { block, source } of entries(document))
    keys.add(entryKey(block.block_id, source));
  return keys;
}

/** One text `Update` would change: the text now and the text it would put. */
export interface UpdateText {
  /** A text block's whole text, or the label of a box or an arrow. */
  readonly place: "text" | "label";
  readonly now: string;
  readonly next: string;
}

/** A changed record of a block, as the analyst is offered it. */
export interface RecordChange {
  readonly recordId: string;
  readonly kind: IncidentRecordKind;
  /** The record's main text now; null when it is no longer in the incident. */
  readonly name: string | null;
  /**
   * The texts `Update` would change, a text block's own or each label's in
   * the order the block's entries name them. `Update` is offered when there
   * is one.
   */
  readonly updates: readonly UpdateText[];
}

/** What the open deck shows of its opening check. */
export interface DeckChanges {
  /** Each block with a changed record, by `block_id`, records in entry order. */
  readonly blocks: ReadonlyMap<string, readonly RecordChange[]>;
  /** The slides holding such a block. */
  readonly slides: ReadonlySet<string>;
}

export const noDeckChanges: DeckChanges = {
  blocks: new Map(),
  slides: new Set(),
};

// A number label stays: an event map's lines and circles are labelled with
// their event's number, which Update leaves.
const numberLabel = (label: string) => /^[0-9]+$/.test(label.trim());

interface LabelUpdate {
  readonly part: DrawingPart;
  /** The label now. */
  readonly label: string;
  /** The label `Update` gives. */
  readonly text: string;
}

/** The labels Update gives the parts a record's entries name. */
function labelUpdates(block: Block, record: IncidentRecord): LabelUpdate[] {
  if (block.kind !== "diagram") return [];
  const chart = readableFlowchart(block.diagram.mermaid);
  if (chart === null) return [];
  const updates: LabelUpdate[] = [];
  const seen = new Set<string>();
  for (const source of block.sources) {
    const { target } = source;
    if (
      source.record_id !== record.recordId ||
      target === null ||
      seen.has(target)
    )
      continue;
    seen.add(target);
    const now = record.fields[source.field];
    const text = now === undefined ? null : labelLine(now);
    if (text === null) continue;
    const box = chart.boxes.find((item) => item.id === target);
    const arrow = chart.arrows.find((item) => item.id === target);
    const label = box?.label ?? arrow?.label;
    if (label === undefined || numberLabel(label) || label === text) continue;
    updates.push({
      part: box
        ? { kind: "box", id: box.id }
        : { kind: "arrow", index: (arrow as { index: number }).index },
      label,
      text,
    });
  }
  return updates;
}

/** The content a text block takes from Update, or null when it has none. */
function textUpdate(block: Block, record: IncidentRecord): TextContent | null {
  if (
    block.kind !== "text" ||
    !block.sources.every((source) => source.record_id === record.recordId)
  )
    return null;
  const { content } = recordCopy(record);
  return content === null || sameJSON(content, block.text.content)
    ? null
    : content;
}

/**
 * What `Update` would change in the block, with what it would put. A text
 * block's two texts are its characters as the slide shows them, so a marked
 * word is a word of the text.
 */
function updateTexts(block: Block, record: IncidentRecord): UpdateText[] {
  const content = textUpdate(block, record);
  if (content !== null && block.kind === "text")
    return [
      {
        place: "text",
        now: contentCharacters(block.text.content),
        next: contentCharacters(content),
      },
    ];
  return labelUpdates(block, record).map(({ label, text }) => ({
    place: "label",
    now: label,
    next: text,
  }));
}

const changedMeanwhile: EditResult = {
  ok: false,
  refusal: {
    kind: "missing",
    message: "This block changed meanwhile, so nothing changed.",
  },
};

/** The changed records of one block, in the order its entries name them. */
export function changedRecords(
  block: Block,
  current: ReadonlyMap<string, CurrentRecord>,
  checked: ReadonlySet<string>,
): RecordChange[] {
  const changed = new Map<string, RecordChange>();
  for (const source of block.sources) {
    const now = current.get(source.record_id);
    if (
      now === undefined ||
      changed.has(source.record_id) ||
      !checked.has(entryKey(block.block_id, source)) ||
      (now.state === "present" &&
        now.digests.get(source.field) === source.text_sha256)
    )
      continue;
    changed.set(
      source.record_id,
      now.state === "gone"
        ? {
            recordId: source.record_id,
            kind: now.kind,
            name: null,
            updates: [],
          }
        : {
            recordId: source.record_id,
            kind: now.record.kind,
            name: recordName(now.record),
            updates: updateTexts(block, now.record),
          },
    );
  }
  return [...changed.values()];
}

/** The deck's changed blocks and the slides that hold them. */
export function deckChanges(
  document: DeckDocument,
  current: ReadonlyMap<string, CurrentRecord>,
  checked: ReadonlySet<string>,
): DeckChanges {
  const blocks = new Map<string, readonly RecordChange[]>();
  const slides = new Set<string>();
  for (const slide of document.slides)
    for (const block of deckBlocks(slide)) {
      const changed = changedRecords(block, current, checked);
      if (changed.length === 0) continue;
      blocks.set(block.block_id, changed);
      slides.add(slide.slide_id);
    }
  return blocks.size === 0 ? noDeckChanges : { blocks, slides };
}

// The record's entries take the digest of the text now in their field.
const kept = (
  sources: readonly Source[],
  recordId: string,
  digests: ReadonlyMap<string, string>,
) =>
  sources.map((source) =>
    source.record_id === recordId
      ? {
          ...source,
          text_sha256: digests.get(source.field) ?? source.text_sha256,
        }
      : source,
  );

/**
 * `Keep mine`: the record's entries in the block take the digest of its text
 * now, so the offer returns only when the text changes again; a record no
 * longer in the incident loses its entries.
 */
export function keepMine(
  blockId: string,
  recordId: string,
  now: CurrentRecord,
): DeckEdit {
  return (document) => {
    const block = blockById(document, blockId);
    const sources = block?.sources ?? [];
    return setBlockSources(
      document,
      blockId,
      now.state === "gone"
        ? sources.filter((source) => source.record_id !== recordId)
        : kept(sources, recordId, now.digests),
    );
  };
}

/**
 * `Update`: the record's text now goes where the builder put the copy, and
 * the entries take its digest. A text block that only this record filled
 * takes the text the Incident panel inserts for it now, with that copy's
 * entries; a box or an arrow named by an entry takes the field's text as its
 * label unless its label is a number. Null when nothing would change.
 */
export function updateFromRecord(
  block: Block,
  now: Extract<CurrentRecord, { state: "present" }>,
  fresh: readonly Source[],
): DeckEdit | null {
  const blockId = block.block_id;
  const { record, digests } = now;
  const content = textUpdate(block, record);
  if (content !== null)
    return (document) => {
      const text = setTextContent(document, blockId, content);
      return text.ok ? setBlockSources(text.document, blockId, fresh) : text;
    };
  if (labelUpdates(block, record).length === 0) return null;
  return (document) => {
    const live = blockById(document, blockId);
    if (live?.kind !== "diagram") return changedMeanwhile;
    let body = {
      mermaid: live.diagram.mermaid,
      positions: live.diagram.positions,
      sources: live.sources,
    };
    for (const { part, text } of labelUpdates(live, record)) {
      const changed = drawingChange(body, { kind: "label", part, text });
      if (changed.ok)
        body = {
          mermaid: changed.mermaid,
          positions: changed.positions,
          sources: changed.sources,
        };
    }
    return setDiagram(
      document,
      blockId,
      body.mermaid,
      body.positions,
      kept(body.sources, record.recordId, digests),
    );
  };
}
