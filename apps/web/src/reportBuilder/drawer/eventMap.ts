// A map drafted from selected Timeline events (Design §13.2, Report
// Composition REQ-RC-143): the hosts and accounts the events name as boxes,
// an event with exactly two ends as a numbered line between them, any other
// event as a numbered circle joined to its ends, and a numbered key beside
// the map. Events record which records they involved, not which way an event
// went, so no line has an arrowhead. The same events with the same record
// states give the same slide, whatever order they were selected in.

import {
  deckLimits,
  editFlowchart,
  type Flowchart,
  type FlowchartEdit,
  type ListItem,
  newArrowId,
  newBoxId,
  printFlowchart,
  readFlowchart,
  type Slide,
  type Source,
  textSize,
} from "@cartulary/slide-kit";

import {
  type IncidentRecord,
  recordTitleField,
} from "../../services/incidentRecordCatalog";
import { sha256Hex } from "../model/sha256";
import {
  labelLine,
  recordCopy,
  recordLine,
  recordName,
  recordSources,
} from "./recordInsertion";

export const eventMapLimits = Object.freeze({ events: 50, boxes: 150 });

/** What a drafted map holds, for its announcement (Design §14.2). */
export interface EventMapCounts {
  readonly events: number;
  /** Ends and circles, as the map's box limit counts them. */
  readonly boxes: number;
  readonly lines: number;
}

export type EventMapDraft =
  | {
      readonly ok: true;
      readonly slide: Slide;
      readonly counts: EventMapCounts;
    }
  | { readonly ok: false; readonly message: string };

// RFC 3339 times compare by instant, then by the fraction's digits.
const instant =
  /^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(?:\.(\d{1,9}))?(Z|[+-]\d{2}:\d{2})$/i;
function sortKey(value: string | null): readonly [number, string] | null {
  const match = value === null ? null : instant.exec(value);
  if (match === null) return null;
  const seconds = Date.parse(`${match[1]}${match[3]}`);
  return Number.isNaN(seconds)
    ? null
    : [seconds, (match[2] ?? "").padEnd(9, "0")];
}

/**
 * Events in map order: by `timeline.activity_sort_ts`, events without one
 * after those with one, ties by record ID.
 */
export function mapOrder(
  events: readonly IncidentRecord[],
): readonly IncidentRecord[] {
  const keyed = events.map((event) => ({ event, key: sortKey(event.sortTs) }));
  keyed.sort((a, b) => {
    if (a.key !== null && b.key !== null) {
      if (a.key[0] !== b.key[0]) return a.key[0] - b.key[0];
      if (a.key[1] !== b.key[1]) return a.key[1] < b.key[1] ? -1 : 1;
    } else if (a.key !== b.key) return a.key === null ? 1 : -1;
    const [x, y] = [a.event.recordId, b.event.recordId];
    return x < y ? -1 : x > y ? 1 : 0;
  });
  return keyed.map(({ event }) => event);
}

/** The boxes a map of these events holds: one per end, one per circle. */
function mapBoxCount(events: readonly IncidentRecord[]): number {
  const ends = new Set<string>();
  let circles = 0;
  for (const event of events) {
    for (const end of event.ends) ends.add(end.recordId);
    if (event.ends.length !== 2) circles += 1;
  }
  return ends.size + circles;
}

/** The limit a selection breaks, named for the analyst, or null. */
export function mapLimitMessage(
  events: readonly IncidentRecord[],
): string | null {
  if (events.length > eventMapLimits.events)
    return `A map holds at most ${eventMapLimits.events} events.`;
  const boxes = mapBoxCount(events);
  return boxes > eventMapLimits.boxes
    ? `A map holds at most ${eventMapLimits.boxes} boxes; these events need ${boxes}.`
    : null;
}

function read(text: string): Flowchart {
  const reading = readFlowchart(text);
  if (!reading.ok) throw new Error(`event map unread at line ${reading.line}`);
  return reading.chart;
}

async function titleSource(
  record: IncidentRecord,
  target: string | null,
): Promise<Source> {
  return {
    record_id: record.recordId,
    field: record.title?.field ?? recordTitleField(record.kind),
    text_sha256: await sha256Hex(record.title?.text ?? ""),
    target,
  };
}

