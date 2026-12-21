export const panelStyle = {
  boxSizing: "border-box" as const,
  display: "grid",
  gridTemplateRows: "auto minmax(0, 1fr)",
  width: "100%",
  blockSize: "100%",
  minBlockSize: 0,
  margin: 0,
  padding: 0,
  borderRadius: 0,
  background: "var(--ct-colors-canvas)",
  boxShadow: "none",
  border: 0,
  overflow: "hidden",
};

export const shellTopBarStyle = {
  boxSizing: "border-box" as const,
  display: "flex",
  alignItems: "center",
  flexWrap: "nowrap" as const,
  gap: "0.55rem",
  inlineSize: "100%",
  maxInlineSize: "100%",
  blockSize: "var(--ct-layout-topBarHeight)",
  minBlockSize: "var(--ct-layout-topBarHeight)",
  minWidth: 0,
  padding: "0 0.75rem",
  borderBottom: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-1)",
  overflow: "visible",
};

export const shellTopBarControlsStyle = {
  display: "contents" as const,
};

// Only the local workbook controls scroll below the supported minimum width.
// Global account navigation has a separate, stable area in the top bar.
export const shellTopBarUnsupportedControlsStyle = {
  // Reserve the outline and its offset at both scroll edges. Native focus reveal
  // must have real scrollable space beyond the first and last control.
  boxSizing: "border-box" as const,
  paddingInline: "var(--ct-spacing-xs)",
  scrollPaddingInline: "var(--ct-spacing-xs)",
  display: "flex" as const,
  alignItems: "center",
  gap: "0.55rem",
  flex: "1 1 0",
  minInlineSize: 0,
  blockSize: "100%",
  overflowX: "auto" as const,
};

export const shellTopBarActionsStyle = {
  marginInlineStart: "auto",
  display: "flex",
  alignItems: "center",
  justifyContent: "flex-end",
  gap: "0.45rem",
  flex: "0 0 auto",
  minWidth: 0,
  order: 5,
};

export const shellTopBarValueStyle = {
  flex: "0 0 auto",
  maxInlineSize:
    "calc(100% - var(--ct-component-icon-inline-size) - 2 * var(--ct-spacing-xs))",
  minWidth: 0,
  margin: 0,
  fontWeight: 650,
  color: "var(--ct-colors-ink)",
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap" as const,
};

// The title adds no intrinsic width: it fills only space the identity already
// has, so a content-sized identity keeps its key and the title yields first.
export const shellIncidentTitleStyle = {
  flex: "1 1 0",
  inlineSize: 0,
  minWidth: 0,
  color: "var(--ct-colors-ink-muted)",
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap" as const,
};

export const shellIncidentIdentityStyle = {
  display: "flex",
  alignItems: "center",
  gap: "0.45rem",
  flex: "1 1 0",
  minWidth: 0,
  position: "relative" as const,
};

// Inside the below-minimum controls scrollport the identity never shrinks
// below its key and chevron. It takes free space for the title and stays
// within the scrollport, so only an overlong key truncates.
export const shellIncidentIdentityUnsupportedStyle = {
  ...shellIncidentIdentityStyle,
  flex: "1 0 auto",
  maxInlineSize: "100%",
};

export const currentUserSlotStyle = {
  display: "inline-flex",
  alignItems: "center",
  flex: "0 0 auto",
  maxInlineSize: "8rem",
  minWidth: 0,
};

export const currentUserChipStyle = {
  display: "inline-flex",
  alignItems: "center",
  justifyContent: "center",
  flex: "0 0 auto",
  width: "2rem",
  height: "2rem",
  borderRadius: "var(--ct-rounded-pill)",
  border: "var(--ct-border-hairline)",
  color: "var(--ct-colors-ink)",
  background: "var(--ct-colors-surface-2)",
  fontSize: "0.82rem",
  fontWeight: 700,
};

export const shellContentRegionStyle = {
  position: "relative" as const,
  display: "grid",
  gridTemplateRows: "auto minmax(0, 1fr)",
  blockSize: "100%",
  minBlockSize: 0,
  minHeight: 0,
  minWidth: 0,
  overflow: "hidden",
};

