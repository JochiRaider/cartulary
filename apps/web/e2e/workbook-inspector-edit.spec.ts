// biome-ignore lint/correctness/noUndeclaredDependencies: the workspace root pins the browser accessibility engine used by the Make-owned harness.
import AxeBuilder from "@axe-core/playwright";
import {
  scrollGridCellIntoView,
  scrollGridTargetIntoView,
} from "@cartulary/test-utils/grid";
import {
  cartularyDesignPresentation,
  dataTestIdSelector,
  entityInspectorTestId,
  genericEditSubmitTestId,
  genericEditValueTestId,
  gridScrollportSelector,
  gridShellTestId,
  rowCellTestId,
  saveStateTestId,
  timelineInspectorTestId,
  timelineScalarEditorTestId,
  workbookFocusAnchorTestId,
  workbookInspectorCloseButtonTestId,
  workbookInspectorPanelTestId,
  workbookInspectorToggleTestId,
} from "@cartulary/ui-contracts";
import {
  evidenceViewSchemaId,
  hostsViewSchemaId,
  type InspectorPanelId,
  indicatorsViewSchemaId,
  lessonViewSchemaId,
  notesViewSchemaId,
  partiesViewSchemaId,
  requireViewContract,
  taskRequestsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Locator, Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { csrfHeaders } from "./support/auth/browserSession";
import { collectionItems } from "./support/entities/mentions";
import { createUploadedEvidenceFixture } from "./support/evidence/fixtures";
import { createIncident } from "./support/incidents/fixtures";
import { createIncidentMemberUser } from "./support/incidents/memberships";
import { responseBarrier } from "./support/runtime/cleanup";
import { apiBase } from "./support/runtime/configuration";
import {
  uniqueEmail,
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { settledAlternative } from "./support/runtime/settledAlternative";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { createInspectorReadingFixture } from "./support/timeline/inspectorReadingFixture";
import { installIncidentSocketMonitor } from "./support/transport/incidentSocket";
import { publicHttpOperation } from "./support/transport/publicHttpOperationClient";
import { atJsonOrigin } from "./support/transport/publicJsonClient";
import {
  awaitResponseBarrier,
  fulfillOperationError,
  holdBrowserRequest,
  installOwnedRoute,
} from "./support/transport/requestInterception";
import {
  committedGridCell,
  expectCellWriteMarker,
  expectCellWriteSettled,
  recordCellText,
} from "./support/workbook/cellWriteState";
import { fetchRecordHistoryCount } from "./support/workbook/history";
import { switchOrdinarySheet } from "./support/workbook/ordinaryCreate";
import {
  createViewRow,
  patchRecord,
  queryViewRows,
} from "./support/workbook/query";
import { activateCandidateIdentities } from "./support/workbook/references";
import { showInspectorSection } from "./support/workbook/responsiveControls";
import {
  activateCommittedGridCell,
  openGenericInspectorForRecord,
  openTimelineInspector,
} from "./support/workbook/rowMutations";

async function fixture(
  page: Page,
  view: string = hostsViewSchemaId,
  beforeOpen: (incident: string) => void = () => {},
) {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("IER"),
    "Inspector editing recovery",
  );
  const field =
    view === hostsViewSchemaId ? "host.display_name" : "evidence.title";
  const first = await createViewRow(page, incident, view, {
    client_txn_id: uniqueTxn("inspector-a"),
    [field]: "Inspected A",
  });
  const second = await createViewRow(page, incident, view, {
    client_txn_id: uniqueTxn("inspector-b"),
    [field]: "Inspected B",
  });
  beforeOpen(incident);
  await page.goto(`/?incident_id=${incident}&view_schema_id=${view}`);
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
  await openGenericInspectorForRecord(page, view, first.record_id);
  return {
    incident,
    view,
    field,
    first,
    second,
    edit: () => editField(page, view, field),
  };
}
async function editField(page: Page, view: string, field: string) {
  await page.locator(`[data-inspector-edit-field="${field}"]`).click();
  return page.getByTestId(genericEditValueTestId(view));
}
/** Two Timeline records with the first one's Data Source open for editing. */
async function timelineSubmissionFixture(
  page: Page,
  beforeOpen: (incident: string) => void,
) {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("IERT"),
    "Inspector submission on Timeline",
  );
  const field = "timeline.data_source_text";
  const [first, second] = await Promise.all(
    ["A", "B"].map((name) =>
      createViewRow(page, incident, timelineViewSchemaId, {
        client_txn_id: uniqueTxn(`inspector-timeline-${name}`),
        "timeline.activity_synopsis_text": `Timeline record ${name}`,
        [field]: `Inspected ${name}`,
      }),
    ),
  );
  if (!first || !second) throw new Error("Timeline fixture rows are missing");
  beforeOpen(incident);
  await page.goto(
    `/?incident_id=${incident}&view_schema_id=${timelineViewSchemaId}`,
  );
  await openTimelineInspector(page, first.record_id);
  // The grid renders the columns in view; the Inspector covers part of it.
  await scrollGridCellIntoView({
    page,
    surface: timelineViewSchemaId,
    recordId: first.record_id,
    cellKey: field,
  });
  return {
    incident,
    view: timelineViewSchemaId,
    field,
    first,
    second,
    edit: async () => {
      await page
        .getByTestId(timelineInspectorTestId())
        .getByRole("button", { name: "Edit Data Source", exact: true })
        .click();
      return page.getByTestId(
        timelineScalarEditorTestId({
          fieldKey: field,
          recordId: first.record_id,
          surface: "inspector",
        }),
      );
    },
  };
}

async function expectReferenceDefinitionList(
  page: Page,
  view: string,
  panel: InspectorPanelId,
) {
  const result = await new AxeBuilder({ page })
    .include(dataTestIdSelector(workbookInspectorPanelTestId(view, panel)))
    .withRules(["definition-list"])
    .analyze();
  expect(result.violations).toEqual([]);
  expect(
    result.incomplete.filter((item) => item.id === "definition-list"),
  ).toEqual([]);
}

async function expectReachableReferenceAction(action: Locator) {
  await action.scrollIntoViewIfNeeded();
  await expect(action).toBeVisible();
  const geometry = await action.evaluate((element) => {
    const bounds = element.getBoundingClientRect();
    return {
      height: bounds.height,
      width: bounds.width,
      clippedText: element.scrollWidth > element.clientWidth + 1,
      clippedViewport:
        bounds.left < 0 ||
        bounds.right > window.innerWidth ||
        bounds.top < 0 ||
        bounds.bottom > window.innerHeight,
    };
  });
  expect(geometry.height).toBeGreaterThanOrEqual(28);
  expect(geometry.width).toBeGreaterThanOrEqual(28);
  expect(geometry.clippedText).toBe(false);
  expect(geometry.clippedViewport).toBe(false);
  return action;
}

async function placeInspectorActionNearBodyBottom(action: Locator) {
  await action.evaluate((element) => {
    const body = element.closest<HTMLElement>("[data-inspector-scroll-body]");
    if (!body) throw new Error("Missing inspector scroll body");
    const scale = body.getBoundingClientRect().height / body.offsetHeight;
    body.scrollTop +=
      (element.getBoundingClientRect().bottom -
        (body.getBoundingClientRect().bottom - 12)) /
      scale;
  });
}

async function outsideInspectorScroll(page: Page) {
  return page.evaluate((selector) => {
    const grid = document.querySelector<HTMLElement>(selector);
    return {
      documentX: window.scrollX,
      documentY: window.scrollY,
      gridTop: grid?.scrollTop ?? null,
      gridLeft: grid?.scrollLeft ?? null,
    };
  }, gridScrollportSelector());
}

async function inspectorFocusedControlGeometry(control: Locator) {
  return control.evaluate((element) => {
    if (!(element instanceof HTMLElement))
      throw new Error("Expected an HTML inspector control");
    const body = element.closest<HTMLElement>("[data-inspector-scroll-body]");
    const field = element.closest<HTMLElement>("[data-inspector-saved-field]");
    if (!body || !field)
      throw new Error("Missing inspector field or scroll body");
    const bodyBox = body.getBoundingClientRect();
    const scale = bodyBox.height / body.offsetHeight;
    const visual = window.visualViewport;
    const bounds = {
      left: Math.max(
        visual?.offsetLeft ?? 0,
        bodyBox.left + body.clientLeft * scale,
      ),
      top: Math.max(
        visual?.offsetTop ?? 0,
        bodyBox.top + body.clientTop * scale,
      ),
      right: Math.min(
        (visual?.offsetLeft ?? 0) + (visual?.width ?? window.innerWidth),
        bodyBox.left + (body.clientLeft + body.clientWidth) * scale,
      ),
      bottom: Math.min(
        (visual?.offsetTop ?? 0) + (visual?.height ?? window.innerHeight),
        bodyBox.top + (body.clientTop + body.clientHeight) * scale,
      ),
    };
    for (
      let ancestor = body.parentElement;
      ancestor;
      ancestor = ancestor.parentElement
    ) {
      const style = getComputedStyle(ancestor);
      const clipsX = ["auto", "scroll", "hidden", "clip"].includes(
        style.overflowX,
      );
      const clipsY = ["auto", "scroll", "hidden", "clip"].includes(
        style.overflowY,
      );
      if (clipsX || clipsY) {
        const clip = ancestor.getBoundingClientRect();
        if (clipsX) {
          bounds.left = Math.max(bounds.left, clip.left);
          bounds.right = Math.min(bounds.right, clip.right);
        }
        if (clipsY) {
          bounds.top = Math.max(bounds.top, clip.top);
          bounds.bottom = Math.min(bounds.bottom, clip.bottom);
        }
      }
    }
    const rect = element.getBoundingClientRect();
    const style = getComputedStyle(element);
    const targetScale =
      element.offsetWidth > 0 ? rect.width / element.offsetWidth : 1;
    const ring =
      ((Number.parseFloat(style.outlineWidth) || 0) +
        (Number.parseFloat(style.outlineOffset) || 0)) *
      targetScale;
    const fieldLabel = field.querySelector("dt")?.getBoundingClientRect();
    const savedValue = field
      .querySelector("[data-inspector-field-value]")
      ?.getBoundingClientRect();
    const contextTop = Math.min(
      fieldLabel?.top ?? rect.top,
      savedValue?.top ?? rect.top,
      rect.top,
    );
    const contextBottom = Math.max(
      fieldLabel?.bottom ?? rect.bottom,
      savedValue?.bottom ?? rect.bottom,
      rect.bottom,
    );
    return {
      focused: document.activeElement === element,
      fits: rect.height + ring * 2 <= bounds.bottom - bounds.top,
      contained:
        rect.top - ring >= bounds.top - 1 &&
        rect.bottom + ring <= bounds.bottom + 1 &&
        rect.left - ring >= bounds.left - 1 &&
        rect.right + ring <= bounds.right + 1,
      contextFits: contextBottom - contextTop <= bounds.bottom - bounds.top,
      contextContained:
        contextTop >= bounds.top - 1 && contextBottom <= bounds.bottom + 1,
    };
  });
}

test("a11y.inspector Timeline lower-edge Edit and retained Resume reveal the focused control", async ({
  page,
}) => {
  await viewportSettlesAt(page, { width: 1024, height: 720 });
  const incident = await createIncident(
    page,
    uniqueIncidentKey("IERV"),
    "Inspector editor reveal",
  );
  const row = await createViewRow(page, incident, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("ierv-timeline"),
    "timeline.activity_synopsis_text": "Inspector editor reveal target",
    "timeline.data_source_text": "Accepted source context",
  });
  const writes: string[] = [];
  page.on("request", (request) => {
    if (
      request.method() === "PATCH" &&
      new URL(request.url()).pathname.endsWith(`/records/${row.record_id}`)
    )
      writes.push(request.url());
  });
  await page.goto(
    `/?incident_id=${incident}&view_schema_id=${timelineViewSchemaId}`,
  );
  await openTimelineInspector(page, row.record_id);
  const edit = page
    .getByTestId(timelineInspectorTestId())
    .getByRole("button", { name: "Edit Data Source", exact: true });
  const control = page.getByTestId(
    timelineScalarEditorTestId({
      fieldKey: "timeline.data_source_text",
      recordId: row.record_id,
      surface: "inspector",
    }),
  );
  await placeInspectorActionNearBodyBottom(edit);
  const outsideScroll = await outsideInspectorScroll(page);
  await edit.click();
  await expect(control).toBeFocused();
  const pointer = await inspectorFocusedControlGeometry(control);
  expect.soft(pointer.fits && pointer.contained).toBe(true);
  expect.soft(!pointer.contextFits || pointer.contextContained).toBe(true);
  expect(await outsideInspectorScroll(page)).toEqual(outsideScroll);
  await test.info().attach("inspector-timeline-edit-1024", {
    body: await page.screenshot({ animations: "disabled", caret: "hide" }),
    contentType: "image/png",
  });

  await control.press("Escape");
  await expect(edit).toBeFocused();
  await placeInspectorActionNearBodyBottom(edit);
  await edit.press("Enter");
  await expect(control).toBeFocused();
  const keyboard = await inspectorFocusedControlGeometry(control);
  expect.soft(keyboard.fits && keyboard.contained).toBe(true);
  expect.soft(!keyboard.contextFits || keyboard.contextContained).toBe(true);

  const raw = "  exact local source\n  ";
  await control.fill(raw);
  await page.getByRole("button", { name: /^Close editor for / }).click();
  await openTimelineInspector(page, row.record_id);
  const resume = page.getByRole("button", {
    name: "Resume draft for Data Source",
    exact: true,
  });
  await placeInspectorActionNearBodyBottom(resume);
  await resume.click();
  await expect(control).toHaveValue(raw);
  await expect(control).toBeFocused();
  const resumed = await inspectorFocusedControlGeometry(control);
  expect.soft(resumed.fits && resumed.contained).toBe(true);
  expect.soft(!resumed.contextFits || resumed.contextContained).toBe(true);
  expect(await outsideInspectorScroll(page)).toEqual(outsideScroll);
  await test.info().attach("inspector-timeline-resume-1024", {
    body: await page.screenshot({ animations: "disabled", caret: "hide" }),
    contentType: "image/png",
  });
  await control.evaluate((element) => {
    if (!(element instanceof HTMLTextAreaElement))
      throw new Error("Expected the multiline Data Source editor");
    element.setSelectionRange(2, 7);
  });
  for (const width of [320, 1024]) {
    await viewportSettlesAt(page, { width, height: 720 });
    await expect(control).toBeFocused();
    await expect(control).toBeInViewport({ ratio: 1 });
    await expect(control).toHaveValue(raw);
    await expect(control).toHaveJSProperty("selectionStart", 2);
    await expect(control).toHaveJSProperty("selectionEnd", 7);
  }
  expect(writes).toHaveLength(0);
});

