import { readFile } from "node:fs/promises";
import { createRequire, stripTypeScriptTypes } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { type Browser, chromium, type Page } from "playwright-chromium";
import { afterAll, beforeAll, describe, expect, it } from "vitest";

import {
  deckFontAsset,
  deckFontBase,
} from "../test-support/deck-font-files.ts";
import type { DiagramResult } from "./diagram.ts";
import type { Block, DiagramBody, Slide } from "./document.ts";

// Admission runs in the page that shows a slide, so it is tested in Chromium
// on what the kit's drawer emits there: each diagram type and a
// hand-placed flowchart with reveals, drawn with the pinned Mermaid and the
// deck fonts. Every request the page makes is answered here.
const origin = "http://admit-svg.test";
const kitDirectory = path.dirname(fileURLToPath(import.meta.url));
const mermaidDirectory = path.dirname(
  createRequire(import.meta.url).resolve("mermaid/dist/mermaid.esm.mjs"),
);

const page = `<!doctype html>
<html><head><meta charset="utf-8"><title>Admission</title></head><body>
<script type="module">
import mermaid from "/mermaid/mermaid.esm.mjs";
import * as common from "/mermaid/chunks/mermaid.esm/chunk-WA6RL3DZ.mjs";
import * as dagre from "/mermaid/chunks/mermaid.esm/dagre-WMVPSHVI.mjs";
import { createDiagramDrawer } from "/kit/diagram.ts";
import { admitDeckSVG } from "/kit/admit-svg.ts";
import { installDeckFonts } from "/kit/fonts.ts";
await installDeckFonts(document, { kind: "url", base: "${deckFontBase}" });
const drawer = createDiagramDrawer(document, mermaid, {
  clusterDb: common.clusterDb,
  createCommonLayoutRenderer: common.createCommonLayoutRenderer,
  sortNodesByHierarchy: common.sortNodesByHierarchy,
  measureDagreLayout: dagre.measureDagreLayout,
  prepareLayoutForDagre: dagre.prepareLayoutForDagre,
  runDagreLayoutCore: dagre.runDagreLayoutCore,
});
globalThis.kit = { drawer, admit: (text) => admitDeckSVG(document, text) };
document.body.dataset.ready = "true";
</script>
</body></html>`;

interface KitGlobal {
  kit: {
    drawer: { draw(body: DiagramBody, id: string): Promise<DiagramResult> };
    admit(text: string): string | null;
  };
}

