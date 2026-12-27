import type {
  CollectionActionsV1,
  RecordHistoryData,
  RecordHistoryItem,
} from "@cartulary/protocol-ts/http";
import {
  dataTestIdSelector,
  mentionItemTestId,
  relationshipChipTestId,
  relationshipItemsTestId,
  rowCellTestId,
  rowHistoryActionTestId,
  rowHistoryDeleteButtonTestId,
  rowHistoryDestructiveCancelButtonTestId,
  rowHistoryDestructiveConfirmButtonTestId,
  rowHistoryDestructiveConfirmPanelTestId,
  rowHistoryItemTestId,
  rowHistoryMessageTestId,
  rowHistoryOpenButtonTestId,
  rowHistoryPanelTestId,
  rowHistoryRollbackCancelButtonTestId,
  rowHistoryRollbackConfirmButtonTestId,
  rowHistoryRollbackPreviewTestId,
  timelineInspectorSectionTestId,
  timelineInspectorTestId,
  timelineScalarEditorTestId,
  workbookInspectorCloseButtonTestId,
  workbookInspectorFeatureActionTestId,
  workbookInspectorPanelTestId,
  workbookInspectorToggleTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import {
  evidenceViewSchemaId,
  requireViewContract,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Locator } from "@playwright/test";
import { expect, test } from "./fixtures";
import { expectAllInteractiveControlsNamed } from "./support/accessibility/assertions";
import { expectVisibleSemanticGridCellFocus } from "./support/accessibility/grid";
import {
  expectInitialTabRoundTrip,
  expectVisibleFocus,
} from "./support/accessibility/keyboard";
import { withPresentation } from "./support/accessibility/presentation";
import { expectAndRecordContrast } from "./support/accessibility/records";
import {
  expectAlertRole,
  expectNoPrivateDiagnostics,
} from "./support/accessibility/status";
import { openIncidentAsTrackedUserReady } from "./support/collaboration/replay";
import {
  collectionActionsPayload,
  collectionItems,
  hostRefsFieldKey,
  requireItemByRawText,
} from "./support/entities/mentions";
import { createIncident } from "./support/incidents/fixtures";
import { createIncidentMemberUser } from "./support/incidents/memberships";
import {
  uniqueEmail,
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { settledAlternative } from "./support/runtime/settledAlternative";
import { viewportSettlesAt } from "./support/runtime/viewportBand";
import { installOwnedRoute } from "./support/transport/requestInterception";
import { expectCollectionControlPainted } from "./support/workbook/collections";
import {
  fetchRecordHistory,
  openHistoryEventDetails,
} from "./support/workbook/history";
import { mountedGridCell } from "./support/workbook/keyboardGrid";
import { createViewRow, patchRecord } from "./support/workbook/query";
import { openTimelineInspector } from "./support/workbook/rowMutations";

function A11yHistoryActionTestId(
  item: RecordHistoryItem,
  action: RecordHistoryItem["available_rollback_actions"][number],
) {
  return rowHistoryActionTestId({
    action,
    historyItemRef: item.history_item_ref,
  });
}

function A11yRollbackAnchor(
  item: RecordHistoryItem,
  action: RecordHistoryItem["available_rollback_actions"][number],
) {
  return {
    action,
    historyItemRef: item.history_item_ref,
  };
}

function requireA11yHistoryEntryAction(history: RecordHistoryData) {
  const item =
    history.items.find(
      (candidate) =>
        candidate.available_rollback_actions.includes("history_entry") &&
        typeof candidate.history_entry_ref === "string" &&
        candidate.history_entry_ref.length > 0,
    ) ?? null;
  if (item === null) {
    throw new Error(
      "missing a11y.inspector-history history_entry rollback item",
    );
  }
  return item;
}

function A11yAttachedEvidencePayload(recordId: string): CollectionActionsV1 {
  return {
    kind: "collection_actions_v1",
    actions: [
      {
        op: "add_record_ref",
        linked_record_id: recordId,
      },
    ],
  };
}

async function expectOverlayEntry(inspector: Locator) {
  const close = inspector.getByRole("button", { name: "Close inspector" });
  // Observe the handoff before any helper can focus a control for us.
  await expect(close).toBeFocused();
  await expect(close).toBeInViewport({ ratio: 1 });
  await expect(close).toHaveCSS("outline-style", "solid");
}

async function expectEmptyOverlayEntry(toggle: Locator) {
  const page = toggle.page();
  const inspector = page.getByTestId(timelineInspectorTestId());
  for (const width of [1024, 768, 320]) {
    await page.setViewportSize({ width, height: 640 });
    await toggle.press("Enter");
    await expect(inspector).toHaveAttribute(
      "data-inspector-state",
      "no_row_selected",
    );
    await expectOverlayEntry(inspector);
    for (const key of ["Tab", "Shift+Tab"]) {
      await page.keyboard.press(key);
      await expectOverlayEntry(inspector);
    }
    await page.keyboard.press("Escape");
    await expect(inspector).toHaveCount(0);
    await expect(toggle).toBeFocused();
  }
}

async function expectAdjacentOverlayTransition(cell: Locator) {
  const page = cell.page();
  const inspector = page.getByTestId(timelineInspectorTestId());
  const separator = page.getByRole("separator", { name: "Resize inspector" });
  const pin = inspector.getByRole("button", { name: "Pin record to Work" });
  await separator.focus();
  await page.keyboard.press("Shift+Tab");
  await expect(inspector.locator(":focus")).toHaveCount(0);
  await page.keyboard.press("Tab");
  await expect(separator).toBeFocused();

  for (const target of [separator, cell]) {
    await target.focus();
    await expect(target).toBeFocused();
    await withPresentation(
      page,
      { viewport: { width: 1024, height: 720 } },
      async () => {
        await expectOverlayEntry(inspector);
        await page.keyboard.press("Shift+Tab");
        await expect(pin).toBeFocused();
      },
    );
    await expect(separator).toBeVisible();
    await expect(pin).toBeFocused();
  }
  for (const zoom of ["125%", "200%"]) {
    await separator.focus();
    await withPresentation(page, { zoom }, () => expectOverlayEntry(inspector));
    await expect(separator).toBeVisible();
  }
}

/**
 * CSS zoom scales the section labels and the inspector alike, so a width
 * that lists its sections at 100% lists them at every supported zoom. Each
 * viewport keeps the 1280 px adjacent layout at its zoom.
 */
async function expectZoomedSectionCapacity(inspector: Locator) {
  const page = inspector.page();
  const separator = page.getByRole("separator", { name: "Resize inspector" });
  const group = inspector.getByRole("group", { name: "Section navigation" });
  const sections = group.getByRole("navigation", {
    name: "Inspector sections",
  });
  const chooser = group.getByRole("button", { name: /^Sections: / });
  const button = (name: string) =>
    sections.getByRole("button", { name, exact: true });
  const profiles = [
    {
      scale: 1,
      presentation: { zoom: "100%", viewport: { width: 1280, height: 720 } },
    },
    {
      scale: 1.25,
      presentation: { zoom: "125%", viewport: { width: 1600, height: 900 } },
    },
    {
      scale: 2,
      presentation: { zoom: "200%", viewport: { width: 2560, height: 1440 } },
    },
  ];
  const expectDirect = async (width: number, scale: number) => {
    await expect(separator).toHaveAttribute("aria-valuenow", String(width));
    await expect(chooser).toHaveCount(0);
    await expect(sections.getByRole("button")).toHaveText([
      "Details",
      "Relationships",
      "Evidence",
      "History",
      "Workflow",
    ]);
    // Capacity includes the focus ring outside the final control.
    await button("Workflow").focus();
    await expect(button("Workflow")).toHaveCSS("outline-style", "solid");
    const fit = await group.evaluate((fieldset, scale) => {
      const bounds = fieldset.getBoundingClientRect();
      const buttons = [...fieldset.querySelectorAll("nav button")];
      const boxes = buttons.map((element) => element.getBoundingClientRect());
      const style = getComputedStyle(buttons.at(-1) ?? fieldset);
      const extent = (rects: DOMRect[]) =>
        Math.max(...rects.map((box) => box.right)) -
        Math.min(...rects.map((box) => box.left));
      return {
        // Capacity measures a hidden copy of the row, which must be as wide.
        copy:
          extent(
            [
              ...fieldset.querySelectorAll(
                "[data-inspector-navigation-measure] > *",
              ),
            ].map((element) => element.getBoundingClientRect()),
          ) - extent(boxes),
        rows: new Set(boxes.map((box) => Math.round(box.top))).size,
        clipped: buttons.some(
          (element) => element.scrollWidth > element.clientWidth,
        ),
        start: Math.min(...boxes.map((box) => box.left)) - bounds.left,
        end: bounds.right - Math.max(...boxes.map((box) => box.right)),
        // Computed lengths are unzoomed CSS pixels.
        ring:
          (Number.parseFloat(style.outlineWidth) +
            Number.parseFloat(style.outlineOffset)) *
          scale,
      };
    }, scale);
    expect(Math.abs(fit.copy), "measured copy against the row").toBeLessThan(
      0.5,
    );
    expect(fit.rows).toBe(1);
    expect(fit.clipped).toBe(false);
    expect(fit.start).toBeGreaterThanOrEqual(fit.ring - 0.5);
    expect(fit.end).toBeGreaterThanOrEqual(fit.ring - 0.5);
  };
  for (const { scale, presentation } of profiles)
    await withPresentation(page, presentation, () => expectDirect(420, scale));
  // Home reaches the 360 px minimum, where the complete row cannot fit.
  await separator.focus();
  await separator.press("Home");
  for (const { presentation } of profiles)
    await withPresentation(page, presentation, async () => {
      await expect(separator).toHaveAttribute("aria-valuenow", "360");
      await expect(chooser).toHaveAccessibleName(
        /^Sections: (Details|Relationships|Evidence|History|Workflow)$/,
      );
      await expect(chooser).toBeInViewport({ ratio: 1 });
      expect(
        await chooser.evaluate(
          (element) => element.scrollWidth <= element.clientWidth,
        ),
      ).toBe(true);
    });
  // Each ArrowLeft widens the inspector by 16 px.
  await separator.focus();
  for (let step = 0; step < 4; step++) await separator.press("ArrowLeft");
  for (const { scale, presentation } of profiles)
    await withPresentation(page, presentation, () => expectDirect(424, scale));

  const zoomed = profiles[1]?.presentation;
  if (!zoomed) throw new Error("missing 125% profile");
  const textSpacing = `
    ${dataTestIdSelector(timelineInspectorTestId())} * {
      letter-spacing: 0.12em !important;
      word-spacing: 0.16em !important;
    }
  `;
  await withPresentation(page, zoomed, async () => {
    const body = inspector.locator("[data-inspector-scroll-body]");
    const heading = inspector.getByRole("heading", {
      name: "Relationships",
      level: 3,
    });
    await button("Relationships").press("Enter");
    await expect(heading).toBeFocused();
    const scrolled = await body.evaluate((element) => element.scrollTop);
    expect(scrolled).toBeGreaterThan(0);
    // The reading position is the section's place in the body.
    const offset = () =>
      heading.evaluate(
        (element) =>
          element.getBoundingClientRect().top -
          (element
            .closest("[data-inspector-scroll-body]")
            ?.getBoundingClientRect().top ?? Number.NaN),
      );
    const position = await offset();
    const kept = () =>
      expect
        .poll(async () => Math.abs((await offset()) - position))
        .toBeLessThanOrEqual(1);
    // Spaced labels no longer fit. A focused direct control hands focus to
    // Sections and back to the current control. Spacing reflows Details
    // above, and Relationships stays where the reader left it.
    await button("Relationships").focus();
    await withPresentation(page, { textSpacing }, async () => {
      await expect(chooser).toBeFocused();
      await expect(chooser).toHaveAccessibleName("Sections: Relationships");
      await kept();
    });
    await expect(button("Relationships")).toBeFocused();
    await expect(button("Relationships")).toHaveAttribute(
      "aria-current",
      "location",
    );
    await kept();
    // An open chooser stays usable when capacity returns, until a choice.
    await withPresentation(page, { textSpacing }, async () => {
      await expect(chooser).toBeFocused();
      await chooser.press("Enter");
      await expect(chooser).toHaveAttribute("aria-expanded", "true");
    });
    await expect(chooser).toHaveAttribute("aria-expanded", "true");
    await button("Evidence").press("Enter");
    await expect(
      inspector.getByRole("heading", { name: "Evidence", level: 3 }),
    ).toBeFocused();
    await expect(chooser).toHaveCount(0);
    await expect(button("Evidence")).toHaveAttribute(
      "aria-current",
      "location",
    );
    // A font change measures again too: larger labels fold, then return.
    const largerFont = `
      ${dataTestIdSelector(timelineInspectorTestId())} * {
        font-size: 24px !important;
      }
    `;
    await withPresentation(page, { textSpacing: largerFont }, () =>
      expect(chooser).toHaveAccessibleName("Sections: Evidence"),
    );
    await expect(chooser).toHaveCount(0);
    await expect(button("Evidence")).toHaveAttribute(
      "aria-current",
      "location",
    );
  });
}

test("a11y.inspector selection editing and destructive cancellation restore focus", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("A11YINSPECTORCONFIG"),
    "a11y.inspector-history.row-02 config-driven inspector",
  );
  const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("a11y.inspector-history-02-row"),
    "timeline.raw_activity_text":
      "a11y.inspector-history.row-02 inspector details",
    "timeline.activity_synopsis_text":
      "a11y.inspector-history.row-02 selected row",
  });
  await page.goto(`/?incident_id=${incidentId}`);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  const toggle = page.getByTestId(
    workbookInspectorToggleTestId(timelineViewSchemaId),
  );
  await toggle.focus();
  await expectVisibleFocus(toggle);
  await toggle.press("Enter");
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveAttribute(
    "data-inspector-state",
    "no_row_selected",
  );
  await expect(
    page.getByText("Select a saved row to inspect its details.", {
      exact: true,
    }),
  ).toBeVisible();
  await expect(
    page.getByText(/without editing, right-click.*Shift\+F10.*Choose Inspect/u),
  ).toBeVisible();
  await expect(page.getByTestId(timelineInspectorTestId())).not.toContainText(
    "no_row_selected",
  );
  await page.keyboard.press("Escape");
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  await expectVisibleFocus(toggle);
  await expectEmptyOverlayEntry(toggle);
  await page.setViewportSize({ width: 1280, height: 720 });
  const summaryCell = await mountedGridCell(
    page,
    timelineViewSchemaId,
    row.record_id,
    "timeline.activity_synopsis_text",
  );
  const cell = await expectVisibleSemanticGridCellFocus(summaryCell);
  await openTimelineInspector(page, row.record_id);
  await expectAdjacentOverlayTransition(cell);
  await expectZoomedSectionCapacity(
    page.getByTestId(timelineInspectorTestId()),
  );
  await page.setViewportSize({ width: 1440, height: 900 });
  await expect(
    page.getByTestId(timelineInspectorTestId()).getByText(/Shift\+F10/u),
  ).toHaveCount(0);
  await page
    .locator('[data-inspector-edit-field="timeline.raw_activity_text"]')
    .click();
  const detailsEditor = page.getByTestId(
    timelineScalarEditorTestId({
      fieldKey: "timeline.raw_activity_text",
      recordId: row.record_id,
      surface: "inspector",
    }),
  );
  await expectVisibleFocus(detailsEditor);
  await expect(detailsEditor).toHaveValue(
    "a11y.inspector-history.row-02 inspector details",
  );
  await expectAndRecordContrast(
    page,
    [workbookInspectorPanelTestId(timelineViewSchemaId, "details")],
    "inspector-details",
  );
  await detailsEditor.press("Escape");
  const editAction = page.locator(
    '[data-inspector-edit-field="timeline.raw_activity_text"]',
  );
  await expect(editAction).toBeFocused();
  await editAction.press("Escape");
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  await expectVisibleSemanticGridCellFocus(summaryCell);
  await page.keyboard.press("Shift+F10");
  const openHistory = page.getByTestId(
    rowHistoryOpenButtonTestId(row.record_id),
  );
  await expectVisibleFocus(openHistory);
  await expectAndRecordContrast(
    page,
    [rowHistoryOpenButtonTestId(row.record_id)],
    "history-menu",
  );
  await openHistory.press("Enter");
  await expect(page.getByTestId(rowHistoryPanelTestId())).toBeVisible();
  const deleteButton = page.getByTestId(rowHistoryDeleteButtonTestId());
  await expectVisibleFocus(deleteButton);
  await deleteButton.press("Enter");
  const deletePanel = page.getByTestId(
    rowHistoryDestructiveConfirmPanelTestId({ operation: "delete" }),
  );
  await expect(deletePanel).toHaveAttribute("role", "alertdialog");
  await expect(deletePanel).not.toHaveAttribute("aria-modal");
  await expect(deletePanel).toContainText(row.record_id);
  const deleteConfirm = page.getByTestId(
    rowHistoryDestructiveConfirmButtonTestId({ operation: "delete" }),
  );
  const deleteCancel = page.getByTestId(
    rowHistoryDestructiveCancelButtonTestId({ operation: "delete" }),
  );
  await expect(deleteCancel).toBeFocused();
  await expectVisibleFocus(deleteConfirm);
  await expectVisibleFocus(deleteCancel);
  await expectAndRecordContrast(page, [
    workbookInspectorToggleTestId(timelineViewSchemaId),
    rowCellTestId(row.record_id, "timeline.activity_synopsis_text"),
    rowHistoryDeleteButtonTestId(),
    rowHistoryDestructiveConfirmButtonTestId({ operation: "delete" }),
    rowHistoryDestructiveCancelButtonTestId({ operation: "delete" }),
  ]);
  await deleteCancel.press("Escape");
  await expect(deletePanel).toHaveCount(0);
  await expect(deleteButton).toBeFocused();
});

