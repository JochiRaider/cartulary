import { readFile } from "node:fs/promises";
import { createRequire, stripTypeScriptTypes } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";

import {
  type Browser,
  type BrowserContext,
  chromium,
  type Page,
} from "playwright-chromium";
import { afterAll, beforeAll, describe, expect, it } from "vitest";
import {
  deckFontAsset,
  deckFontBase,
} from "../test-support/deck-font-files.ts";
import {
  editKinds,
  editProblems,
  sampleEdit,
  sampleFlowcharts,
} from "../test-support/flowchart-samples.ts";
import { ink, paper, slideText, tint } from "./colors.ts";
import type { DiagramResult, MermaidEngine } from "./diagram.ts";
import { editFlowchart, type FlowchartEdit } from "./flowchart-edit.ts";
import { purifiedLabel } from "./flowchart-label.ts";
import { firstDisagreement } from "./flowchart-model.ts";
import {
  arrowColorStyles,
  arrowColors,
  boxColorStyles,
  boxColors,
} from "./flowchart-palette.ts";
import {
  type Flowchart,
  type FlowchartModel,
  readFlowchart,
} from "./flowchart-text.ts";
import { htmlReferences } from "./generated/html-named-references.ts";
import type { MermaidLayoutParts } from "./layout.ts";

// The kit runs in a Chromium page as the builder runs it: its modules with
// their types stripped, the pinned Mermaid build and its layout parts, and
// the deck fonts declared on the page. Every request the page makes is
// answered here; anything else is recorded and refused.
const origin = "http://slide-kit.test";
const kitDirectory = path.dirname(fileURLToPath(import.meta.url));
const mermaidEntry = createRequire(import.meta.url).resolve(
  "mermaid/dist/mermaid.esm.mjs",
);
const mermaidDirectory = path.dirname(mermaidEntry);

const page = `<!doctype html>
<html><head><meta charset="utf-8"><title>Slide kit</title></head><body>
<script type="module">
import mermaid from "/mermaid/mermaid.esm.mjs";
import { purify } from "/mermaid/chunks/mermaid.esm/chunk-DLUCIBNR.mjs";
import * as common from "/mermaid/chunks/mermaid.esm/chunk-WA6RL3DZ.mjs";
import * as dagre from "/mermaid/chunks/mermaid.esm/dagre-WMVPSHVI.mjs";
import * as deckIcons from "/kit/deck-icons.ts";
import * as diagram from "/kit/diagram.ts";
import * as flowModel from "/kit/flowchart-model.ts";
import * as profile from "/kit/mermaid-profile.ts";
import * as fonts from "/kit/fonts.ts";
// The drawer registers the deck icon list; the helpers that draw with
// Mermaid alone need it too.
mermaid.registerIconPacks([deckIcons.deckIconPack()]);
globalThis.kit = {
  purify,
  mermaid,
  layout: {
    clusterDb: common.clusterDb,
    createCommonLayoutRenderer: common.createCommonLayoutRenderer,
    sortNodesByHierarchy: common.sortNodesByHierarchy,
    measureDagreLayout: dagre.measureDagreLayout,
    prepareLayoutForDagre: dagre.prepareLayoutForDagre,
    runDagreLayoutCore: dagre.runDagreLayoutCore,
  },
  diagram,
  flowModel,
  profile,
};
await fonts.installDeckFonts(document, { kind: "url", base: "${deckFontBase}" });
document.body.dataset.ready = "true";
</script>
</body></html>`;

interface KitGlobal {
  kit: {
    purify: { sanitize(text: string): string };
    mermaid: MermaidEngine;
    layout: MermaidLayoutParts;
    diagram: typeof import("./diagram.ts");
    flowModel: typeof import("./flowchart-model.ts");
    profile: typeof import("./mermaid-profile.ts");
  };
}

async function asset(
  pathname: string,
): Promise<{ type: string; body: string | Buffer } | null> {
  if (pathname === "/") return { type: "text/html; charset=utf-8", body: page };
  const font = await deckFontAsset(pathname);
  if (font) return font;
  const kit = /^\/kit\/((?:generated\/)?[a-z-]+)\.ts$/.exec(pathname);
  if (kit?.[1] && !kit[1].endsWith(".test")) {
    const source = await readFile(
      //cartulary:reads packages/slide-kit/src
      path.join(kitDirectory, `${kit[1]}.ts`),
      "utf8",
    );
    return {
      type: "text/javascript; charset=utf-8",
      body: stripTypeScriptTypes(source),
    };
  }
  const vendor =
    /^\/mermaid\/(mermaid\.esm\.mjs|chunks\/mermaid\.esm\/[A-Za-z0-9_-]+\.mjs)$/.exec(
      pathname,
    );
  if (vendor?.[1])
    return {
      type: "text/javascript; charset=utf-8",
      body: await readFile(path.join(mermaidDirectory, vendor[1])),
    };
  return null;
}

