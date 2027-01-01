import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ViewTabs } from "./NetworkFlowViewTabs";

/** jsdom lays nothing out: every tab takes 200 px, and the strip shows 300. */
const tabWidth = 200;
let stripWidth = 300;
/** The room that the strip leaves about its tabs, on every side. */
let stripPadding = 0;

const observers = new Set<StripObserver>();
class StripObserver {
  readonly observed = new Set<Element>();
  constructor(readonly report: () => void) {
    observers.add(this);
  }
  observe(element: Element) {
    this.observed.add(element);
  }
  unobserve(element: Element) {
    this.observed.delete(element);
  }
  disconnect() {
    observers.delete(this);
  }
}

/** What the browser does before a paint: each new observer reports once. */
const started = new WeakSet<StripObserver>();
function startObservers() {
  act(() => {
    for (const observer of observers) {
      if (started.has(observer)) continue;
      started.add(observer);
      observer.report();
    }
  });
}

function resize(element: Element) {
  act(() => {
    for (const observer of observers)
      if (observer.observed.has(element)) observer.report();
  });
}

beforeEach(() => {
  stripWidth = 300;
  stripPadding = 0;
  vi.stubGlobal("ResizeObserver", StripObserver);
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(
    function (this: HTMLElement) {
      const strip = this.closest('[role="tablist"]');
      if (strip === null || this === strip)
        return new DOMRect(0, 0, stripWidth, 24);
      const index = Array.from(strip.children).indexOf(this);
      const left = stripPadding + index * tabWidth - strip.scrollLeft;
      return new DOMRect(left, 0, tabWidth, 24);
    },
  );
});

afterEach(() => {
  cleanup();
  observers.clear();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const tabsOf = (names: readonly string[]) =>
  names.map((name) => ({
    value: name,
    testId: `tab-${name}`,
    enabled: true,
    content: name,
  }));

function strip(selected: string | null, names: readonly string[]) {
  return (
    <ViewTabs
      label="Tables"
      panelId="panel"
      selected={selected}
      style={{ overflowX: "auto", padding: `${stripPadding}px` }}
      tabs={tabsOf(names)}
      onSelect={() => {}}
    />
  );
}

describe("Network Flow tab list", () => {
  it("scrolls its strip alone, by the least that shows a newly chosen tab whole, and moves no focus", () => {
    const scrolledIntoView = vi.spyOn(HTMLElement.prototype, "scrollIntoView");
    const names = ["a", "b", "c", "d"];
    const view = render(strip("a", names));
    const list = screen.getByRole("tablist", { name: "Tables" });
    startObservers();
    expect(list.scrollLeft).toBe(0);

    // The third tab ends at 600, 300 past the strip's end.
    view.rerender(strip("c", names));
    startObservers();
    expect(list.scrollLeft).toBe(300);
    // The second starts at 200, 100 before what the strip shows now.
    view.rerender(strip("b", names));
    startObservers();
    expect(list.scrollLeft).toBe(200);
    // The third then needs 100 more, and the second is in view no longer.
    view.rerender(strip("c", names));
    startObservers();
    expect(list.scrollLeft).toBe(300);

    // A strip narrower than the tab shows the tab's start, from either side.
    stripWidth = 150;
    resize(list);
    expect(list.scrollLeft).toBe(400);
    view.rerender(strip("d", names));
    startObservers();
    expect(list.scrollLeft).toBe(600);

    // A strip with a padding shows the tab between its paddings.
    stripWidth = 300;
    stripPadding = 4;
    view.rerender(strip("b", names));
    startObservers();
    expect(list.scrollLeft).toBe(200);
    view.rerender(strip("c", names));
    startObservers();
    expect(list.scrollLeft).toBe(308);

    expect(scrolledIntoView).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(document.body);
    expect(list.parentElement?.scrollLeft).toBe(0);
  });

  it("leaves its strip where it was scrolled to until another tab is chosen, its tabs change or a size changes", () => {
    const names = ["a", "b", "c", "d"];
    const view = render(strip("d", names));
    const list = screen.getByRole("tablist", { name: "Tables" });
    startObservers();
    expect(list.scrollLeft).toBe(500);

    // A render with the same choice and the same tabs looks at nothing.
    list.scrollLeft = 0;
    view.rerender(strip("d", names));
    startObservers();
    expect(list.scrollLeft).toBe(0);

    // The strip's own size, then a tab's.
    resize(list);
    expect(list.scrollLeft).toBe(500);
    list.scrollLeft = 0;
    resize(screen.getByTestId("tab-b"));
    expect(list.scrollLeft).toBe(500);

    // A tab more, and a tab fewer.
    list.scrollLeft = 0;
    view.rerender(strip("d", ["a", "b", "c", "d", "e"]));
    startObservers();
    expect(list.scrollLeft).toBe(500);
    resize(screen.getByTestId("tab-e"));
    list.scrollLeft = 0;
    view.rerender(strip("d", ["b", "c", "d", "e"]));
    startObservers();
    expect(list.scrollLeft).toBe(300);

    // No choice, no tab to show.
    list.scrollLeft = 120;
    view.rerender(strip(null, ["b", "c", "d", "e"]));
    startObservers();
    expect(list.scrollLeft).toBe(120);
  });
});
