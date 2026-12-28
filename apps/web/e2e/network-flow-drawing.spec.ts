import { Buffer } from "node:buffer";
import { networkFlowDecoders } from "@cartulary/protocol-ts/network-flow";
import {
  networkAnalysisEdgeTestId,
  networkAnalysisTestId,
  networkAnalysisVertexTestId,
} from "@cartulary/ui-contracts";
import type { Page, Request } from "@playwright/test";
import { expect, test } from "./fixtures";
import { expectVisibleFocus } from "./support/accessibility/keyboard";
import {
  type DrawnMarks,
  type DrawnPoint,
  drawnMarks,
  graphDrawingRegion,
  pressDrawing,
} from "./support/extensions/network_flow_activity/drawing";
import {
  importNetworkFlowCSV,
  openClaimedNetworkAnalysis,
} from "./support/extensions/network_flow_activity/workspace";

const graphRoute = /\/network-flow\/graphs\/query$/;
const contributorRoute = /\/network-flow\/graphs\/contributors\/query$/;
const drawingCode = /\/assets\/GraphDrawingSurface-[^/]+\.js$/u;
const layoutWorker = /\/assets\/graphDrawingLayout\.worker-[^/]+\.js$/u;
const header =
  "Start Time,End Time,Source IP,Destination IP,Source Port,Destination Port,Protocol,Bytes,Packets";
const flow = (
  hour: number,
  minute: number,
  from: number,
  to: number,
  port: number,
) =>
  `2026-07-10T0${hour}:${String(minute).padStart(2, "0")}:00Z,2026-07-10T0${hour}:${String(minute + 1).padStart(2, "0")}:00Z,10.0.0.${from},10.0.0.${to},50000,${port},6,10,1`;

/**
 * Four endpoints in a chain. 10.0.0.1 reaches 10.0.0.2 on two ports, so that
 * pair's line stands for two edges; the other two lines stand for one each.
 */
const chain = [
  flow(0, 0, 1, 2, 443),
  flow(0, 2, 1, 2, 443),
  flow(0, 4, 1, 2, 80),
  flow(0, 6, 2, 3, 443),
  flow(0, 8, 3, 4, 53),
];

const cannotDraw =
  "This browser cannot draw the graph. Lists shows the same result.";
const stopped = "The drawing stopped. Lists shows the same result.";

function tab(page: Page, presentation: "drawing" | "lists") {
  return page.getByTestId(
    networkAnalysisTestId(`graph-presentation-${presentation}`),
  );
}

/** Imports the flows and opens the Graph view, which queries their graph. */
async function openGraph(page: Page, prefix: string, rows: readonly string[]) {
  // Tall enough that the whole drawing is in view below the query controls,
  // so a capture of its region holds nothing but the drawing.
  await page.setViewportSize({ width: 1280, height: 1100 });
  const assets: string[] = [];
  page.on("request", (request) => {
    const { pathname } = new URL(request.url());
    if (drawingCode.test(pathname) || layoutWorker.test(pathname))
      assets.push(pathname);
  });
  await openClaimedNetworkAnalysis(page, prefix);
  await importNetworkFlowCSV(page, {
    displayName: "drawing-source",
    file: {
      name: "drawing.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(`${[header, ...rows].join("\n")}\n`),
    },
  });
  // The drawing's code is a part of its own: nothing has asked for it yet.
  expect(assets).toEqual([]);
  const response = page.waitForResponse((r) => graphRoute.test(r.url()));
  await page.getByTestId(networkAnalysisTestId("mode-graph")).click();
  const result = await response;
  expect(result.status()).toBe(200);
  const decoded = networkFlowDecoders.graphQueryResult.decode(
    (await result.json()).data,
  );
  if (!decoded.ok) throw new Error("Invalid real graph result");
  return { graph: decoded.value, assets };
}

const near = (a: DrawnPoint, b: DrawnPoint, by: number) =>
  Math.hypot(a.x - b.x, a.y - b.y) <= by;
const sameMarks = (a: DrawnMarks, b: DrawnMarks) =>
  a.vertices.length === b.vertices.length &&
  a.selectedPixels === b.selectedPixels &&
  a.vertices.every((at, index) => {
    const other = b.vertices[index];
    return other !== undefined && near(at, other, 0.75);
  });

