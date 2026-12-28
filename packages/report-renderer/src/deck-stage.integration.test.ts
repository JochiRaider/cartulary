import { createHash } from "node:crypto";
import { access, mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import path from "node:path";
import { deflateSync } from "node:zlib";

import {
  decodePDFRawStream,
  PDFArray,
  PDFDict,
  PDFDocument,
  PDFName,
  PDFRawStream,
} from "pdf-lib";
import { chromium, type Page } from "playwright-chromium";
import { describe, expect, it, onTestFinished, vi } from "vitest";

import browserProfile from "./browser-profile.json" with { type: "json" };

// The deck stage as installed: the renderer and the slide kit from the
// installed runtime tree, with the installed dependency graph. Native
// confinement is exercised by its Go owner.
async function installed() {
  const installation = new URL(
    "../../../build/report-renderer/",
    import.meta.url,
  );
  const receipt = JSON.parse(
    await readFile(new URL("installation.json", installation), "utf8"),
  ) as { schema_id: string; root: string; manifest_sha256: string };
  expect(receipt.schema_id).toBe("cartulary.reporting_runtime_receipt.v1");
  expect(receipt.root).toBe(`${receipt.manifest_sha256}.root`);
  const source = new URL(`${receipt.root}/runtime/renderer/src/`, installation);
  // The stage's browser starts in this process, outside the installation's
  // namespace, so it is given what the namespace gives it: the
  // installation's font configuration, with its two paths as they are here.
  // It then finds a font by name only among the installation's own files.
  const fonts = new URL(`${receipt.root}/runtime/fonts/`, installation);
  const configuration = await readFile(new URL("fonts.conf", fonts), "utf8");
  const work = await mkdtemp(path.join(tmpdir(), "cartulary-deck-fonts-"));
  const located = configuration
    .replace(
      "<dir>/runtime/fonts</dir>",
      `<dir>${path.resolve(fonts.pathname)}</dir>`,
    )
    .replace(
      "<cachedir>/work/font-cache</cachedir>",
      `<cachedir>${path.join(work, "font-cache")}</cachedir>`,
    );
  expect(located).not.toContain("<dir>/runtime/fonts</dir>");
  expect(located).not.toContain("/work/font-cache");
  expect(located.split(work)).toHaveLength(2);
  await writeFile(path.join(work, "fonts.conf"), located);
  const fontConfiguration = process.env.FONTCONFIG_FILE;
  process.env.FONTCONFIG_FILE = path.join(work, "fonts.conf");
  onTestFinished(async () => {
    if (fontConfiguration === undefined) delete process.env.FONTCONFIG_FILE;
    else process.env.FONTCONFIG_FILE = fontConfiguration;
    await rm(work, { recursive: true, force: true });
  });
  // The kit sits beside the renderer, where its relative imports find it.
  await access(new URL("../../slide-kit/src/slide.ts", source));
  // An embedded native stage has no node_modules segment in argv[1].
  const entry = process.argv[1];
  if (!entry) throw new Error("missing test process entrypoint");
  process.argv[1] = new URL("stage-main.ts", source).pathname;
  onTestFinished(() => {
    process.argv[1] = entry;
  });
  return {
    stage: (await import(
      new URL("deck-stage.ts", source).href
    )) as typeof import("./deck-stage.ts"),
    render: (await import(
      new URL("deck-render.ts", source).href
    )) as typeof import("./deck-render.ts"),
    pdf: (await import(
      new URL("pdf.ts", source).href
    )) as typeof import("./pdf.ts"),
    document: (await import(
      new URL("../../slide-kit/src/document.ts", source).href
    )) as typeof import("../../slide-kit/src/document.ts"),
    pages: (await import(
      new URL("../../slide-kit/src/pages.ts", source).href
    )) as typeof import("../../slide-kit/src/pages.ts"),
  };
}

type Installed = Awaited<ReturnType<typeof installed>>;

const decks = [
  "before-after",
  "full-map",
  "key-step",
  "overlap",
  "sequence",
  "text-only",
] as const;

const sha256 = (bytes: Uint8Array | string) =>
  createHash("sha256").update(bytes).digest("hex");

async function fixture(name: string): Promise<Record<string, unknown>> {
  return JSON.parse(
    await readFile(
      new URL(
        //cartulary:reads contracts/report-composition/fixtures
        `../../../contracts/report-composition/fixtures/${name}.v3.json`,
        import.meta.url,
      ),
      "utf8",
    ),
  ) as Record<string, unknown>;
}

// A PNG of the given size in diagonal bands.
function png(width: number, height: number, seed: number): Buffer {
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
  const rows = Buffer.alloc((width * 3 + 1) * height);
  for (let y = 0; y < height; y += 1)
    for (let x = 0; x < width; x += 1) {
      const offset = y * (width * 3 + 1) + 1 + x * 3;
      const band = Math.floor((x + y + seed * 37) / 40) % 3;
      rows[offset] = band === 0 ? 0xdd : 0x40;
      rows[offset + 1] = band === 1 ? 0xcc : 0x55;
      rows[offset + 2] = band === 2 ? 0xee : 0x66;
    }
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", header),
    chunk("IDAT", deflateSync(rows)),
    chunk("IEND", Buffer.alloc(0)),
  ]);
}

