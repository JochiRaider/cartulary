import {
  changeGrouping,
  scrollGridCellIntoView,
  scrollGridTargetIntoView,
} from "@cartulary/test-utils/grid";
import {
  genericCreateFieldTestId,
  genericCreateSubmitTestId,
  genericEditSubmitTestId,
  genericEditValueTestId,
  gridGroupRowTestId,
  gridShellTestId,
  rowCellTestId,
  workbookGridEditorTestId,
  workbookInspectorPanelTestId,
  workbookInspectorToggleTestId,
} from "@cartulary/ui-contracts";
import {
  commLogViewSchemaId,
  decisionsViewSchemaId,
  evidenceViewSchemaId,
  findingsViewSchemaId,
  handoffViewSchemaId,
  investigativeQueriesViewSchemaId,
  lessonViewSchemaId,
  listViewContracts,
  notesViewSchemaId,
  partiesViewSchemaId,
  statusReviewViewSchemaId,
  taskRequestsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { createIncident } from "./support/incidents/fixtures";
import { createIncidentMemberUser } from "./support/incidents/memberships";
import { responseBarrier } from "./support/runtime/cleanup";
import {
  uniqueEmail,
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import {
  awaitResponseBarrier,
  installOwnedRoute,
} from "./support/transport/requestInterception";
import {
  committedGridCell,
  expectCellWriteMarker,
  expectCellWriteSettled,
  recordCellText,
} from "./support/workbook/cellWriteState";
import { createViewRow, waitForViewRowByCell } from "./support/workbook/query";
import {
  activateCandidateIdentities,
  openReferenceCandidates,
  selectReferenceCandidates,
} from "./support/workbook/references";
import {
  editGenericCell,
  openGenericInspectorForRecord,
} from "./support/workbook/rowMutations";

test("creates and edits required workbook mutation surfaces through typed generic controls", async ({
  page,
  testActor,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("GENERIC-WORKBOOK"),
    "Record relationships generic workbook mutation E2E",
  );
  const support = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("generic-support"),
    "timeline.activity_synopsis_text": "Generic surface support event",
  });

  for (const [schema, field] of [
    ["hosts", "host.display_name"],
    ["identities", "identity.display_name"],
    ["parties", "party.display_name"],
    ["task_requests", "task.title"],
    ["decisions", "decision.summary"],
    ["comm_log", "comm_log.comm_type"],
    ["handoff", "handoff.current_state_summary"],
    ["status_review", "status_review.current_state_summary"],
    ["lesson", "lesson.summary"],
    ["findings", "finding.statement"],
    ["investigative_queries", "investigative_query.platform"],
    ["forensic_keywords", "forensic_keyword.pattern"],
    ["evidence", "evidence.title"],
    ["indicators", "indicator.indicator_type"],
  ] as const) {
    await test.step(`ordinary discovery: ${schema}`, async () => {
      const view = `cartulary.view.${schema}.v1`;
      await page.goto(
        `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(view)}`,
      );
      await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
      await scrollGridTargetIntoView({
        page,
        surface: view,
        targetTestId: genericCreateFieldTestId(field),
      });
      await expect(
        page.getByTestId(genericCreateFieldTestId(field)),
      ).toHaveCount(1);
      await scrollGridTargetIntoView({
        page,
        surface: view,
        targetTestId: genericCreateSubmitTestId(view),
      });
      await expect(
        page.getByTestId(genericCreateSubmitTestId(view)),
      ).toHaveCount(1);
      if (schema !== "hosts" && schema !== "identities") {
        await page.getByTestId(workbookInspectorToggleTestId(view)).click();
        await expect(
          page
            .locator("[data-inspector-state]")
            .getByTestId(genericCreateSubmitTestId(view)),
        ).toBeVisible();
      }
    });
  }

  await openGenericSurface(page, incidentId, partiesViewSchemaId, "Parties");
  await expectGenericCreateMinimum(page, partiesViewSchemaId, "Display Name");
  await setGenericCreateField(page, "party.display_name", "Browser Party");
  await setGenericCreateField(page, "party.party_kind", "organization");
  await page
    .getByTestId(genericCreateSubmitTestId(partiesViewSchemaId))
    .click();
  const party = await waitForViewRowByCell(
    page,
    incidentId,
    partiesViewSchemaId,
    "party.display_name",
    "Browser Party",
  );
  await editGenericCell(
    page,
    partiesViewSchemaId,
    party.record_id,
    "party.primary_email",
    "ir@example.test",
  );
  await expect(
    page.getByTestId(rowCellTestId(party.record_id, "party.primary_email")),
  ).toHaveText("ir@example.test");

  await openGenericSurface(page, incidentId, notesViewSchemaId, "Notes");
  await expect(
    page.getByTestId(gridShellTestId(notesViewSchemaId)),
  ).toBeVisible();
  await expectGenericCreateMinimum(page, notesViewSchemaId, "Title or Body");
  await setGenericCreateField(page, "note.title", "Browser note");
  await setGenericCreateField(
    page,
    "note.body",
    "Created from generic workbook UI",
  );
  await setGenericCreateField(page, "note.tags", "browser");
  await page.getByTestId(genericCreateSubmitTestId(notesViewSchemaId)).click();
  const note = await waitForViewRowByCell(
    page,
    incidentId,
    notesViewSchemaId,
    "note.title",
    "Browser note",
  );
  await expect(
    page.getByTestId(rowCellTestId(note.record_id, "note.title")),
  ).toHaveText("Browser note");
  await editGenericCell(
    page,
    notesViewSchemaId,
    note.record_id,
    "note.body",
    "Updated browser note",
  );
  await expect(
    page.getByTestId(rowCellTestId(note.record_id, "note.body")),
  ).toHaveText("Updated browser note");

  await openGenericSurface(
    page,
    incidentId,
    decisionsViewSchemaId,
    "Decisions",
  );
  await expect(
    page.getByTestId(gridShellTestId(decisionsViewSchemaId)),
  ).toBeVisible();
  await expectGenericCreateMinimum(
    page,
    decisionsViewSchemaId,
    "Summary and Decision Type",
  );
  await setGenericCreateField(page, "decision.summary", "Browser decision");
  await setGenericCreateField(page, "decision.decision_type", "containment");
  await setGenericCreateField(
    page,
    "decision.rationale",
    "Generic UI decision rationale.",
  );
  await waitForReferenceCandidate(
    page,
    genericCreateFieldTestId("decision.support_refs"),
    support.record_id,
  );
  await selectReferenceCandidates(
    page,
    genericCreateFieldTestId("decision.support_refs"),
    support.record_id,
  );
  await page
    .getByTestId(genericCreateSubmitTestId(decisionsViewSchemaId))
    .click();
  const decision = await waitForViewRowByCell(
    page,
    incidentId,
    decisionsViewSchemaId,
    "decision.summary",
    "Browser decision",
  );
  // Selecting a reference scrolled the grid to its far-right column, so the
  // new row's leading cells lie outside the rendered window.
  await scrollGridCellIntoView({
    cellKey: "decision.status",
    page,
    recordId: decision.record_id,
    surface: decisionsViewSchemaId,
  });
  await expect(
    page.getByTestId(rowCellTestId(decision.record_id, "decision.status")),
  ).toHaveText("proposed");
  await editGenericCell(
    page,
    decisionsViewSchemaId,
    decision.record_id,
    "decision.summary",
    "Updated browser decision",
  );
  await expect(
    page.getByTestId(rowCellTestId(decision.record_id, "decision.summary")),
  ).toHaveText("Updated browser decision");

  await openGenericSurface(
    page,
    incidentId,
    taskRequestsViewSchemaId,
    "Task Requests",
  );
  await expect(
    page.getByTestId(gridShellTestId(taskRequestsViewSchemaId)),
  ).toBeVisible();
  await expectGenericCreateMinimum(page, taskRequestsViewSchemaId, "Title");
  await setGenericCreateField(page, "task.title", "Browser task");
  await setGenericCreateField(page, "task.task_kind", "collection");
  await waitForReferenceCandidate(
    page,
    genericCreateFieldTestId("task.decision_record_id"),
    decision.record_id,
  );
  await selectReferenceCandidates(
    page,
    genericCreateFieldTestId("task.decision_record_id"),
    decision.record_id,
  );
  await waitForReferenceCandidate(
    page,
    genericCreateFieldTestId("task.linked_record_ids"),
    support.record_id,
  );
  await selectReferenceCandidates(
    page,
    genericCreateFieldTestId("task.linked_record_ids"),
    support.record_id,
  );
  await page
    .getByTestId(genericCreateSubmitTestId(taskRequestsViewSchemaId))
    .click();
  const task = await waitForViewRowByCell(
    page,
    incidentId,
    taskRequestsViewSchemaId,
    "task.title",
    "Browser task",
  );
  for (const [cellKey, text] of [
    ["task.status", "open"],
    ["task.priority", "normal"],
  ] as const) {
    await scrollGridCellIntoView({
      cellKey,
      page,
      recordId: task.record_id,
      surface: taskRequestsViewSchemaId,
    });
    await expect(
      page.getByTestId(rowCellTestId(task.record_id, cellKey)),
    ).toHaveText(text);
  }
  await scrollGridCellIntoView({
    cellKey: "task.linked_record_count",
    page,
    recordId: task.record_id,
    surface: taskRequestsViewSchemaId,
  });
  await expect(
    page.getByTestId(rowCellTestId(task.record_id, "task.linked_record_count")),
  ).toHaveText("1");
  await editGenericCell(
    page,
    taskRequestsViewSchemaId,
    task.record_id,
    "task.title",
    "Updated browser task",
  );
  await scrollGridCellIntoView({
    cellKey: "task.title",
    page,
    recordId: task.record_id,
    surface: taskRequestsViewSchemaId,
  });
  await expect(
    page.getByTestId(rowCellTestId(task.record_id, "task.title")),
  ).toHaveText("Updated browser task");

  await openGenericSurface(page, incidentId, evidenceViewSchemaId, "Evidence");
  await expectGenericCreateMinimum(
    page,
    evidenceViewSchemaId,
    "Evidence needs",
  );
  await setGenericCreateField(page, "evidence.title", "Browser evidence");
  await setGenericCreateField(page, "evidence.storage_ref", "slot/browser");
  await waitForReferenceCandidate(
    page,
    genericCreateFieldTestId("evidence.collector_party_id"),
    party.record_id,
  );
  await selectReferenceCandidates(
    page,
    genericCreateFieldTestId("evidence.collector_party_id"),
    party.record_id,
  );
  await page
    .getByTestId(genericCreateSubmitTestId(evidenceViewSchemaId))
    .click();
  const evidence = await waitForViewRowByCell(
    page,
    incidentId,
    evidenceViewSchemaId,
    "evidence.title",
    "Browser evidence",
  );
  await expect(
    page.getByTestId(rowCellTestId(evidence.record_id, "evidence.storage_ref")),
  ).toHaveText("slot/browser");

  await openGenericSurface(
    page,
    incidentId,
    commLogViewSchemaId,
    "Communications Log",
  );
  await expectGenericCreateMinimum(page, commLogViewSchemaId, "Type");
  await setGenericCreateField(page, "comm_log.comm_type", "briefing");
  await setGenericCreateField(page, "comm_log.audience", "leadership");
  await setGenericCreateField(page, "comm_log.channel_or_meeting", "Bridge");
  await setGenericCreateField(page, "comm_log.summary", "Browser comm log");
  await waitForReferenceCandidate(
    page,
    genericCreateFieldTestId("comm_log.audience_party_ids"),
    party.record_id,
  );
  await selectReferenceCandidates(
    page,
    genericCreateFieldTestId("comm_log.audience_party_ids"),
    party.record_id,
  );
  await page
    .getByTestId(genericCreateSubmitTestId(commLogViewSchemaId))
    .click();
  const commLog = await waitForViewRowByCell(
    page,
    incidentId,
    commLogViewSchemaId,
    "comm_log.summary",
    "Browser comm log",
  );
  await editGenericCell(
    page,
    commLogViewSchemaId,
    commLog.record_id,
    "comm_log.summary",
    "Updated browser comm log",
  );
  await expect(
    page.getByTestId(rowCellTestId(commLog.record_id, "comm_log.summary")),
  ).toHaveText("Updated browser comm log");

  await openGenericSurface(page, incidentId, handoffViewSchemaId, "Handoff");
  await expectGenericCreateMinimum(page, handoffViewSchemaId, "Current State");
  await setGenericCreateField(
    page,
    "handoff.current_state_summary",
    "Browser handoff",
  );
  await setGenericCreateField(
    page,
    "handoff.incoming_owner_user_id",
    testActor.user_id,
  );
  await waitForReferenceCandidate(
    page,
    genericCreateFieldTestId("handoff.open_task_ids"),
    task.record_id,
  );
  await selectReferenceCandidates(
    page,
    genericCreateFieldTestId("handoff.open_task_ids"),
    task.record_id,
  );
  await waitForReferenceCandidate(
    page,
    genericCreateFieldTestId("handoff.open_decision_ids"),
    decision.record_id,
  );
  await selectReferenceCandidates(
    page,
    genericCreateFieldTestId("handoff.open_decision_ids"),
    decision.record_id,
  );
  await setGenericCreateField(page, "handoff.open_risk_refs", "Browser risk");
  await page
    .getByTestId(genericCreateSubmitTestId(handoffViewSchemaId))
    .click();
  const handoff = await waitForViewRowByCell(
    page,
    incidentId,
    handoffViewSchemaId,
    "handoff.current_state_summary",
    "Browser handoff",
  );
  await expect(
    page.getByTestId(
      rowCellTestId(handoff.record_id, "handoff.current_state_summary"),
    ),
  ).toHaveText("Browser handoff");

  await openGenericSurface(
    page,
    incidentId,
    statusReviewViewSchemaId,
    "Status Review",
  );
  await expectGenericCreateMinimum(
    page,
    statusReviewViewSchemaId,
    "Current State",
  );
  await setGenericCreateField(
    page,
    "status_review.current_state_summary",
    "Browser status review",
  );
  await waitForReferenceCandidate(
    page,
    genericCreateFieldTestId("status_review.pending_evidence_ids"),
    evidence.record_id,
  );
  await selectReferenceCandidates(
    page,
    genericCreateFieldTestId("status_review.pending_evidence_ids"),
    evidence.record_id,
  );
  await setGenericCreateField(
    page,
    "status_review.blocked_task_ids",
    task.record_id,
  );
  await page
    .getByTestId(genericCreateSubmitTestId(statusReviewViewSchemaId))
    .click();
  const statusReview = await waitForViewRowByCell(
    page,
    incidentId,
    statusReviewViewSchemaId,
    "status_review.current_state_summary",
    "Browser status review",
  );
  await expect(
    page.getByTestId(
      rowCellTestId(
        statusReview.record_id,
        "status_review.current_state_summary",
      ),
    ),
  ).toHaveText("Browser status review");

  await openGenericSurface(page, incidentId, lessonViewSchemaId, "Lesson");
  await expectGenericCreateMinimum(page, lessonViewSchemaId, "Summary");
  await setGenericCreateField(page, "lesson.summary", "Browser lesson");
  await waitForReferenceCandidate(
    page,
    genericCreateFieldTestId("lesson.evidence_refs"),
    evidence.record_id,
  );
  await selectReferenceCandidates(
    page,
    genericCreateFieldTestId("lesson.evidence_refs"),
    evidence.record_id,
  );
  await setGenericCreateField(
    page,
    "lesson.follow_up_task_ids",
    task.record_id,
  );
  await page.getByTestId(genericCreateSubmitTestId(lessonViewSchemaId)).click();
  const lesson = await waitForViewRowByCell(
    page,
    incidentId,
    lessonViewSchemaId,
    "lesson.summary",
    "Browser lesson",
  );
  await editGenericCell(
    page,
    lessonViewSchemaId,
    lesson.record_id,
    "lesson.closure_state",
    "closed",
  );
  await expect(
    page.getByTestId(rowCellTestId(lesson.record_id, "lesson.closure_state")),
  ).toHaveText("closed");
});

