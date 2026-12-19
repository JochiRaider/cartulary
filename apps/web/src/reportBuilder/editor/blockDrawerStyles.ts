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
  margin: 0;
  padding: 0;
  border: 0;
  min-inline-size: 0;
}

${root} .rb-block-group > legend {
  padding: 0;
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
