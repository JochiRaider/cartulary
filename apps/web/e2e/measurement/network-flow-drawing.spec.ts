import { Buffer } from "node:buffer";
import { networkAnalysisTestId } from "@cartulary/ui-contracts";
import type { CDPSession, Page } from "@playwright/test";
import {
  drawnMarks,
  graphDrawingRegion,
  pressDrawingAt,
} from "../support/extensions/network_flow_activity/drawing";
import {
  importNetworkFlowCSV,
  openClaimedNetworkAnalysis,
} from "../support/extensions/network_flow_activity/workspace";
import { viewportSettlesAt } from "../support/runtime/viewportLayout";
import { expect, test } from "./fixtures";
import { nearestRankPercentile } from "./timingSupport";

// Informative evidence for one question: what the Graph view's drawing costs
// at the default result caps. The source is 10,000 flows, one for each edge of
// a graph of 5,000 vertices and 10,000 edges, imported through the browser,
// queried from the real server and drawn by the product. Nothing here asserts
// a duration; the figures are of this renderer and this host.

const graphRoute = /\/network-flow\/graphs\/query$/u;
const savedResultRoute = /\/network-flow\/graph-views\/[^/]+\/result$/u;
const layoutWorker = /\/assets\/graphDrawingLayout\.worker-[^/]+\.js$/u;

const servers = 50;
const vertices = 5_000;
const edges = 10_000;
const dragSteps = 40;
const wheelSteps = 3;

/**
 * Edge `p` of the measured graph. Every client reaches two servers and every
 * server the next two, so a few vertices are busy and most are not, as in a
 * flow export.
 */
function edge(p: number): readonly [from: number, to: number] {
  const clientEdges = 2 * (vertices - servers);
  if (p < clientEdges) {
    const client = Math.floor(p / 2);
    const first = client % servers;
    const server =
      p % 2 === 0
        ? first
        : (first + 1 + (Math.floor(client / servers) % (servers - 1))) %
          servers;
    return [servers + client, server];
  }
  const q = p - clientEdges;
  const server = q % servers;
  return [server, (server + 1 + Math.floor(q / servers)) % servers];
}

const address = (vertex: number) =>
  `10.1.${100 + Math.floor(vertex / 90)}.${10 + (vertex % 90)}`;

function source(): Buffer {
  const first = Date.UTC(2026, 6, 10);
  const at = (second: number) =>
    new Date(first + 1_000 * second).toISOString().replace(".000Z", "Z");
  const rows = Array.from({ length: edges }, (_, p) => {
    const [from, to] = edge(p);
    return `${at(p)},${at(p + 5)},${address(from)},${address(to)},50000,443,6,10,1`;
  });
  return Buffer.from(
    `${[
      "Start Time,End Time,Source IP,Destination IP,Source Port,Destination Port,Protocol,Bytes,Packets",
      ...rows,
    ].join("\n")}\n`,
  );
}

/**
 * One animation frame: when the browser began it, when the page's
 * callbacks began to run in it, how long they ran, and when the graphics
 * work they asked for was done. A frame that follows a long task begins
 * before the task ends, so the frames after a mark are those whose
 * callbacks ran after it.
 */
type DrawingFrame = {
  at: number;
  ran: number;
  script: number;
  done: number;
  own: boolean;
};
type DrawingMark = { name: string; at: number };
/** A stretch of at least 50 ms in which the page's thread did one thing. */
type DrawingBlock = { at: number; lasted: number };
type DrawingRecorder = {
  readonly frames: DrawingFrame[];
  readonly marks: DrawingMark[];
  readonly blocks: DrawingBlock[];
  /** This measurement's own waits for a frame's graphics work. */
  readonly waits: DrawingBlock[];
  watch(): void;
  clear(): void;
  nextFrame(): Promise<void>;
};
type RecorderWindow = Window & { graphDrawingRecorder?: DrawingRecorder };

