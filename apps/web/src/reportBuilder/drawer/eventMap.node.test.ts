import {
  type Block,
  deckLimits,
  readFlowchart,
  type Slide,
  textSize,
} from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import type {
  EventEnd,
  IncidentRecord,
} from "../../services/incidentRecordCatalog";
import { addSlide, emptyDeck, randomIdSource } from "../model/deckEdits";
import { sha256Hex } from "../model/sha256";
import { draftEventMap, eventMapLimits, mapOrder } from "./eventMap";

const uuid = (n: number) =>
  `30000000-0000-4000-8000-${n.toString(16).padStart(12, "0")}`;

const host = (n: number, name: string): IncidentRecord => ({
  kind: "host",
  recordId: uuid(n),
  title: { field: "host.display_name", text: name },
  detail: null,
  time: null,
  body: null,
  fields: {},
  attachedEvidence: [],
  sortTs: null,
  ends: [],
});
const account = (n: number, name: string | null): IncidentRecord => ({
  ...host(n, ""),
  kind: "account",
  title: name === null ? null : { field: "identity.upn", text: name },
});
const end = (record: IncidentRecord, displayText = ""): EventEnd => ({
  kind: record.kind === "host" ? "host" : "account",
  recordId: record.recordId,
  displayText: displayText || (record.title?.text ?? ""),
});
const event = (
  n: number,
  sortTs: string | null,
  synopsis: string,
  ends: readonly EventEnd[],
): IncidentRecord => ({
  kind: "event",
  recordId: uuid(n),
  title: { field: "timeline.activity_synopsis_text", text: synopsis },
  detail: null,
  time: { field: "timeline.activity_utc_text", text: `T${n}` },
  body: null,
  fields: {},
  attachedEvidence: [],
  sortTs,
  ends,
});

const ws = host(101, "WS-114");
const dc = host(102, "DC-01");
const fs = host(103, "FS-02");
const doe = account(201, "j.doe@corp.example");
const nameless = account(202, null);
const ends = new Map(
  [ws, dc, fs, doe, nameless].map((record) => [record.recordId, record]),
);

// A phish on WS-114, the account's logon to DC-01 from it, a failed copy
// from three records, a note with no ends, and a return to WS-114.
const events = [
  event(5, "2026-11-02T08:20:00Z", "Copy to FS-02 failed", [
    end(ws),
    end(fs),
    end(nameless, "svc-backup"),
  ]),
  event(1, "2026-11-02T08:14:00Z", "Phishing link opened", [end(ws)]),
  event(3, "2026-11-02T08:15:00.5+00:00", "Logon to DC-01", [
    end(doe, "j.doe"),
    end(dc),
  ]),
  event(2, "2026-11-02T08:15:00.25Z", "Credentials entered", [
    end(ws),
    end(doe, "j.doe"),
  ]),
  event(6, null, "Analyst note", []),
  event(4, "2026-11-02T08:15:00.500Z", "Return to WS-114", [
    end(dc, "dc-01.corp"),
    end(ws),
  ]),
];

async function draft(list: readonly IncidentRecord[]): Promise<Slide> {
  const drafted = await draftEventMap(list, ends);
  if (!drafted.ok) throw new Error(drafted.message);
  return drafted.slide;
}

