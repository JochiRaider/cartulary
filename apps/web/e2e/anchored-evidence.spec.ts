import type { CreateViewRowResponse } from "@cartulary/protocol-ts/http";
import {
  genericCreateFieldTestId,
  genericCreateSubmitTestId,
  gridRowTestId,
  gridShellTestId,
  workbookFocusAnchorTestId,
  workbookInspectorCloseButtonTestId,
  workbookInspectorFeatureActionTestId,
} from "@cartulary/ui-contracts";
import {
  evidenceViewSchemaId,
  hostsViewSchemaId,
  identitiesViewSchemaId,
  requireViewContract,
  taskRequestsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page, Response } from "@playwright/test";
import { expect, test } from "./fixtures";
import { openIncidentAsTrackedUser } from "./pages/incidentDirectory";
import { csrfHeaders } from "./support/auth/browserSession";
import { createIncident } from "./support/incidents/fixtures";
import { createIncidentMemberUser } from "./support/incidents/memberships";
import { responseBarrier } from "./support/runtime/cleanup";
import { apiBase } from "./support/runtime/configuration";
import {
  uniqueEmail,
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { publicHttpOperation } from "./support/transport/publicHttpOperationClient";
import { atJsonOrigin } from "./support/transport/publicJsonClient";
import {
  awaitResponseBarrier,
  installOwnedRoute,
} from "./support/transport/requestInterception";
import {
  type AnchoredEvidenceFixture,
  anchorLabel,
  anchorSurfaces,
  openAnchoredEvidenceFixture,
  openAnchoredEvidenceInspector,
} from "./support/workbook/anchoredEvidence";
import { fetchFullRecordHistory } from "./support/workbook/history";
import {
  createViewRow,
  patchRecord,
  queryViewRows,
} from "./support/workbook/query";
import { openRecoveryItem } from "./support/workbook/recovery";

type AnchoredReceipt = CreateViewRowResponse & {
  readonly data: CreateViewRowResponse["data"] & {
    readonly anchor_record_id?: string;
    readonly link_type?: string;
    readonly field_key?: string | null;
  };
};

const collector = "Response team collection log";
const attachedEvidenceLabel =
  requireViewContract(timelineViewSchemaId).fieldMap[
    "timeline.attached_evidence_ids"
  ]?.label;

/** Every record write the page sends; queries and other reads are excluded. */
function observeWrites(page: Page) {
  const writes: { readonly method: string; readonly path: string }[] = [];
  page.on("request", (request) => {
    const path = new URL(request.url()).pathname;
    if (
      request.method() !== "GET" &&
      (/\/views\/[^/]+\/rows$/.test(path) || path.includes("/records/"))
    )
      writes.push({ method: request.method(), path });
  });
  return writes;
}
const sessionPath = "**/api/v1/auth/session";
const accessCheckAnnouncement =
  "Confirming access. Protected content is hidden and unsaved work is kept.";
const accessFailureAnnouncement =
  "Access could not be confirmed. Checking continues automatically, and Retry is available.";
function accessUpdates(page: Page) {
  return page.getByRole("status", {
    name: "Incident access updates",
    exact: true,
  });
}
function accessAlerts(page: Page) {
  return page.getByRole("alert", {
    name: "Incident access alerts",
    exact: true,
  });
}
/** Changes the member's incident role through the administrator's session. */
async function setIncidentRole(
  admin: Page,
  incident: string,
  userId: string,
  baseVersion: number,
  role: "editor" | "viewer",
) {
  const change = await publicHttpOperation({
    operationID: "patchIncidentMembership",
    request: atJsonOrigin(admin.request, apiBase),
    headers: await csrfHeaders(admin),
    pathParameters: { incident_id: incident, user_id: userId },
    body: { base_membership_version: baseVersion, role },
  });
  expect(change.ok).toBe(true);
}
function evidenceCreated(page: Page) {
  return page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response.url().endsWith(`/views/${evidenceViewSchemaId}/rows`),
  );
}
function commit(page: Page) {
  return page.getByTestId(genericCreateSubmitTestId(evidenceViewSchemaId));
}
async function receiptOf(response: Response) {
  expect(response.ok()).toBe(true);
  return (await response.json()) as AnchoredReceipt;
}
async function currentRow(
  page: Page,
  incident: string,
  view: string,
  recordId: string,
) {
  const row = (await queryViewRows(page, incident, view)).find(
    (candidate) => candidate.record_id === recordId,
  );
  if (!row) throw new Error(`Missing ${view} row ${recordId}`);
  return row;
}
/** The Evidence exists once, carries the metadata, and has the expected links. */
async function verifyEvidence(
  page: Page,
  incident: string,
  evidenceId: string,
  linked: number,
) {
  const rows = await queryViewRows(page, incident, evidenceViewSchemaId);
  expect(rows).toHaveLength(1);
  const evidence = rows[0];
  expect(evidence?.record_id).toBe(evidenceId);
  expect(evidence?.cells["evidence.collector_party_text"]?.value).toBe(
    collector,
  );
  expect(evidence?.cells["evidence.lifecycle_state"]?.value).toBe("requested");
  expect(evidence?.cells["evidence.blob_hash"]?.value).toBeNull();
  expect(evidence?.cells["evidence.linked_record_count"]?.value).toBe(linked);
}
/** A Timeline anchor gains the Evidence in its own field, once, in one version. */
async function verifyTimelineAnchor(
  page: Page,
  f: Pick<AnchoredEvidenceFixture, "incident" | "anchor">,
  evidenceId: string,
  version: number,
) {
  await expect
    .poll(
      async () =>
        (
          await currentRow(
            page,
            f.incident,
            timelineViewSchemaId,
            f.anchor.record_id,
          )
        ).row_version,
    )
    .toBe(version);
  const anchor = await currentRow(
    page,
    f.incident,
    timelineViewSchemaId,
    f.anchor.record_id,
  );
  expect(anchor.cells["timeline.raw_activity_text"]?.value).toBe(
    anchorSurfaces[timelineViewSchemaId]?.["timeline.raw_activity_text"],
  );
  const links = anchor.cells["timeline.attached_evidence_ids"]?.value as {
    items: { linked_record_id: string }[];
  };
  expect(
    links.items.filter((item) => item.linked_record_id === evidenceId),
  ).toHaveLength(1);
}
async function expectAnchorStillSelected(
  page: Page,
  f: AnchoredEvidenceFixture,
) {
  await expect(
    page.getByTestId(workbookInspectorCloseButtonTestId(f.view)),
  ).toBeVisible();
  if (f.view === timelineViewSchemaId) return;
  await expect(page.getByTestId(workbookFocusAnchorTestId())).toContainText(
    `${f.view}:${f.anchor.record_id}:`,
  );
}

