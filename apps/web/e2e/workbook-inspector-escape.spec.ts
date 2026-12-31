import {
  gridShellTestId,
  rowCellTestId,
  workbookInspectorToggleTestId,
} from "@cartulary/ui-contracts";
import {
  hostsViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import { expect, test } from "./fixtures";
import { createIncident } from "./support/incidents/fixtures";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { createViewRow } from "./support/workbook/query";
import { activateCommittedGridCell } from "./support/workbook/rowMutations";

test("Escape closes an inspector beside the grid from inside it and never from a cell, on Timeline as on Hosts", async ({
  page,
}) => {
  await viewportSettlesAt(page, { height: 900, width: 1440 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("inspector-escape"),
    "Inspector escape",
  );
  for (const [view, nameField, field] of [
    [
      timelineViewSchemaId,
      "timeline.activity_synopsis_text",
      "timeline.date_entered_text",
    ],
    [hostsViewSchemaId, "host.display_name", "host.display_name"],
  ] as const) {
    const records: string[] = [];
    for (const name of ["Alpha", "Bravo"])
      records.push(
        (
          await createViewRow(page, incidentId, view, {
            client_txn_id: uniqueTxn(`inspector-escape-${name}`),
            [nameField]: name,
          })
        ).record_id,
      );
    const [alpha = "", bravo = ""] = records;
    await page.goto(
      `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(view)}`,
    );
    await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
    const cell = (record: string) =>
      page
        .getByTestId(rowCellTestId(record, field))
        .locator("xpath=ancestor::*[@role='gridcell'][1]");
    const editor = page.locator('[data-grid-editing="true"]');
    const inspector = page.locator('[data-workbook-slot="inspector"]');
    const toggle = page.getByTestId(workbookInspectorToggleTestId(view));

    await activateCommittedGridCell(cell(alpha));
    await toggle.click();
    await expect(inspector).toContainText("Alpha");

    // In the grid the key belongs to the cell: it leaves the editor, and in a
    // cell that has none it does nothing. `F2` is a key of Timeline alone.
    await activateCommittedGridCell(cell(bravo));
    if (view === timelineViewSchemaId) {
      await page.keyboard.press("F2");
      await expect(editor).toHaveCount(1);
      await page.keyboard.press("Escape");
      await expect(editor).toHaveCount(0);
    }
    await expect(cell(bravo)).toBeFocused();
    await expect(inspector).toBeVisible();
    const shown = await inspector.innerText();
    await page.keyboard.press("Escape");
    await page.keyboard.press("Escape");
    await expect(cell(bravo)).toBeFocused();
    await expect(inspector).toBeVisible();
    expect(await inspector.innerText()).toBe(shown);

    // Inside the inspector it closes it.
    await inspector
      .getByRole("button", { exact: true, name: "Close inspector" })
      .focus();
    await page.keyboard.press("Escape");
    await expect(inspector).toHaveCount(0);
    // The command that opened it takes focus back.
    await expect(toggle).toBeFocused();
  }
});
