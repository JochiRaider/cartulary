// A Report builder context for the drawer's tests: every service is a fake
// the test can replace.

import { render } from "@testing-library/react";
import type { ReactElement, ReactNode } from "react";
import { vi } from "vitest";

import type { ReportCompositionClient } from "../../services/reportCompositionClient";
import { BuilderContext, type BuilderServices } from "../builderContext";
import { accountId, incidentId } from "../model/deckModelTestSupport";
import { createSlideImageStore } from "../view/slideImageStore";

export function builderServices(
  overrides: Partial<BuilderServices> = {},
): BuilderServices {
  const previews = overrides.previews ?? { issue: vi.fn(), read: vi.fn() };
  return {
    incidentId,
    accountId,
    writable: true,
    accessSuspended: false,
    client: {} as ReportCompositionClient,
    previews,
    evidence: { page: vi.fn(), read: vi.fn() },
    records: { search: vi.fn(), read: vi.fn() },
    slideView: {
      incidentId,
      frame: {
        draw: () => new Promise(() => {}),
        refused: () => false,
        onRefusal: () => () => {},
        close: () => {},
      },
      previews,
      images: createSlideImageStore({ previews, incidentId }),
      fonts: Promise.resolve(),
    },
    announce: vi.fn(),
    onDeckChange: () => () => {},
    onAuthorizationDenied: vi.fn(),
    ...overrides,
  };
}

/** Renders inside the builder; a rerender keeps the same services. */
export function renderInBuilder(ui: ReactElement, services: BuilderServices) {
  return render(ui, {
    wrapper: ({ children }: { children: ReactNode }) => (
      <BuilderContext.Provider value={services}>
        {children}
      </BuilderContext.Provider>
    ),
  });
}

// A PNG's structure with the given grid; nothing decodes it in jsdom.
export function pngFile(width: number, height: number) {
  const u32 = (value: number) => [
    value >>> 24,
    (value >>> 16) & 255,
    (value >>> 8) & 255,
    value & 255,
  ];
  const chunk = (type: string, data: number[]) => [
    ...u32(data.length),
    ...[...type].map((character) => character.charCodeAt(0)),
    ...data,
    0,
    0,
    0,
    0,
  ];
  return Uint8Array.from([
    0x89,
    0x50,
    0x4e,
    0x47,
    0x0d,
    0x0a,
    0x1a,
    0x0a,
    ...chunk("IHDR", [...u32(width), ...u32(height), 8, 6, 0, 0, 0]),
    ...chunk("IEND", []),
  ]);
}

/**
 * Stands in for IntersectionObserver: `reveal()` reports every observed
 * element as in view, as scrolling would.
 */
export function stubIntersection() {
  const observers = new Set<{
    callback: IntersectionObserverCallback;
    elements: Set<Element>;
  }>();
  class FakeIntersectionObserver {
    private readonly entry: {
      callback: IntersectionObserverCallback;
      elements: Set<Element>;
    };
    constructor(callback: IntersectionObserverCallback) {
      this.entry = { callback, elements: new Set() };
      observers.add(this.entry);
    }
    observe(element: Element) {
      this.entry.elements.add(element);
    }
    disconnect() {
      observers.delete(this.entry);
    }
  }
  vi.stubGlobal("IntersectionObserver", FakeIntersectionObserver);
  return {
    observed: () =>
      [...observers].reduce((sum, entry) => sum + entry.elements.size, 0),
    reveal(match: (element: Element) => boolean = () => true) {
      for (const entry of [...observers]) {
        const entries = [...entry.elements]
          .filter(match)
          .map(
            (target) =>
              ({ target, isIntersecting: true }) as IntersectionObserverEntry,
          );
        if (entries.length > 0)
          entry.callback(entries, {} as IntersectionObserver);
      }
    },
  };
}
