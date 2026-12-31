import { createHash } from "node:crypto";
import type {
  GetCurrentAccountPreferencesResponse,
  PutCurrentAccountPreferencesRequest,
} from "@cartulary/protocol-ts/http";
import { scrollGridCellIntoView } from "@cartulary/test-utils/grid";
import {
  authTestId,
  gridScrollportSelector,
  incidentControlsScrollportTestId,
  rowCellTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import { timelineViewSchemaId } from "@cartulary/view-contracts";
import { test as base, expect } from "./fixtures";
import { openIncidentFromLanding } from "./pages/incidentDirectory";
import {
  expectAllInteractiveControlsNamed,
  expectDefaultControlBlockSize,
  expectNamedControl,
} from "./support/accessibility/assertions";
import {
  collectContrastChecks,
  withContrastTarget,
} from "./support/accessibility/contrast";
import { withPresentation } from "./support/accessibility/presentation";
import { installVisualPreferences } from "./support/auth/visualPreferences";
import { createIncident } from "./support/incidents/fixtures";
import {
  expectApplicationReady,
  installApplicationAssetMonitor,
  reloadVisualApplication,
} from "./support/runtime/applicationReadiness";
import {
  uniqueIncidentKey,
  uniqueTxn,
} from "./support/runtime/fixtureIdentity";
import { requestTLS12, withTLSProbe } from "./support/runtime/fixtureTLS";
import { OwnedFrontendPublications } from "./support/runtime/frontendBuild";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { waitForLoadedVendoredFonts } from "./support/runtime/visualRenderer";
import { seedVisualTimelineInvestigation } from "./support/timeline/timelineInvestigation";
import { installOwnedRoute } from "./support/transport/requestInterception";
import {
  settleVisualGeometry,
  verifyVisualGeometry,
} from "./support/visual/capture";
import {
  normalizeMetadataDocument,
  restoreMetadataDocument,
} from "./support/visual/metadataNormalization";
import {
  focusTimelineShellOrigin,
  observeTimelineShellOrigin,
  verifyTimelineShellOrigin,
} from "./support/visual/timelineShellAnchor";
import {
  registerTimelineVisualFixture,
  verifyTimelineCaptureData,
  verifyTimelineVisualCores,
} from "./support/visual/timelineVisualFixture";
import {
  fetchRecordHistory,
  openHistoryEventDetails,
} from "./support/workbook/history";
import {
  activateCommittedGridCell,
  openTimelineInspector,
} from "./support/workbook/rowMutations";

const test = base.extend<{ frontendPublications: OwnedFrontendPublications }>({
  frontendPublications: async ({ browserScope }, use) => {
    const publications = new OwnedFrontendPublications(browserScope);
    try {
      await use(publications);
    } finally {
      // Fixture teardown runs even when the test body is interrupted. Browser
      // routes and sessions settle before the independently owned builds stop.
      await publications.dispose();
    }
  },
});

test("browser fixture trust accepts its authority and rejects foreign authorities and hostnames", async ({
  page,
}) => {
  await withTLSProbe("trusted", async (origin) => {
    const response = await page.goto(origin);
    expect(response?.status()).toBe(200);
    expect((await response?.securityDetails())?.protocol).toBe("TLS 1.3");
  });
  for (const [kind, reason] of [
    ["untrusted", "ERR_CERT_AUTHORITY_INVALID"],
    ["wrong-name", "ERR_CERT_COMMON_NAME_INVALID"],
  ] as const) {
    await withTLSProbe(kind, async (origin) => {
      await expect(page.goto(origin)).rejects.toThrow(reason);
    });
  }
  for (const endpoint of ["frontend", "backend"] as const) {
    await expect(requestTLS12(endpoint)).rejects.toThrow(
      /alert protocol version/i,
    );
  }
});

test("rich Timeline recipe preserves owner states and source text during capture preparation", async ({
  testActorPage: page,
  testActor,
}, testInfo) => {
  let exampleRequests = 0;
  await installOwnedRoute(
    page,
    /^https?:\/\/[^/]*\.example\.test(?:[/:]|$)/,
    (route) => {
      exampleRequests++;
      return route.abort();
    },
  );
  await installVisualPreferences(page, testActor.user_id);
  const investigation = registerTimelineVisualFixture(
    await seedVisualTimelineInvestigation(page, {
      continuationCount: 36,
    }),
  );
  await openIncidentFromLanding(page, investigation.incidentId);
  await page.evaluate(waitForLoadedVendoredFonts);
  const receipt = await verifyTimelineCaptureData(
    page,
    "incident-directory-default-timeline-workbook-shell",
  );
  expect(receipt).toMatchObject({
    kind: "rich",
    core_rows: 12,
    seeded_rows: 48,
  });
  await expect(
    verifyTimelineCaptureData(page, "undeclared-timeline-capture"),
  ).rejects.toThrow("Undeclared Timeline capture");
  const first = investigation.recordId("authentication-anomaly");
  const before = await investigation.verify();
  const sourceBefore = await investigation.readRows();
  await activateCommittedGridCell(
    page
      .getByTestId(rowCellTestId(first, "timeline.date_entered_text"))
      .locator("xpath=ancestor::*[@role='gridcell'][1]"),
  );
  await focusTimelineShellOrigin(page, first);
  await verifyTimelineShellOrigin(page, first);
  const scrollport = page.locator(gridScrollportSelector());
  await scrollport.evaluate((node) => {
    node.scrollLeft = 24;
  });
  expect((await observeTimelineShellOrigin(page, first)).ready).toBe(false);
  await focusTimelineShellOrigin(page, first);
  await verifyTimelineShellOrigin(page, first);
  expect((await observeTimelineShellOrigin(page, "undeclared-row")).ready).toBe(
    false,
  );
  for (const state of ["loading", "refreshing", "stale_error", "unavailable"]) {
    await page.evaluate((state) => {
      const marker = document.createElement("div");
      marker.id = "readiness-regression";
      marker.setAttribute("data-grid-data-state", state);
      document.body.append(marker);
    }, state);
    expect((await observeTimelineShellOrigin(page, first)).ready).toBe(false);
    await page
      .locator("#readiness-regression")
      .evaluate((node) => node.remove());
  }
  const cell = page
    .getByTestId(rowCellTestId(first, "timeline.date_entered_text"))
    .locator("xpath=ancestor::*[@role='gridcell'][1]");
  await cell.evaluate((node) => (node as HTMLElement).blur());
  expect((await observeTimelineShellOrigin(page, first)).ready).toBe(false);
  await focusTimelineShellOrigin(page, first);
  await cell.evaluate((node) => {
    node.animate(
      [{ transform: "translateX(0px)" }, { transform: "translateX(8px)" }],
      { duration: 500, iterations: Infinity },
    );
  });
  try {
    expect((await observeTimelineShellOrigin(page, first)).ready).toBe(false);
  } finally {
    await cell.evaluate((node) => {
      for (const animation of node.getAnimations()) animation.cancel();
    });
  }
  const fonts = page.locator('link[href="/assets/fonts/fonts.css"]');
  await fonts.evaluate((node) => {
    (node as HTMLLinkElement).disabled = true;
  });
  try {
    expect((await observeTimelineShellOrigin(page, first)).ready).toBe(false);
  } finally {
    await fonts.evaluate((node) => {
      (node as HTMLLinkElement).disabled = false;
    });
    await expect
      .poll(() =>
        page.evaluate(() =>
          Array.from(document.fonts).some((face) => face.family === "Inter"),
        ),
      )
      .toBe(true);
    await page.evaluate(waitForLoadedVendoredFonts);
  }
  await focusTimelineShellOrigin(page, first);
  await verifyTimelineShellOrigin(page, first);
  const authored = "2026-04-18T14:12:34Z 123e4567-e89b-42d3-a456-426614174000";
  await page.evaluate((authored) => {
    const fixture = document.createElement("section");
    fixture.id = "metadata-regression";
    const source = document.createElement("span");
    source.setAttribute("data-source-value", "true");
    source.textContent = authored;
    const metadata = document.createElement("time");
    metadata.setAttribute("data-generated-metadata", "regression-time");
    metadata.textContent = "2026-09-30T20:00:00Z";
    fixture.append(source, metadata);
    document.body.append(fixture);
  }, authored);
  const rule = {
    id: "regression-time",
    target: '[data-generated-metadata="regression-time"]',
    expected_count: 1,
    replacement: "2025-01-01T00:00:00Z",
  };
  try {
    await page.evaluate(normalizeMetadataDocument, [rule]);
    await expect(
      page.locator("#metadata-regression [data-source-value]"),
    ).toHaveText(authored);
    await expect(page.locator(rule.target)).toHaveText(rule.replacement);
    for (const key of ["authentication-anomaly", "unexpected-token-use"]) {
      const recordId = investigation.recordId(key);
      await scrollGridCellIntoView({
        page,
        surface: timelineViewSchemaId,
        recordId,
        cellKey: "timeline.activity_utc_text",
      });
      const row = sourceBefore.find((entry) => entry.record_id === recordId);
      await expect(
        page.getByTestId(rowCellTestId(recordId, "timeline.activity_utc_text")),
      ).toHaveText(String(row?.cells["timeline.activity_utc_text"]?.value));
    }
    await scrollGridCellIntoView({
      page,
      surface: timelineViewSchemaId,
      recordId: first,
      cellKey: "timeline.raw_activity_text",
    });
    await expect(
      page.getByTestId(rowCellTestId(first, "timeline.raw_activity_text")),
    ).toContainText("123e4567-e89b-42d3-a456-426614174000");
    await expect(
      page.getByTestId(rowCellTestId(first, "timeline.raw_activity_text")),
    ).toContainText("2026-04-18T14:12:34Z");
    const scriptRecord = investigation.recordId("script-execution");
    await scrollGridCellIntoView({
      page,
      surface: timelineViewSchemaId,
      recordId: scriptRecord,
      cellKey: "timeline.raw_activity_text",
    });
    const raw = page.getByTestId(
      rowCellTestId(scriptRecord, "timeline.raw_activity_text"),
    );
    await expect(raw).toContainText("<script>example only</script>");
    await expect(raw.locator("script")).toHaveCount(0);
  } finally {
    await page.evaluate(restoreMetadataDocument);
  }
  await expect(page.locator(rule.target)).toHaveText("2026-09-30T20:00:00Z");
  for (const rules of [
    [{ ...rule, expected_count: 2 }],
    [{ ...rule, target: '[data-generated-metadata="absent"]' }],
    [rule, { ...rule, id: "overlap" }],
  ]) {
    await expect(
      page.evaluate(normalizeMetadataDocument, rules),
    ).rejects.toThrow();
    await expect(page.locator(rule.target)).toHaveText("2026-09-30T20:00:00Z");
  }
  await page
    .locator(rule.target)
    .evaluate((node) => node.setAttribute("data-source-value", "true"));
  await expect(
    page.evaluate(normalizeMetadataDocument, [rule]),
  ).rejects.toThrow("source overlap");
  await page.locator("#metadata-regression").evaluate((node) => node.remove());
  const candidateRule = {
    id: "candidate-reference-id",
    target: '[data-generated-metadata="candidate-reference-id"]',
    expected_count: 1,
    replacement: "00000000-0000-0000-0000-000000000001",
  };
  for (const mode of [
    "single",
    "multi",
    "committed",
    "empty-committed",
    "outside-chooser",
    "source-value",
    "input",
  ]) {
    await page.evaluate(
      ({ mode, authored }) => {
        const fixture = document.createElement("section");
        fixture.id = "candidate-metadata-regression";
        fixture.innerHTML = `<div data-cartulary-grid-draft-row="true">
          <span data-grid-field-key="handoff.incoming_owner_user_id">
            <fieldset data-workbook-single-candidates>
              <label><input type="radio" checked>
                <span data-source-value></span>
                <span data-generated-metadata="candidate-reference-id">generated-identity</span>
              </label>
            </fieldset>
          </span>
        </div>`;
        const chooser = fixture.querySelector("fieldset");
        const identity = fixture.querySelector("[data-generated-metadata]");
        const input = fixture.querySelector("input");
        const source = fixture.querySelector("[data-source-value]");
        const cell = fixture.querySelector("[data-grid-field-key]");
        const row = fixture.firstElementChild;
        if (!chooser || !identity || !input || !source || !cell || !row)
          throw new Error("Missing candidate normalization fixture");
        input.value = authored;
        source.textContent = authored;
        if (mode === "multi") {
          chooser.removeAttribute("data-workbook-single-candidates");
          chooser.setAttribute("data-workbook-multi-candidates", "");
          input.type = "checkbox";
        }
        if (mode === "committed" || mode === "empty-committed")
          row.removeAttribute("data-cartulary-grid-draft-row");
        if (mode === "empty-committed")
          cell.setAttribute("data-grid-field-key", "");
        if (mode === "outside-chooser")
          chooser.removeAttribute("data-workbook-single-candidates");
        if (mode === "source-value")
          identity.setAttribute("data-source-value", "");
        if (mode === "input") {
          identity.removeAttribute("data-generated-metadata");
          input.setAttribute(
            "data-generated-metadata",
            "candidate-reference-id",
          );
        }
        document.body.append(fixture);
      },
      { mode, authored },
    );
    const fixture = page.locator("#candidate-metadata-regression");
    try {
      if (mode === "single" || mode === "multi") {
        await page.evaluate(normalizeMetadataDocument, [candidateRule]);
        await expect(fixture.locator(candidateRule.target)).toHaveText(
          candidateRule.replacement,
        );
        await expect(fixture.locator("[data-source-value]")).toHaveText(
          authored,
        );
        await expect(fixture.locator("input")).toHaveValue(authored);
        await expect(fixture.locator("input")).toBeChecked();
        await page.evaluate(restoreMetadataDocument);
        await expect(fixture.locator(candidateRule.target)).toHaveText(
          "generated-identity",
        );
      } else {
        await expect(
          page.evaluate(normalizeMetadataDocument, [candidateRule]),
        ).rejects.toThrow("source overlap");
        await expect(fixture.locator("input")).toHaveValue(authored);
      }
    } finally {
      await page.evaluate(restoreMetadataDocument);
      await fixture.evaluate((node) => node.remove());
    }
  }
  await openTimelineInspector(page, first);
  const analyst = page.locator(
    '[data-inspector-saved-field="timeline.analyst_text"] [data-inspector-field-value] > div[id]',
  );
  await analyst.evaluate((node) =>
    node.setAttribute("data-generated-metadata", "regression-time"),
  );
  try {
    await expect(
      page.evaluate(normalizeMetadataDocument, [rule]),
    ).rejects.toThrow("source overlap");
  } finally {
    await analyst.evaluate((node) =>
      node.removeAttribute("data-generated-metadata"),
    );
  }
  const systemRules = ["timeline-recorded-at", "timeline-edited-at"].map(
    (surface) => ({
      id: surface,
      target: `[data-generated-metadata="${surface}"]`,
      replacement: "2025-01-01T00:00:00.000000Z",
      expected_count: 1,
    }),
  );
  const systemBefore = await Promise.all(
    systemRules.map(({ target }) => page.locator(target).textContent()),
  );
  try {
    await page.evaluate(normalizeMetadataDocument, systemRules);
    for (const { target, replacement } of systemRules)
      await expect(page.locator(target)).toHaveText(replacement);
    expect(await investigation.readRows()).toEqual(sourceBefore);
  } finally {
    await page.evaluate(restoreMetadataDocument);
  }
  expect(
    await Promise.all(
      systemRules.map(({ target }) => page.locator(target).textContent()),
    ),
  ).toEqual(systemBefore);
  await page.getByRole("button", { name: "Open history", exact: true }).click();
  const history = await fetchRecordHistory(page, first);
  for (const item of history.items)
    await openHistoryEventDetails(page, item.history_item_ref);
  const timestamps = page.locator('[data-generated-metadata="history-time"]');
  expect(history.items).toHaveLength(3);
  await expect(timestamps).toHaveCount(3);
  const originalTimes = await timestamps.allTextContents();
  try {
    await page.evaluate(normalizeMetadataDocument, [
      {
        id: "actual-history-time",
        target: '[data-generated-metadata="history-time"]',
        expected_count: 3,
        replacement: "2025-01-01 00:00:00 UTC +00:00",
      },
    ]);
    await expect(timestamps).toHaveText([
      "2025-01-01 00:00:00 UTC +00:00",
      "2025-01-01 00:00:00 UTC +00:00",
      "2025-01-01 00:00:00 UTC +00:00",
    ]);
    await expect(
      page
        .locator("[data-history-value]")
        .filter({ hasText: "123e4567-e89b-42d3-a456-426614174000" }),
    ).toContainText("2026-04-18T14:12:34Z");
  } finally {
    await page.evaluate(restoreMetadataDocument);
  }
  expect(await timestamps.allTextContents()).toEqual(originalTimes);
  expect(await investigation.verify()).toEqual(before);
  expect(await investigation.readRows()).toEqual(sourceBefore);
  expect(exampleRequests).toBe(0);
  await testInfo.attach("investigation-receipt", {
    body: JSON.stringify(before),
    contentType: "application/json",
  });
  await verifyTimelineVisualCores();
});

test("visual harness retains loaded assets across an independent frontend publication", async ({
  frontendPublications,
  testActorPage: page,
  testActor,
}, testInfo) => {
  await installVisualPreferences(page, testActor.user_id);
  const failures = installApplicationAssetMonitor(page);
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("ASSETLIFETIME"),
    "Frontend artifact lifetime",
  );
  await openIncidentFromLanding(page, incidentId);
  await expectApplicationReady(page);
  const assetPaths = await page.evaluate(() =>
    [
      ...new Set(
        performance
          .getEntriesByType("resource")
          .map((entry) => new URL(entry.name).pathname)
          .filter(
            (asset) => asset.startsWith("/assets/") && asset.endsWith(".js"),
          ),
      ),
    ].sort(),
  );
  expect(assetPaths.length).toBeGreaterThan(1);
  const digest = async (asset: string) => {
    const response = await page.request.get(asset);
    expect(response.status()).toBe(200);
    return createHash("sha256")
      .update(await response.body())
      .digest("hex");
  };
  const before = await Promise.all(assetPaths.map(digest));
  const publications = [
    frontendPublications.start(false),
    frontendPublications.start(true),
  ];
  let completed = false;
  const build = Promise.all(
    publications.map((publication) => publication.finished),
  ).finally(() => {
    completed = true;
  });
  // Observe early rejection while browser assertions run; the same promise is
  // awaited below, so build failure remains an assertion failure.
  void build.catch(() => {});
  let reloads = 0;
  do {
    await reloadVisualApplication(page);
    expect(await Promise.all(assetPaths.map(digest))).toEqual(before);
    reloads++;
  } while (!completed || reloads < 5);
  const runRoot = await build;
  expect(failures).toEqual([]);
  await testInfo.attach("frontend-overlap-proof", {
    body: JSON.stringify({
      run_root: runRoot,
      reloads,
      asset_digests: before,
    }),
    contentType: "application/json",
  });
});

