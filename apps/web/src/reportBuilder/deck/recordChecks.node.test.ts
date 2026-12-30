import {
  type Block,
  type DeckDocument,
  editFlowchart,
  type Flowchart,
  type FlowchartEdit,
  readFlowchart,
  type Source,
} from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import type {
  IncidentRecord,
  IncidentRecordKind,
} from "../../services/incidentRecordCatalog";
import { recordCopy, recordSources } from "../drawer/recordInsertion";
import { blockById } from "../model/deckEdits";
import {
  accepted,
  deck,
  diagram,
  frozen,
  paragraph,
  slide,
  styled,
  text,
} from "../model/deckModelTestSupport";
import { sha256Hex } from "../model/sha256";
import {
  type CurrentRecord,
  changedRecords,
  checkedEntries,
  deckChanges,
  keepMine,
  recordReads,
  sourceFields,
  updateFromRecord,
} from "./recordChecks";

const id = (kind: number, n: number) =>
  `7000000${kind}-0000-4000-8000-${String(n).padStart(12, "0")}`;
const host = id(1, 1);
const first = id(2, 1);
const second = id(2, 2);
const note = id(3, 1);
const synopsis = "timeline.activity_synopsis_text";
const time = "timeline.activity_utc_text";
const hostName = "host.display_name";

const source = async (
  recordId: string,
  field: string,
  copied: string,
  target: string | null = null,
): Promise<Source> => ({
  record_id: recordId,
  field,
  text_sha256: await sha256Hex(copied),
  target,
});

const withSources = (block: Block, sources: readonly Source[]): Block => ({
  ...block,
  sources,
});

function record(
  kind: IncidentRecordKind,
  recordId: string,
  fields: Readonly<Record<string, string>>,
): IncidentRecord {
  const title = kind === "event" ? synopsis : hostName;
  return {
    kind,
    recordId,
    title:
      fields[title] === undefined
        ? null
        : { field: title, text: fields[title] },
    detail: null,
    time:
      fields[time] === undefined ? null : { field: time, text: fields[time] },
    body: null,
    fields,
    attachedEvidence: [],
    sortTs: null,
    ends: [],
  };
}

async function present(
  now: IncidentRecord,
  fields: readonly string[],
): Promise<Extract<CurrentRecord, { state: "present" }>> {
  const digests = new Map<string, string>();
  for (const field of fields)
    digests.set(field, await sha256Hex(now.fields[field] ?? ""));
  return { state: "present", record: now, digests };
}

/** A flowchart's text after the kit's edits, from an empty one. */
function flowchart(...edits: FlowchartEdit[]): string {
  const read = (value: string): Flowchart => {
    const reading = readFlowchart(value);
    if (!reading.ok) throw new Error("unreadable flowchart");
    return reading.chart;
  };
  let value = "flowchart LR\n";
  for (const edit of edits) value = editFlowchart(read(value), edit);
  return value;
}

