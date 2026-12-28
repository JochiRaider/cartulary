// The text format of Report Composition §8 (REQ-RC-100 to REQ-RC-103). Text
// is parsed into a small tree and drawn only as elements the kit creates and
// text nodes, so markup, template syntax and addresses always appear as the
// characters typed. Anything the format does not recognize is plain text.

import { type Color, colors, scalarCount } from "./document.ts";
import { drawnText } from "./drawn-text.ts";

export type Inline =
  | { readonly kind: "text"; readonly text: string }
  | { readonly kind: "strong" | "em" | "code"; readonly text: string }
  | { readonly kind: "badge"; readonly label: string; readonly color: Color }
  | { readonly kind: "swatch"; readonly words: string; readonly color: Color };

export interface ListItem {
  // The marker as typed: "-" for a bullet, "12." for a numbered item.
  readonly marker: string;
  // A badge that starts the item hangs in the margin in place of the marker.
  readonly badge: Extract<Inline, { kind: "badge" }> | null;
  readonly content: readonly Inline[];
}

export type TextNode =
  | {
      readonly kind: "paragraph";
      readonly lines: readonly (readonly Inline[])[];
    }
  | { readonly kind: "code"; readonly text: string }
  | {
      readonly kind: "list";
      readonly ordered: boolean;
      readonly items: readonly ListItem[];
    }
  | {
      readonly kind: "strip";
      readonly segments: readonly {
        readonly words: string;
        readonly color: Color;
      }[];
    };

const colorSet: ReadonlySet<string> = new Set(colors);
const fence = "```";
const bulletLine = /^- (.*)$/s;
const numberedLine = /^([0-9]+\.) (.*)$/s;
const item = /^:(badge|swatch|seg)\[([^\]\n]+)\]\{\.([a-z]+)\}/;
const segment = /:seg\[([^\]\n]+)\]\{\.([a-z]+)\}( |$)/y;

function inlineItem(
  source: string,
): { node: Inline | null; length: number; kind: string } | null {
  const match = item.exec(source);
  if (!match) return null;
  const [token, kind = "", words = "", color = ""] = match;
  if (!colorSet.has(color) || scalarCount(words) > 200)
    return { node: null, length: token.length, kind };
  const known = color as Color;
  const node: Inline | null =
    kind === "badge"
      ? { kind: "badge", label: words, color: known }
      : kind === "swatch"
        ? { kind: "swatch", words, color: known }
        : null;
  return { node, length: token.length, kind };
}

// Inline parsing scans left to right; at each position the first form that
// matches wins. Emphasis and code hold plain text; nothing nests.
export function parseInline(source: string): Inline[] {
  const nodes: Inline[] = [];
  let plain = "";
  const flush = () => {
    if (plain) nodes.push({ kind: "text", text: plain });
    plain = "";
  };
  let index = 0;
  while (index < source.length) {
    const rest = source.slice(index);
    const character = source[index];
    let matched: { node: Inline; length: number } | null = null;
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
          node: { kind: "strong", text: rest.slice(2, end) },
          length: end + 2,
        };
    } else if (character === "*") {
      const end = rest.indexOf("*", 1);
      if (end > 1)
        matched = {
          node: { kind: "em", text: rest.slice(1, end) },
          length: end + 1,
        };
    } else if (character === ":") {
      const found = inlineItem(rest);
      // A strip segment is drawn only as part of a strip line.
      if (found?.node) matched = { node: found.node, length: found.length };
    }
    if (matched) {
      flush();
      nodes.push(matched.node);
      index += matched.length;
    } else {
      plain += character;
      index += 1;
    }
  }
  flush();
  return nodes;
}

// A strip line is one or more segments separated by single spaces, and
// nothing else. Any malformed segment leaves the whole line as typed.
function parseStrip(line: string): TextNode | null {
  const segments: { words: string; color: Color }[] = [];
  segment.lastIndex = 0;
  while (segment.lastIndex < line.length) {
    const match = segment.exec(line);
    if (!match) return null;
    const [, words = "", color = "", separator] = match;
    if (!colorSet.has(color) || scalarCount(words) > 200) return null;
    if (separator === " " && segment.lastIndex === line.length) return null;
    segments.push({ words, color: color as Color });
  }
  return segments.length ? { kind: "strip", segments } : null;
}

