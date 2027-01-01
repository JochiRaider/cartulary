import { buildHTTPOperationPath } from "@cartulary/protocol-ts/http";
import {
  scrollGridCellIntoView,
  scrollGridTargetIntoView,
} from "@cartulary/test-utils/grid";
import {
  conflictMarkerTestId,
  draftCellTestId,
  gridFillHandleSelector,
  gridRowTestId,
  gridRowVersionAttribute,
  gridScrollportSelector,
  gridShellTestId,
  incidentLandingTestId,
  relationshipItemsTestId,
  relationshipOverflowButtonTestId,
  rowCellTestId,
  rowHistoryOpenButtonTestId,
  rowHistoryPanelTestId,
  rowInspectButtonTestId,
  saveStateActionButtonTestId,
  saveStateTestId,
  timelineCollectionInputTestId,
  timelineInspectorTestId,
  timelineMutationSubstrateReadyTestId,
  timelineRowMarkReviewedButtonTestId,
  timelineRowSupersedeButtonTestId,
  timelineScalarEditorTestId,
  workbookConflictControlTestId,
  workbookConflictSavedValueTestId,
  workbookEditRecoveryDiscardButtonTestId,
  workbookFocusAnchorTestId,
  workbookInspectorCloseButtonTestId,
  workbookInspectorFeatureActionTestId,
  workbookInspectorToggleTestId,
  workbookRowContextMenuTestId,
} from "@cartulary/ui-contracts";
import {
  requireViewContract,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Locator, Page, Route } from "@playwright/test";
import { expect, test } from "./fixtures";
import { csrfHeaders } from "./support/auth/browserSession";
import { installVisualPreferences } from "./support/auth/visualPreferences";
import { collectionActionsPayload } from "./support/entities/mentions";
import { createIncident } from "./support/incidents/fixtures";
import { createIncidentMemberUser } from "./support/incidents/memberships";
import { responseBarrier } from "./support/runtime/cleanup";
import { apiBase } from "./support/runtime/configuration";
import {
  uniqueEmail,
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { settledAttribute } from "./support/runtime/settledRead";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { createTimelineFillers } from "./support/timeline/fixtures";
import { installIncidentSocketMonitor } from "./support/transport/incidentSocket";
import {
  awaitResponseBarrier,
  fulfillOperationError,
  holdBrowserRequest,
  installOwnedRoute,
  removeOwnedRoute,
} from "./support/transport/requestInterception";
import { expectBrowsingStatus } from "./support/workbook/browsingStatus";
import {
  expectCellWriteMarker,
  expectCellWriteSettled,
  recordCellText,
} from "./support/workbook/cellWriteState";
import { showTimelineCollectionColumns } from "./support/workbook/collections";
import {
  fetchFullRecordHistory,
  fetchRecordHistoryCount,
} from "./support/workbook/history";
import {
  createViewRow,
  queryViewRows,
  waitForViewRowByCell,
} from "./support/workbook/query";
import { openRecoveryItem } from "./support/workbook/recovery";

function required<T>(value: T | null | undefined): T {
  if (value === null || value === undefined)
    throw new Error("Expected fixture value is missing.");
  return value;
}

const synopsis = "timeline.activity_synopsis_text";
const source = "timeline.data_source_text";
const editor = (page: Page, recordId: string, fieldKey = synopsis) =>
  page.getByTestId(
    timelineScalarEditorTestId({ recordId, fieldKey, surface: "grid" }),
  );
const cell = (page: Page, recordId: string, fieldKey = synopsis) =>
  page
    .getByTestId(rowCellTestId(recordId, fieldKey))
    .locator("xpath=ancestor::*[@role='gridcell'][1]");

/**
 * The conflict mark has a place of its own in its cell: it stays inside the
 * cell, shows its whole word, and neither the value nor one of the cell's state
 * glyphs meets it. `value` is the box the value is drawn and cut in.
 */
async function expectConflictMarkClear(
  page: Page,
  recordId: string,
  value: Locator,
  states: readonly string[] = ["conflicted"],
) {
  const mark = page.getByTestId(conflictMarkerTestId(recordId, synopsis));
  await expect(mark).toHaveText("Conflict");
  await expect(mark).toHaveAccessibleName("Conflict on Activity Synopsis");
  const valueBox = required(await value.boundingBox());
  const drawn = await mark.evaluate((element) => {
    const holder = element.closest('[role="gridcell"]');
    if (!holder) throw new Error("The conflict mark is outside a grid cell.");
    const { left, right, top, bottom } = element.getBoundingClientRect();
    const held = holder.getBoundingClientRect();
    return {
      left,
      inside:
        left >= held.left &&
        right <= held.right &&
        top >= held.top &&
        bottom <= held.bottom,
      whole: element.scrollWidth <= element.clientWidth,
      glyphs: [...holder.querySelectorAll("[data-grid-state-marker]")].map(
        (glyph) => ({
          state: glyph.getAttribute("data-grid-state-marker"),
          room: glyph.getBoundingClientRect().left - right,
        }),
      ),
    };
  });
  expect(drawn).toMatchObject({ inside: true, whole: true });
  expect(drawn.glyphs.map(({ state }) => state)).toEqual(states);
  for (const { room } of drawn.glyphs) expect(room).toBeGreaterThanOrEqual(0);
  expect(valueBox.x + valueBox.width).toBeLessThanOrEqual(drawn.left);
}

async function openTimeline(page: Page, incidentId: string) {
  await page.goto(`/?incident_id=${incidentId}`);
  await expect(
    page.getByTestId(timelineMutationSubstrateReadyTestId()),
  ).toBeVisible();
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
}

async function seedTimeline(page: Page, count: number) {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("GRID-ENTRY"),
    "Timeline grid interaction regression",
  );
  for (let index = 0; index < count; index += 1)
    await createViewRow(page, incidentId, timelineViewSchemaId, {
      client_txn_id: uniqueTxn("grid-seed"),
      [synopsis]: `Fact ${index}`,
      [source]: `Source ${index}`,
    });
  await openTimeline(page, incidentId);
  const rows = await queryViewRows(page, incidentId, timelineViewSchemaId);
  return { incidentId, rows };
}

/** The data test id inside the focused grid cell, or null outside the grid. */
function focusedCellTestId(page: Page) {
  return page.evaluate(
    () =>
      document.activeElement
        ?.closest('[role="gridcell"]')
        ?.querySelector("[data-testid]")
        ?.getAttribute("data-testid") ?? null,
  );
}

async function selectCell(page: Page, recordId: string, fieldKey = synopsis) {
  await scrollGridCellIntoView({
    page,
    surface: timelineViewSchemaId,
    recordId,
    cellKey: fieldKey,
  });
  await page.getByTestId(rowCellTestId(recordId, fieldKey)).click();
  if (fieldKey !== "timeline.capture_state")
    await expect(editor(page, recordId, fieldKey)).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(cell(page, recordId, fieldKey)).toBeFocused();
}

async function clipboard(page: Page, text: string) {
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.evaluate((value) => navigator.clipboard.writeText(value), text);
  await page.keyboard.press("Control+v");
}

test("Closing the Inspector returns focus to what opened it without moving the grid", async ({
  page,
}) => {
  // Wide enough for the Inspector to sit beside the grid and leave it usable.
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const { incidentId, rows } = await seedTimeline(page, 2);
  const id = required(rows[0]).record_id;
  const otherId = required(rows[1]).record_id;
  const anchor = page.getByTestId(workbookFocusAnchorTestId());
  const toggle = page.getByTestId(
    workbookInspectorToggleTestId(timelineViewSchemaId),
  );
  const grid = page.locator(gridScrollportSelector());
  const inspector = page.getByTestId(timelineInspectorTestId());
  const gridScroll = () =>
    grid.evaluate((node) => ({ left: node.scrollLeft, top: node.scrollTop }));
  /** Where the cell and the grid's right edge are, in viewport pixels. */
  const geometry = () =>
    cell(page, id).evaluate((node, selector) => {
      const scrollport = node.closest<HTMLElement>(selector);
      if (!scrollport) throw new Error("Expected the cell inside its grid");
      const box = node.getBoundingClientRect();
      const edge = scrollport.getBoundingClientRect().right;
      return {
        left: box.left,
        right: box.right,
        y: box.y + box.height / 2,
        edge,
      };
    }, gridScrollportSelector());
  /** Scroll the grid so its right edge cuts the cell, 80 px of it in view. */
  const cutCellAtRightEdge = async () => {
    await scrollGridCellIntoView({
      page,
      surface: timelineViewSchemaId,
      recordId: id,
      cellKey: synopsis,
    });
    const before = await geometry();
    await grid.evaluate(
      (node, by) => {
        node.scrollLeft += by;
      },
      before.left - (before.edge - 80),
    );
    const cut = await geometry();
    expect(cut.left).toBeLessThan(cut.edge);
    expect(cut.right).toBeGreaterThan(cut.edge);
    return cut;
  };
  const closeInspector = async (
    invoker: Locator = cell(page, id),
    by: "command" | "Escape" = "command",
  ) => {
    const close = page.getByTestId(
      workbookInspectorCloseButtonTestId(timelineViewSchemaId),
    );
    if (by === "command") await close.click();
    else {
      // Escape from a control of the Inspector that is not a text field.
      await close.focus();
      await page.keyboard.press("Escape");
    }
    await expect(inspector).toHaveCount(0);
    await expect(invoker).toBeFocused();
  };

  // A row menu opened on a cell that the grid's edge cuts off.
  const cut = await cutCellAtRightEdge();
  const invoked = await gridScroll();
  await expect(page.getByTestId(workbookFocusAnchorTestId())).toHaveText(
    "cleared",
  );
  await page.mouse.click(cut.left + 20, cut.y, { button: "right" });
  await page.getByTestId(rowInspectButtonTestId(id)).click();
  await expect(inspector).toBeVisible();
  await closeInspector();
  expect(await gridScroll()).toEqual(invoked);

  // The analyst scrolls the invoking cell out of view while the Inspector is
  // open. Closing leaves the grid there, and the next arrow key brings the
  // active cell back.
  await openTimeline(page, incidentId);
  await scrollGridCellIntoView({
    page,
    surface: timelineViewSchemaId,
    recordId: id,
    cellKey: synopsis,
  });
  await cell(page, id).click({ button: "right" });
  await page.getByTestId(rowInspectButtonTestId(id)).click();
  await expect(inspector).toBeVisible();
  await grid.evaluate((node) => {
    node.scrollLeft = 0;
  });
  await expect(cell(page, id)).not.toBeInViewport();
  await closeInspector();
  expect(await gridScroll()).toEqual({ left: 0, top: 0 });
  await page.keyboard.press("ArrowLeft");
  await expect
    .poll(() =>
      page.evaluate((selector) => {
        const active = document.activeElement?.closest('[role="gridcell"]');
        const scrollport = active?.closest(selector);
        if (!active || !scrollport) return false;
        const box = active.getBoundingClientRect();
        const bounds = scrollport.getBoundingClientRect();
        return box.left >= bounds.left && box.right <= bounds.right;
      }, gridScrollportSelector()),
    )
    .toBe(true);

  // The Inspect control with an active cell that the grid's edge cuts off:
  // focus returns to the control, and the active cell stays the active cell.
  await openTimeline(page, incidentId);
  await selectCell(page, id);
  await cutCellAtRightEdge();
  const active = await gridScroll();
  await toggle.click();
  await expect(inspector).toBeVisible();
  await closeInspector(toggle);
  expect(await gridScroll()).toEqual(active);
  await expect(anchor).toHaveText(`${timelineViewSchemaId}:${id}:${synopsis}`);

  // Another row's menu while a cell is active: focus returns to that row's
  // cell, by the close command and by Escape, and the grid stays.
  for (const by of ["command", "Escape"] as const) {
    await openTimeline(page, incidentId);
    await selectCell(page, id);
    const scroll = await gridScroll();
    await cell(page, otherId).click({ button: "right" });
    await page.getByTestId(rowInspectButtonTestId(otherId)).click();
    await expect(inspector).toBeVisible();
    await expect(anchor).toHaveText(
      `${timelineViewSchemaId}:${id}:${synopsis}`,
    );
    await closeInspector(cell(page, otherId), by);
    expect(await gridScroll()).toEqual(scroll);
    await expect(anchor).toHaveText(
      `${timelineViewSchemaId}:${otherId}:${synopsis}`,
    );
  }

  // The invoking row leaves while the Inspector is open: focus returns to the
  // grid, and the active cell stays the active cell (Design §8.5).
  await openTimeline(page, incidentId);
  await selectCell(page, id);
  await cell(page, otherId).click({ button: "right" });
  await page.getByTestId(rowInspectButtonTestId(otherId)).click();
  await expect(inspector).toBeVisible();
  const current = required(
    (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
      (row) => row.record_id === otherId,
    ),
  );
  const removed = await page.request.delete(
    `${apiBase}/api/v1/records/${otherId}`,
    {
      headers: await csrfHeaders(page),
      data: {
        base_row_version: current.row_version,
        client_txn_id: uniqueTxn("inspector-invoker-left"),
      },
    },
  );
  expect(removed.ok()).toBe(true);
  await expect(cell(page, otherId)).toHaveCount(0);
  await closeInspector(grid);
  await expect(anchor).toHaveText(`${timelineViewSchemaId}:${id}:${synopsis}`);
});