test("a11y.inspector Evidence reference shortcut reveals saved field context on repeated activation", async ({
  page,
}) => {
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const incident = await createIncident(
    page,
    uniqueIncidentKey("IERR"),
    "Inspector reference reveal",
  );
  const party = await createViewRow(page, incident, partiesViewSchemaId, {
    client_txn_id: uniqueTxn("ierr-party"),
    "party.display_name": "Collector for reveal",
    "party.party_kind": "team",
  });
  const evidence = await createViewRow(page, incident, evidenceViewSchemaId, {
    client_txn_id: uniqueTxn("ierr-evidence"),
    "evidence.title": "Reference reveal target",
    "evidence.collector_party_id": party.record_id,
  });
  const writes: string[] = [];
  page.on("request", (request) => {
    if (
      request.method() === "PATCH" &&
      new URL(request.url()).pathname.endsWith(`/records/${evidence.record_id}`)
    )
      writes.push(request.url());
  });
  await page.goto(
    `/?incident_id=${incident}&view_schema_id=${evidenceViewSchemaId}`,
  );
  await openGenericInspectorForRecord(
    page,
    evidenceViewSchemaId,
    evidence.record_id,
  );
  const inspector = page.getByTestId(
    workbookInspectorPanelTestId(evidenceViewSchemaId, "relationships"),
  );
  const shortcut = inspector.getByRole("button", {
    name: "Edit Collector Party",
    exact: true,
  });
  const control = page.getByTestId(
    genericEditValueTestId(evidenceViewSchemaId),
  );
  await shortcut.focus();
  await shortcut.press("Enter");
  await expect(control).toBeFocused();
  const first = await inspectorFocusedControlGeometry(control);
  expect.soft(first.fits && first.contained).toBe(true);
  expect.soft(!first.contextFits || first.contextContained).toBe(true);
  await shortcut.click();
  await expect(control).toBeFocused();
  const repeated = await inspectorFocusedControlGeometry(control);
  expect.soft(repeated.fits && repeated.contained).toBe(true);
  expect.soft(!repeated.contextFits || repeated.contextContained).toBe(true);
  expect(writes).toHaveLength(0);
});

test("a11y.inspector Entity edit keeps focus and context visible across field changes and enlarged layouts", async ({
  page,
}) => {
  const f = await fixture(page);
  const inspector = page.getByTestId(entityInspectorTestId("host"));
  const input = page.getByTestId(genericEditValueTestId(f.view));
  const location = inspector.getByRole("button", {
    name: "Edit Location",
    exact: true,
  });
  let writes = 0;
  page.on("request", (request) => {
    if (
      request.method() === "PATCH" &&
      new URL(request.url()).pathname.endsWith(`/records/${f.first.record_id}`)
    )
      writes++;
  });
  const raw = "  unchanged local location  ";
  await location.click();
  await expect(input).toBeFocused();
  await input.fill(raw);
  await inspector
    .getByRole("button", { name: "Edit Business Owner", exact: true })
    .click();
  await expect(input).toBeFocused();
  expect((await inspectorFocusedControlGeometry(input)).contained).toBe(true);
  await input.press("Escape");
  await expect(
    inspector.getByRole("button", {
      name: "Edit Business Owner",
      exact: true,
    }),
  ).toBeFocused();
  const resume = inspector.getByRole("button", {
    name: "Resume draft for Location",
    exact: true,
  });
  await resume.click();
  await expect(input).toHaveValue(raw);
  await expect(input).toBeFocused();
  expect((await inspectorFocusedControlGeometry(input)).contained).toBe(true);
  await input.press("Escape");
  await expect(resume).toBeFocused();

  for (const layout of [
    { width: 320, zoom: 1, spacing: false },
    { width: 1280, zoom: 2, spacing: false },
    { width: 1024, zoom: 1, spacing: true },
  ]) {
    await viewportSettlesAt(page, { width: layout.width, height: 720 });
    await page.evaluate(({ zoom, spacing }) => {
      document.documentElement.style.zoom = String(zoom);
      document.body.style.lineHeight = spacing ? "1.5" : "";
      document.body.style.letterSpacing = spacing ? "0.12em" : "";
      document.body.style.wordSpacing = spacing ? "0.16em" : "";
    }, layout);
    await resume.click();
    await expect(input).toHaveValue(raw);
    await expect(input).toBeFocused();
    const geometry = await inspectorFocusedControlGeometry(input);
    expect
      .soft(geometry.fits && geometry.contained, JSON.stringify(layout))
      .toBe(true);
    expect
      .soft(
        !geometry.contextFits || geometry.contextContained,
        JSON.stringify(layout),
      )
      .toBe(true);
    if (layout.zoom === 2) {
      await viewportSettlesAt(page, { width: 1100, height: 720 });
      await expect(input).toBeFocused();
      await expect(async () => {
        const resized = await inspectorFocusedControlGeometry(input);
        expect(resized.fits && resized.contained).toBe(true);
      }).toPass();
    }
    const clear = inspector.getByRole("button", {
      name: "Clear Location",
      exact: true,
    });
    await input.press("Tab");
    await expect(clear).toBeFocused();
    expect
      .soft((await inspectorFocusedControlGeometry(clear)).contained)
      .toBe(true);
    // The control's line comes first: Clear, then Close editor. Update
    // follows with the unsaved change.
    const close = inspector.getByRole("button", {
      name: /^Close editor for /,
    });
    await clear.press("Tab");
    await expect(close).toBeFocused();
    expect
      .soft((await inspectorFocusedControlGeometry(close)).contained)
      .toBe(true);
    const update = inspector.getByTestId(genericEditSubmitTestId(f.view));
    await close.press("Tab");
    await expect(update).toBeFocused();
    expect
      .soft((await inspectorFocusedControlGeometry(update)).contained)
      .toBe(true);
    await update.press("Escape");
    await expect(resume).toBeFocused();
  }
  await page.evaluate(() => {
    document.documentElement.style.zoom = "";
    document.body.style.lineHeight = "";
    document.body.style.letterSpacing = "";
    document.body.style.wordSpacing = "";
  });
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await resume.click();
  await expect(input).toBeFocused();
  await showInspectorSection(inspector, "History");
  const historyAction = inspector.getByRole("button", {
    name: "Open history",
    exact: true,
  });
  await expect(historyAction).toBeFocused();
  await viewportSettlesAt(page, { width: 1280, height: 720 });
  await expect(historyAction).toBeFocused();
  await openGenericInspectorForRecord(page, f.view, f.second.record_id);
  await expect(inspector).toContainText("Inspected B");
  await expect(input).toHaveCount(0);
  expect(writes).toBe(0);
  await openGenericInspectorForRecord(page, f.view, f.first.record_id);
  await showInspectorSection(inspector, "Details");
  await patchRecord(page, f.first.record_id, {
    view_schema_id: f.view,
    base_row_version: 1,
    client_txn_id: uniqueTxn("inspector-reveal-review"),
    changes: [{ field_key: "host.location", value: "New accepted location" }],
  });
  const review = inspector.getByRole("button", {
    name: "Review draft for Location",
    exact: true,
  });
  await review.click();
  const useSaved = inspector.getByRole("button", {
    name: "Use saved Location",
    exact: true,
  });
  await expect(useSaved).toBeFocused();
  expect((await inspectorFocusedControlGeometry(useSaved)).contained).toBe(
    true,
  );
  const keepDraft = inspector.getByRole("button", {
    name: "Keep draft Location",
    exact: true,
  });
  await useSaved.press("Tab");
  await expect(keepDraft).toBeFocused();
  expect((await inspectorFocusedControlGeometry(keepDraft)).contained).toBe(
    true,
  );
  const writesBeforeReviewDecision = writes;
  await keepDraft.click();
  await expect(input).toHaveValue(raw);
  await expect(input).toBeFocused();
  expect((await inspectorFocusedControlGeometry(input)).contained).toBe(true);
  expect(writes).toBe(writesBeforeReviewDecision);
});

test("a11y.generic reference summaries keep Party and Evidence shortcuts semantic and draft-safe", async ({
  page,
}) => {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("IRS"),
    "Inspector reference summaries",
  );
  const party = await createViewRow(page, incident, partiesViewSchemaId, {
    client_txn_id: uniqueTxn("irs-party"),
    "party.display_name": "Reference summary collector",
    "party.party_kind": "team",
  });
  const evidenceTitle = `Reference summary evidence ${"long accepted title ".repeat(8)}`;
  const evidence = await createViewRow(page, incident, evidenceViewSchemaId, {
    client_txn_id: uniqueTxn("irs-evidence"),
    "evidence.title": evidenceTitle,
    "evidence.collector_party_id": party.record_id,
  });
  const lesson = await createViewRow(page, incident, lessonViewSchemaId, {
    client_txn_id: uniqueTxn("irs-lesson"),
    "lesson.summary": "Reference summary lesson",
  });
  await patchRecord(page, lesson.record_id, {
    view_schema_id: lessonViewSchemaId,
    base_row_version: lesson.row_version,
    client_txn_id: uniqueTxn("irs-lesson-evidence"),
    changes: [
      {
        field_key: "lesson.evidence_refs",
        action_payload: {
          kind: "collection_actions_v1",
          actions: [
            { op: "add_record_ref", linked_record_id: evidence.record_id },
          ],
        },
      },
    ],
  });
  const writes: string[] = [];
  page.on("request", (request) => {
    if (
      request.method() === "PATCH" &&
      [evidence.record_id, lesson.record_id].some((recordId) =>
        new URL(request.url()).pathname.endsWith(`/records/${recordId}`),
      )
    )
      writes.push(request.url());
  });

  await page.goto(
    `/?incident_id=${incident}&view_schema_id=${evidenceViewSchemaId}`,
  );
  await openGenericInspectorForRecord(
    page,
    evidenceViewSchemaId,
    evidence.record_id,
  );
  const relationships = page.getByTestId(
    workbookInspectorPanelTestId(evidenceViewSchemaId, "relationships"),
  );
  await expect(relationships.getByRole("term")).toHaveText([
    "Collector Party",
    "Source Party",
    "Owner",
  ]);
  await expect(relationships).toContainText(party.record_id);
  await expectReferenceDefinitionList(
    page,
    evidenceViewSchemaId,
    "relationships",
  );
  const edit = relationships.getByRole("button", {
    name: "Edit Source Party",
    exact: true,
  });
  await edit.focus();
  await edit.press("Enter");
  const details = page.getByTestId(
    workbookInspectorPanelTestId(evidenceViewSchemaId, "details"),
  );
  await expect(
    details.getByRole("group", { name: "Source Party editor", exact: true }),
  ).toBeVisible();
  const input = page.getByTestId(genericEditValueTestId(evidenceViewSchemaId));
  await expect(input).toBeFocused();
  expect(writes).toHaveLength(0);
  await input.fill(party.record_id);
  await details.getByRole("button", { name: /^Close editor for / }).click();
  const resume = details.getByRole("button", {
    name: "Resume draft for Source Party",
  });
  await expect(resume).toBeVisible();
  await resume.click();
  await expect(input).toHaveValue(party.record_id);
  await input.press("Escape");
  await expect(resume).toBeVisible();
  await page
    .getByTestId(workbookInspectorCloseButtonTestId(evidenceViewSchemaId))
    .click();
  await openGenericInspectorForRecord(
    page,
    evidenceViewSchemaId,
    evidence.record_id,
  );
  await expect(resume).toBeVisible();
  expect(writes).toHaveLength(0);

  await page.goto(
    `/?incident_id=${incident}&view_schema_id=${lessonViewSchemaId}`,
  );
  await openGenericInspectorForRecord(
    page,
    lessonViewSchemaId,
    lesson.record_id,
  );
  const evidencePanel = page.getByTestId(
    workbookInspectorPanelTestId(lessonViewSchemaId, "evidence"),
  );
  await expect(evidencePanel.getByRole("term")).toHaveText(["Evidence"]);
  const acceptedLesson = (
    await queryViewRows(page, incident, lessonViewSchemaId)
  ).find((row) => row.record_id === lesson.record_id);
  if (!acceptedLesson) throw new Error("Lesson was missing from its query");
  const reference = collectionItems(
    acceptedLesson,
    "lesson.evidence_refs",
  ).find((item) => item.linked_record_id === evidence.record_id);
  if (
    typeof reference?.display_text !== "string" ||
    reference.display_text.length === 0
  ) {
    throw new Error("Lesson did not return its accepted Evidence display text");
  }
  await expect(evidencePanel.getByRole("definition").first()).toHaveText(
    reference.display_text,
  );
  await expectReferenceDefinitionList(page, lessonViewSchemaId, "evidence");
  const manage = evidencePanel.getByRole("button", {
    name: "Manage Evidence",
    exact: true,
  });
  await manage.focus();
  await manage.press("Space");
  await expect(
    page
      .getByTestId(workbookInspectorPanelTestId(lessonViewSchemaId, "details"))
      .getByRole("group", { name: "Evidence editor", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByTestId(genericEditValueTestId(lessonViewSchemaId)),
  ).toBeFocused();
  expect(writes).toHaveLength(0);
  await page.getByRole("button", { name: /^Close editor for / }).click();

  for (const [width, zoom] of [
    [1024, 1],
    [320, 1],
    [1280, 2],
  ] as const) {
    await viewportSettlesAt(page, { width, height: 720 });
    await page.evaluate((nextZoom) => {
      document.documentElement.style.zoom = String(nextZoom);
      document.body.style.lineHeight = "1.5";
      document.body.style.letterSpacing = "0.12em";
      document.body.style.wordSpacing = "0.16em";
    }, zoom);
    await expectReachableReferenceAction(manage);
    await expect(evidencePanel.getByRole("definition").first()).toHaveText(
      reference.display_text,
    );
  }
  expect(writes).toHaveLength(0);
});

test("a11y.generic reference summary viewer actions remain disabled", async ({
  browserScope,
  page,
  sessionTracker,
}) => {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("IRSV"),
    "Inspector reference viewer",
  );
  const evidence = await createViewRow(page, incident, evidenceViewSchemaId, {
    client_txn_id: uniqueTxn("irsv-evidence"),
    "evidence.title": "Viewer reference evidence",
  });
  const password = "InspectorReferenceViewer1!";
  const viewer = await createIncidentMemberUser(page, incident, {
    email: uniqueEmail("inspector-reference-viewer"),
    display_name: "Inspector reference viewer",
    initial_password: password,
    role: "viewer",
    is_deployment_admin: false,
    mfa_required: false,
  });
  const context = await browserScope.newContext();
  {
    const viewerPage = await context.newPage();
    await sessionTracker.loginTrackedUser(viewerPage, {
      createdBy: "a11y.generic-reference-summary",
      email: viewer.email,
      password,
      purpose: "reference summary viewer read-only state",
      userId: viewer.user_id,
    });
    await viewportSettlesAt(viewerPage, { width: 1024, height: 720 });
    await viewerPage.goto(
      `/?incident_id=${incident}&view_schema_id=${evidenceViewSchemaId}`,
    );
    await openGenericInspectorForRecord(
      viewerPage,
      evidenceViewSchemaId,
      evidence.record_id,
    );
    const relationships = viewerPage.getByTestId(
      workbookInspectorPanelTestId(evidenceViewSchemaId, "relationships"),
    );
    await expectReferenceDefinitionList(
      viewerPage,
      evidenceViewSchemaId,
      "relationships",
    );
    const edit = relationships.getByRole("button", {
      name: "Edit Collector Party",
      exact: true,
    });
    await expect(edit).toBeDisabled();
    await expect(relationships.getByRole("term")).toHaveText([
      "Collector Party",
      "Source Party",
      "Owner",
    ]);
    await expect(
      viewerPage.getByTestId(genericEditValueTestId(evidenceViewSchemaId)),
    ).toHaveCount(0);

    await browserScope.closeContext(context);
  }
});

