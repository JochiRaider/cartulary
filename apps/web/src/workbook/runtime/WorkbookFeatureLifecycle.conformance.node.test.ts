import { isDeepStrictEqual } from "node:util";
import { afterEach, describe, expect, it, vi } from "vitest";
import type {
  AuthorizationRecoveryPort,
  AuthorizationRecoveryResult,
  WorkbookIncidentRole,
} from "../../shared/workbookShellContracts";
import { deferred } from "../../testing/fetchMockTestSupport";
import { authoringLifecycleProbes } from "../../testing/lifecycleAuthoringProbeTestSupport";
import {
  type LifecycleConformanceContext,
  type LifecycleConformanceProbes,
  type LifecycleConformanceRoute,
  type LifecycleConformanceView,
  uncoveredLifecycleMembers,
} from "../../testing/lifecycleConformanceTestSupport";
import { evidenceLifecycleProbes } from "../../testing/lifecycleEvidenceProbeTestSupport";
import { indicatorLifecycleProbes } from "../../testing/lifecycleIndicatorProbeTestSupport";
import { recordLifecycleProbes } from "../../testing/lifecycleRecordProbeTestSupport";
import { timelineLifecycleProbes } from "../../testing/lifecycleTimelineProbeTestSupport";
import {
  errorEnvelope,
  successEnvelope,
  timelineRow,
} from "../../testing/workbookFixtureData";
import { createWorkbookMutationInfrastructure } from "../composition/createWorkbookMutationInfrastructure";
import { timelineViewSchemaId } from "../models/workbookSurfaceRegistry";
import {
  WorkbookFeatureLifecycle,
  type WorkbookLifecycleContribution,
} from "./WorkbookFeatureLifecycle";
import type { WorkbookMutationFeatures } from "./WorkbookMutationFeatureAssembly";
import type { WorkbookMutationRuntime } from "./WorkbookMutationRuntime";

// Membership comes from what the runtime hands its lifecycle, not a list here:
// a contribution added to the runtime must bring a probe.
const composed = vi.hoisted(() => ({ members: null as string[] | null }));
vi.mock("./WorkbookFeatureLifecycle", async (importOriginal) => {
  const original =
    await importOriginal<typeof import("./WorkbookFeatureLifecycle")>();
  class ComposedLifecycle extends original.WorkbookFeatureLifecycle {
    constructor(
      ...input: ConstructorParameters<typeof original.WorkbookFeatureLifecycle>
    ) {
      super(...input);
      const [features, timeline] = input;
      composed.members = [
        ...Object.keys(features),
        ...Object.keys(timeline).map((key) => `timeline.${key}`),
      ];
    }
  }
  return { ...original, WorkbookFeatureLifecycle: ComposedLifecycle };
});

const incidentId = "10000000-0000-4000-8000-000000000001";
const recordId = "20000000-0000-4000-8000-000000000001";
const actorId = "user-1";

const probes: LifecycleConformanceProbes = {
  ...authoringLifecycleProbes,
  ...evidenceLifecycleProbes,
  ...indicatorLifecycleProbes,
  ...recordLifecycleProbes,
  ...timelineLifecycleProbes,
};

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

function authorized(role: WorkbookIncidentRole): AuthorizationRecoveryResult {
  return { kind: "authorized", userId: actorId, role };
}

async function settle(condition: () => boolean, what: string) {
  for (let turn = 0; turn < 50 && !condition(); turn++)
    await vi.advanceTimersByTimeAsync(0);
  if (!condition())
    throw new Error(`Lifecycle conformance never reached ${what}.`);
}

function queuedPatch(
  runtime: WorkbookMutationRuntime,
  baseRowVersion: number,
  value: string,
) {
  return runtime.enqueuePatch({
    baseRowVersion,
    changes: [{ field_key: "timeline.activity_synopsis_text", value }],
    fieldKey: "timeline.activity_synopsis_text",
    localValue: value,
    recordId,
    rowLabel: "Task",
    surfaceLabel: "Timeline",
    viewSchemaId: timelineViewSchemaId,
  }).kind;
}

