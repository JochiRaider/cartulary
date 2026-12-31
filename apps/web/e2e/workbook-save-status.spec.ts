import { scrollGridCellIntoView } from "@cartulary/test-utils/grid";
import {
  genericCreateFieldTestId,
  genericCreateSubmitTestId,
  gridRowTestId,
  gridRowVersionAttribute,
  gridShellTestId,
  rowCellTestId,
  saveStateActionButtonTestId,
  saveStateTestId,
  surfaceTabTestId,
  timelineScalarEditorTestId,
  workbookConflictControlTestId,
  workbookConflictResolverTestId,
  workbookEditRecoveryDiscardButtonTestId,
  workbookGridEditorTestId,
  workbookInspectorToggleTestId,
  workbookShellSlotTestId,
} from "@cartulary/ui-contracts";
import {
  assessmentsViewSchemaId,
  hostsViewSchemaId,
  identitiesViewSchemaId,
  notesViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Locator, Page, Route } from "@playwright/test";
import { expect, test } from "./fixtures";
import { openSystemSurfaceBySwitcher } from "./pages/workbookInspector";
import { withPresentation } from "./support/accessibility/presentation";
import {
  editTimelineSummary,
  expectServerSummaries,
  installPatchController,
  installPatchTransportFailureController,
  pendingReplayCount,
  successfulPatchCalls,
  summaryPatchValue,
} from "./support/collaboration/replay";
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
import { createViewRow, patchRecord } from "./support/workbook/query";
import {
  expectRecoveryFocus,
  openRecoveryItem,
} from "./support/workbook/recovery";
import {
  createSavedView,
  selectSavedView,
} from "./support/workbook/savedViews";
import { observeSaveEvents, saveEvents } from "./support/workbook/saveStatus";

async function selectSurface(page: Page, schema: string) {
  if (schema === assessmentsViewSchemaId)
    await openSystemSurfaceBySwitcher(page, schema);
  else await page.getByTestId(surfaceTabTestId(schema)).click();
  await expect(page.getByTestId(gridShellTestId(schema))).toBeVisible();
}

async function seed(page: Page) {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("SAVESTATUS"),
    "Workbook save-status transitions and recovery",
  );
  const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("status-row"),
    "timeline.activity_synopsis_text": "Status base",
  });
  await page.goto(`/?incident_id=${incidentId}`);
  await expect(
    page.getByTestId(gridShellTestId(timelineViewSchemaId)),
  ).toBeVisible();
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  return { incidentId, row };
}

