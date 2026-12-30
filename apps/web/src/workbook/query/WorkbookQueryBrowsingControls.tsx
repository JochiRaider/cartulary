import { type CSSProperties, useEffect, useId, useState } from "react";
import { Button, FieldGroup } from "../../shared/controls/controls";
import { ListAppend } from "../../shared/ListAppend";
import { workbookTypography } from "../components/workbookFormStyles";
import type {
  WorkbookBrowseAction,
  WorkbookQueryBrowser,
} from "./WorkbookQueryBrowser";
import { useWorkbookQueryPresentation } from "./WorkbookQueryBrowsingContext";

type FooterAction = WorkbookBrowseAction | "revert";
type FocusedAction = {
  readonly action: FooterAction;
  readonly browser: WorkbookQueryBrowser;
  readonly focusEpoch: number;
  readonly viewSchemaId: string;
};

/** Explicit navigation within the workbook's owned work area. */
export function WorkbookQueryBrowsingControls({
  viewSchemaId,
}: {
  readonly viewSchemaId: string;
}) {
  const [focusedAction, setFocusedAction] = useState<FocusedAction | null>(
    null,
  );
  useEffect(
    () =>
      setFocusedAction((current) =>
        current?.viewSchemaId === viewSchemaId ? current : null,
      ),
    [viewSchemaId],
  );
  const statusId = useId();
  const registry = useWorkbookQueryPresentation();
  const browser = registry.find(viewSchemaId);
  if (!browser) return null;
  const state = browser.getSnapshot();
  const pending = state.pending !== null;
  const status = workbookBrowsingStatus({
    rows: state.accepted ? state.accepted.rows.length : null,
    canLoadMore: state.canLoadMore,
    hasMore: state.accepted?.paging.hasMore ?? false,
    pending:
      state.pending === null
        ? null
        : state.pendingAction === "retry"
          ? "retry"
          : state.pending === "restart"
            ? "refresh"
            : state.pendingAction === "more"
              ? "more"
              : state.pendingAction === "earlier"
                ? "earlier"
                : "load",
  });
  const unapplied =
    state.requested !== null && browser.hasUnapplied(state.requested);
  const focused = (action: FooterAction) =>
    focusedAction?.action === action &&
    focusedAction.browser === browser &&
    focusedAction.focusEpoch === state.focusEpoch &&
    focusedAction.viewSchemaId === viewSchemaId;
  const onFocus = (action: FooterAction) =>
    setFocusedAction({
      action,
      browser,
      focusEpoch: state.focusEpoch,
      viewSchemaId,
    });
  const onBlur = (action: FooterAction) =>
    setFocusedAction((current) =>
      current?.action === action ? null : current,
    );
  const activate = (action: WorkbookBrowseAction) => {
    void registry.activate(viewSchemaId, action);
  };
  const button = (
    label: string,
    action: WorkbookBrowseAction,
    unavailable = false,
  ) => (
    <Button
      tone="quiet"
      data-grid-editor-external-action="true"
      onFocus={() => onFocus(action)}
      onBlur={() => onBlur(action)}
      pending={state.pendingAction === action}
      aria-describedby={state.pendingAction === action ? statusId : undefined}
      disabled={pending || unavailable}
      onPointerDown={() => {
        if (!pending && !unavailable) registry.prepareBrowse(viewSchemaId);
      }}
      onClick={() => {
        activate(action);
      }}
    >
      {label}
    </Button>
  );
  return (
    <FieldGroup aria-label="Workbook browsing" style={browsingGroupStyle}>
      <div style={browsingStripStyle}>
        {state.hasEarlier ||
        state.pendingAction === "earlier" ||
        focused("earlier")
          ? button("Earlier rows", "earlier", !state.hasEarlier || unapplied)
          : null}
        <ListAppend
          tone="quiet"
          data-grid-editor-external-action="true"
          label="Load more"
          more={state.canLoadMore}
          pending={state.pendingAction === "more"}
          aria-describedby={
            state.pendingAction === "more" ? statusId : undefined
          }
          disabled={pending || unapplied}
          onPointerDown={() => {
            if (!pending && state.canLoadMore && !unapplied)
              registry.prepareBrowse(viewSchemaId);
          }}
          onAppend={() => {
            activate("more");
          }}
        />
        {button("Refresh", "restart")}
        <span
          id={statusId}
          role="status"
          aria-live={pending || state.failure ? "off" : "polite"}
          aria-atomic="true"
          data-browsing-status=""
          data-browsing-rows={status.rows ?? undefined}
          data-browsing-continuation={status.continuation ?? undefined}
          data-browsing-pending={status.pending ?? undefined}
        >
          {status.text}
        </span>
        {state.failure ? (
          <span>
            {unapplied
              ? "Your filter, sort and group changes are not applied yet."
              : "The rows could not be loaded. Retry or refresh."}
          </span>
        ) : null}
        {state.failure || state.pendingAction === "retry" || focused("retry")
          ? button("Retry", "retry", state.failure === null)
          : null}
        {(state.failure && unapplied) || focused("revert") ? (
          <Button
            tone="quiet"
            data-grid-editor-external-action="true"
            disabled={pending || !state.failure || !unapplied}
            onFocus={() => onFocus("revert")}
            onBlur={() => onBlur("revert")}
            onClick={() => {
              registry.revert(viewSchemaId);
            }}
          >
            Revert
          </Button>
        ) : null}
        {!state.hasEarlier && state.earlierEvicted ? (
          <span>
            Earlier history limit reached. Refresh to return to the beginning.
          </span>
        ) : null}
      </div>
    </FieldGroup>
  );
}

