// Page and text checks for the pinned Chromium writer.

import { inflateSync } from "node:zlib";
import type { EmbeddedImage } from "./pdfImages";

// A page object; `/Type /Pages` names a node of the page tree instead.
const pageObject = /\/Type\s*\/Page(?![A-Za-z0-9])/g;
// An object stream's dictionary up to the start of its data.
const objectStream = /\/Type\s*\/ObjStm\b[\s\S]*?>>\s*stream\r?\n/g;

/** The first five bytes, `%PDF-` for a PDF file. */
export function pdfHeader(bytes: Uint8Array): string {
  return Buffer.from(bytes.subarray(0, 5)).toString("latin1");
}

/**
 * The number of page objects in a PDF, counting those packed into
 * compressed object streams as well as those written plainly.
 */
export function pdfPageCount(bytes: Uint8Array): number {
  const text = Buffer.from(bytes).toString("latin1");
  const sources = [text];
  for (const match of text.matchAll(objectStream)) {
    const start = (match.index ?? 0) + match[0].length;
    const end = text.indexOf("endstream", start);
    sources.push(
      inflateSync(Buffer.from(text.slice(start, end), "latin1")).toString(
        "latin1",
      ),
    );
  }
  return sources.reduce(
    (count, source) => count + (source.match(pageObject)?.length ?? 0),
    0,
  );
}

// The start of an indirect object, `12 0 obj`.
const objectStart = /\b\d+\s+\d+\s+obj\b/g;

/** Each plainly written object's text after `N G obj`, by object number. */
function plainObjects(text: string): Map<number, string> {
  const objects = new Map<number, string>();
  for (const match of text.matchAll(objectStart)) {
    const from = (match.index ?? 0) + match[0].length;
    const until = text.indexOf("endobj", from);
    objects.set(
      Number.parseInt(match[0], 10),
      text.slice(from, until < 0 ? undefined : until),
    );
  }
  return objects;
}

/**
 * The fonts a PDF's text is set in, sorted, by the name each is embedded
 * under without the prefix of its subset. Chromium writes some fonts as
 * Type 3, which carry their name in the font descriptor only. A font
 * written without a name fails, so none is missed unnoticed.
 */
export function pdfFontNames(bytes: Uint8Array): string[] {
  const objects = plainObjects(Buffer.from(bytes).toString("latin1"));
  const nameAfter = (key: string, object: string | undefined) =>
    new RegExp(`/${key}\\s*/([^\\s/<>[\\]()]+)`).exec(object ?? "")?.[1];
  const names = new Set<string>();
  for (const object of objects.values()) {
    if (!/\/Type\s*\/Font(?![A-Za-z0-9])/.test(object)) continue;
    const descriptor = /\/FontDescriptor\s+(\d+)\s+\d+\s+R/.exec(object)?.[1];
    const name =
      nameAfter("BaseFont", object) ??
      (descriptor === undefined
        ? undefined
        : nameAfter("FontName", objects.get(Number.parseInt(descriptor, 10))));
    if (name === undefined) throw new Error("PDF font has no name");
    names.add(name.replace(/^[A-Z]{6}\+/, ""));
  }
  return [...names].sort();
}

/**
 * The colours a PDF fills text and shapes with, as `#rrggbb`, sorted: every
 * `r g b rg` operator of its page contents and painted forms. Images, font
 * programs and compressed object streams are not read.
 */
export function pdfFillColours(bytes: Uint8Array): string[] {
  const objects = plainObjects(Buffer.from(bytes).toString("latin1"));
  const colours = new Set<string>();
  const channel = (value: string) =>
    Math.round(Number.parseFloat(value) * 255)
      .toString(16)
      .padStart(2, "0");
  for (const object of objects.values()) {
    const header = object.split("stream", 1)[0] ?? "";
    if (
      header.length === object.length ||
      /\/Subtype\s*\/Image\b|\/Length1\b|\/Type\s*\/(?:ObjStm|XRef)\b/.test(
        header,
      )
    )
      continue;
    for (const fill of streamOf(object)
      .toString("latin1")
      .matchAll(
        /(?:^|\s)(0|1|[01]?\.\d+)\s+(0|1|[01]?\.\d+)\s+(0|1|[01]?\.\d+)\s+rg\b/g,
      ))
      colours.add(
        `#${channel(fill[1] ?? "")}${channel(fill[2] ?? "")}${channel(fill[3] ?? "")}`,
      );
  }
  return [...colours].sort();
}

