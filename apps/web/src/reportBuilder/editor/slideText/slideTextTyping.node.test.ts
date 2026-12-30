import {
  checkDeckDocument,
  deckSchemaID,
  type JSONValue,
  type TextContent,
  type TextNode,
} from "@cartulary/slide-kit";
import { redo, undo } from "prosemirror-history";
import type { EditorState, Transaction } from "prosemirror-state";
import { CellSelection, cellAround, inSameTable } from "prosemirror-tables";
import { describe, expect, it } from "vitest";

import type { TextCommand } from "../textForms";
import { copyText, pasteText, slideTextType } from "./slideTextClipboard";
import { commandTransaction } from "./slideTextCommands";
import { editorBlocks } from "./slideTextLines";
import { selectionBetween, WholeText } from "./slideTextSelection";
import { toCell } from "./slideTextTables";
import {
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
  table,
} from "./slideTextTestSupport";
import {
  crossLabelEdge,
  deleteBeside,
  endLine,
  paragraphBeside,
  typeText,
} from "./slideTextTyping";

const badge = (text: string) =>
  ({ kind: "badge", text, color: "red" }) as const;

/** The caret before `word`, or behind it. */
const caretBefore = (content: TextContent, word: string) => {
  const state = stateOf(content);
  return select(state, placeOf(state, word));
};
const caretBehind = (content: TextContent, word: string) => {
  const state = stateOf(content);
  return select(state, placeOf(state, word, true));
};
const change = (
  state: EditorState,
  make: (tr: Transaction) => Transaction | null,
) => {
  const transaction = make(state.tr);
  if (!transaction) throw new Error("the key is left to the browser");
  return state.apply(transaction);
};
const enter = (state: EditorState) =>
  change(state, (tr) => endLine(tr, "block"));
const type = (state: EditorState, text: string) =>
  change(state, (tr) => typeText(tr, text));
const backspace = (state: EditorState) =>
  change(state, (tr) => deleteBeside(tr, -1));
const forward = (state: EditorState) =>
  change(state, (tr) => deleteBeside(tr, 1));

/** A clipboard as a browser gives it to a copy or a paste. */
function clipboard(entries: Readonly<Record<string, string>> = {}) {
  const held = new Map(Object.entries(entries));
  return {
    getData: (name: string) => held.get(name) ?? "",
    setData: (name: string, data: string) => {
      held.set(name, data);
    },
  } as unknown as DataTransfer;
}

