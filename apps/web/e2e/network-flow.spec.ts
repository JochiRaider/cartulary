import { Buffer } from "node:buffer";
import type { HTTPOperationResponse } from "@cartulary/protocol-ts/http";
import {
  type GraphViewGetV6,
  networkFlowDecoders,
} from "@cartulary/protocol-ts/network-flow";
import {
  networkAnalysisEdgeTestIdPattern,
  networkAnalysisSavedGraphEdgeTestIdPattern,
  networkAnalysisSavedGraphTestId,
  networkAnalysisSavedGraphVertexTestIdPattern,
  networkAnalysisTestId,
  networkAnalysisVertexTestIdPattern,
  surfaceTabTestId,
  workbookPresenceSummaryTestId,
} from "@cartulary/ui-contracts";
import type { Locator, Page, Request, Route } from "@playwright/test";
import { test as base, expect } from "./fixtures";
import { csrfHeaders } from "./support/auth/browserSession";
import {
  expectNetworkFlowRuntimeProfile,
  importNetworkFlowCSV,
  type NetworkFlowFixtureFields,
  networkFlowFixtureSetup,
  openClaimedNetworkAnalysis,
  openGraphLists,
  openGraphQueryControls,
  openNetworkFlowIncident,
} from "./support/extensions/network_flow_activity/workspace";
import { currentLifecycle, lifecycleAction } from "./support/incidentLifecycle";
import { fetchOwnedJobResponse } from "./support/jobs/ownership";
import { responseBarrier } from "./support/runtime/cleanup";
import { apiBase } from "./support/runtime/configuration";
import { uniqueTxn } from "./support/runtime/fixtureIdentity";
import { settledExpansion } from "./support/runtime/settledAlternative";
import { settledAttribute } from "./support/runtime/settledRead";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { acceptedBody } from "./support/transport/acceptedBody";
import { installIncidentSocketMonitor } from "./support/transport/incidentSocket";
import {
  awaitResponseBarrier,
  fulfillOperationError,
  installOwnedRoute,
  removeOwnedRoute,
} from "./support/transport/requestInterception";
import { settledRequest } from "./support/transport/settledRequest";
import {
  expectNetworkAnalysisRowsFloor,
  expectNetworkAnalysisSavedGraphsGeometry,
  expectOneNetworkAnalysisPrimary,
} from "./support/workbook/presentationGeometry";
import { openRecoveryItem, recoveryEntry } from "./support/workbook/recovery";
import { expectStatusStripIntact } from "./support/workbook/responsiveControls";

const test = base.extend<NetworkFlowFixtureFields>(networkFlowFixtureSetup);

function nextSavedGraphResult(page: Page) {
  return page
    .waitForResponse(
      (response) =>
        response.request().method() === "GET" &&
        /\/network-flow\/graph-views\/[^/]+\/result$/u.test(response.url()) &&
        response.status() === 200,
    )
    .then(async (response) => {
      const decoded = networkFlowDecoders.graphViewResult.decode(
        (await response.json()).data,
      );
      if (!decoded.ok) throw new Error(JSON.stringify(decoded.error));
      return {
        response: decoded.value,
        graphId: decoded.value.graph_view.graph_view_id,
        generation: decoded.value.graph_view.materialization_generation,
        jobId: decoded.value.graph_view.latest_job_id,
        projection: decoded.value.result.graph_projection_result,
        projectionId:
          decoded.value.result.graph_projection_result.projection_result_id,
      };
    });
}

async function expectSavedGraphResult(
  panel: Locator,
  identity: { graphId: string; projectionId: string },
) {
  await expect(
    panel.getByTestId(networkAnalysisSavedGraphTestId(identity.graphId)),
  ).toHaveAttribute("aria-current", "true");
  const result = panel.getByTestId(networkAnalysisTestId("saved-graph-result"));
  await expect(result).toHaveAttribute("data-graph-view-id", identity.graphId);
  await expect(result).toHaveAttribute(
    "data-projection-result-id",
    identity.projectionId,
  );
  await expect(result).toBeVisible();
}

test("Network Analysis authors lossless typed queries and applies exact row and graph scopes", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NFQUERY");
  const fixture =
    [
      "Start Time,End Time,Source IP,Destination IP,Source Port,Destination Port,Protocol,Bytes,Packets,Input Interface,Output Interface",
      "2026-07-10T12:00:00Z,2026-07-10T12:00:00Z,192.0.2.1,192.0.2.2,443,80,6,18446744073709551615,1,01,out",
      "2026-07-10T12:00:00.000001Z,2026-07-10T12:01:00Z,192.0.2.1,192.0.2.2,53,80,17,9007199254740993,2,1,out",
      "2026-07-10T11:59:59Z,2026-07-10T12:00:00Z,192.0.2.1,192.0.2.2,0,80,1,0,3,,out",
      "2026-07-10T12:01:00Z,2026-07-10T12:01:05Z,192.0.2.1,192.0.2.2,443,80,6,42,4,01,out",
      "2026-07-10T12:00:30Z,2026-07-10T12:00:31Z,192.0.2.1,192.0.2.2,53,80,17,100,5,1,out",
      "2026-07-10T12:00:30Z,2026-07-10T12:00:31Z,invalid,192.0.2.2,53,80,17,100,5,1,out",
      "2026-07-10T12:00:30Z,2026-07-10T12:00:31Z,192.0.2.1,invalid,53,80,17,100,5,1,out",
    ].join("\n") + "\n";
  await importNetworkFlowCSV(page, {
    displayName: "query-a",
    file: {
      name: "query.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(fixture),
    },
  });
  const advanced = page.getByTestId(networkAnalysisTestId("advanced-filters"));
  const apply = page.getByRole("button", { name: "Apply query", exact: true });
  const requests: string[] = [];
  page.on("request", (request) => {
    if (/\/tables\/nft_[^/]+\/query$/.test(request.url()))
      requests.push(request.postData() ?? "");
  });
  const closeAdvanced = async () => {
    if ((await settledExpansion(advanced, "shared_step_entry")) === "expanded")
      await advanced.locator("summary").click();
    await expect(advanced).not.toHaveAttribute("open");
  };
  const add = async (field: string, op: string) => {
    if ((await settledExpansion(advanced, "shared_step_entry")) === "collapsed")
      await advanced.locator("summary").click();
    await expect(advanced).toHaveAttribute("open");
    await advanced
      .getByRole("button", { name: "Add filter", exact: true })
      .click();
    const editor = advanced
      .locator("fieldset")
      .filter({ has: page.getByLabel("Field", { exact: true }) })
      .last();
    await editor.getByLabel("Field", { exact: true }).selectOption(field);
    await editor.getByLabel("Operator", { exact: true }).selectOption(op);
    return editor;
  };
  const applyRows = async (expected: number[]) => {
    await closeAdvanced();
    const response = page.waitForResponse(
      (r) =>
        /\/tables\/nft_[^/]+\/query$/.test(r.url()) &&
        r.request().method() === "POST",
    );
    await apply.click();
    const result = await response;
    expect(result.status()).toBe(200);
    const body = await result.json();
    expect(
      body.data.rows
        .map((row: { source_row_number: number }) => row.source_row_number)
        .sort((a: number, b: number) => a - b),
    ).toEqual(expected);
    await expect(
      page.getByRole("status").filter({ hasText: "Query applied." }),
    ).toBeVisible();
    return body.data.rows as {
      "network_flow.bytes_count": string;
      source_row_number: number;
    }[];
  };
  const clear = async () => {
    await closeAdvanced();
    const response = page.waitForResponse((r) =>
      /\/tables\/nft_[^/]+\/query$/.test(r.url()),
    );
    await page
      .getByRole("button", { name: "Clear query", exact: true })
      .click();
    expect((await response).status()).toBe(200);
  };
  let editor = await add("network_flow.ip_protocol", "in");
  await editor.getByLabel("Value 1", { exact: true }).fill("6");
  await editor.getByRole("button", { name: "Add value", exact: true }).click();
  await editor.getByLabel("Value 2", { exact: true }).fill("17");
  await applyRows([2, 3, 5, 6]);
  const count = requests.length;
  await apply.focus();
  await apply.press("Enter");
  await expect(
    page.getByRole("status").filter({ hasText: "Query applied." }),
  ).toBeVisible();
  await page.getByLabel("Endpoint IP value").fill("192.0.2.1");
  await applyRows([2, 3, 5, 6]);
  expect(requests).toHaveLength(count + 1);
  expect(JSON.parse(requests.at(-1) ?? "{}").filters).toContainEqual({
    field_key: "network_flow.ip_protocol",
    op: "in",
    value: [6, 17],
  });
  editor = await add("network_flow.bytes_count", "eq");
  await editor
    .getByLabel("Value", { exact: true })
    .fill("18446744073709551615");
  expect((await applyRows([2]))[0]?.["network_flow.bytes_count"]).toBe(
    "18446744073709551615",
  );
  await advanced.locator("summary").click();
  await advanced.getByRole("button", { name: /Edit bytes count eq/ }).click();
  await advanced
    .getByLabel("Value", { exact: true })
    .fill("18446744073709551616");
  await closeAdvanced();
  const beforeInvalid = requests.length;
  await apply.focus();
  await apply.press("Enter");
  await expect(advanced.getByLabel("Value", { exact: true })).toBeFocused();
  await expect(advanced.getByLabel("Value", { exact: true })).toHaveAttribute(
    "aria-invalid",
    "true",
  );
  expect(requests).toHaveLength(beforeInvalid);
  await expect(
    advanced.getByLabel("Value", { exact: true }),
  ).toHaveAccessibleDescription(
    /Enter an integer from 0 through 18446744073709551615/,
  );
  await expect(
    page.getByRole("alert").filter({ hasText: "Enter an integer" }),
  ).toBeVisible();
  await closeAdvanced();
  const appliedSummary = page.locator("details").filter({
    has: page.locator("summary").filter({ hasText: /^Applied filters/ }),
  });
  await appliedSummary.locator("summary").click();
  await expect(appliedSummary).toContainText(
    'bytes count eq "18446744073709551615"',
  );
  await appliedSummary.locator("summary").click();
  await clear();
  editor = await add("network_flow.bytes_count", "range");
  await editor.getByLabel("At most (inclusive)").fill("42");
  await applyRows([4, 5]);
  await advanced.locator("summary").click();
  await editor.getByLabel("At least (inclusive)").fill("42");
  await applyRows([5]);
  await clear();
  editor = await add("network_flow.input_interface", "is_null");
  await applyRows([4]);
  expect(JSON.parse(requests.at(-1) ?? "{}").filters).toEqual([
    { field_key: "network_flow.input_interface", op: "is_null" },
  ]);
  await clear();
  await page.getByTestId(networkAnalysisTestId("mode-rejected")).click();
  await page
    .getByRole("button", { name: "Add error code", exact: true })
    .click();
  await page
    .getByLabel("Error code 1", { exact: true })
    .selectOption("network_flow_invalid_ip");
  await page
    .getByRole("button", { name: "Add field key", exact: true })
    .click();
  await page
    .getByLabel("Field key 1", { exact: true })
    .selectOption("network_flow.input_first_ip");
  await page
    .getByRole("button", { name: "Add field key", exact: true })
    .click();
  await page
    .getByLabel("Field key 2", { exact: true })
    .selectOption("network_flow.input_second_ip");
  await page.getByLabel("First source row").fill("7");
  await page.getByLabel("Last source row").fill("8");
  const diagnosticsResponse = page.waitForResponse((r) =>
    r.url().endsWith("/rejected-rows/query"),
  );
  await page
    .getByRole("button", { name: "Apply diagnostics query", exact: true })
    .click();
  const diagnostics = await diagnosticsResponse;
  expect(diagnostics.status()).toBe(200);
  expect(
    (await diagnostics.json()).data.diagnostics
      .map((d: { source_row_number: number }) => d.source_row_number)
      .toSorted(),
  ).toEqual([7, 8]);
  expect(
    JSON.parse(diagnostics.request().postData() ?? "{}").field_keys,
  ).toEqual(["network_flow.input_first_ip", "network_flow.input_second_ip"]);
  await page.getByTestId(networkAnalysisTestId("mode-rows")).click();
  editor = await add("network_flow.input_interface", "eq");
  await editor.getByLabel("Value", { exact: true }).fill("x".repeat(256));
  const popup = advanced.locator(".network-flow-popover");
  expect(
    await popup.evaluate(
      (element) => element.scrollWidth <= element.clientWidth + 1,
    ),
  ).toBe(true);
  await applyRows([]);
  await advanced.locator("summary").click();
  const beforeRemoval = requests.length;
  await advanced
    .getByRole("button", { name: /Remove input interface eq/ })
    .click();
  await applyRows([2, 3, 4, 5, 6]);
  expect(requests).toHaveLength(beforeRemoval + 1);
  await page.getByLabel("Flow overlap starts at").fill("2026-07-10T12:00:00Z");
  await page
    .getByLabel("Flow overlap ends before")
    .fill("2026-07-10T12:01:00Z");
  await applyRows([2, 3, 4, 6]);
  const graphResponse = page.waitForResponse((r) =>
    r.url().endsWith("/graphs/query"),
  );
  await page.getByTestId(networkAnalysisTestId("mode-graph")).click();
  const graph = await (await graphResponse).json();
  expect(
    graph.data.edge_annotations.reduce(
      (sum: number, edge: { example_refs_total_count: number }) =>
        sum + edge.example_refs_total_count,
      0,
    ),
  ).toBe(4);
  await openGraphQueryControls(page);
  await page.getByLabel("Time buckets").check();
  const temporalResponse = page.waitForResponse((r) =>
    r.url().endsWith("/graphs/query"),
  );
  await apply.click();
  const temporal = await temporalResponse;
  expect(temporal.status()).toBe(200);
  expect(
    (await temporal.json()).data.result_variant.time_buckets[0]
      .contributing_row_count,
  ).toBe(3);
  await page.getByTestId(networkAnalysisTestId("mode-rows")).click();
  await clear();
  await importNetworkFlowCSV(page, {
    displayName: "query-b",
    file: networkFlowMinimalCSV,
  });
  await openGraphLists(page);
  await expect(
    page.getByTestId(networkAnalysisVertexTestIdPattern()).first(),
  ).toBeVisible();
  await openGraphQueryControls(page);
  const scope = page.getByTestId(networkAnalysisTestId("graph-scope"));
  await scope.getByLabel("Selected tables", { exact: true }).check();
  await scope.getByLabel("query-a", { exact: true }).check();
  await scope.getByLabel("query-b", { exact: true }).check();
  const scopedResponse = page.waitForResponse((r) =>
    r.url().endsWith("/graphs/query"),
  );
  await apply.click();
  const scoped = await scopedResponse;
  expect(scoped.status()).toBe(200);
  const scopedBody = await scoped.json();
  const selected = JSON.parse(scoped.request().postData() ?? "{}").table_scope
    .selected_table_ids;
  expect(selected).toHaveLength(2);
  expect(scopedBody.data.semantic_query.selected_table_ids.toSorted()).toEqual(
    selected.toSorted(),
  );
  // query-a accepts five rows; the canonical minimal bundle accepts one.
  // Check both source contributions so a missing table cannot hide in a total.
  expect(
    scopedBody.data.source_table_refs
      .map((table: { row_count_accepted: number }) => table.row_count_accepted)
      .toSorted((a: number, b: number) => a - b),
  ).toEqual([1, 5]);
  expect(
    scopedBody.data.edge_annotations.reduce(
      (sum: number, edge: { example_refs_total_count: number }) =>
        sum + edge.example_refs_total_count,
      0,
    ),
  ).toBe(6);
});