test("visual harness preferences remain local across density order and page closure", async ({
  testActorPage: page,
  testActorRequest,
  testActor,
}, testInfo) => {
  const readPersisted = async () => {
    const response = await testActorRequest.get("/api/v1/account/preferences");
    expect(response.status()).toBe(200);
    return ((await response.json()) as GetCurrentAccountPreferencesResponse)
      .data;
  };
  // Explicit contamination injection belongs only to this harness regression.
  // Visual scenario variants below never send persistence requests.
  const original = await readPersisted();
  const writeSeed = async (
    density: PutCurrentAccountPreferencesRequest["density_mode"],
  ) => {
    const latest = await readPersisted();
    const data: PutCurrentAccountPreferencesRequest = {
      base_preferences_version: latest.preferences_version,
      client_txn_id: uniqueTxn("visual-isolation-seed"),
      density_mode: density,
    };
    const response = await testActorRequest.put("/api/v1/account/preferences", {
      data,
    });
    expect(response.status()).toBe(200);
  };
  let primary: unknown;
  let cleanupFailure: unknown;
  try {
    await writeSeed("comfortable");
    const before = await readPersisted();
    expect(before.density_mode).toBe("comfortable");
    const incidentId = await createIncident(
      page,
      uniqueIncidentKey("VISUALISOLATION"),
      "Visual preference isolation",
    );
    let current = page;
    for (const order of [
      ["compact", "comfortable"],
      ["comfortable", "compact"],
    ] as const) {
      const preferences = await installVisualPreferences(
        current,
        testActor.user_id,
      );
      expect(preferences.read().density_mode).toBeNull();
      installApplicationAssetMonitor(current);
      await openIncidentFromLanding(current, incidentId);
      await expect(
        current.getByTestId(workbookShellReadyTestId()),
      ).toHaveAttribute("data-cartulary-density", "compact");
      for (const density of order) {
        preferences.select(density);
        await reloadVisualApplication(current);
        await expect(
          current.getByTestId(workbookShellReadyTestId()),
        ).toHaveAttribute("data-cartulary-density", density);
      }
      await current.close();
      current = await page.context().newPage();
    }
    const fresh = await installVisualPreferences(current, testActor.user_id);
    expect(fresh.read().density_mode).toBeNull();
    expect(await readPersisted()).toEqual(before);
    await current.close();
    await testInfo.attach("visual-preference-isolation", {
      body: JSON.stringify({
        persisted_value_and_version_unchanged: true,
        pages: 3,
        variant_orders: 2,
      }),
      contentType: "application/json",
    });
  } catch (error) {
    primary = error;
    throw error;
  } finally {
    // This API context is owned independently of every page closed above.
    try {
      await writeSeed(original.density_mode);
    } catch (error) {
      cleanupFailure = error;
      await testInfo.attach("secondary-seed-cleanup-failure", {
        body: JSON.stringify({
          stage: "contamination_seed_cleanup",
          status: "fail",
        }),
        contentType: "application/json",
      });
    }
  }
  if (cleanupFailure && !primary) throw cleanupFailure;
});