/** The drawing once it shows `count` vertices and has stopped moving. */
async function settledMarks(page: Page, count: number): Promise<DrawnMarks> {
  let current = await drawnMarks(page);
  await expect
    .poll(async () => {
      const previous = current;
      current = await drawnMarks(page);
      return current.vertices.length === count && sameMarks(previous, current);
    })
    .toBe(true);
  return current;
}

async function description(page: Page): Promise<string> {
  return await graphDrawingRegion(page).evaluate((region) => {
    const id = region.getAttribute("aria-describedby") ?? "";
    return document.getElementById(id)?.textContent ?? "";
  });
}

/** Presses a vertex's shape and returns the endpoint the panel then names. */
async function pressVertex(page: Page, at: DrawnPoint): Promise<string> {
  await pressDrawing(page, at);
  await expect
    .poll(async () => {
      const { selected } = await drawnMarks(page);
      return selected !== null && near(selected, at, 3);
    })
    .toBe(true);
  const named = /Selected: vertex (\S+)\. /u.exec(await description(page));
  if (!named?.[1]) throw new Error("The drawing names no selected vertex");
  return named[1];
}

/**
 * Each drawn vertex's endpoint, found by pressing it. The drawer takes room
 * from the region, so where it is closed it is opened first, and the marks
 * then keep their places for as long as it stays open.
 */
async function endpointPositions(
  page: Page,
  count: number,
  drawerIs: "closed" | "open",
) {
  const drawer = page.getByTestId(networkAnalysisTestId("contributor-drawer"));
  if (drawerIs === "closed") {
    await expect(drawer).toHaveCount(0);
    const [first] = (await settledMarks(page, count)).vertices;
    if (!first) throw new Error("No vertex is drawn");
    await pressDrawing(page, first);
  }
  await expect(drawer).toBeVisible();
  const marks = await settledMarks(page, count);
  const positions = new Map<string, DrawnPoint>();
  for (const at of marks.vertices)
    positions.set(await pressVertex(page, at), at);
  expect(positions.size).toBe(count);
  return positions;
}

/** The side of a cell of the library's picking image, in CSS px. */
const pickingCell = 2;
/**
 * The half-width of a band through a disc's centre, from the area of the
 * band that lies inside the disc.
 */
function bandHalfWidth(area: number, radius: number): number {
  let low = 0;
  let high = radius;
  for (let step = 0; step < 40; step += 1) {
    const half = (low + high) / 2;
    const inside =
      2 *
      (half * Math.sqrt(radius ** 2 - half ** 2) +
        radius ** 2 * Math.asin(half / radius));
    if (inside < area) low = half;
    else high = half;
  }
  return (low + high) / 2;
}
const midpoint = (a: DrawnPoint, b: DrawnPoint) => ({
  x: (a.x + b.x) / 2,
  y: (a.y + b.y) / 2,
});
function at(positions: ReadonlyMap<string, DrawnPoint>, endpoint: string) {
  const point = positions.get(endpoint);
  if (!point) throw new Error(`No drawn vertex for ${endpoint}`);
  return point;
}
const selectorOf = (request: Request) =>
  (request.postDataJSON() as { selector: unknown }).selector;