test("Network Analysis links compatible targets and recovers exact committed requests across workspace departure", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NFLINKRECOVERY");
  await importNetworkFlowCSV(page, {
    displayName: "link-source",
    file: networkFlowMinimalCSV,
  });
  const sourceCell = page
    .getByRole("gridcell", { name: /Endpoint A IP: 192\.0\.2\.10/u })
    .first();
  await sourceCell.click();
  const trigger = page.getByRole("button", {
    name: "Link 1 selected row",
    exact: true,
  });
  await trigger.focus();
  await trigger.press("Enter");
  const dialog = page.getByTestId(
    networkAnalysisTestId("indicator-link-dialog"),
  );
  const confirmation = page.getByTestId(
    networkAnalysisTestId("indicator-link-confirmation"),
  );
  const submit = page.getByTestId(
    networkAnalysisTestId("indicator-link-submit"),
  );
  await expect(
    page
      .getByRole("region", { name: "Recovery navigation", exact: true })
      .locator(":scope > h2"),
  ).toBeFocused();
  await confirmation.fill("192.0.2.10 ");
  await confirmation.press("Enter");
  await expect(confirmation).toHaveAttribute("aria-invalid", "true");
  await expect(
    dialog.getByText(/Enter the canonical candidate exactly/u),
  ).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  await expect(trigger).toBeFocused();
  await trigger.press("Enter");
  await confirmation.fill("192.0.2.10");
  const requests: string[] = [];
  let loseReceipt = true;
  let committedBinding = "";
  await installOwnedRoute(
    page,
    "**/network-flow/indicator-links",
    async (route) => {
      requests.push(route.request().postData() ?? "");
      const response = await route.fetch();
      if (loseReceipt) {
        loseReceipt = false;
        expect(response.status()).toBe(201);
        committedBinding = (await response.json()).data.binding
          .network_flow_indicator_binding_id;
        await route.abort("failed");
      } else await route.fulfill({ response });
    },
  );
  await submit.press("Enter");
  await expect(dialog.getByRole("alert")).toContainText("may have been made");
  await page.keyboard.press("Escape");
  await page
    .getByTestId(surfaceTabTestId("cartulary.view.timeline.v2"))
    .click();
  const recovery = recoveryEntry(page);
  await expect(recovery).toBeVisible();
  await recovery.focus();
  await openRecoveryItem(page, /^Indicator link ·/);
  await expect(dialog).toBeVisible();
  await dialog
    .getByRole("button", { name: "Send again", exact: true })
    .press("Enter");
  await expect(dialog.getByRole("status")).toHaveText(
    "Indicator link created.",
  );
  await expect(
    dialog.getByRole("region", { name: "Indicator link result" }),
  ).toHaveAttribute("data-indicator-link-id", committedBinding);
  await expect(dialog).toContainText(
    "Recovered by sending the original request again.",
  );
  expect(requests).toHaveLength(2);
  expect(requests[1]).toBe(requests[0]);
  await dialog
    .getByRole("button", { name: "Done", exact: true })
    .press("Enter");
  await expect(recovery).toHaveText("Recovery (0)");
  await expect(recovery).toBeFocused();
  await page.getByRole("button", { name: "More views", exact: true }).click();
  await page.getByTestId(networkAnalysisTestId("tab")).click();
  await sourceCell.click();
  await trigger.click();
  await dialog.getByLabel("Existing indicator", { exact: true }).check();
  const choices = dialog.getByLabel("Compatible indicators on this page", {
    exact: true,
  });
  await expect(choices.locator("option")).toHaveCount(2);
  await choices.focus();
  await choices.press("ArrowDown");
  await choices.press("Enter");
  await expect(
    dialog.getByLabel("Known indicator ID (alternative)"),
  ).not.toHaveValue("");
  await confirmation.fill("192.0.2.10");
  await confirmation.press("Enter");
  await expect(dialog.getByRole("status")).toHaveText(
    "Existing indicator link reused.",
  );
  await expect(
    dialog.getByRole("region", { name: "Indicator link result" }),
  ).toHaveAttribute("data-indicator-link-id", committedBinding);
  expect(requests).toHaveLength(3);
  expect(JSON.parse(requests[2] ?? "{}").client_txn_id).not.toBe(
    JSON.parse(requests[0] ?? "{}").client_txn_id,
  );
  await test.info().attach("indicator-link-reused-receipt", {
    body: await dialog.screenshot(),
    contentType: "image/png",
  });
  await dialog
    .getByRole("button", { name: "Done", exact: true })
    .press("Enter");
  await openGraphLists(page);
  await page
    .getByTestId(networkAnalysisEdgeTestIdPattern())
    .first()
    .getByRole("button", { name: /^Select edge/u })
    .click();
  await page
    .getByRole("button", { name: "Link endpoint B", exact: true })
    .click();
  const value = await dialog.locator(".network-flow-link-value").innerText();
  await confirmation.fill(value);
  await confirmation.press("Enter");
  await expect(dialog.getByRole("status")).toHaveText(
    "Indicator link created.",
  );
  await dialog
    .getByRole("button", { name: "Done", exact: true })
    .press("Enter");
});

test("Network Flow unclaimed workspace remains unavailable", async ({
  page,
}) => {
  expectNetworkFlowRuntimeProfile("default");
  const incidentId = await openNetworkFlowIncident(page, "NFAC001");

  await expect(page.getByTestId(networkAnalysisTestId("tab"))).toHaveCount(0);
  const response = await page.request.get(
    `${apiBase}/api/v1/incidents/${incidentId}/network-flow/tables`,
  );
  expect(response.status()).toBe(404);
});

test("Network Analysis claimed empty state exposes import entry", async ({
  page,
}) => {
  const incidentId = await openClaimedNetworkAnalysis(page, "NFAC002");

  await expect(
    page.getByTestId(networkAnalysisTestId("workspace")),
  ).toHaveAttribute("data-extension-profile-id", "network_flow_activity");
  await expect(
    page.getByLabel("Empty Network Analysis workspace"),
  ).toBeVisible();
  // The empty state's own import entry is the view's one primary command
  // (Design §13.1). The header's entry is secondary in every state.
  await expectOneNetworkAnalysisPrimary(page, "Import NetFlow CSV");
  await expect(
    page
      .getByLabel("Empty Network Analysis workspace")
      .getByRole("button", { name: "Import NetFlow CSV", exact: true }),
  ).toHaveAttribute("data-ct-tone", "primary");
  await expect(
    page.getByTestId(networkAnalysisTestId("import-trigger")),
  ).toHaveAttribute("data-ct-tone", "secondary");
  const duplicate = await page.context().newPage();
  try {
    await duplicate.goto(`/?incident_id=${incidentId}`);
    await duplicate
      .getByRole("button", { name: "More views", exact: true })
      .click();
    await duplicate.getByTestId(networkAnalysisTestId("tab")).click();
    await expect(
      duplicate.getByTestId(networkAnalysisTestId("workspace")),
    ).toBeVisible();
    await expect(
      page.getByTestId(workbookPresenceSummaryTestId()),
    ).toHaveAccessibleName(/^1 collaborator present on this sheet/);
    await expect(
      page.getByRole("img", {
        name: /^\d+ collaborators? (on this row|editing .+ on this row)/,
      }),
    ).toHaveCount(0);
    await duplicate.goto(
      `/?incident_id=${incidentId}&view_schema_id=cartulary.view.timeline.v2`,
    );
    await expect(
      page.getByTestId(workbookPresenceSummaryTestId()),
    ).toHaveAccessibleName(/^0 collaborators/);
  } finally {
    await duplicate.close();
  }
});

