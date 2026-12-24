import {
  scrollGridCellIntoView,
  scrollGridTargetIntoView,
} from "@cartulary/test-utils/grid";
import {
  conflictMarkerTestId,
  draftCellTestId,
  gridFieldCellSelector,
  gridRowTestId,
  gridShellTestId,
  rowCellTestId,
  saveStateTestId,
  surfaceTabTestId,
  timelineMutationSubstrateReadyTestId,
  timelineScalarEditorTestId,
  workbookConflictControlTestId,
  workbookConflictLocalValueTestId,
  workbookConflictResolverTestId,
  workbookFocusAnchorTestId,
  workbookInspectorToggleTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import {
  notesViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Locator, Page, TestInfo } from "@playwright/test";
import { admitIRCorpus } from "../../../tools/harness/fixtures/ir-incident.mjs";
import { expect, test } from "./fixtures";
import { gridSavedRows } from "./pages/workbookInspector";
import {
  expectServerTimelineCells,
  installPatchController,
} from "./support/collaboration/replay";
import { currentLifecycle, lifecycleAction } from "./support/incidentLifecycle";
import { createIncident } from "./support/incidents/fixtures";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import {
  holdBrowserRequest,
  installOwnedRoute,
  removeOwnedRoute,
} from "./support/transport/requestInterception";
import { disableWorkbookSockets } from "./support/transport/socketIsolation";
import { activateSemanticGridCell } from "./support/workbook/authoring";
import {
  committedGridCell,
  expectCellWriteMarker,
} from "./support/workbook/cellWriteState";
import {
  createViewRow,
  patchRecord,
  queryViewRows,
} from "./support/workbook/query";
import { openRecoveryItem } from "./support/workbook/recovery";
import { activateCommittedGridCell } from "./support/workbook/rowMutations";

const synopsis = "timeline.activity_synopsis_text";

const source = "timeline.data_source_text";

const raw = "timeline.raw_activity_text";

const originalText = "alpha beta gamma";

async function irClipboardBoundary(page: Page, info: TestInfo, count: number) {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("IR-PASTE"),
    "Clipboard boundary investigation",
  );
  const seed = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("ir-paste-seed"),
    [synopsis]: "Unchanged seed",
    // Keep the representative anchor first under the declared chronological
    // query while the remaining new observations have no activity timestamp.
    "timeline.activity_utc_text": "2026-01-01T00:00:00Z",
  });
  await page.goto(`/?incident_id=${incidentId}`);
  await expect(
    page.getByTestId(timelineMutationSubstrateReadyTestId()),
  ).toBeVisible();
  await scrollGridCellIntoView({
    cellKey: synopsis,
    page,
    recordId: seed.record_id,
    surface: timelineViewSchemaId,
  });
  const anchor = page.getByTestId(rowCellTestId(seed.record_id, synopsis));
  await activateSemanticGridCell(anchor);
  const representative = 'First line\nCafé Café 界\t"quoted"';
  const quote = (value: string) => `"${value.replaceAll('"', '""')}"`;
  let text = Array.from(
    { length: count },
    (_, index) =>
      `${quote(index === 0 ? representative : `Source row ${index + 1}`)}\tIR clipboard`,
  ).join("\n");
  if (count === 1500) {
    const corpus = await admitIRCorpus(info.outputPath("ir-clipboard-inputs"));
    text = corpus.read("ir-incident/v1/timeline.tsv").toString();
  }
  const path = `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/clipboard-paste`;
  let writes = 0;
  page.on("request", (request) => {
    if (request.method() === "POST" && request.url().endsWith(path)) writes++;
  });
  const response =
    count <= 500
      ? page.waitForResponse(
          (value) =>
            value.request().method() === "POST" && value.url().endsWith(path),
        )
      : null;
  await anchor.evaluate((element, content) => {
    const data = new DataTransfer();
    data.setData("text/plain", content);
    element.dispatchEvent(
      new ClipboardEvent("paste", {
        bubbles: true,
        cancelable: true,
        clipboardData: data,
      }),
    );
  }, text);
  if (response) {
    const result = await response;
    expect(result.status()).toBe(200);
    const body = await result.json();
    expect(body.data.rows).toHaveLength(count);
    expect(body.data.rows[0].cells[synopsis].value).toBe(representative);
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await expect(anchor).toHaveText(representative);
    expect(writes).toBe(1);
  } else {
    await expect(
      page.getByRole("alert", { name: "Timeline operation feedback" }),
    ).toHaveText("Paste supports up to 500 rows.");
    await expect(anchor).toHaveText("Unchanged seed");
    expect(
      await queryViewRows(page, incidentId, timelineViewSchemaId),
    ).toHaveLength(1);
    expect(writes).toBe(0);
  }
  await expect(page.getByTestId(workbookFocusAnchorTestId())).toHaveText(
    `${timelineViewSchemaId}:${seed.record_id}:${synopsis}`,
  );
}

test("IR clipboard browser boundary 499 rows", async ({ page }, info) => {
  await irClipboardBoundary(page, info, 499);
});
test("IR clipboard browser boundary 500 rows", async ({ page }, info) => {
  await irClipboardBoundary(page, info, 500);
});
test("IR clipboard browser boundary 501 rows", async ({ page }, info) => {
  await irClipboardBoundary(page, info, 501);
});
test("IR clipboard browser boundary 1500 rows", async ({ page }, info) => {
  await irClipboardBoundary(page, info, 1500);
});

