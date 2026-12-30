// The builder's live slide view without React (Report Composition REQ-RC-141;
// design §13.2). It draws one slide at one step into a shadow root with the
// slide kit's drawSlide, so the builder shows what the export prints. Diagrams
// come from the diagram frame and images from Evidence's preview; the view
// keeps the last good drawing of a diagram whose text does not parse, redraws
// a diagram shortly after its text stops changing, and reports to its caller
// why a diagram or image is not shown and which diagrams have small text.
//
// Each view asks Evidence on a new paint. Until it answers, a crop or
// cover edit can show only the overlapping pixels of the last covered paint.

import {
  type Block,
  type DiagramBlock,
  type DiagramDrawing,
  type DiagramFault,
  type DrawnSlide,
  deckBlocks,
  drawSlide,
  type FlowchartPlaces,
  type ImageBlock,
  type ImageBody,
  pngSize,
  type Slide,
} from "@cartulary/slide-kit";

import type { DiagramFrameDrawing } from "./diagramFrame";
import { slideImageKey } from "./slideImageStore";
import type { SlideImage, WithheldImageReason } from "./slideImages";
import type { SlideViewContext } from "./slideViewContext";

// REQ-RC-114: text below this size on the 1280 px slide is small.
export const smallTextLimit = 10;
// How long a diagram's text must stay unchanged before it is drawn again;
// with Mermaid's drawing time this keeps the drawing within 500 ms of a
// pause in typing (design §13.2).
export const diagramPause = 250;
// How long a thumbnail waits for its slide to stop changing before it draws
// the change (SlideView), so typing on the canvas does not redraw the rail.
export const thumbnailPause = 300;

// "present" reads and draws as the canvas does, but a slide as presented
// carries no notice (REQ-RC-142).
export type SlideViewMode = "canvas" | "thumbnail" | "present";

export interface SlideViewOptions {
  // "canvas" when omitted.
  readonly mode?: SlideViewMode;
}

export interface DiagramViewFault extends DiagramFault {
  // The line Mermaid stopped at, for text that does not parse, or the line
  // of a refused statement; null when the fault names none.
  readonly line: number | null;
}

export interface DiagramViewState {
  // A drawing is on the slide; while `fault` is set it is the last good one.
  readonly drawn: boolean;
  // Newer text is waiting to be drawn.
  readonly pending: boolean;
  // Why the latest text is not drawn (REQ-RC-111).
  readonly fault: DiagramViewFault | null;
  // Which content the drawing on the slide was made from, as
  // `diagramDrawKey` names it, and for a flowchart where its boxes, groups
  // and arrows were drawn (Core 04 REQ-04-046e) and the first line the
  // drawing editor does not read as Mermaid did (null when none).
  readonly drawnKey: string | null;
  readonly places: FlowchartPlaces | null;
  readonly misreadLine: number | null;
}

export type ImageViewState =
  | { readonly state: "loading" }
  | { readonly state: "shown" }
  | {
      readonly state: "withheld";
      readonly reason: Exclude<WithheldImageReason, "file_changed">;
    }
  | {
      readonly state: "withheld";
      readonly reason: "file_changed";
      /** The file Evidence holds now, which `Use the new file` takes. */
      readonly fileSha256: string;
    };

export interface SlideViewReport {
  readonly fonts: "loading" | "ready" | "failed";
  // By block_id, for the blocks of the slide on show.
  readonly diagrams: ReadonlyMap<string, DiagramViewState>;
  readonly images: ReadonlyMap<string, ImageViewState>;
  // Diagram blocks whose smallest text is below smallTextLimit, with that
  // size in pixels of the 1280 px slide. It never blocks anything.
  readonly smallText: ReadonlyMap<string, number>;
}

export interface SlideViewController {
  /** Shows the slide at a step. `covered` is the text block whose drawing an
   * editor covers: it keeps its room and is not visible. */
  show(slide: Slide, step: number, covered?: string | null): void;
  dispose(): void;
}

