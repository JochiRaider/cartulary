// Messages between the builder page and its diagram frame (Core 04
// REQ-04-046e). The frame holds no font and can fetch none, so the page
// first sends it the deck font files it draws with. The page then asks the
// frame to draw one diagram under a request number; the frame answers with
// the slide kit's DiagramResult and, when the text does not parse, the line
// Mermaid stopped at. Each side rebuilds what it receives from known members
// only.

import {
  type DiagramBody,
  type DiagramConstruct,
  type DiagramReason,
  type DiagramResult,
  type DiagramType,
  type DrawnArrow,
  type DrawnBox,
  type DrawnPoint,
  type DrawnRect,
  deckFontFamily,
  deckFontFiles,
  deckLimits,
  diagramConstructs,
  diagramReasons,
  diagramSizeLimits,
  diagramTypes,
  type FlowchartPlaces,
  type Position,
  type Reveal,
  validDiagramRef,
  validLocalID,
} from "@cartulary/slide-kit";

// Where the web build serves the frame document (vite.config.ts) and the
// server sends its policy (internal/platform/httpapi).
export const diagramFrameURL = "/assets/report-builder/diagram-frame.html";

export interface DiagramFrameRequest {
  readonly request: number;
  readonly blockID: string;
  readonly body: DiagramBody;
}

export interface DiagramFrameReply {
  readonly request: number;
  readonly result: DiagramResult;
  // The line of the diagram text Mermaid stopped at, for text that does not
  // parse, or the line of the statement a text check refuses; null otherwise
  // or when none is known.
  readonly line: number | null;
}

// The frame's first message: its listener is in place.
export const diagramFrameReady = "cartulary.diagram_frame.ready";

// The frame draws every diagram with the deck's sans family.
export const diagramFrameFontFamilies: readonly string[] = [deckFontFamily];

// The page's first message to a frame that is ready: the bytes of each file
// the slide kit draws the frame's families from, by the file's path under
// the fonts directory.
export interface DiagramFrameFonts {
  readonly fonts: Readonly<Record<string, ArrayBuffer>>;
}

type Fields = Readonly<Record<string, unknown>>;
const fields = (value: unknown): Fields | null =>
  typeof value === "object" && value !== null && !Array.isArray(value)
    ? (value as Fields)
    : null;
const count = (value: unknown, minimum: number): value is number =>
  Number.isSafeInteger(value) && (value as number) >= minimum;
const strings = (value: unknown): value is string[] =>
  Array.isArray(value) && value.every((item) => typeof item === "string");

function readPosition(value: unknown): Position | null {
  const position = fields(value);
  return position &&
    typeof position.box === "string" &&
    Number.isSafeInteger(position.x) &&
    Number.isSafeInteger(position.y)
    ? { box: position.box, x: position.x as number, y: position.y as number }
    : null;
}

function readReveal(value: unknown): Reveal | null {
  const reveal = fields(value);
  return reveal &&
    count(reveal.step, 1) &&
    strings(reveal.boxes) &&
    strings(reveal.arrows)
    ? {
        step: reveal.step,
        boxes: [...reveal.boxes],
        arrows: [...reveal.arrows],
      }
    : null;
}

function readBody(value: unknown): DiagramBody | null {
  const body = fields(value);
  if (
    !body ||
    typeof body.mermaid !== "string" ||
    !Array.isArray(body.positions) ||
    !Array.isArray(body.reveals) ||
    !strings(body.dimmed_boxes)
  )
    return null;
  const positions = body.positions.map(readPosition);
  const reveals = body.reveals.map(readReveal);
  if (positions.includes(null) || reveals.includes(null)) return null;
  return {
    mermaid: body.mermaid,
    positions: positions as Position[],
    reveals: reveals as Reveal[],
    dimmed_boxes: [...body.dimmed_boxes],
    // Marks are drawn on the page; the frame never needs them.
    marks: [],
  };
}

// Written on the page, which reads each file through `file`.
export async function diagramFrameFonts(
  file: (path: string) => Promise<ArrayBuffer>,
): Promise<DiagramFrameFonts> {
  const files = await Promise.all(
    deckFontFiles(diagramFrameFontFamilies).map(
      async (path) => [path, await file(path)] as const,
    ),
  );
  return { fonts: Object.fromEntries(files) };
}

// Read in the frame, from its parent: every file the frame draws with, or
// nothing. Members the kit does not name are left behind.
export function readDiagramFrameFonts(
  data: unknown,
): ReadonlyMap<string, ArrayBuffer> | null {
  const sent = fields(fields(data)?.fonts);
  if (!sent) return null;
  const files = new Map<string, ArrayBuffer>();
  for (const path of deckFontFiles(diagramFrameFontFamilies)) {
    const bytes = sent[path];
    if (!(bytes instanceof ArrayBuffer)) return null;
    files.set(path, bytes);
  }
  return files;
}

