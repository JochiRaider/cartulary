import { afterEach, expect, it, vi } from "vitest";
import { commonJobFailureText } from "../services/commonJobContract";
import type {
  ReportingClient,
  ReportingJob,
  ReportingReceipt,
  ReportingRelease,
} from "../services/reportingClient";
import { createReportingClient } from "../services/reportingClient";
import {
  operationErrorResponse,
  operationRejection,
} from "../testing/fetchMockTestSupport";
import {
  type ReportingBinding,
  ReportingController,
} from "./ReportingController";

const incidentId = "10000000-0000-4000-8000-000000000001",
  actorId = "10000000-0000-4000-8000-000000000002";
const jobId = "10000000-0000-4000-8000-000000000003",
  snapshotId = "10000000-0000-4000-8000-000000000004";
function job(overrides: Partial<ReportingJob> = {}): ReportingJob {
  return {
    job_id: jobId,
    scope: { kind: "incident", incident_id: incidentId },
    status: "queued",
    status_route: `/api/v1/jobs/${jobId}`,
    submitted_by_user_id: actorId,
    submitted_at: "2026-04-05T00:00:00Z",
    updated_at: "2026-04-05T00:00:00Z",
    started_at: null,
    finished_at: null,
    retained_until: null,
    progress: { completed: 0, total: 1 },
    cancelable: true,
    result_summary: null,
    error_summary: null,
    ...overrides,
  };
}
const receipt = (value: ReportingJob, status = 202): ReportingReceipt => ({
  ok: true,
  status,
  payload: { data: value, meta: { request_id: "reporting-test" } },
});
function succeeded(): ReportingJob {
  return job({
    status: "succeeded",
    cancelable: false,
    started_at: "2026-04-05T00:00:00Z",
    finished_at: "2026-04-05T00:00:01Z",
    updated_at: "2026-04-05T00:00:01Z",
    retained_until: "2026-04-12T00:00:01Z",
    progress: { completed: 1, total: 1 },
    result_summary: {
      code: "snapshot_created",
      message: "Snapshot ready",
      resource_refs: [
        {
          kind: "snapshot",
          id: snapshotId,
          route: `/api/v1/snapshots/${snapshotId}`,
        },
      ],
    },
  });
}
function release(
  id: number,
  overrides: Partial<ReportingRelease> = {},
): ReportingRelease {
  const releaseId = `20000000-0000-4000-8000-${String(id).padStart(12, "0")}`;
  return {
    release_id: releaseId,
    incident_id: incidentId,
    snapshot_id: snapshotId,
    snapshot_at: "2026-04-05T00:00:00Z",
    source_change_set_high_watermark: "1",
    derivation_version: "test",
    export_model_sha256: "0".repeat(64),
    template_id: "cartulary.report.default",
    template_version: "4",
    redaction_profile_id: "cartulary.internal",
    redaction_profile_version: "6",
    redaction_profile_sha256: "1".repeat(64),
    output_kind: "slidev",
    output_media_type: "text/markdown; charset=utf-8",
    release_scope: "internal_draft",
    recipient_partition_refs: [],
    output_options: {
      schema_id: "cartulary.reporting_render_request_options.v1",
      source_only: false,
      pdf: true,
      svg: false,
      png: false,
      pptx: false,
      rendered_diagrams: true,
    },
    graph_projection_refs: [],
    render_admitted_at: "2026-04-05T00:00:00Z",
    output_sha256: "2".repeat(64),
    redaction_manifest_sha256: "3".repeat(64),
    release_state: "approved",
    render_failed_reason_code: null,
    created_by_user_id: actorId,
    created_at: "2026-04-05T00:00:00Z",
    approved_at: "2026-04-05T00:00:00Z",
    invalidated_at: null,
    published_at: null,
    invalidation_reason: null,
    ...overrides,
  } as ReportingRelease;
}
const mermaidOptions = {
  schema_id: "cartulary.reporting_render_request_options.v1",
  source_only: false,
  pdf: false,
  svg: true,
  png: false,
  pptx: false,
  rendered_diagrams: true,
} as const;
function releasePage(
  releases: ReportingRelease[],
  next: string | null = null,
): Awaited<ReturnType<ReportingClient["releases"]>> {
  return {
    ok: true,
    status: 200,
    payload: {
      meta: {
        request_id: "releases",
        paging:
          next === null
            ? { limit: 50, has_more: false, next_cursor: null }
            : { limit: 50, has_more: true, next_cursor: next },
      },
      data: { releases },
    },
  };
}
const controllers: ReportingController[] = [];
afterEach(() => {
  for (const controller of controllers.splice(0)) controller.dispose();
  vi.unstubAllGlobals();
  vi.useRealTimers();
});
function setup() {
  let sequence = 0;
  const client: ReportingClient = {
    retainedArtifacts: vi.fn(async () => ({
      ok: true as const,
      status: 200,
      payload: {
        meta: { request_id: "retained" },
        data: {
          schema_id: "cartulary.retained_report_artifacts.v1" as const,
          incident_id: incidentId,
          artifacts: [],
        },
      },
    })),
    retainedArtifactHref: (incident, artifact) =>
      `/api/v1/incidents/${incident}/retained-report-artifacts/${artifact}/content`,
    releases: vi.fn(async () => releasePage([])),
    releaseContentHref: (releaseId) => `/api/v1/releases/${releaseId}/content`,
    releaseContent: vi.fn(async (_id, type) => ({
      kind: "file" as const,
      file: new Blob(["%PDF-"], { type }),
    })),
    submit: vi.fn(async () => receipt(job())),
    read: vi.fn(async () => receipt(job(), 200)),
    cancel: vi.fn(async () =>
      receipt(job({ status: "cancel_requested", cancelable: false }), 200),
    ),
    snapshot: vi.fn(async () => ({
      ok: true as const,
      status: 200,
      payload: {
        meta: { request_id: "snapshot" },
        data: {
          snapshot_id: snapshotId,
          incident_id: incidentId,
          created_by_user_id: actorId,
          created_at: "2026-04-05T00:00:00Z",
          snapshot_at: "2026-04-05T00:00:00Z",
          source_change_set_high_watermark: "1",
          derivation_version: "test",
          source_capture_sha256: "0".repeat(64),
        },
      },
    })),
  };
  const controller = new ReportingController(
    undefined,
    () => `txn-${++sequence}`,
  );
  controllers.push(controller);
  const binding: ReportingBinding = {
    incidentId,
    actorId,
    lifetime: "lifetime",
    role: "editor",
    client,
    current: () => true,
  };
  controller.bind(binding);
  controller.setPresented(true);
  return { controller, client, binding };
}

