import { networkAnalysisTestId } from "@cartulary/ui-contracts";
import {
  cleanup,
  createEvent,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { NetworkFlowPopover } from "./NetworkFlowPopover";

afterEach(cleanup);

function renderPopovers() {
  const outerKeyDown = vi.fn();
  render(
    // biome-ignore lint/a11y/noStaticElementInteractions: stands for the query band, which closes its controls on Escape
    <div onKeyDown={(event) => outerKeyDown(event.key)}>
      <NetworkFlowPopover
        control="Columns"
        testId={networkAnalysisTestId("column-menu")}
        tone="secondary"
      >
        <button type="button">Inside</button>
      </NetworkFlowPopover>
      <button type="button">Outside</button>
      <p>Plain text</p>
    </div>,
  );
  const host = screen.getByTestId(networkAnalysisTestId("column-menu"));
  const command = host.querySelector("summary");
  if (!(host instanceof HTMLDetailsElement) || command === null)
    throw new Error("The popover has no disclosure");
  const open = async () => {
    command.focus();
    fireEvent.click(command);
    await waitFor(() =>
      expect(document.activeElement).toBe(
        screen.getByRole("region", { name: "Columns" }),
      ),
    );
    expect(host.open).toBe(true);
  };
  return { command, host, open, outerKeyDown };
}

describe("Network Flow popover", () => {
  it("takes focus when it opens, and on Escape closes alone and gives focus back to its control", async () => {
    const { command, host, open, outerKeyDown } = renderPopovers();
    await open();
    screen.getByRole("button", { name: "Inside" }).focus();
    expect(host.open).toBe(true);
    fireEvent.keyDown(screen.getByRole("button", { name: "Inside" }), {
      key: "Escape",
    });
    expect(host.open).toBe(false);
    expect(document.activeElement).toBe(command);
    expect(outerKeyDown).not.toHaveBeenCalled();
    // Closed, it leaves Escape to what it stands in, and any other key too.
    fireEvent.keyDown(command, { key: "Escape" });
    expect(outerKeyDown).toHaveBeenCalledExactlyOnceWith("Escape");
  });

  it("closes when a press or focus goes elsewhere, without taking focus from there", async () => {
    const { host, open } = renderPopovers();
    await open();
    fireEvent.pointerDown(screen.getByRole("button", { name: "Inside" }));
    expect(host.open).toBe(true);
    fireEvent.pointerDown(screen.getByText("Plain text"));
    expect(host.open).toBe(false);
    await open();
    const outside = screen.getByRole("button", { name: "Outside" });
    outside.focus();
    expect(host.open).toBe(false);
    expect(document.activeElement).toBe(outside);
  });

  it("keeps an Escape that an input method or a field inside it has used", async () => {
    const { host, open } = renderPopovers();
    await open();
    const inside = screen.getByRole("button", { name: "Inside" });
    fireEvent.keyDown(inside, { key: "Escape", isComposing: true });
    expect(host.open).toBe(true);
    const used = createEvent.keyDown(inside, { key: "Escape" });
    used.preventDefault();
    fireEvent(inside, used);
    expect(host.open).toBe(true);
  });
});