async function expectSectionTraversal(
  inspector: Locator,
  mode?: "direct" | "chooser",
) {
  const page = inspector.page();
  const button = (name: string) =>
    inspector.getByRole("button", { name, exact: true });
  const navigation = inspector.getByRole("navigation", {
    name: "Inspector sections",
  });
  const chooser = inspector.getByRole("button", { name: /^Sections: / });
  const folded = mode
    ? mode === "chooser"
    : (await settledAlternative(
        chooser,
        navigation,
        "responsive_presentation",
      )) === "primary";
  const openHistory = button("Open history");
  for (const key of ["Enter", "Space"]) {
    for (const name of [
      "Details",
      "Relationships",
      "Evidence",
      "History",
      "Workflow",
    ]) {
      if (folded) {
        await chooser.press(key);
        // The folded menu shows which section is current by more than an
        // attribute: its entry alone is bold and outlined.
        const entries = await navigation
          .getByRole("button")
          .evaluateAll((buttons) =>
            buttons.map((entry) => {
              const style = getComputedStyle(entry);
              return {
                current: entry.getAttribute("aria-current") === "location",
                marked:
                  style.fontWeight === "700" && style.borderTopWidth === "1px",
              };
            }),
          );
        expect(entries.filter((entry) => entry.current)).toHaveLength(1);
        expect(
          entries.every((entry) => entry.marked === entry.current),
          "current section paint",
        ).toBe(true);
      }
      await navigation.getByRole("button", { name, exact: true }).press(key);
      const destination =
        name === "History"
          ? openHistory
          : inspector.getByRole("heading", { name, exact: true, level: 3 });
      await expect(destination).toBeFocused();
      await expect(destination).toBeInViewport({ ratio: 1 });
      if (folded)
        await expect(chooser).toHaveAttribute("aria-expanded", "false");
      if (name === "Details" || name === "Relationships") {
        await page.keyboard.press("Shift+Tab");
        const previous =
          name === "Details"
            ? inspector.getByText("Record context", { exact: true })
            : button("Copy Capture State");
        await expect(previous).toBeFocused();
        await expect(previous).toBeInViewport({ ratio: 1 });
      }
    }
  }
  // Workflow is at the end of a long record. Only the body should have moved.
  const body = inspector.locator("[data-inspector-scroll-body]");
  expect(await body.evaluate((el) => el.scrollTop)).toBeGreaterThan(0);
  expect(await inspector.evaluate((el) => el.scrollTop)).toBe(0);
  expect(await page.evaluate(() => window.scrollY)).toBe(0);
}

