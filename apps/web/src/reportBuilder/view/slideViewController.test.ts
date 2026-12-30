import type {
  Block,
  DiagramBlock,
  DiagramBody,
  ImageBlock,
  Slide,
} from "@cartulary/slide-kit";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { DiagramFrameDrawing } from "./diagramFrame";
import { createSlideImageStore } from "./slideImageStore";
import type { SlideImage } from "./slideImages";
import type { SlideViewContext } from "./slideViewContext";
import {
  createSlideViewController,
  diagramDrawKey,
  diagramPause,
  type SlideViewMode,
  type SlideViewReport,
} from "./slideViewController";

const images = vi.hoisted(() => ({
  load: vi.fn<(...args: unknown[]) => Promise<SlideImage>>(),
}));
vi.mock("./slideImages", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./slideImages")>()),
  loadSlideImage: images.load,
}));

const incidentId = "10000000-0000-4000-8000-000000000001";

function drawing(label: string, fontSize = 16) {
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100" width="200" height="100"><text x="10" y="20" font-size="${fontSize}">${label}</text></svg>\n`;
}
const drawn = (svg: string): DiagramFrameDrawing => ({
  result: {
    ok: true,
    type: "flowchart",
    svgs: [svg],
    revealSteps: [],
    places: null,
    misreadLine: null,
  },
  line: null,
});
const unparsable = (line: number): DiagramFrameDrawing => ({
  result: {
    ok: false,
    fault: { reason: "diagram_unparsable", construct: null },
  },
  line,
});

const diagramBlock = (
  mermaid: string,
  blockID = "diagram-1",
): DiagramBlock => ({
  block_id: blockID,
  kind: "diagram",
  height: null,
  step: 1,
  dimmed: false,
  sources: [],
  text: null,
  image: null,
  diagram: { mermaid, positions: [], reveals: [], dimmed_boxes: [], marks: [] },
});
const imageBlock = (
  recordID: string,
  height: number | null = 4,
): ImageBlock => ({
  block_id: "image-1",
  kind: "image",
  height,
  step: 1,
  dimmed: false,
  sources: [],
  text: null,
  diagram: null,
  image: {
    evidence_record_id: recordID,
    file_sha256: "a".repeat(64),
    crop: null,
    covers: [],
    badge: null,
    alt: "Login screen",
    caption: "",
    marks: [],
  },
});
const slide = (...blocks: Block[]): Slide => ({
  slide_id: "slide-1",
  title: "Findings",
  notes: "",
  rows: [{ height: null, columns: [{ width: 12, blocks }] }],
});

// A PNG header the slide kit reads the picture's size from.
const png = Uint8Array.from([
  0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0, 0, 0, 13, 0x49, 0x48, 0x44,
  0x52, 0, 0, 0, 40, 0, 0, 0, 20, 8, 6, 0, 0, 0, 0, 0, 0, 0,
]);

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((done) => {
    resolve = done;
  });
  return { promise, resolve };
}

function open() {
  const draws: {
    blockID: string;
    body: DiagramBody;
    answer: (drawing: DiagramFrameDrawing) => void;
  }[] = [];
  const fonts = deferred<void>();
  const refusedTexts = new Set<string>();
  const refusalListeners = new Set<() => void>();
  const previews = { issue: vi.fn(), read: vi.fn() };
  const context: SlideViewContext = {
    incidentId,
    frame: {
      draw: (blockID, body) =>
        new Promise((answer) => draws.push({ blockID, body, answer })),
      refused: (text) => refusedTexts.has(text),
      onRefusal: (listener) => {
        refusalListeners.add(listener);
        return () => {
          refusalListeners.delete(listener);
        };
      },
      close: () => {},
    },
    previews,
    // The store reads with the mocked loadSlideImage.
    images: createSlideImageStore({ previews, incidentId }),
    fonts: fonts.promise,
  };
  // A view drawing into its own shadow root, as the canvas and each
  // thumbnail of one builder do.
  const viewOf = (mode?: SlideViewMode) => {
    const host = document.createElement("div");
    document.body.appendChild(host);
    const root = host.attachShadow({ mode: "open" });
    const reports: SlideViewReport[] = [];
    const view = createSlideViewController(
      context,
      root,
      (report) => reports.push(report),
      mode === undefined ? undefined : { mode },
    );
    return { view, root, reports, last: () => reports.at(-1) };
  };
  const { view, root, reports, last } = viewOf();
  return {
    previews,
    store: context.images,
    view,
    root,
    viewOf,
    draws,
    reports,
    last,
    fontsReady: async () => {
      fonts.resolve();
      await flush();
    },
    // What a frame that navigated does: it refuses the texts it was asked to
    // draw and tells every view.
    refuse: (...texts: string[]) => {
      for (const text of texts) refusedTexts.add(text);
      for (const listener of refusalListeners) listener();
    },
    listening: () => refusalListeners.size,
  };
}

