import assert from "node:assert/strict";
import { codeFill, codeInk, tokenKinds } from "@cartulary/slide-kit";
import {
  reportBuilderBlockTestId,
  reportBuilderDeckTestId,
  reportBuilderExportTestId,
  reportBuilderSlideTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import { timelineViewSchemaId } from "@cartulary/view-contracts";
import type { Locator, Page, TestInfo } from "@playwright/test";
import { test as base, expect } from "./fixtures";
import {
  openIncidentAsTrackedUser,
  openIncidentFromLanding,
} from "./pages/incidentDirectory";
import { csrfHeaders } from "./support/auth/browserSession";
import { setEvidenceCustodyFault } from "./support/evidence/fixtures";
import { createIncidentMemberUser } from "./support/incidents/memberships";
import {
  downloadExport,
  expectSaveState,
  exportPdf,
  leaveText,
  openBlockControls,
  openDeck,
  openReportBuilder,
  openText,
  selectSlide,
  slideOnCanvas,
  textEditor,
  textTool,
} from "./support/reportBuilder/builder";
import {
  checkEventMap,
  withoutAllocatedIds,
} from "./support/reportBuilder/checkEventMap";
import { checkStoryFrame } from "./support/reportBuilder/checkStoryFrame";
import {
  type CodeSample,
  codeDeck,
  codeSlides,
} from "./support/reportBuilder/codeDeck";
import { confidentialEvidence } from "./support/reportBuilder/confidentialEvidence";
import {
  assertConfidentialExport,
  croppedCover,
} from "./support/reportBuilder/confidentialImages";
import {
  type CorpusWorker,
  corpusFixture,
  readDeckFile,
} from "./support/reportBuilder/corpus";
import { digest, template } from "./support/reportBuilder/deckBinding";
import {
  type DeckDocument,
  deckSchemaId,
  diagramBlock,
  imageBlock,
  itemAt,
  listDeckExports,
  oneRowSlide,
  readDeck,
  seedDeck,
  slideBlocks,
} from "./support/reportBuilder/decks";
import { copyAndDim } from "./support/reportBuilder/dimCopy";
import { draftMap, seedMap } from "./support/reportBuilder/draftMap";
import { drawnTexts, glyphsByFont } from "./support/reportBuilder/drawnFonts";
import { expectations } from "./support/reportBuilder/expectations";
import {
  seedIncident,
  uploadImage,
} from "./support/reportBuilder/incidentSeed";
import {
  embeddedImage,
  isBlack,
  pdfFillColours,
  pdfFontNames,
  pdfHeader,
  pdfPageCount,
  pdfPageTexts,
  pixelsOfColour,
  rgbAt,
} from "./support/reportBuilder/pdf";
import {
  checkPdfAlignment,
  type StoryFrame,
} from "./support/reportBuilder/pdfAlignment";
import { pdfRGBImages } from "./support/reportBuilder/pdfImages";
import { expectPicture } from "./support/reportBuilder/pictures";
import { replaceScreenshotFile } from "./support/reportBuilder/screenshots";
import { symbols, symbolsDeck } from "./support/reportBuilder/symbolsDeck";
import {
  cellOf,
  columnParts,
  partWidths,
  pixelsOutsideCells,
  rowsOnSlide,
  tableDeck,
  unbroken,
} from "./support/reportBuilder/tableDeck";
import { apiBase } from "./support/runtime/configuration";
import { uniqueEmail, uniqueTxn } from "./support/runtime/fixtureIdentity";
import { publicHttpOperation } from "./support/transport/publicHttpOperationClient";
import { atJsonOrigin } from "./support/transport/publicJsonClient";
import { installOwnedRoute } from "./support/transport/requestInterception";
import { patchRecord } from "./support/workbook/query";

const test = base.extend<Record<never, never>, CorpusWorker>(corpusFixture);

test.use({ jobSettlementTimeout: 180_000 });
const control = (page: Page, id: Parameters<typeof reportBuilderTestId>[0]) =>
  page.getByTestId(reportBuilderTestId(id));
async function enter(page: Page, incident: string, deck: string) {
  await openIncidentFromLanding(page, incident);
  await openReportBuilder(page);
  await openDeck(page, deck);
}
async function printDeck(
  page: Page,
  testInfo: TestInfo,
  incident: string,
  deck: string,
  mode: "slides" | "steps",
  count: number,
) {
  const result = await exportPdf(page, mode);
  const exported = itemAt(
    await listDeckExports(page, incident, deck),
    0,
    "Export",
  );
  expect(exported.page_count).toBe(count);
  const pdf = await downloadExport(page, result, exported.export_id, testInfo);
  expect(pdfHeader(pdf)).toBe("%PDF-");
  expect(pdfPageCount(pdf)).toBe(count);
  await control(page, "drawer-close").click();
  return pdf;
}
// Mermaid emits a zero-width break opportunity for an empty sequence label.
const compact = (text: string) => text.replace(/\s|\u200b/g, "");

interface PresentOptions {
  readonly storyFocus?: string;
  readonly pictures?: boolean;
  /** A check of each slide as Present draws it, before its picture. */
  readonly each?: (frame: Locator, slideId: string) => Promise<void>;
}

// Each step's picture is kept for a story deck, whose frame is also checked
// against the selected box, and when pictures are asked for.
async function present(
  page: Page,
  deck: DeckDocument,
  steps: number[],
  {
    storyFocus,
    pictures = storyFocus !== undefined,
    each,
  }: PresentOptions = {},
) {
  await selectSlide(page, itemAt(deck.slides, 0, "First slide").slide_id);
  await control(page, "present").click();
  const host = control(page, "presenting");
  await expect(host).toBeFocused();
  const view = host.locator("[data-slide-state]");
  const frames: StoryFrame[] = [];
  expect(deck.slides.length).toBe(steps.length);
  for (const [index, slide] of deck.slides.entries()) {
    const count = itemAt(steps, index, "Expected steps");
    for (let i = 0; i < count; i++) {
      if (frames.length) {
        const previous = await view.locator(".slide").elementHandle();
        assert(previous);
        await page.keyboard.press("ArrowRight");
        await expect
          .poll(() => previous.evaluate((e) => e.isConnected))
          .toBe(false);
        await previous.dispose();
      }
      await expect(view).toHaveAttribute("data-slide-state", "drawn");
      await expect(view.locator(".title")).toHaveText(slide.title);
      const frame = view.locator(".slide");
      if (storyFocus !== undefined)
        await checkStoryFrame(frame, slide, storyFocus, i);
      await each?.(frame, slide.slide_id);
      for (const block of slideBlocks(slide))
        if (block.image)
          await expect(
            view.getByAltText(block.image.alt, { exact: true }),
          ).toBeVisible({ visible: i >= block.step });
      const text = await frame.evaluate((root) => {
        // Chromium paints each positioned list marker after its row's
        // in-flow text. Match PDF stream order without discarding badges.
        let visible = "";
        function collect(node: Node) {
          if (node.nodeType === Node.TEXT_NODE) {
            if (
              node.parentElement?.checkVisibility({ visibilityProperty: true })
            )
              visible += node.textContent;
            return;
          }
          // List rows are positioned. Chromium paints them after in-flow
          // paragraphs and code within the same text block.
          if (node instanceof Element && node.matches(".block.text")) {
            for (const child of node.children)
              if (!child.matches(".list")) collect(child);
            for (const list of node.querySelectorAll(":scope > .list"))
              collect(list);
            return;
          }
          const marker =
            node instanceof Element && node.matches(".list .item")
              ? node.querySelector(":scope > .lead")
              : null;
          for (const child of node.childNodes)
            if (child !== marker) collect(child);
          if (marker) collect(marker);
        }
        collect(root);
        return visible;
      });
      frames.push({
        slide: slide.slide_id,
        step: i + 1,
        last: i + 1 === count,
        text: compact(text),
        png: pictures
          ? await frame.screenshot({ scale: "css", animations: "disabled" })
          : null,
      });
    }
  }
  await page.keyboard.press("Escape");
  await expect(host).toHaveCount(0);
  return frames;
}

test("Identity briefing presents all steps and exports repeatable covered images in both page modes", async ({
  testActorPage: page,
  corpus,
}, testInfo) => {
  test.setTimeout(360_000);
  const { walkthrough: w } = expectations(corpus);
  const seeded = await seedIncident(page, corpus, "identity", {
    all: true,
    decks: ["walkthrough"],
  });
  await testInfo.attach("identity-seed-ms", {
    body: String(seeded.durationMs),
  });
  const id = seeded.deck("walkthrough");
  const { doc } = template(corpus, "identity", "walkthrough");
  await enter(page, seeded.incidentId, id);
  const table = w.covered_table,
    gif = w.gif;
  for (const slide of doc.slides) {
    await selectSlide(page, slide.slide_id);
    const canvas = slideOnCanvas(page);
    await expect(canvas).toHaveAttribute("data-slide-state", "drawn");
    await expect(canvas.locator(".title")).toHaveText(slide.title);
    for (const block of slideBlocks(slide)) {
      if (!block.image) continue;
      const picture = canvas.getByAltText(block.image.alt, { exact: true });
      await expect(picture).toBeVisible({ visible: block.step === 0 });
      await expect
        .poll(() =>
          picture.evaluate(
            (node) => node instanceof HTMLImageElement && node.naturalWidth > 0,
          ),
        )
        .toBe(true);
      if (block.block_id === "covered-table")
        await expectPicture(picture, {
          size: table.embedded_size,
          probe: table.probe_cropped_xy,
          colour: table.expected_cropped_rgb,
          absent: table.probe_original_rgb,
          black: table.opaque_black_rect_in_cropped_image,
        });
      if (block.block_id === "results-timeline")
        await expectPicture(picture, {
          size: gif.size,
          probe: gif.first_frame_probe_xy,
          colour: gif.first_frame_rgb,
          absent: gif.second_frame_rgb,
        });
    }
  }
  const presented = await present(page, doc, w.step_counts);
  expect(presented).toHaveLength(w.pages.steps);
  let previous: string[] | undefined;
  for (const mode of ["slides", "steps", "slides"] as const) {
    const pdf = await printDeck(
      page,
      testInfo,
      seeded.incidentId,
      id,
      mode,
      w.pages[mode],
    );
    expect(pdf.toString("latin1")).not.toContain(w.excluded_speaker_note);
    const text = pdfPageTexts(pdf);
    expect(text).toHaveLength(w.pages[mode]);
    expect(compact(text.join(""))).not.toContain(w.excluded_speaker_note);
    const images = await pdfRGBImages(pdf, {
      files: [corpus.read("identity/images/sign-ins.png")],
      markers: [w.excluded_speaker_note],
    });
    const covered = embeddedImage(images, table.embedded_size);
    expect(isBlack(covered, table.opaque_black_rect_in_cropped_image)).toBe(
      true,
    );
    expect(rgbAt(covered, table.probe_cropped_xy)).toEqual(
      table.expected_cropped_rgb,
    );
    expect(pixelsOfColour(covered.rgb, table.probe_original_rgb)).toBe(0);
    const strip = embeddedImage(images, gif.size);
    expect(rgbAt(strip, gif.first_frame_probe_xy)).toEqual(gif.first_frame_rgb);
    expect(pixelsOfColour(strip.rgb, gif.second_frame_rgb)).toBe(0);
    if (mode === "slides") {
      const hashes = images.map((image) => digest(image.encoded)).sort();
      if (previous) expect(hashes).toEqual(previous);
      previous = hashes;
    }
  }
});

async function failedExport(
  page: Page,
  incidentId: string,
  deckId: string,
  details: Record<string, unknown>,
  message: string,
) {
  await control(page, "export").click();
  const started = page.waitForResponse(
    (r) =>
      r.request().method() === "POST" &&
      r.status() === 202 &&
      r.url().includes(deckId),
  );
  await control(page, "export-start").click();
  const job = (await (await started).json()).data;
  const failure = control(page, "export-failure");
  await expect(failure).toBeVisible({ timeout: 180_000 });
  await expect(failure).toContainText(message);
  const result = await publicHttpOperation({
    operationID: "getJob",
    pathParameters: { job_id: job.job_id },
    request: atJsonOrigin(page.request, apiBase),
  });
  assert(result.ok);
  expect(result.payload.data).toMatchObject({
    status: "failed",
    error_summary: { details },
  });
  expect(await listDeckExports(page, incidentId, deckId)).toEqual([]);
  await control(page, "drawer-close").click();
}

test("a screenshot whose file was replaced after its covers were set is withheld with Use the new file, its export fails naming the replaced file, and Use the new file keeps the covers on the new file", async ({
  testActorPage: page,
  corpus,
}, testInfo) => {
  test.setTimeout(300_000);
  const { walkthrough: w } = expectations(corpus);
  const r = w.replacement,
    table = w.covered_table;
  const seeded = await seedIncident(page, corpus, "identity", {
    decks: ["walkthrough"],
  });
  const { incidentId } = seeded,
    id = seeded.deck("walkthrough");
  const shot = seeded.images.get("sign-ins.png");
  assert(shot);
  const { doc } = template(corpus, "identity", "walkthrough");
  const position = doc.slides.findIndex((s) => s.slide_id === "turning-point");
  const slide = itemAt(doc.slides, position, "Table");
  const image = slideBlocks(slide).find(
    (b) => b.block_id === "covered-table",
  )?.image;
  assert(image?.crop);
  await replaceScreenshotFile(page, incidentId, shot.id, {
    filename: r.file,
    png: corpus.read("identity/images/" + r.file),
  });
  await enter(page, incidentId, id);
  await selectSlide(page, slide.slide_id);
  const take = page.getByTestId(
    reportBuilderBlockTestId("covered-table", "use-new-file"),
  );
  await expect(take).toHaveText("Use the new file");
  await expect(slideOnCanvas(page).locator("img")).toHaveCount(0);
  await failedExport(
    page,
    incidentId,
    id,
    {
      reason_code: r.expected_export_reason,
      image_reason: r.image_reason,
      slide_number: position + 1,
      slide_id: slide.slide_id,
      block_id: "covered-table",
    },
    `Slide ${position + 1}, “${slide.title}”: The evidence file was replaced`,
  );
  await take.click();
  await expect(take).toHaveCount(0);
  const saved = async () => {
    await expectSaveState(page, "saved", 30_000);
    return (await readDeck(page, incidentId, id)).document.slides
      .flatMap(slideBlocks)
      .find((b) => b.block_id === "covered-table")?.image;
  };
  expect(await saved()).toEqual({
    ...image,
    evidence_record_id: shot.id,
    file_sha256: r.sha256,
  });
  await page
    .getByTestId(reportBuilderBlockTestId("covered-table", "select"))
    .click();
  await openBlockControls(page);
  const x = page
    .getByRole("group", { name: "Cover 1", exact: true })
    .getByLabel("X", { exact: true });
  const target = r.reapply_cover_after_review;
  await x.fill(String(target.x));
  await x.blur();
  expect((await saved())?.covers).toEqual([target]);
  await control(page, "drawer-close").click();
  const black = {
    ...target,
    x: target.x - image.crop.x,
    y: target.y - image.crop.y,
  };
  await expectPicture(slideOnCanvas(page).locator("img"), {
    size: table.embedded_size,
    absent: table.probe_original_rgb,
    black,
  });
  const images = await pdfRGBImages(
    await printDeck(page, testInfo, incidentId, id, "slides", w.pages.slides),
  );
  const covered = embeddedImage(images, table.embedded_size);
  expect(isBlack(covered, black)).toBe(true);
  expect(pixelsOfColour(covered.rgb, table.probe_original_rgb)).toBe(0);
});

test("Covered PNG and JPEG exports exclude source metadata and thumbnails and preserve the evidence", async ({
  testActorPage: page,
  corpus,
}, testInfo) => {
  test.setTimeout(180_000);
  const { incidentId } = await seedIncident(page, corpus, "identity", {});
  const sources = [
    await confidentialEvidence(page, incidentId, "png"),
    await confidentialEvidence(page, incidentId, "jpeg"),
  ] as const;
  const [png, jpeg] = sources;
  const slide = oneRowSlide("redacted", "Redacted images", [
    { width: 6, blocks: [png.block] },
    { width: 6, blocks: [jpeg.block] },
  ]);
  const id = await seedDeck(page, incidentId, {
    title: "Confidentiality",
    document: { schema_id: deckSchemaId, slides: [slide] },
  });
  await enter(page, incidentId, id);
  for (const presenting of [false, true]) {
    if (presenting) await control(page, "present").click();
    const view = presenting ? control(page, "presenting") : slideOnCanvas(page);
    await expect(view.locator("img")).toHaveCount(2);
    for (const { fixture, checkOriginal } of sources) {
      await expectPicture(view.getByAltText("Private " + fixture.format), {
        size: [fixture.crop.w, fixture.crop.h],
        black: croppedCover(fixture),
        probe: [0, 0],
        colour: [fixture.background, fixture.background, fixture.background],
      });
      await checkOriginal();
    }
  }
  await page.keyboard.press("Escape");
  for (const mode of ["slides", "steps"] as const) {
    const pdf = await printDeck(page, testInfo, incidentId, id, mode, 1);
    await assertConfidentialExport(
      pdf,
      sources.map((s) => s.fixture),
    );
    for (const source of sources) await source.checkOriginal();
  }
});

test("Image custody and incident boundaries hold in the builder, Present and PDF exports", async ({
  testActorPage: page,
  corpus,
}, testInfo) => {
  test.setTimeout(360_000);
  const { images } = expectations(corpus);
  const { incidentId } = await seedIncident(page, corpus, "identity", {});
  const foreign = await seedIncident(page, corpus, "identity", {});
  const placed = async (name: string, file: string, owner = incidentId) => {
    const shot = await uploadImage(page, corpus, owner, "identity", file);
    const block = imageBlock(
      "picture",
      shot.id,
      corpus.read("identity/images/" + file),
      "Incident image",
    );
    const document = {
      schema_id: deckSchemaId,
      slides: [oneRowSlide("proof", name, [{ width: 12, blocks: [block] }])],
    } as DeckDocument;
    const deck = await seedDeck(page, incidentId, { title: name, document });
    return { shot, deck };
  };
  const cases = [
    { ...images.webp, ...(await placed("Format", images.webp.file)) },
    {
      ...images.quarantine,
      ...(await placed("Quarantine", images.quarantine.file)),
    },
    {
      ...images.foreign,
      ...(await placed("Foreign", images.foreign.file, foreign.incidentId)),
    },
  ];
  const transparent = await placed("Transparent", images.transparent.file);
  const quarantine = itemAt(cases, 1, "Quarantined evidence");
  await enter(page, incidentId, quarantine.deck);
  await expect(slideOnCanvas(page).locator("img")).toBeVisible();
  await control(page, "back").click();
  await setEvidenceCustodyFault(
    page,
    incidentId,
    quarantine.shot.id,
    "quarantined",
  );
  for (const f of cases) {
    await openDeck(page, f.deck);
    const canvas = slideOnCanvas(page);
    await expect(canvas.locator(".withheld")).toContainText(f.message);
    await expect(canvas.locator("img, canvas")).toHaveCount(0);
    await control(page, "present").click();
    const view = control(page, "presenting");
    await expect(view.locator("[data-slide-state]")).toHaveAttribute(
      "data-slide-state",
      "drawn",
    );
    const empty = view.locator(".withheld");
    await expect(empty).toHaveAttribute("aria-hidden", "true");
    await expect(empty).toBeEmpty();
    await expect(view.locator("img, canvas")).toHaveCount(0);
    await page.keyboard.press("Escape");
    await failedExport(
      page,
      incidentId,
      f.deck,
      {
        reason_code: "image_unavailable",
        image_reason: f.reason,
        slide_number: 1,
        slide_id: "proof",
        block_id: "picture",
      },
      f.message,
    );
    await control(page, "back").click();
  }
  await openDeck(page, transparent.deck);
  await expectPicture(slideOnCanvas(page).locator("img"), {
    size: images.transparent.size,
    transparent: true,
  });
  const pdf = await printDeck(
    page,
    testInfo,
    incidentId,
    transparent.deck,
    "slides",
    1,
  );
  const picture = embeddedImage(
    await pdfRGBImages(pdf),
    images.transparent.size,
  );
  expect(picture.rgb.some((value) => value > 0)).toBe(true);
});

test("an analyst ticks thirty events with branches, failures and a return in the Incident panel and drafts a map holding every event once and no line without a recorded event", async ({
  testActorPage: page,
  corpus,
}) => {
  test.setTimeout(300_000);
  const seed = await seedMap(page, corpus);
  await enter(page, seed.incidentId, seed.id);
  const { map } = expectations(corpus);
  const drafts = [];
  for (const order of [map.selection, map.second_selection]) {
    await draftMap(page, seed, order);
    const { document } = await readDeck(page, seed.incidentId, seed.id);
    expect(document.slides).toHaveLength(drafts.length + 2);
    const slide = document.slides.at(-1);
    assert(slide);
    checkEventMap(corpus, slide, seed.record);
    // The whole map shows: none of it is cut at the slide's foot.
    const canvas = slideOnCanvas(page);
    await expect(canvas).toHaveAttribute("data-slide-state", "drawn");
    const drawing = await canvas
      .locator(".diagram svg.drawing")
      .evaluate((svg) => {
        const slide = svg.closest(".slide");
        if (!slide) throw new Error("the drawing is on no slide");
        const [map, paper] = [svg, slide].map((element) =>
          element.getBoundingClientRect(),
        ) as [DOMRect, DOMRect];
        return { height: map.height, past: map.bottom - paper.bottom };
      });
    expect(drawing.height).toBeGreaterThan(0);
    expect(drawing.past).toBeLessThanOrEqual(0);
    drafts.push(slide);
  }
  const first = itemAt(drafts, 0, "First draft"),
    last = itemAt(drafts, 1, "Second draft");
  expect(first.slide_id).not.toBe(last.slide_id);
  const ids = drafts.flatMap((slide) =>
    slideBlocks(slide).map((b) => b.block_id),
  );
  expect(new Set(ids).size).toBe(ids.length);
  expect(withoutAllocatedIds(first)).toEqual(withoutAllocatedIds(last));
});

test("All shared story decks draw with current sources and every presentation step matches its PDF page", async ({
  testActorPage: page,
  corpus,
}, testInfo) => {
  test.setTimeout(420_000);
  const { story } = expectations(corpus);
  const seed = await seedIncident(page, corpus, "story", {
    all: true,
    decks: Object.keys(story.decks),
  });
  await testInfo.attach("story-seed-ms", { body: String(seed.durationMs) });
  await openIncidentFromLanding(page, seed.incidentId);
  await openReportBuilder(page);
  let pages = 0,
    slides = 0;
  for (const [name, steps] of Object.entries(story.decks)) {
    const { doc } = template(corpus, "story", name);
    const id = seed.deck(name);
    await openDeck(page, id);
    for (const slide of doc.slides) {
      await selectSlide(page, slide.slide_id);
      const canvas = slideOnCanvas(page);
      await expect(canvas.locator(".title")).toHaveText(slide.title);
      await expect(canvas).toHaveAttribute("data-slide-state", "drawn");
      await expect(canvas.locator(".withheld")).toHaveCount(0);
      await expect(canvas.locator(".diagram svg.drawing")).toHaveCount(
        slideBlocks(slide).filter((b) => b.diagram).length,
      );
      slides++;
    }
    const frames = await present(page, doc, steps, {
      storyFocus: story.selected_box,
    });
    pages += frames.length;
    for (const mode of ["steps", "slides"] as const) {
      const expected =
        mode === "steps" ? frames : frames.filter((frame) => frame.last);
      if (mode === "slides") expect(expected).toHaveLength(doc.slides.length);
      const pdf = await printDeck(
        page,
        testInfo,
        seed.incidentId,
        id,
        mode,
        expected.length,
      );
      expect(pdfPageTexts(pdf).map(compact), name).toEqual(
        expected.map((frame) => frame.text),
      );
      await checkPdfAlignment(testInfo, name, mode, pdf, expected);
      if (name === "key-step") {
        const alert = embeddedImage(
          await pdfRGBImages(pdf),
          story.endpoint.size,
        );
        for (const cover of story.endpoint.covers)
          expect(isBlack(alert, cover)).toBe(true);
      }
    }
    for (const slide of doc.slides)
      await expect(
        page.getByTestId(reportBuilderSlideTestId(slide.slide_id, "changed")),
      ).toHaveCount(0);
    await expect(
      page.getByRole("button", { name: "Retry record checks" }),
    ).toHaveCount(0);
    await control(page, "back").click();
  }
  expect([slides, pages]).toEqual([story.slides, story.steps]);
  // An absent marker has meaning only if the field really participates in
  // the opening check. Change the bound synopsis and observe the offer.
  const event = seed.rows.get("5");
  assert(event);
  await patchRecord(page, event.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: event.row_version,
    client_txn_id: uniqueTxn("story-change"),
    changes: [
      {
        field_key: "timeline.activity_synopsis_text",
        value: "Updated activity",
      },
    ],
  });
  await openDeck(page, seed.deck("key-step"));
  await expect(
    page.getByTestId(reportBuilderBlockTestId("b_key", "changed")),
  ).toBeVisible();
});

