import type {
  CollectionActionsV1,
  RecordHistoryData,
  RecordHistoryItem,
} from "@cartulary/protocol-ts/http";
import {
  scrollGridCellIntoView,
  scrollGridTargetIntoView,
} from "@cartulary/test-utils/grid";
import {
  currentIncidentRoleTestId,
  draftCellTestId,
  entityInspectButtonTestId,
  entityInspectorTestId,
  gridShellTestId,
  relationshipChipTestId,
  relationshipItemsTestId,
  rowCellTestId,
  rowHistoryActionTestId,
  rowHistoryDeleteButtonTestId,
  rowHistoryDestructiveConfirmButtonTestId,
  rowHistoryDestructiveConfirmPanelTestId,
  rowHistoryMessageTestId,
  rowHistoryOpenButtonTestId,
  rowHistoryPanelTestId,
  rowHistoryRestoreButtonTestId,
  rowHistoryRollbackCancelButtonTestId,
  rowHistoryRollbackConfirmButtonTestId,
  rowHistoryRollbackPreviewTestId,
  savedViewOptionTestId,
  savedViewSelectorTestId,
  saveStateTestId,
  surfaceTabTestId,
  timelineInspectorSectionTestId,
  timelineInspectorTestId,
  timelineMutationSubstrateReadyTestId,
  timelineScalarEditorTestId,
  workbookInspectorCloseButtonTestId,
  workbookInspectorToggleTestId,
} from "@cartulary/ui-contracts";
import {
  evidenceViewSchemaId,
  hostsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { waitForCommittedRowSummary } from "./measurement/timingSupport";
import { csrfHeaders } from "./support/auth/browserSession";
import {
  collectionActionsPayload,
  collectionItems,
  hostRefsFieldKey,
  requireItemByRawText,
} from "./support/entities/mentions";
import { createIncident } from "./support/incidents/fixtures";
import { createIncidentMemberUser } from "./support/incidents/memberships";
import { apiBase } from "./support/runtime/configuration";
import {
  uniqueEmail,
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { installOwnedRoute } from "./support/transport/requestInterception";
import {
  fetchRecordHistory,
  openHistoryEventDetails,
} from "./support/workbook/history";
import {
  createViewRow,
  patchRecord,
  queryViewRows,
} from "./support/workbook/query";
import { openRecoveryItem } from "./support/workbook/recovery";
import {
  activateCommittedGridCell,
  clickTimelineRowAction,
  ensureTimelineGridTargetVisible,
  openTimelineInspector,
} from "./support/workbook/rowMutations";
import { createSavedView } from "./support/workbook/savedViews";

type IncidentMembershipRecord = {
  membership_version: number;
  role: string;
  user_id: string;
};

function attachedEvidencePayload(recordId: string): CollectionActionsV1 {
  return {
    kind: "collection_actions_v1",
    actions: [
      {
        op: "add_record_ref",
        linked_record_id: recordId,
      },
    ],
  };
}

function historyActionTestId(
  item: RecordHistoryItem,
  action: RecordHistoryItem["available_rollback_actions"][number],
) {
  return rowHistoryActionTestId({
    action,
    historyItemRef: item.history_item_ref,
  });
}

function rollbackPreviewAnchor(
  item: RecordHistoryItem,
  action: RecordHistoryItem["available_rollback_actions"][number],
) {
  return {
    action,
    historyItemRef: item.history_item_ref,
  };
}

function requireHistoryEntryAction(history: RecordHistoryData) {
  const item =
    history.items.find(
      (candidate) =>
        candidate.available_rollback_actions.includes("history_entry") &&
        typeof candidate.history_entry_ref === "string" &&
        candidate.history_entry_ref.length > 0,
    ) ?? null;
  if (item === null) {
    throw new Error("missing history_entry rollback item");
  }
  return item;
}

test("Verify history and rollback preview/action use public route contracts, preserve retained history, and render public error envelopes.", async ({
  page,
}) => {
  await disableWorkbookSockets(page);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("WORKBOOKINSPECTORINTEGRATION"),
    "integration.inspector-history.row-01 rollback public envelope",
  );
  const evidence = await createViewRow(page, incidentId, evidenceViewSchemaId, {
    client_txn_id: uniqueTxn("workbook-inspector-integration-evidence"),
    "evidence.collector_party_text": "integration.inspector-history collector",
    "evidence.title": "integration.inspector-history attached evidence",
  });
  const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("workbook-inspector-integration-row"),
    "timeline.activity_synopsis_text":
      "integration.inspector-history rollback row",
  });
  const linkedRow = await patchRecord(page, row.record_id, {
    base_row_version: row.row_version,
    changes: [
      {
        action_payload: attachedEvidencePayload(evidence.record_id),
        field_key: "timeline.attached_evidence_ids",
      },
    ],
    client_txn_id: uniqueTxn("workbook-inspector-integration-link"),
    view_schema_id: timelineViewSchemaId,
  });
  const history = await fetchRecordHistory(page, row.record_id);
  const rollbackItem = requireHistoryEntryAction(history);
  const rollbackAnchor = rollbackPreviewAnchor(rollbackItem, "history_entry");

  await openTimelineSurface(page, incidentId);
  await clickTimelineRowAction(
    page,
    row.record_id,
    rowHistoryOpenButtonTestId(row.record_id),
  );
  await expect(page.getByTestId(rowHistoryPanelTestId())).toBeVisible();
  await openHistoryEventDetails(page, rollbackItem.history_item_ref);
  await page
    .getByTestId(historyActionTestId(rollbackItem, "history_entry"))
    .click();
  await expect(
    page.getByTestId(rowHistoryRollbackPreviewTestId(rollbackAnchor)),
  ).toContainText(rollbackItem.history_item_ref);
  await page
    .getByTestId(rowHistoryRollbackCancelButtonTestId(rollbackAnchor))
    .click();
  await expect(
    page.getByTestId(rowHistoryRollbackPreviewTestId(rollbackAnchor)),
  ).toHaveCount(0);

  await openHistoryEventDetails(page, rollbackItem.history_item_ref);
  await page
    .getByTestId(historyActionTestId(rollbackItem, "history_entry"))
    .click();
  await expect(
    page.getByTestId(rowHistoryRollbackPreviewTestId(rollbackAnchor)),
  ).toBeVisible();
  await patchRecord(page, row.record_id, {
    base_row_version: linkedRow.row_version,
    changes: [
      {
        field_key: "timeline.activity_synopsis_text",
        value: "integration.inspector-history stale server update",
      },
    ],
    client_txn_id: uniqueTxn("workbook-inspector-integration-stale"),
    view_schema_id: timelineViewSchemaId,
  });

  const rollbackRequests: string[] = [];
  page.on("request", (request) => {
    if (
      request.method() === "POST" &&
      request.url().endsWith(`/api/v1/records/${row.record_id}/rollback`)
    )
      rollbackRequests.push(request.postData() ?? "");
  });
  await page
    .getByTestId(rowHistoryRollbackConfirmButtonTestId(rollbackAnchor))
    .click();
  await expect(page.getByTestId(rowHistoryMessageTestId())).toContainText(
    "Review current history",
  );
  expect(rollbackRequests).toEqual([]);
  const reviewedHistory = await fetchRecordHistory(page, row.record_id);
  await openHistoryEventDetails(page, rollbackItem.history_item_ref);
  await page
    .getByTestId(historyActionTestId(rollbackItem, "history_entry"))
    .click();
  await expect(
    page.getByTestId(rowHistoryRollbackPreviewTestId(rollbackAnchor)),
  ).toBeVisible();
  // A second peer edit lands after the final admitted read, exercising the authoritative 409.
  await installOwnedRoute(
    page,
    `**/api/v1/records/${row.record_id}/history`,
    async (route) => {
      const reviewedResponse = await route.fetch();
      await patchRecord(page, row.record_id, {
        base_row_version: reviewedHistory.row_version,
        client_txn_id: uniqueTxn("workbook-inspector-dispatch-race"),
        view_schema_id: timelineViewSchemaId,
        changes: [
          {
            field_key: "timeline.activity_synopsis_text",
            value: "Peer edit after the final history read",
          },
        ],
      });
      await route.fulfill({ response: reviewedResponse });
    },
    { times: 1 },
  );
  const rollbackResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response.url().endsWith(`/api/v1/records/${row.record_id}/rollback`),
  );
  await page
    .getByTestId(rowHistoryRollbackConfirmButtonTestId(rollbackAnchor))
    .click();
  const response = await rollbackResponse;
  expect(response.status()).toBe(409);
  const responseBody = (await response.json()) as {
    error: { code: string };
  };
  expect(responseBody.error.code).toBe("row_version_conflict");
  const requestBody = JSON.parse(response.request().postData() ?? "{}");
  expect(requestBody.base_row_version).toBe(reviewedHistory.row_version);
  expect(requestBody.target).toEqual({
    history_entry_ref: rollbackItem.history_entry_ref,
    kind: "history_entry",
  });
  expect(String(requestBody.client_txn_id)).toMatch(
    /^history-rollback-[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/u,
  );
  await expect(page.getByTestId(rowHistoryMessageTestId())).toContainText(
    "row_version_conflict",
  );
  await openHistoryEventDetails(page, rollbackItem.history_item_ref);
  await openHistoryEventDetails(page, rollbackItem.history_item_ref);
  await expect(
    page.getByTestId(historyActionTestId(rollbackItem, "history_entry")),
  ).toBeVisible();
});

