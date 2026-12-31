import { Buffer } from "node:buffer";
import {
  gridFilterApplyTestId,
  gridFilterFieldTestId,
  gridFilterValueTestId,
  gridScrollportSelector,
  gridShellTestId,
  networkAnalysisTestId,
  rowCellTestId,
  timelineMutationSubstrateReadyTestId,
  workbookFilterOperatorTestId,
  workbookFilterPopoverTriggerTestId,
  workbookFocusAnchorTestId,
} from "@cartulary/ui-contracts";
import {
  hostsViewSchemaId,
  indicatorsViewSchemaId,
  requireViewContract,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page, Request } from "@playwright/test";
import { expect, test } from "./fixtures";
import {
  importNetworkFlowCSV,
  openClaimedNetworkAnalysis,
  openGraphLists,
  openNetworkFlowIncident,
} from "./support/extensions/network_flow_activity/workspace";
import { apiBase } from "./support/runtime/configuration";
import { uniqueTxn } from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { installOwnedRoute } from "./support/transport/requestInterception";
import { expectNetworkAnalysisGraphRoom } from "./support/workbook/presentationGeometry";
import { createViewRow } from "./support/workbook/query";
import { revealViewBarControl } from "./support/workbook/responsiveControls";
import {
  openGenericInspectorForRecord,
  openTimelineInspector,
} from "./support/workbook/rowMutations";

// Core 01 REQ-01-711 row `network_flow_activity.flows_for_ip_indicator` and
// Network Flow NF-REQ-054g, verified by Core 04 AC-643 to AC-647 and Network
// Flow NF-AC-128.
const entry =
  '[data-record-context-entry="network_flow_activity.flows_for_ip_indicator"]';
const entryLabel = "Open in Network Analysis";
const rowsQuery = /\/network-flow\/rows\/query$/u;
const csvHeader =
  "Start Time,End Time,Source IP,Destination IP,Source Port,Destination Port,Protocol,Bytes,Packets";
const indicatorField = requireViewContract(indicatorsViewSchemaId)
  .defaultVisibleFields[0];

type Flow = readonly [endpointA: string, endpointB: string];
type Observed = {
  readonly method: string;
  readonly url: string;
  readonly body: string | null;
};

function flowCSV(name: string, flows: readonly Flow[]) {
  const rows = flows.map(
    ([a, b], index) =>
      `2026-07-10T0${index}:00:00Z,2026-07-10T0${index}:01:00Z,${a},${b},443,${5000 + index},6,${100 + index},1`,
  );
  return {
    name,
    mimeType: "text/csv",
    buffer: Buffer.from(`${[csvHeader, ...rows].join("\n")}\n`),
  };
}

async function importFlows(page: Page, name: string, flows: readonly Flow[]) {
  await importNetworkFlowCSV(page, {
    displayName: name,
    file: flowCSV(`${name}.csv`, flows),
  });
}

async function createIndicator(
  page: Page,
  incidentId: string,
  indicatorType: string,
  value: string,
) {
  return createViewRow(page, incidentId, indicatorsViewSchemaId, {
    client_txn_id: uniqueTxn("network-analysis-entry-indicator"),
    "indicator.indicator_type": indicatorType,
    "indicator.value_kind": "atomic",
    "indicator.display_value": value,
  });
}

function observeRequests(page: Page): Observed[] {
  const seen: Observed[] = [];
  page.on("request", (request: Request) =>
    seen.push({
      method: request.method(),
      url: request.url(),
      body: request.postData(),
    }),
  );
  return seen;
}

const networkFlowRequests = (seen: readonly Observed[]) =>
  seen.filter((request) => request.url.includes("/network-flow/"));

/** Requests whose URL or body carries the value in any URL form. */
function carrying(seen: readonly Observed[], value: string) {
  const forms = [value, encodeURIComponent(value)];
  return seen.filter(
    (request) =>
      forms.some((form) => request.url.includes(form)) ||
      (request.body ?? "").includes(value),
  );
}

async function openSurface(page: Page, incidentId: string, view: string) {
  await page.goto(
    `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(view)}`,
  );
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
  if (view === timelineViewSchemaId)
    await expect(
      page.getByTestId(timelineMutationSubstrateReadyTestId()),
    ).toBeVisible();
}