// A deck icon is drawn as a glyph on the icon grid, in strokes of the box's
// line color and no fill.
async function expectDeckIcons(slide: Locator, count: number) {
  const glyphs = slide.locator('.diagram svg.drawing svg[viewBox="0 0 24 24"]');
  await expect(glyphs).toHaveCount(count);
  for (const glyph of await glyphs.all()) {
    await expect(glyph).toBeVisible();
    const strokes = await glyph
      .locator("path, rect, circle, line, ellipse, polyline, polygon")
      .evaluateAll((shapes) =>
        shapes.map((shape) => [
          shape.getAttribute("stroke"),
          shape.getAttribute("fill"),
        ]),
      );
    expect(strokes.length).toBeGreaterThan(0);
    for (const [stroke, fill] of strokes) {
      expect(["#52525b", "#b3261e"]).toContain(stroke);
      expect(fill).toBe("none");
    }
  }
}

// Report Composition RC-FIX-125 to RC-FIX-127, by RC-FIX-101's measure: a
// bar and line chart, a pie chart, a quadrant chart, a Sankey, a fishbone and
// a flowchart whose boxes name icons of the deck icon list, arranged for the
// analyst and placed by hand, draw in the builder and in Present, and each PDF page
// matches what Present drew within 1 px.
test("A bar and line chart, a pie chart, a quadrant chart, a Sankey, a fishbone and flowcharts with deck icons draw in the builder and in Present, and each PDF page matches its slide within 1 px", async ({
  testActorPage: page,
  corpus,
}, testInfo) => {
  test.setTimeout(300_000);
  const { incidentId } = await seedIncident(page, corpus, "story", {});
  const iconMap = [
    "flowchart LR",
    '  ATT@{ icon: "deck:attacker", label: "Attacker" } -->|1 phish| WS[WS-207]@{ icon: "deck:workstation" }',
    '  WS -->|2 token| DC@{ icon: "deck:server", label: "DC-01", form: "square" }',
    "  DC --> DB[(Customer DB)]",
    "  subgraph tenant[Tenant]",
    '    M@{ icon: "deck:mail", label: "Mail", pos: "t", h: 64 }',
    '    K[Key vault]:::red@{ icon: "deck:key" }',
    "  end",
    "  DC --> M",
    "  M --> K",
    "  classDef red fill:#ffd9d4,stroke:#b3261e,stroke-width:2px,color:#18181b",
  ].join("\n");
  const iconLabels = [
    "Attacker",
    "WS-207",
    "DC-01",
    "Customer DB",
    "Key vault",
  ];
  const charts: readonly {
    readonly slide: string;
    readonly title: string;
    readonly mermaid: string;
    readonly labels: readonly string[];
    /** The boxes placed by hand; none leaves all to the slide kit's layout. */
    readonly positions?: { box: string; x: number; y: number }[];
    /** How many deck icons the drawing holds; none when absent. */
    readonly icons?: number;
  }[] = [
    {
      slide: "s_bars",
      title: "Sign-in failures peaked on 5 November",
      mermaid:
        'xychart\n  title "Failures and lockouts"\n  x-axis "Day" ["3 Nov", "4 Nov", "5 Nov", "6 Nov"]\n  y-axis "Count" 0 --> 500\n  bar "Failed" [42, 61, 480, 310]\n  line "Locked out" [2, 5, 120, 80]',
      labels: ["Failures and lockouts", "5 Nov", "Failed", "Locked out"],
    },
    {
      slide: "s_pie",
      title: "Most alerts came from two sources",
      mermaid:
        'pie showData\n  title Alerts by source\n  "EDR" : 31\n  "Mail gateway" : 22\n  "Proxy" : 14\n  "Firewall" : 9',
      labels: ["Alerts by source", "Mail gateway [22]", "41%", "12%"],
    },
    {
      slide: "s_quadrant",
      title: "Two findings need work now",
      mermaid:
        "quadrantChart\n  title Findings by effort and risk\n  x-axis Low effort --> High effort\n  y-axis Low risk --> High risk\n  quadrant-1 Plan\n  quadrant-2 Fix now\n  quadrant-3 Accept\n  quadrant-4 Watch\n  VPN without MFA: [0.2, 0.9]\n  Flat network: [0.85, 0.8]\n  Weak log retention: [0.35, 0.3]",
      labels: ["Findings by effort and risk", "Fix now", "VPN without MFA"],
    },
    {
      slide: "s_sankey",
      title: "Most data left through one staging host",
      mermaid:
        "sankey\n\nWS-014,FS-02,12\nWS-014,DC-01,3\nWS-020,FS-02,7\nFS-02,Staging,18\nDC-01,Staging,2\nStaging,203.0.113.7,14\nStaging,198.51.100.9,6",
      labels: ["WS-020 (7)", "Staging (20)", "203.0.113.7 (14)"],
    },
    {
      slide: "s_fishbone",
      title: "Two kinds of cause let data leave",
      mermaid:
        "ishikawa\n  Data left the network\n    People\n      Shared admin password\n    Technology\n      Flat network\n        Vendor exception\n      No DLP",
      labels: ["People", "Technology", "No DLP"],
    },
    {
      slide: "s_icons",
      title: "The attacker reached the key vault in four moves",
      mermaid: iconMap,
      labels: iconLabels,
      icons: 5,
    },
    {
      slide: "s_placed",
      title: "The same map with every box placed by hand",
      mermaid: iconMap,
      labels: iconLabels,
      // A deck holds its hand placements in the order of their boxes'
      // names.
      positions: [
        { box: "ATT", x: 80, y: 120 },
        { box: "DB", x: 480, y: 300 },
        { box: "DC", x: 480, y: 120 },
        { box: "K", x: 700, y: 280 },
        { box: "M", x: 700, y: 100 },
        { box: "WS", x: 280, y: 120 },
      ],
      icons: 5,
    },
  ];
  const document: DeckDocument = {
    schema_id: deckSchemaId,
    slides: charts.map((chart) =>
      oneRowSlide(chart.slide, chart.title, [
        {
          width: 12,
          blocks: [
            diagramBlock(
              `b${chart.slide.slice(1)}`,
              chart.mermaid,
              chart.positions,
            ),
          ],
        },
      ]),
    ),
  };
  const deck = await seedDeck(page, incidentId, { title: "Charts", document });
  await enter(page, incidentId, deck);
  for (const chart of charts) {
    await selectSlide(page, chart.slide);
    const canvas = slideOnCanvas(page);
    await expect(canvas.locator(".title")).toHaveText(chart.title);
    await expect(canvas).toHaveAttribute("data-slide-state", "drawn");
    await expect(canvas.locator(".diagram svg.drawing")).toHaveCount(1);
    for (const label of chart.labels)
      await expect(
        canvas.getByText(label, { exact: true }).first(),
      ).toBeVisible();
    await expectDeckIcons(canvas, chart.icons ?? 0);
  }
  // Present draws the same glyphs, and its picture of each slide is what the
  // PDF page is compared with below.
  const frames = await present(
    page,
    document,
    charts.map(() => 1),
    {
      pictures: true,
      each: (frame, slideId) =>
        expectDeckIcons(
          frame,
          charts.find((chart) => chart.slide === slideId)?.icons ?? 0,
        ),
    },
  );
  const pdf = await printDeck(
    page,
    testInfo,
    incidentId,
    deck,
    "slides",
    charts.length,
  );
  const printed = pdfPageTexts(pdf).map(compact);
  for (const [index, chart] of charts.entries())
    for (const label of chart.labels)
      expect(printed[index], label).toContain(compact(label));
  await checkPdfAlignment(testInfo, "charts", "slides", pdf, frames);
});

