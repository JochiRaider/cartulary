import {
  reportBuilderBlockTestId,
  reportBuilderColumnTestId,
  reportBuilderDeckTestId,
  reportBuilderSlideTestId,
  reportBuilderTestId,
  workbookShellSlotTestId,
} from "@cartulary/ui-contracts";
import type { Locator, Page, Route } from "@playwright/test";
import { expect, test } from "./fixtures";
import { openIncidentFromLanding } from "./pages/incidentDirectory";
import { expectAllInteractiveControlsNamed } from "./support/accessibility/assertions";
import {
  expectInitialTabRoundTrip,
  expectVisibleFocus,
} from "./support/accessibility/keyboard";
import { withPresentation } from "./support/accessibility/presentation";
import { expectAndRecordContrast } from "./support/accessibility/records";
import { createIncident } from "./support/incidents/fixtures";
import {
  expectSaveState,
  openReportBuilder,
  slideOnCanvas,
  textEditor,
  textTool,
} from "./support/reportBuilder/builder";
import {
  deckSchemaId,
  diagramBlock,
  imageBlock,
  itemAt,
  oneRowSlide,
  readDeck,
  seedDeck,
  textBlock,
} from "./support/reportBuilder/decks";
import {
  screenshotPNG,
  uploadScreenshot,
} from "./support/reportBuilder/screenshots";
import { uniqueIncidentKey } from "./support/runtime/fixtureIdentity";
import {
  installOwnedRoute,
  removeOwnedRoute,
} from "./support/transport/requestInterception";
import { expectFieldGroupBoundariesFromTokens } from "./support/workbook/presentationGeometry";
import {
  expectMenuTakesItsRoom,
  expectStatusStripIntact,
} from "./support/workbook/responsiveControls";

const id = reportBuilderTestId;

/** Whether focus is inside the element. */
const holdsFocus = (locator: Locator) =>
  locator.evaluate((node) => node.contains(document.activeElement));

/** Activates a control from the keyboard, as a keyboard user would. */
async function press(control: Locator, key = "Enter") {
  await control.focus();
  await expectVisibleFocus(control);
  await control.press(key);
}

/** An element's font size and weight, as computed. */
const typeOf = (target: Locator) =>
  target.evaluate((element) => {
    const style = getComputedStyle(element);
    return `${style.fontSize} ${style.fontWeight}`;
  });

/**
 * The ribbon's items are one family (Design §12.2): every control is a
 * button with the commands' type, a toggle among them, and none is a tab.
 * Each draws its icon whole inside it, before its label (Design §3.10).
 */
async function expectRibbonIsOneFamily(page: Page) {
  const controls = await page
    .getByTestId(id("ribbon"))
    .locator("[data-ct-control]")
    .evaluateAll((elements) =>
      elements.map((element) => {
        const style = getComputedStyle(element);
        const icon = element.querySelector(":scope > [data-icon]");
        const label = document.createRange();
        label.selectNodeContents(element);
        if (icon) label.setStartAfter(icon);
        const box = element.getBoundingClientRect();
        const drawn = icon?.getBoundingClientRect();
        return {
          name: element.textContent?.trim() ?? "",
          family: element.getAttribute("data-ct-control"),
          type: `${style.fontSize} ${style.fontWeight}`,
          icon:
            drawn !== undefined &&
            drawn.width > 0 &&
            drawn.height > 0 &&
            drawn.left >= box.left &&
            drawn.top >= box.top &&
            drawn.bottom <= box.bottom &&
            drawn.right <= label.getBoundingClientRect().left,
        };
      }),
    );
  expect(controls.length).toBeGreaterThan(0);
  const commandType = await typeOf(page.getByTestId(id("present")));
  for (const control of controls)
    expect.soft(control, control.name).toEqual({
      name: control.name,
      family: "button",
      type: commandType,
      icon: true,
    });
  return controls.map((control) => control.name);
}

/**
 * The controls of a band that do not lie whole inside it. A band that wraps
 * holds every control at any supported width.
 */
const controlsOutside = (band: Locator) =>
  band.evaluate((region) => {
    const edge = region.getBoundingClientRect();
    return [...region.querySelectorAll("[data-ct-control], select")]
      .filter((control) => {
        const box = control.getBoundingClientRect();
        return box.left < edge.left - 0.5 || box.right > edge.right + 0.5;
      })
      .map(
        (control) =>
          control.getAttribute("aria-label") ?? control.textContent ?? "",
      );
  });

