// Drawing one slide at one step into a shadow root. The same function serves
// the builder and the renderer: the host gives it a shadow root, the
// diagrams it drew (diagram.ts) and the PNG bytes of each image, and
// declares the deck fonts on its page (fonts.ts). Everything visible on the
// slide is drawn here; speaker notes never are.

import { tokenKinds } from "./code-readers.ts";
import {
  codeFill,
  codeInk,
  ink,
  paper,
  slideText,
  tableLine,
  tint,
} from "./colors.ts";
import { type DiagramDrawing, revealIndex } from "./diagram.ts";
import type {
  Block,
  DiagramBlock,
  ImageBlock,
  Mark,
  Slide,
} from "./document.ts";
import { drawnText } from "./drawn-text.ts";
import { deckFontFamily, deckMonoFamily } from "./fonts.ts";
import { pngSize } from "./png.ts";
import { drawBadge, drawText } from "./text.ts";

export const slideWidth = 1280;
export const slideHeight = 720;

export interface SlideAssets {
  // Drawings by block_id; a diagram block without one is left empty.
  readonly diagrams: ReadonlyMap<string, DiagramDrawing>;
  // PNG bytes by block_id: the export's image after crop and covers.
  readonly images: ReadonlyMap<string, Uint8Array>;
  // A live edit can keep an already covered picture while its PNG is pending.
  readonly pendingImages?: ReadonlyMap<string, HTMLCanvasElement>;
}

export interface DrawnSlide {
  // Settles when every image has decoded.
  readonly ready: Promise<void>;
  // Releases the image bytes handed to the page.
  dispose(): void;
}

