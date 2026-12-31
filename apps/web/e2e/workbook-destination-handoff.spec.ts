import { scrollGridCellIntoView } from "@cartulary/test-utils/grid";
import {
  draftCellTestId,
  genericCreateFieldTestId,
  gridScrollportSelector,
  gridShellTestId,
  rowCellTestId,
  surfaceTabTestId,
  timelineInspectorTestId,
  workbookColumnsMenuTestId,
  workbookColumnsMenuTriggerTestId,
  workbookGridEditorTestId,
  workbookInspectorCloseButtonTestId,
  workbookInspectorFeatureActionTestId,
  workbookShellReadyTestId,
  workbookSurfacesMenuOptionTestId,
  workbookSurfacesMenuTriggerTestId,
} from "@cartulary/ui-contracts";
import {
  assessmentsViewSchemaId,
  evidenceViewSchemaId,
  hostsViewSchemaId,
  notesViewSchemaId,
  requireViewContract,
  taskRequestsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Locator, Page, Request } from "@playwright/test";
import { expect, test } from "./fixtures";
import { loginLocalSession } from "./support/auth/browserSession";
import { createIncident } from "./support/incidents/fixtures";
import { createIncidentMemberUser } from "./support/incidents/memberships";
import {
  uniqueEmail,
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import {
  holdBrowserRequest,
  installOwnedRoute,
  removeOwnedRoute,
} from "./support/transport/requestInterception";
import { createViewRow } from "./support/workbook/query";
import { revealViewBarControl } from "./support/workbook/responsiveControls";
import {
  activateCommittedGridCell,
  ensureTimelineGridTargetVisible,
  openGenericInspectorForRecord,
  openTimelineInspector,
} from "./support/workbook/rowMutations";

const title = "Destination handoff record";
const dateField = "timeline.date_entered_text";
const activityField = "timeline.activity_synopsis_text";
const cell = (page: Page, recordId: string, field = dateField) =>
  page
    .getByTestId(rowCellTestId(recordId, field))
    .locator('xpath=ancestor::*[@role="gridcell"][1]');

async function seed(page: Page) {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("HANDOFF"),
    "Destination handoff",
  );
  const record = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("handoff-record"),
    [activityField]: title,
  });
  return { incidentId, recordId: record.record_id };
}
async function enter(page: Page, incidentId: string) {
  await page.goto(`/?incident_id=${incidentId}`);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
}
async function surface(page: Page, view: string) {
  const tab = page.getByTestId(surfaceTabTestId(view));
  if ((page.viewportSize()?.width ?? 1440) > 1024) await tab.click();
  else {
    await page.getByTestId(workbookSurfacesMenuTriggerTestId()).click();
    await page.getByTestId(workbookSurfacesMenuOptionTestId(view)).click();
  }
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
}
async function pin(page: Page, recordId: string) {
  await openTimelineInspector(page, recordId);
  await page
    .getByRole("button", { name: "Pin record to Work", exact: true })
    .click();
  await page
    .getByTestId(workbookInspectorCloseButtonTestId(timelineViewSchemaId))
    .click();
}
async function work(page: Page) {
  await page.getByRole("button", { name: "Work", exact: true }).press("Enter");
  await expect(
    page.getByRole("heading", { name: "Work", exact: true }),
  ).toBeFocused();
}
async function openPin(page: Page) {
  await work(page);
  await page.getByRole("button", { name: title, exact: true }).press("Enter");
}
async function openTaskRequestsFromWork(page: Page) {
  await work(page);
  await page
    .getByRole("button", { name: "Task Requests", exact: true })
    .press("Enter");
  const grid = page.getByTestId(gridShellTestId(taskRequestsViewSchemaId));
  await expect(grid).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Close Work", exact: true }),
  ).toHaveCount(0);
  // A mounted destination can still have a pending focus handoff.
  await expect
    .poll(async () =>
      grid.evaluate((element) => element.contains(document.activeElement)),
    )
    .toBe(true);
}
async function returnToOrigin(page: Page, inspect = false) {
  // Compact bands fold Return into the View options group.
  const { control: returnButton } = await revealViewBarControl(
    page,
    page.getByRole("button", { name: "Return", exact: true }),
    "View options",
  );
  if (inspect) {
    await page
      .getByRole("button", { name: "Return options", exact: true })
      .click();
    await page
      .getByRole("menuitem", { name: "Return and inspect", exact: true })
      .press("Enter");
  } else await returnButton.press("Enter");
}
async function navigationCell(page: Page, recordId: string, field = dateField) {
  await expect(
    page.getByRole("button", { name: "Close Work", exact: true }),
  ).toHaveCount(0);
  await expect(cell(page, recordId, field)).toBeFocused();
  await expect(cell(page, recordId, field)).toHaveAttribute(
    "aria-selected",
    "true",
  );
  await expect(page.locator('[data-grid-editing="true"]')).toHaveCount(0);
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  expect(
    await cell(page, recordId, field).evaluate(
      (element) => element.closest("[inert]") === null,
    ),
  ).toBe(true);
}
function observeWrites(page: Page) {
  const writes: string[] = [];
  page.on("request", (request) => {
    if (
      ["POST", "PATCH", "PUT", "DELETE"].includes(request.method()) &&
      /\/(?:rows|records)(?:\/|$)/.test(new URL(request.url()).pathname)
    )
      writes.push(request.url());
  });
  return writes;
}

