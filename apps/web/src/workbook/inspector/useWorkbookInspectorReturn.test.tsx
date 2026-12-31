import type {
  GridCellAnchor,
  GridFocusResult,
  GridFocusTarget,
  GridHandle,
} from "@cartulary/grid-adapter";
import { renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useWorkbookInspectorReturn } from "./useWorkbookInspectorReturn";

const view = "cartulary.view.hosts.v1";
const cell = (recordId: string, fieldKey: string): GridCellAnchor => ({
  fieldKey,
  rowIdentity: { kind: "core_record", recordId },
  surface: { kind: "view_schema", viewSchemaId: view },
});

/** A grid of two rows and two fields, with a control in the second row. */
function grid(active: GridCellAnchor | null = null) {
  const scroll = document.createElement("div");
  scroll.tabIndex = -1;
  scroll.innerHTML = ["row-1", "row-2"]
    .map(
      (row) =>
        `<div data-grid-record-id="${row}">${["name", "note"]
          .map(
            (field) =>
              `<div role="gridcell" tabindex="-1"><span data-grid-field-key="${field}"></span></div>`,
          )
          .join("")}<div role="gridcell"><button>Inspect</button></div></div>`,
    )
    .join("");
  document.body.append(scroll);
  const state = {
    active,
    fieldKeys: ["name", "note"],
    rows: ["row-1", "row-2"],
  };
  const requestFocus = vi.fn(
    async (_target: GridFocusTarget, _options?: object) =>
      "focused" as GridFocusResult,
  );
  const handle = {
    getActiveCell: () => state.active,
    getScrollElement: () => scroll,
    presentation: {
      getSnapshot: () => ({
        fieldKeys: state.fieldKeys,
        revision: 1,
        rowIdentities: state.rows.map((recordId) => ({
          kind: "core_record" as const,
          recordId,
        })),
        surface: { kind: "view_schema" as const, viewSchemaId: view },
      }),
      subscribe: () => () => {},
    },
    requestFocus,
  } as unknown as GridHandle;
  const gridCell = (row: number, field: number) =>
    scroll.children[row]?.children[field] as HTMLElement;
  return { gridCell, handle, requestFocus, scroll, state };
}

function owner(handle: GridHandle | null, rowFollowsSelection = false) {
  return renderHook(() =>
    useWorkbookInspectorReturn({
      gridHandleRef: { current: handle },
      rowFollowsSelection,
      viewSchemaId: view,
    }),
  ).result.current;
}

/** The inspector's region closes and takes the focus it held along. */
function closeHoldingFocus(focusReturn: { closed: () => void }) {
  if (document.activeElement instanceof HTMLElement)
    document.activeElement.blur();
  focusReturn.closed();
}

const returnOptions = {
  preserveSelection: false,
  preserveViewport: true,
  signal: expect.any(AbortSignal),
};

afterEach(() => {
  document.body.replaceChildren();
});