let browser: Browser;
beforeAll(async () => {
  browser = await chromium.launch();
});
afterAll(async () => {
  await browser?.close();
});

async function openKit(): Promise<{
  page: Page;
  context: BrowserContext;
  outside: string[];
}> {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 720 },
    serviceWorkers: "block",
  });
  const outside: string[] = [];
  await context.route("**/*", async (route) => {
    const url = new URL(route.request().url());
    const found = url.origin === origin ? await asset(url.pathname) : null;
    if (!found) {
      outside.push(url.href);
      return route.abort("blockedbyclient");
    }
    return route.fulfill({
      status: 200,
      contentType: found.type,
      body: found.body,
    });
  });
  const opened = await context.newPage();
  const errors: string[] = [];
  opened.on("pageerror", (error) => errors.push(error.message));
  await opened.goto(`${origin}/`);
  await opened.waitForFunction(() => document.body.dataset.ready === "true");
  expect(errors).toEqual([]);
  return { page: opened, context, outside };
}

type Parsed =
  | { readonly model: FlowchartModel; readonly styles: string[] }
  | { readonly error: string };

// Mermaid's own model of each text, as the builder reduces it in the
// diagram frame, and each arrow's linkStyle styles.
function mermaidModels(
  page: Page,
  texts: readonly string[],
): Promise<Parsed[]> {
  return page.evaluate(async (list) => {
    const { kit } = globalThis as unknown as KitGlobal;
    const out: Parsed[] = [];
    for (const text of list) {
      kit.mermaid.initialize(kit.profile.deckMermaidProfile());
      try {
        const { db } = await kit.mermaid.mermaidAPI.getDiagramFromText(text);
        const edges = (db as { getEdges(): { style?: string[] }[] }).getEdges();
        out.push({
          model: kit.flowModel.flowchartModelFromDB(db),
          styles: edges.map((edge) => (edge.style ?? []).join(";")),
        });
      } catch (error) {
        out.push({ error: String(error) });
      }
    }
    return out;
  }, texts);
}

interface DrawnLabels {
  readonly boxes: Record<string, string[] | null>;
  readonly arrows: (string[] | null)[];
  readonly groups: Record<string, string[] | null>;
}

// The lines Mermaid draws in each box, on each arrow and over each group;
// null where Mermaid's layout cannot draw the chart at all.
function drawnLabels(
  page: Page,
  texts: readonly string[],
): Promise<(DrawnLabels | null)[]> {
  return page.evaluate(async (list) => {
    const { kit } = globalThis as unknown as KitGlobal;
    interface LabelDB {
      getVertices(): Map<string, { domId: string }>;
      getEdges(): { id: string }[];
      getSubGraphs(): { id: string }[];
    }
    const out: (DrawnLabels | null)[] = [];
    for (const [index, text] of list.entries()) {
      kit.mermaid.initialize(kit.profile.deckMermaidProfile());
      const renderID = `flow-${index}`;
      const db = (await kit.mermaid.mermaidAPI.getDiagramFromText(text))
        .db as LabelDB;
      const holder = document.createElement("div");
      try {
        holder.innerHTML = (await kit.mermaid.render(renderID, text)).svg;
      } catch {
        out.push(null);
        continue;
      }
      const find = (selector: string, name: string, value: string) =>
        [...holder.querySelectorAll(selector)].find(
          (element) => element.getAttribute(name) === value,
        );
      const rows = (element: Element | undefined) =>
        element
          ? [...element.querySelectorAll("tspan.text-outer-tspan")].map(
              (row) => row.textContent ?? "",
            )
          : null;
      out.push({
        boxes: Object.fromEntries(
          [...db.getVertices()].map(([id, vertex]) => [
            id,
            rows(
              find("g.node, g.icon-shape", "id", `${renderID}-${vertex.domId}`),
            ),
          ]),
        ),
        arrows: db
          .getEdges()
          .map((edge) => rows(find("g.edgeLabel g.label", "data-id", edge.id))),
        groups: Object.fromEntries(
          db
            .getSubGraphs()
            .map((group) => [
              group.id,
              rows(
                find(
                  "g.cluster",
                  "id",
                  `${renderID}-${group.id}`,
                )?.querySelector(".cluster-label") ?? undefined,
              ),
            ]),
        ),
      });
    }
    return out;
  }, texts);
}

