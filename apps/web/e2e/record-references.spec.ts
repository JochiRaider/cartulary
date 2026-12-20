import {
  gridShellTestId,
  rowCellTestId,
  rowHistoryOpenButtonTestId,
  timelineInspectorTestId,
  timelineMutationSubstrateReadyTestId,
  timelineScalarEditorTestId,
} from "@cartulary/ui-contracts";
import {
  taskRequestsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page, Request } from "@playwright/test";
import { expect, test } from "./fixtures";
import { createIncident } from "./support/incidents/fixtures";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { installOwnedRoute } from "./support/transport/requestInterception";
import { createViewRow } from "./support/workbook/query";
import { showInspectorSection } from "./support/workbook/responsiveControls";
import {
  clickTimelineRowAction,
  ensureTimelineGridTargetVisible,
  openTimelineInspector,
} from "./support/workbook/rowMutations";

const summaryField = "timeline.activity_synopsis_text";
const referencePath = /^\/api\/v1\/records\/([0-9a-f-]{36})\/references$/u;

function referenceSubject(request: Request): string | null {
  return new URL(request.url()).pathname.match(referencePath)?.[1] ?? null;
}

async function seedTimeline(page: Page, label: string, count: number) {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey(label),
    "Referenced by request discipline",
  );
  const rows = [];
  for (let index = 0; index < count; index += 1)
    rows.push(
      await createViewRow(page, incidentId, timelineViewSchemaId, {
        client_txn_id: uniqueTxn(`referenced-by-row-${index}`),
        [summaryField]: `Referenced by row ${index}`,
      }),
    );
  return { incidentId, rows };
}

async function citeFromTask(
  page: Page,
  incidentId: string,
  recordId: string,
  title: string,
) {
  await createViewRow(page, incidentId, taskRequestsViewSchemaId, {
    client_txn_id: uniqueTxn("referenced-by-task"),
    "task.title": title,
    "task.task_kind": "follow_up",
    "task.linked_record_ids": {
      kind: "collection_actions_v1",
      actions: [{ op: "add_record_ref", linked_record_id: recordId }],
    },
  });
}