test("Inspector edits bind the selected record and retain dirty fields through saved changes and explicit return", async ({
  page,
}) => {
  const f = await fixture(page),
    input = await editField(page, f.view, "host.location");
  await expect(page.getByRole("combobox", { name: "Edit record" })).toHaveCount(
    0,
  );
  await expect(
    page.locator('[data-inspector-edit-field="host.fqdn"]'),
  ).toHaveCount(0);
  await input.fill("  unfinished location  ");
  await page.getByRole("button", { name: /^Close editor for / }).click();
  await expect(input).toHaveCount(0);
  await page
    .getByRole("button", { name: "Resume draft for Location", exact: true })
    .click();
  await expect(input).toHaveValue("  unfinished location  ");
  const inspector = page.getByTestId(entityInspectorTestId("host"));
  let historyReads = 0;
  let inspectorWrites = 0;
  page.on("request", (request) => {
    if (request.url().includes(`/records/${f.first.record_id}/history`))
      historyReads++;
    if (
      request.method() === "PATCH" &&
      new URL(request.url()).pathname.endsWith(`/records/${f.first.record_id}`)
    )
      inspectorWrites++;
  });
  for (const width of [1440, 760, 320]) {
    await viewportSettlesAt(page, { width, height: 900 });
    const chooser = inspector.getByRole("button", {
      name: /^Sections:/,
      exact: true,
    });
    await showInspectorSection(inspector, "History");
    await expect(
      inspector.getByRole("button", { name: "Open history", exact: true }),
    ).toBeFocused();
    const historyInList = inspector.locator(
      '[data-inspector-navigation-panel="history"]',
    );
    // The measured Inspector width lists its sections or folds them behind
    // the Sections chooser.
    const chooserShown =
      (await settledAlternative(
        chooser,
        historyInList,
        "responsive_presentation",
      )) === "primary";
    if (chooserShown) await expect(chooser).toContainText("History");
    else
      await expect(historyInList).toHaveAttribute("aria-current", "location");
    await expect(
      inspector.getByRole("button", { name: "Close inspector" }),
    ).toBeInViewport();
    await expect(input).toHaveValue("  unfinished location  ");
    if (chooserShown) {
      await chooser.click();
      await expect(
        inspector.getByRole("button", { name: "History", exact: true }),
      ).toHaveAttribute("aria-current", "location");
      await inspector
        .getByRole("button", { name: "Details", exact: true })
        .focus();
      await page.keyboard.press("Escape");
      await expect(chooser).toBeFocused();
      await expect(inspector).toBeVisible();
      await chooser.click();
    }
    await inspector
      .getByRole("button", { name: "Details", exact: true })
      .click();
    await expect(input).toHaveValue("  unfinished location  ");
    await test.info().attach(`inspector-navigation-${width}`, {
      body: await page.screenshot({ animations: "disabled" }),
      contentType: "image/png",
    });
  }
  expect(historyReads).toBe(0);
  expect(inspectorWrites).toBe(0);
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await patchRecord(page, f.first.record_id, {
    view_schema_id: f.view,
    base_row_version: 1,
    client_txn_id: uniqueTxn("unrelated"),
    changes: [{ field_key: "host.display_name", value: "Inspected A renamed" }],
  });
  await expect(page.getByTestId(entityInspectorTestId("host"))).toContainText(
    "Inspected A renamed",
  );
  await expect(input).toHaveValue("  unfinished location  ");
  await expect(page.getByTestId(genericEditSubmitTestId(f.view))).toBeEnabled();
  await editField(page, f.view, "host.business_owner");
  await editField(page, f.view, "host.location");
  await expect(page.getByTestId(genericEditSubmitTestId(f.view))).toBeEnabled();
  await openGenericInspectorForRecord(page, f.view, f.second.record_id);
  await editField(page, f.view, "host.location");
  await expect(input).toHaveValue("");
  await openGenericInspectorForRecord(page, f.view, f.first.record_id);
  await editField(page, f.view, "host.location");
  await patchRecord(page, f.first.record_id, {
    view_schema_id: f.view,
    base_row_version: 2,
    client_txn_id: uniqueTxn("same-field"),
    changes: [{ field_key: "host.location", value: "Concurrent location" }],
  });
  await expect(
    page.getByRole("button", { name: "Keep draft Location", exact: true }),
  ).toBeVisible();
  await expect(input).toHaveValue("  unfinished location  ");
  await page
    .getByRole("button", { name: "Keep draft Location", exact: true })
    .click();
  const sent = page.waitForResponse(
    (response) =>
      response.request().method() === "PATCH" &&
      response.url().endsWith(`/records/${f.first.record_id}`),
  );
  await page.getByTestId(genericEditSubmitTestId(f.view)).click();
  expect((await sent).ok()).toBeTruthy();
  await expect(
    page
      .getByRole("region", { name: "Inspector changes" })
      .locator('[data-row-version="4"]'),
  ).toBeVisible();
  const rows = await queryViewRows(page, f.incident, f.view);
  expect(
    rows.find((row) => row.record_id === f.first.record_id)?.cells[
      "host.location"
    ]?.value,
  ).toBe("unfinished location");
  expect(
    rows.find((row) => row.record_id === f.second.record_id)?.row_version,
  ).toBe(1);
  await showInspectorSection(inspector, "History");
  await inspector
    .getByRole("button", { name: "Open history", exact: true })
    .click();
  await expect(
    inspector.getByText("Event details", { exact: true }).first(),
  ).toBeVisible();
  for (const summary of await inspector
    .getByText("Event details", { exact: true })
    .all())
    await summary.click();
  const comparison = inspector
    .locator("[data-history-comparison]")
    .filter({ hasText: "Inspected A renamed" })
    .first();
  await expect(comparison).toHaveAttribute("data-history-comparison", "paired");
  await viewportSettlesAt(page, { width: 320, height: 720 });
  await page.evaluate(() => {
    document.documentElement.style.zoom = "200%";
  });
  await expect(comparison).toHaveAttribute(
    "data-history-comparison",
    "stacked",
  );
  await expect(comparison).toContainText("Before: Inspected A");
  await expect(comparison).toContainText("After: Inspected A renamed");
  await page.evaluate(() => {
    document.documentElement.style.zoom = "";
  });
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await expect(comparison).toHaveAttribute("data-history-comparison", "paired");
  const spacing = await page.addStyleTag({
    content:
      "[data-history-comparison] { letter-spacing: .12em; word-spacing: .16em; line-height: 1.5; }",
  });
  await expect(comparison).toHaveAttribute("data-history-comparison", "paired");
  await spacing.evaluate((element) => element.parentNode?.removeChild(element));
  const body = Array.from(
    { length: 20 },
    (_, index) => `Narrative line ${index + 1}: preserve this accepted note.`,
  ).join("\n");
  const note = await createViewRow(page, f.incident, notesViewSchemaId, {
    client_txn_id: uniqueTxn("reading-note"),
    "note.title": "Long saved note",
    "note.body": body,
  });
  await switchOrdinarySheet(page, notesViewSchemaId);
  await openGenericInspectorForRecord(page, notesViewSchemaId, note.record_id);
  const fullValue = page.getByRole("button", {
    name: "Show full value for Body",
    exact: true,
  });
  await expect(fullValue).toBeVisible();
  const saved = page.locator('[data-inspector-saved-field="note.body"]');
  await expect(saved).toHaveAttribute("data-inspector-value-kind", "narrative");
  const preview = saved.locator("dd").first().locator("div").first();
  await expect(preview).toHaveText(body);
  const before = (await preview.boundingBox())?.height ?? 0;
  const narrativeEditor = await editField(page, notesViewSchemaId, "note.body");
  await narrativeEditor.fill("  retained note authoring\n");
  const editorIdentity = await narrativeEditor.elementHandle();
  await fullValue.click();
  expect(
    await narrativeEditor.evaluate(
      (element, original) => element === original,
      editorIdentity,
    ),
  ).toBe(true);
  await expect(narrativeEditor).toHaveValue("  retained note authoring\n");
  await page.getByRole("button", { name: /^Close editor for / }).click();
  await expect(
    page.getByRole("button", { name: "Show less for Body", exact: true }),
  ).toBeVisible();
  expect((await preview.boundingBox())?.height ?? 0).toBeGreaterThan(
    before * 2,
  );
  for (const lines of [5, 6, 7]) {
    const text = Array.from(
      { length: lines },
      (_, index) => `Line ${index + 1}`,
    ).join("\n");
    await patchRecord(page, note.record_id, {
      view_schema_id: notesViewSchemaId,
      base_row_version: lines - 4,
      client_txn_id: uniqueTxn("reading-lines"),
      changes: [{ field_key: "note.body", value: text }],
    });
    await expect(preview).toHaveText(text);
    if (lines <= 6) await expect(fullValue).toHaveCount(0);
    else await expect(fullValue).toBeVisible();
  }
  const sparse = await createInspectorReadingFixture(page);
  const short = await createViewRow(
    page,
    sparse.incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("reading-short"),
      "timeline.date_entered_text": "2026-04-18",
      "timeline.analyst_text": "Mira",
      "timeline.mitre_stage_text": "Access",
      "timeline.device_object_text": "router",
      "timeline.ip_address_text": "192.0.2.1",
      "timeline.activity_utc_text": "12:00",
      "timeline.activity_local_text": "13:00",
      "timeline.raw_activity_text": "Login",
      "timeline.activity_synopsis_text": "Login accepted",
      "timeline.data_source_text": "Audit",
    },
  );
  const inspectorDesign = cartularyDesignPresentation.inspector;
  const reference = inspectorDesign.referenceViewport;
  await viewportSettlesAt(page, {
    width: reference.width_px,
    height: reference.height_px,
  });
  await page.goto(
    `/?incident_id=${sparse.incidentId}&view_schema_id=${timelineViewSchemaId}`,
  );
  await openTimelineInspector(page, short.record_id);
  await page.evaluate(() => document.fonts.ready);
  const reading = page.getByTestId(timelineInspectorTestId());
  await expect(reading).toHaveAttribute("data-record-id", short.record_id);
  const context = reading.getByText("Record context", { exact: true });
  await expect(context).toBeInViewport({ ratio: 1 });
  await expect(
    reading.getByRole("heading", { name: "Details", exact: true }),
  ).toBeFocused();
  const scrollBody = reading.locator("[data-inspector-scroll-body]");
  await expect(scrollBody).toHaveJSProperty("scrollTop", 0);
  expect((await reading.boundingBox())?.width).toBe(
    reference.inspector_width_px,
  );
  const properties = inspectorDesign.fieldLayoutOverrides.filter(
    (field) =>
      field.viewSchemaId === timelineViewSchemaId &&
      field.layout === "property",
  );
  expect(properties).toHaveLength(8);
  for (const { fieldKey } of properties) {
    const row = reading.locator(`[data-inspector-saved-field="${fieldKey}"]`);
    await expect(row).toBeInViewport({ ratio: 1 });
    const label = await row.locator("dt").textContent();
    const copy = row.getByRole("button", {
      name: `Copy ${label}`,
      exact: true,
    });
    const edit = row.getByRole("button", {
      name: `Edit ${label}`,
      exact: true,
    });
    await expect(copy.locator('[data-icon="copy_value"]')).toBeVisible();
    await expect(edit.locator('[data-icon="edit_field"]')).toBeVisible();
    const minimum = inspectorDesign.fieldActionMinSizePx;
    const copyBox = await copy.boundingBox();
    const editBox = await edit.boundingBox();
    expect(copyBox?.height).toBeGreaterThanOrEqual(minimum);
    expect(editBox?.height).toBeGreaterThanOrEqual(minimum);
    expect(copyBox?.width).toBeGreaterThanOrEqual(minimum);
    expect(editBox?.width).toBeGreaterThanOrEqual(minimum);
    expect(copyBox?.y).toBe(editBox?.y);
  }
  await test.info().attach("inspector-short-initial", {
    body: await page.screenshot({ animations: "disabled" }),
    contentType: "image/png",
  });
  await openTimelineInspector(page, sparse.target.record_id);
  await reading.getByRole("button", { name: "Details", exact: true }).click();
  const rawActivity = reading.locator(
    '[data-inspector-saved-field="timeline.raw_activity_text"] [data-inspector-field-value] > div[id]',
  );
  await expect(rawActivity).toHaveText(
    "browser.inspector-history visual inspector details",
  );
  const geometry = await rawActivity.evaluate((element) => {
    const body = element.closest("[data-inspector-scroll-body]");
    if (!(body instanceof HTMLElement) || !element.firstChild)
      throw new Error("Missing reading surface");
    const range = document.createRange();
    range.selectNodeContents(element);
    const line = range.getClientRects()[0];
    if (!line) throw new Error("Missing first activity line");
    return {
      scroll: body.scrollTop,
      lineTop: line.top,
      lineBottom: line.bottom,
      bodyTop: body.getBoundingClientRect().top,
      bodyBottom: body.getBoundingClientRect().bottom,
    };
  });
  expect(geometry.lineTop).toBeGreaterThanOrEqual(geometry.bodyTop);
  expect(geometry.lineBottom).toBeLessThanOrEqual(geometry.bodyBottom);
  expect((await reading.boundingBox())?.width).toBe(420);
  for (const override of cartularyDesignPresentation.inspector
    .fieldLayoutOverrides) {
    await expect(
      reading.locator(`[data-inspector-saved-field="${override.fieldKey}"]`),
    ).toHaveAttribute("data-inspector-field-layout", override.layout);
  }
  await test.info().attach("inspector-sparse-reading", {
    body: await page.screenshot({ animations: "disabled" }),
    contentType: "image/png",
  });
  await viewportSettlesAt(page, { width: 320, height: 720 });
  await expect
    .poll(async () =>
      reading
        .locator('[data-inspector-saved-field="timeline.date_entered_text"]')
        .evaluate((element) => {
          const label = element.querySelector("dt"),
            value = element.querySelector("[data-inspector-field-value]");
          return (
            !!label &&
            !!value &&
            label.getBoundingClientRect().bottom <=
              value.getBoundingClientRect().top
          );
        }),
    )
    .toBe(true);
  await test.info().attach("inspector-sparse-reading-320", {
    body: await page.screenshot({ animations: "disabled" }),
    contentType: "image/png",
  });
  const whitespace = "\t\r\n".repeat(300);
  const longLabel =
    "Exact whitespace inspection with a long record label and a distinctive ending";
  const whitespaceRow = await createViewRow(
    page,
    sparse.incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("reading-whitespace"),
      "timeline.activity_synopsis_text": longLabel,
      "timeline.raw_activity_text": whitespace,
    },
  );
  await viewportSettlesAt(page, { width: 1280, height: 720 });
  await page.goto(
    `/?incident_id=${sparse.incidentId}&view_schema_id=${timelineViewSchemaId}`,
  );
  await openTimelineInspector(page, whitespaceRow.record_id);
  const title = reading.getByRole("heading", {
    level: 2,
    name: longLabel,
    exact: true,
  });
  await expect(title).toBeVisible();
  const header = await title.evaluate((element) => ({
    lines:
      element.clientHeight /
      Number.parseFloat(getComputedStyle(element).lineHeight),
    height: element.closest("header")?.getBoundingClientRect().height,
  }));
  expect(header.lines).toBeCloseTo(inspectorDesign.headerTitleLines, 1);
  expect(header.height).toBeLessThanOrEqual(
    inspectorDesign.persistentRegionMaxHeightPx,
  );
  await expect(context).toBeInViewport({ ratio: 1 });
  await context.press("Enter");
  const fullLabel = reading
    .locator("details > p")
    .filter({ hasText: longLabel });
  await expect(fullLabel).toBeInViewport({ ratio: 1 });
  await context.press("Enter");
  await viewportSettlesAt(page, { width: 320, height: 640 });
  const rawWhitespace = reading.locator(
    '[data-inspector-saved-field="timeline.raw_activity_text"]',
  );
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const copyRaw = rawWhitespace.getByRole("button", {
    name: "Copy RAW Activity",
    exact: true,
  });
  await copyRaw.focus();
  await expect(copyRaw).toBeInViewport({ ratio: 1 });
  await page.keyboard.press("Enter");
  await expect(copyRaw).toBeFocused();
  await expect(copyRaw).toBeInViewport({ ratio: 1 });
  await expect(rawWhitespace.getByRole("status")).toHaveText(
    "Copied saved value",
  );
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
    whitespace,
  );
  await rawWhitespace
    .getByText("Inspect source whitespace", { exact: true })
    .click();
  await expect(rawWhitespace.locator("code")).toHaveText(
    JSON.stringify(whitespace),
  );
  const whitespaceWidth = await reading.evaluate((element) => ({
    scroll: element.scrollWidth,
    client: element.clientWidth,
  }));
  expect(whitespaceWidth.scroll).toBeLessThanOrEqual(whitespaceWidth.client);
});

