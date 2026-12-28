// What the Incident panel copies from a record (Design §13.2): the text a
// record puts on a slide, and the `sources` entries that say where each
// copied field came from (Report Composition REQ-RC-106). An entry's
// `text_sha256` is the field's text as read, so a later check can tell
// whether the field changed. Inserted content is ordinary deck content and
// carries no mark of its origin on the slide.

import {
  deckLimits,
  type InlineItem,
  type Source,
  scalarCount,
  type TextNode,
  textSize,
  validLineText,
  writableLabel,
} from "@cartulary/slide-kit";

import type {
  IncidentRecord,
  IncidentRecordKind,
  RecordText,
} from "../../services/incidentRecordCatalog";
import { sha256Hex } from "../model/sha256";
import { plainContent } from "../model/slideText";

/** The drag data type the canvas recognizes while a panel drag is over it. */
export const recordDragType = "application/x-cartulary-record";

export type PanelKind = IncidentRecordKind | "screenshot";

export const panelKindNames: Readonly<Record<PanelKind, string>> = {
  event: "Events",
  host: "Hosts",
  account: "Accounts",
  finding: "Findings",
  note: "Notes",
  screenshot: "Screenshots",
};

const untitled: Readonly<Record<IncidentRecordKind, string>> = {
  event: "Event without a synopsis",
  host: "Host without a name",
  account: "Account without a name",
  finding: "Finding without a statement",
  note: "Untitled note",
};

/** A record's one-line name in the panel, menus and announcements. */
export function recordName(record: IncidentRecord): string {
  return record.title?.text.trim() || untitled[record.kind];
}

export interface RecordCopy {
  /**
   * The text block's content, or null when the record has nothing to copy.
   * Copied text is its characters: no character of a field is read as a mark.
   */
  readonly content: readonly TextNode[] | null;
  /** The fields the text was copied from. */
  readonly copied: readonly RecordText[];
}

// A text block holds tabs and line breaks but no other control characters;
// any other is copied as a space, and Windows line ends as line breaks.
const blockText = (text: string) =>
  text
    .replace(/\r\n?/g, "\n")
    // biome-ignore lint/suspicious/noControlCharactersInRegex: the characters a text block refuses.
    .replace(/[\u0000-\u0008\u000b-\u001f\u007f-\u009f]/g, " ");
// A line of text holds none, and bold text keeps no space at its ends.
const lineText = (text: string) =>
  blockText(text)
    .replace(/[\n\t]/g, " ")
    .trim();
// A run holds at least one character, so an empty field leaves none.
const run = (kind: "plain" | "bold", text: string): InlineItem[] =>
  text === "" ? [] : [{ kind, text }];
const paragraph = (...items: InlineItem[]): TextNode[] =>
  items.length === 0 ? [] : [{ kind: "paragraph", lines: [items] }];

/**
 * A record as one line: an event's time in bold before its synopsis, and
 * otherwise the record's main text. Empty when the record has none.
 */
export function recordLine(record: IncidentRecord): InlineItem[] {
  const { title } = record;
  if (title === null) return [];
  const words = lineText(title.text);
  if (record.kind !== "event" || record.time === null)
    return run("plain", words);
  const time = run("bold", lineText(record.time.text));
  return [...time, ...run("plain", time.length && words ? ` ${words}` : words)];
}

/**
 * The text a record puts in a text block: an event's time in bold before its
 * synopsis, a note's title in bold over its body, and otherwise the record's
 * main text.
 */
export function recordCopy(record: IncidentRecord): RecordCopy {
  const { title } = record;
  if (title === null) return { content: null, copied: [] };
  const content: TextNode[] = [];
  const copied: RecordText[] = [title];
  if (record.kind === "event" && record.time !== null) {
    content.push(...paragraph(...recordLine(record)));
    copied.push(record.time);
  } else if (record.kind === "note") {
    content.push(...paragraph(...run("bold", lineText(title.text))));
    if (record.body !== null) {
      content.push(...plainContent(blockText(record.body.text)));
      copied.push(record.body);
    }
  } else content.push(...plainContent(blockText(title.text)));
  const size = textSize(content);
  return size.characters > deckLimits.textCharacters ||
    size.parts > deckLimits.textParts
    ? { content: null, copied: [] }
    : { content, copied };
}

/** A label as one writable line, or null when it cannot be one. */
export function labelLine(text: string): string | null {
  const line = text
    .replace(/[\p{Cc}\p{Cs}]/gu, " ")
    .replace(/\s+/gu, " ")
    .trim();
  return line !== "" && writableLabel(line) ? line : null;
}

/** The words a record puts in a flowchart box or on an arrow: one line. */
export function recordLabel(record: IncidentRecord): RecordText | null {
  const { title } = record;
  if (title === null) return null;
  const text = lineText(title.text);
  return text === "" ? null : { field: title.field, text };
}

/** One `sources` entry per copied field, for content at `target` or none. */
export async function recordSources(
  recordId: string,
  copied: readonly RecordText[],
  target: string | null,
): Promise<Source[]> {
  const fields = copied.filter(
    ({ field }) =>
      validLineText(field) &&
      scalarCount(field) >= 1 &&
      scalarCount(field) <= 128,
  );
  return Promise.all(
    fields.map(async ({ field, text }) => ({
      record_id: recordId,
      field,
      text_sha256: await sha256Hex(text),
      target,
    })),
  );
}

/**
 * The event record IDs a slide's content came from, in the slide's order:
 * the sources whose field is a Timeline field.
 */
export function eventSources(
  sources: Iterable<Pick<Source, "record_id" | "field">>,
): string[] {
  const ids = new Set<string>();
  for (const { record_id, field } of sources)
    if (field.startsWith("timeline.")) ids.add(record_id);
  return [...ids];
}
