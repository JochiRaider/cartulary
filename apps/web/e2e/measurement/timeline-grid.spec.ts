import { scrollGridTargetIntoView } from "@cartulary/test-utils/grid";
import {
  cartularyLargeGridFixture,
  gridSortHeaderTestId,
  rowCellTestId,
  saveStateTestId,
  timelineInspectorTestId,
  timelineMutationSubstrateReadyTestId,
  timelineScalarEditorTestId,
} from "@cartulary/ui-contracts";
import type { Locator, Page, TestInfo } from "@playwright/test";
import type { FixtureActorCredentials } from "../support/auth/sessions";
import {
  type Ac043Snapshot,
  type Ac043TrafficDriver,
  prepareAc043Snapshot,
  startAc043SnapshotTraffic,
} from "../support/performance/ac043Snapshot";
import { uniqueTxn } from "../support/runtime/fixtureIdentity";
import {
  activateCommittedGridCell,
  openTimelineInspector,
} from "../support/workbook/rowMutations";
import { expect, test } from "./fixtures";
import { installBlankRowDiagnostics } from "./mainThreadDiagnostics";
import {
  ac043FixtureDigest,
  attachMeasurementObservation,
  type BlankRowCreatePredicateId,
  interactiveMeasurementSamplePolicy,
  type MeasurementSample,
  measureBlankRowCreate,
  measureFocusEdit,
  measureSelectionDown,
  measureTypingAck,
  performancePredicate,
  recordOpenFixtureProfileId,
  type TypingAckPredicateId,
} from "./timingSupport";

test.describe.configure({ mode: "serial", timeout: 30 * 60 * 1_000 });

type PreparedMeasurement = {
  snapshot: Ac043Snapshot;
  fixtureDigest: string;
  incidentId: string;
  visibleRecordIds: readonly [string, string];
};

/**
 * The Record-open predicates of Core 04 AC-627 run in the runtime that claims
 * every profile, on its large-grid snapshot, with Record open on Details for
 * the first visible row. AC-632 repeats them with the Referenced by region
 * expanded and its listing shown. Opening Record and expanding the region are
 * setup, never part of a sample.
 */
type RecordState = "closed" | "open" | "open_referenced_by_expanded";

function recordState(predicateId: string): RecordState {
  if (predicateId.endsWith(".record_open_referenced_by_expanded.v1"))
    return "open_referenced_by_expanded";
  return predicateId.endsWith(".record_open.v1") ? "open" : "closed";
}

async function prepareMeasurement(
  page: Page,
  testActor: FixtureActorCredentials,
  record: RecordState = "closed",
): Promise<PreparedMeasurement> {
  const recordOpen = record !== "closed";
  const snapshot = await prepareAc043Snapshot(
    page,
    testActor,
    recordOpen ? { fixtureProfileId: recordOpenFixtureProfileId } : {},
  );
  const incidentId = snapshot.incidentId;
  await page.goto(`/?incident_id=${incidentId}`);
  await expect(
    page.getByTestId(timelineMutationSubstrateReadyTestId()),
  ).toBeVisible();
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  await scrollGridTargetIntoView({
    page,
    surface: "cartulary.view.timeline.v2",
    targetTestId: gridSortHeaderTestId(
      "cartulary.view.timeline.v2",
      "timeline.activity_synopsis_text",
    ),
    timeoutMs: 10_000,
  });
  const visibleRecordIds = await page
    .locator("[data-grid-record-id]")
    .evaluateAll((rows) =>
      Array.from(
        new Set(
          rows
            .map((row) => row.getAttribute("data-grid-record-id") ?? "")
            .filter((recordId) => recordId !== ""),
        ),
      ).slice(0, 2),
    );
  if (visibleRecordIds.length !== 2) {
    throw new Error(
      "AC-043 fixture did not expose two deterministic Timeline rows",
    );
  }
  if (recordOpen) {
    const inspected = visibleRecordIds[0] as string;
    await openTimelineInspector(page, inspected);
    const inspector = page.getByTestId(timelineInspectorTestId());
    await expect(inspector).toBeVisible();
    await expect(inspector).toHaveAttribute("data-record-id", inspected);
    // Details is the first section: Record opens on it.
    await expect(
      inspector.getByRole("button", { name: "Details", exact: true }).first(),
    ).toBeVisible();
    if (record === "open_referenced_by_expanded") {
      const disclosure = inspector.getByRole("button", {
        name: "Referenced by",
        exact: true,
      });
      await disclosure.click();
      await expect(disclosure).toHaveAttribute("aria-expanded", "true");
      await expect(
        inspector.locator('[data-record-references-state="ready"]'),
      ).toBeVisible();
    }
  }
  return {
    snapshot,
    fixtureDigest: ac043FixtureDigest(),
    incidentId,
    visibleRecordIds: [
      visibleRecordIds[0] as string,
      visibleRecordIds[1] as string,
    ],
  };
}

