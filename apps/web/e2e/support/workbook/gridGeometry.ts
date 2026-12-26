import {
  gridDataRowsSelector,
  gridDraftRowSelector,
  gridScrollportSelector,
} from "@cartulary/ui-contracts";
import type { Locator, Page } from "@playwright/test";
import sharp from "sharp";

export type Edges = {
  readonly bottom: number;
  readonly left: number;
  readonly right: number;
  readonly top: number;
};

export type CellTextGeometry = {
  /** Space between the row's upper boundary and the text's line box. */
  readonly above: number;
  /** Space between the line box and the row's lower boundary line. */
  readonly below: number;
  readonly cell: Edges;
  /** Block-axis centre of the line box. */
  readonly centre: number;
  readonly text: Edges;
};

export type FocusIndicator = {
  /** Greatest distance, in CSS px, by which the indicator leaves its cell. */
  readonly outside: number;
  readonly owner: string;
};

export type CellPaint = {
  readonly background: string;
  readonly blockEnd: string;
  readonly edges: Edges;
  readonly image: string;
  readonly inlineEnd: string;
  readonly sample: boolean;
};

export type NewRowPlacement = {
  /** Lower edge of the lowest mounted committed row; null when none is. */
  readonly lastRowBottom: number | null;
  readonly row: Edges;
  /** The grid's scrollport without its scrollbars. */
  readonly viewport: Edges;
};

export type NewRowCell = {
  /** Position of the cell's column, counted like `aria-colindex`. */
  readonly column: number;
  /**
   * Each rendered control and icon of the cell, with how far it reaches past
   * the cell: zero or less inside it.
   */
  readonly controls: readonly {
    readonly outside: number;
    readonly tag: string;
  }[];
  readonly edges: Edges;
  readonly focused: boolean;
  /** Visible label of the cell's column header. */
  readonly label: string;
  /** The authored accessible name of the cell's value control, if it has one. */
  readonly name: string | null;
  /**
   * What an empty text control or an unset single-value select shows in place
   * of a value, its colour, and how far from the cell's left edge its text
   * starts. Null for a cell without such a control.
   */
  readonly prompt: {
    readonly colour: string;
    readonly inset: number;
    readonly text: string;
  } | null;
};

export type HeldFocus = {
  readonly end: number | null;
  readonly inNewRow: boolean;
  /** False once focus rests on another element than the recorded one. */
  readonly same: boolean;
  readonly start: number | null;
  readonly value: string | null;
};

const cellSelector =
  '[role="gridcell"], [role="rowheader"], [role="columnheader"]';

/**
 * Screenshots resolve half a CSS pixel only when the page renders two device
 * pixels for each. Playwright owns the same override for the viewport, so the
 * call repeats the viewport it already holds.
 */
export async function renderTwoDevicePixelsPerCssPixel(page: Page) {
  const viewport = page.viewportSize();
  if (viewport === null) throw new Error("Geometry needs a fixed viewport");
  const session = await page.context().newCDPSession(page);
  await session.send("Emulation.setDeviceMetricsOverride", {
    deviceScaleFactor: 2,
    height: viewport.height,
    mobile: false,
    width: viewport.width,
  });
}

/**
 * Position of a cell's first line of text against the boundaries of its row.
 * A text range reports the font's own box, which Chromium places a whole
 * number of pixels from the line box, so the line box is recovered from it.
 */
export function cellTextGeometry(content: Locator): Promise<CellTextGeometry> {
  return content.evaluate((element, selector) => {
    const cell = element.closest<HTMLElement>(selector);
    if (cell === null) throw new Error("Content is outside a grid cell");
    const walker = document.createTreeWalker(element, NodeFilter.SHOW_TEXT);
    let text: Node | null = walker.nextNode();
    while (text !== null && (text.textContent ?? "").trim() === "")
      text = walker.nextNode();
    if (text === null) throw new Error("Grid cell renders no text");
    const range = document.createRange();
    range.selectNodeContents(text);
    const run = range.getBoundingClientRect();
    const lineHeight = Number.parseFloat(
      getComputedStyle(text.parentElement ?? element).lineHeight,
    );
    if (!Number.isFinite(lineHeight))
      throw new Error("Grid cell text has no fixed line height");
    const lineTop = run.top - Math.floor((lineHeight - run.height) / 2);
    const box = cell.getBoundingClientRect();
    const boundary = Number.parseFloat(
      getComputedStyle(cell).borderBottomWidth,
    );
    const edges = (rect: DOMRect) => ({
      bottom: rect.bottom,
      left: rect.left,
      right: rect.right,
      top: rect.top,
    });
    return {
      above: lineTop - box.top,
      below: box.bottom - boundary - (lineTop + lineHeight),
      cell: edges(box),
      centre: lineTop + lineHeight / 2,
      text: edges(run),
    };
  }, cellSelector);
}

