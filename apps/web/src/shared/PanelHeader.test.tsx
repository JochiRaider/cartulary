import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { createRef } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { PanelHeader } from "./PanelHeader";

afterEach(cleanup);

describe("panel header", () => {
  it("titles a panel and closes it by one icon button named for the panel", () => {
    const onClose = vi.fn();
    const closeRef = createRef<HTMLButtonElement>();
    render(
      <PanelHeader
        context="Controls"
        title="Incident summary"
        titleId="panel-title"
        closeLabel="Close incident controls"
        closeRef={closeRef}
        closeTestId="panel-close"
        onClose={onClose}
      />,
    );
    const title = screen.getByRole("heading", { level: 2 });
    expect(title.textContent).toBe("Incident summary");
    expect(title.id).toBe("panel-title");
    expect(screen.getByText("Controls")).toBeDefined();
    // One control closes the panel: icon-only, named and tipped by its label.
    const buttons = screen.getAllByRole("button");
    expect(buttons).toHaveLength(1);
    const close = screen.getByRole("button", {
      name: "Close incident controls",
    });
    expect(close).toBe(closeRef.current);
    expect(close.getAttribute("title")).toBe("Close incident controls");
    expect(close.getAttribute("data-testid")).toBe("panel-close");
    expect(close.textContent).toBe("");
    expect(close.querySelector("svg")).not.toBeNull();
    fireEvent.click(close);
    expect(onClose).toHaveBeenCalledOnce();
  });
});
