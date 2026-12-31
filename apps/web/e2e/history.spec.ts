import type {
  RecordHistoryData,
  RecordHistoryItem,
} from "@cartulary/protocol-ts/http";
import { scrollGridCellIntoView } from "@cartulary/test-utils/grid";
import {
  gridRowTestId,
  gridShellTestId,
  rowCellTestId,
  rowHistoryActionTestId,
  rowHistoryDeleteButtonTestId,
  rowHistoryDestructiveConfirmButtonTestId,
  rowHistoryItemTestId,
  rowHistoryOpenButtonTestId,
  rowHistoryPanelTestId,
  rowHistoryReadControlTestId,
  rowHistoryRestoreButtonTestId,
  rowHistoryRollbackConfirmButtonTestId,
} from "@cartulary/ui-contracts";
import {
  evidenceViewSchemaId,
  hostsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { withPresentation } from "./support/accessibility/presentation";
import { csrfHeaders } from "./support/auth/browserSession";
import {
  aliasCollectionActionsPayload,
  collectionActionsPayload,
  collectionItems,
  findRow,
  hostRefsFieldKey,
  requireItemByRawText,
} from "./support/entities/mentions";
import { createIncident } from "./support/incidents/fixtures";
import { apiBase } from "./support/runtime/configuration";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { installIncidentSocketMonitor } from "./support/transport/incidentSocket";
import {
  fetchFullRecordHistory,
  openHistoryEventDetails,
} from "./support/workbook/history";
import {
  createViewRow,
  patchRecord,
  queryViewRows,
} from "./support/workbook/query";
import {
  activateCommittedGridCell,
  clickTimelineRowAction,
} from "./support/workbook/rowMutations";

function historyActionTestId(
  item: RecordHistoryItem,
  action: RecordHistoryItem["available_rollback_actions"][number],
) {
  return rowHistoryActionTestId({
    action,
    historyItemRef: item.history_item_ref,
  });
}

function historyItemAt(
  history: RecordHistoryData,
  index: number,
): RecordHistoryItem {
  const item = history.items[index];
  if (item === undefined) {
    throw new Error(`missing record-history item at index ${index}`);
  }
  return item;
}

test("opens row history from the workbook surface with legal rollback actions", async ({
  page,
}, info) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("REVISION-HISTORY"),
    "History revision-history row history",
  );
  const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("e701-row"),
    "timeline.activity_synopsis_text": "revision-history before",
  });
  await patchRecord(page, row.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: row.row_version,
    client_txn_id: uniqueTxn("e701-update"),
    changes: [
      {
        field_key: "timeline.activity_synopsis_text",
        value: "revision-history after",
      },
    ],
  });
  const history = await fetchFullRecordHistory(page, row.record_id);
  const visibleItemIndex = history.items.findIndex(
    (item) => item.available_rollback_actions.length > 0,
  );
  expect(visibleItemIndex).toBeGreaterThanOrEqual(0);
  const visibleItem = historyItemAt(history, visibleItemIndex);

  await openTimelineSurface(page, incidentId);
  await clickTimelineRowAction(
    page,
    row.record_id,
    rowHistoryOpenButtonTestId(row.record_id),
  );
  await expect(page.getByTestId(rowHistoryPanelTestId())).toContainText(
    visibleItem.actor_user_id,
  );
  await expect(page.getByTestId(rowHistoryPanelTestId())).toContainText(
    visibleItem.operation,
  );
  await expect(
    page
      .getByTestId(rowHistoryPanelTestId())
      .locator('[data-generated-metadata="history-time"]')
      .first(),
  ).toHaveText(/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} UTC \+00:00$/);
  const panel = page.getByTestId(rowHistoryPanelTestId());
  for (const name of [
    "History request details",
    "Record version and deletion status",
  ]) {
    const summary = panel.getByText(name, { exact: true });
    await expect(summary).toHaveAccessibleName(name);
    await summary.press("Enter");
    await expect(summary.locator("..")).toHaveAttribute("open");
    await summary.press("Enter");
  }
  const event = page.getByTestId(
    rowHistoryItemTestId({ historyItemRef: visibleItem.history_item_ref }),
  );
  const time = event.locator('[data-generated-metadata="history-time"]');
  await expect(time).toHaveAttribute("datetime", visibleItem.committed_at);
  await expect(
    event.getByText("Event details", { exact: true }),
  ).toHaveAccessibleName(
    /^Event details for .+, \d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} UTC \+00:00/,
  );
  await openHistoryEventDetails(page, visibleItem.history_item_ref);
  await expect(event).toContainText(visibleItem.committed_at);
  await expect(
    event.getByText("Event metadata", { exact: true }),
  ).toHaveAccessibleName("Event metadata");
  for (const unit of visibleItem.diff_summary.units) {
    for (const change of unit.changes)
      await expect(event).toContainText(change.field_key);
    for (const recordId of unit.record_ids)
      await expect(event).toContainText(recordId);
  }
  for (const technical of await event.locator("section details").all())
    await expect(technical).not.toHaveAttribute("open");
  await expect(
    event.locator('[data-history-value="text"]').first(),
  ).toBeVisible();
  await event.scrollIntoViewIfNeeded();
  await info.attach("inspector-history-typed", {
    body: await page.screenshot(),
    contentType: "image/png",
  });
  await viewportSettlesAt(page, { width: 320, height: 720 });
  await event.scrollIntoViewIfNeeded();
  const inspector = page.locator('[data-inspector-state="ready"]');
  await expect
    .poll(() => inspector.evaluate((el) => el.scrollWidth - el.clientWidth))
    .toBe(0);
  await info.attach("inspector-history-typed-320", {
    body: await page.screenshot(),
    contentType: "image/png",
  });
  const metadata = event.getByText("Event metadata", { exact: true });
  const details = metadata.locator("..");
  await metadata.press("Enter");
  await expect(details).toHaveAttribute("open");
  for (const profile of [
    { viewport: { width: 320, height: 720 } },
    { viewport: { width: 400, height: 800 }, zoom: "125%" },
    { viewport: { width: 1280, height: 720 }, zoom: "200%" },
    {
      viewport: { width: 768, height: 640 },
      textSpacing: `
        #root * {
          letter-spacing: 0.12em !important;
          line-height: 1.5 !important;
          word-spacing: 0.16em !important;
        }
        #root p { margin-bottom: 2em !important; }
      `,
    },
  ]) {
    await withPresentation(page, profile, async () => {
      await expect(metadata).toBeFocused();
      await expect(details).toBeVisible();
      for (const region of [inspector, event, details])
        await expect
          .poll(() => region.evaluate((el) => el.scrollWidth - el.clientWidth))
          .toBe(0);
    });
  }
  // Consecutive Escapes act on whatever the previous one focused; nothing
  // moves focus between them, including the overlay-to-adjacent reflow.
  const disclosure = event.locator(":scope > details");
  const eventSummary = disclosure.locator(":scope > summary");
  await page.keyboard.press("Escape");
  await expect(details).not.toHaveAttribute("open");
  await expect(metadata).toBeFocused();
  await expect(disclosure).toHaveAttribute("open");
  await viewportSettlesAt(page, { width: 1280, height: 720 });
  await expect(metadata).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(disclosure).not.toHaveAttribute("open");
  await expect(eventSummary).toBeFocused();
  await expect(eventSummary).toBeInViewport({ ratio: 1 });
  await expect(inspector).toBeVisible();
  await openHistoryEventDetails(page, visibleItem.history_item_ref);
  for (const action of visibleItem.available_rollback_actions) {
    const button = page.getByTestId(historyActionTestId(visibleItem, action));
    await expect(button).toBeVisible();
    await expect(button).toHaveAccessibleDescription(
      action === "history_entry"
        ? /only this entry/
        : action === "change_set"
          ? /Other records may be affected/
          : /independent relationships and Evidence remain unchanged/,
    );
  }
  // At the adjacent width the third Escape reaches the ordinary dismissal.
  await metadata.focus();
  await page.keyboard.press("Enter");
  await expect(details).toHaveAttribute("open");
  await page.keyboard.press("Escape");
  await expect(details).not.toHaveAttribute("open");
  await expect(metadata).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(disclosure).not.toHaveAttribute("open");
  await expect(eventSummary).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(inspector).toHaveCount(0);
  await expect(page.getByTestId(rowHistoryPanelTestId())).toHaveCount(0);
});