async function exerciseHandoff(
  page: Page,
  viewport: { width: number; height: number },
) {
  const { incidentId, recordId } = await seed(page);
  await viewportSettlesAt(page, viewport);
  await enter(page, incidentId);
  await pin(page, recordId);
  const writes = observeWrites(page);
  await surface(page, notesViewSchemaId);
  await openPin(page);
  await navigationCell(page, recordId);
  await openPin(page);
  await navigationCell(page, recordId);
  // Arrow navigation proves the committed cell is usable, not merely selected.
  await page.keyboard.press("ArrowRight");
  await expect(cell(page, recordId)).not.toBeFocused();
  await ensureTimelineGridTargetVisible(
    page,
    rowCellTestId(recordId, activityField),
  );
  await activateCommittedGridCell(cell(page, recordId, activityField));
  await work(page);
  await page.keyboard.press("Escape");
  await expect(
    page.getByRole("button", { name: "Close Work", exact: true }),
  ).toHaveCount(0);
  await openTaskRequestsFromWork(page);
  await work(page);
  await returnToOrigin(page);
  await navigationCell(page, recordId, activityField);
  await openTaskRequestsFromWork(page);
  await work(page);
  await returnToOrigin(page, true);
  await expect(
    page.getByRole("button", { name: "Close Work", exact: true }),
  ).toHaveCount(0);
  await expect(page.getByTestId(timelineInspectorTestId())).toBeVisible();
  await expect(page.getByTestId(timelineInspectorTestId())).toContainText(
    title,
  );
  await expect
    .poll(async () =>
      page
        .getByTestId(timelineInspectorTestId())
        .evaluate((element) => element.contains(document.activeElement)),
    )
    .toBe(true);
  await expect(page.locator('[data-grid-editing="true"]')).toHaveCount(0);
  expect(writes).toEqual([]);
}

test("Work and Return hand off usable destinations at 1440 pixels.", async ({
  page,
}) => {
  await exerciseHandoff(page, { width: 1440, height: 900 });
});
test("Work and Return hand off usable destinations at 1024 pixels.", async ({
  page,
}) => {
  await exerciseHandoff(page, { width: 1024, height: 768 });
});
test("Work and Return hand off usable destinations at 768 pixels.", async ({
  page,
}) => {
  await exerciseHandoff(page, { width: 768, height: 768 });
});