test("Inspector uncertain recovery replays exact requests without consuming newer authoring", async ({
  page,
}) => {
  for (const [view, malformed] of [
    [hostsViewSchemaId, false],
    [evidenceViewSchemaId, true],
  ] as const) {
    const f = await fixture(page, view),
      input = await editField(page, view, f.field),
      bodies: string[] = [];
    await installOwnedRoute(
      page,
      `**/api/v1/records/${f.first.record_id}`,
      async (route) => {
        if (route.request().method() !== "PATCH") {
          await route.continue();
          return;
        }
        bodies.push(route.request().postData() ?? "");
        const response = await route.fetch();
        expect(response.ok()).toBeTruthy();
        if (bodies.length > 1) await route.fulfill({ response });
        else if (malformed)
          await route.fulfill({
            response,
            body: JSON.stringify({
              data: { row: {} },
              meta: { request_id: "invalid-inspector-receipt" },
            }),
          });
        else await route.abort("failed");
      },
    );
    await input.fill("Captured inspector value");
    await page.getByTestId(genericEditSubmitTestId(view)).click();
    // The attached editor presents its uncertain write and the newer draft,
    // and its recovery command names the field. Attention lists neither.
    await expect(
      page.getByRole("button", {
        name: `Send again: ${requireViewContract(view).fieldMap[f.field]?.label}`,
        exact: true,
      }),
    ).toBeVisible();
    const attention = page.getByRole("button", {
      name: /^(View:|Unfinished work)/,
    });
    await expect(attention).toHaveCount(0);
    await input.fill("Newer unfinished value");
    await expect(attention).toHaveCount(0);
    await page.getByTestId(workbookInspectorCloseButtonTestId(view)).click();
    const retry = page.getByRole("button", {
      name: "Send again",
      exact: true,
    });
    await retry.focus();
    await retry.press("Enter");
    await expect(
      page
        .getByRole("region", { name: "Inspector changes" })
        .locator('[data-row-version="2"]'),
    ).toBeVisible();
    expect(bodies).toHaveLength(2);
    expect(bodies[1]).toBe(bodies[0]);
    expect(await fetchRecordHistoryCount(page, f.first.record_id)).toBe(2);
    await expect(
      page.getByTestId(workbookInspectorCloseButtonTestId(view)),
    ).toHaveCount(0);
    await switchOrdinarySheet(page, timelineViewSchemaId);
    await switchOrdinarySheet(page, view);
    await openGenericInspectorForRecord(page, view, f.first.record_id);
    await editField(page, view, f.field);
    await expect(
      page.getByTestId(genericEditSubmitTestId(view)),
    ).toBeDisabled();
    await expect(
      page.getByRole("button", { name: /^Keep draft/ }),
    ).toBeVisible();
    await expect(input).toHaveValue("Newer unfinished value");
  }
});

test("An inspector submission marks its grid cell until the server answers", async ({
  page,
}) => {
  const submit = async (view: string, input: Locator, value: string) => {
    await input.fill(value);
    await page.getByTestId(genericEditSubmitTestId(view)).click();
  };
  for (const view of [
    hostsViewSchemaId,
    evidenceViewSchemaId,
    timelineViewSchemaId,
  ] as const) {
    const sockets: {
      opened?: ReturnType<typeof installIncidentSocketMonitor>;
    } = {};
    const observe = (incident: string) => {
      sockets.opened = installIncidentSocketMonitor(page, incident);
    };
    const f =
        view === timelineViewSchemaId
          ? await timelineSubmissionFixture(page, observe)
          : await fixture(page, view, observe),
      socket = sockets.opened,
      input = await f.edit(),
      submitted = committedGridCell(page, f.first.record_id, f.field),
      other = committedGridCell(page, f.second.record_id, f.field),
      shown = page.getByTestId(rowCellTestId(f.first.record_id, f.field)),
      path = `/api/v1/records/${f.first.record_id}`;
    await expectCellWriteSettled(submitted);
    await expect(shown).toHaveText("Inspected A");
    const painted = await recordCellText(page, f.first.record_id, f.field);
    if (!socket) throw new Error("Missing incident socket observation");
    // The write is held twice: before the server sees it, and after the
    // server has answered it.
    const send = responseBarrier(page),
      reached = responseBarrier(page),
      answered = responseBarrier(page),
      deliver = responseBarrier(page);
    const held = await installOwnedRoute(
      page,
      `**${path}`,
      async (route) => {
        if (route.request().method() !== "PATCH") {
          await route.fallback();
          return;
        }
        reached.release();
        if (!(await awaitResponseBarrier(route, send.promise))) return;
        const response = await route.fetch();
        answered.release();
        if (!(await awaitResponseBarrier(route, deliver.promise))) return;
        await route.fulfill({ response });
      },
      () => {
        for (const barrier of [send, reached, answered, deliver])
          barrier.cancel();
      },
    );
    await submit(view, input, "Submitted from the inspector");
    await reached.promise;
    // The client holds the value it submitted, so the cell shows it under
    // the pending marker (Design §8.2); no other cell is marked.
    await expectCellWriteMarker(submitted, "pending");
    await expect(submitted).toHaveAttribute("aria-busy", "true");
    await expect(shown).toHaveText("Submitted from the inspector");
    await expectCellWriteSettled(other);
    // The order that tells: the server's socket event reaches the client
    // before the answer does, and the client ignores the echo of its own
    // write. The rows that carry the change come with a later read, held too.
    const rows = await holdBrowserRequest(page, {
      method: "POST",
      path: (pathAndQuery) => pathAndQuery.endsWith(`/views/${view}/query`),
    });
    const echoed = socket.waitForMessage("record_changed", {
      startAt: socket.messageCount(),
      matches: (message) => message.payload.record_id === f.first.record_id,
    });
    send.release();
    await answered.promise;
    await echoed;
    await expectCellWriteMarker(submitted, "pending");
    await expect(shown).toHaveText("Submitted from the inspector");
    // The answer ends the marker, and the cell shows the cell the answer
    // carried until its row does.
    deliver.release();
    await rows.waitForHit;
    await expectCellWriteSettled(submitted);
    await expect(shown).toHaveText("Submitted from the inspector");
    rows.release();
    await held.dispose();
    await rows.dispose();
    await expect(shown).toHaveText("Submitted from the inspector");
    // The saved value never returns between the answer and the rows that
    // carry it.
    expect(await painted.stop()).toEqual([
      "Inspected A",
      "Submitted from the inspector",
    ]);

    // A refused submission shows its value while the server holds the
    // answer, and the refusal returns the saved value to the cell. The editor
    // stayed attached after the accepted one.
    const refusal = responseBarrier(page);
    const refusalReached = responseBarrier(page);
    const refused = await installOwnedRoute(
      page,
      `**${path}`,
      async (route) => {
        if (route.request().method() !== "PATCH") {
          await route.fallback();
          return;
        }
        refusalReached.release();
        if (!(await awaitResponseBarrier(route, refusal.promise))) return;
        await fulfillOperationError(
          route,
          "patchRecord",
          400,
          "invalid_mutation_payload",
          { requestId: "inspector-submission-refusal" },
        );
      },
      () => {
        refusal.cancel();
        refusalReached.cancel();
      },
    );
    await submit(view, input, "Refused by the server");
    await refusalReached.promise;
    await expectCellWriteMarker(submitted, "pending");
    await expect(shown).toHaveText("Refused by the server");
    refusal.release();
    await expectCellWriteSettled(submitted);
    await expect(shown).toHaveText("Submitted from the inspector");
    await refused.dispose();
  }
});

