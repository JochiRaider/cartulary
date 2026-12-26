import {
  cartularyReportBuilderTypingContract as contract,
  reportBuilderBlockTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import { readCurrentSession } from "../support/auth/sessions";
import {
  prepareReportDeckSnapshot,
  reportDeckAccount,
  typedSlide,
} from "../support/performance/reportDeckSnapshot";
import {
  openDeck,
  openReportBuilder,
  selectSlide,
  slideOnCanvas,
} from "../support/reportBuilder/builder";
import { webBase } from "../support/runtime/configuration";
import { expect, test } from "./fixtures";
import {
  attachTypingObservation,
  measureTypingPaint,
  type TypingSample,
} from "./reportBuilderTypingTimingSupport";

test.use({ runtimeErrors: "reject" });

test.use({ trace: "off", screenshot: "off", video: "off" });
test.describe.configure({ mode: "serial", timeout: 5 * 60 * 1000 });
test("measures typing acknowledgment in slide 30 of a 60-slide deck within AC-693", async ({
  browserScope,
  sessionTracker,
}, info) => {
  expect(info.retry).toBe(0);
  const context = await browserScope.newContext({
    viewport: {
      width: contract.viewport.width,
      height: contract.viewport.height,
    },
    deviceScaleFactor: contract.viewport.device_scale_factor,
  });
  const page = await context.newPage();
  const samples: TypingSample[] = [];
  let attached = false;
  try {
    await page.goto(webBase);
    await sessionTracker.loginProvisionedUser(page, {
      ...reportDeckAccount(),
      createdBy: "Report builder measurement",
      purpose: "foreground analyst",
    });
    const snapshot = await prepareReportDeckSnapshot(page);
    const session = await readCurrentSession(page);
    expect(session.is_deployment_admin).toBe(false);
    expect(session.memberships).toEqual([
      {
        incident_id: snapshot.incidentId,
        role: contract.workload.foreground_role,
      },
    ]);
    await page.goto(`${webBase}/?incident_id=${snapshot.incidentId}`);
    await openReportBuilder(page);
    await openDeck(page, snapshot.compositionId);
    await selectSlide(page, typedSlide.slideId);
    // The deck fonts and the slide's diagram are drawn before any key.
    await expect(slideOnCanvas(page)).toHaveAttribute(
      "data-slide-state",
      "drawn",
    );
    await page.evaluate(() => document.fonts.ready.then(() => undefined));
    await page
      .getByTestId(reportBuilderBlockTestId(typedSlide.textBlockId, "select"))
      .click();
    const editor = page.getByTestId(reportBuilderTestId("canvas-text-editor"));
    await expect(editor).toBeFocused();
    await expect(editor).toHaveValue(snapshot.initialText);
    await editor.press("Control+End");
    let text = snapshot.initialText;
    for (
      let index = 0;
      index < contract.warmup_passes + contract.measured_samples;
      index++
    ) {
      const total = await measureTypingPaint(page, text);
      text = `${text}${contract.initiating_key}`;
      samples.push({
        sample_index: index,
        warmup: index < contract.warmup_passes,
        total_ms: total,
      });
    }
    const observation = await attachTypingObservation(info, samples);
    attached = true;
    expect(observation.outcome).toBe("passed");
    expect(observation.statistics.p95_ms).toBeLessThanOrEqual(
      contract.threshold_ms,
    );
  } catch (error) {
    if (!attached)
      await attachTypingObservation(
        info,
        samples,
        error instanceof Error ? error.message : String(error),
      );
    throw error;
  }
});
