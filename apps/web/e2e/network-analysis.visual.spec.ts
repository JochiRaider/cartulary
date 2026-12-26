import { Buffer } from "node:buffer";
import {
  gridShellTestId,
  networkAnalysisEdgeTestIdPattern,
  networkAnalysisSavedGraphEdgeTestIdPattern,
  networkAnalysisTestId,
} from "@cartulary/ui-contracts";
import { indicatorsViewSchemaId } from "@cartulary/view-contracts";
import { expect } from "./fixtures";
import {
  importNetworkFlowCSV,
  type NetworkFlowFixtureFields,
  networkFlowFixtureSetup,
  openClaimedNetworkAnalysis,
} from "./support/extensions/network_flow_activity/workspace";
import { navigateVisualApplication } from "./support/runtime/applicationReadiness";
import { uniqueTxn } from "./support/runtime/fixtureIdentity";
import {
  assertViewportVisualRegression,
  assertVisualRegression,
} from "./support/visual/capture";
import { test as base } from "./support/visual/fixtures";
import { createViewRow } from "./support/workbook/query";
import { openGenericInspectorForRecord } from "./support/workbook/rowMutations";

const test = base.extend<NetworkFlowFixtureFields>(networkFlowFixtureSetup);

test.use({ runtimeErrors: "reject" });

test("Capture claimed Network Analysis accepted inspector, rejected diagnostics, and graph contributor drawer at the deterministic desktop viewport.", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await openClaimedNetworkAnalysis(page, "NETWORKFLOWVISUAL");
  const fixture = networkFlowMinimalCSV.buffer.toString("utf8");
  const lines = fixture.trimEnd().split("\n");
  const invalidRow = lines.at(-1)?.replace("192.0.2.10", "not-an-ip") ?? "";
  await page.getByTestId(networkAnalysisTestId("import-input")).setInputFiles({
    name: "visual-flow-with-a-deliberately-long-source-name.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(`${fixture.trimEnd()}\n${invalidRow}\n`),
  });
  const mappingDialog = page.getByTestId(
    networkAnalysisTestId("mapping-dialog"),
  );
  await expect(mappingDialog).toBeVisible();
  await page
    .getByTestId(networkAnalysisTestId("mapping-display-name"))
    .fill("visual-flow");
  await assertViewportVisualRegression(
    page,
    "network-flow-analysis-mapping-dialog",
  );
  await page.getByTestId(networkAnalysisTestId("mapping-preview")).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("mapping-preview-summary")),
  ).toBeVisible();
  await page.getByTestId(networkAnalysisTestId("mapping-apply")).click();
  await expect(mappingDialog).toHaveCount(0);
  await page.getByLabel("Endpoint IP value").fill("203.0.113.255");
  await page.getByTestId(networkAnalysisTestId("accepted-query-apply")).click();
  const networkFilteredEmpty = page
    .getByTestId(networkAnalysisTestId("accepted-grid"))
    .locator('[data-grid-data-state="filtered_empty"]');
  await expect(networkFilteredEmpty).toBeVisible();
  await expect(networkFilteredEmpty).toContainText(
    "No rows match the current filters.",
  );
  await assertVisualRegression(
    page,
    "network-flow-analysis-filtered-empty-grid",
    page.getByTestId(networkAnalysisTestId("accepted-grid")),
  );
  await networkFilteredEmpty
    .getByRole("button", { name: "Clear filters" })
    .click();
  await page
    .getByRole("gridcell", { name: /Endpoint A IP:/u })
    .first()
    .click();
  await expect(
    page.getByTestId(networkAnalysisTestId("inspector")),
  ).toBeVisible();

  await assertViewportVisualRegression(
    page,
    "network-flow-analysis-accepted-inspector",
  );
  await page.getByTestId(networkAnalysisTestId("mode-rejected")).click();
  await assertViewportVisualRegression(
    page,
    "network-flow-analysis-rejected-diagnostics",
  );
  await page.getByTestId(networkAnalysisTestId("mode-graph")).click();
  const edge = page.getByTestId(networkAnalysisEdgeTestIdPattern()).first();
  await expect(edge).toBeVisible();
  await edge.getByRole("button", { name: /^Select edge/u }).click();
  const contributorDrawer = page.getByTestId(
    networkAnalysisTestId("contributor-drawer"),
  );
  await expect(contributorDrawer).toBeVisible();
  await expect(contributorDrawer).toContainText("visual-flow");
  await assertViewportVisualRegression(
    page,
    "network-flow-analysis-graph-contributors",
  );
  await page.getByTestId(networkAnalysisTestId("contributor-close")).click();
  await page.getByRole("button", { name: "Saved graphs" }).click();
  await page.getByTestId(networkAnalysisTestId("saved-graph-create")).click();
  await page
    .getByTestId(networkAnalysisTestId("saved-graph-name"))
    .fill("Visual saved graph");
  await page.getByRole("button", { name: "Save graph" }).click();
  const savedGraphs = page.getByTestId(networkAnalysisTestId("saved-graphs"));
  await expect(
    savedGraphs.getByText("Graph built.", { exact: true }),
  ).toBeVisible({ timeout: 15_000 });
  await expect(
    page.getByTestId(networkAnalysisSavedGraphEdgeTestIdPattern()).first(),
  ).toBeVisible();
  await assertViewportVisualRegression(
    page,
    "network-flow-analysis-saved-graph-result",
  );
  await page.setViewportSize({ width: 1024, height: 720 });
  await page
    .getByTestId(networkAnalysisTestId("graph-surface-explore"))
    .click();
  await page.getByTestId(networkAnalysisTestId("mode-rows")).click();
  await page
    .getByLabel("Endpoint IP value")
    .fill(`2001:db8:${"longsegment".repeat(12)}`);
  await page
    .getByTestId(networkAnalysisTestId("advanced-filters"))
    .locator("summary")
    .click();
  await assertViewportVisualRegression(
    page,
    "network-flow-analysis-narrow-query-controls",
  );
  await page
    .getByTestId(networkAnalysisTestId("advanced-filters"))
    .locator("summary")
    .click();
  await page.getByTestId(networkAnalysisTestId("mode-graph")).click();
  // Returning from Rows starts a fresh exploration read. Let it finish before
  // detaching exploration so Save current graph has a deterministic source.
  await expect(
    page.getByTestId(networkAnalysisEdgeTestIdPattern()).first(),
  ).toBeVisible();
  await page.getByTestId(networkAnalysisTestId("graph-surface-saved")).click();
  await page.setViewportSize({ width: 768, height: 640 });
  await assertViewportVisualRegression(
    page,
    "network-flow-analysis-compact-saved-graphs",
  );
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.getByTestId(networkAnalysisTestId("delete-trigger")).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("delete-dialog")),
  ).toBeVisible();
  await assertViewportVisualRegression(
    page,
    "network-flow-analysis-delete-dialog",
  );
});

