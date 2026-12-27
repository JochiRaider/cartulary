// Admission of a deck drawing in the page that shows it (Core 04
// REQ-04-046e). The builder draws diagrams and converts them to passive SVG
// inside a sandboxed frame (diagram.ts, passive-svg.ts), and the page never
// shows the frame's own output: it parses each drawing as SVG and rebuilds it
// into new nodes from the deck SVG list alone, the elements and attributes the
// converter writes with deckSVGList, their finite numbers and the paints it
// emits. Anything else refuses the whole drawing. The converter's own output
// comes back byte for byte.

const namespace = "http://www.w3.org/2000/svg";

const elements = new Set([
  "svg",
  "g",
  "rect",
  "circle",
  "ellipse",
  "line",
  "polyline",
  "polygon",
  "path",
  "text",
  "tspan",
  "title",
  "desc",
]);
const textElements = new Set(["text", "tspan", "title", "desc"]);

const numberPattern =
  "[-+]?(?:[0-9]+(?:\\.[0-9]*)?|\\.[0-9]+)(?:[eE][-+]?[0-9]+)?";
const finite = (value: string) =>
  new RegExp(`^${numberPattern}$`).test(value) &&
  Number.isFinite(Number(value));
const length = (value: string) => {
  const match = new RegExp(`^(${numberPattern})(?:px|%)?$`).exec(value);
  return match?.[1] !== undefined && finite(match[1]);
};
const numbers = (count: number | null) => (value: string) => {
  const items = value.trim().split(/[\s,]+/);
  return (
    value.trim() !== "" &&
    (count === null || items.length === count) &&
    items.every(finite)
  );
};
const keyword =
  (...words: string[]) =>
  (value: string) =>
    words.includes(value);
const pattern = (expression: RegExp) => (value: string) =>
  expression.test(value);

// Path data and transform lists hold only commands, functions and numbers,
// so neither can name a resource. Both are checked by their characters and
// words alone; the browser ignores a malformed list.
const pathData = pattern(/^[MmLlHhVvCcSsQqTtAaZz0-9eE.,+\-\s]*$/);
const transformWords = new Set([
  "matrix",
  "translate",
  "scale",
  "rotate",
  "skewX",
  "skewY",
  "e",
  "E",
]);
const transform = (value: string) =>
  /^[A-Za-z0-9.,+\-\s()]*$/.test(value) &&
  (value.match(/[A-Za-z]+/g) ?? []).every((word) => transformWords.has(word));

// The attributes the converter writes and the values it writes them with:
// geometry copied from the drawing, presentation from computed styles.
const attributes: Readonly<Record<string, (value: string) => boolean>> = {
  x: length,
  y: length,
  dx: length,
  dy: length,
  x1: length,
  y1: length,
  x2: length,
  y2: length,
  cx: length,
  cy: length,
  r: length,
  rx: length,
  ry: length,
  width: length,
  height: length,
  viewBox: numbers(4),
  d: pathData,
  points: numbers(null),
  transform,
  fill: pattern(/^(?:none|#[0-9a-f]{6})$/),
  stroke: pattern(/^(?:none|#[0-9a-f]{6})$/),
  "stroke-width": length,
  "font-family": pattern(/^[A-Za-z0-9 ,"'_-]+$/),
  "font-size": length,
  "font-weight": pattern(/^(?:normal|bold|bolder|lighter|[0-9]{1,4})$/),
  "font-style": keyword("normal", "italic"),
  "text-anchor": keyword("start", "middle", "end"),
  "dominant-baseline": keyword(
    "auto",
    "text-bottom",
    "alphabetic",
    "ideographic",
    "middle",
    "central",
    "mathematical",
    "hanging",
    "text-top",
    // A bar and line chart sets its top labels by this older keyword.
    "text-before-edge",
  ),
  opacity: finite,
  "fill-opacity": finite,
  "stroke-opacity": finite,
  "stroke-dasharray": (value) => value === "none" || numbers(null)(value),
  "stroke-dashoffset": finite,
  "stroke-linecap": keyword("butt", "round", "square"),
  "stroke-linejoin": keyword("miter", "round", "bevel"),
};

class Refused extends Error {}

// Returns the drawing rebuilt from the deck list, serialized as the converter
// serializes it, or null when the text holds anything the list does not.
export function admitDeckSVG(document: Document, text: string): string | null {
  const parsed = new DOMParser().parseFromString(text, "image/svg+xml");
  const root = parsed.documentElement;
  if (
    parsed.doctype !== null ||
    parsed.childNodes.length !== 1 ||
    root.namespaceURI !== namespace ||
    root.localName !== "svg"
  )
    return null;
  const rebuild = (source: Element, top: boolean): Element => {
    if (source.namespaceURI !== namespace || !elements.has(source.localName))
      throw new Refused();
    const output = document.createElementNS(namespace, source.localName);
    const kept: [string, string][] = [];
    for (const attribute of source.attributes) {
      if (top && attribute.name === "xmlns" && attribute.value === namespace) {
        kept.push(["xmlns", namespace]);
        continue;
      }
      const valid = Object.hasOwn(attributes, attribute.name)
        ? attributes[attribute.name]
        : undefined;
      if (
        attribute.namespaceURI !== null ||
        attribute.prefix !== null ||
        !valid?.(attribute.value)
      )
        throw new Refused();
      kept.push([attribute.name, attribute.value]);
    }
    // The converter's attribute order: by name.
    kept.sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0));
    for (const [name, value] of kept) output.setAttribute(name, value);
    for (const child of source.childNodes) {
      if (
        child.nodeType === child.TEXT_NODE &&
        textElements.has(source.localName)
      )
        output.appendChild(document.createTextNode(child.textContent ?? ""));
      else if (child.nodeType === child.ELEMENT_NODE)
        output.appendChild(rebuild(child as Element, false));
      else throw new Refused();
    }
    return output;
  };
  try {
    return `${new XMLSerializer().serializeToString(rebuild(root, true))}\n`;
  } catch (error) {
    if (error instanceof Refused) return null;
    throw error;
  }
}