// The request the export Job sends for a document: the canonical document
// text, the page count REQ-RC-104 gives, and one PNG for each image block.
function request(kit: Installed, document: unknown, pages: "slides" | "steps") {
  const text = JSON.stringify(document);
  const checked = kit.document.readDeckDocument(text);
  if (!checked.ok)
    throw new Error(`${checked.details.code} ${checked.details.field}`);
  const images = checked.deck.slides
    .flatMap(kit.document.deckBlocks)
    .flatMap((block) => (block.kind === "image" ? [block] : []))
    .map((block, index) => {
      const crop = block.image.crop;
      const bytes = png(crop ? crop.w : 800, crop ? crop.h : 450, index);
      return {
        block_id: block.block_id,
        sha256: sha256(bytes),
        bytes: bytes.toString("base64"),
      };
    })
    .sort((a, b) =>
      a.block_id < b.block_id ? -1 : a.block_id > b.block_id ? 1 : 0,
    );
  const body = {
    schema_id: kit.stage.deckStageRequestSchema,
    operation: "deck_pdf",
    document: text,
    document_sha256: sha256(text),
    pages,
    expected_pages: kit.pages.deckPages(checked.deck, pages).length,
    images,
  };
  return kit.stage.decodeDeckStageRequest(Buffer.from(JSON.stringify(body)));
}

// Chart texts for Report Composition RC-FIX-125: a bar and line chart over
// categories, one over a numeric axis, and a pie chart, each with the given
// count of what its Table 9-A row bounds.
const chartValues = (count: number) =>
  Array.from({ length: count }, (_, at) => (at % 17) + 1).join(", ");
const chartByCategory = (count: number, statements: number) =>
  [
    "xychart",
    '  title "Events by host"',
    `  x-axis [${Array.from({ length: count }, (_, at) => `"h${at}"`).join(", ")}]`,
    ...Array.from(
      { length: statements },
      (_, at) => `  ${at % 2 === 0 ? "bar" : "line"} [${chartValues(count)}]`,
    ),
  ].join("\n");
const chartByNumber = (count: number) =>
  `xychart\n  title "Requests"\n  x-axis "Minute" 0 --> ${count - 1}\n  line [${chartValues(count)}]`;
const pieSlices = (count: number) =>
  [
    "pie showData",
    "  title Alerts by source",
    '  "first" : 500',
    ...Array.from(
      { length: count - 1 },
      (_, at) => `  "s${at}" : ${(at % 9) + 1}`,
    ),
  ].join("\n");

