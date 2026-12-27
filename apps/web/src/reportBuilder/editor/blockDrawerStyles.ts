// The block drawer's layout, around the shared classes of builderStyles. The
// drawn slide inside a preview is the slide kit's and is not styled here.

import { cssToken, reportBuilderRootClassName } from "../builderStyles";

const root = `.${reportBuilderRootClassName}`;

export const blockDrawerCssText = `
${root} .rb-block-drawer {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-md")};
  min-inline-size: 0;
}

${root} .rb-block-drawer p {
  margin: 0;
}

/* What Update would change: each record's two texts, then its two actions. */
${root} .rb-comparison,
${root} .rb-comparison-record,
${root} .rb-comparison-text {
  display: flex;
  flex-direction: column;
  min-inline-size: 0;
}

${root} .rb-comparison {
  gap: ${cssToken("--ct-spacing-sm")};
  padding-block-end: ${cssToken("--ct-spacing-md")};
  border-block-end: 1px solid ${cssToken("--ct-colors-hairline")};
}

${root} .rb-comparison-record {
  gap: ${cssToken("--ct-spacing-sm")};
}

${root} .rb-comparison-text {
  gap: ${cssToken("--ct-spacing-xs")};
}

${root} .rb-comparison h3,
${root} .rb-comparison h4 {
  margin: 0;
  overflow-wrap: anywhere;
}

${root} .rb-comparison h3 {
  font-family: ${cssToken("--ct-typography-section-heading-fontFamily")};
  font-size: ${cssToken("--ct-typography-section-heading-fontSize")};
  font-weight: ${cssToken("--ct-typography-section-heading-fontWeight")};
}

${root} .rb-comparison h4 {
  font: inherit;
  font-weight: 600;
}

${root} .rb-block-section {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-sm")};
  min-inline-size: 0;
}

${root} .rb-block-field {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-xxs")};
  min-inline-size: 0;
}

${root} .rb-block-field > .rb-input,
${root} .rb-block-field > .rb-select,
${root} .rb-block-field > .rb-textarea {
  inline-size: 100%;
}

${root} .rb-block-group {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-xs")};
}

${root} .rb-block-group > legend {
  margin-block-end: ${cssToken("--ct-spacing-xxs")};
}

${root} .rb-block-area {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: ${cssToken("--ct-spacing-xs")};
}

${root} .rb-block-pair {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: ${cssToken("--ct-spacing-xs")};
}

${root} .rb-block-pair .rb-input,
${root} .rb-block-pair .rb-select,
${root} .rb-block-area .rb-input {
  inline-size: 100%;
}

${root} .rb-block-covers {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-sm")};
  margin: 0;
  padding: 0;
  list-style: none;
}

${root} .rb-block-covers > li {
  padding-block-end: ${cssToken("--ct-spacing-sm")};
  border-block-end: 1px solid ${cssToken("--ct-colors-hairline")};
}

${root} .rb-block-preview {
  inline-size: 100%;
  aspect-ratio: 16 / 9;
  border: 1px solid ${cssToken("--ct-colors-hairline")};
  border-radius: ${cssToken("--ct-rounded-sm")};
  overflow: hidden;
}

${root} .rb-block-mermaid {
  min-block-size: 160px;
  font-family: ${cssToken("--ct-typography-mono-fontFamily")};
  font-size: ${cssToken("--ct-typography-mono-fontSize")};
  line-height: ${cssToken("--ct-typography-mono-lineHeight")};
}

${root} pre.rb-block-mermaid {
  margin: 0;
  padding: ${cssToken("--ct-spacing-xs")} ${cssToken("--ct-spacing-sm")};
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  border: 1px solid ${cssToken("--ct-colors-hairline")};
  border-radius: ${cssToken("--ct-component-text-input-rounded")};
}

/* The Mermaid text field (design §13.2): the editor library's view in the
   text input's frame. Its own base styles give way to the tokens here. */
${root} .rb-diagram-text {
  min-inline-size: 0;
}

${root} .rb-diagram-text .cm-editor {
  min-block-size: 160px;
  max-block-size: 24rem;
  color: ${cssToken("--ct-colors-ink")};
  background: ${cssToken("--ct-colors-surface-1")};
  border: 1px solid ${cssToken("--ct-colors-hairline-strong")};
  border-radius: ${cssToken("--ct-component-text-input-rounded")};
}

${root} .rb-diagram-text .cm-editor.cm-focused {
  outline: ${cssToken("--ct-component-focus-ring-border")};
  outline-offset: ${cssToken("--ct-component-focus-ring-offset")};
}

/* Mermaid's arrows are typed character by character, so the text shows its
   characters as the application's other code text does: no ligatures. */
${root} .rb-diagram-text .cm-editor .cm-scroller {
  font-family: ${cssToken("--ct-typography-mono-fontFamily")};
  font-size: ${cssToken("--ct-typography-mono-fontSize")};
  line-height: ${cssToken("--ct-typography-mono-lineHeight")};
  font-variant-ligatures: none;
  border-radius: inherit;
}

${root} .rb-diagram-text .cm-editor .cm-content {
  padding-block: ${cssToken("--ct-spacing-xs")};
  caret-color: ${cssToken("--ct-colors-ink")};
}

${root} .rb-diagram-text .cm-editor .cm-line {
  padding-inline: ${cssToken("--ct-spacing-xs")} ${cssToken("--ct-spacing-sm")};
}

/* Line numbers and the marker beside them: builder controls, not text. */
${root} .rb-diagram-text .cm-editor .cm-gutters {
  color: ${cssToken("--ct-colors-ink-muted")};
  background: ${cssToken("--ct-colors-surface-1")};
  border: 0;
}

${root} .rb-diagram-text .cm-editor .cm-lineNumbers .cm-gutterElement {
  min-inline-size: 2ch;
  padding-inline: ${cssToken("--ct-spacing-xxs")} ${cssToken("--ct-spacing-xs")};
}

${root} .rb-diagram-text .cm-editor .rb-diagram-marks {
  inline-size: ${cssToken("--ct-spacing-md")};
}

${root} .rb-diagram-text .cm-editor .rb-diagram-marks .cm-gutterElement {
  display: flex;
  align-items: center;
  justify-content: center;
}

/* A fault's line: the marker is the cue other than color. The diagram is
   not drawn for the first kind and is drawn for the second. */
${root} .rb-diagram-mark {
  inline-size: 8px;
  block-size: 8px;
  border-radius: 50%;
  background: currentColor;
}

${root} .rb-diagram-mark--invalid {
  color: ${cssToken("--ct-colors-semantic-conflict")};
}

${root} .rb-diagram-mark--unread {
  color: ${cssToken("--ct-colors-ink-muted")};
}

${root} .rb-diagram-text .cm-editor .rb-diagram-line {
  text-decoration-line: underline;
  text-decoration-thickness: 2px;
  text-underline-offset: 3px;
}

${root} .rb-diagram-text .cm-editor .rb-diagram-line--invalid {
  text-decoration-color: ${cssToken("--ct-colors-semantic-conflict")};
}

${root} .rb-diagram-text .cm-editor .rb-diagram-line--unread {
  text-decoration-color: ${cssToken("--ct-colors-ink-muted")};
}

${root} .rb-diagram-text .cm-editor .rb-diagram-number--invalid,
${root} .rb-diagram-text .cm-editor .rb-diagram-number--unread {
  color: ${cssToken("--ct-colors-ink")};
  font-weight: 700;
}

/* Words set apart with the ink tokens and weight alone: the builder has no
   color scale of its own outside the slide. */
${root} .rb-diagram-keyword {
  font-weight: 700;
}

${root} .rb-diagram-comment {
  color: ${cssToken("--ct-colors-ink-muted")};
}

/* The suggestion list: the field's popup, its entries drawn as menu items.
   Keyboard focus stays in the text, so the chosen entry is the one the
   library marks selected. */
${root} .rb-diagram-text .cm-editor .cm-tooltip-autocomplete {
  padding: ${cssToken("--ct-spacing-xxs")};
  color: ${cssToken("--ct-colors-ink")};
  background: ${cssToken("--ct-colors-surface-1")};
  border: 1px solid ${cssToken("--ct-colors-hairline-strong")};
  border-radius: ${cssToken("--ct-component-button-secondary-rounded")};
  box-shadow: ${cssToken("--ct-elevation-popover")};
}

${root} .rb-diagram-text .cm-editor .cm-tooltip-autocomplete > ul {
  min-inline-size: 12rem;
  max-block-size: 14rem;
  font-family: ${cssToken("--ct-typography-ui-fontFamily")};
}

${root} .rb-diagram-text .cm-editor .cm-tooltip-autocomplete > ul > li {
  display: flex;
  align-items: center;
  min-block-size: 32px;
  padding: ${cssToken("--ct-spacing-xxs")} ${cssToken("--ct-spacing-sm")};
  color: ${cssToken("--ct-colors-ink")};
  background: transparent;
  border-radius: ${cssToken("--ct-rounded-xs")};
}

@media (hover: hover) {
  ${root} .rb-diagram-text .cm-editor .cm-tooltip-autocomplete > ul > li:hover {
    background: ${cssToken("--ct-component-menu-item-hoverBackgroundColor")};
  }
}

${root} .rb-diagram-text .cm-editor .cm-tooltip-autocomplete > ul > li[aria-selected] {
  color: ${cssToken("--ct-colors-ink")};
  background: ${cssToken("--ct-colors-surface-3")};
  outline: ${cssToken("--ct-component-focus-ring-border")};
  outline-offset: -2px;
}

${root} .rb-block-record {
  font-family: ${cssToken("--ct-typography-mono-fontFamily")};
  font-size: ${cssToken("--ct-typography-mono-fontSize")};
  overflow-wrap: anywhere;
}

${root} .rb-block-caution {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: ${cssToken("--ct-spacing-xs")};
}

${root} .rb-block-status {
  position: sticky;
  inset-block-end: 0;
  background: ${cssToken("--ct-colors-surface-2")};
}

${root} .rb-block-status:not(:empty) {
  padding-block: ${cssToken("--ct-spacing-xs")};
}
`;