test("An inspector pivot shows only the records related to the selected host and Return restores it.", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("PIVOT"),
    "Inspector pivot",
  );
  const hosts = [];
  for (const name of ["WS-PIVOT-01", "WS-PIVOT-02"])
    hosts.push(
      await createViewRow(page, incidentId, hostsViewSchemaId, {
        client_txn_id: uniqueTxn("pivot-host"),
        "host.display_name": name,
      }),
    );
  const [related, other] = hosts;
  if (!related || !other) throw new Error("Missing pivot hosts");
  const assessments = [];
  for (const [subject, rationale] of [
    [related, "Related assessment"],
    [other, "Unrelated assessment"],
  ] as const)
    assessments.push(
      await createViewRow(page, incidentId, assessmentsViewSchemaId, {
        client_txn_id: uniqueTxn("pivot-assessment"),
        "assessment.subject_ref": subject.record_id,
        "assessment.subject_type": "host",
        "assessment.assessment_state": "unknown",
        "assessment.rationale": rationale,
      }),
    );
  const [linked, unlinked] = assessments;
  if (!linked || !unlinked) throw new Error("Missing pivot assessments");
  const assessmentField = requireViewContract(assessmentsViewSchemaId)
    .defaultVisibleFields[0];
  const hostField =
    requireViewContract(hostsViewSchemaId).defaultVisibleFields[0];
  if (!assessmentField || !hostField) throw new Error("Missing visible field");

  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${hostsViewSchemaId}`,
  );
  await expect(
    page.getByTestId(gridShellTestId(hostsViewSchemaId)),
  ).toBeVisible();
  await openGenericInspectorForRecord(
    page,
    hostsViewSchemaId,
    related.record_id,
  );
  const writes = observeWrites(page);

  // The pivot is a declared Workflow command in the Show related group. It is
  // enabled for a selected host and reads nothing until it is activated.
  const pivot = page.getByTestId(
    workbookInspectorFeatureActionTestId(
      hostsViewSchemaId,
      "surface_pivot.assessments",
    ),
  );
  await expect(pivot).toBeEnabled();
  await expect(
    page
      .locator('[data-inspector-workflow-group="show_related"]')
      .getByTestId(
        workbookInspectorFeatureActionTestId(
          hostsViewSchemaId,
          "surface_pivot.assessments",
        ),
      ),
  ).toHaveCount(1);
  await pivot.click();

  // The target surface opens under exactly the seeded filter: the related
  // assessment is listed, the other host's assessment is not.
  await expect(
    page.getByTestId(gridShellTestId(assessmentsViewSchemaId)),
  ).toBeVisible();
  await expect(
    page.getByTestId(rowCellTestId(linked.record_id, assessmentField)),
  ).toBeVisible();
  await expect(
    page.getByTestId(rowCellTestId(unlinked.record_id, assessmentField)),
  ).toHaveCount(0);
  // The filter names its subject and is an ordinary working filter.
  await expect(
    page.getByRole("button", {
      name: "Filter 1, Related to WS-PIVOT-01",
      exact: true,
    }),
  ).toBeVisible();

  // One Return origin: Return restores the host surface and its record.
  await returnToOrigin(page);
  await expect(
    page.getByTestId(gridShellTestId(hostsViewSchemaId)),
  ).toBeVisible();
  await expect(cell(page, related.record_id, hostField)).toBeFocused();
  // The pivot pushed exactly one origin, and Return consumed it.
  await expect(
    page.getByRole("button", { name: "Return", exact: true }),
  ).toBeDisabled();
  expect(writes).toEqual([]);
});

async function seedAssessedHost(page: Page, name: string) {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("CONNECT"),
    "Inspector connections",
  );
  const host = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("connect-host"),
    "host.display_name": name,
  });
  const assessment = await createViewRow(
    page,
    incidentId,
    assessmentsViewSchemaId,
    {
      client_txn_id: uniqueTxn("connect-assessment"),
      "assessment.subject_ref": host.record_id,
      "assessment.subject_type": "host",
      "assessment.assessment_state": "unknown",
      "assessment.rationale": "Connected assessment",
    },
  );
  return { incidentId, host, assessment };
}

const inspectorOf = (page: Page, recordId: string) =>
  page.locator(
    `aside[data-inspector-state="ready"][data-record-id="${recordId}"]`,
  );

test("A related record opens on its own surface from an inspector reference and Return restores the inspected record.", async ({
  page,
}) => {
  const { incidentId, host, assessment } = await seedAssessedHost(
    page,
    "WS-OPEN-01",
  );
  const assessmentField = requireViewContract(assessmentsViewSchemaId)
    .defaultVisibleFields[0];
  const hostField =
    requireViewContract(hostsViewSchemaId).defaultVisibleFields[0];
  if (!assessmentField || !hostField) throw new Error("Missing visible field");
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${assessmentsViewSchemaId}`,
  );
  await expect(
    page.getByTestId(gridShellTestId(assessmentsViewSchemaId)),
  ).toBeVisible();
  await openGenericInspectorForRecord(
    page,
    assessmentsViewSchemaId,
    assessment.record_id,
  );
  const writes = observeWrites(page);
  const locates: string[] = [];
  page.on("request", (request) => {
    if (new URL(request.url()).pathname.endsWith("/locate"))
      locates.push(request.url());
  });

  // The subject reference supplies its own surface: one Open control names
  // it, no surface chooser appears, and nothing is read before activation.
  const inspector = inspectorOf(page, assessment.record_id);
  const open = inspector.getByRole("button", {
    name: "Open WS-OPEN-01 in Hosts",
    exact: true,
  });
  await expect(open).toHaveCount(1);
  await expect(inspector.locator("select")).toHaveCount(0);
  expect(locates).toEqual([]);
  await open.click();
  await expect(
    page.getByTestId(gridShellTestId(hostsViewSchemaId)),
  ).toBeVisible();
  await expect(cell(page, host.record_id, hostField)).toBeFocused();

  // One Return origin: Return restores the assessment that was inspected.
  await returnToOrigin(page);
  await expect(
    page.getByTestId(gridShellTestId(assessmentsViewSchemaId)),
  ).toBeVisible();
  await expect(cell(page, assessment.record_id, assessmentField)).toBeFocused();
  await expect(
    page.getByRole("button", { name: "Return", exact: true }),
  ).toBeDisabled();

  // Open and inspect adds the Record destination for the related record.
  await openGenericInspectorForRecord(
    page,
    assessmentsViewSchemaId,
    assessment.record_id,
  );
  await inspectorOf(page, assessment.record_id)
    .getByRole("button", {
      name: "Open and inspect WS-OPEN-01 in Hosts",
      exact: true,
    })
    .click();
  await expect(inspectorOf(page, host.record_id)).toBeVisible();
  await expect(inspectorOf(page, host.record_id)).toContainText("WS-OPEN-01");
  expect(writes).toEqual([]);
});