test("Network Analysis import creates one inner table tab", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NFAC006");
  await importNetworkFlowCSV(page, {
    displayName: "cisco-sna-minimal",
    file: networkFlowMinimalCSV,
  });

  await expect(
    page.getByRole("tab", { name: /cisco-sna-minimal/ }),
  ).toHaveCount(1);
  await expect(page.getByTestId(networkAnalysisTestId("status"))).toContainText(
    "1 active table",
  );
  await expect(
    page.getByTestId(networkAnalysisTestId("accepted-grid")),
  ).toBeVisible();
});

test("Network Analysis recovers discovery selection exact apply and published table handoff", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NFRECOVERY");
  let uploads = 0,
    approvals = 0,
    sourceFailures = 0,
    observationFailures = 0;
  let applyJobId = "",
    blockTables = false;
  const selections: unknown[] = [],
    applies: unknown[] = [];
  page.on("request", (request) => {
    if (
      request.method() === "POST" &&
      request.url().endsWith("/api/v1/import-sessions")
    )
      uploads++;
    if (request.method() === "PUT" && request.url().endsWith("/mapping"))
      approvals++;
  });
  await installOwnedRoute(
    page,
    "**/api/v1/import-sessions/*/units/*/source-inspection",
    async (route) => {
      if (sourceFailures++ === 0) await route.abort("failed");
      else await route.continue();
    },
  );
  await installOwnedRoute(
    page,
    "**/api/v1/import-sessions/*/units/*/select",
    async (route) => {
      selections.push(route.request().postDataJSON());
      if (selections.length === 1)
        await fulfillOperationError(
          route,
          "selectImportUnit",
          409,
          "import_apply_blocked",
          {
            message: "Selection must be retried.",
            details: { reason_code: "unit_not_ready" },
          },
        );
      else await route.continue();
    },
  );
  await installOwnedRoute(
    page,
    "**/api/v1/import-sessions/*/apply",
    async (route) => {
      applies.push(route.request().postDataJSON());
      if (applies.length === 1) {
        const response = await fetchOwnedJobResponse(page, route);
        expect(response.status()).toBe(202);
        applyJobId = (await response.json()).data.job_id;
        blockTables = true;
        await route.abort("failed");
      } else
        await route.fulfill({
          response: await fetchOwnedJobResponse(page, route),
        });
    },
  );
  await installOwnedRoute(page, "**/api/v1/jobs/*", async (route) => {
    if (
      applyJobId &&
      route.request().url().endsWith(applyJobId) &&
      observationFailures++ === 0
    )
      await route.abort("failed");
    else await route.continue();
  });
  await installOwnedRoute(page, "**/network-flow/tables", async (route) => {
    if (blockTables) await route.abort("failed");
    else await route.continue();
  });
  await page
    .getByTestId(networkAnalysisTestId("import-input"))
    .setInputFiles(networkFlowMinimalCSV);
  const dialog = page.getByTestId(networkAnalysisTestId("mapping-dialog"));
  await dialog
    .getByTestId(networkAnalysisTestId("import-source-reload"))
    .click();
  await dialog
    .getByTestId(networkAnalysisTestId("mapping-display-name"))
    .fill("recovered-table");
  await dialog.getByTestId(networkAnalysisTestId("mapping-preview")).click();
  await expect(
    dialog.getByTestId(networkAnalysisTestId("mapping-preview-summary")),
  ).toContainText("only the preview slice");
  await dialog.getByTestId(networkAnalysisTestId("mapping-apply")).click();
  await expect(
    dialog.getByTestId(networkAnalysisTestId("import-progress")),
  ).toContainText("selecting");
  await dialog.getByTestId(networkAnalysisTestId("import-replay")).click();
  await expect(
    dialog.getByTestId(networkAnalysisTestId("import-replay")),
  ).toHaveText("Send again");
  await expect(
    dialog.getByTestId(networkAnalysisTestId("mapping-preview")),
  ).toBeDisabled();
  await dialog.getByTestId(networkAnalysisTestId("import-replay")).click();
  await dialog.getByTestId(networkAnalysisTestId("import-resume")).click();
  await expect(
    dialog.getByTestId(networkAnalysisTestId("import-progress")),
  ).toContainText("Import succeeded");
  blockTables = false;
  await dialog.getByTestId(networkAnalysisTestId("import-handoff")).click();
  await expect(dialog).toHaveCount(0);
  await expect(
    page.getByRole("tab", { name: /recovered-table/u }),
  ).toHaveAttribute("aria-selected", "true");
  expect(uploads).toBe(1);
  expect(approvals).toBe(1);
  expect(selections).toHaveLength(2);
  expect(applies).toHaveLength(2);
  expect(selections[0]).not.toEqual(selections[1]);
  expect(applies[0]).toEqual(applies[1]);
  await page.getByTestId(networkAnalysisTestId("import-trigger")).click();
  await dialog
    .getByRole("button", { name: "Start another import", exact: true })
    .click();
  await expect(dialog).toHaveCount(0);
  await expect(
    page.getByTestId(networkAnalysisTestId("import-trigger")),
  ).toContainText("Import");
  expect(uploads).toBe(1);
});

test("Network Analysis retains mapping review across workspace departure and incident closure", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  const incidentId = await openClaimedNetworkAnalysis(page, "NFRETAIN");
  const trigger = page.getByTestId(networkAnalysisTestId("import-trigger"));
  await trigger.focus();
  await page
    .getByTestId(networkAnalysisTestId("import-input"))
    .setInputFiles(networkFlowMinimalCSV);
  const dialog = page.getByTestId(networkAnalysisTestId("mapping-dialog"));
  await dialog
    .getByTestId(networkAnalysisTestId("mapping-display-name"))
    .fill("copyable-retained-mapping");
  await dialog.press("Escape");
  await expect(trigger).toBeFocused();
  await page
    .getByTestId(surfaceTabTestId("cartulary.view.timeline.v2"))
    .click();
  await openRecoveryItem(page, /^Network Flow import ·/);
  await expect(
    dialog.getByTestId(networkAnalysisTestId("mapping-display-name")),
  ).toHaveValue("copyable-retained-mapping");
  await dialog.press("Escape");
  await page.getByRole("button", { name: "More views", exact: true }).click();
  await page.getByTestId(networkAnalysisTestId("tab")).click();
  await trigger.click();
  await expect(
    dialog.getByTestId(networkAnalysisTestId("mapping-display-name")),
  ).toHaveValue("copyable-retained-mapping");
  await dialog.press("Escape");
  const incident = await currentLifecycle(page, incidentId);
  expect(
    (
      await lifecycleAction(page, incidentId, "closeIncident", {
        base_incident_version: incident.incident_version,
        client_txn_id: uniqueTxn("nf-close"),
        reason: "Verify retained analytical draft",
      })
    ).ok,
  ).toBe(true);
  await expect(
    page.getByTestId(networkAnalysisTestId("workspace")),
  ).toHaveCount(0);
  await openRecoveryItem(page, /^Network Flow import ·/);
  await expect(dialog).toContainText("Closed, read-only");
  await expect(
    dialog.getByLabel("Kept mapping draft (copy only)"),
  ).toContainText("copyable-retained-mapping");
  await expect(
    dialog.getByTestId(networkAnalysisTestId("mapping-preview")),
  ).toBeDisabled();
  await expect(
    dialog.getByTestId(networkAnalysisTestId("mapping-apply")),
  ).toBeDisabled();
  await expect(
    dialog.getByTestId(networkAnalysisTestId("import-cancel")),
  ).toHaveCount(0);
});

test("Network Analysis soft delete removes active table tab", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NFAC023");
  await importNetworkFlowCSV(page, {
    displayName: "delete-me",
    file: networkFlowMinimalCSV,
  });

  // Virtual time lets the confirmation's clock be run out without waiting;
  // time still flows between steps.
  await page.clock.install();
  await page.getByTestId(networkAnalysisTestId("delete-trigger")).click();
  await page
    .getByTestId(networkAnalysisTestId("delete-confirmation"))
    .fill("delete-me");
  await page.getByTestId(networkAnalysisTestId("delete-confirm")).click();

  // The status states its parts apart: the table count, then the notice.
  const status = page.getByTestId(networkAnalysisTestId("status"));
  await expect(status).toHaveText("0 active tables · delete-me was deleted.");
  // The notice confirms a finished action, so it is timed: the pointer
  // resting on it holds it, and it leaves once its visible time is up.
  await status.getByText("delete-me was deleted.", { exact: true }).hover();
  await page.clock.fastForward(6_000);
  await expect(status).toHaveText("0 active tables · delete-me was deleted.");

  await expect(page.getByRole("tab", { name: /delete-me/ })).toHaveCount(0);
  await expect(
    page.getByTestId(networkAnalysisTestId("accepted-grid")),
  ).toHaveCount(0);
  const empty = page.getByLabel("Empty Network Analysis workspace");
  await expect(empty).toBeVisible();

  // The removal was stated once. When the notice leaves, the count stands
  // alone at once: no second sentence takes five seconds of its own.
  await empty.hover();
  await page.clock.fastForward(5_100);
  await expect(status).toHaveText("0 active tables", { timeout: 2_000 });
});

test("Network Analysis graph mode exposes table selection controls", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NFAC029");
  await importNetworkFlowCSV(page, {
    displayName: "scope-a",
    file: networkFlowMinimalCSV,
  });
  await importNetworkFlowCSV(page, {
    displayName: "scope-b",
    file: networkFlowMinimalCSV,
  });
  // The rows view, then the graph view: the workbook's status strip is whole
  // on both, and More views can leave the workspace by pointer.
  await expectStatusStripIntact(page);
  await page.getByTestId(networkAnalysisTestId("mode-graph")).click();

  // The view opens with its query controls closed to one row.
  const scope = page.getByTestId(networkAnalysisTestId("graph-scope"));
  await expect(scope).toBeHidden();
  await openGraphQueryControls(page);
  await expect(scope).toBeVisible();
  await scope.getByLabel("Selected tables").check();
  await expect(scope.getByRole("checkbox", { name: "scope-b" })).toBeChecked();
  await scope.getByRole("checkbox", { name: "scope-a" }).check();
  await expect(scope.getByRole("checkbox", { name: "scope-a" })).toBeChecked();
  await page.getByRole("button", { name: "Apply query", exact: true }).click();
  await expectStatusStripIntact(page);
});

