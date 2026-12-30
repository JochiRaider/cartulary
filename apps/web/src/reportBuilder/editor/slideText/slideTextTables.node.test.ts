import type { TextContent, TextNode } from "@cartulary/slide-kit";
import { undo } from "prosemirror-history";
import type { EditorState, Transaction } from "prosemirror-state";
import { CellSelection } from "prosemirror-tables";
import { describe, expect, it } from "vitest";

import type { TableCommand } from "../textForms";
import {
  copyText,
  dropText,
  pasteText,
  slideTextType,
} from "./slideTextClipboard";
import { commandTransaction, textFormState } from "./slideTextCommands";
import {
  editorDocument,
  shownContent,
  storedContent,
} from "./slideTextDocument";
import { leaveCells, tablePlace, toCell } from "./slideTextTables";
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
  selectCells,
  stateOf,
  stored,
  strip,
  table,
} from "./slideTextTestSupport";
import { deleteBeside, endLine, typeText } from "./slideTextTyping";

const caretBehind = (content: TextContent, word: string) => {
  const state = stateOf(content);
  return select(state, placeOf(state, word, true));
};
const caretBefore = (content: TextContent, word: string) => {
  const state = stateOf(content);
  return select(state, placeOf(state, word));
};
const change = (
  state: EditorState,
  make: (tr: Transaction) => Transaction | null,
) => {
  const transaction = make(state.tr);
  if (!transaction) throw new Error("nothing changed");
  return state.apply(transaction);
};
/** Where the caret is: its cell, and the text of the cell before it. */
function caret(state: EditorState) {
  const place = tablePlace(state.selection);
  const { parent, parentOffset } = state.selection.$head;
  return [
    place && [place.row, place.column],
    parent.textBetween(0, parentOffset, "", "\n"),
  ];
}
function clipboard(entries: Readonly<Record<string, string>> = {}) {
  const held = new Map(Object.entries(entries));
  return {
    getData: (name: string) => held.get(name) ?? "",
    setData: (name: string, data: string) => {
      held.set(name, data);
    },
  } as unknown as DataTransfer;
}
/** The clipboard with what is selected. */
const copyOf = (state: EditorState) => {
  const data = clipboard();
  copyText(state, data);
  return data;
};
const paste = (state: EditorState, data: DataTransfer) =>
  change(state, () => pasteText(state, data));

const hosts = table(
  [
    ["Time", "Host", "Note"],
    ["09:41", "WS207", "first"],
    ["10:02", "DC01", "second"],
  ],
  { header: true, widths: [20, 30, 50] },
);

