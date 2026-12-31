import {
  applyFilterChip,
  removeFilterChip,
  scrollGridCellIntoView,
  scrollGridTargetIntoView,
} from "@cartulary/test-utils/grid";
import {
  gridRowTestId,
  gridScrollportSelector,
  gridShellTestId,
  relationshipItemsTestId,
  saveStateTestId,
  timelineCollectionInputTestId,
  timelineInspectorTestId,
  workbookInspectorCloseButtonTestId,
  workbookInspectorPanelTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import { timelineViewSchemaId } from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { installVisualPreferences } from "./support/auth/visualPreferences";
import {
  editTimelineSummary,
  installPatchController,
} from "./support/collaboration/replay";
import {
  expectRevealedInInspectorBody,
  openTimelineSurface,
} from "./support/evidence/browser";
import { currentLifecycle, lifecycleAction } from "./support/incidentLifecycle";
import { createIncident } from "./support/incidents/fixtures";
import { responseBarrier } from "./support/runtime/cleanup";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { createTimelineFillers } from "./support/timeline/fixtures";
import {
  awaitResponseBarrier,
  fulfillOperationError,
  holdBrowserRequest,
  installOwnedRoute,
  removeOwnedRoute,
} from "./support/transport/requestInterception";
import { expectBrowsingStatus } from "./support/workbook/browsingStatus";
import { showTimelineCollectionColumns } from "./support/workbook/collections";
import { fetchRecordHistoryCount } from "./support/workbook/history";
import {
  createViewRow,
  patchRecord,
  queryViewRows,
} from "./support/workbook/query";
import { openRecoveryItem } from "./support/workbook/recovery";
import { openViewBarGroup } from "./support/workbook/responsiveControls";
import { openTimelineInspector } from "./support/workbook/rowMutations";

const summary = "timeline.activity_synopsis_text";

const tagInput = (page: Page) =>
  page.getByRole("textbox", { name: "Tag for selected Timeline records" });

const checkbox = (page: Page, id: string) =>
  page
    .getByTestId(gridRowTestId(timelineViewSchemaId, id))
    .getByRole("checkbox");

const settle = (page: Page) =>
  page.evaluate(
    () =>
      new Promise<void>((resolve) =>
        requestAnimationFrame(() => requestAnimationFrame(() => resolve())),
      ),
  );

async function seed(page: Page) {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("BTI"),
    "Timeline bulk tag interaction",
  );
  const rows = [];
  for (const label of [
    "First selected",
    "Second selected",
    "Unselected record",
  ]) {
    rows.push(
      await createViewRow(page, incident, timelineViewSchemaId, {
        client_txn_id: uniqueTxn("bulk-tag-row"),
        [summary]: label,
        "timeline.activity_utc_text": "2026-04-01T00:00:00Z",
      }),
    );
  }
  await page.goto(`/?incident_id=${incident}`);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  const first = rows[0],
    second = rows[1];
  if (!first || !second) throw new Error("Missing fixture rows");
  return { incident, first, second };
}

async function observeRenders(page: Page) {
  await page.addInitScript(() => {
    type Fiber = {
      type?: unknown;
      flags: number;
      child?: Fiber;
      sibling?: Fiber;
      memoizedProps?: Record<string, unknown> & { binding?: { kind?: string } };
      alternate?: Fiber;
    };
    const observed = window as unknown as {
      __btiCounts: Record<string, number>;
      __REACT_DEVTOOLS_GLOBAL_HOOK__: unknown;
    };
    const counts: Record<string, number> = {};
    observed.__btiCounts = counts;
    let previous = new WeakSet<object>();
    observed.__REACT_DEVTOOLS_GLOBAL_HOOK__ = {
      supportsFiber: true,
      inject: () => 1,
      onCommitFiberUnmount: () => {},
      onCommitFiberRoot: (_renderer: number, root: { current: Fiber }) => {
        const increment = (key: string) => {
          counts[key] = (counts[key] ?? 0) + 1;
        };
        increment("commits");
        const current = new WeakSet<object>();
        const visit = (fiber: Fiber | undefined) => {
          if (!fiber) return;
          current.add(fiber);
          if (!previous.has(fiber)) {
            if (
              typeof fiber.type === "function" &&
              (fiber.flags & 1) !== 0 &&
              Array.isArray(fiber.memoizedProps?.columns) &&
              Array.isArray(fiber.memoizedProps?.rows)
            )
              increment("gridRenders");
            if (
              typeof fiber.type === "function" &&
              (fiber.flags & 1) !== 0 &&
              fiber.memoizedProps?.binding?.kind === "collection"
            )
              increment("collectionRenders");
            for (const key of ["columns", "rows"])
              if (
                Array.isArray(fiber.memoizedProps?.[key]) &&
                fiber.alternate &&
                fiber.memoizedProps?.[key] !==
                  fiber.alternate.memoizedProps?.[key]
              )
                increment(`${key}Replacements`);
          }
          visit(fiber.child);
          visit(fiber.sibling);
        };
        visit(root.current);
        previous = current;
      },
    };
  });
}

const renderCounts = (page: Page) =>
  page.evaluate(() => ({
    ...(window as unknown as { __btiCounts: Record<string, number> })
      .__btiCounts,
  }));

