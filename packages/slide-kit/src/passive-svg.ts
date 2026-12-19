// Passive SVG conversion (Reporting Table 24-E; Report Composition §9.4).
// The list argument is the allow-list: Reporting's release list, or the deck
// list of Report Composition Table 9-B. Both refuse filters, clip paths,
// masks, foreignObject, scripts, event attributes, links and external
// references.
export interface PassiveSVGList {
  // Stroke properties kept as attributes with numeric or keyword values. When
  // stroke-dasharray is absent, dashes are turned into shapes instead.
  readonly strokeAttributes: readonly (
    | "stroke-dasharray"
    | "stroke-dashoffset"
    | "stroke-linecap"
    | "stroke-linejoin"
  )[];
  // Font styles kept as an attribute; empty keeps none.
  readonly fontStyles: readonly string[];
  // Marker paths of length zero (sequence numbering).
  readonly zeroLengthMarkerPaths: boolean;
  // Marker orient given as a number (sequence participant types).
  readonly fixedAngleMarkers: boolean;
}

export const releaseSVGList: PassiveSVGList = Object.freeze<PassiveSVGList>({
  strokeAttributes: [],
  fontStyles: [],
  zeroLengthMarkerPaths: false,
  fixedAngleMarkers: false,
});

export const deckSVGList: PassiveSVGList = Object.freeze<PassiveSVGList>({
  strokeAttributes: [
    "stroke-dasharray",
    "stroke-dashoffset",
    "stroke-linecap",
    "stroke-linejoin",
  ],
  fontStyles: ["normal", "italic"],
  zeroLengthMarkerPaths: true,
  fixedAngleMarkers: true,
});