/** Opens Record for a row and waits until its workflow groups render. */
async function inspect(page: Page, view: string, recordId: string) {
  if (view === timelineViewSchemaId)
    await openTimelineInspector(page, recordId);
  else await openGenericInspectorForRecord(page, view, recordId);
  const inspector = page.locator(
    `aside[data-inspector-state="ready"][data-record-id="${recordId}"]`,
  );
  await expect(
    inspector.locator("[data-inspector-workflow-group]").first(),
  ).toBeVisible();
  return inspector;
}

async function openIndicator(page: Page, incidentId: string, recordId: string) {
  await openSurface(page, incidentId, indicatorsViewSchemaId);
  return inspect(page, indicatorsViewSchemaId, recordId);
}

/** The values a page keeps where a seed must never be (REQ-03-321). */
async function retainedBrowserState(page: Page) {
  return page.evaluate(() => ({
    url: window.location.href,
    history: JSON.stringify(window.history.state),
    local: JSON.stringify(Object.entries(window.localStorage)),
    session: JSON.stringify(Object.entries(window.sessionStorage)),
  }));
}

async function expectNoRetainedValue(page: Page, value: string) {
  const state = await retainedBrowserState(page);
  for (const [where, text] of Object.entries(state))
    for (const form of [value, encodeURIComponent(value)])
      expect(text.includes(form), `${where} carries the seed`).toBe(false);
}

/** The deployment's effective selected-table limit, read as the workspace reads it. */
async function maxSelectedTablesPerQuery(page: Page, incidentId: string) {
  const response = await page.request.get(
    `${apiBase}/api/v1/incidents/${incidentId}/network-flow/source-profiles`,
  );
  expect(response.status()).toBe(200);
  const limit = (
    (await response.json()) as {
      data: { effective_limits: Record<string, number> };
    }
  ).data.effective_limits["network_flow.max_selected_tables_per_query"];
  if (limit === undefined || !Number.isInteger(limit) || limit < 1) {
    throw new Error(`effective selected-table limit is ${String(limit)}`);
  }
  return limit;
}

type RowsPage = {
  readonly table_scope: { mode: string; table_ids: string[] };
  readonly rows: Array<Record<string, unknown>>;
};
async function rowsPage(page: Page, activate: () => Promise<void>) {
  const response = page.waitForResponse(
    (candidate) =>
      rowsQuery.test(candidate.url()) &&
      candidate.request().method() === "POST",
  );
  await activate();
  const settled = await response;
  expect(settled.status()).toBe(200);
  return ((await settled.json()) as { data: RowsPage }).data;
}

const endpoints = (row: Record<string, unknown>) =>
  ["network_flow.endpoint_a", "network_flow.endpoint_b"].map(
    (key) => (row[key] as { ip?: unknown } | undefined)?.ip,
  );

test("Open in Network Analysis appears once on IPv4 and IPv6 Indicators and on no domain Indicator, Host or Timeline row, and rendering it sends no Network Flow request.", async ({
  page,
}) => {
  const incidentId = await openNetworkFlowIncident(page, "NAENTRYELIGIBLE");
  const ipv4 = await createIndicator(
    page,
    incidentId,
    "ipv4_addr",
    "198.51.100.41",
  );
  const ipv6 = await createIndicator(
    page,
    incidentId,
    "ipv6_addr",
    "2001:db8::41",
  );
  const domain = await createIndicator(
    page,
    incidentId,
    "domain_name",
    "entry.example.test",
  );
  const host = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("network-analysis-entry-host"),
    "host.display_name": "WS-ENTRY-01",
  });
  const timeline = await createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("network-analysis-entry-timeline"),
    "timeline.activity_synopsis_text": "Entry eligibility row",
  });
  const seen = observeRequests(page);

  await openSurface(page, incidentId, indicatorsViewSchemaId);
  for (const record of [ipv4, ipv6]) {
    const inspector = await inspect(
      page,
      indicatorsViewSchemaId,
      record.record_id,
    );
    const open = inspector.locator(entry);
    await expect(open).toHaveCount(1);
    await expect(open).toHaveText(entryLabel);
    await expect(
      inspector
        .locator('[data-inspector-workflow-group="open_in"]')
        .getByRole("button", { name: entryLabel, exact: true }),
    ).toBeVisible();
  }
  const domainInspector = await inspect(
    page,
    indicatorsViewSchemaId,
    domain.record_id,
  );
  await expect(domainInspector.locator(entry)).toHaveCount(0);
  await expect(domainInspector.getByText(entryLabel)).toHaveCount(0);

  for (const [view, record] of [
    [hostsViewSchemaId, host],
    [timelineViewSchemaId, timeline],
  ] as const) {
    await openSurface(page, incidentId, view);
    const inspector = await inspect(page, view, record.record_id);
    await expect(inspector.locator(entry)).toHaveCount(0);
    await expect(inspector.getByText(entryLabel)).toHaveCount(0);
  }
  // Evaluating and rendering the entry asked Network Flow for nothing.
  expect(networkFlowRequests(seen)).toEqual([]);
});

