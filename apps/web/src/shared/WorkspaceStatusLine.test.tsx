import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  type WorkspaceStatusItem,
  WorkspaceStatusLine,
} from "./WorkspaceStatusLine";

// A workspace that keeps one confirmation until the line's clock ends it.
function Workspace({ error = null }: { readonly error?: string | null }) {
  const [notice, setNotice] = useState<string | null>("Table was deleted.");
  const items: WorkspaceStatusItem[] = [{ kind: "state", text: "0 tables" }];
  if (notice !== null)
    items.push({
      kind: "confirmation",
      text: notice,
      onDismiss: () => setNotice(null),
    });
  items.push({ kind: "state", text: "ready" });
  if (error !== null) items.push({ kind: "error", text: error });
  return <WorkspaceStatusLine status={{ items, testId: "line" }} />;
}

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("WorkspaceStatusLine", () => {
  it("joins states and confirmations in one polite line and sets an error apart as an alert", () => {
    const { container } = render(<Workspace error="The read failed." />);
    const line = screen.getByTestId("line");
    expect(line.textContent).toBe("0 tables · Table was deleted. · ready");
    expect(line.getAttribute("role")).toBe("status");
    expect(line.getAttribute("aria-live")).toBe("polite");
    expect(line.getAttribute("aria-atomic")).toBe("true");
    const alert = screen.getByRole("alert");
    expect(alert.textContent).toBe("Error: The read failed.");
    expect(line.contains(alert)).toBe(false);
    expect(container.textContent).toBe(
      "0 tables · Table was deleted. · ready · Error: The read failed.",
    );
  });

  it("shows an error alone without a separator and keeps the polite line present", () => {
    const { container } = render(
      <WorkspaceStatusLine
        status={{ items: [{ kind: "error", text: "Unavailable." }] }}
      />,
    );
    expect(container.textContent).toBe("Error: Unavailable.");
    expect(screen.getByRole("status").textContent).toBe("");
  });

  it("ends a confirmation after its visible unpaused time, holds it under the pointer and never ends a state or an error", () => {
    vi.useFakeTimers();
    render(<Workspace error="The read failed." />);
    const line = screen.getByTestId("line");
    act(() => vi.advanceTimersByTime(3000));
    fireEvent.mouseEnter(screen.getByText("Table was deleted."));
    act(() => vi.advanceTimersByTime(60_000));
    expect(line.textContent).toBe("0 tables · Table was deleted. · ready");
    fireEvent.mouseLeave(screen.getByText("Table was deleted."));
    act(() => vi.advanceTimersByTime(1999));
    expect(line.textContent).toBe("0 tables · Table was deleted. · ready");
    act(() => vi.advanceTimersByTime(1));
    expect(line.textContent).toBe("0 tables · ready");
    act(() => vi.advanceTimersByTime(60_000));
    expect(line.textContent).toBe("0 tables · ready");
    expect(screen.getByRole("alert").textContent).toBe(
      "Error: The read failed.",
    );
  });
});
