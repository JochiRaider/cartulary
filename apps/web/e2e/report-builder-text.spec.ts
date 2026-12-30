import { scrollGridCellIntoView } from "@cartulary/test-utils/grid";
import {
  reportBuilderBlockTestId,
  reportBuilderTestId,
  rowCellTestId,
  timelineScalarEditorTestId,
} from "@cartulary/ui-contracts";
import { timelineViewSchemaId } from "@cartulary/view-contracts";
import type { Locator, Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { openIncidentFromLanding } from "./pages/incidentDirectory";
import { createIncident } from "./support/incidents/fixtures";
import {
  leaveText,
  openDeck,
  openReportBuilder,
  openText,
  selectSlide,
  slideEntry,
  slideOnCanvas,
  textEditor,
  textTool,
} from "./support/reportBuilder/builder";
import {
  badge,
  bold,
  bullets,
  cell,
  code,
  type DeckDocument,
  deckSavePath,
  deckSchemaId,
  italic,
  numbers,
  oneRowSlide,
  paragraph,
  plain,
  readDeck,
  seedDeck,
  slideBlocks,
  strip,
  swatch,
  type TextNode,
  table,
  textBlock,
} from "./support/reportBuilder/decks";
import {
  characterPlaces,
  farthestMove,
} from "./support/reportBuilder/textPlaces";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { createViewRow } from "./support/workbook/query";

const codeBlock = (
  text: string,
  language: Extract<TextNode, { kind: "code" }>["language"],
): TextNode => ({ kind: "code", text, language });

/** Opens a new deck of the given slides on its first slide. */
async function openSeededDeck(
  page: Page,
  title: string,
  slides: DeckDocument["slides"],
) {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-TEXT"),
    title,
  );
  const deckId = await seedDeck(page, incidentId, {
    title,
    document: { schema_id: deckSchemaId, slides },
  });
  const saves: string[] = [];
  page.on("request", (request) => {
    const path = new URL(request.url()).pathname;
    if (
      request.method() !== "GET" &&
      path.startsWith(deckSavePath(incidentId, deckId))
    )
      saves.push(`${request.method()} ${path}`);
  });
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  await openDeck(page, deckId);
  await expect(slideOnCanvas(page)).toHaveAttribute(
    "data-slide-state",
    "drawn",
  );
  return {
    saves,
    /** The saved content of a text block, once it is `content`. */
    expectSaved: (blockId: string, content: TextNode[]) =>
      expect
        .poll(
          async () =>
            (await readDeck(page, incidentId, deckId)).document.slides
              .flatMap(slideBlocks)
              .find((block) => block.block_id === blockId)?.text?.content,
          { timeout: 30_000 },
        )
        .toEqual(content),
  };
}

/** Puts text on the clipboard as another application does. */
const copyOutside = (page: Page, text: string, html: string) =>
  page.evaluate(
    ([words, markup]) =>
      navigator.clipboard.write([
        new ClipboardItem({
          "text/plain": new Blob([words], { type: "text/plain" }),
          "text/html": new Blob([markup], { type: "text/html" }),
        }),
      ]),
    [text, html] as const,
  );