test("Network Analysis table graph defaults to active-table scope", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NFAC030");
  await importNetworkFlowCSV(page, {
    displayName: "active-scope",
    file: networkFlowMinimalCSV,
  });
  const graphRequest = page.waitForRequest((request) =>
    request.url().endsWith("/network-flow/graphs/query"),
  );
  await page.getByTestId(networkAnalysisTestId("mode-graph")).click();

  const request = await graphRequest;
  const body = requestJSON(request);
  expect(body.table_scope).toMatchObject({ mode: "active_table" });
  expect(
    String((body.table_scope as { active_table_id?: string }).active_table_id),
  ).toMatch(/^nft_[a-z0-9]+$/);
  await openGraphQueryControls(page);
  await expect(
    page
      .getByTestId(networkAnalysisTestId("graph-scope"))
      .getByRole("radio", { name: "Active table", exact: true }),
  ).toBeChecked();
});

test("Network Analysis vertex selection uses stable graph identity", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NFAC036");
  await importNetworkFlowCSV(page, {
    displayName: "vertex-source",
    file: networkFlowMinimalCSV,
  });
  await openGraphLists(page);

  const vertex = page.getByTestId(networkAnalysisVertexTestIdPattern()).first();
  await expect(vertex).toBeVisible();
  const semanticTestId = await settledAttribute(vertex, "data-testid");
  expect(semanticTestId).toMatch(networkAnalysisVertexTestIdPattern());
  await vertex.getByRole("button", { name: /^Select vertex/u }).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("contributor-drawer")),
  ).toBeVisible();
  await page.getByTestId(networkAnalysisTestId("contributor-close")).click();
  await page.getByTestId(networkAnalysisTestId("mode-rows")).click();
  await page.getByTestId(networkAnalysisTestId("mode-graph")).click();
  await expect(page.getByTestId(semanticTestId)).toBeVisible();
});

test("Network Analysis edge selection opens ordered contributor drawer", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NFAC037");
  await importNetworkFlowCSV(page, {
    displayName: "contributors-a",
    file: networkFlowMinimalCSV,
  });
  await importNetworkFlowCSV(page, {
    displayName: "contributors-b",
    file: networkFlowMinimalCSV,
  });
  await openGraphLists(page);
  await openGraphQueryControls(page);
  await page
    .getByTestId(networkAnalysisTestId("graph-scope"))
    .getByLabel("All active tables")
    .check();
  await page.getByRole("button", { name: "Apply query", exact: true }).click();

  const edge = page.getByTestId(networkAnalysisEdgeTestIdPattern()).first();
  await expect(edge).toBeVisible();
  await edge.getByRole("button", { name: /^Select edge/u }).click();
  const drawer = page.getByTestId(networkAnalysisTestId("contributor-drawer"));
  await expect(drawer).toBeVisible();
  await expect(drawer).toContainText(/contributors-a[\s\S]*contributors-b/u);
});

test("Network Analysis saved graphs complete exact-result lifecycle through the real application", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NFGRAPHVIEW");
  await importNetworkFlowCSV(page, {
    displayName: "saved-graph-source",
    file: networkFlowMinimalCSV,
  });
  await openGraphLists(page);
  await expect(
    page.getByTestId(networkAnalysisVertexTestIdPattern()).first(),
  ).toBeVisible();
  await openGraphQueryControls(page);
  await page.getByLabel("Time buckets").check();
  // A refused query leaves the controls open on its fields.
  await page.getByRole("button", { name: "Apply query", exact: true }).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("workspace")).getByRole("alert"),
  ).toContainText("require both UTC range bounds");
  await page.getByLabel("Flow starts at or after").fill("2026-07-10T12:00:00Z");
  await page.getByLabel("Flow starts before").fill("2026-07-10T14:00:00Z");
  const temporalGraphRequest = page.waitForRequest(
    (request) =>
      request.url().endsWith("/network-flow/graphs/query") &&
      request.method() === "POST" &&
      requestJSON(request).schema_id ===
        "cartulary.network_flow.graph_query_request.v3",
  );
  await page.getByTestId(networkAnalysisTestId("accepted-query-apply")).click();
  const temporalBody = requestJSON(await temporalGraphRequest);
  // The view shows no example row reference and asks for none.
  expect(temporalBody.aggregation).toEqual({
    mode: "time_bucket_v1",
    bucket_width_seconds: 3600,
    include_example_row_refs: false,
  });
  const bucketNavigation = page.getByRole("navigation", {
    name: "Time bucket navigation",
  });
  await expect(bucketNavigation).toContainText("Bucket 1 of 2");
  await expect(
    page.getByTestId(networkAnalysisEdgeTestIdPattern()).first(),
  ).toBeVisible();
  await bucketNavigation.getByRole("button", { name: "Next bucket" }).focus();
  await page.keyboard.press("Enter");
  await expect(bucketNavigation).toContainText("0 vertices · 0 edges · 0 rows");
  await expect(
    page.getByTestId(networkAnalysisEdgeTestIdPattern()),
  ).toHaveCount(0);
  await bucketNavigation
    .getByRole("button", { name: "Previous bucket" })
    .focus();
  await page.keyboard.press("Enter");
  await expect(
    page.getByTestId(networkAnalysisEdgeTestIdPattern()).first(),
  ).toBeVisible();
  await page.getByRole("tab", { name: "Saved graphs" }).click();

  const panel = page.getByRole("region", {
    name: "Saved Network Flow graphs",
  });
  await panel.getByRole("button", { name: "Save current graph" }).click();
  await page
    .getByRole("textbox", { name: "Display name" })
    .fill("Evidence graph");
  await page.getByRole("button", { name: "Save graph" }).click();
  await expect(
    panel.getByTestId(networkAnalysisTestId("saved-graph-heading")),
  ).toHaveText("Evidence graph");
  await expect(panel.getByText("Graph built.", { exact: true })).toBeVisible({
    timeout: 15_000,
  });
  await expect(
    page.getByTestId(networkAnalysisSavedGraphVertexTestIdPattern()).first(),
  ).toBeVisible();
  await expect(
    page.getByTestId(networkAnalysisSavedGraphEdgeTestIdPattern()).first(),
  ).toBeVisible();

  await page
    .getByTestId(networkAnalysisSavedGraphVertexTestIdPattern())
    .first()
    .getByRole("button")
    .click();
  const contributors = page.getByRole("complementary", {
    name: "Saved graph contributors",
  });
  await expect(contributors).toBeVisible();
  await expect(contributors).toContainText("Row");
  // One page of vertices, of edges and of contributors draws no paging.
  await expect(
    panel.getByRole("button", { name: "Previous", exact: true }),
  ).toHaveCount(0);
  await expect(panel.getByText(/Page \d+ of \d+/u)).toHaveCount(0);
  // Each list keeps its name when its paging is not drawn.
  await expect(panel.getByText("vertices", { exact: true })).toBeVisible();
  await expect(panel.getByText("edges", { exact: true })).toBeVisible();
  await expect(
    contributors.getByRole("button", { name: "Restart contributors" }),
  ).toBeVisible();
  await expect(
    contributors.getByRole("button", { name: "Next", exact: true }),
  ).toHaveCount(0);
  await expect(contributors.getByText(/^Page \d+/u)).toHaveCount(0);
  await contributors.getByRole("button", { name: "Close" }).click();

  await panel.getByRole("button", { name: "Rename" }).click();
  await page
    .getByRole("textbox", { name: "Display name" })
    .fill("Renamed evidence graph");
  await page.getByRole("button", { name: "Rename graph" }).click();
  await expect(
    panel.getByTestId(networkAnalysisTestId("saved-graph-heading")),
  ).toHaveText("Renamed evidence graph");

  // A build begins and ends while its result is shown. What the result's
  // state says then changes, and the region under it keeps its box, at an
  // inline size too small for the longest statement beside the commands.
  const lifecycleSize = page.viewportSize() ?? { width: 1280, height: 720 };
  await viewportSettlesAt(page, { width: 768, height: 640 });
  const savedRegion = panel
    .getByTestId(networkAnalysisTestId("saved-graph-result"))
    .getByRole("tabpanel");
  const regionBuilt = await savedRegion.boundingBox();
  expect(regionBuilt?.height).toBeGreaterThan(0);

  const refreshObservationBarrier = responseBarrier(page);
  const releaseRefreshObservation = refreshObservationBarrier.release;
  const refreshObservation = refreshObservationBarrier.promise;
  let refreshReadRequested = false;
  const observationRoute = "**/api/v1/jobs/*";
  const holdObservation = async (route: Route) => {
    if (route.request().method() === "GET") {
      refreshReadRequested = true;
      if (!(await awaitResponseBarrier(route, refreshObservation))) return;
    }
    await route.continue();
  };
  await installOwnedRoute(page, observationRoute, holdObservation);
  try {
    await panel.getByRole("button", { name: "Refresh" }).click();
    await page.getByRole("button", { name: "Refresh graph" }).click();
    await expect.poll(() => refreshReadRequested).toBe(true);
    await expect(
      panel.getByText(
        "Showing the last successful result while refresh continues.",
      ),
    ).toBeVisible();
    expect(await savedRegion.boundingBox()).toEqual(regionBuilt);
    // The statement is cut where its line ends, and no part of it lies
    // past the panel's edge.
    await expectNetworkAnalysisSavedGraphsGeometry(page);
    await expect(
      page.getByTestId(networkAnalysisSavedGraphVertexTestIdPattern()).first(),
    ).toBeVisible();

    releaseRefreshObservation();
  } finally {
    refreshObservationBarrier.cancel();
  }
  await expect(panel.getByText("Graph built.", { exact: true })).toBeVisible({
    timeout: 15_000,
  });
  expect(await savedRegion.boundingBox()).toEqual(regionBuilt);
  await viewportSettlesAt(page, lifecycleSize);

  await panel.getByRole("button", { name: "Retire" }).click();
  await page.getByRole("button", { name: "Retire graph" }).click();
  await expect(panel.getByText("No saved graphs yet.")).toBeVisible();
  await expect(
    panel.getByRole("button", { name: "Reload", exact: true }),
  ).toBeFocused();
});

