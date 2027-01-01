import { createHash } from "node:crypto";
import { existsSync } from "node:fs";
import { mkdtemp, readdir, readFile, rm, stat } from "node:fs/promises";
import { createServer as createTCPServer } from "node:net";
import { tmpdir } from "node:os";
import path from "node:path";

import { parser } from "@slidev/cli";
import { PDFDocument } from "pdf-lib";
import { chromium } from "playwright-chromium";
import { expect, it, onTestFinished, vi } from "vitest";
import {
  drawnFaults,
  mermaidParts,
  sixBoxes,
} from "../../slide-kit/test-support/drawn-lines.ts";
import browserProfile from "./browser-profile.json" with { type: "json" };
import { RenderFailure } from "./failure.ts";
import { renderSlidevPDF } from "./slidev.ts";

it("Slidev parses canonical Reporting source without implicit or blank slides", async () => {
  const fixture = JSON.parse(
    await readFile(
      new URL(
        //cartulary:reads contracts/reporting/fixtures/slidev-source.v2.json
        "../../../contracts/reporting/fixtures/slidev-source.v2.json",
        import.meta.url,
      ),
      "utf8",
    ),
  ) as {
    deck: { title: string; slides: { layout_id: string }[] };
    template: { author: string };
    source_lines: string[];
  };
  const parsed = parser.parseSync(
    fixture.source_lines.join("\n"),
    "synthetic-slides.md",
  );
  expect(parsed.slides).toHaveLength(fixture.deck.slides.length);
  expect(parsed.slides.map((slide) => slide.frontmatter.layout)).toEqual(
    fixture.deck.slides.map((slide) => slide.layout_id),
  );
  expect(parsed.slides[0]?.frontmatter).toEqual({
    title: fixture.deck.title,
    author: fixture.template.author,
    theme: "default",
    download: false,
    export: { format: "pdf", withClicks: true },
    clickAnimation: false,
    lineNumbers: false,
    monaco: false,
    twoslash: false,
    layout: "cover",
  });
  expect(parsed.slides[0]?.content).toContain(
    "# First \\& literal {{ title }}",
  );
  expect(parsed.slides[1]?.content).toContain("# Second page");
  expect(parsed.slides[1]?.content).toContain("**Total:** 2");
  expect(parsed.slides[1]?.content).toContain("- Literal \\| \\<item>");
  expect(parsed.slides[1]?.content).toContain(
    "| Name |\n| --- |\n| Alpha |\n| Beta |",
  );
  expect(parsed.slides[0]?.note).toBe("Private presenter note");
});

// Test-owned port allocation. Production allocates inside the isolated attempt's
// network namespace. strictPort makes an allocation race fail, never rebind.
async function allocatePort() {
  const server = createTCPServer();
  await new Promise<void>((resolve, reject) => {
    server.once("error", reject);
    server.listen(0, "127.0.0.1", resolve);
  });
  const address = server.address();
  if (!address || typeof address === "string")
    throw new Error("missing test port");
  await new Promise<void>((resolve, reject) => {
    server.close((error) => (error ? reject(error) : resolve()));
  });
  return address.port;
}

const source = `---
title: "Cartulary renderer characterization"
author: ""
theme: default
download: false
export:
  format: pdf
  withClicks: true
clickAnimation: false
lineNumbers: false
monaco: false
twoslash: false
fonts:
  provider: none
  sans: sans-serif
  local: [sans-serif]
---

# Real rendered content

An immutable admitted render.

---
layout: default
---

# A second page

Distinct content must produce a real second PDF page.
`;

// The licenses an npm package of the installation may have: permissive ones
// only. A package under any other is left out of the lockfile by an override
// in pnpm-workspace.yaml.
const permissiveLicenses = new Set([
  "0BSD",
  "Apache-2.0",
  "BSD-2-Clause",
  "BSD-3-Clause",
  "BlueOak-1.0.0",
  "CC-BY-4.0",
  "CC0-1.0",
  "ISC",
  "MIT",
  "PSF-2.0",
  "Python-2.0",
  "Unlicense",
  "Zlib",
]);

