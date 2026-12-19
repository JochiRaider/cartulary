import { deckLimits } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import type { IncidentRecord } from "../../services/incidentRecordCatalog";
import {
  eventSources,
  recordCopy,
  recordLabel,
  recordName,
  recordSources,
} from "./recordInsertion";

const recordId = "30000000-0000-4000-8000-000000000001";

const record = (overrides: Partial<IncidentRecord>): IncidentRecord => ({
  kind: "host",
  recordId,
  title: { field: "host.display_name", text: "WS-114" },
  detail: null,
  time: null,
  body: null,
  fields: {},
  attachedEvidence: [],
  sortTs: null,
  ends: [],
  ...overrides,
});

describe("Incident panel record copies", () => {
  it("copies an event's time before its synopsis, a note's title over its body and otherwise the main text, naming every field copied", () => {
    const synopsis = {
      field: "timeline.activity_synopsis_text",
      text: "Password\tsprayed",
    };
    const time = { field: "timeline.activity_utc_text", text: "08:14\n" };
    expect(
      recordCopy(record({ kind: "event", title: synopsis, time })),
    ).toEqual({
      markdown: "**08:14** Password sprayed",
      copied: [synopsis, time],
    });
    const title = { field: "note.title", text: "Plan" };
    const body = { field: "note.body", text: "Line one\r\nLine\u0007two" };
    expect(recordCopy(record({ kind: "note", title, body }))).toEqual({
      markdown: "**Plan**\n\nLine one\nLine two",
      copied: [title, body],
    });
    expect(recordCopy(record({ kind: "note", title }))).toEqual({
      markdown: "**Plan**",
      copied: [title],
    });
    expect(recordCopy(record({}))).toEqual({
      markdown: "WS-114",
      copied: [{ field: "host.display_name", text: "WS-114" }],
    });
  });

  it("copies nothing from a record without a main text or longer than a text block holds", () => {
    expect(recordCopy(record({ title: null }))).toEqual({
      markdown: null,
      copied: [],
    });
    const long = "x".repeat(deckLimits.markdown + 1);
    expect(
      recordCopy(record({ title: { field: "host.display_name", text: long } })),
    ).toEqual({ markdown: null, copied: [] });
    expect(recordName(record({ title: null, kind: "finding" }))).toBe(
      "Finding without a statement",
    );
    expect(
      recordName(record({ title: { field: "host.display_name", text: "  " } })),
    ).toBe("Host without a name");
  });

  it("labels a box or arrow with the main text on one line", () => {
    expect(
      recordLabel(
        record({ title: { field: "host.display_name", text: " WS\n114 " } }),
      ),
    ).toEqual({ field: "host.display_name", text: "WS 114" });
    expect(
      recordLabel(record({ title: { field: "host.display_name", text: " " } })),
    ).toBeNull();
    expect(recordLabel(record({ title: null }))).toBeNull();
  });

  it("records each copied field's SHA-256 with the record and target", async () => {
    expect(
      await recordSources(
        recordId,
        [
          { field: "host.display_name", text: "abc" },
          { field: "", text: "dropped" },
        ],
        "A",
      ),
    ).toEqual([
      {
        record_id: recordId,
        field: "host.display_name",
        text_sha256:
          "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
        target: "A",
      },
    ]);
  });

  it("finds the events a slide's content came from, once each, in order", () => {
    const other = "30000000-0000-4000-8000-000000000002";
    expect(
      eventSources([
        { record_id: other, field: "host.display_name" },
        { record_id: recordId, field: "timeline.activity_synopsis_text" },
        { record_id: other, field: "timeline.activity_utc_text" },
        { record_id: recordId, field: "timeline.activity_utc_text" },
      ]),
    ).toEqual([recordId, other]);
  });
});