test("Network Analysis saved graphs recover denied replay and withdrawn read authority", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NFGRAPHRECOVERY");
  await importNetworkFlowCSV(page, {
    displayName: "recovery-source",
    file: networkFlowMinimalCSV,
  });
  await openGraphLists(page);
  await expect(
    page.getByTestId(networkAnalysisVertexTestIdPattern()).first(),
  ).toBeVisible();
  await page.getByRole("tab", { name: "Saved graphs" }).click();
  const panel = page.getByRole("region", { name: "Saved Network Flow graphs" });
  const writes: string[] = [];
  let denyList = false;
  let failOperationReads = false;
  await installOwnedRoute(page, "**/api/v1/jobs/*", async (route) => {
    if (failOperationReads && route.request().method() === "GET")
      await route.abort("failed");
    else await route.continue();
  });
  await installOwnedRoute(
    page,
    "**/network-flow/graph-views/*",
    async (route) => {
      if (failOperationReads && route.request().method() === "GET")
        await route.abort("failed");
      else await route.continue();
    },
  );
  await installOwnedRoute(
    page,
    "**/network-flow/graph-views",
    async (route) => {
      if (route.request().method() === "GET") {
        if (failOperationReads) await route.abort("failed");
        else if (denyList)
          await route.fulfill({
            status: 403,
            json: {
              error: {
                code: "authorization_denied",
                status: 403,
                message: "Current read access was withdrawn.",
                request_id: "req-saved-read-denial",
                retryable: false,
                details: {},
              },
            },
          });
        else await route.continue();
        return;
      }
      writes.push(route.request().postData() ?? "");
      if (writes.length === 1) {
        const response = await route.fetch();
        expect(response.status()).toBe(202);
        await route.abort("failed");
      } else if (writes.length === 2) {
        await route.fulfill({
          status: 403,
          json: {
            error: {
              code: "authorization_denied",
              status: 403,
              message: "Replay recovery request denied.",
              request_id: "req-saved-replay-denial",
              retryable: false,
              details: {},
            },
          },
        });
      } else {
        failOperationReads = true;
        await route.continue();
      }
    },
  );
  await panel.getByRole("button", { name: "Save current graph" }).click();
  const dialog = page.getByRole("dialog", { name: "Save current graph" });
  await dialog
    .getByRole("textbox", { name: "Display name" })
    .fill("Recovered evidence");
  await dialog.getByRole("button", { name: "Save graph", exact: true }).click();
  await dialog.getByRole("button", { name: "Send again" }).click();
  // The page words the failure itself, and never with the server's text.
  await expect(dialog.getByRole("alert")).toContainText(
    "You do not have permission for this in this incident.",
  );
  await expect(dialog).not.toContainText("Replay recovery request denied");
  await expect(
    dialog.getByRole("textbox", { name: "Display name" }),
  ).toBeDisabled();
  await expect(dialog).toContainText("The outcome is unknown");
  await dialog.getByRole("button", { name: "Send again" }).click();
  expect(writes).toHaveLength(3);
  expect(new Set(writes).size).toBe(1);
  const recovery = panel.getByRole("region", { name: "Saved graph operation" });
  await expect(recovery).toContainText("Recovered evidence");
  await expect(
    recovery.getByRole("button", { name: "Resume updates" }),
  ).toBeEnabled();
  await expect(dialog).toHaveCount(0);
  failOperationReads = false;
  const recoveredResult = nextSavedGraphResult(page);
  await recovery.getByRole("button", { name: "Resume updates" }).click();
  await recovery
    .getByRole("button", { name: "Reload operation graph" })
    .click();
  await expectSavedGraphResult(panel, await recoveredResult);
  await expect(
    panel.getByTestId(networkAnalysisTestId("saved-graph-heading")),
  ).toHaveText("Recovered evidence");
  const result = panel.getByTestId(networkAnalysisTestId("saved-graph-result"));
  await expect(result).toBeVisible();
  const vertex = page
    .getByTestId(networkAnalysisSavedGraphVertexTestIdPattern())
    .first()
    .getByRole("button");
  let staleContributors = true;
  await installOwnedRoute(
    page,
    "**/network-flow/graph-views/*/contributors/query",
    async (route) => {
      if (staleContributors) {
        staleContributors = false;
        await route.fulfill({
          status: 409,
          json: {
            error: {
              code: "network_flow_graph_query_stale",
              status: 409,
              message: "The binding requires current-state review.",
              request_id: "req-saved-binding",
              retryable: false,
              details: {},
            },
          },
        });
      } else await route.continue();
    },
  );
  await vertex.click();
  await expect(result).toHaveCount(0);
  const declarationRead = page.waitForRequest(
    (request) =>
      request.method() === "GET" &&
      /\/graph-views\/nfgv_[a-f0-9]+$/.test(request.url()),
  );
  await panel.getByRole("button", { name: "Reload saved graph" }).click();
  await declarationRead;
  await expect(result).toBeVisible();
  await vertex.click();
  const contributors = page.getByRole("complementary", {
    name: "Saved graph contributors",
  });
  await expect(contributors).toContainText("Row");
  const retained = await vertex.elementHandle();
  const listReloadSettled = settledRequest(
    page,
    "GET",
    /\/network-flow\/graph-views$/u,
  );
  await panel.getByRole("button", { name: "Reload", exact: true }).click();
  await listReloadSettled;
  await expect(contributors).toContainText("Row");
  expect(
    await vertex.evaluate((node, previous) => node === previous, retained),
  ).toBe(true);
  denyList = true;
  await panel.getByRole("button", { name: "Reload", exact: true }).click();
  await expect(panel.getByRole("alert")).toContainText(
    "You do not have permission for this in this incident.",
  );
  await expect(result).toHaveCount(0);
  await expect(contributors).toHaveCount(0);
  await expect(panel.getByText("No saved graphs yet.")).toHaveCount(0);
  denyList = false;
  await panel.getByRole("button", { name: "Reload", exact: true }).click();
  await expect(result).toBeVisible();
  await retained?.dispose();
});

test("Network Analysis saved graphs fence deferred results and contributors across stable-ID selection", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  const incidentId = await openClaimedNetworkAnalysis(page, "NFGRAPHRACES");
  await importNetworkFlowCSV(page, {
    displayName: "race-source",
    file: networkFlowMinimalCSV,
  });
  await openGraphLists(page);
  await expect(
    page.getByTestId(networkAnalysisVertexTestIdPattern()).first(),
  ).toBeVisible();
  await page.getByRole("tab", { name: "Saved graphs" }).click();
  const panel = page.getByRole("region", { name: "Saved Network Flow graphs" });
  const ids: string[] = [];
  const results: Array<{ graphId: string; projectionId: string }> = [];
  for (let index = 0; index < 2; index++) {
    await panel.getByRole("button", { name: "Save current graph" }).click();
    await page
      .getByRole("textbox", { name: "Display name" })
      .fill("Duplicate graph");
    const accepted = page.waitForResponse(
      (response) =>
        response.request().method() === "POST" &&
        response.url().endsWith("/graph-views"),
    );
    const materialized = nextSavedGraphResult(page);
    await page.getByRole("button", { name: "Save graph", exact: true }).click();
    ids.push((await (await accepted).json()).data.graph_view.graph_view_id);
    const identity = await materialized;
    expect(identity.graphId).toBe(ids[index]);
    results.push(identity);
    await expectSavedGraphResult(panel, identity);
  }
  expect(ids[0]).not.toBe(ids[1]);
  const [firstId, secondId] = ids;
  const [firstResult, secondResult] = results;
  if (!firstId || !secondId || !firstResult || !secondResult)
    throw new Error("Both saved declarations must be acknowledged.");
  const graphA = panel.getByTestId(networkAnalysisSavedGraphTestId(firstId));
  const graphB = panel.getByTestId(networkAnalysisSavedGraphTestId(secondId));
  await expect(graphA).toContainText("Duplicate graph");
  await expect(graphB).toContainText("Duplicate graph");
  await panel.getByRole("button", { name: "Rename", exact: true }).click();
  await page
    .getByRole("textbox", { name: "Display name" })
    .fill("Second graph");
  const confirmation = page.getByRole("dialog", { name: "Rename saved graph" });
  const other = await page.context().newPage();
  try {
    await other.goto(`/?incident_id=${incidentId}`);
    await other
      .getByRole("button", { name: "More views", exact: true })
      .click();
    await other.getByTestId(networkAnalysisTestId("tab")).click();
    await other.getByTestId(networkAnalysisTestId("mode-graph")).click();
    await other.getByRole("tab", { name: "Saved graphs" }).click();
    await other.getByTestId(networkAnalysisSavedGraphTestId(secondId)).click();
    await other
      .getByRole("region", { name: "Saved Network Flow graphs" })
      .getByRole("button", { name: "Rename", exact: true })
      .click();
    await other
      .getByRole("textbox", { name: "Display name" })
      .fill("Remote graph");
    await other
      .getByRole("button", { name: "Rename graph", exact: true })
      .click();
    await expect(graphB).toContainText("Remote graph");
    await expect(confirmation).toContainText("Target: Duplicate graph");
    await confirmation
      .getByRole("button", { name: "Rename graph", exact: true })
      .click();
    await expect(confirmation.getByRole("alert")).toContainText("Review");
    await confirmation
      .getByRole("button", { name: "Review current graph" })
      .click();
    await expect(confirmation).toContainText("Target: Remote graph");
    await expect(
      confirmation.getByRole("textbox", { name: "Display name" }),
    ).toHaveValue("Second graph");
    await confirmation
      .getByRole("button", { name: "Rename graph", exact: true })
      .click();
    await expect(graphB).toContainText("Second graph");
  } finally {
    await other.close();
  }
  let releaseResult = () => {};
  const resultGateBarrier = responseBarrier(page);
  releaseResult = resultGateBarrier.release;
  const resultGate = resultGateBarrier.promise;
  let resultStarted = () => {};
  const resultWaitingBarrier = responseBarrier(page);
  resultStarted = resultWaitingBarrier.release;
  const resultWaiting = resultWaitingBarrier.promise;
  const resultRoute = `**/network-flow/graph-views/${ids[0]}/result`;
  await installOwnedRoute(page, resultRoute, async (route) => {
    const response = await route.fetch();
    resultStarted();
    if (!(await awaitResponseBarrier(route, resultGate))) return;
    await route.fulfill({ response });
  });
  try {
    await graphA.click();
    await resultWaiting;
    const supersededResultSettled = settledRequest(
      page,
      "GET",
      new RegExp(`/network-flow/graph-views/${ids[0]}/result$`, "u"),
    );
    await graphB.click();
    await expect(graphB).toHaveAttribute("aria-current", "true");
    releaseResult();
    await supersededResultSettled;
    await expectSavedGraphResult(panel, secondResult);
    await expect(
      panel.getByTestId(networkAnalysisTestId("saved-graph-heading")),
    ).toHaveText("Second graph");
    await expect(
      panel.getByTestId(networkAnalysisTestId("saved-graph-result")),
    ).toBeVisible();

    releaseResult();

    await removeOwnedRoute(page, resultRoute);
  } finally {
    resultGateBarrier.cancel();
  }
  await graphA.click();
  await expectSavedGraphResult(panel, firstResult);
  await expect(
    panel.getByTestId(networkAnalysisTestId("saved-graph-heading")),
  ).toHaveText("Duplicate graph");
  const vertex = page
    .getByTestId(networkAnalysisSavedGraphVertexTestIdPattern())
    .first()
    .getByRole("button");
  await expect(vertex).toBeVisible();
  let releaseContributors = () => {};
  const contributorGateBarrier = responseBarrier(page);
  releaseContributors = contributorGateBarrier.release;
  const contributorGate = contributorGateBarrier.promise;
  let contributorsStarted = () => {};
  const contributorsWaitingBarrier = responseBarrier(page);
  contributorsStarted = contributorsWaitingBarrier.release;
  const contributorsWaiting = contributorsWaitingBarrier.promise;
  const contributorRoute = `**/network-flow/graph-views/${ids[0]}/contributors/query`;
  await installOwnedRoute(page, contributorRoute, async (route) => {
    const response = await route.fetch();
    contributorsStarted();
    if (!(await awaitResponseBarrier(route, contributorGate))) return;
    await route.fulfill({ response });
  });
  try {
    await vertex.click();
    await contributorsWaiting;
    const supersededContributorsSettled = settledRequest(
      page,
      "POST",
      new RegExp(
        `/network-flow/graph-views/${ids[0]}/contributors/query$`,
        "u",
      ),
    );
    await graphB.click();
    releaseContributors();
    await supersededContributorsSettled;
    await expectSavedGraphResult(panel, secondResult);
    await expect(
      panel.getByTestId(networkAnalysisTestId("saved-graph-heading")),
    ).toHaveText("Second graph");
    await expect(
      panel.getByTestId(networkAnalysisTestId("saved-graph-result")),
    ).toBeVisible();
    await expect(
      page.getByRole("complementary", { name: "Saved graph contributors" }),
    ).toHaveCount(0);
    await expect(graphB).toHaveAttribute("aria-current", "true");

    releaseContributors();

    await removeOwnedRoute(page, contributorRoute);
  } finally {
    contributorGateBarrier.cancel();
  }
  await page
    .getByTestId(networkAnalysisSavedGraphVertexTestIdPattern())
    .first()
    .getByRole("button")
    .click();
  const retainedContributors = page.getByRole("complementary", {
    name: "Saved graph contributors",
  });
  await expect(retainedContributors).toContainText("Row");
  await page.getByTestId(networkAnalysisTestId("delete-trigger")).click();
  await page
    .getByTestId(networkAnalysisTestId("delete-confirmation"))
    .fill("race-source");
  await page.getByTestId(networkAnalysisTestId("delete-confirm")).click();
  await expect(
    panel.getByTestId(networkAnalysisTestId("saved-graph-result")),
  ).toHaveCount(0);
  await expect(retainedContributors).toHaveCount(0);
  await expect(
    panel.getByTestId(networkAnalysisSavedGraphVertexTestIdPattern()),
  ).toHaveCount(0);
});