/** How many pixels of an RGB image have exactly `colour`. */
export function pixelsOfColour(
  rgb: Buffer,
  colour: readonly [number, number, number],
): number {
  let count = 0;
  for (let at = 0; at + 2 < rgb.length; at += 3)
    if (
      rgb[at] === colour[0] &&
      rgb[at + 1] === colour[1] &&
      rgb[at + 2] === colour[2]
    )
      count += 1;
  return count;
}

// A stream object's bytes, inflated when Flate-compressed.
function streamOf(object: string): Buffer {
  const data = /stream\r?\n/.exec(object);
  if (data === null) throw new Error("PDF object has no stream");
  const start = data.index + data[0].length;
  const raw = Buffer.from(
    object.slice(start, object.indexOf("endstream", start)),
    "latin1",
  );
  return /\/Filter\s*\/FlateDecode\b/.test(object.slice(0, data.index))
    ? inflateSync(raw)
    : raw;
}

const referenced = (text: string, key: string): number | null => {
  const found = new RegExp(`/${key}\\s+(\\d+)\\s+\\d+\\s+R`).exec(text);
  return found ? Number(found[1]) : null;
};

const utf16 = (hex: string) => {
  let text = "";
  for (let at = 0; at + 4 <= hex.length; at += 4)
    text += String.fromCharCode(Number.parseInt(hex.slice(at, at + 4), 16));
  return text;
};

// A font's ToUnicode CMap: character code (hex) to text.
function toUnicode(cmap: string): Map<number, string> {
  const map = new Map<number, string>();
  for (const block of cmap.matchAll(/beginbfchar([\s\S]*?)endbfchar/g))
    for (const pair of (block[1] ?? "").matchAll(
      /<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>/g,
    ))
      map.set(Number.parseInt(pair[1] ?? "", 16), utf16(pair[2] ?? ""));
  for (const block of cmap.matchAll(/beginbfrange([\s\S]*?)endbfrange/g))
    for (const range of (block[1] ?? "").matchAll(
      /<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>\s*(<[0-9A-Fa-f]+>|\[[^\]]*\])/g,
    )) {
      const low = Number.parseInt(range[1] ?? "", 16);
      const high = Number.parseInt(range[2] ?? "", 16);
      const target = range[3] ?? "";
      if (target.startsWith("[")) {
        const each = [...target.matchAll(/<([0-9A-Fa-f]+)>/g)];
        for (let code = low; code <= high; code += 1)
          map.set(code, utf16(each[code - low]?.[1] ?? ""));
        continue;
      }
      const first = target.slice(1, -1);
      const last = Number.parseInt(first.slice(-4), 16);
      for (let code = low; code <= high; code += 1)
        map.set(
          code,
          utf16(
            first.slice(0, -4) +
              (last + code - low).toString(16).padStart(4, "0"),
          ),
        );
    }
  return map;
}

/**
 * The text each page of a PDF draws, in page order, as Chromium writes it:
 * plainly written objects, fonts with a ToUnicode map, and text shown with
 * hex strings. Glyphs are joined without the spaces a page shows by moving
 * between them. Anything else fails, so no text is missed unnoticed.
 */
