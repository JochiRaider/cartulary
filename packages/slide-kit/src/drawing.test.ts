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

import {
  type CodePiece,
  codeSamples,
  joinedPieces,
  pieceText,
  shapedCode,
} from "../test-support/code-samples.ts";
import {
  deckFontAsset,
  deckFontSource,
} from "../test-support/deck-font-files.ts";
import { drawnFaults, mermaidParts } from "../test-support/drawn-lines.ts";
import {
  badge,
  bold,
  bullets,
  cell,
  code,
  codeBlock,
  italic,
  numbered,
  paragraph,
  plain,
  strip,
  swatch,
  table,
} from "../test-support/text.ts";
import { type TokenKind, tokenKinds } from "./code-readers.ts";
import { codeFill, codeInk, ink, paper, slideText } from "./colors.ts";
import { deckIconGlyphs, deckIconNames } from "./deck-icons.ts";
import type { DiagramResult, MermaidEngine } from "./diagram.ts";
import {
  allowedDiagramType,
  diagramHeaders,
  diagramHeaderType,
  diagramTypes,
} from "./diagram-checks.ts";
import {
  type Block,
  type CodeLanguage,
  codeLanguages,
  type DiagramBlock,
  type DiagramBody,
  deckLimits,
  type ImageBlock,
  type Slide,
  type TextBlock,
  type TextNode,
} from "./document.ts";
import { drawnText } from "./drawn-text.ts";
import { boxColors, paletteClassDef } from "./flowchart-palette.ts";
import type { MermaidLayoutParts } from "./layout.ts";
import {
  deckSVGList,
  materializePassiveSVG,
  type PassiveSVGList,
  releaseSVGList,
} from "./passive-svg.ts";

