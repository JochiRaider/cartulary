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
  openText,
  selectSlide,
  slideOnCanvas,
  textEditor,
  textTool,
} from "./support/reportBuilder/builder";
import { codeDeck, codeSlides } from "./support/reportBuilder/codeDeck";
import {
  type BuilderCorpus,
  type CorpusWorker,
  corpusFixture,
} from "./support/reportBuilder/corpus";
import {
  badge,
  bold,
  bullets,
  cell,
  code,
  deckSchemaId,
  numbers,
  oneRowSlide,
  paragraph,
  plain,
  seedDeck,
  strip,
  swatch,
  table as tableNode,
  textBlock,
} from "./support/reportBuilder/decks";
import { copyAndDim } from "./support/reportBuilder/dimCopy";
import { draftMap, seedMap } from "./support/reportBuilder/draftMap";
import { expectations } from "./support/reportBuilder/expectations";
import { seedIncident } from "./support/reportBuilder/incidentSeed";
import { expectPicture } from "./support/reportBuilder/pictures";
import { replaceScreenshotFile } from "./support/reportBuilder/screenshots";
import { symbolsDeck } from "./support/reportBuilder/symbolsDeck";
import { navigateVisualApplication } from "./support/runtime/applicationReadiness";
import { assertViewportVisualRegression } from "./support/visual/capture";
import { test as base } from "./support/visual/fixtures";

const test = base.extend<Record<never, never>, CorpusWorker>(corpusFixture);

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

// The deck's own font files draw every character here, the crossed box for
// one no file holds among them; the functional row reads the files by name.
test("Capture a slide of symbols, emoji and characters no deck font holds on the canvas", async ({
  page,
  corpus,
}) => {
  const { incidentId } = await seedIncident(page, corpus, "story", {});
  const deck = await seedDeck(page, incidentId, {
    title: "Symbols",
    document: symbolsDeck(),
  });
  await enterBuilder(page, incidentId, deck);
  await selectSlide(page, "s_symbols");
  await ready(page);
  await expect(slideOnCanvas(page).locator(".diagram svg.drawing")).toHaveCount(
    1,
  );
  await assertViewportVisualRegression(page, "report-builder-symbols");
});

// A code block in each language a block may name, and one that names none:
// the slide kit's inks on the code fill. The functional row reads each
// token's class and ink.
test("Capture a code block in each language on the canvas", async ({
  page,
  corpus,
}) => {
  const { incidentId } = await seedIncident(page, corpus, "story", {});
  const deck = await seedDeck(page, incidentId, {
    title: "Colored code",
    document: codeDeck(),
  });
  await enterBuilder(page, incidentId, deck);
  for (const { slideId, samples } of codeSlides) {
    await selectSlide(page, slideId);
    await ready(page);
    await expect(slideOnCanvas(page).locator("pre").first()).toHaveText(
      samples[0].text,
    );
    await assertViewportVisualRegression(
      page,
      slideId === "s_commands"
        ? "report-builder-code-commands"
        : "report-builder-code-records",
    );
  }
});

// The editor on the slide, drawn as the slide draws the text, with the most
// tools one place in the text has: the caret is in a badge in a numbered
// list. The functional rows measure that no character moves.
test("Capture text with its tools while it is edited on the canvas", async ({
  page,
  corpus,
}) => {
  const { incidentId } = await seedIncident(page, corpus, "story", {});
  const deck = await seedDeck(page, incidentId, {
    title: "Next steps",
    document: {
      schema_id: deckSchemaId,
      slides: [
        oneRowSlide("s_steps", "The account is contained", [
          {
            width: 7,
            blocks: [
              textBlock(
                "b_steps",
                strip("Contained", "navy"),
                paragraph([
                  plain("The attacker signed in to "),
                  bold("one mailbox"),
                  plain(" and ran "),
                  code("New-InboxRule"),
                  plain("."),
                ]),
                bullets("Password reset", [
                  swatch("Host", "blue"),
                  plain(" isolated"),
                ]),
                numbers(3, "Review the consent log", [
                  plain("Remove the grant "),
                  badge("Today", "red"),
                ]),
              ),
            ],
          },
          { width: 5, blocks: [textBlock("b_owner", "Owner: identity team")] },
        ]),
      ],
    },
  });
  await enterBuilder(page, incidentId, deck);
  await ready(page);
  await openText(page, "b_steps");
  await page.keyboard.press("ArrowLeft");
  for (const tool of ["text-numbers", "text-badge"] as const)
    await expect(textTool(page, tool)).toHaveAttribute("aria-pressed", "true");
  await expect(textTool(page, "text-color")).toBeVisible();
  await expect(textTool(page, "text-start")).toHaveValue("3");
  await assertViewportVisualRegression(page, "report-builder-text-edit");
});

// A table on the slide while it is edited: headings, a badge, a swatch, a
// cell of two lines and an empty one, two whole cells selected, and the tools
// a table has.
test("Capture a table with two selected cells and its tools while it is edited on the canvas", async ({
  page,
  corpus,
}) => {
  const { incidentId } = await seedIncident(page, corpus, "story", {});
  const deck = await seedDeck(page, incidentId, {
    title: "Hosts",
    document: {
      schema_id: deckSchemaId,
      slides: [
        oneRowSlide("s_hosts", "Three hosts were reached", [
          {
            width: 9,
            blocks: [
              textBlock(
                "b_hosts",
                tableNode(
                  [
                    ["Host", "State", "What was seen"],
                    [
                      "WS-12",
                      cell([badge("Compromised", "red")]),
                      cell([
                        plain("An encoded command: "),
                        code("powershell -enc"),
                      ]),
                    ],
                    [
                      "SRV-DC-01",
                      cell([swatch("Contained", "blue")]),
                      cell("Two sign-ins from WS-12", "No new service"),
                    ],
                    ["WS-14", "", ""],
                  ],
                  { header: true, widths: [20, 25, 55] },
                ),
              ),
            ],
          },
          { width: 3, blocks: [textBlock("b_owner", "Owner: endpoint team")] },
        ]),
      ],
    },
  });
  await enterBuilder(page, incidentId, deck);
  await ready(page);
  await openText(page, "b_hosts");
  await page.keyboard.press("Shift+ArrowLeft");
  await expect(textEditor(page).locator(".selectedCell")).toHaveCount(2);
  await expect(textTool(page, "text-table")).toHaveAttribute(
    "aria-pressed",
    "true",
  );
  // The field shows the column that the selection ends in.
  await expect(textTool(page, "text-column-width")).toHaveValue("25");
  await assertViewportVisualRegression(page, "report-builder-table-edit");
});