// Report Composition REQ-RC-109 with RC-FIX-131 and RC-FIX-132, Design §13.2:
// what is typed or pasted is characters, each form comes from a command in
// the ribbon and is taken away by it again, and the builder numbers a list
// only when its items change.
test("an analyst types and pastes marks that stay characters, gives text each form from the ribbon and takes it away, and numbers a list from a start of its own, and the deck saves just that", async ({
  testActorPage: page,
}) => {
  test.setTimeout(240_000);
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const key = numbers(31, "Phishing", "Sign-in", "Export");
  const { saves, expectSaved } = await openSeededDeck(page, "Text forms", [
    oneRowSlide("s_text", "Text", [
      {
        width: 6,
        blocks: [
          textBlock("b_marks"),
          textBlock("b_bold", paragraph([bold("Contained")])),
          textBlock("b_forms", "alpha beta"),
        ],
      },
      { width: 6, blocks: [textBlock("b_key", key), textBlock("b_own")] },
    ]),
  ]);

  // Opened and left: nothing to undo and nothing to save.
  for (const blockId of ["b_marks", "b_bold", "b_forms", "b_key"]) {
    await openText(page, blockId);
    await leaveText(page);
  }
  const undo = page.getByTestId(reportBuilderTestId("undo"));
  await expect(undo).toHaveAttribute("aria-disabled", "true");
  expect(saves).toEqual([]);

  // Typed and pasted marks are characters, also from formatted text of
  // another application. The builder's own copy keeps its form.
  const marks = "**a** `b`";
  const badgeMark = ":badge[x]{.red}";
  await openText(page, "b_bold");
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.press("ControlOrMeta+c");
  await leaveText(page);
  await openText(page, "b_marks");
  await page.keyboard.type(`${marks} `);
  await page.keyboard.press("ControlOrMeta+v");
  await expect(textEditor(page).locator("strong")).toHaveText("Contained");
  await copyOutside(page, `${marks}\n- c\n${badgeMark}`, "<b>a</b> <i>b</i>");
  await page.keyboard.press("Enter");
  await page.keyboard.type("- ");
  await page.keyboard.press("ControlOrMeta+v");
  await expect(textEditor(page)).toContainText(badgeMark);
  await leaveText(page);
  await expectSaved("b_marks", [
    paragraph([plain(`${marks} `), bold("Contained")]),
    paragraph(`- ${marks}`, "- c", badgeMark),
  ]);

  // Each command on selected text gives the form it names, and takes it away
  // again, with every character in its place in the text.
  const editor = textEditor(page);
  const words = "alpha beta";
  await openText(page, "b_forms");
  await page.keyboard.press("ControlOrMeta+a");
  for (const [tool, drawn] of [
    ["text-bold", "strong"],
    ["text-italic", "em"],
    ["text-code", "code"],
    ["text-badge", ".badge"],
    ["text-swatch", ".swatch"],
    ["text-bullets", ".list:not(.ordered) .content"],
    ["text-numbers", ".list.ordered .content"],
    ["text-code-block", "pre"],
    ["text-strip", ".seg"],
  ] as const) {
    const button = textTool(page, tool);
    await button.click();
    await expect(button, tool).toHaveAttribute("aria-pressed", "true");
    await expect(editor, tool).toBeFocused();
    await expect(editor.locator(drawn), tool).toHaveText(words);
    await button.click();
    await expect(button, tool).toHaveAttribute("aria-pressed", "false");
    await expect(editor.locator(drawn), tool).toHaveCount(0);
    await expect(editor.locator("p"), tool).toHaveText(words);
  }
  // Ribbon tools give their forms to a part of a line, and the colors come
  // from their menu.
  await page.keyboard.press("End");
  for (let step = 0; step < "beta".length; step += 1)
    await page.keyboard.press("Shift+ArrowLeft");
  await textTool(page, "text-badge").click();
  await textTool(page, "text-color").click();
  await page.getByRole("menuitemradio", { name: "Navy", exact: true }).click();
  await expect(editor).toBeFocused();
  await leaveText(page);
  await expectSaved("b_forms", [
    paragraph([plain("alpha "), badge("beta", "navy")]),
  ]);

  // The builder's own numbers: from the first item's, one by one, when an
  // item comes, goes or moves, and as they are while an item's text changes.
  await openText(page, "b_key");
  await page.keyboard.type(" of files");
  await expectSaved("b_key", [
    numbers(31, "Phishing", "Sign-in", "Export of files"),
  ]);
  await page.keyboard.press("Enter");
  await page.keyboard.type("Report");
  await expectSaved("b_key", [
    numbers(31, "Phishing", "Sign-in", "Export of files", "Report"),
  ]);
  // The last item goes to the front: cut, its empty item deleted, and put
  // in a new item before the first.
  await page.keyboard.press("Shift+Home");
  await page.keyboard.press("ControlOrMeta+x");
  await page.keyboard.press("Backspace");
  await page.keyboard.press("ControlOrMeta+Home");
  await page.keyboard.press("Enter");
  await page.keyboard.press("ArrowUp");
  await page.keyboard.press("ControlOrMeta+v");
  await leaveText(page);
  await expectSaved("b_key", [
    numbers(31, "Report", "Phishing", "Sign-in", "Export of files"),
  ]);

  // A list of the analyst's own starts at 1, or where the analyst says.
  await openText(page, "b_own");
  await textTool(page, "text-numbers").click();
  await page.keyboard.type("Contain");
  await expectSaved("b_own", [numbers(1, "Contain")]);
  const start = textTool(page, "text-start");
  await start.click();
  await start.fill("7");
  await start.press("Enter");
  await expect(editor).toBeFocused();
  await expectSaved("b_own", [numbers(7, "Contain")]);
  await page.keyboard.press("Enter");
  await page.keyboard.type("Recover");
  await leaveText(page);
  await expectSaved("b_own", [numbers(7, "Contain", "Recover")]);
});

/** The middle of an element, or a place in it from its left and top edge. */
async function placeIn(target: Locator, at?: { x: number; y: number }) {
  const box = await target.boundingBox();
  if (!box) throw new Error("The element is not drawn");
  return at
    ? { x: box.x + at.x, y: box.y + at.y }
    : { x: box.x + box.width / 2, y: box.y + box.height / 2 };
}

async function dragBetween(
  page: Page,
  from: { x: number; y: number },
  to: { x: number; y: number },
) {
  await page.mouse.move(from.x, from.y);
  await page.mouse.down();
  await page.mouse.move(to.x, to.y, { steps: 6 });
  await page.mouse.up();
}