test("Verify inspector Details, Relationships, Evidence, History, rollback, and destructive-action authorization through public browser routes.", async ({
  browserScope,
  page,
  sessionTracker,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("WORKBOOKINSPECTOR"),
    "end-to-end.inspector-history.row-01 inspector row-local actions",
  );
  await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("workbook-inspector-fallback"),
    "timeline.activity_synopsis_text":
      "end-to-end.inspector-history fallback row",
  });
  const evidence = await createViewRow(page, incidentId, evidenceViewSchemaId, {
    client_txn_id: uniqueTxn("workbook-inspector-evidence"),
    "evidence.collector_party_text": "end-to-end.inspector-history collector",
    "evidence.title": "end-to-end.inspector-history attached evidence",
  });
  const target = await createViewRow(page, incidentId, timelineViewSchemaId, {
    [hostRefsFieldKey]: collectionActionsPayload([
      "end-to-end.inspector-history stable host",
    ]),
    client_txn_id: uniqueTxn("workbook-inspector-target"),
    "timeline.raw_activity_text":
      "end-to-end.inspector-history detailed inspector body",
    "timeline.activity_synopsis_text":
      "end-to-end.inspector-history selected row",
  });
  const linkedTarget = await patchRecord(page, target.record_id, {
    base_row_version: target.row_version,
    changes: [
      {
        action_payload: attachedEvidencePayload(evidence.record_id),
        field_key: "timeline.attached_evidence_ids",
      },
    ],
    client_txn_id: uniqueTxn("workbook-inspector-link"),
    view_schema_id: timelineViewSchemaId,
  });
  const hostItem = requireItemByRawText(
    collectionItems(linkedTarget, hostRefsFieldKey),
    "end-to-end.inspector-history stable host",
  );
  const attachedEvidenceItem =
    collectionItems(linkedTarget, "timeline.attached_evidence_ids").find(
      (item) => item.linked_record_id === evidence.record_id,
    ) ?? null;
  expect(String(attachedEvidenceItem?.item_ref ?? "")).not.toBe("");
  const history = await fetchRecordHistory(page, target.record_id);
  const rollbackItem = requireHistoryEntryAction(history);
  const rollbackAnchor = rollbackPreviewAnchor(rollbackItem, "history_entry");

  await openTimelineSurface(page, incidentId);
  await scrollGridCellIntoView({
    cellKey: "timeline.activity_synopsis_text",
    page,
    recordId: target.record_id,
    surface: timelineViewSchemaId,
  });
  await page
    .getByTestId(
      rowCellTestId(target.record_id, "timeline.activity_synopsis_text"),
    )
    .focus();
  await openTimelineInspector(page, target.record_id);
  for (const section of ["relationships", "evidence", "history"] as const) {
    await expect(
      page.getByTestId(timelineInspectorSectionTestId(section)),
    ).toBeVisible();
  }
  await page
    .locator('[data-inspector-edit-field="timeline.raw_activity_text"]')
    .click();
  await expect(
    page.getByTestId(
      timelineScalarEditorTestId({
        fieldKey: "timeline.raw_activity_text",
        recordId: target.record_id,
        surface: "inspector",
      }),
    ),
  ).toHaveValue("end-to-end.inspector-history detailed inspector body");
  await expect(
    page
      .getByTestId(relationshipItemsTestId(target.record_id, hostRefsFieldKey))
      .getByTestId(relationshipChipTestId(String(hostItem.item_ref))),
  ).toBeVisible();
  await expect(
    page.getByTestId(timelineInspectorSectionTestId("evidence")),
  ).toContainText("Attached evidence count: 0");

  await clickTimelineRowAction(
    page,
    target.record_id,
    rowHistoryOpenButtonTestId(target.record_id),
  );
  await openHistoryEventDetails(page, rollbackItem.history_item_ref);
  await expect(
    page.getByTestId(historyActionTestId(rollbackItem, "history_entry")),
  ).toBeVisible();
  await openHistoryEventDetails(page, rollbackItem.history_item_ref);
  await page
    .getByTestId(historyActionTestId(rollbackItem, "history_entry"))
    .click();
  await expect(
    page.getByTestId(rowHistoryRollbackPreviewTestId(rollbackAnchor)),
  ).toContainText(rollbackItem.history_item_ref);
  await page
    .getByTestId(rowHistoryRollbackCancelButtonTestId(rollbackAnchor))
    .click();

  await page.getByTestId(rowHistoryDeleteButtonTestId()).click();
  await expect(
    page.getByTestId(
      rowHistoryDestructiveConfirmPanelTestId({ operation: "delete" }),
    ),
  ).toContainText(target.record_id);
  const deleteResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "DELETE" &&
      response.url().endsWith(`/api/v1/records/${target.record_id}`),
  );
  await page
    .getByTestId(
      rowHistoryDestructiveConfirmButtonTestId({ operation: "delete" }),
    )
    .click();
  const deleted = await deleteResponse;
  expect(deleted.ok()).toBeTruthy();
  const deleteBody = JSON.parse(deleted.request().postData() ?? "{}");
  expect(deleteBody.base_row_version).toBe(linkedTarget.row_version);
  expect(String(deleteBody.client_txn_id)).toMatch(
    /^history-delete-[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/u,
  );
  const deletedEnvelope = (await deleted.json()) as {
    data: { row_version: number };
  };
  await expect(
    page.getByTestId(
      rowCellTestId(target.record_id, "timeline.activity_synopsis_text"),
    ),
  ).toHaveCount(0);
  await expect(page.getByTestId(rowHistoryPanelTestId())).toContainText(
    target.record_id,
  );
  await expect(page.getByTestId(rowHistoryRestoreButtonTestId())).toBeVisible();
  const restoreResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response.url().endsWith(`/api/v1/records/${target.record_id}/restore`),
  );
  await page.getByTestId(rowHistoryRestoreButtonTestId()).click();
  await expect(
    page.getByTestId(
      rowHistoryDestructiveConfirmPanelTestId({ operation: "restore" }),
    ),
  ).toContainText(target.record_id);
  await page
    .getByTestId(
      rowHistoryDestructiveConfirmButtonTestId({ operation: "restore" }),
    )
    .click();
  const restored = await restoreResponse;
  expect(restored.ok()).toBeTruthy();
  const restoreBody = JSON.parse(restored.request().postData() ?? "{}");
  expect(restoreBody.base_row_version).toBe(deletedEnvelope.data.row_version);
  expect(String(restoreBody.client_txn_id)).toMatch(
    /^history-restore-[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/u,
  );

  const memberPassword = "WorkbookInteractionReviewer1!";
  const member = await createIncidentMemberUser(page, incidentId, {
    display_name: "end-to-end.inspector-history reviewer",
    email: uniqueEmail("end-to-end.inspector-history-reviewer"),
    initial_password: memberPassword,
    role: "reviewer",
    is_deployment_admin: false,
    mfa_required: false,
  });
  const memberContext = await browserScope.newContext();
  const memberPage = await memberContext.newPage();
  {
    await disableWorkbookSockets(memberPage);
    await sessionTracker.loginTrackedUser(memberPage, {
      createdBy: "end-to-end.inspector-history.row-01",
      email: member.email,
      password: memberPassword,
      purpose: "row-local rollback authorization denial",
      userId: member.user_id,
    });
    const retainedHistory = await fetchRecordHistory(page, target.record_id);
    const retainedRollbackItem = requireHistoryEntryAction(retainedHistory);
    const retainedRollbackAnchor = rollbackPreviewAnchor(
      retainedRollbackItem,
      "history_entry",
    );
    await openTimelineSurface(memberPage, incidentId);
    await clickTimelineRowAction(
      memberPage,
      target.record_id,
      rowHistoryOpenButtonTestId(target.record_id),
    );
    await openHistoryEventDetails(
      memberPage,
      retainedRollbackItem.history_item_ref,
    );
    await expect(
      memberPage.getByTestId(
        historyActionTestId(retainedRollbackItem, "history_entry"),
      ),
    ).toBeVisible();
    await memberPage
      .getByTestId(historyActionTestId(retainedRollbackItem, "history_entry"))
      .click();
    await expect(
      memberPage.getByTestId(
        rowHistoryRollbackPreviewTestId(retainedRollbackAnchor),
      ),
    ).toContainText(retainedRollbackItem.history_item_ref);

    const memberMembership = await loadIncidentMembership(
      page,
      incidentId,
      member.user_id,
    );
    await patchIncidentMembershipRole(page, incidentId, {
      baseMembershipVersion: memberMembership.membership_version,
      role: "editor",
      userId: member.user_id,
    });

    const rollbackResponse = memberPage.waitForResponse(
      (response) =>
        response.request().method() === "POST" &&
        response.url().endsWith(`/api/v1/records/${target.record_id}/rollback`),
    );
    await memberPage
      .getByTestId(
        rowHistoryRollbackConfirmButtonTestId(retainedRollbackAnchor),
      )
      .click();
    const denied = await rollbackResponse;
    expect(denied.status()).toBe(403);
    const deniedBody = (await denied.json()) as {
      error: { code: string };
    };
    expect(deniedBody.error.code).toBe("authorization_denied");
    // The current editor membership still permits reading this incident and
    // its history. A denied rollback withdraws that action, not incident access.
    await expect(memberPage).toHaveURL(new RegExp(`incident_id=${incidentId}`));
    const account = memberPage.getByRole("button", {
      name: "Account and application navigation",
      exact: true,
    });
    await account.click();
    await expect(
      memberPage.getByTestId(currentIncidentRoleTestId()),
    ).toHaveText("Current incident role: editor");
    await account.click();
    await expect(memberPage.getByTestId(rowHistoryPanelTestId())).toContainText(
      target.record_id,
    );
    await expect(
      memberPage.getByTestId(
        historyActionTestId(retainedRollbackItem, "history_entry"),
      ),
    ).toHaveCount(0);
    await expect(
      memberPage.getByTestId(
        rowHistoryRollbackPreviewTestId(retainedRollbackAnchor),
      ),
    ).toHaveCount(0);
    // Read authority survives the action denial. Explicitly reload history;
    // the newly accepted page may present rollback only as disabled.
    await memberPage
      .getByTestId(rowHistoryPanelTestId())
      .getByRole("button", { name: /^(Open history|Refresh history)$/ })
      .click();
    await expect(
      memberPage.getByTestId(
        historyActionTestId(retainedRollbackItem, "history_entry"),
      ),
    ).toBeDisabled();
    await openRecoveryItem(
      memberPage,
      /^(Soft-delete row|Restore[^·]*|Reverse[^·]*) ·/,
    );
    const rejectedAction = memberPage.getByRole("region", {
      name: "History action recovery",
      exact: true,
    });
    await expect(rejectedAction).toContainText("Action not completed.");
    await expect(
      rejectedAction.getByRole("button", { name: "Review current history" }),
    ).toBeEnabled();
    await expect(
      rejectedAction.getByRole("button", { name: "Send again" }),
    ).toHaveCount(0);

    await browserScope.closeContext(memberContext);
  }
});

