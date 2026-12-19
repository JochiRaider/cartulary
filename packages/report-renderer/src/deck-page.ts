// Runs in the deck export's print page, served by Slidev's Vite server. Each
// PDF page is one Slidev slide holding one host element; the slide kit draws
// everything inside the host's shadow root. Slidev's click system is not
// used: a reveal step is its own page.
//
// The page first draws every diagram in document order, stopping at the
// first that cannot be drawn, then draws its pages. It reports through the
// root element's data-cartulary-deck attribute: "drawn", "refused" or
// "failed", and through globalThis.cartularyDeck for the stage.

import type {
  DiagramDrawing,
  MermaidEngine,
} from "../../slide-kit/src/diagram.ts";
import {
  createDiagramDrawer,
  diagramRenderID,
} from "../../slide-kit/src/diagram.ts";
import { installDeckFonts } from "../../slide-kit/src/fonts.ts";
import type { MermaidLayoutParts } from "../../slide-kit/src/layout.ts";
import { drawSlide, type SlideAssets } from "../../slide-kit/src/slide.ts";
import {
  type DeckPageData,
  type DeckPageState,
  deckDataPath,
  deckImagePath,
  deckStateAttribute,
} from "./deck-page-data.ts";

interface Prepared {
  readonly data: DeckPageData;
  readonly assets: SlideAssets;
}

const state: DeckPageState = { refusal: null, failure: null, drawn: 0 };
(
  globalThis as typeof globalThis & { cartularyDeck?: DeckPageState }
).cartularyDeck = state;
let prepared: Promise<Prepared | null> | undefined;

function report(value: "drawn" | "refused" | "failed") {
  document.documentElement.setAttribute(deckStateAttribute, value);
}

async function prepare(
  mermaid: MermaidEngine,
  layout: MermaidLayoutParts,
): Promise<Prepared | null> {
  const response = await fetch(deckDataPath);
  if (!response.ok) throw new Error("deck_data_missing");
  const data = (await response.json()) as DeckPageData;
  try {
    await installDeckFonts(document, { kind: "local" });
  } catch {
    state.failure = "deck_fonts_missing";
    report("failed");
    return null;
  }
  const drawer = createDiagramDrawer(document, mermaid, layout);
  const diagrams = new Map<string, DiagramDrawing>();
  for (const slide of data.slides) {
    for (const row of slide.rows)
      for (const column of row.columns)
        for (const block of column.blocks) {
          if (block.kind !== "diagram") continue;
          const result = await drawer.draw(
            block.diagram,
            diagramRenderID(block.block_id),
          );
          if (!result.ok) {
            state.refusal = {
              reason_code: result.fault.reason,
              slide_id: slide.slide_id,
              block_id: block.block_id,
              construct: result.fault.construct,
            };
            report("refused");
            return null;
          }
          diagrams.set(block.block_id, result);
        }
  }
  const images = new Map<string, Uint8Array>();
  for (const [index, blockID] of data.images.entries()) {
    const image = await fetch(deckImagePath(index));
    if (!image.ok) throw new Error("deck_image_missing");
    images.set(blockID, new Uint8Array(await image.arrayBuffer()));
  }
  return { data, assets: { diagrams, images } };
}

export function drawDeckPage(
  host: HTMLElement,
  pageIndex: number,
  engine: { mermaid: MermaidEngine; layout: MermaidLayoutParts },
): void {
  prepared ??= prepare(engine.mermaid, engine.layout);
  prepared
    .then(async (deck) => {
      if (!deck) return;
      const page = deck.data.pages[pageIndex];
      const slide = page ? deck.data.slides[page.slideIndex] : undefined;
      if (!page || !slide) throw new Error("deck_page_missing");
      host.dataset.page = String(pageIndex);
      const root = host.shadowRoot ?? host.attachShadow({ mode: "open" });
      await drawSlide(root, slide, page.step, deck.assets).ready;
      host.dataset.drawn = "true";
      state.drawn += 1;
      if (state.drawn === deck.data.pages.length) report("drawn");
    })
    .catch(() => {
      state.failure ??= "renderer_fonts_or_paint_failed";
      report("failed");
    });
}
