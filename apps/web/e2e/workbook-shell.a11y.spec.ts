import {
  dataTestIdSelector,
  gridFilterApplyTestId,
  gridFilterFieldTestId,
  gridGroupingSelectTestId,
  rowCellTestId,
  savedViewSelectorTestId,
  saveStateTestId,
  surfaceTabTestId,
  systemViewSwitcherMenuTestId,
  systemViewSwitcherOptionTestId,
  systemViewSwitcherTriggerTestId,
  timelineInspectorTestId,
  workbookFilterPopoverTestId,
  workbookFocusAnchorTestId,
  workbookInspectorToggleTestId,
  workbookResponsiveBandTestId,
  workbookShellReadyTestId,
  workbookShellSlotLabel,
  workbookShellSlots,
  workbookShellSlotTestId,
  workbookSortMenuTestId,
  workbookSortMenuTriggerTestId,
  workbookSurfacesMenuTriggerTestId,
} from "@cartulary/ui-contracts";
import {
  hostsViewSchemaId,
  indicatorsViewSchemaId,
  notesViewSchemaId,
  requiredBuiltInWorkbookSurfaceIds,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Locator, Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { expectAllInteractiveControlsNamed } from "./support/accessibility/assertions";
import { expectVisibleSemanticGridCellFocus } from "./support/accessibility/grid";
import {
  expectInitialTabRoundTrip,
  expectVisibleFocus,
} from "./support/accessibility/keyboard";
import { withPresentation } from "./support/accessibility/presentation";
import { expectAndRecordContrast } from "./support/accessibility/records";
import { expectWorkbookSavePresentation } from "./support/accessibility/status";
import { createIncident } from "./support/incidents/fixtures";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { expectBrowsingStatus } from "./support/workbook/browsingStatus";
import {
  mountedGridCell,
  semanticGridCell,
} from "./support/workbook/keyboardGrid";
import { createViewRow } from "./support/workbook/query";
import { observeQuery, seed } from "./support/workbook/queryBrowsing";
import { openFilterPopover } from "./support/workbook/queryControls";
import { expectMenuTakesItsRoom } from "./support/workbook/responsiveControls";
import { openTimelineInspector } from "./support/workbook/rowMutations";
import { observeSaveEvents, saveEvents } from "./support/workbook/saveStatus";
import { expectIncidentHeadingAndHeaders } from "./support/workbook/shellAccessibility";

// Below the supported minimum the identity shares the incident bar's controls
// scrollport: its key, chevron and focus ring stay inside it, clear of the
// lifecycle text, and its disclosure is not clipped by it. The title yields
// first; the key truncates only once the identity fills the scrollport.
async function expectBelowMinimumIncidentIdentity(
  identity: Locator,
  details: Locator,
) {
  await expectVisibleFocus(identity);
  await expect
    .poll(() =>
      identity.evaluate((button) => {
        const key = button.querySelector("strong");
        const title = button.querySelector("strong + span");
        const chevron = button.querySelector("svg");
        const lifecycle = document.querySelector(
          '[role="status"][aria-label="Incident lifecycle"]',
        );
        let port = button.parentElement;
        while (port && getComputedStyle(port).overflowX === "visible")
          port = port.parentElement;
        if (!key || !title || !chevron || !lifecycle || !port) return "missing";
        const own = button.getBoundingClientRect();
        const style = getComputedStyle(button);
        const ring =
          Number.parseFloat(style.outlineWidth) +
          Number.parseFloat(style.outlineOffset);
        const portBox = port.getBoundingClientRect();
        const portLeft = portBox.left + port.clientLeft;
        const portTop = portBox.top + port.clientTop;
        const portStyle = getComputedStyle(port);
        const portContent =
          port.clientWidth -
          Number.parseFloat(portStyle.paddingLeft) -
          Number.parseFloat(portStyle.paddingRight);
        const keyBox = key.getBoundingClientRect();
        const hit = document.elementFromPoint(
          keyBox.left + keyBox.width / 2,
          keyBox.top + keyBox.height / 2,
        );
        return {
          keyShown: keyBox.width > 0,
          keyYieldsLast:
            key.scrollWidth <= key.clientWidth ||
            (title.getBoundingClientRect().width < 0.5 &&
              own.width >= portContent - 0.5),
          keyHit: hit !== null && button.contains(hit),
          contentInside: [keyBox, chevron.getBoundingClientRect()].every(
            (box) => box.left >= own.left - 0.5 && box.right <= own.right + 0.5,
          ),
          clearOfLifecycle:
            own.right <= lifecycle.getBoundingClientRect().left + 0.5,
          ringInside:
            own.left - ring >= portLeft - 0.5 &&
            own.right + ring <= portLeft + port.clientWidth + 0.5 &&
            own.top - ring >= portTop - 0.5 &&
            own.bottom + ring <= portTop + port.clientHeight + 0.5,
        };
      }),
    )
    .toEqual({
      keyShown: true,
      keyYieldsLast: true,
      keyHit: true,
      contentInside: true,
      clearOfLifecycle: true,
      ringInside: true,
    });
  await identity.press("Enter");
  await expect(details).toBeVisible();
  await expect
    .poll(() =>
      details.evaluate((region) => {
        const key = region.querySelector("strong");
        if (!key) return "missing";
        const box = region.getBoundingClientRect();
        const keyBox = key.getBoundingClientRect();
        const hit = document.elementFromPoint(
          keyBox.left + keyBox.width / 2,
          keyBox.top + keyBox.height / 2,
        );
        return {
          inViewport:
            box.left >= 0 &&
            box.top >= 0 &&
            box.right <= window.innerWidth &&
            box.bottom <= window.innerHeight,
          keyHit: hit !== null && region.contains(hit),
        };
      }),
    )
    .toEqual({ inViewport: true, keyHit: true });
  await identity.press("Escape");
  await expect(details).toHaveCount(0);
  await expect(identity).toBeFocused();
}

test("a11y.workbook-shell.row-01 Verify incident heading, content-backed headers, shell regions, tabs, switchers, menus, inspector controls, and status strip retain names and keyboard access.", async ({
  page,
}) => {
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("A11YWORKBOOKSHELL"),
    "a11y.workbook-shell.row-01 workbook shell",
  );
  const timelineRow = await createViewRow(
    page,
    incidentId,
    timelineViewSchemaId,
    {
      client_txn_id: uniqueTxn("a11y.workbook-shell-01-row"),
      "timeline.activity_utc_text": "2026-05-31T09:00:00Z",
      "timeline.activity_synopsis_text":
        "browser.workbook-shell accessibility shell row",
      "timeline.raw_activity_text": "Inspector control coverage",
    },
  );

  await page.goto(`/?incident_id=${incidentId}`);
  const shell = page.getByTestId(workbookShellReadyTestId());
  await expect(shell).toBeVisible();
  await expect(
    page.getByRole("region", { name: "Workbook shell" }),
  ).toHaveCount(1);

  const statusStrip = shell.getByRole("region", {
    name: workbookShellSlotLabel("status-strip"),
    exact: true,
  });
  const diagnostic = statusStrip.getByTestId(workbookFocusAnchorTestId());
  await expect(diagnostic).toHaveText("cleared");
  await expect(statusStrip.getByTestId(saveStateTestId())).toHaveText("Saved");
  const initialStatus = await statusStrip.ariaSnapshot();
  expect(initialStatus).toContain("Saved");
  expect.soft(initialStatus).not.toContain("cleared");
  await observeSaveEvents(page);

  await viewportSettlesAt(page, { width: 1024, height: 720 });
  const activityCell = await expectVisibleSemanticGridCellFocus(
    await mountedGridCell(
      page,
      timelineViewSchemaId,
      timelineRow.record_id,
      "timeline.activity_utc_text",
    ),
  );
  const activityAnchor = `${timelineViewSchemaId}:${timelineRow.record_id}:timeline.activity_utc_text`;
  await expect(diagnostic).toHaveText(activityAnchor);
  const activeStatus = await statusStrip.ariaSnapshot();
  expect(activeStatus).toContain("Saved");
  expect.soft(activeStatus).not.toContain(activityAnchor);

  await activityCell.press("ArrowRight");
  const localDateCell = semanticGridCell(
    page.getByTestId(
      rowCellTestId(timelineRow.record_id, "timeline.activity_local_text"),
    ),
  );
  await expectVisibleFocus(localDateCell);
  const movedAnchor = `${timelineViewSchemaId}:${timelineRow.record_id}:timeline.activity_local_text`;
  await expect(diagnostic).toHaveText(movedAnchor);
  const movedStatus = await statusStrip.ariaSnapshot();
  expect(movedStatus).toContain("Saved");
  expect.soft(movedStatus).not.toContain(movedAnchor);

  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const hostsTab = page.getByTestId(surfaceTabTestId(hostsViewSchemaId));
  await hostsTab.focus();
  await hostsTab.press("Enter");
  await expect(hostsTab).toHaveAttribute("aria-selected", "true");
  await expect(diagnostic).toHaveText("cleared");
  const hostsStatus = await statusStrip.ariaSnapshot();
  expect(hostsStatus).toContain("Saved");
  expect.soft(hostsStatus).not.toContain("cleared");
  const timelineTab = page.getByTestId(surfaceTabTestId(timelineViewSchemaId));
  await timelineTab.focus();
  await timelineTab.press("Enter");
  await expect(timelineTab).toHaveAttribute("aria-selected", "true");
  expect(await saveEvents(page)).toEqual([]);

  await expectIncidentHeadingAndHeaders(page, "Row");
  const identity = page.getByRole("button", { name: /^Incident details:/ });
  await expect(identity).toHaveAccessibleName(
    /a11y.workbook-shell.row-01 workbook shell/,
  );
  await expectVisibleFocus(identity);
  await identity.press("Enter");
  const identityDetails = page.getByRole("region", {
    name: "Incident identity",
    exact: true,
  });
  await expect(identityDetails).toContainText(
    "a11y.workbook-shell.row-01 workbook shell",
  );
  await expect(identityDetails.locator("strong")).toHaveText(
    await identity.locator("strong").innerText(),
  );
  await identity.press("Escape");
  await expect(identityDetails).toHaveCount(0);
  await expect(identity).toBeFocused();
  await identity.click();
  await expect(identityDetails).toBeVisible();
  await page.getByTestId(systemViewSwitcherTriggerTestId()).focus();
  await expect(identityDetails).toHaveCount(0);

  for (const viewport of [
    { width: 1024, height: 720 },
    { width: 768, height: 640 },
  ]) {
    await viewportSettlesAt(page, viewport);
    await expectIncidentHeadingAndHeaders(page, "Row");
    await expectVisibleFocus(identity);
    expect(
      await page.evaluate(
        () => document.documentElement.scrollHeight <= window.innerHeight + 1,
      ),
    ).toBe(true);
  }
  await viewportSettlesAt(page, { width: 320, height: 640 });
  await expect(
    page.getByTestId(workbookResponsiveBandTestId()),
  ).toHaveAttribute("data-workbook-responsive-band", "below_supported_minimum");
  await expectBelowMinimumIncidentIdentity(identity, identityDetails);
  await withPresentation(
    page,
    {
      textSpacing: `
        #root * {
          line-height: 1.5 !important;
          letter-spacing: 0.12em !important;
          word-spacing: 0.16em !important;
        }
        #root p { margin-block-end: 2em !important; }
      `,
    },
    () => expectBelowMinimumIncidentIdentity(identity, identityDetails),
  );
  await viewportSettlesAt(page, { width: 2048, height: 1440 });
  await withPresentation(page, { zoom: "200%" }, async () => {
    await withPresentation(
      page,
      {
        textSpacing:
          "h1, h1 * { line-height: 1.5 !important; letter-spacing: 0.12em !important; word-spacing: 0.16em !important; }",
      },
      async () => {
        await expectIncidentHeadingAndHeaders(page, "Row");
        await expectVisibleFocus(identity);
        await identity.press("Enter");
        await expect(identityDetails).toBeVisible();
        await identity.press("Escape");
        await expect(identity).toBeFocused();
      },
    );
  });
  await viewportSettlesAt(page, { width: 1440, height: 900 });

  // Footer navigation yields space before the save status under WCAG text
  // spacing at 320 CSS px: no overlap, whole accessible names, visible focus.
  await withPresentation(
    page,
    {
      viewport: { width: 320, height: 640 },
      textSpacing:
        "* { line-height: 1.5 !important; letter-spacing: 0.12em !important; word-spacing: 0.16em !important; } p { margin-bottom: 2em !important; }",
    },
    async () => {
      await expect(
        page.getByTestId(workbookResponsiveBandTestId()),
      ).toHaveAttribute(
        "data-workbook-responsive-band",
        "below_supported_minimum",
      );
      const surfaces = statusStrip.getByTestId(
        workbookSurfacesMenuTriggerTestId(),
      );
      const moreViews = statusStrip.getByTestId(
        systemViewSwitcherTriggerTestId(),
      );
      const navigation = statusStrip.getByRole("button", {
        name: "Navigation",
        exact: true,
      });
      const saveStatus = statusStrip.getByRole("group", {
        name: "Save status",
        exact: true,
      });
      await expect(surfaces).toHaveAccessibleName("Surfaces");
      await expect(moreViews).toHaveAccessibleName("More views");
      await expect(navigation).toHaveAccessibleName("Navigation");
      await expect(saveStatus.getByTestId(saveStateTestId())).toHaveText(
        "Saved",
      );
      const strip = await requiredBox(statusStrip, "status strip");
      const footer = [
        ["Surfaces", await requiredBox(surfaces, "Surfaces")],
        ["More views", await requiredBox(moreViews, "More views")],
        ["Navigation", await requiredBox(navigation, "Navigation")],
        ["Save status", await requiredBox(saveStatus, "Save status")],
      ] as const;
      for (const [name, box] of footer) {
        expect(box.x, `${name} left containment`).toBeGreaterThanOrEqual(
          strip.x - 1,
        );
        expect(
          box.x + box.width,
          `${name} right containment`,
        ).toBeLessThanOrEqual(strip.x + strip.width + 1);
      }
      footer.slice(1).forEach(([name, box], index) => {
        const [previousName, previous] = footer[index] ?? footer[0];
        expect(
          box.x,
          `${previousName} ends before ${name} starts`,
        ).toBeGreaterThanOrEqual(previous.x + previous.width - 1);
      });
      for (const control of [surfaces, moreViews, navigation]) {
        await expectVisibleFocus(control);
        const box = await requiredBox(control, "focused footer control");
        expect(box.x).toBeGreaterThanOrEqual(strip.x - 1);
        expect(box.x + box.width).toBeLessThanOrEqual(
          strip.x + strip.width + 1,
        );
      }

      // Recovery stays in the incident bar's scrollable controls; focus
      // reveals its whole label beside, not beneath, the account controls.
      const recovery = page
        .getByTestId(workbookShellSlotTestId("top-bar"))
        .getByRole("button", { name: /^Recovery \(\d+\)$/ });
      await expectVisibleFocus(recovery);
      const account = await requiredBox(
        page.getByRole("group", {
          name: "Account and application menu",
          exact: true,
        }),
        "account controls",
      );
      const recoveryBox = await requiredBox(recovery, "Recovery");
      expect(recoveryBox.x).toBeGreaterThanOrEqual(0);
      expect(recoveryBox.x + recoveryBox.width).toBeLessThanOrEqual(
        account.x + 1,
      );
    },
  );

  for (const slot of workbookShellSlots.filter(
    (slot) => slot !== "inspector",
  )) {
    const label = workbookShellSlotLabel(slot);
    const slotByTestId = shell.locator(
      dataTestIdSelector(workbookShellSlotTestId(slot)),
    );
    await expect(slotByTestId).toBeVisible();
    await expect(slotByTestId).toHaveAttribute("aria-label", label);
    await expect(shell.getByRole("region", { name: label })).toHaveCount(1);
  }
  await expect(
    shell.locator(dataTestIdSelector(workbookShellSlotTestId("inspector"))),
  ).toHaveCount(0);
  await page
    .getByTestId(workbookInspectorToggleTestId(timelineViewSchemaId))
    .click();
  const inspectorSlot = shell.locator(
    dataTestIdSelector(workbookShellSlotTestId("inspector")),
  );
  await expect(inspectorSlot).toBeVisible();
  await expect(inspectorSlot).toHaveAttribute(
    "aria-label",
    workbookShellSlotLabel("inspector"),
  );
  await expect(
    shell.getByRole("region", { name: workbookShellSlotLabel("inspector") }),
  ).toHaveCount(1);

  for (const surface of requiredBuiltInWorkbookSurfaceIds) {
    const tab = page.getByTestId(surfaceTabTestId(surface));
    await expect(tab).toBeVisible();
    await expect(tab).not.toHaveText("");
  }
  await expect(
    page.getByTestId(surfaceTabTestId(timelineViewSchemaId)),
  ).toHaveAttribute("aria-selected", "true");

  const trigger = page.getByTestId(systemViewSwitcherTriggerTestId());
  await expect(trigger).toBeVisible();
  await expect(trigger).toHaveAttribute("aria-label", "More views");
  await expectVisibleFocus(trigger);
  await page.keyboard.press("Enter");

  const menu = page.getByTestId(systemViewSwitcherMenuTestId());
  await expect(menu).toBeVisible();
  await expect(menu).toHaveAttribute("role", "menu");
  const indicatorOption = page.getByTestId(
    systemViewSwitcherOptionTestId("scope-indicators", indicatorsViewSchemaId),
  );
  await expect(indicatorOption).toBeFocused();
  await expect(indicatorOption).toHaveAttribute("role", "menuitemradio");
  await expect(indicatorOption).toHaveAttribute("aria-checked", "false");
  // At this size More views shows every entry without scrolling.
  await expectMenuTakesItsRoom(page, menu, await moreViewsRoom(page));
  await page.keyboard.press("Escape");
  await expect(menu).toHaveCount(0);
  await expect(trigger).toBeFocused();

  // In a window too short for its items the Sort menu keeps its place under
  // its control, takes the room down to the window's edge, marks the edge
  // that cuts its items and reaches the last one by keyboard (Design §12.6).
  const shortWindow = { width: 1024, height: 420 };
  await withPresentation(page, { viewport: shortWindow }, async () => {
    const sort = page.getByTestId(
      workbookSortMenuTriggerTestId(timelineViewSchemaId),
    );
    await sort.focus();
    await page.keyboard.press("Enter");
    const sortMenu = page.getByTestId(
      workbookSortMenuTestId(timelineViewSchemaId),
    );
    await expect(sortMenu).toBeVisible();
    await expectMenuTakesItsRoom(
      page,
      sortMenu,
      {
        top: await sort.evaluate(
          (control) => control.getBoundingClientRect().bottom,
        ),
        bottom: shortWindow.height,
      },
      { hasToScroll: true },
    );
    await page.keyboard.press("Escape");
    await expect(sortMenu).toHaveCount(0);
    await expect(sort).toBeFocused();
  });

  await expect(
    page.getByTestId(savedViewSelectorTestId(timelineViewSchemaId)),
  ).toBeVisible();
  await openFilterPopover(page, timelineViewSchemaId);
  await expectAndRecordContrast(
    page,
    [gridFilterApplyTestId(timelineViewSchemaId)],
    "filter-popover",
  );
  await expect(
    page.getByTestId(gridFilterFieldTestId(timelineViewSchemaId)),
  ).toBeVisible();
  await expect(
    page.getByTestId(gridFilterApplyTestId(timelineViewSchemaId)),
  ).toBeVisible();
  await expect(
    page.getByTestId(gridGroupingSelectTestId(timelineViewSchemaId)),
  ).toBeVisible();
  await page
    .getByTestId(workbookFilterPopoverTestId(timelineViewSchemaId))
    .getByRole("button", { name: "Cancel" })
    .click();
  await expect(
    page.getByTestId(gridFilterFieldTestId(timelineViewSchemaId)),
  ).toHaveCount(0);

  const summaryCell = await mountedGridCell(
    page,
    timelineViewSchemaId,
    timelineRow.record_id,
    "timeline.activity_synopsis_text",
  );
  await expect(summaryCell).toBeVisible();
  await expectVisibleSemanticGridCellFocus(summaryCell);
  await openTimelineInspector(page, timelineRow.record_id);

  const inspector = page.getByTestId(timelineInspectorTestId());
  await expect(inspector).toBeVisible();
  await expect(inspector).toHaveAttribute("aria-label", "Timeline inspector");
  await expect(
    inspector.locator(
      '[data-inspector-saved-field="timeline.raw_activity_text"]',
    ),
  ).toBeVisible();

  const saveState = page.getByTestId(saveStateTestId());
  await expectWorkbookSavePresentation(page);
  await expect(saveState).toHaveText("Saved");

  await expectAllInteractiveControlsNamed(page);
  await expectInitialTabRoundTrip(page);
  await expectAndRecordContrast(page, [
    workbookShellSlotTestId("top-bar"),
    workbookShellSlotTestId("status-strip"),
    systemViewSwitcherTriggerTestId(),
    savedViewSelectorTestId(timelineViewSchemaId),
    rowCellTestId(timelineRow.record_id, "timeline.activity_synopsis_text"),
    saveStateTestId(),
  ]);
});