test("Timeline bulk selection exposes committed readable record names and stable descriptions", async ({
  page,
}, testInfo) => {
  test.setTimeout(180_000);
  const incident = await createIncident(
    page,
    uniqueIncidentKey("BSN"),
    "Timeline selection names",
  );
  const utc = "2026-04-10T10:00:00Z";
  const long = `Long ${"🚀".repeat(130)}`;
  const cases = [
    { synopsis: "Initial triage", utc, label: `Initial triage — ${utc}` },
    {
      synopsis: "Later activity",
      utc: "2026-04-10T11:00:00Z",
      label: "Later activity — 2026-04-10T11:00:00Z",
    },
    { synopsis: "Duplicate", utc, label: `Duplicate — ${utc}` },
    {
      synopsis: "Duplicate",
      utc: "2026-04-10T12:00:00Z",
      label: "Duplicate — 2026-04-10T12:00:00Z",
    },
    { synopsis: "Duplicate", utc, label: `Duplicate — ${utc}` },
    { label: "No synopsis or activity time" },
    { synopsis: " \n\t ", utc: " \t ", label: "No synopsis or activity time" },
    { utc, label: `No synopsis — ${utc}` },
    { synopsis: "Synopsis only", label: "Synopsis only" },
    {
      synopsis: "Local activity",
      local: "2026-04-10 08:00",
      label: "Local activity — 2026-04-10 08:00 (local time)",
    },
    {
      synopsis: "  First line\n\tsecond line  ",
      utc,
      label: `First line second line — ${utc}`,
    },
    {
      synopsis: long,
      utc,
      label: `Long ${"🚀".repeat(114)}… — ${utc}`,
      full: `${long} — ${utc}`,
    },
  ];
  const records = [];
  for (const entry of cases) {
    const row = await createViewRow(page, incident, timelineViewSchemaId, {
      client_txn_id: uniqueTxn("selection-name"),
      "timeline.raw_activity_text": "Synthetic selection naming fixture",
      ...(entry.synopsis === undefined ? {} : { [summary]: entry.synopsis }),
      ...(entry.utc === undefined
        ? {}
        : { "timeline.activity_utc_text": entry.utc }),
      ...(entry.local === undefined
        ? {}
        : { "timeline.activity_local_text": entry.local }),
    });
    records.push({ ...entry, row });
  }
  await page.goto(`/?incident_id=${incident}`);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  const grid = page.getByTestId(gridShellTestId(timelineViewSchemaId));
  const writes: string[] = [];
  page.on("request", (request) => {
    if (
      ["PATCH", "POST", "DELETE"].includes(request.method()) &&
      /\/(records\/[^/]+|bulk-mutations)$/.test(new URL(request.url()).pathname)
    )
      writes.push(request.url());
  });
  for (const viewport of [
    { width: 1440, height: 900 },
    { width: 1024, height: 720 },
  ]) {
    await viewportSettlesAt(page, viewport);
    await testInfo.attach(`selection-accessibility-tree-${viewport.width}`, {
      body: await grid.ariaSnapshot(),
      contentType: "text/plain",
    });
    for (const record of records) {
      const control = checkbox(page, record.row.record_id);
      await expect(control).toHaveAccessibleName(
        `Select Timeline record: ${record.label}`,
      );
      await expect(control).toHaveAccessibleDescription(
        `${record.full ? `${record.full}. ` : ""}Record ID: ${record.row.record_id}`,
      );
    }
  }
  const first = records[0]?.row;
  const second = records[1]?.row;
  if (!first || !second) throw new Error("Missing naming fixture");
  await checkbox(page, first.record_id).focus();
  await page.keyboard.press("Space");
  await expect(checkbox(page, first.record_id)).toBeChecked();
  await expect(grid).toContainText("1 record selected.");
  expect(writes).toEqual([]);
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await openTimelineInspector(page, second.record_id);
  await expect(checkbox(page, first.record_id)).toBeChecked();
  await checkbox(page, first.record_id).focus();
  const originalControl = await checkbox(page, first.record_id).elementHandle();
  const updated = await patchRecord(page, first.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: first.row_version,
    client_txn_id: uniqueTxn("selection-name-update"),
    changes: [{ field_key: summary, value: "Accepted triage update" }],
  });
  await expect(checkbox(page, first.record_id)).toHaveAccessibleName(
    `Select Timeline record: Accepted triage update — ${utc}`,
  );
  await expect(checkbox(page, first.record_id)).toBeChecked();
  await expect(checkbox(page, first.record_id)).toBeFocused();
  expect(
    await checkbox(page, first.record_id).evaluate(
      (node, original) => node === original,
      originalControl,
    ),
  ).toBe(true);
  await originalControl?.dispose();
  await page
    .getByTestId(workbookInspectorCloseButtonTestId(timelineViewSchemaId))
    .click();
  await page
    .getByRole("button", { name: "Sort, no user sorts", exact: true })
    .click();
  await page
    .getByRole("menuitem", { name: "Add sort Activity Sort Time", exact: true })
    .click();
  await page
    .getByRole("menuitemcheckbox", {
      name: "Set Activity Sort Time descending",
      exact: true,
    })
    .click();
  await page
    .getByRole("menu", { name: "Ordered sort controls" })
    .press("Escape");
  await expect
    .poll(async () => {
      const ids = await grid
        .getByRole("row")
        .evaluateAll((rows) =>
          rows.map((row) => row.getAttribute("data-grid-record-id")),
        );
      return (
        ids.includes(first.record_id) &&
        ids.includes(second.record_id) &&
        ids.indexOf(first.record_id) > ids.indexOf(second.record_id)
      );
    })
    .toBe(true);
  await page
    .getByRole("group", { name: "Workbook browsing" })
    .getByRole("button", { name: "Refresh", exact: true })
    .click();
  await expect(checkbox(page, first.record_id)).toBeChecked();
  await expect(checkbox(page, first.record_id)).toHaveAccessibleName(
    `Select Timeline record: Accepted triage update — ${utc}`,
  );
  expect(writes).toEqual([]);
  await tagInput(page).fill("selection-names");
  const response = page.waitForResponse(
    (response) =>
      response.url().endsWith("/bulk-mutations") &&
      response.request().method() === "POST",
  );
  await page.getByRole("button", { name: "Assign tag", exact: true }).click();
  const assigned = await response;
  expect(assigned.ok()).toBe(true);
  expect(assigned.request().postDataJSON()).toMatchObject({
    targets: [
      { record_id: first.record_id, base_row_version: updated.row_version },
    ],
    tag_name: "selection-names",
  });
});

