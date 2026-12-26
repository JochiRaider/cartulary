import assert from "node:assert/strict";
import {
  reportBuilderBlockTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import type { Page } from "@playwright/test";
import { expect } from "./fixtures";
import { seedBeaconBriefing } from "./support/reportBuilder/beaconBriefing";
import {
  expectSaveState,
  openDeck,
  openReportBuilder,
  selectSlide,
  slideOnCanvas,
} from "./support/reportBuilder/builder";
import {
  type BuilderCorpus,
  type CorpusWorker,
  corpusFixture,
} from "./support/reportBuilder/corpus";
import { copyAndDim } from "./support/reportBuilder/dimCopy";
import { draftMap, seedMap } from "./support/reportBuilder/draftMap";
import { expectations } from "./support/reportBuilder/expectations";
import { seedIncident } from "./support/reportBuilder/incidentSeed";
import { expectPicture } from "./support/reportBuilder/pictures";
import { replaceScreenshotFile } from "./support/reportBuilder/screenshots";
import { navigateVisualApplication } from "./support/runtime/applicationReadiness";
import { assertViewportVisualRegression } from "./support/visual/capture";
import { test as base } from "./support/visual/fixtures";

const test = base.extend<Record<never, never>, CorpusWorker>(corpusFixture);

test.use({ runtimeErrors: "reject" });
test.use({ viewport: { width: 1440, height: 900 } });

async function enterBuilder(page: Page, incidentId: string, deck: string) {
  await navigateVisualApplication(page, `/?incident_id=${incidentId}`);
  await openReportBuilder(page);
  await openDeck(page, deck);
  await expectSaveState(page, "saved");
}
async function ready(page: Page) {
  const rail = page.getByTestId(reportBuilderTestId("slide-list"));
  const selected = rail.locator('button[aria-current="true"]');
  await selected.focus();
  await expect(selected).toBeFocused();
  await expect(slideOnCanvas(page)).toHaveAttribute(
    "data-slide-state",
    "drawn",
  );
  await expect(
    rail.locator('[data-slide-state]:not([data-slide-state="drawn"])'),
  ).toHaveCount(0);
}

async function table(page: Page, corpus: BuilderCorpus) {
  const seed = await seedIncident(page, corpus, "identity", {
    decks: ["walkthrough"],
  });
  const { walkthrough } = expectations(corpus);

  await enterBuilder(page, seed.incidentId, seed.deck("walkthrough"));
  await selectSlide(page, "turning-point");
  await ready(page);
  return walkthrough.covered_table;
}

test("Capture the covered sign-in table on the briefing canvas", async ({
  page,
  corpus,
}) => {
  const expected = await table(page, corpus);
  await expectPicture(slideOnCanvas(page).locator("img"), {
    size: expected.embedded_size,
    black: expected.opaque_black_rect_in_cropped_image,
    absent: expected.probe_original_rgb,
  });
  await assertViewportVisualRegression(page, "report-builder-covered-table");
});

test("Capture the file replacement warning before adopting the new evidence", async ({
  page,
  corpus,
}) => {
  const seed = await seedIncident(page, corpus, "identity", {
    decks: ["walkthrough"],
  });
  const file = expectations(corpus).walkthrough.replacement.file;
  const original = seed.images.get("sign-ins.png");
  assert(original);
  await replaceScreenshotFile(page, seed.incidentId, original.id, {
    filename: file,
    png: corpus.read("identity/images/" + file),
  });
  await enterBuilder(page, seed.incidentId, seed.deck("walkthrough"));
  await selectSlide(page, "turning-point");
  await ready(page);
  await expect(
    page.getByTestId(reportBuilderBlockTestId("covered-table", "use-new-file")),
  ).toBeVisible();
  await expect(slideOnCanvas(page).locator("img")).toHaveCount(0);
  await assertViewportVisualRegression(page, "report-builder-replaced-file");
});
test("Capture the map drafted from the identity briefing events", async ({
  page,
  corpus,
}) => {
  const seed = await seedMap(page, corpus);
  await enterBuilder(page, seed.incidentId, seed.id);
  await draftMap(page, seed, expectations(corpus).map.selection);
  await ready(page);
  await expect(
    slideOnCanvas(page).locator(".diagram svg.drawing"),
  ).toBeVisible();
  await assertViewportVisualRegression(page, "report-builder-drafted-map");
});
test("Capture the story map copy with one workstation selected and the rest dimmed", async ({
  page,
  corpus,
}) => {
  const { incidentId, id } = await seedBeaconBriefing(page, corpus);
  await enterBuilder(page, incidentId, id);
  await copyAndDim(page, incidentId, id, {
    selected: expectations(corpus).story.selected_box,
    steps: 1,
  });
  await ready(page);
  await assertViewportVisualRegression(page, "report-builder-dimmed-copy");
});
