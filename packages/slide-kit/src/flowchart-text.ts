// A lossless reader of flowchart text for the drawing editor (Design §13.2):
// the concrete syntax of every line, trivia included, and the model Mermaid
// 12.2.0 builds from it. The reader follows Mermaid's own path: the text
// clean-up and entity encoding before parsing, the flow lexer's rules in
// their order, the grammar and the flowchart database's rules for labels,
// membership, edge order and IDs. A construct it does not follow exactly
// makes the reading fail at its line, so the editor never edits text it
// did not understand.

import { type DeckIconName, deckIconOf } from "./deck-icons.ts";
import { type LabelType, shownLabel, storedLabel } from "./flowchart-label.ts";
import {
  type ArrowColor,
  type BoxColor,
  type PaletteClass,
  paletteClass,
} from "./flowchart-palette.ts";

export const flowchartUnreads = [
  // The text is not a Mermaid flowchart.
  "not_flowchart",
  // A statement the editor does not read: links, node or edge metadata
  // other than a box's icon form, statements across lines, unknown keywords
  // or text Mermaid refuses.
  "unread_statement",
  // A label the editor cannot show exactly as Mermaid draws it.
  "unread_label",
  // An ID the editor does not read, or one that names two things.
  "unread_id",
] as const;
export type FlowchartUnread = (typeof flowchartUnreads)[number];

export type FlowDirection = "TB" | "BT" | "LR" | "RL";
export const flowShapes = [
  "square",
  "round",
  "stadium",
  "subroutine",
  "cylinder",
  "circle",
  "doublecircle",
  "diamond",
  "hexagon",
  "lean_right",
  "lean_left",
  "trapezoid",
  "inv_trapezoid",
  "odd",
] as const;
export type FlowShape = (typeof flowShapes)[number];
export type FlowLineStyle = "solid" | "dotted" | "thick" | "invisible";
export type FlowHead = "arrow" | "none" | "circle" | "cross";

// The model both Mermaid's database and the reader describe. A label is
// the lines Mermaid draws, joined with "\n"; null only where Mermaid's
// database holds a label the kit cannot follow.
export interface FlowModelBox {
  readonly id: string;
  readonly label: string | null;
  // False when the box shows its ID because no mention gave it a label.
  readonly labelWritten: boolean;
  readonly shape: FlowShape;
  readonly group: string | null;
  readonly color: BoxColor | null;
  readonly classes: readonly string[];
  // The icon of the deck icon list the box is drawn as (Report Composition
  // REQ-RC-119), which Mermaid draws in place of the box's shape.
  readonly icon: DeckIconName | null;
}
export interface FlowModelArrow {
  readonly index: number;
  // The ID written with `id@`; Mermaid's generated IDs are not names.
  readonly id: string | null;
  readonly from: string;
  readonly to: string;
  readonly label: string | null;
  readonly line: FlowLineStyle;
  readonly head: FlowHead;
  readonly bothEnds: boolean;
  readonly length: number;
  readonly color: ArrowColor | null;
  readonly classes: readonly string[];
}
export interface FlowModelGroup {
  readonly id: string;
  readonly title: string | null;
  readonly parent: string | null;
  readonly direction: FlowDirection | null;
  // The boxes directly in the group, in Mermaid's order.
  readonly boxes: readonly string[];
}
export interface FlowchartModel {
  readonly direction: FlowDirection;
  readonly boxes: readonly FlowModelBox[];
  readonly arrows: readonly FlowModelArrow[];
  readonly groups: readonly FlowModelGroup[];
}

// The reader's items carry the lines that hold their text.
export interface FlowBox extends FlowModelBox {
  readonly label: string;
  // The line Mermaid takes the label from, or the box's first mention.
  readonly textLine: number;
}
export interface FlowArrow extends FlowModelArrow {
  readonly label: string;
  readonly textLine: number;
}
export interface FlowGroup extends FlowModelGroup {
  readonly title: string;
  // The first `subgraph` line and its `end`.
  readonly textLine: number;
  readonly endLine: number;
}

// One line of text: its pieces and its line end. Every byte of the text is
// in exactly one piece or line end. A piece is one lexer token (named by
// Mermaid's grammar), a delimiter the lexer reads without a token, or text
// Mermaid removes before reading (`ignored`: comments, carriage returns).
export interface FlowPiece {
  readonly text: string;
  readonly token: string;
}
export interface FlowLine {
  readonly pieces: readonly FlowPiece[];
  readonly end: "" | "\n" | "\r\n";
}

// Columns [from, to) of one line (1-based).
export interface TextSpan {
  readonly line: number;
  readonly from: number;
  readonly to: number;
}

// The members of an icon form the reader follows, of those Mermaid reads.
export const flowFormKeys = ["icon", "form", "label", "pos", "h", "w"] as const;
export type FlowFormKey = (typeof flowFormKeys)[number];

// The form after a node that gives its box an icon: `@{ icon: "deck:name" }`
// on one line, with any of `form`, `label`, `pos`, `h` and `w` beside the
// icon.
export interface FlowIconForm {
  // From `@{` to `}`.
  readonly span: TextSpan;
  readonly icon: DeckIconName;
  // The label the form gives the box, as Mermaid shows it.
  readonly label: string | null;
  // Every member in the form's order: its key and its value as written.
  readonly members: readonly (readonly [key: FlowFormKey, value: string])[];
}

// A node as one statement writes it: `id`, an optional shape with a label,
// an optional `:::class` and an optional icon form.
export interface FlowMention {
  readonly id: string;
  readonly span: TextSpan;
  readonly shape: FlowShape | null;
  // The text between the shape's brackets, quotes included.
  readonly label: TextSpan | null;
  readonly labelQuoted: boolean;
  readonly opening: TextSpan | null;
  readonly closing: TextSpan | null;
  readonly className: string | null;
  readonly classSpan: TextSpan | null;
  readonly form: FlowIconForm | null;
}

// One link of a statement, `id@` and label included. It makes an arrow from
// each node before it to each node after it.
export interface FlowLink {
  readonly span: TextSpan;
  readonly id: string | null;
  // The link without its `id@`, as written.
  readonly written: string;
  // The label's text, between the pipes or the link's two parts.
  readonly label: TextSpan | null;
  readonly labelQuoted: boolean;
  readonly arrows: readonly number[];
}

interface StatementBase {
  // Where the statement starts; its text runs to the span's end, or for a
  // subgraph or a multi-line accDescr to its last line.
  readonly span: TextSpan;
  readonly lastLine: number;
  // The `;` that ends the statement, if one does.
  readonly separator: TextSpan | null;
  // The index of the enclosing subgraph statement.
  readonly parent: number | null;
}
export type FlowStatement =
  | (StatementBase & { readonly kind: "header" })
  | (StatementBase & {
      readonly kind: "chain";
      readonly nodes: readonly (readonly FlowMention[])[];
      readonly links: readonly FlowLink[];
    })
  | (StatementBase & {
      readonly kind: "subgraph";
      readonly group: string;
      // The text after `subgraph`: the ID, or the title of a group whose ID
      // Mermaid generates.
      readonly name: TextSpan;
      // The bracketed title, brackets included, if there is one.
      readonly title: TextSpan | null;
      readonly end: TextSpan;
    })
  | (StatementBase & {
      readonly kind: "direction";
      readonly direction: FlowDirection;
    })
  | (StatementBase & {
      readonly kind: "classDef";
      readonly names: readonly string[];
    })
  | (StatementBase & {
      readonly kind: "class";
      readonly ids: readonly { readonly id: string; readonly span: TextSpan }[];
      readonly className: string;
    })
  | (StatementBase & { readonly kind: "style"; readonly id: string })
  | (StatementBase & {
      readonly kind: "linkStyle";
      // Null for `linkStyle default`.
      readonly indexes: readonly number[] | null;
      readonly list: TextSpan | null;
    })
  | (StatementBase & { readonly kind: "accessibility" });

export interface Flowchart extends FlowchartModel {
  readonly boxes: readonly FlowBox[];
  readonly arrows: readonly FlowArrow[];
  readonly groups: readonly FlowGroup[];
  readonly lines: readonly FlowLine[];
  // Document order; a subgraph's statements follow it and name it parent.
  readonly statements: readonly FlowStatement[];
  // Every class name defined or used.
  readonly classNames: readonly string[];
  // Palette classes by name: the classDefs drawing a deck color.
  readonly paletteClasses: Readonly<Record<string, PaletteClass>>;
}

export type FlowchartReading =
  | { readonly ok: true; readonly chart: Flowchart }
  | {
      readonly ok: false;
      readonly line: number;
      readonly reason: FlowchartUnread;
    };

