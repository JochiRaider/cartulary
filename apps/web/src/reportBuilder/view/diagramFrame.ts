// The builder page's side of the diagram frame (Core 04 REQ-04-046e; Report
// Composition REQ-RC-141). One frame serves the builder: an iframe sandboxed
// with scripts only, so its page has no origin of its own, loaded by URL from
// the web build. It draws one diagram at a time, because Mermaid's
// configuration is global. The page takes messages only from that frame's
// window with the opaque origin "null", and passes every drawing through the
// deck SVG admission (slide kit admit-svg.ts) before anything can show it.
//
// The frame's document holds no font and its policy admits no request, so
// the page sends each frame that becomes ready the deck font files it draws
// with, before any diagram. They are the bytes the page read for its own
// faces. A page that cannot read them asks the frame for nothing.
//
// No browser mechanism stops a frame from navigating itself, so a frame that
// loads a second time is discarded (REQ-04-046e) and later diagrams go to a
// new frame. The page sees a navigation only when the new document loads,
// which can be long after the old one started it, and the old document may
// answer in between, so the page cannot tell which text started it. Every
// text that frame was asked to draw is therefore refused for the rest of the
// builder's life: none is sent to a frame again, none is served from the
// drawings kept, and each view withdraws any drawing of one (onRefusal). A
// frame that does not become ready or answer in time is discarded without
// refusing anything.
//
// The drawings the frame made are kept for the builder (diagramDrawingCache.ts),
// so a view that asks for a block's text again, as the rail's thumbnails do
// after the canvas, is answered without asking the frame. A request served
// from them still takes its turn after earlier requests, so every view gets
// its answers in the order it asked. The refusal that stands for a frame that
// navigated, timed out or closed is never kept: it says nothing about the
// text.

import {
  admitDeckSVG,
  type DiagramBody,
  type DiagramResult,
} from "@cartulary/slide-kit";

import { createDiagramDrawingCache } from "./diagramDrawingCache";
import {
  type DiagramFrameReply,
  diagramFrameFonts,
  diagramFrameReady,
  diagramFrameURL,
  readDiagramFrameReply,
} from "./diagramFrameProtocol";

export interface DiagramFrameDrawing {
  // Every drawing in an ok result has passed the deck SVG admission.
  readonly result: DiagramResult;
  readonly line: number | null;
}

export interface DiagramFrame {
  draw(blockID: string, body: DiagramBody): Promise<DiagramFrameDrawing>;
  /** Whether a frame that navigated was asked to draw this text. */
  refused(text: string): boolean;
  /** Calls the listener whenever texts are refused; returns its removal. */
  onRefusal(listener: () => void): () => void;
  close(): void;
}

const refused: DiagramFrameDrawing = {
  result: {
    ok: false,
    fault: { reason: "diagram_conversion_refused", construct: null },
  },
  line: null,
};

function admit(
  document: Document,
  reply: DiagramFrameReply,
): DiagramFrameDrawing {
  if (!reply.result.ok) return { result: reply.result, line: reply.line };
  const svgs: string[] = [];
  for (const svg of reply.result.svgs) {
    const admitted = admitDeckSVG(document, svg);
    if (admitted === null) return refused;
    svgs.push(admitted);
  }
  return { result: { ...reply.result, svgs }, line: null };
}

/** How long a frame may take to become ready, or to answer one diagram. */
export const diagramFrameTimeout = 30_000;

interface FrameInstance {
  readonly element: HTMLIFrameElement;
  // Whether the frame became ready and was sent its fonts.
  readonly loaded: Promise<boolean>;
  // Every text this frame was asked to draw, refused if it navigates.
  readonly asked: Set<string>;
  discard(): void;
}

