import { scrollGridToBottom } from "@cartulary/test-utils/grid";
import {
  autoResolutionNoticeFamilySelector,
  autoResolutionNoticeTestId,
  autoResolutionReviewButtonTestId,
  autoResolutionUndoButtonTestId,
  relationshipChipTestId,
  relationshipItemsTestId,
  rowCellTestId,
  timelineCollectionInputTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import {
  hostsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import { expect, test } from "./fixtures";
import {
  addRelationshipTokenViaUI,
  aliasCollectionActionsPayload,
  collectionItems,
  findRow,
  hostRefsFieldKey,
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
import { createTimelineFillers } from "./support/timeline/fixtures";
import {
  createViewRow,
  queryViewRows,
  readWorkbookMutation,
} from "./support/workbook/query";
import {
  ensureTimelineGridTargetVisible,
  expectTimelineMutationContinuity,
  openTimelineInspector,
  waitForTimelinePatch,
} from "./support/workbook/rowMutations";

test("auto-resolves only eligible exact-match Timeline tokens", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("ENTITY-AUTORESOLUTION"),
    "Record relationships entity-resolution",
  );
  // These exact aliases have a unique target: only the uncertainty grammar
  // should prevent their submitted tokens from resolving.
  const uncertaintyTokens = [
    "WS-023?",
    "WS-023??",
    "WS-023 ~",
    "WS-023 maybe",
    "WS-023 prob",
    "WS-023 probably",
    "WS-023 approx",
    "WS-023 approximately",
  ];
  const autoTarget = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("e404-auto"),
    "host.display_name": "Gateway node",
    "host.hostname": "gateway-node.example.test",
    "host.aliases": aliasCollectionActionsPayload([
      "VPN Gateway",
      ...uncertaintyTokens,
    ]),
  });
  await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("e404-competing-a"),
    "host.display_name": "WS-023 A",
    "host.hostname": "ws-023-a.example.test",
    "host.aliases": aliasCollectionActionsPayload(["WS-023"]),
  });
  await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("e404-competing-b"),
    "host.display_name": "WS-023 B",
    "host.hostname": "ws-023-b.example.test",
    "host.aliases": aliasCollectionActionsPayload(["WS-023"]),
  });

  // Undated rows sort by record identifier, which differs in every run. The
  // rows are dated so that the two rows under test are always the first two.
  await createTimelineFillers(
    page,
    incidentId,
    "entity-resolution filler",
    32,
    {
      occurredAtStart: "2026-04-02T00:00:00Z",
    },
  );
  const suppressedRow = await createViewRow(
    page,
    incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("e404-suppressed"),
      "timeline.activity_utc_text": "2026-04-01T00:00:00.000Z",
      "timeline.activity_synopsis_text": "entity-resolution suppressed row",
    },
  );
  const eligibleRow = await createViewRow(
    page,
    incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("e404-eligible"),
      "timeline.activity_utc_text": "2026-04-01T00:01:00.000Z",
      "timeline.activity_synopsis_text": "entity-resolution eligible row",
    },
  );

  await page.goto(`/?incident_id=${incidentId}`);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  const eligibleHostRefsInputTestId = timelineCollectionInputTestId(
    eligibleRow.record_id,
    hostRefsFieldKey,
  );
  const autoScroll = await ensureTimelineGridTargetVisible(
    page,
    rowCellTestId(eligibleRow.record_id, "timeline.activity_synopsis_text"),
  );
  await openTimelineInspector(page, eligibleRow.record_id);
  const eligibleHostRefsInput = page.getByTestId(eligibleHostRefsInputTestId);
  // Capture continuity baselines only after the specific row control exists;
  // the shell can render before this hydrated input is ready.
  await eligibleHostRefsInput.focus();
  await expect(eligibleHostRefsInput).toBeVisible();

  const eligibleResponsePromise = waitForTimelinePatch(
    page,
    eligibleRow.record_id,
  );
  await eligibleHostRefsInput.fill(" vpn   gateway ");
  await eligibleHostRefsInput.press("Enter");
  const eligibleEnvelope = await readWorkbookMutation(
    await eligibleResponsePromise,
    "patchRecord",
  );
  const eligibleItem = requireItemByRawText(
    collectionItems(eligibleEnvelope.data.row, hostRefsFieldKey),
    " vpn   gateway ",
  );
  const eligibleChipId = relationshipChipTestId(String(eligibleItem.item_ref));
  const eligibleRowItems = page.getByTestId(
    relationshipItemsTestId(eligibleRow.record_id, hostRefsFieldKey),
  );
  const autoNotice = page.getByTestId(
    autoResolutionNoticeTestId(String(eligibleItem.item_ref)),
  );

  await expect(eligibleRowItems.getByTestId(eligibleChipId)).toContainText(
    "auto",
  );
  await expect(autoNotice).toContainText("vpn gateway");
  await expect(autoNotice).toContainText("Gateway node");
  await expect(autoNotice).toContainText("VPN Gateway");
  await expect(
    autoNotice.getByTestId(
      autoResolutionUndoButtonTestId(String(eligibleItem.item_ref)),
    ),
  ).toBeVisible();
  await expect(
    autoNotice.getByTestId(
      autoResolutionReviewButtonTestId(String(eligibleItem.item_ref)),
    ),
  ).toBeVisible();
  await expectTimelineMutationContinuity(
    page,
    eligibleRow.record_id,
    eligibleEnvelope.data.row.row_version,
    autoScroll,
  );

  const undoScroll = await scrollGridToBottom(page, timelineViewSchemaId);
  const undoResponsePromise = waitForMentionAction(page, eligibleItem);
  await autoNotice
    .getByTestId(autoResolutionUndoButtonTestId(String(eligibleItem.item_ref)))
    .click();
  const undoResponse = await undoResponsePromise;
  const undoEnvelope = await readMentionAction(
    undoResponse,
    eligibleRow.record_id,
  );
  const undoBody = readMentionActionRequest(undoResponse);

  await expect(autoNotice).toHaveCount(0);
  await expect(eligibleRowItems.getByTestId(eligibleChipId)).not.toContainText(
    "auto",
  );
  await expectTimelineMutationContinuity(
    page,
    eligibleRow.record_id,
    undoEnvelope.data.source_record.row_version,
    undoScroll,
  );
  expect(undoBody).toMatchObject({
    base_mention_row_version: eligibleItem.mention_row_version,
    action: "revert_to_unresolved",
  });
  expect(undoBody).not.toHaveProperty("resolved_record_id");
  expect(undoEnvelope.data.entity_mention.resolution_status).toBe("unresolved");

  const suppressedTokens = [
    // Bare WS-023 is ambiguous. Rewrite negatives instead use the unique
    // positive alias, so ambiguity cannot mask accidental normalization.
    "WS-023",
    ...uncertaintyTokens,
    "(VPN Gateway)",
    "VPN Gateway.",
    "VPN Gateway,",
    "VPN Gateway likely",
  ];
  let expectedSuppressedBaseRowVersion = suppressedRow.row_version;
  for (const token of suppressedTokens) {
    let patchBaseRowVersion: unknown;
    const envelope = await addRelationshipTokenViaUI(
      page,
      suppressedRow.record_id,
      "hostRefs",
      token,
      {
        onPatchRequest: (payload) => {
          patchBaseRowVersion = payload.base_row_version;
        },
      },
    );
    expect(patchBaseRowVersion).toBe(expectedSuppressedBaseRowVersion);
    expectedSuppressedBaseRowVersion = envelope.data.row.row_version;
    await expect(
      page.locator(autoResolutionNoticeFamilySelector()),
    ).toHaveCount(0);
  }

  const timelineRows = await queryViewRows(
    page,
    incidentId,
    timelineViewSchemaId,
  );
  const eligibleRowAfter = findRow(timelineRows, eligibleRow.record_id);
  const suppressedRowAfter = findRow(timelineRows, suppressedRow.record_id);
  const eligibleItemAfterUndo = requireItemByRawText(
    collectionItems(eligibleRowAfter, hostRefsFieldKey),
    " vpn   gateway ",
  );
  const suppressedItems = collectionItems(suppressedRowAfter, hostRefsFieldKey);

  expect(String(eligibleItem.item_kind)).toBe("resolved_ref");
  expect(String(eligibleItem.resolved_record_id)).toBe(autoTarget.record_id);
  expect(eligibleItem.auto_resolved).toBe(true);
  expect(String(eligibleItem.provenance)).toBe("auto_match");
  expect(eligibleItem.confidence).toBe(100);
  expect(String(eligibleItem.matched_alias_text)).toBe("VPN Gateway");
  expect(String(eligibleItemAfterUndo.item_kind)).toBe("unresolved_mention");
  expect(eligibleItemAfterUndo.resolved_record_id).toBeUndefined();

  for (const token of suppressedTokens) {
    const item = requireItemByRawText(suppressedItems, token);
    expect(String(item.item_kind)).toBe("unresolved_mention");
    expect(item.resolved_record_id).toBeUndefined();
    expect(item.provenance).toBeUndefined();
    expect(item.confidence).toBeUndefined();
    expect(item.matched_alias_text).toBeUndefined();
  }
});