test("Network Analysis alias collision requires explicit approval", async ({
  page,
}) => {
  const incidentId = await openClaimedNetworkAnalysis(page, "NFAC074");
  const tablesURL = `${apiBase}/api/v1/incidents/${incidentId}/network-flow/tables`;
  const readTables = async () => {
    const response = await page.request.get(tablesURL);
    expect(response.ok()).toBe(true);
    const decoded = networkFlowDecoders.tableList.decode(
      (await response.json()).data,
    );
    if (!decoded.ok) throw new Error(JSON.stringify(decoded.error));
    return decoded.value;
  };
  const before = await readTables();
  await page.getByTestId(networkAnalysisTestId("import-input")).setInputFiles({
    name: "alias-collision.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(aliasCollisionCSV()),
  });

  const dialog = page.getByTestId(networkAnalysisTestId("mapping-dialog"));
  await expect(dialog).toBeVisible();
  await expect(
    dialog
      .getByRole("region", { name: "Source-column mappings" })
      .getByRole("combobox"),
  ).toHaveCount(10);
  expect(
    await dialog
      .getByRole("region", { name: "Source-column mappings" })
      .getByRole("combobox")
      .evaluateAll((elements) =>
        elements.map((element) => element.getAttribute("aria-label")),
      ),
  ).toEqual([
    "Target for Start Time · column 8",
    "Target for End Time · column 9",
    "Target for Source IP · column 3",
    "Target for Source IP · column 4",
    "Target for Destination IP · column 5",
    "Target for Source Port · column 6",
    "Target for Destination Port · column 7",
    "Target for Protocol · column 1",
    "Target for Bytes · column 2",
    "Target for PacKets · column 10",
  ]);
  await expect(
    dialog.getByRole("alert", { name: "Alias collision" }),
  ).toBeVisible();
  await expect(
    page.getByTestId(networkAnalysisTestId("mapping-preview")),
  ).toBeDisabled();
  await viewportSettlesAt(page, { width: 390, height: 480 });
  await expect(
    dialog.getByRole("region", { name: "Mapping requirements" }),
  ).toContainText("Resolve alias collisions");
  expect(
    await dialog.evaluate((node) => node.scrollWidth <= node.clientWidth + 1),
  ).toBe(true);
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await expect(
    dialog.getByLabel("Target for Source IP · column 3"),
  ).toHaveValue("network_flow.input_first_ip");
  await expect(
    dialog.getByLabel("Target for Source IP · column 4"),
  ).toHaveValue("__unmapped__");
  await dialog
    .getByRole("button", { name: "Confirm Source IP · column 3", exact: true })
    .click();
  await expect(
    dialog.getByRole("button", {
      name: "Confirm Source IP · column 3",
      exact: true,
    }),
  ).toHaveCount(0);
  await expect(
    page.getByTestId(networkAnalysisTestId("mapping-preview")),
  ).toBeDisabled();
  await dialog
    .getByRole("button", { name: "Confirm Source IP · column 4", exact: true })
    .click();
  await expect(
    dialog.getByRole("button", {
      name: "Confirm Source IP · column 4",
      exact: true,
    }),
    JSON.stringify({
      policy: await dialog
        .getByTestId(networkAnalysisTestId("mapping-unknown-policy"))
        .inputValue(),
      remaining: await dialog
        .locator('[data-alias-collision="unresolved"] strong')
        .allTextContents(),
      status: await dialog
        .getByTestId(networkAnalysisTestId("import-progress"))
        .getByRole("status")
        .innerText(),
    }),
  ).toHaveCount(0);
  await expect
    .poll(() =>
      dialog
        .locator('[data-alias-collision="unresolved"] strong')
        .allTextContents(),
    )
    .toEqual([]);
  await expect(
    page.getByTestId(networkAnalysisTestId("mapping-preview")),
  ).toBeEnabled();
  await dialog
    .getByLabel("Target for Source IP · column 4")
    .selectOption("network_flow.input_first_ip");
  await expect(
    page.getByTestId(networkAnalysisTestId("mapping-preview")),
  ).toBeDisabled();
  await expect(
    dialog.getByLabel("Target for Source IP · column 3"),
  ).toHaveValue("__unmapped__");
  await dialog
    .getByRole("button", { name: "Confirm Source IP · column 3", exact: true })
    .click();
  await expect(
    page.getByTestId(networkAnalysisTestId("mapping-preview")),
  ).toBeEnabled();
  await dialog
    .getByLabel("Target for Source IP · column 3")
    .selectOption("network_flow.input_first_ip");
  await dialog
    .getByLabel("Target for Source IP · column 4")
    .selectOption("__ignore__");
  await expect(
    dialog.getByRole("alert", { name: "Alias collision" }),
  ).toHaveCount(0);
  await page
    .getByTestId(networkAnalysisTestId("mapping-display-name"))
    .fill("alias-collision-approved");
  await page.getByTestId(networkAnalysisTestId("mapping-preview")).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("mapping-preview-summary")),
  ).toBeVisible();
  await expect(
    page.getByTestId(networkAnalysisTestId("mapping-apply")),
  ).toBeEnabled();
  expect(await readTables()).toEqual(before);
  await page.getByTestId(networkAnalysisTestId("mapping-apply")).click();
  await expect(
    page.getByRole("tab", { name: /alias-collision-approved/ }),
  ).toBeVisible();
});

test("Verify Network Analysis clears protected grid, inspector, graph, contributor, and selection state after lifecycle loss and refetches after recovery.", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  const socketMonitorRef: {
    current: ReturnType<typeof installIncidentSocketMonitor> | null;
  } = { current: null };
  await openClaimedNetworkAnalysis(page, "NETWORKFLOWSTATE", {
    onIncidentCreated: (incidentId) => {
      socketMonitorRef.current = installIncidentSocketMonitor(page, incidentId);
    },
  });
  const lifecycleSocket = socketMonitorRef.current;
  if (lifecycleSocket === null) {
    throw new Error("network_flow_lifecycle_socket_monitor_not_installed");
  }
  await lifecycleSocket.waitForMessage("hello_ack");
  await importNetworkFlowCSV(page, {
    displayName: "lifecycle-source",
    file: networkFlowMinimalCSV,
  });
  await openGraphLists(page);
  const edge = page.getByTestId(networkAnalysisEdgeTestIdPattern()).first();
  await expect(edge).toBeVisible();
  await edge.getByRole("button", { name: /^Select edge/u }).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("contributor-drawer")),
  ).toBeVisible();
  await page.getByTestId(networkAnalysisTestId("contributor-close")).click();

  const deleteEventStartAt = lifecycleSocket.messageCount();
  await page.getByTestId(networkAnalysisTestId("delete-trigger")).click();
  await page
    .getByTestId(networkAnalysisTestId("delete-confirmation"))
    .fill("lifecycle-source");
  await page.getByTestId(networkAnalysisTestId("delete-confirm")).click();

  await expect(
    page.getByTestId(networkAnalysisTestId("contributor-drawer")),
  ).toHaveCount(0);
  await expect(
    page.getByTestId(networkAnalysisEdgeTestIdPattern()),
  ).toHaveCount(0);
  await expect(
    page.getByTestId(networkAnalysisVertexTestIdPattern()),
  ).toHaveCount(0);
  await expect(
    page.getByLabel("Empty Network Analysis workspace"),
  ).toBeVisible();
  await lifecycleSocket.waitForMessage("extension_resource_changed", {
    startAt: deleteEventStartAt,
    matches: (message) =>
      message.payload.extension_profile_id === "network_flow_activity" &&
      message.payload.resource_kind === "network_flow_table" &&
      message.payload.change_kind === "remove" &&
      typeof message.payload.resource_id === "string" &&
      message.payload.resource_id.length > 0,
  });
  await expect(page.getByText("lifecycle-source was deleted.")).toBeVisible();

  await importNetworkFlowCSV(page, {
    displayName: "recovery-source",
    file: networkFlowMinimalCSV,
  });
  await expect(
    page.getByTestId(networkAnalysisTestId("mode-graph")),
  ).toHaveAttribute("aria-selected", "true");
  await expect(page.getByTestId(networkAnalysisTestId("status"))).toContainText(
    "graph stale",
  );
  await page
    .getByRole("button", { name: "Recompute graph", exact: true })
    .click();
  await expect(page.getByText("Graph ready", { exact: true })).toBeVisible();
  await page
    .getByTestId(networkAnalysisVertexTestIdPattern())
    .first()
    .getByRole("button", { name: /^Select vertex/u })
    .click();
  await expect(
    page.getByTestId(networkAnalysisTestId("contributor-drawer")),
  ).toBeVisible();
  await expect(
    page
      .getByTestId(networkAnalysisTestId("contributor-drawer"))
      .getByRole("button", { name: "Refresh page", exact: true }),
  ).toBeEnabled();
  await expect(
    page.getByTestId(networkAnalysisTestId("page-status")),
  ).toHaveText("");
  await page.getByTestId(networkAnalysisTestId("mode-rows")).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("accepted-grid")),
  ).toBeVisible();
  await expect(page.getByRole("tab", { name: /lifecycle-source/ })).toHaveCount(
    0,
  );
  await expect(
    page.getByRole("tab", { name: /recovery-source/ }),
  ).toBeVisible();
});

