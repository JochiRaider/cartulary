import { expect, type Locator, type Page } from "@playwright/test";

/**
 * Reads an attribute once the element carries it. A read taken before the
 * attribute renders answers null, so the read waits for the attribute and
 * fails instead of substituting a default (H-13).
 */
export async function settledAttribute(
  locator: Locator,
  name: string,
): Promise<string> {
  await expect(locator).toHaveAttribute(name);
  const value = await locator.getAttribute(name);
  if (value === null)
    throw new Error(`the ${name} attribute was removed after it rendered`);
  return value;
}

/** Reads an element's text content, which every element has. */
export async function elementText(
  locator: Locator,
  options: { readonly timeout?: number } = {},
): Promise<string> {
  const text = await locator.textContent(options);
  if (text === null)
    throw new Error("the locator resolved to a node without text content");
  return text;
}

/**
 * Whether focus is on the target, or on or inside it, once the page has
 * rendered two more frames. An effect that moves focus after a key press runs
 * before the second frame, so the answer is the settled focus rather than a
 * focus in transition (H-13).
 */
export async function settledFocus(
  target: Locator,
  relation: "on" | "within",
): Promise<boolean> {
  return target.evaluate(async (element, within) => {
    await new Promise((resolve) =>
      requestAnimationFrame(() => requestAnimationFrame(resolve)),
    );
    return within
      ? element.contains(document.activeElement)
      : element === document.activeElement;
  }, relation === "within");
}

/**
 * Whether the settled focus is on or inside an element the selector matches,
 * read as settledFocus reads it.
 */
export async function settledFocusIn(
  page: Page,
  selector: string,
): Promise<boolean> {
  return page.evaluate(async (closest) => {
    await new Promise((resolve) =>
      requestAnimationFrame(() => requestAnimationFrame(resolve)),
    );
    return (document.activeElement?.closest(closest) ?? null) !== null;
  }, selector);
}
