// Text as a text block's content, and back (Report Composition §8). The
// stored content is a tree whose `text` and `marker` members are characters
// only (Tables 7-F1a to 7-F1h). No form is ever read from characters
// (REQ-RC-109): the text editor's tools give a text its forms.

import type { InlineItem, TextContent, TextNode } from "@cartulary/slide-kit";

const blankLine = /^[ \t]*$/;

/**
 * Text as a block's content, with no character read as a mark: each run of
 * lines between empty lines is a paragraph of plain lines. An empty line
 * inside the text separates paragraphs, as a line of only spaces and tabs
 * does.
 */
export function plainContent(text: string): TextNode[] {
  const nodes: TextNode[] = [];
  let lines: InlineItem[][] | null = null;
  for (const line of text.split("\n")) {
    if (blankLine.test(line)) {
      lines = null;
      continue;
    }
    if (!lines) {
      lines = [];
      nodes.push({ kind: "paragraph", lines });
    }
    lines.push([{ kind: "plain", text: line }]);
  }
  return nodes;
}

const inlineCharacters = (items: readonly InlineItem[]) =>
  items.map((entry) => entry.text).join("");

/**
 * A block's text as it is read on the slide: each paragraph line, each list
 * item behind its number or a bullet, a code block's lines and a strip's
 * segments, with an empty line between nodes. It holds no mark, so two
 * versions compared by their characters differ only where their words do.
 */
export function contentCharacters(content: TextContent): string {
  return content
    .map((node) => {
      if (node.kind === "paragraph")
        return node.lines.map(inlineCharacters).join("\n");
      if (node.kind === "code") return node.text;
      if (node.kind === "list")
        return node.items
          .map((entry) => {
            const [first, ...rest] = entry.content;
            const lead =
              first?.kind === "badge"
                ? first.text
                : node.ordered
                  ? entry.marker
                  : "•";
            const words = inlineCharacters(
              first?.kind === "badge" ? rest : entry.content,
            );
            return words ? `${lead} ${words}` : lead;
          })
          .join("\n");
      // A row is one line, so a line end in a cell is a space.
      if (node.kind === "table")
        return node.rows
          .map((row) =>
            row
              .map((cell) => cell.lines.map(inlineCharacters).join(" "))
              .join("\t"),
          )
          .join("\n");
      return node.segments.map((part) => part.text).join("\n");
    })
    .join("\n\n");
}