const flush = async () => {
  for (let index = 0; index < 5; index += 1) await Promise.resolve();
};
const shownText = (root: ShadowRoot) =>
  root.querySelector(".diagram svg.drawing text")?.textContent ?? null;

// jsdom has no SVG geometry: the view box, transforms and the computed font
// size of SVG text are given here as a browser would give them.
let textScale = 1;
const viewBox = Object.getOwnPropertyDescriptor(
  SVGSVGElement.prototype,
  "viewBox",
);
beforeEach(() => {
  textScale = 1;
  Object.defineProperty(SVGSVGElement.prototype, "viewBox", {
    configurable: true,
    get(this: SVGSVGElement) {
      const [x = 0, y = 0, width = 0, height = 0] = (
        this.getAttribute("viewBox") ?? ""
      )
        .split(/\s+/)
        .map(Number);
      return { baseVal: { x, y, width, height } };
    },
  });
  Object.defineProperty(SVGElement.prototype, "getCTM", {
    configurable: true,
    value: () => ({ a: textScale, b: 0, c: 0, d: textScale, e: 0, f: 0 }),
  });
  const computed = window.getComputedStyle.bind(window);
  vi.spyOn(window, "getComputedStyle").mockImplementation((element) =>
    element instanceof SVGElement
      ? ({
          fontSize: `${element.closest("[font-size]")?.getAttribute("font-size")}px`,
        } as CSSStyleDeclaration)
      : computed(element),
  );
  Object.defineProperty(URL, "createObjectURL", {
    configurable: true,
    value: () => "blob:slide-image",
  });
  Object.defineProperty(URL, "revokeObjectURL", {
    configurable: true,
    value: () => {},
  });
  Object.defineProperty(HTMLImageElement.prototype, "decode", {
    configurable: true,
    value: async () => {},
  });
  images.load.mockReset();
});

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
  if (viewBox)
    Object.defineProperty(SVGSVGElement.prototype, "viewBox", viewBox);
  else Reflect.deleteProperty(SVGSVGElement.prototype, "viewBox");
  Reflect.deleteProperty(SVGElement.prototype, "getCTM");
  document.body.replaceChildren();
});