for (const { view, surface } of [
  { view: timelineViewSchemaId, surface: "Timeline" },
  { view: hostsViewSchemaId, surface: "Hosts" },
  { view: identitiesViewSchemaId, surface: "Identities" },
  { view: taskRequestsViewSchemaId, surface: "Task Requests" },
])
  test(`Anchored Evidence from ${surface} creates and links in one write and keeps the anchor selected`, async ({
    page,
  }) => {
    const f = await openAnchoredEvidenceFixture(page, { view });
    await expect(f.anchorRow).toContainText(anchorLabel(view));
    await expect(
      f.anchorRow.getByRole("button", { name: "Clear", exact: true }),
    ).toBeEnabled();
    await expect(commit(page)).toHaveAccessibleName("Create evidence and link");
    const anchorBefore = await fetchFullRecordHistory(page, f.anchor.record_id);
    const writes = observeWrites(page);
    const created = evidenceCreated(page);
    await commit(page).click();
    const response = await created;
    const receipt = await receiptOf(response);
    expect(response.request().postDataJSON()).toMatchObject({
      "evidence.anchor_record_id": f.anchor.record_id,
      "evidence.collector_party_text": collector,
    });
    const timeline = view === timelineViewSchemaId;
    expect(receipt.data).toMatchObject({
      anchor_record_id: f.anchor.record_id,
      link_type: "attached_evidence",
      field_key: timeline ? "timeline.attached_evidence_ids" : null,
    });
    const evidenceId = receipt.data.row.record_id;
    await expectAnchorStillSelected(page, f);
    if (timeline) {
      await expect(
        page.getByRole("region", {
          name: "Evidence creation result",
          exact: true,
        }),
      ).toContainText(
        `Evidence created and added to ${attachedEvidenceLabel} on ${anchorLabel(view)}.`,
      );
      await verifyTimelineAnchor(page, f, evidenceId, f.anchor.row_version + 1);
    } else
      expect(
        (await currentRow(page, f.incident, view, f.anchor.record_id))
          .row_version,
      ).toBe(f.anchor.row_version);
    // Every history entry the anchor gains belongs to the change set that
    // created the Evidence, and one of them adds the Evidence association. A
    // Timeline anchor may also record the capture-state step of that patch.
    const anchorAfter = await fetchFullRecordHistory(page, f.anchor.record_id);
    const added = anchorAfter.items.slice(
      0,
      anchorAfter.items.length - anchorBefore.items.length,
    );
    expect(anchorAfter.items.slice(added.length)).toEqual(anchorBefore.items);
    expect(new Set(added.map((item) => item.change_set_id))).toEqual(
      new Set([receipt.data.change_set_id]),
    );
    expect(
      added.filter((item) =>
        item.diff_summary.units.some(
          (unit) =>
            unit.kind === "evidence_association" && unit.operation === "add",
        ),
      ),
    ).toHaveLength(1);
    await expect
      .poll(
        async () =>
          (await currentRow(page, f.incident, evidenceViewSchemaId, evidenceId))
            .cells["evidence.linked_record_count"]?.value,
      )
      .toBe(1);
    await verifyEvidence(page, f.incident, evidenceId, 1);
    expect(writes).toEqual([
      {
        method: "POST",
        path: new URL(response.url()).pathname,
      },
    ]);
    // AC-633: from any other anchor, Show related Evidence finds the new
    // Evidence through the relationship alone.
    if (!timeline) {
      await page
        .getByTestId(
          workbookInspectorFeatureActionTestId(view, "surface_pivot.evidence"),
        )
        .click();
      await expect(
        page.getByTestId(gridShellTestId(evidenceViewSchemaId)),
      ).toBeVisible();
      await expect(
        page.getByRole("button", {
          name: `Filter 1, Related to ${anchorLabel(view)}`,
          exact: true,
        }),
      ).toBeVisible();
      await expect(
        page.getByTestId(gridRowTestId(evidenceViewSchemaId, evidenceId)),
      ).toBeVisible();
      expect(writes).toHaveLength(1);
    }
  });