// A choice is permissive when one of its licenses is, and a combination when
// all are. An expression that mixes the two is refused, not guessed at.
function isPermissive(expression: string): boolean {
  const terms = (separator: string) =>
    expression.replace(/^\((.*)\)$/u, "$1").split(separator);
  const allowed = (license: string) => permissiveLicenses.has(license);
  return terms(" OR ").some(allowed) || terms(" AND ").every(allowed);
}

// What the installation is made from carries its license text, or the
// installation's notice names it: exactly the packages that hold no license
// file, and no system package whose copyright file is installed. Every npm
// package is under a permissive license.
async function expectInstalledLicenses(root: URL) {
  for (const license of [
    "runtime/node/LICENSE",
    "runtime/browser/LICENSE.headless_shell",
  ])
    expect((await stat(new URL(license, root))).size).toBeGreaterThan(1024);
  const notice = await readFile(new URL("NOTICE", root), "utf8");
  // The deck icon glyphs are copied from an icon family, whose license text
  // the file that holds them carries.
  const glyphs = "runtime/slide-kit/src/deck-icon-glyphs.ts";
  expect(notice).toContain(
    `\n  deck icon glyphs, from the Lucide icon family: ${glyphs}\n`,
  );
  const glyphSource = await readFile(new URL(glyphs, root), "utf8");
  for (const line of [
    "//   ISC License",
    "//   Permission to use, copy, modify, and/or distribute this software for any",
    "//   The MIT License (MIT) (for the icons listed above)",
  ])
    expect(glyphSource.split("\n")).toContain(line);
  // The deck's vendored fonts are the font manifest's files, byte for byte,
  // each family with its license text.
  expect(notice).toContain(
    "\n  vendored deck fonts: runtime/font-licenses/<family>/\n",
  );
  const manifest = JSON.parse(
    await readFile(
      new URL(
        //cartulary:reads apps/web/public/assets/fonts/FONT_MANIFEST.json
        "../../../apps/web/public/assets/fonts/FONT_MANIFEST.json",
        import.meta.url,
      ),
      "utf8",
    ),
  ) as {
    families: {
      directory: string;
      role_ids: string[];
      files: { path: string; sha256: string }[];
    }[];
  };
  const vendored = manifest.families.filter(
    (family) =>
      family.role_ids.includes("report-deck") &&
      family.directory !== "liberation",
  );
  expect(vendored.map((family) => family.directory).sort()).toEqual([
    "adobe-notdef",
    "noto-emoji",
    "noto-sans-math",
    "noto-sans-symbols",
    "noto-sans-symbols-2",
  ]);
  for (const family of vendored) {
    for (const file of family.files)
      expect(
        createHash("sha256")
          .update(
            await readFile(
              new URL(`runtime/fonts/${path.basename(file.path)}`, root),
            ),
          )
          .digest("hex"),
        file.path,
      ).toBe(file.sha256);
    const texts = new URL(`runtime/font-licenses/${family.directory}/`, root);
    const names = await readdir(texts);
    expect(names, family.directory).toHaveLength(1);
    expect(
      await readFile(new URL(names[0] ?? "", texts), "utf8"),
      family.directory,
    ).toContain("SIL OPEN FONT LICENSE Version 1.1");
  }
  const named = (kind: string) =>
    [...notice.matchAll(new RegExp(`^  ${kind} (\\S+) (\\S+): `, "gmu"))]
      .map((match) => `${match[1]} ${match[2]}`)
      .sort();
  const licensed: string[] = [];
  const unlicensed: string[] = [];
  const notPermissive: string[] = [];
  const visit = async (directory: URL) => {
    const entries = await readdir(directory, { withFileTypes: true });
    const manifest = entries.some((entry) => entry.name === "package.json")
      ? (JSON.parse(
          await readFile(new URL("package.json", directory), "utf8"),
        ) as { name?: unknown; version?: unknown; license?: unknown })
      : {};
    if (
      typeof manifest.name === "string" &&
      typeof manifest.version === "string"
    ) {
      const identity = `${manifest.name} ${manifest.version}`;
      const text = entries.find(
        (entry) =>
          entry.isFile() &&
          /^(?:license|licence|copying|notice)(?:[._-].*)?$/iu.test(
            entry.name,
          ) &&
          !/\.(?:md|markdown)$/iu.test(entry.name),
      );
      (text ? licensed : unlicensed).push(identity);
      // A package that declares no license is judged by its text.
      const declared =
        typeof manifest.license === "string"
          ? manifest.license
          : text &&
              /^(?:The )?MIT License\b/u.test(
                await readFile(new URL(text.name, directory), "utf8"),
              )
            ? "MIT"
            : "none";
      if (!isPermissive(declared))
        notPermissive.push(`${identity}: ${declared}`);
    }
    if (entries.some((entry) => entry.name === "node_modules"))
      await walk(new URL("node_modules/", directory));
  };
  const walk = async (modules: URL) => {
    for (const entry of await readdir(modules, { withFileTypes: true })) {
      if (!entry.isDirectory()) continue;
      if (!entry.name.startsWith("@")) {
        await visit(new URL(`${entry.name}/`, modules));
        continue;
      }
      for (const scoped of await readdir(new URL(`${entry.name}/`, modules)))
        await visit(new URL(`${entry.name}/${scoped}/`, modules));
    }
  };
  await walk(new URL("runtime/renderer/node_modules/", root));
  expect(named("npm")).toEqual(unlicensed.sort());
  expect(licensed.length).toBeGreaterThan(unlicensed.length);
  // Each of these is published with its license in a Markdown file only, and
  // an installation holds no Markdown: the text is installed under a plain
  // name.
  for (const name of ["pdf-lib", "vite"])
    expect(
      licensed.some((entry) => entry.startsWith(`${name} `)),
      name,
    ).toBe(true);
  expect(notPermissive).toEqual([]);
  const copyrights = await readdir(new URL("usr/share/doc/", root));
  expect(copyrights.length).toBeGreaterThan(0);
  for (const name of copyrights)
    expect(
      (await stat(new URL(`usr/share/doc/${name}/copyright`, root))).size,
    ).toBeGreaterThan(0);
  // Every pinned system package has its text, so the notice names none.
  expect(named("system")).toEqual([]);
  // The GCC runtime libraries keep theirs in the package their documentation
  // links to, which is pinned for it.
  const held = await readFile(
    new URL("usr/share/doc/gcc-16-base/copyright", root),
  );
  expect(held.toString("utf8")).toContain("GCC RUNTIME LIBRARY EXCEPTION");
  for (const name of ["libatomic1", "libgcc-s1", "libstdc++6"])
    expect(
      (await readFile(new URL(`usr/share/doc/${name}/copyright`, root))).equals(
        held,
      ),
      name,
    ).toBe(true);
}

