import {
  cartularyDesignTokenVars,
  dataTestIdSelector,
  gridGroupingSelectTestId,
  networkAnalysisTestId,
  savedViewActionMenuTriggerTestId,
  savedViewSelectorTestId,
  workbookActiveSurfaceFocusTargetTestId,
  workbookAddRowButtonTestId,
  workbookConflictControlTestId,
  workbookFilterPopoverTriggerTestId,
  workbookInspectorToggleTestId,
  workbookShellSlotTestId,
  workbookSortMenuTriggerTestId,
  workbookViewBarQueryControlsTestId,
} from "@cartulary/ui-contracts";
import { timelineViewSchemaId } from "@cartulary/view-contracts";
import type { Locator, Page } from "@playwright/test";
import { expect } from "@playwright/test";
import { expectQuerySummaryGeometry } from "./querySummary";

export async function expectTextSpacingViewBarResilience(
  page: Page,
  options: {
    readonly capacity: number;
    readonly height: number;
    readonly hiddenCount: number;
    readonly width: number;
  },
) {
  await page.setViewportSize({ height: options.height, width: options.width });
  const queryControls = page.getByTestId(
    workbookViewBarQueryControlsTestId(timelineViewSchemaId),
  );
  await expect(queryControls).toHaveAttribute(
    "data-query-chip-capacity",
    String(options.capacity),
  );
  await expect(queryControls).toHaveAttribute(
    "data-hidden-query-chip-count",
    String(options.hiddenCount),
  );
  await expectQuerySummaryGeometry(page, options.capacity);
  const geometry = await page.evaluate(
    ({
      actionMenuSelector,
      addRowSelector,
      filterSelector,
      groupingSelector,
      inspectorSelector,
      queryControlsSelector,
      savedViewSelector,
      sortSelector,
    }) => {
      const select = (selector: string) =>
        document.querySelector<HTMLElement>(selector);
      const requireElement = (element: HTMLElement | null, label: string) => {
        if (element === null) throw new Error(`Expected ${label} to exist`);
        return element;
      };
      const controls = requireElement(
        select(queryControlsSelector),
        "query controls",
      );
      const viewBar = requireElement(
        controls.closest<HTMLElement>(
          'section[aria-label="Workbook query and action controls"]',
        ),
        "workbook view bar",
      );
      const columns = requireElement(
        Array.from(controls.querySelectorAll<HTMLButtonElement>("button")).find(
          (button) => button.textContent?.trim() === "Columns",
        ) ?? null,
        "Columns button",
      );
      const mode = viewBar.dataset.chromeMode;
      const queryInMenu =
        mode === "compact_desktop" || mode === "below_supported_minimum";
      const orderedControls: ReadonlyArray<readonly [string, HTMLElement]> = [
        ["saved-view", requireElement(select(savedViewSelector), "saved view")],
        [
          "saved-view-actions",
          requireElement(select(actionMenuSelector), "saved view actions"),
        ],
        ...(queryInMenu
          ? [
              [
                "query-menu",
                requireElement(
                  viewBar.querySelector<HTMLButtonElement>(
                    'button[aria-label="Query controls"]',
                  ),
                  "Query menu",
                ),
              ] as const,
            ]
          : ([
              ["sort", requireElement(select(sortSelector), "Sort button")],
              [
                "filters",
                requireElement(select(filterSelector), "Filters button"),
              ],
              [
                "group",
                requireElement(select(groupingSelector), "Group select"),
              ],
            ] as const)),
        mode === "base"
          ? ["columns", columns]
          : [
              "view-options",
              requireElement(
                viewBar.querySelector<HTMLButtonElement>(
                  'button[aria-label="View options controls"]',
                ),
                "View options menu",
              ),
            ],
        ...Array.from(
          viewBar.querySelectorAll<HTMLButtonElement>("button"),
        ).flatMap((button) => {
          const label = button.getAttribute("aria-label");
          return label === "Find in loaded rows" || label === "Clear contents"
            ? [[label, button] as const]
            : [];
        }),
        [
          "inspector",
          requireElement(select(inspectorSelector), "Inspector button"),
        ],
        ["add-row", requireElement(select(addRowSelector), "Add row button")],
      ];
      const viewBarRect = viewBar.getBoundingClientRect();
      const filter = requireElement(select(filterSelector), "Filters button");
      return {
        controls: orderedControls.map(([name, element]) => {
          const rect = element.getBoundingClientRect();
          return {
            clientHeight: element.clientHeight,
            left: rect.left,
            name,
            right: rect.right,
            scrollHeight: element.scrollHeight,
          };
        }),
        document: {
          clientHeight: document.documentElement.clientHeight,
          clientWidth: document.documentElement.clientWidth,
          scrollHeight: document.documentElement.scrollHeight,
          scrollWidth: document.documentElement.scrollWidth,
        },
        filter: {
          clientWidth: filter.clientWidth,
          scrollWidth: filter.scrollWidth,
        },
        viewBar: { left: viewBarRect.left, right: viewBarRect.right },
      };
    },
    {
      actionMenuSelector: dataTestIdSelector(
        savedViewActionMenuTriggerTestId(timelineViewSchemaId),
      ),
      addRowSelector: dataTestIdSelector(
        workbookAddRowButtonTestId(timelineViewSchemaId),
      ),
      filterSelector: dataTestIdSelector(
        workbookFilterPopoverTriggerTestId(timelineViewSchemaId),
      ),
      groupingSelector: dataTestIdSelector(
        gridGroupingSelectTestId(timelineViewSchemaId),
      ),
      inspectorSelector: dataTestIdSelector(
        workbookInspectorToggleTestId(timelineViewSchemaId),
      ),
      queryControlsSelector: dataTestIdSelector(
        workbookViewBarQueryControlsTestId(timelineViewSchemaId),
      ),
      savedViewSelector: dataTestIdSelector(
        savedViewSelectorTestId(timelineViewSchemaId),
      ),
      sortSelector: dataTestIdSelector(
        workbookSortMenuTriggerTestId(timelineViewSchemaId),
      ),
    },
  );
  expect(geometry.document.scrollWidth).toBeLessThanOrEqual(
    geometry.document.clientWidth + 1,
  );
  expect(geometry.document.scrollHeight).toBeLessThanOrEqual(
    geometry.document.clientHeight + 1,
  );
  expect(geometry.filter.scrollWidth).toBeLessThanOrEqual(
    geometry.filter.clientWidth + 1,
  );
  for (const control of geometry.controls) {
    expect(
      control.left,
      `${control.name} left containment`,
    ).toBeGreaterThanOrEqual(geometry.viewBar.left - 1);
    expect(
      control.right,
      `${control.name} right containment`,
    ).toBeLessThanOrEqual(geometry.viewBar.right + 1);
    expect(
      control.scrollHeight,
      `${control.name} block clipping`,
    ).toBeLessThanOrEqual(control.clientHeight + 1);
  }
  geometry.controls.slice(1).forEach((control, index) => {
    const previous = geometry.controls[index];
    expect(
      control.left,
      `${previous?.name} before ${control.name}`,
    ).toBeGreaterThanOrEqual((previous?.right ?? 0) - 1);
  });
}