async function openTimeline(page: Page, incidentId: string) {
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(
      timelineViewSchemaId,
    )}`,
  );
  await expect(
    page.getByTestId(gridShellTestId(timelineViewSchemaId)),
  ).toBeVisible();
  await expect(
    page.getByTestId(timelineMutationSubstrateReadyTestId()),
  ).toBeVisible();
}

/** One pointer gesture selects the row; Record follows it (Core 04 AC-627). */
async function selectRow(page: Page, recordId: string) {
  const cell = rowCellTestId(recordId, summaryField);
  await ensureTimelineGridTargetVisible(page, cell);
  await page.getByTestId(cell).click({ position: { x: 3, y: 3 } });
  // The gesture also opens the writable summary's editor; cancel it.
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
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveAttribute(
    "data-record-id",
    recordId,
  );
}

test("Referenced by reads nothing while collapsed across twenty selections, and a retarget aborts an expanded read whose response never renders.", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, "REFBYREQUESTS", 21);
  const first = rows[0];
  const last = rows[20];
  if (first === undefined || last === undefined) throw new Error("No rows");
  await citeFromTask(page, incidentId, first.record_id, "Citing task first");
  await citeFromTask(page, incidentId, last.record_id, "Citing task last");
  const reads: string[] = [];
  page.on("request", (request) => {
    const subject = referenceSubject(request);
    if (subject !== null) reads.push(subject);
  });

  await openTimeline(page, incidentId);
  await openTimelineInspector(page, first.record_id);
  for (const row of rows.slice(1)) await selectRow(page, row.record_id);
  const inspector = page.getByTestId(timelineInspectorTestId());
  const disclosure = inspector.getByRole("button", {
    name: "Referenced by",
    exact: true,
  });
  await expect(disclosure).toHaveAttribute("aria-expanded", "false");
  // Opening Record and twenty selection changes read nothing.
  expect(reads).toEqual([]);

  // The read of the last row is held until the selection has moved on.
  let release = () => {};
  const held = new Promise<void>((resolve) => {
    release = resolve;
  });
  await installOwnedRoute(
    page,
    (url) => url.pathname === `/api/v1/records/${last.record_id}/references`,
    async (route) => {
      await held;
      await route.continue().catch(() => undefined);
    },
  );
  const aborted = page.waitForEvent(
    "requestfailed",
    (request) => referenceSubject(request) === last.record_id,
  );
  await disclosure.click();
  await expect(disclosure).toHaveAttribute("aria-expanded", "true");
  await expect(inspector.getByText("Loading references.")).toBeVisible();
  expect(reads).toEqual([last.record_id]);

  await selectRow(page, first.record_id);
  await aborted;
  const incoming = inspector.getByRole("region", {
    name: "Referenced by",
    exact: true,
  });
  await expect(
    incoming.getByRole("button", { name: /^Open Citing task first in / }),
  ).toBeVisible();
  expect(reads).toEqual([last.record_id, first.record_id]);
  release();
  await expect(inspector.getByText(/Citing task last/u)).toHaveCount(0);
  await expect(disclosure).toHaveText("Referenced by");
});

test("Referenced by is reached by keyboard and by its Inspect command, shows no count, and keeps focus on its disclosure row.", async ({
  page,
}) => {
  const { incidentId, rows } = await seedTimeline(page, "REFBYKEYS", 1);
  const subject = rows[0];
  if (subject === undefined) throw new Error("No row");
  await citeFromTask(page, incidentId, subject.record_id, "Keyboard task");
  await openTimeline(page, incidentId);
  await openTimelineInspector(page, subject.record_id);
  const inspector = page.getByTestId(timelineInspectorTestId());
  const disclosure = inspector.getByRole("button", {
    name: "Referenced by",
    exact: true,
  });
  await expect(disclosure).toHaveText("Referenced by");
  await disclosure.focus();
  await page.keyboard.press("Enter");
  await expect(disclosure).toHaveAttribute("aria-expanded", "true");
  const incoming = inspector.getByRole("region", {
    name: "Referenced by",
    exact: true,
  });
  await expect(
    incoming.getByRole("button", { name: /^Open Keyboard task in / }),
  ).toBeVisible();
  // Results arrive without taking focus, and the row still has no count.
  await expect(disclosure).toBeFocused();
  await expect(disclosure).toHaveText("Referenced by");
  await page.keyboard.press("Space");
  await expect(disclosure).toHaveAttribute("aria-expanded", "false");
  await expect(incoming).toHaveCount(0);

  // The Inspect command of the selected record opens Relationships with the
  // region expanded.
  await selectRow(page, subject.record_id);
  await page.getByRole("button", { name: "Commands", exact: true }).click();
  const commands = page.getByRole("region", { name: "Commands", exact: true });
  await commands
    .getByRole("textbox", { name: "Search commands", exact: true })
    .fill("Referenced by");
  await commands
    .getByRole("button", { name: "Inspect · Referenced by", exact: true })
    .click();
  await expect(disclosure).toHaveAttribute("aria-expanded", "true");
  await expect(
    incoming.getByRole("button", { name: /^Open Keyboard task in / }),
  ).toBeVisible();

  // Reopening keeps History in place while the expanded region above it
  // reads again, so the current section stays the one in view.
  await showInspectorSection(inspector, "History");
  const history = inspector.getByRole("heading", {
    name: "History",
    level: 3,
  });
  const historyOffset = () =>
    history.evaluate((heading) => {
      const body = heading.closest("[data-inspector-scroll-body]");
      if (!body) throw new Error("History is outside the inspector body");
      return (
        heading.getBoundingClientRect().top - body.getBoundingClientRect().top
      );
    });
  const positioned = await historyOffset();
  await inspector
    .getByRole("button", { name: "Close inspector", exact: true })
    .click();
  await expect(inspector).toHaveCount(0);
  let release = () => {};
  let gate = Promise.resolve();
  const hold = () => {
    gate = new Promise<void>((resolve) => {
      release = resolve;
    });
  };
  await installOwnedRoute(
    page,
    (url) => url.pathname === `/api/v1/records/${subject.record_id}/references`,
    async (route) => {
      await gate;
      await route.continue().catch(() => undefined);
    },
  );
  hold();
  await page
    .getByRole("button", { name: "Open inspector", exact: true })
    .click();
  await expect(inspector.getByText("Loading references.")).toBeVisible();
  release();
  await expect(
    incoming.getByRole("button", { name: /^Open Keyboard task in / }),
  ).toBeVisible();
  await expect
    .poll(async () => Math.abs((await historyOffset()) - positioned))
    .toBeLessThanOrEqual(1);
  const historyButton = inspector
    .getByRole("navigation", { name: "Inspector sections" })
    .getByRole("button", { name: "History", exact: true });
  await expect(historyButton).toHaveAttribute("aria-current", "location");

  // An open that goes straight to History, as the row History action does on
  // a first open, positions Details and then History, and holds History too.
  await showInspectorSection(inspector, "Details");
  await inspector
    .getByRole("button", { name: "Close inspector", exact: true })
    .click();
  await expect(inspector).toHaveCount(0);
  hold();
  await clickTimelineRowAction(
    page,
    subject.record_id,
    rowHistoryOpenButtonTestId(subject.record_id),
  );
  await expect(inspector.getByText("Loading references.")).toBeVisible();
  const focusInHistory = () =>
    history.evaluate(
      (heading) =>
        heading.closest("section")?.contains(document.activeElement) ?? false,
    );
  await expect.poll(focusInHistory).toBe(true);
  const opened = await historyOffset();
  release();
  await expect(
    incoming.getByRole("button", { name: /^Open Keyboard task in / }),
  ).toBeVisible();
  await expect
    .poll(async () => Math.abs((await historyOffset()) - opened))
    .toBeLessThanOrEqual(1);
  await expect(historyButton).toHaveAttribute("aria-current", "location");
  expect(await focusInHistory()).toBe(true);
});