// The kit runs in a Chromium page as the builder and the renderer run it:
// its modules with their types stripped, the pinned Mermaid build and its
// layout parts, and the deck fonts declared on the page from the vendored
// files. Every request the page makes is answered here; anything else is
// recorded and refused.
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
import * as text from "/kit/text.ts";
import * as fonts from "/kit/fonts.ts";
import * as profile from "/kit/mermaid-profile.ts";
import * as slideLayout from "/kit/layout.ts";
globalThis.kit = {
  mermaid,
  profile,
  slideLayout,
  layout: {
    createCommonLayoutRenderer: common.createCommonLayoutRenderer,
    prepareLayoutForDagre: dagre.prepareLayoutForDagre,
    runDagreLayoutCore: dagre.runDagreLayoutCore,
  },
  diagram,
  slide,
  text,
  fonts,
};
await fonts.installDeckFonts(document, ${deckFontSource});
document.body.dataset.ready = "true";
</script>
</body></html>`;

interface KitGlobal {
  kit: {
    mermaid: MermaidEngine;
    layout: MermaidLayoutParts;
    diagram: typeof import("./diagram.ts");
    slide: typeof import("./slide.ts");
    text: typeof import("./text.ts");
    fonts: typeof import("./fonts.ts");
    profile: typeof import("./mermaid-profile.ts");
    slideLayout: typeof import("./layout.ts");
  };
  ran?: boolean;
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
  // What the browser reported as an error: a thrown one, and one it logs
  // when it is handed something it cannot draw.
  errors: string[];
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
  opened.on("console", (message) => {
    if (message.type() === "error") errors.push(message.text());
  });
  await opened.goto(`${origin}/`);
  await opened.waitForFunction(() => document.body.dataset.ready === "true");
  expect(errors).toEqual([]);
  return { page: opened, context, outside, errors };
}

async function drawDiagrams(
  page: Page,
  items: { id: string; body: DiagramBody }[],
  options: { places?: boolean } = {},
): Promise<DiagramResult[]> {
  return page.evaluate(
    async ([list, options]) => {
      const { kit } = globalThis as unknown as KitGlobal;
      const drawer = kit.diagram.createDiagramDrawer(
        document,
        kit.mermaid,
        kit.layout,
      );
      const results: DiagramResult[] = [];
      for (const item of list)
        results.push(await drawer.draw(item.body, item.id, options));
      return results;
    },
    [items, options] as const,
  );
}

// What tells one chart series or pie slice from the next, in order.
const chartSeries = [
  ink.blue,
  ink.red,
  "#a45b9f",
  "#0f825e",
  "#8f0272",
  "#5e69e8",
];

// Every color the deck profile may draw. A box the analyst has not colored
// is light grey with a grey border and slide text; the other hues each say
// something: a note, a Gantt task's status, a Gantt marker, a chart series.
// Mermaid's own theme colors, lavender #ececff and #9370db among them, are
// not here.
const neutralFill = "#f4f4f5";
const deckDiagramColors: ReadonlySet<string> = new Set([
  ...chartSeries,
  slideText,
  paper,
  neutralFill,
  ink.grey,
  // Groups, lifelines and frame labels.
  "#f7f7f8",
  "#c9c9d1",
  "#a1a1aa",
  "#71717a",
  // Notes.
  "#fff7d6",
  "#a16207",
  // Gantt tasks by status, and the marker line.
  "#fde3c8",
  "#9a3412",
  "#431407",
  "#93c5fd",
  ink.blue,
  "#e4e4e7",
  "#fb9a84",
  "#7c2d12",
  ink.navy,
]);

// One drawing of each allowed type that uses every part the type colors by
// itself: box shapes, groups, notes, frames, each arrow head, task statuses,
// and more timeline sections than Mermaid's scale has hues. The timeline
// from top to bottom has a long title, a period whose name breaks into more
// lines than its event, and sections that end with their tallest period.
const colorSamples = [
  "flowchart LR\n  A[Rect] -->|label| B(Round)\n  B --> C{Decision}\n  C -->|yes| D[(Database)]\n  C -.->|no| E([Stadium])\n  subgraph zone[Internal network]\n    B\n    D\n    subgraph inner[DMZ]\n      F{{Hexagon}}\n    end\n  end\n  F ==> G[/Slanted/]\n  G --> H((Circle))\n  H --> I>Flag]\n  I --> J[[Subroutine]]\n  J --> K(((Double)))\n  K --x L[\\Back\\]\n  L --o M[/Trap\\]\n  M <--> A",
  "stateDiagram-v2\n  [*] --> Open\n  Open --> Contained : isolate\n  state Contained {\n    [*] --> Imaging\n    Imaging --> Rebuilt\n    --\n    [*] --> Reset\n  }\n  Contained --> pick\n  state pick <<choice>>\n  pick --> Closed : clean\n  pick --> Open : reinfected\n  state split <<fork>>\n  Closed --> split\n  split --> A1\n  split --> A2\n  state merge <<join>>\n  A1 --> merge\n  A2 --> merge\n  merge --> [*]\n  note right of Open : Under watch\n  Open : description line",
  "sequenceDiagram\n  autonumber\n  actor Attacker\n  participant VPN as VPN gateway\n  participant DC\n  box Internal\n  participant FS as File server\n  end\n  Attacker->>VPN: Login\n  activate VPN\n  VPN-->>Attacker: Denied\n  deactivate VPN\n  Note over Attacker,VPN: Spray fails\n  loop Every hour\n    VPN->>DC: Check\n  end\n  alt found\n    DC->>FS: Read\n  else not found\n    DC--xFS: Drop\n  end\n  opt maybe\n    FS-)DC: Async\n  end\n  par one\n    DC->>FS: A\n  and two\n    DC->>VPN: B\n  end\n  critical Must\n    DC->>FS: C\n  option Fail\n    DC->>FS: D\n  end\n  break stop\n    DC->>FS: E\n  end\n  DC-|\\FS: top half\n  DC-|/FS: bottom half\n  DC-\\\\FS: top stick\n  DC-//FS: bottom stick\n  DC<<->>FS: both",
  "gantt\n  title Response plan\n  dateFormat YYYY-MM-DD\n  axisFormat %d %b\n  section VPN\n  Stolen session :crit, s1, 2026-11-03, 1d\n  Critical active :crit, active, s2, after s1, 1d\n  Critical done :crit, done, s3, after s2, 1d\n  section Response\n  Cleanup :active, c1, after s1, 2d\n  Done task :done, c2, 2026-11-03, 1d\n  Plain task :c3, after c2, 2d\n  Milestone :milestone, m1, 2026-11-06, 0d\n  section Third\n  More :t1, 2026-11-04, 2d\n  section Fourth\n  Marker :vert, v1, 2026-11-05, 0d\n  Long label that sits outside its bar :t9, 2026-11-07, 1h",
  "timeline\n  title Week one\n  section Access\n    3 Nov : Phishing : Session stolen\n    4 Nov : Hash reused\n  section Spread\n    5 Nov : Lateral movement\n  section Third\n    7 Nov : Exfil",
  "timeline\n  title Days\n  1 : a\n  2 : b\n  3 : c\n  4 : d\n  5 : e\n  6 : f\n  7 : g\n  8 : h\n  9 : i\n  10 : j\n  11 : k\n  12 : l\n  13 : m",
  "timeline TD\n  title Intrusion at the file server\n  section Access\n    3 November, early in the morning, before the first shift of the service desk had started : Phishing\n    4 Nov : A copied sign-in page gave the session away : Hash reused\n  section Spread through the network\n    5 Nov : Lateral movement\n  section Third\n    7 Nov : Exfil",
  // Seven lines, one more than the series colors; bars beside a line with
  // both axes titled; and a pie of twelve slices, as many as Mermaid colors.
  'xychart\n  title "Outbound data by host"\n  x-axis ["00", "08", "16"]\n  y-axis "GB" 0 --> 40\n  line "WS-014" [1, 3, 36]\n  line "FS-02" [4, 6, 30]\n  line "DC-01" [2, 2, 3]\n  line "VPN" [9, 20, 25]\n  line "MAIL" [5, 9, 9]\n  line "DNS" [7, 8, 12]\n  line "WEB" [11, 14, 18]',
  'xychart\n  title "Alerts by severity"\n  x-axis "Week" ["44", "45", "46"]\n  y-axis "Alerts"\n  bar "High" [12, 30, 8]\n  bar "Medium" [40, 55, 22]\n  line "Closed" [35, 60, 20]',
  'pie showData\n  title Alerts by source\n  "EDR" : 20\n  "Mail" : 15\n  "Proxy" : 12\n  "Firewall" : 10\n  "IDS" : 9\n  "DLP" : 8\n  "SIEM" : 7\n  "User" : 6\n  "DNS" : 5\n  "VPN" : 4\n  "WAF" : 3\n  "Other" : 1',
  // A quadrant chart with every part named; a Sankey of seven nodes, one
  // more than the series colors; and a fishbone three lines deep.
  "quadrantChart\n  title Findings by effort and risk\n  x-axis Low effort --> High effort\n  y-axis Low risk --> High risk\n  quadrant-1 Plan\n  quadrant-2 Fix now\n  quadrant-3 Accept\n  quadrant-4 Watch\n  VPN without MFA: [0.2, 0.9]\n  Flat network: [0.85, 0.8]\n  Weak log retention: [0.35, 0.3]",
  "sankey\n\nWS-014,FS-02,12\nWS-014,DC-01,3\nWS-020,FS-02,7\nFS-02,Staging,18\nDC-01,Staging,2\nStaging,203.0.113.7,14\nStaging,198.51.100.9,6",
  "ishikawa\n  Data left the network\n    People\n      Shared admin password\n    Technology\n      Flat network\n        Vendor exception\n      No DLP",
];

// How the text writes each shape the builder offers, in the order of
// `flowShapes`.
const boxShapes = [
  ["[", "]"],
  ["(", ")"],
  ["([", "])"],
  ["[[", "]]"],
  ["[(", ")]"],
  ["((", "))"],
  ["(((", ")))"],
  ["{", "}"],
  ["{{", "}}"],
  ["[/", "/]"],
  ["[\\", "\\]"],
  ["[/", "\\]"],
  ["[\\", "/]"],
  [">", "]"],
] as const;

interface DrawnPaint {
  readonly tag: string;
  readonly fill: string | null;
  readonly stroke: string | null;
  readonly text: string;
  // A text's size, and whether a fill lets nothing behind it show through.
  readonly size: string | null;
  readonly solid: boolean;
}

// What each converted drawing shows: a fill that is not transparent and a
// stroke that has a width. The conversion writes both on every element, a
// group's among them, which its parts inherit.
function drawnPaints(
  page: Page,
  svgs: readonly string[],
): Promise<DrawnPaint[][]> {
  return page.evaluate(
    (list) =>
      list.map((svg) =>
        [
          ...new DOMParser()
            .parseFromString(svg, "image/svg+xml")
            .querySelectorAll(
              "svg, g, rect, path, polygon, polyline, circle, ellipse, line, text, tspan",
            ),
        ].map((element) => {
          const value = (name: string) => element.getAttribute(name);
          const shown = Number(value("opacity")) > 0;
          return {
            tag: element.localName,
            fill:
              shown &&
              element.localName !== "line" &&
              value("fill") !== "none" &&
              Number(value("fill-opacity")) > 0
                ? value("fill")
                : null,
            stroke:
              shown &&
              value("stroke") !== "none" &&
              Number.parseFloat(value("stroke-width") ?? "") > 0 &&
              Number(value("stroke-opacity")) > 0
                ? value("stroke")
                : null,
            text:
              element.localName === "text" ? (element.textContent ?? "") : "",
            size: element.localName === "text" ? value("font-size") : null,
            solid:
              Number(value("opacity")) === 1 &&
              Number(value("fill-opacity")) === 1,
          };
        }),
      ),
    svgs,
  );
}

// WCAG contrast of two #rrggbb colors.
function contrast(a: string, b: string): number {
  const luminance = (color: string) => {
    const [red = 0, green = 0, blue = 0] = [1, 3, 5].map((at) => {
      const channel = Number.parseInt(color.slice(at, at + 2), 16) / 255;
      return channel <= 0.04045
        ? channel / 12.92
        : ((channel + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
  };
  const [light = 0, dark = 0] = [luminance(a), luminance(b)].sort(
    (x, y) => y - x,
  );
  return (light + 0.05) / (dark + 0.05);
}

// What a reader sees of one text of a drawing: how far it reaches past the
// drawing's edges, where it is cut off, and each color its letters show with
// the color behind it, the most common pair first, with each pair's part of
// the pixels the letters fill.
interface TextGround {
  readonly text: string;
  readonly past: number;
  readonly pairs: readonly {
    readonly letter: string;
    readonly ground: string;
    readonly part: number;
  }[];
}

// Reads the grounds of each drawing from three pictures of a sheet that
// holds them all: whole; without letters; and of the letters alone, each
// text in a color that names it. A text with a stroke is the halo of another
// and belongs to what is behind that one. A drawing paints its parts in
// order, so a part after a text covers it or shows through it, which no
// attribute of the text says.
async function textGrounds(
  page: Page,
  svgs: readonly string[],
): Promise<TextGround[][]> {
  await page.evaluate((drawings) => {
    const stage = document.createElement("div");
    stage.id = "grounds";
    stage.innerHTML = `<style>
      #grounds { position: absolute; left: 0; top: 0; width: 4000px;
        display: flex; flex-wrap: wrap; background: #ffffff; }
      #grounds > svg { flex: none; max-width: none; }
      #grounds.bare :is(text, tspan) { fill: transparent !important; }
      #grounds.letters svg * { visibility: hidden; opacity: 1 !important; }
      #grounds.letters svg [data-text] { visibility: visible; stroke: none !important;
        fill: var(--name) !important; fill-opacity: 1 !important; }
    </style>${drawings.join("")}`;
    document.body.append(stage);
    // Twice its size, so a thin letter still fills whole pixels.
    for (const drawing of stage.querySelectorAll<SVGSVGElement>(
      ":scope > svg",
    )) {
      const { width, height } = drawing.viewBox.baseVal;
      drawing.setAttribute("width", `${Math.ceil(width * 2)}`);
      drawing.setAttribute("height", `${Math.ceil(height * 2)}`);
    }
    let count = 0;
    for (const element of stage.querySelectorAll<SVGElement>("text, tspan")) {
      const own = [...element.childNodes].some(
        (node) => node.nodeType === Node.TEXT_NODE && node.textContent?.trim(),
      );
      if (!own || getComputedStyle(element).stroke !== "none") continue;
      element.dataset.text = `${count}`;
      element.style.setProperty(
        "--name",
        `rgb(${(count % 64) * 2}, ${Math.floor(count / 64) * 2}, 0)`,
      );
      count += 1;
    }
  }, svgs);
  const pictures: string[] = [];
  for (const shown of ["whole", "bare", "letters"]) {
    await page.evaluate((name) => {
      const stage = document.getElementById("grounds");
      if (stage) stage.className = name;
    }, shown);
    pictures.push(
      (await page.locator("#grounds").screenshot()).toString("base64"),
    );
  }
  return page.evaluate(async (list) => {
    const pixels = await Promise.all(
      list.map(async (picture) => {
        const bytes = Uint8Array.from(atob(picture), (c) => c.charCodeAt(0));
        const bitmap = await createImageBitmap(new Blob([bytes]));
        const canvas = new OffscreenCanvas(bitmap.width, bitmap.height);
        const context = canvas.getContext("2d");
        if (!context) throw new Error("no canvas");
        context.drawImage(bitmap, 0, 0);
        // One number for each pixel: red, then green, blue and opacity above.
        return new Uint32Array(
          context.getImageData(0, 0, bitmap.width, bitmap.height).data.buffer,
        );
      }),
    );
    const [whole, bare, letters] = pixels;
    if (!whole || !bare || !letters) throw new Error("no picture");
    const color = (pixel = 0) =>
      `#${[0, 8, 16].map((from) => ((pixel >>> from) & 255).toString(16).padStart(2, "0")).join("")}`;
    const named = [
      ...document.querySelectorAll<SVGElement>("#grounds [data-text]"),
    ];
    const found = named.map(() => new Map<string, number>());
    const white = 0xffffffff;
    for (let at = 0; at < letters.length; at += 1) {
      const pixel = letters[at] ?? white;
      if (pixel === white) continue;
      const [red, green, blue] = [0, 8, 16].map(
        (from) => (pixel >>> from) & 255,
      );
      if (red === undefined || green === undefined || blue !== 0) continue;
      if (red % 2 || green % 2 || red >= 128) continue;
      const pairs = found[(green / 2) * 64 + red / 2];
      if (!pairs) continue;
      const pair = `${color(whole[at])} ${color(bare[at])}`;
      pairs.set(pair, (pairs.get(pair) ?? 0) + 1);
    }
    const drawings = [...document.querySelectorAll("#grounds > svg")];
    const grounds = drawings.map((): TextGround[] => []);
    for (const [index, element] of named.entries()) {
      const pairs = [...(found[index] ?? [])].sort((a, b) => b[1] - a[1]);
      const filled = pairs.reduce((sum, [, count]) => sum + count, 0);
      const drawing = drawings.findIndex((one) => one.contains(element));
      const edges = drawings[drawing]?.getBoundingClientRect();
      if (!edges) continue;
      const box = element.getBoundingClientRect();
      grounds[drawing]?.push({
        text: element.textContent?.replace(/\s+/g, " ").trim() ?? "",
        past: Math.max(
          edges.left - box.left,
          edges.top - box.top,
          box.right - edges.right,
          box.bottom - edges.bottom,
        ),
        pairs: pairs.map(([pair, count]) => ({
          letter: pair.slice(0, 7),
          ground: pair.slice(8),
          part: count / filled,
        })),
      });
    }
    document.getElementById("grounds")?.remove();
    return grounds;
  }, pictures);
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

  it("draws each allowed diagram type and refuses other types and Table 9-A constructs before any request leaves the page", async () => {
    const { page, context, outside, errors } = await openKit();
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
        'xychart\n  title "Failures and lockouts"\n  x-axis "Day" ["3 Nov", "4 Nov", "5 Nov"]\n  y-axis "Count" 0 --> 500\n  bar "Failures" [42, 61, 480]\n  line "Lockouts" [2, 5, 120]',
        'pie title Initial access by vector\n  "Phishing" : 62\n  "Stolen credentials" : 27\n  "Exposed service" : 11',
        "quadrantChart\n  title Hosts\n  x-axis Few alerts --> Many alerts\n  y-axis Low value --> High value\n  DC-01: [0.4, 0.9]\n  WS-014: [0.9, 0.3]",
        "sankey\n\nWS-014,FS-02,12\nWS-014,DC-01,3\nFS-02,Staging,12",
        "ishikawa\n  Outage\n    People\n      One admin on call\n    Process",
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
      ).toEqual([
        "flowchart",
        "sequence",
        "gantt",
        "timeline",
        "state",
        "xychart",
        "pie",
        "quadrant",
        "sankey",
        "fishbone",
      ]);
      for (const result of drawn) {
        if (!result.ok) throw new Error("diagram refused");
        expect(result.svgs).toHaveLength(1);
        const svg = result.svgs[0] ?? "";
        expect(svg.startsWith("<svg ")).toBe(true);
        // A drawing states its own size, that of its view box. Mermaid
        // sizes a bar and line chart to its container whatever the profile
        // says, so that one states none.
        const root = /^<svg [^>]*>/.exec(svg)?.[0] ?? "";
        const stated = (name: string) =>
          new RegExp(` ${name}="([^"]*)"`).exec(root)?.[1];
        expect([stated("width"), stated("height")], result.type).toEqual(
          result.type === "xychart"
            ? ["100%", undefined]
            : (stated("viewBox") ?? "").split(" ").slice(2),
        );
        for (const active of [
          "<foreignObject",
          "href",
          "<script",
          "<image",
          "<a ",
          "filter",
          "url(",
          "Gradient",
        ])
          expect(svg).not.toContain(active);
      }
      // Each type draws with the deck's colors and no other, so the only
      // hues in a drawing are the analyst's and the ones that carry a
      // status. Mermaid's theme would otherwise draw lavender boxes, a
      // different hue for each timeline section, and its own text colors.
      const colorItems = colorSamples.map((text, index) => ({
        id: `color-${index}`,
        body: diagram(text),
      }));
      const colored = await drawDiagrams(page, colorItems);
      expect(
        colored.map((result) => (result.ok ? result.type : result.fault)),
      ).toEqual([
        "flowchart",
        "state",
        "sequence",
        "gantt",
        "timeline",
        "timeline",
        "timeline",
        "xychart",
        "xychart",
        "pie",
        "quadrant",
        "sankey",
        "fishbone",
      ]);
      const coloredSVGs = colored.map((result) =>
        result.ok ? (result.svgs[0] ?? "") : "",
      );
      // REQ-RC-113: a second drawing of each is the same bytes.
      expect(
        (await drawDiagrams(page, colorItems)).map((result) =>
          result.ok ? result.svgs[0] : null,
        ),
      ).toEqual(coloredSVGs);
      const paints = await drawnPaints(page, coloredSVGs);
      expect(
        paints.map((paint) =>
          [
            ...new Set(
              paint
                .flatMap((found) => [found.fill, found.stroke])
                .filter(
                  (color): color is string =>
                    color !== null && !deckDiagramColors.has(color),
                ),
            ),
          ].sort(),
        ),
      ).toEqual(colorSamples.map(() => []));
      const [
        flowchart = [],
        state = [],
        sequence = [],
        gantt = [],
        sections = [],
        days = [],
        stacked = [],
        lines = [],
        bars = [],
        pie = [],
        quadrant = [],
        sankey = [],
        fishbone = [],
      ] = paints;
      const colorsOf = (
        paint: readonly DrawnPaint[],
        tag: string,
        part: "fill" | "stroke",
      ) =>
        [
          ...new Set(
            paint
              .filter((found) => found.tag === tag)
              .map((found) => found[part])
              .filter((color) => color !== null),
          ),
        ].sort();
      // A box nobody colored: light grey, a grey border, slide text.
      for (const [paint, label] of [
        [flowchart, "Rect"],
        [state, "Closed"],
      ] as const) {
        expect(
          paint.some(
            (found) =>
              found.tag === "rect" &&
              found.fill === neutralFill &&
              found.stroke === ink.grey,
          ),
        ).toBe(true);
        expect(paint.find((found) => found.text === label)?.fill).toBe(
          slideText,
        );
      }
      // A timeline draws grey nodes, grey lines and slide text in every
      // section and for every period, past the twelve steps of Mermaid's
      // scale.
      for (const paint of [sections, days, stacked])
        expect(
          [
            ...new Set(
              paint
                .flatMap((found) => [found.fill, found.stroke])
                .filter((color) => color !== null),
            ),
          ].sort(),
        ).toEqual([slideText, ink.grey, neutralFill]);
      // A timeline from top to bottom draws an arrow for its axis and one to
      // each event. None of its boxes covers another: events of one period
      // stand 10 px apart, and a heading at least 30 px under what is above
      // it, as a period does. The axis starts under the title and ends past
      // the last event, inside the drawing.
      expect(
        await page.evaluate((svg) => {
          const host = document.createElement("div");
          host.innerHTML = svg;
          document.body.append(host);
          const filled = (color: string) =>
            [...host.querySelectorAll("path")].filter(
              (path) => getComputedStyle(path).fill === color,
            );
          const boxes = filled("rgb(244, 244, 245)").map((path) =>
            path.getBoundingClientRect(),
          );
          const gapOver = (box: DOMRect, at: number) =>
            Math.round(
              box.top -
                Math.max(
                  ...boxes
                    .slice(0, at)
                    .filter(
                      ({ left, right }) => left < box.right && box.left < right,
                    )
                    .map(({ bottom }) => bottom),
                ),
            );
          // A heading is as wide as a period and its events together.
          const widest = Math.max(...boxes.map(({ width }) => width));
          const lines = [...host.querySelectorAll("line")].map((line) =>
            line.getBoundingClientRect(),
          );
          const upright = lines.filter(({ width, height }) => width < height);
          const root = host.querySelector("svg");
          const drawing = root?.getBoundingClientRect();
          const title = [...host.querySelectorAll("text")]
            .find((text) => text.textContent?.startsWith("Intrusion"))
            ?.getBoundingClientRect();
          const last = Math.max(...boxes.map(({ bottom }) => bottom));
          const found = {
            arrows: filled("rgb(24, 24, 27)").length,
            boxes: boxes.length,
            closest: Math.min(...boxes.map(gapOver)),
            closestHeading: Math.min(
              ...boxes.flatMap((box, at) =>
                box.width > widest - 1 ? [gapOver(box, at)] : [],
              ),
            ),
            // An arrow ends at the middle of its event's left side.
            reached: boxes.filter((box) =>
              lines.some(
                (line) =>
                  Math.abs(line.right - box.left) < 1 &&
                  Math.abs(line.top - (box.top + box.bottom) / 2) < 3,
              ),
            ).length,
            axes: upright.length,
            underTitle: upright.every(
              ({ top }) => title !== undefined && top >= title.bottom - 0.5,
            ),
            statedHeight:
              root?.getAttribute("height") ===
              root?.getAttribute("viewBox")?.split(" ")[3],
            pastTheLast: upright.every(
              ({ bottom }) =>
                bottom > last &&
                drawing !== undefined &&
                bottom < drawing.bottom,
            ),
          };
          host.remove();
          return found;
        }, coloredSVGs[6] ?? ""),
      ).toEqual({
        arrows: 6,
        boxes: 12,
        closest: 10,
        closestHeading: 30,
        reached: 5,
        axes: 1,
        underTitle: true,
        statedHeight: true,
        pastTheLast: true,
      });
      // A sequence message's line is grey as a flowchart arrow is, a
      // lifeline lighter, and a frame's line between the two.
      expect(colorsOf(sequence, "line", "stroke")).toEqual([
        ink.grey,
        "#71717a",
        "#a1a1aa",
      ]);
      // A Gantt section's band is grey or white; a task's fill is its
      // status, and its label is dark on that fill.
      expect(colorsOf(gantt, "rect", "fill")).toEqual([
        "#93c5fd",
        "#e4e4e7",
        neutralFill,
        "#fb9a84",
        "#fde3c8",
        paper,
      ]);
      expect(colorsOf(gantt, "text", "fill")).toEqual([
        ink.navy,
        slideText,
        "#431407",
      ]);
      // A chart's lines and bars take the series colors in order and its
      // axes are grey; a seventh line takes the first color again. Every
      // word is slide text, a legend entry beside its colored mark.
      const inOrder = (
        paint: readonly DrawnPaint[],
        tag: string,
        part: "fill" | "stroke",
      ) =>
        paint
          .filter((found) => found.tag === tag)
          .map((found) => found[part])
          .filter(
            (color): color is string =>
              color !== null && chartSeries.includes(color),
          )
          .filter((color, at, all) => color !== all[at - 1]);
      expect(inOrder(lines, "path", "stroke").slice(0, 7)).toEqual([
        ...chartSeries,
        chartSeries[0],
      ]);
      expect(colorsOf(lines, "path", "stroke")).toEqual(
        [...chartSeries, ink.grey].sort(),
      );
      expect(inOrder(bars, "rect", "fill").slice(0, 2)).toEqual(
        chartSeries.slice(0, 2),
      );
      expect(colorsOf(bars, "path", "stroke")).toEqual(
        [chartSeries[2], ink.grey].sort(),
      );
      for (const chart of [lines, bars])
        expect(colorsOf(chart, "text", "fill")).toEqual([slideText]);
      // A chart's words are drawn at the profile's sizes: a title, then an
      // axis title, then the axis labels and the legend.
      const sizeOf = (paint: readonly DrawnPaint[], word: string) =>
        paint.find((found) => found.tag === "text" && found.text === word)
          ?.size;
      const sizesOf = (paint: readonly DrawnPaint[]) =>
        [
          ...new Set(
            paint
              .filter((found) => found.tag === "text")
              .map((found) => found.size),
          ),
        ].sort();
      expect(
        ["Alerts by severity", "Week", "Alerts", "46", "High"].map((word) =>
          sizeOf(bars, word),
        ),
      ).toEqual(["20px", "17px", "17px", "15px", "15px"]);
      for (const chart of [lines, bars])
        expect(sizesOf(chart)).toEqual(["15px", "17px", "20px"]);
      // A pie's slices take the series colors and, from the seventh, the
      // colors after the first, so the last slice of twelve is not the
      // color of the first slice it touches. The slide shows between
      // slices, a percentage is white on its slice, and the title and the
      // legend are slide text.
      expect(inOrder(pie, "path", "fill")).toEqual([
        ...chartSeries,
        ...chartSeries.slice(1),
        chartSeries[1],
      ]);
      expect(colorsOf(pie, "path", "stroke")).toEqual([paper]);
      expect(colorsOf(pie, "circle", "stroke")).toEqual([]);
      // A slice is solid: the contrast measured below is that of white on
      // the slice's own color, with nothing of the slide showing through.
      expect(
        pie
          .filter((found) => found.tag === "path" && found.fill !== null)
          .map((found) => found.solid),
      ).toEqual(Array.from({ length: 12 }, () => true));
      const pieWords = pie.filter((found) => found.tag === "text");
      expect(pieWords.map((found) => found.text)).toContain("EDR [20]");
      for (const word of pieWords)
        expect(word.fill, word.text).toBe(
          /^\d+%$/.test(word.text) ? paper : slideText,
        );
      expect(
        ["Alerts by source", "EDR [20]", "20%"].map((word) =>
          sizeOf(pie, word),
        ),
      ).toEqual(["20px", "17px", "17px"]);
      expect(sizesOf(pie)).toEqual(["17px", "20px"]);
      // Design §13.2: text 4.5:1 on what it sits on, a border 3:1 on the
      // slide. A series color is a mark on the slide and, in a pie, what a
      // white percentage sits on.
      expect(contrast(slideText, neutralFill)).toBeGreaterThanOrEqual(4.5);
      expect(contrast(ink.grey, paper)).toBeGreaterThanOrEqual(3);
      expect(contrast(ink.grey, neutralFill)).toBeGreaterThanOrEqual(3);
      for (const color of chartSeries)
        expect(contrast(color, paper), color).toBeGreaterThanOrEqual(4.5);
      // The same of every text as it is drawn: in each type, on boxes in
      // the deck's colors, each shape the builder offers among them, and on
      // a Sankey whose links cross where names stand. A thin line may cross
      // a letter, so a text's ground is what is behind most of it.
      const boxes = [
        "flowchart LR",
        ...boxShapes.map(([open, close], at) => {
          const color = boxColors[at % boxColors.length];
          return `  b${at}${open}"${color} ${at}"${close}:::${color}`;
        }),
        ...boxColors.flatMap((color) => [
          `  ${color}@{ icon: "deck:server", label: "${color} icon" }`,
          `  class ${color} ${color}`,
          `  ${paletteClassDef(color, { kind: "box", color })}`,
        ]),
      ].join("\n");
      const crossing =
        "sankey\n\nsvc-backup,FS-01,20\nsvc-backup,FS-02,10\nj.doe,FS-02,15\nj.doe,DB-01,8\nadmin,DB-01,12\nadmin,FS-01,6\nFS-01,Finance share,14\nFS-01,HR share,12\nFS-02,Finance share,10\nFS-02,Legal share,15\nDB-01,Customer table,20\nFinance share,VPN exit,24\nHR share,Cloud drive,12\nLegal share,VPN exit,15\nCustomer table,Cloud drive,20";
      // Markers on a chart's first day, between two, and on its last.
      const markers =
        "gantt\n  dateFormat YYYY-MM-DD\n  axisFormat %d %b\n  section Hosts\n  Isolate :a1, 2026-11-03, 1d\n  Reimage :a2, 2026-11-04, 3d\n  First sign of the attacker in the company's network :vert, v1, 2026-11-03, 0d\n  Contained :vert, v2, 2026-11-06, 0d\n  Report to the regulator due by noon :vert, v3, 2026-11-07, 0d";
      // Markers whose names would meet: beside a long name on the first day,
      // on neighboring days, on one day, and beside a long name on the last.
      const near =
        "gantt\n  dateFormat YYYY-MM-DD\n  axisFormat %d %b\n  section Hosts\n  Isolate :a1, 2026-11-01, 4d\n  Watch :a2, 2026-11-05, 10d\n  Hosts reimaged :vert, v3, 2026-11-05, 0d\n  First sign of the attacker in the company's network :vert, v1, 2026-11-01, 0d\n  Contained :vert, v2, 2026-11-04, 0d\n  Passwords reset :vert, v4, 2026-11-06, 0d\n  Regulator told :vert, v5, 2026-11-06, 0d\n  Audit :vert, v6, 2026-11-12, 0d\n  Report to the regulator due by noon at the latest :vert, v7, 2026-11-15, 0d";
      // Shapes that only typed text gives, whose labels Mermaid puts outside
      // the shape or on no fill. White text stays in a dark group, and an
      // analyst's own text color everywhere.
      const typed = [
        "flowchart LR",
        ...[
          ["bang", "Detonated in a sandbox"],
          ["cloud", "Tenant"],
          ["comment", "Left"],
          ["brace-r", "Right"],
          ["braces", "Both"],
          ["console", "Shell"],
        ].map(
          ([shape, label], at) =>
            `  t${at}:::navy@{ shape: ${shape}, label: "${label}" }`,
        ),
        '  plain@{ shape: console, label: "Plain" }',
        '  own:::own@{ shape: comment, label: "Own" }',
        "  subgraph dark [Dark group]",
        '    inside:::navy@{ shape: braces, label: "Inside" }',
        "  end",
        "  class dark navy",
        "  subgraph light [Light group]",
        '    within:::navy@{ shape: comment, label: "Within" }',
        "  end",
        `  ${paletteClassDef("navy", { kind: "box", color: "navy" })}`,
        `  classDef own color:${ink.red}`,
      ].join("\n");
      const extra = await drawDiagrams(
        page,
        [boxes, crossing, typed, near, markers].map((text, index) => ({
          id: `ground-${index}`,
          body: diagram(text),
        })),
      );
      // The timeline of thirteen days repeats the other's colors.
      const charts = colored.filter((_, at) => at !== 5);
      const read = [...charts, ...extra].map((result) => {
        if (!result.ok) throw new Error("diagram refused");
        return { type: result.type, svg: result.svgs[0] ?? "" };
      });
      const grounds = await textGrounds(
        page,
        read.map(({ svg }) => svg),
      );
      for (const [at, { type }] of read.entries()) {
        const found = grounds[at] ?? [];
        expect(found.length, type).toBeGreaterThan(0);
        expect(
          found
            .filter(({ past }) => past > 0.5)
            .map(({ text, past }) => [type, text, past]),
        ).toEqual([]);
        expect(
          found
            .filter(
              ({ pairs: [most] }) =>
                !most || contrast(most.letter, most.ground) < 4.5,
            )
            .map(({ text, pairs }) => [type, text, pairs[0]]),
        ).toEqual([]);
        // A Sankey's names stand on their halos, so no link behind or over
        // a name changes a letter or what is behind it.
        if (type === "sankey")
          expect(
            found
              .map(({ text, pairs }) => ({
                text,
                other: pairs
                  .filter(
                    ({ letter, ground }) => contrast(letter, ground) < 4.5,
                  )
                  .reduce((sum, { part }) => sum + part, 0),
                ground: pairs[0]?.ground,
              }))
              .filter(({ other, ground }) => other > 0.01 || ground !== paper),
          ).toEqual([]);
      }
      // A label stands inside its cloud or bang, and the drawing ends 8 px
      // past what it holds. White is left to text on a dark fill, and only
      // a white label whitens a console's prompt.
      expect(
        await page.evaluate((svg) => {
          const host = document.createElement("div");
          host.innerHTML = svg;
          document.body.append(host);
          const root = host.querySelector("svg");
          if (!root) throw new Error("no drawing");
          const texts = [...host.querySelectorAll("text")];
          const inside = ["Detonated in a sandbox", "Tenant"].map((name) => {
            const text = texts.find(({ textContent }) => textContent === name);
            const shape = text
              ?.closest("g:has(> path)")
              ?.querySelector(":scope > path");
            const [label, around] = [text, shape].map((part) =>
              part?.getBoundingClientRect(),
            );
            if (!label || !around) return [name, "not found"];
            return [
              name,
              Math.min(label.left - around.left, around.right - label.right) >
                label.width * 0.15,
            ];
          });
          const { x, y, width, height } = root.viewBox.baseVal;
          const held = root.getBBox();
          const found = {
            inside,
            margins: [
              held.x - x,
              held.y - y,
              x + width - held.x - held.width,
              y + height - held.y - held.height,
            ].map(Math.round),
            stated: Number(root.getAttribute("width")) === width,
            fills: texts.map((text) => [
              text.textContent,
              text.querySelector("tspan tspan")?.getAttribute("fill") ??
                text.getAttribute("fill"),
            ]),
          };
          host.remove();
          return found;
        }, read.at(-3)?.svg ?? ""),
      ).toEqual({
        inside: [
          ["Detonated in a sandbox", true],
          ["Tenant", true],
        ],
        margins: [8, 8, 8, 8],
        stated: true,
        fills: [
          ["Light group", slideText],
          ["Dark group", paper],
          ["Detonated in a sandbox", paper],
          ["Tenant", paper],
          ["Left", slideText],
          ["Right", slideText],
          ["Both", slideText],
          [">_", paper],
          ["Shell", paper],
          [">_", ink.grey],
          ["Plain", slideText],
          ["Own", ink.red],
          ["Inside", paper],
          ["Within", slideText],
        ],
      });
      // A marker's line ends at the axis: it crosses no date and no name.
      expect(
        await page.evaluate((svg) => {
          const host = document.createElement("div");
          host.innerHTML = svg;
          document.body.append(host);
          const texts = [...host.querySelectorAll("text")];
          const lines = [...host.querySelectorAll("rect")]
            .map((rect) => rect.getBoundingClientRect())
            .filter(({ width }) => width < 4)
            .map((line) =>
              texts
                .filter((text) => {
                  const box = text.getBoundingClientRect();
                  return (
                    box.left < line.right &&
                    line.left < box.right &&
                    box.top < line.bottom &&
                    line.top < box.bottom
                  );
                })
                .map((text) => text.textContent),
            );
          host.remove();
          return lines;
        }, read.at(-1)?.svg ?? ""),
      ).toEqual([[], [], []]);
      // No name of a marker meets another or a date, at any size the slide
      // is shown in. A name takes the first line under the dates that has
      // room, so a chart whose names stand apart has one.
      expect(
        await page.evaluate(
          (svgs) =>
            svgs.map((svg) => {
              const host = document.createElement("div");
              host.innerHTML = svg;
              document.body.append(host);
              const root = host.querySelector("svg");
              const [, , width = 0, height = 0] = (
                root?.getAttribute("viewBox") ?? ""
              )
                .split(" ")
                .map(Number);
              const texts = [...host.querySelectorAll("text")];
              const meeting = new Set<string>();
              for (const scale of [0.5, 0.8, 1.25, 2, 1]) {
                root?.setAttribute("width", `${width * scale}`);
                root?.setAttribute("height", `${height * scale}`);
                const boxes = texts.map((text) => text.getBoundingClientRect());
                // Two lines of text may share the edge of a letter's box.
                for (const [at, box] of boxes.entries())
                  for (const [other, { left, right, top, bottom }] of boxes
                    .slice(0, at)
                    .entries())
                    if (
                      left < box.right &&
                      box.left < right &&
                      Math.min(bottom, box.bottom) - Math.max(top, box.top) >
                        1.5 * scale
                    )
                      meeting.add(
                        `${texts[other]?.textContent} / ${texts[at]?.textContent}`,
                      );
              }
              const names = texts
                .filter(
                  (text) => getComputedStyle(text).fill === "rgb(11, 37, 69)",
                )
                .map((text) => ({
                  name: text.textContent?.trim().split(" ")[0],
                  box: text.getBoundingClientRect(),
                }));
              const first = Math.min(...names.map(({ box }) => box.top));
              const lines = names.map(({ name, box }) => [
                name,
                Math.round((box.top - first) / box.height),
              ]);
              host.remove();
              return { meeting: [...meeting], lines };
            }),
          read.slice(-2).map(({ svg }) => svg),
        ),
      ).toEqual([
        {
          meeting: [],
          lines: [
            ["First", 0],
            ["Contained", 1],
            ["Hosts", 2],
            ["Passwords", 0],
            ["Regulator", 1],
            ["Audit", 0],
            ["Report", 1],
          ],
        },
        {
          meeting: [],
          lines: [
            ["First", 0],
            ["Contained", 0],
            ["Report", 0],
          ],
        },
      ]);
      // A quadrant chart's four fields are the neutral fill behind grey
      // lines and its points the first series color. Every word is slide
      // text at a chart's sizes: the title, then the axis and field names,
      // then a point's name.
      expect(colorsOf(quadrant, "rect", "fill")).toEqual([neutralFill]);
      expect(colorsOf(quadrant, "line", "stroke")).toEqual([ink.grey]);
      expect(colorsOf(quadrant, "circle", "fill")).toEqual([chartSeries[0]]);
      expect(colorsOf(quadrant, "text", "fill")).toEqual([slideText]);
      expect(
        [
          "Findings by effort and risk",
          "High effort",
          "Low risk",
          "Fix now",
          "Flat network",
        ].map((word) => sizeOf(quadrant, word)),
      ).toEqual(["20px", "17px", "17px", "17px", "15px"]);
      expect(sizesOf(quadrant)).toEqual(["15px", "17px", "20px"]);
      // A Sankey's nodes take the series colors in the order the text
      // first names them, the seventh the first color again, and each link
      // the color of the node it leaves, so no link is a gradient. A name
      // is slide text on a halo of the slide's paper, its value after it.
      const partsOf = (
        paint: readonly DrawnPaint[],
        tag: string,
        part: "fill" | "stroke",
      ) =>
        paint.filter((found) => found.tag === tag).map((found) => found[part]);
      expect(partsOf(sankey, "rect", "fill")).toEqual([
        ...chartSeries,
        chartSeries[0],
      ]);
      expect(partsOf(sankey, "path", "stroke")).toEqual(
        [0, 0, 3, 1, 2, 4, 4].map((at) => chartSeries[at]),
      );
      expect(colorsOf(sankey, "path", "fill")).toEqual([]);
      expect(colorsOf(sankey, "text", "fill")).toEqual([slideText]);
      expect(colorsOf(sankey, "text", "stroke")).toEqual([paper]);
      expect(
        sankey
          .filter((found) => found.tag === "text")
          .map((found) => found.text.replace(/\s+/g, " ")),
      ).toContain("Staging (20)");
      // A fishbone's spine, ribs and arrowheads are grey, its head and
      // the boxes of its first causes the neutral fill, and its words slide
      // text at the size its layout spaces lines for.
      expect(colorsOf(fishbone, "line", "stroke")).toEqual([ink.grey]);
      expect(colorsOf(fishbone, "rect", "fill")).toEqual([neutralFill]);
      expect(colorsOf(fishbone, "path", "fill")).toEqual([
        ink.grey,
        neutralFill,
      ]);
      expect(colorsOf(fishbone, "text", "fill")).toEqual([slideText]);
      expect(sizeOf(fishbone, "People")).toBe("16px");
      expect(sizeOf(fishbone, "No DLP")).toBe("16px");
      expect(sizesOf(fishbone)).toEqual(["14px", "16px"]);
      const refused = await drawDiagrams(page, [
        {
          id: "other-0",
          body: diagram("erDiagram\n  HOST ||--o{ ALERT : raises"),
        },
        { id: "other-1", body: diagram("classDiagram\n  class A") },
        { id: "other-2", body: diagram("mindmap\n  root") },
        { id: "other-3", body: diagram("not a diagram at all") },
        { id: "bad-0", body: diagram("flowchart LR\n  A -->|") },
        // Charts Mermaid cannot lay out: one with nothing to plot, on
        // which it fails; statements with fewer values than the axis has
        // categories, for which it would write NaN; and a bar below the
        // start of its axis, for which it would write a negative length.
        // The last three are refused before Mermaid draws.
        { id: "bad-1", body: diagram('xychart\n  x-axis ["a", "b"]') },
        {
          id: "bad-2",
          body: diagram('xychart\n  x-axis ["a", "b", "c"]\n  bar [5]'),
        },
        {
          id: "bad-3",
          body: diagram('xychart\n  x-axis ["a", "b", "c"]\n  line [5]'),
        },
        {
          id: "bad-4",
          body: diagram(
            'xychart horizontal\n  x-axis ["a", "b"]\n  y-axis "n" 100 --> 500\n  bar [42, 300]',
          ),
        },
        // Sankeys Mermaid cannot lay out, for which it would write NaN: a
        // value below zero, one that is no number, one past what its
        // arithmetic holds, and no value above zero. Links that run in a
        // circle have no columns. None is handed to Mermaid.
        { id: "bad-5", body: diagram("sankey\n\nA,B,-5\nA,C,10") },
        { id: "bad-6", body: diagram("sankey\n\nA,B,many\nA,C,10") },
        { id: "bad-7", body: diagram("sankey\n\nA,B,1e300\nA,C,10") },
        { id: "bad-8", body: diagram("sankey\n\nA,B,0\nA,C,0") },
        { id: "bad-9", body: diagram("sankey\n\nA,B,1\nB,A,1") },
        // A node Mermaid cannot color, whose link it would leave out.
        { id: "bad-10", body: diagram("sankey\n\n__proto__,B,5\nA,B,1") },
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
        { reason: "diagram_layout_failed", construct: null },
        { reason: "diagram_layout_failed", construct: null },
        { reason: "diagram_layout_failed", construct: null },
        { reason: "diagram_layout_failed", construct: null },
        { reason: "diagram_layout_failed", construct: null },
        { reason: "diagram_layout_failed", construct: null },
        { reason: "diagram_layout_failed", construct: null },
        { reason: "diagram_layout_failed", construct: null },
        { reason: "diagram_layout_failed", construct: null },
        { reason: "diagram_layout_failed", construct: null },
        { reason: "diagram_construct_refused", construct: "directive" },
        { reason: "diagram_construct_refused", construct: "href" },
        { reason: "diagram_construct_refused", construct: "img" },
        { reason: "diagram_construct_refused", construct: "icon" },
        { reason: "diagram_construct_refused", construct: "icon" },
      ]);
      // Each word the kit says begins a diagram of an allowed type is one
      // the pinned Mermaid detects as that type, and the kit's reading of a
      // text's first word agrees with Mermaid's for every type it allows.
      const begun = diagramTypes.flatMap((type) =>
        diagramHeaders[type].map((word) => ({ type, word })),
      );
      const detected = await page.evaluate(
        (words) => {
          const { kit } = globalThis as unknown as KitGlobal;
          return words.map((word) => {
            try {
              return kit.mermaid.detectType(`${word}\n  A`);
            } catch {
              return null;
            }
          });
        },
        begun.map(({ word }) => word),
      );
      expect(
        detected.map((type) =>
          type === null ? null : allowedDiagramType(type),
        ),
      ).toEqual(begun.map(({ type }) => type));
      expect(
        begun.map(({ word }) => diagramHeaderType(`${word}\n  A`)),
      ).toEqual(begun.map(({ type }) => type));
      expect(begun).toHaveLength(15);
      // Nothing reached Mermaid's drawing: no request left the page.
      expect(outside).toEqual([]);
      // The browser was handed nothing it could not draw.
      expect(errors).toEqual([]);
    } finally {
      await context.close();
    }
  });

  // Report Composition RC-FIX-125, as far as the kit draws: each chart at
  // its Table 9-A bound and one past it.
  it("draws a bar and line chart with categories, one with a numeric axis and a pie chart at their Table 9-A bounds to the same bytes twice, and refuses each one past its bound by name", async () => {
    const { page, context, outside, errors } = await openKit();
    try {
      const values = (count: number) =>
        Array.from({ length: count }, (_, at) => (at % 17) + 1).join(", ");
      const categories = (count: number) =>
        Array.from({ length: count }, (_, at) => `"h${at}"`).join(", ");
      // A statement plots one value for each category the axis lists.
      const byCategory = (count: number, statements: readonly string[]) =>
        [
          "xychart",
          `  x-axis [${categories(count)}]`,
          ...statements.map((statement) => `  ${statement}`),
        ].join("\n");
      // Without categories a statement plots each value it gives.
      const byNumber = (count: number) =>
        `xychart\n  x-axis "Minute" 0 --> ${count - 1}\n  line [${values(count)}]`;
      const slices = (count: number) =>
        [
          "pie",
          '  "first" : 500',
          ...Array.from(
            { length: count - 1 },
            (_, at) => `  "s${at}" : ${(at % 9) + 1}`,
          ),
        ].join("\n");
      const atBound = [
        // Four statements over a hundred categories; the last gives more
        // values than there are categories and plots a hundred of them.
        byCategory(100, [
          `bar [${values(100)}]`,
          `line [${values(100)}]`,
          `bar [${values(100)}]`,
          `line [${values(150)}]`,
        ]),
        byCategory(400, [`line [${values(400)}]`]),
        byNumber(400),
        slices(160),
      ].map((text, index) => ({ id: `bound-${index}`, body: diagram(text) }));
      const first = await drawDiagrams(page, atBound);
      expect(
        first.map((result) => (result.ok ? result.type : result.fault)),
      ).toEqual(["xychart", "xychart", "xychart", "pie"]);
      const second = await drawDiagrams(page, atBound);
      expect(second).toEqual(first);
      // What was counted was drawn: the points of each line, and a legend
      // entry for each of the hundred and sixty slices.
      const boundSVGs = first.map((result) =>
        result.ok ? (result.svgs[0] ?? "") : "",
      );
      const linePoints = await page.evaluate(
        ([svgs, colors]) =>
          svgs.map((svg) =>
            [
              ...new DOMParser()
                .parseFromString(svg, "image/svg+xml")
                .querySelectorAll("path"),
            ]
              .filter((path) =>
                colors.includes(path.getAttribute("stroke") ?? ""),
              )
              .map(
                (path) =>
                  (path.getAttribute("d") ?? "").match(/[ML]/g)?.length ?? 0,
              ),
          ),
        [boundSVGs, chartSeries] as const,
      );
      expect(linePoints).toEqual([[100, 100], [400], [400], []]);
      const [, , , pie = []] = await drawnPaints(page, boundSVGs);
      expect(
        pie.filter(
          (found) => found.tag === "text" && /^(first|s\d+)$/.test(found.text),
        ),
      ).toHaveLength(160);

      const past = await drawDiagrams(
        page,
        [
          // A fifth statement counts a value for each category though it
          // gives one.
          byCategory(100, [
            `bar [${values(100)}]`,
            `line [${values(100)}]`,
            `bar [${values(100)}]`,
            `line [${values(100)}]`,
            "bar [1]",
          ]),
          byCategory(401, [`line [${values(401)}]`]),
          byNumber(401),
          slices(161),
        ].map((text, index) => ({ id: `past-${index}`, body: diagram(text) })),
      );
      const refusedBy = (construct: string) => ({
        ok: false,
        fault: { reason: "diagram_construct_refused", construct },
      });
      expect(past).toEqual([
        refusedBy("xychart_values"),
        refusedBy("xychart_values"),
        refusedBy("xychart_values"),
        refusedBy("pie_slices"),
      ]);
      expect(outside).toEqual([]);
      expect(errors).toEqual([]);
    } finally {
      await context.close();
    }
  });

  // Report Composition RC-FIX-127, as far as the kit draws: each further
  // type at its Table 9-A bound and one past it.
  it("draws a quadrant chart, a Sankey and a fishbone at their Table 9-A bounds to the same bytes twice, the Sankey without a gradient and with room for every node, and refuses each one past its bound by name", async () => {
    const { page, context, outside, errors } = await openKit();
    try {
      const rows = <T>(count: number, row: (at: number) => T) =>
        Array.from({ length: count }, (_, at) => row(at));
      // Sixteen points across and as many rows up as the count needs.
      const points = (count: number) =>
        [
          "quadrantChart",
          "  title Hosts",
          "  x-axis Few alerts --> Many alerts",
          "  y-axis Low value --> High value",
          ...rows(
            count,
            (at) =>
              `  Host ${at}: [${(((at % 16) * 6 + 5) / 100).toFixed(2)}, ${((Math.floor(at / 16) * 9 + 5) / 100).toFixed(2)}]`,
          ),
        ].join("\n");
      const sankey = (links: readonly string[]) =>
        ["sankey", "", ...links].join("\n");
      // Every link into one node, so a column holds as many nodes as there
      // are links; and twenty sources into thirteen sinks.
      const fan = (count: number) =>
        sankey(rows(count, (at) => `Host ${at},Staging,${(at % 9) + 1}`));
      const mesh = (count: number) =>
        sankey(
          rows(count, (at) => `S${at % 20},T${(at * 3) % 13},${(at % 9) + 1}`),
        );
      // Eight causes, and the rest shared among them one line deeper.
      const causes = (count: number) => {
        const lines = ["ishikawa", "  Data left the network"];
        for (let branch = 0; branch < 8; branch += 1) {
          lines.push(`    Branch ${branch}`);
          for (let at = 8 + branch; at < count; at += 8)
            lines.push(`      Cause ${at}`);
        }
        return lines.join("\n");
      };
      const atBound = [points(160), fan(160), mesh(160), causes(160)].map(
        (text, index) => ({ id: `bound-${index}`, body: diagram(text) }),
      );
      const first = await drawDiagrams(page, atBound);
      expect(
        first.map((result) => (result.ok ? result.type : result.fault)),
      ).toEqual(["quadrant", "sankey", "sankey", "fishbone"]);
      expect(await drawDiagrams(page, atBound)).toEqual(first);
      const boundSVGs = first.map((result) =>
        result.ok ? (result.svgs[0] ?? "") : "",
      );
      // REQ-RC-112: no link is a gradient, which the deck SVG list refuses.
      for (const svg of boundSVGs) {
        expect(svg).not.toContain("Gradient");
        expect(svg).not.toContain("url(");
      }
      // What was counted was drawn: a circle for each point, a path for
      // each link and a line of text for the effect and each cause.
      const [quadrant = [], fanned = [], meshed = [], fishbone = []] =
        await drawnPaints(page, boundSVGs);
      const count = (paint: readonly DrawnPaint[], tag: string) =>
        paint.filter((found) => found.tag === tag).length;
      expect(count(quadrant, "circle")).toBe(160);
      expect([count(fanned, "path"), count(fanned, "rect")]).toEqual([
        160, 161,
      ]);
      expect([count(meshed, "path"), count(meshed, "rect")]).toEqual([160, 33]);
      expect(count(fishbone, "text")).toBe(161);

      // A Sankey's nodes stand in the columns the kit planned for, and
      // each has a height: Mermaid's own 400 px would leave a column of
      // sixteen or more none. The shapes are those of the plan's test.
      const shapes = [
        ["A,B,1", "B,C,1", "A,C,1"],
        ["A,B,1", "B,C,1", "A,X,1", "B,Y,1"],
        ["S1,H1,1", "S2,H1,1", "S3,H2,1", "H1,T,2", "H2,T,1"],
        rows(16, (at) => `S${at},T,1`),
        rows(40, (at) => `S${at},T,${(at % 5) + 1}`),
      ].map((links, index) => ({
        id: `shape-${index}`,
        body: diagram(sankey(links)),
      }));
      const shaped = await drawDiagrams(page, shapes);
      expect(
        shaped.map((result) => (result.ok ? result.type : result.fault)),
      ).toEqual(shapes.map(() => "sankey"));
      const columns = await page.evaluate(
        (svgs) =>
          svgs.map((svg) => {
            const nodes = [
              ...new DOMParser()
                .parseFromString(svg, "image/svg+xml")
                .querySelectorAll("rect"),
            ].map((rect) => ({
              column: rect.parentElement?.getAttribute("x") ?? "",
              height: Number(rect.getAttribute("height")),
            }));
            const held = new Map<string, number>();
            for (const { column } of nodes)
              held.set(column, (held.get(column) ?? 0) + 1);
            return {
              columns: held.size,
              tallest: Math.max(...held.values()),
              least: Math.min(...nodes.map(({ height }) => height)),
            };
          }),
        [
          ...shaped.map((result) => (result.ok ? (result.svgs[0] ?? "") : "")),
          boundSVGs[1] ?? "",
          boundSVGs[2] ?? "",
        ],
      );
      expect(columns.map(({ columns, tallest }) => [columns, tallest])).toEqual(
        [
          [3, 1],
          [3, 3],
          [3, 3],
          [2, 16],
          [2, 40],
          [2, 160],
          [2, 20],
        ],
      );
      for (const { least } of columns) expect(least).toBeGreaterThan(1);

      const past = await drawDiagrams(
        page,
        [points(161), fan(161), mesh(161), causes(161)].map((text, index) => ({
          id: `past-${index}`,
          body: diagram(text),
        })),
      );
      const refusedBy = (construct: string) => ({
        ok: false,
        fault: { reason: "diagram_construct_refused", construct },
      });
      expect(past).toEqual([
        refusedBy("quadrant_points"),
        refusedBy("sankey_links"),
        refusedBy("sankey_links"),
        refusedBy("fishbone_causes"),
      ]);
      expect(outside).toEqual([]);
      expect(errors).toEqual([]);
    } finally {
      await context.close();
    }
  });

  // Report Composition RC-FIX-126, as far as the kit draws: boxes that name
  // icons of the deck icon list, arranged and placed by hand, a name
  // outside the list, and a participant's icon.
  it("draws flowchart boxes with listed icons, arranged and placed by hand, to the same bytes twice from the kit's own glyphs and colors, reveals and dims an icon box as any box, and refuses an unlisted icon, a participant's icon and a size no browser draws", async () => {
    const { page, context, outside, errors } = await openKit();
    try {
      const map = [
        "flowchart LR",
        '  ATT@{ icon: "deck:attacker", label: "Attacker" } -->|1 phish| WS[WS-207]@{ icon: "deck:workstation" }',
        '  WS -->|2 token| DC@{ icon: "deck:server", label: "DC-01", form: "square" }',
        "  DC --> DB[(Customer DB)]",
        "  subgraph tenant[Tenant]",
        '    M@{ icon: "deck:mail", label: "Mail", pos: "t", h: 64 }',
        '    K[Key vault]:::red@{ icon: "deck:key" }',
        "  end",
        "  DC --> M",
        "  M --> K",
        "  classDef red fill:#ffd9d4,stroke:#b3261e,stroke-width:2px,color:#18181b",
      ].join("\n");
      const used = [
        "attacker",
        "workstation",
        "server",
        "mail",
        "key",
      ] as const;
      const positions = [
        { box: "ATT", x: 80, y: 120 },
        { box: "WS", x: 280, y: 120 },
        { box: "DC", x: 480, y: 120 },
        { box: "DB", x: 480, y: 300 },
        { box: "M", x: 700, y: 100 },
        { box: "K", x: 700, y: 280 },
      ];
      // Every icon of the list, each on a box of its own.
      const every = [
        "flowchart TB",
        ...deckIconNames.map(
          (name, at) => `  n${at}@{ icon: "deck:${name}", label: "${name}" }`,
        ),
      ].join("\n");
      const items = [
        { id: "icons-arranged", body: diagram(map) },
        { id: "icons-placed", body: diagram(map, { positions }) },
        { id: "icons-every", body: diagram(every) },
      ];
      const first = await drawDiagrams(page, items);
      expect(
        first.map((result) => (result.ok ? result.type : result.fault)),
      ).toEqual(["flowchart", "flowchart", "flowchart"]);
      // REQ-RC-113: a second drawing of each is the same bytes.
      expect(await drawDiagrams(page, items)).toEqual(first);
      const [arranged = "", placed = "", all = ""] = first.map((result) =>
        result.ok ? (result.svgs[0] ?? "") : "",
      );
      expect(placed).not.toBe(arranged);
      // Each glyph is the kit's own data, drawn as shapes: every element of
      // every named icon is in the drawing as the kit holds it.
      const drawn = (svg: string, name: (typeof deckIconNames)[number]) =>
        deckIconGlyphs[name].every(([tag, attributes]) =>
          new RegExp(
            `<${tag}(?= )(?=[^>]* ${Object.entries(attributes)
              .map(([attribute, value]) => `${attribute}="${value}"`)
              .join("[^>]*>)(?=[^>]* ")}[^>]*>)`,
          ).test(svg),
        );
      for (const name of used) {
        expect(drawn(arranged, name), name).toBe(true);
        expect(drawn(placed, name), name).toBe(true);
      }
      for (const name of deckIconNames)
        expect(drawn(all, name), name).toBe(true);
      // The cylinder is a shape; no glyph is drawn that no box names.
      expect(drawn(arranged, "database")).toBe(false);
      // A hand-placed icon box is drawn with its centre at the given point.
      for (const position of positions)
        expect(placed, position.box).toContain(
          `transform="translate(${position.x}, ${position.y})"`,
        );
      // Nothing in an icon box is drawn from an address, a font glyph or an
      // image, and Mermaid's placeholder for an unknown icon is not drawn.
      for (const svg of [arranged, placed, all]) {
        for (const active of [
          "<foreignObject",
          "href",
          "<script",
          "<image",
          "<a ",
          "<use",
          "filter",
          "url(",
          "Gradient",
          "#087ebf",
        ])
          expect(svg).not.toContain(active);
      }
      // The deck's colors and no other. A glyph takes its box's line color:
      // grey on a box the analyst has not colored, and the color's own
      // line on a colored one.
      const paints = await drawnPaints(page, [arranged, placed, all]);
      expect(
        paints.map((paint) =>
          [
            ...new Set(
              paint
                .flatMap((found) => [found.fill, found.stroke])
                .filter(
                  (color): color is string =>
                    color !== null && !deckDiagramColors.has(color),
                ),
            ),
          ].sort(),
        ),
      ).toEqual([[], [], []]);
      const glyphStrokes = await page.evaluate(
        (svg) =>
          Object.fromEntries(
            [
              ...new DOMParser()
                .parseFromString(svg, "image/svg+xml")
                .querySelectorAll("svg svg"),
            ].map((glyph) => {
              // The box's group: the nearest that holds its label too.
              let box = glyph.parentElement;
              while (box && !box.querySelector("text")) box = box.parentElement;
              const strokes = new Set(
                [...glyph.querySelectorAll("path, rect, circle, line")].map(
                  (shape) =>
                    `${shape.getAttribute("stroke")} ${shape.getAttribute("fill")} ${shape.getAttribute("stroke-width")}`,
                ),
              );
              return [
                box?.querySelector("text")?.textContent?.trim() ?? "",
                [...strokes].sort(),
              ];
            }),
          ),
        arranged,
      );
      expect(glyphStrokes).toEqual({
        Attacker: [`${ink.grey} none 2px`],
        "WS-207": [`${ink.grey} none 2px`],
        "DC-01": [`${ink.grey} none 2px`],
        Mail: [`${ink.grey} none 2px`],
        "Key vault": [`${ink.red} none 2px`],
      });
      // Reveals and dimmed boxes treat an icon box as any box (REQ-RC-107).
      const [revealed, dimmed] = await drawDiagrams(page, [
        {
          id: "icons-revealed",
          body: diagram(map, {
            reveals: [{ step: 1, boxes: ["DC"], arrows: [] }],
          }),
        },
        { id: "icons-dimmed", body: diagram(map, { dimmed_boxes: ["ATT"] }) },
      ]);
      if (!revealed?.ok || !dimmed?.ok) throw new Error("refused");
      const [before = "", after = ""] = revealed.svgs;
      expect(revealed.svgs).toHaveLength(2);
      expect(drawn(before, "server")).toBe(false);
      expect(before).not.toContain("DC-01");
      expect(drawn(before, "attacker")).toBe(true);
      expect(drawn(after, "server")).toBe(true);
      expect(after).toContain("DC-01");
      const opacities = await page.evaluate((svg) => {
        const opacity = (element: Element | null): number =>
          element
            ? Number(element.getAttribute("opacity") ?? "1") *
              opacity(element.parentElement)
            : 1;
        const root = new DOMParser().parseFromString(
          svg,
          "image/svg+xml",
        ).documentElement;
        return {
          texts: Object.fromEntries(
            [...root.querySelectorAll("text")].map((text) => [
              text.textContent?.trim() ?? "",
              opacity(text),
            ]),
          ),
          glyphs: [...root.querySelectorAll("svg svg")].map(opacity).sort(),
        };
      }, dimmed.svgs[0] ?? "");
      expect(opacities.texts).toMatchObject({
        Attacker: 0.4,
        "WS-207": 1,
        "DC-01": 1,
        Mail: 1,
      });
      // One glyph of the five is faded with its box.
      expect(opacities.glyphs).toEqual([0.4, 1, 1, 1, 1]);
      // What is refused is refused before Mermaid draws: an icon outside
      // the list, an icon of another pack, a participant's icon, and a
      // size Mermaid would write into the drawing as no length.
      const refusals = await drawDiagrams(
        page,
        [
          'flowchart LR\n  A@{ icon: "deck:fingerprint", label: "Print" } --> B',
          'flowchart LR\n  A@{ icon: "deck:server" } --> B@{ icon: "mdi:server" }',
          'flowchart LR\n  A@{ icon: "server" } --> B',
          'sequenceDiagram\n  participant A\n  properties A: {"icon": "deck:server"}\n  A->>A: hi',
          'flowchart LR\n  A@{ icon: "deck:server", h: "abc" } --> B',
          'flowchart LR\n  A@{ icon: "deck:server", h: -20 } --> B',
          'flowchart LR\n  A@{ icon: "deck:server", w: .inf } --> B',
        ].map((text, index) => ({
          id: `icons-refused-${index}`,
          body: diagram(text),
        })),
      );
      expect(
        refusals.map((result) => (result.ok ? result.type : result.fault)),
      ).toEqual([
        { reason: "diagram_construct_refused", construct: "icon" },
        { reason: "diagram_construct_refused", construct: "icon" },
        { reason: "diagram_construct_refused", construct: "icon" },
        { reason: "diagram_construct_refused", construct: "icon" },
        { reason: "diagram_layout_failed", construct: null },
        { reason: "diagram_layout_failed", construct: null },
        { reason: "diagram_layout_failed", construct: null },
      ]);
      // No glyph came from outside the page, and the browser was handed
      // nothing it could not draw.
      expect(outside).toEqual([]);
      expect(errors).toEqual([]);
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

  // Report Composition RC-FIX-137, as far as the kit draws: what an analyst
  // sees of the lines, boxes and names, read from Mermaid's own drawing, whose
  // elements still say what they are.
  it("leads the lines of flowcharts and state diagrams around every box that is not their end, shows every arrow and covers no name, and does the same twice", async () => {
    const hosts = Array.from({ length: 80 }, (_, at) => at);
    const crowded = (direction: string, groups: number) =>
      [
        `flowchart ${direction}`,
        ...Array.from({ length: groups }, (_, group) => [
          `  subgraph G${group}[Network segment ${group}]`,
          ...hosts
            .filter((at) => at % (groups + 1) === group)
            .map((at) => `    N${at}[Host ${at}]`),
          "  end",
        ]).flat(),
        // A tree over every host, and as many arrows again across it.
        ...hosts
          .slice(1)
          .map((at) => `  N${Math.floor((at - 1) / 3)} --> N${at}`),
        ...hosts
          .slice(1)
          .map(
            (at) =>
              `  N${(at * 7) % 80} -->${at % 9 === 0 ? "|step|" : ""} N${(at * 29 + 5) % 80}`,
          ),
      ].join("\n");
    const zones = [
      "flowchart LR",
      "  subgraph outer[Headquarters and its branch offices]",
      "    subgraph inner[Servers]",
      "      direction TB",
      "      A[Mail] --> B[Files] --> C[Directory]",
      "      A --> C",
      "    end",
      "    D[Workstation] --> B",
      "  end",
      "  D --> outer",
      "  outer --> C",
      "  inner --> outer",
      "  E[Attacker] -->|phish| D",
      "  B -->|copy out| E",
      "  E --> E",
      "  E -->|again| D",
    ].join("\n");
    const states = [
      "stateDiagram-v2",
      "  [*] --> Active",
      "  state Active {",
      "    [*] --> Watching",
      "    Watching --> Hunting: new lead",
      "    Hunting --> Watching: nothing found",
      "    Watching --> Resting",
      "    Hunting --> Resting",
      "    --",
      "    [*] --> Logging",
      "    Logging --> Logging: again",
      "  }",
      "  Active --> Contained: host isolated",
      "  Hunting --> Contained",
      "  Contained --> [*]",
      "  note right of Contained: Two analysts",
      "  note left of Hunting: Ends when the lead is cold",
    ].join("\n");
    const near = [
      { box: "A", x: 420, y: 300 },
      { box: "B", x: 420, y: 340 },
      { box: "D", x: 560, y: 330 },
      { box: "E", x: 420, y: 90 },
    ];
    const cases = [
      { name: "down", text: crowded("TB", 0), positions: [] },
      { name: "right, in groups", text: crowded("LR", 4), positions: [] },
      { name: "zones", text: zones, positions: [] },
      { name: "zones placed", text: zones, positions: near },
      { name: "states", text: states, positions: [] },
      {
        name: "down placed",
        text: crowded("TB", 0),
        positions: hosts
          .filter((at) => at % 5 === 0)
          .map((at) => ({ box: `N${at}`, x: 90 + at * 30, y: 400 })),
      },
    ];
    const { page, context, outside, errors } = await openKit();
    try {
      const found = [];
      for (const item of cases) {
        await page.evaluate(async ({ text, positions }) => {
          const { kit } = globalThis as unknown as KitGlobal;
          kit.mermaid.registerLayoutLoaders([
            kit.slideLayout.slideLayoutLoader(kit.layout, () => positions),
          ]);
          kit.mermaid.initialize(kit.profile.deckMermaidProfile());
          const { svg } = await kit.mermaid.render("drawn", text);
          const holder = document.createElement("div");
          document.body.replaceChildren(holder);
          holder.innerHTML = svg;
          const root = holder.querySelector("svg") as SVGSVGElement;
          root.style.maxWidth = "none";
          root.setAttribute("width", `${root.viewBox.baseVal.width}`);
          root.setAttribute("height", `${root.viewBox.baseVal.height}`);
        }, item);
        const { covered, ...faults } = await page
          .locator("svg")
          .evaluate(drawnFaults, mermaidParts);
        found.push({
          name: item.name,
          ...faults,
          covered: item.positions.length > 0 ? [] : covered,
        });
      }
      expect(found).toEqual(
        [
          { name: "down", boxes: 80, lines: 158 },
          { name: "right, in groups", boxes: 80, lines: 158 },
          { name: "zones", boxes: 5, lines: 11 },
          { name: "zones placed", boxes: 5, lines: 11 },
          { name: "states", boxes: 11, lines: 13 },
          { name: "down placed", boxes: 80, lines: 158 },
        ].map((item) => ({ ...item, wrong: [], covered: [] })),
      );
      // dagre keeps the kit's distance between two boxes, and beside a box the
      // room for an arrow to itself and its label.
      const gaps = await page.evaluate(async () => {
        const { kit } = globalThis as unknown as KitGlobal;
        kit.mermaid.initialize(kit.profile.deckMermaidProfile());
        const gapsOf = async (text: string) => {
          const { svg } = await kit.mermaid.render("drawn", text);
          const holder = document.createElement("div");
          document.body.replaceChildren(holder);
          holder.innerHTML = svg;
          const root = holder.querySelector("svg") as SVGSVGElement;
          root.style.maxWidth = "none";
          root.setAttribute("width", `${root.viewBox.baseVal.width}`);
          const rects = [...root.querySelectorAll(".node")]
            .map((node) => node.getBoundingClientRect())
            .sort((a, b) => a.top - b.top || a.left - b.left)
            .slice(0, 2) as [DOMRect, DOMRect];
          return Math.round(rects[1].left - rects[0].right);
        };
        return [
          await gapsOf("flowchart TB\n  A --> C\n  B --> C\n"),
          await gapsOf(
            "flowchart TB\n  A --> C\n  A -->|again and again| A\n  B --> C\n",
          ),
        ];
      });
      expect(gaps[0]).toBe(30);
      expect(gaps[1]).toBeGreaterThan(150);

      const items = cases.map(({ name, text, positions }) => ({
        id: name.replaceAll(/\W/g, "-"),
        body: diagram(text, { positions }),
      }));
      const drawn = await drawDiagrams(page, items);
      expect(drawn.map((result) => result.ok)).toEqual(cases.map(() => true));
      expect(await drawDiagrams(page, items)).toEqual(drawn);
      expect(outside).toEqual([]);
      expect(errors).toEqual([]);
    } finally {
      await context.close();
    }
  });

  // Report Composition RC-FIX-136.
  it("moves no other box when one is placed by hand, and draws the same bytes again once it is not", async () => {
    const text = [
      "flowchart TD",
      "  A[Alert] --> B{Known?}",
      "  B --> C[Isolate]",
      "  B --> D[Ask]",
      "  subgraph G[Response]",
      "    C --> E[Image]",
      "  end",
      "  D --> E",
    ].join("\n");
    const { page, context } = await openKit();
    try {
      const [before, placed, after] = await drawDiagrams(
        page,
        [[], [{ box: "C", x: 500, y: 40 }], []].map((positions) => ({
          id: "moved",
          body: diagram(text, { positions }),
        })),
        { places: true },
      );
      if (!before?.ok || !placed?.ok) throw new Error("refused");
      expect(after).toEqual(before);
      // The places of both drawings, each in its own view.
      const boxes = (result: typeof before) =>
        new Map(
          result.places?.boxes.map(({ id, rect }) => [
            id,
            `${rect.x} ${rect.y} ${rect.width} ${rect.height}`,
          ]),
        );
      const [was, is] = [boxes(before), boxes(placed)];
      expect([...was.keys()].sort()).toEqual(["A", "B", "C", "D", "E"]);
      expect([...was].filter(([id, rect]) => is.get(id) !== rect)).toEqual([
        ["C", was.get("C")],
      ]);
    } finally {
      await context.close();
    }
  });

  it("draws a hand-placed flowchart to the same SVG bytes twice and keeps every box in place while reveals are hidden", async () => {
    const fixture = JSON.parse(
      await readFile(
        new URL(
          //cartulary:reads contracts/report-composition/fixtures/full-map.v3.json
          "../../../contracts/report-composition/fixtures/full-map.v3.json",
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
    // Every kind of text member holds markup: a line, a badge, a list item,
    // a bold run, a code run, a marker, a code block, a strip segment and a
    // table's cells.
    const content: TextNode[] = [
      paragraph(...hostile),
      bullets([badge("<b>1</b>", "red"), plain(hostile[1] ?? "")]),
      paragraph([bold(hostile[0] ?? ""), plain(" "), code(hostile[2] ?? "")]),
      {
        kind: "list",
        ordered: true,
        items: [{ marker: "<i>9.</i>", content: [italic("<u>slant</u>")] }],
      },
      codeBlock("<pre>{{ fenced }}</pre>"),
      strip(["<s>seg</s>", "grey"]),
      paragraph([swatch("<em>key</em>", "blue")]),
      table(
        [
          ["<th>head</th>", cell([badge("<b>2</b>", "red")])],
          [hostile[1] ?? "", hostile[2] ?? ""],
        ],
        { header: true },
      ),
    ];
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
                  text: { content, size: "normal" },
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
      for (const member of [
        "<b>1</b>",
        "<i>9.</i>",
        "<u>slant</u>",
        "<pre>{{ fenced }}</pre>",
        "<s>seg</s>",
        "<em>key</em>",
        "<th>head</th>",
        "<b>2</b>",
      ])
        expect(drawn.text).toContain(member);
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
          "em",
          "code",
          "pre",
          "img",
          "svg",
          "table",
          "tbody",
          "tr",
          "th",
          "td",
        ]),
      );
      expect(drawn.elements.filter((name) => name === "style")).toHaveLength(1);
      // Only the kit's class names, roles and layout styles: no handler,
      // source or address attribute.
      expect(new Set(drawn.attributes)).toEqual(
        new Set(["class", "role", "style"]),
      );
      expect(drawn.visible).toBeGreaterThan(0);
    } finally {
      await context.close();
    }
  });

  it("draws a code block in each language with its tokens in the kit's inks and every character where the same block in one color draws it, in time that grows in proportion to its text", async () => {
    const { page, context, outside, errors } = await openKit();
    const bound = deckLimits.textCharacters;
    const fill = (unit: string) => unit.repeat(Math.floor(bound / unit.length));
    // For each language: its sample; text whose characters are drawn as one
    // shape; a symbol as an emoji picker writes it, which is stored with a
    // selector and drawn without; and RC-FIX-130's hostile blocks at the
    // text bound, one pair repeated as one line and one character as many.
    const cases: { language: CodeLanguage; text: string }[] = [
      ...codeLanguages.map((language) => ({
        language,
        text: pieceText(codeSamples[language]),
      })),
      ...shapedCode.map(([language, pieces]) => ({
        language,
        text: pieceText(pieces),
      })),
      { language: "shell", text: '# \u26a0\ufe0f held\nls -l "\u2139\ufe0f"' },
      ...codeLanguages.flatMap((language) => [
        { language, text: fill("-'") },
        { language, text: fill("a\n") },
      ]),
    ];
    try {
      const drawn = await page.evaluate(
        async ({ blocks }) => {
          const global = globalThis as unknown as KitGlobal;
          const draw = async (text: string, language: string | null) => {
            const host = document.createElement("div");
            host.style.cssText =
              "position: absolute; left: 0; top: 0; width: 1280px; height: 720px;";
            document.body.appendChild(host);
            const root = host.attachShadow({ mode: "open" });
            const value = {
              slide_id: "s_code",
              title: "Code",
              notes: "",
              rows: [
                {
                  height: null,
                  columns: [
                    {
                      width: 12,
                      blocks: [
                        {
                          block_id: "b_code",
                          kind: "text",
                          step: 0,
                          dimmed: false,
                          height: null,
                          sources: [],
                          text: {
                            content: [{ kind: "code", text, language }],
                            size: "normal",
                          },
                          diagram: null,
                          image: null,
                        },
                      ],
                    },
                  ],
                },
              ],
            } as unknown as Slide;
            const result = global.kit.slide.drawSlide(root, value, 0, {
              diagrams: new Map(),
              images: new Map(),
            });
            await result.ready;
            await document.fonts.ready;
            const pre = root.querySelector("pre");
            if (!pre) throw new Error("no code block was drawn");
            // The box of each character of the block, in reading order.
            const boxes: number[][] = [];
            const walker = document.createTreeWalker(pre, NodeFilter.SHOW_TEXT);
            const range = document.createRange();
            for (let node = walker.nextNode(); node; node = walker.nextNode()) {
              const characters = node.nodeValue ?? "";
              for (let at = 0; at < characters.length; ) {
                const size = (characters.codePointAt(at) ?? 0) > 0xffff ? 2 : 1;
                range.setStart(node, at);
                range.setEnd(node, at + size);
                const box = range.getBoundingClientRect();
                boxes.push([box.x, box.y, box.width, box.height]);
                at += size;
              }
            }
            const style = getComputedStyle(pre);
            const box = pre.getBoundingClientRect();
            const drawing = {
              text: pre.textContent ?? "",
              boxes,
              box: [box.x, box.y, box.width, box.height],
              fill: style.backgroundColor,
              ink: style.color,
              font: style.font,
              // A string is text of the block itself, an object an element.
              children: [...pre.childNodes].map((node) =>
                node instanceof Element
                  ? {
                      name: node.localName,
                      attributes: node.getAttributeNames(),
                      classes: node.className,
                      text: node.textContent ?? "",
                      elements: node.childElementCount,
                      ink: getComputedStyle(node).color,
                      font: getComputedStyle(node).font,
                      fill: getComputedStyle(node).backgroundColor,
                    }
                  : (node.nodeValue ?? ""),
              ),
              elements: [...root.querySelectorAll("*")].map(
                (element) => element.localName,
              ),
            };
            host.remove();
            return drawing;
          };
          const out = [];
          for (const { text, language } of blocks)
            out.push({
              plain: await draw(text, null),
              colored: await draw(text, language),
            });
          return out;
        },
        { blocks: cases },
      );
      const rgb = (color: string) =>
        `rgb(${[1, 3, 5].map((at) => Number.parseInt(color.slice(at, at + 2), 16)).join(", ")})`;
      const kindOf = new Map<string, TokenKind>(
        tokenKinds.map((kind) => [`t-${kind}`, kind]),
      );
      const shown = new Set<TokenKind>();
      expect(drawn).toHaveLength(cases.length);
      drawn.forEach(({ plain, colored }, index) => {
        const drawnCase = cases[index];
        if (!drawnCase) return;
        const { language, text } = drawnCase;
        const where = `${language} ${JSON.stringify(text.slice(0, 24))}`;
        // A text that ends its last line holds the empty line after it with
        // one line break element, in either form.
        const breaks = (children: typeof plain.children) =>
          children.filter(
            (child) => typeof child !== "string" && child.name === "br",
          ).length;
        const ended = text.endsWith("\n") ? 1 : 0;
        for (const { children } of [plain, colored]) {
          expect(breaks(children), where).toBe(ended);
          expect(breaks(children.slice(-1)), where).toBe(ended);
        }
        const drawnPieces = (children: typeof plain.children) =>
          children.slice(0, children.length - ended);
        // In one color the block is its text, on the code fill.
        expect(drawnPieces(plain.children), where).toEqual([drawnText(text)]);
        expect(plain.fill, where).toBe(rgb(codeFill));
        expect(plain.ink, where).toBe(rgb(slideText));
        // Colored, it draws the same characters, each where it was, in a
        // box of the same size.
        expect(colored.text, where).toBe(plain.text);
        expect(colored.boxes, where).toEqual(plain.boxes);
        expect(colored.box, where).toEqual(plain.box);
        expect(colored.fill, where).toBe(plain.fill);
        expect(colored.ink, where).toBe(plain.ink);
        // Every element that coloring adds is the kit's: a span of one of
        // its six classes around text, in that kind's ink and the block's
        // own face, with no fill of its own.
        const pieces: CodePiece[] = drawnPieces(colored.children).map(
          (child) => {
            if (typeof child === "string") return child;
            const kind = kindOf.get(child.classes);
            expect(child.name, where).toBe("span");
            expect(child.attributes, where).toEqual(["class"]);
            expect(child.elements, where).toBe(0);
            expect(kind, `${where}: class ${child.classes}`).toBeDefined();
            if (!kind) return child.text;
            expect(child.ink, where).toBe(rgb(codeInk[kind]));
            expect(child.font, where).toBe(colored.font);
            expect(child.fill, where).toBe("rgba(0, 0, 0, 0)");
            shown.add(kind);
            return [kind, child.text];
          },
        );
        expect(colored.font, where).toBe(plain.font);
        expect(
          colored.elements.filter(
            (name) => !["style", "div", "pre", "span"].includes(name),
          ),
          where,
        ).toEqual(ended ? ["br"] : []);
        const sample = index < codeLanguages.length;
        if (sample)
          expect(pieces, where).toEqual(joinedPieces(codeSamples[language]));
        else if (index < codeLanguages.length + shapedCode.length)
          expect(pieces, where).toEqual(
            joinedPieces(shapedCode[index - codeLanguages.length]?.[1] ?? []),
          );
      });
      expect([...shown].sort()).toEqual([...tokenKinds].sort());
      // The selector is stored and not drawn, in a comment and in a string.
      const held = drawn[codeLanguages.length + shapedCode.length]?.colored;
      expect(held?.children).toEqual([
        { ...(held?.children[0] as object), text: "# \u26a0 held" },
        "\n",
        { ...(held?.children[2] as object), text: "ls" },
        " ",
        { ...(held?.children[4] as object), text: "-l" },
        " ",
        { ...(held?.children[6] as object), text: '"\u2139"' },
      ]);
      // Design 13.2: every ink, and the text of a block in one color, has a
      // contrast of at least 4.5:1 against the fill it is drawn on.
      for (const kind of tokenKinds)
        expect(contrast(codeInk[kind], codeFill), kind).toBeGreaterThanOrEqual(
          4.5,
        );
      expect(contrast(slideText, codeFill)).toBeGreaterThanOrEqual(4.5);
      // An ink tells a kind: no two kinds share one, none is the text's own
      // color, and none is the deck's red.
      const inks = [...tokenKinds.map((kind) => codeInk[kind]), slideText];
      expect(new Set(inks).size).toBe(inks.length);
      expect(inks).not.toContain(ink.red);

      // RC-FIX-130's measure for the drawing: a block's text repeated
      // sixteen times is drawn in less than sixty-four times the time of
      // the text once. Both sides are timed over the same amount of text,
      // sixteen drawings of the text and one of the text repeated, so the
      // one must take less than four times the sixteen.
      const ratios = await page.evaluate(
        ({ blocks }) => {
          const { drawText } = (globalThis as unknown as KitGlobal).kit.text;
          const timed = (text: string, language: string, drawings: number) => {
            const content = [
              { kind: "code", text, language },
            ] as unknown as TextNode[];
            const from = performance.now();
            for (let drawing = 0; drawing < drawings; drawing += 1)
              drawText(document, document.createElement("div"), content);
            return performance.now() - from;
          };
          return blocks.map(({ text, language }) => {
            const sixteen = text.repeat(16);
            let sixteenDrawings = timed(text, language, 16);
            let oneDrawing = timed(sixteen, language, 1);
            for (
              let again = 0;
              again < 12 && oneDrawing >= 2 * sixteenDrawings;
              again += 1
            ) {
              sixteenDrawings = Math.min(
                sixteenDrawings,
                timed(text, language, 16),
              );
              oneDrawing = Math.min(oneDrawing, timed(sixteen, language, 1));
            }
            return { language, sixteenDrawings, oneDrawing };
          });
        },
        { blocks: cases.slice(-2 * codeLanguages.length) },
      );
      expect(ratios).toHaveLength(2 * codeLanguages.length);
      for (const { language, sixteenDrawings, oneDrawing } of ratios) {
        expect(sixteenDrawings, language).toBeGreaterThan(0);
        expect(
          oneDrawing,
          `${language}: sixteen drawings took ${sixteenDrawings} ms`,
        ).toBeLessThan(4 * sixteenDrawings);
      }
      expect(outside).toEqual([]);
      expect(errors).toEqual([]);
    } finally {
      await context.close();
    }
  }, 240_000);

  it("gives a line without drawn characters the room of a line, so nothing after it is drawn over it", async () => {
    const { page, context, outside, errors } = await openKit();
    const selector = "\ufe0f";
    // Each content with a line that draws no character, and the same content
    // with a character in that line, which must leave what follows in place.
    const cases: { name: string; held: TextNode[]; filled: TextNode[] }[] = [
      {
        name: "an item with nothing in it",
        held: [bullets("one", "", "three")],
        filled: [bullets("one", "x", "three")],
      },
      {
        name: "a numbered item with nothing in it",
        held: [numbered(1, "one", "", "three")],
        filled: [numbered(1, "one", "x", "three")],
      },
      {
        name: "an item that holds only a badge in the margin",
        held: [bullets([badge("1", "red")], "two")],
        filled: [bullets([badge("1", "red"), plain("x")], "two")],
      },
      {
        name: "an item that holds only a selector",
        held: [bullets([plain(selector)], "two")],
        filled: [bullets([plain("x")], "two")],
      },
      {
        name: "a paragraph that holds only a selector",
        held: [paragraph([bold(selector)])],
        filled: [paragraph([bold("x")])],
      },
      {
        name: "a paragraph whose last line holds only a selector",
        held: [paragraph("one", [plain(selector)])],
        filled: [paragraph("one", "x")],
      },
      {
        name: "a paragraph whose first line holds only a selector",
        held: [paragraph([plain(selector)], "two")],
        filled: [paragraph("x", "two")],
      },
      {
        name: "a code block with no text",
        held: [codeBlock("")],
        filled: [codeBlock("x")],
      },
      {
        name: "a code block that ends in a line end",
        held: [codeBlock("one\n")],
        filled: [codeBlock("one\nx")],
      },
      {
        name: "a colored code block that ends in a line end",
        held: [codeBlock("ls -l\n", "shell")],
        filled: [codeBlock("ls -l\nx", "shell")],
      },
      {
        name: "a strip whose segment holds only a selector",
        held: [strip([selector, "grey"])],
        filled: [strip(["x", "grey"])],
      },
      // What the builder's editor shows while the caret stands in it and no
      // stored text holds.
      {
        name: "a paragraph with no line",
        held: [paragraph()],
        filled: [paragraph("x")],
      },
      {
        name: "a paragraph whose last line is empty",
        held: [paragraph("one", "")],
        filled: [paragraph("one", "x")],
      },
      {
        name: "a paragraph whose first line is empty",
        held: [paragraph("", "two")],
        filled: [paragraph("x", "two")],
      },
      {
        name: "a strip segment with no text",
        held: [strip(["", "grey"])],
        filled: [strip(["x", "grey"])],
      },
      {
        name: "a table row with nothing in any cell",
        held: [
          table([
            ["", ""],
            ["one", ""],
          ]),
        ],
        filled: [
          table([
            ["x", ""],
            ["one", ""],
          ]),
        ],
      },
      {
        name: "a table cell whose last line is empty",
        held: [table([[{ lines: [[plain("one")], []] }, ""]])],
        filled: [table([[cell("one", "x"), ""]])],
      },
    ];
    const last = paragraph("what follows");
    try {
      const drawn = await page.evaluate(
        async ({ contents }) => {
          const { drawSlide } = (globalThis as unknown as KitGlobal).kit.slide;
          await document.fonts.ready;
          return contents.map((content) => {
            const host = document.createElement("div");
            document.body.appendChild(host);
            const root = host.attachShadow({ mode: "open" });
            const block = {
              block_id: "b_lines",
              kind: "text",
              step: 0,
              dimmed: false,
              height: null,
              sources: [],
              text: { content, size: "normal" },
              diagram: null,
              image: null,
            };
            drawSlide(
              root,
              {
                slide_id: "s_lines",
                title: "Lines",
                notes: "",
                rows: [
                  { height: null, columns: [{ width: 12, blocks: [block] }] },
                ],
              } as unknown as Slide,
              0,
              { diagrams: new Map(), images: new Map() },
            );
            const text = root.querySelector(".text");
            if (!text) throw new Error("no text block was drawn");
            // Where each node of the content starts, each item of a list
            // too, and where the block ends.
            const places = [
              ...text.children,
              ...text.querySelectorAll(".item"),
            ].map((node) => node.getBoundingClientRect().top);
            const drawing = {
              places,
              end: text.getBoundingClientRect().bottom,
              text: text.textContent,
            };
            host.remove();
            return drawing;
          });
        },
        {
          contents: cases.flatMap(({ held, filled }) => [
            [...held, last],
            [...filled, last],
          ]),
        },
      );
      expect(drawn).toHaveLength(2 * cases.length);
      cases.forEach(({ name }, index) => {
        const held = drawn[2 * index];
        const filled = drawn[2 * index + 1];
        if (!held || !filled) return;
        expect(held.places, name).toEqual(filled.places);
        expect(held.end, name).toBe(filled.end);
        // The line's room is no character.
        expect(held.text, name).toBe(filled.text?.replace("x", ""));
      });
      expect(outside).toEqual([]);
      expect(errors).toEqual([]);
    } finally {
      await context.close();
    }
  }, 60_000);

  it("draws a table as rows, heading cells and cells, each column its part of the width whatever its cells hold, with nothing drawn outside a cell", async () => {
    const { page, context, outside, errors } = await openKit();
    const long = "abcdefghijklmnopqrstuvwxyz012345".repeat(2);
    const widths = [1, 30, 100];
    // What each of the nine cells below the headings holds: nothing, two
    // lines, every kind of run, a badge, a swatch and letters without a space
    // (RC-FIX-133).
    const held = table(
      [
        ["Time", "Host", "What happened"],
        ["", cell("WS207", "10.0.4.207"), ""],
        [
          long,
          long,
          cell([plain("ran "), bold("whoami"), italic(" as "), code("svc_a")]),
        ],
        [
          cell([badge("KEY STEP", "red")]),
          cell([badge("KEY STEP", "red"), plain("first")]),
          cell([swatch("Compromised", "red")]),
        ],
      ],
      { header: true, widths },
    );
    const emptied = table(
      Array.from({ length: 4 }, () => ["", "", ""]),
      { widths },
    );
    const sizes = ["small", "normal", "large"] as const;
    try {
      const drawn = await page.evaluate(
        async ({ cases }) => {
          const { drawSlide } = (globalThis as unknown as KitGlobal).kit.slide;
          await document.fonts.ready;
          return cases.map(({ content, size }) => {
            const host = document.createElement("div");
            host.style.cssText =
              "position: absolute; left: 0; top: 0; width: 1280px; height: 720px;";
            document.body.appendChild(host);
            const root = host.attachShadow({ mode: "open" });
            const block = {
              block_id: "b_table",
              kind: "text",
              step: 0,
              dimmed: false,
              height: null,
              sources: [],
              text: { content, size },
              diagram: null,
              image: null,
            };
            drawSlide(
              root,
              {
                slide_id: "s_table",
                title: "Table",
                notes: "",
                rows: [
                  { height: null, columns: [{ width: 12, blocks: [block] }] },
                ],
              } as unknown as Slide,
              0,
              { diagrams: new Map(), images: new Map() },
            );
            const text = root.querySelector(".text");
            const table = root.querySelector("table");
            if (!text || !table) throw new Error("no table was drawn");
            const box = (element: Element) => {
              const { left, top, right, bottom } =
                element.getBoundingClientRect();
              return { left, top, right, bottom };
            };
            const rows = [...table.querySelectorAll("tr")].map((row) =>
              [...row.children].map((cell) => {
                const range = document.createRange();
                range.selectNodeContents(cell);
                const style = getComputedStyle(cell);
                return {
                  tag: cell.localName,
                  role: cell.getAttribute("role"),
                  box: box(cell),
                  text: cell.textContent,
                  weight: style.fontWeight,
                  fill: style.backgroundColor,
                  clips:
                    style.overflowX === "clip" && style.overflowY === "clip",
                  // How far anything in the cell reaches past its edges.
                  past: Math.max(
                    0,
                    ...[...range.getClientRects()].flatMap((rect) => {
                      const edge = cell.getBoundingClientRect();
                      return [
                        edge.left - rect.left,
                        edge.top - rect.top,
                        rect.right - edge.right,
                        rect.bottom - edge.bottom,
                      ];
                    }),
                  ),
                };
              }),
            );
            const drawing = {
              text: box(text),
              table: box(table),
              roles: [table, ...table.querySelectorAll("tbody, tr")].map(
                (element) => element.getAttribute("role"),
              ),
              rows,
            };
            host.remove();
            return drawing;
          });
        },
        {
          cases: sizes.flatMap((size) => [
            { content: [held], size },
            { content: [emptied], size },
          ]),
        },
      );
      expect(drawn).toHaveLength(2 * sizes.length);
      sizes.forEach((size, index) => {
        const filled = drawn[2 * index];
        const empty = drawn[2 * index + 1];
        if (!filled || !empty) return;
        // The whole width of the block, and each column its entry's part of
        // it, to the kit's one-pixel lines.
        expect(filled.table.left, size).toBeCloseTo(filled.text.left, 1);
        expect(filled.table.right, size).toBeCloseTo(filled.text.right, 1);
        const whole = filled.table.right - filled.table.left - 1;
        for (const row of filled.rows)
          row.forEach(({ box }, column) => {
            const part = (whole * (widths[column] ?? 0)) / 131;
            expect(Math.abs(box.right - box.left - part), size).toBeLessThan(
              0.1,
            );
          });
        // Nothing a cell holds moves a column.
        expect(
          filled.rows.map((row) => row.map(({ box }) => [box.left, box.right])),
          size,
        ).toEqual(
          empty.rows.map((row) => row.map(({ box }) => [box.left, box.right])),
        );
        // Each row is one line of cells of one height, below the last.
        filled.rows.forEach((row, at) => {
          const above = filled.rows[at - 1]?.[0];
          for (const { box } of row) {
            expect(box.top, size).toBe(row[0]?.box.top);
            expect(box.bottom, size).toBe(row[0]?.box.bottom);
            expect(box.bottom - box.top, size).toBeGreaterThan(10);
            if (above) expect(box.top, size).toBeCloseTo(above.box.bottom, 3);
          }
        });
        // A cell with room for its text holds all of it; one too narrow cuts
        // what reaches past its edge.
        for (const row of filled.rows)
          row.forEach((cell, column) => {
            expect(cell.clips, size).toBe(true);
            if (column === 2) expect(cell.past, cell.text).toBeLessThan(0.1);
          });
        expect(filled.rows[2]?.[1]?.past, size).toBeLessThan(0.1);
        expect(filled.rows.map((row) => row.map(({ text }) => text))).toEqual([
          ["Time", "Host", "What happened"],
          ["", "WS20710.0.4.207", ""],
          [long, long, "ran whoami as svc_a"],
          ["KEY STEP", "KEY STEPfirst", "Compromised"],
        ]);
        // The first row's cells are headings, told apart by their weight as
        // well as their fill, and each part says what it is.
        expect(filled.roles).toEqual([
          "table",
          "rowgroup",
          ...Array.from({ length: 4 }, () => "row"),
        ]);
        filled.rows.forEach((row, at) => {
          for (const { tag, role, weight } of row)
            expect([tag, role, weight], size).toEqual(
              at === 0 ? ["th", "columnheader", "700"] : ["td", "cell", "400"],
            );
        });
        expect(filled.rows[0]?.[0]?.fill).not.toBe(filled.rows[1]?.[0]?.fill);
        // Without a header row every cell is an ordinary one.
        for (const { tag, role, weight } of empty.rows.flat())
          expect([tag, role, weight], size).toEqual(["td", "cell", "400"]);
      });
      expect(outside).toEqual([]);
      expect(errors).toEqual([]);
    } finally {
      await context.close();
    }
  }, 60_000);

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
        content: [
          numbered(1, ...Array.from({ length: lines }, () => "Timed event")),
        ],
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
      text: { content: [paragraph(block_id)], size: "normal" },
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
      ...content: TextNode[]
    ): TextBlock => ({
      block_id,
      kind: "text",
      step,
      dimmed: false,
      height: null,
      sources: [],
      text: { content, size: "normal" },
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
                text("b_first", 0, paragraph("First")),
                text("b_later", 1, paragraph("Later"), bullets("one", "two")),
                text("b_last", 0, paragraph("Last")),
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

      // A diagram that fits its content keeps its own size while the slide has
      // room for it. A higher one is drawn whole at the height of the slide's
      // body, its mark with it, and is not cut at the slide's foot.
      const diagram: DiagramBlock = {
        block_id: "b_map",
        kind: "diagram",
        step: 0,
        dimmed: false,
        height: null,
        sources: [],
        text: null,
        diagram: {
          mermaid: "flowchart TB\n  A --> B\n",
          positions: [],
          reveals: [],
          dimmed_boxes: [],
          marks: [
            {
              kind: "box",
              step: 0,
              color: "red",
              x: 0,
              y: 1400,
              w: 400,
              h: 100,
              text: "",
            },
          ],
        },
        image: null,
      };
      const drawnAt = (height: number) =>
        page.evaluate(
          ({ value, height }) => {
            const global = globalThis as unknown as KitGlobal;
            const host = document.createElement("div");
            host.style.cssText =
              "position: absolute; left: 0; top: 0; width: 1280px; height: 720px;";
            document.body.appendChild(host);
            const root = host.attachShadow({ mode: "open" });
            const drawn = global.kit.slide.drawSlide(root, value, 0, {
              diagrams: new Map([
                [
                  "b_map",
                  {
                    ok: true,
                    type: "flowchart",
                    svgs: [
                      `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 ${height}"/>`,
                    ],
                    revealSteps: [],
                    places: null,
                    misreadLine: null,
                  },
                ],
              ]),
              images: new Map(),
            });
            const box = (selector: string) => {
              const rect = root
                .querySelector(selector)
                ?.getBoundingClientRect();
              if (!rect) throw new Error(`missing ${selector}`);
              return { top: rect.top, width: rect.width, height: rect.height };
            };
            const state = {
              body: box(".body"),
              drawing: box(".drawing"),
              mark: box(".marks rect"),
            };
            drawn.dispose();
            host.remove();
            return state;
          },
          {
            value: {
              ...slide,
              rows: [
                { height: null, columns: [{ width: 12, blocks: [diagram] }] },
              ],
            },
            height,
          },
        );
      const short = await drawnAt(300);
      expect(short.drawing.height).toBeCloseTo(300, 1);
      const high = await drawnAt(1500);
      expect(high.drawing.top).toBeCloseTo(high.body.top, 1);
      // The body's height is taken in whole pixels.
      expect(high.drawing.height).toBeCloseTo(high.body.height, 0);
      const shown = high.drawing.height / 1500;
      expect(high.mark.width).toBeCloseTo(400 * shown, 1);
      expect(high.mark.top + high.mark.height).toBeCloseTo(
        high.drawing.top + high.drawing.height,
        1,
      );
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  });

  it("draws symbols, arrows, emoji and characters no font holds from the deck's own files in every text style, and draws no variation selector", async () => {
    const { page, context, outside } = await openKit();
    // A check mark, an arrow, a flag, a fire and an information sign: one
    // from each of the four files beyond Liberation, the last two from one.
    const symbols = "\u2713 \u21d2 \u2691 \u{1f525} \u2139";
    const picked = "\u26a0\ufe0f";
    const content: TextNode[] = [
      bullets(
        symbols,
        [bold(symbols)],
        [italic(symbols)],
        [code(symbols)],
        // A Han character and an Arabic letter: no deck file draws either.
        "\u6f22 \u0633",
        // A double bar: Liberation Sans holds it and Liberation Mono does not.
        [code("\u6f22 \u2016")],
        "\u26a0\ufe0f next",
        "\u26a0 next",
        "\u6f22\ufe00x",
        "\u2139\ufe0e \u6f22\u{e0100}y",
        // A warning sign as an emoji picker writes it, in every other place
        // a text block draws text.
        [
          bold(`${picked} bold`),
          plain(" "),
          italic(`${picked} slant`),
          plain(" "),
          code(`${picked} code`),
        ],
        [badge(picked, "red"), plain("badge")],
      ),
      paragraph([plain("Key "), swatch(`${picked} key`, "blue")]),
      strip([`${picked} one`, "grey"], ["two", "red"]),
      codeBlock(`${picked} pre`),
    ];
    // And in the three places an image block draws text.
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
        badge: { label: picked, color: "red" },
        alt: "Alert export",
        caption: `${picked} caption`,
        marks: [
          {
            kind: "label",
            step: 0,
            color: "navy",
            x: 600,
            y: 200,
            w: 300,
            h: 0,
            text: `${picked} label`,
          },
        ],
      },
    };
    const slide: Slide = {
      slide_id: "s_symbols",
      title: "\u26a0\ufe0f \u2713 Findings",
      notes: "",
      rows: [
        {
          height: null,
          columns: [
            {
              width: 8,
              blocks: [
                {
                  block_id: "b_text",
                  kind: "text",
                  step: 0,
                  dimmed: false,
                  height: null,
                  sources: [],
                  text: { content, size: "normal" },
                  diagram: null,
                  image: null,
                },
              ],
            },
            { width: 4, blocks: [picture] },
          ],
        },
      ],
    };
    try {
      const bytes = png(1600, 400).toString("base64");
      // Each element that holds text of its own, in document order.
      const holders = await page.evaluate(
        async ({ value, image }) => {
          const global = globalThis as unknown as KitGlobal & {
            holders: Element[];
          };
          const host = document.createElement("div");
          host.style.cssText =
            "position: absolute; left: 0; top: 0; width: 1280px; height: 720px;";
          document.body.appendChild(host);
          const root = host.attachShadow({ mode: "open" });
          const result = global.kit.slide.drawSlide(root, value, 0, {
            diagrams: new Map(),
            images: new Map([
              [
                "b_shot",
                Uint8Array.from(atob(image), (character) =>
                  character.charCodeAt(0),
                ),
              ],
            ]),
          });
          await result.ready;
          await document.fonts.ready;
          const ownText = (element: Element) =>
            [...element.childNodes]
              .filter((node) => node.nodeType === Node.TEXT_NODE)
              .map((node) => node.nodeValue ?? "")
              .join("");
          global.holders = [...root.querySelectorAll("*")].filter(
            (element) =>
              element.localName !== "style" && ownText(element) !== "",
          );
          return global.holders.map((element) => ({
            name: element.localName,
            text: ownText(element),
            width: element.getBoundingClientRect().width,
          }));
        },
        { value: slide, image: bytes },
      );
      const session = await context.newCDPSession(page);
      await session.send("DOM.enable");
      await session.send("CSS.enable");
      await session.send("DOM.getDocument", { depth: 0 });
      // The font files Chromium drew each holder's own text from, with the
      // number of glyphs from each.
      const drawn: {
        name: string;
        text: string;
        width: number;
        fonts: Record<string, number>;
      }[] = [];
      for (const [index, holder] of holders.entries()) {
        const { result } = await session.send("Runtime.evaluate", {
          expression: `globalThis.holders[${index}]`,
        });
        const { nodeId } = await session.send("DOM.requestNode", {
          objectId: result.objectId ?? "",
        });
        const { fonts } = await session.send("CSS.getPlatformFontsForNode", {
          nodeId,
        });
        // Nothing is drawn from a font of the machine the page runs on.
        expect(
          fonts.filter((font) => !font.isCustomFont),
          holder.text,
        ).toEqual([]);
        drawn.push({
          ...holder,
          fonts: Object.fromEntries(
            fonts.map((font) => [font.postScriptName, font.glyphCount]),
          ),
        });
      }
      const beyond = {
        "NotoSansSymbols2-Regular": 1,
        "NotoSansMath-Regular": 1,
        "NotoSansSymbols-Regular": 1,
        "NotoEmoji-Regular": 2,
      };
      const of = (name: string, text: string) =>
        drawn.filter((entry) => entry.name === name && entry.text === text);
      // The same four files draw the symbols in every style; the spaces
      // between them come from the style's own Liberation file.
      expect(of("span", symbols).map((entry) => entry.fonts)).toEqual([
        { ...beyond, LiberationSans: 4 },
      ]);
      expect(of("strong", symbols).map((entry) => entry.fonts)).toEqual([
        { ...beyond, "LiberationSans-Bold": 4 },
      ]);
      expect(of("em", symbols).map((entry) => entry.fonts)).toEqual([
        { ...beyond, "LiberationSans-Italic": 4 },
      ]);
      expect(of("code", symbols).map((entry) => entry.fonts)).toEqual([
        { ...beyond, LiberationMono: 4 },
      ]);
      // A character no file holds is drawn from the file of boxes, an Arabic
      // letter among them: the mathematics file holds it and is not asked.
      expect(of("span", "\u6f22 \u0633").map((entry) => entry.fonts)).toEqual([
        { "AND-Regular": 2, LiberationSans: 1 },
      ]);
      // Mono text looks in Liberation Sans before it looks further.
      expect(of("code", "\u6f22 \u2016").map((entry) => entry.fonts)).toEqual([
        { "AND-Regular": 1, LiberationMono: 1, LiberationSans: 1 },
      ]);
      // A character with a selector is drawn as the character alone: one
      // glyph of the deck's file, the same width, and nothing over the next
      // letter.
      const warnings = of("span", "\u26a0 next");
      expect(warnings.map((entry) => entry.fonts)).toEqual([
        { "NotoSansSymbols2-Regular": 1, LiberationSans: 5 },
        { "NotoSansSymbols2-Regular": 1, LiberationSans: 5 },
      ]);
      expect(warnings[0]?.width).toBe(warnings[1]?.width);
      expect(of("span", "\u6f22x").map((entry) => entry.fonts)).toEqual([
        { "AND-Regular": 1, LiberationSans: 1 },
      ]);
      expect(of("span", "\u2139 \u6f22y").map((entry) => entry.fonts)).toEqual([
        { "NotoEmoji-Regular": 1, "AND-Regular": 1, LiberationSans: 2 },
      ]);
      const [title] = of("div", "\u26a0 \u2713 Findings");
      expect(title?.fonts["NotoSansSymbols2-Regular"]).toBe(2);
      // Every place that draws text drew the sign without its selector:
      // bold, slanted and code text, a badge, a key's words, a strip's
      // segment, a code block, and an image's badge, caption and label.
      const texts = drawn.map((entry) => entry.text.trim());
      for (const place of [
        "bold",
        "slant",
        "code",
        "key",
        "one",
        "pre",
        "caption",
        "label",
      ])
        expect(texts.filter((text) => text === `\u26a0 ${place}`)).toHaveLength(
          1,
        );
      expect(texts.filter((text) => text === "\u26a0")).toHaveLength(2);
      // The slide was stored with selectors, and none is drawn anywhere.
      expect(JSON.stringify(content)).toMatch(/\p{Variation_Selector}/u);
      expect(slide.title).toMatch(/\p{Variation_Selector}/u);
      for (const entry of drawn)
        expect(entry.text).not.toMatch(/\p{Variation_Selector}/u);
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  });

  it("draws a diagram from its text without variation selectors, to the bytes of the same text typed without them, and offers a flowchart for editing by drawing while only its labels hold one", async () => {
    const { page, context, outside } = await openKit();
    const body = (mermaid: string): DiagramBody => ({
      mermaid,
      positions: [],
      reveals: [],
      dimmed_boxes: [],
      marks: [],
    });
    const flowchart = (warning: string, information: string, name = "a") =>
      [
        "flowchart LR",
        `  ${name}["${warning} Alert"] -->|${information} seen| b["Note"]`,
        `  subgraph g["${warning} Zone"]`,
        "    b",
        "  end",
      ].join("\n");
    const sequence = (warning: string) =>
      [
        "sequenceDiagram",
        `  participant A as ${warning} Analyst`,
        `  A->>A: ${warning} check`,
      ].join("\n");
    try {
      const [typed, plain, named, sequenceTyped, sequencePlain] =
        await page.evaluate(
          async (list) => {
            const { kit } = globalThis as unknown as KitGlobal;
            const drawer = kit.diagram.createDiagramDrawer(
              document,
              kit.mermaid,
              kit.layout,
            );
            const results: DiagramResult[] = [];
            for (const item of list)
              results.push(
                await drawer.draw(item.body, "d_selectors", {
                  places: item.places,
                }),
              );
            return results;
          },
          [
            {
              body: body(flowchart("\u26a0\ufe0f", "\u2139\ufe0e")),
              places: true,
            },
            { body: body(flowchart("\u26a0", "\u2139")), places: true },
            // The box's name, not its label, holds the selector.
            {
              body: body(flowchart("\u26a0", "\u2139", "a\ufe00")),
              places: true,
            },
            { body: body(sequence("\u26a0\ufe0f")), places: false },
            { body: body(sequence("\u26a0")), places: false },
          ],
        );
      if (!typed?.ok || !plain?.ok || !named?.ok)
        throw new Error("a flowchart was not drawn");
      if (!sequenceTyped?.ok || !sequencePlain?.ok)
        throw new Error("a sequence diagram was not drawn");
      expect(typed.svgs).toEqual(plain.svgs);
      expect(sequenceTyped.svgs).toEqual(sequencePlain.svgs);
      for (const svg of [...typed.svgs, ...sequenceTyped.svgs]) {
        expect(svg).toContain("\u26a0");
        expect(svg).not.toMatch(/\p{Variation_Selector}/u);
      }
      // The reader reads the stored labels as they are drawn, so both texts
      // are offered for editing by drawing.
      expect(typed.places).not.toBeNull();
      expect(typed.misreadLine).toBeNull();
      expect(plain.misreadLine).toBeNull();
      // Mermaid drew the box under the name without the selector; the reader
      // reads the name as stored, so that line is not offered for drawing.
      expect(named.svgs).toEqual(plain.svgs);
      expect(named.misreadLine).toBe(2);
      expect(outside).toEqual([]);
    } finally {
      await context.close();
    }
  });
});