test("visual harness anchors converge after viewport focus scroll and delayed layout changes", async ({
  page,
}) => {
  await page.setContent(
    `<div style="height:120px"></div><div data-testid="${incidentControlsScrollportTestId()}" style="height:900px;overflow:auto;overflow-anchor:none"><div style="height:600px"></div><button id="anchor">Review change</button><div style="height:1200px"></div></div>`,
  );
  const anchor = page.locator("#anchor");
  for (const width of [1280, 390, 768]) {
    for (const zoom of ["100%", "200%"]) {
      await viewportSettlesAt(page, { width, height: 720 });
      await page.evaluate((zoom) => {
        document.documentElement.style.zoom = zoom;
      }, zoom);
      const expected = await settleVisualGeometry(page, {
        locator: anchor,
        align: "center",
        focus: true,
      });
      await page.evaluate(() => {
        window.scrollTo(0, 100);
        document.querySelector("button")?.blur();
        document
          .querySelector("button")
          ?.previousElementSibling?.setAttribute("style", "height:600px");
      });
      expect(
        await settleVisualGeometry(page, {
          locator: anchor,
          align: "center",
          focus: true,
        }),
      ).toEqual(expected);
    }
  }
  await anchor.evaluate((element) => {
    requestAnimationFrame(() =>
      element.previousElementSibling?.setAttribute("style", "height:650px"),
    );
  });
  await settleVisualGeometry(page, { locator: anchor, align: "start" });
  await anchor.evaluate((element) =>
    element.previousElementSibling?.setAttribute("style", "height:750px"),
  );
  await expect(
    verifyVisualGeometry(page, { locator: anchor, align: "start" }),
  ).rejects.toThrow(/visual geometry/);
  await settleVisualGeometry(page, {
    locator: anchor,
    align: "center",
    focus: true,
  });
  await anchor.evaluate((element) => (element as HTMLElement).blur());
  await expect(
    verifyVisualGeometry(page, {
      locator: anchor,
      align: "center",
      focus: true,
    }),
  ).rejects.toThrow(/visual geometry/);
  await page.setContent(
    `<div style="height:120px"></div><div data-testid="${incidentControlsScrollportTestId()}" style="height:900px;overflow:auto"><div style="height:900px"></div><button id="clamped">Confirm change</button></div>`,
  );
  const clamped = page.locator("#clamped");
  await expect(
    settleVisualGeometry(page, { locator: clamped, align: "center" }),
  ).rejects.toThrow(/visual geometry/);
  await settleVisualGeometry(page, {
    locator: clamped,
    align: "center",
    outerScroll: "drawer_end",
  });
  await clamped.evaluate((element) => document.body.append(element));
  await expect(
    verifyVisualGeometry(page, { locator: clamped, align: "center" }),
  ).rejects.toThrow(/visual geometry/);
});