/**
 * Runs in the page before its own code. It records every animation frame
 * from `watch` on, and for each the time the page's own frame callbacks ran,
 * which are the drawing's: nothing else in the Graph view asks for frames.
 * After the drawing's callbacks it waits for the graphics work they asked
 * for, by reading one pixel of each of its canvases back. Without that wait
 * the page runs ahead of a slow renderer, and the time between two frames
 * says nothing of how long a picture takes. It marks the first time the
 * drawing's region is shown, the first time the region names a selection,
 * and every press, and it keeps the stretches in which the page's thread
 * was held.
 */
function installRecorder() {
  const native = window.requestAnimationFrame.bind(window);
  const frames: DrawingFrame[] = [];
  const marks: DrawingMark[] = [];
  const blocks: DrawingBlock[] = [];
  const waits: DrawingBlock[] = [];
  let watching = false;
  const frameAt = (at: number) => {
    const last = frames[frames.length - 1];
    if (last?.at === at) return last;
    const frame = { at, ran: at, script: 0, done: at, own: false };
    frames.push(frame);
    return frame;
  };
  const region = '[role="application"][aria-label="Graph drawing"]';
  const pixel = new Uint8Array(4);
  /**
   * Returns once the drawing's canvases hold what they were asked to draw.
   * A read of a pixel waits for every command before it; the browser's
   * `finish` does not. The drawing's own bindings are put back.
   */
  const finishDrawing = () => {
    for (const canvas of document.querySelectorAll(`${region} canvas`)) {
      const gl = (canvas as HTMLCanvasElement).getContext("webgl2");
      if (gl === null) continue;
      const read = gl.getParameter(gl.READ_FRAMEBUFFER_BINDING);
      const pack = gl.getParameter(gl.PIXEL_PACK_BUFFER_BINDING);
      gl.bindFramebuffer(gl.READ_FRAMEBUFFER, null);
      gl.bindBuffer(gl.PIXEL_PACK_BUFFER, null);
      gl.readPixels(0, 0, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, pixel);
      gl.bindBuffer(gl.PIXEL_PACK_BUFFER, pack);
      gl.bindFramebuffer(gl.READ_FRAMEBUFFER, read);
    }
  };
  const tick = (at: number) => {
    frameAt(at);
    native(tick);
  };
  window.requestAnimationFrame = (callback) =>
    native((at) => {
      const began = performance.now();
      try {
        callback(at);
      } finally {
        const frame = frameAt(at);
        const drawn = performance.now();
        if (!frame.own) frame.ran = began;
        frame.script += drawn - began;
        finishDrawing();
        frame.done = performance.now();
        frame.own = true;
        waits.push({ at: drawn, lasted: frame.done - drawn });
      }
    });
  const once = (name: string) => {
    if (!marks.some((mark) => mark.name === name))
      marks.push({ name, at: performance.now() });
  };
  new MutationObserver(() => {
    const shown = document.querySelector(region);
    if (shown === null) return;
    once("region");
    const described = document.getElementById(
      shown.getAttribute("aria-describedby") ?? "",
    );
    if (described?.textContent?.includes("Selected: ")) once("selected");
  }).observe(document, {
    childList: true,
    subtree: true,
    characterData: true,
  });
  document.addEventListener(
    "click",
    (event) => marks.push({ name: "click", at: event.timeStamp }),
    true,
  );
  new PerformanceObserver((list) => {
    for (const entry of list.getEntries())
      blocks.push({ at: entry.startTime, lasted: entry.duration });
  }).observe({ type: "longtask" });
  // The page loads more resources than the browser keeps timings for.
  performance.setResourceTimingBufferSize(2_000);
  (window as RecorderWindow).graphDrawingRecorder = {
    frames,
    marks,
    blocks,
    waits,
    watch: () => {
      if (watching) return;
      watching = true;
      native(tick);
    },
    clear: () => {
      frames.length = 0;
      marks.length = 0;
      blocks.length = 0;
      waits.length = 0;
    },
    nextFrame: () => new Promise((resolve) => native(() => resolve())),
  };
}