/**
 * The `Event map` slide for `events`, whose hosts and accounts are
 * `endRecords` by record ID. The slide and its blocks carry placeholder IDs
 * that inserting it replaces.
 */
export async function draftEventMap(
  events: readonly IncidentRecord[],
  endRecords: ReadonlyMap<string, IncidentRecord>,
): Promise<EventMapDraft> {
  const limit = mapLimitMessage(events);
  if (limit !== null) return { ok: false, message: limit };
  const ordered = mapOrder(events);

  let chart = read("flowchart LR\n");
  const apply = (edit: FlowchartEdit) => {
    chart = read(editFlowchart(chart, edit));
  };
  const sources: Source[] = [];

  // Each end once, in order of first appearance.
  const boxOf = new Map<string, string>();
  for (const event of ordered)
    for (const end of event.ends) {
      if (boxOf.has(end.recordId)) continue;
      const record = endRecords.get(end.recordId);
      if (record === undefined)
        return {
          ok: false,
          message:
            "A host or account these events name is no longer in the incident.",
        };
      const id = newBoxId(chart);
      apply({
        kind: "add_box",
        id,
        label:
          labelLine(end.displayText) ?? labelLine(recordName(record)) ?? "?",
        shape: "round",
      });
      boxOf.set(end.recordId, id);
      sources.push(await titleSource(record, id));
    }

  for (const [index, event] of ordered.entries()) {
    const number = String(index + 1);
    const [first, second] = event.ends.map(
      (end) => boxOf.get(end.recordId) as string,
    );
    if (event.ends.length === 2 && first && second) {
      const id = newArrowId(chart);
      apply({
        kind: "add_arrow",
        id,
        from: first,
        to: second,
        label: number,
        line: "solid",
        head: "none",
      });
      sources.push(await titleSource(event, id));
      continue;
    }
    const circle = newBoxId(chart);
    apply({ kind: "add_box", id: circle, label: number, shape: "circle" });
    sources.push(await titleSource(event, circle));
    for (const end of event.ends)
      apply({
        kind: "add_arrow",
        id: newArrowId(chart),
        from: circle,
        to: boxOf.get(end.recordId) as string,
        label: "",
        line: "solid",
        head: "none",
      });
  }

  // The key: each event as one numbered item, as the Incident panel copies
  // it, continuing in the next block past a block's limit.
  const keys: { items: ListItem[]; sources: Source[] }[] = [];
  const fits = (items: readonly ListItem[]) => {
    const size = textSize([{ kind: "list", ordered: true, items }]);
    return (
      size.characters <= deckLimits.textCharacters &&
      size.parts <= deckLimits.textParts
    );
  };
  for (const [index, event] of ordered.entries()) {
    const copy = recordCopy(event);
    const item: ListItem = {
      marker: `${index + 1}.`,
      content:
        copy.content === null
          ? [{ kind: "plain", text: recordName(event) }]
          : recordLine(event),
    };
    const entries = await recordSources(event.recordId, copy.copied, null);
    const last = keys.at(-1);
    if (
      last !== undefined &&
      fits([...last.items, item]) &&
      last.sources.length + entries.length <= deckLimits.sources
    ) {
      last.items.push(item);
      last.sources.push(...entries);
    } else keys.push({ items: [item], sources: [...entries] });
  }

  const common = { height: null, step: 0, dimmed: false } as const;
  return {
    ok: true,
    counts: {
      events: ordered.length,
      boxes: chart.boxes.length,
      lines: chart.arrows.length,
    },
    slide: {
      slide_id: "s",
      title: "Event map",
      notes: "",
      rows: [
        {
          height: null,
          columns: [
            {
              width: 8,
              blocks: [
                {
                  ...common,
                  block_id: "b",
                  sources,
                  kind: "diagram",
                  text: null,
                  diagram: {
                    mermaid: printFlowchart(chart),
                    positions: [],
                    reveals: [],
                    dimmed_boxes: [],
                    marks: [],
                  },
                  image: null,
                },
              ],
            },
            {
              width: 4,
              blocks: keys.map((key) => ({
                ...common,
                block_id: "b",
                sources: key.sources,
                kind: "text" as const,
                text: {
                  content: [
                    { kind: "list" as const, ordered: true, items: key.items },
                  ],
                  size: "small" as const,
                },
                diagram: null,
                image: null,
              })),
            },
          ],
        },
      ],
    },
  };
}
