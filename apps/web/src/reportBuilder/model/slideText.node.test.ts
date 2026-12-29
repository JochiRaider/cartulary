import { codeLanguages, deckLimits, type TextNode } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import {
  contentCharacters,
  plainContent,
  readTyped,
  writeTyped,
} from "./slideText";

const plain = (text: string) => ({ kind: "plain" as const, text });
const line = (text: string): TextNode => ({
  kind: "paragraph",
  lines: [[plain(text)]],
});

const typedForms = [
  "First line with **bold**, *italic* and `code`",
  "second line",
  "",
  "- :badge[1]{.red} Phishing reaches two people",
  "- :badge[Backup]{.grey} Wipe fails",
  "- plain item",
  "12. numbered as typed",
  "   ",
  "```",
  "rule beacon:",
  "  every 60 s",
  "```",
  "```kql",
  "SigninLogs | take 5",
  "```",
  ":seg[2 Nov]{.grey} :seg[3 Nov: hash reused]{.red}",
  "Legend :swatch[Compromised]{.red} and :badge[A]{.blue}",
].join("\n");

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
  it("reads typed paragraphs, emphasis, code, lists, badges, swatches and strips as the content a deck stores", () => {
    expect(readTyped(typedForms)).toEqual(everyForm);
    expect(readTyped("")).toEqual([]);
    expect(readTyped(" \n\t\n")).toEqual([]);
    // The marks are no part of what is stored: no text or marker holds one.
    const stored = JSON.stringify(everyForm);
    for (const mark of ["**", "`", ":badge", ":swatch", ":seg", "{."])
      expect(stored).not.toContain(mark);
    // An item of only a bullet or a number holds no text, and a badge that
    // starts an item is followed by the item's words without the space.
    expect(readTyped("- \n- :badge[A]{.navy}\n1. ")).toEqual([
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
    ]);
  });

  it("keeps markup, template syntax, component syntax, addresses and malformed forms as typed characters", () => {
    const hostile = [
      "<script>globalThis.ran = true</script>",
      '<img src=x onerror="globalThis.ran = true">',
      "{{ globalThis.ran = true }}",
      '<Tweet id="1" /> <v-click>later</v-click>',
      "[link](https://example.invalid/report) https://example.invalid/",
      "::right:: $x$ <!-- comment -->",
    ];
    for (const typed of hostile)
      expect(readTyped(typed)).toEqual([line(typed)]);
    // Unknown colors, lone segments, unclosed fences and emphasis stay text.
    const open = ":badge[1]{.green} :seg[x]{.red} **open";
    expect(readTyped(open)).toEqual([line(open)]);
    expect(readTyped("```\nnot closed")).toEqual([
      { kind: "paragraph", lines: [[plain("```")], [plain("not closed")]] },
    ]);
    // Only the seven names, as written and directly after the backticks,
    // name a code block's language (REQ-RC-109). A line with anything else
    // after them opens no code block, and neither does a name with no line
    // of backticks alone after it.
    for (const opening of [
      "```python",
      "```KQL",
      "``` kql",
      "```kql ",
      "```kqlx",
      "```kql sql",
      "````",
    ])
      expect(readTyped(`${opening}\nx\n\`\`\``), opening).toEqual([
        {
          kind: "paragraph",
          lines: [[plain(opening)], [plain("x")], [plain("```")]],
        },
      ]);
    expect(readTyped("```kql\nnot closed\n```sql")).toEqual([
      {
        kind: "paragraph",
        lines: [[plain("```kql")], [plain("not closed")], [plain("```sql")]],
      },
    ]);
    // A line that names a language ends no block: it is a line of the code.
    expect(readTyped("```\nx\n```kql\ny\n```")).toEqual([
      { kind: "code", text: "x\n```kql\ny", language: null },
    ]);
    // Emphasis and code hold plain characters; markup inside stays typed.
    expect(readTyped("**<b>x</b>** `{{ y }}`")).toEqual([
      {
        kind: "paragraph",
        lines: [
          [
            { kind: "bold", text: "<b>x</b>" },
            plain(" "),
            { kind: "code", text: "{{ y }}" },
          ],
        ],
      },
    ]);
    expect(readTyped(":badge[<i>A</i>]{.red}")).toEqual([
      {
        kind: "paragraph",
        lines: [[{ kind: "badge", text: "<i>A</i>", color: "red" }]],
      },
    ]);
    // A badge, a swatch or a segment longer than it may be, and a number
    // longer than a marker holds, stay characters too.
    const long = "x".repeat(deckLimits.itemText + 1);
    for (const typed of [
      `:badge[${long}]{.red}`,
      `:swatch[${long}]{.red}`,
      `:seg[${long}]{.red}`,
      `${"1".repeat(deckLimits.listMarker)}. sixteen digits`,
    ])
      expect(readTyped(typed)).toEqual([line(typed)]);
    expect(
      readTyped(`${"1".repeat(deckLimits.listMarker - 1)}. fifteen digits`),
    ).toEqual([
      {
        kind: "list",
        ordered: true,
        items: [
          {
            marker: `${"1".repeat(deckLimits.listMarker - 1)}.`,
            content: [plain("fifteen digits")],
          },
        ],
      },
    ]);
  });

  it("writes stored content as the text that reads back to it", () => {
    // What was typed comes back, but for the line of spaces, which parts
    // nodes like an empty line and is written as none.
    expect(writeTyped(everyForm)).toBe(
      typedForms
        .replace("\n   \n", "\n")
        .replace("second line\n\n", "second line\n"),
    );
    expect(writeTyped([])).toBe("");
    const texts = [
      typedForms,
      "one\n\ntwo",
      "- a\n\n- b",
      "1. a\n\n2. b",
      "- a\n1. b\n- c",
      "para\n- item\npara",
      "```\n\n```\n```\nx\n```",
      "```json\n{}\n```\n```\nplain\n```\n```sql\n\n```",
      "- :badge[A]{.navy}Phishing",
      "- :badge[A]{.navy}  two spaces",
      "- :badge[A]{.navy} **bold**",
      "-  leading space\n- trailing space ",
      "tab\there\n\ttab first",
      ":seg[a]{.red}\n:seg[b]{.blue}",
    ];
    for (const typed of texts) {
      const content = readTyped(typed);
      expect(readTyped(writeTyped(content)), typed).toEqual(content);
    }
    // A code block's language is written directly after the backticks of
    // its opening line, and a block with none as the backticks alone.
    for (const language of [...codeLanguages, null]) {
      const block: TextNode = { kind: "code", text: "a\n b", language };
      expect(writeTyped([block])).toBe(
        `\`\`\`${language ?? ""}\na\n b\n\`\`\``,
      );
      expect(readTyped(writeTyped([block]))).toEqual([block]);
    }
    // Two paragraphs, and two lists of one kind, need the empty line that
    // parts them; other neighbors need none.
    expect(writeTyped(readTyped("one\n\n\n\ntwo"))).toBe("one\n\ntwo");
    expect(writeTyped(readTyped("- a\n\n- b"))).toBe("- a\n\n- b");
    expect(writeTyped(readTyped("one\n\n- a\n\n1. b"))).toBe("one\n- a\n1. b");
    // The space after a badge that starts an item is written and not stored.
    expect(writeTyped(readTyped("- :badge[A]{.navy}Phishing"))).toBe(
      "- :badge[A]{.navy} Phishing",
    );
  });

  it("takes text that was not typed as its characters, and gives a block's characters as they are read", () => {
    expect(
      plainContent(
        "- **x** and `y`\n1. :badge[A]{.red}\n\n```\n \t\n:seg[a]{.red}",
      ),
    ).toEqual([
      {
        kind: "paragraph",
        lines: [[plain("- **x** and `y`")], [plain("1. :badge[A]{.red}")]],
      },
      line("```"),
      line(":seg[a]{.red}"),
    ]);
    expect(plainContent("")).toEqual([]);
    expect(plainContent("\n \n")).toEqual([]);
    // Read on the slide: no mark, a bullet or the number before an item, a
    // badge that starts an item in the marker's place.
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
    expect(contentCharacters([])).toBe("");
    expect(contentCharacters(readTyped("- \n1. \n- :badge[A]{.navy}"))).toBe(
      "•\n\n1.\n\nA",
    );
    // Content that differs only in a style reads the same.
    expect(contentCharacters(readTyped("**WS-114**"))).toBe(
      contentCharacters(readTyped("WS-114")),
    );
  });
});
