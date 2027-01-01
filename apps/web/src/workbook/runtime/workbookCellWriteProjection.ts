import {
  type PendingCellWriteFact,
  pendingCellWriteKey,
  pendingCellWriteKeyIsOn,
  unexplainedRejectionMessage,
} from "./pending/workbookPendingQueue";
import type { WorkbookConflictEntry } from "./workbookConflictModel";

/**
 * A write on a committed cell that the surface's rows do not show, whether or
 * not an editor is mounted. It follows the write: pending from admission
 * until the server answers, and also where the full queue refused it and its
 * analyst has not edited or discarded it (REQ-03-099); rejected while a
 * terminal failure halts replay on it; and conflicted while a same-field
 * conflict is unresolved (Core 03 REQ-03-300).
 */
export type WorkbookCellWriteState =
  | {
      readonly kind: "pending";
      /**
       * The value the write stores, where the client holds it; null for an
       * action payload and for a result the server decides.
       */
      readonly submitted: { readonly value: unknown } | null;
    }
  | {
      readonly kind: "rejected";
      readonly message: string;
      readonly submitted: { readonly value: unknown } | null;
      readonly unitId: string;
    }
  | { readonly kind: "conflicted" };

/** Reads the write on one committed cell of a surface. */
type WorkbookSurfaceCellWrites = (
  recordId: string,
  fieldKey: string,
) => WorkbookCellWriteState | null;

/** What an operation outside the queue does to one committed cell. */
export type WorkbookOperationCellWrite = Extract<
  WorkbookCellWriteState,
  { readonly kind: "pending" }
>;

/** A write owner outside the queue: the cells its admitted work writes. */
export type WorkbookOperationCellWrites = {
  /** By `pendingCellWriteKey`; one identity until a cell's write changes. */
  readonly cellWrites: () => ReadonlyMap<string, WorkbookOperationCellWrite>;
  readonly subscribe: (listener: () => void) => () => void;
};

/**
 * What a cell shows in place of its row's own value, or null for the row's
 * value: a pending or rejected write shows the value it submitted, where the
 * client holds it, and a cell in conflict keeps the saved one (Design §8.2).
 */
export function workbookCellWriteShown(
  state: WorkbookCellWriteState | null,
): { readonly value: unknown } | null {
  return state === null || state.kind === "conflicted" ? null : state.submitted;
}

const conflicted: WorkbookCellWriteState = Object.freeze({
  kind: "conflicted",
});

function sameSubmitted(
  a: { readonly value: unknown } | null,
  b: { readonly value: unknown } | null,
): boolean {
  return a === null || b === null ? a === b : Object.is(a.value, b.value);
}

function sameState(
  a: WorkbookCellWriteState,
  b: WorkbookCellWriteState,
): boolean {
  if (a.kind === "conflicted" || b.kind === "conflicted")
    return a.kind === b.kind;
  if (a.kind === "rejected" || b.kind === "rejected")
    return (
      a.kind === "rejected" &&
      b.kind === "rejected" &&
      a.message === b.message &&
      a.unitId === b.unitId &&
      sameSubmitted(a.submitted, b.submitted)
    );
  return sameSubmitted(a.submitted, b.submitted);
}

/** Whether two sets of cell writes describe the same writes. */
export function sameWorkbookCellWrites(
  a: ReadonlyMap<string, WorkbookCellWriteState>,
  b: ReadonlyMap<string, WorkbookCellWriteState>,
): boolean {
  if (a.size !== b.size) return false;
  for (const [key, state] of b) {
    const previous = a.get(key);
    if (previous === undefined || !sameState(previous, state)) return false;
  }
  return true;
}

/**
 * One projection for every write path, read one surface at a time. An
 * operation the server applies as a whole (a paste, fill, clear, tag
 * assignment or inspector submission) marks its cells pending, with the value
 * it stores where the client holds it. A queued write on the same cell is newer, so its
 * fact wins. A surface's reader keeps its identity until one of that
 * surface's cells changes state, so a write on another surface re-renders
 * nothing here.
 */
export function createWorkbookCellWriteProjection(source: {
  readonly facts: () => ReadonlyMap<string, PendingCellWriteFact>;
  readonly conflicts: () => readonly WorkbookConflictEntry[];
  readonly operations: () => readonly WorkbookOperationCellWrites[];
  readonly subscribe: (listener: () => void) => () => void;
}) {
  const surfaces = new Map<
    string,
    {
      readonly facts: ReadonlyMap<string, PendingCellWriteFact>;
      readonly conflicts: readonly WorkbookConflictEntry[];
      readonly operations: readonly ReadonlyMap<
        string,
        WorkbookOperationCellWrite
      >[];
      readonly cells: ReadonlyMap<string, WorkbookCellWriteState>;
      readonly read: WorkbookSurfaceCellWrites;
    }
  >();
  const surface = (viewSchemaId: string): WorkbookSurfaceCellWrites => {
    const facts = source.facts();
    const conflicts = source.conflicts();
    const operations = source
      .operations()
      .map((operation) => operation.cellWrites());
    const observed = surfaces.get(viewSchemaId);
    if (
      observed?.facts === facts &&
      observed.conflicts === conflicts &&
      observed.operations.length === operations.length &&
      observed.operations.every((cells, index) => cells === operations[index])
    )
      return observed.read;
    // Later sources win: a queued write over an operation, a conflict over both.
    const cells = new Map<string, WorkbookCellWriteState>();
    for (const writes of operations)
      for (const [key, write] of writes)
        if (pendingCellWriteKeyIsOn(key, viewSchemaId)) cells.set(key, write);
    for (const [key, fact] of facts)
      if (fact.viewSchemaId === viewSchemaId)
        cells.set(
          key,
          fact.state === "rejected"
            ? {
                kind: "rejected",
                message: fact.message ?? unexplainedRejectionMessage,
                submitted: fact.submitted,
                unitId: fact.unitId,
              }
            : { kind: "pending", submitted: fact.submitted },
        );
    for (const entry of conflicts)
      if (entry.origin.viewSchemaId === viewSchemaId)
        cells.set(
          pendingCellWriteKey(
            viewSchemaId,
            entry.conflict.record_id,
            entry.conflict.field_key,
          ),
          conflicted,
        );
    const kept =
      observed !== undefined && sameWorkbookCellWrites(observed.cells, cells)
        ? observed
        : {
            cells,
            read: (recordId: string, fieldKey: string) =>
              cells.get(
                pendingCellWriteKey(viewSchemaId, recordId, fieldKey),
              ) ?? null,
          };
    surfaces.set(viewSchemaId, {
      facts,
      conflicts,
      operations,
      cells: kept.cells,
      read: kept.read,
    });
    return kept.read;
  };
  const subscribe = (listener: () => void) => {
    const releases = [
      source.subscribe(listener),
      ...source.operations().map((operation) => operation.subscribe(listener)),
    ];
    return () => {
      for (const release of releases) release();
    };
  };
  return { surface, subscribe };
}

export type WorkbookCellWriteSource = ReturnType<
  typeof createWorkbookCellWriteProjection
>;
