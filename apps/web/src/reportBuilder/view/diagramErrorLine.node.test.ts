import { describe, expect, it } from "vitest";

import { diagramErrorLine } from "./diagramErrorLine";

const parseError = (line: number) =>
  new Error(
    `Parse error on line ${line}:\n...b -->\n-----^\nExpecting 'NODE_STRING', got 'EOF'`,
  );

describe("diagram error line", () => {
  it("returns Mermaid's line when nothing is taken out of the text before parsing", () => {
    expect(
      diagramErrorLine("flowchart LR\n  a --> b\n  b -->", parseError(3)),
    ).toBe(3);
  });

  it("counts the comment lines, leading blank lines and carriage returns Mermaid takes out", () => {
    const text =
      "\r\n\r\n%% intro\r\nflowchart LR\r\n  %% note\r\n  a --> b\r\n  b -->\r\n";
    // Mermaid parses "flowchart LR\n  a --> b\n  b -->\n": its line 3 is the
    // analyst's line 7.
    expect(diagramErrorLine(text, parseError(3))).toBe(7);
    expect(
      diagramErrorLine(
        text,
        new Error("Lexical error on line 2. Unrecognized text."),
      ),
    ).toBe(6);
  });

  it("names the text's last line for an error after its end", () => {
    expect(diagramErrorLine("flowchart LR\n  a -->", parseError(3))).toBe(2);
  });

  it("returns null for an error that names no line", () => {
    expect(
      diagramErrorLine("flowchart LR", new Error("No diagram type detected")),
    ).toBeNull();
    expect(
      diagramErrorLine("flowchart LR", "Parse error on line 1"),
    ).toBeNull();
  });
});