export const slideStyle = `
:host { all: initial; display: block; width: ${slideWidth}px; height: ${slideHeight}px; }
* { box-sizing: border-box; margin: 0; padding: 0; }
.slide { position: relative; width: ${slideWidth}px; height: ${slideHeight}px; overflow: hidden;
  background: ${paper}; color: ${slideText}; font-family: "${deckFontFamily}"; font-size: 20px; line-height: 1.35;
  padding: 26px 40px 20px; display: flex; flex-direction: column; gap: 12px; font-kerning: normal; }
.title { flex: none; font-size: 32px; font-weight: 700; line-height: 1.15; color: #14141c; white-space: pre-wrap; overflow-wrap: anywhere; }
.body { flex: 1 1 0; min-height: 0; display: flex; flex-direction: column; gap: 12px; }
.row { flex: 0 0 auto; min-height: 0; display: grid; grid-template-columns: repeat(12, minmax(0, 1fr)); column-gap: 28px; }
.column { min-width: 0; min-height: 0; display: flex; flex-direction: column; gap: 12px; }
.block { position: relative; flex: 0 0 auto; min-height: 0; overflow: visible; }
.hidden { visibility: hidden; }
/* REQ-RC-107: a dimmed block, marks included, is drawn at 40% opacity. */
.dimmed { opacity: 0.4; }
.text { overflow-wrap: anywhere; }
.text.small { font-size: var(--small-text-size, 17px); }
.text.large { font-size: 26px; }
.text p { white-space: pre-wrap; }
.text > * + * { margin-top: 0.5em; }
.text strong { font-weight: 700; }
.text em { font-style: italic; }
.text code, .text pre { font-family: "${deckMonoFamily}"; background: ${codeFill}; border-radius: 3px; }
.text code { font-size: 0.9em; padding: 0 0.2em; }
.text pre { font-size: 0.8em; padding: 0.5em; white-space: pre-wrap; }
${tokenKinds.map((kind) => `.text pre .t-${kind} { color: ${codeInk[kind]}; }`).join("\n")}
.list .item { position: relative; padding-left: 1.75em; white-space: pre-wrap; }
.list .item + .item { margin-top: 0.3em; }
.column.compact .list .item + .item { margin-top: 0.15em; }
.list .item > .lead { position: absolute; left: 0; top: 0.1em; }
.list .marker { top: 0; }
.list.ordered .item { padding-left: 2.2em; }
.badge { display: inline-flex; align-items: center; justify-content: center; min-width: 1.35em; height: 1.35em;
  border-radius: 0.7em; padding: 0 0.2em; font-size: 0.85em; font-weight: 700; line-height: 1; color: #ffffff;
  vertical-align: 0.05em; white-space: pre; }
.badge.tag { border-radius: 0.25em; padding: 0 0.5em; }
.badge.c-red { background: ${ink.red}; } .badge.c-blue { background: ${ink.blue}; }
.badge.c-navy { background: ${ink.navy}; } .badge.c-grey { background: ${ink.grey}; }
.badge.c-dashed { background: #ffffff; color: #374151; border: 2px dashed ${ink.dashed}; }
.swatch { display: inline-flex; align-items: center; gap: 0.35em; margin-right: 1.1em; color: #3f3f46; }
.swatch .sample { display: inline-block; width: 1.5em; height: 0.95em; border: 2px solid; }
.swatch.c-red .sample { background: ${tint.red}; border-color: ${ink.red}; }
.swatch.c-blue .sample { background: ${tint.blue}; border-color: ${ink.blue}; }
.swatch.c-navy .sample { background: ${tint.navy}; border-color: ${ink.navy}; }
.swatch.c-grey .sample { background: ${tint.grey}; border-color: ${ink.grey}; }
.swatch.c-dashed .sample { background: ${tint.dashed}; border: 2px dashed ${ink.dashed}; }
.strip { display: grid; grid-auto-flow: column; grid-auto-columns: minmax(0, 1fr); }
.seg { border-top: 4px solid #d4d4d8; padding-top: 5px; font-size: 14px; color: #52525b; white-space: pre-wrap; }
.seg.c-red { border-color: ${ink.red}; color: #7f1d1d; font-weight: 700; }
.seg.c-blue { border-color: ${ink.blue}; color: #0b2545; font-weight: 700; }
.seg.c-navy { border-color: ${ink.navy}; color: ${ink.navy}; font-weight: 700; }
.seg.c-dashed { border-top-style: dashed; border-color: ${ink.dashed}; }
.table { display: block; width: 100%; border: solid ${tableLine}; border-width: 1px 0 0 1px; }
.table tbody { display: block; }
.table tr { display: grid; grid-template-columns: var(--columns); }
.table td, .table th { display: grid; grid-template-columns: minmax(0, 1fr); min-width: 0; overflow: clip; padding: 0;
  border: solid ${tableLine}; border-width: 0 1px 1px 0; font-weight: 400; text-align: left; white-space: pre-wrap; }
/* The text of a cell takes all of the cell, so that a press anywhere in it is
   on the text when it is edited. In a narrow column its padding leaves room. */
.table td > div, .table th > div { padding: 0.2em min(0.45em, 10%); }
.table.header tr:first-child > * { background: ${tint.grey}; font-weight: 700; }
.diagram .frame { position: absolute; inset: 0; }
.diagram svg.drawing { position: absolute; inset: 0; display: block; width: 100%; height: 100%; }
.image { display: flex; flex-direction: column; gap: 3px; }
.image .visual { flex: 1 1 0; min-height: 0; display: flex; gap: 10px; }
.image.auto .visual { flex: 0 0 auto; }
.image .visual > .badge { flex: none; font-size: 18px; }
.image .frame { position: relative; flex: 1 1 0; min-width: 0; }
.image img, .image canvas { position: absolute; left: 0; top: 0; display: block; }
.image .caption { flex: none; font-size: 14px; color: #52525b; white-space: pre-wrap; overflow-wrap: anywhere; }
.marks { position: absolute; left: 0; top: 0; overflow: visible; pointer-events: none; }
.label { position: absolute; background: #ffffff; border: 2px solid; padding: 4px 8px; font-size: 17px; line-height: 1.3;
  white-space: pre-wrap; overflow-wrap: anywhere; overflow: hidden; }
.label.c-dashed { border-style: dashed; }
`;

const svgNamespace = "http://www.w3.org/2000/svg";