test("Verify claimed Network Analysis discovery, import, mapping approval, semantic grids, graph, contributors, and lifecycle controls through the real application.", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  await openClaimedNetworkAnalysis(page, "NETWORKFLOWBROWSER");
  await importNetworkFlowCSV(page, {
    displayName: "browser-evidence",
    file: networkFlowMinimalCSV,
  });
  await expect(
    page.getByTestId(networkAnalysisTestId("accepted-grid")),
  ).toBeVisible();
  // A result that fits one page draws no paging and keeps the list's own
  // commands (Design §12.8): rows, the empty Rejected view, contributors.
  const pages = page.getByRole("navigation", {
    name: "Network Flow result pages",
  });
  await expect(
    pages.getByRole("button", { name: "Refresh page", exact: true }),
  ).toBeEnabled();
  await expect(
    pages.getByRole("button", { name: "Previous", exact: true }),
  ).toHaveCount(0);
  await expect(
    pages.getByRole("button", { name: "Next", exact: true }),
  ).toHaveCount(0);
  await expect(pages.getByText(/^Page \d+$/u)).toHaveCount(0);
  await page.getByTestId(networkAnalysisTestId("mode-rejected")).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("rejected-grid")),
  ).toBeVisible();
  await expect(
    pages.getByRole("button", { name: "Refresh page", exact: true }),
  ).toBeEnabled();
  await expect(
    pages.getByRole("button", { name: "Previous", exact: true }),
  ).toHaveCount(0);
  await expect(
    pages.getByRole("button", { name: "Next", exact: true }),
  ).toHaveCount(0);
  await expect(pages.getByText(/^Page \d+$/u)).toHaveCount(0);
  await openGraphLists(page);
  const edge = page.getByTestId(networkAnalysisEdgeTestIdPattern()).first();
  await expect(edge).toBeVisible();
  await expect(page.getByText(/Query totals: 1 table · /u)).toBeVisible();
  await edge.getByRole("button", { name: /^Select edge/u }).click();
  const drawer = page.getByTestId(networkAnalysisTestId("contributor-drawer"));
  await expect(drawer).toBeVisible();
  await expect(
    drawer.getByRole("button", { name: "Refresh page", exact: true }),
  ).toBeEnabled();
  await expect(
    drawer.getByRole("button", { name: "Previous", exact: true }),
  ).toHaveCount(0);
  await expect(
    drawer.getByRole("button", { name: "Next", exact: true }),
  ).toHaveCount(0);
  await expect(drawer.getByText(/^Page \d+$/u)).toHaveCount(0);
  await page.getByTestId(networkAnalysisTestId("contributor-close")).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("rename-trigger")),
  ).toHaveAttribute("data-ct-tone", "secondary");
  await expect(
    page.getByTestId(networkAnalysisTestId("delete-trigger")),
  ).toHaveAttribute("data-ct-tone", "danger");
  await expect(
    page.getByTestId(networkAnalysisTestId("mode-graph")),
  ).toHaveAttribute("aria-selected", "true");
  const appearances = await page
    .getByTestId(networkAnalysisTestId("workspace"))
    .locator(
      ":is([data-ct-field], [data-ct-choice], [data-ct-control]):visible",
    )
    .evaluateAll((controls) =>
      controls.map((control) => {
        const style = getComputedStyle(control);
        return {
          backgroundColor: style.backgroundColor,
          color: style.color,
        };
      }),
    );
  expect(appearances.length).toBeGreaterThan(10);
  for (const appearance of appearances) {
    expect(appearance.backgroundColor).not.toBe("rgb(255, 255, 255)");
    expect(appearance.color).not.toBe("rgb(0, 0, 0)");
  }
});

function requestJSON(request: Request): Record<string, unknown> {
  return JSON.parse(request.postData() ?? "{}") as Record<string, unknown>;
}

function aliasCollisionCSV(): string {
  return [
    "Protocol,Bytes,Source IP,Source IP,Destination IP,Source Port,Destination Port,Start Time,End Time,PacKets",
    "6,1200,192.0.2.10,192.0.2.10,192.0.2.20,443,51515,2026-07-10T12:00:00Z,2026-07-10T12:00:05Z,12",
  ].join("\n");
}

test("Network Analysis table dialogs review peer changes preserve graph context and replay exact lost receipts", async ({
  page,
  networkFlowMinimalCSV,
}) => {
  const socketMonitorRef: {
    current: ReturnType<typeof installIncidentSocketMonitor> | null;
  } = { current: null };
  const incidentId = await openClaimedNetworkAnalysis(
    page,
    "NFTABLECONTINUITY",
    {
      onIncidentCreated: (id) => {
        socketMonitorRef.current = installIncidentSocketMonitor(page, id);
      },
    },
  );
  const tableSocket = socketMonitorRef.current;
  if (tableSocket === null)
    throw new Error("network_flow_table_socket_monitor_not_installed");
  await tableSocket.waitForMessage("hello_ack");
  await importNetworkFlowCSV(page, {
    displayName: "table-source",
    file: networkFlowMinimalCSV,
  });
  const collection = `${apiBase}/api/v1/incidents/${incidentId}/network-flow/tables`;
  const catalog = await (await page.request.get(collection)).json();
  const tableId = catalog.data.tables[0].network_flow_table_id as string;
  const resource = `${collection}/${tableId}`;
  const graphRequests: Request[] = [];
  page.on("request", (request) => {
    if (request.url().endsWith("/network-flow/graphs/query"))
      graphRequests.push(request);
  });
  await openGraphLists(page);
  const edge = page
    .getByTestId(networkAnalysisEdgeTestIdPattern())
    .first()
    .getByRole("button", { name: /^Select edge/u });
  await edge.click();
  const contributors = page.getByRole("complementary", {
    name: /contributors/iu,
  });
  await expect(contributors).toBeVisible();
  const count = graphRequests.length;
  const trigger = page.getByTestId(networkAnalysisTestId("rename-trigger"));
  await trigger.focus();
  await trigger.press("Enter");
  const dialog = page.getByTestId(networkAnalysisTestId("rename-dialog"));
  const input = page.getByTestId(networkAnalysisTestId("rename-input"));
  await expect(
    page
      .getByRole("region", { name: "Recovery navigation", exact: true })
      .locator(":scope > h2"),
  ).toBeFocused();
  await input.fill("😀".repeat(65));
  await input.press("Enter");
  await expect(dialog.getByRole("alert")).toContainText("64 characters");
  await input.fill(" Cafe\u0301 ");
  const peer = await page.request.patch(resource, {
    headers: await csrfHeaders(page),
    data: {
      client_txn_id: uniqueTxn("table-peer"),
      base_table_version: 1,
      display_name: "Peer table",
    },
  });
  expect(peer.status()).toBe(200);
  await expect(
    dialog.getByRole("button", { name: "Review current table" }),
  ).toBeEnabled();
  await expect(input).toHaveValue(" Cafe\u0301 ");
  await expect(
    dialog.getByTestId(networkAnalysisTestId("rename-submit")),
  ).toBeDisabled();
  await dialog
    .getByRole("button", { name: "Review current table" })
    .press("Enter");
  const renameEventStartAt = tableSocket.messageCount();
  await page.getByTestId(networkAnalysisTestId("rename-input")).press("Enter");
  await expect(dialog).toHaveCount(0);
  // Receipt and collaboration delivery settle independently. Observe this
  // rename's invalidation before opening the next draft for fault injection.
  await tableSocket.waitForMessage("extension_resource_changed", {
    startAt: renameEventStartAt,
    matches: (message) =>
      message.payload.extension_profile_id === "network_flow_activity" &&
      message.payload.resource_kind === "network_flow_table" &&
      message.payload.resource_id === tableId &&
      message.payload.reason_code === "renamed",
  });
  await expect(trigger).toBeFocused();
  await expect(page.getByRole("tab", { name: /Café/u })).toBeVisible();
  await expect(contributors).not.toBeVisible();
  await edge.click();
  await expect(contributors).toBeVisible();
  // Sentinel: an app-issued tables read settles through the same request
  // events before the graph-query count is read.
  const tablesRefreshed = settledRequest(
    page,
    "GET",
    /\/network-flow\/tables$/u,
  );
  await page.getByTestId(networkAnalysisTestId("refresh")).click();
  await tablesRefreshed;
  expect(graphRequests).toHaveLength(count);

  const requests: string[] = [];
  let lose = true;
  await installOwnedRoute(
    page,
    `**/network-flow/tables/${tableId}`,
    async (route) => {
      if (route.request().method() !== "PATCH") {
        await route.continue();
        return;
      }
      requests.push(route.request().postData() ?? "");
      const response = await route.fetch();
      expect(response.status()).toBe(200);
      if (lose) {
        lose = false;
        await route.abort("failed");
      } else await route.fulfill({ response });
    },
  );
  await trigger.click();
  await input.fill("Recovered table");
  await input.press("Enter");
  await expect(dialog.getByRole("alert")).toContainText("may have been saved");
  await page.keyboard.press("Escape");
  await page
    .getByTestId(surfaceTabTestId("cartulary.view.timeline.v2"))
    .click();
  // A later authorized mutation changes current metadata before historical replay.
  const latest = await page.request.patch(resource, {
    headers: await csrfHeaders(page),
    data: {
      client_txn_id: uniqueTxn("table-later"),
      base_table_version: 4,
      display_name: "Latest table",
    },
  });
  expect(latest.status()).toBe(200);
  await openRecoveryItem(page, /^Rename table ·/);
  await dialog.getByRole("button", { name: "Send again" }).click();
  await expect(dialog).toHaveCount(0);
  expect(requests).toHaveLength(2);
  expect(requests[1]).toBe(requests[0]);
  await page.getByRole("button", { name: "More views", exact: true }).click();
  await page.getByTestId(networkAnalysisTestId("tab")).click();
  await expect(page.getByRole("tab", { name: /Latest table/u })).toBeVisible();
  await expect(page.getByRole("tab", { name: /Recovered table/u })).toHaveCount(
    0,
  );
});