test("Anchored Evidence lost creation response replays exactly and links once", async ({
  page,
}) => {
  const f = await openAnchoredEvidenceFixture(page),
    bodies: string[] = [],
    receipts: AnchoredReceipt[] = [];
  await installOwnedRoute(
    page,
    `**/views/${evidenceViewSchemaId}/rows`,
    async (route) => {
      bodies.push(route.request().postData() ?? "");
      const response = await route.fetch();
      expect(response.ok()).toBe(true);
      receipts.push(await response.json());
      if (bodies.length === 1) await route.abort("failed");
      else await route.fulfill({ response });
    },
  );
  await commit(page).click();
  await expect.poll(() => receipts.length).toBe(1);
  const evidenceId = receipts[0]?.data.row.record_id;
  if (!evidenceId) throw new Error("Missing committed Evidence");
  const evidenceBefore = await fetchFullRecordHistory(page, evidenceId),
    anchorBefore = await fetchFullRecordHistory(page, f.anchor.record_id);
  await page
    .getByTestId(workbookInspectorCloseButtonTestId(timelineViewSchemaId))
    .click();
  await openRecoveryItem(page, /^Evidence creation ·/);
  const retained = page.getByRole("region", {
    name: "Retained Evidence creation",
    exact: true,
  });
  await expect(retained).toContainText(
    "Evidence creation outcome unconfirmed.",
  );
  await expect(retained).toContainText(
    `Anchor: ${anchorLabel(timelineViewSchemaId)} (Timeline)`,
  );
  await retained
    .getByRole("button", { name: "Recover Evidence creation", exact: true })
    .click();
  await expect.poll(() => receipts.length).toBe(2);
  expect(bodies[1]).toBe(bodies[0]);
  expect(receipts[1]?.data).toEqual(receipts[0]?.data);
  expect(receipts[1]?.data.anchor_record_id).toBe(f.anchor.record_id);
  expect((await fetchFullRecordHistory(page, evidenceId)).items).toEqual(
    evidenceBefore.items,
  );
  expect(
    (await fetchFullRecordHistory(page, f.anchor.record_id)).items,
  ).toEqual(anchorBefore.items);
  await verifyTimelineAnchor(page, f, evidenceId, f.anchor.row_version + 1);
  await verifyEvidence(page, f.incident, evidenceId, 1);
});

