import type { DiagramBody } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import { readableFlowchart } from "./drawingEdits";
import {
  pick,
  pickedBoxes,
  pickedTargets,
  revealSteps,
  selectionNow,
  targetSteps,
} from "./drawingSelection";

const chartOf = (mermaid: string) => {
  const chart = readableFlowchart(mermaid);
  if (chart === null) throw new Error("unreadable");
  return chart;
};

const text = [
  "flowchart LR",
  "  subgraph g1[Site]",
  "    subgraph g2[Rack]",
  "      a",
  "    end",
  "    b",
  "  end",
  "  a e1@--> b",
  "  b --> c",
  "  c --> g1",
].join("\n");

const body = (reveals: DiagramBody["reveals"]): DiagramBody => ({
  mermaid: text,
  positions: [],
  reveals,
  dimmed_boxes: [],
  marks: [],
});

describe("Report builder drawing selection", () => {
  it("selects a part alone or toggles it in order, an arrow with its ends, and keeps only parts the text still holds", () => {
    const chart = chartOf(text);
    const box = (id: string) => ({ kind: "box", id }) as const;
    let picked = pick(chart, [], box("c"), false);
    picked = pick(chart, picked, box("a"), true);
    expect(pickedBoxes(picked)).toEqual(["c", "a"]);
    // Shift with a click, or Space, takes a selected part out.
    expect(pickedBoxes(pick(chart, picked, box("c"), true))).toEqual(["a"]);
    // A click alone starts again.
    expect(pickedBoxes(pick(chart, picked, box("b"), false))).toEqual(["b"]);
    // An arrow brings its two ends, after the boxes chosen before; a group
    // end comes as the group.
    const arrow = pick(chart, picked, { kind: "arrow", index: 1 }, true);
    expect(arrow).toEqual([
      box("c"),
      box("a"),
      { kind: "arrow", index: 1, from: "b", to: "c" },
      box("b"),
    ]);
    expect(pick(chart, [], { kind: "arrow", index: 2 }, false)).toEqual([
      { kind: "arrow", index: 2, from: "c", to: "g1" },
      box("c"),
      { kind: "group", id: "g1" },
    ]);
    // A name the chart lacks picks nothing.
    expect(pick(chart, picked, box("gone"), true)).toEqual(picked);
    // After the text changes, an arrow whose index now names other ends
    // drops out.
    const later = chartOf("flowchart LR\n  a --> c\n  c --> b");
    expect(selectionNow(later, arrow)).toEqual([box("c"), box("a"), box("b")]);
  });

  it("acts on the boxes in a selected group and the groups inside it, and reads each box's and named arrow's step, the last reveal naming it winning", () => {
    const chart = chartOf(text);
    expect(pickedTargets(chart, [{ kind: "group", id: "g1" }])).toEqual({
      boxes: ["a", "b"],
      arrows: [],
    });
    const targets = pickedTargets(chart, [
      { kind: "group", id: "g2" },
      { kind: "box", id: "a" },
      { kind: "arrow", index: 0, from: "a", to: "b" },
      { kind: "arrow", index: 1, from: "b", to: "c" },
    ]);
    expect(targets).toEqual({ boxes: ["a"], arrows: [0, 1] });
    const diagram = body([
      { step: 1, boxes: ["a"], arrows: ["e1"] },
      { step: 3, boxes: ["a"], arrows: [] },
    ]);
    expect([...revealSteps(diagram)]).toEqual([
      ["a", 3],
      ["e1", 1],
    ]);
    // The second arrow has no ID, so no reveal can name it: always shown.
    expect(targetSteps(chart, diagram, targets)).toEqual([3, 1, 0]);
  });
});
