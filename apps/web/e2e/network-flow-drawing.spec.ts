import { Buffer } from "node:buffer";
import { networkFlowDecoders } from "@cartulary/protocol-ts/network-flow";
import {
  cartularyDesignTokenVars,
  dataTestIdSelector,
  networkAnalysisEdgeTestId,
  networkAnalysisSavedGraphEdgeTestId,
  networkAnalysisSavedGraphVertexTestId,
  networkAnalysisTestId,
  networkAnalysisVertexTestId,
  workbookShellSlotTestId,
} from "@cartulary/ui-contracts";
import type { Locator, Page, Request } from "@playwright/test";
import { expect, test } from "./fixtures";
import { expectVisibleFocus } from "./support/accessibility/keyboard";
import { csrfHeaders } from "./support/auth/browserSession";
import {
  captureDrawingThrough,
  type DrawnMarks,
  type DrawnPoint,
  type DrawnVertex,
  drawingMiddle,
  drawnChange,
  drawnCover,
  drawnLinePixels,
  drawnMarks,
  drawnPicture,
  drawnRaisedAt,
  graphDrawingRegion,
  pointAtDrawing,
  pressDrawing,
  pressDrawingAt,
  restPointer,
} from "./support/extensions/network_flow_activity/drawing";
import {
  importNetworkFlowCSV,
  openClaimedNetworkAnalysis,
  openGraphQueryControls,
} from "./support/extensions/network_flow_activity/workspace";
import { uniqueTxn } from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { installOwnedRoute } from "./support/transport/requestInterception";
import { expectNetworkAnalysisGraphRoom } from "./support/workbook/presentationGeometry";

const graphRoute = /\/network-flow\/graphs\/query$/;
const contributorRoute = /\/network-flow\/graphs\/contributors\/query$/;
const savedResultRoute = /\/network-flow\/graph-views\/[^/]+\/result$/u;
const savedContributorRoute =
  /\/network-flow\/graph-views\/[^/]+\/contributors\/query$/u;
const drawingCode = /\/assets\/GraphDrawingSurface-[^/]+\.js$/u;
const layoutWorker = /\/assets\/graphDrawingLayout\.worker-[^/]+\.js$/u;
const header =
  "Start Time,End Time,Source IP,Destination IP,Source Port,Destination Port,Protocol,Bytes,Packets";
const flowBetween = (
  hour: number,
  minute: number,
  source: string,
  destination: string,
  port: number,
) =>
  `2026-07-10T0${hour}:${String(minute).padStart(2, "0")}:00Z,2026-07-10T0${hour}:${String(minute + 1).padStart(2, "0")}:00Z,${source},${destination},50000,${port},6,10,1`;
const flow = (
  hour: number,
  minute: number,
  from: number,
  to: number,
  port: number,
) => flowBetween(hour, minute, `10.0.0.${from}`, `10.0.0.${to}`, port);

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

/** The window in which the drawing rows read their marks. */
const drawingSize = { width: 1280, height: 1100 };
/** The corners of the supported sizes, and the ordinary window. */
const supportedSizes = [
  [1440, 900],
  [1280, 720],
  [1024, 720],
  [1024, 640],
  [768, 720],
  [768, 640],
] as const;

const cannotDraw =
  "This browser cannot draw the graph. Lists shows the same result.";
const stopped = "The drawing stopped. Lists shows the same result.";

function tab(page: Page, presentation: "drawing" | "lists") {
  return page.getByTestId(
    networkAnalysisTestId(`graph-presentation-${presentation}`),
  );
}