interface Visual {
  // The visual's own coordinate system: the diagram's view box, or the
  // image's pixel grid shifted by the crop's origin.
  readonly x: number;
  readonly y: number;
  readonly width: number;
  readonly height: number;
}

interface Placement {
  readonly frame: HTMLElement;
  readonly visual: Visual;
  readonly marks: readonly Mark[];
  // Where the visual is drawn in the frame, once laid out.
  place(): { left: number; top: number; scale: number };
}

// Small text often supplies a key beside a diagram. In a single row its
// budget is the slide body. Fit the whole column together, including hidden
// steps, so that reveals never move text. Use layout pixels (independent of
// the viewer's zoom) and stop at 10 px, even for unbounded authored prose.
function fitSmallText(column: HTMLElement, available: number) {
  if (available <= 0 || column.scrollHeight <= available) return;
  // A grid sibling can stretch a short column, so measure the content
  // again after constraining it. Tighten list spacing before reducing type.
  column.style.maxHeight = `${available}px`;
  if (column.scrollHeight <= available) return;
  column.classList.add("compact");
  for (let size = 16; size >= 10 && column.scrollHeight > available; size--)
    column.style.setProperty("--small-text-size", `${size}px`);
}

export function drawSlide(
  root: ShadowRoot,
  slide: Slide,
  step: number,
  assets: SlideAssets,
): DrawnSlide {
  const document = root.ownerDocument;
  const urls: string[] = [];
  const images: HTMLImageElement[] = [];
  const placements: Placement[] = [];
  const smallColumns: HTMLElement[] = [];
  const fit: ((room: number) => void)[] = [];
  const fill: (() => void)[] = [];
  root.replaceChildren();
  const style = document.createElement("style");
  style.textContent = slideStyle;
  root.appendChild(style);
  const page = document.createElement("div");
  page.className = "slide";
  if (slide.title) {
    const title = document.createElement("div");
    title.className = "title";
    title.textContent = drawnText(slide.title);
    page.appendChild(title);
  }
  const body = document.createElement("div");
  body.className = "body";
  for (const row of slide.rows) {
    const rowElement = document.createElement("div");
    rowElement.className = "row";
    if (row.height !== null) rowElement.style.flex = `${row.height} 1 0px`;
    let start = 1;
    for (const column of row.columns) {
      const columnElement = document.createElement("div");
      columnElement.className = "column";
      columnElement.style.gridColumn = `${start} / span ${column.width}`;
      start += column.width;
      for (const block of column.blocks) {
        const element = document.createElement("div");
        element.className = `block ${block.kind}${block.height === null ? " auto" : ""}${block.step > step ? " hidden" : ""}${block.dimmed ? " dimmed" : ""}`;
        if (block.height !== null) element.style.flex = `${block.height} 1 0px`;
        drawBlock(document, element, block, step, assets, {
          urls,
          images,
          placements,
          fit,
          fill,
        });
        columnElement.appendChild(element);
      }
      if (
        slide.rows.length === 1 &&
        column.blocks.length > 0 &&
        column.blocks.every(
          (block) =>
            block.kind === "text" &&
            block.height === null &&
            block.text.size === "small",
        )
      )
        smallColumns.push(columnElement);
      rowElement.appendChild(columnElement);
    }
    body.appendChild(rowElement);
  }
  page.appendChild(body);
  root.appendChild(page);
  // Sizes that depend on layout: blocks that fit their content first, then
  // the visuals inside shared space, then the marks on them.
  for (const size of fit) size(body.clientHeight);
  for (const column of smallColumns) fitSmallText(column, body.clientHeight);
  for (const size of fill) size();
  for (const placement of placements) drawMarks(document, placement, step);
  return {
    ready: Promise.all(images.map((image) => image.decode())).then(
      () => undefined,
    ),
    dispose() {
      for (const url of urls) URL.revokeObjectURL(url);
    },
  };
}

interface Collect {
  urls: string[];
  images: HTMLImageElement[];
  placements: Placement[];
  // Blocks that fit their content: sized from their width and, for a diagram,
  // the height of the slide's body.
  fit: ((room: number) => void)[];
  // Visuals in a share of the free height, once every fitted block is sized.
  fill: (() => void)[];
}