it("Slidev renders packaged slides assets and diagrams with repeatable admitted metadata", async () => {
  // Characterize the deployed dependency graph as well as the checkout adapter
  // used by the other cases. Native confinement is exercised by its Go owner;
  // this boundary exposes actual print DOM and synthetic vendor diagnostics.
  const installation = new URL(
    "../../../build/report-renderer/",
    import.meta.url,
  );
  const receipt = JSON.parse(
    await readFile(new URL("installation.json", installation), "utf8"),
  ) as { schema_id: string; root: string; manifest_sha256: string };
  expect(receipt.schema_id).toBe("cartulary.reporting_runtime_receipt.v1");
  expect(receipt.manifest_sha256).toMatch(/^[a-f0-9]{64}$/);
  expect(receipt.root).toBe(`${receipt.manifest_sha256}.root`);
  await expectInstalledLicenses(new URL(`${receipt.root}/`, installation));
  const installedSource = new URL(
    `${receipt.root}/runtime/renderer/src/`,
    installation,
  );
  // An embedded native stage has no node_modules segment in argv[1]. Vendor
  // CLI heuristics must not make dependency preparation depend on that segment.
  const originalEntry = process.argv[1];
  if (!originalEntry) throw new Error("missing test process entrypoint");
  process.argv[1] = new URL("stage-main.ts", installedSource).pathname;
  onTestFinished(() => {
    process.argv[1] = originalEntry;
  });
  const { renderSlidevPDF } = (await import(
    new URL("slidev.ts", installedSource).href
  )) as typeof import("./slidev.ts");
  const { RenderFailure: InstalledRenderFailure } = (await import(
    new URL("failure.ts", installedSource).href
  )) as typeof import("./failure.ts");
  const profileDirectory = await mkdtemp(
    path.join(tmpdir(), "cartulary-installed-browser-"),
  );
  const browser = await chromium.launch({
    ignoreDefaultArgs: true,
    args: browserProfile.browser_launch_args.map((argument) =>
      argument === "--user-data-dir=/work/browser-profile"
        ? `--user-data-dir=${profileDirectory}`
        : argument,
    ),
  });
  const manualSVG =
    '<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50"><text x="5" y="20">Manual diagram</text></svg>';
  const assets = [
    {
      path: "diagrams/manual.svg",
      media_type: "image/svg+xml",
      bytes: Buffer.from(manualSVG).toString("base64"),
      sha256: createHash("sha256").update(manualSVG).digest("hex"),
    },
  ];
  let failAssetFetch = false;
  let failSlideImport = false;
  // Diagnostics are collected only for this authored synthetic input, never by
  // the production adapter or from incident-bound presentation data.
  const diagnostics: string[] = [];
  const renderedHeadings: string[][] = [];
  const renderedImages: {
    source: string | null;
    width: number;
    height: number;
  }[][] = [];
  const renderedDiagrams: {
    count: number;
    id: string | null;
    foreignObjects: number;
    labels: string[];
    lines: ReturnType<typeof drawnFaults>[];
  }[] = [];
  const missingDiagramReadiness: unknown[] = [];
  const createContext = browser.newContext.bind(browser);
  vi.spyOn(browser, "newContext").mockImplementation(async (options) => {
    const context = await createContext(options);
    context.on("page", (page) => {
      const waitForFunction = page.waitForFunction.bind(page);
      let characterized = false;
      vi.spyOn(page, "waitForFunction").mockImplementation(
        async (predicate, argument, options) => {
          if (characterized || missingDiagramReadiness.length >= 2)
            return waitForFunction(predicate, argument, options);
          characterized = true;
          // Model a not-yet-mounted async component at the real readiness
          // boundary. Restore the exact node explicitly; no delay or retry makes
          // this race characterization depend on machine speed.
          await page
            .locator(".print-slide-container .mermaid")
            .first()
            .waitFor();
          await page.evaluate(() => {
            const host = document.querySelector(
              ".print-slide-container .mermaid",
            );
            if (!host?.parentNode)
              throw new Error("missing synthetic Mermaid host");
            const marker = document.createComment("test-owned pending diagram");
            host.replaceWith(marker);
            (
              globalThis as typeof globalThis & {
                restoreTestDiagram?: () => void;
              }
            ).restoreTestDiagram = () => marker.replaceWith(host);
          });
          try {
            missingDiagramReadiness.push(
              await page.evaluate(predicate, argument),
            );
          } finally {
            await page.evaluate(() => {
              const scope = globalThis as typeof globalThis & {
                restoreTestDiagram?: () => void;
              };
              scope.restoreTestDiagram?.();
              delete scope.restoreTestDiagram;
            });
          }
          return waitForFunction(predicate, argument, options);
        },
      );
      if (failSlideImport)
        void page.route("**/@slidev/slides/2/md*", (route) =>
          route.fulfill({
            status: 200,
            contentType: "text/javascript",
            body: "export default (",
          }),
        );
      if (failAssetFetch)
        void page.route("**/diagrams/manual.svg", (route) =>
          route.fulfill({ status: 404, body: "" }),
        );
      const print = page.pdf.bind(page);
      vi.spyOn(page, "pdf").mockImplementation(async (options) => {
        // The actual print DOM must contain the finished asynchronous SVG,
        // not an empty Mermaid shadow host or a transient render container.
        const diagrams = page.locator(".print-slide-container .mermaid svg");
        const count = await diagrams.count();
        renderedDiagrams.push({
          count,
          id: count === 1 ? await diagrams.getAttribute("id") : null,
          foreignObjects: await diagrams.locator("foreignObject").count(),
          labels: await diagrams.locator("text").allTextContents(),
          lines: await Promise.all(
            (await diagrams.all()).map((drawn) =>
              drawn.evaluate(drawnFaults, mermaidParts),
            ),
          ),
        });
        renderedHeadings.push(
          await page.locator(".print-slide-container h1").allTextContents(),
        );
        renderedImages.push(
          await page
            .locator(".print-slide-container img")
            .evaluateAll((images) =>
              images.map((image) => ({
                source: image.getAttribute("src"),
                width: (image as HTMLImageElement).naturalWidth,
                height: (image as HTMLImageElement).naturalHeight,
              })),
            ),
        );
        diagnostics.unshift(
          JSON.stringify(
            await page.evaluate(() =>
              ["html", "body", "#page-root", ".print-slide-container"].map(
                (selector) => ({
                  selector,
                  boxes: [...document.querySelectorAll(selector)].map(
                    (node) => {
                      const box = node.getBoundingClientRect();
                      const style = getComputedStyle(node);
                      return {
                        x: box.x,
                        y: box.y,
                        width: box.width,
                        height: box.height,
                        breakAfter: style.breakAfter,
                        display: style.display,
                      };
                    },
                  ),
                }),
              ),
            ),
          ),
        );
        return print(options);
      });
      page.on("pageerror", (error) =>
        diagnostics.push(error.message.slice(0, 1000)),
      );
      page.on("console", (message) => {
        if (message.type() === "error")
          diagnostics.push(message.text().slice(0, 1000));
      });
    });
    return context;
  });
  const directories: string[] = [profileDirectory];
  try {
    const renders = [];
    for (let index = 0; index < 2; index += 1) {
      const directory = await mkdtemp(
        path.join(tmpdir(), "cartulary-renderer-test-"),
      );
      directories.push(directory);
      renders.push(
        await renderSlidevPDF(
          {
            source:
              source.replace(
                "twoslash: false",
                "twoslash: false\nlayout: cover",
              ) +
              "\n![Manual diagram](diagrams/manual.svg)\n" +
              `\n---\nlayout: default\n---\n\n# Automatic diagram\n\n\`\`\`mermaid\n${sixBoxes}\`\`\`\n`,
            assets,
            admittedAt: "2026-10-14T01:02:03.123456Z",
            identitySHA256: "a".repeat(64),
            expectedPages: 3,
          },
          {
            workDirectory: directory,
            endpoint: { port: await allocatePort(), portRef: "renderer.http" },
            browser,
          },
        ),
      );
    }
    expect(missingDiagramReadiness).toEqual([false, false]);
    expect(renderedDiagrams).toEqual(
      Array.from({ length: 2 }, () => ({
        count: 1,
        id: "cartulary-diagram",
        foreignObjects: 0,
        labels: [1, 2, 3, 4, 5, 6].map((box) => `Host ${box}`),
        // REQ-RPT-081: a generated flowchart has the slide kit's layout.
        lines: [{ boxes: 6, lines: 7, wrong: [], covered: [] }],
      })),
    );
    expect(renders[0]?.bytes).toEqual(renders[1]?.bytes);
    expect(renderedImages, JSON.stringify(renderedImages)).toEqual(
      Array.from({ length: 2 }, () => [
        { source: "/diagrams/manual.svg", width: 100, height: 50 },
      ]),
    );
    for (const render of renders) {
      expect(render.bytes.byteLength).toBeGreaterThan(1000);
      const document = await PDFDocument.load(render.bytes, {
        updateMetadata: false,
      });
      expect(document.getPageCount()).toBe(3);
      expect(document.getPage(0).node.Contents()).toBeDefined();
      expect(document.getPage(1).node.Contents()).toBeDefined();
      expect(document.getPage(2).node.Contents()).toBeDefined();
      expect(render.browserObservations.length).toBeGreaterThan(0);
      expect(render.browserObservations.every((entry) => entry.allowed)).toBe(
        true,
      );
    }
    expect(browser.contexts()).toHaveLength(0);
    expect(renderedHeadings).toEqual([
      ["Real rendered content", "A second page", "Automatic diagram"],
      ["Real rendered content", "A second page", "Automatic diagram"],
    ]);
    const failedDirectory = await mkdtemp(
      path.join(tmpdir(), "cartulary-renderer-failed-diagram-"),
    );
    directories.push(failedDirectory);
    await expect(
      renderSlidevPDF(
        {
          source: source + "\n```mermaid\nnot a diagram\n```\n",
          admittedAt: "2026-10-14T01:02:03.123456Z",
          identitySHA256: "a".repeat(64),
          expectedPages: 2,
        },
        {
          workDirectory: failedDirectory,
          endpoint: { port: await allocatePort(), portRef: "renderer.http" },
          browser,
        },
      ),
    ).rejects.toThrow("renderer_fonts_or_paint_failed");
    expect(renderedDiagrams).toHaveLength(2); // Failed diagrams never reach PDF capture.
    expect(browser.contexts()).toHaveLength(0);
    failAssetFetch = true;
    const missingAssetDirectory = await mkdtemp(
      path.join(tmpdir(), "cartulary-renderer-missing-asset-"),
    );
    directories.push(missingAssetDirectory);
    await expect(
      renderSlidevPDF(
        {
          source: source + "\n![Manual diagram](diagrams/manual.svg)\n",
          assets,
          admittedAt: "2026-10-14T01:02:03.123456Z",
          identitySHA256: "a".repeat(64),
          expectedPages: 2,
        },
        {
          workDirectory: missingAssetDirectory,
          endpoint: { port: await allocatePort(), portRef: "renderer.http" },
          browser,
        },
      ),
    ).rejects.toThrow("renderer_resource_missing");
    expect(renderedDiagrams).toHaveLength(2);
    expect(browser.contexts()).toHaveLength(0);
    failAssetFetch = false;
    failSlideImport = true;
    const failedImportDirectory = await mkdtemp(
      path.join(tmpdir(), "cartulary-renderer-failed-import-"),
    );
    directories.push(failedImportDirectory);
    await expect(
      renderSlidevPDF(
        {
          source,
          admittedAt: "2026-10-14T01:02:03.123456Z",
          identitySHA256: "a".repeat(64),
          expectedPages: 2,
        },
        {
          workDirectory: failedImportDirectory,
          endpoint: { port: await allocatePort(), portRef: "renderer.http" },
          browser,
        },
      ),
    ).rejects.toThrow("browser_slide_import_failed");
    expect(renderedDiagrams).toHaveLength(2);
    expect(browser.contexts()).toHaveLength(0);
    failSlideImport = false;
    // The declared port is taken, so this render fails as its server starts,
    // while the server's dependency bundle is still being written. The owner
    // removes a work directory once its render has settled; a write after
    // that would bring the directory back (within 20 ms, when it did).
    const occupied = createTCPServer();
    await new Promise<void>((resolve, reject) => {
      occupied.once("error", reject);
      occupied.listen(0, "127.0.0.1", resolve);
    });
    const occupiedAddress = occupied.address();
    if (!occupiedAddress || typeof occupiedAddress === "string")
      throw new Error("missing test port");
    const settledDirectory = await mkdtemp(
      path.join(tmpdir(), "cartulary-renderer-settled-"),
    );
    directories.push(settledDirectory);
    try {
      await expect(
        renderSlidevPDF(
          {
            source,
            admittedAt: "2026-10-14T01:02:03.123456Z",
            identitySHA256: "a".repeat(64),
            expectedPages: 2,
          },
          {
            workDirectory: settledDirectory,
            endpoint: { port: occupiedAddress.port, portRef: "renderer.http" },
            browser,
          },
        ),
      ).rejects.toThrow("renderer_server_start_failed");
    } finally {
      await new Promise<void>((resolve) => occupied.close(() => resolve()));
    }
    await rm(settledDirectory, { recursive: true });
    await new Promise((resolve) => setTimeout(resolve, 500));
    expect(existsSync(settledDirectory)).toBe(false);
    expect(browser.contexts()).toHaveLength(0);
  } catch (error) {
    if (
      !(error instanceof RenderFailure) &&
      !(error instanceof InstalledRenderFailure)
    )
      throw error;
    throw new Error(
      `Synthetic renderer characterization: ${String(error)}; ${diagnostics.slice(0, 4).join("; ")}`,
    );
  } finally {
    await browser.close();
    await Promise.all(
      directories.map((directory) =>
        rm(directory, { recursive: true, force: true }),
      ),
    );
  }
});

