// What an analyst does in the Report builder, one small step each: open the
// builder, make or open a deck, add slides, columns and blocks, write text and
// Mermaid, place and crop a screenshot, and export a PDF. Every control is
// found by its Report builder test ID or its accessible role and name.

import { readFile } from "node:fs/promises";
import type { CreateReportCompositionResponse } from "@cartulary/protocol-ts/http";
import {
  reportBuilderBlockTestId,
  reportBuilderColumnTestId,
  reportBuilderDeckTestId,
  reportBuilderEvidenceTestId,
  reportBuilderExportTestId,
  reportBuilderSlideTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import {
  type Download,
  expect,
  type Locator,
  type Page,
  type TestInfo,
} from "@playwright/test";

import { deckCreatePath } from "./decks";

/** How long an export may take: the installed renderer draws every page. */
const exportTimeout = 240_000;

const byId = (
  page: Page,
  selector: Parameters<typeof reportBuilderTestId>[0],
) => page.getByTestId(reportBuilderTestId(selector));

/** The deck header's save state: `Saved`, `Syncing` or `Conflict`. */
export const saveState = (page: Page) => byId(page, "save-state");

/** The slide being edited, as the live slide view draws it. */
export const slideOnCanvas = (page: Page) => byId(page, "canvas-slide");

/** A slide's entry in the deck's slide list. */
export const slideEntry = (page: Page, slideId: string) =>
  page.getByTestId(reportBuilderSlideTestId(slideId));

/** The text of the block being edited in place, on the slide. */
export const textEditor = (page: Page) =>
  byId(page, "canvas-text-editor").getByRole("textbox", {
    name: "Text",
    exact: true,
  });

export async function expectSaveState(
  page: Page,
  state: "saved" | "syncing" | "conflict",
  timeout?: number,
) {
  await expect(saveState(page)).toHaveAttribute(
    "data-save-state",
    state,
    timeout === undefined ? {} : { timeout },
  );
}

/** Opens More views, then the Report builder workspace of the open incident. */
export async function openReportBuilder(page: Page) {
  await page.getByRole("button", { name: "More views", exact: true }).click();
  const tab = byId(page, "tab");
  await expect(tab).toBeVisible();
  await tab.click();
  await expect(byId(page, "workspace")).toBeVisible();
}

type DeckStart =
  | { readonly kind: "empty" }
  | {
      readonly kind: "starter_deck" | "starter_slide";
      /** A starter's name, such as `before_after`. */
      readonly starter: string;
    };

/**
 * Creates a deck from the deck list and returns its composition ID. The new
 * deck opens at once.
 */
export async function createDeck(
  page: Page,
  incidentId: string,
  title: string,
  start: DeckStart = { kind: "empty" },
): Promise<string> {
  await byId(page, "deck-create").click();
  const dialog = byId(page, "deck-create-dialog");
  await expect(dialog).toBeVisible();
  await dialog
    .getByTestId(reportBuilderTestId("deck-create-title"))
    .fill(title);
  if (start.kind === "empty") {
    await dialog.getByTestId(reportBuilderTestId("deck-create-empty")).check();
  } else {
    await dialog
      .getByTestId(
        reportBuilderTestId(
          start.kind === "starter_deck"
            ? "deck-create-starter-deck"
            : "deck-create-starter-slide",
        ),
      )
      .check();
    await dialog
      .getByTestId(reportBuilderTestId("deck-create-starter"))
      .selectOption(start.starter);
  }
  const createPath = deckCreatePath(incidentId);
  const created = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      new URL(response.url()).pathname === createPath,
  );
  await dialog.getByTestId(reportBuilderTestId("deck-create-submit")).click();
  const response = await created;
  expect(response.status()).toBe(201);
  const body = (await response.json()) as CreateReportCompositionResponse;
  await expect(byId(page, "deck")).toBeVisible();
  await expect(dialog).toHaveCount(0);
  return body.data.composition_id;
}

/** Opens a deck that has slides from the deck list; its first slide shows. */
export async function openDeck(page: Page, compositionId: string) {
  await page
    .getByTestId(reportBuilderDeckTestId(compositionId, "open"))
    .click();
  await expect(byId(page, "deck")).toBeVisible();
  await expect(byId(page, "canvas")).toBeVisible();
}

/** Adds a blank slide after the selected one; the new slide is selected. */
export async function addSlide(page: Page) {
  await byId(page, "slide-add").click();
}

export async function selectSlide(page: Page, slideId: string) {
  const select = page.getByTestId(reportBuilderSlideTestId(slideId, "select"));
  await select.click();
  await expect(select).toHaveAttribute("aria-current", "true");
}