async function openGenericSurface(
  page: Page,
  incidentId: string,
  viewSchemaId: string,
  heading: string,
) {
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(
      viewSchemaId,
    )}`,
  );
  void heading;
  await expect(page.getByTestId(gridShellTestId(viewSchemaId))).toBeVisible();
  await page.getByTestId(workbookInspectorToggleTestId(viewSchemaId)).click();
}

async function expectGenericCreateMinimum(
  page: Page,
  viewSchemaId: string,
  message: string,
) {
  await page.getByTestId(genericCreateSubmitTestId(viewSchemaId)).click();
  await expect(
    page.getByRole("alert").filter({ hasText: new RegExp(message, "iu") }),
  ).toContainText(new RegExp(message, "iu"));
}

async function setGenericCreateField(
  page: Page,
  fieldKey: string,
  value: string | string[],
) {
  const contract = listViewContracts().find(
    (contract) => contract.fieldMap[fieldKey],
  );
  if (!contract) throw new Error(`Missing create field ${fieldKey}`);
  const testId = genericCreateFieldTestId(fieldKey);
  // Returns at once when the field is already shown.
  await scrollGridTargetIntoView({
    page,
    surface: contract.viewSchemaId,
    targetTestId: testId,
  });
  const input = page.getByTestId(testId);
  const tagName = await input.evaluate((element) => element.tagName);
  if (tagName === "DIV") {
    // The chooser trigger only opens its picker.
    await input
      .getByRole("button", { name: /^Choose /u })
      .first()
      .click();
    const field = contract.fieldMap[fieldKey];
    const reference = input.getByRole("group", {
      name: field?.label ?? "",
      exact: true,
    });
    await activateCandidateIdentities(reference, value);
    await input
      .getByRole("button", { name: "Apply references", exact: true })
      .click();
    return;
  }
  if (tagName === "SELECT") {
    await input.selectOption(value);
    return;
  }
  await input.fill(Array.isArray(value) ? value.join("\n") : value);
}

async function waitForReferenceCandidate(
  page: Page,
  testId: string,
  value: string,
) {
  const contract = listViewContracts().find((contract) =>
    contract.fields.some(
      (field) => genericCreateFieldTestId(field.fieldKey) === testId,
    ),
  );
  if (!contract) throw new Error(`Missing create field ${testId}`);
  // A reference field can lie outside the rendered columns. Returns at once
  // when the field is already shown.
  await scrollGridTargetIntoView({
    page,
    surface: contract.viewSchemaId,
    targetTestId: testId,
  });
  const { candidates } = await openReferenceCandidates(page, testId, undefined);
  await expect(
    candidates.locator(`[value="${value}"], [value$=":${value}"]`),
  ).toHaveCount(1);
}

test("names the owner and the creator of a record in the grid the group headers and the inspector", async ({
  page,
  testActor,
  testActorRequest,
}) => {
  const actorName = "Playwright Test Actor";
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("USER-NAMES"),
    "Member names in the workbook",
  );
  const member = async (name: string) =>
    await createIncidentMemberUser(page, incidentId, {
      email: uniqueEmail("user-names"),
      display_name: name,
      initial_password: "MemberNames1!",
      role: "editor",
      is_deployment_admin: false,
      mfa_required: false,
    });
  const ada = await member("Ada Example");
  const departed = await member("mia Moved");
  const owner = "decision.owner_user_id";
  const decision = await createViewRow(
    page,
    incidentId,
    decisionsViewSchemaId,
    {
      client_txn_id: uniqueTxn("user-names-decision"),
      "decision.summary": "Contain the host",
      "decision.decision_type": "containment",
      "decision.rationale": "The host beacons",
    },
  );
  const findings: string[] = [];
  for (const user of [departed, ada, testActor]) {
    // The typed create body names no Findings field; the route accepts them.
    const finding: Record<string, string> = {
      "finding.statement": `Finding ${findings.length}`,
      "finding.owner_user_id": user.user_id,
    };
    const row = await createViewRow(page, incidentId, findingsViewSchemaId, {
      client_txn_id: uniqueTxn("user-names-finding"),
      ...finding,
    });
    findings.push(row.record_id);
  }
  const task = await createViewRow(page, incidentId, taskRequestsViewSchemaId, {
    client_txn_id: uniqueTxn("user-names-task"),
    "task.title": "Ask for the image",
    "task.task_kind": "question",
    "task.owner_user_id": departed.user_id,
  });
  // The create body names no field of a query either.
  const purpose: Record<string, string> = {
    "investigative_query.platform": "SQL",
    "investigative_query.purpose": "Find the beacons",
    "investigative_query.query_text": "select value",
  };
  const query = await createViewRow(
    page,
    incidentId,
    investigativeQueriesViewSchemaId,
    { client_txn_id: uniqueTxn("user-names-query"), ...purpose },
  );
  const saved = (view: string, field: string) =>
    page
      .getByTestId(workbookInspectorPanelTestId(view, "details"))
      .locator(
        `[data-inspector-saved-field="${field}"] [data-inspector-saved-text]`,
      );
  const open = async (view: string) => {
    await page.goto(`/?incident_id=${incidentId}&view_schema_id=${view}`);
    await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
  };
  const shown = async (view: string, recordId: string, field: string) => {
    await scrollGridCellIntoView({
      page,
      surface: view,
      recordId,
      cellKey: field,
    });
    return page.getByTestId(rowCellTestId(recordId, field));
  };

  // A field the analyst writes: the name shows before, during and after.
  await open(decisionsViewSchemaId);
  await openGenericInspectorForRecord(
    page,
    decisionsViewSchemaId,
    decision.record_id,
  );
  await expect(saved(decisionsViewSchemaId, owner)).toHaveText(actorName);
  await expect(
    await shown(decisionsViewSchemaId, decision.record_id, owner),
  ).toHaveText(actorName);
  await page.locator(`[data-inspector-edit-field="${owner}"]`).click();
  const chooser = await openReferenceCandidates(
    page,
    genericEditValueTestId(decisionsViewSchemaId),
  );
  await expect(chooser.picker).toContainText(actorName);
  await expect(chooser.picker).not.toContainText("label not loaded");
  await selectReferenceCandidates(
    page,
    genericEditValueTestId(decisionsViewSchemaId),
    ada.user_id,
  );
  const sent = responseBarrier(page);
  const answer = responseBarrier(page);
  const held = await installOwnedRoute(
    page,
    `**/api/v1/records/${decision.record_id}`,
    async (route) => {
      if (route.request().method() !== "PATCH") {
        await route.fallback();
        return;
      }
      sent.release();
      if (await awaitResponseBarrier(route, answer.promise))
        await route.continue();
    },
    () => {
      sent.cancel();
      answer.cancel();
    },
  );
  const texts = await recordCellText(page, decision.record_id, owner);
  await page
    .getByTestId(genericEditSubmitTestId(decisionsViewSchemaId))
    .click();
  await sent.promise;
  const cell = committedGridCell(page, decision.record_id, owner);
  await expectCellWriteMarker(cell, "pending");
  await expect(cell).toContainText("Ada Example");
  answer.release();
  await expectCellWriteSettled(cell);
  await page
    .getByRole("button", { name: "Close editor for Owner", exact: true })
    .click();
  await expect(saved(decisionsViewSchemaId, owner)).toHaveText("Ada Example");
  expect(await texts.stop()).toEqual([actorName, "Ada Example"]);
  await held.dispose();

  // A user who left the incident keeps their name, in the cell and at the head
  // of their group. Groups stand in the order of the names.
  expect(
    (
      await testActorRequest.delete(
        `/api/v1/incidents/${incidentId}/memberships/${departed.user_id}`,
        { data: { base_membership_version: 1 } },
      )
    ).status(),
  ).toBe(204);
  await open(findingsViewSchemaId);
  await expect(
    await shown(
      findingsViewSchemaId,
      findings[0] ?? "",
      "finding.owner_user_id",
    ),
  ).toHaveText("mia Moved");
  await changeGrouping(page, findingsViewSchemaId, "finding.owner_user_id");
  const heads = ["Ada Example", "mia Moved", actorName].map((name) =>
    page.getByTestId(
      gridGroupRowTestId(findingsViewSchemaId, "finding.owner_user_id", name),
    ),
  );
  const tops: number[] = [];
  for (const head of heads) {
    await expect(head).toBeVisible();
    tops.push((await head.boundingBox())?.y ?? Number.NaN);
  }
  expect(tops).toEqual([...tops].sort((left, right) => left - right));
  await expect(
    page.getByTestId(gridShellTestId(findingsViewSchemaId)),
  ).not.toContainText(departed.user_id);
  // Nobody can choose them again, and the editor of their cell names them.
  const editing = findings[0] ?? "";
  await (await shown(findingsViewSchemaId, editing, "finding.owner_user_id"))
    .locator("xpath=ancestor::*[@role='gridcell'][1]")
    .dblclick();
  await page
    .getByTestId(workbookGridEditorTestId(editing, "finding.owner_user_id"))
    .locator("xpath=ancestor::*[.//button][1]")
    .getByRole("button", { name: "Choose owner", exact: true })
    .click();
  const picker = page.getByRole("dialog", {
    name: "Choose owner",
    exact: true,
  });
  await expect(picker).toContainText("mia Moved");
  await expect(picker).not.toContainText("label not loaded");

  // So does the lifecycle editor of a Task.
  await open(taskRequestsViewSchemaId);
  await openGenericInspectorForRecord(
    page,
    taskRequestsViewSchemaId,
    task.record_id,
  );
  await expect(
    page
      .getByTestId("task-lifecycle-owner")
      .locator("xpath=ancestor::*[.//*[@role='status']][1]")
      .getByRole("status"),
  ).toHaveText("mia Moved");

  // A field nobody writes: the creator of a query.
  const creator = "investigative_query.created_by_user_id";
  await open(investigativeQueriesViewSchemaId);
  await openGenericInspectorForRecord(
    page,
    investigativeQueriesViewSchemaId,
    query.record_id,
  );
  await expect(saved(investigativeQueriesViewSchemaId, creator)).toHaveText(
    actorName,
  );
  await expect(
    await shown(investigativeQueriesViewSchemaId, query.record_id, creator),
  ).toHaveText(actorName);
});