async function asset(
  pathname: string,
): Promise<{ type: string; body: string | Buffer } | null> {
  if (pathname === "/") return { type: "text/html; charset=utf-8", body: page };
  const font = await deckFontAsset(pathname);
  if (font) return font;
  const kit = /^\/kit\/((?:generated\/)?[a-z-]+)\.ts$/.exec(pathname);
  if (kit?.[1] && !kit[1].endsWith(".test"))
    return {
      type: "text/javascript; charset=utf-8",
      body: stripTypeScriptTypes(
        //cartulary:reads packages/slide-kit/src
        await readFile(path.join(kitDirectory, `${kit[1]}.ts`), "utf8"),
      ),
    };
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
let kitPage: Page;
const outside: string[] = [];
beforeAll(async () => {
  browser = await chromium.launch();
  const context = await browser.newContext({
    viewport: { width: 1280, height: 720 },
    serviceWorkers: "block",
  });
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
  kitPage = await context.newPage();
  await kitPage.goto(`${origin}/`);
  await kitPage.waitForFunction(() => document.body.dataset.ready === "true");
});
afterAll(async () => {
  await browser?.close();
});

const admit = (texts: string[]) =>
  kitPage.evaluate(
    (list) =>
      list.map((text) => (globalThis as unknown as KitGlobal).kit.admit(text)),
    texts,
  );

const svg = (content: string, root = 'viewBox="0 0 120 40"') =>
  `<svg xmlns="http://www.w3.org/2000/svg" ${root}>${content}</svg>\n`;

describe("deck SVG admission in Chromium", () => {
  it("returns every drawing the deck converter emits for each diagram type and a placed flowchart with reveals unchanged", async () => {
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
    const placed = fixture.slides
      .flatMap((slide) => slide.rows)
      .flatMap((row) => row.columns)
      .flatMap((column) => column.blocks)
      .find(
        (item): item is Extract<Block, { kind: "diagram" }> =>
          item.kind === "diagram",
      );
    if (!placed) throw new Error("missing diagram");
    const body = (mermaid: string): DiagramBody => ({
      mermaid,
      positions: [],
      reveals: [],
      dimmed_boxes: [],
      marks: [],
    });
    const bodies = [
      body(
        "flowchart LR\n  A[Start] --> B{Choice}\n  B -->|yes| C([Done])\n  B -.->|no| A\n  classDef hot fill:#fdd,stroke:#b3261e,stroke-width:3px\n  class C hot",
      ),
      body(
        "sequenceDiagram\n  autonumber\n  actor Attacker\n  participant VPN as VPN gateway\n  Attacker->>VPN: Login attempt\n  VPN-->>Attacker: Denied\n  Note over Attacker,VPN: Spray fails",
      ),
      body(
        "gantt\n  dateFormat YYYY-MM-DD\n  axisFormat %d %b\n  section VPN\n  Stolen session :crit, s1, 2026-11-03, 1d\n  section Response\n  Cleanup :active, after s1, 2d",
      ),
      body(
        "timeline\n  title Week one\n  3 Nov : Phishing : Session stolen\n  4 Nov : Hash reused",
      ),
      body(
        "stateDiagram-v2\n  [*] --> Open\n  Open --> Contained : isolate\n  Contained --> [*]\n  note right of Open : Under watch",
      ),
      // Bars beside a line with a legend, bars drawn sideways, and a pie.
      body(
        'xychart\n  title "Failures and lockouts"\n  x-axis "Day" ["3 Nov", "4 Nov", "5 Nov"]\n  y-axis "Count" 0 --> 500\n  bar "Failures" [42, 61, 480]\n  line "Lockouts" [2, 5, 120]',
      ),
      body(
        'xychart horizontal\n  title "Hosts by findings"\n  x-axis ["WS-014", "FS-02", "DC-01"]\n  y-axis "Findings"\n  bar [14, 9, 3]',
      ),
      body(
        'pie showData\n  title Initial access by vector\n  "Phishing" : 62\n  "Stolen credentials" : 27\n  "Exposed service" : 11',
      ),
      // A quadrant chart, a Sankey and a fishbone.
      body(
        "quadrantChart\n  title Findings by effort and risk\n  x-axis Low effort --> High effort\n  y-axis Low risk --> High risk\n  quadrant-1 Plan\n  quadrant-2 Fix now\n  quadrant-3 Accept\n  quadrant-4 Watch\n  VPN without MFA: [0.2, 0.9]\n  Flat network: [0.85, 0.8]\n  Weak log retention: [0.35, 0.3]",
      ),
      body(
        "sankey\n\nWS-014,FS-02,12\nWS-014,DC-01,3\nWS-020,FS-02,7\nFS-02,Staging,18\nDC-01,Staging,2\nStaging,203.0.113.7,14\nStaging,198.51.100.9,6",
      ),
      body(
        "ishikawa\n  Data left the network\n    People\n      Shared admin password\n    Technology\n      Flat network\n        Vendor exception\n      No DLP",
      ),
      placed.diagram,
    ];
    const drawings = await kitPage.evaluate(async (list) => {
      const { kit } = globalThis as unknown as KitGlobal;
      const svgs: string[] = [];
      for (const [index, item] of list.entries()) {
        const result = await kit.drawer.draw(item, `admit-${index}`);
        if (!result.ok) throw new Error(JSON.stringify(result.fault));
        svgs.push(...result.svgs);
      }
      return svgs;
    }, bodies);
    expect(drawings.length).toBe(11 + placed.diagram.reveals.length + 1);
    expect(await admit(drawings)).toEqual(drawings);
    expect(outside).toEqual([]);
  });

  it("refuses scripts, links, foreign content, images, styles, markers, identifiers and event attributes anywhere in the drawing", async () => {
    const hostile = [
      "<script>globalThis.ran = true</script>",
      '<a href="https://example.invalid/"><rect width="10" height="10"/></a>',
      '<foreignObject width="10" height="10"><div xmlns="http://www.w3.org/1999/xhtml">x</div></foreignObject>',
      '<image href="https://example.invalid/x.png" width="10" height="10"/>',
      '<use href="#a"/>',
      "<style>rect { fill: red }</style>",
      '<defs><marker id="m"><path d="M0 0"/></marker></defs>',
      '<g><rect width="10" height="10" onclick="globalThis.ran = true"/></g>',
      '<rect width="10" height="10" style="fill: red"/>',
      '<rect width="10" height="10" class="node"/>',
      '<rect width="10" height="10" id="a"/>',
      '<rect xmlns:xlink="http://www.w3.org/1999/xlink" xlink:href="https://example.invalid/" width="10" height="10"/>',
      '<rect width="10" height="10" filter="url(#f)"/>',
      '<rect width="10" height="10" clip-path="url(#c)"/>',
      '<rect width="10" height="10" mask="url(#m)"/>',
      '<path d="M0 0L10 10" marker-end="url(#m)"/>',
      '<animate attributeName="x" to="5"/>',
      "<g>loose text</g>",
    ];
    expect(await admit(hostile.map((content) => svg(content)))).toEqual(
      hostile.map(() => null),
    );
  });

  it("refuses values the converter never writes: other paints, url() references, units, non-finite numbers and unknown keywords", async () => {
    const values = [
      '<rect width="10" height="10" fill="url(#gradient)"/>',
      '<rect width="10" height="10" fill="red"/>',
      '<rect width="10" height="10" fill="rgb(255, 0, 0)"/>',
      '<rect width="10" height="10" stroke="#FF0000"/>',
      '<rect width="10em" height="10"/>',
      '<rect width="Infinity" height="10"/>',
      '<rect width="NaN" height="10"/>',
      '<rect width="1e999" height="10"/>',
      '<rect width="10" height="10" transform="translate(url(#a))"/>',
      '<rect width="10" height="10" transform="expression(1)"/>',
      '<path d="M0 0 url(#a)"/>',
      '<text x="0" y="10" font-family="url(https://example.invalid/f.woff)">A</text>',
      '<text x="0" y="10" font-style="oblique">A</text>',
      '<text x="0" y="10" text-anchor="inherit">A</text>',
      '<line x1="0" y1="0" x2="5" y2="5" stroke-linecap="inherit"/>',
      '<line x1="0" y1="0" x2="5" y2="5" stroke-dasharray="5 url(#a)"/>',
      '<rect width="10" height="10" opacity="calc(1)"/>',
    ];
    expect(await admit(values.map((content) => svg(content)))).toEqual(
      values.map(() => null),
    );
    expect(
      await admit([svg("", 'viewBox="0 0 120"'), svg("", 'viewBox="a b c d"')]),
    ).toEqual([null, null]);
  });

  it("refuses a document type, a comment, a processing instruction, character data, a parse error and a root other than svg", async () => {
    expect(
      await admit([
        `<!DOCTYPE svg [<!ENTITY x "y">]>${svg("<text>&x;</text>")}`,
        `<!-- note -->${svg("")}`,
        svg("<!-- note -->"),
        `<?xml-stylesheet href="https://example.invalid/s.css"?>${svg("")}`,
        svg("<text><![CDATA[a]]></text>"),
        svg("<rect"),
        '<g xmlns="http://www.w3.org/2000/svg"/>',
        '<svg xmlns="http://www.w3.org/1999/xhtml"/>',
        "<svg/>",
        "",
      ]),
    ).toEqual([null, null, null, null, null, null, null, null, null, null]);
  });

  it("rebuilds an admitted drawing with its text as characters and its numbers, paints and keywords as written", async () => {
    const drawing = svg(
      '<g transform="translate(10, 20) scale(1.5)"><rect fill="#ff0000" fill-opacity="0.5" height="10" rx="2" stroke="none" stroke-width="1px" width="1e1" x="-0.5" y=".5"/><text dominant-baseline="central" font-family="&quot;Liberation Sans&quot;, sans-serif" font-size="23px" font-style="italic" font-weight="700" text-anchor="middle" x="0" y="0"><tspan dy="1.1" x="0">&lt;b&gt;1&lt;/b&gt; &amp; {{ x }}</tspan></text><path d="M0,0 L10,10 Z" stroke-dasharray="5,5" stroke-linecap="round"/></g>',
      'height="40" viewBox="0 0 120 40" width="120"',
    );
    const [admitted] = await admit([drawing]);
    expect(admitted).not.toBeNull();
    const elements = await kitPage.evaluate((text) => {
      const parsed = new DOMParser().parseFromString(text, "image/svg+xml");
      return {
        names: [...parsed.querySelectorAll("*")].map((item) => item.localName),
        text: parsed.querySelector("tspan")?.textContent,
      };
    }, admitted ?? "");
    expect(elements.names).toEqual([
      "svg",
      "g",
      "rect",
      "text",
      "tspan",
      "path",
    ]);
    expect(elements.text).toBe("<b>1</b> & {{ x }}");
  });
});