test("Timeline retains exact bulk-tag authoring across shell navigation and requires fresh explicit selection", async ({
  page,
}) => {
  const { incident, first, second } = await seed(page);
  const writes: string[] = [];
  const path = `/api/v1/incidents/${incident}/views/${timelineViewSchemaId}/bulk-mutations`;
  page.on("request", (request) => {
    if (request.method() === "POST" && new URL(request.url()).pathname === path)
      writes.push(request.postData() ?? "");
  });
  // Keep the decomposed draft distinct from the NFC label sent and stored.
  const raw = "  review-after-host-check Ω 東京 e\u0301 🚀  ";
  const label = "review-after-host-check Ω 東京 \u00e9 🚀";
  await checkbox(page, first.record_id).check();
  await checkbox(page, second.record_id).check();
  await tagInput(page).fill(raw);
  const navigate = async () => {
    await page.getByRole("tab", { name: "Hosts", exact: true }).click();
    await expect(
      page.getByRole("tabpanel", { name: "Hosts", exact: true }),
    ).toBeVisible();
    await page.getByRole("tab", { name: "Timeline", exact: true }).click();
    await expect(checkbox(page, first.record_id)).toBeVisible();
  };
  await navigate();
  await expect(tagInput(page)).toHaveValue(raw);
  await expect(tagInput(page)).not.toBeFocused();
  await expect(page.getByText("0 selected", { exact: true })).toBeVisible();
  await expect(
    page.getByText("Select records to assign this tag.", { exact: true }),
  ).toBeVisible();
  await expect(checkbox(page, first.record_id)).not.toBeChecked();
  await expect(checkbox(page, second.record_id)).not.toBeChecked();
  await expect(
    page.getByRole("button", { name: "Assign tag", exact: true }),
  ).toBeDisabled();
  await expect(
    page.getByRole("button", { name: "Recovery (0)", exact: true }),
  ).toBeVisible();
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  await tagInput(page).press("Enter");
  await settle(page);
  expect(writes).toEqual([]);
  await checkbox(page, first.record_id).check();
  const accepted = page.waitForResponse(
    (response) =>
      new URL(response.url()).pathname === path &&
      response.request().method() === "POST",
  );
  await tagInput(page).press("Enter");
  expect((await accepted).status()).toBe(200);
  expect(writes).toHaveLength(1);
  const requestBody = writes[0];
  if (!requestBody) throw new Error("Missing explicit assignment request");
  expect(JSON.parse(requestBody)).toMatchObject({
    tag_name: label,
    targets: [
      { record_id: first.record_id, base_row_version: first.row_version },
    ],
  });
  expect(JSON.parse(requestBody).targets).toHaveLength(1);
  const saved = await queryViewRows(page, incident, timelineViewSchemaId);
  expect(
    saved.find((row) => row.record_id === first.record_id)?.cells[
      "timeline.tags"
    ]?.value,
  ).toMatchObject({ items: [{ item_kind: "tag", display_text: label }] });
  expect(saved.find((row) => row.record_id === second.record_id)).toMatchObject(
    {
      row_version: second.row_version,
      cells: { "timeline.tags": second.cells["timeline.tags"] },
    },
  );
  await expect(tagInput(page)).toHaveValue(raw);
  await page
    .getByRole("button", { name: "Clear tag draft", exact: true })
    .click();
  await expect(tagInput(page)).toHaveValue("");
  await expect(tagInput(page)).toBeFocused();
  await expect(checkbox(page, first.record_id)).toBeChecked();
  await navigate();
  await expect(tagInput(page)).toHaveCount(0);
  await checkbox(page, second.record_id).check();
  await expect(tagInput(page)).toHaveValue("");
  await expect(
    page.getByRole("button", { name: "Assign tag", exact: true }),
  ).toBeDisabled();
  expect(writes).toHaveLength(1);
});

test("Timeline retains draft B when draft A is accepted after shell detachment", async ({
  page,
}) => {
  const { incident, first, second } = await seed(page);
  const path = `/api/v1/incidents/${incident}/views/${timelineViewSchemaId}/bulk-mutations`;
  const attempts: string[] = [];
  const dispatchedBarrier = responseBarrier(page);
  const hit = dispatchedBarrier.release;
  const dispatched = dispatchedBarrier.promise;
  const heldBarrier = responseBarrier(page);
  const release = heldBarrier.release;
  const held = heldBarrier.promise;
  await installOwnedRoute(page, `**${path}`, async (route) => {
    attempts.push(route.request().postData() ?? "");
    const response = await route.fetch();
    hit();
    if (!(await awaitResponseBarrier(route, held))) return;
    await route.fulfill({ response });
  });
  try {
    await checkbox(page, first.record_id).check();
    await checkbox(page, second.record_id).check();
    await tagInput(page).fill("  draft A Ω  ");
    await tagInput(page).press("Enter");
    await dispatched;
    await tagInput(page).fill("  draft B 東京 é 🚀  ");
    await page.getByRole("tab", { name: "Hosts", exact: true }).click();
    await expect(
      page.getByRole("tabpanel", { name: "Hosts", exact: true }),
    ).toBeVisible();
    const accepted = page.waitForResponse(
      (response) =>
        new URL(response.url()).pathname === path &&
        response.request().method() === "POST",
    );
    release();
    expect((await accepted).status()).toBe(200);
    await page.getByRole("tab", { name: "Timeline", exact: true }).click();
    await expect(checkbox(page, first.record_id)).toBeVisible();
    await expect(tagInput(page)).toHaveValue("  draft B 東京 é 🚀  ");
    await expect(tagInput(page)).not.toBeFocused();
    await expect(page.getByText("0 selected", { exact: true })).toBeVisible();
    await expect(checkbox(page, first.record_id)).not.toBeChecked();
    await expect(checkbox(page, second.record_id)).not.toBeChecked();
    expect(attempts).toHaveLength(1);
    const requestBody = attempts[0];
    if (!requestBody) throw new Error("Missing captured assignment request");
    expect(JSON.parse(requestBody)).toMatchObject({
      tag_name: "draft A Ω",
      targets: [
        { record_id: first.record_id, base_row_version: first.row_version },
        { record_id: second.record_id, base_row_version: second.row_version },
      ].sort((left, right) => left.record_id.localeCompare(right.record_id)),
    });
    for (const record of [first, second])
      expect(
        JSON.stringify(
          (await queryViewRows(page, incident, timelineViewSchemaId)).find(
            (row) => row.record_id === record.record_id,
          )?.cells["timeline.tags"],
        ),
      ).toContain("draft A Ω");

    release();

    await removeOwnedRoute(page, `**${path}`);
  } finally {
    heldBarrier.cancel();
  }
});

