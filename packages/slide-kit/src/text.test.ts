import { describe, expect, it } from "vitest";

import { parseInline, parseText } from "./text.ts";

describe("slide kit text format", () => {
  it("parses paragraphs, emphasis, code, lists, badges, swatches and strips", () => {
    expect(
      parseText(
        [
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
          ":seg[2 Nov]{.grey} :seg[3 Nov: hash reused]{.red}",
          "Legend :swatch[Compromised]{.red} and :badge[A]{.blue}",
        ].join("\n"),
      ),
    ).toEqual([
      {
        kind: "paragraph",
        lines: [
          [
            { kind: "text", text: "First line with " },
            { kind: "strong", text: "bold" },
            { kind: "text", text: ", " },
            { kind: "em", text: "italic" },
            { kind: "text", text: " and " },
            { kind: "code", text: "code" },
          ],
          [{ kind: "text", text: "second line" }],
        ],
      },
      {
        kind: "list",
        ordered: false,
        items: [
          {
            marker: "-",
            badge: { kind: "badge", label: "1", color: "red" },
            content: [{ kind: "text", text: "Phishing reaches two people" }],
          },
          {
            marker: "-",
            badge: { kind: "badge", label: "Backup", color: "grey" },
            content: [{ kind: "text", text: "Wipe fails" }],
          },
          {
            marker: "-",
            badge: null,
            content: [{ kind: "text", text: "plain item" }],
          },
        ],
      },
      {
        kind: "list",
        ordered: true,
        items: [
          {
            marker: "12.",
            badge: null,
            content: [{ kind: "text", text: "numbered as typed" }],
          },
        ],
      },
      { kind: "code", text: "rule beacon:\n  every 60 s" },
      {
        kind: "strip",
        segments: [
          { words: "2 Nov", color: "grey" },
          { words: "3 Nov: hash reused", color: "red" },
        ],
      },
      {
        kind: "paragraph",
        lines: [
          [
            { kind: "text", text: "Legend " },
            { kind: "swatch", words: "Compromised", color: "red" },
            { kind: "text", text: " and " },
            { kind: "badge", label: "A", color: "blue" },
          ],
        ],
      },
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
    for (const line of hostile)
      expect(parseText(line)).toEqual([
        { kind: "paragraph", lines: [[{ kind: "text", text: line }]] },
      ]);
    // Unknown colors, lone segments, unclosed fences and emphasis stay text.
    expect(parseInline(":badge[1]{.green} :seg[x]{.red} **open")).toEqual([
      { kind: "text", text: ":badge[1]{.green} :seg[x]{.red} **open" },
    ]);
    expect(parseText("```\nnot closed")).toEqual([
      {
        kind: "paragraph",
        lines: [
          [{ kind: "text", text: "```" }],
          [{ kind: "text", text: "not closed" }],
        ],
      },
    ]);
    // Emphasis and code hold plain characters; markup inside stays typed.
    expect(parseInline("**<b>x</b>** `{{ y }}`")).toEqual([
      { kind: "strong", text: "<b>x</b>" },
      { kind: "text", text: " " },
      { kind: "code", text: "{{ y }}" },
    ]);
    expect(parseInline(":badge[<i>A</i>]{.red}")).toEqual([
      { kind: "badge", label: "<i>A</i>", color: "red" },
    ]);
  });
});