export function printFlowchart(chart: Flowchart): string {
  return chart.lines
    .map((line) => line.pieces.map((piece) => piece.text).join("") + line.end)
    .join("");
}

class Unread extends Error {
  readonly offset: number;
  readonly reason: FlowchartUnread;
  constructor(offset: number, reason: FlowchartUnread) {
    super(reason);
    this.offset = offset;
    this.reason = reason;
  }
}

export function readFlowchart(text: string): FlowchartReading {
  const lines = lineStarts(text);
  try {
    return { ok: true, chart: new Reader(text, lines).read() };
  } catch (error) {
    if (!(error instanceof Unread)) throw error;
    return {
      ok: false,
      line: lineAt(lines, error.offset),
      reason: error.reason,
    };
  }
}

function lineStarts(text: string): number[] {
  const starts = [0];
  for (let at = text.indexOf("\n"); at >= 0; at = text.indexOf("\n", at + 1))
    starts.push(at + 1);
  return starts;
}

function lineAt(starts: readonly number[], offset: number): number {
  let low = 0;
  let high = starts.length - 1;
  while (low < high) {
    const middle = (low + high + 1) >> 1;
    if ((starts[middle] as number) <= offset) low = middle;
    else high = middle - 1;
  }
  return low + 1;
}

// --- The text Mermaid's lexer reads ---------------------------------------

// Mermaid's view of the text after its clean-up, with each character's
// source range in the original text. The characters a replacement wrote
// share its range; `glued` marks all but the first, where no token may
// start or end.
interface View {
  readonly text: string;
  readonly start: readonly number[];
  readonly end: readonly number[];
  readonly glued: readonly boolean[];
}

interface Rewrite {
  readonly from: number;
  readonly to: number;
  readonly insert: string;
}

function rewritten(view: View, rewrites: readonly Rewrite[]): View {
  const text: string[] = [];
  const start: number[] = [];
  const end: number[] = [];
  const glued: boolean[] = [];
  let at = 0;
  const keep = (to: number) => {
    for (; at < to; at += 1) {
      text.push(view.text[at] as string);
      start.push(view.start[at] as number);
      end.push(view.end[at] as number);
      glued.push(view.glued[at] as boolean);
    }
  };
  const textEnd = view.end[view.end.length - 1] ?? 0;
  for (const rewrite of rewrites) {
    keep(rewrite.from);
    const from =
      rewrite.from < view.text.length
        ? (view.start[rewrite.from] as number)
        : textEnd;
    const to =
      rewrite.to > rewrite.from ? (view.end[rewrite.to - 1] as number) : from;
    [...rewrite.insert].forEach((char, index) => {
      text.push(char);
      start.push(from);
      end.push(to);
      glued.push(index > 0);
    });
    at = rewrite.to;
  }
  keep(view.text.length);
  return { text: text.join(""), start, end, glued };
}

// Removes each match, less `keepBefore` characters at its start and
// `keepAfter` at its end.
const removed = (
  view: View,
  pattern: RegExp,
  keepBefore = 0,
  keepAfter = 0,
): View =>
  rewritten(
    view,
    [...view.text.matchAll(pattern)].map((match) => ({
      from: match.index + keepBefore,
      to: match.index + match[0].length - keepAfter,
      insert: "",
    })),
  );

// Removes the last character of each match.
const lastRemoved = (view: View, pattern: RegExp): View =>
  rewritten(
    view,
    [...view.text.matchAll(pattern)].map((match) => ({
      from: match.index + match[0].length - 1,
      to: match.index + match[0].length,
      insert: "",
    })),
  );