// Report Composition RC-FIX-134 with REQ-RC-109, and the keys and the pointer
// of Design §13.2.
test("an analyst makes a table of three lines, moves between its cells, adds and removes rows and columns, sets its headings and widths, copies cells and takes the table away, and each change is one to undo and changes nothing else", async ({
  testActorPage: page,
}) => {
  test.setTimeout(240_000);
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const { expectSaved } = await openSeededDeck(page, "Tables", [
    oneRowSlide("s_table", "Table", [
      {
        width: 12,
        blocks: [textBlock("b_table", paragraph("Host", "Account", "Time"))],
      },
    ]),
  ]);
  const editor = textEditor(page);
  const cells = editor.locator("td");
  const selected = editor.locator(".selectedCell");
  const choose = async (
    name: string,
    role: "menuitem" | "menuitemcheckbox",
  ) => {
    await textTool(page, "text-table-parts").click();
    await page.getByRole(role, { name, exact: true }).click();
    await expect(editor).toBeFocused();
  };
  const saved = (content: TextNode) => expectSaved("b_table", [content]);
  await openText(page, "b_table");
  await page.keyboard.press("ControlOrMeta+a");
  const tool = textTool(page, "text-table");
  await tool.click();
  await expect(tool).toHaveAttribute("aria-pressed", "true");
  await saved(
    table([
      ["Host", ""],
      ["Account", ""],
      ["Time", ""],
    ]),
  );

  // Tab goes from cell to cell, row by row, and Shift+Tab back.
  await page.keyboard.press("ControlOrMeta+Home");
  await page.keyboard.press("Tab");
  await page.keyboard.press("ControlOrMeta+b");
  await page.keyboard.type("WS-12");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Tab");
  await page.keyboard.type("j.doe");
  await page.keyboard.press("Enter");
  await page.keyboard.type("local");
  const account = cell("j.doe", "local");
  const host = cell([bold("WS-12")]);
  await saved(
    table([
      ["Host", host],
      ["Account", account],
      ["Time", ""],
    ]),
  );
  // Behind the last cell Tab adds a row, which one Undo takes away.
  await page.keyboard.press("Tab");
  await page.keyboard.press("Tab");
  await expect(cells).toHaveCount(6);
  await page.keyboard.press("Tab");
  await expect(cells).toHaveCount(8);
  await page.keyboard.press("ControlOrMeta+z");
  await expect(cells).toHaveCount(6);

  // The arrows go on in the next cell in their direction, and out of the
  // table at its edge.
  await page.keyboard.press("ControlOrMeta+Home");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.type("1");
  await expect(cells.nth(2)).toHaveText("1Account");
  await page.keyboard.press("Backspace");
  await page.keyboard.press("ArrowRight");
  for (const _ of "Account") await page.keyboard.press("ArrowRight");
  await page.keyboard.press("ArrowLeft");
  await page.keyboard.type("s");
  await expect(cells.nth(2)).toHaveText("Accounts");
  await page.keyboard.press("Backspace");

  // A row and a column beside the caret, and away again.
  await choose("Row below", "menuitem");
  await choose("Column right", "menuitem");
  await saved(
    table([
      ["Host", "", host],
      ["Account", "", account],
      ["", "", ""],
      ["Time", "", ""],
    ]),
  );
  await page.keyboard.press("ControlOrMeta+Home");
  await page.keyboard.press("Tab");
  await choose("Remove columns", "menuitem");
  await page.keyboard.press("ControlOrMeta+Home");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("ArrowDown");
  await choose("Remove rows", "menuitem");
  await saved(
    table([
      ["Host", host],
      ["Account", account],
      ["Time", ""],
    ]),
  );

  // Headings, and a width for the caret's column.
  await page.keyboard.press("ControlOrMeta+Home");
  await choose("Header row", "menuitemcheckbox");
  await expect(editor.getByRole("columnheader")).toHaveCount(2);
  const width = textTool(page, "text-column-width");
  await expect(width).toHaveValue("50");
  await width.fill("25");
  await width.press("Enter");
  await expect(editor).toBeFocused();
  await expect(width).toHaveValue("25");
  const rows = [
    ["Host", host],
    ["Account", account],
    ["Time", ""],
  ];
  await saved(table(rows, { header: true, widths: [1, 3] }));

  // The edge between two columns moves width from one to the other: to three
  // quarters of the table with the pointer, back with Escape while it is
  // held, and back with one Undo after it was let go.
  const [edge, all] = [
    await cells.nth(2).boundingBox(),
    await editor.locator("table").boundingBox(),
  ];
  if (!edge || !all) throw new Error("The table is not drawn");
  const from = { x: edge.x + edge.width, y: edge.y + edge.height / 2 };
  const to = { x: all.x + all.width * 0.75, y: from.y };
  const part = async () => {
    const box = await cells.nth(0).boundingBox();
    return (box?.width ?? 0) / all.width;
  };
  await page.mouse.move(from.x, from.y);
  await page.mouse.down();
  await page.mouse.move(to.x, to.y, { steps: 6 });
  await expect.poll(part).toBeCloseTo(0.75, 1);
  await page.keyboard.press("Escape");
  await expect.poll(part).toBeCloseTo(0.25, 1);
  await page.mouse.up();
  await expect(editor).toBeFocused();
  await dragBetween(page, from, to);
  await expect(width).toHaveValue("75");
  await saved(table(rows, { header: true, widths: [3, 1] }));
  await page.keyboard.press("ControlOrMeta+z");
  await expect(width).toHaveValue("25");

  // Cells are selected by the pointer and by Shift with an arrow at the edge
  // of a cell's text. A tool acts on each of them, Delete empties them, and
  // copied cells fill the table from the caret's cell on.
  await dragBetween(
    page,
    await placeIn(cells.nth(0)),
    await placeIn(cells.nth(3)),
  );
  await expect(selected).toHaveCount(4);
  for (const cell of await selected.all())
    await expect(cell).toHaveCSS("outline-style", "solid");
  await page.keyboard.press("ControlOrMeta+c");
  const last = await placeIn(cells.nth(5));
  await page.mouse.click(last.x, last.y);
  await expect(selected).toHaveCount(0);
  await page.keyboard.press("ControlOrMeta+v");
  const grown = (rows: Parameters<typeof table>[0]) =>
    table(rows, { header: true, widths: [1, 3, 3] });
  await saved(
    grown([
      ["Host", host, ""],
      ["Account", account, ""],
      ["Time", "Host", host],
      ["", "Account", account],
    ]),
  );
  const time = await placeIn(cells.nth(6));
  await page.mouse.click(time.x, time.y);
  await page.keyboard.press("End");
  await page.keyboard.press("Shift+ArrowRight");
  await expect(selected).toHaveCount(2);
  await page.keyboard.press("Shift+ArrowDown");
  await expect(selected).toHaveCount(4);
  await textTool(page, "text-italic").click();
  await expect(editor.locator("em")).toHaveText(["Time", "Host", "Account"]);
  await page.keyboard.press("Delete");
  await expect(cells).toHaveCount(12);
  await page.keyboard.press("ControlOrMeta+z");
  await page.keyboard.press("ControlOrMeta+z");
  await expect(editor.locator("em")).toHaveCount(0);

  // Alt+F10 reaches the tools from any cell. The Table tool takes the form
  // away: a paragraph for each cell that has lines, row by row.
  await page.keyboard.press("Alt+F10");
  await expect(textTool(page, "text-bold")).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(editor).toBeFocused();
  await tool.click();
  await expect(tool).toHaveAttribute("aria-pressed", "false");
  await leaveText(page);
  await expectSaved("b_table", [
    paragraph("Host"),
    paragraph([bold("WS-12")]),
    paragraph("Account"),
    paragraph("j.doe", "local"),
    paragraph("Time"),
    paragraph("Host"),
    paragraph([bold("WS-12")]),
    paragraph("Account"),
    paragraph("j.doe", "local"),
  ]);
});