test("Timeline row actions preserve native authoring and dismiss to the semantic destination", async ({
  page,
  testActorRequest,
  sessionTracker,
}) => {
  test.setTimeout(180_000);
  page.setDefaultTimeout(10_000);
  const { incidentId, rows } = await seedTimeline(page, 3);
  const id = required(rows[0]).record_id;
  const otherId = required(rows[1]).record_id;
  const menu = page.getByTestId(
    workbookRowContextMenuTestId(timelineViewSchemaId, id),
  );
  // A chosen row-menu item is gone once the Inspector is open, so focus moves
  // into the Inspector. With no active cell to return to, closing returns
  // focus down the fallback ladder to the invoking cell (Design §8.5). The
  // overlay makes the grid inert meanwhile.
  const viewport = required(page.viewportSize());
  const reviewedId = required(rows[2]).record_id;
  const openedFromMenu = page.getByTestId(timelineInspectorTestId());
  const focusIsInInspector = () =>
    openedFromMenu.evaluate((node) => node.contains(document.activeElement));
  for (const [index, journey] of [
    { recordId: id, item: rowInspectButtonTestId(id), overlay: true },
    {
      recordId: id,
      item: timelineRowSupersedeButtonTestId(id),
      // Cancelling the editor returns to the Inspector's Supersede command,
      // whether the row menu or that command opened it (Design §8.4).
      cancelsTo: workbookInspectorFeatureActionTestId(
        timelineViewSchemaId,
        "timeline.supersede",
      ),
    },
    {
      recordId: reviewedId,
      item: timelineRowMarkReviewedButtonTestId(reviewedId),
      // A completed review keeps focus on an Inspector affordance of the same
      // record (Core 03 REQ-03-283).
      settled: "Marked reviewed.",
    },
  ].entries()) {
    if (index > 0) await openTimeline(page, incidentId);
    if (journey.overlay)
      await viewportSettlesAt(page, { width: 1024, height: 720 });
    await scrollGridCellIntoView({
      page,
      surface: timelineViewSchemaId,
      recordId: journey.recordId,
      cellKey: synopsis,
    });
    await expect(page.getByTestId(workbookFocusAnchorTestId())).toHaveText(
      "cleared",
    );
    await cell(page, journey.recordId).click({ button: "right" });
    await page.getByTestId(journey.item).click();
    await expect(openedFromMenu).toBeVisible();
    await expect.poll(focusIsInInspector).toBe(true);
    if (journey.cancelsTo) {
      const command = page.getByTestId(journey.cancelsTo);
      const cancel = openedFromMenu.getByRole("button", {
        name: "Cancel supersession",
        exact: true,
      });
      await cancel.click();
      await expect(command).toBeFocused();
      await command.press("Enter");
      await cancel.click();
      await expect(command).toBeFocused();
    }
    if (journey.settled) {
      await expect(
        openedFromMenu.getByRole("region", { name: "Timeline action result" }),
      ).toContainText(journey.settled);
      await expect.poll(focusIsInInspector).toBe(true);
    }
    await page
      .getByTestId(workbookInspectorCloseButtonTestId(timelineViewSchemaId))
      .click();
    await expect(openedFromMenu).toHaveCount(0);
    await expect(cell(page, journey.recordId)).toBeFocused();
    if (journey.overlay) await viewportSettlesAt(page, viewport);
  }
  const writes: string[] = [];
  page.on("request", (request) => {
    if (
      ["PATCH", "POST"].includes(request.method()) &&
      (request.url().includes("/api/v1/records/") ||
        request.url().endsWith("/bulk-mutations"))
    )
      writes.push(request.url());
  });
  await selectCell(page, id);
  await cell(page, id).click();
  const input = editor(page, id);
  await input.press("End");
  await page.keyboard.type(" native draft");
  const draft = await input.inputValue();
  for (const invoke of [
    () => input.click({ button: "right" }),
    () => input.press("Shift+F10"),
    () => input.press("ContextMenu"),
  ]) {
    await invoke();
    await expect(menu).toHaveCount(0);
    await expect(input).toBeFocused();
    await expect(input).toHaveValue(draft);
    expect(writes).toEqual([]);
  }
  // Native editing history remains intact after the context-menu gestures.
  await input.press("Control+z");
  await expect(input).not.toHaveValue(draft);
  await input.press("Control+Shift+z");
  await expect(input).toHaveValue(draft);
  await input.press("Escape");
  expect(writes).toEqual([]);

  const bulk = page
    .getByTestId(gridRowTestId(timelineViewSchemaId, id))
    .getByRole("checkbox");
  await bulk.check();
  await selectCell(page, id);
  await page.keyboard.press("Shift+ArrowDown");
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.keyboard.press("Control+c");
  const selectedText = await page.evaluate(() =>
    navigator.clipboard.readText(),
  );
  expect(selectedText).toContain("\n");
  await cell(page, id).click({ button: "right" });
  await expect(menu).toBeVisible();
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  await page.keyboard.press("Escape");
  await expect(menu).toHaveCount(0);
  await expect(cell(page, id)).toBeFocused();
  await page.keyboard.press("Control+c");
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
    selectedText,
  );
  await expect(bulk).toBeChecked();
  await page.keyboard.press("Shift+F10");
  await expect(menu).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(menu).toHaveCount(0);
  await cell(page, id).focus();
  await page.keyboard.press("ContextMenu");
  await expect(menu).toBeVisible();
  await page.keyboard.press("Shift+Tab");
  await expect(menu).toHaveCount(0);
  await cell(page, id).focus();
  await page.keyboard.press("ContextMenu");
  await expect(menu).toBeVisible();
  await cell(page, otherId).click();
  await expect(menu).toHaveCount(0);
  await expect(editor(page, otherId)).toBeFocused();
  await editor(page, otherId).press("Escape");

  await cell(page, id).focus();
  await page.keyboard.press("Shift+F10");
  await page.getByTestId(rowInspectButtonTestId(id)).click();
  const inspector = page.getByTestId(timelineInspectorTestId());
  await expect(inspector).toBeVisible();
  await expect(
    page.getByTestId(gridRowTestId(timelineViewSchemaId, id)),
  ).toHaveAttribute("aria-current", "true");
  await expect(editor(page, id)).toHaveCount(0);
  expect(writes).toEqual([]);
  await expect
    .poll(() =>
      inspector.evaluate((node) => node.contains(document.activeElement)),
    )
    .toBe(true);
  await inspector.locator(`[data-inspector-edit-field="${synopsis}"]`).click();
  const inspectorDraft = page.getByTestId(
    timelineScalarEditorTestId({
      recordId: id,
      fieldKey: synopsis,
      surface: "inspector",
    }),
  );
  await inspectorDraft.fill("Unsubmitted Inspector authoring");
  // Complete the Inspector editor reveal before borrowing its focus.
  await expect(inspectorDraft).toBeInViewport({ ratio: 1 });
  await cell(page, otherId).click({ button: "right" });
  const otherMenu = page.getByTestId(
    workbookRowContextMenuTestId(timelineViewSchemaId, otherId),
  );
  await expect(otherMenu).toBeVisible();
  await expect(inspectorDraft).toHaveValue("Unsubmitted Inspector authoring");
  expect(writes).toEqual([]);
  await page.keyboard.press("Escape");
  await expect(inspectorDraft).toHaveValue("Unsubmitted Inspector authoring");
  await inspectorDraft.press("Escape");
  await cell(page, id).focus();
  await page.keyboard.press("Shift+F10");
  await page.keyboard.press("Escape");
  await expect(inspector).toBeVisible();
  await expect(cell(page, id)).toBeFocused();
  await page.keyboard.press("Shift+F10");
  await page.getByTestId(rowHistoryOpenButtonTestId(id)).click();
  await expect(page.getByTestId(rowHistoryPanelTestId())).toBeVisible();
  await expect
    .poll(() =>
      inspector.evaluate((node) => node.contains(document.activeElement)),
    )
    .toBe(true);
  expect(writes).toEqual([]);

  await showTimelineCollectionColumns(page);
  const tagsSummary = relationshipItemsTestId(id, "timeline.tags", "grid");
  await scrollGridTargetIntoView({
    page,
    surface: timelineViewSchemaId,
    targetTestId: tagsSummary,
  });
  const tags = page
    .getByTestId(tagsSummary)
    .locator("xpath=ancestor::*[@role='gridcell'][1]");
  await tags.getByRole("button", { name: "Add tags token" }).click();
  const token = page.getByTestId(
    timelineCollectionInputTestId(id, "timeline.tags", "grid"),
  );
  await token.fill("unsubmitted native token");
  for (const invoke of [
    () => token.click({ button: "right" }),
    () => token.press("Shift+F10"),
  ]) {
    await invoke();
    await expect(menu).toHaveCount(0);
    await expect(token).toBeFocused();
    await expect(token).toHaveValue("unsubmitted native token");
    expect(writes).toEqual([]);
  }
  await page
    .getByTestId(relationshipItemsTestId(otherId, "timeline.tags", "grid"))
    .click({ button: "right" });
  expect(writes).toEqual([]);
  await expect(otherMenu).toBeVisible();
  await page.keyboard.press("Escape");
  // The row menu is an external editor action: the token input stays open
  // with its draft while another row's menu comes and goes.
  await expect(token).toHaveValue("unsubmitted native token");
  expect(writes).toEqual([]);
  await token.press("Escape");
  await expect(inspector).toBeVisible();
  expect(writes).toEqual([]);

  await selectCell(page, id);
  await page.keyboard.press("Shift+F10");
  const displayedRow = page.getByTestId(
    gridRowTestId(timelineViewSchemaId, id),
  );
  const versionBefore = await settledAttribute(
    displayedRow,
    gridRowVersionAttribute,
  );
  await externalPatch(
    page,
    incidentId,
    id,
    source,
    "Changed during menu browsing",
  );
  await expect(displayedRow).not.toHaveAttribute(
    gridRowVersionAttribute,
    versionBefore,
  );
  await expect(menu).toBeVisible();
  await page.getByTestId(timelineRowMarkReviewedButtonTestId(id)).focus();
  const currentForReview = required(
    (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
      (row) => row.record_id === id,
    ),
  );
  const reviewed = await page.request.post(
    `${apiBase}${buildHTTPOperationPath("markTimelineRecordReviewed", { record_id: id })}`,
    {
      headers: await csrfHeaders(page),
      data: {
        base_row_version: currentForReview.row_version,
        client_txn_id: uniqueTxn("row-menu-eligibility"),
      },
    },
  );
  expect(reviewed.ok()).toBe(true);
  // The command became unavailable while it held focus, so it keeps focus
  // until focus departs (Design §12.2).
  const reviewedCommand = page.getByTestId(
    timelineRowMarkReviewedButtonTestId(id),
  );
  await expect(reviewedCommand).toHaveAttribute("aria-disabled", "true");
  await expect(menu).toBeVisible();
  await expect(reviewedCommand).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(cell(page, id)).toBeFocused();
  await createTimelineFillers(page, incidentId, "Row menu virtualization", 55);
  await openTimeline(page, incidentId);
  await selectCell(page, id);
  await page.keyboard.press("Shift+F10");
  await expect(menu).toBeVisible();
  const scrollport = page
    .getByTestId(gridShellTestId(timelineViewSchemaId))
    .locator(gridScrollportSelector());
  const invokingElement = await cell(page, id).elementHandle();
  const scrolled = await scrollport.evaluate((node) => {
    node.scrollTop = node.scrollTop > 200 ? 0 : node.scrollHeight;
    return node.scrollTop;
  });
  await expect(menu).toHaveCount(0);
  await expect
    .poll(() => scrollport.evaluate((node) => node.scrollTop))
    .toBe(scrolled);
  await expect(scrollport).toBeFocused();
  // RDG keeps its selected cell mounted while the root owns focus. Moving to
  // another visible record releases that retention before the semantic return.
  const loadedRows = await queryViewRows(
    page,
    incidentId,
    timelineViewSchemaId,
  );
  // Default ordering may place the source near either end. Choose the farther
  // endpoint so the source leaves the mounted range, not merely the selection.
  const sourceIndex = loadedRows.findIndex((row) => row.record_id === id);
  expect(sourceIndex).toBeGreaterThanOrEqual(0);
  const distant =
    sourceIndex < loadedRows.length / 2 ? loadedRows.at(-1) : loadedRows[0];
  await selectCell(page, required(distant).record_id);
  await expect
    .poll(() => invokingElement?.evaluate((node) => node.isConnected))
    .toBe(false);
  await selectCell(page, id);
  await page.keyboard.press("Shift+F10");
  const current = required(
    (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
      (row) => row.record_id === id,
    ),
  );
  const removed = await page.request.delete(`${apiBase}/api/v1/records/${id}`, {
    headers: await csrfHeaders(page),
    data: {
      base_row_version: current.row_version,
      client_txn_id: uniqueTxn("row-menu-remove"),
    },
  });
  expect(removed.ok()).toBe(true);
  await expect(menu).toHaveCount(0);
  await expect(scrollport).toBeFocused();

  const member = await createIncidentMemberUser(page, incidentId, {
    display_name: "Menu authority reviewer",
    email: uniqueEmail("row-menu-reviewer"),
    initial_password: "RowMenuEditor1!",
    role: "reviewer",
    mfa_required: false,
    is_deployment_admin: false,
  });
  await sessionTracker.loginTrackedUser(page, {
    createdBy: "timeline-grid-entry",
    purpose: "Row menu authority invalidation",
    email: member.email,
    password: member.initial_password,
    userId: member.user_id,
  });
  const socket = installIncidentSocketMonitor(page, incidentId);
  await openTimeline(page, incidentId);
  await socket.waitForAcceptedSocket();
  await selectCell(page, otherId);
  await page.keyboard.press("Shift+F10");
  await expect(otherMenu).toBeVisible();
  await expect(
    page.getByTestId(timelineRowMarkReviewedButtonTestId(otherId)),
  ).toBeEnabled();
  const membershipPath = `/api/v1/incidents/${incidentId}/memberships/${member.user_id}`;
  expect(
    (
      await testActorRequest.patch(membershipPath, {
        data: { base_membership_version: 1, role: "viewer" },
      })
    ).ok(),
  ).toBe(true);
  // The denied action conceals the rows while exactly one authority read
  // observes the role; no menu-specific polling or authority source is
  // introduced. The viewer observation exposes the rows again in place,
  // read-only, without a scroll back to the row (REQ-03-100).
  let denied = false;
  const authorityReads: string[] = [];
  const authorityRead = responseBarrier(page);
  await installOwnedRoute(
    page,
    "**/api/v1/auth/session",
    async (route, request) => {
      if (!denied || request.method() !== "GET") return route.continue();
      authorityReads.push(request.url());
      if (!(await awaitResponseBarrier(route, authorityRead.promise))) return;
      await route.continue();
    },
  );
  const deniedResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response.url().includes(`/records/${otherId}/`),
  );
  denied = true;
  try {
    await page
      .getByTestId(timelineRowMarkReviewedButtonTestId(otherId))
      .click();
    expect((await deniedResponse).status()).toBe(403);
    await expect(otherMenu).toHaveCount(0);
    await expect(page.getByTestId(timelineInspectorTestId())).toBeVisible();
    await expect.poll(() => authorityReads.length).toBe(1);
    await expect(cell(page, otherId)).toHaveCount(0);
    authorityRead.release();
    await expect(cell(page, otherId)).toHaveAttribute("aria-readonly", "true");
  } finally {
    authorityRead.cancel();
  }
  expect(authorityReads).toHaveLength(1);
  await expectBrowsingStatus(
    page.getByRole("group", { name: "Workbook browsing", exact: true }),
    { continuation: "end" },
  );
  await cell(page, otherId).focus();
  await expect(cell(page, otherId)).toBeFocused();
  await page.keyboard.press("Shift+F10");
  await expect(otherMenu).toBeVisible();
  await expect(
    page.getByTestId(timelineRowMarkReviewedButtonTestId(otherId)),
  ).toBeDisabled();
  await expect(
    page.getByTestId(timelineRowSupersedeButtonTestId(otherId)),
  ).toBeDisabled();
  expect(
    (
      await testActorRequest.delete(membershipPath, {
        data: { base_membership_version: 2 },
      })
    ).status(),
  ).toBe(204);
  await expect(page.getByTestId(incidentLandingTestId("shell"))).toBeVisible();
  await expect(otherMenu).toHaveCount(0);
  await expect(scrollport).toHaveCount(0);
});

