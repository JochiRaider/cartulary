import {
  applyFilterChip,
  assertActiveFilterChipVisible,
  assertGroupRowPresentationOnly,
  changeGrouping,
  collapseGridGroup,
  expandGridGroup,
  removeFilterChip,
  scrollGridCellIntoView,
  sortByHeader,
} from "@cartulary/test-utils/grid";
import {
  gridGroupRowTestId,
  rowCellTestId,
  savedViewOptionTestId,
  savedViewSelectorTestId,
  saveStateTestId,
  timelineRowMarkReviewedButtonTestId,
  workbookColumnsMenuTestId,
  workbookColumnsMenuTriggerTestId,
  workbookNavigationStatusTestId,
  workbookQueryEntryTestId,
  workbookShellReadyTestId,
  workbookShellSlotTestId,
} from "@cartulary/ui-contracts";
import { timelineViewSchemaId } from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { createIncident } from "./support/incidents/fixtures";
import { responseBarrier } from "./support/runtime/cleanup";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import {
  awaitResponseBarrier,
  installOwnedRoute,
  removeOwnedRoute,
} from "./support/transport/requestInterception";
import { createViewRow } from "./support/workbook/query";
import { clickTimelineRowAction } from "./support/workbook/rowMutations";
import {
  createSavedView,
  readSavedView,
  readSavedViewSelectionState,
  selectSavedView,
  selectSavedViewScope,
  setCurrentSavedViewAsDefaultAndWait,
  setCurrentSavedViewAsHomeAndWait,
  setSavedViewDraftName,
  updateSavedViewFromCurrentSurface,
} from "./support/workbook/savedViews";