test("A pivot from the inspector overlay closes it, is announced once, and states its scope.", async ({
  page,
}) => {
  const { incidentId, host, assessment } = await seedAssessedHost(
    page,
    "WS-OVERLAY-01",
  );
  const assessmentField = requireViewContract(assessmentsViewSchemaId)
    .defaultVisibleFields[0];
  if (!assessmentField) throw new Error("Missing visible field");
  await viewportSettlesAt(page, { width: 1024, height: 768 });
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${hostsViewSchemaId}`,
  );
  await expect(
    page.getByTestId(gridShellTestId(hostsViewSchemaId)),
  ).toBeVisible();
  await openGenericInspectorForRecord(page, hostsViewSchemaId, host.record_id);
  const frame = (viewSchemaId: string) =>
    page.locator(
      `[data-inspector-layout][data-workbook-view-schema-id="${viewSchemaId}"]`,
    );
  // At this width Record is an overlay over the grid, not an adjacent dock.
  await expect(frame(hostsViewSchemaId)).toHaveAttribute(
    "data-inspector-layout",
    /overlay$/,
  );
  await page
    .getByTestId(
      workbookInspectorFeatureActionTestId(
        hostsViewSchemaId,
        "surface_pivot.assessments",
      ),
    )
    .click();

  // The overlay closed before the destination took over, and focus is on
  // the destination's first eligible target.
  await expect(
    page.getByTestId(gridShellTestId(assessmentsViewSchemaId)),
  ).toBeVisible();
  await expect(frame(assessmentsViewSchemaId)).toHaveAttribute(
    "data-inspector-layout",
    "closed",
  );
  await expect(inspectorOf(page, host.record_id)).toHaveCount(0);
  await expect(
    page.getByTestId(rowCellTestId(assessment.record_id, assessmentField)),
  ).toBeVisible();
  await expect
    .poll(() =>
      page.evaluate(
        (shell) =>
          !!document.activeElement &&
          document.activeElement !== document.body &&
          !!document
            .querySelector(`[data-testid="${shell}"]`)
            ?.contains(document.activeElement),
        gridShellTestId(assessmentsViewSchemaId),
      ),
    )
    .toBe(true);

  // One polite announcement names the destination and the applied filter.
  const title = requireViewContract(assessmentsViewSchemaId).title;
  await expect(
    page.getByRole("status", { name: "Navigation updates", exact: true }),
  ).toHaveText(`${title} opened. Filter: Related to WS-OVERLAY-01.`);

  // The filter states that it lists related records, not one relationship.
  await page
    .getByRole("button", { name: /^Filters, 1 active filters/ })
    .click();
  await expect(page.locator("[data-query-entry-scope-note]")).toHaveText(
    "Shows related records, not a complete inventory of one relationship.",
  );
});

test("Inspector connections keep their group order and reachable controls at 320 pixels and with text spacing.", async ({
  page,
}) => {
  const { incidentId, host, assessment } = await seedAssessedHost(
    page,
    "WS-NARROW-01",
  );
  const narrow = { width: 320, height: 720 };
  const groupOrder = [
    "change_state",
    "create_related",
    "show_related",
    "open_in",
  ];
  // Every control sits inside the viewport: nothing is clipped or pushed off.
  // Callers pass controls whose groups have already rendered.
  const expectWithinViewport = async (controls: Locator) => {
    await expect(controls.first()).toBeVisible();
    for (const control of await controls.all()) {
      await control.scrollIntoViewIfNeeded();
      await expect(control).toBeVisible();
      const box = await control.boundingBox();
      if (!box) throw new Error("Control has no layout box");
      expect(box.x).toBeGreaterThanOrEqual(0);
      expect(box.x + box.width).toBeLessThanOrEqual(narrow.width + 0.5);
    }
  };
  const textSpacing = `
    aside[data-inspector-state] * {
      letter-spacing: 0.12em !important;
      line-height: 1.5 !important;
      word-spacing: 0.16em !important;
    }
    aside[data-inspector-state] p { margin-block-end: 2em !important; }
  `;

  // Workflow groups of a host: declared order, each named by its heading.
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${hostsViewSchemaId}`,
  );
  await expect(
    page.getByTestId(gridShellTestId(hostsViewSchemaId)),
  ).toBeVisible();
  await openGenericInspectorForRecord(page, hostsViewSchemaId, host.record_id);
  await viewportSettlesAt(page, narrow);
  const hostInspector = inspectorOf(page, host.record_id);
  await expect(hostInspector).toBeVisible();
  const groups = hostInspector.locator("[data-inspector-workflow-group]");
  const checkGroups = async () => {
    const keys = await groups.evaluateAll((elements) =>
      elements.map((element) =>
        element.getAttribute("data-inspector-workflow-group"),
      ),
    );
    expect(keys.length).toBeGreaterThanOrEqual(2);
    expect(keys).toEqual(groupOrder.filter((key) => keys.includes(key)));
    // Two or more groups: each carries its heading.
    await expect(groups.locator("h4")).toHaveCount(keys.length);
    await expectWithinViewport(groups.getByRole("button"));
  };
  await checkGroups();
  const spacing = await page.addStyleTag({ content: textSpacing });
  await checkGroups();
  await spacing.evaluate((element) => element.parentNode?.removeChild(element));

  // The Open controls of a related record, on an assessment.
  await viewportSettlesAt(page, { width: 1280, height: 720 });
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${assessmentsViewSchemaId}`,
  );
  await expect(
    page.getByTestId(gridShellTestId(assessmentsViewSchemaId)),
  ).toBeVisible();
  await openGenericInspectorForRecord(
    page,
    assessmentsViewSchemaId,
    assessment.record_id,
  );
  await viewportSettlesAt(page, narrow);
  const assessmentInspector = inspectorOf(page, assessment.record_id);
  await expect(assessmentInspector).toBeVisible();
  const openControls = assessmentInspector.getByRole("button", {
    name: /^Open (and inspect )?WS-NARROW-01 in Hosts$/,
  });
  await expect(openControls).toHaveCount(2);
  await expectWithinViewport(openControls);
  await page.addStyleTag({ content: textSpacing });
  await expectWithinViewport(openControls);
});

test("Record handoff falls back through hidden fields to the root and retains unsubmitted work.", async ({
  page,
}) => {
  const { incidentId, recordId } = await seed(page);
  const evidence = await createViewRow(page, incidentId, evidenceViewSchemaId, {
    client_txn_id: uniqueTxn("handoff-retained"),
    "evidence.title": "Retained invalid authoring",
  });
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await enter(page, incidentId);
  await pin(page, recordId);
  const writes = observeWrites(page);
  await page
    .getByTestId(workbookColumnsMenuTriggerTestId(timelineViewSchemaId))
    .click();
  const columns = page.getByTestId(
    workbookColumnsMenuTestId(timelineViewSchemaId),
  );
  const checked = columns.getByRole("checkbox", { checked: true });
  // The open panel renders every column's checkbox at once, and unchecking a
  // hidden column does nothing.
  const hideEveryColumn = async () => {
    await expect(columns).toBeVisible();
    for (const visibility of await columns.getByRole("checkbox").all())
      await visibility.uncheck();
    await expect(checked).toHaveCount(0);
  };
  // Leave activity as the only eligible data column; a pin has no field hint.
  await hideEveryColumn();
  await columns
    .getByRole("checkbox", { name: "Activity Synopsis", exact: true })
    .check();
  await page.keyboard.press("Escape");
  await viewportSettlesAt(page, { width: 1024, height: 768 });
  await surface(page, notesViewSchemaId);
  const note = page.getByTestId(genericCreateFieldTestId("note.title"));
  await note.fill("Unsubmitted note survives navigation");
  await openPin(page);
  await navigationCell(page, recordId, activityField);
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await page
    .getByTestId(workbookColumnsMenuTriggerTestId(timelineViewSchemaId))
    .click();
  await hideEveryColumn();
  await page.keyboard.press("Escape");
  await viewportSettlesAt(page, { width: 1024, height: 768 });
  await surface(page, notesViewSchemaId);
  await expect(note).toHaveValue("Unsubmitted note survives navigation");
  await openPin(page);
  await expect(
    page.getByRole("button", { name: "Close Work", exact: true }),
  ).toHaveCount(0);
  const root = page
    .getByTestId(gridShellTestId(timelineViewSchemaId))
    .locator(gridScrollportSelector());
  await expect(root).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(root).not.toBeFocused();
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await surface(page, evidenceViewSchemaId);
  const field = "evidence.requested_at";
  const activate = async () => {
    await scrollGridCellIntoView({
      page,
      surface: evidenceViewSchemaId,
      recordId: evidence.record_id,
      cellKey: field,
    });
    await page.getByTestId(rowCellTestId(evidence.record_id, field)).click();
  };
  await activate();
  const editor = page.getByTestId(
    workbookGridEditorTestId(evidence.record_id, field),
  );
  await editor.fill(" 2026-02-30T12:00:00 ");
  await editor.press("Enter");
  await expect(editor).toBeFocused();
  await openPin(page);
  await expect(root).toBeFocused();
  await work(page);
  await returnToOrigin(page);
  await expect(editor).toHaveCount(0);
  await expect(cell(page, evidence.record_id, field)).toBeFocused();
  await activate();
  await expect(editor).toHaveValue(" 2026-02-30T12:00:00 ");
  expect(writes).toEqual([]);
});

test("Delayed record reads preserve Work and cannot supersede newer interaction.", async ({
  page,
}) => {
  const { incidentId, recordId } = await seed(page);
  await viewportSettlesAt(page, { width: 1024, height: 768 });
  await enter(page, incidentId);
  await pin(page, recordId);
  await surface(page, notesViewSchemaId);
  const writes = observeWrites(page);
  const locatePath = `**/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/locate`;
  await installOwnedRoute(page, locatePath, (route) => route.abort("failed"));
  await openPin(page);
  await page
    .getByRole("button", { name: "Navigation", exact: true })
    .press("Enter");
  await expect(
    page.getByRole("dialog", { name: "Navigation details" }),
  ).toBeFocused();
  await expect(
    page.getByRole("button", { name: "Retry navigation", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Close Work", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByTestId(gridShellTestId(notesViewSchemaId)),
  ).toBeVisible();
  await removeOwnedRoute(page, locatePath);
  const held = await holdBrowserRequest(page, {
    method: "POST",
    path: `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/locate`,
  });
  {
    await page
      .getByRole("button", { name: "Retry navigation", exact: true })
      .press("Enter");
    await held.waitForHit;
    await expect(
      page.getByRole("button", { name: "Close Work", exact: true }),
    ).toBeVisible();
    await expect(
      page.getByTestId(gridShellTestId(notesViewSchemaId)),
    ).toBeVisible();
    const settled = new Promise<void>((resolve) => {
      const onSettled = (request: Request) => {
        if (!request.url().endsWith(`/views/${timelineViewSchemaId}/locate`))
          return;
        page.off("requestfinished", onSettled);
        page.off("requestfailed", onSettled);
        resolve();
      };
      page.on("requestfinished", onSettled);
      page.on("requestfailed", onSettled);
    });
    await page
      .getByRole("button", { name: "Task Requests", exact: true })
      .press("Enter");
    await expect(
      page.getByTestId(gridShellTestId(taskRequestsViewSchemaId)),
    ).toBeVisible();
    held.release();
    await settled;
    await expect(
      page.getByTestId(gridShellTestId(taskRequestsViewSchemaId)),
    ).toBeVisible();
    await expect
      .poll(async () =>
        page
          .getByTestId(gridShellTestId(taskRequestsViewSchemaId))
          .evaluate((element) => element.contains(document.activeElement)),
      )
      .toBe(true);
    await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
    await work(page);
    await returnToOrigin(page);
    await expect(
      page
        .getByTestId(gridShellTestId(notesViewSchemaId))
        .locator(gridScrollportSelector()),
    ).toBeFocused();
    await expect(
      page.getByTestId(genericCreateFieldTestId("note.title")),
    ).not.toBeFocused();
    expect(writes).toEqual([]);

    await held.dispose();
  }
});

test("Viewer record handoff selects a committed cell without enabling writes.", async ({
  page,
}) => {
  const { incidentId, recordId } = await seed(page);
  const viewer = await createIncidentMemberUser(page, incidentId, {
    display_name: "Handoff Viewer",
    email: uniqueEmail("handoff-viewer"),
    initial_password: "HandoffViewer1!",
    role: "viewer",
    is_deployment_admin: false,
    mfa_required: false,
  });
  await loginLocalSession(page, viewer.email, viewer.initial_password);
  await viewportSettlesAt(page, { width: 768, height: 768 });
  await enter(page, incidentId);
  await pin(page, recordId);
  const writes = observeWrites(page);
  await surface(page, notesViewSchemaId);
  await openPin(page);
  await navigationCell(page, recordId);
  await page.keyboard.press("Enter");
  await expect(page.locator('[data-grid-editing="true"]')).toHaveCount(0);
  await expect(page.getByTestId(draftCellTestId(dateField))).toHaveCount(0);
  expect(writes).toEqual([]);
});

const pinProse =
  "A collection script launched from a temporary directory; the parent process and command line were retained for review.";
const pinToken = `WorkPin${"0123456789abcdef".repeat(12)}`;
const workItem = (page: Page, id: string) =>
  page
    .getByRole("listitem")
    .filter({ has: page.getByText(id, { exact: true }) });
const removePin = (page: Page, id: string) =>
  workItem(page, id).getByRole("button", { name: /^Remove / });

async function expectRevealedControl(page: Page, control: Locator) {
  await expect(control).toBeFocused();
  const bounds = await page
    .getByRole("region", { name: "Work", exact: true })
    .boundingBox();
  const button = await control.boundingBox();
  if (!bounds || !button) throw new Error("Work focus geometry unavailable");
  const ring = await control.evaluate((node) => {
    const style = getComputedStyle(node);
    return {
      width: Number.parseFloat(style.outlineWidth),
      offset: Number.parseFloat(style.outlineOffset),
      style: style.outlineStyle,
      scale: (node as HTMLElement).offsetHeight
        ? node.getBoundingClientRect().height /
          (node as HTMLElement).offsetHeight
        : 1,
    };
  });
  expect(ring.width).toBeGreaterThan(0);
  expect(ring.style).not.toBe("none");
  const margin = (ring.width + ring.offset) * ring.scale;
  expect(button.x - margin).toBeGreaterThanOrEqual(bounds.x);
  expect(button.y - margin).toBeGreaterThanOrEqual(bounds.y);
  expect(button.x + button.width + margin).toBeLessThanOrEqual(
    bounds.x + bounds.width,
  );
  expect(button.y + button.height + margin).toBeLessThanOrEqual(
    bounds.y + bounds.height,
  );
}

async function exercisePinRemoval(
  page: Page,
  viewport: { width: number; height: number },
) {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("PINS"),
    "Work pin readability",
  );
  const ids: string[] = [];
  for (let index = 0; index < 20; index++) {
    const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
      client_txn_id: uniqueTxn("work-pin"),
      [activityField]:
        index < 2
          ? pinProse
          : index === 2
            ? pinToken
            : `Pinned record ${index}`,
    });
    ids.push(row.record_id);
  }
  const idAt = (index: number) => {
    const id = ids[index];
    if (!id) throw new Error(`Missing fixture pin ${index}`);
    return id;
  };
  await viewportSettlesAt(page, viewport);
  await enter(page, incidentId);
  for (const id of ids) await pin(page, id);
  // Duplicate admission at capacity must preserve the original insertion position.
  await pin(page, idAt(0));
  await surface(page, notesViewSchemaId);
  const draft = page.getByTestId(genericCreateFieldTestId("note.title"));
  await draft.fill("Retained while managing Work pins");
  const writes = observeWrites(page);
  const reads: string[] = [];
  const observe = (request: Request) => {
    if (
      new URL(request.url()).pathname.startsWith(
        `/api/v1/incidents/${incidentId}/`,
      )
    )
      reads.push(request.url());
  };
  page.on("request", observe);
  await work(page);
  const dock = page.getByRole("region", { name: "Work", exact: true });
  await expect(dock).toContainText("Session only · 20/20 pins");
  await dock
    .getByRole("button", { name: "Pin view", exact: true })
    .press("Enter");
  await expect(dock.getByRole("status")).toHaveText(
    "Working set is full; remove a pin first.",
  );

  const grid = page
    .getByTestId(gridShellTestId(notesViewSchemaId))
    .locator(gridScrollportSelector());
  const stableGeometry = async () => ({
    grid: await grid.evaluate((node) => ({
      x: node.scrollLeft,
      y: node.scrollTop,
    })),
    page: await page.evaluate(() => ({
      x: window.scrollX,
      y: window.scrollY,
      width: document.documentElement.scrollWidth,
      height: document.documentElement.scrollHeight,
    })),
    selected: await grid
      .getByRole("gridcell", { selected: true })
      .evaluateAll((nodes) =>
        nodes.map(
          (node) => node.getAttribute("data-testid") ?? node.textContent,
        ),
      ),
    footer: await page
      .getByRole("region", { name: "Status strip", exact: true })
      .boundingBox(),
  });
  const before = await stableGeometry();
  for (const id of ids.slice(0, 3)) {
    const item = workItem(page, id);
    await item.getByLabel(/^Identity for /).press("Enter");
    await expect(item.getByText(id, { exact: true })).toBeVisible();
    await expect(
      item.getByText("Timeline · Record", { exact: true }),
    ).toBeVisible();
    const open = item.getByRole("button", {
      name: id === idAt(2) ? pinToken : pinProse,
      exact: true,
    });
    const text = await open.evaluate((node) => ({
      width: node.clientWidth,
      scrollWidth: node.scrollWidth,
      height: node.clientHeight,
      scrollHeight: node.scrollHeight,
      whiteSpace: getComputedStyle(node).whiteSpace,
    }));
    expect(text.scrollWidth).toBeLessThanOrEqual(text.width + 1);
    expect(text.scrollHeight).toBeLessThanOrEqual(text.height + 1);
    expect(text.whiteSpace).toBe("normal");
  }
  const orderedIds = async () =>
    dock.getByRole("listitem").evaluateAll((items) =>
      items.map((item) => {
        const terms = Array.from(item.querySelectorAll("dt"));
        return terms.find((term) => term.textContent === "Record ID")
          ?.nextElementSibling?.textContent;
      }),
    );
  expect(await orderedIds()).toEqual(ids);

  // Remove a middle item at the bottom of the scrollport, then its last item.
  await removePin(page, idAt(18)).press("Enter");
  await expectRevealedControl(page, removePin(page, idAt(19)));
  await page.keyboard.press("Escape");
  await expect(
    page.getByRole("button", { name: "Work", exact: true }),
  ).toBeFocused();
  await expect(draft).toHaveValue("Retained while managing Work pins");
  await work(page);
  await removePin(page, idAt(19)).press("Enter");
  await expectRevealedControl(page, removePin(page, idAt(17)));

  // A pointer removal recovers visible focus too; equal labels retain exact identity.
  await removePin(page, idAt(0)).click();
  await expectRevealedControl(page, removePin(page, idAt(1)));
  expect(await orderedIds()).toEqual(ids.slice(1, 18));
  expect(await stableGeometry()).toEqual(before);
  await expect(page.locator('[data-grid-editing="true"]')).toHaveCount(0);
  expect(reads).toEqual([]);
  page.off("request", observe);

  // Open the surviving equal-label record through the unchanged navigation owner.
  await workItem(page, idAt(1))
    .getByRole("button", { name: pinProse, exact: true })
    .press("Enter");
  await navigationCell(page, idAt(1));
  await returnToOrigin(page);
  await expect(draft).toHaveValue("Retained while managing Work pins");
  await work(page);

  if (viewport.width === 768) {
    await page.evaluate(() => {
      document.documentElement.style.zoom = "125%";
    });
    const token = workItem(page, idAt(2)).getByRole("button", {
      name: pinToken,
      exact: true,
    });
    await token.focus();
    expect(
      await token.evaluate((node) => node.scrollWidth <= node.clientWidth + 1),
    ).toBe(true);
  }
  for (const id of ids.slice(1, 18)) {
    await removePin(page, id).press("Enter");
    const next = idAt(ids.indexOf(id) + 1);
    await expectRevealedControl(
      page,
      id === idAt(17)
        ? dock.getByRole("button", { name: "Pin view", exact: true })
        : removePin(page, next),
    );
  }
  await expect(dock).toContainText("Session only · 0/20 pins");
  await expect(dock).toContainText("No pins yet.");
  await page.keyboard.press("Escape");
  await expect(
    page.getByRole("button", { name: "Work", exact: true }),
  ).toBeFocused();
  await expect(draft).toHaveValue("Retained while managing Work pins");
  expect(writes).toEqual([]);
}

test("Work pins remain readable identifiable and keyboard continuous at 1440 pixels.", async ({
  page,
}) => {
  await exercisePinRemoval(page, { width: 1440, height: 900 });
});
test("Work pins remain readable identifiable and keyboard continuous at 1024 pixels.", async ({
  page,
}) => {
  await exercisePinRemoval(page, { width: 1024, height: 768 });
});
test("Work pins remain readable identifiable and keyboard continuous at 768 pixels and zoom.", async ({
  page,
}) => {
  await exercisePinRemoval(page, { width: 768, height: 640 });
});
test("Viewer Work pins disclose identity remove locally and close with Escape.", async ({
  page,
}) => {
  const { incidentId, recordId } = await seed(page);
  const viewer = await createIncidentMemberUser(page, incidentId, {
    display_name: "Pin Viewer",
    email: uniqueEmail("pin-viewer"),
    initial_password: "WorkPinViewer1!",
    role: "viewer",
    is_deployment_admin: false,
    mfa_required: false,
  });
  await loginLocalSession(page, viewer.email, viewer.initial_password);
  await viewportSettlesAt(page, { width: 768, height: 640 });
  await enter(page, incidentId);
  await pin(page, recordId);
  const writes = observeWrites(page);
  await work(page);
  await workItem(page, recordId)
    .getByLabel(`Identity for ${title}`)
    .press("Enter");
  await expect(
    workItem(page, recordId).getByText(recordId, { exact: true }),
  ).toBeVisible();
  await removePin(page, recordId).press("Enter");
  await expectRevealedControl(
    page,
    page.getByRole("button", { name: "Pin view", exact: true }),
  );
  await page.keyboard.press("Escape");
  await expect(
    page.getByRole("button", { name: "Work", exact: true }),
  ).toBeFocused();
  await expect(page.getByTestId(draftCellTestId(dateField))).toHaveCount(0);
  expect(writes).toEqual([]);
});

for (const [band, viewport] of [
  ["base", { height: 900, width: 1440 }],
  ["compact", { height: 720, width: 900 }],
] as const)
  test(`Return options is a menu in the ${band} band with its keys, a press outside and Return and inspect`, async ({
    page,
  }) => {
    const { incidentId, recordId } = await seed(page);
    await viewportSettlesAt(page, viewport);
    await enter(page, incidentId);
    const options = page.getByRole("button", {
      exact: true,
      name: "Return options",
    });
    const menu = page.getByRole("menu", {
      exact: true,
      name: "Return options",
    });
    const inspect = menu.getByRole("menuitem", {
      exact: true,
      name: "Return and inspect",
    });
    // Below the base band the control is in the View options group.
    const reveal = () => revealViewBarControl(page, options, "View options");
    const expectClosedBy = async (key: string) => {
      await page.keyboard.press(key);
      await expect(menu).toHaveCount(0);
      await expect(options).toBeFocused();
      await expect(options).toHaveAttribute("aria-expanded", "false");
    };

    // Without a trail the one item is listed and cannot act. The menu still
    // has its keys.
    await reveal();
    await expect(options).toHaveAttribute("aria-haspopup", "menu");
    await options.press("Enter");
    await expect(options).toHaveAttribute("aria-expanded", "true");
    await expect(inspect).toBeDisabled();
    await expectClosedBy("Escape");

    await activateCommittedGridCell(cell(page, recordId));
    await openTaskRequestsFromWork(page);
    await reveal();
    for (const key of ["Enter", "ArrowDown"]) {
      await options.press(key);
      await expect(inspect).toBeFocused();
      const [item, size] = [await inspect.boundingBox(), page.viewportSize()];
      if (item === null || size === null)
        throw new Error("The item has no box");
      expect(item.x).toBeGreaterThanOrEqual(0);
      expect(item.x + item.width).toBeLessThanOrEqual(size.width);
      expect(item.y + item.height).toBeLessThanOrEqual(size.height);
      await expectClosedBy("Escape");
    }

    await options.click();
    await expect(inspect).toBeFocused();
    await page.getByTestId(gridShellTestId(taskRequestsViewSchemaId)).click();
    await expect(menu).toHaveCount(0);

    await reveal();
    await options.click();
    await inspect.press("Enter");
    await expect(menu).toHaveCount(0);
    const inspector = page.getByTestId(timelineInspectorTestId());
    await expect(inspector).toBeVisible();
    await expect(inspector).toContainText(title);
  });