export function pdfPageTexts(bytes: Uint8Array): string[] {
  const objects = plainObjects(Buffer.from(bytes).toString("latin1"));
  const object = (number: number | null) => {
    const found = number === null ? undefined : objects.get(number);
    if (found === undefined) throw new Error(`PDF object ${number} is missing`);
    return found;
  };
  const catalog = [...objects.values()].find((each) =>
    /\/Type\s*\/Catalog\b/.test(each),
  );
  if (catalog === undefined) throw new Error("PDF has no catalog");
  const pages: string[] = [];
  const walk = (node: string) => {
    if (!/\/Type\s*\/Pages\b/.test(node)) {
      pages.push(node);
      return;
    }
    const kids = /\/Kids\s*\[([^\]]*)\]/.exec(node)?.[1] ?? "";
    for (const kid of kids.matchAll(/(\d+)\s+\d+\s+R/g))
      walk(object(Number(kid[1])));
  };
  walk(object(referenced(catalog, "Pages")));
  // Chromium stores transparent SVG groups (including Gantt axis labels)
  // as Form XObjects with their own font resources. Follow only painted forms.
  function paintedText(page: string, content: string, depth = 0): string {
    if (depth > 16) throw new Error("Recursive PDF form");
    const resourceRef = referenced(page, "Resources");
    const resources = resourceRef === null ? page : object(resourceRef);
    const fontRef = referenced(resources, "Font");
    const fontDictionary =
      fontRef === null
        ? (/\/Font\s*<<([\s\S]*?)>>/.exec(resources)?.[1] ?? "")
        : object(fontRef);
    const fonts = new Map<
      string,
      { width: number; map: Map<number, string> }
    >();
    for (const font of fontDictionary.matchAll(
      /\/([^\s/<>[\]]+)\s+(\d+)\s+\d+\s+R/g,
    )) {
      const dictionary = object(Number(font[2]));
      const cmap = referenced(dictionary, "ToUnicode");
      if (cmap === null) throw new Error(`font ${font[1]} has no ToUnicode`);
      fonts.set(font[1] ?? "", {
        width: /\/Subtype\s*\/Type0\b/.test(dictionary) ? 4 : 2,
        map: toUnicode(streamOf(object(cmap)).toString("latin1")),
      });
    }
    const xref = referenced(resources, "XObject");
    const dictionary =
      xref === null
        ? (/\/XObject\s*<<([\s\S]*?)>>/.exec(resources)?.[1] ?? "")
        : object(xref);
    const xobjects = new Map(
      [...dictionary.matchAll(/\/([^\s/<>[\]]+)\s+(\d+)\s+\d+\s+R/g)].map(
        (ref) => [ref[1], Number(ref[2])],
      ),
    );
    let text = "";
    for (const shown of content.matchAll(
      /BT\b([\s\S]*?)\bET\b|\/([^\s/<>[\]]+)\s+Do\b/g,
    )) {
      if (shown[2]) {
        const id = xobjects.get(shown[2]);
        if (id === undefined)
          throw new Error("Unknown PDF XObject " + shown[2]);
        const form = object(id);
        const header = form.split("stream", 1)[0] ?? "";
        if (/\/Subtype\s*\/Form\b/.test(header))
          text += paintedText(
            header,
            streamOf(form).toString("latin1"),
            depth + 1,
          );
        continue;
      }
      let font: { width: number; map: Map<number, string> } | undefined;
      for (const token of (shown[1] ?? "").matchAll(
        /\/([^\s/<>[\]()]+)\s+[-\d.]+\s+Tf\b|<([0-9A-Fa-f\s]*)>|(\()/g,
      )) {
        if (token[1] !== undefined) {
          font = fonts.get(token[1]);
          if (font === undefined) throw new Error(`font ${token[1]} unknown`);
        } else if (token[3] !== undefined) {
          throw new Error("PDF text shown with a literal string");
        } else {
          if (font === undefined) throw new Error("PDF text before a font");
          const hex = (token[2] ?? "").replace(/\s/g, "");
          for (let at = 0; at + font.width <= hex.length; at += font.width)
            text +=
              font.map.get(
                Number.parseInt(hex.slice(at, at + font.width), 16),
              ) ?? "�";
        }
      }
    }
    return text;
  }
  return pages.map((page) => {
    const contents = /\/Contents\s*(\[[^\]]*\]|\d+\s+\d+\s+R)/.exec(page)?.[1];
    if (contents === undefined) throw new Error("PDF page has no contents");
    const content = [...contents.matchAll(/(\d+)\s+\d+\s+R/g)]
      .map((ref) => streamOf(object(Number(ref[1]))).toString("latin1"))
      .join("\n");
    return paintedText(page, content);
  });
}

export function embeddedImage(
  images: EmbeddedImage[],
  [width, height]: readonly [number, number],
) {
  const matches = images.filter(
    (image) => image.width === width && image.height === height,
  );
  const [image] = matches;
  // Step exports may repeat the same pixels on successive pages.
  if (!image || matches.some((candidate) => !candidate.rgb.equals(image.rgb)))
    throw new Error(
      `Expected one distinct ${width}×${height} image, found ${matches.length}`,
    );
  return image;
}

export function rgbAt(image: EmbeddedImage, [x, y]: readonly [number, number]) {
  if (
    !Number.isInteger(x) ||
    !Number.isInteger(y) ||
    x < 0 ||
    y < 0 ||
    x >= image.width ||
    y >= image.height
  )
    throw new RangeError("Pixel outside image");
  const offset = 3 * (y * image.width + x);
  return [...image.rgb.subarray(offset, offset + 3)];
}

export function isBlack(
  image: EmbeddedImage,
  area: { x: number; y: number; w: number; h: number },
) {
  const { x, y, w, h } = area;
  if (w <= 0 || h <= 0) return false;
  rgbAt(image, [x, y]);
  rgbAt(image, [x + w - 1, y + h - 1]);
  for (let row = y; row < y + h; row++) {
    const at = 3 * (row * image.width + x);
    if (image.rgb.subarray(at, at + w * 3).some((byte) => byte !== 0))
      return false;
  }
  return true;
}