type EscapeViewport = { readonly width: number; readonly height: number };

/**
 * Opens one event's Event metadata from the toolbar by keyboard, then sends
 * three Escapes with nothing moving focus between them. Optional resizes run
 * while the inner disclosure or the collapsed metadata summary holds focus.
 */
async function expectConsecutiveHistoryEscapes(
  inspector: Locator,
  toggle: Locator,
  historyItemRef: string,
  viewports: {
    readonly open: EscapeViewport;
    readonly beforeFirst?: EscapeViewport;
    readonly beforeSecond?: EscapeViewport;
  },
) {
  const page = inspector.page();
  await page.setViewportSize(viewports.open);
  await toggle.press("Enter");
  const navigation = inspector.getByRole("navigation", {
    name: "Inspector sections",
  });
  const chooser = inspector.getByRole("button", { name: /^Sections: / });
  if (
    (await settledAlternative(
      chooser,
      navigation,
      "responsive_presentation",
    )) === "primary"
  )
    await chooser.press("Enter");
  await navigation
    .getByRole("button", { name: "History", exact: true })
    .press("Enter");
  const openHistory = inspector.getByRole("button", {
    name: "Open history",
    exact: true,
  });
  await expect(openHistory).toBeFocused();
  await page.keyboard.press("Enter");
  const event = inspector.getByTestId(rowHistoryItemTestId({ historyItemRef }));
  const disclosure = event.locator(":scope > details");
  const summary = disclosure.locator(":scope > summary");
  const metadata = event.getByText("Event metadata", { exact: true });
  await summary.focus();
  await page.keyboard.press("Enter");
  await expect(disclosure).toHaveAttribute("open");
  await page.keyboard.press("Tab");
  await expect(metadata).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(metadata.locator("..")).toHaveAttribute("open");
  if (viewports.beforeFirst) await page.setViewportSize(viewports.beforeFirst);

  await page.keyboard.press("Escape");
  await expect(metadata.locator("..")).not.toHaveAttribute("open");
  await expect(metadata).toBeFocused();
  await expect(disclosure).toHaveAttribute("open");
  if (viewports.beforeSecond) {
    await page.setViewportSize(viewports.beforeSecond);
    await expect(metadata).toBeFocused();
  }
  await page.keyboard.press("Escape");
  await expect(disclosure).not.toHaveAttribute("open");
  await expect(summary).toBeFocused();
  await expect(summary).toBeInViewport({ ratio: 1 });
  await expect(summary).toHaveCSS("outline-style", "solid");
  await expect(inspector).toBeVisible();
  // The toggle opened the inspector, so the close returns to the toggle.
  await page.keyboard.press("Escape");
  await expect(inspector).toHaveCount(0);
  await expect(toggle).toBeFocused();
}