describe("typing slide text", () => {
  it("stores typed marks as the characters they are", () => {
    const marks = "**a** - b `c` :badge[K]{.red} 1. d";
    expect(stored(type(stateOf([]), marks))).toEqual([paragraph(marks)]);
  });

  it("ends the line, the paragraph, the item or the segment with a line end", () => {
    expect(
      stored(type(enter(caretBehind([paragraph("ab")], "a")), "x")),
    ).toEqual([paragraph("a"), paragraph("xb")]);
    const line = change(caretBehind([paragraph("ab")], "a"), (tr) =>
      endLine(tr, "line"),
    );
    expect(stored(line)).toEqual([paragraph("a", "b")]);
    expect(
      stored(enter(caretBehind([numbers(["4.", "ab"], ["5.", "c"])], "a"))),
    ).toEqual([numbers(["4.", "a"], ["5.", "b"], ["6.", "c"])]);
    expect(stored(enter(caretBehind([strip("ab")], "a")))).toEqual([
      strip("a", "b"),
    ]);
    expect(stored(enter(caretBehind([code("ab")], "a")))).toEqual([
      code("a\nb"),
    ]);
    const label: TextNode = {
      kind: "paragraph",
      lines: [[plain("x"), badge("KEY"), plain("y")]],
    };
    expect(stored(enter(caretBehind([label], "K")))).toEqual([
      { kind: "paragraph", lines: [[plain("x"), badge("K")]] },
      { kind: "paragraph", lines: [[badge("EY"), plain("y")]] },
    ]);
  });

  it("opens a line above when a line ends before its first character", () => {
    const above = enter(caretBefore([paragraph("b")], "b"));
    expect(stored(above)).toEqual([paragraph("b")]);
    expect(stored(type(above, "a"))).toEqual([paragraph("a"), paragraph("b")]);
    const line = change(caretBefore([paragraph("b")], "b"), (tr) =>
      endLine(tr, "line"),
    );
    expect(stored(type(line, "a"))).toEqual([paragraph("a", "b")]);
    // An item can be empty, so there the caret goes on with its text.
    expect(stored(type(enter(caretBefore([bullets("b")], "b")), "a"))).toEqual([
      bullets("", "ab"),
    ]);
  });

  it("leaves a list or a strip from an item or segment without text", () => {
    const item = enter(caretBehind([bullets("a", "b")], "b"));
    expect(stored(item)).toEqual([bullets("a", "b", "")]);
    expect(stored(type(enter(item), "c"))).toEqual([
      bullets("a", "b"),
      paragraph("c"),
    ]);
    const segment = enter(caretBehind([strip("a")], "a"));
    expect(stored(type(enter(segment), "c"))).toEqual([
      strip("a"),
      paragraph("c"),
    ]);
    const below = change(stateOf([code("a")]), (tr) => paragraphBeside(tr, 1));
    expect(stored(type(below, "c"))).toEqual([code("a"), paragraph("c")]);
    const above = change(stateOf([code("a")]), (tr) => paragraphBeside(tr, -1));
    expect(stored(type(above, "c"))).toEqual([paragraph("c"), code("a")]);
  });

  it("deletes over a line's edge one line at a time", () => {
    const content = [paragraph("a", "b"), numbers(["4.", "c"], ["5.", "d"])];
    expect(stored(backspace(caretBefore(content, "b")))).toEqual([
      paragraph("ab"),
      content[1],
    ]);
    // The first Backspace takes the item out of its list, the next joins it.
    const out = backspace(caretBefore(content, "c"));
    expect(stored(out)).toEqual([
      content[0],
      paragraph("c"),
      numbers(["4.", "d"]),
    ]);
    expect(stored(backspace(out))).toEqual([
      paragraph("a", "bc"),
      numbers(["4.", "d"]),
    ]);
    expect(stored(backspace(caretBefore(content, "d")))).toEqual([
      content[0],
      numbers(["4.", "cd"]),
    ]);
    expect(stored(forward(caretBehind(content, "b")))).toEqual([
      paragraph("a", "bc"),
      numbers(["4.", "d"]),
    ]);
    expect(
      stored(forward(caretBehind([bullets("a"), paragraph("b", "c")], "a"))),
    ).toEqual([bullets("ab"), paragraph("c")]);
    expect(
      stored(forward(caretBehind([strip("a"), bullets("b", "c")], "a"))),
    ).toEqual([strip("ab"), bullets("c")]);
  });

  it("keeps the lines of code whose start is deleted with the text above", () => {
    const state = editing([paragraph("ab"), code("cd\nef")], "b", "c");
    expect(stored(change(state, (tr) => deleteBeside(tr, -1)))).toEqual([
      paragraph("ad", "ef"),
    ]);
  });

  it("keys beside a badge act on the side the caret is on", () => {
    const content: TextContent = [
      { kind: "paragraph", lines: [[plain("a"), badge("KEY"), plain("b")]] },
    ];
    const outside = select(
      stateOf(content),
      placeOf(stateOf(content), "KEY", true) + 1,
    );
    const inside = change(outside, (tr) => crossLabelEdge(tr, -1));
    expect(stored(type(outside, "x"))).toEqual([
      { kind: "paragraph", lines: [[plain("a"), badge("KEY"), plain("xb")]] },
    ]);
    expect(stored(type(inside, "x"))).toEqual([
      { kind: "paragraph", lines: [[plain("a"), badge("KEYx"), plain("b")]] },
    ]);
    for (const state of [outside, inside])
      expect(stored(backspace(state))).toEqual([
        { kind: "paragraph", lines: [[plain("a"), badge("KE"), plain("b")]] },
      ]);
    let gone = inside;
    for (let count = 0; count < 4; count += 1) gone = backspace(gone);
    expect(stored(gone)).toEqual([paragraph("ab")]);
    expect(crossLabelEdge(caretBefore(content, "b").tr, 1)).toBeNull();
    // Key by key the caret stands on both sides of each edge, also coming
    // from the character beside it, in either direction.
    const places = (from: EditorState, direction: 1 | -1) => {
      const seen = [from.selection.from];
      let state = from;
      for (;;) {
        const step = crossLabelEdge(state.tr, direction);
        if (!step) return seen;
        state = state.apply(step);
        seen.push(state.selection.from);
      }
    };
    const short: TextContent = [
      { kind: "paragraph", lines: [[plain("a"), badge("⚠️"), plain("b")]] },
    ];
    const ends = [select(stateOf(short), 1), caretBehind(short, "b")] as const;
    expect(places(ends[0], 1)).toEqual([1, 2, 3, 5, 6]);
    expect(places(ends[1], -1)).toEqual([7, 6, 5, 3, 2]);
  });

  it("selects all of the text from its first character to its last and types over every block of it", () => {
    const content: TextContent = [
      {
        kind: "list",
        ordered: false,
        items: [{ marker: "", content: [badge("12"), plain("a")] }],
      },
      strip("one", "two"),
    ];
    const state = stateOf(content);
    const all = state.apply(state.tr.setSelection(new WholeText(state.doc)));
    const { anchor, head } = all.selection;
    // Both ends are places in the text: in the margin's badge, and behind
    // the last segment's last character.
    expect([anchor, head]).toEqual([
      placeOf(all, "12"),
      placeOf(all, "two", true),
    ]);
    expect(stored(change(all, (tr) => tr.insertText("x")))).toEqual([
      paragraph("x"),
    ]);
    expect(stored(change(all, (tr) => tr.deleteSelection()))).toEqual([]);
    // It is all of the text again when Undo brings it back.
    let back = change(all, (tr) => tr.deleteSelection());
    undo(back, (transaction) => {
      back = back.apply(transaction);
    });
    expect(stored(back)).toEqual(content);
    expect(back.selection).toBeInstanceOf(WholeText);
  });

  it("deletes a character together with its variation selector", () => {
    const sign = [paragraph("a⚠️b")];
    expect(stored(backspace(caretBefore(sign, "b")))).toEqual([
      paragraph("ab"),
    ]);
    expect(stored(forward(caretBehind(sign, "a")))).toEqual([paragraph("ab")]);
    // No caret stands between the two, and no selection starts or ends
    // there: the selector is not drawn.
    const open = stateOf(sign);
    expect(select(open, 3).selection.from).toBe(4);
    for (const [anchor, head] of [
      [1, 3],
      [3, 1],
    ] as const) {
      const { from, to } = select(open, anchor, head).selection;
      expect([from, to]).toEqual([1, 4]);
    }
    expect(deleteBeside(caretBefore([paragraph("ab")], "b").tr, -1)).toBeNull();
  });
});