/** What the page recorded, with the timings the browser kept of one route. */
async function recording(page: Page, route: RegExp) {
  return await page.evaluate((pattern) => {
    const held = (window as RecorderWindow).graphDrawingRecorder;
    if (!held) throw new Error("Missing drawing recorder");
    const expression = new RegExp(pattern, "u");
    const fetched = performance
      .getEntriesByType("resource")
      .filter((entry) => expression.test(new URL(entry.name).pathname))
      .map((entry) => {
        const timing = entry as PerformanceResourceTiming;
        return {
          began: timing.startTime,
          answered: timing.responseStart,
          ended: timing.responseEnd,
          transferred: timing.transferSize,
          bytes: timing.decodedBodySize,
        };
      });
    return {
      frames: held.frames,
      marks: held.marks,
      blocks: held.blocks,
      waits: held.waits,
      fetched,
    };
  }, route.source);
}

/** Forgets what was recorded, before the next thing measured. */
async function forget(page: Page) {
  await page.evaluate(() => {
    const held = (window as RecorderWindow).graphDrawingRecorder;
    if (!held) throw new Error("Missing drawing recorder");
    held.clear();
    performance.clearResourceTimings();
    held.watch();
  });
}

async function nextFrame(page: Page) {
  await page.evaluate(() =>
    (window as RecorderWindow).graphDrawingRecorder?.nextFrame(),
  );
}

/**
 * Waits until the drawing has drawn since the mark named and then asked for
 * no frame for three quarters of a second.
 */
async function drawingAtRest(page: Page, since: string) {
  await expect
    .poll(
      () =>
        page.evaluate((name) => {
          const held = (window as RecorderWindow).graphDrawingRecorder;
          const from = held?.marks.filter((mark) => mark.name === name).at(-1);
          if (!held || from === undefined) return false;
          const last = held.frames
            .filter((frame) => frame.own && frame.ran >= from.at)
            .at(-1);
          return last !== undefined && performance.now() - last.done > 750;
        }, since),
      { timeout: 180_000 },
    )
    .toBe(true);
}

const rounded = (value: number) => Math.round(value * 10) / 10;

/**
 * The frames the drawing drew from `from` on. `draw_ms` runs from the
 * start of a frame's callbacks until its graphics work is done, and
 * `script_ms` is the page's part of that. The drawing draws in more frames than the view
 * moves in, and the others cost little, so the sum over the frames is the
 * cost of the moves.
 */
function drawnFrames(frames: readonly DrawingFrame[], from: number) {
  const own = frames.filter((frame) => frame.own && frame.ran >= from);
  const draws = own.map((frame) => frame.done - frame.ran);
  const spread = (samples: number[]) => ({
    median: rounded(
      nearestRankPercentile(samples, 50, { sampleLabel: "drawn frames" }),
    ),
    p95: rounded(
      nearestRankPercentile(samples, 95, { sampleLabel: "drawn frames" }),
    ),
    max: rounded(Math.max(...samples)),
  });
  return {
    frames: own.length,
    ended: own.at(-1)?.done ?? from,
    draw_ms_total: rounded(draws.reduce((sum, draw) => sum + draw, 0)),
    draw_ms: spread(draws),
    script_ms: spread(own.map((frame) => frame.script)),
  };
}

/** The figures of `steps` moves of one kind. */
const figures = (
  steps: number,
  { frames, draw_ms_total, draw_ms, script_ms }: ReturnType<typeof drawnFrames>,
) => ({
  steps,
  frames,
  draw_ms_total,
  draw_ms_per_step: rounded(draw_ms_total / steps),
  draw_ms,
  script_ms,
});