// The lines whose last `;` Mermaid's encodeEntities drops.
export const styleSemicolons = [/style.*:\S*#.*;/g, /classDef.*:\S*#.*;/g];

// Mermaid's preprocessing (cleanupText, front matter, directives,
// cleanupComments), Diagram.fromText's encodeEntities and trailing newline,
// and the flow parser's own `}` clean-up, in that order.
function mermaidView(text: string): View {
  const lone = /\r(?!\n)/.exec(text);
  if (lone) throw new Unread(lone.index, "unread_statement");
  const directive = text.indexOf("%%{");
  if (directive >= 0) throw new Unread(directive, "unread_statement");
  const offsets = Array.from({ length: text.length }, (_, index) => index);
  let view: View = {
    text,
    start: offsets,
    end: offsets.map((offset) => offset + 1),
    glued: offsets.map(() => false),
  };
  view = removed(view, /\r(?=\n)/g);
  // cleanupText rewrites double-quoted HTML attributes.
  for (const tag of view.text.matchAll(/<(\w+)([^>]*)>/g))
    if ((tag[2] as string).includes('="'))
      throw new Unread(view.start[tag.index] as number, "unread_label");
  if (view.text.startsWith("---")) throw new Unread(0, "unread_statement");
  view = removed(view, /^\s*%%(?!{)[^\n]+\n?/gm);
  view = removed(view, /^\s+/g);
  // encodeEntities drops the last `;` of a line holding a style or classDef
  // with a `#` value, then turns `#…;` codes into placeholders. The reader
  // reads such a line only when that `;` ends it, where dropping it changes
  // nothing.
  for (const pattern of styleSemicolons) {
    for (const match of view.text.matchAll(pattern)) {
      const after = match.index + match[0].length;
      const lineRest = /[^\S\n]*(?:\n|$)/y;
      lineRest.lastIndex = after;
      if (!lineRest.test(view.text))
        throw new Unread(view.start[after - 1] as number, "unread_statement");
    }
    view = lastRemoved(view, pattern);
  }
  view = rewritten(
    view,
    [...view.text.matchAll(/#\w+;/g)].map((match) => {
      const inner = match[0].slice(1, -1);
      return {
        from: match.index,
        to: match.index + match[0].length,
        insert: /^\+?\d+$/.test(inner)
          ? `ﬂ\xB0\xB0${inner}\xB6\xDF`
          : `ﬂ\xB0${inner}\xB6\xDF`,
      };
    }),
  );
  view = rewritten(view, [
    { from: view.text.length, to: view.text.length, insert: "\n" },
  ]);
  return removed(view, /}\s*\n/g, 1, 1);
}

// --- Mermaid's flow lexer --------------------------------------------------

// Mermaid 12.2.0's flow lexer rules, verbatim, by rule number. Rule 108
// (UNICODE_TEXT, one letter outside ASCII) stands as any character outside
// ASCII that is not whitespace: the reader refuses that token wherever it
// appears, and Mermaid refuses the characters rule 108 leaves out.
const ruleSources: Readonly<Record<number, string>> = {
  0: "accTitle\\s*:\\s*",
  1: "(?!\\n||)*[^\\n]*",
  2: "accDescr\\s*:\\s*",
  3: "(?!\\n||)*[^\\n]*",
  4: "accDescr\\s*\\{\\s*",
  5: "[\\}]",
  6: "[^\\}]*",
  7: "@\\{",
  8: '["]',
  9: '["]',
  10: '[^\\"]+',
  11: '[^}^"]+',
  12: "\\}",
  13: "call[\\s]+",
  19: '[^`"]+',
  20: '[`]["]',
  21: '["][`]',
  22: '[^"]+',
  23: '["]',
  24: '["]',
  25: "style\\b",
  26: "default\\b",
  27: "linkStyle\\b",
  28: "interpolate\\b",
  29: "classDef\\b",
  30: "class\\b",
  31: "href[\\s]",
  32: "click[\\s]+",
  35: "flowchart-elk\\b",
  36: "swimlane-beta\\b",
  37: "graph\\b",
  38: "flowchart\\b",
  39: "subgraph\\b",
  40: "end\\b\\s*",
  41: "_self\\b",
  42: "_blank\\b",
  43: "_parent\\b",
  44: "_top\\b",
  45: "(\\r?\\n)*\\s*\\n",
  46: "\\s*LR\\b",
  47: "\\s*RL\\b",
  48: "\\s*TB\\b",
  49: "\\s*BT\\b",
  50: "\\s*TD\\b",
  51: "\\s*BR\\b",
  52: "\\s*<",
  53: "\\s*>",
  54: "\\s*\\^",
  55: "\\s*v\\b",
  56: ".*direction\\s+TB[^\\n]*",
  57: ".*direction\\s+BT[^\\n]*",
  58: ".*direction\\s+RL[^\\n]*",
  59: ".*direction\\s+LR[^\\n]*",
  60: ".*direction\\s+TD[^\\n]*",
  61: '[^\\s\\"]+@(?=[^\\{\\"])',
  62: "[0-9]+",
  63: "#",
  64: ":::",
  65: ":",
  66: "&",
  67: ";",
  68: ",",
  69: "\\*",
  70: "\\s*[xo<]?--+[-xo>]\\s*",
  71: "\\s*[xo<]?--\\s*",
  72: "[^-]|-(?!-)+",
  73: "\\s*[xo<]?==+[=xo>]\\s*",
  74: "\\s*[xo<]?==\\s*",
  75: "[^=]|=(?!)",
  76: "\\s*[xo<]?-?\\.+-[xo>]?\\s*",
  77: "\\s*[xo<]?-\\.\\s*",
  78: "[^\\.]|\\.(?!)",
  79: "\\s*~~[\\~]+\\s*",
  82: "\\(-",
  83: "\\]\\)",
  84: "\\(\\[",
  85: "\\]\\]",
  86: "\\[\\[",
  87: "\\[\\|",
  88: ">",
  89: "\\)\\]",
  90: "\\[\\(",
  91: "\\)\\)\\)",
  92: "\\(\\(\\(",
  93: "[\\\\(?=\\])][\\]]",
  94: "\\/(?=\\])\\]",
  95: "\\/(?!\\])|\\\\(?!\\])|[^\\\\\\[\\]\\(\\)\\{\\}\\/]+",
  96: "\\[\\/",
  97: "\\[\\\\",
  98: "<",
  99: ">",
  100: "\\^",
  101: "\\\\\\|",
  102: "v\\b",
  103: "\\*",
  104: "#",
  105: "&",
  106: "([A-Za-z0-9!\"\\#$%&'*+\\.`?\\\\_\\/]|-(?=[^\\>\\-\\.])|(?!))+",
  107: "-",
  108: "[^\\0-\\x7F\\s]",
  109: "\\|",
  110: "\\|",
  111: "\\)",
  112: "\\(",
  113: "\\]",
  114: "\\[",
  115: "(\\})",
  116: "\\{",
  117: '[^\\[\\]\\(\\)\\{\\}\\|\\"]+',
  118: '"',
  119: "(\\r?\\n)+",
  120: "[^\\S\\n\\r]+",
  121: "$",
};
const rules = new Map(
  Object.entries(ruleSources).map(([rule, source]) => [
    Number(rule),
    new RegExp(source, "y"),
  ]),
);

// The lexer states the reader follows and their rules, in Mermaid's order.
// States for click and call are never entered: their opening rules stop
// the reading.
const sharedRules = [
  21, 24, 79, 82, 84, 86, 90, 92, 96, 97, 110, 112, 114, 116,
];
const stateRules = (...own: number[]) =>
  [...new Set([...sharedRules, ...own])].sort((a, b) => a - b);
const conditions: Readonly<Record<string, readonly number[]>> = {
  INITIAL: [
    0, 2, 4, 7, 13, 21, 24, 25, 26, 27, 28, 29, 30, 31, 32, 35, 36, 37, 38, 39,
    40, 41, 42, 43, 44, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69,
    70, 71, 73, 74, 76, 77, 79, 82, 84, 86, 87, 88, 90, 92, 96, 97, 98, 99, 100,
    101, 102, 103, 104, 105, 106, 107, 108, 110, 112, 114, 116, 118, 119, 120,
    121,
  ],
  string: stateRules(22, 23),
  md_string: stateRules(19, 20),
  text: stateRules(83, 85, 89, 91, 109, 111, 113, 115, 117),
  trapText: stateRules(93, 94, 95),
  edgeText: stateRules(70, 72),
  thickEdgeText: stateRules(73, 75),
  dottedEdgeText: stateRules(76, 78),
  dir: stateRules(45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55),
  acc_title: stateRules(1),
  acc_descr: stateRules(3),
  acc_descr_multiline: stateRules(5, 6),
  shapeData: stateRules(8, 11, 12),
  shapeDataStr: stateRules(9, 10),
};

// Each rule's token (null: the lexer reads it without one) and its state
// change: a state to enter, or "pop". UNREAD marks rules that open
// constructs the reader refuses.
const ruleActions: Readonly<Record<number, readonly [string | null, string?]>> =
  {
    0: ["acc_title", "acc_title"],
    1: ["acc_title_value", "pop"],
    2: ["acc_descr", "acc_descr"],
    3: ["acc_descr_value", "pop"],
    4: [null, "acc_descr_multiline"],
    5: [null, "pop"],
    6: ["acc_descr_multiline_value"],
    7: ["SHAPE_DATA_OPEN", "shapeData"],
    8: ["SHAPE_DATA", "shapeDataStr"],
    9: ["SHAPE_DATA", "pop"],
    10: ["SHAPE_DATA"],
    11: ["SHAPE_DATA"],
    12: [null, "pop"],
    13: ["UNREAD"],
    19: ["MD_STR"],
    20: [null, "pop"],
    21: [null, "md_string"],
    22: ["STR"],
    23: [null, "pop"],
    24: [null, "string"],
    25: ["STYLE"],
    26: ["DEFAULT"],
    27: ["LINKSTYLE"],
    28: ["INTERPOLATE"],
    29: ["CLASSDEF"],
    30: ["CLASS"],
    31: ["UNREAD"],
    32: ["UNREAD"],
    35: ["GRAPH"],
    36: ["GRAPH"],
    37: ["GRAPH"],
    38: ["GRAPH"],
    39: ["subgraph"],
    40: ["end"],
    41: ["LINK_TARGET"],
    42: ["LINK_TARGET"],
    43: ["LINK_TARGET"],
    44: ["LINK_TARGET"],
    45: ["NODIR", "pop"],
    46: ["DIR", "pop"],
    47: ["DIR", "pop"],
    48: ["DIR", "pop"],
    49: ["DIR", "pop"],
    50: ["DIR", "pop"],
    51: ["DIR", "pop"],
    52: ["DIR", "pop"],
    53: ["DIR", "pop"],
    54: ["DIR", "pop"],
    55: ["DIR", "pop"],
    56: ["direction"],
    57: ["direction"],
    58: ["direction"],
    59: ["direction"],
    60: ["direction"],
    61: ["LINK_ID"],
    62: ["NUM"],
    63: ["BRKT"],
    64: ["STYLE_SEPARATOR"],
    65: ["COLON"],
    66: ["AMP"],
    67: ["SEMI"],
    68: ["COMMA"],
    69: ["MULT"],
    70: ["LINK", "pop"],
    71: ["START_LINK", "edgeText"],
    72: ["EDGE_TEXT"],
    73: ["LINK", "pop"],
    74: ["START_LINK", "thickEdgeText"],
    75: ["EDGE_TEXT"],
    76: ["LINK", "pop"],
    77: ["START_LINK", "dottedEdgeText"],
    78: ["EDGE_TEXT"],
    79: ["LINK"],
    82: ["UNREAD"],
    83: ["STADIUMEND", "pop"],
    84: ["STADIUMSTART", "text"],
    85: ["SUBROUTINEEND", "pop"],
    86: ["SUBROUTINESTART", "text"],
    87: ["UNREAD"],
    88: ["TAGEND", "text"],
    89: ["CYLINDEREND", "pop"],
    90: ["CYLINDERSTART", "text"],
    91: ["DOUBLECIRCLEEND", "pop"],
    92: ["DOUBLECIRCLESTART", "text"],
    93: ["TRAPEND", "pop"],
    94: ["INVTRAPEND", "pop"],
    95: ["TEXT"],
    96: ["TRAPSTART", "trapText"],
    97: ["INVTRAPSTART", "trapText"],
    98: ["TAGSTART"],
    99: ["TAGEND"],
    100: ["UP"],
    101: ["SEP"],
    102: ["DOWN"],
    103: ["MULT"],
    104: ["BRKT"],
    105: ["AMP"],
    106: ["NODE_STRING"],
    107: ["MINUS"],
    108: ["UNICODE_TEXT"],
    109: ["PIPE", "pop"],
    110: ["PIPE", "text"],
    111: ["PE", "pop"],
    112: ["PS", "text"],
    113: ["SQE", "pop"],
    114: ["SQS", "text"],
    115: ["DIAMOND_STOP", "pop"],
    116: ["DIAMOND_START", "text"],
    117: ["TEXT"],
    118: ["QUOTE"],
    119: ["NEWLINE"],
    120: ["SPACE"],
    121: ["EOF"],
  };

// Names for the delimiters the lexer reads without a token.
const delimiterNames: Readonly<Record<number, string>> = {
  4: "ACC_DESCR_OPEN",
  5: "ACC_DESCR_CLOSE",
  12: "SHAPE_DATA_CLOSE",
  20: "MD_CLOSE",
  21: "MD_OPEN",
  23: "STR_CLOSE",
  24: "STR_OPEN",
};

// One lexer match, in the original text's offsets. `text` is what Mermaid's
// lexer read (its view), which the grammar's actions use.
interface Token {
  readonly name: string;
  readonly text: string;
  readonly from: number;
  readonly to: number;
  // False for delimiters the lexer reads without a token.
  readonly grammar: boolean;
  // Why the reader cannot use the token, if it cannot.
  readonly unread: FlowchartUnread | null;
}

// Tokens whose text may span lines: the reader keeps every other statement
// on one line, where the editor's line edits can reach it.
const multilineTokens = new Set([
  "NEWLINE",
  "NODIR",
  "END_SPACE",
  "acc_descr_multiline_value",
]);

function lex(source: string, view: View): Token[] {
  const tokens: Token[] = [];
  const states = ["INITIAL"];
  let firstGraph = true;
  let at = 0;
  const original = (from: number, to: number) =>
    to > from
      ? [view.start[from] as number, view.end[to - 1] as number]
      : [
          from < view.text.length
            ? (view.start[from] as number)
            : source.length,
          from < view.text.length
            ? (view.start[from] as number)
            : source.length,
        ];
  const stop = (offset: number, reason: FlowchartUnread) =>
    tokens.push({
      name: "UNREAD",
      text: "",
      from: offset,
      to: offset,
      grammar: true,
      unread: reason,
    });
  const push = (name: string, grammar: boolean, from: number, to: number) => {
    const [start, end] = original(from, to) as [number, number];
    const split =
      (from < view.text.length && view.glued[from]) ||
      (to < view.text.length && view.glued[to]);
    const spansLines =
      source.slice(start, end).includes("\n") && !multilineTokens.has(name);
    tokens.push({
      name,
      text: view.text.slice(from, to),
      from: start,
      to: end,
      grammar,
      unread: split ? "unread_label" : spansLines ? "unread_statement" : null,
    });
  };
  for (;;) {
    const state = states[states.length - 1] as string;
    let found: { rule: number; length: number } | null = null;
    for (const rule of conditions[state] ?? []) {
      const pattern = rules.get(rule) as RegExp;
      pattern.lastIndex = at;
      const match = pattern.exec(view.text);
      if (match) {
        found = { rule, length: match[0].length };
        break;
      }
    }
    const [from] = original(at, at);
    if (!found) {
      stop(from as number, "unread_statement");
      return tokens;
    }
    const [name, change] = ruleActions[found.rule] as readonly [
      string | null,
      string?,
    ];
    if (name === "UNREAD") {
      stop(from as number, "unread_statement");
      return tokens;
    }
    // The `end` keyword's token takes the whitespace after it, which keeps
    // its own piece so the keyword stays on its line.
    if (found.rule === 40) {
      push("end", true, at, at + 3);
      push("END_SPACE", false, at + 3, at + found.length);
    } else if (name) push(name, true, at, at + found.length);
    else
      push(delimiterNames[found.rule] as string, false, at, at + found.length);
    if (found.rule >= 35 && found.rule <= 38) {
      if (firstGraph) states.push("dir");
      firstGraph = false;
    } else if (change === "pop") {
      if (states.length > 1) states.pop();
    } else if (change) states.push(change);
    at += found.length;
    if (found.rule === 121) return tokens;
    if (found.length === 0 && change !== "pop") {
      stop(from as number, "unread_statement");
      return tokens;
    }
  }
}

// --- The grammar and the flowchart database --------------------------------

// IDs the reader reads: letters, digits, `_`, `.` and `-`, from the lexer's
// node-string, number, minus, `v` and `default` tokens.
const idPattern = /^[A-Za-z0-9_][A-Za-z0-9_.-]*$/;
const idTokens = new Set(["NODE_STRING", "NUM", "MINUS", "DOWN", "DEFAULT"]);
const idStringTokens = new Set([
  ...idTokens,
  "COMMA",
  "COLON",
  "AMP",
  "BRKT",
  "MULT",
  "UNICODE_TEXT",
]);
const styleTokens = new Set([
  "NUM",
  "NODE_STRING",
  "COLON",
  "SPACE",
  "BRKT",
  "STYLE",
]);
const titleTokens = new Set([
  "NODE_STRING",
  "NUM",
  "SPACE",
  "MINUS",
  "AMP",
  "COLON",
  "MULT",
  "BRKT",
  "DOWN",
  "DEFAULT",
]);
const separatorTokens = new Set(["NEWLINE", "SEMI", "EOF"]);

const shapeForms: readonly {
  readonly open: readonly string[];
  readonly close: readonly string[];
  readonly shape: FlowShape;
}[] = [
  { open: ["SQS"], close: ["SQE"], shape: "square" },
  { open: ["PS", "PS"], close: ["PE", "PE"], shape: "circle" },
  { open: ["PS"], close: ["PE"], shape: "round" },
  {
    open: ["DOUBLECIRCLESTART"],
    close: ["DOUBLECIRCLEEND"],
    shape: "doublecircle",
  },
  { open: ["STADIUMSTART"], close: ["STADIUMEND"], shape: "stadium" },
  { open: ["SUBROUTINESTART"], close: ["SUBROUTINEEND"], shape: "subroutine" },
  { open: ["CYLINDERSTART"], close: ["CYLINDEREND"], shape: "cylinder" },
  {
    open: ["DIAMOND_START", "DIAMOND_START"],
    close: ["DIAMOND_STOP", "DIAMOND_STOP"],
    shape: "hexagon",
  },
  { open: ["DIAMOND_START"], close: ["DIAMOND_STOP"], shape: "diamond" },
  { open: ["TAGEND"], close: ["SQE"], shape: "odd" },
  { open: ["TRAPSTART"], close: ["TRAPEND"], shape: "trapezoid" },
  { open: ["TRAPSTART"], close: ["INVTRAPEND"], shape: "lean_right" },
  { open: ["INVTRAPSTART"], close: ["INVTRAPEND"], shape: "inv_trapezoid" },
  { open: ["INVTRAPSTART"], close: ["TRAPEND"], shape: "lean_left" },
];

interface Text {
  readonly raw: string;
  readonly type: LabelType;
}

interface LinkInfo {
  readonly type: string;
  readonly stroke: string;
  readonly length: number;
}

// The flowchart database's destructLink and its two halves.
function endOfLink(link: string): LinkInfo {
  const str = link.trim();
  let line = str.slice(0, -1);
  let type = "arrow_open";
  const last = str.slice(-1);
  const kinds: Readonly<Record<string, [string, string]>> = {
    x: ["arrow_cross", "x"],
    ">": ["arrow_point", "<"],
    o: ["arrow_circle", "o"],
  };
  const kind = kinds[last];
  if (kind) {
    type = kind[0];
    if (str.startsWith(kind[1])) {
      type = `double_${type}`;
      line = line.slice(1);
    }
  }
  let stroke = "normal";
  let length = line.length - 1;
  if (line.startsWith("=")) stroke = "thick";
  if (line.startsWith("~")) stroke = "invisible";
  const dots = [...line].filter((char) => char === ".").length;
  if (dots) {
    stroke = "dotted";
    length = dots;
  }
  return { type, stroke, length };
}

function startOfLink(link: string): { type: string; stroke: string } {
  let str = link.trim();
  let type = "arrow_open";
  const kinds: Readonly<Record<string, string>> = {
    "<": "arrow_point",
    x: "arrow_cross",
    o: "arrow_circle",
  };
  const kind = kinds[str[0] ?? ""];
  if (kind) {
    type = kind;
    str = str.slice(1);
  }
  let stroke = "normal";
  if (str.includes("=")) stroke = "thick";
  if (str.includes(".")) stroke = "dotted";
  return { type, stroke };
}

function destructLink(link: string, start?: string): LinkInfo {
  const info = endOfLink(link);
  if (start === undefined) return info;
  const begin = startOfLink(start);
  if (begin.stroke !== info.stroke) return { ...info, type: "INVALID" };
  let type = begin.type;
  if (type === "arrow_open") type = info.type;
  else if (type !== info.type) return { ...info, type: "INVALID" };
  else type = `double_${type}`;
  if (type === "double_arrow") type = "double_arrow_point";
  return { type, stroke: begin.stroke, length: info.length };
}

const lineStyles: Readonly<Record<string, FlowLineStyle>> = {
  normal: "solid",
  dotted: "dotted",
  thick: "thick",
  invisible: "invisible",
};
const heads: Readonly<Record<string, FlowHead>> = {
  arrow_point: "arrow",
  arrow_open: "none",
  arrow_circle: "circle",
  arrow_cross: "cross",
};

// An arrow's drawn ends from Mermaid's edge type.
export function arrowEnds(
  type: string,
): { head: FlowHead; bothEnds: boolean } | null {
  const bothEnds = type.startsWith("double_");
  const head = heads[bothEnds ? type.slice("double_".length) : type];
  return head ? { head, bothEnds } : null;
}

export const arrowLine = (stroke: string): FlowLineStyle | null =>
  lineStyles[stroke] ?? null;

export const groupDirection = (
  dir: string | undefined,
): FlowDirection | null =>
  dir === "TD"
    ? "TB"
    : dir === "TB" || dir === "BT" || dir === "LR" || dir === "RL"
      ? dir
      : null;

// The deck color of a box or an arrow: its last palette class, whose styles
// Mermaid applies over the earlier ones.
export function classColors(palette: Readonly<Record<string, PaletteClass>>) {
  const last = (classes: readonly string[], kind: PaletteClass["kind"]) =>
    classes
      .map((name) => palette[name])
      .filter((found) => found?.kind === kind)
      .at(-1)?.color ?? null;
  return {
    boxColor: (classes: readonly string[]) =>
      last(classes, "box") as BoxColor | null,
    arrowColor: (classes: readonly string[]) =>
      last(classes, "arrow") as ArrowColor | null,
  };
}

interface Vertex {
  readonly id: string;
  text: string | undefined;
  labelType: LabelType;
  type: FlowShape | undefined;
  shown: string;
  readonly classes: string[];
  readonly firstAt: number;
  labelAt: number | null;
  icon: DeckIconName | null;
}

// One member of an icon form as Mermaid's YAML reader takes it: a key, a
// colon, spaces and a double-quoted string without escapes or an integer,
// then a comma or the form's end.
const formMember =
  / *(icon|form|label|pos|h|w): +(?:"([^"\\\p{Cc}\p{Cs}\uFFFE\uFFFF]*)"|([1-9]\d{0,3})) *(,|$)/uy;

