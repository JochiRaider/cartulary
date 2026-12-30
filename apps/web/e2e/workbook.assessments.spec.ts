import type { ViewRow } from "@cartulary/protocol-ts/http";
import {
  applyFilterChip,
  removeFilterChip,
  scrollGridCellIntoView,
} from "@cartulary/test-utils/grid";
import {
  assessmentCreateControlTestId,
  assessmentCreatePanelTestId,
  gridRowTestId,
  rowCellTestId,
  workbookAddRowButtonTestId,
  workbookInspectorFeatureActionTestId,
  workbookInspectorToggleTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import {
  assessmentsViewSchemaId,
  hostsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import { expect, test } from "./fixtures";
import {
  createAssessmentViaUI,
  expectAssessmentGridOrder,
  waitForAssessmentCreate,
} from "./support/assessments/fixtures";
import { csrfHeaders } from "./support/auth/browserSession";
import { createIncident } from "./support/incidents/fixtures";
import { apiBase } from "./support/runtime/configuration";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { observePageRequests } from "./support/runtime/observations";
import { installIncidentSocketMonitor } from "./support/transport/incidentSocket";
import { expectCommandNamesItsOpening } from "./support/workbook/commandNaming";
import { fetchFullRecordHistory } from "./support/workbook/history";
import {
  createViewRow,
  queryViewRows,
  readWorkbookMutation,
} from "./support/workbook/query";
import { openGenericInspectorForRecord } from "./support/workbook/rowMutations";

test("creates append-only assessment history through the workbook UI", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("WORKBOOK-ASSESSMENTS"),
    "Record relationships assessment workbook E2E",
  );
  const subject = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("assessment-host"),
    "host.display_name": "Assessment Host",
    "host.hostname": "assessment-host.example.test",
  });
  const support = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("assessment-support"),
    "timeline.activity_synopsis_text": "Assessment support event",
  });

  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(
      assessmentsViewSchemaId,
    )}`,
  );
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await page
    .getByTestId(workbookAddRowButtonTestId(assessmentsViewSchemaId))
    .click();
  await expect(page.getByTestId(assessmentCreatePanelTestId())).toBeVisible();
  await expect(
    page
      .getByTestId(assessmentCreateControlTestId("subject"))
      .getByRole("radio", { checked: true }),
  ).toHaveCount(0);

  type AssessmentState =
    | "cleared"
    | "confirmed"
    | "disproven"
    | "suspected"
    | "unknown";
  const assessmentEntries: Array<{
    state: AssessmentState;
    band: string;
    assessedAt: string;
    supportRefs: string[];
  }> = [
    {
      state: "unknown",
      band: "unset",
      assessedAt: "2026-04-24T10:00:00Z",
      supportRefs: [],
    },
    {
      state: "suspected",
      band: "low",
      assessedAt: "2026-04-24T11:00:00Z",
      supportRefs: [],
    },
    {
      state: "confirmed",
      band: "medium",
      assessedAt: "2026-04-24T12:00:00Z",
      supportRefs: [support.record_id],
    },
    {
      state: "disproven",
      band: "medium",
      assessedAt: "2026-04-24T13:00:00Z",
      supportRefs: [],
    },
    {
      state: "cleared",
      band: "high",
      assessedAt: "2026-04-24T14:00:00Z",
      supportRefs: [],
    },
  ];
  const created = {} as Record<AssessmentState, ViewRow>;
  for (const entry of assessmentEntries) {
    created[entry.state] = await createAssessmentViaUI(page, {
      subjectRecordId: subject.record_id,
      assessedAt: entry.assessedAt,
      confidenceBand: entry.band,
      rationale: `Assessment ${entry.state} rationale.`,
      state: entry.state,
      supportRecordIds: entry.supportRefs,
    });
  }

  await expectAssessmentGridOrder(page, [
    created.cleared.record_id,
    created.disproven.record_id,
    created.confirmed.record_id,
    created.suspected.record_id,
    created.unknown.record_id,
  ]);

  await expect(
    page.getByTestId(
      rowCellTestId(created.unknown.record_id, "assessment.confidence_band"),
    ),
  ).toHaveText("unset");
  await expect(
    page.getByTestId(
      rowCellTestId(created.suspected.record_id, "assessment.confidence_band"),
    ),
  ).toHaveText("low");
  await expect(
    page.getByTestId(
      rowCellTestId(created.confirmed.record_id, "assessment.confidence_band"),
    ),
  ).toHaveText("medium");
  await expect(
    page.getByTestId(
      rowCellTestId(created.cleared.record_id, "assessment.confidence_band"),
    ),
  ).toHaveText("high");
  await scrollGridCellIntoView({
    cellKey: "assessment.supporting_link_count",
    page,
    recordId: created.confirmed.record_id,
    surface: assessmentsViewSchemaId,
  });
  await expect(
    page.getByTestId(
      rowCellTestId(
        created.confirmed.record_id,
        "assessment.supporting_link_count",
      ),
    ),
  ).toHaveText("1");

  await applyFilterChip(
    page,
    assessmentsViewSchemaId,
    "assessment.confidence_band",
    "high",
  );
  await expectAssessmentGridOrder(page, [created.cleared.record_id]);
  await removeFilterChip(
    page,
    assessmentsViewSchemaId,
    "assessment.confidence_band",
  );
  await expectAssessmentGridOrder(page, [
    created.cleared.record_id,
    created.disproven.record_id,
    created.confirmed.record_id,
    created.suspected.record_id,
    created.unknown.record_id,
  ]);

  await applyFilterChip(
    page,
    assessmentsViewSchemaId,
    "assessment.assessment_state",
    "disproven",
  );
  await expectAssessmentGridOrder(page, [created.disproven.record_id]);
  await removeFilterChip(
    page,
    assessmentsViewSchemaId,
    "assessment.assessment_state",
  );
  await applyFilterChip(
    page,
    assessmentsViewSchemaId,
    "assessment.assessment_state",
    "cleared",
  );
  await expectAssessmentGridOrder(page, [created.cleared.record_id]);
});

test("appends a subject-only follow-on while preserving keyboard selection", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("WORKBOOK-ASSESSMENT-FOLLOW-ON"),
    "Assessment follow-on workbook E2E",
  );
  const subject = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("assessment-follow-on-host"),
    "host.display_name": "Follow-on Host",
    "host.hostname": "assessment-follow-on.example.test",
  });
  const original = await createViewRow(
    page,
    incidentId,
    assessmentsViewSchemaId,
    {
      client_txn_id: uniqueTxn("assessment-original"),
      "assessment.subject_ref": subject.record_id,
      "assessment.subject_type": "host",
      "assessment.assessment_state": "confirmed",
      "assessment.confidence_score": 85,
      "assessment.rationale": "Original assessment rationale.",
      "assessment.assessed_at": "2026-04-24T12:00:00Z",
    },
  );

  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(
      assessmentsViewSchemaId,
    )}`,
  );
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await page
    .getByTestId(
      rowCellTestId(original.record_id, "assessment.assessment_state"),
    )
    .click();
  const originalRow = page.getByTestId(
    gridRowTestId(assessmentsViewSchemaId, original.record_id),
  );
  await expect(originalRow).toHaveAttribute("data-inspector-active", "true");

  const originalHistory = await fetchFullRecordHistory(
    page,
    original.record_id,
  );
  await applyFilterChip(
    page,
    assessmentsViewSchemaId,
    "assessment.assessment_state",
    "confirmed",
  );
  const inspectorToggle = page.getByTestId(
    workbookInspectorToggleTestId(assessmentsViewSchemaId),
  );
  const followOnAction = page.getByTestId(
    workbookInspectorFeatureActionTestId(
      assessmentsViewSchemaId,
      "create_related.assessment",
    ),
  );
  await inspectorToggle.click();
  await followOnAction.click();
  await expect(
    page
      .getByTestId(assessmentCreateControlTestId("subject"))
      .locator(`input[value="${subject.record_id}"]`),
  ).toBeChecked();
  await expect(
    page.getByTestId(assessmentCreateControlTestId("subject-type")),
  ).toHaveValue("host");
  await expect(
    page.getByTestId(assessmentCreateControlTestId("state")),
  ).toHaveValue("unknown");
  await expect(
    page.getByTestId(assessmentCreateControlTestId("confidence-band")),
  ).toHaveValue("unset");
  await expect(
    page.getByTestId(assessmentCreateControlTestId("rationale")),
  ).toHaveValue("");
  await expect(
    page.getByTestId(assessmentCreateControlTestId("assessed-at")),
  ).toHaveValue("");
  await expect(
    page.getByRole("region", { name: "Assessment supporting records" }),
  ).toContainText("No supporting records selected.");

  await page
    .getByTestId(assessmentCreateControlTestId("rationale"))
    .fill("Cancelled draft.");
  await page.keyboard.press("Escape");
  await expect(page.getByTestId(assessmentCreatePanelTestId())).toHaveCount(0);
  await expect(inspectorToggle).toBeFocused();
  await expect(originalRow).toHaveAttribute("data-inspector-active", "true");

  await inspectorToggle.click();
  await page
    .getByRole("button", { name: "Resume assessment draft", exact: true })
    .click();
  await expect(
    page.getByTestId(assessmentCreateControlTestId("rationale")),
  ).toHaveValue("Cancelled draft.");
  await page
    .getByRole("button", { name: "Discard assessment draft", exact: true })
    .click();
  await followOnAction.click();
  await page
    .getByTestId(assessmentCreateControlTestId("state"))
    .selectOption("suspected");
  await page
    .getByTestId(assessmentCreateControlTestId("rationale"))
    .fill("Fresh follow-on rationale.");
  const createResponsePromise = waitForAssessmentCreate(page);
  await page.getByTestId(assessmentCreateControlTestId("submit")).click();
  const createResponse = await createResponsePromise;
  expect(createResponse.request().postDataJSON()).toMatchObject({
    "assessment.subject_ref": subject.record_id,
    "assessment.subject_type": "host",
    "assessment.assessment_state": "suspected",
    "assessment.confidence_score": null,
    "assessment.rationale": "Fresh follow-on rationale.",
  });
  expect(createResponse.request().postDataJSON()).not.toHaveProperty(
    "assessment.assessed_at",
  );
  expect(createResponse.request().postDataJSON()).not.toHaveProperty(
    "assessment.support_refs",
  );
  expect(createResponse.request().postDataJSON()).not.toHaveProperty(
    "supersedes",
  );
  const createEnvelope = (await createResponse.json()) as {
    data: { row: ViewRow };
  };
  expect(createEnvelope.data.row.record_id).not.toBe(original.record_id);
  await expectAssessmentGridOrder(page, [original.record_id]);
  expect(await fetchFullRecordHistory(page, original.record_id)).toEqual(
    originalHistory,
  );
  await removeFilterChip(
    page,
    assessmentsViewSchemaId,
    "assessment.assessment_state",
  );
  await expect(
    page.getByTestId(
      gridRowTestId(assessmentsViewSchemaId, createEnvelope.data.row.record_id),
    ),
  ).toBeVisible();
  await expect(originalRow).toHaveAttribute("data-inspector-active", "true");
});