test("A Timeline cell editor opens on the text its cell shows while the server holds the write", async ({
  page,
}) => {
  const f = await timelineSubmissionFixture(page, () => undefined);
  const inspector = await f.edit();
  const id = f.first.record_id;
  const grid = committedGridCell(page, id, f.field);
  const shown = page.getByTestId(rowCellTestId(id, f.field));
  const editor = page.getByTestId(
    timelineScalarEditorTestId({
      fieldKey: f.field,
      recordId: id,
      surface: "grid",
    }),
  );
  // Each write of the record waits for its own release, in the order sent.
  const sent: unknown[] = [];
  const answers = Array.from({ length: 4 }, () => responseBarrier(page));
  const reached = Array.from({ length: 4 }, () => responseBarrier(page));
  const held = await installOwnedRoute(
    page,
    `**/api/v1/records/${id}`,
    async (route) => {
      if (route.request().method() !== "PATCH") {
        await route.fallback();
        return;
      }
      const index = sent.length;
      const value = route.request().postDataJSON().changes[0]?.value;
      sent.push(value);
      reached[index]?.release();
      const answer = answers[index];
      if (!answer) throw new Error(`Unexpected write of ${String(value)}`);
      if (!(await awaitResponseBarrier(route, answer.promise))) return;
      if (value === "Refused by the server")
        await fulfillOperationError(
          route,
          "patchRecord",
          400,
          "invalid_mutation_payload",
          { requestId: "timeline-editor-refusal" },
        );
      else await route.continue();
    },
    () => {
      for (const barrier of [...answers, ...reached]) barrier.cancel();
    },
  );
  const submit = async (value: string) => {
    await inspector.fill(value);
    await page
      .getByTestId(genericEditSubmitTestId(timelineViewSchemaId))
      .click();
  };
  const open = async () => {
    await shown.click();
    await expect(editor).toBeFocused();
  };

  await submit("Submitted from the inspector");
  await reached[0]?.promise;
  await expectCellWriteMarker(grid, "pending");
  await expect(shown).toHaveText("Submitted from the inspector");
  // The analyst reads the submitted text, so the editor starts from it.
  await open();
  await expect(editor).toHaveValue("Submitted from the inspector");
  // Left as it was, it writes nothing.
  await editor.press("Enter");
  await expect(editor).toHaveCount(0);
  await expectCellWriteMarker(grid, "pending");
  await expect(shown).toHaveText("Submitted from the inspector");
  expect(sent).toEqual(["Submitted from the inspector"]);

  answers[0]?.release();
  await expectCellWriteSettled(grid);

  // A refusal that arrives while the editor is open leaves its text, and is
  // shown where the write was made.
  await submit("Refused by the server");
  await reached[1]?.promise;
  await open();
  await expect(editor).toHaveValue("Refused by the server");
  answers[1]?.release();
  await expect(
    page.getByTestId(timelineInspectorTestId()).getByRole("alert"),
  ).toBeVisible();
  await expect(editor).toBeFocused();
  await expect(editor).toHaveValue("Refused by the server");
  await editor.press("Enter");
  await expect(editor).toHaveCount(0);
  await expectCellWriteSettled(grid);
  await expect(shown).toHaveText("Submitted from the inspector");
  expect(sent).toHaveLength(2);

  // The saved text typed back over the submitted one is an edit: the cell
  // shows it and it is sent.
  await submit("Submitted again");
  await reached[2]?.promise;
  await open();
  await expect(editor).toHaveValue("Submitted again");
  await editor.fill("Submitted from the inspector");
  await editor.press("Enter");
  await expect(editor).toHaveCount(0);
  await expect(shown).toHaveText("Submitted from the inspector");
  await expectCellWriteMarker(grid, "pending");
  answers[2]?.release();
  await reached[3]?.promise;
  expect(sent.slice(2)).toEqual([
    "Submitted again",
    "Submitted from the inspector",
  ]);
  await held.dispose();
});

test("A Timeline cell edit waits for the inspector's save of its record and is saved after it", async ({
  page,
}) => {
  const f = await timelineSubmissionFixture(page, () => undefined);
  const inspector = await f.edit();
  const id = f.first.record_id;
  const grid = committedGridCell(page, id, f.field);
  const shown = page.getByTestId(rowCellTestId(id, f.field));
  const editor = page.getByTestId(
    timelineScalarEditorTestId({
      fieldKey: f.field,
      recordId: id,
      surface: "grid",
    }),
  );
  const saved = async () =>
    (await queryViewRows(page, f.incident, timelineViewSchemaId)).find(
      (row) => row.record_id === id,
    );
  // Every write of the record, with the version it was based on.
  const sent: { readonly value: unknown; readonly base: number }[] = [];
  let hold = responseBarrier(page);
  let answer: "server" | "lost" = "server";
  const held = await installOwnedRoute(
    page,
    `**/api/v1/records/${id}`,
    async (route) => {
      if (route.request().method() !== "PATCH") {
        await route.fallback();
        return;
      }
      const body = route.request().postDataJSON();
      sent.push({
        value: body.changes[0]?.value,
        base: body.base_row_version,
      });
      // Only the inspector's write is held; what follows it is not.
      if (body.changes[0]?.value !== "From the inspector") {
        await route.continue();
        return;
      }
      if (!(await awaitResponseBarrier(route, hold.promise))) return;
      if (answer === "lost") {
        await route.fetch();
        await route.abort("failed");
      } else await route.continue();
    },
    () => hold.cancel(),
  );
  const inspect = async () => {
    await inspector.fill("From the inspector");
    await page
      .getByTestId(genericEditSubmitTestId(timelineViewSchemaId))
      .click();
    await expectCellWriteMarker(grid, "pending");
  };
  const edit = async (value: string) => {
    await shown.click();
    await expect(editor).toBeFocused();
    await editor.fill(value);
    await editor.press("Enter");
    await expect(editor).toHaveCount(0);
    await expect(shown).toHaveText(value);
    await expectCellWriteMarker(grid, "pending");
  };

  await inspect();
  await expect.poll(() => sent.length).toBe(1);
  const before = (await saved())?.row_version ?? 0;
  await edit("From the grid");
  hold.release();
  // The later edit wins over the analyst's own earlier one, without asking.
  await expectCellWriteSettled(grid);
  await expect(shown).toHaveText("From the grid");
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  expect(sent).toEqual([
    { value: "From the inspector", base: before },
    { value: "From the grid", base: before + 1 },
  ]);
  expect((await saved())?.cells[f.field]?.value).toBe("From the grid");

  // The server applies the next save and its answer is lost. The client
  // cannot know that, so the edit waits until the analyst has recovered it.
  hold = responseBarrier(page);
  answer = "lost";
  await inspect();
  await expect.poll(() => sent.length).toBe(3);
  await edit("After the recovery");
  hold.release();
  const resend = page
    .getByTestId(timelineInspectorTestId())
    .getByRole("button", { name: "Send again: Data Source", exact: true });
  await expect(resend).toBeVisible();
  expect(sent).toHaveLength(3);
  answer = "server";
  await resend.click();
  await expectCellWriteSettled(grid);
  await expect(shown).toHaveText("After the recovery");
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  expect(sent.slice(2)).toEqual([
    { value: "From the inspector", base: before + 2 },
    { value: "From the inspector", base: before + 2 },
    { value: "After the recovery", base: before + 3 },
  ]);
  expect((await saved())?.cells[f.field]?.value).toBe("After the recovery");
  await held.dispose();
});

test("Inspector field editors attach in place and a compact row submits on Enter", async ({
  page,
}) => {
  const analyst = "timeline.analyst_text";
  const synopsis = "timeline.activity_synopsis_text";
  const source = "timeline.data_source_text";
  const incident = await createIncident(
    page,
    uniqueIncidentKey("IEIP"),
    "Inspector editing in place",
  );
  const row = await createViewRow(page, incident, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("ieip-timeline"),
    [analyst]: "Ana Li",
    [synopsis]: "Accepted synopsis",
    [source]: "Accepted\r\nsource",
  });
  const writes: unknown[] = [];
  page.on("request", (request) => {
    if (
      request.method() === "PATCH" &&
      new URL(request.url()).pathname.endsWith(`/records/${row.record_id}`)
    )
      writes.push(request.postDataJSON().changes);
  });
  await page.goto(
    `/?incident_id=${incident}&view_schema_id=${timelineViewSchemaId}`,
  );
  await openTimelineInspector(page, row.record_id);
  const inspector = page.getByTestId(timelineInspectorTestId());
  const fieldRow = (key: string) =>
    inspector.locator(`[data-inspector-saved-field="${key}"]`);
  const control = (key: string) =>
    page.getByTestId(
      timelineScalarEditorTestId({
        fieldKey: key,
        recordId: row.record_id,
        surface: "inspector",
      }),
    );
  const editor = (name: string) =>
    inspector.getByRole("group", { name, exact: true });
  // Enter saves when Update can: an earlier write to this record holds the
  // next one until its refresh has settled.
  const update = inspector.getByRole("button", { name: "Update", exact: true });
  // Every field row's box, measured from the Analyst row so that a scroll of
  // the Inspector body does not count as movement.
  const layout = () =>
    inspector
      .locator("[data-inspector-saved-field]")
      .evaluateAll((rows, active) => {
        const origin = rows
          .find(
            (element) =>
              element.getAttribute("data-inspector-saved-field") === active,
          )
          ?.getBoundingClientRect();
        if (!origin) throw new Error("Missing the edited field row");
        return rows.map((element) => {
          const box = element.getBoundingClientRect();
          return {
            field: element.getAttribute("data-inspector-saved-field") ?? "",
            top: box.top - origin.top,
            height: box.height,
          };
        });
      }, analyst);
  // A value the server writes, such as Edited, changes with every save and
  // may take another line. Its own row is not held to its height, and the
  // rows after it are held to their place less that change.
  const serverWritten = (field: string) =>
    requireViewContract(timelineViewSchemaId).fieldMap[field]?.writeKind ===
    "read_only";
  const expectUnmoved = async (
    read: Awaited<ReturnType<typeof layout>>,
    state: string,
  ) => {
    const now = await layout();
    expect(now.map((entry) => entry.field)).toEqual(
      read.map((entry) => entry.field),
    );
    let rewrapped = 0;
    for (const [index, entry] of now.entries()) {
      const before = read[index];
      if (!before) throw new Error("Missing read layout");
      expect(
        Math.abs(entry.top - before.top - rewrapped),
        `${entry.field} top, ${state}`,
      ).toBeLessThanOrEqual(1);
      if (serverWritten(entry.field)) {
        rewrapped += entry.height - before.height;
        continue;
      }
      expect(
        Math.abs(entry.height - before.height),
        `${entry.field} height, ${state}`,
      ).toBeLessThanOrEqual(1);
    }
  };
  // The values here fit the control on one line at the Inspector's minimum
  // width, so the control's own growth is not what is measured.
  const read = await layout();
  const value = fieldRow(analyst).locator("[data-inspector-field-value]");
  const savedBox = await value.boundingBox();

  // Copy and Edit are icon targets that keep their names and tooltips. Their
  // column holds no label: two dense targets and the gap between them. Each
  // sits on the value's line as a labelled command would.
  const actions = fieldRow(analyst).locator("[data-inspector-field-actions]");
  const actionBoxes = [];
  for (const [name, icon] of [
    ["Copy Analyst", "copy_value"],
    ["Edit Analyst", "edit_field"],
  ] as const) {
    const command = actions.getByRole("button", { name, exact: true });
    await expect(command).toHaveAttribute("title", name);
    await expect(command).toHaveText("");
    await expect(command.locator(`[data-icon="${icon}"]`)).toBeVisible();
    const box = await command.boundingBox();
    if (!box) throw new Error(`Missing ${name}`);
    expect(box.width, name).toBeGreaterThanOrEqual(28);
    expect(box.height, name).toBeGreaterThanOrEqual(28);
    actionBoxes.push(box);
  }
  const actionGap = await actions.evaluate((element) =>
    Number.parseFloat(getComputedStyle(element).columnGap),
  );
  const actionColumn = await actions.boundingBox();
  expect(actionColumn?.width).toBeLessThanOrEqual(2 * 28 + actionGap + 0.5);
  const valueLine = await value.evaluate((element) => {
    const range = document.createRange();
    range.selectNodeContents(element);
    const [line] = range.getClientRects();
    if (!line) throw new Error("Missing the value's text");
    return line.top + line.height / 2;
  });
  for (const box of actionBoxes)
    expect(Math.abs(box.y + box.height / 2 - valueLine)).toBeLessThanOrEqual(1);

  // One activation attaches the control in the value's place: the label
  // stays, nothing below moves, and no title claims an unsaved change.
  await fieldRow(analyst)
    .getByRole("button", { name: "Edit Analyst", exact: true })
    .click();
  await expect(control(analyst)).toBeFocused();
  await expect(control(analyst)).toHaveValue("Ana Li");
  await expect(editor("Analyst editor")).toBeVisible();
  await expect(inspector.getByText(/Unsaved change/)).toHaveCount(0);
  await expect(value.locator("[data-inspector-saved-text]")).toHaveCount(0);
  const controlBox = await control(analyst).boundingBox();
  if (!savedBox || !controlBox) throw new Error("Missing value geometry");
  expect(Math.abs(controlBox.x - savedBox.x)).toBeLessThanOrEqual(1);
  expect(Math.abs(controlBox.y - savedBox.y)).toBeLessThanOrEqual(8);
  await expectUnmoved(read, "editor attached");
  // The command to save comes with the unsaved change (Design §12.7): an
  // editor whose draft equals the saved value offers no Update, and Enter
  // has nothing to send. The write count below holds it to that.
  await expect(update).toHaveCount(0);
  await page.keyboard.press("Enter");
  await expect(control(analyst)).toBeFocused();

  // The title and the accepted value appear once the draft differs. Enter
  // sends exactly one write, and the saved row sits where the read row did.
  await control(analyst).press("End");
  await page.keyboard.type(" Jr");
  const unsaved = editor("Unsaved change: Analyst");
  await expect(unsaved).toBeVisible();
  await expect(
    unsaved.locator("[data-inspector-accepted-value]"),
  ).toContainText("Ana Li");
  await expect(
    unsaved.getByRole("button", { name: "Discard draft", exact: true }),
  ).toBeVisible();
  // An attached editor is the cue for its own work: its draft adds no
  // attention entry, and the control stays where it was.
  const attention = inspector.getByText(
    /Unsaved draft|Saving change|Saved change needs refresh/,
  );
  const controlMoved = async () => {
    const box = await control(analyst).boundingBox();
    if (!box) throw new Error("Missing the control");
    return Math.round(Math.abs(box.y - controlBox.y));
  };
  await expect(attention).toHaveCount(0);
  expect(await controlMoved()).toBeLessThanOrEqual(1);
  expect(writes).toEqual([]);
  await page.keyboard.press("Enter");
  await expect(editor("Analyst editor")).toBeVisible();
  await expect(control(analyst)).toHaveValue("Ana Li Jr");
  expect(writes).toEqual([[{ field_key: analyst, value: "Ana Li Jr" }]]);
  await expect(attention).toHaveCount(0);
  expect(await controlMoved()).toBeLessThanOrEqual(1);
  // The accepted write's notice stays with the attached editor until it is
  // dismissed. It is one line: the outcome and its dismiss command, without
  // the record and the field that the row names.
  const notice = editor("Analyst editor").getByRole("region", {
    name: "Inspector changes",
  });
  const dismiss = notice.getByRole("button", {
    name: "Dismiss change notice: Analyst",
    exact: true,
  });
  await expect(dismiss).toHaveAttribute(
    "title",
    "Dismiss change notice: Analyst",
  );
  await expect(dismiss).toHaveText("");
  await expect(dismiss.locator('[data-icon="close"]')).toBeVisible();
  await expect(notice).toContainText("Change saved.");
  await expect(notice).not.toContainText(/Analyst|version/);
  await expect(notice.locator("[data-row-version]")).toHaveAttribute(
    "data-row-version",
    "2",
  );
  const noticeBox = await notice.boundingBox();
  const dismissBox = await dismiss.boundingBox();
  if (!noticeBox || !dismissBox) throw new Error("Missing the notice");
  // One line: the command's height and the notice's own padding.
  expect(noticeBox.height).toBeLessThanOrEqual(dismissBox.height + 10);
  // Without the notice the saved row is the read row again.
  await dismiss.click();
  await expectUnmoved(read, "saved with the editor attached");
  await control(analyst).focus();
  await page.keyboard.press("Escape");
  await expect(
    fieldRow(analyst).getByRole("button", {
      name: "Edit Analyst",
      exact: true,
    }),
  ).toBeFocused();
  await expect(value).toContainText("Ana Li Jr");
  await expectUnmoved(read, "saved and closed");

  // A compact value keeps its line breaks: Alt+Enter inserts one, Shift+Enter
  // does nothing, Enter submits exactly, and a later edit leaves it in place.
  await page.keyboard.press("Enter");
  await expect(control(analyst)).toBeFocused();
  // The second and later saves here leave their notice with the editor.
  await control(analyst).press("End");
  await page.keyboard.press("Alt+Enter");
  await page.keyboard.type("second line");
  await page.keyboard.press("Shift+Enter");
  await expect(control(analyst)).toHaveValue("Ana Li Jr\nsecond line");
  expect(writes).toHaveLength(1);
  await expect(update).toBeEnabled();
  await page.keyboard.press("Enter");
  await expect(editor("Analyst editor")).toBeVisible();
  expect(writes[1]).toEqual([
    { field_key: analyst, value: "Ana Li Jr\nsecond line" },
  ]);
  await page.keyboard.press("Escape");
  await page.keyboard.press("Enter");
  await expect(control(analyst)).toHaveValue("Ana Li Jr\nsecond line");
  await control(analyst).press("Control+End");
  await page.keyboard.type("!");
  await expect(update).toBeEnabled();
  await page.keyboard.press("Enter");
  await expect(editor("Analyst editor")).toBeVisible();
  expect(writes[2]).toEqual([
    { field_key: analyst, value: "Ana Li Jr\nsecond line!" },
  ]);
  await page.keyboard.press("Escape");

  // A narrative row keeps Enter for its text; Ctrl/Cmd+Enter submits.
  await fieldRow(synopsis)
    .getByRole("button", { name: "Edit Activity Synopsis", exact: true })
    .click();
  await expect(control(synopsis)).toBeFocused();
  await control(synopsis).press("Control+End");
  await page.keyboard.press("Enter");
  await page.keyboard.type("more");
  await expect(control(synopsis)).toHaveValue("Accepted synopsis\nmore");
  await expect(editor("Unsaved change: Activity Synopsis")).toBeVisible();
  expect(writes).toHaveLength(3);
  await page.keyboard.press("Control+Enter");
  await expect(editor("Activity Synopsis editor")).toBeVisible();
  expect(writes).toHaveLength(4);
  expect(writes[3]).toEqual([
    { field_key: synopsis, value: "Accepted synopsis\nmore" },
  ]);
  await page.keyboard.press("Escape");

  // An edit changes only what was edited: a Windows line ending elsewhere
  // in the value is submitted as it was stored.
  await fieldRow(source)
    .getByRole("button", { name: "Edit Data Source", exact: true })
    .click();
  await expect(control(source)).toBeFocused();
  await expect(control(source)).toHaveValue("Accepted\nsource");
  await control(source).press("Control+End");
  await page.keyboard.type("!");
  await page.keyboard.press("Enter");
  await expect(editor("Data Source editor")).toBeVisible();
  expect(writes[4]).toEqual([
    { field_key: source, value: "Accepted\r\nsource!" },
  ]);

  // Closing an editor with its draft unsaved hands the cue to attention.
  await page.keyboard.press("Escape");
  await fieldRow(analyst)
    .getByRole("button", { name: "Edit Analyst", exact: true })
    .click();
  await control(analyst).press("Control+End");
  await page.keyboard.type("?");
  await expect(editor("Unsaved change: Analyst")).toBeVisible();
  await expect(attention).toHaveCount(0);
  await page.keyboard.press("Escape");
  await expect(
    inspector.getByText("Unsaved draft: Analyst").first(),
  ).toBeVisible();

  // Update sits with the unsaved change, below the control. The control,
  // its Clear command and Close editor fill the control's line: no other
  // command has room on it, at the Inspector's least width and in wider
  // windows.
  await fieldRow(analyst)
    .getByRole("button", { name: "Resume draft for Analyst", exact: true })
    .click();
  const resumed = editor("Unsaved change: Analyst");
  await expect(resumed).toBeVisible();
  const close = resumed.getByRole("button", {
    name: "Close editor for Analyst",
    exact: true,
  });
  const clear = resumed.getByRole("button", {
    name: "Clear Analyst",
    exact: true,
  });
  const design = cartularyDesignPresentation.inspector;
  const height =
    page.viewportSize()?.height ?? design.referenceViewport.height_px;
  for (const width of [design.referenceViewport.width_px, 1440, 1920]) {
    await viewportSettlesAt(page, { width, height });
    await expect(async () => {
      const [group, input, erase, command, submit, aside] = await Promise.all([
        resumed.boundingBox(),
        control(analyst).boundingBox(),
        clear.boundingBox(),
        close.boundingBox(),
        update.boundingBox(),
        inspector.boundingBox(),
      ]);
      if (!group || !input || !erase || !command || !submit || !aside)
        throw new Error("Missing the editor's geometry");
      if (width === design.referenceViewport.width_px)
        expect(aside.width).toBe(design.referenceViewport.inspector_width_px);
      const room = design.fieldActionMinSizePx;
      expect(input.x - group.x, "before the control").toBeLessThan(room);
      expect(
        erase.x - (input.x + input.width),
        "between the control and Clear",
      ).toBeLessThan(room);
      expect(
        command.x - (erase.x + erase.width),
        "between Clear and Close editor",
      ).toBeLessThan(room);
      expect(
        group.x + group.width - (command.x + command.width),
        "after Close editor",
      ).toBeLessThan(room);
      expect(command.y, "Close editor on the control's line").toBeLessThan(
        input.y + input.height,
      );
      expect(submit.y, "Update below the control").toBeGreaterThanOrEqual(
        input.y + input.height - 1,
      );
    }).toPass();
  }
});