interface Edge {
  readonly id: string;
  readonly user: boolean;
  readonly start: string;
  readonly end: string;
  readonly type: string;
  readonly stroke: string;
  readonly length: number;
  readonly shown: string;
  readonly classes: string[];
  readonly at: number;
}

interface SubGraph {
  readonly id: string;
  readonly nodes: string[];
  readonly title: string;
  readonly dir: string | undefined;
  readonly classes: string[];
  readonly at: number;
  readonly endAt: number;
}

// What a statement contributes to its subgraph's node list, as the
// grammar's actions return it: node IDs, a subgraph ID, a direction, the
// text of an accessibility statement or of a lone `;`.
type Placed<T> = T extends unknown
  ? Omit<T, "lastLine"> & { readonly lastLine?: number }
  : never;

// Mermaid's default edge limit; the deck profile keeps it.
const maxEdges = 500;

type Item = string | readonly string[] | { readonly dir: string };

class Reader {
  private readonly tokens: Token[];
  private readonly grammar: Token[];
  private at = 0;
  // The end offset of the last token read.
  private lastEnd = 0;
  private direction: FlowDirection = "TB";
  private readonly vertices = new Map<string, Vertex>();
  private readonly edges: Edge[] = [];
  private readonly classes = new Map<string, string[]>();
  private readonly classNames = new Set<string>();
  private readonly subGraphs: SubGraph[] = [];
  private subCount = 0;
  private readonly statements: FlowStatement[] = [];
  private readonly source: string;
  private readonly starts: readonly number[];