async function seed(page: Page) {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("SCALAR-CLIPBOARD"),
    "Scalar clipboard production evidence",
  );
  const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("scalar-clipboard"),
    [synopsis]: originalText,
    [source]: originalText,
    [raw]: originalText,
  });
  await page.goto(`/?incident_id=${incidentId}`);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  return { incidentId, recordId: row.record_id };
}

async function activate(
  page: Page,
  recordId: string,
  fieldKey: string,
  surface: "grid" | "inspector",
) {
  await scrollGridCellIntoView({
    page,
    surface: timelineViewSchemaId,
    recordId,
    cellKey: fieldKey,
  });
  await page.getByTestId(rowCellTestId(recordId, fieldKey)).click();
  if (surface === "inspector") {
    await page
      .getByTestId(workbookInspectorToggleTestId(timelineViewSchemaId))
      .click();
    await page.locator(`[data-inspector-edit-field="${fieldKey}"]`).click();
  }
  const input = page.getByTestId(
    timelineScalarEditorTestId({ recordId, fieldKey, surface }),
  );
  await expect(input).toBeVisible();
  await input.focus();
  return input;
}

async function selection(
  input: Locator,
  start: number,
  end = start,
  direction: "forward" | "backward" = "forward",
) {
  await input.evaluate(
    (element: HTMLInputElement | HTMLTextAreaElement, range) =>
      element.setSelectionRange(range.start, range.end, range.direction),
    { start, end, direction },
  );
}

async function paste(page: Page, text: string) {
  await page.evaluate((value) => navigator.clipboard.writeText(value), text);
  await page.keyboard.press("Control+v");
}

async function state(input: Locator) {
  return input.evaluate((element: HTMLInputElement | HTMLTextAreaElement) => ({
    value: element.value,
    start: element.selectionStart,
    end: element.selectionEnd,
    direction: element.selectionDirection,
    focused: document.activeElement === element,
    connected: element.isConnected,
    scrollTop: element.scrollTop,
  }));
}

