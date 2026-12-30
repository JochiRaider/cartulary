import { createHash } from "node:crypto";
import { buildHTTPOperationPath } from "@cartulary/protocol-ts/http";
import {
  reportBuilderBlockTestId,
  reportBuilderColumnTestId,
  reportBuilderDrawingPartTestId,
  reportBuilderEvidenceTestId,
  reportBuilderExportTestId,
  reportBuilderRecordTestId,
  reportBuilderSlideTestId,
  reportBuilderTestId,
  saveStateTestId,
  surfaceTabTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import {
  hostsViewSchemaId,
  identitiesViewSchemaId,
  notesViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Frame, Page, Request } from "@playwright/test";
import { expect, test } from "./fixtures";
import {
  IncidentDirectory,
  openIncidentAsTrackedUser,
  openIncidentFromLanding,
} from "./pages/incidentDirectory";
import { withPresentation } from "./support/accessibility/presentation";
import { expectLocatorContrast } from "./support/accessibility/records";
import { csrfHeaders } from "./support/auth/browserSession";
import { linkEvidenceToTimeline } from "./support/evidence/browser";
import { createIncident } from "./support/incidents/fixtures";
import { createIncidentMemberUser } from "./support/incidents/memberships";
import {
  addColumnAfter,
  addDiagramBlock,
  addSlide,
  addTextBlock,
  chooseColumn,
  createDeck,
  cropScreenshot,
  downloadExport,
  drawnPixelsOf,
  editTextBlock,
  expectDiagramDrawn,
  expectSaveState,
  exportPdf,
  insertScreenshot,
  openBlockControls,
  openDeck,
  openExportInNewTab,
  openReportBuilder,
  saveState,
  selectSlide,
  setSlideTitle,
  slideEntry,
  slideOnCanvas,
  typeMermaid,
} from "./support/reportBuilder/builder";
import {
  bold,
  type Deck,
  deckSavePath,
  deckSchemaId,
  diagramBlock,
  imageBlock,
  itemAt,
  listDeckExports,
  oneRowSlide,
  paragraph,
  plain,
  readDeck,
  seedDeck,
  slideBlocks,
  textBlock,
} from "./support/reportBuilder/decks";
import {
  pdfHeader,
  pdfPageCount,
  pdfPageTexts,
  pixelsOfColour,
} from "./support/reportBuilder/pdf";
import { pdfRGBImages } from "./support/reportBuilder/pdfImages";
import {
  firstBandColour,
  screenshotPNG,
  secretColour,
  uploadScreenshot,
} from "./support/reportBuilder/screenshots";
import { apiBase, webBase } from "./support/runtime/configuration";
import {
  uniqueEmail,
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { expectConsoleErrors } from "./support/runtime/runtimeErrors";
import { publicHttpOperation } from "./support/transport/publicHttpOperationClient";
import { atJsonOrigin } from "./support/transport/publicJsonClient";
import {
  holdBrowserRequest,
  installOwnedRoute,
} from "./support/transport/requestInterception";
import { createViewRow, patchRecord } from "./support/workbook/query";

// An export is a Job the installed renderer runs; it outlives the default
// settlement window.
test.use({ jobSettlementTimeout: 180_000 });

const sha256 = (bytes: Uint8Array) =>
  createHash("sha256").update(bytes).digest("hex");

const slideTitles = (deck: Deck) =>
  deck.document.slides.map((slide) => slide.title);

const slideIds = (deck: Deck) =>
  deck.document.slides.map((slide) => slide.slide_id);

/** The content of a text block of the deck. */
const blockContent = (deck: Deck, blockId: string) =>
  deck.document.slides
    .flatMap(slideBlocks)
    .find((block) => block.block_id === blockId)?.text?.content;

// Report builder Phase 6 exit 1 (design §13.2): a deck with diagrams, a
// cropped screenshot and three columns exports one PDF page per slide, which
// opens in a new tab, downloads, and is listed among past exports.
test("an analyst builds a five-slide deck with two diagrams, a cropped screenshot and three columns, exports one PDF page per slide, opens and downloads it, and finds it among past exports", async ({
  testActorPage: page,
}, testInfo) => {
  test.setTimeout(420_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-EXPORT"),
    "Report builder export",
  );
  const screenshot = await uploadScreenshot(page, incidentId, {
    title: "Phishing login page",
    filename: "phishing-login-page.png",
    png: screenshotPNG(160, 90),
  });
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  const deckId = await createDeck(page, incidentId, "Phishing briefing");
  const slideList = page
    .getByTestId(reportBuilderTestId("slide-list"))
    .getByRole("listitem");
  await expect(slideList).toHaveCount(0);
  for (let added = 0; added < 5; added += 1) await addSlide(page);
  await expect(slideList).toHaveCount(5);
  await expectSaveState(page, "saved", 30_000);
  const ids = slideIds(await readDeck(page, incidentId, deckId));
  expect(ids).toHaveLength(5);
  const slide = (number: number) => itemAt(ids, number - 1, "Slide");

  await selectSlide(page, slide(1));
  await setSlideTitle(page, "Phishing briefing");
  await addTextBlock(
    page,
    "The phishing email reached 14 mailboxes\nTwo accounts signed in from it",
    "text-bullets",
  );

  const spread =
    "flowchart LR\n  Mailbox --> Workstation\n  Workstation --> Fileserver\n";
  await selectSlide(page, slide(2));
  await setSlideTitle(page, "How the phish spread");
  await addDiagramBlock(page);
  await openBlockControls(page);
  await typeMermaid(page, spread);
  await expectDiagramDrawn(page, ["Mailbox", "Workstation", "Fileserver"]);

  const exfiltration =
    "flowchart TB\n  Fileserver --> Archive\n  Archive --> Exfiltration\n";
  await selectSlide(page, slide(3));
  await setSlideTitle(page, "What left the network");
  await addDiagramBlock(page);
  await openBlockControls(page);
  await typeMermaid(page, exfiltration);
  await expectDiagramDrawn(page, ["Archive", "Exfiltration"]);

  await selectSlide(page, slide(4));
  await setSlideTitle(page, "The login page");
  await insertScreenshot(page, screenshot);
  await cropScreenshot(page, { x: 20, y: 10, w: 100, h: 60 });

  await selectSlide(page, slide(5));
  await setSlideTitle(page, "Next steps");
  await addColumnAfter(page, slide(5), 1, 1);
  await addColumnAfter(page, slide(5), 1, 2);
  const steps = ["Contain", "Eradicate", "Recover"];
  for (const [index, step] of steps.entries()) {
    await chooseColumn(page, slide(5), 1, index + 1);
    await addTextBlock(page, step);
  }
  await expectSaveState(page, "saved", 30_000);

  // The saved deck holds what was built.
  const saved = await readDeck(page, incidentId, deckId);
  expect(slideTitles(saved)).toEqual([
    "Phishing briefing",
    "How the phish spread",
    "What left the network",
    "The login page",
    "Next steps",
  ]);
  const blocks = saved.document.slides.map(slideBlocks);
  expect(
    blocks.flat().flatMap((block) => block.diagram?.mermaid ?? []),
  ).toEqual([spread, exfiltration]);
  expect(itemAt(blocks, 3, "Slide").map((block) => block.image)).toEqual([
    expect.objectContaining({
      evidence_record_id: screenshot,
      crop: { x: 20, y: 10, w: 100, h: 60 },
    }),
  ]);
  expect(
    itemAt(saved.document.slides, 4, "Slide").rows.map((row) =>
      row.columns.map((column) => ({
        width: column.width,
        text: column.blocks.map((block) => block.text?.content),
      })),
    ),
  ).toEqual([
    [
      { width: 4, text: [[paragraph("Contain")]] },
      { width: 4, text: [[paragraph("Eradicate")]] },
      { width: 4, text: [[paragraph("Recover")]] },
    ],
  ]);

  // Admit the original start on the server, lose its response, then
  // exhaust automatic retries before recovering the exact transaction.
  const requests: (string | null)[] = [];
  const starts = await installOwnedRoute(
    page,
    (url) =>
      url.pathname ===
      "/api/v1/incidents/" +
        incidentId +
        "/report-compositions/" +
        deckId +
        "/exports",
    async (route) => {
      if (route.request().method() !== "POST") return route.fallback();
      requests.push(route.request().postData());
      if (requests.length > 3) return route.fallback();
      if (requests.length === 1) {
        const admitted = await route.fetch();
        expect(admitted.status()).toBe(202);
        await admitted.dispose();
      }
      await route.abort("internetdisconnected");
    },
  );
  const completed = exportPdf(page, "slides");
  const recover = page.getByRole("button", { name: "Recover export" });
  await expect(recover).toBeVisible({ timeout: 30000 });
  await recover.click();
  const result = await completed;
  await starts.dispose();
  expect(requests).toHaveLength(4);
  expect(new Set(requests).size).toBe(1);
  await expect(result).toContainText("Export ready");
  const exports = await listDeckExports(page, incidentId, deckId);
  expect(exports).toHaveLength(1);
  const exported = itemAt(exports, 0, "Export");
  expect(exported).toMatchObject({
    composition_id: deckId,
    draft_version: saved.draft_version,
    pages: "slides",
    page_count: 5,
  });

  const downloaded = await downloadExport(
    page,
    result,
    exported.export_id,
    testInfo,
  );
  expect(pdfHeader(downloaded)).toBe("%PDF-");
  expect(pdfPageCount(downloaded)).toBe(5);
  expect(sha256(downloaded)).toBe(exported.pdf_sha256);
  const opened = await openExportInNewTab(
    page,
    result,
    exported.export_id,
    testInfo,
  );
  expect(sha256(opened)).toBe(sha256(downloaded));

  const history = page.getByTestId(reportBuilderTestId("export-history"));
  await expect(history.getByRole("listitem")).toHaveCount(1, {
    timeout: 30_000,
  });
  const listed = history.getByTestId(
    reportBuilderExportTestId(exported.export_id),
  );
  await expect(listed).toContainText("One page per slide");
  await expect(listed).toContainText("5 pages");
  await listed.getByRole("button", { name: /^Delete/ }).click();
  await listed.getByRole("button", { name: "Delete", exact: true }).click();
  await expect(result).toHaveCount(0);
  await expect(listed).toHaveCount(0);
  await expect(
    page.getByText("The exported PDF is no longer available."),
  ).toBeVisible();
  expect(await listDeckExports(page, incidentId, deckId)).toEqual([]);
});

// Report builder Phase 6 exit 4 (Report Composition REQ-RC-141): work that
// cannot reach the server stays in the tab and shows Syncing, a reload
// restores it, and it saves once the server can be reached again.
test("an edit made while the connection is down shows Syncing, survives a reload from the tab and saves when the connection returns, and a reload while a save is on its way loses nothing", async ({
  testActorPage: page,
}) => {
  test.setTimeout(240_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-OFFLINE"),
    "Report builder offline edits",
  );
  const deckId = await seedDeck(page, incidentId, {
    title: "Offline briefing",
    document: {
      schema_id: deckSchemaId,
      slides: [
        oneRowSlide("summary", "Summary", [
          { width: 12, blocks: [textBlock("summary_text", "Initial summary")] },
        ]),
      ],
    },
  });
  const savePath = deckSavePath(incidentId, deckId);
  const reopen = async () => {
    await page.reload();
    await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
    await openReportBuilder(page);
    await openDeck(page, deckId);
  };
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  await openDeck(page, deckId);
  await expectSaveState(page, "saved");

  // The connection drops: every save of the deck fails in the network.
  let refusedSaves = 0;
  const connectionDown = await installOwnedRoute(
    page,
    (url) => url.pathname === savePath,
    async (route) => {
      if (route.request().method() !== "PATCH") {
        await route.fallback();
        return;
      }
      refusedSaves += 1;
      await route.abort("internetdisconnected");
    },
  );
  const offline = "Summary written while the connection was down";
  await editTextBlock(page, "summary_text", offline);
  await expectSaveState(page, "syncing");
  await expect.poll(() => refusedSaves, { timeout: 15_000 }).toBeGreaterThan(0);
  await expect(saveState(page)).toHaveText("Syncing");
  // The header names its label as the deck's. The status strip speaks for the
  // workbook, which has nothing unsaved.
  await expect(
    page
      .getByTestId(reportBuilderTestId("header"))
      .getByText("Deck Syncing", { exact: true }),
  ).toBeVisible();
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  expect(
    blockContent(await readDeck(page, incidentId, deckId), "summary_text"),
  ).toEqual([paragraph("Initial summary")]);

  // A reload restores the unsaved work from the tab, still waiting to save.
  await reopen();
  await expect(slideOnCanvas(page).getByText(offline)).toBeVisible();
  await expectSaveState(page, "syncing");
  const refusedBeforeReload = refusedSaves;
  await expect
    .poll(() => refusedSaves, { timeout: 15_000 })
    .toBeGreaterThan(refusedBeforeReload);
  expect(
    blockContent(await readDeck(page, incidentId, deckId), "summary_text"),
  ).toEqual([paragraph("Initial summary")]);

  // The connection returns: the next attempt saves the work.
  await connectionDown.dispose();
  await expectSaveState(page, "saved", 60_000);
  expect(
    blockContent(await readDeck(page, incidentId, deckId), "summary_text"),
  ).toEqual([paragraph(offline)]);

  // A reload while the save is on its way loses nothing either. The save is
  // held before it reaches the server, so only the tab holds the edit when
  // the page goes away.
  const inFlight = await holdBrowserRequest(page, {
    method: "PATCH",
    path: savePath,
    once: true,
  });
  const interrupted = "Summary written just before a reload";
  await editTextBlock(page, "summary_text", interrupted);
  expect(await inFlight.waitForHit).toBe("released");
  await expectSaveState(page, "syncing");
  await reopen();
  await inFlight.dispose();
  await expect(slideOnCanvas(page).getByText(interrupted)).toBeVisible();
  await expectSaveState(page, "saved", 30_000);
  expect(
    blockContent(await readDeck(page, incidentId, deckId), "summary_text"),
  ).toEqual([paragraph(interrupted)]);
});

// Saving belongs to the incident's retained work, not to the open deck (Report
// Composition REQ-RC-141; Core 03 REQ-03-100): an analyst who leaves before
// the pause that follows typing ends still has the edit saved, and a save the
// network lost is repeated while no deck is open.
test("an edit made just before leaving a deck is saved after going back to the decks, to another view or out of the incident, and a save lost on leaving is repeated without opening the deck", async ({
  testActorPage: page,
}) => {
  test.setTimeout(240_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-LEAVE"),
    "Report builder edits before leaving",
  );
  const deckId = await seedDeck(page, incidentId, {
    title: "Handover briefing",
    document: {
      schema_id: deckSchemaId,
      slides: [
        oneRowSlide("summary", "Summary", [
          { width: 12, blocks: [textBlock("summary_text", "Initial summary")] },
        ]),
      ],
    },
  });
  /** The deck is saved with the text, and the tab keeps no unsaved work. */
  const expectSavedAfterLeaving = async (text: string) => {
    await expect
      .poll(
        async () =>
          blockContent(
            await readDeck(page, incidentId, deckId),
            "summary_text",
          ),
        { timeout: 15_000 },
      )
      .toEqual([paragraph(text)]);
    await expect
      .poll(() =>
        page.evaluate(() =>
          Object.keys(window.sessionStorage).filter((key) =>
            key.startsWith("cartulary.report-builder.v1:"),
          ),
        ),
      )
      .toEqual([]);
  };
  const back = page.getByTestId(reportBuilderTestId("back"));
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);

  await openDeck(page, deckId);
  await editTextBlock(page, "summary_text", "Written before going back");
  await back.click();
  await expect(page.getByTestId(reportBuilderTestId("deck"))).toHaveCount(0);
  await expectSavedAfterLeaving("Written before going back");

  await openDeck(page, deckId);
  await editTextBlock(page, "summary_text", "Written before another view");
  await page.getByTestId(surfaceTabTestId(timelineViewSchemaId)).click();
  await expect(page.getByTestId(reportBuilderTestId("workspace"))).toHaveCount(
    0,
  );
  await expectSavedAfterLeaving("Written before another view");

  // The connection drops as the analyst leaves: the save goes again by itself.
  await openReportBuilder(page);
  await openDeck(page, deckId);
  let lostSaves = 0;
  const savePath = deckSavePath(incidentId, deckId);
  const connectionDown = await installOwnedRoute(
    page,
    (url) => url.pathname === savePath,
    async (route) => {
      if (route.request().method() !== "PATCH") {
        await route.fallback();
        return;
      }
      lostSaves += 1;
      await route.abort("internetdisconnected");
    },
  );
  await editTextBlock(page, "summary_text", "Written while offline");
  await back.click();
  await expect.poll(() => lostSaves, { timeout: 15_000 }).toBeGreaterThan(1);
  expect(
    blockContent(await readDeck(page, incidentId, deckId), "summary_text"),
  ).toEqual([paragraph("Written before another view")]);
  await connectionDown.dispose();
  await expectSavedAfterLeaving("Written while offline");

  await openDeck(page, deckId);
  await editTextBlock(page, "summary_text", "Written before leaving");
  await new IncidentDirectory(page).open();
  await expectSavedAfterLeaving("Written before leaving");
});

// Unsaved deck work lives in the tab only, so the browser is asked for its
// warning while any waits, as for the workbook's own queued work (Core 03).
test("closing or reloading the tab asks first while deck edits are unsaved, in the open deck and after going back to the decks, and does not ask once they are saved", async ({
  testActorPage: page,
}) => {
  test.setTimeout(180_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-CLOSE"),
    "Report builder edits when the tab closes",
  );
  const deckId = await seedDeck(page, incidentId, {
    title: "Handover briefing",
    document: {
      schema_id: deckSchemaId,
      slides: [
        oneRowSlide("summary", "Summary", [
          { width: 12, blocks: [textBlock("summary_text", "Initial summary")] },
        ]),
      ],
    },
  });
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  await openDeck(page, deckId);
  const savePath = deckSavePath(incidentId, deckId);
  const connectionDown = await installOwnedRoute(
    page,
    (url) => url.pathname === savePath,
    async (route) => {
      if (route.request().method() === "PATCH")
        await route.abort("internetdisconnected");
      else await route.fallback();
    },
  );
  /** Tries to leave the page and stays when the browser asks. */
  const expectAskedAndStay = async (leave: () => Promise<unknown>) => {
    const asked = page.waitForEvent("dialog");
    await leave();
    const dialog = await asked;
    expect(dialog.type()).toBe("beforeunload");
    await dialog.dismiss();
  };
  const closeTab = () => page.close({ runBeforeUnload: true });
  const reload = () =>
    page.evaluate(() => {
      setTimeout(() => window.location.reload(), 0);
    });

  await editTextBlock(page, "summary_text", "Written before closing the tab");
  await expectAskedAndStay(closeTab);
  await expect(
    slideOnCanvas(page).getByText("Written before closing the tab"),
  ).toBeVisible();
  await expectAskedAndStay(reload);

  // The deck still saves after its view closes, so the tab still asks.
  await page.getByTestId(reportBuilderTestId("back")).click();
  await expect(page.getByTestId(reportBuilderTestId("deck"))).toHaveCount(0);
  await expectAskedAndStay(closeTab);

  await connectionDown.dispose();
  await expect
    .poll(
      async () =>
        blockContent(await readDeck(page, incidentId, deckId), "summary_text"),
      { timeout: 60_000 },
    )
    .toEqual([paragraph("Written before closing the tab")]);
  await expect
    .poll(() =>
      page.evaluate(() =>
        window.dispatchEvent(new Event("beforeunload", { cancelable: true })),
      ),
    )
    .toBe(true);
  const dialogs: string[] = [];
  page.on("dialog", (dialog) => {
    dialogs.push(dialog.type());
    void dialog.accept();
  });
  await page.reload();
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  expect(dialogs).toEqual([]);
});

// Report builder Phase 6 exit 5 (Report Composition REQ-RC-140; design §13.2):
// saves merge by slide, and a slide changed in both places shows both
// versions until the analyst keeps one.
test("two analysts editing different slides of one deck both keep their work, and editing the same slide shows both versions until Keep mine resolves it", async ({
  testActorPage: page,
  browserScope,
  sessionTracker,
}) => {
  test.setTimeout(240_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-TWO"),
    "Report builder with two analysts",
  );
  const email = uniqueEmail("rb-second-analyst");
  const password = "ReportBuilderFixture!234";
  const analyst = await createIncidentMemberUser(page, incidentId, {
    email,
    display_name: "Second analyst",
    initial_password: password,
    role: "editor",
    is_deployment_admin: false,
    mfa_required: false,
  });
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  const deckId = await createDeck(page, incidentId, "Before and after", {
    kind: "starter_deck",
    starter: "before_after",
  });
  await expectSaveState(page, "saved", 30_000);
  const created = await readDeck(page, incidentId, deckId);
  expect(slideTitles(created)).toEqual([
    "What we saw",
    "What was really happening",
  ]);
  const [first, second] = [
    itemAt(slideIds(created), 0, "Slide"),
    itemAt(slideIds(created), 1, "Slide"),
  ];
  const savePath = deckSavePath(incidentId, deckId);
  const savedTitles = async () =>
    slideTitles(await readDeck(page, incidentId, deckId));

  let other: Page | null = null;
  try {
    other = await openIncidentAsTrackedUser(browserScope, sessionTracker, {
      createdBy: "Report builder collaboration",
      email,
      incidentId,
      password,
      purpose: "Second analyst editing the same deck",
      userId: analyst.user_id,
    });
    await openReportBuilder(other);
    await openDeck(other, deckId);
    await expectSaveState(other, "saved");

    // Different slides: the second analyst's save meets the first analyst's
    // newer version, merges by slide and keeps both changes.
    const held = await holdBrowserRequest(other, {
      method: "PATCH",
      path: savePath,
      once: true,
    });
    await selectSlide(other, second);
    await setSlideTitle(other, "What the second analyst found");
    expect(await held.waitForHit).toBe("released");
    await selectSlide(page, first);
    await setSlideTitle(page, "What the first analyst saw");
    await expectSaveState(page, "saved", 30_000);
    await expect
      .poll(savedTitles)
      .toEqual(["What the first analyst saw", "What was really happening"]);
    held.release();
    await expectSaveState(other, "saved", 30_000);
    await held.dispose();
    await expect
      .poll(savedTitles)
      .toEqual(["What the first analyst saw", "What the second analyst found"]);
    for (const analystPage of [page, other]) {
      await expect(slideEntry(analystPage, first)).toContainText(
        "What the first analyst saw",
        { timeout: 30_000 },
      );
      await expect(slideEntry(analystPage, second)).toContainText(
        "What the second analyst found",
        { timeout: 30_000 },
      );
    }

    // The same slide: the second analyst sees both versions and keeps theirs.
    const heldAgain = await holdBrowserRequest(other, {
      method: "PATCH",
      path: savePath,
      once: true,
    });
    await selectSlide(other, first);
    await setSlideTitle(other, "First slide, second analyst");
    expect(await heldAgain.waitForHit).toBe("released");
    await setSlideTitle(page, "First slide, first analyst");
    await expectSaveState(page, "saved", 30_000);
    await expect
      .poll(savedTitles)
      .toEqual(["First slide, first analyst", "What the second analyst found"]);
    heldAgain.release();
    await expectSaveState(other, "conflict", 30_000);
    await heldAgain.dispose();
    await expect(slideEntry(other, first)).toContainText("Conflict");
    await selectSlide(other, first);
    const conflict = other.getByTestId(reportBuilderTestId("conflict-view"));
    await expect(conflict).toBeVisible();
    await expect(
      conflict
        .getByRole("region", { name: "Your version", exact: true })
        .getByText("First slide, second analyst"),
    ).toBeVisible();
    await expect(
      conflict
        .getByRole("region", { name: "Saved version", exact: true })
        .getByText("First slide, first analyst"),
    ).toBeVisible();
    // Under the two versions, what differs: the title alone, with the one
    // word each version alone holds underlined in the text's own ink and
    // named for its version.
    const differences = conflict.getByTestId(
      reportBuilderTestId("conflict-differences"),
    );
    await expect(differences.getByRole("listitem")).toHaveCount(1);
    await expect(
      differences.getByRole("heading", { name: "Title", exact: true }),
    ).toBeVisible();
    const onlyMine = differences.getByRole("group", {
      name: "Only in your version",
    });
    const onlySaved = differences.getByRole("group", {
      name: "Only in the saved version",
    });
    await expect(onlyMine).toHaveText(["second"]);
    await expect(onlySaved).toHaveText(["first"]);
    await expect(differences.locator(".rb-mark")).toHaveCount(2);
    for (const mark of [onlyMine, onlySaved]) {
      await expect(mark).toHaveCSS("text-decoration-line", "underline");
      await expect(mark).toHaveCSS(
        "color",
        await mark
          .locator("xpath=..")
          .evaluate((text) => getComputedStyle(text).color),
      );
      await expectLocatorContrast(mark, "conflict-mark");
    }
    // The list is below both drawings, which keep one scale.
    const sides = await Promise.all(
      ["Your version", "Saved version"].map((name) =>
        conflict
          .getByRole("region", { name, exact: true })
          .locator(".rb-conflict-slide")
          .boundingBox(),
      ),
    );
    expect(sides[0]?.width).toBeGreaterThan(100);
    expect(sides[0]?.width).toBe(sides[1]?.width);
    const listTop = (await differences.boundingBox())?.y ?? 0;
    for (const side of sides)
      expect(listTop).toBeGreaterThanOrEqual(
        (side?.y ?? 0) + (side?.height ?? 0),
      );
    await other
      .getByTestId(reportBuilderSlideTestId(first, "keep-mine"))
      .click();
    await expect(conflict).toHaveCount(0);
    await expectSaveState(other, "saved", 30_000);
    await expect
      .poll(savedTitles)
      .toEqual([
        "First slide, second analyst",
        "What the second analyst found",
      ]);
    await expect(slideEntry(page, first)).toContainText(
      "First slide, second analyst",
      { timeout: 30_000 },
    );
    await expect(slideEntry(other, first)).not.toContainText("Conflict");
  } finally {
    if (other) await browserScope.closeContext(other.context());
  }
});

// Report builder Phase 7 exit (BR-7.1 to BR-7.4, BR-7.7, BR-7.8): a flowchart
// added to a blank slide is drawn without typing Mermaid. Each edit changes
// its own lines of the text, and a box dragged by hand is drawn centred on the
// point saved for it, which the export draws in the same place. An account
// dropped on the drawing becomes a box there, and an event inserted from the
// keyboard becomes a numbered arrow between the two selected boxes; each names
// its record in `sources`.
test("an analyst draws a flowchart without typing Mermaid: renames boxes in place, adds a box, connects boxes by a drag and from the ribbon, styles them, places a box by hand and arranges it back, then drops an account on it as a box and inserts an event as a numbered arrow", async ({
  testActorPage: page,
}) => {
  test.setTimeout(240_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-DRAW"),
    "Report builder drawing",
  );
  const account = await createViewRow(
    page,
    incidentId,
    identitiesViewSchemaId,
    {
      client_txn_id: uniqueTxn("rb-drawing-account"),
      "identity.display_name": "svc-backup",
    },
  );
  const event = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("rb-drawing-event"),
    "timeline.activity_synopsis_text": "Mailbox rule forwarded the archive",
  });
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  const deckId = await createDeck(page, incidentId, "Drawing briefing");
  await addSlide(page);
  await addDiagramBlock(page);
  await expectDiagramDrawn(page, ["A", "B"]);
  await expectSaveState(page, "saved", 30_000);
  const diagramOf = async () => {
    const deck = await readDeck(page, incidentId, deckId);
    const block = deck.document.slides
      .flatMap(slideBlocks)
      .find((item) => item.kind === "diagram");
    if (!block?.diagram) throw new Error("the slide holds no diagram");
    return { blockId: block.block_id, diagram: block.diagram };
  };
  const { blockId } = await diagramOf();
  const byBuilderId = (name: Parameters<typeof reportBuilderTestId>[0]) =>
    page.getByTestId(reportBuilderTestId(name));
  const box = (name: string) =>
    page.getByTestId(reportBuilderDrawingPartTestId(blockId, "box", name));
  const label = byBuilderId("drawing-label-input");
  const menuItem = (name: string) =>
    page.getByRole("menuitem", { name, exact: true });

  await byBuilderId("drawing-edit").click();
  await expect(byBuilderId("drawing")).toBeVisible();
  // Enter on a box and a double-click both edit its label in place.
  await box("A").focus();
  await page.keyboard.press("Enter");
  await expect(label).toBeFocused();
  await label.fill("Mailbox");
  await label.press("Enter");
  await expect(box("A")).toBeFocused();
  await box("B").dblclick();
  await expect(label).toBeFocused();
  await label.fill("Workstation");
  await label.press("Enter");
  // A new box opens its label for typing once it is drawn.
  await byBuilderId("drawing-add-box").click();
  await expect(box("n1")).toBeVisible();
  await expect(label).toBeFocused();
  await label.fill("Fileserver");
  await label.press("Enter");
  await expectDiagramDrawn(page, ["Mailbox", "Workstation", "Fileserver"]);

  // Workstation to Fileserver by dragging from its connector at the right edge.
  const from = await box("B").boundingBox();
  const to = await box("n1").boundingBox();
  if (from === null || to === null) throw new Error("boxes are not shown");
  await page.mouse.move(from.x + from.width, from.y + from.height / 2);
  await page.mouse.down();
  await page.mouse.move(to.x + to.width / 2, to.y + to.height / 2, {
    steps: 8,
  });
  await page.mouse.up();
  await expect(byBuilderId("live-region")).toHaveText("Arrow added");
  // Mailbox to Fileserver from the ribbon's Connect menu.
  await box("A").focus();
  await byBuilderId("drawing-connect").click();
  await menuItem("To Fileserver").click();
  await box("n1").focus();
  await byBuilderId("drawing-shape").click();
  await menuItem("Cylinder").click();
  await box("A").focus();
  await byBuilderId("drawing-color").click();
  await menuItem("Red").click();
  await expectSaveState(page, "saved", 30_000);
  // Shape also gives a box one icon of the deck icon list (REQ-RC-119),
  // drawn on the slide as its glyph above the box's label; No icon, which a
  // box without an icon cannot use, takes it away and leaves the text as it
  // was.
  const styled = (await diagramOf()).diagram.mermaid;
  const glyphs = slideOnCanvas(page).locator(
    'svg.drawing svg[viewBox="0 0 24 24"]',
  );
  await box("B").focus();
  await byBuilderId("drawing-shape").click();
  await expect(menuItem("No icon")).toHaveJSProperty("disabled", true);
  await menuItem("Workstation icon").click();
  await expect(byBuilderId("live-region")).toHaveText("Icon changed");
  await expect(glyphs).toHaveCount(1);
  await expect(glyphs).toBeVisible();
  await expectDiagramDrawn(page, ["Mailbox", "Workstation", "Fileserver"]);
  await expectSaveState(page, "saved", 30_000);
  expect((await diagramOf()).diagram.mermaid).toBe(
    styled.replace(
      'B["Workstation"]',
      'B["Workstation"]@{ icon: "deck:workstation" }',
    ),
  );
  await box("B").focus();
  await byBuilderId("drawing-shape").click();
  await menuItem("No icon").click();
  await expect(byBuilderId("live-region")).toHaveText("Icon removed");
  await expect(glyphs).toHaveCount(0);
  await expectDiagramDrawn(page, ["Mailbox", "Workstation", "Fileserver"]);
  await expectSaveState(page, "saved", 30_000);
  expect((await diagramOf()).diagram.mermaid).toBe(styled);
  expect((await diagramOf()).diagram).toMatchObject({
    mermaid:
      'flowchart LR\n  A["Mailbox"]:::red --> B["Workstation"]\n  n1[("Fileserver")]\n  B e1@--> n1\n  A e2@--> n1\n  classDef red fill:#ffd9d4,stroke:#b3261e,stroke-width:2px,color:#18181b\n',
    positions: [],
  });

  // Mailbox dragged down by hand is drawn centred on the point saved for it.
  const mailbox = await box("A").boundingBox();
  if (mailbox === null) throw new Error("Mailbox is not shown");
  const centre = {
    x: mailbox.x + mailbox.width / 2,
    y: mailbox.y + mailbox.height / 2,
  };
  await page.mouse.move(centre.x, centre.y);
  await page.mouse.down();
  await page.mouse.move(centre.x, centre.y + 60, { steps: 8 });
  await page.mouse.up();
  await expect(byBuilderId("live-region")).toHaveText("Box moved");
  await expectSaveState(page, "saved", 30_000);
  const placed = (await diagramOf()).diagram;
  expect(placed.positions).toHaveLength(1);
  const [position] = placed.positions;
  if (position === undefined) throw new Error("no position saved");
  expect(position.box).toBe("A");
  await expect(
    slideOnCanvas(page).locator(
      `svg.drawing g[transform="translate(${position.x}, ${position.y})"]`,
    ),
  ).toContainText("Mailbox");
  const moved = await box("A").boundingBox();
  if (moved === null) throw new Error("Mailbox is not shown");
  expect(moved.y + moved.height / 2).toBeGreaterThan(centre.y + 30);

  await byBuilderId("drawing-arrange").click();
  await expectSaveState(page, "saved", 30_000);
  expect((await diagramOf()).diagram.positions).toEqual([]);

  // An account dropped on the drawing: the box insertion comes first and is
  // placed where it was dropped.
  await byBuilderId("incident-open").click();
  const kind = byBuilderId("incident-kind");
  const search = byBuilderId("incident-search");
  const results = byBuilderId("incident-results");
  const menu = byBuilderId("insert-menu");
  await kind.selectOption("account");
  await search.fill("svc-backup");
  await search.press("Enter");
  const accountRow = results.getByTestId(
    reportBuilderRecordTestId(account.record_id),
  );
  await expect(accountRow).toBeVisible();
  await expect(box("A")).toBeVisible();
  // The drawing's own area passes the pointer to the column under it; a
  // drop on a box's corner is a drop on the drawing.
  await accountRow.dragTo(box("B"), { targetPosition: { x: 3, y: 3 } });
  await expect(menu).toBeVisible();
  await expect(menu.getByRole("menuitem").first()).toHaveText(
    "Add as box in the drawing",
  );
  await menu
    .getByRole("menuitem", { name: "Add as box in the drawing" })
    .click();
  await expect(box("n2")).toBeVisible();
  // An event from the keyboard, as a numbered arrow from the first selected
  // box to the second.
  await box("A").click();
  await box("n1").click({ modifiers: ["Shift"] });
  await expect(box("A")).toHaveAttribute("aria-pressed", "true");
  await expect(box("n1")).toHaveAttribute("aria-pressed", "true");
  await kind.selectOption("event");
  await search.fill("forwarded");
  await search.press("Enter");
  const insert = results.getByTestId(
    reportBuilderRecordTestId(event.record_id, "insert"),
  );
  await insert.focus();
  await page.keyboard.press("Enter");
  await expect(menu).toBeVisible();
  await menu
    .getByRole("menuitem", { name: "Add as numbered arrow in the drawing" })
    .press("Enter");
  await expect(menu).toHaveCount(0);
  await expectSaveState(page, "saved", 30_000);
  const inserted = (await diagramOf()).diagram;
  expect(inserted.mermaid).toBe(
    'flowchart LR\n  A["Mailbox"]:::red --> B["Workstation"]\n  n1[("Fileserver")]\n  B e1@--> n1\n  A e2@--> n1\n  n2("svc-backup")\n  A e3@-->|"1"| n1\n  classDef red fill:#ffd9d4,stroke:#b3261e,stroke-width:2px,color:#18181b\n',
  );
  expect(inserted.positions.map((position) => position.box)).toEqual(["n2"]);
  const block = (await readDeck(page, incidentId, deckId)).document.slides
    .flatMap(slideBlocks)
    .find((item) => item.kind === "diagram");
  expect(
    block?.sources.map(({ record_id, target }) => ({ record_id, target })),
  ).toEqual([
    { record_id: account.record_id, target: "n2" },
    { record_id: event.record_id, target: "e3" },
  ]);

  // The ribbon's Label command opens the selected box's words, as Enter does.
  await box("B").click();
  await byBuilderId("drawing-label").click();
  await expect(label).toBeFocused();
  await expect(label).toHaveValue("Workstation");
  await label.press("Enter");
  // Add group puts the selected box in a new group and opens its name.
  await box("B").focus();
  await byBuilderId("drawing-add-group").click();
  await expect(byBuilderId("live-region")).toHaveText("Group added");
  await expect(label).toBeFocused();
  await label.fill("Staging");
  await label.press("Enter");
  await expectSaveState(page, "saved", 30_000);
  const grouped = (await diagramOf()).diagram.mermaid;
  expect(grouped).toMatch(/subgraph \S+\["Staging"\]\n\s+B\n\s+end/);
  // The new group is a part of the overlay, chosen like a box.
  const groupId = /subgraph (\S+)\["Staging"\]/.exec(grouped)?.[1] ?? "";
  const group = page.getByTestId(
    reportBuilderDrawingPartTestId(blockId, "group", groupId),
  );
  await group.click();
  await expect(group).toHaveAttribute("aria-pressed", "true");

  await byBuilderId("drawing-done").click();
  await expect(byBuilderId("drawing")).toHaveCount(0);
});