test("Timeline bulk tag production characterization", async ({
  page,
}, testInfo) => {
  test.setTimeout(180_000);
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await observeRenders(page);
  const { incident, first, second } = await seed(page);
  const requests: string[] = [];
  page.on("request", (request) => {
    if (new URL(request.url()).pathname.startsWith("/api/"))
      requests.push(`${request.method()} ${new URL(request.url()).pathname}`);
  });
  const observations: unknown[] = [];
  const snapshot = async (phase: string) => {
    const selected = [];
    for (const row of [first, second]) {
      // Diagnostic data only: a row outside the mounted window reads as no
      // checkbox and not selected.
      const checkedStates = await checkbox(page, row.record_id).evaluateAll(
        (boxes) =>
          boxes.map((box) =>
            box instanceof HTMLInputElement
              ? box.checked
              : box.getAttribute("aria-checked") === "true",
          ),
      );
      selected.push({
        recordId: row.record_id,
        checkbox: checkedStates.length,
        selected: checkedStates.includes(true),
      });
    }
    observations.push({
      phase,
      selected,
      input: await tagInput(page)
        .evaluate((node: HTMLInputElement) => ({
          text: node.value,
          focused: document.activeElement === node,
          start: node.selectionStart,
          end: node.selectionEnd,
          direction: node.selectionDirection,
        }))
        .catch(() => null),
      scroll: await page
        .locator(gridScrollportSelector())
        .evaluate((node) => ({ left: node.scrollLeft, top: node.scrollTop })),
      grid: await page
        .getByTestId(gridShellTestId(timelineViewSchemaId))
        .boundingBox(),
      bar: await page
        .getByRole("region", { name: "Workbook query and action controls" })
        .boundingBox(),
      requests: [...requests],
    });
  };
  await checkbox(page, first.record_id).check();
  await checkbox(page, second.record_id).check();
  await tagInput(page).fill("  retained tag Ω 東京  ");
  await tagInput(page).focus();
  await settle(page);
  const before = await renderCounts(page),
    requestCount = requests.length;
  await tagInput(page).pressSequentially("0123456789");
  await settle(page);
  const after = await renderCounts(page);
  observations.push({
    phase: "typing-diagnostics-not-latency",
    requests: requests.length - requestCount,
    work: Object.fromEntries(
      [...new Set([...Object.keys(before), ...Object.keys(after)])].map(
        (key) => [key, (after[key] ?? 0) - (before[key] ?? 0)],
      ),
    ),
  });
  await tagInput(page).evaluate((node: HTMLInputElement) => {
    node.setSelectionRange(3, 8, "backward");
    (window as unknown as { __btiInput: HTMLInputElement }).__btiInput = node;
  });
  await patchRecord(page, first.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: first.row_version,
    client_txn_id: uniqueTxn("bulk-tag-live"),
    changes: [{ field_key: "timeline.analyst_text", value: "Another analyst" }],
  });
  await expect
    .poll(
      async () =>
        (await queryViewRows(page, incident, timelineViewSchemaId)).find(
          (row) => row.record_id === first.record_id,
        )?.row_version,
    )
    .toBeGreaterThan(first.row_version);
  await settle(page);
  await snapshot("passive-row-update");
  observations.push({
    phase: "input-identity",
    sameNode: await tagInput(page).evaluate(
      (node) =>
        node ===
        (window as unknown as { __btiInput: HTMLInputElement }).__btiInput,
    ),
  });
  await checkbox(page, second.record_id).uncheck();
  await tagInput(page).focus();
  await tagInput(page).evaluate((node: HTMLInputElement) =>
    node.setSelectionRange(3, 8, "backward"),
  );
  await patchRecord(page, first.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: first.row_version + 1,
    client_txn_id: uniqueTxn("bulk-tag-single-live"),
    changes: [{ field_key: "timeline.analyst_text", value: "Updated analyst" }],
  });
  await settle(page);
  await expect(tagInput(page)).toBeFocused();
  await snapshot("single-selected-row-update");
  await checkbox(page, second.record_id).check();
  for (const width of [1440, 1024, 768]) {
    await viewportSettlesAt(page, { width, height: 900 });
    await tagInput(page).fill("long-tag-Ω".repeat(35));
    await settle(page);
    await snapshot(`layout-${width}`);
    await testInfo.attach(`bulk-tag-workbook-${width}`, {
      body: await page.screenshot(),
      contentType: "image/png",
    });
  }
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const patches = await installPatchController(page);
  {
    const held = patches.holdNextPatch({ recordId: first.record_id });
    await editTimelineSummary(page, first.record_id, "Selected edit held", {
      outcome: "queued",
    });
    await held.waitForHit;
    await snapshot("held-save");
    held.release();
    await held.waitForCompletion;
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await snapshot("acknowledged-save");
    await checkbox(page, first.record_id).check();
    patches.failNextPatch(409, "client_txn_conflict", {
      recordId: first.record_id,
    });
    await editTimelineSummary(page, first.record_id, "Rejected selected edit", {
      outcome: "queued",
    });
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
    await snapshot("rejected-save");

    await patches.dispose();
  }
  await testInfo.attach("bulk-tag-observations", {
    body: JSON.stringify(observations, null, 2),
    contentType: "application/json",
  });
});

test("Timeline selected records survive autosave and explicit tagging waits for the complete captured set", async ({
  page,
}) => {
  const { incident, first, second } = await seed(page);
  const requests: Record<string, unknown>[] = [];
  page.on("request", (request) => {
    if (request.url().endsWith("/bulk-mutations"))
      requests.push(request.postDataJSON());
  });
  const patches = await installPatchController(page);
  {
    await checkbox(page, first.record_id).check();
    await checkbox(page, second.record_id).check();
    await tagInput(page).fill("  triaged Ω  ");
    const held = patches.holdNextPatch({ recordId: first.record_id });
    await editTimelineSummary(page, first.record_id, "Edited while selected", {
      outcome: "queued",
    });
    await held.waitForHit;
    await expect(checkbox(page, first.record_id)).toBeChecked();
    await expect(checkbox(page, first.record_id)).toHaveAccessibleName(
      "Select Timeline record: First selected — 2026-04-01T00:00:00Z",
    );
    await expect(checkbox(page, second.record_id)).toBeChecked();
    await expect(tagInput(page)).toHaveValue("  triaged Ω  ");
    await tagInput(page).press("Enter");
    await expect(
      page.getByRole("form", { name: "Timeline bulk record actions" }),
    ).toContainText("Waiting for earlier changes");
    expect(requests).toHaveLength(0);
    await checkbox(page, first.record_id).uncheck();
    await tagInput(page).fill("newer unsubmitted text");
    await tagInput(page).focus();
    await tagInput(page).evaluate((node: HTMLInputElement) =>
      node.setSelectionRange(2, 7, "backward"),
    );
    const scrollBefore = await page
      .locator(gridScrollportSelector())
      .evaluate((node) => [node.scrollLeft, node.scrollTop]);
    const response = page.waitForResponse(
      (response) =>
        response.url().endsWith("/bulk-mutations") &&
        response.request().method() === "POST",
    );
    held.release();
    await held.waitForCompletion;
    expect((await response).ok()).toBe(true);
    expect(requests).toHaveLength(1);
    expect(requests[0]).toMatchObject({
      kind: "multi_row_tag_assignment_v1",
      tag_name: "triaged Ω",
      targets: expect.arrayContaining([
        { record_id: first.record_id, base_row_version: first.row_version + 1 },
        { record_id: second.record_id, base_row_version: second.row_version },
      ]),
    });
    await expect(tagInput(page)).toHaveValue("newer unsubmitted text");
    await expect(tagInput(page)).toBeFocused();
    expect(
      await page
        .locator(gridScrollportSelector())
        .evaluate((node) => [node.scrollLeft, node.scrollTop]),
    ).toEqual(scrollBefore);
    expect(
      await tagInput(page).evaluate((node: HTMLInputElement) => [
        node.selectionStart,
        node.selectionEnd,
        node.selectionDirection,
      ]),
    ).toEqual([2, 7, "backward"]);
    await expect(checkbox(page, first.record_id)).not.toBeChecked();
    await expect(checkbox(page, first.record_id)).toHaveAccessibleName(
      "Select Timeline record: Edited while selected — 2026-04-01T00:00:00Z",
    );
    await expect(checkbox(page, second.record_id)).toBeChecked();
    const saved = await queryViewRows(page, incident, timelineViewSchemaId);
    for (const id of [first.record_id, second.record_id])
      expect(
        JSON.stringify(
          saved.find((row) => row.record_id === id)?.cells["timeline.tags"],
        ),
      ).toContain("triaged Ω");
    await settle(page);
    expect(requests).toHaveLength(1);
    // A later captured prerequisite can fail; readiness must never bypass it.
    await checkbox(page, first.record_id).check();
    const failedPrerequisite = patches.holdNextPatch({
      recordId: first.record_id,
    });
    await editTimelineSummary(page, first.record_id, "Later selected edit", {
      outcome: "queued",
    });
    await failedPrerequisite.waitForHit;
    await tagInput(page).fill("waiting behind failed edit");
    await tagInput(page).press("Enter");
    await expect(
      page.getByRole("form", { name: "Timeline bulk record actions" }),
    ).toContainText("Waiting for earlier changes");
    const version = (
      await queryViewRows(page, incident, timelineViewSchemaId)
    ).find((row) => row.record_id === first.record_id)?.row_version;
    if (!version) throw new Error("Missing current prerequisite version");
    await patchRecord(page, first.record_id, {
      view_schema_id: timelineViewSchemaId,
      client_txn_id: uniqueTxn("failed-prerequisite"),
      base_row_version: version,
      changes: [{ field_key: summary, value: "Conflicting server edit" }],
    });
    failedPrerequisite.release();
    await failedPrerequisite.waitForCompletion;
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
    await expect(
      page.getByRole("form", { name: "Timeline bulk record actions" }),
    ).toContainText("needs recovery");
    await expect(checkbox(page, first.record_id)).toBeChecked();
    await expect(checkbox(page, second.record_id)).toBeChecked();
    await expect(tagInput(page)).toHaveValue("waiting behind failed edit");
    expect(requests).toHaveLength(1);

    await patches.dispose();
  }
});