test("a11y.viewer inspector describes disabled actions and preserves responsive access", async ({
  browserScope,
  page,
  sessionTracker,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("A11YINSPECTORCONFIG"),
    "a11y.inspector-history.row-02 config-driven inspector",
  );
  const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("a11y.inspector-history-02-row"),
    "timeline.raw_activity_text":
      "a11y.inspector-history.row-02 inspector details",
    "timeline.activity_synopsis_text":
      "a11y.inspector-history.row-02 selected row",
  });
  const viewerPassword = "A11yInspectorViewer1!";
  const viewer = await createIncidentMemberUser(page, incidentId, {
    display_name: "A11y Inspector Viewer",
    email: uniqueEmail("a11y-inspector-viewer"),
    initial_password: viewerPassword,
    role: "viewer",
    is_deployment_admin: false,
    mfa_required: false,
  });
  const viewerSession = await openIncidentAsTrackedUserReady(
    browserScope,
    sessionTracker,
    {
      createdBy: "a11y.inspector-history.row-02",
      email: viewer.email,
      incidentId,
      password: viewerPassword,
      purpose: "a11y inspector disabled reason viewer",
      readyRecordId: row.record_id,
      userId: viewer.user_id,
    },
  );
  {
    const viewerPage = viewerSession.page;
    await viewerPage.setViewportSize({ width: 1024, height: 720 });
    // Select the saved cell through the grid so it owns a semantic return
    // anchor. Focusing a DOM node alone does not select a cell.
    const source = await expectVisibleSemanticGridCellFocus(
      await mountedGridCell(
        viewerPage,
        timelineViewSchemaId,
        row.record_id,
        "timeline.activity_synopsis_text",
      ),
    );
    await openTimelineInspector(viewerPage, row.record_id);
    const inspector = viewerPage.getByTestId(timelineInspectorTestId());
    const toggle = viewerPage.getByTestId(
      workbookInspectorToggleTestId(timelineViewSchemaId),
    );
    const first = inspector.getByRole("button", { name: "Pin record to Work" });
    const last = inspector
      .getByRole("region", { name: "Record technical metadata" })
      .getByText("Technical details", { exact: true });
    // Row-menu Inspect requests Details explicitly. Only the toolbar needs
    // the overlay's default entry point.
    await expect(
      inspector.getByRole("heading", { name: "Details", level: 3 }),
    ).toBeFocused();
    // Expanded Record context is one Escape layer below the inspector. The
    // first Escape in the loop below starts from its collapsed summary.
    const context = inspector.getByText("Record context", { exact: true });
    await viewerPage.keyboard.press("Shift+Tab");
    await expect(context).toBeFocused();
    await viewerPage.keyboard.press("Enter");
    await expect(context.locator("..")).toHaveAttribute("open");
    await viewerPage.keyboard.press("Escape");
    await expect(context.locator("..")).not.toHaveAttribute("open");
    await expect(context).toBeFocused();
    await expect(inspector).toBeVisible();
    // Closing returns focus to what the inspector was opened from: the cell
    // the row menu was opened on, then the view bar's control.
    let invoker = source;
    for (const width of [768, 320, 1024]) {
      await viewerPage.keyboard.press("Escape");
      await expect(inspector).toHaveCount(0);
      await expect(invoker).toBeFocused();
      await viewerPage.setViewportSize({ width, height: 640 });
      await toggle.press("Enter");
      invoker = toggle;
      await expectOverlayEntry(inspector);
      await viewerPage.keyboard.press("Shift+Tab");
      await expect(first).toBeFocused();
      await viewerPage.keyboard.press("Shift+Tab");
      await expect(last).toBeFocused();
      await viewerPage.keyboard.press("Tab");
      await expect(first).toBeFocused();
    }
    await viewerPage.keyboard.press("Escape");
    await expect(inspector).toHaveCount(0);
    await expect(toggle).toBeFocused();
    const [created] = (await fetchRecordHistory(page, row.record_id)).items;
    if (!created) throw new Error("missing a11y.viewer History item");
    for (const viewports of [
      { open: { width: 1280, height: 720 } },
      { open: { width: 320, height: 640 } },
      {
        open: { width: 1280, height: 720 },
        beforeFirst: { width: 1024, height: 720 },
      },
      {
        open: { width: 320, height: 640 },
        beforeSecond: { width: 1280, height: 720 },
      },
    ])
      await expectConsecutiveHistoryEscapes(
        inspector,
        toggle,
        created.history_item_ref,
        viewports,
      );
    await viewerPage.setViewportSize({ width: 1024, height: 720 });
    await toggle.press("Enter");
    await expectOverlayEntry(inspector);
    const disabledAction = viewerPage.getByTestId(
      workbookInspectorFeatureActionTestId(
        timelineViewSchemaId,
        "indicator.observations.manage",
      ),
    );
    await expect(disabledAction).toBeDisabled();
    const descriptionId = (
      await disabledAction.getAttribute("aria-describedby")
    )
      ?.split(" ")
      .at(-1);
    expect(descriptionId).not.toBeNull();
    await expect(viewerPage.locator(`[id="${descriptionId}"]`)).toHaveText(
      "Requires the editor incident role.",
    );

    await expectSectionTraversal(inspector, "direct");
    await withPresentation(
      viewerPage,
      { viewport: { width: 320, height: 640 } },
      () => expectSectionTraversal(inspector, "chooser"),
    );

    await withPresentation(
      viewerPage,
      {
        textSpacing: `
              ${dataTestIdSelector(timelineInspectorTestId())} * {
                letter-spacing: 0.12em !important;
                line-height: 1.5 !important;
                word-spacing: 0.16em !important;
              }
              ${dataTestIdSelector(timelineInspectorTestId())} p {
                margin-block-end: 2em !important;
              }
            `,
      },
      async () => {
        const textSpacingGeometry = await viewerPage
          .getByTestId(timelineInspectorTestId())
          .evaluate((element) => ({
            clientWidth: element.clientWidth,
            scrollWidth: element.scrollWidth,
          }));
        expect(textSpacingGeometry.scrollWidth).toBeLessThanOrEqual(
          textSpacingGeometry.clientWidth + 1,
        );
      },
    );
    await withPresentation(viewerPage, { zoom: "200%" }, async () => {
      await expectSectionTraversal(inspector);
      await expect(
        viewerPage.getByTestId(
          workbookInspectorCloseButtonTestId(timelineViewSchemaId),
        ),
      ).toBeVisible();
      const zoomGeometry = await viewerPage
        .getByTestId(timelineInspectorTestId())
        .evaluate((element) => ({
          clientWidth: element.clientWidth,
          scrollWidth: element.scrollWidth,
        }));
      expect(zoomGeometry.scrollWidth).toBeLessThanOrEqual(
        zoomGeometry.clientWidth + 1,
      );

      await browserScope.closeContext(viewerSession.page.context());
    });
  }
});

