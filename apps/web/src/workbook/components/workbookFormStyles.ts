import { cartularyTypeRoleStyle } from "@cartulary/ui-contracts";
import type { CSSProperties } from "react";

export const workbookReferenceIdentityStyle = {
  display: "block",
  ...cartularyTypeRoleStyle("metadata"),
  color: "var(--ct-colors-ink-muted)",
  overflowWrap: "anywhere",
  whiteSpace: "normal",
} satisfies CSSProperties;

// Shell-wide rules that are not a control's paint: the control layer owns the
// rest, hover, pressed, loading and disabled states of every button.
export const workbookShellStateStyles = `
.cartulary-shell .workbook-query-summary:empty { display: none; }
.cartulary-shell [data-reference-focus-fallback]:focus {
  outline: var(--ct-component-focus-ring-border);
  outline-offset: var(--ct-component-focus-ring-offset);
}
`;

// Form controls share authored component states; grid sizing remains with the grid.
export const workbookFormFieldStackStyle = {
  ...cartularyTypeRoleStyle("ui"),
  overflowWrap: "anywhere",
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  minWidth: 0,
} satisfies CSSProperties;
export const workbookFormFieldsStyle = {
  ...workbookFormFieldStackStyle,
  gap: "var(--ct-spacing-sm)",
} satisfies CSSProperties;
export const workbookFormMessageStyle = { margin: 0 } satisfies CSSProperties;

// Grid action controls share button states while fitting the selected row density.
// Layout only: a grid action fits the row's density and type size.
export const workbookGridActionLayoutStyle = {
  fontSize: "inherit",
  lineHeight: "inherit",
  padding: "0 var(--ct-spacing-xs)",
  minBlockSize: 0,
  maxBlockSize: "100%",
  whiteSpace: "nowrap",
} satisfies CSSProperties;

export const workbookFormActionsStyle = {
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-sm)",
  alignItems: "start",
} satisfies CSSProperties;
export const workbookFormHeadingStyle = {
  ...cartularyTypeRoleStyle("section-heading"),
  margin: 0,
  paddingBlockEnd: "var(--ct-spacing-xs)",
} satisfies CSSProperties;
export const workbookFormPreservedTextStyle = {
  ...cartularyTypeRoleStyle("ui"),
  margin: 0,
  whiteSpace: "pre-wrap",
  overflowWrap: "anywhere",
} satisfies CSSProperties;