test("Timeline native clipboard preserves scalar and rectangular values and rejects malformed representations", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 4);
  const ids = rows.map((row) => row.record_id);
  const first = required(ids[0]);
  const second = required(ids[1]);
  const third = required(ids[2]);
  const fourth = required(ids[3]);
  await externalPatch(page, incidentId, first, synopsis, "a,b");
  await externalPatch(page, incidentId, second, synopsis, 'c,"d"');
  await externalPatch(page, incidentId, first, source, "00123");
  await externalPatch(page, incidentId, second, source, "2026-09-15");
  const raw = "timeline.raw_activity_text";
  const richScalar = '=SUM(A1)\t"quoted"\n界😀 e\u0301\r\nend';
  await externalPatch(page, incidentId, first, raw, richScalar);
  await openTimeline(page, incidentId);
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const attempts: string[] = [];
  page.on("request", (request) => {
    if (request.url().endsWith("/clipboard-paste"))
      attempts.push(required(request.postData()));
  });
  // Real browser copy and paste; the one-column comma regression.
  await selectCell(page, first);
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Control+c");
  const copied = await page.evaluate(async () => {
    const item = (await navigator.clipboard.read())[0];
    return item
      ? {
          plain: await (await item.getType("text/plain")).text(),
          html: await (await item.getType("text/html")).text(),
        }
      : null;
  });
  expect(copied?.plain).toBe('a,b\n"c,""d"""');
  expect(copied?.html).toContain('data-cartulary-clipboard="1"');
  await selectCell(page, third);
  await page.keyboard.press("Control+v");
  await expect
    .poll(
      async () =>
        (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
          (row) => row.record_id === fourth,
        )?.cells[synopsis]?.value,
    )
    .toBe('c,"d"');
  let persisted = await queryViewRows(page, incidentId, timelineViewSchemaId);
  expect(
    persisted.find((row) => row.record_id === third)?.cells[source]?.value,
  ).toBe(required(rows[2]).cells[source]?.value);
  expect(attempts).toHaveLength(1);
  expect(JSON.parse(required(attempts[0]))).toMatchObject({
    format: "tsv",
    header_mode: "none",
    columns: [synopsis],
  });
  // Two columns, leading zeros and date-looking strings.
  await selectCell(page, first);
  await page.keyboard.press("Shift+ArrowRight");
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Control+c");
  await selectCell(page, third);
  await page.keyboard.press("Control+v");
  await expect
    .poll(
      async () =>
        (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
          (row) => row.record_id === fourth,
        )?.cells[source]?.value,
    )
    .toBe("2026-09-15");
  persisted = await queryViewRows(page, incidentId, timelineViewSchemaId);
  expect(
    persisted.find((row) => row.record_id === third)?.cells[source]?.value,
  ).toBe("00123");
  // Marked scalar reverses the export apostrophe, keeping formulas as text.
  const sourceRaw = persisted.find((row) => row.record_id === first)?.cells[raw]
    ?.value;
  await selectCell(page, first, raw);
  await page.keyboard.press("Control+c");
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
    `'${sourceRaw}`,
  );
  await selectCell(page, third, raw);
  await page.keyboard.press("Control+v");
  await expect
    .poll(
      async () =>
        (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
          (row) => row.record_id === third,
        )?.cells[raw]?.value,
    )
    .toBe(sourceRaw);
  // Native paste autosaves; Escape only discards later uncommitted input.
  await page.getByTestId(rowCellTestId(third, raw)).click();
  await expect(editor(page, third, raw)).toBeFocused();
  await page.keyboard.press("Control+a");
  await clipboard(page, 'native, "literal"');
  await expect(editor(page, third, raw)).toHaveValue('native, "literal"');
  const pastedRow = await waitForViewRowByCell(
    page,
    incidentId,
    timelineViewSchemaId,
    raw,
    'native, "literal"',
  );
  expect(pastedRow.record_id).toBe(third);
  await expect(
    page.getByTestId(gridRowTestId(timelineViewSchemaId, third)),
  ).toHaveAttribute(gridRowVersionAttribute, String(pastedRow.row_version));
  await expect(editor(page, third, raw)).toBeFocused();
  await page.keyboard.press("Control+a");
  await page.keyboard.type("uncommitted native draft");
  await expect(editor(page, third, raw)).toHaveValue(
    "uncommitted native draft",
  );
  await page.keyboard.press("Escape");
  await expect(cell(page, third, raw)).toBeFocused();
  await expect(editor(page, third, raw)).toHaveCount(0);
  const before = await queryViewRows(page, incidentId, timelineViewSchemaId);
  expect(before.find((row) => row.record_id === third)).toEqual(pastedRow);
  const attemptCount = attempts.length;
  for (const offered of [
    { "text/csv": '"unterminated', "text/plain": "must not fall back" },
    { "text/plain": "one\ttwo\nshort" },
    {
      "text/html": '<table><tr><td colspan="2">merged</td></tr></table>',
      "text/plain": "must not fall back",
    },
    {
      "text/html":
        '<table data-cartulary-clipboard="99"><tr><td>unknown</td></tr></table>',
    },
    { "text/plain": "x".repeat(8_388_609) },
  ]) {
    await cell(page, third, raw).evaluate((element, representations) => {
      const data = new DataTransfer();
      for (const [type, value] of Object.entries(representations))
        if (value !== undefined) data.setData(type, value);
      element.dispatchEvent(
        new ClipboardEvent("paste", {
          bubbles: true,
          cancelable: true,
          clipboardData: data,
        }),
      );
    }, offered);
    await expect(
      page.locator('.cartulary-grid-live-region[role="alert"]'),
    ).toBeAttached();
    await expect(cell(page, third, raw)).toBeFocused();
  }
  expect(attempts).toHaveLength(attemptCount);
  expect(await queryViewRows(page, incidentId, timelineViewSchemaId)).toEqual(
    before,
  );
  // An explicit empty copied cell clears through the destination field contract.
  await selectCell(page, fourth, raw);
  await page.keyboard.press("Control+c");
  await selectCell(page, third, raw);
  await page.keyboard.press("Control+v");
  await expect
    .poll(
      async () =>
        (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
          (row) => row.record_id === third,
        )?.cells[raw]?.value,
    )
    .toBe("");
  await selectCell(page, third);
  await page.evaluate(async () =>
    navigator.clipboard.write([
      new ClipboardItem({
        "text/html": new Blob(
          [
            "<table><tr><td><span>a<br>b</span></td><td>0042</td></tr><tr><td>=1+1</td><td></td></tr></table>",
          ],
          { type: "text/html" },
        ),
        "text/plain": new Blob(["unused fallback"], { type: "text/plain" }),
      }),
    ]),
  );
  await page.keyboard.press("Control+v");
  await expect
    .poll(
      async () =>
        (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
          (row) => row.record_id === fourth,
        )?.cells[synopsis]?.value,
    )
    .toBe("=1+1");
  persisted = await queryViewRows(page, incidentId, timelineViewSchemaId);
  expect(
    persisted.find((row) => row.record_id === third)?.cells[synopsis]?.value,
  ).toBe("a\nb");
  expect(
    persisted.find((row) => row.record_id === third)?.cells[source]?.value,
  ).toBe("0042");
  expect(
    persisted.find((row) => row.record_id === fourth)?.cells[source]?.value,
  ).toBe("");
});

async function tabTo(page: Page, target: Locator) {
  for (let step = 0; step < 128; step += 1) {
    if (
      await target.evaluateAll((elements) =>
        elements.some((element) => element === document.activeElement),
      )
    )
      return;
    await page.keyboard.press("Tab");
    await page.evaluate(
      () =>
        new Promise<void>((resolve) => requestAnimationFrame(() => resolve())),
    );
  }
  await expect(target).toBeFocused();
}

async function externalPatch(
  page: Page,
  incidentId: string,
  recordId: string,
  fieldKey: string,
  value: string,
) {
  const current = required(
    (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
      (row) => row.record_id === recordId,
    ),
  );
  const response = await page.request.patch(
    `${apiBase}/api/v1/records/${recordId}`,
    {
      headers: await csrfHeaders(page),
      data: {
        view_schema_id: timelineViewSchemaId,
        client_txn_id: uniqueTxn("concurrent-edit"),
        base_row_version: current.row_version,
        changes: [{ field_key: fieldKey, value }],
      },
    },
  );
  expect(response.ok()).toBeTruthy();
}

test("Timeline pointer transitions preserve one edit and open the destination on admission", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 2);
  const id = required(rows[0]).record_id;
  await selectCell(page, id);
  const requests: string[] = [];
  page.on("request", (request) => {
    if (
      request.method() === "PATCH" &&
      request.url().endsWith(`/records/${id}`)
    )
      requests.push(request.postData() ?? "");
  });
  await page.getByTestId(rowCellTestId(id, synopsis)).click();
  await expect(editor(page, id)).toBeFocused();
  expect(
    await editor(page, id).evaluate(
      (element: HTMLInputElement | HTMLTextAreaElement) => ({
        start: element.selectionStart,
        end: element.selectionEnd,
        length: element.value.length,
      }),
    ),
  ).toEqual({
    start: String(required(rows[0]).cells[synopsis]?.value).length,
    end: String(required(rows[0]).cells[synopsis]?.value).length,
    length: String(required(rows[0]).cells[synopsis]?.value).length,
  });
  await page.keyboard.press("Escape");
  await page.getByTestId(rowCellTestId(id, synopsis)).dblclick();
  await expect(editor(page, id)).toBeFocused();
  // A second click may reposition the caret, but never starts another session.
  await page.keyboard.press("End");
  await page.keyboard.type(" pointer");
  const held = await holdBrowserRequest(page, {
    method: "PATCH",
    path: `/api/v1/records/${id}`,
  });
  await page.getByTestId(rowCellTestId(id, source)).click();
  // The queue took the edit, so the clicked cell opens while the server still
  // holds its answer, and the departed cell carries the pending value.
  await expect(editor(page, id, source)).toBeFocused();
  await expect(editor(page, id)).toHaveCount(0);
  await expectCellWriteMarker(cell(page, id), "pending");
  await expect(page.getByTestId(rowCellTestId(id, synopsis))).toHaveText(
    `${required(rows[0]).cells[synopsis]?.value} pointer`,
  );
  await held.waitForHit;
  held.release();
  await expectCellWriteSettled(cell(page, id));
  await expect(editor(page, id, source)).toBeFocused();
  expect(requests).toHaveLength(1);
  await page.keyboard.press("Escape");
  await expect(cell(page, id, source)).toBeFocused();
  await waitForViewRowByCell(
    page,
    incidentId,
    timelineViewSchemaId,
    synopsis,
    `${required(rows[0]).cells[synopsis]?.value} pointer`,
  );
  await page
    .getByTestId(gridRowTestId(timelineViewSchemaId, id))
    .getByRole("checkbox")
    .click();
  await expect(editor(page, id)).toHaveCount(0);
  expect(requests).toHaveLength(1);

  await held.dispose();
  await selectCell(page, id);
  await page.keyboard.type("Accepted after Escape");
  const late = await holdBrowserRequest(page, {
    method: "PATCH",
    path: `/api/v1/records/${id}`,
  });
  await page.keyboard.press("Tab");
  // Tab left on admission; later keys move from its destination while the
  // departed cell stays pending.
  const tabbed = await focusedCellTestId(page);
  expect(tabbed).not.toBeNull();
  expect(tabbed).not.toBe(rowCellTestId(id, synopsis));
  await expectCellWriteMarker(cell(page, id), "pending");
  await late.waitForHit;
  await page.keyboard.press("Escape");
  expect(await focusedCellTestId(page)).toBe(tabbed);
  await page.keyboard.press("Shift+Tab");
  await expect(cell(page, id)).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await expect(cell(page, required(rows[1]).record_id)).toBeFocused();
  late.release();
  await waitForViewRowByCell(
    page,
    incidentId,
    timelineViewSchemaId,
    synopsis,
    "Accepted after Escape",
  );
  await expect(cell(page, required(rows[1]).record_id)).toBeFocused();
  expect(requests).toHaveLength(2);
  expect(await fetchRecordHistoryCount(page, id)).toBe(3);

  await late.dispose();
});

test("Timeline rectangle paste keyboard fill and pointer fill preserve targets", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 3);
  const [first, second, third] = rows.map((row) => row.record_id) as [
    string,
    string,
    string,
  ];
  await selectCell(page, first);
  await clipboard(page, "Pasted one\tShared source\nPasted two\tSecond source");
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  await waitForViewRowByCell(
    page,
    incidentId,
    timelineViewSchemaId,
    synopsis,
    "Pasted two",
  );
  await selectCell(page, first, source);
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Control+d");
  await expect(page.getByTestId(rowCellTestId(second, source))).toHaveText(
    "Shared source",
  );
  await expect(cell(page, second, source)).toBeFocused();
  await selectCell(page, first, source);
  const handle = page.locator(gridFillHandleSelector());
  await expect(handle).toHaveAttribute("aria-hidden", "true");
  await expect(cell(page, first, source)).toHaveAttribute(
    "aria-description",
    /Drag to fill this value/,
  );
  await handle.scrollIntoViewIfNeeded();
  const start = required(await handle.boundingBox());
  const end = required(await cell(page, third, source).boundingBox());
  expect(
    await handle.evaluate((element) => {
      const rect = element.getBoundingClientRect();
      return (
        document
          .elementFromPoint(rect.x + rect.width / 2, rect.y + rect.height / 2)
          ?.closest('[data-cartulary-fill-handle="true"]') === element
      );
    }),
  ).toBe(true);
  await page.mouse.move(start.x + start.width / 2, start.y + start.height / 2);
  await page.mouse.down();
  await page.mouse.move(end.x + end.width / 2, end.y + end.height / 2, {
    steps: 8,
  });
  await page.mouse.up();
  await expect(page.getByTestId(rowCellTestId(third, source))).toHaveText(
    "Shared source",
  );
  const persisted = await queryViewRows(page, incidentId, timelineViewSchemaId);
  for (const id of [first, second, third])
    expect(
      persisted.find((row) => row.record_id === id)?.cells[source]?.value,
    ).toBe("Shared source");
  expect(
    persisted.find((row) => row.record_id === first)?.cells[synopsis]?.value,
  ).toBe("Pasted one");
  expect(
    persisted.find((row) => row.record_id === second)?.cells[synopsis]?.value,
  ).toBe("Pasted two");
  await selectCell(page, first, source);
  let fills = 0;
  page.on("request", (request) => {
    if (request.url().endsWith("/bulk-mutations")) fills += 1;
  });
  await page.keyboard.press("Shift+ArrowLeft");
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Control+d");
  await expect(
    page
      .getByRole("alert")
      .filter({ hasText: "Select a writable one-column range" }),
  ).toHaveText("Select a writable one-column range before using fill down.");
  await page.evaluate(
    () =>
      new Promise<void>((resolve) =>
        requestAnimationFrame(() => requestAnimationFrame(() => resolve())),
      ),
  );
  expect(fills).toBe(0);
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
});

