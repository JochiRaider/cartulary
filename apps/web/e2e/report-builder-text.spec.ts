import {
  reportBuilderBlockTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import type { Page } from "@playwright/test";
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
  textBlock,
} from "./support/reportBuilder/decks";
import {
  characterPlaces,
  farthestMove,
} from "./support/reportBuilder/textPlaces";
import { uniqueIncidentKey } from "./support/runtime/fixtureIdentity";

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
test("opening a text block for editing and leaving it moves no character on the slide and saves nothing, in every form and size, dimmed, at another height and in a column drawn smaller to fit", async ({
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
