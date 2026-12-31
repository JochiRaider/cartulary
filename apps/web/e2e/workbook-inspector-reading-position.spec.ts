import { scrollGridTargetIntoView } from "@cartulary/test-utils/grid";
import {
  entityInspectButtonTestId,
  entityInspectorTestId,
  entityMergeControlTestId,
  gridShellTestId,
  rowCellTestId,
  rowHistoryOpenButtonTestId,
  timelineInspectorTestId,
  timelineMutationSubstrateReadyTestId,
  timelineScalarEditorTestId,
  workbookColumnsMenuTestId,
  workbookColumnsMenuTriggerTestId,
  workbookInspectorFeatureActionTestId,
  workbookInspectorToggleTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import {
  assessmentsViewSchemaId,
  hostsViewSchemaId,
  taskRequestsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Locator, Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import {
  collectionActionsPayload,
  collectionItems,
  hostRefsFieldKey,
  requireItemByRawText,
} from "./support/entities/mentions";
import { createIncident } from "./support/incidents/fixtures";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import {
  bodyOffset,
  documentWritesInside,
  expectBodyOffsetKept,
  expectFocusedPlaceKept,
  expectSectionIndicatorMatchesBody,
  installHeldRequests,
  pressAsNestedContentArrives,
  releasePressAsBodySettles,
  releasePressCommittingResponse,
} from "./support/workbook/inspectorReadingPosition";
import { createViewRow, patchRecord } from "./support/workbook/query";
import {
  clickTimelineRowAction,
  ensureTimelineGridTargetVisible,
  openTimelineInspector,
} from "./support/workbook/rowMutations";

// Design §12.7 reading position: late layout change above the placed section,
// and later the focused control or the reader's place, does not move it.

const summaryField = "timeline.activity_synopsis_text";
const adjacent = { height: 720, width: 1280 };
const narrow = { height: 640, width: 320 };
// The five labels fit the adjacent 420px dock and fold into Sections at 320px.
const layouts = [
  { direct: true, viewport: adjacent },
  { direct: false, viewport: narrow },
] as const;

async function seedTimeline(page: Page, label: string, count: number) {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey(label),
    "Inspector reading position",
  );
  const rows = [];
  for (let index = 0; index < count; index += 1)
    rows.push(
      await createViewRow(page, incidentId, timelineViewSchemaId, {
        client_txn_id: uniqueTxn(`reading-position-row-${index}`),
        [summaryField]: `Reading position row ${index}`,
      }),
    );
  return { incidentId, rows };
}

/** A Task Request citing the row gives Relationships a late-loading region. */
async function seedCitedRow(page: Page, label: string) {
  const { incidentId, rows } = await seedTimeline(page, label, 1);
  const subject = rows[0];
  if (subject === undefined) throw new Error("No seeded row");
  await createViewRow(page, incidentId, taskRequestsViewSchemaId, {
    client_txn_id: uniqueTxn("reading-position-task"),
    "task.title": "Reading task",
    "task.task_kind": "follow_up",
    "task.linked_record_ids": {
      kind: "collection_actions_v1",
      actions: [{ op: "add_record_ref", linked_record_id: subject.record_id }],
    },
  });
  return { incidentId, subject };
}

async function openSurface(page: Page, incidentId: string, view: string) {
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(view)}`,
  );
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
  if (view === timelineViewSchemaId)
    await expect(
      page.getByTestId(timelineMutationSubstrateReadyTestId()),
    ).toBeVisible();
}

/**
 * Chooses a section in the presentation the width settles on. A first open
 * may show Sections until its labels are measured, so waiting for the known
 * presentation avoids acting on the transient one.
 */
async function chooseSection(
  inspector: Locator,
  name: string,
  direct: boolean,
) {
  if (!direct)
    await inspector
      .getByRole("button", { expanded: false, name: /^Sections: / })
      .click();
  await inspector
    .getByRole("navigation", { exact: true, name: "Inspector sections" })
    .getByRole("button", { exact: true, name })
    .click();
}

function sectionHeading(inspector: Locator, name: string) {
  return inspector.getByRole("heading", { exact: true, level: 3, name });
}

async function closeInspector(inspector: Locator) {
  await inspector
    .getByRole("button", { exact: true, name: "Close inspector" })
    .click();
  await expect(inspector).toHaveCount(0);
}

function focusWithin(heading: Locator) {
  return heading.evaluate(
    (element) =>
      element.closest("section")?.contains(document.activeElement) ?? false,
  );
}

/**
 * Shows the cited row in Referenced by. Expanded once in a page, the region
 * stays expanded and reads again on every later open.
 */
async function showReferences(
  inspector: Locator,
  loaded: Locator,
  expandedBefore: boolean,
) {
  const disclosure = inspector.getByRole("button", {
    exact: true,
    name: "Referenced by",
  });
  await expect(disclosure).toHaveAttribute(
    "aria-expanded",
    String(expandedBefore),
  );
  if (!expandedBefore) await disclosure.click();
  await expect(disclosure).toHaveAttribute("aria-expanded", "true");
  await expect(loaded).toBeVisible();
}

async function focusTimelineCell(page: Page, recordId: string) {
  const testId = rowCellTestId(recordId, summaryField);
  await ensureTimelineGridTargetVisible(page, testId);
  const cell = page.getByTestId(testId);
  await cell.evaluate((element) => {
    const gridCell = element.closest<HTMLElement>('[role="gridcell"]');
    if (!gridCell) throw new Error("Missing committed grid cell");
    gridCell.focus();
  });
  await expect(
    cell.locator('xpath=ancestor::*[@role="gridcell"]'),
  ).toBeFocused();
}

/** One pointer gesture selects the row and opens its summary editor. */
async function selectRowByPointer(page: Page, recordId: string) {
  const testId = rowCellTestId(recordId, summaryField);
  await ensureTimelineGridTargetVisible(page, testId);
  await page.getByTestId(testId).click({ position: { x: 3, y: 3 } });
  const editor = page.getByTestId(
    timelineScalarEditorTestId({
      fieldKey: summaryField,
      recordId,
      surface: "grid",
    }),
  );
  await expect(editor).toBeFocused();
  await editor.press("Escape");
  await expect(editor).toHaveCount(0);
}

/** The record whose summary cell holds keyboard focus, read without moving it. */
function focusedRecord(page: Page, recordIds: readonly string[]) {
  const cells = recordIds.map((recordId) => ({
    recordId,
    testId: rowCellTestId(recordId, summaryField),
  }));
  return page.evaluate(
    (candidates) =>
      candidates.find(({ testId }) => {
        const cell = document.querySelector(`[data-testid="${testId}"]`);
        const active = document.activeElement;
        return (
          cell !== null &&
          active !== null &&
          (active === cell || active.contains(cell))
        );
      })?.recordId ?? null,
    cells,
  );
}

test("keeps the inspector reading position through late content", async ({
  page,
}) => {
  const { incidentId, subject } = await seedCitedRow(page, "READPOS");
  const references = await installHeldRequests(
    page,
    (url) => url.pathname === `/api/v1/records/${subject.record_id}/references`,
  );
  const inspector = page.getByTestId(timelineInspectorTestId());
  const toggle = page.getByTestId(
    workbookInspectorToggleTestId(timelineViewSchemaId),
  );
  const history = sectionHeading(inspector, "History");
  const loading = inspector.getByText("Loading references.");
  const loaded = inspector
    .getByRole("region", { exact: true, name: "Referenced by" })
    .getByRole("button", { name: /^Open Reading task in / });
  await openSurface(page, incidentId, timelineViewSchemaId);
  for (const [index, { direct, viewport }] of layouts.entries()) {
    await viewportSettlesAt(page, viewport);
    await openTimelineInspector(page, subject.record_id);
    await showReferences(inspector, loaded, index > 0);

    // Reopening places the retained History section and holds it while the
    // expanded region above it reads again.
    await chooseSection(inspector, "History", direct);
    const placed = await bodyOffset(history);
    await closeInspector(inspector);
    references.hold();
    await toggle.click();
    await expect(loading).toBeVisible();
    references.release();
    await expect(loaded).toBeVisible();
    await expectBodyOffsetKept(history, placed);
    await expectSectionIndicatorMatchesBody(inspector);

    // Space on the row's cell opens Evidence at its entry, which stays put.
    await closeInspector(inspector);
    references.hold();
    await focusTimelineCell(page, subject.record_id);
    await page.keyboard.press("Space");
    await expect(loading).toBeVisible();
    const evidence = sectionHeading(inspector, "Evidence");
    await expect.poll(() => focusWithin(evidence)).toBe(true);
    const entry = await bodyOffset(page.locator(":focus"));
    references.release();
    await expect(loaded).toBeVisible();
    await expectFocusedPlaceKept(page, entry);
    await expectSectionIndicatorMatchesBody(inspector);
    await closeInspector(inspector);
  }

  // The row History action goes straight to History on a first open, after
  // Details was placed, and holds History too.
  await viewportSettlesAt(page, adjacent);
  await openTimelineInspector(page, subject.record_id);
  await chooseSection(inspector, "Details", true);
  await closeInspector(inspector);
  references.hold();
  await clickTimelineRowAction(
    page,
    subject.record_id,
    rowHistoryOpenButtonTestId(subject.record_id),
  );
  await expect(loading).toBeVisible();
  await expect.poll(() => focusWithin(history)).toBe(true);
  const opened = await bodyOffset(history);
  references.release();
  await expect(loaded).toBeVisible();
  await expectBodyOffsetKept(history, opened);
  await expectSectionIndicatorMatchesBody(inspector);
  expect(await focusWithin(history)).toBe(true);
});

/** History placed by reopening, while the cited row's references are held. */
async function reopenWithReferencesHeld(
  page: Page,
  label: string,
  direct: boolean,
) {
  const { incidentId, subject } = await seedCitedRow(page, label);
  const references = await installHeldRequests(
    page,
    (url) => url.pathname === `/api/v1/records/${subject.record_id}/references`,
  );
  const inspector = page.getByTestId(timelineInspectorTestId());
  const loaded = inspector
    .getByRole("region", { exact: true, name: "Referenced by" })
    .getByRole("button", { name: /^Open Reading task in / });
  await openSurface(page, incidentId, timelineViewSchemaId);
  await viewportSettlesAt(page, direct ? adjacent : narrow);
  await openTimelineInspector(page, subject.record_id);
  await showReferences(inspector, loaded, false);
  await chooseSection(inspector, "History", direct);
  await closeInspector(inspector);
  references.hold();
  await page
    .getByTestId(workbookInspectorToggleTestId(timelineViewSchemaId))
    .click();
  await expect(inspector.getByText("Loading references.")).toBeVisible();
  return {
    history: sectionHeading(inspector, "History"),
    inspector,
    loaded,
    release: references.release,
  };
}

test("keeps the reader's place through late content after a reading scroll", async ({
  page,
}) => {
  const { history, inspector, loaded, release } =
    await reopenWithReferencesHeld(page, "READSCROLL", true);
  const placed = await bodyOffset(history);
  await inspector.locator("[data-inspector-scroll-body]").hover();
  await page.mouse.wheel(0, 40);
  await expect
    .poll(async () => placed - (await bodyOffset(history)))
    .toBeGreaterThan(20);
  const read = await bodyOffset(history);
  release();
  await expect(loaded).toBeVisible();
  await expectBodyOffsetKept(history, read);
});

test("keeps a focused control's place through late content after focus moves on", async ({
  page,
}) => {
  const { history, inspector, loaded, release } =
    await reopenWithReferencesHeld(page, "READFOCUS", false);
  // Choosing History places it; Tab then moves focus on within the body.
  await inspector
    .getByRole("button", { expanded: false, name: /^Sections: / })
    .press("Enter");
  await inspector
    .getByRole("navigation", { exact: true, name: "Inspector sections" })
    .getByRole("button", { exact: true, name: "History" })
    .press("Enter");
  await expect.poll(() => focusWithin(history)).toBe(true);
  await page.keyboard.press("Tab");
  await expect
    .poll(() =>
      page.evaluate(
        () =>
          document.activeElement?.closest("[data-inspector-scroll-body]") !==
          null,
      ),
    )
    .toBe(true);
  const focused = await bodyOffset(page.locator(":focus"));
  release();
  await expect(loaded).toBeVisible();
  await expectFocusedPlaceKept(page, focused);
});

test("Inspect opens the active cell's row after keyboard movement", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, "INSPECTROW", 2);
  const [first, second] = rows;
  if (first === undefined || second === undefined)
    throw new Error("Missing seeded rows");
  const inspector = page.getByTestId(timelineInspectorTestId());
  const ids = [first.record_id, second.record_id];
  await openSurface(page, incidentId, timelineViewSchemaId);
  for (const { viewport } of layouts) {
    await viewportSettlesAt(page, viewport);
    const tops = [];
    for (const id of ids) {
      const testId = rowCellTestId(id, summaryField);
      await ensureTimelineGridTargetVisible(page, testId);
      tops.push((await page.getByTestId(testId).boundingBox())?.y ?? 0);
    }
    const [upper, lower] =
      (tops[0] ?? 0) <= (tops[1] ?? 0) ? ids : [...ids].reverse();
    if (upper === undefined || lower === undefined)
      throw new Error("Missing row order");
    // Space and Alt+H already open the active cell's row. Each round starts
    // from a pointer selection of the upper row, so Inspect cannot inherit it.
    for (const open of ["Space", "Alt+H", "Inspect"] as const) {
      await selectRowByPointer(page, upper);
      await page.keyboard.press("ArrowDown");
      await expect.poll(() => focusedRecord(page, ids)).toBe(lower);
      if (open === "Inspect")
        await page
          .getByTestId(workbookInspectorToggleTestId(timelineViewSchemaId))
          .click();
      else await page.keyboard.press(open);
      await expect(inspector, open).toHaveAttribute("data-record-id", lower);
      await closeInspector(inspector);
    }
  }
});

test("keeps an entity inspector's reading position while its Dependent Timeline preview loads", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("READPOSHOST"),
    "Inspector reading position on Hosts",
  );
  const host = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("reading-position-host"),
    "host.display_name": "Reading position host",
    "host.hostname": "reading-position-host",
  });
  const otherHost = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("reading-position-other-host"),
    "host.display_name": "Reading position other host",
    "host.hostname": "reading-position-other-host",
  });
  const timeline = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("reading-position-dependent"),
    [summaryField]: "Reading position dependent row",
    [hostRefsFieldKey]: collectionActionsPayload(["reading-position-host"]),
  });
  const mention = requireItemByRawText(
    collectionItems(timeline, hostRefsFieldKey),
    "reading-position-host",
  );
  await patchRecord(page, timeline.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: timeline.row_version,
    client_txn_id: uniqueTxn("reading-position-resolve"),
    changes: [
      {
        field_key: hostRefsFieldKey,
        action_payload: {
          kind: "collection_actions_v1",
          actions: [
            {
              op: "resolve_item",
              item_ref: String(mention.item_ref),
              resolved_record_id: host.record_id,
            },
          ],
        },
      },
    ],
  });
  // On Hosts only the Dependent Timeline preview reads the Timeline view.
  const preview = await installHeldRequests(page, (url) =>
    url.pathname.endsWith(`/views/${timelineViewSchemaId}/query`),
  );
  const inspector = page.getByTestId(entityInspectorTestId("host"));
  const history = sectionHeading(inspector, "History");
  const dependent = inspector.getByRole("heading", {
    exact: true,
    name: "Dependent Timeline",
  });
  const hostCell = page
    .getByTestId(rowCellTestId(host.record_id, "host.display_name"))
    .locator("xpath=ancestor::*[@role='gridcell'][1]");
  await openSurface(page, incidentId, hostsViewSchemaId);
  for (const { direct, viewport } of layouts) {
    await viewportSettlesAt(page, viewport);
    const inspect = entityInspectButtonTestId("host", host.record_id);
    await scrollGridTargetIntoView({
      page,
      surface: hostsViewSchemaId,
      targetTestId: inspect,
    });
    await page.getByTestId(inspect).click();
    await expect(dependent).toBeVisible();
    await chooseSection(inspector, "History", direct);
    const placed = await bodyOffset(history);
    await closeInspector(inspector);
    // Closing returns focus to what the inspector was opened from. A row's
    // Inspect command stands for its row: the grid draws the command again
    // when the inspector beside it opens and closes, so the return goes
    // through the grid to the row's cell.
    await expect(hostCell).toBeFocused();
    preview.hold();
    const toggle = page.getByTestId(
      workbookInspectorToggleTestId(hostsViewSchemaId),
    );
    await toggle.click();
    await expect(inspector).toBeVisible();
    await expect(dependent).toHaveCount(0);
    preview.release();
    await expect(dependent).toBeVisible();
    await expectBodyOffsetKept(history, placed);
    await expectSectionIndicatorMatchesBody(inspector);
    await closeInspector(inspector);
    await expect(toggle).toBeFocused();
  }

  // A row's Inspect command pressed while the inspector is open is the
  // invocation the close returns to. The narrowed grid is scrolled to bring
  // the commands back into view.
  await viewportSettlesAt(page, adjacent);
  const inspectOther = entityInspectButtonTestId("host", otherHost.record_id);
  const inspectHost = entityInspectButtonTestId("host", host.record_id);
  await scrollGridTargetIntoView({
    page,
    surface: hostsViewSchemaId,
    targetTestId: inspectOther,
  });
  await page.getByTestId(inspectOther).click();
  await expect(inspector).toContainText("Reading position other host");
  await scrollGridTargetIntoView({
    page,
    surface: hostsViewSchemaId,
    targetTestId: inspectHost,
  });
  await page.getByTestId(inspectHost).click();
  await expect(dependent).toBeVisible();
  await closeInspector(inspector);
  await expect(hostCell).toBeFocused();

  // A press or a key that has nothing to cancel renders nothing, so it
  // cannot carry waiting content into the event.
  await viewportSettlesAt(page, adjacent);
  const shell = await page
    .getByTestId(workbookShellReadyTestId())
    .boundingBox();
  if (!shell) throw new Error("The workbook shell has no box");
  const pressTopBar = () => page.mouse.click(shell.x + 3, shell.y + 3);
  await pressTopBar();
  expect(
    await documentWritesInside(page, "pointerdown", pressTopBar),
    "document writes inside a press on the top bar",
  ).toBe(0);
  await page
    .getByTestId(workbookInspectorToggleTestId(hostsViewSchemaId))
    .focus();
  expect(
    await documentWritesInside(page, "keydown", () => page.keyboard.press("a")),
    "document writes inside a key on a command",
  ).toBe(0);

  // A command pressed as the preview arrives receives its click even when
  // the preview commits inside the press, before focus reaches the command.
  // The open Columns menu closes on that press, and the render that closes
  // it commits the waiting preview with it.
  preview.hold();
  await page
    .getByTestId(workbookInspectorToggleTestId(hostsViewSchemaId))
    .click();
  await expect(inspector).toBeVisible();
  await expect(dependent).toHaveCount(0);
  const columns = page.getByTestId(
    workbookColumnsMenuTestId(hostsViewSchemaId),
  );
  await page
    .getByTestId(workbookColumnsMenuTriggerTestId(hostsViewSchemaId))
    .click();
  await expect(columns).toBeVisible();
  expect(
    await releasePressCommittingResponse(
      page,
      inspector.getByTestId(entityMergeControlTestId("start")),
      "Dependent Timeline",
      `/views/${timelineViewSchemaId}/query`,
      preview.release,
    ),
    "the preview committed inside the press",
  ).toBe(true);
  await expect(columns).toHaveCount(0);
  await expect(
    inspector.getByTestId(entityMergeControlTestId("loser-record")),
  ).toBeVisible();
  await closeInspector(inspector);

  // A command pressed while the preview loads above it receives its click
  // even when the preview arrives before the release and no frame has passed.
  preview.hold();
  await page
    .getByTestId(workbookInspectorToggleTestId(hostsViewSchemaId))
    .click();
  await expect(inspector).toBeVisible();
  await expect(dependent).toHaveCount(0);
  expect(
    await releasePressAsBodySettles(
      page,
      inspector.getByTestId(
        workbookInspectorFeatureActionTestId(
          hostsViewSchemaId,
          "create_related.evidence",
        ),
      ),
      "Dependent Timeline",
      preview.release,
    ),
    "the release was queued in the turn the preview arrived in",
  ).toBe(true);
  await expect(dependent).toBeVisible();
  await expect(
    page.getByRole("region", { exact: true, name: "New evidence" }),
  ).toBeVisible();

  // Content that arrives above a pressed command inside a scrollport nested
  // in the body is taken by that scrollport: the command stays under the
  // pointer and receives its click, and the body stays where the press left
  // it (Design §12.7).
  const nested = await pressAsNestedContentArrives(page, dependent);
  expect(nested.underPointer, "the command stayed under the pointer").toBe(
    true,
  );
  expect(nested.clicks, "the command received its click").toBe(1);
  expect(nested.portMoved, "the nested scrollport took the content").toBe(
    nested.arriving,
  );
  expect(nested.bodyMoved, "the body stayed where the press left it").toBe(0);

  // The pivot beside New evidence, pressed the same way as the preview
  // arrives above it, opens its surface. Each of the two commands was once
  // pressed right after the inspector opened and did nothing.
  await closeInspector(inspector);
  preview.hold();
  await page
    .getByTestId(workbookInspectorToggleTestId(hostsViewSchemaId))
    .click();
  await expect(inspector).toBeVisible();
  await expect(dependent).toHaveCount(0);
  expect(
    await releasePressAsBodySettles(
      page,
      inspector.getByTestId(
        workbookInspectorFeatureActionTestId(
          hostsViewSchemaId,
          "surface_pivot.assessments",
        ),
      ),
      "Dependent Timeline",
      preview.release,
    ),
    "the release was queued in the turn the preview arrived in",
  ).toBe(true);
  await expect(
    page.getByTestId(gridShellTestId(assessmentsViewSchemaId)),
  ).toBeVisible();
});
