import {
  type PendingCellWriteFact,
  pendingCellWriteKey,
  pendingCellWriteKeyIsOn,
  unexplainedRejectionMessage,
} from "./pending/workbookPendingQueue";
import type { WorkbookConflictEntry } from "./workbookConflictModel";

/**
 * Unsaved work on a committed cell, whether or not an editor is mounted. It
 * follows the write: pending from queue admission until acceptance, rejected
 * while a terminal failure halts replay on it, conflicted while a same-field
 * conflict is unresolved (Core 03 REQ-03-300).
 */
export type WorkbookCellWriteState =
  | {
      readonly kind: "pending";
      /** The submitted scalar value; null for an action payload. */
      readonly submitted: { readonly value: unknown } | null;
    }
  | {
      readonly kind: "rejected";
      readonly message: string;
      readonly submitted: { readonly value: unknown } | null;
      readonly unitId: string;
    }
  | { readonly kind: "conflicted" };

/** Reads the unsaved work on one committed cell of a surface. */
export type WorkbookSurfaceCellWrites = (
  recordId: string,
  fieldKey: string,
) => WorkbookCellWriteState | null;

/** A write owner outside the queue: the cells its admitted work will write. */
export type WorkbookOperationCellWrites = {
  /** Keys of `pendingCellWriteKey`; one identity until the set changes. */
  readonly pendingCells: () => ReadonlySet<string>;
  readonly subscribe: (listener: () => void) => () => void;
};

const operationPending: WorkbookCellWriteState = Object.freeze({
  kind: "pending",
  submitted: null,
});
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

function sameCells(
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
 * One projection for every write path, read one surface at a time. The queue
 * knows the value an editor submitted, so its fact is shown first. An
 * operation the server applies as a whole (a paste, fill, clear, tag
 * assignment or inspector submission) marks its cells pending over the saved
 * value, which stays until its acceptance brings the new rows. A surface's
 * reader keeps its identity until one of that surface's cells changes state,
 * so a write on another surface re-renders nothing here.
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
      readonly operations: readonly ReadonlySet<string>[];
      readonly cells: ReadonlyMap<string, WorkbookCellWriteState>;
      readonly read: WorkbookSurfaceCellWrites;
    }
  >();
  const surface = (viewSchemaId: string): WorkbookSurfaceCellWrites => {
    const facts = source.facts();
    const conflicts = source.conflicts();
    const operations = source
      .operations()
      .map((operation) => operation.pendingCells());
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
    for (const keys of operations)
      for (const key of keys)
        if (pendingCellWriteKeyIsOn(key, viewSchemaId))
          cells.set(key, operationPending);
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
      observed !== undefined && sameCells(observed.cells, cells)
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
