import {
  admitDeckSVG,
  type DiagramBody,
  deckFontFamily,
  deckFontFiles,
} from "@cartulary/slide-kit";
import { afterEach, describe, expect, it, vi } from "vitest";

import { diagramFrameTimeout, openDiagramFrame } from "./diagramFrame";
import { diagramFrameReady } from "./diagramFrameProtocol";

const body: DiagramBody = {
  mermaid: "flowchart LR\n  a --> b",
  positions: [{ box: "a", x: 1, y: 2 }],
  reveals: [],
  dimmed_boxes: ["a"],
  marks: [
    { kind: "box", step: 1, color: "red", x: 0, y: 0, w: 1, h: 1, text: "" },
  ],
};
const passive =
  '<svg height="10" viewBox="0 0 10 10" width="10" xmlns="http://www.w3.org/2000/svg"><rect fill="#000000" height="10" width="10" x="0" y="0"/></svg>\n';

// The page's reads of the deck font files: each file is its own bytes.
function fontReads() {
  const files = new Map<string, ArrayBuffer>();
  const file = vi.fn(async (path: string) => {
    const bytes = files.get(path) ?? new ArrayBuffer(2);
    files.set(path, bytes);
    return bytes;
  });
  return { files, file };
}

// The fonts message a frame is sent: the sans family's nine files, each the
// bytes the page read.
const fontsMessage = (files: ReadonlyMap<string, ArrayBuffer>) => ({
  fonts: Object.fromEntries(
    deckFontFiles([deckFontFamily]).map((path) => [path, files.get(path)]),
  ),
});
const isFonts = (message: unknown) =>
  typeof message === "object" && message !== null && "fonts" in message;

// What the page posts to a frame's window: its fonts, and then its requests.
function posts(window: Window) {
  const posted = vi.fn();
  const fonts = vi.fn();
  vi.spyOn(window, "postMessage").mockImplementation(((
    message: unknown,
    target: unknown,
  ) => {
    (isFonts(message) ? fonts : posted)(message, target);
  }) as typeof window.postMessage);
  return { posted, fonts };
}

function opened(reads = fontReads()) {
  const frame = openDiagramFrame(document, reads.file);
  const element = document.querySelector("iframe");
  if (!element?.contentWindow) throw new Error("no frame window");
  const window = element.contentWindow;
  const { posted, fonts } = posts(window);
  const send = (data: unknown, source: unknown = window, origin = "null") =>
    globalThis.window.dispatchEvent(
      new MessageEvent("message", { data, origin, source: source as Window }),
    );
  return { frame, element, posted, fonts, reads, send };
}

const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
const refusedDrawing = {
  result: {
    ok: false,
    fault: { reason: "diagram_conversion_refused", construct: null },
  },
  line: null,
};

afterEach(() => {
  document.body.replaceChildren();
  vi.restoreAllMocks();
});

