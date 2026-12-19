import type { DiagramBody } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import { createDiagramDrawingCache } from "./diagramDrawingCache";
import type { DiagramFrameDrawing } from "./diagramFrame";

const body: DiagramBody = {
  mermaid: "flowchart LR\n  a --> b",
  positions: [{ box: "a", x: 1, y: 2 }],
  reveals: [],
  dimmed_boxes: ["a"],
  marks: [],
};
const drawing = (label: string): DiagramFrameDrawing => ({
  result: {
    ok: true,
    type: "flowchart",
    svgs: [label],
    revealSteps: [],
    places: null,
    misreadLine: null,
  },
  line: null,
});

describe("diagram drawing cache", () => {
  it("keeps a drawing by block, text, positions, reveals and dimmed boxes and not by marks", () => {
    const cache = createDiagramDrawingCache<DiagramFrameDrawing>();
    const kept = drawing("kept");
    cache.set("diagram-1", body, kept);
    expect(
      cache.get("diagram-1", {
        ...body,
        marks: [
          {
            kind: "box",
            step: 1,
            color: "red",
            x: 0,
            y: 0,
            w: 1,
            h: 1,
            text: "",
          },
        ],
      }),
    ).toBe(kept);
    expect(cache.get("diagram-2", body)).toBeUndefined();
    expect(
      cache.get("diagram-1", { ...body, mermaid: "flowchart LR\n  a --> c" }),
    ).toBeUndefined();
    expect(
      cache.get("diagram-1", {
        ...body,
        positions: [{ box: "a", x: 1, y: 3 }],
      }),
    ).toBeUndefined();
    expect(
      cache.get("diagram-1", {
        ...body,
        reveals: [{ step: 2, boxes: ["a"], arrows: [] }],
      }),
    ).toBeUndefined();
    expect(
      cache.get("diagram-1", { ...body, dimmed_boxes: [] }),
    ).toBeUndefined();
  });

  it("drops the least recently used drawing once it holds its limit", () => {
    const cache = createDiagramDrawingCache<DiagramFrameDrawing>(2);
    const first = drawing("first");
    cache.set("diagram-1", body, first);
    cache.set("diagram-2", body, drawing("second"));
    // Using the first makes the second the least recently used.
    expect(cache.get("diagram-1", body)).toBe(first);
    cache.set("diagram-3", body, drawing("third"));
    expect(cache.size).toBe(2);
    expect(cache.get("diagram-2", body)).toBeUndefined();
    expect(cache.get("diagram-1", body)).toBe(first);
    expect(cache.get("diagram-3", body)?.result).toMatchObject({
      svgs: ["third"],
    });
  });

  it("forgets every drawing of the texts it is given, of any block, and clears", () => {
    const cache = createDiagramDrawingCache<DiagramFrameDrawing>();
    const other = { ...body, mermaid: "flowchart LR\n  x --> y" };
    cache.set("diagram-1", body, drawing("one"));
    cache.set("diagram-2", body, drawing("two"));
    cache.set("diagram-1", other, drawing("other"));
    cache.forget(new Set([body.mermaid]));
    expect(cache.get("diagram-1", body)).toBeUndefined();
    expect(cache.get("diagram-2", body)).toBeUndefined();
    expect(cache.get("diagram-1", other)?.result).toMatchObject({
      svgs: ["other"],
    });
    cache.clear();
    expect(cache.size).toBe(0);
  });
});