test("retargets open inspector history when row focus changes", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("REVISION-RETARGET"),
    "History revision-retarget row history retarget",
  );
  const firstRow = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("e701b-first"),
    "timeline.activity_synopsis_text": "revision-retarget first original",
  });
  const secondRow = await createViewRow(
    page,
    incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("e701b-second"),
      "timeline.activity_synopsis_text": "revision-retarget second original",
    },
  );
  await patchRecord(page, firstRow.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: firstRow.row_version,
    client_txn_id: uniqueTxn("e701b-first-update"),
    changes: [
      {
        field_key: "timeline.activity_synopsis_text",
        value: "revision-retarget first updated",
      },
    ],
  });
  await patchRecord(page, secondRow.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: secondRow.row_version,
    client_txn_id: uniqueTxn("e701b-second-update"),
    changes: [
      {
        field_key: "timeline.activity_synopsis_text",
        value: "revision-retarget second updated",
      },
    ],
  });

  await openTimelineSurface(page, incidentId);
  await clickTimelineRowAction(
    page,
    firstRow.record_id,
    rowHistoryOpenButtonTestId(firstRow.record_id),
  );
  const historyPanel = page.getByTestId(rowHistoryPanelTestId());
  const presentedRecord = historyPanel.locator(
    '[data-generated-metadata="technical-record-id"]',
  );
  await expect(presentedRecord).toHaveText(firstRow.record_id);
  await expect(historyPanel).toContainText("revision-retarget first updated");

  const secondHistoryResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "GET" &&
      new URL(response.url()).pathname.endsWith(
        `/api/v1/records/${secondRow.record_id}/history`,
      ),
  );
  await activateCommittedGridCell(
    page
      .getByTestId(
        rowCellTestId(secondRow.record_id, "timeline.activity_synopsis_text"),
      )
      .locator('xpath=ancestor::*[@role="gridcell"][1]'),
  );
  const response = await secondHistoryResponse;
  expect(response.ok()).toBeTruthy();

  await expect(presentedRecord).toHaveText(secondRow.record_id);
  await expect(historyPanel).toContainText("revision-retarget second updated");
  await expect(historyPanel).not.toContainText(
    "revision-retarget first updated",
  );
});

