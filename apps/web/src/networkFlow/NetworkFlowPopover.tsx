import type {
  CartularyControlTone,
  StableTestId,
} from "@cartulary/ui-contracts";
import { type ReactNode, useEffect, useId, useRef } from "react";
import { DisclosureSummary } from "../shared/controls/controls";

/**
 * A list or an editor that one control opens over the view (Design §12.6 and
 * §13.1). The chrome's stylesheet places it from its control, so nothing
 * moves when it opens. Opening moves focus into it, and a press or focus that
 * goes elsewhere closes it, so an open popover always gets its own Escape.
 */
export function NetworkFlowPopover({
  children,
  control,
  testId,
  tone,
}: {
  readonly children: ReactNode;
  /** What the control says; it names the popover too. */
  readonly control: ReactNode;
  readonly testId: StableTestId;
  readonly tone: CartularyControlTone<"button">;
}) {
  const controlId = useId();
  const host = useRef<HTMLDetailsElement | null>(null);
  const command = useRef<HTMLElement | null>(null);
  const surface = useRef<HTMLElement | null>(null);
  useEffect(() => {
    const leave = ({ target }: Event) => {
      if (
        host.current?.open &&
        target instanceof Node &&
        !host.current.contains(target)
      )
        host.current.open = false;
    };
    document.addEventListener("pointerdown", leave, true);
    document.addEventListener("focusin", leave, true);
    return () => {
      document.removeEventListener("pointerdown", leave, true);
      document.removeEventListener("focusin", leave, true);
    };
  }, []);
  return (
    <details
      ref={host}
      className="network-flow-popover-host"
      data-testid={testId}
      onKeyDown={(event) => {
        if (
          event.key !== "Escape" ||
          event.defaultPrevented ||
          event.nativeEvent.isComposing ||
          !event.currentTarget.open
        )
          return;
        // Design §8.5: this layer alone, before the query controls about it.
        event.preventDefault();
        event.stopPropagation();
        event.currentTarget.open = false;
        command.current?.focus();
      }}
      onToggle={(event) => {
        // What opened it may have moved focus on, as a refused field does.
        if (
          event.currentTarget.open &&
          document.activeElement === command.current
        )
          surface.current?.focus({ preventScroll: true });
      }}
    >
      <DisclosureSummary id={controlId} ref={command} tone={tone}>
        {control}
      </DisclosureSummary>
      <section
        ref={surface}
        aria-labelledby={controlId}
        className="network-flow-popover"
        tabIndex={-1}
      >
        {children}
      </section>
    </details>
  );
}
