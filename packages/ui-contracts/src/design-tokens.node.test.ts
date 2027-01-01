import { describe, expect, it } from "vitest";
import {
  cartularyDefaultThemeId,
  cartularyDesignThemeCssText,
  cartularyDesignTokenReference,
  cartularyDesignTokenVars,
  cartularyThemeColorSchemes,
  cartularyTypeRoleCssText,
  cartularyTypeRoleStyle,
} from ".";

describe("Cartulary design token exports", () => {
  it("exposes the adopted default theme as generated presentation tokens", () => {
    expect(cartularyDefaultThemeId).toBe("dark_graphite");
    expect(cartularyDesignTokenVars["--ct-colors-accent"]).toBe("#FACC15");
    expect(cartularyDesignTokenVars["--ct-border-hairline"]).toBe(
      "1px solid #2B313C",
    );
    expect(cartularyDesignTokenVars["--ct-component-inspector-padding"]).toBe(
      "16px",
    );
    expect(cartularyDesignTokenVars["--ct-density-compact-rowHeight"]).toBe(
      "24px",
    );
    expect(cartularyDesignTokenVars["--ct-density-compact-cellPadding"]).toBe(
      "2px 5px",
    );
    expect(cartularyDesignTokenVars["--ct-density-compact-fontSize"]).toBe(
      "12px",
    );
    expect(cartularyDesignTokenVars["--ct-density-compact-lineHeight"]).toBe(
      "1.2",
    );
    expect(cartularyDesignTokenVars["--ct-density-default-rowHeight"]).toBe(
      "32px",
    );
    expect(cartularyDesignTokenVars["--ct-density-default-fontSize"]).toBe(
      "13px",
    );
    expect(cartularyDesignTokenVars["--ct-density-comfortable-rowHeight"]).toBe(
      "40px",
    );
    expect(cartularyDesignTokenVars["--ct-density-comfortable-fontSize"]).toBe(
      "14px",
    );
  });

  it("renders CSS variables without unresolved object values", () => {
    expect(cartularyDesignThemeCssText).toContain(
      '[data-cartulary-theme="dark_graphite"]',
    );
    expect(cartularyDesignThemeCssText).toContain(
      "--ct-component-button-primary-backgroundColor: #FACC15;",
    );
    expect(cartularyDesignThemeCssText).not.toContain("[object Object]");
    // The theme sets its colour scheme and the native accent where it sets
    // its variables: on the root and on a subtree that names the theme.
    expect(cartularyThemeColorSchemes).toEqual({ dark_graphite: "dark" });
    expect(cartularyDesignThemeCssText).toContain(
      ':root,\n[data-cartulary-theme="dark_graphite"] {\n  color-scheme: dark;\n  accent-color: var(--ct-colors-accent);\n}',
    );
    expect(cartularyDesignThemeCssText.match(/color-scheme/gu)).toHaveLength(1);
  });

  it("builds typed references to authored design-token variables", () => {
    // A text role is five members, the same in a style object and in a rule.
    expect(cartularyTypeRoleStyle("compact-metadata")).toEqual({
      fontFamily: "var(--ct-typography-compact-metadata-fontFamily)",
      fontSize: "var(--ct-typography-compact-metadata-fontSize)",
      fontWeight: "var(--ct-typography-compact-metadata-fontWeight)",
      lineHeight: "var(--ct-typography-compact-metadata-lineHeight)",
      letterSpacing: "var(--ct-typography-compact-metadata-letterSpacing)",
    });
    expect(cartularyTypeRoleCssText("mono")).toBe(
      [
        "  font-family: var(--ct-typography-mono-fontFamily);",
        "  font-size: var(--ct-typography-mono-fontSize);",
        "  font-weight: var(--ct-typography-mono-fontWeight);",
        "  line-height: var(--ct-typography-mono-lineHeight);",
        "  letter-spacing: var(--ct-typography-mono-letterSpacing);",
      ].join("\n"),
    );
    expect(cartularyDesignTokenReference("--ct-colors-ink")).toBe(
      "var(--ct-colors-ink)",
    );
    expect(
      cartularyDesignTokenReference(
        "--ct-component-text-input-backgroundColor",
      ),
    ).toBe("var(--ct-component-text-input-backgroundColor)");
  });

  it("exposes explicit font role tokens without changing the default UI or mono stacks", () => {
    expect(cartularyDesignTokenVars["--ct-typography-ui-fontFamily"]).toMatch(
      /^Inter,/u,
    );
    expect(cartularyDesignTokenVars["--ct-typography-grid-fontFamily"]).toMatch(
      /^Inter,/u,
    );
    expect(
      cartularyDesignTokenVars["--ct-typography-grid-cell-fontFamily"],
    ).toMatch(/^Inter,/u);
    expect(cartularyDesignTokenVars["--ct-typography-mono-fontFamily"]).toMatch(
      /^JetBrains Mono,/u,
    );
    expect(
      cartularyDesignTokenVars["--ct-typography-ui-fontFamily"],
    ).not.toContain("Geist");
    expect(
      cartularyDesignTokenVars["--ct-typography-mono-fontFamily"],
    ).not.toContain("Geist Mono");
    expect(
      cartularyDesignTokenVars["--ct-typography-alternate-ui-fontFamily"],
    ).toMatch(/^Geist,/u);
    expect(
      cartularyDesignTokenVars["--ct-typography-alternate-mono-fontFamily"],
    ).toMatch(/^Geist Mono,/u);
    expect(
      cartularyDesignTokenVars["--ct-typography-report-narrative-fontFamily"],
    ).toMatch(/^Source Serif 4,/u);
    expect(
      cartularyDesignTokenVars["--ct-typography-accessible-reading-fontFamily"],
    ).toMatch(/^Atkinson Hyperlegible,/u);
    expect(
      cartularyDesignTokenVars["--ct-typography-compact-metadata-fontFamily"],
    ).toMatch(/^IBM Plex Sans Condensed,/u);
  });
});