export function openDiagramFrame(
  document: Document,
  // Answers with the bytes of the deck font file at a path.
  fontFile: (path: string) => Promise<ArrayBuffer>,
): DiagramFrame {
  const view = document.defaultView;
  if (!view) throw new Error("diagram frame needs a window");
  const navigatedTexts = new Set<string>();
  const drawings = createDiagramDrawingCache<DiagramFrameDrawing>();
  const refusalListeners = new Set<() => void>();
  let closed = false;
  let current: FrameInstance | null = null;
  let sequence = 0;
  let waiting: {
    readonly request: number;
    readonly frame: FrameInstance;
    readonly settle: (reply: DiagramFrameReply | null) => void;
  } | null = null;

  const open = (): FrameInstance => {
    const element = document.createElement("iframe");
    element.setAttribute("sandbox", "allow-scripts");
    element.title = "Diagram drawing";
    element.tabIndex = -1;
    element.setAttribute("aria-hidden", "true");
    // Laid out at the export page's size, out of sight; it is never shown.
    Object.assign(element.style, {
      position: "fixed",
      left: "-20000px",
      top: "0",
      width: "1280px",
      height: "720px",
      border: "0",
      pointerEvents: "none",
    });
    element.src = diagramFrameURL;
    let becomeReady!: (ready: boolean) => void;
    const loaded = new Promise<boolean>((resolve) => {
      becomeReady = resolve;
    });
    const readyTimer = view.setTimeout(
      () => instance.discard(),
      diagramFrameTimeout,
    );
    let loads = 0;
    let ready = false;
    const listen = (event: MessageEvent) => {
      if (event.source !== element.contentWindow || event.origin !== "null")
        return;
      if (event.data === diagramFrameReady) {
        // A frame is sent its fonts once, however often it says it is ready.
        if (ready) return;
        ready = true;
        view.clearTimeout(readyTimer);
        diagramFrameFonts(fontFile).then(
          (fonts) => {
            // The frame's origin is opaque, so no other target can name it.
            // A frame discarded meanwhile has no window to send to.
            element.contentWindow?.postMessage(fonts, "*");
            becomeReady(true);
          },
          () => becomeReady(false),
        );
        return;
      }
      const reply = readDiagramFrameReply(event.data);
      if (
        !reply ||
        waiting?.frame !== instance ||
        reply.request !== waiting.request
      )
        return;
      const { settle } = waiting;
      waiting = null;
      settle(reply);
    };
    const navigated = () => {
      loads += 1;
      if (loads < 2) return;
      for (const text of instance.asked) navigatedTexts.add(text);
      drawings.forget(instance.asked);
      instance.discard();
      for (const listener of refusalListeners) listener();
    };
    const instance: FrameInstance = {
      element,
      loaded,
      asked: new Set(),
      discard() {
        view.clearTimeout(readyTimer);
        view.removeEventListener("message", listen);
        element.removeEventListener("load", navigated);
        element.remove();
        becomeReady(false);
        if (current === instance) current = null;
        if (waiting?.frame === instance) {
          const { settle } = waiting;
          waiting = null;
          settle(null);
        }
      },
    };
    view.addEventListener("message", listen);
    element.addEventListener("load", navigated);
    document.body.appendChild(element);
    return instance;
  };

  // The first frame opens at once, so Mermaid is ready by the first diagram.
  current = open();
  const ask = async (
    blockID: string,
    body: DiagramBody,
  ): Promise<DiagramFrameReply | null> => {
    if (closed) return null;
    current ??= open();
    const frame = current;
    if (!(await frame.loaded) || closed) return null;
    return new Promise<DiagramFrameReply | null>((resolve) => {
      sequence += 1;
      const answerTimer = view.setTimeout(
        () => frame.discard(),
        diagramFrameTimeout,
      );
      frame.asked.add(body.mermaid);
      waiting = {
        request: sequence,
        frame,
        settle: (reply) => {
          view.clearTimeout(answerTimer);
          resolve(reply);
        },
      };
      frame.element.contentWindow?.postMessage(
        {
          request: sequence,
          blockID,
          body: {
            mermaid: body.mermaid,
            positions: body.positions,
            reveals: body.reveals,
            dimmed_boxes: body.dimmed_boxes,
          },
        },
        // The frame's origin is opaque, so no other target can name it.
        "*",
      );
    });
  };

  let queue: Promise<unknown> = Promise.resolve();
  return {
    draw(blockID, body) {
      const drawn = queue.then(async () => {
        if (navigatedTexts.has(body.mermaid)) return refused;
        const kept = drawings.get(blockID, body);
        if (kept) return kept;
        const reply = await ask(blockID, body);
        if (reply === null) return refused;
        // Drawings, faults and the admission's refusal follow from the text.
        const drawing = admit(document, reply);
        if (!navigatedTexts.has(body.mermaid))
          drawings.set(blockID, body, drawing);
        return drawing;
      });
      queue = drawn.catch(() => undefined);
      return drawn;
    },
    refused: (text) => navigatedTexts.has(text),
    onRefusal(listener) {
      refusalListeners.add(listener);
      return () => {
        refusalListeners.delete(listener);
      };
    },
    close() {
      closed = true;
      drawings.clear();
      current?.discard();
    },
  };
}