const diagramFramePath = "/assets/report-builder/diagram-frame.html";
const diagramFrameHeadersPath =
  "/assets/report-builder/diagram-frame.headers.json";

/** The builder's open diagram frames: sandboxed, off-screen iframes. */
const diagramFrames = (page: Page) =>
  page
    .frames()
    .filter(
      (frame) => !frame.isDetached() && frame.url().endsWith(diagramFramePath),
    );

async function theDiagramFrame(page: Page): Promise<Frame> {
  await expect.poll(() => diagramFrames(page).length).toBe(1);
  const [frame] = diagramFrames(page);
  if (frame === undefined) throw new Error("The diagram frame is not open");
  return frame;
}

// Core 04 REQ-04-046e: the frame's response headers have one source, the
// file its build emits beside it. The preview server in front of this stack
// and the application server behind it, which embeds the same build, each
// send exactly those headers with the frame. The policy below is this test's
// own statement of what the requirement demands of that file.
test("the preview server and the application server send the diagram frame with exactly the headers its build emitted", async ({
  testActorPage: page,
}) => {
  const emitted: Record<string, string> = await (async () => {
    const response = await page.request.get(
      `${webBase}${diagramFrameHeadersPath}`,
    );
    expect(response.status()).toBe(200);
    return response.json();
  })();
  expect(emitted).toEqual({
    "Content-Security-Policy":
      "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'",
    "X-Content-Type-Options": "nosniff",
  });
  for (const origin of [webBase, apiBase]) {
    const sameFile = await page.request.get(
      `${origin}${diagramFrameHeadersPath}`,
    );
    expect(await sameFile.json(), `${origin} serves the same build`).toEqual(
      emitted,
    );
    const frame = await page.request.get(`${origin}${diagramFramePath}`);
    expect(frame.status(), `${origin} frame`).toBe(200);
    const sent = frame.headersArray();
    for (const [name, value] of Object.entries(emitted))
      expect(
        sent
          .filter((header) => header.name.toLowerCase() === name.toLowerCase())
          .map((header) => header.value),
        `${origin} ${name}`,
      ).toEqual([value]);
    expect(frame.headers()["content-type"], `${origin} frame type`).toMatch(
      /^text\/html\b/,
    );
  }
});