test("Timeline scalar clipboard production characterization", async ({
  page,
}, testInfo) => {
  test.setTimeout(240_000);
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.addInitScript(() => {
    type Fiber = {
      type?: unknown;
      flags: number;
      child?: Fiber;
      sibling?: Fiber;
      memoizedProps?: Record<string, unknown>;
      alternate?: Fiber;
    };
    const probe = {
      commits: 0,
      renders: 0,
      rows: 0,
      columns: 0,
      events: [] as unknown[],
    };
    const observed = window as unknown as {
      scalarClipboardProbe: typeof probe;
      __REACT_DEVTOOLS_GLOBAL_HOOK__: unknown;
    };
    observed.scalarClipboardProbe = probe;
    let previous = new WeakSet<object>();
    observed.__REACT_DEVTOOLS_GLOBAL_HOOK__ = {
      supportsFiber: true,
      inject: () => 1,
      onCommitFiberUnmount: () => {},
      onCommitFiberRoot: (_renderer: number, root: { current: Fiber }) => {
        probe.commits++;
        const current = new WeakSet<object>();
        const visit = (fiber: Fiber | undefined) => {
          if (!fiber) return;
          current.add(fiber);
          if (!previous.has(fiber)) {
            if (typeof fiber.type === "function" && (fiber.flags & 1) !== 0)
              probe.renders++;
            for (const key of ["rows", "columns"] as const)
              if (
                Array.isArray(fiber.memoizedProps?.[key]) &&
                fiber.alternate &&
                fiber.memoizedProps?.[key] !==
                  fiber.alternate.memoizedProps?.[key]
              )
                probe[key]++;
          }
          visit(fiber.child);
          visit(fiber.sibling);
        };
        visit(root.current);
        previous = current;
      },
    };
    for (const type of [
      "copy",
      "cut",
      "paste",
      "beforeinput",
      "input",
      "compositionstart",
      "compositionend",
    ])
      document.addEventListener(
        type,
        (event) => {
          const element = event.target;
          if (
            !(
              element instanceof HTMLInputElement ||
              element instanceof HTMLTextAreaElement
            )
          )
            return;
          setTimeout(() =>
            probe.events.push({
              type,
              inputType: event instanceof InputEvent ? event.inputType : null,
              composing:
                event instanceof InputEvent ? event.isComposing : false,
              prevented: event.defaultPrevented,
              value: element.value,
              start: element.selectionStart,
              end: element.selectionEnd,
            }),
          );
        },
        true,
      );
  });
  const observations: unknown[] = [];
  const requests: { url: string; body: unknown }[] = [];
  page.on("request", (request) => {
    if (
      ["PATCH", "POST"].includes(request.method()) &&
      (/\/records\/[^/]+$/.test(request.url()) ||
        request.url().endsWith("/clipboard-paste"))
    )
      requests.push({ url: request.url(), body: request.postDataJSON() });
  });
  try {
    for (const surface of ["grid", "inspector"] as const) {
      for (const fieldKey of surface === "grid"
        ? [source, synopsis]
        : [raw, synopsis]) {
        const { recordId } = await seed(page);
        const input = await activate(page, recordId, fieldKey, surface);
        const element = await input.elementHandle();
        const initialRequests = requests.length;
        const record = async (
          action: string,
          expected: Record<string, unknown> = {},
        ) => {
          const observation = {
            surface,
            fieldKey,
            action,
            ...(await state(input)),
            clipboard: await page.evaluate(() =>
              navigator.clipboard.readText(),
            ),
            sameElement: await input.evaluate(
              (current, previous) => current === previous,
              element,
            ),
            requests: requests.length,
            work: await page.evaluate(
              () =>
                (window as unknown as { scalarClipboardProbe: unknown })
                  .scalarClipboardProbe,
            ),
          };
          observations.push(observation);
          expect(observation).toMatchObject({
            connected: true,
            focused: true,
            sameElement: true,
            ...expected,
          });
        };
        for (const [name, start, end, direction] of [
          ["partial copy", 6, 10, "forward"],
          ["select-all copy", 0, originalText.length, "forward"],
          ["backward copy", 6, 10, "backward"],
          ["collapsed copy", 6, 6, "forward"],
        ] as const) {
          await selection(input, start, end, direction);
          await page.evaluate(() =>
            navigator.clipboard.writeText("clipboard sentinel"),
          );
          await page.keyboard.press("Control+c");
          await record(name, {
            value: originalText,
            start,
            end,
            direction,
            clipboard:
              name === "collapsed copy"
                ? "clipboard sentinel"
                : name === "select-all copy"
                  ? originalText
                  : "beta",
            requests: initialRequests,
          });
        }
        await selection(input, 6, 10);
        await paste(page, "B🙂");
        await record("middle replacement", {
          value: "alpha B🙂 gamma",
          start: 9,
          end: 9,
        });
        await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
        await record("paste accepted", {
          value: "alpha B🙂 gamma",
          start: 9,
          end: 9,
          requests: initialRequests + (surface === "grid" ? 1 : 0),
        });
        await page.keyboard.type("Z");
        await record("continued typing", {
          value: "alpha B🙂Z gamma",
          start: 10,
          end: 10,
        });
        await page.keyboard.press("Control+z");
        await record("undo typing", {
          value: "alpha B🙂 gamma",
          start: 9,
          end: 9,
        });
        await page.keyboard.press("Control+z");
        await record("undo paste", {
          value: originalText,
          start: 6,
          end: 10,
          requests: initialRequests + (surface === "grid" ? 1 : 0),
        });
        await page.keyboard.press("Control+Shift+z");
        await record("redo paste", { value: "alpha B🙂 gamma" });
        await page.keyboard.press("Control+Shift+z");
        await record("redo typing", {
          value: "alpha B🙂Z gamma",
          requests: initialRequests + (surface === "grid" ? 1 : 0),
        });
        await selection(input, 0, 5, "backward");
        await page.keyboard.press("Control+x");
        await record("cut", {
          value: " B🙂Z gamma",
          clipboard: "alpha",
          start: 0,
          end: 0,
        });
        await selection(input, 0);
        await paste(page, '雪\t"quoted"\r\nline\n');
        // Both fields keep the pasted line breaks; the browser's own paste
        // writes each as a line feed.
        const prefix = '雪\t"quoted"\nline\n';
        await record("beginning delimiters", {
          value: `${prefix} B🙂Z gamma`,
          start: prefix.length,
          end: prefix.length,
        });
        await selection(input, (await input.inputValue()).length);
        await paste(page, " END");
        await record("end paste", { value: `${prefix} B🙂Z gamma END` });
        await input.press(surface === "grid" ? "Enter" : "Control+Enter");
        await expect(page.getByTestId(saveStateTestId())).not.toHaveText(
          "Syncing",
        );
        await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
        await expect
          .poll(() => requests.length)
          .toBe(initialRequests + (surface === "grid" ? 3 : 1));
        expect(
          requests.slice(initialRequests).map((request) => request.body),
        ).toEqual([
          ...(surface === "grid"
            ? [
                expect.objectContaining({
                  changes: [{ field_key: fieldKey, value: "alpha B🙂 gamma" }],
                }),
                expect.objectContaining({
                  changes: [
                    { field_key: fieldKey, value: `${prefix} B🙂Z gamma` },
                  ],
                }),
              ]
            : []),
          expect.objectContaining({
            changes: [
              { field_key: fieldKey, value: `${prefix} B🙂Z gamma END` },
            ],
          }),
        ]);
        observations.push({
          surface,
          fieldKey,
          action: "departure",
          saveState: await page.getByTestId(saveStateTestId()).innerText(),
          feedback: await page.getByRole("alert").allTextContents(),
          requests: requests.length,
        });
      }
    }
  } finally {
    await testInfo.attach("scalar-clipboard-observations", {
      body: JSON.stringify({ observations, requests }, null, 2),
      contentType: "application/json",
    });
  }
});

