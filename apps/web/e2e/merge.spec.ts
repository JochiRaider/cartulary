import { scrollGridTargetIntoView } from "@cartulary/test-utils/grid";
import {
  entityInspectButtonTestId,
  entityMergeControlTestId,
  gridRowTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import {
  hostsViewSchemaId,
  identitiesViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import { expect } from "@playwright/test";
import { test } from "./fixtures";
import {
  aliasCollectionActionsPayload,
  collectionActionsPayload,
  collectionItems,
  hostRefsFieldKey,
  identityRefsFieldKey,
  requireItemByRawText,
} from "./support/entities/mentions";
import {
  chooseMergeLoser,
  exerciseEntityMerge,
} from "./support/entities/merge";
import { createIncident } from "./support/incidents/fixtures";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { readHttpOperationResponse } from "./support/transport/publicHttpOperationClient";
import { createViewRow, patchRecord } from "./support/workbook/query";
import {
  createSavedView,
  selectSavedView,
} from "./support/workbook/savedViews";

test("merges duplicate entities from the inspector and preserves survivor identity", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("ENTITY-MERGE"),
    "Record relationships entity-resolution",
  );
  const survivor = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("e403-survivor"),
    "host.display_name": "WS-023",
    "host.hostname": "ws-023.corp.example.test",
    "host.aliases": aliasCollectionActionsPayload(["Workstation 23"]),
  });
  const loser = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("e403-loser"),
    "host.display_name": "WS-023 duplicate",
    "host.hostname": "ws-023-dup.corp.example.test",
    "host.aliases": aliasCollectionActionsPayload(["Workstation 23"]),
  });
  const identitySurvivor = await createViewRow(
    page,
    incidentId,
    identitiesViewSchemaId,
    {
      client_txn_id: uniqueTxn("e403-identity-survivor"),
      "identity.display_name": "Alex Analyst",
      "identity.email": "alex.analyst@example.test",
      "identity.aliases": aliasCollectionActionsPayload(["Case Owner"]),
    },
  );
  const identityLoser = await createViewRow(
    page,
    incidentId,
    identitiesViewSchemaId,
    {
      client_txn_id: uniqueTxn("e403-identity-loser"),
      "identity.display_name": "Alex Analyst duplicate",
      "identity.email": "alex.duplicate@example.test",
      "identity.aliases": aliasCollectionActionsPayload(["Case Owner"]),
    },
  );
  const dependentRow = await createViewRow(
    page,
    incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("e403-row"),
      "timeline.activity_synopsis_text": "entity-resolution dependent row",
      [hostRefsFieldKey]: collectionActionsPayload(["Workstation 23"]),
    },
  );
  const dependentMention = requireItemByRawText(
    collectionItems(dependentRow, hostRefsFieldKey),
    "Workstation 23",
  );
  const identityDependentRow = await createViewRow(
    page,
    incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("e403-identity-row"),
      "timeline.activity_synopsis_text":
        "entity-resolution identity dependent row",
      [identityRefsFieldKey]: collectionActionsPayload(["Case Owner"]),
    },
  );
  const identityDependentMention = requireItemByRawText(
    collectionItems(identityDependentRow, identityRefsFieldKey),
    "Case Owner",
  );
  await patchRecord(page, dependentRow.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: dependentRow.row_version,
    client_txn_id: uniqueTxn("e403-resolve"),
    changes: [
      {
        field_key: hostRefsFieldKey,
        action_payload: {
          kind: "collection_actions_v1",
          actions: [
            {
              op: "resolve_item",
              item_ref: String(dependentMention.item_ref),
              resolved_record_id: loser.record_id,
            },
          ],
        },
      },
    ],
  });
  await patchRecord(page, identityDependentRow.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: identityDependentRow.row_version,
    client_txn_id: uniqueTxn("e403-identity-resolve"),
    changes: [
      {
        field_key: identityRefsFieldKey,
        action_payload: {
          kind: "collection_actions_v1",
          actions: [
            {
              op: "resolve_item",
              item_ref: String(identityDependentMention.item_ref),
              resolved_record_id: identityLoser.record_id,
            },
          ],
        },
      },
    ],
  });

  await exerciseEntityMerge(page, {
    dependentRecordId: dependentRow.record_id,
    entityType: "host",
    expectAdminRole: true,
    incidentId,
    loserRecordId: loser.record_id,
    loserLabel: "WS-023 duplicate",
    mergeReason: "Record relationships entity-resolution duplicate merge",
    resolvedLabel: "WS-023",
    survivorRecordId: survivor.record_id,
    survivorLabel: "WS-023",
  });

  await exerciseEntityMerge(page, {
    dependentRecordId: identityDependentRow.record_id,
    entityType: "identity",
    incidentId,
    loserRecordId: identityLoser.record_id,
    loserLabel: "Alex Analyst duplicate",
    mergeReason:
      "Record relationships entity-resolution identity duplicate merge",
    resolvedLabel: "Alex Analyst",
    survivorRecordId: identitySurvivor.record_id,
    survivorLabel: "Alex Analyst",
  });
});