export const shellContentNoticeStyle = {
  gridRow: 1,
  margin: 0,
  lineHeight: 1.5,
  color: "var(--ct-colors-ink-muted)",
  padding: "0.35rem 0.75rem",
  borderBottom: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-2)",
};

export const shellActiveSurfaceStyle = {
  display: "grid",
  gridTemplateRows: "minmax(0, 1fr)",
  gridRow: 2,
  blockSize: "100%",
  minBlockSize: 0,
  minHeight: 0,
  minWidth: 0,
  overflow: "hidden",
};

export const workbookViewportOverlayScrollableStyle = {
  maxBlockSize: "calc(100% - 1rem)",
  overflowY: "auto" as const,
};

export const tabStripStyle = {
  display: "flex",
  alignItems: "stretch",
  gap: "0.2rem",
  flex: "0 1 auto",
  minWidth: 0,
  overflow: "hidden",
};

export const builtInSurfaceFocusStyles = `
.cartulary-shell [role="tablist"][aria-label="Built-in workbook surfaces"] [role="tab"]:focus-visible {
  outline: var(--ct-component-focus-ring-border);
  outline-offset: calc(-2 * var(--ct-component-focus-ring-offset));
}
`;

export const surfaceTabStyle = {
  borderRadius: 0,
  border: 0,
  borderBottom: "2px solid transparent",
  background: "transparent",
  color: "var(--ct-colors-ink-muted)",
  padding: "0 0.35rem",
  font: "inherit",
  cursor: "pointer",
  whiteSpace: "nowrap" as const,
  minBlockSize: "var(--ct-layout-statusStripHeight)",
};

export const surfaceTabActiveStyle = {
  background: "transparent",
  color: "var(--ct-colors-ink)",
  borderBottomColor: "var(--ct-colors-accent)",
};

export const unavailableNavigationControlStyle = {
  color: "var(--ct-component-button-quiet-disabledTextColor)",
  cursor: "not-allowed",
};

export const systemViewSlotStyle = {
  display: "inline-flex",
  alignItems: "center",
  gap: "0.35rem",
  flex: "0 1 auto",
  minWidth: 0,
};

export const activeSystemViewTitleStyle = {
  color: "var(--ct-colors-ink)",
  fontSize: "0.86rem",
  fontWeight: 650,
  maxInlineSize: "6rem",
  minWidth: 0,
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap" as const,
};

// Footer navigation yields space before the save status (Design §7.1): the
// trigger label truncates instead of painting over the status landmark. Only
// the trigger clips; the menu is its sibling and stays unclipped.
export const surfacesMenuFrameStyle = {
  position: "relative" as const,
  display: "inline-flex",
  flex: "0 1 auto",
  minWidth: 0,
};

export const surfaceMenuTriggerStyle = {
  borderRadius: "var(--ct-rounded-xs)",
  border: "var(--ct-border-hairline)",
  background: "var(--ct-colors-surface-1)",
  color: "var(--ct-colors-ink)",
  padding: "0.35rem 0.55rem",
  font: "inherit",
  cursor: "pointer",
  minWidth: 0,
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap" as const,
};

export const surfacesMenuStyle = {
  position: "absolute" as const,
  zIndex: 18,
  insetBlockEnd: "calc(100% + 0.35rem)",
  insetInlineStart: 0,
  display: "grid",
  gap: "0.2rem",
  inlineSize: "min(16rem, 80vw)",
  border: "var(--ct-border-hairline)",
  borderRadius: "var(--ct-rounded-md)",
  background: "var(--ct-colors-surface-1)",
  boxShadow: "var(--ct-elevation-popover)",
  padding: "0.45rem",
};

export const surfacesMenuItemStyle = {
  border: 0,
  borderRadius: "var(--ct-rounded-xs)",
  background: "transparent",
  color: "var(--ct-colors-ink-muted)",
  cursor: "pointer",
  font: "inherit",
  padding: "0.45rem 0.5rem",
  textAlign: "left" as const,
};

export const surfacesMenuItemSelectedStyle = {
  background: "var(--ct-colors-surface-3)",
  color: "var(--ct-colors-ink)",
  fontWeight: 700,
};