// Network Flow NF-REQ-054g: the seeded arrival from Open in Network Analysis
// on an IPv4 Indicator, with one endpoint filter over every active table.
// Seeded rows follow workspace order (import order), so the matches of both
// tables keep their places between runs although table identifiers differ;
// flow time order would interleave them.
test("Capture the seeded Network Analysis arrival from an IPv4 Indicator at the deterministic desktop viewport.", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  const seed = "198.51.100.7";
  const incidentId = await openClaimedNetworkAnalysis(
    page,
    "NETWORKFLOWSEEDVISUAL",
  );
  const header =
    "Start Time,End Time,Source IP,Destination IP,Source Port,Destination Port,Protocol,Bytes,Packets";
  const tables = [
    [
      "visual-seeded-first",
      [seed, "203.0.113.10"],
      ["192.0.2.10", "192.0.2.11"],
      ["192.0.2.14", seed],
    ],
    [
      "visual-seeded-second",
      ["192.0.2.12", "192.0.2.13"],
      [seed, "192.0.2.15"],
    ],
  ] as const;
  for (const [name, ...flows] of tables)
    await importNetworkFlowCSV(page, {
      displayName: name,
      file: {
        name: `${name}.csv`,
        mimeType: "text/csv",
        buffer: Buffer.from(
          `${[
            header,
            ...flows.map(
              ([a, b], index) =>
                `2026-07-10T0${index}:00:00Z,2026-07-10T0${index}:01:00Z,${a},${b},443,${5000 + index},6,${100 + index},1`,
            ),
          ].join("\n")}\n`,
        ),
      },
    });
  const indicator = await createViewRow(
    page,
    incidentId,
    indicatorsViewSchemaId,
    {
      client_txn_id: uniqueTxn("NETWORKFLOWSEEDVISUAL-INDICATOR"),
      "indicator.indicator_type": "ipv4_addr",
      "indicator.value_kind": "atomic",
      "indicator.display_value": seed,
    },
  );
  await navigateVisualApplication(
    page,
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(
      indicatorsViewSchemaId,
    )}`,
  );
  await expect(
    page.getByTestId(gridShellTestId(indicatorsViewSchemaId)),
  ).toBeVisible();
  await openGenericInspectorForRecord(
    page,
    indicatorsViewSchemaId,
    indicator.record_id,
  );
  await page
    .locator(
      `aside[data-inspector-state="ready"][data-record-id="${indicator.record_id}"]`,
    )
    .locator(
      '[data-record-context-entry="network_flow_activity.flows_for_ip_indicator"]',
    )
    .click();
  const seeded = page.getByTestId(networkAnalysisTestId("seeded-results"));
  await expect(seeded).toBeVisible();
  await expect(
    seeded.getByTestId(networkAnalysisTestId("seeded-scope")),
  ).toHaveText(
    "Flows with this address as either endpoint in all 2 active tables.",
  );
  // The first table's matches, then the second table's.
  const counterparts = ["203.0.113.10", "192.0.2.14", "192.0.2.15"];
  for (const counterpart of counterparts)
    await expect(seeded.getByText(counterpart, { exact: true })).toBeVisible();
  await expect(
    seeded.getByText(/^(?:203\.0\.113\.10|192\.0\.2\.1[45])$/u),
  ).toHaveText(counterparts);
  for (const other of ["192.0.2.11", "192.0.2.13"])
    await expect(seeded.getByText(other, { exact: true })).toHaveCount(0);
  await expect(page.getByLabel("Endpoint IP value")).toHaveValue(seed);
  await assertViewportVisualRegression(
    page,
    "network-flow-analysis-seeded-arrival",
  );
});
