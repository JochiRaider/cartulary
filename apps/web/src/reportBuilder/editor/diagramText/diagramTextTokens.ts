// The words the diagram text field sets apart (design §13.2): the word that
// begins the diagram, the words that open a statement of its type, and
// comments. This is a reading aid written for the allowed types (Report
// Composition REQ-RC-110), not a grammar: the slide kit and Mermaid decide
// what a text means. No editor library is used here.

import type { DiagramType } from "@cartulary/slide-kit";

export type DiagramTextTokenKind = "keyword" | "comment";

export interface DiagramTextToken {
  /** Offsets within the line. */
  readonly from: number;
  readonly to: number;
  readonly kind: DiagramTextTokenKind;
}

// The words that open a statement, by type, as the pinned Mermaid spells
// them. The flowchart lexer is case-sensitive; the others are not.
const statementWords: Readonly<Record<DiagramType, readonly string[]>> = {
  flowchart: [
    "subgraph",
    "end",
    "direction",
    "classDef",
    "class",
    "style",
    "linkStyle",
  ],
  sequence: [
    "participant",
    "actor",
    "create",
    "destroy",
    "box",
    "end",
    "loop",
    "alt",
    "else",
    "opt",
    "par",
    "and",
    "critical",
    "option",
    "break",
    "rect",
    "note",
    "activate",
    "deactivate",
    "autonumber",
    "title",
  ],
  gantt: [
    "title",
    "dateFormat",
    "axisFormat",
    "tickInterval",
    "todayMarker",
    "weekday",
    "weekend",
    "section",
    "inclusiveEndDates",
    "topAxis",
  ],
  timeline: ["title", "section"],
  state: ["state", "note", "end", "direction", "classDef", "class"],
  xychart: ["title", "x-axis", "y-axis", "bar", "line"],
  pie: ["title"],
  quadrant: [
    "title",
    "x-axis",
    "y-axis",
    "quadrant-1",
    "quadrant-2",
    "quadrant-3",
    "quadrant-4",
  ],
  sankey: [],
  fishbone: [],
};

const firstWord = /^(\s*)([A-Za-z][A-Za-z0-9-]*)/;

function opensStatement(word: string, type: DiagramType): boolean {
  const words = statementWords[type];
  if (type === "flowchart") return words.includes(word);
  const lower = word.toLowerCase();
  return words.some((each) => each.toLowerCase() === lower);
}

/**
 * The tokens of one line. `header` says the line holds the text's first
 * word, which begins the diagram; `type` is the type that word begins, or
 * null while it begins none.
 */
export function diagramLineTokens(
  line: string,
  type: DiagramType | null,
  header: boolean,
): DiagramTextToken[] {
  const comment = /^\s*%%/.exec(line);
  if (comment)
    return [{ from: comment[0].length - 2, to: line.length, kind: "comment" }];
  const found = firstWord.exec(line);
  const word = found?.[2];
  if (found === null || word === undefined) return [];
  const from = found[1]?.length ?? 0;
  // The first word of a text whose type is known is the word that begins it.
  if (type === null || !(header || opensStatement(word, type))) return [];
  const tokens: DiagramTextToken[] = [
    { from, to: from + word.length, kind: "keyword" },
  ];
  // `pie showData`: the one statement word that shares the header's line.
  if (header && type === "pie") {
    const rest = /^(\s+)(showData)(?![A-Za-z0-9-])/.exec(
      line.slice(from + word.length),
    );
    if (rest?.[1] !== undefined && rest[2] !== undefined) {
      const start = from + word.length + rest[1].length;
      tokens.push({ from: start, to: start + rest[2].length, kind: "keyword" });
    }
  }
  return tokens;
}