test("Open in Network Analysis leaves no trace while the profile is unclaimed, its contract major is unsupported, or the workspace does not render.", async ({
  page,
}) => {
  const incidentId = await openNetworkFlowIncident(page, "NAENTRYABSENT");
  const ipv4 = await createIndicator(
    page,
    incidentId,
    "ipv4_addr",
    "198.51.100.42",
  );
  const cases: ReadonlyArray<{
    readonly label: string;
    readonly path: string;
    readonly change: (data: Record<string, unknown>) => Record<string, unknown>;
  }> = [
    {
      label: "unclaimed",
      path: "/api/v1/extensions",
      change: (data) => ({
        ...data,
        extensions: (data.extensions as Array<Record<string, unknown>>).map(
          (profile) =>
            profile.profile_id === "network_flow_activity"
              ? { ...profile, claimed: false }
              : profile,
        ),
      }),
    },
    {
      label: "unsupported major",
      path: "/api/v1/extensions",
      change: (data) => ({
        ...data,
        extensions: (data.extensions as Array<Record<string, unknown>>).map(
          (profile) =>
            profile.profile_id === "network_flow_activity"
              ? { ...profile, contract_major: 9999 }
              : profile,
        ),
      }),
    },
    {
      label: "workspace not rendered",
      path: "/workbook-startup",
      change: (data) => ({
        ...data,
        extension_workspace_availability: {
          ...(data.extension_workspace_availability as Record<string, unknown>),
          workspaces: [],
        },
      }),
    },
  ];
  for (const { label, path, change } of cases) {
    const route = await installOwnedRoute(
      page,
      (url) => url.pathname.endsWith(path),
      async (handled) => {
        const response = await handled.fetch();
        const body = (await response.json()) as {
          data: Record<string, unknown>;
        };
        await handled.fulfill({
          response,
          json: { ...body, data: change(body.data) },
        });
      },
    );
    const seen = observeRequests(page);
    const inspector = await openIndicator(page, incidentId, ipv4.record_id);
    // No row, disabled row or label remains. The Open in group stays only
    // for the Import entry the claimed Import profile renders.
    await expect(inspector.locator(entry), label).toHaveCount(0);
    await expect(inspector.getByText(entryLabel), label).toHaveCount(0);
    await expect(
      inspector.locator(
        '[data-inspector-workflow-group="open_in"] [data-record-context-entry]:not([data-record-context-entry^="import."])',
      ),
      label,
    ).toHaveCount(0);
    expect(networkFlowRequests(seen), label).toEqual([]);
    await route.dispose();
  }
});