export async function expectRecoverySurfaceGeometry(
  page: Page,
  options: { readonly enforceDocumentBlockExtent?: boolean } = {},
) {
  const geometry = await page.evaluate(
    ({ activeSurfaceSelector, panelSelector }) => {
      const panel = document.querySelector<HTMLElement>(panelSelector);
      const activeSurface = document.querySelector<HTMLElement>(
        activeSurfaceSelector,
      );
      if (panel === null || activeSurface === null) {
        throw new Error("Expected recovery panel and active surface");
      }
      const detail =
        panel.querySelector<HTMLElement>(
          '[aria-label="Workbook edit recovery"]',
        ) ?? panel;
      const heading = detail.querySelector<HTMLElement>("h2");
      const message = panel.querySelector<HTMLElement>('[role="status"]');
      const buttons = Array.from(
        panel.querySelectorAll<HTMLButtonElement>("button"),
      );
      const actionRow = detail.querySelector("button")?.parentElement;
      if (heading === null || message === null || actionRow == null) {
        throw new Error("Expected recovery heading, message, and actions");
      }
      const rect = (element: Element) => {
        const value = element.getBoundingClientRect();
        return {
          bottom: value.bottom,
          left: value.left,
          right: value.right,
          top: value.top,
        };
      };
      const style = getComputedStyle(panel);
      return {
        activeSurface: rect(activeSurface),
        actions: rect(actionRow),
        backgroundColor: style.backgroundColor,
        buttons: buttons.map(rect),
        document: {
          clientHeight: document.documentElement.clientHeight,
          clientWidth: document.documentElement.clientWidth,
          scrollHeight: document.documentElement.scrollHeight,
          scrollWidth: document.documentElement.scrollWidth,
        },
        heading: rect(heading),
        message: rect(message),
        overflowX: style.overflowX,
        overflowY: style.overflowY,
        panel: rect(panel),
        panelClientWidth: panel.clientWidth,
        panelScrollWidth: panel.scrollWidth,
      };
    },
    {
      activeSurfaceSelector: dataTestIdSelector(
        workbookActiveSurfaceFocusTargetTestId(),
      ),
      panelSelector: '[aria-label="Workbook recovery"]',
    },
  );

  expect(geometry.backgroundColor).not.toBe("rgba(0, 0, 0, 0)");
  expect(geometry.backgroundColor).not.toBe("transparent");
  expect(geometry.overflowX).toBe("hidden");
  expect(["auto", "scroll"]).toContain(geometry.overflowY);
  expect(geometry.panel.left).toBeGreaterThanOrEqual(
    geometry.activeSurface.left - 1,
  );
  expect(geometry.panel.right).toBeLessThanOrEqual(
    geometry.activeSurface.right + 1,
  );
  expect(geometry.panel.top).toBeGreaterThanOrEqual(
    geometry.activeSurface.top - 1,
  );
  expect(geometry.panel.bottom).toBeLessThanOrEqual(
    geometry.activeSurface.bottom + 1,
  );
  expect(geometry.heading.bottom).toBeLessThanOrEqual(geometry.message.top + 1);
  expect(geometry.message.bottom).toBeLessThanOrEqual(geometry.actions.top + 1);
  expect(geometry.panelScrollWidth).toBeLessThanOrEqual(
    geometry.panelClientWidth + 1,
  );
  for (const button of geometry.buttons) {
    expect(button.left).toBeGreaterThanOrEqual(geometry.panel.left - 1);
    expect(button.right).toBeLessThanOrEqual(geometry.panel.right + 1);
  }
  expect(geometry.document.scrollWidth).toBeLessThanOrEqual(
    geometry.document.clientWidth + 1,
  );
  if (options.enforceDocumentBlockExtent !== false) {
    expect(geometry.document.scrollHeight).toBeLessThanOrEqual(
      geometry.document.clientHeight + 1,
    );
  }
}

