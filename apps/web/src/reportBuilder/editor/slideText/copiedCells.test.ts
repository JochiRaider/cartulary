import { encodeGridClipboard } from "@cartulary/grid-adapter/clipboard";
import type { TextContent } from "@cartulary/slide-kit";
import { afterEach, describe, expect, it, vi } from "vitest";

import { copiedCells } from "./copiedCells";
import { pasteText } from "./slideTextClipboard";
import {
  code,
  editing,
  paragraph,
  placeOf,
  select,
  stateOf,
  stored,
  strip,
  table,
} from "./slideTextTestSupport";

const rowsOf = (markup: string) => copiedCells(markup)?.rows ?? null;
const clipboard = (entries: Readonly<Record<string, string>>) =>
  ({ getData: (name: string) => entries[name] ?? "" }) as DataTransfer;
/** What a paste behind `word` leaves. */
function pasted(
  content: TextContent,
  word: string | null,
  entries: Readonly<Record<string, string>>,
) {
  let state = stateOf(content);
  if (word !== null) state = select(state, placeOf(state, word, true));
  const transaction = pasteText(state, clipboard(entries));
  return transaction && stored(state.apply(transaction));
}

// Three rows of four columns as spreadsheets copy them: a line end in a cell
// and a cell that spans two columns (RC-FIX-135). The first is Excel's form,
// with its last row that is not shown, the second that of Google Sheets.
const excel = `<html xmlns:x="urn:schemas-microsoft-com:office:excel"><head>
<style><!--td {color:black;}--></style></head><body>
<table border=0 cellpadding=0 style='border-collapse:collapse'>
<!--StartFragment-->
 <col width=64 span=4>
 <tr height=20>
  <td height=20 class=xl65>Time</td>
  <td colspan=2 class=xl66>Host and
  account</td>
  <td>Note</td>
 </tr>
 <tr height=40>
  <td>09:41</td>
  <td>WS207</td>
  <td>svc_a</td>
  <td>first line<br>
    second line</td>
 </tr>
 <tr height=20>
  <td>10:02</td>
  <td>DC01</td>
  <td></td>
  <td><font class="font5">-enc </font><font class="font0">SQBFAFgA</font></td>
 </tr>
<!--EndFragment-->
 <![if supportMisalignedColumns]>
 <tr height=0 style='display:none'>
  <td width=64></td><td width=64></td><td width=64></td><td width=64></td>
 </tr>
 <![endif]>
</table></body></html>`;
const sheets = `<google-sheets-html-origin><style type="text/css"><!--td {border: 1px solid #cccccc;}--></style><table dir="ltr"><colgroup><col width="100"/></colgroup><tbody><tr><td>Time</td><td colspan="2">Host and account</td><td>Note</td></tr><tr><td>09:41</td><td>WS207</td><td>svc_a</td><td style="white-space:pre-wrap;">first line\nsecond line</td></tr><tr><td>10:02</td><td>DC01</td><td></td><td>-enc SQBFAFgA</td></tr></tbody></table>`;
const spread = [
  ["Time", "Host and account", "", "Note"],
  ["09:41", "WS207", "svc_a", "first line\nsecond line"],
  ["10:02", "DC01", "", "-enc SQBFAFgA"],
];

describe("cells copied outside the builder", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("reads each cell's place and characters from a spreadsheet's copy", () => {
    for (const markup of [excel, sheets])
      expect(copiedCells(markup)).toEqual({
        rows: spread,
        count: 11,
        fromWorkbook: false,
      });
  });

  it("takes spanning cells apart, their characters in the first place", () => {
    expect(
      rowsOf(
        "<table><tr><td rowspan=2>a</td><td>b</td></tr><tr><td>c</td></tr><tr><td>d</td></tr></table>",
      ),
    ).toEqual([
      ["a", "b"],
      ["", "c"],
      ["d", ""],
    ]);
    expect(
      rowsOf(
        "<table><tr><td rowspan=3 colspan=2>a</td><td>b</td></tr><tr><td>c</td></tr></table>",
      ),
    ).toEqual([
      ["a", "", "b"],
      ["", "", "c"],
    ]);
    // No more places are read than the workbook copies, and one.
    const wide = rowsOf(
      '<table><tr><td colspan="1000">a</td><td>b</td></tr></table>',
    );
    expect(wide?.[0]).toHaveLength(65);
  });

  it("reads a line for each that a cell draws and leaves the markup's own white space out", () => {
    const cell = (inner: string, style = "") =>
      rowsOf(`<table><tr><td${style}>${inner}</td></tr></table>`)?.[0]?.[0];
    expect(cell("\n  one\n  <b>two</b>  three \n")).toBe("one two three");
    expect(cell("<p>one</p>\n<p>two</p>")).toBe("one\ntwo");
    expect(cell("<ul><li>one</li><li>two</li></ul>")).toBe("one\ntwo");
    expect(cell("one<br><br>two")).toBe("one\ntwo");
    expect(cell("  one\n  two", ' style="white-space: pre"')).toBe(
      "  one\n  two",
    );
    expect(cell("<pre>a  b\n c</pre>")).toBe("a  b\n c");
    expect(cell("a &lt;b&gt; &amp; {{ c }}")).toBe("a <b> & {{ c }}");
    expect(cell("&nbsp;")).toBe("");
  });

  it("reads one table without other text and nothing else", () => {
    const one = "<table><tr><td>a</td><td>b</td></tr></table>";
    expect(rowsOf(`<h1> </h1>${one}<p></p>`)).toEqual([["a", "b"]]);
    for (const markup of [
      "",
      "<p>a</p>",
      `<p>before</p>${one}`,
      `${one} after`,
      `${one}${one}`,
      `<table><tr><td>${one}</td></tr></table>`,
      `<table><caption>c</caption><tr><td>a</td></tr></table>`,
      "<table></table>",
      "<table><tr></tr></table>",
      `${one}${" ".repeat(8 * 1024 * 1024)}`,
    ])
      expect(copiedCells(markup), markup.slice(0, 60)).toBeNull();
  });

  it("runs nothing and requests nothing that the markup names", async () => {
    const ran = vi.fn();
    const fetched = vi.fn();
    vi.stubGlobal("ran", ran);
    vi.stubGlobal("fetch", fetched);
    const pictures = vi.spyOn(window, "Image");
    const markup = `<table background="https://example.invalid/b.png"><tr>
      <td>a<script>ran()</script></td>
      <td onclick="ran()" style="background:url(https://example.invalid/c.png)">b<img src="https://example.invalid/a.png" onerror="ran()"><style>td{color:red}</style></td>
    </tr></table><link rel="stylesheet" href="https://example.invalid/d.css">`;
    const before = document.documentElement.outerHTML;
    expect(rowsOf(markup)).toEqual([["a", "b"]]);
    await new Promise((resolve) => setTimeout(resolve, 20));
    expect(ran).not.toHaveBeenCalled();
    expect(fetched).not.toHaveBeenCalled();
    expect(pictures).not.toHaveBeenCalled();
    expect(document.documentElement.outerHTML).toBe(before);
    pictures.mockRestore();
  });
});