function drawBlock(
  document: Document,
  element: HTMLElement,
  block: Block,
  step: number,
  assets: SlideAssets,
  collect: Collect,
) {
  if (block.kind === "text") {
    if (block.text.size !== "normal") element.classList.add(block.text.size);
    drawText(document, element, block.text.content);
  } else if (block.kind === "diagram") {
    drawDiagramBlock(document, element, block, step, assets, collect);
  } else {
    drawImageBlock(document, element, block, assets, collect);
  }
}

function drawDiagramBlock(
  document: Document,
  element: HTMLElement,
  block: DiagramBlock,
  step: number,
  assets: SlideAssets,
  collect: Collect,
) {
  const frame = document.createElement("div");
  frame.className = "frame";
  element.appendChild(frame);
  const drawing = assets.diagrams.get(block.block_id);
  const text = drawing?.svgs[revealIndex(drawing, step)];
  if (!text) return;
  const parsed = new DOMParser().parseFromString(text, "image/svg+xml");
  const source = parsed.documentElement;
  if (!(source instanceof SVGSVGElement)) return;
  const svg = document.importNode(source, true);
  const box = svg.viewBox.baseVal;
  const visual = { x: box.x, y: box.y, width: box.width, height: box.height };
  if (!(visual.width > 0 && visual.height > 0)) return;
  svg.removeAttribute("width");
  svg.removeAttribute("height");
  svg.setAttribute("preserveAspectRatio", "xMidYMid meet");
  svg.setAttribute("class", "drawing");
  frame.appendChild(svg);
  if (block.height === null)
    collect.fit.push((room) => {
      // Fit its content: the drawing's own size, narrowed to the column. One
      // that would still be higher than the slide's body is drawn smaller,
      // whole, where it would be cut at the slide's foot.
      const width = Math.min(element.clientWidth, visual.width);
      const height = (width * visual.height) / visual.width;
      element.style.height = `${Math.min(height, room)}px`;
    });
  collect.placements.push({
    frame,
    visual,
    marks: block.diagram.marks,
    place() {
      const scale = Math.min(
        frame.clientWidth / visual.width,
        frame.clientHeight / visual.height,
      );
      return {
        scale,
        left: (frame.clientWidth - visual.width * scale) / 2,
        top: (frame.clientHeight - visual.height * scale) / 2,
      };
    },
  });
}

function drawImageBlock(
  document: Document,
  element: HTMLElement,
  block: ImageBlock,
  assets: SlideAssets,
  collect: Collect,
) {
  const visualElement = document.createElement("div");
  visualElement.className = "visual";
  if (block.image.badge)
    visualElement.appendChild(
      drawBadge(document, block.image.badge.label, block.image.badge.color),
    );
  const frame = document.createElement("div");
  frame.className = "frame";
  visualElement.appendChild(frame);
  element.appendChild(visualElement);
  if (block.image.caption) {
    const caption = document.createElement("div");
    caption.className = "caption";
    caption.textContent = drawnText(block.image.caption);
    element.appendChild(caption);
  }
  const pending = assets.pendingImages?.get(block.block_id);
  const bytes = assets.images.get(block.block_id);
  const size = pending ?? (bytes ? pngSize(bytes) : null);
  if (!size) return;
  let image: HTMLImageElement | HTMLCanvasElement;
  if (pending) image = pending;
  else if (bytes) {
    const url = URL.createObjectURL(
      new Blob([bytes as Uint8Array<ArrayBuffer>], { type: "image/png" }),
    );
    collect.urls.push(url);
    image = document.createElement("img");
    image.alt = block.image.alt;
    image.src = url;
    collect.images.push(image);
  } else return;
  frame.appendChild(image);
  // The image holds the crop of the original; marks are in the original's
  // pixels, so the visual's grid starts at the crop's origin (REQ-RC-124
  // keeps the part of the crop inside the image).
  const crop = block.image.crop;
  const visual = {
    x: crop ? Math.max(crop.x, 0) : 0,
    y: crop ? Math.max(crop.y, 0) : 0,
    width: size.width,
    height: size.height,
  };
  let scale = 1;
  // The frame takes the picture's proportions, so the caption sits right
  // under it (tracker §3.3).
  (block.height === null ? collect.fit : collect.fill).push(() => {
    const available = frame.clientWidth;
    scale =
      block.height === null
        ? Math.min(1, available / size.width)
        : Math.min(
            available / size.width,
            visualElement.clientHeight / size.height,
          );
    if (!(scale > 0)) scale = 0;
    image.style.width = `${size.width * scale}px`;
    image.style.height = `${size.height * scale}px`;
    visualElement.style.flex = `0 0 ${size.height * scale}px`;
  });
  collect.placements.push({
    frame,
    visual,
    marks: block.image.marks,
    place: () => ({ left: 0, top: 0, scale }),
  });
}