export async function expectNetworkAnalysisChromeGeometry(
  page: Page,
  options: { readonly enforceDocumentBlockExtent?: boolean } = {},
) {
  await page.evaluate(() => window.scrollTo(0, 0));
  const geometry = await page.evaluate(
    ({ advancedSelector, statusStripSelector, workspaceSelector }) => {
      const workspace = document.querySelector<HTMLElement>(workspaceSelector);
      if (workspace === null) {
        throw new Error("Expected Network Analysis workspace");
      }
      const advanced =
        workspace.querySelector<HTMLDetailsElement>(advancedSelector);
      const summary = advanced?.querySelector("summary") ?? null;
      const strip = document.querySelector<HTMLElement>(statusStripSelector);
      const controls = Array.from(
        workspace.querySelectorAll<HTMLElement>(
          ":is([data-ct-field], [data-ct-choice], [data-ct-control]):not([hidden])",
        ),
      ).filter((control) => control.getClientRects().length > 0);
      const popover = workspace.querySelector<HTMLElement>(
        `${advancedSelector} .network-flow-popover`,
      );
      // The open editor is placed in the page beside its summary. Where the
      // page scrolls, it is measured once scrolling has brought it into view.
      if (advanced?.open === true)
        popover?.scrollIntoView({ block: "nearest", inline: "nearest" });
      const rect = (element: Element) => {
        const value = element.getBoundingClientRect();
        return {
          bottom: value.bottom,
          height: value.height,
          left: value.left,
          right: value.right,
          top: value.top,
          width: value.width,
        };
      };
      return {
        controls: controls.map((control) => {
          const style = getComputedStyle(control);
          return {
            backgroundColor: style.backgroundColor,
            className: control.className,
            color: style.color,
            label:
              control.getAttribute("aria-label") ??
              control.textContent?.trim() ??
              control.tagName,
            ownedHorizontalOverflow: (() => {
              let ancestor = control.parentElement;
              while (ancestor !== null && ancestor !== workspace) {
                const ancestorStyle = getComputedStyle(ancestor);
                if (
                  (ancestorStyle.overflowX === "auto" ||
                    ancestorStyle.overflowX === "scroll") &&
                  ancestor.scrollWidth > ancestor.clientWidth
                ) {
                  return true;
                }
                ancestor = ancestor.parentElement;
              }
              return false;
            })(),
            rect: rect(control),
          };
        }),
        document: {
          clientHeight: document.documentElement.clientHeight,
          clientWidth: document.documentElement.clientWidth,
          scrollHeight: document.documentElement.scrollHeight,
          scrollWidth: document.documentElement.scrollWidth,
        },
        // The open filter editor, against its summary and the status strip.
        filterEditor:
          advanced?.open !== true ||
          popover === null ||
          summary === null ||
          strip === null
            ? null
            : {
                contentHeight: popover.scrollHeight,
                editor: rect(popover),
                shownHeight: popover.clientHeight,
                stripTop: strip.getBoundingClientRect().top,
                summary: rect(summary),
              },
        popover: popover === null ? null : rect(popover),
        workspace: rect(workspace),
        workspaceClientWidth: workspace.clientWidth,
        workspaceScrollWidth: workspace.scrollWidth,
      };
    },
    {
      advancedSelector: dataTestIdSelector(
        networkAnalysisTestId("advanced-filters"),
      ),
      statusStripSelector: dataTestIdSelector(
        workbookShellSlotTestId("status-strip"),
      ),
      workspaceSelector: dataTestIdSelector(networkAnalysisTestId("workspace")),
    },
  );

  expect(geometry.controls.length).toBeGreaterThan(10);
  expect(geometry.workspaceScrollWidth).toBeLessThanOrEqual(
    geometry.workspaceClientWidth + 1,
  );
  expect(geometry.document.scrollWidth).toBeLessThanOrEqual(
    geometry.document.clientWidth + 1,
  );
  if (options.enforceDocumentBlockExtent !== false) {
    expect(geometry.document.scrollHeight).toBeLessThanOrEqual(
      geometry.document.clientHeight + 1,
    );
  }
  for (const control of geometry.controls) {
    expect(control.backgroundColor).not.toBe("rgb(255, 255, 255)");
    expect(control.backgroundColor).not.toBe("rgba(255, 255, 255, 1)");
    expect(control.color).not.toBe("rgb(0, 0, 0)");
    expect(control.rect.width).toBeGreaterThan(0);
    expect(control.rect.height).toBeGreaterThan(0);
    if (!control.ownedHorizontalOverflow) {
      expect(control.rect.left, JSON.stringify(control)).toBeGreaterThanOrEqual(
        geometry.workspace.left - 1,
      );
      expect(control.rect.right, JSON.stringify(control)).toBeLessThanOrEqual(
        geometry.workspace.right + 1,
      );
    }
  }
  if (geometry.filterEditor !== null) {
    // The editor sits against its summary, under it or over it, within one
    // spacing step, and ends above the status strip. It shows all of its
    // content, or a usable part of it that scrolls.
    const { contentHeight, editor, shownHeight, stripTop, summary } =
      geometry.filterEditor;
    const fromSummary =
      editor.top >= summary.bottom
        ? editor.top - summary.bottom
        : summary.top - editor.bottom;
    expect(
      {
        awayFromItsSummary: Math.round(
          Math.max(0, fromSummary - 8, -fromSummary),
        ),
        contentCutBelowUse: shownHeight < Math.min(contentHeight, 96),
        underTheStatusStrip: Math.round(Math.max(0, editor.bottom - stripTop)),
      },
      `open filter editor at ${geometry.document.clientWidth}x${geometry.document.clientHeight}, in px`,
    ).toEqual({
      awayFromItsSummary: 0,
      contentCutBelowUse: false,
      underTheStatusStrip: 0,
    });
  }
  if (geometry.popover !== null) {
    expect(geometry.popover.left).toBeGreaterThanOrEqual(0);
    expect(geometry.popover.right).toBeLessThanOrEqual(
      geometry.document.clientWidth + 1,
    );
    expect(geometry.popover.top).toBeGreaterThanOrEqual(0);
    expect(geometry.popover.bottom).toBeLessThanOrEqual(
      geometry.document.clientHeight + 1,
    );
  }
}

