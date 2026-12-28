import { deckLimits } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import type { IncidentRecord } from "../../services/incidentRecordCatalog";
import {
  eventSources,
  recordCopy,
  recordLabel,
  recordLine,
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
      content: [
        {
          kind: "paragraph",
          lines: [
            [
              { kind: "bold", text: "08:14" },
              { kind: "plain", text: " Password sprayed" },
            ],
          ],
        },
      ],
      copied: [synopsis, time],
    });
    const title = { field: "note.title", text: "Plan" };
    const body = { field: "note.body", text: "Line one\r\nLine\u0007two" };
    expect(recordCopy(record({ kind: "note", title, body }))).toEqual({
      content: [
        { kind: "paragraph", lines: [[{ kind: "bold", text: "Plan" }]] },
        {
          kind: "paragraph",
          lines: [
            [{ kind: "plain", text: "Line one" }],
            [{ kind: "plain", text: "Line two" }],
          ],
        },
      ],
      copied: [title, body],
    });
    // Copied text is its characters. What would be a mark when typed in a
    // text box stays text, and an empty line still parts two paragraphs.
    const marked = {
      field: "note.body",
      text: "- **not bold** and *.log\n1. `x` :badge[A]{.red}\n```\n\n:seg[a]{.red}",
    };
    expect(
      recordCopy(record({ kind: "note", title, body: marked })).content,
    ).toEqual([
      { kind: "paragraph", lines: [[{ kind: "bold", text: "Plan" }]] },
      {
        kind: "paragraph",
        lines: [
          [{ kind: "plain", text: "- **not bold** and *.log" }],
          [{ kind: "plain", text: "1. `x` :badge[A]{.red}" }],
          [{ kind: "plain", text: "```" }],
        ],
      },
      {
        kind: "paragraph",
        lines: [[{ kind: "plain", text: ":seg[a]{.red}" }]],
      },
    ]);
    const starred = { field: "timeline.activity_synopsis_text", text: "**x**" };
    expect(recordLine(record({ kind: "event", title: starred, time }))).toEqual(
      [
        { kind: "bold", text: "08:14" },
        { kind: "plain", text: " **x**" },
      ],
    );
    expect(recordCopy(record({ kind: "note", title }))).toEqual({
      content: [
        { kind: "paragraph", lines: [[{ kind: "bold", text: "Plan" }]] },
      ],
      copied: [title],
    });
    expect(recordCopy(record({}))).toEqual({
      content: [
        { kind: "paragraph", lines: [[{ kind: "plain", text: "WS-114" }]] },
      ],
      copied: [{ field: "host.display_name", text: "WS-114" }],
    });
  });

  it("copies nothing from a record without a main text or longer than a text block holds", () => {
    expect(recordCopy(record({ title: null }))).toEqual({
      content: null,
      copied: [],
    });
    const long = "x".repeat(deckLimits.textCharacters + 1);
    expect(
      recordCopy(record({ title: { field: "host.display_name", text: long } })),
    ).toEqual({ content: null, copied: [] });
    // A record of more lines than a text block holds parts is not copied.
    const lines = {
      field: "note.body",
      text: "a\n".repeat(deckLimits.textParts),
    };
    expect(
      recordCopy(record({ kind: "note", body: lines, title: lines })),
    ).toEqual({ content: null, copied: [] });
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
