// The parts of the pinned Mermaid build the diagram frame imports
// (diagramFrameScript.ts): the bundled ESM build and the two layout chunks the
// report renderer also loads (packages/report-renderer/src/deck-render.ts).
// Mermaid's package types do not describe these files.

declare module "mermaid/dist/mermaid.esm.mjs" {
  import type { MermaidEngine } from "@cartulary/slide-kit";

  const mermaid: MermaidEngine;
  export default mermaid;
}

declare module "mermaid/dist/chunks/mermaid.esm/chunk-WA6RL3DZ.mjs" {
  import type { MermaidLayoutParts } from "@cartulary/slide-kit";

  export const clusterDb: MermaidLayoutParts["clusterDb"];
  export const createCommonLayoutRenderer: MermaidLayoutParts["createCommonLayoutRenderer"];
  export const sortNodesByHierarchy: MermaidLayoutParts["sortNodesByHierarchy"];
}

declare module "mermaid/dist/chunks/mermaid.esm/dagre-WMVPSHVI.mjs" {
  import type { MermaidLayoutParts } from "@cartulary/slide-kit";

  export const measureDagreLayout: MermaidLayoutParts["measureDagreLayout"];
  export const prepareLayoutForDagre: MermaidLayoutParts["prepareLayoutForDagre"];
  export const runDagreLayoutCore: MermaidLayoutParts["runDagreLayoutCore"];
}
