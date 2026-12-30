// The slide text editor's document: a text block's stored tree (Report
// Composition Tables 7-F1a to 7-F1h) node for node, drawn with the slide
// kit's own elements and class names, so an edited block looks as the kit
// draws it (Design §13.2). `editorDocument` and `shownContent` turn one into
// the other and lose nothing: every valid content comes back as it was.
//
// The editor can also hold what the stored tree cannot: a paragraph, a line,
// a badge, a swatch or a strip segment without characters. `storedContent`
// leaves those out of what it is given.

import {
  type CodeLanguage,
  type Color,
  codeLanguages,
  colors,
  drawnText,
  type InlineItem,
  type ListItem,
  type StripSegment,
  type TextContent,
  type TextNode,
} from "@cartulary/slide-kit";
import {
  type DOMOutputSpec,
  type Node as EditorNode,
  Fragment,
  type MarkSpec,
  Schema,
} from "prosemirror-model";

const among = (names: readonly unknown[], what: string) => (value: unknown) => {
  if (!names.includes(value)) throw new RangeError(`not a ${what}`);
};
const color = {
  default: "grey",
  validate: among(colors, "slide color"),
};
// Two runs of one kind side by side stay two runs: the second one's `run`
// differs, or the editor would join them. While a browser composes text in a
// run, the library reads the run back from the page, by its element and
// `data-run`. Nothing pasted or dropped is read so.
const run = (tag: "span" | "strong" | "em" | "code"): MarkSpec => ({
  excludes: "_",
  attrs: { run: { default: 0, validate: "number" } },
  toDOM: (mark) => [tag, { "data-run": mark.attrs.run }, 0],
  parseDOM: [
    {
      tag: `${tag}[data-run]`,
      getAttrs: (element) => ({ run: Number(element.dataset.run) }),
    },
  ],
});

const label = (kind: "badge" | "swatch") => ({
  group: "inline",
  inline: true,
  selectable: false,
  content: "text*",
  marks: "",
  attrs: { color },
  toDOM: (node: EditorNode): DOMOutputSpec =>
    kind === "badge"
      ? ["span", { class: `badge c-${node.attrs.color}` }, 0]
      : [
          "span",
          { class: `swatch c-${node.attrs.color}` },
          ["span", { class: "sample", contenteditable: "false" }],
          ["span", 0],
        ],
});

export const slideTextSchema = new Schema({
  nodes: {
    doc: { content: "block+" },
    paragraph: {
      group: "block",
      selectable: false,
      content: "(text | badge | swatch | line_break)*",
      toDOM: () => ["p", 0],
    },
    code_block: {
      group: "block",
      selectable: false,
      content: "text*",
      marks: "",
      code: true,
      defining: true,
      attrs: {
        language: {
          default: null,
          validate: among([null, ...codeLanguages], "code language"),
        },
      },
      toDOM: () => ["pre", 0],
    },
    list: {
      group: "block",
      selectable: false,
      content: "item+",
      attrs: { ordered: { default: false, validate: "boolean" } },
      toDOM: (node) => [
        "div",
        { class: node.attrs.ordered ? "list ordered" : "list" },
        0,
      ],
    },
    item: {
      selectable: false,
      content: "(text | badge | swatch)*",
      defining: true,
      attrs: {
        marker: { default: "", validate: "string" },
        ordered: { default: false, validate: "boolean" },
        // Which item this is, for the numbering to see that a list's items
        // were added, removed or moved; null for an item just made.
        key: { default: null, validate: "number|null" },
      },
      toDOM: (node) => [
        "div",
        { class: "item" },
        [
          "span",
          { class: "marker lead", contenteditable: "false" },
          node.attrs.ordered ? drawnText(node.attrs.marker) : "•",
        ],
        ["span", { class: "content" }, 0],
      ],
    },
    strip: {
      group: "block",
      selectable: false,
      content: "segment+",
      toDOM: () => ["div", { class: "strip" }, 0],
    },
    segment: {
      selectable: false,
      content: "text*",
      marks: "",
      attrs: { color },
      toDOM: (node) => ["span", { class: `seg c-${node.attrs.color}` }, 0],
    },
    badge: label("badge"),
    swatch: label("swatch"),
    line_break: {
      group: "inline",
      inline: true,
      selectable: false,
      toDOM: () => ["br"],
    },
    text: { group: "inline" },
  },
  // A run has one kind, so each mark excludes the others. `plain` marks only
  // a plain run that follows another one.
  marks: {
    plain: run("span"),
    bold: run("strong"),
    italic: run("em"),
    code: run("code"),
  },
});

export const { nodes, marks } = slideTextSchema;

/** A badge or a swatch: a form of its own inside a line. */
export const isLabel = (node: EditorNode | null | undefined) =>
  node?.type === nodes.badge || node?.type === nodes.swatch;

