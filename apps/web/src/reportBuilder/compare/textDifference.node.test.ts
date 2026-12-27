import { describe, expect, it } from "vitest";

import {
  differenceBudget,
  type TextRun,
  textDifference,
} from "./textDifference";

const marked = (runs: readonly TextRun[]) =>
  runs.filter((run) => run.marked).map((run) => run.text);
const whole = (runs: readonly TextRun[]) =>
  runs.map((run) => run.text).join("");
const plain = (text: string): TextRun => ({ text, marked: false });
const mark = (text: string): TextRun => ({ text, marked: true });

describe("text difference", () => {
  it("marks the words of each text that the other lacks, a name or a path as one word and white space never, and gives each text back whole", () => {
    // One word of a sentence, on both sides, and nothing else.
    expect(
      textDifference(
        "First slide, second analyst",
        "First slide, first analyst",
        "words",
      ),
    ).toEqual({
      before: [plain("First slide, "), mark("second"), plain(" analyst")],
      after: [plain("First slide, "), mark("first"), plain(" analyst")],
    });
    // A word ends at white space only: a host name, an address or a path
    // is marked whole, with the punctuation it holds.
    for (const [before, after, removed, added] of [
      [
        "Host WS-207 was isolated",
        "Host WS-215 was isolated",
        "WS-207",
        "WS-215",
      ],
      [
        "from 10.0.0.5 at noon",
        "from 10.0.0.50 at noon",
        "10.0.0.5",
        "10.0.0.50",
      ],
      [
        "ran C:\\Users\\bob\\run.exe twice",
        "ran C:\\Users\\alice\\run.exe twice",
        "C:\\Users\\bob\\run.exe",
        "C:\\Users\\alice\\run.exe",
      ],
      [
        "**Scope**",
        "**Scope and timing**",
        "**Scope**",
        "**Scope and timing**",
      ],
    ] as const) {
      const difference = textDifference(before, after, "words");
      expect(marked(difference.before)).toEqual([removed]);
      expect(marked(difference.after)).toEqual([added]);
    }
    // Marked words that follow one another are one run, with the space
    // between them; a word between two marks that both hold parts them.
    expect(textDifference("a b c d e", "a x y d z", "words")).toEqual({
      before: [plain("a "), mark("b c"), plain(" d "), mark("e")],
      after: [plain("a "), mark("x y"), plain(" d "), mark("z")],
    });
    // One side may have nothing to mark.
    expect(textDifference("isolated", "isolated at noon", "words")).toEqual({
      before: [plain("isolated")],
      after: [plain("isolated "), mark("at noon")],
    });
    // A word the other holds elsewhere is marked where it moved from and to,
    // and a repeated word where one of it went.
    expect(
      textDifference("alpha beta gamma", "gamma alpha beta", "words"),
    ).toEqual({
      before: [plain("alpha beta "), mark("gamma")],
      after: [mark("gamma"), plain(" alpha beta")],
    });
    const repeated = textDifference("the the cat", "the cat", "words");
    expect(marked(repeated.before)).toEqual(["the"]);
    expect(marked(repeated.after)).toEqual([]);
    // White space alone is no difference to mark: both texts show as stored.
    expect(textDifference("a  b\n c\n", "a b c", "words")).toEqual({
      before: [plain("a  b\n c\n")],
      after: [plain("a b c")],
    });
    // Equal texts have no mark; a text that holds nothing has no run.
    expect(textDifference("same text", "same text", "words")).toEqual({
      before: [plain("same text")],
      after: [plain("same text")],
    });
    expect(textDifference("", "new", "words")).toEqual({
      before: [],
      after: [mark("new")],
    });
    expect(textDifference(" \n", "", "words")).toEqual({
      before: [plain(" \n")],
      after: [],
    });
    // Each side is its own text, character for character, and what is not
    // marked is the same words on both sides.
    const unmarkedWords = (runs: readonly TextRun[]) =>
      runs
        .filter((run) => !run.marked)
        .flatMap((run) => run.text.match(/\S+/gu) ?? []);
    for (const [before, after] of [
      ["  Leading and trailing  ", "Leading  or trailing\n"],
      ["one\n\ntwo three\tfour", "one two\n\nthree five four six"],
      ["x y x y x", "y x y x y"],
      ["tab\there", "tab here"],
      ["émoji 🙂 here", "émoji 🙃 here"],
    ] as const) {
      const difference = textDifference(before, after, "words");
      expect(whole(difference.before)).toBe(before);
      expect(whole(difference.after)).toBe(after);
      expect(unmarkedWords(difference.before)).toEqual(
        unmarkedWords(difference.after),
      );
    }
  });

  it("marks the lines of each Mermaid text that the other lacks, a changed line on both sides with its indentation, and no blank line", () => {
    const before = "flowchart LR\n  A --> B\n\n  B --> C\n";
    const after = "flowchart LR\n  A --> B\n\n  B --> D\n  D --> E\n";
    expect(textDifference(before, after, "lines")).toEqual({
      before: [
        plain("flowchart LR\n  A --> B\n\n"),
        mark("  B --> C"),
        plain("\n"),
      ],
      after: [
        plain("flowchart LR\n  A --> B\n\n"),
        mark("  B --> D\n  D --> E"),
        plain("\n"),
      ],
    });
    // A line is compared whole: one word changed marks the line, and so does
    // its indentation.
    expect(
      marked(
        textDifference("A-->B\n  note right", "A-->B\n    note right", "lines")
          .before,
      ),
    ).toEqual(["  note right"]);
    const reworded = textDifference(
      "sequenceDiagram\n  A->>B: hello there",
      "sequenceDiagram\n  A->>B: hello again",
      "lines",
    );
    expect(marked(reworded.before)).toEqual(["  A->>B: hello there"]);
    expect(marked(reworded.after)).toEqual(["  A->>B: hello again"]);
    // Blank lines, and lines of spaces, are no difference to mark.
    expect(textDifference("A\n\n   \nB", "A\nB\n", "lines")).toEqual({
      before: [plain("A\n\n   \nB")],
      after: [plain("A\nB\n")],
    });
    // A moved line is marked where it left and where it went.
    const moved = textDifference("one\ntwo\nthree", "three\none\ntwo", "lines");
    expect(marked(moved.before)).toEqual(["three"]);
    expect(marked(moved.after)).toEqual(["three"]);
    // A long line of spaces is read once.
    const spaces = " ".repeat(64 * 1024);
    expect(textDifference(spaces, `${spaces}\nA`, "lines").after).toEqual([
      plain(`${spaces}\n`),
      mark("A"),
    ]);
  });

  it("marks word by word up to its budget of edits and the differing stretch whole past it, and counts no word the other text lacks", () => {
    // Words both texts hold, in the opposite order: all but one are edits on
    // each side.
    const reversed = (count: number) => {
      const words = Array.from({ length: count }, (_, index) => `w${index}`);
      return textDifference(
        `start ${words.join(" ")} end`,
        `start ${[...words].reverse().join(" ")} end`,
        "words",
      );
    };
    const within = differenceBudget / 2 + 1;
    const exact = reversed(within);
    // 2 x (count - 1) edits: at the budget, one word of the stretch is kept.
    expect(marked(exact.before)).toHaveLength(1);
    expect(marked(exact.before)[0]?.split(" ")).toHaveLength(within - 1);
    expect(marked(exact.after)[0]?.split(" ")).toHaveLength(within - 1);
    const past = reversed(within + 1);
    expect(past.before[0]).toEqual(plain("start "));
    expect(past.before.at(-1)).toEqual(plain(" end"));
    expect(marked(past.before)).toHaveLength(1);
    expect(marked(past.before)[0]?.split(" ")).toHaveLength(within + 1);
    expect(marked(past.after)[0]?.split(" ")).toHaveLength(within + 1);
    // Words the other text holds nowhere are marked whatever their number,
    // and the words both hold among them stay unmarked.
    const count = differenceBudget * 3;
    const mine = Array.from({ length: count }, (_, index) => `m${index}`);
    const theirs = Array.from({ length: count }, (_, index) => `t${index}`);
    const unlike = textDifference(
      `${mine.slice(0, count / 2).join(" ")} kept ${mine.slice(count / 2).join(" ")}`,
      `${theirs.slice(0, count / 2).join(" ")} kept ${theirs.slice(count / 2).join(" ")}`,
      "words",
    );
    expect(unlike.before.filter((run) => !run.marked)).toEqual([
      plain(" kept "),
    ]);
    expect(unlike.after.filter((run) => !run.marked)).toEqual([
      plain(" kept "),
    ]);
  });
});
