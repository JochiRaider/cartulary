import type { GridCellAnchor, GridHandle } from "@cartulary/grid-adapter";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  type MouseEvent as ReactMouseEvent,
  type PointerEvent as ReactPointerEvent,
  type RefObject,
  useCallback,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { focusWorkbookShellFallback } from "../../components/workbookFocusFallback";
import {
  returnWorkbookGridFocus,
  workbookGridCellOf,
} from "../../continuity/returnWorkbookGridFocus";
import { timelineViewSchemaId } from "../../models/workbookSurfaceRegistry";
import type { TimelineRowContextMenuPosition } from "../models/timelineControllerPorts";
import type { WorkbookRow } from "../models/timelineRowModel";

type Invocation = {
  readonly anchor: GridCellAnchor & {
    readonly rowIdentity: {
      readonly kind: "core_record";
      readonly recordId: string;
    };
  };
  readonly position: TimelineRowContextMenuPosition;
  readonly scroll: { readonly top: number; readonly left: number };
  readonly scopeKey: string;
};

/** Timeline's row-action admission, independent of Inspector selection. */
export function useTimelineRowActionMenu({
  gridHandleRef,
  readable,
  rows,
  scopeKey,
}: {
  readonly gridHandleRef: RefObject<GridHandle | null>;
  readonly readable: boolean;
  readonly rows: readonly WorkbookRow[];
  readonly scopeKey: string;
}) {
  const [invocation, setInvocation] = useState<Invocation | null>(null);
  const menuRef = useRef<HTMLDivElement | null>(null);
  const menuOwnedFocus = useRef(false);
  const pendingFocus = useRef<{
    controller: AbortController;
    scopeKey: string;
  } | null>(null);
  const current = useRef({ readable, rows, scopeKey });
  current.current = { readable, rows, scopeKey };

  const ownsFocus = useCallback(
    () =>
      menuRef.current?.contains(document.activeElement) === true ||
      (menuOwnedFocus.current && document.activeElement === document.body),
    [],
  );
  const cancelFocus = useCallback(() => {
    pendingFocus.current?.controller.abort();
    pendingFocus.current = null;
  }, []);

  const restoreFocus = useCallback(
    async (source: Invocation | null) => {
      cancelFocus();
      const state = current.current;
      if (source && source.scopeKey !== state.scopeKey) return;
      const controller = new AbortController();
      pendingFocus.current = { controller, scopeKey: state.scopeKey };
      try {
        // A return to the invoking cell changes neither the analyst's range
        // nor the grid's scroll position.
        await returnWorkbookGridFocus({
          cell: source?.anchor ?? null,
          controller,
          grid: state.readable ? gridHandleRef.current : null,
          preserveSelection: true,
          rowAvailable: ({ rowIdentity }) =>
            rowIdentity.kind === "core_record" &&
            state.rows.some((row) => row.recordId === rowIdentity.recordId),
        });
      } finally {
        if (pendingFocus.current?.controller === controller)
          pendingFocus.current = null;
      }
    },
    [cancelFocus, gridHandleRef],
  );

  const close = useCallback(() => {
    menuOwnedFocus.current = false;
    setInvocation(null);
  }, []);
  const dismissToGrid = useCallback(() => {
    const restore = ownsFocus();
    close();
    if (restore) void restoreFocus(null);
  }, [close, ownsFocus, restoreFocus]);

  // Both event paths use this one admission decision. The work-area can also
  // contain Inspector controls and React portals; ancestry alone is insufficient.
  const admit = useCallback(
    (
      event:
        | ReactMouseEvent<HTMLDivElement>
        | ReactKeyboardEvent<HTMLDivElement>,
    ) => {
      if (
        event.defaultPrevented ||
        !current.current.readable ||
        !(event.target instanceof Element)
      )
        return null;
      if ("isComposing" in event.nativeEvent && event.nativeEvent.isComposing)
        return null;
      const target = event.target;
      if (
        target.closest(
          "input, textarea, select, button, a, summary, [contenteditable], [popover], [role='alertdialog'], [role='menuitem'], [role='menuitemcheckbox'], [role='menuitemradio'], [role='spinbutton'], [role='slider'], [role='switch'], [role='tab'], [role='button'], [role='checkbox'], [role='link'], [role='textbox'], [role='combobox'], [role='menu'], [role='dialog'], [role='listbox'], [role='option'], [data-grid-editor-interaction], [data-grid-editor-toolbar], [data-grid-prevent-cell-edit='true']",
        )
      )
        return null;
      const grid = gridHandleRef.current;
      if (!grid?.getScrollElement()?.contains(target)) return null;
      const { recordId, fieldKey } = workbookGridCellOf(target);
      const presented = grid.presentation?.getSnapshot();
      if (
        !recordId ||
        !fieldKey ||
        !presented?.fieldKeys.includes(fieldKey) ||
        !presented.rowIdentities.some(
          (row) => row.kind === "core_record" && row.recordId === recordId,
        ) ||
        !current.current.rows.some((row) => row.recordId === recordId)
      )
        return null;
      return {
        fieldKey,
        rowIdentity: { kind: "core_record" as const, recordId },
        surface: {
          kind: "view_schema" as const,
          viewSchemaId: timelineViewSchemaId,
        },
      };
    },
    [gridHandleRef],
  );
  const open = useCallback(
    (
      event:
        | ReactMouseEvent<HTMLDivElement>
        | ReactKeyboardEvent<HTMLDivElement>,
      position?: TimelineRowContextMenuPosition,
    ) => {
      const anchor = admit(event);
      if (!anchor) return;
      const rect = gridHandleRef.current?.getAnchorRect(anchor);
      if (!position && !rect) return;
      event.preventDefault();
      event.stopPropagation();
      cancelFocus();
      const scroll = gridHandleRef.current?.getScrollElement();
      setInvocation({
        anchor,
        scroll: { top: scroll?.scrollTop ?? 0, left: scroll?.scrollLeft ?? 0 },
        scopeKey: current.current.scopeKey,
        position: position ?? {
          x: (rect?.left ?? 0) + 12,
          y: (rect?.top ?? 0) + 12,
        },
      });
    },
    [admit, cancelFocus, gridHandleRef],
  );
  const handleTimelineGridPointerDown = useCallback(
    (event: ReactPointerEvent<HTMLDivElement>) => {
      // Borrow focus directly from authoring when contextmenu arrives. The
      // browser's intermediate cell focus would otherwise accept a departure.
      if (event.button === 2 && admit(event)) event.preventDefault();
    },
    [admit],
  );
  const handleTimelineGridContextMenu = useCallback(
    (event: ReactMouseEvent<HTMLDivElement>) => {
      open(event, { x: event.clientX, y: event.clientY });
    },
    [open],
  );
  const handleTimelineGridContextKeyDown = useCallback(
    (event: ReactKeyboardEvent<HTMLDivElement>) => {
      if (event.altKey || event.ctrlKey || event.metaKey) return;
      if (
        (event.key === "ContextMenu" && !event.shiftKey) ||
        (event.key === "F10" && event.shiftKey)
      )
        open(event);
    },
    [open],
  );

  const onRestoreFocus = useCallback(() => {
    if (invocation) void restoreFocus(invocation);
  }, [invocation, restoreFocus]);
  const onFocusChange = useCallback((owned: boolean) => {
    menuOwnedFocus.current = owned;
  }, []);
  const onExternalScroll = useCallback(
    (event: Event) => {
      const grid = gridHandleRef.current?.getScrollElement();
      // Only the grid and the containers around it move the invoking cell. A
      // grid editor, a native input's text offset and the Inspector body
      // keeping its reading position scroll without moving it.
      if (
        !grid ||
        !(event.target instanceof Node) ||
        !event.target.contains(grid)
      )
        return;
      // A cell can be revealed before contextmenu but deliver scroll afterward.
      if (
        invocation &&
        event.target === grid &&
        grid.scrollTop === invocation.scroll.top &&
        grid.scrollLeft === invocation.scroll.left
      )
        return;
      dismissToGrid();
    },
    [invocation, gridHandleRef, dismissToGrid],
  );

  useLayoutEffect(() => {
    if (
      pendingFocus.current &&
      (!readable || pendingFocus.current.scopeKey !== scopeKey)
    )
      cancelFocus();
  }, [scopeKey, readable, cancelFocus]);
  useLayoutEffect(() => {
    if (!invocation) return;
    const validate = () => {
      const presented = gridHandleRef.current?.presentation?.getSnapshot();
      if (
        !readable ||
        scopeKey !== invocation.scopeKey ||
        !rows.some(
          (row) => row.recordId === invocation.anchor.rowIdentity.recordId,
        ) ||
        !presented?.fieldKeys.includes(invocation.anchor.fieldKey) ||
        !presented.rowIdentities.some(
          (row) =>
            row.kind === "core_record" &&
            row.recordId === invocation.anchor.rowIdentity.recordId,
        )
      ) {
        cancelFocus();
        const restore = ownsFocus();
        close();
        // Dismissal without selection returns focus to the invoking cell, or
        // the grid when that cell is gone (design §8.4). The request is issued
        // under the current scope, so it is not an obsolete one.
        if (restore) void restoreFocus({ ...invocation, scopeKey });
      }
    };
    validate();
    return gridHandleRef.current?.presentation?.subscribe(validate);
  }, [
    invocation,
    rows,
    readable,
    scopeKey,
    gridHandleRef,
    cancelFocus,
    close,
    ownsFocus,
    restoreFocus,
  ]);
  useLayoutEffect(
    () => () => {
      cancelFocus();
      if (ownsFocus()) focusWorkbookShellFallback();
    },
    [cancelFocus, ownsFocus],
  );

  const row =
    invocation && readable && invocation.scopeKey === scopeKey
      ? (rows.find(
          (row) => row.recordId === invocation.anchor.rowIdentity.recordId,
        ) ?? null)
      : null;
  return {
    commands: {
      handleTimelineGridPointerDown,
      handleTimelineGridContextMenu,
      handleTimelineGridContextKeyDown,
    },
    menu:
      invocation === null
        ? null
        : {
            anchor: invocation.anchor,
            position: invocation.position,
            row,
            menuRef,
            onClose: close,
            onDismissToGrid: dismissToGrid,
            onExternalScroll,
            onRestoreFocus,
            onFocusChange,
          },
  };
}