const reflows = (page: Page) =>
  page
    .getByTestId(id("workspace"))
    .evaluate((node) => node.scrollWidth <= node.clientWidth + 1);

// Design §13.2 and §14: every builder action has a keyboard path, focus
// returns where it came from, changes of place are announced, and the
// builder's controls are named and meet the contrast rows.
test("a11y.report-builder.row-01 Verify the report builder's named controls, keyboard paths for slide order, block moves, column widths, text editing and crop, focus return from the create dialog, the drawer and presenting, announcements, contrast, and reflow at 200% zoom.", async ({
  testActorPage: page,
}) => {
  test.setTimeout(240_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-A11Y"),
    "Report builder accessibility",
  );
  const screenshotFile = screenshotPNG(160, 90);
  const screenshot = await uploadScreenshot(page, incidentId, {
    title: "Phishing login page",
    filename: "phishing-login-page.png",
    png: screenshotFile,
  });
  const deckId = await seedDeck(page, incidentId, {
    title: "Accessible briefing",
    document: {
      schema_id: deckSchemaId,
      slides: [
        oneRowSlide("first", "What we saw", [
          { width: 6, blocks: [textBlock("first_text", "Two accounts")] },
          {
            width: 6,
            blocks: [
              imageBlock(
                "first_image",
                screenshot,
                screenshotFile,
                "The phishing login page",
              ),
            ],
          },
        ]),
        oneRowSlide("second", "How it spread", [
          {
            width: 6,
            blocks: [
              diagramBlock(
                "second_diagram",
                "flowchart LR\n  Mailbox --> Workstation\n",
              ),
            ],
          },
          { width: 6, blocks: [textBlock("second_text", "Spread")] },
        ]),
        oneRowSlide("third", "Next steps", [
          { width: 12, blocks: [textBlock("third_text", "Contain")] },
        ]),
      ],
    },
  });
  const saved = () => readDeck(page, incidentId, deckId);
  for (const title of ["Second briefing", "Third briefing"])
    await seedDeck(page, incidentId, {
      title,
      document: {
        schema_id: deckSchemaId,
        slides: [
          oneRowSlide("only", title, [
            { width: 12, blocks: [textBlock("only_text", title)] },
          ]),
        ],
      },
    });
  // The server lists one deck a page while this route stands.
  const deckPages = new RegExp(
    `/api/v1/incidents/${incidentId}/report-compositions(\\?.*)?$`,
  );
  const oneDeckAPage = async (route: Route) => {
    if (route.request().method() !== "GET") return route.continue();
    const url = new URL(route.request().url());
    url.searchParams.set("limit", "1");
    await route.fulfill({ response: await route.fetch({ url: url.href }) });
  };
  await installOwnedRoute(page, deckPages, oneDeckAPage);
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  const live = page.getByTestId(id("live-region"));

  // The deck list appends: Show more keeps keyboard focus when its page
  // arrives, by pointer and from the keyboard, no deck takes focus, and after
  // the last page it stays, unavailable, until focus leaves it (Design §12.8).
  const decks = page.getByTestId(id("deck-list")).getByRole("listitem");
  const more = page.getByTestId(id("deck-list-more"));
  await expect(decks).toHaveCount(1);
  await more.click();
  await expect(decks).toHaveCount(2);
  await expect(more).toBeFocused();
  await expect(more).toBeEnabled();
  await page.keyboard.press("Enter");
  await expect(decks).toHaveCount(3);
  await expect(more).toBeFocused();
  await expect(more).toHaveAttribute("aria-disabled", "true");
  await page.keyboard.press("Shift+Tab");
  await expect(more).toHaveCount(0);
  await removeOwnedRoute(page, deckPages, oneDeckAPage);

  // The deck list: named controls, one Tab order, contrast and reflow.
  const open = page.getByTestId(reportBuilderDeckTestId(deckId, "open"));
  await expect(open).toBeVisible();
  await expectAllInteractiveControlsNamed(page);
  await expectInitialTabRoundTrip(page);
  await expectAndRecordContrast(page, [
    id("deck-list"),
    id("deck-create"),
    reportBuilderDeckTestId(deckId, "open"),
  ]);
  await withPresentation(page, { zoom: "200%" }, async () => {
    expect(await reflows(page)).toBe(true);
  });

  // The create dialog keeps focus inside, and Escape returns it to Create deck.
  const create = page.getByTestId(id("deck-create"));
  await press(create);
  const dialog = page.getByTestId(id("deck-create-dialog"));
  await expect(dialog).toBeVisible();
  await expect.poll(() => holdsFocus(dialog)).toBe(true);
  for (const key of ["Tab", "Tab", "Tab", "Tab", "Tab", "Tab", "Shift+Tab"]) {
    await page.keyboard.press(key);
    expect(await holdsFocus(dialog)).toBe(true);
  }
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  await expect(create).toBeFocused();

  // The open deck, from the keyboard.
  await press(open);
  await expect(page.getByTestId(id("canvas"))).toBeVisible();
  await expectSaveState(page, "saved");
  await expectStatusStripIntact(page);
  await expectAllInteractiveControlsNamed(page);
  await expectAndRecordContrast(page, [
    id("header"),
    id("save-state"),
    id("present"),
    id("ribbon"),
    id("slide-list"),
  ]);
  // Undo and Redo are icon-only: the label is the accessible name and the
  // tooltip. Neither can act yet, so neither takes focus here; each shows the
  // focus ring at the end of this test, where it holds focus.
  for (const [control, label] of [
    ["undo", "Undo"],
    ["redo", "Redo"],
  ] as const) {
    const button = page.getByTestId(id(control));
    await expect(button).toHaveAccessibleName(label);
    await expect(button).toHaveAttribute("title", label);
  }

  // A slide's entry and a region of the canvas are picture parts: the
  // control layer shows the pointer on the real ones, over the builder's own
  // rules for them.
  const entry = page.getByTestId(reportBuilderSlideTestId("third", "select"));
  const fill = () =>
    entry.evaluate((element) => getComputedStyle(element).backgroundColor);
  const entryRest = await fill();
  await entry.hover();
  await expect.poll(fill).not.toBe(entryRest);
  const region = page.getByTestId(
    reportBuilderBlockTestId("first_text", "select"),
  );
  const outline = () =>
    region.evaluate((element) => getComputedStyle(element).outlineStyle);
  expect(await outline()).toBe("none");
  await region.hover();
  await expect.poll(outline).toBe("dashed");
  await page.mouse.move(0, 0);
  await expect.poll(fill).toBe(entryRest);
  await expect.poll(outline).toBe("none");

  // Slide order: the Slide menu opens on its first item; Move later
  // announces the place and the moved slide's thumbnail takes focus.
  await press(page.getByTestId(id("slide-menu")));
  await expect(
    page.getByTestId(reportBuilderSlideTestId("first", "copy")),
  ).toBeFocused();
  await expectAllInteractiveControlsNamed(page);
  await press(
    page.getByTestId(reportBuilderSlideTestId("first", "move-later")),
  );
  await expect(
    page.getByTestId(reportBuilderSlideTestId("first", "select")),
  ).toBeFocused();
  await expect(live).toContainText("Slide 2 of 3");
  await expectSaveState(page, "saved", 30_000);
  await expect
    .poll(async () => (await saved()).document.slides.map((s) => s.slide_id))
    .toEqual(["second", "first", "third"]);

  // A menu at the pointer has the window for its room (Design §12.6): in a
  // window too short for its items it lies inside it and they scroll.
  const pointWindow = { width: 1280, height: 160 };
  await withPresentation(page, { viewport: pointWindow }, async () => {
    const slide = page.getByTestId(reportBuilderSlideTestId("first", "select"));
    await slide.click({ button: "right" });
    const menu = page.getByTestId(id("slide-context-menu"));
    await expect(menu).toBeVisible();
    await expectMenuTakesItsRoom(
      page,
      menu,
      { top: 0, bottom: pointWindow.height },
      { hasToScroll: true },
    );
    await page.keyboard.press("Escape");
    await expect(menu).toHaveCount(0);
    await expect(slide).toBeFocused();
  });

  // A block moves to the next column, and a column grows, from the ribbon's
  // Block and Column menus.
  await press(page.getByTestId(reportBuilderSlideTestId("second", "select")));
  await press(
    page.getByTestId(reportBuilderBlockTestId("second_diagram", "select")),
  );
  // The ribbon's labels have its commands' type, and no field group keeps
  // the browser's frame.
  const commandType = await typeOf(page.getByTestId(id("block-menu")));
  const ribbonLabels = await page
    .getByTestId(id("ribbon"))
    .locator("label")
    .all();
  expect(ribbonLabels.length).toBeGreaterThan(0);
  for (const label of ribbonLabels)
    expect.soft(await typeOf(label), await label.innerText()).toBe(commandType);
  expect(await expectRibbonIsOneFamily(page)).toContain("Dim");
  await expectFieldGroupBoundariesFromTokens(page);
  await press(page.getByTestId(id("block-menu")));
  // An item that cannot apply stays listed and says unavailable. A pointer
  // press on it changes nothing, and the menu's keys still answer.
  const noPreviousColumn = page.getByTestId(
    reportBuilderBlockTestId("second_diagram", "move-previous-column"),
  );
  await expect(noPreviousColumn).toHaveAttribute("aria-disabled", "true");
  await noPreviousColumn.click({ force: true });
  await expect(page.getByRole("menu")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("menu")).toHaveCount(0);
  await expect(page.getByTestId(id("block-menu"))).toBeFocused();
  // In a window too short for its items a menu under its button takes the
  // room down to the status strip, where the builder's body ends and would
  // cut it, marks the edge that cuts its items and reaches the last one by
  // keyboard (Design §12.6).
  const shortWindow = { width: 1280, height: 260 };
  await withPresentation(page, { viewport: shortWindow }, async () => {
    const block = page.getByTestId(id("block-menu"));
    await press(block);
    const menu = page.getByRole("menu");
    await expect(menu).toBeVisible();
    await expectMenuTakesItsRoom(
      page,
      menu,
      {
        top: await block.evaluate(
          (control) => control.getBoundingClientRect().bottom,
        ),
        bottom: await page
          .getByTestId(workbookShellSlotTestId("status-strip"))
          .evaluate((strip) => strip.getBoundingClientRect().top),
      },
      { hasToScroll: true },
    );
    await page.keyboard.press("Escape");
    await expect(menu).toHaveCount(0);
    await expect(block).toBeFocused();
  });
  await press(page.getByTestId(id("block-menu")));
  await press(
    page.getByTestId(
      reportBuilderBlockTestId("second_diagram", "move-next-column"),
    ),
  );
  await expect(page.getByTestId(id("block-menu"))).toBeFocused();
  // The Column menu follows the chosen column; its own button chooses it.
  await press(page.getByTestId(reportBuilderColumnTestId("second", 1, 1)));
  await press(page.getByTestId(id("column-menu")));
  await press(
    page.getByTestId(reportBuilderColumnTestId("second", 1, 1, "grow")),
  );
  await expectSaveState(page, "saved", 30_000);
  await expect
    .poll(async () => {
      const slide = itemAt((await saved()).document.slides, 0, "Slide");
      return itemAt(slide.rows, 0, "Row").columns.map((column) => ({
        width: column.width,
        blocks: column.blocks.map((block) => block.block_id),
      }));
    })
    .toEqual([
      { width: 7, blocks: [] },
      { width: 5, blocks: ["second_text", "second_diagram"] },
    ]);

  // The drawer opens from the keyboard and Escape returns focus to its opener.
  await press(
    page.getByTestId(reportBuilderBlockTestId("second_diagram", "select")),
  );
  const controls = page.getByTestId(id("block-open"));
  await press(controls);
  const drawer = page.getByTestId(id("drawer"));
  await expect(drawer).toBeVisible();
  await expect(page.getByTestId(id("diagram-text"))).toBeVisible();
  await expectAllInteractiveControlsNamed(page);
  await expectAndRecordContrast(page, [id("drawer"), id("drawer-close")]);
  await page.getByTestId(id("diagram-text")).focus();
  await page.keyboard.press("Escape");
  await expect(drawer).toHaveCount(0);
  await expect(controls).toBeFocused();

  // Text is edited on the slide from the keyboard (Design §13.2): Enter on
  // its block opens it, the ribbon shows its tools, Shift+Tab goes to them
  // and each gives focus back to the text, and the block keeps the ring.
  await press(page.getByTestId(reportBuilderSlideTestId("first", "select")));
  const textBlockSelect = page.getByTestId(
    reportBuilderBlockTestId("first_text", "select"),
  );
  await press(textBlockSelect);
  const text = textEditor(page);
  await expect(text).toBeFocused();
  await expect(text).toHaveAccessibleDescription(
    "Shift and Tab, or Alt and F10, go to the text tools. In a table Tab goes to the next cell, and Shift and Tab to the one before. Escape ends the edit.",
  );
  await expect
    .poll(() =>
      textBlockSelect.evaluate(
        (element) => getComputedStyle(element).outlineStyle,
      ),
    )
    .toBe("solid");
  await expectAllInteractiveControlsNamed(page);
  expect(await expectRibbonIsOneFamily(page)).toEqual(
    expect.arrayContaining([
      "Bold",
      "Italic",
      "Code",
      "Bulleted list",
      "Numbered list",
      "Code block",
      "Strip",
      "Table",
      "Badge",
      "Swatch",
      "Done",
    ]),
  );
  await page.keyboard.press("Shift+Tab");
  const boldTool = textTool(page, "text-bold");
  await expect(boldTool).toBeFocused();
  await expectVisibleFocus(boldTool);
  await page.keyboard.press("Escape");
  await expect(text).toBeFocused();
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.press("Shift+Tab");
  await page.keyboard.press("Enter");
  await expect(text).toBeFocused();
  await expect(boldTool).toHaveAttribute("aria-pressed", "true");
  await expect(text.locator("strong")).toHaveText("Two accounts");
  await page.keyboard.press("ControlOrMeta+z");
  await expect(boldTool).toHaveAttribute("aria-pressed", "false");
  // The tools wrap inside the ribbon at the narrowest supported width.
  await textTool(page, "text-numbers").click();
  await expect(textTool(page, "text-start")).toHaveAccessibleName("Start at");
  await withPresentation(
    page,
    { viewport: { width: 768, height: 640 } },
    async () => {
      await expect(text).toBeFocused();
      expect(await controlsOutside(page.getByTestId(id("ribbon")))).toEqual([]);
      expect(await reflows(page)).toBe(true);
    },
  );
  await page.keyboard.press("ControlOrMeta+z");
  // A table is one to assistive technology, with its rows, headings and
  // cells, and every tool of it is reached from the caret by key alone.
  await page.keyboard.press("Alt+F10");
  await expect(boldTool).toBeFocused();
  const tableTool = textTool(page, "text-table");
  await press(tableTool);
  await expect(text).toBeFocused();
  const drawnTable = text.getByRole("table");
  await expect(drawnTable.getByRole("row")).toHaveCount(2);
  await expect(drawnTable.getByRole("cell")).toHaveCount(4);
  await page.keyboard.press("Tab");
  await page.keyboard.press("Shift+Tab");
  await expect(text).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await expect(boldTool).toBeFocused();
  const parts = textTool(page, "text-table-parts");
  await expect(parts).toHaveAccessibleName("Rows and columns");
  await expect(textTool(page, "text-column-width")).toHaveAccessibleName(
    "Column width",
  );
  await expectAllInteractiveControlsNamed(page);
  await press(parts);
  const menu = page.getByRole("menu");
  await expect(menu.getByRole("menuitem")).toHaveText([
    "Row above",
    "Row below",
    "Column left",
    "Column right",
    "Remove rows",
    "Remove columns",
  ]);
  const heading = menu.getByRole("menuitemcheckbox", { name: "Header row" });
  await expect(heading).toHaveAttribute("aria-checked", "false");
  await page.keyboard.press("End");
  await expect(heading).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(text).toBeFocused();
  await expect(drawnTable.getByRole("columnheader")).toHaveCount(2);
  await withPresentation(
    page,
    { viewport: { width: 768, height: 640 } },
    async () => {
      expect(await controlsOutside(page.getByTestId(id("ribbon")))).toEqual([]);
      expect(await reflows(page)).toBe(true);
    },
  );
  await page.keyboard.press("Escape");
  await expect(text).toHaveCount(0);
  const slideTable = slideOnCanvas(page).getByRole("table");
  await expect(slideTable.getByRole("columnheader")).toHaveCount(2);
  await expect(slideTable.getByRole("cell")).toHaveCount(2);
  await press(textBlockSelect);
  await press(tableTool);
  await expect(text).toBeFocused();
  await expect(text.locator("table")).toHaveCount(0);
  // Tab leaves the text for the slide's next control and changes nothing.
  await page.keyboard.press("Tab");
  await expect(text).toHaveCount(0);
  await expect(
    page.getByTestId(reportBuilderBlockTestId("first_image", "select")),
  ).toBeFocused();
  await press(textBlockSelect);
  await expect(text).toHaveText("Two accounts");
  await page.keyboard.press("Escape");
  await expect(text).toHaveCount(0);
  await expect(textBlockSelect).toBeFocused();

  // The crop: the drawer's fields are its keyboard path.
  await press(
    page.getByTestId(reportBuilderBlockTestId("first_image", "select")),
  );
  // The mark tools are toggles of the same family as the commands.
  await expect(page.getByTestId(id("image-cover"))).toHaveAttribute(
    "aria-pressed",
    "false",
  );
  expect(await expectRibbonIsOneFamily(page)).toEqual(
    expect.arrayContaining(["Highlight", "Arrow", "Label", "Cover", "Dim"]),
  );
  // The image tools make the ribbon its fullest. At the narrowest supported
  // width it and the header wrap: every control stays whole inside its band,
  // and the workspace does not scroll sideways.
  await withPresentation(
    page,
    { viewport: { width: 768, height: 640 } },
    async () => {
      expect(await controlsOutside(page.getByTestId(id("header")))).toEqual([]);
      expect(await controlsOutside(page.getByTestId(id("ribbon")))).toEqual([]);
      expect(await reflows(page)).toBe(true);
    },
  );
  // An armed tool shows the family's pressed paint and gives it up again.
  // The paint is read once the fade out of the pointer state has ended.
  const cover = page.getByTestId(id("image-cover"));
  const coverPaint = () =>
    cover.evaluate(async (element) => {
      await new Promise(requestAnimationFrame);
      await Promise.all(
        element
          .getAnimations()
          .map((animation) => animation.finished.catch(() => undefined)),
      );
      return getComputedStyle(element).backgroundColor;
    });
  await expect(cover).not.toHaveAttribute("aria-disabled", "true");
  const unarmed = await coverPaint();
  await cover.click();
  await expect(cover).toHaveAttribute("aria-pressed", "true");
  await page.mouse.move(0, 0);
  expect(await coverPaint()).not.toBe(unarmed);
  await cover.click();
  await expect(cover).toHaveAttribute("aria-pressed", "false");
  await page.mouse.move(0, 0);
  expect(await coverPaint()).toBe(unarmed);
  await press(controls);
  // The fields show the whole image once its size is read. The area stays on
  // the image: narrow it first, then move it.
  await expect(page.getByTestId(id("crop-width"))).toHaveValue("160");
  for (const [field, value] of [
    ["crop-width", "100"],
    ["crop-x", "12"],
  ] as const) {
    const input = page.getByTestId(id(field));
    await input.focus();
    await expectVisibleFocus(input);
    await input.press("Control+A");
    await page.keyboard.type(value);
    await expect(input).toHaveValue(value);
  }
  await page.keyboard.press("Tab");
  await expectSaveState(page, "saved", 30_000);
  await expect
    .poll(async () => {
      const slide = itemAt((await saved()).document.slides, 1, "Slide");
      const image = itemAt(itemAt(slide.rows, 0, "Row").columns, 1, "Column")
        .blocks[0]?.image;
      return image?.crop;
    })
    .toEqual({ x: 12, y: 0, w: 100, h: 90 });
  await page.keyboard.press("Escape");
  await expect(drawer).toHaveCount(0);

  // Presenting takes focus, moves by key, announces, and Escape returns
  // focus to Present.
  const present = page.getByTestId(id("present"));
  await press(present);
  const presenting = page.getByTestId(id("presenting"));
  await expect(presenting).toBeFocused();
  // Tab leaves focus on the slide, and the keys answer after it: a presenter
  // cannot see which element has focus.
  await page.keyboard.press("Tab");
  await expect(presenting).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await expect(presenting).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await expect(live).toContainText("Slide 3 of 3");
  // The keys answer when focus is off the slide too.
  await page.evaluate(() => (document.activeElement as HTMLElement).blur());
  await expect(presenting).not.toBeFocused();
  await page.keyboard.press("ArrowLeft");
  await expect(live).toContainText("Slide 2 of 3");
  await page.keyboard.press("Escape");
  await expect(presenting).toHaveCount(0);
  await expect(present).toBeFocused();

  // A command that becomes unavailable while it holds focus keeps it (Design
  // §12.2): Undo from the keyboard until nothing is left to undo.
  const undo = page.getByTestId(id("undo"));
  await expect(undo).not.toHaveAttribute("aria-disabled", "true");
  await undo.focus();
  await expect(async () => {
    await page.keyboard.press("Enter");
    await expect(undo).toHaveAttribute("aria-disabled", "true", {
      timeout: 500,
    });
  }).toPass({ timeout: 60_000 });
  await expect(undo).toBeFocused();
  await expectVisibleFocus(undo);
  await expect(undo).toHaveJSProperty("disabled", false);
  // Focus departs: from then Undo is no tab stop. Redo, which can act now,
  // takes focus and shows the ring.
  const redo = page.getByTestId(id("redo"));
  await redo.focus();
  await expectVisibleFocus(redo);
  await expect(undo).toHaveJSProperty("disabled", true);
});
