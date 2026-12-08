import { scrollGridTargetIntoView } from "@cartulary/test-utils/grid";
import {
  genericCreateFieldTestId,
  genericCreateSubmitTestId,
  gridShellTestId,
  workbookColumnsMenuTestId,
  workbookColumnsMenuTriggerTestId,
  workbookInspectorToggleTestId,
} from "@cartulary/ui-contracts";
import {
  evidenceViewSchemaId,
  hostsViewSchemaId,
  identitiesViewSchemaId,
  requireViewContract,
} from "@cartulary/view-contracts";
import { expect, type Page } from "@playwright/test";
import { createIncident } from "../incidents/fixtures";
import { uniqueIncidentKey } from "../runtime/fixtureIdentity";
import { installOwnedRoute } from "../transport/requestInterception";
import { activateCandidateIdentities } from "./references";
import {
  revealViewBarControl,
  showWorkbookSurface,
} from "./responsiveControls";

export async function openOrdinaryFixture(
  page: Page,
  view: string = evidenceViewSchemaId,
  navigate: (url: string) => Promise<unknown> = (url) => page.goto(url),
) {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("ORC"),
    "Ordinary workbook authoring",
  );
  await navigate(
    `/?incident_id=${incident}&view_schema_id=${encodeURIComponent(view)}`,
  );
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
  return { incident, view };
}
export async function switchOrdinarySheet(page: Page, view: string) {
  await showWorkbookSurface(page, view);
}
export async function ordinaryField(page: Page, view: string, key: string) {
  const field = requireViewContract(view).fieldMap[key];
  if (!field?.createWritable) throw new Error(`Missing ordinary field ${key}`);
  const testId = genericCreateFieldTestId(key);
  // A hidden-by-default field is authored in its grid column on the entity
  // sheets and in the inspector elsewhere. Showing the column (check) and
  // opening the inspector are both idempotent.
  if (field.defaultHidden) {
    if (view === hostsViewSchemaId || view === identitiesViewSchemaId) {
      const { control: columns, conceal } = await revealViewBarControl(
        page,
        page.getByTestId(workbookColumnsMenuTriggerTestId(view)),
        "View options",
      );
      await columns.click();
      const menu = page.getByTestId(workbookColumnsMenuTestId(view));
      await menu
        .getByRole("checkbox", { name: field.label, exact: true })
        .check();
      await columns.click();
      await expect(menu).toHaveCount(0);
      await conceal();
    } else await page.getByTestId(workbookInspectorToggleTestId(view)).click();
  }
  // Returns at once when the field is already visible.
  await scrollGridTargetIntoView({
    page,
    surface: view,
    targetTestId: testId,
  });
  return page.getByTestId(testId);
}
export async function fillOrdinaryField(
  page: Page,
  view: string,
  key: string,
  value: string,
) {
  const input = await ordinaryField(page, view, key);
  const field = requireViewContract(view).fieldMap[key];
  if (!field) throw new Error("Missing field");
  const tag = await input.evaluate((element) => element.tagName);
  if (tag === "DIV") {
    await input
      .getByRole("button", { name: /^Choose /u })
      .first()
      .click();
    await activateCandidateIdentities(
      input.getByRole("group", { name: field.label, exact: true }),
      value,
    );
    await input
      .getByRole("button", { name: "Apply references", exact: true })
      .click();
  } else if (tag === "SELECT") await input.selectOption(value);
  else if (field.readKind === "boolean")
    await input.setChecked(value === "true");
  else await input.fill(value);
  return input;
}
export async function commitOrdinary(page: Page, view: string) {
  const id = genericCreateSubmitTestId(view);
  // Returns at once when the submit control is already visible.
  await scrollGridTargetIntoView({ page, surface: view, targetTestId: id });
  const button = page.getByTestId(id);
  await button.click();
}
export async function retainOrdinaryUncertainty(
  page: Page,
  incident: string,
  view: string = evidenceViewSchemaId,
  malformed = false,
) {
  const bodies: string[] = [];
  await installOwnedRoute(
    page,
    `**/incidents/${incident}/views/${view}/rows`,
    async (route) => {
      bodies.push(route.request().postData() ?? "");
      const response = await route.fetch();
      expect(response.ok()).toBe(true);
      if (bodies.length > 1) await route.fulfill({ response });
      else if (malformed)
        await route.fulfill({
          response,
          body: JSON.stringify({
            data: { row: {} },
            meta: { request_id: "broken-receipt" },
          }),
        });
      else await route.abort("failed");
    },
  );
  await commitOrdinary(page, view);
  const recovery = page.getByRole("region", {
    name: "Row creation",
    exact: true,
  });
  await expect(
    recovery.getByRole("button", { name: "Recover submission", exact: true }),
  ).toBeVisible();
  return { bodies, recovery };
}