test("Timeline scalar native paste joins rapid departure and retains rejected drafts", async ({
  page,
}, info) => {
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const observations: unknown[] = [];
  for (const surface of ["grid", "inspector"] as const) {
    for (const departure of ["Enter", "Tab", "blur", "Escape"] as const) {
      const { incidentId, recordId } = await seed(page);
      const input = await activate(page, recordId, synopsis, surface);
      const patches = await installPatchController(page);
      const held = patches.holdNextPatch({ recordId });
      try {
        await selection(input, 6, 10);
        await paste(page, "pasted Ω");
        if (departure === "blur")
          await input.evaluate((element: HTMLElement) => element.blur());
        else await page.keyboard.press(departure);
        let expected = "alpha pasted Ω gamma";
        if (surface === "inspector") {
          expect(patches.calls).toHaveLength(0);
          await expectServerTimelineCells(page, incidentId, recordId, {
            [synopsis]: originalText,
          });
          if (departure === "Escape") {
            await expect(input).toHaveCount(0);
            await page
              .locator(`[data-inspector-edit-field="${synopsis}"]`)
              .click();
            await expect(input).toBeFocused();
            await expect(input).toHaveValue("alpha pasted Ω gamma");
          }
          expected = await input.inputValue();
          await input.press("Control+Enter");
        }
        await held.waitForHit;
        if (
          surface === "grid" &&
          (departure === "Enter" || departure === "Tab")
        ) {
          // The key left on admission; the cell carries the pasted value.
          await expect(input).toHaveCount(0);
          await expectCellWriteMarker(
            committedGridCell(page, recordId, synopsis),
            "pending",
          );
        }
        held.release();
        await held.waitForCompletion;
        await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
        await expectServerTimelineCells(page, incidentId, recordId, {
          [synopsis]: expected,
        });
        expect(patches.calls).toHaveLength(1);
        if (surface === "grid" && departure !== "blur")
          await expect(input).toHaveCount(0);
        observations.push({
          surface,
          departure,
          calls: patches.calls,
          focus: await page.evaluate(() =>
            document.activeElement?.getAttribute("data-testid"),
          ),
        });

        held.release();

        await patches.dispose();
      } finally {
        held.cancel();
      }
    }
    const { recordId } = await seed(page);
    const input = await activate(page, recordId, synopsis, surface);
    const patches = await installPatchController(page);
    patches.failNextPatch(400, "invalid_mutation_payload", { recordId });
    await selection(input, 0, originalText.length);
    await paste(page, "  exact rejected Ω\t\n  ");
    if (surface === "grid") {
      // The paste's own write is rejected while its editor is still attached.
      // Once the rejection has arrived, the editor keeps the exact draft and
      // Tab is refused before admission. A Tab handled before the rejection
      // leaves on admission instead, so the key waits for it.
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
      await input.press("Tab");
    } else {
      await input.press("Control+Enter");
      await expect(
        page
          .locator("[data-inspector-editor-field]")
          .getByRole("alert")
          .first(),
      ).toBeVisible();
    }
    await expect(input).toHaveValue("  exact rejected Ω\t\n  ");
    await input.focus();
    await page.keyboard.press(surface === "grid" ? "Enter" : "Tab");
    expect(patches.calls).toHaveLength(1);
    await expect(input).toHaveValue("  exact rejected Ω\t\n  ");
    observations.push({
      surface,
      rejected: await state(input),
      calls: patches.calls,
    });

    await patches.dispose();
  }
  await info.attach("scalar-paste-departure", {
    body: JSON.stringify(observations, null, 2),
    contentType: "application/json",
  });
});