test("Timeline rejected edits keep correction local and preserve rough date text", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 2);
  const id = required(rows[0]).record_id;
  await selectCell(page, id);
  await page.keyboard.type("Unsaved");
  await editor(page, id).fill("Invalid\u0001text");
  await page.keyboard.press("Tab");
  // The server rejects the value after Tab has left. The rejection marks the
  // departed cell and leaves focus at Tab's destination.
  await expectCellWriteMarker(cell(page, id), "invalid");
  await expect(editor(page, id)).toHaveCount(0);
  const afterRejection = await focusedCellTestId(page);
  expect(afterRejection).not.toBeNull();
  expect(afterRejection).not.toBe(rowCellTestId(id, synopsis));
  expect(
    (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
      (row) => row.record_id === id,
    )?.cells[synopsis]?.value,
  ).toBe(required(rows[0]).cells[synopsis]?.value);
  await page.getByTestId(saveStateActionButtonTestId()).click();
  await page.getByTestId(workbookEditRecoveryDiscardButtonTestId()).click();
  await page
    .getByRole("button", { name: "Close recovery", exact: true })
    .click();
  // Discard withdraws the rejected value: the cell carries no write and shows
  // the committed text again.
  await expectCellWriteSettled(cell(page, id));
  await page.getByTestId(rowCellTestId(id, synopsis)).click();
  await expect(editor(page, id)).toHaveValue(
    String(required(rows[0]).cells[synopsis]?.value),
  );
  await editor(page, id).fill("Corrected fact");
  await page.keyboard.press("Enter");
  await waitForViewRowByCell(
    page,
    incidentId,
    timelineViewSchemaId,
    synopsis,
    "Corrected fact",
  );
  await selectCell(page, id, "timeline.activity_utc_text");
  await page.keyboard.type("not-a-timestamp");
  await page.keyboard.press("Enter");
  await waitForViewRowByCell(
    page,
    incidentId,
    timelineViewSchemaId,
    "timeline.activity_utc_text",
    "not-a-timestamp",
  );
  // Longer than its column, so it is cut before the mark.
  const saved = "Concurrent saved fact, with more text than its column shows";
  await selectCell(page, id);
  await page.keyboard.type("My conflict draft");
  const held = await holdBrowserRequest(page, {
    method: "PATCH",
    path: `/api/v1/records/${id}`,
  });
  await page.keyboard.press("Tab");
  await held.waitForHit;
  const destination = await focusedCellTestId(page);
  expect(destination).not.toBeNull();
  await externalPatch(page, incidentId, id, synopsis, saved);
  held.release();
  // The conflict arrives after the editor closed: it marks the departed cell
  // and leaves focus where Tab put it.
  await expectCellWriteMarker(cell(page, id), "conflicted");
  await expect(editor(page, id)).toHaveCount(0);
  expect(await focusedCellTestId(page)).toBe(destination);
  await expect(
    page.getByTestId(conflictMarkerTestId(id, synopsis)),
  ).toBeVisible();
  expect(
    (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
      (row) => row.record_id === id,
    )?.cells[synopsis]?.value,
  ).toBe(saved);
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  await expectConflictMarkClear(
    page,
    id,
    page.getByTestId(rowCellTestId(id, synopsis)).locator(".."),
  );
  // A Find match draws its glyph before the state's, and the mark clears both.
  await cell(page, id).press("Control+f");
  await page.keyboard.type("Concurrent");
  await expect(
    cell(page, id).locator('[data-grid-state-marker="find-match"]'),
  ).toBeVisible();
  await expectConflictMarkClear(
    page,
    id,
    page.getByTestId(rowCellTestId(id, synopsis)).locator(".."),
    ["conflicted", "find-match"],
  );
  await page.keyboard.press("Escape");
  // An open editor keeps its own box beside the mark.
  await page.getByTestId(rowCellTestId(id, synopsis)).click();
  await expect(editor(page, id)).toHaveValue("My conflict draft");
  await expectConflictMarkClear(page, id, editor(page, id));
  await editor(page, id).press("Escape");
  await expect(editor(page, id)).toHaveCount(0);
  // The mark opens the resolver from the keyboard and by pointer.
  await page.getByTestId(conflictMarkerTestId(id, synopsis)).press("Enter");
  await page
    .getByRole("button", { name: "Close conflict recovery", exact: true })
    .click();
  await page.getByTestId(conflictMarkerTestId(id, synopsis)).click();
  await page
    .getByRole("button", { name: "Discard local draft", exact: true })
    .click();
  await expect(page.getByTestId(rowCellTestId(id, synopsis))).toHaveText(saved);
  await expect(cell(page, id)).toBeFocused();
  await page.keyboard.type("Continued after conflict");
  await page.keyboard.press("Enter");
  await waitForViewRowByCell(
    page,
    incidentId,
    timelineViewSchemaId,
    synopsis,
    "Continued after conflict",
  );

  await held.dispose();
});

