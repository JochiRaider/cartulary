// The files of the pinned Mermaid build that draw, and the slide kit's layout
// that every flowchart and state diagram is arranged with: a deck's (Report
// Composition REQ-RC-112, REQ-RC-115) and a generated report's (Reporting
// REQ-RPT-081). Each page that draws loads these same files.
import { fileURLToPath } from "node:url";

const engine = "mermaid.esm.mjs";
const common = "chunks/mermaid.esm/chunk-WA6RL3DZ.mjs";
const dagre = "chunks/mermaid.esm/dagre-WMVPSHVI.mjs";

// The slide kit's modules that the layout is made of, and their directory.
export const layoutModules = [
  "layout.ts",
  "layout-data.ts",
  "layout-lines.ts",
  "arrow-routes.ts",
] as const;
export const slideKitDirectory = fileURLToPath(
  new URL("../../slide-kit/src/", import.meta.url),
);

// Where a page finds a module: the installed files for a page that Vite
// serves, or the routes of the page's own server.
export interface ModulePlaces {
  mermaid(relative: string): string;
  kit(name: (typeof layoutModules)[number]): string;
}
export const installedModules: ModulePlaces = {
  mermaid: (relative) =>
    fileURLToPath(import.meta.resolve(`mermaid/dist/${relative}`)),
  kit: (name) => `${slideKitDirectory}${name}`,
};

// The start of a page's module: `mermaid`, and `layoutParts` as the slide
// kit's layout takes them. Renderer-owned code made only from module places.
export const mermaidImports = ({ mermaid }: ModulePlaces) =>
  `import mermaid from ${JSON.stringify(mermaid(engine))};
import { createCommonLayoutRenderer } from ${JSON.stringify(mermaid(common))};
import { prepareLayoutForDagre, runDagreLayoutCore } from ${JSON.stringify(mermaid(dagre))};
const layoutParts = { createCommonLayoutRenderer, prepareLayoutForDagre, runDagreLayoutCore };
`;

// The same, with the layout registered for the release profile, for a page
// that draws without the slide kit's own drawer.
export const arrangedMermaid = (places: ModulePlaces) =>
  `import { slideLayoutLoader } from ${JSON.stringify(places.kit("layout.ts"))};
${mermaidImports(places)}mermaid.registerLayoutLoaders([slideLayoutLoader(layoutParts)]);
`;