/**
 * Bounding box of the glyphs painted in `area`, in page CSS pixels. An editor
 * exposes no text range, so the read and edit states of a cell are compared
 * through what they paint.
 */
export async function paintedTextBox(page: Page, area: Edges): Promise<Edges> {
  const clip = {
    height: Math.ceil(area.bottom) - Math.floor(area.top),
    width: Math.ceil(area.right) - Math.floor(area.left),
    x: Math.floor(area.left),
    y: Math.floor(area.top),
  };
  const { data, info } = await sharp(
    await page.screenshot({ animations: "disabled", caret: "hide", clip }),
  )
    .removeAlpha()
    .raw()
    .toBuffer({ resolveWithObject: true });
  const scale = info.width / clip.width;
  const counts = new Map<number, number>();
  for (let offset = 0; offset < data.length; offset += 3) {
    const key =
      ((data[offset] ?? 0) << 16) |
      ((data[offset + 1] ?? 0) << 8) |
      (data[offset + 2] ?? 0);
    counts.set(key, (counts.get(key) ?? 0) + 1);
  }
  const background = [...counts].sort((a, b) => b[1] - a[1])[0]?.[0] ?? 0;
  const distance = (offset: number) =>
    Math.max(
      Math.abs((data[offset] ?? 0) - ((background >> 16) & 255)),
      Math.abs((data[offset + 1] ?? 0) - ((background >> 8) & 255)),
      Math.abs((data[offset + 2] ?? 0) - (background & 255)),
    );
  let strongest = 0;
  for (let offset = 0; offset < data.length; offset += 3)
    strongest = Math.max(strongest, distance(offset));
  if (strongest < 32) throw new Error("The area paints no text");
  // Half the strongest contrast keeps the glyph bodies and drops the soft
  // antialiasing fringe, whose extent differs between text colours.
  const box = { bottom: -1, left: info.width, right: -1, top: info.height };
  for (let y = 0; y < info.height; y++)
    for (let x = 0; x < info.width; x++) {
      if (distance((y * info.width + x) * 3) * 2 < strongest) continue;
      box.left = Math.min(box.left, x);
      box.right = Math.max(box.right, x + 1);
      box.top = Math.min(box.top, y);
      box.bottom = Math.max(box.bottom, y + 1);
    }
  return {
    bottom: clip.y + box.bottom / scale,
    left: clip.x + box.left / scale,
    right: clip.x + box.right / scale,
    top: clip.y + box.top / scale,
  };
}

/**
 * The part of a cell that paints its text and nothing else: inside the focus
 * indicator, and no wider than the text, so state markers, the fill handle
 * and a select's arrow at the inline end stay out of the measurement.
 */
export function textArea(geometry: CellTextGeometry): Edges {
  const indicator = 3;
  return {
    bottom: geometry.cell.bottom - indicator,
    left: geometry.cell.left + indicator,
    right: Math.min(
      geometry.cell.right - indicator,
      geometry.text.right + indicator,
    ),
    top: geometry.cell.top + indicator,
  };
}

/** Every outline drawn between the focused element and its grid cell. */
export function focusIndicators(page: Page): Promise<FocusIndicator[]> {
  return page.evaluate((selector) => {
    const active = document.activeElement;
    const cell = active?.closest<HTMLElement>(selector);
    if (!active || !cell) throw new Error("Focus is outside a grid cell");
    const box = cell.getBoundingClientRect();
    const found: { outside: number; owner: string }[] = [];
    for (
      let node: Element | null = active;
      node !== null && cell.contains(node);
      node = node.parentElement
    ) {
      const style = getComputedStyle(node);
      const width = Number.parseFloat(style.outlineWidth);
      if (style.outlineStyle === "none" || width === 0) continue;
      const reach = width + Number.parseFloat(style.outlineOffset);
      const rect = node.getBoundingClientRect();
      found.push({
        outside: Math.max(
          box.left - (rect.left - reach),
          rect.right + reach - box.right,
          box.top - (rect.top - reach),
          rect.bottom + reach - box.bottom,
        ),
        owner: node === cell ? "cell" : node.tagName.toLowerCase(),
      });
    }
    return found;
  }, cellSelector);
}

/** Computed colours of the design tokens a grid surface paints with. */
export function registryColours<const Name extends string>(
  page: Page,
  names: readonly Name[],
): Promise<Record<Name, string>> {
  return page.evaluate((names) => {
    const probe = document.createElement("span");
    document.body.append(probe);
    const colours = Object.fromEntries(
      names.map((name) => {
        probe.style.color = `var(--ct-colors-${name})`;
        return [name, getComputedStyle(probe).color];
      }),
    );
    probe.remove();
    return colours;
  }, names) as Promise<Record<Name, string>>;
}

