import { afterEach, describe, expect, it, vi } from "vitest";

import { openSlideViewContext } from "./slideViewContext";

afterEach(() => {
  Reflect.deleteProperty(document, "fonts");
  document.head.replaceChildren();
  document.body.replaceChildren();
});

describe("slide view context", () => {
  it("opens one sandboxed diagram frame and declares the deck faces from the build's Liberation files", async () => {
    // jsdom has no font loading: the six declared faces load at once.
    const faces = [
      "Liberation Sans",
      "Liberation Sans",
      "Liberation Sans",
      "Liberation Sans",
      "Liberation Mono",
      "Liberation Mono",
    ].map((family) => ({
      family,
      status: "loaded",
      load: vi.fn(async () => {}),
    }));
    Object.defineProperty(document, "fonts", {
      configurable: true,
      value: faces,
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
    const declared =
      document.getElementById("cartulary-deck-fonts")?.textContent ?? "";
    for (const file of [
      "LiberationSans-Regular",
      "LiberationSans-Bold",
      "LiberationSans-Italic",
      "LiberationSans-BoldItalic",
      "LiberationMono-Regular",
      "LiberationMono-Bold",
    ])
      expect(declared).toContain(`url("/assets/fonts/liberation/${file}.ttf")`);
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
