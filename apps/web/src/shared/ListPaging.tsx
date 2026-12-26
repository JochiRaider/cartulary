import type { CartularyControlTone } from "@cartulary/ui-contracts";
import {
  Children,
  type CSSProperties,
  type ReactNode,
  useLayoutEffect,
  useRef,
} from "react";
import { Button } from "./controls/controls";

/**
 * One paging command: whether it can be used now, and what it does. `busy`
 * marks the command whose own read is in flight (Design §12.2,
 * `button.loading`): it keeps its name and its focus, and does nothing.
 */
export type ListPagingCommand = {
  readonly available: boolean;
  readonly busy?: boolean | undefined;
  readonly go: () => void;
};

/**
 * The paging of a list read in pages (Design §12.8): Previous, the page
 * position and Next, drawn only while the result has a previous or a next
 * page. A result that fits one page draws none of the three.
 *
 * A drawn command with no page in its direction, or with a read in flight,
 * stays in place and is unavailable. It keeps focus, so a press never drops
 * focus. A list that only reads forward passes no `previous`.
 *
 * `children` are the list's own commands, such as Refresh. They do not depend
 * on paging and are drawn with or without it. With no paging and no command
 * the part renders nothing.
 *
 * The position is announced when it changes. When a command of the
 * navigation that held focus is no longer drawn, focus moves to the list
 * through `focusList`. That holds for the list's own commands too, such as a
 * Retry that leaves once its read succeeds, so no list keeps focus code for
 * a command that goes away.
 */
export function ListPaging({
  children,
  className,
  focusList,
  label,
  next,
  paged,
  position,
  previous,
  style,
  tone = "secondary",
}: {
  readonly children?: ReactNode;
  readonly className?: string | undefined;
  readonly focusList: () => void;
  /** The accessible name of the navigation. */
  readonly label: string;
  readonly next: ListPagingCommand;
  /** Whether the result has a previous or a next page. */
  readonly paged: boolean;
  readonly position: string;
  readonly previous?: ListPagingCommand | undefined;
  readonly style?: CSSProperties | undefined;
  readonly tone?: CartularyControlTone<"button"> | undefined;
}) {
  // The command of this navigation that holds focus, if any.
  const held = useRef<Element | null>(null);
  const focus = useRef(focusList);
  focus.current = focusList;
  useLayoutEffect(() => {
    const command = held.current;
    if (command === null || command.isConnected) return;
    held.current = null;
    if (
      document.activeElement === document.body ||
      document.activeElement === null
    )
      focus.current();
  });
  if (!paged && Children.toArray(children).length === 0) return null;
  return (
    <nav
      aria-label={label}
      className={className}
      style={style}
      // Focus that moves to another element is the user's move. A blur with no
      // new target is the command leaving the document or the window losing
      // focus, and neither ends the hold.
      onBlurCapture={(event) => {
        if (event.relatedTarget !== null) held.current = null;
      }}
      onFocusCapture={(event) => {
        held.current = event.target;
      }}
    >
      {paged ? (
        <>
          {previous ? (
            <PagingCommand command={previous} tone={tone}>
              Previous
            </PagingCommand>
          ) : null}
          <span aria-live="polite" aria-atomic="true">
            {position}
          </span>
          <PagingCommand command={next} tone={tone}>
            Next
          </PagingCommand>
        </>
      ) : null}
      {children}
    </nav>
  );
}

/**
 * The paging of a list whose page count is known, from its zero-based page:
 * `Page 2 of 5`, or `Vertices page 2 of 5` where two lists page side by side.
 */
export function indexPaging({
  go,
  name,
  page,
  pageCount,
}: {
  readonly go: (page: number) => void;
  readonly name?: string;
  readonly page: number;
  readonly pageCount: number;
}) {
  const place = `${page + 1} of ${pageCount}`;
  return {
    next: { available: page + 1 < pageCount, go: () => go(page + 1) },
    paged: pageCount > 1,
    position: name === undefined ? `Page ${place}` : `${name} page ${place}`,
    previous: { available: page > 0, go: () => go(page - 1) },
  };
}

function PagingCommand({
  children,
  command,
  tone,
}: {
  readonly children: string;
  readonly command: ListPagingCommand;
  readonly tone: CartularyControlTone<"button">;
}) {
  const inert = !command.available || command.busy === true;
  return (
    <Button
      tone={tone}
      aria-busy={command.busy === true || undefined}
      aria-disabled={inert}
      onClick={() => {
        if (!inert) command.go();
      }}
    >
      {children}
    </Button>
  );
}