test("an auto-resolution disclosure moves no row and hides no focused cell", async ({
  page,
}) => {
  const synopsis = "timeline.activity_synopsis_text";
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("ENTITY-DISCLOSURE-PLACE"),
    "Auto-resolution disclosure placement",
  );
  await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("e404-place-host"),
    "host.display_name": "Gateway node",
    "host.hostname": "gateway-node.example.test",
    "host.aliases": aliasCollectionActionsPayload(["VPN Gateway"]),
  });
  // Dated rows have a fixed order: one row first, fillers, then the last row.
  await createTimelineFillers(page, incidentId, "placement filler", 32, {
    occurredAtStart: "2026-04-02T00:00:00Z",
  });
  const first = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("e404-place-first"),
    "timeline.activity_utc_text": "2026-04-01T00:00:00.000Z",
    [synopsis]: "placement first row",
  });
  const lower = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("e404-place-lower"),
    "timeline.activity_utc_text": "2026-05-01T00:00:00.000Z",
    [synopsis]: "placement lower row",
  });
  await page.goto(`/?incident_id=${incidentId}`);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();

  // A row's place on the page, and the part of the grid that shows rows:
  // below the column headers and above a new row held at the lower edge.
  const place = (recordId: string) =>
    page.getByTestId(rowCellTestId(recordId, synopsis)).evaluate((element) => {
      const cell = element.closest('[role="gridcell"]');
      const grid = element.closest('[role="grid"], [role="treegrid"]');
      if (!(cell instanceof HTMLElement) || !(grid instanceof HTMLElement))
        throw new Error("Missing the grid cell");
      const box = cell.getBoundingClientRect();
      const port = grid.getBoundingClientRect();
      let viewTop = port.top + grid.clientTop;
      for (const header of grid.querySelectorAll('[role="columnheader"]'))
        viewTop = Math.max(viewTop, header.getBoundingClientRect().bottom);
      let viewBottom = port.top + grid.clientTop + grid.clientHeight;
      for (const held of grid.querySelectorAll(
        '[data-cartulary-grid-draft-row="true"] [role="gridcell"]',
      )) {
        const rect = held.getBoundingClientRect();
        if (
          getComputedStyle(held).position === "sticky" &&
          rect.bottom >= viewBottom - 1
        )
          viewBottom = Math.min(viewBottom, rect.top);
      }
      const active = document.activeElement;
      return {
        top: box.top,
        bottom: box.bottom,
        viewTop,
        viewBottom,
        focusInRow:
          active?.closest('[role="row"]') === cell.closest('[role="row"]'),
      };
    });
  const autoResolve = async (recordId: string) => {
    const input = page.getByTestId(
      timelineCollectionInputTestId(recordId, hostRefsFieldKey),
    );
    await input.focus();
    const response = waitForTimelinePatch(page, recordId);
    await input.fill("vpn gateway");
    await input.press("Enter");
    const envelope = await readWorkbookMutation(await response, "patchRecord");
    const item = requireItemByRawText(
      collectionItems(envelope.data.row, hostRefsFieldKey),
      "vpn gateway",
    );
    await expect(
      page.getByTestId(autoResolutionNoticeTestId(String(item.item_ref))),
    ).toBeVisible();
  };
  const region = page.getByRole("complementary", {
    name: "Auto-resolution disclosures",
  });

  // The region arrives while the analyst works: no row changes its place.
  await openTimelineInspector(page, first.record_id);
  await expect(region).toHaveCount(0);
  const firstBefore = await place(first.record_id);
  await autoResolve(first.record_id);
  const firstAfter = await place(first.record_id);
  expect(Math.abs(firstAfter.top - firstBefore.top)).toBeLessThan(0.5);
  // It takes its space from the grid's lower edge.
  const regionBox = await region.boundingBox();
  expect(regionBox?.y ?? 0).toBeGreaterThanOrEqual(firstAfter.viewBottom - 1);

  // The last row rests on the grid's lower edge, where the held new row lies
  // a hairline over it. It stays in view when the region grows and the grid
  // loses that height.
  await openTimelineInspector(page, lower.record_id);
  await page
    .getByTestId(rowCellTestId(lower.record_id, synopsis))
    .evaluate((element) => {
      const grid = element.closest('[role="grid"], [role="treegrid"]');
      if (!(grid instanceof HTMLElement)) throw new Error("Missing the grid");
      grid.scrollTop = grid.scrollHeight;
    });
  const lowerBefore = await place(lower.record_id);
  expect(lowerBefore.bottom).toBeLessThanOrEqual(lowerBefore.viewBottom + 1);
  expect(lowerBefore.bottom).toBeGreaterThan(lowerBefore.viewBottom - 1);
  await autoResolve(lower.record_id);
  await expect(region.getByRole("listitem")).toHaveCount(2);
  const lowerAfter = await place(lower.record_id);
  expect(lowerAfter.focusInRow).toBe(true);
  expect(lowerAfter.viewBottom).toBeLessThan(lowerBefore.viewBottom - 1);
  expect(lowerAfter.top).toBeGreaterThanOrEqual(lowerAfter.viewTop - 0.5);
  // The hairline again, and a scroll position in whole pixels.
  expect(lowerAfter.bottom).toBeLessThanOrEqual(lowerAfter.viewBottom + 2);
});