test("Network Analysis draws an accepted graph and selects from the drawing and the lists alike", async ({
  page,
}) => {
  const { graph, assets } = await openGraph(page, "GNDRAW", chain);
  const region = graphDrawingRegion(page);
  await expect(tab(page, "drawing")).toHaveAttribute("aria-selected", "true");
  await expect(region).toBeVisible();
  // The drawing's code arrived when the drawing was first shown.
  expect(assets.some((path) => drawingCode.test(path))).toBe(true);
  expect(graph.graph_projection_result.vertices).toHaveLength(4);
  expect(graph.graph_projection_result.edges).toHaveLength(4);
  const resting = await settledMarks(page, 4);
  expect(resting.selectedPixels).toBe(0);
  expect(resting.linePixels).toBeGreaterThan(0);
  // A vertex is a filled circle 6 CSS px across.
  expect(resting.vertexDiameter).toBeGreaterThan(5.5);
  expect(resting.vertexDiameter).toBeLessThan(6.5);
  expect(await description(page)).toBe(
    "4 vertices and 4 edges drawn. Lists holds the same objects.",
  );
  // The lists' elements are not mounted beside the drawing.
  await expect(
    page.getByRole("button", { name: /^Select vertex/u }),
  ).toHaveCount(0);

  const requests: Request[] = [];
  page.on("request", (request) => {
    if (contributorRoute.test(request.url())) requests.push(request);
  });
  const drawer = page.getByTestId(networkAnalysisTestId("contributor-drawer"));

  // A press on a vertex's shape is the vertex selection of the lists.
  const [firstMark] = resting.vertices;
  if (!firstMark) throw new Error("No vertex is drawn");
  let read = page.waitForRequest((r) => contributorRoute.test(r.url()));
  await pressDrawing(page, firstMark);
  const vertexRequest = await read;
  await expect(drawer).toBeVisible();
  const pressed = graph.vertex_selectors.find(
    (entry) =>
      JSON.stringify(entry.selector) ===
      JSON.stringify(selectorOf(vertexRequest)),
  );
  if (!pressed) throw new Error("The request holds no server vertex selector");
  await expect(drawer).toContainText(
    `Vertex ${pressed.selector.endpoint_value}`,
  );
  await expect(region).toBeFocused();

  // With the drawer open the region keeps its size, so positions hold.
  const positions = await endpointPositions(page, 4, "open");
  expect([...positions.keys()].sort()).toEqual([
    "10.0.0.1",
    "10.0.0.2",
    "10.0.0.3",
    "10.0.0.4",
  ]);

  // The selection made in the drawing is the selection of the lists.
  await pressVertex(page, at(positions, "10.0.0.3"));
  // Its shape keeps its size and gains a ring 2 CSS px wide at a 2 CSS px gap.
  const ringed = (await settledMarks(page, 4)).selectedVertex;
  expect(ringed?.painted).toBeGreaterThan(9.4);
  expect(ringed?.painted).toBeLessThan(10.6);
  expect(ringed?.outer).toBeGreaterThanOrEqual(13);
  expect(ringed?.outer).toBeLessThanOrEqual(15);
  const third = graph.vertex_selectors.find(
    (entry) => entry.selector.endpoint_value === "10.0.0.3",
  );
  if (!third) throw new Error("Missing server vertex");
  await tab(page, "lists").click();
  await expect(region).toHaveCount(0);
  await expect(
    page
      .getByTestId(networkAnalysisVertexTestId(third.selector.source_vertex_id))
      .getByRole("button", { name: /^Select vertex/u }),
  ).toHaveAttribute("aria-pressed", "true");

  // And a selection made in the lists shows in the drawing, at the positions
  // the result already had.
  const lastEdge = graph.edge_annotations.find(
    (entry) => entry.selector.destination_endpoint_value === "10.0.0.4",
  );
  if (!lastEdge) throw new Error("Missing server edge");
  read = page.waitForRequest((r) => contributorRoute.test(r.url()));
  await page
    .getByTestId(networkAnalysisEdgeTestId(lastEdge.selector.source_edge_id))
    .getByRole("button", { name: /^Select edge/u })
    .click();
  const listRequest = await read;
  expect(selectorOf(listRequest)).toEqual(lastEdge.selector);
  await tab(page, "drawing").click();
  await expect(region).toBeVisible();
  const withEdge = await settledMarks(page, 4);
  expect(await description(page)).toContain("Selected: edge ");
  if (!withEdge.selected) throw new Error("The drawing shows no selection");
  expect(
    near(
      withEdge.selected,
      midpoint(at(positions, "10.0.0.3"), at(positions, "10.0.0.4")),
      3,
    ),
  ).toBe(true);
  for (const [endpoint, point] of positions)
    expect(
      withEdge.vertices.some((mark) => near(mark, point, 1)),
      `${endpoint} kept its position`,
    ).toBe(true);
  // A line is 1 CSS px wide, and the selected line 2 CSS px wider.
  const [selectedWidth, restingWidth] = (
    await drawnMarks(page, [
      {
        from: at(positions, "10.0.0.3"),
        to: at(positions, "10.0.0.4"),
        selected: true,
      },
      {
        from: at(positions, "10.0.0.2"),
        to: at(positions, "10.0.0.3"),
        selected: false,
      },
    ])
  ).lineWidths;
  expect(selectedWidth).toBeGreaterThan(2.6);
  expect(selectedWidth).toBeLessThan(3.4);
  expect(restingWidth).toBeGreaterThan(0.8);
  expect(restingWidth).toBeLessThan(1.2);

  // A line that stands for one edge selects that edge.
  const middleEdge = graph.edge_annotations.find(
    (entry) => entry.selector.destination_endpoint_value === "10.0.0.3",
  );
  if (!middleEdge) throw new Error("Missing server edge");
  read = page.waitForRequest((r) => contributorRoute.test(r.url()));
  await pressDrawing(
    page,
    midpoint(at(positions, "10.0.0.2"), at(positions, "10.0.0.3")),
  );
  const lineRequest = await read;
  expect(selectorOf(lineRequest)).toEqual(middleEdge.selector);
  // The drawing's request is the lists' request: the stable selector, and
  // nothing the drawing computed.
  expect(Object.keys(lineRequest.postDataJSON()).sort()).toEqual(
    Object.keys(listRequest.postDataJSON()).sort(),
  );

  // A line that stands for several edges lists them and asks for nothing.
  const issued = requests.length;
  const several = graph.edge_annotations.filter(
    (entry) => entry.selector.destination_endpoint_value === "10.0.0.2",
  );
  expect(several).toHaveLength(2);
  await pressDrawing(
    page,
    midpoint(at(positions, "10.0.0.1"), at(positions, "10.0.0.2")),
  );
  const lineList = page.getByRole("complementary", {
    name: "Edges of the line",
  });
  await expect(lineList).toBeVisible();
  await expect(lineList).toContainText("10.0.0.1");
  await expect(lineList).toContainText("10.0.0.2");
  await expect(lineList).toContainText("This line stands for 2 edges.");
  const choices = lineList.getByRole("button", { name: /^Select edge/u });
  await expect(choices).toHaveCount(2);
  expect(await description(page)).toContain("Selected: line ");
  // The line is drawn as selected while its edges are listed.
  const listed = await settledMarks(page, 4);
  if (!listed.selected)
    throw new Error("The listed line is not drawn selected");
  expect(
    near(
      listed.selected,
      midpoint(at(positions, "10.0.0.1"), at(positions, "10.0.0.2")),
      3,
    ),
  ).toBe(true);
  expect(requests).toHaveLength(issued);

  // Choosing a listed edge is that edge's selection.
  read = page.waitForRequest((r) => contributorRoute.test(r.url()));
  await choices.first().click();
  const chosen = selectorOf(await read);
  expect(
    several.filter(
      (entry) => JSON.stringify(entry.selector) === JSON.stringify(chosen),
    ),
  ).toHaveLength(1);
  await expect(
    page.getByRole("complementary", { name: "Graph contributors" }),
  ).toBeVisible();

  // A mark's hit area reaches 4 CSS px beyond its drawn edge. The library
  // answers a press from a picking image whose cells are 2 CSS px square, so
  // no one press finds that edge to the pixel. Presses one cell apart ask
  // every cell once, wherever the cells lie, and the share that answers for
  // a mark gives its hit area.
  const end = at(positions, "10.0.0.4");
  const inner = at(positions, "10.0.0.3");
  const rest = at(positions, "10.0.0.1");
  const box = await region.boundingBox();
  if (!box) throw new Error("The drawing's region has no box");
  const pressAt = async (point: DrawnPoint) => {
    await page.mouse.click(box.x + point.x, box.y + point.y);
    // Two frames: the panel has named the selection, and the library takes
    // the next press as a press of its own.
    await page.evaluate(
      () =>
        new Promise((done) =>
          requestAnimationFrame(() => requestAnimationFrame(done)),
        ),
    );
    return await description(page);
  };
  /** The share of the cells within a radius of a point that answer for a mark. */
  const answering = async (
    centre: DrawnPoint,
    radius: number,
    mark: string,
  ) => {
    let asked = 0;
    let answered = 0;
    for (let dx = -radius; dx <= radius; dx += pickingCell)
      for (let dy = -radius; dy <= radius; dy += pickingCell) {
        if (Math.hypot(dx, dy) > radius) continue;
        asked += 1;
        const named = await pressAt({ x: centre.x + dx, y: centre.y + dy });
        if (named.includes(mark)) answered += 1;
        // Each press is made with the first vertex selected and every other
        // mark at rest.
        if (!named.includes("vertex 10.0.0.1."))
          expect(await pressAt(rest)).toContain("vertex 10.0.0.1.");
      }
    return answered / asked;
  };
  expect(await pressAt(rest)).toContain("vertex 10.0.0.1.");
  // A vertex is 6 px across, so its hit area is a disc of radius 3 + 4.
  const around = 11;
  const vertexArea =
    (await answering(end, around, "vertex 10.0.0.4.")) * Math.PI * around ** 2;
  const vertexReach = Math.sqrt(vertexArea / Math.PI) - 3;
  // A line is 1 px wide, so its hit area is a band of half-width 0.5 + 4.
  expect(Math.hypot(end.x - inner.x, end.y - inner.y)).toBeGreaterThan(
    4 * around,
  );
  const lineArea =
    (await answering(
      midpoint(inner, end),
      around,
      "edge 10.0.0.3 → 10.0.0.4",
    )) *
    Math.PI *
    around ** 2;
  const lineReach = bandHalfWidth(lineArea, around) - 0.5;
  expect(vertexReach).toBeGreaterThan(3.4);
  expect(vertexReach).toBeLessThan(5);
  // A line that runs along the cells answers in whole rows of them, so its
  // band is a cell wider or narrower by where the line falls.
  expect(lineReach).toBeGreaterThan(3);
  expect(lineReach).toBeLessThan(5.6);
  await pressVertex(page, at(positions, "10.0.0.1"));
  // Closing the drawer returns focus to the drawing's region.
  await page.getByTestId(networkAnalysisTestId("contributor-close")).click();
  await expect(drawer).toHaveCount(0);
  await expect(region).toBeFocused();
  expect((await settledMarks(page, 4)).selectedPixels).toBe(0);
});

