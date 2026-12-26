import { workbookLayoutMetrics } from "@cartulary/ui-contracts";
import { expect, type Page } from "@playwright/test";

/** The responsive band of a width, by the layout metrics the shell reads. */
function bandOfWidth(widthCssPx: number) {
  const metrics = workbookLayoutMetrics(widthCssPx);
  if (widthCssPx >= metrics.baseMinWidthCssPx) return "base";
  if (widthCssPx >= metrics.narrowMinWidthCssPx) return "narrow_desktop";
  if (widthCssPx >= metrics.compactMinWidthCssPx) return "compact_desktop";
  return "below_supported_minimum";
}

/**
 * Waits until the page has laid out for its viewport. A viewport or zoom
 * change reaches the workbook shell in a later frame, and until then the page
 * shows the band it had: a step that asks which presentation is on show would
 * be answered for the old size, and a box read at once would be measured in
 * the old layout. The shell's top bar must state the band of the width the
 * test set, in the root's zoomed pixels. A page without the shell has no top
 * bar and waits for nothing.
 */
export async function bandOfViewportSettles(page: Page) {
  const viewport = page.viewportSize();
  if (!viewport) throw new Error("A responsive step needs a fixed viewport");
  const zoom = await page.evaluate(() => {
    const root = document.documentElement;
    const value = root.style.zoom || getComputedStyle(root).zoom;
    const parsed = Number.parseFloat(value);
    if (!Number.isFinite(parsed) || parsed <= 0) return 1;
    return value.trim().endsWith("%") ? parsed / 100 : parsed;
  });
  const width = viewport.width / zoom;
  const band = bandOfWidth(width);
  await expect
    .poll(
      () =>
        page.evaluate(
          (band) =>
            Array.from(
              document.querySelectorAll<HTMLElement>(
                "[data-workbook-block-mode][data-workbook-responsive-band]",
              ),
              (element) => element.dataset.workbookResponsiveBand,
            ).filter((stated) => stated !== band),
          band,
        ),
      { message: `the shell states the ${band} band of its ${width} px width` },
    )
    .toEqual([]);
}

/** Sets the viewport and waits until the page has laid out for it. */
export async function viewportSettlesAt(
  page: Page,
  size: { width: number; height: number },
) {
  await page.setViewportSize(size);
  await bandOfViewportSettles(page);
}