// The client's third-party notices are one text its build writes from what
// it bundled: the application's packages, the frame's, a worker's, and the
// packages Mermaid is published with merged into its own files, which no
// bundler names. Both servers serve the same bytes.
const thirdPartyNoticesPath = "/assets/third-party-notices.txt";

test("the preview server and the application server serve one notices text that names each bundled package and each package merged into Mermaid, with its license text and its source", async ({
  testActorPage: page,
}) => {
  const texts: string[] = [];
  for (const origin of [webBase, apiBase]) {
    const response = await page.request.get(
      `${origin}${thirdPartyNoticesPath}`,
    );
    expect(response.status(), origin).toBe(200);
    expect(response.headers()["content-type"], origin).toMatch(
      /^text\/plain\b/,
    );
    texts.push(await response.text());
  }
  const [text = "", served] = texts;
  expect(served, "the application server serves the same build").toBe(text);
  // A rule opens and closes each package's heading; its text follows.
  const parts = text.split(`${"=".repeat(72)}\n`);
  expect(parts.length % 2, "every heading has a text").toBe(1);
  const entries: { heading: string[]; text: string }[] = [];
  for (let index = 1; index < parts.length; index += 2)
    entries.push({
      heading: (parts[index] ?? "").trimEnd().split("\n"),
      text: (parts[index + 1] ?? "").trim(),
    });
  for (const { heading, text: licenseText } of entries) {
    expect(heading, heading[0]).toHaveLength(3);
    expect(heading[0]).toMatch(/^\S+ \S+$/);
    expect(heading[1], heading[0]).toMatch(/^License: \S/);
    expect(heading[2], heading[0]).toMatch(/^Source: \S/);
    expect(licenseText.length, heading[0]).toBeGreaterThan(40);
  }
  const headings = entries.map(({ heading }) => heading[0] ?? "");
  expect(headings).toEqual([...headings].sort());
  const names = headings.map((heading) => heading.split(" ")[0]);
  expect(new Set(names).size).toBeGreaterThan(40);
  // The application's bundle, the frame's bundle, the graph drawing's part
  // with the layout its worker alone holds, and Mermaid's own files: each is
  // named with a whole license text.
  for (const name of [
    "react",
    "react-dom",
    "lucide-react",
    "@codemirror/view",
    "prosemirror-view",
    "prosemirror-model",
    "diff",
    "mermaid",
    "d3",
    "dompurify",
    "elkjs",
    "sigma",
    "graphology",
    "graphology-utils",
    "events",
    "graphology-layout-forceatlas2",
  ]) {
    const entry = entries.find(({ heading }) =>
      heading[0]?.startsWith(`${name} `),
    );
    expect(entry?.text.length ?? 0, name).toBeGreaterThan(400);
  }
  // ELK is published under a license that asks for where its source is.
  const elk = entries.find(({ heading }) => heading[0]?.startsWith("elkjs "));
  expect(elk?.heading.slice(1)).toEqual([
    "License: EPL-2.0",
    "Source: https://github.com/kieler/elkjs.git",
  ]);
  expect(elk?.text).toContain("Eclipse Public License - v 2.0");
});

