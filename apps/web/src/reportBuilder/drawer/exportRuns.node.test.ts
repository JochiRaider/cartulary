import { describe, expect, it, vi } from "vitest";
import type { CommonJobResource } from "../../services/commonJobContract";
import type { ReportCompositionClient } from "../../services/reportCompositionClient";
import { ExportRecovery } from "../exportRecovery";
import { manualClock } from "../model/deckModelTestSupport";
import {
  ExportRuns,
  type ExportRunsOptions,
  type ExportSlide,
  exportFailureMessage,
  exportPollInterval,
} from "./exportRuns";

const incidentId = "10000000-0000-4000-8000-000000000001";
const compositionId = "70000000-0000-4000-8000-000000000001";
const exportId = "80000000-0000-4000-8000-000000000001";
const jobId = "90000000-0000-4000-8000-000000000001";
const userId = "40000000-0000-4000-8000-000000000001";

const slides: readonly ExportSlide[] = [
  { slideId: "s1", title: "Overview" },
  { slideId: "s2", title: "" },
  { slideId: "s3", title: "Lateral movement" },
];

function job(
  status: CommonJobResource["status"],
  overrides: Partial<CommonJobResource> = {},
): CommonJobResource {
  const terminal = ["succeeded", "failed", "canceled"].includes(status);
  return {
    job_id: jobId,
    scope: { kind: "incident", incident_id: incidentId },
    status,
    status_route: `/api/v1/jobs/${jobId}`,
    cancelable: status === "queued" || status === "running",
    submitted_by_user_id: userId,
    submitted_at: "2026-12-17T00:00:00Z",
    updated_at: "2026-12-17T00:00:05Z",
    started_at: status === "queued" ? null : "2026-12-17T00:00:01Z",
    finished_at: terminal ? "2026-12-17T00:00:05Z" : null,
    retained_until: terminal ? "2026-12-24T00:00:05Z" : null,
    progress: { completed: 0, total: 3 },
    result_summary: null,
    error_summary: null,
    ...overrides,
  } as CommonJobResource;
}

const ok = <T>(payload: T, status = 200) =>
  ({ ok: true, status, payload }) as const;
const refusal = (status: number, code: string, details: object = {}) =>
  ({
    ok: false,
    status,
    payload: {
      error: { status, code, message: code, retryable: false, details },
    },
  }) as const;

function harness(
  answers: { start?: unknown[]; read?: unknown[]; cancel?: unknown[] } = {},
) {
  const { clock, advance } = manualClock();
  const answer = (queue: unknown[] | undefined) => async () => {
    const next = queue?.shift();
    if (next instanceof Error) throw next;
    return next;
  };
  const client = {
    startExport: vi.fn(answer(answers.start)),
    readExportJob: vi.fn(answer(answers.read)),
    cancelExportJob: vi.fn(answer(answers.cancel)),
  } as unknown as Pick<
    ReportCompositionClient,
    "startExport" | "readExportJob" | "cancelExportJob"
  > & {
    startExport: ReturnType<typeof vi.fn>;
    readExportJob: ReturnType<typeof vi.fn>;
    cancelExportJob: ReturnType<typeof vi.fn>;
  };
  let txn = 0;
  const options: ExportRunsOptions = {
    client,
    incidentId,
    accountId: userId,
    admissions: new ExportRecovery().requests(userId, incidentId),
    announce: vi.fn(),
    clock,
    transactionId: () => `txn-${++txn}`,
  };
  const runs = new ExportRuns(options);
  const start = (pages: "slides" | "steps" = "slides") =>
    runs.start(compositionId, { baseDraftVersion: 7, pages, slides });
  return { runs, client, options, advance, start };
}

