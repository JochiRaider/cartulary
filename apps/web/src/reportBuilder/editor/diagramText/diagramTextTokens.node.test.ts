import { diagramHeaders, diagramTypes } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import { diagramLineTokens } from "./diagramTextTokens";

const words = (
  line: string,
  type: Parameters<typeof diagramLineTokens>[1],
  header = false,
) =>
  diagramLineTokens(line, type, header).map(
    ({ from, to, kind }) => `${kind}:${line.slice(from, to)}`,
  );

describe("diagram text tokens", () => {
  it("set apart the word that begins a diagram of each type, the words that open a statement of that type, and comments, and nothing else", () => {
    // Every word that begins a diagram, on the line that holds it.
    for (const type of diagramTypes)
      for (const header of diagramHeaders[type])
        expect(words(`  ${header} LR`, type, true), header).toEqual([
          `keyword:${header}`,
        ]);
    // A first word that begins no allowed type is not set apart.
    expect(words("classDiagram", null, true)).toEqual([]);
    expect(words("flowchart LR", null, false)).toEqual([]);
    expect(words("pie showData", "pie", true)).toEqual([
      "keyword:pie",
      "keyword:showData",
    ]);
    expect(words("pie showDataNow", "pie", true)).toEqual(["keyword:pie"]);
    expect(words("gantt showData", "gantt", true)).toEqual(["keyword:gantt"]);

    // Statement words by type, whole words only, each lexer's case rule.
    expect(words("  subgraph zone[Zone]", "flowchart")).toEqual([
      "keyword:subgraph",
    ]);
    expect(words("  end", "flowchart")).toEqual(["keyword:end"]);
    expect(words("  endpoint --> B", "flowchart")).toEqual([]);
    expect(words("  Subgraph zone", "flowchart")).toEqual([]);
    expect(words("  classDef red fill:#fdd", "flowchart")).toEqual([
      "keyword:classDef",
    ]);
    expect(words("  A --> B", "flowchart")).toEqual([]);
    expect(words("  Participant A as Alice", "sequence")).toEqual([
      "keyword:Participant",
    ]);
    expect(words("  Note over A,B: text", "sequence")).toEqual([
      "keyword:Note",
    ]);
    expect(words("  A->>B: loop", "sequence")).toEqual([]);
    expect(words("  section Triage", "gantt")).toEqual(["keyword:section"]);
    expect(words("  dateFormat YYYY-MM-DD", "gantt")).toEqual([
      "keyword:dateFormat",
    ]);
    expect(words("  section 2026", "timeline")).toEqual(["keyword:section"]);
    expect(words("  state Moving {", "state")).toEqual(["keyword:state"]);
    expect(words("  x-axis [Mon, Tue]", "xychart")).toEqual(["keyword:x-axis"]);
    expect(words("  bar [1, 2]", "xychart")).toEqual(["keyword:bar"]);
    expect(words("  title Pets", "pie")).toEqual(["keyword:title"]);
    expect(words("  quadrant-1 Do first", "quadrant")).toEqual([
      "keyword:quadrant-1",
    ]);
    expect(words("  quadrant-5 None", "quadrant")).toEqual([]);
    // A statement word of another type is an ordinary word here.
    expect(words("  participant A", "flowchart")).toEqual([]);
    expect(words("  A,B,10", "sankey")).toEqual([]);
    expect(words("  People", "fishbone")).toEqual([]);

    // A comment line is one token from its marks to the line's end.
    expect(words("  %% subgraph note", "flowchart")).toEqual([
      "comment:%% subgraph note",
    ]);
    expect(words("%%", null)).toEqual(["comment:%%"]);
    expect(words("  A --> B %% not a comment", "flowchart")).toEqual([]);
    expect(words("", "flowchart")).toEqual([]);
    expect(words("   ", "flowchart", true)).toEqual([]);
  });
});