// AC-684, Core 04 REQ-04-046e (SU-16): Mermaid draws in a sandboxed frame
// of its own opaque origin that can reach no network, and a frame that
// navigates is discarded with the text it was drawing.
test("the diagram frame makes no network request, and a frame that reloads is discarded while its diagram shows as not drawn and that text is never drawn again", async ({
  testActorPage: page,
}) => {
  test.setTimeout(240_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-FRAME"),
    "Report builder diagram frame",
  );
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  await createDeck(page, incidentId, "Diagram frame");
  await addSlide(page);
  await addDiagramBlock(page);
  await openBlockControls(page);
  await typeMermaid(page, "flowchart LR\n  Mailbox --> Workstation\n");
  await expectDiagramDrawn(page, ["Mailbox", "Workstation"]);
  const frame = await theDiagramFrame(page);

  // An image and a fetch from inside the frame reach no network. A route on
  // the probe host would answer either, with CORS, if one got that far. The
  // frame's policy refuses each, and the browser must say so.
  expectConsoleErrors(page, "content_policy_refusal");
  const probeHost = "report-builder-probe.invalid";
  let probeRequestsRouted = 0;
  const probeRoute = await installOwnedRoute(
    page,
    (url) => url.hostname === probeHost,
    async (route) => {
      probeRequestsRouted += 1;
      await route.fulfill({
        status: 200,
        contentType: "image/png",
        headers: { "access-control-allow-origin": "*" },
        body: screenshotPNG(4, 4),
      });
    },
  );
  const probeResponses: string[] = [];
  page.context().on("response", (response) => {
    if (new URL(response.url()).hostname === probeHost)
      probeResponses.push(response.url());
  });
  const probe = await frame.evaluate(async (origin) => {
    const image = await new Promise<string>((resolve) => {
      const element = new Image();
      element.onload = () => resolve("loaded");
      element.onerror = () => resolve("blocked");
      element.src = `${origin}/probe.png`;
    });
    let fetched: string;
    try {
      const response = await fetch(`${origin}/probe.json`);
      fetched = `answered ${response.status}`;
    } catch {
      fetched = "blocked";
    }
    return { image, fetched };
  }, `https://${probeHost}`);
  expect(probe).toEqual({ image: "blocked", fetched: "blocked" });
  expect(probeRequestsRouted).toBe(0);
  expect(probeResponses).toEqual([]);
  await probeRoute.dispose();
  // The frame's own origin is opaque: it reads none of the application's
  // cookies, storage or document, and reaches not even the application's
  // own server.
  const isolation = await frame.evaluate(async (appOrigin) => {
    const attempt = (read: () => unknown) => {
      try {
        read();
        return "read";
      } catch {
        return "refused";
      }
    };
    let own: string;
    try {
      const response = await fetch(`${appOrigin}/api/v1/session`);
      own = `answered ${response.status}`;
    } catch {
      own = "blocked";
    }
    return {
      origin: self.origin,
      cookie: attempt(() => document.cookie),
      localStorage: attempt(() => window.localStorage.length),
      sessionStorage: attempt(() => window.sessionStorage.length),
      indexedDB: attempt(() => window.indexedDB.open("probe")),
      parent: attempt(() => window.parent.document.title),
      own,
    };
  }, new URL(page.url()).origin);
  expect(isolation).toEqual({
    origin: "null",
    cookie: "refused",
    localStorage: "refused",
    sessionStorage: "refused",
    indexedDB: "refused",
    parent: "refused",
    own: "blocked",
  });
  // The drawing still shows, and the same frame draws on.
  await expectDiagramDrawn(page, ["Mailbox", "Workstation"]);
  await typeMermaid(
    page,
    "flowchart LR\n  Mailbox --> Workstation\n  Workstation --> Fileserver\n",
  );
  await expectDiagramDrawn(page, ["Mailbox", "Workstation", "Fileserver"]);
  expect(frame.isDetached()).toBe(false);

  // Report Composition REQ-RC-119 and RC-FIX-126: boxes that name icons of
  // the deck icon list draw from glyph data the frame already holds, so the
  // frame asks nothing of the network while it draws them. An icon outside
  // the list, an icon of another pack and a participant's icon are named
  // and not drawn.
  const asked: string[] = [];
  const record = (request: Request) => {
    if (request.frame() === frame) asked.push(request.url());
  };
  page.on("request", record);
  await typeMermaid(
    page,
    'flowchart LR\n  A@{ icon: "deck:attacker", label: "Attacker" } --> M[Mail relay]@{ icon: "deck:mail" }\n  M --> F@{ icon: "deck:server", label: "Fileserver" }\n',
  );
  await expectDiagramDrawn(page, ["Attacker", "Mail relay", "Fileserver"]);
  await expect(
    slideOnCanvas(page).locator('svg.drawing svg[viewBox="0 0 24 24"]'),
  ).toHaveCount(3);
  const error = page.getByTestId(reportBuilderTestId("diagram-error"));
  for (const refused of [
    'flowchart LR\n  A@{ icon: "deck:skull", label: "Attacker" } --> B\n',
    'flowchart LR\n  A@{ icon: "fa:fa-server", label: "Server" } --> B\n',
    'sequenceDiagram\n  participant A\n  properties A: {"icon": "deck:server"}\n  A->>A: hi\n',
  ]) {
    await typeMermaid(page, refused);
    await expect(error).toHaveText(
      "Diagram not drawn. A box uses an icon outside the deck icon list, or a participant uses an icon.",
    );
  }
  await typeMermaid(
    page,
    "flowchart LR\n  Mailbox --> Workstation\n  Workstation --> Fileserver\n",
  );
  await expectDiagramDrawn(page, ["Mailbox", "Workstation", "Fileserver"]);
  page.off("request", record);
  expect(asked).toEqual([]);
  expect(frame.isDetached()).toBe(false);

  // The frame reloads itself when asked to draw this one text; other
  // diagrams pass through. It may still answer before the new document
  // loads, as a document that starts a navigation while drawing can.
  await frame.evaluate(() => {
    const reloadOnText = (event: MessageEvent) => {
      const data: unknown = event.data;
      const mermaid =
        typeof data === "object" && data !== null && "body" in data
          ? (data.body as { mermaid?: unknown }).mermaid
          : undefined;
      if (typeof mermaid !== "string" || !mermaid.includes("Reloaded")) return;
      event.stopImmediatePropagation();
      removeEventListener("message", reloadOnText, { capture: true });
      location.reload();
    };
    addEventListener("message", reloadOnText, { capture: true });
  });
  const reloading = "flowchart LR\n  Reloaded --> Frame\n";
  await typeMermaid(page, reloading);
  await expect(error).toHaveText(
    "Diagram not drawn. The drawing holds content a slide cannot show.",
  );
  await expect.poll(() => frame.isDetached()).toBe(true);
  await expect.poll(() => diagramFrames(page).length).toBe(0);
  // The page cannot tell which text the navigated frame was drawing when the
  // navigation started, so nothing that frame drew stays on the canvas.
  for (const label of ["Reloaded", "Fileserver"])
    await expect(
      slideOnCanvas(page).getByText(label, { exact: true }),
    ).toHaveCount(0);

  // Asked again for the unchanged text, the page refuses it without a frame.
  await page.getByTestId(reportBuilderTestId("drawer-close")).click();
  await expect(page.getByTestId(reportBuilderTestId("drawer"))).toHaveCount(0);
  await openBlockControls(page);
  await expect(error).toHaveText(
    "Diagram not drawn. The drawing holds content a slide cannot show.",
  );
  expect(diagramFrames(page)).toHaveLength(0);

  // Changed text draws in a new frame, which is never sent the refused text.
  await typeMermaid(page, "flowchart LR\n  Fresh --> Drawing\n");
  await expectDiagramDrawn(page, ["Fresh", "Drawing"]);
  const fresh = await theDiagramFrame(page);
  expect(fresh).not.toBe(frame);
  await fresh.evaluate(() => {
    const seen: string[] = [];
    Object.assign(globalThis, { reportBuilderFrameMessages: seen });
    addEventListener(
      "message",
      (event) => {
        seen.push(JSON.stringify(event.data));
      },
      { capture: true },
    );
  });
  await typeMermaid(page, reloading);
  await expect(error).toHaveText(
    "Diagram not drawn. The drawing holds content a slide cannot show.",
  );
  // A refused text is not drawn, and the last good drawing leaves with it
  // (REQ-RC-141 keeps it only while the text does not parse).
  await expect(
    slideOnCanvas(page).getByText("Fresh", { exact: true }),
  ).toHaveCount(0);
  const received = await fresh.evaluate(
    () =>
      (globalThis as unknown as { reportBuilderFrameMessages: string[] })
        .reportBuilderFrameMessages,
  );
  expect(received.filter((message) => message.includes("Reloaded"))).toEqual(
    [],
  );
  expect(fresh.isDetached()).toBe(false);
});

