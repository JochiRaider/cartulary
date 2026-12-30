import type { GridColumn, GridDataRow } from "@cartulary/grid-adapter";
import {
  gridRowGutterTestId,
  gridRowTestId,
  gridSortHeaderTestId,
} from "@cartulary/ui-contracts";
import {
  type NormalizedViewRowV1,
  normalizeViewRowV1,
  resolveHeaderSortFieldKey,
  type ViewContract,
  type ViewFieldContract,
} from "@cartulary/view-contracts";
import type { ReactNode } from "react";
import type { WorkbookRowObservation } from "../query/WorkbookQueryRow";
import { preserveWorkbookRowObservation } from "../query/workbookRowObservation";

export type WorkbookViewApiCell = {
  value: unknown;
  /** Label of the record, or name of the user, a single reference names. */
  display_text?: string;
  /** Base surface of that record. */
  view_schema_id?: string;
};

export type WorkbookViewApiRow = {
  readonly observation?: WorkbookRowObservation;
  record_id: string;
  row_version: number;
  cells: Record<string, WorkbookViewApiCell>;
  group_values?: Record<string, unknown>;
  view_schema_id?: string;
};

function materializeViewRowCells(
  cells: NormalizedViewRowV1["cells"],
): Record<string, WorkbookViewApiCell> {
  return Object.fromEntries(
    Object.entries(cells).map(([fieldKey, cell]) => [
      fieldKey,
      // The cell is already normalized: keep its reference members.
      { ...cell },
    ]),
  );
}

function materializeWorkbookViewRow(
  normalized: NormalizedViewRowV1,
): WorkbookViewApiRow {
  return {
    record_id: normalized.recordId,
    row_version: normalized.rowVersion,
    view_schema_id: normalized.viewSchemaId,
    cells: materializeViewRowCells(normalized.cells),
    ...(normalized.groupValues === undefined
      ? {}
      : { group_values: { ...normalized.groupValues } }),
  };
}

export function normalizeWorkbookViewRows(
  contract: ViewContract,
  rows: readonly unknown[],
  source: string,
): WorkbookViewApiRow[] {
  return rows.map((row, index) =>
    preserveWorkbookRowObservation(
      row,
      materializeWorkbookViewRow(
        normalizeViewRowV1(contract, row, `${source} rows[${index}]`),
      ),
    ),
  );
}

export function workbookGridRows<Row>({
  getRecordId,
  getRowVersion,
  rows,
  surface,
  renderGutter,
}: {
  readonly getRecordId: (row: Row) => string;
  readonly getRowVersion: (row: Row) => number;
  readonly rows: readonly Row[];
  readonly surface: string;
  readonly renderGutter?:
    | ((recordId: string, ordinal: string) => ReactNode)
    | undefined;
}): readonly GridDataRow<Row>[] {
  return rows.map((row, index) => {
    const recordId = getRecordId(row);
    return {
      kind: "data" as const,
      mutationIdentity: {
        kind: "core_row_version" as const,
        baseRowVersion: getRowVersion(row),
      },
      rowIdentity: { kind: "core_record" as const, recordId },
      data: row,
      ...(renderGutter === undefined
        ? {}
        : {
            gutterContent: renderGutter(recordId, String(index + 1)),
            gutterTestId: gridRowGutterTestId(surface, recordId),
          }),
      testId: gridRowTestId(surface, recordId),
    };
  });
}

export function workbookContractColumns<Row>({
  contract,
  surface,
  widthForField,
}: {
  readonly contract: ViewContract;
  readonly surface: string;
  readonly widthForField?: (field: ViewFieldContract) => number;
}): readonly GridColumn<Row>[] {
  return contract.fields.map((field) => ({
    fieldKey: field.fieldKey,
    headerTestId: gridSortHeaderTestId(surface, field.fieldKey),
    label: field.label,
    width: widthForField?.(field) ?? 220,
    renderCell: () => null,
    sortableFieldKey: resolveHeaderSortFieldKey(contract, field.fieldKey),
  }));
}