// Report Composition REQ-RC-100 and REQ-RC-103, by RC-FIX-101's measure: a
// slide of symbols, arrows, emoji and a character no deck font holds, in
// text of every style and in a diagram, is drawn from the deck's own font
// files in the builder and in Present, never from a font of the machine the
// browser runs on, and its PDF page is set in the same fonts and matches
// what Present drew within 1 px.
test("Symbols, arrows, emoji and a character no deck font holds draw from the deck's own font files in the builder and in Present, in text and in a diagram, and the PDF page is set in those fonts and matches its slide within 1 px", async ({
  testActorPage: page,
  corpus,
}, testInfo) => {
  test.setTimeout(300_000);
  const { incidentId } = await seedIncident(page, corpus, "story", {});
  const content = symbolsDeck();
  const deck = await seedDeck(page, incidentId, {
    title: "Symbols",
    document: content,
  });
  // The deck's eleven font files in the web build, and every request for
  // one from here on, by the frame that made it.
  const deckFontFiles = [
    "adobe-notdef/AND-Regular.otf",
    "liberation/LiberationMono-Bold.ttf",
    "liberation/LiberationMono-Regular.ttf",
    "liberation/LiberationSans-Bold.ttf",
    "liberation/LiberationSans-BoldItalic.ttf",
    "liberation/LiberationSans-Italic.ttf",
    "liberation/LiberationSans-Regular.ttf",
    "noto-emoji/NotoEmoji-wght.ttf",
    "noto-sans-math/NotoSansMath-Regular.ttf",
    "noto-sans-symbols-2/NotoSansSymbols2-Regular.ttf",
    "noto-sans-symbols/NotoSansSymbols-Regular.ttf",
  ];
  const fontRequests: { file: string; byPage: boolean }[] = [];
  page.on("request", (request) => {
    const file = /\/assets\/fonts\/(.+\.(?:ttf|otf))$/.exec(
      new URL(request.url()).pathname,
    )?.[1];
    if (file)
      fontRequests.push({ file, byPage: request.frame() === page.mainFrame() });
  });
  await enter(page, incidentId, deck);
  await selectSlide(page, "s_symbols");
  const canvas = slideOnCanvas(page);
  await expect(canvas).toHaveAttribute("data-slide-state", "drawn");
  await expect(canvas.locator(".diagram svg.drawing")).toHaveCount(1);

  const beyond = {
    "NotoSansSymbols2-Regular": 1,
    "NotoSansMath-Regular": 1,
    "NotoSansSymbols-Regular": 1,
    "NotoEmoji-Regular": 2,
  };
  // What each drawing of the slide must show, in the builder and in Present.
  const expectDeckFonts = async (slide: Locator) => {
    const texts = await drawnTexts(page, slide);
    expect(
      texts.filter((text) => text.machineFonts.length > 0),
      "text drawn from a font of the machine",
    ).toEqual([]);
    const of = (element: string, text: string) =>
      texts
        .filter((entry) => entry.element === element && entry.text === text)
        .map((entry) => entry.fonts);
    // The same four files draw the symbols in every style of text.
    expect(of("span", symbols)).toEqual([{ ...beyond, LiberationSans: 4 }]);
    expect(of("strong", symbols)).toEqual([
      { ...beyond, "LiberationSans-Bold": 4 },
    ]);
    expect(of("em", symbols)).toEqual([
      { ...beyond, "LiberationSans-Italic": 4 },
    ]);
    expect(of("code", symbols)).toEqual([{ ...beyond, LiberationMono: 4 }]);
    // No file holds the two characters: each is the box of the last file.
    expect(of("span", "\u6f22 \u0633")).toEqual([
      { "AND-Regular": 2, LiberationSans: 1 },
    ]);
    // The selector is stored and not drawn: both lines are the same glyphs.
    expect(of("span", "\u26a0 next")).toEqual([
      { "NotoSansSymbols2-Regular": 1, LiberationSans: 5 },
      { "NotoSansSymbols2-Regular": 1, LiberationSans: 5 },
    ]);
    // The diagram's labels: two signs, an arrow, an information sign and a
    // box, and Liberation Sans for every letter.
    const labels = glyphsByFont(texts.filter((text) => text.diagram));
    expect(labels).toMatchObject({
      "NotoSansSymbols2-Regular": 2,
      "NotoSansMath-Regular": 1,
      "NotoEmoji-Regular": 1,
      "AND-Regular": 1,
    });
    expect(Object.keys(labels).sort()).toEqual([
      "AND-Regular",
      "LiberationSans",
      "NotoEmoji-Regular",
      "NotoSansMath-Regular",
      "NotoSansSymbols2-Regular",
    ]);
    for (const text of texts)
      expect(text.text).not.toMatch(/\p{Variation_Selector}/u);
  };
  await expectDeckFonts(canvas);

  // The frame that measured the diagram holds the sans family's nine files as
  // 24 faces, made from the bytes the page sent it: its document holds its
  // one script and no font. It gives the labels the widths the page gives
  // them.
  const frame = page
    .frames()
    .find(
      (candidate) =>
        !candidate.isDetached() &&
        candidate.url().endsWith("/assets/report-builder/diagram-frame.html"),
    );
  assert(frame, "The diagram frame is not open");
  const measured = "\u26a0 Alert \u2713 \u2139 seen \u6f22 \u21d2 Note";
  const widthOf = (text: string) => {
    const context = document.createElement("canvas").getContext("2d");
    if (!context) throw new Error("no canvas");
    context.font = '16px "Liberation Sans"';
    return context.measureText(text).width;
  };
  expect(
    await frame.evaluate(() => ({
      faces: [...document.fonts].map((face) => face.status),
      scripts: document.scripts.length,
      styles: document.querySelectorAll("style, link").length,
    })),
  ).toEqual({
    faces: Array.from({ length: 24 }, () => "loaded"),
    scripts: 1,
    styles: 0,
  });
  const inFrame = await frame.evaluate(widthOf, measured);
  expect(inFrame).toBeGreaterThan(0);
  expect(inFrame).toBe(await page.evaluate(widthOf, measured));

  // A frame draws nothing without the deck's fonts. A second frame is asked
  // for a diagram before it is sent any file, and is then sent nine files
  // that are no font. It refuses the diagram: it waited for its fonts, and
  // it drew with no font of the machine.
  const unfonted = await page.evaluate(
    async ({ url, files }) => {
      const element = document.createElement("iframe");
      element.setAttribute("sandbox", "allow-scripts");
      element.style.cssText = "position:fixed;width:0;height:0;border:0";
      element.src = url;
      const next = (accept: (data: unknown) => boolean) =>
        new Promise<unknown>((resolve) => {
          const listen = (event: MessageEvent) => {
            if (event.source !== element.contentWindow || !accept(event.data))
              return;
            removeEventListener("message", listen);
            resolve(event.data);
          };
          addEventListener("message", listen);
        });
      const ready = next((data) => data === "cartulary.diagram_frame.ready");
      document.body.append(element);
      await ready;
      const answer = next(
        (data) => (data as { request?: unknown } | null)?.request === 1,
      );
      element.contentWindow?.postMessage(
        {
          request: 1,
          blockID: "b_unfonted",
          body: {
            mermaid: "flowchart LR\n  Mailbox --> Workstation",
            positions: [],
            reveals: [],
            dimmed_boxes: [],
          },
        },
        "*",
      );
      element.contentWindow?.postMessage(
        {
          fonts: Object.fromEntries(
            files.map((file) => [file, new ArrayBuffer(16)]),
          ),
        },
        "*",
      );
      const answered = await answer;
      element.remove();
      return answered;
    },
    {
      url: "/assets/report-builder/diagram-frame.html",
      files: deckFontFiles.filter((file) => !file.includes("Mono")),
    },
  );
  expect(unfonted).toEqual({
    request: 1,
    result: {
      ok: false,
      fault: { reason: "diagram_conversion_refused", construct: null },
    },
    line: null,
  });

  const frames = await present(page, content, [1], {
    pictures: true,
    each: (slide) => expectDeckFonts(slide),
  });
  const pdf = await printDeck(page, testInfo, incidentId, deck, "slides", 1);
  // The page is set in the runtime's copies of the same files and no other.
  expect(pdfFontNames(pdf)).toEqual([
    "AND-Regular",
    "LiberationMono",
    "LiberationSans",
    "LiberationSans-Bold",
    "LiberationSans-Italic",
    "NotoEmoji-Regular",
    "NotoSansMath-Regular",
    "NotoSansSymbols-Regular",
    "NotoSansSymbols2-Regular",
  ]);
  await checkPdfAlignment(testInfo, "symbols", "slides", pdf, frames);

  // The page read each of the deck's eleven font files once, for its own
  // faces and for the frame's, and no frame asked for one.
  expect(
    fontRequests
      .map(({ file, byPage }) => `${byPage ? "page" : "frame"} ${file}`)
      .sort(),
  ).toEqual(deckFontFiles.map((file) => `page ${file}`));
});