test("rolls back one attached-evidence mutation without reverting later unrelated edits", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("REVISION-EVIDENCE"),
    "History revision-history rollback evidence link",
  );
  const evidence = await createViewRow(page, incidentId, evidenceViewSchemaId, {
    client_txn_id: uniqueTxn("e702-evidence"),
    "evidence.title": "revision-history linked evidence",
    "evidence.collector_party_text": "Reviewer",
  });
  const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("e702-row"),
    "timeline.activity_synopsis_text": "revision-history original summary",
  });
  const linkedRow = await patchRecord(page, row.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: row.row_version,
    client_txn_id: uniqueTxn("e702-link-evidence"),
    changes: [
      {
        field_key: "timeline.attached_evidence_ids",
        action_payload: {
          kind: "collection_actions_v1",
          actions: [
            {
              op: "add_record_ref",
              linked_record_id: evidence.record_id,
            },
          ],
        },
      },
    ],
  });
  const currentRow = await patchRecord(page, row.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: linkedRow.row_version,
    client_txn_id: uniqueTxn("e702-unrelated"),
    changes: [
      {
        field_key: "timeline.activity_synopsis_text",
        value: "revision-history unrelated later edit",
      },
    ],
  });

  await overflowHistory(
    page,
    row.record_id,
    "revision-history unrelated later edit",
  );
  const history = await fetchFullRecordHistory(page, row.record_id);
  const rollbackIndex = history.items.findIndex(
    (item) =>
      item.available_rollback_actions.includes("history_entry") &&
      item.diff_summary.units.some(
        (unit) => unit.kind === "evidence_association",
      ),
  );
  expect(rollbackIndex).toBeGreaterThanOrEqual(100);
  const rollbackItem = historyItemAt(history, rollbackIndex);

  const listener = await page.context().newPage();
  try {
    const socketMonitor = installIncidentSocketMonitor(listener, incidentId);
    await openTimelineSurface(listener, incidentId);
    await socketMonitor.waitForMessage("hello_ack");
    await openTimelineSurface(page, incidentId);
    await clickTimelineRowAction(
      page,
      row.record_id,
      rowHistoryOpenButtonTestId(row.record_id),
    );
    await page.getByTestId(rowHistoryReadControlTestId("load-older")).click();
    const evidenceEvent = page.getByTestId(
      rowHistoryItemTestId({ historyItemRef: rollbackItem.history_item_ref }),
    );
    await expect(evidenceEvent.locator(":scope > strong")).toHaveText(
      "Evidence association added",
    );
    await expect(evidenceEvent.locator(":scope > p").first()).toHaveText(
      `Changed by Identifier ${rollbackItem.actor_user_id}`,
    );
    await openHistoryEventDetails(page, rollbackItem.history_item_ref);
    await expect(
      page.getByTestId(historyActionTestId(rollbackItem, "history_entry")),
    ).toBeVisible();
    const rollbackResponse = page.waitForResponse(
      (response) =>
        response.request().method() === "POST" &&
        response.url().endsWith(`/api/v1/records/${row.record_id}/rollback`),
    );
    await page
      .getByTestId(historyActionTestId(rollbackItem, "history_entry"))
      .click();
    await page
      .getByTestId(
        rowHistoryRollbackConfirmButtonTestId({
          action: "history_entry",
          historyItemRef: rollbackItem.history_item_ref,
        }),
      )
      .click();
    const response = await rollbackResponse;
    expect(response.ok()).toBeTruthy();
    const rollbackBody = JSON.parse(response.request().postData() ?? "{}");
    expect(rollbackBody.target).toEqual({
      kind: "history_entry",
      history_entry_ref: rollbackItem.history_entry_ref,
    });
    expect(Object.keys(rollbackBody.target).sort()).toEqual([
      "history_entry_ref",
      "kind",
    ]);
    await socketMonitor.waitForMessage("record_changed", {
      matches: (message) =>
        message.payload?.record_id === row.record_id &&
        Array.isArray(message.payload?.affected_views) &&
        message.payload.affected_views.some(
          (view: { change_kind?: string; view_schema_id?: string }) =>
            view.view_schema_id === timelineViewSchemaId &&
            view.change_kind === "invalidate",
        ),
    });

    const rows = await queryViewRows(page, incidentId, timelineViewSchemaId);
    const afterRollback = findRow(rows, row.record_id);
    expect(
      collectionItems(afterRollback, "timeline.attached_evidence_ids").some(
        (item) => item.linked_record_id === evidence.record_id,
      ),
    ).toBe(false);
    expect(afterRollback.cells["timeline.activity_synopsis_text"]?.value).toBe(
      "revision-history unrelated later edit",
    );
    expect(currentRow.cells["timeline.activity_synopsis_text"]?.value).toBe(
      "revision-history unrelated later edit",
    );
  } finally {
    await listener.close();
  }
});

