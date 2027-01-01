import {
  type CartularyDesignTokenVarName,
  cartularyDesignTokenReference as token,
  workbookLayoutMetrics,
} from "@cartulary/ui-contracts";
import type { HTMLAttributes, ReactNode } from "react";
import { FieldLabel } from "../shared/controls/controls";

export const networkFlowChromeRootClassName = "network-flow-chrome";

/**
 * The workspace body's rows that are placed by number: the query band's row,
 * and the work area's row after it. The rows before them fill in order. The
 * body has one column, and what is placed by row names it: the band and the
 * work area may share a row, and an item placed by row alone would move to a
 * second column to avoid the other.
 */
export const networkFlowWorkspaceRows = { query: 4, workArea: 5 } as const;

export function NetworkFlowField({
  children,
  className,
  error,
  errorId,
  help,
  helpId,
  htmlFor,
  label,
}: {
  readonly children: ReactNode;
  readonly className?: string;
  readonly error?: string | number | undefined;
  readonly errorId?: string;
  readonly help?: string | number | undefined;
  readonly helpId?: string;
  readonly htmlFor: string;
  readonly label: ReactNode;
}) {
  return (
    <div className={joinClassNames("network-flow-field", className)}>
      <FieldLabel htmlFor={htmlFor}>{label}</FieldLabel>
      {children}
      {help ? (
        <span className="network-flow-field__help" id={helpId}>
          {help}
        </span>
      ) : null}
      {error ? (
        <span className="network-flow-field__error" id={errorId}>
          <span aria-hidden="true">!</span> {error}
        </span>
      ) : null}
    </div>
  );
}

export function NetworkFlowActionGroup({
  className,
  ...props
}: HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      {...props}
      className={joinClassNames("network-flow-action-group", className)}
    />
  );
}

export function NetworkFlowChromeStyles() {
  return <style>{networkFlowChromeCssText}</style>;
}

function cssToken(name: CartularyDesignTokenVarName): string {
  return token(name);
}

function joinClassNames(
  ...names: ReadonlyArray<string | false | null | undefined>
): string {
  return names.filter(Boolean).join(" ");
}

/**
 * A query band closed to its first row (Design §13.1). The band then also
 * covers the work-area row, without taking pointer input there, and its
 * opened fields are placed in that row over the work area, scrolling inside
 * it. Nothing here is positioned, so the filter editor keeps the workspace
 * body as the box it is placed in.
 */
function closedQueryBandRules(band: string): string {
  return `
  ${band} {
    grid-area: ${networkFlowWorkspaceRows.query} / 1 / span 2;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: subgrid;
    gap: 0;
    border: 0;
    padding: 0;
    background: none;
    pointer-events: none;
    z-index: 1;
  }

  ${band} > .network-flow-query-meta,
  ${band} > .network-flow-query-fields {
    border-block-end: ${cssToken("--ct-border-hairline")};
    padding: ${cssToken("--ct-spacing-sm")} ${cssToken("--ct-spacing-md")};
    background: ${cssToken("--ct-colors-surface-2")};
    pointer-events: auto;
  }

  ${band} > .network-flow-query-meta {
    grid-row: 1;
  }

  /* The row names the applied query; the selected tab names its table. */
  ${band} .network-flow-query-scope {
    display: none;
  }

  ${band} > .network-flow-query-fields {
    grid-row: 2;
    align-self: start;
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(13rem, 100%), 1fr));
    align-items: end;
    gap: ${cssToken("--ct-spacing-sm")};
    max-block-size: 100%;
    overflow: auto;
    box-shadow: ${cssToken("--ct-elevation-popover")};
  }

  ${band} > .network-flow-query-fields:not([data-open]) {
    display: none;
  }

  ${band} .network-flow-query-command {
    display: inline-flex;
  }
`;
}