// Core 04 AC-635: merge candidates come from the entity-candidates read, so a
// duplicate the working query filters out is still listed and merged.
test("lists, reviews and merges a duplicate Host that the working query filters out", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("ENTITY-MERGE-FILTERED"),
    "Filtered duplicate merge",
  );
  const survivor = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("ac635-survivor"),
    "host.display_name": "Finance database",
    "host.hostname": "fin-db-07.corp.example.test",
    "host.location": "Primary data center",
  });
  const duplicate = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("ac635-duplicate"),
    "host.display_name": "Finance database agent import",
    "host.hostname": "fin-db-07-agent.corp.example.test",
    "host.location": "Unassigned",
  });
  const working = await createSavedView(page, incidentId, {
    display_name: "Primary data center hosts",
    view_schema_id: hostsViewSchemaId,
    query_json: {
      filters: [
        {
          field_key: "host.location",
          op: "eq",
          arg: { value: "Primary data center" },
        },
      ],
    },
  });
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(
      hostsViewSchemaId,
    )}`,
  );
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await selectSavedView(page, hostsViewSchemaId, working.saved_view_id);
  await expect(
    page.getByTestId(gridRowTestId(hostsViewSchemaId, survivor.record_id)),
  ).toBeVisible();
  await expect(
    page.getByTestId(gridRowTestId(hostsViewSchemaId, duplicate.record_id)),
  ).toHaveCount(0);
  const inspect = entityInspectButtonTestId("host", survivor.record_id);
  await scrollGridTargetIntoView({
    page,
    surface: hostsViewSchemaId,
    targetTestId: inspect,
  });
  await page.getByTestId(inspect).click();
  await page.getByTestId(entityMergeControlTestId("start")).click();
  await chooseMergeLoser(page, {
    label: "Finance database agent import",
    recordId: duplicate.record_id,
  });
  const plan = page.getByTestId(entityMergeControlTestId("plan"));
  await expect(plan).toContainText(
    "Survivor Finance database absorbs loser Finance database agent import",
  );
  await expect(plan).toContainText(duplicate.record_id);
  await expect(plan).toContainText("Aliases to copy");
  await page.getByTestId(entityMergeControlTestId("review")).click();
  const mergeResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response.url().endsWith(`/api/v1/records/${survivor.record_id}/merge`),
  );
  await page.getByTestId(entityMergeControlTestId("confirm")).click();
  const envelope = await readHttpOperationResponse(
    await mergeResponse,
    "mergeEntityRecord",
  );
  expect(envelope.data.survivor_record_id).toBe(survivor.record_id);
  expect(envelope.data.loser_record_id).toBe(duplicate.record_id);
  expect(envelope.data.merged_into_record_id).toBe(survivor.record_id);
  await expect(
    page.getByTestId(entityMergeControlTestId("message")),
  ).toContainText(
    `Merged Finance database agent import (${duplicate.record_id}) into Finance database (${survivor.record_id})`,
  );
});