/** Types the selected slide's title on the canvas, then leaves the field. */
export async function setSlideTitle(page: Page, title: string) {
  await byId(page, "canvas")
    .getByRole("button", { name: /^Slide title/ })
    .click();
  const input = byId(page, "slide-title-input");
  await input.fill(title);
  await input.press("Escape");
  await expect(input).toHaveCount(0);
}

/** Picks a column on the canvas, so blocks are added to it. Rows and columns count from 1. */
export async function chooseColumn(
  page: Page,
  slideId: string,
  row: number,
  column: number,
) {
  const place = page.getByTestId(
    reportBuilderColumnTestId(slideId, row, column),
  );
  await place.click();
  await expect(place).toHaveAttribute("aria-pressed", "true");
}

/** Adds a column after the given one; the rows' columns then share the width. */
export async function addColumnAfter(
  page: Page,
  slideId: string,
  row: number,
  column: number,
) {
  await chooseColumn(page, slideId, row, column);
  await byId(page, "column-menu").click();
  await page
    .getByTestId(reportBuilderColumnTestId(slideId, row, column, "add"))
    .click();
  await expect(
    page.getByTestId(reportBuilderColumnTestId(slideId, row, column + 1)),
  ).toBeVisible();
}

type TextTool = Extract<
  Parameters<typeof reportBuilderTestId>[0],
  `text-${string}`
>;

/** One of the ribbon's text tools, which show while text is edited. */
export const textTool = (page: Page, tool: TextTool) => byId(page, tool);

/** Opens a text block for editing with the caret at its end. */
export async function openText(page: Page, blockId: string) {
  const select = page.getByTestId(reportBuilderBlockTestId(blockId, "select"));
  await select.focus();
  await select.press("Enter");
  await expect(textEditor(page)).toBeFocused();
}

/** Ends a text edit with Escape, which keeps the text. */
export async function leaveText(page: Page) {
  await page.keyboard.press("Escape");
  await expect(textEditor(page)).toHaveCount(0);
}

/**
 * Adds a text block to the chosen column and types its text in place, in the
 * form that `tool` gives it. A line end is the Enter key.
 */
export async function addTextBlock(page: Page, words: string, tool?: TextTool) {
  await byId(page, "block-add-text").click();
  await expect(textEditor(page)).toBeFocused();
  if (tool !== undefined) await textTool(page, tool).click();
  await page.keyboard.type(words);
  await leaveText(page);
}

/** Opens a text block's in-place editor and types over its text. */
export async function editTextBlock(
  page: Page,
  blockId: string,
  words: string,
) {
  await page.getByTestId(reportBuilderBlockTestId(blockId, "select")).click();
  await expect(textEditor(page)).toBeFocused();
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.type(words);
  await leaveText(page);
}

/** Adds a diagram block to the chosen column; the new block is selected. */
export async function addDiagramBlock(page: Page) {
  await byId(page, "block-add-diagram").click();
  await expect(byId(page, "block-open")).not.toHaveAttribute(
    "aria-disabled",
    "true",
  );
}

/** Opens the drawer's controls for the selected block. */
export async function openBlockControls(page: Page) {
  await byId(page, "block-open").click();
  await expect(byId(page, "block-controls")).toBeVisible();
}

/** Replaces the selected diagram block's Mermaid text in the drawer. */
export async function typeMermaid(page: Page, mermaid: string) {
  await byId(page, "diagram-text").fill(mermaid);
}

/**
 * The slide on the canvas shows the diagram with every label, and the
 * drawer reports no fault.
 */
export async function expectDiagramDrawn(
  page: Page,
  labels: readonly string[],
) {
  const slide = slideOnCanvas(page);
  // A label's own box is non-empty even when the drawing around it is 0 px
  // high and clips it, so the drawing's box is checked first.
  await expect(slide.locator("svg.drawing").first()).toBeVisible();
  for (const label of labels)
    await expect(slide.getByText(label, { exact: true }).first()).toBeVisible();
  await expect(byId(page, "diagram-error")).toHaveCount(0);
}

/**
 * Adds an image block to the chosen column through the Incident panel's
 * Screenshots view, which stays open; the new image is selected, and its
 * controls are then opened in the drawer.
 */
export async function insertScreenshot(page: Page, recordId: string) {
  await byId(page, "block-add-image").click();
  const panel = byId(page, "incident-panel");
  await expect(panel).toBeVisible();
  await expect(byId(page, "incident-kind")).toHaveValue("screenshot");
  await panel.getByTestId(reportBuilderEvidenceTestId(recordId)).click();
  await byId(page, "block-open").click();
  await expect(byId(page, "block-controls")).toBeVisible();
}