describe("pasting cells copied outside the builder", () => {
  const plainText =
    "Time\tHost and account\t\tNote\r\n09:41\tWS207\tsvc_a\tfirst line";
  const copy = { "text/html": excel, "text/plain": plainText };

  it("makes a table of them in a paragraph and fills a table's cells from the caret's on", () => {
    expect(pasted([], null, copy)).toEqual([
      table(spread, { widths: [25, 25, 25, 25] }),
    ]);
    expect(pasted([paragraph("xy")], "x", copy)).toEqual([
      paragraph("x"),
      table(spread, { widths: [25, 25, 25, 25] }),
      paragraph("y"),
    ]);
    const held = table(
      [
        ["h1", "h2"],
        ["a", "b"],
      ],
      {
        header: true,
        widths: [30, 70],
      },
    );
    expect(pasted([held], "b", copy)).toEqual([
      table(
        [
          ["h1", "h2", "", "", ""],
          ["a", ...(spread[0] ?? [])],
          ["", ...(spread[1] ?? [])],
          ["", ...(spread[2] ?? [])],
        ],
        { header: true, widths: [30, 70, 70, 70, 70] },
      ),
    ]);
  });

  it("pastes characters where no table goes, for one cell, and without markup", () => {
    expect(pasted([code("x")], "x", copy)).toEqual([
      code(`x${plainText.replaceAll("\r\n", "\n")}`),
    ]);
    expect(
      pasted([strip("x")], "x", { ...copy, "text/plain": "a\tb" }),
    ).toEqual([strip("xa\tb")]);
    expect(
      pasted([paragraph("x")], "x", {
        "text/html": "<table><tr><td>one</td></tr></table>",
        "text/plain": "one",
      }),
    ).toEqual([paragraph("xone")]);
    expect(pasted([], null, { "text/plain": "a\tb\r\nc\td" })).toEqual([
      paragraph("a\tb", "c\td"),
    ]);
    expect(
      pasted([], null, {
        "text/html": `<p>Hosts</p>${sheets}`,
        "text/plain": "Hosts\na\tb",
      }),
    ).toEqual([paragraph("Hosts", "a\tb")]);
  });

  it("gives the values of the workbook's cells as the workbook holds them", () => {
    const held = [
      ["-enc SQBFAFgA", "=1+1"],
      ["'quoted", "a\nb"],
    ];
    const copyOf = (values: string[][]) => {
      const offered = encodeGridClipboard(values);
      if ("kind" in offered) throw new Error("not copied");
      return offered as Readonly<Record<string, string>>;
    };
    const cells = copyOf(held);
    expect(cells["text/plain"]).toContain("'-enc");
    expect(pasted([], null, cells)).toEqual([table(held)]);
    expect(pasted([code("x")], "x", cells)).toEqual([
      code("x-enc SQBFAFgA\t=1+1\n'quoted\ta\nb"),
    ]);
    for (const value of ["-enc SQBFAFgA", "'quoted", "'-a", "@x", "plain"])
      expect(pasted([paragraph("x ")], "x ", copyOf([[value]])), value).toEqual(
        [paragraph(`x ${value}`)],
      );
    // Any other copy's apostrophe is one of its characters.
    expect(
      pasted([], null, { "text/plain": "'-enc", "text/html": "<b>'-enc</b>" }),
    ).toEqual([paragraph("'-enc")]);
  });

  it("gives a deck one row or column more than it holds, and no more, to refuse", () => {
    const markup = (rows: number, columns: number) =>
      `<table>${`<tr>${"<td>a</td>".repeat(columns)}</tr>`.repeat(rows)}</table>`;
    const size = (rows: number, columns: number) => {
      const [held] =
        pasted([], null, { "text/html": markup(rows, columns) }) ?? [];
      return held?.kind === "table" && [held.rows.length, held.widths.length];
    };
    expect(size(40, 12)).toEqual([40, 12]);
    expect(size(41, 2)).toEqual([41, 2]);
    expect(size(300, 60)).toEqual([41, 13]);
    // A cell of a table with room for some of them gets none of them left out.
    const state = editing([table([["a", "b"]])], "b");
    const transaction = pasteText(
      state,
      clipboard({ "text/html": markup(300, 60) }),
    );
    const [grown] = transaction ? stored(state.apply(transaction)) : [];
    expect(grown?.kind === "table" && grown.rows.length).toBe(41);
  });
});
