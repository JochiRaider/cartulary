import { createHash } from "node:crypto";
import { existsSync, readdirSync, readFileSync, realpathSync } from "node:fs";
import { Agent } from "node:https";
import path from "node:path";
import { gzipSync } from "node:zlib";

import react from "@vitejs/plugin-react";
import { type Plugin, type Rollup, build as viteBuild } from "vite";
import { defineConfig, defineProject } from "vitest/config";

// The report builder's diagram frame (Core 04 REQ-04-046e): one
// self-contained document holding its script, with the pinned Mermaid, and
// the files of the deck's sans family inline, under a policy that admits no
// request. It is bundled apart from the application, so nothing of Mermaid
// enters the application's bundle, and served at one path by the build, the
// dev server and the preview server. With the frame's meta policy, the
// response policy below makes the script hash bind.
const diagramFramePath = "assets/report-builder/diagram-frame.html";
// The frame's response headers, authored here only. The build emits them
// beside the frame document; the preview server and the Go server
// (internal/platform/httpapi) send exactly that file's headers with the
// frame, and the dev server, which builds the frame itself, sends these.
const diagramFrameHeadersPath =
  "assets/report-builder/diagram-frame.headers.json";
const diagramFrameHeaders = {
  "Content-Security-Policy":
    "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'",
  "X-Content-Type-Options": "nosniff",
};
// The font files the frame's document holds, each once, under the fonts
// directory: the files the slide kit draws the deck's sans family from
// (packages/slide-kit/src/fonts.ts). Every test loads this file, so it
// imports no source and names them itself. The frame's script asks for
// each file the kit draws from and draws no diagram when one is not here;
// the builder's browser test fails on one here that it never asks for.
const diagramFrameFontFiles = [
  "liberation/LiberationSans-Regular.ttf",
  "liberation/LiberationSans-Bold.ttf",
  "liberation/LiberationSans-Italic.ttf",
  "liberation/LiberationSans-BoldItalic.ttf",
  "noto-sans-symbols-2/NotoSansSymbols2-Regular.ttf",
  "noto-sans-math/NotoSansMath-Regular.ttf",
  "noto-sans-symbols/NotoSansSymbols-Regular.ttf",
  "noto-emoji/NotoEmoji-wght.ttf",
  "adobe-notdef/AND-Regular.otf",
];
// The chunks of Mermaid's bundled ESM build that define the deck's diagram
// types (REQ-RC-110). The frame refuses every other type before Mermaid loads
// it, so the frame carries no other type's chunk. A refused type that reached
// its loader would fail as unparsable. The build fails unless each name below
// matched a diagram chunk, so a Mermaid upgrade that renames one stops here.
const deckDiagramChunks = new Set([
  "flowDiagram",
  "sequenceDiagram",
  "ganttDiagram",
  "timeline-definition",
  "stateDiagram-v2",
  "xychartDiagram",
  "pieDiagram",
  "quadrantDiagram",
  "sankeyDiagram",
  "ishikawaDiagram",
]);
// The pie chart is read by Mermaid's Langium-based parser, whose loader
// imports one grammar for each type it serves. The frame carries the deck's
// and refuses the others, on the same terms as the diagram chunks. A grammar
// is the loader's import named with two build hashes; a layout engine or
// KaTeX is named with one and is left alone.
const deckDiagramGrammars = new Set(["pie"]);
const refusedDiagramChunk = "\0report-builder-frame:refused-diagram";
function onlyDeckDiagramTypes(): Plugin {
  const kept = new Set<string>();
  return {
    name: "report-builder-frame-deck-diagram-types",
    enforce: "pre",
    resolveDynamicImport(specifier, importer) {
      if (importer?.includes("/mermaid/dist/chunks/mermaid.esm/")) {
        const grammar =
          typeof specifier === "string"
            ? /^\.\/(.+)-[A-Z0-9]{8}-[A-Z0-9]{8}\.mjs$/.exec(specifier)?.[1]
            : undefined;
        if (grammar === undefined) return null;
        if (!deckDiagramGrammars.has(grammar)) return refusedDiagramChunk;
        kept.add(grammar);
        return null;
      }
      if (!importer?.endsWith("/mermaid/dist/mermaid.esm.mjs")) return null;
      const chunk =
        typeof specifier === "string"
          ? /^\.\/chunks\/mermaid\.esm\/(.+)-[A-Z0-9]+\.mjs$/.exec(
              specifier,
            )?.[1]
          : undefined;
      if (chunk === undefined)
        this.error(`Mermaid imports an unexpected module: ${specifier}`);
      if (!deckDiagramChunks.has(chunk)) return refusedDiagramChunk;
      kept.add(chunk);
      return null;
    },
    resolveId: (source) =>
      source === refusedDiagramChunk ? refusedDiagramChunk : null,
    load: (id) =>
      id === refusedDiagramChunk
        ? 'throw new Error("The diagram frame draws only the deck diagram types");'
        : null,
    buildEnd(error) {
      if (error) return;
      const missing = [...deckDiagramChunks, ...deckDiagramGrammars].filter(
        (name) => !kept.has(name),
      );
      if (missing.length > 0)
        this.error(`Mermaid has no chunk named ${missing.join(", ")}`);
    },
  };
}

