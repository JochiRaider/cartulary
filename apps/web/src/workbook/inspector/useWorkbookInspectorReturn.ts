import {
  type GridCellAnchor,
  type GridHandle,
  gridRowIdentitiesEqual,
} from "@cartulary/grid-adapter";
import { type RefObject, useRef } from "react";
import {
  returnWorkbookGridFocus,
  workbookGridCellOf,
} from "../continuity/returnWorkbookGridFocus";

/**
 * A declared invoker: the cell an inspector is invoked from, or the cell that
 * the invoking control stands in.
 */
export type WorkbookInspectorInvocation = {
  readonly cell: GridCellAnchor | null;
  /**
   * A control in that cell which its owner can find again. The grid may draw
   * the control anew at any time, so it is read at the return and never held.
   */
  readonly control?: () => HTMLElement | null | undefined;
};

export type WorkbookInspectorReturn = {
  /**
   * An invocation: the inspector opens, or takes a subject from outside
   * itself. Without an argument the invoker is what holds keyboard focus. An
   * invoker that is gone by the close, such as a menu item, is declared.
   */
  readonly invoked: (from?: WorkbookInspectorInvocation) => void;
  /** The inspector's region opened. */
  readonly opened: () => void;
  /**
   * The analyst dismissed the inspector with its key. The close that follows
   * returns focus to the invoker wherever focus is (Core 03 REQ-03-220).
   */
  readonly dismissed: () => void;
  /**
   * The inspector's region closed. Focus returns to the invoker when the
   * region took it along or the analyst dismissed it; `false` only forgets
   * the invoker.
   */
  readonly closed: (returnFocus?: boolean) => void;
};

type Invoker = {
  readonly cell: GridCellAnchor | null;
  /**
   * The control that takes focus back: one outside the grid, a row's command,
   * or a declared control that its owner finds again. A control inside a
   * field's cell stands for its cell.
   */
  readonly control: (() => HTMLElement | null | undefined) | null;
  /** The grid's active cell at the invocation. */
  readonly activeCell: GridCellAnchor | null;
  /** What held focus at a declaration; null for an invoker read from focus. */
  readonly declaredDuring: Element | null;
};

const inspectorSlot = '[data-workbook-slot="inspector"]';

/**
 * Owns where keyboard focus goes when an inspector closes: to the row or
 * control it was opened from (Core 03 REQ-03-220, Design §8.4).
 *
 * The invoker is recorded at each invocation and returned to once, at the
 * close. A control returns while it is drawn and usable. The grid keeps a
 * row's command drawn while it holds focus, so the command is such a control;
 * once the grid has drawn it anew, its row's cell takes its place. A control
 * inside a field's cell is declared by an owner that can find it again, or
 * stands for its cell. Every other return goes through the grid, to the cell
 * and down the grid's ladder (Design §8.5), and the grid's scroll position
 * stays as it is. Unless the analyst dismissed the inspector with its key,
 * focus that is already somewhere else is left there.
 */
export function useWorkbookInspectorReturn({
  gridHandleRef,
  rowFollowsSelection = false,
  viewSchemaId,
}: {
  readonly gridHandleRef?: RefObject<GridHandle | null> | undefined;
  /**
   * The inspector's subject follows the grid's active cell. An active cell
   * that moved after the invocation is then the row the inspector was last
   * opened from.
   */
  readonly rowFollowsSelection?: boolean;
  readonly viewSchemaId: string;
}): WorkbookInspectorReturn {
  const options = useRef({ gridHandleRef, rowFollowsSelection, viewSchemaId });
  options.current = { gridHandleRef, rowFollowsSelection, viewSchemaId };
  const owner = useRef<WorkbookInspectorReturn | null>(null);
  owner.current ??= createWorkbookInspectorReturn(() => options.current);
  return owner.current;
}