test("Timeline scalar older receipts preserve newer equal edits and independent surfaces", async ({
  page,
}, info) => {
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const observations: unknown[] = [];
  for (const surface of ["grid", "inspector"] as const) {
    const { incidentId, recordId } = await seed(page);
    const input = await activate(page, recordId, synopsis, surface);
    const element = await input.elementHandle();
    const patches = await installPatchController(page);
    const held = patches.holdNextPatch({ recordId });
    try {
      await selection(input, 0, originalText.length);
      await paste(page, "same paste Ω");
      if (surface === "inspector") await input.press("Control+Enter");
      await held.waitForHit;
      // A later equal-text replacement is newer authoring that the older
      // receipt must leave alone.
      await selection(input, 0, "same paste Ω".length);
      await paste(page, "same paste Ω");
      await page.keyboard.type(" newer");
      const before = await state(input);
      held.release();
      await held.waitForCompletion;
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
      await expect(input).toBeFocused();
      expect(await state(input)).toEqual(before);
      expect(
        await input.evaluate((node, original) => node === original, element),
      ).toBe(true);
      // The newer identical paste is an admitted operation even when the driver
      // can settle it authoritatively without another changed value on the wire.
      const admissions = await page.evaluate(
        () =>
          performance.getEntriesByName(
            "cartulary.workbook.pending_unit_admitted",
          ).length,
      );
      if (surface === "grid") expect(admissions).toBe(2);
      else {
        expect(patches.calls).toHaveLength(1);
        await page.getByRole("button", { name: /Keep draft/ }).click();
      }
      await input.press(surface === "grid" ? "Enter" : "Control+Enter");
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
      await expectServerTimelineCells(page, incidentId, recordId, {
        [synopsis]: "same paste Ω newer",
      });
      observations.push({ surface, before, admissions, calls: patches.calls });

      held.release();

      await patches.dispose();
    } finally {
      held.cancel();
    }
  }

  const { incidentId, recordId } = await seed(page);
  await activate(page, recordId, synopsis, "grid");
  await page
    .getByTestId(workbookInspectorToggleTestId(timelineViewSchemaId))
    .click();
  const grid = await activate(page, recordId, synopsis, "grid");
  const patches = await installPatchController(page);
  const held = patches.holdNextPatch({ recordId });
  try {
    await selection(grid, 0, originalText.length);
    await paste(page, "grid submitted");
    await held.waitForHit;
    await page.keyboard.type(" newer grid");
    await page
      .getByRole("button", { name: "Find in loaded rows", exact: true })
      .click();
    const find = page.getByRole("textbox", {
      name: "Find in loaded rows",
      exact: true,
    });
    await expect(find).toBeFocused();
    await page.locator(`[data-inspector-edit-field="${synopsis}"]`).click();
    const inspector = page.getByTestId(
      timelineScalarEditorTestId({
        recordId,
        fieldKey: synopsis,
        surface: "inspector",
      }),
    );
    await inspector.focus();
    await selection(inspector, 0, (await inspector.inputValue()).length);
    await page.keyboard.type("independent Inspector Ω");
    held.release();
    await held.waitForCompletion;
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await expect(grid).toHaveValue("grid submitted newer grid");
    await expect(inspector).toHaveValue("independent Inspector Ω");
    await expect(inspector).toBeFocused();
    expect(patches.calls).toHaveLength(1);
    await selection(inspector, (await inspector.inputValue()).length);
    await paste(page, " pasted");
    await page.getByRole("button", { name: /Keep draft/ }).click();
    await inspector.press("Control+Enter");
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await expectServerTimelineCells(page, incidentId, recordId, {
      [synopsis]: "independent Inspector Ω pasted",
    });
    await expect(grid).toHaveValue("grid submitted newer grid");
    observations.push({
      independent: {
        grid: await state(grid),
        inspector: await state(inspector),
      },
      calls: patches.calls,
    });

    held.release();

    await patches.dispose();
  } finally {
    held.cancel();
  }
  const detached = await seed(page);
  const detachedInput = await activate(
    page,
    detached.recordId,
    synopsis,
    "grid",
  );
  const detachedPatches = await installPatchController(page);
  const detachedHold = detachedPatches.holdNextPatch({
    recordId: detached.recordId,
  });
  try {
    await selection(detachedInput, 0, originalText.length);
    await paste(page, "accepted while detached");
    await detachedHold.waitForHit;
    await page.keyboard.type(" retained newer");
    await page.getByTestId(surfaceTabTestId(notesViewSchemaId)).click();
    detachedHold.release();
    await detachedHold.waitForCompletion;
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await page.getByTestId(surfaceTabTestId(timelineViewSchemaId)).click();
    const restored = await activate(page, detached.recordId, synopsis, "grid");
    await expect(restored).toHaveValue(
      "accepted while detached retained newer",
    );
    expect(detachedPatches.calls).toHaveLength(1);
    await restored.press("Enter");
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await expectServerTimelineCells(
      page,
      detached.incidentId,
      detached.recordId,
      { [synopsis]: "accepted while detached retained newer" },
    );
    observations.push({ detached: true, calls: detachedPatches.calls });

    detachedHold.release();

    await detachedPatches.dispose();
  } finally {
    detachedHold.cancel();
  }
  await info.attach("scalar-revision-continuity", {
    body: JSON.stringify(observations, null, 2),
    contentType: "application/json",
  });
});

test("Timeline scalar native paste promotes one creation record and preserves current authoring", async ({
  page,
}, info) => {
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const observations: unknown[] = [];
  for (const departure of ["continue", "Enter", "Tab"] as const) {
    const incidentId = await createIncident(
      page,
      uniqueIncidentKey("SCALAR-CAPTURE"),
      "Scalar paste promotion",
    );
    await page.goto(`/?incident_id=${incidentId}`);
    await expect(page.getByTestId(workbookShellReadyTestId())).toBeVisible();
    const draftId = draftCellTestId(synopsis);
    await scrollGridTargetIntoView({
      page,
      surface: timelineViewSchemaId,
      targetTestId: draftId,
    });
    const input = page.getByTestId(draftId);
    await input.focus();
    const held = await holdBrowserRequest(page, {
      method: "POST",
      path: `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/rows`,
    });
    const requests: unknown[] = [];
    const record = (request: import("@playwright/test").Request) => {
      if (
        request.method() === "PATCH" ||
        (request.method() === "POST" && request.url().endsWith("/rows"))
      )
        requests.push({ url: request.url(), body: request.postDataJSON() });
    };
    page.on("request", record);
    try {
      await paste(page, "capture Ω\nsecond");
      if (departure !== "continue") await page.keyboard.press(departure);
      await held.waitForHit;
      if (departure === "continue") {
        await selection(input, 8);
        await page.keyboard.type("new ");
      }
      const before = await state(input);
      held.release();
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
      const rows = await queryViewRows(page, incidentId, timelineViewSchemaId);
      expect(rows).toHaveLength(1);
      const recordId = rows[0]?.record_id;
      if (!recordId) throw new Error("Missing promoted record");
      expect(held.hitCount()).toBe(1);
      if (departure === "continue") {
        const promoted = page.getByTestId(
          timelineScalarEditorTestId({
            recordId,
            fieldKey: synopsis,
            surface: "grid",
          }),
        );
        await expect(promoted).toBeFocused();
        await expect(promoted).toHaveValue(before.value);
        expect(await state(promoted)).toMatchObject({
          start: before.start,
          end: before.end,
        });
        await page.keyboard.type("attached ");
        await promoted.press("Enter");
        await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
        await expectServerTimelineCells(page, incidentId, recordId, {
          [synopsis]: "capture new attached Ω\nsecond",
        });
      } else if (departure === "Enter") {
        // Explicit Enter at the last record intentionally advances to the next
        // capture row. Paste alone above must remain on the promoted record.
        await expect(page.getByTestId(draftId)).toBeFocused();
        await expect(page.getByTestId(draftId)).toHaveValue("");
      } else {
        await expect(page.getByTestId(draftId)).not.toBeFocused();
      }
      expect(
        await queryViewRows(page, incidentId, timelineViewSchemaId),
      ).toHaveLength(1);
      observations.push({
        departure,
        before,
        requests,
        focus: await page.evaluate(() =>
          document.activeElement?.getAttribute("data-testid"),
        ),
      });

      held.release();

      await held.dispose();
    } finally {
      held.cancel();

      page.off("request", record);
    }
  }
  await info.attach("scalar-paste-promotion", {
    body: JSON.stringify(observations, null, 2),
    contentType: "application/json",
  });
});