type BrowsingPending = "retry" | "refresh" | "more" | "earlier" | "load";

/**
 * What the strip says about the rows in the grid. The sentence is for the
 * analyst; `rows`, `continuation` and `pending` are the same facts as
 * attributes of the status element, which is what tests read.
 */
export type WorkbookBrowsingStatus = {
  /** Rows in the grid, or null before any read was accepted. */
  readonly rows: number | null;
  /**
   * Whether rows beyond these exist, and how the analyst reaches them. Null
   * while a read is in flight, when the strip states the read instead.
   */
  readonly continuation: "more" | "refresh" | "end" | null;
  readonly pending: BrowsingPending | null;
  readonly text: string;
};

const pendingText: Record<BrowsingPending, string> = {
  retry: "Retrying…",
  refresh: "Refreshing rows…",
  more: "Loading more rows…",
  earlier: "Loading earlier rows…",
  load: "Loading rows…",
};

export function workbookBrowsingStatus(input: {
  readonly rows: number | null;
  readonly canLoadMore: boolean;
  readonly hasMore: boolean;
  readonly pending: BrowsingPending | null;
}): WorkbookBrowsingStatus {
  const { rows, pending } = input;
  const continuation =
    rows === null || pending !== null
      ? null
      : input.canLoadMore
        ? "more"
        : input.hasMore
          ? "refresh"
          : "end";
  const count = rows === 1 ? "1 row" : `${rows} rows`;
  const text =
    pending !== null
      ? `${rows === null ? "" : `${count} shown. `}${pendingText[pending]}`
      : continuation === null
        ? "No rows shown."
        : continuation === "more"
          ? `${count} shown. More available.`
          : continuation === "refresh"
            ? `${count} shown. Refresh to see the rest.`
            : `${count}.`;
  return { rows, continuation, pending, text };
}

// The group itself takes no part in the layout of its controls.
const browsingGroupStyle = {
  flex: "0 0 auto",
} satisfies CSSProperties;

// The controls sit in a plain box. As a flex container a `fieldset` is laid
// out through an inner box that the browser stretches to the minimum block
// size after some layouts and not after others, which gave this strip two
// content positions.
const browsingStripStyle = {
  ...workbookTypography("metadata"),
  boxSizing: "border-box",
  minBlockSize: "var(--ct-layout-queryFooterHeight)",
  display: "flex",
  alignItems: "center",
  gap: "var(--ct-spacing-xs)",
  flexWrap: "wrap",
  padding: "0 var(--ct-spacing-sm)",
  color: "var(--ct-colors-ink-muted)",
  background: "var(--ct-colors-surface-1)",
  borderTop: "var(--ct-border-hairline)",
} satisfies CSSProperties;