test("Network Analysis keeps a drawing's positions across buckets, the Saved switch and a second layout", async ({
  page,
}) => {
  const workers: string[] = [];
  page.on("worker", (worker) => workers.push(new URL(worker.url()).pathname));
  const layouts = () =>
    workers.filter((path) => layoutWorker.test(path)).length;
  // 10.0.0.2 and 10.0.0.3 exchange flows in both hours; 10.0.0.1 is seen only
  // in the first and 10.0.0.4 only in the third.
  await openGraph(page, "GNDRAWTIME", [
    flow(0, 0, 1, 2, 443),
    flow(0, 2, 2, 3, 443),
    flow(2, 0, 2, 3, 443),
    flow(2, 2, 3, 4, 443),
  ]);
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  const stored = () =>
    page.evaluate(() =>
      JSON.stringify([{ ...localStorage }, { ...sessionStorage }]),
    );
  const storedBefore = await stored();

  // Two layouts of one result give the same positions: leaving the Graph view
  // clears its result, and returning reads and arranges it again.
  const whole = await endpointPositions(page, 4, "closed");
  expect(layouts()).toBe(1);
  await page.getByTestId(networkAnalysisTestId("mode-rows")).click();
  await expect(region).toHaveCount(0);
  const reread = page.waitForResponse((r) => graphRoute.test(r.url()));
  await page.getByTestId(networkAnalysisTestId("mode-graph")).click();
  expect((await reread).status()).toBe(200);
  await expect(region).toBeVisible();
  const again = await endpointPositions(page, 4, "closed");
  expect(layouts()).toBe(2);
  for (const [endpoint, point] of whole)
    expect(
      near(at(again, endpoint), point, 1),
      `${endpoint} is arranged the same way twice`,
    ).toBe(true);

  // One layout serves every bucket of a temporal result.
  await page.getByLabel("Time buckets", { exact: true }).check();
  await page.getByLabel("Flow starts at or after").fill("2026-07-10T00:00:00Z");
  await page.getByLabel("Flow starts before").fill("2026-07-10T03:00:00Z");
  const response = page.waitForResponse((r) => graphRoute.test(r.url()));
  await page.getByTestId(networkAnalysisTestId("accepted-query-apply")).click();
  expect((await response).status()).toBe(200);
  await expect(page.getByText("Bucket 1 of 3", { exact: true })).toBeVisible();
  const firstBucket = await endpointPositions(page, 3, "closed");
  expect(layouts()).toBe(3);
  expect([...firstBucket.keys()].sort()).toEqual([
    "10.0.0.1",
    "10.0.0.2",
    "10.0.0.3",
  ]);
  const next = page.getByRole("button", { name: "Next bucket" });
  await next.click();
  // A bucket with no flow shows its empty state and no canvas.
  await expect(
    page.getByText("No flows start in this bucket.", { exact: true }),
  ).toBeVisible();
  await expect(region).toHaveCount(0);
  await next.click();
  await expect(page.getByText("Bucket 3 of 3", { exact: true })).toBeVisible();
  await expect(region).toBeVisible();
  const thirdBucket = await endpointPositions(page, 3, "closed");
  expect([...thirdBucket.keys()].sort()).toEqual([
    "10.0.0.2",
    "10.0.0.3",
    "10.0.0.4",
  ]);
  for (const endpoint of ["10.0.0.2", "10.0.0.3"])
    expect(
      near(at(thirdBucket, endpoint), at(firstBucket, endpoint), 1),
      `${endpoint} has one position in both buckets`,
    ).toBe(true);
  expect(layouts()).toBe(3);

  // The positions are kept across the Saved switch, with no layout.
  await page.getByTestId(networkAnalysisTestId("graph-surface-saved")).click();
  await expect(region).toHaveCount(0);
  await page
    .getByTestId(networkAnalysisTestId("graph-surface-explore"))
    .click();
  await expect(page.getByText("Bucket 3 of 3", { exact: true })).toBeVisible();
  await expect(region).toBeVisible();
  // The selection came back with the result, so the drawer is open.
  const returned = await endpointPositions(page, 3, "open");
  for (const [endpoint, point] of thirdBucket)
    expect(
      near(at(returned, endpoint), point, 1),
      `${endpoint} kept its position across the Saved switch`,
    ).toBe(true);
  expect(layouts()).toBe(3);
  // Nothing of the drawing is kept in browser storage.
  expect(await stored()).toBe(storedBefore);
});