test("Preserve save transitions and exact saved-view conflict scope across workbook surfaces.", async ({
  page,
}) => {
  const { incidentId, row } = await seed(page);
  const first = await createSavedView(page, incidentId, {
    display_name: "First status view",
    view_schema_id: timelineViewSchemaId,
  });
  const second = await createSavedView(page, incidentId, {
    display_name: "Second status view",
    view_schema_id: timelineViewSchemaId,
  });
  // Reload only to load authored saved-view fixtures; all subsequent navigation uses production controls.
  await page.reload();
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  await observeSaveEvents(page);
  await selectSavedView(page, timelineViewSchemaId, first.saved_view_id);
  const patches = await installPatchController(page);
  const held = patches.holdNextPatch({ recordId: row.record_id });
  try {
    await editTimelineSummary(page, row.record_id, "Pending across surfaces", {
      outcome: "queued",
    });
    await held.waitForHit;
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Syncing");
    for (const schema of [
      notesViewSchemaId,
      hostsViewSchemaId,
      assessmentsViewSchemaId,
      timelineViewSchemaId,
    ]) {
      await selectSurface(page, schema);
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Syncing");
    }
    await expect
      .poll(() => saveEvents(page))
      .toEqual([{ priority: "polite", message: "Syncing changes" }]);
    held.release();
    await held.waitForCompletion;
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await expect
      .poll(() => saveEvents(page))
      .toEqual([
        { priority: "polite", message: "Syncing changes" },
        { priority: "polite", message: "Saved" },
      ]);

    await selectSavedView(page, timelineViewSchemaId, first.saved_view_id);
    const conflicted = patches.holdNextPatch({ recordId: row.record_id });
    try {
      await editTimelineSummary(page, row.record_id, "Unsaved conflict", {
        outcome: "queued",
      });
      await conflicted.waitForHit;
      await patchRecord(page, row.record_id, {
        view_schema_id: timelineViewSchemaId,
        base_row_version: 2,
        client_txn_id: uniqueTxn("status-remote"),
        changes: [
          {
            field_key: "timeline.activity_synopsis_text",
            value: "Saved remote value",
          },
        ],
      });
      // The remote change and the refusal reach the client on two channels.
      // The refusal is released once the client has the remote row, so the
      // row is known by its remote text when the refusal is announced.
      await expect(
        page.getByTestId(gridRowTestId(timelineViewSchemaId, row.record_id)),
      ).toHaveAttribute(gridRowVersionAttribute, "3");
      conflicted.release();
      await conflicted.waitForCompletion;
      await openRecoveryItem(page, /^Same-field conflict ·/);
      await expect(
        page.getByTestId(workbookConflictResolverTestId()),
      ).toBeVisible();
      await page.keyboard.press("Escape");
      const strip = page.getByTestId(workbookShellSlotTestId("status-strip"));
      await expect(strip).toContainText("1 same-field conflict needs review.");
      await selectSavedView(page, timelineViewSchemaId, second.saved_view_id);
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
      await expect(strip).not.toContainText("same-field conflict needs review");
      await selectSurface(page, notesViewSchemaId);
      let inactiveTimelineReads = 0;
      page.on("request", (request) => {
        if (
          request.method() === "POST" &&
          request.url().endsWith(`/views/${timelineViewSchemaId}/query`)
        )
          inactiveTimelineReads += 1;
      });
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
      const action = page.getByTestId(saveStateActionButtonTestId());
      await action.focus();
      await action.press("Enter");
      await expectRecoveryFocus(page, "Recovery");
      await openRecoveryItem(page, /^Same-field conflict ·/);
      const resolver = page.getByTestId(workbookConflictResolverTestId());
      await expect(resolver).toBeVisible();
      await expectRecoveryFocus(page, "Same-field conflict");
      await page.keyboard.press("Escape");
      await expect(action).toBeFocused();
      await action.press("Enter");
      await openRecoveryItem(page, /^Same-field conflict ·/);
      await page
        .getByTestId(workbookConflictControlTestId("keep-saved"))
        .click();
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
      await expect
        .poll(() => saveEvents(page))
        .toEqual([
          { priority: "polite", message: "Syncing changes" },
          { priority: "polite", message: "Saved" },
          { priority: "polite", message: "Syncing changes" },
          // The conflict arrives after its editor closed, so the one
          // assertive announcement names the cell in place of the save state.
          {
            priority: "assertive",
            // The row is named by its newest known text.
            message: "Activity Synopsis, Saved remote value: edit not saved.",
          },
          // REQ-03-089: conflict takes precedence until settlement. The inactive
          // Timeline no longer runs a query that prolongs a syncing phase.
          { priority: "polite", message: "Saved" },
        ]);
      expect(inactiveTimelineReads).toBe(0);

      conflicted.release();
    } finally {
      conflicted.cancel();
    }

    held.release();

    await patches.dispose();
  } finally {
    held.cancel();
    await held.waitForCompletion;
  }
});