export const withheldImageMessages: Readonly<
  Record<WithheldImageReason, string>
> = {
  not_found: "The evidence record is not in this incident.",
  handle_not_found_or_revoked: "Evidence no longer allows this preview.",
  no_visible_blob: "The evidence has no file.",
  blob_pending: "The evidence file's upload is not complete.",
  blob_failed: "The evidence file's upload failed.",
  blob_missing: "The evidence file is unavailable.",
  evidence_quarantined: "The evidence is quarantined.",
  evidence_inconsistent: "The evidence's file information is inconsistent.",
  unsupported_preview: "Evidence does not preview this file as an image.",
  preview_payload_too_large: "The file is too large to preview.",
  unsupported_type: "The file is not a PNG, JPEG or GIF image.",
  too_large: "The image has too many pixels to export.",
  crop_outside_image: "The crop keeps none of the image.",
  file_changed:
    "The evidence file was replaced after this image's crop, covers and marks were set.",
  file_unverified: "Evidence does not give this file's SHA-256.",
  temporary: "The image is temporarily unavailable.",
  unavailable: "The image could not be loaded.",
};

interface DiagramEntry {
  block: DiagramBlock;
  latest: string;
  settled: string | null;
  drawing: DiagramDrawing | null;
  // The Mermaid text and the content key the drawing was made from.
  drawnText: string | null;
  drawnKey: string | null;
  fault: DiagramViewFault | null;
  timer: ReturnType<typeof setTimeout> | null;
}

interface ImageEntry {
  generation: number;
  readonly key: string;
  readonly body: ImageBody;
  // Lets go of the store's reads for this entry.
  readonly controller: AbortController;
  image: SlideImage | null;
  // Keep the last covered picture until the store replaces or drops it.
  previous: { readonly key: string; readonly png: Uint8Array } | null;
}

/** A pending edit must never borrow pixels from another file. */
const sameFile = (left: ImageBody, right: ImageBody) =>
  left.evidence_record_id === right.evidence_record_id &&
  left.file_sha256 === right.file_sha256;

/** Names the content a diagram's drawing is made from. */
export const diagramDrawKey = (diagram: DiagramBlock["diagram"]) =>
  JSON.stringify([
    diagram.mermaid,
    diagram.positions,
    diagram.reveals,
    diagram.dimmed_boxes,
  ]);
const diagramKey = (block: DiagramBlock) => diagramDrawKey(block.diagram);

// The smallest drawn text of a diagram, in pixels of the 1280 px slide: each
// text's font size through its transform to the drawing's box on the slide,
// which takes in the scaling of its view box. The view's own scaling of the
// whole slide is a CSS transform outside the drawing and does not count.
function smallestText(svg: SVGSVGElement): number | null {
  const window = svg.ownerDocument.defaultView;
  if (!window) return null;
  let smallest: number | null = null;
  for (const text of svg.querySelectorAll<SVGGraphicsElement>("text, tspan")) {
    const matrix = text.textContent?.trim() ? text.getCTM() : null;
    if (!matrix) continue;
    const size =
      Number.parseFloat(window.getComputedStyle(text).fontSize) *
      Math.sqrt(Math.abs(matrix.a * matrix.d - matrix.b * matrix.c));
    if (Number.isFinite(size) && (smallest === null || size < smallest))
      smallest = size;
  }
  return smallest;
}