test("Timeline active drafts survive in-app refresh and stale refresh failure", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 3);
  const id = required(rows.at(-1)).record_id;
  await selectCell(page, id);
  await page.keyboard.type("Draft kept through refresh");
  const scrollport = page
    .getByTestId(gridShellTestId(timelineViewSchemaId))
    .locator(gridScrollportSelector());
  const before = await scrollport.evaluate((element) => ({
    top: element.scrollTop,
    left: element.scrollLeft,
  }));
  const queryPath = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/query`;
  let releaseRefresh!: () => void;
  let queryCaptured!: () => void;
  const refreshGateBarrier = responseBarrier(page);
  releaseRefresh = refreshGateBarrier.release;
  const refreshGate = refreshGateBarrier.promise;
  const capturedBarrier = responseBarrier(page);
  queryCaptured = capturedBarrier.release;
  const captured = capturedBarrier.promise;
  const refreshRequests: string[] = [];
  const holdFirstRefresh = async (route: Route) => {
    refreshRequests.push(route.request().postData() ?? "");
    if (refreshRequests.length > 1) {
      await route.continue();
      return;
    }
    const response = await route.fetch();
    queryCaptured();
    if (!(await awaitResponseBarrier(route, refreshGate))) return;
    await route.fulfill({ response });
  };
  // Keep interception installed through the stale-snapshot recovery read.
  // A one-use route can retire its interception while that immediate read starts.
  await installOwnedRoute(page, `**${queryPath}`, holdFirstRefresh);
  try {
    await createViewRow(page, incidentId, timelineViewSchemaId, {
      client_txn_id: uniqueTxn("live-create"),
      [synopsis]: "Concurrent new row",
    });
    await captured;
    await externalPatch(
      page,
      incidentId,
      id,
      source,
      "Newer source during refresh",
    );
    await expect(page.getByTestId(rowCellTestId(id, source))).toHaveText(
      "Newer source during refresh",
    );
    await expect(editor(page, id)).toHaveValue("Draft kept through refresh");
    await expect(editor(page, id)).toBeFocused();
    releaseRefresh();
    await expect(
      page.locator('[data-grid-data-state="refreshing"]'),
    ).toHaveCount(0);
    // Live create and patch invalidations may coalesce into another refresh;
    // every recovery read must keep this query's exact request bytes.
    expect(refreshRequests.length).toBeGreaterThan(1);
    expect(new Set(refreshRequests).size).toBe(1);
    await expect(editor(page, id)).toHaveValue("Draft kept through refresh");
    await expect(editor(page, id)).toBeFocused();
    expect(
      await scrollport.evaluate((element) => ({
        top: element.scrollTop,
        left: element.scrollLeft,
      })),
    ).toEqual(before);
    await expect(page.getByTestId(rowCellTestId(id, source))).toHaveText(
      "Newer source during refresh",
    );

    releaseRefresh();

    await removeOwnedRoute(page, `**${queryPath}`, holdFirstRefresh);
  } finally {
    refreshGateBarrier.cancel();
  }
  await page.keyboard.press("Home");
  await page.keyboard.press("ArrowRight");
  // An authoritative sort-key update moves the active record from the end
  // to the beginning of the query while its synopsis remains uncommitted.
  await externalPatch(
    page,
    incidentId,
    id,
    "timeline.activity_utc_text",
    "2026-04-10T12:00:00Z",
  );
  await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("reorder-refresh"),
    [synopsis]: "Concurrent sort refresh",
  });
  await expect(
    page.locator('[role="row"][data-grid-record-id]').first(),
  ).toHaveAttribute("data-grid-record-id", id);
  await expect(editor(page, id)).toHaveValue("Draft kept through refresh");
  await expect(editor(page, id)).toBeFocused();
  expect(
    await editor(page, id).evaluate(
      (element: HTMLInputElement | HTMLTextAreaElement) =>
        element.selectionStart,
    ),
  ).toBe(1);
  const reordered = await queryViewRows(page, incidentId, timelineViewSchemaId);
  expect(required(reordered[0]).record_id).toBe(id);
  expect(required(reordered[0]).cells[synopsis]?.value).toBe(
    required(rows.at(-1)).cells[synopsis]?.value,
  );
  await installOwnedRoute(
    page,
    `**${queryPath}`,
    async (route) =>
      fulfillOperationError(route, "queryWorkbookView", 500, "internal_error"),
    { times: 1 },
  );
  const failedRefresh = page.waitForResponse(
    (response) =>
      response.url().endsWith(queryPath) && response.status() === 500,
  );
  await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("live-create-failure"),
    [synopsis]: "Another concurrent row",
  });
  await failedRefresh;
  await expect(editor(page, id)).toHaveValue("Draft kept through refresh");
  await expect(editor(page, id)).toBeFocused();
  await page.keyboard.press("Enter");
  await waitForViewRowByCell(
    page,
    incidentId,
    timelineViewSchemaId,
    synopsis,
    "Draft kept through refresh",
  );
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
});

test("Timeline virtualization retains the draft and semantic cell without mounting every row", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 70);
  const id = required(rows[0]).record_id;
  await selectCell(page, id);
  await page.keyboard.type("Virtualized retained draft");
  const scrollport = page
    .getByTestId(gridShellTestId(timelineViewSchemaId))
    .locator(gridScrollportSelector());
  await scrollport.hover();
  await page.mouse.wheel(0, 100_000);
  // RDG pins one active row to preserve its editor, while ordinary rows unmount.
  await expect(
    page.locator(
      `[role="row"][data-grid-record-id="${required(rows[1]).record_id}"]`,
    ),
  ).toHaveCount(0);
  await expect
    .poll(() => page.locator('[role="row"][data-grid-record-id]').count())
    .toBeLessThan(40);
  expect(
    await editor(page, id).evaluate((element) => {
      const viewport = element
        .closest('[role="grid"]')
        ?.getBoundingClientRect();
      const rect = element.getBoundingClientRect();
      return viewport !== undefined && rect.bottom <= viewport.top;
    }),
  ).toBe(true);
  await page.mouse.wheel(0, -100_000);
  await expect
    .poll(() => scrollport.evaluate((element) => element.scrollTop))
    .toBe(0);
  await expect(editor(page, id)).toHaveValue("Virtualized retained draft");
  await expect(editor(page, id)).toBeFocused();
  await page.keyboard.type(" continued");
  await page.keyboard.press("Enter");
  await waitForViewRowByCell(
    page,
    incidentId,
    timelineViewSchemaId,
    synopsis,
    "Virtualized retained draft continued",
  );
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
});

test("Timeline spreadsheet keys commit and navigate across multiple rows", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("GRID-KEYS"),
    "Timeline spreadsheet keyboard capture",
  );
  for (let index = 0; index < 3; index += 1) {
    await createViewRow(page, incidentId, timelineViewSchemaId, {
      client_txn_id: uniqueTxn("grid-key-seed"),
      [synopsis]: `Seed ${index}`,
    });
  }
  await openTimeline(page, incidentId);
  const rows = await queryViewRows(page, incidentId, timelineViewSchemaId);
  const first = required(rows[0]).record_id;
  await tabTo(page, cell(page, first));
  for (let index = 0; index < rows.length; index += 1) {
    const id = required(rows[index]).record_id;
    await expect(cell(page, id)).toBeFocused();
    await page.keyboard.type(`Keyboard row ${index}`);
    await expect(editor(page, id)).toHaveValue(`Keyboard row ${index}`);
    await page.keyboard.press("Tab");
    await expect(cell(page, id, source)).toBeFocused();
    await page.keyboard.type(`Source ${index}`);
    await page.keyboard.press("Shift+Tab");
    await expect(cell(page, id)).toBeFocused();
    await page.keyboard.press("Enter");
  }
  const summaryDraft = page.getByTestId(draftCellTestId(synopsis));
  await expect(summaryDraft).toBeFocused();
  // Every Timeline text field admits a line break, so Alt+Enter adds one in
  // each cell of the new row and moves nowhere. Shift+Enter moves up from the
  // new row to the last row, and an empty new row stays uncreated.
  await page.keyboard.press("Alt+Enter");
  await expect(summaryDraft).toBeFocused();
  await expect(summaryDraft).toHaveValue("\n");
  await summaryDraft.fill("");
  await page.keyboard.press("Shift+Enter");
  await expect(cell(page, required(rows[2]).record_id)).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(summaryDraft).toBeFocused();
  await page.keyboard.press("Tab");
  const sourceDraft = page.getByTestId(draftCellTestId(source));
  await expect(sourceDraft).toBeFocused();
  await page.keyboard.press("Alt+Enter");
  await expect(sourceDraft).toBeFocused();
  await expect(sourceDraft).toHaveValue("\n");
  await sourceDraft.fill("");
  await page.keyboard.press("Shift+Enter");
  await expect(cell(page, required(rows[2]).record_id, source)).toBeFocused();
  await expect(sourceDraft).toHaveValue("");
  // From a cell that is not being edited, Shift+Enter moves up as well.
  await page.keyboard.press("Shift+Enter");
  await expect(cell(page, required(rows[1]).record_id, source)).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(cell(page, required(rows[2]).record_id, source)).toBeFocused();
  await page.keyboard.press("ArrowLeft");
  await expect(cell(page, required(rows[2]).record_id)).toBeFocused();
  await page.keyboard.press("ArrowUp");
  await expect(cell(page, required(rows[1]).record_id)).toBeFocused();
  const fields = requireViewContract(timelineViewSchemaId).defaultVisibleFields;
  const firstField = required(fields[0]);
  const lastField = required(fields.at(-1));
  await page.keyboard.press("End");
  await expect(
    cell(page, required(rows[1]).record_id, lastField),
  ).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(
    cell(page, required(rows[2]).record_id, firstField),
  ).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await expect(
    cell(page, required(rows[1]).record_id, lastField),
  ).toBeFocused();
  await page.keyboard.press("Enter");
  await page.keyboard.press("Tab");
  const draftFields = fields.filter(
    (field) =>
      requireViewContract(timelineViewSchemaId).fieldMap[field]?.writeKind !==
      "read_only",
  );
  for (const field of draftFields) {
    await expect(page.getByTestId(draftCellTestId(field))).toBeFocused();
    await page.keyboard.press("Tab");
  }
  await expect
    .poll(() =>
      page
        .getByTestId(gridShellTestId(timelineViewSchemaId))
        .evaluate((element) => element.contains(document.activeElement)),
    )
    .toBe(false);
  expect(
    await queryViewRows(page, incidentId, timelineViewSchemaId),
  ).toHaveLength(3);
  const saved = await queryViewRows(page, incidentId, timelineViewSchemaId);
  for (let index = 0; index < rows.length; index += 1) {
    const row = required(
      saved.find(
        (candidate) => candidate.record_id === required(rows[index]).record_id,
      ),
    );
    expect(row.cells[synopsis]?.value).toBe(`Keyboard row ${index}`);
    expect(row.cells[source]?.value).toBe(`Source ${index}`);
  }
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  // Shift+Enter leaves a filled new row upwards at once. The row is created
  // once, and its acceptance leaves focus where the analyst went.
  const held = await holdBrowserRequest(page, {
    method: "POST",
    path: `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/rows`,
  });
  await summaryDraft.click();
  await page.keyboard.type("Left upwards");
  await held.waitForHit;
  await page.keyboard.press("Shift+Enter");
  await expect(cell(page, required(rows[2]).record_id)).toBeFocused();
  held.release();
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  await expect(cell(page, required(rows[2]).record_id)).toBeFocused();
  expect(held.hitCount()).toBe(1);
  await held.dispose();
  expect(
    (await queryViewRows(page, incidentId, timelineViewSchemaId)).filter(
      (row) => row.cells[synopsis]?.value === "Left upwards",
    ),
  ).toHaveLength(1);
});

test("A shrinking grid keeps its focused cell in view", async ({ page }) => {
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("GRID-SHRINK"),
    "Timeline grid size regression",
  );
  // Dated rows have a fixed order; row 30 of 40 can rest on the lower edge.
  await createTimelineFillers(page, incidentId, "shrink filler", 40, {
    occurredAtStart: "2026-04-02T00:00:00Z",
  });
  await openTimeline(page, incidentId);
  const id = required(
    (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
      (row) => row.cells[synopsis]?.value === "shrink filler 30",
    ),
  ).record_id;
  const grid = page.locator(gridScrollportSelector());
  const gridScroll = () =>
    grid.evaluate((node) => ({ left: node.scrollLeft, top: node.scrollTop }));
  /** The cell, and the edges of the grid's rows, in viewport pixels. */
  const place = () =>
    cell(page, id).evaluate((node, selector) => {
      const scrollport = node.closest<HTMLElement>(selector);
      if (!scrollport) throw new Error("Expected the cell inside its grid");
      const box = node.getBoundingClientRect();
      const port = scrollport.getBoundingClientRect();
      let viewBottom =
        port.top + scrollport.clientTop + scrollport.clientHeight;
      // A new row held at the lower edge covers the rows under it.
      for (const held of scrollport.querySelectorAll(
        '[data-cartulary-grid-draft-row="true"] [role="gridcell"]',
      )) {
        const rect = held.getBoundingClientRect();
        if (
          getComputedStyle(held).position === "sticky" &&
          rect.bottom >= viewBottom - 1
        )
          viewBottom = Math.min(viewBottom, rect.top);
      }
      return {
        bottom: box.bottom,
        right: box.right,
        viewBottom,
        viewRight: port.left + scrollport.clientLeft + scrollport.clientWidth,
      };
    }, gridScrollportSelector());
  const scrollBy = (left: number, top: number) =>
    grid.evaluate(
      (node, by) => {
        // The scroll position is a whole number of pixels: round up, so
        // that an edge the cell is moved to does not cut it.
        node.scrollLeft = Math.ceil(node.scrollLeft + by.left);
        node.scrollTop = Math.ceil(node.scrollTop + by.top);
      },
      { left, top },
    );

  // Height. The focused cell rests on the lower edge; the grid loses 60 px
  // and scrolls just far enough to show the cell.
  await selectCell(page, id);
  let now = await place();
  await scrollBy(0, now.bottom - now.viewBottom);
  const rested = await place();
  expect(rested.bottom).toBeLessThanOrEqual(rested.viewBottom);
  expect(rested.bottom).toBeGreaterThan(rested.viewBottom - 1.5);
  await viewportSettlesAt(page, { width: 1440, height: 840 });
  await expect
    .poll(async () => (await place()).viewBottom)
    .toBeLessThan(rested.viewBottom - 30);
  await expect
    .poll(async () => {
      const kept = await place();
      return kept.bottom - kept.viewBottom;
    })
    .toBeLessThanOrEqual(1);
  now = await place();
  expect(now.bottom).toBeGreaterThan(now.viewBottom - 1.5);
  await expect(cell(page, id)).toBeFocused();

  // A grid that grows moves nothing.
  const shrunk = await gridScroll();
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await expect
    .poll(async () => (await place()).viewBottom)
    .toBeGreaterThan(now.viewBottom + 30);
  expect(await gridScroll()).toEqual(shrunk);

  // Width. The grid's inline end would cut 60 px off the focused cell.
  now = await place();
  expect(now.right).toBeLessThanOrEqual(now.viewRight);
  const narrow = Math.round(1440 - (now.viewRight - now.right) - 60);
  await viewportSettlesAt(page, { width: narrow, height: 900 });
  await expect
    .poll(async () => (await place()).viewRight)
    .toBeLessThan(now.viewRight - 30);
  await expect
    .poll(async () => {
      const kept = await place();
      return kept.right - kept.viewRight;
    })
    .toBeLessThanOrEqual(1);
  now = await place();
  expect(now.right).toBeGreaterThan(now.viewRight - 1.5);
  await expect(cell(page, id)).toBeFocused();

  // A cell the analyst left cut by the grid's edge stays as it is.
  await scrollBy(-40, 0);
  now = await place();
  expect(now.right).toBeGreaterThan(now.viewRight + 30);
  const cut = await gridScroll();
  await viewportSettlesAt(page, { width: narrow - 50, height: 900 });
  await expect
    .poll(async () => (await place()).viewRight)
    .toBeLessThan(now.viewRight - 30);
  expect(await gridScroll()).toEqual(cut);
});

test("Timeline text cells keep their line breaks through a grid edit", async ({
  page,
}) => {
  const contract = requireViewContract(timelineViewSchemaId);
  const fields = contract.defaultVisibleFields.filter(
    (field) =>
      contract.fieldMap[field]?.stringContractId === "timeline_visible_text_v1",
  );
  expect(fields).toHaveLength(10);
  // Every line ending the contract stores: Windows, old Macintosh and Unix.
  const seeded = (field: string) => `first ${field}\r\nsecond\rthird\nfourth`;
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("GRID-LINES"),
    "Timeline source line breaks",
  );
  await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("grid-lines-seed"),
    ...Object.fromEntries(fields.map((field) => [field, seeded(field)])),
  });
  await openTimeline(page, incidentId);
  const id = required(
    (await queryViewRows(page, incidentId, timelineViewSchemaId))[0],
  ).record_id;
  const saved = async (field: string) =>
    required(
      (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
        (row) => row.record_id === id,
      ),
    ).cells[field]?.value;
  const open = async (field: string) => {
    await scrollGridCellIntoView({
      page,
      surface: timelineViewSchemaId,
      recordId: id,
      cellKey: field,
    });
    await page.getByTestId(rowCellTestId(id, field)).click();
    await expect(editor(page, id, field)).toBeFocused();
  };
  for (const field of fields) {
    // One character typed after the existing text changes nothing else.
    // Shift+Enter saves it: there is no row above, so the cell keeps focus.
    await open(field);
    await page.keyboard.type("!");
    await page.keyboard.press("Shift+Enter");
    await expect(cell(page, id, field)).toBeFocused();
    await expect
      .poll(() => saved(field), { message: field })
      .toBe(`${seeded(field)}!`);
    // Alt+Enter adds a line break, which Undo takes back as it does typing.
    await open(field);
    const typed = await editor(page, id, field).inputValue();
    await page.keyboard.press("Alt+Enter");
    await expect(editor(page, id, field)).toBeFocused();
    await expect(editor(page, id, field)).toHaveValue(`${typed}\n`);
    await page.keyboard.press("Control+z");
    await expect(editor(page, id, field)).toHaveValue(typed);
    await page.keyboard.press("Alt+Enter");
    await page.keyboard.type("added");
    await page.keyboard.press("Tab");
    await expect
      .poll(() => saved(field), { message: field })
      .toBe(`${seeded(field)}!\nadded`);
  }
});

test("Timeline first input creates once and retains typing through acknowledgement", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("GRID-CREATE"),
    "Timeline continuous rough capture",
  );
  await openTimeline(page, incidentId);
  const path = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/rows`;
  const held = await holdBrowserRequest(page, { method: "POST", path });
  const submissions: unknown[] = [];
  page.on("request", (request) => {
    if (
      ["POST", "PATCH"].includes(request.method()) &&
      (request.url().endsWith(path) ||
        request.url().includes("/api/v1/records/"))
    )
      submissions.push({
        method: request.method(),
        payload: request.postDataJSON(),
      });
  });
  {
    const draft = page.getByTestId(draftCellTestId(synopsis));
    await scrollGridTargetIntoView({
      page,
      surface: timelineViewSchemaId,
      targetTestId: draftCellTestId(synopsis),
    });
    await tabTo(page, draft);
    const originalDraftId = await draft.getAttribute("id");
    await page.keyboard.type("First");
    await held.waitForHit;
    await page.keyboard.press("Enter");
    await page.keyboard.type(" continuous fact");
    await expect(draft).toHaveValue("First continuous fact");
    expect(held.hitCount()).toBe(1);
    await page.keyboard.press("Home");
    await page.keyboard.press("ArrowRight");
    expect(
      await draft.evaluate(
        (element: HTMLTextAreaElement) => element.selectionStart,
      ),
    ).toBe(1);
    held.release();
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    const rows = await queryViewRows(page, incidentId, timelineViewSchemaId);
    expect(rows).toHaveLength(1);
    const id = required(rows[0]).record_id;
    await expect(editor(page, id)).toBeFocused();
    await expect(editor(page, id)).toHaveValue("First continuous fact");
    expect(
      await editor(page, id).evaluate(
        (element: HTMLTextAreaElement) => element.selectionStart,
      ),
    ).toBe(1);
    await page.keyboard.press("End");
    await page.keyboard.type(" continued");
    await page.keyboard.press("Enter");
    await expect(page.getByTestId(draftCellTestId(synopsis))).toBeFocused();
    await expect(editor(page, id)).toHaveCount(0);
    await expect(
      page.getByTestId(draftCellTestId(synopsis)),
    ).not.toHaveAttribute("id", required(originalDraftId));
    await waitForViewRowByCell(
      page,
      incidentId,
      timelineViewSchemaId,
      synopsis,
      "First continuous fact continued",
    );
    expect(
      await queryViewRows(page, incidentId, timelineViewSchemaId),
    ).toHaveLength(1);
    for (const label of ["Second keyboard capture", "Third keyboard capture"]) {
      const holdDuplicate = label.startsWith("Second");
      const createGate = holdDuplicate
        ? await holdBrowserRequest(page, { method: "POST", path })
        : null;
      const patchGate = holdDuplicate
        ? await holdBrowserRequest(page, {
            method: "PATCH",
            path: (path) => /^\/api\/v1\/records\/[^/?]+$/u.test(path),
          })
        : null;
      {
        await expect(page.getByTestId(draftCellTestId(synopsis))).toBeFocused();
        await page.keyboard.type(label);
        if (createGate !== null && patchGate !== null) {
          await createGate.waitForHit;
          createGate.release();
          await patchGate.waitForHit;
          const capturing = required(
            (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
              (row) => row.record_id !== id,
            ),
          );
          await expect(editor(page, capturing.record_id)).toHaveValue(label);
          await expect(editor(page, capturing.record_id)).toBeFocused();
        } else {
          // Tab leaves the created row only once typing has been handed to
          // it; pressed sooner, it moves within the new row.
          await expect(
            page.getByTestId(draftCellTestId(synopsis)),
          ).not.toBeFocused();
        }
        // Tab must join the identical follow-on patch already in flight.
        await page.keyboard.press("Tab");
        patchGate?.release();
        const created = await waitForViewRowByCell(
          page,
          incidentId,
          timelineViewSchemaId,
          synopsis,
          label,
        );
        expect(created.record_id, JSON.stringify(submissions)).not.toBe(id);
        await expect(cell(page, created.record_id, source)).toBeFocused();
        await expect(editor(page, created.record_id)).toHaveCount(0);
        if (patchGate !== null) expect(patchGate.hitCount()).toBe(1);
        await page.keyboard.type(`Source for ${label}`);
        await page.keyboard.press("Shift+Tab");
        await expect(cell(page, created.record_id)).toBeFocused();
        await page.keyboard.press("Enter");
        await waitForViewRowByCell(
          page,
          incidentId,
          timelineViewSchemaId,
          source,
          `Source for ${label}`,
        );

        await createGate?.dispose();
        await patchGate?.dispose();
      }
    }
    expect(
      await queryViewRows(page, incidentId, timelineViewSchemaId),
    ).toHaveLength(3);
    await expect(page.getByTestId(draftCellTestId(synopsis))).toBeFocused();
    const navigationGate = await holdBrowserRequest(page, {
      method: "POST",
      path,
    });
    {
      await page
        .getByTestId(draftCellTestId(synopsis))
        .fill("Accepted draft navigation");
      await navigationGate.waitForHit;
      await page.keyboard.press("Enter");
      navigationGate.release();
      const created = await waitForViewRowByCell(
        page,
        incidentId,
        timelineViewSchemaId,
        synopsis,
        "Accepted draft navigation",
      );
      await expect(editor(page, created.record_id)).toHaveCount(0);
      await expect(page.getByTestId(draftCellTestId(synopsis))).toBeFocused();
      expect(await fetchRecordHistoryCount(page, created.record_id)).toBe(1);
      expect(
        await queryViewRows(page, incidentId, timelineViewSchemaId),
      ).toHaveLength(4);

      await navigationGate.dispose();
    }
    await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);

    await held.dispose();
  }
});