type DiagramFrame = { html: string; modules: string[] };

async function diagramFrameDocument(): Promise<DiagramFrame> {
  const built = await viteBuild({
    configFile: false,
    root: __dirname,
    publicDir: false,
    logLevel: "warn",
    plugins: [onlyDeckDiagramTypes()],
    build: {
      write: false,
      modulePreload: false,
      reportCompressedSize: false,
      rolldownOptions: {
        input: path.resolve(
          __dirname,
          "src/reportBuilder/view/diagramFrameScript.ts",
        ),
        output: { format: "iife", codeSplitting: false },
      },
    },
  });
  const items = (Array.isArray(built) ? built : [built]).flatMap((output) =>
    "output" in output ? output.output : [],
  );
  const [chunk] = items;
  if (items.length !== 1 || chunk?.type !== "chunk")
    throw new Error("The diagram frame must build to one script");
  // An inline script ends at the first "</script"; "<!--" changes how the
  // rest is read. "\x3C" is "<" wherever either can occur in the bundle.
  const script = chunk.code.replace(/<(\/script|!--)/gi, "\\x3C$1");
  const hash = createHash("sha256").update(script).digest("base64");
  // Each file compressed with gzip and written as hex digits, in an element
  // the browser never runs, named by its path; the frame's script reads
  // them (diagramFrameFonts.ts, which says why hex) and the kit declares
  // the faces.
  const fonts = diagramFrameFontFiles
    .map((file) => {
      const held = gzipSync(
        readFileSync(path.resolve(__dirname, "public/assets/fonts", file)),
        { level: 9 },
      ).toString("hex");
      return `<script type="application/octet-stream" data-deck-font="${file}">${held}</script>`;
    })
    .join("\n");
  const html = `<!doctype html>
<html><head><meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'sha256-${hash}'; style-src 'unsafe-inline'"><meta charset="utf-8"><title>Diagram frame</title>
${fonts}
</head><body><script>${script}</script></body></html>
`;
  return { html, modules: Object.keys(chunk.modules) };
}

// One frame per build, shared by the plugin that serves it and the one that
// writes the notices of what it holds.
type DiagramFrameBuild = {
  frame: () => Promise<DiagramFrame>;
  changed: () => void;
};
function diagramFrameBuild(): DiagramFrameBuild {
  let built: Promise<DiagramFrame> | undefined;
  return {
    frame() {
      built ??= diagramFrameDocument();
      return built;
    },
    changed() {
      built = undefined;
    },
  };
}

