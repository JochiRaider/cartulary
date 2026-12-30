import {
  isRecordReferenceField,
  type ViewContract,
} from "@cartulary/view-contracts";
import { genericCellLabelForCell } from "../models/genericWorkbookModel";
import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";

/**
 * How the inspector words the saved value of a field: which of the empty
 * states it is in, or the text the value reads as. A reference reads as the
 * label of the record or user it names, never as an identifier.
 */
export function inspectorSavedCellText(
  contract: ViewContract,
  fieldKey: string,
  cell: WorkbookQueryRow["cells"][string] | undefined,
): string {
  const field = contract.fieldMap[fieldKey];
  const value = cell?.value;
  if (value === undefined) return "Not loaded";
  if (value === null) return "Not set";
  if (value === "") return "Empty text";
  if (typeof value === "boolean") return value ? "True" : "False";
  return typeof value === "string" &&
    field?.readKind === "text" &&
    !isRecordReferenceField(field)
    ? value
    : genericCellLabelForCell(contract.viewSchemaId, fieldKey, cell);
}
