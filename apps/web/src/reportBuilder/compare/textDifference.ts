// What differs between two texts (Design §13.2): the words, or the lines, of
// each that the other lacks, as runs of the text itself, so each side shows
// its whole text with marks on it. This module is the one place that imports
// the comparison library.

import { diffArrays } from "diff";

/** A stretch of one text; marked when the other text lacks it. */
export interface TextRun {
  readonly text: string;
  readonly marked: boolean;
}

/** Two texts, each whole and in order, with what the other lacks marked. */
export interface TextDifference {
  readonly before: readonly TextRun[];
  readonly after: readonly TextRun[];
}

/**
 * What is compared: a word is a run of characters that are not white space,
 * so a host name, a path or an address is one word; a line is a line that
 * holds such a character. White space between two units is never marked for
 * itself.
 */
export type DifferenceUnit = "words" | "lines";

/**
 * The edits a comparison looks for among the units both texts hold. Its work
 * grows with the square of the edits, and two long texts of unlike order
 * would otherwise hold the page for seconds. Past this many, the texts are
 * alike only at their start and end, and the stretch between is marked whole
 * on both sides.
 */
export const differenceBudget = 1000;

interface Unit {
  readonly text: string;
  readonly start: number;
  readonly end: number;
}

function words(text: string): Unit[] {
  return Array.from(text.matchAll(/\S+/gu), (match) => ({
    text: match[0],
    start: match.index,
    end: match.index + match[0].length,
  }));
}

function lines(text: string): Unit[] {
  const units: Unit[] = [];
  let start = 0;
  while (start <= text.length) {
    const next = text.indexOf("\n", start);
    const end = next === -1 ? text.length : next;
    const line = text.slice(start, end);
    if (/\S/u.test(line)) units.push({ text: line, start, end });
    start = end + 1;
  }
  return units;
}

/** For each unit of each list, whether the other list lacks it. */
function lacked(
  before: readonly string[],
  after: readonly string[],
): { readonly before: boolean[]; readonly after: boolean[] } {
  const marks = {
    before: before.map(() => false),
    after: after.map(() => false),
  };
  const shorter = Math.min(before.length, after.length);
  let head = 0;
  while (head < shorter && before[head] === after[head]) head += 1;
  let tail = 0;
  while (
    tail < shorter - head &&
    before[before.length - 1 - tail] === after[after.length - 1 - tail]
  )
    tail += 1;
  // Between the common start and end, a unit the other side holds nowhere is
  // lacked whatever the order, so only the rest is compared in order.
  const between = (list: readonly string[]) =>
    list.slice(head, list.length - tail);
  const held = {
    before: new Set(between(before)),
    after: new Set(between(after)),
  };
  const shared = (
    list: readonly string[],
    other: ReadonlySet<string>,
    mark: boolean[],
  ) => {
    const indexes: number[] = [];
    for (let index = head; index < list.length - tail; index += 1)
      if (other.has(list[index] as string)) indexes.push(index);
      else mark[index] = true;
    return indexes;
  };
  const left = shared(before, held.after, marks.before);
  const right = shared(after, held.before, marks.after);
  if (left.length === 0) return marks;
  const changes = diffArrays(
    left.map((index) => before[index] as string),
    right.map((index) => after[index] as string),
    { maxEditLength: differenceBudget },
  );
  if (changes === undefined) {
    for (const index of left) marks.before[index] = true;
    for (const index of right) marks.after[index] = true;
    return marks;
  }
  let l = 0;
  let r = 0;
  for (const change of changes) {
    if (change.removed)
      for (const index of left.slice(l, l + change.count))
        marks.before[index] = true;
    if (change.added)
      for (const index of right.slice(r, r + change.count))
        marks.after[index] = true;
    if (!change.added) l += change.count;
    if (!change.removed) r += change.count;
  }
  return marks;
}

// Marked units that follow one another are one run, with the white space
// between them.
function runs(
  text: string,
  units: readonly Unit[],
  marked: readonly boolean[],
): TextRun[] {
  const out: TextRun[] = [];
  let at = 0;
  for (let index = 0; index < units.length; index += 1) {
    if (!marked[index]) continue;
    let last = index;
    while (marked[last + 1]) last += 1;
    const start = (units[index] as Unit).start;
    const end = (units[last] as Unit).end;
    if (start > at) out.push({ text: text.slice(at, start), marked: false });
    out.push({ text: text.slice(start, end), marked: true });
    at = end;
    index = last;
  }
  if (at < text.length) out.push({ text: text.slice(at), marked: false });
  return out;
}

/** Both texts whole, with the words or lines of each that the other lacks. */
export function textDifference(
  before: string,
  after: string,
  unit: DifferenceUnit,
): TextDifference {
  const split = unit === "words" ? words : lines;
  const left = split(before);
  const right = split(after);
  const marks = lacked(
    left.map((item) => item.text),
    right.map((item) => item.text),
  );
  return {
    before: runs(before, left, marks.before),
    after: runs(after, right, marks.after),
  };
}