test("Timeline failed selected edits retain authoring and block tag dispatch without hiding controls", async ({
  page,
}, testInfo) => {
  const { first, second } = await seed(page);
  let batches = 0;
  page.on("request", (request) => {
    if (request.url().endsWith("/bulk-mutations")) batches++;
  });
  const patches = await installPatchController(page);
  {
    await checkbox(page, first.record_id).check();
    await checkbox(page, second.record_id).check();
    const raw = "  long retained tag Ω 東京 ".repeat(20);
    await tagInput(page).fill(raw);
    patches.failNextPatch(409, "client_txn_conflict", {
      recordId: first.record_id,
    });
    await editTimelineSummary(
      page,
      first.record_id,
      "Failed edit still selected",
      { outcome: "queued" },
    );
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
    await expect(checkbox(page, first.record_id)).toBeChecked();
    await expect(checkbox(page, first.record_id)).toHaveAccessibleName(
      "Select Timeline record: First selected — 2026-04-01T00:00:00Z",
    );
    await expect(checkbox(page, second.record_id)).toBeChecked();
    await expect(tagInput(page)).toHaveValue(raw);
    const form = page.getByRole("form", {
      name: "Timeline bulk record actions",
    });
    await expect(form).toContainText("needs recovery");
    await expect(
      form.getByRole("button", { name: "Assign tag", exact: true }),
    ).toBeDisabled();
    for (const [width, zoom] of [
      [1440, 1],
      [1024, 1],
      [768, 1],
      [1440, 2],
    ] as const) {
      await viewportSettlesAt(page, { width, height: 900 });
      await page.evaluate((zoom) => {
        document.documentElement.style.zoom = String(zoom);
      }, zoom);
      await tagInput(page).focus();
      await tagInput(page).evaluate((node: HTMLInputElement) =>
        node.setSelectionRange(3, 8, "backward"),
      );
      await settle(page);
      await expect(tagInput(page)).toBeFocused();
      await expect(tagInput(page)).toHaveValue(raw);
      const query = page.getByRole("region", {
        name: "Workbook query and action controls",
      });
      const queryBox = await query.boundingBox(),
        formBox = await tagInput(page).boundingBox();
      expect(
        queryBox && formBox && formBox.y >= queryBox.y + queryBox.height,
      ).toBe(true);
      for (const name of [
        "Find in loaded rows",
        "Clear contents",
        "Open inspector",
        "Add row",
      ])
        await expect(
          query.getByRole("button", { name, exact: true }),
        ).toBeVisible();
      expect(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= window.innerWidth,
        ),
      ).toBe(true);
      await testInfo.attach(`bulk-tag-rejection-${width}-${zoom}`, {
        body: await page.screenshot(),
        contentType: "image/png",
      });
    }
    await page.evaluate(() => {
      document.documentElement.style.zoom = "1";
    });
    await page.getByRole("tab", { name: "Hosts", exact: true }).click();
    await expect(
      page.getByRole("tabpanel", { name: "Hosts", exact: true }),
    ).toBeVisible();
    await page.getByRole("tab", { name: "Timeline", exact: true }).click();
    await expect(tagInput(page)).toHaveValue(raw);
    await expect(checkbox(page, first.record_id)).not.toBeChecked();
    await checkbox(page, first.record_id).check();
    await expect(form).toContainText("needs recovery");
    await expect(
      form.getByRole("button", { name: "Assign tag", exact: true }),
    ).toBeDisabled();
    await tagInput(page).press("Enter");
    await settle(page);
    expect(batches).toBe(0);

    await patches.dispose();
  }
});