  constructor(source: string, starts: readonly number[]) {
    this.source = source;
    this.starts = starts;
    this.tokens = lex(source, mermaidView(source));
    this.grammar = this.tokens.filter((token) => token.grammar);
  }

  read(): Flowchart {
    this.header();
    this.document(null);
    return this.chart();
  }

  // --- tokens

  private peek(ahead = 0): Token {
    return (this.grammar[this.at + ahead] ??
      this.grammar[this.grammar.length - 1]) as Token;
  }

  private is(name: string, ahead = 0): boolean {
    return this.peek(ahead).name === name;
  }

  private take(name?: string): Token {
    const token = this.peek();
    if (token.unread) throw new Unread(token.from, token.unread);
    if (name !== undefined && token.name !== name)
      throw new Unread(token.from, "unread_statement");
    this.at += 1;
    this.lastEnd = token.to;
    return token;
  }

  private span(from: number, to: number): TextSpan {
    const line = lineAt(this.starts, from);
    const start = this.starts[line - 1] as number;
    const lineEnd = this.starts[line] ?? this.source.length + 1;
    return { line, from: from - start, to: Math.min(to, lineEnd - 1) - start };
  }

  // The span of [from, to) without whitespace at either end.
  private trimmed(from: number, to: number): TextSpan {
    let start = from;
    let end = to;
    while (start < end && /\s/.test(this.source[start] as string)) start += 1;
    while (end > start && /\s/.test(this.source[end - 1] as string)) end -= 1;
    return this.span(start, end);
  }

  // --- statements

  private header(): void {
    const graph = this.peek();
    if (
      graph.name !== "GRAPH" ||
      (graph.text !== "flowchart" && graph.text !== "graph")
    )
      throw new Unread(graph.from, "not_flowchart");
    this.take();
    let end = graph.to;
    let separator: Token | null = null;
    if (this.is("NODIR")) this.take();
    else {
      const dir = this.take("DIR");
      const value = groupDirection(dir.text.trim());
      if (!value) throw new Unread(dir.from, "unread_statement");
      this.direction = value;
      end = dir.to;
      if (this.is("SEMI")) separator = this.take();
      else {
        if (this.is("SPACE")) this.take();
        this.take("NEWLINE");
      }
    }
    this.push({
      kind: "header",
      span: this.span(graph.from, end),
      separator: separator && this.span(separator.from, separator.to),
      parent: null,
    });
  }

  // Statements up to the end of the text or of the subgraph `parent`, and
  // the items its node list is made of.
  private document(parent: number | null): Item[] {
    const items: Item[] = [];
    for (;;) {
      const token = this.peek();
      switch (token.name) {
        case "EOF":
          if (parent !== null) throw new Unread(token.from, "unread_statement");
          this.take();
          return items;
        case "end":
          if (parent === null) throw new Unread(token.from, "unread_statement");
          return items;
        case "SEMI":
        case "NEWLINE":
        case "SPACE":
          items.push(this.take().text);
          break;
        default: {
          const item = this.statement(parent);
          if (item !== null) items.push(item);
        }
      }
    }
  }

  private statement(parent: number | null): Item | null {
    const token = this.peek();
    switch (token.name) {
      case "subgraph":
        return this.subgraph(parent);
      case "STYLE":
        return this.styleStatement(parent);
      case "CLASSDEF":
        return this.classDefStatement(parent);
      case "CLASS":
        return this.classStatement(parent);
      case "LINKSTYLE":
        return this.linkStyleStatement(parent);
      case "direction":
        return this.directionStatement(parent);
      case "acc_title":
      case "acc_descr": {
        this.take();
        const value = this.take(`${token.name}_value`);
        this.push({
          kind: "accessibility",
          span: this.span(token.from, value.to),
          separator: null,
          parent,
        });
        return value.text.trim();
      }
      case "acc_descr_multiline_value": {
        const value = this.take();
        this.push({
          kind: "accessibility",
          span: this.span(token.from, value.to),
          lastLine: lineAt(this.starts, value.to),
          separator: null,
          parent,
        });
        return value.text.trim();
      }
      default:
        if (!idStringTokens.has(token.name))
          throw new Unread(token.from, "unread_statement");
        return this.chain(parent);
    }
  }

  // A statement on one line, unless it says where it ends.
  private push(statement: Placed<FlowStatement>): number {
    this.statements.push({
      lastLine: statement.span.line,
      ...statement,
    } as FlowStatement);
    return this.statements.length - 1;
  }

  // The statement's separator: `;`, a line end or the end of the text.
  private separator(): TextSpan | null {
    const token = this.peek();
    if (!separatorTokens.has(token.name))
      throw new Unread(token.from, "unread_statement");
    if (token.name === "EOF") return null;
    this.take();
    return token.name === "SEMI" ? this.span(token.from, token.to) : null;
  }

  private idString(): {
    text: string;
    from: number;
    to: number;
    tokens: Token[];
  } {
    const tokens: Token[] = [];
    while (idStringTokens.has(this.peek().name)) tokens.push(this.take());
    const first = tokens[0];
    const last = tokens[tokens.length - 1];
    if (!first || !last) throw new Unread(this.peek().from, "unread_statement");
    return {
      text: tokens.map((token) => token.text).join(""),
      from: first.from,
      to: last.to,
      tokens,
    };
  }

