import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";

function canonical(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(canonical);
  if (value !== null && typeof value === "object")
    return Object.fromEntries(
      Object.entries(value)
        .sort(([a], [b]) => a.localeCompare(b))
        .map(([key, item]) => [key, canonical(item)]),
    );
  return value ?? null;
}
/** Whether the row's saved cell holds this value; false for an unknown cell. */
export function workbookSavedValueIs(
  row: WorkbookQueryRow,
  field: string,
  value: unknown,
): boolean {
  const cell = row.cells[field];
  return (
    cell !== undefined &&
    JSON.stringify(canonical(cell.value)) === JSON.stringify(canonical(value))
  );
}
export function workbookSavedFieldEqual(
  a: WorkbookQueryRow,
  b: WorkbookQueryRow,
  field: string,
): boolean {
  return (
    JSON.stringify(canonical(a.cells[field]?.value)) ===
    JSON.stringify(canonical(b.cells[field]?.value))
  );
}