test("Timeline bulk selection follows accepted query windows without expansion and prunes lost authority", async ({
  page,
}) => {
  test.setTimeout(240_000);
  const { incident, first, second } = await seed(page);
  const form = page.getByRole("form", { name: "Timeline bulk record actions" });
  const browsing = page.getByRole("group", { name: "Workbook browsing" });
  await checkbox(page, first.record_id).check();
  await checkbox(page, second.record_id).check();
  await tagInput(page).fill("retained across membership");
  const queryPath = `**/api/v1/incidents/${incident}/views/${timelineViewSchemaId}/query`;
  await installOwnedRoute(page, queryPath, (route) => route.abort("failed"));
  await browsing.getByRole("button", { name: "Refresh", exact: true }).click();
  await expect(
    page.locator('[data-grid-data-state="stale_error"]'),
  ).toBeVisible();
  await expect(checkbox(page, first.record_id)).toBeChecked();
  await expect(checkbox(page, second.record_id)).toBeChecked();
  await removeOwnedRoute(page, queryPath);
  await createTimelineFillers(page, incident, "bulk-window", 397, {
    occurredAtStart: "2026-04-02T00:00:00Z",
  });
  await browsing.getByRole("button", { name: "Refresh", exact: true }).click();
  await expectBrowsingStatus(browsing, { rows: 100 });
  await expect(form).toContainText("2 selected");
  for (const count of [200, 300]) {
    await browsing
      .getByRole("button", { name: "Load more", exact: true })
      .click();
    await expectBrowsingStatus(browsing, { rows: count });
    await expect(form).toContainText("2 selected");
  }
  await browsing
    .getByRole("button", { name: "Load more", exact: true })
    .click();
  await expect(form).toContainText("0 selected");
  await expect(tagInput(page)).toHaveValue("retained across membership");
  await browsing
    .getByRole("button", { name: "Earlier rows", exact: true })
    .click();
  await expect(checkbox(page, first.record_id)).not.toBeChecked();
  await checkbox(page, first.record_id).check();
  await checkbox(page, second.record_id).check();
  await patchRecord(page, second.record_id, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: second.row_version,
    client_txn_id: uniqueTxn("bulk-membership-tag"),
    changes: [
      {
        field_key: "timeline.tags",
        action_payload: {
          kind: "collection_actions_v1",
          actions: [{ op: "add_tag", tag_name: "membership" }],
        },
      },
    ],
  });
  await applyFilterChip(
    page,
    timelineViewSchemaId,
    "timeline.tags",
    "membership",
  );
  await expectBrowsingStatus(browsing, { rows: 1 });
  await expect(form).toContainText("1 selected");
  await expect(checkbox(page, second.record_id)).toBeChecked();
  await removeFilterChip(page, timelineViewSchemaId, "timeline.tags");
  await expect(checkbox(page, first.record_id)).not.toBeChecked();
  await expect(checkbox(page, second.record_id)).toBeChecked();
  const lifecycle = await currentLifecycle(page, incident);
  expect(
    (
      await lifecycleAction(page, incident, "closeIncident", {
        client_txn_id: uniqueTxn("bulk-tag-close"),
        base_incident_version: lifecycle.incident_version,
        reason: "Bulk selection authority",
      })
    ).ok,
  ).toBe(true);
  await expect(form).toContainText("0 selected");
  await expect(tagInput(page)).toHaveValue("retained across membership");
  await expect(tagInput(page)).toHaveAttribute("readonly", "");
  await expect(
    form.getByRole("button", { name: "Assign tag", exact: true }),
  ).toBeDisabled();
  await expect(
    page.getByRole("checkbox", {
      name: "Select all loaded records",
      exact: true,
    }),
  ).toHaveCount(0);
});

test("Timeline bulk tag delivery identity and ordinary collection entry remain independent", async ({
  page,
}) => {
  const { incident, first, second } = await seed(page);
  const batches: Record<string, unknown>[] = [];
  page.on("request", (request) => {
    if (request.url().endsWith("/bulk-mutations"))
      batches.push(request.postDataJSON());
  });
  await checkbox(page, first.record_id).check();
  await checkbox(page, second.record_id).check();
  await showTimelineCollectionColumns(page, ["Tags"]);
  await scrollGridTargetIntoView({
    page,
    surface: timelineViewSchemaId,
    targetTestId: relationshipItemsTestId(
      first.record_id,
      "timeline.tags",
      "grid",
    ),
  });
  const cell = page
    .getByRole("group", { name: "Tags collection cell", exact: true })
    .filter({
      has: page.getByTestId(
        relationshipItemsTestId(first.record_id, "timeline.tags", "grid"),
      ),
    });
  await cell
    .getByRole("button", { name: "Add tags token", exact: true })
    .click();
  const collection = page.getByTestId(
    timelineCollectionInputTestId(first.record_id, "timeline.tags", "grid"),
  );
  await collection.fill("ordinary collection tag");
  await collection.press("Enter");
  await expect
    .poll(async () =>
      JSON.stringify(
        (await queryViewRows(page, incident, timelineViewSchemaId)).find(
          (row) => row.record_id === first.record_id,
        )?.cells["timeline.tags"],
      ),
    )
    .toContain("ordinary collection tag");
  await expect(checkbox(page, first.record_id)).toBeChecked();
  await expect(checkbox(page, second.record_id)).toBeChecked();
  await tagInput(page).fill("repeated tag");
  const form = page.getByRole("form", { name: "Timeline bulk record actions" });
  await expect(
    form.getByRole("button", { name: "Assign tag", exact: true }),
  ).toBeEnabled();
  const response = () =>
    page.waitForResponse(
      (response) =>
        response.url().endsWith("/bulk-mutations") &&
        response.request().method() === "POST",
    );
  let accepted = response();
  await form.evaluate((element) => {
    const delivery = new Event("submit", { bubbles: true, cancelable: true });
    element.dispatchEvent(delivery);
    element.dispatchEvent(delivery);
  });
  expect((await accepted).ok()).toBe(true);
  await settle(page);
  expect(batches).toHaveLength(1);
  accepted = response();
  await tagInput(page).press("Enter");
  expect((await accepted).ok()).toBe(true);
  expect(batches).toHaveLength(2);
  expect(batches[0]?.client_txn_id).not.toBe(batches[1]?.client_txn_id);
  await scrollGridCellIntoView({
    page,
    surface: timelineViewSchemaId,
    recordId: first.record_id,
    cellKey: summary,
  });
  await editTimelineSummary(
    page,
    first.record_id,
    "Ordinary scalar after tagging",
    { outcome: "accepted" },
  );
  await expect(checkbox(page, first.record_id)).toBeChecked();
  await expect(checkbox(page, second.record_id)).toBeChecked();
  expect(batches).toHaveLength(2);
  const path = `/api/v1/incidents/${incident}/views/${timelineViewSchemaId}/bulk-mutations`;
  const held = await holdBrowserRequest(page, { method: "POST", path });
  {
    await tagInput(page).fill("partially accepted tag");
    const partialResponse = response();
    await tagInput(page).press("Enter");
    await held.waitForHit;
    const current = (
      await queryViewRows(page, incident, timelineViewSchemaId)
    ).find((row) => row.record_id === first.record_id);
    if (!current) throw new Error("Missing partial conflict target");
    await patchRecord(page, first.record_id, {
      view_schema_id: timelineViewSchemaId,
      base_row_version: current.row_version,
      client_txn_id: uniqueTxn("bulk-partial-conflict"),
      changes: [
        {
          field_key: "timeline.tags",
          action_payload: {
            kind: "collection_actions_v1",
            actions: [{ op: "add_tag", tag_name: "concurrent server tag" }],
          },
        },
      ],
    });
    held.release();
    const partial = await (await partialResponse).json();
    expect(
      partial.data.rows.map((row: { record_id: string }) => row.record_id),
    ).toEqual([second.record_id]);
    expect(partial.data.conflicts).toHaveLength(1);
    expect(partial.data.conflicts[0]).toMatchObject({
      record_id: first.record_id,
      conflict_resolution_class: "collection_review",
    });
    await expect(form).toContainText(
      "A selected record has an edit that needs recovery.",
    );
    await expect(
      form.getByRole("button", { name: "Assign tag", exact: true }),
    ).toBeDisabled();
    await expect(checkbox(page, first.record_id)).toBeChecked();
    await expect(checkbox(page, second.record_id)).toBeChecked();
    await expect(tagInput(page)).toHaveValue("partially accepted tag");
    expect(batches).toHaveLength(3);

    await held.dispose();
  }
});