test("Timeline scalar paste retains multiline scrolling composition and readable copy", async ({
  page,
}, info) => {
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const { incidentId, recordId } = await seed(page);
  const input = await activate(page, recordId, raw, "inspector");
  const patches = await installPatchController(page);
  const held = patches.holdNextPatch({ recordId });
  const cdp = await page.context().newCDPSession(page);
  const element = await input.elementHandle();
  try {
    await selection(input, 0, originalText.length);
    await paste(page, "line Ω\n".repeat(40));
    await input.press("Control+Enter");
    await held.waitForHit;
    await selection(input, 15);
    await cdp.send("Input.imeSetComposition", {
      text: "仮",
      selectionStart: 1,
      selectionEnd: 1,
    });
    await input.evaluate((node: HTMLTextAreaElement) => {
      node.scrollTop = 40;
    });
    const composing = await state(input);
    held.release();
    await held.waitForCompletion;
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    expect(await state(input)).toEqual(composing);
    expect(await input.evaluate((node, old) => node === old, element)).toBe(
      true,
    );
    expect(patches.calls).toHaveLength(1);
    await cdp.send("Input.insertText", { text: "確定" });
    await page.keyboard.type(" continued");
    const completed = await state(input);
    await page.getByRole("button", { name: /Keep draft/ }).click();
    await input.press("Control+Enter");
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await expectServerTimelineCells(page, incidentId, recordId, {
      [raw]: completed.value,
    });
    const lifecycle = await currentLifecycle(page, incidentId);
    expect(
      (
        await lifecycleAction(page, incidentId, "closeIncident", {
          client_txn_id: uniqueTxn("scalar-readonly"),
          base_incident_version: lifecycle.incident_version,
          reason: "Readable scalar copy",
        })
      ).ok,
    ).toBe(true);
    await expect(
      page.getByTestId(gridShellTestId(timelineViewSchemaId)).getByRole("grid"),
    ).toHaveAttribute("aria-readonly", "true");
    await scrollGridCellIntoView({
      page,
      surface: timelineViewSchemaId,
      recordId,
      cellKey: raw,
    });
    const readableCell = page
      .getByTestId(gridRowTestId(timelineViewSchemaId, recordId))
      .locator(gridFieldCellSelector(raw))
      .first();
    await expect(readableCell).toBeVisible();
    await readableCell.click();
    const saved = page
      .locator(`[data-inspector-saved-field="${raw}"] dd > div[id]`)
      .first();
    // Closing the incident may have closed the Inspector; Open inspector only
    // opens, so it shows the selected row's saved fields either way.
    await page
      .getByTestId(workbookInspectorToggleTestId(timelineViewSchemaId))
      .click();
    // RAW source text is already rendered in full; it has no preview expander.
    await expect(saved).toHaveCSS("-webkit-line-clamp", "none");
    await expect(saved).toHaveText(completed.value);
    await saved.evaluate((node) => {
      const range = document.createRange();
      range.selectNodeContents(node);
      const selection = window.getSelection();
      selection?.removeAllRanges();
      selection?.addRange(range);
    });
    await page.keyboard.press("Control+c");
    expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
      completed.value,
    );
    const count = patches.calls.length;
    await page.keyboard.press("Control+x");
    await paste(page, "cannot insert");
    await expect(saved).toHaveText(completed.value);
    expect(patches.calls).toHaveLength(count);
    await info.attach("scalar-composition-readonly", {
      body: JSON.stringify(
        {
          composing,
          completed,
          readonly: await saved.innerText(),
          calls: patches.calls,
        },
        null,
        2,
      ),
      contentType: "application/json",
    });

    held.release();

    await patches.dispose();
  } finally {
    held.cancel();

    await cdp.detach();
  }
});