it("Slidev exports each click state and rejects an incorrect expected page count", async () => {
  const browser = await chromium.launch();
  const directories: string[] = [];
  const clickSource = source.replace(
    "An immutable admitted render.",
    '<v-click at="1">\n\nA revealed point.\n\n</v-click>\n\n```mermaid\nflowchart TD\n a["First"] --> b["Second"]\n```',
  );
  const createContext = browser.newContext.bind(browser);
  vi.spyOn(browser, "newContext").mockImplementation(async (options) => {
    const context = await createContext(options);
    context.on("page", (page) => {
      const print = page.pdf.bind(page);
      vi.spyOn(page, "pdf").mockImplementation(async (options) => {
        expect(
          await page.locator(".print-slide-container .mermaid svg").count(),
        ).toBe(2);
        return print(options);
      });
    });
    return context;
  });
  try {
    for (const expectedPages of [3, 2]) {
      const directory = await mkdtemp(
        path.join(tmpdir(), "cartulary-renderer-click-test-"),
      );
      directories.push(directory);
      const result = renderSlidevPDF(
        {
          source: clickSource,
          admittedAt: "2026-10-14T01:02:03Z",
          identitySHA256: "b".repeat(64),
          expectedPages,
        },
        {
          workDirectory: directory,
          endpoint: { port: await allocatePort(), portRef: "renderer.http" },
          browser,
        },
      );
      if (expectedPages === 3) {
        const document = await PDFDocument.load((await result).bytes);
        expect(document.getPageCount()).toBe(3);
      } else {
        await expect(result).rejects.toMatchObject({
          reasonCode: "click_export_page_count_mismatch",
          pageCounts: { expected: 2, observed: 3, source: "slides" },
        });
      }
      expect(browser.contexts()).toHaveLength(0);
      // The owner removes a work directory once its render has settled. The
      // next render in this process has its own roots: Slidev would hand it
      // the first render's directory, to read from and to write into.
      await rm(directory, { recursive: true });
    }
    expect(directories.filter((directory) => existsSync(directory))).toEqual(
      [],
    );
  } finally {
    await browser.close();
    await Promise.all(
      directories.map((directory) =>
        rm(directory, { recursive: true, force: true }),
      ),
    );
  }
});

