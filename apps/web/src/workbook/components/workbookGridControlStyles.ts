import type { CSSProperties } from "react";
import type { ControlLayoutStyle } from "../../shared/controls/controls";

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

// A field of a bar is at least this wide. The control layer paints it.
export const inputStyle = {
  minInlineSize: "12rem",
} satisfies ControlLayoutStyle;

export const selectStyle = {
  minInlineSize: "9rem",
} satisfies ControlLayoutStyle;

// Layout only: a field under its name. The control layer types both.
export const stackedFieldStyle = {
  display: "grid",
  gap: "0.3rem",
} satisfies CSSProperties;

// A line of plain text over what it names, in the muted ink.
export const stackedLabelStyle = {
  ...stackedFieldStyle,
  color: "var(--ct-colors-ink-muted)",
  fontSize: "0.82rem",
} satisfies CSSProperties;

// The frame of every overlay of the view bar. Its border and padding lie
// inside the width that the token names as the most an overlay takes.
export const menuStyle = {
  boxSizing: "border-box" as const,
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
