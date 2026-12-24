import {
  autoResolutionNoticeTestId,
  autoResolutionReviewButtonTestId,
  autoResolutionUndoButtonTestId,
  mentionDismissButtonTestId,
  mentionItemTestId,
  mentionResolveExistingButtonTestId,
  mentionResolveTargetSelectTestId,
  mentionRestoreUnresolvedButtonTestId,
  relationshipChipTestId,
  relationshipItemsTestId,
  rowHistoryPanelTestId,
  timelineInspectorTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import {
  hostsViewSchemaId,
  identitiesViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page, Route } from "@playwright/test";
import { admitIRCorpus } from "../../../tools/harness/fixtures/ir-incident.mjs";
import { expect, test } from "./fixtures";
import {
  addRelationshipTokenViaUI,
  aliasCollectionActionsPayload,
  collectionActionsPayload,
  collectionItems,
  findRow,
  hostRefsFieldKey,
  identityRefsFieldKey,
  publicEntityMentionId,
  readMentionAction,
  readMentionActionRequest,
  requireItemByRawText,
  waitForMentionAction,
} from "./support/entities/mentions";
import { createIncident } from "./support/incidents/fixtures";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import {
  installOwnedRoute,
  removeOwnedRoute,
} from "./support/transport/requestInterception";
import {
  fetchFullRecordHistory,
  openHistoryEventDetails,
} from "./support/workbook/history";
import { createViewRow, queryViewRows } from "./support/workbook/query";
import { openTimelineInspector } from "./support/workbook/rowMutations";

const exactScenarioTitle =
  "Verify manual mention resolution, dismissal, auto-resolution disclosure, and undo through public mutation routes and refreshed rows.";

test("IR shared host and identity aliases require explicit selection and retain dismissal history", async ({
  page,
}, info) => {
  const corpus = await admitIRCorpus(info.outputPath("ir-alias-inputs"));
  const expected = JSON.parse(
    corpus.read("ir-incident/v1/expected.json").toString(),
  ) as { ambiguous_aliases: Record<string, string[]> };
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("IR-ALIASES"),
    "Explicit incident alias investigation",
  );
  for (const [alias, view, prefix, canonical, field] of [
    ["research-files", hostsViewSchemaId, "host", "hostname", hostRefsFieldKey],
    [
      "nsr-admin",
      identitiesViewSchemaId,
      "identity",
      "upn",
      identityRefsFieldKey,
    ],
  ] as const) {
    const names = expected.ambiguous_aliases[alias];
    if (names?.length !== 2)
      throw new Error("Missing independent ambiguous alias expectation");
    const chosenName = names[1];
    if (!chosenName) throw new Error("Missing second alias candidate");
    const targets = [];
    for (const name of names)
      targets.push(
        await createViewRow(page, incidentId, view, {
          client_txn_id: uniqueTxn("ir-alias-target"),
          [`${prefix}.display_name`]: name,
          [`${prefix}.${canonical}`]: name,
          [`${prefix}.aliases`]: aliasCollectionActionsPayload([alias]),
        }),
      );
    const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
      client_txn_id: uniqueTxn("ir-alias-mention"),
      "timeline.activity_synopsis_text": `Investigate ${alias}`,
      [field]: collectionActionsPayload([alias]),
    });
    const mention = requireItemByRawText(collectionItems(row, field), alias);
    expect(mention.resolved_record_id ?? null).toBeNull();
    await page.goto(`/?incident_id=${incidentId}`);
    await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
    await openTimelineInspector(page, row.record_id);
    await page.getByTestId(mentionItemTestId(String(mention.item_ref))).click();
    await expect(
      page.getByTestId(mentionResolveExistingButtonTestId()),
    ).toBeDisabled();
    await page.getByTestId(mentionResolveTargetSelectTestId()).fill(alias);
    for (const name of names)
      await expect(
        page.getByRole("option", { name, exact: true }),
      ).toBeVisible();
    await page.getByRole("option", { name: chosenName, exact: true }).click();
    const resolving = waitForMentionAction(page, mention);
    await page.getByTestId(mentionResolveExistingButtonTestId()).click();
    const resolved = await readMentionAction(await resolving, row.record_id);
    expect(resolved.data.entity_mention.resolved_record_id).toBe(
      targets[1]?.record_id,
    );
    await expect(page.getByTestId(timelineInspectorTestId())).toContainText(
      chosenName,
    );
    const dismissing = waitForMentionAction(page, mention);
    await page.getByTestId(mentionDismissButtonTestId()).click();
    const dismissed = await readMentionAction(await dismissing, row.record_id);
    expect(dismissed.data.entity_mention.resolution_status).toBe("dismissed");
    await expect(
      page.getByTestId(mentionItemTestId(String(mention.item_ref))),
    ).toHaveAccessibleName(`Dismissed mention: ${alias}`);
    await page.reload();
    await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
    await openTimelineInspector(page, row.record_id);
    const current = await refreshedTimelineRow(page, incidentId, row.record_id);
    expect(collectionItems(current, field)).toHaveLength(0);
    await page
      .getByRole("button", { name: "Open history", exact: true })
      .press("Enter");
    const history = await fetchFullRecordHistory(page, row.record_id);
    expect(history.items.length).toBeGreaterThanOrEqual(3);
    const historyPanel = page.getByTestId(rowHistoryPanelTestId());
    for (const item of history.items)
      await openHistoryEventDetails(historyPanel, item.history_item_ref);
    await expect(historyPanel).toContainText(alias);
  }
});

