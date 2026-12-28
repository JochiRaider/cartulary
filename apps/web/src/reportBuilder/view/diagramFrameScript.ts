// The diagram frame's script (Core 04 REQ-04-046e; Report Composition
// REQ-RC-141). The web build bundles it, with the pinned Mermaid, into the
// frame document's one inline script (vite.config.ts); the application never
// imports it. The frame is sandboxed without its own origin and its policy
// admits no request, so Mermaid draws where nothing can be fetched and nothing
// of the application can be read. Its document holds no font: its parent page
// sends it the deck font files it draws with. It draws one diagram at a time
// for its parent page with the slide kit's drawer, the same drawer the export
// page uses, and the page admits every drawing again before showing it.

import {
  createDiagramDrawer,
  diagramRenderID,
  drawnText,
  installDeckFonts,
  refusedStatementLine,
} from "@cartulary/slide-kit";
import {
  clusterDb,
  createCommonLayoutRenderer,
  sortNodesByHierarchy,
} from "mermaid/dist/chunks/mermaid.esm/chunk-WA6RL3DZ.mjs";
import {
  measureDagreLayout,
  prepareLayoutForDagre,
  runDagreLayoutCore,
} from "mermaid/dist/chunks/mermaid.esm/dagre-WMVPSHVI.mjs";
import mermaid from "mermaid/dist/mermaid.esm.mjs";

import { diagramErrorLine } from "./diagramErrorLine";
import {
  type DiagramFrameReply,
  type DiagramFrameRequest,
  diagramFrameFontFamilies,
  diagramFrameReady,
  readDiagramFrameFonts,
  readDiagramFrameRequest,
} from "./diagramFrameProtocol";

// The parent page sends the files of the frame's families once, after the
// frame says it is ready. The kit declares their faces from those bytes, and
// text is measured only once they have loaded: a diagram asked for earlier
// waits for them. The first files sent are the frame's fonts for its life.
let takeFontFiles!: (files: ReadonlyMap<string, ArrayBuffer>) => void;
const fonts = new Promise<ReadonlyMap<string, ArrayBuffer>>((resolve) => {
  takeFontFiles = resolve;
}).then((files) =>
  installDeckFonts(
    document,
    {
      kind: "bytes",
      file: (path) => {
        const bytes = files.get(path);
        if (!bytes) throw new Error(`The frame was sent no font file ${path}`);
        return bytes;
      },
    },
    diagramFrameFontFamilies,
  ),
);
// A drawing that waits for the fonts answers for their failure.
fonts.catch(() => undefined);
const drawer = createDiagramDrawer(document, mermaid, {
  clusterDb,
  createCommonLayoutRenderer,
  sortNodesByHierarchy,
  measureDagreLayout,
  prepareLayoutForDagre,
  runDagreLayoutCore,
});

async function draw({
  request,
  blockID,
  body,
}: DiagramFrameRequest): Promise<DiagramFrameReply> {
  try {
    await fonts;
    const result = await drawer.draw(body, diagramRenderID(blockID), {
      places: true,
    });
    // The drawer says only that the text does not parse; parsing it again
    // with the same configuration yields Mermaid's error and its line. A
    // statement a text check refuses stands on a line the kit names.
    // The drawer hands Mermaid the text as drawn, so the line is found in it.
    const text = drawnText(body.mermaid);
    const line = result.ok
      ? null
      : result.fault.reason === "diagram_unparsable"
        ? await mermaid.mermaidAPI.getDiagramFromText(text).then(
            () => null,
            (error: unknown) => diagramErrorLine(text, error),
          )
        : refusedStatementLine(text, result.fault);
    return { request, result, line };
  } catch {
    return {
      request,
      result: {
        ok: false,
        fault: { reason: "diagram_conversion_refused", construct: null },
      },
      line: null,
    };
  }
}

let queue: Promise<unknown> = Promise.resolve();
addEventListener("message", (event) => {
  if (event.source !== parent) return;
  const files = readDiagramFrameFonts(event.data);
  if (files) {
    takeFontFiles(files);
    return;
  }
  const request = readDiagramFrameRequest(event.data);
  if (!request) return;
  // Answer only the origin that asked.
  const origin = event.origin;
  queue = queue
    .then(() => draw(request))
    .then((reply) => parent.postMessage(reply, origin))
    .catch(() => undefined);
});
parent.postMessage(diagramFrameReady, "*");
