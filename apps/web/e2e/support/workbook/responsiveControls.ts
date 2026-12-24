import {
  gridShellTestId,
  saveStateTestId,
  surfaceTabTestId,
  systemViewSwitcherMenuTestId,
  systemViewSwitcherTriggerTestId,
  workbookShellSlotTestId,
  workbookSurfacesMenuOptionTestId,
  workbookSurfacesMenuTriggerTestId,
} from "@cartulary/ui-contracts";
import { requiredBuiltInWorkbookSurfaceIds } from "@cartulary/view-contracts";
import { expect, type Locator, type Page } from "@playwright/test";
import { settledAlternative } from "../runtime/settledAlternative";

/** The view bar's control groups that fold behind a disclosure in compact bands. */
export type ViewBarGroup = "Query" | "View options";

/**
 * Shows a workbook surface through the control the shell offers for it. A
 * built-in surface is a tab in the base band and a surfaces-menu option in
 * the others; every other view is in the system view switcher.
 */
export async function showWorkbookSurface(page: Page, view: string) {
  if (requiredBuiltInWorkbookSurfaceIds.includes(view)) {
    const tab = page.getByTestId(surfaceTabTestId(view));
    const menu = page.getByTestId(workbookSurfacesMenuTriggerTestId());
    if (
      (await settledAlternative(tab, menu, "responsive_presentation")) ===
      "primary"
    )
      await tab.click();
    else {
      await menu.click();
      await page.getByTestId(workbookSurfacesMenuOptionTestId(view)).click();
    }
  } else {
    await page.getByTestId(systemViewSwitcherTriggerTestId()).click();
    await page
      .locator(`[role="menuitemradio"][data-view-schema-id="${view}"]`)
      .click();
  }
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
}

/** The disclosure of a compact view-bar group. */
export function viewBarDisclosure(
  page: Page,
  group: ViewBarGroup,
  expanded?: boolean,
) {
  return page
    .getByRole("region", {
      name: "Workbook query and action controls",
      exact: true,
    })
    .getByRole("button", {
      name: `${group} controls`,
      exact: true,
      ...(expanded === undefined ? {} : { expanded }),
    });
}

/**
 * Makes a view-bar control visible. Compact bands fold its group behind a
 * disclosure; an open disclosure or an inline group already shows it. The
 * returned `conceal` folds the group again only if revealing opened it.
 */
export async function revealViewBarControl(
  page: Page,
  control: Locator,
  group: ViewBarGroup,
) {
  const collapsed = viewBarDisclosure(page, group, false);
  const folded =
    (await settledAlternative(
      control,
      collapsed,
      "responsive_presentation",
    )) === "alternative";
  if (folded) await collapsed.click();
  await expect(control).toBeVisible();
  return {
    control,
    conceal: async () => {
      if (!folded) return;
      // An open group closes itself when focus or a pointer leaves it, so the
      // caller's steps may already have folded it.
      const expanded = viewBarDisclosure(page, group, true);
      if (
        (await settledAlternative(expanded, collapsed, "shared_step_entry")) ===
        "primary"
      )
        await expanded.click();
      await expect(collapsed).toBeVisible();
    },
  };
}

/**
 * Opens a view-bar group with the keyboard when the band folds it behind its
 * disclosure, so a check can reach the group's controls, and returns how to
 * close it again. An inline group needs neither. `member` is one of the
 * group's controls.
 */
export async function openViewBarGroup(
  page: Page,
  member: Locator,
  group: ViewBarGroup,
) {
  const collapsed = viewBarDisclosure(page, group, false);
  const folded =
    (await settledAlternative(member, collapsed, "responsive_presentation")) ===
    "alternative";
  if (folded) await collapsed.press("Enter");
  return {
    close: async () => {
      if (folded) await viewBarDisclosure(page, group, true).press("Escape");
    },
  };
}

/**
 * Shows one inspector section. A wide inspector lists its sections; a narrow
 * one puts them behind the Sections chooser.
 */
export async function showInspectorSection(
  scope: Page | Locator,
  label: string,
) {
  const sections = scope.getByRole("navigation", {
    name: "Inspector sections",
    exact: true,
  });
  const chooser = scope.getByRole("button", {
    name: /^Sections: /u,
    expanded: false,
  });
  if (
    (await settledAlternative(sections, chooser, "responsive_presentation")) ===
    "alternative"
  )
    await chooser.click();
  await sections.getByRole("button", { name: label, exact: true }).click();
}

/**
 * The status strip of the surface on screen, which is the last row of every
 * surface, an extension workspace included: the save status is on the line
 * of More views, a pointer reaches every entry of the More views menu, and
 * the surface has one strip, which holds both.
 */
export async function expectStatusStripIntact(page: Page) {
  const trigger = page.getByTestId(systemViewSwitcherTriggerTestId());
  const saveState = page.getByTestId(saveStateTestId());
  const line = await trigger.boundingBox();
  const status = await saveState.boundingBox();
  if (line === null || status === null)
    throw new Error("The status strip shows no More views or no save status");
  expect(
    {
      aboveTheLine: Math.max(0, Math.round(line.y - status.y)),
      belowTheLine: Math.max(
        0,
        Math.round(status.y + status.height - (line.y + line.height)),
      ),
    },
    "save status outside the line of More views, in px",
  ).toEqual({ aboveTheLine: 0, belowTheLine: 0 });

  await trigger.click();
  const menu = page.getByTestId(systemViewSwitcherMenuTestId());
  await expect(menu).toBeVisible();
  const unreachable = await menu.evaluate((element) =>
    Array.from(
      element.querySelectorAll<HTMLElement>('[role="menuitemradio"]'),
    ).flatMap((entry) => {
      // The menu scrolls its own entries; a pointer reaches one once it is
      // scrolled into the menu.
      entry.scrollIntoView({ block: "nearest" });
      const box = entry.getBoundingClientRect();
      const hit = document.elementFromPoint(
        box.left + box.width / 2,
        box.top + box.height / 2,
      );
      return hit !== null && entry.contains(hit)
        ? []
        : [entry.textContent ?? ""];
    }),
  );
  expect(unreachable, "More views entries a pointer cannot reach").toEqual([]);
  await page.keyboard.press("Escape");
  await expect(menu).toHaveCount(0);
  await expect(trigger).toBeFocused();

  const strip = page.getByTestId(workbookShellSlotTestId("status-strip"));
  await expect(strip, "one status strip on the surface").toHaveCount(1);
  await expect(strip.getByTestId(saveStateTestId())).toBeVisible();
  await expect(
    strip.getByTestId(systemViewSwitcherTriggerTestId()),
  ).toBeVisible();
}