test("Open in Network Analysis applies one endpoint filter, lists the matching rows of every active table and no others, keeps the value out of URLs, history and storage, and removing the filter gives the unseeded view.", async ({
  page,
}) => {
  const seed = "2001:db8::7";
  const incidentId = await openClaimedNetworkAnalysis(page, "NAENTRYSEEDED");
  await importFlows(page, "first-flows", [
    [seed, "192.0.2.21"],
    ["192.0.2.22", "192.0.2.23"],
  ]);
  await importFlows(page, "second-flows", [
    ["192.0.2.24", seed],
    ["192.0.2.25", "192.0.2.26"],
  ]);
  const indicator = await createIndicator(page, incidentId, "ipv6_addr", seed);
  const seen = observeRequests(page);
  const inspector = await openIndicator(page, incidentId, indicator.record_id);
  await expect(inspector.locator(entry)).toBeVisible();
  expect(networkFlowRequests(seen)).toEqual([]);
  expect(carrying(seen, seed)).toEqual([]);

  const result = await rowsPage(page, () => inspector.locator(entry).click());
  const seeded = page.getByTestId(networkAnalysisTestId("seeded-results"));
  await expect(seeded).toBeVisible();
  await expect(
    seeded.getByTestId(networkAnalysisTestId("seeded-scope")),
  ).toHaveText(
    "Flows with this address as either endpoint in all 2 active tables.",
  );
  // Exactly one removable endpoint filter, equal to the normalised value.
  await expect(page.getByLabel("Endpoint IP value")).toHaveValue(seed);
  await expect(page.getByLabel("Endpoint IP operator")).toHaveValue("eq");
  const queries = networkFlowRequests(seen).filter((request) =>
    rowsQuery.test(request.url),
  );
  expect(queries).toHaveLength(1);
  expect(queries[0]?.method).toBe("POST");
  expect(JSON.parse(queries[0]?.body ?? "null")).toEqual({
    schema_id: "cartulary.network_flow.rows_query_request.v3",
    table_scope: { mode: "all_active_tables" },
    filters: [{ field_key: "network_flow.endpoint_ip", op: "eq", value: seed }],
    sort: [{ field_key: "network_flow_table_order", direction: "asc" }],
  });
  // Every active table's matching row, and only those, with tables in the
  // workspace order the resolved scope lists.
  expect(result.table_scope.mode).toBe("all_active_tables");
  expect(result.table_scope.table_ids).toHaveLength(2);
  expect(result.rows.map((row) => row.network_flow_table_id)).toEqual(
    result.table_scope.table_ids,
  );
  for (const row of result.rows) expect(endpoints(row)).toContain(seed);
  for (const counterpart of ["192.0.2.21", "192.0.2.24"])
    await expect(seeded.getByText(counterpart, { exact: true })).toBeVisible();
  for (const other of ["192.0.2.22", "192.0.2.23", "192.0.2.25", "192.0.2.26"])
    await expect(seeded.getByText(other, { exact: true })).toHaveCount(0);
  await expect(seeded.getByText(/first-flows/u).first()).toBeVisible();
  await expect(seeded.getByText(/second-flows/u).first()).toBeVisible();
  // No graph query, indicator link or row selection started.
  expect(
    networkFlowRequests(seen).filter((request) =>
      /\/graphs\/|\/indicator-links/u.test(request.url),
    ),
  ).toEqual([]);
  await expect(seeded.locator('[aria-selected="true"]')).toHaveCount(0);
  // The value left the browser only in that POST body, and stayed in no URL,
  // history entry or web storage.
  expect(carrying(seen, seed)).toEqual(queries);
  await expectNoRetainedValue(page, seed);

  await page.getByTestId(networkAnalysisTestId("accepted-query-clear")).click();
  await expect(seeded).toHaveCount(0);
  await expect(page.getByLabel("Endpoint IP value")).toHaveValue("");
  await expect(page.getByText(/^192\.0\.2\.2[2-6]$/u).first()).toBeVisible();
  expect(carrying(seen, seed)).toEqual(queries);
  await expectNoRetainedValue(page, seed);
});

test("Above the selected-table limit the seeded results state their scope, and a match only in the last table is shown through its further scope.", async ({
  page,
}) => {
  // Imports one table more than the deployment limit: about 1.2 s each.
  test.setTimeout(120_000);
  const seed = "198.51.100.43";
  const incidentId = await openClaimedNetworkAnalysis(page, "NAENTRYLIMIT");
  const limit = await maxSelectedTablesPerQuery(page, incidentId);
  const tableCount = limit + 1;
  for (let table = 1; table < tableCount; table += 1) {
    await importFlows(page, `limit-${table}`, [
      [`192.0.2.${100 + table}`, `192.0.2.${150 + table}`],
    ]);
  }
  await importFlows(page, `limit-${tableCount}`, [
    ["192.0.2.33", "192.0.2.34"],
    [seed, "192.0.2.35"],
  ]);
  const indicator = await createIndicator(page, incidentId, "ipv4_addr", seed);
  const seen = observeRequests(page);
  const inspector = await openIndicator(page, incidentId, indicator.record_id);
  const first = await rowsPage(page, () => inspector.locator(entry).click());
  const seeded = page.getByTestId(networkAnalysisTestId("seeded-results"));
  const firstScope = `tables 1–${limit} of ${tableCount}`;
  await expect(
    seeded.getByTestId(networkAnalysisTestId("seeded-scope")),
  ).toHaveText(
    `Flows with this address as either endpoint in ${firstScope}. One query covers at most ${limit} tables; the remaining tables are further scopes.`,
  );
  // An empty scope is stated as that scope, never as absence of flows.
  expect(first.rows).toEqual([]);
  await expect(
    seeded.getByText(
      `No accepted row in ${firstScope} has this address as either endpoint. Tables outside this scope were not searched.`,
      { exact: true },
    ),
  ).toBeVisible();
  const second = await rowsPage(page, () =>
    seeded
      .getByTestId(networkAnalysisTestId("seeded-further-scopes"))
      .getByRole("button", {
        name: `Search table ${tableCount} of ${tableCount}`,
        exact: true,
      })
      .click(),
  );
  await expect(seeded.getByText("192.0.2.35", { exact: true })).toBeVisible();
  await expect(seeded.getByText("192.0.2.33", { exact: true })).toHaveCount(0);
  expect(second.rows).toHaveLength(1);
  const requested = networkFlowRequests(seen)
    .filter((request) => rowsQuery.test(request.url))
    .map((request) => JSON.parse(request.body ?? "null"));
  expect(requested).toEqual(
    [first, second].map((page) => ({
      schema_id: "cartulary.network_flow.rows_query_request.v3",
      table_scope: {
        mode: "selected_tables",
        selected_table_ids: page.table_scope.table_ids,
      },
      filters: [
        { field_key: "network_flow.endpoint_ip", op: "eq", value: seed },
      ],
      sort: [{ field_key: "network_flow_table_order", direction: "asc" }],
    })),
  );
  expect(first.table_scope.table_ids).toHaveLength(limit);
  expect(second.table_scope.table_ids).toHaveLength(1);
  expect(first.table_scope.table_ids).not.toContain(
    second.table_scope.table_ids[0],
  );
  expect(
    networkFlowRequests(seen).filter((request) =>
      /\/graphs\/|\/indicator-links/u.test(request.url),
    ),
  ).toEqual([]);
});

