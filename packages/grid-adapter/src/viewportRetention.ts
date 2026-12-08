import { type RefObject, useLayoutEffect, useRef } from "react";
import type { GridRowIdentity, GridSurfaceIdentity } from "./core";
import { gridSurfaceIdentitiesEqual } from "./core";
import type { GridRdgPositionMap } from "./rdgPositionMap";
import {
  type GridSemanticCoordinateModel,
  gridAnchorKey,
} from "./semanticPresentation";

type GridRowPositions = GridSemanticCoordinateModel & GridRdgPositionMap;

/**
 * The grid's place when its rows were withdrawn: the record at the top of the
 * scrollport and how far the scrollport sat from that record's row.
 */
export type GridViewportPlace = {
  readonly surface: GridSurfaceIdentity;
  readonly anchor: {
    readonly rowIdentity: GridRowIdentity;
    readonly offsetPx: number;
  } | null;
  readonly scrollLeft: number;
  readonly scrollTop: number;
};

export type GridScrollPosition = {
  readonly scrollLeft: number;
  readonly scrollTop: number;
};

/**
 * Read the place a presentation shows at a scroll position. Rows share one
 * height, so the first row the scrollport shows is the row at that offset.
 */
export function captureGridViewportPlace(
  presentation: GridRowPositions,
  scroll: GridScrollPosition,
  rowHeightPx: number,
): GridViewportPlace {
  const topRowIdx = Math.floor(scroll.scrollTop / rowHeightPx);
  // The first record at or below the top row anchors; a group header above
  // it keeps a negative offset. Past the last record, the last one anchors.
  let below: { rowIdentity: GridRowIdentity; rowIdx: number } | null = null;
  let above: { rowIdentity: GridRowIdentity; rowIdx: number } | null = null;
  for (const rowIdentity of presentation.rowIdentities) {
    const rowIdx = rdgRowIndex(presentation, rowIdentity);
    if (rowIdx === undefined) continue;
    if (rowIdx >= topRowIdx) {
      if (below === null || rowIdx < below.rowIdx)
        below = { rowIdentity, rowIdx };
    } else if (above === null || rowIdx > above.rowIdx) {
      above = { rowIdentity, rowIdx };
    }
  }
  const anchorRow = below ?? above;
  return {
    surface: presentation.surface,
    anchor:
      anchorRow === null
        ? null
        : {
            rowIdentity: anchorRow.rowIdentity,
            offsetPx: scroll.scrollTop - anchorRow.rowIdx * rowHeightPx,
          },
    scrollLeft: scroll.scrollLeft,
    scrollTop: scroll.scrollTop,
  };
}

/**
 * Where the scrollport returns once rows are presented again: the anchoring
 * record at its former offset, or the former position when that record left.
 * A place from another surface does not apply.
 */
export function restoredGridViewportScroll(
  place: GridViewportPlace,
  presentation: GridRowPositions,
  rowHeightPx: number,
): GridScrollPosition | null {
  if (!gridSurfaceIdentitiesEqual(place.surface, presentation.surface))
    return null;
  const rowIdx =
    place.anchor === null
      ? undefined
      : rdgRowIndex(presentation, place.anchor.rowIdentity);
  return {
    scrollLeft: place.scrollLeft,
    scrollTop:
      rowIdx === undefined || place.anchor === null
        ? place.scrollTop
        : Math.max(0, rowIdx * rowHeightPx + place.anchor.offsetPx),
  };
}

function rdgRowIndex(
  presentation: GridRowPositions,
  rowIdentity: GridRowIdentity,
): number | undefined {
  for (const fieldKey of presentation.fieldKeys) {
    const position = presentation.positions.get(
      gridAnchorKey({ fieldKey, rowIdentity, surface: presentation.surface }),
    );
    if (position !== undefined) return position.rowIdx;
  }
  return undefined;
}

/**
 * Keeps the place rows leave and, when they return after a concealment,
 * scrolls back to it. Scrolling alone never moves focus. A withdrawal that no
 * concealment covered keeps the reset position.
 */
export function useConcealedViewportPlace({
  concealed,
  getScrollElement,
  presentationRef,
  presentsRows,
  rowHeightPx,
  withdrawnPlace,
}: {
  readonly concealed: boolean;
  readonly getScrollElement: () => HTMLElement | null;
  readonly presentationRef: RefObject<GridRowPositions>;
  readonly presentsRows: boolean;
  readonly rowHeightPx: number;
  /** The place read before the render that withdrew the rows committed. */
  readonly withdrawnPlace: GridViewportPlace | null;
}): void {
  const retainedRef = useRef<{
    readonly concealed: boolean;
    readonly place: GridViewportPlace;
  } | null>(null);
  useLayoutEffect(() => {
    const retained = retainedRef.current;
    if (!presentsRows) {
      if (retained === null) {
        if (withdrawnPlace !== null)
          retainedRef.current = { concealed, place: withdrawnPlace };
      } else if (concealed && !retained.concealed) {
        retainedRef.current = { ...retained, concealed };
      }
      return;
    }
    if (retained === null) return;
    retainedRef.current = null;
    if (!retained.concealed && !concealed) return;
    const element = getScrollElement();
    if (element === null) return;
    const scroll = restoredGridViewportScroll(
      retained.place,
      presentationRef.current,
      rowHeightPx,
    );
    if (scroll === null) return;
    element.scrollTop = scroll.scrollTop;
    element.scrollLeft = scroll.scrollLeft;
  });
}
