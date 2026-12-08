import { expect, type Page } from "@playwright/test";
import { settledAlternative } from "../runtime/settledAlternative";

export function recoveryEntry(page: Page) {
  return page.getByRole("button", { name: /^Recovery \(\d+\)$/ });
}
/** Exercises the production entry and identity-labelled list, including settled notices. */
export async function openRecoveryItem(page: Page, name: RegExp) {
  const panel = page.getByRole("region", {
    name: "Recovery navigation",
    exact: true,
  });
  // Callers may arrive with the panel open, on its list or on one item.
  const closedEntry = page.getByRole("button", {
    name: /^Recovery \(\d+\)$/,
    expanded: false,
  });
  if (
    (await settledAlternative(panel, closedEntry, "shared_step_entry")) ===
    "alternative"
  )
    await closedEntry.click();
  const all = panel.getByRole("button", { name: "All recovery", exact: true });
  if (
    (await settledAlternative(
      all,
      panel.getByRole("heading", { name: "Recovery", exact: true }),
      "shared_step_entry",
    )) === "primary"
  )
    await all.click();
  const item = panel.getByRole("button", { name, includeHidden: true });
  await expect(item).toHaveCount(1);
  // Settlement can move the same identity into the collapsed Completed group
  // between observation and click. Retry through the real disclosure control.
  const completed = panel
    .locator("details:not([open])")
    .filter({ has: page.getByRole("button", { name, includeHidden: true }) })
    .locator(":scope > summary");
  await expect(async () => {
    if (
      (await settledAlternative(item, completed, "independent_settlement", {
        timeout: 1_000,
      })) === "alternative"
    )
      await completed.click({ timeout: 1_000 });
    await item.click({ timeout: 1_000 });
  }).toPass({ timeout: 10_000 });
  return panel;
}

/** The common panel heading owns focus after explicit recovery activation. */
export async function expectRecoveryFocus(page: Page, label: string) {
  const heading = page
    .getByRole("region", { name: "Recovery navigation", exact: true })
    .locator(":scope > h2");
  await expect(heading).toHaveText(label);
  await expect(heading).toBeFocused();
}
