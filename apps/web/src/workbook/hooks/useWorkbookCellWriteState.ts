import type { GridCellStateInput } from "@cartulary/grid-adapter";
import { useCallback, useSyncExternalStore } from "react";
import type {
  WorkbookCellWriteSource,
  WorkbookCellWriteState,
} from "../runtime/workbookCellWriteProjection";

const saved: GridCellStateInput = Object.freeze({});
const pending: GridCellStateInput = Object.freeze({ pending: true });
const conflicted: GridCellStateInput = Object.freeze({ conflicted: true });

/** The grid adapter's cell state for unsaved work on a committed cell. */
export function workbookCellWriteGridState(
  state: WorkbookCellWriteState | null,
): GridCellStateInput {
  if (state === null) return saved;
  if (state.kind === "pending") return pending;
  if (state.kind === "conflicted") return conflicted;
  return { invalid: { message: state.message } };
}

/** A surface's committed cells, as the runtime's write projection reads them. */
export type WorkbookCellWriteReader = ReturnType<
  WorkbookCellWriteSource["surface"]
>;

/**
 * Reads one surface's committed cells from the runtime's write projection.
 * The reader changes identity only when a cell of that surface changes state.
 */
export function useWorkbookCellWriteState(
  source: WorkbookCellWriteSource,
  viewSchemaId: string,
): WorkbookCellWriteReader {
  const read = useCallback(
    () => source.surface(viewSchemaId),
    [source, viewSchemaId],
  );
  return useSyncExternalStore(source.subscribe, read);
}