test(exactScenarioTitle, async ({ page }) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("ENTITYMENTION"),
    "Evidence end-to-end.entity-linking.row-01",
  );
  const manualTarget = await createViewRow(
    page,
    incidentId,
    hostsViewSchemaId,
    {
      client_txn_id: uniqueTxn("entity-mention-manual-target"),
      "host.display_name": "end-to-end.entity-linking Manual Target",
      "host.hostname": "entity-mention-manual-target.example.test",
    },
  );
  const autoTarget = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("entity-mention-auto-target"),
    "host.display_name": "end-to-end.entity-linking Auto Target",
    "host.hostname": "entity-mention-auto-target.example.test",
    "host.aliases": aliasCollectionActionsPayload(["ENTITYMENTION Auto Alias"]),
  });
  const correctionTarget = await createViewRow(
    page,
    incidentId,
    hostsViewSchemaId,
    {
      client_txn_id: uniqueTxn("entity-mention-correction-target"),
      "host.display_name": "end-to-end.entity-linking Corrected Target",
      "host.hostname": "entity-mention-corrected-target.example.test",
    },
  );
  const manualRawText = "ENTITYMENTION Manual Raw";
  const autoRawText = "ENTITYMENTION Auto Alias";
  const manualRow = await createViewRow(
    page,
    incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("entity-mention-manual-row"),
      "timeline.activity_synopsis_text":
        "end-to-end.entity-linking manual lifecycle row",
      [hostRefsFieldKey]: collectionActionsPayload([manualRawText]),
    },
  );
  const autoCorrectionRow = await createViewRow(
    page,
    incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("entity-mention-auto-correction-row"),
      "timeline.activity_synopsis_text":
        "end-to-end.entity-linking auto correction row",
    },
  );
  const autoUndoRow = await createViewRow(
    page,
    incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("entity-mention-auto-undo-row"),
      "timeline.activity_synopsis_text":
        "end-to-end.entity-linking auto undo row",
    },
  );
  const manualMention = requireItemByRawText(
    collectionItems(manualRow, hostRefsFieldKey),
    manualRawText,
  );

  await page.goto(`/?incident_id=${incidentId}`);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();

  await openTimelineInspector(page, manualRow.record_id);
  await page
    .getByTestId(mentionItemTestId(String(manualMention.item_ref)))
    .click();
  await expect(page.getByTestId(timelineInspectorTestId())).toContainText(
    manualRawText,
  );

  const manualResolveResponsePromise = waitForMentionAction(
    page,
    manualMention,
  );
  await page
    .getByTestId(mentionResolveTargetSelectTestId())
    .fill("end-to-end.entity-linking Manual Target");
  await page
    .getByRole("option", {
      name: "end-to-end.entity-linking Manual Target",
      exact: true,
    })
    .click();
  await page.getByTestId(mentionResolveExistingButtonTestId()).click();
  const manualResolveResponse = await manualResolveResponsePromise;
  const manualResolveEnvelope = await readMentionAction(
    manualResolveResponse,
    manualRow.record_id,
  );
  const manualResolveBody = readMentionActionRequest(manualResolveResponse);
  expect(manualResolveBody).toMatchObject({
    base_mention_row_version: manualMention.mention_row_version,
    action: "resolve_item",
    resolved_record_id: manualTarget.record_id,
  });
  expect(typeof manualResolveBody.client_txn_id).toBe("string");
  expect(manualResolveEnvelope.data.entity_mention.resolution_status).toBe(
    "resolved",
  );

  const manualResolvedChip = page
    .getByTestId(relationshipItemsTestId(manualRow.record_id, hostRefsFieldKey))
    .getByTestId(relationshipChipTestId(String(manualMention.item_ref)));
  if (
    !(await page
      .getByTestId(timelineInspectorTestId())
      .locator("details")
      .filter({ has: page.getByText("Mention details", { exact: true }) })
      .evaluate((element) => (element as HTMLDetailsElement).open))
  ) {
    await page.getByText("Mention details", { exact: true }).click();
  }
  await expect(page.getByText("Manual", { exact: true })).toBeVisible();
  await expect(manualResolvedChip).not.toContainText("Auto");
  await page
    .getByTestId(mentionItemTestId(String(manualMention.item_ref)))
    .click();
  await expect(page.getByTestId(timelineInspectorTestId())).toContainText(
    manualRawText,
  );
  const manualResolvedRow = await refreshedTimelineRow(
    page,
    incidentId,
    manualRow.record_id,
  );
  const manualResolvedItem = requireItemByRawText(
    collectionItems(manualResolvedRow, hostRefsFieldKey),
    manualRawText,
  );
  expect(String(manualResolvedItem.item_kind)).toBe("resolved_ref");
  expect(String(manualResolvedItem.resolved_record_id)).toBe(
    manualTarget.record_id,
  );
  expect(manualResolvedItem.auto_resolved).not.toBe(true);

  const dismissResponsePromise = waitForMentionAction(page, manualMention);
  await page.getByTestId(mentionDismissButtonTestId()).click();
  const dismissResponse = await dismissResponsePromise;
  const dismissEnvelope = await readMentionAction(
    dismissResponse,
    manualRow.record_id,
  );
  const dismissBody = readMentionActionRequest(dismissResponse);
  expect(dismissBody).toMatchObject({
    base_mention_row_version: manualResolvedItem.mention_row_version,
    action: "dismiss_item",
  });
  expect(dismissBody).not.toHaveProperty("resolved_record_id");
  expect(dismissEnvelope.data.entity_mention.resolution_status).toBe(
    "dismissed",
  );
  await expect(
    page.getByTestId(
      relationshipItemsTestId(manualRow.record_id, hostRefsFieldKey),
    ),
  ).toContainText("No active host mentions.");
  await expect(
    page.getByTestId(mentionItemTestId(String(manualMention.item_ref))),
  ).toHaveAccessibleName(`Dismissed mention: ${manualRawText}`);
  const manualDismissedRow = await refreshedTimelineRow(
    page,
    incidentId,
    manualRow.record_id,
  );
  expect(collectionItems(manualDismissedRow, hostRefsFieldKey)).toHaveLength(0);

  const restoreResponsePromise = waitForMentionAction(page, manualMention);
  await page.getByTestId(mentionRestoreUnresolvedButtonTestId()).click();
  const restoreResponse = await restoreResponsePromise;
  const restoreEnvelope = await readMentionAction(
    restoreResponse,
    manualRow.record_id,
  );
  const restoreBody = readMentionActionRequest(restoreResponse);
  expect(restoreBody).toMatchObject({
    base_mention_row_version: dismissEnvelope.data.entity_mention.row_version,
    action: "revert_to_unresolved",
  });
  expect(restoreBody).not.toHaveProperty("resolved_record_id");
  expect(restoreEnvelope.data.entity_mention.resolution_status).toBe(
    "unresolved",
  );
  await expect(
    page
      .getByTestId(
        relationshipItemsTestId(manualRow.record_id, hostRefsFieldKey),
      )
      .getByLabel(`Unresolved host mention: ${manualRawText}`),
  ).toBeVisible();
  const manualRestoredRow = await refreshedTimelineRow(
    page,
    incidentId,
    manualRow.record_id,
  );
  const manualRestoredItem = requireItemByRawText(
    collectionItems(manualRestoredRow, hostRefsFieldKey),
    manualRawText,
  );
  expect(String(manualRestoredItem.item_kind)).toBe("unresolved_mention");

  const autoCorrectionEnvelope = await addRelationshipTokenViaUI(
    page,
    autoCorrectionRow.record_id,
    "hostRefs",
    autoRawText,
  );
  const autoCorrectionItem = requireItemByRawText(
    collectionItems(autoCorrectionEnvelope.data.row, hostRefsFieldKey),
    autoRawText,
  );
  const autoCorrectionChip = page
    .getByTestId(
      relationshipItemsTestId(autoCorrectionRow.record_id, hostRefsFieldKey),
    )
    .getByTestId(relationshipChipTestId(String(autoCorrectionItem.item_ref)));
  await expect(
    autoCorrectionChip.getByText("auto", { exact: true }),
  ).toBeVisible();
  const autoCorrectionNotice = page.getByTestId(
    autoResolutionNoticeTestId(String(autoCorrectionItem.item_ref)),
  );
  await expect(autoCorrectionNotice).toContainText(
    "end-to-end.entity-linking Auto Target",
  );
  await expect(autoCorrectionNotice).toContainText("ENTITYMENTION Auto Alias");
  await autoCorrectionNotice
    .getByTestId(
      autoResolutionReviewButtonTestId(String(autoCorrectionItem.item_ref)),
    )
    .click();
  await expect(page.getByTestId(timelineInspectorTestId())).toContainText(
    autoRawText,
  );
  await expect(autoCorrectionNotice).toBeVisible();

  const removeFailedCorrectionRoute = await routeFailedMentionActionOnce(
    page,
    autoCorrectionItem,
    "entity-mention-auto-correction-conflict",
  );
  const failedCorrectionResponsePromise = waitForMentionAction(
    page,
    autoCorrectionItem,
  );
  await page
    .getByTestId(mentionResolveTargetSelectTestId())
    .fill("end-to-end.entity-linking Corrected Target");
  await page
    .getByRole("option", {
      name: "end-to-end.entity-linking Corrected Target",
      exact: true,
    })
    .click();
  await page.getByTestId(mentionResolveExistingButtonTestId()).click();
  const failedCorrectionResponse = await failedCorrectionResponsePromise;
  expect(failedCorrectionResponse.ok()).toBeFalsy();
  await expect(autoCorrectionNotice).toBeVisible();
  await removeFailedCorrectionRoute();

  const correctionResponsePromise = waitForMentionAction(
    page,
    autoCorrectionItem,
  );
  await page
    .getByTestId(mentionResolveTargetSelectTestId())
    .fill("end-to-end.entity-linking Corrected Target");
  await page
    .getByRole("option", {
      name: "end-to-end.entity-linking Corrected Target",
      exact: true,
    })
    .click();
  await page.getByTestId(mentionResolveExistingButtonTestId()).click();
  const correctionResponse = await correctionResponsePromise;
  const correctionEnvelope = await readMentionAction(
    correctionResponse,
    autoCorrectionRow.record_id,
  );
  const correctionBody = readMentionActionRequest(correctionResponse);
  expect(correctionBody).toMatchObject({
    base_mention_row_version: autoCorrectionItem.mention_row_version,
    action: "resolve_item",
    resolved_record_id: correctionTarget.record_id,
  });
  expect(correctionEnvelope.data.entity_mention.resolution_status).toBe(
    "resolved",
  );
  if (
    !(await page
      .getByTestId(timelineInspectorTestId())
      .locator("details")
      .filter({ has: page.getByText("Mention details", { exact: true }) })
      .evaluate((element) => (element as HTMLDetailsElement).open))
  ) {
    await page.getByText("Mention details", { exact: true }).click();
  }
  await expect(page.getByText("Manual", { exact: true })).toBeVisible();
  await expect(autoCorrectionChip).not.toContainText("Auto");
  await expect(page.getByTestId(timelineInspectorTestId())).toContainText(
    autoRawText,
  );
  await expect(autoCorrectionNotice).toHaveCount(0);
  const autoCorrectedRow = await refreshedTimelineRow(
    page,
    incidentId,
    autoCorrectionRow.record_id,
  );
  const autoCorrectedItem = requireItemByRawText(
    collectionItems(autoCorrectedRow, hostRefsFieldKey),
    autoRawText,
  );
  expect(String(autoCorrectedItem.resolved_record_id)).toBe(
    correctionTarget.record_id,
  );
  expect(autoCorrectedItem.auto_resolved).not.toBe(true);

  const autoUndoEnvelope = await addRelationshipTokenViaUI(
    page,
    autoUndoRow.record_id,
    "hostRefs",
    autoRawText,
  );
  const autoUndoItem = requireItemByRawText(
    collectionItems(autoUndoEnvelope.data.row, hostRefsFieldKey),
    autoRawText,
  );
  expect(String(autoUndoItem.resolved_record_id)).toBe(autoTarget.record_id);
  expect(autoUndoItem.auto_resolved).toBe(true);
  const autoUndoNotice = page.getByTestId(
    autoResolutionNoticeTestId(String(autoUndoItem.item_ref)),
  );
  await expect(autoUndoNotice).toContainText(
    "end-to-end.entity-linking Auto Target",
  );
  const removeFailedUndoRoute = await routeFailedMentionActionOnce(
    page,
    autoUndoItem,
    "entity-mention-auto-undo-conflict",
  );
  const failedUndoResponsePromise = waitForMentionAction(page, autoUndoItem);
  await autoUndoNotice
    .getByTestId(autoResolutionUndoButtonTestId(String(autoUndoItem.item_ref)))
    .click();
  const failedUndoResponse = await failedUndoResponsePromise;
  expect(failedUndoResponse.ok()).toBeFalsy();
  await expect(autoUndoNotice).toBeVisible();
  await removeFailedUndoRoute();

  const undoResponsePromise = waitForMentionAction(page, autoUndoItem);
  await autoUndoNotice
    .getByTestId(autoResolutionUndoButtonTestId(String(autoUndoItem.item_ref)))
    .click();
  const undoResponse = await undoResponsePromise;
  const undoEnvelope = await readMentionAction(
    undoResponse,
    autoUndoRow.record_id,
  );
  const undoBody = readMentionActionRequest(undoResponse);
  expect(undoBody).toMatchObject({
    base_mention_row_version: autoUndoItem.mention_row_version,
    action: "revert_to_unresolved",
  });
  expect(undoBody).not.toHaveProperty("resolved_record_id");
  expect(undoEnvelope.data.entity_mention.resolution_status).toBe("unresolved");
  await expect(autoUndoNotice).toHaveCount(0);
  const autoUndoRefreshedRow = await refreshedTimelineRow(
    page,
    incidentId,
    autoUndoRow.record_id,
  );
  const autoUndoRefreshedItem = requireItemByRawText(
    collectionItems(autoUndoRefreshedRow, hostRefsFieldKey),
    autoRawText,
  );
  expect(String(autoUndoRefreshedItem.item_kind)).toBe("unresolved_mention");
  expect(autoUndoRefreshedItem.resolved_record_id).toBeUndefined();
  await expect(
    page
      .getByTestId(
        relationshipItemsTestId(autoUndoRow.record_id, hostRefsFieldKey),
      )
      .getByLabel(`Unresolved host mention: ${autoRawText}`),
  ).toBeVisible();
});

async function routeFailedMentionActionOnce(
  page: Page,
  item: Record<string, unknown>,
  requestId: string,
) {
  const mentionId = publicEntityMentionId(item);
  const routePattern = `**/api/v1/entity-mentions/${mentionId}/resolve`;
  let handled = false;
  const routeHandler = async (route: Route) => {
    if (handled || route.request().method().toUpperCase() !== "POST") {
      await route.fallback();
      return;
    }
    handled = true;
    await route.fulfill({
      status: 409,
      contentType: "application/json",
      body: JSON.stringify({
        error: {
          status: 409,
          code: "row_version_conflict",
          message: "row version conflict",
          request_id: requestId,
          retryable: false,
          details: {
            reason_code: "stale_row_version",
          },
        },
      }),
    });
  };
  await installOwnedRoute(page, routePattern, routeHandler);
  return async () => {
    await removeOwnedRoute(page, routePattern, routeHandler);
  };
}

async function refreshedTimelineRow(
  page: Page,
  incidentId: string,
  recordId: string,
) {
  const rows = await queryViewRows(page, incidentId, timelineViewSchemaId);
  return findRow(rows, recordId);
}