// Texts for Report Composition RC-FIX-127: a quadrant chart, a Sankey with
// every link into one node, and a fishbone of eight causes with the rest one
// line deeper, each with the given count of what its Table 9-A row bounds.
const quadrantPoints = (count: number) =>
  [
    "quadrantChart",
    "  title Hosts",
    "  x-axis Few alerts --> Many alerts",
    "  y-axis Low value --> High value",
    ...Array.from(
      { length: count },
      (_, at) =>
        `  Host ${at}: [${(((at % 16) * 6 + 5) / 100).toFixed(2)}, ${((Math.floor(at / 16) * 9 + 5) / 100).toFixed(2)}]`,
    ),
  ].join("\n");
const sankeyLinks = (count: number) =>
  [
    "sankey",
    "",
    ...Array.from(
      { length: count },
      (_, at) => `Host ${at},Staging,${(at % 9) + 1}`,
    ),
  ].join("\n");
const fishboneCauses = (count: number) => {
  const lines = ["ishikawa", "  Data left the network"];
  for (let branch = 0; branch < 8; branch += 1) {
    lines.push(`    Branch ${branch}`);
    for (let at = 8 + branch; at < count; at += 8)
      lines.push(`      Cause ${at}`);
  }
  return lines.join("\n");
};

// Texts for Report Composition RC-FIX-126: a map whose boxes name icons of
// the deck icon list, the hand placement of its boxes, and a flowchart with
// every icon of Table 9-C on a box of its own.
const iconMap = (icons: boolean) =>
  [
    "flowchart LR",
    icons
      ? '  ATT@{ icon: "deck:attacker", label: "Attacker" } -->|1 phish| WS[WS-207]@{ icon: "deck:workstation" }'
      : "  ATT[Attacker] -->|1 phish| WS[WS-207]",
    icons
      ? '  WS -->|2 token| DC@{ icon: "deck:server", label: "DC-01" }'
      : "  WS -->|2 token| DC[DC-01]",
    "  DC --> DB[(Customer DB)]",
    "  subgraph tenant[Tenant]",
    icons ? '    M@{ icon: "deck:mail", label: "Mail" }' : "    M[Mail]",
    icons
      ? '    K[Key vault]:::red@{ icon: "deck:key" }'
      : "    K[Key vault]:::red",
    "  end",
    "  DC --> M",
    "  M --> K",
    "  classDef red fill:#ffd9d4,stroke:#b3261e,stroke-width:2px,color:#18181b",
  ].join("\n");
// A deck holds its hand placements in the order of their boxes' names.
const iconMapPositions = [
  { box: "ATT", x: 80, y: 120 },
  { box: "DB", x: 480, y: 300 },
  { box: "DC", x: 480, y: 120 },
  { box: "K", x: 700, y: 280 },
  { box: "M", x: 700, y: 100 },
  { box: "WS", x: 280, y: 120 },
];
const deckIconList = [
  "server workstation laptop phone printer camera container controller storage usb",
  "internet cloud firewall router switch wifi vpn",
  "user group admin service-account attacker",
  "mail database file folder backup web api chat",
  "key lock certificate shield alert",
  "script terminal malware command-and-control",
  "building",
].flatMap((group) => group.split(" "));
const everyIcon = [
  "flowchart TB",
  ...deckIconList.map(
    (name, at) => `  n${at}@{ icon: "deck:${name}", label: "${name}" }`,
  ),
].join("\n");

// A deck of one slide for each diagram text, the diagram filling the slide.
const diagramDeck = (texts: readonly string[]) => ({
  schema_id: "cartulary.report_composition.v3",
  slides: texts.map((mermaid, index) => ({
    notes: "",
    rows: [
      {
        columns: [
          {
            blocks: [
              {
                block_id: `b_chart${index}`,
                diagram: {
                  dimmed_boxes: [],
                  marks: [],
                  mermaid,
                  positions: [],
                  reveals: [],
                },
                dimmed: false,
                height: 1,
                image: null,
                kind: "diagram",
                sources: [],
                step: 0,
                text: null,
              },
            ],
            width: 12,
          },
        ],
        height: 1,
      },
    ],
    slide_id: `s_chart${index}`,
    title: `Chart ${index + 1}`,
  })),
});

