import type { Slide } from "@cartulary/slide-kit";
import { act, render } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { SlideView } from "./SlideView";
import { createSlideImageStore } from "./slideImageStore";
import type { SlideViewContext } from "./slideViewContext";
import { thumbnailPause } from "./slideViewController";

const incidentId = "10000000-0000-4000-8000-000000000001";
const previews = { issue: vi.fn(), read: vi.fn() };
const context: SlideViewContext = {
  incidentId,
  frame: {
    draw: () => new Promise(() => {}),
    refused: () => false,
    onRefusal: () => () => {},
    close: () => {},
  },
  previews,
  images: createSlideImageStore({ previews, incidentId }),
  fonts: Promise.resolve(),
};

const slide: Slide = {
  slide_id: "slide-1",
  title: "Findings",
  notes: "",
  rows: [
    {
      height: null,
      columns: [
        {
          width: 12,
          blocks: [
            {
              block_id: "text-1",
              kind: "text",
              height: null,
              step: 2,
              dimmed: false,
              sources: [],
              text: {
                content: [
                  {
                    kind: "paragraph",
                    lines: [[{ kind: "plain", text: "Second step" }]],
                  },
                ],
                size: "normal",
              },
              diagram: null,
              image: null,
            },
          ],
        },
      ],
    },
  ],
};

// jsdom lays nothing out: the region reports the size a browser would.
const region = { width: 640, height: 600 };
beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, "clientWidth", "get").mockImplementation(
    () => region.width,
  );
  vi.spyOn(HTMLElement.prototype, "clientHeight", "get").mockImplementation(
    () => region.height,
  );
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const shadowHost = (container: HTMLElement) =>
  [...container.querySelectorAll<HTMLElement>("div")].find(
    (element) => element.shadowRoot,
  );

// jsdom computes no intersections: the test says when the region enters or
// leaves the viewport.
function stubIntersections() {
  interface Observer {
    readonly callback: IntersectionObserverCallback;
    readonly observed: Element[];
    disconnected: boolean;
  }
  const observers: Observer[] = [];
  vi.stubGlobal(
    "IntersectionObserver",
    class {
      readonly state: Observer;
      constructor(callback: IntersectionObserverCallback) {
        this.state = { callback, observed: [], disconnected: false };
        observers.push(this.state);
      }
      observe(target: Element) {
        this.state.observed.push(target);
      }
      unobserve() {}
      disconnect() {
        this.state.disconnected = true;
      }
    },
  );
  return {
    observers,
    // Calls every observer, connected or not, as a careless browser might.
    intersect: (isIntersecting: boolean) =>
      act(() => {
        for (const observer of observers)
          observer.callback(
            observer.observed.map(
              (target) =>
                ({ isIntersecting, target }) as IntersectionObserverEntry,
            ),
            {} as IntersectionObserver,
          );
      }),
  };
}

const retitled = (title: string): Slide => ({ ...slide, title });

describe("slide view component", () => {
  it("draws the slide in a shadow root at 1280 by 720 scaled to fit its region at the slide's proportions", async () => {
    const { container } = render(
      <SlideView context={context} slide={slide} step={2} />,
    );
    await act(async () => {});
    const host = shadowHost(container);
    expect(host?.style.width).toBe("1280px");
    expect(host?.style.height).toBe("720px");
    expect(host?.style.transform).toBe("scale(0.5)");
    expect(host?.parentElement?.style.width).toBe("640px");
    expect(host?.parentElement?.style.height).toBe("360px");
    expect(host?.shadowRoot?.querySelector(".title")?.textContent).toBe(
      "Findings",
    );
  });

  it("draws the chosen step and clears the slide when it unmounts", async () => {
    const reports = vi.fn();
    const { container, rerender, unmount } = render(
      <SlideView context={context} slide={slide} step={1} onReport={reports} />,
    );
    await act(async () => {});
    const root = shadowHost(container)?.shadowRoot;
    expect(
      root?.querySelector(".block.text")?.classList.contains("hidden"),
    ).toBe(true);
    rerender(
      <SlideView context={context} slide={slide} step={2} onReport={reports} />,
    );
    expect(
      root?.querySelector(".block.text")?.classList.contains("hidden"),
    ).toBe(false);
    expect(reports).toHaveBeenLastCalledWith(
      expect.objectContaining({ fonts: "ready" }),
    );
    unmount();
    expect(root?.childNodes).toHaveLength(0);
  });

  it("draws a thumbnail only once its region first comes into view, fits it to the region and keeps the drawing when the region leaves the view", async () => {
    const { observers, intersect } = stubIntersections();
    const { container } = render(
      <SlideView context={context} mode="thumbnail" slide={slide} step={2} />,
    );
    await act(async () => {});
    expect(shadowHost(container)).toBeUndefined();
    expect(observers).toHaveLength(1);
    expect(observers[0]?.observed[0]).toBe(container.firstElementChild);
    intersect(false);
    await act(async () => {});
    expect(shadowHost(container)).toBeUndefined();
    intersect(true);
    await act(async () => {});
    const host = shadowHost(container);
    expect(host?.style.transform).toBe("scale(0.5)");
    expect(host?.parentElement?.style.width).toBe("640px");
    expect(host?.parentElement?.style.height).toBe("360px");
    expect(host?.shadowRoot?.querySelector(".title")?.textContent).toBe(
      "Findings",
    );
    expect(observers[0]?.disconnected).toBe(true);
    intersect(false);
    await act(async () => {});
    expect(host?.shadowRoot?.querySelector(".title")?.textContent).toBe(
      "Findings",
    );
  });

  it("draws a thumbnail at once where IntersectionObserver is missing and never reports from it", async () => {
    vi.stubGlobal("IntersectionObserver", undefined);
    const reports = vi.fn();
    const { container } = render(
      <SlideView
        context={context}
        mode="thumbnail"
        onReport={reports}
        slide={slide}
        step={2}
      />,
    );
    await act(async () => {});
    expect(
      shadowHost(container)?.shadowRoot?.querySelector(".title")?.textContent,
    ).toBe("Findings");
    expect(reports).not.toHaveBeenCalled();
  });

  it("shows a thumbnail's first slide at once and later changes only once they have stopped for 300 ms", async () => {
    vi.stubGlobal("IntersectionObserver", undefined);
    vi.useFakeTimers();
    const view = (shown: Slide, step: number) => (
      <SlideView context={context} mode="thumbnail" slide={shown} step={step} />
    );
    const { container, rerender } = render(view(slide, 1));
    await act(async () => {});
    const root = shadowHost(container)?.shadowRoot;
    const title = () => root?.querySelector(".title")?.textContent;
    const hidden = () =>
      root?.querySelector(".block.text")?.classList.contains("hidden");
    expect(title()).toBe("Findings");
    expect(hidden()).toBe(true);
    expect(thumbnailPause).toBe(300);
    rerender(view(slide, 2));
    act(() => vi.advanceTimersByTime(thumbnailPause - 1));
    expect(hidden()).toBe(true);
    // Another change starts the pause again.
    rerender(view(retitled("Typed"), 2));
    act(() => vi.advanceTimersByTime(thumbnailPause - 1));
    expect(title()).toBe("Findings");
    expect(hidden()).toBe(true);
    act(() => vi.advanceTimersByTime(1));
    expect(title()).toBe("Typed");
    expect(hidden()).toBe(false);
  });
});