describe("live slide view", () => {
  it("draws nothing until the deck fonts have loaded and then draws the slide with the frame's drawing", async () => {
    const { view, root, draws, last, fontsReady } = open();
    const state = () => (root.host as HTMLElement).dataset.slideState;
    view.show(slide(diagramBlock("flowchart LR\n  a --> b")), 1);
    expect(root.childNodes).toHaveLength(0);
    expect(last()).toMatchObject({ fonts: "loading" });
    expect(state()).toBe("drawing");
    expect(draws.map((draw) => draw.blockID)).toEqual(["diagram-1"]);
    draws[0]?.answer(drawn(drawing("first")));
    await fontsReady();
    expect(shownText(root)).toBe("first");
    // Finished once the fonts and the diagram have settled.
    expect(state()).toBe("drawn");
    expect(last()).toMatchObject({
      fonts: "ready",
      diagrams: new Map([
        ["diagram-1", { drawn: true, pending: false, fault: null }],
      ]),
    });
  });

  it("hides the drawing of the text block an editor covers, which keeps its room, and shows it again without one", async () => {
    const { view, root, fontsReady } = open();
    const words = (id: string): Block => ({
      block_id: id,
      kind: "text",
      height: null,
      step: 0,
      dimmed: false,
      sources: [],
      text: {
        content: [
          { kind: "paragraph", lines: [[{ kind: "plain", text: id }]] },
        ],
        size: "normal",
      },
      diagram: null,
      image: null,
    });
    const shown = slide(words("one"), words("two"));
    const drawnBlocks = () =>
      [...root.querySelectorAll<HTMLElement>(".block")].map((element) => [
        element.textContent,
        element.style.visibility,
      ]);
    view.show(shown, 1, "two");
    await fontsReady();
    expect(drawnBlocks()).toEqual([
      ["one", ""],
      ["two", "hidden"],
    ]);
    view.show(shown, 1);
    expect(drawnBlocks()).toEqual([
      ["one", ""],
      ["two", ""],
    ]);
  });

  it("draws a changed diagram once its text has stopped changing for the pause", async () => {
    vi.useFakeTimers();
    const { view, draws, last, fontsReady } = open();
    await fontsReady();
    view.show(slide(diagramBlock("flowchart LR\n  a")), 1);
    draws[0]?.answer(drawn(drawing("a")));
    await flush();
    view.show(slide(diagramBlock("flowchart LR\n  a -")), 1);
    vi.advanceTimersByTime(diagramPause - 1);
    view.show(slide(diagramBlock("flowchart LR\n  a --> b")), 1);
    expect(last()?.diagrams.get("diagram-1")?.pending).toBe(true);
    vi.advanceTimersByTime(diagramPause - 1);
    expect(draws).toHaveLength(1);
    vi.advanceTimersByTime(1);
    expect(draws.map((draw) => draw.body.mermaid)).toEqual([
      "flowchart LR\n  a",
      "flowchart LR\n  a --> b",
    ]);
    expect(diagramPause).toBeLessThan(500);
  });

  it("keeps the last good drawing on the slide and reports the fault with its line while the text does not parse, and drops it for text a slide may not show", async () => {
    vi.useFakeTimers();
    const { view, root, draws, last, fontsReady } = open();
    await fontsReady();
    view.show(slide(diagramBlock("flowchart LR\n  a --> b")), 1);
    draws[0]?.answer(drawn(drawing("good")));
    await flush();
    view.show(slide(diagramBlock("flowchart LR\n  a --> b\n  b -->")), 1);
    vi.advanceTimersByTime(diagramPause);
    draws[1]?.answer(unparsable(3));
    await flush();
    expect(shownText(root)).toBe("good");
    expect(last()?.diagrams.get("diagram-1")).toEqual({
      drawn: true,
      pending: false,
      fault: { reason: "diagram_unparsable", construct: null, line: 3 },
      // The drawing on the slide is the last good text's.
      drawnKey: diagramDrawKey(diagramBlock("flowchart LR\n  a --> b").diagram),
      places: null,
      misreadLine: null,
    });
    view.show(slide(diagramBlock("flowchart LR\n  a --> c")), 1);
    vi.advanceTimersByTime(diagramPause);
    draws[2]?.answer(drawn(drawing("fixed")));
    await flush();
    expect(shownText(root)).toBe("fixed");
    expect(last()?.diagrams.get("diagram-1")?.fault).toBeNull();
    // Text Mermaid reads but a slide may not show is not drawn: the last
    // good drawing leaves with it, as an export would refuse it.
    view.show(slide(diagramBlock("flowchart LR\n  a --> c\n  click a")), 1);
    vi.advanceTimersByTime(diagramPause);
    draws[3]?.answer({
      result: {
        ok: false,
        fault: { reason: "diagram_construct_refused", construct: "click" },
      },
      line: 3,
    });
    await flush();
    expect(shownText(root)).toBeNull();
    expect(last()?.diagrams.get("diagram-1")).toMatchObject({
      drawn: false,
      fault: {
        reason: "diagram_construct_refused",
        construct: "click",
        line: 3,
      },
    });
  });

  it("withdraws a drawing whose text a navigated frame drew, shows that diagram as not drawn and stops listening once disposed", async () => {
    vi.useFakeTimers();
    const { view, root, draws, last, fontsReady, refuse, listening } = open();
    await fontsReady();
    const first = "flowchart LR\n  a --> b";
    const second = "flowchart LR\n  a --> c";
    view.show(slide(diagramBlock(first)), 1);
    draws[0]?.answer(drawn(drawing("first")));
    await flush();
    view.show(slide(diagramBlock(second)), 1);
    vi.advanceTimersByTime(diagramPause);
    draws[1]?.answer(drawn(drawing("second")));
    await flush();
    expect(shownText(root)).toBe("second");
    // A text the view no longer shows changes nothing.
    refuse(first);
    expect(shownText(root)).toBe("second");
    expect(last()?.diagrams.get("diagram-1")?.fault).toBeNull();
    refuse(second);
    expect(shownText(root)).toBeNull();
    expect(last()?.diagrams.get("diagram-1")).toEqual({
      drawn: false,
      pending: false,
      fault: {
        reason: "diagram_conversion_refused",
        construct: null,
        line: null,
      },
      drawnKey: null,
      places: null,
      misreadLine: null,
    });
    expect(listening()).toBe(1);
    view.dispose();
    expect(listening()).toBe(0);
  });

  it("does not report the fault of text that has since changed", async () => {
    vi.useFakeTimers();
    const { view, draws, last, fontsReady } = open();
    await fontsReady();
    view.show(slide(diagramBlock("flowchart LR\n  a -")), 1);
    view.show(slide(diagramBlock("flowchart LR\n  a --> b")), 1);
    draws[0]?.answer(unparsable(2));
    await flush();
    expect(last()?.diagrams.get("diagram-1")).toEqual({
      drawn: false,
      pending: true,
      fault: null,
      drawnKey: null,
      places: null,
      misreadLine: null,
    });
  });

  it("reports diagrams whose smallest text is below 10 px on the slide and never withholds them", async () => {
    const { view, root, draws, last, fontsReady } = open();
    await fontsReady();
    textScale = 0.5;
    view.show(
      slide(
        diagramBlock("flowchart LR\n  a"),
        diagramBlock("flowchart LR\n  b", "diagram-2"),
      ),
      1,
    );
    draws[0]?.answer(drawn(drawing("small", 16)));
    draws[1]?.answer(drawn(drawing("large", 24)));
    await flush();
    expect(last()?.smallText).toEqual(new Map([["diagram-1", 8]]));
    expect(root.querySelectorAll(".diagram svg.drawing")).toHaveLength(2);
  });

  it("hands the image's PNG to the slide and draws a withheld image as a placeholder with Evidence's reason", async () => {
    const { view, root, last, fontsReady } = open();
    await fontsReady();
    images.load.mockResolvedValueOnce({ kind: "shown", png });
    view.show(slide(imageBlock("20000000-0000-4000-8000-000000000002")), 1);
    expect(last()?.images.get("image-1")).toEqual({ state: "loading" });
    const state = () => (root.host as HTMLElement).dataset.slideState;
    expect(state()).toBe("drawing");
    await flush();
    // Finished once the image is answered and decoded.
    expect(state()).toBe("drawn");
    expect(images.load.mock.calls[0]?.[1]).toBe(incidentId);
    expect(root.querySelector(".image .frame img")?.getAttribute("alt")).toBe(
      "Login screen",
    );
    expect(last()?.images.get("image-1")).toEqual({ state: "shown" });

    images.load.mockResolvedValueOnce({
      kind: "withheld",
      reason: "evidence_quarantined",
    });
    view.show(slide(imageBlock("20000000-0000-4000-8000-000000000003")), 1);
    await flush();
    expect(root.querySelector(".image .frame img")).toBeNull();
    expect(root.querySelector(".image .frame .withheld")?.textContent).toBe(
      "Image withheld. The evidence is quarantined.",
    );
    expect(last()?.images.get("image-1")).toEqual({
      state: "withheld",
      reason: "evidence_quarantined",
    });
  });

  it("draws a presented slide's withheld image as an empty space of its size with no reason", async () => {
    const { viewOf, fontsReady } = open();
    await fontsReady();
    const presented = viewOf("present");
    images.load.mockResolvedValueOnce({
      kind: "withheld",
      reason: "evidence_quarantined",
    });
    presented.view.show(
      slide(imageBlock("20000000-0000-4000-8000-000000000003")),
      1,
    );
    await flush();
    const placeholder = presented.root.querySelector<HTMLElement>(
      ".image .frame .withheld",
    );
    expect(placeholder).not.toBeNull();
    expect(placeholder?.textContent).toBe("");
    expect(placeholder?.getAttribute("aria-hidden")).toBe("true");
    expect(placeholder?.style.position).toBe("absolute");
    // Presenting reports the state as the canvas does.
    expect(presented.last()?.images.get("image-1")).toEqual({
      state: "withheld",
      reason: "evidence_quarantined",
    });
  });

  it("asks again for an image Evidence did not answer for and not for one it withheld", async () => {
    const { view, fontsReady } = open();
    await fontsReady();
    const block = imageBlock("20000000-0000-4000-8000-000000000002");
    images.load.mockResolvedValue({ kind: "withheld", reason: "unavailable" });
    view.show(slide(block), 1);
    await flush();
    view.show(slide(block), 1);
    await flush();
    expect(images.load).toHaveBeenCalledTimes(2);
    images.load.mockResolvedValue({ kind: "withheld", reason: "not_found" });
    view.show(slide(block), 1);
    await flush();
    view.show(slide(block), 2);
    await flush();
    expect(images.load).toHaveBeenCalledTimes(3);
  });

  it("drops the state of blocks no longer on the slide and stops a superseded image load", async () => {
    const { view, last, fontsReady } = open();
    await fontsReady();
    const pending = deferred<SlideImage>();
    images.load.mockReturnValueOnce(pending.promise);
    view.show(slide(imageBlock("20000000-0000-4000-8000-000000000002")), 1);
    const signal = images.load.mock.calls[0]?.[3] as AbortSignal;
    view.show(slide(diagramBlock("flowchart LR\n  a")), 1);
    expect(signal.aborted).toBe(true);
    pending.resolve({ kind: "shown", png });
    await flush();
    expect([...(last()?.images.keys() ?? [])]).toEqual([]);
    expect([...(last()?.diagrams.keys() ?? [])]).toEqual(["diagram-1"]);
  });

  it("asks Evidence each time the canvas or thumbnail shows an image", async () => {
    const { view, root, viewOf, fontsReady } = open();
    await fontsReady();
    const image = slide(imageBlock("20000000-0000-4000-8000-000000000002"));
    images.load.mockResolvedValue({ kind: "shown", png });
    view.show(image, 1);
    await flush();
    expect(images.load).toHaveBeenCalledTimes(1);
    const thumbnail = viewOf("thumbnail");
    thumbnail.view.show(image, 1);
    await flush();
    expect(images.load).toHaveBeenCalledTimes(2);
    expect(thumbnail.root.querySelector(".image .frame img")).not.toBeNull();
    expect(thumbnail.last()?.images.get("image-1")).toEqual({
      state: "shown",
    });
    // The canvas shows the block anew: it reads the image again.
    view.show(slide(diagramBlock("flowchart LR\n  a")), 1);
    view.show(image, 1);
    await flush();
    expect(images.load).toHaveBeenCalledTimes(3);
    expect(root.querySelector(".image .frame img")).not.toBeNull();
    // A thumbnail shown the block anew also asks Evidence.
    thumbnail.view.show(slide(diagramBlock("flowchart LR\n  a")), 1);
    thumbnail.view.show(image, 1);
    await flush();
    expect(images.load).toHaveBeenCalledTimes(4);
    expect(thumbnail.root.querySelector(".image .frame img")).not.toBeNull();
  });

  it("asks again in a thumbnail for an image Evidence did not answer for", async () => {
    const { viewOf, fontsReady } = open();
    await fontsReady();
    const thumbnail = viewOf("thumbnail");
    const image = slide(imageBlock("20000000-0000-4000-8000-000000000002"));
    images.load.mockResolvedValue({ kind: "withheld", reason: "unavailable" });
    thumbnail.view.show(image, 1);
    await flush();
    images.load.mockResolvedValue({ kind: "shown", png });
    thumbnail.view.show(image, 1);
    await flush();
    expect(images.load).toHaveBeenCalledTimes(2);
    expect(thumbnail.last()?.images.get("image-1")).toEqual({
      state: "shown",
    });
  });

  it("redraws a thumbnail when the canvas reads a changed result for an image the thumbnail shows", async () => {
    const { view, last, viewOf, fontsReady } = open();
    await fontsReady();
    const image = slide(imageBlock("20000000-0000-4000-8000-000000000002"));
    images.load.mockResolvedValue({ kind: "shown", png });
    const thumbnail = viewOf("thumbnail");
    thumbnail.view.show(image, 1);
    await flush();
    view.show(image, 1);
    await flush();
    expect(last()?.images.get("image-1")).toEqual({ state: "shown" });
    images.load.mockResolvedValue({
      kind: "withheld",
      reason: "evidence_quarantined",
    });
    view.show(slide(diagramBlock("flowchart LR\n  a")), 1);
    view.show(image, 1);
    await flush();
    // The thumbnail's read and the canvas's two.
    expect(images.load).toHaveBeenCalledTimes(3);
    expect(thumbnail.root.querySelector(".image .frame img")).toBeNull();
    expect(
      thumbnail.root.querySelector(".image .frame .withheld")?.textContent,
    ).toBe("Image withheld. The evidence is quarantined.");
    expect(thumbnail.last()?.images.get("image-1")).toEqual({
      state: "withheld",
      reason: "evidence_quarantined",
    });
  });

  it("retires a published paint before its promise reaches the slide", async () => {
    const { store, view, fontsReady, root, last, previews, viewOf } = open();
    await fontsReady();
    const record = "20000000-0000-4000-8000-000000000002";
    const fresh = deferred<SlideImage>();
    images.load
      .mockResolvedValueOnce({ kind: "shown", png })
      .mockReturnValueOnce(fresh.promise);
    const stopRefusal = store.subscribe((_, image) => {
      if (image?.kind === "shown")
        queueMicrotask(() => store.withhold(record, "evidence_quarantined"));
    });
    view.show(slide(imageBlock(record)), 1);
    await flush();
    expect(images.load).toHaveBeenCalledTimes(2);
    expect(root.querySelector(".image .frame img")).toBeNull();
    expect(last()?.images.get("image-1")).toEqual({ state: "loading" });
    fresh.resolve({ kind: "withheld", reason: "evidence_quarantined" });
    await flush();
    expect(last()?.images.get("image-1")?.state).toBe("withheld");
    stopRefusal();
    const body = imageBlock(record).image;
    const thumb = viewOf("thumbnail");
    images.load.mockResolvedValueOnce({
      kind: "withheld",
      reason: "evidence_quarantined",
    });
    thumb.view.show(slide(imageBlock(record)), 1);
    await flush();
    expect(thumb.last()?.images.get("image-1")?.state).toBe("withheld");
    previews.issue.mockResolvedValueOnce({
      kind: "issued",
      handle: {
        recordId: record,
        incidentId,
        previewKind: "image_inline",
        sha256: body.file_sha256,
      },
    });
    images.load.mockResolvedValueOnce({ kind: "shown", png });
    await store.currentFile(record);
    await flush();
    expect(last()?.images.get("image-1")?.state).toBe("shown");
    expect(thumb.last()?.images.get("image-1")?.state).toBe("shown");
    thumb.view.dispose();
    const replaced = (fileSha256: string) =>
      ({ kind: "withheld", reason: "file_changed", fileSha256 }) as const;
    images.load.mockResolvedValueOnce({
      kind: "withheld",
      reason: "crop_outside_image",
    });
    store.forget("every");
    await flush();
    expect(last()?.images.get("image-1")).toMatchObject({
      reason: "crop_outside_image",
    });
    images.load.mockResolvedValueOnce(replaced("b".repeat(64)));
    await store.load({ ...body, file_sha256: "d".repeat(64) });
    expect(last()?.images.get("image-1")).toMatchObject({
      reason: "file_changed",
      fileSha256: "b".repeat(64),
    });
    images.load.mockResolvedValueOnce(replaced("c".repeat(64)));
    await store.load({ ...body, file_sha256: "b".repeat(64) });
    expect(last()?.images.get("image-1")).toMatchObject({
      fileSha256: "c".repeat(64),
    });
    images.load
      .mockResolvedValueOnce(replaced(body.file_sha256))
      .mockResolvedValueOnce({ kind: "shown", png });
    await store.load({ ...body, file_sha256: "c".repeat(64) });
    await flush();
    expect(last()?.images.get("image-1")).toEqual({ state: "shown" });
    images.load.mockResolvedValueOnce(replaced("b".repeat(64)));
    store.forget("every");
    await flush();
    store.withhold(record, "evidence_quarantined");
    expect(last()?.images.get("image-1")).toEqual({
      state: "withheld",
      reason: "evidence_quarantined",
    });
  });

  it("takes an image off a thumbnail at once when another block of its record is withheld and reads it again", async () => {
    const { view, viewOf, fontsReady } = open();
    await fontsReady();
    const recordID = "20000000-0000-4000-8000-000000000002";
    images.load.mockResolvedValue({ kind: "shown", png });
    const thumbnail = viewOf("thumbnail");
    thumbnail.view.show(slide(imageBlock(recordID)), 1);
    await flush();
    expect(thumbnail.root.querySelector(".image .frame img")).not.toBeNull();
    const reading = deferred<SlideImage>();
    images.load
      .mockResolvedValueOnce({ kind: "withheld", reason: "not_found" })
      .mockReturnValueOnce(reading.promise);
    const cropped = imageBlock(recordID);
    view.show(
      slide({
        ...cropped,
        image: { ...cropped.image, crop: { x: 0, y: 0, w: 2, h: 2 } },
      }),
      1,
    );
    await flush();
    expect(images.load).toHaveBeenCalledTimes(3);
    expect(thumbnail.root.querySelector(".image .frame img")).toBeNull();
    expect(thumbnail.last()?.images.get("image-1")).toEqual({
      state: "loading",
    });
    reading.resolve({ kind: "withheld", reason: "not_found" });
    await flush();
    expect(thumbnail.last()?.images.get("image-1")).toEqual({
      state: "withheld",
      reason: "not_found",
    });
  });

  it("keeps an image's last pixels with the new covers painted into them while new covers are read, and not for another crop or once its record is withheld", async () => {
    // jsdom decodes no image and has no 2D canvas: the drawn picture is
    // taken as decoded, and the canvas records what is painted.
    vi.spyOn(HTMLImageElement.prototype, "complete", "get").mockReturnValue(
      true,
    );
    vi.spyOn(HTMLImageElement.prototype, "naturalWidth", "get").mockReturnValue(
      40,
    );
    const painted: { source: unknown; covers: number[][]; fill: unknown }[] =
      [];
    const getContext = vi
      .spyOn(HTMLCanvasElement.prototype, "getContext")
      .mockImplementation(function (this: HTMLCanvasElement) {
        const record = {
          source: null as unknown,
          covers: [] as number[][],
          fill: null as unknown,
        };
        painted.push(record);
        return {
          drawImage: (source: unknown) => {
            record.source = source;
          },
          fillRect: (...area: number[]) => {
            record.covers.push(area);
          },
          set fillStyle(value: unknown) {
            record.fill = value;
          },
        } as unknown as CanvasRenderingContext2D;
      } as unknown as typeof HTMLCanvasElement.prototype.getContext);
    const { view, root, last, viewOf, fontsReady } = open();
    await fontsReady();
    const recordID = "20000000-0000-4000-8000-000000000002";
    const plain = imageBlock(recordID, null);
    const covered = (covers: ImageBlock["image"]["covers"]): ImageBlock => ({
      ...plain,
      image: { ...plain.image, covers },
    });
    const picture = () => root.querySelector(".image .frame > img");
    const pending = () =>
      root.querySelector<HTMLCanvasElement>(
        ".image .frame > canvas.pending-covers",
      );
    images.load.mockResolvedValueOnce({ kind: "shown", png });
    view.show(slide(plain), 1);
    await flush();
    const shown = picture();
    expect(shown).not.toBeNull();
    expect(pending()).toBeNull();

    // A cover is added: the picture last drawn is copied with the new cover
    // painted into it, and the copy takes the picture's place, until the
    // covered pixels are read. No picture of the uncovered pixels is left.
    const reading = deferred<SlideImage>();
    images.load.mockReturnValueOnce(reading.promise);
    view.show(slide(covered([{ x: 1, y: 2, w: 3, h: 4 }])), 1);
    expect(picture()).toBeNull();
    const first = pending();
    expect([first?.width, first?.height]).toEqual([40, 20]);
    expect(first?.getAttribute("aria-label")).toBe(plain.image.alt);
    expect(painted.at(-1)).toEqual({
      source: shown,
      covers: [[1, 2, 3, 4]],
      fill: "#000000",
    });
    expect(last()?.images.get("image-1")).toEqual({ state: "loading" });
    // Moved again before that answers: the copy is copied, with the newest
    // cover; the old place stays covered until the read answers.
    const moved = deferred<SlideImage>();
    images.load.mockReturnValueOnce(moved.promise);
    view.show(slide(covered([{ x: 5, y: 2, w: 3, h: 4 }])), 1);
    expect(painted.at(-1)).toEqual({
      source: first,
      covers: [[5, 2, 3, 4]],
      fill: "#000000",
    });
    reading.resolve({ kind: "shown", png });
    moved.resolve({ kind: "shown", png: Uint8Array.from(png) });
    await flush();
    expect(picture()).not.toBeNull();
    expect(pending()).toBeNull();
    expect(last()?.images.get("image-1")).toEqual({ state: "shown" });

    // Without a 2D context, no picture is shown.
    getContext.mockReturnValueOnce(null);
    const blind = deferred<SlideImage>();
    images.load.mockReturnValueOnce(blind.promise);
    view.show(slide(covered([{ x: 1, y: 1, w: 1, h: 1 }])), 1);
    expect(pending()).toBeNull();
    expect(picture()).toBeNull();
    blind.resolve({ kind: "shown", png });
    await flush();
    expect((picture() as HTMLElement | null)?.style.visibility).toBe("");

    // Without a verified grid a changed crop also stays hidden.
    const cropped = deferred<SlideImage>();
    images.load.mockReturnValueOnce(cropped.promise);
    view.show(
      slide({
        ...plain,
        image: { ...plain.image, crop: { x: 0, y: 0, w: 10, h: 10 } },
      }),
      1,
    );
    expect(picture()).toBeNull();
    expect(pending()).toBeNull();
    cropped.resolve({ kind: "shown", png });
    await flush();

    // Last pixels leave at once when another read withholds their record.
    images.load.mockResolvedValueOnce({ kind: "shown", png });
    view.show(slide(covered([])), 1);
    await flush();
    const late = deferred<SlideImage>();
    images.load.mockReturnValueOnce(late.promise);
    view.show(slide(covered([{ x: 1, y: 1, w: 1, h: 1 }])), 1);
    expect(pending()).not.toBeNull();
    images.load.mockResolvedValueOnce({
      kind: "withheld",
      reason: "evidence_quarantined",
    });
    const other = viewOf("thumbnail");
    other.view.show(
      slide({
        ...plain,
        image: { ...plain.image, crop: { x: 0, y: 0, w: 2, h: 2 } },
      }),
      1,
    );
    await flush();
    expect(picture()).toBeNull();
    expect(pending()).toBeNull();
    late.resolve({ kind: "withheld", reason: "evidence_quarantined" });
    await flush();
    expect(last()?.images.get("image-1")).toEqual({
      state: "withheld",
      reason: "evidence_quarantined",
    });
  });

  it("copies the last picture that had decoded when covers change before the newest picture has, and keeps none past a draw without a picture", async () => {
    // jsdom decodes no image and has no 2D canvas: a picture is decoded once
    // the test says so, and the canvas records what is painted.
    const decoded = new WeakSet<HTMLImageElement>();
    vi.spyOn(HTMLImageElement.prototype, "complete", "get").mockImplementation(
      function (this: HTMLImageElement) {
        return decoded.has(this);
      },
    );
    vi.spyOn(
      HTMLImageElement.prototype,
      "naturalWidth",
      "get",
    ).mockImplementation(function (this: HTMLImageElement) {
      return decoded.has(this) ? 40 : 0;
    });
    const painted: { source: unknown; covers: number[][] }[] = [];
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockImplementation(
      function (this: HTMLCanvasElement) {
        const record = { source: null as unknown, covers: [] as number[][] };
        painted.push(record);
        return {
          drawImage: (source: unknown) => {
            record.source = source;
          },
          fillRect: (...area: number[]) => {
            record.covers.push(area);
          },
          fillStyle: "",
        } as unknown as CanvasRenderingContext2D;
      } as unknown as typeof HTMLCanvasElement.prototype.getContext,
    );
    const { view, root, fontsReady } = open();
    await fontsReady();
    const plain = imageBlock("20000000-0000-4000-8000-000000000002", null);
    const covered = (covers: ImageBlock["image"]["covers"]): ImageBlock => ({
      ...plain,
      image: { ...plain.image, covers },
    });
    const picture = () =>
      root.querySelector<HTMLImageElement>(".image .frame > img");
    const pending = () =>
      root.querySelector<HTMLCanvasElement>(
        ".image .frame > canvas.pending-covers",
      );
    images.load.mockResolvedValueOnce({ kind: "shown", png });
    view.show(slide(plain), 1);
    await flush();
    const shown = picture();
    if (!shown) throw new Error("no picture drawn");
    decoded.add(shown);

    // A cover is added and its covered pixels are read. Their picture is on
    // the slide and has not decoded.
    images.load.mockResolvedValueOnce({ kind: "shown", png });
    view.show(slide(covered([{ x: 1, y: 2, w: 3, h: 4 }])), 1);
    const first = pending();
    expect(painted.at(-1)).toEqual({ source: shown, covers: [[1, 2, 3, 4]] });
    await flush();
    const undecoded = picture();
    expect(undecoded).not.toBeNull();
    expect(pending()).toBeNull();

    // The cover moves before that picture decodes: the slide keeps a
    // picture, copied from the last one that could be copied.
    const moved = deferred<SlideImage>();
    images.load.mockReturnValueOnce(moved.promise);
    view.show(slide(covered([{ x: 5, y: 2, w: 3, h: 4 }])), 1);
    expect(pending()).not.toBeNull();
    expect(painted.at(-1)).toEqual({ source: first, covers: [[5, 2, 3, 4]] });
    expect(picture()).toBeNull();
    moved.resolve({ kind: "shown", png: Uint8Array.from(png) });
    await flush();

    // Once the newest picture has decoded it is the one copied.
    const newest = picture();
    if (!newest) throw new Error("no picture drawn");
    decoded.add(newest);
    const again = deferred<SlideImage>();
    images.load.mockReturnValueOnce(again.promise);
    view.show(slide(covered([{ x: 7, y: 2, w: 3, h: 4 }])), 1);
    expect(painted.at(-1)).toEqual({ source: newest, covers: [[7, 2, 3, 4]] });

    // The record is withheld and the slide shows no picture. When it is
    // shown again and changes before its picture decodes, nothing drawn
    // before the withholding is copied.
    again.resolve({ kind: "withheld", reason: "evidence_quarantined" });
    await flush();
    expect(picture()).toBeNull();
    expect(pending()).toBeNull();
    images.load.mockResolvedValueOnce({ kind: "shown", png });
    view.show(slide(covered([])), 1);
    await flush();
    expect(picture()).not.toBeNull();
    const copies = painted.length;
    images.load.mockReturnValueOnce(deferred<SlideImage>().promise);
    view.show(slide(covered([{ x: 1, y: 1, w: 1, h: 1 }])), 1);
    expect(painted).toHaveLength(copies);
    expect(pending()).toBeNull();
    expect(picture()).toBeNull();
  });

  it("clears the slide and ignores late answers once disposed", async () => {
    const { view, root, draws, reports, fontsReady } = open();
    await fontsReady();
    view.show(slide(diagramBlock("flowchart LR\n  a")), 1);
    view.dispose();
    const count = reports.length;
    draws[0]?.answer(drawn(drawing("late")));
    await flush();
    expect(root.childNodes).toHaveLength(0);
    expect(reports).toHaveLength(count);
  });
});
