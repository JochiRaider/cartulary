// The deck list's rules, under the builder's root class. Values come only
// from design tokens (cssToken); the shared rb-* classes supply buttons,
// inputs, the list rows and state text.

import { cssToken, reportBuilderRootClassName } from "../builderStyles";

const root = `.${reportBuilderRootClassName}`;

export const deckListCssText = `
${root} .rb-deck-list {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-sm")};
  min-block-size: 0;
  padding: ${cssToken("--ct-spacing-panel-padding")};
  overflow: auto;
}

${root} .rb-deck-list__content {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-sm")};
  min-block-size: 0;
}

${root} .rb-deck-list__bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: ${cssToken("--ct-spacing-sm")};
}

${root} .rb-deck-list__heading {
  margin: 0;
  font-family: ${cssToken("--ct-typography-section-heading-fontFamily")};
  font-size: ${cssToken("--ct-typography-section-heading-fontSize")};
  font-weight: ${cssToken("--ct-typography-section-heading-fontWeight")};
  line-height: ${cssToken("--ct-typography-section-heading-lineHeight")};
  letter-spacing: ${cssToken("--ct-typography-section-heading-letterSpacing")};
}

${root} .rb-deck-list__status {
  flex: 1 1 auto;
  margin: 0;
}

${root} .rb-deck-list__notice,
${root} .rb-deck-list__state {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: ${cssToken("--ct-spacing-sm")};
  margin: 0;
}

${root} .rb-deck-list__notice p,
${root} .rb-deck-list__state p {
  margin: 0;
}

${root} .rb-deck-list__empty {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: ${cssToken("--ct-spacing-sm")};
  margin: 0;
  padding-block: ${cssToken("--ct-spacing-md")};
}

${root} .rb-deck-list__empty p {
  margin: 0;
}

${root} .rb-deck-list__more {
  display: flex;
  align-items: center;
  gap: ${cssToken("--ct-spacing-sm")};
}

${root} .rb-deck-list__more p {
  margin: 0;
}

${root} .rb-deck-row {
  flex-wrap: wrap;
}

${root} .rb-deck-row__text {
  display: flex;
  flex: 1 1 16rem;
  align-items: baseline;
  gap: ${cssToken("--ct-spacing-sm")};
  min-inline-size: 0;
}

${root} .rb-deck-row__title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-inline-size: 0;
}

${root} .rb-deck-row__changed {
  flex: none;
  font-family: ${cssToken("--ct-typography-metadata-fontFamily")};
  font-size: ${cssToken("--ct-typography-metadata-fontSize")};
  line-height: ${cssToken("--ct-typography-metadata-lineHeight")};
}

${root} .rb-deck-row__actions {
  flex: none;
}

${root} .rb-deck-row__rename {
  display: flex;
  flex: 1 1 auto;
  flex-wrap: wrap;
  align-items: center;
  gap: ${cssToken("--ct-spacing-xs")};
  min-inline-size: 0;
}

${root} .rb-deck-row__rename .rb-input {
  flex: 1 1 16rem;
  min-inline-size: 0;
}

${root} .rb-deck-row__problem {
  flex-basis: 100%;
  margin: 0;
}

${root} .rb-deck-dialog-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1000;
  display: grid;
  place-items: center;
  overflow: auto;
  padding: ${cssToken("--ct-spacing-lg")};
  background: ${cssToken("--ct-colors-overlay-scrim")};
}

${root} .rb-deck-dialog {
  inline-size: min(28rem, 100%);
  display: grid;
  gap: ${cssToken("--ct-spacing-md")};
  border: ${cssToken("--ct-border-strong")};
  border-radius: ${cssToken("--ct-rounded-lg")};
  padding: ${cssToken("--ct-spacing-lg")};
  background: ${cssToken("--ct-colors-surface-1")};
  color: ${cssToken("--ct-colors-ink")};
  box-shadow: ${cssToken("--ct-elevation-popover")};
  overflow-wrap: anywhere;
}

${root} .rb-deck-dialog p {
  margin: 0;
}

${root} .rb-deck-dialog__form {
  display: grid;
  gap: ${cssToken("--ct-spacing-md")};
}

${root} .rb-deck-dialog__heading {
  margin: 0;
  font-family: ${cssToken("--ct-typography-section-heading-fontFamily")};
  font-size: ${cssToken("--ct-typography-section-heading-fontSize")};
  font-weight: ${cssToken("--ct-typography-section-heading-fontWeight")};
  line-height: ${cssToken("--ct-typography-section-heading-lineHeight")};
}

${root} .rb-deck-dialog__field {
  display: grid;
  gap: ${cssToken("--ct-spacing-xxs")};
}

${root} .rb-deck-dialog__choices {
  display: grid;
  gap: ${cssToken("--ct-spacing-xxs")};
  margin: 0;
  padding: 0;
  border: 0;
}

${root} .rb-deck-dialog__choices legend {
  padding: 0;
  margin-block-end: ${cssToken("--ct-spacing-xxs")};
}

${root} .rb-deck-dialog__choices label {
  display: flex;
  align-items: center;
  gap: ${cssToken("--ct-spacing-xs")};
}

${root} .rb-deck-dialog__actions {
  justify-content: flex-end;
}

@media (max-width: 480px) {
  ${root} .rb-deck-dialog-backdrop {
    place-items: start center;
    padding: ${cssToken("--ct-spacing-sm")};
  }

  ${root} .rb-deck-dialog {
    padding: ${cssToken("--ct-spacing-md")};
  }
}
`;