describe("Report builder export runs", () => {
  it("parks retries and polling across suspension and resumes only permitted work", async () => {
    for (const denial of [
      refusal(401, "session_required"),
      refusal(409, "credential_bootstrap_rejected"),
    ]) {
      const active = harness({
        start: [ok(job("running"), 202)],
        read: [
          denial,
          ok(
            job("succeeded", {
              progress: { completed: 3, total: 3 },
              result_summary: {
                code: "composition_exported",
                message: "Ready",
                resource_refs: [
                  {
                    kind: "composition_export",
                    id: exportId,
                    route:
                      "/api/v1/incidents/" +
                      incidentId +
                      "/report-compositions/" +
                      compositionId +
                      "/exports/" +
                      exportId,
                  },
                ],
              },
            }),
          ),
        ],
      });
      active.start();
      await active.advance(exportPollInterval);
      active.runs.setAccess(true, false);
      await active.advance(5000);
      expect(active.runs.get(compositionId)?.phase).toBe("running");
      expect(active.client.readExportJob).toHaveBeenCalledOnce();
      active.runs.setAccess(false, false);
      await active.advance(exportPollInterval);
      expect(active.client.readExportJob).toHaveBeenLastCalledWith(
        jobId,
        expect.any(AbortSignal),
      );
      expect(active.runs.get(compositionId)).toMatchObject({
        phase: "ready",
        exportId,
      });
      expect(active.client.startExport).toHaveBeenCalledOnce();
      active.runs.dispose();
    }
    const { runs, client, start, advance } = harness({
      start: [new Error("lost"), ok(job("queued"), 202)],
      read: [ok(job("running"))],
    });
    runs.setAccess(true, true);
    start();
    expect(client.startExport).not.toHaveBeenCalled();
    runs.setAccess(false, true);
    start();
    await advance(0);
    runs.setAccess(true, true);
    await advance(5000);
    runs.setAccess(false, false);
    expect(client.startExport).toHaveBeenCalledTimes(1);
    runs.setAccess(false, true);
    await advance(0);
    expect(client.startExport).toHaveBeenCalledTimes(2);
    expect(client.startExport.mock.calls[1]?.[2]).toBe(
      client.startExport.mock.calls[0]?.[2],
    );
    runs.setAccess(true, true);
    await advance(5000);
    runs.cancel(compositionId);
    expect(client.readExportJob).not.toHaveBeenCalled();
    runs.setAccess(false, false);
    runs.cancel(compositionId);
    expect(client.cancelExportJob).not.toHaveBeenCalled();
    expect(client.readExportJob).toHaveBeenCalledOnce();
    await advance(0);
    runs.setAccess(true, false);
    await advance(5000);
    runs.dispose();
    runs.setAccess(false, true);
    expect(client.readExportJob).toHaveBeenCalledOnce();
  });
  it("starts from the saved draft, follows slides drawn every second and ends ready with its export", async () => {
    const { runs, client, options, advance, start } = harness({
      start: [ok(job("queued"), 202)],
      read: [
        ok(job("running", { progress: { completed: 1, total: 3 } })),
        ok(job("running", { progress: { completed: 3, total: 3 } })),
        ok(
          job("succeeded", {
            progress: { completed: 3, total: 3 },
            result_summary: {
              code: "composition_exported",
              message: "Exported",
              resource_refs: [
                {
                  kind: "composition_export",
                  id: exportId,
                  route:
                    "/api/v1/incidents/" +
                    incidentId +
                    "/report-compositions/" +
                    compositionId +
                    "/exports/" +
                    exportId,
                },
              ],
            },
          }),
        ),
      ],
    });
    const seen: unknown[] = [];
    runs.subscribe(() => seen.push(runs.get(compositionId)));
    start("steps");
    expect(runs.get(compositionId)).toEqual({
      phase: "starting",
      pages: "steps",
    });
    await advance(0);
    expect(client.startExport).toHaveBeenCalledWith(
      incidentId,
      compositionId,
      { client_txn_id: "txn-1", base_draft_version: 7, pages: "steps" },
      expect.any(AbortSignal),
    );
    expect(options.announce).toHaveBeenCalledWith("Export started");
    expect(runs.get(compositionId)).toEqual({
      phase: "running",
      pages: "steps",
      completed: 0,
      total: 3,
      cancelable: true,
      canceling: false,
    });
    expect(client.readExportJob).not.toHaveBeenCalled();
    await advance(exportPollInterval);
    expect(client.readExportJob).toHaveBeenCalledWith(
      jobId,
      expect.any(AbortSignal),
    );
    expect(runs.get(compositionId)).toMatchObject({ completed: 1, total: 3 });
    await advance(exportPollInterval * 2);
    expect(runs.get(compositionId)).toEqual({
      phase: "ready",
      pages: "steps",
      exportId,
    });
    expect(options.announce).toHaveBeenLastCalledWith("Export ready");
    expect(seen.map((run) => (run as { phase: string }).phase)).toEqual([
      "starting",
      "running",
      "running",
      "running",
      "ready",
    ]);
    // A finished run reads nothing more.
    await advance(exportPollInterval * 5);
    expect(client.readExportJob).toHaveBeenCalledTimes(3);
  });

  it("names the failing slide's number, title and the owner's reason", async () => {
    const failed = (details: Record<string, unknown>) =>
      ok(
        job("failed", {
          error_summary: {
            code: "composition_export_failed",
            message: "failed",
            retryable: false,
            details,
          },
        }),
      );
    const { runs, options, advance, start } = harness({
      start: [ok(job("queued"), 202)],
      read: [
        failed({
          reason_code: "diagram_unparsable",
          slide_number: 3,
          slide_id: "s3",
          block_id: "b1",
        }),
      ],
    });
    start();
    await advance(exportPollInterval);
    const message = "Slide 3, “Lateral movement”: The diagram does not parse.";
    expect(runs.get(compositionId)).toEqual({ phase: "failed", message });
    expect(options.announce).toHaveBeenLastCalledWith(message);

    const summary = (details: Record<string, unknown>) => ({
      code: "composition_export_failed",
      message: "failed",
      retryable: false,
      details,
    });
    expect(
      exportFailureMessage(
        summary({
          reason_code: "diagram_layout_failed",
          slide_number: 3,
          slide_id: "s3",
          block_id: "b1",
        }),
        slides,
      ),
    ).toBe("Slide 3, “Lateral movement”: The diagram could not be laid out.");
    expect(
      exportFailureMessage(
        summary({
          reason_code: "image_unavailable",
          image_reason: "evidence_quarantined",
          slide_number: 2,
          slide_id: "s2",
        }),
        slides,
      ),
    ).toBe("Slide 2, Untitled slide: The evidence is quarantined.");
    expect(
      exportFailureMessage(
        summary({
          reason_code: "diagram_construct_refused",
          construct: "click",
          slide_number: 1,
          slide_id: "gone",
        }),
        slides,
      ),
    ).toBe(
      "Slide 1, “Overview”: The diagram uses click, which slides do not draw.",
    );
    expect(
      exportFailureMessage(
        summary({ reason_code: "export_too_large" }),
        slides,
      ),
    ).toBe("The PDF would be larger than an export may be.");
    expect(
      exportFailureMessage(
        {
          code: "job_runtime_failed",
          message: "x",
          retryable: false,
          details: {},
        },
        slides,
      ),
    ).toBe("The export failed.");
  });

  it("recovers a lost export with the exact request after exhaustion denial and reader recovery", async () => {
    const tab = new ExportRecovery();
    const first = harness({
      start: [new Error("lost"), ok(job("queued"), 202)],
    });
    const opts = {
      ...first.options,
      admissions: tab.requests(userId, incidentId),
    };
    const detached = new ExportRuns(opts);
    detached.start(compositionId, {
      baseDraftVersion: 3,
      pages: "steps",
      slides,
    });
    await first.advance(0);
    detached.dispose();
    expect(tab.requests("other", incidentId).size).toBe(0);
    expect(tab.requests(userId, "other").size).toBe(0);
    const attached = new ExportRuns({
      ...opts,
      admissions: tab.requests(userId, incidentId),
    });
    expect(attached.get(compositionId)?.phase).toBe("uncertain");
    attached.recover(compositionId);
    await first.advance(0);
    expect(first.client.startExport.mock.calls[1]?.[2]).toBe(
      first.client.startExport.mock.calls[0]?.[2],
    );
    expect(attached.get(compositionId)?.phase).toBe("running");
    expect(tab.requests(userId, incidentId).size).toBe(0);
    attached.dispose();
    const pending = {
      client_txn_id: "lost",
      base_draft_version: 10,
      pages: "slides",
    } as const;
    tab.requests(userId, incidentId).set(compositionId, pending);
    tab.reconcile(userId, [{ incident_id: incidentId }]);
    expect(tab.requests(userId, incidentId).get(compositionId)).toBe(pending);
    tab.reconcile(userId, []);
    expect(tab.requests(userId, incidentId).size).toBe(0);
    tab.requests(userId, incidentId).set(compositionId, pending);
    tab.reconcile("replacement", [{ incident_id: incidentId }]);
    expect(tab.requests(userId, incidentId).size).toBe(0);
    tab.requests(userId, incidentId).set(compositionId, pending);
    tab.clear();
    expect(tab.requests(userId, incidentId).size).toBe(0);
    for (const interruption of [
      refusal(401, "session_required"),
      refusal(409, "credential_bootstrap_rejected"),
      refusal(404, "incident_not_found"),
      new Error("lost again"),
    ]) {
      const h = harness({
        start: [
          new Error("committed but lost"),
          refusal(503, "service_unavailable"),
          interruption,
          ok(job("running"), 202),
        ],
      });
      h.start("steps");
      await h.advance(5000);
      expect(h.runs.get(compositionId)).toMatchObject({
        phase: "uncertain",
        pages: "steps",
      });
      h.runs.setAccess(true, false);
      h.runs.recover(compositionId);
      h.runs.setAccess(false, false);
      h.runs.recover(compositionId);
      await h.advance(5000);
      expect(h.client.startExport).toHaveBeenCalledTimes(3);
      h.runs.setAccess(false, true);
      h.start("slides");
      h.runs.recover(compositionId);
      h.runs.recover(compositionId);
      await h.advance(0);
      expect(h.client.startExport).toHaveBeenCalledTimes(4);
      for (const call of h.client.startExport.mock.calls)
        expect(call[2]).toEqual({
          client_txn_id: "txn-1",
          pages: "steps",
          base_draft_version: 7,
        });
      expect(h.runs.get(compositionId)).toMatchObject({ phase: "running" });
      h.runs.dispose();
    }
  });

  it("accepts cancellation receipts before stale polls and rejects inconsistent answers", async () => {
    for (const terminal of [
      job("cancel_requested"),
      job("canceled", {
        result_summary: { code: "job_canceled", message: "Canceled" },
      }),
      job("failed", {
        error_summary: {
          code: "composition_export_failed",
          message: "Failed",
          retryable: false,
        },
      }),
      job("succeeded", {
        progress: { completed: 3, total: 3 },
        result_summary: {
          code: "composition_exported",
          message: "Ready",
          resource_refs: [
            {
              kind: "composition_export",
              id: exportId,
              route:
                "/api/v1/incidents/" +
                incidentId +
                "/report-compositions/" +
                compositionId +
                "/exports/" +
                exportId,
            },
          ],
        },
      }),
    ]) {
      let finish!: (value: unknown) => void;
      const h = harness({
        start: [ok(job("running"), 202)],
        read: [
          new Promise((resolve) => {
            finish = resolve;
          }),
          new Error("lost"),
        ],
        cancel: [ok(terminal)],
      });
      h.start();
      await h.advance(exportPollInterval);
      h.runs.cancel(compositionId);
      await h.advance(0);
      const expected =
        terminal.status === "cancel_requested"
          ? { phase: "running", cancelable: false, canceling: true }
          : {
              phase:
                terminal.status === "succeeded" ? "ready" : terminal.status,
            };
      expect(h.runs.get(compositionId)).toMatchObject(expected);
      finish(ok(job("running")));
      await h.advance(exportPollInterval);
      expect(h.runs.get(compositionId)).toMatchObject(expected);
      if (terminal.status !== "cancel_requested")
        expect(h.client.readExportJob).toHaveBeenCalledOnce();
      h.runs.dispose();
    }
    for (const invalid of [
      job("running"),
      job("cancel_requested", { job_id: "foreign" }),
      job("cancel_requested", { cancelable: true }),
    ]) {
      const h = harness({
        start: [ok(job("running"), 202)],
        cancel: [ok(invalid)],
        read: [ok(job("running"))],
      });
      h.start();
      await h.advance(0);
      h.runs.cancel(compositionId);
      await h.advance(0);
      expect(h.runs.get(compositionId)).toMatchObject({
        phase: "running",
        cancelable: false,
        cancelProblem: expect.any(String),
      });
      await h.advance(exportPollInterval);
      expect(h.runs.get(compositionId)).toMatchObject({
        phase: "running",
        cancelable: true,
      });
      h.runs.dispose();
    }
  });

  it("sends a lost start again under one transaction, gives up after three tries and explains refusals", async () => {
    const lost = harness({
      start: [
        new TypeError("network"),
        refusal(503, "service_unavailable"),
        refusal(503, "service_unavailable"),
      ],
    });
    lost.start();
    await lost.advance(0);
    await lost.advance(exportPollInterval * 4);
    expect(lost.client.startExport).toHaveBeenCalledTimes(3);
    const sent = lost.client.startExport.mock.calls.map(
      (call: unknown[]) => (call[2] as { client_txn_id: string }).client_txn_id,
    );
    expect(sent).toEqual(["txn-1", "txn-1", "txn-1"]);
    expect(lost.runs.get(compositionId)).toEqual({
      phase: "uncertain",
      pages: "slides",
      message: expect.stringContaining("temporarily unavailable"),
    });

    const limit = harness({
      start: [
        refusal(409, "conflict", { code: "composition_export_limit_exceeded" }),
      ],
    });
    limit.start();
    await limit.advance(0);
    expect(limit.runs.get(compositionId)).toEqual({
      phase: "failed",
      message:
        "Four exports are already running in this incident. Try again when one finishes.",
    });

    const full = harness({
      start: [
        refusal(409, "conflict", {
          code: "composition_export_storage_exceeded",
        }),
      ],
    });
    full.start();
    await full.advance(0);
    expect(full.runs.get(compositionId)).toEqual({
      phase: "failed",
      message:
        "This incident's exports hold 5 GiB. Delete older exports to make room.",
    });

    const denied = harness({ start: [refusal(403, "forbidden")] });
    denied.start();
    await denied.advance(0);
    expect(denied.runs.get(compositionId)).toMatchObject({ phase: "failed" });
  });

  it("cancels a running export, shows it canceling and ends canceled", async () => {
    for (const failure of [
      new Error("network"),
      refusal(409, "job_cancel_rejected"),
      refusal(503, "service_unavailable"),
      refusal(401, "session_required"),
    ]) {
      const pending = harness({
        start: [ok(job("running"), 202)],
        cancel: [failure, ok(job("cancel_requested"))],
        read: [ok(job("running"))],
      });
      pending.start();
      await pending.advance(0);
      pending.runs.cancel(compositionId);
      await pending.advance(0);
      await pending.advance(exportPollInterval);
      expect(pending.runs.get(compositionId)).toMatchObject({
        phase: "running",
        canceling: false,
      });
      pending.runs.cancel(compositionId);
      expect(pending.client.cancelExportJob).toHaveBeenCalledTimes(2);
      pending.runs.dispose();
    }
    let finish!: (answer: unknown) => void;
    const racing = harness({
      start: [ok(job("running"), 202)],
      cancel: [
        new Promise((resolve) => {
          finish = resolve;
        }),
      ],
      read: [
        refusal(503, "service_unavailable"),
        ok(
          job("canceled", {
            result_summary: { code: "job_canceled", message: "Canceled" },
          }),
        ),
      ],
    });
    racing.start();
    await racing.advance(0);
    racing.runs.cancel(compositionId);
    await racing.advance(exportPollInterval);
    expect(racing.runs.get(compositionId)).toMatchObject({
      phase: "running",
      temporary: true,
    });
    await racing.advance(exportPollInterval);
    finish(refusal(401, "session_required"));
    await racing.advance(0);
    expect(racing.runs.get(compositionId)).toEqual({ phase: "canceled" });
    const { runs, client, advance, start } = harness({
      start: [ok(job("running"), 202)],
      cancel: [ok(job("cancel_requested", { cancelable: false }))],
      read: [
        ok(job("cancel_requested", { cancelable: false })),
        ok(
          job("canceled", {
            result_summary: { code: "job_canceled", message: "Canceled" },
          }),
        ),
      ],
    });
    start();
    await advance(0);
    runs.cancel(compositionId);
    runs.cancel(compositionId);
    expect(runs.get(compositionId)).toMatchObject({ canceling: true });
    await advance(0);
    expect(client.cancelExportJob).toHaveBeenCalledTimes(1);
    expect(client.cancelExportJob).toHaveBeenCalledWith(
      jobId,
      { client_txn_id: "txn-2", reason: null },
      expect.any(AbortSignal),
    );
    await advance(exportPollInterval);
    expect(runs.get(compositionId)).toMatchObject({
      phase: "running",
      canceling: true,
    });
    await advance(exportPollInterval);
    expect(runs.get(compositionId)).toEqual({ phase: "canceled" });
  });

  it("refuses a Job of another incident or one that goes backwards, and ignores a second start while one runs", async () => {
    const other = harness({
      start: [
        ok(
          job("queued", {
            scope: {
              kind: "incident",
              incident_id: "10000000-0000-4000-8000-000000000009",
            },
          }),
          202,
        ),
      ],
    });
    other.start();
    await other.advance(0);
    expect(other.runs.get(compositionId)).toEqual({
      phase: "uncertain",
      pages: "slides",
      message: "The export's progress could not be verified.",
    });

    const backwards = harness({
      start: [
        ok(job("running", { progress: { completed: 2, total: 3 } }), 202),
      ],
      read: [ok(job("running", { progress: { completed: 1, total: 3 } }))],
    });
    backwards.start();
    backwards.start();
    await backwards.advance(0);
    expect(backwards.client.startExport).toHaveBeenCalledTimes(1);
    await backwards.advance(exportPollInterval);
    expect(backwards.runs.get(compositionId)).toMatchObject({
      phase: "failed",
    });
  });

  it("stops reading when the workspace closes", async () => {
    const { runs, client, advance, start } = harness({
      start: [ok(job("queued"), 202)],
      read: [ok(job("running"))],
    });
    start();
    await advance(0);
    runs.dispose();
    await advance(exportPollInterval * 3);
    expect(client.readExportJob).not.toHaveBeenCalled();
    expect(runs.get(compositionId)).toBeNull();
  });
});