test("Verify browser command helpers for sort, filter, group, active chips, layout persistence, group expand-collapse, and startup/default surface UI.", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("S8B01"),
    "Workbook query support browser.saved-view-query.row-01 helper coverage",
  );
  const alpha = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("s8b01-alpha"),
    "timeline.activity_synopsis_text": "Alpha support browser.saved-view",
  });
  const beta = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("s8b01-beta"),
    "timeline.activity_synopsis_text": "Beta support browser.saved-view",
  });
  const savedView = await createSavedView(page, incidentId, {
    display_name: "browser.saved-view support source",
    scope: "private",
    view_schema_id: timelineViewSchemaId,
  });

  await page.goto(`/?incident_id=${incidentId}`);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await scrollGridCellIntoView({
    cellKey: "timeline.activity_synopsis_text",
    page,
    recordId: alpha.record_id,
    surface: timelineViewSchemaId,
  });
  await expect(
    page.getByTestId(
      rowCellTestId(alpha.record_id, "timeline.activity_synopsis_text"),
    ),
  ).toHaveText("Alpha support browser.saved-view");

  await clickTimelineRowAction(
    page,
    beta.record_id,
    timelineRowMarkReviewedButtonTestId(beta.record_id),
  );
  await scrollGridCellIntoView({
    cellKey: "timeline.capture_state",
    page,
    recordId: beta.record_id,
    surface: timelineViewSchemaId,
  });
  await expect(
    page.getByTestId(rowCellTestId(beta.record_id, "timeline.capture_state")),
  ).toHaveText("reviewed");

  const selectRequest = waitForTimelineQuery(page, incidentId);
  await selectSavedView(page, timelineViewSchemaId, savedView.saved_view_id);
  expect(readPostBody(await selectRequest)).toEqual({ limit: 100 });
  await expect
    .poll(() => readSavedViewSelectionState(page, timelineViewSchemaId))
    .toMatchObject({
      activeViewSchemaId: timelineViewSchemaId,
      selectedSavedViewId: savedView.saved_view_id,
      selectedSheetRefKind: "saved_view",
    });

  const sortRequest = waitForTimelineQuery(page, incidentId);
  await sortByHeader(
    page,
    timelineViewSchemaId,
    "timeline.activity_synopsis_text",
  );
  expect(readPostBody(await sortRequest)).toEqual({
    limit: 100,
    sort: [{ direction: "asc", field_key: "timeline.activity_synopsis_text" }],
  });

  const filterRequest = waitForTimelineQuery(page, incidentId);
  await applyFilterChip(
    page,
    timelineViewSchemaId,
    "timeline.capture_state",
    "reviewed",
  );
  expect(readPostBody(await filterRequest)).toEqual({
    limit: 100,
    filters: [
      {
        arg: { value: "reviewed" },
        field_key: "timeline.capture_state",
        op: "eq",
      },
    ],
    sort: [{ direction: "asc", field_key: "timeline.activity_synopsis_text" }],
  });
  await expect(
    page.getByTestId(
      workbookQueryEntryTestId(
        timelineViewSchemaId,
        "filter",
        "timeline.capture_state",
      ),
    ),
  ).toBeVisible();
  await assertActiveFilterChipVisible(
    page,
    timelineViewSchemaId,
    "timeline.capture_state",
  );

  const groupRequest = waitForTimelineQuery(page, incidentId);
  await changeGrouping(page, timelineViewSchemaId, "timeline.capture_state");
  expect(readPostBody(await groupRequest)).toEqual({
    limit: 100,
    filters: [
      {
        arg: { value: "reviewed" },
        field_key: "timeline.capture_state",
        op: "eq",
      },
    ],
    group_by: "timeline.capture_state",
    sort: [{ direction: "asc", field_key: "timeline.activity_synopsis_text" }],
  });
  const reviewedGroupTestId = gridGroupRowTestId(
    timelineViewSchemaId,
    "timeline.capture_state",
    "reviewed",
  );
  await expect(page.getByTestId(reviewedGroupTestId)).toBeVisible();
  await assertGroupRowPresentationOnly({
    groupTestId: reviewedGroupTestId,
    page,
    surface: timelineViewSchemaId,
  });
  await collapseGridGroup({
    groupTestId: reviewedGroupTestId,
    page,
    surface: timelineViewSchemaId,
  });
  await expect(
    page.getByTestId(
      rowCellTestId(beta.record_id, "timeline.activity_synopsis_text"),
    ),
  ).not.toBeVisible();
  await expandGridGroup({
    groupTestId: reviewedGroupTestId,
    page,
    surface: timelineViewSchemaId,
  });
  await scrollGridCellIntoView({
    cellKey: "timeline.activity_synopsis_text",
    page,
    recordId: beta.record_id,
    surface: timelineViewSchemaId,
  });
  await expect(
    page.getByTestId(
      rowCellTestId(beta.record_id, "timeline.activity_synopsis_text"),
    ),
  ).toBeVisible();

  await setSavedViewDraftName(
    page,
    timelineViewSchemaId,
    "browser.saved-view support persisted",
  );
  await selectSavedViewScope(page, timelineViewSchemaId, "shared");
  const patchRequest = page.waitForRequest(
    (request) =>
      request.method() === "PATCH" &&
      request
        .url()
        .endsWith(
          `/api/v1/incidents/${incidentId}/saved-views/${savedView.saved_view_id}`,
        ),
  );
  const patchResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "PATCH" &&
      response.url().endsWith(`/saved-views/${savedView.saved_view_id}`),
  );
  await updateSavedViewFromCurrentSurface(
    page,
    timelineViewSchemaId,
    savedView.saved_view_id,
  );
  expect(readPostBody(await patchRequest)).toMatchObject({
    base_saved_view_version: savedView.saved_view_version,
    display_name: "browser.saved-view support persisted",
    query_json: {
      filters: [
        {
          arg: { value: "reviewed" },
          field_key: "timeline.capture_state",
          op: "eq",
        },
      ],
      group_by: "timeline.capture_state",
      sort: [
        { direction: "asc", field_key: "timeline.activity_synopsis_text" },
      ],
    },
    scope: "shared",
  });
  expect(readPostBody(await patchRequest)).not.toHaveProperty("layout_json");
  const persisted = await (await patchResponse).json();
  expect(persisted.data.layout_json).toEqual(savedView.layout_json);
  expect(
    (await readSavedView(page, incidentId, savedView.saved_view_id))
      .layout_json,
  ).toEqual(savedView.layout_json);

  const savedViewRef = {
    kind: "saved_view",
    id: savedView.saved_view_id,
  } as const;
  const homeAction = await setCurrentSavedViewAsHomeAndWait(
    page,
    timelineViewSchemaId,
    {
      expectedSheetRef: savedViewRef,
      incidentId,
    },
  );
  expect(homeAction.requestBody).toEqual({
    home_sheet_ref: {
      kind: "saved_view",
      id: savedView.saved_view_id,
    },
  });

  const defaultAction = await setCurrentSavedViewAsDefaultAndWait(
    page,
    timelineViewSchemaId,
    {
      expectedSheetRef: savedViewRef,
      incidentId,
    },
  );
  expect(defaultAction.requestBody).toEqual({
    default_sheet_ref: {
      kind: "saved_view",
      id: savedView.saved_view_id,
    },
  });

  const removeFilterRequest = waitForTimelineQuery(page, incidentId);
  await removeFilterChip(page, timelineViewSchemaId, "timeline.capture_state");
  expect(readPostBody(await removeFilterRequest)).toMatchObject({
    group_by: "timeline.capture_state",
  });

  // Change portable layout through the same controls an analyst uses.
  const columnsTrigger = page.getByTestId(
    workbookColumnsMenuTriggerTestId(timelineViewSchemaId),
  );
  await columnsTrigger.click();
  const analystColumn = page
    .getByTestId(workbookColumnsMenuTestId(timelineViewSchemaId))
    .getByRole("checkbox", { name: "Analyst", exact: true });
  await expect(analystColumn).toBeChecked();
  await analystColumn.click();
  await columnsTrigger.click();
  const layoutResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "PATCH" &&
      response.url().endsWith(`/saved-views/${savedView.saved_view_id}`),
  );
  await updateSavedViewFromCurrentSurface(
    page,
    timelineViewSchemaId,
    savedView.saved_view_id,
  );
  const response = await layoutResponse;
  expect(readPostBody(response.request())).toMatchObject({
    layout_json: {
      hidden_field_keys: expect.arrayContaining(["timeline.analyst_text"]),
    },
  });
  const changed = (await response.json()).data;
  expect(changed.saved_view_version).toBe(
    persisted.data.saved_view_version + 1,
  );
  expect(
    (await readSavedView(page, incidentId, savedView.saved_view_id))
      .layout_json,
  ).toEqual(changed.layout_json);
  await page.reload();
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await selectSavedView(page, timelineViewSchemaId, savedView.saved_view_id);
  await columnsTrigger.click();
  await expect(analystColumn).not.toBeChecked();
});