test("a11y.workbook query controls preserve keyboard refresh at narrow width and 200 percent enlargement", async ({
  page,
  testActor,
}) => {
  const view = notesViewSchemaId;
  const incident = await createIncident(
    page,
    uniqueIncidentKey("WQC-PRESENTATION"),
    "Query control layout",
  );
  await seed(page, incident, view, 101, testActor.user_id);
  const reads = await observeQuery(page, incident, view);
  await page.goto(`/?incident_id=${incident}&view_schema_id=${view}`);
  const controls = page.getByRole("group", { name: "Workbook browsing" });
  await expectBrowsingStatus(controls, { rows: 100, continuation: "more" });
  // In a short window More views takes the room above the status strip,
  // marks the edge that cuts its entries and reaches the last one by keyboard.
  await withPresentation(
    page,
    { viewport: { width: 1024, height: 640 } },
    async () => {
      const moreViews = page.getByTestId(systemViewSwitcherTriggerTestId());
      await moreViews.focus();
      await page.keyboard.press("Enter");
      const menu = page.getByTestId(systemViewSwitcherMenuTestId());
      await expect(menu).toBeVisible();
      await expectMenuTakesItsRoom(page, menu, await moreViewsRoom(page));
      await page.keyboard.press("Escape");
      await expect(menu).toHaveCount(0);
      await expect(moreViews).toBeFocused();
    },
  );
  for (const profile of [
    { viewport: { width: 360, height: 720 } },
    { viewport: { width: 720, height: 1280 }, zoom: "200%" },
  ]) {
    await withPresentation(page, profile, async () => {
      const refresh = controls.getByRole("button", {
        name: "Refresh",
        exact: true,
      });
      await refresh.scrollIntoViewIfNeeded();
      await refresh.focus();
      await refresh.press("Enter");
      await expectBrowsingStatus(controls, { rows: 100, continuation: "more" });
      expect(reads.at(-1)?.request.cursor_token).toBeUndefined();
      await expect(refresh).toBeFocused();
      const rect = await controls.boundingBox();
      if (!rect) throw new Error("Browsing controls are missing");
      expect(rect.x).toBeGreaterThanOrEqual(0);
      expect(rect.x + rect.width).toBeLessThanOrEqual(profile.viewport.width);
    });
  }
});

/** The room of More views: from the top bar down to the menu's trigger. */
async function moreViewsRoom(page: Page) {
  return {
    top: await page
      .getByTestId(workbookShellSlotTestId("top-bar"))
      .evaluate((bar) => bar.getBoundingClientRect().bottom),
    bottom: await page
      .getByTestId(systemViewSwitcherTriggerTestId())
      .evaluate((control) => control.getBoundingClientRect().top),
  };
}

async function requiredBox(locator: Locator, label: string) {
  const box = await locator.boundingBox();
  if (box === null) throw new Error(`Expected ${label} to be rendered`);
  return box;
}