interface Paint {
  readonly tag: string;
  readonly fill: string | null;
  readonly stroke: string | null;
  readonly dash: string | null;
  readonly text: string;
}

// Each text's drawing as the deck converts it, and every drawn element's
// paint there.
function drawnPaint(
  page: Page,
  texts: readonly string[],
): Promise<{ svg: string; paint: Paint[] }[]> {
  return page.evaluate(async (list) => {
    const { kit } = globalThis as unknown as KitGlobal;
    const drawer = kit.diagram.createDiagramDrawer(
      document,
      kit.mermaid,
      kit.layout,
    );
    const out: { svg: string; paint: Paint[] }[] = [];
    for (const [index, text] of list.entries()) {
      const result: DiagramResult = await drawer.draw(
        {
          mermaid: text,
          positions: [],
          reveals: [],
          dimmed_boxes: [],
          marks: [],
        },
        `paint-${index}`,
      );
      if (!result.ok) throw new Error(result.fault.reason);
      const svg = result.svgs[0] ?? "";
      const parsed = new DOMParser().parseFromString(svg, "image/svg+xml");
      out.push({
        svg,
        paint: [
          ...parsed.querySelectorAll("rect, path, polygon, circle, text"),
        ].map((element) => ({
          tag: element.localName,
          fill: element.getAttribute("fill"),
          stroke: element.getAttribute("stroke"),
          dash: element.getAttribute("stroke-dasharray"),
          text: element.localName === "text" ? (element.textContent ?? "") : "",
        })),
      });
    }
    return out;
  }, texts);
}

// Each text's misread line as the drawer gives it with places, or the
// fault's reason; and, last, the line `misreadLine` names for the first
// text against Mermaid's parse of the second.
function drawnMisreadLines(
  page: Page,
  texts: readonly string[],
  against: readonly [string, string],
): Promise<(number | null | string)[]> {
  return page.evaluate(
    async ({ list, pair }) => {
      const { kit } = globalThis as unknown as KitGlobal;
      const drawer = kit.diagram.createDiagramDrawer(
        document,
        kit.mermaid,
        kit.layout,
      );
      const out: (number | null | string)[] = [];
      for (const [index, text] of list.entries()) {
        const body = {
          mermaid: text,
          positions: [],
          reveals: [],
          dimmed_boxes: [],
          marks: [],
        };
        const result: DiagramResult = await drawer.draw(
          body,
          `misread-${index}`,
          { places: true },
        );
        out.push(result.ok ? result.misreadLine : result.fault.reason);
        // Without places nothing is compared.
        const plain: DiagramResult = await drawer.draw(body, `plain-${index}`);
        if (plain.ok && plain.misreadLine !== null) out.push("compared");
      }
      kit.mermaid.initialize(kit.profile.deckMermaidProfile());
      const { db } = await kit.mermaid.mermaidAPI.getDiagramFromText(pair[1]);
      out.push(kit.flowModel.misreadLine(pair[0], db));
      return out;
    },
    { list: texts, pair: against },
  );
}

function read(text: string): Flowchart {
  const reading = readFlowchart(text);
  if (!reading.ok)
    throw new Error(
      `unread at line ${reading.line}: ${reading.reason}\n${text}`,
    );
  return reading.chart;
}

// Whether drawn rows are the label's lines, each wrapped at spaces into
// one or more rows. Mermaid draws no label for an arrow without one.
function wrapsTo(label: string, rows: readonly string[] | null): boolean {
  if (rows === null) return label === "";
  let at = 0;
  for (const line of label.split("\n")) {
    let joined = rows[at] ?? "";
    at += 1;
    while (joined !== line && at < rows.length && line.startsWith(`${joined} `))
      joined += ` ${rows[at++]}`;
    if (joined !== line) return false;
  }
  return at === rows.length || (label === "" && rows.length <= 1);
}

const styled = (styles: readonly string[]) =>
  Object.fromEntries(
    styles.map((style) => style.split(":") as [string, string]),
  );

