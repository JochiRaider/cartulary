import type { CSSProperties } from "react";

export const visuallyHiddenStyle = {
  position: "absolute",
  inlineSize: 1,
  blockSize: 1,
  overflow: "hidden",
  clipPath: "inset(50%)",
} satisfies CSSProperties;

export const focusableCellStyle = {
  display: "block",
  alignContent: "center",
  boxSizing: "border-box",
  blockSize: "100%",
  minHeight: 0,
  minWidth: "100%",
  maxWidth: "100%",
  fontSize: "var(--cartulary-grid-font-size)",
  lineHeight: "var(--cartulary-grid-line-height)",
  outlineOffset: "2px",
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap",
} satisfies CSSProperties;

export function statusIconStyle(saveState: string): CSSProperties {
  return {
    display: "inline-block",
    inlineSize: "0.55rem",
    blockSize: "0.55rem",
    borderRadius: "var(--ct-rounded-pill)",
    background:
      saveState === "Conflict"
        ? "var(--ct-colors-semantic-conflict)"
        : saveState === "Syncing"
          ? "var(--ct-colors-semantic-caution)"
          : "var(--ct-colors-semantic-success)",
  };
}

export const statusStripStyle = {
  display: "flex",
  alignItems: "center",
  gap: "0.8rem",
  minWidth: 0,
  minBlockSize: "var(--ct-layout-statusStripHeight)",
  padding: "0 1rem",
  borderTop: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-1)",
  color: "var(--ct-colors-ink-muted)",
  fontSize: "0.82rem",
  overflow: "visible",
  position: "relative",
  zIndex: 10,
  boxSizing: "border-box",
} satisfies CSSProperties;

/**
 * What the strip's hairline leaves of its height. A control that fills the
 * strip is this high; one as high as the strip itself reaches out of it, and
 * focus there scrolls the work area.
 */
export const statusStripControlBlockSize =
  "calc(var(--ct-layout-statusStripHeight) - 1px)";

/** The strip's one height in every supported band (Design §7.1). */
export const statusStripFixedHeightStyle = {
  blockSize: "var(--ct-layout-statusStripHeight)",
} satisfies CSSProperties;

/**
 * Below the supported minimum the message takes a line of its own. The footer
 * navigation yields its room to the save status there as in every band.
 */
export const statusStripWrappingStyle = {
  flexWrap: "wrap",
  gap: "0 0.8rem",
} satisfies CSSProperties;

export const statusStripItemStyle = {
  display: "inline-flex",
  alignItems: "center",
  gap: "0.35rem",
  whiteSpace: "nowrap",
} satisfies CSSProperties;

const statusStripMutedItemStyle = {
  ...statusStripItemStyle,
  color: "var(--ct-colors-ink-subtle)",
} satisfies CSSProperties;

/**
 * The message gives up its room before the footer navigation loses any. The
 * factor is this large because a label cut by a tenth of a pixel already ends
 * in an ellipsis: the navigation's share must round to nothing.
 */
export const statusStripSecondaryItemStyle = {
  ...statusStripMutedItemStyle,
  display: "block",
  flex: "0 100000 min(34rem, 42vw)",
  minWidth: 0,
  maxWidth: "min(34rem, 42vw)",
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap",
} satisfies CSSProperties;

/** An item of the wrapping strip, whole on as many lines as it needs. */
export const statusStripWrappedItemStyle = {
  minWidth: 0,
  // A whole number of pixels, so the work area above ends on one too.
  lineHeight: "20px",
  color: "var(--ct-colors-ink-subtle)",
  overflowWrap: "anywhere",
} satisfies CSSProperties;

export const statusStripWrappedMessageStyle = {
  ...statusStripWrappedItemStyle,
  flex: "1 0 100%",
} satisfies CSSProperties;

export const statusStripPresenceStyle = {
  ...statusStripItemStyle,
  gap: "0.25rem",
} satisfies CSSProperties;

export const presenceAvatarStyle = {
  display: "inline-grid",
  placeItems: "center",
  width: "1.5rem",
  height: "1.5rem",
  borderRadius: "var(--ct-rounded-pill)",
  border: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-2)",
  color: "var(--ct-colors-semantic-presence-other)",
  fontSize: "0.72rem",
  fontWeight: 700,
} satisfies CSSProperties;

export const presenceOverflowStyle = {
  ...presenceAvatarStyle,
  width: "auto",
  minWidth: "1.5rem",
  paddingInline: "0.35rem",
} satisfies CSSProperties;

export const presenceEmptyStyle = {
  fontSize: "0.75rem",
  color: "var(--ct-colors-ink-muted)",
} satisfies CSSProperties;