test("With no active table the entry opens the import empty state, and a malformed seed gives an unseeded load that sends no request carrying it.", async ({
  page,
}) => {
  const seed = "198.51.100.44";
  const incidentId = await openNetworkFlowIncident(page, "NAENTRYDISCARD");
  const indicator = await createIndicator(page, incidentId, "ipv4_addr", seed);
  let seen = observeRequests(page);
  let inspector = await openIndicator(page, incidentId, indicator.record_id);
  await inspector.locator(entry).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("workspace")),
  ).toBeVisible();
  await expect(
    page.getByLabel("Empty Network Analysis workspace"),
  ).toBeVisible();
  await expect(
    page.getByTestId(networkAnalysisTestId("seeded-results")),
  ).toHaveCount(0);
  await expect(
    page.getByTestId(networkAnalysisTestId("entry-seed-notice")),
  ).toHaveCount(0);
  expect(carrying(seen, seed)).toEqual([]);
  await expectNoRetainedValue(page, seed);

  // With a table present, a value outside the filter contract that the
  // harness injects into the row is discarded with one notice.
  await importFlows(page, "discard-flows", [[seed, "192.0.2.41"]]);
  const malformed = `${seed}/32`;
  await installOwnedRoute(
    page,
    (url) =>
      url.pathname.endsWith(
        `/views/${encodeURIComponent(indicatorsViewSchemaId)}/query`,
      ) || url.pathname.endsWith(`/views/${indicatorsViewSchemaId}/query`),
    async (route) => {
      const response = await route.fetch();
      const body = (await response.json()) as {
        data: {
          rows: Array<{
            record_id: string;
            cells: Record<string, { value: unknown }>;
          }>;
        };
      };
      for (const row of body.data.rows) {
        const cell = row.cells["indicator.normalized_value"];
        if (row.record_id === indicator.record_id && cell)
          cell.value = malformed;
      }
      await route.fulfill({ response, json: body });
    },
  );
  seen = observeRequests(page);
  inspector = await openIndicator(page, incidentId, indicator.record_id);
  await inspector.locator(entry).click();
  const notice = page.getByTestId(networkAnalysisTestId("entry-seed-notice"));
  await expect(notice).toHaveCount(1);
  await expect(notice).toContainText(
    "The selected record could not be applied as a Network Flow filter, so Network Analysis opened without one.",
  );
  // The unseeded workspace loads its active table as usual.
  await expect(
    page.getByText("192.0.2.41", { exact: true }).first(),
  ).toBeVisible();
  await expect(
    page.getByTestId(networkAnalysisTestId("seeded-results")),
  ).toHaveCount(0);
  await expect(page.getByLabel("Endpoint IP value")).toHaveValue("");
  expect(
    networkFlowRequests(seen).filter((request) => rowsQuery.test(request.url)),
  ).toEqual([]);
  expect(carrying(seen, malformed)).toEqual([]);
  await expectNoRetainedValue(page, malformed);

  // The notice stands above every view until it is dismissed. In the Graph
  // view it takes its room from the graph's region alone (Design §13.1).
  await openGraphLists(page);
  await page
    .getByRole("button", { name: /^Select vertex/u })
    .first()
    .click();
  await expect(
    page.getByTestId(networkAnalysisTestId("contributor-drawer")),
  ).toBeVisible();
  for (const [width, height] of [
    [1280, 720],
    [768, 640],
  ] as const) {
    await viewportSettlesAt(page, { width, height });
    await expect(notice).toBeInViewport({ ratio: 1 });
    await expectNetworkAnalysisGraphRoom(page, "exploration", "open");
  }
});