test("Network Analysis shows the lists and states why where the browser cannot draw", async ({
  page,
}) => {
  await page.addInitScript(() => {
    const context = HTMLCanvasElement.prototype.getContext;
    HTMLCanvasElement.prototype.getContext = function (
      this: HTMLCanvasElement,
      kind: string,
      ...rest: unknown[]
    ) {
      return kind === "webgl2"
        ? null
        : Reflect.apply(context, this, [kind, ...rest]);
    } as typeof context;
  });
  const { graph, assets } = await openGraph(page, "GNDRAWNONE", chain);
  // The lists are shown first, and they work.
  await expect(tab(page, "lists")).toHaveAttribute("aria-selected", "true");
  const controls = page.getByRole("button", { name: /^Select vertex/u });
  await expect(controls).toHaveCount(4);
  await expect(page.getByText(cannotDraw, { exact: true })).toHaveCount(0);

  await expect(tab(page, "drawing")).toBeEnabled();
  await tab(page, "drawing").click();
  await expect(page.getByText(cannotDraw, { exact: true })).toBeVisible();
  await expect(graphDrawingRegion(page)).toHaveCount(0);
  await expect(controls).toHaveCount(0);
  await expect(
    page.getByText(/Query totals: 1 table · 4 vertices · 4 edges/u),
  ).toBeVisible();

  await tab(page, "lists").click();
  const [vertex] = graph.vertex_selectors;
  if (!vertex) throw new Error("Missing server vertex");
  const read = page.waitForRequest((r) => contributorRoute.test(r.url()));
  await page
    .getByTestId(networkAnalysisVertexTestId(vertex.selector.source_vertex_id))
    .getByRole("button", { name: /^Select vertex/u })
    .click();
  expect(selectorOf(await read)).toEqual(vertex.selector);
  await expect(
    page.getByTestId(networkAnalysisTestId("contributor-drawer")),
  ).toBeVisible();
  // No drawing was made, so none of its code was asked for.
  expect(assets).toEqual([]);
});

