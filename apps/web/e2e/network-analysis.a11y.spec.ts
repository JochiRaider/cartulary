import { Buffer } from "node:buffer";
import {
  networkAnalysisEdgeTestIdPattern,
  networkAnalysisSavedGraphVertexTestIdPattern,
  networkAnalysisTestId,
} from "@cartulary/ui-contracts";
import { test as base, expect } from "./fixtures";
import { expectAllInteractiveControlsNamed } from "./support/accessibility/assertions";
import {
  expectInitialTabRoundTrip,
  expectVisibleFocus,
} from "./support/accessibility/keyboard";
import { withPresentation } from "./support/accessibility/presentation";
import { expectAndRecordContrast } from "./support/accessibility/records";
import {
  importNetworkFlowCSV,
  type NetworkFlowFixtureFields,
  networkFlowFixtureSetup,
  openClaimedNetworkAnalysis,
} from "./support/extensions/network_flow_activity/workspace";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { semanticGridCell } from "./support/workbook/keyboardGrid";
import {
  expectFieldGroupBoundariesFromTokens,
  expectNetworkAnalysisChromeGeometry,
  expectTableRowsShareBaseline,
} from "./support/workbook/presentationGeometry";
import { expectIncidentHeadingAndHeaders } from "./support/workbook/shellAccessibility";

const test = base.extend<NetworkFlowFixtureFields>(networkFlowFixtureSetup);

