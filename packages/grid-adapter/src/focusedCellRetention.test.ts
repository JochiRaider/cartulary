// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest";
import { bindGridFocusedCellRetention } from "./focusedCellRetention";

afterEach(() => {
  document.body.replaceChildren();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

/** A 400 by 300 scrollport over a wide, tall grid, with one focusable cell. */
function mountedGrid(cellAt: { left: number; top: number }) {
  const size = { width: 400, height: 300 };
  // Like the browser's observer: it reports the size once on observing, and
  // then the fractional size after each change.
  type Notify = (entries: { contentRect: typeof size }[]) => void;
  const resized: Notify[] = [];
  vi.stubGlobal(
    "ResizeObserver",
    class {
      readonly #notify: Notify;
      constructor(notify: Notify) {
        this.#notify = notify;
      }
      observe() {
        resized.push(this.#notify);
        this.#notify([{ contentRect: { ...size } }]);
      }
      disconnect() {
        resized.splice(resized.indexOf(this.#notify), 1);
      }
    },
  );
  const root = document.createElement("div");
  const cell = document.createElement("div");
  const outside = document.createElement("button");
  root.setAttribute("role", "grid");
  cell.setAttribute("role", "gridcell");
  cell.tabIndex = 0;
  root.append(cell);
  document.body.append(root, outside);
  Object.defineProperties(root, {
    clientWidth: { get: () => size.width },
    offsetWidth: { get: () => size.width },
    scrollWidth: { value: 2000 },
    clientHeight: { get: () => size.height },
    offsetHeight: { get: () => size.height },
    scrollHeight: { value: 2000 },
  });
  root.style.cssText = "box-sizing:border-box;overflow:auto;width:400px";
  vi.spyOn(root, "getBoundingClientRect").mockImplementation(
    () => new DOMRect(0, 0, size.width, size.height),
  );
  vi.spyOn(cell, "getBoundingClientRect").mockImplementation(
    () =>
      new DOMRect(
        cellAt.left - root.scrollLeft,
        cellAt.top - root.scrollTop,
        100,
        30,
      ),
  );
  const scroll = vi.fn((options?: ScrollToOptions | number) => {
    if (typeof options === "object") {
      root.scrollLeft = options.left ?? root.scrollLeft;
      root.scrollTop = options.top ?? root.scrollTop;
    }
  });
  root.scrollTo = scroll;
  const resize = (next: Partial<typeof size>) => {
    Object.assign(size, next);
    root.style.width = `${size.width}px`;
    for (const notify of [...resized]) notify([{ contentRect: { ...size } }]);
  };
  return { root, cell, outside, scroll, resize, observers: resized };
}

describe("focused cell retention", () => {
  it("scrolls by the least amount when a shrinking scrollport would hide the focused cell", () => {
    // The cell rests on the lower edge: rows 270 to 300 of a 300 px port.
    const grid = mountedGrid({ left: 0, top: 270 });
    const dispose = bindGridFocusedCellRetention(grid.root);
    grid.cell.focus();
    // Sizes come in fractions of a pixel.
    grid.resize({ height: 257.5 });
    expect(grid.scroll).toHaveBeenCalledTimes(1);
    expect([grid.root.scrollLeft, grid.root.scrollTop]).toEqual([0, 42.5]);
    // The same for width: the cell ends at the scrollport's inline end.
    const wide = mountedGrid({ left: 300, top: 0 });
    bindGridFocusedCellRetention(wide.root);
    wide.cell.focus();
    wide.resize({ width: 340 });
    expect([wide.root.scrollLeft, wide.root.scrollTop]).toEqual([60, 0]);
    // A hairline under the lower edge, where a held new row overlaps the
    // last row, still counts as in view.
    const last = mountedGrid({ left: 0, top: 271 });
    bindGridFocusedCellRetention(last.root);
    last.cell.focus();
    last.resize({ height: 258 });
    expect(last.root.scrollTop).toBe(43);
    expect(grid.observers).toHaveLength(1);
    dispose();
    expect(grid.observers).toHaveLength(0);
  });

  it("keeps a focused control in view where its cell is wider than the scrollport shows", () => {
    // The cell starts at 350 in a 400 px port and is cut there; its control
    // runs from 355 to 390.
    const withControl = (cellWidth: number) => {
      const grid = mountedGrid({ left: 350, top: 0 });
      const control = document.createElement("button");
      grid.cell.append(control);
      vi.spyOn(grid.cell, "getBoundingClientRect").mockImplementation(
        () => new DOMRect(350 - grid.root.scrollLeft, 0, cellWidth, 30),
      );
      vi.spyOn(control, "getBoundingClientRect").mockImplementation(
        () => new DOMRect(355 - grid.root.scrollLeft, 5, 35, 20),
      );
      bindGridFocusedCellRetention(grid.root);
      control.focus();
      return grid;
    };
    // The whole cell comes back where it fits, and the control where not.
    const fitting = withControl(100);
    fitting.resize({ width: 340 });
    expect([fitting.root.scrollLeft, fitting.root.scrollTop]).toEqual([110, 0]);
    const wide = withControl(500);
    wide.resize({ width: 340 });
    expect([wide.root.scrollLeft, wide.root.scrollTop]).toEqual([50, 0]);
    // A control that stays in view moves nothing, cut cell or not.
    const kept = withControl(100);
    kept.resize({ width: 395 });
    expect(kept.scroll).not.toHaveBeenCalled();
  });

  it("leaves the grid alone unless the focused cell was in view and lost it", () => {
    // Still in view after the loss.
    const clear = mountedGrid({ left: 0, top: 100 });
    bindGridFocusedCellRetention(clear.root);
    clear.cell.focus();
    clear.resize({ height: 258 });
    expect(clear.scroll).not.toHaveBeenCalled();
    // Already out of view before the loss.
    const hidden = mountedGrid({ left: 0, top: 290 });
    bindGridFocusedCellRetention(hidden.root);
    hidden.cell.focus();
    hidden.resize({ height: 258 });
    expect(hidden.scroll).not.toHaveBeenCalled();
    // Each axis is its own: a cell the scrollport's inline end already cut
    // is still kept between the upper and lower edges, and moved no other way.
    const cut = mountedGrid({ left: 350, top: 270 });
    bindGridFocusedCellRetention(cut.root);
    cut.cell.focus();
    cut.resize({ width: 380, height: 258 });
    expect([cut.root.scrollLeft, cut.root.scrollTop]).toEqual([0, 42]);
    // Focus outside the grid.
    const unfocused = mountedGrid({ left: 0, top: 270 });
    bindGridFocusedCellRetention(unfocused.root);
    unfocused.outside.focus();
    unfocused.resize({ height: 258 });
    expect(unfocused.scroll).not.toHaveBeenCalled();
    // A scrollport that grows, after one that shrank without focus.
    unfocused.cell.focus();
    unfocused.resize({ height: 300 });
    expect(unfocused.scroll).not.toHaveBeenCalled();
    // An open editor reveals itself.
    const editing = mountedGrid({ left: 0, top: 270 });
    bindGridFocusedCellRetention(editing.root);
    editing.cell.setAttribute("data-grid-editing", "true");
    editing.cell.focus();
    editing.resize({ height: 258 });
    expect(editing.scroll).not.toHaveBeenCalled();
  });
});