test("Inspector acknowledged refresh recovery preserves newer grid focus and never dispatches another patch", async ({
  page,
}) => {
  const f = await fixture(page),
    input = await editField(page, f.view, "host.location");
  let release: () => void = () => {},
    committed = false,
    failRefresh = true,
    count = 0;
  await installOwnedRoute(
    page,
    `**/api/v1/records/${f.first.record_id}`,
    async (route) => {
      if (route.request().method() !== "PATCH") {
        await route.continue();
        return;
      }
      count++;
      const response = await route.fetch();
      expect(response.ok()).toBeTruthy();
      committed = true;
      const heldResponse = responseBarrier(page);
      release = heldResponse.release;
      if (!(await awaitResponseBarrier(route, heldResponse.promise))) return;
      await route.fulfill({ response });
    },
  );
  await installOwnedRoute(page, `**/views/${f.view}/query`, async (route) => {
    if (committed && failRefresh) await route.abort("failed");
    else await route.continue();
  });
  await input.fill("Accepted location");
  await page.getByTestId(genericEditSubmitTestId(f.view)).click();
  await expect.poll(() => committed).toBeTruthy();
  await page.getByTestId(workbookInspectorCloseButtonTestId(f.view)).click();
  const id = rowCellTestId(f.second.record_id, "host.display_name");
  await scrollGridTargetIntoView({ page, surface: f.view, targetTestId: id });
  const cell = page
    .getByTestId(id)
    .locator("xpath=ancestor::*[@role='gridcell'][1]");
  await activateCommittedGridCell(cell);
  release();
  const recovery = page.getByRole("button", {
    name: "Refresh saved change",
    exact: true,
  });
  await expect(recovery).toBeVisible();
  await expect(cell).toBeFocused();
  await expect(page.getByTestId(workbookFocusAnchorTestId())).toHaveText(
    `${f.view}:${f.second.record_id}:host.display_name`,
  );
  await expect(
    page.getByTestId(workbookInspectorCloseButtonTestId(f.view)),
  ).toHaveCount(0);
  failRefresh = false;
  await recovery.click();
  await expect(recovery).toHaveCount(0);
  expect(count).toBe(1);
  expect(await fetchRecordHistoryCount(page, f.first.record_id)).toBe(2);
});

test("a11y.inspector retained editing and recovery remain named keyboard reachable and bounded in narrow layouts", async ({
  page,
}, info) => {
  const f = await fixture(page),
    input = await editField(page, f.view, "host.location");
  await input.fill("Keyboard retained location");
  await page.getByTestId(workbookInspectorCloseButtonTestId(f.view)).click();
  await page.getByTestId(workbookInspectorToggleTestId(f.view)).click();
  const resume = page.getByRole("button", {
    name: "Resume draft for Location",
    exact: true,
  });
  await resume.focus();
  await resume.press("Enter");
  await expect(input).toBeFocused();
  await expect(input).toHaveValue("Keyboard retained location");
  await page.emulateMedia({ reducedMotion: "reduce" });
  for (const [width, zoom] of [
    [1280, 1],
    [320, 1],
    [1280, 2],
  ] as const) {
    await viewportSettlesAt(page, { width, height: 720 });
    await page.evaluate((zoom) => {
      document.documentElement.style.zoom = String(zoom);
      if (zoom > 1) {
        document.body.style.lineHeight = "1.5";
        document.body.style.letterSpacing = "0.12em";
        document.body.style.wordSpacing = "0.16em";
      }
    }, zoom);
    await input.scrollIntoViewIfNeeded();
    await input.focus();
    await expect(input).toBeFocused();
    await expect(input).toBeInViewport({ ratio: 1 });
    await expect(
      page.getByRole("button", { name: "Discard draft", exact: true }),
    ).toHaveAccessibleName("Discard draft");
    await info.attach(`inspector-edit-${width}-${zoom}`, {
      body: await page.screenshot({ animations: "disabled", caret: "hide" }),
      contentType: "image/png",
    });
  }
  await info.attach("inspector-edit-accessibility-tree", {
    body: await page.getByTestId(entityInspectorTestId("host")).ariaSnapshot(),
    contentType: "text/plain",
  });
});