// A host renamed from WS-114 to WS-115, an event whose synopsis changed, an
// event that did not, and a note deleted, copied into a deck before it opened.
async function fixture() {
  const map = flowchart(
    { kind: "add_box", id: "n1", label: "WS-114", shape: "round" },
    { kind: "add_box", id: "n2", label: "j.doe", shape: "round" },
    {
      kind: "add_arrow",
      id: "e1",
      from: "n1",
      to: "n2",
      label: "1",
      line: "solid",
      head: "none",
    },
  );
  const opened = frozen(
    deck(
      slide(
        "s_one",
        [
          withSources(text("b_host", "WS-114"), [
            await source(host, hostName, "WS-114"),
          ]),
          withSources(diagram("b_map", map), [
            await source(host, hostName, "WS-114", "n1"),
            await source(first, synopsis, "Password sprayed", "e1"),
          ]),
        ],
        [
          withSources(
            text("b_key", [
              {
                kind: "list",
                ordered: true,
                items: [
                  {
                    marker: "1.",
                    content: [
                      styled("bold", "08:14"),
                      styled("plain", " Password sprayed"),
                    ],
                  },
                  {
                    marker: "2.",
                    content: [
                      styled("bold", "08:20"),
                      styled("plain", " Logon"),
                    ],
                  },
                ],
              },
            ]),
            [
              await source(first, synopsis, "Password sprayed"),
              await source(first, time, "08:14"),
              await source(second, synopsis, "Logon"),
              await source(second, time, "08:20"),
            ],
          ),
        ],
      ),
      slide("s_two", [
        withSources(text("b_note", [paragraph(styled("bold", "Scope"))]), [
          await source(note, "note.title", "Scope"),
        ]),
        withSources(
          text("b_same", [
            paragraph(styled("bold", "08:20"), styled("plain", " Logon")),
          ]),
          [
            await source(second, synopsis, "Logon"),
            await source(second, time, "08:20"),
          ],
        ),
      ]),
    ),
  );
  // Content copied after the deck opened, from the host's old text.
  const later = frozen({
    ...opened,
    slides: [
      ...opened.slides,
      slide("s_three", [
        withSources(text("b_later", "WS-114"), [
          await source(host, hostName, "WS-114"),
        ]),
      ]),
    ],
  } satisfies DeckDocument);
  const hostNow = await present(
    record("host", host, { [hostName]: "WS-115" }),
    [hostName],
  );
  const firstNow = await present(
    record("event", first, {
      [synopsis]: "Password spraying",
      [time]: "08:14",
    }),
    [synopsis, time],
  );
  const secondNow = await present(
    record("event", second, { [synopsis]: "Logon", [time]: "08:20" }),
    [synopsis, time],
  );
  const current = new Map<string, CurrentRecord>([
    [host, hostNow],
    [first, firstNow],
    [second, secondNow],
    [note, { state: "gone", kind: "note" }],
  ]);
  return {
    opened,
    later,
    checked: checkedEntries(opened),
    current,
    hostNow,
    firstNow,
  };
}

const block = (document: DeckDocument, blockId: string) => {
  const found = blockById(document, blockId);
  if (found === null) throw new Error(`no block ${blockId}`);
  return found;
};

