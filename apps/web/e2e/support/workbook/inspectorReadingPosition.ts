import type { Locator, Page } from "@playwright/test";
import { expect } from "@playwright/test";
import { settledAlternative } from "../runtime/settledAlternative";
import { installOwnedRoute } from "../transport/requestInterception";

/** Distance from the inspector body's top edge to the target's top edge. */
export function bodyOffset(target: Locator) {
  return target.evaluate((element) => {
    const body = element.closest("[data-inspector-scroll-body]");
    if (!body) throw new Error("The target is outside the inspector body");
    return (
      element.getBoundingClientRect().top - body.getBoundingClientRect().top
    );
  });
}

/** The target stays within one CSS pixel of the offset it had. */
export async function expectBodyOffsetKept(target: Locator, offset: number) {
  await expect
    .poll(async () => Math.abs((await bodyOffset(target)) - offset))
    .toBeLessThanOrEqual(1);
}

/**
 * The element a reader sees at the usable body top, and its distance from
 * that top. Checks that late content keeps a reader's place compare the
 * distance before and after; the body's scroll offset may change.
 */
export async function readingPlace(body: Locator) {
  const anchor = await body.evaluateHandle((element) => {
    const box = element.getBoundingClientRect();
    const padding =
      Number.parseFloat(getComputedStyle(element).scrollPaddingBlockStart) || 0;
    const hit = element.ownerDocument.elementFromPoint(
      box.left + box.width / 2,
      box.top + padding + 2,
    );
    if (!(hit instanceof HTMLElement) || !element.contains(hit))
      throw new Error("No element at the usable inspector body top");
    return hit;
  });
  const measure = () =>
    anchor.evaluate((element) => {
      const body = element.closest<HTMLElement>("[data-inspector-scroll-body]");
      if (!body) throw new Error("The reading place left the inspector body");
      const padding =
        Number.parseFloat(getComputedStyle(body).scrollPaddingBlockStart) || 0;
      return (
        element.getBoundingClientRect().top -
        (body.getBoundingClientRect().top + padding)
      );
    });
  return { measure, offset: await measure() };
}

/** The focused element, wherever it is, keeps its offset and stays visible. */
export async function expectFocusedPlaceKept(page: Page, offset: number) {
  const focused = page.locator(":focus");
  await expectBodyOffsetKept(focused, offset);
  await expect
    .poll(() =>
      focused.evaluate((element) => {
        const body = element.closest("[data-inspector-scroll-body]");
        if (!body) return false;
        const box = body.getBoundingClientRect();
        const target = element.getBoundingClientRect();
        return target.top >= box.top - 1 && target.bottom <= box.bottom + 1;
      }),
    )
    .toBe(true);
}

/**
 * Requests matched by `matches` wait until `release` is called after each
 * `hold`. Each `hold` gates only the requests that start after it.
 */
export async function installHeldRequests(
  page: Page,
  matches: (url: URL) => boolean,
) {
  let release = () => {};
  let gate = Promise.resolve();
  await installOwnedRoute(page, matches, async (route) => {
    await gate;
    await route.continue().catch(() => undefined);
  });
  return {
    hold: () => {
      gate = new Promise<void>((resolve) => {
        release = resolve;
      });
    },
    release: () => release(),
  };
}

/** The section the chooser label or the current section button names. */
async function indicatedSection(inspector: Locator) {
  const chooser = inspector.getByRole("button", { name: /^Sections: /u });
  const current = inspector
    .getByRole("navigation", { name: "Inspector sections", exact: true })
    .locator('[aria-current="location"]');
  const shown = await settledAlternative(
    chooser,
    current,
    "responsive_presentation",
  );
  const label = await (shown === "primary" ? chooser : current).innerText();
  return label.trim().replace(/^Sections: /u, "");
}

/**
 * The section indicator agrees with what the body shows (Design §12.7): the
 * current section spans the usable body top, or the body is at its end with
 * the current heading in view. A body without overflow is not judged, since
 * explicit activation there keeps its destination while passive selection
 * would choose the first section. Returns a reason when they disagree.
 */
async function indicatorMismatch(inspector: Locator) {
  const name = await indicatedSection(inspector);
  return inspector
    .locator("[data-inspector-scroll-body]")
    .evaluate((body, current) => {
      if (body.scrollHeight <= body.clientHeight + 1) return null;
      const heading = [
        ...body.querySelectorAll<HTMLElement>(
          "[data-inspector-section-heading]",
        ),
      ].find((candidate) => candidate.textContent?.trim() === current);
      if (!heading) return `${current} is current but has no heading`;
      const section = heading.closest("section") ?? heading;
      const box = body.getBoundingClientRect();
      const padding =
        Number.parseFloat(getComputedStyle(body).scrollPaddingBlockStart) || 0;
      const top = box.top + padding;
      const span = section.getBoundingClientRect();
      if (span.top <= top + 1 && span.bottom > top + 1) return null;
      const end = body.scrollTop + body.clientHeight >= body.scrollHeight - 1;
      const title = heading.getBoundingClientRect();
      if (end && title.top >= box.top - 1 && title.bottom <= box.bottom + 1)
        return null;
      return `${current} is current but spans ${Math.round(
        span.top - top,
      )} to ${Math.round(span.bottom - top)} px from the usable body top`;
    }, name);
}

export async function expectSectionIndicatorMatchesBody(inspector: Locator) {
  await expect.poll(() => indicatorMismatch(inspector)).toBeNull();
}