it("loads historical files without creating workflow state and clears them on authority loss", async () => {
  const { controller, client, binding } = setup();
  const id = "a".repeat(64);
  vi.mocked(client.retainedArtifacts).mockResolvedValueOnce({
    ok: true,
    status: 200,
    payload: {
      meta: { request_id: "files" },
      data: {
        schema_id: "cartulary.retained_report_artifacts.v1",
        incident_id: incidentId,
        artifacts: [
          {
            artifact_id: id,
            filename: "report.mmd",
            byte_size: 10,
            sha256: "b".repeat(64),
            kind: "release_file",
            snapshot_id: null,
            release_id: snapshotId,
            content_href: "https://untrusted.invalid/file",
          },
        ],
      },
    },
  });
  await controller.loadRetainedArtifacts();
  expect(controller.getSnapshot().retainedArtifacts?.[0]?.downloadHref).toBe(
    `/api/v1/incidents/${incidentId}/retained-report-artifacts/${id}/content`,
  );
  expect(client.submit).not.toHaveBeenCalled();
  expect(controller.getSnapshot().job).toBeNull();
  controller.bind({ ...binding, role: "viewer" });
  expect(controller.getSnapshot().retainedArtifacts).toBeNull();
  await controller.loadRetainedArtifacts();
  expect(client.retainedArtifacts).toHaveBeenCalledTimes(1);
});