/** Imports the flows and opens the Graph view, which queries their graph. */
async function openGraph(
  page: Page,
  prefix: string,
  rows: readonly string[],
  displayName = "drawing-source",
  source: { readonly header: string; readonly profileId?: string } = { header },
) {
  // One size for every drawing row, which gives the region a block size well
  // above the ordinary window's.
  await viewportSettlesAt(page, drawingSize);
  const assets: string[] = [];
  page.on("request", (request) => {
    const { pathname } = new URL(request.url());
    if (drawingCode.test(pathname) || layoutWorker.test(pathname))
      assets.push(pathname);
  });
  await openClaimedNetworkAnalysis(page, prefix);
  await importNetworkFlowCSV(page, {
    displayName,
    file: {
      name: "drawing.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(`${[source.header, ...rows].join("\n")}\n`),
    },
    ...(source.profileId ? { sourceProfileId: source.profileId } : {}),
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
  a.vertices.every((at, index) => {
    const other = b.vertices[index];
    return (
      other !== undefined &&
      near(at, other, 0.75) &&
      (at.ring === null) === (other.ring === null) &&
      at.label === other.label
    );
  });
/** The vertex drawn at a point. */
function vertexAt(marks: DrawnMarks, point: DrawnPoint): DrawnVertex {
  const found = marks.vertices.find((vertex) => near(vertex, point, 3));
  if (!found) throw new Error("No vertex is drawn at the point");
  return found;
}
/** The vertex drawn with a ring, which is the selected one. */
const ringed = (marks: DrawnMarks) =>
  marks.vertices.find((vertex) => vertex.ring !== null);
const allAtRest = (marks: DrawnMarks) =>
  marks.vertices.every(
    (vertex) => vertex.paint === "resting" && vertex.ring === null,
  );

/**
 * The sizes Design §13.1 gives the marks of a result that draws at most
 * 1,000 lines, from the counts the server's result holds.
 */
function sizesOf(graph: Awaited<ReturnType<typeof openGraph>>["graph"]) {
  const { vertices, edges } = graph.graph_projection_result;
  const count = (properties: Record<string, unknown>) =>
    Number(properties.flow_row_count);
  const endpoint = new Map(
    vertices.map((vertex) => [
      vertex.vertex_id,
      String(vertex.properties.endpoint_value),
    ]),
  );
  const flows = new Map(
    vertices.map((vertex) => [
      String(vertex.properties.endpoint_value),
      count(vertex.properties),
    ]),
  );
  // Every edge of these rows runs from its source to its destination, so a
  // line is the edges of one ordered pair of endpoints.
  const rows = new Map<string, number>();
  for (const edge of edges) {
    const pair = `${endpoint.get(edge.src_vertex_id)} ${endpoint.get(edge.dst_vertex_id)}`;
    rows.set(pair, (rows.get(pair) ?? 0) + count(edge.properties));
  }
  const greatestFlows = Math.max(...flows.values());
  const greatestRows = Math.max(...rows.values());
  return {
    flows,
    diameter: (of: string) =>
      6 + 22 * Math.sqrt((flows.get(of) ?? 0) / greatestFlows),
    width: (from: string, to: string) =>
      1 + 5 * Math.sqrt((rows.get(`${from} ${to}`) ?? 0) / greatestRows),
  };
}

/** Saves the shown graph and opens its result in the saved result viewer. */
async function saveGraph(page: Page, name: string): Promise<Locator> {
  await page.getByTestId(networkAnalysisTestId("graph-surface-saved")).click();
  const panel = page.getByTestId(networkAnalysisTestId("saved-graphs"));
  await panel.getByTestId(networkAnalysisTestId("saved-graph-create")).click();
  await page.getByTestId(networkAnalysisTestId("saved-graph-name")).fill(name);
  await page.getByRole("button", { name: "Save graph" }).click();
  await expect(
    panel.getByTestId(networkAnalysisTestId("saved-graph-result")),
  ).toBeVisible({ timeout: 15_000 });
  return panel;
}

/** Loses the drawing's graphics context and keeps the means to restore it. */
type HeldContext = Window & { heldContext?: WEBGL_lose_context };
const loseContext = (page: Page) =>
  graphDrawingRegion(page).evaluate((element) => {
    for (const canvas of element.querySelectorAll("canvas")) {
      const extension = canvas
        .getContext("webgl2")
        ?.getExtension("WEBGL_lose_context");
      if (!extension) continue;
      (window as HeldContext).heldContext = extension;
      extension.loseContext();
    }
  });
const restoreContext = (page: Page) =>
  page.evaluate(() => (window as HeldContext).heldContext?.restoreContext());

/**
 * The drawing once it shows `count` vertices and has stopped moving. With
 * `least`, the vertices counted are those at least that many CSS px across.
 */
async function settledMarks(
  page: Page,
  count: number,
  least?: number,
): Promise<DrawnMarks> {
  let current = await drawnMarks(page, [], least);
  await expect
    .poll(async () => {
      const previous = current;
      current = await drawnMarks(page, [], least);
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
      const selected = ringed(await drawnMarks(page));
      return selected !== undefined && near(selected, at, 3);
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

/** How far beyond its drawn edge a mark answers the pointer (Design §13.1). */
const hitReach = 4;
/** The pixels about a point whose middles lie from `least` to `most` of it. */
function pixelsAround(
  { x, y }: DrawnPoint,
  least: number,
  most: number,
): DrawnPoint[] {
  const found: DrawnPoint[] = [];
  for (let px = Math.floor(x - most); px <= x + most; px += 1)
    for (let py = Math.floor(y - most); py <= y + most; py += 1) {
      const far = Math.hypot(px + 0.5 - x, py + 0.5 - y);
      if (far >= least && far <= most) found.push({ x: px, y: py });
    }
  return found;
}
/** How far a point lies from the segment between two others. */
function fromSegment(point: DrawnPoint, a: DrawnPoint, b: DrawnPoint): number {
  const along = Math.min(
    1,
    Math.max(
      0,
      ((point.x - a.x) * (b.x - a.x) + (point.y - a.y) * (b.y - a.y)) /
        ((b.x - a.x) ** 2 + (b.y - a.y) ** 2),
    ),
  );
  return Math.hypot(
    point.x - a.x - along * (b.x - a.x),
    point.y - a.y - along * (b.y - a.y),
  );
}
/** Some of a list, taken evenly from all of it. */
const evenly = <Item>(items: readonly Item[], count: number): Item[] =>
  items.filter(
    (_, index) =>
      Math.floor((index * count) / items.length) !==
      Math.floor(((index - 1) * count) / items.length),
  );
/**
 * Presses the drawing and returns what the panel then names. Two frames: the
 * panel has named the selection, and the library takes the next press as a
 * press of its own.
 */
async function pressAndName(page: Page, point: DrawnPoint): Promise<string> {
  await pressDrawingAt(page, point);
  await page.evaluate(
    () =>
      new Promise((done) =>
        requestAnimationFrame(() => requestAnimationFrame(done)),
      ),
  );
  return await description(page);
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
  const sizes = sizesOf(graph);
  const resting = await settledMarks(page, 4);
  expect(allAtRest(resting)).toBe(true);
  expect(resting.linePixels).toBeGreaterThan(0);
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
  const third = vertexAt(
    await settledMarks(page, 4),
    at(positions, "10.0.0.3"),
  );
  expect(third.paint).toBe("raised");
  expect(Math.abs(third.diameter - sizes.diameter("10.0.0.3"))).toBeLessThan(
    0.8,
  );
  expect(third.ring?.gap).toBeGreaterThan(1.3);
  expect(third.ring?.gap).toBeLessThan(2.7);
  expect(third.ring?.width).toBeGreaterThan(1.4);
  expect(third.ring?.width).toBeLessThan(2.6);
  const thirdVertex = graph.vertex_selectors.find(
    (entry) => entry.selector.endpoint_value === "10.0.0.3",
  );
  if (!thirdVertex) throw new Error("Missing server vertex");
  await tab(page, "lists").click();
  await expect(region).toHaveCount(0);
  await expect(
    page
      .getByTestId(
        networkAnalysisVertexTestId(thirdVertex.selector.source_vertex_id),
      )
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
  for (const [endpoint, point] of positions)
    expect(
      withEdge.vertices.some((mark) => near(mark, point, 1)),
      `${endpoint} kept its position`,
    ).toBe(true);
  // The selected line is drawn raised and 2 CSS px wider than its row count
  // makes it. A line the selection leaves out is 1 CSS px wide.
  const drawn = (endpoint: string) =>
    vertexAt(withEdge, at(positions, endpoint));
  const [selectedLine, otherLine] = (
    await drawnMarks(page, [
      { from: drawn("10.0.0.3"), to: drawn("10.0.0.4") },
      { from: drawn("10.0.0.2"), to: drawn("10.0.0.3") },
    ])
  ).lines;
  expect(selectedLine?.paint).toBe("raised");
  expect(
    Math.abs(
      (selectedLine?.painted ?? 0) - (sizes.width("10.0.0.3", "10.0.0.4") + 2),
    ),
  ).toBeLessThan(0.5);
  expect(otherLine?.paint).toBe("muted");
  expect(otherLine?.painted).toBeGreaterThan(0.8);
  expect(otherLine?.painted).toBeLessThan(1.2);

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
  const [listedLine] = (
    await drawnMarks(page, [
      {
        from: vertexAt(listed, at(positions, "10.0.0.1")),
        to: vertexAt(listed, at(positions, "10.0.0.2")),
      },
    ])
  ).lines;
  expect(listedLine?.paint).toBe("raised");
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

  // A mark's hit area reaches 4 CSS px beyond its drawn edge and no further.
  // Each press is made with the first vertex selected and every other mark
  // at rest, 0.5 to 1.2 px inside that reach or outside it: a mark's place is
  // read to a quarter of a pixel.
  const end = at(positions, "10.0.0.4");
  const inner = at(positions, "10.0.0.3");
  const rest = at(positions, "10.0.0.1");
  const first = "vertex 10.0.0.1.";
  expect(await pressAndName(page, rest)).toContain(first);
  const answers = async (
    points: readonly DrawnPoint[],
    mark: string,
    answering: boolean,
  ) => {
    const asked = evenly(points, 8);
    expect(asked.length).toBeGreaterThanOrEqual(6);
    for (const point of asked) {
      const named = await pressAndName(page, point);
      const where = `${mark} at ${point.x}, ${point.y} from ${JSON.stringify({ inner, end })}`;
      expect(named, where).toContain(answering ? mark : first);
      if (answering)
        expect(await pressAndName(page, rest), where).toContain(first);
    }
  };
  // The last vertex is left out of the selection and is 6 px across. The
  // line to it is left out too and is 1 px wide.
  const line = ({ x, y }: DrawnPoint) =>
    fromSegment({ x: x + 0.5, y: y + 0.5 }, inner, end);
  const vertexEdge = 3 + hitReach;
  await answers(
    pixelsAround(end, vertexEdge - 1.2, vertexEdge - 0.5),
    "vertex 10.0.0.4.",
    true,
  );
  // Outside the vertex's reach, on the side the line and its arrowhead do not
  // come from.
  const away = Math.hypot(end.x - inner.x, end.y - inner.y);
  await answers(
    pixelsAround(end, vertexEdge + 0.5, vertexEdge + 1.2).filter(
      (point) => Math.hypot(point.x - inner.x, point.y - inner.y) > away,
    ),
    "vertex 10.0.0.4.",
    false,
  );
  const lineEdge = 0.5 + hitReach;
  const besideLine = pixelsAround(midpoint(inner, end), 0, 12);
  await answers(
    besideLine.filter(
      (point) => line(point) >= lineEdge - 1.2 && line(point) <= lineEdge - 0.5,
    ),
    "edge 10.0.0.3 → 10.0.0.4",
    true,
  );
  await answers(
    besideLine.filter(
      (point) => line(point) >= lineEdge + 0.5 && line(point) <= lineEdge + 1.2,
    ),
    "edge 10.0.0.3 → 10.0.0.4",
    false,
  );
  await pressVertex(page, at(positions, "10.0.0.1"));
  // Closing the drawer returns focus to the drawing's region.
  await page.getByTestId(networkAnalysisTestId("contributor-close")).click();
  await expect(drawer).toHaveCount(0);
  await expect(region).toBeFocused();
  expect(allAtRest(await settledMarks(page, 4))).toBe(true);
});

/**
 * Six endpoints that each send to 10.0.0.1, in 36, 25, 16, 9, 4 and 1 flow
 * rows, so every vertex has a flow count of its own and is known by its
 * size, and every line a row count of its own.
 */
const starRows = [36, 25, 16, 9, 4, 1];
const star = starRows.flatMap((rows, index) =>
  Array.from({ length: rows }, (_, minute) =>
    flow(0, minute, index + 2, 1, 443),
  ),
);

test("Network Analysis sizes a drawing's marks by their counts, points its lines, labels its vertices and mutes what a selection leaves out", async ({
  page,
}) => {
  const { graph } = await openGraph(page, "GNDRAWMARK", star);
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  const sizes = sizesOf(graph);
  const hub = "10.0.0.1";
  const leaves = starRows.map((_, index) => `10.0.0.${index + 2}`);
  expect(sizes.flows).toEqual(
    new Map<string, number>([
      [hub, 91],
      ...leaves.map((leaf, index): [string, number] => [
        leaf,
        starRows[index] ?? 0,
      ]),
    ]),
  );
  // The greatest count is the greatest size, and a quarter of a count is
  // half of the span: a mark's area follows its count.
  expect(sizes.diameter(hub)).toBe(28);
  expect(sizes.width("10.0.0.2", hub)).toBe(6);
  expect(sizes.width("10.0.0.5", hub)).toBe(3.5);
  /** Each endpoint's vertex, the greatest flow count being the largest. */
  const bySize = (marks: DrawnMarks, among: readonly string[]) => {
    const largestFirst = [...marks.vertices].sort(
      (a, b) => b.diameter - a.diameter,
    );
    return new Map(
      among.map((endpoint, index) => {
        const vertex = largestFirst[index];
        if (!vertex) throw new Error(`No vertex is drawn for ${endpoint}`);
        return [endpoint, vertex] as const;
      }),
    );
  };
  const drawn = (vertices: ReadonlyMap<string, DrawnVertex>, of: string) => {
    const vertex = vertices.get(of);
    if (!vertex) throw new Error(`No vertex is drawn for ${of}`);
    return vertex;
  };

  // At rest every vertex has the diameter its flow count gives it.
  const atRest = await settledMarks(page, 7);
  expect(allAtRest(atRest)).toBe(true);
  const resting = bySize(atRest, [hub, ...leaves]);
  for (const [endpoint, vertex] of resting)
    expect(
      Math.abs(vertex.diameter - sizes.diameter(endpoint)),
      `${endpoint} is ${vertex.diameter} across`,
    ).toBeLessThan(0.8);
  // The vertex of the greatest count shows its address before any other,
  // and vertices this far apart nearly all show theirs.
  expect(drawn(resting, hub).label).not.toBeNull();
  expect(
    atRest.vertices.filter((vertex) => vertex.label !== null).length,
  ).toBeGreaterThanOrEqual(4);

  // Every line has the width its row count gives it, and an arrowhead at
  // its second endpoint only. A label lies over the end of a line here and
  // there; the lines are too many for it to lie over every end.
  const toHub = (vertices: ReadonlyMap<string, DrawnVertex>) =>
    leaves.map((leaf) => ({
      from: drawn(vertices, leaf),
      to: drawn(vertices, hub),
    }));
  const forward = (await drawnMarks(page, toHub(resting))).lines;
  const backward = (
    await drawnMarks(
      page,
      toHub(resting).map(({ from, to }) => ({ from: to, to: from })),
    )
  ).lines;
  leaves.forEach((leaf, index) => {
    const line = forward[index];
    expect(line?.paint, leaf).toBe("resting");
    expect(line?.strength, leaf).toBeGreaterThan(0.9);
    expect(
      Math.abs((line?.painted ?? 0) - sizes.width(leaf, hub)),
      `${leaf}'s line is ${line?.painted} wide`,
    ).toBeLessThan(0.5);
  });
  const heads = forward.flatMap((line) => line.head ?? []);
  const tails = backward.flatMap((line) => line.head ?? []);
  expect(heads.length).toBeGreaterThanOrEqual(2);
  expect(tails.length).toBeGreaterThanOrEqual(2);
  for (const head of heads) expect(head).toBeGreaterThan(1.6);
  for (const tail of tails) expect(tail).toBeLessThan(1.3);

  // The mark under the pointer is drawn raised, at the size it had.
  const point = async (to: DrawnPoint) => {
    await pointAtDrawing(page, to);
    return await settledMarks(page, 7);
  };
  const least = drawn(resting, "10.0.0.7");
  const pointed = vertexAt(await point(least), least);
  expect(pointed.paint).toBe("raised");
  expect(pointed.ring).toBeNull();
  expect(pointed.label).not.toBeNull();
  expect(Math.abs(pointed.diameter - least.diameter)).toBeLessThan(0.5);
  const fourth = drawn(resting, "10.0.0.5");
  const onLine = await point(midpoint(fourth, drawn(resting, hub)));
  expect(allAtRest(onLine)).toBe(true);
  const [pointedLine] = (
    await drawnMarks(page, [
      {
        from: vertexAt(onLine, fourth),
        to: vertexAt(onLine, drawn(resting, hub)),
      },
    ])
  ).lines;
  expect(pointedLine?.paint).toBe("raised");
  expect(
    Math.abs((pointedLine?.painted ?? 0) - sizes.width("10.0.0.5", hub)),
  ).toBeLessThan(0.5);
  // Both of that line's endpoints show their addresses.
  expect(vertexAt(onLine, fourth).label).not.toBeNull();
  expect(vertexAt(onLine, drawn(resting, hub)).label).not.toBeNull();
  // Nothing stays raised once the pointer has left.
  await restPointer(page);
  await expect
    .poll(async () => {
      const marks = await drawnMarks(page, [
        { from: fourth, to: drawn(resting, hub) },
      ]);
      return allAtRest(marks) && marks.lines[0]?.paint === "resting";
    })
    .toBe(true);

  // A selected vertex keeps its size and gains its ring. Its line and the
  // vertex at that line's other end keep their color and size; every other
  // mark is muted, at the least diameter or width.
  await pressDrawing(page, drawn(resting, "10.0.0.2"));
  await expect(
    page.getByTestId(networkAnalysisTestId("contributor-drawer")),
  ).toBeVisible();
  await expect
    .poll(async () => ringed(await settledMarks(page, 7)) !== undefined)
    .toBe(true);
  const selected = await settledMarks(page, 7);
  expect(await description(page)).toContain("Selected: vertex 10.0.0.2. ");
  const raised = selected.vertices.filter((v) => v.paint === "raised");
  const joined = selected.vertices.filter((v) => v.paint === "resting");
  const muted = selected.vertices.filter((v) => v.paint === "muted");
  expect([raised.length, joined.length, muted.length]).toEqual([1, 1, 5]);
  const [chosen] = raised;
  const [center] = joined;
  if (!chosen || !center) throw new Error("No selection is drawn");
  expect(chosen.ring).not.toBeNull();
  expect(chosen.label).not.toBeNull();
  expect(Math.abs(chosen.diameter - sizes.diameter("10.0.0.2"))).toBeLessThan(
    0.8,
  );
  expect(Math.abs(center.diameter - sizes.diameter(hub))).toBeLessThan(0.8);
  for (const vertex of muted) {
    expect(vertex.diameter).toBeGreaterThan(5.4);
    expect(vertex.diameter).toBeLessThan(6.8);
  }
  const [joinedLine, ...mutedLines] = (
    await drawnMarks(page, [
      { from: chosen, to: center },
      ...muted.map((from) => ({ from, to: center })),
    ])
  ).lines;
  expect(joinedLine?.paint).toBe("resting");
  expect(
    Math.abs((joinedLine?.painted ?? 0) - sizes.width("10.0.0.2", hub)),
  ).toBeLessThan(0.5);
  expect(mutedLines).toHaveLength(5);
  for (const line of mutedLines) {
    expect(line.paint).toBe("muted");
    expect(line.painted).toBeGreaterThan(0.75);
    expect(line.painted).toBeLessThan(1.25);
  }
});

test("Network Analysis answers the pointer and a press in a crowded drawing with the vertex that is seen, then with the nearest one, and with a line only where no vertex answers", async ({
  page,
}) => {
  const { graph } = await openGraph(page, "GNDRAWHIT", star);
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  const sizes = sizesOf(graph);
  const hub = "10.0.0.1";
  const endpoints = [hub, ...starRows.map((_, at) => `10.0.0.${at + 2}`)];
  const largestFirst = (marks: DrawnMarks) =>
    [...marks.vertices].sort((a, b) => b.diameter - a.diameter);
  // Every line runs to the hub, so with the hub selected every mark is joined
  // to the selection and keeps its size, and a vertex is known by its size.
  const [largest] = largestFirst(await settledMarks(page, 7));
  if (!largest) throw new Error("No vertex is drawn");
  await pressDrawing(page, largest);
  await expect(
    page.getByTestId(networkAnalysisTestId("contributor-drawer")),
  ).toBeVisible();
  await expect
    .poll(async () => description(page))
    .toContain(`Selected: vertex ${hub}. `);
  const fitted = largestFirst(await settledMarks(page, 7));
  const middle = await drawingMiddle(page);

  let selected = hub;
  let zoom = 1;
  /** A vertex as Design §13.1 draws it under the selection and the zoom. */
  const circles = () =>
    endpoints.map((endpoint, index) => {
      const mark = fitted[index];
      if (!mark) throw new Error(`No vertex is drawn for ${endpoint}`);
      const whole =
        selected === hub || endpoint === selected || endpoint === hub;
      return {
        endpoint,
        x: middle.x + (mark.x - middle.x) / zoom,
        y: middle.y + (mark.y - middle.y) / zoom,
        radius: (whole ? sizes.diameter(endpoint) : 6) / 2,
      };
    });
  type Circle = ReturnType<typeof circles>[number];
  /**
   * What one pixel asks. Every distance from its middle that decides the
   * answer clears its bound by more than the pixel a circle's place is known
   * to.
   */
  type Question = {
    readonly point: DrawnPoint;
    readonly answer: string;
    readonly kind: "seen" | "nearest" | "over a line" | "uppermost";
    /** The vertex whose hit area also holds the point, or the line's leaf. */
    readonly other: string;
  };
  const clear = 1.1;
  const within = hitReach - clear;
  const questions = (): Question[] => {
    const drawn = circles();
    const center = drawn[0];
    if (!center) throw new Error("No hub is drawn");
    const extent = drawn.flatMap(({ x, y, radius }) => [
      { x: x - radius - hitReach, y: y - radius - hitReach },
      { x: x + radius + hitReach, y: y + radius + hitReach },
    ]);
    const least = (axis: "x" | "y") =>
      Math.floor(Math.min(...extent.map((point) => point[axis])));
    const most = (axis: "x" | "y") =>
      Math.ceil(Math.max(...extent.map((point) => point[axis])));
    const asked: Question[] = [];
    for (let x = least("x"); x <= most("x"); x += 1)
      for (let y = least("y"); y <= most("y"); y += 1) {
        const point = { x, y };
        const beyond = drawn
          .map((circle: Circle) => ({
            endpoint: circle.endpoint,
            by:
              Math.hypot(circle.x - x - 0.5, circle.y - y - 0.5) -
              circle.radius,
          }))
          .sort((a, b) => a.by - b.by);
        const [first, second, third] = beyond;
        if (!first || !second || !third) continue;
        const ask = (kind: Question["kind"], answer: string, other: string) =>
          asked.push({ point, kind, answer, other });
        if (
          first.by < -clear &&
          second.by > clear &&
          second.by < within &&
          first.endpoint !== selected
        )
          ask("seen", first.endpoint, second.endpoint);
        // The selected vertex lies over every other while none is pointed at.
        if (
          first.by < -clear &&
          second.by < -clear &&
          third.by > clear &&
          [first.endpoint, second.endpoint].includes(selected)
        )
          ask(
            "uppermost",
            selected,
            first.endpoint === selected ? second.endpoint : first.endpoint,
          );
        if (
          first.by > clear &&
          second.by < within &&
          second.by - first.by > clear &&
          first.endpoint !== selected
        )
          ask("nearest", first.endpoint, second.endpoint);
        const lined = drawn.find(
          (leaf) =>
            leaf !== center &&
            fromSegment(point, leaf, center) < sizes.width(leaf.endpoint, hub),
        );
        if (
          first.by > clear &&
          first.by < within &&
          second.by > hitReach + clear &&
          lined &&
          first.endpoint !== selected
        )
          ask("over a line", first.endpoint, lined.endpoint);
      }
    return asked;
  };

  const settled = new Set<string>();
  const counts = { seen: 0, nearest: 0, "over a line": 0, uppermost: 0 };
  const wanted = { seen: 10, nearest: 5, "over a line": 4, uppermost: 2 };
  const pair = (question: Question) =>
    `${question.kind}: ${question.answer} beside ${question.other}`;
  await region.focus();
  for (let step = 1; step <= 9; step += 1) {
    const before = await region.screenshot({ animations: "disabled" });
    await page.keyboard.press("-");
    zoom *= 1.5;
    // The drawing has changed and come to rest at the zoom.
    let shown = before;
    await expect
      .poll(async () => {
        const previous = shown;
        shown = await region.screenshot({ animations: "disabled" });
        return !shown.equals(before) && shown.equals(previous);
      })
      .toBe(true);
    // Where the hub is still clear of the others, it is where it belongs.
    const [belongs] = circles();
    const read = (await drawnMarks(page, [], 20)).vertices[0];
    if (belongs && read)
      expect(near(read, belongs, 1), JSON.stringify({ read, belongs })).toBe(
        true,
      );
    for (let asked = 0; asked < 6; asked += 1) {
      const open = questions().filter(
        (question) =>
          !settled.has(pair(question)) &&
          counts[question.kind] < wanted[question.kind],
      );
      // The other way round of a pair already asked comes first: whichever of
      // two vertices is painted later, one of the two orders has it as the
      // neighbor.
      const next =
        open.find(({ kind, answer, other }) =>
          settled.has(`${kind}: ${other} beside ${answer}`),
        ) ?? open[Math.floor(open.length / 2)];
      if (!next) break;
      const said = `${pair(next)} at zoom ${step} with ${selected} selected, ${JSON.stringify(next.point)} in ${JSON.stringify(circles())}`;
      // The marks move under a still pointer when the view zooms, and the
      // vertex it then lies on is drawn over the others.
      await restPointer(page);
      await pointAtDrawing(page, next.point);
      const center = circles().find(({ endpoint }) => endpoint === next.answer);
      if (!center) throw new Error("No circle for the answer");
      // The mark drawn as pointed at is the mark the press acts on.
      await expect
        .poll(async () => (await drawnRaisedAt(page, [center]))[0], {
          message: said,
        })
        .toBe(true);
      expect(await pressAndName(page, next.point), said).toContain(
        `Selected: vertex ${next.answer}. `,
      );
      selected = next.answer;
      settled.add(pair(next));
      counts[next.kind] += 1;
    }
  }
  const bothWays = [...settled].filter((asked) => {
    const [, answer, other] = /^seen: (\S+) beside (\S+)$/u.exec(asked) ?? [];
    return answer && settled.has(`seen: ${other} beside ${answer}`);
  });
  const tally = JSON.stringify({ counts, settled: [...settled] });
  expect(bothWays.length, tally).toBeGreaterThanOrEqual(4);
  expect(counts.nearest, tally).toBeGreaterThanOrEqual(3);
  expect(counts["over a line"], tally).toBeGreaterThanOrEqual(2);
  expect(counts.uppermost, tally).toBeGreaterThanOrEqual(1);

  // The marks move under a still pointer too. Zoomed out, no mark lies where
  // a leaf of the fitted drawing does; fitting brings the leaf there. The
  // leftmost leaf is clear of the drawer's shadow.
  const [leaf] = fitted
    .filter((_, index) => ![hub, selected].includes(endpoints[index] ?? ""))
    .sort((a, b) => a.x - b.x);
  if (!leaf) throw new Error("No leaf is drawn");
  await pointAtDrawing(page, leaf);
  expect(await drawnRaisedAt(page, [leaf])).toEqual([false]);
  await page.keyboard.press("0");
  await expect.poll(async () => drawnRaisedAt(page, [leaf])).toEqual([true]);
});

/**
 * Flows that name their client and server, in the columns of a Flow Search
 * export. A flow that names neither is of unknown direction.
 */
const flowSearch = {
  header:
    "firstActiveTime,lastActiveTime,searchSubject.ipAddress,peer.ipAddress,searchSubject.portProtocol.port,peer.portProtocol.port,searchSubject.portProtocol.protocol,connection.transferBytes,connection.transferPackets,searchSubject.orientation,peer.orientation",
  profileId: "cisco_sna_flow_search_csv_v2",
};
const searched = (
  rows: number,
  from: number,
  to: number,
  named: "client and server" | "neither" = "client and server",
) =>
  Array.from({ length: rows }, (_, minute) => {
    const time = `2026-07-10T00:${String(minute).padStart(2, "0")}:00+0000`;
    const roles = named === "neither" ? "," : "client,server";
    return `${time},${time},10.0.0.${from},10.0.0.${to},50000,443,TCP,10,1,${roles}`;
  });
/**
 * Three addresses in a chain that also reach themselves: the first in two kinds
 * of direction, the second in one flow only. Every other line has the greatest
 * width, 6 CSS px.
 */
const loopRows = 16;
const looped = [
  ...searched(loopRows, 1, 1),
  ...searched(loopRows, 1, 1, "neither"),
  ...searched(loopRows, 1, 2),
  ...searched(loopRows, 2, 1),
  ...searched(1, 2, 2),
  ...searched(loopRows, 2, 3),
  ...searched(loopRows, 3, 3),
];

/** A line as it is painted: its pixels, and the vertices it runs to. */
type PaintedLine = {
  readonly pixels: readonly DrawnPoint[];
  readonly ends: readonly DrawnVertex[];
};
const pixelKey = ({ x, y }: DrawnPoint) => `${x} ${y}`;
/** How far from a vertex an arrowhead's tip is too thin to be read, at most. */
const tipReach = 8;
/** From a pixel's middle to a circle's edge: less than zero inside it. */
const beyondEdge = (pixel: DrawnPoint, vertex: DrawnVertex) =>
  Math.hypot(pixel.x + 0.5 - vertex.x, pixel.y + 0.5 - vertex.y) -
  vertex.diameter / 2;
/**
 * Whether a point lies within `by` of where the label of one of the addresses
 * above is drawn. A label hides what lies under it.
 */
const byLabel = (
  { x, y }: DrawnPoint,
  vertices: readonly DrawnVertex[],
  by: number,
) =>
  vertices.some((vertex) => {
    if (vertex.label === null) return false;
    const along = (x - vertex.x) * (vertex.label === "right" ? 1 : -1);
    return along > 0 && along < 80 + by && Math.abs(y - vertex.y) < 10 + by;
  });

/** Waits until the drawing is still: until two pictures in a row are equal. */
async function stillPicture(page: Page) {
  let shown = "";
  await expect
    .poll(async () => {
      const previous = shown;
      shown = await drawnPicture(page);
      return shown === previous;
    })
    .toBe(true);
}

/**
 * The line that answers the pointer at a point, by what is then drawn raised.
 * The drawing answers some frames after the pointer comes to rest, so ask only
 * about a point that a line answers. `rest` is a picture taken with the
 * pointer on no mark.
 */
async function lineRaisedAt(
  page: Page,
  rest: string,
  vertices: readonly DrawnVertex[],
  point: DrawnPoint,
): Promise<PaintedLine> {
  await restPointer(page);
  await expect.poll(async () => (await drawnPicture(page)) === rest).toBe(true);
  await pointAtDrawing(page, point);
  let shown = rest;
  await expect
    .poll(
      async () => {
        const previous = shown;
        shown = await drawnPicture(page);
        return shown !== rest && shown === previous;
      },
      { message: `No line answers ${JSON.stringify(point)}` },
    )
    .toBe(true);
  const { pixels } = await drawnChange(page, rest, shown);
  const ends = vertices.filter((vertex) =>
    pixels.some((pixel) => beyondEdge(pixel, vertex) < tipReach),
  );
  return { pixels, ends };
}

/**
 * Every line of a drawing at rest. The pointer goes to a pixel that no line
 * found so far covers, until there is none left.
 */
async function paintedLines(
  page: Page,
  rest: string,
  vertices: readonly DrawnVertex[],
): Promise<PaintedLine[]> {
  const { pixels } = await drawnLinePixels(page, rest, "resting");
  const lines: PaintedLine[] = [];
  const covered = new Set<string>();
  let open = pixels.filter((pixel) =>
    vertices.every((vertex) => beyondEdge(pixel, vertex) > 2 * hitReach),
  );
  for (let step = 0; step < 60; step += 1) {
    const asked = open[Math.floor(open.length / 2)];
    if (!asked) return lines;
    const found = await lineRaisedAt(page, rest, vertices, asked);
    // Where two lines run close, the pointer can raise one found before.
    if (
      found.pixels.filter((pixel) => covered.has(pixelKey(pixel))).length <
      found.pixels.length / 2
    ) {
      lines.push(found);
      for (const { x, y } of found.pixels)
        for (const dx of [-1, 0, 1])
          for (const dy of [-1, 0, 1])
            covered.add(pixelKey({ x: x + dx, y: y + dy }));
    }
    open = open.filter(
      (pixel) => !near(pixel, asked, 3) && !covered.has(pixelKey(pixel)),
    );
  }
  throw new Error("The drawing's lines were not all found");
}

/**
 * How many pixels a loop and its vertex enclose without covering them. An
 * arrowhead's tip is too thin to read, so the vertex counts as reaching over
 * the ground where a tip ends, and a label counts as covering what it hides.
 */
function enclosedBy(
  { pixels, ends: [vertex] }: PaintedLine,
  vertices: readonly DrawnVertex[],
): number {
  if (!vertex) return 0;
  const painted = new Set(pixels.map(pixelKey));
  const extent = (axis: "x" | "y") => {
    const values = pixels.map((pixel) => pixel[axis]);
    const reach = vertex.diameter / 2 + tipReach;
    return [
      Math.floor(Math.min(...values, vertex[axis] - reach)) - 1,
      Math.ceil(Math.max(...values, vertex[axis] + reach)) + 1,
    ] as const;
  };
  const [left, right] = extent("x");
  const [top, bottom] = extent("y");
  const isOpen = (pixel: DrawnPoint) =>
    !painted.has(pixelKey(pixel)) &&
    beyondEdge(pixel, vertex) > tipReach &&
    !byLabel(pixel, vertices, 0);
  let free = 0;
  // What can be reached from the border is not enclosed.
  const reached = new Set<string>();
  const next: DrawnPoint[] = [];
  const reach = (pixel: DrawnPoint) => {
    if (reached.has(pixelKey(pixel)) || !isOpen(pixel)) return;
    reached.add(pixelKey(pixel));
    next.push(pixel);
  };
  for (let x = left; x <= right; x += 1)
    for (let y = top; y <= bottom; y += 1) {
      if (isOpen({ x, y })) free += 1;
      if (x === left || x === right || y === top || y === bottom)
        reach({ x, y });
    }
  for (let from = next.pop(); from; from = next.pop()) {
    if (from.x > left) reach({ x: from.x - 1, y: from.y });
    if (from.x < right) reach({ x: from.x + 1, y: from.y });
    if (from.y > top) reach({ x: from.x, y: from.y - 1 });
    if (from.y < bottom) reach({ x: from.x, y: from.y + 1 });
  }
  return free - reached.size;
}

/** The pixel of a line that lies farthest from a vertex: a loop's far point. */
function farthestFrom(line: PaintedLine, vertex: DrawnPoint): DrawnPoint {
  const [first, ...others] = line.pixels;
  if (!first) throw new Error("No line is painted");
  const from = (pixel: DrawnPoint) =>
    Math.hypot(pixel.x - vertex.x, pixel.y - vertex.y);
  return others.reduce((far, at) => (from(at) > from(far) ? at : far), first);
}

/** An arrowhead: its middle, and points to both sides of its whole length. */
type PaintedArrowhead = {
  readonly line: PaintedLine;
  readonly middle: DrawnPoint;
  readonly beside: readonly {
    readonly point: DrawnPoint;
    /** The point's distance to the line as it is painted. */
    readonly by: number;
    /** Its side of the head, and the third of the head's length it lies at. */
    readonly place: string;
  }[];
};
/** The arrowhead of a line of the greatest width, or null for another line. */
function arrowheadOf(line: PaintedLine): PaintedArrowhead | null {
  const painted = new Set(line.pixels.map(pixelKey));
  // Only such an arrowhead is wide enough to hold a circle 9 CSS px across.
  const body = line.pixels.filter((pixel) =>
    pixelsAround(pixel, 0, 4.5).every((at) => painted.has(pixelKey(at))),
  );
  const mean = (values: number[]) =>
    values.reduce((sum, value) => sum + value, 0) / values.length;
  const middle = {
    x: mean(body.map(({ x }) => x)),
    y: mean(body.map(({ y }) => y)),
  };
  const tipVertex = [...line.ends].sort(
    (a, b) => beyondEdge(middle, a) - beyondEdge(middle, b),
  )[0];
  if (body.length === 0 || !tipVertex) return null;
  const length = Math.hypot(tipVertex.x - middle.x, tipVertex.y - middle.y);
  const axis = {
    x: (tipVertex.x - middle.x) / length,
    y: (tipVertex.y - middle.y) / length,
  };
  const beside = pixelsAround(middle, 0, 30).flatMap((point) => {
    let least = Number.POSITIVE_INFINITY;
    let nearest: DrawnPoint | null = null;
    for (const pixel of line.pixels) {
      const far = Math.hypot(pixel.x - point.x, pixel.y - point.y);
      if (far < least) [least, nearest] = [far, pixel];
    }
    if (!nearest) return [];
    const along =
      (nearest.x - middle.x) * axis.x + (nearest.y - middle.y) * axis.y;
    const off = { x: point.x - nearest.x, y: point.y - nearest.y };
    // Beside the head, neither behind its base nor past its tip, whose last
    // pixels are too thin to read.
    const forward = (off.x * axis.x + off.y * axis.y) / least;
    if (forward < 0 || forward > 0.7 || along > 12) return [];
    const third = along < -3 ? "base" : along < 6 ? "middle" : "tip";
    const side = off.x * axis.y - off.y * axis.x > 0 ? "left" : "right";
    // A painted pixel's middle lies half a pixel inside the line's edge.
    return [{ point, by: least - 0.5, place: `${side} ${third}` }];
  });
  return { line, middle, beside };
}

test("Network Analysis draws a line from an address to itself as a whole loop inside the view, apart from the other loops of its address, and answers 4 pixels about every arrowhead", async ({
  page,
}) => {
  await openGraph(page, "GNDRAWLOOP", looped, "loop-source", flowSearch);
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  await restPointer(page);
  const marks = await settledMarks(page, 3);
  const { vertices, width, height } = marks;
  const rest = await drawnPicture(page);
  const lines = await paintedLines(page, rest, vertices);
  expect(lines).toHaveLength(7);

  // A loop runs to one vertex, and every other line of the chain to two.
  const loops = lines.filter(({ ends }) => ends.length === 1);
  expect(loops).toHaveLength(4);
  expect(lines.filter(({ ends }) => ends.length === 2)).toHaveLength(3);
  for (const loop of loops) {
    // It is closed at its vertex about bare ground, and lies inside the view.
    expect(enclosedBy(loop, vertices)).toBeGreaterThan(100);
    expect(
      loop.pixels.filter(
        ({ x, y }) => x < 3 || y < 3 || x > width - 4 || y > height - 4,
      ),
    ).toEqual([]);
  }
  const loopsAt = vertices.map((vertex) =>
    loops.filter(({ ends }) => ends[0] === vertex),
  );
  expect(loopsAt.map((own) => own.length).sort()).toEqual([1, 1, 2]);
  // Two loops at one vertex part beside it and do not meet again.
  const [one, other] = loopsAt.find((own) => own.length === 2) ?? [];
  const shared = one?.ends[0];
  if (!one || !other || !shared) throw new Error("No vertex has two loops");
  const under = new Set(other.pixels.map(pixelKey));
  expect(
    one.pixels.filter(
      (pixel) => under.has(pixelKey(pixel)) && beyondEdge(pixel, shared) > 40,
    ),
  ).toEqual([]);

  // Beside an arrowhead a line answers within its hit area and not beyond it,
  // wherever no other mark is near. This reading gives a line's edge to half a
  // pixel, so the points asked about clear the bound by a whole one.
  const heads = lines.flatMap((line) => arrowheadOf(line) ?? []);
  const asked = heads.flatMap(({ line, middle, beside }) => {
    const kind = line.ends.length === 1 ? "loop" : "line";
    const others = lines.flatMap((each) => (each === line ? [] : each.pixels));
    const clear = beside.filter(
      ({ point }) =>
        vertices.every((vertex) => beyondEdge(point, vertex) > 7) &&
        !byLabel(point, vertices, 8) &&
        others.every((pixel) => !near(pixel, point, 8)),
    );
    return [...new Set(clear.map(({ place }) => place))].flatMap((place) => {
      const between = (least: number, most: number) =>
        clear.find(
          (each) => each.place === place && each.by >= least && each.by <= most,
        )?.point;
      const inside = between(hitReach - 2, hitReach - 1);
      const outside = between(hitReach + 1, hitReach + 2);
      return inside && outside
        ? [{ said: `${kind}, ${place}`, middle, inside, outside }]
        : [];
    });
  });
  // The layout differs from run to run, and with it what lies clear.
  const places = (kind: string) =>
    asked.filter(({ said }) => said.startsWith(kind)).length;
  expect(places("loop")).toBeGreaterThanOrEqual(3);
  expect(places("line")).toBeGreaterThanOrEqual(1);
  for (const { said, middle, inside } of asked) {
    await restPointer(page);
    await expect
      .poll(async () => drawnRaisedAt(page, [middle]), { message: said })
      .toEqual([false]);
    await pointAtDrawing(page, inside);
    await expect
      .poll(async () => drawnRaisedAt(page, [middle]), {
        message: `${said} ${JSON.stringify(inside)}`,
      })
      .toEqual([true]);
  }
  for (const { said, outside } of asked)
    expect(
      await pressAndName(page, outside),
      `${said} ${JSON.stringify(outside)}`,
    ).not.toContain("Selected");

  // A loop is selected at its far point.
  const [thin, wide] = loopsAt
    .flatMap((own) => (own.length === 1 ? own : []))
    .sort((a, b) => a.pixels.length - b.pixels.length);
  if (!thin || !wide) throw new Error("Two addresses have one loop each");
  const drawer = page.getByTestId(networkAnalysisTestId("contributor-drawer"));
  const select = async (loop: PaintedLine, address: string) => {
    const [vertex] = loop.ends;
    if (!vertex) throw new Error("The loop has no vertex");
    const far = farthestFrom(loop, vertex);
    await pressDrawing(page, far);
    await expect
      .poll(async () => description(page))
      .toContain(`Selected: edge ${address} → ${address}`);
    await expect(drawer).toBeVisible();
    await restPointer(page);
    await stillPicture(page);
    const shown = await drawnMarks(page);
    // Every vertex but the loop's own is muted.
    const [at] = shown.vertices.filter(({ paint }) => paint === "resting");
    if (!at) throw new Error("The loop's vertex is not drawn");
    return {
      at,
      vertices: shown.vertices,
      height: shown.height,
      off: { x: far.x - vertex.x, y: far.y - vertex.y },
    };
  };

  // A selected line is wider and its arrowhead with it, which takes the most
  // of a thin line: the loop still has room for it and is as whole as it was.
  // This one lies clear of the shadow that the drawer casts on the drawing.
  const middle = await select(thin, "10.0.0.2");
  const raised = await drawnLinePixels(
    page,
    await drawnPicture(page),
    "raised",
  );
  // The labels' text has the color of a selected line.
  const reach = Math.hypot(middle.off.x, middle.off.y) + 4;
  expect(
    enclosedBy(
      {
        pixels: raised.pixels.filter((pixel) => near(pixel, middle.at, reach)),
        ends: [middle.at],
      },
      middle.vertices,
    ),
  ).toBeGreaterThan(100);
  await page.getByTestId(networkAnalysisTestId("contributor-close")).click();
  await expect(drawer).toHaveCount(0);
  await restPointer(page);
  await expect
    .poll(async () => sameMarks(await drawnMarks(page), marks))
    .toBe(true);

  // A selected loop is in view for as long as its far point is, whether its
  // vertex still is or not. The view is dragged at the region's left edge,
  // where no mark lies. The last step is one pixel, so that the view stops
  // where the pointer does.
  const { at, height: tall, off } = await select(wide, "10.0.0.3");
  const outsideView = drawer.getByText("Selected object is outside the view.");
  const drag = async (by: number) => {
    const from = by > 0 ? 20 : tall - 20;
    await pointAtDrawing(page, { x: 6, y: from });
    await page.mouse.down();
    await pointAtDrawing(page, { x: 6, y: from + by / 2 });
    await pointAtDrawing(page, { x: 6, y: from + by - Math.sign(by) });
    await pointAtDrawing(page, { x: 6, y: from + by });
    await page.mouse.up();
    await restPointer(page);
    await stillPicture(page);
  };
  await expect(outsideView).toHaveCount(0);
  const half = Math.abs(off.y) / 2;
  expect(half).toBeGreaterThan(20);
  await drag(off.y < 0 ? tall - at.y + half : -at.y - half);
  await expect(outsideView).toHaveCount(0);
  await drag(-Math.sign(off.y) * (half + 20));
  await expect(outsideView).toBeVisible();
});

/**
 * A cut across a line along a row or a column of pixels: where the line's
 * middle and its drawn edge lie on it, in CSS px, to a fraction of a pixel.
 */
type LineCut = {
  readonly runs: "across" | "down";
  /** The column of a cut that runs down, or the row of one that runs across. */
  readonly at: number;
  readonly middle: number;
  /** From the middle to where the line's hit area ends, along the cut. */
  readonly reach: number;
  /** How far the line leans from the cut's normal: 1 at 45 degrees. */
  readonly lean: number;
  /** Whether a pixel lies on the stretch of the line about the cut. */
  readonly holds: (pixel: DrawnPoint) => boolean;
};
/** The pixel of a cut. */
const onCut = (cut: LineCut, along: number): DrawnPoint =>
  cut.runs === "down" ? { x: cut.at, y: along } : { x: along, y: cut.at };
/** The cuts across a line wherever its edges run straight for some pixels. */
function cutsAcross(
  cover: Awaited<ReturnType<typeof drawnCover>>,
  runs: LineCut["runs"],
): LineCut[] {
  // The pixels of each column or row, and the unbroken runs of them.
  const lanes = new Map<number, { along: number; part: number }[]>();
  for (const { x, y, part } of cover) {
    const [at, along] = runs === "down" ? [x, y] : [y, x];
    lanes.set(at, [...(lanes.get(at) ?? []), { along, part }]);
  }
  const spans = new Map<number, { middle: number; size: number }[]>();
  for (const [at, lane] of lanes) {
    const own: { middle: number; size: number }[] = [];
    lane.sort((a, b) => a.along - b.along);
    for (let from = 0; from < lane.length; ) {
      let to = from + 1;
      while (lane[to]?.along === (lane[to - 1]?.along ?? 0) + 1) to += 1;
      const span = lane.slice(from, to);
      const size = span.reduce((sum, { part }) => sum + part, 0);
      const middle =
        span.reduce((sum, { along, part }) => sum + (along + 0.5) * part, 0) /
        size;
      own.push({ middle, size });
      from = to;
    }
    spans.set(at, own);
  }
  return [...spans].flatMap(([at, own]) =>
    own.flatMap(({ middle, size }) => {
      const beside = [at - 4, at + 4].map((lane) =>
        spans
          .get(lane)
          ?.find(
            (span) =>
              Math.abs(span.middle - middle) < 5 &&
              Math.abs(span.size - size) < 0.4,
          ),
      );
      const [before, after] = beside;
      if (!before || !after) return [];
      if (Math.abs(before.middle + after.middle - 2 * middle) > 1) return [];
      const lean = (after.middle - before.middle) / 8;
      return [
        {
          runs,
          at,
          middle,
          reach: size / 2 + hitReach * Math.hypot(1, lean),
          lean: Math.abs(lean),
          holds: ({ x, y }) => {
            const [lane, along] = runs === "down" ? [x, y] : [y, x];
            return (
              Math.abs(along + 0.5 - middle - lean * (lane - at)) <=
              size / 2 + 1
            );
          },
        },
      ];
    }),
  );
}

/**
 * Moves the drawing by less than a pixel, to where its canvas begins at these
 * fractions of one. The rows above the drawing can leave it at any.
 */
async function beginCanvasAt(page: Page, x: number, y: number) {
  const begins = await graphDrawingRegion(page).evaluate(
    (region, wanted) => {
      const canvas = region.querySelector("canvas");
      if (!canvas) throw new Error("The drawing has no canvas");
      const begin = () => {
        const { left, top } = canvas.getBoundingClientRect();
        return [left - Math.floor(left), top - Math.floor(top)] as const;
      };
      const [left, top] = begin();
      const moved = (now: string, by: number) =>
        `${(Number.parseFloat(now) || 0) - ((by + 1) % 1)}px`;
      region.style.left = moved(region.style.left, left - wanted.x);
      region.style.top = moved(region.style.top, top - wanted.y);
      return begin();
    },
    { x, y },
  );
  // The browser keeps a length to a sixty-fourth of a pixel.
  const off = [begins[0] - x, begins[1] - y].map((by) =>
    Math.abs(by - Math.round(by)),
  );
  expect(Math.max(...off), JSON.stringify(begins)).toBeLessThan(0.04);
}

test("Network Analysis answers the pointer 4 pixels from both edges of a straight, a curved and a looped line, wherever between two pixels the drawing begins", async ({
  page,
}) => {
  await openGraph(page, "GNDRAWSIDE", looped, "side-source", flowSearch);
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  // A capture holds the region whole only inside the window, and the region
  // reaches the window's edge: it gets room for the moves below.
  await region.evaluate((element) => {
    element.style.margin = "4px";
  });
  await restPointer(page);
  const { vertices } = await settledMarks(page, 3);
  const rest = await drawnPicture(page);
  const lines = await paintedLines(page, rest, vertices);
  // The thin loop covers no pixel whole, so its edges cannot be placed.
  const wide = lines.filter(({ pixels }) =>
    pixels.some((pixel) => {
      const own = new Set(pixels.map(pixelKey));
      return pixelsAround({ x: pixel.x + 0.5, y: pixel.y + 0.5 }, 0, 2).every(
        (at) => own.has(pixelKey(at)),
      );
    }),
  );
  const kindOf = (line: PaintedLine) => {
    if (line.ends.length === 1) return "loop";
    const between = lines.filter(
      ({ ends }) =>
        ends.length === 2 && ends.every((end) => line.ends.includes(end)),
    );
    return between.length === 1 ? "straight" : "curved";
  };

  // A picture gives an edge to less than this much of a pixel.
  const sure = 0.25;
  /** What a cut asks: the line's middle is raised when the line answers. */
  type Asked = {
    readonly said: string;
    readonly middle: DrawnPoint;
    readonly inside: DrawnPoint;
    readonly outside: DrawnPoint;
  };
  // The layout differs from run to run, and with it where a cut lies clear.
  const found = new Map<string, Asked[][]>();
  for (const line of wide) {
    const kind = kindOf(line);
    const shown = line.pixels[Math.floor(line.pixels.length / 2)];
    if (!shown) throw new Error("No line is painted");
    await lineRaisedAt(page, rest, vertices, shown);
    const cover = await drawnCover(page, rest, await drawnPicture(page));
    const others = lines.flatMap((each) => (each === line ? [] : each.pixels));
    const clear = (point: DrawnPoint) =>
      vertices.every((vertex) => beyondEdge(point, vertex) > 7) &&
      !byLabel(point, vertices, 8) &&
      others.every((pixel) => !near(pixel, point, 13));
    for (const runs of ["down", "across"] as const)
      for (const cut of cutsAcross(cover, runs)) {
        // A loop bends, so it is cut only where its edges run along the cut's
        // normal.
        if (cut.lean > (kind === "loop" ? 0.35 : 1.05)) continue;
        const sides = [-1, 1].map((side) => {
          // The pixels next to the bound whose middles clear it.
          const bound = cut.middle + side * cut.reach;
          const pixel = (by: number) =>
            side < 0
              ? Math.ceil(bound + by - 0.5)
              : Math.floor(bound - by - 0.5);
          return {
            said: `${kind}, ${side} of ${JSON.stringify(cut)}`,
            middle: onCut(cut, Math.floor(cut.middle)),
            inside: onCut(cut, pixel(sure)),
            outside: onCut(cut, pixel(-sure) + side),
          };
        });
        // A loop's other side and a line's arrowhead answer for the line too.
        const beyond = cover.filter((pixel) => !cut.holds(pixel));
        if (
          sides.every(
            ({ inside, outside }) =>
              clear(inside) &&
              clear(outside) &&
              beyond.every((pixel) => !near(pixel, outside, hitReach + 2)),
          )
        )
          found.set(`${kind} ${runs}`, [
            ...(found.get(`${kind} ${runs}`) ?? []),
            sides,
          ]);
      }
  }
  // Every kind of line is asked, and each axis: a pointer taken to be beside
  // where it is shows on a cut that runs along the error.
  const kinds = [...found.keys()];
  for (const part of ["straight", "curved", "loop", "down", "across"])
    expect(
      kinds.filter((kind) => kind.includes(part)),
      `${part} in ${JSON.stringify(kinds)}`,
    ).not.toEqual([]);
  const asked = [...found.values()].flatMap((cuts) => evenly(cuts, 2).flat());

  // On a pixel, between two, and where a picture's first pixel is a matter of
  // rounding.
  for (const [x, y] of [
    [0, 0],
    [0.3, 0.7],
    [0.5, 0.5],
  ] as const) {
    await restPointer(page);
    await beginCanvasAt(page, x, y);
    // The picture is the same one, some whole pixels further in the capture.
    const moved = (await settledMarks(page, 3)).vertices[0];
    const before = vertices[0];
    if (!moved || !before) throw new Error("No vertex is drawn");
    const by = {
      x: Math.round(moved.x - before.x),
      y: Math.round(moved.y - before.y),
    };
    const here = (point: DrawnPoint) => ({
      x: point.x + by.x,
      y: point.y + by.y,
    });
    for (const { said, middle, inside, outside } of asked)
      for (const [point, answers] of [
        [inside, true],
        [outside, false],
      ] as const) {
        await pointAtDrawing(page, here(point));
        await expect
          .poll(async () => drawnRaisedAt(page, [here(middle)]), {
            message: `${said}, canvas at ${x}, ${y}: ${answers ? "inside" : "outside"} at ${JSON.stringify(point)}`,
          })
          .toEqual([answers]);
      }
  }
});

/**
 * A hub and 24 leaves that each send it one flow row. The leaves have equal
 * counts and addresses of one length, and lie all about the hub.
 */
const wheelLeaves = 24;
const wheel = Array.from({ length: wheelLeaves }, (_, index) =>
  flowBetween(0, index, `10.0.1.${index + 101}`, "10.0.0.1", 443),
);

test("Network Analysis lays a label to the left of its vertex where the region cuts it on the right, keeps it off the selected vertex's ring, and names both ends of a pointed-at line", async ({
  page,
}) => {
  await openGraph(page, "GNDRAWLABEL", wheel);
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  const count = wheelLeaves + 1;
  /** The width of the widest and the narrowest leaf's address, as drawn. */
  const [narrowest, widest] = await page.evaluate(
    ({ font, texts }) => {
      const context = document.createElement("canvas").getContext("2d");
      if (!context) throw new Error("No 2D context to measure text");
      context.font = font;
      const widths = texts.map((text) => context.measureText(text).width);
      return [Math.min(...widths), Math.max(...widths)] as const;
    },
    {
      font: `${cartularyDesignTokenVars["--ct-typography-metadata-fontWeight"]} ${cartularyDesignTokenVars["--ct-typography-metadata-fontSize"]} ${cartularyDesignTokenVars["--ct-typography-metadata-fontFamily"]}`,
      texts: wheel.map((row) => row.split(",")[2] ?? ""),
    },
  );
  // A label's text begins 6 CSS px past its vertex's edge; its backdrop
  // reaches 2 further than the text and is 16 tall.
  const reach = (leaf: DrawnVertex, width: number) =>
    leaf.diameter / 2 + 6 + width + 2;
  /**
   * The side Design §13.1 gives a leaf's label in the region, or null where
   * the picture does not decide it. The drawing lies inside the region's
   * border of 2 CSS px, and a capture holds whole pixels, up to one more than
   * the region has: a label is whole from 4 px inside the capture's edge and
   * cut from 1 px inside it.
   */
  const side = (leaf: DrawnVertex, { width, height }: DrawnMarks) => {
    const whole = 4;
    const cut = 1;
    if (width - leaf.x - reach(leaf, widest) >= whole) return "right";
    if (width - leaf.x - reach(leaf, narrowest) > cut) return null;
    const rooms = [
      leaf.x - reach(leaf, widest),
      leaf.y - 8,
      height - leaf.y - 8,
    ];
    if (rooms.every((room) => room >= whole)) return "left";
    return rooms.some((room) => room <= cut) ? "right" : null;
  };
  const hubOf = (marks: DrawnMarks) => {
    const [hub] = [...marks.vertices].sort((a, b) => b.diameter - a.diameter);
    if (!hub) throw new Error("No hub is drawn");
    return hub;
  };
  const leavesOf = (marks: DrawnMarks) =>
    marks.vertices.filter((vertex) => vertex !== hubOf(marks));
  /** Whether the text on a leaf's left is the label of a vertex further on. */
  const neighborsText = (leaf: DrawnVertex, { vertices }: DrawnMarks) =>
    leaf.label === "left" &&
    vertices.some((other) => {
      const between = leaf.x - leaf.diameter / 2 - other.x - other.diameter / 2;
      return (
        other.label === "right" &&
        Math.abs(other.y - leaf.y) < 10 &&
        between > 0 &&
        between < widest + 2 * 14
      );
    });
  /**
   * The rightmost leaf's side in a drawing at rest, where every label that
   * shows lies on the side it should.
   */
  const outermost = async () => {
    const marks = await settledMarks(page, count);
    for (const leaf of leavesOf(marks)) {
      const wanted = side(leaf, marks);
      if (leaf.label === null || wanted === null) continue;
      if (wanted === "right" && neighborsText(leaf, marks)) continue;
      expect(leaf.label, JSON.stringify({ leaf, wanted })).toBe(wanted);
    }
    const leaf = leavesOf(marks).at(-1);
    if (!leaf) throw new Error("No leaf is drawn");
    return { marks, leaf, wanted: side(leaf, marks) };
  };

  /**
   * Drags the view until a leaf that lies at `from` lies at `to`. The view
   * glides on after a drag by up to three times the drag's last step, so the
   * last step is one pixel, to the left.
   */
  const dragLeaf = async (from: DrawnPoint, to: DrawnPoint) => {
    // Beside the leaf, clear of its hit area.
    const beside = ({ x, y }: DrawnPoint) => ({ x: x + 20, y: y + 20 });
    await pointAtDrawing(page, beside(from));
    await page.mouse.down();
    await pointAtDrawing(page, beside(midpoint(from, to)));
    await pointAtDrawing(page, beside({ x: to.x + 1, y: to.y }));
    await pointAtDrawing(page, beside(to));
    await page.mouse.up();
  };

  // In a region taller than it is wide the fitted drawing reaches from side
  // to side, so the rightmost leaf's label has no room on its right.
  const narrow = { width: 768, height: 1300 };
  await viewportSettlesAt(page, narrow);
  await region.focus();
  await page.keyboard.press("0");
  const fitted = await outermost();
  expect(fitted.marks.height).toBeGreaterThan(fitted.marks.width);
  expect(fitted.wanted).toBe("left");
  expect(fitted.leaf.label).toBe("left");
  // Zoomed out it has room, and a move of the view takes that away.
  await page.keyboard.press("-");
  await expect.poll(async () => (await outermost()).leaf.label).toBe("right");
  const inner = await outermost();
  await dragLeaf(inner.leaf, { x: inner.marks.width - 40, y: inner.leaf.y });
  await expect.poll(async () => (await outermost()).leaf.label).toBe("left");
  // So does a change of the region's size.
  await viewportSettlesAt(page, { ...narrow, width: 1280 });
  await expect.poll(async () => (await outermost()).leaf.label).toBe("right");
  await viewportSettlesAt(page, narrow);
  await expect.poll(async () => (await outermost()).leaf.label).toBe("left");
  // At the region's upper edge neither side holds the label whole, so it lies
  // on the right. The leaf's shape is still whole there: the drawing begins
  // inside the region's border, 2 CSS px down.
  const { leaf: held } = await outermost();
  const edge = { x: held.x, y: 8.5 };
  await dragLeaf(held, edge);
  const atEdge = async () =>
    (await drawnMarks(page, [], undefined, { ...edge, reach: 6 })).vertices[0];
  await expect.poll(async () => (await atEdge())?.label).toBe("right");
  expect((await atEdge())?.y).toBeLessThan(9.7);

  // Zoomed out, the leaves above and below the hub have no room for a label
  // each. The pointer on such a leaf's line, where no other line is near,
  // shows the addresses of that line's two ends.
  await restPointer(page);
  await viewportSettlesAt(page, drawingSize);
  await region.focus();
  await page.keyboard.press("0");
  let shown = (await outermost()).marks;
  const unnamed = () => {
    const hub = hubOf(shown);
    const leaves = leavesOf(shown);
    for (const leaf of leaves) {
      const point = {
        x: hub.x + 0.65 * (leaf.x - hub.x),
        y: hub.y + 0.65 * (leaf.y - hub.y),
      };
      const others = leaves.filter((other) => other !== leaf);
      if (
        leaf.label === null &&
        others.every((other) => fromSegment(point, other, hub) > 12) &&
        [...others, hub].every(
          (vertex) => !near(vertex, point, vertex.diameter / 2 + 8),
        )
      )
        return { leaf, hub, point };
    }
    return null;
  };
  for (let step = 0; step < 3 && unnamed() === null; step += 1) {
    await page.keyboard.press("-");
    await expect
      .poll(async () => {
        const before = shown;
        shown = (await outermost()).marks;
        return !sameMarks(before, shown);
      })
      .toBe(true);
  }
  const chosen = unnamed();
  if (!chosen) throw new Error("No leaf without a label has a line alone");
  const labels = async (of: DrawnPoint) =>
    vertexAt(await drawnMarks(page), of).label;
  await pointAtDrawing(page, chosen.point);
  await expect.poll(async () => labels(chosen.leaf)).toBe("right");
  expect(await labels(chosen.hub)).toBe("right");
  await restPointer(page);
  await expect.poll(async () => labels(chosen.leaf)).toBeNull();

  // With the hub selected, a label that would cover a part of its ring is not
  // drawn, not even that of the vertex under the pointer.
  await page.keyboard.press("0");
  await pressDrawing(page, hubOf((await outermost()).marks));
  await expect(
    page.getByTestId(networkAnalysisTestId("contributor-drawer")),
  ).toBeVisible();
  await expect
    .poll(async () => ringed(await settledMarks(page, count)) !== undefined)
    .toBe(true);
  const whole = await settledMarks(page, count);
  const middle = await drawingMiddle(page);
  /** The marks as they lie once zoomed out by a factor. */
  const zoomed = (by: number) => {
    const place = (mark: DrawnVertex) => ({
      ...mark,
      x: middle.x + (mark.x - middle.x) / by,
      y: middle.y + (mark.y - middle.y) / by,
    });
    return { hub: place(hubOf(whole)), leaves: leavesOf(whole).map(place) };
  };
  /**
   * A leaf whose label would run into the hub's ring, far enough from it for
   * the text before the ring to be read.
   */
  const facing = (by: number) => {
    const { hub, leaves } = zoomed(by);
    const ring = hub.diameter / 2 + 4;
    return leaves.find((leaf) => {
      const begins = leaf.x + leaf.diameter / 2 + 6;
      const ends = begins + narrowest;
      const across = Math.max(begins - hub.x, 0, hub.x - ends);
      const down = Math.max(Math.abs(leaf.y - hub.y) - 8, 0);
      return (
        hub.x - ring - begins > 28 &&
        Math.hypot(across, down) < ring - 2 &&
        leaves.every(
          (other) => other === leaf || !near(other, leaf, leaf.diameter + 2),
        )
      );
    });
  };
  await region.focus();
  let zoom = 1;
  for (let step = 0; step < 6 && !facing(zoom); step += 1) {
    await page.keyboard.press("-");
    zoom *= 1.5;
  }
  const leaf = facing(zoom);
  if (!leaf) throw new Error("No leaf's label would meet the hub's ring");
  const read = async () =>
    (await drawnMarks(page, [], undefined, { ...leaf, reach: 4 })).vertices[0];
  await pointAtDrawing(page, leaf);
  await expect.poll(async () => (await read())?.paint).toBe("raised");
  // The labels are chosen after the frame that raises the vertex.
  await page.evaluate(
    () =>
      new Promise((done) =>
        requestAnimationFrame(() => requestAnimationFrame(done)),
      ),
  );
  // Its label would lie on the right; another's may end on its left.
  expect((await read())?.label).not.toBe("right");
  // Selected itself, the leaf shows its label there: the hub has no ring.
  await pressDrawing(page, leaf);
  await expect.poll(async () => (await read())?.label).toBe("right");
});

/**
 * Two endpoints that each take one flow row from 500 others of their own,
 * and fifty rows from the first to the second: 1,001 lines, one more than a
 * drawing shows at full strength. The line between the two has the greatest
 * row count, and the two have the greatest flow count.
 */
const twoHubs = [
  ...Array.from({ length: 50 }, (_, minute) => flow(0, minute, 1, 2, 443)),
  ...[1, 2].flatMap((hub) =>
    Array.from({ length: 500 }, (_, index) =>
      flowBetween(
        1,
        index % 59,
        `10.${hub}.${Math.floor(index / 250)}.${(index % 250) + 1}`,
        `10.0.0.${hub}`,
        443,
      ),
    ),
  ),
];

test("Network Analysis draws the lines of a drawing of more than 1,000 lines faint and thin, and whole where one is pointed at, selected or joined to the selection", async ({
  page,
}) => {
  const { graph } = await openGraph(page, "GNDRAWFAINT", twoHubs);
  expect(graph.graph_projection_result.vertices).toHaveLength(1002);
  expect(graph.graph_projection_result.edges).toHaveLength(1001);
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  // Such a drawing's vertices run from 3 to 22 CSS px across. The two of
  // the greatest count are the shapes at least half of that across: the
  // others are under 4 CSS px, and a piece of the selected line that shows
  // between two labels is 5.
  const busiest = 11;
  const hubs = async () => {
    const marks = await settledMarks(page, 2, busiest);
    const [first, second] = marks.vertices;
    if (!first || !second) throw new Error("The two vertices are not drawn");
    return { first, second };
  };
  const between = async () => {
    const { first, second } = await hubs();
    const [line] = (await drawnMarks(page, [{ from: first, to: second }]))
      .lines;
    if (!line) throw new Error("No line was read");
    return { first, second, line };
  };
  // Its lines run from 1 to 3 CSS px wide at a quarter of their strength.
  // The line of the greatest row count is 3 CSS px wide.
  const width = (line: { painted: number; strength: number }) =>
    line.painted / line.strength;
  const atRest = await between();
  for (const hub of [atRest.first, atRest.second]) {
    expect(hub.paint).toBe("resting");
    expect(Math.abs(hub.diameter - 22)).toBeLessThan(0.8);
  }
  expect(atRest.line.paint).toBe("resting");
  expect(atRest.line.strength).toBeGreaterThan(0.2);
  expect(atRest.line.strength).toBeLessThan(0.3);
  expect(Math.abs(width(atRest.line) - 3)).toBeLessThan(0.5);

  // A label hides no vertex as busy as its own. The leftmost vertex has
  // others of its own count to its right, where its label would lie, so no
  // text shows there at rest. The pointer on it is within reach of its
  // closest neighbors too, and the vertex whose circle holds it answers: it
  // is drawn raised, at its own size, with its label.
  const smallest = 3;
  const leastDiameter = 3 + 19 * Math.sqrt(1 / 550);
  const [outer] = (await drawnMarks(page, [], smallest)).vertices.filter(
    (vertex) => vertex.paint === "resting",
  );
  if (!outer) throw new Error("No vertex is drawn");
  expect(Math.abs(outer.diameter - leastDiameter)).toBeLessThan(0.6);
  // A center is read to a quarter of a pixel, and a neighbor's is no nearer
  // than the two circles' width.
  const pointedAt = async () =>
    (
      await drawnMarks(page, [], smallest, { ...outer, reach: 4 })
    ).vertices.find((vertex) => near(vertex, outer, 1));
  expect((await pointedAt())?.label).toBeNull();
  await pointAtDrawing(page, outer);
  await expect.poll(async () => (await pointedAt())?.paint).toBe("raised");
  await expect.poll(async () => (await pointedAt())?.label).toMatch(/./u);
  expect(
    Math.abs(((await pointedAt())?.diameter ?? 0) - leastDiameter),
  ).toBeLessThan(0.6);
  await restPointer(page);
  await expect
    .poll(async () => {
      const vertex = await pointedAt();
      return vertex?.paint === "resting" && vertex.label === null;
    })
    .toBe(true);

  // Pointed at, the line is drawn raised at its whole strength and its own
  // width.
  const middle = midpoint(atRest.first, atRest.second);
  await pointAtDrawing(page, middle);
  await expect.poll(async () => (await between()).line.paint).toBe("raised");
  const pointed = await between();
  expect(pointed.line.strength).toBeGreaterThan(0.9);
  expect(Math.abs(width(pointed.line) - 3)).toBeLessThan(0.5);
  expect(pointed.first.label).not.toBeNull();
  expect(pointed.second.label).not.toBeNull();
  await restPointer(page);
  await expect
    .poll(async () => (await between()).line.strength)
    .toBeLessThan(0.3);

  // Joined to a selected vertex, it keeps its color and width at its whole
  // strength, and the vertex at its other end keeps its color and size.
  await pressDrawing(page, atRest.first);
  const drawer = page.getByTestId(networkAnalysisTestId("contributor-drawer"));
  await expect(drawer).toBeVisible();
  await expect
    .poll(
      async () => ringed(await settledMarks(page, 2, busiest)) !== undefined,
    )
    .toBe(true);
  const joined = await between();
  const [chosen, other] =
    joined.first.ring === null
      ? [joined.second, joined.first]
      : [joined.first, joined.second];
  expect(chosen.paint).toBe("raised");
  expect(Math.abs(chosen.diameter - 22)).toBeLessThan(0.8);
  expect(other.paint).toBe("resting");
  expect(other.ring).toBeNull();
  expect(Math.abs(other.diameter - 22)).toBeLessThan(0.8);
  expect(joined.line.paint).toBe("resting");
  expect(joined.line.strength).toBeGreaterThan(0.9);
  expect(Math.abs(width(joined.line) - 3)).toBeLessThan(0.5);

  // Selected, it is drawn raised, 2 CSS px wider, at its whole strength.
  await pressDrawing(page, midpoint(joined.first, joined.second));
  await expect.poll(async () => description(page)).toContain("Selected: edge ");
  await expect.poll(async () => (await between()).line.paint).toBe("raised");
  const selected = await between();
  expect(selected.line.strength).toBeGreaterThan(0.9);
  expect(Math.abs(width(selected.line) - 5)).toBeLessThan(0.5);
  expect(selected.first.paint).toBe("resting");
  expect(selected.second.paint).toBe("resting");

  // With no selection it is faint again.
  await page.getByTestId(networkAnalysisTestId("contributor-close")).click();
  await expect(drawer).toHaveCount(0);
  await restPointer(page);
  await expect
    .poll(async () => (await between()).line.strength)
    .toBeLessThan(0.3);
  expect((await between()).line.paint).toBe("resting");
});

test("Network Analysis keeps a drawing's positions across buckets, the Saved switch and a second layout", async ({
  page,
}) => {
  const workers: string[] = [];
  page.on("worker", (worker) => workers.push(new URL(worker.url()).pathname));
  const layouts = () =>
    workers.filter((path) => layoutWorker.test(path)).length;
  // 10.0.0.2 and 10.0.0.3 exchange flows in three of the four hours;
  // 10.0.0.1 is seen only in the first and 10.0.0.4 only in the third.
  await openGraph(page, "GNDRAWTIME", [
    flow(0, 0, 1, 2, 443),
    flow(0, 2, 2, 3, 443),
    flow(2, 0, 2, 3, 443),
    flow(2, 2, 3, 4, 443),
    flow(3, 0, 2, 3, 443),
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
  await openGraphQueryControls(page);
  await page.getByLabel("Time buckets", { exact: true }).check();
  await page.getByLabel("Flow starts at or after").fill("2026-07-10T00:00:00Z");
  await page.getByLabel("Flow starts before").fill("2026-07-10T04:00:00Z");
  const response = page.waitForResponse((r) => graphRoute.test(r.url()));
  await page.getByTestId(networkAnalysisTestId("accepted-query-apply")).click();
  expect((await response).status()).toBe(200);
  await expect(page.getByText("Bucket 1 of 4", { exact: true })).toBeVisible();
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
  await expect(page.getByText("Bucket 3 of 4", { exact: true })).toBeVisible();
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
  await expect(page.getByText("Bucket 3 of 4", { exact: true })).toBeVisible();
  await expect(region).toBeVisible();
  // The selection came back with the result, so the drawer is open.
  const returned = await endpointPositions(page, 3, "open");
  for (const [endpoint, point] of thirdBucket)
    expect(
      near(at(returned, endpoint), point, 1),
      `${endpoint} kept its position across the Saved switch`,
    ).toBe(true);
  expect(layouts()).toBe(3);

  // The next bucket draws 10.0.0.3 again on the same canvas, with nothing
  // selected: a mark keeps nothing of the selection it had in another
  // bucket.
  await pressVertex(page, at(returned, "10.0.0.3"));
  await next.click();
  await expect(page.getByText("Bucket 4 of 4", { exact: true })).toBeVisible();
  await expect(
    page.getByTestId(networkAnalysisTestId("contributor-drawer")),
  ).toHaveCount(0);
  expect(allAtRest(await settledMarks(page, 2))).toBe(true);
  expect(layouts()).toBe(3);
  // Nothing of the drawing is kept in browser storage.
  expect(await stored()).toBe(storedBefore);
});

test("Network Analysis draws a saved graph's result, selects from its drawing and its lists alike, and keeps it across the Explore switch", async ({
  page,
}) => {
  const workers: string[] = [];
  page.on("worker", (worker) => workers.push(new URL(worker.url()).pathname));
  const layouts = () =>
    workers.filter((path) => layoutWorker.test(path)).length;
  await openGraph(page, "GNDRAWSAVED", chain);
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  await settledMarks(page, 4);
  expect(layouts()).toBe(1);

  // Saving the graph builds a result, which the saved result viewer shows.
  await page.getByTestId(networkAnalysisTestId("graph-surface-saved")).click();
  await expect(region).toHaveCount(0);
  const panel = page.getByTestId(networkAnalysisTestId("saved-graphs"));
  await panel.getByTestId(networkAnalysisTestId("saved-graph-create")).click();
  await page
    .getByTestId(networkAnalysisTestId("saved-graph-name"))
    .fill("Drawn saved graph");
  const built = page.waitForResponse(
    (response) =>
      response.request().method() === "GET" &&
      savedResultRoute.test(response.url()) &&
      response.status() === 200,
  );
  await page.getByRole("button", { name: "Save graph" }).click();
  const decoded = networkFlowDecoders.graphViewResult.decode(
    (await (await built).json()).data,
  );
  if (!decoded.ok) throw new Error("Invalid real saved graph result");
  const saved = decoded.value.result;
  expect(saved.graph_projection_result.vertices).toHaveLength(4);
  expect(saved.graph_projection_result.edges).toHaveLength(4);

  // The viewer has the same two tabs and shows the drawing first, below the
  // saved graph's own states.
  const viewer = panel.getByTestId(networkAnalysisTestId("saved-graph-result"));
  await expect(viewer).toBeVisible();
  await expect(tab(page, "drawing")).toHaveAttribute("aria-selected", "true");
  await expect(tab(page, "lists")).toBeEnabled();
  await expect(region).toBeVisible();
  const resting = await settledMarks(page, 4);
  expect(allAtRest(resting)).toBe(true);
  expect(resting.linePixels).toBeGreaterThan(0);
  expect(await description(page)).toBe(
    "4 vertices and 4 edges drawn. Lists holds the same objects.",
  );
  // The saved result is a result of its own, arranged once.
  expect(layouts()).toBe(2);
  await expect(
    panel.getByTestId(networkAnalysisTestId("saved-graph-heading")),
  ).toHaveText("Drawn saved graph");
  await expect(panel.getByText("Graph built.", { exact: true })).toBeVisible({
    timeout: 15_000,
  });
  await expect(
    panel.getByRole("button", { name: "Refresh", exact: true }),
  ).toBeVisible();
  // The lists' elements are not mounted beside the drawing.
  const vertexList = panel.getByRole("list", { name: "Saved graph vertices" });
  await expect(vertexList).toHaveCount(0);
  const stored = () =>
    page.evaluate(() =>
      JSON.stringify([{ ...localStorage }, { ...sessionStorage }]),
    );
  const storedBefore = await stored();

  const requests: Request[] = [];
  page.on("request", (request) => {
    if (savedContributorRoute.test(request.url())) requests.push(request);
  });
  const drawer = page.getByTestId(
    networkAnalysisTestId("saved-graph-contributors"),
  );

  // A press on a vertex's shape is the vertex selection of the lists: the
  // request names the object by the selector the saved result gives it.
  const [firstMark] = resting.vertices;
  if (!firstMark) throw new Error("No vertex is drawn");
  let asked = page.waitForRequest((r) => savedContributorRoute.test(r.url()));
  await pressDrawing(page, firstMark);
  const vertexRequest = await asked;
  await expect(drawer).toBeVisible();
  expect(
    saved.vertex_selectors.filter(
      (entry) =>
        JSON.stringify(entry.selector) ===
        JSON.stringify(selectorOf(vertexRequest)),
    ),
  ).toHaveLength(1);
  await expect(region).toBeFocused();

  // The viewer's drawer stands beside its result and takes room from the
  // region, so the marks keep their places for as long as it stays open.
  const positions = new Map<string, DrawnPoint>();
  for (const mark of (await settledMarks(page, 4)).vertices)
    positions.set(await pressVertex(page, mark), mark);
  expect([...positions.keys()].sort()).toEqual([
    "10.0.0.1",
    "10.0.0.2",
    "10.0.0.3",
    "10.0.0.4",
  ]);

  // The selection made in the drawing is the pressed entry of the lists.
  await pressVertex(page, at(positions, "10.0.0.3"));
  const thirdVertex = saved.vertex_selectors.find(
    (entry) => entry.selector.endpoint_value === "10.0.0.3",
  );
  if (!thirdVertex) throw new Error("Missing server vertex");
  await tab(page, "lists").click();
  await expect(region).toHaveCount(0);
  await expect(vertexList.getByRole("button")).toHaveCount(4);
  await expect(
    panel
      .getByTestId(
        networkAnalysisSavedGraphVertexTestId(thirdVertex.projected_vertex_id),
      )
      .getByRole("button"),
  ).toHaveAttribute("aria-pressed", "true");
  await expect(viewer.locator('[aria-pressed="true"]')).toHaveCount(1);

  // And a selection made in the lists shows in the drawing, at the positions
  // the saved result already had.
  const lastEdge = saved.edge_annotations.find(
    (entry) => entry.selector.destination_endpoint_value === "10.0.0.4",
  );
  if (!lastEdge) throw new Error("Missing server edge");
  asked = page.waitForRequest((r) => savedContributorRoute.test(r.url()));
  await panel
    .getByTestId(
      networkAnalysisSavedGraphEdgeTestId(lastEdge.projected_edge_id),
    )
    .getByRole("button")
    .click();
  const listRequest = await asked;
  expect(selectorOf(listRequest)).toEqual(lastEdge.selector);
  await tab(page, "drawing").click();
  await expect(region).toBeVisible();
  const withEdge = await settledMarks(page, 4);
  expect(await description(page)).toContain("Selected: edge ");
  for (const [endpoint, point] of positions)
    expect(
      withEdge.vertices.some((mark) => near(mark, point, 1)),
      `${endpoint} kept its position`,
    ).toBe(true);
  expect(layouts()).toBe(2);
  const drawn = (marks: DrawnMarks, endpoint: string) =>
    vertexAt(marks, at(positions, endpoint));
  const [selectedLine, otherLine] = (
    await drawnMarks(page, [
      { from: drawn(withEdge, "10.0.0.3"), to: drawn(withEdge, "10.0.0.4") },
      { from: drawn(withEdge, "10.0.0.2"), to: drawn(withEdge, "10.0.0.3") },
    ])
  ).lines;
  expect(selectedLine?.paint).toBe("raised");
  expect(otherLine?.paint).toBe("muted");

  // A line that stands for one edge selects that edge. The drawing's request
  // is the lists' request: the stable selector, and nothing the drawing
  // computed.
  const middleEdge = saved.edge_annotations.find(
    (entry) => entry.selector.destination_endpoint_value === "10.0.0.3",
  );
  if (!middleEdge) throw new Error("Missing server edge");
  asked = page.waitForRequest((r) => savedContributorRoute.test(r.url()));
  await pressDrawing(
    page,
    midpoint(at(positions, "10.0.0.2"), at(positions, "10.0.0.3")),
  );
  const lineRequest = await asked;
  expect(selectorOf(lineRequest)).toEqual(middleEdge.selector);
  expect(Object.keys(lineRequest.postDataJSON()).sort()).toEqual(
    Object.keys(listRequest.postDataJSON()).sort(),
  );

  // A line that stands for several edges lists them in the viewer's drawer
  // and asks for nothing.
  const issued = requests.length;
  const several = saved.edge_annotations.filter(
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
  await expect(lineList).toContainText("Line 10.0.0.1 → 10.0.0.2");
  await expect(lineList).toContainText("This line stands for 2 edges.");
  const choices = lineList.getByRole("button", { name: /^Select edge/u });
  await expect(choices).toHaveCount(2);
  expect(await description(page)).toContain("Selected: line ");
  const listed = await settledMarks(page, 4);
  const [listedLine] = (
    await drawnMarks(page, [
      { from: drawn(listed, "10.0.0.1"), to: drawn(listed, "10.0.0.2") },
    ])
  ).lines;
  expect(listedLine?.paint).toBe("raised");
  expect(requests).toHaveLength(issued);
  // Escape closes the list and returns focus to the drawing's region.
  const closeList = lineList.getByRole("button", { name: "Close" });
  await closeList.focus();
  await closeList.press("Escape");
  await expect(lineList).toHaveCount(0);
  await expect(region).toBeFocused();
  const withoutDrawer = await settledMarks(page, 4);
  expect(allAtRest(withoutDrawer)).toBe(true);

  // The closed drawer gave its room back to the region, so the marks moved.
  // A press on any vertex opens it again, and they return to the places
  // they have beside it.
  const [anyMark] = withoutDrawer.vertices;
  if (!anyMark) throw new Error("No vertex is drawn");
  await pressDrawing(page, anyMark);
  await expect(drawer).toBeVisible();
  const besideDrawer = await settledMarks(page, 4);
  for (const [endpoint, point] of positions)
    expect(
      besideDrawer.vertices.some((mark) => near(mark, point, 1)),
      `${endpoint} returned to its position beside the drawer`,
    ).toBe(true);

  // Choosing a listed edge is that edge's selection.
  await pressDrawing(
    page,
    midpoint(at(positions, "10.0.0.1"), at(positions, "10.0.0.2")),
  );
  await expect(choices).toHaveCount(2);
  asked = page.waitForRequest((r) => savedContributorRoute.test(r.url()));
  await choices.first().click();
  const chosen = selectorOf(await asked);
  expect(
    several.filter(
      (entry) => JSON.stringify(entry.selector) === JSON.stringify(chosen),
    ),
  ).toHaveLength(1);
  await expect(drawer).toHaveAccessibleName("Saved graph contributors");

  // A selection moved out of view is stated in the viewer's drawer. A
  // drawing shown again fits its marks, so its selection is in view again.
  // The view moves away from the side the vertex is on: a fixed direction
  // leaves it in view in some layouts.
  const chosenVertex = at(positions, "10.0.0.1");
  const away =
    chosenVertex.x < besideDrawer.width / 2 ? "ArrowRight" : "ArrowLeft";
  await pressVertex(page, chosenVertex);
  const outside = drawer.getByText("Selected object is outside the view.");
  await expect(outside).toHaveCount(0);
  await region.focus();
  for (let press = 0; press < 3; press += 1) await page.keyboard.press("+");
  for (let press = 0; press < 12; press += 1) await page.keyboard.press(away);
  await expect(outside).toBeVisible();
  await expect(
    drawer.getByRole("button", { name: "Center selected object" }),
  ).toBeVisible();
  await tab(page, "lists").click();
  await expect(outside).toHaveCount(0);
  await tab(page, "drawing").click();
  await expect(region).toBeVisible();
  const fitted = await settledMarks(page, 4);
  expect(ringed(fitted)).toBeDefined();
  await expect(outside).toHaveCount(0);

  // Closing the drawer returns focus to the drawing's region.
  await drawer.getByRole("button", { name: "Close", exact: true }).click();
  await expect(drawer).toHaveCount(0);
  await expect(region).toBeFocused();
  const closed = await settledMarks(page, 4);
  expect(allAtRest(closed)).toBe(true);

  // The saved result's positions are kept across the Explore switch, with
  // no layout.
  await page
    .getByTestId(networkAnalysisTestId("graph-surface-explore"))
    .click();
  await expect(panel).toHaveCount(0);
  await expect(region).toBeVisible();
  await settledMarks(page, 4);
  await page.getByTestId(networkAnalysisTestId("graph-surface-saved")).click();
  await expect(viewer).toBeVisible();
  await expect(region).toBeVisible();
  // The drawer is closed, so the marks are where they were without it.
  expect(sameMarks(await settledMarks(page, 4), closed)).toBe(true);
  expect(layouts()).toBe(2);
  // Nothing of the drawing is kept in browser storage.
  expect(await stored()).toBe(storedBefore);

  // The choice of presentation is the Graph panel's one choice: made in the
  // viewer, it is the exploration panel's as well.
  await tab(page, "lists").click();
  await expect(vertexList.getByRole("button")).toHaveCount(4);
  await page
    .getByTestId(networkAnalysisTestId("graph-surface-explore"))
    .click();
  await expect(panel).toHaveCount(0);
  await expect(tab(page, "lists")).toHaveAttribute("aria-selected", "true");
  await expect(region).toHaveCount(0);
  await expect(
    page.getByRole("button", { name: /^Select vertex/u }),
  ).toHaveCount(4);
});

test("Network Analysis ends a selection in a saved graph with its time bucket, names it with its temporal context, and reveals it on the list page that holds it", async ({
  page,
}) => {
  // The first hour holds 10.0.0.1 with 500 others, which is one vertex more
  // than a list page; the second holds no flow; the third holds 10.0.0.1 with
  // one of them. The layout keeps every other endpoint clear of 10.0.0.1, and
  // not of each other, so the third hour draws two circles that never touch.
  const leaves = Array.from(
    { length: 500 },
    (_, index) =>
      `10.0.${1 + Math.floor(index / 250)}.${String(1 + (index % 250))}`,
  );
  const [firstLeaf] = leaves;
  if (!firstLeaf) throw new Error("Missing leaves");
  await openGraph(page, "GNDRAWBUCKET", [
    ...leaves.map((leaf, index) =>
      flowBetween(0, index % 58, "10.0.0.1", leaf, 443),
    ),
    flowBetween(2, 0, "10.0.0.1", firstLeaf, 443),
  ]);
  await openGraphQueryControls(page);
  await page.getByLabel("Time buckets", { exact: true }).check();
  await page.getByLabel("Flow starts at or after").fill("2026-07-10T00:00:00Z");
  await page.getByLabel("Flow starts before").fill("2026-07-10T03:00:00Z");
  const queried = page.waitForResponse((r) => graphRoute.test(r.url()));
  await page.getByTestId(networkAnalysisTestId("accepted-query-apply")).click();
  expect((await queried).status()).toBe(200);
  await expect(page.getByText("Bucket 1 of 3", { exact: true })).toBeVisible();

  await page.getByTestId(networkAnalysisTestId("graph-surface-saved")).click();
  const panel = page.getByTestId(networkAnalysisTestId("saved-graphs"));
  await panel.getByTestId(networkAnalysisTestId("saved-graph-create")).click();
  await page
    .getByTestId(networkAnalysisTestId("saved-graph-name"))
    .fill("Saved graph by hour");
  const built = page.waitForResponse(
    (response) =>
      response.request().method() === "GET" &&
      savedResultRoute.test(response.url()) &&
      response.status() === 200,
  );
  await page.getByRole("button", { name: "Save graph" }).click();
  const decoded = networkFlowDecoders.graphViewResult.decode(
    (await (await built).json()).data,
  );
  if (!decoded.ok) throw new Error("Invalid real saved graph result");
  const saved = decoded.value.result;
  if (saved.result_variant.kind !== "time_bucket_v1")
    throw new Error("The saved result has no time buckets");
  const [firstBucket] = saved.result_variant.time_buckets;
  expect(
    saved.result_variant.time_buckets.map((bucket) => [
      bucket.unique_vertex_count,
      bucket.edge_count,
    ]),
  ).toEqual([
    [501, 500],
    [0, 0],
    [2, 1],
  ]);

  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  const drawer = page.getByTestId(
    networkAnalysisTestId("saved-graph-contributors"),
  );
  const announcement = page.getByTestId(
    networkAnalysisTestId("graph-live-region"),
  );
  const offPage = drawer.getByText("Selected object is off-page.");
  const reveal = drawer.getByRole("button", { name: "Reveal selected object" });
  const next = panel.getByRole("button", { name: "Next bucket" });
  const previous = panel.getByRole("button", { name: "Previous bucket" });
  const vertexPages = panel.getByRole("navigation", {
    name: "vertices navigation",
  });
  const vertexControl = (endpoint: string) => {
    const entry = saved.vertex_selectors.find(
      (each) => each.selector.endpoint_value === endpoint,
    );
    if (!entry) throw new Error(`Missing server vertex ${endpoint}`);
    return panel
      .getByTestId(
        networkAnalysisSavedGraphVertexTestId(entry.projected_vertex_id),
      )
      .getByRole("button");
  };
  const requests: Request[] = [];
  page.on("request", (request) => {
    if (savedContributorRoute.test(request.url())) requests.push(request);
  });

  // The lists show their endpoints in order, 500 a page. The last of the first
  // page stands far below the region's edge until the list is scrolled to it.
  const lowest = [...leaves, "10.0.0.1"].sort().at(-2);
  if (!lowest) throw new Error("Missing the first page's last endpoint");
  await tab(page, "lists").click();
  await expect(vertexPages).toContainText("Page 1 of 2");
  await expect(vertexControl(lowest)).not.toBeInViewport();
  await vertexControl(lowest).click();
  await expect(drawer).toContainText(`Vertex ${lowest}`);
  await expect(drawer).toContainText(
    "Contributors across the full query range.",
  );
  await expect(drawer).toContainText("Row ");
  await expect(offPage).toHaveCount(0);

  // On the other page the selection stays, is said to be off-page, and is
  // brought back by its command, in view and with focus on its Select control.
  await vertexPages.getByRole("button", { name: "Next" }).click();
  await expect(offPage).toBeVisible();
  await expect(announcement).toContainText("Selected object is off-page.");
  await expect(drawer).toContainText(`Vertex ${lowest}`);
  await expect(vertexControl(lowest)).toHaveCount(0);
  await reveal.click();
  await expect(vertexPages).toContainText("Page 1 of 2");
  await expect(vertexControl(lowest)).toBeFocused();
  await expect(vertexControl(lowest)).toHaveAttribute("aria-pressed", "true");
  await expect(vertexControl(lowest)).toBeInViewport();
  await expect(offPage).toHaveCount(0);
  expect(requests).toHaveLength(1);

  // The drawing shows every vertex of the bucket, so the statement about the
  // lists is not made there.
  await tab(page, "drawing").click();
  await expect(region).toBeVisible();
  expect(await description(page)).toContain(`Selected: vertex ${lowest}.`);
  await expect(reveal).toHaveCount(0);
  await tab(page, "lists").click();

  // An edge of a temporal result is named with its bucket.
  const edge = saved.edge_annotations.find(
    (entry) =>
      entry.selector.kind === "time_bucket_edge" &&
      entry.selector.bucket_start_utc === firstBucket.start_utc &&
      entry.selector.destination_endpoint_value === firstLeaf,
  );
  if (!edge) throw new Error("Missing server edge");
  await panel
    .getByTestId(networkAnalysisSavedGraphEdgeTestId(edge.projected_edge_id))
    .getByRole("button")
    .click();
  await expect(drawer).toContainText(`Edge 10.0.0.1 → ${firstLeaf}`);
  await expect(drawer).toContainText(
    `Contributors in bucket [${firstBucket.start_utc}, ${firstBucket.end_utc}).`,
  );

  // Another bucket ends the selection and its drawer, starts the lists on
  // their first page, and leaves focus on the command.
  await vertexPages.getByRole("button", { name: "Next" }).click();
  await expect(vertexPages).toContainText("Page 2 of 2");
  await next.click();
  await expect(drawer).toHaveCount(0);
  await expect(announcement).toHaveText("Bucket 2 of 3. Selection cleared.");
  await expect(next).toBeFocused();
  await expect(
    panel.getByText("No flows start in this bucket.", { exact: true }),
  ).toBeVisible();
  await previous.click();
  await expect(vertexPages).toContainText("Page 1 of 2");
  await expect(panel.locator('[aria-pressed="true"]')).toHaveCount(0);
  await expect(drawer).toHaveCount(0);

  // The drawing of a bucket that holds the selected endpoint as well shows
  // it unselected.
  await vertexControl("10.0.0.1").click();
  await expect(drawer).toContainText("Vertex 10.0.0.1");
  await next.click();
  await next.click();
  await expect(panel.getByText("Bucket 3 of 3", { exact: true })).toBeVisible();
  await tab(page, "drawing").click();
  await expect(region).toBeVisible();
  const third = await settledMarks(page, 2);
  expect(allAtRest(third)).toBe(true);
  expect(await description(page)).not.toContain("Selected:");
  await expect(drawer).toHaveCount(0);

  // A selection made in the drawing ends with its bucket in the same way.
  const [mark] = third.vertices;
  if (!mark) throw new Error("No vertex is drawn");
  await pressDrawing(page, mark);
  await expect(drawer).toBeVisible();
  await expect(drawer).toContainText(
    "Contributors across the full query range.",
  );
  await previous.click();
  await expect(drawer).toHaveCount(0);
  await next.click();
  await expect(region).toBeVisible();
  expect(allAtRest(await settledMarks(page, 2))).toBe(true);
});

test("Network Analysis names the limit of a refused graph and a way under it, offers the query controls and no retry, and keeps an earlier graph shown", async ({
  page,
}) => {
  await viewportSettlesAt(page, drawingSize);
  await openClaimedNetworkAnalysis(page, "GNDRAWREFUSED");
  // 2,600 flows between 5,200 addresses, over the default limit of 5,000
  // vertices, and four hours later three flows between four.
  const address = (n: number) => `10.1.${Math.floor(n / 250)}.${n % 250}`;
  const flows = [
    ...Array.from({ length: 2_600 }, (_, n) =>
      flowBetween(0, n % 59, address(2 * n), address(2 * n + 1), 443),
    ),
    flow(4, 0, 1, 2, 443),
    flow(4, 2, 2, 3, 443),
    flow(4, 4, 3, 4, 53),
  ];
  await importNetworkFlowCSV(page, {
    displayName: "many-addresses",
    file: {
      name: "many-addresses.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(`${[header, ...flows].join("\n")}\n`),
    },
  });
  const workspace = page.getByTestId(networkAnalysisTestId("workspace"));
  const panel = page.getByTestId(networkAnalysisTestId("graph-panel"));
  const band = workspace.getByRole("region", { name: "Network Flow filters" });
  const refusal = "The graph is over its limit of 5,000 vertices.";
  const answered = async (press: () => Promise<void>, status: number) => {
    const answer = page.waitForResponse((r) => graphRoute.test(r.url()));
    await press();
    expect((await answer).status()).toBe(status);
  };
  const expectRefused = async () => {
    await expect(
      band.getByText("Query failed.", { exact: true }),
    ).toBeVisible();
    await expect(band.getByRole("alert")).toContainText(
      `${refusal} Narrow it with a filter, a shorter time window or fewer tables.`,
    );
    // The one command beside the reason opens what can be changed.
    await expect(
      workspace.getByRole("button", { name: "Query controls", exact: true }),
    ).toBeVisible();
    await expect(
      workspace.getByRole("button", { name: /^(Retry|Recompute) graph$/u }),
    ).toHaveCount(0);
    // No code, reason token, limit key or server's text, seen or only heard.
    const said = await workspace.evaluate((element) => element.outerHTML);
    expect(said).not.toMatch(/network_flow_graph_limit|limit_exceeded/u);
    expect(said).not.toMatch(/max_graph_vertices|exceeds one of its limits/u);
  };

  // The first graph: nothing before it applies.
  await answered(
    () => page.getByTestId(networkAnalysisTestId("mode-graph")).click(),
    413,
  );
  await expectRefused();
  await expect(panel.getByText(refusal, { exact: true })).toBeVisible();
  await expect(workspace.getByText(/earlier|last successful/iu)).toHaveCount(0);
  await expect(graphDrawingRegion(page)).toHaveCount(0);

  // A shorter time window, as the reason says, gives a graph.
  const command = band.getByRole("button", {
    name: "Query controls",
    exact: true,
  });
  await openGraphQueryControls(page);
  await band
    .getByRole("textbox", { name: "Flow overlap starts at" })
    .fill("2026-07-10T04:00:00Z");
  await answered(
    () =>
      band.getByRole("button", { name: "Apply query", exact: true }).click(),
    200,
  );
  await settledMarks(page, 4);
  await expect(band.getByRole("alert")).toHaveCount(0);
  await expect(panel.getByText("Graph ready", { exact: true })).toBeVisible();

  // A later graph refused: the earlier one still applies, and is shown where
  // it stood, without another layout.
  let layouts = 0;
  page.on("worker", (worker) => {
    if (layoutWorker.test(new URL(worker.url()).pathname)) layouts += 1;
  });
  await openGraphQueryControls(page);
  await answered(
    () =>
      band.getByRole("button", { name: "Clear query", exact: true }).click(),
    413,
  );
  await expectRefused();
  await expect(
    band
      .getByRole("alert")
      .getByText("The earlier graph still applies.", { exact: true }),
  ).toBeVisible();
  await expect(
    panel.getByText("Earlier graph shown", { exact: true }),
  ).toBeVisible();
  await expect(
    panel.getByText("Query totals: 1 table · 4 vertices · 3 edges", {
      exact: true,
    }),
  ).toBeVisible();
  // The draft that was refused is kept, in controls that are still open.
  await expect(command).toHaveAttribute("aria-expanded", "true");
  await page.keyboard.press("Escape");
  await expect(command).toHaveAttribute("aria-expanded", "false");
  const marks = await settledMarks(page, 4);
  expect(layouts).toBe(0);
  const [mark] = marks.vertices;
  if (!mark) throw new Error("No vertex is drawn");
  const contributors = page.waitForResponse((r) =>
    contributorRoute.test(r.url()),
  );
  await pressDrawing(page, mark);
  expect((await contributors).status()).toBe(200);
  await expect(
    page.getByTestId(networkAnalysisTestId("contributor-drawer")),
  ).toBeVisible();
  // The reason is whole at every size, and nothing lies over the row's parts.
  for (const [width, height] of supportedSizes) {
    await viewportSettlesAt(page, { width, height });
    await expectNetworkAnalysisGraphRoom(page, "exploration", "open");
    const at = `${width}x${height}`;
    const parts = [
      band.getByRole("alert"),
      band.getByText("Query failed.", { exact: true }),
      band.locator("summary").filter({ hasText: "Applied filters" }),
      command,
    ];
    const boxes = [];
    for (const part of parts) {
      await expect(part, at).toBeInViewport({ ratio: 1 });
      const box = await part.boundingBox();
      if (box === null) throw new Error(`A part of the row has no box, ${at}`);
      boxes.push(box);
    }
    for (const [index, a] of boxes.entries())
      for (const b of boxes.slice(index + 1))
        expect(
          a.x + a.width <= b.x + 0.5 ||
            b.x + b.width <= a.x + 0.5 ||
            a.y + a.height <= b.y + 0.5 ||
            b.y + b.height <= a.y + 0.5,
          `the row's parts lie apart, ${at}`,
        ).toBe(true);
  }
});

test("Network Analysis keeps the Graph view and the saved result viewer inside the work area at every supported size, with the query controls closed to one row", async ({
  page,
}) => {
  // A table whose name is longer than the narrow sizes can show whole: its
  // tab and the applied scope both have to give way somewhere.
  await openGraph(
    page,
    "GNDRAWROOM",
    chain,
    "room-source-with-a-name-longer-than-a-narrow-row",
  );
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  // Design §13.1: the view at each supported size, then back at the size the
  // marks are read in.
  const room = async (
    view: "exploration" | "saved",
    drawer: "open" | "closed",
  ) => {
    for (const [width, height] of supportedSizes) {
      await viewportSettlesAt(page, { width, height });
      await expectNetworkAnalysisGraphRoom(page, view, drawer);
    }
    await viewportSettlesAt(page, drawingSize);
  };
  const pressAnyVertex = async () => {
    const [mark] = (await settledMarks(page, 4)).vertices;
    if (!mark) throw new Error("No vertex is drawn");
    await pressDrawing(page, mark);
  };

  // An accepted result: its drawing alone, then beside the contributor
  // drawer, then its lists beside the drawer.
  await room("exploration", "closed");
  await pressAnyVertex();
  const explorationDrawer = page.getByTestId(
    networkAnalysisTestId("contributor-drawer"),
  );
  await expect(explorationDrawer).toBeVisible();
  await room("exploration", "open");
  await tab(page, "lists").click();
  await expect(region).toHaveCount(0);
  await room("exploration", "open");
  await tab(page, "drawing").click();
  await expect(region).toBeVisible();
  await page.getByTestId(networkAnalysisTestId("contributor-close")).click();
  await expect(explorationDrawer).toHaveCount(0);

  // A saved result in the viewer, in the same three states.
  await page.getByTestId(networkAnalysisTestId("graph-surface-saved")).click();
  const panel = page.getByTestId(networkAnalysisTestId("saved-graphs"));
  await panel.getByTestId(networkAnalysisTestId("saved-graph-create")).click();
  await page
    .getByTestId(networkAnalysisTestId("saved-graph-name"))
    .fill("Roomy saved graph");
  await page.getByRole("button", { name: "Save graph" }).click();
  await expect(panel.getByText("Graph built.", { exact: true })).toBeVisible({
    timeout: 15_000,
  });
  await expect(region).toBeVisible();
  await room("saved", "closed");
  await pressAnyVertex();
  const savedDrawer = page.getByTestId(
    networkAnalysisTestId("saved-graph-contributors"),
  );
  await expect(savedDrawer).toBeVisible();
  await room("saved", "open");
  await tab(page, "lists").click();
  await expect(region).toHaveCount(0);
  await room("saved", "open");
});

test("Network Analysis keeps the Graph view and the saved result viewer inside the work area while a result has time buckets, several source tables and a scope longer than its row", async ({
  page,
}) => {
  let failJobs = false;
  await installOwnedRoute(page, "**/api/v1/jobs/*", async (route) => {
    if (failJobs && route.request().method() === "GET")
      await route.abort("failed");
    else await route.continue();
  });
  await openGraph(page, "GNDRAWSTATES", [...chain, flow(2, 0, 1, 2, 443)]);
  const region = graphDrawingRegion(page);
  // Three more tables, whose names are as long as a table's name may be. The
  // strip of tabs has more than a line of them, and so has the applied scope.
  for (const [index, letter] of ["b", "c", "d"].entries())
    await importNetworkFlowCSV(page, {
      displayName: `router-${letter}-`.padEnd(64, "exported-flows-"),
      file: {
        name: `router-${letter}.csv`,
        mimeType: "text/csv",
        buffer: Buffer.from(
          `${[header, ...chain, flow(0, 10 + index, 1, 2, 443)].join("\n")}\n`,
        ),
      },
    });
  await page.getByTestId(networkAnalysisTestId("mode-graph")).click();
  await openGraphQueryControls(page);
  await page.getByLabel("Selected tables", { exact: true }).check();
  const tables = page
    .getByTestId(networkAnalysisTestId("graph-scope"))
    .getByRole("checkbox");
  await expect(tables).toHaveCount(4);
  for (const table of await tables.all()) await table.check();
  const apply = async () => {
    const queried = page.waitForResponse((r) => graphRoute.test(r.url()));
    await page
      .getByTestId(networkAnalysisTestId("accepted-query-apply"))
      .click();
    expect((await queried).status()).toBe(200);
    await expect(region).toBeVisible();
  };
  await apply();
  await expect(
    page.getByText("Query totals: 4 tables · 4 vertices · 4 edges", {
      exact: true,
    }),
  ).toBeVisible();

  // The drawing alone, then beside the contributor drawer.
  const room = async (view: "exploration" | "saved") => {
    const drawer = page.getByTestId(
      networkAnalysisTestId(
        view === "exploration"
          ? "contributor-drawer"
          : "saved-graph-contributors",
      ),
    );
    const hold = async (state: "open" | "closed") => {
      for (const [width, height] of supportedSizes) {
        await viewportSettlesAt(page, { width, height });
        await expectNetworkAnalysisGraphRoom(page, view, state, "scrolling");
      }
      await viewportSettlesAt(page, drawingSize);
    };
    await hold("closed");
    const [mark] = (await settledMarks(page, 4)).vertices;
    if (!mark) throw new Error("No vertex is drawn");
    await pressDrawing(page, mark);
    await expect(drawer).toBeVisible();
    await hold("open");
    await drawer
      .getByRole("button", { name: /^Close/u })
      .first()
      .click();
    await expect(drawer).toHaveCount(0);
  };
  const panel = page.getByTestId(networkAnalysisTestId("saved-graphs"));
  const save = async (name: string) => {
    await page
      .getByTestId(networkAnalysisTestId("graph-surface-saved"))
      .click();
    await panel
      .getByTestId(networkAnalysisTestId("saved-graph-create"))
      .click();
    await page
      .getByTestId(networkAnalysisTestId("saved-graph-name"))
      .fill(name);
    const read = page.waitForResponse((r) => savedResultRoute.test(r.url()));
    await page.getByRole("button", { name: "Save graph" }).click();
    expect((await read).status()).toBe(200);
    await expect(panel.getByText("Graph built.", { exact: true })).toBeVisible({
      timeout: 15_000,
    });
    await expect(region).toBeVisible();
  };
  await room("exploration");
  await save("Four tables");
  await room("saved");

  // The same scope by the hour, whose bucket navigation stands above the
  // drawing in both views.
  await page
    .getByTestId(networkAnalysisTestId("graph-surface-explore"))
    .click();
  await openGraphQueryControls(page);
  await page.getByLabel("Time buckets", { exact: true }).check();
  await page.getByLabel("Flow starts at or after").fill("2026-07-10T00:00:00Z");
  await page.getByLabel("Flow starts before").fill("2026-07-10T03:00:00Z");
  await apply();
  const bucket = page.getByText("Bucket 1 of 3", { exact: true });
  await expect(bucket).toBeVisible();
  await room("exploration");
  await save("Four tables by hour");
  await expect(bucket).toBeVisible();
  await room("saved");

  // The most rows a drawing has above it: the updates of the same build are
  // paused as well.
  failJobs = true;
  await panel.getByRole("button", { name: "Refresh", exact: true }).click();
  await page.getByRole("button", { name: "Refresh graph" }).click();
  await expect(
    panel
      .getByRole("status")
      .filter({ has: page.getByRole("button", { name: "Resume updates" }) }),
  ).toBeVisible();
  await room("saved");
});

test("Network Analysis opens its filter lists, its filter editor and its column choices over the view without moving anything, and Escape closes each alone", async ({
  page,
}) => {
  await openGraph(page, "GNDRAWLISTS", chain);
  const workspace = page.getByTestId(networkAnalysisTestId("workspace"));
  const command = workspace.getByRole("button", {
    name: "Query controls",
    exact: true,
  });
  const editor = page.getByTestId(networkAnalysisTestId("advanced-filters"));
  // Ten filters that every flow passes, so the lists are longer than the
  // smallest windows have room for.
  await openGraphQueryControls(page);
  await editor.locator("summary").click();
  for (let bytes = 0; bytes < 10; bytes += 1) {
    await editor.getByRole("button", { name: "Add filter" }).click();
    await editor
      .getByLabel("Field", { exact: true })
      .selectOption("network_flow.bytes_count");
    await editor.getByLabel("Operator", { exact: true }).selectOption("range");
    await editor.getByLabel("At least (inclusive)").fill(String(bytes));
  }
  const queried = page.waitForResponse((r) => graphRoute.test(r.url()));
  await page.getByTestId(networkAnalysisTestId("accepted-query-apply")).click();
  expect((await queried).status()).toBe(200);
  const marks = await settledMarks(page, 4);

  const holds = async (
    list:
      | "advanced-filters"
      | "applied-filters"
      | "applied-diagnostic-filters"
      | "column-menu",
    controlsClosed: "at every size" | "at small sizes" | null = null,
  ) => {
    const host = page.getByTestId(networkAnalysisTestId(list));
    const control = host.locator("summary");
    const surface = host.locator("section");
    // The box of everything in the workspace but the popover and its content.
    const boxes = () =>
      surface.evaluate(
        (popover, workspaceSelector) => {
          const root = popover.closest(workspaceSelector);
          if (root === null) throw new Error("The popover has no workspace");
          return [root, ...root.querySelectorAll("*")]
            .filter((element) => !popover.contains(element))
            .map((element) => {
              const { x, y, width, height } = element.getBoundingClientRect();
              return `${element.tagName} ${x} ${y} ${width} ${height}`;
            });
        },
        dataTestIdSelector(networkAnalysisTestId("workspace")),
      );
    for (const [width, height] of supportedSizes) {
      await viewportSettlesAt(page, { width, height });
      const at = `${list} at ${width}x${height}`;
      // The list is in the query controls, and those are closed to a row.
      const byCommand =
        controlsClosed === "at every size" ||
        (controlsClosed === "at small sizes" && (width < 1024 || height < 720));
      if (byCommand) await command.click();
      else if (controlsClosed !== null) await expect(command, at).toBeHidden();
      const before = await boxes();
      await control.click();
      await expect(surface, at).toBeFocused();
      expect(await boxes(), `${at} moves nothing`).toEqual(before);
      // End is a key of the focused surface, which scrolls by it.
      await page.keyboard.press("End");
      await expect
        .poll(
          () =>
            surface.evaluate(
              (popover, stripSelector) => {
                const box = popover.getBoundingClientRect();
                const opener = popover.parentElement
                  ?.querySelector("summary")
                  ?.getBoundingClientRect();
                const area = (
                  popover as HTMLElement
                ).offsetParent?.getBoundingClientRect();
                const strip = document
                  .querySelector(stripSelector)
                  ?.getBoundingClientRect();
                const last = [...popover.querySelectorAll("*")]
                  .filter((element) => element.childElementCount === 0)
                  .at(-1)
                  ?.getBoundingClientRect();
                if (!opener || !area || !strip || !last)
                  throw new Error("A part of the popover has no box");
                const under = box.top >= opener.bottom;
                const scrolls = popover.scrollHeight > popover.clientHeight + 1;
                return {
                  besideItsControl: under || box.bottom <= opener.top,
                  insideItsArea:
                    box.top >= area.top &&
                    box.left >= area.left &&
                    box.right <= area.right &&
                    box.bottom <= Math.min(area.bottom, strip.top),
                  lastEntryShown:
                    last.top >= box.top &&
                    last.bottom <= box.bottom &&
                    popover.contains(
                      document.elementFromPoint(
                        last.left + last.width / 2,
                        last.top + last.height / 2,
                      ),
                    ),
                  nothingCutAcross: popover.scrollWidth <= popover.clientWidth,
                  sideWithMoreRoom:
                    !scrolls ||
                    under ===
                      area.bottom - opener.bottom >= opener.top - area.top,
                };
              },
              dataTestIdSelector(workbookShellSlotTestId("status-strip")),
            ),
          { message: at },
        )
        .toEqual({
          besideItsControl: true,
          insideItsArea: true,
          lastEntryShown: true,
          nothingCutAcross: true,
          sideWithMoreRoom: true,
        });
      await page.keyboard.press("Escape");
      await expect(host, at).not.toHaveAttribute("open");
      await expect(control, at).toBeFocused();
      if (!byCommand) continue;
      await expect(command, at).toHaveAttribute("aria-expanded", "true");
      await page.keyboard.press("Escape");
      await expect(command, at).toHaveAttribute("aria-expanded", "false");
      await expect(command, at).toBeFocused();
    }
    await viewportSettlesAt(page, drawingSize);
  };
  await holds("applied-filters");
  await holds("advanced-filters", "at every size");
  // The marks lie still under an open list, and a press on them closes it.
  const applied = page.getByTestId(networkAnalysisTestId("applied-filters"));
  await settledMarks(page, 4);
  await applied.locator("summary").click();
  await expect(applied).toHaveAttribute("open");
  // Seen through, the open list hides no mark from the capture.
  const seeThrough = (opacity: string) =>
    applied.locator("section").evaluate((list, value) => {
      (list as HTMLElement).style.opacity = value;
    }, opacity);
  await seeThrough("0");
  expect(await settledMarks(page, 4)).toEqual(marks);
  await seeThrough("");
  await expect(applied).toHaveAttribute("open");
  await pressDrawingAt(page, { x: 4, y: 4 });
  await expect(applied).not.toHaveAttribute("open");

  // The grid in the contributor drawer has column choices too.
  const drawer = page.getByTestId(networkAnalysisTestId("contributor-drawer"));
  const [mark] = (await settledMarks(page, 4)).vertices;
  if (!mark) throw new Error("No vertex is drawn");
  await pressDrawing(page, mark);
  await expect(drawer).toBeVisible();
  await holds("column-menu");
  await expect(drawer).toBeVisible();

  await page.getByTestId(networkAnalysisTestId("mode-rows")).click();
  await expect(
    page.getByTestId(networkAnalysisTestId("accepted-grid")),
  ).toBeVisible();
  await holds("applied-filters");
  await holds("advanced-filters", "at small sizes");
  await holds("column-menu");
  await page.getByTestId(networkAnalysisTestId("mode-rejected")).click();
  await holds("applied-diagnostic-filters");
  await holds("column-menu");
});

test("Network Analysis keeps a saved graph's drawing inside the work area, with its recovery command whole, while the updates of its build are paused", async ({
  page,
}) => {
  let failJobs = false;
  let failResults = true;
  await installOwnedRoute(page, "**/api/v1/jobs/*", async (route) => {
    if (failJobs && route.request().method() === "GET")
      await route.abort("failed");
    else await route.continue();
  });
  await installOwnedRoute(
    page,
    "**/network-flow/graph-views/*/result",
    async (route) => {
      if (failResults) await route.abort("failed");
      else await route.continue();
    },
  );
  await openGraph(page, "GNDRAWPAUSE", chain);
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible();
  await page.getByTestId(networkAnalysisTestId("graph-surface-saved")).click();
  const panel = page.getByTestId(networkAnalysisTestId("saved-graphs"));
  await panel.getByTestId(networkAnalysisTestId("saved-graph-create")).click();
  await page
    .getByTestId(networkAnalysisTestId("saved-graph-name"))
    .fill("Paused saved graph");
  await page.getByRole("button", { name: "Save graph" }).click();
  // What a row says and its recovery command are shown whole, and the command
  // can be pressed.
  const expectWhole = async (row: Locator, name: string, at: string) => {
    const command = row.getByRole("button", { name, exact: true });
    await expect(row, at).toBeInViewport({ ratio: 1 });
    await expect(command, at).toBeInViewport({ ratio: 1 });
    expect(
      await row.evaluate(
        (element) =>
          element.scrollHeight - element.clientHeight > 1 ||
          element.scrollWidth - element.clientWidth > 1,
      ),
      `clipped, ${at}`,
    ).toBe(false);
    await command.click({ trial: true });
  };

  // A result that fails to load leaves no drawing, so its row takes no room
  // from one. Loaded again, the drawing takes the room above it.
  const failed = panel.getByRole("alert").filter({
    hasText: "The selected result could not be loaded.",
  });
  await expect(failed).toBeVisible({ timeout: 15_000 });
  await expect(region).toHaveCount(0);
  for (const [width, height] of supportedSizes) {
    await viewportSettlesAt(page, { width, height });
    await expectWhole(
      failed,
      "Retry result",
      `failed load at ${width}x${height}`,
    );
  }
  await viewportSettlesAt(page, drawingSize);
  failResults = false;
  await failed.getByRole("button", { name: "Retry result" }).click();
  await expect(region).toBeVisible();
  await expect(failed).toHaveCount(0);
  const built = panel.getByText("Graph built.", { exact: true });
  await expect(built).toBeVisible({ timeout: 15_000 });
  const resting = await settledMarks(page, 4);
  const [mark] = resting.vertices;
  if (!mark) throw new Error("No vertex is drawn");
  await pressDrawing(page, mark);
  const drawer = page.getByTestId(
    networkAnalysisTestId("saved-graph-contributors"),
  );
  await expect(drawer).toBeVisible();
  const regionBuilt = await region.boundingBox();

  // A refresh whose job cannot be read keeps the result and its selection,
  // with one row above the drawing. The list says the same of the analyst's
  // own refresh, in its own section.
  const paused = panel
    .getByRole("status")
    .filter({ hasText: "The build's status could not be read." })
    .filter({ has: page.getByRole("button", { name: "Resume updates" }) });
  const pausedRoom = async (state: "open" | "closed") => {
    for (const [width, height] of supportedSizes) {
      await viewportSettlesAt(page, { width, height });
      await expectNetworkAnalysisGraphRoom(page, "saved", state);
      await expectWhole(
        paused,
        "Resume updates",
        `paused, drawer ${state}, at ${width}x${height}`,
      );
    }
    await viewportSettlesAt(page, drawingSize);
  };
  const refresh = async () => {
    failJobs = true;
    await panel.getByRole("button", { name: "Refresh", exact: true }).click();
    await page.getByRole("button", { name: "Refresh graph" }).click();
    await expect(paused).toHaveCount(1);
    await expect(region).toBeVisible();
  };
  await refresh();
  await expect(drawer).toBeVisible();
  await pausedRoom("open");

  // Resumed, the updates find the build finished, and the drawing has the
  // room it had before.
  failJobs = false;
  await paused.getByRole("button", { name: "Resume updates" }).click();
  await expect(built).toBeVisible({ timeout: 15_000 });
  await expect(paused).toHaveCount(0);
  await expect(drawer).toBeVisible();
  await settledMarks(page, 4);
  expect(await region.boundingBox()).toEqual(regionBuilt);

  // Without the drawer, a wide row holds the sentence and its command on one
  // line.
  await drawer.getByRole("button", { name: "Close" }).click();
  await expect(drawer).toHaveCount(0);
  await refresh();
  await pausedRoom("closed");
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const [row, command] = [
    await paused.boundingBox(),
    await paused.getByRole("button").boundingBox(),
  ];
  if (row === null || command === null) throw new Error("No paused row");
  expect(row.height - command.height).toBeLessThanOrEqual(10);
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

  // The saved result viewer says the same of a saved result. The choice of
  // presentation is the Graph panel's one choice, so its lists come first.
  const saved = await saveGraph(page, "Saved where nothing draws");
  const savedControls = saved
    .getByRole("list", { name: "Saved graph vertices" })
    .getByRole("button");
  await expect(tab(page, "lists")).toHaveAttribute("aria-selected", "true");
  await expect(savedControls).toHaveCount(4);
  await tab(page, "drawing").click();
  await expect(saved.getByText(cannotDraw, { exact: true })).toBeVisible();
  await expect(graphDrawingRegion(page)).toHaveCount(0);
  await expect(savedControls).toHaveCount(0);
  await tab(page, "lists").click();
  await savedControls.first().click();
  await expect(
    page.getByTestId(networkAnalysisTestId("saved-graph-contributors")),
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
  const statement = page.getByText(stopped, { exact: true });
  const again = page.getByRole("button", { name: "Draw again" });

  await loseContext(page);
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
  await loseContext(page);
  await expect(statement).toBeVisible();
  await restoreContext(page);
  await expect(statement).toHaveCount(0);
  await expect(region).toBeVisible();
  expect(sameMarks(await settledMarks(page, 4), before)).toBe(true);

  // A context that stays lost is drawn again on command.
  await loseContext(page);
  await expect(statement).toBeVisible();
  await again.click();
  await expect(statement).toHaveCount(0);
  await expect(region).toBeVisible();
  expect(sameMarks(await settledMarks(page, 4), before)).toBe(true);

  // The saved result viewer keeps a saved result's drawing by the same three
  // ways, with its selection.
  const saved = await saveGraph(page, "Saved and stopped");
  await expect(region).toBeVisible();
  const [mark] = (await settledMarks(page, 4)).vertices;
  if (!mark) throw new Error("No vertex is drawn");
  await pressDrawing(page, mark);
  const drawer = page.getByTestId(
    networkAnalysisTestId("saved-graph-contributors"),
  );
  await expect(drawer).toBeVisible();
  const selected = await settledMarks(page, 4);
  expect(ringed(selected)).toBeDefined();
  const savedControls = saved
    .getByRole("list", { name: "Saved graph vertices" })
    .getByRole("button");
  for (const way of ["lists", "restored", "command"] as const) {
    await loseContext(page);
    await expect(statement, way).toBeVisible();
    await expect(region, way).toBeHidden();
    if (way === "lists") {
      await tab(page, "lists").click();
      await expect(savedControls).toHaveCount(4);
      await tab(page, "drawing").click();
    } else if (way === "restored") await restoreContext(page);
    else await again.click();
    await expect(statement, way).toHaveCount(0);
    await expect(region, way).toBeVisible();
    await expect(drawer, way).toBeVisible();
    expect(sameMarks(await settledMarks(page, 4), selected), way).toBe(true);
  }
});

test("Network Analysis refuses a selection made in the drawing of a table deleted since, and draws the recomputed graph with nothing selected", async ({
  page,
}) => {
  // The table left behind has two endpoints and the drawn one four, so the
  // two drawings cannot be taken for one another.
  await viewportSettlesAt(page, drawingSize);
  await openClaimedNetworkAnalysis(page, "GNDRAWGONE");
  for (const [displayName, rows] of [
    ["kept-source", [flow(0, 0, 8, 9, 443)]],
    ["deleted-source", chain],
  ] as const)
    await importNetworkFlowCSV(page, {
      displayName,
      file: {
        name: `${displayName}.csv`,
        mimeType: "text/csv",
        buffer: Buffer.from(`${[header, ...rows].join("\n")}\n`),
      },
    });
  const answered = page.waitForResponse((r) => graphRoute.test(r.url()));
  await page.getByTestId(networkAnalysisTestId("mode-graph")).click();
  const { data } = await (await answered).json();
  const [source] = data.source_table_refs;
  const [mark] = (await settledMarks(page, 4)).vertices;
  if (!mark) throw new Error("No vertex is drawn");

  // The table goes after the press and before the server reads its request,
  // so the selection was made in a drawing that shows it no longer.
  await installOwnedRoute(page, contributorRoute, async (route) => {
    const incident = new URL(route.request().url()).pathname.split(
      "/network-flow/",
    )[0];
    const deleted = await page.request.delete(
      `${new URL(route.request().url()).origin}${incident}/network-flow/tables/${source.network_flow_table_id}`,
      {
        headers: await csrfHeaders(page),
        data: {
          client_txn_id: uniqueTxn("table-gone"),
          base_table_version: source.table_version,
        },
      },
    );
    expect(deleted.ok()).toBe(true);
    await route.continue();
  });
  // The drawing goes with its result, so the pointer is not rested in it.
  await pressDrawingAt(page, mark);
  const region = graphDrawingRegion(page);
  await expect(region).toHaveCount(0);
  const drawer = page.getByTestId(networkAnalysisTestId("contributor-drawer"));
  await expect(drawer).toHaveCount(0);
  await expect(page.getByTestId(networkAnalysisTestId("status"))).toContainText(
    "graph stale",
  );

  await page.getByRole("button", { name: "Recompute graph" }).click();
  await expect(region).toBeVisible();
  await restPointer(page);
  expect(allAtRest(await settledMarks(page, 2))).toBe(true);
  await expect(drawer).toHaveCount(0);
  expect(await description(page)).not.toContain("Selected");
});

test("Network Analysis draws the same marks at two device pixels to a CSS pixel, after the window moves to such a screen and in a drawing opened there", async ({
  page,
}) => {
  await openGraph(page, "GNDRAWRATIO", chain);
  const region = graphDrawingRegion(page);
  const session = await page.context().newCDPSession(page);
  captureDrawingThrough(page, session);
  /** The window keeps its size in CSS px, as it can between two screens. */
  const moveToScreen = async (ratio: number) => {
    await session.send("Emulation.setDeviceMetricsOverride", {
      ...drawingSize,
      deviceScaleFactor: ratio,
      mobile: false,
    });
    // The browser takes an emulated ratio without telling the page. A change
    // of an emulated preference has it compare every media query again, as a
    // change of screen does.
    await page.emulateMedia({
      reducedMotion: ratio === 1 ? "no-preference" : "reduce",
    });
  };
  const positions = await endpointPositions(page, 4, "closed");
  const chosen = at(positions, "10.0.0.2");
  await pressVertex(page, chosen);
  const before = await settledMarks(page, 4);
  /** Design's sizes are in CSS px, whatever the screen. */
  const expectSame = async (ratio: number, where: string) => {
    const marks = await settledMarks(page, 4);
    expect(await page.evaluate(() => window.devicePixelRatio)).toBe(ratio);
    for (const vertex of before.vertices) {
      const now = vertexAt(marks, vertex);
      const said = `${where}: ${JSON.stringify({ vertex, now })}`;
      expect(near(now, vertex, 0.75), said).toBe(true);
      expect(Math.abs(now.diameter - vertex.diameter), said).toBeLessThan(0.3);
      expect(now.paint, said).toBe(vertex.paint);
      expect(now.label, said).toBe(vertex.label);
    }
    const ring = ringed(marks)?.ring;
    const said = `${where}: ${JSON.stringify(ring)}`;
    expect(Math.abs((ring?.gap ?? 0) - 2), said).toBeLessThan(0.3);
    expect(Math.abs((ring?.width ?? 0) - 2), said).toBeLessThan(0.3);
  };
  await expectSame(1, "one pixel");

  await moveToScreen(2);
  // Zooming in and out has the library draw anew at the new ratio.
  await region.press("+");
  await region.press("0");
  await expectSame(2, "moved to two pixels");
  // A press finds the mark that is seen there.
  expect(await pressVertex(page, at(positions, "10.0.0.4"))).toBe("10.0.0.4");
  await pressVertex(page, chosen);

  await moveToScreen(1);
  await region.press("+");
  await region.press("0");
  await expectSame(1, "moved back to one pixel");

  // A drawing opened on such a screen, of the same selection and positions.
  await moveToScreen(2);
  await tab(page, "lists").click();
  await expect(region).toHaveCount(0);
  await tab(page, "drawing").click();
  await expect(region).toBeVisible();
  await expectSame(2, "opened at two pixels");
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
  // Typing in the opened query controls is free while positions are
  // computed. Escape closes them again, off the drawing's region.
  await openGraphQueryControls(page);
  const endpoint = page.getByLabel("Endpoint IP value");
  await endpoint.fill("10.0.0.2");
  await expect(endpoint).toHaveValue("10.0.0.2");
  await expect(pending).toBeVisible();
  await endpoint.press("Escape");
  await expect(endpoint).toBeHidden();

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
      const selected = ringed(marks);
      return (
        selected !== undefined &&
        near(selected, { x: marks.width / 2, y: marks.height / 2 }, 3)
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