// REQ-RC-110: the frame carries Mermaid's chunks for the deck's diagram
// types and no other type's (vite.config.ts), so each type draws in the
// built frame, and another type is named as one a slide does not draw. A
// chart or diagram past its Table 9-A bound is named by its construct
// (RC-FIX-125, RC-FIX-127).
test("the diagram frame draws each allowed diagram type, names a chart past its bound, and names a class diagram as a type a slide does not draw", async ({
  testActorPage: page,
}) => {
  test.setTimeout(180_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-TYPES"),
    "Report builder diagram types",
  );
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  await createDeck(page, incidentId, "Diagram types");
  await addSlide(page);
  await addDiagramBlock(page);
  await openBlockControls(page);
  const drawn: readonly (readonly [string, readonly string[]])[] = [
    ["flowchart LR\n  Mailbox --> Workstation\n", ["Mailbox", "Workstation"]],
    [
      "sequenceDiagram\n  Attacker->>Gateway: Login attempt\n",
      ["Attacker", "Gateway", "Login attempt"],
    ],
    [
      "gantt\n  dateFormat YYYY-MM-DD\n  section Response\n  Containment :c1, 2026-11-03, 1d\n",
      ["Containment"],
    ],
    [
      "timeline\n  3 Nov : Phishing\n  4 Nov : Hash reused\n",
      ["Phishing", "Hash reused"],
    ],
    [
      "stateDiagram-v2\n  [*] --> Open\n  Open --> Contained\n",
      ["Open", "Contained"],
    ],
    [
      'xychart\n  title "Sign-in failures"\n  x-axis "Day" ["3 Nov", "4 Nov"]\n  y-axis "Count" 0 --> 100\n  bar "Failed" [42, 61]\n  line "Locked out" [2, 5]\n',
      ["Sign-in failures", "Day", "3 Nov", "Count", "Failed", "Locked out"],
    ],
    // The pie chart is the type Mermaid's Langium-based parser reads.
    [
      'pie showData\n  title Access by vector\n  "Phishing" : 3\n  "Stolen credentials" : 1\n',
      ["Access by vector", "Phishing [3]", "Stolen credentials [1]", "75%"],
    ],
    [
      "quadrantChart\n  title Findings\n  x-axis Low effort --> High effort\n  y-axis Low risk --> High risk\n  quadrant-2 Fix now\n  VPN without MFA: [0.2, 0.9]\n",
      ["Findings", "High effort", "Low risk", "Fix now", "VPN without MFA"],
    ],
    // A Sankey names each node with the sum of its links after it.
    [
      "sankey\n\nWS-014,FS-02,12\nWS-014,DC-01,3\nFS-02,Staging,12\n",
      ["WS-014 (15)", "DC-01 (3)", "Staging (12)"],
    ],
    [
      "ishikawa\n  Outage\n    People\n      Fatigue\n    Process\n",
      ["Outage", "People", "Fatigue", "Process"],
    ],
    // Sixteen nodes in one column, which Mermaid's own size has no room
    // for. This row fails on any error the browser logs.
    [
      `sankey\n\n${Array.from({ length: 16 }, (_, at) => `S${at},Staging,1`).join("\n")}\n`,
      ["S0 (1)", "S15 (1)", "Staging (16)"],
    ],
  ];
  for (const [text, labels] of drawn) {
    await typeMermaid(page, text);
    await expectDiagramDrawn(page, labels);
  }
  const error = page.getByTestId(reportBuilderTestId("diagram-error"));
  const ones = (count: number) => Array.from({ length: count }, () => 1);
  await typeMermaid(page, `xychart\n  line [${ones(401).join(", ")}]\n`);
  await expect(error).toHaveText(
    "Diagram not drawn. A bar and line chart plots at most 400 values.",
  );
  await typeMermaid(
    page,
    `pie\n${ones(161)
      .map((value, slice) => `  "s${slice}" : ${value}`)
      .join("\n")}\n`,
  );
  await expect(error).toHaveText(
    "Diagram not drawn. A pie chart holds at most 160 slices.",
  );
  for (const [text, message] of [
    [
      `quadrantChart\n${ones(161)
        .map((_, point) => `  P${point}: [0.5, 0.5]`)
        .join("\n")}\n`,
      "Diagram not drawn. A quadrant chart holds at most 160 points.",
    ],
    [
      `sankey\n\n${ones(161)
        .map((value, link) => `S${link},Staging,${value}`)
        .join("\n")}\n`,
      "Diagram not drawn. A Sankey diagram holds at most 160 links.",
    ],
    [
      `ishikawa\n  Outage\n${ones(161)
        .map((_, cause) => `    Cause ${cause}`)
        .join("\n")}\n`,
      "Diagram not drawn. A fishbone diagram holds at most 160 causes.",
    ],
  ] as const) {
    await typeMermaid(page, text);
    await expect(error).toHaveText(message);
  }
  // A chart Mermaid cannot lay out is not handed to it: a statement with
  // fewer values than the axis has categories, a bar below the start of its
  // axis, and a Sankey link with a value below zero. This row fails on any
  // error the browser logs.
  for (const [unplaced, placed, label] of [
    [
      'xychart\n  x-axis ["a", "b", "c"]\n  bar [5]\n',
      'xychart\n  title "Given"\n  x-axis ["a", "b", "c"]\n  bar [5, 6, 7]\n',
      "Given",
    ],
    [
      'xychart\n  x-axis ["a", "b"]\n  y-axis "n" 100 --> 500\n  bar [42, 300]\n',
      'xychart\n  title "Within"\n  x-axis ["a", "b"]\n  y-axis "n" 0 --> 500\n  bar [42, 300]\n',
      "Within",
    ],
    ["sankey\n\nA,B,-5\nA,C,10\n", "sankey\n\nA,B,5\nA,C,10\n", "A (15)"],
  ] as const) {
    await typeMermaid(page, unplaced);
    await expect(error).toHaveText(
      "Diagram not drawn. The diagram could not be laid out.",
    );
    await typeMermaid(page, placed);
    await expectDiagramDrawn(page, [label]);
  }
  await typeMermaid(page, "classDiagram\n  class Host\n");
  await expect(error).toHaveText(
    "Diagram not drawn. Only flowcharts, sequences, Gantt charts, timelines, state diagrams, bar and line charts, pie charts, quadrant charts, Sankey diagrams and fishbone diagrams are drawn.",
  );
});