// Report Composition REQ-RC-100a and RC-FIX-130, by RC-FIX-101's measure: a
// code block in each language a block may name, and one that names none,
// saves, draws its tokens in the slide kit's inks in the builder and in
// Present, and prints: the PDF holds the inks, and each page matches what
// Present drew within 1 px. The Language menu shows the language of the block
// that holds the caret, and a language chosen there is saved with it.
test("A code block in each language draws its tokens in the slide kit's inks in the builder and in Present, the PDF prints the inks and each page matches its slide within 1 px, and a language chosen in the Language menu colors the block as it is typed and is saved", async ({
  testActorPage: page,
  corpus,
}, testInfo) => {
  test.setTimeout(300_000);
  const { incidentId } = await seedIncident(page, corpus, "story", {});
  const content = codeDeck();
  const deck = await seedDeck(page, incidentId, {
    title: "Colored code",
    document: content,
  });
  // The server keeps each block's language as it was sent.
  expect((await readDeck(page, incidentId, deck)).document).toEqual(content);

  const rgb = (colour: string) =>
    `rgb(${[1, 3, 5].map((at) => Number.parseInt(colour.slice(at, at + 2), 16)).join(", ")})`;
  // A block as the slide kit draws it: its characters on the code fill, and
  // each token in a span of its kind's class and ink.
  const drawing = (sample: Pick<CodeSample, "text" | "tokens">) => ({
    text: sample.text,
    fill: rgb(codeFill),
    tokens: sample.tokens.map(([kind, text]) => ({
      element: "span",
      kind: `t-${kind}`,
      text,
      ink: rgb(codeInk[kind]),
    })),
  });
  const drawnCode = (slide: Locator) =>
    slide.locator("pre").evaluateAll((blocks) =>
      blocks.map((block) => ({
        text: block.textContent ?? "",
        fill: getComputedStyle(block).backgroundColor,
        tokens: [...block.children].map((token) => ({
          element: token.localName,
          kind: token.className,
          text: token.textContent ?? "",
          ink: getComputedStyle(token).color,
        })),
      })),
    );
  const samplesOf = (slideId: string) => {
    const slide = codeSlides.find((each) => each.slideId === slideId);
    assert(slide, `No code samples for ${slideId}`);
    return slide.samples;
  };

  await enter(page, incidentId, deck);
  const canvas = slideOnCanvas(page);
  for (const { slideId, samples } of codeSlides) {
    await selectSlide(page, slideId);
    await expect.poll(() => drawnCode(canvas)).toEqual(samples.map(drawing));
    await expect(canvas).toHaveAttribute("data-slide-state", "drawn");
  }

  const frames = await present(page, content, [1, 1], {
    pictures: true,
    each: async (slide, slideId) => {
      expect(await drawnCode(slide)).toEqual(samplesOf(slideId).map(drawing));
    },
  });
  const pdf = await printDeck(page, testInfo, incidentId, deck, "slides", 2);
  // The pages hold every character of the code, filled with the inks.
  const printed = pdfPageTexts(pdf).map(compact);
  for (const [index, { samples }] of codeSlides.entries())
    for (const sample of samples)
      expect(printed[index], sample.label).toContain(compact(sample.text));
  const fills = pdfFillColours(pdf);
  for (const kind of tokenKinds)
    expect(fills, `the ${kind} ink`).toContain(codeInk[kind]);
  expect(fills, "the code fill").toContain(codeFill);
  await checkPdfAlignment(testInfo, "code", "slides", pdf, frames);

  // The menu checks the language of the block that holds the caret, or No
  // language for a block that names none.
  await selectSlide(page, "s_records");
  const menu = textTool(page, "text-language");
  const language = async () => {
    await menu.click();
    const checked = page.getByRole("menuitemradio", { checked: true });
    await expect(checked).toHaveCount(1);
    return checked;
  };
  await openText(page, "b_sql");
  await expect(await language()).toHaveText("SQL");
  await page.keyboard.press("Escape");
  await expect(textEditor(page)).toHaveCount(1);
  await page.keyboard.press("Escape");
  await leaveText(page);
  await openText(page, "b_plain");
  await expect(await language()).toHaveText("No language");
  // A language chosen there colors the text in the editor as it is typed,
  // with the inks the slide then draws, and is saved with the block.
  await page.getByRole("menuitemradio", { name: "JSON", exact: true }).click();
  await expect(textEditor(page)).toBeFocused();
  const typed = '{"seen": 3}';
  const old = itemAt(samplesOf("s_records"), 3, "Sample").text;
  for (let left = [...old].length; left > 0; left -= 1)
    await page.keyboard.press("Backspace");
  await page.keyboard.type(typed);
  const colored = drawing({
    text: typed,
    tokens: [
      ["variable", '"seen"'],
      ["constant", "3"],
    ],
  });
  await expect
    .poll(async () => (await drawnCode(textEditor(page))).at(-1))
    .toEqual(colored);
  await leaveText(page);
  await expect
    .poll(async () => (await drawnCode(canvas)).at(-1))
    .toEqual(colored);
  await expectSaveState(page, "saved", 30_000);
  const saved = (await readDeck(page, incidentId, deck)).document;
  const block = slideBlocks(itemAt(saved.slides, 1, "Slide")).find(
    (each) => each.block_id === "b_plain",
  );
  expect(block?.text?.content).toEqual([
    { kind: "paragraph", lines: [[{ kind: "plain", text: "No language" }]] },
    { kind: "code", text: typed, language: "json" },
  ]);
});