test("a11y.network-analysis.row-01 Verify claimed Network Analysis incident heading, content-backed headers, tabs, queries, grids, inspector, graph, mapping, focus return, and ARIA evidence.", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NETWORKFLOWA11Y");
  await expectIncidentHeadingAndHeaders(page);
  await page
    .getByTestId(networkAnalysisTestId("import-input"))
    .setInputFiles(networkFlowMinimalCSV);
  const mappingDialog = page.getByTestId(
    networkAnalysisTestId("mapping-dialog"),
  );
  await expect(mappingDialog).toBeVisible({ timeout: 30_000 });
  const mappingProfile = page.getByTestId(
    networkAnalysisTestId("mapping-profile"),
  );
  await expect(
    page
      .getByRole("region", { name: "Recovery navigation", exact: true })
      .locator(":scope > h2"),
  ).toBeFocused();
  // Inspect the retained import surface itself; it lives above workspace unmount.
  for (const viewport of [
    { width: 390, height: 480 },
    { width: 768, height: 360 },
    { width: 1440, height: 450 },
  ]) {
    await viewportSettlesAt(page, viewport);
    const geometry = await mappingDialog.evaluate((node) => ({
      width: node.clientWidth,
      scroll: node.scrollWidth,
      left: node.getBoundingClientRect().left,
      right: node.getBoundingClientRect().right,
    }));
    expect(geometry.scroll).toBeLessThanOrEqual(geometry.width + 1);
    expect(geometry.left).toBeGreaterThanOrEqual(0);
    expect(geometry.right).toBeLessThanOrEqual(viewport.width + 1);
    const previewAction = mappingDialog.getByTestId(
      networkAnalysisTestId("mapping-preview"),
    );
    await previewAction.focus();
    await previewAction.scrollIntoViewIfNeeded();
    await expect(previewAction).toBeInViewport();
    await previewAction.press("Tab");
    await expect(
      mappingDialog.getByRole("button", { name: "Close", exact: true }),
    ).not.toBeFocused();
    await expect
      .poll(() =>
        mappingDialog.evaluate(
          (node) => !node.contains(document.activeElement),
        ),
      )
      .toBe(true);
  }
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await withPresentation(page, { zoom: "200%" }, async () => {
    expect(
      await mappingDialog.evaluate(
        (node) => node.scrollWidth <= node.clientWidth + 1,
      ),
    ).toBe(true);
  });
  await withPresentation(
    page,
    {
      textSpacing:
        ".network-flow-dialog * { line-height: 1.5 !important; letter-spacing: 0.12em !important; word-spacing: 0.16em !important; } .network-flow-dialog p { margin-block-end: 2em !important; }",
    },
    async () => {
      await viewportSettlesAt(page, { width: 768, height: 480 });
      expect(
        await mappingDialog.evaluate(
          (node) => node.scrollWidth <= node.clientWidth + 1,
        ),
      ).toBe(true);
      await test.info().attach("network-flow-mapping-text-spacing", {
        body: await page.screenshot(),
        contentType: "image/png",
      });
    },
  );
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await mappingProfile.focus();
  await expectAllInteractiveControlsNamed(page);
  await expectAndRecordContrast(page, [
    networkAnalysisTestId("mapping-dialog"),
    networkAnalysisTestId("mapping-profile"),
    networkAnalysisTestId("mapping-preview"),
  ]);
  await page
    .getByTestId(networkAnalysisTestId("mapping-display-name"))
    .fill("accessible-flow");
  await page.getByTestId(networkAnalysisTestId("mapping-preview")).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("mapping-preview-summary")),
  ).toBeVisible();
  await page.getByTestId(networkAnalysisTestId("mapping-apply")).click();
  await expect(mappingDialog).toHaveCount(0);

  const workspace = page.getByTestId(networkAnalysisTestId("workspace"));
  await expect(workspace).toHaveAttribute(
    "data-extension-profile-id",
    "network_flow_activity",
  );
  await expect(
    page.getByRole("tab", { name: /accessible-flow/ }),
  ).toHaveAttribute("aria-selected", "true");
  await expect(
    page.getByRole("region", { name: "Network Flow filters" }),
  ).toBeVisible();
  await expect(
    page.getByRole("grid", { name: "Accepted Network Flow rows" }),
  ).toBeVisible();
  const semanticCell = page
    .getByRole("grid", { name: "Accepted Network Flow rows" })
    .locator(
      '[role="gridcell"] [data-grid-field-key]:not([data-grid-field-key^="__"])',
    )
    .first();
  // The gutter is too narrow for its name, so it shows Row and keeps the name.
  await expectIncidentHeadingAndHeaders(page, {
    name: "Source row",
    text: "Row",
  });
  // The rows never edit: their description says so and nothing covers them.
  await expect(
    page.getByRole("grid", { name: "Accepted Network Flow rows" }),
  ).toHaveAccessibleDescription(
    /Network Flow rows are read-only\. Range selection and copy are available\./u,
  );
  await expect(
    page
      .getByTestId(networkAnalysisTestId("accepted-grid"))
      .getByRole("status"),
  ).toHaveCount(0);
  // The gutter's visible label fits its column, also under text spacing.
  const gutterHeader = page.getByRole("columnheader", {
    name: "Source row",
    exact: true,
  });
  const gutterLabelFits = () =>
    gutterHeader.evaluate((header) =>
      [header, ...Array.from(header.querySelectorAll<HTMLElement>("*"))]
        .filter((element) => getComputedStyle(element).display !== "inline")
        .every((element) => element.scrollWidth <= element.clientWidth + 1),
    );
  expect(await gutterLabelFits()).toBe(true);
  await withPresentation(
    page,
    {
      textSpacing:
        '[role="columnheader"], [role="columnheader"] * { line-height: 1.5 !important; letter-spacing: 0.12em !important; word-spacing: 0.16em !important; }',
    },
    async () => {
      expect(await gutterLabelFits()).toBe(true);
    },
  );
  // The three views are a tablist. Its selected tab names the work area, and
  // the arrows select as they move, as the table tabs do.
  const views = page.getByRole("tablist", { name: "Network Analysis views" });
  const rowsTab = views.getByRole("tab", { name: "Rows", exact: true });
  const rejectedTab = views.getByRole("tab", {
    name: "Rejected",
    exact: true,
  });
  await expect(views.getByRole("tab")).toHaveCount(3);
  await expect(rowsTab).toHaveAttribute("aria-selected", "true");
  await expect(rejectedTab).toHaveAttribute("aria-selected", "false");
  await expect(
    page.getByRole("tabpanel", { name: "Rows", exact: true }),
  ).toBeVisible();
  await rowsTab.focus();
  await rowsTab.press("ArrowRight");
  await expect(rejectedTab).toBeFocused();
  await expect(rejectedTab).toHaveAttribute("aria-selected", "true");
  await expect(rowsTab).toHaveAttribute("aria-selected", "false");
  await expect(
    page.getByRole("tabpanel", { name: "Rejected", exact: true }),
  ).toBeVisible();
  // Every header of the rejected view is whole, also under text spacing.
  const rejectedHeaders = page
    .getByRole("grid", { name: "Rejected Network Flow diagnostics" })
    .getByRole("columnheader");
  await expect(rejectedHeaders.first()).toBeVisible();
  const clippedRejectedHeaders = () =>
    rejectedHeaders.evaluateAll((headers) =>
      headers.flatMap((header) => {
        const clipped = [
          header,
          ...Array.from(header.querySelectorAll<HTMLElement>("*")),
        ]
          .filter((element) => getComputedStyle(element).display !== "inline")
          .filter((element) => element.scrollWidth > element.clientWidth + 1)
          .map((element) => `${element.scrollWidth}/${element.clientWidth}`);
        return clipped.length > 0
          ? [`${header.textContent}: ${clipped.join(" ")}`]
          : [];
      }),
    );
  expect(await clippedRejectedHeaders()).toEqual([]);
  await withPresentation(
    page,
    {
      textSpacing:
        '[role="columnheader"], [role="columnheader"] * { line-height: 1.5 !important; letter-spacing: 0.12em !important; word-spacing: 0.16em !important; }',
    },
    async () => {
      expect(await clippedRejectedHeaders()).toEqual([]);
    },
  );
  await rejectedTab.press("Home");
  await expect(rowsTab).toBeFocused();
  await expect(rowsTab).toHaveAttribute("aria-selected", "true");
  const focusedGridCell = semanticGridCell(semanticCell);
  await semanticCell.click();
  await expect(
    page.getByRole("complementary", { name: "Network Flow cell inspector" }),
  ).toBeVisible();
  await page.getByTestId(networkAnalysisTestId("inspector-close")).click();
  await expect(focusedGridCell).toBeFocused();

  const graphMode = page.getByTestId(networkAnalysisTestId("mode-graph"));
  await graphMode.focus();
  await expectVisibleFocus(graphMode);
  await graphMode.press("Enter");
  // The view opens on its drawing. The lists are one arrow key away in the
  // presentation tablist, and selecting by keyboard is through them.
  const drawingTab = page.getByTestId(
    networkAnalysisTestId("graph-presentation-drawing"),
  );
  await expect(drawingTab).toHaveAttribute("aria-selected", "true");
  await drawingTab.focus();
  await expectVisibleFocus(drawingTab);
  await page.keyboard.press("ArrowRight");
  const listsTab = page.getByTestId(
    networkAnalysisTestId("graph-presentation-lists"),
  );
  await expect(listsTab).toBeFocused();
  await expect(listsTab).toHaveAttribute("aria-selected", "true");
  const edgeSelect = page
    .getByTestId(networkAnalysisEdgeTestIdPattern())
    .first()
    .getByRole("button", { name: /^Select edge/u });
  await expect(edgeSelect).toBeVisible();
  // In the vertex and edge tables a row's text and its command share one
  // baseline, and the query's field groups take their boundary from tokens.
  for (const header of ["Endpoint", "First endpoint"]) {
    await expectTableRowsShareBaseline(
      page.getByRole("table").filter({
        has: page.getByRole("columnheader", { name: header, exact: true }),
      }),
    );
  }
  await expectFieldGroupBoundariesFromTokens(page);
  await edgeSelect.click();
  const drawer = page.getByTestId(networkAnalysisTestId("contributor-drawer"));
  await expect(drawer).toBeVisible();
  await expect(drawer.getByRole("button", { name: /close/i })).toBeVisible();
  await expectAllInteractiveControlsNamed(page);
  await expectInitialTabRoundTrip(page);
  await expectAndRecordContrast(page, [
    networkAnalysisTestId("workspace"),
    networkAnalysisTestId("mode-graph"),
    networkAnalysisTestId("contributor-close"),
  ]);
  await page.getByTestId(networkAnalysisTestId("contributor-close")).click();
  await expect(edgeSelect).toBeFocused();

  await page.getByRole("tab", { name: "Saved graphs" }).click();
  const savedPanel = page.getByTestId(networkAnalysisTestId("saved-graphs"));
  const saveTrigger = page.getByTestId(
    networkAnalysisTestId("saved-graph-create"),
  );
  await saveTrigger.focus();
  await expectVisibleFocus(saveTrigger);
  await saveTrigger.press("Enter");
  const savedName = page.getByTestId(networkAnalysisTestId("saved-graph-name"));
  await expect(savedName).toBeFocused();
  // A field's error waits for input (Design §12.8): the dialog opens with
  // no invalid mark and no error text, and an empty submit sends nothing,
  // marks the field and puts focus in it.
  const saveGraph = page.getByRole("button", {
    name: "Save graph",
    exact: true,
  });
  await expect.soft(savedName).not.toHaveAttribute("aria-invalid", "true");
  await expect
    .soft(savedName)
    .not.toHaveAccessibleDescription(/Enter a nonempty/u);
  await saveGraph.focus();
  await saveGraph.press("Enter");
  await expect(savedName).toBeFocused();
  await expect(savedName).toHaveAttribute("aria-invalid", "true");
  await expect(savedName).toHaveAccessibleDescription(/Enter a nonempty name/u);
  // The command is available, so it is the dialog's last stop.
  await savedName.press("Shift+Tab");
  await expect(saveGraph).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(savedName).toBeFocused();
  await savedName.fill("é".repeat(33));
  await expect(savedName).toHaveAttribute("aria-invalid", "true");
  await expect(savedName).toHaveAccessibleDescription(/exceeds 64 bytes/);
  // The command stays available: pressed with a wrong name it returns to
  // the field.
  await saveGraph.focus();
  await saveGraph.press("Enter");
  await expect(savedName).toBeFocused();
  await expect(
    page.getByText("This name exceeds 64 bytes.", { exact: false }),
  ).toBeVisible();
  await savedName.fill("é".repeat(32));
  const savedDialog = page.getByTestId(
    networkAnalysisTestId("saved-graph-dialog"),
  );
  for (const viewport of [
    { width: 390, height: 480 },
    { width: 768, height: 360 },
  ]) {
    await viewportSettlesAt(page, viewport);
    expect(
      await savedDialog.evaluate(
        (node) => node.scrollWidth <= node.clientWidth + 1,
      ),
    ).toBe(true);
    const submit = savedDialog.getByRole("button", {
      name: "Save graph",
      exact: true,
    });
    await submit.focus();
    await submit.scrollIntoViewIfNeeded();
    await expect(submit).toBeInViewport();
  }
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await withPresentation(page, { zoom: "200%" }, async () => {
    expect(
      await savedDialog.evaluate(
        (node) => node.scrollWidth <= node.clientWidth + 1,
      ),
    ).toBe(true);
  });
  await withPresentation(
    page,
    {
      textSpacing:
        ".network-flow-dialog * { line-height: 1.5 !important; letter-spacing: 0.12em !important; word-spacing: 0.16em !important; }",
    },
    async () => {
      expect(
        await savedDialog.evaluate(
          (node) => node.scrollWidth <= node.clientWidth + 1,
        ),
      ).toBe(true);
      await test.info().attach("saved-graph-name-spacing", {
        body: await page.screenshot(),
        contentType: "image/png",
      });
    },
  );
  await page.keyboard.press("Escape");
  await expect(saveTrigger).toBeFocused();
  await saveTrigger.press("Enter");
  await expect(savedName).toHaveValue("é".repeat(32));
  await savedName.fill("Accessible saved graph");
  const captureQuery = savedDialog.getByRole("button", {
    name: "Use current query",
  });
  await captureQuery.focus();
  await expectVisibleFocus(captureQuery);
  await captureQuery.press("Enter");
  await expect(savedName).toHaveValue("Accessible saved graph");
  await page.getByRole("button", { name: "Save graph" }).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("saved-graph-dialog")),
  ).toHaveCount(0);
  await expect(saveTrigger).toBeFocused();
  await expect(
    savedPanel.getByText("Graph built.", { exact: true }),
  ).toBeVisible({ timeout: 15_000 });

  const savedOperation = savedPanel.getByRole("region", {
    name: "Saved graph operation",
  });
  const reloadOperation = savedOperation.getByRole("button", {
    name: "Reload operation graph",
  });
  await viewportSettlesAt(page, { width: 768, height: 540 });
  await reloadOperation.focus();
  await expectVisibleFocus(reloadOperation);
  const operationGraphReloaded = page.waitForResponse(
    (response) =>
      response.request().method() === "GET" &&
      /\/network-flow\/graph-views\/[^/]+$/u.test(
        new URL(response.url()).pathname,
      ),
  );
  await reloadOperation.press("Enter");
  expect((await operationGraphReloaded).status()).toBe(200);
  await expect(reloadOperation).toBeFocused();
  expect(
    await savedOperation.evaluate(
      (node) => node.scrollWidth <= node.clientWidth + 1,
    ),
  ).toBe(true);
  await viewportSettlesAt(page, { width: 1440, height: 900 });

  const savedVertex = page
    .getByTestId(networkAnalysisSavedGraphVertexTestIdPattern())
    .first()
    .getByRole("button");
  await savedVertex.click();
  const savedContributors = page.getByTestId(
    networkAnalysisTestId("saved-graph-contributors"),
  );
  await expect(savedContributors).toBeVisible();
  await expectAllInteractiveControlsNamed(page);
  await expectInitialTabRoundTrip(page);
  await expectAndRecordContrast(page, [
    networkAnalysisTestId("saved-graphs"),
    networkAnalysisTestId("saved-graph-result"),
    networkAnalysisTestId("saved-graph-contributors"),
  ]);
  const retainedVertex = await savedVertex.elementHandle();
  const renameSaved = savedPanel.getByRole("button", {
    name: "Rename",
    exact: true,
  });
  await renameSaved.focus();
  await renameSaved.press("Enter");
  await savedName.fill("Renamed accessible graph");
  await page
    .getByRole("button", { name: "Rename graph", exact: true })
    .press("Enter");
  await expect(renameSaved).toBeFocused();
  await expect(
    page.getByTestId(networkAnalysisTestId("saved-graph-heading")),
  ).toHaveText("Renamed accessible graph");
  // The drawer names the selected object, which a rename leaves as it was.
  await expect(savedContributors).toContainText("Vertex ");
  expect(
    await savedVertex.evaluate(
      (node, retained) => node === retained,
      retainedVertex,
    ),
  ).toBe(true);
  await savedContributors
    .getByRole("button", { name: "Close", exact: true })
    .focus();
  await page.keyboard.press("Escape");
  await expect(savedVertex).toBeFocused();
  await retainedVertex?.dispose();
  const refreshSaved = savedPanel.getByRole("button", {
    name: "Refresh",
    exact: true,
  });
  await refreshSaved.focus();
  await refreshSaved.press("Enter");
  await expect(
    page.getByRole("dialog", { name: "Refresh saved graph" }),
  ).toContainText("Renamed accessible graph");
  await page.keyboard.press("Escape");
  await expect(refreshSaved).toBeFocused();
  const retireSaved = savedPanel.getByRole("button", {
    name: "Retire",
    exact: true,
  });
  await retireSaved.focus();
  await retireSaved.press("Enter");
  await expect(
    page.getByRole("dialog", { name: "Retire saved graph" }),
  ).toContainText("Results in use stay available.");
  await page.keyboard.press("Escape");
  await expect(retireSaved).toBeFocused();

  await page
    .getByTestId(networkAnalysisTestId("graph-surface-explore"))
    .click();
  await page.getByTestId(networkAnalysisTestId("mode-rows")).click();
  await page
    .getByLabel("Endpoint IP value")
    .fill(`2001:db8:${"longsegment".repeat(12)}`);
  const filterEditor = page.getByTestId(
    networkAnalysisTestId("advanced-filters"),
  );
  await filterEditor.locator("summary").click();
  // At compact width the query controls are closed to one row. Their command
  // opens them over the work area, and takes focus, which closes the filter
  // editor.
  const queryCommand = page.getByRole("button", {
    name: "Query controls",
    exact: true,
  });
  for (const { collapsed, ...viewport } of [
    { width: 1440, height: 900, collapsed: false },
    { width: 1024, height: 720, collapsed: false },
    { width: 768, height: 640, collapsed: true },
  ]) {
    await viewportSettlesAt(page, viewport);
    await expect(queryCommand).toBeVisible({ visible: collapsed });
    if (collapsed) {
      await queryCommand.focus();
      await expectVisibleFocus(queryCommand);
      await queryCommand.press("Enter");
      await expect(queryCommand).toHaveAttribute("aria-expanded", "true");
      await expect(filterEditor).not.toHaveAttribute("open");
      await filterEditor.locator("summary").click();
    }
    await expect(filterEditor).toHaveAttribute("open");
    await expectNetworkAnalysisChromeGeometry(page);
  }
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await withPresentation(page, { zoom: "200%" }, async () => {
    await expectNetworkAnalysisChromeGeometry(page, {
      enforceDocumentBlockExtent: false,
    });
  });
  await viewportSettlesAt(page, { width: 768, height: 640 });
  await withPresentation(
    page,
    {
      textSpacing: `
        .network-flow-chrome * {
          letter-spacing: 0.12em !important;
          line-height: 1.5 !important;
          word-spacing: 0.16em !important;
        }
      `,
    },
    async () => {
      await expectNetworkAnalysisChromeGeometry(page);
    },
  );
  await viewportSettlesAt(page, { width: 1440, height: 900 });
});