test("Anchored Evidence accepted creation refreshes failed projections through reads only", async ({
  page,
}) => {
  const f = await openAnchoredEvidenceFixture(page),
    writes = observeWrites(page);
  let failedReads = false,
    committed = false;
  const acknowledgement = responseBarrier(page);
  await installOwnedRoute(page, "**/views/*/query", async (route) => {
    if (failedReads) await route.abort("failed");
    else await route.continue();
  });
  await installOwnedRoute(
    page,
    `**/views/${evidenceViewSchemaId}/rows`,
    async (route) => {
      const response = await route.fetch();
      expect(response.ok()).toBe(true);
      committed = true;
      if (!(await awaitResponseBarrier(route, acknowledgement.promise))) return;
      failedReads = true;
      await route.fulfill({ response });
    },
  );
  const outcome = page.getByRole("region", {
    name: "Evidence creation result",
    exact: true,
  });
  try {
    await commit(page).click();
    await expect.poll(() => committed).toBe(true);
    acknowledgement.release();
    await expect(outcome).toContainText(
      "Evidence created, but views need refresh. Retry refresh sends reads only.",
    );
  } finally {
    acknowledgement.cancel();
  }
  expect(writes).toHaveLength(1);
  failedReads = false;
  await outcome
    .getByRole("button", { name: "Refresh Evidence result", exact: true })
    .click();
  await expect(outcome).toContainText("Evidence created. Views refreshed.");
  await expect(
    outcome.getByRole("button", {
      name: "Refresh Evidence result",
      exact: true,
    }),
  ).toHaveCount(0);
  expect(writes).toHaveLength(1);
  const evidence = (
    await queryViewRows(page, f.incident, evidenceViewSchemaId)
  )[0];
  if (!evidence) throw new Error("Missing Evidence");
  await verifyTimelineAnchor(
    page,
    f,
    evidence.record_id,
    f.anchor.row_version + 1,
  );
  await verifyEvidence(page, f.incident, evidence.record_id, 1);
});

test("Anchored Evidence Clear creates unanchored Evidence in one write and keeps the record selected", async ({
  page,
}) => {
  const f = await openAnchoredEvidenceFixture(page, {
    view: hostsViewSchemaId,
  });
  await f.anchorRow.getByRole("button", { name: "Clear", exact: true }).click();
  await expect(f.anchorRow).toHaveCount(0);
  await expect(commit(page)).toHaveAccessibleName("Create evidence");
  await expect(
    f.form.getByTestId(
      genericCreateFieldTestId("evidence.collector_party_text"),
    ),
  ).toHaveValue(collector);
  const anchorBefore = await fetchFullRecordHistory(page, f.anchor.record_id);
  const writes = observeWrites(page);
  const created = evidenceCreated(page);
  await commit(page).click();
  const response = await created;
  const receipt = await receiptOf(response);
  expect(response.request().postDataJSON()).toMatchObject({
    "evidence.anchor_record_id": null,
  });
  for (const member of ["anchor_record_id", "link_type", "field_key"])
    expect(receipt.data).not.toHaveProperty(member);
  await expectAnchorStillSelected(page, f);
  await verifyEvidence(page, f.incident, receipt.data.row.record_id, 0);
  expect(
    (await currentRow(page, f.incident, hostsViewSchemaId, f.anchor.record_id))
      .row_version,
  ).toBe(f.anchor.row_version);
  expect(
    (await fetchFullRecordHistory(page, f.anchor.record_id)).items,
  ).toEqual(anchorBefore.items);
  expect(writes).toHaveLength(1);
});