// A deck of one slide that holds one text block of the given content.
const textDeck = (title: string, content: readonly object[]) => ({
  schema_id: "cartulary.report_composition.v3",
  slides: [
    {
      notes: "",
      rows: [
        {
          columns: [
            {
              blocks: [
                {
                  block_id: "b_text",
                  diagram: null,
                  dimmed: false,
                  height: 1,
                  image: null,
                  kind: "text",
                  sources: [],
                  step: 0,
                  text: { content, size: "normal" },
                },
              ],
              width: 12,
            },
          ],
          height: 1,
        },
      ],
      slide_id: "s_text",
      title,
    },
  ],
});

// The fonts a PDF's text is set in, by the name each is embedded under
// without the prefix of its subset. Chromium writes the glyphs of the
// variable emoji file and of the file of boxes as Type 3 fonts, which carry
// their name in the font descriptor only.
function pdfFontNames(loaded: PDFDocument): string[] {
  const names = new Set<string>();
  for (const [, object] of loaded.context.enumerateIndirectObjects()) {
    if (!(object instanceof PDFDict)) continue;
    if (object.get(PDFName.of("Type")) !== PDFName.of("Font")) continue;
    const descriptor = object.lookupMaybe(
      PDFName.of("FontDescriptor"),
      PDFDict,
    );
    const name =
      object.get(PDFName.of("BaseFont")) ??
      descriptor?.get(PDFName.of("FontName")) ??
      object.get(PDFName.of("Name"));
    names.add(
      name instanceof PDFName
        ? name.decodeText().replace(/^[A-Z]{6}\+/, "")
        : `unnamed ${String(object.get(PDFName.of("Subtype")))}`,
    );
  }
  return [...names].sort();
}

// The digest of each page's drawing instructions, decoded.
function pageContents(loaded: PDFDocument): string[] {
  return loaded.getPages().map((page) => {
    const contents = page.node.Contents();
    const streams =
      contents instanceof PDFArray
        ? contents.asArray().map((entry) => loaded.context.lookup(entry))
        : [contents];
    return sha256(
      Buffer.concat(
        streams.map((stream) => {
          if (!(stream instanceof PDFRawStream))
            throw new Error("page content is not a stream");
          return decodePDFRawStream(stream).decode();
        }),
      ),
    );
  });
}

async function loopbackPort(): Promise<number> {
  const listener = createServer();
  await new Promise<void>((resolve, reject) => {
    listener.once("error", reject);
    listener.listen(0, "127.0.0.1", resolve);
  });
  const address = listener.address();
  if (!address || typeof address === "string")
    throw new Error("missing_test_port");
  await new Promise<void>((resolve, reject) =>
    listener.close((error) => (error ? reject(error) : resolve())),
  );
  return address.port;
}

async function runStage(kit: Installed, input: ReturnType<typeof request>) {
  const directory = await mkdtemp(path.join(tmpdir(), "cartulary-deck-stage-"));
  try {
    const result = await kit.stage.executeDeckStage(
      input,
      directory,
      await loopbackPort(),
    );
    const pdf = await readFile(path.join(directory, "deck.pdf")).catch(
      () => null,
    );
    return { result, pdf };
  } finally {
    await rm(directory, { recursive: true, force: true });
  }
}

