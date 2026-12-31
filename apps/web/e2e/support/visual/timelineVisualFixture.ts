import type {
  CreateViewRowRequest,
  ViewRow,
} from "@cartulary/protocol-ts/http";
import {
  dataTestIdSelector,
  gridSavedRowsSelector,
  gridShellTestId,
  rowCellTestId,
} from "@cartulary/ui-contracts";
import { timelineViewSchemaId } from "@cartulary/view-contracts";
import {
  expect,
  type Locator,
  type Page,
  type TestInfo,
  test,
} from "@playwright/test";
import {
  timelineExpectations,
  timelineRecipe,
  timelineRows,
  verifyTimelineInvestigation,
} from "../../../../../tools/harness/fixtures/timeline-investigation/index.mjs";
import { uniqueIncidentKey } from "../runtime/fixtureIdentity";
import { seedVisualTimelineInvestigation } from "../timeline/timelineInvestigation";
import { timelineScenarioFields } from "../timeline/timelineScenarioFields";
import { createViewRow } from "../workbook/query";
import {
  requireTimelineDataProfile,
  timelineDataProfiles,
} from "./timelineDataProfiles";

type Investigation = Awaited<
  ReturnType<typeof seedVisualTimelineInvestigation>
>;
type Investigations = Map<
  string,
  { fixture: Investigation; scenarioRows: Map<string, ViewRow> }
>;
const scopes = new WeakMap<TestInfo, Investigations>();
function investigations(): Investigations {
  const info = test.info();
  let scope = scopes.get(info);
  if (!scope) {
    scope = new Map();
    scopes.set(info, scope);
  }
  return scope;
}

export function registerTimelineVisualFixture(fixture: Investigation) {
  if (investigations().has(fixture.incidentId))
    throw new Error("Duplicate Timeline visual incident");
  investigations().set(fixture.incidentId, {
    fixture,
    scenarioRows: new Map(),
  });
  return fixture;
}

export async function createRichTimelineIncident(
  page: Page,
  key: string,
  title: string,
) {
  const fixture = registerTimelineVisualFixture(
    await seedVisualTimelineInvestigation(page, {
      continuationCount: 0,
      incident: { key, title },
    }),
  );
  return fixture.incidentId;
}

export function visualTimelineRecord(incidentId: string, key: string) {
  const fixture = investigations().get(incidentId)?.fixture;
  const row = fixture?.rows.find(
    (row) => row.record_id === fixture.recordId(key),
  );
  if (!row) throw new Error(`Missing investigation record ${key}`);
  return row;
}

export async function createRichTimelineSource(
  page: Page,
  key: string,
  fields: CreateViewRowRequest,
) {
  const incidentId = await createRichTimelineIncident(
    page,
    uniqueIncidentKey("VISUAL-SOURCE"),
    "Service-account investigation",
  );
  const source = await createVisualTimelineRow(page, incidentId, key, fields);
  return { incidentId, source };
}

export async function createVisualTimelineRow(
  page: Page,
  incidentId: string,
  semanticKey: string,
  payload: CreateViewRowRequest,
) {
  const state = investigations().get(incidentId);
  if (!state)
    throw new Error(
      "Timeline scenario row requires an admitted rich investigation",
    );
  if (
    state.scenarioRows.has(semanticKey) ||
    state.fixture.mapping.has(semanticKey)
  )
    throw new Error(`Duplicate visual semantic key ${semanticKey}`);
  const fields = timelineScenarioFields(payload, state.scenarioRows.size);
  const row = await createViewRow(
    page,
    incidentId,
    timelineViewSchemaId,
    fields,
  );
  for (const field of timelineExpectations.fields.source)
    expect(row.cells[field]?.value, `scenario ${semanticKey}/${field}`).toBe(
      fields[field],
    );
  state.scenarioRows.set(semanticKey, row);
  return row;
}

/** Query before fault installation, and once after the scenario releases its faults. */
export async function verifyTimelineVisualCores() {
  try {
    for (const { fixture, scenarioRows } of investigations().values()) {
      const rows = await fixture.readRows();
      const ids = new Set(
        timelineRecipe.rows.map((row) => fixture.recordId(row.key)),
      );
      verifyTimelineInvestigation({
        authored: timelineRows(timelineRecipe, 0),
        rows: rows.filter((row) => ids.has(row.record_id)),
        mapping: fixture.mapping,
      });
      expect(rows).toHaveLength(
        fixture.outcomes.total_rows + scenarioRows.size,
      );
    }
  } finally {
    scopes.delete(test.info());
  }
}

/** Read only the retained UI here: intentional request failures must remain undisturbed. */
export async function verifyTimelineCaptureData(
  page: Page,
  name: string,
  scope?: Locator,
) {
  const grid = page.getByTestId(gridShellTestId(timelineViewSchemaId));
  if (!timelineDataProfiles.captures[name]) {
    // A capture that shows the Timeline grid declares its data profile.
    const capturedGrid = scope
      ? scope
          .and(grid)
          .or(scope.getByTestId(gridShellTestId(timelineViewSchemaId)))
      : grid;
    await expect(
      capturedGrid,
      `Undeclared Timeline capture data profile: ${name}`,
    ).toHaveCount(0);
    return null;
  }
  const profile = requireTimelineDataProfile(name);
  const saved = grid.locator(gridSavedRowsSelector());
  if (profile.kind === "empty") {
    await expect(saved).toHaveCount(0);
    return { ...profile, core_rows: 0 };
  }
  if (profile.kind === "sparse") {
    // The shared sparse reading/geometry specimen intentionally has one saved row.
    await expect(saved).toHaveCount(1);
    return { ...profile, core_rows: 0 };
  }
  const incidentId = new URL(page.url()).searchParams.get("incident_id");
  const state = incidentId ? investigations().get(incidentId) : undefined;
  if (!state)
    throw new Error(`Capture ${name} has no verified rich Timeline fixture`);
  // The capture's geometry decides which rows the grid renders; every
  // rendered source cell shows its seeded value.
  const sourceCells = state.fixture.rows.flatMap((row) =>
    timelineExpectations.fields.source.map((field) => ({
      selector: dataTestIdSelector(rowCellTestId(row.record_id, field)),
      expected: normalizeCellText(String(row.cells[field]?.value)),
      label: `${row.record_id}/${field}`,
    })),
  );
  const selectors = sourceCells.map(({ selector }) => selector);
  await expect
    .poll(
      async () => {
        // One call reads every cell, so the poll's limit times the page and
        // not the calls.
        const shown = await page.evaluate(
          (selectors) =>
            selectors.map((selector) =>
              Array.from(
                document.querySelectorAll(selector),
                (cell) => cell.textContent ?? "",
              ),
            ),
          selectors,
        );
        return sourceCells.flatMap(({ expected, label }, index) =>
          (shown[index] ?? [])
            .filter((text) => normalizeCellText(text) !== expected)
            .map(() => label),
        );
      },
      { message: `Capture ${name} renders its seeded Timeline cells` },
    )
    .toEqual([]);
  return {
    ...profile,
    dataset_id: state.fixture.outcomes.dataset_id,
    content_revision: state.fixture.outcomes.content_revision,
    core_rows: 12,
    seeded_rows: state.fixture.outcomes.total_rows + state.scenarioRows.size,
  };
}

/** The whitespace normalization toHaveText applies to a string expectation. */
function normalizeCellText(text: string) {
  return text
    .replace(/\u200b/gu, "")
    .trim()
    .replace(/\s+/gu, " ");
}