// Design §13.2 (AL-4, AL-4a): the drawer's Mermaid text field numbers its
// lines, marks the line a fault names beside its number, and may suggest
// words in a list that leaves focus in the text. Tab moves focus on, and
// Escape closes the list and nothing else.
test("an analyst types Mermaid in a field that marks the line a fault names and describes it, takes a box name and an icon name from a list that leaves focus in the text, and leaves Tab and Escape to the drawer", async ({
  testActorPage: page,
}) => {
  test.setTimeout(180_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-TEXT"),
    "Report builder diagram text",
  );
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  await createDeck(page, incidentId, "Diagram text");
  await addSlide(page);
  await addDiagramBlock(page);
  await openBlockControls(page);

  const drawer = page.getByTestId(reportBuilderTestId("drawer"));
  const field = drawer.getByRole("textbox", { name: "Mermaid text" });
  await expect(field).toBeVisible();
  await expect(field).toHaveAttribute("aria-multiline", "true");
  const marks = page.getByTestId(reportBuilderTestId("diagram-line-mark"));
  const list = page.getByRole("listbox", { name: "Suggestions" });
  const lines = () =>
    field.evaluate((element) =>
      [...element.children].map((line) => line.textContent ?? ""),
    );
  // Whether the mark stands beside the line it names: its middle lies
  // within that line's height.
  const markStandsAtLine = async (line: number) => {
    const mark = await marks.boundingBox();
    const row = await field
      .locator(":scope > *")
      .nth(line - 1)
      .boundingBox();
    if (mark === null || row === null) return false;
    const middle = mark.y + mark.height / 2;
    return middle >= row.y && middle <= row.y + row.height;
  };
  // How far the list stands inside the window on its nearest side.
  const listInsideWindow = async () => {
    const box = await list.boundingBox();
    const window = page.viewportSize();
    if (box === null || window === null) return Number.NaN;
    return Math.min(
      box.x,
      box.y,
      window.width - box.x - box.width,
      window.height - box.y - box.height,
    );
  };

  // A press below the last line, inside the field's frame, moves focus to
  // the text as it does in any text box.
  const shortText = await field.boundingBox();
  if (shortText === null) throw new Error("The field has no box");
  expect(shortText.height).toBeLessThan(120);
  await page.mouse.click(shortText.x + 60, shortText.y + 140);
  await expect(field).toBeFocused();

  // Typed with the keyboard, a new line keeps the indentation of the last.
  await typeMermaid(page, "");
  await field.pressSequentially("flowchart LR");
  await field.press("Enter");
  await field.pressSequentially("  Web[Web server] --> Db[Database]");
  await expectDiagramDrawn(page, ["Web server", "Database"]);
  await expect(marks).toHaveCount(0);
  await expect(field).not.toHaveAttribute("aria-invalid", "true");
  await field.press("Enter");
  expect(await lines()).toEqual([
    "flowchart LR",
    "  Web[Web server] --> Db[Database]",
    "  ",
  ]);

  // A line that does not parse is marked beside its number, and the message
  // that names it describes the field.
  await field.pressSequentially("Db --> --> Web");
  const fault = page.getByTestId(reportBuilderTestId("diagram-error"));
  await expect(fault).toHaveText("Diagram not drawn. Line 3 does not parse.");
  await expect(marks).toHaveCount(1);
  await expect(marks).toHaveAttribute("data-line", "3");
  await expect(marks).toHaveAttribute("data-kind", "invalid");
  await expect(marks).toBeVisible();
  await expect(field).toHaveAttribute("aria-invalid", "true");
  await expect(field).toHaveAccessibleDescription(
    "Diagram not drawn. Line 3 does not parse.",
  );
  // The mark stands where its line stands, also at 200% zoom and with
  // wider text spacing.
  await expect.poll(() => markStandsAtLine(3)).toBe(true);
  await withPresentation(
    page,
    {
      zoom: "200%",
      textSpacing:
        "* { line-height: 1.5 !important; letter-spacing: .12em !important; word-spacing: .16em !important; } p { margin-bottom: 2em !important; }",
    },
    async () => {
      await marks.scrollIntoViewIfNeeded();
      await expect(marks).toBeVisible();
      await expect.poll(() => markStandsAtLine(3)).toBe(true);
    },
  );
  await expect.poll(() => markStandsAtLine(3)).toBe(true);
  // A press on the mark puts the caret at the start of the line it names.
  await marks.click();
  await expect(field).toBeFocused();
  await field.pressSequentially("X");
  expect((await lines()).at(2)).toBe("X  Db --> --> Web");
  await field.press("ControlOrMeta+z");
  expect((await lines()).at(2)).toBe("  Db --> --> Web");
  // The field's own undo takes the typed line back, and the mark with it.
  await field.press("ControlOrMeta+z");
  await expect(fault).toHaveCount(0);
  await expect(marks).toHaveCount(0);
  expect(await lines()).toEqual([
    "flowchart LR",
    "  Web[Web server] --> Db[Database]",
  ]);
  await field.press("Enter");

  // A word that begins a box's name opens the list; focus stays in the text
  // and no entry is chosen until an arrow key chooses one.
  await field.pressSequentially("W");
  await expect(list).toBeVisible();
  await expect(list.getByRole("option")).toHaveText(["Web"]);
  await expect(list.getByRole("option", { selected: true })).toHaveCount(0);
  await expect(field).toBeFocused();
  // Escape closes the list and nothing else.
  await field.press("Escape");
  await expect(list).toHaveCount(0);
  await expect(drawer).toBeVisible();
  await expect(field).toBeFocused();
  expect((await lines()).at(-1)).toBe("  W");
  await field.pressSequentially("e");
  await expect(list.getByRole("option")).toHaveText(["Web"]);
  await field.press("ArrowDown");
  await expect(list.getByRole("option", { selected: true })).toHaveText("Web");
  await expect(field).toBeFocused();
  await field.press("Enter");
  await expect(list).toHaveCount(0);
  expect((await lines()).at(-1)).toBe("  Web");

  // After icon: the list holds the deck icon list, and the chosen name is
  // written as the text needs it.
  await field.pressSequentially(" --> Srv[File server]@{ icon: se");
  await expect(list.getByRole("option")).toHaveText([
    "server",
    "service-account",
  ]);
  // The list opens at the caret, near the window's edge here, and stays
  // whole inside the window.
  await expect.poll(listInsideWindow).toBeGreaterThanOrEqual(8);
  await field.press("ArrowDown");
  await field.press("Enter");
  await field.pressSequentially(" }");
  expect((await lines()).at(-1)).toBe(
    '  Web --> Srv[File server]@{ icon: "deck:server" }',
  );
  await expectDiagramDrawn(page, ["Web server", "Database", "File server"]);
  await expect(marks).toHaveCount(0);

  // A refused statement is marked on its own line, which its message names.
  await field.press("Enter");
  await field.pressSequentially("click Web go");
  await expect(fault).toHaveText(
    "Diagram not drawn. It uses a click statement on line 4.",
  );
  await expect(marks).toHaveAttribute("data-line", "4");
  await field.press("ControlOrMeta+z");
  await expect(fault).toHaveCount(0);
  await expect(marks).toHaveCount(0);
  expect(await lines()).toHaveLength(3);

  // Asked for with Ctrl+Space where no word is typed, the list holds every
  // box the text names.
  await field.press("Enter");
  await expect(list).toHaveCount(0);
  await field.press("Control+Space");
  await expect(list.getByRole("option")).toHaveText(["Web", "Db", "Srv"]);
  await expect(list.getByRole("option", { selected: true })).toHaveCount(0);
  await field.press("Escape");
  await expect(list).toHaveCount(0);
  await field.press("ControlOrMeta+z");
  expect(await lines()).toHaveLength(3);

  // Tab inserts nothing and moves focus on; Escape, with no list open,
  // closes the drawer.
  const before = await lines();
  await field.press("Tab");
  await expect(field).not.toBeFocused();
  await expect(drawer).toBeVisible();
  expect(await lines()).toEqual(before);
  await field.focus();
  await field.press("Escape");
  await expect(drawer).toHaveCount(0);
  await expectSaveState(page, "saved");
});

// Report builder Phase 7 (design §13.2): the Incident panel finds each kind
// of record by search, one kind at a time, and inserts it as ordinary deck
// content from its Insert menu or by a drop on the slide; its Screenshots
// view lists the screenshots of the slide's events first.
test("the Incident panel finds an event, a host and a note by search, inserts them as text from the keyboard and by a drop on the slide, and lists the screenshot attached to the slide's event first", async ({
  testActorPage: page,
}) => {
  test.setTimeout(240_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-INCIDENT"),
    "Report builder Incident panel",
  );
  const synopsis = "Password sprayed on WS-207";
  const noteBody = [
    "Isolate *WS-207* before nine.",
    "- run `net user` and :badge[1]{.red} first",
  ] as const;
  const event = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("rb-incident-event"),
    "timeline.activity_utc_text": "2025-03-07T08:14:00Z",
    "timeline.activity_synopsis_text": synopsis,
  });
  await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("rb-incident-other-event"),
    "timeline.activity_synopsis_text": "Backup job finished",
  });
  const host = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("rb-incident-host"),
    "host.display_name": "WS-207",
  });
  const note = await createViewRow(page, incidentId, notesViewSchemaId, {
    client_txn_id: uniqueTxn("rb-incident-note"),
    "note.title": "Containment call",
    // Characters the text field reads as marks: copied, they stay characters.
    "note.body": noteBody.join("\n"),
  });
  const attached = await uploadScreenshot(page, incidentId, {
    title: "Spray log",
    filename: "spray-log.png",
    png: screenshotPNG(64, 32),
  });
  const unrelated = await uploadScreenshot(page, incidentId, {
    title: "Unrelated capture",
    filename: "unrelated.png",
    png: screenshotPNG(64, 32),
  });
  await linkEvidenceToTimeline(page, event.record_id, event.row_version, [
    attached,
  ]);
  const deckId = await seedDeck(page, incidentId, {
    title: "Spray briefing",
    document: {
      schema_id: deckSchemaId,
      slides: [
        oneRowSlide("spray", "Password spray", [{ width: 12, blocks: [] }]),
      ],
    },
  });
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  await openDeck(page, deckId);
  await expect(slideOnCanvas(page)).toHaveAttribute(
    "data-slide-state",
    "drawn",
  );

  // Events first; a search narrows them to the exact tokens typed.
  await page.getByTestId(reportBuilderTestId("incident-open")).click();
  const panel = page.getByTestId(reportBuilderTestId("incident-panel"));
  await expect(panel).toBeVisible();
  const kind = page.getByTestId(reportBuilderTestId("incident-kind"));
  await expect(kind).toHaveValue("event");
  const search = page.getByTestId(reportBuilderTestId("incident-search"));
  await search.fill("sprayed ws");
  await search.press("Enter");
  const results = page.getByTestId(reportBuilderTestId("incident-results"));
  const eventRow = results.getByTestId(
    reportBuilderRecordTestId(event.record_id),
  );
  await expect(eventRow).toBeVisible();
  await expect(eventRow).toContainText(synopsis);
  await expect(results.getByText("Backup job finished")).toHaveCount(0);

  // From the keyboard: the Insert menu opens on Enter and lists the drawing
  // insertions as unavailable while no flowchart is drawn.
  const insert = results.getByTestId(
    reportBuilderRecordTestId(event.record_id, "insert"),
  );
  await insert.focus();
  await page.keyboard.press("Enter");
  const menu = page.getByTestId(reportBuilderTestId("insert-menu"));
  await expect(menu).toBeVisible();
  await expect(
    menu.getByRole("menuitem", { name: "Add as box in the drawing" }),
  ).toHaveAttribute("aria-disabled", "true");
  await menu.getByRole("menuitem", { name: "Add as text" }).press("Enter");
  await expect(menu).toHaveCount(0);
  await expect(slideOnCanvas(page).getByText(synopsis)).toBeVisible();

  // By a drop on the slide: the drop menu offers the text insertion first.
  await kind.selectOption("host");
  await search.fill("WS-207");
  await search.press("Enter");
  const hostRow = results.getByTestId(
    reportBuilderRecordTestId(host.record_id),
  );
  await expect(hostRow).toBeVisible();
  // The canvas's controls lie over the drawn slide; the drop lands on the
  // slide's one column.
  await hostRow.dragTo(
    page.getByTestId(reportBuilderColumnTestId("spray", 1, 1)),
  );
  await expect(menu).toBeVisible();
  await expect(menu.getByRole("menuitem").first()).toHaveText("Add as text");
  await menu.getByRole("menuitem", { name: "Add as text" }).click();

  await kind.selectOption("note");
  await search.fill("containment");
  await search.press("Enter");
  await results
    .getByTestId(reportBuilderRecordTestId(note.record_id, "insert"))
    .click();
  await menu.getByRole("menuitem", { name: "Add as text" }).click();
  await expect(slideOnCanvas(page).getByText("Containment call")).toBeVisible();
  for (const line of noteBody)
    await expect(slideOnCanvas(page).getByText(line)).toBeVisible();
  await expect(slideOnCanvas(page).locator("em, code, pre")).toHaveCount(0);

  // The slide now holds an event's text: its screenshot is listed first.
  await kind.selectOption("screenshot");
  const first = page.getByTestId(reportBuilderTestId("incident-attached"));
  await expect(first).toContainText("Attached to this slide's events");
  await expect(
    first.getByTestId(reportBuilderEvidenceTestId(attached)),
  ).toBeVisible();
  await expect(
    first.getByTestId(reportBuilderEvidenceTestId(unrelated)),
  ).toHaveCount(0);
  // The search applies to the rest of the screenshots, not to the slide's.
  await expect(
    panel.getByText("No screenshots match the search."),
  ).toBeVisible();
  await search.fill("unrelated");
  await search.press("Enter");
  await expect(
    panel.getByTestId(reportBuilderEvidenceTestId(unrelated)),
  ).toBeVisible();
  await first.getByTestId(reportBuilderEvidenceTestId(attached)).click();

  // Inserted content is ordinary deck content; text copied from a record
  // carries one sources entry per copied field.
  await expectSaveState(page, "saved", 30_000);
  const blocks = slideBlocks(
    itemAt(
      (await readDeck(page, incidentId, deckId)).document.slides,
      0,
      "Slide",
    ),
  );
  const fromEvent = blocks.find(
    (block) =>
      block.text !== null &&
      block.sources.some(
        (source) => source.field === "timeline.activity_synopsis_text",
      ),
  );
  expect(fromEvent?.text?.content).toEqual([
    paragraph([bold("2025-03-07T08:14:00Z"), plain(` ${synopsis}`)]),
  ]);
  expect(
    fromEvent?.sources.map((source) => [source.record_id, source.field]),
  ).toEqual(
    expect.arrayContaining([
      [event.record_id, "timeline.activity_synopsis_text"],
      [event.record_id, "timeline.activity_utc_text"],
    ]),
  );
  const synopsisSource = fromEvent?.sources.find(
    (source) => source.field === "timeline.activity_synopsis_text",
  );
  expect(synopsisSource?.text_sha256).toBe(
    sha256(new TextEncoder().encode(synopsis)),
  );
  expect(blocks.map((block) => block.text?.content ?? null)).toEqual(
    expect.arrayContaining([
      [paragraph("WS-207")],
      [
        paragraph([bold("Containment call")]),
        paragraph(noteBody[0], noteBody[1]),
      ],
    ]),
  );
  expect(
    blocks
      .filter((block) => block.kind === "image")
      .map((block) => block.image?.evidence_record_id),
  ).toEqual([attached]);
});

