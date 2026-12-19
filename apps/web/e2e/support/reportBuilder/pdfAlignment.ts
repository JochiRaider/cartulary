import assert from "node:assert/strict";
import { expect, type TestInfo } from "@playwright/test";
import { measureAlignment, slideHeight, slideWidth } from "./measureAlignment";

export interface StoryFrame {
  slide: string;
  step: number;
  last: boolean;
  text: string;
  png: Buffer | null;
}

// Only E-5 needs the local WASM and PNG readers. Never navigate to a PDF,
// consult a host viewer or send the exported bytes outside the test worker.
export async function checkPdfAlignment(
  info: TestInfo,
  deck: string,
  mode: "steps" | "slides",
  pdf: Buffer,
  frames: readonly StoryFrame[],
) {
  const { PDFiumLibrary } = await import("@hyzyla/pdfium");
  const { default: sharp } = await import("sharp");
  const library = await PDFiumLibrary.init();
  try {
    const document = await library.loadDocument(pdf);
    try {
      assert.equal(document.getPageCount(), frames.length);
      for (const [index, frame] of frames.entries()) {
        const id = `${deck}-${mode}-${frame.slide}-${frame.step}`;
        assert(frame.png, id);
        const page = document.getPage(index);
        // Check the original page box before allocating its bitmap. Never
        // fit a wrong-sized PDF to the screenshot or re-register the images.
        const scale = 96 / 72; // CSS pixels per inch / PDF points per inch
        assert.deepEqual(
          page.getOriginalSize(),
          {
            originalWidth: slideWidth / scale,
            originalHeight: slideHeight / scale,
          },
          id,
        );
        const { width, height, data } = await page.render({ scale });
        page.close();
        assert.deepEqual([width, height], [slideWidth, slideHeight], id);
        const live = await sharp(frame.png)
          .ensureAlpha()
          .raw()
          .toBuffer({ resolveWithObject: true });
        assert.deepEqual(
          [live.info.width, live.info.height],
          [width, height],
          id,
        );
        const result = measureAlignment(live.data, data);
        const details = JSON.stringify(result);
        await info.attach("alignment-" + id, {
          body: details,
          contentType: "application/json",
        });
        expect
          .soft(
            result,
            `${id} page ${index + 1} failed the 1 CSS px alignment check. ${details}`,
          )
          .toMatchObject({ aligned: true });
      }
    } finally {
      document.destroy();
    }
  } finally {
    library.destroy();
  }
}