describe("useWorkbookInspectorReturn", () => {
  it("returns focus to the control or cell that held it at the opening", () => {
    const { gridCell, handle, requestFocus } = grid(cell("row-1", "name"));
    const control = document.createElement("button");
    document.body.append(control);
    const focusReturn = owner(handle);

    // A control outside the grid takes focus itself.
    control.focus();
    focusReturn.opened();
    closeHoldingFocus(focusReturn);
    expect(document.activeElement).toBe(control);
    expect(requestFocus).not.toHaveBeenCalled();

    // A cell returns through the grid, which leaves its scroll where it is.
    gridCell(1, 1).focus();
    focusReturn.opened();
    closeHoldingFocus(focusReturn);
    expect(requestFocus).toHaveBeenCalledExactlyOnceWith(
      { kind: "cell", anchor: cell("row-2", "note") },
      returnOptions,
    );

    // A row's command takes focus itself while the grid draws it. Once the
    // grid has drawn it anew its row takes focus: the command's column is no
    // field, so the return goes to the field the analyst was in.
    requestFocus.mockClear();
    const command = gridCell(1, 2).querySelector("button");
    command?.focus();
    focusReturn.opened();
    closeHoldingFocus(focusReturn);
    expect(document.activeElement).toBe(command);
    expect(requestFocus).not.toHaveBeenCalled();
    focusReturn.opened();
    command?.replaceWith(document.createElement("button"));
    closeHoldingFocus(focusReturn);
    expect(requestFocus).toHaveBeenCalledExactlyOnceWith(
      { kind: "cell", anchor: cell("row-2", "name") },
      returnOptions,
    );

    // A control inside a field's cell stands for that cell.
    requestFocus.mockClear();
    const inField = document.createElement("button");
    gridCell(1, 1).querySelector("span")?.append(inField);
    inField.focus();
    focusReturn.opened();
    closeHoldingFocus(focusReturn);
    expect(document.activeElement).not.toBe(inField);
    expect(requestFocus).toHaveBeenCalledExactlyOnceWith(
      { kind: "cell", anchor: cell("row-2", "note") },
      returnOptions,
    );

    // A grid control that its owner declares is found again at the return,
    // as the grid draws it then; once it is gone, its cell takes focus.
    requestFocus.mockClear();
    let drawn: HTMLElement | null = null;
    focusReturn.invoked({
      cell: cell("row-2", "note"),
      control: () => drawn,
    });
    focusReturn.opened();
    drawn = gridCell(1, 2).querySelector("button");
    closeHoldingFocus(focusReturn);
    expect(document.activeElement).toBe(drawn);
    expect(requestFocus).not.toHaveBeenCalled();
    focusReturn.invoked({
      cell: cell("row-2", "note"),
      control: () => null,
    });
    focusReturn.opened();
    closeHoldingFocus(focusReturn);
    expect(requestFocus).toHaveBeenCalledExactlyOnceWith(
      { kind: "cell", anchor: cell("row-2", "note") },
      returnOptions,
    );
  });

  it("goes down the ladder when the invoker is gone", () => {
    const { handle, requestFocus, state } = grid();
    const focusReturn = owner(handle);
    const closedFrom = (anchor: GridCellAnchor) => {
      requestFocus.mockClear();
      focusReturn.invoked({ cell: anchor });
      focusReturn.opened();
      closeHoldingFocus(focusReturn);
      return requestFocus.mock.calls.map(([target]) => target);
    };

    expect(closedFrom(cell("row-2", "note"))).toEqual([
      { kind: "cell", anchor: cell("row-2", "note") },
    ]);
    // The field left the view: the row's first presented field.
    state.fieldKeys = ["name"];
    expect(closedFrom(cell("row-2", "note"))).toEqual([
      { kind: "cell", anchor: cell("row-2", "name") },
    ]);
    // The row left: the grid itself.
    state.rows = ["row-1"];
    expect(closedFrom(cell("row-2", "note"))).toEqual([{ kind: "root" }]);
  });

  it("keeps a declaration, follows the active row where the inspector does, and yields to the analyst", () => {
    const { gridCell, handle, requestFocus, state } = grid(
      cell("row-1", "name"),
    );
    const menuItem = document.createElement("button");
    const elsewhere = document.createElement("button");
    document.body.append(menuItem, elsewhere);

    // A menu item is gone by the close, so its menu declares the cell. The
    // opening that follows does not replace the declaration.
    const focusReturn = owner(handle);
    menuItem.focus();
    focusReturn.invoked({ cell: cell("row-2", "note") });
    focusReturn.invoked();
    menuItem.remove();
    focusReturn.opened();
    closeHoldingFocus(focusReturn);
    expect(requestFocus).toHaveBeenCalledExactlyOnceWith(
      { kind: "cell", anchor: cell("row-2", "note") },
      returnOptions,
    );

    // Focus that is live elsewhere at the close stays there.
    requestFocus.mockClear();
    focusReturn.invoked({ cell: cell("row-2", "note") });
    focusReturn.opened();
    elsewhere.focus();
    focusReturn.closed();
    expect(document.activeElement).toBe(elsewhere);
    expect(requestFocus).not.toHaveBeenCalled();

    // The inspector's key is a dismissal: its close returns focus from
    // wherever the key was pressed. The dismissal covers one close only.
    focusReturn.invoked({ cell: cell("row-2", "note") });
    focusReturn.opened();
    elsewhere.focus();
    focusReturn.dismissed();
    focusReturn.closed();
    expect(requestFocus).toHaveBeenCalledExactlyOnceWith(
      { kind: "cell", anchor: cell("row-2", "note") },
      returnOptions,
    );
    requestFocus.mockClear();
    focusReturn.invoked({ cell: cell("row-2", "note") });
    focusReturn.opened();
    elsewhere.focus();
    focusReturn.closed();
    expect(requestFocus).not.toHaveBeenCalled();
    // Nor does it outlive an invocation, should its close not come about.
    focusReturn.invoked({ cell: cell("row-2", "note") });
    focusReturn.opened();
    focusReturn.dismissed();
    focusReturn.invoked({ cell: cell("row-2", "name") });
    elsewhere.focus();
    focusReturn.closed();
    expect(requestFocus).not.toHaveBeenCalled();

    // A close that another panel coordinated only forgets the invoker.
    focusReturn.invoked({ cell: cell("row-2", "note") });
    focusReturn.opened();
    elsewhere.blur();
    focusReturn.closed(false);
    expect(requestFocus).not.toHaveBeenCalled();

    // Where the inspector follows the active cell, a row's command pressed
    // while a cell on another row is active is still what it was opened
    // from, also when it is pressed while the inspector is open.
    const following = owner(handle, true);
    const closedAfter = (act: () => void) => {
      requestFocus.mockClear();
      act();
      closeHoldingFocus(following);
      return requestFocus.mock.calls.map(([target]) => target);
    };
    const command = (row: number) => gridCell(row, 2).querySelector("button");
    expect(
      closedAfter(() => {
        command(1)?.focus();
        following.opened();
        command(0)?.focus();
        following.invoked();
        command(1)?.focus();
        following.invoked();
      }),
    ).toEqual([]);
    expect(document.activeElement).toBe(command(1));
    // An active cell that moved after the invocation is the row the
    // inspector was last opened from, also while the command is still drawn.
    expect(
      closedAfter(() => {
        command(1)?.focus();
        following.opened();
        state.active = cell("row-1", "note");
      }),
    ).toEqual([{ kind: "cell", anchor: cell("row-1", "note") }]);
  });
});