test("Existing Task reference queries stage typed Timeline filters and ordering before explicit link update", async ({
  page,
  testActor,
}) => {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("RTQ"),
    "Existing Task Timeline query",
  );
  const task = await createViewRow(page, incident, taskRequestsViewSchemaId, {
    client_txn_id: uniqueTxn("rtq-task"),
    "task.title": "Link evidence-backed activity",
    "task.task_kind": "question",
    "task.owner_user_id": testActor.user_id,
  });
  const evidence = await createUploadedEvidenceFixture(page, incident, {
    body: Buffer.from("Synthetic collected source for candidate filtering."),
    contentType: "text/plain",
    filename: "candidate-source.txt",
    title: "Collected source",
    collectorPartyText: "Test analyst",
    requestedAt: "2026-04-18T15:06:12Z",
    txnPrefix: "rtq-evidence",
  });
  const rows = [];
  for (const title of [
    "Selected outside filter",
    "Older evidence",
    "Newer evidence",
  ]) {
    rows.push(
      await createViewRow(page, incident, timelineViewSchemaId, {
        client_txn_id: uniqueTxn("rtq-timeline"),
        "timeline.activity_synopsis_text": title,
      }),
    );
  }
  const [outside, older, newer] = rows;
  if (!outside || !older || !newer)
    throw new Error("Missing Timeline query fixture");
  for (const row of [older, newer]) {
    await patchRecord(page, row.record_id, {
      base_row_version: row.row_version,
      client_txn_id: uniqueTxn("rtq-link"),
      view_schema_id: timelineViewSchemaId,
      changes: [
        {
          field_key: "timeline.attached_evidence_ids",
          action_payload: {
            kind: "collection_actions_v1",
            actions: [
              { op: "add_record_ref", linked_record_id: evidence.record_id },
            ],
          },
        },
      ],
    });
  }
  const reads: Record<string, unknown>[] = [],
    canonical: Record<string, unknown>[] = [],
    writes: unknown[] = [];
  await installOwnedRoute(
    page,
    `**/views/${timelineViewSchemaId}/query`,
    async (route) => {
      reads.push(route.request().postDataJSON());
      const response = await route.fetch();
      canonical.push((await response.json()).meta.query);
      await route.fulfill({ response });
    },
  );
  await installOwnedRoute(
    page,
    `**/records/${task.record_id}`,
    async (route) => {
      if (route.request().method() === "PATCH")
        writes.push(route.request().postDataJSON());
      await route.continue();
    },
  );
  await page.goto(
    `/?incident_id=${incident}&view_schema_id=${taskRequestsViewSchemaId}`,
  );
  await openGenericInspectorForRecord(
    page,
    taskRequestsViewSchemaId,
    task.record_id,
  );
  await page
    .getByTestId(
      workbookInspectorPanelTestId(taskRequestsViewSchemaId, "relationships"),
    )
    .getByRole("button", { name: "Manage Linked Records", exact: true })
    .click();
  const input = page.getByTestId(
    genericEditValueTestId(taskRequestsViewSchemaId),
  );
  const choose = page
    .getByTestId(
      workbookInspectorPanelTestId(taskRequestsViewSchemaId, "details"),
    )
    .getByRole("button", { name: "Choose linked records", exact: true });
  await choose.focus();
  await choose.press("Enter");
  const popup = page.getByRole("dialog", {
    name: "Choose linked records",
    exact: true,
  });
  await popup
    .getByLabel("Reference surface")
    .selectOption(timelineViewSchemaId);
  const candidates = popup.getByRole("group", {
    name: "Linked Records candidates",
  });
  await expect(candidates.getByRole("checkbox")).toHaveCount(3);
  await activateCandidateIdentities(candidates, `record:${outside.record_id}`);
  const summary = popup.locator("summary");
  await summary.focus();
  await summary.press("Enter");
  const beforeQuery = reads.length;
  await popup
    .getByLabel("Linked Records filter field")
    .selectOption("timeline.has_evidence");
  await popup.getByLabel("Linked Records filter value").selectOption("true");
  await popup
    .getByLabel("Linked Records order")
    .selectOption("timeline.edited_at:desc");
  await popup.getByRole("button", { name: "Add filter", exact: true }).click();
  expect(reads).toHaveLength(beforeQuery);
  const apply = popup.getByRole("button", {
    name: "Apply candidate query",
    exact: true,
  });
  await apply.focus();
  await apply.press("Enter");
  await expect(candidates.getByRole("checkbox")).toHaveCount(2);
  expect(reads.at(-1)?.filters).toEqual([
    { field_key: "timeline.has_evidence", op: "eq", arg: { value: true } },
  ]);
  expect(reads.at(-1)?.sort).toEqual([
    { field_key: "timeline.edited_at", direction: "desc" },
  ]);
  expect(reads.at(-1)?.cursor_token).toBeUndefined();
  expect(canonical.at(-1)?.filters).toEqual(reads.at(-1)?.filters);
  expect(canonical.at(-1)?.sort).toEqual(
    expect.arrayContaining([
      { field_key: "timeline.edited_at", direction: "desc" },
    ]),
  );
  expect(
    await candidates
      .getByRole("checkbox")
      .evaluateAll((options) =>
        options.map((option) => (option as HTMLInputElement).value),
      ),
  ).toEqual([`record:${newer.record_id}`, `record:${older.record_id}`]);
  await expect(apply).toBeFocused();
  await expect(
    popup.getByRole("button", {
      name: "Remove selected Selected outside filter",
      exact: true,
    }),
  ).toBeVisible();
  await expect(input).toHaveValue("");
  expect(writes).toHaveLength(0);
  await activateCandidateIdentities(candidates, [
    `record:${newer.record_id}`,
    `record:${older.record_id}`,
  ]);
  await popup
    .getByRole("button", { name: "Use selection", exact: true })
    .click();
  const selected = [outside.record_id, newer.record_id, older.record_id];
  await expect(input).toHaveValue(selected.join("\n"));
  expect(writes).toHaveLength(0);
  await choose.click();
  await popup
    .getByRole("button", { name: "Cancel references", exact: true })
    .press("Escape");
  await expect(input).toBeFocused();
  await expect(input).toHaveValue(selected.join("\n"));
  await page
    .getByTestId(genericEditSubmitTestId(taskRequestsViewSchemaId))
    .click();
  await expect(
    page
      .getByRole("region", { name: "Inspector changes" })
      .locator('[data-row-version="2"]'),
  ).toBeVisible();
  expect(writes).toHaveLength(1);
  expect(writes[0]).toMatchObject({
    changes: [
      {
        field_key: "task.linked_record_ids",
        action_payload: {
          kind: "collection_actions_v1",
          actions: selected.map((linked_record_id) => ({
            op: "add_record_ref",
            linked_record_id,
          })),
        },
      },
    ],
  });
  const saved = (
    await queryViewRows(page, incident, taskRequestsViewSchemaId)
  ).find((row) => row.record_id === task.record_id);
  const links = saved?.cells["task.linked_record_ids"]?.value as {
    items: { item_ref: string }[];
  };
  expect(links.items.map((item) => item.item_ref).sort()).toEqual(
    selected.map((id) => `record_ref:${id}`).sort(),
  );
});

test("Reference selection reaches later real targets and retains staged choices through source and refresh failures", async ({
  page,
  testActor,
}) => {
  test.setTimeout(180_000);
  const taskView = taskRequestsViewSchemaId,
    noteView = notesViewSchemaId,
    indicatorView = indicatorsViewSchemaId;
  const incident = await createIncident(
    page,
    uniqueIncidentKey("RSR"),
    "Reference selection recovery",
  );
  const task = await createViewRow(page, incident, taskView, {
    client_txn_id: uniqueTxn("rsr-task"),
    "task.title": "Reference owner",
    "task.task_kind": "question",
    "task.owner_user_id": testActor.user_id,
  });
  const notes = [];
  for (let offset = 0; offset < 105; offset += 5) {
    notes.push(
      ...(await Promise.all(
        Array.from({ length: 5 }, (_, index) =>
          createViewRow(page, incident, noteView, {
            client_txn_id: uniqueTxn("rsr-note"),
            "note.title": `Reference ${String(offset + index).padStart(3, "0")}`,
          }),
        ),
      )),
    );
  }
  const indicator = await createViewRow(page, incident, indicatorView, {
    client_txn_id: uniqueTxn("rsr-indicator"),
    "indicator.display_value": "reference.example",
    "indicator.indicator_type": "domain_name",
    "indicator.value_kind": "atomic",
  });
  const retained = notes[0];
  if (!retained) throw new Error("Missing retained Note");
  let initialFailure = true,
    continuationFailure = true,
    refreshFailure = false;
  const reads: Record<string, unknown>[] = [],
    writes: Record<string, unknown>[] = [];
  await installOwnedRoute(page, `**/views/${noteView}/query`, async (route) => {
    const body = route.request().postDataJSON();
    reads.push(body);
    if (!body.cursor_token && initialFailure) {
      initialFailure = false;
      return route.abort("failed");
    }
    if (body.cursor_token && continuationFailure) {
      continuationFailure = false;
      return route.abort("failed");
    }
    await route.continue();
  });
  await installOwnedRoute(page, `**/views/${taskView}/query`, (route) =>
    refreshFailure ? route.abort("failed") : route.continue(),
  );
  await installOwnedRoute(
    page,
    `**/api/v1/records/${task.record_id}`,
    async (route) => {
      if (route.request().method() !== "PATCH") return route.continue();
      writes.push(route.request().postDataJSON());
      const response = await route.fetch();
      expect(response.ok()).toBe(true);
      refreshFailure = true;
      await route.fulfill({ response });
    },
  );
  await page.goto(`/?incident_id=${incident}&view_schema_id=${taskView}`);
  await openGenericInspectorForRecord(page, taskView, task.record_id);
  const input = await editField(page, taskView, "task.linked_record_ids");
  await input.fill(retained.record_id);
  const choose = page
    .getByTestId(workbookInspectorPanelTestId(taskView, "details"))
    .getByRole("button", { name: "Choose linked records", exact: true });
  await choose.focus();
  await choose.press("Enter");
  const popup = page.getByRole("dialog", {
    name: "Choose linked records",
    exact: true,
  });
  await popup.getByLabel("Reference surface").selectOption(noteView);
  await expect(popup.getByRole("alert")).toContainText("could not be loaded");
  await expect(input).toHaveValue(retained.record_id);
  await popup
    .getByRole("button", { name: "Retry references", exact: true })
    .click();
  await expect(popup).toContainText("100 candidates on this page.");
  const list = popup.getByRole("group", {
    name: "Linked Records candidates",
  });
  const first = await list.getByRole("checkbox").first().getAttribute("value");
  if (!first) throw new Error("Missing page one candidate");
  const selectedOnPage = () =>
    list.evaluate((element) =>
      Array.from(
        element.querySelectorAll<HTMLInputElement>('input[type="checkbox"]'),
      )
        .filter((input) => input.checked)
        .map((input) => input.value),
    );
  await activateCandidateIdentities(list, [...(await selectedOnPage()), first]);
  const next = popup.getByRole("button", { name: "Next", exact: true });
  await next.focus();
  await next.press("Enter");
  await expect(popup.getByRole("alert")).toContainText(
    "page loaded before is still shown",
  );
  await expect(next).toBeFocused();
  await expect(list.getByRole("checkbox")).toHaveCount(100);
  const retry = popup.getByRole("button", {
    name: "Retry references",
    exact: true,
  });
  await retry.focus();
  await retry.press("Space");
  await expect(popup).toContainText("5 candidates on this page.");
  // Retry leaves once its read succeeds, and the candidates take its focus.
  await expect(retry).toHaveCount(0);
  await expect(list.getByRole("checkbox").first()).toBeFocused();
  await expect(
    popup.getByRole("navigation", { name: /candidate pages$/u }),
  ).toContainText("Page 2");
  const later = await list.getByRole("checkbox").last().getAttribute("value");
  if (!later) throw new Error("Missing later candidate");
  await activateCandidateIdentities(list, [...(await selectedOnPage()), later]);
  await popup
    .getByText("Linked Records ordering and filters", { exact: true })
    .click();
  await popup
    .getByLabel("Linked Records filter field")
    .selectOption("note.created_by_user_id");
  const beforeFilter = reads.length;
  await popup
    .getByLabel("Linked Records filter value")
    .fill("00000000-0000-4000-8000-000000000999");
  expect(reads).toHaveLength(beforeFilter);
  await popup.getByRole("button", { name: "Add filter", exact: true }).click();
  await popup
    .getByRole("button", { name: "Apply candidate query", exact: true })
    .click();
  await expect(popup).toContainText("No candidates match this query.");
  await popup.getByLabel("Linked Records filter value").fill(testActor.user_id);
  await popup.getByRole("button", { name: "Add filter", exact: true }).click();
  await popup
    .getByRole("button", { name: "Apply candidate query", exact: true })
    .click();
  await expect(popup).toContainText("100 candidates on this page.");
  await expect(list.getByRole("checkbox")).toHaveCount(100);
  const surface = popup.getByLabel("Reference surface");
  await surface.focus();
  await surface.selectOption(indicatorView);
  await expect(surface).toBeFocused();
  await expect(list.getByRole("checkbox")).toHaveCount(1);
  await activateCandidateIdentities(list, `record:${indicator.record_id}`);
  expect(writes).toHaveLength(0);
  await expect(input).toHaveValue(retained.record_id);
  await popup
    .getByRole("button", { name: "Use selection", exact: true })
    .click();
  const selected = (await input.inputValue()).split("\n");
  expect(selected).toContain(retained.record_id);
  expect(selected).toContain(first.replace("record:", ""));
  expect(selected).toContain(later.replace("record:", ""));
  expect(selected).toContain(indicator.record_id);
  expect(writes).toHaveLength(0);
  await choose.click();
  await popup
    .getByRole("button", { name: "Cancel references", exact: true })
    .click();
  expect((await input.inputValue()).split("\n")).toEqual(selected);
  await page.getByTestId(genericEditSubmitTestId(taskView)).click();
  await expect(
    page
      .getByRole("region", { name: "Inspector changes" })
      .locator("[data-row-version]"),
  ).toBeVisible();
  expect(writes).toHaveLength(1);
  expect(writes[0]?.changes).toEqual([
    {
      field_key: "task.linked_record_ids",
      action_payload: {
        kind: "collection_actions_v1",
        actions: selected.map((linked_record_id) => ({
          op: "add_record_ref",
          linked_record_id,
        })),
      },
    },
  ]);
  // A separate candidate retry after the acknowledgement is still read-only.
  await choose.click();
  await popup.getByLabel("Reference surface").selectOption(noteView);
  await expect(popup).toContainText("100 candidates on this page.");
  await popup.getByRole("button", { name: "Next", exact: true }).click();
  await expect(popup).toContainText("5 candidates on this page.");
  await popup
    .getByRole("button", { name: "Cancel references", exact: true })
    .click();
  expect(writes).toHaveLength(1);
  expect(reads.length).toBeLessThanOrEqual(10);
  refreshFailure = false;
  // At its field the notice's command names the field.
  const refreshSaved = page.getByRole("button", {
    name: `Refresh saved change: ${requireViewContract(taskView).fieldMap["task.linked_record_ids"]?.label}`,
    exact: true,
  });
  await refreshSaved.click();
  await expect(refreshSaved).toHaveCount(0);
  expect(writes).toHaveLength(1);
  const saved = (await queryViewRows(page, incident, taskView)).find(
    (row) => row.record_id === task.record_id,
  );
  const value = saved?.cells["task.linked_record_ids"]?.value as {
    items: { item_ref: string }[];
  };
  expect(value.items).toHaveLength(selected.length);
  await page
    .getByRole("combobox", { name: "Collection edit action" })
    .selectOption("remove");
  const removal = page.getByTestId(genericEditValueTestId(taskView));
  const itemRef = await removal.locator("option").first().getAttribute("value");
  expect(value.items.map((item) => item.item_ref)).toContain(itemRef);
  if (!itemRef) throw new Error("Missing removal item_ref");
  await removal.selectOption(itemRef);
  const removalAccepted = page.waitForResponse(
    (response) =>
      response.request().method() === "PATCH" &&
      response.url().endsWith(`/records/${task.record_id}`),
  );
  await page.getByTestId(genericEditSubmitTestId(taskView)).click();
  expect((await removalAccepted).ok()).toBe(true);
  await expect(
    page
      .getByRole("region", { name: "Inspector changes" })
      .locator('[data-row-version="3"]'),
  ).toBeVisible();
  await expect.poll(() => writes.length).toBe(2);
  expect(writes[1]?.changes).toEqual([
    {
      field_key: "task.linked_record_ids",
      action_payload: {
        kind: "collection_actions_v1",
        actions: [{ op: "remove_record_ref", item_ref: itemRef }],
      },
    },
  ]);
});

