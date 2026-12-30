import type { TextContent } from "@cartulary/slide-kit";
import { undo } from "prosemirror-history";
import { type EditorState, TextSelection } from "prosemirror-state";
import { describe, expect, it } from "vitest";

import { commandTransaction, textFormState } from "./slideTextCommands";
import {
  editorDocument,
  isLabel,
  shownContent,
  storedContent,
} from "./slideTextDocument";
import {
  act,
  bullets,
  code,
  editing,
  form,
  numbers,
  paragraph,
  placeOf,
  plain,
  select,
  stateOf,
  stored,
  strip,
} from "./slideTextTestSupport";

const selectedText = (state: EditorState) =>
  state.doc.textBetween(state.selection.from, state.selection.to, "|");

describe("slide text document", () => {
  it("gives back every form of slide text as it was stored", () => {
    const content: TextContent = [
      {
        kind: "paragraph",
        lines: [
          [plain("a"), plain("b"), plain("c"), { kind: "bold", text: "d" }],
          [
            { kind: "bold", text: "e" },
            { kind: "bold", text: "f" },
            { kind: "italic", text: " " },
            { kind: "code", text: "**g**" },
            { kind: "badge", text: "KEY", color: "red" },
            { kind: "badge", text: "KEY", color: "red" },
            { kind: "swatch", text: "⚠️", color: "dashed" },
          ],
        ],
      },
      { kind: "code", text: "x = 1\n\n", language: "shell" },
      { kind: "code", text: "", language: null },
      numbers(["7.", "seven"], ["(b)", ""], ["7.", "again"]),
      bullets("one", ""),
      {
        kind: "strip",
        segments: [
          { text: "09:41", color: "red" },
          { text: "10:02", color: "grey" },
        ],
      },
    ];
    const doc = editorDocument(content);
    doc.check();
    expect(shownContent(doc)).toEqual(content);
    expect(storedContent(content)).toEqual(content);
    expect(storedContent(shownContent(editorDocument([])))).toEqual([]);
  });
});