describe("diagram frame on the builder page", () => {
  it("loads the frame document by URL in a sandbox that allows scripts only", () => {
    const { frame, element } = opened();
    expect(element.getAttribute("sandbox")).toBe("allow-scripts");
    expect(element.getAttribute("src")).toBe(
      "/assets/report-builder/diagram-frame.html",
    );
    // No inline document and no other permission or policy attribute.
    expect(element.getAttributeNames().sort()).toEqual([
      "aria-hidden",
      "sandbox",
      "src",
      "style",
      "tabindex",
      "title",
    ]);
    expect(element.getAttribute("aria-hidden")).toBe("true");
    frame.close();
  });

  it("asks only after the frame is ready and asks for one diagram at a time without marks", async () => {
    const { frame, posted, send } = opened();
    const first = frame.draw("diagram-1", body);
    const second = frame.draw("diagram-2", body);
    await settled();
    expect(posted).not.toHaveBeenCalled();
    send(diagramFrameReady);
    await settled();
    expect(posted.mock.calls).toEqual([
      [
        {
          request: 1,
          blockID: "diagram-1",
          body: {
            mermaid: body.mermaid,
            positions: body.positions,
            reveals: [],
            dimmed_boxes: ["a"],
          },
        },
        "*",
      ],
    ]);
    send({
      request: 1,
      line: null,
      result: {
        ok: true,
        type: "flowchart",
        svgs: [passive],
        revealSteps: [],
        places: null,
        misreadLine: null,
      },
    });
    // What the page keeps is the admission's rebuild, not the frame's string.
    const admitted = admitDeckSVG(document, passive);
    expect(admitted).not.toBeNull();
    expect(await first).toEqual({
      result: {
        ok: true,
        type: "flowchart",
        svgs: [admitted],
        revealSteps: [],
        places: null,
        misreadLine: null,
      },
      line: null,
    });
    await settled();
    expect(posted).toHaveBeenCalledTimes(2);
    expect(posted.mock.calls[1]?.[0]).toMatchObject({
      request: 2,
      blockID: "diagram-2",
    });
    send({
      request: 2,
      line: 2,
      result: {
        ok: false,
        fault: { reason: "diagram_unparsable", construct: null },
      },
    });
    expect(await second).toEqual({
      result: {
        ok: false,
        fault: { reason: "diagram_unparsable", construct: null },
      },
      line: 2,
    });
    frame.close();
  });

  it("sends a frame that becomes ready the deck font files it draws with, once and before any diagram, and asks a frame for nothing when a file cannot be read", async () => {
    const { frame, posted, fonts, reads, send } = opened();
    const order: string[] = [];
    fonts.mockImplementation(() => order.push("fonts"));
    posted.mockImplementation(() => order.push("request"));
    const drawn = frame.draw("diagram-1", body);
    await settled();
    // Nothing is read for a frame that is not ready.
    expect(reads.file).not.toHaveBeenCalled();
    send(diagramFrameReady);
    send(diagramFrameReady);
    await settled();
    expect(fonts.mock.calls).toEqual([[fontsMessage(reads.files), "*"]]);
    expect(reads.files.size).toBe(9);
    // The bytes the page read, not a copy of them.
    const sent = fonts.mock.calls[0]?.[0] as {
      fonts: Record<string, ArrayBuffer>;
    };
    for (const [path, bytes] of reads.files)
      expect(sent.fonts[path]).toBe(bytes);
    expect(order).toEqual(["fonts", "request"]);
    send({
      request: 1,
      line: 2,
      result: {
        ok: false,
        fault: { reason: "diagram_unparsable", construct: null },
      },
    });
    expect((await drawn).line).toBe(2);
    frame.close();
    document.body.replaceChildren();

    // One file cannot be read: the frame is sent nothing and asked nothing,
    // every diagram is refused, and no other frame is opened for it.
    const unread = fontReads();
    unread.file.mockImplementation(async (path) => {
      if (path.includes("NotoEmoji")) throw new Error("not read");
      return new ArrayBuffer(2);
    });
    const failed = opened(unread);
    failed.send(diagramFrameReady);
    expect(await failed.frame.draw("diagram-1", body)).toEqual(refusedDrawing);
    expect(await failed.frame.draw("diagram-2", body)).toEqual(refusedDrawing);
    expect(failed.fonts).not.toHaveBeenCalled();
    expect(failed.posted).not.toHaveBeenCalled();
    expect(document.querySelectorAll("iframe")).toHaveLength(1);
    expect(failed.element.isConnected).toBe(true);
    failed.frame.close();
  });

  it("ignores messages from another window, from an origin other than null, of another request or of the wrong shape", async () => {
    const { frame, send } = opened();
    send(diagramFrameReady);
    let answered = false;
    const drawn = frame.draw("diagram-1", body).then((drawing) => {
      answered = true;
      return drawing;
    });
    await settled();
    const reply = {
      request: 1,
      line: null,
      result: {
        ok: true,
        type: "flowchart",
        svgs: [passive],
        revealSteps: [],
        places: null,
        misreadLine: null,
      },
    };
    send(reply, window);
    send(reply, undefined, "https://cartulary.example");
    send({ ...reply, request: 2 });
    send({
      ...reply,
      result: {
        ok: true,
        type: "mindmap",
        svgs: [passive],
        revealSteps: [],
        places: null,
        misreadLine: null,
      },
    });
    await settled();
    expect(answered).toBe(false);
    send(reply);
    expect((await drawn).result.ok).toBe(true);
    frame.close();
  });

  it("refuses a whole drawing when any of its SVGs fails the deck admission", async () => {
    const { frame, send } = opened();
    send(diagramFrameReady);
    const drawn = frame.draw("diagram-1", body);
    await settled();
    send({
      request: 1,
      line: null,
      result: {
        ok: true,
        type: "flowchart",
        svgs: [
          passive,
          '<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>',
        ],
        revealSteps: [2],
        places: null,
        misreadLine: null,
      },
    });
    expect(await drawn).toEqual({
      result: {
        ok: false,
        fault: { reason: "diagram_conversion_refused", construct: null },
      },
      line: null,
    });
    frame.close();
  });

  it("discards a frame that loads again, refuses every text it was asked to draw, tells each view, never sends those texts again and draws on in a new frame", async () => {
    const { frame, element, posted, fonts, reads, send } = opened();
    element.dispatchEvent(new Event("load"));
    send(diagramFrameReady);
    const refusals = vi.fn();
    const stop = frame.onRefusal(refusals);
    // The frame answers one text, then navigates while drawing the next: the
    // page cannot tell which of the two started the navigation.
    const answered = { ...body, mermaid: "flowchart LR\n  p --> q" };
    const first = frame.draw("diagram-1", answered);
    await settled();
    send({
      request: 1,
      line: null,
      result: {
        ok: true,
        type: "flowchart",
        svgs: [passive],
        revealSteps: [],
        places: null,
        misreadLine: null,
      },
    });
    expect((await first).result.ok).toBe(true);
    expect(frame.refused(answered.mermaid)).toBe(false);
    const navigating = { ...body, mermaid: "flowchart LR\n  x --> y" };
    const drawn = frame.draw("diagram-1", navigating);
    await settled();
    expect(posted).toHaveBeenCalledTimes(2);
    element.dispatchEvent(new Event("load"));
    expect(await drawn).toEqual(refusedDrawing);
    expect(element.isConnected).toBe(false);
    expect(refusals).toHaveBeenCalledTimes(1);
    expect(frame.refused(answered.mermaid)).toBe(true);
    expect(frame.refused(navigating.mermaid)).toBe(true);
    expect(frame.refused(body.mermaid)).toBe(false);
    stop();
    // A late answer from the navigated document is not taken.
    send({
      request: 2,
      line: null,
      result: {
        ok: true,
        type: "flowchart",
        svgs: [passive],
        revealSteps: [],
        places: null,
        misreadLine: null,
      },
    });
    expect(await frame.draw("diagram-1", navigating)).toEqual(refusedDrawing);
    expect(await frame.draw("diagram-1", answered)).toEqual(refusedDrawing);
    const next = frame.draw("diagram-2", body);
    await settled();
    const replacement = document.querySelector("iframe");
    if (!replacement?.contentWindow) throw new Error("no new frame");
    expect(replacement).not.toBe(element);
    const replacementPosts = posts(replacement.contentWindow);
    send(diagramFrameReady, replacement.contentWindow);
    await settled();
    // The new frame is sent the files again: the bytes the first was sent.
    expect(fonts).toHaveBeenCalledTimes(1);
    expect(replacementPosts.fonts.mock.calls).toEqual([
      [fontsMessage(reads.files), "*"],
    ]);
    expect(replacementPosts.posted.mock.calls).toHaveLength(1);
    expect(replacementPosts.posted.mock.calls[0]?.[0]).toMatchObject({
      request: 3,
      blockID: "diagram-2",
      body: { mermaid: body.mermaid },
    });
    send(
      {
        request: 3,
        line: null,
        result: {
          ok: true,
          type: "flowchart",
          svgs: [passive],
          revealSteps: [],
          places: null,
          misreadLine: null,
        },
      },
      replacement.contentWindow,
    );
    expect((await next).result.ok).toBe(true);
    frame.close();
  });

  it("discards a frame that does not become ready or answer in time and may draw the same text again", async () => {
    vi.useFakeTimers();
    try {
      const { frame, element } = opened();
      const unready = frame.draw("diagram-1", body);
      await vi.advanceTimersByTimeAsync(diagramFrameTimeout);
      expect(await unready).toEqual(refusedDrawing);
      expect(element.isConnected).toBe(false);
      const again = frame.draw("diagram-1", body);
      await vi.advanceTimersByTimeAsync(0);
      const replacement = document.querySelector("iframe");
      if (!replacement?.contentWindow) throw new Error("no new frame");
      const { posted } = posts(replacement.contentWindow);
      window.dispatchEvent(
        new MessageEvent("message", {
          data: diagramFrameReady,
          origin: "null",
          source: replacement.contentWindow,
        }),
      );
      await vi.advanceTimersByTimeAsync(0);
      expect(posted).toHaveBeenCalledTimes(1);
      await vi.advanceTimersByTimeAsync(diagramFrameTimeout);
      expect(await again).toEqual(refusedDrawing);
      expect(replacement.isConnected).toBe(false);
      frame.close();
    } finally {
      vi.useRealTimers();
    }
  });

  it("answers a block's text again from the drawings it made without asking the frame, and asks for another block, positions, reveals or dimmed boxes", async () => {
    const { frame, posted, send } = opened();
    send(diagramFrameReady);
    const answer = (request: number) =>
      send({
        request,
        line: null,
        result: {
          ok: true,
          type: "flowchart",
          svgs: [passive],
          revealSteps: [],
          places: null,
          misreadLine: null,
        },
      });
    const first = frame.draw("diagram-1", body);
    await settled();
    answer(1);
    const drawing = await first;
    expect(drawing.result.ok).toBe(true);
    // Marks are the kit's and not part of the drawing.
    expect(await frame.draw("diagram-1", { ...body, marks: [] })).toBe(drawing);
    expect(posted).toHaveBeenCalledTimes(1);
    const others = [
      frame.draw("diagram-2", body),
      frame.draw("diagram-1", {
        ...body,
        positions: [{ box: "a", x: 1, y: 3 }],
      }),
      frame.draw("diagram-1", {
        ...body,
        reveals: [{ step: 2, boxes: ["a"], arrows: [] }],
      }),
      frame.draw("diagram-1", { ...body, dimmed_boxes: [] }),
    ];
    for (const request of [2, 3, 4, 5]) {
      await settled();
      expect(posted).toHaveBeenCalledTimes(request);
      answer(request);
    }
    for (const other of others) expect((await other).result.ok).toBe(true);
    frame.close();
  });

  it("keeps a fault the frame reported and answers it again without asking", async () => {
    const { frame, posted, send } = opened();
    send(diagramFrameReady);
    const fault = {
      request: 1,
      line: 2,
      result: {
        ok: false,
        fault: { reason: "diagram_unparsable", construct: null },
      },
    };
    const first = frame.draw("diagram-1", body);
    await settled();
    send(fault);
    const { request: _request, ...answered } = fault;
    expect(await first).toEqual(answered);
    expect(await frame.draw("diagram-1", body)).toEqual(answered);
    expect(posted).toHaveBeenCalledTimes(1);
    frame.close();
  });

  it("answers a drawing it kept only after the requests asked before it", async () => {
    const { frame, send } = opened();
    send(diagramFrameReady);
    const kept = frame.draw("diagram-1", body);
    await settled();
    send({
      request: 1,
      line: null,
      result: {
        ok: true,
        type: "flowchart",
        svgs: [passive],
        revealSteps: [],
        places: null,
        misreadLine: null,
      },
    });
    await kept;
    const order: string[] = [];
    const newer = frame
      .draw("diagram-1", { ...body, mermaid: "flowchart LR\n  a --> c" })
      .then(() => order.push("asked first"));
    const again = frame.draw("diagram-1", body).then(() => order.push("kept"));
    await settled();
    expect(order).toEqual([]);
    send({
      request: 2,
      line: null,
      result: {
        ok: true,
        type: "flowchart",
        svgs: [passive],
        revealSteps: [],
        places: null,
        misreadLine: null,
      },
    });
    await Promise.all([newer, again]);
    expect(order).toEqual(["asked first", "kept"]);
    frame.close();
  });

  it("removes the frame and stops listening when closed", async () => {
    const { frame, posted, send } = opened();
    frame.close();
    expect(document.querySelector("iframe")).toBeNull();
    send(diagramFrameReady);
    void frame.draw("diagram-1", body);
    await settled();
    expect(posted).not.toHaveBeenCalled();
  });
});
