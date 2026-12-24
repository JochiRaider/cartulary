/**
 * A text area shows and reports its text with line feeds only, whatever line
 * endings the value it was given holds. Stored text may hold carriage
 * returns, and an edit elsewhere in the value must leave them as they are.
 * These two functions are the whole relation between a stored value and the
 * text of the text area that edits it.
 */

/** The text a text area shows and reports for a stored value. */
export function textAreaText(stored: string): string {
  return stored.includes("\r") ? stored.replace(/\r\n?/gu, "\n") : stored;
}

/**
 * The stored value after an edit in its text area: the stored value with only
 * the span the edit changed taken from the text area. The result always reads
 * in a text area as `edited`.
 */
export function storedTextAfterEdit(stored: string, edited: string): string {
  if (!stored.includes("\r")) return edited;
  const shown = textAreaText(stored);
  if (shown === edited) return stored;
  const shortest = Math.min(shown.length, edited.length);
  let kept = 0;
  while (kept < shortest && shown[kept] === edited[kept]) kept++;
  let keptAfter = 0;
  while (
    keptAfter < shortest - kept &&
    shown[shown.length - 1 - keptAfter] ===
      edited[edited.length - 1 - keptAfter]
  )
    keptAfter++;
  const tail = stored.slice(storedOffset(stored, shown.length - keptAfter));
  let head = stored.slice(0, storedOffset(stored, kept));
  let changed = edited.slice(kept, edited.length - keptAfter);
  // A lone carriage return that a line feed would now follow would pair with
  // it and read as one line break. Each such one is part of the change.
  while (head.endsWith("\r") && (changed + tail).startsWith("\n")) {
    head = head.slice(0, -1);
    changed = `\n${changed}`;
  }
  return head + changed + tail;
}

/** Where the text area's offset falls in the stored value. */
function storedOffset(stored: string, shownOffset: number): number {
  let offset = 0;
  for (let shown = 0; shown < shownOffset; shown++)
    offset += stored[offset] === "\r" && stored[offset + 1] === "\n" ? 2 : 1;
  return offset;
}