/**
 * The rows view at the page's size (Design §13.1): its header row and at
 * least three data rows are shown whole above the status strip, nothing is
 * drawn over them, the grid ends inside its area, and the gutter header shows
 * its whole label.
 */
export async function expectNetworkAnalysisRowsFloor(page: Page) {
  // The grid lays its rows out again a frame after its area changes size.
  await expect(() => expectRowsFloorNow(page)).toPass({ timeout: 5_000 });
}

async function expectRowsFloorNow(page: Page) {
  const measured = await page.evaluate(
    ({ gridAreaSelector, statusStripSelector }) => {
      const area = document.querySelector<HTMLElement>(gridAreaSelector);
      const grid = area?.querySelector<HTMLElement>('[role="grid"]') ?? null;
      const strip = document.querySelector<HTMLElement>(statusStripSelector);
      if (area === null || grid === null || strip === null) {
        throw new Error("Expected the accepted-rows grid and the status strip");
      }
      const gridRect = grid.getBoundingClientRect();
      const areaBottom = area.getBoundingClientRect().bottom;
      const stripTop = strip.getBoundingClientRect().top;
      // Rows are shown down to the grid's horizontal scrollbar.
      const shownBottom = Math.min(
        gridRect.top + grid.clientTop + grid.clientHeight,
        areaBottom,
        stripTop,
      );
      const rows = Array.from(
        grid.querySelectorAll<HTMLElement>('[role="row"]'),
      );
      // A row has no box of its own in the production grid: its first cell
      // gives its block position.
      const rowRect = (row: HTMLElement | null) =>
        row
          ?.querySelector<HTMLElement>(
            '[role="columnheader"], [role="gridcell"]',
          )
          ?.getBoundingClientRect() ?? null;
      const header =
        rows.find((row) => row.getAttribute("aria-rowindex") === "1") ?? null;
      const headerRect = rowRect(header);
      const whole = rows
        .filter((row) => row !== header)
        .map((row) => rowRect(row))
        .filter((rect) => rect !== null)
        .filter(
          (rect) =>
            rect.height > 0 &&
            rect.top >= (headerRect?.bottom ?? gridRect.top) - 1 &&
            rect.bottom <= shownBottom + 1,
        )
        .sort((first, second) => first.top - second.top);
      const middle =
        gridRect.left +
        Math.min(gridRect.width, document.documentElement.clientWidth) / 2;
      const gutter =
        header?.querySelector<HTMLElement>('[role="columnheader"]') ?? null;
      return {
        areaBottom,
        covered: whole.slice(0, 3).filter((rect) => {
          const hit = document.elementFromPoint(
            middle,
            rect.top + rect.height / 2,
          );
          return hit === null || !grid.contains(hit);
        }).length,
        gridBottom: gridRect.bottom,
        gridTop: gridRect.top,
        gutterClipped:
          gutter === null ||
          [gutter, ...Array.from(gutter.querySelectorAll<HTMLElement>("*"))]
            .filter((element) => getComputedStyle(element).display !== "inline")
            .some((element) => element.scrollWidth > element.clientWidth + 1),
        gutterText: gutter?.textContent ?? null,
        headerWhole:
          headerRect !== null &&
          headerRect.height > 0 &&
          headerRect.bottom <= shownBottom + 1,
        stripTop,
        wholeRows: whole.length,
      };
    },
    {
      gridAreaSelector: dataTestIdSelector(
        networkAnalysisTestId("accepted-grid"),
      ),
      statusStripSelector: dataTestIdSelector(
        workbookShellSlotTestId("status-strip"),
      ),
    },
  );
  const size = page.viewportSize();
  expect(
    {
      dataRowsShownWhole: Math.min(measured.wholeRows, 3),
      gridPastItsArea: Math.round(
        Math.max(0, measured.gridBottom - measured.areaBottom),
      ),
      gridUnderTheStatusStrip: Math.round(
        Math.max(0, measured.gridBottom - measured.stripTop),
      ),
      gutterHeader: measured.gutterText,
      gutterHeaderClipped: measured.gutterClipped,
      headerRowShownWhole: measured.headerWhole,
      rowsCovered: measured.covered,
    },
    `rows view at ${size?.width}x${size?.height}: ${measured.wholeRows} rows whole, grid ${Math.round(measured.gridTop)} to ${Math.round(measured.gridBottom)} px, strip at ${Math.round(measured.stripTop)} px`,
  ).toEqual({
    dataRowsShownWhole: 3,
    gridPastItsArea: 0,
    gridUnderTheStatusStrip: 0,
    gutterHeader: "Row",
    gutterHeaderClipped: false,
    headerRowShownWhole: true,
    rowsCovered: 0,
  });
}