test("a size change ends once a shell that hears of it late has laid out for it", async ({
  testActorPage: page,
}) => {
  // The page keeps each resize from the shell for 400 ms, as a loaded host
  // can: what is read at once after a size change is then the old layout.
  await page.addInitScript(() => {
    for (const source of [window, window.visualViewport])
      source?.addEventListener(
        "resize",
        (event) => {
          if (!event.isTrusted) return;
          event.stopImmediatePropagation();
          setTimeout(() => source.dispatchEvent(new Event("resize")), 400);
        },
        { capture: true },
      );
  });
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("SIZECHANGE"),
    "Size changes end laid out",
  );
  await openIncidentFromLanding(page, incidentId);
  await expect(page.getByTestId(workbookShellReadyTestId())).toBeAttached();
  const readAtOnce = () =>
    page.evaluate(() => ({
      controls: Array.from(document.querySelectorAll("button"), (button) => {
        const { height, width, x, y } = button.getBoundingClientRect();
        return [button.innerText, x, y, width, height].join(" ");
      }),
      shell: Array.from(
        document.querySelectorAll<HTMLElement>("[data-workbook-block-mode]"),
        ({ dataset }) =>
          `${dataset.workbookResponsiveBand} ${dataset.workbookBlockMode}`,
      ),
    }));
  let before = await readAtOnce();
  for (const { controlsMove, shell, size } of [
    {
      controlsMove: true,
      shell: "compact_desktop base_height",
      size: { width: 800, height: 900 },
    },
    {
      controlsMove: false,
      shell: "compact_desktop short_height",
      size: { width: 800, height: 500 },
    },
    {
      controlsMove: true,
      shell: "base base_height",
      size: { width: 1440, height: 900 },
    },
  ]) {
    await viewportSettlesAt(page, size);
    const atOnce = await readAtOnce();
    expect(atOnce.shell).toEqual([shell]);
    if (controlsMove) expect(atOnce.controls).not.toEqual(before.controls);
    // Nothing moves any more once the held event has certainly arrived.
    await page.evaluate(
      () => new Promise<void>((resolve) => setTimeout(resolve, 500)),
    );
    expect(await readAtOnce()).toEqual(atOnce);
    before = atOnce;
  }

  // A page without the shell states nothing. A part of it that measures
  // itself a frame after the change has done so when the size change ends.
  await page.setContent('<div id="part"></div>');
  await page.locator("#part").evaluate((part) => {
    new ResizeObserver(() =>
      requestAnimationFrame(() => {
        part.dataset.measured = String(part.clientWidth);
      }),
    ).observe(part);
  });
  for (const width of [800, 1440, 1024]) {
    await viewportSettlesAt(page, { width, height: 720 });
    const { measured, room, window } = await page
      .locator("#part")
      .evaluate((part) => ({
        measured: Number((part as HTMLElement).dataset.measured),
        room: part.clientWidth,
        window: globalThis.innerWidth,
      }));
    expect(window).toBe(width);
    expect(measured).toBe(room);
  }

  // A held page clock holds the page's own animation frames with it, and a
  // size change still ends.
  await page.clock.install();
  await page.clock.pauseAt(await page.evaluate(() => Date.now() + 1_000));
  await viewportSettlesAt(page, { width: 1280, height: 720 });
  expect(await page.evaluate(() => window.innerWidth)).toBe(1280);
});

