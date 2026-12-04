import type { CreateViewRowResponse } from "@cartulary/protocol-ts/http";
import { scrollGridTargetIntoView } from "@cartulary/test-utils/grid";
import {
  entityInspectButtonTestId,
  evidenceAccessMessageTestId,
  evidenceDownloadButtonTestId,
  evidencePreviewButtonTestId,
  genericCreateFieldTestId,
  genericCreateSubmitTestId,
  gridShellTestId,
  rowCellTestId,
  workbookInspectorFeatureActionTestId,
  workbookInspectorPanelTestId,
  workbookInspectorToggleTestId,
} from "@cartulary/ui-contracts";
import {
  decisionsViewSchemaId,
  evidenceViewSchemaId,
  findingsViewSchemaId,
  handoffViewSchemaId,
  hostsViewSchemaId,
  identitiesViewSchemaId,
  requireViewContract,
  taskRequestsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page, Response } from "@playwright/test";
import { expect, test } from "./fixtures";
import { createUploadedEvidenceFixture } from "./support/evidence/fixtures";
import { createIncident } from "./support/incidents/fixtures";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { installOwnedRoute } from "./support/transport/requestInterception";
import { createViewRow, queryViewRows } from "./support/workbook/query";
import {
  openGenericInspectorForRecord,
  openTimelineInspector,
} from "./support/workbook/rowMutations";

// Seeded related creates (Core 01 Table 7.4.1A-V, Units G, H and I): each
// command opens authoring with the selected record in the field its binding
// seeds, one explicit submit writes one create, and the record the command
// started from is unchanged.

test("Seeded Task and Decision creates store their source in the seeded field and leave it unchanged", async ({
  page,
  testActor,
}) => {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("SEEDED-CREATE"),
    "Seeded related creates",
  );
  const decision = await createViewRow(page, incident, decisionsViewSchemaId, {
    client_txn_id: uniqueTxn("seeded-decision"),
    "decision.decision_type": "containment",
    "decision.summary": "Source decision",
    "decision.rationale": "Review",
  });
  const host = await createViewRow(page, incident, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("seeded-host"),
    "host.display_name": "Seeded host",
  });
  const identity = await createViewRow(page, incident, identitiesViewSchemaId, {
    client_txn_id: uniqueTxn("seeded-identity"),
    "identity.display_name": "Seeded identity",
    "identity.email": "seeded.identity@example.test",
  });
  const task = await createViewRow(page, incident, taskRequestsViewSchemaId, {
    client_txn_id: uniqueTxn("seeded-task"),
    "task.title": "Source task",
    "task.task_kind": "follow_up",
  });
  const handoff = await createViewRow(page, incident, handoffViewSchemaId, {
    client_txn_id: uniqueTxn("seeded-handoff"),
    "handoff.incoming_owner_user_id": testActor.user_id,
    "handoff.current_state_summary": "Source handoff",
  });

  const cases = [
    {
      source: decision.record_id,
      view: decisionsViewSchemaId,
      feature: "create_related.task_request",
      target: taskRequestsViewSchemaId,
      field: "task.decision_record_id",
    },
    ...[
      [host.record_id, hostsViewSchemaId],
      [identity.record_id, identitiesViewSchemaId],
      [task.record_id, taskRequestsViewSchemaId],
    ].map(([source, view]) => ({
      source: source as string,
      view: view as string,
      feature: "create_related.decision",
      target: decisionsViewSchemaId,
      field: "decision.affected_record_ids",
    })),
    {
      source: handoff.record_id,
      view: handoffViewSchemaId,
      feature: "create_related.task_request",
      target: taskRequestsViewSchemaId,
      field: "task.linked_record_ids",
    },
  ];
  const createdIds: string[] = [];
  for (const [index, seeded] of cases.entries()) {
    await test.step(`${seeded.view} ${seeded.feature}`, async () => {
      const before = await sourceState(page, incident, seeded);
      const created = await createFromInspector(page, incident, seeded, () =>
        seeded.target === decisionsViewSchemaId
          ? fillDecision(page, `Seeded decision ${index}`)
          : fillTask(page, `Seeded task ${index}`),
      );
      createdIds.push(created.data.row.record_id);
      const row = (await queryViewRows(page, incident, seeded.target)).find(
        (candidate) => candidate.record_id === created.data.row.record_id,
      );
      expect(JSON.stringify(row?.cells[seeded.field]?.value)).toContain(
        seeded.source,
      );
      expect(await sourceState(page, incident, seeded)).toEqual(before);
    });
  }

  await test.step("Decisions pivot to related Task Requests and Return", async () => {
    const fromDecision = createdIds[0];
    if (!fromDecision)
      throw new Error("Missing the task created from the Decision");
    const taskField =
      requireViewContract(taskRequestsViewSchemaId).defaultVisibleFields[0] ??
      "";
    await openInspector(
      page,
      incident,
      decisionsViewSchemaId,
      decision.record_id,
    );
    const pivot = page
      .locator('[data-inspector-workflow-group="show_related"]')
      .getByTestId(
        workbookInspectorFeatureActionTestId(
          decisionsViewSchemaId,
          "surface_pivot.task_requests",
        ),
      );
    await expect(pivot).toBeEnabled();
    await pivot.click();
    await expect(
      page.getByTestId(gridShellTestId(taskRequestsViewSchemaId)),
    ).toBeVisible();
    await expect(
      page.getByRole("button", { name: /^Filter 1, Related to /u }),
    ).toHaveCount(1);
    await expect(
      page.getByTestId(rowCellTestId(fromDecision, taskField)),
    ).toBeVisible();
    await expect(
      page.getByTestId(rowCellTestId(task.record_id, taskField)),
    ).toHaveCount(0);
    await returnToOrigin(page);
    await expect(
      page.getByTestId(gridShellTestId(decisionsViewSchemaId)),
    ).toBeVisible();
    await expect(
      page.getByRole("button", { name: "Return", exact: true }),
    ).toBeDisabled();
  });
});