it("discards historical file responses after incident lifetime changes", async () => {
  const { controller, client, binding } = setup();
  let settle!: (
    value: Awaited<ReturnType<ReportingClient["retainedArtifacts"]>>,
  ) => void;
  vi.mocked(client.retainedArtifacts).mockImplementationOnce(
    () =>
      new Promise((resolve) => {
        settle = resolve;
      }),
  );
  const reading = controller.loadRetainedArtifacts();
  controller.bind({ ...binding, lifetime: "replacement" });
  settle({
    ok: true,
    status: 200,
    payload: {
      meta: { request_id: "stale" },
      data: {
        schema_id: "cartulary.retained_report_artifacts.v1",
        incident_id: incidentId,
        artifacts: [],
      },
    },
  });
  await reading;
  expect(controller.getSnapshot().retainedArtifacts).toBeNull();
  expect(controller.getSnapshot().retainedBusy).toBe(false);
});

it("retains exact uncertain reporting commands and prevents duplicate admission", async () => {
  const { controller, client } = setup();
  let settle!: (v: ReportingReceipt) => void;
  vi.mocked(client.submit).mockImplementationOnce(
    () =>
      new Promise((resolve) => {
        settle = resolve;
      }),
  );
  const submitting = controller.createSnapshot();
  await controller.createSnapshot();
  expect(client.submit).toHaveBeenCalledTimes(1);
  const original = vi.mocked(client.submit).mock.calls[0]?.[0];
  settle(operationRejection({ code: "internal_error", status: 500 }));
  await submitting;
  await controller.createSnapshot();
  expect(client.submit).toHaveBeenCalledTimes(1);
  await controller.replay();
  expect(vi.mocked(client.submit).mock.calls[1]?.[0]).toBe(original);
  expect(controller.getSnapshot().job?.job_id).toBe(jobId);
  expect(controller.getSnapshot().attempt).toBeNull();
});
it("rejects foreign jobs wrong result identities and regressing observations", async () => {
  const { controller, client } = setup();
  vi.mocked(client.submit).mockResolvedValueOnce(
    receipt(job({ scope: { kind: "incident", incident_id: actorId } })),
  );
  await controller.createSnapshot();
  expect(controller.getSnapshot().job).toBeNull();
  vi.mocked(client.submit).mockResolvedValueOnce(receipt(succeeded()));
  await controller.replay();
  expect(controller.getSnapshot().snapshotId).toBe(snapshotId);
  await controller.refresh();
  expect(controller.getSnapshot().job?.status).toBe("succeeded");
  expect(controller.getSnapshot().paused).toBe(true);
  controller.retire();
  const h = setup();
  const malformed = succeeded();
  const ref = malformed.result_summary?.resource_refs?.[0];
  if (!ref) throw new Error("Fixture must have a snapshot result");
  ref.route = `/api/v1/releases/${snapshotId}`;
  vi.mocked(h.client.submit).mockResolvedValueOnce(receipt(malformed));
  await h.controller.createSnapshot();
  expect(h.controller.getSnapshot().snapshotId).toBeNull();
});
it("pauses detached reporting without replay and retires replaced authority", async () => {
  const { controller, client, binding } = setup();
  let settle!: (v: ReportingReceipt) => void;
  vi.mocked(client.submit).mockImplementationOnce(
    () =>
      new Promise((resolve) => {
        settle = resolve;
      }),
  );
  const pending = controller.createSnapshot();
  controller.setPresented(false);
  settle(receipt(job()));
  await pending;
  expect(controller.getSnapshot().job).toBeNull();
  expect(controller.getSnapshot().attempt).not.toBeNull();
  controller.bind(binding);
  controller.setPresented(true);
  expect(client.submit).toHaveBeenCalledTimes(1);
  expect(client.read).not.toHaveBeenCalled();
  controller.bind({ ...binding, role: "viewer" });
  await controller.replay();
  expect(client.submit).toHaveBeenCalledTimes(1);
  controller.bind({ ...binding, actorId: snapshotId, lifetime: "replacement" });
  expect(controller.getSnapshot().attempt).toBeNull();
  expect(controller.getSnapshot().snapshotId).toBeNull();
});
it("cancels the exact reporting job and replays an uncertain cancellation unchanged", async () => {
  const { controller, client } = setup();
  await controller.createSnapshot();
  vi.mocked(client.cancel).mockRejectedValueOnce(new Error("lost response"));
  await controller.cancel();
  const captured = vi.mocked(client.cancel).mock.calls[0];
  expect(captured?.[0]).toBe(jobId);
  expect(controller.getSnapshot().cancellation).not.toBeNull();
  await controller.cancel();
  expect(vi.mocked(client.cancel).mock.calls[1]?.[1]).toBe(captured?.[1]);
  expect(controller.getSnapshot().job?.status).toBe("cancel_requested");
  expect(controller.getSnapshot().cancellation).toBeNull();
});
it("renders only the verified same-incident snapshot with the exact internal default template", async () => {
  const { controller, client } = setup();
  vi.mocked(client.submit).mockResolvedValueOnce(receipt(succeeded()));
  await controller.createSnapshot();
  await controller.createReport();
  expect(client.snapshot).toHaveBeenCalledWith(
    snapshotId,
    expect.any(AbortSignal),
  );
  expect(vi.mocked(client.submit).mock.calls[1]?.[0]).toEqual({
    kind: "report",
    request: {
      snapshot_id: snapshotId,
      client_txn_id: "txn-2",
      template_id: "cartulary.report.default",
      template_version: "4",
      output_kind: "slidev",
      release_scope: "internal_draft",
    },
  });
});
it("bounds reporting observation without retrying the product action or blocking cancellation behind a read", async () => {
  vi.useFakeTimers();
  const { controller, client } = setup();
  await controller.createSnapshot();
  vi.mocked(client.read).mockImplementation(() => new Promise(() => {}));
  const reading = controller.refresh();
  await controller.cancel();
  await reading;
  expect(client.cancel).toHaveBeenCalledTimes(1);
  await vi.advanceTimersByTimeAsync(31_000);
  expect(controller.getSnapshot().paused).toBe(true);
  expect(client.submit).toHaveBeenCalledTimes(1);
});