test("soft-deletes and restores a row with tombstone concurrency", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("REVISION-DELETE-RESTORE"),
    "History revision-history delete restore",
  );
  const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("e703-row"),
    "timeline.activity_synopsis_text": "revision-history delete restore row",
  });

  const listener = await page.context().newPage();
  const socketMonitor = installIncidentSocketMonitor(listener, incidentId);
  await openTimelineSurface(listener, incidentId);
  await socketMonitor.waitForMessage("hello_ack");
  await openTimelineSurface(page, incidentId);
  await clickTimelineRowAction(
    page,
    row.record_id,
    rowHistoryOpenButtonTestId(row.record_id),
  );
  await expect(page.getByTestId(rowHistoryDeleteButtonTestId())).toBeVisible();

  const deleteResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "DELETE" &&
      response.url().endsWith(`/api/v1/records/${row.record_id}`),
  );
  await page.getByTestId(rowHistoryDeleteButtonTestId()).click();
  await page
    .getByTestId(
      rowHistoryDestructiveConfirmButtonTestId({ operation: "delete" }),
    )
    .click();
  const deleted = await deleteResponse;
  expect(deleted.ok(), await deleted.text()).toBeTruthy();
  const deleteBody = JSON.parse(deleted.request().postData() ?? "{}");
  expect(deleteBody.base_row_version).toBe(row.row_version);
  const removeMessage = await socketMonitor.waitForMessage("record_changed", {
    matches: (message) =>
      message.payload?.record_id === row.record_id &&
      Array.isArray(message.payload?.affected_views) &&
      message.payload.affected_views.some(
        (view: { change_kind?: string }) => view.change_kind === "remove",
      ),
  });
  const tombstoneRowVersion = Number(removeMessage.payload.row_version);
  expect(tombstoneRowVersion).toBeGreaterThan(row.row_version);

  await expect(page.getByTestId(rowHistoryRestoreButtonTestId())).toBeVisible();
  const restoreResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response.url().endsWith(`/api/v1/records/${row.record_id}/restore`),
  );
  await page.getByTestId(rowHistoryRestoreButtonTestId()).click();
  await page
    .getByTestId(
      rowHistoryDestructiveConfirmButtonTestId({ operation: "restore" }),
    )
    .click();
  const restored = await restoreResponse;
  expect(restored.ok()).toBeTruthy();
  const restoreBody = JSON.parse(restored.request().postData() ?? "{}");
  expect(restoreBody.base_row_version).toBe(tombstoneRowVersion);
  await socketMonitor.waitForMessage("record_changed", {
    matches: (message) =>
      message.payload?.record_id === row.record_id &&
      Array.isArray(message.payload?.affected_views) &&
      message.payload.affected_views.some(
        (view: { change_kind?: string }) => view.change_kind === "invalidate",
      ),
  });

  await openTimelineSurface(page, incidentId);
  await scrollGridCellIntoView({
    cellKey: "timeline.activity_synopsis_text",
    page,
    recordId: row.record_id,
    surface: timelineViewSchemaId,
  });
  await expect(
    page.getByTestId(
      rowCellTestId(row.record_id, "timeline.activity_synopsis_text"),
    ),
  ).toHaveText("revision-history delete restore row");
  await listener.close();
});