// Report builder Phase 8 exit 3 (Report Composition RC-FIX-120): a record
// copied into a text block and into a box changes; each change is offered
// when the deck opens and nothing changes until the analyst chooses; `Keep
// mine` holds until the next change; `Update` puts the text now; a deleted
// record is offered with `Keep mine` only.
test("text copied from a record that changes is offered when the deck opens, Keep mine holds until the next change, Update puts the text now, and a deleted record offers Keep mine only", async ({
  testActorPage: page,
}) => {
  test.setTimeout(240_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-CHANGES"),
    "Report builder change offers",
  );
  let host = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("rb-changes-host"),
    "host.display_name": "WS-207",
  });
  let note = await createViewRow(page, incidentId, notesViewSchemaId, {
    client_txn_id: uniqueTxn("rb-changes-note"),
    "note.title": "Scope",
  });
  const digest = (value: string) => sha256(new TextEncoder().encode(value));
  const hostSource = (value: string, target: string | null) => ({
    record_id: host.record_id,
    field: "host.display_name",
    text_sha256: digest(value),
    target,
  });
  const deckId = await seedDeck(page, incidentId, {
    title: "Host briefing",
    document: {
      schema_id: deckSchemaId,
      slides: [
        oneRowSlide("hosts", "Hosts", [
          {
            width: 6,
            blocks: [
              {
                ...textBlock("b_text", "WS-207"),
                sources: [hostSource("WS-207", null)],
              },
            ],
          },
          {
            width: 6,
            blocks: [
              {
                ...diagramBlock("b_map", 'flowchart LR\n  n1("WS-207")\n'),
                sources: [hostSource("WS-207", "n1")],
              },
            ],
          },
        ]),
        oneRowSlide("notes", "Notes", [
          {
            width: 12,
            blocks: [
              {
                ...textBlock("b_note", paragraph([bold("Scope")])),
                sources: [
                  {
                    record_id: note.record_id,
                    field: "note.title",
                    text_sha256: digest("Scope"),
                    target: null,
                  },
                ],
              },
            ],
          },
        ]),
      ],
    },
  });
  const rename = async (name: string) => {
    host = await patchRecord(page, host.record_id, {
      view_schema_id: hostsViewSchemaId,
      base_row_version: host.row_version,
      client_txn_id: uniqueTxn("rb-changes-rename"),
      changes: [{ field_key: "host.display_name", value: name }],
    });
  };
  const changed = (slideId: string) =>
    page.getByTestId(reportBuilderSlideTestId(slideId, "changed"));
  const marker = (blockId: string) =>
    page.getByTestId(reportBuilderBlockTestId(blockId, "changed"));
  const menu = page.getByRole("menu", { name: "Changed in the incident" });
  // Back to the deck list and in again: the deck opens anew and checks.
  const reopen = async () => {
    await expectSaveState(page, "saved", 30_000);
    await page.getByTestId(reportBuilderTestId("back")).click();
    await openDeck(page, deckId);
    await expect(slideOnCanvas(page)).toHaveAttribute(
      "data-slide-state",
      "drawn",
    );
  };

  await rename("WS-215");
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  await openDeck(page, deckId);
  await expect(changed("hosts")).toBeVisible();
  await expect(changed("hosts")).toHaveAccessibleName(
    "Changed in the incident",
  );
  await expect(changed("notes")).toHaveCount(0);
  await expect(marker("b_text")).toBeVisible();
  await expect(marker("b_map")).toBeVisible();
  // Nothing on the slide changed: the copy stays until the analyst chooses.
  await expect(slideOnCanvas(page).getByText("WS-207")).toHaveCount(2);
  expect(
    blockContent(await readDeck(page, incidentId, deckId), "b_text"),
  ).toEqual([paragraph("WS-207")]);

  // Keep mine on both: from the comparison the corner marker opens, and
  // from the ribbon.
  await marker("b_text").click();
  await expect(menu.getByRole("menuitem")).toHaveText([
    "Compare",
    "Update to “WS-215”",
    "Keep mine, not “WS-215”",
  ]);
  // Compare, which has focus as the menu opens, says that it opens the
  // block's controls; there the whole text now and the whole text Update
  // would put show with the removed word struck through and the added word
  // underlined, each named, in the text's own ink. Looking changes nothing.
  const compare = menu.getByRole("menuitem", { name: "Compare" });
  await expect(compare).toBeFocused();
  await expect(compare).toHaveAccessibleDescription(
    "Opens this block's controls in the drawer",
  );
  await page.keyboard.press("Enter");
  const comparison = page.getByTestId(
    reportBuilderTestId("changed-comparison"),
  );
  await expect(comparison).toBeVisible();
  await expect(
    comparison.getByRole("heading", { name: "Host “WS-215”" }),
  ).toBeVisible();
  const removed = comparison.getByRole("group", { name: "Removed" });
  const added = comparison.getByRole("group", { name: "Added" });
  await expect(removed).toHaveText(["WS-207"]);
  await expect(added).toHaveText(["WS-215"]);
  await expect(removed).toHaveCSS("text-decoration-line", "line-through");
  await expect(added).toHaveCSS("text-decoration-line", "underline");
  for (const mark of [removed, added]) {
    await expect(mark).toHaveCSS(
      "color",
      await mark
        .locator("xpath=..")
        .evaluate((text) => getComputedStyle(text).color),
    );
    await expectLocatorContrast(mark, "comparison-mark");
  }
  await expect(slideOnCanvas(page).getByText("WS-207")).toHaveCount(2);
  await expect(marker("b_text")).toBeVisible();
  // Keep mine from the drawer: the comparison leaves, the drawer stays and
  // takes focus at its heading.
  await comparison.getByRole("button", { name: "Keep mine" }).click();
  await expect(comparison).toHaveCount(0);
  await expect(marker("b_text")).toHaveCount(0);
  await expect(
    page
      .getByTestId(reportBuilderTestId("drawer"))
      .getByRole("heading", { name: "Text block" }),
  ).toBeFocused();
  await page.getByTestId(reportBuilderTestId("drawer-close")).click();
  await expect(slideOnCanvas(page).getByText("WS-207")).toHaveCount(2);
  await page.getByTestId(reportBuilderBlockTestId("b_map", "select")).click();
  await page.getByTestId(reportBuilderTestId("changed-menu")).click();
  await menu.getByRole("menuitem", { name: "Keep mine, not “WS-215”" }).click();
  await expect(changed("hosts")).toHaveCount(0);

  // After Keep mine there is no offer until the next change: the note's
  // change shows the check ran.
  note = await patchRecord(page, note.record_id, {
    view_schema_id: notesViewSchemaId,
    base_row_version: note.row_version,
    client_txn_id: uniqueTxn("rb-changes-note-title"),
    changes: [{ field_key: "note.title", value: "Scope and timing" }],
  });
  await reopen();
  await expect(changed("notes")).toBeVisible();
  await expect(changed("hosts")).toHaveCount(0);

  // Another change of the host is offered again; Update puts the name now.
  await rename("WS-301");
  await reopen();
  await expect(changed("hosts")).toBeVisible();
  await marker("b_text").click();
  await menu.getByRole("menuitem", { name: "Update to “WS-301”" }).click();
  // The drawing's box, from the comparison: its label now and after.
  await marker("b_map").click();
  await menu.getByRole("menuitem", { name: "Compare" }).click();
  await expect(comparison.locator(".rb-comparison-text")).toHaveText([
    "Label nowWS-207",
    "After UpdateWS-301",
  ]);
  await comparison.getByRole("button", { name: "Update" }).click();
  await expect(comparison).toHaveCount(0);
  await page.getByTestId(reportBuilderTestId("drawer-close")).click();
  await expect(changed("hosts")).toHaveCount(0);
  await expectSaveState(page, "saved", 30_000);
  let saved = await readDeck(page, incidentId, deckId);
  expect(blockContent(saved, "b_text")).toEqual([paragraph("WS-301")]);
  const map = saved.document.slides
    .flatMap(slideBlocks)
    .find((block) => block.block_id === "b_map");
  expect(map?.diagram?.mermaid).toContain("WS-301");
  expect(map?.diagram?.mermaid).not.toContain("WS-207");
  expect(map?.sources).toEqual([hostSource("WS-301", "n1")]);

  // A deleted record is offered with Keep mine only, which drops its entry.
  const deleted = await publicHttpOperation({
    body: {
      base_row_version: note.row_version,
      client_txn_id: uniqueTxn("rb-changes-note-delete"),
    },
    headers: await csrfHeaders(page),
    operationID: "deleteRecord",
    pathParameters: { record_id: note.record_id },
    request: atJsonOrigin(page.request, apiBase),
  });
  expect(deleted.ok).toBe(true);
  await reopen();
  await expect(changed("notes")).toBeVisible();
  await selectSlide(page, "notes");
  await marker("b_note").click();
  await expect(menu.getByRole("menuitem")).toHaveText([
    "Keep mine; the note is no longer in the incident",
  ]);
  await menu.getByRole("menuitem").click();
  await expect(changed("notes")).toHaveCount(0);
  await expectSaveState(page, "saved", 30_000);
  saved = await readDeck(page, incidentId, deckId);
  const kept = saved.document.slides
    .flatMap(slideBlocks)
    .find((block) => block.block_id === "b_note");
  expect(kept?.text?.content).toEqual([paragraph([bold("Scope")])]);
  expect(kept?.sources).toEqual([]);
});

