import {
  gridDataCellsSelector,
  gridDataRowsSelector,
  gridDraftRowSelector,
  gridRowGutterTestId,
  gridRowTestId,
  gridShellTestId,
  timelineInspectorTestId,
  timelineScalarEditorTestId,
  workbookGridEditorTestId,
} from "@cartulary/ui-contracts";
import {
  findingsViewSchemaId,
  hostsViewSchemaId,
  notesViewSchemaId,
  requireViewContract,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { csrfHeaders } from "./support/auth/browserSession";
import { createIncident } from "./support/incidents/fixtures";
import { apiBase } from "./support/runtime/configuration";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { showTimelineCollectionColumns } from "./support/workbook/collections";
import {
  cellPaints,
  cellTextGeometry,
  committedCellIndicators,
  focusIndicators,
  heldFocus,
  newRowCells,
  newRowPlacement,
  paintedColour,
  paintedTextBox,
  registryColours,
  renderTwoDevicePixelsPerCssPixel,
  textArea,
  textOverflow,
} from "./support/workbook/gridGeometry";
import {
  mountedGridCell,
  semanticGridCell,
} from "./support/workbook/keyboardGrid";
import { createViewRow } from "./support/workbook/query";

const preferencesUrl = `${apiBase}/api/v1/account/preferences`;
// The typed create body names no Findings field; the route accepts them.
const findingSeed: Record<string, string> = {
  "finding.statement": "Hxgy finding",
};
// One run reports every surface and density instead of stopping at the first.
const softly = expect.configure({ soft: true });

async function readPreferences(page: Page) {
  return (await (await page.request.get(preferencesUrl)).json()).data as {
    density_mode: string | null;
    preferences_version: number;
  };
}

async function selectDensity(page: Page, density: string | null) {
  const current = await readPreferences(page);
  const updated = await page.request.put(preferencesUrl, {
    headers: await csrfHeaders(page),
    data: {
      base_preferences_version: current.preferences_version,
      client_txn_id: uniqueTxn("grid-geometry-density"),
      density_mode: density,
    },
  });
  expect(updated.ok()).toBe(true);
}

/**
 * Opens a surface and waits for a row of it. A cell located before its row is
 * mounted is searched for by scrolling, which can leave it under the frozen
 * columns.
 */
async function openSurface(
  page: Page,
  incident: string,
  view: string,
  record: string,
) {
  await page.goto(`/?incident_id=${incident}&view_schema_id=${view}`);
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
  await expect(page.getByTestId(gridRowTestId(view, record))).toHaveCount(1);
}

const editorOf = (page: Page, view: string, record: string, field: string) =>
  page.getByTestId(
    view === timelineViewSchemaId
      ? timelineScalarEditorTestId({
          fieldKey: field,
          recordId: record,
          surface: "grid",
        })
      : workbookGridEditorTestId(record, field),
  );

test("a11y.grid cell text is centred and keeps its position through edit in every density", async ({
  page,
}, testInfo) => {
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await renderTwoDevicePixelsPerCssPixel(page);
  const incident = await createIncident(
    page,
    uniqueIncidentKey("A11YGRIDGEOMETRY"),
    "a11y.grid-geometry cell text position",
  );
  // Each value carries an ascender and a descender, so the painted box spans
  // the whole line in the read state and in the editor.
  const rows = {
    [timelineViewSchemaId]: await createViewRow(
      page,
      incident,
      timelineViewSchemaId,
      {
        client_txn_id: uniqueTxn("grid-geometry-timeline"),
        "timeline.activity_utc_text": "2026-05-31T10:00:00Z",
        "timeline.activity_synopsis_text": "Hxgy synopsis",
        "timeline.device_object_text": "Hxgy device",
      },
    ),
    [hostsViewSchemaId]: await createViewRow(
      page,
      incident,
      hostsViewSchemaId,
      {
        client_txn_id: uniqueTxn("grid-geometry-host"),
        "host.display_name": "Hxgy host",
      },
    ),
    [notesViewSchemaId]: await createViewRow(
      page,
      incident,
      notesViewSchemaId,
      {
        client_txn_id: uniqueTxn("grid-geometry-note"),
        "note.body": "Hxgy body",
        "note.title": "Hxgy note",
      },
    ),
    [findingsViewSchemaId]: await createViewRow(
      page,
      incident,
      findingsViewSchemaId,
      {
        client_txn_id: uniqueTxn("grid-geometry-finding"),
        ...findingSeed,
      },
    ),
  };
  const surfaces = [
    {
      view: timelineViewSchemaId,
      read: "timeline.device_object_text",
      // Every Timeline text field edits in the control that holds line breaks.
      editors: { textarea: "timeline.device_object_text" },
      rowName: "Hxgy synopsis",
    },
    {
      view: hostsViewSchemaId,
      read: "host.display_name",
      editors: { input: "host.display_name" },
      rowName: "Hxgy host",
    },
    {
      view: notesViewSchemaId,
      read: "note.title",
      editors: { textarea: "note.body" },
      rowName: "Hxgy note",
    },
    {
      view: findingsViewSchemaId,
      read: "finding.statement",
      editors: { select: "finding.kind" },
      rowName: "Hxgy finding",
    },
  ];
  const fieldLabel = (view: string, field: string) => {
    const label = requireViewContract(view).fieldMap[field]?.label;
    if (label === undefined) throw new Error(`Missing field ${field}`);
    return label;
  };
  const original = (await readPreferences(page)).density_mode;
  const measurements: Record<string, unknown>[] = [];
  try {
    for (const density of ["compact", "default", "comfortable"]) {
      await selectDensity(page, density);
      for (const surface of surfaces) {
        const record = rows[surface.view]?.record_id;
        if (record === undefined) throw new Error("Missing geometry row");
        await openSurface(page, incident, surface.view, record);
        const where = `${density} ${surface.view}`;

        const data = await cellTextGeometry(
          await mountedGridCell(page, surface.view, record, surface.read),
        );
        const gutter = await cellTextGeometry(
          page.getByTestId(gridRowGutterTestId(surface.view, record)),
        );
        measurements.push({ where, data, gutter });
        expect
          .soft(
            Math.abs(data.above - data.below),
            `${where}: space above ${data.above} and below ${data.below} the data cell text`,
          )
          .toBeLessThanOrEqual(1);
        expect
          .soft(
            Math.abs(gutter.above - gutter.below),
            `${where}: space above ${gutter.above} and below ${gutter.below} the row number`,
          )
          .toBeLessThanOrEqual(1);
        expect
          .soft(
            Math.abs(data.centre - gutter.centre),
            `${where}: data cell text centre ${data.centre} against row number centre ${gutter.centre}`,
          )
          .toBeLessThanOrEqual(0.5);

        for (const [kind, field] of Object.entries(surface.editors)) {
          const display = await mountedGridCell(
            page,
            surface.view,
            record,
            field,
          );
          const area = textArea(await cellTextGeometry(display));
          const read = await paintedTextBox(page, area);
          await display.click();
          const editor = editorOf(page, surface.view, record, field);
          await expect(editor).toBeFocused();
          // On every surface the editor is named by its field and its row's
          // own text, never by an identifier.
          await softly(
            editor,
            `${where} ${kind}: editor name`,
          ).toHaveAccessibleName(
            `${fieldLabel(surface.view, field)}, ${surface.rowName}`,
          );
          expect(
            await editor.evaluate((element) => element.tagName.toLowerCase()),
          ).toBe(kind);
          await editor.evaluate((element) => {
            if (
              element instanceof HTMLInputElement ||
              element instanceof HTMLTextAreaElement
            )
              element.setSelectionRange(0, 0);
          });
          const edit = await paintedTextBox(page, area);
          const indicators = await focusIndicators(page);
          measurements.push({ where, kind, field, read, edit, indicators });
          for (const edge of ["left", "top", "bottom"] as const)
            expect
              .soft(
                Math.abs(edit[edge] - read[edge]),
                `${where} ${kind}: text ${edge} edge at ${read[edge]} read and ${edit[edge]} in the editor`,
              )
              .toBeLessThanOrEqual(0.5);
          expect
            .soft(indicators.length, `${where} ${kind}: a focus indicator`)
            .toBeGreaterThan(0);
          for (const indicator of indicators)
            expect
              .soft(
                indicator.outside,
                `${where} ${kind}: the ${indicator.owner} focus indicator leaves its cell`,
              )
              .toBeLessThanOrEqual(0);
          await editor.press("Escape");
          await expect(editor).toHaveCount(0);
          const active = await focusIndicators(page);
          measurements.push({ where, kind, field, active });
          expect
            .soft(active.length, `${where} ${kind}: an active-cell indicator`)
            .toBeGreaterThan(0);
          for (const indicator of active)
            expect
              .soft(
                indicator.outside,
                `${where} ${kind}: the active-cell indicator leaves its cell`,
              )
              .toBeLessThanOrEqual(0);
        }
      }
    }
  } finally {
    await testInfo.attach("grid-geometry-measurements", {
      body: JSON.stringify(measurements, null, 2),
      contentType: "application/json",
    });
    await selectDensity(page, original);
  }
});

test("a11y.grid boundaries surfaces and overflow follow the design registry", async ({
  page,
}, testInfo) => {
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const incident = await createIncident(
    page,
    uniqueIncidentKey("A11YGRIDBOUNDARY"),
    "a11y.grid-geometry boundaries and surfaces",
  );
  const long = `Overflowing synopsis ${"that keeps going ".repeat(24)}to its end`;
  const timeline = await createViewRow(page, incident, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("grid-boundary-timeline"),
    "timeline.activity_utc_text": "2026-05-31T10:00:00Z",
    "timeline.activity_synopsis_text": long,
  });
  await createViewRow(page, incident, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("grid-boundary-timeline-second"),
    "timeline.activity_utc_text": "2026-05-31T10:05:00Z",
    "timeline.activity_synopsis_text": "Second row",
  });
  const host = await createViewRow(page, incident, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("grid-boundary-host"),
    "host.display_name": "Boundary host",
  });
  const observed: Record<string, unknown>[] = [];
  try {
    for (const [view, record] of [
      [timelineViewSchemaId, timeline.record_id],
      [hostsViewSchemaId, host.record_id],
    ] as const) {
      await openSurface(page, incident, view, record);
      const shell = page.getByTestId(gridShellTestId(view));
      const row = shell.getByTestId(gridRowTestId(view, record));
      await page.mouse.move(0, 0);
      const colours = await registryColours(page, [
        "hairline",
        "hairline-strong",
        "surface-1",
        "surface-2",
        "surface-3",
      ]);
      const cells = row.getByRole("gridcell");
      const paints = await cellPaints(cells);
      const headers = await cellPaints(shell.getByRole("columnheader"));
      observed.push({ view, colours, paints, headers });
      expect(paints.length).toBeGreaterThan(3);

      // Boundaries and the body surface come from the registry, and a cell at
      // rest carries no pattern.
      for (const [index, paint] of paints.entries()) {
        const cell = `${view} cell ${index}`;
        expect
          .soft(paint.inlineEnd, `${cell}: column boundary`)
          .toBe(`1px solid ${colours["hairline-strong"]}`);
        expect
          .soft(paint.blockEnd, `${cell}: row boundary`)
          .toBe(`1px solid ${colours.hairline}`);
        expect
          .soft(paint.background, `${cell}: body surface`)
          .toBe(colours["surface-1"]);
        expect.soft(paint.image, `${cell}: pattern at rest`).toBe("none");
      }
      for (const [index, paint] of headers.entries()) {
        expect
          .soft(paint.blockEnd, `${view} header ${index}: lower boundary`)
          .toBe(`1px solid ${colours["hairline-strong"]}`);
        expect
          .soft(paint.inlineEnd, `${view} header ${index}: column boundary`)
          .toBe(`1px solid ${colours["hairline-strong"]}`);
      }

      // A computed boundary that the page does not paint is no boundary.
      for (const paint of headers.filter((paint) => paint.sample).slice(0, 2))
        expect
          .soft(
            await paintedColour(
              page,
              paint.edges.right - 0.5,
              (paint.edges.top + paint.edges.bottom) / 2,
            ),
            `${view}: painted header column boundary at ${paint.edges.right}`,
          )
          .toBe(colours["hairline-strong"]);
      for (const paint of paints.filter((paint) => paint.sample).slice(0, 3)) {
        const middle = (paint.edges.top + paint.edges.bottom) / 2;
        const centre = (paint.edges.left + paint.edges.right) / 2;
        expect
          .soft(
            await paintedColour(page, paint.edges.right - 0.5, middle),
            `${view}: painted column boundary at ${paint.edges.right}`,
          )
          .toBe(colours["hairline-strong"]);
        expect
          .soft(
            await paintedColour(page, centre, paint.edges.bottom - 0.5),
            `${view}: painted row boundary at ${paint.edges.bottom}`,
          )
          .toBe(colours.hairline);
      }

      await cells.nth(2).hover();
      await softly
        .poll(async () => (await cellPaints(cells.nth(3)))[0]?.background, {
          message: `${view}: row hover surface`,
        })
        .toBe(colours["surface-2"]);
      await page.mouse.move(0, 0);

      // The creation row keeps the column grid: each of its cells draws its
      // column's boundary.
      const draft = shell.locator(gridDraftRowSelector());
      await expect(draft).toHaveCount(1);
      const draftPaints = await cellPaints(draft.getByRole("gridcell"));
      expect(draftPaints.length).toBeGreaterThan(3);
      for (const [index, paint] of draftPaints.entries())
        expect
          .soft(paint.inlineEnd, `${view} draft cell ${index}: column boundary`)
          .toBe(`1px solid ${colours["hairline-strong"]}`);

      if (view !== timelineViewSchemaId) continue;

      // Scrolled sideways, the creation row's frozen cells stay on top of the
      // cells that pass under them, as the frozen cells of a data row do.
      const frozenDraft = await draft.evaluate((element) => {
        const grid = element.closest<HTMLElement>('[role="grid"]');
        if (!grid) return null;
        const start = grid.scrollLeft;
        grid.scrollLeft = start + 200;
        const frozen = [
          ...element.querySelectorAll<HTMLElement>(
            ':scope > [role="gridcell"]',
          ),
        ].filter((cell) => {
          const style = getComputedStyle(cell);
          return (
            style.position === "sticky" &&
            style.insetInlineStart !== "" &&
            style.insetInlineStart !== "auto"
          );
        });
        const covered = frozen.filter((cell) => {
          const rect = cell.getBoundingClientRect();
          const top = document.elementFromPoint(
            rect.left + rect.width / 2,
            rect.top + rect.height / 2,
          );
          return top === null || !cell.contains(top);
        }).length;
        const scrolled = grid.scrollLeft - start;
        grid.scrollLeft = start;
        return { covered, frozen: frozen.length, scrolled };
      });
      observed.push({ view, frozenDraft });
      expect(frozenDraft?.scrolled, "the grid scrolls sideways").toBe(200);
      expect(frozenDraft?.frozen).toBeGreaterThanOrEqual(2);
      expect
        .soft(frozenDraft?.covered, "frozen creation cells under scrolled ones")
        .toBe(0);

      await row.getByRole("checkbox").click();
      await page.mouse.move(0, 0);
      await expect(row).toHaveAttribute("aria-selected", "true");
      await softly
        .poll(async () => (await cellPaints(cells.nth(3)))[0]?.background, {
          message: `${view}: selected row surface`,
        })
        .toBe(colours["surface-3"]);
      await row.getByRole("checkbox").click();
      await expect(row).not.toHaveAttribute("aria-selected", "true");

      // A value wider than its column ends in an ellipsis, and the whole
      // value stays reachable through Inspect value.
      const display = await mountedGridCell(
        page,
        view,
        record,
        "timeline.activity_synopsis_text",
      );
      const overflow = await textOverflow(display);
      observed.push({ view, overflow });
      expect.soft(overflow.clipped, "the long synopsis is clipped").toBe(true);
      expect.soft(overflow.textOverflow).toBe("ellipsis");
      expect.soft(["clip", "hidden"]).toContain(overflow.overflow);
      await display.click();
      const editor = editorOf(
        page,
        view,
        record,
        "timeline.activity_synopsis_text",
      );
      await expect(editor).toBeFocused();
      await editor.press("Escape");
      await page.getByRole("button", { name: "Inspect value" }).click();
      const inspector = page.getByTestId(timelineInspectorTestId());
      await expect(inspector).toBeVisible();
      await expect
        .poll(() =>
          inspector.evaluate((element, value) => {
            if (element.textContent?.includes(value)) return true;
            return [
              ...element.querySelectorAll<
                HTMLInputElement | HTMLTextAreaElement
              >("input, textarea"),
            ].some((field) => field.value === value);
          }, long),
        )
        .toBe(true);
    }
    // Every data cell of a read-only surface is plain: read-only is a marker
    // on focus or hover, not a texture.
    const patterned = (
      await cellPaints(
        page
          .getByTestId(gridShellTestId(hostsViewSchemaId))
          .locator(gridDataCellsSelector()),
      )
    ).filter((paint) => paint.image !== "none");
    expect.soft(patterned, "patterned Hosts cells at rest").toEqual([]);
  } finally {
    await testInfo.attach("grid-boundary-observations", {
      body: JSON.stringify(observed, null, 2),
      contentType: "application/json",
    });
  }
});