describe("copying and pasting slide text", () => {
  const forms: TextContent = [
    { kind: "paragraph", lines: [[plain("a "), { kind: "bold", text: "b" }]] },
    numbers(["7.", "one"], ["8.", "two"]),
  ];

  it("keeps the forms of its own copies and gives others the characters", () => {
    const state = editing(forms, "a ", "two");
    const data = clipboard();
    copyText(state, data);
    expect(data.getData("text/plain")).toBe("a b\n\n7. one\n8. two");
    const pasted = pasteText(stateOf([]), data);
    expect(pasted && stored(stateOf([]).apply(pasted))).toEqual(forms);
    // Into a list its lines go as items, with their forms.
    const item = caretBehind([bullets("x")], "x");
    const items = pasteText(item, data);
    expect(items && stored(item.apply(items))).toEqual([
      {
        kind: "list",
        ordered: false,
        items: [
          {
            marker: "",
            content: [plain("xa "), { kind: "bold", text: "b" }],
          },
          { marker: "", content: [plain("one")] },
          { marker: "", content: [plain("two")] },
        ],
      },
    ]);
    // Into code, a strip or a badge a copy goes as its characters.
    const into = caretBehind([code("x")], "x");
    const typed = pasteText(into, data);
    expect(typed && stored(into.apply(typed))).toEqual([
      code("xa b\n\n7. one\n8. two"),
    ]);
    // A paragraph copied whole joins the text it is pasted into.
    copyText(editing([paragraph("ab")], "a", "ab"), data);
    const word = caretBehind([paragraph("xy")], "x");
    const joined = pasteText(word, data);
    expect(joined && stored(word.apply(joined))).toEqual([paragraph("xaby")]);
    const whole = stateOf([paragraph("ab")]);
    copyText(
      whole.apply(whole.tr.setSelection(new WholeText(whole.doc))),
      data,
    );
    const all = pasteText(word, data);
    expect(all && stored(word.apply(all))).toEqual([paragraph("xaby")]);
    // The first line pasted goes on the caret's. Items pasted below it are
    // new ones, numbered from the number they were copied with, and the list
    // they came from keeps its own.
    const list = numbers(["31.", "a"], ["32.", "b"], ["33.", "c"]);
    const above = caretBehind([paragraph("x"), list], "x");
    copyText(
      select(above, placeOf(above, "b"), placeOf(above, "c", true)),
      data,
    );
    const second = pasteText(above, data);
    expect(second && stored(above.apply(second))).toEqual([
      paragraph("xb"),
      numbers(["33.", "c"]),
      list,
    ]);
    // Lines of code stay lines of code.
    copyText(editing([code("a\nb\nc")], "a", "b"), data);
    const beside = caretBehind([paragraph("xy")], "x");
    const lines = pasteText(beside, data);
    expect(lines && stored(beside.apply(lines))).toEqual([
      paragraph("x"),
      code("a\nb"),
      paragraph("y"),
    ]);
  });

  it("reads no form from text that comes from elsewhere", () => {
    const outside = clipboard({
      "text/plain": "- **a**\r\nb\r\n\r\n1. c\n",
      "text/html": "<ul><li><b>a</b></li></ul>",
    });
    const paste = (state: EditorState) => {
      const transaction = pasteText(state, outside);
      if (!transaction) throw new Error("nothing pasted");
      return stored(state.apply(transaction));
    };
    expect(paste(stateOf([]))).toEqual([
      paragraph("- **a**", "b"),
      paragraph("1. c"),
    ]);
    expect(paste(caretBehind([bullets("x", "y")], "x"))).toEqual([
      bullets("x- **a**", "b", "1. c", "y"),
    ]);
    expect(paste(caretBehind([code("x")], "x"))).toEqual([
      code("x- **a**\nb\n\n1. c\n"),
    ]);
    expect(pasteText(stateOf([]), clipboard())).toBeNull();
    // Another page can put anything under the builder's own type.
    for (const data of [
      "{",
      '{"content":[{"type":"script"}]}',
      '{"content":[{"type":"strip","content":[{"type":"segment","attrs":{"color":"pink"}}]}]}',
      '{"content":[{"type":"list","attrs":{"ordered":false},"content":[{"type":"paragraph"}]}]}',
    ]) {
      const forged = clipboard({ "text/plain": "a", [slideTextType]: data });
      const pasted = pasteText(stateOf([]), forged);
      expect(pasted && stored(stateOf([]).apply(pasted))).toEqual([
        paragraph("a"),
      ]);
    }
  });
});