function semanticGridCell(content: Locator) {
  return content.locator("xpath=ancestor::*[@role='gridcell'][1]");
}

async function activateSemanticGridCell(content: Locator) {
  await expect(content).toBeVisible({ timeout: 10_000 });
  const cell = semanticGridCell(content);
  await activateCommittedGridCell(cell);
}

async function attachObservation(
  testInfo: TestInfo,
  input: {
    fixtureDigest: string;
    predicateId: Parameters<typeof performancePredicate>[0];
    samples: MeasurementSample[];
  },
) {
  return attachMeasurementObservation(testInfo, input);
}

function assertObservation(
  summary: Awaited<ReturnType<typeof attachMeasurementObservation>>,
  predicateId: Parameters<typeof performancePredicate>[0],
) {
  const predicate = performancePredicate(predicateId);
  expect(summary.outcome).toBe("passed");
  expect(summary.statistics.p95_ms).not.toBeNull();
  expect(summary.statistics.p95_ms as number).toBeLessThanOrEqual(
    predicate.thresholdMs,
  );
}

test("measures paint-qualified Timeline summary ArrowDown selection within AC-043", async ({
  browserScope,
  page,
  sessionTracker,
  testActor,
}, testInfo) => {
  const samples: MeasurementSample[] = [];
  const fixtureDigest = ac043FixtureDigest();
  let attached = false;
  let traffic: Ac043TrafficDriver | null = null;
  try {
    const prepared =
      await test.step("validate the sealed supported-envelope snapshot", () =>
        prepareMeasurement(page, testActor));
    const [fromRecordId, toRecordId] = prepared.visibleRecordIds;
    const excluded = new Set(prepared.visibleRecordIds);
    traffic =
      await test.step("establish and qualify 25-session background traffic", () =>
        startAc043SnapshotTraffic(
          browserScope,
          sessionTracker,
          prepared.incidentId,
          prepared.snapshot.timelineRows.filter(
            (row) => !excluded.has(row.record_id),
          ),
          prepared.snapshot.runtime.backgroundAccounts,
          "perf.timeline_summary_selection_down.v1",
        ));
    expect(traffic.sessionCount).toBe(
      cartularyLargeGridFixture.analystSessions,
    );
    expect(traffic.updatesPerSecond).toBe(
      cartularyLargeGridFixture.backgroundUpdatesPerSecond,
    );
    expect(traffic.qualifiedBackgroundSessions).toBe(
      cartularyLargeGridFixture.backgroundSessions,
    );
    const source = page.getByTestId(
      rowCellTestId(fromRecordId, "timeline.activity_synopsis_text"),
    );
    await test.step("collect one warm-up and 100 selection samples", async () => {
      await scrollGridTargetIntoView({
        page,
        surface: "cartulary.view.timeline.v2",
        targetTestId: rowCellTestId(
          fromRecordId,
          "timeline.activity_synopsis_text",
        ),
        timeoutMs: 10_000,
      });
      for (
        let sampleIndex = 0;
        sampleIndex < interactiveMeasurementSamplePolicy.totalSamples;
        sampleIndex += 1
      ) {
        await activateSemanticGridCell(source);
        samples.push(
          await measureSelectionDown(page, { fromRecordId, toRecordId }),
        );
      }
    });
    await test.step("stop background traffic", () => traffic?.stop());
    traffic = null;
    const summary = await attachObservation(testInfo, {
      fixtureDigest: prepared.fixtureDigest,
      predicateId: "perf.timeline_summary_selection_down.v1",
      samples,
    });
    attached = true;
    assertObservation(summary, "perf.timeline_summary_selection_down.v1");
  } catch (error) {
    if (!attached) {
      await attachMeasurementObservation(testInfo, {
        failureReason: error instanceof Error ? error.message : String(error),
        fixtureDigest,
        predicateId: "perf.timeline_summary_selection_down.v1",
        samples,
      });
    }
    throw error;
  } finally {
    await traffic?.stop();
  }
});