test("Keep a global FIFO blocker above concurrent local work and activate its existing recovery.", async ({
  page,
}) => {
  const { incidentId, row } = await seed(page);
  await observeSaveEvents(page);
  let releaseCreate = () => {};
  const holdCreateBarrier = responseBarrier(page);
  releaseCreate = holdCreateBarrier.release;
  const holdCreate = holdCreateBarrier.promise;
  let createHit = false;
  const pattern = `**/api/v1/incidents/${incidentId}/views/${notesViewSchemaId}/rows`;
  const handler = async (route: Route) => {
    createHit = true;
    if (!(await awaitResponseBarrier(route, holdCreate))) return;
    await route.continue();
  };
  await installOwnedRoute(page, pattern, handler);
  const patches = await installPatchController(page);
  try {
    await selectSurface(page, notesViewSchemaId);
    await page
      .getByTestId(workbookInspectorToggleTestId(notesViewSchemaId))
      .click();
    await page
      .getByTestId(genericCreateFieldTestId("note.title"))
      .fill("Concurrent local write");
    await page
      .getByTestId(genericCreateSubmitTestId(notesViewSchemaId))
      .click();
    await expect.poll(() => createHit).toBe(true);
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Syncing");
    await selectSurface(page, timelineViewSchemaId);
    patches.failNextPatch(409, "client_txn_conflict", {
      recordId: row.record_id,
    });
    await editTimelineSummary(page, row.record_id, "Blocked queued write", {
      outcome: "rejected",
      rejectedMarker: "pending",
    });
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
    await selectSurface(page, hostsViewSchemaId);
    const action = page.getByTestId(saveStateActionButtonTestId());
    const explanation =
      "A queued edit conflicts with an earlier request. Send it as a new request, or discard it to continue.";
    const eventsBeforeLayout = await saveEvents(page);
    const expectPrimaryGeometry = async () => {
      const primary = page.getByTestId(saveStateTestId());
      await expect(primary).toBeVisible();
      const geometry = await primary.evaluate((element) => {
        const box = element.getBoundingClientRect();
        const strip = element
          .closest('[aria-label="Status strip"]')
          ?.getBoundingClientRect();
        return {
          left: box.left,
          right: box.right,
          top: box.top,
          bottom: box.bottom,
          stripLeft: strip?.left,
          stripRight: strip?.right,
          stripTop: strip?.top,
          stripBottom: strip?.bottom,
        };
      });
      expect(geometry.left).toBeGreaterThanOrEqual(geometry.stripLeft ?? 0);
      expect(geometry.right).toBeLessThanOrEqual(geometry.stripRight ?? 0);
      expect(geometry.top).toBeGreaterThanOrEqual(geometry.stripTop ?? 0);
      expect(geometry.bottom).toBeLessThanOrEqual(geometry.stripBottom ?? 0);
    };
    for (const width of [1440, 1024, 768, 640]) {
      await viewportSettlesAt(page, { width, height: 900 });
      await expectPrimaryGeometry();
      await expect(action).toHaveAccessibleDescription(
        `Conflict ${explanation}`,
      );
      expect(await saveEvents(page)).toEqual(eventsBeforeLayout);
    }
    await viewportSettlesAt(page, { width: 1600, height: 1440 });
    await page.evaluate(() => {
      document.documentElement.style.zoom = "200%";
    });
    await expectPrimaryGeometry();
    await page.evaluate(() => {
      document.documentElement.style.zoom = "";
    });
    await viewportSettlesAt(page, { width: 768, height: 900 });
    const spacing = await page.addStyleTag({
      content:
        "#root * { letter-spacing: 0.12em !important; line-height: 1.5 !important; word-spacing: 0.16em !important; } #root p { margin-bottom: 2em !important; }",
    });
    await page.emulateMedia({ reducedMotion: "reduce" });
    await expectPrimaryGeometry();
    await expect(action).toHaveAccessibleDescription(`Conflict ${explanation}`);
    expect(await saveEvents(page)).toEqual(eventsBeforeLayout);
    await spacing.evaluate((element) =>
      element.parentNode?.removeChild(element),
    );
    await viewportSettlesAt(page, { width: 1440, height: 900 });
    await action.focus();
    await action.press("Enter");
    await expectRecoveryFocus(page, "Queued edit recovery");
    await page.getByTestId(workbookEditRecoveryDiscardButtonTestId()).click();
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Syncing");
    await expect
      .poll(() => saveEvents(page))
      .toEqual([
        { priority: "polite", message: "Syncing changes" },
        { priority: "assertive", message: "Conflict" },
        { priority: "polite", message: "Syncing changes" },
      ]);
    releaseCreate();
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await expect
      .poll(() => saveEvents(page))
      .toEqual([
        { priority: "polite", message: "Syncing changes" },
        { priority: "assertive", message: "Conflict" },
        { priority: "polite", message: "Syncing changes" },
        { priority: "polite", message: "Saved" },
      ]);
    await selectSurface(page, timelineViewSchemaId);
    patches.failNextPatch(409, "illegal_transition", {
      recordId: row.record_id,
    });
    await editTimelineSummary(page, row.record_id, "Terminal blocked edit", {
      outcome: "rejected",
    });
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
    await selectSurface(page, assessmentsViewSchemaId);
    const terminalAction = page.getByTestId(saveStateActionButtonTestId());
    await expect(terminalAction).toHaveAccessibleDescription(
      "Conflict A queued edit was not saved. Correct it in its cell, or discard the blocked edit to continue with later queued edits.",
    );
    await terminalAction.click();
    await expectRecoveryFocus(page, "Queued edit recovery");
    await page.getByTestId(workbookEditRecoveryDiscardButtonTestId()).click();
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");

    releaseCreate();

    await removeOwnedRoute(page, pattern, handler);
    await patches.dispose();
  } finally {
    holdCreateBarrier.cancel();
  }
});