it("lists releases newest first with file actions and labels internal drafts in every state", async () => {
  const { controller, client, binding } = setup();
  await vi.waitFor(() => expect(controller.getSnapshot().releases).toEqual([]));
  const failed = release(2, {
    release_state: "render_failed",
    render_failed_reason_code: "renderer_failed",
    output_sha256: null,
  });
  const svg = release(3, {
    output_kind: "mermaid",
    output_media_type: "text/vnd.cartulary.mermaid; charset=utf-8",
    output_options: mermaidOptions,
    release_state: "pending_approval",
    release_scope: "internal_review",
  });
  vi.mocked(client.releases)
    .mockResolvedValueOnce(releasePage([release(1), failed], "next"))
    .mockResolvedValueOnce(
      releasePage([
        svg,
        release(4, { release_state: "invalidated" }),
        // Rendered as source only: no PDF to open, whatever its state.
        release(6, {
          output_options: {
            ...release(6).output_options,
            source_only: true,
            pdf: false,
          },
        }),
      ]),
    );
  await controller.loadReleases();
  let releases = controller.getSnapshot().releases ?? [];
  expect(releases.map((item) => item.file?.filename ?? null)).toEqual([
    `release-${release(1).release_id}.pdf`,
    null,
  ]);
  // The file route is built from the admitted identity, never a returned URL.
  expect(releases[0]?.file?.downloadHref).toBe(
    `/api/v1/releases/${release(1).release_id}/content`,
  );
  expect(controller.getSnapshot().releasesNext).toBe("next");
  await controller.loadReleases(true);
  expect(vi.mocked(client.releases).mock.calls.at(-1)?.[1]).toBe("next");
  releases = controller.getSnapshot().releases ?? [];
  expect(releases.map((item) => item.file?.type ?? null)).toEqual([
    "application/pdf",
    null,
    "image/svg+xml",
    null,
    null,
  ]);
  expect(controller.getSnapshot().releasesNext).toBeNull();
  // A page naming another incident, or repeating a release, is refused whole.
  vi.mocked(client.releases).mockResolvedValueOnce(
    releasePage([release(5, { incident_id: snapshotId })]),
  );
  await controller.loadReleases();
  expect(controller.getSnapshot().releasesProblem).not.toBeNull();
  // Viewers read the list too; losing the binding clears it.
  vi.mocked(client.releases).mockResolvedValueOnce(releasePage([release(1)]));
  controller.bind({ ...binding, role: "viewer" });
  await vi.waitFor(() =>
    expect(controller.getSnapshot().releases).toHaveLength(1),
  );
  controller.retire();
  expect(controller.getSnapshot().releases).toBeNull();
});