// Report Composition RC-FIX-135 with REQ-RC-109, and Core 04 REQ-04-046d:
// a copy's markup gives the places and the characters of its cells, and
// nothing in it runs or is requested.
test("cells copied from the workbook, a spreadsheet and a web page paste as a table of their characters, and one cell, a copy without its cells and one past a table's limit do not", async ({
  testActorPage: page,
}) => {
  test.setTimeout(240_000);
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-CELLS"),
    "Copied cells",
  );
  // The workbook puts an apostrophe before such values in what it copies.
  const [synopsis, source] = ["-enc JABzAD0A", "=EDR"];
  const synopsisField = "timeline.activity_synopsis_text";
  const sourceField = "timeline.data_source_text";
  const { record_id: recordId } = await createViewRow(
    page,
    incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("copied-cells"),
      [synopsisField]: synopsis,
      [sourceField]: source,
    },
  );
  const blocks = {
    sheet: [paragraph("Seen")],
    last_cell: [table([["a", "b"]])],
    code: [codeBlock("whoami", "shell")],
    characters: [paragraph("Seen")],
    one: [paragraph("Seen ")],
    many: [paragraph("Seen")],
    workbook: [paragraph("Seen")],
    value: [paragraph("Seen ")],
    page: [paragraph("Seen")],
  } satisfies Record<string, TextNode[]>;
  const names = Object.keys(blocks) as (keyof typeof blocks)[];
  const deckId = await seedDeck(page, incidentId, {
    title: "Copied cells",
    document: {
      schema_id: deckSchemaId,
      slides: names.map((id) =>
        oneRowSlide(`s_${id}`, id, [
          { width: 12, blocks: [textBlock(id, ...blocks[id])] },
        ]),
      ),
    },
  });
  await openIncidentFromLanding(page, incidentId);
  // The workbook's own copy: of the synopsis, and of it with the data source,
  // which is the column to its right.
  const copyWorkbook = async (...keys: string[]) => {
    await scrollGridCellIntoView({
      page,
      surface: timelineViewSchemaId,
      recordId,
      cellKey: synopsisField,
    });
    const held = page.getByTestId(rowCellTestId(recordId, synopsisField));
    const place = held.locator("xpath=ancestor::*[@role='gridcell'][1]");
    await held.click();
    await expect(
      page.getByTestId(
        timelineScalarEditorTestId({
          recordId,
          fieldKey: synopsisField,
          surface: "grid",
        }),
      ),
    ).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(place).toBeFocused();
    for (const key of [...keys, "ControlOrMeta+c"])
      await page.keyboard.press(key);
    return page.evaluate(async () => {
      const [item] = await navigator.clipboard.read();
      const read = async (type: string) =>
        (await item?.getType(type))?.text() ?? "";
      return [await read("text/plain"), await read("text/html")] as const;
    });
  };
  const value = await copyWorkbook();
  const workbook = await copyWorkbook("Shift+ArrowRight");
  expect(value[0]).toBe(`'${synopsis}`);
  expect(workbook[0]).toBe(`'${synopsis}\t'${source}`);

  await openReportBuilder(page);
  await openDeck(page, deckId);
  const editor = textEditor(page);
  const paste = async (
    id: keyof typeof blocks,
    [text, html]: readonly [string, string],
    keys = "ControlOrMeta+v",
  ) => {
    await selectSlide(page, `s_${id}`);
    await openText(page, id);
    await copyOutside(page, text, html);
    await page.keyboard.press(keys);
  };
  const expectSaved = (id: keyof typeof blocks, content: TextNode[]) =>
    expect
      .poll(
        async () =>
          (await readDeck(page, incidentId, deckId)).document.slides
            .flatMap(slideBlocks)
            .find((block) => block.block_id === id)?.text?.content,
        { timeout: 30_000 },
      )
      .toEqual(content);

  // Three rows of four, with a line end in a cell and a cell over two
  // columns, as a spreadsheet writes them.
  const sheet = [
    "Host\tAccount\t\tSeen\nWS-12\t**j.doe** local\t-2\t10:04\nWS-14\t\t\t10:09",
    `<html><head><style>td { color: red }</style></head><body><!--StartFragment-->
     <table><tr><td><b>Host</b></td><td colspan="2">Account</td><td>Seen</td></tr>
     <tr><td>WS-12</td><td>**j.doe**<br>local</td><td>-2</td><td>10:04</td></tr>
     <tr><td>WS-14</td><td></td><td></td><td>10:09</td></tr></table>
     <!--EndFragment--></body></html>`,
  ] as const;
  const cells = [
    ["Host", "Account", "", "Seen"],
    ["WS-12", cell("**j.doe**", "local"), "-2", "10:04"],
    ["WS-14", "", "", "10:09"],
  ];
  const even = { widths: [25, 25, 25, 25] };
  await paste("sheet", sheet);
  await expectSaved("sheet", [paragraph("Seen"), table(cells, even)]);
  await leaveText(page);
  await paste("last_cell", sheet);
  await expectSaved("last_cell", [
    table(cells.map((row, index) => [index === 0 ? "a" : "", ...row])),
  ]);
  await leaveText(page);
  await paste("code", sheet);
  await expectSaved("code", [codeBlock(`whoami${sheet[0]}`, "shell")]);
  await leaveText(page);
  await paste("characters", sheet, "ControlOrMeta+Shift+v");
  const [first = "", ...others] = sheet[0].split("\n");
  await expectSaved("characters", [paragraph(`Seen${first}`, ...others)]);
  await leaveText(page);

  await paste("one", ["WS-12", "<table><tr><td>WS-12</td></tr></table>"]);
  await expectSaved("one", [paragraph("Seen WS-12")]);
  await leaveText(page);
  const row = "<tr><td>WS</td><td>x</td></tr>";
  await paste("many", ["WS\tx", `<table>${row.repeat(41)}</table>`]);
  await expect(page.getByText("A table holds at most 40 rows.")).toBeVisible();
  await expect(editor.locator("table")).toHaveCount(0);
  await leaveText(page);
  await paste("workbook", workbook);
  await expectSaved("workbook", [
    paragraph("Seen"),
    table([[synopsis, source]]),
  ]);
  await leaveText(page);
  await paste("value", value);
  await expectSaved("value", [paragraph(`Seen ${synopsis}`)]);
  await leaveText(page);

  const asked: string[] = [];
  page.on("request", (request) => asked.push(request.url()));
  const address = "https://cells.invalid/";
  await page.evaluate(() => {
    (window as { ran?: boolean }).ran = false;
  });
  await paste("page", [
    "WS-12\tj.doe",
    `<script>window.ran = true</script>
     <img src="${address}image.png" onerror="window.ran = true">
     <table style="background: url(${address}style.png)"
       ><tr><td>WS-12</td><td>j.doe</td></tr></table>`,
  ]);
  await expectSaved("page", [paragraph("Seen"), table([["WS-12", "j.doe"]])]);
  expect(asked.filter((url) => url.startsWith(address))).toEqual([]);
  expect(await page.evaluate(() => (window as { ran?: boolean }).ran)).toBe(
    false,
  );
  await leaveText(page);
  expect(
    (await readDeck(page, incidentId, deckId)).document.slides
      .flatMap(slideBlocks)
      .find((block) => block.block_id === "many")?.text?.content,
  ).toEqual(blocks.many);
});

