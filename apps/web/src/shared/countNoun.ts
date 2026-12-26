/**
 * A count with its noun in the right number: `0 tables`, `1 table`,
 * `2 vertices`. English has no one rule for a plural, so the caller gives
 * both forms.
 */
export function countNoun(
  count: number,
  singular: string,
  plural: string,
): string {
  return `${count} ${count === 1 ? singular : plural}`;
}