describe("any sequence of edits", () => {
  /** A repeatable sequence of numbers from 0 up to 1. */
  const sequence = (seed: number) => {
    let now = seed;
    return () => {
      now = (Math.imul(now, 1664525) + 1013904223) >>> 0;
      return now / 2 ** 32;
    };
  };
  const lineTexts = (state: EditorState) =>
    editorBlocks(state.doc).flatMap(({ lines }) =>
      lines
        .map((line) => state.doc.textBetween(line.from, line.to))
        .filter((text) => text !== ""),
    );
  /** The characters between two places that are no white space. */
  const charactersOf = (
    { doc }: EditorState,
    from: number,
    to = doc.content.size,
  ) => doc.textBetween(from, to).replaceAll(/\s/g, "");
  const problemOf = (content: TextContent) => {
    const block = {
      block_id: "b_1",
      kind: "text",
      height: null,
      step: 0,
      dimmed: false,
      sources: [],
      text: { content, size: "normal" },
      diagram: null,
      image: null,
    };
    const checked = checkDeckDocument({
      schema_id: deckSchemaID,
      slides: [
        {
          slide_id: "s_1",
          title: "",
          rows: [{ height: null, columns: [{ width: 12, blocks: [block] }] }],
          notes: "",
        },
      ],
    } as unknown as JSONValue);
    return checked.ok ? null : checked.details;
  };

  it("leaves content a deck can store, and no form loses a character", () => {
    const commands: TextCommand[] = [
      ...(
        [
          "bold",
          "italic",
          "code",
          "bullets",
          "numbers",
          "code_block",
          "strip",
          "table",
          "badge",
          "swatch",
        ] as const
      ).map((name): TextCommand => ({ kind: "form", form: name })),
      { kind: "color", color: "red" },
      { kind: "language", language: "shell" },
      { kind: "start", start: 40 },
    ];
    // These change what a table holds, and not the text of the lines left.
    const cellCommands: TextCommand[] = [
      { kind: "row_above" },
      { kind: "row_below" },
      { kind: "column_left" },
      { kind: "column_right" },
      { kind: "remove_rows" },
      { kind: "remove_columns" },
      { kind: "header_row" },
      { kind: "column_width", percent: 35 },
    ];
    const holdsTable = (state: EditorState) =>
      state.doc.children.some((node) => node.type.name === "table");
    let tables = 0;
    let cellSelections = 0;
    const texts = ["a", " b", "c\nd", "e\n\nf ", "⚠️", "**", "\t"];
    for (let seed = 1; seed <= 150; seed += 1) {
      const random = sequence(seed);
      const pick = <Value>(values: readonly Value[]) =>
        values[Math.floor(random() * values.length)] as Value;
      // Every other sequence starts on a table.
      let state = stateOf(
        seed % 2 === 0
          ? [
              table([
                ["a", "b"],
                ["", "c"],
              ]),
            ]
          : [],
      );
      let copied = clipboard({ "text/plain": "copied" });
      let copiedText = "copied";
      let copiedTable = false;
      for (let step = 0; step < 40; step += 1) {
        const lines = editorBlocks(state.doc).flatMap((block) => block.lines);
        const place = () => {
          const line = pick(lines);
          return line.from + Math.floor(random() * (line.to - line.from + 1));
        };
        const made = state;
        let pasted: string | null = null;
        const action = random();
        let transaction: Transaction | null = null;
        let command: TextCommand | null = null;
        if (action < 0.25) {
          const at = place();
          const to = random() < 0.4 ? at : place();
          // A place between two nodes of a line is no caret's: skip it.
          if (
            [at, to].every((pos) => state.doc.resolve(pos).parent.inlineContent)
          )
            state = state.apply(
              state.tr.setSelection(
                random() < 0.1
                  ? new WholeText(state.doc)
                  : selectionBetween(
                      state.doc.resolve(at),
                      state.doc.resolve(to),
                    ),
              ),
            );
          const cell = cellAround(state.selection.$from);
          if (cell && random() < 0.4) {
            const others: (typeof cell)[] = [];
            state.doc.descendants((node, pos) => {
              const other = state.doc.resolve(pos);
              if (node.type.name === "cell" && inSameTable(cell, other))
                others.push(other);
            });
            state = state.apply(
              state.tr.setSelection(new CellSelection(cell, pick(others))),
            );
          }
        } else if (action < 0.45) transaction = typeText(state.tr, pick(texts));
        else if (action < 0.55)
          transaction = endLine(state.tr, pick(["block", "line"] as const));
        else if (action < 0.65)
          transaction = deleteBeside(state.tr, pick([1, -1] as const));
        else if (action < 0.7)
          (random() < 0.7 ? undo : redo)(state, (done) => {
            transaction = done;
          });
        else if (action < 0.74) {
          if (state.selection.empty) continue;
          copied = clipboard();
          copyText(state, copied);
          const { from, to } = state.selection;
          copiedText = charactersOf(state, from, to);
          copiedTable = holdsTable(state);
        } else if (action < 0.79) {
          transaction = pasteText(state, copied);
          const { from, to } = state.selection;
          // Cells pasted on cells take the place of their text.
          if (transaction && !copiedTable && !holdsTable(state))
            pasted = `${charactersOf(state, 0, from)}${copiedText}${charactersOf(state, to)}`;
        } else if (action < 0.9) {
          command = pick(commands);
          transaction = commandTransaction(state, command);
        } else if (action < 0.96)
          transaction = commandTransaction(state, pick(cellCommands));
        else transaction = toCell(state.tr, pick([1, -1] as const));
        if (transaction) state = state.apply(transaction);
        const where = `seed ${seed}, step ${step}`;
        state.doc.check();
        const keys: unknown[] = [];
        state.doc.descendants((node) => {
          if ("key" in node.attrs) keys.push(node.attrs.key);
        });
        expect(new Set(keys).size, where).toBe(keys.length);
        if (holdsTable(state)) tables += 1;
        if (state.selection instanceof CellSelection) cellSelections += 1;
        // The deck refuses the change that would make a table too large, and
        // the editor keeps the text it had.
        const problem = problemOf(stored(state));
        if (/\.(widths|rows)$/.test(problem?.field ?? "")) {
          expect(problem?.limit, where).not.toBeNull();
          state = made;
          continue;
        }
        expect(problem, where).toBeNull();
        if (command) expect(lineTexts(state), where).toEqual(lineTexts(made));
        // Into code, a badge or a strip a copied list takes its markers.
        if (pasted !== null && !/[0-9]/.test(charactersOf(state, 0)))
          expect(charactersOf(state, 0).replaceAll("•", ""), where).toBe(
            pasted.replaceAll("•", ""),
          );
      }
    }
    expect(tables).toBeGreaterThan(1500);
    expect(cellSelections).toBeGreaterThan(200);
  });

  it("keeps the form a tool gave through Undo and Redo", () => {
    const first = editing([paragraph("mail")], "mail");
    let state = form(first, "numbers");
    const formed = stored(state);
    undo(state, (transaction) => {
      state = state.apply(transaction);
    });
    expect(stored(state)).toEqual([paragraph("mail")]);
    redo(state, (transaction) => {
      state = state.apply(transaction);
    });
    expect(stored(state)).toEqual(formed);
  });
});
