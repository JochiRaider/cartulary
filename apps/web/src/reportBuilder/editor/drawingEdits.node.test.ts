import type { Source } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import {
  cleanLabel,
  drawingChange,
  nextArrowNumber,
  partLabel,
  readableFlowchart,
} from "./drawingEdits";

const text = [
  "flowchart LR",
  "  a[Mailbox] --> b[Workstation]",
  "  b --> c[Fileserver]",
  "",
].join("\n");

const source = (target: string | null): Source => ({
  record_id: "00000000-0000-4000-8000-000000000001",
  field: "timeline.activity_synopsis_text",
  text_sha256: "0".repeat(64),
  target,
});

const chartOf = (mermaid: string) => {
  const chart = readableFlowchart(mermaid);
  if (chart === null) throw new Error(`unreadable: ${mermaid}`);
  return chart;
};

/** The lines of `before` that `after` no longer holds. */
const lost = (before: string, after: string) => {
  const kept = new Set(after.split("\n"));
  return before.split("\n").filter((line) => !kept.has(line));
};

describe("drawing changes", () => {
  it("add a box or an arrow as new lines only, place a dropped box by hand, and target the copied sources at the new part", () => {
    const body = { mermaid: text, positions: [], sources: [source(null)] };
    const typed = drawingChange(body, {
      kind: "add_box",
      label: "New box",
      group: null,
      at: null,
      copied: [],
    });
    if (!typed.ok) throw new Error(typed.message);
    expect(lost(text, typed.mermaid)).toEqual([]);
    const typedChart = chartOf(typed.mermaid);
    expect(typedChart.boxes).toHaveLength(4);
    expect(typed.focus).toEqual({
      kind: "box",
      id: typedChart.boxes[3]?.id,
    });
    expect(typed.label).toBe(true);
    expect(typed.positions).toEqual([]);
    expect(typed.sources).toEqual([source(null)]);
    expect(typed.message).toBe("Box added");

    const dropped = drawingChange(body, {
      kind: "add_box",
      label: "WS-207",
      group: null,
      at: { x: 40, y: -12 },
      copied: [source(null)],
    });
    if (!dropped.ok || dropped.focus?.kind !== "box") throw new Error("no box");
    const id = dropped.focus.id;
    expect(partLabel(chartOf(dropped.mermaid), dropped.focus)).toBe("WS-207");
    expect(dropped.label).toBe(false);
    expect(dropped.positions).toEqual([{ box: id, x: 40, y: -12 }]);
    expect(dropped.sources).toEqual([source(null), source(id)]);

    const connected = drawingChange(body, {
      kind: "connect",
      from: "a",
      to: "c",
      label: "3",
      copied: [source(null)],
    });
    if (!connected.ok || connected.focus?.kind !== "arrow")
      throw new Error("no arrow");
    expect(lost(text, connected.mermaid)).toEqual([]);
    const arrow = chartOf(connected.mermaid).arrows.find(
      (each) =>
        connected.focus?.kind === "arrow" &&
        each.index === connected.focus.index,
    );
    expect([arrow?.from, arrow?.to, arrow?.label]).toEqual(["a", "c", "3"]);
    expect(connected.sources).toEqual([source(null), source(arrow?.id ?? "")]);
    expect(connected.message).toBe("Arrow added");
  });

  it("delete a box with its placement, its arrows and the sources naming them, and focus the first box left", () => {
    const deleted = drawingChange(
      {
        mermaid: text,
        positions: [
          { box: "a", x: 0, y: 0 },
          { box: "b", x: 100, y: 0 },
        ],
        sources: [source("b"), source(null), source("a")],
      },
      { kind: "delete", part: { kind: "box", id: "b" } },
    );
    if (!deleted.ok) throw new Error(deleted.message);
    const chart = chartOf(deleted.mermaid);
    expect(chart.boxes.map((box) => box.id)).not.toContain("b");
    expect(
      chart.arrows.every((each) => each.from !== "b" && each.to !== "b"),
    ).toBe(true);
    expect(deleted.positions).toEqual([{ box: "a", x: 0, y: 0 }]);
    expect(deleted.sources).toEqual([source(null), source("a")]);
    expect(deleted.focus).toEqual({ kind: "box", id: chart.boxes[0]?.id });
    expect(deleted.message).toBe("Box deleted");
  });

  it("give a box an icon of the deck icon list, change it and take it away on the box's own line, keeping its label, placement and sources", () => {
    const body = {
      mermaid: text,
      positions: [{ box: "c", x: 40, y: 80 }],
      sources: [source("c"), source(null)],
    };
    const given = drawingChange(body, {
      kind: "icon",
      box: "c",
      icon: "server",
    });
    if (!given.ok) throw new Error(given.message);
    expect(given.mermaid).toBe(
      text.replace("c[Fileserver]", 'c[Fileserver]@{ icon: "deck:server" }'),
    );
    expect(chartOf(given.mermaid).boxes[2]).toMatchObject({
      id: "c",
      label: "Fileserver",
      icon: "server",
    });
    // The box stays where it was placed, with what was copied into it.
    expect(given.positions).toEqual(body.positions);
    expect(given.sources).toEqual(body.sources);
    expect(given.focus).toEqual({ kind: "box", id: "c" });
    expect(given.label).toBe(false);
    expect(given.message).toBe("Icon changed");

    const changed = drawingChange(
      { ...body, mermaid: given.mermaid },
      { kind: "icon", box: "c", icon: "database" },
    );
    if (!changed.ok) throw new Error(changed.message);
    expect(lost(given.mermaid, changed.mermaid)).toEqual([
      '  b --> c[Fileserver]@{ icon: "deck:server" }',
    ]);
    expect(chartOf(changed.mermaid).boxes[2]?.icon).toBe("database");
    expect(changed.message).toBe("Icon changed");

    const taken = drawingChange(
      { ...body, mermaid: changed.mermaid },
      { kind: "icon", box: "c", icon: null },
    );
    if (!taken.ok) throw new Error(taken.message);
    expect(taken.mermaid).toBe(text);
    expect(taken.positions).toEqual(body.positions);
    expect(taken.message).toBe("Icon removed");

    // A shape takes the icon's place, and the label stays.
    const shaped = drawingChange(
      { ...body, mermaid: given.mermaid },
      { kind: "shape", box: "c", shape: "cylinder" },
    );
    if (!shaped.ok) throw new Error(shaped.message);
    expect(chartOf(shaped.mermaid).boxes[2]).toMatchObject({
      label: "Fileserver",
      shape: "cylinder",
      icon: null,
    });
    // A box that shows its ID keeps showing it under its icon.
    const bare = drawingChange(
      { mermaid: "flowchart LR\n  a --> b\n", positions: [], sources: [] },
      { kind: "icon", box: "b", icon: "user" },
    );
    if (!bare.ok) throw new Error(bare.message);
    expect(chartOf(bare.mermaid).boxes[1]).toMatchObject({
      label: "b",
      icon: "user",
    });
  });

  it("relabel in place with spaces cleaned, refuse a label no drawing can show, and refuse text the editor cannot read", () => {
    const body = { mermaid: text, positions: [], sources: [] };
    const part = { kind: "box", id: "c" } as const;
    const renamed = drawingChange(body, {
      kind: "label",
      part,
      text: "  File   server ",
    });
    if (!renamed.ok) throw new Error(renamed.message);
    expect(partLabel(chartOf(renamed.mermaid), part)).toBe("File server");
    expect(lost(text, renamed.mermaid)).toEqual(["  b --> c[Fileserver]"]);
    expect(renamed.focus).toEqual(part);

    expect(cleanLabel("one\ttwo  \n  three")).toBe("one two\nthree");
    expect(cleanLabel("bell\u0007")).toBeNull();
    expect(
      drawingChange(body, { kind: "label", part, text: "bell\u0007" }),
    ).toEqual({
      ok: false,
      message:
        "That label holds characters a drawing cannot show, so nothing changed.",
    });
    expect(
      drawingChange(
        {
          mermaid: "sequenceDiagram\n  A->>B: hi\n",
          positions: [],
          sources: [],
        },
        { kind: "delete", part },
      ).ok,
    ).toBe(false);
    expect(readableFlowchart("sequenceDiagram\n  A->>B: hi\n")).toBeNull();
  });

  it("number a new arrow after the arrows labelled with whole numbers", () => {
    expect(nextArrowNumber(chartOf(text))).toBe(1);
    expect(
      nextArrowNumber(
        chartOf(
          "flowchart LR\n  a -->|1| b\n  b -->|10| c\n  c -->|x| d\n  d -->|07| a\n",
        ),
      ),
    ).toBe(11);
  });
});