test("assessment workflow keeps invalid timestamp drafts local", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("ASSESSMENT-WORKFLOW"),
    "Workbook inspector assessment-workflow assessment workflow",
  );
  const fixtureSocket = installIncidentSocketMonitor(page, incidentId);
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(
      assessmentsViewSchemaId,
    )}`,
  );
  await fixtureSocket.waitForAcceptedSocket();
  const subjectA = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("e905-host-a"),
    "host.display_name": "Workbook inspector Assessment Host A",
    "host.hostname": "workbook_interaction-assessment-a.example.test",
  });
  const subjectB = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("e905-host-b"),
    "host.display_name": "Workbook inspector Assessment Host B",
    "host.hostname": "workbook_interaction-assessment-b.example.test",
  });
  const support = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("e905-support"),
    "timeline.activity_synopsis_text":
      "Workbook inspector assessment support event",
  });

  // Commit does not establish collaboration publication. Finish fixture effects
  // before opening a draft whose selected candidates require explicit review
  // after a relevant record_changed observation.
  for (const row of [subjectA, subjectB, support]) {
    await fixtureSocket.waitForMessage("record_changed", {
      matches: (message) =>
        message.payload.record_id === row.record_id &&
        message.payload.row_version === row.row_version,
    });
  }
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await page
    .getByTestId(workbookAddRowButtonTestId(assessmentsViewSchemaId))
    .click();
  await expect(page.getByTestId(assessmentCreatePanelTestId())).toBeVisible();
  await expect(
    page
      .getByTestId(assessmentCreateControlTestId("subject"))
      .getByRole("radio", { checked: true }),
  ).toHaveCount(0);
  await page
    .getByTestId(assessmentCreateControlTestId("subject"))
    .locator(`input[type="radio"][value="${subjectA.record_id}"]`)
    .check();

  const invalidTimestamp = "2026-04-24 12:00:00";
  await page
    .getByRole("button", { name: "Choose support", exact: true })
    .click();
  await page
    .getByTestId(assessmentCreateControlTestId("support-refs"))
    .locator(`input[type="checkbox"][value="${support.record_id}"]`)
    .check();
  await page
    .getByRole("button", { name: "Apply support selection", exact: true })
    .click();
  await page
    .getByTestId(assessmentCreateControlTestId("state"))
    .selectOption("confirmed");
  await page
    .getByTestId(assessmentCreateControlTestId("confidence-band"))
    .selectOption("high");
  await page
    .getByTestId(assessmentCreateControlTestId("rationale"))
    .fill("Invalid timestamp must remain a draft.");
  await page
    .getByTestId(assessmentCreateControlTestId("assessed-at"))
    .fill(invalidTimestamp);
  const assessmentWrites: string[] = [];
  observePageRequests(page, (request) => {
    if (
      request.method() === "POST" &&
      request.url().endsWith(`/views/${assessmentsViewSchemaId}/rows`)
    )
      assessmentWrites.push(request.postData() ?? "");
  });
  await page.getByTestId(assessmentCreateControlTestId("submit")).click();
  await expect(
    page.getByTestId(assessmentCreateControlTestId("message")),
  ).toContainText("Enter a timestamp with a time zone");
  expect(assessmentWrites).toEqual([]);
  await expect(
    page.getByTestId(assessmentCreateControlTestId("assessed-at")),
  ).toHaveValue(invalidTimestamp);
  expect(
    await queryViewRows(page, incidentId, assessmentsViewSchemaId),
  ).toHaveLength(0);
  await expect(
    page
      .getByTestId(assessmentCreateControlTestId("subject"))
      .locator(`input[type="radio"][value="${subjectA.record_id}"]`),
  ).toBeChecked();
  await expect(
    page.getByTestId(assessmentCreateControlTestId("state")),
  ).toHaveValue("confirmed");
  await expect(
    page.getByTestId(assessmentCreateControlTestId("confidence-band")),
  ).toHaveValue("high");
  await expect(
    page.getByTestId(assessmentCreateControlTestId("rationale")),
  ).toHaveValue("Invalid timestamp must remain a draft.");
  await expect(
    page
      .getByRole("region", { name: "Assessment supporting records" })
      .getByRole("listitem"),
  ).toHaveText(["Workbook inspector assessment support event"]);

  // Correct only the rejected field: the successful request must preserve the
  // selected subject, support and remaining draft values.
  await page
    .getByTestId(assessmentCreateControlTestId("assessed-at"))
    .fill("2026-04-24T12:00:00Z");
  const correctedResponsePromise = waitForAssessmentCreate(page);
  await page.getByTestId(assessmentCreateControlTestId("submit")).click();
  const correctedResponse = await correctedResponsePromise;
  expect(correctedResponse.request().postDataJSON()).toEqual({
    client_txn_id: expect.any(String),
    "assessment.subject_ref": subjectA.record_id,
    "assessment.subject_type": "host",
    "assessment.assessment_state": "confirmed",
    "assessment.confidence_score": 85,
    "assessment.rationale": "Invalid timestamp must remain a draft.",
    "assessment.assessed_at": "2026-04-24T12:00:00Z",
    "assessment.support_refs": {
      kind: "collection_actions_v1",
      actions: [{ op: "add_record_ref", linked_record_id: support.record_id }],
    },
  });
  const corrected = await readWorkbookMutation(
    correctedResponse,
    "createViewRow",
  );
  const createdConfirmed = corrected.data.row;
  await expectAssessmentGridOrder(page, [createdConfirmed.record_id]);

  const createdDisproven = await createAssessmentViaUI(page, {
    subjectRecordId: subjectB.record_id,
    assessedAt: "2026-04-24T13:00:00Z",
    confidenceBand: "medium",
    rationale: "Workbook inspector disproven rationale.",
    state: "disproven",
    supportRecordIds: [],
  });
  await expectAssessmentGridOrder(page, [
    createdDisproven.record_id,
    createdConfirmed.record_id,
  ]);
  await scrollGridCellIntoView({
    cellKey: "assessment.subject_ref",
    page,
    recordId: createdDisproven.record_id,
    surface: assessmentsViewSchemaId,
  });
  await expect(
    page.getByTestId(
      rowCellTestId(createdDisproven.record_id, "assessment.subject_ref"),
    ),
  ).toHaveText("Workbook inspector Assessment Host B");

  // Core 01 REQ-01-191: a merge commits each Assessment it repoints as a
  // changed record. The session that appended this one is told of it and shows
  // the surviving subject without a reload.
  const mergeResponse = await page.request.post(
    `${apiBase}/api/v1/records/${subjectA.record_id}/merge`,
    {
      headers: await csrfHeaders(page),
      data: {
        loser_record_id: subjectB.record_id,
        survivor_base_row_version: subjectA.row_version,
        loser_base_row_version: subjectB.row_version,
        client_txn_id: uniqueTxn("e905-merge"),
        reason: "Assessment workflow subject merge",
      },
    },
  );
  expect(mergeResponse.ok()).toBeTruthy();
  await expect(
    page.getByTestId(
      rowCellTestId(createdDisproven.record_id, "assessment.subject_ref"),
    ),
  ).toHaveText("Workbook inspector Assessment Host A");
  // The inspector holds the newer of the queried row and the row this session
  // kept from its own append, so a follow-on starts from the surviving subject.
  await scrollGridCellIntoView({
    cellKey: "assessment.assessment_state",
    page,
    recordId: createdDisproven.record_id,
    surface: assessmentsViewSchemaId,
  });
  await page
    .getByTestId(
      rowCellTestId(createdDisproven.record_id, "assessment.assessment_state"),
    )
    .click();
  await expect(
    page.getByTestId(
      gridRowTestId(assessmentsViewSchemaId, createdDisproven.record_id),
    ),
  ).toHaveAttribute("data-inspector-active", "true");
  await page
    .getByTestId(
      workbookInspectorFeatureActionTestId(
        assessmentsViewSchemaId,
        "create_related.assessment",
      ),
    )
    .click();
  await expect(
    page
      .getByTestId(assessmentCreateControlTestId("subject"))
      .locator(`input[type="radio"][value="${subjectA.record_id}"]`),
  ).toBeChecked();
});

test("starts an assessment from a selected host, seeded with that host, and keeps the host selected", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("WORKBOOK-ASSESSMENT-FROM-HOST"),
    "Assessment from a host",
  );
  const host = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("assessed-host"),
    "host.display_name": "Assessed Host",
  });
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(
      hostsViewSchemaId,
    )}`,
  );
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await openGenericInspectorForRecord(page, hostsViewSchemaId, host.record_id);
  const inspector = page.locator(
    `aside[data-inspector-state="ready"][data-record-id="${host.record_id}"]`,
  );

  // The entry is a declared Workflow command of the host. It opens the
  // assessment form seeded with the host and its subject type only.
  await page
    .getByTestId(
      workbookInspectorFeatureActionTestId(
        hostsViewSchemaId,
        "create_related.assessment",
      ),
    )
    .click();
  await expect(
    inspector.getByTestId(assessmentCreateControlTestId("subject-type")),
  ).toHaveValue("host");
  // The command names the opening; the form's submit names the commit.
  await expectCommandNamesItsOpening(
    page,
    hostsViewSchemaId,
    "create_related.assessment",
  );
  await expect(
    inspector.getByTestId(assessmentCreateControlTestId("submit")),
  ).toHaveText("Create assessment");
  await expect(
    inspector.getByTestId(assessmentCreateControlTestId("state")),
  ).toHaveValue("unknown");
  await expect(
    inspector.getByTestId(assessmentCreateControlTestId("rationale")),
  ).toHaveValue("");
  await inspector
    .getByTestId(assessmentCreateControlTestId("state"))
    .selectOption("suspected");
  await inspector
    .getByTestId(assessmentCreateControlTestId("rationale"))
    .fill("Assessed from the host record.");
  const createResponsePromise = waitForAssessmentCreate(page);
  await inspector.getByTestId(assessmentCreateControlTestId("submit")).click();
  const createResponse = await createResponsePromise;
  expect(createResponse.request().postDataJSON()).toMatchObject({
    "assessment.subject_ref": host.record_id,
    "assessment.subject_type": "host",
    "assessment.assessment_state": "suspected",
    "assessment.rationale": "Assessed from the host record.",
  });
  expect(createResponse.request().postDataJSON()).not.toHaveProperty(
    "assessment.support_refs",
  );
  const created = await readWorkbookMutation(createResponse, "createViewRow");

  // Success keeps the host selected on its own surface.
  await expect(inspector).toBeVisible();
  await expect(
    page.getByTestId(gridRowTestId(hostsViewSchemaId, host.record_id)),
  ).toHaveAttribute("data-inspector-active", "true");
  const assessments = await queryViewRows(
    page,
    incidentId,
    assessmentsViewSchemaId,
  );
  expect(assessments.map((row) => row.record_id)).toEqual([
    created.data.row.record_id,
  ]);
  expect(assessments[0]?.cells["assessment.subject_type"]?.value).toBe("host");
});
