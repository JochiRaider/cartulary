// What an analyst sees of a drawing's lines, boxes and names (Report
// Composition REQ-RC-115a), read from the drawing itself. A test passes this
// function to the browser, so it uses nothing outside itself.
export interface DrawnParts {
  readonly boxes: string;
  readonly lines: string;
  // The names of groups and the labels of arrows, where the drawing still
  // says which of its texts they are.
  readonly names?: string;
  readonly labels?: string;
  // The filled areas of groups, which cover what is drawn before them.
  readonly areas?: string;
}

// The parts of Mermaid's own drawing, whose elements say what they are.
export const mermaidParts: DrawnParts = {
  boxes: "g.node",
  lines: ".edgePaths path",
  names: ".cluster-label",
  labels: ".edgeLabel .label",
  areas: ".cluster rect",
};

export function drawnFaults(
  root: SVGElement | HTMLElement,
  parts: DrawnParts,
): { boxes: number; lines: number; wrong: string[]; covered: string[] } {
  const svg = root as SVGSVGElement;
  // Screen px for one unit of the drawing: a page may show it smaller.
  const scale = svg.getBoundingClientRect().width / svg.viewBox.baseVal.width;
  const rects = (selector: string | undefined) =>
    selector === undefined
      ? []
      : [...svg.querySelectorAll(selector)]
          .map((element) => ({
            element,
            name: element.textContent?.trim() ?? "",
            at: element.getBoundingClientRect(),
          }))
          .filter(({ at }) => at.width > 0 && at.height > 0);
  const named = (selector: string | undefined) =>
    rects(selector).filter(({ name }) => name !== "");
  const boxes = rects(parts.boxes);
  const names = named(parts.names);
  const areas = rects(parts.areas);
  const overlaps = (a: DOMRect, b: DOMRect) =>
    Math.min(a.right, b.right) - Math.max(a.left, b.left) > scale &&
    Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top) > scale;
  const covered = [...names, ...named(parts.labels)].flatMap((text) =>
    [...boxes, ...names.filter((other) => other !== text)]
      .filter(({ at }) => overlaps(at, text.at))
      .map((other) => `${other.name} covers ${text.name}`)
      .concat(
        areas.some(
          ({ element, at }) =>
            overlaps(at, text.at) &&
            (text.element.compareDocumentPosition(element) &
              Node.DOCUMENT_POSITION_FOLLOWING) !==
              0,
        )
          ? [`a group covers ${text.name}`]
          : [],
      ),
  );
  const isIn = (rect: DOMRect, { x, y }: DOMPoint, by: number) =>
    x > rect.left + by * scale &&
    x < rect.right - by * scale &&
    y > rect.top + by * scale &&
    y < rect.bottom - by * scale;
  const lines = [...svg.querySelectorAll<SVGPathElement>(parts.lines)];
  const wrong = lines.flatMap((line, index) => {
    const name = line.id || `line ${index + 1}`;
    const length = line.getTotalLength();
    if (!(length > 6)) return [`${name} shows no line`];
    const matrix = line.getScreenCTM() as DOMMatrix;
    const points: DOMPoint[] = [];
    for (let at = 0; at <= length; at += 2)
      points.push(line.getPointAtLength(at).matrixTransform(matrix));
    const ends = [points[0], points.at(-1)] as [DOMPoint, DOMPoint];
    return boxes
      .filter(
        ({ at }) =>
          !ends.some((end) => isIn(at, end, -7)) &&
          points.filter((point) => isIn(at, point, 3)).length > 1,
      )
      .map((box, at) => `${name} runs behind ${box.name || `box ${at + 1}`}`);
  });
  return { boxes: boxes.length, lines: lines.length, wrong, covered };
}

// A generated report's flowchart of six boxes and seven arrows that Mermaid's
// own dagre layout draws with a line behind a box.
export const sixBoxes = [
  "flowchart TD",
  ...[1, 2, 3, 4, 5, 6].map((box) => `  n000${box}["Host ${box}"]`),
  ...["12", "13", "24", "15", "26", "56", "45"].map(
    (ends) => `  n000${ends[0]} --> n000${ends[1]}`,
  ),
  "",
].join("\n");