  private id(): { text: string; from: number; to: number } {
    const id = this.idString();
    if (
      !id.tokens.every((token) => idTokens.has(token.name)) ||
      !idPattern.test(id.text)
    )
      throw new Unread(id.from, "unread_id");
    return id;
  }

  private chain(parent: number | null): Item {
    const start = this.peek().from;
    const nodes: FlowMention[][] = [this.nodeList()];
    const links: FlowLink[] = [];
    for (;;) {
      const spaced = this.is("SPACE") && this.is("LINK_ID", 1);
      // Mermaid's grammar takes a space after an icon form only before `&`.
      if (spaced && nodes.at(-1)?.at(-1)?.form)
        throw new Unread(this.peek().from, "unread_statement");
      if (
        !spaced &&
        !this.is("LINK") &&
        !this.is("START_LINK") &&
        !this.is("LINK_ID")
      )
        break;
      if (spaced) this.take();
      const link = this.link();
      const next = this.nodeList();
      const previous = nodes[nodes.length - 1] as FlowMention[];
      const arrows = this.addLink(
        previous.map((node) => node.id),
        next.map((node) => node.id),
        link,
      );
      links.push({
        span: link.span,
        id: link.id,
        written: link.written,
        label: link.label,
        labelQuoted: link.text !== undefined && link.text.type !== "text",
        arrows,
      });
      nodes.push(next);
    }
    const last = this.statementEnd();
    if (this.is("SPACE") && !nodes.at(-1)?.at(-1)?.form) this.take();
    const separator = this.separator();
    this.push({
      kind: "chain",
      span: this.span(start, last),
      separator,
      parent,
      nodes,
      links,
    });
    // The grammar lists a chain's nodes last link first.
    return [...nodes]
      .reverse()
      .flat()
      .map((node) => node.id);
  }

  // The end offset of the last token read.
  private statementEnd(): number {
    return this.lastEnd;
  }

  // Mermaid gives a node its icon form once it has read the node after
  // `&`, so a form's label and icon follow what that node says.
  private nodeList(): FlowMention[] {
    let last = this.mention();
    const nodes = [last.mention];
    while (this.is("SPACE") && this.is("AMP", 1) && this.is("SPACE", 2)) {
      this.take();
      this.take();
      this.take();
      const next = this.mention();
      last.form?.();
      nodes.push(next.mention);
      last = next;
    }
    last.form?.();
    return nodes;
  }

  // A node as written and, when an icon form follows it, the form's effect
  // on the box, for the caller to make where Mermaid makes it.
  private mention(): { mention: FlowMention; form: (() => void) | null } {
    const id = this.id();
    let shape: FlowShape | null = null;
    let label: TextSpan | null = null;
    let opening: TextSpan | null = null;
    let closing: TextSpan | null = null;
    let text: Text | null = null;
    const forms = shapeForms.filter((form) =>
      form.open.every((name, ahead) => this.is(name, ahead)),
    );
    const longest = Math.max(0, ...forms.map((form) => form.open.length));
    const opened = forms.filter((form) => form.open.length === longest);
    if (opened.length > 0) {
      const open = opened[0]?.open ?? [];
      const first = this.take();
      for (let rest = 1; rest < open.length; rest += 1) this.take();
      const openEnd = this.statementEnd();
      const body = this.labelText(["TEXT"]);
      text = body.text;
      const form = opened.find((candidate) =>
        candidate.close.every((name, ahead) => this.is(name, ahead)),
      );
      if (!form) throw new Unread(this.peek().from, "unread_statement");
      const closeStart = this.peek().from;
      for (const name of form.close) this.take(name);
      shape = form.shape;
      opening = this.span(first.from, openEnd);
      label = this.span(openEnd, closeStart);
      closing = this.span(closeStart, this.statementEnd());
    }
    this.addVertex(id.text, id.from, text, shape);
    let className: string | null = null;
    let classSpan: TextSpan | null = null;
    if (this.is("STYLE_SEPARATOR")) {
      const separator = this.take();
      const name = this.id();
      className = name.text;
      classSpan = this.span(separator.from, name.to);
      this.classNames.add(name.text);
      this.setClass(id.text, name.text, separator.from);
    }
    const form = this.is("SHAPE_DATA_OPEN")
      ? this.iconForm(id.text, id.from)
      : null;
    return {
      mention: {
        id: id.text,
        span: this.span(id.from, this.statementEnd()),
        shape,
        label,
        labelQuoted: text !== null && text.type !== "text",
        opening,
        closing,
        className,
        classSpan,
        form: form?.form ?? null,
      },
      form: form?.apply ?? null,
    };
  }

  // The form after a node, which Mermaid reads as a YAML mapping once the
  // node's own text is in its database. The reader follows a form on one
  // line that names an icon of the deck icon list and holds only members
  // written as `formMember` reads them, each once.
  private iconForm(
    id: string,
    at: number,
  ): { form: FlowIconForm; apply: () => void } {
    const open = this.take("SHAPE_DATA_OPEN");
    let written = "";
    let last = open;
    while (this.is("SHAPE_DATA")) {
      last = this.take();
      written += last.text;
    }
    const close = this.tokens[this.tokens.indexOf(last) + 1];
    if (close?.name !== "SHAPE_DATA_CLOSE")
      throw new Unread(open.from, "unread_statement");
    this.lastEnd = close.to;
    const members: [FlowFormKey, string][] = [];
    const values = new Map<FlowFormKey, string>();
    for (let from = 0, ended = false; !ended; ) {
      formMember.lastIndex = from;
      const found = formMember.exec(written);
      if (!found) throw new Unread(open.from, "unread_statement");
      const key = found[1] as FlowFormKey;
      const size = key === "h" || key === "w";
      const value = size ? found[3] : found[2];
      if (value === undefined || values.has(key))
        throw new Unread(open.from, "unread_statement");
      members.push([key, size ? value : `"${value}"`]);
      values.set(key, value);
      from = formMember.lastIndex;
      ended = found[4] === "";
    }
    const icon = deckIconOf(values.get("icon"));
    if (
      icon === null ||
      [values.get("form"), values.get("pos")].some(
        (value) => value !== undefined && !/^[A-Za-z0-9_-]*$/.test(value),
      )
    )
      throw new Unread(open.from, "unread_statement");
    // A form's label is a markdown string, kept as written.
    const label = values.get("label");
    const shown =
      label === undefined || label === ""
        ? null
        : shownLabel(label, "box", "markdown");
    if (label !== undefined && shown === null)
      throw new Unread(open.from, "unread_label");
    const apply = () => {
      // Mermaid gives a form after a group's ID to the group.
      if (this.subGraphs.some((group) => group.id === id))
        throw new Unread(at, "unread_id");
      const vertex = this.vertices.get(id) as Vertex;
      if (label !== undefined && shown !== null) {
        vertex.text = label;
        vertex.labelType = "markdown";
        vertex.shown = shown;
        vertex.labelAt = at;
      }
      vertex.icon = icon;
      // Mermaid shows no label on an icon box whose label is its ID.
      if (label === undefined && vertex.text === id) {
        const cleared = shownLabel("", "box", vertex.labelType);
        if (cleared === null) throw new Unread(open.from, "unread_label");
        vertex.text = "";
        vertex.shown = cleared;
        vertex.labelAt = at;
      }
    };
    return {
      form: {
        span: this.span(open.from, close.to),
        icon,
        label: shown,
        members,
      },
      apply,
    };
  }

  // A label: one quoted or markdown string, or unquoted text tokens.
  private labelText(plain: readonly string[]): { text: Text; from: number } {
    const from = this.peek().from;
    if (this.is("STR") || this.is("MD_STR")) {
      const token = this.take();
      // Mermaid joins a string and text after it; the reader does not.
      if (plain.includes(this.peek().name))
        throw new Unread(from, "unread_label");
      return {
        text: {
          raw: token.text,
          type: token.name === "STR" ? "string" : "markdown",
        },
        from,
      };
    }
    const parts: Token[] = [];
    while (plain.includes(this.peek().name)) parts.push(this.take());
    if (parts.length === 0) throw new Unread(from, "unread_label");
    if (this.is("STR") || this.is("MD_STR"))
      throw new Unread(from, "unread_label");
    return {
      text: { raw: parts.map((part) => part.text).join(""), type: "text" },
      from,
    };
  }