const everyForm: readonly TextNode[] = [
  paragraph(
    [
      plain("Plain, "),
      bold("bold"),
      plain(", "),
      italic("italic"),
      plain(" and "),
      code("code"),
      plain(" ✓ ⚠️ é"),
    ],
    "a second line of the same paragraph that is long enough to wrap",
  ),
  paragraph([
    badge("12", "red"),
    plain(" "),
    badge("Words", "grey"),
    plain(" "),
    swatch("Compromised", "blue"),
  ]),
  bullets("First", [badge("A", "navy"), plain("Hanging")], [], "Last"),
  numbers(9, "Nine", "Ten, long enough to wrap to a second line in its column"),
  codeBlock('$found = Get-Item "C:\\Temp" # seen\n\n  exit 0\n', "powershell"),
  codeBlock("no language", null),
  {
    kind: "strip",
    segments: [
      { text: "Before", color: "red" },
      { text: "During the night", color: "dashed" },
      { text: "After", color: "navy" },
    ],
  },
  strip("One segment", "blue"),
];

// Design §13.2: starting to edit a text block moves no character that the
// block draws by more than 1 CSS px, and neither does leaving it.
// Report Composition REQ-RC-109: a block left unchanged changes no deck.
test("opening a text block for editing and leaving it moves no character on the slide and saves nothing, in every form and size, dimmed, at another height, in a table and in a column drawn smaller to fit", async ({
  testActorPage: page,
}) => {
  test.setTimeout(240_000);
  type Columns = Parameters<typeof oneRowSlide>[2];
  type Column = Columns[0];
  const size = (
    block: Column["blocks"][number],
    size: "small" | "normal" | "large",
  ) => ({
    ...block,
    text: block.text === null ? null : { ...block.text, size },
  });
  const besides = (id: string, ...blocks: Column["blocks"]): Columns => [
    { width: 8, blocks: [...blocks, textBlock(`${id}_under`, "Under it")] },
    { width: 4, blocks: [textBlock(`${id}_beside`, "Beside it")] },
  ];
  const cases: Record<string, Columns> = {
    small: besides("small", size(textBlock("small", ...everyForm), "small")),
    normal: besides("normal", textBlock("normal", ...everyForm.slice(0, 4))),
    // At the normal size the rest of the forms has a slide of its own.
    rest: besides("rest", textBlock("rest", ...everyForm.slice(4))),
    large: besides(
      "large",
      size(textBlock("large", ...everyForm.slice(1, 4)), "large"),
    ),
    dimmed: besides("dimmed", {
      ...textBlock("dimmed", ...everyForm.slice(1, 3)),
      dimmed: true,
    }),
    tall: besides("tall", {
      ...textBlock("tall", ...everyForm.slice(1, 3)),
      height: 1,
    }),
    table: besides(
      "table",
      textBlock(
        "table",
        "Above it",
        table(
          [
            ["Host", "Account", "What was seen there"],
            [
              cell([badge("WS-12", "red")]),
              cell("j.doe", "local"),
              cell([bold("Encoded"), plain(" command, then a connection")]),
            ],
            ["", cell([swatch("Contained", "blue")]), "x".repeat(64)],
          ],
          { header: true, widths: [20, 30, 50] },
        ),
        "Below it",
      ),
    ),
    // The largest table, which the kit draws smaller to fit.
    fitted_table: [
      {
        width: 12,
        blocks: [
          size(
            textBlock(
              "fitted_table",
              table(
                Array.from({ length: 40 }, (_, row) =>
                  Array.from({ length: 12 }, (_, column) => `${row}.${column}`),
                ),
                { widths: Array.from({ length: 12 }, () => 8) },
              ),
            ),
            "small",
          ),
        ],
      },
    ],
    // More than fits at the small size: the kit draws the column smaller.
    fitted: [
      {
        width: 6,
        blocks: [
          size(
            textBlock(
              "fitted",
              bullets(
                "Item 0",
                ...Array.from(
                  { length: 29 },
                  (_, item) => `Item ${item + 1} of a long key`,
                ),
              ),
            ),
            "small",
          ),
        ],
      },
      { width: 6, blocks: [textBlock("fitted_beside", "Beside it")] },
    ],
  };
  const { saves } = await openSeededDeck(
    page,
    "Still text",
    // A block's share of the height needs a row that has one.
    Object.entries(cases).map(([id, columns]) => ({
      ...oneRowSlide(`s_${id}`, id, columns),
      rows: [{ height: id === "tall" ? 1 : null, columns }],
    })),
  );
  for (const id of Object.keys(cases)) {
    await selectSlide(page, `s_${id}`);
    await expect(slideOnCanvas(page)).toHaveAttribute(
      "data-slide-state",
      "drawn",
    );
    const [block = [], ...others] = await characterPlaces(page, "canvas-slide");
    expect(block.length, id).toBeGreaterThan(20);
    await openText(page, id);
    // The editor stands where the block did, and the rest of the slide
    // stays, though the ribbon now holds the text tools.
    const [edited = []] = await characterPlaces(page, "canvas-text-editor");
    expect(farthestMove(block, edited), id).toBeLessThanOrEqual(1);
    const beside = await characterPlaces(page, "canvas-slide");
    expect(beside, id).toHaveLength(others.length);
    for (const [index, other] of others.entries())
      expect(farthestMove(other, beside[index] ?? []), id).toBeLessThanOrEqual(
        1,
      );
    await leaveText(page);
    const after = await characterPlaces(page, "canvas-slide");
    for (const [index, before] of [block, ...others].entries())
      expect(farthestMove(before, after[index] ?? []), id).toBeLessThanOrEqual(
        1,
      );
  }
  await expect(page.getByTestId(reportBuilderTestId("undo"))).toHaveAttribute(
    "aria-disabled",
    "true",
  );
  expect(saves).toEqual([]);
});