// Design §13.2: a withheld image is a placeholder of the block's size that
// shows Evidence's reason, in the workbook's state colours. A block that fits
// its content has no size of its own without a picture, so the placeholder
// gives it one. A slide as presented gives no reason (REQ-RC-142): its
// placeholder is an empty space of the same size.
function drawWithheld(
  frame: Element,
  block: ImageBlock,
  reason: WithheldImageReason,
  presenting: boolean,
) {
  const placeholder = frame.ownerDocument.createElement("div");
  placeholder.className = "withheld";
  Object.assign(
    placeholder.style,
    block.height === null
      ? { height: "96px" }
      : { position: "absolute", inset: "0" },
    {
      boxSizing: "border-box",
      display: "flex",
      alignItems: "center",
      justifyContent: "center",
      padding: "8px",
      overflow: "hidden",
      border: "2px dashed var(--ct-colors-semantic-caution)",
      background: "var(--ct-colors-canvas)",
      color: "var(--ct-colors-ink-muted)",
      fontSize: "16px",
      textAlign: "center",
    },
  );
  if (presenting) {
    Object.assign(placeholder.style, {
      border: "none",
      background: "transparent",
    });
    placeholder.setAttribute("aria-hidden", "true");
  } else
    placeholder.textContent = `Image withheld. ${withheldImageMessages[reason]}`;
  frame.appendChild(placeholder);
}

// Whether a picture the slide drew can be copied now: a decoded image, or the
// canvas of an earlier pending copy.
function copyable(picture: HTMLImageElement | HTMLCanvasElement): boolean {
  if (picture instanceof HTMLCanvasElement) return picture.width > 0;
  return picture.complete && picture.naturalWidth > 0;
}

// Never expose additional pixels while a fresh decision is pending. Copy
// just the overlap of the previous, already covered picture, apply all new
// covers before returning it and let the kit lay out the new crop and marks.
function pendingPicture(
  document: Document,
  source: HTMLImageElement | HTMLCanvasElement | null,
  image: ImageBody,
  size: { width: number; height: number } | null,
): HTMLCanvasElement | null {
  if (!source || !size) return null;
  const crop = image.crop;
  const x = Math.max(0, crop?.x ?? 0),
    y = Math.max(0, crop?.y ?? 0);
  const width = (crop ? Math.min(crop.x + crop.w, size.width) : size.width) - x;
  const height =
    (crop ? Math.min(crop.y + crop.h, size.height) : size.height) - y;
  if (width < 1 || height < 1) return null;
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const context = canvas.getContext("2d");
  if (!context) return null;
  canvas.className = "pending-covers";
  canvas.setAttribute("role", "img");
  canvas.setAttribute("aria-label", image.alt);
  context.drawImage(
    source,
    Number(source.dataset.cropX ?? 0) - x,
    Number(source.dataset.cropY ?? 0) - y,
  );
  context.fillStyle = "#000000";
  for (const cover of image.covers)
    context.fillRect(cover.x - x, cover.y - y, cover.w, cover.h);
  return canvas;
}