// Box colors, arrow colors and their palette classes, applied by edits.
function paletteChart(): string {
  let text = "flowchart LR\n";
  const edit = (change: FlowchartEdit) => {
    text = editFlowchart(read(text), change);
  };
  for (const color of boxColors)
    edit({
      kind: "add_box",
      id: `b_${color}`,
      label: `Box ${color}`,
      shape: "square",
      color,
    });
  arrowColors.forEach((color, index) => {
    edit({
      kind: "add_arrow",
      id: `a_${color}`,
      from: `b_${boxColors[index]}`,
      to: `b_${boxColors[index + 1]}`,
      label: "",
      line: "solid",
      head: "arrow",
    });
    edit({ kind: "set_arrow_color", arrow: index, color });
  });
  return text;
}

// The incident map as an analyst writes it with the deck's palette classes.
const handWrittenMap = `flowchart TB
  subgraph out[Outside]
    ATT([Attacker]):::navy
    C2[(Command server)]:::navy
  end
  subgraph users[User network]
    WS207[WS-207<br>a.lee]:::dashed
    WS114[WS-114<br>j.doe]:::red
    WS310[WS-310<br>m.ray]:::grey
  end
  subgraph servers[Servers]
    DC[(DC-01)]:::red
    FS[FS-02<br>shares]:::grey
    BK[(Backup)]
  end
  SOC{{SOC and IT}}:::blue
  ATT e1@-->|1| WS207
  ATT e2@-->|2| WS114
  WS114 e3@==>|3| C2
  C2 e4@-.->|4| WS114
  WS114 e5@-->|5| DC
  DC e6@-->|6| FS
  DC e7@-.->|7| BK
  WS114 e8@-->|8| WS310
  SOC e9@-.->|9| WS114
  SOC e10@-.->|10| DC
  SOC e11@-->|11| BK
  classDef navy ${boxColorStyles("navy").join(",")}
  classDef dashed ${boxColorStyles("dashed").join(",")}
  classDef red ${boxColorStyles("red").join(",")}
  classDef grey ${boxColorStyles("grey").join(",")}
  classDef blue ${boxColorStyles("blue").join(",")}
  classDef red_line ${arrowColorStyles("red").join(",")}
  class e5,e8,e10,e11 red_line
`;

// The same map, built from a blank chart by the editor's edits alone.
function editedMap(): string {
  let text = "flowchart TB\n";
  const edit = (change: FlowchartEdit) => {
    text = editFlowchart(read(text), change);
  };
  const box = (
    id: string,
    label: string,
    shape: "square" | "stadium" | "cylinder" | "hexagon",
    group: string | null,
    color: (typeof boxColors)[number] | null,
  ) => edit({ kind: "add_box", id, label, shape, group, color });
  edit({ kind: "add_group", id: "out", title: "Outside", boxes: [] });
  box("ATT", "Attacker", "stadium", "out", "navy");
  box("C2", "Command server", "cylinder", "out", "navy");
  edit({ kind: "add_group", id: "users", title: "User network", boxes: [] });
  box("WS207", "WS-207\na.lee", "square", "users", "dashed");
  box("WS114", "WS-114\nj.doe", "square", "users", "red");
  box("WS310", "WS-310\nm.ray", "square", "users", "grey");
  box("DC", "DC-01", "cylinder", null, "red");
  box("FS", "FS-02\nshares", "square", null, "grey");
  box("BK", "Backup", "cylinder", null, null);
  edit({
    kind: "add_group",
    id: "servers",
    title: "Servers",
    boxes: ["DC", "FS", "BK"],
  });
  box("SOC", "SOC and IT", "hexagon", null, "blue");
  const arrows: readonly [string, string, "solid" | "thick" | "dotted"][] = [
    ["ATT", "WS207", "solid"],
    ["ATT", "WS114", "solid"],
    ["WS114", "C2", "thick"],
    ["C2", "WS114", "dotted"],
    ["WS114", "DC", "solid"],
    ["DC", "FS", "solid"],
    ["DC", "BK", "dotted"],
    ["WS114", "WS310", "solid"],
    ["SOC", "WS114", "dotted"],
    ["SOC", "DC", "dotted"],
    ["SOC", "BK", "solid"],
  ];
  for (const [index, [from, to, line]] of arrows.entries())
    edit({
      kind: "add_arrow",
      id: `e${index + 1}`,
      from,
      to,
      label: `${index + 1}`,
      line,
      head: "arrow",
    });
  for (const arrow of [4, 7, 9, 10])
    edit({ kind: "set_arrow_color", arrow, color: "red" });
  return text;
}

