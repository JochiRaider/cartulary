import type { CSSProperties } from "react";

export const menuFrameStyle = {
  position: "relative" as const,
  display: "inline-flex",
};

export const fixedMenuFrameStyle = {
  ...menuFrameStyle,
  flex: "0 0 auto",
  minInlineSize: "max-content",
};

export const immutableControlLabelStyle = {
  flex: "0 0 auto",
  whiteSpace: "nowrap" as const,
};

export const inputStyle = {
  borderRadius: "var(--ct-component-text-input-rounded)",
  border: "var(--ct-component-text-input-border)",
  background: "var(--ct-component-text-input-backgroundColor)",
  padding: "0.35rem 0.5rem",
  font: "inherit",
  color: "var(--ct-component-text-input-textColor)",
  boxSizing: "border-box" as const,
  minInlineSize: "12rem",
  minBlockSize: "1.9rem",
};

export const selectStyle = {
  ...inputStyle,
  minInlineSize: "9rem",
};

export const stackedLabelStyle = {
  display: "grid",
  gap: "0.3rem",
  color: "var(--ct-colors-ink-muted)",
  fontSize: "0.82rem",
};

export const menuStyle = {
  color: "inherit",
  position: "absolute" as const,
  zIndex: 20,
  insetBlockStart: "calc(100% + 0.35rem)",
  insetInlineStart: 0,
  display: "grid",
  gap: "0.2rem",
  inlineSize: "min(var(--ct-layout-viewBarOverlayMaxInlineSize), 92vw)",
  maxBlockSize: "70dvh",
  overflowY: "auto" as const,
  border: "var(--ct-border-hairline)",
  borderRadius: "var(--ct-rounded-md)",
  background: "var(--ct-colors-surface-1)",
  boxShadow: "var(--ct-elevation-popover)",
  padding: "0.45rem",
};

export const queryListStyle = {
  display: "grid",
  gap: "0.25rem",
  borderBlockStart: "var(--ct-border-hairline)",
  paddingBlockStart: "0.45rem",
} satisfies CSSProperties;

// Layout only: a clear command does not shrink beside its field.
export const clearButtonStyle = {
  flex: "0 0 auto",
};
