import {
  reportBuilderBlockTestId,
  reportBuilderDeckTestId,
  reportBuilderDrawingPartTestId,
  reportBuilderImagePartTestId,
  reportBuilderRecordTestId,
  reportBuilderSlideTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import { timelineViewSchemaId } from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { expect } from "./fixtures";
import { createIncident } from "./support/incidents/fixtures";
import {
  expectSaveState,
  openBlockControls,
  openDeck,
  openReportBuilder,
  selectSlide,
  slideOnCanvas,
} from "./support/reportBuilder/builder";
import {
  deckSchemaId,
  diagramBlock,
  imageBlock,
  oneRowSlide,
  seedDeck,
  textBlock,
} from "./support/reportBuilder/decks";
import {
  screenshotPNG,
  uploadScreenshot,
} from "./support/reportBuilder/screenshots";
import { navigateVisualApplication } from "./support/runtime/applicationReadiness";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { assertViewportVisualRegression } from "./support/visual/capture";
import { test } from "./support/visual/fixtures";
import { createViewRow } from "./support/workbook/query";

/** The canvas and every thumbnail in the slide rail are drawn. */
async function expectSlideDrawn(page: Page) {
  await expect(slideOnCanvas(page)).toHaveAttribute(
    "data-slide-state",
    "drawn",
  );
  for (const slideId of ["seen", "spread", "next"])
    await expect(
      page
        .getByTestId(reportBuilderSlideTestId(slideId))
        .locator("[data-slide-state]"),
    ).toHaveAttribute("data-slide-state", "drawn");
}

test("Capture the report builder deck list, an open deck with text, a diagram and a screenshot, the diagram drawer, drawing editing, the Incident panel, and marks and a cover on a selected screenshot beside a dimmed block at the deterministic desktop viewport.", async ({
  page,
}) => {
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RBVISUAL"),
    "Report builder visual",
  );
  const screenshotFile = screenshotPNG(640, 360);
  const screenshot = await uploadScreenshot(page, incidentId, {
    title: "Phishing login page",
    filename: "phishing-login-page.png",
    png: screenshotFile,
  });
  const events = [
    ["2025-03-07T08:14:00Z", "Phishing email delivered to 14 mailboxes"],
    ["2025-03-07T08:31:00Z", "Password entered on the phishing page"],
    ["2025-03-07T09:02:00Z", "Sign-in to the workstation from a new country"],
  ] as const;
  const created = await Promise.all(
    events.map(([time, synopsis], index) =>
      createViewRow(page, incidentId, timelineViewSchemaId, {
        client_txn_id: uniqueTxn(`rb-visual-event-${index}`),
        "timeline.activity_utc_text": time,
        "timeline.activity_synopsis_text": synopsis,
      }),
    ),
  );
  const firstEvent = created[0];
  if (firstEvent === undefined) throw new Error("no event created");
  await seedDeck(page, incidentId, {
    title: "Containment notes",
    document: {
      schema_id: deckSchemaId,
      slides: [
        oneRowSlide("notes", "Containment", [
          {
            width: 12,
            blocks: [textBlock("notes_text", "Accounts reset.")],
          },
        ]),
      ],
    },
  });
  const deckId = await seedDeck(page, incidentId, {
    title: "Phishing briefing",
    document: {
      schema_id: deckSchemaId,
      slides: [
        oneRowSlide("seen", "What we saw", [
          {
            width: 5,
            blocks: [
              textBlock(
                "seen_text",
                "Two accounts opened the link. One entered a password.",
              ),
            ],
          },
          {
            width: 7,
            blocks: [
              imageBlock(
                "seen_image",
                screenshot,
                screenshotFile,
                "The phishing login page",
              ),
            ],
          },
        ]),
        oneRowSlide("spread", "How it spread", [
          {
            width: 12,
            blocks: [
              diagramBlock(
                "spread_diagram",
                "flowchart LR\n  Mailbox --> Workstation\n  Workstation --> Fileserver\n",
              ),
            ],
          },
        ]),
        oneRowSlide("next", "Next steps", [
          {
            width: 12,
            blocks: [textBlock("next_text", "Contain, eradicate, recover.")],
          },
        ]),
      ],
    },
  });

  // The deck list: both decks, newest first.
  await navigateVisualApplication(page, `/?incident_id=${incidentId}`);
  await openReportBuilder(page);
  await expect(
    page.getByTestId(reportBuilderDeckTestId(deckId, "open")),
  ).toBeVisible();
  await assertViewportVisualRegression(page, "report-builder-deck-list");

  // An open deck: the first slide's text and screenshot on the canvas.
  await openDeck(page, deckId);
  await expectSaveState(page, "saved");
  await expectSlideDrawn(page);
  await assertViewportVisualRegression(page, "report-builder-open-deck");

  // The diagram drawer: Mermaid text beside the slide that draws it.
  await selectSlide(page, "spread");
  await page
    .getByTestId(reportBuilderBlockTestId("spread_diagram", "select"))
    .click();
  await openBlockControls(page);
  // The text field is a module of its own, so the capture waits for it.
  await expect(
    page.getByTestId(reportBuilderTestId("diagram-text")),
  ).toBeVisible();
  await expect(
    slideOnCanvas(page).getByText("Fileserver", { exact: true }).first(),
  ).toBeVisible();
  await expectSlideDrawn(page);
  await assertViewportVisualRegression(page, "report-builder-diagram-drawer");

  // Drawing editing: the flowchart chosen again shows a control on each box
  // and arrow, and the ribbon its drawing tools.
  await page
    .getByTestId(reportBuilderBlockTestId("spread_diagram", "select"))
    .click();
  const firstBox = page.getByTestId(
    reportBuilderDrawingPartTestId("spread_diagram", "box", "Mailbox"),
  );
  await expect(firstBox).toBeFocused();
  await expect(
    page.getByTestId(reportBuilderTestId("drawing-add-box")),
  ).toBeVisible();
  await assertViewportVisualRegression(page, "report-builder-drawing");

  // The Incident panel on the first slide: the incident's events.
  await page.getByTestId(reportBuilderTestId("drawing-done")).click();
  await selectSlide(page, "seen");
  await page.getByTestId(reportBuilderTestId("incident-open")).click();
  const results = page.getByTestId(reportBuilderTestId("incident-results"));
  await expect(
    results.getByTestId(reportBuilderRecordTestId(firstEvent.record_id)),
  ).toBeVisible();
  await expect(results.locator(".rb-record")).toHaveCount(events.length);
  await expectSlideDrawn(page);
  await assertViewportVisualRegression(page, "report-builder-incident-panel");

  // Marks and a cover drawn on the screenshot from the keyboard, a label
  // shown from step 1, and the text beside it dimmed: the selected label
  // shows its handle and step, and the ribbon the image tools.
  await page.getByTestId(reportBuilderTestId("drawer-close")).click();
  await page
    .getByTestId(reportBuilderBlockTestId("seen_text", "select"))
    .click();
  await page.getByTestId(reportBuilderTestId("dim")).click();
  await expectSaveState(page, "saved");
  await page
    .getByTestId(reportBuilderBlockTestId("seen_image", "select"))
    .click();
  const part = (kind: "mark" | "cover", index: number) =>
    page.getByTestId(reportBuilderImagePartTestId("seen_image", kind, index));
  const add = async (
    tool: "image-highlight" | "image-label" | "image-cover",
  ) => {
    // Image tools become available after the selected grid is verified.
    // Programmatic focus can reach an aria-disabled button before then.
    const button = page.getByTestId(reportBuilderTestId(tool));
    await expect(button).toBeEnabled();
    await button.focus();
    await page.keyboard.press("Enter");
  };
  // Delete removes the selected mark, and the picture is as it was.
  await add("image-highlight");
  await expect(part("mark", 0)).toBeFocused();
  await page.getByTestId(reportBuilderTestId("image-delete")).click();
  await expect(part("mark", 0)).toHaveCount(0);
  await add("image-highlight");
  await expect(part("mark", 0)).toBeFocused();
  await page.getByTestId(reportBuilderTestId("image-color")).click();
  await page.getByRole("menuitemradio", { name: "Blue" }).click();
  await add("image-label");
  const words = page.getByTestId(reportBuilderTestId("image-label-input"));
  await expect(words).toBeFocused();
  await words.fill("Login form");
  await words.press("Enter");
  await expect(part("mark", 1)).toBeFocused();
  // Up above the highlight, and shown from step 1.
  await page.keyboard.press("Shift+ArrowUp");
  await page.keyboard.press("Shift+ArrowUp");
  await page.getByTestId(reportBuilderTestId("image-step")).click();
  await page.getByRole("menuitemradio", { name: "Step 1" }).click();
  await add("image-cover");
  await expect(part("cover", 0)).toBeFocused();
  for (let move = 0; move < 3; move += 1)
    await page.keyboard.press("Shift+ArrowRight");
  await expect(part("cover", 0)).toHaveAttribute(
    "aria-label",
    "Cover 1, 160 by 90 pixels at 420, 135",
  );
  await part("mark", 1).focus();
  await expectSaveState(page, "saved");
  await expectSlideDrawn(page);
  await assertViewportVisualRegression(page, "report-builder-image-marks");
});
