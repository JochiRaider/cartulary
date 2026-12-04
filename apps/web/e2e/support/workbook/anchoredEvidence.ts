import type { ViewRow } from "@cartulary/protocol-ts/http";
import {
  genericCreateFieldTestId,
  genericCreateSubmitTestId,
  gridShellTestId,
  workbookInspectorCloseButtonTestId,
  workbookInspectorFeatureActionTestId,
} from "@cartulary/ui-contracts";
import {
  evidenceViewSchemaId,
  hostsViewSchemaId,
  identitiesViewSchemaId,
  partiesViewSchemaId,
  requireViewContract,
  taskRequestsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import { expect, type Page } from "@playwright/test";
import { createIncident } from "../incidents/fixtures";
import { responseBarrier } from "../runtime/cleanup";
import { uniqueIncidentKey, uniqueTxn } from "../runtime/fixtureIdentity";
import { installOwnedRoute } from "../transport/requestInterception";
import { expectCommandNamesItsOpening } from "./commandNaming";
import { createViewRow, type SuppliedSourceFixture } from "./query";
import { openRecoveryItem, recoveryEntry } from "./recovery";
import {
  openGenericInspectorForRecord,
  openTimelineInspector,
} from "./rowMutations";

export const anchoredEvidenceCommand = "create_related.evidence";

/**
 * Each surface whose `New evidence` command seeds the selected record as the
 * anchor, with the authored values of one anchor row. The first value is the
 * label the inspector shows for that row.
 */
export const anchorSurfaces: Readonly<
  Record<string, Readonly<Record<string, string>>>
> = {
  [timelineViewSchemaId]: {
    "timeline.activity_synopsis_text": "Anchored Timeline source",
    "timeline.raw_activity_text": "Original anchor text remains unchanged.",
  },
  [hostsViewSchemaId]: {
    "host.display_name": "Anchored host WS-031",
    "host.hostname": "ws-031.anchor.example.test",
  },
  [identitiesViewSchemaId]: {
    "identity.display_name": "Anchored identity responder",
  },
  [taskRequestsViewSchemaId]: {
    "task.title": "Anchored follow-up task",
    "task.task_kind": "follow_up",
  },
};

export function anchorLabel(view: string) {
  const label = Object.values(anchorSurfaces[view] ?? {})[0];
  if (!label) throw new Error(`${view} is not an anchor surface`);
  return label;
}

export async function openAnchoredEvidenceInspector(
  page: Page,
  view: string,
  recordId: string,
) {
  if (view === timelineViewSchemaId)
    await openTimelineInspector(page, recordId);
  else await openGenericInspectorForRecord(page, view, recordId);
}

/** Open `New evidence` from one anchor row and enter the minimum metadata. */
export async function openAnchoredEvidenceFixture(
  page: Page,
  {
    view = timelineViewSchemaId,
    navigate = (url) => page.goto(url),
    supplied,
  }: {
    readonly view?: string;
    readonly navigate?: (url: string) => Promise<unknown>;
    readonly supplied?: SuppliedSourceFixture;
  } = {},
) {
  const incident =
    supplied?.incidentId ??
    (await createIncident(
      page,
      uniqueIncidentKey("AEV"),
      "Anchored Evidence authoring",
    ));
  const anchor: ViewRow =
    supplied?.source ??
    (await createViewRow(page, incident, view, {
      client_txn_id: uniqueTxn("anchor"),
      ...anchorSurfaces[view],
    }));
  const party = await createViewRow(page, incident, partiesViewSchemaId, {
    client_txn_id: uniqueTxn("party"),
    "party.display_name": "Response collection team",
    "party.party_kind": "team",
  });
  await navigate(
    `/?incident_id=${incident}&view_schema_id=${encodeURIComponent(view)}`,
  );
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
  await openAnchoredEvidenceInspector(page, view, anchor.record_id);
  await page
    .getByTestId(
      workbookInspectorFeatureActionTestId(view, anchoredEvidenceCommand),
    )
    .click();
  const form = page.getByRole("region", {
    name: "New evidence",
    exact: true,
  });
  await expect(form).toBeVisible();
  await expectCommandNamesItsOpening(page, view, anchoredEvidenceCommand);
  const anchorRow = form.getByRole("group", { name: "Anchor", exact: true });
  await expect(anchorRow).toContainText(requireViewContract(view).title);
  await form
    .getByTestId(genericCreateFieldTestId("evidence.collector_party_text"))
    .fill("Response team collection log");
  return { incident, view, anchor, party, form, anchorRow };
}

export type AnchoredEvidenceFixture = Awaited<
  ReturnType<typeof openAnchoredEvidenceFixture>
>;

/**
 * Commit the real create, lose its response, close the inspector and open the
 * retained, unconfirmed outcome in Recovery.
 */
export async function retainAnchoredEvidenceUncertainResult(
  page: Page,
  f: AnchoredEvidenceFixture,
) {
  const path = `**/incidents/${f.incident}/views/${evidenceViewSchemaId}/rows`;
  let reachedTransport: () => void = () => {};
  const capturedBarrier = responseBarrier(page);
  reachedTransport = capturedBarrier.release;
  const captured = capturedBarrier.promise;
  await installOwnedRoute(page, path, async (route) => {
    const response = await route.fetch();
    expect(response.ok()).toBe(true);
    await route.abort("failed");
    reachedTransport();
  });
  await f.form
    .getByTestId(genericCreateSubmitTestId(evidenceViewSchemaId))
    .click();
  await captured;
  const summary = recoveryEntry(page);
  await expect(summary).toBeVisible();
  await page.getByTestId(workbookInspectorCloseButtonTestId(f.view)).click();
  await openRecoveryItem(page, /^Evidence creation ·/);
  const recovery = page.getByRole("region", {
    name: "Retained Evidence creation",
    exact: true,
  });
  await expect(
    recovery.getByText("Evidence creation outcome unconfirmed.", {
      exact: true,
    }),
  ).toBeVisible();
  await expect(
    recovery.getByRole("button", {
      name: "Recover Evidence creation",
      exact: true,
    }),
  ).toBeEnabled();
  return { path, summary, recovery };
}
