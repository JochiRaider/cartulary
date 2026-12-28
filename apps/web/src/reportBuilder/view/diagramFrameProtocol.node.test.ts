import { describe, expect, it } from "vitest";

import {
  diagramFrameFontFamilies,
  diagramFrameFonts,
  readDiagramFrameFonts,
  readDiagramFrameReply,
  readDiagramFrameRequest,
} from "./diagramFrameProtocol";

const body = {
  mermaid: "flowchart LR\n  a --> b",
  positions: [{ box: "a", x: 10, y: -20 }],
  reveals: [{ step: 2, boxes: ["b"], arrows: ["L_a_b_0"] }],
  dimmed_boxes: ["a"],
  marks: [],
};

// The files the slide kit draws the deck's sans family from.
const sansFiles = [
  "liberation/LiberationSans-Regular.ttf",
  "noto-sans-symbols-2/NotoSansSymbols2-Regular.ttf",
  "noto-sans-math/NotoSansMath-Regular.ttf",
  "noto-sans-symbols/NotoSansSymbols-Regular.ttf",
  "noto-emoji/NotoEmoji-wght.ttf",
  "adobe-notdef/AND-Regular.otf",
  "liberation/LiberationSans-Bold.ttf",
  "liberation/LiberationSans-Italic.ttf",
  "liberation/LiberationSans-BoldItalic.ttf",
];

