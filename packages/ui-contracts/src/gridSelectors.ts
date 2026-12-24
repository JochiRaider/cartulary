import {
  dataTestIdPrefixSelector,
  encodeSelectorSegment,
  requireFieldKey,
  requireRecordId,
} from "./selectorCore";
import { viewFirstTestId, viewScopedTestId } from "./viewSchemaSelectors";

export const gridRowVersionAttribute = "data-grid-row-version";

/**
 * On a grid cell: its primary semantic state. `pending`, `invalid` and
 * `conflicted` are the unsaved-work states of a committed cell whose editor has
 * closed.
 */
export const gridCellPrimaryStateAttribute = "data-grid-primary-state";

export function workbookGridEditorTestId(
  recordId: string,
  fieldKey: string,
): string {
  return `grid-editor-${requireRecordId(recordId)}-${requireFieldKey(fieldKey)}`;
}

/** Scoped to a mounted semantic data row; independent of record-ID encoding. */
export function gridFieldCellSelector(fieldKey: string): string {
  return `[data-grid-field-key="${requireFieldKey(fieldKey)}"]`;
}

export function gridScrollportClassName(): string {
  return "cartulary-grid-scrollport";
}

export function gridScrollportSelector(): string {
  return `.${gridScrollportClassName()}`;
}

/**
 * Class of a text control that edits a whole grid cell in place: an input, a
 * one-row textarea or a single-value select. The grid adapter's stylesheet
 * gives it the cell's box, so its text keeps the position of the read state.
 * Such a control carries no box style of its own.
 */
export function gridCellEditorControlClassName(): string {
  return "cartulary-grid-cell-editor-control";
}

/** Class of the icon drawn at the inline end of a select that edits a cell. */
export function gridCellEditorIndicatorClassName(): string {
  return "cartulary-grid-cell-editor-indicator";
}

export function gridFillHandleSelector(): string {
  return '[data-cartulary-fill-handle="true"]';
}

export function gridActionsHeaderTestId(viewSchemaId: string): string {
  return viewFirstTestId(viewSchemaId, "actions-header");
}

export function gridRowGutterTestId(
  viewSchemaId: string,
  recordId: string,
): string {
  return viewFirstTestId(
    viewSchemaId,
    `row-gutter-${requireRecordId(recordId)}`,
  );
}

/**
 * Scope this selector through `gridShellTestId(surface)` when targeting
 * workbook rows. Do not rely on raw table markup or renderer classes.
 */
export function gridSavedRowsSelector(): string {
  return '[role="row"][data-grid-record-id]:not([data-grid-record-id=""])';
}

/**
 * Scope these selectors through an owner grid shell. They describe adapter-
 * owned semantic data rows and cells without exposing vendor classes or
 * positional coordinates.
 */
export function gridDataRowsSelector(): string {
  return '[role="row"][data-cartulary-grid-row-kind="data"]';
}

export function gridDataCellsSelector(): string {
  return `${gridDataRowsSelector()} [role="gridcell"]`;
}

/**
 * Scope this selector through `gridShellTestId(surface)` when targeting the
 * workbook draft row. Do not rely on raw table markup or renderer classes.
 */
export function gridDraftRowSelector(): string {
  return '[role="row"][data-cartulary-grid-draft-row="true"]';
}

export function gridSortHeaderTestId(
  viewSchemaId: string,
  fieldKey: string,
): string {
  return viewFirstTestId(viewSchemaId, `sort-${requireFieldKey(fieldKey)}`);
}

export function gridFilterFieldTestId(viewSchemaId: string): string {
  return viewFirstTestId(viewSchemaId, "filter-field");
}

export function gridFilterValueTestId(viewSchemaId: string): string {
  return viewFirstTestId(viewSchemaId, "filter-value");
}

export function gridFilterApplyTestId(viewSchemaId: string): string {
  return viewFirstTestId(viewSchemaId, "filter-apply");
}

export function gridGroupingSelectTestId(viewSchemaId: string): string {
  return viewFirstTestId(viewSchemaId, "group-by");
}

export function gridGroupRowTestId(
  viewSchemaId: string,
  fieldKey: string,
  value: string,
): string {
  return `${gridGroupRowPrefix(viewSchemaId, fieldKey)}${encodeSelectorSegment(value, "group value")}`;
}

function gridGroupRowPrefix(viewSchemaId: string, fieldKey: string): string {
  return `${viewFirstTestId(viewSchemaId, `group-${requireFieldKey(fieldKey)}`)}-`;
}

export function gridGroupRowsSelector(
  viewSchemaId: string,
  fieldKey: string,
): string {
  return dataTestIdPrefixSelector(gridGroupRowPrefix(viewSchemaId, fieldKey));
}

/**
 * Scope this selector through an owner grid shell. Group rows are semantic
 * treegrid parents; bucket-specific identity remains with the existing
 * owner-built test ID or an accessible locator.
 */
export function gridGroupRowSelector(expanded?: boolean): string {
  const expansionSelector =
    expanded === undefined
      ? "[aria-expanded]"
      : `[aria-expanded="${String(expanded)}"]`;
  return `[role="row"][aria-level="1"]${expansionSelector}`;
}

export function gridRowTestId(viewSchemaId: string, recordId: string): string {
  return `${viewScopedTestId("grid-row", viewSchemaId)}-${requireRecordId(recordId)}`;
}