test("measures paint-qualified Timeline summary pointer focus within AC-043", async ({
  browserScope,
  page,
  sessionTracker,
  testActor,
}, testInfo) => {
  const samples: MeasurementSample[] = [];
  const fixtureDigest = ac043FixtureDigest();
  let attached = false;
  let traffic: Ac043TrafficDriver | null = null;
  try {
    const prepared =
      await test.step("validate the sealed supported-envelope snapshot", () =>
        prepareMeasurement(page, testActor));
    const recordId = prepared.visibleRecordIds[0];
    const excluded = new Set(prepared.visibleRecordIds);
    traffic =
      await test.step("establish and qualify 25-session background traffic", () =>
        startAc043SnapshotTraffic(
          browserScope,
          sessionTracker,
          prepared.incidentId,
          prepared.snapshot.timelineRows.filter(
            (row) => !excluded.has(row.record_id),
          ),
          prepared.snapshot.runtime.backgroundAccounts,
          "perf.timeline_summary_focus_edit.v1",
        ));
    const content = page.getByTestId(
      rowCellTestId(recordId, "timeline.activity_synopsis_text"),
    );
    const editor = page.getByTestId(
      timelineScalarEditorTestId({
        fieldKey: "timeline.activity_synopsis_text",
        recordId,
        surface: "grid",
      }),
    );
    await scrollGridTargetIntoView({
      page,
      surface: "cartulary.view.timeline.v2",
      targetTestId: rowCellTestId(recordId, "timeline.activity_synopsis_text"),
      timeoutMs: 10_000,
    });
    for (
      let sampleIndex = 0;
      sampleIndex < interactiveMeasurementSamplePolicy.totalSamples;
      sampleIndex += 1
    ) {
      await activateSemanticGridCell(content);
      samples.push(await measureFocusEdit(page, { recordId }));
      await editor.press("Escape");
    }
    await traffic.stop();
    traffic = null;
    const summary = await attachObservation(testInfo, {
      fixtureDigest: prepared.fixtureDigest,
      predicateId: "perf.timeline_summary_focus_edit.v1",
      samples,
    });
    attached = true;
    assertObservation(summary, "perf.timeline_summary_focus_edit.v1");
  } catch (error) {
    if (!attached) {
      await attachMeasurementObservation(testInfo, {
        failureReason: error instanceof Error ? error.message : String(error),
        fixtureDigest,
        predicateId: "perf.timeline_summary_focus_edit.v1",
        samples,
      });
    }
    throw error;
  } finally {
    await traffic?.stop();
  }
});

type MeasurementFixtures = {
  browserScope: Parameters<typeof startAc043SnapshotTraffic>[0];
  page: Page;
  sessionTracker: Parameters<typeof startAc043SnapshotTraffic>[1];
  testActor: FixtureActorCredentials;
};

async function measureTypingAcknowledgment(
  { browserScope, page, sessionTracker, testActor }: MeasurementFixtures,
  testInfo: TestInfo,
  predicateId: TypingAckPredicateId,
) {
  const samples: MeasurementSample[] = [];
  const fixtureDigest = ac043FixtureDigest();
  let attached = false;
  let traffic: Ac043TrafficDriver | null = null;
  try {
    const prepared =
      await test.step("validate the sealed supported-envelope snapshot", () =>
        prepareMeasurement(page, testActor, recordState(predicateId)));
    const recordId = prepared.visibleRecordIds[0];
    const excluded = new Set(prepared.visibleRecordIds);
    traffic =
      await test.step("establish and qualify 25-session background traffic", () =>
        startAc043SnapshotTraffic(
          browserScope,
          sessionTracker,
          prepared.incidentId,
          prepared.snapshot.timelineRows.filter(
            (row) => !excluded.has(row.record_id),
          ),
          prepared.snapshot.runtime.backgroundAccounts,
          predicateId,
        ));
    const content = page.getByTestId(
      rowCellTestId(recordId, "timeline.activity_synopsis_text"),
    );
    await scrollGridTargetIntoView({
      page,
      surface: "cartulary.view.timeline.v2",
      targetTestId: rowCellTestId(recordId, "timeline.activity_synopsis_text"),
      timeoutMs: 10_000,
    });
    await activateSemanticGridCell(content);
    await content.click();
    for (
      let sampleIndex = 0;
      sampleIndex < interactiveMeasurementSamplePolicy.totalSamples;
      sampleIndex += 1
    ) {
      samples.push(await measureTypingAck(page, { recordId, predicateId }));
    }
    await traffic.stop();
    traffic = null;
    const summary = await attachObservation(testInfo, {
      fixtureDigest: prepared.fixtureDigest,
      predicateId: predicateId,
      samples,
    });
    attached = true;
    assertObservation(summary, predicateId);
  } catch (error) {
    if (!attached) {
      await attachMeasurementObservation(testInfo, {
        failureReason: error instanceof Error ? error.message : String(error),
        fixtureDigest,
        predicateId: predicateId,
        samples,
      });
    }
    throw error;
  } finally {
    await traffic?.stop();
  }
}

