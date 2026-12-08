import type { Locator } from "@playwright/test";
import { expect } from "../../fixtures";
import { settledAlternative } from "../runtime/settledAlternative";

/**
 * Moves Workbook Find to its next or previous match and waits for the panel
 * to collapse before the match takes focus.
 *
 * Navigation is unavailable while Find recomputes (design Workbook Find
 * presentation). A saved edit's follow-up view read can replace the loaded
 * rows after the status already reports the matches, and the rescan that
 * follows ignores a keystroke that lands during it. An ignored keystroke has
 * no effect, so repeat it until navigation collapses the panel.
 */
export async function navigateFind(
  input: Locator,
  direction: "Enter" | "Shift+Enter" = "Enter",
) {
  // The Find entry controls the panel by id and stays when the panel
  // collapses, reporting it closed.
  const panelId = await input
    .locator("xpath=ancestor::section[1]")
    .getAttribute("id");
  if (panelId === null) throw new Error("Workbook Find panel has no id");
  const collapsed = input
    .page()
    .locator(`button[aria-controls="${panelId}"][aria-expanded="false"]`);
  await expect(async () => {
    // A keystroke from an earlier attempt may collapse the panel after that
    // attempt stopped waiting; press again only while it is still open.
    if (
      (await settledAlternative(input, collapsed, "independent_settlement", {
        timeout: 2_000,
      })) === "primary"
    )
      await input.press(direction, { timeout: 1_000 });
    await expect(input).toHaveCount(0, { timeout: 2_000 });
  }).toPass({ timeout: 10_000 });
}