test("a11y.inspector-history.row-01 Verify inspector tabs, relationship links, evidence controls, history controls, rollback, destructive actions, and errors are keyboard reachable and announced.", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("A11YINSPECTORHISTORY"),
    "a11y.inspector-history inspector actions",
  );
  const evidence = await createViewRow(page, incidentId, evidenceViewSchemaId, {
    client_txn_id: uniqueTxn("a11y.inspector-history-evidence"),
    "evidence.collector_party_text": "a11y.inspector-history collector",
    "evidence.title": "a11y.inspector-history evidence",
  });
  const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
    [hostRefsFieldKey]: collectionActionsPayload([
      "a11y.inspector-history host",
    ]),
    client_txn_id: uniqueTxn("a11y.inspector-history-row"),
    "timeline.raw_activity_text": "a11y.inspector-history inspector details",
    "timeline.activity_synopsis_text": "a11y.inspector-history selected row",
  });
  const linkedRow = await patchRecord(page, row.record_id, {
    base_row_version: row.row_version,
    changes: [
      {
        action_payload: A11yAttachedEvidencePayload(evidence.record_id),
        field_key: "timeline.attached_evidence_ids",
      },
    ],
    client_txn_id: uniqueTxn("a11y.inspector-history-link"),
    view_schema_id: timelineViewSchemaId,
  });
  const hostItem = requireItemByRawText(
    collectionItems(linkedRow, hostRefsFieldKey),
    "a11y.inspector-history host",
  );
  const history = await fetchRecordHistory(page, row.record_id);
  const rollbackItem = requireA11yHistoryEntryAction(history);
  const rollbackAnchor = A11yRollbackAnchor(rollbackItem, "history_entry");

  await page.goto(`/?incident_id=${incidentId}`);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  const summaryCell = await mountedGridCell(
    page,
    timelineViewSchemaId,
    row.record_id,
    "timeline.activity_synopsis_text",
  );
  await expectVisibleSemanticGridCellFocus(summaryCell);
  await openTimelineInspector(page, row.record_id);

  for (const section of ["relationships", "evidence", "history"] as const) {
    await expect(
      page.getByTestId(timelineInspectorSectionTestId(section)),
    ).toBeVisible();
  }
  await page
    .locator('[data-inspector-edit-field="timeline.raw_activity_text"]')
    .click();
  const detailsEditor = page.getByTestId(
    timelineScalarEditorTestId({
      fieldKey: "timeline.raw_activity_text",
      recordId: row.record_id,
      surface: "inspector",
    }),
  );
  await expectVisibleFocus(detailsEditor);
  await expect(detailsEditor).toHaveValue(
    "a11y.inspector-history inspector details",
  );

  const relationshipChip = page
    .getByTestId(relationshipItemsTestId(row.record_id, hostRefsFieldKey))
    .getByTestId(mentionItemTestId(String(hostItem.item_ref)));
  await expect(relationshipChip).toHaveAccessibleName(
    "Unresolved host mention: a11y.inspector-history host",
  );
  await relationshipChip.scrollIntoViewIfNeeded();
  await expectCollectionControlPainted(
    relationshipChip.getByText("?", { exact: true }),
  );
  await expectVisibleFocus(relationshipChip);
  await expectAndRecordContrast(
    page,
    [
      timelineScalarEditorTestId({
        fieldKey: "timeline.raw_activity_text",
        recordId: row.record_id,
        surface: "inspector",
      }),
      {
        id: "inspector-relationship-chip",
        selector: `${dataTestIdSelector(timelineInspectorTestId())} ${dataTestIdSelector(mentionItemTestId(String(hostItem.item_ref)))} ${dataTestIdSelector(relationshipChipTestId(String(hostItem.item_ref)))}`,
      },
    ],
    "inspector-details",
  );

  await expectVisibleFocus(detailsEditor);
  await detailsEditor.press("Escape");
  const editAction = page.locator(
    '[data-inspector-edit-field="timeline.raw_activity_text"]',
  );
  await expect(editAction).toBeFocused();
  await editAction.press("Escape");
  await expect(page.getByTestId(timelineInspectorTestId())).toHaveCount(0);
  await expectVisibleSemanticGridCellFocus(summaryCell);
  await page.keyboard.press("Shift+F10");
  const openHistory = page.getByTestId(
    rowHistoryOpenButtonTestId(row.record_id),
  );
  await expectVisibleFocus(openHistory);
  await expectAndRecordContrast(
    page,
    [rowHistoryOpenButtonTestId(row.record_id)],
    "history-menu",
  );
  await openHistory.press("Enter");
  await expect(page.getByTestId(rowHistoryPanelTestId())).toBeVisible();
  await openHistoryEventDetails(page, rollbackItem.history_item_ref);
  const rollbackAction = page.getByTestId(
    A11yHistoryActionTestId(rollbackItem, "history_entry"),
  );
  await expectVisibleFocus(rollbackAction);
  await expectAndRecordContrast(
    page,
    [A11yHistoryActionTestId(rollbackItem, "history_entry")],
    "history-entry",
  );
  await rollbackAction.press("Enter");

  const rollbackPreview = page.getByTestId(
    rowHistoryRollbackPreviewTestId(rollbackAnchor),
  );
  await expect(rollbackPreview).toHaveAttribute("role", "alertdialog");
  await expect(rollbackPreview).not.toHaveAttribute("aria-modal");
  await expect(rollbackPreview).toContainText(/rollback/i);
  const rollbackCancel = page.getByTestId(
    rowHistoryRollbackCancelButtonTestId(rollbackAnchor),
  );
  const rollbackConfirm = page.getByTestId(
    rowHistoryRollbackConfirmButtonTestId(rollbackAnchor),
  );
  await expectVisibleFocus(rollbackCancel);
  await expectVisibleFocus(rollbackConfirm);
  await expectAndRecordContrast(
    page,
    [
      rowHistoryRollbackConfirmButtonTestId(rollbackAnchor),
      rowHistoryRollbackCancelButtonTestId(rollbackAnchor),
    ],
    "rollback-preview",
  );

  await installOwnedRoute(
    page,
    `**/api/v1/records/${row.record_id}/rollback`,
    (route) =>
      route.fulfill({
        contentType: "application/json",
        status: 409,
        body: JSON.stringify({
          error: {
            status: 409,
            code: "row_version_conflict",
            message: "row_version_conflict",
            request_id: "a11y-inspector-history-conflict",
            retryable: false,
            details: {
              reason_code: "stale_row_version",
            },
          },
        }),
      }),
  );
  await rollbackConfirm.press("Enter");
  const historyMessage = page.getByTestId(rowHistoryMessageTestId());
  await expectAlertRole(historyMessage);
  await expect(historyMessage).toHaveAttribute("aria-live", "assertive");
  await expect(historyMessage).toContainText(
    "This row changed; refresh it before retrying.",
  );
  await expect(historyMessage).toContainText("row_version_conflict");
  await expectNoPrivateDiagnostics(historyMessage);
  await expectAndRecordContrast(
    page,
    [rowHistoryMessageTestId()],
    "rollback-conflict",
  );

  const deleteButton = page.getByTestId(rowHistoryDeleteButtonTestId());
  await expectVisibleFocus(deleteButton);
  await deleteButton.press("Enter");
  const deletePanel = page.getByTestId(
    rowHistoryDestructiveConfirmPanelTestId({ operation: "delete" }),
  );
  await expect(deletePanel).toHaveAttribute("role", "alertdialog");
  await expect(deletePanel).not.toHaveAttribute("aria-modal");
  await expect(deletePanel).toContainText(row.record_id);
  const deleteConfirm = page.getByTestId(
    rowHistoryDestructiveConfirmButtonTestId({ operation: "delete" }),
  );
  const deleteCancel = page.getByTestId(
    rowHistoryDestructiveCancelButtonTestId({ operation: "delete" }),
  );
  await expectVisibleFocus(deleteConfirm);
  await expectVisibleFocus(deleteCancel);
  await expectAndRecordContrast(page, [
    rowCellTestId(row.record_id, "timeline.activity_synopsis_text"),
    rowHistoryDeleteButtonTestId(),
    rowHistoryDestructiveConfirmButtonTestId({ operation: "delete" }),
    rowHistoryDestructiveCancelButtonTestId({ operation: "delete" }),
  ]);
  await deleteCancel.press("Enter");
  await expect(deletePanel).toHaveCount(0);

  await expectAllInteractiveControlsNamed(page);
  await expectInitialTabRoundTrip(page);
});