test("a11y.references native popup preserves keyboard focus and fits narrow zoomed and spaced layouts", async ({
  page,
}, info) => {
  const f = await fixture(page, evidenceViewSchemaId);
  await createViewRow(page, f.incident, partiesViewSchemaId, {
    client_txn_id: uniqueTxn("rsr-a11y"),
    "party.display_name": "Keyboard accessible Party",
    "party.party_kind": "person",
  });
  const input = await editField(page, f.view, "evidence.source_party_id");
  await page.emulateMedia({ reducedMotion: "reduce" });
  for (const [width, zoom] of [
    [1280, 1],
    [390, 1],
    [1280, 2],
  ] as const) {
    await viewportSettlesAt(page, { width, height: 720 });
    await page.evaluate((zoom) => {
      document.documentElement.style.zoom = String(zoom);
      document.body.style.lineHeight = "1.5";
      document.body.style.letterSpacing = "0.12em";
      document.body.style.wordSpacing = "0.16em";
    }, zoom);
    const trigger = page
      .getByTestId(workbookInspectorPanelTestId(f.view, "details"))
      .getByRole("button", { name: "Choose source party", exact: true });
    await trigger.scrollIntoViewIfNeeded();
    await trigger.focus();
    await trigger.press("Enter");
    const popup = page.getByRole("dialog", {
      name: "Choose source party",
      exact: true,
    });
    await expect(popup).toContainText("1 candidate.");
    expect(
      await popup.evaluate((element) => element.matches(":popover-open")),
    ).toBe(true);
    await expect(popup).toBeInViewport({ ratio: 1 });
    const list = popup.getByRole("listbox", {
      name: "Source Party candidates",
    });
    await list.focus();
    await expect(list).toBeFocused();
    const cancel = popup.getByRole("button", {
      name: "Cancel references",
      exact: true,
    });
    await cancel.focus();
    await cancel.press("Tab");
    expect(
      await popup.evaluate((element) =>
        element.contains(document.activeElement),
      ),
    ).toBe(true);
    await info.attach(`reference-picker-${width}-${zoom}`, {
      body: await page.screenshot({ animations: "disabled", caret: "hide" }),
      contentType: "image/png",
    });
    await info.attach(`reference-picker-tree-${width}-${zoom}`, {
      body: await popup.ariaSnapshot(),
      contentType: "text/plain",
    });
    await page.keyboard.press("Escape");
    await expect(popup).toHaveCount(0);
    await expect(input).toBeFocused();
  }
});

test("Ordinary reference picker restores focus after keyboard removal of its sole staged Party", async ({
  page,
}) => {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("RKR"),
    "Reference keyboard removal",
  );
  const evidence = await createViewRow(page, incident, evidenceViewSchemaId, {
    client_txn_id: uniqueTxn("rkr-evidence"),
    "evidence.title": "Collector focus evidence",
  });
  await createViewRow(page, incident, partiesViewSchemaId, {
    client_txn_id: uniqueTxn("rkr-party"),
    "party.display_name": "Collector focus Party",
    "party.party_kind": "person",
  });
  const writes: Record<string, unknown>[] = [];
  await installOwnedRoute(
    page,
    `**/api/v1/records/${evidence.record_id}`,
    (route) => {
      if (route.request().method() === "PATCH")
        writes.push(route.request().postDataJSON());
      return route.continue();
    },
  );
  for (const [width, key] of [
    [1440, "Enter"],
    [1024, "Space"],
  ] as const) {
    await viewportSettlesAt(page, {
      width,
      height: width === 1440 ? 900 : 720,
    });
    await page.goto(
      `/?incident_id=${incident}&view_schema_id=${evidenceViewSchemaId}`,
    );
    await openGenericInspectorForRecord(
      page,
      evidenceViewSchemaId,
      evidence.record_id,
    );
    const input = await editField(
      page,
      evidenceViewSchemaId,
      "evidence.collector_party_id",
    );
    const trigger = page
      .getByTestId(
        workbookInspectorPanelTestId(evidenceViewSchemaId, "details"),
      )
      .getByRole("button", {
        name: "Choose collector party",
        exact: true,
      });
    await trigger.focus();
    await page.keyboard.press("Enter");
    const popup = page.getByRole("dialog", {
      name: "Choose collector party",
      exact: true,
    });
    const candidates = popup.getByRole("listbox", {
      name: "Collector Party candidates",
    });
    await expect(candidates).toBeVisible();
    await candidates.focus();
    await page.keyboard.press("ArrowDown");
    const remove = popup.getByRole("button", { name: /^Remove selected / });
    await expect(remove).toHaveCount(1);
    await page.keyboard.press("Tab");
    await expect(remove).toBeFocused();
    const scrollBefore = await page.evaluate((selector) => {
      const grid = document.querySelector<HTMLElement>(selector);
      return {
        pageX: window.scrollX,
        pageY: window.scrollY,
        gridX: grid?.scrollLeft ?? 0,
        gridY: grid?.scrollTop ?? 0,
      };
    }, gridScrollportSelector());
    await page.keyboard.press(key);
    await expect(remove).toHaveCount(0);
    await expect(candidates).toBeFocused();
    await expect(input).toHaveValue("");
    expect(
      await page.evaluate((selector) => {
        const grid = document.querySelector<HTMLElement>(selector);
        return {
          pageX: window.scrollX,
          pageY: window.scrollY,
          gridX: grid?.scrollLeft ?? 0,
          gridY: grid?.scrollTop ?? 0,
        };
      }, gridScrollportSelector()),
    ).toEqual(scrollBefore);
    expect(writes).toHaveLength(0);
    await page.keyboard.press("Escape");
    await expect(popup).toHaveCount(0);
    await expect(input).toBeFocused();
    expect(writes).toHaveLength(0);
  }
});

test("Reference target deletion merge and membership removal preserve exact choices and owner admission", async ({
  page,
  testActor,
  testActorRequest,
}) => {
  const f = await fixture(page, evidenceViewSchemaId);
  const partyView = partiesViewSchemaId,
    taskView = taskRequestsViewSchemaId;
  const party = await createViewRow(page, f.incident, partyView, {
    client_txn_id: uniqueTxn("rsr-deleted-party"),
    "party.display_name": "Chosen before deletion",
    "party.party_kind": "person",
  });
  const input = await editField(page, f.view, "evidence.source_party_id");
  const panel = page.getByTestId(
    workbookInspectorPanelTestId(f.view, "details"),
  );
  await panel.getByRole("button", { name: "Choose source party" }).click();
  const picker = page.getByRole("dialog", { name: "Choose source party" });
  const candidates = picker.getByRole("listbox", {
    name: "Source Party candidates",
  });
  // A select that lists its options takes its block size from its rows
  // (Design §12.5): the list shows every row its `size` names.
  const list = await candidates.evaluate((element: HTMLSelectElement) => {
    const row = element.options[0]?.getBoundingClientRect().height ?? 0;
    return {
      rows: element.size,
      shown: row > 0 ? Math.floor((element.clientHeight + 1) / row) : 0,
    };
  });
  expect(list.rows).toBeGreaterThan(1);
  expect(list.shown, "rows the candidates list shows").toBeGreaterThanOrEqual(
    list.rows,
  );
  await candidates.selectOption(`party:${party.record_id}`);
  await picker.getByRole("button", { name: "Use selection" }).click();
  const deleted = await publicHttpOperation({
    operationID: "deleteRecord",
    pathParameters: { record_id: party.record_id },
    body: {
      base_row_version: 1,
      client_txn_id: uniqueTxn("rsr-delete-target"),
      reason: "Reference eligibility evidence",
    },
    headers: await csrfHeaders(page),
    request: atJsonOrigin(page.request, apiBase),
  });
  expect(deleted.ok).toBe(true);
  const response = page.waitForResponse(
    (response) =>
      response.request().method() === "PATCH" &&
      response.url().endsWith(`/records/${f.first.record_id}`),
  );
  await page.getByTestId(genericEditSubmitTestId(f.view)).click();
  expect((await response).ok()).toBe(false);
  await expect(input).toHaveValue(party.record_id);
  await panel.getByRole("button", { name: "Choose source party" }).click();
  await expect(picker).toContainText("No candidates match this query.");
  await expect(picker).toContainText("Chosen before deletion");
  await picker.getByRole("button", { name: "Cancel references" }).click();
  await expect(input).toHaveValue(party.record_id);
  const task = await createViewRow(page, f.incident, taskView, {
    client_txn_id: uniqueTxn("rsr-member-task"),
    "task.title": "Member target",
    "task.task_kind": "question",
    "task.owner_user_id": testActor.user_id,
  });
  const member = await createIncidentMemberUser(page, f.incident, {
    email: uniqueEmail("rsr-membership"),
    display_name: "Selected incident member",
    initial_password: "ReferenceMembership1!",
    role: "editor",
    is_deployment_admin: false,
    mfa_required: false,
  });
  await switchOrdinarySheet(page, taskView);
  await openGenericInspectorForRecord(page, taskView, task.record_id);
  const owner = await editField(page, taskView, "task.owner_user_id");
  const taskPanel = page.getByTestId(
    workbookInspectorPanelTestId(taskView, "details"),
  );
  await taskPanel
    .getByRole("button", { name: "Choose owner", exact: true })
    .click();
  const members = page.getByRole("dialog", {
    name: "Choose owner",
    exact: true,
  });
  await members
    .getByRole("listbox", { name: "Owner candidates" })
    .selectOption(`incident_member:${member.user_id}`);
  await members.getByRole("button", { name: "Use selection" }).click();
  expect(
    (
      await testActorRequest.delete(
        `/api/v1/incidents/${f.incident}/memberships/${member.user_id}`,
        { data: { base_membership_version: 1 } },
      )
    ).status(),
  ).toBe(204);
  const rejected = page.waitForResponse(
    (response) =>
      response.request().method() === "PATCH" &&
      response.url().endsWith(`/records/${task.record_id}`),
  );
  await page.getByTestId(genericEditSubmitTestId(taskView)).click();
  expect((await rejected).ok()).toBe(false);
  await expect(owner).toHaveValue(member.user_id);
  await taskPanel
    .getByRole("button", { name: "Choose owner", exact: true })
    .click();
  await expect(
    members.getByRole("option", { name: new RegExp(member.user_id) }),
  ).toHaveCount(0);
  await expect(members).toContainText("Selected incident member");
  await members.getByRole("button", { name: "Cancel references" }).click();
  await expect(owner).toHaveValue(member.user_id);
  const loser = await createViewRow(page, f.incident, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("rsr-merge-loser"),
    "host.display_name": "Chosen before merge",
  });
  const survivor = await createViewRow(page, f.incident, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("rsr-merge-survivor"),
    "host.display_name": "Surviving target",
  });
  const linked = await editField(page, taskView, "task.linked_record_ids");
  await taskPanel
    .getByRole("button", { name: "Choose linked records", exact: true })
    .click();
  const records = page.getByRole("dialog", {
    name: "Choose linked records",
    exact: true,
  });
  await records.getByLabel("Reference surface").selectOption(hostsViewSchemaId);
  await records
    .getByRole("group", { name: "Linked Records candidates" })
    .locator(`input[value="record:${loser.record_id}"]`)
    .check();
  await records.getByRole("button", { name: "Use selection" }).click();
  const merged = await publicHttpOperation({
    operationID: "mergeEntityRecord",
    pathParameters: { survivor_record_id: survivor.record_id },
    body: {
      client_txn_id: uniqueTxn("rsr-merge"),
      loser_record_id: loser.record_id,
      loser_base_row_version: 1,
      survivor_base_row_version: 1,
      reason: "Reference target merge evidence",
    },
    headers: await csrfHeaders(page),
    request: atJsonOrigin(page.request, apiBase),
  });
  expect(merged.ok).toBe(true);
  await taskPanel
    .getByRole("button", { name: "Choose linked records", exact: true })
    .click();
  await expect(records).toContainText("1 candidate.");
  await expect(
    records.getByRole("checkbox", { name: new RegExp(loser.record_id) }),
  ).toHaveCount(0);
  await expect(records).toContainText("Chosen before merge");
  await records.getByRole("button", { name: "Cancel references" }).click();
  await expect(linked).toHaveValue(loser.record_id);
  const mergeResult = page.waitForResponse(
    (response) =>
      response.request().method() === "PATCH" &&
      response.url().endsWith(`/records/${task.record_id}`),
  );
  await page.getByTestId(genericEditSubmitTestId(taskView)).click();
  const mergeResponse = await mergeResult;
  // The request names the exact record chosen before the merge. A fresh link
  // to a merged Host is rejected as a link to a soft-deleted record is (Core 02
  // REQ-02-273): the editor keeps the choice and nothing is linked.
  expect(
    mergeResponse.request().postDataJSON().changes[0].action_payload.actions,
  ).toEqual([{ op: "add_record_ref", linked_record_id: loser.record_id }]);
  expect(mergeResponse.status()).toBe(400);
  const rejection = (await mergeResponse.json()) as {
    error: { code: string; details: { field: string; reason_code: string } };
  };
  expect(rejection.error.code).toBe("invalid_mutation_payload");
  expect(rejection.error.details).toMatchObject({
    field: "task.linked_record_ids",
    reason_code: "invalid_value",
  });
  await expect(linked).toHaveValue(loser.record_id);
  const savedTask = (await queryViewRows(page, f.incident, taskView)).find(
    (row) => row.record_id === task.record_id,
  );
  expect(savedTask).toBeDefined();
  const links = savedTask?.cells["task.linked_record_ids"]?.value as
    | { items: { item_ref: string }[] }
    | null
    | undefined;
  expect((links?.items ?? []).map((item) => item.item_ref)).toEqual([]);
});
