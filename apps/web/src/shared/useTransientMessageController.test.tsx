import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useTransientMessageController } from "./useTransientMessageController";

function Harness({
  actionAvailable = false,
  onDismissed,
}: {
  actionAvailable?: boolean;
  onDismissed?: () => void;
}) {
  const [visible, setVisible] = useState(true);
  const message = useTransientMessageController({
    actionAvailable,
    messageKey: "confirmation-1",
    onDismiss: () => {
      onDismissed?.();
      setVisible(false);
    },
  });
  return (
    <section aria-label="Work area">
      {visible ? (
        <div ref={message} role="status" tabIndex={-1}>
          Saved.
          <button type="button">Target</button>
        </div>
      ) : null}
    </section>
  );
}

// A caller that keeps the controller while its message comes and goes.
function Deferred({ onDismissed }: { onDismissed: () => void }) {
  const [shown, setShown] = useState(false);
  const message = useTransientMessageController({
    actionAvailable: false,
    messageKey: "confirmation-1",
    onDismiss: onDismissed,
  });
  return (
    <section aria-label="Work area">
      <button type="button" onClick={() => setShown((value) => !value)}>
        Toggle
      </button>
      {shown ? (
        <p ref={message} role="status">
          Saved.
        </p>
      ) : null}
    </section>
  );
}

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("useTransientMessageController", () => {
  it("dismisses after 5,000ms of visible unpaused time", () => {
    vi.useFakeTimers();
    render(<Harness />);
    act(() => vi.advanceTimersByTime(4999));
    expect(screen.queryByRole("status")).not.toBeNull();
    act(() => vi.advanceTimersByTime(1));
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("pauses for pointer hover and keyboard focus and resumes the remainder", () => {
    vi.useFakeTimers();
    const dismissed = vi.fn();
    render(<Harness onDismissed={dismissed} />);
    const message = screen.getByRole("status");
    act(() => vi.advanceTimersByTime(2000));
    // A hold starts at the event itself, not at React's next render: time
    // that runs out in the same task leaves the message in place.
    message.dispatchEvent(new MouseEvent("mouseenter"));
    vi.advanceTimersByTime(5000);
    expect(dismissed).not.toHaveBeenCalled();
    act(() => vi.advanceTimersByTime(5000));
    expect(screen.queryByRole("status")).not.toBeNull();
    // A release resumes at the event too: the next second is counted whole.
    message.dispatchEvent(new MouseEvent("mouseleave"));
    vi.advanceTimersByTime(1000);
    act(() => vi.advanceTimersByTime(0));
    fireEvent.focus(screen.getByRole("button"));
    act(() => vi.advanceTimersByTime(5000));
    expect(screen.queryByRole("status")).not.toBeNull();
    fireEvent.blur(screen.getByRole("button"));
    act(() => vi.advanceTimersByTime(1999));
    expect(screen.queryByRole("status")).not.toBeNull();
    act(() => vi.advanceTimersByTime(1));
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("holds a message when the pointer arrives from a removed element", () => {
    vi.useFakeTimers();
    const dismissed = vi.fn();
    render(<Harness onDismissed={dismissed} />);
    const message = screen.getByRole("status");
    act(() => vi.advanceTimersByTime(2000));
    // What a browser sends when the element under the pointer was removed
    // before the pointer moved: no `mouseout`, a `mouseover` that names a
    // surviving ancestor as where the pointer came from, and `mouseenter`.
    message.dispatchEvent(
      new MouseEvent("mouseover", {
        bubbles: true,
        relatedTarget: screen.getByRole("region", { name: "Work area" }),
      }),
    );
    message.dispatchEvent(new MouseEvent("mouseenter"));
    act(() => vi.advanceTimersByTime(60_000));
    expect(dismissed).not.toHaveBeenCalled();
    expect(screen.queryByRole("status")).not.toBeNull();
    // The leave has the same order: no `mouseout` from the message.
    message.dispatchEvent(new MouseEvent("mouseleave"));
    act(() => vi.advanceTimersByTime(2999));
    expect(screen.queryByRole("status")).not.toBeNull();
    act(() => vi.advanceTimersByTime(1));
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("counts a message only while its element is attached", () => {
    vi.useFakeTimers();
    const dismissed = vi.fn();
    render(<Deferred onDismissed={dismissed} />);
    const toggle = screen.getByRole("button", { name: "Toggle" });
    // No element: nothing is shown, so nothing is counted.
    act(() => vi.advanceTimersByTime(60_000));
    expect(dismissed).not.toHaveBeenCalled();
    fireEvent.click(toggle);
    act(() => vi.advanceTimersByTime(2000));
    // The element leaves under the pointer. A browser sends it no leave.
    screen.getByRole("status").dispatchEvent(new MouseEvent("mouseenter"));
    fireEvent.click(toggle);
    act(() => vi.advanceTimersByTime(60_000));
    expect(dismissed).not.toHaveBeenCalled();
    // Shown again, it is not held by a pointer that was on the old element.
    fireEvent.click(toggle);
    act(() => vi.advanceTimersByTime(2999));
    expect(dismissed).not.toHaveBeenCalled();
    act(() => vi.advanceTimersByTime(1));
    expect(dismissed).toHaveBeenCalledTimes(1);
  });

  it("does not dismiss a message with a still-valid action", () => {
    vi.useFakeTimers();
    render(<Harness actionAvailable />);
    act(() => vi.advanceTimersByTime(10000));
    expect(screen.queryByRole("status")).not.toBeNull();
  });

  it("pauses while the document is hidden and resumes the exact remainder", () => {
    vi.useFakeTimers();
    const originalHidden = document.hidden;
    Object.defineProperty(document, "hidden", {
      configurable: true,
      value: false,
    });
    try {
      render(<Harness />);
      act(() => vi.advanceTimersByTime(2000));
      Object.defineProperty(document, "hidden", {
        configurable: true,
        value: true,
      });
      fireEvent(document, new Event("visibilitychange"));
      act(() => vi.advanceTimersByTime(5000));
      expect(screen.queryByRole("status")).not.toBeNull();
      Object.defineProperty(document, "hidden", {
        configurable: true,
        value: false,
      });
      fireEvent(document, new Event("visibilitychange"));
      act(() => vi.advanceTimersByTime(2999));
      expect(screen.queryByRole("status")).not.toBeNull();
      act(() => vi.advanceTimersByTime(1));
      expect(screen.queryByRole("status")).toBeNull();
    } finally {
      Object.defineProperty(document, "hidden", {
        configurable: true,
        value: originalHidden,
      });
    }
  });
});
