import {
  scrollGridCellIntoView,
  sortByHeader,
} from "@cartulary/test-utils/grid";
import {
  authTestId,
  gridRowTestId,
  gridRowVersionAttribute,
  gridScrollportSelector,
  gridShellTestId,
  rowCellTestId,
  saveStateTestId,
  timelineScalarEditorTestId,
  workbookConflictControlTestId,
  workbookGridEditorTestId,
} from "@cartulary/ui-contracts";
import {
  decisionsViewSchemaId,
  hostsViewSchemaId,
  identitiesViewSchemaId,
  requireViewContract,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Locator, Page, Request } from "@playwright/test";
import { expect, test } from "./fixtures";
import { applyStorageState } from "./support/auth/browserSession";
import { revokeAllSessions } from "./support/auth/sessions";
import { createIncident } from "./support/incidents/fixtures";
import { createIncidentMemberUser } from "./support/incidents/memberships";
import { responseBarrier } from "./support/runtime/cleanup";
import {
  uniqueEmail,
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { installIncidentSocketMonitor } from "./support/transport/incidentSocket";
import {
  awaitResponseBarrier,
  fulfillOperationError,
  installOwnedRoute,
} from "./support/transport/requestInterception";
import {
  committedGridCell,
  expectCellWriteMarker,
  expectCellWriteSettled,
} from "./support/workbook/cellWriteState";
import {
  createViewRow,
  patchRecord,
  queryViewRows,
} from "./support/workbook/query";
import { openRecoveryItem, recoveryEntry } from "./support/workbook/recovery";
import { observeSaveEvents, saveEvents } from "./support/workbook/saveStatus";

const surfaces = [
  {
    name: "Timeline",
    view: timelineViewSchemaId,
    field: "timeline.activity_synopsis_text",
    identity: null,
    // Spreadsheet entry: Tab moves along the row.
    tab: "another cell of the row",
  },
  {
    name: "Hosts",
    view: hostsViewSchemaId,
    field: "host.display_name",
    identity: "host.hostname",
    // The grid is one tab stop: Tab commits and leaves it.
    tab: "outside the grid",
  },
  {
    name: "Identities",
    view: identitiesViewSchemaId,
    field: "identity.display_name",
    identity: "identity.upn",
    tab: "outside the grid",
  },
] as const;
type Surface = (typeof surfaces)[number];
/** Where a field's cells are; the helpers that drive one cell need no more. */
type CellField = { readonly view: string; readonly field: string };

function required<T>(value: T | undefined): T {
  if (value === undefined) throw new Error("Missing cell departure fixture");
  return value;
}

/** Row values sort in creation order, and every edit keeps its row's prefix. */
async function createRows(page: Page, surface: Surface, count: number) {
  const incident = await createIncident(
    page,
    uniqueIncidentKey("DEPART"),
    "Cell departure evidence",
  );
  const rows = [];
  for (let index = 0; index < count; index += 1)
    rows.push(
      await createViewRow(page, incident, surface.view, {
        client_txn_id: uniqueTxn("departure-row"),
        [surface.field]: `${index} departure`,
        ...(surface.identity === null
          ? {}
          : { [surface.identity]: `departure-${index}.example` }),
      }),
    );
  return { incident, rows, ids: rows.map((row) => row.record_id) };
}

async function openSurface(page: Page, surface: CellField, incident: string) {
  const sockets = installIncidentSocketMonitor(page, incident);
  await page.goto(`/?incident_id=${incident}&view_schema_id=${surface.view}`);
  await sockets.waitForAcceptedSocket();
  await expect(page.getByTestId(gridShellTestId(surface.view))).toBeVisible();
  await sortByHeader(page, surface.view, surface.field);
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
}

async function seed(page: Page, surface: Surface, count = 3) {
  const fixture = await createRows(page, surface, count);
  await openSurface(page, surface, fixture.incident);
  return fixture;
}

const display = (page: Page, surface: CellField, id: string) =>
  page.getByTestId(rowCellTestId(id, surface.field));
const cell = (page: Page, surface: CellField, id: string) =>
  committedGridCell(page, id, surface.field);
const editor = (page: Page, surface: CellField, id: string) =>
  page.getByTestId(
    surface.view === timelineViewSchemaId
      ? timelineScalarEditorTestId({
          recordId: id,
          fieldKey: surface.field,
          surface: "grid",
        })
      : workbookGridEditorTestId(id, surface.field),
  );

async function open(page: Page, surface: CellField, id: string) {
  await scrollGridCellIntoView({
    page,
    surface: surface.view,
    recordId: id,
    cellKey: surface.field,
  });
  await display(page, surface, id).click();
  const input = editor(page, surface, id);
  await expect(input).toBeFocused();
  return input;
}

const address = (target: Locator) =>
  target.evaluate((element) => ({
    row: Number(element.closest('[role="row"]')?.getAttribute("aria-rowindex")),
    column: Number(element.getAttribute("aria-colindex")),
  }));

/** Everything a background outcome is forbidden to change. */
function observe(page: Page) {
  return page.evaluate((selector) => {
    const grid = document.querySelector(selector);
    if (!(grid instanceof HTMLElement))
      throw new Error("Missing grid scrollport");
    const where = (element: Element) =>
      `${element.closest('[role="row"]')?.getAttribute("aria-rowindex")}:${element.getAttribute("aria-colindex")}`;
    const active = document.activeElement;
    const focused = active?.closest('[role="gridcell"]') ?? null;
    return {
      focus:
        focused === null
          ? null
          : {
              cell: where(focused),
              owner: focused === active ? "cell" : "content",
              // A notice arriving above the rows would move this.
              blockStart: Math.round(focused.getBoundingClientRect().top),
            },
      selection: [
        ...grid.querySelectorAll('[role="gridcell"][aria-selected="true"]'),
      ]
        .map(where)
        .sort(),
      editors: grid.querySelectorAll(
        '[data-testid$="-grid-editor"], [data-testid^="grid-editor-"]',
      ).length,
      scroll: [grid.scrollLeft, grid.scrollTop],
    };
  }, gridScrollportSelector());
}

/**
 * Holds every PATCH of one record. Released, it reaches the server, or is
 * answered with a validation rejection the server would give for a value the
 * client cannot produce through an editor.
 */
async function holdPatch(
  page: Page,
  recordId: string,
  answer: "server" | "validation_rejection" = "server",
) {
  const hit = responseBarrier(page);
  const hold = responseBarrier(page);
  let hits = 0;
  const route = await installOwnedRoute(
    page,
    `**/api/v1/records/${recordId}`,
    async (intercepted) => {
      if (intercepted.request().method() !== "PATCH") {
        await intercepted.fallback();
        return;
      }
      hits += 1;
      hit.release();
      if (!(await awaitResponseBarrier(intercepted, hold.promise))) return;
      if (answer === "validation_rejection")
        await fulfillOperationError(
          intercepted,
          "patchRecord",
          400,
          "invalid_mutation_payload",
          { requestId: "cell-departure-rejection" },
        );
      else await intercepted.continue();
    },
    () => {
      hold.cancel();
      hit.cancel();
    },
  );
  return {
    waitForHit: hit.promise,
    release: hold.release,
    hitCount: () => hits,
    dispose: route.dispose,
  };
}

async function savedValue(
  page: Page,
  surface: CellField,
  incident: string,
  id: string,
) {
  const rows = await queryViewRows(page, incident, surface.view);
  return rows.find((row) => row.record_id === id)?.cells[surface.field]?.value;
}

test("Cell departure opens its destination on admission and shows the write as pending on Timeline, Hosts and Identities", async ({
  page,
}) => {
  for (const surface of surfaces) {
    const f = await seed(page, surface);
    const a = required(f.ids[0]),
      b = required(f.ids[1]),
      c = required(f.ids[2]);
    for (const gesture of ["Enter", "Tab", "pointer"] as const) {
      const held = await holdPatch(page, a);
      await scrollGridCellIntoView({
        page,
        surface: surface.view,
        recordId: a,
        cellKey: surface.field,
      });
      const source = await address(cell(page, surface, a));
      const input = await open(page, surface, a);
      const value = `0 departure by ${gesture}`;
      await input.fill(value);
      if (gesture === "pointer") await display(page, surface, c).click();
      else await input.press(gesture);
      // The destination opens while the server still holds its answer.
      await expect(input).toHaveCount(0);
      if (gesture === "pointer")
        await expect(editor(page, surface, c)).toBeFocused();
      else
        await expect
          .poll(async () => {
            const focus = (await observe(page)).focus;
            if (focus === null) return "outside the grid";
            const [row, column] = focus.cell.split(":").map(Number);
            if (row === source.row + 1 && column === source.column)
              return "the cell below";
            if (row === source.row && column !== source.column)
              return "another cell of the row";
            return focus.cell;
          })
          .toBe(gesture === "Enter" ? "the cell below" : surface.tab);
      if (gesture === "Enter")
        await expect(cell(page, surface, b)).toBeFocused();
      // Focus has an owner: the grid did not drop it on the document.
      expect(
        await page.evaluate(
          () =>
            document.activeElement !== null &&
            document.activeElement !== document.body,
        ),
      ).toBe(true);
      await held.waitForHit;
      expect(held.hitCount()).toBe(1);
      // Submitted, shown, and not presented as saved.
      await expectCellWriteMarker(cell(page, surface, a), "pending");
      await expect(display(page, surface, a)).toHaveText(value);
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Syncing");
      expect(await savedValue(page, surface, f.incident, a)).not.toBe(value);
      held.release();
      await expectCellWriteSettled(cell(page, surface, a));
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
      await expect(display(page, surface, a)).toHaveText(value);
      expect(await savedValue(page, surface, f.incident, a)).toBe(value);
      if (gesture === "pointer") {
        // Acceptance leaves the newer editor alone.
        await expect(editor(page, surface, c)).toBeFocused();
        await editor(page, surface, c).press("Escape");
      }
      await held.dispose();
    }
  }
});

test("A rejection released after cell departure marks the cell and moves nothing on Timeline, Hosts and Identities", async ({
  page,
}) => {
  test.setTimeout(240_000);
  for (const surface of surfaces) {
    const label = requireViewContract(surface.view).fieldMap[surface.field]
      ?.label;
    if (label === undefined) throw new Error("Missing field label");
    for (const kind of ["validation", "conflict", "stale_target"] as const) {
      const f = await seed(page, surface, 4);
      const a = required(f.ids[0]),
        b = required(f.ids[1]);
      await observeSaveEvents(page);
      // The stale target is a second write that waits behind the first: its
      // saved value changes before the queue reaches it.
      const rejected = kind === "stale_target" ? b : a;
      const rejectedIndex = kind === "stale_target" ? 1 : 0;
      const draft = `  ${rejectedIndex} departure ${kind} draft  `;
      const peer = `${rejectedIndex} departure peer`;
      const held = await holdPatch(
        page,
        a,
        kind === "validation" ? "validation_rejection" : "server",
      );
      let rejectedDispatches = 0;
      page.on("request", (request) => {
        if (
          kind === "stale_target" &&
          request.method() === "PATCH" &&
          request.url().endsWith(`/records/${b}`)
        )
          rejectedDispatches += 1;
      });
      if (kind === "stale_target") {
        const first = await open(page, surface, a);
        await first.fill("0 departure accepted first");
        await first.press("Enter");
        await expect(cell(page, surface, b)).toBeFocused();
        await held.waitForHit;
      }
      const input = await open(page, surface, rejected);
      await input.fill(draft);
      await input.press("Enter");
      await expect(input).toHaveCount(0);
      await expect(
        cell(page, surface, required(f.ids[rejectedIndex + 1])),
      ).toBeFocused();
      await expectCellWriteMarker(cell(page, surface, rejected), "pending");
      await held.waitForHit;
      if (kind !== "validation") {
        const before = required(f.rows[rejectedIndex]).row_version;
        await patchRecord(page, rejected, {
          view_schema_id: surface.view,
          base_row_version: before,
          client_txn_id: uniqueTxn("departure-peer"),
          changes: [{ field_key: surface.field, value: peer }],
        });
        if (kind === "stale_target")
          // The client learns the peer's value before its own write is
          // dispatched, so the queue stops that write unsent.
          await expect(
            page.getByTestId(gridRowTestId(surface.view, rejected)),
          ).toHaveAttribute(gridRowVersionAttribute, String(before + 1));
      }
      const before = await observe(page);
      expect(before.focus?.owner).toBe("cell");
      expect(before.editors).toBe(0);

      held.release();
      await expectCellWriteMarker(
        cell(page, surface, rejected),
        kind === "conflict" ? "conflicted" : "invalid",
      );
      expect(await observe(page)).toEqual(before);
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
      await expect
        .poll(async () =>
          (await saveEvents(page)).filter(
            (event) => event.priority === "assertive",
          ),
        )
        .toEqual([
          {
            priority: "assertive",
            message: expect.stringMatching(
              new RegExp(`^${label}, .*: edit not saved\\.$`),
            ),
          },
        ]);
      await expect(recoveryEntry(page)).toHaveAccessibleName("Recovery (1)");
      // Later effects of the rejection moved nothing either.
      expect(await observe(page)).toEqual(before);
      if (kind === "stale_target") {
        expect(rejectedDispatches).toBe(0);
        await expectCellWriteSettled(cell(page, surface, a));
      }

      // Activating the marked cell restores the exact draft inline.
      await display(page, surface, rejected).click();
      const restored = editor(page, surface, rejected);
      await expect(restored).toBeFocused();
      await expect(restored).toHaveValue(draft);
      if (kind === "conflict") {
        // Closing the editor resolves nothing: the resolver decides.
        await restored.press("Escape");
        await expectCellWriteMarker(
          cell(page, surface, rejected),
          "conflicted",
        );
        await openRecoveryItem(page, /^Same-field conflict ·/);
        await page
          .getByTestId(workbookConflictControlTestId("keep-saved"))
          .click();
      } else {
        // The rejected value is not sent again: committing it unchanged is
        // refused before admission, so the editor stays and nothing opens.
        await restored.press("Enter");
        await expect(restored).toBeFocused();
        await expect(restored).toHaveValue(draft);
        expect(held.hitCount()).toBe(1);
        expect(rejectedDispatches).toBe(0);
        // Escape withdraws the rejected write.
        await restored.press("Escape");
      }
      await expectCellWriteSettled(cell(page, surface, rejected));
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
      const saved = kind === "validation" ? `${rejectedIndex} departure` : peer;
      await expect(display(page, surface, rejected)).toHaveText(saved);
      expect(await savedValue(page, surface, f.incident, rejected)).toBe(saved);
      await held.dispose();
    }
  }
});

test("A cell in conflict shows the saved value and its editor the draft on Timeline, Hosts and Decisions", async ({
  page,
}) => {
  for (const surface of [
    {
      view: timelineViewSchemaId,
      field: "timeline.activity_synopsis_text",
      cells: {},
    },
    {
      view: hostsViewSchemaId,
      field: "host.display_name",
      cells: { "host.hostname": "conflict.example" },
    },
    {
      view: decisionsViewSchemaId,
      field: "decision.summary",
      cells: {
        "decision.decision_type": "containment",
        "decision.rationale": "Evidence of the saved value",
        "decision.status": "proposed",
      },
    },
  ]) {
    const incident = await createIncident(
      page,
      uniqueIncidentKey("CONFLICT-CELL"),
      "Conflicted cell evidence",
    );
    const row = await createViewRow(page, incident, surface.view, {
      client_txn_id: uniqueTxn("conflict-cell"),
      [surface.field]: "As saved",
      ...surface.cells,
    });
    const id = row.record_id;
    await openSurface(page, surface, incident);
    const held = await holdPatch(page, id);
    const input = await open(page, surface, id);
    await input.fill("My draft");
    await input.press("Enter");
    await held.waitForHit;
    await expectCellWriteMarker(cell(page, surface, id), "pending");
    await expect(display(page, surface, id)).toHaveText("My draft");
    await patchRecord(page, id, {
      view_schema_id: surface.view,
      base_row_version: row.row_version,
      client_txn_id: uniqueTxn("conflict-cell-peer"),
      changes: [{ field_key: surface.field, value: "From a peer" }],
    });
    held.release();
    // The cell keeps the saved value visible; the draft is kept apart from it
    // and comes back with the editor (Design §8.2).
    await expectCellWriteMarker(cell(page, surface, id), "conflicted");
    await expect(display(page, surface, id)).toHaveText("From a peer");
    await display(page, surface, id).click();
    await expect(editor(page, surface, id)).toHaveValue("My draft");
    await editor(page, surface, id).press("Escape");
    await expectCellWriteMarker(cell(page, surface, id), "conflicted");
    await expect(display(page, surface, id)).toHaveText("From a peer");
    await openRecoveryItem(page, /^Same-field conflict ·/);
    await page.getByTestId(workbookConflictControlTestId("keep-saved")).click();
    await expectCellWriteSettled(cell(page, surface, id));
    await expect(display(page, surface, id)).toHaveText("From a peer");
    await held.dispose();
  }
});

test("An editor with nothing changed writes nothing on Timeline, Hosts, Identities and Decisions", async ({
  page,
}) => {
  test.setTimeout(240_000);
  for (const surface of [
    ...surfaces.map((entry) => ({
      view: entry.view,
      field: entry.field,
      cells: (index: number): Record<string, string> =>
        entry.identity === null
          ? {}
          : { [entry.identity]: `unchanged-${index}.example` },
    })),
    {
      view: decisionsViewSchemaId,
      field: "decision.summary",
      cells: (): Record<string, string> => ({
        "decision.decision_type": "containment",
        "decision.rationale": "Evidence of an unchanged cell",
        "decision.status": "proposed",
      }),
    },
  ]) {
    const incident = await createIncident(
      page,
      uniqueIncidentKey("UNCHANGED"),
      "Unchanged editor evidence",
    );
    const rows = [];
    for (const index of [0, 1, 2])
      rows.push(
        await createViewRow(page, incident, surface.view, {
          client_txn_id: uniqueTxn("unchanged-row"),
          [surface.field]: `${index} as saved`,
          ...surface.cells(index),
        }),
      );
    const first = required(rows[0]),
      second = required(rows[1]),
      last = required(rows[2]);
    await openSurface(page, surface, incident);
    const sent: unknown[] = [];
    const count = (request: Request) => {
      if (
        request.method() === "PATCH" &&
        request.url().includes("/api/v1/records/")
      )
        sent.push(request.postDataJSON().changes);
    };
    page.on("request", count);
    const expectUntouched = async (value: string) => {
      await expect(editor(page, surface, first.record_id)).toHaveCount(0);
      await expect(display(page, surface, first.record_id)).toHaveText(value);
      await expectCellWriteSettled(cell(page, surface, first.record_id));
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    };

    // Opened and left: by Enter, by a press on another cell, and after the
    // caret moved.
    await (await open(page, surface, first.record_id)).press("Enter");
    await expect(cell(page, surface, second.record_id)).toBeFocused();
    await expectUntouched("0 as saved");
    await open(page, surface, first.record_id);
    await display(page, surface, last.record_id).click();
    await expect(editor(page, surface, last.record_id)).toBeFocused();
    await expectUntouched("0 as saved");
    await editor(page, surface, last.record_id).press("Escape");
    const moved = await open(page, surface, first.record_id);
    await moved.press("Home");
    await moved.press("Enter");
    await expectUntouched("0 as saved");

    // Typed and taken back: the text is the saved text again.
    const restored = await open(page, surface, first.record_id);
    await restored.press("End");
    await page.keyboard.type("x");
    await expect(restored).toHaveValue("0 as savedx");
    await restored.press("Backspace");
    await restored.press("Enter");
    await expectUntouched("0 as saved");

    // A peer's value arrives under the open editor. Leaving the editor writes
    // nothing over it.
    const row = page.getByTestId(gridRowTestId(surface.view, first.record_id));
    await open(page, surface, first.record_id);
    const peer = await patchRecord(page, first.record_id, {
      view_schema_id: surface.view,
      base_row_version: first.row_version,
      client_txn_id: uniqueTxn("unchanged-peer"),
      changes: [{ field_key: surface.field, value: "0 from a peer" }],
    });
    await expect(row).toHaveAttribute(
      gridRowVersionAttribute,
      String(peer.row_version),
    );
    await editor(page, surface, first.record_id).press("Enter");
    await expectUntouched("0 from a peer");

    // Writes leave in order, so one that had been admitted above would go
    // before this edit.
    const edited = await open(page, surface, first.record_id);
    await edited.fill("0 changed");
    await edited.press("Enter");
    await expect
      .poll(() => savedValue(page, surface, incident, first.record_id))
      .toBe("0 changed");
    expect(sent).toEqual([[{ field_key: surface.field, value: "0 changed" }]]);
    page.off("request", count);
  }
});

test("A write paused for reauthentication stays pending until it is saved on Timeline, Hosts and Identities", async ({
  page,
  sessionTracker,
  testActor,
  testActorRequest,
}) => {
  test.setTimeout(240_000);
  for (const surface of surfaces) {
    const f = await createRows(page, surface, 2);
    const a = required(f.ids[0]),
      b = required(f.ids[1]);
    const member = await createIncidentMemberUser(page, f.incident, {
      display_name: `Cell departure ${surface.name} editor`,
      email: uniqueEmail("cell-departure"),
      initial_password: "CellDeparture1!",
      role: "editor",
      is_deployment_admin: false,
      mfa_required: false,
    });
    const login = (recovery: boolean) =>
      sessionTracker.loginTrackedUser(page, {
        recovery,
        createdBy: "cell-departure",
        email: member.email,
        password: member.initial_password,
        purpose: "Cell departure reauthentication pause",
        userId: member.user_id,
      });
    try {
      await login(false);
      await openSurface(page, surface, f.incident);
      const statuses: number[] = [];
      page.on("response", (response) => {
        if (
          response.request().method() === "PATCH" &&
          response.url().endsWith(`/records/${a}`)
        )
          statuses.push(response.status());
      });
      const value = "0 departure across reauthentication";
      const first = await holdPatch(page, a);
      const input = await open(page, surface, a);
      await input.fill(value);
      await input.press("Enter");
      await expect(cell(page, surface, b)).toBeFocused();
      await expectCellWriteMarker(cell(page, surface, a), "pending");
      await first.waitForHit;

      // The session ends while the write is unanswered.
      await revokeAllSessions(
        testActorRequest,
        member.user_id,
        "Cell departure reauthentication pause",
      );
      await expect(page.getByTestId(authTestId("shell"))).toBeVisible();
      first.release();
      // The server refused it, so nothing was saved.
      await expect.poll(() => statuses).toEqual([401]);
      await first.dispose();

      // After signing in again the same write is sent again. Until the server
      // answers, its cell is pending and the workbook does not claim Saved.
      const replay = await holdPatch(page, a);
      await login(true);
      await expect(
        page.getByTestId(gridShellTestId(surface.view)),
      ).toBeVisible();
      await replay.waitForHit;
      await scrollGridCellIntoView({
        page,
        surface: surface.view,
        recordId: a,
        cellKey: surface.field,
      });
      await expectCellWriteMarker(cell(page, surface, a), "pending");
      await expect(display(page, surface, a)).toHaveText(value);
      await expect(page.getByTestId(saveStateTestId())).not.toHaveText("Saved");
      replay.release();
      await expectCellWriteSettled(cell(page, surface, a));
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
      await expect(display(page, surface, a)).toHaveText(value);
      expect(await savedValue(page, surface, f.incident, a)).toBe(value);
      expect(statuses).toEqual([401, 200]);
      await replay.dispose();
    } finally {
      await applyStorageState(page, testActor.storageState);
    }
  }
});

test("A write whose response never arrives leaves other cells reachable and editable on Timeline, Hosts and Identities", async ({
  page,
}) => {
  for (const surface of surfaces) {
    const f = await seed(page, surface, 4);
    const a = required(f.ids[0]),
      b = required(f.ids[1]),
      c = required(f.ids[2]),
      d = required(f.ids[3]);
    const dispatched: string[] = [];
    page.on("request", (request) => {
      const id = f.ids.find((candidate) =>
        request.url().endsWith(`/records/${candidate}`),
      );
      if (request.method() === "PATCH" && id !== undefined) dispatched.push(id);
    });
    const held = await holdPatch(page, a);
    const first = await open(page, surface, a);
    await first.fill("0 departure unanswered");
    await first.press("Enter");
    await expect(cell(page, surface, b)).toBeFocused();
    await held.waitForHit;

    // Keyboard travel is not blocked by the unanswered write.
    await page.keyboard.press("ArrowDown");
    await expect(cell(page, surface, c)).toBeFocused();
    await page.keyboard.press("ArrowUp");
    await expect(cell(page, surface, b)).toBeFocused();

    // Other cells take edits; each waits its turn behind the first write.
    const second = await open(page, surface, b);
    await second.fill("1 departure behind");
    await second.press("Enter");
    await expect(cell(page, surface, c)).toBeFocused();
    await expectCellWriteMarker(cell(page, surface, b), "pending");
    const third = await open(page, surface, c);
    await third.fill("2 departure behind");
    await third.press("Enter");
    await expect(cell(page, surface, d)).toBeFocused();
    await expectCellWriteMarker(cell(page, surface, c), "pending");

    // The unanswered cell itself reopens on its submitted value.
    const again = await open(page, surface, a);
    await expect(again).toHaveValue("0 departure unanswered");
    await again.fill("0 departure newer");
    await again.press("Enter");
    await expect(cell(page, surface, b)).toBeFocused();
    await expectCellWriteMarker(cell(page, surface, a), "pending");
    await expect(display(page, surface, a)).toHaveText("0 departure newer");
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Syncing");
    expect(dispatched).toEqual([a]);

    held.release();
    for (const [id, value] of [
      [a, "0 departure newer"],
      [b, "1 departure behind"],
      [c, "2 departure behind"],
    ] as const) {
      await expectCellWriteSettled(cell(page, surface, id));
      await expect(display(page, surface, id)).toHaveText(value);
      expect(await savedValue(page, surface, f.incident, id)).toBe(value);
    }
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await expect(cell(page, surface, b)).toBeFocused();
    await held.dispose();
  }
});

test("Alt+Enter adds a line and Shift+Enter moves up in the multiline and one-line editors of Decisions", async ({
  page,
}) => {
  const summary = { view: decisionsViewSchemaId, field: "decision.summary" };
  const rationale = {
    view: decisionsViewSchemaId,
    field: "decision.rationale",
  };
  const incident = await createIncident(
    page,
    uniqueIncidentKey("LINE-KEY"),
    "Editor line break evidence",
  );
  const ids: string[] = [];
  for (const index of [0, 1]) {
    const row = await createViewRow(page, incident, summary.view, {
      client_txn_id: uniqueTxn("line-key-row"),
      "decision.summary": `${index} decision`,
      "decision.decision_type": "containment",
      "decision.status": "proposed",
      "decision.rationale": `reason ${index}`,
    });
    ids.push(row.record_id);
  }
  const above = required(ids[0]),
    below = required(ids[1]);
  await openSurface(page, summary, incident);

  const reason = await open(page, rationale, below);
  await reason.press("Control+End");
  await reason.press("Alt+Enter");
  await expect(reason).toBeFocused();
  await expect(reason).toHaveValue("reason 1\n");
  // The browser entered the line break, so Undo takes it back.
  await reason.press("Control+z");
  await expect(reason).toHaveValue("reason 1");
  await reason.press("Alt+Enter");
  await page.keyboard.type("and why");
  await reason.press("Shift+Enter");
  await expect(cell(page, rationale, above)).toBeFocused();
  await expect(reason).toHaveCount(0);
  await expect
    .poll(() => savedValue(page, rationale, incident, below))
    .toBe("reason 1\nand why");

  // A one-line editor has no line break to add: the chord does nothing.
  const title = await open(page, summary, below);
  await title.press("End");
  await title.press("Alt+Enter");
  await expect(title).toBeFocused();
  await expect(title).toHaveValue("1 decision");
  await page.keyboard.type(", dated");
  await title.press("Shift+Enter");
  await expect(cell(page, summary, above)).toBeFocused();
  await expect
    .poll(() => savedValue(page, summary, incident, below))
    .toBe("1 decision, dated");

  // The first row has none above it: the edit is saved and the cell stays.
  const first = await open(page, rationale, above);
  await first.press("Control+End");
  await page.keyboard.type("!");
  await first.press("Shift+Enter");
  await expect(first).toHaveCount(0);
  await expect(cell(page, rationale, above)).toBeFocused();
  await expect
    .poll(() => savedValue(page, rationale, incident, above))
    .toBe("reason 0!");
});