// Report Composition RC-FIX-133, REQ-RC-100b: the largest table a deck may
// hold, and a table in each text size with columns as unlike as they may be,
// whose cells hold each thing a cell may hold.
test("A table of 40 rows and 12 columns and one in each text size, with every kind of cell in columns of 1, 30 and 100 parts, draw in the builder and in Present with nothing outside a cell, and each PDF page matches its slide within 1 px", async ({
  testActorPage: page,
  corpus,
}, testInfo) => {
  test.setTimeout(300_000);
  const { incidentId } = await seedIncident(page, corpus, "story", {});
  const content = tableDeck();
  const deck = await seedDeck(page, incidentId, {
    title: "Tables",
    document: content,
  });
  expect((await readDeck(page, incidentId, deck)).document).toEqual(content);

  // Each column has its part of the table, whatever its cells hold.
  const all = partWidths.reduce<number>((total, width) => total + width, 0);
  const expectColumns = async (slide: Locator, slideId: string) => {
    const [parts = []] = await columnParts(slide);
    const expected =
      slideId === "s_largest"
        ? parts.map(() => 1 / 12)
        : partWidths.map((width) => width / all);
    expect(parts, slideId).toHaveLength(slideId === "s_largest" ? 12 : 3);
    for (const [column, part] of parts.entries())
      expect(
        Math.abs(part - itemAt(expected, column, "Column")) * 1280,
        `${slideId} column ${column + 1}`,
      ).toBeLessThanOrEqual(1);
  };

  await enter(page, incidentId, deck);
  const canvas = slideOnCanvas(page);
  for (const { slide_id: slideId } of content.slides) {
    await selectSlide(page, slideId);
    await expect(canvas).toHaveAttribute("data-slide-state", "drawn");
    await expectColumns(canvas, slideId);
  }
  // The slide's body cuts a table that is higher at the smallest text.
  let rows = 0;
  const frames = await present(page, content, [1, 1, 1, 1], {
    pictures: true,
    each: async (slide, slideId) => {
      await expectColumns(slide, slideId);
      if (slideId === "s_largest") rows = await rowsOnSlide(slide);
      expect(await pixelsOutsideCells(slide), slideId).toBe(0);
    },
  });
  const pdf = await printDeck(page, testInfo, incidentId, deck, "slides", 4);
  const printed = pdfPageTexts(pdf).map(compact);
  expect(rows).toBeGreaterThanOrEqual(30);
  for (let row = 1; row <= rows; row += 1)
    for (let column = 1; column <= 12; column += 1)
      expect(printed[0]).toContain(cellOf(row, column));
  for (const page of printed.slice(1))
    for (const words of ["Plain,bold,italicandwhoami/all", unbroken])
      expect(page).toContain(words);
  await checkPdfAlignment(testInfo, "tables", "slides", pdf, frames);
});