test("Anchored Evidence asks for review after its anchor changes and keeps the draft across navigation", async ({
  page,
}) => {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("AEV-REVIEW"),
    "Anchored Evidence review",
  );
  const anchor = await createViewRow(page, incident, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("anchor"),
    ...anchorSurfaces[timelineViewSchemaId],
  });
  const other = await createViewRow(page, incident, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("other"),
    "timeline.activity_synopsis_text": "Other selected row",
  });
  const f = await openAnchoredEvidenceFixture(page, {
    supplied: { incidentId: incident, source: anchor },
  });
  await openAnchoredEvidenceInspector(
    page,
    timelineViewSchemaId,
    other.record_id,
  );
  await expect(f.form).toBeHidden();
  await patchRecord(page, anchor.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: anchor.row_version,
    client_txn_id: uniqueTxn("anchor-edit"),
    changes: [
      {
        field_key: "timeline.activity_synopsis_text",
        value: "Remote anchor edit retained",
      },
    ],
  });
  await openAnchoredEvidenceInspector(
    page,
    timelineViewSchemaId,
    anchor.record_id,
  );
  await expect(
    page.getByText("Evidence metadata started from this record is retained.", {
      exact: true,
    }),
  ).toBeVisible();
  await page
    .getByRole("button", { name: "Resume Evidence draft", exact: true })
    .click();
  await expect(f.form).toBeVisible();
  await expect(
    f.form.getByTestId(
      genericCreateFieldTestId("evidence.collector_party_text"),
    ),
  ).toHaveValue(collector);
  await expect(
    f.form.getByText(
      "Context changed. Review the anchor and retained metadata before creating.",
      { exact: true },
    ),
  ).toBeVisible();
  await expect(commit(page)).toBeDisabled();
  const writes = observeWrites(page);
  await f.form
    .getByRole("button", { name: "Review Evidence draft", exact: true })
    .click();
  await expect(commit(page)).toBeEnabled();
  expect(writes).toHaveLength(0);
  const created = evidenceCreated(page);
  await commit(page).click();
  const receipt = await receiptOf(await created);
  const evidenceId = receipt.data.row.record_id;
  await verifyTimelineAnchor(page, f, evidenceId, anchor.row_version + 2);
  const current = await currentRow(
    page,
    incident,
    timelineViewSchemaId,
    anchor.record_id,
  );
  expect(current.cells["timeline.activity_synopsis_text"]?.value).toBe(
    "Remote anchor edit retained",
  );
  expect(
    (await currentRow(page, incident, timelineViewSchemaId, other.record_id))
      .row_version,
  ).toBe(other.row_version);
  await verifyEvidence(page, incident, evidenceId, 1);
  expect(writes).toHaveLength(1);
});

test("Anchored Evidence role loss at the write leaves no Evidence or link and keeps the metadata", async ({
  page,
  browserScope,
  sessionTracker,
}) => {
  const incident = await createIncident(
      page,
      uniqueIncidentKey("AEV-ROLE"),
      "Anchored Evidence role loss",
    ),
    email = uniqueEmail("aev-editor"),
    password = "AnchoredEvidenceFixture!234";
  const anchor = await createViewRow(page, incident, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("anchor"),
    ...anchorSurfaces[timelineViewSchemaId],
  });
  const anchorBefore = await fetchFullRecordHistory(page, anchor.record_id);
  const user = await createIncidentMemberUser(page, incident, {
    email,
    display_name: "Evidence author",
    initial_password: password,
    role: "editor",
    is_deployment_admin: false,
    mfa_required: false,
  });
  const editor = await openIncidentAsTrackedUser(browserScope, sessionTracker, {
    createdBy: "Anchored Evidence role loss",
    email,
    password,
    incidentId: incident,
    userId: user.user_id,
    purpose: "Verify authority at the single anchored Evidence write",
  });
  const f = await openAnchoredEvidenceFixture(editor, {
    supplied: { incidentId: incident, source: anchor },
  });
  const metadata = f.form.getByTestId(
    genericCreateFieldTestId("evidence.collector_party_text"),
  );
  let attempts = 0,
    denied = false;
  const authorityReads: string[] = [];
  const authorityRead = responseBarrier(editor);
  await installOwnedRoute(editor, sessionPath, async (route, request) => {
    if (!denied || request.method() !== "GET") return route.continue();
    authorityReads.push(request.url());
    if (!(await awaitResponseBarrier(route, authorityRead.promise))) return;
    await route.continue();
  });
  await installOwnedRoute(
    editor,
    `**/views/${evidenceViewSchemaId}/rows`,
    async (route) => {
      attempts++;
      await setIncidentRole(page, incident, user.user_id, 1, "viewer");
      denied = true;
      await route.continue();
    },
  );
  const writes = observeWrites(editor);
  const rejected = evidenceCreated(editor);
  try {
    await commit(editor).click();
    expect((await rejected).ok()).toBe(false);
    // The denial conceals the draft and starts exactly one authority read.
    await expect(accessUpdates(editor)).toHaveText(accessCheckAnnouncement);
    await expect(f.form).toBeHidden();
    await expect.poll(() => authorityReads.length).toBe(1);
    const focused = await editor.evaluateHandle(() => document.activeElement);
    authorityRead.release();
    // The viewer observation restores the draft in place, read-only, with its
    // metadata, and moves no focus.
    await expect(accessUpdates(editor)).toHaveText("");
    await expect(f.form).toBeVisible();
    await expect(metadata).toHaveValue(collector);
    await expect(metadata).toBeDisabled();
    await expect(commit(editor)).toBeDisabled();
    expect(
      await editor.evaluate(
        (element) => document.activeElement === element,
        focused,
      ),
    ).toBe(true);
  } finally {
    authorityRead.cancel();
  }
  expect(authorityReads).toHaveLength(1);
  await expect(
    editor.getByText(/^Evidence created/, { exact: false }),
  ).toHaveCount(0);
  expect(attempts).toBe(1);
  expect(writes).toHaveLength(1);
  expect(
    await queryViewRows(page, incident, evidenceViewSchemaId),
  ).toHaveLength(0);
  expect((await fetchFullRecordHistory(page, anchor.record_id)).items).toEqual(
    anchorBefore.items,
  );
});