const characters = (text: string) =>
  text === "" ? Fragment.empty : Fragment.from(slideTextSchema.text(text));

let lastKey = 0;
/** A key no item of any editor has had. */
export const freshKey = () => {
  lastKey += 1;
  return lastKey;
};

function inlineNodes(items: readonly InlineItem[]): EditorNode[] {
  let apart = 0;
  return items.map((item, index) => {
    if (item.kind === "badge" || item.kind === "swatch")
      return nodes[item.kind].create(
        { color: item.color },
        characters(item.text),
      );
    apart = items[index - 1]?.kind === item.kind ? 1 - apart : 0;
    return slideTextSchema.text(
      item.text,
      item.kind === "plain" && apart === 0
        ? []
        : [marks[item.kind].create({ run: apart })],
    );
  });
}

function editorNode(node: TextNode, keyed: boolean): EditorNode {
  switch (node.kind) {
    case "paragraph":
      return nodes.paragraph.create(
        null,
        node.lines.flatMap((line, index) => [
          ...(index > 0 ? [nodes.line_break.create()] : []),
          ...inlineNodes(line),
        ]),
      );
    case "code":
      return nodes.code_block.create(
        { language: node.language },
        characters(node.text),
      );
    case "list":
      return nodes.list.create(
        { ordered: node.ordered },
        node.items.map((item) =>
          nodes.item.create(
            {
              marker: item.marker,
              ordered: node.ordered,
              key: keyed ? freshKey() : null,
            },
            inlineNodes(item.content),
          ),
        ),
      );
    case "strip":
      return nodes.strip.create(
        null,
        node.segments.map((segment) =>
          nodes.segment.create(
            { color: segment.color },
            characters(segment.text),
          ),
        ),
      );
  }
}

/** A text block's content as the editor holds it. Without `keyed` its items
 * have no keys, so two readings of one content are equal. */
export const editorDocument = (
  content: TextContent,
  keyed = true,
): EditorNode =>
  nodes.doc.create(
    null,
    content.length === 0
      ? [nodes.paragraph.create()]
      : content.map((node) => editorNode(node, keyed)),
  );

const colorOf = (node: EditorNode) => node.attrs.color as Color;

/** The lines of inline items a paragraph or a list item holds. */
function inlineLines(parent: EditorNode): InlineItem[][] {
  let line: InlineItem[] = [];
  const lines = [line];
  parent.forEach((child) => {
    if (child.type === nodes.line_break) {
      line = [];
      lines.push(line);
    } else if (child.isText)
      line.push({
        kind: (child.marks[0]?.type.name ?? "plain") as "plain",
        text: child.text ?? "",
      });
    else
      line.push({
        kind: child.type === nodes.badge ? "badge" : "swatch",
        text: child.textContent,
        color: colorOf(child),
      });
  });
  return lines;
}

/** What the editor shows, as content; it can hold what no deck stores. */
export function shownContent(document: EditorNode): TextNode[] {
  const content: TextNode[] = [];
  document.forEach((node) => {
    if (node.type === nodes.paragraph)
      content.push({ kind: "paragraph", lines: inlineLines(node) });
    else if (node.type === nodes.code_block)
      content.push({
        kind: "code",
        text: node.textContent,
        language: node.attrs.language as CodeLanguage | null,
      });
    else if (node.type === nodes.list) {
      const items: ListItem[] = [];
      node.forEach((item) => {
        items.push({
          marker: item.attrs.marker as string,
          content: inlineLines(item)[0] ?? [],
        });
      });
      content.push({
        kind: "list",
        ordered: node.attrs.ordered as boolean,
        items,
      });
    } else {
      const segments: StripSegment[] = [];
      node.forEach((segment) => {
        segments.push({ text: segment.textContent, color: colorOf(segment) });
      });
      content.push({ kind: "strip", segments });
    }
  });
  return content;
}

const withText = <Part extends { readonly text: string }>(
  parts: readonly Part[],
) => parts.filter((part) => part.text !== "");

/**
 * What a deck stores of shown content (Tables 7-F1a to 7-F1h): all of it but
 * the paragraphs, lines, badges, swatches and strip segments that hold no
 * character.
 */
export function storedContent(shown: TextContent): TextNode[] {
  return shown.flatMap((node): TextNode[] => {
    if (node.kind === "paragraph") {
      const lines = node.lines.map(withText).filter((line) => line.length > 0);
      return lines.length > 0 ? [{ kind: "paragraph", lines }] : [];
    }
    if (node.kind === "list")
      return [
        {
          ...node,
          items: node.items.map((item) => ({
            ...item,
            content: withText(item.content),
          })),
        },
      ];
    if (node.kind === "strip") {
      const segments = withText(node.segments);
      return segments.length > 0 ? [{ kind: "strip", segments }] : [];
    }
    return [node];
  });
}
