// The drawings the diagram frame has made for one open builder, so the
// canvas, the block preview and the slide rail's thumbnails share them
// instead of asking the frame again. A drawing is deterministic for its
// Mermaid text, positions and reveals (Report Composition REQ-RC-113), and
// its SVG ids come from its block, so all four make the key; marks are drawn
// by the slide kit over the drawing and are not part of it. Drawings are
// strings that have passed the deck SVG admission, so views may share them.
// The least recently used drawing goes first once the cache is full.

import type { DiagramBody } from "@cartulary/slide-kit";

/** How many drawings an open builder keeps. */
const diagramDrawingCacheLimit = 256;

/** Keeps drawings of the frame's own type; the frame names it. */
export interface DiagramDrawingCache<Drawing> {
  get(blockID: string, body: DiagramBody): Drawing | undefined;
  set(blockID: string, body: DiagramBody, drawing: Drawing): void;
  /** Drops every drawing of these Mermaid texts. */
  forget(texts: ReadonlySet<string>): void;
  clear(): void;
  readonly size: number;
}

interface Kept<Drawing> {
  readonly text: string;
  readonly drawing: Drawing;
}

const drawingKey = (blockID: string, body: DiagramBody) =>
  JSON.stringify([
    blockID,
    body.mermaid,
    body.positions,
    body.reveals,
    body.dimmed_boxes,
  ]);

export function createDiagramDrawingCache<Drawing>(
  limit = diagramDrawingCacheLimit,
): DiagramDrawingCache<Drawing> {
  // In order of use, least recent first.
  const kept = new Map<string, Kept<Drawing>>();
  return {
    get(blockID, body) {
      const key = drawingKey(blockID, body);
      const entry = kept.get(key);
      if (!entry) return undefined;
      kept.delete(key);
      kept.set(key, entry);
      return entry.drawing;
    },
    set(blockID, body, drawing) {
      const key = drawingKey(blockID, body);
      kept.delete(key);
      kept.set(key, { text: body.mermaid, drawing });
      for (const oldest of kept.keys()) {
        if (kept.size <= limit) break;
        kept.delete(oldest);
      }
    },
    forget(texts) {
      for (const [key, entry] of kept)
        if (texts.has(entry.text)) kept.delete(key);
    },
    clear() {
      kept.clear();
    },
    get size() {
      return kept.size;
    },
  };
}
