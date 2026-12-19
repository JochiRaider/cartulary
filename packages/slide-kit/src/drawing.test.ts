import { readFile } from "node:fs/promises";
import { createRequire, stripTypeScriptTypes } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { deflateSync } from "node:zlib";

import {
  type Browser,
  type BrowserContext,
  chromium,
  type Page,
} from "playwright-chromium";
import { afterAll, beforeAll, describe, expect, it } from "vitest";

import type { DiagramResult, MermaidEngine } from "./diagram.ts";
import type {
  Block,
  DiagramBody,
  ImageBlock,
  Slide,
  TextBlock,
} from "./document.ts";
import type { MermaidLayoutParts } from "./layout.ts";
import {
  deckSVGList,
  materializePassiveSVG,
  type PassiveSVGList,
  releaseSVGList,
} from "./passive-svg.ts";

// The kit runs in a Chromium page as the builder and the renderer run it:
// its modules with their types stripped, the pinned Mermaid build and its
// layout parts, and the deck fonts declared on the page. Every request the
// page makes is answered here; anything else is recorded and refused.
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
import * as common from "/mermaid/chunks/mermaid.esm/chunk-WA6RL3DZ.mjs";
import * as dagre from "/mermaid/chunks/mermaid.esm/dagre-WMVPSHVI.mjs";
import * as diagram from "/kit/diagram.ts";
import * as slide from "/kit/slide.ts";
import * as fonts from "/kit/fonts.ts";
globalThis.kit = {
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
  slide,
  fonts,
};
await fonts.installDeckFonts(document, { kind: "local" });
document.body.dataset.ready = "true";
</script>
</body></html>`;

interface KitGlobal {
  kit: {
    mermaid: MermaidEngine;
    layout: MermaidLayoutParts;
    diagram: typeof import("./diagram.ts");
    slide: typeof import("./slide.ts");
    fonts: typeof import("./fonts.ts");
  };
  ran?: boolean;
}

async function asset(
  pathname: string,
): Promise<{ type: string; body: string | Buffer } | null> {
  if (pathname === "/") return { type: "text/html; charset=utf-8", body: page };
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

async function drawDiagrams(
  page: Page,
  items: { id: string; body: DiagramBody }[],
): Promise<DiagramResult[]> {
  return page.evaluate(async (list) => {
    const { kit } = globalThis as unknown as KitGlobal;
    const drawer = kit.diagram.createDiagramDrawer(
      document,
      kit.mermaid,
      kit.layout,
    );
    const results: DiagramResult[] = [];
    for (const item of list)
      results.push(await drawer.draw(item.body, item.id));
    return results;
  }, items);
}

const diagram = (
  mermaid: string,
  rest: Partial<DiagramBody> = {},
): DiagramBody => ({
  mermaid,
  positions: [],
  reveals: [],
  dimmed_boxes: [],
  marks: [],
  ...rest,
});

// A PNG of the given size in one flat color.
function png(width: number, height: number): Buffer {
  const table = Array.from({ length: 256 }, (_, n) => {
    let c = n;
    for (let k = 0; k < 8; k += 1) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    return c >>> 0;
  });
  const crc = (bytes: Buffer) => {
    let c = 0xffffffff;
    for (const byte of bytes) c = (table[(c ^ byte) & 0xff] ?? 0) ^ (c >>> 8);
    return (c ^ 0xffffffff) >>> 0;
  };
  const chunk = (type: string, data: Buffer) => {
    const out = Buffer.alloc(12 + data.length);
    out.writeUInt32BE(data.length, 0);
    out.write(type, 4, "ascii");
    data.copy(out, 8);
    out.writeUInt32BE(crc(out.subarray(4, 8 + data.length)), 8 + data.length);
    return out;
  };
  const header = Buffer.alloc(13);
  header.writeUInt32BE(width, 0);
  header.writeUInt32BE(height, 4);
  header[8] = 8;
  header[9] = 2;
  const rows = Buffer.alloc((width * 3 + 1) * height, 0x5a);
  for (let y = 0; y < height; y += 1) rows[y * (width * 3 + 1)] = 0;
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", header),
    chunk("IDAT", deflateSync(rows)),
    chunk("IEND", Buffer.alloc(0)),
  ]);
}

describe("slide kit drawing in Chromium", () => {
  it("passive SVG keeps dashes, caps, joins, italics and sequence markers only with the deck list and refuses filters with both", async () => {
    // The release list is Reporting's, unchanged.
    expect(releaseSVGList).toEqual({
      strokeAttributes: [],
      fontStyles: [],
      zeroLengthMarkerPaths: false,
      fixedAngleMarkers: false,
    });
    const context = await browser.newContext();
    try {
      const page = await context.newPage();
      const convert = async (markup: string, list: PassiveSVGList) => {
        await page.setContent(`<!doctype html><body>${markup}</body>`);
        return page.evaluate(materializePassiveSVG, {
          selector: "body > svg",
          list,
        });
      };
      const svg = (content: string) =>
        `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 40" width="120" height="40">${content}</svg>`;
      const dashed = svg(
        '<line x1="0" y1="10" x2="100" y2="10" style="stroke: rgb(0, 0, 0); stroke-width: 2px; stroke-dasharray: 5 5; stroke-linecap: round; stroke-linejoin: bevel"/>',
      );
      const release = await convert(dashed, releaseSVGList);
      expect(release).not.toContain("stroke-dasharray");
      expect(release).not.toContain("stroke-linecap");
      expect(release.match(/<path /g)?.length).toBe(10);
      const deck = await convert(dashed, deckSVGList);
      expect(deck).toContain('stroke-dasharray="5,5"');
      expect(deck).toContain('stroke-dashoffset="0"');
      expect(deck).toContain('stroke-linecap="round"');
      expect(deck).toContain('stroke-linejoin="bevel"');
      expect(deck.match(/<line /g)?.length).toBe(1);

      const italic = svg(
        '<text x="0" y="20" style="font-style: italic">Said</text>',
      );
      expect(await convert(italic, releaseSVGList)).not.toContain("font-style");
      expect(await convert(italic, deckSVGList)).toContain(
        'font-style="italic"',
      );

      const marker = (orient: string, d: string) =>
        svg(
          `<defs><marker id="m" orient="${orient}" markerWidth="4" markerHeight="4" refX="2" refY="2" markerUnits="userSpaceOnUse"><circle cx="2" cy="2" r="2"/></marker></defs><path d="${d}" style="stroke: rgb(0, 0, 0); marker-end: url(#m)"/>`,
        );
      const zeroLength = marker("auto", "M10 10 L10 10");
      await expect(convert(zeroLength, releaseSVGList)).rejects.toThrow(
        "invalid_svg_marker_path",
      );
      expect(await convert(zeroLength, deckSVGList)).toContain("<circle");
      const fixedAngle = marker("90", "M0 10 L50 10");
      await expect(convert(fixedAngle, releaseSVGList)).rejects.toThrow(
        "unsupported_svg_marker",
      );
      expect(await convert(fixedAngle, deckSVGList)).toContain("rotate(90)");

      for (const effect of [
        '<rect width="10" height="10" style="filter: blur(1px)"/>',
        '<rect width="10" height="10" style="filter: drop-shadow(1px 1px 1px black)"/>',
      ])
        for (const list of [releaseSVGList, deckSVGList])
          await expect(convert(svg(effect), list)).rejects.toThrow(
            "unsupported_svg_effect",
          );
      for (const active of [
        '<a href="https://example.invalid/"><rect width="10" height="10"/></a>',
        '<rect width="10" height="10" onclick="1"/>',
        '<foreignObject width="10" height="10"><div>x</div></foreignObject>',
        '<image href="https://example.invalid/x.png" width="10" height="10"/>',
      ])
        await expect(convert(svg(active), deckSVGList)).rejects.toThrow();
    } finally {
      await context.close();
    }
  });

  it("draws the five allowed diagram types and refuses other types and Table 9-A constructs before any request leaves the page", async () => {
    const { page, context, outside } = await openKit();
    try {
      const failure = await page.evaluate(async (body) => {
        const { kit } = globalThis as unknown as KitGlobal;
        const engine = {
          ...kit.mermaid,
          render: async () => {
            throw new Error("layout failed after parsing");
          },
        };
        return kit.diagram
          .createDiagramDrawer(document, engine, kit.layout)
          .draw(body, "forced-failure");
      }, diagram("flowchart TD\nA-->B"));
      expect(failure).toEqual({
        ok: false,
        fault: { reason: "diagram_layout_failed", construct: null },
      });
      const hierarchy = [
        "flowchart TD\nsubgraph G\ndirection LR\nA-->G\nend",
        "flowchart TD\nsubgraph G\nA-->G\nend",
        "flowchart TD\nsubgraph G\nA\nend\nsubgraph H\nB\nend\nG-->H",
        "flowchart TD\nsubgraph G\ndirection LR\nsubgraph H\ndirection TB\nA-->B\nend\nB-->C\nend",
        "flowchart TD\nsubgraph G\ndirection LR\nA-->B\nend\nsubgraph H\ndirection TB\nC-->D\nend\nA-->D",
      ];
      const results = await drawDiagrams(
        page,
        hierarchy.map((text, i) => ({
          id: "hierarchy-" + i,
          body: diagram(text),
        })),
      );
      expect(results.filter((result) => !result.ok)).toEqual([]);
      const allowed = [
        "flowchart LR\n  A[Start] --> B{Choice}\n  B -->|yes| C([Done])\n  B -.->|no| A",
        "sequenceDiagram\n  autonumber\n  actor Attacker\n  participant VPN as VPN gateway\n  Attacker->>VPN: Login attempt\n  VPN-->>Attacker: Denied\n  Note over Attacker,VPN: Spray fails",
        "gantt\n  dateFormat YYYY-MM-DD\n  axisFormat %d %b\n  section VPN\n  Stolen session :crit, s1, 2026-11-03, 1d\n  section Response\n  Cleanup :active, after s1, 2d",
        "timeline\n  title Week one\n  3 Nov : Phishing : Session stolen\n  4 Nov : Hash reused",
        "stateDiagram-v2\n  [*] --> Open\n  Open --> Contained : isolate\n  Contained --> [*]\n  note right of Open : Under watch",
      ];
      const drawn = await drawDiagrams(
        page,
        allowed.map((text, index) => ({
          id: `allowed-${index}`,
          body: diagram(text),
        })),
      );
      expect(
        drawn.map((result) => (result.ok ? result.type : result.fault)),
      ).toEqual(["flowchart", "sequence", "gantt", "timeline", "state"]);
      for (const result of drawn) {
        if (!result.ok) throw new Error("diagram refused");
        expect(result.svgs).toHaveLength(1);
        const svg = result.svgs[0] ?? "";
        expect(svg.startsWith("<svg ")).toBe(true);
        for (const active of [
          "<foreignObject",
          "href",
          "<script",
          "<image",
          "<a ",
          "filter",
          "url(",
        ])
          expect(svg).not.toContain(active);
      }
      const refused = await drawDiagrams(page, [
        { id: "other-0", body: diagram('pie\n  "A" : 1') },
        { id: "other-1", body: diagram("classDiagram\n  class A") },
        { id: "other-2", body: diagram("mindmap\n  root") },
        { id: "other-3", body: diagram("not a diagram at all") },
        { id: "bad-0", body: diagram("flowchart LR\n  A -->|") },
        {
          id: "construct-0",
          body: diagram(
            '%%{init: {"securityLevel": "loose"}}%%\nflowchart LR\n  A --> B',
          ),
        },
        {
          id: "construct-1",
          body: diagram(
            'flowchart LR\n  A --> B\n  click A href "https://example.invalid/"',
          ),
        },
        {
          id: "construct-2",
          body: diagram(
            'flowchart LR\n  A@{ img: "https://example.invalid/x.png", label: "Photo" } --> B',
          ),
        },
        {
          id: "construct-3",
          body: diagram(
            'flowchart LR\n  A@{ icon: "fa:fa-user", label: "User" } --> B',
          ),
        },
        {
          id: "construct-4",
          body: diagram(
            'sequenceDiagram\n  participant A\n  properties A: {"icon": "https://example.invalid/i.svg"}\n  A->>A: hi',
          ),
        },
      ]);
      expect(
        refused.map((result) => (result.ok ? result.type : result.fault)),
      ).toEqual([
        { reason: "diagram_type_unsupported", construct: null },
        { reason: "diagram_type_unsupported", construct: null },
        { reason: "diagram_type_unsupported", construct: null },
        { reason: "diagram_type_unsupported", construct: null },
        { reason: "diagram_unparsable", construct: null },
        { reason: "diagram_construct_refused", construct: "directive" },
        { reason: "diagram_construct_refused", construct: "href" },
        { reason: "diagram_construct_refused", construct: "img" },
        { reason: "diagram_construct_refused", construct: "icon" },
        { reason: "diagram_construct_refused", construct: "icon" },
      ]);
      // Nothing reached Mermaid's drawing: no request left the page.
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  });

  it("breaks a box label only where the analyst typed <br> and keeps an address on an arrow whole, so addresses and host names print whole", async () => {
    const { page, context, outside } = await openKit();
    try {
      const drawn = await drawDiagrams(page, [
        {
          id: "labels-flow",
          body: diagram(
            'flowchart LR\n  A["WIN-FILESRV01.corp.example.com"] -->|192.168.10.24| B[Workstation]\n  B --> C["Domain<br>controller"]\n  C --> D[Two accounts opened the phishing link and one entered a password]',
          ),
        },
        {
          id: "labels-state",
          body: diagram(
            'stateDiagram-v2\n  state "WIN-FILESRV01.corp.example.com" as Server\n  state "Domain<br>controller" as DC\n  [*] --> Server\n  Server --> DC : 192.168.10.24\n  DC --> [*]',
          ),
        },
      ]);
      const svgs = drawn.map((result) => {
        if (!result.ok) throw new Error(`refused: ${JSON.stringify(result)}`);
        return result.svgs.at(-1) ?? "";
      });
      // Each label is one <text> whose child <tspan>s are its lines. Mermaid
      // wraps an arrow label at its own fixed 200 px, which an IPv4 address
      // at the deck's 23 px always fits.
      const labels = await page.evaluate(
        (list) =>
          list.map((svg) =>
            [
              ...new DOMParser()
                .parseFromString(svg, "image/svg+xml")
                .querySelectorAll("text"),
            ]
              .map((text) =>
                [...text.children]
                  .filter((line) => line.localName === "tspan")
                  .map((line) => line.textContent ?? ""),
              )
              .filter((lines) => lines.join("") !== "")
              .map((lines) => JSON.stringify(lines))
              .sort(),
          ),
        svgs,
      );
      expect(labels, JSON.stringify(labels)).toEqual([
        [
          ["192.168.10.24"],
          ["Domain", "controller"],
          ["Two accounts opened the phishing link and one entered a password"],
          ["WIN-FILESRV01.corp.example.com"],
          ["Workstation"],
        ]
          .map((lines) => JSON.stringify(lines))
          .sort(),
        [
          ["192.168.10.24"],
          ["Domain", "controller"],
          ["WIN-FILESRV01.corp.example.com"],
        ]
          .map((lines) => JSON.stringify(lines))
          .sort(),
      ]);
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  });

  it("draws a hand-placed flowchart to the same SVG bytes twice and keeps every box in place while reveals are hidden", async () => {
    const fixture = JSON.parse(
      await readFile(
        new URL(
          //cartulary:reads contracts/report-composition/fixtures/full-map.v2.json
          "../../../contracts/report-composition/fixtures/full-map.v2.json",
          import.meta.url,
        ),
        "utf8",
      ),
    ) as { slides: Slide[] };
    const block = fixture.slides
      .flatMap((slide) => slide.rows)
      .flatMap((row) => row.columns)
      .flatMap((column) => column.blocks)
      .find(
        (item): item is Extract<Block, { kind: "diagram" }> =>
          item.kind === "diagram",
      );
    if (!block) throw new Error("missing diagram");
    const drawings: string[][] = [];
    for (let attempt = 0; attempt < 2; attempt += 1) {
      const { page, context, outside } = await openKit();
      try {
        const automatic = { ...block.diagram, positions: [] };
        const [before, result, after] = await drawDiagrams(page, [
          { id: "placed", body: automatic },
          { id: "placed", body: block.diagram },
          { id: "placed", body: automatic },
        ]);
        expect(before?.ok).toBe(true);
        expect(after).toEqual(before);
        expect(result).not.toEqual(before);
        if (!result?.ok) throw new Error(`refused: ${JSON.stringify(result)}`);
        expect(result.revealSteps).toEqual(
          block.diagram.reveals.map((reveal) => reveal.step),
        );
        drawings.push([...result.svgs]);
        expect(outside).toEqual([]);
      } finally {
        await context.close();
      }
    }
    expect(drawings[1]).toEqual(drawings[0]);
    const svgs = drawings[0] ?? [];
    expect(svgs).toHaveLength(block.diagram.reveals.length + 1);
    const transforms = (svg: string) =>
      new Set(
        [...svg.matchAll(/transform="([^"]*)"/g)].map((match) => match[1]),
      );
    const viewBox = (svg: string) => /viewBox="([^"]*)"/.exec(svg)?.[1];
    const all = svgs.at(-1) ?? "";
    // Each placed box is drawn with its centre at the given point.
    for (const position of block.diagram.positions)
      expect(
        transforms(all).has(`translate(${position.x}, ${position.y})`),
        position.box,
      ).toBe(true);
    // Hidden boxes leave their space: every earlier step is part of the full
    // drawing, in the same view box.
    for (const earlier of svgs.slice(0, -1)) {
      expect(viewBox(earlier)).toBe(viewBox(all));
      expect(earlier.length).toBeLessThan(all.length);
      for (const transform of transforms(earlier))
        expect(transforms(all).has(transform)).toBe(true);
    }
  });

  it("fades dimmed boxes with every arrow they touch and every group they fill, and hides an arrow while either of its ends is hidden", async () => {
    const mermaid = [
      "flowchart LR",
      "  A[Alpha] --> B[Beta]",
      "  B --> C[Gamma]",
      "  subgraph G[Group]",
      "    C",
      "  end",
    ].join("\n");
    const { page, context, outside } = await openKit();
    try {
      const [dimmed, revealed] = await drawDiagrams(page, [
        { id: "dimmed", body: diagram(mermaid, { dimmed_boxes: ["C"] }) },
        {
          id: "revealed",
          body: diagram(mermaid, {
            reveals: [{ step: 1, boxes: ["C"], arrows: [] }],
          }),
        },
      ]);
      if (!dimmed?.ok || !revealed?.ok) throw new Error("refused");
      // For each drawing: the opacity every text and line is drawn with,
      // the product of its own and its ancestors' opacity attributes.
      const look = (svgs: readonly string[]) =>
        page.evaluate((list) => {
          const opacity = (element: Element | null): number =>
            element
              ? Number(element.getAttribute("opacity") ?? "1") *
                opacity(element.parentElement)
              : 1;
          return list.map((svg) => {
            const root = new DOMParser().parseFromString(
              svg,
              "image/svg+xml",
            ).documentElement;
            const texts = Object.fromEntries(
              [...root.querySelectorAll("text")].map((text) => [
                text.textContent?.trim() ?? "",
                opacity(text),
              ]),
            );
            const paths = [...root.querySelectorAll("path")];
            return {
              texts,
              lines: paths
                .filter((path) => path.getAttribute("fill") === "none")
                .map(opacity)
                .sort(),
              heads: paths
                .filter((path) => path.getAttribute("fill") !== "none")
                .map(opacity)
                .sort(),
            };
          });
        }, svgs);
      const [faded] = await look(dimmed.svgs);
      expect(faded?.texts).toEqual({
        Alpha: 1,
        Beta: 1,
        Gamma: 0.4,
        Group: 0.4,
      });
      // B --> C touches the dimmed box; A --> B does not.
      expect(faded?.lines).toEqual([0.4, 1]);
      expect(faded?.heads).toEqual([0.4, 1]);
      const [before, after] = await look(revealed.svgs);
      // Before step 1, C is hidden, so B --> C and the group it fills are too.
      expect(Object.keys(before?.texts ?? {}).sort()).toEqual([
        "Alpha",
        "Beta",
      ]);
      expect(before?.lines).toHaveLength(1);
      expect(Object.keys(after?.texts ?? {}).sort()).toEqual([
        "Alpha",
        "Beta",
        "Gamma",
        "Group",
      ]);
      expect(after?.lines).toHaveLength(2);
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  });

  it("draws slide text as characters so markup, template syntax and scripts run nothing", async () => {
    const { page, context, outside } = await openKit();
    let dialogs = 0;
    page.on("dialog", (dialog) => {
      dialogs += 1;
      void dialog.dismiss();
    });
    const hostile = [
      "<script>globalThis.ran = true; alert(1)</script>",
      '<img src="x" onerror="globalThis.ran = true">',
      "{{ globalThis.ran = true }}",
      '<Tweet id="1" /> <v-click>later</v-click> <style>*{display:none}</style>',
      "[link](javascript:globalThis.ran=true) https://example.invalid/",
    ];
    const markdown = [
      ...hostile,
      `- :badge[<b>1</b>]{.red} ${hostile[1]}`,
      `**${hostile[0]}** \`${hostile[2]}\``,
    ].join("\n");
    const slide: Slide = {
      slide_id: "s_hostile",
      title: hostile[3] ?? "",
      notes: "Speaker notes are never drawn",
      rows: [
        {
          height: null,
          columns: [
            {
              width: 6,
              blocks: [
                {
                  block_id: "b_text",
                  kind: "text",
                  step: 0,
                  dimmed: false,
                  height: null,
                  sources: [],
                  text: { markdown, size: "normal" },
                  diagram: null,
                  image: null,
                },
              ],
            },
            {
              width: 6,
              blocks: [
                {
                  block_id: "b_shot",
                  kind: "image",
                  step: 0,
                  dimmed: false,
                  height: null,
                  sources: [],
                  text: null,
                  diagram: null,
                  image: {
                    evidence_record_id: "evidence-1",
                    file_sha256: "0".repeat(64),
                    crop: null,
                    covers: [],
                    // A badge label is at most 16 scalar values.
                    badge: { label: "{{ x }}<b>1</b>", color: "red" },
                    alt: hostile[2] ?? "",
                    caption: hostile[0] ?? "",
                    marks: [
                      {
                        kind: "label",
                        step: 0,
                        color: "navy",
                        x: 10,
                        y: 10,
                        w: 300,
                        h: 0,
                        text: hostile[1] ?? "",
                      },
                    ],
                  },
                },
              ],
            },
          ],
        },
      ],
    };
    const bytes = png(400, 200).toString("base64");
    try {
      const drawn = await page.evaluate(
        async ({ value, image }) => {
          const global = globalThis as unknown as KitGlobal;
          const host = document.createElement("div");
          host.style.cssText =
            "position: absolute; left: 0; top: 0; width: 1280px; height: 720px;";
          document.body.appendChild(host);
          const root = host.attachShadow({ mode: "open" });
          const decoded = Uint8Array.from(atob(image), (character) =>
            character.charCodeAt(0),
          );
          const result = global.kit.slide.drawSlide(root, value, 0, {
            diagrams: new Map(),
            images: new Map([["b_shot", decoded]]),
          });
          await result.ready;
          await new Promise((resolve) =>
            requestAnimationFrame(() => setTimeout(resolve, 50)),
          );
          return {
            text: root.textContent ?? "",
            elements: [...root.querySelectorAll("*")].map(
              (element) => element.localName,
            ),
            // The picture's source and alternative text, and the marks layer's
            // size, aside.
            attributes: [...root.querySelectorAll("*")].flatMap((element) =>
              element
                .getAttributeNames()
                .filter(
                  (name) =>
                    !(
                      (element.localName === "img" &&
                        (name === "src" || name === "alt")) ||
                      (element.localName === "svg" &&
                        (name === "width" || name === "height"))
                    ),
                ),
            ),
            picture: [...root.querySelectorAll("img")].map((element) => ({
              alt: element.alt,
              blob: element.src.startsWith("blob:"),
            })),
            caption: root.querySelector(".caption")?.textContent ?? null,
            label: root.querySelector(".label")?.textContent ?? null,
            badges: [...root.querySelectorAll(".visual .badge")].map(
              (element) => element.textContent,
            ),
            ran: global.ran === true,
            visible:
              (root.querySelector(".text") as HTMLElement | null)
                ?.offsetHeight ?? 0,
          };
        },
        { value: slide, image: bytes },
      );
      expect(drawn.ran).toBe(false);
      expect(dialogs).toBe(0);
      expect(outside).toEqual([]);
      for (const line of hostile) expect(drawn.text).toContain(line);
      expect(drawn.text).toContain("<b>1</b>");
      expect(drawn.text).not.toContain("Speaker notes");
      // An image's alternative text, caption, badge and label are characters
      // too, and its one picture is the kit's own copy of the bytes.
      expect(drawn.picture).toEqual([{ alt: hostile[2], blob: true }]);
      expect(drawn.caption).toBe(hostile[0]);
      expect(drawn.label).toBe(hostile[1]);
      expect(drawn.badges).toEqual(["{{ x }}<b>1</b>"]);
      // Only the kit's elements; the one style element is the kit's own.
      expect(new Set(drawn.elements)).toEqual(
        new Set([
          "style",
          "div",
          "p",
          "br",
          "span",
          "strong",
          "code",
          "img",
          "svg",
        ]),
      );
      expect(drawn.elements.filter((name) => name === "style")).toHaveLength(1);
      // Only the kit's class names and layout styles: no handler, source or
      // address attribute.
      expect(new Set(drawn.attributes)).toEqual(new Set(["class", "style"]));
      expect(drawn.visible).toBeGreaterThan(0);
    } finally {
      await context.close();
    }
  });

  it("fits small text to the slide body across reveals without resizing short columns", async () => {
    const { page, context, outside } = await openKit();
    const block = (
      block_id: string,
      lines: number,
      step: number,
    ): TextBlock => ({
      block_id,
      kind: "text",
      step,
      dimmed: false,
      height: null,
      sources: [],
      text: {
        markdown: Array.from(
          { length: lines },
          (_, i) => `${i + 1}. Timed event`,
        ).join("\n"),
        size: "small",
      },
      diagram: null,
      image: null,
    });
    const slide: Slide = {
      slide_id: "s_key",
      title: "Event key",
      notes: "",
      rows: [
        {
          height: null,
          columns: [
            { width: 6, blocks: [block("short", 1, 0)] },
            { width: 6, blocks: [block("early", 15, 0), block("late", 15, 1)] },
          ],
        },
      ],
    };
    try {
      const looks = await page.evaluate(async (value) => {
        const global = globalThis as unknown as KitGlobal;
        const host = document.createElement("div");
        host.style.transform = "scale(0.5)";
        document.body.appendChild(host);
        const root = host.attachShadow({ mode: "open" });
        const frames = [];
        for (const step of [0, 1]) {
          const drawn = global.kit.slide.drawSlide(root, value, step, {
            diagrams: new Map(),
            images: new Map(),
          });
          await drawn.ready;
          const body = root.querySelector(".body");
          if (!body) throw new Error("Missing slide body");
          frames.push(
            [...root.querySelectorAll(".text")].map((node) => ({
              size: Number.parseFloat(getComputedStyle(node).fontSize),
              fits:
                node.getBoundingClientRect().bottom <=
                body.getBoundingClientRect().bottom,
            })),
          );
          drawn.dispose();
        }
        host.remove();
        return frames;
      }, slide);
      expect(looks[0]).toEqual(looks[1]);
      const [short, early, late] = looks[0] ?? [];
      expect(short).toEqual({ size: 17, fits: true });
      expect(early?.size).toBeLessThan(17);
      expect(early?.size).toBeGreaterThanOrEqual(10);
      expect(early?.fits).toBe(true);
      expect(late).toEqual(early);
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  });

  it("fades a dimmed block to 40% with everything drawn on it and leaves the other blocks whole", async () => {
    const { page, context, outside } = await openKit();
    const block = (block_id: string, dimmed: boolean): TextBlock => ({
      block_id,
      kind: "text",
      step: 0,
      dimmed,
      height: null,
      sources: [],
      text: { markdown: block_id, size: "normal" },
      diagram: null,
      image: null,
    });
    const slide: Slide = {
      slide_id: "s_dim",
      title: "Dim",
      notes: "",
      rows: [
        {
          height: null,
          columns: [
            {
              width: 12,
              blocks: [block("b_kept", false), block("b_dimmed", true)],
            },
          ],
        },
      ],
    };
    try {
      const looks = await page.evaluate(async (value) => {
        const global = globalThis as unknown as KitGlobal;
        const host = document.createElement("div");
        document.body.appendChild(host);
        const root = host.attachShadow({ mode: "open" });
        const drawn = global.kit.slide.drawSlide(root, value, 0, {
          diagrams: new Map(),
          images: new Map(),
        });
        await drawn.ready;
        const result = [...root.querySelectorAll(".block")].map((element) => [
          element.textContent?.trim(),
          getComputedStyle(element).opacity,
        ]);
        drawn.dispose();
        host.remove();
        return result;
      }, slide);
      expect(looks).toEqual([
        ["b_kept", "1"],
        ["b_dimmed", "0.4"],
      ]);
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  });

  it("hides later blocks and marks without moving anything else and frames each picture in its own proportions", async () => {
    const { page, context, outside } = await openKit();
    const text = (
      block_id: string,
      step: number,
      markdown: string,
    ): TextBlock => ({
      block_id,
      kind: "text",
      step,
      dimmed: false,
      height: null,
      sources: [],
      text: { markdown, size: "normal" },
      diagram: null,
      image: null,
    });
    const picture: ImageBlock = {
      block_id: "b_shot",
      kind: "image",
      step: 0,
      dimmed: false,
      height: null,
      sources: [],
      text: null,
      diagram: null,
      image: {
        evidence_record_id: "evidence-1",
        file_sha256: "0".repeat(64),
        crop: null,
        covers: [],
        badge: { label: "5", color: "red" },
        alt: "Alert export",
        caption: "Endpoint alert export",
        marks: [
          {
            kind: "box",
            step: 0,
            color: "red",
            x: 100,
            y: 100,
            w: 400,
            h: 100,
            text: "",
          },
          {
            kind: "label",
            step: 1,
            color: "navy",
            x: 600,
            y: 200,
            w: 300,
            h: 0,
            text: "Shown on the click",
          },
        ],
      },
    };
    const slide: Slide = {
      slide_id: "s_steps",
      title: "Steps",
      notes: "",
      rows: [
        {
          height: null,
          columns: [
            {
              width: 6,
              blocks: [
                text("b_first", 0, "First"),
                text("b_later", 1, "Later\n- one\n- two"),
                text("b_last", 0, "Last"),
              ],
            },
            { width: 6, blocks: [picture] },
          ],
        },
      ],
    };
    try {
      const bytes = png(1600, 400).toString("base64");
      const states = await page.evaluate(
        async ({ value, image }) => {
          const global = globalThis as unknown as KitGlobal;
          const decoded = Uint8Array.from(atob(image), (character) =>
            character.charCodeAt(0),
          );
          const draw = async (step: number) => {
            const host = document.createElement("div");
            host.style.cssText =
              "position: absolute; left: 0; top: 0; width: 1280px; height: 720px;";
            document.body.appendChild(host);
            const root = host.attachShadow({ mode: "open" });
            const drawn = global.kit.slide.drawSlide(root, value, step, {
              diagrams: new Map(),
              images: new Map([["b_shot", decoded]]),
            });
            await drawn.ready;
            const box = (element: Element | null) => {
              const rect = element?.getBoundingClientRect();
              return rect ? [rect.x, rect.y, rect.width, rect.height] : null;
            };
            const state = {
              blocks: [...root.querySelectorAll(".block")].map((element) => ({
                box: box(element),
                visibility: getComputedStyle(element).visibility,
              })),
              image: box(root.querySelector("img")),
              caption: box(root.querySelector(".caption")),
              markBox: box(root.querySelector(".marks rect")),
              label: {
                box: box(root.querySelector(".label")),
                visibility: getComputedStyle(
                  root.querySelector(".label") as Element,
                ).visibility,
                text: root.querySelector(".label")?.textContent,
              },
            };
            drawn.dispose();
            host.remove();
            return state;
          };
          return [await draw(0), await draw(1)];
        },
        { value: slide, image: bytes },
      );
      const [first, second] = states;
      if (!first || !second) throw new Error("missing states");
      expect(first.blocks.map((block) => block.visibility)).toEqual([
        "visible",
        "hidden",
        "visible",
        "visible",
      ]);
      expect(second.blocks.map((block) => block.visibility)).toEqual([
        "visible",
        "visible",
        "visible",
        "visible",
      ]);
      // Nothing moves between steps.
      expect(second.blocks.map((block) => block.box)).toEqual(
        first.blocks.map((block) => block.box),
      );
      expect(second.image).toEqual(first.image);
      expect(second.markBox).toEqual(first.markBox);
      expect(second.label.box).toEqual(first.label.box);
      expect(first.label.visibility).toBe("hidden");
      expect(second.label.visibility).toBe("visible");
      expect(second.label.text).toBe("Shown on the click");
      // The picture keeps its 4:1 proportions, narrowed to its column, and
      // the caption sits under it.
      const [, imageTop, imageWidth, imageHeight] = first.image ?? [];
      if (imageTop === undefined || !imageWidth || !imageHeight)
        throw new Error("missing image");
      expect(imageWidth / imageHeight).toBeCloseTo(4, 2);
      expect(imageWidth).toBeLessThan(640);
      const captionTop = first.caption?.[1] ?? 0;
      expect(captionTop - (imageTop + imageHeight)).toBeGreaterThanOrEqual(0);
      expect(captionTop - (imageTop + imageHeight)).toBeLessThan(8);
      // A box mark keeps its place on the picture: 1600 pixels drawn at the
      // image's width.
      const scale = imageWidth / 1600;
      const [markX, markY, markWidth] = first.markBox ?? [];
      const [imageX] = first.image ?? [];
      expect(markX).toBeCloseTo((imageX ?? 0) + 100 * scale, 1);
      expect(markY).toBeCloseTo(imageTop + 100 * scale, 1);
      expect(markWidth).toBeCloseTo(400 * scale, 1);
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  });
});