test("whole-row restore appends a new attributed revision", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("REVISION-ROW-RESTORE"),
    "History revision-history whole row restore",
  );
  const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("e704-row"),
    "timeline.activity_synopsis_text": "revision-history original",
  });
  const snapshot = await patchRecord(page, row.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: row.row_version,
    client_txn_id: uniqueTxn("e704-snapshot"),
    changes: [
      {
        field_key: "timeline.activity_synopsis_text",
        value: "revision-history historical snapshot",
      },
    ],
  });
  await patchRecord(page, row.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: snapshot.row_version,
    client_txn_id: uniqueTxn("e704-current"),
    changes: [
      {
        field_key: "timeline.activity_synopsis_text",
        value: "revision-history current value",
      },
    ],
  });
  const historyBefore = await fetchFullRecordHistory(page, row.record_id);
  const restoreIndex = historyBefore.items.findIndex(
    (item) =>
      item.available_rollback_actions.includes("row_restore") &&
      item.revision_no === snapshot.row_version,
  );
  expect(restoreIndex).toBeGreaterThanOrEqual(0);
  const restoreItem = historyItemAt(historyBefore, restoreIndex);

  await openTimelineSurface(page, incidentId);
  await clickTimelineRowAction(
    page,
    row.record_id,
    rowHistoryOpenButtonTestId(row.record_id),
  );
  await openHistoryEventDetails(page, restoreItem.history_item_ref);
  await expect(
    page.getByTestId(historyActionTestId(restoreItem, "row_restore")),
  ).toBeVisible();
  const restoreResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response.url().endsWith(`/api/v1/records/${row.record_id}/rollback`),
  );
  await page
    .getByTestId(historyActionTestId(restoreItem, "row_restore"))
    .click();
  await page
    .getByTestId(
      rowHistoryRollbackConfirmButtonTestId({
        action: "row_restore",
        historyItemRef: restoreItem.history_item_ref,
      }),
    )
    .click();
  const response = await restoreResponse;
  expect(response.ok()).toBeTruthy();
  const requestBody = JSON.parse(response.request().postData() ?? "{}");
  expect(requestBody.target).toEqual({
    kind: "row_restore",
    restore_to_revision_no: restoreItem.revision_no,
  });

  await openTimelineSurface(page, incidentId);
  await scrollGridCellIntoView({
    cellKey: "timeline.activity_synopsis_text",
    page,
    recordId: row.record_id,
    surface: timelineViewSchemaId,
  });
  await expect(
    page.getByTestId(
      rowCellTestId(row.record_id, "timeline.activity_synopsis_text"),
    ),
  ).toHaveText("revision-history historical snapshot");
  const historyAfter = await fetchFullRecordHistory(page, row.record_id);
  expect(historyAfter.items.length).toBeGreaterThan(historyBefore.items.length);
  expect(
    historyAfter.items.some(
      (item) => item.change_set_id === restoreItem.change_set_id,
    ),
  ).toBe(true);
  const appendedItem = historyAfter.items.find(
    (item) =>
      item.operation === "row_restore" &&
      item.revision_no === historyAfter.row_version,
  );
  if (appendedItem === undefined) {
    throw new Error("missing appended row_restore history item");
  }
  expect(appendedItem.change_set_id).not.toBe(restoreItem.change_set_id);
  expect(appendedItem.operation).toBe("row_restore");
  expect(appendedItem.actor_user_id).not.toBe("");
  expect(appendedItem.committed_at).not.toBe("");
  expect(appendedItem.committed_at).toMatch(
    /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z$/,
  );
  expect(Number.isNaN(new Date(appendedItem.committed_at).getTime())).toBe(
    false,
  );
});