test("Timeline uncertain creation replays exactly through refresh without losing input", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("GRID-RECOVER"),
    "Timeline uncertain capture recovery",
  );
  await openTimeline(page, incidentId);
  const path = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/rows`;
  const attempts: string[] = [];
  const changeSets: string[] = [];
  let createdRecordId = "";
  const replayGateBarrier = responseBarrier(page);
  const releaseReplay = replayGateBarrier.release;
  const replayGate = replayGateBarrier.promise;
  const responseLostBarrier = responseBarrier(page);
  const reportLoss = responseLostBarrier.release;
  const responseLost = responseLostBarrier.promise;
  await installOwnedRoute(page, `**${path}`, async (route) => {
    attempts.push(required(route.request().postData()));
    if (attempts.length > 1)
      if (!(await awaitResponseBarrier(route, replayGate))) return;
    const response = await route.fetch();
    expect(response.status()).toBe(attempts.length === 1 ? 201 : 200);
    const body = await response.json();
    changeSets.push(body.data.change_set_id);
    createdRecordId = body.data.row.record_id;
    if (attempts.length === 1) {
      await route.abort("connectionfailed");
      reportLoss();
    } else await route.fulfill({ response });
  });
  try {
    const draft = page.getByTestId(draftCellTestId(synopsis));
    await scrollGridTargetIntoView({
      page,
      surface: timelineViewSchemaId,
      targetTestId: draftCellTestId(synopsis),
    });
    await draft.focus();
    await page.keyboard.insertText("Uncertain fact");
    await responseLost;
    await expect(draft).toHaveValue("Uncertain fact");
    await expect(draft).toBeFocused();
    await page.keyboard.type(" still typing");
    const queryPath = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/query`;
    const refreshed = page.waitForResponse(
      (response) => response.url().endsWith(queryPath) && response.ok(),
    );
    await createViewRow(page, incidentId, timelineViewSchemaId, {
      client_txn_id: uniqueTxn("refresh-uncertain"),
      [synopsis]: "Other analyst fact",
    });
    await refreshed;
    await expect(draft).toHaveValue("Uncertain fact still typing");
    await expect(draft).toBeFocused();
    releaseReplay();
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    expect(attempts.length).toBeGreaterThanOrEqual(2);
    expect(new Set(attempts).size).toBe(1);
    expect(new Set(changeSets).size).toBe(1);
    await expect(editor(page, createdRecordId)).toHaveValue(
      "Uncertain fact still typing",
    );
    await expect(editor(page, createdRecordId)).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(cell(page, createdRecordId)).toBeFocused();
    await expect(
      page.getByTestId(rowCellTestId(createdRecordId, synopsis)),
    ).toHaveText("Uncertain fact still typing");
    const saved = await queryViewRows(page, incidentId, timelineViewSchemaId);
    expect(saved).toHaveLength(2);
    expect(
      saved.find((row) => row.record_id === createdRecordId)?.cells[synopsis]
        ?.value,
    ).toBe("Uncertain fact still typing");
    expect(await fetchRecordHistoryCount(page, createdRecordId)).toBe(2);
    await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);

    releaseReplay();
  } finally {
    replayGateBarrier.cancel();
    if (!page.isClosed()) await removeOwnedRoute(page, `**${path}`);
  }
});

test("Timeline paste retains committed creates through lost response navigation and failed refresh", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 2);
  const unrelated = required(rows[0]).record_id;
  const target = required(rows[1]).record_id;
  const path = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/clipboard-paste`;
  const queryPath = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/query`;
  const attempts: string[] = [];
  const changes: string[] = [];
  let failReads = false;
  let holdRefresh = false;
  const refreshGateBarrier = responseBarrier(page);
  const releaseRefresh = refreshGateBarrier.release;
  const refreshGate = refreshGateBarrier.promise;
  const refreshHitBarrier = responseBarrier(page);
  const reportRefreshHit = refreshHitBarrier.release;
  const refreshHit = refreshHitBarrier.promise;
  const lostBarrier = responseBarrier(page);
  const reportLoss = lostBarrier.release;
  const lost = lostBarrier.promise;
  const gateBarrier = responseBarrier(page);
  const releaseReplay = gateBarrier.release;
  const gate = gateBarrier.promise;
  await installOwnedRoute(page, `**${queryPath}`, async (route) => {
    if (failReads) {
      await fulfillOperationError(
        route,
        "queryWorkbookView",
        500,
        "internal_error",
      );
      return;
    }
    if (holdRefresh) {
      reportRefreshHit();
      if (!(await awaitResponseBarrier(route, refreshGate))) return;
    }
    await route.continue();
  });
  await installOwnedRoute(page, `**${path}`, async (route) => {
    attempts.push(required(route.request().postData()));
    const response = await route.fetch();
    expect(response.status()).toBe(200);
    const result = await response.json();
    changes.push(result.data.change_set_id);
    if (attempts.length === 1) {
      await route.abort("connectionfailed");
      reportLoss();
    } else {
      if (!(await awaitResponseBarrier(route, gate))) return;
      failReads = true;
      await route.fulfill({ response });
    }
  });
  try {
    await selectCell(page, target);
    await clipboard(page, "Captured update\nCaptured new record");
    await lost;
    await page.getByRole("tab", { name: "Hosts", exact: true }).click();
    await page.getByRole("tab", { name: "Timeline", exact: true }).click();
    await expect(
      page.getByTestId(timelineMutationSubstrateReadyTestId()),
    ).toBeVisible();
    await externalPatch(page, incidentId, target, source, "Intervening source");
    const before = await fetchRecordHistoryCount(page, target);
    await openRecoveryItem(page, /^(Paste|Fill|Tag assignment) ·/);
    await viewportSettlesAt(page, { width: 390, height: 360 });
    const retry = page.getByRole("button", {
      name: "Send again",
      exact: true,
    });
    await tabTo(page, retry);
    const recovery = page.getByRole("region", {
      name: "Workbook recovery",
      exact: true,
    });
    const replayScroll = await recovery.evaluate((element) => {
      element.scrollTop = 24;
      return element.scrollTop;
    });
    expect(replayScroll).toBeGreaterThan(0);
    await page.evaluate(
      () =>
        new Promise<void>((resolve) =>
          requestAnimationFrame(() => requestAnimationFrame(() => resolve())),
        ),
    );
    await page.keyboard.press("Enter");
    await expect.poll(() => attempts.length).toBe(2);
    await expect(retry).toHaveCount(1);
    await expect(retry).toBeFocused();
    await expect(retry).toHaveAttribute("aria-busy", "true");
    await expect(retry).toHaveAttribute("aria-disabled", "true");
    await expect(
      recovery.getByRole("textbox", { name: "Original batch input" }),
    ).toHaveValue("Captured update\nCaptured new record");
    expect(await retry.evaluate((element) => element.isConnected)).toBe(true);
    expect(
      await recovery.evaluate(
        (element) => element.scrollHeight - element.clientHeight,
      ),
    ).toBeGreaterThanOrEqual(replayScroll);
    expect(await recovery.evaluate((element) => element.scrollTop)).toBe(
      replayScroll,
    );
    await page.keyboard.press("Enter");
    expect(attempts).toHaveLength(2);
    await page
      .getByRole("button", { name: "Close recovery", exact: true })
      .click();
    await viewportSettlesAt(page, { width: 1440, height: 900 });
    await scrollGridCellIntoView({
      page,
      surface: timelineViewSchemaId,
      recordId: unrelated,
      cellKey: synopsis,
    });
    await page.getByTestId(rowCellTestId(unrelated, synopsis)).click();
    await editor(page, unrelated).fill("Newer typing survives");
    releaseReplay();
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await expect(editor(page, unrelated)).toBeFocused();
    await expect(editor(page, unrelated)).toHaveValue("Newer typing survives");
    await openRecoveryItem(page, /^(Paste|Fill|Tag assignment) ·/);
    failReads = false;
    const refresh = page.getByRole("button", {
      name: "Retry refresh",
      exact: true,
    });
    await viewportSettlesAt(page, { width: 390, height: 360 });
    await tabTo(page, refresh);
    holdRefresh = true;
    const refreshScroll = await recovery.evaluate((element) => {
      element.scrollTop = 24;
      return element.scrollTop;
    });
    expect(refreshScroll).toBeGreaterThan(0);
    await page.evaluate(
      () =>
        new Promise<void>((resolve) =>
          requestAnimationFrame(() => requestAnimationFrame(() => resolve())),
        ),
    );
    await page.keyboard.press("Enter");
    await refreshHit;
    await expect(refresh).toHaveCount(1);
    await expect(refresh).toBeFocused();
    await expect(refresh).toHaveAttribute("aria-busy", "true");
    await expect(refresh).toHaveAttribute("aria-disabled", "true");
    expect(await refresh.evaluate((element) => element.isConnected)).toBe(true);
    expect(await recovery.evaluate((element) => element.scrollTop)).toBe(
      refreshScroll,
    );
    expect(attempts).toHaveLength(2);
    releaseRefresh();
    holdRefresh = false;
    await expect(refresh).toHaveCount(0);
    await expect(
      recovery.getByRole("status", { name: "Paste outcome" }),
    ).toBeFocused();
    expect(await recovery.evaluate((element) => element.scrollTop)).toBe(
      refreshScroll,
    );
    expect(attempts).toEqual([attempts[0], attempts[0]]);
    const capturedTxn = JSON.parse(required(attempts[0])).client_txn_id;
    expect(capturedTxn).toBeTruthy();
    expect(JSON.parse(required(attempts[1])).client_txn_id).toBe(capturedTxn);
    expect(changes).toEqual([changes[0], changes[0]]);
    await viewportSettlesAt(page, { width: 1440, height: 900 });
    const saved = await queryViewRows(page, incidentId, timelineViewSchemaId);
    expect(saved).toHaveLength(3);
    expect(
      saved.find((row) => row.record_id === target)?.cells[source]?.value,
    ).toBe("Intervening source");
    expect(await fetchRecordHistoryCount(page, target)).toBe(before);
    expect(attempts).toHaveLength(2);

    releaseReplay();
    releaseRefresh();
  } finally {
    gateBarrier.cancel();
    refreshGateBarrier.cancel();
    if (!page.isClosed()) {
      await removeOwnedRoute(page, `**${path}`);
      await removeOwnedRoute(page, `**${queryPath}`);
    }
  }
});

test("Timeline batch recovery honors newer scroll and pointer intent during held replay and refresh", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 2);
  const target = required(rows[1]).record_id;
  const path = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/clipboard-paste`;
  const queryPath = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/query`;
  const attempts: string[] = [];
  let failReads = false;
  let holdRefresh = false;
  let reportLoss!: () => void;
  let reportReplay!: () => void;
  let reportRefresh!: () => void;
  let releaseReplay!: () => void;
  let releaseRefresh!: () => void;
  const lossBarrier = responseBarrier(page);
  reportLoss = lossBarrier.release;
  const loss = lossBarrier.promise;
  const replayHitBarrier = responseBarrier(page);
  reportReplay = replayHitBarrier.release;
  const replayHit = replayHitBarrier.promise;
  const refreshHitBarrier = responseBarrier(page);
  reportRefresh = refreshHitBarrier.release;
  const refreshHit = refreshHitBarrier.promise;
  const replayGateBarrier = responseBarrier(page);
  releaseReplay = replayGateBarrier.release;
  const replayGate = replayGateBarrier.promise;
  const refreshGateBarrier = responseBarrier(page);
  releaseRefresh = refreshGateBarrier.release;
  const refreshGate = refreshGateBarrier.promise;
  await installOwnedRoute(page, `**${queryPath}`, async (route) => {
    if (failReads) {
      await fulfillOperationError(
        route,
        "queryWorkbookView",
        500,
        "internal_error",
      );
      return;
    }
    if (holdRefresh) {
      reportRefresh();
      if (!(await awaitResponseBarrier(route, refreshGate))) return;
    }
    await route.continue();
  });
  await installOwnedRoute(page, `**${path}`, async (route) => {
    attempts.push(required(route.request().postData()));
    const response = await route.fetch();
    expect(response.status()).toBe(200);
    if (attempts.length === 1) {
      await route.abort("connectionfailed");
      reportLoss();
    } else {
      reportReplay();
      if (!(await awaitResponseBarrier(route, replayGate))) return;
      failReads = true;
      await route.fulfill({ response });
    }
  });
  try {
    await selectCell(page, target);
    await clipboard(page, "Scroll-intent update\nScroll-intent create");
    await loss;
    await openRecoveryItem(page, /^Paste ·/);
    await viewportSettlesAt(page, { width: 390, height: 360 });
    const panel = page.getByRole("region", {
      name: "Workbook recovery",
      exact: true,
    });
    const retry = panel.getByRole("button", {
      name: "Send again",
      exact: true,
    });
    await tabTo(page, retry);
    await page.keyboard.press("Enter");
    await replayHit;
    await expect(retry).toBeFocused();
    expect(
      await panel.evaluate(
        (element) => element.scrollHeight - element.clientHeight,
      ),
    ).toBeGreaterThan(0);
    await panel.hover();
    await page.mouse.wheel(0, 180);
    await expect
      .poll(() => panel.evaluate((element) => element.scrollTop))
      .toBeGreaterThan(0);
    const scrolled = await panel.evaluate((element) => element.scrollTop);
    releaseReplay();
    const refresh = panel.getByRole("button", {
      name: "Retry refresh",
      exact: true,
    });
    await expect(refresh).toBeVisible();
    await expect(retry).toBeFocused();
    await expect(retry).toHaveAttribute("aria-disabled", "true");
    expect(await panel.evaluate((element) => element.scrollTop)).toBe(scrolled);
    await tabTo(page, refresh);
    await expect(retry).toHaveCount(0);
    failReads = false;
    holdRefresh = true;
    await page.keyboard.press("Enter");
    await refreshHit;
    await expect(refresh).toBeFocused();
    await expect(refresh).toHaveAttribute("aria-busy", "true");
    await panel.getByRole("button", { name: "Return to workbook" }).click();
    const destination = await page.locator(":focus").elementHandle();
    expect(destination).not.toBeNull();
    releaseRefresh();
    await expect
      .poll(() =>
        destination?.evaluate((element) => document.activeElement === element),
      )
      .toBe(true);
    await expect(panel).toHaveCount(0);
    expect(attempts).toHaveLength(2);
    expect(attempts[1]).toBe(attempts[0]);

    releaseReplay();
    releaseRefresh();
  } finally {
    replayGateBarrier.cancel();
    refreshGateBarrier.cancel();
    if (!page.isClosed()) {
      await removeOwnedRoute(page, `**${path}`);
      await removeOwnedRoute(page, `**${queryPath}`);
    }
  }
});