function reportBuilderDiagramFrame(build: DiagramFrameBuild): Plugin {
  const frameDocument = async () => (await build.frame()).html;
  const isFrame = (url: string | undefined) =>
    url?.split("?")[0] === `/${diagramFramePath}`;
  return {
    name: "report-builder-diagram-frame",
    configureServer(server) {
      // The next request builds the frame again from the changed sources.
      server.watcher.on("change", build.changed);
      server.middlewares.use((request, response, next) => {
        if (!isFrame(request.url)) return next();
        frameDocument().then((html) => {
          for (const [name, value] of Object.entries(diagramFrameHeaders))
            response.setHeader(name, value);
          response.setHeader("Content-Type", "text/html; charset=utf-8");
          response.end(html);
        }, next);
      });
    },
    configurePreviewServer(server) {
      // The headers the served build emitted; a build without them is not
      // previewed.
      const emitted: Record<string, string> = JSON.parse(
        readFileSync(
          path.resolve(
            server.config.root,
            server.config.build.outDir,
            diagramFrameHeadersPath,
          ),
          "utf8",
        ),
      );
      server.middlewares.use((request, response, next) => {
        if (isFrame(request.url))
          for (const [name, value] of Object.entries(emitted))
            response.setHeader(name, value);
        next();
      });
    },
    async generateBundle() {
      for (const id of this.getModuleIds())
        if (
          id.includes("/node_modules/mermaid/") ||
          id.includes("/reportBuilder/view/diagramFrameScript")
        )
          this.error("The application bundle contains diagram frame code");
      this.emitFile({
        type: "asset",
        fileName: diagramFramePath,
        source: await frameDocument(),
      });
      this.emitFile({
        type: "asset",
        fileName: diagramFrameHeadersPath,
        source: `${JSON.stringify(diagramFrameHeaders)}\n`,
      });
    },
  };
}

// The third-party notices of the web client (handoff G-4): one served text
// that names every package whose code the build holds, with the license text
// each is published with. A package can be published with its dependencies
// already merged into its own files, as Mermaid is, and the bundler then
// sees one package. So each package the bundler names is listed with the
// packages it depends on, as installed from the frozen lockfile.
const thirdPartyNoticesPath = "assets/third-party-notices.txt";
const licenseFileName = /^(?:license|licence|copying|notice)(?:[._-].*)?$/iu;

// The installed package a bundled module belongs to: the directory after its
// path's last node_modules segment.
function packageDirectoryOf(moduleId: string): string | null {
  const file = moduleId.replace(/^\0+/u, "").split("?")[0] ?? "";
  const marker = "/node_modules/";
  const at = file.lastIndexOf(marker);
  if (at < 0) return null;
  const parts = file.slice(at + marker.length).split("/");
  const name = parts[0]?.startsWith("@")
    ? parts.slice(0, 2)
    : parts.slice(0, 1);
  if (name.some((part) => !part) || name.length === 0) return null;
  return path.join(file.slice(0, at + marker.length), ...name);
}

// Where Node finds a dependency of the package in a directory.
function installedDependency(from: string, name: string): string | null {
  for (let directory = from; ; directory = path.dirname(directory)) {
    const modules =
      path.basename(directory) === "node_modules"
        ? directory
        : path.join(directory, "node_modules");
    const candidate = path.join(modules, name);
    if (existsSync(path.join(candidate, "package.json")))
      return realpathSync(candidate);
    if (path.dirname(directory) === directory) return null;
  }
}

type PackageManifest = {
  name?: unknown;
  version?: unknown;
  license?: unknown;
  repository?: unknown;
  dependencies?: Record<string, string>;
  optionalDependencies?: Record<string, string>;
};

// A notice line holds only what a reader can check by eye.
function noticeLine(value: unknown, label: string): string {
  if (
    typeof value !== "string" ||
    !/^[\x21-\x7e][\x20-\x7e]{0,299}$/u.test(value)
  )
    throw new Error(`The third-party notices cannot state ${label}`);
  return value;
}