// Text composed with an input method or a dead key reaches the browser in
// steps, and the browser changes the page itself while it lasts. Chromium
// takes the same steps from its debugging protocol.
test("text composed with an input method goes where the caret stands in every form of slide text, and none of it is lost", async ({
  testActorPage: page,
}) => {
  test.setTimeout(240_000);
  const composed = "日本";
  // A character typed next shows that the caret stands behind them.
  const typed = `${composed}x`;
  // Text without spaces that wraps, with a badge in each of its rows.
  const unbroken = plain("字".repeat(20));
  const wrapping = (first: string) =>
    paragraph([
      badge(first, "red"),
      unbroken,
      ...Array.from({ length: 9 }, () => [badge("A", "red"), unbroken]).flat(),
    ]);
  // Where the caret goes from the end of the text, by key, and what the
  // block then holds.
  const cases: Record<
    string,
    { content: TextNode[]; keys?: readonly string[]; result: TextNode[] }
  > = {
    empty: { content: [], result: [paragraph(typed)] },
    line: {
      content: [paragraph("ab")],
      keys: ["ArrowLeft"],
      result: [paragraph(`a${typed}b`)],
    },
    bold: {
      content: [paragraph([bold("ab")])],
      keys: ["ArrowLeft"],
      result: [paragraph([bold(`a${typed}b`)])],
    },
    after_badge: {
      content: [paragraph([badge("12", "red"), plain("c")])],
      keys: ["ArrowLeft"],
      result: [paragraph([badge("12", "red"), plain(`${typed}c`)])],
    },
    in_badge: {
      content: [paragraph([badge("12", "red"), plain("c")])],
      keys: ["ArrowLeft", "ArrowLeft"],
      result: [paragraph([badge(`12${typed}`, "red"), plain("c")])],
    },
    after_selector: {
      content: [paragraph("a⚠️ b")],
      keys: ["ArrowLeft", "ArrowLeft"],
      result: [paragraph(`a⚠️${typed} b`)],
    },
    bold_selector: {
      content: [paragraph([bold("a⚠️"), plain(" b")])],
      keys: ["ArrowLeft", "ArrowLeft"],
      result: [paragraph([bold(`a⚠️${typed}`), plain(" b")])],
    },
    // Beside a badge without text between, and at the edges of a line of
    // badges, which a browser takes for lines of their own.
    behind_badges: {
      content: [paragraph([badge("A", "red"), badge("B", "navy")])],
      result: [
        paragraph([badge("A", "red"), badge("B", "navy"), plain(typed)]),
      ],
    },
    second_badge: {
      content: [paragraph([badge("A", "red"), badge("B", "navy")])],
      keys: ["ArrowLeft", "ArrowLeft"],
      result: [paragraph([badge("A", "red"), badge(`${typed}B`, "navy")])],
    },
    home: {
      content: [paragraph([badge("A", "red"), badge("B", "navy")])],
      keys: ["Home"],
      result: [paragraph([badge(`${typed}A`, "red"), badge("B", "navy")])],
    },
    end: {
      content: [paragraph([badge("A", "red"), badge("B", "navy")])],
      keys: ["Home", "End"],
      result: [
        paragraph([badge("A", "red"), badge("B", "navy"), plain(typed)]),
      ],
    },
    down: {
      content: [
        paragraph(
          [badge("Tag", "red"), plain(" "), badge("Tag", "red")],
          [badge("Tag", "navy"), plain(" "), badge("Tag", "navy")],
        ),
        paragraph([badge("Tag", "blue")]),
      ],
      keys: ["ControlOrMeta+Home", "ArrowDown", "ArrowDown"],
      result: [
        paragraph(
          [badge("Tag", "red"), plain(" "), badge("Tag", "red")],
          [badge("Tag", "navy"), plain(" "), badge("Tag", "navy")],
        ),
        paragraph([badge(`${typed}Tag`, "blue")]),
      ],
    },
    up: {
      content: [bullets([badge("1", "red")], [badge("2", "red")])],
      keys: ["ArrowUp"],
      result: [bullets([badge("1", "red"), plain(typed)], [badge("2", "red")])],
    },
    // Where text without spaces wraps, one place ends a row and starts the
    // next.
    wrapped: {
      content: [wrapping("A")],
      keys: ["ControlOrMeta+Home", "End", "Home"],
      result: [wrapping(`${typed}A`)],
    },
    over_selection: {
      content: [paragraph([badge("⚠️", "red"), plain(" b")])],
      keys: ["Shift+Home"],
      result: [paragraph([badge(typed, "red")])],
    },
    over_all: {
      content: [paragraph([badge("⚠️", "red"), plain(" b")]), strip("c", "red")],
      keys: ["ControlOrMeta+a"],
      result: [paragraph(typed)],
    },
    margin_badge: {
      content: [bullets([badge("1", "red"), plain("x")])],
      keys: ["ArrowLeft", "ArrowLeft"],
      result: [bullets([badge(`1${typed}`, "red"), plain("x")])],
    },
    empty_item: {
      content: [bullets("one", [])],
      result: [bullets("one", typed)],
    },
    cell: {
      content: [table([["a", "bc"]])],
      keys: ["ArrowLeft"],
      result: [table([["a", `b${typed}c`]])],
    },
    empty_cell: {
      content: [table([["a", ""]])],
      result: [table([["a", typed]])],
    },
    cell_badge: {
      content: [table([[cell([badge("1", "red")]), "b"]])],
      keys: ["ArrowLeft", "ArrowLeft"],
      result: [table([[cell([badge("1", "red"), plain(typed)]), "b"]])],
    },
    over_cells: {
      content: [
        table([
          ["a", "b"],
          ["c", "d"],
        ]),
      ],
      keys: ["Shift+ArrowLeft", "Shift+ArrowLeft"],
      result: [
        table([
          ["a", "b"],
          [typed, ""],
        ]),
      ],
    },
    code: {
      content: [codeBlock('echo "a" # c', "shell")],
      keys: Array.from({ length: 5 }, () => "ArrowLeft"),
      result: [codeBlock(`echo "a${typed}" # c`, "shell")],
    },
    strip: {
      content: [strip("ab", "red")],
      keys: ["ArrowLeft"],
      result: [strip(`a${typed}b`, "red")],
    },
  };
  const { expectSaved } = await openSeededDeck(
    page,
    "Composed text",
    Object.entries(cases).map(([id, { content }]) =>
      oneRowSlide(`s_${id}`, id, [
        { width: 12, blocks: [textBlock(id, ...content)] },
      ]),
    ),
  );
  const browser = await page.context().newCDPSession(page);
  for (const [id, { keys = [] }] of Object.entries(cases)) {
    await slideEntry(page, `s_${id}`).scrollIntoViewIfNeeded();
    await selectSlide(page, `s_${id}`);
    await openText(page, id);
    for (const key of keys) await page.keyboard.press(key);
    for (const text of ["に", "にほ", "にほん"])
      await browser.send("Input.imeSetComposition", {
        text,
        selectionStart: text.length,
        selectionEnd: text.length,
      });
    await expect(textEditor(page), id).toContainText("にほん");
    await browser.send("Input.insertText", { text: composed });
    await expect(textEditor(page), id).toContainText(composed);
    await expect(textEditor(page), id).not.toContainText("に");
    await page.keyboard.type("x");
    await leaveText(page);
    await expect(
      page.getByTestId(reportBuilderBlockTestId(id, "select")),
    ).toBeFocused();
  }
  for (const [id, { result }] of Object.entries(cases))
    await expectSaved(id, result);
});
