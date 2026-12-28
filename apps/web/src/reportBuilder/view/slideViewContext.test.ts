import { afterEach, describe, expect, it, vi } from "vitest";

import { openSlideViewContext } from "./slideViewContext";

afterEach(() => {
  Reflect.deleteProperty(window, "FontFace");
  Reflect.deleteProperty(document, "fonts");
  document.head.replaceChildren();
  document.body.replaceChildren();
});

describe("slide view context", () => {
  it("opens one sandboxed diagram frame and declares the deck faces from the build's font files", async () => {
    // jsdom has no font loading: each declared face loads at once.
    const declared: string[] = [];
    class Face {
      status = "loaded";
      constructor(_family: string, source: string) {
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
    // Every face of the two families comes from the web build's fonts
    // directory: six Liberation files and the five beyond them.
    expect(added).toHaveLength(38);
    expect(new Set(declared)).toEqual(
      new Set(
        [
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
        ].map((file) => `url("/assets/fonts/${file}")`),
      ),
    );
    context.close();
    expect(document.querySelector("iframe")).toBeNull();
  });

  it("rejects its fonts with deck_fonts_missing when the deck faces are not declared", async () => {
    Object.defineProperty(document, "fonts", { configurable: true, value: [] });
    const context = openSlideViewContext({
      document,
      incidentId: "incident-1",
      previews: { issue: vi.fn(), read: vi.fn() },
    });
    await expect(context.fonts).rejects.toThrow("deck_fonts_missing");
    context.close();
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