test("Network Analysis imports the original Cisco Flow Search example and saves its graph", async ({
  page,
  networkFlowCiscoSearchCSV,
}) => {
  const incidentId = await openClaimedNetworkAnalysis(page, "NFCISCOSEARCH");
  // The empty state's primary action is the import entry (Design §13.1).
  await expectOneNetworkAnalysisPrimary(page, "Import NetFlow CSV");
  const previewResponse = page.waitForResponse(
    (response) =>
      response.url().endsWith("/mapping-preview") && response.status() === 200,
  );
  await importNetworkFlowCSV(page, {
    displayName: "Cisco SNA synthetic example",
    file: networkFlowCiscoSearchCSV,
    sourceProfileId: "cisco_sna_flow_search_csv_v2",
  });
  expect(
    (await (await previewResponse).json()).data.owner_result,
  ).toMatchObject({
    preview_record_count: 50,
    preview_accepted_count: 50,
    preview_rejected_count: 0,
    diagnostics: [],
  });
  // With 1,200 rows the rows view keeps its header and three rows in view at
  // each corner of the supported sizes, with nothing drawn over them.
  const ordinarySize = page.viewportSize() ?? { width: 1280, height: 720 };
  const acceptedRows = page.getByRole("grid", {
    name: "Accepted Network Flow rows",
  });
  await expect(
    acceptedRows.getByRole("columnheader", { name: "Source row", exact: true }),
  ).toBeVisible();
  await expect(acceptedRows).toHaveAccessibleDescription(
    /Network Flow rows are read-only\. Range selection and copy are available\./u,
  );
  await expectOneNetworkAnalysisPrimary(page, "Apply query");
  const queryCommand = page.getByRole("button", {
    name: "Query controls",
    exact: true,
  });
  const applyQuery = page.getByTestId(
    networkAnalysisTestId("accepted-query-apply"),
  );
  for (const [width, height, collapsed] of [
    [1440, 900, false],
    [1280, 720, false],
    [1024, 720, false],
    [1024, 640, true],
    [768, 720, true],
    [768, 640, true],
  ] as const) {
    await viewportSettlesAt(page, { width, height });
    await expectNetworkAnalysisRowsFloor(page);
    await expect(queryCommand).toBeVisible({ visible: collapsed });
    await expect(applyQuery).toBeVisible({ visible: !collapsed });
  }
  // Collapsed, the controls open over the rows, taking none of their block
  // size, and applying or closing them returns focus to their command.
  const rowsArea = page.getByTestId(networkAnalysisTestId("accepted-grid"));
  const rowsAreaBox = await rowsArea.boundingBox();
  await queryCommand.focus();
  await queryCommand.press("Enter");
  await expect(queryCommand).toHaveAttribute("aria-expanded", "true");
  await expect(applyQuery).toBeVisible();
  expect(await rowsArea.boundingBox()).toEqual(rowsAreaBox);
  await applyQuery.focus();
  await applyQuery.press("Enter");
  await expect(queryCommand).toBeFocused();
  await expect(queryCommand).toHaveAttribute("aria-expanded", "false");
  await expect(applyQuery).toBeHidden();
  await queryCommand.press("Enter");
  await expect(applyQuery).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(queryCommand).toBeFocused();
  await expect(applyQuery).toBeHidden();
  await expectNetworkAnalysisRowsFloor(page);
  await viewportSettlesAt(page, ordinarySize);
  const queryResponse = page.waitForResponse(
    (response) =>
      response.url().endsWith("/network-flow/graphs/query") &&
      response.status() === 200,
  );
  await openGraphLists(page);
  const graph = (await (await queryResponse).json()).data;
  // The Graph view's query controls are closed at every size, so its primary
  // command shows once their command has opened them.
  await expect(queryCommand).toBeVisible();
  await expect(applyQuery).toBeHidden();
  await openGraphQueryControls(page);
  await expectOneNetworkAnalysisPrimary(page, "Apply query");
  await page.keyboard.press("Escape");
  await expect(queryCommand).toBeFocused();
  await expect(applyQuery).toBeHidden();
  expect(graph.source_table_refs).toHaveLength(1);
  expect(graph.source_table_refs[0]).toMatchObject({
    row_count_accepted: 1200,
    row_count_rejected: 0,
  });
  const projection = graph.graph_projection_result;
  expect(projection.vertices).toHaveLength(173);
  expect(projection.edges).toHaveLength(875);
  expect(
    projection.edges.filter(
      (edge: { direction: string }) => edge.direction === "undirected",
    ),
  ).toHaveLength(26);
  let bytes = 0n;
  let packets = 0n;
  let flows = 0;
  let icmp = 0;
  for (const edge of projection.edges) {
    bytes += BigInt(edge.properties.bytes_sum);
    packets += BigInt(edge.properties.packets_sum);
    flows += edge.properties.flow_row_count;
    if (edge.properties.ip_protocol === 1) {
      expect(edge.properties.dst_port).toBeNull();
      icmp += edge.properties.flow_row_count;
    }
  }
  expect([bytes, packets, flows, icmp]).toEqual([
    71114484212n,
    94893741n,
    1200,
    30,
  ]);
  await expect(
    page.getByTestId(networkAnalysisVertexTestIdPattern()).first(),
  ).toBeVisible();
  const unknownEdge = page.getByRole("button", {
    name: /^Select edge Endpoint A .*unknown direction/u,
  });
  await expect(unknownEdge).toHaveCount(26);
  await expect(unknownEdge.first()).not.toHaveAccessibleName(/→/u);
  await expect(
    page.getByRole("button", { name: /^Select edge .*client → server/u }),
  ).toHaveCount(849);
  await unknownEdge.first().focus();
  await unknownEdge.first().press("Enter");
  const unknownDrawer = page.getByRole("complementary", {
    name: "Graph contributors",
  });
  const unknownTitle = unknownDrawer.getByText(
    /^Edge Endpoint A .*unknown direction/u,
  );
  await expect(unknownTitle).toBeVisible();
  await expect(unknownTitle).not.toContainText("→");
  await expect(
    unknownDrawer.getByRole("button", { name: "Link endpoint A", exact: true }),
  ).toBeVisible();
  await expect(
    unknownDrawer.getByRole("button", { name: "Link endpoint B", exact: true }),
  ).toBeVisible();
  await unknownDrawer
    .getByRole("button", { name: "Close graph contributors" })
    .click();
  await page.getByRole("tab", { name: "Saved graphs" }).click();
  const panel = page.getByRole("region", { name: "Saved Network Flow graphs" });
  await panel.getByRole("button", { name: "Save current graph" }).click();
  await page
    .getByRole("textbox", { name: "Display name" })
    .fill("Cisco SNA — 29 October 2026");
  const saved = nextSavedGraphResult(page);
  await page.getByRole("button", { name: "Save graph" }).click();
  const savedIdentity = await saved;
  await expectSavedGraphResult(panel, savedIdentity);
  await expectOneNetworkAnalysisPrimary(page, "Save current graph");
  for (const viewport of [
    { width: 1440, height: 900 },
    { width: 1024, height: 720 },
    { width: 768, height: 640 },
  ]) {
    await viewportSettlesAt(page, viewport);
    await expectNetworkAnalysisSavedGraphsGeometry(page);
  }
  await viewportSettlesAt(page, ordinarySize);
  const propertiesByKey = (
    items: readonly { properties: Record<string, unknown> }[],
    key: string,
  ) =>
    items
      .map((item) => item.properties)
      .sort((a, b) => String(a[key]).localeCompare(String(b[key])));
  expect(
    propertiesByKey(savedIdentity.projection.vertices, "endpoint_value"),
  ).toEqual(propertiesByKey(projection.vertices, "endpoint_value"));
  expect(propertiesByKey(savedIdentity.projection.edges, "edge_id")).toEqual(
    propertiesByKey(projection.edges, "edge_id"),
  );
  await expect(panel.getByText("Graph built.", { exact: true })).toBeVisible();
  const fresh = await page.context().newPage();
  const reopenMutations: string[] = [];
  const observeReopen = (request: Request) => {
    const path = new URL(request.url()).pathname;
    if (
      request.method() !== "GET" &&
      (/\/network-flow\/graph-views(?:\/|$)/u.test(path) ||
        /\/import-(?:sessions|units)(?:\/|$)/u.test(path) ||
        path.includes("/uploads"))
    )
      reopenMutations.push(`${request.method()} ${path}`);
  };
  fresh.on("request", observeReopen);
  try {
    const declarationRead = fresh.waitForResponse(
      (response) =>
        response.request().method() === "GET" &&
        response.url().endsWith(`/graph-views/${savedIdentity.graphId}`) &&
        response.status() === 200,
    );
    const resultRead = nextSavedGraphResult(fresh);
    await fresh.goto(`/?incident_id=${incidentId}`);
    await fresh
      .getByRole("button", { name: "More views", exact: true })
      .click();
    await fresh.getByTestId(networkAnalysisTestId("tab")).click();
    await fresh.getByTestId(networkAnalysisTestId("mode-graph")).click();
    await fresh.getByRole("tab", { name: "Saved graphs" }).click();
    const reopenedPanel = fresh.getByRole("region", {
      name: "Saved Network Flow graphs",
    });
    await reopenedPanel
      .getByTestId(networkAnalysisSavedGraphTestId(savedIdentity.graphId))
      .click();
    const reopened = await resultRead;
    const declaration = (await (await declarationRead).json()).data.graph_view;
    expect(declaration).toEqual(savedIdentity.response.graph_view);
    // Complete persisted response equality covers the binding, semantic query,
    // every projected member, selectors, metadata and all established totals.
    expect(reopened.response).toEqual(savedIdentity.response);
    await expectSavedGraphResult(reopenedPanel, savedIdentity);
    // Sentinel: an app-issued tables read settles on the reopened page before
    // the mutation observer is read.
    const freshTablesRefreshed = settledRequest(
      fresh,
      "GET",
      /\/network-flow\/tables$/u,
    );
    await fresh.getByTestId(networkAnalysisTestId("refresh")).click();
    await freshTablesRefreshed;
    expect(reopenMutations).toEqual([]);
    fresh.off("request", observeReopen);

    // An unchanged source/configuration may reuse the immutable result. Observe
    // the new completed generation, without requiring another result download.
    const refreshed = acceptedBody<{ data: GraphViewGetV6 }>(
      fresh,
      (url, response) =>
        response.request().method() === "GET" &&
        url.pathname.endsWith(`/graph-views/${savedIdentity.graphId}`) &&
        response.status() === 200,
      ({ data: { graph_view: current } }) =>
        current.materialization_generation === savedIdentity.generation + 1 &&
        current.state === "active",
    );
    const refreshFinished = acceptedBody<HTTPOperationResponse<"getJob">>(
      fresh,
      (url, response) =>
        response.request().method() === "GET" &&
        /\/api\/v1\/jobs\/[^/]+$/u.test(url.pathname) &&
        response.status() === 200,
      ({ data: job }) =>
        job.job_id !== savedIdentity.jobId &&
        job.status === "succeeded" &&
        (job.result_summary?.resource_refs ?? []).some(
          (ref) => ref.id === savedIdentity.graphId,
        ),
    );
    await reopenedPanel
      .getByRole("button", { name: "Refresh", exact: true })
      .click();
    await fresh
      .getByRole("button", { name: "Refresh graph", exact: true })
      .click();
    const refreshedDeclaration = (await refreshed).data.graph_view;
    const refreshJob = (await refreshFinished).data;
    expect(refreshedDeclaration.latest_job_id).toBe(refreshJob.job_id);
    expect(refreshedDeclaration.semantic_query).toEqual(
      declaration.semantic_query,
    );
    expect(refreshedDeclaration.semantic_query_sha256).toBe(
      declaration.semantic_query_sha256,
    );
    expect(refreshedDeclaration.selected_result_binding).toEqual(
      declaration.selected_result_binding,
    );
    await expectSavedGraphResult(reopenedPanel, savedIdentity);
    await expect(
      reopenedPanel.getByTestId(networkAnalysisTestId("saved-graph-heading")),
    ).toHaveText("Cisco SNA — 29 October 2026");
    await test.info().attach("cisco-saved-graph-reopen", {
      body: JSON.stringify({
        saved_and_reopened_response: reopened.response,
        reopened_declaration: declaration,
        reopen_mutations: reopenMutations,
        refreshed_declaration: refreshedDeclaration,
        refresh_job: refreshJob,
      }),
      contentType: "application/json",
    });
  } finally {
    fresh.off("request", observeReopen);
    await fresh.close();
  }
});
