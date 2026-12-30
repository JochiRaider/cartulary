import {
  type Block,
  checkDeckDocument,
  type DeckDocument,
  deckSchemaID,
  type InlineItem,
  type JSONValue,
  readDeckDocument,
  type Slide,
  type TextContent,
  type TextNode,
} from "@cartulary/slide-kit";
import { expect } from "vitest";
import type { ObservationClock } from "../../services/asyncObservation";
import type { DeckResource } from "../../services/reportCompositionClient";
import type { RecoveryStorage } from "../recoveryStorage";
import type { EditResult, IdSource } from "./deckEdits";
import { contentCharacters, plainContent } from "./slideText";

/** Predictable IDs: s_t1, b_t2, … */
export function counterIds(): IdSource {
  let next = 0;
  return (prefix) => {
    next += 1;
    return `${prefix}_t${next}`;
  };
}

/** Characters in one form, for the content of a text block. */
export const styled = (
  kind: "plain" | "bold" | "italic" | "code",
  words: string,
): InlineItem => ({ kind, text: words });

/** A paragraph of one line. */
export const paragraph = (...items: InlineItem[]): TextNode => ({
  kind: "paragraph",
  lines: [items],
});

/** A text block that holds `content`, or characters without forms. */
export const text = (
  blockId: string,
  content: string | TextContent = "",
): Block => ({
  block_id: blockId,
  kind: "text",
  height: null,
  step: 0,
  dimmed: false,
  sources: [],
  text: {
    content: typeof content === "string" ? plainContent(content) : content,
    size: "normal",
  },
  diagram: null,
  image: null,
});

/** A text block's characters as they are read on the slide. */
export const wordsOf = (block: Block | undefined) =>
  block?.text ? contentCharacters(block.text.content) : undefined;

export const image = (blockId: string, evidenceRecordId: string): Block => ({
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
    file_sha256: "a".repeat(64),
    crop: { x: 0, y: 0, w: 10, h: 10 },
    covers: [{ x: 1, y: 1, w: 2, h: 2 }],
    badge: { label: "1", color: "red" },
    alt: "alt",
    caption: "caption",
    marks: [
      { kind: "box", step: 0, color: "red", x: 0, y: 0, w: 1, h: 1, text: "" },
    ],
  },
});

export const diagram = (
  blockId: string,
  mermaid = "flowchart LR\n",
): Block => ({
  block_id: blockId,
  kind: "diagram",
  height: 1,
  step: 0,
  dimmed: false,
  sources: [],
  text: null,
  diagram: { mermaid, positions: [], reveals: [], dimmed_boxes: [], marks: [] },
  image: null,
});

/** A one-row slide; each argument is one column's blocks, widths even. */
export function slide(slideId: string, ...columns: Block[][]): Slide {
  const shown = columns.length === 0 ? [[]] : columns;
  return {
    slide_id: slideId,
    title: "",
    notes: "",
    rows: [
      {
        height: null,
        columns: shown.map((blocks) => ({ width: 12 / shown.length, blocks })),
      },
    ],
  };
}

export const deck = (...slides: Slide[]): DeckDocument => ({
  schema_id: deckSchemaID,
  slides,
});

/** The server's checks: structure and limits, then strict JSON and 4 MiB. */
export function expectServerAccepts(document: DeckDocument) {
  expect(checkDeckDocument(document as unknown as JSONValue)).toMatchObject({
    ok: true,
  });
  expect(readDeckDocument(JSON.stringify(document))).toMatchObject({
    ok: true,
  });
}

/** The document of an accepted edit, after the server's checks. */
export function accepted(result: EditResult): DeckDocument {
  if (!result.ok) throw new Error(`edit refused: ${result.refusal.message}`);
  expectServerAccepts(result.document);
  return result.document;
}

export function refused(result: EditResult) {
  if (result.ok) throw new Error("edit accepted");
  return result.refusal;
}

/** Deeply frozen, so an edit that mutates its input throws. */
export function frozen<T>(value: T): T {
  if (typeof value === "object" && value !== null) {
    for (const member of Object.values(value)) frozen(member);
    Object.freeze(value);
  }
  return value;
}

/** A clock whose timers run only when the test advances it. */
export function manualClock() {
  let now = 0;
  let timers: { at: number; run: () => void; id: number }[] = [];
  let ids = 0;
  const clock: ObservationClock = {
    now: () => now,
    schedule: (run, milliseconds) => {
      const id = ++ids;
      timers.push({ at: now + milliseconds, run, id });
      return () => {
        timers = timers.filter((timer) => timer.id !== id);
      };
    },
  };
  return {
    clock,
    /** Moves time on, running due timers and settling promises between them. */
    async advance(milliseconds: number) {
      const end = now + milliseconds;
      await settle();
      for (;;) {
        const due = timers
          .filter((timer) => timer.at <= end)
          .sort((a, b) => a.at - b.at || a.id - b.id)[0];
        if (due === undefined) break;
        timers = timers.filter((timer) => timer !== due);
        now = due.at;
        due.run();
        await settle();
      }
      now = end;
      await settle();
    },
  };
}

/** Lets pending promise callbacks run. */
const settle = () => new Promise<void>((resolve) => setTimeout(resolve, 0));

/** A sessionStorage stand-in; `refuseWrites` makes it throw as a full one does. */
export function memoryStorage() {
  const entries = new Map<string, string>();
  const state = { refuseWrites: false };
  const storage: RecoveryStorage = {
    get length() {
      return entries.size;
    },
    key: (index) => [...entries.keys()][index] ?? null,
    getItem: (key) => entries.get(key) ?? null,
    setItem: (key, value) => {
      if (state.refuseWrites)
        throw new DOMException(
          "The quota has been exceeded.",
          "QuotaExceededError",
        );
      entries.set(key, value);
    },
    removeItem: (key) => {
      entries.delete(key);
    },
  };
  return { storage, entries, state };
}

export const accountId = "40000000-0000-4000-8000-000000000001";
export const incidentId = "10000000-0000-4000-8000-000000000001";
export const compositionId = "70000000-0000-4000-8000-000000000001";

export function resource(
  document: DeckDocument,
  draftVersion: number,
  overrides: Partial<DeckResource> = {},
): DeckResource {
  return {
    composition_id: compositionId,
    incident_id: incidentId,
    title: "Deck",
    draft_version: draftVersion,
    document,
    document_sha256: "0".repeat(64),
    created_at: "2026-12-17T00:00:00Z",
    updated_at: "2026-12-17T00:00:00Z",
    updated_by_user_id: accountId,
    retired_at: null,
    ...overrides,
  };
}
