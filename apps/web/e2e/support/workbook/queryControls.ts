import {
  gridFilterFieldTestId,
  workbookFilterPopoverTriggerTestId,
} from "@cartulary/ui-contracts";
import type { Page } from "@playwright/test";
import { expect } from "../../fixtures";
import { settledAlternative } from "../runtime/settledAlternative";

export async function openFilterPopover(page: Page, viewSchemaId: string) {
  const trigger = page.getByTestId(
    workbookFilterPopoverTriggerTestId(viewSchemaId),
  );
  await expect(trigger).toBeVisible();
  const field = page.getByTestId(gridFilterFieldTestId(viewSchemaId));
  // Callers may arrive with the popover already open; its trigger reports it.
  const collapsed = trigger.and(page.getByRole("button", { expanded: false }));
  if (
    (await settledAlternative(field, collapsed, "shared_step_entry")) ===
    "alternative"
  )
    await collapsed.click();
  await expect(field).toBeVisible();
}