async function expectInspectorFocusInBody(target: Locator) {
  // Let the resize observer and the presentation it schedules both run.
  const geometry = await target.evaluate(async (element) => {
    await new Promise<void>((resolve) =>
      requestAnimationFrame(() => requestAnimationFrame(() => resolve())),
    );
    const body = element.closest("[data-inspector-scroll-body]");
    if (!body || !(element instanceof HTMLElement))
      throw new Error("Missing inspector focus destination");
    const clip = body.getBoundingClientRect();
    const rect = element.getBoundingClientRect();
    const style = getComputedStyle(element);
    const ring =
      (Number.parseFloat(style.outlineWidth) +
        Number.parseFloat(style.outlineOffset)) *
      (rect.width / element.offsetWidth);
    return {
      ring,
      clearance: Math.min(
        rect.top - clip.top,
        clip.bottom - rect.bottom,
        rect.left - clip.left,
        clip.right - rect.right,
      ),
    };
  });
  await expect(target).toBeFocused();
  await expect(target).toBeInViewport({ ratio: 1 });
  expect(geometry.ring).toBeGreaterThan(0);
  expect(geometry.clearance).toBeGreaterThanOrEqual(geometry.ring - 1);
}

async function expectInspectorCommandReflow(
  inspector: Locator,
  record: string,
) {
  const page = inspector.page();
  const operations: string[] = [];
  page.on("request", (request) => {
    const path = new URL(request.url()).pathname;
    if (
      path.startsWith(`/api/v1/records/${record}/history`) ||
      path.endsWith(`/records/${record}/references`) ||
      (request.method() === "PATCH" && path.endsWith(`/records/${record}`))
    )
      operations.push(path);
  });
  for (const name of [
    "Copy Data Source",
    "Edit Data Source",
    "Manage indicator observations",
    "Referenced by",
    "Open history",
    "New linked note",
  ]) {
    const target = inspector.getByRole("button", { name, exact: true });
    await target.focus();
    await expectInspectorFocusInBody(target);
    for (const width of [1024, 768, 320, 768, 1024, 1280]) {
      await viewportSettlesAt(page, {
        width,
        height: width <= 768 ? 640 : 720,
      });
      await expectInspectorFocusInBody(target);
    }
    for (const zoom of ["125%", "200%"]) {
      await withPresentation(page, { zoom }, () =>
        expectInspectorFocusInBody(target),
      );
      await expectInspectorFocusInBody(target);
    }
  }
  expect(operations).toEqual([]);
}

