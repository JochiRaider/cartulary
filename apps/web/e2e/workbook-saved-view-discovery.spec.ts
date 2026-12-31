import {
  draftCellTestId,
  gridGroupingSelectTestId,
  gridSortHeaderTestId,
  savedViewOptionTestId,
  savedViewSelectorTestId,
  timelineInspectorTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import {
  notesViewSchemaId,
  requireViewContract,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import { expect, test } from "./fixtures";
import { createIncident } from "./support/incidents/fixtures";
import { responseBarrier } from "./support/runtime/cleanup";
import { uniqueIncidentKey } from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import {
  awaitResponseBarrier,
  installOwnedRoute,
} from "./support/transport/requestInterception";
import { createSavedView } from "./support/workbook/savedViews";

test("Saved-view discovery publishes bounded pages and preserves addressed selection through delayed reads and retry", async ({
  page,
}) => {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("SVD"),
    "Saved-view bounded discovery",
  );
  const startup = await createSavedView(page, incident, {
    display_name: "Startup selected outside discovery page",
    scope: "private",
    view_schema_id: timelineViewSchemaId,
    query_json: { sort: [], filters: [] },
    layout_json: {},
  });
  for (let batch = 0; batch < 6; batch++) {
    await Promise.all(
      Array.from({ length: batch === 5 ? 2 : 10 }, (_, i) =>
        createSavedView(page, incident, {
          display_name: `Discovery ${batch * 10 + i} — a long analyst configuration label`,
          scope: "shared",
          view_schema_id: timelineViewSchemaId,
          query_json: {
            sort: [],
            filters: [],
            group_by: "timeline.capture_state",
          },
          layout_json: {
            layout_schema_id: "cartulary.layout.v2",
            frozen_through_field_key: null,
            column_order: requireViewContract(timelineViewSchemaId).fields.map(
              (field) => field.fieldKey,
            ),
            column_widths: [],
            hidden_field_keys: ["timeline.analyst_text"],
          },
        }),
      ),
    );
  }
  // Newer unrelated schema entries cannot consume the active schema's page.
  await Promise.all(
    Array.from({ length: 8 }, (_, i) =>
      createSavedView(page, incident, {
        display_name: `Notes ${i}`,
        scope: "private",
        view_schema_id: notesViewSchemaId,
        query_json: { sort: [], filters: [] },
        layout_json: {},
      }),
    ),
  );
  const first = responseBarrier(page);
  const nextRead = responseBarrier(page);
  const retryFailure = responseBarrier(page);
  const later = responseBarrier(page);
  let firstPending = false;
  let nextPending = false;
  let retryFailurePending = false;
  let laterPending = false;
  let continuationAttempts = 0;
  const requests: URL[] = [];
  await installOwnedRoute(
    page,
    new RegExp(`/api/v1/incidents/${incident}/saved-views(?:\\?|$)`),
    async (route) => {
      if (route.request().method() !== "GET") {
        await route.continue();
        return;
      }
      const url = new URL(route.request().url());
      requests.push(url);
      expect(url.searchParams.get("view_schema_id")).toBe(timelineViewSchemaId);
      expect(url.searchParams.get("limit")).toBe("50");
      if (requests.length === 1) {
        const response = await route.fetch();
        firstPending = true;
        if (!(await awaitResponseBarrier(route, first.promise))) return;
        await route.fulfill({ response });
        return;
      }
      if (url.searchParams.has("cursor_token")) {
        continuationAttempts++;
        if (continuationAttempts === 1) {
          nextPending = true;
          if (!(await awaitResponseBarrier(route, nextRead.promise))) return;
          await route.fulfill({
            status: 500,
            contentType: "application/json",
            body: JSON.stringify({
              error: {
                code: "internal_error",
                status: 500,
                message: "Discovery temporarily unavailable",
                details: {},
                request_id: "svd-continuation",
                retryable: true,
              },
            }),
          });
          return;
        }
        if (continuationAttempts === 2) {
          retryFailurePending = true;
          if (!(await awaitResponseBarrier(route, retryFailure.promise)))
            return;
          await route.fulfill({
            status: 500,
            contentType: "application/json",
            body: JSON.stringify({
              error: {
                code: "internal_error",
                status: 500,
                message: "Discovery still unavailable",
                details: {},
                request_id: "svd-retry-failure",
                retryable: true,
              },
            }),
          });
          return;
        }
        if (continuationAttempts === 3) {
          const response = await route.fetch();
          laterPending = true;
          if (!(await awaitResponseBarrier(route, later.promise))) return;
          await route.fulfill({ response });
          return;
        }
      }
      await route.continue();
    },
  );
  await page.goto(
    `/?incident_id=${incident}&sheet_ref_kind=saved_view&sheet_ref_id=${startup.saved_view_id}`,
  );
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await viewportSettlesAt(page, { width: 768, height: 900 });
  const trigger = page.getByTestId(
    savedViewSelectorTestId(timelineViewSchemaId),
  );
  await expect(trigger).toHaveAttribute(
    "data-selected-saved-view-id",
    startup.saved_view_id,
  );
  expect(requests).toHaveLength(0);
  const analystHeader = page.getByTestId(
    gridSortHeaderTestId(timelineViewSchemaId, "timeline.analyst_text"),
  );
  await expect(analystHeader).toBeVisible();
  await trigger.press("Enter");
  const browser = page.getByRole("dialog", {
    name: "Saved views",
    exact: true,
  });
  const choices = browser.getByRole("listbox", {
    name: "Saved-view choices",
    exact: true,
  });
  await expect.poll(() => firstPending).toBe(true);
  await expect(
    choices.getByRole("option", { name: "Base surface", exact: true }),
  ).toBeVisible();
  await expect(trigger).toContainText(startup.display_name);
  first.release();
  await expect(choices.getByRole("option")).toHaveCount(51);
  const browsingWrites: string[] = [];
  const browsingQueries: string[] = [];
  page.on("request", (request) => {
    const pathname = new URL(request.url()).pathname;
    if (!pathname.startsWith(`/api/v1/incidents/${incident}/`)) return;
    if (pathname.endsWith(`/views/${timelineViewSchemaId}/query`)) {
      browsingQueries.push(pathname);
      return;
    }
    if (["POST", "PUT", "PATCH", "DELETE"].includes(request.method()))
      browsingWrites.push(`${request.method()} ${pathname}`);
  });
  const browserBounds = await browser.boundingBox();
  expect(browserBounds).not.toBeNull();
  if (browserBounds)
    expect(browserBounds.x + browserBounds.width).toBeLessThanOrEqual(769);
  expect(requests).toHaveLength(1);
  await expect(
    page.getByTestId(
      savedViewOptionTestId(timelineViewSchemaId, startup.saved_view_id),
    ),
  ).toHaveCount(0);
  const base = choices.getByRole("option", {
    name: "Base surface",
    exact: true,
  });
  await expect(base).toBeFocused();
  await page.keyboard.press("End");
  await expect(choices.getByRole("option").last()).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(
    browser.getByRole("button", { name: "First", exact: true }),
  ).toBeFocused();
  await page.keyboard.press("Tab");
  const next = browser.getByRole("button", { name: "Next", exact: true });
  await expect(next).toBeFocused();
  await page.keyboard.press("Enter");
  await expect.poll(() => nextPending).toBe(true);
  await expect(next).toBeFocused();
  await expect(next).toHaveAttribute("aria-busy", "true");
  await page.keyboard.press("Enter");
  expect(continuationAttempts).toBe(1);
  nextRead.release();
  await expect(
    browser.getByRole("button", { name: "Retry page" }),
  ).toBeVisible();
  await expect(next).toBeFocused();
  await expect(choices.getByRole("option")).toHaveCount(51);
  await expect(trigger).toHaveAttribute(
    "data-selected-saved-view-id",
    startup.saved_view_id,
  );
  await page.keyboard.press("Tab");
  await expect(
    browser.getByRole("button", { name: "Refresh", exact: true }),
  ).toBeFocused();
  await page.keyboard.press("Tab");
  const retry = browser.getByRole("button", { name: "Retry page" });
  await expect(retry).toBeFocused();
  await page.keyboard.press("Enter");
  await expect.poll(() => retryFailurePending).toBe(true);
  await expect(retry).toBeFocused();
  await expect(retry).toHaveAttribute("aria-busy", "true");
  await page.keyboard.press("Enter");
  expect(continuationAttempts).toBe(2);
  retryFailure.release();
  await expect(retry).toBeFocused();
  // Retry page takes no press until the failed read has settled.
  await expect(retry).not.toHaveAttribute("aria-busy", "true");
  await page.keyboard.press("Enter");
  await expect.poll(() => laterPending).toBe(true);
  await expect(retry).toBeFocused();
  await expect(retry).toHaveAttribute("aria-busy", "true");
  await expect(choices.getByRole("option")).toHaveCount(51);
  await expect(trigger).toHaveAttribute(
    "data-selected-saved-view-id",
    startup.saved_view_id,
  );
  later.release();
  await expect(choices.getByRole("option")).toHaveCount(4);
  await expect(choices.getByRole("option").nth(1)).toBeFocused();
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  await expect(
    page.getByTestId(gridGroupingSelectTestId(timelineViewSchemaId)),
  ).toHaveValue("");
  await expect(analystHeader).toBeVisible();
  expect(browsingQueries).toHaveLength(0);
  expect(browsingWrites).toEqual([]);
  expect(requests[1]?.searchParams.get("cursor_token")).toBe(
    requests[2]?.searchParams.get("cursor_token"),
  );
  expect(requests[2]?.searchParams.get("cursor_token")).toBe(
    requests[3]?.searchParams.get("cursor_token"),
  );
  expect(requests).toHaveLength(4);
  await page.keyboard.press("Tab");
  await expect(
    browser.getByRole("button", { name: "First", exact: true }),
  ).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(
    browser.getByRole("button", { name: "Previous", exact: true }),
  ).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(choices.getByRole("option")).toHaveCount(51);
  // Previous has no page left. It held focus, so it keeps it, unavailable,
  // until focus departs (Design §12.2); from then it is no tab stop.
  const previous = browser.getByRole("button", {
    name: "Previous",
    exact: true,
  });
  await expect(previous).toHaveAttribute("aria-disabled", "true");
  await expect(previous).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(next).toBeFocused();
  await expect(previous).toHaveJSProperty("disabled", true);
  await page.keyboard.press("Enter");
  await expect(choices.getByRole("option")).toHaveCount(4);
  expect(browsingQueries).toHaveLength(0);
  expect(browsingWrites).toEqual([]);
  const candidate = choices
    .getByRole("option")
    .filter({ hasText: "Discovery" })
    .first();
  const id = await candidate.getAttribute("data-saved-view-id");
  if (!id) throw new Error("Candidate is missing its resource identity");
  const query = page.waitForRequest(
    (request) =>
      request.method() === "POST" &&
      request.url().includes(`/views/${timelineViewSchemaId}/query`),
  );
  // Next has no page left. It held focus, so it keeps it, unavailable
  // (Design §12.2); the candidate is reached from there.
  await expect(next).toHaveAttribute("aria-disabled", "true");
  await expect(next).toBeFocused();
  await candidate.focus();
  await page.keyboard.press("Enter");
  expect((await query).postDataJSON().group_by).toBe("timeline.capture_state");
  await expect(trigger).toHaveAttribute("data-selected-saved-view-id", id);
  await expect(
    page.getByTestId(gridGroupingSelectTestId(timelineViewSchemaId)),
  ).toHaveValue("timeline.capture_state");
  await expect(analystHeader).toHaveCount(0);
  await expect(browser).toHaveCount(0);
  await expect(
    page.getByTestId(draftCellTestId("timeline.date_entered_text")),
  ).toBeFocused();
  await trigger.press("Enter");
  await expect(browser).toBeVisible();
  await browser.press("Escape");
  await expect(trigger).toBeFocused();
  await expect(trigger).toHaveAttribute("data-selected-saved-view-id", id);
});