test("Verify default-closed inspector state, no-row state, surface switch config changes, saved-view switch over the same view_schema_id keeps the same config, closed incident read-only behavior, server-denied action behavior, and Timeline create/edit/paste without opening the inspector.", async ({
  browserScope,
  page,
  sessionTracker,
}) => {
  await disableWorkbookSockets(page);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("WORKBOOKHISTORY"),
    "end-to-end.inspector-history.row-02 view-schema inspector config",
  );
  const timelineSavedView = await createSavedView(page, incidentId, {
    display_name: "end-to-end.inspector-history.row-02 Timeline saved view",
    scope: "shared",
    view_schema_id: timelineViewSchemaId,
  });
  const timelineSeed = await createViewRow(
    page,
    incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("workbook-history-seed"),
      "timeline.raw_activity_text":
        "end-to-end.inspector-history.row-02 seed raw details",
      "timeline.activity_synopsis_text":
        "end-to-end.inspector-history.row-02 seed summary",
    },
  );
  const hostSeed = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("workbook-history-host"),
    "host.display_name": "end-to-end.inspector-history.row-02 host",
    "host.hostname": "end-to-end.inspector-history.row-02.example.test",
  });

  await openTimelineSurface(page, incidentId);
  await expect(
    page.getByTestId(timelineMutationSubstrateReadyTestId()),
  ).toBeVisible();
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  await page
    .getByTestId(workbookInspectorToggleTestId(timelineViewSchemaId))
    .click();
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveAttribute(
    "data-inspector-state",
    "no_row_selected",
  );
  await expect(
    page.getByText("Select a saved row to inspect its details."),
  ).toBeVisible();
  await expect(page.getByTestId(timelineInspectorTestId())).not.toContainText(
    "no_row_selected",
  );
  await page
    .getByTestId(workbookInspectorCloseButtonTestId(timelineViewSchemaId))
    .press("Escape");
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);

  await openTimelineInspector(page, timelineSeed.record_id);
  await expect(page.getByTestId(timelineInspectorTestId())).toBeVisible();
  const sameSurfaceSelector = page.getByTestId(
    savedViewSelectorTestId(timelineViewSchemaId),
  );
  await sameSurfaceSelector.click();
  await expect(
    page.getByTestId(
      savedViewOptionTestId(
        timelineViewSchemaId,
        timelineSavedView.saved_view_id,
      ),
    ),
  ).toHaveAttribute("data-view-schema-id", timelineViewSchemaId);
  const selectedQuery = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response.url().endsWith(`/views/${timelineViewSchemaId}/query`),
  );
  await page
    .getByTestId(
      savedViewOptionTestId(
        timelineViewSchemaId,
        timelineSavedView.saved_view_id,
      ),
    )
    .click();
  await selectedQuery;
  await expect(sameSurfaceSelector).toHaveAttribute(
    "data-selected-saved-view-id",
    timelineSavedView.saved_view_id,
  );
  await expect(page.locator('[data-grid-data-state="refreshing"]')).toHaveCount(
    0,
  );
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  await openTimelineInspector(page, timelineSeed.record_id);
  await expect(
    page.getByTestId(timelineInspectorSectionTestId("relationships")),
  ).toBeVisible();
  await page.reload();
  await expect(
    page.getByTestId(gridShellTestId(timelineViewSchemaId)),
  ).toBeVisible();
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);

  await openTimelineInspector(page, timelineSeed.record_id);
  await page.getByTestId(surfaceTabTestId(hostsViewSchemaId)).click();
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  await expect(
    page.getByTestId(gridShellTestId(hostsViewSchemaId)),
  ).toBeVisible();
  const hostInspectButtonTestId = entityInspectButtonTestId(
    "host",
    hostSeed.record_id,
  );
  await scrollGridTargetIntoView({
    page,
    surface: hostsViewSchemaId,
    targetTestId: hostInspectButtonTestId,
  });
  await page.getByTestId(hostInspectButtonTestId).click();
  await expect(page.getByTestId(entityInspectorTestId("host"))).toContainText(
    "end-to-end.inspector-history.row-02 host",
  );
  await page.getByTestId(surfaceTabTestId(timelineViewSchemaId)).click();
  await expect(page.getByTestId(entityInspectorTestId("host"))).toHaveCount(0);
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);

  const draftSummaryTestId = draftCellTestId("timeline.activity_synopsis_text");
  await scrollGridTargetIntoView({
    page,
    surface: timelineViewSchemaId,
    targetTestId: draftSummaryTestId,
  });
  const draftSummary = page.getByTestId(draftSummaryTestId);
  await draftSummary.fill(
    "end-to-end.inspector-history.row-02 hot path created",
  );
  await draftSummary.press("Enter");
  const created = await waitForCommittedRowSummary(page, {
    expectedSummary: "end-to-end.inspector-history.row-02 hot path created",
    surface: timelineViewSchemaId,
    timeoutMs: 5_000,
  });
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);

  const createdSummary = page.getByTestId(
    rowCellTestId(created.recordId, "timeline.activity_synopsis_text"),
  );
  await createdSummary.click();
  const createdSummaryEditor = page.getByTestId(
    timelineScalarEditorTestId({
      fieldKey: "timeline.activity_synopsis_text",
      recordId: created.recordId,
      surface: "grid",
    }),
  );
  await createdSummaryEditor.fill(
    "end-to-end.inspector-history.row-02 hot path edited",
  );
  await createdSummaryEditor.press("Tab");
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);

  const createdSummaryCell = createdSummary.locator(
    "xpath=ancestor::*[@role='gridcell'][1]",
  );
  await activateCommittedGridCell(createdSummaryCell);
  const pasteResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response
        .url()
        .includes(
          `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/clipboard-paste`,
        ),
  );
  await createdSummary.evaluate((element) => {
    const data = new DataTransfer();
    data.setData(
      "text/plain",
      [
        "end-to-end.inspector-history.row-02 pasted first",
        "end-to-end.inspector-history.row-02 pasted second",
      ].join("\n"),
    );
    element.dispatchEvent(
      new ClipboardEvent("paste", {
        bubbles: true,
        cancelable: true,
        clipboardData: data,
      }),
    );
  });
  await expect((await pasteResponse).ok()).toBeTruthy();
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  const timelineRows = await queryViewRows(
    page,
    incidentId,
    timelineViewSchemaId,
  );
  expect(
    timelineRows.filter((row) =>
      String(
        (row.cells as Record<string, { value: unknown }>)[
          "timeline.activity_synopsis_text"
        ]?.value ?? "",
      ).startsWith("end-to-end.inspector-history.row-02 pasted "),
    ),
  ).toHaveLength(2);

  const memberPassword = "WorkbookInteractionInspectorViewer1!";
  const member = await createIncidentMemberUser(page, incidentId, {
    display_name: "end-to-end.inspector-history.row-02 viewer",
    email: uniqueEmail("end-to-end.inspector-history.row-02-viewer"),
    initial_password: memberPassword,
    role: "viewer",
    is_deployment_admin: false,
    mfa_required: false,
  });
  const memberContext = await browserScope.newContext();
  const memberPage = await memberContext.newPage();
  {
    await disableWorkbookSockets(memberPage);
    await sessionTracker.loginTrackedUser(memberPage, {
      createdBy: "end-to-end.inspector-history.row-02",
      email: member.email,
      password: memberPassword,
      purpose: "inspector-backed record action denial",
      userId: member.user_id,
    });
    const deniedDelete = await memberPage.request.delete(
      `${apiBase}/api/v1/records/${timelineSeed.record_id}`,
      {
        headers: await csrfHeaders(memberPage),
        data: {
          base_row_version: timelineSeed.row_version,
          client_txn_id: uniqueTxn("workbook-history-denied-delete"),
        },
      },
    );
    expect(deniedDelete.status()).toBe(403);
    const deniedBody = (await deniedDelete.json()) as {
      error: { code: string };
    };
    expect(deniedBody.error.code).toBe("authorization_denied");

    await browserScope.closeContext(memberContext);
  }
});

