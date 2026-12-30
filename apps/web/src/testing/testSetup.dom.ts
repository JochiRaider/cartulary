import { configure } from "@testing-library/dom";

function positiveIntegerEnv(name: string, fallback: number) {
  const raw = process.env[name];
  if (raw === undefined || raw.trim() === "") {
    return fallback;
  }
  const parsed = Number(raw);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback;
}

configure({
  asyncUtilTimeout: positiveIntegerEnv("CARTULARY_TEST_ASYNC_TIMEOUT_MS", 3000),
});

if (globalThis.ResizeObserver === undefined) {
  Object.defineProperty(globalThis, "ResizeObserver", {
    configurable: true,
    value: class ResizeObserver {
      disconnect() {}
      observe() {}
      unobserve() {}
    },
  });
}

if (globalThis.IntersectionObserver === undefined) {
  Object.defineProperty(globalThis, "IntersectionObserver", {
    configurable: true,
    value: class IntersectionObserver {
      disconnect() {}
      observe() {}
      unobserve() {}
    },
  });
}

if (typeof window !== "undefined") {
  Object.defineProperties(window, {
    innerHeight: { configurable: true, value: 720, writable: true },
    innerWidth: { configurable: true, value: 1280, writable: true },
  });
  Object.defineProperty(window, "focus", {
    configurable: true,
    value: () => {},
  });
}

if (
  typeof HTMLElement !== "undefined" &&
  typeof HTMLElement.prototype.scrollIntoView !== "function"
) {
  Object.defineProperty(HTMLElement.prototype, "scrollIntoView", {
    configurable: true,
    value: () => {},
  });
}

// jsdom has no layout, so it lacks the three calls a text editor measures
// its lines with. They answer with empty geometry: tests of an editor check
// its text, marks and keys; where it draws belongs to production browsers.
if (typeof Range !== "undefined") {
  if (typeof Range.prototype.getClientRects !== "function")
    Object.defineProperty(Range.prototype, "getClientRects", {
      configurable: true,
      value: () => Object.assign([], { item: () => null }),
    });
  if (typeof Range.prototype.getBoundingClientRect !== "function")
    Object.defineProperty(Range.prototype, "getBoundingClientRect", {
      configurable: true,
      value: () => new DOMRect(0, 0, 0, 0),
    });
}
if (
  typeof Document !== "undefined" &&
  typeof Document.prototype.elementFromPoint !== "function"
) {
  Object.defineProperty(Document.prototype, "elementFromPoint", {
    configurable: true,
    value: () => null,
  });
}

// jsdom has no editing commands. The product enters text through one of them,
// so that the browser reports it as input and can undo it. Here the text goes
// in at the caret and the control reports it; undo belongs to the browser rows.
if (
  typeof Document !== "undefined" &&
  typeof Document.prototype.execCommand !== "function"
) {
  Object.defineProperty(Document.prototype, "execCommand", {
    configurable: true,
    value(this: Document, command: string, _showUi?: boolean, text = "") {
      const control = this.activeElement;
      if (
        command !== "insertText" ||
        !(control instanceof HTMLTextAreaElement) ||
        control.readOnly
      )
        return false;
      control.setRangeText(
        text,
        control.selectionStart,
        control.selectionEnd,
        "end",
      );
      return control.dispatchEvent(
        new InputEvent("input", {
          bubbles: true,
          data: text,
          inputType: "insertText",
        }),
      );
    },
  });
}

// jsdom has no scrolling implementation. Semantic tests exercise focus and
// ownership; physical scroll/clipping assertions belong to production browsers.
if (
  typeof HTMLElement !== "undefined" &&
  typeof HTMLElement.prototype.scrollTo !== "function"
) {
  Object.defineProperty(HTMLElement.prototype, "scrollTo", {
    configurable: true,
    writable: true,
    value(this: HTMLElement, options: ScrollToOptions | number, top?: number) {
      if (typeof options === "number") {
        this.scrollLeft = options;
        this.scrollTop = top ?? 0;
      } else {
        if (options.left !== undefined) this.scrollLeft = options.left;
        if (options.top !== undefined) this.scrollTop = options.top;
      }
    },
  });
}

type TestLayoutWindow = Window & {
  __cartularyTestLayout?: {
    readonly height?: number;
    readonly width?: number;
  };
};

function parsePixelValue(value: string | null | undefined) {
  if (!value) {
    return null;
  }
  const match = /^\s*(\d+(?:\.\d+)?)px\s*$/u.exec(value);
  return match ? Number(match[1]) : null;
}

function sumGridTemplatePixels(value: string | null | undefined) {
  if (!value) {
    return null;
  }
  const widths = Array.from(value.matchAll(/(\d+(?:\.\d+)?)px/gu)).map(
    (match) => Number(match[1]),
  );
  if (widths.length === 0) {
    return null;
  }
  return widths.reduce((total, width) => total + width, 0);
}