/**
 * Types a crop into the drawer's X, Y, width and height fields, in the
 * image's stored pixels.
 */
export async function cropScreenshot(
  page: Page,
  crop: {
    readonly x: number;
    readonly y: number;
    readonly w: number;
    readonly h: number;
  },
) {
  const fields = [
    [byId(page, "crop-x"), crop.x],
    [byId(page, "crop-y"), crop.y],
    [byId(page, "crop-width"), crop.w],
    [byId(page, "crop-height"), crop.h],
  ] as const;
  // The fields show the whole image once its pixel grid is read.
  await expect(byId(page, "crop-width")).not.toHaveValue("");
  await expect(byId(page, "image-drawing").locator("img")).toBeVisible();
  for (const [field, value] of fields) await field.fill(String(value));
  for (const [field, value] of fields)
    await expect(field).toHaveValue(String(value));
}

/**
 * Exports the open deck from the header's Export PDF, once it is saved, and
 * waits for the export to finish. Returns the panel's result.
 */
export async function exportPdf(page: Page, pages: "slides" | "steps") {
  await byId(page, "export").click();
  const panel = byId(page, "export-panel");
  await expect(panel).toBeVisible();
  await panel
    .getByTestId(
      reportBuilderTestId(
        pages === "slides" ? "export-pages-slides" : "export-pages-steps",
      ),
    )
    .check();
  const start = panel.getByTestId(reportBuilderTestId("export-start"));
  await expect(start).toBeEnabled();
  await start.click();
  const result = panel.getByTestId(reportBuilderTestId("export-result"));
  const failure = panel.getByTestId(reportBuilderTestId("export-failure"));
  await expect(result.or(failure)).toBeVisible({ timeout: exportTimeout });
  await expect(failure).toHaveCount(0);
  return result;
}

// The browser runs remotely, so each file is saved into the test's output.
async function savedBytes(download: Download, testInfo: TestInfo) {
  expect(await download.failure()).toBeNull();
  const path = testInfo.outputPath(
    `${testInfo.retry}-${download.suggestedFilename()}`,
  );
  await download.saveAs(path);
  return readFile(path);
}

/** Downloads an export with its Download link inside `scope`. */
export async function downloadExport(
  page: Page,
  scope: Locator,
  exportId: string,
  testInfo: TestInfo,
): Promise<Buffer> {
  const download = page.waitForEvent("download");
  await scope
    .getByTestId(reportBuilderExportTestId(exportId, "download"))
    .click();
  return savedBytes(await download, testInfo);
}

/**
 * Opens an export in a new tab with its Open button inside `scope` and
 * returns the bytes the tab shows. A browser without a PDF viewer, such as
 * headless Chromium, saves the opened file instead of showing it.
 */
export async function openExportInNewTab(
  page: Page,
  scope: Locator,
  exportId: string,
  testInfo: TestInfo,
): Promise<Uint8Array> {
  const popupEvent = page.waitForEvent("popup");
  await scope.getByTestId(reportBuilderExportTestId(exportId, "open")).click();
  const popup = await popupEvent;
  const opened = await Promise.any([
    popup.waitForEvent("download").then(async (viewed) => {
      expect(viewed.url()).toMatch(/^blob:/);
      return new Uint8Array(await savedBytes(viewed, testInfo));
    }),
    popup.waitForURL(/^blob:/).then(async () => {
      const bytes = await page.evaluate(async (url) => {
        const response = await fetch(url);
        return Array.from(new Uint8Array(await response.arrayBuffer()));
      }, popup.url());
      return Uint8Array.from(bytes);
    }),
  ]);
  await popup.close();
  return opened;
}

/** How many pixels of the canvas's drawn picture have exactly `colour`. */
export const drawnPixelsOf = (
  page: Page,
  colour: readonly [number, number, number],
) =>
  page
    .getByTestId(reportBuilderTestId("canvas-slide"))
    .evaluate(async (host, wanted) => {
      const image = host.shadowRoot?.querySelector("img");
      if (!(image instanceof HTMLImageElement)) return null;
      await image.decode();
      const canvas = document.createElement("canvas");
      canvas.width = image.naturalWidth;
      canvas.height = image.naturalHeight;
      const context = canvas.getContext("2d");
      if (context === null) return null;
      context.drawImage(image, 0, 0);
      const { data } = context.getImageData(0, 0, canvas.width, canvas.height);
      let count = 0;
      for (let at = 0; at < data.length; at += 4)
        if (
          data[at] === wanted[0] &&
          data[at + 1] === wanted[1] &&
          data[at + 2] === wanted[2]
        )
          count += 1;
      return count;
    }, colour);