test("a11y.network-analysis.indicator-link keyboard target selection local errors and responsive recovery", async ({
  page,
}) => {
  await openClaimedNetworkAnalysis(page, "NFLINKA11Y");
  const value = "2001:db8:1234:5678:9abc:def0:1234:5678";
  await importNetworkFlowCSV(page, {
    displayName: "IPv6 link source",
    file: {
      name: "ipv6-link.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(
        `Start Time,End Time,Source IP,Destination IP,Source Port,Destination Port,Protocol,Bytes,Packets\n2026-07-10T12:00:00Z,2026-07-10T12:00:05Z,${value},2001:db8::20,443,51515,6,1200,12\n`,
      ),
    },
  });
  await page
    .getByRole("gridcell", { name: /Endpoint B IP:/u })
    .first()
    .click();
  const trigger = page.getByRole("button", {
    name: "Link 1 selected row",
    exact: true,
  });
  await trigger.focus();
  await trigger.press("Enter");
  const dialog = page.getByTestId(
    networkAnalysisTestId("indicator-link-dialog"),
  );
  // The text-spacing rules select the dialog by the attribute the product
  // renders: a class name here would pass on a dialog it does not match.
  const indicatorLinkDialog = `[data-testid="${networkAnalysisTestId("indicator-link-dialog")}"]`;
  const confirmation = page.getByTestId(
    networkAnalysisTestId("indicator-link-confirmation"),
  );
  await expect(
    page
      .getByRole("region", { name: "Recovery navigation", exact: true })
      .locator(":scope > h2"),
  ).toBeFocused();
  await expect(dialog).not.toHaveAttribute("aria-modal");
  await confirmation.fill(value.toUpperCase());
  await confirmation.press("Enter");
  await expect(confirmation).toHaveAttribute("aria-invalid", "true");
  const errorId = await confirmation.getAttribute("aria-describedby");
  expect(errorId).toContain("network-flow-indicator-confirmation-error");
  await expect(
    dialog.locator("#network-flow-indicator-confirmation-error"),
  ).toContainText("exactly");
  for (const viewport of [
    { width: 390, height: 720 },
    { width: 768, height: 320 },
  ]) {
    await viewportSettlesAt(page, viewport);
    expect(
      await dialog.evaluate((node) => node.scrollWidth <= node.clientWidth + 1),
    ).toBe(true);
    await dialog
      .getByRole("button", { name: "Link Indicator", exact: true })
      .focus();
    await page.keyboard.press("Tab");
    await expect(
      dialog.getByLabel("Create or reuse indicator", { exact: true }),
    ).not.toBeFocused();
    await expect
      .poll(() =>
        dialog.evaluate((node) => !node.contains(document.activeElement)),
      )
      .toBe(true);
    await page.keyboard.press("Shift+Tab");
    await expect(
      dialog.getByRole("button", { name: "Link Indicator", exact: true }),
    ).toBeFocused();
  }
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await withPresentation(page, { zoom: "200%" }, async () => {
    expect(
      await dialog.evaluate((node) => node.scrollWidth <= node.clientWidth + 1),
    ).toBe(true);
  });
  await withPresentation(
    page,
    {
      textSpacing: `${indicatorLinkDialog} * { line-height: 1.5 !important; letter-spacing: 0.12em !important; word-spacing: 0.16em !important; } ${indicatorLinkDialog} p { margin-block-end: 2em !important; }`,
    },
    async () => {
      await viewportSettlesAt(page, { width: 768, height: 480 });
      expect(
        await dialog.evaluate(
          (node) => node.scrollWidth <= node.clientWidth + 1,
        ),
      ).toBe(true);
      await confirmation.focus();
      await expectAllInteractiveControlsNamed(page);
      await test.info().attach("indicator-link-ipv6-spacing", {
        body: await page.screenshot(),
        contentType: "image/png",
      });
      await test.info().attach("indicator-link-accessibility-tree", {
        body: await dialog.ariaSnapshot(),
        contentType: "text/plain",
      });
    },
  );
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  await expect(trigger).toBeFocused();
  await trigger.press("Enter");
  const create = dialog.getByLabel("Create or reuse indicator", {
    exact: true,
  });
  await create.focus();
  await page.keyboard.press("ArrowDown");
  await expect(
    dialog.getByLabel("Existing indicator", { exact: true }),
  ).toBeChecked();
  const knownId = dialog.getByLabel("Known indicator ID (alternative)");
  await knownId.fill("invalid-id");
  await confirmation.fill(value);
  await confirmation.press("Enter");
  await expect(knownId).toHaveAttribute("aria-invalid", "true");
  await expect(knownId).toBeFocused();
  await create.focus();
  await page.keyboard.press("Space");
  await expect(confirmation).toHaveValue("");
  await confirmation.fill(value);
  await confirmation.press("Enter");
  await expect(dialog.getByRole("status")).toHaveText(
    "Indicator link created.",
  );
  await dialog.getByRole("button", { name: "Done", exact: true }).focus();
  await page.keyboard.press("Enter");
  await expect(dialog).toHaveCount(0);
  await expect(trigger).toBeFocused();
});
