import type { CartularyControlTone } from "@cartulary/ui-contracts";
import type { ComponentProps, ReactNode } from "react";
import { Button, useHoldsFocus } from "./controls/controls";

/** A read of the next page that failed, as the owner states it. */
export type ListAppendFailure = {
  /** The retry's name. `Retry` when the owner gives none. */
  readonly label?: string | undefined;
  /** Reads the failed page again. */
  readonly retry: () => void;
  /** The owner's statement of the failure, in the owner's element. */
  readonly text: ReactNode;
};

/**
 * The command of a list that appends (Design §12.8): it reads the next page
 * under the rows already loaded.
 *
 * The command is drawn while a later page exists. While its page is read it
 * is pending: it keeps its name and its focus, and does nothing. After the
 * last page it is no longer drawn, unless it holds keyboard focus; then it
 * stays, unavailable, until focus departs. Rows that arrive never take
 * focus, so no list moves focus after an append.
 *
 * A read that failed is stated beside the command, and the same command
 * becomes its retry, so a failure never moves focus either. `disabled` is
 * the owner's other reason, such as another read of the same list.
 *
 * `box` gives the command a box of its own, drawn only with it. The other
 * properties reach the command.
 */
export function ListAppend({
  box,
  disabled = false,
  failure = null,
  label,
  more,
  onAppend,
  onBlur,
  onFocus,
  pending,
  tone = "secondary",
  ...command
}: Omit<ComponentProps<typeof Button>, "children" | "onClick" | "tone"> & {
  readonly box?: Pick<ComponentProps<"div">, "className" | "style"> | undefined;
  readonly failure?: ListAppendFailure | null | undefined;
  readonly label: ReactNode;
  /** Whether a later page exists. */
  readonly more: boolean;
  readonly onAppend: () => void;
  /** Whether the next page is being read. */
  readonly pending: boolean;
  readonly tone?: CartularyControlTone<"button"> | undefined;
}) {
  const [focused, focus] = useHoldsFocus<HTMLButtonElement>();
  if (!more && !pending && !failure && !focused) return null;
  const button = (
    <Button
      {...command}
      tone={tone}
      disabled={disabled || (!more && !failure)}
      pending={pending}
      onBlur={(event) => {
        focus.onBlur(event);
        onBlur?.(event);
      }}
      onClick={failure ? failure.retry : onAppend}
      onFocus={(event) => {
        focus.onFocus(event);
        onFocus?.(event);
      }}
    >
      {failure ? (failure.label ?? "Retry") : label}
    </Button>
  );
  return (
    <>
      {failure?.text}
      {box ? <div {...box}>{button}</div> : button}
    </>
  );
}