test("An open grid editor stays open and keeps its text while Record follows selection to its row.", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RECORDFOLLOW"),
    "Record follows selection beside an open editor",
  );
  const summaryField = "timeline.activity_synopsis_text";
  const first = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("record-follow-first"),
    [summaryField]: "Record follow first row",
  });
  const second = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("record-follow-second"),
    [summaryField]: "Record follow second row",
  });
  await openTimelineSurface(page, incidentId);
  await expect(
    page.getByTestId(timelineMutationSubstrateReadyTestId()),
  ).toBeVisible();
  await openTimelineInspector(page, first.record_id);
  const inspector = page.getByTestId(timelineInspectorTestId());
  await expect(inspector).toHaveAttribute("data-record-id", first.record_id);

  // One pointer gesture selects the second row and opens its Summary editor.
  // Record follows the selection, and the editor that gesture opened stays
  // open with focus (Core 04 AC-627).
  const secondSummary = rowCellTestId(second.record_id, summaryField);
  await ensureTimelineGridTargetVisible(page, secondSummary);
  await page.getByTestId(secondSummary).click({ position: { x: 3, y: 3 } });
  const editor = page.getByTestId(
    timelineScalarEditorTestId({
      fieldKey: summaryField,
      recordId: second.record_id,
      surface: "grid",
    }),
  );
  await expect(inspector).toHaveAttribute("data-record-id", second.record_id);
  await expect(editor).toBeVisible();
  await expect(editor).toBeFocused();

  // The same editor keeps taking text after Record has followed.
  await editor.pressSequentially(" edited");
  await expect(editor).toHaveValue("Record follow second row edited");
  await expect(editor).toBeFocused();
  await expect(inspector).toHaveAttribute("data-record-id", second.record_id);

  // Committing saves what the editor held through the follow.
  await editor.press("Enter");
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  await expect(page.getByTestId(secondSummary)).toContainText(
    "Record follow second row edited",
  );
  await expect(inspector).toHaveAttribute("data-record-id", second.record_id);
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