test("Timeline tag assignment replays the captured attempt and recovers accepted reads without resending", async ({
  page,
}) => {
  const { incident, first, second } = await seed(page);
  const path = `/api/v1/incidents/${incident}/views/${timelineViewSchemaId}/bulk-mutations`;
  const queryPath = `/api/v1/incidents/${incident}/views/${timelineViewSchemaId}/query`;
  const attempts: string[] = [],
    changes: string[] = [];
  const originalHistory = new Map(
    await Promise.all(
      [first, second].map(
        async (row) =>
          [
            row.record_id,
            await fetchRecordHistoryCount(page, row.record_id),
          ] as const,
      ),
    ),
  );
  let failReads = false;
  await installOwnedRoute(page, `**${queryPath}`, async (route) => {
    if (failReads)
      await fulfillOperationError(
        route,
        "queryWorkbookView",
        500,
        "internal_error",
      );
    else await route.continue();
  });
  await installOwnedRoute(page, `**${path}`, async (route) => {
    attempts.push(route.request().postData() ?? "");
    const response = await route.fetch();
    expect(response.status()).toBe(200);
    changes.push((await response.json()).data.change_set_id);
    if (attempts.length === 1) await route.abort("connectionfailed");
    else {
      failReads = true;
      await route.fulfill({ response });
    }
  });
  try {
    await checkbox(page, first.record_id).check();
    await checkbox(page, second.record_id).check();
    await tagInput(page).fill("captured replay tag");
    await tagInput(page).press("Enter");
    await expect(
      page.getByRole("form", { name: "Timeline bulk record actions" }),
    ).toContainText("The outcome of the tag assignment is unknown");
    const acceptedHistory = new Map(
      await Promise.all(
        [first, second].map(
          async (row) =>
            [
              row.record_id,
              await fetchRecordHistoryCount(page, row.record_id),
            ] as const,
        ),
      ),
    );
    for (const row of [first, second])
      expect(acceptedHistory.get(row.record_id)).toBeGreaterThan(
        originalHistory.get(row.record_id) ?? 0,
      );
    await checkbox(page, second.record_id).uncheck();
    await tagInput(page).fill("newer raw tag remains");
    await openRecoveryItem(page, /^Tag assignment ·/);
    await page.getByRole("button", { name: "Send again", exact: true }).click();
    const refresh = page.getByRole("button", {
      name: "Retry refresh",
      exact: true,
    });
    await expect(refresh).toBeVisible();
    await expect(tagInput(page)).toHaveValue("newer raw tag remains");
    await expect(checkbox(page, first.record_id)).toBeChecked();
    await expect(checkbox(page, second.record_id)).not.toBeChecked();
    failReads = false;
    await refresh.click();
    await expect(refresh).toHaveCount(0);
    expect(attempts).toEqual([attempts[0], attempts[0]]);
    expect(changes).toEqual([changes[0], changes[0]]);
    for (const row of [first, second]) {
      expect(await fetchRecordHistoryCount(page, row.record_id)).toBe(
        acceptedHistory.get(row.record_id),
      );
      expect(
        JSON.stringify(
          (await queryViewRows(page, incident, timelineViewSchemaId)).find(
            (value) => value.record_id === row.record_id,
          )?.cells["timeline.tags"],
        ),
      ).toContain("captured replay tag");
    }

    await removeOwnedRoute(page, `**${path}`);
    await removeOwnedRoute(page, `**${queryPath}`);
  } finally {
    failReads = false;
  }
});