describe("diagram frame messages", () => {
  it("writes the fonts message from the page's read of each file of the sans family and reads it back by path, and refuses one with a file missing or not bytes", async () => {
    expect(diagramFrameFontFamilies).toEqual(["Liberation Sans"]);
    const read = new Map<string, ArrayBuffer>();
    const message = await diagramFrameFonts(async (path) => {
      expect(read.has(path)).toBe(false);
      const bytes = new ArrayBuffer(read.size + 1);
      read.set(path, bytes);
      return bytes;
    });
    expect([...read.keys()]).toEqual(sansFiles);
    expect(Object.keys(message)).toEqual(["fonts"]);
    expect(Object.keys(message.fonts)).toEqual(sansFiles);
    for (const path of sansFiles)
      expect(message.fonts[path]).toBe(read.get(path));
    // A file the page cannot read leaves no message to send.
    await expect(
      diagramFrameFonts(async (path) => {
        if (path.includes("AND-Regular")) throw new Error("not read");
        return new ArrayBuffer(1);
      }),
    ).rejects.toThrow("not read");

    // The frame takes each file it draws with and leaves any other member.
    const files = readDiagramFrameFonts({
      ...message,
      extra: "dropped",
      fonts: {
        ...message.fonts,
        "liberation/LiberationMono-Regular.ttf": new ArrayBuffer(1),
      },
    });
    expect([...(files ?? [])]).toEqual(
      sansFiles.map((path) => [path, read.get(path)]),
    );
    const without = (path: string) =>
      Object.fromEntries(
        Object.entries(message.fonts).filter(([name]) => name !== path),
      );
    for (const bad of [
      null,
      "cartulary.diagram_frame.ready",
      {},
      { fonts: null },
      { fonts: [] },
      { fonts: without("noto-emoji/NotoEmoji-wght.ttf") },
      { fonts: { ...message.fonts, "adobe-notdef/AND-Regular.otf": "AND" } },
      {
        fonts: {
          ...message.fonts,
          "liberation/LiberationSans-Bold.ttf": new Uint8Array(4),
        },
      },
      // A draw request is not a fonts message, and a fonts message is no
      // draw request.
      { request: 1, blockID: "diagram-1", body },
    ])
      expect(readDiagramFrameFonts(bad)).toBeNull();
    expect(readDiagramFrameRequest(message)).toBeNull();
  });

  it("reads a draw request into a fresh body with known members only and no marks", () => {
    const sent = {
      request: 3,
      blockID: "diagram-1",
      extra: "dropped",
      body: {
        ...body,
        positions: [{ ...body.positions[0], extra: true }],
        marks: [{ kind: "box" }],
      },
    };
    const read = readDiagramFrameRequest(sent);
    expect(read).toEqual({ request: 3, blockID: "diagram-1", body });
    expect(read?.body.positions[0]).not.toBe(sent.body.positions[0]);
  });

  it("refuses draw requests with a bad request number, block ID, text, positions, reveals or dimmed boxes", () => {
    const request = { request: 1, blockID: "diagram-1", body };
    for (const bad of [
      null,
      "draw",
      [request],
      { ...request, request: 0 },
      { ...request, request: 1.5 },
      { ...request, blockID: "has space" },
      { ...request, body: { ...body, mermaid: 1 } },
      {
        ...request,
        body: { ...body, positions: [{ box: "a", x: 0.5, y: 0 }] },
      },
      { ...request, body: { ...body, positions: [null] } },
      {
        ...request,
        body: { ...body, reveals: [{ step: 0, boxes: [], arrows: [] }] },
      },
      {
        ...request,
        body: { ...body, reveals: [{ step: 1, boxes: [1], arrows: [] }] },
      },
      { ...request, body: { ...body, reveals: undefined } },
      { ...request, body: { ...body, dimmed_boxes: undefined } },
      { ...request, body: { ...body, dimmed_boxes: [1] } },
    ])
      expect(readDiagramFrameRequest(bad)).toBeNull();
  });

  it("reads a drawing reply and a fault reply into fresh results", () => {
    const drawn = {
      request: 2,
      line: null,
      result: {
        ok: true,
        type: "flowchart",
        svgs: ["<svg/>", "<svg/>"],
        revealSteps: [2],
        places: null,
        misreadLine: null,
        extra: 1,
      },
    };
    expect(readDiagramFrameReply(drawn)).toEqual({
      request: 2,
      line: null,
      result: {
        ok: true,
        type: "flowchart",
        svgs: ["<svg/>", "<svg/>"],
        revealSteps: [2],
        places: null,
        misreadLine: null,
      },
    });
    expect(
      readDiagramFrameReply({
        request: 4,
        line: 3,
        result: {
          ok: false,
          fault: { reason: "diagram_construct_refused", construct: "img" },
        },
      }),
    ).toEqual({
      request: 4,
      line: 3,
      result: {
        ok: false,
        fault: { reason: "diagram_construct_refused", construct: "img" },
      },
    });
  });

  it("refuses replies with an unknown type, reason or construct, too many drawings, mismatched reveal steps or a bad line", () => {
    const ok = {
      ok: true,
      type: "sequence",
      svgs: ["<svg/>"],
      revealSteps: [],
      places: null,
      misreadLine: null,
    };
    const fault = {
      ok: false,
      fault: { reason: "diagram_unparsable", construct: null },
    };
    for (const bad of [
      { request: 1, line: null, result: { ...ok, type: "mindmap" } },
      { request: 1, line: null, result: { ...ok, svgs: [] } },
      {
        request: 1,
        line: null,
        result: {
          ...ok,
          svgs: Array(22).fill("<svg/>"),
          revealSteps: Array(21).fill(1),
        },
      },
      { request: 1, line: null, result: { ...ok, revealSteps: [1] } },
      {
        request: 1,
        line: null,
        result: { ...ok, svgs: ["<svg/>", "<svg/>"], revealSteps: [0] },
      },
      {
        request: 1,
        line: null,
        result: { ...fault, fault: { reason: "other", construct: null } },
      },
      {
        request: 1,
        line: null,
        result: {
          ...fault,
          fault: { reason: "diagram_construct_refused", construct: "script" },
        },
      },
      { request: 1, line: 0, result: fault },
      { request: 0, line: null, result: fault },
      { request: 1, result: fault },
    ])
      expect(readDiagramFrameReply(bad)).toBeNull();
  });

  it("reads a flowchart's places as names and finite numbers only, and refuses malformed places, too many boxes or places on another type", () => {
    const rect = { x: 1, y: 2.5, width: 30, height: 12 };
    const places = {
      view: { x: -4, y: -4, width: 200, height: 90 },
      boxes: [{ id: "a", rect, extra: "dropped" }],
      groups: [{ id: "g1", rect }],
      arrows: [
        {
          index: 0,
          id: null,
          from: "a",
          to: "b",
          start: { x: 0, y: 0 },
          middle: { x: 5, y: 5 },
          end: { x: 10, y: 10 },
        },
      ],
      extra: [],
    };
    const reply = (
      type: string,
      value: unknown,
      misreadLine: unknown = null,
    ) => ({
      request: 1,
      line: null,
      result: {
        ok: true,
        type,
        svgs: ["<svg/>"],
        revealSteps: [],
        places: value,
        misreadLine,
      },
    });
    expect(
      readDiagramFrameReply(reply("flowchart", places, 3))?.result,
    ).toMatchObject({ ok: true, misreadLine: 3 });
    const read = readDiagramFrameReply(reply("flowchart", places));
    expect(read?.result).toEqual({
      ok: true,
      type: "flowchart",
      svgs: ["<svg/>"],
      revealSteps: [],
      misreadLine: null,
      places: {
        view: places.view,
        boxes: [{ id: "a", rect }],
        groups: [{ id: "g1", rect }],
        arrows: places.arrows,
      },
    });
    const arrow = places.arrows[0];
    const lineless = reply("flowchart", places);
    delete (lineless.result as { misreadLine?: unknown }).misreadLine;
    for (const bad of [
      lineless,
      reply("sequence", places),
      reply("sequence", null, 2),
      reply("flowchart", null, 2),
      reply("flowchart", places, 0),
      reply("flowchart", places, 1.5),
      reply("flowchart", places, "2"),
      reply("flowchart", undefined),
      reply("flowchart", { ...places, view: { ...places.view, width: -1 } }),
      reply("flowchart", { ...places, boxes: [{ id: "has space", rect }] }),
      reply("flowchart", {
        ...places,
        boxes: [{ id: "a", rect: { ...rect, x: Number.NaN } }],
      }),
      reply("flowchart", {
        ...places,
        boxes: Array(81).fill({ id: "a", rect }),
      }),
      reply("flowchart", { ...places, groups: undefined }),
      reply("flowchart", { ...places, arrows: [{ ...arrow, index: -1 }] }),
      reply("flowchart", { ...places, arrows: [{ ...arrow, id: "" }] }),
      reply("flowchart", {
        ...places,
        arrows: [{ ...arrow, end: { x: "1", y: 2 } }],
      }),
    ])
      expect(readDiagramFrameReply(bad)).toBeNull();
  });
});