  private link(): {
    id: string | null;
    span: TextSpan;
    written: string;
    info: LinkInfo;
    text: Text | undefined;
    label: TextSpan | null;
  } {
    let id: string | null = null;
    let start = this.peek().from;
    if (this.is("LINK_ID")) {
      const token = this.take();
      id = token.text.replace("@", "");
      if (!idPattern.test(id)) throw new Unread(token.from, "unread_id");
    }
    const linkStart = this.peek().from;
    if (id === null) start = linkStart;
    let info: LinkInfo;
    let text: Text | undefined;
    let label: TextSpan | null = null;
    if (this.is("LINK")) {
      const link = this.take();
      info = destructLink(link.text);
      if (this.is("PIPE")) {
        const open = this.take();
        text = this.labelText(["TEXT"]).text;
        const close = this.take("PIPE");
        label = this.span(open.to, close.from);
        if (this.is("SPACE")) this.take();
      }
    } else {
      const begin = this.take("START_LINK");
      text = this.labelText(["EDGE_TEXT"]).text;
      const end = this.take("LINK");
      label = this.trimmed(begin.to, end.from);
      info = destructLink(end.text, begin.text);
    }
    if (info.type === "INVALID") throw new Unread(start, "unread_statement");
    const end = this.statementEnd();
    return {
      id,
      span: this.trimmed(start, end),
      written: this.source.slice(linkStart, end).trim(),
      info,
      text,
      label,
    };
  }

  private subgraph(parent: number | null): Item {
    const keyword = this.take("subgraph");
    if (!this.is("SPACE")) throw new Unread(keyword.from, "unread_statement");
    const nameStart = this.take().to;
    let name: Text;
    if (this.is("STR") || this.is("MD_STR")) {
      const string = this.take();
      let raw = string.text;
      while (this.is("SPACE")) raw += this.take().text;
      name = { raw, type: string.name === "STR" ? "text" : "markdown" };
    } else {
      const parts: Token[] = [];
      while (!this.is("SQS") && !separatorTokens.has(this.peek().name)) {
        const part = this.take();
        if (!titleTokens.has(part.name))
          throw new Unread(part.from, "unread_label");
        parts.push(part);
      }
      if (parts.length === 0) throw new Unread(nameStart, "unread_statement");
      name = { raw: parts.map((part) => part.text).join(""), type: "text" };
    }
    const nameSpan = this.trimmed(nameStart, this.peek().from);
    let title = name;
    let titleSpan: TextSpan | null = null;
    if (this.is("SQS")) {
      const open = this.take();
      title = this.labelText(["TEXT"]).text;
      this.take("SQE");
      titleSpan = this.span(open.from, this.statementEnd());
    }
    const headerEnd = this.peek().from;
    const separator = this.separator();
    let id: string | undefined = name.raw.trim();
    if (title === name && /\s/.test(name.raw)) id = undefined;
    else if (!idPattern.test(id)) throw new Unread(nameStart, "unread_id");
    // The subgraph's own statement takes its place before its body, which
    // names it parent, and is filled in once its end is read.
    const index = this.push({
      kind: "accessibility",
      span: this.trimmed(keyword.from, headerEnd),
      separator,
      parent,
    });
    const items = this.document(index);
    const end = this.take("end");
    const group = this.addSubGraph(id, items, title, keyword.from, end.from);
    this.statements[index] = {
      kind: "subgraph",
      span: this.trimmed(keyword.from, headerEnd),
      lastLine: lineAt(this.starts, end.from),
      separator,
      parent,
      group,
      name: nameSpan,
      title: titleSpan,
      end: this.span(end.from, end.to),
    };
    return group;
  }

  private styles(): string[] {
    const styles: string[] = [];
    let current = "";
    for (;;) {
      const token = this.peek();
      if (separatorTokens.has(token.name)) break;
      this.take();
      if (token.name === "COMMA") {
        if (current === "") throw new Unread(token.from, "unread_statement");
        styles.push(current);
        current = "";
      } else if (styleTokens.has(token.name)) current += token.text;
      else throw new Unread(token.from, "unread_statement");
    }
    if (current === "") throw new Unread(this.peek().from, "unread_statement");
    styles.push(current);
    return styles;
  }

  private styleStatement(parent: number | null): null {
    const keyword = this.take();
    this.take("SPACE");
    const id = this.id();
    this.take("SPACE");
    this.styles();
    const end = this.statementEnd();
    this.addVertex(id.text, id.from, null, null);
    this.push({
      kind: "style",
      span: this.trimmed(keyword.from, end),
      separator: this.separator(),
      parent,
      id: id.text,
    });
    return null;
  }

  private classDefStatement(parent: number | null): null {
    const keyword = this.take();
    this.take("SPACE");
    const names = this.idString();
    this.take("SPACE");
    const styles = this.styles();
    const end = this.statementEnd();
    const list = names.text.split(",");
    if (!list.every((name) => idPattern.test(name)))
      throw new Unread(names.from, "unread_id");
    // The flowchart database's addClass: `\,` keeps a comma in a style.
    const split = styles
      .join()
      .replace(/\\,/g, "\xA7\xA7\xA7")
      .replace(/,/g, ";")
      .replace(/§§§/g, ",")
      .split(";");
    for (const name of list) {
      this.classNames.add(name);
      this.classes.set(name, [...(this.classes.get(name) ?? []), ...split]);
    }
    this.push({
      kind: "classDef",
      span: this.trimmed(keyword.from, end),
      separator: this.separator(),
      parent,
      names: list,
    });
    return null;
  }

  private classStatement(parent: number | null): null {
    const keyword = this.take();
    this.take("SPACE");
    const ids: { id: string; span: TextSpan }[] = [];
    let part: Token[] = [];
    const flush = () => {
      const first = part[0];
      const last = part[part.length - 1];
      const text = part.map((token) => token.text).join("");
      if (
        !first ||
        !last ||
        !part.every((token) => idTokens.has(token.name)) ||
        !idPattern.test(text)
      )
        throw new Unread(keyword.from, "unread_id");
      ids.push({ id: text, span: this.span(first.from, last.to) });
      part = [];
    };
    while (idStringTokens.has(this.peek().name)) {
      const token = this.take();
      if (token.name === "COMMA") flush();
      else part.push(token);
    }
    flush();
    this.take("SPACE");
    const className = this.id();
    const end = this.statementEnd();
    this.classNames.add(className.text);
    for (const { id } of ids) this.setClass(id, className.text, keyword.from);
    this.push({
      kind: "class",
      span: this.span(keyword.from, end),
      separator: this.separator(),
      parent,
      ids,
      className: className.text,
    });
    return null;
  }

  private linkStyleStatement(parent: number | null): null {
    const keyword = this.take();
    this.take("SPACE");
    let indexes: number[] | null = null;
    let list: TextSpan | null = null;
    if (this.is("DEFAULT")) this.take();
    else {
      const first = this.peek();
      indexes = [];
      for (;;) {
        const number = this.take("NUM");
        const index = Number(number.text);
        // Mermaid indexes its edge list with the written digits: a leading
        // zero or an index past the last arrow fails.
        if (!/^(0|[1-9]\d*)$/.test(number.text) || index >= this.edges.length)
          throw new Unread(number.from, "unread_statement");
        indexes.push(index);
        if (!this.is("COMMA")) break;
        this.take();
      }
      list = this.span(first.from, this.statementEnd());
    }
    this.take("SPACE");
    if (this.is("INTERPOLATE")) {
      this.take();
      this.take("SPACE");
      this.take("NODE_STRING");
      if (this.is("SPACE")) {
        this.take();
        this.styles();
      }
    } else this.styles();
    const end = this.statementEnd();
    this.push({
      kind: "linkStyle",
      span: this.trimmed(keyword.from, end),
      separator: this.separator(),
      parent,
      indexes,
      list,
    });
    return null;
  }

  private directionStatement(parent: number | null): Item {
    const token = this.take();
    const written = /^[^\S\n]*direction[^\S\n]+(TB|BT|RL|LR|TD)[^\S\n]*$/.exec(
      token.text,
    );
    if (!written) throw new Unread(token.from, "unread_statement");
    const value = written[1] as string;
    this.push({
      kind: "direction",
      span: this.trimmed(token.from, token.to),
      separator: null,
      parent,
      direction: groupDirection(value) as FlowDirection,
    });
    return { dir: value };
  }

  // --- the flowchart database