function markAt(marks: readonly DrawingMark[], name: string): number {
  const mark = marks.filter((entry) => entry.name === name).at(-1);
  if (!mark) throw new Error(`The page recorded no ${name}`);
  return mark.at;
}

/** What the page holds once unreachable objects are collected. */
async function held(session: CDPSession) {
  await session.send("HeapProfiler.collectGarbage");
  const { usedSize } = await session.send("Runtime.getHeapUsage");
  const { metrics } = await session.send("Performance.getMetrics");
  return {
    heap_used_bytes: Math.round(usedSize),
    dom_nodes: metrics.find((metric) => metric.name === "Nodes")?.value ?? null,
  };
}

/** The layout workers the page starts, with how long each ran. */
function layoutRuns(page: Page) {
  const runs: { began: number; ended: number | null }[] = [];
  page.on("worker", (worker) => {
    if (!layoutWorker.test(new URL(worker.url()).pathname)) return;
    const run = { began: performance.now(), ended: null as number | null };
    runs.push(run);
    worker.on("close", () => {
      run.ended = performance.now();
    });
  });
  return runs;
}

/**
 * The shapes in the vertices' color that the reader finds in a capture of
 * the region, asked for a large drawing's least vertex of 3 CSS px.
 */
async function drawnShapes(page: Page) {
  return (await drawnMarks(page, [], 3)).vertices;
}

async function describedAs(page: Page): Promise<string> {
  return await graphDrawingRegion(page).evaluate((region) => {
    const id = region.getAttribute("aria-describedby") ?? "";
    return document.getElementById(id)?.textContent ?? "";
  });
}

/**
 * From the press that asked for a result to its settled drawing: the
 * request, the wait for its answer, the answer's transfer, the work up to
 * the region (reading the answer, loading the drawing's code where it is
 * not yet loaded, and arranging), and the first frames.
 */
async function opening(
  page: Page,
  route: RegExp,
  runs: readonly { began: number; ended: number | null }[],
) {
  await drawingAtRest(page, "region");
  const { frames, marks, blocks, waits, fetched } = await recording(
    page,
    route,
  );
  const answer = fetched.at(-1);
  const run = runs.at(-1);
  if (!answer) throw new Error("The browser kept no timing of the result");
  if (!run || run.ended === null) throw new Error("No layout ran to its end");
  const regionAt = markAt(marks, "region");
  const pressedAt = marks
    .filter((mark) => mark.name === "click" && mark.at <= answer.began)
    .at(-1)?.at;
  if (pressedAt === undefined) throw new Error("No press asked for a result");
  const drawn = drawnFrames(frames, regionAt);
  return {
    press_to_request_ms: rounded(answer.began - pressedAt),
    answer_wait_ms: rounded(answer.answered - answer.began),
    answer_transfer_ms: rounded(answer.ended - answer.answered),
    answer_bytes: answer.bytes,
    answer_transferred_bytes: answer.transferred,
    answer_to_region_ms: rounded(regionAt - answer.ended),
    layout_worker_ms: rounded(run.ended - run.began),
    // Each frame the drawing drew before it came to rest.
    first_frames: frames
      .filter((frame) => frame.own && frame.ran >= regionAt)
      .map((frame) => ({
        after_region_ms: rounded(frame.ran - regionAt),
        script_ms: rounded(frame.script),
        draw_ms: rounded(frame.done - frame.ran),
      })),
    press_to_drawn_ms: rounded(drawn.ended - pressedAt),
    // Where the page's thread was held from the press on, and so could
    // answer no key or pointer. Part of a stretch may be this
    // measurement's own wait for a frame's graphics work, which the
    // product does not make.
    thread_held: blocks
      .filter((block) => block.at >= pressedAt)
      .map((block) => ({
        after_press_ms: rounded(block.at - pressedAt),
        lasted_ms: rounded(block.lasted),
        measurement_wait_ms: rounded(
          waits.reduce(
            (sum, wait) =>
              sum +
              Math.max(
                0,
                Math.min(block.at + block.lasted, wait.at + wait.lasted) -
                  Math.max(block.at, wait.at),
              ),
            0,
          ),
        ),
      })),
  };
}