describe("Workbook lifecycle conformance", () => {
  it("AC-662 every lifecycle member conceals on a denial, stays suspended through a failed read, returns in place under each observed role and ignores an obsolete report", async () => {
    vi.useFakeTimers();
    const routes: LifecycleConformanceRoute[] = [];
    // The queued Timeline writes: each is denied, then accepted once a
    // write-capable observation releases it.
    const patches: string[] = [];
    let patchOutcome: "denied" | "accepted" = "denied";
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input);
        const method = init?.method ?? "GET";
        if (method === "PATCH" && url.includes(`/records/${recordId}`)) {
          patches.push(patchOutcome);
          return patchOutcome === "denied"
            ? errorEnvelope("authorization_denied", 403)
            : successEnvelope({
                change_set_id: "30000000-0000-4000-8000-000000000001",
                row: timelineRow({
                  captureState: "rough",
                  recordId,
                  rowVersion: 2,
                }),
                view_schema_id: timelineViewSchemaId,
              });
        }
        const body =
          typeof init?.body === "string" ? JSON.parse(init.body) : init?.body;
        for (const route of routes) {
          const response = route({ url, method, body });
          if (response) return response;
        }
        throw new Error(`Unrouted lifecycle conformance ${method} ${url}`);
      }),
    );
    // Members seed under a reviewer, the role that holds every member's work,
    // and freshness checks while they seed observe it at once. From the
    // denial on, the scenario answers every authoritative read itself.
    let seeding = true;
    const reads: ReturnType<typeof deferred<AuthorizationRecoveryResult>>[] =
      [];
    const recover = vi.fn<AuthorizationRecoveryPort["recover"]>(() => {
      if (seeding) return Promise.resolve(authorized("reviewer"));
      const read = deferred<AuthorizationRecoveryResult>();
      reads.push(read);
      return read.promise;
    });
    // The runtime as the shell composes it, with no presentation mounted.
    const runtime = createWorkbookMutationInfrastructure({
      apiBase: undefined,
      incidentId,
      clientInstanceId: "lifecycle-conformance",
      partyAuthorization: { recover },
    });
    const phase = () => runtime.incidentAuthority.getSnapshot().phase;
    const members = composed.members ?? [];
    expect(members.length).toBeGreaterThan(0);
    const failures = uncoveredLifecycleMembers(members, probes).map(
      (member) => `${member}: no conformance probe`,
    );
    const covered = members.flatMap((member) => {
      const probe = probes[member];
      return probe ? [[member, probe] as const] : [];
    });
    const context: LifecycleConformanceContext = {
      runtime,
      incidentId,
      actorId,
      route: (handler) => {
        routes.push(handler);
      },
      settle,
      settleWork: async <T>(work: Promise<T>, what: string) => {
        let outcome: { value: T } | { error: unknown } | null = null;
        work.then(
          (value) => {
            outcome = { value };
          },
          (error: unknown) => {
            outcome = { error };
          },
        );
        await settle(() => outcome !== null, what);
        const settled = outcome as { value: T } | { error: unknown } | null;
        if (settled === null || "error" in settled) throw settled?.error;
        return settled.value;
      },
    };
    const views = new Map<string, LifecycleConformanceView>();
    const check = (
      when: string,
      problem: (
        view: LifecycleConformanceView,
        seeded: LifecycleConformanceView | undefined,
      ) => string | null,
    ) => {
      for (const [member, probe] of covered) {
        try {
          const found = problem(probe.view(context), views.get(member));
          if (found) failures.push(`${member} ${when}: ${found}`);
        } catch (error) {
          failures.push(`${member} ${when}: ${String(error)}`);
        }
      }
    };
    const concealed = (view: LifecycleConformanceView) =>
      view.exposed ? "exposed while authorization is uncertain" : null;
    const restoredInPlace = (
      view: LifecycleConformanceView,
      seeded: LifecycleConformanceView | undefined,
    ) =>
      !view.exposed
        ? "concealed after an authorized observation"
        : !isDeepStrictEqual(view.value, seeded?.value)
          ? `retained work changed to ${JSON.stringify(view.value)}`
          : view.attachment !== seeded?.attachment
            ? "presentation attachment changed"
            : null;

    // Startup: a reviewer observation, then every member seeds retained work.
    runtime.setSessionIdentity("session-1");
    runtime.setIncidentClosed(false);
    await runtime.incidentAuthority.refresh();
    for (const [member, probe] of covered) {
      try {
        await probe.seed(context);
        views.set(member, probe.view(context));
      } catch (error) {
        failures.push(`${member} seed: ${String(error)}`);
      }
    }
    await vi.advanceTimersByTimeAsync(0);
    for (const [member, probe] of covered)
      if (views.has(member)) views.set(member, probe.view(context));
    check("seeded", (view) =>
      !view.exposed
        ? "seeded work is not exposed"
        : view.writable === false
          ? "commands unavailable under reviewer authority"
          : null,
    );
    expect(phase()).toBe("accepted");
    seeding = false;

    // One owner's write is denied: the whole incident suspends, holds the
    // queued write and starts exactly one read.
    expect(queuedPatch(runtime, 1, "Queued")).toBe("admitted");
    await settle(() => phase() === "checking", "the denial's check");
    await settle(() => reads.length === 1, "the denial's read");
    expect(patches).toEqual(["denied"]);
    check("after the denial", concealed);
    // Another report during the check joins the same read.
    runtime.ownerAuthority.reportUncertain(runtime.ownerAuthority.revision());
    await vi.advanceTimersByTimeAsync(0);
    expect(reads).toHaveLength(1);

    // A failed read keeps the incident suspended and the write held.
    reads[0]?.resolve({ kind: "unavailable", failure: "transient" });
    await settle(() => phase() === "retrying", "the failed read");
    check("after a failed read", concealed);
    expect(patches).toEqual(["denied"]);

    // The bounded retry observes the same reviewer authority: every member
    // returns in place with its commands, and the held write dispatches.
    patchOutcome = "accepted";
    await vi.advanceTimersByTimeAsync(1_000);
    await settle(() => reads.length === 2, "the bounded retry");
    reads[1]?.resolve(authorized("reviewer"));
    await settle(() => phase() === "accepted", "the reviewer observation");
    check("after the same authority returns", (view, seeded) =>
      view.writable === false
        ? "commands unavailable under the same reviewer authority"
        : restoredInPlace(view, seeded),
    );
    await settle(() => patches.length === 2, "the held write's dispatch");
    expect(patches).toEqual(["denied", "accepted"]);

    // A second denial observes a viewer: every member returns in place,
    // read-only, and the new write stays held.
    patchOutcome = "denied";
    const beforeViewer = runtime.ownerAuthority.revision();
    expect(queuedPatch(runtime, 2, "Queued again")).toBe("admitted");
    await settle(() => phase() === "checking", "the second denial's check");
    check("after the second denial", concealed);
    // The bounded retry confirmed unchanged access, so a check that work
    // repeats waits twice the one-second spacing.
    await vi.advanceTimersByTimeAsync(1_000);
    expect(reads).toHaveLength(2);
    await vi.advanceTimersByTimeAsync(1_000);
    await settle(() => reads.length === 3, "the second denial's read");
    reads[2]?.resolve(authorized("viewer"));
    await settle(() => phase() === "accepted", "the viewer observation");
    check("after a viewer observation", (view, seeded) =>
      view.writable === true
        ? "commands available under viewer authority"
        : restoredInPlace(view, seeded),
    );
    expect(patches).toEqual(["denied", "accepted", "denied"]);

    // A report that began before the viewer observation is obsolete.
    runtime.ownerAuthority.reportUncertain(beforeViewer);
    await vi.advanceTimersByTimeAsync(0);
    expect(phase()).toBe("accepted");
    expect(reads).toHaveLength(3);
    check("after an obsolete report", (view, seeded) =>
      !view.exposed
        ? "concealed by an obsolete report"
        : restoredInPlace(view, seeded),
    );
    expect(patches).toEqual(["denied", "accepted", "denied"]);

    // An editor observation returns the work in place and dispatches the
    // held write.
    patchOutcome = "accepted";
    const refreshed = runtime.incidentAuthority.refresh();
    await settle(() => reads.length === 4, "the editor observation's read");
    reads[3]?.resolve(authorized("editor"));
    await refreshed;
    expect(phase()).toBe("accepted");
    check("after an editor observation", restoredInPlace);
    await settle(() => patches.length === 4, "the second write's dispatch");
    expect(patches).toEqual(["denied", "accepted", "denied", "accepted"]);

    expect(failures).toEqual([]);
    runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("AC-662 coverage reports a composed lifecycle member that has no probe", () => {
    const contribution: WorkbookLifecycleContribution = {
      unsettledMutationCount: 0,
      setAuthority: () => undefined,
      suspend: () => undefined,
      closeIncident: () => undefined,
      retire: () => undefined,
      subscribe: () => () => undefined,
    };
    const { subscribe: _subscribe, ...timeline } = contribution;
    // A lifecycle composed with a member no probe covers.
    new WorkbookFeatureLifecycle(
      { uncoveredFake: contribution } as unknown as WorkbookMutationFeatures,
      { actions: timeline, mentions: timeline, mutations: timeline },
    );
    expect(uncoveredLifecycleMembers(composed.members ?? [], probes)).toEqual([
      "uncoveredFake",
    ]);
  });
});