describe("deck stage in the installed renderer", () => {
  it("renders the six shared decks in both page modes with the expected pages, repeatably and with nothing unsafe", async () => {
    const kit = await installed();
    const digests = new Map<string, string>();
    for (const name of decks) {
      const document = await fixture(name);
      for (const mode of ["slides", "steps"] as const) {
        const input = request(kit, document, mode);
        const { result, pdf } = await runStage(kit, input);
        if (result.outcome !== "rendered" || !pdf)
          throw new Error(`${name} ${mode}: ${JSON.stringify(result.refusal)}`);
        expect(Object.keys(result)).toEqual([
          "schema_id",
          "operation",
          "document_sha256",
          "images_sha256",
          "outcome",
          "page_count",
          "pdf_sha256",
          "refusal",
        ]);
        expect(result).toMatchObject({
          schema_id: "cartulary.report_composition_deck_stage_result.v1",
          operation: "deck_pdf",
          document_sha256: input.document_sha256,
          images_sha256: kit.stage.deckImagesDigest(input.images),
          page_count: input.expected_pages,
          pdf_sha256: sha256(pdf),
          refusal: null,
        });
        const loaded = await PDFDocument.load(pdf, { updateMetadata: false });
        expect(loaded.getPageCount()).toBe(input.expected_pages);
        for (const page of loaded.getPages()) {
          // 1280 by 720 CSS pixels.
          expect(page.getWidth()).toBeCloseTo(960, 1);
          expect(page.getHeight()).toBeCloseTo(540, 1);
          expect(page.node.Contents()).toBeDefined();
        }
        expect(kit.pdf.pdfHoldsForbiddenName(loaded)).toBe(false);
        expect(loaded.getCreationDate()).toBeUndefined();
        expect(loaded.context.trailerInfo.ID?.toString()).toContain(
          input.document_sha256,
        );
        digests.set(`${name} ${mode}`, result.pdf_sha256);
      }
    }
    // Two exports of one document and mode give the same PDF.
    for (const name of ["full-map", "key-step"] as const) {
      const again = await runStage(
        kit,
        request(kit, await fixture(name), "steps"),
      );
      expect(again.result.pdf_sha256, name).toBe(digests.get(`${name} steps`));
    }
  }, 900_000);

  it("draws every page's slide text into the print page and never the speaker notes", async () => {
    const kit = await installed();
    const deck = await fixture("full-map");
    const slides = deck.slides as { notes: string; title: string }[];
    const notes = slides[0]?.notes ?? "";
    expect(notes.length).toBeGreaterThan(0);
    const input = request(kit, deck, "steps");
    const checked = kit.document.readDeckDocument(input.document);
    if (!checked.ok) throw new Error("fixture refused");
    const profileDirectory = await mkdtemp(
      path.join(tmpdir(), "cartulary-deck-browser-"),
    );
    const workDirectory = await mkdtemp(
      path.join(tmpdir(), "cartulary-deck-work-"),
    );
    const browser = await chromium.launch({
      ignoreDefaultArgs: true,
      args: browserProfile.browser_launch_args.map((argument) =>
        argument === "--user-data-dir=/work/browser-profile"
          ? `--user-data-dir=${profileDirectory}`
          : argument,
      ),
    });
    const served: string[] = [];
    const drawn: string[][] = [];
    const createContext = browser.newContext.bind(browser);
    vi.spyOn(browser, "newContext").mockImplementation(async (options) => {
      const context = await createContext(options);
      context.on("page", (page: Page) => {
        page.on("response", (response) => {
          if (response.url().includes("/__cartulary/deck/data.json"))
            void response.text().then((text) => served.push(text));
        });
        const print = page.pdf.bind(page);
        vi.spyOn(page, "pdf").mockImplementation(async (options) => {
          drawn.push(
            await page.evaluate(() =>
              [...document.querySelectorAll(".cartulary-deck-page")].map(
                (host) => host.shadowRoot?.textContent ?? "",
              ),
            ),
          );
          return print(options);
        });
      });
      return context;
    });
    try {
      const result = await kit.render.renderDeckPDF(
        {
          deck: checked.deck,
          pages: kit.pages.deckPages(checked.deck, "steps"),
          images: input.images,
          documentSHA256: input.document_sha256,
        },
        {
          workDirectory,
          endpoint: {
            port: await loopbackPort(),
            portRef: "render-loopback-1",
          },
          browser,
        },
      );
      expect(result.outcome).toBe("rendered");
      expect(served).toHaveLength(1);
      expect(served[0]).not.toContain(notes);
      expect(served[0]).not.toContain(notes.slice(0, 20));
      expect(drawn).toHaveLength(1);
      const pages = drawn[0] ?? [];
      expect(pages).toHaveLength(input.expected_pages);
      for (const text of pages) {
        expect(text).toContain(slides[0]?.title ?? "missing");
        expect(text).not.toContain(notes.slice(0, 20));
      }
    } finally {
      await browser.close();
      await rm(profileDirectory, { recursive: true, force: true });
      await rm(workDirectory, { recursive: true, force: true });
    }
  }, 300_000);

  // RC-FIX-125 at the bounds. A diagram that is not drawn refuses the whole
  // export, so a rendered outcome says each chart drew; one past each bound
  // is among the refusals below.
  it("exports a bar and line chart with categories, one with a numeric axis and a pie chart at their Table 9-A bounds, twice to the same PDF", async () => {
    const kit = await installed();
    const deck = diagramDeck([
      chartByCategory(100, 4),
      chartByNumber(400),
      pieSlices(160),
    ]);
    const input = request(kit, deck, "slides");
    const { result, pdf } = await runStage(kit, input);
    if (result.outcome !== "rendered" || !pdf)
      throw new Error(JSON.stringify(result.refusal));
    expect(result.page_count).toBe(3);
    const loaded = await PDFDocument.load(pdf, { updateMetadata: false });
    expect(loaded.getPageCount()).toBe(3);
    expect(kit.pdf.pdfHoldsForbiddenName(loaded)).toBe(false);
    const again = await runStage(kit, request(kit, deck, "slides"));
    expect(again.result.pdf_sha256).toBe(result.pdf_sha256);
  }, 300_000);

  // RC-FIX-127 at the bounds, on the same terms. The Sankey's hundred and
  // sixty links run into one node, so one column holds as many nodes.
  it("exports a quadrant chart, a Sankey and a fishbone at their Table 9-A bounds, twice to the same PDF", async () => {
    const kit = await installed();
    const deck = diagramDeck([
      quadrantPoints(160),
      sankeyLinks(160),
      fishboneCauses(160),
    ]);
    const input = request(kit, deck, "slides");
    const { result, pdf } = await runStage(kit, input);
    if (result.outcome !== "rendered" || !pdf)
      throw new Error(JSON.stringify(result.refusal));
    expect(result.page_count).toBe(3);
    const loaded = await PDFDocument.load(pdf, { updateMetadata: false });
    expect(loaded.getPageCount()).toBe(3);
    expect(kit.pdf.pdfHoldsForbiddenName(loaded)).toBe(false);
    const again = await runStage(kit, request(kit, deck, "slides"));
    expect(again.result.pdf_sha256).toBe(result.pdf_sha256);
  }, 300_000);

  // RC-FIX-126 through the installed renderer. A diagram that is not drawn
  // refuses the whole export, so a rendered outcome says each flowchart
  // drew its icons from the glyph data the installation holds; an icon
  // outside the list is among the refusals below.
  it("exports flowcharts whose boxes name deck icons, laid out by ELK, placed by hand and with every icon of the list, twice to the same PDF, which is not the PDF of the same boxes without icons", async () => {
    const kit = await installed();
    expect(deckIconList).toHaveLength(40);
    const deckOf = (icons: boolean) => {
      const deck = diagramDeck([iconMap(icons), iconMap(icons), everyIcon]);
      const placed = deck.slides[1]?.rows[0]?.columns[0]?.blocks[0]?.diagram;
      if (!placed) throw new Error("the deck holds no second diagram");
      Object.assign(placed, { positions: iconMapPositions });
      return deck;
    };
    const deck = deckOf(true);
    const { result, pdf } = await runStage(kit, request(kit, deck, "slides"));
    if (result.outcome !== "rendered" || !pdf)
      throw new Error(JSON.stringify(result.refusal));
    expect(result.page_count).toBe(3);
    const loaded = await PDFDocument.load(pdf, { updateMetadata: false });
    expect(loaded.getPageCount()).toBe(3);
    expect(kit.pdf.pdfHoldsForbiddenName(loaded)).toBe(false);
    const again = await runStage(kit, request(kit, deck, "slides"));
    expect(again.result.pdf_sha256).toBe(result.pdf_sha256);
    const plain = await runStage(kit, request(kit, deckOf(false), "slides"));
    expect(plain.result.outcome).toBe("rendered");
    expect(plain.result.pdf_sha256).not.toBe(result.pdf_sha256);
  }, 300_000);

  // The installation's own font files set every character of a deck: the
  // four files beyond Liberation in each text style, and the file of boxes
  // only where no other file holds a character. A variation selector is
  // stored and not drawn, so it changes nothing of the page. The PDF as a
  // whole names the stored document's digest, which the selector changes.
  it("exports symbols, arrows and emoji in every text style from the installation's own font files, a character no file holds from the file of boxes, and the same page with and without variation selectors", async () => {
    const kit = await installed();
    const symbols = "\u2713 \u21d2 \u2691 \u{1f525} \u2139";
    // A bulleted list that holds the text once in each style.
    const styles = (text: string) => [
      {
        items: ["plain", "bold", "italic", "code"].map((kind) => ({
          content: [{ kind, text }],
          marker: "",
        })),
        kind: "list",
        ordered: false,
      },
    ];
    const line = (text: string) => [
      { kind: "paragraph", lines: [[{ kind: "plain", text }]] },
    ];
    const fontsOf = async (title: string, content: readonly object[]) => {
      const deck = textDeck(title, content);
      const { result, pdf } = await runStage(kit, request(kit, deck, "slides"));
      if (result.outcome !== "rendered" || !pdf)
        throw new Error(JSON.stringify(result.refusal));
      const loaded = await PDFDocument.load(pdf, { updateMetadata: false });
      expect(kit.pdf.pdfHoldsForbiddenName(loaded)).toBe(false);
      return { fonts: pdfFontNames(loaded), pages: pageContents(loaded) };
    };
    const liberation = [
      "LiberationMono",
      "LiberationSans",
      "LiberationSans-Bold",
      "LiberationSans-Italic",
    ];
    const covered = await fontsOf("Findings", styles(symbols));
    expect(covered.fonts).toEqual(
      [
        ...liberation,
        "NotoEmoji-Regular",
        "NotoSansMath-Regular",
        "NotoSansSymbols-Regular",
        "NotoSansSymbols2-Regular",
      ].sort(),
    );
    // A Han character and an Arabic letter are set in the file of boxes,
    // which no slide of covered characters uses.
    const boxes = await fontsOf("Findings", styles("\u6f22 \u0633"));
    expect(boxes.fonts).toEqual(["AND-Regular", ...liberation].sort());
    const typed = await fontsOf(
      "\u26a0\ufe0f Findings",
      line("\u26a0\ufe0f next \u2139\ufe0e \u6f22\ufe00x"),
    );
    const plain = await fontsOf(
      "\u26a0 Findings",
      line("\u26a0 next \u2139 \u6f22x"),
    );
    expect(typed.pages).toEqual(plain.pages);
    expect(typed.fonts).toEqual(plain.fonts);
    expect(covered.pages).not.toEqual(boxes.pages);
  }, 300_000);

  it("refuses a deck naming the first slide and block at fault, the reason and the construct, and writes no PDF", async () => {
    const kit = await installed();
    type Diagram = { mermaid: string };
    type Fixture = {
      slides: {
        rows: {
          columns: { blocks: { kind: string; diagram: Diagram | null }[] }[];
        }[];
      }[];
    };
    const broken = async (name: string, changes: Record<number, string>) => {
      const document = (await fixture(name)) as unknown as Fixture;
      let index = 0;
      for (const slide of document.slides)
        for (const row of slide.rows)
          for (const column of row.columns)
            for (const block of column.blocks)
              if (block.kind === "diagram" && block.diagram) {
                const text = changes[index];
                if (text !== undefined) block.diagram.mermaid = text;
                index += 1;
              }
      return document;
    };
    const cases: [
      string,
      Record<number, string>,
      Record<string, string | null>,
    ][] = [
      [
        "full-map",
        {
          0: 'flowchart LR\n  A --> B\n  click A href "https://example.invalid/"',
        },
        {
          reason_code: "diagram_construct_refused",
          slide_id: "s_map",
          block_id: "b_map",
          construct: "href",
        },
      ],
      [
        "before-after",
        {
          1: 'flowchart LR\n  A@{ img: "https://example.invalid/x.png" } --> B',
        },
        {
          reason_code: "diagram_construct_refused",
          slide_id: "s_real",
          block_id: "b_real",
          construct: "img",
        },
      ],
      [
        "before-after",
        { 0: "flowchart LR\n  A -->|", 1: "classDiagram\n  class A" },
        {
          reason_code: "diagram_unparsable",
          slide_id: "s_saw",
          block_id: "b_saw",
          construct: null,
        },
      ],
      [
        "overlap",
        { 0: "classDiagram\n  class A" },
        {
          reason_code: "diagram_type_unsupported",
          slide_id: "s_gantt",
          block_id: "b_gantt",
          construct: null,
        },
      ],
    ];
    // RC-FIX-125 one past each bound. The last two are charts Mermaid
    // cannot lay out (REQ-RC-111): a statement with fewer values than the
    // axis has categories, and a bar below the start of its axis. The
    // builder does not draw them, so an export does not print them.
    const chartAt = (construct: string | null) => ({
      reason_code:
        construct === null
          ? "diagram_layout_failed"
          : "diagram_construct_refused",
      slide_id: "s_chart0",
      block_id: "b_chart0",
      construct,
    });
    const refusals: [unknown, Record<string, string | null>][] = [
      [diagramDeck([chartByCategory(401, 1)]), chartAt("xychart_values")],
      [diagramDeck([chartByNumber(401)]), chartAt("xychart_values")],
      [diagramDeck([pieSlices(161)]), chartAt("pie_slices")],
      [
        diagramDeck(['xychart\n  x-axis ["a", "b", "c"]\n  bar [5]']),
        chartAt(null),
      ],
      [
        diagramDeck([
          'xychart\n  x-axis ["a", "b"]\n  y-axis "n" 100 --> 500\n  bar [42, 300]',
        ]),
        chartAt(null),
      ],
      // RC-FIX-127 one past each bound, and a Sankey Mermaid cannot lay
      // out: a value below zero has no share of its column.
      [diagramDeck([quadrantPoints(161)]), chartAt("quadrant_points")],
      [diagramDeck([sankeyLinks(161)]), chartAt("sankey_links")],
      [diagramDeck([fishboneCauses(161)]), chartAt("fishbone_causes")],
      [diagramDeck(["sankey\n\nA,B,-5\nA,C,10"]), chartAt(null)],
      // RC-FIX-126: an icon outside the deck icon list, an icon of another
      // pack, and a sequence participant's icon.
      [
        diagramDeck([
          'flowchart LR\n  A@{ icon: "deck:skull", label: "Attacker" } --> B',
        ]),
        chartAt("icon"),
      ],
      [
        diagramDeck([
          'flowchart LR\n  A@{ icon: "fa:fa-server", label: "Server" } --> B',
        ]),
        chartAt("icon"),
      ],
      [
        diagramDeck([
          'sequenceDiagram\n  participant A\n  properties A: {"icon": "deck:server"}\n  A->>A: hi',
        ]),
        chartAt("icon"),
      ],
    ];
    for (const [name, changes, refusal] of cases)
      refusals.push([await broken(name, changes), refusal]);
    for (const [document, refusal] of refusals) {
      const input = request(kit, document, "slides");
      const { result, pdf } = await runStage(kit, input);
      expect(result).toEqual({
        schema_id: "cartulary.report_composition_deck_stage_result.v1",
        operation: "deck_pdf",
        document_sha256: input.document_sha256,
        images_sha256: kit.stage.deckImagesDigest(input.images),
        outcome: "refused",
        page_count: null,
        pdf_sha256: null,
        refusal,
      });
      expect(pdf).toBeNull();
    }
  }, 300_000);
});