test("measures the Graph view's drawing of a result at the default caps of 5,000 vertices and 10,000 edges", async ({
  page,
}, testInfo) => {
  test.setTimeout(900_000);
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  await page.addInitScript(installRecorder);
  const session = await page.context().newCDPSession(page);
  await session.send("Performance.enable");
  const runs = layoutRuns(page);

  await openClaimedNetworkAnalysis(page, "GNDRAWCAPS");
  await importNetworkFlowCSV(page, {
    displayName: "caps-source",
    file: { name: "caps.csv", mimeType: "text/csv", buffer: source() },
  });
  const before = await held(session);

  // The Graph view asks for the active table's graph when it opens.
  await forget(page);
  const answered = page.waitForResponse((r) => graphRoute.test(r.url()), {
    timeout: 120_000,
  });
  await page.getByTestId(networkAnalysisTestId("mode-graph")).click();
  // The browser's inspector does not keep an answer of this size, so its
  // counts are read from the drawing's own statement below.
  expect((await answered).status()).toBe(200);
  const region = graphDrawingRegion(page);
  await expect(region).toBeVisible({ timeout: 180_000 });
  const explored = await opening(page, graphRoute, runs);
  expect(runs).toHaveLength(1);
  expect(await describedAs(page)).toBe(
    `${vertices} vertices and ${edges} edges drawn. Lists holds the same objects.`,
  );
  const after = await held(session);
  await testInfo.attach("graph-drawing-at-caps.png", {
    contentType: "image/png",
    body: await region.screenshot({ animations: "disabled" }),
  });
  // The canvas holds the marks. At this density the vertices lie on one
  // another, so the shapes the reader finds are the vertices at the rim.
  expect((await drawnShapes(page)).length).toBeGreaterThan(0);
  const box = await region.boundingBox();
  if (!box) throw new Error("The drawing's region has no box");

  // Moving the view: a drag from the region's corner, one step a frame.
  await forget(page);
  const corner = { x: box.x + 12, y: box.y + 12 };
  await page.mouse.move(corner.x, corner.y);
  await page.mouse.down();
  const dragBegan = await page.evaluate(() => performance.now());
  for (let step = 1; step <= dragSteps; step += 1) {
    await page.mouse.move(corner.x + 3 * step, corner.y + 2 * step);
    await nextFrame(page);
  }
  await page.mouse.up();
  const dragged = drawnFrames(
    (await recording(page, graphRoute)).frames,
    dragBegan,
  );

  // Zooming: wheel steps in and as many out at the region's center.
  // Each changes the zoom over several frames, and the labels are chosen
  // again for each of them.
  await forget(page);
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  const zoomBegan = await page.evaluate(() => performance.now());
  const wheel = async (delta: number) => {
    for (let step = 0; step < wheelSteps; step += 1) {
      await page.mouse.wheel(0, delta);
      for (let frame = 0; frame < 12; frame += 1) await nextFrame(page);
    }
  };
  await wheel(-240);
  await testInfo.attach("graph-drawing-at-caps-zoomed.png", {
    contentType: "image/png",
    body: await region.screenshot({ animations: "disabled" }),
  });
  await wheel(240);
  const zoomed = drawnFrames(
    (await recording(page, graphRoute)).frames,
    zoomBegan,
  );

  // Selecting: a press in the middle of the vertices, where one or more
  // hit areas hold every point, up to the frame that shows the selection
  // and the marks it leaves out.
  const shapes = await drawnShapes(page);
  if (shapes.length === 0)
    throw new Error("No vertex is drawn after the moves");
  const target = {
    x: shapes.reduce((sum, shape) => sum + shape.x, 0) / shapes.length,
    y: shapes.reduce((sum, shape) => sum + shape.y, 0) / shapes.length,
  };
  await forget(page);
  await pressDrawingAt(page, target);
  await drawingAtRest(page, "selected");
  const selection = await recording(page, graphRoute);
  const pressedAt = markAt(selection.marks, "click");
  const selected = drawnFrames(selection.frames, pressedAt);
  expect(await describedAs(page)).toContain("Selected: ");

  const environment = await page.evaluate(() => {
    const context = document.createElement("canvas").getContext("webgl2");
    const names = context?.getExtension("WEBGL_debug_renderer_info");
    return {
      renderer:
        context && names
          ? String(context.getParameter(names.UNMASKED_RENDERER_WEBGL))
          : null,
      device_pixel_ratio: window.devicePixelRatio,
    };
  });
  const evidence = {
    schema_id: "cartulary.network_flow_graph_drawing_caps.v1",
    claim_posture: "informative_environment_specific",
    ...environment,
    viewport: page.viewportSize(),
    region: { width: rounded(box.width), height: rounded(box.height) },
    source_rows: edges,
    vertices,
    edges,
    exploration: {
      opening: explored,
      heap_used_before_bytes: before.heap_used_bytes,
      heap_used_after_bytes: after.heap_used_bytes,
      heap_held_bytes: after.heap_used_bytes - before.heap_used_bytes,
      dom_nodes_before: before.dom_nodes,
      dom_nodes_after: after.dom_nodes,
      drag: figures(dragSteps, dragged),
      zoom: figures(2 * wheelSteps, zoomed),
      selection: {
        press_to_named_ms: rounded(
          markAt(selection.marks, "selected") - pressedAt,
        ),
        press_to_drawn_ms: rounded(selected.ended - pressedAt),
        ...figures(1, selected),
      },
    },
  };
  await testInfo.attach("network-flow-graph-drawing-caps.json", {
    contentType: "application/json",
    body: Buffer.from(`${JSON.stringify(evidence, null, 2)}\n`),
  });

  // The same graph saved: the server builds its result, and the saved
  // result viewer arranges and draws it as a result of its own.
  await page.getByTestId(networkAnalysisTestId("graph-surface-saved")).click();
  await expect(region).toHaveCount(0);
  const panel = page.getByTestId(networkAnalysisTestId("saved-graphs"));
  await panel.getByTestId(networkAnalysisTestId("saved-graph-create")).click();
  await page
    .getByTestId(networkAnalysisTestId("saved-graph-name"))
    .fill("Saved graph at the caps");
  await forget(page);
  const built = page.waitForResponse(
    (r) =>
      r.request().method() === "GET" &&
      savedResultRoute.test(r.url()) &&
      r.status() === 200,
    { timeout: 420_000 },
  );
  await page.getByRole("button", { name: "Save graph" }).click();
  await built;
  await expect(region).toBeVisible({ timeout: 180_000 });
  const reopened = await opening(page, savedResultRoute, runs);
  expect(runs).toHaveLength(2);
  expect(await describedAs(page)).toBe(
    `${vertices} vertices and ${edges} edges drawn. Lists holds the same objects.`,
  );
  expect((await drawnShapes(page)).length).toBeGreaterThan(0);
  await testInfo.attach("saved-graph-drawing-at-caps.png", {
    contentType: "image/png",
    body: await region.screenshot({ animations: "disabled" }),
  });
  await testInfo.attach("network-flow-saved-graph-drawing-caps.json", {
    contentType: "application/json",
    body: Buffer.from(
      `${JSON.stringify(
        {
          schema_id: "cartulary.network_flow_saved_graph_drawing_caps.v1",
          claim_posture: "informative_environment_specific",
          ...environment,
          vertices,
          edges,
          // The press is on Save graph, so the wait holds the build.
          opening: reopened,
          heap_used_bytes: (await held(session)).heap_used_bytes,
        },
        null,
        2,
      )}\n`,
    ),
  });
});