export const networkFlowChromeCssText = `
.${networkFlowChromeRootClassName} {
  color: ${cssToken("--ct-colors-ink")};
  font-family: ${cssToken("--ct-typography-ui-fontFamily")};
}

.${networkFlowChromeRootClassName} *,
.${networkFlowChromeRootClassName} *::before,
.${networkFlowChromeRootClassName} *::after {
  box-sizing: border-box;
}

/* The control layer paints buttons, tabs, list entries and fields. These
   rules are layout only: a command is at least 32 px tall. */
.${networkFlowChromeRootClassName} :is([data-ct-control="button"], [data-ct-control="icon_button"], [data-ct-control="tab"]) {
  min-block-size: 32px;
  white-space: nowrap;
}

.${networkFlowChromeRootClassName} [data-ct-control="icon_button"] {
  min-inline-size: 32px;
}

/* The saved result viewer's list of saved graphs is a narrow column beside
   the result (Design §13.1). A command in it wraps its label rather than run
   past the column's edge. */
.${networkFlowChromeRootClassName} .network-flow-saved-list [data-ct-control="button"] {
  white-space: normal;
}

/* The control layer names a choice and leaves its box to its owner. */
.${networkFlowChromeRootClassName} [data-ct-choice] {
  inline-size: 16px;
  block-size: 16px;
  margin: 0;
}

.${networkFlowChromeRootClassName} [data-ct-choice]:disabled {
  filter: grayscale(1);
  cursor: not-allowed;
}

.${networkFlowChromeRootClassName} .network-flow-field {
  min-inline-size: 0;
  display: grid;
  align-content: start;
  gap: ${cssToken("--ct-spacing-xs")};
}

.${networkFlowChromeRootClassName} .network-flow-field__help {
  color: ${cssToken("--ct-colors-ink-subtle")};
  overflow-wrap: anywhere;
}

.${networkFlowChromeRootClassName} .network-flow-field__error {
  color: ${cssToken("--ct-colors-semantic-destructive")};
  font-weight: 600;
  overflow-wrap: anywhere;
}

.${networkFlowChromeRootClassName} .network-flow-action-group,
.${networkFlowChromeRootClassName} .network-flow-pagination {
  min-inline-size: 0;
  display: flex;
  align-items: center;
  gap: ${cssToken("--ct-spacing-sm")};
  flex-wrap: wrap;
}

.${networkFlowChromeRootClassName} .network-flow-action-group {
  justify-content: flex-end;
}

/* A view's query band sits in the workspace's query row, above the work
   area. Its fields are laid out with its first row, as one grid. */
.${networkFlowChromeRootClassName} .network-flow-query-band {
  grid-area: ${networkFlowWorkspaceRows.query} / 1;
  min-inline-size: 0;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(13rem, 100%), 1fr));
  align-items: end;
  gap: ${cssToken("--ct-spacing-sm")};
  border-block-end: ${cssToken("--ct-border-hairline")};
  padding: ${cssToken("--ct-spacing-sm")} ${cssToken("--ct-spacing-md")};
  background: ${cssToken("--ct-colors-surface-2")};
}

.${networkFlowChromeRootClassName} .network-flow-query-fields {
  display: contents;
}

.${networkFlowChromeRootClassName} .network-flow-query-command {
  display: none;
}

.${networkFlowChromeRootClassName} .network-flow-query-band .network-flow-action-group {
  align-self: end;
}

.${networkFlowChromeRootClassName} .network-flow-inline-fields {
  min-inline-size: 0;
  display: grid;
  grid-template-columns: minmax(7rem, auto) minmax(8rem, 1fr);
  gap: ${cssToken("--ct-spacing-xs")};
}

.${networkFlowChromeRootClassName} .network-flow-advanced {
  min-inline-size: 0;
}

/* The filter editor is placed from its summary, in the workspace body, which
   ends where the status strip starts: no rule here knows the strip. It opens
   under the summary at its own height. When that does not fit, it takes the
   side of the summary with more room and scrolls inside. */
.${networkFlowChromeRootClassName} .network-flow-advanced--filters > summary {
  anchor-name: --network-flow-filter-summary;
}

.${networkFlowChromeRootClassName} .network-flow-popover.network-flow-advanced__editor {
  position: absolute;
  position-anchor: --network-flow-filter-summary;
  position-area: block-end span-all;
  position-try-fallbacks: --network-flow-filter-editor-under, --network-flow-filter-editor-over;
  position-try-order: most-block-size;
  inset-inline: max(${cssToken("--ct-spacing-lg")}, calc((100% - 50rem) / 2));
  justify-self: stretch;
  margin-block: ${cssToken("--ct-spacing-xs")};
  box-sizing: border-box;
  max-inline-size: none;
  max-block-size: 34rem;
  z-index: 4;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(11rem, 100%), 1fr));
  align-items: end;
  gap: ${cssToken("--ct-spacing-sm")};
}

/* The band's first row: what is applied, and the command that opens the
   controls where they are closed. The command keeps its place at the end.
   What leads the row, such as the Graph view's own tablist, shares it while
   the row keeps a stated inline size beside it, and stands over it otherwise.
   The size is stated, so that what is applied does not move the row. */
.${networkFlowChromeRootClassName} .network-flow-query-meta {
  grid-column: 1 / -1;
  min-inline-size: 0;
  display: flex;
  flex-wrap: wrap;
  gap: ${cssToken("--ct-spacing-sm")};
  align-items: center;
}
.${networkFlowChromeRootClassName} .network-flow-query-row {
  flex: 1 1 36rem;
  min-inline-size: 0;
  margin: 0;
  display: flex;
  gap: ${cssToken("--ct-spacing-sm")};
  align-items: center;
}
.${networkFlowChromeRootClassName} .network-flow-query-summary {
  flex: 1 1 0;
  min-inline-size: 0;
  display: flex;
  flex-wrap: wrap;
  gap: ${cssToken("--ct-spacing-sm")};
  align-items: baseline;
}
.${networkFlowChromeRootClassName} .network-flow-query-summary > details {
  margin-inline-start: auto;
}
/* Design §13.1: the Graph view's row is one line. Its parts keep their own
   sizes, and the applied graph scope is cut short where the line has less
   room than the row needs. */
.${networkFlowChromeRootClassName} .network-flow-query-band--closed .network-flow-query-summary {
  flex: 1 1 auto;
  flex-wrap: nowrap;
}
.${networkFlowChromeRootClassName} .network-flow-query-band--closed .network-flow-query-summary > * {
  flex: none;
}
.${networkFlowChromeRootClassName} .network-flow-query-band--closed .network-flow-query-summary > .network-flow-applied-graph-query {
  flex: 0 1 auto;
  min-inline-size: 0;
}
.${networkFlowChromeRootClassName} .network-flow-query-command {
  flex: none;
}
/* A refused query's reason, under the row and as wide as the band. */
.${networkFlowChromeRootClassName} .network-flow-query-issues {
  flex: 1 0 100%;
  min-inline-size: 0;
  display: flex;
  flex-wrap: wrap;
  column-gap: ${cssToken("--ct-spacing-sm")};
  overflow-wrap: anywhere;
}
.${networkFlowChromeRootClassName} .network-flow-query-issues > p {
  margin: 0;
}
/* The applied graph scope and aggregation: the scope gives way, and the
   aggregation after it stays whole. */
.${networkFlowChromeRootClassName} .network-flow-applied-graph-query {
  min-inline-size: 0;
  display: flex;
  gap: ${cssToken("--ct-spacing-xs")};
  overflow: hidden;
  white-space: nowrap;
}
.${networkFlowChromeRootClassName} .network-flow-applied-graph-query > :last-child {
  flex: none;
}
.${networkFlowChromeRootClassName} .network-flow-endpoint-input {
  display: grid;
  grid-template-columns: minmax(5rem, 0.8fr) minmax(6rem, 1.2fr);
  gap: ${cssToken("--ct-spacing-xs")};
}
.${networkFlowChromeRootClassName} .network-flow-query-feedback,
.${networkFlowChromeRootClassName} .network-flow-graph-query-controls,
.${networkFlowChromeRootClassName} .network-flow-applied-query {
  grid-column: 1 / -1;
  overflow-wrap: anywhere;
}

.${networkFlowChromeRootClassName} .network-flow-graph-query-controls,
.${networkFlowChromeRootClassName} .network-flow-predicate-editor {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(13rem, 100%), 1fr));
  gap: ${cssToken("--ct-spacing-sm")};
  align-items: end;
}

.${networkFlowChromeRootClassName} .network-flow-graph-query-controls fieldset {
  display: flex;
  flex-wrap: wrap;
  gap: ${cssToken("--ct-spacing-sm")};
}

.${networkFlowChromeRootClassName} .network-flow-graph-query-controls label {
  display: inline-flex;
  gap: ${cssToken("--ct-spacing-xs")};
  align-items: center;
}

/* The two placements the editor falls back to: the room on one side of its
   summary, with what does not fit scrolling inside. */
@position-try --network-flow-filter-editor-under {
  position-area: block-end span-all;
  max-block-size: min(34rem, calc(100% - 2 * ${cssToken("--ct-spacing-xs")}));
}

@position-try --network-flow-filter-editor-over {
  position-area: block-start span-all;
  max-block-size: min(34rem, calc(100% - 2 * ${cssToken("--ct-spacing-xs")}));
}

.${networkFlowChromeRootClassName} .network-flow-advanced__editor > fieldset {
  grid-column: 1 / -1;
  overflow-wrap: anywhere;
  border-block-start: ${cssToken("--ct-border-hairline")};
  padding-block: ${cssToken("--ct-spacing-sm")};
}

.${networkFlowChromeRootClassName} .network-flow-popover {
  max-inline-size: min(50rem, calc(100vw - 2 * ${cssToken("--ct-spacing-lg")}));
  max-block-size: min(34rem, calc(100vh - 2 * ${cssToken("--ct-spacing-lg")}));
  overflow: auto;
  border: ${cssToken("--ct-border-strong")};
  border-radius: ${cssToken("--ct-rounded-md")};
  padding: ${cssToken("--ct-spacing-md")};
  background: ${cssToken("--ct-colors-surface-2")};
  color: ${cssToken("--ct-colors-ink")};
  box-shadow: ${cssToken("--ct-elevation-popover")};
}

.${networkFlowChromeRootClassName} .network-flow-dialog-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1000;
  display: grid;
  place-items: center;
  overflow: auto;
  padding: ${cssToken("--ct-spacing-lg")};
  background: ${cssToken("--ct-colors-overlay-scrim")};
}

.${networkFlowChromeRootClassName} .network-flow-dialog {
  inline-size: min(48rem, 100%);
  max-block-size: calc(100vh - 2 * ${cssToken("--ct-spacing-lg")});
  overflow: auto;
  display: grid;
  gap: ${cssToken("--ct-spacing-md")};
  border: ${cssToken("--ct-border-strong")};
  border-radius: ${cssToken("--ct-rounded-lg")};
  padding: ${cssToken("--ct-spacing-lg")};
  background: ${cssToken("--ct-colors-surface-1")};
  color: ${cssToken("--ct-colors-ink")};
  box-shadow: ${cssToken("--ct-elevation-popover")};
}

.${networkFlowChromeRootClassName} .network-flow-dialog-form {
  min-inline-size: 0;
  display: grid;
  gap: ${cssToken("--ct-spacing-md")};
}

.${networkFlowChromeRootClassName} .network-flow-link-value {
  font-family: ${cssToken("--ct-typography-mono-fontFamily")};
  white-space: normal;
  overflow-wrap: anywhere;
}

.${networkFlowChromeRootClassName} .network-flow-link-targets {
  display: grid;
  gap: ${cssToken("--ct-spacing-xs")};
}

.${networkFlowChromeRootClassName} .network-flow-object-list [data-ct-control] {
  inline-size: 100%;
  min-inline-size: 0;
  justify-content: flex-start;
  text-align: start;
}

.${networkFlowChromeRootClassName} .network-flow-object-label {
  min-inline-size: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* A source column beside its mapping. The columns change with the band, so
   the row's whole layout is this rule and the element carries none. */
.${networkFlowChromeRootClassName} .network-flow-mapping-row {
  min-inline-size: 0;
  display: grid;
  grid-template-columns: minmax(16rem, 1fr) minmax(15rem, 0.8fr);
  align-items: center;
  gap: ${cssToken("--ct-spacing-lg")};
  border-block-end: ${cssToken("--ct-border-hairline")};
  padding: ${cssToken("--ct-spacing-sm")} ${cssToken("--ct-spacing-md")};
}

/* The graph tables scroll inside their panel, and their header stays. */
.${networkFlowChromeRootClassName} .network-flow-graph-table thead th {
  position: sticky;
  inset-block-start: 0;
  z-index: 1;
  background: ${cssToken("--ct-colors-surface-2")};
}

/* The drawing's region fills its cell, whose ancestors clip, so its focus
   ring is drawn inside its edge. The canvas leaves that band free. */
.${networkFlowChromeRootClassName} .network-flow-graph-drawing:focus {
  outline: ${cssToken("--ct-component-focus-ring-border")};
  outline-offset: calc(-1 * ${cssToken("--ct-component-focus-ring-offset")});
}

.${networkFlowChromeRootClassName} .network-flow-list-action {
  min-inline-size: 0;
  display: grid;
  gap: ${cssToken("--ct-spacing-xs")};
}

.${networkFlowChromeRootClassName} .network-flow-status {
  min-inline-size: 0;
  border-inline-start: 3px solid ${cssToken("--ct-colors-semantic-info")};
  padding-inline-start: ${cssToken("--ct-spacing-sm")};
  overflow-wrap: anywhere;
}

.${networkFlowChromeRootClassName} .network-flow-status[data-tone="error"] {
  border-inline-start-color: ${cssToken("--ct-colors-semantic-destructive")};
}

.${networkFlowChromeRootClassName} .network-flow-status[data-tone="stale"] {
  border-inline-start-color: ${cssToken("--ct-colors-semantic-caution")};
}

.${networkFlowChromeRootClassName} .network-flow-mono {
  font-family: ${cssToken("--ct-typography-mono-fontFamily")};
  overflow-wrap: anywhere;
}

.${networkFlowChromeRootClassName} .network-flow-truncate {
  min-inline-size: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* Design §13.1: at compact width, or below base height, the controls above
   the grid can leave it less than its header and three rows. There the query
   controls close to the band's first row. */
@media (width < ${workbookLayoutMetrics(0).narrowMinWidthCssPx}px), (height < ${workbookLayoutMetrics(0).baseMinHeightCssPx}px) {${closedQueryBandRules(
  `.${networkFlowChromeRootClassName} .network-flow-query-band--controls`,
)}}

/* Design §13.1: the Graph view's query controls are closed at every size. */
${closedQueryBandRules(
  `.${networkFlowChromeRootClassName} .network-flow-query-band--closed`,
)}
@media (max-width: 1024px) {
  .${networkFlowChromeRootClassName} .network-flow-field {
    flex: 1 1 12rem;
  }

  .${networkFlowChromeRootClassName} .network-flow-popover.network-flow-advanced__editor {
    inset-inline: ${cssToken("--ct-spacing-lg")};
  }

  .${networkFlowChromeRootClassName} .network-flow-mapping-row {
    grid-template-columns: minmax(0, 1fr) minmax(12rem, 0.8fr);
  }
}

@media (max-width: 768px) {
  .${networkFlowChromeRootClassName} .network-flow-action-group {
    justify-content: flex-start;
  }

  .${networkFlowChromeRootClassName} .network-flow-dialog-backdrop {
    place-items: start center;
    padding: ${cssToken("--ct-spacing-sm")};
  }

  .${networkFlowChromeRootClassName} .network-flow-dialog {
    max-block-size: calc(100vh - 2 * ${cssToken("--ct-spacing-sm")});
    padding: ${cssToken("--ct-spacing-md")};
  }

  .${networkFlowChromeRootClassName} .network-flow-mapping-row {
    grid-template-columns: minmax(0, 1fr);
  }

  .${networkFlowChromeRootClassName} .network-flow-popover.network-flow-advanced__editor {
    inset-inline: ${cssToken("--ct-spacing-sm")};
  }
}
`;