test("New finding lists its Evidence or Timeline source in supporting references and leaves it unchanged", async ({
  page,
}) => {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("SEEDED-FINDING"),
    "Seeded findings",
  );
  const evidence = await createViewRow(page, incident, evidenceViewSchemaId, {
    client_txn_id: uniqueTxn("finding-evidence"),
    "evidence.title": "Finding source evidence",
  });
  const timeline = await createViewRow(page, incident, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("finding-timeline"),
    "timeline.activity_synopsis_text": "Finding source activity",
  });
  for (const [index, seeded] of [
    { source: evidence.record_id, view: evidenceViewSchemaId },
    { source: timeline.record_id, view: timelineViewSchemaId },
  ].entries()) {
    await test.step(seeded.view, async () => {
      const finding = {
        ...seeded,
        feature: "create_related.finding",
        target: findingsViewSchemaId,
        field: "finding.supporting_refs",
      };
      const before = await sourceState(page, incident, finding);
      const created = await createFromInspector(page, incident, finding, () =>
        page
          .getByTestId(genericCreateFieldTestId("finding.statement"))
          .fill(`Seeded finding ${index}`),
      );
      const row = (
        await queryViewRows(page, incident, findingsViewSchemaId)
      ).find((candidate) => candidate.record_id === created.data.row.record_id);
      expect(
        JSON.stringify(row?.cells["finding.supporting_refs"]?.value),
      ).toContain(seeded.source);
      expect(await sourceState(page, incident, finding)).toEqual(before);
    });
  }
});

test("Inconsistent Evidence names the Lifecycle edit that corrects it and offers no repair command", async ({
  page,
}) => {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("INCONSISTENT-EVIDENCE"),
    "Inconsistent Evidence",
  );
  const evidence = await createUploadedEvidenceFixture(page, incident, {
    body: Buffer.from("inconsistent evidence body\n"),
    collectorPartyText: "Collector",
    contentType: "text/plain",
    filename: "inconsistent-evidence.txt",
    title: "Inconsistent evidence",
    txnPrefix: "inconsistent-evidence",
  });
  // No route can persist quarantined Evidence over an available file, so the
  // read the Evidence section renders from carries that state.
  await installOwnedRoute(
    page,
    new RegExp(
      `/views/${evidenceViewSchemaId.replaceAll(".", "\\.")}/query(\\?|$)`,
    ),
    async (route) => {
      const response = await route.fetch();
      const json = await response.json();
      for (const row of json.data.rows)
        if (row.record_id === evidence.record_id)
          row.cells["evidence.lifecycle_state"].value = "quarantined";
      await route.fulfill({ response, json });
    },
  );
  await openInspector(page, incident, evidenceViewSchemaId, evidence.record_id);
  const message = page.getByTestId(
    evidenceAccessMessageTestId(evidence.record_id, "inspector"),
  );
  const lifecycle =
    requireViewContract(evidenceViewSchemaId).fieldMap[
      "evidence.lifecycle_state"
    ]?.label ?? "";
  await expect(message).toContainText("Preview and download are blocked.");
  await expect(message).toContainText(
    `To correct it, edit ${lifecycle} to Available.`,
  );
  for (const control of [
    evidencePreviewButtonTestId(evidence.record_id, "inspector"),
    evidenceDownloadButtonTestId(evidence.record_id, "inspector"),
  ])
    await expect(page.getByTestId(control)).toHaveAttribute(
      "aria-disabled",
      "true",
    );
  await expect(
    page
      .locator("[data-inspector-feature], [data-feature-group-key]")
      .filter({ hasText: /repair/iu }),
  ).toHaveCount(0);
  await expect(page.getByRole("button", { name: /repair/iu })).toHaveCount(0);
});