test("Copy slide and dim the rest preserves the original story map and dims every unselected part", async ({
  testActorPage: page,
  corpus,
}) => {
  test.setTimeout(180_000);
  const seed = await seedIncident(page, corpus, "story", {
    decks: ["full-map"],
  });
  const id = seed.deck("full-map");
  await enter(page, seed.incidentId, id);
  const { story } = expectations(corpus);
  const steps = story.decks["full-map"]?.[0];
  assert(steps);
  await copyAndDim(page, seed.incidentId, id, {
    selected: story.selected_box,
    steps,
  });
});

test("A malformed seventh diagram names its slide and hostile text stays inert in the builder, Present and PDF", async ({
  testActorPage: page,
  corpus,
}, testInfo) => {
  test.setTimeout(300_000);
  const { cases } = expectations(corpus);
  const { incidentId } = await seedIncident(page, corpus, "story", {});
  const broken = readDeckFile(corpus, "cases/broken-slide-7.v3.json");
  const bad = await seedDeck(page, incidentId, {
    title: "Diagram review",
    document: broken,
  });
  const literal = readDeckFile(corpus, "cases/hostile-text.v3.json");
  const text = await seedDeck(page, incidentId, {
    title: "Text review",
    document: literal,
  });
  await enter(page, incidentId, bad);
  for (const slide of broken.slides) {
    await selectSlide(page, slide.slide_id);
    const canvas = slideOnCanvas(page);
    await expect(canvas.locator(".title")).toHaveText(slide.title);
    await expect(canvas).toHaveAttribute("data-slide-state", "drawn");
  }
  await expect(page.getByText(/does not parse\./).first()).toBeVisible();
  const end = broken.slides.at(-1);
  assert(end);
  await failedExport(
    page,
    incidentId,
    bad,
    cases.broken,
    `Slide ${cases.broken.slide_number}, “${end.title}”: The diagram does not parse.`,
  );
  await control(page, "back").click();
  const requests: string[] = [];
  const route = await installOwnedRoute(
    page,
    (url) => url.hostname === new URL(cases.probe).hostname,
    async (r) => {
      requests.push(r.request().url());
      await r.abort();
    },
  );
  try {
    await openDeck(page, text);
    const check = async (view: ReturnType<typeof slideOnCanvas>) => {
      await expect(view).toHaveAttribute("data-slide-state", "drawn");
      const block = view.locator(".block.text");
      for (const line of cases.hostile) await expect(block).toContainText(line);
      await expect(
        block.locator("img,a,script,iframe,svg,button,v-click,[href],[src]"),
      ).toHaveCount(0);
    };
    await check(slideOnCanvas(page));
    await control(page, "present").click();
    await check(control(page, "presenting").locator("[data-slide-state]"));
    await page.keyboard.press("Escape");
    const pdf = await printDeck(
      page,
      testInfo,
      incidentId,
      text,
      "slides",
      literal.slides.length,
    );
    const printed = compact(pdfPageTexts(pdf).join(""));
    for (const line of cases.hostile) expect(printed).toContain(compact(line));
    expect(pdf.toString("latin1")).not.toMatch(
      /\/Subtype\s*\/Link\b|\/URI\b|\/JavaScript\b/,
    );
    expect(requests).toEqual([]);
  } finally {
    await route.dispose();
  }
});

