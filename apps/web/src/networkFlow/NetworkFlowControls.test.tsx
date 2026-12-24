import { render, screen } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it } from "vitest";

import {
  NetworkFlowChromeStyles,
  NetworkFlowField,
  NetworkFlowNumberInput,
  NetworkFlowSelect,
  NetworkFlowTextInput,
  networkFlowChromeCssText,
  networkFlowChromeRootClassName,
} from "./NetworkFlowControls";

describe("Network Flow control presentation seam", () => {
  it("forwards refs and preserves field, invalid, and numeric semantics", () => {
    const inputRef = createRef<HTMLInputElement>();
    render(
      <div className={networkFlowChromeRootClassName}>
        <NetworkFlowField
          error="A display name is required."
          errorId="display-name-error"
          htmlFor="display-name"
          label="Display name"
        >
          <NetworkFlowTextInput
            aria-describedby="display-name-error"
            aria-invalid="true"
            id="display-name"
            ref={inputRef}
          />
        </NetworkFlowField>
        <NetworkFlowNumberInput aria-label="Page size" />
        <NetworkFlowSelect aria-label="Profile">
          <option>Default</option>
        </NetworkFlowSelect>
      </div>,
    );

    expect(inputRef.current).toBe(screen.getByLabelText("Display name"));
    expect(
      screen.getByLabelText("Display name").getAttribute("aria-describedby"),
    ).toBe("display-name-error");
    expect((screen.getByLabelText("Page size") as HTMLInputElement).type).toBe(
      "number",
    );
    expect(screen.getByLabelText("Page size").getAttribute("inputmode")).toBe(
      "numeric",
    );
    expect(screen.getByRole("combobox", { name: "Profile" })).toBeTruthy();
  });

  it("ships scoped dark, focus, autofill, dialog, and responsive rules", () => {
    // The theme owns the colour scheme and the native accent.
    expect(networkFlowChromeCssText).not.toMatch(/color-scheme|accent-color/u);
    render(<NetworkFlowChromeStyles />);
    expect(document.querySelector("style")?.textContent).toBe(
      networkFlowChromeCssText,
    );
    expect(networkFlowChromeCssText).toContain(":focus-visible");
    expect(networkFlowChromeCssText).toContain(":-webkit-autofill");
    expect(networkFlowChromeCssText).toContain(".network-flow-dialog");
    expect(networkFlowChromeCssText).toContain("@media (max-width: 768px)");
  });
});
