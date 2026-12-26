import { cartularyDesignPresentation } from "@cartulary/ui-contracts";
import { type FocusEvent, type MouseEvent, useEffect, useRef } from "react";

export type TransientMessageController = {
  readonly onBlur: (event: FocusEvent<HTMLElement>) => void;
  readonly onFocus: () => void;
  readonly onMouseEnter: (event: MouseEvent<HTMLElement>) => void;
  readonly onMouseLeave: (event: MouseEvent<HTMLElement>) => void;
};

/** What keeps a message's visible time from running (Design 10.7). */
type Hold =
  | "pointer"
  | "focus"
  | "document-hidden"
  | "message-hidden"
  | "action";

type VisibleTimeClock = {
  /** Gives a message its whole time. A message already counted keeps its count. */
  readonly show: (message: string, duration: number) => void;
  /** Sets or lifts one hold. The count stands still while any hold is set. */
  readonly setHold: (hold: Hold, held: boolean) => void;
  /** Ends the count without elapsing. */
  readonly stop: () => void;
};

/**
 * Counts one message's visible, unheld time. A hold is applied where it is
 * set, in the caller's own task, so no time runs between an event and its
 * hold: a render later would let the time run out under a pointer that has
 * already arrived.
 */
function createVisibleTimeClock(onElapsed: () => void): VisibleTimeClock {
  const holds = new Set<Hold>();
  let message: string | null = null;
  let remaining: number | null = null;
  let timeout: number | null = null;
  let runningSince = 0;
  const halt = () => {
    if (timeout === null || remaining === null) return;
    window.clearTimeout(timeout);
    timeout = null;
    remaining = Math.max(0, remaining - (performance.now() - runningSince));
  };
  const run = () => {
    if (remaining === null || timeout !== null || holds.size > 0) return;
    runningSince = performance.now();
    timeout = window.setTimeout(() => {
      timeout = null;
      remaining = null;
      onElapsed();
    }, remaining);
  };
  return {
    show: (next, duration) => {
      if (next === message) return;
      halt();
      message = next;
      remaining = duration;
      run();
    },
    setHold: (hold, held) => {
      if (held) {
        holds.add(hold);
        halt();
      } else {
        holds.delete(hold);
        run();
      }
    },
    stop: () => {
      halt();
      message = null;
      remaining = null;
    },
  };
}

export function useTransientMessageController({
  actionAvailable,
  enabled,
  messageKey,
  onDismiss,
}: {
  readonly actionAvailable: boolean;
  readonly enabled: boolean;
  readonly messageKey: string;
  readonly onDismiss: () => void;
}): TransientMessageController {
  const duration =
    cartularyDesignPresentation.transientConfirmation.visibleUnpausedMs;
  const onDismissRef = useRef(onDismiss);
  onDismissRef.current = onDismiss;
  const clockRef = useRef<VisibleTimeClock | null>(null);
  clockRef.current ??= createVisibleTimeClock(() => onDismissRef.current());
  const clock = clockRef.current;

  useEffect(() => {
    const onVisibilityChange = () =>
      clock.setHold("document-hidden", document.hidden);
    onVisibilityChange();
    document.addEventListener("visibilitychange", onVisibilityChange);
    return () =>
      document.removeEventListener("visibilitychange", onVisibilityChange);
  }, [clock]);

  // Holds first, so a message that is hidden or still offers an action is
  // never counted before its hold is set.
  useEffect(() => {
    clock.setHold("message-hidden", !enabled);
    clock.setHold("action", actionAvailable);
    clock.show(messageKey, duration);
  }, [actionAvailable, clock, duration, enabled, messageKey]);

  useEffect(() => () => clock.stop(), [clock]);

  return {
    onBlur: (event) => {
      if (
        event.relatedTarget instanceof Node &&
        event.currentTarget.contains(event.relatedTarget)
      ) {
        return;
      }
      clock.setHold("focus", false);
    },
    onFocus: () => clock.setHold("focus", true),
    onMouseEnter: () => clock.setHold("pointer", true),
    onMouseLeave: () => clock.setHold("pointer", false),
  };
}