describe("Report builder event map drafting", () => {
  it("draws ends as boxes in order of first appearance, two-ended events as numbered lines without arrowheads, other events as numbered circles joined to their ends, and a numbered key beside it, the same whatever order the events were selected in", async () => {
    const slide = await draft(events);
    expect(await draft([...events].reverse())).toEqual(slide);
    expect(
      await draft([
        events[3],
        events[0],
        events[5],
        events[1],
        events[4],
        events[2],
      ] as IncidentRecord[]),
    ).toEqual(slide);

    expect(slide.title).toBe("Event map");
    const [row] = slide.rows;
    expect(row?.columns.map((column) => column.width)).toEqual([8, 4]);
    const map = row?.columns[0]?.blocks[0];
    if (map?.kind !== "diagram") throw new Error("no map");
    expect(map.diagram.mermaid).toBe(
      [
        "flowchart LR",
        '  n1("WS-114")',
        '  n2("j.doe")',
        '  n3("DC-01")',
        '  n4("FS-02")',
        '  n5("svc-backup")',
        '  n6(("1"))',
        "  n6 e1@--- n1",
        '  n1 e2@---|"2"| n2',
        '  n2 e3@---|"3"| n3',
        '  n3 e4@---|"4"| n1',
        '  n7(("5"))',
        "  n7 e5@--- n1",
        "  n7 e6@--- n4",
        "  n7 e7@--- n5",
        '  n8(("6"))',
        "",
      ].join("\n"),
    );
    const reading = readFlowchart(map.diagram.mermaid);
    if (!reading.ok) throw new Error("unread");
    expect(reading.chart.arrows.every((arrow) => arrow.head === "none")).toBe(
      true,
    );
    expect(map.diagram).toMatchObject({
      positions: [],
      reveals: [],
      dimmed_boxes: [],
      marks: [],
    });
    // What its announcement counts: the events, every box and circle, and
    // every line.
    expect(await draftEventMap(events, ends)).toMatchObject({
      counts: { events: 6, boxes: 8, lines: 7 },
    });

    // Every box, line and circle names its record; the label of a box is
    // the event's display text, its source the record's title field.
    const source = async (
      record: IncidentRecord,
      target: string,
      field = record.title?.field ?? "identity.display_name",
    ) => ({
      record_id: record.recordId,
      field,
      text_sha256: await sha256Hex(record.title?.text ?? ""),
      target,
    });
    expect(map.sources).toEqual([
      await source(ws, "n1"),
      await source(doe, "n2"),
      await source(dc, "n3"),
      await source(fs, "n4"),
      await source(nameless, "n5"),
      await source(events[1] as IncidentRecord, "n6"),
      await source(events[3] as IncidentRecord, "e2"),
      await source(events[2] as IncidentRecord, "e3"),
      await source(events[5] as IncidentRecord, "e4"),
      await source(events[0] as IncidentRecord, "n7"),
      await source(events[4] as IncidentRecord, "n8"),
    ]);

    const [key, ...more] = row?.columns[1]?.blocks ?? [];
    expect(more).toEqual([]);
    if (key?.kind !== "text") throw new Error("no key");
    expect(key.text).toEqual({
      size: "small",
      content: [
        {
          kind: "list",
          ordered: true,
          items: [
            "Phishing link opened",
            "Credentials entered",
            "Logon to DC-01",
            "Return to WS-114",
            "Copy to FS-02 failed",
            "Analyst note",
          ].map((words, index) => ({
            marker: `${index + 1}.`,
            content: [
              { kind: "bold", text: `T${index + 1}` },
              { kind: "plain", text: ` ${words}` },
            ],
          })),
        },
      ],
    });
    expect(key.sources.map((entry) => entry.target)).toEqual(
      Array(12).fill(null),
    );
    expect(key.sources.map((entry) => entry.record_id)).toEqual(
      [1, 2, 3, 4, 5, 6].flatMap((n) => [uuid(n), uuid(n)]),
    );

    // The slide goes into a deck as it is, given fresh IDs, and the deck
    // stays valid.
    const added = addSlide(emptyDeck(), 0, randomIdSource, slide);
    expect(added).toMatchObject({ ok: true });
  });

  it("numbers events by sort time to the nanosecond across zones, those without one last, ties by record ID", () => {
    const at = (n: number, sortTs: string | null) => event(n, sortTs, "", []);
    const ordered = mapOrder([
      at(9, null),
      at(8, null),
      at(7, "2026-11-02T09:00:00.000000001+01:00"),
      at(6, "2026-11-02T08:00:00Z"),
      at(5, "2026-11-02T07:59:59.999999999Z"),
      at(4, "2026-11-02T08:00:00.1Z"),
      at(3, "2026-11-02T08:00:00.100Z"),
      at(2, "not a time"),
    ]);
    expect(ordered.map((record) => record.recordId)).toEqual(
      [5, 6, 7, 3, 4, 2, 8, 9].map(uuid),
    );
  });

  it("refuses more than 50 events or a map of more than 150 boxes, naming the limit, and an end no longer in the incident", async () => {
    const many = Array.from({ length: eventMapLimits.events + 1 }, (_, n) =>
      event(1000 + n, null, "e", []),
    );
    expect(await draftEventMap(many, ends)).toEqual({
      ok: false,
      message: "A map holds at most 50 events.",
    });
    expect(await draftEventMap(many.slice(0, 50), ends)).toMatchObject({
      ok: true,
    });
    // 50 events each naming three new hosts: 150 ends.
    const wide = Array.from({ length: 50 }, (_, n) =>
      event(
        2000 + n,
        null,
        "e",
        [0, 1, 2].map((k) => end(host(3000 + n * 3 + k, `h${n * 3 + k}`))),
      ),
    );
    expect(await draftEventMap(wide, ends)).toEqual({
      ok: false,
      message: "A map holds at most 150 boxes; these events need 200.",
    });
    expect(
      await draftEventMap(
        [event(1, null, "e", [end(host(999, "gone"))])],
        ends,
      ),
    ).toEqual({
      ok: false,
      message:
        "A host or account these events name is no longer in the incident.",
    });
  });

  it("continues a key longer than a text block's limit in the next block", async () => {
    const long = "x".repeat(2_400);
    const slide = await draft(
      [1, 2, 3, 4, 5].map((n) => event(n, null, `${n}${long}`, [])),
    );
    const key = slide.rows[0]?.columns[1]?.blocks ?? [];
    // Each block is one numbered list, and the numbering carries on.
    const items = (block: Block | undefined) => {
      const [list, ...more] = block?.text?.content ?? [];
      if (list?.kind !== "list" || !list.ordered || more.length > 0)
        throw new Error("the key is not one numbered list");
      return list.items;
    };
    expect(key.map((block) => items(block).length)).toEqual([2, 2, 1]);
    for (const block of key)
      expect(
        textSize(block.text?.content ?? []).characters <=
          deckLimits.textCharacters,
      ).toBe(true);
    expect(
      key.flatMap((block) => items(block).map((item) => item.marker)),
    ).toEqual(["1.", "2.", "3.", "4.", "5."]);
    expect(items(key[2])[0]?.content).toEqual([
      { kind: "bold", text: "T5" },
      { kind: "plain", text: ` 5${long}` },
    ]);
  });

  it("maps thirty events with branches, failures and a return with every event once and no line without a recorded event, the same for any selection order", async () => {
    const hosts = Array.from({ length: 8 }, (_, n) => host(400 + n, `H${n}`));
    const accounts = [account(500, "admin"), account(501, "svc")];
    const known = new Map(
      [...hosts, ...accounts].map((record) => [record.recordId, record]),
    );
    const at = (n: number) => hosts[n] as IncidentRecord;
    const user = (n: number) => accounts[n] as IncidentRecord;
    // [ends] per event, by time: a phish, a branch to three hosts, failed
    // copies, a host none of the others name, events with no ends, and a
    // return to the first host.
    const plan: IncidentRecord[][] = [
      [at(0)],
      [at(0), user(0)],
      [user(0), at(1)],
      [at(1), at(2)],
      [at(1), at(3)],
      [at(1), at(4)],
      [at(1), at(2), at(3)],
      [at(2), at(5)],
      [at(5)],
      [at(3), at(5)],
      [],
      [at(4), user(1)],
      [user(1), at(6)],
      [at(6), at(5)],
      [at(6)],
      [at(5), at(2)],
      [at(2), at(1)],
      [],
      [at(1), user(0), at(4)],
      [at(4), at(7)],
      [at(7)],
      [at(7), at(3)],
      [at(3), at(6), user(1)],
      [user(1)],
      [at(6), at(1)],
      [at(1), at(0)],
      [at(0), user(0)],
      [],
      [user(0)],
      [at(4), at(0)],
    ];
    const thirty = plan.map((list, n) =>
      event(
        700 + n,
        n === 17
          ? null
          : `2026-11-02T08:${String(10 + n).padStart(2, "0")}:00Z`,
        n % 7 === 3 ? `Copy ${n} failed` : `Event ${n}`,
        list.map((record) => end(record)),
      ),
    );
    const drafted = await draftEventMap(thirty, known);
    if (!drafted.ok) throw new Error(drafted.message);
    const shuffled = (seed: number) =>
      [...thirty].sort(
        (a, b) =>
          ((Number.parseInt(a.recordId.slice(-4), 16) * seed) % 31) -
          ((Number.parseInt(b.recordId.slice(-4), 16) * seed) % 31),
      );
    for (const seed of [3, 7, 11, 13, 17])
      expect(await draftEventMap(shuffled(seed), known)).toEqual(drafted);

    const map = drafted.slide.rows[0]?.columns[0]?.blocks[0];
    if (map?.kind !== "diagram") throw new Error("no map");
    const reading = readFlowchart(map.diagram.mermaid);
    if (!reading.ok) throw new Error("unread");
    const { boxes, arrows } = reading.chart;
    // The number each event got: its place in time, the untimed one last.
    const ordered = mapOrder(thirty);
    const numberOf = new Map(
      ordered.map((record, index) => [record.recordId, String(index + 1)]),
    );
    expect(ordered.at(-1)?.recordId).toBe(uuid(717));
    const recordOf = new Map(
      map.sources.map((entry) => [entry.target, entry.record_id]),
    );
    const circles = boxes.filter((box) => box.shape === "circle");
    const numbered = arrows.filter((arrow) => arrow.label !== "");
    // Every event once: as a numbered line or a numbered circle.
    expect([...circles, ...numbered].map((part) => part.label).sort()).toEqual(
      Array.from({ length: 30 }, (_, n) => String(n + 1)).sort(),
    );
    // Every other box is a host or account some event names, each once.
    const named = new Set(
      thirty.flatMap((record) => record.ends.map((e) => e.recordId)),
    );
    const ends = boxes.filter((box) => box.shape !== "circle");
    expect(ends.map((box) => recordOf.get(box.id)).sort()).toEqual(
      [...named].sort(),
    );
    // No line without a recorded event: a numbered line joins exactly its
    // event's two ends, and an unlabelled one joins an event's circle to one
    // of that event's ends, once each.
    for (const arrow of arrows) {
      expect(arrow.head).toBe("none");
      const record = thirty.find((each) =>
        arrow.label !== ""
          ? numberOf.get(each.recordId) === arrow.label
          : circles.find((box) => box.id === arrow.from)?.label ===
            numberOf.get(each.recordId),
      );
      if (record === undefined)
        throw new Error(`arrow ${arrow.index} unexplained`);
      const sides = [arrow.from, arrow.to].map((id) => recordOf.get(id ?? ""));
      if (arrow.label !== "") {
        expect(record.ends.map((e) => e.recordId)).toEqual(sides);
        expect(recordOf.get(arrow.id ?? "")).toBe(record.recordId);
      } else expect(record.ends.map((e) => e.recordId)).toContain(sides[1]);
    }
    for (const record of thirty.filter((each) => each.ends.length !== 2)) {
      const circle = circles.find(
        (box) => box.label === numberOf.get(record.recordId),
      );
      expect(recordOf.get(circle?.id ?? "")).toBe(record.recordId);
      expect(
        arrows
          .filter((arrow) => arrow.from === circle?.id)
          .map((arrow) => recordOf.get(arrow.to)),
      ).toEqual(record.ends.map((e) => e.recordId));
    }
  });
});
