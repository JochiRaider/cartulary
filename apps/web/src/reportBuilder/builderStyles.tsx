// The builder's shared chrome, around the slide only (Design §13.2: tokens
// apply outside the slide; the slide's colors are deck content). Regions add
// their own rules under the same root class, in their own modules, and use
// these classes for buttons, inputs, lists, the drawer and state text.

import {
  type CartularyDesignTokenVarName,
  cartularyDesignTokenReference,
} from "@cartulary/ui-contracts";

export const reportBuilderRootClassName = "report-builder";

export function cssToken(name: CartularyDesignTokenVarName): string {
  return cartularyDesignTokenReference(name);
}

const root = `.${reportBuilderRootClassName}`;

const reportBuilderCssText = `
${root} {
  color-scheme: dark;
  color: ${cssToken("--ct-colors-ink")};
  font-family: ${cssToken("--ct-typography-ui-fontFamily")};
  font-size: ${cssToken("--ct-typography-ui-fontSize")};
  line-height: ${cssToken("--ct-typography-ui-lineHeight")};
  display: flex;
  flex-direction: column;
  min-block-size: 0;
  block-size: 100%;
}

${root}.rb-workspace {
  display: grid;
  grid-template-rows: minmax(0, 1fr) auto;
}

${root} *,
${root} *::before,
${root} *::after {
  box-sizing: border-box;
}

${root} .rb-button {
  min-block-size: 32px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: ${cssToken("--ct-spacing-xs")};
  border: ${cssToken("--ct-component-button-secondary-border")};
  border-radius: ${cssToken("--ct-component-button-secondary-rounded")};
  padding: ${cssToken("--ct-component-button-secondary-padding")};
  background: ${cssToken("--ct-component-button-secondary-backgroundColor")};
  color: ${cssToken("--ct-component-button-secondary-textColor")};
  font-family: ${cssToken("--ct-typography-button-fontFamily")};
  font-size: ${cssToken("--ct-typography-button-fontSize")};
  font-weight: ${cssToken("--ct-typography-button-fontWeight")};
  line-height: ${cssToken("--ct-typography-button-lineHeight")};
  letter-spacing: ${cssToken("--ct-typography-button-letterSpacing")};
  white-space: nowrap;
  cursor: pointer;
}

${root} .rb-button:hover:not(:disabled) {
  border-color: ${cssToken("--ct-colors-hairline-strong")};
  background: ${cssToken("--ct-colors-surface-3")};
}

${root} .rb-button--primary {
  border-color: transparent;
  border-radius: ${cssToken("--ct-component-button-primary-rounded")};
  padding: ${cssToken("--ct-component-button-primary-padding")};
  background: ${cssToken("--ct-component-button-primary-backgroundColor")};
  color: ${cssToken("--ct-component-button-primary-textColor")};
}

${root} .rb-button--primary:hover:not(:disabled) {
  border-color: transparent;
  background: ${cssToken("--ct-colors-accent-hover")};
}

${root} .rb-button--danger {
  border-color: transparent;
  border-radius: ${cssToken("--ct-component-button-danger-rounded")};
  padding: ${cssToken("--ct-component-button-danger-padding")};
  background: ${cssToken("--ct-component-button-danger-backgroundColor")};
  color: ${cssToken("--ct-component-button-danger-textColor")};
}

${root} .rb-button--quiet {
  min-block-size: ${cssToken("--ct-component-button-quiet-minBlockSize")};
  border-color: transparent;
  border-radius: ${cssToken("--ct-component-button-quiet-rounded")};
  padding: ${cssToken("--ct-component-button-quiet-padding")};
  background: ${cssToken("--ct-component-button-quiet-backgroundColor")};
  color: ${cssToken("--ct-component-button-quiet-textColor")};
}

${root} .rb-button--quiet:hover:not(:disabled) {
  border-color: transparent;
  background: ${cssToken("--ct-component-button-quiet-hoverBackgroundColor")};
}

${root} .rb-button:disabled,
${root} .rb-button[aria-disabled="true"] {
  cursor: default;
  border-color: ${cssToken("--ct-colors-hairline")};
  background: ${cssToken("--ct-colors-surface-2")};
  color: ${cssToken("--ct-colors-ink-tertiary")};
}

${root} .rb-button--quiet:disabled,
${root} .rb-button--quiet[aria-disabled="true"] {
  border-color: transparent;
  background: transparent;
}

${root} .rb-input,
${root} .rb-textarea,
${root} .rb-select {
  font: inherit;
  color: ${cssToken("--ct-colors-ink")};
  background: ${cssToken("--ct-colors-surface-1")};
  border: 1px solid ${cssToken("--ct-colors-hairline-strong")};
  border-radius: ${cssToken("--ct-component-text-input-rounded")};
  padding: ${cssToken("--ct-spacing-xs")} ${cssToken("--ct-spacing-sm")};
  min-block-size: 32px;
}

${root} .rb-textarea {
  resize: vertical;
  font-family: ${cssToken("--ct-typography-ui-fontFamily")};
}

${root} .rb-button:focus-visible,
${root} .rb-input:focus-visible,
${root} .rb-textarea:focus-visible,
${root} .rb-select:focus-visible,
${root} [tabindex]:focus-visible {
  outline: ${cssToken("--ct-component-focus-ring-border")};
  outline-offset: ${cssToken("--ct-component-focus-ring-offset")};
}

${root} .rb-list {
  list-style: none;
  margin: 0;
  padding: 0;
  border-block-start: 1px solid ${cssToken("--ct-colors-hairline")};
}

${root} .rb-list > li {
  display: flex;
  align-items: center;
  gap: ${cssToken("--ct-spacing-sm")};
  min-block-size: 40px;
  padding: ${cssToken("--ct-spacing-xxs")} ${cssToken("--ct-spacing-sm")};
  border-block-end: 1px solid ${cssToken("--ct-colors-hairline")};
}

${root} .rb-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: ${cssToken("--ct-spacing-xs")};
}

${root} .rb-drawer {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-sm")};
  flex: 0 0 340px;
  inline-size: 340px;
  padding: ${cssToken("--ct-spacing-panel-padding")};
  background: ${cssToken("--ct-colors-surface-2")};
  border-inline-start: 1px solid ${cssToken("--ct-colors-hairline")};
  overflow: auto;
}

${root} .rb-muted {
  color: ${cssToken("--ct-colors-ink-muted")};
}

${root} .rb-caution {
  color: ${cssToken("--ct-colors-ink")};
  border-inline-start: 3px solid ${cssToken("--ct-colors-semantic-caution")};
  padding-inline-start: ${cssToken("--ct-spacing-sm")};
}

${root} .rb-conflict {
  color: ${cssToken("--ct-colors-ink")};
  border-inline-start: 3px solid ${cssToken("--ct-colors-semantic-conflict")};
  padding-inline-start: ${cssToken("--ct-spacing-sm")};
}

${root} .rb-error {
  color: ${cssToken("--ct-colors-ink")};
  border-inline-start: 3px solid ${cssToken("--ct-colors-semantic-destructive")};
  padding-inline-start: ${cssToken("--ct-spacing-sm")};
}

${root} .rb-visually-hidden {
  position: absolute;
  inline-size: 1px;
  block-size: 1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}
`;

export function ReportBuilderStyles() {
  return <style>{reportBuilderCssText}</style>;
}