test("a11y.grid new row follows the last row and is identified without the caret", async ({
  page,
}, testInfo) => {
  const tall = 900;
  const rows = 20;
  await viewportSettlesAt(page, { width: 1440, height: tall });
  const incident = await createIncident(
    page,
    uniqueIncidentKey("A11YGRIDNEWROW"),
    "a11y.grid-geometry new row",
  );
  // Twenty rows leave room in a tall grid and fill a short one.
  let timeline = "";
  let host = "";
  for (let index = 0; index < rows; index += 1) {
    timeline = (
      await createViewRow(page, incident, timelineViewSchemaId, {
        client_txn_id: uniqueTxn(`grid-new-row-timeline-${index}`),
        "timeline.activity_utc_text": `2026-05-31T10:${String(index).padStart(2, "0")}:00Z`,
        "timeline.device_object_text": `Device ${index}`,
      })
    ).record_id;
    host = (
      await createViewRow(page, incident, hostsViewSchemaId, {
        client_txn_id: uniqueTxn(`grid-new-row-host-${index}`),
        "host.display_name": `New row host ${index}`,
      })
    ).record_id;
  }
  const observed: Record<string, unknown>[] = [];
  try {
    for (const { view, record, field, types } of [
      // Typed text in a Timeline new row starts capture, which moves the
      // editor into a committed row; its empty control is followed instead.
      {
        view: timelineViewSchemaId,
        record: timeline,
        field: "timeline.device_object_text",
        types: false,
      },
      {
        view: hostsViewSchemaId,
        record: host,
        field: "host.display_name",
        types: true,
      },
    ]) {
      await openSurface(page, incident, view, record);
      const shell = page.getByTestId(gridShellTestId(view));
      const newRow = shell.locator(gridDraftRowSelector());
      await expect(newRow).toHaveCount(1);
      await expect(shell.locator(gridDataRowsSelector())).toHaveCount(rows);
      const colours = await registryColours(page, [
        "accent",
        "hairline-strong",
        "ink-subtle",
      ]);

      // Committed rows leave room in the grid: the new row is the next row.
      const resting = await newRowPlacement(shell);
      const height = resting.row.bottom - resting.row.top;
      const room = resting.viewport.bottom - resting.viewport.top;
      expect
        .soft(
          Math.abs(resting.row.top - (resting.lastRowBottom ?? Number.NaN)),
          `${view}: new row top ${resting.row.top} against last row bottom ${resting.lastRowBottom}`,
        )
        .toBeLessThanOrEqual(1);

      // A committed cell is active before the create action runs: the one
      // the new row follows. The new row lies over that row's lower boundary
      // and leaves the cell's indicator whole.
      const column = await semanticGridCell(
        await mountedGridCell(page, view, record, field),
      ).getAttribute("aria-colindex");
      const above = shell
        .locator(gridDataRowsSelector())
        .last()
        .locator(`[role="gridcell"][aria-colindex="${column}"]`);
      await above.click();
      await page.keyboard.press("Escape");
      const before = await committedCellIndicators(shell);
      expect(before, `${view}: an active committed cell`).toHaveLength(1);
      const active = await above.boundingBox();
      if (active === null) throw new Error("The active cell is not rendered");
      for (const inset of [0.5, 1.5])
        expect
          .soft(
            await paintedColour(
              page,
              active.x + active.width / 2,
              active.y + active.height - inset,
            ),
            `${view}: the active cell's indicator ${inset}px above the new row`,
          )
          .toBe(colours.accent);
      // Every column of the row, mounted as the grid scrolls through them:
      // an empty writable cell shows its field label, each label starts at
      // the same inset, and each control lies inside its cell.
      const identified = async (state: string) => {
        const every = await newRowCells(shell, "every");
        const labelled = every.filter((cell) => cell.prompt !== null);
        for (const cell of labelled) {
          expect
            .soft(
              cell.prompt?.text,
              `${view} ${state}, column ${cell.column}: an empty cell shows its field label`,
            )
            .toBe(cell.label);
          expect
            .soft(
              cell.prompt?.colour,
              `${view} ${state}, column ${cell.column}: field label colour`,
            )
            .toBe(colours["ink-subtle"]);
          // The control is named by its field and by the row it starts, so
          // it never shares a saved row's editor name.
          expect
            .soft(
              cell.name,
              `${view} ${state}, column ${cell.column}: the control's name`,
            )
            .toBe(`${cell.label}, new row`);
        }
        const insets = labelled.map((cell) => cell.prompt?.inset ?? Number.NaN);
        expect
          .soft(
            Math.max(...insets) - Math.min(...insets),
            `${view} ${state}: field labels start at one inset from their cells (${labelled
              .map((cell) => `${cell.column}: ${cell.prompt?.inset}`)
              .join(", ")})`,
          )
          .toBeLessThanOrEqual(1);
        for (const cell of every)
          for (const control of cell.controls)
            expect
              .soft(
                control.outside,
                `${view} ${state}, column ${cell.column}: the ${control.tag} leaves its cell`,
              )
              .toBeLessThanOrEqual(0.5);
        return every;
      };
      const every = await identified("as opened");
      await page.getByRole("button", { name: "Add row", exact: true }).click();
      await expect
        .poll(async () => (await heldFocus(page)).inNewRow, {
          message: `${view}: the create action moves focus into the new row`,
        })
        .toBe(true);
      const cells = await newRowCells(shell);
      const writable = cells.filter((cell) => cell.prompt !== null);
      const focused = cells.find((cell) => cell.focused);
      const indicators = await focusIndicators(page);
      const stale = await committedCellIndicators(shell);
      const placed = await newRowPlacement(shell);
      observed.push({
        view,
        colours,
        resting,
        before,
        cells,
        every,
        indicators,
        stale,
        placed,
      });
      expect(
        writable.length,
        `${view}: writable new-row cells`,
      ).toBeGreaterThan(2);
      expect
        .soft(focused?.column, `${view}: focus is in the first writable cell`)
        .toBe(writable[0]?.column);

      // The row is identified by its gutter, its field labels and one focus
      // indicator inside the focused cell.
      const gutter = newRow.getByRole("gridcell", {
        name: "New row",
        exact: true,
      });
      await softly(gutter, `${view}: gutter named New row`).toHaveCount(1);
      await softly(
        gutter.locator("svg").first(),
        `${view}: the gutter shows an icon`,
      ).toBeVisible();
      expect
        .soft(indicators.length, `${view}: the focused cell shows an indicator`)
        .toBeGreaterThan(0);
      for (const indicator of indicators)
        expect
          .soft(
            indicator.outside,
            `${view}: the ${indicator.owner} indicator leaves its cell`,
          )
          .toBeLessThanOrEqual(0);
      expect
        .soft(stale, `${view}: committed cells that keep an indicator`)
        .toEqual([]);
      if (focused !== undefined)
        expect
          .soft(
            focused.edges.top >= placed.viewport.top &&
              focused.edges.bottom <= placed.viewport.bottom &&
              focused.edges.left >= placed.viewport.left &&
              focused.edges.right <= placed.viewport.right,
            `${view}: the focused cell lies inside the scrollport`,
          )
          .toBe(true);
      const patterned = (await cellPaints(newRow.getByRole("gridcell"))).filter(
        (paint) => paint.image !== "none",
      );
      expect.soft(patterned, `${view}: patterned new-row cells`).toEqual([]);
      // The upper boundary is the first line of the row, read at a cell that
      // holds no focus indicator.
      const plain = writable.find((cell) => !cell.focused);
      if (plain === undefined) throw new Error("Every writable cell has focus");
      const boundary = async () =>
        paintedColour(
          page,
          (plain.edges.left + plain.edges.right) / 2,
          (await newRowPlacement(shell)).row.top + 0.5,
        );
      expect
        .soft(await boundary(), `${view}: the new row's upper boundary`)
        .toBe(colours["hairline-strong"]);

      // A grid too short for its rows: the new row keeps to the scrollport's
      // lower edge, and its control keeps focus, text and caret.
      if (types) await page.keyboard.type("Hx");
      const typed = await heldFocus(page, true);
      expect(
        typed,
        `${view}: the control in the new row before the resize`,
      ).toEqual({
        end: types ? 2 : 0,
        inNewRow: true,
        same: true,
        start: types ? 2 : 0,
        value: types ? "Hx" : "",
      });
      const short = Math.round(tall - room + 12 * height);
      await viewportSettlesAt(page, { width: 1440, height: short });
      await expect
        .poll(
          async () => {
            const { row, viewport } = await newRowPlacement(shell);
            return Math.max(
              Math.abs(row.bottom - viewport.bottom),
              viewport.bottom - viewport.top - 13 * height,
            );
          },
          {
            message: `${view}: new row bottom against the scrollport's lower edge at ${short}px`,
          },
        )
        .toBeLessThanOrEqual(1);
      const filled = await heldFocus(page);
      expect
        .soft(filled, `${view}: focus, text and caret once rows fill the grid`)
        .toEqual(typed);
      expect
        .soft(await boundary(), `${view}: the pinned new row's upper boundary`)
        .toBe(colours["hairline-strong"]);

      // A selection, then the grid tall again: the new row returns to the
      // last row with the same control and selection.
      if (types)
        await page.evaluate(() =>
          (document.activeElement as HTMLInputElement).setSelectionRange(0, 1),
        );
      const selected = await heldFocus(page);
      await viewportSettlesAt(page, { width: 1440, height: tall });
      await expect(shell.locator(gridDataRowsSelector())).toHaveCount(rows);
      await expect
        .poll(
          async () => {
            const { lastRowBottom, row, viewport } =
              await newRowPlacement(shell);
            return Math.max(
              Math.abs(row.top - (lastRowBottom ?? Number.NaN)),
              room - (viewport.bottom - viewport.top),
            );
          },
          { message: `${view}: new row top against the last row at ${tall}px` },
        )
        .toBeLessThanOrEqual(1);
      const returned = await heldFocus(page);
      expect
        .soft(
          returned,
          `${view}: focus, text and selection once rows leave room again`,
        )
        .toEqual({ ...typed, start: 0, end: types ? 1 : 0 });
      observed.push({ view, typed, short, filled, selected, returned });
      if (view === timelineViewSchemaId) {
        // Timeline shows its collection columns only when asked to.
        await showTimelineCollectionColumns(page);
        observed.push({
          view,
          collections: await identified("with its collection columns"),
        });
      }
    }
  } finally {
    await testInfo.attach("grid-new-row-observations", {
      body: JSON.stringify(observed, null, 2),
      contentType: "application/json",
    });
  }
});