test("Timeline scalar paste replays captured requests and refreshes accepted writes without resend", async ({
  page,
}, info) => {
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const { incidentId, recordId } = await seed(page);
  const input = await activate(page, recordId, synopsis, "grid");
  const route = `**/api/v1/records/${recordId}`;
  const requests: string[] = [],
    changes: string[] = [];
  await installOwnedRoute(page, route, async (route) => {
    if (route.request().method() !== "PATCH") {
      await route.fallback();
      return;
    }
    requests.push(route.request().postData() ?? "");
    const response = await route.fetch();
    expect(response.ok()).toBe(true);
    changes.push((await response.json()).data.change_set_id);
    if (requests.length === 1) await route.abort("failed");
    else await route.fulfill({ response });
  });
  const query = `**/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/query`;
  {
    await selection(input, 6, 10);
    await paste(page, "captured Ω");
    await expect.poll(() => requests.length).toBe(2);
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    expect(requests[1]).toBe(requests[0]);
    expect(changes[1]).toBe(changes[0]);
    let failedReads = 0;
    await installOwnedRoute(page, query, async (route) => {
      failedReads++;
      await route.abort("failed");
    });
    const refresh = page
      .getByRole("group", { name: "Workbook browsing" })
      .getByRole("button", { name: "Refresh", exact: true });
    await refresh.click();
    await expect(
      page.locator('[data-grid-data-state="stale_error"]'),
    ).toBeVisible();
    expect(failedReads).toBe(1);
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    expect(requests).toHaveLength(2);
    await removeOwnedRoute(page, query);
    await refresh.click();
    await expect(
      page.locator('[data-grid-data-state="stale_error"]'),
    ).toHaveCount(0);
    await expectServerTimelineCells(page, incidentId, recordId, {
      [synopsis]: "alpha captured Ω gamma",
    });
    expect(requests).toHaveLength(2);
    await info.attach("scalar-paste-recovery", {
      body: JSON.stringify({ requests, changes, failedReads }, null, 2),
      contentType: "application/json",
    });

    await removeOwnedRoute(page, query);
    await removeOwnedRoute(page, route);
  }
});

test("pastes 20 rows of two-column TSV starting at an existing Timeline row", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("CLIPBOARD-PASTE"),
    "Workbook inspector workbook-interaction clipboard paste",
  );
  const seed = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("e902-seed"),
    "timeline.activity_synopsis_text": "Workbook inspector paste seed",
  });

  await page.goto(`/?incident_id=${incidentId}`);
  await expect(
    page.getByTestId(timelineMutationSubstrateReadyTestId()),
  ).toBeVisible();

  await scrollGridCellIntoView({
    cellKey: "timeline.activity_synopsis_text",
    page,
    recordId: seed.record_id as string,
    surface: timelineViewSchemaId,
  });
  const seedSummary = page.getByTestId(
    rowCellTestId(seed.record_id as string, "timeline.activity_synopsis_text"),
  );
  await activateSemanticGridCell(seedSummary);
  await expect(page.getByTestId(workbookFocusAnchorTestId())).toHaveText(
    `${timelineViewSchemaId}:${seed.record_id}:timeline.activity_synopsis_text`,
  );

  const pasteRows = Array.from({ length: 20 }, (_, index) => {
    const ordinal = index + 1;
    return [
      `Workbook inspector paste summary ${ordinal}`,
      `workbook_interaction-source-${ordinal}.example.test`,
    ].join("\t");
  });
  const pastePayload = pasteRows.join("\n");

  const pasteResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response
        .url()
        .includes(
          `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/clipboard-paste`,
        ),
  );
  await seedSummary.evaluate((element, text) => {
    const data = new DataTransfer();
    data.setData("text/plain", text);
    element.dispatchEvent(
      new ClipboardEvent("paste", {
        bubbles: true,
        cancelable: true,
        clipboardData: data,
      }),
    );
  }, pastePayload);
  await expect((await pasteResponse).ok()).toBeTruthy();
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  await expect(page.getByTestId(workbookFocusAnchorTestId())).toHaveText(
    `${timelineViewSchemaId}:${seed.record_id}:timeline.activity_synopsis_text`,
  );
  await expect(
    page.getByTestId(
      rowCellTestId(
        seed.record_id as string,
        "timeline.activity_synopsis_text",
      ),
    ),
  ).toHaveText("Workbook inspector paste summary 1");
  await expect(
    page.getByTestId(gridShellTestId(timelineViewSchemaId)),
  ).toBeVisible();

  const rows = await queryViewRows(page, incidentId, timelineViewSchemaId);
  const matchingRows = rows.filter((row) => {
    const cells = row.cells as Record<string, { value: unknown }>;
    return String(
      cells["timeline.activity_synopsis_text"]?.value ?? "",
    ).startsWith("Workbook inspector paste summary ");
  });
  expect(matchingRows).toHaveLength(20);
  const first = matchingRows.find((row) => row.record_id === seed.record_id);
  expect(first).toBeTruthy();
  expect(first?.cells["timeline.activity_synopsis_text"]?.value).toBe(
    "Workbook inspector paste summary 1",
  );
  expect(first?.cells["timeline.data_source_text"]?.value).toBe(
    "workbook_interaction-source-1.example.test",
  );
  expect(first?.cells["timeline.evidence_count"]?.value).toBe(0);
  const twentieth = matchingRows.find((row) => {
    const cells = row.cells as Record<string, { value: unknown }>;
    return (
      cells["timeline.activity_synopsis_text"]?.value ===
      "Workbook inspector paste summary 20"
    );
  });
  expect(twentieth).toBeTruthy();
  expect(twentieth?.cells["timeline.data_source_text"]?.value).toBe(
    "workbook_interaction-source-20.example.test",
  );
  expect(twentieth?.cells["timeline.evidence_count"]?.value).toBe(0);
});

