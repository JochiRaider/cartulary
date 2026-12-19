// The Incident panel's, screenshot picker's and export panel's rules, under
// the builder's root class, with design tokens only (Design §13.2).

import { cssToken, reportBuilderRootClassName } from "../builderStyles";

const root = `.${reportBuilderRootClassName}`;

const drawerCssText = `
${root} .rb-picker,
${root} .rb-export,
${root} .rb-incident {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-sm")};
}

${root} .rb-incident-find {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: ${cssToken("--ct-spacing-xs")};
}

${root} .rb-incident-search {
  flex: 1 1 10em;
  min-inline-size: 0;
}

${root} .rb-incident-results > li {
  min-block-size: 32px;
  padding-block: 0;
}

/* A result's text takes the row's whole width, up to two lines, with its time
   or detail on a line below, so a narrow drawer still names the record. */
${root} .rb-record {
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  min-inline-size: 0;
  padding-block: ${cssToken("--ct-spacing-xxs")};
  cursor: grab;
}

/* An event's map checkbox sits before its text. Past the map's limit it stays
   listed, dimmed, and says it is unavailable. */
${root} .rb-record-check {
  flex: none;
  align-self: center;
  inline-size: 16px;
  block-size: 16px;
  margin: 0;
}

${root} .rb-record-check[aria-disabled="true"] {
  opacity: 0.5;
}

${root} .rb-record-name {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
  overflow-wrap: anywhere;
}

${root} .rb-record-meta {
  overflow: hidden;
  font-size: ${cssToken("--ct-typography-compact-metadata-fontSize")};
  line-height: ${cssToken("--ct-typography-compact-metadata-lineHeight")};
  text-overflow: ellipsis;
  white-space: nowrap;
}

${root} .rb-picker-heading {
  margin: 0 0 ${cssToken("--ct-spacing-xxs")};
  font-size: ${cssToken("--ct-typography-compact-metadata-fontSize")};
  line-height: ${cssToken("--ct-typography-compact-metadata-lineHeight")};
  font-weight: ${cssToken("--ct-typography-section-heading-fontWeight")};
}

${root} button.rb-picker-item[draggable="true"] {
  cursor: grab;
}

${root} .rb-picker-item {
  display: flex;
  align-items: center;
  gap: ${cssToken("--ct-spacing-sm")};
  inline-size: 100%;
  padding: ${cssToken("--ct-spacing-xxs")} 0;
  border: 0;
  background: none;
  color: inherit;
  font: inherit;
  text-align: start;
}

${root} button.rb-picker-item {
  cursor: pointer;
}

${root} button.rb-picker-item:hover .rb-picker-title {
  text-decoration: underline;
}

${root} button.rb-picker-item:focus-visible {
  outline: ${cssToken("--ct-component-focus-ring-border")};
  outline-offset: ${cssToken("--ct-component-focus-ring-offset")};
}

${root} .rb-picker-preview {
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  inline-size: 112px;
  block-size: 63px;
  overflow: hidden;
  border: 1px solid ${cssToken("--ct-colors-hairline")};
  background: ${cssToken("--ct-colors-surface-1")};
  font-size: ${cssToken("--ct-typography-compact-metadata-fontSize")};
  line-height: ${cssToken("--ct-typography-compact-metadata-lineHeight")};
  padding: ${cssToken("--ct-spacing-xxs")};
}

${root} .rb-picker-preview img {
  max-inline-size: 100%;
  max-block-size: 100%;
  object-fit: contain;
  image-orientation: none;
}

${root} .rb-picker-title {
  min-inline-size: 0;
  overflow-wrap: anywhere;
}

${root} .rb-export-choice {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-xxs")};
  margin: 0;
  padding: 0;
  border: 0;
}

${root} .rb-export-choice label {
  display: flex;
  align-items: center;
  gap: ${cssToken("--ct-spacing-xs")};
}

${root} .rb-export progress {
  inline-size: 100%;
  accent-color: ${cssToken("--ct-colors-accent")};
}

${root} .rb-export-item {
  flex-wrap: wrap;
}

${root} .rb-export-item-text {
  flex: 1 1 auto;
  min-inline-size: 0;
}
`;

export function DrawerStyles() {
  return <style>{drawerCssText}</style>;
}
