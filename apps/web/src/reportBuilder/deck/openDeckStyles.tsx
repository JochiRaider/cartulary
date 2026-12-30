// The open deck's layout (Design §13.2; tracker BW-6.10): a header band and
// one ribbon row across the top, a rail of slide thumbnails on the left, the
// canvas taking the rest and the drawer on the right when open. The chrome
// stays thin so the slide has the room. Tokens apply only around the slide;
// the slide kit draws the slide itself.

import { cssToken, reportBuilderRootClassName } from "../builderStyles";

const root = `.${reportBuilderRootClassName}`;

export const presentingClassName = "rb-presenting";

const openDeckCssText = `
${root} .rb-open-deck,
${root} .rb-deck {
  display: flex;
  flex-direction: column;
  flex: 1 1 auto;
  block-size: 100%;
  min-block-size: 0;
  min-inline-size: 0;
}

${root} .rb-deck-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: ${cssToken("--ct-spacing-sm")};
  padding: ${cssToken("--ct-spacing-xxs")} ${cssToken("--ct-spacing-sm")};
  background: ${cssToken("--ct-colors-surface-1")};
}

/* While text is in edit the room is held, and the ribbon may outgrow it over
   the top of the canvas (useHeldRibbon). */
${root} .rb-ribbon-room {
  position: relative;
  z-index: 4;
  flex: none;
}

${root} .rb-ribbon {
  box-sizing: border-box;
  min-block-size: 100%;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: ${cssToken("--ct-spacing-xs")};
  padding: ${cssToken("--ct-spacing-xxs")} ${cssToken("--ct-spacing-sm")};
  background: ${cssToken("--ct-colors-surface-1")};
  border-block: 1px solid ${cssToken("--ct-colors-hairline")};
}

/* The canvas's tools are the ribbon's own items. */
${root} .rb-ribbon-tools {
  display: contents;
}

${root} .rb-ribbon-group {
  display: flex;
  align-items: center;
  gap: ${cssToken("--ct-spacing-xxs")};
  border-inline-end: 1px solid ${cssToken("--ct-colors-hairline")};
  padding-inline-end: ${cssToken("--ct-spacing-xs")};
}

${root} .rb-ribbon-steps {
  gap: ${cssToken("--ct-spacing-xs")};
  font-variant-numeric: tabular-nums;
}

${root} .rb-ribbon-message {
  flex: 1 1 0;
  min-inline-size: 0;
  margin: 0;
  text-align: end;
  overflow-wrap: anywhere;
}

${root} .rb-text-number {
  inline-size: 72px;
}

${root} .rb-canvas-field {
  display: inline-flex;
  align-items: center;
  gap: ${cssToken("--ct-spacing-xxs")};
  padding-inline-start: ${cssToken("--ct-spacing-xxs")};
}

${root} .rb-menu-anchor {
  position: relative;
  display: inline-flex;
}

${root} .rb-menu-button::after {
  content: "";
  inline-size: 0;
  block-size: 0;
  margin-inline-start: ${cssToken("--ct-spacing-xxs")};
  border-inline: 4px solid transparent;
  border-block-start: 4px solid currentColor;
}

/* Place and layout only: the control layer paints a menu's surface, scrolls
   a long menu, such as the shapes and deck icons, inside the room under its
   button and brings the focused item into view. */
${root} .rb-menu {
  position: absolute;
  inset-block-start: calc(100% + 2px);
  inset-inline-start: 0;
  z-index: 20;
  display: flex;
  flex-direction: column;
  min-inline-size: 12rem;
  padding: ${cssToken("--ct-spacing-xxs")};
}

/* A menu at the pointer has the window for its room. */
${root} .rb-menu--point {
  inset: auto;
  max-block-size: 100dvh;
}

/* Layout only: the control layer paints a menu item. */
${root} .rb-menu-item {
  min-block-size: 32px;
  padding: ${cssToken("--ct-spacing-xxs")} ${cssToken("--ct-spacing-sm")};
  white-space: nowrap;
}

/* A deck icon's glyph before its name, in the item's text color. */
${root} .rb-menu-item .rb-deck-icon {
  flex: none;
  inline-size: 1.25rem;
  block-size: 1.25rem;
  margin-inline-end: ${cssToken("--ct-spacing-xs")};
}

/* The ring sits inside the item, where the menu does not clip it. */
${root} .rb-menu-item:focus-visible {
  outline-offset: -2px;
}

/* A choice among several shows a check mark on the current one, and an item
   that turns something on and off shows one while it is on. */
${root} .rb-menu-item[aria-checked]::before {
  content: "";
  flex: none;
  inline-size: 1.25rem;
}

${root} .rb-menu-item[aria-checked="true"]::before {
  content: "\\2713";
}

${root} .rb-deck-title {
  flex: 1 1 12rem;
  min-inline-size: 0;
  margin: 0;
  font-family: ${cssToken("--ct-typography-surface-title-fontFamily")};
  font-size: ${cssToken("--ct-typography-surface-title-fontSize")};
  font-weight: ${cssToken("--ct-typography-surface-title-fontWeight")};
  line-height: ${cssToken("--ct-typography-surface-title-lineHeight")};
  letter-spacing: ${cssToken("--ct-typography-surface-title-letterSpacing")};
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

${root} .rb-deck-title > [data-ct-control] {
  max-inline-size: 100%;
  justify-content: flex-start;
  font: inherit;
  overflow: hidden;
  text-overflow: ellipsis;
}

${root} .rb-deck-title > [data-ct-field] {
  inline-size: 100%;
}

${root} .rb-save-state {
  display: inline-flex;
  align-items: center;
  gap: ${cssToken("--ct-spacing-xs")};
  white-space: nowrap;
}

${root} .rb-deck-notices {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-xxs")};
  padding: ${cssToken("--ct-spacing-xs")} ${cssToken("--ct-spacing-sm")};
}

${root} .rb-deck-notices:empty {
  display: none;
}

${root} .rb-deck-notices > p {
  margin: 0;
}

${root} .rb-deck-body {
  display: flex;
  flex: 1 1 auto;
  min-block-size: 0;
  min-inline-size: 0;
}

${root} .rb-deck-slides {
  position: relative;
  flex: 0 0 196px;
  inline-size: 196px;
  min-block-size: 0;
  padding: ${cssToken("--ct-spacing-sm")} ${cssToken("--ct-spacing-xs")};
  overflow: auto;
  background: ${cssToken("--ct-colors-surface-1")};
  border-inline-end: 1px solid ${cssToken("--ct-colors-hairline")};
}

${root} .rb-slide-list {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-sm")};
  border: 0;
}

${root} .rb-slide-list > li {
  display: block;
  min-block-size: 0;
  padding: 0;
  border: 0;
}

/* A slide's entry is a picture of the slide, like the parts of the canvas:
   the control layer paints it as a picture part, and the thumbnail shows
   which is current. */
${root} .rb-slide-select {
  display: grid;
  grid-template-columns: 1.25rem minmax(0, 1fr);
  align-items: start;
  column-gap: ${cssToken("--ct-spacing-xxs")};
  inline-size: 100%;
  padding: 2px;
  border-radius: ${cssToken("--ct-component-button-quiet-rounded")};
  text-align: start;
  cursor: pointer;
}

${root} .rb-slide-select:focus-visible {
  outline: ${cssToken("--ct-component-focus-ring-border")};
  outline-offset: 0;
}

${root} .rb-slide-number {
  color: ${cssToken("--ct-colors-ink-muted")};
  font-size: ${cssToken("--ct-typography-metadata-fontSize")};
  font-variant-numeric: tabular-nums;
  text-align: end;
}

${root} .rb-slide-thumb {
  display: block;
  aspect-ratio: 16 / 9;
  inline-size: 100%;
  overflow: hidden;
  background: ${cssToken("--ct-colors-surface-2")};
  outline: 1px solid ${cssToken("--ct-colors-hairline-strong")};
}

${root} .rb-slide-list > li[data-selected="true"] .rb-slide-thumb {
  outline: 2px solid ${cssToken("--ct-colors-accent")};
  outline-offset: 1px;
}

${root} .rb-slide-list > li.rb-conflict .rb-slide-thumb {
  outline-color: ${cssToken("--ct-colors-semantic-conflict")};
}

${root} .rb-slide-changed {
  grid-column: 1;
  grid-row: 2;
  justify-self: end;
  inline-size: 1rem;
  block-size: 1rem;
  border: 2px solid ${cssToken("--ct-colors-semantic-caution")};
  border-radius: 50%;
  color: ${cssToken("--ct-colors-semantic-caution")};
  font-size: 10px;
  font-weight: 700;
  line-height: 12px;
  text-align: center;
}

${root} .rb-changed-button {
  border-inline-start: 3px solid ${cssToken("--ct-colors-semantic-caution")};
}

${root} .rb-slide-state {
  grid-column: 2;
  font-size: ${cssToken("--ct-typography-metadata-fontSize")};
}

${root} .rb-deck-canvas {
  display: flex;
  flex-direction: column;
  flex: 1 1 auto;
  min-inline-size: 0;
  min-block-size: 0;
  overflow: hidden;
  background: ${cssToken("--ct-colors-canvas")};
}

${root} .rb-conflict-view {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-sm")};
  flex: 1 1 auto;
  min-block-size: 0;
  padding: ${cssToken("--ct-spacing-sm")};
  overflow: auto;
}

${root} .rb-title-conflict {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-xs")};
}

${root} .rb-title-conflict > p,
${root} .rb-title-conflict-text {
  margin: 0;
  overflow-wrap: anywhere;
}

${root} .rb-deck-canvas > .rb-muted {
  padding: ${cssToken("--ct-spacing-sm")};
}

${root} .rb-conflict-sides {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: ${cssToken("--ct-spacing-sm")};
}

${root} .rb-conflict-side {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-xs")};
  min-inline-size: 0;
  margin: 0;
}

${root} .rb-conflict-differences {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-sm")};
}

${root} .rb-conflict-differences > ul {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-sm")};
  margin: 0;
  padding: 0;
  list-style: none;
}

${root} .rb-conflict-differences > ul > li {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-xs")};
}

${root} .rb-conflict-differences p,
${root} .rb-conflict-differences h4 {
  margin: 0;
}

${root} .rb-conflict-differences h4 {
  font: inherit;
  font-weight: 600;
}

${root} .rb-conflict-text {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-xs")};
  min-inline-size: 0;
}

${root} .rb-conflict-differences > h3,
${root} .rb-conflict-side > h3 {
  margin: 0;
  font-family: ${cssToken("--ct-typography-section-heading-fontFamily")};
  font-size: ${cssToken("--ct-typography-section-heading-fontSize")};
  font-weight: ${cssToken("--ct-typography-section-heading-fontWeight")};
}

${root} .rb-conflict-slide {
  aspect-ratio: 16 / 9;
  inline-size: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: ${cssToken("--ct-colors-surface-2")};
  border: 1px solid ${cssToken("--ct-colors-hairline")};
}

${root} .rb-drawer > header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: ${cssToken("--ct-spacing-sm")};
}

${root} .rb-drawer > header > h2 {
  margin: 0;
  font-family: ${cssToken("--ct-typography-section-heading-fontFamily")};
  font-size: ${cssToken("--ct-typography-section-heading-fontSize")};
  font-weight: ${cssToken("--ct-typography-section-heading-fontWeight")};
}

${root} .rb-deck-state {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: ${cssToken("--ct-spacing-sm")};
  padding: ${cssToken("--ct-spacing-panel-padding")};
}

${root} .rb-deck-state > p {
  margin: 0;
}

${root}.${presentingClassName} {
  position: fixed;
  inset: 0;
  z-index: 2147483000;
  display: flex;
  align-items: center;
  justify-content: center;
  block-size: 100vh;
  inline-size: 100vw;
  padding: 0;
  background: ${cssToken("--ct-colors-canvas")};
}

${root}.${presentingClassName}:focus {
  outline: none;
}
`;

export function OpenDeckStyles() {
  return <style>{openDeckCssText}</style>;
}