function thirdPartyNoticesText(moduleIds: Iterable<string>): string {
  const entries = new Map<string, string>();
  const pending: string[] = [];
  for (const id of moduleIds) {
    const directory = packageDirectoryOf(id);
    if (directory !== null) pending.push(realpathSync(directory));
  }
  const seen = new Set<string>();
  for (let directory = pending.pop(); directory; directory = pending.pop()) {
    if (seen.has(directory)) continue;
    seen.add(directory);
    const manifest = JSON.parse(
      readFileSync(path.join(directory, "package.json"), "utf8"),
    ) as PackageManifest;
    const name = noticeLine(manifest.name, `the name of ${directory}`);
    const version = noticeLine(manifest.version, `the version of ${name}`);
    for (const dependency of Object.keys(manifest.dependencies ?? {})) {
      const installed = installedDependency(directory, dependency);
      if (installed === null)
        throw new Error(
          `${name} depends on ${dependency}, which is not installed`,
        );
      pending.push(installed);
    }
    // An optional dependency is installed only where its platform is.
    for (const dependency of Object.keys(manifest.optionalDependencies ?? {})) {
      const installed = installedDependency(directory, dependency);
      if (installed !== null) pending.push(installed);
    }
    const repository =
      typeof manifest.repository === "string"
        ? manifest.repository
        : (manifest.repository as { url?: unknown } | undefined)?.url;
    const texts = readdirSync(directory, { withFileTypes: true })
      .filter((entry) => entry.isFile() && licenseFileName.test(entry.name))
      .map((entry) => entry.name)
      .sort()
      .map((file) =>
        readFileSync(path.join(directory, file), "utf8")
          .replace(/\r\n?/gu, "\n")
          .trim(),
      );
    const rule = "=".repeat(72);
    entries.set(
      `${name} ${version}`,
      [
        rule,
        `${name} ${version}`,
        `License: ${manifest.license === undefined ? "not declared" : noticeLine(manifest.license, `the license of ${name}`)}`,
        `Source: ${repository === undefined ? "not stated" : noticeLine(repository, `the source of ${name}`)}`,
        rule,
        "",
        texts.length > 0
          ? texts.join("\n\n")
          : "This package is published without a license text.",
        "",
      ].join("\n"),
    );
  }
  const header = [
    "Third-party software in the Cartulary web client",
    "",
    "This text covers each package the web client's build bundled and the",
    "packages each of those depends on, because a package can be published",
    "with its dependencies already merged into its own files. A package",
    "listed only as a dependency may add no code to the client. Each entry",
    "gives the version, the license the package declares, where its source",
    "is published, and the license text it is published with.",
    "",
  ].join("\n");
  return `${header}\n${[...entries.keys()]
    .sort()
    .map((key) => entries.get(key))
    .join("\n")}`;
}

// A worker is a build of its own, made while the page's modules are
// transformed, and the page's bundle holds its output as one asset. So the
// worker build reports its modules through a plugin of its own, and the
// page's notices are written after every worker is built.
function thirdPartyNotices(build: DiagramFrameBuild): {
  readonly page: Plugin;
  readonly worker: Plugin;
} {
  const inWorkers = new Set<string>();
  const rendered = (bundle: Rollup.OutputBundle): string[] =>
    Object.values(bundle).flatMap((output) =>
      output.type === "chunk"
        ? Object.entries(output.modules)
            .filter(([, module]) => module.renderedLength > 0)
            .map(([id]) => id)
        : [],
    );
  return {
    page: {
      name: "third-party-notices",
      async generateBundle(_options, bundle) {
        this.emitFile({
          type: "asset",
          fileName: thirdPartyNoticesPath,
          source: thirdPartyNoticesText([
            ...(await build.frame()).modules,
            ...inWorkers,
            ...rendered(bundle),
          ]),
        });
      },
    },
    worker: {
      name: "third-party-notices-worker",
      generateBundle(_options, bundle) {
        for (const id of rendered(bundle)) inWorkers.add(id);
      },
    },
  };
}

const browserUnitIncludes = [
  "src/**/*.test.ts",
  "src/**/*.test.tsx",
  "src/**/*.spec.ts",
  "src/**/*.spec.tsx",
  "../../packages/*/src/**/*.test.ts",
  "../../packages/*/src/**/*.test.tsx",
];

const nodeUnitIncludes = [
  "src/**/*.node.test.ts",
  "../../packages/*/src/**/*.node.test.ts",
];

const harnessNodeIncludes = ["e2e/**/*.test.ts"];
const e2eAPIOrigin =
  process.env.CARTULARY_WEB_E2E_API_ORIGIN ??
  process.env.CARTULARY_DEV_API_ORIGIN ??
  "https://127.0.0.1:8080";
const tlsRoot =
  process.env.CARTULARY_WEB_E2E_TLS_ROOT_CERTIFICATE ??
  process.env.CARTULARY_DEV_TLS_ROOT_CERTIFICATE;