/** A Network Analysis view offers one primary command, the view's next step. */
export async function expectOneNetworkAnalysisPrimary(
  page: Page,
  name: string,
) {
  const primaries = page
    .getByTestId(networkAnalysisTestId("workspace"))
    .locator('[data-ct-control="button"][data-ct-tone="primary"]:visible');
  await expect(primaries).toHaveText([name]);
}

/**
 * The Graph view at the page's size (Design §13.1), for an accepted result
 * in the exploration panel or a saved one in the saved result viewer. Nothing
 * between the presentations' region and the work area holds more than it
 * shows, the region and the open contributor drawer end inside the work
 * area, and the drawer stands beside the region. The exploration panel's
 * query controls are one row with their command, and opening them changes no
 * box below that row. In the viewer the list of saved graphs, the result and
 * the drawer lie side by side, and nothing in the list runs past its own
 * inline edge. The workspace's commands give way to its table tabs, which
 * show their names whole while one line can hold them; a strip of more tables
 * than that scrolls, and still cuts no name short.
 */
export async function expectNetworkAnalysisGraphRoom(
  page: Page,
  view: "exploration" | "saved",
  drawer: "open" | "closed",
  tableTabs: "one line" | "scrolling" = "one line",
) {
  const workspace = page.getByTestId(networkAnalysisTestId("workspace"));
  const workArea = workspace.getByRole("tabpanel", {
    name: "Graph",
    exact: true,
  });
  const region = workspace.getByRole("tabpanel", {
    name: /^(?:Drawing|Lists)$/u,
  });
  const drawerPart = page.getByTestId(
    networkAnalysisTestId(
      view === "exploration"
        ? "contributor-drawer"
        : "saved-graph-contributors",
    ),
  );
  const list = workspace.getByRole("navigation", {
    name: "Saved graphs",
    exact: true,
  });
  const box = async (part: Locator) => {
    const value = await part.boundingBox();
    if (value === null) throw new Error("A part of the Graph view has no box");
    return {
      bottom: value.y + value.height,
      left: value.x,
      right: value.x + value.width,
      top: value.y,
    };
  };
  const measure = async () => ({
    drawer: drawer === "open" ? await box(drawerPart) : null,
    list: view === "saved" ? await box(list) : null,
    // The list and each part of it that holds more inline size than it
    // shows, with the excess in px. A part that cuts its own text short does
    // so on purpose and is not counted.
    listPartsRunningPastTheirEdge:
      view === "saved"
        ? await list.evaluate((column) => {
            const found: string[] = [];
            for (const part of [
              column,
              ...column.querySelectorAll<HTMLElement>("*"),
            ]) {
              const excess = part.scrollWidth - part.clientWidth;
              if (part.clientWidth === 0 || excess <= 1) continue;
              if (
                part !== column &&
                getComputedStyle(part).overflowX !== "visible"
              )
                continue;
              const said = (part.textContent ?? "").trim().slice(0, 32);
              found.push(`${part.tagName.toLowerCase()} "${said}" ${excess}`);
            }
            return found;
          })
        : [],
    // Each part from the region's parent to the work area that holds more
    // block size than it shows, with the excess in px.
    partsHoldingMoreThanTheyShow: await workArea.evaluate((area) => {
      const panels = area.querySelectorAll<HTMLElement>('[role="tabpanel"]');
      const found: string[] = [];
      for (
        let part: HTMLElement | null =
          panels[panels.length - 1]?.parentElement ?? null;
        part !== null;
        part = part.parentElement
      ) {
        const excess = part.scrollHeight - part.clientHeight;
        if (excess > 1) found.push(`${part.tagName.toLowerCase()} ${excess}`);
        if (part === area) break;
      }
      return found;
    }),
    region: await box(region),
    // The table tab strip, unless it may scroll, and each part of a tab that
    // holds more inline size than it shows, which is a name cut short.
    tableTabsCutShort: await workspace
      .getByRole("tablist", { name: "Network Flow tables", exact: true })
      .evaluate((strip, mayScroll) => {
        const found: string[] = [];
        for (const part of [
          ...(mayScroll ? [] : [strip]),
          ...strip.querySelectorAll<HTMLElement>("*"),
        ]) {
          const excess = part.scrollWidth - part.clientWidth;
          if (part.clientWidth === 0 || excess <= 1) continue;
          const said = (part.textContent ?? "").trim().slice(0, 32);
          found.push(`${part.tagName.toLowerCase()} "${said}" ${excess}`);
        }
        return found;
      }, tableTabs === "scrolling"),
    workArea: await box(workArea),
  });
  const size = page.viewportSize();
  const at = `${view}, drawer ${drawer}, at ${size?.width}x${size?.height}`;
  type Measured = Awaited<ReturnType<typeof measure>>;
  const read = (now: Measured) => {
    const below = (part: { readonly bottom: number } | null) =>
      part === null
        ? 0
        : Math.round(Math.max(0, part.bottom - now.workArea.bottom - 0.5));
    // A part beside the region covers the region's whole block size.
    const beside = (part: { readonly top: number; readonly bottom: number }) =>
      part.top <= now.region.top + 0.5 &&
      part.bottom >= now.region.bottom - 0.5;
    return {
      drawerBelowTheWorkArea: below(now.drawer),
      drawerBesideTheRegion:
        now.drawer === null ||
        (now.drawer.left >= now.region.right - 0.5 && beside(now.drawer)),
      listBelowTheWorkArea: below(now.list),
      listBesideTheRegion:
        now.list === null ||
        (now.list.right <= now.region.left + 0.5 && beside(now.list)),
      listPartsRunningPastTheirEdge: now.listPartsRunningPastTheirEdge,
      partsHoldingMoreThanTheyShow: now.partsHoldingMoreThanTheyShow,
      regionBelowTheWorkArea: below(now.region),
      regionHasBlockSize: now.region.bottom > now.region.top,
      tableTabsCutShort: now.tableTabsCutShort,
    };
  };
  // The drawing takes its region's new size a frame after the page does, so
  // the view is read until it has settled.
  await expect
    .poll(async () => read(await measure()), `Graph view, ${at}, in px`)
    .toEqual({
      drawerBelowTheWorkArea: 0,
      drawerBesideTheRegion: true,
      listBelowTheWorkArea: 0,
      listBesideTheRegion: true,
      listPartsRunningPastTheirEdge: [],
      partsHoldingMoreThanTheyShow: [],
      regionBelowTheWorkArea: 0,
      regionHasBlockSize: true,
      tableTabsCutShort: [],
    });
  if (view !== "exploration") return;
  const command = workspace.getByRole("button", {
    name: "Query controls",
    exact: true,
  });
  const apply = page.getByTestId(networkAnalysisTestId("accepted-query-apply"));
  await expect(command, at).toBeVisible();
  await expect(command, at).toHaveAttribute("aria-expanded", "false");
  await expect(apply, at).toBeHidden();
  const settled = await measure();
  // One row: the command's row is as tall as the command.
  const row = command.locator("xpath=..");
  const commandBox = await box(command);
  const rowBox = await box(row);
  expect(
    Math.round(
      rowBox.bottom - rowBox.top - (commandBox.bottom - commandBox.top),
    ),
    `block size of the query row beyond its command, ${at}, in px`,
  ).toBe(0);
  // The row names the applied aggregation whole, whatever it cuts short
  // before it.
  const aggregation = row.getByText(
    /^· (?:default flow edges|\d+ second buckets)$/u,
  );
  await expect(aggregation, at).toBeVisible();
  const [named, statement] = [
    await box(aggregation),
    await box(aggregation.locator("xpath=..")),
  ];
  expect(
    {
      cutShort: await aggregation.evaluate(
        (part) => part.scrollWidth - part.clientWidth > 1,
      ),
      pastTheStatement: Math.round(
        Math.max(0, named.right - statement.right - 0.5),
      ),
      pastTheRow: Math.round(Math.max(0, statement.right - rowBox.right - 0.5)),
    },
    `the applied aggregation in the query row, ${at}`,
  ).toEqual({ cutShort: false, pastTheStatement: 0, pastTheRow: 0 });
  await command.focus();
  await command.press("Enter");
  await expect(apply, at).toBeVisible();
  expect(await measure(), `with the query controls open, ${at}`).toEqual(
    settled,
  );
  await page.keyboard.press("Escape");
  await expect(command, at).toBeFocused();
  await expect(apply, at).toBeHidden();
}

