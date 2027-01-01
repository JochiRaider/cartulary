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
    // indicator: this stylesheet names no field of its own. The one element
    // whose focus it draws is a popover's surface, which is no control.
    expect(networkFlowChromeCssText).not.toMatch(
      /network-flow-(?:control|input|select|choice)\b|(?<!\.network-flow-popover):focus-visible|:-webkit-autofill/u,
    );
    // One rule places every popover, from its own control (Design §13.1).
    expect(networkFlowChromeCssText.match(/position-anchor:/gu)).toHaveLength(
      1,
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
    // The Graph view's band is closed at every size: the same rules, under
    // no condition of size.
    const unconditional = networkFlowChromeCssText.replace(
      /@media[^{]*\{(?:[^{}]*\{[^{}]*\})*[^{}]*\}/gu,
      "",
    );
    expect(unconditional).not.toContain("@media");
    expect(unconditional).toMatch(
      /\.network-flow-query-band--closed > \.network-flow-query-fields:not\(\[data-open\]\) \{\s*display: none;/u,
    );
    expect(unconditional).toMatch(
      /\.network-flow-query-band--closed \.network-flow-query-command \{\s*display: inline-flex;/u,
    );
    expect(unconditional).not.toMatch(
      /\.network-flow-query-band--controls > \.network-flow-query-fields:not\(\[data-open\]\)/u,
    );
    // A command keeps its label on one line, but for the saved result
    // viewer's narrow list, where it wraps.
    expect(unconditional).toMatch(
      /\[data-ct-control="tab"\]\) \{\s*min-block-size: 32px;\s*white-space: nowrap;/u,
    );
    expect(unconditional).toMatch(
      /\.network-flow-saved-list \[data-ct-control="button"\] \{\s*white-space: normal;/u,
    );
  });
});