test("groups paste conflicts and preserves selection continuity", async ({
  page,
}) => {
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("CLIPBOARD-CONFLICT"),
    "Workbook inspector workbook-interaction grouped paste conflicts",
  );
  const first = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("e902-conflict-first"),
    "timeline.activity_synopsis_text": "Workbook inspector conflict first base",
  });
  const second = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("e902-conflict-second"),
    "timeline.activity_synopsis_text":
      "Workbook inspector conflict second base",
  });

  await disableWorkbookSockets(page);
  await page.goto(`/?incident_id=${incidentId}`);
  await expect(
    page.getByTestId(timelineMutationSubstrateReadyTestId()),
  ).toBeVisible();

  await expect(gridSavedRows(page, timelineViewSchemaId)).toHaveCount(2);

  const visibleTimelineRecordIds = (
    await gridSavedRows(page, timelineViewSchemaId).evaluateAll((rows) =>
      rows.map((row) => row.getAttribute("data-grid-record-id") ?? ""),
    )
  ).filter(
    (recordId) => recordId === first.record_id || recordId === second.record_id,
  );
  expect(visibleTimelineRecordIds).toHaveLength(2);
  const pasteStartRecordId = visibleTimelineRecordIds[0];
  const pasteNextRecordId = visibleTimelineRecordIds[1];
  if (pasteStartRecordId === undefined || pasteNextRecordId === undefined) {
    throw new Error("expected two visible Timeline records for grouped paste");
  }
  const pasteTextByRecordId = new Map([
    [first.record_id as string, "Workbook inspector client first"],
    [second.record_id as string, "Workbook inspector client second"],
  ]);
  const pasteStartText = pasteTextByRecordId.get(pasteStartRecordId);
  const pasteNextText = pasteTextByRecordId.get(pasteNextRecordId);
  if (pasteStartText === undefined || pasteNextText === undefined) {
    throw new Error("visible Timeline record did not match paste text map");
  }

  const pasteStartSummary = page.getByTestId(
    rowCellTestId(
      pasteStartRecordId as string,
      "timeline.activity_synopsis_text",
    ),
  );
  await scrollGridCellIntoView({
    cellKey: "timeline.activity_synopsis_text",
    page,
    recordId: pasteStartRecordId as string,
    surface: timelineViewSchemaId,
  });
  const pasteStartGridCell = pasteStartSummary.locator(
    "xpath=ancestor::*[@role='gridcell'][1]",
  );
  await activateCommittedGridCell(pasteStartGridCell);
  await expect(page.getByTestId(workbookFocusAnchorTestId())).toHaveText(
    `${timelineViewSchemaId}:${pasteStartRecordId}:timeline.activity_synopsis_text`,
  );

  await patchRecord(page, first.record_id as string, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: first.row_version,
    client_txn_id: uniqueTxn("e902-conflict-first-server"),
    changes: [
      {
        field_key: "timeline.activity_synopsis_text",
        value: "Workbook inspector server first",
      },
    ],
  });
  await patchRecord(page, second.record_id as string, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: second.row_version,
    client_txn_id: uniqueTxn("e902-conflict-second-server"),
    changes: [
      {
        field_key: "timeline.activity_synopsis_text",
        value: "Workbook inspector server second",
      },
    ],
  });

  const pasteResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      response
        .url()
        .includes(
          `/api/v1/incidents/${incidentId}/views/${timelineViewSchemaId}/clipboard-paste`,
        ),
  );
  await pasteStartSummary.evaluate(
    (element, pasteLines) => {
      const data = new DataTransfer();
      data.setData("text/plain", pasteLines.join("\n"));
      element.dispatchEvent(
        new ClipboardEvent("paste", {
          bubbles: true,
          cancelable: true,
          clipboardData: data,
        }),
      );
    },
    [pasteStartText, pasteNextText, "Workbook inspector conflict create"],
  );
  await expect((await pasteResponse).ok()).toBeTruthy();

  await expect(
    page.getByTestId(gridShellTestId(timelineViewSchemaId)),
  ).toBeVisible();
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
  await expect(page.getByTestId(workbookFocusAnchorTestId())).toHaveText(
    `${timelineViewSchemaId}:${pasteStartRecordId}:timeline.activity_synopsis_text`,
  );
  await page
    .getByTestId(
      rowCellTestId(
        pasteStartRecordId as string,
        "timeline.activity_synopsis_text",
      ),
    )
    .scrollIntoViewIfNeeded();
  await expect(
    page.getByTestId(
      conflictMarkerTestId(
        pasteStartRecordId as string,
        "timeline.activity_synopsis_text",
      ),
    ),
  ).toBeVisible();
  await page
    .getByTestId(
      rowCellTestId(
        pasteNextRecordId as string,
        "timeline.activity_synopsis_text",
      ),
    )
    .scrollIntoViewIfNeeded();
  await expect(
    page.getByTestId(
      conflictMarkerTestId(
        pasteNextRecordId as string,
        "timeline.activity_synopsis_text",
      ),
    ),
  ).toBeVisible();
  await openRecoveryItem(page, /^Paste · Timeline$/);
  await expect(
    page.getByTestId(workbookConflictControlTestId("paste-navigator")),
  ).toBeVisible();
  await expect(
    page.getByTestId(workbookConflictControlTestId("paste-position")),
  ).toHaveText("1 of 2");
  await expect(
    page.getByTestId(workbookConflictLocalValueTestId()),
  ).toHaveValue(pasteStartText);
  await page.getByTestId(workbookConflictControlTestId("paste-next")).click();
  await expect(
    page.getByTestId(workbookConflictControlTestId("paste-position")),
  ).toHaveText("2 of 2");
  await expect(
    page.getByTestId(workbookConflictLocalValueTestId()),
  ).toHaveValue(pasteNextText);
  await page.getByTestId(workbookConflictControlTestId("close")).click();
  await expect(page.getByTestId(workbookConflictResolverTestId())).toHaveCount(
    0,
  );
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
});
