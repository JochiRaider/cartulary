import { Buffer } from "node:buffer";
import { networkFlowDecoders } from "@cartulary/protocol-ts/network-flow";
import {
  networkAnalysisEdgeFamilySelector,
  networkAnalysisEdgeTestId,
  networkAnalysisEdgeTestIdPattern,
  networkAnalysisTestId,
  networkAnalysisVertexFamilySelector,
  networkAnalysisVertexTestId,
} from "@cartulary/ui-contracts";
import type { Page, Response } from "@playwright/test";
import { expect, test } from "./fixtures";
import {
  importNetworkFlowCSV,
  openClaimedNetworkAnalysis,
  openGraphLists,
  openGraphQueryControls,
} from "./support/extensions/network_flow_activity/workspace";
import { responseBarrier } from "./support/runtime/cleanup";
import {
  viewportLayoutSettles,
  viewportSettlesAt,
} from "./support/runtime/viewportLayout";
import {
  awaitResponseBarrier,
  installOwnedRoute,
} from "./support/transport/requestInterception";
import { settledRequest } from "./support/transport/settledRequest";

const graphRoute = /\/network-flow\/graphs\/query$/;
const contributorRoute = /\/network-flow\/graphs\/contributors\/query$/;
type RenderObservation = {
  samples: number;
  maxVertices: number;
  maxEdges: number;
  wrongBucket: string[];
};
type ObservationWindow = Window & {
  explorationObservation?: {
    observer: MutationObserver;
    result: RenderObservation;
  };
};
async function temporalGraph(page: Page, large = false) {
  await openClaimedNetworkAnalysis(page, large ? "GNBOUNDS" : "GNTEMPORAL");
  const rows = [
    "Start Time,End Time,Source IP,Destination IP,Source Port,Destination Port,Protocol,Bytes,Packets",
  ];
  const vertices = large ? 501 : 3,
    edges = large ? 1001 : 2;
  const ip = (n: number) => `192.0.${Math.floor(n / 256)}.${n % 256}`;
  for (const hour of [0, 2])
    for (let i = 0; i < edges; i++)
      rows.push(
        `2026-07-10T0${hour}:00:00Z,2026-07-10T0${hour}:01:00Z,${ip(i % vertices)},${ip((i + 1) % vertices)},443,${i + 1},6,${i + 1},1`,
      );
  await importNetworkFlowCSV(page, {
    displayName: "exploration-source",
    file: {
      name: "navigation.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(`${rows.join("\n")}\n`),
    },
  });
  await openGraphLists(page);
  await expect(
    page.getByRole("button", { name: /^Select vertex/u }).first(),
  ).toBeVisible();
  await openGraphQueryControls(page);
  await page.getByLabel("Time buckets", { exact: true }).check();
  await page.getByLabel("Flow starts at or after").fill("2026-07-10T00:00:00Z");
  await page.getByLabel("Flow starts before").fill("2026-07-10T03:00:00Z");
  const response = page.waitForResponse((r) => graphRoute.test(r.url()));
  await page.getByTestId(networkAnalysisTestId("accepted-query-apply")).click();
  const result = await response;
  expect(result.status()).toBe(200);
  const decoded = networkFlowDecoders.graphQueryResult.decode(
    (await result.json()).data,
  );
  if (!decoded.ok) throw new Error("Invalid real graph result");
  await expect(page.getByText("Bucket 1 of 3", { exact: true })).toBeVisible();
  return decoded.value;
}
async function contributors(response: Response) {
  expect(response.status()).toBe(200);
  const decoded = networkFlowDecoders.graphContributorQueryResult.decode(
    (await response.json()).data,
  );
  if (!decoded.ok) throw new Error("Invalid real contributors");
  return decoded.value;
}
async function nextBucket(page: Page) {
  const next = page.getByRole("button", { name: "Next bucket" });
  await next.focus();
  await next.press("Enter");
}

