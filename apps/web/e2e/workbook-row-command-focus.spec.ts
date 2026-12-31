import { scrollGridTargetIntoView } from "@cartulary/test-utils/grid";
import {
  entityInspectButtonTestId,
  evidenceAccessMessageTestId,
  gridGroupingSelectTestId,
  gridGroupRowsSelector,
  gridShellTestId,
  rowCellTestId,
} from "@cartulary/ui-contracts";
import {
  evidenceViewSchemaId,
  hostsViewSchemaId,
  identitiesViewSchemaId,
} from "@cartulary/view-contracts";
import type { Locator, Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { createIncident } from "./support/incidents/fixtures";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { createViewRow } from "./support/workbook/query";

// Design §8.4 and §8.5: the row's command that opened an inspector is its
// invoker. The inspector beside the grid narrows it, and the commands column
// stands at the grid's far end, so the command must stay drawn to keep focus.

const surfaces = [
  {
    command: (recordId: string) => entityInspectButtonTestId("host", recordId),
    nameField: "host.display_name",
    view: hostsViewSchemaId,
  },
  {
    command: (recordId: string) =>
      entityInspectButtonTestId("identity", recordId),
    nameField: "identity.display_name",
    view: identitiesViewSchemaId,
  },
  {
    command: (recordId: string) => evidenceAccessMessageTestId(recordId, "row"),
    nameField: "evidence.title",
    view: evidenceViewSchemaId,
  },
] as const;

/** Whether the whole element lies inside the grid's own scrollport. */
function shownInGrid(command: Locator) {
  return command.evaluate((element) => {
    const grid = element.closest('[role="grid"], [role="treegrid"]');
    if (grid === null) return false;
    const box = element.getBoundingClientRect();
    const port = grid.getBoundingClientRect();
    return (
      box.left >= port.left &&
      box.right <= port.right &&
      box.top >= port.top &&
      box.bottom <= port.bottom
    );
  });
}

async function expectCommandHoldsFocus(page: Page, command: Locator) {
  await expect(command).toBeFocused();
  await expect.poll(() => shownInGrid(command)).toBe(true);
  // The commands column holds no cell of the grid's selection.
  await expect(
    page.locator('.cartulary-grid-actions-cell[aria-selected="true"]'),
  ).toHaveCount(0);
}

/** Two records on a surface, open in the browser: Alpha and Bravo. */
async function openSurface(
  page: Page,
  incidentId: string,
  { nameField, view }: (typeof surfaces)[number],
) {
  const records = [];
  for (const name of ["Alpha", "Bravo"])
    records.push(
      await createViewRow(page, incidentId, view, {
        client_txn_id: uniqueTxn(`row-command-focus-${name}`),
        [nameField]: name,
      }),
    );
  const [alpha, bravo] = records;
  if (!alpha || !bravo) throw new Error("Two records are required");
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(view)}`,
  );
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
  return { alpha: alpha.record_id, bravo: bravo.record_id };
}

/** The pressed command holds focus beside the open inspector and after it. */
async function expectFocusThroughInspector(page: Page, command: Locator) {
  const inspector = page.locator('[data-workbook-slot="inspector"]');
  await expect(inspector).toBeVisible();
  await expect(inspector).toContainText("Bravo");
  await expectCommandHoldsFocus(page, command);
  await inspector
    .getByRole("button", { exact: true, name: "Close inspector" })
    .click();
  await expect(inspector).toHaveCount(0);
  await expectCommandHoldsFocus(page, command);
}

test("a row's command that opens an inspector keeps focus and takes it back when the inspector closes", async ({
  page,
}) => {
  await viewportSettlesAt(page, { height: 720, width: 1280 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("row-command-focus"),
    "Row command focus",
  );
  for (const surface of surfaces) {
    const { command, nameField, view } = surface;
    const { alpha, bravo } = await openSurface(page, incidentId, surface);
    const invoker = page.getByTestId(command(bravo));
    const activeText = page.getByTestId(rowCellTestId(alpha, nameField));
    for (const pointer of [true, false]) {
      // The active cell stands in another row than the command. The pointer
      // leaves its editor open; the key press comes from the cell.
      await scrollGridTargetIntoView({
        page,
        surface: view,
        targetTestId: rowCellTestId(alpha, nameField),
      });
      await activeText.click();
      if (!pointer) await page.keyboard.press("Escape");
      await scrollGridTargetIntoView({
        page,
        surface: view,
        targetTestId: command(bravo),
      });
      if (pointer) await invoker.click();
      else {
        await invoker.focus();
        await page.keyboard.press("Enter");
      }
      await expectFocusThroughInspector(page, invoker);
    }
    // The keyboard leaves the commands the way it did before: over the
    // commands of the rows to the active cell, the grid's one tab stop.
    // Evidence lists the newest record first.
    const alphaIsBelow = await page.evaluate(
      ([first, second]) => {
        const row = (id: string | undefined) =>
          Number(
            document
              .querySelector(`[role="row"][data-grid-record-id="${id}"]`)
              ?.getAttribute("aria-rowindex"),
          );
        return row(first) > row(second);
      },
      [alpha, bravo],
    );
    let stop = "command";
    for (let step = 0; step < 12 && stop === "command"; step += 1) {
      await page.keyboard.press(alphaIsBelow ? "Tab" : "Shift+Tab");
      stop = await page.evaluate(
        (testId) => {
          const focused = document.activeElement;
          if (focused?.querySelector(`[data-testid="${testId}"]`))
            return "active cell";
          return focused?.closest(".cartulary-grid-actions-cell")
            ? "command"
            : (focused?.outerHTML.slice(0, 200) ?? "nothing");
        },
        rowCellTestId(alpha, nameField),
      );
    }
    expect(stop).toBe("active cell");
  }
});

test("a grouped row's command keeps focus without an active cell, and the grid keeps one tab stop", async ({
  page,
}) => {
  await viewportSettlesAt(page, { height: 720, width: 1280 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("row-command-group"),
    "Row command focus in a group",
  );
  const [hosts] = surfaces;
  const { bravo } = await openSurface(page, incidentId, hosts);
  await page
    .getByTestId(gridGroupingSelectTestId(hosts.view))
    .selectOption("host.host_state");
  await expect(
    page.locator(gridGroupRowsSelector(hosts.view, "host.host_state")),
  ).not.toHaveCount(0);
  const invoker = page.getByTestId(hosts.command(bravo));
  await scrollGridTargetIntoView({
    page,
    surface: hosts.view,
    targetTestId: hosts.command(bravo),
  });
  await invoker.click();
  await expectFocusThroughInspector(page, invoker);
  // Focus leaves the commands: no cell of theirs is left as a tab stop, and
  // the row's first field is the grid's.
  await page.keyboard.press("Tab");
  await expect(invoker).not.toBeFocused();
  const stops = page
    .getByTestId(gridShellTestId(hosts.view))
    .locator('[role="gridcell"][tabindex="0"]');
  await expect(stops).toHaveCount(1);
  await expect(
    stops.locator(`[data-grid-field-key="${hosts.nameField}"]`),
  ).toHaveCount(1);
});