describe("slide text commands", () => {
  it("forms and unforms the selected characters and keeps every one", () => {
    let state = editing([paragraph("mail from admin")], "from");
    for (const name of ["bold", "italic", "code"] as const) {
      state = form(state, name);
      expect(stored(state)).toEqual([
        {
          kind: "paragraph",
          lines: [
            [plain("mail "), { kind: name, text: "from" }, plain(" admin")],
          ],
        },
      ]);
      expect([...textFormState(state).selected]).toEqual([name]);
    }
    expect(stored(form(state, "code"))).toEqual([paragraph("mail from admin")]);

    const typed = form(select(state, state.selection.from), "bold");
    expect(textFormState(typed).selected.has("bold")).toBe(true);
    expect(stored(typed.apply(typed.tr.insertText("X")))).toEqual([
      {
        kind: "paragraph",
        lines: [
          [
            plain("mail "),
            { kind: "bold", text: "X" },
            { kind: "code", text: "from" },
            plain(" admin"),
          ],
        ],
      },
    ]);
  });

  it("makes badges and swatches of the selected words of each line", () => {
    const state = editing([paragraph("one two", "three")], " two", "three");
    const badges = form(state, "badge");
    expect(stored(badges)).toEqual([
      {
        kind: "paragraph",
        lines: [
          [plain("one "), { kind: "badge", text: "two", color: "grey" }],
          [{ kind: "badge", text: "three", color: "grey" }],
        ],
      },
    ]);
    expect([...textFormState(badges).selected]).toEqual(["badge"]);
    const red = act(badges, { kind: "color", color: "red" });
    expect(textFormState(red).color).toEqual({ value: "red" });
    const swatches = form(red, "swatch");
    expect(stored(swatches)).toEqual([
      {
        kind: "paragraph",
        lines: [
          [plain("one "), { kind: "swatch", text: "two", color: "red" }],
          [{ kind: "swatch", text: "three", color: "red" }],
        ],
      },
    ]);
    expect(stored(form(swatches, "swatch"))).toEqual([
      paragraph("one two", "three"),
    ]);
    const spaced = editing([paragraph("one two three")], "two ");
    expect(stored(form(spaced, "badge"))).toEqual([
      {
        kind: "paragraph",
        lines: [
          [
            plain("one "),
            { kind: "badge", text: "two", color: "grey" },
            plain(" three"),
          ],
        ],
      },
    ]);
  });

  it("starts an empty badge to type in and drops it when the caret leaves", () => {
    const word = editing([paragraph("mail")], "mail");
    const state = form(select(word, word.selection.from), "badge");
    expect(isLabel(state.selection.$from.parent)).toBe(true);
    expect(stored(state)).toEqual([paragraph("mail")]);
    expect(shownContent(select(state, state.doc.content.size - 1).doc)).toEqual(
      [paragraph("mail")],
    );
    expect(stored(state.apply(state.tr.insertText("KEY")))).toEqual([
      {
        kind: "paragraph",
        lines: [[{ kind: "badge", text: "KEY", color: "grey" }, plain("mail")]],
      },
    ]);
  });

  it("gives whole lines a list, a code block or a strip and takes it away", () => {
    const content = [paragraph("before", "one", "two", "after")];
    const state = editing(content, "ne", "tw");
    const forms = [
      ["bullets", bullets("one", "two")],
      ["numbers", numbers(["1.", "one"], ["2.", "two"])],
      ["code_block", code("one\ntwo")],
      ["strip", strip("one", "two")],
    ] as const;
    for (const [name, made] of forms) {
      const formed = form(state, name);
      expect(stored(formed)).toEqual([
        paragraph("before"),
        made,
        paragraph("after"),
      ]);
      expect(selectedText(formed).replace(/[|\n]/, " ")).toBe("ne tw");
      expect(textFormState(formed).selected.has(name)).toBe(true);
      const back = form(formed, name);
      expect(stored(back)).toEqual([
        paragraph("before"),
        paragraph("one", "two"),
        paragraph("after"),
      ]);
    }
    // Lines that join a strip or a code block leave it as it was: its
    // segments keep their colors, and the code its language.
    const two = editing([strip("one", "two")], "one");
    const red = act(two, { kind: "color", color: "red" });
    const segments = [
      { text: "one", color: "red" },
      { text: "two", color: "grey" },
    ] as const;
    expect(stored(red)).toEqual([{ kind: "strip", segments }]);
    // Up to the next segment's first character, that segment is not selected.
    const upToTwo = select(
      stateOf([strip("one", "two")]),
      placeOf(two, "one"),
      placeOf(two, "two"),
    );
    expect(stored(act(upToTwo, { kind: "color", color: "red" }))).toEqual([
      { kind: "strip", segments },
    ]);
    const longer = editing(
      [{ kind: "strip", segments }, paragraph("three")],
      "one",
      "three",
    );
    expect(stored(form(longer, "strip"))).toEqual([
      {
        kind: "strip",
        segments: [...segments, { text: "three", color: "grey" }],
      },
    ]);
    const script = { ...code("ls"), language: "shell" } as const;
    expect(
      stored(
        form(editing([script, paragraph("pwd")], "ls", "pwd"), "code_block"),
      ),
    ).toEqual([{ ...script, text: "ls\npwd" }]);
  });

  it("turns paragraphs into code and back without joining any lines", () => {
    const content = [paragraph("a", "b"), paragraph("c"), bullets("d", "")];
    const formed = form(editing(content, "a", "d"), "code_block");
    expect(stored(formed)).toEqual([code("a\nb\n\nc\nd"), bullets("")]);
    expect(stored(form(formed, "code_block"))).toEqual([
      paragraph("a", "b"),
      paragraph("c", "d"),
      bullets(""),
    ]);
    const blank = editing([code("a\n \nb")], "a", "b");
    expect(stored(form(blank, "code_block"))).toEqual([
      paragraph("a", " ", "b"),
    ]);
  });

  it("changes a list's kind and takes only the touched items out of it", () => {
    const content = [bullets("a", "b", "c"), numbers(["4.", "x"], ["5.", "y"])];
    const middle = editing(content, "b");
    expect(stored(form(middle, "bullets"))).toEqual([
      bullets("a"),
      paragraph("b"),
      bullets("c"),
      numbers(["4.", "x"], ["5.", "y"]),
    ]);
    // The items join the numbered list below, which keeps its start.
    expect(stored(form(editing(content, "b", "c"), "numbers"))).toEqual([
      bullets("a"),
      numbers(["4.", "b"], ["5.", "c"], ["6.", "x"], ["7.", "y"]),
    ]);
  });

  it("numbers a list from its start only when its items change", () => {
    const odd = [numbers(["7.", "a"], ["7.", "b"], ["x)", "c"])];
    const state = editing(odd, "b");
    // Typing and running forms keep every marker as it is.
    expect(stored(form(state, "bold"))[0]).toMatchObject({
      items: [{ marker: "7." }, { marker: "7." }, { marker: "x)" }],
    });
    const { $from } = state.selection;
    const removed = state.apply(state.tr.delete($from.before(), $from.after()));
    expect(stored(removed)).toEqual([numbers(["7.", "a"], ["8.", "c"])]);
    let restored = removed;
    undo(removed, (transaction) => {
      restored = removed.apply(transaction);
    });
    expect(stored(restored)).toEqual(odd);

    const first = editing(odd, "a");
    const start = first.selection.$from;
    expect(
      stored(first.apply(first.tr.delete(start.before(), start.after()))),
    ).toEqual([numbers(["7.", "b"], ["8.", "c"])]);
    // The part split off below keeps the number its first item had.
    const split = editing(
      [numbers(["3.", "a"], ["4.", "b"], ["5.", "c"])],
      "b",
    );
    expect(stored(form(split, "numbers"))).toEqual([
      numbers(["3.", "a"]),
      paragraph("b"),
      numbers(["5.", "c"]),
    ]);
  });

  it("sets a numbered list's start and a code block's language", () => {
    const state = editing([numbers(["1.", "a"], ["2.", "b"]), code("ls")], "b");
    expect(textFormState(state).start).toEqual({ value: 1 });
    const started = act(state, { kind: "start", start: 12 });
    expect(stored(started)[0]).toEqual(numbers(["12.", "a"], ["13.", "b"]));
    expect(textFormState(started).start).toEqual({ value: 12 });
    expect(
      commandTransaction(state, { kind: "color", color: "red" }),
    ).toBeNull();
    const block = editing([code("ls")], "ls");
    expect(textFormState(block).available.has("bold")).toBe(false);
    expect(textFormState(block).language).toEqual({ value: null });
    expect(stored(act(block, { kind: "language", language: "shell" }))).toEqual(
      [{ kind: "code", text: "ls", language: "shell" }],
    );
    const both = editing(
      [{ kind: "code", text: "ls", language: "shell" }, code("dir")],
      "ls",
      "dir",
    );
    expect(textFormState(both).language).toEqual({ value: undefined });
  });

  it("keeps an empty line or paragraph only while the caret is in it", () => {
    const state = editing([paragraph("a", "b")], "b");
    const at = state.selection.from;
    const { tr } = state;
    tr.insert(at, state.schema.node("line_break"));
    const inside = state.apply(
      tr.setSelection(TextSelection.create(tr.doc, at)),
    );
    expect(shownContent(inside.doc)).toEqual([
      { kind: "paragraph", lines: [[plain("a")], [], [plain("b")]] },
    ]);
    expect(stored(inside)).toEqual([paragraph("a", "b")]);
    expect(shownContent(select(inside, 1).doc)).toEqual([paragraph("a", "b")]);
  });
});