it("opens release files from memory with the recorded type and revokes them when authority is retired", async () => {
  const created: string[] = [];
  const revoked: string[] = [];
  vi.spyOn(URL, "createObjectURL").mockImplementation(() => {
    created.push(`blob:file-${created.length}`);
    return created.at(-1) as string;
  });
  vi.spyOn(URL, "revokeObjectURL").mockImplementation((url) => {
    revoked.push(url);
  });
  try {
    const { controller, client } = setup();
    await vi.waitFor(() =>
      expect(controller.getSnapshot().releases).toEqual([]),
    );
    const svg = release(3, {
      output_kind: "mermaid",
      output_media_type: "text/vnd.cartulary.mermaid; charset=utf-8",
      output_options: mermaidOptions,
    });
    vi.mocked(client.releases).mockResolvedValue(
      releasePage([
        release(1),
        svg,
        release(4, { release_state: "invalidated" }),
      ]),
    );
    await controller.loadReleases();
    expect(await controller.openRelease(release(1).release_id)).toBe(
      "blob:file-0",
    );
    expect(client.releaseContent).toHaveBeenLastCalledWith(
      release(1).release_id,
      "application/pdf",
      expect.any(AbortSignal),
    );
    // An SVG is shown as an image in the drawer, never returned for
    // navigation, from a data: URL: opened in its own tab it has an opaque
    // origin, never this application's (a blob: URL's).
    expect(await controller.openRelease(svg.release_id)).toBeNull();
    expect(controller.getSnapshot().imageView).toEqual({
      releaseId: svg.release_id,
      url: `data:image/svg+xml;base64,${btoa("%PDF-")}`,
    });
    expect(created).toEqual(["blob:file-0"]);
    expect(await controller.openRelease(release(4).release_id)).toBeNull();
    expect(client.releaseContent).toHaveBeenCalledTimes(2);
    vi.mocked(client.releaseContent).mockResolvedValueOnce({
      kind: "failed",
      status: 403,
    });
    expect(await controller.openRelease(release(1).release_id)).toBeNull();
    expect(controller.getSnapshot().openProblem).not.toBeNull();
    controller.retire();
    expect(revoked).toEqual(["blob:file-0"]);
  } finally {
    vi.restoreAllMocks();
  }
});