// Runs inside a browser page and is serialized by Playwright for the
// renderer's pages, so it refers to nothing outside its own body. It builds
// the passive representation from the pinned engine's DOM; it is not the
// final admission validator of either owner.
export function materializePassiveSVG({
  selector,
  list,
}: {
  selector: string;
  list: PassiveSVGList;
}): string {
  const candidate = document.querySelector(selector);
  if (!(candidate instanceof SVGSVGElement))
    throw new Error("missing_svg_root");
  const root: SVGSVGElement = candidate;
  const namespace = "http://www.w3.org/2000/svg";
  const allowed = new Set([
    "svg",
    "g",
    "defs",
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
  const geometry = new Set([
    "x",
    "y",
    "dx",
    "dy",
    "x1",
    "y1",
    "x2",
    "y2",
    "cx",
    "cy",
    "r",
    "rx",
    "ry",
    "width",
    "height",
    "viewBox",
    "d",
    "points",
    "transform",
  ]);
  const presentation = [
    "fill",
    "stroke",
    "stroke-width",
    "font-family",
    "font-size",
    "font-weight",
    "text-anchor",
    "dominant-baseline",
    "opacity",
    "fill-opacity",
    "stroke-opacity",
  ];
  const node = (name: string) => document.createElementNS(namespace, name);
  const finite = (value: number) => {
    if (!Number.isFinite(value)) throw new Error("invalid_svg_geometry");
    return Object.is(value, -0) ? "0" : String(value);
  };
  const paint = (value: string) => {
    if (value === "none") return { color: value, alpha: 1 };
    const rgb = /^rgba?\((\d+), (\d+), (\d+)(?:, ([0-9.]+))?\)$/.exec(value);
    if (!rgb) throw new Error("unsupported_svg_paint");
    const alpha = rgb[4] === undefined ? 1 : Number(rgb[4]);
    if (!Number.isFinite(alpha) || alpha < 0 || alpha > 1)
      throw new Error("unsupported_svg_paint");
    return {
      color: `#${rgb
        .slice(1, 4)
        .map((part) => Number(part).toString(16).padStart(2, "0"))
        .join("")}`,
      alpha,
    };
  };
  const copyPresentation = (source: Element, target: Element) => {
    const style = getComputedStyle(source);
    if (
      style.filter !== "none" ||
      style.clipPath !== "none" ||
      style.maskImage !== "none"
    )
      throw new Error("unsupported_svg_effect");
    for (const attribute of presentation) {
      const value = style.getPropertyValue(attribute);
      if (!value) continue;
      if (attribute !== "fill" && attribute !== "stroke")
        target.setAttribute(attribute, value);
    }
    for (const attribute of ["fill", "stroke"]) {
      const { color, alpha } = paint(style.getPropertyValue(attribute));
      target.setAttribute(attribute, color);
      target.setAttribute(
        `${attribute}-opacity`,
        finite(alpha * Number(style.getPropertyValue(`${attribute}-opacity`))),
      );
    }
    for (const attribute of list.strokeAttributes) {
      const value = style.getPropertyValue(attribute);
      if (attribute === "stroke-linecap" || attribute === "stroke-linejoin") {
        const keywords =
          attribute === "stroke-linecap"
            ? ["butt", "round", "square"]
            : ["miter", "round", "bevel"];
        if (!keywords.includes(value))
          throw new Error("unsupported_svg_stroke");
        target.setAttribute(attribute, value);
      } else if (attribute === "stroke-dasharray" && value === "none") {
        target.setAttribute(attribute, value);
      } else {
        // Computed lengths are pixels in user units; keep the numbers only.
        const numbers = value.split(/,\s*|\s+/).map((part) => {
          const length = /^(-?[0-9]+(?:\.[0-9]+)?(?:e[-+]?[0-9]+)?)px$/.exec(
            part,
          );
          if (!length?.[1]) throw new Error("unsupported_svg_dash_pattern");
          const number = Number(length[1]);
          if (attribute === "stroke-dasharray" && number < 0)
            throw new Error("unsupported_svg_dash_pattern");
          return finite(number);
        });
        target.setAttribute(attribute, numbers.join(","));
      }
    }
    if (list.fontStyles.length) {
      const fontStyle = style.getPropertyValue("font-style");
      if (!list.fontStyles.includes(fontStyle))
        throw new Error("unsupported_svg_font_style");
      target.setAttribute("font-style", fontStyle);
    }
    return style;
  };

  function marker(
    source: SVGGeometryElement,
    position: "start" | "end",
    value: string,
  ): SVGElement | null {
    if (value === "none") return null;
    // The browser expands fragment URLs to the local document URL. Require that
    // exact document before resolving an engine-owned marker; never fetch it.
    const match = /^url\("?([^"()]+)"?\)$/.exec(value);
    if (!match?.[1]) throw new Error("invalid_svg_marker");
    const url = new URL(match[1], document.URL);
    const documentURL = new URL(document.URL);
    if (
      url.origin !== documentURL.origin ||
      url.pathname !== documentURL.pathname ||
      url.search !== documentURL.search ||
      !url.hash
    )
      throw new Error("external_svg_marker");
    const original = [...root.querySelectorAll("marker")].find(
      (item) => item.id === url.hash.slice(1),
    );
    const orient = original?.getAttribute("orient") ?? "";
    const fixedAngle =
      list.fixedAngleMarkers && /^-?[0-9]+(?:\.[0-9]+)?$/.test(orient)
        ? Number(orient)
        : null;
    if (
      !(original instanceof SVGMarkerElement) ||
      (fixedAngle === null && !["auto", "auto-start-reverse"].includes(orient))
    )
      throw new Error("unsupported_svg_marker");
    const length = source.getTotalLength();
    if (!(length > 0 || (list.zeroLengthMarkerPaths && length === 0)))
      throw new Error("invalid_svg_marker_path");
    const point = source.getPointAtLength(position === "start" ? 0 : length);
    const near = source.getPointAtLength(
      position === "start"
        ? Math.min(length, 0.01)
        : Math.max(0, length - 0.01),
    );
    let angle =
      (Math.atan2(
        position === "start" ? near.y - point.y : point.y - near.y,
        position === "start" ? near.x - point.x : point.x - near.x,
      ) *
        180) /
      Math.PI;
    if (position === "start" && orient === "auto-start-reverse") angle += 180;
    if (fixedAngle !== null) angle = fixedAngle;
    const box = original.viewBox.baseVal;
    const width = original.markerWidth.baseVal.value;
    const height = original.markerHeight.baseVal.value;
    const refX = original.refX.baseVal.value;
    const refY = original.refY.baseVal.value;
    if (
      !(width > 0 && height > 0) ||
      (original.hasAttribute("viewBox") && !(box.width > 0 && box.height > 0))
    )
      throw new Error("unsupported_svg_marker_viewport");
    const units = original.markerUnits.baseVal;
    const strokeScale =
      units === SVGMarkerElement.SVG_MARKERUNITS_STROKEWIDTH
        ? Number.parseFloat(getComputedStyle(source).strokeWidth)
        : units === SVGMarkerElement.SVG_MARKERUNITS_USERSPACEONUSE
          ? 1
          : Number.NaN;
    // refX/refY are in the marker's content coordinate system. Viewport
    // alignment translations cancel when that reference point is anchored at
    // the edge endpoint; the viewBox scale must still be materialized.
    let scaleX = original.hasAttribute("viewBox") ? width / box.width : 1;
    let scaleY = original.hasAttribute("viewBox") ? height / box.height : 1;
    if (
      original.preserveAspectRatio.baseVal.align !==
      SVGPreserveAspectRatio.SVG_PRESERVEASPECTRATIO_NONE
    ) {
      const uniform =
        original.preserveAspectRatio.baseVal.meetOrSlice ===
        SVGPreserveAspectRatio.SVG_MEETORSLICE_SLICE
          ? Math.max(scaleX, scaleY)
          : Math.min(scaleX, scaleY);
      scaleX = uniform;
      scaleY = uniform;
    }
    const output = node("g");
    output.setAttribute(
      "transform",
      `translate(${finite(point.x)} ${finite(point.y)}) rotate(${finite(angle)}) scale(${finite(strokeScale * scaleX)} ${finite(strokeScale * scaleY)}) translate(${finite(-refX)} ${finite(-refY)})`,
    );
    for (const child of original.children) output.append(convert(child));
    return output;
  }

  function convert(source: Element): SVGElement {
    if (source.namespaceURI !== namespace || !allowed.has(source.localName))
      throw new Error("unsupported_svg_element");
    const output = node(source.localName);
    for (const attribute of source.attributes) {
      if (
        attribute.localName.toLowerCase().startsWith("on") ||
        ["href", "src"].includes(attribute.localName)
      )
        throw new Error("active_svg_attribute");
      if (geometry.has(attribute.name)) {
        if (
          source instanceof SVGTextPositioningElement &&
          ["x", "y", "dx", "dy"].includes(attribute.name)
        ) {
          const lengths = new Map([
            ["x", source.x],
            ["y", source.y],
            ["dx", source.dx],
            ["dy", source.dy],
          ]).get(attribute.name)?.baseVal;
          if (lengths?.numberOfItems !== 1)
            throw new Error("unsupported_svg_text_position");
          output.setAttribute(attribute.name, finite(lengths.getItem(0).value));
        } else output.setAttribute(attribute.name, attribute.value);
      }
    }
    const style = copyPresentation(source, output);
    if (style.display === "none" || style.visibility !== "visible")
      throw new Error("unsupported_svg_visibility");
    for (const child of source.childNodes) {
      if (child.nodeType === Node.TEXT_NODE) {
        if (["text", "tspan", "title", "desc"].includes(source.localName))
          output.append(document.createTextNode(child.textContent ?? ""));
        else if (child.textContent?.trim())
          throw new Error("unexpected_svg_text");
      } else if (child instanceof Element) {
        // Styles are evaluated above. Definitions are consumed only through the
        // closed marker conversion below; no references survive serialization.
        if (
          child.localName === "style" ||
          child.localName === "defs" ||
          child.localName === "marker"
        )
          continue;
        output.append(convert(child));
      } else throw new Error("unsupported_svg_node");
    }
    if (source instanceof SVGGeometryElement) {
      if (style.markerMid !== "none")
        throw new Error("unsupported_svg_mid_marker");
      let content: SVGElement = output;
      const pattern =
        style.strokeDasharray === "none"
          ? []
          : style.strokeDasharray
              .split(",")
              .map((value) => Number.parseFloat(value));
      if (pattern.some((value) => !Number.isFinite(value) || value < 0))
        throw new Error("unsupported_svg_dash_pattern");
      if (pattern.length % 2) pattern.push(...pattern);
      // Zero-length gaps (including Mermaid marker strokes) are solid lines.
      // A list that keeps the dash pattern as an attribute draws dashes as
      // dashes.
      if (
        !list.strokeAttributes.includes("stroke-dasharray") &&
        pattern.some((value, index) => index % 2 === 1 && value > 0)
      ) {
        if (Number.parseFloat(style.strokeDashoffset) !== 0)
          throw new Error("unsupported_svg_dash_offset");
        type Point = { x: number; y: number };
        let points: Point[];
        if (source instanceof SVGLineElement) {
          points = [
            { x: source.x1.baseVal.value, y: source.y1.baseVal.value },
            { x: source.x2.baseVal.value, y: source.y2.baseVal.value },
          ];
        } else if (source instanceof SVGPathElement) {
          // The admitted flowchart profile selects linear routing. Preserve all
          // vertices exactly; never approximate an unknown curved path.
          const data = source.getAttribute("d") ?? "";
          const number =
            "[-+]?(?:[0-9]+(?:\\.[0-9]*)?|\\.[0-9]+)(?:[eE][-+]?[0-9]+)?";
          const command = new RegExp(
            `([ML])\\s*(${number})[ ,]+(${number})`,
            "gy",
          );
          points = [];
          let offset = 0;
          while (offset < data.length) {
            while (data[offset] === " ") offset += 1;
            command.lastIndex = offset;
            const part = command.exec(data);
            if (!part || part[1] !== (points.length ? "L" : "M"))
              throw new Error("unsupported_svg_dash_geometry");
            points.push({ x: Number(part[2]), y: Number(part[3]) });
            offset = command.lastIndex;
          }
        } else throw new Error("unsupported_svg_dash_geometry");
        if (points.length < 2) throw new Error("unsupported_svg_dash_geometry");
        const distances = [0];
        for (let index = 1; index < points.length; index += 1) {
          const a = points[index - 1];
          const b = points[index];
          if (!a || !b) throw new Error("invalid_svg_geometry");
          distances.push(
            (distances[index - 1] ?? 0) + Math.hypot(b.x - a.x, b.y - a.y),
          );
        }
        const length = distances.at(-1) ?? 0;
        const pointAt = (distance: number): Point => {
          for (let index = 1; index < points.length; index += 1) {
            const end = distances[index] ?? 0;
            const start = distances[index - 1] ?? 0;
            const a = points[index - 1];
            const b = points[index];
            if (a && b && end > start && distance <= end) {
              const fraction = (distance - start) / (end - start);
              return {
                x: a.x + (b.x - a.x) * fraction,
                y: a.y + (b.y - a.y) * fraction,
              };
            }
          }
          const last = points.at(-1);
          if (!last) throw new Error("invalid_svg_geometry");
          return last;
        };
        const group = node("g");
        const transform = source.getAttribute("transform");
        if (transform) group.setAttribute("transform", transform);
        let cursor = 0;
        let index = 0;
        while (cursor < length) {
          const end = Math.min(
            length,
            cursor + (pattern[index % pattern.length] ?? 0),
          );
          if (index % 2 === 0 && end > cursor) {
            const a = pointAt(cursor);
            const b = pointAt(end);
            const path = node("path");
            copyPresentation(source, path);
            path.setAttribute("fill", "none");
            const retained = points.filter(
              (_, index) =>
                (distances[index] ?? 0) > cursor &&
                (distances[index] ?? 0) < end,
            );
            path.setAttribute(
              "d",
              `M${finite(a.x)} ${finite(a.y)}` +
                [...retained, b]
                  .map((point) => `L${finite(point.x)} ${finite(point.y)}`)
                  .join(""),
            );
            group.append(path);
          }
          cursor = end;
          index += 1;
          if (index > 10000) throw new Error("svg_dash_limit");
        }
        content = group;
      }
      const start = marker(source, "start", style.markerStart);
      const end = marker(source, "end", style.markerEnd);
      if (start || end) {
        const group = node("g");
        const transform = source.getAttribute("transform");
        if (transform) {
          group.setAttribute("transform", transform);
          content.removeAttribute("transform");
        }
        group.append(content);
        if (start) group.append(start);
        if (end) group.append(end);
        return group;
      }
      return content;
    }
    return output;
  }
  const output = convert(root);
  output.setAttribute("xmlns", namespace);
  // Stable attribute order and XML escaping are part of the output contract.
  for (const element of [output, ...output.querySelectorAll("*")]) {
    const attributes = [...element.attributes]
      .map(({ name, value }) => [name, value] as const)
      .sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0));
    for (const attribute of [...element.attributes])
      element.removeAttribute(attribute.name);
    for (const [name, value] of attributes) element.setAttribute(name, value);
  }
  return `${new XMLSerializer().serializeToString(output)}\n`;
}
