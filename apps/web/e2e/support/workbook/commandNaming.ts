import { workbookInspectorFeatureActionTestId } from "@cartulary/ui-contracts";
import { expect, type Page } from "@playwright/test";

/**
 * A command names the opening and the primary action of the form it opens
 * names the commit. No button inside the content a command opened shares the
 * command's accessible name, compared without letter case.
 */
export async function expectCommandNamesItsOpening(
  page: Page,
  viewSchemaId: string,
  featureKey: string,
) {
  const command = page.getByTestId(
    workbookInspectorFeatureActionTestId(viewSchemaId, featureKey),
  );
  const content = page
    .locator(`li[data-inspector-feature="${featureKey}"]`)
    .filter({ has: command })
    .locator(`[data-inspector-feature-content="${featureKey}"]`);
  await expect(content).toBeVisible();
  const name = (await command.innerText()).trim();
  expect(name).not.toBe("");
  const sameName = new RegExp(
    `^\\s*${name.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}\\s*$`,
    "i",
  );
  await expect(content.getByRole("button", { name: sameName })).toHaveCount(0);
}