it("observes every Reporting dispatch once before decoding and isolates obsolete denials", async () => {
  const report = vi.fn(() => "reported" as "reported" | "obsolete");
  const begin = vi.fn(() => report);
  const client = createReportingClient(undefined, begin);
  const signal = new AbortController().signal;
  const fetch = vi.fn();
  vi.stubGlobal("fetch", fetch);
  const first = () => client.releases(incidentId, null, signal);
  const content = () => client.releaseContent(jobId, "application/pdf", signal);
  const submit = () =>
    client.submit(
      {
        kind: "snapshot",
        request: { incident_id: incidentId, client_txn_id: "test" },
      },
      signal,
    );
  for (const request of [
    first,
    () => client.releases(incidentId, "next", signal),
    content,
    () => client.releaseContent(jobId, "image/svg+xml", signal),
    () => client.retainedArtifacts(incidentId, signal),
    () => client.snapshot(snapshotId, signal),
    submit,
    () => client.read(jobId, signal),
    () => client.cancel(jobId, { client_txn_id: "cancel" }, signal),
  ]) {
    for (const response of [
      new Response("bad", { status: 401 }),
      new Response("bad", { status: 403 }),
      operationErrorResponse("getJob", {
        code: "session_required",
        status: 401,
      }),
      operationErrorResponse("getJob", {
        code: "credential_bootstrap_rejected",
        status: 409,
      }),
    ]) {
      report.mockClear();
      fetch.mockResolvedValueOnce(response);
      await request().catch(() => null);
      expect(report).toHaveBeenCalledOnce();
    }
  }
  report.mockClear();
  fetch.mockResolvedValueOnce(
    operationErrorResponse("listIncidentReleases", {
      code: "incident_not_found",
      status: 404,
    }),
  );
  await first();
  expect(report).toHaveBeenCalledOnce();
  report.mockClear();
  for (const response of [
    operationErrorResponse("getReleaseContent", {
      code: "release_not_found",
      status: 404,
    }),
    operationErrorResponse("getReleaseContent", {
      code: "release_state_conflict",
      status: 409,
    }),
    new Response("bad", { status: 404 }),
  ]) {
    fetch.mockResolvedValueOnce(response);
    await content();
  }
  expect(report).not.toHaveBeenCalled();
  report.mockReturnValueOnce("obsolete");
  fetch
    .mockResolvedValueOnce(new Response("bad", { status: 401 }))
    .mockResolvedValueOnce(
      operationErrorResponse("listIncidentReleases", {
        code: "service_unavailable",
        status: 503,
      }),
    );
  expect(await first()).toMatchObject({ status: 503 });
  expect(report).toHaveBeenCalledOnce();
  report.mockReturnValueOnce("obsolete");
  fetch.mockClear().mockResolvedValueOnce(new Response("bad", { status: 401 }));
  await expect(submit()).rejects.toThrow();
  expect(fetch).toHaveBeenCalledOnce();
  const blocked = createReportingClient(undefined, () => null);
  await expect(blocked.releases(incidentId, null, signal)).rejects.toThrow();
  expect(fetch).toHaveBeenCalledOnce();
});

it("settles release opens independently of pagination refresh and render completion", async () => {
  for (const svg of [false, true])
    for (const action of ["more", "refresh", "render"]) {
      const { client, controller } = setup();
      await vi.waitFor(() =>
        expect(controller.getSnapshot().releases).toEqual([]),
      );
      const item = svg
        ? release(3, { output_kind: "mermaid", output_options: mermaidOptions })
        : release(1);
      vi.mocked(client.releases).mockResolvedValue(releasePage([item], "next"));
      await controller.loadReleases();
      let finish!: () => void;
      vi.mocked(client.releaseContent).mockImplementationOnce(
        (_id, type) =>
          new Promise((resolve) => {
            finish = () =>
              resolve({ kind: "file", file: new Blob(["file"], { type }) });
          }),
      );
      const opened = controller.openRelease(item.release_id);
      if (action === "render") {
        const rendered = succeeded();
        const id = release(9).release_id;
        rendered.result_summary = {
          code: "release_created",
          message: "Done",
          resource_refs: [
            { kind: "release", id, route: "/api/v1/releases/" + id },
          ],
        };
        vi.mocked(client.submit)
          .mockResolvedValueOnce(receipt(succeeded()))
          .mockResolvedValueOnce(receipt(rendered));
        await controller.createSnapshot();
        await controller.createReport();
        expect(client.releases).toHaveBeenCalledTimes(3);
      } else {
        if (action === "more")
          vi.mocked(client.releases).mockResolvedValueOnce(
            releasePage([release(2)]),
          );
        await controller.loadReleases(action === "more");
      }
      finish();
      const url = await opened;
      expect(controller.getSnapshot().opening).toBeNull();
      if (svg)
        expect(controller.getSnapshot().imageView?.releaseId).toBe(
          item.release_id,
        );
      else expect(url).toMatch(/^blob:/);
      vi.mocked(client.releaseContent).mockRejectedValueOnce(new Error("read"));
      expect(await controller.openRelease(item.release_id)).toBeNull();
      expect(controller.getSnapshot().opening).toBeNull();
      controller.dispose();
    }
});