/** The boxes that recovery work must not move, and the strip that states it. */
async function stripAndWorkArea(page: Page) {
  const box = (locator: Locator) =>
    locator.evaluate((element) => {
      const { bottom, height, top } = element.getBoundingClientRect();
      return { bottom, height, top };
    });
  return {
    browsing: await box(page.getByRole("group", { name: "Workbook browsing" })),
    grid: await box(page.getByTestId(gridShellTestId(timelineViewSchemaId))),
    strip: await box(page.getByTestId(workbookShellSlotTestId("status-strip"))),
  };
}

/**
 * The strip's controls that reach out of its content box, and those whose
 * focus scrolls something around the strip. A control half a pixel too high
 * does both: the work area then moves by a pixel, or the control stays cut.
 */
async function stripControlsOutOfPlace(page: Page) {
  return page
    .getByTestId(workbookShellSlotTestId("status-strip"))
    .evaluate((strip) => {
      const around: Element[] = [];
      for (
        let element = strip.parentElement;
        element;
        element = element.parentElement
      )
        around.push(element);
      const offsets = () => around.map((element) => element.scrollTop);
      const before = document.activeElement;
      const top =
        strip.getBoundingClientRect().top +
        Number.parseFloat(getComputedStyle(strip).borderTopWidth);
      const bottom = strip.getBoundingClientRect().bottom;
      const wrong: string[] = [];
      for (const control of strip.querySelectorAll<HTMLElement>("button")) {
        const name = control.getAttribute("aria-label") ?? control.textContent;
        const box = control.getBoundingClientRect();
        if (box.height === 0) continue;
        if (box.top < top || box.bottom > bottom)
          wrong.push(
            `${name}: ${box.top} to ${box.bottom} in ${top} to ${bottom}`,
          );
        const rest = offsets();
        control.focus();
        const moved = offsets();
        if (moved.some((offset, index) => offset !== rest[index]))
          wrong.push(`${name}: focus scrolls ${rest} to ${moved}`);
        around.forEach((element, index) => {
          element.scrollTop = rest[index] ?? 0;
        });
      }
      const last = document.activeElement;
      if (last instanceof HTMLElement) last.blur();
      if (before instanceof HTMLElement) before.focus({ preventScroll: true });
      return wrong;
    });
}

/**
 * The labels of the strip that do not show whole, by the width of their text.
 * A label a tenth of a pixel short already ends in an ellipsis, which
 * `scrollWidth` does not tell.
 */
