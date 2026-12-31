import { useLayoutEffect, useRef } from "react";
import {
  elementCssScale,
  gridContentViewport,
  gridRevealDelta,
  isFrozenDataCell,
} from "./viewportGeometry";

/**
 * A region beside the grid that takes some of its space must not hide the
 * cell the analyst is working in. When the scrollport loses height and the
 * focused cell was in view between its upper and lower edges, the grid
 * scrolls by the least amount that shows the cell again; the same holds for
 * width. A control that holds focus inside its cell decides by its own place
 * whether it was in view, since its cell can reach past the edge; its whole
 * cell comes back where that fits. Nothing else moves the grid here: not a
 * cell that was already out of view, not a scrollport that grows, and not a
 * grid without focus. An open editor has its own reveal.
 */
export function bindGridFocusedCellRetention(root: HTMLElement): () => void {
  if (typeof ResizeObserver === "undefined") return () => {};
  // The observer reports sizes in fractions of a pixel, as rows are laid out.
  let size: { readonly width: number; readonly height: number } | null = null;
  const observer = new ResizeObserver((entries) => {
    const box = entries.at(-1)?.contentRect;
    if (box === undefined) return;
    const previous = size;
    size = { width: box.width, height: box.height };
    if (previous === null) return;
    const lostWidth = Math.max(0, previous.width - size.width);
    const lostHeight = Math.max(0, previous.height - size.height);
    if (lostWidth === 0 && lostHeight === 0) return;
    const focused = focusedInGrid(root);
    if (focused !== null) keepInView(root, focused, lostWidth, lostHeight);
  });
  observer.observe(root);
  return () => observer.disconnect();
}

/** Binds the retention to the grid's scroll element for as long as it lives. */
export function useGridFocusedCellRetention(
  getRoot: () => HTMLElement | null,
): void {
  const bound = useRef<{
    readonly root: HTMLElement;
    readonly dispose: () => void;
  } | null>(null);
  useLayoutEffect(() => {
    const root = getRoot();
    if (bound.current?.root === root) return;
    bound.current?.dispose();
    bound.current =
      root === null
        ? null
        : { root, dispose: bindGridFocusedCellRetention(root) };
  });
  useLayoutEffect(
    () => () => {
      bound.current?.dispose();
      bound.current = null;
    },
    [],
  );
}

type FocusedInGrid = {
  readonly cell: HTMLElement;
  /** The cell itself, or the control in it that holds focus. */
  readonly element: HTMLElement;
};

function focusedInGrid(root: HTMLElement): FocusedInGrid | null {
  const active = root.ownerDocument.activeElement;
  if (
    !(active instanceof HTMLElement) ||
    !root.contains(active) ||
    active.closest('[data-grid-editing="true"]')
  )
    return null;
  const cell = active.closest<HTMLElement>('[role="gridcell"]');
  return cell !== null && root.contains(cell)
    ? { cell, element: active }
    : null;
}

/**
 * Scroll on each axis that lost space, if what holds focus was in view on that
 * axis before the loss. The scrollport keeps its start edges and its scroll
 * position, so the space went from its end edges.
 */
function keepInView(
  root: HTMLElement,
  { cell, element }: FocusedInGrid,
  lostWidth: number,
  lostHeight: number,
) {
  const now = gridContentViewport(root, cell);
  const scale = elementCssScale(root);
  const rect = element.getBoundingClientRect();
  const whole = cell.getBoundingClientRect();
  // A new row held at the lower edge lies a hairline over the last row, so
  // a pixel under an edge still counts as in view.
  const slack = 1.5 * scale;
  const dy =
    lostHeight > 0 &&
    rect.top >= now.top - slack &&
    rect.bottom <= now.bottom + lostHeight * scale + slack
      ? revealDelta(
          [rect.top, rect.bottom],
          [whole.top, whole.bottom],
          [now.top, now.bottom],
        ) / scale
      : 0;
  const rtl = getComputedStyle(root).direction === "rtl";
  const left = rtl ? now.left - lostWidth * scale : now.left;
  const right = rtl ? now.right : now.right + lostWidth * scale;
  const dx =
    lostWidth > 0 &&
    !isFrozenDataCell(cell) &&
    rect.left >= left - slack &&
    rect.right <= right + slack
      ? revealDelta(
          [rect.left, rect.right],
          [whole.left, whole.right],
          [now.left, now.right],
        ) / scale
      : 0;
  if (dx || dy)
    root.scrollTo({
      left: root.scrollLeft + dx,
      top: root.scrollTop + dy,
      behavior: "instant",
    });
}

type Extent = readonly [start: number, end: number];

/** What shows the hidden element again, with its whole cell where that fits. */
function revealDelta(element: Extent, cell: Extent, port: Extent): number {
  const needed = gridRevealDelta(...element, ...port);
  return needed === 0 || cell[1] - cell[0] > port[1] - port[0]
    ? needed
    : gridRevealDelta(...cell, ...port);
}