it("distinguishes an outage while listing or recovering reporting commands", async () => {
  const { controller, client } = setup();
  await vi.waitFor(() => expect(controller.getSnapshot().releases).toEqual([]));
  const unavailable = operationRejection({
    code: "service_unavailable",
    status: 503,
  });
  vi.mocked(client.releases)
    .mockResolvedValueOnce(releasePage([release(1)], "next"))
    .mockResolvedValueOnce(unavailable)
    .mockResolvedValueOnce(releasePage([release(2)]));
  await controller.loadReleases();
  await controller.loadReleases(true);
  expect(controller.getSnapshot().releasesProblem).toContain(
    "temporarily unavailable",
  );
  await controller.loadReleases(true);
  expect(controller.getSnapshot().releases).toHaveLength(2);
  vi.mocked(client.retainedArtifacts).mockResolvedValueOnce(unavailable);
  await controller.loadRetainedArtifacts();
  expect(controller.getSnapshot().retainedProblem).toContain(
    "temporarily unavailable",
  );
  vi.mocked(client.submit)
    .mockRejectedValueOnce(new Error("lost"))
    .mockResolvedValueOnce(unavailable);
  await controller.createSnapshot();
  const attempt = controller.getSnapshot().attempt;
  await controller.replay();
  expect(controller.getSnapshot().problem).toContain("temporarily unavailable");
  expect(controller.getSnapshot().attempt).toBe(attempt);
  await controller.replay();
  expect(client.submit).toHaveBeenLastCalledWith(
    attempt,
    expect.any(AbortSignal),
  );
  expect(controller.getSnapshot().job?.job_id).toBe(jobId);
  vi.mocked(client.read).mockResolvedValueOnce(unavailable);
  await controller.refresh();
  expect(controller.getSnapshot().problem).toContain("temporarily unavailable");
  await controller.refresh();
  expect(controller.getSnapshot().problem).toBeNull();
  vi.mocked(client.cancel)
    .mockRejectedValueOnce(new Error("lost"))
    .mockResolvedValueOnce(unavailable);
  await controller.cancel();
  const cancellation = controller.getSnapshot().cancellation;
  await controller.cancel();
  expect(controller.getSnapshot().cancellation).toBe(cancellation);
  expect(controller.getSnapshot().problem).toContain("still unknown");
  await controller.cancel();
  expect(controller.getSnapshot().job?.status).toBe("cancel_requested");

  const first = setup();
  vi.mocked(first.client.submit)
    .mockResolvedValueOnce(unavailable)
    .mockResolvedValueOnce(receipt(succeeded()));
  await first.controller.createSnapshot();
  expect(first.controller.getSnapshot().attempt).toBeNull();
  expect(first.controller.getSnapshot().problem).toContain("not applied");
  await first.controller.createSnapshot();
  vi.mocked(first.client.snapshot).mockResolvedValueOnce(unavailable);
  await first.controller.createReport();
  expect(first.controller.getSnapshot().problem).toContain(
    "temporarily unavailable",
  );
  expect(first.client.submit).toHaveBeenCalledTimes(2);
  await first.controller.createReport();
  expect(first.client.submit).toHaveBeenCalledTimes(3);
});

it("gives a failed job the reason its summary states and says whether sending again can help", () => {
  const failed = (message: string, retryable: boolean) =>
    job({
      status: "failed",
      error_summary: { code: "release_render_failed", message, retryable },
    });
  // A report, a timed-out job and an import: each family's own message.
  expect(commonJobFailureText(failed("Release render failed.", false))).toBe(
    "Release render failed. Sending the same request again will not work.",
  );
  expect(commonJobFailureText(failed("Reporting job timed out.", true))).toBe(
    "Reporting job timed out. Sending the request again may work.",
  );
  expect(commonJobFailureText(failed("Import apply failed", false))).toBe(
    "Import apply failed. Sending the same request again will not work.",
  );
  // Text that could carry what the server must not disclose is not shown.
  for (const unsafe of ["", "failed at /var/lib/store/blob", "x".repeat(241)])
    expect(commonJobFailureText(failed(unsafe, false))).toBe(
      "The job gave no reason. Sending the same request again will not work.",
    );
  // A job that did not fail has no failure to explain.
  for (const status of ["queued", "running", "succeeded", "canceled"] as const)
    expect(commonJobFailureText(job({ status }))).toBeNull();
});