async function expectInspectorReadingPosition(inspector: Locator) {
  const page = inspector.page();
  const body = inspector.locator("[data-inspector-scroll-body]");
  const details = inspector.getByRole("heading", { name: "Details", level: 3 });
  const navigation = inspector.getByRole("navigation", {
    name: "Inspector sections",
  });
  const selectDetails = async () => {
    await navigation.getByRole("button", { name: "Details" }).press("Enter");
    await expectInspectorFocusInBody(details);
  };
  for (const input of ["PageDown", "wheel"]) {
    await viewportSettlesAt(page, { width: 768, height: 640 });
    await selectDetails();
    await body.hover();
    const end = await body.evaluateHandle((element) => ({
      done: new Promise<void>((resolve) =>
        element.addEventListener("scrollend", () => resolve(), { once: true }),
      ),
    }));
    try {
      if (input === "PageDown") await page.keyboard.press("PageDown");
      else await page.mouse.wheel(0, 100_000);
      await end.evaluate(({ done }) => done);
    } finally {
      await end.dispose();
    }
    await expect(details).not.toBeInViewport();
    const position = await body.evaluate((element) => element.scrollTop);
    const current = navigation.getByRole("button", {
      name: input === "PageDown" ? "Details" : "Workflow",
      exact: true,
    });
    await expect(current).toHaveAttribute("aria-current", "location");
    await viewportSettlesAt(page, { width: 768, height: 641 });
    const after = await body.evaluate(async (element) => {
      await new Promise<void>((resolve) =>
        requestAnimationFrame(() => requestAnimationFrame(() => resolve())),
      );
      return element.scrollTop;
    });
    // The final scroll position can be clamped by the extra pixel of height.
    expect(Math.abs(after - position)).toBeLessThanOrEqual(1);
    await expect(details).toBeFocused();
    await expect(details).not.toBeInViewport();
    await expect(current).toHaveAttribute("aria-current", "location");
  }
  await selectDetails();
}