function drawMarks(document: Document, placement: Placement, step: number) {
  if (placement.marks.length === 0) return;
  const { left, top, scale } = placement.place();
  if (!(scale > 0)) return;
  const at = (x: number, y: number) => ({
    x: left + (x - placement.visual.x) * scale,
    y: top + (y - placement.visual.y) * scale,
  });
  const layer = document.createElementNS(svgNamespace, "svg");
  layer.setAttribute("class", "marks");
  layer.setAttribute("width", String(placement.frame.clientWidth));
  layer.setAttribute("height", String(placement.frame.clientHeight));
  placement.frame.appendChild(layer);
  for (const mark of placement.marks) {
    const hidden = mark.step > step;
    const color = ink[mark.color];
    if (mark.kind === "label") {
      const label = document.createElement("div");
      label.className = `label c-${mark.color}${hidden ? " hidden" : ""}`;
      label.style.borderColor = color;
      const corner = at(mark.x, mark.y);
      label.style.left = `${corner.x}px`;
      label.style.top = `${corner.y}px`;
      label.style.width = `${mark.w * scale}px`;
      if (mark.h > 0) label.style.height = `${mark.h * scale}px`;
      label.textContent = drawnText(mark.text);
      placement.frame.appendChild(label);
      continue;
    }
    const group = document.createElementNS(svgNamespace, "g");
    if (hidden) group.setAttribute("visibility", "hidden");
    group.setAttribute("stroke", color);
    group.setAttribute("stroke-width", "3");
    group.setAttribute("fill", "none");
    if (mark.color === "dashed") group.setAttribute("stroke-dasharray", "8 6");
    if (mark.kind === "box") {
      const corner = at(mark.x, mark.y);
      const rect = document.createElementNS(svgNamespace, "rect");
      rect.setAttribute("x", String(corner.x));
      rect.setAttribute("y", String(corner.y));
      rect.setAttribute("width", String(mark.w * scale));
      rect.setAttribute("height", String(mark.h * scale));
      group.appendChild(rect);
    } else {
      const start = at(mark.x, mark.y);
      const end = at(mark.x + mark.w, mark.y + mark.h);
      const line = document.createElementNS(svgNamespace, "line");
      line.setAttribute("x1", String(start.x));
      line.setAttribute("y1", String(start.y));
      line.setAttribute("x2", String(end.x));
      line.setAttribute("y2", String(end.y));
      group.appendChild(line);
      // A fixed-size head in slide pixels.
      const angle = Math.atan2(end.y - start.y, end.x - start.x);
      const head = (turn: number) =>
        `${end.x - 14 * Math.cos(angle + turn)},${end.y - 14 * Math.sin(angle + turn)}`;
      const arrowhead = document.createElementNS(svgNamespace, "polygon");
      arrowhead.setAttribute(
        "points",
        `${end.x},${end.y} ${head(0.45)} ${head(-0.45)}`,
      );
      arrowhead.setAttribute("fill", color);
      arrowhead.setAttribute("stroke-dasharray", "none");
      group.appendChild(arrowhead);
    }
    layer.appendChild(group);
  }
}