describe("deck change checks", () => {
  it("reads each record the deck copied from once, by its field's kind, at most 100 a request, in the order the kinds are offered, skipping fields of no offered kind", async () => {
    const hosts = Array.from({ length: 150 }, (_, index) => id(4, index));
    const document = deck(
      slide("s_one", [
        withSources(text("b_one", "x"), [
          ...(await Promise.all(
            hosts.map((recordId) => source(recordId, hostName, "x")),
          )),
          await source(first, synopsis, "x"),
          await source(id(5, 1), "finding.statement", "x"),
          await source(id(6, 1), "other.text", "x"),
        ]),
        withSources(text("b_two", "y"), [
          await source(first, time, "y"),
          await source(note, "note.body", "y"),
          await source(hosts[0] as string, "host.fqdn", "y"),
        ]),
      ]),
    );
    expect(recordReads(document, ["event", "host", "account", "note"])).toEqual(
      [
        { kind: "event", recordIds: [first] },
        { kind: "host", recordIds: hosts.slice(0, 100) },
        { kind: "host", recordIds: hosts.slice(100) },
        { kind: "note", recordIds: [note] },
      ],
    );
    const fields = sourceFields(document);
    expect([...(fields.get(first) ?? [])]).toEqual([synopsis, time]);
    expect([...(fields.get(hosts[0] as string) ?? [])]).toEqual([
      hostName,
      "host.fqdn",
    ]);
  });

  it("offers each block whose copied text changed or whose record left the incident since the deck opened, Update only where the record's text now has a place, and nothing for unchanged or later content", async () => {
    const { opened, later, checked, current } = await fixture();
    const changes = deckChanges(later, current, checked);
    expect(Object.fromEntries(changes.blocks)).toEqual({
      // Update is offered with each text it would change: the block's own
      // text whole, or a box's label, beside the text it would put.
      b_host: [
        {
          recordId: host,
          kind: "host",
          name: "WS-115",
          updates: [{ place: "text", now: "WS-114", next: "WS-115" }],
        },
      ],
      b_map: [
        {
          recordId: host,
          kind: "host",
          name: "WS-115",
          updates: [{ place: "label", now: "WS-114", next: "WS-115" }],
        },
        // Its arrow's label is the event's number, which Update leaves.
        {
          recordId: first,
          kind: "event",
          name: "Password spraying",
          updates: [],
        },
      ],
      // A key holds several records' text, so the copy has no one place.
      b_key: [
        {
          recordId: first,
          kind: "event",
          name: "Password spraying",
          updates: [],
        },
      ],
      b_note: [{ recordId: note, kind: "note", name: null, updates: [] }],
    });
    expect([...changes.slides]).toEqual(["s_one", "s_two"]);
    // A read that failed says nothing: its records are not offered.
    expect(
      changedRecords(
        block(opened, "b_host"),
        new Map([[first, current.get(first) as CurrentRecord]]),
        checked,
      ),
    ).toEqual([]);
    expect(deckChanges(later, new Map(), checked).blocks.size).toBe(0);
  });

  it("Keep mine gives a record's entries the digest of its text now or drops a removed record's entries, and the offer returns when that is undone", async () => {
    const { opened, checked, current, firstNow } = await fixture();
    const kept = accepted(keepMine("b_key", first, firstNow)(opened, () => ""));
    expect(block(kept, "b_key").sources).toEqual([
      await source(first, synopsis, "Password spraying"),
      await source(first, time, "08:14"),
      await source(second, synopsis, "Logon"),
      await source(second, time, "08:20"),
    ]);
    expect(block(kept, "b_key")).toMatchObject({
      text: block(opened, "b_key").text,
    });
    const dropped = accepted(
      keepMine("b_note", note, { state: "gone", kind: "note" })(kept, () => ""),
    );
    expect(block(dropped, "b_note").sources).toEqual([]);
    const after = deckChanges(dropped, current, checked).blocks;
    expect(after.has("b_key")).toBe(false);
    expect(after.has("b_note")).toBe(false);
    // Undo brings the earlier entries back, and with them the offer.
    expect(deckChanges(opened, current, checked).blocks.has("b_key")).toBe(
      true,
    );
    // A later change of the same text is offered again.
    const again = new Map(current);
    again.set(
      first,
      await present(
        record("event", first, {
          [synopsis]: "Password spray",
          [time]: "08:14",
        }),
        [synopsis, time],
      ),
    );
    expect(deckChanges(dropped, again, checked).blocks.has("b_key")).toBe(true);
  });

  it("Update puts the record's text now in a text block it alone filled with that copy's entries, relabels a box but not a numbered arrow, and changes nothing where the text has no place", async () => {
    const { opened, checked, current, hostNow, firstNow } = await fixture();
    const copy = recordCopy(hostNow.record);
    const fresh = await recordSources(host, copy.copied, null);
    const textEdit = updateFromRecord(block(opened, "b_host"), hostNow, fresh);
    if (textEdit === null) throw new Error("no text update");
    const updated = accepted(textEdit(opened, () => ""));
    expect(block(updated, "b_host")).toMatchObject({
      text: {
        content: [
          { kind: "paragraph", lines: [[{ kind: "plain", text: "WS-115" }]] },
        ],
        size: "normal",
      },
      sources: [await source(host, hostName, "WS-115")],
    });

    const mapEdit = updateFromRecord(block(updated, "b_map"), hostNow, []);
    if (mapEdit === null) throw new Error("no map update");
    const relabelled = accepted(mapEdit(updated, () => ""));
    const map = block(relabelled, "b_map");
    if (map.kind !== "diagram") throw new Error("not a diagram");
    const chart = readFlowchart(map.diagram.mermaid);
    if (!chart.ok) throw new Error("unreadable");
    expect(chart.chart.boxes.map((box) => [box.id, box.label])).toEqual([
      ["n1", "WS-115"],
      ["n2", "j.doe"],
    ]);
    expect(chart.chart.arrows.map((arrow) => arrow.label)).toEqual(["1"]);
    expect(map.sources).toEqual([
      await source(host, hostName, "WS-115", "n1"),
      await source(first, synopsis, "Password sprayed", "e1"),
    ]);
    const left = deckChanges(relabelled, current, checked).blocks;
    expect(left.has("b_host")).toBe(false);
    expect(left.get("b_map")?.map((change) => change.recordId)).toEqual([
      first,
    ]);

    expect(updateFromRecord(block(opened, "b_map"), firstNow, [])).toBeNull();
    expect(updateFromRecord(block(opened, "b_key"), firstNow, [])).toBeNull();
  });
});
