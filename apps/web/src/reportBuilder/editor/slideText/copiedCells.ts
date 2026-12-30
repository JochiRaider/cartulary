// Cells copied outside the builder (Report Composition REQ-RC-109, Core 04
// REQ-04-046d): from the workbook, a spreadsheet, a document or a web page.
// Of the copy's markup only each cell's place and its characters are read.
// The markup is parsed into a document of its own that has no window: no
// script of it runs, nothing it names is requested, and no element of it
// comes onto a page.

import {
  clipboardLimits,
  clipboardTextWithinLimit,
  isWorkbookClipboardTable,
  workbookClipboardValue,
} from "@cartulary/grid-adapter/clipboard";

export interface CopiedCells {
  /** The characters of each place, in rows of one length, with LF where a
   * line ends. No more rows and columns are read than the workbook copies,
   * and one: every table with that one is past what a deck holds. */
  readonly rows: readonly (readonly string[])[];
  /** How many cells the copy has; a cell can span several places. */
  readonly count: number;
  /** Whether it is the workbook's own copy, whose characters are read from
   * here only: its plain text has an apostrophe before some values. */
  readonly fromWorkbook: boolean;
}

const mostRows = clipboardLimits.maxRows + 1;
const mostColumns = clipboardLimits.maxColumns + 1;

const isBlank = (text: string | null) => !/\S/u.test(text ?? "");
const notText = "script, style, template, noscript, title";
const startsLine =
  "address, article, blockquote, dd, div, dl, dt, footer, h1, h2, h3, h4, h5, h6, header, hr, li, ol, p, pre, section, ul";

/** Whether white space in an element is drawn as it is written. */
function keepsSpace(element: Element | null): boolean {
  for (let one = element; one; one = one.parentElement) {
    const { whiteSpace } = (one as HTMLElement).style ?? {};
    if (whiteSpace) return /^(pre|break-spaces)/.test(whiteSpace);
    if (one.tagName === "PRE") return true;
  }
  return false;
}

/** The characters of a cell, a line for each that it draws. White space that
 * only lays out the markup is no character of the cell. */
function charactersOf(cell: Element): string {
  const lines = [""];
  // Whether the line ends in a space that a browser draws only when more
  // text follows it.
  let loose = false;
  const put = (text: string) => {
    lines[lines.length - 1] += text;
  };
  const endLine = () => {
    if (loose) lines[lines.length - 1] = lines.at(-1)?.slice(0, -1) ?? "";
    loose = false;
    lines.push("");
  };
  let node: Node | null = cell.firstChild;
  let entering = true;
  while (node && node !== cell) {
    const element = node.nodeType === 1 ? (node as Element) : null;
    if (entering) {
      if (node.nodeType === 3) {
        const text = node.textContent ?? "";
        if (keepsSpace(node.parentElement))
          text.split(/\r\n?|\n/).forEach((line, index) => {
            if (index > 0) endLine();
            put(line);
            if (line !== "") loose = false;
          });
        else {
          const drawn = text.replace(/[ \t\n\r\f]+/g, " ");
          const more: string =
            loose || lines.at(-1) === "" ? drawn.replace(/^ /, "") : drawn;
          put(more);
          if (more !== "") loose = more.endsWith(" ");
        }
      } else if (element?.tagName === "BR" || element?.matches(startsLine))
        endLine();
      if (element?.firstChild && !element.matches(notText)) {
        node = element.firstChild;
        continue;
      }
    }
    if (element?.matches(startsLine)) endLine();
    entering = node.nextSibling !== null;
    node = node.nextSibling ?? node.parentNode;
  }
  endLine();
  return lines.filter((line) => !isBlank(line)).join("\n");
}

/** Whether any text stands outside the cells of the markup. */
function hasOtherText(body: Element): boolean {
  const texts = body.ownerDocument.createTreeWalker(body, 4);
  while (texts.nextNode()) {
    const { parentElement, textContent } = texts.currentNode;
    if (!isBlank(textContent) && !parentElement?.closest(`td, th, ${notText}`))
      return true;
  }
  return false;
}

/** The one table that markup holds with no other text; null for any other
 * markup. */
export function copiedCells(markup: string): CopiedCells | null {
  // A copy from a page can be large, and most have no table.
  if (!/<table/i.test(markup) || !clipboardTextWithinLimit(markup)) return null;
  const { body } = new DOMParser().parseFromString(markup, "text/html");
  const [table, another] = body.querySelectorAll("table");
  if (!table || another || hasOtherText(body)) return null;
  const fromWorkbook = isWorkbookClipboardTable(table);
  const read = (cell: Element) =>
    fromWorkbook
      ? workbookClipboardValue(cell.textContent ?? "").replace(/\r\n?/g, "\n")
      : charactersOf(cell);
  // Excel ends its markup with a row that is not shown and holds nothing.
  const shown = [...table.rows]
    .filter((row) => row.style.display !== "none" || !isBlank(row.textContent))
    .slice(0, mostRows);
  const places: string[][] = shown.map(() => []);
  let count = 0;
  for (const [top, row] of shown.entries()) {
    let left = 0;
    for (const cell of row.cells) {
      count += 1;
      while (places[top]?.[left] !== undefined) left += 1;
      if (left >= mostColumns) break;
      const right = Math.min(left + cell.colSpan, mostColumns);
      // Without a number of rows a cell goes down to the last one.
      const bottom = cell.rowSpan === 0 ? shown.length : top + cell.rowSpan;
      for (const covered of places.slice(top, bottom))
        for (let place = left; place < right; place += 1) covered[place] ??= "";
      const own = places[top];
      if (own) own[left] = read(cell);
      left = right;
    }
  }
  const held = places.filter((row) => row.length > 0);
  const columns = Math.max(0, ...held.map((row) => row.length));
  if (columns === 0) return null;
  return {
    rows: held.map((row) =>
      Array.from({ length: columns }, (_, column) => row[column] ?? ""),
    ),
    count,
    fromWorkbook,
  };
}