describe("tables in slide text", () => {
  it("gives back a table as it was stored, with every kind of cell", () => {
    const content: TextContent = [
      {
        kind: "table",
        header: true,
        widths: [1, 100],
        rows: [
          [{ lines: [] }, { lines: [[plain("a"), plain("b")]] }],
          [
            {
              lines: [
                [
                  { kind: "badge", text: "KEY", color: "red" },
                  { kind: "bold", text: "WS207" },
                ],
                [{ kind: "swatch", text: "Compromised", color: "dashed" }],
              ],
            },
            { lines: [[{ kind: "code", text: "=1+1" }]] },
          ],
        ],
      },
    ];
    const doc = editorDocument(content);
    doc.check();
    expect(shownContent(doc)).toEqual(content);
    expect(storedContent(content)).toEqual(content);
  });

  it("makes a table of the selected lines, a row for each, and gives its lines back row by row", () => {
    const rows = editing([paragraph("mail", "logon", "dump")], "mail", "dump");
    expect(textFormState(rows).available.has("table")).toBe(true);
    const made = form(rows, "table");
    expect(stored(made)).toEqual([
      table([
        ["mail", ""],
        ["logon", ""],
        ["dump", ""],
      ]),
    ]);
    expect(textFormState(made).selected.has("table")).toBe(true);
    // The tool takes the form from the whole table, whichever cell the caret
    // is in, and an empty cell leaves no paragraph.
    const held = caretBehind(
      [
        table(
          [
            ["a", "b\nc"],
            ["", "d"],
          ],
          { header: true },
        ),
      ],
      "d",
    );
    expect(stored(form(held, "table"))).toEqual([
      paragraph("a"),
      paragraph("b", "c"),
      paragraph("d"),
    ]);
    // A line alone, or none, still makes two rows.
    expect(
      stored(form(caretBehind([paragraph("one")], "one"), "table")),
    ).toEqual([
      table([
        ["one", ""],
        ["", ""],
      ]),
    ]);
    const empty = form(stateOf([]), "table");
    expect(stored(empty)).toEqual([
      table([
        ["", ""],
        ["", ""],
      ]),
    ]);
    // Items, code and segments give their lines, a marker is not text.
    const others = [
      bullets("i"),
      numbers(["7.", "n"]),
      code("x\ny"),
      strip("s"),
    ];
    expect(stored(form(editing(others, "i", "s"), "table"))).toEqual([
      table([
        ["i", ""],
        ["n", ""],
        ["x", ""],
        ["y", ""],
        ["s", ""],
      ]),
    ]);
  });

  it("offers in a table the forms its cells take and no other form of a line", () => {
    const state = caretBehind([paragraph("above"), hosts], "WS207");
    const { available, selected, table: held } = textFormState(state);
    expect([...available].sort()).toEqual(
      ["badge", "bold", "code", "italic", "swatch", "table"].sort(),
    );
    expect([...selected]).toEqual(["table"]);
    expect(held).toEqual({ header: true, columnPercent: 30 });
    for (const name of ["bullets", "numbers", "code_block", "strip"] as const)
      expect(
        commandTransaction(state, { kind: "form", form: name }),
      ).toBeNull();
    // With text around it the selection is no longer the table's alone.
    const both = editing([paragraph("above"), hosts], "above", "WS207");
    expect(textFormState(both).available.has("table")).toBe(false);
    expect(textFormState(both).table).toBeNull();
    const outside = caretBehind([paragraph("above"), hosts], "above");
    expect(textFormState(outside).table).toBeNull();
    for (const kind of ["row_above", "header_row"] as const)
      expect(commandTransaction(outside, { kind })).toBeNull();
  });

  it("adds and removes rows and columns beside the caret's or the selected cells and leaves the rest as it was", () => {
    const at = caretBehind([hosts], "WS2");
    const result = (state: EditorState, kind: TableCommand["kind"]) =>
      stored(act(state, { kind } as TableCommand))[0];
    const rows = (hosts as Extract<TextNode, { kind: "table" }>).rows;
    const [head, one, two] = rows;
    const none = { lines: [] };
    const blank = [none, none, none];
    expect(result(at, "row_above")).toEqual({
      ...hosts,
      rows: [head, blank, one, two],
    });
    expect(result(at, "row_below")).toEqual({
      ...hosts,
      rows: [head, one, blank, two],
    });
    expect(result(at, "remove_rows")).toEqual({ ...hosts, rows: [head, two] });
    const withColumn = (column: number, widths: number[]) => ({
      ...hosts,
      widths,
      rows: rows.map((row) => [
        ...row.slice(0, column),
        none,
        ...row.slice(column),
      ]),
    });
    expect(result(at, "column_left")).toEqual(withColumn(1, [20, 30, 30, 50]));
    expect(result(at, "column_right")).toEqual(withColumn(2, [20, 30, 30, 50]));
    expect(result(at, "remove_columns")).toEqual({
      ...hosts,
      widths: [20, 50],
      rows: rows.map((row) => [...row.slice(0, 1), ...row.slice(2)]),
    });
    // The header stays set when the row above it or the headings change.
    expect(result(caretBehind([hosts], "Time"), "remove_rows")).toEqual({
      ...hosts,
      rows: [one, two],
    });
    // Selected cells: beside the first or the last, and all of them go.
    const some = selectCells(stateOf([hosts]), "Host", "first");
    expect(result(some, "row_above")).toMatchObject({
      rows: [blank, head, one, two],
    });
    expect(result(some, "row_below")).toMatchObject({
      rows: [head, one, blank, two],
    });
    expect(result(some, "column_left")).toEqual(
      withColumn(1, [20, 30, 30, 50]),
    );
    expect(result(some, "column_right")).toEqual(
      withColumn(3, [20, 30, 50, 50]),
    );
    expect(result(some, "remove_rows")).toEqual({ ...hosts, rows: [two] });
    expect(result(some, "remove_columns")).toEqual({
      ...hosts,
      widths: [20],
      rows: rows.map((row) => row.slice(0, 1)),
    });
    // The caret stays in the column of the row that takes the place.
    const removed = act(at, { kind: "remove_rows" });
    expect(caret(removed)).toEqual([[1, 1], "DC01"]);
    const last = act(caretBehind([hosts], "DC01"), { kind: "remove_rows" });
    expect(caret(last)).toEqual([[1, 1], "WS207"]);
    // Without a row or a column no table is left.
    const all = selectCells(stateOf([paragraph("a"), hosts]), "Time", "second");
    expect(stored(act(all, { kind: "remove_rows" }))).toEqual([paragraph("a")]);
    expect(stored(act(all, { kind: "remove_columns" }))).toEqual([
      paragraph("a"),
    ]);
  });

  it("sets whether the first row holds headings and the width of the caret's column", () => {
    const at = caretBehind([hosts], "DC01");
    const plainRows = act(at, { kind: "header_row" });
    expect(stored(plainRows)).toEqual([{ ...hosts, header: false }]);
    expect(stored(act(plainRows, { kind: "header_row" }))).toEqual([hosts]);
    const wide = act(at, { kind: "column_width", percent: 60 });
    expect(textFormState(wide).table).toEqual({
      header: true,
      columnPercent: 60,
    });
    expect(caret(wide)).toEqual(caret(at));
    let state = wide;
    undo(state, (transaction) => {
      state = state.apply(transaction);
    });
    expect(stored(state)).toEqual([hosts]);
  });

  it("goes from cell to cell row by row and adds a row behind the last", () => {
    let state = caretBefore([hosts], "Time");
    const seen: unknown[] = [];
    for (let step = 0; step < 9; step += 1) {
      state = change(state, (tr) => toCell(tr, 1));
      seen.push(caret(state));
    }
    expect(seen).toEqual([
      [[0, 1], "Host"],
      [[0, 2], "Note"],
      [[1, 0], "09:41"],
      [[1, 1], "WS207"],
      [[1, 2], "first"],
      [[2, 0], "10:02"],
      [[2, 1], "DC01"],
      [[2, 2], "second"],
      [[3, 0], ""],
    ]);
    expect(stored(state)[0]).toMatchObject({
      header: true,
      widths: [20, 30, 50],
      rows: [{}, {}, {}, [{ lines: [] }, { lines: [] }, { lines: [] }]],
    });
    const back = change(state, (tr) => toCell(tr, -1));
    expect(caret(back)).toEqual([[2, 2], "second"]);
    expect(toCell(caretBehind([hosts], "Time").tr, -1)).toBeNull();
    expect(toCell(caretBehind([paragraph("a")], "a").tr, 1)).toBeNull();
  });

  it("forms, empties and types over whole selected cells and no other", () => {
    const some = selectCells(stateOf([hosts]), "WS207", "second");
    const bolded = form(some, "bold");
    const bold = (text: string) => ({ lines: [[{ kind: "bold", text }]] });
    const cell = (text: string) => ({ lines: [[plain(text)]] });
    expect(stored(bolded)[0]).toMatchObject({
      rows: [
        [cell("Time"), cell("Host"), cell("Note")],
        [cell("09:41"), bold("WS207"), bold("first")],
        [cell("10:02"), bold("DC01"), bold("second")],
      ],
    });
    expect(bolded.selection).toBeInstanceOf(CellSelection);
    expect(stored(form(bolded, "bold"))).toEqual([hosts]);
    const badges = form(some, "badge");
    expect(stored(badges)[0]).toMatchObject({
      rows: [{}, [{}, { lines: [[{ kind: "badge", text: "WS207" }]] }, {}], {}],
    });
    expect(stored(form(badges, "badge"))).toEqual([hosts]);
    const emptied = change(some, (tr) => deleteBeside(tr, -1));
    expect(stored(emptied)).toEqual([
      table(
        [
          ["Time", "Host", "Note"],
          ["09:41", "", ""],
          ["10:02", "", ""],
        ],
        { header: true, widths: [20, 30, 50] },
      ),
    ]);
    expect(emptied.selection).toBeInstanceOf(CellSelection);
    // An arrow leaves them for the text of the cell the selection ends in.
    const back = change(some, (tr) => leaveCells(tr, "horiz", -1, false));
    expect(caret(back)).toEqual([[2, 2], ""]);
    const on = change(some, (tr) => leaveCells(tr, "horiz", 1, false));
    expect(caret(on)).toEqual([[2, 2], "second"]);
    // With Shift the library goes on to a further cell; without one they stay.
    expect(leaveCells(some.tr, "horiz", -1, true)).toBeNull();
    const stay = change(some, (tr) => leaveCells(tr, "vert", 1, true));
    expect(stay.selection.eq(some.selection)).toBe(true);
    // Typing over cells empties them and goes into the first.
    const typed = change(some, (tr) => typeText(tr, "x"));
    expect(caret(typed)).toEqual([[1, 1], "x"]);
    expect(stored(typed)).toEqual([
      table(
        [
          ["Time", "Host", "Note"],
          ["09:41", "x", ""],
          ["10:02", "", ""],
        ],
        { header: true, widths: [20, 30, 50] },
      ),
    ]);
  });

  it("ends lines in the same cell and joins no cell's text with another's or with text beside the table", () => {
    const at = caretBehind([hosts], "WS2");
    const ended = change(at, (tr) => endLine(tr, "block"));
    expect(caret(ended)).toEqual([[1, 1], "WS2\n"]);
    expect(stored(ended)[0]).toMatchObject({
      rows: [{}, [{}, { lines: [[plain("WS2")], [plain("07")]] }, {}], {}],
    });
    // A line of the cell without characters goes when the caret leaves it.
    const open = change(caretBehind([hosts], "WS207"), (tr) =>
      endLine(tr, "block"),
    );
    const text = (state: EditorState) =>
      state.doc.child(0).child(1).child(1).child(0);
    expect(text(open).childCount).toBe(2);
    expect(text(change(open, (tr) => toCell(tr, 1))).childCount).toBe(1);
    const whole = [paragraph("above"), hosts, paragraph("below")];
    const press = (state: EditorState, direction: 1 | -1) =>
      change(state, (tr) => deleteBeside(tr, direction));
    for (const [word, side, direction] of [
      ["WS207", "before", -1],
      ["WS207", "behind", 1],
      ["Time", "before", -1],
      ["second", "behind", 1],
    ] as const) {
      const state = (side === "before" ? caretBefore : caretBehind)(
        whole,
        word,
      );
      const pressed = press(state, direction);
      expect(stored(pressed), word).toEqual(whole);
      expect(pressed.selection.eq(state.selection), word).toBe(true);
    }
    // From beside the table the caret goes into its nearest cell.
    const above = press(caretBehind(whole, "above"), 1);
    expect([stored(above), caret(above)]).toEqual([whole, [[0, 0], ""]]);
    const below = press(caretBefore(whole, "below"), -1);
    expect([stored(below), caret(below)]).toEqual([whole, [[2, 2], "second"]]);
    // Text from beside a table into it is deleted with the table.
    const into = editing(whole, "ve", "WS207");
    expect(stored(press(into, -1))).toEqual([
      paragraph("abo"),
      paragraph("below"),
    ]);
  });

  it("copies cells with their forms and as characters a spreadsheet takes for text", () => {
    const content = [
      table(
        [
          ["=a", "b", "c"],
          ["-enc", "d\ne", "f"],
        ],
        { header: true, widths: [20, 30, 50] },
      ),
    ];
    const some = copyOf(selectCells(stateOf(content), "=a", "d"));
    expect(some.getData("text/plain")).toBe("'=a\tb\n'-enc\td e");
    // The characters of one cell are a paragraph's, and stay as they are.
    expect(copyOf(editing(content, "-enc", "-enc")).getData("text/plain")).toBe(
      "-enc",
    );
    // Into a paragraph they are a table of their own: the headings only with
    // the row that held them.
    const copied = table(
      [
        ["=a", "b"],
        ["-enc", "d\ne"],
      ],
      {
        header: true,
        widths: [20, 30],
      },
    );
    expect(stored(paste(stateOf([]), some))).toEqual([copied]);
    const between = paste(caretBehind([paragraph("xy")], "x"), some);
    expect(stored(between)).toEqual([paragraph("x"), copied, paragraph("y")]);
    const below = copyOf(selectCells(stateOf(content), "-enc", "d"));
    expect(stored(paste(stateOf([]), below))).toEqual([
      table([["-enc", "d\ne"]], { widths: [20, 30] }),
    ]);
    // Anything can put data under the builder's type. A table whose rows are
    // of different lengths is no copy of the builder's.
    const ragged = JSON.parse(some.getData(slideTextType));
    ragged.content[0].content[1].content.pop();
    const characters = clipboard({
      [slideTextType]: JSON.stringify(ragged),
      "text/plain": "a\tb",
    });
    expect(stored(paste(stateOf([]), characters))).toEqual([paragraph("a\tb")]);
    // Into code they are characters, without the apostrophes.
    expect(stored(paste(caretBehind([code("x")], "x"), some))).toEqual([
      code("x=a\tb\n-enc\td e"),
    ]);
  });

  it("puts copied cells in the caret's cell and those to its right and below, and adds the rows and columns they need", () => {
    const from = table(
      [
        ["1", "2"],
        ["3", ""],
      ],
      { widths: [7, 9] },
    );
    const copied = copyOf(selectCells(stateOf([from]), "1", "1"));
    // One cell is its characters, put in where the caret is.
    expect(stored(paste(caretBehind([hosts], "WS"), copied))[0]).toMatchObject({
      rows: [{}, [{}, { lines: [[plain("WS1207")]] }, {}], {}],
    });
    const state = stateOf([from]);
    const cells = copyOf(
      state.apply(
        state.tr.setSelection(
          new CellSelection(
            state.doc.resolve(2),
            state.doc.resolve(state.doc.content.size - 6),
          ),
        ),
      ),
    );
    const over = paste(caretBehind([hosts], "Ti"), cells);
    expect(stored(over)).toEqual([
      table(
        [
          ["1", "2", "Note"],
          ["3", "", "first"],
          ["10:02", "DC01", "second"],
        ],
        { header: true, widths: [20, 30, 50] },
      ),
    ]);
    const past = paste(caretBehind([hosts], "second"), cells);
    expect(stored(past)).toEqual([
      table(
        [
          ["Time", "Host", "Note", ""],
          ["09:41", "WS207", "first", ""],
          ["10:02", "DC01", "1", "2"],
          ["", "", "3", ""],
        ],
        { header: true, widths: [20, 30, 50, 50] },
      ),
    ]);
    expect(caret(past)).toEqual([[3, 3], ""]);
  });

  it("puts other text into a cell as its lines with their forms", () => {
    const text = [
      paragraph("one", "two"),
      { ...bullets("three") },
    ] as TextContent;
    const copied = copyOf(editing(text, "one", "three"));
    expect(stored(paste(caretBehind([hosts], "WS"), copied))[0]).toMatchObject({
      rows: [
        {},
        [
          {},
          {
            lines: [[plain("WSone")], [plain("two")], [plain("three207")]],
          },
          {},
        ],
        {},
      ],
    });
  });

  it("moves dragged text into a cell and out of one, and leaves other drags to the library", () => {
    const whole = [paragraph("above"), hosts];
    const word = editing(whole, "above");
    const into = change(word, () =>
      dropText(word, placeOf(word, "WS207", true), true),
    );
    expect(stored(into)[0]).toMatchObject({
      rows: [{}, [{}, { lines: [[plain("WS207above")]] }, {}], {}],
    });
    const host = editing(whole, "WS207");
    const out = change(host, () =>
      dropText(host, placeOf(host, "above"), false),
    );
    expect(stored(out)).toEqual([paragraph("WS207above"), hosts]);
    // On itself nothing moves.
    const same = change(host, () => dropText(host, placeOf(host, "207"), true));
    expect(stored(same)).toEqual(whole);
    const lines = editing([paragraph("ab"), paragraph("cd")], "ab");
    expect(dropText(lines, placeOf(lines, "cd"), true)).toBeNull();
  });
});