test("Viewers can present and download while only editors manage past exports after retirement", async ({
  testActorPage: owner,
  corpus,
  browserScope,
  sessionTracker,
}, testInfo) => {
  test.setTimeout(360_000);
  const seed = await seedIncident(owner, corpus, "identity", {
    decks: ["walkthrough"],
  });
  const { incidentId } = seed;
  const id = seed.deck("walkthrough");
  const { walkthrough: w } = expectations(corpus);
  const active = await seedDeck(owner, incidentId, {
    title: "Still active",
    document: readDeckFile(corpus, "cases/hostile-text.v3.json"),
  });
  const login = async (role: "editor" | "viewer") => {
    const email = uniqueEmail("briefing-" + role),
      password = "BriefingFixture!234";
    const user = await createIncidentMemberUser(owner, incidentId, {
      email,
      display_name: "Briefing " + role,
      initial_password: password,
      role,
      is_deployment_admin: false,
      mfa_required: false,
    });
    return openIncidentAsTrackedUser(browserScope, sessionTracker, {
      createdBy: "Report builder retention",
      email,
      incidentId,
      password,
      purpose: "Review as " + role,
      userId: user.user_id,
    });
  };
  const editor = await login("editor");
  let viewer: Page | undefined;
  try {
    await openReportBuilder(editor);
    await openDeck(editor, id);
    const pdf = await printDeck(
      editor,
      testInfo,
      incidentId,
      id,
      "slides",
      w.pages.slides,
    );
    const entry = itemAt(
      await listDeckExports(editor, incidentId, id),
      0,
      "Retained export",
    );
    const exportId = entry.export_id;
    const remove = reportBuilderExportTestId(exportId, "delete");
    const denied = async (page: Page, retired: boolean) => {
      const pathParameters = { incident_id: incidentId, composition_id: id };
      const common = {
        headers: await csrfHeaders(page),
        request: atJsonOrigin(page.request, apiBase),
        pathParameters,
      };
      const version = (await readDeck(page, incidentId, id)).draft_version;
      const save = await publicHttpOperation({
        ...common,
        operationID: "updateReportCompositionDraft",
        body: {
          base_draft_version: version,
          client_txn_id: uniqueTxn("retired-save"),
          title: "Blocked",
        },
      });
      const start = await publicHttpOperation({
        ...common,
        operationID: "startReportCompositionExport",
        body: {
          base_draft_version: version,
          client_txn_id: uniqueTxn("retired-export"),
          pages: "slides",
        },
      });
      for (const result of [save, start]) {
        expect(result.status).toBe(retired ? 409 : 403);
        if (retired)
          expect(result.payload).toMatchObject({
            error: { details: { code: "composition_resource_retired" } },
          });
      }
    };
    const readOnly = async (page: Page, canDelete: boolean) => {
      await openDeck(page, id);
      for (const key of [
        "export",
        "undo",
        "redo",
        "slide-add",
        "block-open",
      ] as const)
        await expect(control(page, key)).toHaveCount(0);
      await control(page, "present").click();
      await expect(
        control(page, "presenting").locator("[data-slide-state]"),
      ).toHaveAttribute("data-slide-state", "drawn");
      await page.keyboard.press("Escape");
      await control(page, "past-exports").click();
      const panel = control(page, "export-panel");
      await expect(control(page, "export-start")).toHaveCount(0);
      expect(
        digest(await downloadExport(page, panel, exportId, testInfo)),
      ).toBe(digest(pdf));
      await expect(page.getByTestId(remove)).toHaveCount(canDelete ? 1 : 0);
    };
    viewer = await login("viewer");
    await openReportBuilder(viewer);
    await expect(control(viewer, "deck-create")).toHaveCount(0);
    await readOnly(viewer, false);
    await denied(viewer, false);
    await control(viewer, "drawer-close").click();
    await control(viewer, "back").click();
    await control(editor, "back").click();
    await editor.getByTestId(reportBuilderDeckTestId(id, "retire")).click();
    await control(editor, "deck-retire-confirm").click();
    for (const page of [editor, viewer]) {
      const row = page.getByTestId(reportBuilderDeckTestId(id));
      await expect(row).toContainText("Retired", { timeout: 30_000 });
      const first = page.getByTestId(reportBuilderDeckTestId(active));
      await expect(first).toBeVisible();
      await expect(first.or(row).first()).toHaveAttribute(
        "data-testid",
        reportBuilderDeckTestId(active),
      );
      for (const action of ["rename", "retire", "copy"] as const)
        await expect(
          page.getByTestId(reportBuilderDeckTestId(id, action)),
        ).toHaveCount(0);
    }
    await readOnly(viewer, false);
    const refusal = await publicHttpOperation({
      operationID: "deleteReportCompositionExport",
      request: atJsonOrigin(viewer.request, apiBase),
      headers: await csrfHeaders(viewer),
      pathParameters: {
        incident_id: incidentId,
        composition_id: id,
        export_id: exportId,
      },
      body: { client_txn_id: uniqueTxn("viewer-delete") },
    });
    expect(refusal.status).toBe(403);
    await readOnly(editor, true);
    await denied(editor, true);
    await editor.getByTestId(remove).click();
    await editor.getByRole("button", { name: "Delete", exact: true }).click();
    await expect
      .poll(() => listDeckExports(editor, incidentId, id))
      .toEqual([]);
    await expect(editor.getByTestId(remove)).toHaveCount(0);
    await expect(
      viewer.getByTestId(reportBuilderExportTestId(exportId, "download")),
    ).toHaveCount(0, { timeout: 30_000 });
  } finally {
    if (viewer) await browserScope.closeContext(viewer.context());
    await browserScope.closeContext(editor.context());
  }
});