async function cutStripLabels(page: Page, shortened: string) {
  return page
    .getByTestId(workbookShellSlotTestId("status-strip"))
    .evaluate((strip, message) => {
      const cut: string[] = [];
      for (const element of strip.querySelectorAll<HTMLElement>("*")) {
        const text = element.textContent ?? "";
        if (
          text === "" ||
          text === message ||
          element.childElementCount > 0 ||
          element.closest('[style*="clip-path"]')
        )
          continue;
        let clip = element;
        while (
          clip !== strip &&
          getComputedStyle(clip).overflowX === "visible" &&
          clip.parentElement
        )
          clip = clip.parentElement;
        const words = document.createRange();
        words.selectNodeContents(element);
        const style = getComputedStyle(clip);
        const room =
          clip.getBoundingClientRect().width -
          Number.parseFloat(style.paddingLeft) -
          Number.parseFloat(style.paddingRight) -
          Number.parseFloat(style.borderLeftWidth) -
          Number.parseFloat(style.borderRightWidth);
        if (words.getBoundingClientRect().width > room + 0.001) cut.push(text);
      }
      return cut;
    }, shortened);
}

test("Show Review recovery with its message in every band and move nothing for it.", async ({
  page,
}) => {
  const { row } = await seed(page);
  const textSpacing = `
    #root * {
      letter-spacing: 0.12em !important;
      line-height: 1.5 !important;
      word-spacing: 0.16em !important;
    }
  `;
  const bands = [
    { width: 1440, spaced: false },
    { width: 1024, spaced: false },
    { width: 768, spaced: false },
    { width: 768, spaced: true },
    { width: 640, spaced: false },
    { width: 480, spaced: false },
  ];
  const inEachBand = async (check: (index: number) => Promise<void>) => {
    for (const [index, band] of bands.entries()) {
      await viewportSettlesAt(page, { width: band.width, height: 900 });
      await withPresentation(
        page,
        band.spaced ? { textSpacing } : {},
        async () => check(index),
      );
    }
    await viewportSettlesAt(page, { width: 1440, height: 900 });
  };
  const command = page.getByRole("button", {
    name: "Review recovery",
    exact: true,
  });
  const quiet: Awaited<ReturnType<typeof stripAndWorkArea>>[] = [];
  await inEachBand(async (index) => {
    await expect(command).toHaveCount(0);
    quiet[index] = await stripAndWorkArea(page);
    // One line is the strip's one height, also where the strip can wrap.
    expect(quiet[index]?.strip.height, `${bands[index]?.width}`).toBe(32);
    expect(
      await stripControlsOutOfPlace(page),
      `${bands[index]?.width}`,
    ).toEqual([]);
  });

  const patches = await installPatchController(page);
  patches.failNextPatch(409, "client_txn_conflict", {
    recordId: row.record_id,
  });
  await editTimelineSummary(page, row.record_id, "Blocked in every band", {
    outcome: "rejected",
    rejectedMarker: "pending",
  });
  const message =
    "A queued edit conflicts with an earlier request. Send it as a new request, or discard it to continue.";
  const label = page.getByTestId(saveStateTestId());
  await expect(label).toHaveText("Conflict");
  await inEachBand(async (index) => {
    const band = `${bands[index]?.width}${bands[index]?.spaced ? " spaced" : ""}`;
    // One statement: the label is text and the command after it is the one
    // way in, with the message beside or below it.
    await expect(command, band).toHaveCount(1);
    await expect(command, band).toBeInViewport({ ratio: 1 });
    await expect(label.locator("xpath=ancestor::button"), band).toHaveCount(0);
    const statement = await command.evaluate((element, testId) => {
      const strip = element.closest('[aria-label="Status strip"]');
      const save = strip?.querySelector(`[data-testid="${testId}"]`);
      const detail = document.getElementById(
        element.getAttribute("aria-describedby")?.split(" ")[1] ?? "",
      );
      if (!strip || !save || !detail)
        throw new Error("The strip does not hold the whole statement");
      const stripBox = strip.getBoundingClientRect();
      const detailBox = detail.getBoundingClientRect();
      return {
        afterLabel:
          (save.compareDocumentPosition(element) &
            Node.DOCUMENT_POSITION_FOLLOWING) !==
          0,
        message: detail.textContent,
        messageInside:
          detailBox.left >= stripBox.left &&
          detailBox.right <= stripBox.right &&
          detailBox.top >= stripBox.top &&
          detailBox.bottom <= stripBox.bottom,
        messageWidth: detailBox.width,
        stripBottom: stripBox.bottom,
        viewportBottom: window.innerHeight,
      };
    }, saveStateTestId());
    expect(statement.afterLabel, band).toBe(true);
    expect(statement.message, band).toContain(message);
    expect(statement.messageInside, band).toBe(true);
    expect(statement.messageWidth, band).toBeGreaterThan(48);
    expect(statement.stripBottom, band).toBeLessThanOrEqual(
      statement.viewportBottom,
    );
    if (bands[index]?.width === 768)
      expect(await cutStripLabels(page, message), band).toEqual([]);
    expect(await stripControlsOutOfPlace(page), band).toEqual([]);
    const now = await stripAndWorkArea(page);
    expect(Number.isInteger(now.grid.bottom), band).toBe(true);
    // Below the supported minimum the message takes a line of its own.
    if ((bands[index]?.width ?? 0) >= 768)
      expect(now, band).toEqual(quiet[index]);
  });

  // Tab reaches the command from the strip's control before it.
  await command.focus();
  await page.keyboard.press("Shift+Tab");
  await expect(command).not.toBeFocused();
  expect(
    await page
      .getByTestId(workbookShellSlotTestId("status-strip"))
      .evaluate((strip) => strip.contains(document.activeElement)),
  ).toBe(true);
  await page.keyboard.press("Tab");
  await expect(command).toBeFocused();
  await page.keyboard.press("Enter");
  await expectRecoveryFocus(page, "Queued edit recovery");
  await page.keyboard.press("Escape");
  await expect(command).toBeFocused();
  await command.press("Enter");
  await page.getByTestId(workbookEditRecoveryDiscardButtonTestId()).click();
  await expect(label).toHaveText("Saved");
  await expect(command).toHaveCount(0);
  await patches.dispose();
});

