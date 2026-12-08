import {
  workbookColumnsMenuTestId,
  workbookColumnsMenuTriggerTestId,
} from "@cartulary/ui-contracts";
import { timelineViewSchemaId } from "@cartulary/view-contracts";
import { expect, type Locator, type Page } from "@playwright/test";
import { revealViewBarControl } from "./responsiveControls";

export async function showTimelineCollectionColumns(
  page: Page,
  labels: readonly string[] = ["Hosts", "Identities", "Tags"],
) {
  const { control: columns, conceal } = await revealViewBarControl(
    page,
    page.getByTestId(workbookColumnsMenuTriggerTestId(timelineViewSchemaId)),
    "View options",
  );
  await columns.click();
  const menu = page.getByTestId(
    workbookColumnsMenuTestId(timelineViewSchemaId),
  );
  const boxes = menu.getByRole("checkbox");
  for (const label of [...labels].reverse()) {
    await menu.getByRole("checkbox", { name: label, exact: true }).check();
    const earlier = menu.getByRole("button", {
      name: `Move ${label} earlier`,
      exact: true,
    });
    // The menu lists columns in position order, and only the first one cannot
    // move earlier. Each move settles before the next.
    const start = (
      await boxes.evaluateAll((inputs) =>
        inputs.map((input) => input.closest("label")?.textContent?.trim()),
      )
    ).indexOf(label);
    for (let position = start; position > 0; position -= 1) {
      await earlier.click();
      await expect(boxes.nth(position - 1)).toHaveAccessibleName(label);
    }
    await expect(earlier).toBeDisabled();
  }
  await boxes.first().focus();
  await page.keyboard.press("Escape");
  await expect(menu).toHaveCount(0);
  await conceal();
}

export async function expectCollectionControlPainted(control: Locator) {
  await expect(control).toBeVisible();
  await expect(control).toBeInViewport();
  const result = await control.evaluate((element) => {
    const rect = element.getBoundingClientRect();
    if (rect.width <= 0 || rect.height <= 0) return "empty control";
    for (
      let parent: Element | null = element;
      parent;
      parent = parent.parentElement
    ) {
      const style = window.getComputedStyle(parent);
      if (
        style.opacity === "0" ||
        style.visibility === "hidden" ||
        style.clipPath !== "none"
      )
        return "unpainted control";
      const bounds = parent.getBoundingClientRect();
      if (
        parent !== element &&
        style.overflowX !== "visible" &&
        (rect.left < bounds.left - 1 || rect.right > bounds.right + 1)
      )
        return "horizontal clipping";
      if (
        parent !== element &&
        style.overflowY !== "visible" &&
        (rect.top < bounds.top - 1 || rect.bottom > bounds.bottom + 1)
      )
        return `vertical clipping: ${element.tagName} (${rect.height}px) inside ${parent.tagName} (${bounds.height}px)`;
    }
    return "painted";
  });
  expect(result).toBe("painted");
}