test("Network Analysis navigates exact temporal contributors and rejects superseded exposure", async ({
  page,
}) => {
  const graph = await temporalGraph(page);
  let graphQueries = 0;
  page.on("request", (request) => {
    if (graphRoute.test(request.url())) graphQueries++;
  });
  const first = graph.edge_annotations.find(
    (entry) =>
      entry.selector.kind === "time_bucket_edge" &&
      Date.parse(entry.selector.bucket_start_utc) ===
        Date.parse("2026-07-10T00:00:00Z"),
  );
  if (!first) throw new Error("Missing server temporal selector");
  const edgeControl = page
    .getByTestId(networkAnalysisEdgeTestId(first.selector.source_edge_id))
    .getByRole("button", { name: /^Select edge/u });
  let read = page.waitForResponse((r) => contributorRoute.test(r.url()));
  await edgeControl.click();
  const exact = await contributors(await read);
  expect(exact.selector).toEqual(first.selector);
  expect(exact.contributors).toHaveLength(1);
  expect(
    Date.parse(
      String(exact.contributors[0]?.row["network_flow.flow_start_utc"]),
    ),
  ).toBe(Date.parse("2026-07-10T00:00:00Z"));
  const drawer = page.getByTestId(networkAnalysisTestId("contributor-drawer"));
  await expect(drawer).toContainText("Contributors in bucket");
  await expect(
    drawer.getByRole("button", { name: "Link endpoint A" }),
  ).toHaveCount(0);
  await nextBucket(page);
  await expect(drawer).toHaveCount(0);
  await expect(
    page.getByText("No flows start in this bucket.", { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByTestId(networkAnalysisEdgeTestIdPattern()),
  ).toHaveCount(0);
  await expect(
    page.getByTestId(networkAnalysisTestId("graph-live-region")),
  ).toContainText("Selection cleared.");
  await nextBucket(page);
  const vertex = graph.vertex_selectors.find(
    (entry) => entry.selector.endpoint_value === "192.0.0.1",
  );
  if (!vertex) throw new Error("Missing query-wide vertex");
  const vertexControl = page
    .getByTestId(networkAnalysisVertexTestId(vertex.selector.source_vertex_id))
    .getByRole("button", { name: /^Select vertex/u });
  read = page.waitForResponse((r) => contributorRoute.test(r.url()));
  await vertexControl.click();
  const queryWide = await contributors(await read);
  expect(queryWide.selector).toEqual(vertex.selector);
  expect(queryWide.contributors).toHaveLength(4);
  expect(
    new Set(
      queryWide.contributors.map((item) =>
        Date.parse(String(item.row["network_flow.flow_start_utc"])),
      ),
    ),
  ).toEqual(
    new Set([
      Date.parse("2026-07-10T00:00:00Z"),
      Date.parse("2026-07-10T02:00:00Z"),
    ]),
  );
  await expect(drawer).toContainText(
    "Contributors across the full query range.",
  );
  await drawer
    .getByRole("button", { name: "Close graph contributors" })
    .click();
  await expect(vertexControl).toBeFocused();

  let release = () => {};
  const gateBarrier = responseBarrier(page);
  release = gateBarrier.release;
  const gate = gateBarrier.promise;
  let fetched = () => {};
  const readyBarrier = responseBarrier(page);
  fetched = readyBarrier.release;
  const ready = readyBarrier.promise;
  await installOwnedRoute(
    page,
    contributorRoute,
    async (route) => {
      const response = await route.fetch();
      expect(response.status()).toBe(200);
      fetched();
      if (!(await awaitResponseBarrier(route, gate))) return;
      await route.fulfill({ response });
    },
    { times: 1 },
  );
  await vertexControl.click();
  await ready;
  const supersededContributorsSettled = settledRequest(
    page,
    "POST",
    contributorRoute,
  );
  const previous = page.getByRole("button", { name: "Previous bucket" });
  await previous.focus();
  await previous.press("Enter");
  release();
  await supersededContributorsSettled;
  await expect(drawer).toHaveCount(0);
  await expect(
    page.getByText("No flows start in this bucket.", { exact: true }),
  ).toBeVisible();
  const savedSurface = page.getByRole("tab", {
    name: "Saved graphs",
    exact: true,
  });
  await savedSurface.click();
  await expect(savedSurface).toHaveAttribute("aria-selected", "true");
  await page.getByRole("tab", { name: "Unsaved exploration" }).click();
  await expect(page.getByText("Bucket 2 of 3", { exact: true })).toBeVisible();
  await expect(page.getByTestId(networkAnalysisTestId("status"))).toContainText(
    "graph available",
  );
  // Sentinel: an app-issued tables read settles through the same request
  // events before the graph-query count is read.
  const tablesRefreshed = settledRequest(
    page,
    "GET",
    /\/network-flow\/tables$/u,
  );
  await page.getByTestId(networkAnalysisTestId("refresh")).click();
  await tablesRefreshed;
  expect(graphQueries).toBe(0);
});

test("Network Analysis measures bounded exploration and reveals selection across subviews", async ({
  page,
}, testInfo) => {
  const graph = await temporalGraph(page, true);
  expect(graph.graph_projection_result.vertices).toHaveLength(501);
  expect(graph.graph_projection_result.edges).toHaveLength(2002);
  if (graph.result_variant.kind !== "time_bucket_v1")
    throw new Error("Missing temporal result");
  const expectedBuckets: string[][] = graph.result_variant.time_buckets.map(
    (bucket) =>
      graph.edge_annotations
        .filter(
          (entry) =>
            entry.selector.kind === "time_bucket_edge" &&
            entry.selector.bucket_start_utc === bucket.start_utc,
        )
        .map((entry) =>
          networkAnalysisEdgeTestId(entry.selector.source_edge_id),
        ),
  );
  await page.evaluate(
    ({ expected, edgeSelector, vertexSelector }) => {
      const result: RenderObservation = {
        samples: 0,
        maxVertices: 0,
        maxEdges: 0,
        wrongBucket: [],
      };
      const record = () => {
        const edges = [...document.querySelectorAll<HTMLElement>(edgeSelector)];
        const vertices = document.querySelectorAll(vertexSelector);
        const label =
          document.querySelector(
            'nav[aria-label="Time bucket navigation"] strong',
          )?.textContent ?? "";
        const bucket = Number(/Bucket (\d+)/u.exec(label)?.[1]) - 1;
        result.samples++;
        result.maxVertices = Math.max(result.maxVertices, vertices.length);
        result.maxEdges = Math.max(result.maxEdges, edges.length);
        for (const edge of edges)
          if (!expected[bucket]?.includes(edge.dataset.testid ?? ""))
            result.wrongBucket.push(edge.dataset.testid ?? "missing");
      };
      const observer = new MutationObserver(record);
      observer.observe(document.body, { childList: true, subtree: true });
      (window as ObservationWindow).explorationObservation = {
        observer,
        result,
      };
      record();
    },
    {
      expected: expectedBuckets,
      edgeSelector: networkAnalysisEdgeFamilySelector(),
      vertexSelector: networkAnalysisVertexFamilySelector(),
    },
  );

  const mountedVertices = page.locator(networkAnalysisVertexFamilySelector()),
    mountedEdges = page.locator(networkAnalysisEdgeFamilySelector());
  await expect(mountedVertices).toHaveCount(500);
  await expect(mountedEdges).toHaveCount(1000);
  let graphQueries = 0,
    contributorQueries = 0;
  page.on("request", (request) => {
    if (graphRoute.test(request.url())) graphQueries++;
    if (contributorRoute.test(request.url())) contributorQueries++;
  });
  await nextBucket(page);
  await nextBucket(page);
  const selected = graph.vertex_selectors.find(
    (v) => v.selector.endpoint_value === "192.0.0.0",
  );
  if (!selected) throw new Error("Missing semantic vertex");
  const selectedControl = page
    .getByTestId(
      networkAnalysisVertexTestId(selected.selector.source_vertex_id),
    )
    .getByRole("button", { name: /^Select vertex/u });
  const response = page.waitForResponse((r) => contributorRoute.test(r.url()));
  await selectedControl.click();
  const result = await contributors(await response);
  expect(result.selector).toEqual(selected.selector);
  expect(
    result.contributors.every(
      (item) =>
        item.row["network_flow.endpoint_a"].ip === "192.0.0.0" ||
        item.row["network_flow.endpoint_b"].ip === "192.0.0.0",
    ),
  ).toBe(true);
  expect(result.contributors.length).toBeGreaterThan(1);
  const verticesNav = page.getByRole("navigation", {
    name: "vertices navigation",
  });
  const edgesNav = page.getByRole("navigation", { name: "edges navigation" });
  await verticesNav.getByRole("button", { name: "Next" }).focus();
  await verticesNav.getByRole("button", { name: "Next" }).press("Enter");
  await edgesNav.getByRole("button", { name: "Next" }).focus();
  await edgesNav.getByRole("button", { name: "Next" }).press("Enter");
  await expect(mountedVertices).toHaveCount(1);
  await expect(mountedEdges).toHaveCount(1);
  await page.getByRole("tab", { name: "Saved graphs", exact: true }).click();
  await page.getByRole("tab", { name: "Unsaved exploration" }).click();
  await expect(page.getByText("Bucket 3 of 3", { exact: true })).toBeVisible();
  await expect(mountedVertices).toHaveCount(1);
  await expect(mountedEdges).toHaveCount(1);
  await expect(
    page.getByRole("tab", { name: "Unsaved exploration" }),
  ).toBeFocused();
  await page.getByRole("button", { name: "Reveal selected object" }).click();
  await expect(selectedControl).toBeFocused();
  await testInfo.attach("revealed-selection.png", {
    contentType: "image/png",
    body: await page.screenshot(),
  });
  expect(
    await selectedControl.evaluate((node) => {
      const bounds = node.getBoundingClientRect();
      const hit = document.elementFromPoint(
        bounds.x + bounds.width / 2,
        bounds.y + bounds.height / 2,
      );
      return {
        unobscured: node.contains(hit),
        bounds: bounds.toJSON(),
        hit: hit?.outerHTML.slice(0, 300),
      };
    }),
  ).toMatchObject({ unobscured: true });

  await expect(mountedVertices).toHaveCount(500);
  await expect(mountedEdges).toHaveCount(1);
  await page.getByRole("button", { name: "Close graph contributors" }).focus();
  await page.keyboard.press("Escape");
  await expect(selectedControl).toBeFocused();
  // Sentinel: an app-issued tables read settles through the same request
  // events before the graph-query count is read.
  const tablesRefreshed = settledRequest(
    page,
    "GET",
    /\/network-flow\/tables$/u,
  );
  await page.getByTestId(networkAnalysisTestId("refresh")).click();
  await tablesRefreshed;
  expect(graphQueries).toBe(0);
  expect(contributorQueries).toBe(1);
  const observed = await page.evaluate(() => {
    const observation = (window as ObservationWindow).explorationObservation;
    if (!observation) throw new Error("Missing rendering observation");
    observation.observer.disconnect();
    return observation.result;
  });
  expect(observed.samples).toBeGreaterThan(5);
  expect(observed.maxVertices).toBe(500);
  expect(observed.maxEdges).toBe(1000);
  expect(observed.wrongBucket).toEqual([]);
  await testInfo.attach("exploration-rendering.json", {
    contentType: "application/json",
    body: Buffer.from(
      JSON.stringify({
        projection_result_id:
          graph.graph_projection_result.projection_result_id,
        graph_query_digest: graph.graph_query_digest,
        selected: selected.selector,
        vertex_limit: 500,
        edge_limit: 1000,
        logical_vertices: 501,
        logical_edges: 2002,
        bucket_edges: 1001,
        last_vertex_page: 1,
        last_edge_page: 1,
        contributors: result.contributors.map((item) => item.row_ref),
        local_graph_queries: graphQueries,
      }),
    ),
  });
});

test("Network Analysis keeps the active table's tab whole in the strip of tables after an import, a choice, a rename, a deletion and a narrower window, and otherwise leaves the strip where the analyst scrolled it", async ({
  page,
}) => {
  await openClaimedNetworkAnalysis(page, "GNTABLES");
  const strip = page.getByRole("tablist", {
    name: "Network Flow tables",
    exact: true,
  });
  // Where the active table's tab lies, and what else on the page is scrolled.
  const read = () =>
    strip.evaluate((list) => {
      const active = list.querySelectorAll(
        '[role="tab"][aria-selected="true"]',
      );
      const room = list.getBoundingClientRect();
      const tab = active[0]?.getBoundingClientRect();
      return {
        active: Array.from(active, (each) => each.textContent?.slice(0, 7)),
        overflows: list.scrollWidth > list.clientWidth,
        scrolledElsewhere: Array.from(document.querySelectorAll("*"))
          .filter((each) => each !== list)
          .filter((each) => each.scrollLeft !== 0 || each.scrollTop !== 0)
          .map((each) => `${each.tagName} ${each.className}`),
        whole:
          tab !== undefined &&
          tab.left >= room.left - 0.5 &&
          tab.right <= room.right + 0.5,
      };
    });
  // How far the focused tab's ring reaches, and the sides on which the strip
  // or a part about it cuts the ring.
  const focusRing = () =>
    page.evaluate(() => {
      const focused = document.activeElement as HTMLElement;
      const { outlineOffset, outlineStyle, outlineWidth } =
        getComputedStyle(focused);
      const reach =
        Number.parseFloat(outlineOffset) + Number.parseFloat(outlineWidth);
      const tab = focused.getBoundingClientRect();
      const cut: string[] = [];
      for (
        let part = focused.parentElement;
        part !== null;
        part = part.parentElement
      ) {
        const { overflowX, overflowY } = getComputedStyle(part);
        if (overflowX === "visible" && overflowY === "visible") continue;
        const room = part.getBoundingClientRect();
        for (const [side, over] of [
          ["left", room.left - (tab.left - reach)],
          ["right", tab.right + reach - room.right],
          ["top", room.top - (tab.top - reach)],
          ["bottom", tab.bottom + reach - room.bottom],
        ] as const)
          if (over > 0.5) cut.push(`${side} by ${part.tagName} ${over}`);
      }
      return { cut, outlineStyle, reach };
    });
  const wholeRing = { cut: [], outlineStyle: "solid", reach: 4 };
  const inView = (letter: string) => ({
    active: [`table-${letter}`],
    overflows: true,
    scrolledElsewhere: [],
    whole: true,
  });
  const tab = (letter: string) =>
    strip.getByRole("tab", { name: new RegExp(`^table-${letter}`, "u") });
  const importTable = (letter: string) =>
    importNetworkFlowCSV(page, {
      // As long as a table's name may be.
      displayName: `table-${letter}-`.padEnd(64, "exported-flows-"),
      file: {
        name: `table-${letter}.csv`,
        mimeType: "text/csv",
        buffer: Buffer.from(
          `Start Time,End Time,Source IP,Destination IP,Source Port,Destination Port,Protocol,Bytes,Packets\n2026-07-10T00:00:00Z,2026-07-10T00:01:00Z,192.0.2.1,192.0.2.2,443,${letter.charCodeAt(0)},6,1,1\n`,
        ),
      },
    });

  // An import makes its table the active one, and its tab is the last.
  await importTable("a");
  await tab("a").focus();
  await page.keyboard.press("Home");
  await expect(tab("a")).toBeFocused();
  expect(await focusRing()).toEqual(wholeRing);
  for (const [letter, width, height] of [
    ["b", 768, 640],
    ["c", 768, 720],
    ["d", 1024, 640],
    ["e", 1024, 720],
    ["f", 1280, 720],
    ["g", 1440, 900],
  ] as const) {
    await viewportSettlesAt(page, { width, height });
    await importTable(letter);
    await expect.poll(read).toEqual(inView(letter));
  }

  // A narrower window cuts the strip at its end, where the active tab is.
  const graph = page.getByTestId(networkAnalysisTestId("mode-graph"));
  await graph.click();
  for (const [width, height] of [
    [1280, 720],
    [1024, 720],
    [1024, 640],
    [768, 720],
    [768, 640],
  ] as const) {
    await viewportSettlesAt(page, { width: 1440, height: 900 });
    await viewportSettlesAt(page, { width, height });
    await expect.poll(read).toEqual(inView("g"));
    await expect(graph).toBeFocused();
  }

  // The analyst's own scroll stands while the same table stays active in
  // every view and the tables are read again.
  await viewportSettlesAt(page, { width: 1280, height: 720 });
  const scrollToStart = async () => {
    await strip.hover();
    await page.mouse.wheel(-10_000, 0);
    await expect.poll(() => strip.evaluate((list) => list.scrollLeft)).toBe(0);
  };
  await scrollToStart();
  for (const mode of ["mode-rejected", "mode-graph", "mode-rows"] as const) {
    const view = page.getByTestId(networkAnalysisTestId(mode));
    await view.click();
    await expect(view).toHaveAttribute("aria-selected", "true");
  }
  const tablesRead = page.waitForResponse(
    (response) =>
      /\/network-flow\/tables(?:\?|$)/u.test(response.url()) &&
      response.request().method() === "GET",
  );
  await page.getByTestId(networkAnalysisTestId("refresh")).click();
  expect((await tablesRead).status()).toBe(200);
  await expect(page.getByTestId(networkAnalysisTestId("status"))).toContainText(
    "7 active tables",
  );
  await viewportLayoutSettles(page);
  expect(await strip.evaluate((list) => list.scrollLeft)).toBe(0);
  expect(await read()).toMatchObject({ active: ["table-g"], whole: false });

  // A press on the part of a tab that shows, then the tablist's keys.
  const cut = await tab("c").boundingBox();
  const room = await strip.boundingBox();
  if (!cut || !room) throw new Error("The strip or its third tab has no box");
  expect(cut.x).toBeLessThan(room.x + room.width);
  expect(cut.x + cut.width).toBeGreaterThan(room.x + room.width);
  await page.mouse.click(cut.x + 12, cut.y + cut.height / 2);
  await expect.poll(read).toEqual(inView("c"));
  await tab("c").focus();
  // The fifth tab is cut when its turn comes, once on its right and once on
  // its left.
  for (const [key, letter] of [
    ["ArrowRight", "d"],
    ["ArrowRight", "e"],
    ["End", "g"],
    ["ArrowLeft", "f"],
    ["ArrowLeft", "e"],
    ["Home", "a"],
    ["ArrowRight", "b"],
  ] as const) {
    await page.keyboard.press(key);
    await expect.poll(read).toEqual(inView(letter));
    await expect(tab(letter)).toBeFocused();
    expect(await focusRing()).toEqual(wholeRing);
  }

  // A shorter name changes the size of the active tab, and a deletion makes
  // its neighbor active, both away from what the strip shows.
  await tab("f").click();
  await expect.poll(read).toEqual(inView("f"));
  await scrollToStart();
  await page.getByTestId(networkAnalysisTestId("rename-trigger")).click();
  await page
    .getByTestId(networkAnalysisTestId("rename-input"))
    .fill("table-f renamed");
  await page.getByTestId(networkAnalysisTestId("rename-submit")).click();
  await expect(tab("f")).toContainText("table-f renamed");
  await expect.poll(read).toEqual(inView("f"));
  await scrollToStart();
  await page.getByTestId(networkAnalysisTestId("delete-trigger")).click();
  await page
    .getByTestId(networkAnalysisTestId("delete-confirmation"))
    .fill("table-f renamed");
  await page.getByTestId(networkAnalysisTestId("delete-confirm")).click();
  await expect(tab("f")).toHaveCount(0);
  await expect.poll(read).toEqual(inView("g"));
});

test("a11y Network Analysis temporal navigation keeps focus and announces selection clearing", async ({
  page,
}) => {
  const graph = await temporalGraph(page);
  const first = graph.edge_annotations.find(
    (e) =>
      e.selector.kind === "time_bucket_edge" &&
      Date.parse(e.selector.bucket_start_utc) ===
        Date.parse("2026-07-10T00:00:00Z"),
  );
  if (!first) throw new Error("Missing temporal edge");
  const control = page
    .getByTestId(networkAnalysisEdgeTestId(first.selector.source_edge_id))
    .getByRole("button", { name: /^Select edge/u });
  await control.focus();
  await control.press("Enter");
  const close = page.getByRole("button", { name: "Close graph contributors" });
  await close.focus();
  await close.press("Escape");
  await expect(control).toBeFocused();
  await control.press("Enter");
  await nextBucket(page);
  await expect(page.getByRole("button", { name: "Next bucket" })).toBeFocused();
  await expect(
    page.getByTestId(networkAnalysisTestId("graph-live-region")),
  ).toContainText("Bucket 2 of 3. Selection cleared.");
  await nextBucket(page);
  const next = page.getByRole("button", { name: "Next bucket" });
  await expect(next).toHaveAttribute("aria-disabled", "true");
  await next.press("Enter");
  await expect(next).toBeFocused();
  await expect(page.getByText("Bucket 3 of 3", { exact: true })).toBeVisible();
  const focusStyle = await next.evaluate((node) => {
    const style = getComputedStyle(node);
    return { outline: style.outlineStyle, width: style.outlineWidth };
  });
  expect(focusStyle.outline).not.toBe("none");
  expect(focusStyle.width).not.toBe("0px");
  // The command became unavailable while it held focus, so it stayed
  // focusable. Once focus departs it is no tab stop.
  await expect(next).toHaveJSProperty("disabled", false);
  await page.getByRole("button", { name: "Previous bucket" }).focus();
  await expect(next).toHaveJSProperty("disabled", true);
  await test.info().attach("exploration-accessibility.txt", {
    contentType: "text/plain",
    body: await page
      .getByTestId(networkAnalysisTestId("graph-panel"))
      .ariaSnapshot(),
  });
});