test("Return from Network Analysis restores the Indicators surface, the selected record, its query and its scroll position.", async ({
  page,
}) => {
  if (indicatorField === undefined) throw new Error("No visible field");
  await viewportSettlesAt(page, { width: 1024, height: 768 });
  const incidentId = await openNetworkFlowIncident(page, "NAENTRYRETURN");
  const indicators = [];
  for (let index = 10; index < 50; index += 1)
    indicators.push(
      await createIndicator(
        page,
        incidentId,
        "ipv4_addr",
        `198.51.100.${index}`,
      ),
    );
  const domain = await createIndicator(
    page,
    incidentId,
    "domain_name",
    "return.example.test",
  );
  const target = indicators[37];
  if (target === undefined) throw new Error("No target indicator");
  await openSurface(page, incidentId, indicatorsViewSchemaId);

  // The working query keeps IPv4 Indicators only.
  const view = indicatorsViewSchemaId;
  await page.getByTestId(workbookFilterPopoverTriggerTestId(view)).click();
  await page
    .getByTestId(gridFilterFieldTestId(view))
    .selectOption("indicator.indicator_type");
  await page.getByTestId(workbookFilterOperatorTestId(view)).selectOption("eq");
  const value = page.getByTestId(gridFilterValueTestId(view));
  if ((await value.evaluate((node) => node.tagName)) === "SELECT")
    await value.selectOption("ipv4_addr");
  else await value.fill("ipv4_addr");
  await page.getByTestId(gridFilterApplyTestId(view)).click();
  // A valid filter closes its popover when applied.
  await expect(
    page.getByTestId(workbookFilterPopoverTriggerTestId(view)),
  ).toHaveAttribute("aria-expanded", "false");
  const frame = page.locator(`[data-workbook-view-schema-id="${view}"]`);
  await expect(frame).toHaveAttribute("data-workbook-query-pending", "false");
  await expect(
    page.getByTestId(rowCellTestId(domain.record_id, indicatorField)),
  ).toHaveCount(0);

  const inspector = await inspect(page, view, target.record_id);
  const scrollport = page
    .getByTestId(gridShellTestId(view))
    .locator(gridScrollportSelector());
  const scrolled = await scrollport.evaluate((node) => node.scrollTop);
  expect(scrolled).toBeGreaterThan(0);
  await inspector.locator(entry).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("workspace")),
  ).toBeVisible();

  const seen = observeRequests(page);
  await page.getByRole("button", { name: "Return", exact: true }).click();
  await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
  const cell = page
    .getByTestId(rowCellTestId(target.record_id, indicatorField))
    .locator('xpath=ancestor::*[@role="gridcell"][1]');
  await expect(cell).toBeFocused();
  await expect(cell).toBeInViewport();
  await expect(page.getByTestId(workbookFocusAnchorTestId())).toHaveText(
    `${view}:${target.record_id}:${indicatorField}`,
  );
  await expect
    .poll(() => scrollport.evaluate((node) => node.scrollTop))
    .toBeGreaterThan(0);
  // The query came back with the surface: the read that restored it carried
  // the filter, and the filtered-out row stays absent.
  expect(
    seen.some(
      (request) =>
        request.url.includes(`/views/${view}/`) &&
        (request.body ?? "").includes("indicator.indicator_type"),
    ),
  ).toBe(true);
  await expect(
    page.getByTestId(rowCellTestId(domain.record_id, indicatorField)),
  ).toHaveCount(0);
  // The one origin the entry recorded was consumed.
  const { control: returnControl } = await revealViewBarControl(
    page,
    page.getByRole("button", { name: "Return", exact: true }),
    "View options",
  );
  await expect(returnControl).toBeDisabled();
});
