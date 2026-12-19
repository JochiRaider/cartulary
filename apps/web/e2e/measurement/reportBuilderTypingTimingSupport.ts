import { createHash } from "node:crypto";
import {
  cartularyReportBuilderTypingContract as contract,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import type { Page, TestInfo } from "@playwright/test";
import { reportDeckProfileId } from "../support/performance/reportDeckSnapshot";

export type TypingSample = {
  sample_index: number;
  warmup: boolean;
  total_ms: number;
};

type TypingPaint = { acceptedAt: number; secondFrameAt: number };

/**
 * Starts watching for one typed "x" before the key is pressed. The watch
 * waits for the editor's accepted-input mark, then for two consecutive frames
 * in which the same canvas editor, focused with its caret at the end, holds
 * `expected` and lies inside the slide's frame on the canvas, the owning
 * viewport; it marks the second frame.
 */
function watchTypingPaint(page: Page, expected: string): Promise<TypingPaint> {
  return page.evaluate(
    ({ editorTestId, slideTestId, startMark, stopMark, expected, frames }) => {
      performance.clearMarks(startMark);
      performance.clearMarks(stopMark);
      return new Promise<TypingPaint>((resolve, reject) => {
        const deadline = performance.now() + 5_000;
        const byTestId = (id: string) =>
          Array.from(document.querySelectorAll("[data-testid]")).find(
            (element) => element.getAttribute("data-testid") === id,
          ) ?? null;
        let prior: Element | null = null;
        let consecutive = 0;
        let last = "not_observed";
        const shown = (editor: HTMLTextAreaElement, slide: Element) => {
          const box = editor.getBoundingClientRect();
          const owning = slide.getBoundingClientRect();
          const style = getComputedStyle(editor);
          return (
            style.display !== "none" &&
            style.visibility !== "hidden" &&
            Number.parseFloat(style.opacity || "1") > 0 &&
            box.width > 0 &&
            box.height > 0 &&
            box.left >= owning.left - 1 &&
            box.right <= owning.right + 1 &&
            box.top >= owning.top - 1 &&
            box.bottom <= owning.bottom + 1
          );
        };
        const tick = () => {
          const start = performance.getEntriesByName(startMark, "mark").at(-1);
          const editor = byTestId(editorTestId);
          const slide = byTestId(slideTestId)?.parentElement ?? null;
          const ready =
            start !== undefined &&
            editor instanceof HTMLTextAreaElement &&
            slide !== null &&
            editor.isConnected &&
            document.activeElement === editor &&
            editor.value === expected &&
            editor.selectionStart === expected.length &&
            editor.selectionEnd === expected.length &&
            shown(editor, slide);
          last = JSON.stringify({
            accepted_mark: start !== undefined,
            editor_present: editor instanceof HTMLTextAreaElement,
            focused: editor !== null && document.activeElement === editor,
            expected_value:
              editor instanceof HTMLTextAreaElement &&
              editor.value === expected,
          });
          if (ready) {
            consecutive = editor === prior ? consecutive + 1 : 1;
            prior = editor;
            if (consecutive >= frames) {
              const secondFrameAt = performance.now();
              performance.mark(stopMark);
              resolve({ acceptedAt: start.startTime, secondFrameAt });
              return;
            }
          } else {
            consecutive = 0;
            prior = null;
          }
          if (performance.now() > deadline) {
            reject(new Error(`typed x never painted; qualification=${last}`));
            return;
          }
          requestAnimationFrame(tick);
        };
        requestAnimationFrame(tick);
      });
    },
    {
      editorTestId: reportBuilderTestId("canvas-text-editor"),
      slideTestId: reportBuilderTestId("canvas-slide"),
      startMark: contract.start_mark,
      stopMark: contract.stop_mark,
      expected,
      frames: contract.workload.consecutive_frames,
    },
  );
}

/** Types one "x" at the end of the editor holding `prior` and times it. */
export async function measureTypingPaint(
  page: Page,
  prior: string,
): Promise<number> {
  const expected = `${prior}${contract.initiating_key}`;
  const watched = watchTypingPaint(page, expected);
  // The watch clears the last key's marks as it starts; one frame later it
  // is watching, so the key cannot be missed.
  await page.evaluate(
    () => new Promise((resolve) => requestAnimationFrame(resolve)),
  );
  await page.keyboard.press(contract.initiating_key);
  const paint = await watched;
  return paint.secondFrameAt - paint.acceptedAt;
}

function canonicalJSON(value: unknown): string {
  if (Array.isArray(value)) return `[${value.map(canonicalJSON).join(",")}]`;
  if (value !== null && typeof value === "object")
    return `{${Object.entries(value)
      .sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0))
      .map(([key, entry]) => `${JSON.stringify(key)}:${canonicalJSON(entry)}`)
      .join(",")}}`;
  return JSON.stringify(value);
}

export function reportDeckFixtureDigest() {
  return `sha256:${createHash("sha256").update(canonicalJSON(contract.fixture)).digest("hex")}`;
}

/** Attaches the AC-693 observation; only a complete quiet run can pass. */
export async function attachTypingObservation(
  info: TestInfo,
  samples: TypingSample[],
  failure?: string,
) {
  const values = samples
    .filter((sample) => !sample.warmup)
    .map((sample) => sample.total_ms)
    .sort((a, b) => a - b);
  const complete =
    samples.length === contract.warmup_passes + contract.measured_samples &&
    values.length === contract.measured_samples &&
    !failure;
  const p50 = values.length ? values[Math.ceil(values.length * 0.5) - 1] : null;
  const p95 = values.length
    ? values[Math.ceil((values.length * contract.percentile) / 100) - 1]
    : null;
  const quiet =
    process.env.CARTULARY_BROWSER_RESOURCE_PROFILE_ID ===
    "browser_measurement_quiet";
  const outcome = !quiet
    ? "environment_not_qualified"
    : !complete
      ? "incomplete"
      : p95 !== null && p95 !== undefined && p95 <= contract.threshold_ms
        ? "passed"
        : "threshold_failed";
  const observation = {
    schema_id: "cartulary.frontend_measurement_observation.v4",
    fixture_profile_id: reportDeckProfileId,
    criterion_id: contract.criterion_id,
    predicate_id: contract.predicate_id,
    fixture_id: contract.fixture.fixture_id,
    fixture_digest: reportDeckFixtureDigest(),
    measurement_policy_id: contract.measurement_policy_id,
    threshold_ms: contract.threshold_ms,
    warmup_samples: samples.filter((sample) => sample.warmup).length,
    measured_samples: values.length,
    statistics: {
      kind: "percentile",
      percentile: contract.percentile,
      p50_ms: p50,
      p95_ms: p95,
    },
    outcome,
    traffic: {
      counts: [
        {
          fact_id: "analyst_sessions",
          value: contract.fixture.analyst_sessions,
        },
        {
          fact_id: "background_sessions",
          value: contract.fixture.background_sessions,
        },
      ],
      rates: [],
      conditions: [],
    },
    samples: samples.map(({ sample_index, warmup, total_ms }) => ({
      sample_index,
      warmup,
      total_ms,
      stages_ms: [{ fact_id: "accepted_to_visible_paint", value: total_ms }],
    })),
    predicate_evidence: null,
    ...(failure ? { failure_reason: failure.slice(0, 512) } : {}),
  };
  await info.attach(
    `cartulary.frontend_measurement_observation.v4.${contract.predicate_id}`,
    {
      body: Buffer.from(JSON.stringify(observation)),
      contentType: "application/json",
    },
  );
  return observation;
}