async function loadIncidentMembership(
  page: Page,
  incidentId: string,
  userId: string,
) {
  const response = await page.request.get(
    `${apiBase}/api/v1/incidents/${incidentId}/memberships`,
    { headers: await csrfHeaders(page) },
  );
  expect(response.ok()).toBeTruthy();
  const body = (await response.json()) as {
    data: { memberships: IncidentMembershipRecord[] };
  };
  const membership =
    body.data.memberships.find((candidate) => candidate.user_id === userId) ??
    null;
  if (membership === null) {
    throw new Error(`missing incident membership for ${userId}`);
  }
  return membership;
}

async function patchIncidentMembershipRole(
  page: Page,
  incidentId: string,
  options: {
    baseMembershipVersion: number;
    role: string;
    userId: string;
  },
) {
  const response = await page.request.patch(
    `${apiBase}/api/v1/incidents/${incidentId}/memberships/${options.userId}`,
    {
      headers: await csrfHeaders(page),
      data: {
        base_membership_version: options.baseMembershipVersion,
        role: options.role,
      },
    },
  );
  expect(response.ok()).toBeTruthy();
}

async function disableWorkbookSockets(page: Page) {
  await page.addInitScript(() => {
    class InspectorClosedWebSocket {
      static readonly CONNECTING = 0;
      static readonly OPEN = 1;
      static readonly CLOSING = 2;
      static readonly CLOSED = 3;

      readonly url: string;
      readyState = InspectorClosedWebSocket.CONNECTING;
      onclose: ((event: CloseEvent) => void) | null = null;
      onerror: ((event: Event) => void) | null = null;
      onmessage: ((event: MessageEvent) => void) | null = null;
      onopen: ((event: Event) => void) | null = null;

      constructor(url: string | URL) {
        this.url = String(url);
      }

      close() {
        this.readyState = InspectorClosedWebSocket.CLOSED;
        this.onclose?.(new CloseEvent("close"));
      }

      send() {}
    }

    Object.defineProperty(window, "WebSocket", {
      configurable: true,
      value: InspectorClosedWebSocket,
    });
  });
}