function createWorkbookInspectorReturn(
  options: () => {
    readonly gridHandleRef?: RefObject<GridHandle | null> | undefined;
    readonly rowFollowsSelection: boolean;
    readonly viewSchemaId: string;
  },
): WorkbookInspectorReturn {
  let invoker: Invoker | null = null;
  let pending: AbortController | null = null;
  let dismissal = false;
  const grid = () => options().gridHandleRef?.current ?? null;

  const activeCell = () => grid()?.getActiveCell?.() ?? null;

  const fromFocus = (
    active: Element | null,
  ): Pick<Invoker, "cell" | "control"> => {
    const current = activeCell();
    if (!(active instanceof HTMLElement) || active === document.body)
      return { cell: current, control: null };
    if (!grid()?.getScrollElement()?.contains(active))
      return { cell: current, control: () => active };
    const { fieldKey, recordId } = workbookGridCellOf(active);
    if (!recordId) return { cell: current, control: null };
    // A row's command stands in a column that is no field. Once it is gone,
    // the return goes to the field the analyst was in.
    const presented =
      fieldKey != null &&
      (grid()?.presentation?.getSnapshot()?.fieldKeys.includes(fieldKey) ??
        false);
    return {
      cell: {
        fieldKey: (presented ? fieldKey : current?.fieldKey) ?? "",
        rowIdentity: { kind: "core_record", recordId },
        surface: { kind: "view_schema", viewSchemaId: options().viewSchemaId },
      },
      control: presented ? null : () => active,
    };
  };

  return {
    invoked(from) {
      // A dismissal covers the close that follows it and nothing later.
      dismissal = false;
      const active = document.activeElement;
      if (from) {
        invoker = {
          cell: from.cell,
          control: from.control ?? null,
          activeCell: activeCell(),
          declaredDuring: active,
        };
        return;
      }
      // A declaration made while focus was where it still is stands.
      if (invoker?.declaredDuring != null && invoker.declaredDuring === active)
        return;
      // Focus that moves inside the inspector does not invoke it.
      if (invoker && active?.closest(inspectorSlot)) return;
      invoker = {
        ...fromFocus(active),
        activeCell: activeCell(),
        declaredDuring: null,
      };
    },
    opened() {
      pending?.abort();
      pending = null;
      dismissal = false;
      invoker ??= {
        ...fromFocus(document.activeElement),
        activeCell: activeCell(),
        declaredDuring: null,
      };
    },
    dismissed() {
      dismissal = true;
    },
    closed(returnFocus = true) {
      const from = invoker;
      const dismissedByKey = dismissal;
      invoker = null;
      dismissal = false;
      pending?.abort();
      pending = null;
      if (!returnFocus) return;
      // The region took focus along when nothing holds it now. A dismissal
      // returns focus from wherever it is.
      const active = document.activeElement;
      if (!dismissedByKey && active !== null && active !== document.body)
        return;
      const handle = grid();
      const now = handle?.getActiveCell?.() ?? null;
      const moved =
        options().rowFollowsSelection &&
        now !== null &&
        !sameCell(now, from?.activeCell ?? null);
      const control = from?.control?.();
      // An active cell that moved replaces a row's command, not a control
      // outside the grid.
      if (
        usable(control) &&
        !(moved && handle?.getScrollElement()?.contains(control))
      ) {
        control.focus({ preventScroll: true });
        if (document.activeElement === control) return;
      }
      const controller = new AbortController();
      pending = controller;
      void returnWorkbookGridFocus({
        cell: moved ? now : (from?.cell ?? now),
        controller,
        grid: handle,
        preserveSelection: false,
      }).finally(() => {
        if (pending === controller) pending = null;
      });
    },
  };
}

function sameCell(a: GridCellAnchor, b: GridCellAnchor | null): boolean {
  return (
    b !== null &&
    a.fieldKey === b.fieldKey &&
    gridRowIdentitiesEqual(a.rowIdentity, b.rowIdentity)
  );
}

function usable(
  element: HTMLElement | null | undefined,
): element is HTMLElement {
  return (
    !!element?.isConnected &&
    element.closest("[inert], [hidden], [aria-hidden='true'], :disabled") ===
      null
  );
}