test("Timeline paste keeps ordered grouped conflicts and per-cell attributed correction", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 2);
  const first = required(rows[0]).record_id;
  const second = required(rows[1]).record_id;
  const path = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/clipboard-paste`;
  const held = await holdBrowserRequest(page, { method: "POST", path });
  {
    await selectCell(page, first);
    await clipboard(page, "Client first\nClient second\nAccepted create");
    await held.waitForHit;
    await externalPatch(page, incidentId, first, synopsis, "Server first");
    await externalPatch(page, incidentId, second, synopsis, "Server second");
    held.release();
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
    await page
      .getByRole("button", { name: "Review recovery", exact: true })
      .click();
    await expect(
      page.getByRole("navigation", { name: "Workbook conflict navigator" }),
    ).toBeVisible();
    await expect(page.getByText("1 of 2", { exact: true })).toBeVisible();
    await expect(
      page.getByTestId(conflictMarkerTestId(second, synopsis)),
    ).toBeVisible();
    const saved = await queryViewRows(page, incidentId, timelineViewSchemaId);
    expect(saved).toHaveLength(3);
    expect(
      saved.find((row) => row.record_id === first)?.cells[synopsis]?.value,
    ).toBe("Server first");
    await openRecoveryItem(page, /^(Paste|Fill|Tag assignment) ·/);
    await page
      .getByRole("button", { name: "Review conflicts", exact: true })
      .click();
    const useMine = page.getByRole("button", {
      name: "Use my unsaved value",
      exact: true,
    });
    await tabTo(page, useMine);
    await page.keyboard.press("Enter");
    await waitForViewRowByCell(
      page,
      incidentId,
      timelineViewSchemaId,
      synopsis,
      "Client first",
    );
    await openRecoveryItem(page, /^Paste ·/);
    await page
      .getByRole("button", { name: "Review conflicts", exact: true })
      .click();
    await expect(
      page
        .getByRole("region", { name: "Your unsaved value", exact: true })
        .getByRole("code"),
    ).toBeVisible();
    await tabTo(page, useMine);
    await page.keyboard.press("Enter");
    await waitForViewRowByCell(
      page,
      incidentId,
      timelineViewSchemaId,
      synopsis,
      "Client second",
    );
    expect(await fetchRecordHistoryCount(page, first)).toBe(3);
    expect(await fetchRecordHistoryCount(page, second)).toBe(3);
    await expect(
      page.getByRole("button", { name: /for all conflicts/ }),
    ).toHaveCount(0);

    await held.dispose();
  }
});

test("Timeline conflict completion preserves a newer grouped draft and focus", async ({
  page,
}) => {
  await viewportSettlesAt(page, { width: 768, height: 640 });
  const { incidentId, rows } = await seedTimeline(page, 2);
  const first = required(rows[0]).record_id;
  const second = required(rows[1]).record_id;
  const pastePath = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/clipboard-paste`;
  const paste = await holdBrowserRequest(page, {
    method: "POST",
    path: pastePath,
  });
  let resolution: Awaited<ReturnType<typeof holdBrowserRequest>> | null = null;
  {
    await selectCell(page, first);
    await clipboard(page, "Client first\nClient second");
    await paste.waitForHit;
    await externalPatch(page, incidentId, first, synopsis, "Server first");
    await externalPatch(page, incidentId, second, synopsis, "Server second");
    paste.release();
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
    await page
      .getByRole("button", { name: "Review recovery", exact: true })
      .click();
    await expect(page.getByText("1 of 2", { exact: true })).toBeVisible();
    resolution = await holdBrowserRequest(page, {
      method: "POST",
      path: (path) =>
        path.startsWith(`/api/v1/records/${first}/conflicts/`) &&
        /^\/api\/v1\/records\/[^/?]+\/conflicts\/[^/?]+\/resolve$/u.test(path),
    });
    await page
      .getByTestId(workbookConflictControlTestId("merged-value"))
      .fill("Explicit A merge");
    await page.getByTestId(workbookConflictControlTestId("use-merged")).click();
    await resolution.waitForHit;
    const nextConflict = page.getByTestId(
      workbookConflictControlTestId("paste-next"),
    );
    await nextConflict.focus();
    await nextConflict.press("Enter");
    const secondDraft = page.getByTestId(
      workbookConflictControlTestId("merged-value"),
    );
    await secondDraft.fill("  Exact B merge  ");
    await expect(secondDraft).toBeFocused();
    resolution.release();
    await waitForViewRowByCell(
      page,
      incidentId,
      timelineViewSchemaId,
      synopsis,
      "Explicit A merge",
    );
    await expect(
      page.getByRole("region", { name: "Workbook conflict recovery" }),
    ).toBeVisible();
    await expect(secondDraft).toHaveValue("  Exact B merge  ");
    await expect(secondDraft).toBeFocused();
    expect(await fetchRecordHistoryCount(page, first)).toBe(3);
    expect(await fetchRecordHistoryCount(page, second)).toBe(2);
    const saved = await queryViewRows(page, incidentId, timelineViewSchemaId);
    expect(
      saved.find((row) => row.record_id === second)?.cells[synopsis]?.value,
    ).toBe("Server second");

    await resolution?.dispose();
    await paste.dispose();
  }
});

test("Timeline refreshed conflict stays with A while B keeps its grouped draft and focus", async ({
  page,
}) => {
  await viewportSettlesAt(page, { width: 768, height: 640 });
  const { incidentId, rows } = await seedTimeline(page, 2);
  const first = required(rows[0]).record_id;
  const second = required(rows[1]).record_id;
  const paste = await holdBrowserRequest(page, {
    method: "POST",
    path: `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/clipboard-paste`,
  });
  let resolution: Awaited<ReturnType<typeof holdBrowserRequest>> | null = null;
  {
    await selectCell(page, first);
    await clipboard(page, "Client first\nClient second");
    await paste.waitForHit;
    await externalPatch(page, incidentId, first, synopsis, "Server first");
    await externalPatch(page, incidentId, second, synopsis, "Server second");
    paste.release();
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
    await page
      .getByRole("button", { name: "Review recovery", exact: true })
      .click();
    await expect(page.getByText("1 of 2", { exact: true })).toBeVisible();
    resolution = await holdBrowserRequest(page, {
      method: "POST",
      path: (path) =>
        path.startsWith(`/api/v1/records/${first}/conflicts/`) &&
        /^\/api\/v1\/records\/[^/?]+\/conflicts\/[^/?]+\/resolve$/u.test(path),
    });
    await page
      .getByTestId(workbookConflictControlTestId("merged-value"))
      .fill("  Exact A merge  ");
    await page.getByTestId(workbookConflictControlTestId("use-merged")).click();
    await resolution.waitForHit;
    await externalPatch(page, incidentId, first, synopsis, "Server again");
    await page.getByTestId(workbookConflictControlTestId("paste-next")).click();
    const secondDraft = page.getByTestId(
      workbookConflictControlTestId("merged-value"),
    );
    await secondDraft.fill("  Exact B merge  ");
    await expect(secondDraft).toBeFocused();
    const rejected = page.waitForResponse(
      (response) =>
        response.request().method() === "POST" &&
        response.url().includes(`/api/v1/records/${first}/conflicts/`) &&
        response.url().endsWith("/resolve") &&
        response.status() === 409,
    );
    resolution.release();
    await rejected;
    await expect(
      page.getByRole("region", { name: "Workbook conflict recovery" }),
    ).toBeVisible();
    await expect(secondDraft).toHaveValue("  Exact B merge  ");
    await expect(secondDraft).toBeFocused();
    expect(resolution.hitCount()).toBe(1);
    await page
      .getByTestId(workbookConflictControlTestId("paste-previous"))
      .click();
    await expect(
      page.getByText(
        "The saved value changed again. Review the refreshed conflict.",
      ),
    ).toBeVisible();
    await expect(
      page.getByTestId(workbookConflictControlTestId("merged-value")),
    ).toHaveValue("  Exact A merge  ");
    await expect(
      page.getByTestId(workbookConflictSavedValueTestId()),
    ).toHaveValue("Server again");
    await page.getByTestId(workbookConflictControlTestId("paste-next")).click();
    await expect(
      page.getByTestId(workbookConflictControlTestId("merged-value")),
    ).toHaveValue("  Exact B merge  ");
    expect(await fetchRecordHistoryCount(page, first)).toBe(3);
    expect(await fetchRecordHistoryCount(page, second)).toBe(2);

    await resolution?.dispose();
    await paste.dispose();
  }
});

test("Timeline exact headers and duplicate clipboard delivery preserve one semantic action", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 2);
  const first = required(rows[0]).record_id;
  const fields = requireViewContract(timelineViewSchemaId).fields.filter(
    (field) => !field.defaultHidden && field.gridEditable,
  );
  const text = [
    fields.map((field) => field.label).join("\t"),
    ...["Header first", "Header second"].map((value) =>
      fields
        .map((field) => (field.fieldKey === synopsis ? value : ""))
        .join("\t"),
    ),
  ].join("\n");
  const attempts: string[] = [];
  page.on("request", (request) => {
    if (request.url().endsWith("/clipboard-paste"))
      attempts.push(required(request.postData()));
  });
  await selectCell(page, first, source);
  await cell(page, first, source).evaluate((element, clipboardText) => {
    const data = new DataTransfer();
    data.setData("text/plain", clipboardText);
    const event = new ClipboardEvent("paste", {
      bubbles: true,
      cancelable: true,
      clipboardData: data,
    });
    element.dispatchEvent(event);
    element.dispatchEvent(event);
  }, text);
  await waitForViewRowByCell(
    page,
    incidentId,
    timelineViewSchemaId,
    synopsis,
    "Header second",
  );
  expect(attempts).toHaveLength(1);
  expect(JSON.parse(required(attempts[0])).targets).toHaveLength(2);
  expect(JSON.parse(required(attempts[0])).columns).toEqual(
    fields.map((field) => field.fieldKey),
  );
  await selectCell(page, first);
  await clipboard(page, "Deliberate repeat\nAnother deliberate row");
  await waitForViewRowByCell(
    page,
    incidentId,
    timelineViewSchemaId,
    synopsis,
    "Another deliberate row",
  );
  expect(attempts).toHaveLength(2);
  await selectCell(page, first);
  const repeatedResponse = page.waitForResponse(
    (response) =>
      response.url().endsWith("/clipboard-paste") &&
      response.request().method() === "POST",
  );
  await clipboard(page, "Deliberate repeat\nAnother deliberate row");
  expect((await repeatedResponse).ok()).toBe(true);
  expect(attempts).toHaveLength(3);
  expect(JSON.parse(required(attempts[1])).client_txn_id).not.toBe(
    JSON.parse(required(attempts[2])).client_txn_id,
  );
  expect(JSON.parse(required(attempts[0])).client_txn_id).not.toBe(
    JSON.parse(required(attempts[1])).client_txn_id,
  );
  expect(
    await queryViewRows(page, incidentId, timelineViewSchemaId),
  ).toHaveLength(2);
});

test("Timeline fill and tagging retain conflicts-only receipts and independent local recovery", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 3);
  const first = required(rows[0]).record_id;
  const fillTarget = required(rows[1]).record_id;
  const tagTarget = required(rows[2]).record_id;
  const path = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/bulk-mutations`;
  let held = await holdBrowserRequest(page, { method: "POST", path });
  const responseForBatch = () =>
    page.waitForResponse(
      (response) =>
        response.url().endsWith(path) && response.request().method() === "POST",
    );
  {
    await selectCell(page, first, source);
    await page.keyboard.press("Shift+ArrowDown");
    const fillResponse = responseForBatch();
    await page.keyboard.press("Control+d");
    await held.waitForHit;
    await externalPatch(
      page,
      incidentId,
      fillTarget,
      source,
      "Concurrent fill target",
    );
    held.release();
    const filled = await (await fillResponse).json();
    expect(filled.data.rows).toEqual([]);
    expect(filled.data.change_set_id).toBeUndefined();
    expect(filled.data.conflicts).toHaveLength(1);
    await held.dispose();
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
    await page
      .getByRole("button", { name: "Review recovery", exact: true })
      .click();
    await page
      .getByRole("button", { name: "Close recovery", exact: true })
      .click();
    held = await holdBrowserRequest(page, { method: "POST", path });
    await page
      .getByTestId(gridRowTestId(timelineViewSchemaId, tagTarget))
      .getByRole("checkbox")
      .check();
    await page
      .getByRole("textbox", { name: "Tag for selected Timeline records" })
      .fill("client-tag");
    const tagResponse = responseForBatch();
    await page.getByRole("button", { name: "Assign tag", exact: true }).click();
    await held.waitForHit;
    const current = required(
      (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
        (row) => row.record_id === tagTarget,
      ),
    );
    const patched = await page.request.patch(
      `${apiBase}/api/v1/records/${tagTarget}`,
      {
        headers: await csrfHeaders(page),
        data: {
          view_schema_id: timelineViewSchemaId,
          client_txn_id: uniqueTxn("concurrent-tag"),
          base_row_version: current.row_version,
          changes: [
            {
              field_key: "timeline.tags",
              action_payload: {
                kind: "collection_actions_v1",
                actions: [{ op: "add_tag", tag_name: "server-tag" }],
              },
            },
          ],
        },
      },
    );
    expect(patched.ok()).toBe(true);
    held.release();
    const tagged = await (await tagResponse).json();
    expect(tagged.data.rows).toEqual([]);
    expect(tagged.data.change_set_id).toBeUndefined();
    expect(tagged.data.conflicts[0].conflict_resolution_class).toBe(
      "collection_review",
    );
    await openRecoveryItem(page, /^Tag assignment ·/);
    const tagSection = page.getByRole("region", { name: "Tag assignment 2" });
    await tagSection.getByRole("button", { name: "Review conflicts" }).click();
    const apply = page.getByRole("button", {
      name: "Apply reviewed collection",
      exact: true,
    });
    await tabTo(page, apply);
    await page.keyboard.press("Enter");
    await expect
      .poll(async () =>
        JSON.stringify(
          (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
            (row) => row.record_id === tagTarget,
          )?.cells["timeline.tags"]?.value,
        ),
      )
      .toContain("client-tag");
    const history = await fetchFullRecordHistory(page, tagTarget);
    expect(history.row_version).toBe(3);
    expect(new Set(history.items.map((item) => item.change_set_id)).size).toBe(
      3,
    );
    expect(history.items.every((item) => item.actor_user_id.length > 0)).toBe(
      true,
    );
    expect(
      (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
        (row) => row.record_id === fillTarget,
      )?.cells[source]?.value,
    ).toBe("Concurrent fill target");

    await held.dispose();
  }
});

test("Timeline clear retries exact lost receipts and recovers acknowledged reads without another write", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 2),
    target = required(rows[0]).record_id;
  const path = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/bulk-mutations`;
  const queryPath = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/query`;
  const attempts: string[] = [],
    changes: string[] = [];
  let failReads = false;
  let reportLoss = () => {};
  const lostBarrier = responseBarrier(page);
  reportLoss = lostBarrier.release;
  const lost = lostBarrier.promise;
  await installOwnedRoute(page, `**${queryPath}`, async (route) => {
    if (!failReads) {
      await route.continue();
      return;
    }
    await fulfillOperationError(
      route,
      "queryWorkbookView",
      500,
      "internal_error",
    );
  });
  await installOwnedRoute(page, `**${path}`, async (route) => {
    attempts.push(required(route.request().postData()));
    const response = await route.fetch();
    expect(response.status()).toBe(200);
    const result = await response.json();
    changes.push(result.data.change_set_id);
    if (attempts.length === 1) {
      await route.abort("connectionfailed");
      reportLoss();
    } else {
      failReads = true;
      await route.fulfill({ response });
    }
  });
  try {
    await selectCell(page, target);
    await page.keyboard.press("Delete");
    await lost;
    await page.getByRole("tab", { name: "Hosts", exact: true }).click();
    await page.getByRole("tab", { name: "Timeline", exact: true }).click();
    await expect(
      page.getByTestId(timelineMutationSubstrateReadyTestId()),
    ).toBeVisible();
    const revisions = await fetchRecordHistoryCount(page, target);
    expect(revisions).toBe(2);
    await openRecoveryItem(page, /^Clear contents ·/);
    const retry = page.getByRole("button", {
      name: "Send again",
      exact: true,
    });
    await tabTo(page, retry);
    await page.keyboard.press("Enter");
    await expect.poll(() => attempts.length).toBe(2);
    const refresh = page.getByRole("button", {
      name: "Retry refresh",
      exact: true,
    });
    await expect(refresh).toBeVisible();
    failReads = false;
    await tabTo(page, refresh);
    await page.keyboard.press("Enter");
    await expect(refresh).toHaveCount(0);
    expect(attempts).toEqual([attempts[0], attempts[0]]);
    expect(changes).toEqual([changes[0], changes[0]]);
    expect(await fetchRecordHistoryCount(page, target)).toBe(revisions);
    expect(
      (await queryViewRows(page, incidentId, timelineViewSchemaId)).find(
        (row) => row.record_id === target,
      )?.cells[synopsis]?.value,
    ).toBeNull();
  } finally {
    failReads = false;
    if (!page.isClosed()) {
      await removeOwnedRoute(page, `**${path}`);
      await removeOwnedRoute(page, `**${queryPath}`);
    }
  }
});

test("Timeline clear retains partial null conflicts and resolves the captured value", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 2),
    first = required(rows[0]).record_id,
    second = required(rows[1]).record_id;
  const path = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/bulk-mutations`;
  const held = await holdBrowserRequest(page, { method: "POST", path });
  {
    await selectCell(page, first);
    await page.keyboard.press("Shift+ArrowDown");
    const response = page.waitForResponse(
      (response) =>
        response.url().endsWith(path) && response.request().method() === "POST",
    );
    await page.keyboard.press("Delete");
    await held.waitForHit;
    await externalPatch(page, incidentId, first, synopsis, "Concurrent source");
    held.release();
    const result = await (await response).json();
    expect(result.data.rows).toHaveLength(1);
    expect(result.data.rows[0].record_id).toBe(second);
    expect(result.data.conflicts).toHaveLength(1);
    expect(result.data.conflicts[0].client_value).toBeNull();
    await openRecoveryItem(page, /^Clear contents ·/);
    await expect(
      page.getByText(/1 original conflict; 1 unresolved/),
    ).toBeVisible();
    await page
      .getByRole("button", { name: "Review conflicts", exact: true })
      .click();
    await expect(
      page.getByRole("region", { name: "Your unsaved value", exact: true }),
    ).toContainText("Cleared (null)");
    const resolved = page.waitForResponse(
      (response) =>
        response.url().includes("/resolve") &&
        response.request().method() === "POST",
    );
    await page
      .getByRole("button", { name: "Use my unsaved value", exact: true })
      .click();
    const request = (await resolved).request().postDataJSON();
    expect(request.resolved_value).toBeNull();
    await expect
      .poll(async () =>
        (await queryViewRows(page, incidentId, timelineViewSchemaId)).map(
          (row) => row.cells[synopsis]?.value,
        ),
      )
      .toEqual([null, null]);
    expect(await fetchRecordHistoryCount(page, first)).toBe(3);
    expect(await fetchRecordHistoryCount(page, second)).toBe(2);

    await held.dispose();
  }
});

