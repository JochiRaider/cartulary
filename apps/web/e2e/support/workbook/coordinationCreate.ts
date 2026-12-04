import {
  genericCreateFieldTestId,
  genericCreateSubmitTestId,
  gridShellTestId,
  workbookInspectorCloseButtonTestId,
  workbookInspectorFeatureActionTestId,
} from "@cartulary/ui-contracts";
import {
  listViewContracts,
  requireViewContract,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import { expect, type Page } from "@playwright/test";
import { createIncident } from "../incidents/fixtures";
import { createIncidentMemberUser } from "../incidents/memberships";
import { responseBarrier } from "../runtime/cleanup";
import {
  uniqueEmail,
  uniqueIncidentKey,
  uniqueTxn,
} from "../runtime/fixtureIdentity";
import { installOwnedRoute } from "../transport/requestInterception";
import { expectCommandNamesItsOpening } from "./commandNaming";
import { createViewRow, type SuppliedSourceFixture } from "./query";
import { openRecoveryItem, recoveryEntry } from "./recovery";
import {
  openGenericInspectorForRecord,
  openTimelineInspector,
} from "./rowMutations";

/**
 * Each source surface and the coordination targets its Inspector offers, read
 * from the generated contracts: a create command whose binding seeds the
 * selected record into `coordination.source_record_id` (Core 01 REQ-01-674).
 * A variant names the target surface and its `create_related.<variant>` key.
 */
export const coordinationMatrix: Readonly<Record<string, readonly string[]>> =
  Object.fromEntries(
    listViewContracts().flatMap((contract) => {
      const variants = contract.inspectorConfig.featureGroups.flatMap(
        (feature) =>
          feature.routeBinding.kind === "view_row_create" &&
          feature.seedBindings.some(
            (seed) => seed.targetInputKey === "coordination.source_record_id",
          )
            ? [coordinationVariant(feature.routeBinding.targetViewSchemaId)]
            : [],
      );
      return variants.length > 0 ? [[contract.viewSchemaId, variants]] : [];
    }),
  );

function coordinationVariant(targetViewSchemaId: string | undefined) {
  const variant = /^cartulary\.view\.([a-z_]+)\.v1$/.exec(
    targetViewSchemaId ?? "",
  )?.[1];
  if (!variant)
    throw new Error(`Unexpected coordination target ${targetViewSchemaId}`);
  return variant;
}

export async function openCoordinationFixture(
  page: Page,
  variant = "lesson",
  view: string = timelineViewSchemaId,
  navigate: (url: string) => Promise<unknown> = (url) => page.goto(url),
  supplied?: SuppliedSourceFixture,
) {
  const incident =
    supplied?.incidentId ??
    (await createIncident(
      page,
      uniqueIncidentKey("CCA"),
      "Contextual coordination authoring",
    ));
  const member = await createIncidentMemberUser(page, incident, {
    display_name: "Coordination owner",
    email: uniqueEmail("coordination-owner"),
    initial_password: "CoordinationOwner1!",
    role: "editor",
    is_deployment_admin: false,
    mfa_required: false,
  });
  const values: Record<string, string> = {};
  const sourceContract = requireViewContract(view);
  for (const key of sourceContract.minimumCreateFieldSets[0] ?? []) {
    const field = sourceContract.fieldMap[key];
    values[key] = key.endsWith("_user_id")
      ? member.user_id
      : (field?.enumValues?.[0] ?? "Reviewed coordination source");
  }
  if (view === timelineViewSchemaId)
    values["timeline.activity_synopsis_text"] = "Reviewed coordination source";
  const source =
    supplied?.source ??
    (await createViewRow(page, incident, view, {
      client_txn_id: uniqueTxn("coordination-source"),
      ...values,
    }));
  await navigate(
    `/?incident_id=${incident}&view_schema_id=${encodeURIComponent(view)}`,
  );
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
  if (view === timelineViewSchemaId)
    await openTimelineInspector(page, source.record_id);
  else await openGenericInspectorForRecord(page, view, source.record_id);
  const target = requireViewContract(`cartulary.view.${variant}.v1`);
  const action = page.getByTestId(
    workbookInspectorFeatureActionTestId(view, `create_related.${variant}`),
  );
  await action.focus();
  await action.press("Enter");
  // The form is named for the command that opened it.
  const command = requireViewContract(view).inspectorConfig.featureGroups.find(
    (feature) => feature.featureGroupKey === `create_related.${variant}`,
  );
  if (!command) throw new Error(`Missing create_related.${variant} on ${view}`);
  const form = page.getByRole("region", { name: command.label, exact: true });
  await expect(form).toBeVisible();
  await expectCommandNamesItsOpening(page, view, `create_related.${variant}`);
  return {
    incident,
    source,
    view,
    target,
    variant,
    action,
    form,
    member,
    commandLabel: command.label,
  };
}
export async function fillCoordinationMinimum(
  f: Awaited<ReturnType<typeof openCoordinationFixture>>,
) {
  for (const key of f.target.minimumCreateFieldSets[0] ?? []) {
    const field = f.target.fieldMap[key];
    if (!field) throw new Error("Missing field");
    if (field.directReferenceContractId) {
      await f.form
        .getByRole("button", {
          name: `Choose ${field.label.toLowerCase()}`,
          exact: true,
        })
        .click();
      await expect(
        f.form.getByRole("radio", {
          name: `Coordination owner (${f.member.user_id})`,
          exact: true,
        }),
      ).toBeAttached();
      await f.form
        .getByTestId(genericCreateFieldTestId(key))
        .locator(`input[type="radio"][value="${f.member.user_id}"]`)
        .check();
      await f.form
        .getByRole("button", { name: "Apply references", exact: true })
        .click();
    } else if (field.enumValues)
      await f.form
        .getByTestId(genericCreateFieldTestId(key))
        .selectOption(field.enumValues[0] as string);
    else
      await f.form
        .getByTestId(genericCreateFieldTestId(key))
        .fill("  Authored coordination summary  ");
  }
}
export async function retainCoordinationUncertainResult(
  page: Page,
  f: Awaited<ReturnType<typeof openCoordinationFixture>>,
) {
  const path = `**/incidents/${f.incident}/views/${f.target.viewSchemaId}/rows`;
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
    .getByTestId(genericCreateSubmitTestId(f.target.viewSchemaId))
    .click();
  await captured;
  const summary = recoveryEntry(page);
  await expect(summary).toBeVisible();
  await page.getByTestId(workbookInspectorCloseButtonTestId(f.view)).click();
  await openRecoveryItem(page, /^Coordination creation ·/);
  const recovery = page.getByRole("region", {
    name: "Retained Coordination authoring",
    exact: true,
  });
  await expect(
    recovery.getByRole("button", { name: "Recover submission", exact: true }),
  ).toBeEnabled();
  return { path, summary, recovery };
}
