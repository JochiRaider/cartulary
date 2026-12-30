// Drawing a text block's content (Report Composition §8, REQ-RC-100 to
// REQ-RC-103). The content is the stored tree of Tables 7-F1a to 7-F1j, and
// nothing here reads a character as a mark: every `text` and `marker` goes
// into a text node as it is, inside elements the kit creates with class
// names from closed sets. Markup, template syntax and addresses therefore
// always appear as characters.

import { readCode } from "./code-readers.ts";
import {
  type CodeLanguage,
  type Color,
  type InlineItem,
  scalarCount,
  type Table,
  type TextContent,
} from "./document.ts";
import { drawnText } from "./drawn-text.ts";

function element<K extends keyof HTMLElementTagNameMap>(
  document: Document,
  tag: K,
  className?: string,
): HTMLElementTagNameMap[K] {
  const created = document.createElement(tag);
  if (className) created.className = className;
  return created;
}

export function drawBadge(
  document: Document,
  label: string,
  color: Color,
): HTMLElement {
  const badge = element(
    document,
    "span",
    `badge c-${color}${scalarCount(label) > 2 ? " tag" : ""}`,
  );
  badge.textContent = drawnText(label);
  return badge;
}

const runTags = { bold: "strong", italic: "em", code: "code" } as const;

function drawInline(
  document: Document,
  parent: Node,
  items: readonly InlineItem[],
) {
  for (const item of items) {
    switch (item.kind) {
      case "plain":
        parent.appendChild(document.createTextNode(drawnText(item.text)));
        break;
      case "bold":
      case "italic":
      case "code": {
        const tag = element(document, runTags[item.kind]);
        tag.textContent = drawnText(item.text);
        parent.appendChild(tag);
        break;
      }
      case "badge":
        parent.appendChild(drawBadge(document, item.text, item.color));
        break;
      case "swatch": {
        const swatch = element(document, "span", `swatch c-${item.color}`);
        swatch.appendChild(element(document, "span", "sample"));
        swatch.appendChild(document.createTextNode(drawnText(item.text)));
        parent.appendChild(swatch);
        break;
      }
    }
  }
}

// Whether a line has something in it that is drawn. A badge and a swatch
// have a shape of their own; a run has only its drawn characters.
const holdsPlace = (items: readonly InlineItem[]) =>
  items.some(
    (item) =>
      item.kind === "badge" ||
      item.kind === "swatch" ||
      drawnText(item.text) !== "",
  );

// A line with nothing drawn in it still takes a line's room, so what follows
// is never drawn over it: an empty list item, one that holds only a badge in
// the margin, or a last line that a browser would leave out.
function keepLine(document: Document, parent: Node) {
  parent.appendChild(element(document, "br"));
}

function drawLines(
  document: Document,
  parent: Node,
  lines: readonly (readonly InlineItem[])[],
) {
  lines.forEach((line, index) => {
    if (index > 0) parent.appendChild(element(document, "br"));
    drawInline(document, parent, line);
  });
  if (!holdsPlace(lines.at(-1) ?? [])) keepLine(document, parent);
}

/** The columns of a table's grid: each takes its entry's part of the width
 * and no more, whatever its cells hold (REQ-RC-100b). */
export const tableColumns = (widths: readonly number[]) =>
  widths.map((width) => `minmax(0, ${width}fr)`).join(" ");

/** What each part of a table is to assistive technology. The parts are laid
 * out as a grid, which some browsers take for no table at all. */
export const tableRoles = {
  table: "table",
  body: "rowgroup",
  row: "row",
  heading: "columnheader",
  cell: "cell",
} as const;

export const tableClass = (header: boolean) =>
  header ? "table header" : "table";

function drawTable(document: Document, node: Table): HTMLElement {
  const part = <K extends "table" | "tbody" | "tr" | "td" | "th">(
    tag: K,
    role: (typeof tableRoles)[keyof typeof tableRoles],
  ) => {
    const created = element(document, tag);
    created.setAttribute("role", role);
    return created;
  };
  const table = part("table", tableRoles.table);
  table.className = tableClass(node.header);
  table.style.setProperty("--columns", tableColumns(node.widths));
  const body = part("tbody", tableRoles.body);
  node.rows.forEach((cells, index) => {
    const row = part("tr", tableRoles.row);
    for (const { lines } of cells) {
      const cell =
        node.header && index === 0
          ? part("th", tableRoles.heading)
          : part("td", tableRoles.cell);
      const text = element(document, "div");
      drawLines(document, text, lines);
      cell.appendChild(text);
      row.appendChild(cell);
    }
    body.appendChild(row);
  });
  table.appendChild(body);
  return table;
}

// A code block's text: one text node, or with a language a text node for
// each stretch of the text, the tokens inside an element named for their
// kind (REQ-RC-100a). Both draw the same characters in the same order, so a
// color changes no character and no place.
function drawCode(
  document: Document,
  text: string,
  language: CodeLanguage | null,
): HTMLElement {
  const pre = element(document, "pre");
  if (language === null) pre.textContent = text;
  else drawTokens(document, pre, text, language);
  // A browser leaves out the line after a last line end.
  if (text === "" || text.endsWith("\n")) keepLine(document, pre);
  return pre;
}

function drawTokens(
  document: Document,
  pre: HTMLElement,
  text: string,
  language: CodeLanguage,
) {
  let drawn = 0;
  const plain = (end: number) => {
    if (end > drawn)
      pre.appendChild(document.createTextNode(text.slice(drawn, end)));
    drawn = end;
  };
  readCode(text, language, (start, end, kind) => {
    plain(start);
    const colored = element(document, "span", `t-${kind}`);
    colored.textContent = text.slice(start, end);
    pre.appendChild(colored);
    drawn = end;
  });
  plain(text.length);
}

export function drawText(
  document: Document,
  container: HTMLElement,
  content: TextContent,
) {
  for (const node of content) {
    if (node.kind === "paragraph") {
      const paragraph = element(document, "p");
      drawLines(document, paragraph, node.lines);
      container.appendChild(paragraph);
    } else if (node.kind === "code") {
      container.appendChild(
        drawCode(document, drawnText(node.text), node.language),
      );
    } else if (node.kind === "list") {
      const list = element(
        document,
        "div",
        node.ordered ? "list ordered" : "list",
      );
      for (const entry of node.items) {
        // A badge that starts an item hangs in the margin in place of the
        // marker.
        const [first, ...rest] = entry.content;
        const badge = first?.kind === "badge" ? first : null;
        const row = element(document, "div", badge ? "item hanging" : "item");
        const marker = badge
          ? drawBadge(document, badge.text, badge.color)
          : element(document, "span", "marker");
        if (!badge)
          marker.textContent = node.ordered ? drawnText(entry.marker) : "•";
        marker.classList.add("lead");
        row.appendChild(marker);
        const body = element(document, "span", "content");
        const words = badge ? rest : entry.content;
        drawInline(document, body, words);
        if (!holdsPlace(words)) keepLine(document, body);
        row.appendChild(body);
        list.appendChild(row);
      }
      container.appendChild(list);
    } else if (node.kind === "table")
      container.appendChild(drawTable(document, node));
    else {
      const strip = element(document, "div", "strip");
      for (const segment of node.segments) {
        const part = element(document, "span", `seg c-${segment.color}`);
        part.textContent = drawnText(segment.text);
        if (part.textContent === "") keepLine(document, part);
        strip.appendChild(part);
      }
      container.appendChild(strip);
    }
  }
}