// Read in the frame, from its parent.
export function readDiagramFrameRequest(
  data: unknown,
): DiagramFrameRequest | null {
  const message = fields(data);
  if (
    !message ||
    !count(message.request, 1) ||
    typeof message.blockID !== "string" ||
    !validLocalID(message.blockID)
  )
    return null;
  const body = readBody(message.body);
  return body
    ? { request: message.request, blockID: message.blockID, body }
    : null;
}

// A drawing's places are read as names and finite numbers only (Core 04
// REQ-04-046e), within the drawing size limits of Table 9-A.
const finite = (value: unknown): value is number =>
  typeof value === "number" && Number.isFinite(value);
const name = (value: unknown): value is string =>
  typeof value === "string" && validDiagramRef(value);

function readPoint(value: unknown): DrawnPoint | null {
  const point = fields(value);
  return point && finite(point.x) && finite(point.y)
    ? { x: point.x, y: point.y }
    : null;
}

function readRect(value: unknown): DrawnRect | null {
  const rect = fields(value);
  return rect &&
    finite(rect.x) &&
    finite(rect.y) &&
    finite(rect.width) &&
    finite(rect.height) &&
    rect.width >= 0 &&
    rect.height >= 0
    ? { x: rect.x, y: rect.y, width: rect.width, height: rect.height }
    : null;
}

function readBoxes(value: unknown, limit: number): DrawnBox[] | null {
  if (!Array.isArray(value) || value.length > limit) return null;
  const boxes: DrawnBox[] = [];
  for (const item of value) {
    const box = fields(item);
    const rect = readRect(box?.rect);
    if (!box || !name(box.id) || !rect) return null;
    boxes.push({ id: box.id, rect });
  }
  return boxes;
}

function readArrows(value: unknown): DrawnArrow[] | null {
  if (!Array.isArray(value) || value.length > diagramSizeLimits.flowchartArrows)
    return null;
  const arrows: DrawnArrow[] = [];
  for (const item of value) {
    const arrow = fields(item);
    const start = readPoint(arrow?.start);
    const middle = readPoint(arrow?.middle);
    const end = readPoint(arrow?.end);
    if (
      !arrow ||
      !count(arrow.index, 0) ||
      !(arrow.id === null || name(arrow.id)) ||
      !name(arrow.from) ||
      !name(arrow.to) ||
      !start ||
      !middle ||
      !end
    )
      return null;
    arrows.push({
      index: arrow.index,
      id: arrow.id,
      from: arrow.from,
      to: arrow.to,
      start,
      middle,
      end,
    });
  }
  return arrows;
}

function readPlaces(value: unknown): FlowchartPlaces | null {
  const places = fields(value);
  const view = readRect(places?.view);
  const boxes = readBoxes(places?.boxes, diagramSizeLimits.flowchartBoxes);
  const groups = readBoxes(places?.groups, diagramSizeLimits.flowchartBoxes);
  const arrows = readArrows(places?.arrows);
  return view && boxes && groups && arrows
    ? { view, boxes, groups, arrows }
    : null;
}

function readResult(value: unknown): DiagramResult | null {
  const result = fields(value);
  if (result?.ok === true) {
    const { type, svgs, revealSteps } = result;
    const places =
      type === "flowchart" && result.places !== null
        ? readPlaces(result.places)
        : null;
    // A misread line comes only with places, as a line of the text.
    const misread = result.misreadLine;
    if (
      (result.places !== null && places === null) ||
      !(misread === null || (places !== null && count(misread, 1))) ||
      !(diagramTypes as readonly unknown[]).includes(type) ||
      !strings(svgs) ||
      svgs.length < 1 ||
      svgs.length > deckLimits.step + 1 ||
      !Array.isArray(revealSteps) ||
      revealSteps.length !== svgs.length - 1 ||
      !revealSteps.every((step) => count(step, 1))
    )
      return null;
    return {
      ok: true,
      type: type as DiagramType,
      svgs: [...svgs],
      revealSteps: [...(revealSteps as number[])],
      places,
      misreadLine: misread as number | null,
    };
  }
  const fault = fields(result?.fault);
  if (
    result?.ok !== false ||
    !fault ||
    !diagramReasons.includes(fault.reason as DiagramReason) ||
    !(
      fault.construct === null ||
      diagramConstructs.includes(fault.construct as DiagramConstruct)
    )
  )
    return null;
  return {
    ok: false,
    fault: {
      reason: fault.reason as DiagramReason,
      construct: fault.construct as DiagramConstruct | null,
    },
  };
}

// Read on the page, from the frame.
export function readDiagramFrameReply(data: unknown): DiagramFrameReply | null {
  const message = fields(data);
  if (
    !message ||
    !count(message.request, 1) ||
    !(message.line === null || count(message.line, 1))
  )
    return null;
  const result = readResult(message.result);
  return result
    ? { request: message.request, result, line: message.line }
    : null;
}
