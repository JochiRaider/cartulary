import { mkdir, writeFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { createDataUtils, resolveOptions } from "@slidev/cli";
import type { Browser } from "playwright-chromium";

import type { DeckDocument } from "../../slide-kit/src/document.ts";
import type { DeckPage } from "../../slide-kit/src/pages.ts";
import {
  type BrowserEndpoint,
  installBrowserPolicy,
} from "./browser-policy.ts";
import {
  type DeckPageData,
  type DeckPageRefusal,
  type DeckPageState,
  deckDataPath,
  deckImagePath,
  deckStateAttribute,
} from "./deck-page-data.ts";
import { RenderFailure } from "./failure.ts";
import { normalizeDeckPDF } from "./pdf.ts";
import { openSlidevHost, type SlidevHost } from "./slidev-host.ts";

// Report Composition REQ-RC-133: a rendered PDF is at most 250 MiB.
const deckPDFLimit = 250 * 1024 * 1024;

export interface DeckRenderInput {
  readonly deck: DeckDocument;
  readonly pages: readonly DeckPage[];
  // PNG bytes of each image block, in the request's block_id order.
  readonly images: readonly { block_id: string; bytes: Uint8Array }[];
  readonly documentSHA256: string;
}

export type DeckRenderResult =
  | { readonly outcome: "rendered"; readonly bytes: Uint8Array }
  | {
      readonly outcome: "refused";
      readonly refusal: {
        reason_code: string;
        slide_id: string | null;
        block_id: string | null;
        construct: string | null;
      };
    };

const failure = (reason: string) =>
  new RenderFailure("deck_export_failed", reason);

// The parts of the pinned Mermaid the page uses: the engine and the layout
// parts the placed layout plug-in needs (slide-kit layout.ts).
function mermaidModule(relative: string) {
  return fileURLToPath(import.meta.resolve(`mermaid/dist/${relative}`));
}

// The one host component every page uses. It is renderer-owned code made
// only from installed module paths; no deck content becomes code.
function deckPageComponent() {
  const paths = {
    mermaid: mermaidModule("mermaid.esm.mjs"),
    common: mermaidModule("chunks/mermaid.esm/chunk-WA6RL3DZ.mjs"),
    dagre: mermaidModule("chunks/mermaid.esm/dagre-WMVPSHVI.mjs"),
    page: fileURLToPath(new URL("./deck-page.ts", import.meta.url)),
  };
  return `<script setup>
import { onMounted, ref } from "vue";
import mermaid from ${JSON.stringify(paths.mermaid)};
import { clusterDb, createCommonLayoutRenderer, sortNodesByHierarchy } from ${JSON.stringify(paths.common)};
import { measureDagreLayout, prepareLayoutForDagre, runDagreLayoutCore } from ${JSON.stringify(paths.dagre)};
import { drawDeckPage } from ${JSON.stringify(paths.page)};
const props = defineProps({ page: { type: Number, required: true } });
const host = ref(null);
onMounted(() => drawDeckPage(host.value, props.page, {
  mermaid,
  layout: { clusterDb, createCommonLayoutRenderer, sortNodesByHierarchy, measureDagreLayout, prepareLayoutForDagre, runDagreLayoutCore },
}));
</script>
<template><div ref="host" class="cartulary-deck-page" style="position: absolute; left: 0; top: 0; width: 1280px; height: 720px"></div></template>
`;
}

function deckSlides(pageCount: number) {
  const headmatter =
    "---\ntheme: default\nlayout: none\ndownload: false\nclickAnimation: false\nlineNumbers: false\nmonaco: false\ntwoslash: false\n---\n\n";
  return Array.from(
    { length: pageCount },
    (_, index) =>
      `${index === 0 ? headmatter : "\n---\nlayout: none\n---\n\n"}<DeckPage :page="${index}" />\n`,
  ).join("");
}

// The caller owns an isolated, empty work directory, the declared endpoint,
// the browser process, the OS sandbox and the stage deadline. This adapter
// owns Slidev's server and the browser context and always closes both.
export async function renderDeckPDF(
  input: DeckRenderInput,
  runtime: {
    workDirectory: string;
    endpoint: BrowserEndpoint;
    browser: Browser;
  },
): Promise<DeckRenderResult> {
  const entry = path.join(runtime.workDirectory, "slides.md");
  await writeFile(entry, deckSlides(input.pages.length), {
    flag: "wx",
    mode: 0o600,
  });
  const components = path.join(runtime.workDirectory, "components");
  await mkdir(components, { mode: 0o700 });
  await writeFile(path.join(components, "DeckPage.vue"), deckPageComponent(), {
    flag: "wx",
    mode: 0o600,
  });
  // Speaker notes never reach the page (REQ-RC-132).
  const data: DeckPageData = {
    slides: input.deck.slides.map((slide) => ({ ...slide, notes: "" })),
    pages: input.pages,
    images: input.images.map((image) => image.block_id),
  };
  const dataBody = JSON.stringify(data);
  const imagePaths = new Map(
    input.images.map((image, index) => [deckImagePath(index), image.bytes]),
  );
  const theme = path.dirname(
    fileURLToPath(import.meta.resolve("@slidev/theme-default/package.json")),
  );
  const options = await resolveOptions(
    { entry, theme, routerMode: "history", withoutNotes: true },
    "export",
  );
  // As for generated reports: this attempt's project is its own work
  // directory alone, and Slidev's derived state is rebuilt from these roots.
  const userRoot = path.dirname(options.entry);
  options.userRoot = userRoot;
  options.userWorkspaceRoot = userRoot;
  options.userPkgJson = {};
  options.roots = [...options.themeRoots, ...options.addonRoots, userRoot];
  options.data.config.fonts = {
    ...options.data.config.fonts,
    provider: "none",
    webfonts: [],
    sans: ["sans-serif"],
    serif: ["serif"],
    mono: ["monospace"],
    local: ["sans-serif", "serif", "monospace"],
  };
  options.data.config.canvasWidth = 1280;
  options.data.config.aspectRatio = 16 / 9;
  options.utils = await createDataUtils(options);
  const width = 1280;
  const height = 720;
  const context = await runtime.browser.newContext({
    viewport: { width, height },
    deviceScaleFactor: 1,
    locale: "en-US",
    timezoneId: "UTC",
    colorScheme: "light",
    serviceWorkers: "block",
  });
  let host: SlidevHost | undefined;
  try {
    const policy = await installBrowserPolicy(
      context,
      runtime.endpoint,
      "slidev_export",
    );
    let failureReason = "renderer_server_start_failed";
    try {
      host = await openSlidevHost({
        options,
        workDirectory: runtime.workDirectory,
        endpoint: runtime.endpoint,
        printPath: "/print?print=true",
        slidev: {
          unocss: { inspector: false },
          vue: { template: { transformAssetUrls: false } },
          markdown: { markdownOptions: { linkify: false, typographer: false } },
        },
        route(url) {
          if (url === deckDataPath)
            return { type: "application/json", body: dataBody };
          const image = imagePaths.get(url);
          return image ? { type: "image/png", body: image } : undefined;
        },
      });
      const page = await context.newPage();
      let browserError: string | undefined;
      let resourceError: string | undefined;
      page.on("pageerror", () => {
        browserError ??= "browser_render_error";
      });
      page.on("console", (message) => {
        if (
          message.type() === "error" &&
          message.text().startsWith("slide failed to load")
        )
          browserError ??= "browser_slide_import_failed";
      });
      page.on("response", (response) => {
        if (response.status() >= 400)
          resourceError ??=
            response.status() === 404
              ? "renderer_resource_missing"
              : response.status() === 500
                ? "renderer_resource_transform_failed"
                : "renderer_resource_load_failed";
      });
      page.on("requestfailed", () => {
        resourceError ??= "renderer_resource_load_failed";
      });
      await page.emulateMedia({ media: "screen", colorScheme: "light" });
      failureReason = "renderer_page_load_failed";
      await page.goto(
        `http://127.0.0.1:${runtime.endpoint.port}/print?print=true`,
        {
          waitUntil: "networkidle",
        },
      );
      const assertPage = () => {
        policy.assertAllowed();
        if (resourceError) throw failure(resourceError);
        if (browserError) throw failure(browserError);
      };
      assertPage();
      failureReason = "renderer_print_surface_missing";
      await page.locator(".print-slide-container").first().waitFor();
      await page
        .locator(".slidev-slide-loading")
        .waitFor({ state: "detached" });
      await page.addStyleTag({
        content: `
        @page { size: ${width}px ${height}px; margin: 0; }
        html.print, html.print body, html.print #app { height: auto; }
        html.print #page-root { display: block; }
        .print-slide-container:last-child { break-after: auto; }
      `,
      });
      // Drawing time grows with the deck; the supervisor's stage deadline
      // bounds it, not a browser timer.
      failureReason = "renderer_fonts_or_paint_failed";
      await page.waitForFunction(
        (attribute) => document.documentElement.hasAttribute(attribute),
        deckStateAttribute,
        { timeout: 0 },
      );
      const state = await page.evaluate(() => {
        const deck = (
          globalThis as typeof globalThis & { cartularyDeck?: DeckPageState }
        ).cartularyDeck;
        return {
          refusal: deck?.refusal ?? null,
          failure: deck?.failure ?? null,
          drawn: deck?.drawn ?? 0,
        };
      });
      assertPage();
      if (state.refusal) return refusedBy(state.refusal);
      if (state.failure) throw failure(state.failure);
      await page.evaluate(async () => {
        await document.fonts.ready;
        await new Promise<void>((resolve) => {
          requestAnimationFrame(() => requestAnimationFrame(() => resolve()));
        });
      });
      assertPage();
      // Each print page holds exactly its own host, in page order.
      const order = await page
        .locator(".print-slide-container")
        .evaluateAll((containers) =>
          containers.map((container) => {
            const hosts = container.querySelectorAll(".cartulary-deck-page");
            const host = hosts[0];
            return hosts.length === 1 &&
              host instanceof HTMLElement &&
              host.dataset.drawn === "true"
              ? Number(host.dataset.page)
              : -1;
          }),
        );
      if (
        order.length !== input.pages.length ||
        order.some((pageIndex, index) => pageIndex !== index)
      )
        throw new RenderFailure(
          "deck_export_failed",
          "deck_page_count_mismatch",
          {
            expected: input.pages.length,
            observed: order.length,
            source: "slides",
          },
        );
      failureReason = "renderer_pdf_export_failed";
      const bytes = await page.pdf({
        width: `${width}px`,
        height: `${height}px`,
        margin: { top: 0, bottom: 0, left: 0, right: 0 },
        printBackground: true,
        preferCSSPageSize: true,
      });
      assertPage();
      if (bytes.byteLength > deckPDFLimit) return tooLarge();
      const normalized = await normalizeDeckPDF(bytes, {
        expectedPages: input.pages.length,
        documentSHA256: input.documentSHA256,
      });
      if (normalized.byteLength > deckPDFLimit) return tooLarge();
      return { outcome: "rendered", bytes: normalized };
    } catch (error) {
      policy.assertNoViolation();
      if (error instanceof RenderFailure) throw error;
      throw failure(failureReason);
    }
  } finally {
    // Close print clients before the shared endpoint (slidev-host.ts).
    try {
      await context.close();
    } finally {
      await host?.close();
    }
  }
}

function refusedBy(refusal: DeckPageRefusal): DeckRenderResult {
  return {
    outcome: "refused",
    refusal: {
      reason_code: refusal.reason_code,
      slide_id: refusal.slide_id,
      block_id: refusal.block_id,
      construct: refusal.construct,
    },
  };
}

function tooLarge(): DeckRenderResult {
  return {
    outcome: "refused",
    refusal: {
      reason_code: "export_too_large",
      slide_id: null,
      block_id: null,
      construct: null,
    },
  };
}
