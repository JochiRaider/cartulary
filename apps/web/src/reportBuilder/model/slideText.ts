// The builder's ways into and out of a text block's content (Report
// Composition §8). The stored content is a tree whose `text` and `marker`
// members are characters only (Tables 7-F1a to 7-F1h), so nothing below is
// part of the deck document:
//
// - `readTyped` and `writeTyped` are the text box's notation. While text is
//   typed in a box, the marks an analyst types (`**bold**`, `- ` at a line
//   start and the rest) say which tree is meant. `writeTyped` gives the box
//   the text of a stored tree. A tree whose characters are themselves such
//   marks, as copied incident text can be, is written as those characters,
//   so typing in that box reads them as marks.
// - `plainContent` is how text that was not typed in the box enters a block:
//   as its characters, with no character read as a mark.
// - `contentCharacters` is a block's text as it is read on the slide, for
//   comparing two versions word by word.

import {
  type CodeLanguage,
  type Color,
  codeLanguages,
  colors,
  deckLimits,
  type InlineItem,
  type ListItem,
  scalarCount,
  type TextContent,
  type TextNode,
} from "@cartulary/slide-kit";

const colorSet: ReadonlySet<string> = new Set(colors);
const fence = "```";
// The language a line that opens a code block names (REQ-RC-109): one of the
// seven names directly after the backticks, or null for the backticks alone.
// A line with anything else after them opens no code block.
function openingLanguage(line: string): CodeLanguage | null | undefined {
  if (!line.startsWith(fence)) return undefined;
  const name = line.slice(fence.length);
  return name === "" ? null : codeLanguages.find((known) => known === name);
}
const bulletLine = /^- (.*)$/s;
// A marker holds at most 16 characters, the full stop among them.
const numberedLine = /^([0-9]{1,15}\.) (.*)$/s;
const item = /^:(badge|swatch|seg)\[([^\]\n]+)\]\{\.([a-z]+)\}/;
const segment = /:seg\[([^\]\n]+)\]\{\.([a-z]+)\}( |$)/y;
const blankLine = /^[ \t]*$/;

function typedItem(
  source: string,
): { node: InlineItem | null; length: number } | null {
  const match = item.exec(source);
  if (!match) return null;
  const [token, kind = "", words = "", color = ""] = match;
  const known =
    colorSet.has(color) &&
    scalarCount(words) <= deckLimits.itemText &&
    (kind === "badge" || kind === "swatch");
  return {
    node: known
      ? { kind: kind as "badge" | "swatch", text: words, color: color as Color }
      : null,
    length: token.length,
  };
}

// Inline reading scans left to right; at each position the first form that
// matches wins. Emphasis and code hold plain characters; nothing nests.
function readInline(source: string): InlineItem[] {
  const items: InlineItem[] = [];
  let plain = "";
  const flush = () => {
    if (plain) items.push({ kind: "plain", text: plain });
    plain = "";
  };
  let index = 0;
  while (index < source.length) {
    const rest = source.slice(index);
    const character = source[index];
    let matched: { node: InlineItem; length: number } | null = null;
    if (character === "`") {
      const end = rest.indexOf("`", 1);
      if (end > 1)
        matched = {
          node: { kind: "code", text: rest.slice(1, end) },
          length: end + 1,
        };
    } else if (rest.startsWith("**")) {
      const end = rest.indexOf("**", 2);
      if (end > 2 && !rest.slice(2, end).includes("*"))
        matched = {
          node: { kind: "bold", text: rest.slice(2, end) },
          length: end + 2,
        };
    } else if (character === "*") {
      const end = rest.indexOf("*", 1);
      if (end > 1)
        matched = {
          node: { kind: "italic", text: rest.slice(1, end) },
          length: end + 1,
        };
    } else if (character === ":") {
      const found = typedItem(rest);
      // A strip segment is read only as part of a strip line.
      if (found?.node) matched = { node: found.node, length: found.length };
    }
    if (matched) {
      flush();
      items.push(matched.node);
      index += matched.length;
    } else {
      plain += character;
      index += 1;
    }
  }
  flush();
  return items;
}

// A strip line is one or more segments separated by single spaces, and
// nothing else. Any malformed segment leaves the whole line as typed.
function readStrip(line: string): TextNode | null {
  const segments: { text: string; color: Color }[] = [];
  segment.lastIndex = 0;
  while (segment.lastIndex < line.length) {
    const match = segment.exec(line);
    if (!match) return null;
    const [, words = "", color = "", separator] = match;
    if (!colorSet.has(color) || scalarCount(words) > deckLimits.itemText)
      return null;
    if (separator === " " && segment.lastIndex === line.length) return null;
    segments.push({ text: words, color: color as Color });
  }
  return segments.length ? { kind: "strip", segments } : null;
}