describe("slide kit flowchart editing in Chromium", () => {
  it("reads 300 generated flowcharts as Mermaid does: boxes, labels, shapes, groups, arrows, IDs, classes and direction, and draws the labels it read", async () => {
    const { page, context, outside } = await openKit();
    try {
      const texts = sampleFlowcharts(300, 7);
      const charts = texts.map(read);
      const parsed = await mermaidModels(page, texts);
      const disagreements = parsed.flatMap((found, index) => {
        if ("error" in found) return [`${index}: ${found.error}`];
        const line = firstDisagreement(charts[index] as Flowchart, found.model);
        return line === null ? [] : [`${index}: line ${line}\n${texts[index]}`];
      });
      expect(disagreements.slice(0, 3)).toEqual([]);
      // The drawer makes the same comparison for the builder's frame: no
      // misread line for charts the reader reads as Mermaid does, the
      // reader's line for one it leaves out, and the first line that
      // differs from another text's parse.
      expect(
        await drawnMisreadLines(
          page,
          [...texts.slice(0, 4), 'flowchart LR\n  a@{ label: "x" } --> b\n'],
          [
            "flowchart LR\n  a --> b\n  b --> c\n",
            "flowchart LR\n  a --> b\n  b --> d\n",
          ],
        ),
      ).toEqual([null, null, null, null, 2, 3]);
      // The labels Mermaid draws, not only those its model holds.
      const drawn = await drawnLabels(page, texts);
      expect(drawn.filter((labels) => labels === null)).toHaveLength(0);
      const misdrawn = drawn.flatMap((labels, index) => {
        if (labels === null) return [];
        const chart = charts[index] as Flowchart;
        const wrong = [
          ...chart.boxes
            .filter(
              (box) =>
                JSON.stringify(labels.boxes[box.id]) !==
                JSON.stringify(box.label.split("\n")),
            )
            .map(
              (box) =>
                `box ${box.id}: ${JSON.stringify([box.label, labels.boxes[box.id]])}`,
            ),
          ...chart.arrows
            .filter(
              (arrow) =>
                !wrapsTo(arrow.label, labels.arrows[arrow.index] ?? null),
            )
            .map(
              (arrow) =>
                `arrow ${arrow.index}: ${JSON.stringify([arrow.label, labels.arrows[arrow.index]])}`,
            ),
          ...chart.groups
            .filter(
              (group) => !wrapsTo(group.title, labels.groups[group.id] ?? null),
            )
            .map(
              (group) =>
                `group ${group.id}: ${JSON.stringify([group.title, labels.groups[group.id]])}`,
            ),
        ];
        return wrong.length === 0
          ? []
          : [`${index}: ${wrong.join("; ")}\n${texts[index]}`];
      });
      expect(misdrawn.slice(0, 3)).toEqual([]);
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  }, 180_000);

  it("matches the pinned HTML sanitizer for every named reference and draws each label kind", async () => {
    const { page, context, outside } = await openKit();
    try {
      const names = Object.keys(htmlReferences).filter((name) =>
        name.endsWith(";"),
      );
      expect(names).toHaveLength(2125);
      expect(Object.keys(htmlReferences)).toHaveLength(2231);
      const cases = names.flatMap((name) => [
        "x&" + name + "<br>z",
        "x&" + name.slice(0, -1) + "<br>z",
      ]);
      const actual = await page.evaluate((texts) => {
        const { kit } = globalThis as unknown as KitGlobal;
        return texts.map((text) => kit.purify.sanitize(text));
      }, cases);
      expect(
        cases.filter((text, i) => purifiedLabel(text) !== actual[i]),
      ).toEqual([]);
      const text =
        'flowchart TD\nsubgraph G["Group &copy;<br>zone"]\nA["x&nbsp;<br>y"] -->|"a&rarr;<br>b"| B[R&notes<br>x]\nend';
      const chart = read(text);
      const [drawn] = await drawnLabels(page, [text]);
      expect(drawn).toBeTruthy();
      for (const box of chart.boxes)
        expect(drawn?.boxes[box.id]).toEqual(box.label.split("\n"));
      expect(drawn?.arrows[0]).toEqual(chart.arrows[0]?.label?.split("\n"));
      expect(drawn?.groups.G).toEqual(chart.groups[0]?.title.split("\n"));
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  });

  it("makes each edit kind's intended change in Mermaid's own model, arrow styles included", async () => {
    const { page, context, outside } = await openKit();
    try {
      const texts = sampleFlowcharts(60, 11);
      const edits = texts.flatMap((text, index) => {
        const chart = read(text);
        return editKinds.flatMap((kind) => {
          const edit = sampleEdit(chart, kind, index);
          return edit
            ? [{ text, chart, edit, edited: editFlowchart(chart, edit) }]
            : [];
        });
      });
      expect(new Set(edits.map(({ edit }) => edit.kind))).toEqual(
        new Set(editKinds),
      );
      const before = await mermaidModels(page, texts);
      const after = await mermaidModels(
        page,
        edits.map(({ edited }) => edited),
      );
      const wrong = edits.flatMap(({ text, chart, edit, edited }, index) => {
        const was = before[texts.indexOf(text)] as Parsed;
        const now = after[index] as Parsed;
        if ("error" in was || "error" in now)
          return [
            `${JSON.stringify(edit)}: ${"error" in now ? now.error : ""}`,
          ];
        const reread = read(edited);
        const problems = [
          ...editProblems(
            chart,
            edit,
            now.model,
            new Set(Object.keys(reread.paletteClasses)),
            {
              before: was.styles,
              after: now.styles,
            },
          ),
          ...(firstDisagreement(reread, now.model) === null
            ? []
            : ["reader disagrees"]),
        ];
        return problems.length === 0
          ? []
          : [
              `${JSON.stringify(edit)}\n${problems.join("\n")}\n${text}\n=>\n${edited}`,
            ];
      });
      expect(wrong.slice(0, 3)).toEqual([]);
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  }, 120_000);

  it("draws palette box and arrow colors with the deck's ink and tints in the passive SVG", async () => {
    const { page, context, outside } = await openKit();
    try {
      const text = paletteChart();
      const chart = read(text);
      expect(chart.boxes.map((box) => box.color)).toEqual([...boxColors]);
      expect(chart.arrows.map((arrow) => arrow.color)).toEqual([
        ...arrowColors,
      ]);
      const [drawn] = await drawnPaint(page, [text]);
      const paint = drawn?.paint ?? [];
      for (const color of boxColors) {
        const styles = styled(boxColorStyles(color));
        expect(styles.fill).toBe(tint[color]);
        expect(styles.stroke).toBe(ink[color]);
        expect(
          paint.some(
            (found) =>
              found.tag === "rect" &&
              found.fill === tint[color] &&
              found.stroke === ink[color] &&
              (color === "dashed" ? found.dash === "4,3" : true),
          ),
        ).toBe(true);
        expect(paint.find((found) => found.text === `Box ${color}`)?.fill).toBe(
          color === "navy" ? paper : slideText,
        );
      }
      for (const color of arrowColors) {
        expect(styled(arrowColorStyles(color)).stroke).toBe(ink[color]);
        // The line and its head.
        expect(
          paint.some(
            (found) =>
              found.tag === "path" &&
              found.fill === "none" &&
              found.stroke === ink[color],
          ),
        ).toBe(true);
        expect(
          paint.some(
            (found) =>
              found.tag === "path" &&
              found.fill === ink[color] &&
              found.stroke === ink[color],
          ),
        ).toBe(true);
      }
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  });

  it("builds the incident map from a blank chart by edits alone and draws it as the hand-written map", async () => {
    const { page, context, outside } = await openKit();
    try {
      const edited = editedMap();
      const [hand, built] = await mermaidModels(page, [handWrittenMap, edited]);
      if (!hand || "error" in hand || !built || "error" in built)
        throw new Error("the map does not parse");
      expect(built.model).toEqual(hand.model);
      expect(firstDisagreement(read(edited), built.model)).toBeNull();
      expect(
        hand.model.groups.map((group) => [group.id, group.title, group.boxes]),
      ).toEqual([
        ["out", "Outside", ["ATT", "C2"]],
        ["users", "User network", ["WS207", "WS114", "WS310"]],
        ["servers", "Servers", ["DC", "FS", "BK"]],
      ]);
      const [handDrawing, builtDrawing] = await drawnPaint(page, [
        handWrittenMap,
        edited,
      ]);
      const paint = (found: Paint) =>
        `${found.tag} ${found.fill} ${found.stroke} ${found.dash} ${found.text}`;
      expect(builtDrawing?.paint.map(paint).sort()).toEqual(
        handDrawing?.paint.map(paint).sort(),
      );
      expect(builtDrawing?.svg).toBe(handDrawing?.svg);
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  });
});