/**
 * The Saved graphs view at the page's size: everything in it lies inside the
 * workspace's inline margin, the focus ring of its primary command is drawn
 * whole, and a result entry is one line that keeps its complete text.
 */
export async function expectNetworkAnalysisSavedGraphsGeometry(page: Page) {
  await page.getByTestId(networkAnalysisTestId("saved-graph-create")).focus();
  const measured = await page.evaluate(
    ({ createSelector, panelSelector, workspaceSelector }) => {
      const workspace = document.querySelector<HTMLElement>(workspaceSelector);
      const panel = document.querySelector<HTMLElement>(panelSelector);
      const create = document.querySelector<HTMLElement>(createSelector);
      if (workspace === null || panel === null || create === null) {
        throw new Error("Expected the Saved graphs view");
      }
      const margin = Number.parseFloat(
        getComputedStyle(workspace).getPropertyValue("--ct-spacing-md"),
      );
      const frame = workspace.getBoundingClientRect();
      // The view is its panel and the note that stands in for the query band.
      const note = Array.from(
        workspace.querySelectorAll<HTMLElement>("p"),
      ).filter((element) =>
        element.textContent?.startsWith("Saved graphs use their saved queries"),
      );
      const outside = [
        ...Array.from(panel.querySelectorAll<HTMLElement>("*")).map((element) =>
          element.getBoundingClientRect(),
        ),
        ...note.map((element) => {
          const text = document.createRange();
          text.selectNodeContents(element);
          return text.getBoundingClientRect();
        }),
      ]
        .filter((rect) => rect.width > 0 && rect.height > 0)
        .filter(
          (rect) =>
            rect.left < frame.left + margin - 1 ||
            rect.right > frame.right - margin + 1,
        ).length;
      const createStyle = getComputedStyle(create);
      const ring =
        Number.parseFloat(createStyle.outlineWidth) +
        Math.max(0, Number.parseFloat(createStyle.outlineOffset));
      const createRect = create.getBoundingClientRect();
      let ringCut = 0;
      for (
        let ancestor = create.parentElement;
        ancestor !== null;
        ancestor = ancestor.parentElement
      ) {
        if (getComputedStyle(ancestor).overflowX === "visible") continue;
        const box = ancestor.getBoundingClientRect();
        ringCut = Math.max(
          ringCut,
          box.left - (createRect.left - ring),
          createRect.right + ring - box.right,
        );
      }
      const entries = Array.from(
        panel.querySelectorAll<HTMLElement>(
          '[aria-label="Saved graph edges"] [data-ct-control]',
        ),
      );
      // Lines of text, not boxes: an element's own box and its text's line
      // need not start at the same pixel.
      const lines = (element: HTMLElement) => {
        const tops = new Set<number>();
        const texts = document.createTreeWalker(element, NodeFilter.SHOW_TEXT);
        for (let text = texts.nextNode(); text; text = texts.nextNode()) {
          const range = document.createRange();
          range.selectNodeContents(text);
          for (const rect of range.getClientRects())
            tops.add(Math.round(rect.top));
        }
        return tops.size;
      };
      // An entry is one line however little room its text has. The labels
      // of a test's graph are short, so one entry is squeezed to a few
      // characters for the measurement: it cuts its text and does not wrap.
      const squeezed = entries[0];
      let squeezedLines = 0;
      if (squeezed !== undefined) {
        const inlineSize = squeezed.style.inlineSize;
        squeezed.style.inlineSize = "6rem";
        squeezedLines = lines(squeezed);
        squeezed.style.inlineSize = inlineSize;
      }
      return {
        entries: entries.length,
        entriesOnMoreThanOneLine: entries.filter((entry) => lines(entry) > 1)
          .length,
        squeezedLines,
        entriesWithoutTheirText: entries.filter(
          (entry) => entry.title === "" || entry.title !== entry.textContent,
        ).length,
        margin,
        notes: note.length,
        outside,
        ringCut: Math.round(Math.max(0, ringCut)),
        ringDrawn: ring > 0 && createStyle.outlineStyle !== "none",
      };
    },
    {
      createSelector: dataTestIdSelector(
        networkAnalysisTestId("saved-graph-create"),
      ),
      panelSelector: dataTestIdSelector(networkAnalysisTestId("saved-graphs")),
      workspaceSelector: dataTestIdSelector(networkAnalysisTestId("workspace")),
    },
  );
  const size = page.viewportSize();
  expect(measured.margin).toBeGreaterThan(0);
  expect(measured.entries).toBeGreaterThan(0);
  expect(measured.notes).toBe(1);
  expect(
    {
      edgeEntriesOnMoreThanOneLine: measured.entriesOnMoreThanOneLine,
      edgeEntriesWithoutTheirText: measured.entriesWithoutTheirText,
      elementsOutsideTheMargin: measured.outside,
      focusRingCut: measured.ringCut,
      focusRingDrawn: measured.ringDrawn,
      linesOfAnEdgeEntrySqueezedToSixRem: measured.squeezedLines,
    },
    `Saved graphs at ${size?.width}x${size?.height}, margin ${measured.margin} px`,
  ).toEqual({
    edgeEntriesOnMoreThanOneLine: 0,
    edgeEntriesWithoutTheirText: 0,
    elementsOutsideTheMargin: 0,
    focusRingCut: 0,
    focusRingDrawn: true,
    linesOfAnEdgeEntrySqueezedToSixRem: 1,
  });
}

