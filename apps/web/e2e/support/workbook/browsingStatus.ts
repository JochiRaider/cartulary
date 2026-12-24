import { expect, type Locator } from "@playwright/test";

/**
 * The facts the browsing strip states about the grid's rows, as attributes of
 * its status element. Tests read these; the sentence beside them is wording
 * for the analyst and has its own unit assertion.
 */
export type BrowsingStatus = {
  /** Rows in the grid. */
  readonly rows?: number;
  /**
   * Whether rows beyond these exist, and how the analyst reaches them. The
   * strip states it only once no read is in flight, so expecting one also
   * waits for the read to settle.
   */
  readonly continuation?: "more" | "refresh" | "end";
  /** The read in flight, if any. */
  readonly pending?: "retry" | "refresh" | "more" | "earlier" | "load";
};

/** `group` is the "Workbook browsing" group, or any locator that holds it. */
export function browsingStatus(group: Locator): Locator {
  return group.locator("[data-browsing-status]");
}

export async function expectBrowsingStatus(
  group: Locator,
  expected: BrowsingStatus,
): Promise<void> {
  const fact = (name: string, value: string | number | undefined) =>
    value === undefined ? "" : `[data-browsing-${name}="${value}"]`;
  // One selector, so the facts are read together from one state of the strip.
  const selector = `[data-browsing-status]${fact("rows", expected.rows)}${fact("continuation", expected.continuation)}${fact("pending", expected.pending)}`;
  await expect(
    group.locator(selector),
    `browsing status ${JSON.stringify(expected)}`,
  ).toHaveCount(1);
}

/** The number of rows the strip reports. */
export async function browsingRowCount(group: Locator): Promise<number> {
  const status = browsingStatus(group);
  await expect(status).toHaveAttribute("data-browsing-rows", /^\d+$/);
  return Number(await status.getAttribute("data-browsing-rows"));
}