type SeededCreate = {
  readonly source: string;
  readonly view: string;
  readonly feature: string;
  readonly target: string;
  readonly field: string;
};

async function createFromInspector(
  page: Page,
  incident: string,
  seeded: SeededCreate,
  fill: () => Promise<void>,
): Promise<CreateViewRowResponse> {
  const writes: CreateViewRowResponse[] = [];
  const observe = async (response: Response) => {
    if (
      response.request().method() === "POST" &&
      response.url().endsWith(`/views/${seeded.target}/rows`)
    )
      writes.push(await response.json());
  };
  page.on("response", observe);
  await openInspector(page, incident, seeded.view, seeded.source);
  await expect(
    page.getByTestId(workbookInspectorPanelTestId(seeded.view, "workflow")),
  ).toBeVisible();
  await page
    .getByTestId(
      workbookInspectorFeatureActionTestId(seeded.view, seeded.feature),
    )
    .click();
  const submit = page.getByTestId(genericCreateSubmitTestId(seeded.target));
  await expect(submit).toBeVisible();
  // Nothing is chosen by hand: the seeded field's value comes from the
  // command alone.
  await fill();
  await submit.click();
  await expect.poll(() => writes.length).toBe(1);
  page.off("response", observe);
  const created = writes[0];
  if (!created) throw new Error("Missing create receipt");
  return created;
}

async function returnToOrigin(page: Page) {
  const ret = page.getByRole("button", { name: "Return", exact: true });
  if (!(await ret.isVisible()))
    await page
      .getByRole("button", { name: "View options controls", exact: true })
      .click();
  await ret.press("Enter");
}

async function openInspector(
  page: Page,
  incident: string,
  view: string,
  id: string,
) {
  await page.goto(
    `/?incident_id=${incident}&view_schema_id=${encodeURIComponent(view)}`,
  );
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
  if (view === timelineViewSchemaId) return openTimelineInspector(page, id);
  const entity =
    view === hostsViewSchemaId
      ? "host"
      : view === identitiesViewSchemaId
        ? "identity"
        : null;
  if (entity === null) return openGenericInspectorForRecord(page, view, id);
  const targetTestId = entityInspectButtonTestId(entity, id);
  await scrollGridTargetIntoView({ page, surface: view, targetTestId });
  await page.getByTestId(targetTestId).click();
  await page.getByTestId(workbookInspectorToggleTestId(view)).click();
}

// What AC-636 holds still on the source: its row version and the fields its
// owner writes. A reference to the source adds to the source's history by
// design, so history is not compared.
async function sourceState(page: Page, incident: string, seeded: SeededCreate) {
  const row = (await queryViewRows(page, incident, seeded.view)).find(
    (candidate) => candidate.record_id === seeded.source,
  );
  if (!row) throw new Error(`Missing source row ${seeded.source}`);
  return {
    rowVersion: row.row_version,
    fields: Object.fromEntries(
      requireViewContract(seeded.view)
        .fields.filter((field) => field.patchWritable)
        .map((field) => [field.fieldKey, row.cells[field.fieldKey]?.value]),
    ),
  };
}

async function fillTask(page: Page, title: string) {
  await page.getByTestId(genericCreateFieldTestId("task.title")).fill(title);
  await page
    .getByTestId(genericCreateFieldTestId("task.task_kind"))
    .selectOption("follow_up");
}

async function fillDecision(page: Page, summary: string) {
  await page
    .getByTestId(genericCreateFieldTestId("decision.summary"))
    .fill(summary);
  await page
    .getByTestId(genericCreateFieldTestId("decision.decision_type"))
    .selectOption("containment");
  await page
    .getByTestId(genericCreateFieldTestId("decision.rationale"))
    .fill("Seeded rationale");
}
