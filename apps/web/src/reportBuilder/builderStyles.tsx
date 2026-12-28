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

/* The control layer paints buttons. These rules are layout only: no button
   wraps, and one that is not quiet is as tall as the 32 px inputs beside it. */
${root} [data-ct-control="button"] {
  white-space: nowrap;
}

${root} [data-ct-control="button"]:not([data-ct-tone="quiet"]) {
  min-block-size: 32px;
}

/* The control layer paints the builder's fields. An editor on the slide
   canvas is not one (Design §12.1): it takes its box from the slide, on these
   rules and the canvas's own. */
${root} :is(.rb-canvas-title-input, .rb-canvas-text-editor, .rb-drawing-label-input, .rb-image-label-input) {
  font: inherit;
  color: ${cssToken("--ct-colors-ink")};
  background: ${cssToken("--ct-colors-surface-1")};
  border: 1px solid ${cssToken("--ct-colors-hairline-strong")};
  border-radius: ${cssToken("--ct-component-text-input-rounded")};
  padding: ${cssToken("--ct-spacing-xs")} ${cssToken("--ct-spacing-sm")};
  min-block-size: 32px;
}

${root} .rb-canvas-text-editor {
  resize: vertical;
  font-family: ${cssToken("--ct-typography-ui-fontFamily")};
}

${root} :is(.rb-canvas-title-input, .rb-canvas-text-editor, .rb-drawing-label-input, .rb-image-label-input):focus-visible,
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

/* One text of a comparison, as stored: line breaks and spaces kept. A mark
   is a line in the text's own ink, never a color. */
${root} .rb-marked-text {
  margin: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

${root} .rb-marked-text--mono {
  font-family: ${cssToken("--ct-typography-mono-fontFamily")};
  font-size: ${cssToken("--ct-typography-mono-fontSize")};
  line-height: ${cssToken("--ct-typography-mono-lineHeight")};
  font-variant-ligatures: none;
}

${root} .rb-mark--underlined {
  text-decoration: underline;
  text-decoration-thickness: 2px;
  text-underline-offset: 2px;
}

${root} .rb-mark--struck {
  text-decoration: line-through;
  text-decoration-thickness: 2px;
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