test("visual harness identifies a missing asset before a secondary page closure", async ({
  page,
}) => {
  installApplicationAssetMonitor(page);
  await installOwnedRoute(page, "**/assets/*.js", (route) =>
    route.fulfill({ status: 404, body: "" }),
  );
  await page.goto("/");
  await expect(expectApplicationReady(page)).rejects.toMatchObject({
    name: "CartularyFrontendArtifactError",
  });
  await page.close();
});

test("accessibility observations require native names exact targets and failure-safe presentation", async ({
  page,
}) => {
  await page.setContent(`<html style="background: white"><body>
    <label for="native" data-ct-field-label="field">Native label</label><input id="native" data-ct-field="content" />
    <span id="label">Referenced label</span><input id="referenced" aria-labelledby="label" data-ct-field="content" />
    <button id="icon" aria-label="Save"><span aria-hidden="true">x</span></button>
    <button id="disabled" disabled>Disabled action</button>
    <input id="placeholder" placeholder="Search hint" aria-label="Search records" data-ct-field="content" />
    <section style="background: black"><button id="focus" style="background: white; border: 0; color: black; outline: 2px solid white; outline-offset: 0">Focus</button></section>
    <button id="pointer-only" aria-hidden="true" tabindex="-1">Resize</button>
    <span data-generated-metadata="probe">original</span>
  </body></html>`);
  for (const [id, name] of [
    ["native", "Native label"],
    ["referenced", "Referenced label"],
    ["icon", "Save"],
    ["disabled", "Disabled action"],
    ["placeholder", "Search records"],
  ] as const)
    await expectNamedControl(page.locator(`#${id}`), name);
  await expectAllInteractiveControlsNamed(page);
  await page.locator("#pointer-only").evaluate((element) => {
    element.tabIndex = 0;
  });
  await expect(expectAllInteractiveControlsNamed(page)).rejects.toThrow();
  await page.locator("#pointer-only").evaluate((element) => {
    element.tabIndex = -1;
  });
  // The same check holds the control layer's rules for the page: the text
  // of a field's label and the field itself are parts of the layer.
  const withoutAttribute = async (
    selector: string,
    [attribute, value]: readonly [string, string],
    finding: string,
  ) => {
    const target = page.locator(selector);
    await expect(target).toHaveAttribute(attribute, value);
    await target.evaluate(
      (element, name) => element.removeAttribute(name),
      attribute,
    );
    await expect(expectAllInteractiveControlsNamed(page)).rejects.toThrow(
      finding,
    );
    await target.evaluate(
      (element, [name, restored]) => element.setAttribute(name, restored),
      [attribute, value] as const,
    );
  };
  await withoutAttribute(
    'label[for="native"]',
    ["data-ct-field-label", "field"],
    "field labels and legends on the control layer",
  );
  await withoutAttribute(
    "#native",
    ["data-ct-field", "content"],
    "fields and choices on the control layer",
  );
  await expectAllInteractiveControlsNamed(page);
  // The heights Design states for controls: 32 CSS px for a field of one
  // line, 44 on the Authentication pages, and its rows for a select that
  // lists its options.
  const heights = async (markup: string, finding?: string) => {
    await page.evaluate((inner) => {
      document.body.insertAdjacentHTML(
        "beforeend",
        `<div id="heights">${inner}</div>`,
      );
    }, markup);
    if (finding === undefined) await expectDefaultControlBlockSize(page);
    else
      await expect(expectDefaultControlBlockSize(page)).rejects.toThrow(
        finding,
      );
    await page.locator("#heights").evaluate((element) => element.remove());
  };
  const field = (blockSize: number) =>
    `<input aria-label="Sized" data-ct-field="field" style="box-sizing: border-box; block-size: ${blockSize}px" />`;
  const button = (tone: string, blockSize: number) =>
    `<button data-ct-control="button" data-ct-tone="${tone}" style="box-sizing: border-box; padding: 0; block-size: ${blockSize}px">Sized</button>`;
  const list = (style: string) =>
    `<select aria-label="Listed" data-ct-field="field" size="3" style="${style}"><option>a</option><option>b</option><option>c</option></select>`;
  const authentication = (inner: string) =>
    `<main data-testid="${authTestId("shell")}">${inner}</main>`;
  await heights(field(32) + button("primary", 32) + list(""));
  await heights(field(30), "is 30px high, not 32px");
  await heights(button("danger", 30), "is 30px high, under 32px");
  await heights(
    list("box-sizing: border-box; block-size: 32px"),
    "lists 3 rows and shows fewer",
  );
  await heights(authentication(field(44) + button("secondary", 44)));
  await heights(authentication(field(32)), "is 32px high, not 44px");
  await heights(
    authentication(button("primary", 40)),
    "is 40px high, not 44px",
  );

  await expect(page.locator("#placeholder")).not.toHaveAccessibleName(
    "Search hint",
  );
  await expect(
    expectNamedControl(page.locator("#missing"), "Missing"),
  ).rejects.toThrow();
  await expect(
    expectNamedControl(page.locator("input"), "Ambiguous"),
  ).rejects.toThrow();
  const missing = await collectContrastChecks(page, [
    { id: "missing", selector: "#missing" },
  ]);
  expect(missing).toMatchObject([
    { result: "unsupported", error: expect.stringContaining("found 0") },
  ]);
  await page.locator("#focus").focus();
  expect(
    await collectContrastChecks(page, [
      { id: "focus", selector: "#focus", kind: "focus" },
    ]),
  ).toMatchObject([{ result: "fail", adjacent_ratios: [1, 21] }]);
  await page.locator("#focus").evaluate((element) => {
    element.style.outlineOffset = "-4px";
    element.style.outlineColor = "rgba(0, 0, 0, .5)";
  });
  const inset = await collectContrastChecks(page, [
    { id: "inset", selector: "#focus", kind: "focus" },
  ]);
  expect(inset[0]?.result).toBe("pass");
  expect(inset[0]?.ratio).toBeCloseTo(3.976653, 5);
  await page.locator("#focus").evaluate((element) => {
    element.style.outlineColor = "transparent";
    element.style.boxShadow = "0 0 0 2px white";
  });
  expect(
    await collectContrastChecks(page, [
      { id: "shadow-ring", selector: "#focus", kind: "focus" },
    ]),
  ).toMatchObject([{ result: "fail", adjacent_ratios: [1, 21] }]);
  await page.locator("#focus").evaluate((element) => {
    element.style.outline = "2px solid black";
    element.style.outlineOffset = "-4px";
    element.style.boxShadow = "none";
    element.style.backgroundImage =
      "repeating-linear-gradient(135deg, transparent, transparent 7px, color-mix(in srgb, black 50%, transparent) 7px, color-mix(in srgb, black 50%, transparent) 8px), none";
  });
  const striped = await collectContrastChecks(page, [
    { id: "striped-focus", selector: "#focus", kind: "focus" },
  ]);
  expect(striped[0]?.result).toBe("pass");
  expect(striped[0]?.ratio).toBeCloseTo(5.280823, 5);
  await page
    .locator("#focus")
    .evaluate((element) =>
      element.setAttribute("data-a11y-contrast-observation", "caller-owned"),
    );
  const observationFailure = new Error("injected contrast failure");
  await expect(
    withContrastTarget(
      page.getByRole("button", { name: "Focus", exact: true }),
      async (selector) => {
        expect(
          await collectContrastChecks(page, [
            { id: "native-locator", selector, kind: "focus" },
          ]),
        ).toMatchObject([{ result: "pass" }]);
        throw observationFailure;
      },
    ),
  ).rejects.toBe(observationFailure);
  await expect(page.locator("#focus")).toHaveAttribute(
    "data-a11y-contrast-observation",
    "caller-owned",
  );
  await page.evaluate(() =>
    document.body.insertAdjacentHTML(
      "beforeend",
      '<button id="temporary-target">Temporary target</button>',
    ),
  );
  await expect(
    withContrastTarget(page.locator("#temporary-target"), async (selector) => {
      await page
        .locator("#temporary-target")
        .evaluate((element) => element.remove());
      expect(
        await collectContrastChecks(page, [{ id: "detached", selector }]),
      ).toMatchObject([{ result: "unsupported" }]);
      throw observationFailure;
    }),
  ).rejects.toBe(observationFailure);
  await expect(page.locator("#temporary-target")).toHaveCount(0);
  const viewport = page.viewportSize();
  await page.evaluate(() =>
    document.documentElement.style.setProperty("zoom", "125%", "important"),
  );
  const primary = new Error("injected observation failure");
  await expect(
    withPresentation(
      page,
      {
        zoom: "200%",
        textSpacing: "* { letter-spacing: .12em !important }",
        visualSnapshot: true,
        viewport: { width: 400, height: 600 },
      },
      async () => {
        await page.evaluate(normalizeMetadataDocument, [
          {
            id: "probe",
            target: '[data-generated-metadata="probe"]',
            replacement: "normalized",
            expected_count: 1,
          },
        ]);
        try {
          throw primary;
        } finally {
          await page.evaluate(restoreMetadataDocument);
        }
      },
    ),
  ).rejects.toBe(primary);
  expect(page.viewportSize()).toEqual(viewport);
  expect(
    await page.evaluate(() => ({
      zoom: document.documentElement.style.getPropertyValue("zoom"),
      priority: document.documentElement.style.getPropertyPriority("zoom"),
      snapshot: document.documentElement.getAttribute("data-visual-snapshot"),
      styles: document.querySelectorAll("style").length,
    })),
  ).toEqual({ zoom: "125%", priority: "important", snapshot: null, styles: 0 });
  await expect(page.locator('[data-generated-metadata="probe"]')).toHaveText(
    "original",
  );
});