it("Slidev renders generated expressions entities HTML and URLs as literal text", async () => {
  const browser = await chromium.launch();
  const directory = await mkdtemp(
    path.join(tmpdir(), "cartulary-renderer-literal-test-"),
  );
  const title = "{{ 7 * 7 }}";
  const body =
    "{{ (() => { globalThis.__literalProbe = 1; return 49 })() }} &lt; <script>alert('text')</script> https://example.invalid/plain";
  // Exact v2 source escaping; the Go owner has independent byte vectors.
  const generatedSource = source
    .replace("Real rendered content", "{{ 7 \\* 7 }}")
    .replace(
      "An immutable admitted render.",
      "{{ (() => { globalThis.\\_\\_literalProbe = 1; return 49 })() }} \\&lt; \\<script>alert('text')\\</script> https://example.invalid/plain",
    );
  const createContext = browser.newContext.bind(browser);
  let inspected = false;
  vi.spyOn(browser, "newContext").mockImplementation(async (options) => {
    const context = await createContext(options);
    context.on("page", (page) => {
      const print = page.pdf.bind(page);
      vi.spyOn(page, "pdf").mockImplementation(async (options) => {
        const first = page.locator(".print-slide-container").first();
        expect(await first.locator("h1").textContent()).toBe(title);
        expect((await first.locator("p").textContent())?.trim()).toBe(body);
        expect(await first.locator("a, script").count()).toBe(0);
        expect(
          await page.evaluate(() =>
            Object.hasOwn(globalThis, "__literalProbe"),
          ),
        ).toBe(false);
        inspected = true;
        return print(options);
      });
    });
    return context;
  });
  try {
    const output = await renderSlidevPDF(
      {
        source: generatedSource,
        admittedAt: "2026-10-14T01:02:03Z",
        identitySHA256: "c".repeat(64),
        expectedPages: 2,
      },
      {
        workDirectory: directory,
        endpoint: { port: await allocatePort(), portRef: "renderer.http" },
        browser,
      },
    );
    expect(inspected).toBe(true);
    expect((await PDFDocument.load(output.bytes)).getPageCount()).toBe(2);
  } finally {
    await browser.close();
    await rm(directory, { recursive: true, force: true });
  }
});