test("measures paint-qualified committed Timeline summary typing acknowledgment within AC-043", async ({
  browserScope,
  page,
  sessionTracker,
  testActor,
}, testInfo) => {
  await measureTypingAcknowledgment(
    { browserScope, page, sessionTracker, testActor },
    testInfo,
    "perf.typing_ack.v1",
  );
});

test("measures paint-qualified committed Timeline summary typing acknowledgment with Record open within AC-627", async ({
  browserScope,
  page,
  sessionTracker,
  testActor,
}, testInfo) => {
  await measureTypingAcknowledgment(
    { browserScope, page, sessionTracker, testActor },
    testInfo,
    "perf.typing_ack.record_open.v1",
  );
});

test("measures paint-qualified committed Timeline summary typing acknowledgment with Record open and Referenced by expanded within AC-627", async ({
  browserScope,
  page,
  sessionTracker,
  testActor,
}, testInfo) => {
  await measureTypingAcknowledgment(
    { browserScope, page, sessionTracker, testActor },
    testInfo,
    "perf.typing_ack.record_open_referenced_by_expanded.v1",
  );
});

async function measureBlankRowCreation(
  { browserScope, page, sessionTracker, testActor }: MeasurementFixtures,
  testInfo: TestInfo,
  predicateId: BlankRowCreatePredicateId,
) {
  const samples: MeasurementSample[] = [];
  const fixtureDigest = ac043FixtureDigest();
  let attached = false;
  let traffic: Ac043TrafficDriver | null = null;
  // Passive, non-gating main-thread evidence; installed before navigation.
  const diagnostics = await installBlankRowDiagnostics(page);
  let diagnosticsAttached = false;
  try {
    const prepared =
      await test.step("validate the sealed supported-envelope snapshot", () =>
        prepareMeasurement(page, testActor, recordState(predicateId)));
    const excluded = new Set(prepared.visibleRecordIds);
    traffic =
      await test.step("establish and qualify 25-session background traffic", () =>
        startAc043SnapshotTraffic(
          browserScope,
          sessionTracker,
          prepared.incidentId,
          prepared.snapshot.timelineRows.filter(
            (row) => !excluded.has(row.record_id),
          ),
          prepared.snapshot.runtime.backgroundAccounts,
          predicateId,
        ));
    for (
      let sampleIndex = 0;
      sampleIndex < interactiveMeasurementSamplePolicy.totalSamples;
      sampleIndex += 1
    ) {
      const summary = `AC-043 blank sample ${sampleIndex} ${uniqueTxn("blank-row")}`;
      await diagnostics.beforeSample();
      const sample = await measureBlankRowCreate(page, summary, predicateId);
      expect(sample.status).toBe(201);
      samples.push({ stagesMs: sample.stagesMs, totalMs: sample.totalMs });
      await diagnostics.recordSample({
        sampleIndex,
        warmup: sampleIndex < interactiveMeasurementSamplePolicy.warmupPasses,
        totalMs: sample.totalMs,
        window: sample.window,
      });
    }
    diagnosticsAttached = true;
    await diagnostics.attach(testInfo);
    await traffic.stop();
    traffic = null;
    const summary = await attachObservation(testInfo, {
      fixtureDigest: prepared.fixtureDigest,
      predicateId: predicateId,
      samples,
    });
    attached = true;
    assertObservation(summary, predicateId);
  } catch (error) {
    if (!diagnosticsAttached) {
      diagnosticsAttached = true;
      await diagnostics.attach(testInfo);
    }
    if (!attached) {
      await attachMeasurementObservation(testInfo, {
        failureReason: error instanceof Error ? error.message : String(error),
        fixtureDigest,
        predicateId: predicateId,
        samples,
      });
    }
    throw error;
  } finally {
    await traffic?.stop();
  }
}

test("measures paint-qualified Timeline blank-row creation within AC-043", async ({
  browserScope,
  page,
  sessionTracker,
  testActor,
}, testInfo) => {
  await measureBlankRowCreation(
    { browserScope, page, sessionTracker, testActor },
    testInfo,
    "perf.timeline_blank_row_create.v1",
  );
});

test("measures paint-qualified Timeline blank-row creation with Record open within AC-627", async ({
  browserScope,
  page,
  sessionTracker,
  testActor,
}, testInfo) => {
  await measureBlankRowCreation(
    { browserScope, page, sessionTracker, testActor },
    testInfo,
    "perf.timeline_blank_row_create.record_open.v1",
  );
});

test("measures paint-qualified Timeline blank-row creation with Record open and Referenced by expanded within AC-627", async ({
  browserScope,
  page,
  sessionTracker,
  testActor,
}, testInfo) => {
  await measureBlankRowCreation(
    { browserScope, page, sessionTracker, testActor },
    testInfo,
    "perf.timeline_blank_row_create.record_open_referenced_by_expanded.v1",
  );
});