export async function expectResolverSurfaceGeometry(
  page: Page,
  options: { readonly enforceDocumentBlockExtent?: boolean } = {},
) {
  const resolver = page.getByRole("region", {
    name: "Workbook recovery",
    exact: true,
  });
  await resolver.evaluate((element) => {
    element.scrollTop = 0;
  });
  const geometry = await page.evaluate(
    ({ activeSurfaceSelector, resolverSelector }) => {
      const panel = document.querySelector<HTMLElement>(resolverSelector);
      const activeSurface = document.querySelector<HTMLElement>(
        activeSurfaceSelector,
      );
      if (panel === null || activeSurface === null) {
        throw new Error("Expected resolver and active surface");
      }
      const rect = (element: Element) => {
        const value = element.getBoundingClientRect();
        return {
          bottom: value.bottom,
          left: value.left,
          right: value.right,
          top: value.top,
        };
      };
      const style = getComputedStyle(panel);
      return {
        activeSurface: rect(activeSurface),
        backgroundColor: style.backgroundColor,
        document: {
          clientHeight: document.documentElement.clientHeight,
          clientWidth: document.documentElement.clientWidth,
          scrollHeight: document.documentElement.scrollHeight,
          scrollWidth: document.documentElement.scrollWidth,
        },
        overflowX: style.overflowX,
        overflowY: style.overflowY,
        panel: rect(panel),
        panelClientWidth: panel.clientWidth,
        panelScrollWidth: panel.scrollWidth,
      };
    },
    {
      activeSurfaceSelector: dataTestIdSelector(
        workbookActiveSurfaceFocusTargetTestId(),
      ),
      resolverSelector: '[aria-label="Workbook recovery"]',
    },
  );
  expect(geometry.backgroundColor).not.toBe("rgba(0, 0, 0, 0)");
  expect(geometry.backgroundColor).not.toBe("transparent");
  expect(geometry.overflowX).toBe("hidden");
  expect(["auto", "scroll"]).toContain(geometry.overflowY);
  expect(geometry.panel.left).toBeGreaterThanOrEqual(
    geometry.activeSurface.left - 1,
  );
  expect(geometry.panel.right).toBeLessThanOrEqual(
    geometry.activeSurface.right + 1,
  );
  expect(geometry.panel.top).toBeGreaterThanOrEqual(
    geometry.activeSurface.top - 1,
  );
  expect(geometry.panel.bottom).toBeLessThanOrEqual(
    geometry.activeSurface.bottom + 1,
  );
  expect(geometry.panelScrollWidth).toBeLessThanOrEqual(
    geometry.panelClientWidth + 1,
  );
  expect(geometry.document.scrollWidth).toBeLessThanOrEqual(
    geometry.document.clientWidth + 1,
  );
  if (options.enforceDocumentBlockExtent !== false) {
    expect(geometry.document.scrollHeight).toBeLessThanOrEqual(
      geometry.document.clientHeight + 1,
    );
  }

  const finalAction = page.getByTestId(
    workbookConflictControlTestId("use-merged"),
  );
  await finalAction.scrollIntoViewIfNeeded();
  await expect(finalAction).toBeVisible();
  const actionGeometry = await resolver.evaluate(
    (panel, actionSelector) => {
      const action = panel.querySelector<HTMLElement>(actionSelector);
      if (action === null) throw new Error("Expected resolver final action");
      const panelRect = panel.getBoundingClientRect();
      const actionRect = action.getBoundingClientRect();
      return {
        actionBottom: actionRect.bottom,
        actionLeft: actionRect.left,
        actionRight: actionRect.right,
        actionTop: actionRect.top,
        panelBottom: panelRect.bottom,
        panelLeft: panelRect.left,
        panelRight: panelRect.right,
        panelTop: panelRect.top,
      };
    },
    dataTestIdSelector(workbookConflictControlTestId("use-merged")),
  );
  expect(actionGeometry.actionLeft).toBeGreaterThanOrEqual(
    actionGeometry.panelLeft - 1,
  );
  expect(actionGeometry.actionRight).toBeLessThanOrEqual(
    actionGeometry.panelRight + 1,
  );
  expect(actionGeometry.actionTop).toBeGreaterThanOrEqual(
    actionGeometry.panelTop - 1,
  );
  expect(actionGeometry.actionBottom).toBeLessThanOrEqual(
    actionGeometry.panelBottom + 1,
  );
}