test("Anchored Evidence failed authority read keeps the draft concealed until Retry restores it in place", async ({
  page,
  browserScope,
  sessionTracker,
}) => {
  const incident = await createIncident(
      page,
      uniqueIncidentKey("AEV-RETRY"),
      "Anchored Evidence authority retry",
    ),
    email = uniqueEmail("aev-retry"),
    password = "AnchoredEvidenceFixture!234";
  const anchor = await createViewRow(page, incident, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("anchor"),
    ...anchorSurfaces[timelineViewSchemaId],
  });
  const user = await createIncidentMemberUser(page, incident, {
    email,
    display_name: "Evidence author",
    initial_password: password,
    role: "editor",
    is_deployment_admin: false,
    mfa_required: false,
  });
  const editor = await openIncidentAsTrackedUser(browserScope, sessionTracker, {
    createdBy: "Anchored Evidence authority retry",
    email,
    password,
    incidentId: incident,
    userId: user.user_id,
    purpose: "Verify a failed authority read and its explicit Retry",
  });
  // Virtual time holds the bounded retry schedule so each read is one the
  // scenario started: the denial, an advance of the schedule, or Retry.
  await editor.clock.install();
  const f = await openAnchoredEvidenceFixture(editor, {
    supplied: { incidentId: incident, source: anchor },
  });
  const metadata = f.form.getByTestId(
    genericCreateFieldTestId("evidence.collector_party_text"),
  );
  let denied = false,
    failing = true,
    answered = 0;
  const authorityReads: string[] = [];
  await installOwnedRoute(editor, sessionPath, async (route, request) => {
    if (!denied || request.method() !== "GET") return route.continue();
    authorityReads.push(request.url());
    if (failing) await route.abort("failed");
    else await route.continue();
    answered++;
  });
  await installOwnedRoute(
    editor,
    `**/views/${evidenceViewSchemaId}/rows`,
    async (route) => {
      await setIncidentRole(page, incident, user.user_id, 1, "viewer");
      denied = true;
      await route.continue();
    },
  );
  const writes = observeWrites(editor);
  const notice = editor.getByRole("region", {
    name: "Incident access check",
    exact: true,
  });
  const retry = notice.getByRole("button", { name: "Retry", exact: true });
  const rejected = evidenceCreated(editor);
  await editor.clock.pauseAt(await editor.evaluate(() => Date.now() + 1_000));
  try {
    await commit(editor).click();
    expect((await rejected).ok()).toBe(false);
    // The failed read keeps the draft concealed and offers Retry.
    await expect(notice).toBeVisible();
    await expect(retry).toBeEnabled();
    await expect(f.form).toBeHidden();
    await expect(accessAlerts(editor)).toHaveText(accessFailureAnnouncement);
    await expect.poll(() => answered).toBe(1);
    // The bounded schedule reads again; it fails too and changes nothing.
    await editor.clock.runFor(1_000);
    await expect.poll(() => answered).toBe(2);
    await expect(retry).toBeEnabled();
    await expect(f.form).toBeHidden();
    // Authority returns; only the explicit Retry reads it.
    await setIncidentRole(page, incident, user.user_id, 2, "editor");
    failing = false;
    await retry.click();
    await expect(notice).toBeHidden();
    await expect(f.form).toBeVisible();
    await expect(metadata).toHaveValue(collector);
    await expect(metadata).toBeEnabled();
    await expect.poll(() => answered).toBe(3);
    // The rejected create asks for a new review; under the restored write
    // role that review reads authority once more and admits the commit.
    await expect(commit(editor)).toBeDisabled();
    await f.form
      .getByRole("button", { name: "Review Evidence draft", exact: true })
      .click();
    await expect(commit(editor)).toBeEnabled();
    await expect.poll(() => answered).toBe(4);
  } finally {
    await editor.clock.resume();
  }
  expect(authorityReads).toHaveLength(4);
  expect(writes).toHaveLength(1);
  expect(
    await queryViewRows(page, incident, evidenceViewSchemaId),
  ).toHaveLength(0);
});