test("a11y.inspector Timeline names its coordination run as one nested group in declared order at 320 pixels, with text spacing and at 200% zoom", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("A11YCOORDGROUP"),
    "Coordination sub-group",
  );
  const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("a11y-coordination-group"),
    "timeline.data_source_text": "Command reflow source",
    "timeline.raw_activity_text": "Coordination sub-group source",
    "timeline.activity_synopsis_text": "Coordination sub-group source",
  });
  await page.goto(`/?incident_id=${incidentId}`);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await openTimelineInspector(page, row.record_id);
  const inspector = page.getByTestId(timelineInspectorTestId());
  const group = inspector.locator(
    '[data-inspector-workflow-group="create_related"]',
  );
  const subGroup = group.getByRole("group", {
    name: "Coordination",
    exact: true,
  });
  // Declared order, read from the contract: every create row, and the
  // coordination rows that seed the selected record as their source.
  const features =
    requireViewContract(timelineViewSchemaId).inspectorConfig.featureGroups;
  const createKeys = features
    .map((feature) => feature.featureGroupKey)
    .filter((key) => key.startsWith("create_related."));
  const coordinationKeys = features
    .filter((feature) =>
      feature.seedBindings.some(
        (seed) => seed.targetInputKey === "coordination.source_record_id",
      ),
    )
    .map((feature) => feature.featureGroupKey);
  expect(createKeys.length).toBeGreaterThan(6);
  expect(coordinationKeys).toHaveLength(4);
  const rowKeys = (scope: Locator) =>
    scope
      .locator("li[data-inspector-feature]")
      .evaluateAll((rows) =>
        rows.map((row) => row.getAttribute("data-inspector-feature")),
      );
  const checkStructure = async () => {
    // No row moves; the coordination run is one contiguous named group.
    expect(await rowKeys(group)).toEqual(createKeys);
    const outcome = "Opens authoring. Submit explicitly to save.";
    await expect(group.getByText(outcome, { exact: true })).toHaveCount(1);
    for (const button of await group.getByRole("button").all())
      await expect(button).toHaveAccessibleDescription(outcome);
    await expect(subGroup).toHaveCount(1);
    expect(await rowKeys(subGroup)).toEqual(coordinationKeys);
    const start = createKeys.indexOf(coordinationKeys[0] ?? "");
    expect(createKeys.slice(start, start + coordinationKeys.length)).toEqual(
      coordinationKeys,
    );
    // A row after the run is announced in the create group, not in the
    // Coordination group.
    const after = createKeys[start + coordinationKeys.length];
    if (after !== undefined) {
      await expect(
        subGroup.getByTestId(
          workbookInspectorFeatureActionTestId(timelineViewSchemaId, after),
        ),
      ).toHaveCount(0);
      await expect(
        group.getByTestId(
          workbookInspectorFeatureActionTestId(timelineViewSchemaId, after),
        ),
      ).toHaveCount(1);
    }
    for (const key of coordinationKeys)
      await expect(
        subGroup.getByTestId(
          workbookInspectorFeatureActionTestId(timelineViewSchemaId, key),
        ),
      ).toHaveAccessibleName(/.+/);
  };
  const expectReachable = async (width: number) => {
    // One create button per declared create feature.
    const buttons = group.getByRole("button");
    await expect(buttons).toHaveCount(createKeys.length);
    for (let index = 0; index < createKeys.length; index++) {
      const button = buttons.nth(index);
      await button.scrollIntoViewIfNeeded();
      await expect(button).toBeVisible();
      const box = await button.boundingBox();
      if (!box) throw new Error("Create row has no layout box");
      expect(box.x).toBeGreaterThanOrEqual(0);
      expect(box.x + box.width).toBeLessThanOrEqual(width + 0.5);
    }
    const geometry = await inspector.evaluate((element) => ({
      clientWidth: element.clientWidth,
      scrollWidth: element.scrollWidth,
    }));
    expect(geometry.scrollWidth).toBeLessThanOrEqual(geometry.clientWidth + 1);
  };
  await checkStructure();
  await expect(
    subGroup.getByRole("heading", { name: "Coordination", exact: true }),
  ).toBeVisible();

  // Each size is laid out before its boxes are read.
  const narrow = { width: 320, height: 720 };
  await viewportSettlesAt(page, narrow);
  await expect(inspector).toBeVisible();
  await checkStructure();
  await expectReachable(narrow.width);
  await withPresentation(
    page,
    {
      textSpacing: `
        ${dataTestIdSelector(timelineInspectorTestId())} * {
          letter-spacing: 0.12em !important;
          line-height: 1.5 !important;
          word-spacing: 0.16em !important;
        }
        ${dataTestIdSelector(timelineInspectorTestId())} p {
          margin-block-end: 2em !important;
        }
      `,
    },
    async () => {
      await checkStructure();
      await expectReachable(narrow.width);
    },
  );

  // Track the focused destination across the adjacent-to-overlay reflow. The
  // five standard labels fit an inspector of 420 px or more at default
  // typography (Design §12.7), and zoom scales labels and room alike, so
  // both layouts list the sections: each step waits for the list.
  await viewportSettlesAt(page, { width: 1280, height: 720 });
  const sections = inspector.getByRole("navigation", {
    name: "Inspector sections",
  });
  for (const name of ["Relationships", "Workflow"]) {
    const button = sections.getByRole("button", { name, exact: true });
    const heading = inspector.getByRole("heading", { name, level: 3 });
    await expect(sections).toBeVisible();
    await button.press("Enter");
    await expect(heading).toBeFocused();
    await withPresentation(page, { zoom: "125%" }, async () => {
      await expect(heading).toBeFocused();
      await expect(heading).toBeInViewport({ ratio: 1 });
      await expect(sections).toBeVisible();
      await expect(button).toHaveAttribute("aria-current", "location");
    });
  }
  await expectInspectorCommandReflow(inspector, row.record_id);
  await expectInspectorReadingPosition(inspector);
  await page.setViewportSize({ width: 1280, height: 720 });
  await withPresentation(page, { zoom: "200%" }, async () => {
    await checkStructure();
    await expectReachable(1280);
  });
  await expectAllInteractiveControlsNamed(page);
});
