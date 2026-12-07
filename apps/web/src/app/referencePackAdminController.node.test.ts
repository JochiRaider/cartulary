import { cartularyReferencePackProgressContract as timing } from "@cartulary/ui-contracts";
import { afterEach, describe, expect, it, vi } from "vitest";
import { commonJobDoesNotRegress } from "../services/commonJobContract";
import {
  type ReferencePackJobResource,
  type ReferencePackMutation,
  type ReferencePackRead,
  type ReferencePackValidationSummary,
  referencePackTransportProblem,
} from "../services/referencePacks";
import { deferred } from "../testing/fetchMockTestSupport";
import {
  referencePackFixture,
  referencePackJobFixture,
  referencePackListFixture,
  referencePackRejectedJobFixture,
  referencePackTestActor,
  referencePackTestJobId,
  referencePackTestValidationRef,
  referencePackValidationFixture,
} from "../testing/referencePackTestSupport";
import {
  ReferencePackAdminController,
  type ReferencePackAdminPorts,
  referencePackPollDelay,
  referencePackTiming,
} from "./referencePackAdminController";
import {
  emptyReferencePackQuery,
  referencePackBusy,
} from "./referencePackAdminModel";

const controllers: ReferencePackAdminController[] = [];
const authority = { lifetime: "lifetime-1", actorId: referencePackTestActor };
const failedRead = {
  kind: "failed",
  problem: referencePackTransportProblem,
} as const;
const secondId = "33333333-3333-4333-8333-333333333333";
function job(
  status: ReferencePackJobResource["status"],
  id = referencePackTestJobId,
) {
  return referencePackJobFixture(status, {
    job_id: id,
    status_route: `/api/v1/jobs/${id}`,
  });
}
function setup(overrides: Partial<ReferencePackAdminPorts> = {}) {
  let transaction = 0;
  const ports = {
    list: vi.fn<ReferencePackAdminPorts["list"]>().mockResolvedValue({
      kind: "read",
      value: referencePackListFixture([referencePackFixture()]),
    }),
    version: vi
      .fn<ReferencePackAdminPorts["version"]>()
      .mockResolvedValue({ kind: "read", value: referencePackFixture() }),
    validation: vi
      .fn<ReferencePackAdminPorts["validation"]>()
      .mockResolvedValue({
        kind: "read",
        value: referencePackValidationFixture(),
      }),
    submit: vi
      .fn<ReferencePackAdminPorts["submit"]>()
      .mockResolvedValue({ kind: "accepted", job: job("queued") }),
    job: vi
      .fn<ReferencePackAdminPorts["job"]>()
      .mockResolvedValue({ kind: "read", value: job("running") }),
    cancel: vi.fn<ReferencePackAdminPorts["cancel"]>().mockResolvedValue({
      kind: "acknowledged",
      job: job("cancel_requested"),
    }),
    confirmAccess: vi
      .fn<ReferencePackAdminPorts["confirmAccess"]>()
      .mockResolvedValue({ kind: "authorized" }),
    authorizationFailed: vi.fn(),
    isCurrent: () => true,
    transactionId: () => `txn-${++transaction}`,
  };
  const controller = new ReferencePackAdminController({
    ...ports,
    ...overrides,
  });
  controllers.push(controller);
  controller.setAuthority(authority);
  controller.setActive(true);
  return { controller, ports };
}
async function ready(controller: ReferencePackAdminController) {
  await vi.waitFor(() =>
    expect(controller.getSnapshot().reconciling).toBe(false),
  );
}
async function observed(
  controller: ReferencePackAdminController,
  status = "running",
  id = referencePackTestJobId,
) {
  await vi.waitFor(() => {
    expect(controller.getSnapshot().jobs[id]?.snapshot.status).toBe(status);
    expect(controller.getSnapshot().jobs[id]?.observation).toBe("idle");
  });
}
afterEach(() => {
  for (const controller of controllers.splice(0)) controller.dispose();
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe("Reference Pack execution", () => {
  it("retries bounded diagnostic reads without resubmitting and clears protected details on access loss", async () => {
    const { controller, ports } = setup();
    await ready(controller);
    ports.job.mockResolvedValue({
      kind: "read",
      value: referencePackRejectedJobFixture(),
    });
    await controller.run({ kind: "refresh_all" });
    await observed(controller, "failed");
    const pending =
      deferred<ReferencePackRead<ReferencePackValidationSummary>>();
    ports.validation.mockReturnValueOnce(pending.promise);
    vi.useFakeTimers();
    const reading = controller.inspectValidation(referencePackTestJobId);
    await vi.advanceTimersByTimeAsync(referencePackTiming.read);
    await reading;
    expect(
      controller.getSnapshot().diagnostics[referencePackTestJobId]?.phase,
    ).toBe("failed");
    await controller.inspectValidation(referencePackTestJobId);
    expect(
      controller.getSnapshot().diagnostics[referencePackTestJobId]?.phase,
    ).toBe("ready");
    pending.resolve({ kind: "access_failed", status: 403 });
    await vi.advanceTimersByTimeAsync(0);
    expect(ports.authorizationFailed).not.toHaveBeenCalled();
    expect(ports.validation.mock.calls[0]?.[0]).toBe(
      referencePackTestValidationRef,
    );
    expect(ports.validation.mock.calls[0]?.[1].aborted).toBe(true);
    expect(ports.submit).toHaveBeenCalledTimes(1);
    controller.setAuthority(null);
    expect(controller.getSnapshot().diagnostics).toEqual({});
  });
  it("fences concealed dismissed and retired diagnostic reads and rejects mismatched outcomes", async () => {
    const { controller, ports } = setup();
    await ready(controller);
    ports.job.mockResolvedValue({
      kind: "read",
      value: referencePackRejectedJobFixture(),
    });
    await controller.run({ kind: "refresh_all" });
    await observed(controller, "failed");
    for (const retire of ["conceal", "dismiss", "access"] as const) {
      const pending =
        deferred<ReferencePackRead<ReferencePackValidationSummary>>();
      ports.validation.mockReturnValueOnce(pending.promise);
      const reading = controller.inspectValidation(referencePackTestJobId);
      await vi.waitFor(() =>
        expect(
          controller.getSnapshot().diagnostics[referencePackTestJobId]?.phase,
        ).toBe("loading"),
      );
      if (retire === "conceal") controller.setActive(false);
      else if (retire === "dismiss")
        controller.dismissJob(referencePackTestJobId);
      else controller.setAuthority(null);
      pending.resolve({
        kind: "read",
        value: referencePackValidationFixture(),
      });
      await reading;
      expect(
        controller.getSnapshot().diagnostics[referencePackTestJobId]?.phase,
      ).not.toBe("ready");
      if (retire === "access") break;
      controller.setActive(true);
      await ready(controller);
      if (retire === "dismiss") {
        await controller.run({ kind: "refresh_all" });
        await observed(controller, "failed");
      }
      ports.validation.mockResolvedValueOnce({
        kind: "read",
        value: { ...referencePackValidationFixture(), total_issue_count: 2 },
      });
      await controller.inspectValidation(referencePackTestJobId);
      expect(
        controller.getSnapshot().diagnostics[referencePackTestJobId],
      ).toMatchObject({ phase: "failed", problem: { kind: "contract" } });
    }
  });
  it("retires all protected state when a diagnostic read denies access", async () => {
    const { controller, ports } = setup();
    await ready(controller);
    ports.job.mockResolvedValue({
      kind: "read",
      value: referencePackRejectedJobFixture(),
    });
    await controller.run({ kind: "refresh_all" });
    await observed(controller, "failed");
    ports.validation.mockResolvedValue({ kind: "access_failed", status: 403 });
    await controller.inspectValidation(referencePackTestJobId);
    expect(controller.getSnapshot().diagnostics).toEqual({});
    expect(controller.getSnapshot().jobs).toEqual({});
    expect(ports.authorizationFailed).toHaveBeenCalledWith(403);
  });

  it("reconciles a terminal replay receipt after another known job finishes reading", async () => {
    const { controller, ports } = setup();
    await ready(controller);
    await controller.run({ kind: "refresh_all" });
    await observed(controller);
    ports.job.mockResolvedValue({ kind: "read", value: job("succeeded") });
    await controller.retryObservation(referencePackTestJobId);
    ports.submit.mockResolvedValueOnce({
      kind: "uncertain",
      problem: referencePackTransportProblem,
    });
    await controller.run({
      kind: "refresh_selected",
      packKeys: ["type_registry.host"],
    });
    const oldRead = deferred<ReferencePackRead<ReferencePackJobResource>>();
    ports.job.mockReturnValueOnce(oldRead.promise);
    const reading = controller.retryObservation(referencePackTestJobId);
    await vi.waitFor(() =>
      expect(
        controller.getSnapshot().jobs[referencePackTestJobId]?.observation,
      ).toBe("reading"),
    );
    vi.useFakeTimers();
    ports.submit.mockResolvedValueOnce({
      kind: "accepted",
      job: job("succeeded", secondId),
    });
    ports.job.mockResolvedValue({
      kind: "read",
      value: job("succeeded", secondId),
    });
    await controller.retryAttempt();
    expect(controller.getSnapshot().operation?.phase).toBe("accepted");
    oldRead.resolve({ kind: "read", value: job("succeeded") });
    await reading;
    await vi.advanceTimersByTimeAsync(referencePackTiming.poll);
    expect(controller.getSnapshot().operation?.phase).toBe("committed");
    expect(
      controller.getSnapshot().jobs[referencePackTestJobId]?.snapshot.status,
    ).toBe("succeeded");
    expect(ports.job.mock.calls.at(-1)?.[0]).toBe(secondId);
  });
  it("retires captured upload bytes and ignores a late admission after capability loss", async () => {
    const admission = deferred<ReferencePackMutation>();
    const { controller, ports } = setup();
    await ready(controller);
    controller.setFile(new File(["protected bytes"], "private.zip"));
    controller.setSelected("private-key", true);
    ports.submit.mockReturnValueOnce(admission.promise);
    const pending = controller.run({ kind: "import", filename: "private.zip" });
    await vi.waitFor(() => expect(ports.submit).toHaveBeenCalledTimes(1));
    controller.setAuthority(null);
    expect(controller.getSnapshot().file).toBeNull();
    expect(controller.getSnapshot().operation).toBeNull();
    expect(controller.getSnapshot().catalog.rows).toEqual([]);
    expect(controller.getSnapshot().selectedKeys).toEqual([]);
    admission.resolve({ kind: "accepted", job: job("queued") });
    await pending;
    expect(controller.getSnapshot().jobs).toEqual({});
    expect(ports.job).not.toHaveBeenCalled();
    controller.dispose();
    const readsBeforeDisposal = ports.confirmAccess.mock.calls.length;
    controller.setAuthority(authority);
    await controller.retryAccess();
    expect(controller.getSnapshot().authority).toBeNull();
    expect(ports.confirmAccess).toHaveBeenCalledTimes(readsBeforeDisposal);
  });
  it("captures selected scope once and admits no conflicting operation", async () => {
    const admission = deferred<ReferencePackMutation>();
    const { controller, ports } = setup();
    await ready(controller);
    ports.submit.mockReturnValueOnce(admission.promise);
    controller.setSelected("outside", true);
    const keys = ["outside", "outside", "type_registry.host"];
    const pending = controller.run({
      kind: "refresh_selected",
      packKeys: keys,
    });
    keys.push("changed");
    await vi.waitFor(() => expect(ports.submit).toHaveBeenCalledTimes(1));
    await controller.run({ kind: "refresh_all" });
    expect(ports.submit).toHaveBeenCalledTimes(1);
    expect(ports.submit.mock.calls[0]?.[0].command).toEqual({
      kind: "refresh_selected",
      packKeys: ["outside", "type_registry.host"],
    });
    admission.resolve({ kind: "accepted", job: job("queued") });
    await pending;
    await observed(controller);
    await controller.run({ kind: "refresh_all" });
    expect(ports.submit).toHaveBeenCalledTimes(1);
    ports.job.mockResolvedValue({ kind: "read", value: job("succeeded") });
    await controller.retryObservation(referencePackTestJobId);
    expect(referencePackBusy(controller.getSnapshot())).toBe(false);
    expect(controller.getSnapshot().selectedKeys).toEqual(["outside"]);
  });

  it("replays an uncertain upload with the original bytes target and transaction", async () => {
    const mark = vi.spyOn(performance, "mark");
    const { controller, ports } = setup();
    await ready(controller);
    const file = new File([new Uint8Array([0, 1, 255, 42])], "bundle.zip", {
      type: "application/zip",
    });
    controller.setFile(file);
    ports.submit.mockResolvedValueOnce({
      kind: "uncertain",
      problem: referencePackTransportProblem,
    });
    await controller.run({ kind: "import", filename: file.name });
    const captured = ports.submit.mock.calls[0]?.[0];
    controller.setFile(new File(["different"], "replacement.zip"));
    expect(controller.getSnapshot().file).toBe(file);
    controller.setActive(false);
    expect(controller.getSnapshot().operation?.attempt).toBe(captured);
    controller.setActive(true);
    await ready(controller);
    await controller.retryAttempt();
    expect(ports.submit.mock.calls[1]?.[0]).toBe(captured);
    expect(ports.submit.mock.calls[1]?.[2]).toBe(true);
    expect(captured?.file).toBe(file);
    expect(captured?.request.client_txn_id).toBe("txn-1");
    expect(controller.getSnapshot().file).toBeNull();
    expect(
      mark.mock.calls.map(([name, options]) => [name, options?.detail]),
    ).toEqual([
      [
        timing.start_mark,
        { transactionId: "txn-1", purpose: "reference_pack_import" },
      ],
      [
        timing.dispatch_mark,
        {
          transactionId: "txn-1",
          purpose: "reference_pack_import",
          replay: false,
        },
      ],
      [
        timing.dispatch_mark,
        {
          transactionId: "txn-1",
          purpose: "reference_pack_import",
          replay: true,
        },
      ],
      [
        timing.admission_mark,
        {
          transactionId: "txn-1",
          purpose: "reference_pack_import",
          jobId: referencePackTestJobId,
        },
      ],
    ]);
  });

  it("keeps an inline commit committed when catalog reconciliation fails", async () => {
    const { controller, ports } = setup();
    await ready(controller);
    ports.submit.mockResolvedValue({
      kind: "committed",
      pack: referencePackFixture({ active: true }),
    });
    ports.list.mockResolvedValue(failedRead);
    await controller.run({
      kind: "activate",
      target: { pack_key: "type_registry.host", pack_version: "1" },
    });
    await vi.waitFor(() =>
      expect(controller.getSnapshot().catalog.problem).not.toBeNull(),
    );
    expect(controller.getSnapshot().operation?.phase).toBe("committed");
    await controller.reload();
    expect(ports.submit).toHaveBeenCalledTimes(1);
    expect(controller.getSnapshot().operation?.phase).toBe("committed");
  });

  it("reviews exact version eligibility without substituting a different mutation", async () => {
    const { controller, ports } = setup();
    await ready(controller);
    ports.version.mockResolvedValue({
      kind: "read",
      value: referencePackFixture({ pack_version_state: "failed" }),
    });
    const target = { pack_key: "type_registry.host", pack_version: "1" };
    await controller.run({ kind: "activate", target });
    expect(ports.version.mock.calls[0]?.[0]).toEqual(target);
    expect(ports.submit).not.toHaveBeenCalled();
    expect(controller.getSnapshot().operation?.problem?.kind).toBe(
      "state_conflict",
    );
    await controller.reload();
    expect(ports.submit).not.toHaveBeenCalled();
  });

  it("recovers observation failure and keeps multiple known jobs isolated from late reads", async () => {
    const oldRead = deferred<ReferencePackRead<ReferencePackJobResource>>();
    const { controller, ports } = setup();
    await ready(controller);
    ports.job.mockResolvedValueOnce(failedRead);
    await controller.run({ kind: "refresh_all" });
    await vi.waitFor(() =>
      expect(
        controller.getSnapshot().jobs[referencePackTestJobId]?.observation,
      ).toBe("failed"),
    );
    expect(controller.getSnapshot().operation?.phase).toBe("accepted");
    ports.job.mockReturnValueOnce(oldRead.promise);
    const pending = controller.retryObservation(referencePackTestJobId);
    await vi.waitFor(() => expect(ports.job).toHaveBeenCalledTimes(2));
    controller.setActive(false);
    ports.job.mockResolvedValue({ kind: "read", value: job("succeeded") });
    controller.setActive(true);
    await ready(controller);
    await observed(controller, "succeeded");
    ports.submit.mockResolvedValue({
      kind: "accepted",
      job: job("queued", secondId),
    });
    ports.job.mockResolvedValue({
      kind: "read",
      value: job("running", secondId),
    });
    await controller.run({
      kind: "refresh_selected",
      packKeys: ["type_registry.host"],
    });
    await observed(controller, "running", secondId);
    oldRead.resolve({ kind: "read", value: job("running") });
    await pending;
    expect(Object.keys(controller.getSnapshot().jobs)).toEqual([
      referencePackTestJobId,
      secondId,
    ]);
    expect(
      controller.getSnapshot().jobs[referencePackTestJobId]?.snapshot.status,
    ).toBe("succeeded");
    expect(controller.getSnapshot().operation?.jobId).toBe(secondId);
    const pausedRead = deferred<ReferencePackRead<ReferencePackJobResource>>();
    ports.job.mockReturnValueOnce(pausedRead.promise);
    const observingPaused = controller.retryObservation(secondId);
    await vi.waitFor(() =>
      expect(controller.getSnapshot().jobs[secondId]?.observation).toBe(
        "reading",
      ),
    );
    controller.setActive(false);
    ports.job.mockImplementation(async (id) =>
      id === referencePackTestJobId
        ? {
            kind: "failed",
            problem: {
              kind: "unavailable",
              status: 404,
              code: "job_not_found",
            },
          }
        : { kind: "read", value: job("running", secondId) },
    );
    vi.useFakeTimers();
    controller.setActive(true);
    await vi.advanceTimersByTimeAsync(referencePackTiming.poll + 100);
    expect(
      controller.getSnapshot().jobs[referencePackTestJobId]?.observation,
    ).toBe("unavailable");
    expect(controller.getSnapshot().jobs[secondId]?.observation).toBe("idle");
    vi.useRealTimers();
    pausedRead.resolve({ kind: "read", value: job("running", secondId) });
    await observingPaused;
    const dismissedRead =
      deferred<ReferencePackRead<ReferencePackJobResource>>();
    ports.job.mockReturnValueOnce(dismissedRead.promise);
    const observingDismissed = controller.retryObservation(
      referencePackTestJobId,
    );
    await vi.waitFor(() =>
      expect(
        controller.getSnapshot().jobs[referencePackTestJobId]?.observation,
      ).toBe("reading"),
    );
    controller.dismissJob(referencePackTestJobId);
    const announcement = controller.getSnapshot().announcement.serial;
    dismissedRead.resolve(failedRead);
    await observingDismissed;
    expect(controller.getSnapshot().announcement.serial).toBe(announcement);
    expect(controller.getSnapshot().jobs[secondId]?.snapshot.status).toBe(
      "running",
    );
  });

  it("coalesces completion behind the newest query and preserves failed query recovery", async () => {
    const queryRead =
      deferred<Awaited<ReturnType<ReferencePackAdminPorts["list"]>>>();
    const { controller, ports } = setup();
    await ready(controller);
    await controller.run({ kind: "refresh_all" });
    await observed(controller);
    ports.list.mockReturnValueOnce(queryRead.promise);
    controller.setQuery({ ...emptyReferencePackQuery, search: "newest" });
    await vi.waitFor(() => expect(ports.list).toHaveBeenCalledTimes(2));
    ports.job.mockResolvedValue({ kind: "read", value: job("succeeded") });
    await controller.retryObservation(referencePackTestJobId);
    expect(ports.list).toHaveBeenCalledTimes(2);
    queryRead.resolve(failedRead);
    await vi.waitFor(() =>
      expect(controller.getSnapshot().catalog.problem).not.toBeNull(),
    );
    expect(ports.list).toHaveBeenCalledTimes(2);
    expect(controller.getSnapshot().operation?.phase).toBe("committed");
    ports.list.mockResolvedValue({
      kind: "read",
      value: referencePackListFixture(),
    });
    await controller.reload();
    expect(ports.list.mock.calls[2]?.[0].query.search).toBe("newest");
    expect(controller.getSnapshot().catalog.problem).toBeNull();
  });

  it("accepts a hidden admission without automatic reads and clears every retired continuation", async () => {
    const admission = deferred<ReferencePackMutation>();
    const { controller, ports } = setup();
    await ready(controller);
    ports.submit.mockReturnValueOnce(admission.promise);
    const pending = controller.run({ kind: "refresh_all" });
    await vi.waitFor(() => expect(ports.submit).toHaveBeenCalledTimes(1));
    controller.setActive(false);
    admission.resolve({ kind: "accepted", job: job("queued") });
    await pending;
    expect(controller.getSnapshot().operation?.phase).toBe("accepted");
    expect(ports.job).not.toHaveBeenCalled();
    expect(ports.list).toHaveBeenCalledTimes(1);
    controller.setActive(true);
    await ready(controller);
    await observed(controller);
    const late = deferred<ReferencePackRead<ReferencePackJobResource>>();
    ports.job.mockReturnValueOnce(late.promise);
    const reading = controller.retryObservation(referencePackTestJobId);
    await vi.waitFor(() => expect(ports.job).toHaveBeenCalledTimes(2));
    controller.setSelected("protected", true);
    controller.setAuthority({ lifetime: "lifetime-2", actorId: "replacement" });
    late.resolve({ kind: "read", value: job("succeeded") });
    await reading;
    expect(controller.getSnapshot().jobs).toEqual({});
    expect(controller.getSnapshot().operation).toBeNull();
    expect(controller.getSnapshot().selectedKeys).toEqual([]);
    expect(controller.getSnapshot().file).toBeNull();
  });

  it("bounds ignored-abort admission and observation without treating read failure as job failure", async () => {
    const { controller, ports } = setup();
    await ready(controller);
    vi.useFakeTimers();
    const admission = deferred<ReferencePackMutation>();
    ports.submit.mockReturnValueOnce(admission.promise);
    const pending = controller.run({ kind: "refresh_all" });
    await vi.advanceTimersByTimeAsync(referencePackTiming.admission);
    await pending;
    expect(controller.getSnapshot().operation?.phase).toBe("uncertain");
    const read = deferred<ReferencePackRead<ReferencePackJobResource>>();
    ports.job.mockReturnValueOnce(read.promise);
    await controller.retryAttempt();
    await vi.advanceTimersByTimeAsync(referencePackTiming.read);
    expect(
      controller.getSnapshot().jobs[referencePackTestJobId]?.observation,
    ).toBe("failed");
    expect(controller.getSnapshot().operation?.phase).toBe("accepted");
    const count = ports.job.mock.calls.length;
    await vi.advanceTimersByTimeAsync(10_000);
    expect(ports.job).toHaveBeenCalledTimes(count);
    await controller.retryObservation(referencePackTestJobId);
    expect(
      controller.getSnapshot().jobs[referencePackTestJobId]?.snapshot.status,
    ).toBe("running");
    admission.resolve({ kind: "accepted", job: job("queued", secondId) });
    read.resolve({ kind: "read", value: job("failed") });
    await vi.advanceTimersByTimeAsync(0);
    expect(controller.getSnapshot().jobs[secondId]).toBeUndefined();
    expect(
      controller.getSnapshot().jobs[referencePackTestJobId]?.snapshot.status,
    ).toBe("running");
    // The rate of observation is bounded as well. A fresh Job keeps the short
    // delay, a Job that stops changing is read less often, and progress
    // starts the short delay again.
    expect([0, 29, 30, 33, 34, 10_000].map(referencePackPollDelay)).toEqual([
      1_000, 1_000, 2_000, 16_000, 30_000, 30_000,
    ]);
    controller.dispose();
    const steady = setup();
    await ready(steady.controller);
    await steady.controller.run({ kind: "refresh_all" });
    const reads = () => steady.ports.job.mock.calls.length;
    // Admission reads the Job at once and finds it running: a change.
    await vi.advanceTimersByTimeAsync(0);
    expect(reads()).toBe(1);
    // Thirty unchanged observations keep the short delay.
    await vi.advanceTimersByTimeAsync(
      referencePackTiming.pollSteady * referencePackTiming.poll,
    );
    expect(reads()).toBe(31);
    // The next one waits twice as long, and the one after it four times.
    await vi.advanceTimersByTimeAsync(referencePackTiming.poll);
    expect(reads()).toBe(31);
    await vi.advanceTimersByTimeAsync(referencePackTiming.poll);
    expect(reads()).toBe(32);
    steady.ports.job.mockResolvedValue({
      kind: "read",
      value: referencePackJobFixture("running", {
        progress: { completed: 1, total: 1 },
      }),
    });
    await vi.advanceTimersByTimeAsync(4 * referencePackTiming.poll);
    expect(reads()).toBe(33);
    // Progress starts the short delay again.
    await vi.advanceTimersByTimeAsync(referencePackTiming.poll);
    expect(reads()).toBe(34);
  });

  it("keeps concealed observation unavailable until access is confirmed and clears confirmed loss", async () => {
    const { controller, ports } = setup();
    await ready(controller);
    ports.job.mockResolvedValue({
      kind: "failed",
      problem: { kind: "unavailable", status: 404, code: "job_not_found" },
    });
    ports.confirmAccess.mockResolvedValueOnce({ kind: "unavailable" });
    await controller.run({ kind: "refresh_all" });
    await vi.waitFor(() =>
      expect(controller.getSnapshot().access).toBe("unavailable"),
    );
    expect(
      controller.getSnapshot().jobs[referencePackTestJobId]?.snapshot.status,
    ).toBe("queued");
    expect(ports.authorizationFailed).not.toHaveBeenCalled();
    ports.confirmAccess.mockResolvedValue({ kind: "authorized" });
    ports.job.mockResolvedValue({ kind: "access_failed", status: 403 });
    await controller.retryAccess();
    expect(ports.authorizationFailed).toHaveBeenCalledWith(403);
    expect(controller.getSnapshot().jobs).toEqual({});
    expect(controller.getSnapshot().catalog.rows).toEqual([]);
    expect(controller.getSnapshot().catalog.problem).toBeNull();
  });

  it("observes a completion race before cancellation and never sends a replacement action", async () => {
    const { controller, ports } = setup();
    await ready(controller);
    await controller.run({ kind: "refresh_all" });
    await observed(controller);
    ports.job.mockResolvedValue({ kind: "read", value: job("succeeded") });
    await controller.cancelJob(referencePackTestJobId);
    expect(ports.cancel).not.toHaveBeenCalled();
    expect(controller.getSnapshot().operation?.phase).toBe("committed");
    expect(ports.submit).toHaveBeenCalledTimes(1);
  });

  it("replays only the captured uncertain cancellation and observes authoritative completion", async () => {
    const { controller, ports } = setup();
    await ready(controller);
    await controller.run({ kind: "refresh_all" });
    await observed(controller);
    ports.cancel.mockResolvedValueOnce({
      kind: "uncertain",
      problem: referencePackTransportProblem,
    });
    await controller.cancelJob(referencePackTestJobId);
    await observed(controller);
    const capture = ports.cancel.mock.calls[0]?.[1];
    await controller.cancelJob(referencePackTestJobId);
    expect(ports.cancel).toHaveBeenCalledTimes(1);
    ports.cancel.mockResolvedValue({
      kind: "rejected",
      problem: { kind: "rejected", status: 409, code: "job_cancel_rejected" },
    });
    ports.job.mockResolvedValue({ kind: "read", value: job("succeeded") });
    await controller.cancelJob(referencePackTestJobId, true);
    await observed(controller, "succeeded");
    expect(ports.cancel.mock.calls[1]?.[1]).toBe(capture);
    expect(controller.getSnapshot().operation?.phase).toBe("committed");
  });

  it("rejects regressing observations and keeps terminal snapshots stable", () => {
    const statusOnly = (
      prior: ReturnType<typeof job>,
      status: ReferencePackJobResource["status"],
    ) => ({
      ...job(status),
      updated_at: prior.updated_at,
      progress: prior.progress,
    });
    const running = job("running");
    expect(
      commonJobDoesNotRegress(running, statusOnly(running, "queued")),
    ).toBe(false);
    const succeeded = job("succeeded");
    expect(
      commonJobDoesNotRegress(succeeded, statusOnly(succeeded, "running")),
    ).toBe(false);
    expect(
      commonJobDoesNotRegress(job("running"), job("running", secondId)),
    ).toBe(false);
    expect(commonJobDoesNotRegress(job("queued"), job("canceled"))).toBe(true);
    expect(
      commonJobDoesNotRegress(job("running"), job("cancel_requested")),
    ).toBe(true);
    expect(commonJobDoesNotRegress(job("running"), job("failed"))).toBe(true);
    expect(commonJobDoesNotRegress(job("succeeded"), job("succeeded"))).toBe(
      true,
    );
    // A terminal Job is the same resource whatever order its members arrive in.
    expect(
      commonJobDoesNotRegress(
        succeeded,
        Object.fromEntries(
          Object.entries(succeeded).reverse(),
        ) as typeof succeeded,
      ),
    ).toBe(true);
    expect(
      commonJobDoesNotRegress(
        referencePackJobFixture("running", {
          progress: { completed: 3, total: 5 },
        }),
        referencePackJobFixture("running", {
          progress: { completed: 2, total: 5 },
        }),
      ),
    ).toBe(false);
  });
});