test("Network Analysis states a stopped drawing, returns to it when restored, and draws it again on command", async ({
  page,
}) => {
  await openGraph(page, "GNDRAWLOST", chain);
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  const before = await settledMarks(page, 4);
  type Held = Window & { heldContext?: WEBGL_lose_context };
  const lose = () =>
    region.evaluate((element) => {
      for (const canvas of element.querySelectorAll("canvas")) {
        const extension = canvas
          .getContext("webgl2")
          ?.getExtension("WEBGL_lose_context");
        if (!extension) continue;
        (window as Held).heldContext = extension;
        extension.loseContext();
      }
    });
  const statement = page.getByText(stopped, { exact: true });
  const again = page.getByRole("button", { name: "Draw again" });

  await lose();
  await expect(statement).toBeVisible();
  await expect(again).toBeVisible();
  await expect(region).toBeHidden();
  await expect(tab(page, "drawing")).toHaveAttribute("aria-selected", "true");
  // The lists keep working beside a stopped drawing.
  await tab(page, "lists").click();
  await expect(
    page.getByRole("button", { name: /^Select vertex/u }),
  ).toHaveCount(4);
  await tab(page, "drawing").click();
  await expect(region).toBeVisible();
  expect(sameMarks(await settledMarks(page, 4), before)).toBe(true);

  // A context the browser restores brings the same drawing back.
  await lose();
  await expect(statement).toBeVisible();
  await page.evaluate(() => (window as Held).heldContext?.restoreContext());
  await expect(statement).toHaveCount(0);
  await expect(region).toBeVisible();
  expect(sameMarks(await settledMarks(page, 4), before)).toBe(true);

  // A context that stays lost is drawn again on command.
  await lose();
  await expect(statement).toBeVisible();
  await again.click();
  await expect(statement).toHaveCount(0);
  await expect(region).toBeVisible();
  expect(sameMarks(await settledMarks(page, 4), before)).toBe(true);
});

