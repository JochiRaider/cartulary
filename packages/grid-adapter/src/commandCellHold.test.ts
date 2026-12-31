import { describe, expect, it, vi } from "vitest";
import { createGridCommandCellHold } from "./commandCellHold";
import type { GridRowIdentity } from "./core";

const row = (recordId: string): GridRowIdentity => ({
  kind: "core_record",
  recordId,
});

function holding() {
  const state = {
    editorOpen: false,
    resting: { idx: 2, rowIdx: 0 } as
      | { idx: number; rowIdx: number }
      | undefined,
  };
  const movedForHold: boolean[] = [];
  const restingPosition = vi.fn((_row: GridRowIdentity) => state.resting);
  const select = vi.fn(() => {
    movedForHold.push(hold.moving());
  });
  const hold = createGridCommandCellHold({
    editorOpen: () => state.editorOpen,
    restingPosition,
    select,
  });
  return { hold, movedForHold, restingPosition, select, state };
}

describe("command cell hold", () => {
  it("moves the vendor's position for a focused command and returns it", () => {
    const { hold, movedForHold, restingPosition, select, state } = holding();
    hold.hold({ idx: 9, rowIdx: 4 }, row("row-5"));
    expect(select).toHaveBeenLastCalledWith({ idx: 9, rowIdx: 4 });
    hold.release();
    // The row of the command says where the position rests without an
    // active cell.
    expect(restingPosition).toHaveBeenCalledExactlyOnceWith(row("row-5"));
    expect(select).toHaveBeenLastCalledWith({ idx: 2, rowIdx: 0 });
    // Neither move is the analyst's, and the mark does not outlive a move.
    expect(movedForHold).toEqual([true, true]);
    expect(hold.moving()).toBe(false);
    // A second release has nothing to return.
    hold.release();
    expect(select).toHaveBeenCalledTimes(2);
    // A row that left has no position; the vendor keeps the one it has.
    hold.hold({ idx: 9, rowIdx: 4 }, row("row-5"));
    state.resting = undefined;
    hold.release();
    expect(select).toHaveBeenCalledTimes(3);
  });

  it("leaves an open editor and a position it does not hold alone", () => {
    const { hold, select, state } = holding();
    hold.release();
    expect(select).not.toHaveBeenCalled();
    state.editorOpen = true;
    hold.hold({ idx: 9, rowIdx: 4 }, row("row-5"));
    hold.release();
    expect(select).not.toHaveBeenCalled();
  });
});