function waitForTimelineQuery(page: Page, incidentId: string) {
  return page.waitForRequest(
    (request) =>
      request.method() === "POST" &&
      request
        .url()
        .endsWith(
          `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/query`,
        ),
  );
}

function readPostBody(request: { postData: () => string | null }) {
  const raw = request.postData();
  if (raw === null || raw.trim() === "") {
    return {};
  }
  return JSON.parse(raw) as Record<string, unknown>;
}

test("Pending saved-view navigation preserves a Columns click and rejects late attachment", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("NAV"),
    "Navigation gesture continuity",
  );
  const view = await createSavedView(page, incidentId, {
    display_name: "Navigation target",
    scope: "private",
    view_schema_id: timelineViewSchemaId,
  });
  // The base band shows Columns in the view bar; narrower bands fold it into
  // View options.
  for (const { directColumns, ...viewport } of [
    { width: 1440, height: 900, directColumns: true },
    { width: 1024, height: 720, directColumns: false },
    { width: 768, height: 640, directColumns: false },
  ]) {
    await viewportSettlesAt(page, viewport);
    await page.goto(`/?incident_id=${incidentId}`);
    await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
    const columnsTrigger = page.getByTestId(
      workbookColumnsMenuTriggerTestId(timelineViewSchemaId),
    );
    const trigger = directColumns
      ? columnsTrigger
      : page.getByRole("button", { name: "View options controls" });
    await expect(trigger).toBeVisible();
    const original = await trigger.boundingBox();
    const navigation = page.getByTestId(workbookNavigationStatusTestId());
    const navBounds = await navigation.boundingBox();
    const footer = page.getByTestId(workbookShellSlotTestId("status-strip"));
    const footerBounds = await footer.boundingBox();
    const save = page.getByTestId(saveStateTestId());
    await expect(save).toBeInViewport({ ratio: 1 });
    await expect(navigation).toBeInViewport({ ratio: 1 });
    const moreViewsBounds = await page
      .getByRole("button", { name: "More views", exact: true })
      .boundingBox();
    const saveBounds = await save.boundingBox();
    if (!moreViewsBounds || !navBounds || !saveBounds)
      throw new Error("Footer controls are missing");
    expect(moreViewsBounds.x + moreViewsBounds.width).toBeLessThanOrEqual(
      navBounds.x,
    );
    expect(navBounds.x + navBounds.width).toBeLessThanOrEqual(saveBounds.x);
    const heldBarrier = responseBarrier(page);
    const release = heldBarrier.release;
    const held = heldBarrier.promise;
    const route = `**/api/v1/incidents/${incidentId}/saved-views/${view.saved_view_id}`;
    const deliveryBarrier = responseBarrier(page);
    const delivered = deliveryBarrier.release;
    const delivery = deliveryBarrier.promise;
    await installOwnedRoute(page, route, async (request) => {
      if (!(await awaitResponseBarrier(request, held))) return;
      await request.continue();
      delivered();
    });
    try {
      await page
        .getByTestId(savedViewSelectorTestId(timelineViewSchemaId))
        .click();
      await page
        .getByTestId(
          savedViewOptionTestId(timelineViewSchemaId, view.saved_view_id),
        )
        .click();

      await expect(navigation).toHaveAttribute(
        "data-navigation-outcome",
        "pending",
      );
      expect(await trigger.boundingBox()).toEqual(original);
      expect(await navigation.boundingBox()).toEqual(navBounds);
      expect(await footer.boundingBox()).toEqual(footerBounds);
      const navTrigger = navigation.getByRole("button", {
        name: "Navigation",
        exact: true,
      });
      await navTrigger.focus();
      await page.keyboard.press("Enter");
      const details = page.getByRole("dialog", { name: "Navigation details" });
      await expect(details).toBeFocused();
      const bounds = await details.boundingBox();
      if (!bounds) throw new Error("Navigation details has no rendered bounds");
      expect(bounds.x).toBeGreaterThanOrEqual(0);
      expect(bounds.y).toBeGreaterThanOrEqual(0);
      expect(bounds.x + bounds.width).toBeLessThanOrEqual(viewport.width);
      expect(bounds.y + bounds.height).toBeLessThanOrEqual(viewport.height);
      await page.keyboard.press("Escape");
      await expect(navTrigger).toBeFocused();
      await expect(navigation).toHaveAttribute(
        "data-navigation-outcome",
        "pending",
      );
      const cancelledRead = page.waitForEvent("requestfailed", {
        predicate: (request) =>
          request
            .url()
            .endsWith(
              `/api/v1/incidents/${incidentId}/saved-views/${view.saved_view_id}`,
            ) && request.method() === "GET",
      });
      await trigger.click();
      await expect(navigation).toHaveAttribute(
        "data-navigation-outcome",
        "cancelled",
      );
      if (!directColumns) await columnsTrigger.click();
      const columns = page.getByTestId(
        workbookColumnsMenuTestId(timelineViewSchemaId),
      );
      await expect(
        columns.getByRole("checkbox", { name: "Analyst", exact: true }),
      ).toBeVisible();
      expect(await trigger.boundingBox()).toEqual(original);
      release();
      // Navigation now releases its own observation immediately. Drain the late
      // route continuation without waiting for a response to an aborted fetch.
      await delivery;
      expect((await cancelledRead).failure()).not.toBeNull();
      await expect(navigation).toHaveAttribute(
        "data-navigation-outcome",
        "cancelled",
      );
      await expect(
        page.getByTestId(savedViewSelectorTestId(timelineViewSchemaId)),
      ).toHaveAttribute("data-selected-saved-view-id", "");
      await expect(columns).toBeVisible();
      expect(await navigation.boundingBox()).toEqual(navBounds);
      expect(await footer.boundingBox()).toEqual(footerBounds);
      await expect(save).toBeVisible();
      expect(
        await page.evaluate(
          () =>
            document.documentElement.scrollHeight <= window.innerHeight &&
            document.documentElement.scrollWidth <= window.innerWidth,
        ),
      ).toBe(true);

      release();

      await removeOwnedRoute(page, route);
    } finally {
      heldBarrier.cancel();
    }
  }
});