test("Network Analysis arranges a drawing in a worker that leaves typing free and ends with the view", async ({
  page,
}) => {
  // A message to the layout's worker waits until the test lets it through, so
  // the layout is still running while the test types.
  type Held = Window & { releaseWorkers?: () => void };
  await page.addInitScript(() => {
    const held: (() => void)[] = [];
    (window as Held).releaseWorkers = () => {
      for (const send of held.splice(0)) send();
    };
    const Native = window.Worker;
    const layouts = new WeakSet<Worker>();
    window.Worker = class extends Native {
      constructor(url: string | URL, options?: WorkerOptions) {
        super(url, options);
        if (String(url).includes("graphDrawingLayout")) layouts.add(this);
      }
      override postMessage(...message: unknown[]) {
        const send = () =>
          Reflect.apply(Native.prototype.postMessage, this, message);
        if (layouts.has(this)) held.push(send);
        else send();
      }
    };
  });
  const running = () =>
    page.workers().filter((worker) => layoutWorker.test(worker.url())).length;
  await openGraph(page, "GNDRAWWORK", chain);
  const region = graphDrawingRegion(page);
  const pending = page.getByText("Arranging 4 vertices", { exact: true });
  await expect(pending).toBeVisible();
  await expect(region).toHaveCount(0);
  await expect.poll(running).toBe(1);
  // The status strip does not change while positions are computed.
  await expect(page.getByTestId(networkAnalysisTestId("status"))).toContainText(
    "graph available",
  );
  const endpoint = page.getByLabel("Endpoint IP value");
  await endpoint.fill("10.0.0.2");
  await expect(endpoint).toHaveValue("10.0.0.2");
  await expect(pending).toBeVisible();

  await page.evaluate(() => (window as Held).releaseWorkers?.());
  await expect(region).toBeVisible();
  await expect(pending).toHaveCount(0);
  await settledMarks(page, 4);
  await expect.poll(running).toBe(0);

  // A layout still running when the view closes ends with it.
  await page.getByTestId(networkAnalysisTestId("mode-rows")).click();
  await page.getByTestId(networkAnalysisTestId("mode-graph")).click();
  await expect(pending).toBeVisible();
  await expect.poll(running).toBe(1);
  await page.getByTestId(networkAnalysisTestId("mode-rows")).click();
  await expect(pending).toHaveCount(0);
  await expect.poll(running).toBe(0);
});