test("rolls back a merge change set from row history", async ({ page }) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("REVISION-MERGE-ROLLBACK"),
    "History revision-history merge rollback",
  );
  const survivor = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("e705-survivor"),
    "host.display_name": "revision-history survivor",
    "host.hostname": "e705-survivor",
  });
  const loser = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("e705-loser"),
    "host.display_name": "revision-history loser",
    "host.hostname": "e705-loser",
    "host.fqdn": "e705-loser.example.test",
    "host.aliases": aliasCollectionActionsPayload([
      "revision-history loser alias",
    ]),
  });
  const timeline = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("e705-timeline"),
    "timeline.activity_synopsis_text":
      "revision-history dependent timeline row",
    [hostRefsFieldKey]: collectionActionsPayload([
      "revision-history loser alias",
    ]),
  });
  const hostMention = requireItemByRawText(
    collectionItems(timeline, hostRefsFieldKey),
    "revision-history loser alias",
  );
  await patchRecord(page, timeline.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: timeline.row_version,
    client_txn_id: uniqueTxn("e705-resolve-host"),
    changes: [
      {
        field_key: hostRefsFieldKey,
        action_payload: {
          kind: "collection_actions_v1",
          actions: [
            {
              op: "resolve_item",
              item_ref: String(hostMention.item_ref),
              resolved_record_id: loser.record_id,
            },
          ],
        },
      },
    ],
  });

  const mergeResponse = await page.request.post(
    `${apiBase}/api/v1/records/${survivor.record_id}/merge`,
    {
      headers: await csrfHeaders(page),
      data: {
        loser_record_id: loser.record_id,
        survivor_base_row_version: survivor.row_version,
        loser_base_row_version: loser.row_version,
        client_txn_id: uniqueTxn("e705-merge"),
        reason: "History revision-history browser merge",
      },
    },
  );
  expect(mergeResponse.ok()).toBeTruthy();
  const mergeData = (await mergeResponse.json()) as {
    data: { change_set_id: string; survivor_row_version: number };
  };

  await overflowHistory(
    page,
    timeline.record_id,
    "revision-history dependent timeline row",
  );
  const history = await fetchFullRecordHistory(page, timeline.record_id);
  const mergeIndex = history.items.findIndex(
    (item) =>
      item.change_set_id === mergeData.data.change_set_id &&
      item.available_rollback_actions.includes("change_set"),
  );
  expect(mergeIndex).toBeGreaterThanOrEqual(100);
  const mergeItem = historyItemAt(history, mergeIndex);

  await openTimelineSurface(page, incidentId);
  await clickTimelineRowAction(
    page,
    timeline.record_id,
    rowHistoryOpenButtonTestId(timeline.record_id),
  );
  await page.getByTestId(rowHistoryReadControlTestId("load-older")).click();
  await openHistoryEventDetails(page, mergeItem.history_item_ref);
  await expect(
    page.getByTestId(historyActionTestId(mergeItem, "change_set")),
  ).toBeVisible();

  const rollbackResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response.url().endsWith(`/api/v1/records/${timeline.record_id}/rollback`),
  );
  await page.getByTestId(historyActionTestId(mergeItem, "change_set")).click();
  await page
    .getByTestId(
      rowHistoryRollbackConfirmButtonTestId({
        action: "change_set",
        historyItemRef: mergeItem.history_item_ref,
      }),
    )
    .click();
  const response = await rollbackResponse;
  expect(response.ok()).toBeTruthy();
  const rollbackBody = JSON.parse(response.request().postData() ?? "{}");
  expect(rollbackBody.target).toEqual({
    kind: "change_set",
    change_set_id: mergeData.data.change_set_id,
  });
  expect(rollbackBody.base_row_version).toBe(history.row_version);

  const rows = await queryViewRows(page, incidentId, hostsViewSchemaId);
  const survivorAfter = findRow(rows, survivor.record_id);
  const loserAfter = findRow(rows, loser.record_id);
  expect(survivorAfter.row_version).toBeGreaterThan(
    mergeData.data.survivor_row_version,
  );
  expect(survivorAfter.cells["host.fqdn"]?.value ?? "").toBe("");
  expect(loserAfter.cells["host.fqdn"]?.value).toBe("e705-loser.example.test");
  await openHostSurface(page, incidentId);
  await expect(
    page.getByTestId(gridRowTestId(hostsViewSchemaId, loser.record_id)),
  ).toBeVisible();
});

async function openTimelineSurface(page: Page, incidentId: string) {
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(
      timelineViewSchemaId,
    )}`,
  );
  await expect(
    page.getByTestId(gridShellTestId(timelineViewSchemaId)),
  ).toBeVisible();
}

async function openHostSurface(page: Page, incidentId: string) {
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(
      hostsViewSchemaId,
    )}`,
  );
  await expect(
    page.getByTestId(gridShellTestId(hostsViewSchemaId)),
  ).toBeVisible();
}

async function overflowHistory(
  page: Page,
  recordId: string,
  finalValue: string,
) {
  test.setTimeout(180_000);
  let version = (await fetchFullRecordHistory(page, recordId)).row_version;
  for (let index = 0; index <= 100; index++) {
    const row = await patchRecord(page, recordId, {
      view_schema_id: timelineViewSchemaId,
      base_row_version: version,
      client_txn_id: uniqueTxn("independent-history-overflow"),
      changes: [
        {
          field_key: "timeline.activity_synopsis_text",
          value:
            index === 100 ? finalValue : `Independent retained edit ${index}`,
        },
      ],
    });
    version = row.row_version;
  }
}