// A badge that starts a list item hangs in the margin, and the one space
// typed after it is not part of the item's text.
function readListItem(marker: string, content: string): ListItem {
  const items = readInline(content);
  const [first, second, ...rest] = items;
  if (first?.kind !== "badge" || second?.kind !== "plain")
    return { marker, content: items };
  const text = second.text.replace(/^ /, "");
  return {
    marker,
    content: text
      ? [first, { kind: "plain", text }, ...rest]
      : [first, ...rest],
  };
}

/**
 * The content that typed text means: paragraphs separated by an empty line,
 * `**bold**`, `*italic*`, `` `code` ``, fenced code blocks, lists of lines
 * that start with `- ` or with a number, `.` and a space, badges, swatches
 * and strips. Anything else is its characters. A line of only spaces and
 * tabs separates paragraphs like an empty line. A code block runs from a
 * line of three backticks, which may name the block's language, to the next
 * line of three backticks alone.
 */
export function readTyped(typed: string): TextNode[] {
  const lines = typed.split("\n");
  const nodes: TextNode[] = [];
  let paragraph: InlineItem[][] | null = null;
  let list: { ordered: boolean; items: ListItem[] } | null = null;
  const close = () => {
    paragraph = null;
    list = null;
  };
  // No line after the last line of backticks alone opens a code block, so
  // the search for a block's end never runs to the end of the text in vain.
  const lastFence = lines.lastIndexOf(fence);
  for (let index = 0; index < lines.length; index += 1) {
    const line = lines[index] ?? "";
    const language = index < lastFence ? openingLanguage(line) : undefined;
    if (language !== undefined) {
      const end = lines.indexOf(fence, index + 1);
      close();
      nodes.push({
        kind: "code",
        text: lines.slice(index + 1, end).join("\n"),
        language,
      });
      index = end;
      continue;
    }
    if (blankLine.test(line)) {
      close();
      continue;
    }
    const bullet = bulletLine.exec(line);
    const numbered = bullet ? null : numberedLine.exec(line);
    if (bullet || numbered) {
      const ordered = numbered !== null;
      const current: { ordered: boolean; items: ListItem[] } | null = list;
      const target: { ordered: boolean; items: ListItem[] } =
        current && current.ordered === ordered
          ? current
          : { ordered, items: [] as ListItem[] };
      if (target !== current) {
        nodes.push({ kind: "list", ordered, items: target.items });
        list = target;
      }
      paragraph = null;
      target.items.push(
        bullet
          ? readListItem("", bullet[1] ?? "")
          : readListItem(numbered?.[1] ?? "", numbered?.[2] ?? ""),
      );
      continue;
    }
    const strip = readStrip(line);
    if (strip) {
      close();
      nodes.push(strip);
      continue;
    }
    list = null;
    if (!paragraph) {
      paragraph = [];
      nodes.push({ kind: "paragraph", lines: paragraph });
    }
    (paragraph as InlineItem[][]).push(readInline(line));
  }
  return nodes;
}

function writeItem(entry: InlineItem): string {
  switch (entry.kind) {
    case "plain":
      return entry.text;
    case "bold":
      return `**${entry.text}**`;
    case "italic":
      return `*${entry.text}*`;
    case "code":
      return `\`${entry.text}\``;
    case "badge":
    case "swatch":
      return `:${entry.kind}[${entry.text}]{.${entry.color}}`;
  }
}

const writeInline = (items: readonly InlineItem[]): string =>
  items.map(writeItem).join("");

function writeListItem(lead: string, content: readonly InlineItem[]): string {
  const [first, ...rest] = content;
  if (first?.kind !== "badge") return `${lead} ${writeInline(content)}`;
  // The space after a hanging badge is the one `readTyped` leaves out.
  const after = writeInline(rest);
  return `${lead} ${writeInline([first])}${after ? ` ${after}` : ""}`;
}

function writeNode(node: TextNode): string {
  if (node.kind === "paragraph") return node.lines.map(writeInline).join("\n");
  if (node.kind === "code")
    return `${fence}${node.language ?? ""}\n${node.text}\n${fence}`;
  if (node.kind === "list")
    return node.items
      .map((entry) =>
        writeListItem(node.ordered ? entry.marker : "-", entry.content),
      )
      .join("\n");
  return node.segments
    .map((part) => `:seg[${part.text}]{.${part.color}}`)
    .join(" ");
}

// Two nodes that a single line break would join into one need an empty line
// between them: two paragraphs, or two lists of one kind.
const joins = (before: TextNode, after: TextNode) =>
  (before.kind === "paragraph" && after.kind === "paragraph") ||
  (before.kind === "list" &&
    after.kind === "list" &&
    before.ordered === after.ordered);

/** The text box's text for stored content: what `readTyped` reads back. */
export function writeTyped(content: TextContent): string {
  let typed = "";
  content.forEach((node, index) => {
    const before = content[index - 1];
    if (before !== undefined) typed += joins(before, node) ? "\n\n" : "\n";
    typed += writeNode(node);
  });
  return typed;
}

/**
 * Text as a block's content with no character read as a mark: each run of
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
      return node.segments.map((part) => part.text).join("\n");
    })
    .join("\n\n");
}
