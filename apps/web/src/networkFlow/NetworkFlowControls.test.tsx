import { render, screen } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it } from "vitest";

import { Select, TextField } from "../shared/controls/controls";
import {
  NetworkFlowChromeStyles,
  NetworkFlowField,
  networkFlowChromeCssText,
  networkFlowChromeRootClassName,
} from "./NetworkFlowControls";

describe("Network Flow control presentation seam", () => {
  it("forwards refs and preserves field and invalid semantics", () => {
    const inputRef = createRef<HTMLInputElement>();
    render(
      <div className={networkFlowChromeRootClassName}>
        <NetworkFlowField
          error="A display name is required."
          errorId="display-name-error"
          htmlFor="display-name"
          label="Display name"
        >
          <TextField
            aria-describedby="display-name-error"
            aria-invalid="true"
            id="display-name"
            ref={inputRef}
          />
        </NetworkFlowField>
        <Select aria-label="Profile">
          <option>Default</option>
        </Select>
      </div>,
    );

    expect(inputRef.current).toBe(screen.getByLabelText("Display name"));
    expect(
      screen.getByLabelText("Display name").getAttribute("aria-describedby"),
    ).toBe("display-name-error");
    expect(screen.getByRole("combobox", { name: "Profile" })).toBeTruthy();
  });

  it("ships scoped dialog and responsive rules and leaves a field's paint to the control layer", () => {
    // The theme owns the colour scheme and the native accent.
    expect(networkFlowChromeCssText).not.toMatch(/color-scheme|accent-color/u);
    render(<NetworkFlowChromeStyles />);
    expect(document.querySelector("style")?.textContent).toBe(
      networkFlowChromeCssText,
    );
    // The control layer paints a field in every state and draws its focus
    // indicator: this stylesheet names no field of its own.
    expect(networkFlowChromeCssText).not.toMatch(
      /network-flow-(?:control|input|select|choice)\b|:focus-visible|:-webkit-autofill/u,
    );
    expect(networkFlowChromeCssText).toContain(".network-flow-dialog");
    expect(networkFlowChromeCssText).toContain("@media (max-width: 768px)");
    // Design §13.1: below narrow width or base height the query controls
    // close to one row, and their fields show only while opened.
    expect(networkFlowChromeCssText).toContain(
      "@media (width < 1024px), (height < 720px)",
    );
    expect(networkFlowChromeCssText).toMatch(
      /\.network-flow-query-fields:not\(\[data-open\]\) \{\s*display: none;/u,
    );
    // Above those sizes the command that opens them is not offered.
    expect(networkFlowChromeCssText).toMatch(
      /\.network-flow-query-command \{[^}]*display: none;/u,
    );
  });
});
