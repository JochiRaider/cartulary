import {
  gridShellTestId,
  workbookFilterPopoverTriggerTestId,
  workbookSortMenuTriggerTestId,
} from "@cartulary/ui-contracts";
import { hostsViewSchemaId } from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { createIncident } from "./support/incidents/fixtures";
import { uniqueIncidentKey } from "./support/runtime/fixtureIdentity";
import {
  viewportLayoutSettles,
  viewportSettlesAt,
} from "./support/runtime/viewportLayout";
import { seed } from "./support/workbook/queryBrowsing";
import { expectQuerySummaryGeometry } from "./support/workbook/querySummary";
import {
  createSavedView,
  selectSavedView,
} from "./support/workbook/savedViews";

/** Hosts with more rows than a window shows, sorted by three fields. */
async function openSortedHosts(page: Page, actorId: string) {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("query-strip"),
    "Query strip layout",
  );
  await seed(page, incidentId, hostsViewSchemaId, 48, actorId);
  const saved = await createSavedView(page, incidentId, {
    display_name: "Three sorts",
    query_json: {
      sort: [
        { direction: "asc", field_key: "host.hostname" },
        { direction: "desc", field_key: "host.display_name" },
        { direction: "asc", field_key: "host.host_state" },
      ],
    },
    view_schema_id: hostsViewSchemaId,
  });
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(hostsViewSchemaId)}`,
  );
  await selectSavedView(page, hostsViewSchemaId, saved.saved_view_id);
  await expect(chips(page).getByRole("button")).toHaveCount(3);
}

const chips = (page: Page) =>
  page.getByRole("toolbar", { name: "Active query chips" });

test("a grid at its end stays there when the window grows and the query strip appears", async ({
  page,
  testActor,
}) => {
  await viewportSettlesAt(page, { height: 900, width: 1440 });
  await openSortedHosts(page, testActor.user_id);
  const grid = page
    .getByTestId(gridShellTestId(hostsViewSchemaId))
    .getByRole("grid");
  const fromEnd = () =>
    grid.evaluate(
      (element) =>
        element.scrollHeight - element.clientHeight - element.scrollTop,
    );
  // Without scroll anchoring the browser cannot repair a second layout.
  for (const anchor of ["none", "auto"]) {
    for (let round = 0; round < 3; round += 1) {
      await viewportSettlesAt(page, { height: 640, width: 768 });
      await expect(chips(page)).toHaveCount(0);
      await grid.evaluate((element, value) => {
        element.style.overflowAnchor = value;
        element.scrollTop = element.scrollHeight;
      }, anchor);
      await expect.poll(fromEnd).toBeLessThanOrEqual(1);
      await viewportSettlesAt(page, { height: 900, width: 1440 });
      await expect(chips(page)).toBeVisible();
      expect(
        await fromEnd(),
        `distance from the end with scroll anchoring ${anchor}`,
      ).toBeLessThanOrEqual(1);
    }
  }
});

test("the query strip shows the chips of its band at every width and zoom and hands on their focus", async ({
  page,
  testActor,
}) => {
  await viewportSettlesAt(page, { height: 900, width: 1440 });
  await openSortedHosts(page, testActor.user_id);
  // The strip follows the width the shell reads: the window's, divided by a
  // zoom of the page.
  for (const [width, zoom, capacity] of [
    [1280, "", 3],
    [1279, "", 2],
    [1024, "", 2],
    [1023, "", 0],
    [1600, "125%", 3],
    [1598, "125%", 2],
    [1280, "125%", 2],
    [1278, "125%", 0],
  ] as const) {
    await viewportSettlesAt(page, { height: 900, width });
    await page.evaluate((value) => {
      document.documentElement.style.zoom = value;
    }, zoom);
    await viewportLayoutSettles(page);
    await expectQuerySummaryGeometry(page, capacity);
  }
  await page.evaluate(() => {
    document.documentElement.style.zoom = "";
  });
  // A chip that leaves the strip with focus hands it to the control that
  // holds the entry now.
  for (const [width, chip, holder] of [
    [1100, 2, workbookSortMenuTriggerTestId(hostsViewSchemaId)],
    [768, 0, workbookFilterPopoverTriggerTestId(hostsViewSchemaId)],
  ] as const) {
    await viewportSettlesAt(page, { height: 900, width: 1440 });
    await chips(page).getByRole("button").first().focus();
    for (let step = 0; step < chip; step += 1)
      await page.keyboard.press("ArrowRight");
    await expect(chips(page).getByRole("button").nth(chip)).toBeFocused();
    await viewportSettlesAt(page, { height: 900, width });
    await expect(page.getByTestId(holder)).toBeFocused();
  }
  // The arrows stay on the chips that show.
  await viewportSettlesAt(page, { height: 900, width: 1100 });
  const shown = chips(page).getByRole("button");
  await shown.first().focus();
  await page.keyboard.press("End");
  await expect(shown.nth(1)).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await expect(shown.first()).toBeFocused();
});