/**
 * In every body row of a plain table, the first text line of each cell
 * shares one baseline, so a cell's text and a command beside it read as one
 * line. A zero-size inline box put before a cell's first text sits on that
 * line's baseline. The box and the text share a holder for the measurement,
 * so the box stays inline where the text is a flex item, as in a button.
 */
export async function expectTableRowsShareBaseline(table: Locator) {
  const rows = await table.evaluate((element) => {
    const baseline = (cell: Element) => {
      const walker = document.createTreeWalker(cell, NodeFilter.SHOW_TEXT);
      for (let node = walker.nextNode(); node; node = walker.nextNode()) {
        if ((node.textContent ?? "").trim() === "") continue;
        const probe = document.createElement("span");
        probe.style.cssText =
          "display:inline-block;inline-size:0;block-size:0;vertical-align:baseline";
        const holder = document.createElement("span");
        node.parentNode?.insertBefore(holder, node);
        holder.append(probe, node);
        const bottom = probe.getBoundingClientRect().bottom;
        holder.replaceWith(node);
        return Math.round(bottom * 10) / 10;
      }
      return null;
    };
    return Array.from(element.querySelectorAll("tbody > tr")).map((row) => ({
      baselines: Array.from(row.children)
        .map(baseline)
        .filter((value) => value !== null),
      text: (row.textContent ?? "").trim().slice(0, 60),
    }));
  });
  expect(rows.length, "the table has body rows").toBeGreaterThan(0);
  expect(
    rows.every((row) => row.baselines.length > 1),
    "each row has text in more than one cell",
  ).toBe(true);
  expect
    .soft(
      rows.filter(
        (row) => Math.max(...row.baselines) - Math.min(...row.baselines) > 0.5,
      ),
      "rows whose cells sit on different baselines",
    )
    .toEqual([]);
}

/**
 * Every field group on the page draws its boundary from the tokens: a side
 * of a `fieldset` either has no border or the hairline's colour.
 */
export async function expectFieldGroupBoundariesFromTokens(page: Page) {
  const hex = /^#([0-9A-F]{2})([0-9A-F]{2})([0-9A-F]{2})$/iu.exec(
    cartularyDesignTokenVars["--ct-colors-hairline"],
  );
  if (!hex) throw new Error("The hairline token is not a colour.");
  const hairline = `rgb(${hex
    .slice(1)
    .map((part) => Number.parseInt(part, 16))
    .join(", ")})`;
  const groups = await page.evaluate((allowed) => {
    const fieldsets = Array.from(document.querySelectorAll("fieldset")).filter(
      (fieldset) => fieldset.getClientRects().length > 0,
    );
    return {
      count: fieldsets.length,
      offenders: fieldsets.flatMap((fieldset) => {
        const style = getComputedStyle(fieldset);
        const name =
          fieldset.getAttribute("aria-label") ??
          fieldset.querySelector("legend")?.textContent ??
          "(unnamed)";
        return (["Top", "Right", "Bottom", "Left"] as const)
          .filter(
            (side) =>
              Number.parseFloat(style[`border${side}Width`]) > 0 &&
              style[`border${side}Style`] !== "none" &&
              style[`border${side}Color`] !== allowed,
          )
          .map(
            (side) =>
              `${name.trim()}: ${side} ${style[`border${side}Width`]} ${style[`border${side}Style`]} ${style[`border${side}Color`]}`,
          );
      }),
    };
  }, hairline);
  expect(groups.count, "the page shows a field group").toBeGreaterThan(0);
  expect.soft(groups.offenders, "field group sides off the tokens").toEqual([]);
}