const tlsCertificate =
  process.env.CARTULARY_WEB_E2E_TLS_CERTIFICATE ??
  process.env.CARTULARY_DEV_TLS_CERTIFICATE;
const tlsPrivateKey =
  process.env.CARTULARY_WEB_E2E_TLS_PRIVATE_KEY ??
  process.env.CARTULARY_DEV_TLS_PRIVATE_KEY;
const fixtureTLS =
  tlsCertificate && tlsPrivateKey
    ? {
        cert: readFileSync(tlsCertificate),
        key: readFileSync(tlsPrivateKey),
        minVersion: "TLSv1.3" as const,
        maxVersion: "TLSv1.3" as const,
      }
    : undefined;
const backendAgent = tlsRoot
  ? new Agent({
      ca: readFileSync(tlsRoot),
      minVersion: "TLSv1.3",
      maxVersion: "TLSv1.3",
    })
  : undefined;
const e2eBackendProxy = {
  "/healthz": {
    target: e2eAPIOrigin,
    ...(backendAgent ? { agent: backendAgent } : {}),
  },
  "/readyz": {
    target: e2eAPIOrigin,
    ...(backendAgent ? { agent: backendAgent } : {}),
  },
  "/api": {
    target: e2eAPIOrigin,
    ...(backendAgent ? { agent: backendAgent } : {}),
  },
  "/ws": {
    target: e2eAPIOrigin,
    ...(backendAgent ? { agent: backendAgent } : {}),
    ws: true,
  },
};

const frame = diagramFrameBuild();
const notices = thirdPartyNotices(frame);

export default defineConfig(({ mode }) => ({
  plugins: [
    react(),
    reportBuilderDiagramFrame(frame),
    notices.page,
    {
      name: "production-fixture-boundary",
      generateBundle() {
        if (mode === "measurement") return;
        for (const id of this.getModuleIds()) {
          if (
            id.includes("/src/measurement/") ||
            id.includes("NetworkFlowGridLoadFixture")
          ) {
            this.error(
              "Production module graph contains a measurement fixture",
            );
          }
        }
      },
    },
  ],
  // A module worker, so that it shares the page's module format and a module
  // it imports is bundled once into it.
  worker: {
    format: "es",
    plugins: () => [notices.worker],
  },
  build: {
    rollupOptions: {
      input:
        mode === "measurement"
          ? {
              app: path.resolve(__dirname, "index.html"),
              measurement: path.resolve(__dirname, "measurement.html"),
              presence: path.resolve(__dirname, "presence.html"),
            }
          : path.resolve(__dirname, "index.html"),
    },
  },
  server: {
    ...(fixtureTLS ? { https: fixtureTLS } : {}),
    fs: {
      allow: [path.resolve(__dirname, "..", "..")],
    },
    proxy: e2eBackendProxy,
  },
  preview: {
    ...(fixtureTLS ? { https: fixtureTLS } : {}),
    proxy: e2eBackendProxy,
  },
  test: {
    projects: [
      defineProject({
        test: {
          name: "node-unit",
          environment: "node",
          include: nodeUnitIncludes,
          exclude: [
            "../../packages/report-renderer/**",
            "../../packages/slide-kit/**",
          ],
          testTimeout: 15_000,
        },
      }),
      defineProject({
        test: {
          name: "browser-unit",
          environment: "jsdom",
          include: browserUnitIncludes,
          exclude: [
            "../../packages/report-renderer/**",
            "../../packages/slide-kit/**",
            ...nodeUnitIncludes,
          ],
          testTimeout: 15_000,
          setupFiles: [
            "./src/testing/testSetup.ts",
            "./src/testing/testSetup.dom.ts",
          ],
        },
      }),
      defineProject({
        test: {
          name: "renderer-node",
          environment: "node",
          include: [
            "../../packages/report-renderer/src/**/*.test.ts",
            "../../packages/slide-kit/src/**/*.test.ts",
          ],
          testTimeout: 60_000,
          hookTimeout: 30_000,
        },
      }),
      defineProject({
        test: {
          name: "harness-node",
          environment: "node",
          include: harnessNodeIncludes,
          setupFiles: ["./src/testing/testSetup.ts"],
        },
      }),
    ],
  },
}));
