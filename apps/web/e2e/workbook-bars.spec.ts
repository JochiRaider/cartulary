import {
  cartularyDesignTokenVars,
  gridFilterApplyTestId,
  gridFilterFieldTestId,
  gridFilterValueTestId,
  gridShellTestId,
  savedViewActionMenuTestId,
  savedViewActionMenuTriggerTestId,
  savedViewModifiedTestId,
  savedViewSelectorTestId,
  systemViewSwitcherMenuTestId,
  systemViewSwitcherTriggerTestId,
  workbookColumnsMenuTestId,
  workbookColumnsMenuTriggerTestId,
  workbookFilterOperatorTestId,
  workbookFilterPopoverTestId,
  workbookFilterPopoverTriggerTestId,
  workbookPresenceSummaryTestId,
  workbookSortMenuTestId,
  workbookSortMenuTriggerTestId,
} from "@cartulary/ui-contracts";
import {
  decisionsViewSchemaId,
  hostsViewSchemaId,
  identitiesViewSchemaId,
  indicatorsViewSchemaId,
  notesViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Locator, Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { createIncident } from "./support/incidents/fixtures";
import { uniqueIncidentKey } from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { tokenColour } from "./support/workbook/presentationGeometry";
import { recoveryEntry } from "./support/workbook/recovery";
import {
  createSavedView,
  selectSavedView,
} from "./support/workbook/savedViews";

// One run reports every surface and width instead of stopping at the first.
const softly = expect.configure({ soft: true });

// Design §8.3: the leading group, one flexible gap, the trailing group.
const leadingOrder = [
  "return",
  "saved_view",
  "more_actions",
  "sort",
  "filter",
  "group",
  "columns",
];
const trailingOrder = [
  "clear_contents",
  "find",
  "inspect_value",
  "inspector_open",
  "add_row",
];
const visibleLabel: Record<string, string> = {
  return: "Return",
  saved_view: "Base surface",
  sort: "Sort",
  filter: "Filter",
  group: "Group",
  columns: "Columns",
  clear_contents: "Clear",
  find: "Find",
  inspect_value: "Inspect value",
  inspector_open: "Inspect",
  add_row: "Add row",
};
const surfaces = [
  { name: "Timeline", view: timelineViewSchemaId, absent: [] as string[] },
  { name: "Hosts", view: hostsViewSchemaId, absent: ["clear_contents"] },
  {
    name: "Identities",
    view: identitiesViewSchemaId,
    absent: ["clear_contents"],
  },
  {
    name: "Notes",
    view: notesViewSchemaId,
    absent: ["clear_contents", "find"],
  },
];

const viewBar = (page: Page) =>
  page.getByRole("region", { name: "Workbook query and action controls" });

type BarCommand = {
  readonly group: string | null;
  readonly icon: string;
  readonly label: string;
  readonly left: number;
  readonly right: number;
};

/** The bar's rendered commands, each named by its icon, in inline order. */
async function viewBarCommands(page: Page): Promise<BarCommand[]> {
  return viewBar(page).evaluate((bar) =>
    [...bar.querySelectorAll("[data-icon]")]
      .filter((icon) => icon.getClientRects().length > 0)
      .map((icon) => {
        const control = icon.closest<HTMLElement>("button, label");
        const box = (control ?? icon).getBoundingClientRect();
        return {
          group:
            icon
              .closest("[data-view-bar-group]")
              ?.getAttribute("data-view-bar-group") ?? null,
          icon: icon.getAttribute("data-icon") ?? "",
          label: control?.innerText.trim() ?? "",
          left: box.left,
          right: box.right,
        };
      })
      .sort((first, second) => first.left - second.left),
  );
}

async function openSurface(page: Page, incident: string, view: string) {
  await page.goto(`/?incident_id=${incident}&view_schema_id=${view}`);
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
  await expect(page.getByTestId(savedViewSelectorTestId(view))).toBeVisible();
}

const viewAllocation = (page: Page) =>
  viewBar(page).locator('[data-view-bar-allocation="saved_view"]');

/** The inline size a layout token names, in CSS px. */
async function layoutTokenPx(page: Page, token: string): Promise<number> {
  return viewBar(page).evaluate((bar, name) => {
    const value = getComputedStyle(bar).getPropertyValue(name).trim();
    const rootFontSize = Number.parseFloat(
      getComputedStyle(document.documentElement).fontSize,
    );
    return value.endsWith("rem")
      ? Number.parseFloat(value) * rootFontSize
      : Number.parseFloat(value);
  }, token);
}

/**
 * Where the two groups end and begin. The leading group never reaches the
 * trailing one: the flexible gap between them is the only part that yields.
 */
async function groupEdges(page: Page) {
  return viewBar(page).evaluate((bar) => {
    const edges = (group: string) =>
      [
        ...bar.querySelectorAll<HTMLElement>(
          `[data-view-bar-group="${group}"] :is(button, select, summary)`,
        ),
      ]
        .filter((control) => control.getClientRects().length > 0)
        .map((control) => control.getBoundingClientRect());
    const leading = edges("leading");
    const trailing = edges("trailing");
    return {
      barRight: bar.getBoundingClientRect().right,
      leadingRight: Math.max(...leading.map((box) => box.right)),
      trailingLeft: Math.min(...trailing.map((box) => box.left)),
      trailingRight: Math.max(...trailing.map((box) => box.right)),
    };
  });
}

async function expectGroupsFit(page: Page, context: string) {
  const fit = await groupEdges(page);
  softly(
    fit.trailingLeft - fit.leadingRight,
    `${context}: the leading group ends at ${fit.leadingRight} and the trailing group begins at ${fit.trailingLeft}`,
  ).toBeGreaterThanOrEqual(0);
  softly(
    fit.trailingRight,
    `${context}: the trailing group stays in the bar`,
  ).toBeLessThanOrEqual(fit.barRight);
}

// Design §7.1: the surface/view group's one size, in every band.
const viewGroupSizeToken = "--ct-layout-viewBarSavedViewInlineSize";

// WCAG 1.4.12 text spacing, as the accessibility rows apply it.
const textSpacing = `
  * {
    line-height: 1.5 !important;
    letter-spacing: 0.12em !important;
    word-spacing: 0.16em !important;
  }
`;

/**
 * Every control of the bar ends before the next begins, inside the bar.
 * `parts` adds elements that are not controls but take room of their own.
 */
async function expectControlsApart(
  page: Page,
  context: string,
  parts: readonly string[] = [],
) {
  const report = await viewBar(page).evaluate(
    (bar, selector) => {
      const visible = [...bar.querySelectorAll<HTMLElement>(selector)].filter(
        (control) =>
          control.getClientRects().length > 0 &&
          // A closed disclosure keeps boxes for the content it does not show.
          (control.localName === "summary" ||
            control.closest("details:not([open])") === null),
      );
      // A control inside another, such as the button of a summary, is one box.
      const boxes = visible
        .filter(
          (control) =>
            !visible.some(
              (other) => other !== control && other.contains(control),
            ),
        )
        .map((control) => {
          const box = control.getBoundingClientRect();
          return {
            name:
              control.getAttribute("aria-label") ??
              control.textContent?.trim() ??
              control.tagName,
            left: box.left,
            right: box.right,
          };
        })
        .sort((a, b) => a.left - b.left);
      return { barRight: bar.getBoundingClientRect().right, boxes };
    },
    ["button", "select", "summary", ...parts].join(", "),
  );
  for (const [index, box] of report.boxes.entries()) {
    const next = report.boxes[index + 1];
    if (next === undefined) continue;
    softly(
      next.left - box.right,
      `${context}: "${box.name}" ends at ${box.right} and "${next.name}" begins at ${next.left}`,
    ).toBeGreaterThanOrEqual(-0.5);
  }
  softly(
    report.boxes.at(-1)?.right ?? 0,
    `${context}: the last control stays in the bar`,
  ).toBeLessThanOrEqual(report.barRight + 0.5);
}

/**
 * The room the view's name has in its trigger, the room it needs, and the
 * width of four characters of its own font, which is the least it keeps.
 */
async function nameRoom(page: Page, view: string) {
  return page.getByTestId(savedViewSelectorTestId(view)).evaluate((trigger) => {
    const name = [...trigger.querySelectorAll("span")].find(
      (part) => getComputedStyle(part).textOverflow === "ellipsis",
    );
    if (!name) throw new Error("The saved-view trigger has no name part");
    const ruler = document.createElement("canvas").getContext("2d");
    if (!ruler) throw new Error("No canvas to measure the name's font");
    const style = getComputedStyle(name);
    ruler.font = `${style.fontWeight} ${style.fontSize} ${style.fontFamily}`;
    return {
      room: name.clientWidth,
      needed: name.scrollWidth,
      fourCharacters: 4 * ruler.measureText("0").width,
    };
  });
}

/** The name keeps room for four characters whatever else the group shows. */
async function expectNameKeepsRoom(page: Page, context: string) {
  const name = await nameRoom(page, timelineViewSchemaId);
  softly(
    name.room,
    `${context}: the name has ${name.room} px and four characters take ${name.fourCharacters}`,
  ).toBeGreaterThanOrEqual(Math.floor(name.fourCharacters));
}

async function expectDefaultLabelWhole(page: Page, context: string) {
  const name = await nameRoom(page, timelineViewSchemaId);
  softly(
    name.needed,
    `${context}: "Base surface" needs ${name.needed} px and has ${name.room}`,
  ).toBeLessThanOrEqual(name.room);
}

async function inlineSize(locator: Locator): Promise<number> {
  return locator.evaluate((element) => element.getBoundingClientRect().width);
}

test("The View bar holds every command in the Design order with its own icon and label on Timeline, Hosts, Identities and Notes", async ({
  page,
}) => {
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const incident = await createIncident(
    page,
    uniqueIncidentKey("VIEWBARORDER"),
    "browser.view-bar command order",
  );
  for (const surface of surfaces) {
    await openSurface(page, incident, surface.view);
    const commands = await viewBarCommands(page);
    const present = (order: readonly string[]) =>
      order.filter((icon) => !surface.absent.includes(icon));
    softly(
      commands.map((command) => command.icon),
      `${surface.name}: order`,
    ).toEqual([...present(leadingOrder), ...present(trailingOrder)]);
    softly(
      commands
        .filter((command) => command.group === "leading")
        .map((command) => command.icon),
      `${surface.name}: leading group`,
    ).toEqual(present(leadingOrder));
    softly(
      commands
        .filter((command) => command.group === "trailing")
        .map((command) => command.icon),
      `${surface.name}: trailing group`,
    ).toEqual(present(trailingOrder));
    for (const command of commands) {
      const label = visibleLabel[command.icon];
      if (label === undefined) continue;
      softly(command.label, `${surface.name}: ${command.icon} label`).toContain(
        label,
      );
    }
  }
});

test("Controls that surfaces share keep their View-bar positions, and the view group takes its band allocation whatever the view is named", async ({
  page,
}) => {
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const incident = await createIncident(
    page,
    uniqueIncidentKey("VIEWBARPOSITION"),
    "browser.view-bar shared positions",
  );
  const longName =
    "Lateral movement review of the archive hosts for the weekly incident call";
  const savedView = await createSavedView(page, incident, {
    display_name: longName,
    view_schema_id: timelineViewSchemaId,
  });
  const offsets = async () =>
    new Map(
      (await viewBarCommands(page)).map((command) => [
        command.icon,
        command.left,
      ]),
    );
  const expectSamePositions = (
    actual: Map<string, number>,
    expected: Map<string, number>,
    context: string,
  ) => {
    for (const [icon, left] of expected) {
      const other = actual.get(icon);
      if (other === undefined) continue;
      softly(
        Math.abs(other - left),
        `${context}: ${icon} at ${other}, expected ${left}`,
      ).toBeLessThanOrEqual(1);
    }
  };
  for (const viewport of [
    { width: 1440, height: 900 },
    { width: 1280, height: 720 },
  ]) {
    const width = `${viewport.width} px`;
    await viewportSettlesAt(page, viewport);
    const token = await test.step(`${width}: Timeline and Hosts`, async () => {
      await openSurface(page, incident, timelineViewSchemaId);
      const allocation = await layoutTokenPx(page, viewGroupSizeToken);
      softly(
        await inlineSize(viewAllocation(page)),
        `${width}: Timeline view group`,
      ).toBeCloseTo(allocation, 1);
      return allocation;
    });
    const timeline = await offsets();
    await expectGroupsFit(page, `${width}: Timeline`);
    await expectControlsApart(page, `${width}: Timeline`);
    await expectDefaultLabelWhole(page, width);

    // Text spacing widens every label. At the band's least width the bar
    // has little to spare, and still no control may lie over another.
    const spacing = await page.addStyleTag({ content: textSpacing });
    await expectControlsApart(page, `${width}: text spacing`);
    await expectGroupsFit(page, `${width}: text spacing`);
    await spacing.evaluate((style) => style.parentNode?.removeChild(style));
    softly([...timeline.keys()], `${width}: Timeline commands`).toEqual([
      ...leadingOrder,
      ...trailingOrder,
    ]);
    await openSurface(page, incident, hostsViewSchemaId);
    softly(
      await inlineSize(viewAllocation(page)),
      `${width}: Hosts view group`,
    ).toBeCloseTo(token, 1);
    expectSamePositions(await offsets(), timeline, `${width}: Hosts`);
    await expectGroupsFit(page, `${width}: Hosts`);
    // Decisions has only short Group options, which must not narrow the
    // picker and pull the controls after it.
    await openSurface(page, incident, decisionsViewSchemaId);
    expectSamePositions(await offsets(), timeline, `${width}: Decisions`);
    await expectGroupsFit(page, `${width}: Decisions`);

    // A long view name truncates inside the allocation and moves nothing.
    await openSurface(page, incident, timelineViewSchemaId);
    await selectSavedView(page, timelineViewSchemaId, savedView.saved_view_id);
    const selector = page.getByTestId(
      savedViewSelectorTestId(timelineViewSchemaId),
    );
    await expect(selector).toContainText("Lateral movement");
    softly(
      await inlineSize(viewAllocation(page)),
      `${width}: named view group`,
    ).toBeCloseTo(token, 1);
    expectSamePositions(await offsets(), timeline, `${width}: named view`);
    await expectGroupsFit(page, `${width}: named view`);
    softly(await selector.getAttribute("title"), `${width}: tooltip`).toBe(
      longName,
    );
    softly(
      await selector.evaluate((trigger) =>
        [...trigger.querySelectorAll("span")].some(
          (part) => part.scrollWidth > part.clientWidth,
        ),
      ),
      `${width}: the name truncates`,
    ).toBe(true);

    // A modified view adds its mark to the group. The name gives way to it
    // inside the group, so nothing moves, and nothing lies over anything
    // else even with text spacing at the band's least width.
    const picker = viewBar(page).getByRole("combobox", { name: "Group rows" });
    const modifiedMark = page.getByTestId(
      savedViewModifiedTestId(timelineViewSchemaId),
    );
    const groupParts = [
      `[data-testid="${savedViewModifiedTestId(timelineViewSchemaId)}"]`,
    ];
    await picker.selectOption({ index: 1 });
    await expect(modifiedMark).toBeVisible();
    softly(
      await inlineSize(viewAllocation(page)),
      `${width}: modified view group`,
    ).toBeCloseTo(token, 1);
    await expectGroupsFit(page, `${width}: modified view`);
    await expectControlsApart(page, `${width}: modified view`, groupParts);
    await expectNameKeepsRoom(page, `${width}: modified view`);
    const modifiedSpacing = await page.addStyleTag({ content: textSpacing });
    await expectControlsApart(
      page,
      `${width}: modified view, text spacing`,
      groupParts,
    );
    await expectGroupsFit(page, `${width}: modified view, text spacing`);
    await expectNameKeepsRoom(page, `${width}: modified view, text spacing`);
    await modifiedSpacing.evaluate((style) =>
      style.parentNode?.removeChild(style),
    );
    await picker.selectOption("");
    await expect(modifiedMark).toHaveCount(0);
    await selectSavedView(page, timelineViewSchemaId, "");

    // A state label that widens a leading control narrows the Group picker
    // and nothing else, so the leading group still ends before the trailing.
    const rested = await inlineSize(picker);
    await viewBar(page).evaluate((bar, extra) => {
      const mark = document.createElement("span");
      mark.setAttribute("data-bars-pressure", "");
      mark.style.cssText = `flex: 0 0 auto; inline-size: ${extra}px`;
      bar.querySelector('[data-icon="filter"]')?.parentElement?.append(mark);
    }, 60);
    await expectGroupsFit(page, `${width}: a wider Filters control`);
    if (viewport.width === 1280)
      softly(
        await inlineSize(picker),
        "1280 px: the Group picker yields",
      ).toBeLessThan(rested);
    await viewBar(page).evaluate((bar) =>
      bar.querySelector("[data-bars-pressure]")?.remove(),
    );
    softly(
      await inlineSize(picker),
      `${width}: the Group picker returns to its size`,
    ).toBeCloseTo(rested, 1);
  }

  // The narrow and compact bands: the same size as the base band, the
  // default label whole, and nothing over anything else, with the base
  // surface, with a long name and under text spacing.
  for (const band of [
    { viewport: { width: 1024, height: 720 }, mode: "narrow_desktop" },
    { viewport: { width: 768, height: 640 }, mode: "compact_desktop" },
  ]) {
    const width = `${band.viewport.width} px`;
    await selectSavedView(page, timelineViewSchemaId, "");
    await viewportSettlesAt(page, band.viewport);
    await expect(viewBar(page)).toHaveAttribute("data-chrome-mode", band.mode);
    await expectDefaultLabelWhole(page, width);
    await selectSavedView(page, timelineViewSchemaId, savedView.saved_view_id);
    softly(
      await inlineSize(viewAllocation(page)),
      `${width}: view group`,
    ).toBeCloseTo(await layoutTokenPx(page, viewGroupSizeToken), 1);
    await expectGroupsFit(page, width);
    await expectControlsApart(page, width);
    const spacing = await page.addStyleTag({ content: textSpacing });
    await expectControlsApart(page, `${width}: text spacing`);
    await expectGroupsFit(page, `${width}: text spacing`);
    await spacing.evaluate((style) => style.parentNode?.removeChild(style));
  }
});

test("The incident bar shows lifecycle and presence as metadata and Work, Recovery and Commands in one quiet tone", async ({
  page,
}) => {
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const incident = await createIncident(
    page,
    uniqueIncidentKey("INCIDENTBARTONE"),
    "browser.incident-bar tones",
  );
  await openSurface(page, incident, timelineViewSchemaId);
  const paint = (locator: Locator) =>
    locator.evaluate((element) => {
      const style = getComputedStyle(element);
      return {
        backgroundColor: style.backgroundColor,
        borderTopWidth: style.borderTopWidth,
        color: style.color,
        fontFamily: style.fontFamily,
        fontSize: style.fontSize,
        fontWeight: style.fontWeight,
      };
    });
  // Commands is disabled until the surface is readable; compare it enabled.
  await expect(
    page.getByRole("button", { name: "Commands", exact: true }),
  ).toBeEnabled();
  // A command fades into its colours after a change of state, so each is
  // awaited in the quiet tone before its paint is read.
  const settledPaint = async (command: Locator, name: string) => {
    await softly(command, `${name}: ink`).toHaveCSS(
      "color",
      tokenColour("--ct-component-button-quiet-textColor"),
    );
    await softly(command, `${name}: no fill`).toHaveCSS(
      "background-color",
      tokenColour("--ct-component-button-quiet-backgroundColor"),
    );
    return paint(command);
  };
  const work = await settledPaint(
    page.getByRole("button", { name: "Work", exact: true }),
    "Work",
  );
  softly(
    await settledPaint(recoveryEntry(page), "Recovery at zero"),
    "Recovery at zero",
  ).toEqual(work);
  softly(
    await settledPaint(
      page.getByRole("button", { name: "Commands", exact: true }),
      "Commands",
    ),
    "Commands",
  ).toEqual(work);
  // The count takes emphasis only above zero.
  softly(
    await recoveryEntry(page).evaluate((entry) => {
      const count = [...entry.querySelectorAll("span")].at(-1);
      return count
        ? getComputedStyle(count).fontWeight ===
            getComputedStyle(entry).fontWeight &&
            getComputedStyle(count).color === getComputedStyle(entry).color
        : false;
    }),
    "Recovery count at zero",
  ).toBe(true);

  const metadata = await viewBar(page).evaluate((bar) => {
    const style = getComputedStyle(bar);
    const token = (name: string) =>
      style.getPropertyValue(`--ct-typography-metadata-${name}`).trim();
    return { fontSize: token("fontSize"), fontWeight: token("fontWeight") };
  });
  for (const [name, information] of [
    [
      "lifecycle",
      page.getByRole("status", { name: "Incident lifecycle", exact: true }),
    ],
    ["presence", page.getByTestId(workbookPresenceSummaryTestId())],
  ] as const) {
    const shown = await paint(information);
    softly(shown.fontSize, `${name}: size`).toBe(metadata.fontSize);
    softly(shown.fontWeight, `${name}: weight`).toBe(metadata.fontWeight);
    softly(shown.borderTopWidth, `${name}: no border`).toBe("0px");
    softly(shown.backgroundColor, `${name}: no fill`).toBe("rgba(0, 0, 0, 0)");
  }
});

test("The browsing strip centres its controls in its band on every surface and after the window changes size", async ({
  page,
}) => {
  await viewportSettlesAt(page, { width: 1280, height: 720 });
  const incident = await createIncident(
    page,
    uniqueIncidentKey("BROWSINGSTRIP"),
    "browser.browsing-strip position",
  );
  const strip = page.getByRole("group", {
    name: "Workbook browsing",
    exact: true,
  });
  const measure = () =>
    strip.evaluate((group) => {
      const refresh = [...group.querySelectorAll("button")].find(
        (button) => button.textContent?.trim() === "Refresh",
      );
      // The band is the box that holds the controls and draws the strip.
      const band = refresh?.parentElement ?? group;
      const style = getComputedStyle(band);
      const bounds = band.getBoundingClientRect();
      const borderTop = Number.parseFloat(style.borderTopWidth);
      const centre = (element: Element) => {
        const box = element.getBoundingClientRect();
        return box.top + box.height / 2;
      };
      const status = band.querySelector('[role="status"]');
      return {
        band: bounds.height,
        bandCentre: bounds.top + borderTop + (bounds.height - borderTop) / 2,
        refreshCentre: refresh ? centre(refresh) : Number.NaN,
        statusCentre: status ? centre(status) : Number.NaN,
        token: Number.parseFloat(
          style.getPropertyValue("--ct-layout-queryFooterHeight"),
        ),
      };
    });
  const expectCentred = async (context: string) => {
    await expect(strip.getByRole("button", { name: "Refresh" })).toBeVisible();
    const shown = await measure();
    softly(shown.band, `${context}: band height`).toBeCloseTo(shown.token, 1);
    softly(
      Math.abs(shown.refreshCentre - shown.bandCentre),
      `${context}: Refresh centre ${shown.refreshCentre} in band centre ${shown.bandCentre}`,
    ).toBeLessThanOrEqual(0.5);
    softly(
      Math.abs(shown.statusCentre - shown.bandCentre),
      `${context}: status centre ${shown.statusCentre} in band centre ${shown.bandCentre}`,
    ).toBeLessThanOrEqual(0.5);
  };
  for (const surface of surfaces) {
    await openSurface(page, incident, surface.view);
    await expectCentred(`${surface.name} at 1280`);
    await viewportSettlesAt(page, { width: 1024, height: 640 });
    await expectCentred(`${surface.name} at 1024`);
    await viewportSettlesAt(page, { width: 1280, height: 720 });
    await expectCentred(`${surface.name} back at 1280`);
  }
});

test("Every overlay of the View bar stays within the width its token names at 1440 and 768 pixels", async ({
  page,
}) => {
  const view = timelineViewSchemaId;
  const incident = await createIncident(
    page,
    uniqueIncidentKey("BAR-OVERLAYS"),
    "View bar overlay widths",
  );
  const dialog = (name: string | RegExp) => page.getByRole("dialog", { name });
  const overlays: readonly {
    readonly name: string;
    readonly trigger: Locator;
    readonly panel: Locator;
    /** The group whose control folds this one away in the compact band. */
    readonly fold?: "Query" | "View options";
  }[] = [
    {
      name: "saved views",
      trigger: page.getByTestId(savedViewSelectorTestId(view)),
      panel: dialog("Saved views"),
    },
    {
      name: "saved-view actions",
      trigger: page.getByTestId(savedViewActionMenuTriggerTestId(view)),
      panel: page.getByTestId(savedViewActionMenuTestId(view)),
    },
    {
      name: "sort",
      trigger: page.getByTestId(workbookSortMenuTriggerTestId(view)),
      panel: page.getByTestId(workbookSortMenuTestId(view)),
      fold: "Query",
    },
    {
      name: "filters",
      trigger: page.getByTestId(workbookFilterPopoverTriggerTestId(view)),
      panel: page.getByTestId(workbookFilterPopoverTestId(view)),
      fold: "Query",
    },
    {
      name: "columns",
      trigger: page.getByTestId(workbookColumnsMenuTriggerTestId(view)),
      panel: page.getByTestId(workbookColumnsMenuTestId(view)),
      fold: "View options",
    },
    {
      name: "navigation details",
      trigger: page.getByRole("button", { name: "Navigation", exact: true }),
      panel: dialog("Navigation details"),
    },
  ];
  const compact = 768;
  for (const width of [1440, compact]) {
    await viewportSettlesAt(page, { width, height: 900 });
    await openSurface(page, incident, view);
    const most = await layoutTokenPx(
      page,
      "--ct-layout-viewBarOverlayMaxInlineSize",
    );
    for (const { name, trigger, panel, fold } of overlays) {
      if (width === compact && fold !== undefined) {
        // Each starts with its group folded, whatever the last one left open.
        await openSurface(page, incident, view);
        const folded = viewBar(page).getByRole("button", {
          name: `${fold} controls`,
          exact: true,
        });
        await folded.click();
        await expect(trigger, `${name} at ${width}`).toBeVisible();
        const size = await folded.evaluate(
          (control) =>
            control.nextElementSibling?.getBoundingClientRect().width ?? 0,
        );
        softly(size, `${fold} controls at ${width}`).toBeGreaterThan(0);
        softly(size, `${fold} controls at ${width}`).toBeLessThanOrEqual(
          most + 0.01,
        );
      }
      await trigger.click();
      await expect(panel, `${name} at ${width}`).toBeVisible();
      const size = await panel.evaluate(
        (element) => element.getBoundingClientRect().width,
      );
      softly(size, `${name} at ${width}`).toBeLessThanOrEqual(most + 0.01);
      await page.keyboard.press("Escape");
      await expect(panel, `${name} closes at ${width}`).toHaveCount(0);
    }
  }
});

test("Every group in More views, Sort and Filters is named by its visible name in one type", async ({
  page,
}) => {
  const view = indicatorsViewSchemaId;
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const incident = await createIncident(
    page,
    uniqueIncidentKey("GROUP-NAMES"),
    "Group names in menus",
  );
  await openSurface(page, incident, view);
  const role = (part: "fontFamily" | "fontSize" | "fontWeight") =>
    cartularyDesignTokenVars[`--ct-typography-compact-metadata-${part}`];
  const expectGroups = async (panel: Locator, names: readonly string[]) => {
    for (const name of names) {
      const group = panel.getByRole("group", { name, exact: true });
      await expect(group, name).toBeVisible();
      const label = group.getByText(name, { exact: true }).first();
      await expect(label, name).toBeVisible();
      softly(
        await label.evaluate((element) => {
          const style = getComputedStyle(element);
          return {
            family: style.fontFamily.replaceAll('"', ""),
            size: style.fontSize,
            weight: style.fontWeight,
            colour: style.color,
            case: style.textTransform,
          };
        }),
        name,
      ).toEqual({
        family: role("fontFamily"),
        size: role("fontSize"),
        weight: role("fontWeight"),
        colour: tokenColour("--ct-colors-ink-muted"),
        case: "none",
      });
    }
    // No group stands beside them without a name of its own.
    softly(await panel.getByRole("group").count()).toBe(names.length);
  };

  await page.getByTestId(systemViewSwitcherTriggerTestId()).click();
  await expectGroups(page.getByTestId(systemViewSwitcherMenuTestId()), [
    "Investigation",
    "Coordination",
    "Additional analysis",
    "Extensions",
  ]);
  await page.keyboard.press("Escape");

  await page.getByTestId(workbookSortMenuTriggerTestId(view)).click();
  await expectGroups(page.getByTestId(workbookSortMenuTestId(view)), [
    "Applied sorts",
    "Add sort",
  ]);
  await page.keyboard.press("Escape");

  const filters = page.getByTestId(workbookFilterPopoverTriggerTestId(view));
  const panel = page.getByTestId(workbookFilterPopoverTestId(view));
  await filters.click();
  await page
    .getByTestId(gridFilterFieldTestId(view))
    .selectOption("indicator.indicator_type");
  await page.getByTestId(workbookFilterOperatorTestId(view)).selectOption("eq");
  await page.getByTestId(gridFilterValueTestId(view)).selectOption("ipv4_addr");
  await page.getByTestId(gridFilterApplyTestId(view)).click();
  await expect(panel).toHaveCount(0);
  await filters.click();
  await expectGroups(panel, ["Applied filters"]);
});