export function createSlideViewController(
  context: SlideViewContext,
  root: ShadowRoot,
  onReport: (report: SlideViewReport) => void,
  options: SlideViewOptions = {},
): SlideViewController {
  const mode = options.mode ?? "canvas";

  const diagrams = new Map<string, DiagramEntry>();
  const images = new Map<string, ImageEntry>();
  let current: {
    slide: Slide;
    step: number;
    covered: string | null;
  } | null = null;
  let drawn: DrawnSlide | null = null;
  // The picture each image block drew last, and the last of its pictures
  // that could be copied, which a pending cover copies. They differ while
  // the drawn one decodes: every draw makes a new img, and an img can be
  // copied only once it has decoded. A change made in that time copies the
  // picture before it, so the slide never loses a picture it was showing.
  // The copy source lasts only while every draw shows a picture for the
  // block: nothing drawn before a withheld or unread image is copied later.
  const drawnPictures = new Map<string, HTMLImageElement | HTMLCanvasElement>();
  const copySources = new Map<string, HTMLImageElement | HTMLCanvasElement>();
  let fonts: SlideViewReport["fonts"] = "loading";
  let disposed = false;

  // A frame that navigated refuses every text it was asked to draw
  // (diagramFrame.ts): a drawing of one is withdrawn, and a diagram whose
  // latest text is one shows as not drawn.
  const stopRefusals = context.frame.onRefusal(() => {
    let changed = false;
    for (const entry of diagrams.values()) {
      if (entry.drawnText !== null && context.frame.refused(entry.drawnText)) {
        entry.drawing = null;
        entry.drawnText = null;
        entry.drawnKey = null;
        changed = true;
      }
      if (
        entry.settled === entry.latest &&
        entry.fault?.reason !== "diagram_conversion_refused" &&
        context.frame.refused(entry.block.diagram.mermaid)
      ) {
        entry.fault = {
          reason: "diagram_conversion_refused",
          construct: null,
          line: null,
        };
        entry.drawing = null;
        entry.drawnText = null;
        entry.drawnKey = null;
        changed = true;
      }
    }
    if (changed) redraw();
  });

  // Another view read an image this one shows and the result changed, or the
  // store dropped it because its record is now withheld: a dropped image
  // leaves the slide until it is read again.
  const stopInvalidations = context.images.onInvalidate(
    (affected, reason, refusal, replacement) => {
      let changed = false;
      for (const [id, entry] of images) {
        const { evidence_record_id: record, file_sha256: digest } = entry.body;
        if (
          reason === "withheld" &&
          (entry.image?.kind === "withheld" ||
            (entry.image === null && !entry.previous && !replacement))
        ) {
          // Already hidden. Refresh an offer directly from the decision,
          // without a denial loop. A restored original needs a fresh paint.
          if (!affected(record, "") || !refusal) continue;
          if (
            entry.image?.kind === "withheld" &&
            entry.image.reason === refusal &&
            refusal !== "file_changed"
          )
            continue;
          if (replacement !== digest) {
            entry.generation++;
            if (refusal !== "file_changed")
              entry.image = { kind: "withheld", reason: refusal };
            else if (replacement)
              entry.image = {
                kind: "withheld",
                reason: refusal,
                fileSha256: replacement,
              };
            changed = true;
            continue;
          }
        } else if (!affected(record, digest)) continue;
        // The store can have published a read whose promise has yet to
        // reach us. Retire that delivery even if it repeated a cached image.
        entry.generation++;
        entry.previous = null;
        entry.image = null;
        changed = true;
        if (reason !== "close") readImage(id, entry);
      }
      if (changed) redraw();
    },
  );
  const stopImages = context.images.subscribe((key, image) => {
    if (!image) return;
    let changed = false;
    for (const entry of images.values()) {
      if (entry.key !== key || entry.image === image) continue;
      entry.image = image;
      entry.previous = null;
      changed = true;
    }
    if (changed) redraw();
  });

  const report = (smallText: ReadonlyMap<string, number>) =>
    onReport({
      fonts,
      diagrams: new Map(
        [...diagrams].map(([id, entry]) => [
          id,
          {
            drawn: entry.drawing !== null,
            pending: entry.settled !== entry.latest,
            fault: entry.fault,
            drawnKey: entry.drawnKey,
            places: entry.drawing?.places ?? null,
            misreadLine: entry.drawing?.misreadLine ?? null,
          },
        ]),
      ),
      images: new Map(
        [...images].map(([id, entry]): [string, ImageViewState] => [
          id,
          entry.image === null
            ? { state: "loading" }
            : entry.image.kind === "shown"
              ? { state: "shown" }
              : entry.image.reason === "file_changed"
                ? {
                    state: "withheld",
                    reason: "file_changed",
                    fileSha256: entry.image.fileSha256,
                  }
                : { state: "withheld", reason: entry.image.reason },
        ]),
      ),
      smallText,
    });

  // The root's host says whether the slide on show is finished: the fonts
  // are settled, no diagram waits for newer text, every image is answered,
  // and the drawn images have decoded. Captures and readers wait on it.
  const host = root.host as HTMLElement;
  const markDrawing = () => {
    host.dataset.slideState = "drawing";
  };
  const markWhenSettled = (shown: DrawnSlide) => {
    const settled =
      [...diagrams.values()].every((entry) => entry.settled === entry.latest) &&
      [...images.values()].every((entry) => entry.image !== null);
    if (!settled) return;
    shown.ready.then(
      () => {
        if (!disposed && drawn === shown) host.dataset.slideState = "drawn";
      },
      () => undefined,
    );
  };

  const redraw = () => {
    if (disposed) return;
    markDrawing();
    // Nothing is drawn while the deck fonts load, so text is never measured
    // with another font; if they fail, the slide is drawn and the failure
    // reported.
    if (!current || fonts === "loading") return report(new Map());
    const { slide, step, covered } = current;
    const pendingImages = new Map<string, HTMLCanvasElement>();
    for (const [id, entry] of images) {
      const last = drawnPictures.get(id);
      if (!last) copySources.delete(id);
      else if (copyable(last)) copySources.set(id, last);
      if (!entry.previous) continue;
      const source = copySources.get(id) ?? null;
      const size =
        context.images.size(entry.body) ??
        (!entry.body.crop ? pngSize(entry.previous.png) : null);
      const picture = pendingPicture(
        root.ownerDocument,
        source,
        entry.body,
        size,
      );
      if (picture) pendingImages.set(id, picture);
    }
    drawn?.dispose();
    drawn = drawSlide(root, slide, step, {
      diagrams: new Map(
        [...diagrams].flatMap(([id, entry]) =>
          entry.drawing ? [[id, entry.drawing] as const] : [],
        ),
      ),
      pendingImages,
      images: new Map(
        [...images].flatMap(([id, entry]) =>
          entry.image?.kind === "shown" ? [[id, entry.image.png] as const] : [],
        ),
      ),
    });
    // A slide replaced before its images decode releases them unread.
    drawn.ready.catch(() => undefined);
    markWhenSettled(drawn);
    // The kit draws one .block element per block, in deckBlocks order.
    const elements = root.querySelectorAll(".block");
    const blocks = deckBlocks(slide).flatMap((block: Block, index) => {
      const element = elements[index];
      return element ? [{ block, element }] : [];
    });
    drawnPictures.clear();
    for (const { block, element } of blocks) {
      if (block.block_id === covered && element instanceof HTMLElement)
        element.style.visibility = "hidden";
      const image = images.get(block.block_id)?.image;
      const frame = element.querySelector(".frame");
      if (block.kind === "image" && image?.kind === "withheld" && frame)
        drawWithheld(frame, block, image.reason, mode === "present");
      const picture = frame?.querySelector<
        HTMLImageElement | HTMLCanvasElement
      >(":scope > img, :scope > canvas.pending-covers");
      if (picture && block.kind === "image") {
        picture.dataset.cropX = String(Math.max(0, block.image.crop?.x ?? 0));
        picture.dataset.cropY = String(Math.max(0, block.image.crop?.y ?? 0));
        drawnPictures.set(block.block_id, picture);
      }
    }
    // Measured once the placeholders have taken their space.
    const smallText = new Map<string, number>();
    for (const { block, element } of blocks) {
      const svg = element.querySelector("svg.drawing");
      const smallest =
        block.kind === "diagram" && svg instanceof SVGSVGElement
          ? smallestText(svg)
          : null;
      if (smallest !== null && smallest < smallTextLimit)
        smallText.set(block.block_id, smallest);
    }
    report(smallText);
  };

  const drawDiagram = (id: string, entry: DiagramEntry) => {
    entry.timer = null;
    const key = entry.latest;
    const text = entry.block.diagram.mermaid;
    void context.frame
      .draw(id, entry.block.diagram)
      .then(({ result, line }: DiagramFrameDrawing) => {
        if (disposed || diagrams.get(id) !== entry) return;
        // The frame answers in order, so an older text never overrides a
        // newer one; a fault of an older text is not shown.
        if (result.ok) {
          entry.drawing = result;
          entry.drawnText = text;
          entry.drawnKey = key;
        }
        if (key === entry.latest) {
          entry.settled = key;
          entry.fault = result.ok ? null : { ...result.fault, line };
          // REQ-RC-141: the last good drawing stays only while the text
          // does not parse. Text Mermaid reads but a slide may not show is
          // not drawn, as an export would refuse it.
          if (!result.ok && result.fault.reason !== "diagram_unparsable") {
            entry.drawing = null;
            entry.drawnText = null;
            entry.drawnKey = null;
          }
        }
        redraw();
      });
  };

  const showDiagram = (block: DiagramBlock) => {
    const key = diagramKey(block);
    const entry = diagrams.get(block.block_id);
    if (!entry) {
      const created: DiagramEntry = {
        block,
        latest: key,
        settled: null,
        drawing: null,
        drawnText: null,
        drawnKey: null,
        fault: null,
        timer: null,
      };
      diagrams.set(block.block_id, created);
      return drawDiagram(block.block_id, created);
    }
    entry.block = block;
    if (entry.latest === key) return;
    entry.latest = key;
    if (entry.timer !== null) clearTimeout(entry.timer);
    entry.timer = setTimeout(
      () => drawDiagram(block.block_id, entry),
      diagramPause,
    );
  };

  const readImage = (id: string, entry: ImageEntry) => {
    const generation = entry.generation;
    void context.images
      .load(entry.body, { signal: entry.controller.signal })
      .then((image) => {
        if (
          disposed ||
          images.get(id) !== entry ||
          entry.generation !== generation ||
          entry.image === image
        )
          return;
        entry.image = image;
        entry.previous = null;
        redraw();
      });
  };

  const showImage = (block: ImageBlock) => {
    const key = slideImageKey(block.image);
    const entry = images.get(block.block_id);
    // An image Evidence or the network did not answer for is asked again.
    const retry =
      entry?.image?.kind === "withheld" && entry.image.reason === "unavailable";
    if (entry?.key === key && !retry) return;
    entry?.controller.abort();
    const created: ImageEntry = {
      generation: 0,
      key,
      body: block.image,
      controller: new AbortController(),
      image: null,
      previous:
        entry !== undefined && sameFile(entry.body, block.image)
          ? entry.image?.kind === "shown"
            ? { key: entry.key, png: entry.image.png }
            : entry.image === null
              ? entry.previous
              : null
          : null,
    };
    images.set(block.block_id, created);
    readImage(block.block_id, created);
  };

  void context.fonts.then(
    () => {
      fonts = "ready";
      redraw();
    },
    () => {
      fonts = "failed";
      redraw();
    },
  );

  return {
    show(slide, step, covered = null) {
      if (disposed) return;
      current = { slide, step, covered };
      const blocks = deckBlocks(slide);
      const ids = new Set(blocks.map((block) => block.block_id));
      // State is kept for the blocks of the slide on show.
      for (const [id, entry] of diagrams)
        if (!ids.has(id)) {
          if (entry.timer !== null) clearTimeout(entry.timer);
          diagrams.delete(id);
        }
      for (const [id, entry] of images)
        if (!ids.has(id)) {
          entry.controller.abort();
          images.delete(id);
        }
      for (const block of blocks) {
        if (block.kind === "diagram") showDiagram(block);
        else if (block.kind === "image") showImage(block);
      }
      redraw();
    },
    dispose() {
      disposed = true;
      stopRefusals();
      stopImages();
      stopInvalidations();
      for (const entry of diagrams.values())
        if (entry.timer !== null) clearTimeout(entry.timer);
      for (const entry of images.values()) entry.controller.abort();
      drawn?.dispose();
      root.replaceChildren();
    },
  };
}