  private addVertex(
    id: string,
    at: number,
    text: Text | null,
    shape: FlowShape | null,
  ): void {
    // Mermaid ignores a node whose ID names an arrow.
    if (this.edges.some((edge) => edge.id === id))
      throw new Unread(at, "unread_id");
    let vertex = this.vertices.get(id);
    if (!vertex) {
      vertex = {
        id,
        text: undefined,
        labelType: "text",
        type: undefined,
        shown: id,
        classes: [],
        firstAt: at,
        labelAt: null,
        icon: null,
      };
      this.vertices.set(id, vertex);
    }
    if (text) {
      const stored = storedLabel(text.raw, "box");
      const shown =
        stored === null ? null : shownLabel(stored, "box", text.type);
      if (stored === null || shown === null)
        throw new Unread(at, "unread_label");
      vertex.text = stored;
      vertex.labelType = text.type;
      vertex.shown = shown;
      vertex.labelAt = at;
    } else if (vertex.text === undefined) {
      vertex.text = id;
      vertex.shown = shownLabel(id, "box", "text") ?? id;
    }
    if (shape) vertex.type = shape;
  }

  private addLink(
    starts: readonly string[],
    ends: readonly string[],
    link: {
      id: string | null;
      span: TextSpan;
      info: LinkInfo;
      text: Text | undefined;
    },
  ): number[] {
    const at = (this.starts[link.span.line - 1] as number) + link.span.from;
    const indexes: number[] = [];
    let shown = "";
    if (link.text) {
      const stored = storedLabel(link.text.raw, "arrow");
      const label =
        stored === null ? null : shownLabel(stored, "arrow", link.text.type);
      if (label === null) throw new Unread(at, "unread_label");
      shown = label;
    }
    if (link.id !== null) {
      // Mermaid gives a repeated arrow ID to no arrow; an ID shared with a
      // box or group would take both one's classes.
      if (
        this.edges.some((edge) => edge.id === link.id) ||
        this.vertices.has(link.id) ||
        this.subGraphs.some((group) => group.id === link.id)
      )
        throw new Unread(at, "unread_id");
    }
    // The written ID goes to the first arrow from the last start to the
    // first end; a repeated node makes the others' IDs generated.
    let written = link.id;
    for (const start of starts)
      for (const end of ends) {
        if (this.edges.length >= maxEdges)
          throw new Unread(at, "unread_statement");
        const user =
          written !== null &&
          start === starts[starts.length - 1] &&
          end === ends[0];
        const same = this.edges.filter(
          (edge) => edge.start === start && edge.end === end,
        ).length;
        const id = user
          ? written
          : `L_${start}_${end}_${same === 0 ? 0 : same + 1}`;
        if (!user && this.edges.some((edge) => edge.user && edge.id === id))
          throw new Unread(at, "unread_id");
        if (user) written = null;
        indexes.push(this.edges.length);
        this.edges.push({
          id: id as string,
          user,
          start,
          end,
          type: link.info.type,
          stroke: link.info.stroke,
          length: Math.min(link.info.length, 10),
          shown,
          classes: [],
          at,
        });
      }
    return indexes;
  }

  private setClass(ids: string, className: string, at: number): void {
    for (const id of ids.split(",")) {
      this.vertices.get(id)?.classes.push(className);
      const edge = this.edges.find((candidate) => candidate.id === id);
      // Mermaid's generated arrow IDs change when arrows do.
      if (edge && !edge.user) throw new Unread(at, "unread_id");
      edge?.classes.push(className);
      this.subGraphs.find((group) => group.id === id)?.classes.push(className);
    }
  }

  private addSubGraph(
    written: string | undefined,
    items: readonly Item[],
    title: Text,
    at: number,
    endAt: number,
  ): string {
    const nodes: string[] = [];
    let dir: string | undefined;
    for (const item of items.flat()) {
      if (typeof item !== "string") {
        dir = item.dir;
        continue;
      }
      if (item.trim() === "" || nodes.includes(item)) continue;
      nodes.push(item);
    }
    const id = written ?? `subGraph${this.subCount}`;
    if (this.edges.some((edge) => edge.id === id))
      throw new Unread(at, "unread_id");
    const stored = storedLabel(title.raw, "group");
    const shown =
      stored === null ? null : shownLabel(stored, "group", title.type);
    if (shown === null) throw new Unread(at, "unread_label");
    this.subCount += 1;
    // Mermaid's makeUniq: a node already in a finished subgraph stays there.
    const members = nodes.filter(
      (node) =>
        node !== id &&
        !this.subGraphs.some((group) => group.nodes.includes(node)),
    );
    const existing = this.subGraphs.find((group) => group.id === id);
    if (existing) existing.nodes.push(...members);
    else
      this.subGraphs.push({
        id,
        nodes: members,
        title: shown,
        dir,
        classes: [],
        at,
        endAt,
      });
    return id;
  }

  // --- the model

  private chart(): Flowchart {
    const groupIDs = new Set(this.subGraphs.map((group) => group.id));
    const parentOf = new Map<string, string>();
    for (let index = this.subGraphs.length - 1; index >= 0; index -= 1) {
      const group = this.subGraphs[index] as SubGraph;
      for (const node of group.nodes) parentOf.set(node, group.id);
    }
    const groupParent = new Map<string, string>();
    for (const group of this.subGraphs)
      for (const node of group.nodes)
        if (groupIDs.has(node)) groupParent.set(node, group.id);
    const palette: Record<string, PaletteClass> = {};
    for (const [name, styles] of this.classes) {
      const found = paletteClass(styles);
      if (found) palette[name] = found;
    }
    const { boxColor, arrowColor } = classColors(palette);
    const line = (offset: number) => lineAt(this.starts, offset);
    const boxes = [...this.vertices.values()]
      .filter((vertex) => !groupIDs.has(vertex.id))
      .map(
        (vertex): FlowBox => ({
          id: vertex.id,
          label: vertex.shown,
          labelWritten: vertex.type !== undefined,
          shape: vertex.type ?? "square",
          group: parentOf.get(vertex.id) ?? null,
          color: boxColor(vertex.classes),
          classes: vertex.classes,
          icon: vertex.icon,
          textLine: line(vertex.labelAt ?? vertex.firstAt),
        }),
      );
    const isBox = (id: string) => this.vertices.has(id) && !groupIDs.has(id);
    const arrows = this.edges.map((edge, index): FlowArrow => {
      const ends = arrowEnds(edge.type) as {
        head: FlowHead;
        bothEnds: boolean;
      };
      return {
        index,
        id: edge.user ? edge.id : null,
        from: edge.start,
        to: edge.end,
        label: edge.shown,
        line: arrowLine(edge.stroke) as FlowLineStyle,
        head: ends.head,
        bothEnds: ends.bothEnds,
        length: edge.length,
        color: arrowColor(edge.classes),
        classes: edge.classes,
        textLine: line(edge.at),
      };
    });
    const groups = this.subGraphs.map(
      (group): FlowGroup => ({
        id: group.id,
        title: group.title,
        parent: groupParent.get(group.id) ?? null,
        direction: groupDirection(group.dir),
        boxes: group.nodes.filter(isBox),
        textLine: line(group.at),
        endLine: line(group.endAt),
      }),
    );
    return {
      direction: this.direction,
      boxes,
      arrows,
      groups,
      lines: this.lines(),
      statements: this.statements,
      classNames: [...this.classNames],
      paletteClasses: palette,
    };
  }

  // Every piece of every line: the lexer's matches and, between them, the
  // text Mermaid removed before reading.
  private lines(): FlowLine[] {
    const atoms: FlowPiece[] = [];
    let at = 0;
    for (const token of this.tokens) {
      if (token.to <= at || token.to <= token.from) continue;
      const from = Math.max(token.from, at);
      if (from > at)
        atoms.push({ text: this.source.slice(at, from), token: "ignored" });
      atoms.push({
        text: this.source.slice(from, token.to),
        token: token.name,
      });
      at = token.to;
    }
    if (at < this.source.length)
      atoms.push({ text: this.source.slice(at), token: "ignored" });
    const lines: FlowLine[] = [];
    let pieces: FlowPiece[] = [];
    for (const atom of atoms) {
      const parts = atom.text.split("\n");
      parts.forEach((part, index) => {
        if (index > 0) {
          const last = pieces[pieces.length - 1];
          let end: FlowLine["end"] = "\n";
          if (last?.text.endsWith("\r")) {
            end = "\r\n";
            pieces[pieces.length - 1] = {
              ...last,
              text: last.text.slice(0, -1),
            };
            if (last.text === "\r") pieces.pop();
          }
          lines.push({ pieces, end });
          pieces = [];
        }
        if (part !== "") pieces.push({ text: part, token: atom.token });
      });
    }
    lines.push({ pieces, end: "" });
    return lines;
  }
}