function configuredLayoutSize(element: HTMLElement, axis: "height" | "width") {
  const explicit = Number(
    element.getAttribute(`data-cartulary-test-${axis}`) ??
      document.documentElement.getAttribute(`data-cartulary-test-${axis}`) ??
      "",
  );
  if (Number.isFinite(explicit) && explicit > 0) {
    return explicit;
  }

  const windowValue = (window as TestLayoutWindow).__cartularyTestLayout?.[
    axis
  ];
  if (typeof windowValue === "number" && Number.isFinite(windowValue)) {
    return windowValue;
  }

  const inlineStyle = element.style;
  const direct = parsePixelValue(inlineStyle[axis]);
  if (direct !== null) {
    return direct;
  }

  if (axis === "width") {
    const minWidth = parsePixelValue(inlineStyle.minWidth);
    if (minWidth !== null) {
      return minWidth;
    }
    const gridWidth = sumGridTemplatePixels(inlineStyle.gridTemplateColumns);
    if (gridWidth !== null) {
      return gridWidth;
    }
    if (
      element.getAttribute("role") === "grid" ||
      element.getAttribute("role") === "treegrid"
    ) {
      return 1280;
    }
    return 224;
  }

  if (
    element.getAttribute("role") === "grid" ||
    element.getAttribute("role") === "treegrid"
  ) {
    return 720;
  }
  return element.getAttribute("role") === "row" ? 48 : 40;
}

function fallbackRect(element: HTMLElement) {
  const width = configuredLayoutSize(element, "width");
  const height = configuredLayoutSize(element, "height");
  return {
    bottom: height,
    height,
    left: 0,
    right: width,
    top: 0,
    width,
    x: 0,
    y: 0,
    toJSON() {
      return this;
    },
  } as DOMRect;
}

if (typeof HTMLElement !== "undefined") {
  const originalGetBoundingClientRect =
    HTMLElement.prototype.getBoundingClientRect;
  Object.defineProperty(HTMLElement.prototype, "getBoundingClientRect", {
    configurable: true,
    value(this: HTMLElement) {
      const measured = originalGetBoundingClientRect.call(this);
      if (measured.width > 0 || measured.height > 0) {
        return measured;
      }
      return fallbackRect(this);
    },
  });

  const installDimensionFallback = (
    property:
      | "clientHeight"
      | "clientWidth"
      | "offsetHeight"
      | "offsetWidth"
      | "scrollHeight"
      | "scrollWidth",
    axis: "height" | "width",
  ) => {
    const descriptor = Object.getOwnPropertyDescriptor(
      HTMLElement.prototype,
      property,
    );
    if (descriptor?.configurable === false) {
      return;
    }
    const originalGet = descriptor?.get;
    Object.defineProperty(HTMLElement.prototype, property, {
      configurable: true,
      get(this: HTMLElement) {
        const measured = originalGet?.call(this);
        if (typeof measured === "number" && measured > 0) {
          return measured;
        }
        return configuredLayoutSize(this, axis);
      },
    });
  };

  installDimensionFallback("clientHeight", "height");
  installDimensionFallback("clientWidth", "width");
  installDimensionFallback("offsetHeight", "height");
  installDimensionFallback("offsetWidth", "width");
  installDimensionFallback("scrollHeight", "height");
  installDimensionFallback("scrollWidth", "width");
}

// DOM tests emulate dialog mechanics only. Browser scenarios establish native containment.
if (typeof HTMLDialogElement !== "undefined") {
  const modals: HTMLDialogElement[] = [];
  Object.defineProperties(HTMLDialogElement.prototype, {
    showModal: {
      configurable: true,
      value(this: HTMLDialogElement) {
        if (this.open) return;
        this.setAttribute("open", "");
        modals.push(this);
      },
    },
    close: {
      configurable: true,
      value(this: HTMLDialogElement) {
        if (!this.open) return;
        this.removeAttribute("open");
        const index = modals.lastIndexOf(this);
        if (index >= 0) modals.splice(index, 1);
        this.dispatchEvent(new Event("close"));
      },
    },
  });
  document.addEventListener("keydown", (event) => {
    const dialog = [...modals]
      .reverse()
      .find((element) => element.isConnected && element.open);
    if (!dialog || event.defaultPrevented) return;
    if (event.key === "Escape") {
      event.preventDefault();
      if (dialog.dispatchEvent(new Event("cancel", { cancelable: true })))
        dialog.close();
    } else if (event.key === "Tab") {
      const controls = [
        ...dialog.querySelectorAll<HTMLElement>(
          "button, input, select, textarea, a[href], [tabindex]",
        ),
      ].filter(
        (element) =>
          element.tabIndex >= 0 &&
          !element.hasAttribute("disabled") &&
          !(
            element instanceof HTMLInputElement &&
            element.type === "radio" &&
            !element.checked
          ),
      );
      const index = controls.indexOf(document.activeElement as HTMLElement);
      const next = event.shiftKey
        ? index <= 0
          ? controls.length - 1
          : index - 1
        : (index + 1) % controls.length;
      if (controls[next]) {
        event.preventDefault();
        controls[next].focus();
      }
    }
  });
}
