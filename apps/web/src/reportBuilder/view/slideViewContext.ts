// What every slide view of one open builder shares: the one diagram frame
// with the drawings it made, the deck fonts declared on the page, Evidence's
// preview client and the images read through it. The builder opens it when
// it opens and closes it when it closes, so a page that never opens the
// builder loads no Mermaid and declares no deck font, and no image outlives
// the builder.
//
// Each deck font file is read from the web build once for the builder. The
// page declares its faces from those bytes and sends the same bytes to each
// diagram frame, which can fetch nothing.

import { installDeckFonts } from "@cartulary/slide-kit";

import { createDeckFontFileReader } from "../../services/deckFontFiles";
import type { EvidencePreviewClient } from "../../services/evidencePreviewClient";
import { type DiagramFrame, openDiagramFrame } from "./diagramFrame";
import { createSlideImageStore, type SlideImageStore } from "./slideImageStore";

// The deck's vendored font files, served with the web build (tracker §3.3:
// faces are declared on the page, never in a slide's shadow root).
const deckFontBase = "/assets/fonts";

export interface SlideViewContext {
  // The deck's incident; images of any other incident are withheld.
  readonly incidentId: string;
  readonly frame: DiagramFrame;
  readonly previews: EvidencePreviewClient;
  // The images read for every view, through `previews` from the incident.
  readonly images: SlideImageStore;
  // Settles when the deck fonts have loaded on the page, or failed to.
  readonly fonts: Promise<void>;
}

export interface OpenSlideViewContext extends SlideViewContext {
  close(): void;
}

export function openSlideViewContext(input: {
  readonly document: Document;
  readonly incidentId: string;
  readonly previews: EvidencePreviewClient;
}): OpenSlideViewContext {
  const fontFile = createDeckFontFileReader(deckFontBase);
  const frame = openDiagramFrame(input.document, fontFile);
  const images = createSlideImageStore({
    previews: input.previews,
    incidentId: input.incidentId,
  });
  const fonts = installDeckFonts(input.document, {
    kind: "bytes",
    file: fontFile,
  });
  // Each view reads the outcome; the failure is theirs to report.
  fonts.catch(() => undefined);
  return {
    incidentId: input.incidentId,
    frame,
    previews: input.previews,
    images,
    fonts,
    close: () => {
      images.close();
      frame.close();
    },
  };
}
