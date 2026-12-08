import { useRef } from "react";
import type {
  WorkbookQueryRow,
  WorkbookReadScope,
} from "../query/WorkbookQueryRow";
import {
  sameWorkbookReadScope,
  workbookRowIsAdmissible,
} from "../query/workbookRowObservation";

/**
 * The inspector's retained observation. A concealed row is held, not admitted:
 * it keeps the inspector's subject, and with it the owners' state, but its
 * content stays hidden until its source accepts the record again.
 */
export type WorkbookRetainedInspectorRow<Row> = Readonly<{
  row: Row | null;
  concealed: boolean;
}>;

const noRow = Object.freeze({ row: null, concealed: false });

/** Retains one source-accepted observation independently of loaded-window membership. */
export function useRetainedInspectorRow<Row>(input: {
  readonly recordId: string | null;
  readonly rows: readonly (Row | null | undefined)[];
  readonly sourceRow: (row: Row) => WorkbookQueryRow | null;
  readonly scope: WorkbookReadScope | null;
  readonly readable: boolean;
  /** The runtime's authority suspension (REQ-03-100). */
  readonly suspended: boolean;
}): WorkbookRetainedInspectorRow<Row> {
  const retained = useRef<{
    recordId: string;
    row: Row;
    scope: WorkbookReadScope;
  } | null>(null);
  if (!input.readable || !input.recordId) {
    retained.current = null;
    return noRow;
  }
  const held =
    retained.current?.recordId === input.recordId ? retained.current : null;
  // Suspension conceals rather than withdraws (REQ-03-100): the observation
  // stays bound to the authority its source accepted it under (REQ-03-299).
  if (!input.scope) {
    if (input.suspended && held) return { row: held.row, concealed: true };
    retained.current = null;
    return noRow;
  }
  let current =
    held && sameWorkbookReadScope(held.scope, input.scope) ? held : null;
  for (const row of input.rows) {
    if (!row) continue;
    const source = input.sourceRow(row);
    if (
      !source ||
      !workbookRowIsAdmissible(source, input.recordId, input.scope)
    )
      continue;
    const prior = current && input.sourceRow(current.row);
    if (!prior || source.row_version >= prior.row_version)
      current = { recordId: input.recordId, row, scope: input.scope };
  }
  if (current) {
    retained.current = current;
    return { row: current.row, concealed: false };
  }
  // A new lifetime of the same account and incident admits the record only
  // when its source accepts it under that lifetime; until then the held
  // observation stays concealed.
  if (
    held &&
    held.scope.actorId === input.scope.actorId &&
    held.scope.incidentId === input.scope.incidentId
  )
    return { row: held.row, concealed: true };
  retained.current = null;
  return noRow;
}
