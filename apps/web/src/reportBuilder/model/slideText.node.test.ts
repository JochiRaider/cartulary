import type { TextNode } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import { contentCharacters, plainContent } from "./slideText";

const plain = (text: string) => ({ kind: "plain" as const, text });
const line = (text: string): TextNode => ({
  kind: "paragraph",
  lines: [[plain(text)]],
});

const everyForm: TextNode[] = [
  {
    kind: "paragraph",
    lines: [
      [
        plain("First line with "),
        { kind: "bold", text: "bold" },
        plain(", "),
        { kind: "italic", text: "italic" },
        plain(" and "),
        { kind: "code", text: "code" },
      ],
      [plain("second line")],
    ],
  },
  {
    kind: "list",
    ordered: false,
    items: [
      {
        marker: "",
        content: [
          { kind: "badge", text: "1", color: "red" },
          plain("Phishing reaches two people"),
        ],
      },
      {
        marker: "",
        content: [
          { kind: "badge", text: "Backup", color: "grey" },
          plain("Wipe fails"),
        ],
      },
      { marker: "", content: [plain("plain item")] },
    ],
  },
  {
    kind: "list",
    ordered: true,
    items: [{ marker: "12.", content: [plain("numbered as typed")] }],
  },
  { kind: "code", text: "rule beacon:\n  every 60 s", language: null },
  { kind: "code", text: "SigninLogs | take 5", language: "kql" },
  {
    kind: "strip",
    segments: [
      { text: "2 Nov", color: "grey" },
      { text: "3 Nov: hash reused", color: "red" },
    ],
  },
  {
    kind: "paragraph",
    lines: [
      [
        plain("Legend "),
        { kind: "swatch", text: "Compromised", color: "red" },
        plain(" and "),
        { kind: "badge", text: "A", color: "blue" },
      ],
    ],
  },
];

describe("slide text", () => {
  it("keeps markup, template syntax, component syntax, addresses and marks as characters", () => {
    for (const text of [
      "<script>globalThis.ran = true</script>",
      '<img src=x onerror="globalThis.ran = true">',
      "{{ globalThis.ran = true }}",
      '<Tweet id="1" /> <v-click>later</v-click>',
      "[link](https://example.invalid/report) https://example.invalid/",
      "::right:: $x$ <!-- comment -->",
      "**bold** *italic* `code`",
      "- item",
      "12. item",
      ":badge[1]{.red} :swatch[x]{.blue}",
      ":seg[a]{.red} :seg[b]{.blue}",
    ])
      expect(plainContent(text)).toEqual([line(text)]);
    expect(plainContent("- a\n1. b\n\n```kql\n \t\nc\n```")).toEqual([
      { kind: "paragraph", lines: [[plain("- a")], [plain("1. b")]] },
      line("```kql"),
      { kind: "paragraph", lines: [[plain("c")], [plain("```")]] },
    ]);
    expect(plainContent("")).toEqual([]);
    expect(plainContent("\n \n")).toEqual([]);
  });

  it("gives a block's characters as they are read on the slide", () => {
    // No mark, a bullet or the number before an item, a badge that starts an
    // item in the marker's place.
    expect(contentCharacters(everyForm)).toBe(
      [
        "First line with bold, italic and code\nsecond line",
        "1 Phishing reaches two people\nBackup Wipe fails\n• plain item",
        "12. numbered as typed",
        "rule beacon:\n  every 60 s",
        "SigninLogs | take 5",
        "2 Nov\n3 Nov: hash reused",
        "Legend Compromised and A",
      ].join("\n\n"),
    );
    // A row is a line and a tab stands between two cells; a line end in a
    // cell is a space, as a cell takes one line there.
    expect(
      contentCharacters([
        {
          kind: "table",
          header: true,
          widths: [1, 1, 1],
          rows: [
            [
              { lines: [[plain("Time")]] },
              { lines: [] },
              { lines: [[{ kind: "badge", text: "A", color: "red" }]] },
            ],
            [
              { lines: [] },
              { lines: [[plain("one")], [plain("two")]] },
              { lines: [] },
            ],
          ],
        },
        line("after"),
      ]),
    ).toBe("Time\t\tA\n\tone two\t\n\nafter");
    expect(contentCharacters([])).toBe("");
    expect(
      contentCharacters([
        {
          kind: "list",
          ordered: false,
          items: [
            { marker: "", content: [] },
            {
              marker: "",
              content: [{ kind: "badge", text: "A", color: "navy" }],
            },
          ],
        },
        { kind: "list", ordered: true, items: [{ marker: "1.", content: [] }] },
      ]),
    ).toBe("•\nA\n\n1.");
    // Content that differs only in a style reads the same.
    expect(
      contentCharacters([
        { kind: "paragraph", lines: [[{ kind: "bold", text: "WS-114" }]] },
      ]),
    ).toBe(contentCharacters([line("WS-114")]));
  });
});
