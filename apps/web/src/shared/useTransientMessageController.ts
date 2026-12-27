import { cartularyDesignPresentation } from "@cartulary/ui-contracts";
import { type RefCallback, useCallback, useEffect, useRef } from "react";

/** What keeps a message's visible time from running (Design 10.7). */
type Hold = "pointer" | "focus" | "document-hidden" | "detached" | "action";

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
  // A message is not visible before its element is attached.
  const holds = new Set<Hold>(["detached"]);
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

/**
 * Ends a transient message after its visible, unheld time. The caller puts
 * the returned ref on the message's element: the message is counted while
 * that element is attached, and held while the pointer or the focus is in it.
 */
export function useTransientMessageController({
  actionAvailable,
  messageKey,
  onDismiss,
}: {
  readonly actionAvailable: boolean;
  readonly messageKey: string;
  readonly onDismiss: () => void;
}): RefCallback<HTMLElement> {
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

  // The hold first, so a message that still offers an action is never
  // counted before its hold is set.
  useEffect(() => {
    clock.setHold("action", actionAvailable);
    clock.show(messageKey, duration);
  }, [actionAvailable, clock, duration, messageKey]);

  useEffect(() => () => clock.stop(), [clock]);

  // The pointer's and the focus's holds follow the browser's own events on
  // the element. React makes its enter and leave out of `mouseover` and
  // `mouseout`, and gives neither when the element the pointer came from was
  // removed, because the browser then sends no `mouseout`.
  return useCallback(
    (element: HTMLElement | null) => {
      if (element === null) return;
      const pointerIn = () => clock.setHold("pointer", true);
      const pointerOut = () => clock.setHold("pointer", false);
      const focusIn = () => clock.setHold("focus", true);
      const focusOut = (event: FocusEvent) => {
        if (
          event.relatedTarget instanceof Node &&
          element.contains(event.relatedTarget)
        ) {
          return;
        }
        clock.setHold("focus", false);
      };
      element.addEventListener("mouseenter", pointerIn);
      element.addEventListener("mouseleave", pointerOut);
      element.addEventListener("focusin", focusIn);
      element.addEventListener("focusout", focusOut);
      clock.setHold("detached", false);
      return () => {
        element.removeEventListener("mouseenter", pointerIn);
        element.removeEventListener("mouseleave", pointerOut);
        element.removeEventListener("focusin", focusIn);
        element.removeEventListener("focusout", focusOut);
        // Detached first: lifting the other two must not start the count
        // of a message that is no longer shown.
        clock.setHold("detached", true);
        clock.setHold("pointer", false);
        clock.setHold("focus", false);
      };
    },
    [clock],
  );
}
