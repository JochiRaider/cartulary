import type { GridRowIdentity } from "./core";

/** A cell by the vendor's own indexes. */
type VendorPosition = { readonly idx: number; readonly rowIdx: number };

export type GridCommandCellHold = {
  /** A command took focus in the cell at this position. */
  readonly hold: (
    position: VendorPosition,
    rowIdentity: GridRowIdentity,
  ) => void;
  /** The command gives focus up, or is about to. */
  readonly release: () => void;
  /** The vendor's position is moving for a hold and not for the analyst. */
  readonly moving: () => boolean;
};

/**
 * A row's command that holds focus keeps its cell in use. The vendor keeps
 * one cell drawn wherever the scrollport ends, the one at its position, and
 * draws the others only in view. While a command holds focus the position
 * stands on the command's cell, so an inspector that opens beside the grid
 * and narrows it does not remove the command, and focus with it.
 *
 * The position goes back when the command gives focus up. It is also the
 * grid's tab stop, so a Tab key releases before the browser looks for the
 * next stop. None of these moves is the analyst's: the active cell stays
 * what it was.
 */
export function createGridCommandCellHold(driver: {
  /** An open editor stands at the position and is not moved off it. */
  readonly editorOpen: () => boolean;
  /** Where the position rests without a hold, for a command of this row. */
  readonly restingPosition: (
    rowIdentity: GridRowIdentity,
  ) => VendorPosition | undefined;
  /** Moves the vendor's position and leaves scroll and focus as they are. */
  readonly select: (position: VendorPosition) => void;
}): GridCommandCellHold {
  let heldRow: GridRowIdentity | null = null;
  let moving = false;
  const select = (position: VendorPosition) => {
    moving = true;
    try {
      driver.select(position);
    } finally {
      moving = false;
    }
  };
  return {
    hold(position, rowIdentity) {
      if (driver.editorOpen()) return;
      heldRow = rowIdentity;
      select(position);
    },
    release() {
      if (heldRow === null) return;
      const position = driver.restingPosition(heldRow);
      heldRow = null;
      if (position !== undefined) select(position);
    },
    moving: () => moving,
  };
}
