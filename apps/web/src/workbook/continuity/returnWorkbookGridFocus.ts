import {
  type GridCellAnchor,
  type GridFocusTarget,
  type GridHandle,
  gridRowIdentitiesEqual,
} from "@cartulary/grid-adapter";
import { focusWorkbookShellFallback } from "../components/workbookFocusFallback";

/** The record and field a grid element stands in, by the grid's own marks. */
export function workbookGridCellOf(target: Element) {
  const cell =
    target.closest<HTMLElement>("[data-grid-field-key]") ??
    target
      .closest("[role='gridcell']")
      ?.querySelector<HTMLElement>("[data-grid-field-key]");
  return {
    fieldKey: cell?.dataset.gridFieldKey,
    recordId: target.closest<HTMLElement>("[data-grid-record-id]")?.dataset
      .gridRecordId,
  };
}

/**
 * Returns keyboard focus to a grid cell, or to what is left of it (Design
 * §8.5): the cell while its row and field are presented, the row's first
 * presented field when the field is gone, the grid when the row is gone, and
 * the shell when the grid is. The grid's scroll position stays as it is
 * (Design §8.4), whether or not the cell is in view.
 *
 * The return gives way to the analyst: a press, a key or focus that lands
 * somewhere else ends it. The caller's controller ends it too.
 */
export async function returnWorkbookGridFocus({
  cell,
  controller,
  grid,
  preserveSelection,
  rowAvailable = () => true,
}: {
  /** Null returns to the grid itself. */
  readonly cell: GridCellAnchor | null;
  readonly controller: AbortController;
  /** Null when the source no longer offers its grid. */
  readonly grid: GridHandle | null;
  /** A return that must not replace an independently owned range. */
  readonly preserveSelection: boolean;
  /** The source's own word on whether the row is still there. */
  readonly rowAvailable?: (cell: GridCellAnchor) => boolean;
}) {
  const options = {
    signal: controller.signal,
    preserveSelection,
    preserveViewport: true,
  };
  let destination: GridFocusTarget | null = null;
  // Own the entire chain, including the gaps between adapter requests.
  const cancel = () => controller.abort();
  const externalFocus = (event: FocusEvent) => {
    if (
      destination?.kind === "root" &&
      event.target === grid?.getScrollElement()
    )
      return;
    if (destination?.kind === "cell" && event.target instanceof Element) {
      const arrived = workbookGridCellOf(event.target);
      if (
        arrived.fieldKey === destination.anchor.fieldKey &&
        destination.anchor.rowIdentity.kind === "core_record" &&
        arrived.recordId === destination.anchor.rowIdentity.recordId
      )
        return;
    }
    cancel();
  };
  document.addEventListener("focusin", externalFocus, true);
  document.addEventListener("pointerdown", cancel, true);
  document.addEventListener("keydown", cancel, true);
  try {
    if (grid) {
      const presented = grid.presentation?.getSnapshot();
      if (
        cell &&
        rowAvailable(cell) &&
        presented?.rowIdentities.some((identity) =>
          gridRowIdentitiesEqual(identity, cell.rowIdentity),
        )
      ) {
        const fieldKey = presented.fieldKeys.includes(cell.fieldKey)
          ? cell.fieldKey
          : presented.fieldKeys[0];
        if (fieldKey) {
          destination = { kind: "cell", anchor: { ...cell, fieldKey } };
          const result = await grid.requestFocus(destination, options);
          if (result !== "unavailable") return;
        }
      }
      if (controller.signal.aborted) return;
      destination = { kind: "root" };
      const result = await grid.requestFocus(destination, options);
      if (result !== "unavailable") return;
    }
    if (!controller.signal.aborted) focusWorkbookShellFallback();
  } finally {
    document.removeEventListener("focusin", externalFocus, true);
    document.removeEventListener("pointerdown", cancel, true);
    document.removeEventListener("keydown", cancel, true);
  }
}