// Report builder Phase 8 validation (BR-8.8, the Phase 4 covered-pixel test
// through the screen): a cover drawn on the canvas removes the pixels it
// covers, from the builder's picture and from the exported PDF.
test("a cover drawn over a screenshot's secret with the Cover tool removes its pixels from the builder's picture and from every image of the exported PDF", async ({
  testActorPage: page,
  browserScope,
  sessionTracker,
}, testInfo) => {
  test.setTimeout(300_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-COVER"),
    "Report builder covered pixels",
  );
  const secretArea = { x: 120, y: 30, w: 40, h: 40 };
  const png = screenshotPNG(200, 100, secretArea);
  const shot = await uploadScreenshot(page, incidentId, {
    title: "Token in a console",
    filename: "token.png",
    png,
  });
  const deckId = await seedDeck(page, incidentId, {
    title: "Token briefing",
    document: {
      schema_id: deckSchemaId,
      slides: [
        oneRowSlide("token", "Token", [
          {
            width: 12,
            blocks: [imageBlock("b_shot", shot, png, "Token in a console")],
          },
        ]),
      ],
    },
  });
  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  await openDeck(page, deckId);
  await expect(slideOnCanvas(page)).toHaveAttribute(
    "data-slide-state",
    "drawn",
  );
  // Before the cover the secret is drawn, which shows the check can see it.
  await expect
    .poll(() => drawnPixelsOf(page, secretColour))
    .toBe(secretArea.w * secretArea.h);

  await page.getByTestId(reportBuilderBlockTestId("b_shot", "select")).click();
  // Sample the thumbnail in the same render turn as the canvas, before
  // waiting for the network or the ordinary thumbnail typing delay.
  const canvasSlide = slideOnCanvas(page);
  const thumbnail = page.locator(".rb-slide-thumb [data-slide-state]");
  await expect(thumbnail).toHaveAttribute("data-slide-state", "drawn");
  await canvasSlide.evaluate((host, secret) => {
    const root = host.shadowRoot;
    const rail = document.querySelector(
      ".rb-slide-thumb [data-slide-state]",
    )?.shadowRoot;
    if (!root || !rail) throw new Error("slide roots missing");
    const sample = () => {
      if (!root.querySelector("canvas.pending-covers")) return;
      const picture = rail.querySelector("img,canvas");
      if (picture instanceof HTMLCanvasElement) {
        const pixels = picture
          .getContext("2d")
          ?.getImageData(secret.x, secret.y, secret.w, secret.h).data;
        if (pixels?.every((v, i) => v === (i % 4 === 3 ? 255 : 0))) {
          if (!host.hasAttribute("data-exposed"))
            host.setAttribute("data-covered", "yes");
          return;
        }
      }
      if (picture) host.setAttribute("data-exposed", "yes");
    };
    const observer = new MutationObserver(sample);
    observer.observe(root, { childList: true, subtree: true });
    observer.observe(rail, { childList: true, subtree: true });
    host.addEventListener("stop-sampling", () => observer.disconnect(), {
      once: true,
    });
  }, secretArea);
  const coverTool = page.getByTestId(reportBuilderTestId("image-cover"));
  await coverTool.click();
  await expect(coverTool).toHaveAttribute("aria-pressed", "true");
  const surface = page.getByTestId(reportBuilderTestId("image-draw"));
  const box = await surface.boundingBox();
  if (box === null) throw new Error("the picture is not drawn");
  // From 10 pixels outside the secret's corners, in the image's pixels.
  const at = (x: number, y: number) => ({
    x: box.x + (x / 200) * box.width,
    y: box.y + (y / 100) * box.height,
  });
  const from = at(secretArea.x - 10, secretArea.y - 10);
  const to = at(
    secretArea.x + secretArea.w + 10,
    secretArea.y + secretArea.h + 10,
  );
  await page.mouse.move(from.x, from.y);
  await page.mouse.down();
  await page.mouse.move(to.x, to.y, { steps: 8 });
  await page.mouse.up();
  await expect(canvasSlide).toHaveAttribute("data-covered", "yes");
  await expect(canvasSlide).not.toHaveAttribute("data-exposed", "yes");
  await canvasSlide.evaluate((host) =>
    host.dispatchEvent(new Event("stop-sampling")),
  );
  await expectSaveState(page, "saved", 30_000);
  const [cover] =
    slideBlocks(
      itemAt(
        (await readDeck(page, incidentId, deckId)).document.slides,
        0,
        "Slide",
      ),
    )[0]?.image?.covers ?? [];
  if (cover === undefined) throw new Error("no cover was drawn");
  expect(cover.x).toBeLessThanOrEqual(secretArea.x);
  expect(cover.y).toBeLessThanOrEqual(secretArea.y);
  expect(cover.x + cover.w).toBeGreaterThanOrEqual(secretArea.x + secretArea.w);
  expect(cover.y + cover.h).toBeGreaterThanOrEqual(secretArea.y + secretArea.h);

  // The builder draws the covered pixels removed, not a box over them.
  await expect.poll(() => drawnPixelsOf(page, secretColour)).toBe(0);
  expect(await drawnPixelsOf(page, [0, 0, 0])).toBeGreaterThanOrEqual(
    secretArea.w * secretArea.h,
  );
  expect(await drawnPixelsOf(page, firstBandColour)).toBeGreaterThan(0);

  await openBlockControls(page);
  const handles = page.locator("[data-crop-handle]");
  await expect(handles.first()).toBeVisible();
  await canvasSlide.evaluate((host) => {
    const root = host.shadowRoot;
    if (!root) throw new Error("no canvas root");
    const observer = new MutationObserver(() => {
      if (!root.querySelector("canvas.pending-covers")) return;
      host.setAttribute(
        "data-handles",
        document.querySelector("[data-crop-handle]") ? "kept" : "lost",
      );
      observer.disconnect();
    });
    observer.observe(root, { childList: true, subtree: true });
  });
  await page.getByTestId(reportBuilderTestId("crop-width")).fill("190");
  await expect(canvasSlide).toHaveAttribute("data-handles", "kept");
  await expect(handles.first()).toBeVisible();
  await expectSaveState(page, "saved", 30_000);
  const result = await exportPdf(page, "slides");
  const exported = itemAt(
    await listDeckExports(page, incidentId, deckId),
    0,
    "Export",
  );
  const pdf = await downloadExport(page, result, exported.export_id, testInfo);
  const images = await pdfRGBImages(pdf);
  // The screenshot is in the PDF: its first band shows, and so does the cover.
  expect(
    images.some((image) => pixelsOfColour(image.rgb, firstBandColour) > 0),
  ).toBe(true);
  expect(
    images.some(
      (image) =>
        pixelsOfColour(image.rgb, [0, 0, 0]) >= secretArea.w * secretArea.h,
    ),
  ).toBe(true);
  for (const image of images)
    expect(pixelsOfColour(image.rgb, secretColour)).toBe(0);

  const viewer = await createIncidentMemberUser(page, incidentId, {
    email: uniqueEmail("rb-image-viewer"),
    display_name: "Image viewer",
    initial_password: "ReportBuilderFixture!234",
    role: "viewer",
    is_deployment_admin: false,
    mfa_required: false,
  });
  const other = await openIncidentAsTrackedUser(browserScope, sessionTracker, {
    createdBy: "Report builder image access",
    email: viewer.email,
    incidentId,
    password: viewer.initial_password,
    purpose: "Viewer loses incident access",
    userId: viewer.user_id,
  });
  try {
    await openReportBuilder(other);
    await openDeck(other, deckId);
    const pictures = other.locator(".image .frame img, .image .frame canvas");
    await expect(pictures.first()).toBeVisible();
    // The delete returns 204 with no JSON envelope.
    const path = buildHTTPOperationPath("deleteIncidentMembership", {
      incident_id: incidentId,
      user_id: viewer.user_id,
    });
    const removal = await page.request.delete(apiBase + path, {
      headers: await csrfHeaders(page),
      data: { base_membership_version: 1 },
    });
    expect(removal.status()).toBe(204);
    await expect(pictures).toHaveCount(0);
  } finally {
    await browserScope.closeContext(other.context());
  }
});

// The words of the stepped slide below, one for each part of it.
const steppedWords = [
  "Alpha",
  "Bravo",
  "India",
  "Delta",
  "Echo",
  "Foxtrot",
  "Golf",
  "Hotel",
  "Kilo",
] as const;

/** Which of `steppedWords` the text shows, joined without its spaces. */
const wordsIn = (text: string) =>
  steppedWords.filter((word) => text.replace(/\s/g, "").includes(word));

/** The text Present shows now: what is drawn and not hidden. */
const presentedText = (page: Page) =>
  page
    .getByTestId(reportBuilderTestId("presenting"))
    .locator("[data-slide-state]")
    .evaluate((host) => {
      const root = host.shadowRoot;
      if (root === null) throw new Error("presenting draws nothing");
      let text = "";
      const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
      for (let node = walker.nextNode(); node; node = walker.nextNode()) {
        const parent = node.parentElement;
        if (parent?.checkVisibility({ visibilityProperty: true }))
          text += node.textContent ?? "";
      }
      return text;
    });

// Report builder Phase 8 exit 3 (Report Composition RC-FIX-122): stepped
// blocks, a stepped mark and stepped boxes whose arrows have no step show the
// same parts at each step in Present and in the PDF with one page per step,
// and an arrow shows only once both of its ends do.
test("Present and the PDF with one page per step show the same stepped blocks, mark, boxes and arrows at each step, and no arrow before both of its ends", async ({
  testActorPage: page,
}, testInfo) => {
  test.setTimeout(300_000);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB-STEPS"),
    "Report builder steps",
  );
  const png = screenshotPNG(400, 200);
  const shot = await uploadScreenshot(page, incidentId, {
    title: "Console",
    filename: "console.png",
    png,
  });
  const image = imageBlock("b_shot", shot, png, "Console");
  const flow = diagramBlock(
    "b_flow",
    "flowchart LR\n  a[Delta] -->|Golf| b[Echo]\n  b -->|Hotel| c[Foxtrot]\n  a -->|Kilo| c\n",
  );
  if (image.image === null || flow.diagram === null)
    throw new Error("blocks without bodies");
  const deckId = await seedDeck(page, incidentId, {
    title: "Stepped briefing",
    document: {
      schema_id: deckSchemaId,
      slides: [
        {
          slide_id: "stepped",
          title: "Steps",
          notes: "",
          rows: [
            {
              height: null,
              columns: [
                {
                  width: 6,
                  blocks: [
                    textBlock("b_alpha", "Alpha"),
                    { ...textBlock("b_bravo", "Bravo"), step: 1 },
                  ],
                },
                {
                  width: 6,
                  blocks: [
                    {
                      ...image,
                      image: {
                        ...image.image,
                        marks: [
                          {
                            kind: "label",
                            step: 2,
                            color: "navy",
                            x: 20,
                            y: 20,
                            w: 200,
                            h: 0,
                            text: "India",
                          },
                        ],
                      },
                    },
                  ],
                },
              ],
            },
            {
              height: null,
              columns: [
                {
                  width: 12,
                  blocks: [
                    {
                      ...flow,
                      diagram: {
                        ...flow.diagram,
                        // The arrows have no step of their own.
                        reveals: [
                          { step: 1, boxes: ["b"], arrows: [] },
                          { step: 3, boxes: ["c"], arrows: [] },
                        ],
                      },
                    },
                  ],
                },
              ],
            },
          ],
        },
      ],
    },
  });
  // Derived from the slide, not from either drawing: an arrow waits for
  // both of its ends.
  const expected = [
    ["Alpha", "Delta"],
    ["Alpha", "Bravo", "Delta", "Echo", "Golf"],
    ["Alpha", "Bravo", "India", "Delta", "Echo", "Golf"],
    [...steppedWords],
  ];

  await openIncidentFromLanding(page, incidentId);
  await openReportBuilder(page);
  await openDeck(page, deckId);
  await expect(slideOnCanvas(page)).toHaveAttribute(
    "data-slide-state",
    "drawn",
  );
  await page.getByTestId(reportBuilderTestId("present")).click();
  const presenting = page.getByTestId(reportBuilderTestId("presenting"));
  await expect(presenting).toBeFocused();
  const presented: string[][] = [];
  for (const [index] of expected.entries()) {
    if (index > 0) await page.keyboard.press("ArrowRight");
    await expect(presenting.locator("[data-slide-state]")).toHaveAttribute(
      "data-slide-state",
      "drawn",
    );
    // The drawn step is the one Present moved to.
    await expect
      .poll(async () => wordsIn(await presentedText(page)))
      .toEqual(expected[index]);
    presented.push(wordsIn(await presentedText(page)));
  }
  await page.keyboard.press("Escape");
  await expect(presenting).toHaveCount(0);

  const result = await exportPdf(page, "steps");
  const exported = itemAt(
    await listDeckExports(page, incidentId, deckId),
    0,
    "Export",
  );
  expect(exported.page_count).toBe(expected.length);
  const pdf = await downloadExport(page, result, exported.export_id, testInfo);
  const printed = pdfPageTexts(pdf).map(wordsIn);
  expect(printed).toEqual(expected);
  expect(printed).toEqual(presented);
});