/**
 * What each cell paints: its boundaries, pattern and first opaque background.
 * `sample` is false for a cell whose inline-end edge carries the freeze rule
 * or lies outside the scrollport, where a pixel would show something else.
 */
export function cellPaints(cells: Locator): Promise<CellPaint[]> {
  return cells.evaluateAll((elements) =>
    elements.map((element) => {
      const style = getComputedStyle(element);
      const edge = (side: "Bottom" | "Right", from = style) =>
        `${from[`border${side}Width`]} ${from[`border${side}Style`]} ${from[`border${side}Color`]}`;
      // A header cell draws its column boundary inside its own box, under
      // the resize handle, with a pseudo-element.
      const inner = getComputedStyle(element, "::after");
      let background = "none";
      for (
        let node: Element | null = element;
        node !== null;
        node = node.parentElement
      ) {
        const colour = getComputedStyle(node).backgroundColor;
        if (/^rgb\(/.test(colour)) {
          background = colour;
          break;
        }
      }
      const rect = element.getBoundingClientRect();
      const corner = document.elementFromPoint(
        rect.right - 0.5,
        rect.bottom - 0.5,
      );
      return {
        background,
        blockEnd: edge("Bottom"),
        edges: {
          bottom: rect.bottom,
          left: rect.left,
          right: rect.right,
          top: rect.top,
        },
        // A cell composes its own and its row's image: none of either.
        image: /^none(, none)*$/.test(style.backgroundImage)
          ? "none"
          : style.backgroundImage,
        inlineEnd:
          inner.content === "none" ? edge("Right") : edge("Right", inner),
        sample:
          element.contains(corner) &&
          getComputedStyle(element, "::before").content === "none",
      };
    }),
  );
}

/** Colour of one rendered CSS pixel. */
export async function paintedColour(
  page: Page,
  x: number,
  y: number,
): Promise<string> {
  const { data } = await sharp(
    await page.screenshot({
      animations: "disabled",
      caret: "hide",
      clip: { height: 1, width: 1, x: Math.floor(x), y: Math.floor(y) },
      scale: "css",
    }),
  )
    .removeAlpha()
    .raw()
    .toBuffer({ resolveWithObject: true });
  return `rgb(${data[0]}, ${data[1]}, ${data[2]})`;
}

/** How the block that lays out a cell's text treats text wider than itself. */
export function textOverflow(content: Locator) {
  return content.evaluate((element) => {
    let block: Element = element;
    while (
      ["contents", "inline"].includes(getComputedStyle(block).display) &&
      block.parentElement !== null
    )
      block = block.parentElement;
    const style = getComputedStyle(block);
    return {
      clipped: block.scrollWidth > block.clientWidth,
      overflow: style.overflowX,
      textOverflow: style.textOverflow,
      whiteSpace: style.whiteSpace,
    };
  });
}

/** Where a grid's new row sits against its committed rows and its scrollport. */
export function newRowPlacement(shell: Locator): Promise<NewRowPlacement> {
  return shell.evaluate(
    (root, selectors) => {
      // A grid row lays out its cells and has no box of its own.
      const box = (row: Element) => {
        const rects = [...row.querySelectorAll('[role="gridcell"]')].map(
          (cell) => cell.getBoundingClientRect(),
        );
        return {
          bottom: Math.max(...rects.map((rect) => rect.bottom)),
          left: Math.min(...rects.map((rect) => rect.left)),
          right: Math.max(...rects.map((rect) => rect.right)),
          top: Math.min(...rects.map((rect) => rect.top)),
        };
      };
      const newRow = root.querySelector(selectors.newRow);
      const scrollport = root.matches(selectors.scrollport)
        ? root
        : root.querySelector(selectors.scrollport);
      if (newRow === null || scrollport === null)
        throw new Error("The grid has no new row or no scrollport");
      const rows = [...root.querySelectorAll(selectors.rows)];
      const outer = scrollport.getBoundingClientRect();
      const top = outer.top + scrollport.clientTop;
      const left = outer.left + scrollport.clientLeft;
      return {
        lastRowBottom:
          rows.length === 0
            ? null
            : Math.max(...rows.map((row) => box(row).bottom)),
        row: box(newRow),
        viewport: {
          bottom: top + scrollport.clientHeight,
          left,
          right: left + scrollport.clientWidth,
          top,
        },
      };
    },
    {
      newRow: gridDraftRowSelector(),
      rows: gridDataRowsSelector(),
      scrollport: gridScrollportSelector(),
    },
  );
}

/**
 * Each cell of a grid's new row, in column order. The grid mounts a column's
 * cells only while the column is in view: `every` scrolls through the columns
 * to read them all and puts the grid back where it was.
 */
export function newRowCells(
  shell: Locator,
  columns: "every" | "mounted" = "mounted",
): Promise<NewRowCell[]> {
  return shell.evaluate(
    async (root, { every, newRow, scrollport }) => {
      const read = () => {
        const row = root.querySelector(newRow);
        if (row === null) throw new Error("The grid has no new row");
        return [...row.querySelectorAll<HTMLElement>('[role="gridcell"]')].map(
          (cell) => {
            const column = Number(cell.getAttribute("aria-colindex"));
            const header = root.querySelector<HTMLElement>(
              `[role="columnheader"][aria-colindex="${column}"]`,
            );
            const control = cell.querySelector<
              HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement
            >(
              'input:not([type="checkbox"], [type="file"], [type="hidden"]):enabled, textarea:enabled, select:not([multiple]):enabled',
            );
            const rect = cell.getBoundingClientRect();
            const prompt = () => {
              if (control === null || control.value !== "") return null;
              const style = getComputedStyle(control);
              const inset =
                control.getBoundingClientRect().left +
                Number.parseFloat(style.borderLeftWidth) +
                Number.parseFloat(style.paddingLeft) -
                rect.left;
              return control instanceof HTMLSelectElement
                ? {
                    colour: style.color,
                    inset,
                    text: control.selectedOptions[0]?.text ?? "",
                  }
                : {
                    colour: getComputedStyle(control, "::placeholder").color,
                    inset,
                    text: control.placeholder,
                  };
            };
            return {
              column,
              controls: [
                ...cell.querySelectorAll(
                  "button, input, select, textarea, svg",
                ),
              ]
                .filter((node) => node.getClientRects().length > 0)
                .map((node) => {
                  const box = node.getBoundingClientRect();
                  return {
                    outside: Math.max(
                      rect.left - box.left,
                      box.right - rect.right,
                      rect.top - box.top,
                      box.bottom - rect.bottom,
                    ),
                    tag: node.tagName.toLowerCase(),
                  };
                }),
              edges: {
                bottom: rect.bottom,
                left: rect.left,
                right: rect.right,
                top: rect.top,
              },
              focused: cell.contains(document.activeElement),
              label: header?.innerText.trim() ?? "",
              name: control?.getAttribute("aria-label") ?? null,
              prompt: prompt(),
            };
          },
        );
      };
      const found = new Map(read().map((cell) => [cell.column, cell]));
      if (every) {
        const port = root.matches(scrollport)
          ? root
          : root.querySelector(scrollport);
        if (port === null) throw new Error("The grid has no scrollport");
        const rendered = () =>
          new Promise((resolve) =>
            requestAnimationFrame(() => requestAnimationFrame(resolve)),
          );
        const start = port.scrollLeft;
        const step = Math.max(1, Math.floor(port.clientWidth / 2));
        for (let left = 0; ; left += step) {
          port.scrollTo({ behavior: "instant", left });
          await rendered();
          for (const cell of read())
            if (!found.has(cell.column)) found.set(cell.column, cell);
          if (left >= port.scrollWidth - port.clientWidth) break;
        }
        port.scrollTo({ behavior: "instant", left: start });
        await rendered();
      }
      return [...found.values()].sort(
        (first, second) => first.column - second.column,
      );
    },
    {
      every: columns === "every",
      newRow: gridDraftRowSelector(),
      scrollport: gridScrollportSelector(),
    },
  );
}

/**
 * The focused control and its text selection. `record` remembers the control;
 * later calls report whether focus still rests on it.
 */
export function heldFocus(page: Page, record = false): Promise<HeldFocus> {
  return page.evaluate(
    ({ newRow, record }) => {
      const store = window as unknown as { heldFocus?: Element | null };
      const active = document.activeElement;
      if (record) store.heldFocus = active;
      const text =
        active instanceof HTMLInputElement ||
        active instanceof HTMLTextAreaElement
          ? active
          : null;
      return {
        end: text?.selectionEnd ?? null,
        inNewRow: active?.closest(newRow) != null,
        same: active === store.heldFocus,
        start: text?.selectionStart ?? null,
        value: text?.value ?? null,
      };
    },
    { newRow: gridDraftRowSelector(), record },
  );
}

/** Committed cells that draw a focus indicator, as `row/column` positions. */
export function committedCellIndicators(shell: Locator): Promise<string[]> {
  return shell.evaluate(
    (root, rows) =>
      [...root.querySelectorAll(`${rows} [role="gridcell"]`)]
        .filter((cell) => {
          const style = getComputedStyle(cell);
          return (
            style.outlineStyle !== "none" &&
            Number.parseFloat(style.outlineWidth) > 0
          );
        })
        .map(
          (cell) =>
            `${cell.closest('[role="row"]')?.getAttribute("aria-rowindex")}/${cell.getAttribute("aria-colindex")}`,
        ),
    gridDataRowsSelector(),
  );
}