test("Timeline bulk tag controls fit density Inspector zoom and text spacing without losing authoring", async ({
  page,
  testActor,
}, testInfo) => {
  test.setTimeout(240_000);
  const preferences = await installVisualPreferences(page, testActor.user_id);
  const raw = "long raw Ω 東京 tag ".repeat(32);
  for (const density of ["compact", "default", "comfortable"] as const) {
    preferences.select(density);
    const { first, second } = await seed(page);
    const close = page.getByTestId(
      workbookInspectorCloseButtonTestId(timelineViewSchemaId),
    );
    await checkbox(page, first.record_id).check();
    await checkbox(page, second.record_id).check();
    await tagInput(page).fill(raw);
    for (const profile of [
      { name: "base", width: 1440, height: 900, inspector: false, zoom: 1 },
      {
        name: "minimum-inspector",
        width: 1440,
        height: 900,
        inspector: true,
        zoom: 1,
        resize: "Home",
      },
      {
        name: "maximum-inspector",
        width: 1440,
        height: 900,
        inspector: true,
        zoom: 1,
        resize: "End",
      },
      { name: "narrow", width: 1024, height: 720, inspector: true, zoom: 1 },
      { name: "compact", width: 768, height: 640, inspector: true, zoom: 1 },
      {
        name: "text-spacing",
        width: 1024,
        height: 720,
        inspector: false,
        zoom: 1,
      },
      {
        name: "supported-zoom",
        width: 2048,
        height: 1440,
        inspector: false,
        zoom: 2,
      },
      { name: "zoom", width: 1440, height: 900, inspector: false, zoom: 2 },
    ]) {
      await viewportSettlesAt(page, {
        width: profile.width,
        height: profile.height,
      });
      await page.evaluate((profile) => {
        document.documentElement.style.zoom = String(profile.zoom);
        document.body.style.letterSpacing =
          profile.name === "text-spacing" ? "0.12em" : "";
        document.body.style.wordSpacing =
          profile.name === "text-spacing" ? "0.16em" : "";
      }, profile);
      if (profile.inspector) await openTimelineInspector(page, first.record_id);
      if (profile.resize)
        await page
          .getByRole("separator", { name: "Resize inspector" })
          .press(profile.resize);
      await tagInput(page).focus();
      await tagInput(page).evaluate((input: HTMLInputElement) =>
        input.setSelectionRange(3, 8, "backward"),
      );
      await settle(page);
      await expect(tagInput(page)).toHaveValue(raw);
      await expect(tagInput(page)).toBeFocused();
      await expect(checkbox(page, first.record_id)).toBeChecked();
      await expect(checkbox(page, second.record_id)).toBeChecked();
      const form = page.getByRole("form", {
        name: "Timeline bulk record actions",
      });
      for (const name of ["Assign tag", "Clear tag draft"])
        await form
          .getByRole("button", { name, exact: true })
          .click({ trial: true });
      const query = page.getByRole("region", {
        name: "Workbook query and action controls",
      });
      if (profile.name !== "zoom") {
        await expect(
          query.getByRole("button", { name: "Saved view", exact: true }),
        ).toBeInViewport();
        // A compact band folds each group behind its disclosure; the keyboard
        // opens a folded group, and its controls then fit the viewport.
        const filters = query.getByRole("button", {
          name: "Filters, 0 active filters",
          exact: true,
        });
        const queryGroup = await openViewBarGroup(page, filters, "Query");
        await expect(filters).toBeInViewport();
        await queryGroup.close();
        const columns = query.getByRole("button", {
          name: "Columns",
          exact: true,
        });
        const viewGroup = await openViewBarGroup(page, columns, "View options");
        await expect(columns).toBeInViewport();
        await viewGroup.close();
      }
      for (const name of ["Find in loaded rows", "Clear contents", "Add row"])
        await expect(
          query.getByRole("button", { name, exact: true }),
        ).toBeInViewport();
      const rect = await page
        .getByTestId(gridShellTestId(timelineViewSchemaId))
        .boundingBox();
      expect(rect?.height).toBeGreaterThan(200);
      expect(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= window.innerWidth,
        ),
      ).toBe(true);
      await testInfo.attach(`bulk-tag-${density}-${profile.name}`, {
        body: await page.screenshot(),
        contentType: "image/png",
      });
      // Only the close control dismisses the Inspector a profile opened; the
      // view-bar disclosures consume their own Escape.
      if (profile.inspector) {
        await close.click();
        await expect(close).toHaveCount(0);
      }
    }
    await page.evaluate(() => {
      document.documentElement.style.zoom = "1";
      document.body.style.letterSpacing = "";
      document.body.style.wordSpacing = "";
    });
  }
});

test("Timeline Manage Tags makes Relationships current without scrolling the grid", async ({
  page,
}) => {
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("TIMELINE-MANAGE-TAGS"),
    "Timeline Manage Tags destination",
  );
  const source = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("timeline-manage-tags"),
    "timeline.activity_synopsis_text": "Manage Tags source",
  });
  await openTimelineSurface(page, incidentId);
  await openTimelineInspector(page, source.record_id);
  const inspector = page.getByTestId(timelineInspectorTestId());
  await expect(
    inspector.locator('[data-inspector-navigation-panel="details"]'),
  ).toHaveAttribute("aria-current", "location");
  const gridScroll = () =>
    page.locator(gridScrollportSelector()).evaluate((element) => ({
      left: element.scrollLeft,
      top: element.scrollTop,
    }));
  const gridScrollBefore = await gridScroll();
  const documentScrollBefore = await page.evaluate(() => window.scrollY);
  const writes: string[] = [];
  page.on("request", (request) => {
    if (
      request.method() === "PATCH" &&
      new URL(request.url()).pathname.endsWith(`/records/${source.record_id}`)
    )
      writes.push(request.url());
  });
  const entry = (field: string) =>
    inspector.getByTestId(
      timelineCollectionInputTestId(source.record_id, field, "inspector"),
    );
  const manage = (name: string) =>
    inspector.getByRole("button", { name: `Manage ${name}`, exact: true });
  const host = entry("timeline.host_refs");
  const identity = entry("timeline.identity_refs");
  const tag = entry("timeline.tags");
  for (const [name, control, previous] of [
    ["Tags", tag, identity],
    ["Identities", identity, host],
    ["Hosts", host, manage("indicator observations")],
    [
      "Attached Evidence",
      inspector.getByRole("button", {
        name: "Attach file to this Timeline record",
        exact: true,
      }),
      inspector.getByRole("button", { name: "Referenced by", exact: true }),
    ],
  ] as const) {
    const evidence = name === "Attached Evidence";
    const panel = evidence ? "evidence" : "relationships";
    const heading = inspector
      .getByTestId(workbookInspectorPanelTestId(timelineViewSchemaId, panel))
      .getByRole("heading", {
        name: evidence ? "Evidence" : name,
        exact: true,
        level: evidence ? 3 : 4,
      });
    if (name === "Tags") await manage(name).click();
    else await manage(name).press(name === "Identities" ? "Space" : "Enter");
    await expect(heading).toBeFocused();
    await expect(heading).toBeInViewport({ ratio: 1 });
    await expectRevealedInInspectorBody(heading);
    await expect(control).toBeEnabled();
    await expect(control).toBeInViewport({ ratio: 1 });
    await expect(
      inspector.locator(`[data-inspector-navigation-panel="${panel}"]`),
    ).toHaveAttribute("aria-current", "location");
    await page.keyboard.press("Shift+Tab");
    await expect(previous).toBeFocused();
    await expect(previous).toBeInViewport({ ratio: 1 });
    expect(await gridScroll()).toEqual(gridScrollBefore);
  }
  // Borrowing focus to inspect another collection must not commit token text.
  await tag.fill("  unfinished tag Ω  ");
  await manage("Hosts").click();
  await expect(inspector.getByRole("heading", { name: "Hosts" })).toBeFocused();
  await manage("Tags").press("Enter");
  await expect(tag).toHaveValue("  unfinished tag Ω  ");
  await expect(tag).toBeInViewport({ ratio: 1 });
  expect(writes).toEqual([]);
  await expect(
    inspector.getByRole("button", { name: "Close inspector" }),
  ).toBeInViewport();
  expect(await page.evaluate(() => window.scrollY)).toBe(documentScrollBefore);
  expect(await gridScroll()).toEqual(gridScrollBefore);
  await manage("Identities").press("Space");
  const identities = inspector.getByRole("heading", { name: "Identities" });
  for (const width of [768, 320, 1280]) {
    await viewportSettlesAt(page, {
      width,
      height: width === 1280 ? 720 : 640,
    });
    await settle(page);
    await expect(identities).toBeFocused();
    await expect(identities).toBeInViewport({ ratio: 1 });
    await expect(identity).toBeInViewport({ ratio: 1 });
    await expect(tag).toHaveValue("  unfinished tag Ω  ");
  }
  expect(writes).toEqual([]);
});