test("a11y Network Analysis graph drawing is one tab stop whose keys move, zoom and fit the view", async ({
  page,
}) => {
  await openGraph(page, "GNDRAWKEYS", chain);
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  const fitted = await settledMarks(page, 4);
  await expect(region).toHaveAccessibleName("Graph drawing");
  await expect(region).toHaveAccessibleDescription(
    "4 vertices and 4 edges drawn. Lists holds the same objects.",
  );

  // Fit precedes the region, and the region is one stop: Tab enters it and
  // Tab leaves it.
  const fit = page.getByRole("button", { name: "Fit", exact: true });
  await fit.focus();
  await page.keyboard.press("Tab");
  await expect(region).toBeFocused();
  await expectVisibleFocus(region);
  const moved = async (from: DrawnMarks) => {
    const now = await settledMarks(page, 4);
    const [a, b] = [now.vertices[0], from.vertices[0]];
    if (!a || !b) throw new Error("No vertex is drawn");
    return { now, dx: a.x - b.x, dy: a.y - b.y };
  };
  const span = (marks: DrawnMarks) => {
    const [first] = marks.vertices;
    const last = marks.vertices.at(-1);
    if (!first || !last) throw new Error("No vertex is drawn");
    return Math.hypot(last.x - first.x, last.y - first.y);
  };

  // Minus and plus zoom about the center by half again.
  await page.keyboard.press("-");
  const out = await settledMarks(page, 4);
  expect(span(out) / span(fitted)).toBeCloseTo(1 / 1.5, 1);
  fitted.vertices.forEach((mark, index) => {
    const closer = {
      x: fitted.width / 2 + (mark.x - fitted.width / 2) / 1.5,
      y: fitted.height / 2 + (mark.y - fitted.height / 2) / 1.5,
    };
    expect(near(out.vertices[index] ?? { x: 0, y: 0 }, closer, 2)).toBe(true);
  });

  // The arrow keys move the view by an eighth of the region, so the marks
  // move the other way.
  await page.keyboard.press("ArrowRight");
  let step = await moved(out);
  expect(Math.abs(step.dx + out.width / 8)).toBeLessThan(2);
  expect(Math.abs(step.dy)).toBeLessThan(1);
  await page.keyboard.press("ArrowDown");
  step = await moved(out);
  expect(Math.abs(step.dx + out.width / 8)).toBeLessThan(2);
  expect(Math.abs(step.dy + out.height / 8)).toBeLessThan(2);
  await page.keyboard.press("ArrowLeft");
  await page.keyboard.press("ArrowUp");
  expect(sameMarks((await moved(out)).now, out)).toBe(true);
  await page.keyboard.press("+");
  expect(sameMarks(await settledMarks(page, 4), fitted)).toBe(true);

  // Zero fits the whole drawing, from any view.
  await page.keyboard.press("-");
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("0");
  expect(sameMarks(await settledMarks(page, 4), fitted)).toBe(true);
  // No other key is the drawing's, and the marks keep their size at any zoom.
  await page.keyboard.press("a");
  await page.keyboard.press("Enter");
  expect(sameMarks(await settledMarks(page, 4), fitted)).toBe(true);
  await expect(
    page.getByTestId(networkAnalysisTestId("contributor-drawer")),
  ).toHaveCount(0);

  // The Fit command does what the zero key does.
  await page.keyboard.press("-");
  await settledMarks(page, 4);
  await fit.click();
  expect(sameMarks(await settledMarks(page, 4), fitted)).toBe(true);

  // Under reduced motion the view is where it goes at once: two frames
  // after the key, well inside the reduced bound.
  await page.emulateMedia({ reducedMotion: "reduce" });
  await region.focus();
  await page.keyboard.press("-");
  await page.evaluate(
    () =>
      new Promise((done) =>
        requestAnimationFrame(() => requestAnimationFrame(done)),
      ),
  );
  expect(sameMarks(await drawnMarks(page), out)).toBe(true);
  await page.keyboard.press("0");
  await page.emulateMedia({ reducedMotion: "no-preference" });
  expect(sameMarks(await settledMarks(page, 4), fitted)).toBe(true);

  // A selected object moved out of view is stated, with a command that
  // centers it.
  const [mark] = fitted.vertices;
  if (!mark) throw new Error("No vertex is drawn");
  await pressDrawing(page, mark);
  const drawer = page.getByTestId(networkAnalysisTestId("contributor-drawer"));
  await expect(drawer).toBeVisible();
  const outside = drawer.getByText("Selected object is outside the view.");
  await expect(outside).toHaveCount(0);
  await region.focus();
  for (let press = 0; press < 3; press += 1) await page.keyboard.press("+");
  for (let press = 0; press < 12; press += 1)
    await page.keyboard.press("ArrowDown");
  for (let press = 0; press < 12; press += 1)
    await page.keyboard.press("ArrowRight");
  await expect(outside).toBeVisible();
  const center = drawer.getByRole("button", {
    name: "Center selected object",
  });
  await center.focus();
  await center.press("Enter");
  await expect(outside).toHaveCount(0);
  await expect
    .poll(async () => {
      const marks = await drawnMarks(page);
      return (
        marks.selected !== null &&
        near(marks.selected, { x: marks.width / 2, y: marks.height / 2 }, 3)
      );
    })
    .toBe(true);

  // Selecting by keyboard is through the lists, one arrow key away.
  await tab(page, "drawing").focus();
  await page.keyboard.press("ArrowRight");
  await expect(tab(page, "lists")).toBeFocused();
  await expect(tab(page, "lists")).toHaveAttribute("aria-selected", "true");
  await expect(
    page.getByRole("button", { name: /^Select vertex/u }).first(),
  ).toBeVisible();
});