function listItem(marker: string, content: string): ListItem {
  const nodes = parseInline(content);
  const first = nodes[0];
  if (first?.kind === "badge")
    return { marker, badge: first, content: trimStart(nodes.slice(1)) };
  return { marker, badge: null, content: nodes };
}

function trimStart(nodes: Inline[]): Inline[] {
  const first = nodes[0];
  if (first?.kind !== "text") return nodes;
  const text = first.text.replace(/^ /, "");
  return text ? [{ kind: "text", text }, ...nodes.slice(1)] : nodes.slice(1);
}

// A line of only spaces and tabs separates paragraphs like an empty line.
export function parseText(markdown: string): TextNode[] {
  const lines = markdown.split("\n");
  const nodes: TextNode[] = [];
  let paragraph: Inline[][] | null = null;
  let list: { ordered: boolean; items: ListItem[] } | null = null;
  const close = () => {
    paragraph = null;
    list = null;
  };
  for (let index = 0; index < lines.length; index += 1) {
    const line = lines[index] ?? "";
    if (line === fence) {
      const end = lines.indexOf(fence, index + 1);
      if (end !== -1) {
        close();
        nodes.push({
          kind: "code",
          text: lines.slice(index + 1, end).join("\n"),
        });
        index = end;
        continue;
      }
    }
    if (/^[ \t]*$/.test(line)) {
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
          ? listItem("-", bullet[1] ?? "")
          : listItem(numbered?.[1] ?? "", numbered?.[2] ?? ""),
      );
      continue;
    }
    const strip = parseStrip(line);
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
    (paragraph as Inline[][]).push(parseInline(line));
  }
  return nodes;
}

// Drawing creates only the kit's own elements, with class names from closed
// sets, and puts every piece of text in a text node.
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

function drawInline(
  document: Document,
  parent: Node,
  nodes: readonly Inline[],
) {
  for (const node of nodes) {
    switch (node.kind) {
      case "text":
        parent.appendChild(document.createTextNode(drawnText(node.text)));
        break;
      case "strong":
      case "em":
      case "code": {
        const tag = element(document, node.kind);
        tag.textContent = drawnText(node.text);
        parent.appendChild(tag);
        break;
      }
      case "badge":
        parent.appendChild(drawBadge(document, node.label, node.color));
        break;
      case "swatch": {
        const swatch = element(document, "span", `swatch c-${node.color}`);
        swatch.appendChild(element(document, "span", "sample"));
        swatch.appendChild(document.createTextNode(drawnText(node.words)));
        parent.appendChild(swatch);
        break;
      }
    }
  }
}

export function drawText(
  document: Document,
  container: HTMLElement,
  markdown: string,
) {
  for (const node of parseText(markdown)) {
    if (node.kind === "paragraph") {
      const paragraph = element(document, "p");
      node.lines.forEach((line, index) => {
        if (index > 0) paragraph.appendChild(element(document, "br"));
        drawInline(document, paragraph, line);
      });
      container.appendChild(paragraph);
    } else if (node.kind === "code") {
      const pre = element(document, "pre");
      pre.textContent = drawnText(node.text);
      container.appendChild(pre);
    } else if (node.kind === "list") {
      const list = element(
        document,
        "div",
        node.ordered ? "list ordered" : "list",
      );
      for (const entry of node.items) {
        const row = element(
          document,
          "div",
          entry.badge ? "item hanging" : "item",
        );
        const marker = entry.badge
          ? drawBadge(document, entry.badge.label, entry.badge.color)
          : element(document, "span", "marker");
        if (!entry.badge)
          marker.textContent = node.ordered ? entry.marker : "•";
        marker.classList.add("lead");
        row.appendChild(marker);
        const body = element(document, "span", "content");
        drawInline(document, body, entry.content);
        row.appendChild(body);
        list.appendChild(row);
      }
      container.appendChild(list);
    } else {
      const strip = element(document, "div", "strip");
      for (const segment of node.segments) {
        const part = element(document, "span", `seg c-${segment.color}`);
        part.textContent = drawnText(segment.words);
        strip.appendChild(part);
      }
      container.appendChild(strip);
    }
  }
}
