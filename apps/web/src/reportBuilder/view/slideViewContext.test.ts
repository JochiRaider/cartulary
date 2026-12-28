import { afterEach, describe, expect, it, vi } from "vitest";

import { diagramFrameReady } from "./diagramFrameProtocol";
import { openSlideViewContext } from "./slideViewContext";

afterEach(() => {
  Reflect.deleteProperty(window, "FontFace");
  Reflect.deleteProperty(document, "fonts");
  document.head.replaceChildren();
  document.body.replaceChildren();
  vi.unstubAllGlobals();
});

const deckFontFiles = [
  "liberation/LiberationSans-Regular.ttf",
  "liberation/LiberationSans-Bold.ttf",
  "liberation/LiberationSans-Italic.ttf",
  "liberation/LiberationSans-BoldItalic.ttf",
  "liberation/LiberationMono-Regular.ttf",
  "liberation/LiberationMono-Bold.ttf",
  "noto-sans-symbols-2/NotoSansSymbols2-Regular.ttf",
  "noto-sans-math/NotoSansMath-Regular.ttf",
  "noto-sans-symbols/NotoSansSymbols-Regular.ttf",
  "noto-emoji/NotoEmoji-wght.ttf",
  "adobe-notdef/AND-Regular.otf",
];

// jsdom has no font loading: a page given these declares each face at once.
function fontFaces() {
  const declared: (string | ArrayBuffer)[] = [];
  class Face {
    status = "loaded";
    constructor(_family: string, source: string | ArrayBuffer) {
      declared.push(source);
    }
    async load() {
      return this;
    }
  }
  Object.defineProperty(window, "FontFace", {
    configurable: true,
    value: Face,
  });
  const added: unknown[] = [];
  Object.defineProperty(document, "fonts", {
    configurable: true,
    value: { add: (face: unknown) => added.push(face) },
  });
  return { declared, added };
}

// The web build's answers: each file's bytes say which file it is, and a
// file named in `missing` is not there.
function fontRequests(missing: readonly string[] = []) {
  const requested: string[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string) => {
      requested.push(url);
      return missing.some((file) => url.endsWith(file))
        ? new Response("not here", { status: 404 })
        : new Response(new TextEncoder().encode(url), { status: 200 });
    }),
  );
  return requested;
}
const fileOf = (bytes: unknown) =>
  bytes instanceof ArrayBuffer ? new TextDecoder().decode(bytes) : bytes;

describe("slide view context", () => {
  it("opens one sandboxed diagram frame and declares the deck faces from the build's font files", async () => {
    const { declared, added } = fontFaces();
    const requested = fontRequests();
    const previews = { issue: vi.fn(), read: vi.fn() };
    const context = openSlideViewContext({
      document,
      incidentId: "incident-1",
      previews,
    });
    await expect(context.fonts).resolves.toBeUndefined();
    expect(context.incidentId).toBe("incident-1");
    expect(context.previews).toBe(previews);
    expect(
      document.querySelectorAll("iframe[sandbox='allow-scripts']"),
    ).toHaveLength(1);
    // Every face of the two families is made from the bytes of a file of the
    // web build's fonts directory, each read once: six Liberation files and
    // the five beyond them.
    const urls = deckFontFiles.map((file) => `/assets/fonts/${file}`);
    expect([...requested].sort()).toEqual([...urls].sort());
    expect(added).toHaveLength(38);
    expect(new Set(declared.map(fileOf))).toEqual(new Set(urls));
    expect(new Set(declared).size).toBe(11);

    // The frame, once ready, is sent the sans family's nine files: the bytes
    // the page's own faces were made from, with no file read again.
    const frame = document.querySelector("iframe")?.contentWindow;
    if (!frame) throw new Error("no frame window");
    const posted = vi.spyOn(frame, "postMessage").mockImplementation(() => {});
    window.dispatchEvent(
      new MessageEvent("message", {
        data: diagramFrameReady,
        origin: "null",
        source: frame,
      }),
    );
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(posted).toHaveBeenCalledTimes(1);
    const [sent, target] = posted.mock.calls[0] ?? [];
    expect(target).toBe("*");
    const files = (sent as { fonts: Record<string, ArrayBuffer> }).fonts;
    expect(Object.keys(files).sort()).toEqual(
      deckFontFiles.filter((file) => !file.includes("Mono")).sort(),
    );
    for (const [file, bytes] of Object.entries(files)) {
      expect(fileOf(bytes)).toBe(`/assets/fonts/${file}`);
      expect(declared).toContain(bytes);
    }
    expect(requested).toHaveLength(11);
    context.close();
    expect(document.querySelector("iframe")).toBeNull();
  });

  it("rejects its fonts with deck_fonts_missing when the deck faces are not declared", async () => {
    // A page with no font faces to declare reads no file.
    const unread = fontRequests();
    Object.defineProperty(document, "fonts", { configurable: true, value: [] });
    const context = openSlideViewContext({
      document,
      incidentId: "incident-1",
      previews: { issue: vi.fn(), read: vi.fn() },
    });
    await expect(context.fonts).rejects.toThrow("deck_fonts_missing");
    expect(unread).toEqual([]);
    context.close();

    // A page that can declare them, and one file the web build does not
    // serve: no face is declared.
    const { added } = fontFaces();
    const requested = fontRequests(["NotoSansMath-Regular.ttf"]);
    const missing = openSlideViewContext({
      document,
      incidentId: "incident-1",
      previews: { issue: vi.fn(), read: vi.fn() },
    });
    await expect(missing.fonts).rejects.toThrow("deck_fonts_missing");
    expect(requested).toHaveLength(11);
    expect(added).toEqual([]);
    missing.close();
  });

  it("reads images through its preview client into a store that stops every read when the builder closes", async () => {
    Object.defineProperty(document, "fonts", { configurable: true, value: [] });
    const signals: AbortSignal[] = [];
    const previews = {
      issue: vi.fn((_recordId: string, signal: AbortSignal) => {
        signals.push(signal);
        return new Promise<never>(() => {});
      }),
      read: vi.fn(),
    };
    const context = openSlideViewContext({
      document,
      incidentId: "incident-1",
      previews,
    });
    context.fonts.catch(() => undefined);
    void context.images.load({
      evidence_record_id: "record-1",
      file_sha256: "a".repeat(64),
      crop: null,
      covers: [],
      badge: null,
      alt: "",
      caption: "",
      marks: [],
    });
    await Promise.resolve();
    expect(previews.issue).toHaveBeenCalledTimes(1);
    expect(previews.issue.mock.calls[0]?.[0]).toBe("record-1");
    expect(signals[0]?.aborted).toBe(false);
    context.close();
    expect(signals[0]?.aborted).toBe(true);
  });
});