test("Keep queue overflow globally accessible after real editor admission reaches capacity.", async ({
  page,
}) => {
  test.setTimeout(180_000);
  const { incidentId, row } = await seed(page);
  // The fixture fills the current 64-unit FIFO and attempts one additional edit.
  const rows = [row];
  for (let index = 1; index <= 64; index += 1) {
    rows.push(
      await createViewRow(page, incidentId, timelineViewSchemaId, {
        client_txn_id: uniqueTxn("overflow-row"),
        "timeline.activity_synopsis_text": `Overflow fixture ${index}`,
      }),
    );
  }
  // One row on each entity surface, to attempt a sixty-fifth unit there too.
  const entities = [];
  for (const entity of [
    {
      view: hostsViewSchemaId,
      field: "host.display_name",
      identity: "host.hostname",
    },
    {
      view: identitiesViewSchemaId,
      field: "identity.display_name",
      identity: "identity.upn",
    },
  ] as const)
    entities.push({
      ...entity,
      row: await createViewRow(page, incidentId, entity.view, {
        client_txn_id: uniqueTxn("overflow-entity"),
        [entity.field]: "Overflow entity",
        [entity.identity]: "overflow.example",
      }),
    });
  await page.reload();
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  await observeSaveEvents(page);
  const patches = await installPatchTransportFailureController(page);
  {
    patches.disconnect();
    for (const [index, target] of rows.entries()) {
      await editTimelineSummary(
        page,
        target.record_id,
        `Queued edit ${index}`,
        {
          outcome: index < 64 ? "queued" : "refused",
          expectedQueueCount: Math.min(index + 1, 64),
          iteration: index + 1,
        },
      );
      if (index === 0) {
        await selectSurface(page, notesViewSchemaId);
        await expect.poll(() => pendingReplayCount(page)).toBe(1);
        await selectSurface(page, timelineViewSchemaId);
      }
    }
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
    // The queue is one FIFO for every surface. Hosts and Identities refuse
    // their own sixty-fifth unit before admission: the editor keeps its
    // draft and focus, and Enter opens no destination.
    for (const entity of entities) {
      await selectSurface(page, entity.view);
      await scrollGridCellIntoView({
        page,
        surface: entity.view,
        recordId: entity.row.record_id,
        cellKey: entity.field,
      });
      await page
        .getByTestId(rowCellTestId(entity.row.record_id, entity.field))
        .click();
      const refusedEntityEditor = page.getByTestId(
        workbookGridEditorTestId(entity.row.record_id, entity.field),
      );
      await refusedEntityEditor.fill("Refused entity edit");
      await refusedEntityEditor.press("Enter");
      await expect(refusedEntityEditor).toBeFocused();
      await expect(refusedEntityEditor).toHaveValue("Refused entity edit");
      await expect.poll(() => pendingReplayCount(page)).toBe(64);
      // Escape drops the unsent draft, so the queue keeps its 64 units.
      await refusedEntityEditor.press("Escape");
      await expect(refusedEntityEditor).toHaveCount(0);
    }
    await selectSurface(page, notesViewSchemaId);
    const action = page.getByTestId(saveStateActionButtonTestId());
    await expect(action).toHaveAccessibleDescription(
      "Conflict Too many edits are waiting. They are kept; the latest edit is not saved yet.",
    );
    await action.click();
    const overflow = page.getByRole("region", {
      name: "Workbook queued edit overflow",
    });
    await expectRecoveryFocus(page, "Too many edits waiting");
    await expect(overflow).toContainText("the latest edit is not saved yet");
    await expect
      .poll(() => saveEvents(page))
      .toEqual([
        { priority: "polite", message: "Syncing changes" },
        { priority: "assertive", message: "Conflict" },
      ]);
    // Reattach the source surface before replay; old editor presentation stays detached.
    await selectSurface(page, timelineViewSchemaId);
    await page.getByTestId(saveStateActionButtonTestId()).click();
    await expectRecoveryFocus(page, "Too many edits waiting");
    patches.connect();
    await expect
      .poll(() => successfulPatchCalls(patches.calls).length, {
        timeout: 60_000,
      })
      .toBe(64);
    expect(
      successfulPatchCalls(patches.calls).map((call) => call.recordId),
    ).toEqual(rows.slice(0, 64).map((target) => target.record_id));
    expect(
      successfulPatchCalls(patches.calls).map((call) =>
        summaryPatchValue(call.body),
      ),
    ).toEqual(rows.slice(0, 64).map((_, index) => `Queued edit ${index}`));
    await expect.poll(() => pendingReplayCount(page)).toBe(0);
    await expectRecoveryFocus(page, "Too many edits waiting");
    await expectServerSummaries(
      page,
      incidentId,
      Object.fromEntries(
        rows
          .slice(0, 64)
          .map((target, index) => [target.record_id, `Queued edit ${index}`]),
      ),
    );
    await overflow.press("Escape");
    await expect(overflow).not.toBeVisible();
    await expect(page.getByTestId(saveStateActionButtonTestId())).toBeFocused();
    await page.getByTestId(saveStateActionButtonTestId()).press("Enter");
    await expectRecoveryFocus(page, "Too many edits waiting");
    await overflow
      .getByRole("button", { name: "Close queued edit notice" })
      .click();
    await selectSurface(page, timelineViewSchemaId);
    const refused = rows[64];
    if (refused === undefined) throw new Error("Missing refused row fixture");
    await scrollGridCellIntoView({
      page,
      surface: timelineViewSchemaId,
      recordId: refused.record_id,
      cellKey: "timeline.activity_synopsis_text",
    });
    await page
      .getByTestId(
        rowCellTestId(refused.record_id, "timeline.activity_synopsis_text"),
      )
      .click();
    const refusedEditor = page.getByTestId(
      timelineScalarEditorTestId({
        recordId: refused.record_id,
        fieldKey: "timeline.activity_synopsis_text",
        surface: "grid",
      }),
    );
    await expect(refusedEditor).toHaveValue("Queued edit 64");
    // An explicit retry admits the previously refused local draft after capacity is available.
    await refusedEditor.press("Enter");
    await expect
      .poll(() => successfulPatchCalls(patches.calls).length)
      .toBe(65);
    await expectServerSummaries(page, incidentId, {
      [refused.record_id]: "Queued edit 64",
    });
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");

    await patches.dispose();
  }
});
