// The canvas region's rules (design §13.2): tokens only, around and over the
// slide; the slide itself is drawn and styled by the slide kit. Marks drawn
// over the white slide pair the workbook's focus ring with a canvas-colored
// halo so they stay visible on it; the drop line and the crop handles pair
// the accent with a canvas-colored edge for the same reason. Crop handles sit
// on the picture's physical edges and corners, so they use physical sides.

import { cssToken, reportBuilderRootClassName } from "../builderStyles";

const root = `.${reportBuilderRootClassName}`;
const ring = cssToken("--ct-component-focus-ring-border");
const halo = `0 0 0 4px ${cssToken("--ct-colors-canvas")}, inset 0 0 0 2px ${cssToken("--ct-colors-canvas")}`;
const accent = cssToken("--ct-colors-accent");
const canvas = cssToken("--ct-colors-canvas");

export const canvasCssText = `
${root} .rb-canvas {
  display: flex;
  flex-direction: column;
  gap: ${cssToken("--ct-spacing-xs")};
  flex: 1 1 auto;
  min-inline-size: 0;
  min-block-size: 0;
  block-size: 100%;
  padding: ${cssToken("--ct-spacing-sm")} ${cssToken("--ct-spacing-sm")} ${cssToken("--ct-spacing-xs")};
}

${root} .rb-canvas-stage {
  flex: 1 1 auto;
  min-block-size: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

${root} .rb-canvas-frame {
  position: relative;
  flex: none;
}

${root} .rb-canvas-host {
  position: absolute;
  left: 0;
  top: 0;
  transform-origin: 0 0;
}

${root} .rb-canvas-overlay {
  position: absolute;
  inset: 0;
}

${root} .rb-canvas-column,
${root} .rb-canvas-block,
${root} .rb-canvas-title,
${root} .rb-canvas-title-input,
${root} .rb-canvas-text-editor,
${root} .rb-canvas-boundary,
${root} .rb-canvas-crop,
${root} .rb-canvas-crop-handle,
${root} .rb-canvas-drop {
  position: absolute;
  margin: 0;
}

${root} .rb-canvas-column,
${root} .rb-canvas-title,
${root} .rb-canvas-block-select {
  border: 0;
  padding: 0;
  background: transparent;
  color: inherit;
  font: inherit;
}

${root} .rb-canvas-column {
  cursor: default;
}

${root} .rb-canvas-block-select {
  position: absolute;
  inset: 0;
  inline-size: 100%;
  block-size: 100%;
  cursor: grab;
  touch-action: none;
}

${root} .rb-canvas-title {
  display: flex;
  align-items: center;
  cursor: text;
}

${root} .rb-canvas-column:hover,
${root} .rb-canvas-title:hover,
${root} .rb-canvas-block-select:hover {
  outline: 1px dashed ${cssToken("--ct-colors-canvas")};
}

${root} .rb-canvas-column[aria-pressed="true"],
${root} .rb-canvas-block[data-selected] > .rb-canvas-block-select,
${root} .rb-canvas-column:focus-visible,
${root} .rb-canvas-title:focus-visible,
${root} .rb-canvas-block-select:focus-visible {
  outline: ${ring};
  outline-offset: 0;
  box-shadow: ${halo};
}

${root} .rb-canvas-block[data-dragging] > .rb-canvas-block-select {
  outline: 2px dashed ${cssToken("--ct-colors-canvas")};
  cursor: grabbing;
}

${root} .rb-canvas-title-placeholder {
  margin-inline-start: ${cssToken("--ct-spacing-xs")};
  padding: 0 ${cssToken("--ct-spacing-xs")};
  border-radius: ${cssToken("--ct-rounded-sm")};
  background: ${cssToken("--ct-colors-surface-2")};
  color: ${cssToken("--ct-colors-ink-muted")};
  font-size: ${cssToken("--ct-typography-metadata-fontSize")};
  line-height: ${cssToken("--ct-typography-metadata-lineHeight")};
}

${root} .rb-canvas-title-input,
${root} .rb-canvas-text-editor {
  z-index: 2;
}

${root} .rb-drawing {
  position: absolute;
  inset: 0;
  z-index: 3;
  margin: 0;
  padding: 0;
  border: 0;
  min-inline-size: 0;
  pointer-events: none;
}

${root} .rb-drawing-part,
${root} .rb-drawing-outline {
  position: absolute;
  margin: 0;
}

${root} .rb-drawing-part {
  border: 0;
  padding: 0;
  background: transparent;
  pointer-events: auto;
}

${root} .rb-drawing-part--box {
  cursor: grab;
  touch-action: none;
}

/* An arrow's control sits on its middle, where Mermaid draws the arrow's
   label: it stays clear until pointed at or focused, so the label shows. */
${root} .rb-drawing-part--arrow {
  border-radius: 50%;
  cursor: pointer;
}

${root} .rb-drawing-part:hover {
  outline: 1px dashed ${canvas};
}

${root} .rb-drawing-part:focus-visible {
  outline: ${ring};
  outline-offset: 0;
  box-shadow: ${halo};
}

${root} .rb-drawing-outline {
  outline: 2px dashed ${accent};
  box-shadow: 0 0 0 3px ${canvas};
  pointer-events: none;
}

${root} .rb-drawing-part--selected {
  outline: 2px solid ${accent};
  outline-offset: 2px;
}

/* The selected image's marks and covers: clear controls over what the kit
   draws, a drag's outline, and a new cover's removed pixels while it is
   drawn. */
${root} .rb-image-parts {
  position: absolute;
  inset: 0;
  z-index: 3;
  pointer-events: none;
}

${root} .rb-image-draw,
${root} .rb-image-part,
${root} .rb-image-part-handle,
${root} .rb-image-draft,
${root} .rb-image-label-input {
  position: absolute;
  margin: 0;
}

${root} .rb-image-draw {
  pointer-events: auto;
  cursor: crosshair;
  touch-action: none;
}

${root} .rb-image-part {
  border: 0;
  padding: 0;
  background: transparent;
  pointer-events: auto;
  cursor: grab;
  touch-action: none;
}

${root} .rb-image-part:hover {
  outline: 1px dashed ${accent};
}

${root} .rb-image-part[data-later] {
  outline: 1px dashed ${accent};
}

${root} .rb-image-part[aria-pressed="true"] {
  outline: 2px solid ${accent};
  outline-offset: 2px;
}

${root} .rb-image-part:focus-visible {
  outline: ${ring};
  outline-offset: 2px;
  box-shadow: ${halo};
}

${root} .rb-image-part-handle {
  inline-size: 10px;
  block-size: 10px;
  transform: translate(-50%, -50%);
  background: ${accent};
  box-shadow: 0 0 0 1px ${canvas};
  cursor: nwse-resize;
  touch-action: none;
}

${root} .rb-image-draft {
  outline: 2px dashed ${accent};
  box-shadow: 0 0 0 3px ${canvas};
  pointer-events: none;
}

${root} .rb-image-draft[data-cover] {
  background: ${cssToken("--ct-colors-ink")};
}

${root} .rb-image-label-input {
  pointer-events: auto;
  min-inline-size: 6rem;
}

/* A step number beside a block, box or arrow that has a step: a builder
   control over the slide, never drawn into it. */
${root} .rb-changed-corner {
  position: absolute;
  inset-block-start: 4px;
  inset-inline-end: 4px;
  z-index: 2;
}

${root} .rb-changed-marker {
  inline-size: 22px;
  block-size: 22px;
  padding: 0;
  border: 2px solid ${cssToken("--ct-colors-semantic-caution")};
  border-radius: 50%;
  background: ${cssToken("--ct-colors-surface-1")};
  color: ${cssToken("--ct-colors-semantic-caution")};
  font: inherit;
  font-size: 13px;
  font-weight: 700;
  line-height: 18px;
  cursor: pointer;
}

${root} .rb-changed-marker:focus-visible {
  outline: ${ring};
  outline-offset: 1px;
}

${root} .rb-use-new-file {
  position: absolute;
  inset-block-end: 8px;
  inset-inline-start: 50%;
  z-index: 2;
  transform: translateX(-50%);
}

/* Why a diagram is not drawn: at its block's foot, over the slide and never
   in it; clicks pass through to the block's controls. */
${root} .rb-canvas-faults {
  position: absolute;
  inset: 0;
  pointer-events: none;
}

${root} .rb-canvas-fault {
  position: absolute;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  padding: 4px;
  box-sizing: border-box;
}

${root} .rb-canvas-fault-text {
  margin: 0;
  max-inline-size: 100%;
  padding: 2px ${cssToken("--ct-spacing-xs")};
  border: 1px solid ${cssToken("--ct-colors-semantic-caution")};
  border-radius: ${cssToken("--ct-component-button-quiet-rounded")};
  background: ${canvas};
  color: ${cssToken("--ct-colors-ink")};
  font-size: ${cssToken("--ct-typography-metadata-fontSize")};
  overflow-wrap: anywhere;
}

${root} .rb-step-badge {
  position: absolute;
  min-inline-size: 18px;
  block-size: 18px;
  padding: 0 5px;
  transform: translate(-50%, -50%);
  border: 1px solid ${canvas};
  border-radius: 9px;
  background: ${accent};
  color: ${cssToken("--ct-colors-on-accent")};
  font-size: 11px;
  font-weight: 600;
  line-height: 16px;
  text-align: center;
  font-variant-numeric: tabular-nums;
  pointer-events: none;
}

${root} .rb-drawing-connector {
  position: absolute;
  inline-size: 10px;
  block-size: 10px;
  transform: translate(-50%, -50%);
  border: 2px solid ${canvas};
  border-radius: 50%;
  background: ${accent};
  cursor: crosshair;
  pointer-events: auto;
  touch-action: none;
}

${root} .rb-drawing-link {
  position: absolute;
  inset: 0;
  inline-size: 100%;
  block-size: 100%;
  overflow: visible;
  pointer-events: none;
}

${root} .rb-drawing-link line {
  stroke: ${accent};
  stroke-width: 2;
  stroke-dasharray: 4 3;
}

${root} .rb-drawing-label-input {
  position: absolute;
  margin: 0;
  pointer-events: auto;
}

${root} .rb-canvas-title-input {
  min-block-size: 32px;
}

${root} .rb-canvas-text-editor {
  inset-inline: 0;
  inset-block-start: 0;
  inline-size: 100%;
  block-size: 100%;
  min-block-size: 96px;
  resize: none;
}

${root} .rb-canvas-boundary {
  z-index: 1;
  touch-action: none;
}

${root} .rb-canvas-boundary--column {
  cursor: col-resize;
}

${root} .rb-canvas-boundary--row {
  cursor: row-resize;
}

${root} .rb-canvas-boundary::after {
  content: "";
  position: absolute;
  background: ${cssToken("--ct-colors-canvas")};
  opacity: 0;
}

${root} .rb-canvas-boundary--column::after {
  inset-block: 0;
  inset-inline-start: calc(50% - 1px);
  inline-size: 3px;
}

${root} .rb-canvas-boundary--row::after {
  inset-inline: 0;
  inset-block-start: calc(50% - 1px);
  block-size: 3px;
}

${root} .rb-canvas-boundary:hover::after,
${root} .rb-canvas-boundary[data-active]::after {
  opacity: 1;
}

${root} .rb-canvas-crop {
  z-index: 2;
  pointer-events: none;
}

${root} .rb-canvas-crop[data-active] {
  outline: 2px dashed ${accent};
  outline-offset: 0;
  box-shadow: 0 0 0 3px ${canvas};
}

${root} .rb-canvas-crop-handle {
  pointer-events: auto;
  touch-action: none;
}

${root} .rb-canvas-crop-handle[data-crop-handle^="top"] {
  top: -5px;
}

${root} .rb-canvas-crop-handle[data-crop-handle^="bottom"] {
  bottom: -5px;
}

${root} .rb-canvas-crop-handle[data-crop-handle$="left"] {
  left: -5px;
}

${root} .rb-canvas-crop-handle[data-crop-handle$="right"] {
  right: -5px;
}

${root} .rb-canvas-crop-handle[data-crop-handle="top"],
${root} .rb-canvas-crop-handle[data-crop-handle="bottom"] {
  left: 5px;
  right: 5px;
  height: 10px;
  cursor: ns-resize;
}

${root} .rb-canvas-crop-handle[data-crop-handle="left"],
${root} .rb-canvas-crop-handle[data-crop-handle="right"] {
  top: 5px;
  bottom: 5px;
  width: 10px;
  cursor: ew-resize;
}

${root} .rb-canvas-crop-handle[data-crop-handle*="-"] {
  width: 10px;
  height: 10px;
  background: ${accent};
  box-shadow: 0 0 0 1px ${canvas};
}

${root} .rb-canvas-crop-handle[data-crop-handle="top-left"],
${root} .rb-canvas-crop-handle[data-crop-handle="bottom-right"] {
  cursor: nwse-resize;
}

${root} .rb-canvas-crop-handle[data-crop-handle="top-right"],
${root} .rb-canvas-crop-handle[data-crop-handle="bottom-left"] {
  cursor: nesw-resize;
}

${root} .rb-canvas-crop-handle:not([data-crop-handle*="-"])::after {
  content: "";
  position: absolute;
  background: ${accent};
  box-shadow: 0 0 0 1px ${canvas};
}

${root} .rb-canvas-crop-handle[data-crop-handle="top"]::after,
${root} .rb-canvas-crop-handle[data-crop-handle="bottom"]::after {
  top: 3px;
  left: calc(50% - 10px);
  width: 20px;
  height: 4px;
}

${root} .rb-canvas-crop-handle[data-crop-handle="left"]::after,
${root} .rb-canvas-crop-handle[data-crop-handle="right"]::after {
  left: 3px;
  top: calc(50% - 10px);
  width: 4px;
  height: 20px;
}

${root} .rb-canvas-drop {
  z-index: 3;
  block-size: 3px;
  background: ${cssToken("--ct-colors-accent")};
  box-shadow: 0 0 0 1px ${cssToken("--ct-colors-canvas")};
  pointer-events: none;
}

${root} .rb-canvas-notes {
  flex: none;
  display: flex;
  flex-direction: column;
}

/* Two lines while the slide has the analyst's attention; more while typing. */
${root} .rb-canvas-notes-text {
  min-block-size: 0;
  block-size: calc(2lh + 2 * ${cssToken("--ct-spacing-xs")} + 2px);
  resize: none;
  transition: block-size 120ms ease-out;
}

${root} .rb-canvas-notes-text:focus {
  block-size: calc(8lh + 2 * ${cssToken("--ct-spacing-xs")} + 2px);
}

@media (prefers-reduced-motion: reduce) {
  ${root} .rb-canvas-notes-text {
    transition: none;
  }
}
`;