test("Timeline paste, fill, Clear contents and tag assignment mark each target cell until the server answers", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, 3);
  const [first, second, third] = rows.map((row) => row.record_id) as [
    string,
    string,
    string,
  ];
  const ids = [first, second, third];
  const tags = "timeline.tags";
  const views = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}`;
  const text = (recordId: string, fieldKey: string) =>
    page.getByTestId(rowCellTestId(recordId, fieldKey));
  type Cells = readonly (readonly [string, string])[];
  const shown = async (cells: Cells) =>
    Promise.all(
      cells.map(async ([recordId, fieldKey]) =>
        text(recordId, fieldKey).innerText(),
      ),
    );
  const scalars: Cells = ids.flatMap((id) => [
    [id, synopsis] as const,
    [id, source] as const,
  ]);
  const without = (targets: Cells) =>
    scalars.filter(
      ([id, field]) =>
        !targets.some((target) => target[0] === id && target[1] === field),
    );
  // While the server holds its answer every target cell carries the pending
  // marker, and no other cell does. A target shows the value the write
  // stores where the client knows it, and its saved value where the server
  // decides (Design §8.2). The answer clears every marker.
  const whileHeld = async (
    path: string,
    act: () => Promise<void>,
    targets: () => Cells,
    known?: string,
  ) => {
    const before = await shown(scalars);
    const held = await holdBrowserRequest(page, { method: "POST", path });
    await act();
    await held.waitForHit;
    for (const [recordId, fieldKey] of targets()) {
      await expectCellWriteMarker(cell(page, recordId, fieldKey), "pending");
      await expect(cell(page, recordId, fieldKey)).toHaveAttribute(
        "aria-busy",
        "true",
      );
    }
    const untouched = without(targets());
    expect(await shown(scalars)).toEqual(
      scalars.map((target, index) =>
        known === undefined || untouched.includes(target)
          ? before[index]
          : known,
      ),
    );
    for (const [recordId, fieldKey] of untouched)
      await expectCellWriteSettled(cell(page, recordId, fieldKey));
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Syncing");
    held.release();
    for (const [recordId, fieldKey] of targets())
      await expectCellWriteSettled(cell(page, recordId, fieldKey));
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await held.dispose();
  };

  // Paste: two rows by two columns over existing records.
  await selectCell(page, first);
  await whileHeld(
    `${views}/clipboard-paste`,
    () =>
      clipboard(page, "Pasted one\tShared source\nPasted two\tSecond source"),
    () => [
      [first, synopsis],
      [first, source],
      [second, synopsis],
      [second, source],
    ],
  );
  await expect(text(first, synopsis)).toHaveText("Pasted one");
  await expect(text(second, source)).toHaveText("Second source");

  // Fill: one column over the three rows.
  await selectCell(page, first, source);
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Shift+ArrowDown");
  // The marked cells are the request's own targets.
  const filled: string[] = [];
  const record = (request: { url(): string; postDataJSON(): unknown }) => {
    if (!request.url().endsWith("/bulk-mutations")) return;
    const body = request.postDataJSON() as {
      targets: { record_id: string }[];
    };
    filled.push(...body.targets.map((target) => target.record_id));
  };
  page.on("request", record);
  await whileHeld(
    `${views}/bulk-mutations`,
    () => page.keyboard.press("Control+d"),
    () => filled.map((id) => [id, source] as const),
  );
  expect(filled).toEqual(expect.arrayContaining([second, third]));
  page.off("request", record);
  for (const id of ids)
    await expect(text(id, source)).toHaveText("Shared source");

  // Clear contents: one column over the three rows. The client knows a
  // cleared cell is empty, so each target is empty from the key press, and
  // its saved text never returns.
  await selectCell(page, first);
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Shift+ArrowDown");
  const painted = await recordCellText(page, first, synopsis);
  await whileHeld(
    `${views}/bulk-mutations`,
    () => page.keyboard.press("Delete"),
    () => ids.map((id) => [id, synopsis] as const),
    "—",
  );
  for (const id of ids) await expect(text(id, synopsis)).toHaveText("—");
  expect(await painted.stop()).toEqual(["Pasted one", "—"]);

  // Tag assignment: the tag collection of each selected record.
  await showTimelineCollectionColumns(page, ["Tags"]);
  const tagCell = (recordId: string) =>
    page
      .getByTestId(relationshipItemsTestId(recordId, tags, "grid"))
      .locator("xpath=ancestor::*[@role='gridcell'][1]");
  for (const id of [first, third])
    await page
      .getByTestId(gridRowTestId(timelineViewSchemaId, id))
      .getByRole("checkbox")
      .check();
  await page
    .getByRole("textbox", { name: "Tag for selected Timeline records" })
    .fill("held-tag");
  const held = await holdBrowserRequest(page, {
    method: "POST",
    path: `${views}/bulk-mutations`,
  });
  await page.getByRole("button", { name: "Assign tag", exact: true }).click();
  await held.waitForHit;
  for (const id of [first, third]) {
    await expectCellWriteMarker(tagCell(id), "pending");
    await expect(tagCell(id)).not.toContainText("held-tag");
  }
  await expectCellWriteSettled(tagCell(second));
  held.release();
  for (const id of [first, third]) {
    await expectCellWriteSettled(tagCell(id));
    await expect(tagCell(id)).toContainText("held-tag");
  }
  await held.dispose();
});

/**
 * Focuses each control that stands in a cell of the Timeline's grid, after a
 * key, and measures its focus ring against what the cell shows of it: the
 * cell's own box less whatever an ancestor inside the cell cuts away.
 */
async function ringsInCells(page: Page) {
  await page.keyboard.press("Shift");
  return page
    .getByTestId(gridShellTestId(timelineViewSchemaId))
    .evaluate((grid) => {
      const controls = [
        ...grid.querySelectorAll<HTMLElement>(
          ':is([role="gridcell"], [role="rowheader"], [role="columnheader"]) :is(button, a[href], summary, input[type="checkbox"]):not(:disabled, [aria-hidden="true"])',
        ),
      ].filter((control) => control.getClientRects().length > 0);
      return controls.map((control) => {
        control.focus({ preventScroll: true });
        const style = getComputedStyle(control);
        const width = Number.parseFloat(style.outlineWidth);
        const offset = Number.parseFloat(style.outlineOffset);
        const box = control.getBoundingClientRect();
        const reach = offset + width;
        const shown = { top: -1e9, left: -1e9, right: 1e9, bottom: 1e9 };
        for (
          let place = control.parentElement;
          place;
          place = place.parentElement
        ) {
          const isCell = /^(?:gridcell|rowheader|columnheader)$/u.test(
            place.getAttribute("role") ?? "",
          );
          const held = place.getBoundingClientRect();
          const cuts = getComputedStyle(place);
          // An inline box cuts nothing, whatever its overflow says.
          const cutsInline = cuts.overflowX !== "visible";
          const cutsBlock = cuts.overflowY !== "visible";
          if (!isCell && cuts.display === "inline") continue;
          if (isCell || cutsInline) {
            shown.left = Math.max(shown.left, held.left);
            shown.right = Math.min(shown.right, held.right);
          }
          if (isCell || cutsBlock) {
            shown.top = Math.max(shown.top, held.top);
            shown.bottom = Math.min(shown.bottom, held.bottom);
          }
          if (isCell) break;
        }
        // The label's drawn ink against the ring's inner edge. A line box is
        // taller than its glyphs, so the ink is measured from the baseline.
        const pen = document.createElement("canvas").getContext("2d");
        if (pen === null) throw new Error("A canvas context is required.");
        let label: number | null = null;
        const texts = document.createTreeWalker(control, NodeFilter.SHOW_TEXT);
        for (let text = texts.nextNode(); text; text = texts.nextNode()) {
          const holder = text.parentElement;
          const range = document.createRange();
          range.selectNodeContents(text);
          const line = range.getBoundingClientRect();
          if (holder === null || line.width === 0) continue;
          const type = getComputedStyle(holder);
          pen.font = `${type.fontWeight} ${type.fontSize} ${type.fontFamily}`;
          const ink = pen.measureText(text.textContent ?? "");
          const baseline = line.top + ink.fontBoundingBoxAscent;
          // An elided label ends at the box that elides it.
          const end = Math.min(
            line.right,
            type.overflowX === "visible"
              ? line.right
              : holder.getBoundingClientRect().right,
          );
          label = Math.min(
            label ?? Number.POSITIVE_INFINITY,
            baseline - ink.actualBoundingBoxAscent - (box.top - offset),
            box.bottom + offset - baseline - ink.actualBoundingBoxDescent,
            line.left - (box.left - offset),
            box.right + offset - end,
          );
        }
        return {
          name:
            control.getAttribute("aria-label") ??
            control.textContent?.trim() ??
            "",
          control: control.dataset.ctControl ?? control.tagName.toLowerCase(),
          focused: document.activeElement === control,
          ring: `${style.outlineStyle} ${width}px`,
          offset,
          // How far the ring stays inside what its cell shows, on the side
          // with the least room.
          inside: Math.min(
            box.top - reach - shown.top,
            box.left - reach - shown.left,
            shown.right - box.right - reach,
            shown.bottom - box.bottom - reach,
          ),
          label,
        };
      });
    });
}

test("A control in a grid cell shows its whole focus ring inside the cell in every density", async ({
  page,
  testActor,
}) => {
  test.setTimeout(180_000);
  const preferences = await installVisualPreferences(page, testActor.user_id);
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("CELL-RINGS"),
    "Focus rings in grid cells",
  );
  const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("cell-rings"),
    [synopsis]: "A fact with a control in its cells",
    "timeline.host_refs": collectionActionsPayload(["first-host?", "second"]),
    "timeline.tags": {
      kind: "collection_actions_v1",
      actions: [
        { op: "add_tag", tag_name: "triage" },
        { op: "add_tag", tag_name: "second" },
        { op: "add_tag", tag_name: "third" },
      ],
    },
  });
  const id = row.record_id;
  for (const density of ["compact", "default", "comfortable"] as const) {
    preferences.select(density);
    await openTimeline(page, incidentId);
    await showTimelineCollectionColumns(page, ["Tags", "Hosts"]);
    // Another analyst's save in the same field puts the mark in the cell.
    await selectCell(page, id);
    await page.keyboard.type(`My ${density} draft`);
    const held = await holdBrowserRequest(page, {
      method: "PATCH",
      path: `/api/v1/records/${id}`,
    });
    await page.keyboard.press("Tab");
    await held.waitForHit;
    await externalPatch(page, incidentId, id, synopsis, `Saved at ${density}`);
    held.release();
    const mark = page.getByTestId(conflictMarkerTestId(id, synopsis));
    await expect(mark).toBeVisible();
    await held.dispose();

    // The grid renders the columns in view, so each group is measured there.
    const rings: Awaited<ReturnType<typeof ringsInCells>> = [];
    for (const targetTestId of [
      conflictMarkerTestId(id, synopsis),
      relationshipOverflowButtonTestId(id, "timeline.tags"),
    ]) {
      await scrollGridTargetIntoView({
        page,
        surface: timelineViewSchemaId,
        targetTestId,
      });
      rings.push(...(await ringsInCells(page)));
    }
    const names = rings.map(({ name }) => name);
    for (const name of [
      "Conflict on Activity Synopsis",
      "Add tags token",
      "Inspect tag: second",
      "Inspect 2 more tags",
      "Create timeline row",
    ])
      expect(names, density).toContain(name);
    for (const ring of rings) {
      const at = `${density}: ${ring.name} (${ring.control})`;
      expect.soft(ring.focused, `${at} takes focus`).toBe(true);
      expect.soft(ring.ring, at).toBe("solid 2px");
      expect.soft(ring.inside, `${at} ring in its cell`).toBeGreaterThan(-0.05);
      if (ring.control !== "input") {
        expect.soft(ring.offset, `${at} ring in its box`).toBeLessThan(0);
        if (ring.label !== null)
          expect.soft(ring.label, `${at} label`).toBeGreaterThan(-0.05);
      }
    }
  }
});
