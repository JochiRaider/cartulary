import { workbookLayoutMetrics } from "@cartulary/ui-contracts";
import { expect, type Page } from "@playwright/test";

type ViewportSize = { readonly height: number; readonly width: number };

/** What the shell states of a size, by the layout metrics the shell reads. */
function shellLayoutOf({ height, width }: ViewportSize) {
  const metrics = workbookLayoutMetrics(width);
  const band =
    width >= metrics.baseMinWidthCssPx
      ? "base"
      : width >= metrics.narrowMinWidthCssPx
        ? "narrow_desktop"
        : width >= metrics.compactMinWidthCssPx
          ? "compact_desktop"
          : "below_supported_minimum";
  const mode =
    height >= metrics.baseMinHeightCssPx
      ? "base_height"
      : height >= metrics.compactMinHeightCssPx
        ? "compact_height"
        : "short_height";
  return { band, mode };
}

/**
 * Resolves once the browser has drawn two frames. The wait is Playwright's
 * own, which holds the root element still from one frame to the next: a test
 * may hold the page's clock, and requestAnimationFrame stops with that clock.
 */
async function twoFramesAreDrawn(page: Page) {
  const root = await page.locator(":root").elementHandle();
  if (!root) throw new Error("The page has no root element");
  try {
    await root.waitForElementState("stable");
  } finally {
    await root.dispose();
  }
}

/**
 * Waits until the page has laid out for its viewport. A change of viewport or
 * zoom reaches the workbook shell in a later frame, and until then the page
 * shows the layout it had: a step that asks which presentation is on show
 * would be answered for the old size, and a box read at once would be
 * measured in the old layout.
 *
 * Three things hold when it returns. The window has the size the test set.
 * The shell states the band of that width and the mode of that height, in the
 * root's zoomed pixels; a page without the shell states nothing. Two frames
 * have been drawn since, for the parts that measure themselves after the
 * shell has drawn.
 */
export async function viewportLayoutSettles(page: Page) {
  const viewport = page.viewportSize();
  if (!viewport) throw new Error("A responsive step needs a fixed viewport");
  await expect
    .poll(
      async () => {
        const { shells, window, zoom } = await page.evaluate(() => {
          const root = document.documentElement;
          const value = root.style.zoom || getComputedStyle(root).zoom;
          const parsed = Number.parseFloat(value);
          const zoomed = Number.isFinite(parsed) && parsed > 0;
          return {
            shells: Array.from(
              document.querySelectorAll<HTMLElement>(
                "[data-workbook-block-mode][data-workbook-responsive-band]",
              ),
              ({ dataset }) => ({
                band: dataset.workbookResponsiveBand,
                mode: dataset.workbookBlockMode,
              }),
            ),
            window: {
              height: globalThis.innerHeight,
              width: globalThis.innerWidth,
            },
            zoom: !zoomed
              ? 1
              : value.trim().endsWith("%")
                ? parsed / 100
                : parsed,
          };
        });
        const { band, mode } = shellLayoutOf({
          height: viewport.height / zoom,
          width: viewport.width / zoom,
        });
        return {
          staleShells: shells.filter(
            (shell) => shell.band !== band || shell.mode !== mode,
          ),
          window,
        };
      },
      {
        intervals: [20, 50, 100, 250],
        message: `the page has laid out for its ${viewport.width} × ${viewport.height} px window`,
      },
    )
    .toEqual({ staleShells: [], window: viewport });
  await twoFramesAreDrawn(page);
}

/**
 * Sets the viewport and returns once the page has laid out for it. The page
 * must have arrived: a popup is waited for before its size is set. Every
 * change of size goes through here: the frontend boundary lint refuses
 * setViewportSize anywhere else in the browser suites.
 */
export async function viewportSettlesAt(page: Page, size: ViewportSize) {
  await page.setViewportSize(size);
  await viewportLayoutSettles(page);
}
