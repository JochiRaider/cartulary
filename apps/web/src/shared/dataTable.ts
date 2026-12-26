/**
 * The one presentation of a hand-built table: a list of records that is read
 * and not edited in place. A table takes it by class, and the application
 * mounts the rules once.
 *
 * The rules have no specificity, so a rule of the owning surface (a band rule
 * that stacks the cells, a header that stays in view) replaces them without
 * force. What differs from table to table is layout and stays with the table:
 * its least size, whether its columns are fixed, and a column aligned to the
 * end.
 *
 * Cells align on the baseline of their first line, so a cell's text and a
 * command in the same row read as one line. The line between records is the
 * row's, so a band rule that stacks a row's cells keeps one line a record.
 */
export const dataTableClassName = "ct-data-table";
/** A cell whose value is an address, an identifier or a count. */
export const dataTableTechnicalCellClassName = "ct-data-table__technical";

export const dataTableCssText = `
:where(.${dataTableClassName}) {
  inline-size: 100%;
  border-collapse: collapse;
}
:where(.${dataTableClassName}) :where(tr) {
  border-block-end: var(--ct-border-hairline);
}
:where(.${dataTableClassName}) :where(th, td) {
  padding: var(--ct-spacing-sm);
  font-weight: inherit;
  text-align: start;
  vertical-align: baseline;
  overflow-wrap: break-word;
}
:where(.${dataTableClassName}) :where(thead th) {
  color: var(--ct-colors-ink-muted);
  font-size: var(--ct-typography-compact-metadata-fontSize);
  font-weight: var(--ct-typography-compact-metadata-fontWeight);
  line-height: var(--ct-typography-compact-metadata-lineHeight);
  vertical-align: bottom;
}
:where(.${dataTableClassName}) :where(caption) {
  padding-block: var(--ct-spacing-sm);
  font-weight: var(--ct-typography-compact-metadata-fontWeight);
  text-align: start;
}
:where(.${dataTableTechnicalCellClassName}) {
  font-family: var(--ct-typography-mono-fontFamily);
  font-variant-numeric: tabular-nums;
}
`;
